// Package store is the one SQLite file the app keeps everything in, except secrets. The packages whose things are in it write their own
// queries; here is how it is opened, changed, checked and copied.
package store

import (
	"context"
	"database/sql"
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"modernc.org/sqlite"
	lib "modernc.org/sqlite/lib"
)

//go:embed migrations/*.sql
var migrationFiles embed.FS

// ErrNewer is for a file that a newer version of the app has written.
var ErrNewer = errors.New("your files were saved by a newer version of the app, and this one would not understand all of it. Nothing was changed. Install the newest version")

// Reader is what reads: a Store, or a transaction that sees its own changes.
type Reader interface {
	Query(query string, args ...any) (*sql.Rows, error)
	QueryRow(query string, args ...any) *sql.Row
}

// Store is the open file.
type Store struct {
	path string
	// w is the one connection that writes. With a write-ahead log the others read meanwhile.
	w, r *sql.DB
	// copying is held while files beside this one are made or changed.
	copying sync.Mutex
}

// Open opens the file, or makes it, and brings it to this version. A damaged one is put aside, and the copy takes its place. notes are
// sentences for the learner about that. undone says that the version before this start was newer and never came up, so that
// its changes to the file can be taken back.
func Open(path string, undone bool) (s *Store, notes []string, err error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return nil, nil, fmt.Errorf("make the app's folder: %w", err)
	}
	if !exists(path) && exists(copyOf(path)) { // also when the app was killed while it did what follows
		if _, err := aside(path, "missing"); err != nil { // a log that is left would be played into the copy
			return nil, nil, err
		}
		note, err := restore(path, copyOf(path))
		if err != nil {
			return nil, nil, err
		}
		notes = append(notes, "The app's file was missing"+note)
	}
	s, err = open(path)
	for try := 0; damaged(err) && try < 2; try++ {
		moved, putAside := aside(path, "damaged")
		if putAside != nil {
			return nil, nil, putAside
		}
		note := ", and its copy was no better, so the app begins anew."
		if try == 0 {
			if note, err = restore(path, copyOf(path)); err != nil {
				return nil, nil, err
			}
		} else if _, err := aside(copyOf(path), "damaged"); err != nil {
			return nil, nil, err
		}
		notes = append(notes, "The app's file was damaged"+note+" The damaged file is kept as "+moved+".")
		s, err = open(path)
	}
	if before := versionOf(path, newest()); errors.Is(err, ErrNewer) && undone && exists(before) {
		if _, err := aside(path, "newer"); err != nil {
			return nil, nil, err
		}
		if _, err := restore(path, before); err != nil {
			return nil, nil, err
		}
		s, err = open(path)
	}
	if err != nil {
		return nil, nil, err
	}

	return s, notes, nil
}

func open(path string) (*Store, error) {
	if err := own(path); err != nil {
		return nil, err
	}
	w, err := connect(path, 1)
	if err != nil {
		return nil, err
	}
	s := &Store{path: path, w: w}
	if err = check(w); err == nil {
		err = s.migrate() // not before the check: it would copy and change a damaged file
	}
	if err == nil {
		s.r, err = connect(path, 4)
	}
	if err != nil {
		_ = w.Close()

		return nil, err
	}

	return s, nil
}

func connect(path string, connections int) (*sql.DB, error) {
	q := url.Values{"_txlock": {"immediate"}, "_pragma": {
		"busy_timeout(5000)", "journal_mode(WAL)", "foreign_keys(1)",
		"synchronous(FULL)", // also what was saved a moment before the power went
		"secure_delete(1)",  // what the learner deleted is not left in the file
	}}
	db, err := sql.Open("sqlite", (&url.URL{Scheme: "file", OmitHost: true, Path: path, RawQuery: q.Encode()}).String())
	if err == nil {
		db.SetMaxOpenConns(connections)
		db.SetMaxIdleConns(connections)
		if err = db.Ping(); err != nil {
			_ = db.Close()
		}
	}
	if err != nil {
		return nil, fmt.Errorf("open %s: %w", filepath.Base(path), plain(err))
	}

	return db, nil
}

// own makes a file that nobody else on the computer can read. The log gets the rights of its file. Never for one that is open: closing it here
// takes away every lock that this process has on it, and the next program that only looks into the file then deletes the log.
func own(path string) error {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0o600)
	if err == nil {
		err = errors.Join(f.Chmod(0o600), f.Close())
	}
	if errors.Is(err, fs.ErrPermission) {
		return fmt.Errorf("the app may not write its file %s. Give yourself the right to write there, and start it again", path)
	}
	if err != nil {
		return fmt.Errorf("open the app's file: %w", err)
	}

	return nil
}

var errDamaged = errors.New("the file is damaged")

func check(db *sql.DB) error {
	var found string
	if err := db.QueryRow("PRAGMA quick_check(1)").Scan(&found); err != nil {
		return fmt.Errorf("check the file: %w", err)
	}
	if found != "ok" {
		return fmt.Errorf("%w: %s", errDamaged, found)
	}

	return nil
}

