package receiptslot

import (
	"os"
	"path/filepath"
	"testing"
)

func TestCorrectionSlotProtection(t *testing.T) {
	const slot = ".tpatch/features/owner/artifacts/identity-receipts/same-byte-binding-correction/17.json"
	for _, kind := range []string{"named", "missing", "hardlink", "symlink", "directory alias", "missing under alias", "ancestor", "opened"} {
		t.Run(kind, func(t *testing.T) {
			w := newWS(t)
			target := w.path(slot)
			if kind != "missing" && kind != "missing under alias" {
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
			if kind != "missing" && kind != "missing under alias" {
				data, err := os.ReadFile(w.path(slot))
				info, serr := os.Stat(w.path(slot))
				if err != nil || serr != nil || string(data) != "unaltered" || info.Mode().Perm() != 0o644 {
					t.Fatalf("slot changed: %q %v %v", data, err, serr)
				}
			}
		})
	}
}
