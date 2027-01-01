// Package themes keeps the themes that the learner made. The finished ones are in the page.
package themes

import (
	"crypto/rand"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/otal-labs/low-level-learning/internal/store"
)

// Corners is how round the corners are.
type Corners string

// The corners.
const (
	Round  Corners = ""
	Small  Corners = "small"
	Square Corners = "square"
)

// Depth is how far the frame around the panels lies below them.
type Depth string

// The depths.
const (
	Quiet Depth = ""
	Flat  Depth = "flat"
	Deep  Depth = "deep"
	// Tinted has the accent in it.
	Tinted Depth = "tinted"
)

// Fill is how the block of the next lesson on Home is filled, and a pointer in a drawing with it.
type Fill string

// The fills.
const (
	Soft Fill = ""
	Line Fill = "line"
	Full Fill = "full"
)

// Palette is a theme: its colours, each as "#rrggbb", which the page makes all the others out of, and its shape.
type Palette struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	// Dark says what it is for: the night, or the day.
	Dark   bool   `json:"dark"`
	Ground string `json:"ground"`
	Text   string `json:"text"`
	Accent string `json:"accent"`
	C      string `json:"c"`
	Cpp    string `json:"cpp"`
	// Code has a colour for each kind of a piece of code, such as "keyword".
	Code    map[string]string `json:"code"`
	Corners Corners           `json:"corners"`
	Depth   Depth             `json:"depth"`
	Fill    Fill              `json:"fill"`
}

var colour = regexp.MustCompile(`^#[0-9a-f]{6}$`)

// Store keeps the themes.
type Store struct{ db *store.Store }

// New returns the themes in the app's file.
func New(db *store.Store) *Store { return &Store{db} }

// List returns every theme in the order they were made.
func (s *Store) List() ([]Palette, error) { return Load(s.db) }

// Load returns every theme in the order they were made.
func Load(from store.Reader) ([]Palette, error) {
	list := []Palette{}
	err := store.Each(from, func(scan func(...any) error) error {
		var text string
		if err := scan(&text); err != nil {
			return err
		}
		var p Palette
		err := json.Unmarshal([]byte(text), &p)
		list = append(list, p)

		return err
	}, "SELECT palette FROM themes ORDER BY position")

	return list, err
}

// Put adds or replaces a theme as it is.
func Put(tx *sql.Tx, p Palette) error {
	text, err := json.Marshal(p)
	if err != nil {
		return fmt.Errorf("save the theme: %w", err)
	}
	_, err = tx.Exec("INSERT INTO themes (id, palette) VALUES (?, ?) ON CONFLICT (id) DO UPDATE SET palette = excluded.palette", p.ID, string(text))

	return err
}

// Save adds a theme when its ID is empty, or replaces the one with its ID.
func (s *Store) Save(p Palette) (Palette, error) {
	p.Name = strings.TrimSpace(p.Name)
	if p.Name == "" {
		return p, errors.New("a theme needs a name")
	}
	all := []string{p.Ground, p.Text, p.Accent, p.C, p.Cpp}
	for _, v := range p.Code {
		all = append(all, v)
	}
	for _, v := range all {
		if !colour.MatchString(v) {
			return p, fmt.Errorf("%q is not a colour. One looks like #1d6168", v)
		}
	}
	if !slices.Contains([]Corners{Round, Small, Square}, p.Corners) || !slices.Contains([]Depth{Quiet, Flat, Deep, Tinted}, p.Depth) || !slices.Contains([]Fill{Soft, Line, Full}, p.Fill) {
		return p, fmt.Errorf("the page knows no shape like %q, %q and %q", p.Corners, p.Depth, p.Fill)
	}
	err := s.db.Write(func(tx *sql.Tx) error {
		if p.ID == "" {
			p.ID = "own-" + rand.Text()
		} else if err := tx.QueryRow("SELECT id FROM themes WHERE id = ?", p.ID).Scan(&p.ID); errors.Is(err, sql.ErrNoRows) {
			return errors.New("this theme was deleted")
		}

		return Put(tx, p)
	})

	return p, err
}

// Delete removes a theme for good.
func (s *Store) Delete(id string) error {
	return s.db.Write(func(tx *sql.Tx) error {
		_, err := tx.Exec("DELETE FROM themes WHERE id = ?", id)

		return err
	})
}
