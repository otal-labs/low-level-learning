//go:build !windows

package store

import (
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"testing"
)

// Somebody looks into the file with another program while the app runs. Without the app's lock that program takes itself for the only one and
// deletes the log when it is done, and what is saved afterwards is gone if the app dies.
func TestOtherProgramsSeeThatTheFileIsInUse(t *testing.T) {
	const name = "OTHER_PROGRAM"
	if path := os.Getenv(name); path != "" { // a process does not see its own locks
		f, err := os.OpenFile(path, os.O_RDWR, 0)
		if err != nil {
			t.Fatal(err)
		}
		shared := syscall.Flock_t{Type: syscall.F_WRLCK, Start: 0x40000002, Len: 510} // where SQLite says that somebody reads
		if err := syscall.FcntlFlock(f.Fd(), syscall.F_GETLK, &shared); err != nil || shared.Type == syscall.F_UNLCK {
			t.Errorf("nobody seems to use it, %v", err)
		}

		return
	}
	path := filepath.Join(t.TempDir(), "data.db")
	s, _, err := Open(path, false)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	other := exec.Command(os.Args[0], "-test.run=^TestOtherProgramsSeeThatTheFileIsInUse$")
	other.Env = append(os.Environ(), name+"="+path)
	if out, err := other.CombinedOutput(); err != nil {
		t.Errorf("%s%v", out, err)
	}
}
