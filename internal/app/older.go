package app

import (
	"cmp"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
	"time"

	"github.com/otal-labs/low-level-learning/curriculum"
	"github.com/otal-labs/low-level-learning/internal/chat"
	"github.com/otal-labs/low-level-learning/internal/memories"
	"github.com/otal-labs/low-level-learning/internal/progress"
	"github.com/otal-labs/low-level-learning/internal/settings"
	"github.com/otal-labs/low-level-learning/internal/store"
	"github.com/otal-labs/low-level-learning/internal/themes"
	"github.com/otal-labs/low-level-learning/internal/work"
)

// Before there was a database, everything was in JSON files. The first start with one takes them over, and once the window is there they
// are moved into a folder. Until then the version before finds them as they were, should this one not come up.

// older are the files and folders of that time.
var older = []string{"progress.json", "settings.json", "memories.json", "themes.json", "work", "chats"}

// putAwayTo is the folder they are moved into.
const putAwayTo = "before-database"

// olderKept is where the store says how far this is: a print of the files that were taken over, then "moving", then "moved".
const olderKept = "older files"

func present(dir string) []string {
	var names []string
	for _, name := range older {
		if _, err := os.Lstat(filepath.Join(dir, name)); err == nil {
			names = append(names, name)
		}
	}

	return names
}

// printOf changes when one of the files does.
func printOf(dir string) (string, error) {
	var b strings.Builder
	for _, name := range present(dir) {
		if err := filepath.WalkDir(filepath.Join(dir, name), func(path string, e fs.DirEntry, err error) error {
			if err != nil || e.IsDir() {
				return err
			}
			info, err := e.Info()
			if err == nil {
				fmt.Fprintln(&b, path, info.Size(), info.ModTime().UnixNano())
			}

			return err
		}); err != nil {
			return "", fmt.Errorf("look at the files of the version before: %w", err)
		}
	}

	return b.String(), nil
}

// takeOver puts what is in the files into the store, all of it or nothing. It returns sentences about what could not be read.
func takeOver(db *store.Store, dir string) (notes []string, err error) {
	state, before, err := store.Kept(db, olderKept)
	if err != nil {
		return nil, err
	}
	files := present(dir)
	switch {
	case state == "moving":
		return nil, nil // putAway goes on with it
	case state == "moved" && len(files) > 0:
		folder := putAwayTo + "-" + time.Now().Format("2006-01-02-150405")
		if err := move(dir, files, folder); err != nil {
			return nil, err
		}

		return []string{"An older version of the app has saved files here since. They are not part of what you see now, and are kept in " + filepath.Join(dir, folder) + "."}, nil
	case state == "moved":
		return nil, nil
	case len(files) == 0:
		return nil, db.Write(func(tx *sql.Tx) error { return store.Keep(tx, olderKept, "moved") })
	}
	now, err := printOf(dir)
	if err != nil || state == now {
		return nil, err
	}
	if before { // the version before came back and was used
		if err := db.CopyTo(filepath.Join(dir, "data.unused-"+time.Now().Format("2006-01-02-150405")+".db")); err != nil {
			return nil, err
		}
	}
	err = db.Write(func(tx *sql.Tx) error {
		if again, _, err := store.Kept(tx, olderKept); err != nil || again != state {
			return cmp.Or(err, errors.New("another copy of the app is doing it"))
		}
		if err := store.Empty(tx); err != nil {
			return err
		}
		t := taking{tx: tx, dir: dir, harm: &damage{dir: dir}}
		if err := errors.Join(t.progress(), t.settings(), t.memories(), t.themes(), t.work(), t.chats()); err != nil {
			return err
		}
		notes = t.notes

		return store.Keep(tx, olderKept, now)
	})
	if err != nil {
		return nil, fmt.Errorf("take over your files of the version before. They are as they were: %w", err)
	}

	return notes, nil
}

// putAway moves the files that were taken over.
func putAway(db *store.Store, dir string) error {
	state, _, err := store.Kept(db, olderKept)
	if err != nil || state == "moved" {
		return err
	}
	// Said before the first one moves: a start that finds only some of them must not take those for all there is.
	if err := db.Write(func(tx *sql.Tx) error { return store.Keep(tx, olderKept, "moving") }); err != nil {
		return err
	}
	if err := move(dir, present(dir), putAwayTo); err != nil {
		return err
	}

	return db.Write(func(tx *sql.Tx) error { return store.Keep(tx, olderKept, "moved") })
}

func move(dir string, names []string, folder string) error {
	if err := os.MkdirAll(filepath.Join(dir, folder), 0o700); err != nil {
		return fmt.Errorf("put the files of the version before away: %w", err)
	}
	for _, name := range names {
		to := filepath.Join(dir, folder, name)
		if _, err := os.Lstat(to); err == nil {
			to += "-" + time.Now().Format("2006-01-02-150405")
		}
		if err := os.Rename(filepath.Join(dir, name), to); err != nil {
			return fmt.Errorf("put the files of the version before away: %w", err)
		}
	}

	return nil
}

// forgetOlder deletes a conversation's file among those that were put away. Ones that still wait for that stay: without one of them the next
// start would take the rest for newer than the database.
func forgetOlder(dir, id string) error {
	if !chatShape.MatchString(id + ".json") {
		return errors.New("this is no conversation")
	}
	files, err := filepath.Glob(filepath.Join(dir, putAwayTo+"*", "chats*", id+".*"))
	for _, path := range files {
		err = errors.Join(err, os.Remove(path))
	}

	return err
}

