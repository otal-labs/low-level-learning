package curriculum_test

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/otal-labs/low-level-learning/curriculum"
	"github.com/otal-labs/low-level-learning/internal/render"
	"github.com/otal-labs/low-level-learning/internal/toolchain"
)

// TestLessons compiles and runs every program of every lesson, on a quarter of the processors: more is no faster and only takes them
// from others.
func TestLessons(t *testing.T) {
	stages, err := curriculum.Stages()
	if err != nil {
		t.Fatal(err)
	}
	slots := make(chan struct{}, max(2, runtime.NumCPU()/4))
	for _, stage := range stages {
		t.Run(stage.ID, func(t *testing.T) {
			t.Parallel()
			for _, lesson := range stage.Lessons {
				t.Run(lesson.ID, func(t *testing.T) {
					t.Parallel()
					if lesson.Title == "" || lesson.Summary == "" || lesson.Minutes == 0 {
						t.Error("lesson.json needs a title, a summary and minutes")
					}
					for _, language := range lesson.Languages {
						t.Run(string(language), func(t *testing.T) {
							t.Parallel()
							v, err := curriculum.Open(lesson, language)
							if err != nil {
								t.Fatal(err)
							}
							passed := passedFile(t, v)
							if _, err := os.Stat(passed); err == nil {
								return
							}
							slots <- struct{}{}
							defer func() { <-slots }()
							if !strings.HasPrefix(v.Text, "# ") || !strings.Contains(v.Text, "\n## Remember\n") {
								t.Error("lesson.md needs a title and ## Remember")
							}
							for _, e := range curriculum.Examples(v.Text) {
								example(t, language, v.Exercise.Sanitizer, e)
							}
							exercise(t, language, v)
							if !t.Failed() {
								_ = os.WriteFile(passed, nil, 0o600)
							}
						})
					}
				})
			}
		})
	}
}

// passedFile is there when exactly this version passed before with this compiler and this toolchain package, since compiling all
// lessons takes minutes. LESSONS=fresh tries everything again.
func passedFile(t *testing.T, v curriculum.Version) string {
	t.Helper()
	if runtime.GOOS == "windows" {
		return filepath.Join(t.TempDir(), "passed") // the compiler is in the app's Linux system, and nobody runs this there again and again
	}
	compiler, err := exec.CommandContext(t.Context(), "/usr/bin/g++", "--version").Output()
	if err != nil {
		t.Fatal(err)
	}
	sources, err := filepath.Glob("../internal/toolchain/*.go")
	if err != nil {
		t.Fatal(err)
	}
	h := sha256.New()
	h.Write(compiler)
	for _, name := range append(sources, "fences.go", "lessons_test.go") {
		if strings.HasPrefix(name, "..") && strings.HasSuffix(name, "_test.go") {
			continue
		}
		data, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		h.Write(data)
	}
	// Maps are encoded in the order of their keys.
	if err := json.NewEncoder(h).Encode([]any{v, v.Solution}); err != nil {
		t.Fatal(err)
	}
	cache, err := os.UserCacheDir()
	if err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(cache, "low-level-lessons")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	name := filepath.Join(dir, hex.EncodeToString(h.Sum(nil)))
	if os.Getenv("LESSONS") == "fresh" {
		_ = os.Remove(name)
	}

	return name
}

// TestNoLessonIsLeftOut finds folders that no stage.json lists.
func TestNoLessonIsLeftOut(t *testing.T) {
	stages, err := curriculum.Stages()
	if err != nil {
		t.Fatal(err)
	}
	found, err := filepath.Glob("*/*/lesson.json")
	if err != nil {
		t.Fatal(err)
	}
	for _, file := range found {
		if _, ok := curriculum.Find(stages, filepath.Base(filepath.Dir(file))); !ok {
			t.Errorf("%s is not in its stage.json", filepath.Dir(file))
		}
	}
}

// TestDrawings reads every drawing of memory, and the lines that Home has little room for.
func TestDrawings(t *testing.T) {
	stages, err := curriculum.Stages()
	if err != nil {
		t.Fatal(err)
	}
	for _, stage := range stages {
		for _, lesson := range stage.Lessons {
			if n := utf8.RuneCountInString(lesson.Summary); n > 60 {
				t.Errorf("%s: the summary has %d characters and room for 60", lesson.ID, n)
			}
			for _, language := range lesson.Languages {
				v, err := curriculum.Open(lesson, language)
				if err != nil {
					t.Fatal(err)
				}
				for i, q := range v.Exercise.Quiz {
					if len(q.Memory) > 0 {
						if err := render.CheckMemory(string(q.Memory)); err != nil {
							t.Errorf("%s in %s, question %d: %v", lesson.ID, language, i+1, err)
						}
					}
				}
				for i, part := range strings.Split(v.Text, "\n```memory\n")[1:] {
					code, _, _ := strings.Cut(part, "\n```")
					if err := render.CheckMemory(code); err != nil {
						t.Errorf("%s in %s, drawing %d: %v", lesson.ID, language, i+1, err)
					}
				}
			}
		}
	}
}

