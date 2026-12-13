package receiptslot

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
)

// ws is a workspace root resolved through any temp-dir links, so that
// lexical and physical paths agree unless a case deliberately diverges
// them. base is its parent, for paths outside the workspace.
type ws struct {
	t          *testing.T
	base, root string
}

func newWS(t *testing.T) *ws {
	t.Helper()
	base, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	root := filepath.Join(base, "repo")
	if err := os.Mkdir(root, 0o755); err != nil {
		t.Fatal(err)
	}
	return &ws{t: t, base: base, root: root}
}

func slotRel(feature, kind string) string {
	return ".tpatch/features/" + feature + "/" + FeatureRelPath(kind)
}

func (w *ws) path(rel string) string { return filepath.Join(w.root, filepath.FromSlash(rel)) }

func (w *ws) outside(rel string) string { return filepath.Join(w.base, filepath.FromSlash(rel)) }

func (w *ws) writeAt(p, body string) {
	w.t.Helper()
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		w.t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
		w.t.Fatal(err)
	}
}

func (w *ws) write(rel, body string) { w.t.Helper(); w.writeAt(w.path(rel), body) }

func (w *ws) mkdir(rel string) {
	w.t.Helper()
	if err := os.MkdirAll(w.path(rel), 0o755); err != nil {
		w.t.Fatal(err)
	}
}

func (w *ws) symlinkAt(dest, p string) {
	w.t.Helper()
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		w.t.Fatal(err)
	}
	if err := os.Symlink(filepath.FromSlash(dest), p); err != nil {
		w.t.Skipf("symlinks unavailable: %v", err)
	}
}

func (w *ws) symlink(dest, rel string) { w.t.Helper(); w.symlinkAt(dest, w.path(rel)) }

func (w *ws) linkAt(oldPath, newPath string) {
	w.t.Helper()
	if err := os.MkdirAll(filepath.Dir(newPath), 0o755); err != nil {
		w.t.Fatal(err)
	}
	if err := os.Link(oldPath, newPath); err != nil {
		w.t.Skipf("hard links unavailable: %v", err)
	}
}

func (w *ws) link(oldRel, newRel string) { w.t.Helper(); w.linkAt(w.path(oldRel), w.path(newRel)) }

func (w *ws) chmod(rel string, mode os.FileMode) {
	w.t.Helper()
	p := w.path(rel)
	if err := os.Chmod(p, mode); err != nil {
		w.t.Fatal(err)
	}
	w.t.Cleanup(func() { _ = os.Chmod(p, 0o755) })
}

