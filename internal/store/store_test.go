package store

import (
	"bytes"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func opened(t *testing.T, path string, undone bool) (*Store, []string) {
	t.Helper()
	s, notes, err := Open(path, undone)
	if err != nil {
		t.Fatal(err)
	}

	return s, notes
}

func keep(t *testing.T, s *Store, value string) {
	t.Helper()
	if err := s.Write(func(tx *sql.Tx) error { return Keep(tx, "a", value) }); err != nil {
		t.Fatal(err)
	}
}

func holds(t *testing.T, s *Store, want string) {
	t.Helper()
	if got, _, err := Kept(s, "a"); got != want || err != nil {
		t.Errorf("there is %q, want %q, %v", got, want, err)
	}
}

// The learner goes on with the copy, knows it, and still has the damaged file.
func TestADamagedFileMakesRoomForItsCopy(t *testing.T) {
	path := filepath.Join(t.TempDir(), "data.db")
	for name, harm := range map[string]func([]byte) []byte{
		"no database": func([]byte) []byte { return []byte("{\"cut") },
		"emptied":     func([]byte) []byte { return []byte{} }, // what a power cut can leave, and SQLite takes for a new file
		"cut off":     func(b []byte) []byte { return b[:len(b)/2] },
		"overwritten": func(b []byte) []byte { return append(b[:5000:5000], bytes.Repeat([]byte{7}, len(b)-5000)...) },
	} {
		t.Run(name, func(t *testing.T) {
			s, _ := opened(t, path, false)
			keep(t, s, "in the copy")
			if err := s.Copy(); err != nil {
				t.Fatal(err)
			}
			keep(t, s, "later")
			if err := s.Close(); err != nil {
				t.Fatal(err)
			}
			data, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			data = harm(data)
			if err := os.WriteFile(path, data, 0o600); err != nil {
				t.Fatal(err)
			}

			s, notes := opened(t, path, false)
			defer s.Close()
			holds(t, s, "in the copy")
			if len(notes) != 1 {
				t.Fatalf("it says %q", notes)
			}
			_, moved, _ := strings.Cut(notes[0], "is kept as ")
			if kept, err := os.ReadFile(strings.TrimSuffix(moved, ".")); err != nil || len(data) > 0 && !bytes.Equal(kept, data) {
				t.Errorf("the damaged file is not where %q says: %v", notes[0], err)
			}
		})
	}
}

func TestWithoutAGoodCopyItBeginsAnew(t *testing.T) {
	path := filepath.Join(t.TempDir(), "data.db")
	for _, name := range []string{path, copyOf(path)} {
		if err := os.WriteFile(name, []byte("nothing of use"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	s, notes := opened(t, path, false)
	defer s.Close()
	keep(t, s, "new")
	if len(notes) != 2 {
		t.Errorf("it says %q", notes)
	}
}

// An app that does not know a file's version must leave it alone, except for one that never came up.
func TestAFileOfANewerVersion(t *testing.T) {
	path := filepath.Join(t.TempDir(), "data.db")
	s, _ := opened(t, path, false)
	keep(t, s, "before")
	if err := s.CopyTo(versionOf(path, newest())); err != nil { // as the newer version does
		t.Fatal(err)
	}
	if _, err := s.w.Exec("PRAGMA user_version = 999"); err != nil {
		t.Fatal(err)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	if _, _, err := Open(path, false); !errors.Is(err, ErrNewer) {
		t.Fatalf("it opens: %v", err)
	}
	s, _ = opened(t, path, true)
	defer s.Close()
	holds(t, s, "before")
	if newer, _ := filepath.Glob(filepath.Join(filepath.Dir(path), "data.newer-*.db")); len(newer) != 1 {
		t.Errorf("the newer file is gone: %q", newer)
	}
}

// A log that outlived its file is played into whatever has the file's name next.
func TestAMissingFileLeavesItsLogBehind(t *testing.T) {
	path := filepath.Join(t.TempDir(), "data.db")
	s, _ := opened(t, path, false)
	keep(t, s, "in the copy")
	if err := s.Copy(); err != nil {
		t.Fatal(err)
	}
	keep(t, s, "later")
	log, err := os.ReadFile(path + "-wal")
	if err := errors.Join(err, s.Close(), os.Remove(path), os.WriteFile(path+"-wal", log, 0o600)); err != nil {
		t.Fatal(err)
	}
	s, notes := opened(t, path, false)
	defer s.Close()
	holds(t, s, "in the copy")
	if len(notes) != 1 {
		t.Errorf("it says %q", notes)
	}
}

// Conversations and code are nobody else's on a shared computer, and what was deleted is gone from the disk.
func TestWhatIsInTheFileIsPrivate(t *testing.T) {
	dir := t.TempDir()
	s, _ := opened(t, filepath.Join(dir, "data.db"), false)
	keep(t, s, "said in confidence")
	if err := s.Copy(); err != nil {
		t.Fatal(err)
	}
	files, err := os.ReadDir(dir)
	if err != nil || len(files) != 4 {
		t.Fatalf("there are %v, %v", files, err)
	}
	for _, f := range files {
		if info, err := f.Info(); err != nil || info.Mode().Perm() != 0o600 {
			t.Errorf("%s has the rights %v, %v", f.Name(), info.Mode(), err)
		}
	}
	err = s.Write(func(tx *sql.Tx) error {
		_, err := tx.Exec("DELETE FROM kept")

		return err
	})
	if err := errors.Join(err, s.Copy(), s.Close()); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"data.db", "data.copy.db"} {
		if data, err := os.ReadFile(filepath.Join(dir, name)); err != nil || bytes.Contains(data, []byte("in confidence")) {
			t.Errorf("%s still has it, %v", name, err)
		}
	}
}

// older is a file as the app left it after its first changes, with something in it.
func older(t *testing.T, version int, holds string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "data.db")
	db, err := connect(path, 1)
	if err != nil {
		t.Fatal(err)
	}
	for n := 1; n <= version; n++ {
		names, _ := filepath.Glob(fmt.Sprintf("migrations/%03d_*.sql", n))
		change, err := os.ReadFile(names[0])
		if err == nil {
			_, err = db.Exec(string(change))
		}
		if err != nil {
			t.Fatal(err)
		}
	}
	if _, err := db.Exec(fmt.Sprintf("%s; PRAGMA user_version = %d", holds, version)); err != nil {
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}

	return path
}

func TestAnOldConversationGoesOnWithWhoAnsweredLast(t *testing.T) {
	path := older(t, 7, `
		INSERT INTO threads SELECT value, 'a title', '', '', 5 FROM json_each('["api", "back", "empty", "failed", "local", "unknown"]');
		INSERT INTO messages (thread, id, role, text, at, spoken, error, provider) VALUES
			('api', '1', 'learner', 'why?', 1, 0, '', ''), ('api', '2', 'tutor', 'so', 2, 0, '', 'Sonnet 5.6 (API)'),
			('back', '3', 'tutor', 'so', 1, 0, '', 'Local tutor'), ('back', '4', 'tutor', 'so', 2, 0, '', 'Opus 5.6'), ('back', '5', 'learner', 'why?', 3, 0, '', ''),
			('failed', '6', 'learner', 'why?', 1, 0, '', ''), ('failed', '7', 'tutor', '', 2, 0, 'no tutor', ''),
			('local', '8', 'tutor', 'so', 1, 0, '', 'Haiku 5.5'), ('local', '9', 'tutor', 'so', 2, 0, '', 'Local tutor'),
			('unknown', '10', 'tutor', 'so', 1, 0, '', 'somebody')`)
	s, _ := opened(t, path, false)
	defer s.Close()
	got := ""
	if err := Each(s, func(scan func(...any) error) error {
		var id, provider, model string
		err := scan(&id, &provider, &model)
		got += fmt.Sprintf("%s: %s %s\n", id, provider, model)

		return err
	}, "SELECT id, provider, model FROM threads ORDER BY id"); err != nil {
		t.Fatal(err)
	}
	if want := "api: anthropic claude-sonnet-5-6\nback: claude claude-opus-5-6\nempty:  \nfailed:  \nlocal: local \nunknown:  \n"; got != want {
		t.Errorf("they have\n%s", got)
	}
}

// The learner's file has the first changes already, and gets only those that came later.
func TestAFileOfEveryOlderVersionIsBroughtOn(t *testing.T) {
	schema := func(s *Store) (all string) {
		if err := Each(s, func(scan func(...any) error) error {
			var sql string
			err := scan(&sql)
			all += sql + "\n"

			return err
		}, "SELECT COALESCE(sql, '') FROM sqlite_schema ORDER BY name"); err != nil {
			t.Fatal(err)
		}

		return all
	}
	fresh, _ := opened(t, filepath.Join(t.TempDir(), "data.db"), false)
	defer fresh.Close()
	files, err := migrationFiles.ReadDir("migrations")
	if err != nil {
		t.Fatal(err)
	}
	for at := 1; at < len(files); at++ {
		if !strings.HasPrefix(files[at].Name(), fmt.Sprintf("%03d_", at+1)) {
			t.Errorf("%s is number %d", files[at].Name(), at+1)
		}
		path := older(t, at, "INSERT INTO kept VALUES ('a', 'old')")
		s, _ := opened(t, path, false)
		holds(t, s, "old")
		if schema(s) != schema(fresh) {
			t.Errorf("from version %d it becomes\n%s", at, schema(s))
		}
		if err := s.Close(); err != nil {
			t.Fatal(err)
		}
		if !exists(versionOf(path, at)) {
			t.Errorf("there is no copy of version %d", at)
		}
	}
}
