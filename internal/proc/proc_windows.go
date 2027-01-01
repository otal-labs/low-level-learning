package proc

import (
	"log"
	"os/exec"
	"sync"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

// endsWithApp has a program get no console window. Begin does the rest here.
func endsWithApp(cmd *exec.Cmd) { Quiet(cmd) }

// Quiet keeps a program from opening a console window of its own.
func Quiet(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: windows.CREATE_NO_WINDOW}
}

// job holds the programs that end with the app. Windows ends them when its last handle closes, which it does for an app that was killed too.
var job = sync.OnceValues(func() (windows.Handle, error) {
	h, err := windows.CreateJobObject(nil, nil)
	if err != nil {
		return 0, err //nolint:wrapcheck // Begin logs it
	}
	limits := windows.JOBOBJECT_EXTENDED_LIMIT_INFORMATION{
		BasicLimitInformation: windows.JOBOBJECT_BASIC_LIMIT_INFORMATION{LimitFlags: windows.JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE},
	}
	_, err = windows.SetInformationJobObject(h, windows.JobObjectExtendedLimitInformation, uintptr(unsafe.Pointer(&limits)), uint32(unsafe.Sizeof(limits)))

	return h, err //nolint:wrapcheck // Begin logs it
})

// Begin starts a program that ends with the app, with all that it starts itself.
// shortcut: what it starts in the moment before it is in the job stays outside, start it suspended when a program is that quick.
func Begin(cmd *exec.Cmd) error {
	if err := cmd.Start(); err != nil {
		return err //nolint:wrapcheck // as cmd.Start
	}
	h, err := job()
	if err == nil {
		var p windows.Handle
		if p, err = windows.OpenProcess(windows.PROCESS_SET_QUOTA|windows.PROCESS_TERMINATE, false, uint32(cmd.Process.Pid)); err == nil {
			err = windows.AssignProcessToJobObject(h, p)
			_ = windows.CloseHandle(p)
		}
	}
	if err != nil {
		log.Printf("%s may stay when the app ends: %v", cmd.Path, err)
	}

	return nil
}

// libraries says where a program finds those that came with it, for its environment. Windows looks beside the program.
func libraries(string) []string { return nil }