// foldsCase reports whether dir resolves a name whatever its letter
// case, by probing with a scratch file.
func foldsCase(t *testing.T, dir string) bool {
	t.Helper()
	probe := filepath.Join(dir, "case-probe")
	if err := os.WriteFile(probe, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	defer os.Remove(probe)
	a, errA := os.Lstat(probe)
	b, errB := os.Lstat(filepath.Join(dir, "CASE-PROBE"))
	return errA == nil && errB == nil && os.SameFile(a, b)
}

func needPOSIXPermissions(t *testing.T) {
	t.Helper()
	if runtime.GOOS == "windows" || os.Geteuid() == 0 {
		t.Skip("needs POSIX permissions enforced for the test user")
	}
}

type outcome int

const (
	allowed outcome = iota
	named
	alias
	dir
	unresolved
)

func (o outcome) String() string {
	return [...]string{"allowed", "named", "alias", "dir", "unresolved"}[o]
}

type want struct {
	outcome
	kind, feature string
}

func expect(t *testing.T, err error, w want) *ProtectedError {
	t.Helper()
	if w.outcome == allowed {
		if err != nil {
			t.Fatalf("CheckWrite = %v, want allowed", err)
		}
		return nil
	}
	p, ok := AsProtectedError(fmt.Errorf("wrapped: %w", err))
	if !ok {
		t.Fatalf("CheckWrite = %v, want a ProtectedError (%s)", err, w.outcome)
	}
	if !strings.HasPrefix(p.Error(), Code+": ") {
		t.Fatalf("refusal %q does not lead with %s", p.Error(), Code)
	}
	if w.outcome == unresolved {
		if p.Err == nil || p.Exit() != 1 || !strings.Contains(p.Error(), "cannot establish") {
			t.Fatalf("refusal = %+v (exit %d), want an unresolved I/O refusal", p, p.Exit())
		}
		return p
	}
	switch w.outcome {
	case named:
		if p.Alias || p.Dir {
			t.Fatalf("refusal = %+v, want the slot named directly", p)
		}
	case alias:
		if !p.Alias || p.Dir {
			t.Fatalf("refusal = %+v, want an alias of the slot", p)
		}
	case dir:
		if !p.Alias || !p.Dir || !strings.Contains(p.Error(), "is a directory on the path") {
			t.Fatalf("refusal = %+v, want a directory on a slot's path", p)
		}
	}
	if p.Err != nil || p.Exit() != 2 {
		t.Fatalf("refusal = %+v (exit %d), want exit 2", p, p.Exit())
	}
	if p.Kind != w.kind || p.Feature != w.feature {
		t.Fatalf("refusal names kind %q feature %q, want %q %q", p.Kind, p.Feature, w.kind, w.feature)
	}
	return p
}

// TestCheckWrite is the resolution table: every way a target can land
// on, create, or browse to a slot of any feature refuses, wherever the
// caller works, and an independent decoy or ordinary file does not.
func TestCheckWrite(t *testing.T) {
	const manual, legacy = ManualKind, LegacyKind
	ownerManual := slotRel("owner", manual)
	for _, tc := range []struct {
		name   string
		setup  func(w *ws)
		target func(w *ws) string
		want   want
	}{
		// Named by spelling.
		{name: "named manual slot present", setup: func(w *ws) { w.write(ownerManual, "{}") },
			target: func(w *ws) string { return w.path(ownerManual) }, want: want{named, manual, "owner"}},
		{name: "named legacy slot absent", setup: func(w *ws) { w.mkdir(".tpatch/features/owner") },
			target: func(w *ws) string { return w.path(slotRel("owner", legacy)) }, want: want{named, legacy, "owner"}},
		{name: "named slot of an absent feature", setup: func(w *ws) { w.mkdir(".tpatch/features") },
			target: func(w *ws) string { return w.path(slotRel("ghost", manual)) }, want: want{named, manual, "ghost"}},
		{name: "named slot of an uninitialized workspace",
			target: func(w *ws) string { return w.path(slotRel("ghost", legacy)) }, want: want{named, legacy, "ghost"}},
		{name: "named through dot and parent", setup: func(w *ws) { w.write(ownerManual, "{}") }, target: func(w *ws) string {
			return w.root + filepath.FromSlash("/.tpatch/features/owner/artifacts/./identity-receipts/legacy-recipe-adoption/../manual-recipe-acceptance/current.json")
		}, want: want{named, manual, "owner"}},

		// Aliases: the physical destination, whoever the caller is.
		{name: "hard link in another feature", setup: func(w *ws) {
			w.write(ownerManual, "{}")
			w.link(ownerManual, ".tpatch/features/caller/artifacts/notes.md")
		}, target: func(w *ws) string { return w.path(".tpatch/features/caller/artifacts/notes.md") }, want: want{alias, manual, "owner"}},
		{name: "symlink in another feature", setup: func(w *ws) {
			w.write(ownerManual, "{}")
			w.symlink("../owner/"+FeatureRelPath(manual), ".tpatch/features/caller/spec.md")
		}, target: func(w *ws) string { return w.path(".tpatch/features/caller/spec.md") }, want: want{alias, manual, "owner"}},
		{name: "workspace file hard-linked to the slot", setup: func(w *ws) {
			w.write(ownerManual, "{}")
			w.link(ownerManual, "README.md")
		}, target: func(w *ws) string { return w.path("README.md") }, want: want{alias, manual, "owner"}},
		{name: "symlink chain to the legacy slot", setup: func(w *ws) {
			w.write(slotRel("owner", legacy), "{}")
			w.symlink(w.path(slotRel("owner", legacy)), "one")
			w.symlink("one", "two")
		}, target: func(w *ws) string { return w.path("two") }, want: want{alias, legacy, "owner"}},
		{name: "directory symlink onto the present slot", setup: func(w *ws) {
			w.write(ownerManual, "{}")
			w.symlink("../../owner/artifacts/identity-receipts/manual-recipe-acceptance", ".tpatch/features/caller/artifacts/alias")
		}, target: func(w *ws) string { return w.path(".tpatch/features/caller/artifacts/alias/current.json") }, want: want{alias, manual, "owner"}},
		{name: "directory symlink creating an absent slot", setup: func(w *ws) {
			w.mkdir(".tpatch/features/owner/artifacts/identity-receipts/legacy-recipe-adoption")
			w.symlink("../../owner/artifacts/identity-receipts/legacy-recipe-adoption", ".tpatch/features/caller/artifacts/alias")
		}, target: func(w *ws) string { return w.path(".tpatch/features/caller/artifacts/alias/current.json") }, want: want{alias, legacy, "owner"}},
		{name: "directory symlink creating a slot's tail", setup: func(w *ws) {
			w.mkdir(".tpatch/features/owner/artifacts")
			w.symlink(".tpatch/features/owner/artifacts", "docs")
		}, target: func(w *ws) string {
			return w.path("docs/identity-receipts/manual-recipe-acceptance/current.json")
		}, want: want{alias, manual, "owner"}},
		{name: "workspace alias outside the root", setup: func(w *ws) {
			w.mkdir(".tpatch/features/owner/artifacts")
			w.symlinkAt(w.root, w.outside("elsewhere"))
		}, target: func(w *ws) string {
			return filepath.Join(w.outside("elsewhere"), filepath.FromSlash(ownerManual))
		}, want: want{alias, manual, "owner"}},
		{name: "file outside the root hard-linked to the slot", setup: func(w *ws) {
			w.write(ownerManual, "{}")
			w.linkAt(w.path(ownerManual), w.outside("outside.txt"))
		}, target: func(w *ws) string { return w.outside("outside.txt") }, want: want{alias, manual, "owner"}},
		{name: "features alias creating a new feature's slot", setup: func(w *ws) {
			w.mkdir(".tpatch/features")
			w.symlink(".tpatch/features", "feats")
		}, target: func(w *ws) string {
			return w.path("feats/newfeat/" + FeatureRelPath(legacy))
		}, want: want{alias, legacy, "newfeat"}},
		{name: "tpatch alias creating the features tree", setup: func(w *ws) {
			w.mkdir(".tpatch")
			w.symlink(".tpatch", "tp")
		}, target: func(w *ws) string {
			return w.path("tp/features/x/" + FeatureRelPath(manual))
		}, want: want{alias, manual, "x"}},
		{name: "root alias creating the whole slot path", setup: func(w *ws) {
			w.symlinkAt(w.root, w.outside("root-alias"))
		}, target: func(w *ws) string {
			return filepath.Join(w.outside("root-alias"), filepath.FromSlash(slotRel("x", legacy)))
		}, want: want{alias, legacy, "x"}},

		// A dangling link at the first missing component cannot be
		// resolved, wherever it points.
		{name: "dangling link to an absent slot", setup: func(w *ws) {
			w.mkdir(".tpatch/features/caller/artifacts")
			w.symlink("../../owner/"+FeatureRelPath(manual), ".tpatch/features/caller/artifacts/dangle.md")
		}, target: func(w *ws) string { return w.path(".tpatch/features/caller/artifacts/dangle.md") }, want: want{outcome: unresolved}},
		{name: "dangling link to an ordinary absent file", setup: func(w *ws) {
			w.symlink("missing.md", "dangle.md")
		}, target: func(w *ws) string { return w.path("dangle.md") }, want: want{outcome: unresolved}},

		// Directories on a slot's path.
		{name: "feature directory", setup: func(w *ws) { w.write(slotRel("owner", legacy), "{}") },
			target: func(w *ws) string { return w.path(".tpatch/features/owner") }, want: want{dir, manual, "owner"}},
		{name: "artifacts directory", setup: func(w *ws) { w.mkdir(".tpatch/features/owner/artifacts") },
			target: func(w *ws) string { return w.path(".tpatch/features/owner/artifacts") }, want: want{dir, manual, "owner"}},
		{name: "receipts directory", setup: func(w *ws) { w.mkdir(".tpatch/features/owner/artifacts/identity-receipts") },
			target: func(w *ws) string { return w.path(".tpatch/features/owner/artifacts/identity-receipts") }, want: want{dir, manual, "owner"}},
		{name: "legacy kind directory", setup: func(w *ws) {
			w.mkdir(".tpatch/features/owner/artifacts/identity-receipts/legacy-recipe-adoption")
		}, target: func(w *ws) string {
			return w.path(".tpatch/features/owner/artifacts/identity-receipts/legacy-recipe-adoption")
		}, want: want{dir, legacy, "owner"}},
		{name: "receipts directory through another feature's symlink", setup: func(w *ws) {
			w.mkdir(".tpatch/features/owner/artifacts/identity-receipts")
			w.symlink("../owner/artifacts/identity-receipts", ".tpatch/features/caller/receipts")
		}, target: func(w *ws) string { return w.path(".tpatch/features/caller/receipts") }, want: want{dir, manual, "owner"}},
		{name: "features directory", setup: func(w *ws) { w.mkdir(".tpatch/features") },
			target: func(w *ws) string { return w.path(".tpatch/features") }, want: want{outcome: dir}},
		{name: "tpatch directory", setup: func(w *ws) { w.mkdir(".tpatch/features") },
			target: func(w *ws) string { return w.path(".tpatch") }, want: want{outcome: dir}},
		{name: "workspace root", setup: func(w *ws) { w.mkdir(".tpatch/features") },
			target: func(w *ws) string { return w.root }, want: want{outcome: dir}},
		{name: "workspace root without features", setup: func(w *ws) { w.mkdir(".tpatch") },
			target: func(w *ws) string { return w.root }},
		{name: "tpatch directory without features", setup: func(w *ws) { w.mkdir(".tpatch") },
			target: func(w *ws) string { return w.path(".tpatch") }},

		// Independent decoys and ordinary files.
		{name: "same-name decoy at the wrong depth", setup: func(w *ws) {
			w.write(ownerManual, "{}")
			w.write(".tpatch/features/owner/identity-receipts/manual-recipe-acceptance/current.json", "decoy")
		}, target: func(w *ws) string {
			return w.path(".tpatch/features/owner/identity-receipts/manual-recipe-acceptance/current.json")
		}},
		{name: "absent decoy under the feature root", setup: func(w *ws) { w.mkdir(".tpatch/features/owner") }, target: func(w *ws) string {
			return w.path(".tpatch/features/owner/identity-receipts/legacy-recipe-adoption/current.json")
		}},
		{name: "same name in another artifacts directory", setup: func(w *ws) { w.write(ownerManual, "{}") },
			target: func(w *ws) string { return w.path(".tpatch/features/owner/artifacts/other/current.json") }},
		{name: "current.json that is not a slot", setup: func(w *ws) {
			w.write(ownerManual, "{}")
			w.write(".tpatch/features/owner/artifacts/current.json", "x")
		}, target: func(w *ws) string { return w.path(".tpatch/features/owner/artifacts/current.json") }},
		{name: "slot layout of another workspace", setup: func(w *ws) {
			w.write(ownerManual, "{}")
			w.writeAt(w.outside("other/"+ownerManual), "{}")
		}, target: func(w *ws) string { return w.outside("other/" + ownerManual) }},
		{name: "ordinary artifact beside present slots", setup: func(w *ws) {
			w.write(ownerManual, "{}")
			w.write(slotRel("owner", legacy), "{}")
			w.write(".tpatch/features/owner/artifacts/spec.md", "spec")
		}, target: func(w *ws) string { return w.path(".tpatch/features/owner/artifacts/spec.md") }},
		{name: "new artifact", setup: func(w *ws) { w.write(ownerManual, "{}") },
			target: func(w *ws) string { return w.path(".tpatch/features/owner/artifacts/new.md") }},
		{name: "path below a regular file", setup: func(w *ws) { w.write(".tpatch/features/owner/artifacts/spec.md", "spec") },
			target: func(w *ws) string { return w.path(".tpatch/features/owner/artifacts/spec.md/current.json") }},
		{name: "unrelated directory", setup: func(w *ws) { w.mkdir(".tpatch/features/owner/artifacts/other") },
			target: func(w *ws) string { return w.path(".tpatch/features/owner/artifacts/other") }},
		{name: "symlink to an ordinary file", setup: func(w *ws) {
			w.write(ownerManual, "{}")
			w.write("request.md", "r")
			w.symlink("request.md", "alias.md")
		}, target: func(w *ws) string { return w.path("alias.md") }},
		{name: "ordinary file outside the root", setup: func(w *ws) {
			w.write(ownerManual, "{}")
			w.writeAt(w.outside("outside.txt"), "x")
		}, target: func(w *ws) string { return w.outside("outside.txt") }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := newWS(t)
			if tc.setup != nil {
				tc.setup(w)
			}
			expect(t, CheckWrite(w.root, tc.target(w)), tc.want)
		})
	}
}

