package storage

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func newTestStore(t *testing.T) (*Local, string) {
	t.Helper()
	dir := t.TempDir()

	l, err := NewLocal(dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = l.Close() })

	return l, dir
}

func readAll(t *testing.T, l *Local, key string) string {
	t.Helper()

	f, err := l.Open(key)
	if err != nil {
		t.Fatalf("Open(%s): %v", key, err)
	}
	defer f.Close()

	b, err := io.ReadAll(f)
	if err != nil {
		t.Fatal(err)
	}

	return string(b)
}

func TestPutOpenDeleteRoundTrip(t *testing.T) {
	l, dir := newTestStore(t)

	if err := l.Put("avatars/1-abc.png", strings.NewReader("one")); err != nil {
		t.Fatal(err)
	}
	if got := readAll(t, l, "avatars/1-abc.png"); got != "one" {
		t.Errorf("content = %q", got)
	}

	if err := l.Put("avatars/1-abc.png", strings.NewReader("two")); err != nil {
		t.Fatal(err)
	}
	if got := readAll(t, l, "avatars/1-abc.png"); got != "two" {
		t.Errorf("overwrite content = %q", got)
	}

	f, err := l.Open("avatars/1-abc.png")
	if err != nil {
		t.Fatal(err)
	}
	if info, err := f.Stat(); err != nil || info.Size() != 3 {
		t.Errorf("Stat = %v, %v", info, err)
	}
	f.Close()

	entries, _ := os.ReadDir(filepath.Join(dir, "avatars"))
	if len(entries) != 1 {
		t.Errorf("directory holds %d entries, want only the stored file (temp files must not linger)", len(entries))
	}

	if err := l.Delete("avatars/1-abc.png"); err != nil {
		t.Fatal(err)
	}
	if _, err := l.Open("avatars/1-abc.png"); !errors.Is(err, ErrNotFound) {
		t.Errorf("Open after Delete = %v, want ErrNotFound", err)
	}
	if err := l.Delete("avatars/1-abc.png"); err != nil {
		t.Errorf("deleting a missing file = %v, want nil", err)
	}
}

func TestKeysThatMustBeRejected(t *testing.T) {
	l, _ := newTestStore(t)

	for _, key := range []string{
		"", "../escape", "a/../../escape", "/absolute", "Upper.png", "a b.png", "a//b", "dir/", ".hidden", "avatars/..", "a\\b", "a\x00b",
	} {
		t.Run(key, func(t *testing.T) {
			if err := l.Put(key, strings.NewReader("x")); !errors.Is(err, ErrInvalidKey) {
				t.Errorf("Put = %v, want ErrInvalidKey", err)
			}
			if _, err := l.Open(key); !errors.Is(err, ErrInvalidKey) {
				t.Errorf("Open = %v, want ErrInvalidKey", err)
			}
			if err := l.Delete(key); !errors.Is(err, ErrInvalidKey) {
				t.Errorf("Delete = %v, want ErrInvalidKey", err)
			}
		})
	}
}

// A symlink planted inside the directory must not let a key reach outside it.
func TestSymlinkCannotEscapeTheRoot(t *testing.T) {
	l, dir := newTestStore(t)
	outside := t.TempDir()
	if err := os.WriteFile(filepath.Join(outside, "secret.txt"), []byte("top secret"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(dir, "link")); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}

	if _, err := l.Open("link/secret.txt"); err == nil {
		t.Error("Open followed a symlink out of the root")
	}
	if err := l.Put("link/planted.txt", strings.NewReader("x")); err == nil {
		t.Error("Put followed a symlink out of the root")
	}
	if _, err := os.Stat(filepath.Join(outside, "planted.txt")); err == nil {
		t.Error("a file was written outside the root")
	}
}

func TestFailedWriteLeavesNoFile(t *testing.T) {
	l, dir := newTestStore(t)

	if err := l.Put("avatars/2-x.png", io.MultiReader(strings.NewReader("partial"), errReader{})); err == nil {
		t.Fatal("Put succeeded although the reader failed")
	}

	if entries, _ := os.ReadDir(filepath.Join(dir, "avatars")); len(entries) != 0 {
		t.Errorf("%d files left behind after a failed write", len(entries))
	}
	if _, err := l.Open("avatars/2-x.png"); !errors.Is(err, ErrNotFound) {
		t.Errorf("a half-written file is visible: %v", err)
	}
}

type errReader struct{}

func (errReader) Read([]byte) (int, error) { return 0, errors.New("boom") }
