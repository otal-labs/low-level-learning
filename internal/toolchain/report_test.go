package toolchain

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/otal-labs/low-level-learning/curriculum"
)

func TestReportsPointAtTheLearnersLines(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		language        curriculum.Language
		sanitizer, code string
		want            []string // "line severity words"
	}{
		"use after free": {curriculum.C, "", "#include <stdlib.h>\nint main(void) {\n  int *p = malloc(8);\n  free(p);\n  return *p;\n}\n",
			[]string{"5 error freed before", "4 note freed here", "3 note allocated here"}},
		"overflow": {curriculum.C, "", "#include <limits.h>\nint main(int argc, char **argv) {\n  (void)argv;\n  int x = INT_MAX;\n  return x + argc == 0;\n}\n",
			[]string{"5 error signed integer overflow"}},
		"leak": {curriculum.C, "", "#include <stdlib.h>\nint main(void) {\n  volatile char *p = malloc(8);\n  p[0] = 1; p = 0;\n  return 0;\n}\n",
			[]string{"3 error 8 bytes were never freed"}},
		"assert": {curriculum.C, "", "#include <assert.h>\nint main(int argc, char **argv) {\n  (void)argv;\n  assert(argc == 7);\n}\n",
			[]string{"4 error argc == 7 failed"}},
		"behind a question": {curriculum.C, "", "#include <assert.h>\n#include <stdio.h>\nint main(int argc, char **argv) {\n  (void)argv;\n  fputs(\"number? \", stderr);\n  assert(argc == 7);\n}\n",
			[]string{"6 error argc == 7 failed"}},
		"overflow behind a question": {curriculum.C, "", "#include <limits.h>\n#include <stdio.h>\nint main(int argc, char **argv) {\n  (void)argv;\n  fputs(\"number? \", stderr);\n  return INT_MAX + argc == 0;\n}\n",
			[]string{"6 error signed integer overflow"}},
		"exception behind a question": {curriculum.Cpp, "", "#include <iostream>\n#include <stdexcept>\nint main() {\n  std::cerr << \"number? \";\n  throw std::runtime_error(\"no file\");\n}\n",
			[]string{"5 error std::runtime_error: no file"}},
		"assert in C++": {curriculum.Cpp, "", "#include <cassert>\nint main(int argc, char **) {\n  assert(argc == 7);\n}\n",
			[]string{"3 error argc == 7 failed"}},
		"library's assertion": {curriculum.Cpp, "", "#include <vector>\nint main() {\n  std::vector<int> v(3);\n  return v[4];\n}\n",
			[]string{"4 error there is no element with this index"}},
		"exception": {curriculum.Cpp, "", "#include <stdexcept>\nvoid f() {\n  throw std::runtime_error(\"no file\");\n}\nint main() { f(); }\n",
			[]string{"3 error std::runtime_error: no file"}},
		"race": {curriculum.C, "thread", "#include <pthread.h>\nint n;\nvoid *add(void *a) {\n  for (int i = 0; i < 100000; i++) n++;\n  return a;\n}\nint main(void) {\n  pthread_t t;\n  pthread_create(&t, 0, add, 0);\n  for (int i = 0; i < 100000; i++) n++;\n  pthread_join(t, 0);\n}\n",
			[]string{" error data race", " note the other thread's"}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			if curriculum.OnMac() && name == "leak" {
				t.Skip("Apple's compiler does not look for it")
			}
			b, err := Build(t.Context(), Program{Language: c.language, Sanitizer: c.sanitizer, Files: map[string]string{"main." + string(c.language): c.code}})
			if err != nil || !b.OK {
				t.Fatal(err, b)
			}
			defer b.Close()
			var out Outcome
			var got []Diagnostic
			for range 10 { // the thread sanitizer misses a race now and then
				if out, err = b.Run(t.Context(), ""); err != nil {
					t.Fatal(err)
				}
				if got = b.Report(out.Stderr); len(got) > 0 {
					break
				}
			}
			if out.ExitCode == 0 || len(got) != len(c.want) {
				t.Fatalf("exit code %d, found %+v in\n%s", out.ExitCode, got, out.Stderr)
			}
			for i, d := range got {
				place, words, _ := strings.Cut(c.want[i], " ")
				severity, words, _ := strings.Cut(words, " ")
				if d.File == "" || place != "" && place != fmt.Sprint(d.Line) || d.Severity != severity || !strings.Contains(d.Message, words) {
					t.Errorf("%+v is not %q", d, c.want[i])
				}
			}
		})
	}
}

