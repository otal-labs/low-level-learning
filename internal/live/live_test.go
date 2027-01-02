package live

import (
	"context"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/otal-labs/low-level-learning/curriculum"
	"github.com/otal-labs/low-level-learning/internal/toolchain"
	"github.com/otal-labs/low-level-learning/internal/tools"
)

// help is the real clangd, where the learner or LIVE_TOOLS (a folder laid out like the app's own) has it.
func help(t *testing.T) *Help {
	t.Helper()
	if toolchain.Clangd != "" {
		h := &Help{Exe: func(context.Context) (string, error) { return toolchain.Clangd, nil }, Log: filepath.Join(t.TempDir(), "live.log")}
		t.Cleanup(h.Close)

		return h
	}
	home, err := os.UserHomeDir()
	if err != nil {
		t.Fatal(err)
	}
	folders := []string{filepath.Join(home, ".local", "share", "LowLevelLearning")}
	if set := os.Getenv("LIVE_TOOLS"); set != "" {
		folders = []string{set}
	}
	store := &tools.Store{Proven: filepath.Join(t.TempDir(), "proven.json"), Folders: func() []string { return folders }}
	paths, err := store.Paths(t.Context(), tools.Live)
	if err != nil {
		t.Skip(err)
	}
	h := &Help{Exe: func(context.Context) (string, error) { return paths["clangd"], nil }, Log: filepath.Join(t.TempDir(), "live.log")}
	t.Cleanup(h.Close)

	return h
}

var edits atomic.Int64

func code(name string, language curriculum.Language, files map[string]string) Code {
	return Code{Name: name, Edit: int(edits.Add(1)), Language: language, Files: files}
}

func one(language curriculum.Language, text string) Code {
	return code("one", language, map[string]string{"main." + string(language): text})
}

