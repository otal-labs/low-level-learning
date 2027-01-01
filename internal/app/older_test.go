package app

import (
	"database/sql"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/otal-labs/low-level-learning/internal/store"
	"github.com/otal-labs/low-level-learning/internal/tutor"
)

// what the version before the database wrote.
var olderFiles = map[string]string{
	"settings.json": `{"provider": "claude", "theme": "dark"}`,
	"progress.json": `{"first-program": {"c": {"done": true, "completedAt": "2027-01-01T12:30:00.123456789Z"}, "cpp": {"done": false, "completedAt": null}},
		"a-lesson-that-left": {"c": {"done": false, "completedAt": null}, "cpp": {"done": true, "completedAt": null}}}`,
	"memories.json":             `[{"id": "b", "title": "Knows Python", "body": "", "category": "tutor", "enabled": true}, {"id": "a", "title": "Off", "body": "x", "category": "design", "enabled": false}]`,
	"work/first-program.c.json": `{"main.c": "// mine \u0000 é\r\n", "other.h": ""}`,
	"chats/ABC2.json": `{"id": "ABC2", "title": "Why?", "lessonId": "first-program", "language": "c", "updated": "2027-01-01T12:31:00.5Z", "messages": [
		{"id": "M1", "role": "learner", "text": "Why \u0000?", "at": "2027-01-01T12:31:00Z", "spoken": true, "error": "", "provider": ""},
		{"id": "M2", "role": "tutor", "text": "", "at": "2027-01-01T12:31:00.5Z", "spoken": false, "error": "Stopped.", "provider": "Opus 5.6"}]}`,
}

