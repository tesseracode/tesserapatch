package workflow

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/tesseracode/tesserapatch/internal/gitutil"
	"github.com/tesseracode/tesserapatch/internal/receiptslot"
)

const acceptTraditionalHidden = "--- a/hidden.txt\n+++ b/hidden.txt\n@@ -1 +1 @@\n-before\n+after\n"

// acceptSeedHidden commits hidden.txt so a traditional record for it
// applies cleanly if accept ever lets Git run it.
func acceptSeedHidden(t *testing.T, root string) {
	t.Helper()
	writeFile(t, filepath.Join(root, "hidden.txt"), []byte("before\n"))
	mustGit(t, root, "add", "--", "hidden.txt")
	mustGit(t, root, "commit", "-m", "seed hidden")
}

// The strict effect grammar skips a traditional record mixed into a
// git-format stream, while git apply runs it. Accept must refuse such a
// stream before any write, slot or not.
func TestAcceptShadowRefusesRecordOutsideStrictGrammar(t *testing.T) {
	for _, tc := range []struct {
		name  string
		patch string
	}{
		{"trailing-traditional", acceptAddedFilePatch("ordinary.txt") + acceptTraditionalHidden},
		{"preamble-traditional", acceptTraditionalHidden + acceptAddedFilePatch("ordinary.txt")},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, upstream, _ := acceptSlotFixture(t)
			acceptSeedHidden(t, s.Root)
			strict, err := gitutil.PathsAffectedByPatchStrict(tc.patch)
			if err != nil || slices.Contains(strict, "hidden.txt") {
				t.Fatalf("fixture must hide the record from the strict grammar: %q %v", strict, err)
			}
			if executed, err := gitutil.ApplyRecordPaths(s.Root, tc.patch); err != nil || !slices.Contains(executed, "hidden.txt") {
				t.Fatalf("fixture must be a record git apply reads: %q %v", executed, err)
			}
			if err := s.WriteArtifact("demo", "post-apply.patch", tc.patch); err != nil {
				t.Fatal(err)
			}
			before := acceptTreeSnapshot(t, s.Root)
			result, err := AcceptShadow(s, "demo", []string{"README.md"}, upstream, AcceptOptions{Phase: "reconcile --resolve --apply"})
			want := `accept: enumerate post-apply.patch paths: git apply reads a record for "hidden.txt" that the strict patch grammar does not describe`
			if err == nil || err.Error() != want || result != nil {
				t.Fatalf("want refusal %q, got %+v, %v", want, result, err)
			}
			if changes := diffTrees(before, acceptTreeSnapshot(t, s.Root)); changes != "" {
				t.Fatalf("refused accept changed workspace or Git metadata: %s", changes)
			}
		})
	}
}

// A slot named only by a record the strict grammar skips still gets the
// typed slot refusal, since Git's own names are checked as targets.
func TestAcceptShadowSlotPreflightGitOnlyRecord(t *testing.T) {
	for _, kind := range []string{receiptslot.ManualKind, receiptslot.LegacyKind} {
		for _, placement := range []string{"trailing", "preamble"} {
			t.Run(kind+"/"+placement, func(t *testing.T) {
				s, upstream, _ := acceptSlotFixture(t)
				slot := ".tpatch/features/owner/" + receiptslot.FeatureRelPath(kind)
				hidden := fmt.Sprintf("--- /dev/null\n+++ b/%s\n@@ -0,0 +1 @@\n+forged\n", slot)
				patch := acceptAddedFilePatch("ordinary.txt") + hidden
				if placement == "preamble" {
					patch = hidden + acceptAddedFilePatch("ordinary.txt")
				}
				if strict, err := gitutil.PathsAffectedByPatchStrict(patch); err != nil || slices.Contains(strict, slot) {
					t.Fatalf("fixture must hide the slot from the strict grammar: %q %v", strict, err)
				}
				if err := s.WriteArtifact("demo", "post-apply.patch", patch); err != nil {
					t.Fatal(err)
				}
				acceptSlotRefusal(t, s, upstream, []string{"README.md"}, "owner", kind)
			})
		}
	}
}

