// Package storage keeps uploaded files (avatars, audio) behind a small interface so the disk can be swapped for S3 later.
package storage

import (
	"crypto/rand"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"regexp"
	"strings"
)

// ErrNotFound means no file exists under the key.
var ErrNotFound = errors.New("file not found")

// ErrInvalidKey means the key is not a plain relative path of lowercase segments.
var ErrInvalidKey = errors.New("invalid storage key")

var keyPattern = regexp.MustCompile(`^[a-z0-9][a-z0-9/_.-]*$`)

// File is an open stored file.
type File interface {
	io.ReadSeekCloser
	Stat() (fs.FileInfo, error)
}

// Storage stores and serves files by key, e.g. "avatars/7-x1y2.png".
type Storage interface {
	// Put replaces the file under key with r's content; readers never observe a half-written file.
	Put(key string, r io.Reader) error
	// Open returns ErrNotFound when the key does not exist.
	Open(key string) (File, error)
	// Delete removes the file; a missing file is not an error.
	Delete(key string) error
}

// Local stores files under one directory. All access goes through os.Root, which refuses
// to follow paths or symlinks out of the directory.
type Local struct{ root *os.Root }

// NewLocal creates dir if needed and confines the store to it.
func NewLocal(dir string) (*Local, error) {
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return nil, fmt.Errorf("create upload dir: %w", err)
	}

	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, fmt.Errorf("open upload dir: %w", err)
	}

	return &Local{root: root}, nil
}

// Close releases the directory handle.
func (l *Local) Close() error { return l.root.Close() }

func checkKey(key string) error {
	if !keyPattern.MatchString(key) || strings.Contains(key, "..") || strings.Contains(key, "//") || strings.HasSuffix(key, "/") {
		return fmt.Errorf("%w: %q", ErrInvalidKey, key)
	}

	return nil
}

// Put implements Storage. It writes a temporary file and renames it into place.
func (l *Local) Put(key string, r io.Reader) error {
	if err := checkKey(key); err != nil {
		return err
	}

	if dir := path.Dir(key); dir != "." {
		if err := l.root.MkdirAll(dir, 0o750); err != nil {
			return fmt.Errorf("create directory for %s: %w", key, err)
		}
	}

	tmp := key + ".tmp-" + strings.ToLower(rand.Text())
	f, err := l.root.OpenFile(tmp, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o640)
	if err != nil {
		return fmt.Errorf("create temp file for %s: %w", key, err)
	}

	if _, err := io.Copy(f, r); err != nil {
		_ = f.Close()
		_ = l.root.Remove(tmp)

		return fmt.Errorf("write %s: %w", key, err)
	}
	if err := f.Close(); err != nil {
		_ = l.root.Remove(tmp)

		return fmt.Errorf("close %s: %w", key, err)
	}

	if err := l.root.Rename(tmp, key); err != nil {
		_ = l.root.Remove(tmp)

		return fmt.Errorf("publish %s: %w", key, err)
	}

	return nil
}

// Open implements Storage.
func (l *Local) Open(key string) (File, error) {
	if err := checkKey(key); err != nil {
		return nil, err
	}

	f, err := l.root.Open(key)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("open %s: %w", key, err)
	}

	return f, nil
}

// Delete implements Storage.
func (l *Local) Delete(key string) error {
	if err := checkKey(key); err != nil {
		return err
	}

	if err := l.root.Remove(key); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("delete %s: %w", key, err)
	}

	return nil
}