// TestCheckWriteTargetDisplay: a refused target inside the workspace is
// reported workspace-relative in slash form, and one outside it as the
// absolute path the caller used.
func TestCheckWriteTargetDisplay(t *testing.T) {
	w := newWS(t)
	w.write(slotRel("owner", ManualKind), "{}")
	w.link(slotRel("owner", ManualKind), "docs/notes.md")
	p := expect(t, CheckWrite(w.root, w.path("docs/notes.md")), want{alias, ManualKind, "owner"})
	if p.Target != "docs/notes.md" {
		t.Fatalf("Target = %q, want docs/notes.md", p.Target)
	}
	w.linkAt(w.path(slotRel("owner", ManualKind)), w.outside("outside.txt"))
	p = expect(t, CheckWrite(w.root, w.outside("outside.txt")), want{alias, ManualKind, "owner"})
	if p.Target != w.outside("outside.txt") {
		t.Fatalf("Target = %q, want %q", p.Target, w.outside("outside.txt"))
	}
	if !strings.Contains(p.Error(), "resolves to the manual-recipe-acceptance receipt slot of feature owner") {
		t.Fatalf("message = %q", p.Error())
	}

	// The unresolved component is named relative to the workspace too.
	w.symlink("missing.md", "docs/dangle.md")
	p = expect(t, CheckWrite(w.root, w.path("docs/dangle.md")), want{outcome: unresolved})
	if want := Code + ": cannot establish that docs/dangle.md is not a recipe identity receipt slot: docs/dangle.md is a dangling symbolic link; ordinary writers refuse rather than open it"; p.Error() != want {
		t.Fatalf("message = %q, want %q", p.Error(), want)
	}
	p = expect(t, CheckWrite(w.root, w.path("docs/dangle.md/deeper.md")), want{outcome: unresolved})
	if want := Code + ": cannot establish that docs/dangle.md/deeper.md is not a recipe identity receipt slot: docs/dangle.md is a dangling symbolic link; ordinary writers refuse rather than open it"; p.Error() != want {
		t.Fatalf("message = %q, want %q", p.Error(), want)
	}
}

