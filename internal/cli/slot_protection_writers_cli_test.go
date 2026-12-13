//go:build darwin || linux

package cli

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/spf13/cobra"
	"github.com/tesseracode/tesserapatch/internal/receiptslot"
	"github.com/tesseracode/tesserapatch/internal/recipereceipt"
	"github.com/tesseracode/tesserapatch/internal/store"
)

// spOwnerWorkspace is rbWorkspace plus a second feature, owner, whose
// manual and legacy slots hold spSlotBytes. Writers acting for demo
// must still refuse owner's slots: the guard is workspace-wide.
func spOwnerWorkspace(t *testing.T) (root, ownerDir string) {
	t.Helper()
	root = rbWorkspace(t, "", "")
	s, err := store.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.AddFeature(store.AddFeatureInput{Title: "owner", Slug: "owner", Request: "owner"}); err != nil {
		t.Fatal(err)
	}
	ownerDir = filepath.Join(root, ".tpatch", "features", "owner")
	spWrite(t, filepath.Join(ownerDir, filepath.FromSlash(spManualSlot)), spSlotBytes)
	spWrite(t, filepath.Join(ownerDir, filepath.FromSlash(spLegacySlot)), spSlotBytes)
	return root, ownerDir
}

// spImage is rbImage without .git, whose index git may refresh on any
// read-only status query.
func spImage(t *testing.T, root string) string {
	t.Helper()
	var rows []string
	for _, row := range strings.Split(rbImage(t, root), "\n") {
		if strings.HasPrefix(row, ".git/") || strings.HasPrefix(row, ".git ") {
			continue
		}
		rows = append(rows, row)
	}
	return strings.Join(rows, "\n")
}

// TestSlotProtectionEditRefusesForeignSlots pins P1-2 for edit: an
// artifact of feature demo that reaches a slot of feature owner through
// a hard link, a symbolic link or a directory alias refuses with exit 2
// naming owner, before $EDITOR starts and with every byte unchanged.
func TestSlotProtectionEditRefusesForeignSlots(t *testing.T) {
	const tail = "; ordinary writers never create, modify or replace a receipt slot\n"
	for _, tc := range []struct {
		name, artifact, stderr string
		plant                  func(t *testing.T, fd, ownerDir string) error
	}{
		{
			name: "hard link", artifact: "artifacts/hard.md",
			stderr: "error: receipt-slot-protected: .tpatch/features/demo/artifacts/hard.md resolves to the manual-recipe-acceptance receipt slot of feature owner" + tail,
			plant: func(t *testing.T, fd, ownerDir string) error {
				return os.Link(filepath.Join(ownerDir, filepath.FromSlash(spManualSlot)), filepath.Join(fd, "artifacts", "hard.md"))
			},
		},
		{
			name: "symbolic link", artifact: "spec-link.md",
			stderr: "error: receipt-slot-protected: .tpatch/features/demo/spec-link.md resolves to the legacy-recipe-adoption receipt slot of feature owner" + tail,
			plant: func(t *testing.T, fd, ownerDir string) error {
				return os.Symlink(filepath.Join("..", "owner", filepath.FromSlash(spLegacySlot)), filepath.Join(fd, "spec-link.md"))
			},
		},
		{
			name: "directory alias", artifact: "artifacts/alias/current.json",
			stderr: "error: receipt-slot-protected: .tpatch/features/demo/artifacts/alias/current.json resolves to the manual-recipe-acceptance receipt slot of feature owner" + tail,
			plant: func(t *testing.T, fd, ownerDir string) error {
				return os.Symlink(filepath.Join(ownerDir, "artifacts", "identity-receipts", "manual-recipe-acceptance"), filepath.Join(fd, "artifacts", "alias"))
			},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root, ownerDir := spOwnerWorkspace(t)
			fd := spFeature(root)
			if err := os.MkdirAll(filepath.Join(fd, "artifacts"), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := tc.plant(t, fd, ownerDir); err != nil {
				t.Fatal(err)
			}
			marker := spEditor(t)
			before := rbImage(t, root)
			stdout, stderr, code := runCmdExit("edit", "--path", root, "demo", tc.artifact)
			if code != recipereceipt.ExitPolicy || stdout != "" || stderr != tc.stderr {
				t.Fatalf("edit %s = exit %d stdout %q stderr %q\nwant exit 2 stderr %q", tc.artifact, code, stdout, stderr, tc.stderr)
			}
			if _, err := os.Stat(marker); !errors.Is(err, os.ErrNotExist) {
				t.Fatalf("edit %s launched the editor (%v)", tc.artifact, err)
			}
			if after := rbImage(t, root); after != before {
				t.Fatalf("edit %s changed the workspace:\nbefore:\n%s\nafter:\n%s", tc.artifact, before, after)
			}
		})
	}
}

