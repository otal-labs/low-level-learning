//go:build !windows

package toolchain

import (
	"fmt"
	"os"
	"os/exec"
	"syscall"
	"time"

	"github.com/creack/pty"
	"golang.org/x/sys/unix"
)

// tooLarge is the signal that ends a program which writes more into a file than it may.
const tooLarge = syscall.SIGXFSZ

// inGroup puts a command in its own process group, all of which ends with it.
func inGroup(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Cancel = func() error { return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL) }
	cmd.WaitDelay = 5 * time.Second // for the rest of its output, which a busy computer may take seconds to hand over
}

// inTerminal starts a command of inGroup in a terminal of its own.
func inTerminal(cmd *exec.Cmd, size *pty.Winsize) (*os.File, error) {
	// A terminal belongs to a session, and the leader of a session leads a process group already.
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true, Setctty: true}

	return pty.StartWithSize(cmd, size) //nolint:wrapcheck // RunInTerminal says what failed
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
