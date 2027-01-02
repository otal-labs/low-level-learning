package toolchain

import (
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// folders is how the name of a program's folder begins. The process of the app that made it comes next.
const folders = "lesson-"

// Clear ends the programs and removes the folders of apps that were killed before they could, and with own those of this one, which
// is quitting.
func Clear(own bool) {
	all, _ := filepath.Glob(filepath.Join(temporary(), folders+"*-*"))
	for _, dir := range all {
		app, _, _ := strings.Cut(strings.TrimPrefix(filepath.Base(dir), folders), "-")
		pid, err := strconv.Atoi(app)
		if err != nil || pid == os.Getpid() && !own {
			continue
		}
		if pid != os.Getpid() && runs(pid) {
			continue
		}
		endAll(dir)
		_ = os.RemoveAll(dir)
	}
}

// endRest ends what a program left running: its process group, and what went out of that to stay, such as a daemon.
func (b *Built) endRest(cmd *exec.Cmd) {
	if cmd.Process != nil {
		endGroup(cmd)
		forget(cmd)
	}
	endAll(b.dir)
}

// endAll kills every process that runs in a program's folder or has it in the environment it was started with. One may make another
// while it looks, so it looks until there is none.
func endAll(dir string) {
	for range 50 {
		found := false
		for _, pid := range inFolder(dir) {
			found = pid != os.Getpid() && end(pid) || found
		}
		if !found {
			return
		}
		time.Sleep(2 * time.Millisecond)
	}
}
