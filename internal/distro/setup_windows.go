package distro

import (
	"bufio"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"

	"github.com/otal-labs/low-level-learning/internal/file"
	"github.com/otal-labs/low-level-learning/internal/proc"
	"github.com/otal-labs/low-level-learning/internal/tools"
)

const (
	lxss = `Software\Microsoft\Windows\CurrentVersion\Lxss`
	// firstBuild is the first Windows with WSL 2 in it: Windows 10, version 2004.
	firstBuild = 19041
	// permitTimeout is how long installing WSL may take, with the question of Windows in it.
	permitTimeout = 30 * time.Minute
)

// Setup gets the app's own Linux system onto this computer, and WSL before it.
type Setup struct {
	// Machine is what runs there.
	Machine *Machine

	name, folder, logs string // the system's name, where it is on the disk, and what setting it up said
	changed            func()
	ctx                context.Context //nolint:containedctx // ends with the app
	cancel             context.CancelFunc
	works              sync.WaitGroup

	mu     sync.Mutex
	status Status
}

// notes is what the app remembers about its Linux system.
type notes struct {
	// Done is true once the setup went through to its end.
	Done bool `json:"done"`
	// Helper is the SHA-256 of the helper that is in there.
	Helper string `json:"helper"`
	// GoOn is true when the learner wanted the system and the computer had to restart first.
	GoOn bool `json:"goOn"`
}

// New looks at this computer. name is what the system will be called, and folder a folder of the app's alone for it.
func New(name, folder, logs string, changed func()) *Setup {
	s := &Setup{name: name, folder: folder, logs: logs, changed: changed}
	s.ctx, s.cancel = context.WithCancel(context.Background())
	s.Machine = &Machine{Start: s.start, Missing: s.missing}
	s.status = s.look()

	return s
}

func (s *Setup) notesFile() string { return filepath.Join(s.folder, "notes.json") }

func (s *Setup) notes() (n notes) {
	_, _ = file.Read(s.notesFile(), &n) // a damaged one only has it set up again

	return n
}

func (s *Setup) note(change func(*notes)) {
	n := s.notes()
	change(&n)
	if err := errors.Join(os.MkdirAll(s.folder, 0o700), file.Write(s.notesFile(), n)); err != nil {
		log.Print(err)
	}
}

// Status is how far it is.
func (s *Setup) Status() Status {
	s.mu.Lock()
	defer s.mu.Unlock()

	return s.status
}

func (s *Setup) set(now Status) {
	now.Terminal = now.State == Ready
	s.mu.Lock()
	same := s.status == now
	s.status = now
	s.mu.Unlock()
	if !same {
		s.changed()
	}
}

func (s *Setup) missing() string {
	switch now := s.Status(); now.State {
	case Ready:
		return ""
	case Working:
		return "Your programs can run in a few minutes. Home shows how far it is"
	case Never:
		return strings.TrimSuffix(now.Error, ".")
	default:
		return "Your programs need one more part before they can run. Home says what it is and gets it"
	}
}

// look says what this computer has. It starts nothing: the wsl.exe of a Windows without WSL waits for a key.
func (s *Setup) look() Status {
	switch {
	case windows.RtlGetVersion().BuildNumber < firstBuild:
		return Status{State: Never, Error: tooOld}
	case wsl() == "" || !platform() && !restartWaits():
		return Status{State: NoWSL}
	case !platform():
		return Status{State: Restart}
	case !s.notes().Done || !s.registered():
		return Status{State: NoLinux}
	}

	return Status{State: Ready, Terminal: true}
}

// wsl is the path of the real wsl.exe, empty without one. That in System32 is there always and can only install.
func wsl() string {
	places := []string{filepath.Join(os.Getenv("ProgramW6432"), "WSL")}
	if k, err := registry.OpenKey(registry.LOCAL_MACHINE, lxss+`\MSI`, registry.QUERY_VALUE|registry.WOW64_64KEY); err == nil {
		defer k.Close()
		if set, _, err := k.GetStringValue("InstallLocation"); err == nil {
			places = append([]string{set}, places...)
		}
	}
	for _, place := range places {
		exe := filepath.Join(place, "wsl.exe")
		if _, err := os.Stat(exe); err == nil && filepath.IsAbs(exe) {
			return exe
		}
	}

	return ""
}

