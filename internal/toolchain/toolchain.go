// Package toolchain compiles and runs the learner's C and C++ with the system's GCC.
package toolchain

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"time"
	"unicode/utf16"

	"github.com/otal-labs/low-level-learning/curriculum"
)

// Limits of one build and one check.
const (
	buildTimeout = 60 * time.Second
	checkTimeout = 10 * time.Second
	maxOutput    = 256 << 10
	// maxFileKB bounds a file the program writes, memoryMB what it may use.
	maxFileKB, memoryMB = 64 << 10, 1024
	// maxProcesses is how many processes and threads the program may have, and allMemoryMB what they may use together.
	maxProcesses, allMemoryMB = 256, 4096
	// moreProcesses is for a computer without scopes. The limit there counts everything the learner runs, and with little room a
	// browser that opens beside a right program would make it fail: a sanitizer needs a thread of its own at the end.
	moreProcesses = 2048
	// buildFileMB and buildMemoryMB bound the compiler, which a large array or a template without an end can make fill the computer.
	buildFileMB, buildMemoryMB = 1024, 4096
)

// watched is what the compilers are asked to warn about.
var watched = []string{"-Wall", "-Wextra", "-pthread"}

// Flags are the compiler of a language and what decides which code is right. They are also for who reads the code without building it.
func Flags(language curriculum.Language) []string {
	return slices.Concat(compilers[language], watched)
}

// Program is what the learner wrote and how to build it.
type Program struct {
	Language curriculum.Language
	// Files are the sources and headers by their path.
	Files map[string]string
	// Build and Sanitizer are those of curriculum.Exercise.
	Build, Sanitizer string
	// First is for a lesson of the first stage, where nobody has heard of a pointer yet.
	First bool
}

// Diagnostic is one message of the compiler or a sanitizer.
type Diagnostic struct {
	// File is empty and Line 0 when it belongs to no place in the learner's files.
	File string `json:"file"`
	Line int    `json:"line"`
	// Column counts UTF-16 units from 1, as the editor does. 0 is the whole line.
	Column int `json:"column"`
	// Severity is "error", "warning" or "note".
	Severity string `json:"severity"`
	Message  string `json:"message"`
	// MarkLine and MarkColumn are where the mistake is, when the compiler noticed it only later. 0 is the same place.
	MarkLine   int `json:"markLine"`
	MarkColumn int `json:"markColumn"`

	code string // clang's name for the warning
}

// Built is a compiled program in its own folder. Close removes it.
type Built struct {
	// OK is false when it did not compile.
	OK          bool
	Diagnostics []Diagnostic
	// Log is what make, cmake or the linker printed, which has no structure.
	Log string
	// Plain says in one sentence what the first error means, or the first warning, empty when that is not sure.
	Plain string
	// At is the message that Plain is about. Its line is 0 for the linker's, which names none.
	At Diagnostic

	dir   string
	build string // how it was built: empty, "make" or "cmake"
	first bool
	files map[string]string // the learner's
	bared map[string]string // the same without comments, once they were needed
	env   []string          // the sanitizers' options
	limit string            // for the shell that starts it
	start string            // the program, for the same shell

	patience time.Duration // how long a check may take

	// Away is the program when it was built in another system, which then does what the methods here do.
	Away Away
}

// Away is a program in another system.
type Away interface {
	Run(ctx context.Context, stdin string, args ...string) (Outcome, error)
	Check(ctx context.Context, checks []curriculum.Check) ([]CheckResult, error)
	RunInTerminal(ctx context.Context, input func() (Input, error), output func([]byte) error, waits func(), idles func(idle bool)) (Ended, error)
	Close()
}

// Elsewhere builds programs in another system, on a computer that cannot do it itself. It is set before anything is built, and nil otherwise.
var Elsewhere func(context.Context, Program) (*Built, error)

// Close removes the program and its folder.
func (b *Built) Close() {
	if b.Away != nil {
		b.Away.Close()

		return
	}
	_ = os.RemoveAll(b.dir)
}

// temporary is the system's folder for such things, by its real name: on macOS it is a link, and what runs there says where it leads.
func temporary() string {
	dir := os.TempDir()
	if real, err := filepath.EvalSymlinks(dir); err == nil {
		return real
	}

	return dir
}