func put(t *testing.T, dir string, files map[string]string) {
	t.Helper()
	for name, text := range files {
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
}

func start(t *testing.T, dir string) *App {
	t.Helper()
	a, err := New(dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(a.Close)

	return a
}

func TestTheFilesOfTheVersionBeforeAreTakenOver(t *testing.T) {
	dir := t.TempDir()
	put(t, dir, olderFiles)
	a := start(t, dir)
	if said := a.Settings.Damaged(); len(said) > 0 {
		t.Errorf("it says %q", said)
	}
	if v, err := a.Settings.Get(); err != nil || v.Provider != "claude" || v.Theme != "dark" || !v.Headphones {
		t.Errorf("the settings are %+v, %v", v, err)
	}
	stages, err := a.Course.Overview()
	if at := stages[0].Lessons[0].Ticks.C.CompletedAt; err != nil || at == nil || at.Nanosecond() != 123456789 {
		t.Errorf("the tick is %+v, %v", stages[0].Lessons[0].Ticks, err)
	}
	if list, err := a.Memories.List(); err != nil || len(list) != 2 || list[0].ID != "b" || list[1].Enabled {
		t.Errorf("the memories are %+v, %v", list, err)
	}
	if o, err := a.Course.Open("first-program", "c"); err != nil || o.Files["main.c"] != "// mine \x00 é\r\n" || len(o.Files) != 2 {
		t.Errorf("the code is %q, %v", o.Files, err)
	}
	if v, err := a.Tutor.Thread("ABC2"); err != nil || len(v.Messages) != 2 || v.Messages[0].Text != "Why \x00?" || !v.Messages[0].Spoken || v.Messages[1].Error != "Stopped." || v.Choice.Model != "claude-opus-5-6" {
		t.Errorf("the conversation is %+v, %v", v, err)
	}

	// Until the window is there everything is as it was, and then nothing is gone.
	for _, folder := range []string{"", putAwayTo} {
		for name, text := range olderFiles {
			if got, err := os.ReadFile(filepath.Join(dir, folder, name)); err != nil || string(got) != text {
				t.Errorf("%s in %q is %q, %v", name, folder, got, err)
			}
		}
		if err := putAway(a.db, dir); err != nil {
			t.Fatal(err)
		}
	}
	if left := present(dir); len(left) > 0 {
		t.Errorf("still there: %q", left)
	}
}

// What cannot be read stops neither the rest nor an answer, and the learner has to know where it is.
func TestDamagedFilesOfTheVersionBefore(t *testing.T) {
	dir := t.TempDir()
	put(t, dir, olderFiles)
	damaged := []string{"progress.json", "settings.json", "memories.json", "themes.json", "work/first-program.c.json", "chats/DAMAGED.json"}
	for _, name := range damaged {
		put(t, dir, map[string]string{name: `{"cut`})
	}
	a := start(t, dir)
	said := a.Settings.Damaged()
	for _, name := range damaged {
		if !slices.ContainsFunc(said, func(s string) bool { return strings.HasSuffix(s, filepath.Join(putAwayTo, name)+".") }) {
			t.Errorf("%s is not named in %q", name, said)
		}
	}
	if len(said) != len(damaged) || len(a.Settings.Damaged()) > 0 {
		t.Errorf("not each is said once: %q", said)
	}
	if who, err := a.Tutor.whoIn("ABC2"); err != nil {
		t.Error(err)
	} else if _, _, _, err := a.Tutor.request("ABC2", who, tutor.How{}); err != nil {
		t.Errorf("no question can be asked: %v", err)
	}
	if o, err := a.Course.Open("first-program", "c"); err != nil || o.Files["main.c"] != o.Starter["main.c"] {
		t.Errorf("the lesson opens with %v, %v", o.Files, err)
	}
	if list, err := a.Memories.List(); err != nil || len(list) != 4 {
		t.Errorf("there are %d memories, %v", len(list), err)
	}
}

// A new version that never showed its window leaves the files to the one before, which goes on writing them.
func TestTheVersionBeforeWasUsedOnceMore(t *testing.T) {
	dir := t.TempDir()
	put(t, dir, olderFiles)
	start(t, dir)
	put(t, dir, map[string]string{"work/first-program.c.json": `{"main.c": "// later"}`})
	a := start(t, dir)
	if o, err := a.Course.Open("first-program", "c"); err != nil || o.Files["main.c"] != "// later" {
		t.Errorf("the code is %q, %v", o.Files, err)
	}
	if kept, _ := filepath.Glob(filepath.Join(dir, "data.unused-*.db")); len(kept) != 1 {
		t.Errorf("what was there is gone: %q", kept)
	}
}

// Killed while the files were moved: those that are left are not all there is.
func TestAMoveThatWasCutOffGoesOn(t *testing.T) {
	dir := t.TempDir()
	put(t, dir, olderFiles)
	a := start(t, dir)
	if err := a.db.Write(func(tx *sql.Tx) error { return store.Keep(tx, olderKept, "moving") }); err != nil {
		t.Fatal(err)
	}
	if err := move(dir, []string{"progress.json", "work"}, putAwayTo); err != nil {
		t.Fatal(err)
	}
	a = start(t, dir)
	if o, err := a.Course.Open("first-program", "c"); err != nil || !strings.HasPrefix(o.Files["main.c"], "// mine") {
		t.Errorf("the code is %q, %v", o.Files, err)
	}
	if err := putAway(a.db, dir); err != nil {
		t.Fatal(err)
	}
	if left := present(dir); len(left) > 0 {
		t.Errorf("still there: %q", left)
	}
}

// The page says that a deleted conversation goes from the app's older copies too.
func TestADeletedConversationIsNowhere(t *testing.T) {
	dir := t.TempDir()
	put(t, dir, olderFiles)
	a := start(t, dir)
	if err := putAway(a.db, dir); err != nil {
		t.Fatal(err)
	}
	other, err := a.Tutor.NewThread("", "")
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"data.copy.db", "data.version-3.db", "data.damaged-2027-01-02-150405.000.db"} {
		if err := a.db.CopyTo(filepath.Join(dir, name)); err != nil {
			t.Fatal(err)
		}
	}
	if err := a.Tutor.DeleteThread("ABC2"); err != nil {
		t.Fatal(err)
	}
	if err := filepath.WalkDir(dir, func(path string, e os.DirEntry, err error) error {
		if err != nil || e.IsDir() {
			return err
		}
		data, err := os.ReadFile(path)
		if strings.Contains(string(data), "ABC2") || e.Name() == "ABC2.json" {
			t.Errorf("it is still in %s", path)
		}
		if strings.HasPrefix(e.Name(), "data.") && strings.HasSuffix(path, ".db") && !strings.Contains(string(data), other.ID) {
			t.Errorf("the other conversation is gone from %s", path)
		}
		if strings.Contains(path, ".half") {
			t.Errorf("%s was left", path)
		}

		return err
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, putAwayTo, "progress.json")); err != nil {
		t.Error("the rest of what was put away is gone too")
	}
}

func TestADamagedCopyIsNamedWhenAConversationIsDeleted(t *testing.T) {
	dir := t.TempDir()
	a := start(t, dir)
	thread, err := a.Tutor.NewThread("", "")
	if err != nil {
		t.Fatal(err)
	}
	put(t, dir, map[string]string{"data.damaged-2027-01-02-150405.000.db": strings.Repeat("no database ", 1000)})
	if err := a.Tutor.DeleteThread(thread.ID); err == nil || !strings.Contains(err.Error(), "data.damaged-2027-01-02") {
		t.Errorf("%v", err)
	}
	if _, err := a.Tutor.Thread(thread.ID); err == nil {
		t.Error("it was not deleted")
	}
}
