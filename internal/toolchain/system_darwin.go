package toolchain

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"
	"unsafe"

	"github.com/ebitengine/purego"
	"golang.org/x/sys/unix"

	"github.com/otal-labs/low-level-learning/curriculum"
)

// compilers are Apple's, from the command line tools of Xcode. Its library checks with a message only when it is asked to debug, and up to Xcode 16
// std::jthread is there only for those who take what is not finished.
var compilers = map[curriculum.Language][]string{
	curriculum.C:   {"/usr/bin/clang", "-std=gnu17"},
	curriculum.Cpp: {"/usr/bin/clang++", "-std=gnu++20", "-fsized-deallocation", "-D_LIBCPP_ENABLE_EXPERIMENTAL", "-D_LIBCPP_HARDENING_MODE=_LIBCPP_HARDENING_MODE_DEBUG"},
}

// asText has clang say everything as text, without the code below a message. The names of the warnings stay, for clangInPlainWords.
var asText = append([]string{"-fno-color-diagnostics", "-fno-caret-diagnostics"}, ClangFlags...)

const (
	makeProgram      = "/usr/bin/make"
	getMode, setMode = unix.TIOCGETA, unix.TIOCSETA
	// blocks are what `ulimit -f` counts 1 KB as. /bin/sh is an old bash here.
	blocks = 1
)

// cmakeProgram does not come with the system. Homebrew has a folder for each kind of processor, and CMake's own installer uses the older one.
var cmakeProgram = func() string {
	const old = "/usr/local/bin/cmake"
	if _, err := os.Stat(old); err == nil || runtime.GOARCH == "amd64" {
		return old
	}

	return "/opt/homebrew/bin/cmake"
}()

// Missing says what has to be installed before anything can be compiled, empty when nothing. /usr/bin/clang is there without the tools too,
// and only asks for them.
func Missing() string {
	if exec.Command("/usr/bin/xcode-select", "-p").Run() != nil {
		return "There is no compiler on this computer yet, and your programs need one. Open a terminal, type “xcode-select --install”, press Enter, and say yes in the window that opens. Then try again"
	}

	return ""
}

// install says how to get a tool.
func install(tool string) string {
	return "Open a terminal, type “brew install " + tool + "” and press Enter. Then try again"
}

// bounds are the limits a program gets in the shell that starts it, and how it is started. The system has none for memory: see guard.
func bounds([]byte) (limit, start string) {
	return "ulimit -c 0; ulimit -f " + strconv.Itoa(maxFileKB*blocks) + "; ", "./app"
}

// crowd is what keeps a program from filling the computer with processes: a limit for the shell. It counts everything the learner runs.
func crowd() (command []string, limit string) {
	return nil, "ulimit -u " + strconv.Itoa(len(mine())+maxProcesses) + "; "
}

// mine are the processes of the learner.
func mine() []unix.KinfoProc {
	all, _ := unix.SysctlKinfoProcSlice("kern.proc.uid", os.Getuid())

	return all
}

// guard looks after a program that runs, since the system has no limit for its memory. It gives a function that says why it ended the program, empty
// when it did not.
func guard(cmd *exec.Cmd) func() string {
	pid := cmd.Process.Pid
	stop, over := make(chan struct{}), make(chan struct{})
	why := ""
	go func() {
		defer close(over)
		for {
			select {
			case <-stop:
				return
			case <-time.After(50 * time.Millisecond):
			}
			all := family(pid)
			sum := uint64(0)
			for _, member := range all {
				_, memory := usage(member)
				if sum += memory; memory > memoryMB<<20 {
					why = fmt.Sprintf("It used more than %d MB of memory.", memoryMB)
				}
			}
			switch {
			case why != "":
			case sum > allMemoryMB<<20:
				why = fmt.Sprintf("Its processes used more than %d MB of memory.", allMemoryMB)
			case len(all) > maxProcesses:
				why = fmt.Sprintf("It started more than %d processes.", maxProcesses)
			default:
				continue
			}
			for _, member := range all {
				end(member)
			}

			return
		}
	}()

	return func() string {
		close(stop)
		<-over

		return why
	}
}