func code(err error) int {
	var failed *sqlite.Error
	if errors.As(err, &failed) {
		return failed.Code() & 0xff // the rest says more exactly where
	}

	return 0
}

func damaged(err error) bool {
	return errors.Is(err, errDamaged) || code(err) == lib.SQLITE_CORRUPT || code(err) == lib.SQLITE_NOTADB
}

// plain puts the one failure that a learner can do something about into words.
func plain(err error) error {
	if code(err) == lib.SQLITE_FULL {
		return fmt.Errorf("there is no room left on the disk, so nothing more can be saved. Make some room and try again (%w)", err)
	}

	return err
}

// newest is the version of the file that this app writes.
func newest() int {
	files, _ := fs.ReadDir(migrationFiles, "migrations")

	return len(files)
}

func (s *Store) migrate() error {
	var at int
	if err := s.w.QueryRow("PRAGMA user_version").Scan(&at); err != nil {
		return fmt.Errorf("read the version of the file: %w", err)
	}
	if at > newest() {
		return ErrNewer
	}
	if at == 0 && exists(copyOf(s.path)) { // as after a power cut. Taken for a new one, its copy would soon be as empty
		return fmt.Errorf("%w: it is empty", errDamaged)
	}
	if at > 0 && at < newest() {
		if err := s.CopyTo(versionOf(s.path, at)); err != nil {
			return err
		}
	}
	files, err := fs.ReadDir(migrationFiles, "migrations")
	if err != nil {
		return fmt.Errorf("list the changes of the file: %w", err)
	}
	for n := at; n < len(files); n++ {
		change, err := migrationFiles.ReadFile("migrations/" + files[n].Name())
		if err != nil {
			return fmt.Errorf("read a change of the file: %w", err)
		}
		if err := s.Write(func(tx *sql.Tx) error {
			_, err := tx.Exec(string(change) + "\nPRAGMA user_version = " + strconv.Itoa(n+1))

			return err
		}); err != nil {
			return fmt.Errorf("change the file (%s): %w", files[n].Name(), err)
		}
	}

	return nil
}