// TestCheckWriteCaseVariants: a spelling that differs from a slot's
// only in letter case refuses where the file system folds case, and is
// a distinct name the reader never selects where it does not.
func TestCheckWriteCaseVariants(t *testing.T) {
	t.Run("variant of a present slot", func(t *testing.T) {
		w := newWS(t)
		w.write(slotRel("owner", ManualKind), "{}")
		kindDir := w.path(".tpatch/features/owner/artifacts/identity-receipts/manual-recipe-acceptance")
		target := filepath.Join(kindDir, "CURRENT.json")
		if foldsCase(t, kindDir) {
			expect(t, CheckWrite(w.root, target), want{alias, ManualKind, "owner"})
		} else {
			expect(t, CheckWrite(w.root, target), want{})
		}
	})
	t.Run("variant creating an absent slot path", func(t *testing.T) {
		w := newWS(t)
		w.write(".tpatch/features/owner/artifacts/spec.md", "spec")
		artifacts := w.path(".tpatch/features/owner/artifacts")
		target := w.path(".tpatch/features/owner/Artifacts/Identity-Receipts/manual-recipe-acceptance/current.json")
		if foldsCase(t, artifacts) {
			expect(t, CheckWrite(w.root, target), want{alias, ManualKind, "owner"})
		} else {
			expect(t, CheckWrite(w.root, target), want{})
		}
	})
	t.Run("variant through a slot directory alias", func(t *testing.T) {
		w := newWS(t)
		w.mkdir(".tpatch/features/owner/artifacts/identity-receipts/legacy-recipe-adoption")
		w.symlink(".tpatch/features/owner/artifacts/identity-receipts/legacy-recipe-adoption", "alias")
		// The aliased directory is empty, so nothing shows whether it
		// tells case apart: the variant refuses on every host.
		expect(t, CheckWrite(w.root, w.path("alias/Current.JSON")), want{alias, LegacyKind, "owner"})
	})
	t.Run("case variant of the feature directory", func(t *testing.T) {
		// The feature component may be any name, so the spelling is a
		// slot's whether or not it folds onto an existing feature.
		w := newWS(t)
		w.write(slotRel("owner", ManualKind), "{}")
		variant := w.path(".tpatch/features/OWNER/" + FeatureRelPath(ManualKind))
		expect(t, CheckWrite(w.root, variant), want{named, ManualKind, "OWNER"})
	})
}

