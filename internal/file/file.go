// Package file reads and replaces the small JSON files the app keeps its state in.
package file

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"sync/atomic"
	"time"
)

// Damaged is told the path of a file that could not be understood, and where it is now.
var Damaged atomic.Pointer[func(path, moved string)]

// Read fills v from a file and says whether there was one. A damaged file is given another name, so that nobody saves over it, and counts
// as none. One that cannot be read for another reason, such as its rights, may be whole and is an error.
func Read(path string, v any) (found bool, err error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("read %s: %w", filepath.Base(path), err)
	}
	// Into something else first, since half of a damaged file would stay in v.
	err = json.Unmarshal(data, reflect.New(reflect.TypeOf(v).Elem()).Interface())
	if err != nil || string(bytes.TrimSpace(data)) == "null" {
		return false, putAside(path)
	}

	return true, json.Unmarshal(data, v)
}

// putAside renames progress.json to progress.damaged-2027-01-02-150405.json.
func putAside(path string) error {
	ext := filepath.Ext(path)
	base := strings.TrimSuffix(path, ext) + ".damaged-" + time.Now().Format("2006-01-02-150405")
	moved := base + ext
	for n := 2; ; n++ {
		if _, err := os.Lstat(moved); err != nil {
			break
		}
		moved = fmt.Sprintf("%s-%d%s", base, n, ext)
	}
	if err := os.Rename(path, moved); err != nil {
		return fmt.Errorf("%s is damaged, and it could not be put aside: %w", path, err)
	}
	if tell := Damaged.Load(); tell != nil {
		(*tell)(path, moved)
	}

	return nil
}

// Write replaces a file in one step, so a crash leaves the old one or the new one. It makes the folder.
func Write(path string, v any) error {
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return fmt.Errorf("save %s: %w", filepath.Base(path), err)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return fmt.Errorf("save %s: %w", filepath.Base(path), err)
	}
	f, err := os.CreateTemp(filepath.Dir(path), ".saving-*")
	if err != nil {
		return fmt.Errorf("save %s: %w", filepath.Base(path), err)
	}
	defer os.Remove(f.Name()) // gone already when the rename worked
	_, err = f.Write(data)
	if err == nil {
		err = f.Sync()
	}
	err = errors.Join(err, f.Close())
	if err == nil {
		err = os.Rename(f.Name(), path)
	}
	if err != nil {
		return fmt.Errorf("save %s: %w", filepath.Base(path), err)
	}

	return nil
}
