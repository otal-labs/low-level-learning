package tools

import (
	"archive/tar"
	"archive/zip"
	"compress/gzip"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// extract unpacks a .tar.gz, or a zip (which a Python wheel is), into dir.
func extract(path string, a archive, dir string) error {
	if strings.HasSuffix(a.URL, ".tar.gz") {
		return untar(path, dir, a.Strip)
	}
	r, err := zip.OpenReader(path)
	if err != nil {
		return fmt.Errorf("open the archive: %w", err)
	}
	defer r.Close()
	for _, f := range r.File {
		if f.FileInfo().IsDir() {
			continue
		}
		to, err := place(dir, f.Name, a.Strip)
		if err != nil {
			return err
		}
		in, err := f.Open()
		if err != nil {
			return fmt.Errorf("unpack %s: %w", f.Name, err)
		}
		if err := errors.Join(write(in, to, 0o755), in.Close()); err != nil {
			return fmt.Errorf("unpack %s: %w", f.Name, err)
		}
	}

	return nil
}

func untar(path, dir string, strip int) error {
	f, err := os.Open(path)
	if err != nil {
		return fmt.Errorf("open the archive: %w", err)
	}
	defer f.Close()
	gz, err := gzip.NewReader(f)
	if err != nil {
		return fmt.Errorf("open the archive: %w", err)
	}
	r := tar.NewReader(gz)
	for {
		h, err := r.Next()
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return fmt.Errorf("read the archive: %w", err)
		}
		to, err := place(dir, h.Name, strip)
		if err != nil {
			return err
		}
		if to == "" {
			continue
		}
		switch h.Typeflag {
		case tar.TypeReg:
			err = write(r, to, os.FileMode(h.Mode)&0o755|0o600)
		case tar.TypeSymlink: // libggml.so points at libggml.so.0
			if !filepath.IsLocal(h.Linkname) || strings.Contains(h.Linkname, "/") {
				return fmt.Errorf("the link %s leaves the archive", h.Name)
			}
			err = errors.Join(os.MkdirAll(filepath.Dir(to), 0o750), os.Symlink(h.Linkname, to))
		}
		if err != nil {
			return fmt.Errorf("unpack %s: %w", h.Name, err)
		}
	}
}

// place is where an entry goes, empty for one that strip leaves out.
func place(dir, name string, strip int) (string, error) {
	parts := slices.DeleteFunc(strings.Split(strings.Trim(name, "/"), "/"), func(p string) bool { return p == "." })
	if len(parts) <= strip {
		return "", nil
	}
	to := filepath.Join(parts[strip:]...)
	if !filepath.IsLocal(to) {
		return "", fmt.Errorf("%s leaves the archive", name)
	}

	return filepath.Join(dir, to), nil
}

func write(r io.Reader, path string, mode os.FileMode) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		return err //nolint:wrapcheck // the caller names the entry
	}
	out, err := os.OpenFile(path, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, mode)
	if err != nil {
		return err //nolint:wrapcheck // the caller names the entry
	}
	_, err = io.Copy(out, r)

	return errors.Join(err, out.Close())
}