func example(t *testing.T, language curriculum.Language, sanitizer string, e curriculum.Example) {
	t.Helper()
	if e.Language != language {
		t.Errorf("line %d: a %s program in the %s version", e.Line, e.Language, language)
	}
	b, err := toolchain.Build(t.Context(), toolchain.Program{
		Language: e.Language, Files: map[string]string{"main." + string(e.Language): e.Code}, Sanitizer: sanitizer,
	})
	if err != nil {
		t.Fatal(err)
	}
	defer b.Close()
	if e.Expect == curriculum.Fails {
		if b.OK {
			t.Errorf("line %d: compiles, and the lesson says it does not", e.Line)
		}

		return
	}
	warned := len(b.Diagnostics) > 0
	if curriculum.System != "" && warned && (strings.Contains(b.Diagnostics[0].Message, "non-virtual destructor") || strings.Contains(b.Diagnostics[0].Message, "allocated with 'new[]'")) {
		warned = false // that is what the lesson says in place of the report that only others get
	}
	if !b.OK || e.Expect == curriculum.Runs && warned {
		t.Errorf("line %d: %v %s", e.Line, b.Diagnostics, b.Log)

		return
	}
	out, err := b.Run(t.Context(), e.Stdin)
	if err != nil {
		t.Fatal(err)
	}
	switch e.Expect {
	case curriculum.Runs:
		if out.ExitCode != 0 || e.Output != nil && !toolchain.Same(out.Stdout, *e.Output) {
			t.Errorf("line %d: exit %d, printed:\n%s%s", e.Line, out.ExitCode, out.Stdout, out.Stderr)
		}
	case curriculum.Crashes:
		if out.ExitCode == 0 || out.TimedOut {
			t.Errorf("line %d: does not crash (timed out: %v)", e.Line, out.TimedOut)
		}
	default:
		t.Errorf("line %d: a fence cannot say %q", e.Line, e.Expect)
	}
}

func exercise(t *testing.T, language curriculum.Language, v curriculum.Version) {
	t.Helper()
	x := v.Exercise
	if x.Title == "" || x.Task == "" || len(x.Checks) < 1 || len(x.Hints) < 2 || len(x.Quiz) < 3 {
		t.Error("exercise.json needs a title, a task, a check, 2 hints and 3 questions")
	}
	for _, q := range x.Quiz {
		if q.Answer < 0 || q.Answer >= len(q.Options) || q.Why == "" {
			t.Errorf("the question %q has no answer or no reason", q.Question)
		}
	}
	passes := func(files map[string]string) (built *toolchain.Built, passed bool, failed []toolchain.CheckResult) {
		b, err := toolchain.Build(t.Context(), toolchain.Program{Language: language, Files: files, Build: x.Build, Sanitizer: x.Sanitizer})
		if err != nil {
			t.Fatal(err)
		}
		defer b.Close()
		if !b.OK {
			return b, false, nil
		}
		results, err := b.Check(t.Context(), x.Checks)
		if err != nil {
			t.Fatal(err)
		}
		failed = slices.DeleteFunc(results, func(r toolchain.CheckResult) bool { return r.Passed })

		return b, len(failed) == 0, failed
	}
	if b, passed, failed := passes(v.Solution); !passed || len(b.Diagnostics) > 0 {
		report, _ := json.MarshalIndent(failed, "", "  ")
		t.Errorf("the solution does not pass: %v %s %s", b.Diagnostics, b.Log, report)
	}
	if _, passed, _ := passes(v.Starter); passed {
		t.Error("the starter passes already")
	}
}

func TestExamples(t *testing.T) {
	text := "```c run\nA\n```\ntext\n```input\nB\n```\n```output\nC\n```\n```c\nD\n```\n```output\nE\n```\n```cpp fails\nF\n```\n"
	got := curriculum.Examples(text)
	if len(got) != 2 {
		t.Fatalf("found %+v", got)
	}
	if e := got[0]; e.Code != "A\n" || e.Stdin != "B\n" || e.Output == nil || *e.Output != "C\n" {
		t.Errorf("the first is %+v", e)
	}
	if e := got[1]; e.Language != curriculum.Cpp || e.Expect != curriculum.Fails || e.Output != nil {
		t.Errorf("the second is %+v", e)
	}
}

// A line that is longer does not fit beside the tutor. Messages wrap, and a command that is only there to be copied may scroll.
func TestCodeFitsBesideTheTutor(t *testing.T) {
	stages, err := curriculum.Stages()
	if err != nil {
		t.Fatal(err)
	}
	fence := regexp.MustCompile("(?ms)^```(?:c|cpp|cmake|make|input|output)\\b[^\n]*\n(.*?)^```")
	for _, stage := range stages {
		for _, lesson := range stage.Lessons {
			for _, language := range lesson.Languages {
				v, err := curriculum.Open(lesson, language)
				if err != nil {
					t.Fatal(err)
				}
				for _, code := range fence.FindAllStringSubmatch(v.Text, -1) {
					for line := range strings.Lines(code[1]) {
						if line = strings.TrimRight(line, "\n"); utf8.RuneCountInString(line) > 76 {
							t.Errorf("%s in %s has %d characters in a line: %s", lesson.ID, language, utf8.RuneCountInString(line), line)
						}
					}
				}
			}
		}
	}
}
