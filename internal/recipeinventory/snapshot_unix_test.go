//go:build (linux && !android) || (darwin && !ios)

package recipeinventory

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"syscall"
	"testing"
)

func TestSnapshotFIFORefusedBeforeOpen(t *testing.T) {
	root := workspace(t)
	if err := syscall.Mkfifo(filepath.Join(root, "fifo"), 0o600); err != nil {
		t.Fatal(err)
	}

	s := capture(t, root)
	if _, _, err := s.ReadFile("fifo", 8); !errors.Is(err, ErrUnsafe) {
		t.Fatalf("FIFO must refuse instead of blocking: %v", err)
	}
}

func TestSnapshotDirectoryReplacedWithFIFODoesNotReopen(t *testing.T) {
	root := workspace(t)
	put(t, root, "dir/file", "")
	s := capture(t, root)
	s.dirs["."].afterDirOpen = func() {
		if err := os.Rename(filepath.Join(root, "dir"), filepath.Join(root, "saved")); err != nil {
			t.Fatal(err)
		}
		if err := syscall.Mkfifo(filepath.Join(root, "dir"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if _, _, err := s.ReadFile("dir/file", 1); !errors.Is(err, ErrChanged) {
		t.Fatalf("directory-to-FIFO replacement must refuse without blocking: %v", err)
	}
}

// Kind classifies an entry from its parent's no-follow listing without
// opening it: a FIFO never blocks, and a link is not followed.
func TestSnapshotKind(t *testing.T) {
	root := workspace(t)
	put(t, root, "lane/file", "x")
	if err := os.Mkdir(filepath.Join(root, "lane", "dir"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("file", filepath.Join(root, "lane", "link")); err != nil {
		t.Fatal(err)
	}
	if err := syscall.Mkfifo(filepath.Join(root, "lane", "fifo"), 0o600); err != nil {
		t.Fatal(err)
	}
	s := capture(t, root)
	for name, want := range map[string]fs.FileMode{
		"lane/file": 0, "lane/dir": fs.ModeDir, "lane/link": fs.ModeSymlink, "lane/fifo": fs.ModeNamedPipe,
	} {
		got, present, err := s.Kind(name)
		if err != nil || !present || got != want {
			t.Fatalf("%s: %v %v %v, want %v", name, got, present, err, want)
		}
	}
	for _, name := range []string{"lane/missing", "absent/file"} {
		if _, present, err := s.Kind(name); err != nil || present {
			t.Fatalf("%s: present=%v err=%v", name, present, err)
		}
	}
	for _, name := range []string{"lane/../lane/file", "/lane/file", "lane/file/"} {
		if _, _, err := s.Kind(name); !errors.Is(err, ErrUnsafe) {
			t.Fatalf("%s: %v", name, err)
		}
	}
	if _, _, err := s.Kind("lane/file/x"); err == nil {
		t.Fatal("a name below a file must not read as a kind")
	}
	if err := s.Recheck(); err != nil {
		t.Fatalf("Kind must leave the snapshot coherent: %v", err)
	}
}

// A name removed after its membership was frozen is change, not absence.
func TestSnapshotKindChanged(t *testing.T) {
	root := workspace(t)
	put(t, root, "lane/journal.json", "{}")
	s := capture(t, root)
	if _, _, err := s.ReadDir("lane"); err != nil {
		t.Fatal(err)
	}
	s.dirs["lane"].beforeKindList = func() {
		if err := os.Rename(filepath.Join(root, "lane", "journal.json"), filepath.Join(root, "moved")); err != nil {
			t.Fatal(err)
		}
	}
	if _, _, err := s.Kind("lane/journal.json"); !errors.Is(err, ErrChanged) {
		t.Fatalf("vanished entry: %v", err)
	}
	if _, _, err := s.Kind("lane/journal.json"); !errors.Is(err, ErrChanged) {
		t.Fatalf("changed membership: %v", err)
	}
}
