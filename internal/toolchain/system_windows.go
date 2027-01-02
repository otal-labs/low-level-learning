package toolchain

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
	"unicode/utf8"
	"unsafe"

	"golang.org/x/sys/windows"

	"github.com/otal-labs/low-level-learning/curriculum"
)

// kit is the folder with the compiler and the tools, which come with the app: see scripts/kit.ts. Tests name another one.
var kit = func() string {
	if dir := os.Getenv("LESSONS_KIT"); dir != "" {
		return dir
	}
	exe, err := os.Executable()
	if err != nil {
		return "kit"
	}

	return filepath.Join(filepath.Dir(exe), "kit")
}()

func tool(name string) string { return filepath.Join(kit, "bin", name+".exe") }

// compilers are clang for Windows. What the lessons expect of a program beyond that is in lib/start.o, which the kit's settings link into each.
var compilers = map[curriculum.Language][]string{
	curriculum.C:   {tool("clang"), "-std=gnu17"},
	curriculum.Cpp: {tool("clang++"), "-std=gnu++20", "-D_LIBCPP_HARDENING_MODE=_LIBCPP_HARDENING_MODE_DEBUG"},
}

// asText has clang say everything as text, without the code below a message. The names of the warnings stay, for clangInPlainWords.
var asText = append([]string{"-fno-color-diagnostics", "-fno-caret-diagnostics"}, ClangFlags...)

var makeProgram, cmakeProgram = tool("make"), tool("cmake")

const program = "app.exe"

// Missing says what has to be installed before anything can be compiled, empty when nothing.
func Missing() string {
	if _, err := os.Stat(compilers[curriculum.C][0]); err != nil {
		return "The compiler that came with this app is not there any more. Install the app again. What you did stays"
	}

	return ""
}

// install says how to get a tool.
func install(string) string {
	return "It came with this app, so install the app again. What you did stays"
}

// What Windows does not have: processes that fork, signals, sockets that are files. A program with any of it is built for Cygwin, a library that does them on
// Windows. There is no sanitizer for it, so a program has to be sure to need it: a header that is nowhere else, or a function of a header for it that the
// program does not make itself.
var (
	unixOnly    = regexp.MustCompile(`(?m)^\s*#\s*include\s*<(?:sys/(?:wait|socket|mman|select|ioctl|un|resource|uio|times|utsname)|poll|netinet/\w+|arpa/inet|netdb|termios|spawn|syslog|pwd|grp|dlfcn|fnmatch|glob)\.h>`)
	unixShared  = regexp.MustCompile(`(?m)^\s*#\s*include\s*<(?:unistd|signal|fcntl|csignal)(?:\.h)?>`)
	windowsOnly = regexp.MustCompile(`(?m)^\s*#\s*include\s*<(?:windows|conio|winsock2|direct|io|process)\.h>`)
	unixCalls   = regexp.MustCompile(`(?:^|[^\w.>:])(fork|execl|execlp|execv|execvp|execve|pipe|sigaction|sigprocmask|kill|alarm|pause|getppid|daemon|ioctl|setpgid|fcntl|sysconf|fsync|pread|pwrite|mkfifo|symlink|sigemptyset|usleep)\s*\(`)
	// unixInC are of headers that Windows has too, without them. In C++ other things have these names.
	unixInC = regexp.MustCompile(`(?:^|[^\w.>:])(getline|getdelim|srandom|random|strsep|strndup|setenv|unsetenv)\s*\(`)
)

func forUnix(p Program) bool {
	if p.Build != "" || p.Sanitizer == "thread" {
		return false
	}
	b := &Built{files: p.Files, bared: map[string]string{}}
	all, calls := "", regexp.MustCompile(`$^`)
	for name := range p.Files {
		if strings.HasPrefix(filepath.Ext(name), ".c") || strings.HasPrefix(filepath.Ext(name), ".h") {
			all += text(b.bare(name)) + "\n"
		}
	}
	switch {
	case windowsOnly.MatchString(all):
		return false
	case unixOnly.MatchString(all):
		return true
	case unixShared.MatchString(all):
		calls = unixCalls
	}
	found := calls.FindAllStringSubmatch(all, -1)
	if p.Language == curriculum.C {
		found = append(found, unixInC.FindAllStringSubmatch(all, -1)...)
	}

	return slices.ContainsFunc(found, func(call []string) bool { _, own := b.defined(call[1]); return !own })
}