// TestCheckWriteUnrelatedUnreadableSlot: a slot that cannot be searched
// does not veto writes that could not be it without a second name; a
// multiply linked file, which could be, refuses with exit 1.
func TestCheckWriteUnrelatedUnreadableSlot(t *testing.T) {
	needPOSIXPermissions(t)
	w := newWS(t)
	w.write(slotRel("zzz", ManualKind), "{}")
	w.write(".tpatch/features/demo/artifacts/spec.md", "spec")
	w.write(".tpatch/features/demo/artifacts/current.json", "x")
	w.write("shared.md", "shared")
	w.link("shared.md", ".tpatch/features/demo/artifacts/shared.md")
	w.chmod(".tpatch/features/zzz/artifacts/identity-receipts", 0)

	expect(t, CheckWrite(w.root, w.path(".tpatch/features/demo/artifacts/spec.md")), want{})
	expect(t, CheckWrite(w.root, w.path(".tpatch/features/demo/artifacts/new.md")), want{})
	expect(t, CheckWrite(w.root, w.path(".tpatch/features/demo/artifacts/current.json")), want{})
	p := expect(t, CheckWrite(w.root, w.path(".tpatch/features/demo/artifacts/shared.md")), want{outcome: unresolved})
	if !errors.Is(p, os.ErrPermission) {
		t.Fatalf("unresolved refusal does not unwrap to the permission error: %v", p)
	}
	// The unreadable feature's own slot is still refused by name.
	expect(t, CheckWrite(w.root, w.path(slotRel("zzz", ManualKind))), want{named, ManualKind, "zzz"})
}

