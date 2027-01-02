package toolchain

import (
	"context"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/otal-labs/low-level-learning/curriculum"
)

func build(t *testing.T, language curriculum.Language, code string) *Built {
	t.Helper()
	b, err := Build(t.Context(), Program{Language: language, Files: map[string]string{"main." + string(language): code}})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(b.Close)

	return b
}

// Each message has to lead to the place in the editor, whoever says it and however it counts.
func TestEveryKindOfMessageLeadsToItsPlace(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		program Program
		want    Diagnostic
	}{
		"a template of the library": {Program{Language: curriculum.Cpp, Files: map[string]string{
			"main.cpp": "#include <algorithm>\n#include <list>\nint main() {\n    std::list<int> l{2, 1};\n    std::sort(l.begin(), l.end());\n}\n",
		}}, Diagnostic{File: "main.cpp", Line: 5, Column: map[bool]int{false: 14, true: 10}[isClang]}},
		"a macro of one's own": {Program{Language: curriculum.C, Files: map[string]string{
			"main.c": "#define TWICE(x) ((x) + missing)\nint main(void) {\n    return TWICE(1);\n}\n",
		}}, Diagnostic{File: "main.c", Line: 3, Column: 12}},
		"a header in another folder": {Program{Language: curriculum.C, Files: map[string]string{
			"src/main.c": "#include \"../include/a.h\"\nint main(void) { return 0; }\n", "include/a.h": "int a(wrong x);\n",
		}}, Diagnostic{File: "include/a.h", Line: 1, Column: 7}},
		"make, which counts a tab as 8": {Program{Language: curriculum.C, Build: "make", Files: map[string]string{
			"Makefile": "app: main.c\n\tcc -o app main.c\n", "main.c": "int main(void) {\n\treturn sizeof(\"é\") + missing;\n}\n",
		}}, Diagnostic{File: "main.c", Line: 2, Column: 23}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			b, err := Build(t.Context(), c.program)
			if err != nil {
				t.Fatal(err)
			}
			defer b.Close()
			if len(b.Diagnostics) == 0 {
				t.Fatal(b.Log)
			}
			if d := b.Diagnostics[0]; d.File != c.want.File || d.Line != c.want.Line || d.Column != c.want.Column || d.Severity != "error" {
				t.Errorf("the message is %+v", d)
			}
		})
	}
}

func TestTheCompilerIsLimited(t *testing.T) {
	t.Parallel()
	b := build(t, curriculum.C, "static int a[700000000] = {1};\nint main(void) { return a[5]; }\n") // 2.8 GB
	if b.OK || !strings.Contains(b.Log, "limit") {
		t.Errorf("built %v, %q", b.OK, b.Log)
	}
}

func TestLinkerErrorIsInTheLog(t *testing.T) {
	t.Parallel()
	b := build(t, curriculum.C, "int other(void);\nint main(void) { return other(); }\n")
	if b.OK || !linkerMissing.MatchString(b.Log) && !appleMissing.MatchString(b.Log) && !otherMissing.MatchString(b.Log) || strings.Contains(b.Log, "/tmp/") {
		t.Errorf("built %v, log %q", b.OK, b.Log)
	}
}

func TestRunsAreStopped(t *testing.T) {
	t.Parallel()
	for name, code := range map[string]string{
		"prints without end": `#include <stdio.h>
int main(void) { for (;;) puts("again"); }`,
		"leaves a child holding its output": `#include <unistd.h>
int main(void) { if (fork() == 0) sleep(60); return 0; }`,
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			begun := time.Now()
			if _, err := build(t, curriculum.C, code).Run(t.Context(), ""); err != nil {
				t.Error(err)
			}
			if took := time.Since(begun); took > 8*time.Second {
				t.Errorf("it took %s to stop", took)
			}
		})
	}
}

// A program that forgets a first value must not pass its checks on the days when the memory happens to be zero.
func TestAForgottenFirstValueIsNeverZero(t *testing.T) {
	t.Parallel()
	b := build(t, curriculum.Cpp, "#include <iostream>\nstruct Summary { int people; };\nint main() {\n    Summary s;\n    std::cout << s.people << \"\\n\";\n}\n")
	out, err := b.Run(t.Context(), "")
	if err != nil {
		t.Fatal(err)
	}
	if want := map[bool]string{false: "-16843010", true: "-1431655766"}[isClang]; !Same(out.Stdout, want) {
		t.Errorf("printed %q", out.Stdout)
	}
}

func TestFilesStayInTheFolder(t *testing.T) {
	t.Parallel()
	if _, err := Build(t.Context(), Program{Language: curriculum.C, Files: map[string]string{"../main.c": ""}}); err == nil {
		t.Error("wrote outside of the folder")
	}
}

func TestChecksAreHonest(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		code, printed string
		passed        bool
	}{
		"spaces at the end do not matter": {`#include <stdio.h>
int main(void) { puts("ok  \n"); return 0; }`, "ok  \n\n", true},
		"an exit code that says it failed counts": {`#include <stdio.h>
int main(void) { puts("ok"); return 3; }`, "ok\n", false},
		"a child that crashed counts": {`#include <stdio.h>
#include <stdlib.h>
#include <sys/wait.h>
#include <unistd.h>
int main(void) {
    if (fork() == 0) { int *p = malloc(4); free(p); return *p; }
    wait(NULL);
    puts("ok");
    return 0;
}`, "ok\n", false},
		"what makes the difference can be seen": {`#include <stdio.h>
int main(void) { fwrite("ok", 1, 3, stdout); return 0; }`, "ok␀", false},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			if runtime.GOOS == "windows" && strings.Contains(c.code, "fork()") {
				t.Skip("nothing looks for mistakes with memory in a program that forks there")
			}
			got, err := build(t, curriculum.C, c.code).Check(t.Context(), []curriculum.Check{{Stdout: "ok\n"}})
			if err != nil || got[0].Passed != c.passed || got[0].Outcome.Stdout != c.printed {
				t.Errorf("%+v, %v", got, err)
			}
		})
	}
}