// platform says whether Windows can run virtual machines now. Its service comes with the restart after they were switched on.
func platform() bool { return keyExists(`SYSTEM\CurrentControlSet\Services\vmcompute`) }

func restartWaits() bool {
	return keyExists(`SOFTWARE\Microsoft\Windows\CurrentVersion\Component Based Servicing\RebootPending`)
}

func keyExists(path string) bool {
	k, err := registry.OpenKey(registry.LOCAL_MACHINE, path, registry.QUERY_VALUE|registry.WOW64_64KEY)
	if err == nil {
		_ = k.Close()
	}

	return err == nil
}

// registered says whether WSL knows the system, and that it is ours: somebody may have one with the same name.
func (s *Setup) registered() bool {
	ours, _ := s.find()

	return ours
}

func (s *Setup) find() (ours, others bool) {
	all, err := registry.OpenKey(registry.CURRENT_USER, lxss, registry.ENUMERATE_SUB_KEYS)
	if err != nil {
		return false, false
	}
	defer all.Close()
	names, _ := all.ReadSubKeyNames(-1)
	for _, name := range names {
		k, err := registry.OpenKey(registry.CURRENT_USER, lxss+`\`+name, registry.QUERY_VALUE)
		if err != nil {
			continue
		}
		called, _, _ := k.GetStringValue("DistributionName")
		base, _, _ := k.GetStringValue("BasePath")
		_ = k.Close()
		if !strings.EqualFold(called, s.name) {
			continue
		}
		if strings.EqualFold(strings.TrimPrefix(base, `\\?\`), filepath.Join(s.folder, "disk")) {
			ours = true
		} else {
			others = true
		}
	}

	return ours, others
}

// command is wsl.exe with its messages in UTF-8 and without a window.
func command(ctx context.Context, args ...string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, wsl(), args...)
	cmd.Env = append(os.Environ(), "WSL_UTF8=1")
	cmd.WaitDelay = 3 * time.Second
	proc.Quiet(cmd)

	return cmd
}

func (s *Setup) inside(ctx context.Context, user string, program ...string) *exec.Cmd {
	return command(ctx, append([]string{"-d", s.name, "-u", user, "--cd", "/", "--exec"}, program...)...)
}

// Begin goes on after a restart that the setup needed, and otherwise has the helper ready for the first program.
func (s *Setup) Begin() {
	s.works.Go(func() {
		switch s.Status().State {
		case Ready:
			if err := s.Machine.Connect(s.ctx); err != nil && s.ctx.Err() == nil {
				log.Print(err) // whoever runs a program hears of it
			}
			s.changed()
		case NoLinux:
			if s.notes().GoOn {
				s.Install()
			}
		default:
		}
	})
}

// Install does what is missing. It returns at once, and changed tells the rest.
func (s *Setup) Install() {
	s.mu.Lock()
	from := s.status.State
	if from != NoWSL && from != NoLinux {
		s.mu.Unlock()

		return
	}
	s.status = Status{State: Working, Step: "Looking at this computer", Done: -1}
	s.mu.Unlock()
	s.changed()
	s.works.Go(func() {
		err := s.room()
		if err == nil && from == NoWSL {
			err = s.permit()
		}
		now := s.look()
		if err == nil && now.State == NoLinux {
			s.note(func(n *notes) { n.GoOn = false }) // it is not tried again and again at every start
			err = s.linux()
			now = s.look()
		}
		switch {
		case s.ctx.Err() != nil:
			return
		case err != nil:
			log.Print(err)
			now.Error = err.Error()
		case now.State == Restart:
			s.note(func(n *notes) { n.GoOn = true })
		case now.State == NoWSL:
			now.Error = "Windows could not install its part. Restart the computer and try again. If that does not help, install all updates of Windows first."
		}
		s.set(now)
	})
}

// room says whether there is enough of it on the disk.
func (s *Setup) room() error {
	if err := os.MkdirAll(s.folder, 0o700); err != nil {
		return fmt.Errorf("make a folder for the Linux system: %w", err)
	}
	path, err := windows.UTF16PtrFromString(s.folder)
	if err != nil {
		return err //nolint:wrapcheck // cannot be
	}
	var free uint64
	if windows.GetDiskFreeSpaceEx(path, &free, nil, nil) == nil && free < needBytes {
		return errors.New(full)
	}

	return nil
}

// virtual says whether the processor can run virtual machines. Once something does, Windows may not say so of the processor any more.
func (s *Setup) virtual() bool {
	const firmware = 21
	if on, _, _ := windows.NewLazySystemDLL("kernel32.dll").NewProc("IsProcessorFeaturePresent").Call(firmware); on != 0 {
		return true
	}
	cmd := exec.CommandContext(s.ctx, "powershell.exe", "-NoProfile", "-Command", "(Get-CimInstance Win32_ComputerSystem).HypervisorPresent")
	proc.Quiet(cmd)
	out, _ := cmd.Output()

	return strings.TrimSpace(string(out)) != "False" // nobody is told that it is off when that is not sure
}

// permit has Windows install WSL, which asks for an administrator.
func (s *Setup) permit() error {
	if !s.virtual() {
		return errors.New(noVirtual)
	}
	s.set(Status{State: Working, Step: "Looking for the internet", Done: -1})
	ctx, cancel := context.WithTimeout(s.ctx, 20*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodHead, baseURL, http.NoBody)
	if err != nil {
		return err //nolint:wrapcheck // cannot be
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		log.Print(err)

		return errors.New(offline)
	}
	_ = resp.Body.Close()
	exe := wsl()
	if exe == "" {
		system, err := windows.GetSystemDirectory()
		if err != nil {
			return err //nolint:wrapcheck // cannot be
		}
		exe = filepath.Join(system, "wsl.exe")
	}
	if _, err := os.Stat(exe); err != nil {
		return errors.New("this Windows has no WSL to install yet. Install all updates of Windows, and try again")
	}
	s.set(Status{State: Working, Step: "Windows asks for your permission, and then installs its part. This takes a few minutes", Done: -1})

	return s.asAdministrator(exe, "--install --no-distribution")
}

// shellExecuteInfo is SHELLEXECUTEINFOW.
type shellExecuteInfo struct {
	size, mask                        uint32
	window                            uintptr
	verb, file, parameters, directory *uint16
	show                              int32
	instance, list                    uintptr
	class                             *uint16
	key                               uintptr
	hotKey                            uint32
	icon                              uintptr
	process                           windows.Handle
}

// asAdministrator runs a program after Windows has asked whether it may, and waits for its end. It has a console that nobody sees: the
// wsl.exe of Windows refuses to install without one.
func (s *Setup) asAdministrator(exe, parameters string) error {
	text := func(t string) *uint16 { p, _ := windows.UTF16PtrFromString(t); return p }
	const closeProcess, noAsync = 0x40, 0x100
	info := shellExecuteInfo{mask: closeProcess | noAsync, verb: text("runas"), file: text(exe), parameters: text(parameters), show: windows.SW_HIDE}
	info.size = uint32(unsafe.Sizeof(info))
	if ok, _, err := windows.NewLazySystemDLL("shell32.dll").NewProc("ShellExecuteExW").Call(uintptr(unsafe.Pointer(&info))); ok == 0 {
		log.Printf("%s %s: %v", exe, parameters, err)
		if errors.Is(err, windows.ERROR_CANCELLED) {
			return errors.New(refused)
		}

		return errors.New("Windows did not start its installer. Restart the computer and try again") //nolint:staticcheck // a sentence for the learner
	}
	defer windows.CloseHandle(info.process) //nolint:errcheck // it has ended
	for begun := time.Now(); ; {
		event, _ := windows.WaitForSingleObject(info.process, 500)
		switch {
		case event == windows.WAIT_OBJECT_0:
			var code uint32
			_ = windows.GetExitCodeProcess(info.process, &code)
			log.Printf("%s %s ended with %d", exe, parameters, int32(code))

			return nil // what is there now says more than the code
		case s.ctx.Err() != nil:
			return s.ctx.Err() //nolint:wrapcheck // the app ends
		case time.Since(begun) > permitTimeout:
			return errors.New("Windows is not done after half an hour. Restart the computer and try again") //nolint:staticcheck // a sentence for the learner
		}
	}
}

// linux makes the app's own system.
func (s *Setup) linux() error {
	said, err := os.Create(filepath.Join(s.logs, "linux.log"))
	if err != nil {
		return fmt.Errorf("write down what happens: %w", err)
	}
	defer said.Close()
	ours, others := s.find()
	if others {
		return fmt.Errorf("there is a Linux system called %s already that is not the app's. Rename or remove it, and try again", s.name)
	}
	step := func(text string, done float64) { s.set(Status{State: Working, Step: text, Done: done}) }
	step("Downloading Linux", 0)
	base := filepath.Join(s.folder, "base.tar.gz")
	defer os.Remove(base)
	if err := tools.Download(s.ctx, baseURL, baseSHA, base, func(n int64) {
		step("Downloading Linux", float64(n*50/baseBytes)/500) // not for every little piece
	}); err != nil {
		fmt.Fprintln(said, err)
		if errors.Is(err, windows.ERROR_DISK_FULL) {
			return errors.New(full)
		}

		return errors.New(offline)
	}
	step("Starting Linux", 0.1)
	if ours { // one that did not get to its end, or the learner would not be here
		if out, err := command(s.ctx, "--unregister", s.name).CombinedOutput(); err != nil {
			fmt.Fprintf(said, "%s\n", out)
		}
	}
	s.note(func(n *notes) { *n = notes{} })
	// WSL opens a window about itself when its first system starts, and nobody asked for that here.
	if k, _, err := registry.CreateKey(registry.CURRENT_USER, lxss, registry.QUERY_VALUE|registry.SET_VALUE); err == nil {
		if _, _, err := k.GetIntegerValue("OOBEComplete"); err != nil {
			_ = k.SetDWordValue("OOBEComplete", 1)
		}
		_ = k.Close()
	}
	if out, err := command(s.ctx, "--import", s.name, filepath.Join(s.folder, "disk"), base, "--version", "2").CombinedOutput(); err != nil {
		fmt.Fprintf(said, "%s\n%v\n", out, err)

		return errors.New(why(string(out)))
	}
	if err := s.script(said, step); err != nil {
		return err
	}
	if err := s.put(s.ctx); err != nil {
		return err
	}
	_ = command(s.ctx, "--terminate", s.name).Run() // it reads its settings when it starts
	s.note(func(n *notes) { n.Done = true })
	s.set(Status{State: Ready})
	if err := s.Machine.Connect(s.ctx); err != nil {
		return err
	}

	return nil
}

// script runs setup.sh.
func (s *Setup) script(said io.Writer, step func(string, float64)) error {
	// All of it is read before anything begins, or a program in it could take the rest for its own input.
	cmd := s.inside(s.ctx, "root", "/bin/sh", "-c", "cat > /root/setup.sh && exec sh /root/setup.sh < /dev/null")
	cmd.Stdin = strings.NewReader(strings.ReplaceAll(setupScript, "\r", ""))
	tail := &last{}
	cmd.Stderr = io.MultiWriter(said, tail)
	out, err := cmd.StdoutPipe()
	if err != nil {
		return err //nolint:wrapcheck // cannot be
	}
	if err := proc.Begin(cmd); err != nil {
		return fmt.Errorf("start Linux: %w", err)
	}
	var f follow
	for lines := bufio.NewScanner(out); lines.Scan(); {
		step(f.line(lines.Text()))
	}
	if err = cmd.Wait(); err == nil {
		return nil
	}
	fmt.Fprintln(said, err)
	var exit *exec.ExitError
	if errors.As(err, &exit) && exit.ExitCode() == 10 {
		return errors.New(offline)
	}

	return errors.New(why(string(tail.data)))
}

// last keeps the end of what is written to it.
type last struct{ data []byte }

func (l *last) Write(p []byte) (int, error) {
	l.data = append(l.data, p...)
	l.data = l.data[max(0, len(l.data)-4000):]

	return len(p), nil
}

// put gives the system the helper of this version of the app.
func (s *Setup) put(ctx context.Context) error {
	program, err := helperProgram()
	if err != nil {
		return err
	}
	sum := sha256.Sum256(program)
	id := hex.EncodeToString(sum[:])
	if s.notes().Helper == id {
		return nil
	}
	cmd := s.inside(ctx, "root", "/bin/sh", "-c", "cat > /opt/lessons/$$ && chmod 755 /opt/lessons/$$ && mv /opt/lessons/$$ /opt/lessons/helper")
	cmd.Stdin = strings.NewReader(string(program))
	if out, err := cmd.CombinedOutput(); err != nil {
		log.Printf("put the helper: %v %s", err, out)

		return errors.New(why(string(out)))
	}
	s.note(func(n *notes) { n.Helper = id })

	return nil
}

// start starts the helper, which ends with the app: its input closes then, and the job of proc ends wsl.exe.
func (s *Setup) start(ctx context.Context) (io.Reader, io.WriteCloser, error) {
	if err := s.put(ctx); err != nil {
		return nil, nil, err
	}
	logFile, err := os.Create(filepath.Join(s.logs, "helper.log"))
	if err != nil {
		return nil, nil, fmt.Errorf("write down what the helper says: %w", err)
	}
	defer logFile.Close() // it has its own after the start
	cmd := s.inside(s.ctx, "learner", "/opt/lessons/helper")
	cmd.Stderr = logFile
	in, err1 := cmd.StdinPipe()
	out, err2 := cmd.StdoutPipe()
	if err := errors.Join(err1, err2); err != nil {
		return nil, nil, err
	}
	if err := proc.Begin(cmd); err != nil {
		return nil, nil, fmt.Errorf("start Linux: %w", err)
	}
	done := &ends{Reader: out, over: make(chan struct{})}
	go func() {
		<-done.over // its output has to be read to the end first
		if err := cmd.Wait(); err != nil {
			log.Printf("the helper ended: %v", err)
		}
	}()

	return done, in, nil
}

// ends tells when everything was read.
type ends struct {
	io.Reader

	over chan struct{}
	once sync.Once
}

func (e *ends) Read(p []byte) (int, error) {
	n, err := e.Reader.Read(p)
	if err != nil {
		e.once.Do(func() { close(e.over) })
	}

	return n, err //nolint:wrapcheck // the reader's own
}

// Restart restarts the computer, and has Windows open the app again after that.
func (s *Setup) Restart() error {
	if exe, err := os.Executable(); err == nil {
		if k, _, err := registry.CreateKey(registry.CURRENT_USER, `Software\Microsoft\Windows\CurrentVersion\RunOnce`, registry.SET_VALUE); err == nil {
			_ = k.SetStringValue(s.name, `"`+exe+`"`)
			_ = k.Close()
		}
	}
	cmd := exec.Command("shutdown.exe", "/r", "/t", "2")
	proc.Quiet(cmd)
	if out, err := cmd.CombinedOutput(); err != nil {
		log.Printf("restart: %v %s", err, out)

		return errors.New("the computer did not restart. Restart it yourself, and open the app again")
	}

	return nil
}

// Terminal opens a terminal of the learner's in the Linux system.
func (s *Setup) Terminal(ctx context.Context) error {
	if err := s.Machine.Connect(ctx); err != nil {
		return err
	}
	// As from the Start menu: a program that Go starts has an input that is empty, and the terminal would end at once.
	exe, err1 := windows.UTF16PtrFromString(wsl())
	args, err2 := windows.UTF16PtrFromString("-d " + s.name + " --cd ~") // quotes would be taken for a part of the name
	if err := errors.Join(err1, err2); err != nil {
		return err
	}
	if err := windows.ShellExecute(0, nil, exe, args, nil, windows.SW_SHOWNORMAL); err != nil {
		return fmt.Errorf("open a terminal: %w", err)
	}

	return nil
}

// Close ends what goes on. A setup that is cut off begins anew the next time.
func (s *Setup) Close() {
	s.cancel()
	s.works.Wait()
	s.Machine.Close()
}