// family is a process with all that it started and that they did.
func family(pid int) []int {
	all := mine()
	in := map[int32]bool{int32(pid): true}
	for grew := true; grew; {
		grew = false
		for _, p := range all {
			if !in[p.Proc.P_pid] && (in[p.Eproc.Ppid] || p.Eproc.Pgid == int32(pid)) {
				in[p.Proc.P_pid], grew = true, true
			}
		}
	}
	found := make([]int, 0, len(in))
	for member := range in {
		found = append(found, int(member))
	}

	return found
}

// system are the functions of libproc, which say what a process does.
var system = sync.OnceValue(func() (s struct {
	info  func(pid, flavor int32, arg uint64, buffer unsafe.Pointer, size int32) int32
	usage func(pid, flavor int32, buffer unsafe.Pointer) int32
	ticks func(buffer unsafe.Pointer) int32
}) {
	lib, err := purego.Dlopen("/usr/lib/libSystem.B.dylib", purego.RTLD_NOW|purego.RTLD_GLOBAL)
	if err != nil {
		panic(err) // every program here has it
	}
	purego.RegisterLibFunc(&s.info, lib, "proc_pidinfo")
	purego.RegisterLibFunc(&s.usage, lib, "proc_pid_rusage")
	purego.RegisterLibFunc(&s.ticks, lib, "mach_timebase_info")

	return s
})

// usage is how long a process has had the processor, and the memory that is its own, in bytes. Both are 0 for one that is gone.
func usage(pid int) (worked time.Duration, memory uint64) {
	var u struct { // rusage_info_v0
		_                                            [16]byte
		user, system, _, _, _, _, _, footprint, _, _ uint64
	}
	if system().usage(int32(pid), 0, unsafe.Pointer(&u)) != 0 {
		return 0, 0
	}
	var unit struct{ numer, denom uint32 }
	system().ticks(unsafe.Pointer(&unit))

	return time.Duration((u.user + u.system) * uint64(unit.numer) / uint64(max(unit.denom, 1))), u.footprint
}

// inFolder are the processes that run in a program's folder or have it in the environment they were started with.
func inFolder(dir string) []int {
	var found []int
	for _, p := range mine() {
		pid := int(p.Proc.P_pid)
		const zombie = 5
		if p.Proc.P_stat == zombie {
			continue
		}
		started, _ := unix.SysctlRaw("kern.procargs2", pid) // what it was called with and its environment
		var folders struct {                                // proc_vnodepathinfo
			_    [152]byte
			path [1024]byte
			_    [1176]byte
		}
		const vnodePaths = 9
		system().info(int32(pid), vnodePaths, 0, unsafe.Pointer(&folders), int32(unsafe.Sizeof(folders)))
		if bytes.Contains(started, []byte(dir+"/")) || strings.HasPrefix(unix.ByteSliceToString(folders.path[:])+"/", dir+"/") {
			found = append(found, pid)
		}
	}

	return found
}

// worked is how long a process has had the processor, with all its threads, in hundredths of a second.
func worked(cmd *exec.Cmd) int {
	took, _ := usage(cmd.Process.Pid)

	return int(took / (10 * time.Millisecond))
}

// looked is when a process was last found to be working, and whether it was looked into since.
type looked struct {
	worked time.Duration
	still  int
}

var (
	looks   = map[int]looked{}
	looksMu sync.Mutex
	// reading is a list of calls that ends in a read of the system, with nothing below it.
	reading = regexp.MustCompile(`(?m)\b(?:read|__read_nocancel)  \(in libsystem_kernel\.dylib\)`)
)

// reads says whether a process is inside of a read. Nothing tells that here but its list of calls, and to get that takes a second. So it is asked for once,
// when the process has done nothing for three looks, and again only after it worked.
func reads(cmd *exec.Cmd) bool {
	pid := cmd.Process.Pid
	now, _ := usage(pid)
	looksMu.Lock()
	l := looks[pid]
	if l.worked != now {
		l = looked{worked: now}
	}
	l.still++
	looks[pid] = l
	looksMu.Unlock()
	if l.still != 3 {
		return false
	}
	out, _ := exec.Command("/usr/bin/sample", strconv.Itoa(pid), "0.01", "-mayDie").Output()

	return reading.Match(out)
}