// TestCheckWriteSearchDeniedTarget: a target whose own path cannot be
// searched is allowed, since the writer cannot reach anything there.
func TestCheckWriteSearchDeniedTarget(t *testing.T) {
	needPOSIXPermissions(t)
	w := newWS(t)
	w.write(slotRel("owner", ManualKind), "{}")
	w.mkdir("locked")
	w.chmod("locked", 0)
	expect(t, CheckWrite(w.root, w.path("locked/file.txt")), want{})
}

// TestCheckWriteUnlistableFeatures: when the features directory cannot
// be listed, a write that needs the listing refuses with exit 1, and a
// singly linked file that does not end in the slot leaf never lists it.
func TestCheckWriteUnlistableFeatures(t *testing.T) {
	needPOSIXPermissions(t)
	w := newWS(t)
	w.write(slotRel("owner", ManualKind), "{}")
	w.write("plain.md", "plain")
	w.write("current.json", "x")
	w.write("shared.md", "shared")
	w.link("shared.md", "shared-link.md")
	w.chmod(".tpatch/features", 0o311)

	expect(t, CheckWrite(w.root, w.path("plain.md")), want{})
	expect(t, CheckWrite(w.root, w.path("current.json")), want{outcome: unresolved})
	expect(t, CheckWrite(w.root, w.path("shared-link.md")), want{outcome: unresolved})
	expect(t, CheckWrite(w.root, w.path(slotRel("owner", ManualKind))), want{named, ManualKind, "owner"})
}

// TestCheckWriteDeterministicAnswer: when several features answer, the
// refusal names the smallest feature name, and with no refusal the
// failure reported is the smallest feature's.
func TestCheckWriteDeterministicAnswer(t *testing.T) {
	t.Run("refusal", func(t *testing.T) {
		w := newWS(t)
		w.write(slotRel("m", ManualKind), "{}")
		w.link(slotRel("m", ManualKind), slotRel("c", LegacyKind))
		w.link(slotRel("m", ManualKind), slotRel("x", ManualKind))
		w.link(slotRel("m", ManualKind), "shared.txt")
		expect(t, CheckWrite(w.root, w.path("shared.txt")), want{alias, LegacyKind, "c"})
	})
	t.Run("failure", func(t *testing.T) {
		needPOSIXPermissions(t)
		w := newWS(t)
		for _, f := range []string{"y", "x", "z"} {
			w.write(slotRel(f, ManualKind), "{}")
		}
		w.write("shared.md", "shared")
		w.link("shared.md", "shared-link.md")
		for _, f := range []string{"y", "x", "z"} {
			w.chmod(".tpatch/features/"+f+"/artifacts/identity-receipts", 0)
		}
		p := expect(t, CheckWrite(w.root, w.path("shared-link.md")), want{outcome: unresolved})
		if !strings.Contains(p.Err.Error(), filepath.Join("features", "x", "artifacts")) {
			t.Fatalf("failure = %v, want the one for feature x", p.Err)
		}
	})
}

// TestCheckOpened: an open handle is compared by identity, so a link
// swapped in after an earlier path check, or a name that no longer
// names the opened file, cannot redirect the writer's first change.
func TestCheckOpened(t *testing.T) {
	stat := func(t *testing.T, f *os.File) fs.FileInfo {
		t.Helper()
		info, err := f.Stat()
		if err != nil {
			t.Fatal(err)
		}
		return info
	}
	open := func(t *testing.T, p string) *os.File {
		t.Helper()
		f, err := os.OpenFile(p, os.O_RDWR, 0)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { f.Close() })
		return f
	}
	t.Run("ordinary file", func(t *testing.T) {
		w := newWS(t)
		w.write(slotRel("owner", ManualKind), "{}")
		w.write("notes.md", "n")
		f := open(t, w.path("notes.md"))
		expect(t, CheckOpened(w.root, w.path("notes.md"), stat(t, f)), want{})
	})
	t.Run("named slot", func(t *testing.T) {
		w := newWS(t)
		w.write(slotRel("owner", LegacyKind), "{}")
		f := open(t, w.path(slotRel("owner", LegacyKind)))
		expect(t, CheckOpened(w.root, w.path(slotRel("owner", LegacyKind)), stat(t, f)), want{named, LegacyKind, "owner"})
	})
	t.Run("opened through a hard link", func(t *testing.T) {
		w := newWS(t)
		w.write(slotRel("owner", ManualKind), "{}")
		w.link(slotRel("owner", ManualKind), "notes.md")
		f := open(t, w.path("notes.md"))
		expect(t, CheckOpened(w.root, w.path("notes.md"), stat(t, f)), want{alias, ManualKind, "owner"})
	})
	t.Run("name replaced after the open", func(t *testing.T) {
		if runtime.GOOS == "windows" {
			t.Skip("Windows refuses to rename onto a file that is open")
		}
		w := newWS(t)
		w.write(slotRel("owner", ManualKind), "{}")
		w.link(slotRel("owner", ManualKind), "notes.md")
		f := open(t, w.path("notes.md"))
		w.write("replacement.md", "r")
		if err := os.Rename(w.path("replacement.md"), w.path("notes.md")); err != nil {
			t.Fatal(err)
		}
		// The slot now has a single name again, and notes.md is an
		// ordinary file; the handle still writes the slot.
		expect(t, CheckOpened(w.root, w.path("notes.md"), stat(t, f)), want{alias, ManualKind, "owner"})
	})
	t.Run("directory on a slot's path", func(t *testing.T) {
		w := newWS(t)
		w.mkdir(".tpatch/features/owner/artifacts")
		d, err := os.Open(w.path(".tpatch/features/owner/artifacts"))
		if err != nil {
			t.Fatal(err)
		}
		defer d.Close()
		expect(t, CheckOpened(w.root, w.path(".tpatch/features/owner/artifacts"), stat(t, d)), want{dir, ManualKind, "owner"})
	})
}

