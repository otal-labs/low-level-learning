package app

import (
	"database/sql"
	"maps"
	"testing"
	"time"

	"github.com/otal-labs/low-level-learning/curriculum"
	"github.com/otal-labs/low-level-learning/internal/history"
	"github.com/otal-labs/low-level-learning/internal/store/storetest"
	"github.com/otal-labs/low-level-learning/internal/work"
)

// A tick says that the learner can do it, so only their own right program sets it, and only for its language.
func TestOnlyARightProgramTicksItsLanguage(t *testing.T) {
	t.Parallel()
	c := &Course{db: storetest.New(t)}
	r := &Runner{Course: c}
	const id = "first-program"
	_, v, err := open(id, curriculum.C)
	if err != nil {
		t.Fatal(err)
	}
	for _, step := range []struct {
		files  map[string]string
		passed bool
	}{{v.Starter, false}, {map[string]string{"main.c": "int main(void) { return x; }"}, false}, {v.Solution, true}} {
		report, err := r.Check(t.Context(), id, curriculum.C, step.files)
		if err != nil || report.Passed != step.passed {
			t.Fatalf("%+v, %v", report, err)
		}
		stages, err := c.Overview()
		if err != nil {
			t.Fatal(err)
		}
		if ticks := stages[0].Lessons[0].Ticks; ticks.C.Done != step.passed || ticks.Cpp.Done {
			t.Fatalf("passed %v and the ticks are %+v", step.passed, ticks)
		}
	}
}

func TestTheLearnersFilesComeBack(t *testing.T) {
	t.Parallel()
	c := &Course{db: storetest.New(t)}
	const id = "first-program"
	mine := map[string]string{"main.c": "// mine"}
	if err := c.SaveFiles(id, curriculum.C, mine); err != nil {
		t.Fatal(err)
	}
	if err := c.SaveFiles(id, curriculum.C, nil); err == nil {
		t.Error("no files were saved over the learner's")
	}
	if o, err := c.Open(id, curriculum.C); err != nil || o.Files["main.c"] != "// mine" {
		t.Errorf("C has %v, %v", o.Files, err)
	}
	if o, err := c.Open(id, curriculum.Cpp); err != nil || o.Files["main.cpp"] != o.Starter["main.cpp"] {
		t.Errorf("C++ has %v, %v", o.Files, err)
	}
}

// Code from before an update gave the exercise one more file, which nobody can add in the editor.
func TestAnExerciseGotAnotherFile(t *testing.T) {
	t.Parallel()
	c := &Course{db: storetest.New(t)}
	const id = "many-files"
	_, v, err := open(id, curriculum.C)
	if err != nil {
		t.Fatal(err)
	}
	if len(v.Starter) < 2 {
		t.Fatalf("the lesson has only %v", v.Starter)
	}
	mine := map[string]string{"main.c": "// mine"}
	want := maps.Clone(v.Starter)
	want["main.c"] = "// mine"
	if err := c.SaveFiles(id, curriculum.C, mine); err != nil {
		t.Fatal(err)
	}
	if o, err := c.Open(id, curriculum.C); err != nil || !maps.Equal(o.Files, want) {
		t.Errorf("it opens with %v, %v", o.Files, err)
	}
	var old int64
	if err := c.db.Write(func(tx *sql.Tx) (err error) {
		old, err = work.Keep(tx, work.Place{Lesson: id, Language: curriculum.C}, mine, v.Starter, history.Ran, time.Now())

		return err
	}); err != nil {
		t.Fatal(err)
	}
	if files, err := (&History{db: c.db}).BringBackCode(id, curriculum.C, old); err != nil || !maps.Equal(files, want) {
		t.Errorf("%v comes back, %v", files, err)
	}
}