// TestSlotProtectionApplyExecuteRefusesBeforeStatus pins P1-3 for apply
// --mode execute: a recipe whose operation reaches another feature's
// slot refuses with exit 2 before the progress mark or any operation
// runs, so the whole workspace (status.json included) is unchanged.
func TestSlotProtectionApplyExecuteRefusesBeforeStatus(t *testing.T) {
	root, ownerDir := spOwnerWorkspace(t)
	fd := spFeature(root)
	recipe := `{
  "feature": "demo",
  "operations": [
    {"type": "write-file", "path": "first.md", "content": "first\n"},
    {"type": "write-file", "path": "notes.md", "content": "clobbered\n"}
  ]
}
`
	spWrite(t, filepath.Join(fd, "artifacts", "apply-recipe.json"), recipe)
	if err := os.Link(filepath.Join(ownerDir, filepath.FromSlash(spManualSlot)), filepath.Join(root, "notes.md")); err != nil {
		t.Fatal(err)
	}
	before := spImage(t, root)
	_, stderr, code := runCmdExit("apply", "--path", root, "demo", "--mode", "execute")
	want := "error: [write-file] notes.md: receipt-slot-protected: notes.md resolves to the manual-recipe-acceptance receipt slot of feature owner; ordinary writers never create, modify or replace a receipt slot\n"
	if code != recipereceipt.ExitPolicy || !strings.HasSuffix(stderr, want) {
		t.Fatalf("apply execute = exit %d stderr %q, want exit 2 ending %q", code, stderr, want)
	}
	if after := spImage(t, root); after != before {
		t.Fatalf("apply execute changed the workspace before refusing:\nbefore:\n%s\nafter:\n%s", before, after)
	}
}

// TestSlotProtectionCycleRefusesBeforeExecuting pins P1-3 for cycle: the
// recipe is checked whole before the [5/6] progress mark, so a target
// reaching a slot leaves the feature where implement left it.
func TestSlotProtectionCycleRefusesBeforeExecuting(t *testing.T) {
	root, ownerDir := spOwnerWorkspace(t)
	slot := filepath.Join(ownerDir, filepath.FromSlash(spManualSlot))
	// The offline cycle's heuristic recipe is one ensure-directory of
	// src/; here src is a link to a slot file, not a directory.
	if err := os.Symlink(slot, filepath.Join(root, "src")); err != nil {
		t.Fatal(err)
	}
	_, stderr, code := runCmdExit("cycle", "--path", root, "demo")
	want := "error: [ensure-directory] src/: receipt-slot-protected: src resolves to the manual-recipe-acceptance receipt slot of feature owner; ordinary writers never create, modify or replace a receipt slot\n"
	if code != recipereceipt.ExitPolicy || !strings.HasSuffix(stderr, want) {
		t.Fatalf("cycle = exit %d stderr %q, want exit 2 ending %q", code, stderr, want)
	}
	s, err := store.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	st, err := s.LoadFeatureStatus("demo")
	if err != nil {
		t.Fatal(err)
	}
	if st.LastCommand == "cycle" || st.Notes == "Executing recipe" {
		t.Fatalf("cycle marked the recipe as executing before refusing: %+v", st)
	}
	if got, err := os.ReadFile(slot); err != nil || string(got) != spSlotBytes {
		t.Fatalf("slot = %q, %v; want the original bytes", got, err)
	}
	if fi, err := os.Lstat(filepath.Join(root, "src")); err != nil || fi.Mode()&os.ModeSymlink == 0 {
		t.Fatalf("src link was replaced: %v", err)
	}
}

