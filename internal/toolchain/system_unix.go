//go:build !windows

package toolchain

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"syscall"
	"time"

	"github.com/creack/pty"
	"golang.org/x/sys/unix"
)

// program is the name of what is built.
const program = "app"

// tooLarge is the signal that ends a program which writes more into a file than it may.
const tooLarge = syscall.SIGXFSZ

// inGroup puts a command in its own process group, all of which ends with it.
func inGroup(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Cancel = func() error { return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL) }
	cmd.WaitDelay = 5 * time.Second // for the rest of its output, which a busy computer may take seconds to hand over
}

// start starts a command of inGroup.
func start(cmd *exec.Cmd) error { return cmd.Start() } //nolint:wrapcheck // the caller says what failed

// forget lets go of a group whose command has ended.
func forget(*exec.Cmd) {}

// screen is a terminal of the system.
type screen struct{ *os.File }

func (s screen) resize(cols, rows int) {
	_ = pty.Setsize(s.File, &pty.Winsize{Cols: uint16(cols), Rows: uint16(rows)})
}

func (s screen) printed(read string) string { return read }

func (s screen) ended() { _ = s.SetReadDeadline(time.Now().Add(time.Second)) }

// inTerminal starts a command of inGroup in a terminal of its own.
func inTerminal(_ context.Context, cmd *exec.Cmd, cols, rows int) (terminal, error) {
	// A terminal belongs to a session, and the leader of a session leads a process group already.
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true, Setctty: true}

	tty, err := pty.StartWithSize(cmd, &pty.Winsize{Cols: uint16(cols), Rows: uint16(rows)})
	if err != nil {
		return nil, err //nolint:wrapcheck // RunInTerminal says what failed
	}

	return screen{tty}, nil
}

// endGroup ends what is left of the group of a command.
func endGroup(cmd *exec.Cmd) { _ = syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL) }

// end ends a process. It is false when there is none that it may end.
func end(pid int) bool { return syscall.Kill(pid, syscall.SIGKILL) == nil }

// runs says whether there is a process with this number.
func runs(pid int) bool {
	err := syscall.Kill(pid, 0)

	return err == nil || err == syscall.EPERM //nolint:errorlint // it is returned as it is
}

// asWritten opens a terminal that passes on what is printed as it is, without a \r in front of each \n.
func asWritten() (screen, tty *os.File, err error) {
	screen, tty, err = pty.Open()
	if err != nil {
		return nil, nil, fmt.Errorf("open a terminal for the program: %w", err)
	}
	mode, err := unix.IoctlGetTermios(int(tty.Fd()), getMode)
	if err == nil {
		mode.Oflag &^= unix.OPOST
		err = unix.IoctlSetTermios(int(tty.Fd()), setMode, mode)
	}
	if err != nil {
		_, _ = screen.Close(), tty.Close()

		return nil, nil, fmt.Errorf("set up a terminal for the program: %w", err)
	}

	return screen, tty, nil
}

// ending is the exit code, as a shell says it, and the signal that ended a program.
func ending(cmd *exec.Cmd) (int, syscall.Signal) {
	state := cmd.ProcessState
	if status, ok := state.Sys().(syscall.WaitStatus); ok && status.Signaled() {
		return 128 + int(status.Signal()), status.Signal()
	}

	return state.ExitCode(), 0
}

// withoutFolders takes the folder of a program out of what a tool says.
func withoutFolders(text, dir string) string { return strings.ReplaceAll(text, dir+"/", "") }

// surroundings are more variables with which a tool or a program starts.
func surroundings(string) []string { return nil }

// Clangd is the program for live help where it came with the app, and empty where it is a download.
const Clangd = ""

// HasTerminal says whether the app has a terminal of its own to open. Here the system has one.
const HasTerminal = false

// Terminal opens it.
func Terminal(string) error { return nil }

// betweenThreads has the compiler look for mistakes between threads.
var betweenThreads = []string{"-fsanitize=thread"}

// targetOf is what more the compiler has to be told for a program.
func targetOf(Program) []string { return nil }

// marks are what has to be known about a program when it starts.
func marks(Program) []string { return nil }

// otherSteps are the commands that build a program when one of the compiler alone does not do it.
func (b *Built) otherSteps(Program, []string) [][]string { return nil }

// limitedBuild is what to put in front of a compiler, make or cmake.
func limitedBuild() []string {
	return []string{"/bin/sh", "-c", fmt.Sprintf(`{ ulimit -f %d; ulimit -v %d; } 2>/dev/null; exec "$@"`, buildFileMB<<10*blocks, buildMemoryMB<<10), "build"}
}

// launch is the command that starts the program with its limits.
func (b *Built) launch() []string {
	command, more := crowd()
	// The system may keep a limit lower already. Setting it fails then, and says so in front of the program's own output.
	return append(command, "/bin/sh", "-c", "{ "+b.limit+more+"} 2>/dev/null; exec "+b.start+` "$@"`, "app")
}
