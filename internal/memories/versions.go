package memories

import (
	"database/sql"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/otal-labs/low-level-learning/internal/history"
	"github.com/otal-labs/low-level-learning/internal/store"
)

// keep makes a version of a memory. The first one is preceded by what it was until then.
func keep(tx *sql.Tx, was, is Memory, how history.How) error {
	add := func(m Memory, how history.How, at time.Time) error {
		_, err := tx.Exec("INSERT INTO memory_versions (memory, at, how, title, body, category, enabled) VALUES (?, ?, ?, ?, ?, ?, ?)",
			m.ID, store.Nano(at), how, m.Title, m.Body, m.Category, m.Enabled)

		return err
	}
	if was.ID != "" {
		var n int
		if err := tx.QueryRow("SELECT COUNT(*) FROM memory_versions WHERE memory = ?", was.ID).Scan(&n); err != nil {
			return fmt.Errorf("read the history: %w", err)
		}
		if n == 0 {
			if err := add(was, history.Was, time.Time{}); err != nil {
				return err
			}
		}
	}

	return add(is, how, time.Now())
}

var categories = map[Category]string{Tutor: "How you want to be taught", Design: "Design", Project: "Project"}

// Versions returns every version of a memory, the oldest first. One that was never changed has none.
func (s *Store) Versions(id string) ([]history.Kept, error) {
	list := []history.Kept{}
	err := store.Each(s.db, func(scan func(...any) error) error {
		var v history.Kept
		var at int64
		var m Memory
		err := scan(&v.ID, &at, &v.How, &m.Title, &m.Body, &m.Category, &m.Enabled)
		v.At = store.Time(at)
		if v.How != history.Deleted {
			used := "yes"
			if !m.Enabled {
				used = "no"
			}
			v.Parts = []history.Part{{Name: "Title", Text: m.Title}, {Name: "Text", Text: m.Body}, {Name: "Category", Text: categories[m.Category]}, {Name: "Switched on", Text: used}}
		}
		list = append(list, v)

		return err
	}, "SELECT id, at, how, title, body, category, enabled FROM memory_versions WHERE memory = ? ORDER BY id", id)
	if len(list) > 0 {
		list[len(list)-1].Now = true
	}

	return list, err
}

// Gone returns the deleted memories, the last one first.
func (s *Store) Gone() ([]Memory, error) {
	list := []Memory{}
	err := store.Each(s.db, func(scan func(...any) error) error {
		var m Memory
		err := scan(&m.ID, &m.Title, &m.Body, &m.Category, &m.Enabled)
		list = append(list, m)

		return err
	}, `SELECT memory, title, body, category, enabled FROM memory_versions
		WHERE id IN (SELECT MAX(id) FROM memory_versions GROUP BY memory) AND memory NOT IN (SELECT id FROM memories) ORDER BY id DESC`)

	return list, err
}

// BringBack makes a memory what it was in a version, also when it was deleted.
func (s *Store) BringBack(version int64) (m Memory, err error) {
	err = s.db.Write(func(tx *sql.Tx) error {
		if err := tx.QueryRow("SELECT memory, title, body, category, enabled FROM memory_versions WHERE id = ?", version).
			Scan(&m.ID, &m.Title, &m.Body, &m.Category, &m.Enabled); err != nil {
			return fmt.Errorf("read the version: %w", err)
		}
		list, err := Load(tx)
		if err != nil {
			return err
		}
		if i := slices.IndexFunc(list, func(o Memory) bool { return o.ID == m.ID }); i < 0 {
			list = append(list, m)
		} else if list[i] == m {
			return nil
		} else {
			list[i] = m
		}
		if err := fits(m, list); err != nil {
			return err
		}

		return errors.Join(keep(tx, m, m, history.Back), put(tx, m))
	})

	return m, err
}
