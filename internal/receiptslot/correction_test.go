package receiptslot

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCorrectionSlotProtection(t *testing.T) {
	const slot = ".tpatch/features/owner/artifacts/identity-receipts/same-byte-binding-correction/17.json"
	for _, kind := range []string{"named", "missing", "hardlink", "symlink", "directory alias", "missing under alias", "ancestor", "opened"} {
		t.Run(kind, func(t *testing.T) {
			w := newWS(t)
			target := w.path(slot)
			missing := kind == "missing" || kind == "missing under alias"
			if !missing {
				w.write(slot, "unaltered")
			} else {
				w.mkdir(".tpatch/features/owner/artifacts/identity-receipts/same-byte-binding-correction")
			}
			switch kind {
			case "hardlink":
				w.link(slot, "alias.md")
				target = w.path("alias.md")
			case "symlink":
				w.symlink(slot, "alias.md")
				target = w.path("alias.md")
			case "directory alias", "missing under alias":
				w.symlink(filepath.ToSlash(filepath.Dir(slot)), "alias")
				target = w.path("alias/17.json")
			case "ancestor":
				target = filepath.Dir(target)
			}
			before, statErr := os.Lstat(w.path(slot))
			if (missing && !errors.Is(statErr, fs.ErrNotExist)) || (!missing && statErr != nil) {
				t.Fatalf("unexpected initial slot (missing=%v): %v", missing, statErr)
			}
			var err error
			if kind == "opened" {
				f, e := os.Open(target)
				if e != nil {
					t.Fatal(e)
				}
				defer f.Close()
				st, e := f.Stat()
				if e != nil {
					t.Fatal(e)
				}
				err = CheckOpened(w.root, target, st)
			} else {
				err = CheckWrite(w.root, target)
			}
			if p, ok := AsProtectedError(err); !ok || p.Exit() != 2 || p.Kind != CorrectionKind {
				t.Fatalf("not protected: %v", err)
			}
			after, statErr := os.Lstat(w.path(slot))
			if missing {
				if !errors.Is(statErr, fs.ErrNotExist) {
					t.Fatalf("slot no longer absent: %v", statErr)
				}
				return
			}
			if statErr != nil || !os.SameFile(before, after) || before.Mode() != after.Mode() || !before.ModTime().Equal(after.ModTime()) {
				t.Fatalf("slot metadata changed: before=%v after=%v err=%v", before, after, statErr)
			}
			if data, err := os.ReadFile(w.path(slot)); err != nil || string(data) != "unaltered" {
				t.Fatalf("slot changed: %q %v", data, err)
			}
		})
	}
}

// TestCorrectionSlotScanBound: a check enumerates at most SlotScanLimit
// entries of a correction slot directory. At the bound the answer is
// unchanged; one entry more refuses with a typed ScanLimitError (exit 1,
// protection not established), at a non-multiple and a multiple of the
// read batch, and the check changes nothing.
func TestCorrectionSlotScanBound(t *testing.T) {
	if SlotScanLimit != 65536 || slotScanLimit != SlotScanLimit {
		t.Fatalf("scan limit = %d (%d)", SlotScanLimit, slotScanLimit)
	}
	const slotDir = ".tpatch/features/owner/artifacts/identity-receipts/same-byte-binding-correction"
	for _, limit := range []int{300, 512} {
		for _, target := range []string{"hardlink", "directory"} {
			t.Run(fmt.Sprintf("%d/%s", limit, target), func(t *testing.T) {
				old := slotScanLimit
				slotScanLimit = limit
				t.Cleanup(func() { slotScanLimit = old })
				w := newWS(t)
				w.write(slotDir+"/1.json", "final")
				for i := 1; i < limit; i++ {
					w.write(fmt.Sprintf("%s/pad-%06d", slotDir, i), "")
				}
				path := w.path("work")
				if target == "hardlink" {
					w.write("work", "decoy")
					w.link("work", "work-alias")
				} else {
					w.mkdir("work")
				}
				before := treeImage(t, w.root)
				if err := CheckWrite(w.root, path); err != nil {
					t.Fatalf("%d entries refused: %v", limit, err)
				}
				if after := treeImage(t, w.root); after != before {
					t.Fatalf("the check changed the workspace:\n%s\n%s", before, after)
				}
				w.write(slotDir+"/pad-extra", "")
				before = treeImage(t, w.root)
				err := CheckWrite(w.root, path)
				p, ok := AsProtectedError(err)
				var s *ScanLimitError
				if !ok || p.Exit() != 1 || !errors.As(err, &s) || s.Limit != limit || s.Dir != slotDir ||
					!strings.Contains(err.Error(), fmt.Sprintf("cannot establish that work is not a recipe identity receipt slot: %s holds more than %d entries (slot scan limit)", slotDir, limit)) {
					t.Fatalf("%d entries = %v, want a typed scan-limit refusal", limit+1, err)
				}
				if after := treeImage(t, w.root); after != before {
					t.Fatalf("the check changed the workspace:\n%s\n%s", before, after)
				}
			})
		}
	}
}

// treeImage renders every name, mode and file body below root.
func treeImage(t *testing.T, root string) string {
	t.Helper()
	var b strings.Builder
	err := filepath.WalkDir(root, func(p string, _ fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		// Windows directory enumeration can return stale parent mtimes.
		info, err := os.Lstat(p)
		if err != nil {
			return err
		}
		fmt.Fprintf(&b, "%s %v %d", p, info.Mode(), info.ModTime().UnixNano())
		if info.Mode().IsRegular() {
			data, err := os.ReadFile(p)
			if err != nil {
				return err
			}
			fmt.Fprintf(&b, " %q", data)
		}
		b.WriteByte('\n')
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return b.String()
}