// Folder makes a folder for a program. Clear finds it when the app could not remove it.
func Folder() (string, error) {
	dir, err := os.MkdirTemp(temporary(), folders+strconv.Itoa(os.Getpid())+"-")
	if err != nil {
		return "", fmt.Errorf("make a folder for the program: %w", err)
	}

	return dir, nil
}

// Build compiles a program. Code that does not compile is no error.
func Build(ctx context.Context, p Program) (*Built, error) {
	if Elsewhere != nil {
		return Elsewhere(ctx, p)
	}
	if missing := Missing(); missing != "" {
		return nil, errors.New(missing)
	}
	dir, err := Folder()
	if err != nil {
		return nil, err
	}
	b := &Built{dir: dir, build: p.Build, first: p.First, files: map[string]string{}, bared: map[string]string{}, patience: checkTimeout}
	if err := b.make(ctx, p); err != nil {
		b.Close()

		return nil, err
	}
	b.Plain, b.At = b.inPlainWords()
	b.limits(p.Language)

	return b, nil
}

func (b *Built) make(ctx context.Context, p Program) error {
	var sources []string
	for name, text := range p.Files {
		if !filepath.IsLocal(name) {
			return fmt.Errorf("%q is not a file name", name)
		}
		b.files[filepath.Clean(name)] = text
		full := filepath.Join(b.dir, name)
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			return fmt.Errorf("write the program: %w", err)
		}
		if err := os.WriteFile(full, []byte(text), 0o644); err != nil {
			return fmt.Errorf("write the program: %w", err)
		}
		if ext := filepath.Ext(name); ext == ".c" || ext == ".cpp" {
			sources = append(sources, name)
		}
	}
	slices.Sort(sources)
	ctx, cancel := context.WithTimeout(ctx, buildTimeout)
	defer cancel()
	switch p.Build {
	case "":
		return b.compile(ctx, p, sources)
	case "make":
		return b.steps(ctx, []string{makeProgram, "--no-print-directory"})
	case "cmake":
		return b.steps(ctx, []string{cmakeProgram, "-S", ".", "-B", "build", "-DCMAKE_RUNTIME_OUTPUT_DIRECTORY=" + b.dir},
			[]string{cmakeProgram, "--build", "build"})
	}

	return fmt.Errorf("there is no build called %q", p.Build)
}

func (b *Built) compile(ctx context.Context, p Program, sources []string) error {
	compiler := compilers[p.Language]
	if compiler == nil || len(sources) == 0 {
		return errors.New("there is nothing to compile")
	}
	sanitize := "-fsanitize=address,undefined"
	if p.Sanitizer == "thread" {
		sanitize = "-fsanitize=thread"
	}
	// No sanitizer of GCC sees a variable that was never filled, and by luck it is often 0. With the pattern it never is.
	args := slices.Concat(compiler[1:], watched, []string{
		"-g", "-fno-omit-frame-pointer", sanitize, "-fno-sanitize-recover=all",
		"-ftrivial-auto-var-init=pattern",
		"-o", "app",
	}, asText, sources, []string{"-lm"})
	out, ok, err := b.command(ctx, compiler[0], args...)
	if err != nil {
		return err
	}
	b.OK = ok
	b.Diagnostics, b.Log = b.messages(out)

	return nil
}

// has says whether a file is the learner's.
func (b *Built) has(file string) bool {
	_, own := b.files[file]

	return own
}

// requiredFrom is a line that led to the message after it, and around is every line that only says where that is.
var (
	requiredFrom = regexp.MustCompile(`^([^\s:]+):(\d+):(\d+):   required from `)
	around       = regexp.MustCompile(`^(In file included from | +from |[^\s:]+: (In|At) .+:$|[^\s:]+:(\d+:)+   \S|compilation terminated\.$| *(\d+|\+\+\+)? \||\.{6}$|(cc1|cc1plus|<built-in>): note: |\d+ (warning|error)s?( and \d+ errors?)? generated\.$)`)
)