// TestProtectedErrorText pins each refusal's wording, exit code and
// quoting of planted names.
func TestProtectedErrorText(t *testing.T) {
	const tail = "; ordinary writers never create, modify or replace a receipt slot"
	boom := errors.New("boom")
	for _, tc := range []struct {
		err  ProtectedError
		text string
		exit int
	}{
		{ProtectedError{Kind: ManualKind, Feature: "demo", Target: slotRel("demo", ManualKind)},
			Code + ": " + slotRel("demo", ManualKind) + " is the manual-recipe-acceptance receipt slot of feature demo" + tail, 2},
		{ProtectedError{Kind: LegacyKind, Feature: "demo", Target: "README.md", Alias: true},
			Code + ": README.md resolves to the legacy-recipe-adoption receipt slot of feature demo" + tail, 2},
		{ProtectedError{Kind: ManualKind, Feature: "demo", Target: ".tpatch/features/demo", Alias: true, Dir: true},
			Code + ": .tpatch/features/demo is a directory on the path of the manual-recipe-acceptance receipt slot of feature demo" + tail, 2},
		{ProtectedError{Target: ".tpatch", Alias: true, Dir: true},
			Code + ": .tpatch is a directory on the path of the recipe identity receipt slots" + tail, 2},
		{ProtectedError{Target: "notes.md", Err: boom},
			Code + ": cannot establish that notes.md is not a recipe identity receipt slot: boom; ordinary writers refuse rather than open it", 1},
		{ProtectedError{Kind: ManualKind, Feature: "two words", Target: "a\nb", Alias: true},
			Code + `: "a\nb" resolves to the manual-recipe-acceptance receipt slot of feature "two words"` + tail, 2},
		{ProtectedError{Target: "x", Err: errors.New("bad\x1bname")},
			Code + `: cannot establish that x is not a recipe identity receipt slot: "bad\x1bname"; ordinary writers refuse rather than open it`, 1},
	} {
		if got := tc.err.Error(); got != tc.text {
			t.Errorf("Error() = %q\nwant      %q", got, tc.text)
		}
		if got := tc.err.Exit(); got != tc.exit {
			t.Errorf("%q: Exit() = %d, want %d", tc.text, got, tc.exit)
		}
	}
	p := &ProtectedError{Target: "x", Err: boom}
	if !errors.Is(fmt.Errorf("outer: %w", p), boom) {
		t.Fatal("a ProtectedError does not unwrap to its lookup failure")
	}
	if _, ok := AsProtectedError(errors.New("other")); ok {
		t.Fatal("AsProtectedError matched an unrelated error")
	}
}

func TestDisplayPath(t *testing.T) {
	for in, want := range map[string]string{
		".tpatch/features/demo": ".tpatch/features/demo",
		"naïve/ünïcode.md":      "naïve/ünïcode.md",
		"two words":             `"two words"`,
		`say"hi"`:               `"say\"hi\""`,
		`back\slash`:            `"back\\slash"`,
		"line\nbreak":           `"line\nbreak"`,
		"bidi\u202eexe.md":      `"bidi\u202eexe.md"`,
		"bad\xffbyte":           `"bad\xffbyte"`,
	} {
		if got := DisplayPath(in); got != want {
			t.Errorf("DisplayPath(%q) = %s, want %s", in, got, want)
		}
	}
}

func TestKindsAndPaths(t *testing.T) {
	if got := Kinds(); !slices.Equal(got, []string{"manual-recipe-acceptance", "legacy-recipe-adoption"}) {
		t.Fatalf("Kinds() = %v", got)
	}
	if got := FeatureRelPath(LegacyKind); got != "artifacts/identity-receipts/legacy-recipe-adoption/current.json" {
		t.Fatalf("FeatureRelPath = %q", got)
	}
	for _, kind := range Kinds() {
		parts := strings.Split(slotRel("f", kind), "/")
		if len(parts) != slotDepth || parts[featureIndex] != "f" || parts[kindIndex] != kind || parts[slotDepth-1] != slotLeaf {
			t.Fatalf("slot layout constants disagree with %v", parts)
		}
	}
}

