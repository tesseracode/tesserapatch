package recipeinventory

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func workspace(t *testing.T) string {
	t.Helper()
	if !supported {
		t.Skip("native no-follow reader unavailable")
	}
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	return root
}

func put(t *testing.T, root, name, text string) {
	t.Helper()
	p := filepath.Join(root, filepath.FromSlash(name))
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

func capture(t *testing.T, root string) *Snapshot {
	t.Helper()
	s, err := Open(root)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := s.Close(); err != nil {
			t.Error(err)
		}
	})
	return s
}

func TestSnapshotStableReadOnly(t *testing.T) {
	root := workspace(t)
	put(t, root, ".tpatch/features/example/status.json", "{}")
	put(t, root, ".tpatch/features/example/empty", "")
	before, err := os.Stat(filepath.Join(root, ".tpatch/features/example/status.json"))
	if err != nil {
		t.Fatal(err)
	}
	s := capture(t, root)
	body, present, err := s.ReadFile(".tpatch/features/example/status.json", 2)
	if err != nil || !present || string(body) != "{}" {
		t.Fatalf("body=%q present=%v err=%v", body, present, err)
	}
	body[0] = '['
	body, _, err = s.ReadFile(".tpatch/features/example/status.json", 2)
	if err != nil || string(body) != "{}" {
		t.Fatalf("cached bytes were mutable: %q %v", body, err)
	}
	body, present, err = s.ReadFile(".tpatch/features/example/empty", 1)
	if err != nil || !present || len(body) != 0 {
		t.Fatalf("empty treated as absent: %q %v %v", body, present, err)
	}
	for _, name := range []string{".tpatch/features/example/absent", ".tpatch/missing/nested/file"} {
		body, present, err = s.ReadFile(name, 1)
		if err != nil || present || body != nil {
			t.Fatalf("absence %s: %q %v %v", name, body, present, err)
		}
	}
	names, present, err := s.ReadDir(".tpatch/features/example")
	if err != nil || !present || !reflect.DeepEqual(names, []string{"empty", "status.json"}) {
		t.Fatalf("listing: %q %v %v", names, present, err)
	}
	names[0] = "mutated"
	a, err := s.Bindings()
	if err != nil {
		t.Fatal(err)
	}
	a[0].Identity.Inode = 0
	b, err := s.Bindings()
	if err != nil || b[0].Identity.Inode == 0 {
		t.Fatalf("binding exposed mutable identity: %v %v", b, err)
	}
	j1, err := json.Marshal(b)
	if err != nil {
		t.Fatal(err)
	}
	c, err := s.Bindings()
	if err != nil {
		t.Fatal(err)
	}
	j2, _ := json.Marshal(c)
	if !bytes.Equal(j1, j2) || bytes.Contains(j1, []byte(root)) {
		t.Fatalf("nondeterministic or absolute inventory: %s\n%s", j1, j2)
	}
	after, err := os.Stat(filepath.Join(root, ".tpatch/features/example/status.json"))
	if err != nil || !sameFileState(before, after) {
		t.Fatalf("read changed file: %v", err)
	}
}

func TestSnapshotDrift(t *testing.T) {
	for _, change := range []string{"body", "same-byte-replacement", "delete", "mode", "ancestor", "root", "new-entry", "hardlink", "symlink"} {
		t.Run(change, func(t *testing.T) {
			root := workspace(t)
			put(t, root, "dir/file", "old")
			s := capture(t, root)
			if _, _, err := s.ReadFile("dir/file", 3); err != nil {
				t.Fatal(err)
			}
			p := filepath.Join(root, "dir/file")
			var err error
			switch change {
			case "body":
				err = os.WriteFile(p, []byte("new"), 0o644)
			case "same-byte-replacement":
				put(t, root, "replacement", "old")
				err = os.Rename(filepath.Join(root, "replacement"), p)
			case "delete":
				err = os.Remove(p)
			case "mode":
				err = os.Chmod(p, 0o600)
			case "ancestor":
				err = os.Rename(filepath.Join(root, "dir"), filepath.Join(root, "moved"))
				if err == nil {
					put(t, root, "dir/file", "old")
				}
			case "root":
				err = os.Rename(root, root+"-moved")
				if err == nil {
					t.Cleanup(func() {
						if err := os.Rename(root+"-moved", root); err != nil {
							t.Error(err)
						}
					})
				}
			case "new-entry":
				put(t, root, "dir/another", "extra")
			case "hardlink":
				err = os.Link(p, filepath.Join(root, "dir/alias"))
			case "symlink":
				err = os.Rename(p, filepath.Join(root, "dir/original"))
				if err == nil {
					err = os.Symlink("original", p)
				}
			}
			if err != nil {
				t.Fatal(err)
			}
			if err := s.Recheck(); err == nil {
				t.Fatal("changed inventory was accepted")
			}
			if _, err := s.Bindings(); err == nil {
				t.Fatal("changed inventory exposed reportable bindings")
			}
		})
	}
}

func TestSnapshotAbsentBecomesPresent(t *testing.T) {
	for _, name := range []string{"dir/absent", "missing/nested/file"} {
		t.Run(name, func(t *testing.T) {
			root := workspace(t)
			put(t, root, "dir/existing", "")
			s := capture(t, root)
			if _, present, err := s.ReadFile(name, 8); err != nil || present {
				t.Fatalf("expected absence: %v %v", present, err)
			}
			put(t, root, name, "new")
			if err := s.Recheck(); err == nil {
				t.Fatal("new file at captured absence was accepted")
			}
		})
	}
}

