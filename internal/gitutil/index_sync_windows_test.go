//go:build windows

package gitutil

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestIndexWindowsNativeBarriers(t *testing.T) {
	dir := t.TempDir()
	d, err := BindIndexDirectory(dir)
	if err != nil {
		t.Fatal(err)
	}
	if err := d.Sync(); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(t.TempDir(), "junction")
	if out, err := exec.Command("cmd", "/d", "/c", "mklink", "/J", link, dir).CombinedOutput(); err != nil {
		t.Fatalf("junction: %s: %v", out, err)
	}
	if err := flushIndexObject(link, d.info, true); err == nil {
		t.Fatal("followed junction to matching directory")
	}
	if _, err := BindIndexDirectory(link); err == nil {
		t.Fatal("bound junction")
	}
	path := filepath.Join(dir, "index")
	if err := os.WriteFile(path, []byte("unchanged"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(path, 0400); err != nil {
		t.Fatal(err)
	}
	err = d.SyncRetained(path)
	if e := os.Chmod(path, 0600); e != nil {
		t.Fatal(e)
	}
	if err == nil {
		t.Fatal("accepted read-only retained index")
	}
	if err := d.SyncRetained(path); err != nil {
		t.Fatal(err)
	}
	if b, err := os.ReadFile(path); err != nil || string(b) != "unchanged" {
		t.Fatalf("bytes %q: %v", b, err)
	}
}
