package recipereceipt

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

const (
	manualSlotRel = "artifacts/identity-receipts/manual-recipe-acceptance/current.json"
	legacySlotRel = "artifacts/identity-receipts/legacy-recipe-adoption/current.json"
)

// slotTree is a feature directory, resolved through any temp-dir links
// so lexical and physical paths agree unless a case deliberately
// diverges them.
type slotTree struct {
	t  *testing.T
	fd string
}

func newSlotTree(t *testing.T) *slotTree {
	t.Helper()
	base, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	fd := filepath.Join(base, "feature")
	if err := os.MkdirAll(filepath.Join(fd, "artifacts"), 0o755); err != nil {
		t.Fatal(err)
	}
	return &slotTree{t: t, fd: fd}
}

func (s *slotTree) path(rel string) string { return filepath.Join(s.fd, filepath.FromSlash(rel)) }

func (s *slotTree) write(rel, body string) {
	s.t.Helper()
	p := s.path(rel)
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		s.t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
		s.t.Fatal(err)
	}
}

func (s *slotTree) mkdir(rel string) {
	s.t.Helper()
	if err := os.MkdirAll(s.path(rel), 0o755); err != nil {
		s.t.Fatal(err)
	}
}

func (s *slotTree) symlink(dest, rel string) {
	s.t.Helper()
	if err := os.Symlink(dest, s.path(rel)); err != nil {
		s.t.Skipf("symlinks unavailable: %v", err)
	}
}

func (s *slotTree) link(oldRel, newRel string) {
	s.t.Helper()
	if err := os.Link(s.path(oldRel), s.path(newRel)); err != nil {
		s.t.Skipf("hard links unavailable: %v", err)
	}
}

type slotWant int

const (
	slotAllowed slotWant = iota
	slotNamed
	slotAlias
	slotDir
	slotUnresolved
)

func checkSlotWant(t *testing.T, err error, want slotWant, kind ReceiptKind) {
	t.Helper()
	if want == slotAllowed {
		if err != nil {
			t.Fatalf("CheckSlotWrite = %v, want allowed", err)
		}
		return
	}
	p, ok := AsSlotProtectedError(fmt.Errorf("wrapped: %w", err))
	if !ok {
		t.Fatalf("CheckSlotWrite = %v, want a SlotProtectedError", err)
	}
	if !strings.HasPrefix(p.Error(), CodeSlotProtected+": ") {
		t.Fatalf("refusal %q does not lead with %s", p.Error(), CodeSlotProtected)
	}
	switch want {
	case slotUnresolved:
		if p.Err == nil || p.Exit() != ExitIO || !strings.Contains(p.Error(), "cannot establish") {
			t.Fatalf("refusal = %+v (exit %d), want an unresolved I/O refusal", p, p.Exit())
		}
		return
	case slotNamed:
		if p.Alias || p.Dir {
			t.Fatalf("refusal = %+v, want the slot named directly", p)
		}
	case slotAlias:
		if !p.Alias || p.Dir {
			t.Fatalf("refusal = %+v, want an alias of the slot", p)
		}
	case slotDir:
		if !p.Alias || !p.Dir || !strings.Contains(p.Error(), "is a directory on the path") {
			t.Fatalf("refusal = %+v, want a directory on the slot path", p)
		}
	}
	if p.Err != nil || p.Exit() != ExitPolicy {
		t.Fatalf("refusal = %+v (exit %d), want exit %d", p, p.Exit(), ExitPolicy)
	}
	if p.Kind != kind {
		t.Fatalf("refusal kind = %q, want %q", p.Kind, kind)
	}
}