// messages reads what GCC says, and returns what the linker and others say between or after that as it is. An error in a header of the
// library, where a template was given something it cannot use, moves to the learner's line that led there.
func (b *Built) messages(out string) ([]Diagnostic, string) {
	var found []Diagnostic
	var rest strings.Builder
	var led *Diagnostic
	for line := range strings.Lines(out) {
		text := strings.TrimSuffix(line, "\n")
		if m := requiredFrom.FindStringSubmatch(text); m != nil && led == nil {
			if file := filepath.Clean(m[1]); b.has(file) {
				led = &Diagnostic{File: file}
				led.Line, led.Column = b.place(file, m[2], m[3])
			}
		}
		m := textMessage.FindStringSubmatch(text)
		if m == nil {
			if !around.MatchString(text) {
				rest.WriteString(line)
			}

			continue
		}
		d := Diagnostic{File: filepath.Clean(m[1]), Severity: m[4], Message: m[5]}
		d.Line, d.Column = b.place(d.File, m[2], m[3])
		if isClang {
			if d.Message, d.code = splitCode(d.Message); b.followsClang(found, d) {
				continue
			}
		}
		if strings.HasPrefix(d.Message, "in expansion of macro ") && len(found) > 0 && b.has(d.File) {
			last := &found[len(found)-1] // a mistake in a macro is where the macro is used
			last.File, last.Line, last.Column = d.File, d.Line, d.Column

			continue
		}
		if d.Severity == "error" && !b.has(d.File) && led != nil {
			d.File, d.Line, d.Column = led.File, led.Line, led.Column
		}
		if d.Severity != "note" {
			led = nil
		}
		found = append(found, d)
	}

	return found, strings.TrimSpace(rest.String())
}

// place reads a line and GCC's place in it, which counts bytes.
func (b *Built) place(file, line, bytes string) (int, int) {
	at, _ := strconv.Atoi(line)
	place, _ := strconv.Atoi(bytes) // some messages have none

	return at, column(b.files[file], at, place)
}

func (b *Built) steps(ctx context.Context, steps ...[]string) error {
	for _, step := range steps {
		out, ok, err := b.command(ctx, step[0], step[1:]...)
		b.Log += chatter.ReplaceAllString(out, "")
		b.Diagnostics = slices.Concat(b.Diagnostics, b.inText(out), b.inBuildFiles(out))
		if err != nil || !ok {
			return err
		}
	}
	info, err := os.Stat(filepath.Join(b.dir, "app"))
	if err != nil {
		b.Log += "\nThe build made no program called app.\n"

		return nil
	}
	if info.Mode()&0o111 == 0 { // what is only compiled can be called app too
		b.Log += "\nThe file app is not a program.\n"

		return nil
	}
	b.OK = true

	return nil
}

func (b *Built) command(ctx context.Context, name string, args ...string) (out string, ok bool, err error) {
	if _, err := os.Stat(name); errors.Is(err, fs.ErrNotExist) {
		tool := filepath.Base(name)

		return "", false, errors.New("this lesson needs " + tool + ", which is not on this computer yet. " + install(tool))
	}
	command := slices.Concat(limitedBuild(), []string{name}, args)
	cmd := exec.CommandContext(ctx, command[0], command[1:]...)
	cmd.Dir = b.dir
	cmd.Env = append(os.Environ(), "LC_ALL=C.UTF-8", "TMPDIR="+b.dir) // what a stopped compiler leaves goes with the folder
	inGroup(cmd)
	data, err := cmd.CombinedOutput()
	if errors.Is(ctx.Err(), context.DeadlineExceeded) {
		return "", false, errors.New("the compiler was not done after a minute and was stopped")
	}
	if ctx.Err() != nil {
		return "", false, fmt.Errorf("the compiler was stopped: %w", ctx.Err())
	}
	var exit *exec.ExitError
	if err != nil && !errors.As(err, &exit) {
		return "", false, fmt.Errorf("start %s: %w", filepath.Base(name), err)
	}

	return strings.ReplaceAll(string(data), b.dir+"/", ""), err == nil, nil
}

// column turns a place in a line that counts bytes into the editor's.
func column(text string, line, bytes int) int {
	lines := strings.Split(text, "\n")
	if line < 1 || line > len(lines) || bytes < 1 || bytes > len(lines[line-1])+1 {
		return bytes
	}

	return len(utf16.Encode([]rune(lines[line-1][:bytes-1]))) + 1
}

// screenColumn does the same for a message that is text, which counts what a screen shows, with a tab stop every 8.
// shortcut: characters that take two places on a screen count as one, until a lesson with a Makefile has Chinese in it.
func screenColumn(text string, line, place int) int {
	lines := strings.Split(text, "\n")
	if line < 1 || line > len(lines) {
		return place
	}
	units, shown := 0, 0
	for _, r := range lines[line-1] {
		if shown >= place-1 {
			break
		}
		if shown++; r == '\t' {
			shown = (shown + 7) / 8 * 8
		}
		units += utf16.RuneLen(r)
	}

	return units + 1
}