// TestNameMatching covers the name rules a file system may apply when
// it resolves a component: letter case, the invisible code points HFS+
// ignores, and on Windows stream suffixes and trailing dots and spaces.
func TestNameMatching(t *testing.T) {
	for _, tc := range []struct {
		got     string
		windows bool
		want    componentMatch
	}{
		{"current.json", false, exactMatch},
		{"CURRENT.json", false, foldMatch},
		{"curr\u200cent.json", false, foldMatch},
		{"current.json\ufeff", false, foldMatch},
		{"current.json.", false, noMatch},
		{"current.json.", true, exactMatch},
		{"current.json . ", true, exactMatch},
		{"current.json::$DATA", true, exactMatch},
		{"current.json:alt", true, exactMatch},
		{"Current.JSON::$DATA", true, foldMatch},
		{"current.json::$DATA", false, noMatch},
		{"currentjson", true, noMatch},
		{"current.jsonx", false, noMatch},
	} {
		if got := matchComponent(tc.got, "current.json", tc.windows); got != tc.want {
			t.Errorf("matchComponent(%q, windows=%v) = %d, want %d", tc.got, tc.windows, got, tc.want)
		}
	}
	for in, want := range map[string]string{
		"a.txt::$DATA": "a.txt",
		"a.txt:s":      "a.txt",
		"a.txt. . ":    "a.txt",
		"a.txt":        "a.txt",
		"...":          "",
	} {
		if got := windowsName(in); got != want {
			t.Errorf("windowsName(%q) = %q, want %q", in, got, want)
		}
	}
	if got := swapASCIICase("aB1-ç"); got != "Ab1-ç" {
		t.Errorf("swapASCIICase = %q", got)
	}
}

// TestMissingWindowsNames: on Windows a missing tail spelled with a
// stream suffix or trailing dots creates the slot itself.
func TestMissingWindowsNames(t *testing.T) {
	w := newWS(t)
	w.mkdir(".tpatch/features/owner/artifacts/identity-receipts/manual-recipe-acceptance")
	anchor := w.path(".tpatch/features/owner/artifacts/identity-receipts/manual-recipe-acceptance")
	info, err := os.Stat(anchor)
	if err != nil {
		t.Fatal(err)
	}
	for _, leaf := range []string{"current.json::$DATA", "current.json. ", "current.json:x"} {
		c := &check{root: w.root, target: filepath.Join(anchor, leaf), display: leaf, windows: true}
		expect(t, c.missing(anchor, info, []string{leaf}), want{alias, ManualKind, "owner"})
		c.windows = false
		expect(t, c.missing(anchor, info, []string{leaf}), want{})
	}
}

// TestCaseSensitivityProbe: a directory's case behaviour is decided by
// an existing canonical entry or by looking up an entry with its case
// swapped, and stays unknown when nothing can decide it.
func TestCaseSensitivityProbe(t *testing.T) {
	base, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	folds := foldsCase(t, base)
	empty := filepath.Join(base, "empty")
	if err := os.Mkdir(empty, 0o755); err != nil {
		t.Fatal(err)
	}
	if _, known := caseSensitive(empty, "CURRENT.json", "current.json", true); known {
		t.Fatal("an empty directory decided case sensitivity")
	}
	digits := filepath.Join(base, "digits")
	if err := os.Mkdir(digits, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(digits, "123"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if _, known := caseSensitive(digits, "CURRENT.json", "current.json", true); known {
		t.Fatal("a directory of caseless names decided case sensitivity")
	}
	withEntry := filepath.Join(base, "entry")
	if err := os.Mkdir(withEntry, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(withEntry, "Spec.md"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if sensitive, known := caseSensitive(withEntry, "CURRENT.json", "current.json", false); !known || sensitive == folds {
		t.Fatalf("caseSensitive = %v, %v on a host that folds case: %v", sensitive, known, folds)
	}
	// The guard asks only about a variant it found missing, so an
	// existing canonical entry shows the variant is a distinct name.
	if err := os.WriteFile(filepath.Join(withEntry, "current.json"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if sensitive, known := caseSensitive(withEntry, "CURRENT.json", "current.json", true); !known || !sensitive {
		t.Fatalf("caseSensitive with a canonical entry = %v, %v", sensitive, known)
	}
	if _, known := caseSensitive(filepath.Join(base, "absent"), "CURRENT.json", "current.json", false); known {
		t.Fatal("an unreadable directory decided case sensitivity")
	}
}
