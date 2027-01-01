// Package tools finds the programs and models pinned in tools.json, and downloads them when the learner asks. Nothing is
// looked up on PATH, and nothing is used before its SHA-256 was found to be the pinned one.
package tools

import (
	"context"
	"crypto/sha256"
	_ "embed" // tools.json
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/otal-labs/low-level-learning/internal/file"
)

//go:embed tools.json
var manifest []byte

// Part is a group of files that are of use only together.
type Part string

// The parts.
const (
	Voice Part = "voice"
	Local Part = "local"
	Live  Part = "live"
)

// entry is one pinned program or model.
type entry struct {
	ID string `json:"id"`
	// For is the system a program runs on, as in linux-x64. A model is for all.
	For string `json:"for"`
	// File is its path in a data folder and SHA256 that file's own, also when it comes out of an archive.
	File   string `json:"file"`
	SHA256 string `json:"sha256"`
	// Bytes is how much is downloaded for it.
	Bytes int64 `json:"bytes"`
	// URL is a plain file. A program comes in Archives, all extracted into its folder.
	URL      string    `json:"url"`
	Archives []archive `json:"archives"`
}

type archive struct {
	URL    string `json:"url"`
	SHA256 string `json:"sha256"`
	Strip  int    `json:"strip"` // leading folders to leave out
}

var entries = sync.OnceValue(func() map[Part][]entry {
	var m map[Part][]entry
	if err := json.Unmarshal(manifest, &m); err != nil {
		panic(err) // it is built in, and a test reads it
	}

	for part := range m {
		m[part] = slices.DeleteFunc(m[part], func(e entry) bool { return e.For != "" && e.For != system })
	}

	return m
})

// system is this computer's in the manifest.
var system = strings.NewReplacer("amd64", "x64").Replace(runtime.GOOS + "-" + runtime.GOARCH)

// Runs says whether there is a build of a part for this computer: its models alone are of no use.
func Runs(part Part) bool {
	return slices.ContainsFunc(entries()[part], func(e entry) bool { return e.For != "" })
}

// ErrMissing is a part that is not on this computer.
var ErrMissing = errors.New("not downloaded yet")

// Store knows the folders the files can be in.
type Store struct {
	// Folders are laid out alike: tools/ and models/. Downloads go into the first, the others are only read.
	Folders func() []string
	// Proven is the file that remembers which files were checked, since checking 38 GB takes a minute.
	Proven string

	mu    sync.Mutex       // of the two below, and never held for long: a download takes an hour
	wrong map[string]proof // the files that were found to be others than the pinned ones, by path
}

// proof is what a file looked like when its checksum was right.
type proof struct {
	SHA256 string `json:"sha256"`
	Size   int64  `json:"size"`
	Time   int64  `json:"time"`
}

// Paths are the absolute paths of a part's files by their ID. It is ErrMissing when one is on this computer nowhere.
func (s *Store) Paths(ctx context.Context, part Part) (map[string]string, error) {
	if err := supported(part); err != nil {
		return nil, err
	}
	paths := map[string]string{}
	for _, e := range entries()[part] {
		path, err := s.find(ctx, e)
		if err != nil {
			return nil, err
		}
		paths[e.ID] = path
	}

	return paths, nil
}

func supported(part Part) error {
	if !Runs(part) {
		return errors.New("this part of the app does not run on this kind of computer yet")
	}

	return nil
}