// Both compilers are the installed ones, so a newer one with other words is noticed here.
func TestTheSameWordsAsRun(t *testing.T) {
	h := help(t)
	c := func(body string) string { return "#include <stdio.h>\nint main(void) {\n" + body + "\n}\n" }
	cpp := func(body string) string {
		return "#include <iostream>\n#include <string>\n#include <vector>\nint main() {\n" + body + "\n}\n"
	}
	for _, test := range []struct {
		name     string
		language curriculum.Language
		code     string
		line     int
		severity string
		own      string // where it is not what Run says: the two messages do not tell the same
	}{
		{"semicolon", curriculum.C, c("    printf(\"a\\n\")\n    return 0;"), 3, "error", ""},
		{"semicolon after a struct", curriculum.C, "struct P {\n    int x;\n}\n\nint main(void) { struct P p = {1}; return p.x; }\n", 3, "error", ""},
		{"misspelled name", curriculum.C, c("    int count = 1;\n    printf(\"%d\\n\", coumt);"), 4, "error", ""},
		{"misspelled type", curriculum.C, c("    itn count = 1;\n    printf(\"%d\\n\", count);"), 3, "error", ""},
		{"std", curriculum.Cpp, cpp("    cout << 1;"), 5, "error", ""},
		{"missing include", curriculum.C, "int main(void) {\n    printf(\"a\\n\");\n}\n", 2, "warning", ""},
		{"misspelled include", curriculum.C, "#include <stdoi.h>\nint main(void) {}\n", 1, "error", ""},
		{"C++ in C", curriculum.C, "#include <iostream>\nint main(void) {}\n", 1, "error", ""},
		{"scanf", curriculum.C, c("    int n = 0;\n    scanf(\"%d\", n);"), 4, "warning", ""},
		{"a number for text is not scanf's mistake", curriculum.C, c("    int n = 1;\n    printf(\"%s\\n\", n);"), 4, "warning", "Format specifies type 'char *' but the argument has type 'int'"},
		{"format without a value", curriculum.C, c("    printf(\"%d\\n\");"), 3, "warning", "The text has a ‘%’, but there is no value for it after the text."},
		{"assignment in a condition", curriculum.C, c("    int x = 1;\n    if (x = 2) { x = 3; }"), 4, "warning", ""},
		{"never filled", curriculum.C, c("    int x;\n    printf(\"%d\\n\", x);"), 4, "warning", ""},
		{"text for a character", curriculum.C, c("    char line[] = \"ab\";\n    line[0] = \"-\";\n    puts(line);"), 4, "warning", ""},
		{"text for a character in C++", curriculum.Cpp, cpp("    std::string s = \"ab\";\n    s[0] = \"a\";"), 6, "error", "This is text, but a single character belongs here. One character stands between ‘'’ and ‘'’."},
		{"text for a number", curriculum.Cpp, cpp("    int n = \"hi\";"), 5, "error", ""},
		{"a character compared with a text", curriculum.Cpp, cpp("    char kind = 'e';\n    if (kind == \"e\") { kind++; }"), 6, "error", ""},
		{"text not closed", curriculum.C, c("    printf(\"a\\n);"), 3, "error", ""},
		{"brace", curriculum.C, "int main(void) {\n    if (1) {\n    return 0;\n}\n", 4, "error", ""},
		{"brace too many", curriculum.C, c("    return 0;\n}"), 5, "error", ""},
		{"bracket", curriculum.C, c("    printf(\"a\\n\";\n    return 0;"), 3, "error", ""},
		{"too few values", curriculum.C, "int add(int a, int b) { return a + b; }\nint main(void) { return add(1); }\n", 2, "error", ""},
		{"values of the wrong kind", curriculum.Cpp, "#include <string>\nint add(int a, int b) { return a + b; }\nint main() { return add(std::string(\"a\"), 1, 2); }\n", 3, "error", "No ‘add’ takes these values. Compare their number, their order and their types."},
		{"const", curriculum.C, c("    const int c = 1;\n    c = 2;"), 4, "error", ""},
		{"an include that is not closed", curriculum.C, "#include <stdio\n\nint main(void) { return 0; }\n", 1, "error", ""},
		{"semicolon between braces", curriculum.Cpp, "#include <vector>\nstd::vector<int> f() {\n    return std::vector<int>{1, 2}\n}\nint main() { f(); }\n", 4, "error", ""},
		{"the brace of a function", curriculum.C, "int f(void)\n    return 1;\n}\nint main(void) { return f(); }\n", 1, "error", ""},
		{"made twice", curriculum.C, c("    int n = 1;\n    int n = 2;\n    return n;"), 4, "error", ""},
		{"a function made twice", curriculum.C, "int f(void) { return 1; }\nint f(void) { return 2; }\nint main(void) { return f(); }\n", 2, "error", "‘f’ is made twice. The first is on line 1."},
		{"no return", curriculum.C, "int f(void) { }\nint main(void) { return f(); }\n", 1, "warning", ""},
		{"wrong arrows", curriculum.Cpp, cpp("    int day;\n    std::cin << day;"), 6, "error", ""},
		{"printing a vector", curriculum.Cpp, cpp("    std::vector<int> v;\n    std::cout << v;"), 6, "error", ""},
		{"texts joined", curriculum.Cpp, cpp("    std::string s = \"a\" + \"b\";"), 5, "error", "Invalid operands to binary expression ('const char[2]' and 'const char[2]')"},
		{"a method that is not there", curriculum.Cpp, cpp("    std::vector<int> v;\n    v.push_bak(1);"), 6, "error", "‘std::vector’ has no ‘push_bak’."},
		{"private", curriculum.Cpp, "class Car { int seats = 4; };\nint main() { Car c; return c.seats; }\n", 2, "error", ""},
	} {
		t.Run(test.name, func(t *testing.T) {
			found, err := h.Mistakes(t.Context(), one(test.language, test.code))
			if err != nil {
				t.Fatal(err)
			}
			b, err := toolchain.Build(t.Context(), toolchain.Program{Language: test.language, Files: map[string]string{"main." + string(test.language): test.code}})
			if err != nil {
				t.Fatal(err)
			}
			b.Close()
			want := regexp.MustCompile("`([^`]+)`").ReplaceAllString(b.Plain, "‘$1’")
			if runtime.GOOS != "linux" && test.name == "semicolon between braces" {
				t.Skip("both are right, and Run names the line above")
			}
			if test.own != "" {
				want = test.own
			}
			if len(found) == 0 || found[0].Line != test.line || found[0].Severity != test.severity || found[0].Message != want {
				t.Errorf("Run says %q, and here it is %+v", want, found)
			}
		})
	}
}

