package app

import (
	"strings"
	"testing"

	"github.com/otal-labs/low-level-learning/internal/history"
)

// What worked is found again, and bringing it back loses nothing of what was written since.
func TestWhatPassedCanBeBroughtBack(t *testing.T) {
	a := start(t, t.TempDir())
	of := HistoryOf{LessonID: "first-program", Language: "c"}
	_, v, err := open(of.LessonID, of.Language)
	if err != nil {
		t.Fatal(err)
	}
	if err := a.Course.SaveFiles(of.LessonID, of.Language, v.Solution); err != nil {
		t.Fatal(err)
	}
	if r, err := a.Runner.Check(t.Context(), of.LessonID, of.Language, v.Solution); err != nil || !r.Passed {
		t.Fatalf("%+v, %v", r, err)
	}
	if err := a.Course.SaveFiles(of.LessonID, of.Language, map[string]string{"main.c": "broken <since>\n"}); err != nil {
		t.Fatal(err)
	}
	list, err := a.History.List(of)
	if err != nil || len(list) != 2 || !list[0].Now || list[0].ID != 0 || list[0].Added != 1 || !list[1].Passed {
		t.Fatalf("the history is %+v, %v", list, err)
	}
	parts, err := a.History.Compare(of, 0)
	if err != nil || len(parts.Parts) != 1 || !strings.Contains(parts.Parts[0].Lines[len(parts.Parts[0].Lines)-1].HTML, "&lt;") {
		t.Errorf("compared: %+v, %v", parts, err)
	}
	if files, err := a.History.BringBackCode(of.LessonID, of.Language, list[1].ID); err != nil || files["main.c"] != v.Solution["main.c"] {
		t.Errorf("%q came back, %v", files, err)
	}
	if o, err := a.Course.Open(of.LessonID, of.Language); err != nil || o.Files["main.c"] != v.Solution["main.c"] {
		t.Errorf("the editor has %q, %v", o.Files, err)
	}
	if list, err = a.History.List(of); err != nil || len(list) != 3 || list[0].How != history.Back || list[1].How != history.Wrote {
		t.Errorf("then the history is %+v, %v", list, err)
	}
}