// Here says without reading the files whether a part seems to be on this computer.
func (s *Store) Here(part Part) bool {
	if !Runs(part) {
		return false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, e := range entries()[part] {
		found := false
		for _, folder := range s.Folders() {
			path := filepath.Join(folder, e.File)
			info, err := os.Stat(path)
			found = found || err == nil && s.wrong[path] != look(info, e.SHA256)
		}
		if !found {
			return false
		}
	}

	return true
}

// Bytes is how much a part downloads.
func Bytes(part Part) int64 {
	var sum int64
	for _, e := range entries()[part] {
		sum += e.Bytes
	}

	return sum
}

func (s *Store) find(ctx context.Context, e entry) (string, error) {
	wrong := ""
	for _, folder := range s.Folders() {
		path := filepath.Join(folder, e.File)
		if _, err := os.Stat(path); err != nil {
			continue
		}
		ok, err := s.prove(ctx, path, e.SHA256)
		if err != nil {
			return "", err
		}
		if ok {
			return path, nil
		}
		wrong = path
	}
	if wrong != "" {
		return "", fmt.Errorf("%w: %s is another version than the app needs, or damaged", ErrMissing, wrong)
	}

	return "", fmt.Errorf("%w: %s", ErrMissing, filepath.Base(e.File))
}

func (s *Store) prove(ctx context.Context, path, want string) (bool, error) {
	info, err := os.Stat(path)
	if err != nil {
		return false, fmt.Errorf("look at %s: %w", path, err)
	}
	now := look(info, want)
	s.mu.Lock()
	right, wrong := s.proven()[path] == now, s.wrong[path] == now
	s.mu.Unlock()
	if right || wrong {
		return right, nil
	}
	f, err := os.Open(path)
	if err != nil {
		return false, fmt.Errorf("check %s: %w", path, err)
	}
	defer f.Close()
	hash := sha256.New()
	if _, err := io.Copy(hash, reader{ctx, f}); err != nil {
		return false, fmt.Errorf("check %s: %w", path, err)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if hex.EncodeToString(hash.Sum(nil)) != want {
		if s.wrong == nil {
			s.wrong = map[string]proof{}
		}
		s.wrong[path] = now

		return false, nil
	}

	return true, s.keep(path, now)
}

// remember that a file is the pinned one, for one that was found to be when it was written.
func (s *Store) remember(path, sum string) error {
	info, err := os.Stat(path)
	if err != nil {
		return fmt.Errorf("look at %s: %w", path, err)
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	return s.keep(path, look(info, sum))
}

// keep saves a proof. The caller holds mu.
func (s *Store) keep(path string, right proof) error {
	proven := s.proven()
	proven[path] = right

	return file.Write(s.Proven, proven)
}

func look(info os.FileInfo, sum string) proof {
	return proof{SHA256: sum, Size: info.Size(), Time: info.ModTime().UnixNano()}
}

// proven are the files that were checked. The caller holds mu.
func (s *Store) proven() map[string]proof {
	proven := map[string]proof{}
	if _, err := file.Read(s.Proven, &proven); err != nil {
		return map[string]proof{} // it only saves time, so a damaged one is made again
	}

	return proven
}

// reader ends with its context.
type reader struct {
	ctx context.Context //nolint:containedctx // it lives as long as one copy
	r   io.Reader
}

func (r reader) Read(p []byte) (int, error) {
	if err := r.ctx.Err(); err != nil {
		return 0, err //nolint:wrapcheck // the caller's own
	}

	return r.r.Read(p) //nolint:wrapcheck // the reader's own
}

// Fetch downloads what of a part is not on this computer yet. progress gets how many bytes of Bytes are there.
// shortcut: one that is cancelled or given up begins again with that file, keep the part when somebody has a slow line.
func (s *Store) Fetch(ctx context.Context, part Part, progress func(done int64)) error {
	if err := supported(part); err != nil {
		return err
	}
	root := s.Folders()[0]
	var before int64
	for _, e := range entries()[part] {
		if _, err := s.find(ctx, e); err != nil {
			if !errors.Is(err, ErrMissing) {
				return err
			}
			count := func(n int64) { progress(before + n) }
			if err := fetch(ctx, e, filepath.Join(root, e.File), count); err != nil {
				return readable(ctx, err, e, root)
			}
			if len(e.Archives) == 0 { // it was checked while it came, and reading 25 GB again takes a while
				if err := s.remember(filepath.Join(root, e.File), e.SHA256); err != nil {
					return err
				}
			}
		}
		before += e.Bytes
		progress(before)
	}

	return nil
}

// Clear removes what a download left in a folder when the app was killed during it. Only for the app's own folder: another program may be
// downloading into a shared one.
func Clear(folder string) {
	for _, all := range entries() {
		for _, e := range all {
			path := filepath.Join(folder, e.File)
			if len(e.Archives) == 0 {
				_ = os.Remove(path + ".part")

				continue
			}
			dir := toolFolder(e, path)
			_ = os.RemoveAll(dir + ".new")
			for i := range e.Archives {
				_ = os.Remove(packed(dir, i))
				_ = os.Remove(packed(dir, i) + ".part")
			}
		}
	}
}

// toolFolder is the folder that the archives of a program fill. Its File is tools/<platform>/<tool>/...
func toolFolder(e entry, path string) string {
	for range strings.Count(e.File, "/") - 2 {
		path = filepath.Dir(path)
	}

	return path
}

func packed(dir string, i int) string { return fmt.Sprintf("%s.%d.download", dir, i) }

// readable is why a download ended, in words the learner can act on.
func readable(ctx context.Context, err error, e entry, root string) error {
	var line net.Error // also what the HTTP client wraps every failure in, and every error of the system
	var path *fs.PathError
	switch {
	case ctx.Err() != nil:
		return ctx.Err() //nolint:wrapcheck // the caller's own
	case errors.Is(err, syscall.ENOSPC):
		return fmt.Errorf("the disk with %s is full. The next file alone needs %.1f GB. Make room, or pick another folder in the settings, and start again", root, float64(e.Bytes)/1e9)
	case errors.As(err, &path):
		return fmt.Errorf("%s cannot be written to. Pick another folder in the settings, and start again", root)
	case errors.As(err, &line), errors.Is(err, io.ErrUnexpectedEOF):
		log.Print(err)

		return errors.New("the download broke off. Is this computer online? Start it again, and the files that are complete stay")
	}

	return fmt.Errorf("download %s: %w", e.ID, err)
}

// Download gets one file that is no part of the app's own, when its SHA-256 is right.
func Download(ctx context.Context, url, sum, path string, count func(int64)) error {
	return download(ctx, url, sum, path, count)
}

func fetch(ctx context.Context, e entry, path string, count func(int64)) error {
	if len(e.Archives) == 0 {
		return download(ctx, e.URL, e.SHA256, path, count)
	}
	dir := toolFolder(e, path)
	staging := dir + ".new"
	if err := os.RemoveAll(staging); err != nil {
		return err //nolint:wrapcheck // Fetch says what failed
	}
	defer os.RemoveAll(staging)
	var before int64
	for i, a := range e.Archives {
		packed := packed(dir, i)
		defer os.Remove(packed)
		if err := download(ctx, a.URL, a.SHA256, packed, func(n int64) { count(before + n) }); err != nil {
			return err
		}
		if info, err := os.Stat(packed); err == nil {
			before += info.Size()
		}
		if err := extract(packed, a, staging); err != nil {
			return err
		}
	}
	if err := os.RemoveAll(dir); err != nil {
		return err //nolint:wrapcheck // Fetch says what failed
	}

	return os.Rename(staging, dir) //nolint:wrapcheck // Fetch says what failed
}

// download keeps a file only when its SHA-256 is the pinned one.
func download(ctx context.Context, url, sum, path string, count func(int64)) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		return err //nolint:wrapcheck // Fetch says what failed
	}
	part := path + ".part"
	out, err := os.Create(part)
	if err != nil {
		return err //nolint:wrapcheck // Fetch says what failed
	}
	defer os.Remove(part) // gone already when the rename worked
	hash := sha256.New()
	err = receive(ctx, url, io.MultiWriter(out, hash, &counter{count: count}))
	if err := errors.Join(err, out.Close()); err != nil {
		return err
	}
	if got := hex.EncodeToString(hash.Sum(nil)); got != sum {
		return errors.New("what came is not the pinned file, so it was thrown away")
	}

	return os.Rename(part, path) //nolint:wrapcheck // Fetch says what failed
}

// patience is how often in a row a download that broke off is taken up again without getting any further, each time a second later.
const patience = 10

// receive writes what is at url, and goes on where the connection was lost: 25 GB are not begun again for a Wi-Fi that was gone for a moment.
func receive(ctx context.Context, url string, to io.Writer) error {
	var have int64
	for tries := 0; ; tries++ {
		n, err := from(ctx, url, have, to)
		if have += n; n > 0 {
			tries = 0
		}
		var disk *fs.PathError
		if err == nil || have == 0 || tries == patience || ctx.Err() != nil || errors.As(err, &disk) {
			return err
		}
		log.Printf("go on with the download at %d: %v", have, err)
		select {
		case <-ctx.Done():
		case <-time.After(time.Duration(tries) * time.Second):
		}
	}
}

// from writes what is at url without its first skip bytes.
func from(ctx context.Context, url string, skip int64, to io.Writer) (int64, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, http.NoBody)
	if err != nil {
		return 0, err //nolint:wrapcheck // Fetch says what failed
	}
	if skip > 0 {
		req.Header.Set("Range", fmt.Sprintf("bytes=%d-", skip))
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return 0, err //nolint:wrapcheck // Fetch says what failed
	}
	defer resp.Body.Close()
	switch resp.StatusCode {
	case http.StatusPartialContent:
	case http.StatusOK: // all of it, also from a server that knows no ranges
		if _, err := io.CopyN(io.Discard, resp.Body, skip); err != nil {
			return 0, err //nolint:wrapcheck // Fetch says what failed
		}
	default:
		return 0, fmt.Errorf("the server answered %s", resp.Status)
	}

	return io.Copy(to, resp.Body) //nolint:wrapcheck // Fetch says what failed
}

type counter struct {
	n     int64
	count func(int64)
}

func (c *counter) Write(p []byte) (int, error) {
	c.n += int64(len(p))
	c.count(c.n)

	return len(p), nil
}