// A loop without an end is in every check, and each would take as long again.
func TestChecksEndWithTheFirstThatDoesNot(t *testing.T) {
	t.Parallel()
	b := build(t, curriculum.C, "#include <stdio.h>\nint main(void) { int n = 0; scanf(\"%d\", &n); while (n) {} puts(\"ok\"); return 0; }")
	b.patience = 5 * time.Second // enough for a right one on a busy computer
	ok, stuck := curriculum.Check{Stdin: "0", Stdout: "ok"}, curriculum.Check{Stdin: "1", Stdout: "ok"}
	got, err := b.Check(t.Context(), []curriculum.Check{ok, stuck, stuck, ok})
	if err != nil || len(got) != 2 || !got[0].Passed || !got[1].Outcome.TimedOut {
		t.Errorf("%+v, %v", got, err)
	}
	ctx, stop := context.WithTimeout(t.Context(), time.Second)
	defer stop()
	if got, err := b.Check(ctx, []curriculum.Check{stuck}); !errors.Is(err, context.DeadlineExceeded) || got != nil {
		t.Errorf("stopped by the learner: %+v, %v", got, err)
	}
}

// A daemon leaves its process group, so the end of that is not its end.
func TestNothingRunsOn(t *testing.T) {
	t.Parallel()
	const code = "#include <stdio.h>\n#include <unistd.h>\nint main(void) { if (daemon(0, 0) != 0) return 1; sleep(60); }"
	left := func(b *Built) int { return len(inFolder(b.dir)) } // that it finds them is TestWhatAKilledAppLeftIsCleared
	b := build(t, curriculum.C, code)
	if _, err := b.Run(t.Context(), ""); err != nil || left(b) > 0 {
		t.Errorf("after a check %d run on, %v", left(b), err)
	}
	if _, err := b.RunInTerminal(t.Context(), func() (Input, error) { return Input{}, io.EOF }, func([]byte) error { return nil }, func() {}, func(bool) {}); err != nil || left(b) > 0 {
		t.Errorf("after a run %d run on, %v", left(b), err)
	}
}

func TestWhatAKilledAppLeftIsCleared(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("everything there is in a group that ends with the app")
	}
	gone := exec.Command("true")
	if err := gone.Run(); err != nil {
		t.Fatal(err)
	}
	t.Setenv("TMPDIR", t.TempDir())
	dir := func(pid int) string {
		name := filepath.Join(os.TempDir(), folders+strconv.Itoa(pid)+"-1")
		if err := os.Mkdir(name, 0o700); err != nil {
			t.Fatal(err)
		}

		return name
	}
	dead, other, own := dir(gone.Process.Pid), dir(os.Getppid()), dir(os.Getpid())
	left := exec.Command("/bin/sleep", "60")
	left.Dir = dead
	if err := left.Start(); err != nil {
		t.Fatal(err)
	}
	there := func(name string) bool { _, err := os.Stat(name); return err == nil }
	Clear(false)
	if err := left.Wait(); err == nil || there(dead) || !there(other) || !there(own) {
		t.Errorf("the program ended with %v; dead %v, other %v, own %v", err, there(dead), there(other), there(own))
	}
	if Clear(true); there(own) || !there(other) {
		t.Errorf("after quitting: own %v, other %v", there(own), there(other))
	}
}

func TestMakeAndCMakeNameTheirLine(t *testing.T) {
	main := "int main(void) {\n    return 0;\n}\n"
	for name, c := range map[string]struct {
		program Program
		want    Diagnostic
	}{
		"a command that cmake does not know": {Program{Language: curriculum.C, Build: "cmake", Files: map[string]string{
			"main.c": main, "CMakeLists.txt": "cmake_minimum_required(VERSION 3.20)\nproject(x C)\nadd_executable(app main.c)\ntarget_link_library(app m)\n",
		}}, Diagnostic{File: "CMakeLists.txt", Line: 4, Column: 1, Severity: "error", Message: `Unknown CMake command "target_link_library".`}},
		"spaces where make wants a tab": {Program{Language: curriculum.C, Build: "make", Files: map[string]string{
			"main.c": main, "Makefile": "app: main.c\n    gcc main.c -o app\n",
		}}, Diagnostic{File: "Makefile", Line: 2, Column: 1, Severity: "error", Message: "missing separator"}},
	} {
		b, err := Build(t.Context(), c.program)
		if err != nil {
			t.Fatal(err)
		}
		if len(b.Diagnostics) == 1 { // CMake 4 goes on with what may have been meant
			b.Diagnostics[0].Message, _, _ = strings.Cut(b.Diagnostics[0].Message, " Did you mean")
		}
		if len(b.Diagnostics) == 1 { // a newer CMake adds what may be meant
			b.Diagnostics[0].Message, _, _ = strings.Cut(b.Diagnostics[0].Message, " Did you mean")
		}
		if len(b.Diagnostics) != 1 || b.Diagnostics[0] != c.want {
			t.Errorf("%s: %+v in\n%s", name, b.Diagnostics, b.Log)
		}
		b.Close()
	}
}