var textMessage = regexp.MustCompile(`(?m)^([^\s:]+):(\d+):(?:(\d+):)? (?:fatal )?(error|warning|note): (.+)$`)

// inText finds GCC's messages in what make and cmake pass on, those about the learner's files.
func (b *Built) inText(out string) []Diagnostic {
	var found []Diagnostic
	for _, m := range textMessage.FindAllStringSubmatch(out, -1) {
		if file := filepath.Clean(m[1]); b.has(file) {
			d := Diagnostic{File: file, Severity: m[4], Message: m[5]}
			d.Line, _ = strconv.Atoi(m[2])
			place, _ := strconv.Atoi(m[3])
			if d.Column = screenColumn(b.files[file], d.Line, place); isClang {
				d.Column = column(b.files[file], d.Line, place)
				d.Message, d.code = splitCode(d.Message)
			}
			found = append(found, d)
		}
	}

	return found
}

// limits decides how the program is kept from filling the computer.
func (b *Built) limits(language curriculum.Language) {
	memory := strconv.Itoa(memoryMB)
	options := "color=never:strip_path_prefix=" + b.dir + "/"
	address := options + ":detect_stack_use_after_return=1:hard_rss_limit_mb=" + memory + ":max_allocation_size_mb=" + memory
	thread := options + ":halt_on_error=1:hard_rss_limit_mb=" + memory
	if language == curriculum.Cpp {
		thread += ":handle_abort=1"
		address += ":handle_abort=1" // the only way to the line of an uncaught exception or a library's assertion
	}
	b.env = []string{"ASAN_OPTIONS=" + address, "UBSAN_OPTIONS=" + options + ":print_stacktrace=1", "TSAN_OPTIONS=" + thread}
	program, _ := os.ReadFile(filepath.Join(b.dir, "app"))
	b.limit, b.start = bounds(program)
}

// Command is the program with its limits, for the caller to give it a terminal or pipes. Its folder is its working
// directory.
func (b *Built) Command(ctx context.Context, args ...string) *exec.Cmd {
	command := append(b.launch(), args...)
	cmd := exec.CommandContext(ctx, command[0], command[1:]...)
	cmd.Dir = b.dir
	cmd.Env = append(os.Environ(), b.env...)
	inGroup(cmd)

	return cmd
}

// Outcome is how a run with pipes went.
type Outcome struct {
	Stdout string `json:"stdout"`
	// Stderr has the sanitizers' reports.
	Stderr   string `json:"stderr"`
	ExitCode int    `json:"exitCode"`
	TimedOut bool   `json:"timedOut"`
	// Cut is true when it printed more than was kept, and was stopped for it.
	Cut bool `json:"cut"`

	signal  syscall.Signal // what ended it, 0 when it ended by itself
	waited  bool           // it did next to nothing until the time was over
	stopped string         // why guard ended it
}

// Run runs the program once, without a screen. What it prints goes into a terminal all the same: into a pipe it would be kept back, and a
// crash would take with it what the learner saw before the same crash in their own run.
func (b *Built) Run(ctx context.Context, stdin string, args ...string) (Outcome, error) {
	if b.Away != nil {
		return b.Away.Run(ctx, stdin, args...)
	}
	ctx, cancel := context.WithTimeout(ctx, b.patience)
	defer cancel()
	cmd := b.Command(ctx, args...)
	stdout, stderr := &limited{full: cancel}, &limited{full: cancel}
	screen, tty, err := asWritten()
	if err != nil {
		return Outcome{}, err
	}
	defer screen.Close()
	cmd.Stdin, cmd.Stdout, cmd.Stderr = strings.NewReader(stdin), tty, stderr
	err = cmd.Start()
	_ = tty.Close()
	if err != nil {
		return Outcome{}, fmt.Errorf("run the program: %w", err)
	}
	ended := guard(cmd.Process.Pid)
	printed := make(chan struct{})
	go func() {
		defer close(printed)
		_, _ = io.Copy(stdout, screen) // ends with EIO once nobody has the terminal open any more
	}()
	err = cmd.Wait()
	b.endRest(cmd)
	_ = screen.SetReadDeadline(time.Now().Add(time.Second))
	<-printed
	out := Outcome{
		Stdout: stdout.kept.String(), Stderr: strings.ReplaceAll(stderr.kept.String(), b.dir+"/", ""),
		Cut:      stdout.cut || stderr.cut,
		TimedOut: errors.Is(ctx.Err(), context.DeadlineExceeded),
		stopped:  ended(),
	}
	out.ExitCode, out.signal = ending(cmd.ProcessState)
	out.waited = out.TimedOut && cmd.ProcessState.UserTime()+cmd.ProcessState.SystemTime() < b.patience/20
	var exit *exec.ExitError
	if err != nil && !errors.As(err, &exit) && ctx.Err() == nil && !errors.Is(err, exec.ErrWaitDelay) && !errors.Is(err, syscall.EPIPE) {
		return out, fmt.Errorf("run the program: %w", err)
	}

	return out, nil
}