// TestSlotProtectionInstallSkillsRefusesWhole: init cannot reach a slot
// today (it refuses an existing .tpatch), so this pins the defense in
// depth directly: a skill destination that reaches a slot refuses the
// whole install before any skill is written.
func TestSlotProtectionInstallSkillsRefusesWhole(t *testing.T) {
	root, ownerDir := spOwnerWorkspace(t)
	slot := filepath.Join(ownerDir, filepath.FromSlash(spManualSlot))
	if err := os.Link(slot, filepath.Join(root, ".windsurfrules")); err != nil {
		t.Fatal(err)
	}
	before := rbImage(t, root)
	var out bytes.Buffer
	cmd := &cobra.Command{}
	cmd.SetOut(&out)
	err := installSkills(cmd, root)
	p, ok := receiptslot.AsProtectedError(err)
	if !ok || p.Exit() != 2 || p.Target != ".windsurfrules" || p.Feature != "owner" || p.Kind != receiptslot.ManualKind {
		t.Fatalf("installSkills = %v, want the alias refusal for .windsurfrules", err)
	}
	if out.Len() != 0 {
		t.Fatalf("installSkills reported installs before refusing: %q", out.String())
	}
	if after := rbImage(t, root); after != before {
		t.Fatalf("installSkills wrote before refusing:\nbefore:\n%s\nafter:\n%s", before, after)
	}
	if err := os.Remove(filepath.Join(root, ".windsurfrules")); err != nil {
		t.Fatal(err)
	}
	if err := installSkills(cmd, root); err != nil {
		t.Fatalf("installSkills without the alias = %v", err)
	}
	if _, err := os.Stat(filepath.Join(root, ".windsurfrules")); err != nil {
		t.Fatalf("installSkills did not write .windsurfrules: %v", err)
	}
}

// TestSlotProtectionLandJournalWriters: both land journal writers check
// the journal path before their first side effect, so a journal name
// planted as a link to a slot refuses and the slot keeps its bytes.
func TestSlotProtectionLandJournalWriters(t *testing.T) {
	root, ownerDir := spOwnerWorkspace(t)
	slot := filepath.Join(ownerDir, filepath.FromSlash(spManualSlot))
	journal := landJournalPath(root, "demo")
	if err := os.MkdirAll(filepath.Dir(journal), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Link(slot, journal); err != nil {
		t.Fatal(err)
	}
	before := rbImage(t, root)
	for name, write := range map[string]func() error{
		// The refusal comes before the transaction is touched, so a nil
		// transaction is never dereferenced.
		"writeLandJournal":   func() error { return writeLandJournal(root, "demo", nil, "") },
		"writeJournalStruct": func() error { return writeJournalStruct(root, "demo", &landJournal{}) },
	} {
		err := write()
		if p, ok := receiptslot.AsProtectedError(err); !ok || p.Exit() != 2 || !p.Alias || p.Feature != "owner" {
			t.Fatalf("%s = %v, want the alias refusal naming owner", name, err)
		}
		if after := rbImage(t, root); after != before {
			t.Fatalf("%s wrote before refusing:\nbefore:\n%s\nafter:\n%s", name, before, after)
		}
	}
	if err := os.Remove(journal); err != nil {
		t.Fatal(err)
	}
	if err := writeJournalStruct(root, "demo", &landJournal{}); err != nil {
		t.Fatalf("writeJournalStruct without the alias = %v", err)
	}
	if got, err := os.ReadFile(slot); err != nil || string(got) != spSlotBytes {
		t.Fatalf("slot = %q, %v; want the original bytes", got, err)
	}
}
