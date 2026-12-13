//go:build (linux && !android) || (darwin && !ios)

package recipereceipt

import (
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"syscall"
	"testing"
	"time"
)

// The native open follows nothing and opens only a directory; a FIFO
// fails at once rather than waiting for a writer.
func TestOpenLaneDirShapes(t *testing.T) {
	root := t.TempDir()
	mk := func(rel string) {
		if err := os.MkdirAll(filepath.Join(root, rel), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	mk("dir")
	if err := os.WriteFile(filepath.Join(root, "file"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("dir", filepath.Join(root, "link")); err != nil {
		t.Fatal(err)
	}
	if err := syscall.Mkfifo(filepath.Join(root, "fifo"), 0o600); err != nil {
		t.Fatal(err)
	}
	parent, err := openLaneRoot(root)
	if err != nil {
		t.Fatal(err)
	}
	defer parent.Close()

	f, err := openLaneDir(parent, "dir", "x/dir")
	if err != nil {
		t.Fatal(err)
	}
	if f.Name() != "x/dir" {
		t.Fatalf("name %q", f.Name())
	}
	if infos, err := f.Readdir(1); len(infos) != 0 || !errors.Is(err, io.EOF) {
		t.Fatalf("empty directory read: %v %v", infos, err)
	}
	f.Close()

	for _, name := range []string{"file", "link"} {
		if _, err := openLaneDir(parent, name, "x/"+name); !isLaneShapeErr(err) {
			t.Fatalf("%s: %v", name, err)
		}
	}
	if _, err := openLaneDir(parent, "missing", "x/missing"); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("missing: %v", err)
	}
	for _, name := range []string{"", ".", "..", "dir/", "a/b", `a\b`, "a\x00b"} {
		var pe *os.PathError
		if _, err := openLaneDir(parent, name, "x"); !errors.As(err, &pe) || !errors.Is(err, syscall.EINVAL) || pe.Path != "x" {
			t.Fatalf("component %q: %v", name, err)
		}
	}

	done := make(chan error, 1)
	go func() {
		f, err := openLaneDir(parent, "fifo", "x/fifo")
		if err == nil {
			f.Close()
		}
		done <- err
	}()
	select {
	case err := <-done:
		if !isLaneShapeErr(err) {
			t.Fatalf("fifo: %v", err)
		}
	case <-time.After(5 * time.Second):
		if w, err := os.OpenFile(filepath.Join(root, "fifo"), os.O_WRONLY|syscall.O_NONBLOCK, 0); err == nil {
			w.Close()
		}
		<-done
		t.Fatal("opening a FIFO blocked")
	}
}

// A FIFO or a directory at journal.json is a conflict, never pending,
// and a FIFO is classified from its listing without being opened.
func TestPendingRecipeLaneBarrierSpecialJournal(t *testing.T) {
	l := newLaneTree(t)
	l.mkdir(laneRoot + "demo/recipe-txn")
	if err := syscall.Mkfifo(l.path(laneRoot+"demo/recipe-txn/journal.json"), 0o600); err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() { done <- CheckPendingRecipeLanes(l.root) }()
	var err error
	select {
	case err = <-done:
	case <-time.After(5 * time.Second):
		if w, err := os.OpenFile(l.path(laneRoot+"demo/recipe-txn/journal.json"), os.O_WRONLY|syscall.O_NONBLOCK, 0); err == nil {
			w.Close()
		}
		<-done
		t.Fatal("the barrier blocked on a FIFO journal")
	}
	b, ok := AsBarrierError(err)
	if !ok || b.Refusal.Code != CodeRecoveryConflict || b.Refusal.Detail != laneRoot+"demo/recipe-txn/journal.json is not a regular file" {
		t.Fatalf("got %v", err)
	}
	in, r := InspectRecipeLane(l.root, "demo")
	if r != nil || in.State != LaneConflict || in.Entries[2].Kind != "other" {
		t.Fatalf("inspection %+v %v", in, r)
	}
	if ref, err := ClassifyRecipeLanes(lstatLaneReader(l.root)); err != nil || !reflect.DeepEqual(ref, in.Admission) {
		t.Fatalf("classifier %v %v", ref, err)
	}
}
