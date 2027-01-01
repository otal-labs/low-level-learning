// Package work keeps what the learner writes for each lesson, in C and in C++, and every version of it that was worth keeping.
package work

import (
	"bytes"
	"compress/flate"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"
	"time"

	"github.com/otal-labs/low-level-learning/curriculum"
	"github.com/otal-labs/low-level-learning/internal/history"
	"github.com/otal-labs/low-level-learning/internal/store"
)

// Place is a lesson in a language.
type Place struct {
	Lesson   string
	Language curriculum.Language
}

// Files are texts by name.
type Files map[string]string

// Load returns the learner's files, and nil when there are none yet.
func Load(from store.Reader, p Place) (Files, error) {
	files, _, err := load(from, p)

	return files, err
}

func load(from store.Reader, p Place) (files Files, saved time.Time, err error) {
	var text string
	var at int64
	err = from.QueryRow("SELECT files, saved FROM work WHERE lesson = ? AND language = ?", p.Lesson, p.Language).Scan(&text, &at)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, saved, nil
	}
	if err == nil {
		err = json.Unmarshal([]byte(text), &files)
	}
	if err != nil {
		return nil, saved, fmt.Errorf("read your code: %w", err)
	}

	return files, store.Time(at), nil
}

// Put replaces the learner's files.
func Put(tx *sql.Tx, p Place, files Files, at time.Time) error {
	text, err := json.Marshal(files)
	if err == nil {
		_, err = tx.Exec("INSERT INTO work (lesson, language, files, saved) VALUES (?, ?, ?, ?) ON CONFLICT DO UPDATE SET files = excluded.files, saved = excluded.saved",
			p.Lesson, p.Language, string(text), store.Nano(at))
	}
	if err != nil {
		return fmt.Errorf("save your code: %w", err)
	}

	return nil
}

// quiet is how long code is left alone before it is worth a version.
const quiet = 2 * time.Minute

// often is how often somebody who writes on and on gets one, by the clock.
const often = 10 * time.Minute

// Save replaces the learner's files while they type. What was there for a while becomes a version first.
func Save(tx *sql.Tx, p Place, files, starter Files, at time.Time) error {
	old, saved, err := load(tx, p)
	if err != nil {
		return err
	}
	if old != nil && (at.Sub(saved) >= quiet || !at.Truncate(often).Equal(saved.Truncate(often))) && !same(old, files) {
		if _, err := Keep(tx, p, old, starter, history.Wrote, saved); err != nil {
			return err
		}
	}

	return Put(tx, p, files, at)
}

// Replace puts other files in the place of the learner's, which become a version first when they are not one.
func Replace(tx *sql.Tx, p Place, files, starter Files, how history.How, at time.Time) error {
	old, saved, err := load(tx, p)
	if err != nil {
		return err
	}
	if old != nil {
		if _, err := Keep(tx, p, old, starter, history.Wrote, saved); err != nil {
			return err
		}
	}
	if _, err := Keep(tx, p, files, starter, how, at); err != nil {
		return err
	}

	return Put(tx, p, files, at)
}

// more says what a version that was kept for one reason and is used again is called then.
var more = []history.How{history.Wrote, history.Ran, history.Checked}

// Keep makes a version of files and returns its ID. When they are the last one already, that one only learns what else was done with it. The
// code that the exercise began with is none until something else was written, and its ID is 0.
func Keep(tx *sql.Tx, p Place, files, starter Files, how history.How, at time.Time) (int64, error) {
	var id int64
	var was history.How
	var packed []byte
	last := starter
	err := tx.QueryRow("SELECT id, how, files FROM code_versions WHERE lesson = ? AND language = ? ORDER BY id DESC LIMIT 1", p.Lesson, p.Language).Scan(&id, &was, &packed)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return 0, fmt.Errorf("read the last version: %w", err)
	}
	if err == nil {
		if last, err = unpack(packed); err != nil {
			return 0, err
		}
	}
	if same(last, files) {
		if before := slices.Index(more, was); before >= 0 && slices.Index(more, how) > before {
			if _, err := tx.Exec("UPDATE code_versions SET how = ?, at = ? WHERE id = ?", how, store.Nano(at), id); err != nil {
				return 0, fmt.Errorf("keep a version: %w", err)
			}
		}

		return id, nil
	}
	if packed, err = pack(files); err != nil {
		return 0, err
	}
	done, err := tx.Exec("INSERT INTO code_versions (lesson, language, at, how, files) VALUES (?, ?, ?, ?, ?)", p.Lesson, p.Language, store.Nano(at), how, packed)
	if err != nil {
		return 0, fmt.Errorf("keep a version: %w", err)
	}

	return done.LastInsertId()
}

