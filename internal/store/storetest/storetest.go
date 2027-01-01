// Package storetest gives the tests of other packages a file of their own.
package storetest

import (
	"path/filepath"
	"testing"

	"github.com/otal-labs/low-level-learning/internal/store"
)

// New is an empty store that is gone with the test.
func New(t testing.TB) *store.Store {
	t.Helper()
	s, _, err := store.Open(filepath.Join(t.TempDir(), "data.db"), false)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })

	return s
}
