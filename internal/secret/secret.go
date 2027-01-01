// Package secret keeps a key or a token in a file that only this account can read, the way gh keeps its token.
package secret

import (
	"errors"
	"io/fs"
	"os"
	"strings"

	"github.com/otal-labs/low-level-learning/internal/file"
)

// Store is one secret in one file. Nothing it returns as an error has the secret in it.
type Store struct{ path string }

// New keeps the secret in the file at path.
func New(path string) *Store { return &Store{path: path} }

// Load returns the secret, empty when none is saved or its file is damaged.
func (s *Store) Load() string {
	value := ""
	_, _ = file.Read(s.path, &value)

	return value
}

// Save keeps the secret, or deletes it when it is empty.
func (s *Store) Save(value string) error {
	value = strings.TrimSpace(value)
	if strings.ContainsAny(value, " \t\r\n") {
		return errors.New("there is a space or a line break in this. Copy only the key itself")
	}
	if value == "" {
		if err := os.Remove(s.path); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return errors.New("the key could not be deleted")
		}

		return nil
	}
	if err := file.Write(s.path, value); err != nil {
		return errors.New("the key could not be saved")
	}

	return nil
}
