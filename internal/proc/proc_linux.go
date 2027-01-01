package proc

import (
	"os/exec"
	"syscall"
)

// endsWithApp has the system end a program when the app is gone, also when it crashed.
func endsWithApp(cmd *exec.Cmd) {
	// The kernel sends this when the thread that started it ends, and Go keeps its threads.
	cmd.SysProcAttr = &syscall.SysProcAttr{Pdeathsig: syscall.SIGKILL}
}

// libraries says where a program finds those that came with it, for its environment.
func libraries(folder string) []string { return []string{"LD_LIBRARY_PATH=" + folder} }