// betweenThreads has the compiler look for mistakes between threads. Its own library for that is not there for Windows, and race.o does it: see
// windows/race.c.
var betweenThreads = []string{"-fsanitize=undefined", "-Xclang", "-fsanitize=thread", filepath.Join(kit, "lib", "race.o")}

// targetOf is what more the compiler has to be told for a program.
func targetOf(p Program) []string {
	if !forUnix(p) {
		return nil
	}

	return []string{"--no-default-config", "--target=x86_64-pc-cygwin", "--sysroot=" + filepath.Join(kit, "unix"), "-D_GNU_SOURCE"}
}

// Clangd is the program for live help, which came with the app.
var Clangd = tool("clangd")

// HasTerminal says whether the app has a terminal of its own to open: that of Windows has none of the lessons' tools.
const HasTerminal = true

// Terminal opens it in a folder, a window with a shell and the tools of the kit.
func Terminal(dir string) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("make the folder of the terminal: %w", err)
	}
	shell := filepath.Join(kit, "unix", "bin", "bash.exe")
	env := slices.DeleteFunc(surroundings(os.TempDir()), func(v string) bool { return strings.HasPrefix(v, "CMAKE_") || strings.HasPrefix(v, "CYGWIN=") })
	startup := windows.StartupInfo{}
	startup.Cb = uint32(unsafe.Sizeof(startup))
	made, err := create([]string{shell, "--noprofile", "--rcfile", filepath.Join(kit, "unix", "etc", "terminal.sh"), "-i"}, dir, append(os.Environ(), env...), windows.CREATE_NEW_CONSOLE, &startup)
	if err != nil {
		return fmt.Errorf("open a terminal: %w", err)
	}
	_, _ = windows.CloseHandle(made.Thread), windows.CloseHandle(made.Process)

	return nil
}

// create starts a program in a way that os/exec cannot.
func create(args []string, dir string, env []string, flags uint32, startup *windows.StartupInfo) (made windows.ProcessInformation, err error) {
	line, err1 := windows.UTF16PtrFromString(windows.ComposeCommandLine(args))
	folder, err2 := windows.UTF16PtrFromString(dir)
	if err := errors.Join(err1, err2); err != nil {
		return made, err
	}
	block := []uint16{}
	for _, variable := range distinct(env) {
		text, err := windows.UTF16FromString(variable)
		if err != nil {
			return made, err //nolint:wrapcheck // the caller says what failed
		}
		block = append(block, text...)
	}
	block = append(block, 0)
	err = windows.CreateProcess(nil, line, nil, nil, false, flags|windows.CREATE_UNICODE_ENVIRONMENT, &block[0], folder, startup, &made)

	return made, err //nolint:wrapcheck // the caller says what failed
}

// otherSteps are the commands that build a program when one of the compiler alone does not do it. Here they build for Cygwin.
func (b *Built) otherSteps(p Program, sources []string) [][]string {
	if !forUnix(p) {
		return nil
	}
	lib := filepath.Join(kit, "unix", "usr", "lib")
	gcc := filepath.Join(lib, "gcc", "x86_64-pc-cygwin", "14")
	compile := slices.Concat(Flags(p), []string{"-g", "-fno-omit-frame-pointer", "-ftrivial-auto-var-init=pattern", "-c"}, asText, sources)
	// What forks has to be at the same address in the child, so its place is not left to chance.
	link := []string{
		tool("ld.lld"), "-m", "i386pep", "--tsaware", "--image-base=0x100400000", "--disable-dynamicbase", "--disable-high-entropy-va", "-Bdynamic",
		"-o", program, filepath.Join(lib, "crt0.o"), filepath.Join(gcc, "crtbegin.o"), filepath.Join(lib, "start.o"),
	}
	for _, source := range sources {
		link = append(link, strings.TrimSuffix(filepath.Base(source), filepath.Ext(source))+".o")
	}
	link = append(link, "-L"+gcc, "-L"+lib)
	if p.Language == curriculum.Cpp {
		link = append(link, "-lstdc++")
	}

	return [][]string{compile, append(link, "-lgcc_s", "-lgcc", "-lcygwin", filepath.Join(kit, "x86_64-w64-mingw32", "lib", "libkernel32.a"), "-lgcc_s", "-lgcc", filepath.Join(gcc, "crtend.o"))}
}

