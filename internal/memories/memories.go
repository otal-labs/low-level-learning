// Package memories keeps the standing instructions that go into every request to a model.
package memories

import (
	"crypto/rand"
	"database/sql"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/otal-labs/low-level-learning/internal/history"
	"github.com/otal-labs/low-level-learning/internal/store"
)

// Category says who a memory is for.
type Category string

// The categories.
const (
	// Tutor memories say how the learner wants to be taught.
	Tutor Category = "tutor"
	// Design memories say how the app looks and behaves.
	Design Category = "design"
	// Project memories say how the app and its course are built. A learner can delete them.
	Project Category = "project"
)

// Memory is one standing instruction.
type Memory struct {
	ID       string   `json:"id"`
	Title    string   `json:"title"`
	Body     string   `json:"body"`
	Category Category `json:"category"`
	Enabled  bool     `json:"enabled"`
}

// maxChars bounds all memories in a prompt together, about 6000 tokens.
const maxChars = 24000

// Store keeps the memories.
type Store struct{ db *store.Store }

// began is kept once there were memories, so that the first list does not come back when the learner deleted all of it.
const began = "memories began"

// New returns the memories in the app's file, and writes the first list into a new one.
func New(db *store.Store) (*Store, error) {
	return &Store{db}, db.Write(func(tx *sql.Tx) error {
		if _, found, err := store.Kept(tx, began); err != nil || found {
			return err
		}

		return Begin(tx, first())
	})
}

// Begin keeps the first memories there are.
func Begin(tx *sql.Tx, list []Memory) error {
	for _, m := range list {
		if err := put(tx, m); err != nil {
			return err
		}
	}

	return store.Keep(tx, began, "yes")
}

func put(tx *sql.Tx, m Memory) error {
	_, err := tx.Exec(`INSERT INTO memories (id, title, body, category, enabled) VALUES (?, ?, ?, ?, ?)
		ON CONFLICT (id) DO UPDATE SET title = excluded.title, body = excluded.body, category = excluded.category, enabled = excluded.enabled`,
		m.ID, m.Title, m.Body, m.Category, m.Enabled)

	return err
}

// Load returns every memory in the order they were made.
func Load(from store.Reader) ([]Memory, error) {
	list := []Memory{}
	err := store.Each(from, func(scan func(...any) error) error {
		var m Memory
		err := scan(&m.ID, &m.Title, &m.Body, &m.Category, &m.Enabled)
		list = append(list, m)

		return err
	}, "SELECT id, title, body, category, enabled FROM memories ORDER BY position")

	return list, err
}

// List returns every memory in the order they were made.
func (s *Store) List() ([]Memory, error) { return Load(s.db) }

// Save adds a memory when its ID is empty, or replaces the one with its ID.
func (s *Store) Save(m Memory) (Memory, error) {
	m.Title, m.Body = strings.TrimSpace(m.Title), strings.TrimSpace(m.Body)
	if m.Title == "" {
		return m, errors.New("a memory needs a title")
	}
	if !slices.Contains([]Category{Tutor, Design, Project}, m.Category) {
		return m, fmt.Errorf("there is no category %q", m.Category)
	}
	err := s.db.Write(func(tx *sql.Tx) error {
		list, err := Load(tx)
		if err != nil {
			return err
		}
		i := slices.IndexFunc(list, func(other Memory) bool { return other.ID == m.ID })
		was, how := Memory{}, history.Made
		switch {
		case m.ID == "":
			m.ID = rand.Text()
			list = append(list, m)
		case i < 0:
			return errors.New("this memory was deleted")
		case list[i] == m:
			return nil
		default:
			was, how = list[i], history.Changed
			list[i] = m
		}
		if err := fits(m, list); err != nil {
			return err
		}

		return errors.Join(keep(tx, was, m, how), put(tx, m))
	})

	return m, err
}

func fits(m Memory, list []Memory) error {
	if used := len(Prompt(list)); m.Enabled && used > maxChars {
		return fmt.Errorf("the memories are too long together: %d characters, and %d fit. Shorten one or switch one off", used, maxChars)
	}

	return nil
}

// Delete removes a memory. Its history stays, and can bring it back.
func (s *Store) Delete(id string) error {
	return s.db.Write(func(tx *sql.Tx) error {
		list, err := Load(tx)
		if err != nil {
			return err
		}
		i := slices.IndexFunc(list, func(m Memory) bool { return m.ID == id })
		if i < 0 {
			return nil
		}
		if err := keep(tx, list[i], list[i], history.Deleted); err != nil {
			return err
		}
		_, err = tx.Exec("DELETE FROM memories WHERE id = ?", id)

		return err
	})
}

// Prompt is the part of a model's instructions that holds the memories, empty without any.
func Prompt(list []Memory) string {
	var b strings.Builder
	for _, part := range []struct {
		category Category
		heading  string
	}{
		{Tutor, "Standing instructions from the learner. Follow them in every answer."},
		{Design, "Background about how this app should look. Follow it when it matters, and do not bring it up yourself."},
		{Project, "Background about how this app is built. Follow it when it matters, and do not bring it up yourself."},
	} {
		heading := "\n\n" + part.heading + "\n"
		for _, m := range list {
			if !m.Enabled || m.Category != part.category {
				continue
			}
			b.WriteString(heading)
			heading = ""
			b.WriteString("- " + m.Title)
			if m.Body != "" {
				b.WriteString(": " + strings.ReplaceAll(m.Body, "\n", "\n  "))
			}
			b.WriteString("\n")
		}
	}

	return b.String()
}