// A failed check says what happened in the learner's lines, and not only that there is a report.
func TestACheckSaysWhatStoppedTheProgram(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		language        curriculum.Language
		sanitizer, code string
		want            string
	}{
		"use after free": {curriculum.C, "", "#include <stdlib.h>\nint main(void) {\n  int *p = malloc(8);\n  free(p);\n  return *p;\n}\n",
			"In line 5, this memory was freed before. It was freed in line 4 and was allocated in line 3."},
		"use after free beside threads": {curriculum.C, "thread", "#include <stdlib.h>\nint main(void) {\n  int *p = malloc(8);\n  free(p);\n  return *p;\n}\n",
			"In line 5, this memory was freed before. It was freed in line 4."},
		"past the end of a local array": {curriculum.C, "", "void fill(int *a, int n) {\n  for (int i = 0; i <= n; i++) a[i] = 0;\n}\nint main(void) {\n  int marks[3];\n  fill(marks, 3);\n}\n",
			"In line 2, this is outside of the local array or variable. `marks` is made in line 5."},
		"pointer without a value": {curriculum.C, "", "int main(void) {\n  int *p;\n  *p = 3;\n}\n", "In line 3: `p` is used before it gets a value. That stopped the program."},
		"a text that must not change": {curriculum.C, "", "int main(void) {\n  char *p = \"abc\";\n  p[0] = 'x';\n}\n",
			"In line 3, this memory must not be written. Is it a text between quotes, or an address that is wrong?"},
		"no end of calls": {curriculum.C, "", "int f(int n) {\n  if (n == -1) return 0;\n  return n % 7 + f(n + 1);\n}\nint main(void) { return f(1); }\n", "the stack is full. Does a recursion never end?"},
		"an array too large": {curriculum.C, "", "#include <string.h>\nint main(void) {\n  int a[10000000];\n  memset(a, 0, sizeof a);\n  return a[5];\n}\n",
			"In line 2, the stack is full. Is a local array too large for it?"},
		"objects that hold each other": {curriculum.Cpp, "", "#include <memory>\n#include <string>\nstruct N {\n  std::string name;\n  std::shared_ptr<N> n;\n};\nvoid pair() {\n  auto a = std::make_shared<N>(), b = std::make_shared<N>();\n  a->n = b;\n  b->n = a;\n}\nint main() {\n  for (int i = 0; i < 3; i++) pair();\n}\n",
			"never freed, because they only hold each other."},
		"noexcept": {curriculum.Cpp, "", "void f() noexcept {\n  throw 3;\n}\nint main() { try { f(); } catch (...) { } }\n",
			"In line 2, nothing caught this int, because the function it left is noexcept, as every destructor is."},
		"thread not joined": {curriculum.Cpp, "thread", "#include <thread>\nint main() {\n  std::thread t([] { });\n}\n",
			"In line 4, a `std::thread` came to the end of its life, and nobody had joined or detached it."},
		"two orders of locks": {curriculum.C, "thread", "#include <pthread.h>\npthread_mutex_t a = PTHREAD_MUTEX_INITIALIZER, b = PTHREAD_MUTEX_INITIALIZER;\nint main(void) {\n  pthread_mutex_lock(&a);\n  pthread_mutex_lock(&b);\n  pthread_mutex_unlock(&b);\n  pthread_mutex_unlock(&a);\n  pthread_mutex_lock(&b);\n  pthread_mutex_lock(&a);\n}\n",
			"In line 5, two locks are taken in one order here and in the other elsewhere, so two threads can wait for each other for ever. The other order is in line 9."},
		"closed pipe": {curriculum.C, "", "#include <unistd.h>\nint main(void) {\n  int p[2];\n  if (pipe(p)) return 1;\n  close(p[0]);\n  return write(p[1], \"a\", 1) == 1;\n}\n",
			"It wrote into a pipe or a connection whose other end was closed already, and was stopped for it."},
		"waits for ever":     {curriculum.C, "", "#include <unistd.h>\nint main(void) { for (;;) pause(); }\n", "It was stopped after ten seconds, and it was waiting nearly all the time. For another thread or process, or in a `sleep`?"},
		"works for ever":     {curriculum.C, "", "int main(void) { for (volatile int i = 0;; i = 1) { } }\n", "It was stopped after ten seconds. Does a loop never end?"},
		"prints no value":    {curriculum.C, "", "#include <stdio.h>\nint main(void) {\n  struct { int n; } s;\n  int *p = &s.n;\n  printf(\"%d\\n\", *p);\n}\n", "`-16843010` is what a number holds here that never got a value. Which one is printed there?"},
		"too much memory":    {curriculum.C, "", "#include <stdlib.h>\n#include <string.h>\nint main(void) { for (;;) { char *p = malloc(50000000); memset(p, 1, 50000000); } }\n", "It used more than 1024 MB of memory, and was stopped."},
		"division in Make's": {curriculum.C, "make", "int main(int argc, char **argv) { (void)argv; volatile int z = argc - 1; return 7 / z; }\n", "It was stopped while it divided whole numbers. Is it a division by zero?"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			if curriculum.OnMac() && (strings.HasSuffix(c.want, "hold each other.") || name == "use after free beside threads" || name == "two orders of locks" || strings.HasPrefix(name, "division in") && runtime.GOARCH == "arm64") {
				t.Skip("Apple's compiler does not look for what was never freed, nor beside threads for the order of locks and what was freed, and its processor divides by zero without a word")
			}
			if runtime.GOOS == "windows" {
				if name == "two orders of locks" { // it tells of the later one first
					c.want = strings.NewReplacer("In line 5", "In line 9", "is in line 9", "is in line 5").Replace(c.want)
				}
				if name == "use after free beside threads" || name == "waits for ever" {
					t.Skip("nobody there looks for what was freed beside threads, and a program for Cygwin waits in another way")
				}
				if name == "an array too large" {
					c.want = "The stack is full. Is a local array too large for it?" // and there is none left to say where
				}
			}
			if isClang {
				c.want = strings.Replace(c.want, "-16843010", "-1431655766", 1)
				if runtime.GOOS != "linux" && name == "thread not joined" {
					c.want = "`std::terminate` ended the program. Is a `std::thread` neither joined nor detached?"
				}
				if name == "pointer without a value" {
					c.want = "In line 3, this pointer never got a value."
				}
			}
			p := Program{Language: c.language, Sanitizer: c.sanitizer, Files: map[string]string{"main." + string(c.language): c.code}}
			if c.sanitizer == "make" {
				p.Build, p.Sanitizer, p.Files["Makefile"] = "make", "", "app: main.c\n\tgcc main.c -o app\n"
			}
			b, err := Build(t.Context(), p)
			if err != nil || !b.OK {
				t.Fatal(err, b)
			}
			defer b.Close()
			b.patience = 3 * time.Second
			results, err := b.Check(t.Context(), []curriculum.Check{{Stdout: "done\n"}})
			if err != nil {
				t.Fatal(err)
			}
			if got := results[0].Plain; !strings.HasSuffix(got, c.want) { // where a stack is full is chance
				t.Errorf("%q after exit code %d and\n%s", got, results[0].Outcome.ExitCode, results[0].Outcome.Stderr)
			}
		})
	}
}

