//go:build darwin || linux

package gitutil

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	"github.com/tesseracode/tesserapatch/internal/receiptslot"
)

const (
	gsManualSlot = ".tpatch/features/owner/artifacts/identity-receipts/manual-recipe-acceptance/current.json"
	gsLegacySlot = ".tpatch/features/owner/artifacts/identity-receipts/legacy-recipe-adoption/current.json"
	gsSlotBytes  = "{\"externally\":\"corrupted\"}"
)

// gsRepo returns a symlink-free git repository whose feature owner has
// both receipt slots holding gsSlotBytes. gitutil cannot use the store,
// so the slots are written directly.
func gsRepo(t *testing.T) string {
	t.Helper()
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	gitInit(t, dir)
	for _, slot := range []string{gsManualSlot, gsLegacySlot} {
		gsWrite(t, filepath.Join(dir, filepath.FromSlash(slot)), gsSlotBytes)
	}
	return dir
}

func gsWrite(t *testing.T, path, body string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

func gsRead(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func gsAssertSlots(t *testing.T, dir string) {
	t.Helper()
	for _, slot := range []string{gsManualSlot, gsLegacySlot} {
		path := filepath.Join(dir, filepath.FromSlash(slot))
		if info, err := os.Lstat(path); err != nil || !info.Mode().IsRegular() {
			t.Fatalf("slot %s: %v %v", slot, info, err)
		}
		if got := gsRead(t, path); got != gsSlotBytes {
			t.Fatalf("slot %s changed: %q", slot, got)
		}
	}
}

func gsAlias(target, kind string) string {
	return "receipt-slot-protected: " + target + " resolves to the " + kind +
		" receipt slot of feature owner; ordinary writers never create, modify or replace a receipt slot"
}

// gsWantRefusal fails unless err is exactly want and carries the policy
// refusal for target reaching kind's slot of feature owner.
func gsWantRefusal(t *testing.T, err error, want, target, kind string) {
	t.Helper()
	if err == nil || err.Error() != want {
		t.Fatalf("error:\n got %v\nwant %s", err, want)
	}
	p, ok := receiptslot.AsProtectedError(err)
	if !ok || p.Err != nil || p.Exit() != 2 || p.Feature != "owner" || p.Kind != kind || p.Target != target {
		t.Fatalf("refusal: %#v", p)
	}
}

// TestSlotProtectionCopyShadowToRealPrechecksEveryDestination pins the
// accept copy: a destination that is a second link to a slot refuses
// the whole copy before the first file is copied.
func TestSlotProtectionCopyShadowToRealPrechecksEveryDestination(t *testing.T) {
	dir := gsRepo(t)
	head, err := HeadCommit(dir)
	if err != nil {
		t.Fatal(err)
	}
	shadow, err := CreateShadow(dir, "demo", head)
	if err != nil {
		t.Fatal(err)
	}
	gsWrite(t, filepath.Join(shadow, "a.txt"), "shadow a\n")
	gsWrite(t, filepath.Join(shadow, "notes.md"), "shadow notes\n")
	notes := filepath.Join(dir, "notes.md")
	if err := os.Link(filepath.Join(dir, filepath.FromSlash(gsManualSlot)), notes); err != nil {
		t.Fatal(err)
	}

	err = CopyShadowToReal(dir, "demo", []string{"a.txt", "notes.md"})
	gsWantRefusal(t, err, "shadow: copy notes.md: "+gsAlias("notes.md", receiptslot.ManualKind), "notes.md", receiptslot.ManualKind)
	if _, err := os.Lstat(filepath.Join(dir, "a.txt")); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("a.txt was copied before the refusal: %v", err)
	}
	gsAssertSlots(t, dir)

	if err := os.Remove(notes); err != nil {
		t.Fatal(err)
	}
	gsWrite(t, notes, gsSlotBytes)
	if err := CopyShadowToReal(dir, "demo", []string{"a.txt", "notes.md"}); err != nil {
		t.Fatalf("control: %v", err)
	}
	if gsRead(t, filepath.Join(dir, "a.txt")) != "shadow a\n" || gsRead(t, notes) != "shadow notes\n" {
		t.Fatal("control copy incomplete")
	}
	gsAssertSlots(t, dir)
}

// TestSlotProtectionSnapshotRefusesSlotPaths pins the snapshot that
// guards an unapply: the mutation and its restore would both write
// every snapshotted path, so a slot, by name or through a link, is
// refused.
func TestSlotProtectionSnapshotRefusesSlotPaths(t *testing.T) {
	dir := gsRepo(t)
	gsWrite(t, filepath.Join(dir, "a.txt"), "a\n")
	if err := os.Link(filepath.Join(dir, filepath.FromSlash(gsLegacySlot)), filepath.Join(dir, "notes.md")); err != nil {
		t.Fatal(err)
	}
	_, err := SnapshotWorktreePaths(dir, []string{"notes.md", "a.txt"})
	gsWantRefusal(t, err, "snapshot notes.md: "+gsAlias("notes.md", receiptslot.LegacyKind), "notes.md", receiptslot.LegacyKind)

	_, err = SnapshotWorktreePaths(dir, []string{gsManualSlot})
	want := "snapshot " + gsManualSlot + ": receipt-slot-protected: " + gsManualSlot +
		" is the manual-recipe-acceptance receipt slot of feature owner; ordinary writers never create, modify or replace a receipt slot"
	if err == nil || err.Error() != want {
		t.Fatalf("named slot:\n got %v\nwant %s", err, want)
	}
	gsAssertSlots(t, dir)

	if snap, err := SnapshotWorktreePaths(dir, []string{"a.txt"}); err != nil || len(snap.Files) != 1 {
		t.Fatalf("control: %+v %v", snap, err)
	}
}

// TestSlotProtectionRestorePreflightKeepsSlot pins the restore
// preflight: a symbolic link created after the snapshot can make a
// snapshotted path that was absent name a live slot, which the removal
// phase would delete. The whole restore refuses before removing
// anything.
func TestSlotProtectionRestorePreflightKeepsSlot(t *testing.T) {
	dir := gsRepo(t)
	gsWrite(t, filepath.Join(dir, "a.txt"), "a\n")
	snap, err := SnapshotWorktreePaths(dir, []string{"a.txt", "link/current.json"})
	if err != nil {
		t.Fatal(err)
	}
	gsWrite(t, filepath.Join(dir, "a.txt"), "mutated\n")
	if err := os.Symlink(filepath.Dir(filepath.Join(dir, filepath.FromSlash(gsManualSlot))), filepath.Join(dir, "link")); err != nil {
		t.Fatal(err)
	}

	err = snap.Restore(dir)
	gsWantRefusal(t, err, "restore link/current.json: "+gsAlias("link/current.json", receiptslot.ManualKind), "link/current.json", receiptslot.ManualKind)
	gsAssertSlots(t, dir)
	if got := gsRead(t, filepath.Join(dir, "a.txt")); got != "mutated\n" {
		t.Fatalf("refused restore changed a.txt: %q", got)
	}

	if err := os.Remove(filepath.Join(dir, "link")); err != nil {
		t.Fatal(err)
	}
	if err := snap.Restore(dir); err != nil {
		t.Fatalf("control: %v", err)
	}
	if got := gsRead(t, filepath.Join(dir, "a.txt")); got != "a\n" {
		t.Fatalf("control restore: %q", got)
	}
	gsAssertSlots(t, dir)
}

// TestSlotProtectionRestoreRechecksAfterRecreatedLink pins the recreate
// recheck: restoring a snapshotted symbolic link can make a deeper
// snapshotted path reach a slot the preflight saw as unrelated, whether
// the slot exists or would be created.
func TestSlotProtectionRestoreRechecksAfterRecreatedLink(t *testing.T) {
	for _, present := range []bool{true, false} {
		name := "slot present"
		if !present {
			name = "slot absent"
		}
		t.Run(name, func(t *testing.T) {
			dir := gsRepo(t)
			slot := filepath.Join(dir, filepath.FromSlash(gsManualSlot))
			if !present {
				if err := os.Remove(slot); err != nil {
					t.Fatal(err)
				}
			}
			redir := filepath.Join(dir, "redir")
			gsWrite(t, filepath.Join(redir, "manual-recipe-acceptance", "current.json"), "snapshotted\n")
			if err := os.Symlink("redir", filepath.Join(dir, "link")); err != nil {
				t.Fatal(err)
			}
			deep := "link/manual-recipe-acceptance/current.json"
			snap, err := SnapshotWorktreePaths(dir, []string{"link", deep})
			if err != nil {
				t.Fatal(err)
			}

			// Both paths are now absent, so the preflight passes; once
			// the restore recreates link, redir leads to owner's slots.
			if err := os.Remove(filepath.Join(dir, "link")); err != nil {
				t.Fatal(err)
			}
			if err := os.RemoveAll(redir); err != nil {
				t.Fatal(err)
			}
			if err := os.Symlink(filepath.Dir(filepath.Dir(slot)), redir); err != nil {
				t.Fatal(err)
			}

			err = snap.Restore(dir)
			gsWantRefusal(t, err, "restore "+deep+": "+gsAlias(deep, receiptslot.ManualKind), deep, receiptslot.ManualKind)
			if target, err := os.Readlink(filepath.Join(dir, "link")); err != nil || target != "redir" {
				t.Fatalf("link not restored: %q %v", target, err)
			}
			if present {
				gsAssertSlots(t, dir)
			} else if _, err := os.Lstat(slot); !errors.Is(err, fs.ErrNotExist) {
				t.Fatalf("restore created the slot: %v", err)
			}
			entries, err := os.ReadDir(filepath.Dir(slot))
			if err != nil {
				t.Fatal(err)
			}
			for _, e := range entries {
				if e.Name() != "current.json" {
					t.Fatalf("restore left %s in the slot directory", e.Name())
				}
			}
		})
	}
}
