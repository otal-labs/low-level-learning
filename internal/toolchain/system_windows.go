package toolchain

import (
	"errors"
	"os"
	"os/exec"
	"syscall"

	"github.com/creack/pty"

	"github.com/otal-labs/low-level-learning/curriculum"
)

// notYet is the answer of everything here that needs a compiler or a terminal.
const notYet = "Programs cannot be compiled and run on Windows yet"

// tooLarge is the signal that ends a program which writes more into a file than it may. Windows has none.
const tooLarge = syscall.Signal(-1)

var compilers = map[curriculum.Language][]string{curriculum.C: {"gcc.exe"}, curriculum.Cpp: {"g++.exe"}}

// asText has GCC say everything as text, as on Linux.
var asText = []string{
	"-fdiagnostics-plain-output", "-fno-diagnostics-show-option",
	"-fdiagnostics-show-caret", "-fdiagnostics-show-line-numbers", "-fdiagnostics-column-unit=byte",
}

const makeProgram, cmakeProgram = "make.exe", "cmake.exe"

// Missing says what has to be installed before anything can be compiled, empty when nothing.
func Missing() string { return notYet }

// install says how to get a tool.
func install(tool string) string { return tool }

// inGroup puts a command in its own process group, all of which ends with it.
func inGroup(*exec.Cmd) {}

// inTerminal starts a command of inGroup in a terminal of its own.
func inTerminal(*exec.Cmd, *pty.Winsize) (*os.File, error) { return nil, errors.New(notYet) }

// endGroup ends what is left of the group of a command.
func endGroup(*exec.Cmd) {}

// end ends a process. It is false when there is none that it may end.
func end(int) bool { return false }

// runs says whether there is a process with this number. Nothing that a program left is cleared as long as it always says so.
func runs(int) bool { return true }

// asWritten opens a terminal that passes on what is printed as it is, without a \r in front of each \n.
func asWritten() (screen, tty *os.File, err error) { return nil, nil, errors.New(notYet) }

// limitedBuild is what to put in front of a compiler, make or cmake.
func limitedBuild() []string { return nil }

// bounds are the limits a program gets when it starts, and how it is started.
func bounds([]byte) (limit, start string) { return "", "app" }

// launch is the command that starts the program with its limits.
func (b *Built) launch() []string { return []string{b.start} }

// guard looks after a program that runs, where the system has no limit for it. It gives a function that says why it ended the program, empty
// when it did not.
func guard(int) func() string { return func() string { return "" } }

// inFolder are the processes that run in a program's folder or have it in the environment they were started with.
func inFolder(string) []int { return nil }

// worked is how long a process has had the processor, with all its threads, in hundredths of a second.
func worked(int) int { return 0 }

// reads says whether a process is inside of a read from its standard input.
func reads(int) bool { return false }
