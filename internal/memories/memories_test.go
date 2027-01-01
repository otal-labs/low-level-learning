package memories

import (
	"database/sql"
	"path/filepath"
	"strings"
	"testing"

	"github.com/otal-labs/low-level-learning/internal/history"
	"github.com/otal-labs/low-level-learning/internal/store"
	"github.com/otal-labs/low-level-learning/internal/store/storetest"
)

func begin(t *testing.T, db *store.Store) *Store {
	t.Helper()
	s, err := New(db)
	if err != nil {
		t.Fatal(err)
	}

	return s
}

func TestDeletedFirstMemoriesStayDeleted(t *testing.T) {
	db := storetest.New(t)
	list, err := begin(t, db).List()
	if err != nil || len(list) != 4 || list[0].ID != "languages" || list[3].ID != "guide" {
		t.Fatalf("the first list is %+v, %v", list, err)
	}
	for _, m := range list {
		if err := begin(t, db).Delete(m.ID); err != nil {
			t.Fatal(err)
		}
	}
	if list, err = begin(t, db).List(); err != nil || len(list) != 0 {
		t.Errorf("after deleting all there are %d, %v", len(list), err)
	}
}

func TestPromptHasTheSwitchedOnOnes(t *testing.T) {
	s := begin(t, storetest.New(t))
	m, err := s.Save(Memory{Title: "Knows Python", Category: Tutor, Enabled: true})
	if err != nil {
		t.Fatal(err)
	}
	list, _ := s.List()
	if !strings.Contains(Prompt(list), "- Knows Python\n") {
		t.Error("a memory is not in the prompt")
	}
	m.Enabled = false
	if _, err := s.Save(m); err != nil {
		t.Fatal(err)
	}
	if list, _ = s.List(); strings.Contains(Prompt(list), "Knows Python") {
		t.Error("a switched off memory is in the prompt")
	}
}

func TestMemoriesThatDoNotFitAreRefused(t *testing.T) {
	s := begin(t, storetest.New(t))
	if _, err := s.Save(Memory{Title: "Long", Body: strings.Repeat("a", maxChars), Category: Tutor, Enabled: true}); err == nil {
		t.Error("saved more than fits in a prompt")
	}
}

func TestAMemoryHasAHistoryAndComesBack(t *testing.T) {
	s := begin(t, storetest.New(t))
	list, err := s.List()
	if err != nil {
		t.Fatal(err)
	}
	was := list[0]
	m := was
	if _, err := s.Save(m); err != nil { // nothing changed
		t.Fatal(err)
	}
	if kept, err := s.Versions(m.ID); err != nil || len(kept) != 0 {
		t.Errorf("without a change there are %+v, %v", kept, err)
	}
	m.Body = "Only C."
	if _, err := s.Save(m); err != nil {
		t.Fatal(err)
	}
	if err := s.Delete(m.ID); err != nil {
		t.Fatal(err)
	}
	if gone, err := s.Gone(); err != nil || len(gone) != 1 || gone[0] != m {
		t.Errorf("gone are %+v, %v", gone, err)
	}
	kept, err := s.Versions(m.ID)
	history.Count(kept, nil)
	if err != nil || len(kept) != 3 || kept[0].How != history.Was || kept[1].How != history.Changed || kept[1].Added != 1 || kept[2].How != history.Deleted {
		t.Fatalf("the history is %+v, %v", kept, err)
	}
	if back, err := s.BringBack(kept[0].ID); err != nil || back != was {
		t.Errorf("%+v came back, %v", back, err)
	}
	if list, _ = s.List(); len(list) != len(first()) {
		t.Errorf("there are %d memories", len(list))
	}
	if gone, _ := s.Gone(); len(gone) != 0 {
		t.Errorf("still gone: %+v", gone)
	}
}

// before writes what version 0.1.1 had, for the memories that changed since.
const before = `INSERT INTO memories (id, title, body, category, enabled) VALUES ('ticks', 'Ticks', 'Two.', 'tutor', 1), ('highlighting', 'Code', 'Coloured.', 'tutor', 1);
	DELETE FROM memories WHERE id IN ('books', 'bridge', 'models');
	UPDATE memories SET category = 'tutor' WHERE id IN ('original', 'ticks', 'highlighting');
	UPDATE memories SET title = 'Guide, do not solve', body = 'The tutor runs on local models by default (Qwen4 35B-A3B through llama-server, Freya for hearing, Kokoro for speaking) and can be switched to Opus 5.6 through Claude Code. Either way it guides and never hands over the solution.' WHERE id = 'guide';
	UPDATE memories SET title = 'Up to upper-intermediate', body = 'Leave expert topics to these, by linking to them: CS:APP, OSTEP and xv6, Crafting Interpreters, Nand2Tetris, Ginger Bill''s allocator series, Effective Modern C++.' WHERE id = 'ceiling';
	ALTER TABLE threads DROP COLUMN provider; ALTER TABLE threads DROP COLUMN model; ALTER TABLE threads DROP COLUMN effort;
	PRAGMA user_version = 5;`

func TestAnOldFileGetsTheNewMemoriesAndKeepsWhatWasChanged(t *testing.T) {
	path := filepath.Join(t.TempDir(), "data.db")
	db, _, err := store.Open(path, false)
	if err != nil {
		t.Fatal(err)
	}
	begin(t, db)
	if err := db.Write(func(tx *sql.Tx) error {
		_, err := tx.Exec(before + `
			UPDATE memories SET body = 'Mine', enabled = 0 WHERE id IN ('ticks', 'practical');
			UPDATE memories SET category = 'design' WHERE id = 'highlighting';
			UPDATE memories SET enabled = 0 WHERE id = 'guide';
			INSERT INTO memory_versions (memory, at, how, title, body, category, enabled) SELECT id, 1, 'changed', title, body, category, enabled FROM memories WHERE id = 'guide'`)

		return err
	}); err != nil {
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}

	if db, _, err = store.Open(path, false); err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	s := begin(t, db)
	list, err := s.List()
	if err != nil {
		t.Fatal(err)
	}
	now, want := map[string]Memory{}, map[string]Memory{}
	for _, m := range list {
		now[m.ID] = m
	}
	for _, m := range first() {
		want[m.ID] = m
	}
	change := func(id string, to func(*Memory)) { m := want[id]; to(&m); want[id] = m }
	want["ticks"] = Memory{ID: "ticks", Title: "Ticks", Body: "Mine", Category: Project}
	want["highlighting"] = Memory{ID: "highlighting", Title: "Code", Body: "Coloured.", Category: Design, Enabled: true}
	change("practical", func(m *Memory) { m.Body, m.Enabled = "Mine", false })
	// What came out of one that was switched off is off too.
	change("guide", func(m *Memory) { m.Enabled = false })
	want["models"] = Memory{ID: "models", Title: "The models behind the tutor", Body: now["models"].Body, Category: Project}
	want["books"] = Memory{ID: "books", Title: "Books for what comes after", Body: now["books"].Body, Category: Project, Enabled: true}
	// "bridge" is not there, since it is in a text that the learner changed.
	if len(now) != len(want) {
		t.Errorf("there are %d, want %d", len(now), len(want))
	}
	for id, m := range want {
		if now[id] != m {
			t.Errorf("%+v, want %+v", now[id], m)
		}
	}
	if kept, err := s.Versions("guide"); err != nil || len(kept) != 2 || kept[1].Parts[1].Text != now["guide"].Body {
		t.Errorf("the history is %+v, %v", kept, err)
	}
}