// A mark on right code would make the learner look for a mistake that is not there.
func TestRightCodeHasNoMark(t *testing.T) {
	stages, err := curriculum.Stages()
	if err != nil {
		t.Fatal(err)
	}
	for n := range 6 {
		t.Run(stages[n].ID+" and every sixth after it", func(t *testing.T) {
			t.Parallel()
			h := help(t)
			for i, stage := range stages {
				if i%6 != n {
					continue
				}
				for _, lesson := range stage.Lessons {
					for _, language := range lesson.Languages {
						v, err := curriculum.Open(lesson, language)
						if err != nil {
							t.Fatal(err)
						}
						c := code(lesson.ID+"."+string(language), language, v.Solution)
						c.Build = v.Exercise.Build
						if found, err := h.Mistakes(t.Context(), c); err != nil || len(found) > 0 {
							t.Errorf("%s in %s: %+v %v", lesson.ID, language, found, err)
						}
					}
				}
			}
		})
	}
}

// What is wrong in a header is marked there, and goes when the header is right again, though the source did not change.
func TestAHeader(t *testing.T) {
	h := help(t)
	files := map[string]string{"main.c": "#include \"a.h\"\nint main(void) { return add(1, 2); }\n", "a.h": "int add(int a, itn b);\n", "a.c": "#include \"a.h\"\nint add(int a, int b) { return a + b; }\n"}
	found, err := h.Mistakes(t.Context(), code("header", curriculum.C, files))
	if err != nil || !slices.ContainsFunc(found, func(d toolchain.Diagnostic) bool {
		return d.File == "a.h" && d.Line == 1 && strings.Contains(d.Message, "‘itn’")
	}) {
		t.Errorf("%+v %v", found, err)
	}
	open := map[string]string{"main.c": files["main.c"], "a.h": "int add(int a, int b)\n", "a.c": files["a.c"]}
	if found, err := h.Mistakes(t.Context(), code("header", curriculum.C, open)); err != nil || len(found) != 1 || found[0].File != "a.h" || found[0].Message != "Line 1 of ‘a.h’ has no ‘;’ at its end." {
		t.Errorf("a declaration without its end: %+v %v", found, err)
	}
	right := map[string]string{"main.c": files["main.c"], "a.h": "int add(int a, int b);\n", "a.c": files["a.c"]}
	if found, err := h.Mistakes(t.Context(), code("header", curriculum.C, right)); err != nil || len(found) > 0 {
		t.Errorf("after it was made right: %+v %v", found, err)
	}
}

