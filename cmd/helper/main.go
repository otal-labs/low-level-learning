// Command helper runs in the app's own Linux system on Windows, see internal/distro. scripts/helper.ts builds it into the app.
package main

import (
	"os"
	"os/signal"
	"path/filepath"
	"syscall"

	"github.com/otal-labs/low-level-learning/internal/distro"
)

func main() {
	signal.Ignore(syscall.SIGPIPE, syscall.SIGHUP) // an app that was killed is no reason to leave the learner's programs running
	home, err := os.UserHomeDir()
	if err != nil {
		home = "/tmp"
	}
	folder := filepath.Join(home, ".local", "share", "lessons")
	_ = os.MkdirAll(folder, 0o700)
	distro.Serve(os.Stdin, os.Stdout, folder, filepath.Join(folder, "live.log"))
}