func TestSnapshotRefusesUnsafePaths(t *testing.T) {
	root := workspace(t)
	put(t, root, "dir/regular", "data")
	if err := os.Link(filepath.Join(root, "dir/regular"), filepath.Join(root, "hard")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("dir", filepath.Join(root, "link")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("regular", filepath.Join(root, "dir/symlink")); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"../out", "/tmp/x", "dir//regular", "./dir", "dir/../dir", `dir\regular`, "dir/regular.", "dir/regular ", "link/regular", "dir/symlink", "hard", "dir", "DIR/regular", "missing/../file"} {
		t.Run(name, func(t *testing.T) {
			s := capture(t, root)
			if _, _, err := s.ReadFile(name, 8); err == nil {
				t.Fatalf("unsafe name accepted: %q", name)
			}
		})
	}
	if _, err := Open(filepath.Join(root, "link")); err == nil {
		t.Fatal("symlink workspace was accepted")
	}
}

func TestSnapshotLimitsAndClosedState(t *testing.T) {
	root := workspace(t)
	put(t, root, "exact", "1234")
	put(t, root, "over", "12345")
	s := capture(t, root)
	if _, present, err := s.ReadFile("exact", 4); err != nil || !present {
		t.Fatalf("exact bound: %v %v", present, err)
	}
	if _, _, err := s.ReadFile("over", 4); !errors.Is(err, ErrLimit) {
		t.Fatalf("cap+1: %v", err)
	}
	if _, _, err := s.ReadFile("exact", 3); !errors.Is(err, ErrLimit) {
		t.Fatalf("cached cap+1: %v", err)
	}
	for _, limit := range []int64{0, -1, MaxFileBytes + 1} {
		if _, _, err := s.ReadFile("absent", limit); !errors.Is(err, ErrLimit) {
			t.Fatalf("limit %d: %v", limit, err)
		}
	}
	s.total = MaxTotalBytes - 4
	if _, _, err := s.ReadFile("over", 5); !errors.Is(err, ErrLimit) {
		t.Fatalf("total cap+1: %v", err)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	if _, _, err := s.ReadFile("exact", 4); !errors.Is(err, ErrChanged) {
		t.Fatalf("read after close: %v", err)
	}
	if err := s.Recheck(); !errors.Is(err, ErrChanged) {
		t.Fatalf("recheck after close: %v", err)
	}
}

func TestSnapshotDirectoryEntryBound(t *testing.T) {
	root := workspace(t)
	put(t, root, "many/file", "")
	for i := 0; i < MaxEntries; i++ {
		f, err := os.CreateTemp(filepath.Join(root, "many"), "entry")
		if err != nil {
			t.Fatal(err)
		}
		if err := f.Close(); err != nil {
			t.Fatal(err)
		}
	}
	s := capture(t, root)
	if _, _, err := s.ReadDir("many"); !errors.Is(err, ErrLimit) {
		t.Fatalf("directory cap+1: %v", err)
	}
}

func TestSnapshotUnsupportedPlatform(t *testing.T) {
	if supported {
		t.Skip("supported reader platform")
	}
	if _, err := Open(t.TempDir()); !errors.Is(err, ErrUnsupported) {
		t.Fatalf("unsupported platform must refuse: %v", err)
	}
}

func TestSnapshotAbsenceBindingsAreUnique(t *testing.T) {
	root := workspace(t)
	s := capture(t, root)
	if _, _, err := s.ReadDir("absent"); err != nil {
		t.Fatal(err)
	}
	if _, _, err := s.ReadFile("absent", 1); err != nil {
		t.Fatal(err)
	}
	bindings, err := s.Bindings()
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	for _, b := range bindings {
		if seen[b.Path] || strings.Contains(b.Path, root) {
			t.Fatalf("ambiguous binding: %#v", b)
		}
		seen[b.Path] = true
	}
}

func TestSnapshotDescriptorIdentitySurvivesPathRestoration(t *testing.T) {
	root := workspace(t)
	put(t, root, "dir/file", "same")
	put(t, root, "replacement", "same")
	s := capture(t, root)
	d, err := s.directoryAt("dir")
	if err != nil {
		t.Fatal(err)
	}
	original := filepath.Join(root, "dir/file")
	saved := filepath.Join(root, "saved")
	d.beforeFileOpen = func() {
		if err := os.Rename(original, saved); err != nil {
			t.Fatal(err)
		}
		if err := os.Rename(filepath.Join(root, "replacement"), original); err != nil {
			t.Fatal(err)
		}
	}
	d.afterFileOpen = func() {
		if err := os.Rename(original, filepath.Join(root, "foreign")); err != nil {
			t.Fatal(err)
		}
		if err := os.Rename(saved, original); err != nil {
			t.Fatal(err)
		}
	}
	if _, _, err := s.ReadFile("dir/file", 4); !errors.Is(err, ErrChanged) {
		t.Fatalf("opened foreign inode must fail even when name is restored: %v", err)
	}
}

func TestSnapshotRefusesLinkInstalledBeforeOpen(t *testing.T) {
	root := workspace(t)
	put(t, root, "dir/file", "same")
	put(t, root, "dir/target", "same")
	s := capture(t, root)
	d, err := s.directoryAt("dir")
	if err != nil {
		t.Fatal(err)
	}
	d.beforeFileOpen = func() {
		p := filepath.Join(root, "dir/file")
		if err := os.Remove(p); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink("target", p); err != nil {
			t.Fatal(err)
		}
	}
	opened := false
	d.afterFileOpen = func() { opened = true }
	if _, _, err := s.ReadFile("dir/file", 4); err == nil {
		t.Fatal("followed a link installed after the pre-open inspection")
	}
	if opened {
		t.Fatal("no-follow refusal must happen at open, not after reading")
	}
}