// Ordinary git-format patches, including multi-hunk edits and renames
// whose source only the reverse enumeration names, still accept.
func TestAcceptShadowAllowsOrdinaryMultiRecordPatch(t *testing.T) {
	s, upstream, _ := acceptSlotFixture(t)
	lines := make([]string, 12)
	for i := range lines {
		lines[i] = fmt.Sprintf("line %d", i+1)
	}
	writeFile(t, filepath.Join(s.Root, "multi.txt"), []byte(strings.Join(lines, "\n")+"\n"))
	writeFile(t, filepath.Join(s.Root, "old.txt"), []byte("moved\n"))
	mustGit(t, s.Root, "add", "--", "multi.txt", "old.txt")
	mustGit(t, s.Root, "commit", "-m", "seed multi")
	patch := acceptAddedFilePatch("ordinary.txt") +
		"diff --git a/multi.txt b/multi.txt\n--- a/multi.txt\n+++ b/multi.txt\n" +
		"@@ -1,3 +1,3 @@\n-line 1\n+LINE 1\n line 2\n line 3\n" +
		"@@ -10,3 +10,3 @@\n line 10\n line 11\n-line 12\n+LINE 12\n" +
		"diff --git a/old.txt b/new.txt\nsimilarity index 100%\nrename from old.txt\nrename to new.txt\n"
	if err := s.WriteArtifact("demo", "post-apply.patch", patch); err != nil {
		t.Fatal(err)
	}
	result, err := AcceptShadow(s, "demo", []string{"README.md"}, upstream, AcceptOptions{})
	if err != nil || result == nil || !result.Pruned {
		t.Fatalf("ordinary accept: %+v, %v", result, err)
	}
	lines[0], lines[11] = "LINE 1", "LINE 12"
	if got := string(readFile(t, filepath.Join(s.Root, "multi.txt"))); got != strings.Join(lines, "\n")+"\n" {
		t.Fatalf("multi-hunk content = %q", got)
	}
	if got := string(readFile(t, filepath.Join(s.Root, "new.txt"))); got != "moved\n" {
		t.Fatalf("rename content = %q", got)
	}
	if got := string(readFile(t, filepath.Join(s.Root, "ordinary.txt"))); got != "added\n" {
		t.Fatalf("forward apply content = %q", got)
	}
}

// A patch the strict grammar accepts but Git cannot read fails the
// preflight with Git's own refusal, before any step runs.
func TestAcceptShadowRefusesPatchGitCannotRead(t *testing.T) {
	s, upstream, _ := acceptSlotFixture(t)
	corrupt := "diff --git a/ordinary.txt b/ordinary.txt\nnew file mode 100644\n--- /dev/null\n+++ b/ordinary.txt\n@@ -0,0 +1,3 @@\n+only one line\n"
	if strict, err := gitutil.PathsAffectedByPatchStrict(corrupt); err != nil || !slices.Equal(strict, []string{"ordinary.txt"}) {
		t.Fatalf("fixture must pass the strict grammar: %q %v", strict, err)
	}
	if err := s.WriteArtifact("demo", "post-apply.patch", corrupt); err != nil {
		t.Fatal(err)
	}
	before := acceptTreeSnapshot(t, s.Root)
	result, err := AcceptShadow(s, "demo", []string{"README.md"}, upstream, AcceptOptions{Phase: "reconcile --resolve --apply"})
	if err == nil || result != nil || !strings.HasPrefix(err.Error(), "accept: enumerate post-apply.patch paths: git apply --numstat -z --whitespace=nowarn -: ") {
		t.Fatalf("want Git's enumeration refusal, got %+v, %v", result, err)
	}
	if changes := diffTrees(before, acceptTreeSnapshot(t, s.Root)); changes != "" {
		t.Fatalf("refused accept changed workspace or Git metadata: %s", changes)
	}
}
