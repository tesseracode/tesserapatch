//go:build (linux && !android) || (darwin && !ios)

package recipeinventory

import (
	"errors"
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