// Run shows what was printed before a crash, and a check that said "nothing was printed" would send the learner to the wrong place.
func TestWhatWasPrintedBeforeACrashIsInTheCheck(t *testing.T) {
	t.Parallel()
	for language, code := range map[curriculum.Language]string{
		curriculum.C:   "#include <stdio.h>\nint main(void) {\n  printf(\"first\\n\");\n  int *p = 0;\n  printf(\"%d\\n\", *p);\n}\n",
		curriculum.Cpp: "#include <iostream>\n#include <vector>\nint main() {\n  std::cout << \"first\\n\";\n  std::vector<int> v;\n  std::cout << v[0];\n}\n",
	} {
		results, err := build(t, language, code).Check(t.Context(), []curriculum.Check{{Stdout: "first\n"}})
		if err != nil {
			t.Fatal(err)
		}
		if r := results[0]; r.Outcome.Stdout != "first\n" || r.Miss != Crashed {
			t.Errorf("%s: %s after printing %q", language, r.Miss, r.Outcome.Stdout)
		}
	}
}

// Nothing is worse than a right program that is called wrong. In each of these something still has the memory when the program ends: a pointer into the
// middle of it, a variable of main during exit, an exception, another thread.
func TestRightProgramsAreNotReported(t *testing.T) {
	t.Parallel()
	files, err := filepath.Glob("testdata/right/*")
	if err != nil || len(files) == 0 {
		t.Fatal(files, err)
	}
	for _, file := range files {
		t.Run(filepath.Base(file), func(t *testing.T) {
			t.Parallel()
			code, err := os.ReadFile(file)
			if err != nil {
				t.Fatal(err)
			}
			out, err := build(t, curriculum.Language(filepath.Ext(file)[1:]), string(code)).Run(t.Context(), "")
			if err != nil || out.ExitCode != 0 {
				t.Errorf("exit code %d, %v\n%s", out.ExitCode, err, out.Stderr)
			}
		})
	}
}
