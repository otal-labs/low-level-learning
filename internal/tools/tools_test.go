package tools

import (
	"archive/tar"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func sum(data string) string {
	s := sha256.Sum256([]byte(data))

	return hex.EncodeToString(s[:])
}

func TestOnlyTheRightFileIsUsed(t *testing.T) {
	first, second := t.TempDir(), t.TempDir()
	s := &Store{Folders: func() []string { return []string{first, second} }, Proven: filepath.Join(t.TempDir(), "proven.json")}
	e := entry{ID: "m", File: "m.gguf", SHA256: sum("right")}
	put := func(dir, data string) {
		if err := os.WriteFile(filepath.Join(dir, "m.gguf"), []byte(data), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	put(first, "wrong")
	if _, err := s.find(t.Context(), e); !errors.Is(err, ErrMissing) {
		t.Errorf("a file with another checksum gave %v", err)
	}
	put(second, "right")
	if got, err := s.find(t.Context(), e); err != nil || filepath.Dir(got) != second {
		t.Errorf("found %s, %v", got, err)
	}
	put(second, "wrong") // of the same size
	if _, err := s.find(context.Background(), e); !errors.Is(err, ErrMissing) {
		t.Errorf("a file that changed after its proof gave %v", err)
	}
}

func TestAnArchiveCannotLeaveItsFolder(t *testing.T) {
	for _, h := range []tar.Header{
		{Name: "a/../../evil", Typeflag: tar.TypeReg}, {Name: "a/link", Linkname: "/etc/passwd", Typeflag: tar.TypeSymlink},
	} {
		path := filepath.Join(t.TempDir(), "x.tar.gz")
		f, _ := os.Create(path)
		gz := gzip.NewWriter(f)
		w := tar.NewWriter(gz)
		if err := errors.Join(w.WriteHeader(&h), w.Close(), gz.Close(), f.Close()); err != nil {
			t.Fatal(err)
		}
		if err := extract(path, archive{URL: "x.tar.gz"}, t.TempDir()); err == nil {
			t.Errorf("%s was unpacked", h.Name)
		}
	}
}

func TestTheManifestIsWhole(t *testing.T) {
	var all map[Part][]entry // also those for other systems
	if err := json.Unmarshal(manifest, &all); err != nil {
		t.Fatal(err)
	}
	for _, part := range []Part{Voice, Local, Live} {
		if len(all[part]) == 0 {
			t.Errorf("nothing is pinned for %s", part)
		}
		for _, e := range all[part] {
			if program := strings.HasPrefix(e.File, "tools/"); program != (e.For != "") || program && !strings.HasPrefix(e.File, "tools/"+e.For+"/") {
				t.Errorf("%s is for %q and goes to %s", e.ID, e.For, e.File)
			}
			if len(e.SHA256) != 64 || e.Bytes == 0 || (e.URL == "") == (len(e.Archives) == 0) {
				t.Errorf("%s is not pinned", e.ID)
			}
		}
	}
}

// A call has to begin while the other part, which takes an hour, is still arriving, and a damaged file has to be offered again.
func TestADownloadHoldsUpNothing(t *testing.T) {
	arriving, finish := make(chan struct{}), make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("mod"))
		w.(http.Flusher).Flush()
		close(arriving)
		<-finish
		_, _ = w.Write([]byte("el"))
	}))
	defer srv.Close()
	all := entries()
	defer func(voice, local []entry) { all[Voice], all[Local] = voice, local }(all[Voice], all[Local])
	all[Voice] = []entry{{ID: "v", For: system, File: "v", SHA256: sum("voice")}}
	all[Local] = []entry{{ID: "l", For: system, File: "l", SHA256: sum("model"), URL: srv.URL}}
	dir := t.TempDir()
	s := &Store{Folders: func() []string { return []string{dir} }, Proven: filepath.Join(t.TempDir(), "proven.json")}
	if err := errors.Join(os.WriteFile(filepath.Join(dir, "v"), []byte("voice"), 0o600), os.WriteFile(filepath.Join(dir, "l"), []byte("old"), 0o600)); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Paths(t.Context(), Local); !errors.Is(err, ErrMissing) || s.Here(Local) {
		t.Errorf("a file with another checksum gave %v, and here is %v", err, s.Here(Local))
	}
	fetched := make(chan error)
	go func() { fetched <- s.Fetch(t.Context(), Local, func(int64) {}) }()
	<-arriving
	got := make(chan error)
	go func() { _, err := s.Paths(t.Context(), Voice); got <- err }()
	select {
	case err := <-got:
		if err != nil {
			t.Error(err)
		}
	case <-time.After(5 * time.Second):
		t.Error("the voice waits for the download of the model")
		defer func() { <-got }()
	}
	close(finish)
	if err := <-fetched; err != nil || !s.Here(Local) {
		t.Errorf("%v, and here is %v", err, s.Here(Local))
	}
	if _, known := s.proven()[filepath.Join(dir, "l")]; !known {
		t.Error("what was checked while it came is read all over again")
	}
}