// What GCC does not say at all, because it comes from a mistake above, would send the learner to a line that is right.
func TestOneMistakeIsMarkedOnce(t *testing.T) {
	h := help(t)
	for name, c := range map[string]struct {
		code string
		line int
	}{
		"a type, and the name it makes":    {"#include <stdio.h>\nint main(void) {\n    itn a = 1;\n    a = 2;\n    printf(\"%d\\n\", a);\n}\n", 3},
		"a name that is missing twice":     {"int main(void) {\n    int a = x;\n    return a + x;\n}\n", 2},
		"a header that is not there":       {"#include <stdoi.h>\nint main(void) {\n    printf(\"a\\n\");\n}\n", 1},
		"an include that is not finished":  {"#include \n#include <stdio.h>\nint main(void) { return 0; }\n", 1},
		"a block that is never closed":     {"void f(void) {\n    if (1) {\n}\n\nint g(void) { return 1; }\nint main(void) { return g(); }\n", 5},
		"brackets that are never closed":   {"int main(void {\n    return 0;\n}\n", 1},
		"a name of the library, twice":     {"#include <cstdio>\nint main() {\n    auto a = std::nullopt;\n    auto b = std::nullopt;\n}\n", 3},
		"what is not used yet is no error": {"int main(void) {\n    int a = 1;\n}\n", 0},
	} {
		language := curriculum.C
		if strings.Contains(c.code, "std::") {
			language = curriculum.Cpp
		}
		found, err := h.Mistakes(t.Context(), one(language, c.code))
		if err != nil || c.line == 0 && len(found) > 0 || c.line > 0 && (len(found) != 1 || found[0].Line != c.line) {
			t.Errorf("%s: %+v %v", name, found, err)
		}
	}
}

// clangd says that it is done a moment before it looks at the code with the headers that are there now.
func TestAnIncludeThatGoesAndComes(t *testing.T) {
	h := help(t)
	for range 15 {
		with, without := "#include <stdio.h>\nint main(void) { puts(\"a\"); }\n", "\nint main(void) { puts(\"a\"); }\n"
		if found, err := h.Mistakes(t.Context(), one(curriculum.C, without)); err != nil || len(found) != 1 {
			t.Fatalf("without the header: %+v %v", found, err)
		}
		if found, err := h.Mistakes(t.Context(), one(curriculum.C, with)); err != nil || len(found) != 0 {
			t.Fatalf("with it: %+v %v", found, err)
		}
	}
}

// A file that is gone is gone for clangd too, and the learner's own settings for it do not count, since Run does not read them.
func TestTheFilesAreThoseOfTheLearner(t *testing.T) {
	h := help(t)
	source := "#include \"a.h\"\nint main(void) { return A; }\n"
	for _, files := range []map[string]string{{"main.c": source, "a.h": "#define A 1\n"}, {"main.c": source, ".clangd": "CompileFlags:\n  Add: [-DA=1]\n"}} {
		found, err := h.Mistakes(t.Context(), code("files", curriculum.C, files))
		if _, there := files["a.h"]; err != nil || there != (len(found) == 0) {
			t.Errorf("%v: %+v %v", files, found, err)
		}
	}
}

func TestTypingOnDuringTheStartIsNoCrash(t *testing.T) {
	h := help(t)
	typed, cancel := context.WithCancel(t.Context())
	cancel()
	for range crashes {
		_, _ = h.Mistakes(typed, one(curriculum.C, "int a;\n"))
	}
	if found, err := h.Mistakes(t.Context(), one(curriculum.C, "int main(void) { return x; }\n")); err != nil || len(found) != 1 {
		t.Errorf("%+v %v", found, err)
	}
}