// ending is the exit code, as a shell says it, and the signal that ended a program.
func ending(state *os.ProcessState) (int, syscall.Signal) {
	if status, ok := state.Sys().(syscall.WaitStatus); ok && status.Signaled() {
		return 128 + int(status.Signal()), status.Signal()
	}

	return state.ExitCode(), 0
}

// limited keeps the beginning of what is written and calls full when there is more.
type limited struct {
	kept bytes.Buffer // not embedded: its ReadFrom would go around Write
	full func()
	cut  bool
}

func (l *limited) Write(p []byte) (int, error) {
	if room := maxOutput - l.kept.Len(); len(p) > room {
		l.kept.Write(p[:room])
		l.cut = true
		l.full()

		return len(p), nil
	}

	return l.kept.Write(p)
}

// CheckResult is one check of an exercise.
type CheckResult struct {
	Check   curriculum.Check `json:"check"`
	Passed  bool             `json:"passed"`
	Outcome Outcome          `json:"outcome"`
	// Plain says in a sentence why it failed.
	Plain string `json:"plain"`
	// At is the message that Plain is about after a crash: the crash, or the warning that had told of it.
	At   Diagnostic `json:"at"`
	Miss Miss       `json:"miss"`
	// Report is where in the learner's files it was stopped.
	Report []Diagnostic `json:"report"`
}

// Check runs the checks of an exercise in their order. One that ran into the time limit is the last: a loop that never ends does so in
// the others too, and each would take as long.
func (b *Built) Check(ctx context.Context, checks []curriculum.Check) ([]CheckResult, error) {
	if b.Away != nil {
		return b.Away.Check(ctx, checks)
	}
	results := make([]CheckResult, 0, len(checks))
	for _, check := range checks {
		out, err := b.Run(ctx, check.Stdin, check.Args...)
		if err = errors.Join(err, ctx.Err()); err != nil {
			return nil, err
		}
		report := b.Report(out.Stderr)
		passed := out.ExitCode == 0 && !out.TimedOut && !out.Cut && Same(out.Stdout, check.Stdout) &&
			len(report) == 0 // a child process can crash and its parent not look
		result := CheckResult{Check: check, Passed: passed, Outcome: out}
		if !passed {
			result.Outcome.Stdout = visible(out.Stdout)
			if says, at := b.account(report); says != "" {
				result.Miss, result.Plain, result.At = Crashed, says, at
			} else {
				result.Miss, result.Plain = verdict(result.Outcome, check.Stdout)
			}
		}
		result.Report = b.taught(report)
		results = append(results, result)
		if out.TimedOut {
			break
		}
	}

	return results, nil
}

// Same compares output without spaces at the end of lines and empty lines at the end.
func Same(a, b string) bool { return tidy(a) == tidy(b) }

func tidy(s string) string {
	lines := strings.Split(s, "\n")
	for i := range lines {
		lines[i] = strings.TrimRight(lines[i], " \t\r")
	}

	return strings.TrimRight(strings.Join(lines, "\n"), "\n")
}

// visible gives characters without a picture one, such as the \0 of a string that was printed too. Two outputs would look the same
// otherwise and still differ.
func visible(s string) string {
	return strings.Map(func(r rune) rune {
		switch {
		case r == '\n' || r == '\t':
			return r
		case r < ' ':
			return '\u2400' + r
		case r == 0x7f:
			return '\u2421'
		}

		return r
	}, s)
}