// The model's first file has 25 GB, and a connection that is lost for a moment must not begin it again.
func TestADownloadGoesOnWhereItBroke(t *testing.T) {
	for _, ranges := range []bool{true, false} {
		asked := 0
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if asked++; asked == 1 {
				w.Header().Set("Content-Length", "5")
				_, _ = w.Write([]byte("mod"))

				return // the server closes the connection, since two bytes are missing
			}
			if !ranges {
				r.Header.Del("Range")
			}
			http.ServeContent(w, r, "", time.Time{}, strings.NewReader("model"))
		}))
		defer srv.Close()
		path, last := filepath.Join(t.TempDir(), "m"), int64(0)
		err := download(t.Context(), srv.URL, sum("model"), path, func(n int64) { last = n })
		if got, _ := os.ReadFile(path); err != nil || string(got) != "model" || last != 5 {
			t.Errorf("with ranges %v: %q after %d bytes, %v", ranges, got, last, err)
		}
	}
}

func TestADownloadOfSomethingElseIsThrownAway(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte("evil")) }))
	defer srv.Close()
	path := filepath.Join(t.TempDir(), "m")
	err := fetch(t.Context(), entry{URL: srv.URL, SHA256: sum("right")}, path, func(int64) {})
	if left, _ := filepath.Glob(path + "*"); err == nil || len(left) != 0 {
		t.Errorf("%v, and %q stayed", err, left)
	}
}

// Every error of the system is a net.Error too, and the learner would look at the network.
func TestAFolderThatCannotBeWrittenIsNoMissingNetwork(t *testing.T) {
	folder := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(folder, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	s := &Store{Folders: func() []string { return []string{folder} }, Proven: filepath.Join(t.TempDir(), "proven.json")}
	if err := s.Fetch(t.Context(), Live, func(int64) {}); err == nil || !strings.Contains(err.Error(), "cannot be written to") {
		t.Errorf("%v", err)
	}
}

// A download that the app did not live to end left up to 20 GB, and what is complete has to stay.
func TestWhatAKilledDownloadLeftIsCleared(t *testing.T) {
	folder := t.TempDir()
	var left, whole []string
	for _, all := range entries() {
		for _, e := range all {
			path := filepath.Join(folder, e.File)
			whole = append(whole, path)
			if len(e.Archives) == 0 {
				left = append(left, path+".part")
			} else {
				dir := toolFolder(e, path)
				left = append(left, dir+".0.download", dir+".0.download.part", filepath.Join(dir+".new", "half"))
			}
		}
	}
	for _, path := range append(whole, left...) {
		if err := errors.Join(os.MkdirAll(filepath.Dir(path), 0o750), os.WriteFile(path, nil, 0o600)); err != nil {
			t.Fatal(err)
		}
	}
	Clear(folder)
	for _, path := range left {
		if _, err := os.Stat(path); err == nil {
			t.Errorf("%s stayed", path)
		}
	}
	for _, path := range whole {
		if _, err := os.Stat(path); err != nil {
			t.Errorf("%s is gone", path)
		}
	}
}

// It gets what this computer's builds are for real, a few hundred MB into the folder that FETCH_TOOLS names. That is how a new pin is tried.
func TestWhatIsPinnedCanBeFetched(t *testing.T) {
	folder := os.Getenv("FETCH_TOOLS")
	if folder == "" {
		t.Skip("FETCH_TOOLS names no folder")
	}
	s := &Store{Folders: func() []string { return []string{folder} }, Proven: filepath.Join(t.TempDir(), "proven.json")}
	for _, part := range []Part{Live, Voice} {
		if err := s.Fetch(t.Context(), part, func(int64) {}); err != nil {
			t.Fatal(part, err)
		}
		if _, err := s.Paths(t.Context(), part); err != nil {
			t.Error(part, err)
		}
	}
}