// TestSlotWriteProtection is the R6 resolution table: every way a cleaned
// target can land on, create, or browse to a slot refuses, and an
// independent same-name decoy or ordinary artifact does not.
func TestSlotWriteProtection(t *testing.T) {
	manual, legacy := KindManualRecipeAcceptance, KindLegacyRecipeAdoption
	for _, tc := range []struct {
		name   string
		setup  func(s *slotTree)
		target func(s *slotTree) string
		want   slotWant
		kind   ReceiptKind
	}{
		{name: "direct manual slot", setup: func(s *slotTree) { s.write(manualSlotRel, "{}") },
			target: func(s *slotTree) string { return s.path(manualSlotRel) }, want: slotNamed, kind: manual},
		{name: "direct legacy slot absent", target: func(s *slotTree) string { return s.path(legacySlotRel) }, want: slotNamed, kind: legacy},
		{name: "case variant spelling", target: func(s *slotTree) string {
			return s.path("Artifacts/IDENTITY-receipts/Manual-Recipe-Acceptance/Current.JSON")
		}, want: slotNamed, kind: manual},
		{name: "dot and parent spelling", setup: func(s *slotTree) { s.write(manualSlotRel, "{}") }, target: func(s *slotTree) string {
			return s.fd + "/artifacts/./identity-receipts/legacy-recipe-adoption/../manual-recipe-acceptance/current.json"
		}, want: slotNamed, kind: manual},
		{name: "feature-root symlink to slot", setup: func(s *slotTree) {
			s.write(manualSlotRel, "{}")
			s.symlink(filepath.FromSlash(manualSlotRel), "spec.md")
		}, target: func(s *slotTree) string { return s.path("spec.md") }, want: slotAlias, kind: manual},
		{name: "symlink chain to legacy slot", setup: func(s *slotTree) {
			s.write(legacySlotRel, "{}")
			s.symlink(s.path(legacySlotRel), "artifacts/one")
			s.symlink("one", "artifacts/two")
		}, target: func(s *slotTree) string { return s.path("artifacts/two") }, want: slotAlias, kind: legacy},
		{name: "hard link to slot", setup: func(s *slotTree) {
			s.write(manualSlotRel, "{}")
			s.link(manualSlotRel, "artifacts/notes.md")
		}, target: func(s *slotTree) string { return s.path("artifacts/notes.md") }, want: slotAlias, kind: manual},
		{name: "directory symlink onto present slot", setup: func(s *slotTree) {
			s.write(manualSlotRel, "{}")
			s.symlink(filepath.FromSlash("identity-receipts/manual-recipe-acceptance"), "artifacts/alias")
		}, target: func(s *slotTree) string { return s.path("artifacts/alias/current.json") }, want: slotAlias, kind: manual},
		{name: "directory symlink creating absent slot", setup: func(s *slotTree) {
			s.mkdir("artifacts/identity-receipts/legacy-recipe-adoption")
			s.symlink(filepath.FromSlash("identity-receipts/legacy-recipe-adoption"), "artifacts/alias")
		}, target: func(s *slotTree) string { return s.path("artifacts/alias/CURRENT.json") }, want: slotAlias, kind: legacy},
		{name: "external root alias creating slot tree", setup: func(s *slotTree) {
			if err := os.Symlink(s.fd, filepath.Join(filepath.Dir(s.fd), "elsewhere")); err != nil {
				s.t.Skipf("symlinks unavailable: %v", err)
			}
		}, target: func(s *slotTree) string {
			return filepath.Join(filepath.Dir(s.fd), "elsewhere", filepath.FromSlash(manualSlotRel))
		}, want: slotAlias, kind: manual},
		{name: "dangling leaf link", setup: func(s *slotTree) {
			s.symlink(filepath.FromSlash("identity-receipts/manual-recipe-acceptance/current.json"), "artifacts/dangle.md")
		}, target: func(s *slotTree) string { return s.path("artifacts/dangle.md") }, want: slotUnresolved},
		{name: "feature directory", setup: func(s *slotTree) { s.write(manualSlotRel, "{}") },
			target: func(s *slotTree) string { return s.fd }, want: slotDir, kind: manual},
		{name: "artifacts directory", target: func(s *slotTree) string { return s.path("artifacts") }, want: slotDir, kind: manual},
		{name: "slot directory", setup: func(s *slotTree) { s.mkdir("artifacts/identity-receipts/legacy-recipe-adoption") },
			target: func(s *slotTree) string { return s.path("artifacts/identity-receipts/legacy-recipe-adoption") }, want: slotDir, kind: legacy},
		{name: "symlinked receipts directory", setup: func(s *slotTree) {
			s.mkdir("artifacts/identity-receipts")
			s.symlink("artifacts/identity-receipts", "receipts")
		}, target: func(s *slotTree) string { return s.path("receipts") }, want: slotDir, kind: manual},
		{name: "feature-root same-name decoy", setup: func(s *slotTree) {
			s.write(manualSlotRel, "{}")
			s.write("identity-receipts/manual-recipe-acceptance/current.json", "decoy")
		}, target: func(s *slotTree) string { return s.path("identity-receipts/manual-recipe-acceptance/current.json") }},
		{name: "absent decoy under feature root", target: func(s *slotTree) string {
			return s.path("identity-receipts/legacy-recipe-adoption/current.json")
		}},
		{name: "same name in another artifacts directory", setup: func(s *slotTree) { s.write(manualSlotRel, "{}") },
			target: func(s *slotTree) string { return s.path("artifacts/other/current.json") }},
		{name: "ordinary artifact beside present slots", setup: func(s *slotTree) {
			s.write(manualSlotRel, "{}")
			s.write(legacySlotRel, "{}")
			s.write("artifacts/spec.md", "spec")
		}, target: func(s *slotTree) string { return s.path("artifacts/spec.md") }},
		{name: "new artifact", target: func(s *slotTree) string { return s.path("artifacts/new.md") }},
		{name: "path below a regular file", setup: func(s *slotTree) { s.write("artifacts/spec.md", "spec") },
			target: func(s *slotTree) string { return s.path("artifacts/spec.md/current.json") }},
		{name: "unrelated directory", setup: func(s *slotTree) { s.mkdir("artifacts/other") },
			target: func(s *slotTree) string { return s.path("artifacts/other") }},
		{name: "symlink to ordinary file", setup: func(s *slotTree) {
			s.write("request.md", "r")
			s.symlink("request.md", "alias.md")
		}, target: func(s *slotTree) string { return s.path("alias.md") }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := newSlotTree(t)
			if tc.setup != nil {
				tc.setup(s)
			}
			checkSlotWant(t, CheckSlotWrite(s.fd, tc.target(s)), tc.want, tc.kind)
		})
	}
}