// Write changes the file: all that change does, or nothing when it returns an error.
func (s *Store) Write(change func(tx *sql.Tx) error) error {
	tx, err := s.w.BeginTx(context.Background(), nil)
	if err != nil {
		return fmt.Errorf("save: %w", plain(err))
	}
	defer func() { _ = tx.Rollback() }() // does nothing after a commit
	if err := change(tx); err != nil {
		return plain(err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("save: %w", plain(err))
	}

	return nil
}

// Query reads from the file.
func (s *Store) Query(query string, args ...any) (*sql.Rows, error) { return s.r.Query(query, args...) }

// QueryRow reads one row.
func (s *Store) QueryRow(query string, args ...any) *sql.Row { return s.r.QueryRow(query, args...) }

// Each calls read for every row.
func Each(from Reader, read func(scan func(...any) error) error, query string, args ...any) error {
	rows, err := from.Query(query, args...)
	if err != nil {
		return fmt.Errorf("read: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		if err := read(rows.Scan); err != nil {
			return fmt.Errorf("read: %w", err)
		}
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("read: %w", err)
	}

	return nil
}

// Kept returns a value by its name, and whether there is one.
func Kept(from Reader, name string) (string, bool, error) {
	var value string
	err := from.QueryRow("SELECT value FROM kept WHERE name = ?", name).Scan(&value)
	if errors.Is(err, sql.ErrNoRows) {
		return "", false, nil
	}
	if err != nil {
		return "", false, fmt.Errorf("read %s: %w", name, err)
	}

	return value, true, nil
}

// Keep replaces a value.
func Keep(tx *sql.Tx, name, value string) error {
	_, err := tx.Exec("INSERT INTO kept (name, value) VALUES (?, ?) ON CONFLICT DO UPDATE SET value = excluded.value", name, value)

	return err
}

// Nano is a time as it is kept. The zero time is 0.
func Nano(t time.Time) int64 {
	if t.IsZero() {
		return 0
	}

	return t.UnixNano()
}

// Time is a kept time.
func Time(nano int64) time.Time {
	if nano == 0 {
		return time.Time{}
	}

	return time.Unix(0, nano).UTC()
}

func copyOf(path string) string { return strings.TrimSuffix(path, ".db") + ".copy.db" }

// versionOf is the copy from before the file was brought from a version to a newer one.
func versionOf(path string, version int) string {
	return fmt.Sprintf("%s.version-%d.db", strings.TrimSuffix(path, ".db"), version)
}

// Copy replaces the copy that takes the file's place when it is damaged. A damaged file cannot be copied, so the copy is good.
func (s *Store) Copy() error { return s.CopyTo(copyOf(s.path)) }

// CopyTo writes a copy to another path, in one step.
func (s *Store) CopyTo(path string) error {
	s.copying.Lock()
	defer s.copying.Unlock()

	return s.copyTo(path, nil)
}

// DeleteInCopies deletes a row by its ID also in what was copied from this file or put aside before. Each of those is replaced in one step,
// so that a crash in between damages none. The error names those that cannot be read.
func (s *Store) DeleteInCopies(table, id string) error {
	s.copying.Lock()
	defer s.copying.Unlock()
	_, err := s.w.Exec("PRAGMA wal_checkpoint(TRUNCATE)") // the log has what was written before it was deleted
	errs := []error{err, s.copyTo(copyOf(s.path), nil)}
	others, err := filepath.Glob(strings.TrimSuffix(s.path, ".db") + ".*.db")
	errs = append(errs, err)
	for _, path := range others {
		if path == copyOf(s.path) {
			continue
		}
		if err := deleteIn(path, table, id); err != nil {
			errs = append(errs, fmt.Errorf("%s is damaged, so the app cannot look into it. Delete that file if nothing may be left (%w)", path, err))
		}
	}

	return errors.Join(errs...)
}

func deleteIn(path, table, id string) error {
	if err := own(path); err != nil {
		return err
	}
	db, err := connect(path, 1)
	if err != nil {
		return err
	}
	var there bool
	err = db.QueryRow("SELECT EXISTS (SELECT 1 FROM "+table+" WHERE id = ?)", id).Scan(&there)
	if err == nil && there {
		err = (&Store{path: path, w: db}).copyTo(path, func(tx *sql.Tx) error {
			_, err := tx.Exec("DELETE FROM "+table+" WHERE id = ?", id)

			return err
		})
	}

	return errors.Join(err, db.Close())
}

// copyTo makes the copy, and changes it before it has its name.
func (s *Store) copyTo(path string, change func(tx *sql.Tx) error) error {
	half := path + ".half"
	_ = os.Remove(half) // of an app that was killed
	from := s.r
	if from == nil {
		from = s.w
	}
	err := own(half)
	if err == nil {
		_, err = from.Exec("VACUUM INTO ?", half)
	}
	if err == nil && change != nil {
		var db *sql.DB
		if db, err = connect(half, 1); err == nil {
			err = errors.Join((&Store{w: db}).Write(change), db.Close())
		}
	}
	if err == nil {
		err = finish(half, path)
	}
	if err != nil {
		_ = os.Remove(half)

		return fmt.Errorf("copy the file: %w", plain(err))
	}

	return nil
}

// finish gives a file its name once all of it is on the disk.
func finish(half, path string) error {
	f, err := os.OpenFile(half, os.O_RDWR, 0)
	if err != nil {
		return err
	}
	if err := errors.Join(f.Sync(), f.Close()); err != nil {
		return err
	}

	return os.Rename(half, path)
}

// Empty deletes everything.
func Empty(tx *sql.Tx) error {
	var tables []string
	if err := Each(tx, func(scan func(...any) error) error {
		var name string
		err := scan(&name)
		tables = append(tables, name)

		return err
	}, "SELECT name FROM sqlite_schema WHERE type = 'table' AND name NOT LIKE 'sqlite_%'"); err != nil {
		return err
	}
	for _, name := range tables {
		if _, err := tx.Exec("DELETE FROM " + name); err != nil {
			return err
		}
	}

	return nil
}

// Close ends every connection. The last one writes the log into the file.
func (s *Store) Close() error { return errors.Join(s.r.Close(), s.w.Close()) }

func exists(path string) bool {
	_, err := os.Lstat(path)

	return err == nil
}

// aside renames data.db to data.damaged-2027-01-02-150405.000.db.
func aside(path, why string) (moved string, err error) {
	moved = strings.TrimSuffix(path, ".db") + "." + why + "-" + time.Now().Format("2006-01-02-150405.000") + ".db"
	for _, part := range []string{"-wal", "-shm", ""} { // the log belongs to the file it was written for
		if err := os.Rename(path+part, moved+part); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return "", fmt.Errorf("%s is %s, and it could not be put aside: %w", path, why, err)
		}
	}

	return moved, nil
}

// restore puts a copy in the place of the file and says so, or that there is none.
func restore(path, from string) (note string, err error) {
	data, err := os.ReadFile(from)
	if errors.Is(err, fs.ErrNotExist) {
		return ", and there was no copy of it yet, so the app begins anew.", nil
	}
	if err != nil {
		return "", fmt.Errorf("read the copy: %w", err)
	}
	info, err := os.Stat(from)
	if err != nil {
		return "", fmt.Errorf("read the copy: %w", err)
	}
	half := path + ".half"
	if err = os.WriteFile(half, data, 0o600); err == nil {
		err = finish(half, path)
	}
	if err != nil {
		_ = os.Remove(half)

		return "", fmt.Errorf("put the copy in place: %w", err)
	}

	return ", so its copy from " + info.ModTime().Format("2 January, 15:04") + " took its place. What you did after that is missing.", nil
}