// Passed marks a version whose code passed every check.
func Passed(tx *sql.Tx, id int64) error {
	_, err := tx.Exec("UPDATE code_versions SET passed = 1 WHERE id = ?", id)

	return err
}

// Versions returns every version, the oldest first, without the count of lines. What is in the editor comes last when it is none yet, with the ID 0.
func Versions(from store.Reader, p Place, starter Files) ([]history.Kept, error) {
	list := []history.Kept{}
	last := starter
	if err := store.Each(from, func(scan func(...any) error) error {
		var v history.Kept
		var at int64
		var packed []byte
		err := scan(&v.ID, &at, &v.How, &v.Passed, &packed)
		if err == nil {
			last, err = unpack(packed)
		}
		v.At, v.Parts = store.Time(at), Parts(last)
		list = append(list, v)

		return err
	}, "SELECT id, at, how, passed, files FROM code_versions WHERE lesson = ? AND language = ? ORDER BY id", p.Lesson, p.Language); err != nil {
		return nil, err
	}
	now, saved, err := load(from, p)
	if err != nil {
		return nil, err
	}
	if now != nil && !same(now, last) {
		list = append(list, history.Kept{Version: history.Version{At: saved, How: history.Wrote}, Parts: Parts(now)})
	}
	if len(list) > 0 {
		list[len(list)-1].Now = true
	}

	return list, nil
}

// Version returns the files of one.
func Version(from store.Reader, p Place, id int64) (Files, error) {
	var packed []byte
	if err := from.QueryRow("SELECT files FROM code_versions WHERE id = ? AND lesson = ? AND language = ?", id, p.Lesson, p.Language).Scan(&packed); err != nil {
		return nil, fmt.Errorf("read the version: %w", err)
	}

	return unpack(packed)
}

// Thin removes versions from before a time that nothing was done with, but for the last one of each day.
func Thin(tx *sql.Tx, before time.Time) error {
	_, err := tx.Exec(`DELETE FROM code_versions WHERE how = ?1 AND NOT passed AND at < ?2
		AND id NOT IN (SELECT MAX(id) FROM code_versions GROUP BY lesson, language, at / ?3)`, history.Wrote, store.Nano(before), int64(24*time.Hour))

	return err
}

func same(a, b Files) bool {
	if len(a) != len(b) {
		return false
	}
	for name, text := range a {
		if other, found := b[name]; !found || other != text {
			return false
		}
	}

	return true
}

// Parts are the files with main first, as the editor has them.
func Parts(files Files) []history.Part {
	out := make([]history.Part, 0, len(files))
	for name, text := range files {
		out = append(out, history.Part{Name: name, Text: text})
	}
	slices.SortFunc(out, func(a, b history.Part) int {
		if first := strings.HasPrefix(a.Name, "main."); first != strings.HasPrefix(b.Name, "main.") {
			if first {
				return -1
			}

			return 1
		}

		return strings.Compare(a.Name, b.Name)
	})

	return out
}

func pack(files Files) ([]byte, error) {
	var b bytes.Buffer
	w, err := flate.NewWriter(&b, flate.DefaultCompression)
	if err == nil {
		err = errors.Join(json.NewEncoder(w).Encode(files), w.Close())
	}
	if err != nil {
		return nil, fmt.Errorf("keep a version: %w", err)
	}

	return b.Bytes(), nil
}

func unpack(packed []byte) (files Files, err error) {
	text, err := io.ReadAll(flate.NewReader(bytes.NewReader(packed)))
	if err == nil {
		err = json.Unmarshal(text, &files)
	}
	if err != nil {
		return nil, fmt.Errorf("read a version: %w", err)
	}

	return files, nil
}