// taking is a run of it.
type taking struct {
	tx    *sql.Tx
	dir   string
	harm  *damage // has the words for what is missing
	notes []string
}

// read fills v from a file and says whether it could. What could not is told.
func (t *taking) read(name string, v any) bool {
	path := filepath.Join(t.dir, name)
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return false
	}
	if err == nil {
		// Into something else first, since half of a damaged file would stay in v.
		err = json.Unmarshal(data, reflect.New(reflect.TypeOf(v).Elem()).Interface())
	}
	if err != nil || strings.TrimSpace(string(data)) == "null" {
		t.notes = append(t.notes, t.harm.what(path)+" The file is kept as "+filepath.Join(t.dir, putAwayTo, name)+".")

		return false
	}

	return json.Unmarshal(data, v) == nil
}

// same tells when something is not in the store as it was in the file.
func (t *taking) same(name string, was, is any) {
	a, errA := json.Marshal(was)
	b, errB := json.Marshal(is)
	if errA != nil || errB != nil || string(a) != string(b) {
		t.notes = append(t.notes, "Something in "+name+" could not be taken over as it was. The file is kept as "+filepath.Join(t.dir, putAwayTo, name)+".")
	}
}

func (t *taking) progress() error {
	marks := progress.Marks{}
	if !t.read("progress.json", &marks) {
		return nil
	}
	for lesson, ticks := range marks {
		if err := progress.Save(t.tx, lesson, ticks); err != nil {
			return err
		}
	}
	got, err := progress.Load(t.tx)
	t.same("progress.json", marks, got)

	return err
}

func (t *taking) settings() error {
	v := settings.Defaults()
	if !t.read("settings.json", &v) {
		return nil
	}
	if err := settings.Put(t.tx, v); err != nil {
		return err
	}
	got, err := settings.Load(t.tx)
	t.same("settings.json", v, got)

	return err
}

func (t *taking) memories() error {
	list := []memories.Memory{}
	if !t.read("memories.json", &list) {
		return nil
	}
	if err := memories.Begin(t.tx, list); err != nil {
		return err
	}
	got, err := memories.Load(t.tx)
	t.same("memories.json", list, got)

	return err
}

func (t *taking) themes() error {
	list := []themes.Palette{}
	if !t.read("themes.json", &list) {
		return nil
	}
	for _, p := range list {
		if err := themes.Put(t.tx, p); err != nil {
			return err
		}
	}
	got, err := themes.Load(t.tx)
	t.same("themes.json", list, got)

	return err
}

// each calls take with the parts of every name in a folder that has the shape, and compares how many of them are in a table then.
func (t *taking) each(folder string, shape *regexp.Regexp, table string, take func(name string, parts []string) (bool, error)) error {
	entries, err := os.ReadDir(filepath.Join(t.dir, folder))
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("read the folder %s: %w", folder, err)
	}
	want, got := 0, 0
	for _, e := range entries {
		parts := shape.FindStringSubmatch(e.Name())
		if parts == nil {
			continue // put aside as damaged earlier, or of somebody else
		}
		taken, err := take(filepath.Join(folder, e.Name()), parts)
		if err != nil {
			return err
		}
		if taken {
			want++
		}
	}
	if err := t.tx.QueryRow("SELECT COUNT(*) FROM " + table).Scan(&got); err != nil {
		return fmt.Errorf("count what was taken over: %w", err)
	}
	if got != want {
		return fmt.Errorf("of %d files in %s only %d were taken over", want, folder, got)
	}

	return nil
}

var workShape = regexp.MustCompile(`^([^.]+)\.(c|cpp)\.json$`)

func (t *taking) work() error {
	return t.each("work", workShape, "work", func(name string, parts []string) (bool, error) {
		files, p := work.Files{}, work.Place{Lesson: parts[1], Language: curriculum.Language(parts[2])}
		if !t.read(name, &files) {
			return false, nil
		}
		info, err := os.Stat(filepath.Join(t.dir, name))
		if err != nil {
			return false, fmt.Errorf("read the time of %s: %w", name, err)
		}
		if err := work.Put(t.tx, p, files, info.ModTime()); err != nil {
			return false, err
		}
		got, err := work.Load(t.tx, p)
		t.same(name, files, got)

		return true, err
	})
}

var chatShape = regexp.MustCompile(`^([A-Z0-9]+)\.json$`)

func (t *taking) chats() error {
	return t.each("chats", chatShape, "threads", func(name string, parts []string) (bool, error) {
		thread := chat.Thread{}
		if !t.read(name, &thread) {
			return false, nil
		}
		thread.ID = parts[1] // the file's name was what counted
		if thread.Messages == nil {
			thread.Messages = []chat.Message{}
		}
		for _, m := range thread.Messages { // it goes on with who answered last, as those of migration 8 do
			if who := whoIs(m.Provider); who.Provider != "" {
				thread.Choice = who
			}
		}
		if err := chat.Put(t.tx, thread); err != nil {
			return false, err
		}
		got, err := chat.Load(t.tx, thread.ID)
		t.same(name, thread, got)

		return true, err
	})
}