// withoutFolders takes the folders of a program and of the kit out of what a tool says.
func withoutFolders(text, dir string) string {
	text = strings.ReplaceAll(text, "\r\n", "\n")
	text = strings.ReplaceAll(text, "AddressSanitizer: access-violation on", "AddressSanitizer: SEGV on") // as it is called elsewhere
	for _, c := range []struct{ folder, short string }{{dir, ""}, {kit, "kit/"}} {
		for _, written := range []string{filepath.ToSlash(c.folder) + "/", filepath.ToSlash(c.folder) + `\`, c.folder + `\`, c.folder + "/", strings.ReplaceAll(c.folder, `\`, `\\`) + `\\`} {
			text = strings.ReplaceAll(text, written, c.short)
		}
	}

	return text
}

// surroundings are the variables with which a tool or a program starts: where its libraries are, and where it may leave something.
func surroundings(dir string) []string {
	path := strings.Join([]string{filepath.Join(kit, "bin"), filepath.Join(kit, "unix", "bin"), os.Getenv("PATH")}, string(os.PathListSeparator))

	return []string{
		"PATH=" + path, "TMP=" + dir, "TEMP=" + dir, "CC=clang", "CXX=clang++", "CMAKE_GENERATOR=MinGW Makefiles",
		"CYGWIN=nodosfilewarning disable_pcon", "ASAN_SYMBOLIZER_PATH=" + tool("llvm-symbolizer"),
	}
}

// What begin, guard and ending have to know about a program is in the environment it starts with.
const unixMark, threadsMark = "LESSON_UNIX=1", "LESSON_THREADS=1"

// marks are those of a program.
func marks(p Program) (found []string) {
	if forUnix(p) {
		found = append(found, unixMark)
	}
	if p.Sanitizer == "thread" {
		found = append(found, threadsMark)
	}

	return found
}

// mostMB is how much memory a program may use. windows/race.c takes nine times as much beside what the program does, and for a program of Unix memory
// counts that it only asked for, as a lesson does with a gigabyte.
func mostMB(cmd *exec.Cmd) int {
	if slices.Contains(cmd.Env, threadsMark) || slices.Contains(cmd.Env, unixMark) {
		return 3 * memoryMB
	}

	return memoryMB
}

// group is a program with all that it starts.
type group struct{ job windows.Handle }

var groups sync.Map // of *exec.Cmd

// inGroup has everything that a command starts end with it.
func inGroup(cmd *exec.Cmd) {
	cmd.Cancel = func() error { endGroup(cmd); return nil }
	cmd.WaitDelay = 5 * time.Second
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: windows.CREATE_NO_WINDOW}
}

// newGroup makes what bounds a command: how much memory and how many processes it may have, and that it ends with the app.
func newGroup(memoryMB, allMB int) (*group, error) {
	job, err := windows.CreateJobObject(nil, nil)
	if err != nil {
		return nil, err //nolint:wrapcheck // start says it
	}
	limits := windows.JOBOBJECT_EXTENDED_LIMIT_INFORMATION{
		BasicLimitInformation: windows.JOBOBJECT_BASIC_LIMIT_INFORMATION{
			LimitFlags: windows.JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE | windows.JOB_OBJECT_LIMIT_ACTIVE_PROCESS | windows.JOB_OBJECT_LIMIT_PROCESS_MEMORY |
				windows.JOB_OBJECT_LIMIT_JOB_MEMORY | windows.JOB_OBJECT_LIMIT_DIE_ON_UNHANDLED_EXCEPTION,
			ActiveProcessLimit: maxProcesses,
		},
		ProcessMemoryLimit: uintptr(memoryMB) << 20, JobMemoryLimit: uintptr(allMB) << 20,
	}
	if _, err = windows.SetInformationJobObject(job, windows.JobObjectExtendedLimitInformation, uintptr(unsafe.Pointer(&limits)), uint32(unsafe.Sizeof(limits))); err != nil {
		_ = windows.CloseHandle(job)

		return nil, err //nolint:wrapcheck // start says it
	}

	return &group{job}, nil
}

var resume = windows.NewLazySystemDLL("ntdll.dll").NewProc("NtResumeProcess")

// start starts a command of inGroup. It waits until it is in its group, so that nothing of it is ever outside.
func start(cmd *exec.Cmd) error {
	return begin(cmd, func() error {
		cmd.SysProcAttr.CreationFlags |= windows.CREATE_SUSPENDED

		return cmd.Start() //nolint:wrapcheck // the caller says what failed
	})
}

// begin puts what is started into a group of its own, and lets it go on then.
func begin(cmd *exec.Cmd, started func() error) error {
	most := mostMB(cmd) * 5 / 4 // guard ends it before that, and says why
	if filepath.Base(cmd.Path) != program {
		most = buildMemoryMB
	}
	g, err := newGroup(most, max(allMemoryMB, most))
	if err != nil {
		return fmt.Errorf("make a group for the program: %w", err)
	}
	if err := started(); err != nil {
		_ = windows.CloseHandle(g.job)

		return err
	}
	p, err := windows.OpenProcess(windows.PROCESS_SET_QUOTA|windows.PROCESS_TERMINATE|windows.PROCESS_SUSPEND_RESUME, false, uint32(cmd.Process.Pid))
	if err == nil {
		defer windows.CloseHandle(p) //nolint:errcheck // nothing can be done
		if err = windows.AssignProcessToJobObject(g.job, p); err == nil {
			if code, _, _ := resume.Call(uintptr(p)); code != 0 {
				err = windows.NTStatus(code)
			}
		}
	}
	if err != nil {
		_, _ = cmd.Process.Kill(), windows.CloseHandle(g.job)

		return fmt.Errorf("put the program into its group: %w", err)
	}
	groups.Store(cmd, g)

	return nil
}

func groupOf(cmd *exec.Cmd) *group {
	g, _ := groups.Load(cmd)
	found, _ := g.(*group)

	return found
}

// endGroup ends what is left of the group of a command.
func endGroup(cmd *exec.Cmd) {
	if g := groupOf(cmd); g != nil {
		_ = windows.TerminateJobObject(g.job, uint32(128+syscall.SIGKILL))
	}
}

// forget lets go of a group whose command has ended.
func forget(cmd *exec.Cmd) {
	if g, ok := groups.LoadAndDelete(cmd); ok {
		_ = windows.CloseHandle(g.(*group).job) //nolint:forcetypeassert // nothing else is in there
	}
}

// pids are the processes of a group.
func (g *group) pids() []uint32 {
	var list struct {
		assigned, listed uint32
		ids              [maxProcesses + 8]uintptr
	}
	const processes = 3
	if windows.QueryInformationJobObject(g.job, processes, uintptr(unsafe.Pointer(&list)), uint32(unsafe.Sizeof(list)), nil) != nil {
		return nil
	}
	all := make([]uint32, 0, list.listed)
	for _, id := range list.ids[:min(int(list.listed), len(list.ids))] {
		all = append(all, uint32(id))
	}

	return all
}

// worked is how long a program has had the processor, with all that it started, in hundredths of a second.
func worked(cmd *exec.Cmd) int {
	g := groupOf(cmd)
	if g == nil {
		return 0
	}
	var used struct {
		user, kernel, thisUser, thisKernel int64
		faults, total, active, ended       uint32
	}
	const accounting = 1
	_ = windows.QueryInformationJobObject(g.job, accounting, uintptr(unsafe.Pointer(&used)), uint32(unsafe.Sizeof(used)), nil)

	return int((used.user + used.kernel) / 100_000)
}

// guard looks after a program that runs, for what its group cannot bound or would not say. It gives a function that says why it ended the program,
// empty when it did not.
func guard(cmd *exec.Cmd) func() string {
	stop, over := make(chan struct{}), make(chan struct{})
	why, tooLong := "", fmt.Sprintf("It wrote more than %d MB into a file.", maxFileKB>>10)
	g := groupOf(cmd)
	go func() {
		defer close(over)
		for tick := 0; ; tick++ {
			select {
			case <-stop:
				return
			case <-time.After(50 * time.Millisecond):
			}
			var now windows.JOBOBJECT_EXTENDED_LIMIT_INFORMATION
			_ = windows.QueryInformationJobObject(g.job, windows.JobObjectExtendedLimitInformation, uintptr(unsafe.Pointer(&now)), uint32(unsafe.Sizeof(now)), nil)
			switch {
			case now.PeakProcessMemoryUsed > uintptr(mostMB(cmd))<<20:
				why = fmt.Sprintf("It used more than %d MB of memory.", mostMB(cmd))
			case tick%5 == 4 && largest(cmd.Dir) > maxFileKB<<10:
				why = tooLong
			default:
				continue
			}
			endGroup(cmd)

			return
		}
	}()

	return func() string {
		close(stop)
		<-over
		if why == "" && largest(cmd.Dir) > maxFileKB<<10 { // it was done before anybody looked
			why = tooLong
		}

		return why
	}
}

// largest is the size of the largest file in a folder.
func largest(dir string) (most int64) {
	files, _ := os.ReadDir(dir)
	for _, file := range files {
		if info, err := os.Stat(filepath.Join(dir, file.Name())); err == nil && !info.IsDir() { // the folder itself knows only what was closed
			most = max(most, info.Size())
		}
	}

	return most
}

// tooLarge is the signal that ends a program which writes more into a file than it may. Here guard does it.
const tooLarge = syscall.Signal(-1)

// statuses are the codes with which Windows ends a program, and the signals that say the same elsewhere.
var statuses = map[uint32]syscall.Signal{
	0xC0000005: syscall.SIGSEGV, 0xC00000FD: syscall.SIGSEGV, 0xC0000374: syscall.SIGABRT, 0xC0000409: syscall.SIGABRT, 0xC0000094: syscall.SIGFPE,
	0xC0000095: syscall.SIGFPE, 0xC000001D: syscall.SIGILL, 0xC000013A: syscall.SIGINT, 0x80000003: syscall.SIGTRAP,
}

// ending is the exit code, as a shell says it, and the signal that ended a program.
func ending(cmd *exec.Cmd) (int, syscall.Signal) {
	code := uint32(cmd.ProcessState.ExitCode())
	if signal, ok := statuses[code]; ok {
		return 128 + int(signal), signal
	}

	if signal := code >> 8 & 0x7f; slices.Contains(cmd.Env, unixMark) && code > 255 && code&0xff == 0 && code < 1<<16 { // as Cygwin says it
		return 128 + int(signal), syscall.Signal(signal)
	}

	return int(int32(code)), 0
}

// end ends a process. It is false when there is none that it may end.
func end(int) bool { return false }

// runs says whether there is a process with this number.
func runs(pid int) bool {
	p, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, uint32(pid))
	if err != nil {
		return errors.Is(err, windows.ERROR_ACCESS_DENIED)
	}
	defer windows.CloseHandle(p) //nolint:errcheck // nothing can be done
	const still = 259
	var code uint32

	return windows.GetExitCodeProcess(p, &code) == nil && code == still
}

// inFolder are the processes that run in a program's folder. Here they are all in its group, which ends with the app.
func inFolder(string) []int { return nil }

// asWritten opens what takes what is printed as it is. A pipe does here: lib/start.o has the program keep nothing back.
func asWritten() (screen, tty *os.File, err error) { return os.Pipe() } //nolint:wrapcheck // Run says what failed

// limitedBuild is what to put in front of a compiler, make or cmake.
func limitedBuild() []string { return nil }

// bounds are the limits a program gets when it starts, and how it is started.
func bounds([]byte) (limit, start string) { return "", "" }

// launch is the command that starts the program.
func (b *Built) launch() []string { return []string{filepath.Join(b.dir, program)} }

// console is a terminal of Windows: a console without a window. It draws a screen by itself, and what Read gives are its changes.
type console struct {
	size    sync.Mutex
	handle  windows.Handle
	cols    int
	unix    bool // the program was built for Cygwin
	in, out *os.File
}

func (c *console) Read(p []byte) (int, error) { return c.out.Read(p) } //nolint:wrapcheck // an io.Reader

func (c *console) WriteString(text string) (int, error) {
	if !c.unix { // Ctrl+D ends the input elsewhere. Here it is Ctrl+Z at the beginning of a line, with Enter.
		text = strings.ReplaceAll(text, "\x04", "\x1a\r")
	}

	return io.WriteString(c.in, text) //nolint:wrapcheck // RunInTerminal stops then
}

func (c *console) resize(cols, rows int) {
	c.size.Lock()
	defer c.size.Unlock()
	c.cols = cols
	if c.handle != 0 {
		_ = windows.ResizePseudoConsole(c.handle, windows.Coord{X: int16(cols), Y: int16(rows)})
	}
}

var (
	title   = regexp.MustCompile("\x1b\\][^\a]*\a")
	forward = regexp.MustCompile("\x1b\\[(\\d*)C")
	moved   = regexp.MustCompile("\x1b\\[\\d+(?:;\\d*)?H")
	control = regexp.MustCompile("\x1b\\[[0-9;?]*[A-Za-z]")
)

// printed is the text in what the console drew. It ends a line that is as wide as the screen, and here it goes on.
func (c *console) printed(drawn string) string {
	drawn = title.ReplaceAllString(drawn, "")
	drawn = forward.ReplaceAllStringFunc(drawn, func(s string) string {
		n, _ := strconv.Atoi(forward.FindStringSubmatch(s)[1])

		return strings.Repeat(" ", max(n, 1))
	})
	drawn = control.ReplaceAllString(moved.ReplaceAllString(drawn, "\n"), "")
	c.size.Lock()
	defer c.size.Unlock()
	var text strings.Builder
	for line := range strings.Lines(strings.ReplaceAll(drawn, "\r\n", "\n")) {
		if whole := strings.TrimSuffix(line, "\n"); utf8.RuneCountInString(whole) == c.cols {
			line = whole
		}
		text.WriteString(line)
	}

	return text.String()
}

// ended closes the console, which hands over what it still has, and then Read comes to its end.
func (c *console) ended() {
	c.size.Lock()
	handle := c.handle
	c.handle = 0
	c.size.Unlock()
	if handle != 0 {
		go windows.ClosePseudoConsole(handle) // until all of it was read
	}
}

func (c *console) Close() error {
	c.ended()

	return errors.Join(c.in.Close(), c.out.Close())
}

// inTerminal starts a command of inGroup in a terminal of its own.
func inTerminal(ctx context.Context, cmd *exec.Cmd, cols, rows int) (terminal, error) {
	inRead, in, err1 := os.Pipe()
	out, outWrite, err2 := os.Pipe()
	if err := errors.Join(err1, err2); err != nil {
		return nil, err
	}
	c := &console{in: in, out: out, cols: cols, unix: slices.Contains(cmd.Env, unixMark)}
	err := windows.CreatePseudoConsole(windows.Coord{X: int16(cols), Y: int16(rows)}, windows.Handle(inRead.Fd()), windows.Handle(outWrite.Fd()), 0, &c.handle)
	_, _ = inRead.Close(), outWrite.Close() // the console has its own
	if err == nil {
		err = begin(cmd, func() error { return c.spawn(cmd) })
	}
	if err != nil {
		_ = c.Close()

		return nil, err
	}
	context.AfterFunc(ctx, func() { endGroup(cmd) }) // os/exec does it only for what it started itself

	return c, nil
}

// spawn is cmd.Start for a program whose terminal is this console, which os/exec cannot do.
func (c *console) spawn(cmd *exec.Cmd) error {
	attributes, err := windows.NewProcThreadAttributeList(1)
	if err != nil {
		return err //nolint:wrapcheck // the caller says what failed
	}
	defer attributes.Delete()
	if err := attributes.Update(windows.PROC_THREAD_ATTRIBUTE_PSEUDOCONSOLE, *(*unsafe.Pointer)(unsafe.Pointer(&c.handle)), unsafe.Sizeof(c.handle)); err != nil {
		return err //nolint:wrapcheck // the caller says what failed
	}
	// Without these a program whose app has its output somewhere else would print there.
	startup := windows.StartupInfoEx{ProcThreadAttributeList: attributes.List(), StartupInfo: windows.StartupInfo{Flags: windows.STARTF_USESTDHANDLES}}
	startup.Cb = uint32(unsafe.Sizeof(startup))
	made, err := create(cmd.Args, cmd.Dir, cmd.Env, windows.EXTENDED_STARTUPINFO_PRESENT|windows.CREATE_SUSPENDED, &startup.StartupInfo)
	if err != nil {
		return err
	}
	cmd.Process, err = os.FindProcess(int(made.ProcessId))
	_, _ = windows.CloseHandle(made.Thread), windows.CloseHandle(made.Process)

	return err //nolint:wrapcheck // the caller says what failed
}

// distinct keeps the last value of each variable, as os/exec does.
func distinct(env []string) []string {
	last := map[string]string{}
	for _, variable := range env {
		if name, _, ok := strings.Cut(variable, "="); ok && name != "" {
			last[strings.ToUpper(name)] = variable
		}
	}
	all := make([]string, 0, len(last))
	for _, variable := range last {
		all = append(all, variable)
	}
	slices.SortFunc(all, func(a, b string) int { return strings.Compare(strings.ToUpper(a), strings.ToUpper(b)) })

	return all
}

// waits are why the first thread of each process of a program does not go on, and nil when one of them does.
func waits(cmd *exec.Cmd) []uint32 {
	g := groupOf(cmd)
	if g == nil {
		return nil
	}
	mine := g.pids()
	all := make([]byte, 1<<20)
	for {
		var size uint32
		err := windows.NtQuerySystemInformation(windows.SystemProcessInformation, unsafe.Pointer(&all[0]), uint32(len(all)), &size)
		if err == nil {
			break
		}
		if !errors.Is(err, windows.STATUS_INFO_LENGTH_MISMATCH) || len(all) > 64<<20 {
			return nil
		}
		all = make([]byte, 2*len(all))
	}
	var found []uint32
	for at := uintptr(0); ; {
		p := (*windows.SYSTEM_PROCESS_INFORMATION)(unsafe.Pointer(&all[at]))
		if slices.Contains(mine, uint32(p.UniqueProcessID)) && p.NumberOfThreads > 0 {
			thread := (*struct { // SYSTEM_THREAD_INFORMATION
				_             [68]byte
				state, reason uint32
			})(unsafe.Pointer(&all[at+unsafe.Sizeof(*p)]))
			const waiting = 5
			if thread.state != waiting {
				return nil
			}
			found = append(found, thread.reason)
		}
		if p.NextEntryOffset == 0 {
			return found
		}
		at += uintptr(p.NextEntryOffset)
	}
}

// reads says whether a program waits for somebody to type. Then it waits for the system itself and not for a clock or another thread, and is seen so twice,
// since a file can take a moment too. What is built for Cygwin always waits for another thread, and is not told apart.
func reads(cmd *exec.Cmd) bool {
	const executive = 0
	if !slices.Contains(waits(cmd), executive) {
		return false
	}
	time.Sleep(10 * time.Millisecond)

	return slices.Contains(waits(cmd), executive)
}