// TestSlotWriteProtectionCaseAlias covers a case-insensitive host, where
// a case variant of the feature directory is the same physical slot even
// though no lexical comparison against featureDir can see it.
func TestSlotWriteProtectionCaseAlias(t *testing.T) {
	s := newSlotTree(t)
	s.write(manualSlotRel, "{}")
	variant := filepath.Join(filepath.Dir(s.fd), "FEATURE")
	info, err := os.Stat(variant)
	if err != nil {
		t.Skip("host file system is case-sensitive")
	}
	if orig, err := os.Stat(s.fd); err != nil || !os.SameFile(info, orig) {
		t.Skip("host file system is case-sensitive")
	}
	checkSlotWant(t, CheckSlotWrite(s.fd, filepath.Join(variant, filepath.FromSlash(manualSlotRel))), slotAlias, KindManualRecipeAcceptance)
	if err := os.Remove(s.path(manualSlotRel)); err != nil {
		t.Fatal(err)
	}
	checkSlotWant(t, CheckSlotWrite(s.fd, filepath.Join(variant, filepath.FromSlash(manualSlotRel))), slotAlias, KindManualRecipeAcceptance)
	checkSlotWant(t, CheckSlotWrite(s.fd, filepath.Join(variant, "artifacts", "spec.md")), slotAllowed, "")
}

// TestSlotWriteProtectionUnreadable: when a slot's state cannot be read,
// a target that could be the slot refuses with exit 1 instead of opening.
func TestSlotWriteProtectionUnreadable(t *testing.T) {
	if runtime.GOOS == "windows" || os.Geteuid() == 0 {
		t.Skip("needs POSIX permissions enforced for the test user")
	}
	s := newSlotTree(t)
	s.write(manualSlotRel, "{}")
	s.write("artifacts/spec.md", "spec")
	receipts := s.path("artifacts/identity-receipts")
	if err := os.Chmod(receipts, 0); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(receipts, 0o755) })
	err := CheckSlotWrite(s.fd, s.path("artifacts/spec.md"))
	checkSlotWant(t, err, slotUnresolved, "")
	if p, _ := AsSlotProtectedError(err); !errors.Is(p, os.ErrPermission) {
		t.Fatalf("unresolved refusal does not unwrap to the permission error: %v", err)
	}
	checkSlotWant(t, CheckSlotWrite(s.fd, s.path("artifacts/new.md")), slotAllowed, "")
	checkSlotWant(t, CheckSlotWrite(s.fd, s.path(manualSlotRel)), slotNamed, KindManualRecipeAcceptance)
}