func TestAnswersWhileTyping(t *testing.T) {
	h := help(t)
	// The line that is being written is the eighth.
	writing := func(line string) Code {
		return one(curriculum.C, "#include <stdio.h>\n#include <math.h>\nstruct bike { int wheels; };\nint add(int a, int b) { return a + b; }\nint main(void) {\n    struct bike b = {2};\n\n"+line+"\n}\n")
	}
	printf := "int printf(const char *format, ...)"
	if curriculum.OnMac() {
		printf = "int printf(const char *, ...)"
	}
	takes := printf
	if runtime.GOOS == "windows" {
		printf, takes = "int printf(const char *_Format, ...)", "int printf(const char *Format, ...)"
	}
	if a, err := h.About(t.Context(), writing("add(1, b.wheels);"), Place{"main.c", 8, 2}); err != nil || a.Code != "int add(int a, int b)" {
		t.Errorf("add is %+v %v", a, err)
	}
	if a, err := h.About(t.Context(), writing("printf(\"\");"), Place{"main.c", 8, 2}); err != nil || a.Code != printf || a.From != "<stdio.h>" {
		t.Errorf("printf is %+v %v", a, err)
	}
	ways, _, parameter, err := h.Takes(t.Context(), writing("add(1, "), Place{"main.c", 8, 8})
	if err != nil || len(ways) != 1 || ways[0].Label != "int add(int a, int b)" || parameter != 1 || ways[0].Label[ways[0].Parameters[1][0]:ways[0].Parameters[1][1]] != "int b" {
		t.Errorf("add takes %+v, now %d, %v", ways, parameter, err)
	}
	ways, _, parameter, err = h.Takes(t.Context(), writing("printf(\"\", "), Place{"main.c", 8, 12})
	if err != nil || len(ways) != 1 || ways[0].Label != takes || parameter != 1 || ways[0].Label[ways[0].Parameters[1][0]:ways[0].Parameters[1][1]] != "..." {
		t.Errorf("printf takes %+v, now %d, %v", ways, parameter, err)
	}
	names, err := h.Names(t.Context(), writing("b."), Place{"main.c", 8, 3})
	if err != nil || len(names) != 1 || names[0].Text != "wheels" || names[0].Is != "int" {
		t.Errorf("a bike has %+v %v", names, err)
	}
	// Nothing that writes the exercise: no keywords, no whole lines, and nothing from a header that is not included.
	names, err = h.Names(t.Context(), writing(""), Place{"main.c", 8, 1})
	has := func(name string) bool { return slices.ContainsFunc(names, func(n Name) bool { return n.Text == name }) }
	if err != nil || !has("add") || !has("b") || has("while") || has("malloc") || slices.ContainsFunc(names, func(n Name) bool { return strings.ContainsAny(n.Text, " (\n") }) {
		t.Errorf("what may stand there: %+v %v", names, err)
	}
}

// What clangd wrote about a method of the library, which it knows only once it has read the headers to the end.
func TestTheNoiseOfTheLibraryIsLeftOut(t *testing.T) {
	got := about("### instance-method `push_back`\n\nprovided by `<vector>`\n\n---\n→ `void`\n\nParameters:\n\n- `const value_type & __x (aka const int &)`\n\n[23.2.4.3] modifiers\n\n@brief Add data to the end of the %vector.  \n@param \\_\\_x Data to be added.\n\n---\n```cpp\n// In vector<int>\npublic: constexpr void push_back(const value_type &__x)\n```")
	if want := (About{"void push_back(const value_type &x)", "<vector>", "Add data to the end of the vector."}); got != want {
		t.Errorf("%+v", got)
	}
}

func TestItEndsWhenNobodyAsks(t *testing.T) {
	h := help(t)
	c := one(curriculum.C, "int main(void) { return x; }\n")
	if _, err := h.Mistakes(t.Context(), c); err != nil {
		t.Fatal(err)
	}
	s := h.now
	s.idle.Reset(0)
	select {
	case <-s.done:
	case <-time.After(patience):
		t.Fatal("it stayed")
	}
	if found, err := h.Mistakes(t.Context(), c); err != nil || len(found) != 1 {
		t.Errorf("and with the next question: %+v %v", found, err)
	}
}

func TestOldCodeIsNotTold(t *testing.T) {
	h := help(t)
	old, now := one(curriculum.C, "int main(void) { return x; }\n"), one(curriculum.C, "int main(void) { return 0; }\n")
	if _, err := h.Mistakes(t.Context(), now); err != nil {
		t.Fatal(err)
	}
	if _, err := h.Mistakes(t.Context(), old); err != ErrOld { //nolint:errorlint // it is returned as it is
		t.Errorf("%v", err)
	}
}
