package toolchain

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"syscall"

	"golang.org/x/sys/unix"

	"github.com/otal-labs/low-level-learning/curriculum"
)

// compilers belong to the system: sanitizers need the C library's headers, which come with them.
var compilers = map[curriculum.Language][]string{
	curriculum.C:   {"/usr/bin/gcc", "-std=gnu17"},
	curriculum.Cpp: {"/usr/bin/g++", "-std=gnu++20", "-D_GLIBCXX_ASSERTIONS"},
}

// asText has GCC say everything as text, since each way to get it as data is missing in some version or says less: JSON ended with GCC 15, and
// SARIF has no caret. With the code below a message it also says where an #include that is missing belongs. messages leaves the code out.
var asText = []string{
	"-fdiagnostics-plain-output", "-fno-diagnostics-show-option",
	"-fdiagnostics-show-caret", "-fdiagnostics-show-line-numbers", "-fdiagnostics-column-unit=byte",
}

const (
	makeProgram, cmakeProgram = "/usr/bin/make", "/usr/bin/cmake"
	getMode, setMode          = unix.TCGETS, unix.TCSETS
	// blocks are what `ulimit -f` counts 1 KB as.
	blocks = 2
)

// Missing says what has to be installed before anything can be compiled, empty when nothing.
func Missing() string {
	for _, c := range compilers {
		if _, err := os.Stat(c[0]); err != nil {
			return "There is no compiler on this computer yet, and your programs need one. " + install("")
		}
	}

	return ""
}

// install says how to get a tool, and with an empty one the compilers and their sanitizers.
func install(tool string) string {
	for _, manager := range []struct{ path, command, compilers string }{
		{"/usr/bin/apt", "sudo apt install ", "build-essential"},
		{"/usr/bin/pacman", "sudo pacman -S ", "gcc"},
		{"/usr/bin/dnf", "sudo dnf install ", "gcc-c++ libasan libubsan libtsan"},
	} {
		if _, err := os.Stat(manager.path); err != nil {
			continue
		}
		if tool == "" {
			tool = manager.compilers
		}

		return "Open a terminal, type “" + manager.command + tool + "” and press Enter. Then try again"
	}
	if tool == "" {
		tool = "GCC and G++"
	}

	return "Install " + tool + " with the package manager of your system"
}

// bounds are the limits a program gets in the shell that starts it, and how it is started.
func bounds(made []byte) (limit, start string) {
	limit, start = "ulimit -c 0; ulimit -f "+strconv.Itoa(maxFileKB*blocks)+"; ", "./app"
	// These two reserve terabytes of addresses, which ulimit would refuse.
	switch {
	case bytes.Contains(made, []byte("__tsan_init")):
		start = "/usr/bin/setarch -R ./app" // GCC's ThreadSanitizer refuses some of the random addresses of newer kernels
	case !bytes.Contains(made, []byte("__asan_init")):
		limit += "ulimit -v " + strconv.Itoa(memoryMB<<10) + "; "
	}

	return limit, start
}

// crowd is what keeps a program from filling the computer with processes: a command to start it with, or a limit for the shell.
func crowd() (command []string, limit string) {
	if scopes() {
		return slices.Clone(scope), ""
	}

	most := strconv.Itoa(threads() + moreProcesses)

	return nil, "ulimit -u " + most + " || ulimit -p " + most + "; " // bash has the one and dash the other
}

// scope starts a program in a control group of its own, whose limits count only that program and what it starts. systemd-run then
// becomes the program, so its process, its terminal and its exit code are the program's.
var scope = []string{
	"/usr/bin/systemd-run", "--user", "--scope", "--quiet", "--collect", "-p", "TasksMax=" + strconv.Itoa(maxProcesses),
	"-p", "MemoryMax=" + strconv.Itoa(allMemoryMB) + "M", "-p", "MemorySwapMax=0", "--",
}

// scopes says whether that works here. It needs systemd and a session of the learner's.
var scopes = sync.OnceValue(func() bool {
	return exec.Command(scope[0], append(slices.Clone(scope[1:]), "/bin/true")...).Run() == nil
})

// threads counts what the learner has running already.
func threads() int {
	n := 0
	tasks, _ := filepath.Glob("/proc/[0-9]*/task/[0-9]*")
	for _, task := range tasks {
		if info, err := os.Stat(task); err == nil && info.Sys().(*syscall.Stat_t).Uid == uint32(os.Getuid()) {
			n++
		}
	}

	return n
}

// guard looks after a program that runs, where the system has no limit for it. It gives a function that says why it ended the program, empty
// when it did not. Here the limits are the system's.
func guard(*exec.Cmd) func() string { return func() string { return "" } }

// inFolder are the processes that run in a program's folder or have it in the environment they were started with.
func inFolder(dir string) []int {
	var found []int
	processes, _ := filepath.Glob("/proc/[0-9]*")
	for _, process := range processes {
		env, _ := os.ReadFile(process + "/environ") // empty for one that ended and for those of others
		cwd, _ := os.Readlink(process + "/cwd")
		if !bytes.Contains(env, []byte(dir+"/")) && !strings.HasPrefix(cwd+"/", dir+"/") {
			continue
		}
		if pid, err := strconv.Atoi(filepath.Base(process)); err == nil {
			found = append(found, pid)
		}
	}

	return found
}

// worked is how long a process has had the processor, with all its threads, in hundredths of a second.
// shortcut: without the programs it started, count its control group when a lesson lets one of them work for long.
func worked(cmd *exec.Cmd) int {
	stat, _ := os.ReadFile(fmt.Sprintf("/proc/%d/stat", cmd.Process.Pid))
	_, rest, _ := strings.Cut(string(stat), ") ")
	sum := 0
	if fields := strings.Fields(rest); len(fields) > 12 {
		for _, field := range fields[11:13] {
			n, _ := strconv.Atoi(field)
			sum += n
		}
	}

	return sum
}

// reads says whether a process is inside of a read from its standard input. A program that cannot be looked into does not.
func reads(cmd *exec.Cmd) bool {
	call, err := os.ReadFile(fmt.Sprintf("/proc/%d/syscall", cmd.Process.Pid))

	return err == nil && strings.HasPrefix(string(call), fmt.Sprintf("%d 0x0 ", syscall.SYS_READ))
}
