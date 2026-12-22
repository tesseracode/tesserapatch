package gitutil

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestIndexDirectoryBindsBeforeRename(t *testing.T) {
	resetPublishHooks(t)
	dir := filepath.Join(t.TempDir(), "parent")
	if err := os.Mkdir(dir, 0700); err != nil {
		t.Fatal(err)
	}
	target := filepath.Join(dir, "index")
	publishHookDirSync = func(string) error {
		if err := os.Rename(dir, dir+".old"); err != nil {
			t.Fatal(err)
		}
		if err := os.Mkdir(dir, 0700); err != nil {
			t.Fatal(err)
		}
		return nil
	}
	err := DurableWriteFile(dir, target, []byte("complete"), 0600)
	var installed *InstalledWriteError
	if !errors.As(err, &installed) {
		t.Fatalf("replacement accepted or rename failed: %v", err)
	}
	if b, err := os.ReadFile(filepath.Join(dir+".old", "index")); err != nil || string(b) != "complete" {
		t.Fatalf("installed bytes %q: %v", b, err)
	}
}

func TestIndexSyncRetainedExistingOnly(t *testing.T) {
	dir := t.TempDir()
	d, err := BindIndexDirectory(dir)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "index")
	if err := d.SyncRetained(path); err == nil {
		t.Fatal("accepted missing file")
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("created file: %v", err)
	}
	if err := os.WriteFile(path, []byte("retained"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := d.SyncRetained(path); err != nil {
		t.Fatal(err)
	}
	if b, err := os.ReadFile(path); err != nil || string(b) != "retained" {
		t.Fatalf("bytes %q: %v", b, err)
	}
	if err := os.Rename(path, path+".old"); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(path, 0700); err != nil {
		t.Fatal(err)
	}
	if err := d.SyncRetained(path); err == nil {
		t.Fatal("accepted directory")
	}
}

func TestIndexLockCloseAndReplacementReported(t *testing.T) {
	_, tx, _ := stagedTransaction(t)
	if err := tx.LockLive(); err != nil {
		t.Fatal(err)
	}
	if err := tx.lockFile.Close(); err != nil {
		t.Fatal(err)
	}
	path := tx.LockPath()
	if err := os.Rename(path, path+".old"); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("foreign"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := tx.Close(); !errors.Is(err, os.ErrClosed) {
		t.Fatalf("lost close failure: %v", err)
	}
	if b, err := os.ReadFile(path); err != nil || string(b) != "foreign" {
		t.Fatalf("foreign lock %q: %v", b, err)
	}
}
