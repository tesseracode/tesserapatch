//go:build (linux && !android) || (darwin && !ios)

package recipeinventory

import (
	"errors"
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
