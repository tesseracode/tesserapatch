package workflow

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tesseracode/tesserapatch/internal/gitutil"
	"github.com/tesseracode/tesserapatch/internal/receiptslot"
	"github.com/tesseracode/tesserapatch/internal/recipereceipt"
	"github.com/tesseracode/tesserapatch/internal/store"
)

func acceptSlotFixture(t *testing.T) (*store.Store, string, string) {
	t.Helper()
	root := t.TempDir()
	setupGitRepo(t, root)
	s, err := store.Init(root)
	if err != nil {
		t.Fatal(err)
	}
	for _, slug := range []string{"demo", "owner"} {
		if _, err := s.AddFeature(store.AddFeatureInput{Title: slug, Slug: slug, Request: slug}); err != nil {
			t.Fatal(err)
		}
	}
	upstream := gitHeadOf(t, root)
	shadow, err := gitutil.CreateShadow(root, "demo", upstream)
	if err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(shadow, "README.md"), []byte("# Test\nresolved\n"))
	if err := s.MarkFeatureState("demo", store.StateReconcilingShadow, "reconcile", "staged"); err != nil {
		t.Fatal(err)
	}
	st, err := s.LoadFeatureStatus("demo")
	if err != nil {
		t.Fatal(err)
	}
	st.Reconcile.ShadowPath = shadow
	st.Reconcile.UpstreamCommit = upstream
	if err := s.SaveFeatureStatus(st); err != nil {
		t.Fatal(err)
	}
	return s, upstream, shadow
}

func acceptAddedFilePatch(path string) string {
	return fmt.Sprintf("diff --git a/%s b/%s\nnew file mode 100644\n--- /dev/null\n+++ b/%s\n@@ -0,0 +1 @@\n+added\n", path, path, path)
}

// Include directories, links, shadow files and .git (especially the index).
// No Git status command runs between the snapshots: it may refresh the index.
func acceptTreeSnapshot(t *testing.T, root string) map[string]string {
	t.Helper()
	out := make(map[string]string)
	err := filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		value := info.Mode().String()
		switch {
		case info.Mode()&os.ModeSymlink != 0:
			target, err := os.Readlink(path)
			if err != nil {
				return err
			}
			value += "\x00" + target
		case info.Mode().IsRegular():
			body, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			value += "\x00" + string(body)
		case !info.IsDir():
			return fmt.Errorf("unexpected fixture file type: %s", path)
		}
		out[rel] = value
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func acceptSlotRefusal(t *testing.T, s *store.Store, upstream string, files []string, owner, kind string) {
	t.Helper()
	before := acceptTreeSnapshot(t, s.Root)
	result, err := AcceptShadow(s, "demo", files, upstream, AcceptOptions{Phase: "reconcile --resolve --apply"})
	refusal, ok := recipereceipt.AsSlotProtectedError(err)
	if !ok || refusal.Exit() != 2 || refusal.Feature != owner || refusal.Kind != kind {
		t.Errorf("want typed slot refusal for %s/%s, got %v", owner, kind, err)
	}
	if result != nil {
		t.Errorf("refused accept returned a result: %+v", result)
	}
	if changes := diffTrees(before, acceptTreeSnapshot(t, s.Root)); changes != "" {
		t.Errorf("refused accept changed workspace or Git metadata: %s", changes)
	}
}

func TestAcceptShadowSlotPreflightPatchPaths(t *testing.T) {
	for _, owner := range []string{"demo", "owner"} {
		for _, kind := range []string{receiptslot.ManualKind, receiptslot.LegacyKind} {
			for _, effect := range []string{"create", "modify", "delete", "rename-from", "rename-to"} {
				t.Run(owner+"/"+kind+"/"+effect, func(t *testing.T) {
					s, upstream, _ := acceptSlotFixture(t)
					slot := ".tpatch/features/" + owner + "/" + receiptslot.FeatureRelPath(kind)
					if effect == "modify" || effect == "delete" || effect == "rename-from" {
						writeFile(t, filepath.Join(s.Root, filepath.FromSlash(slot)), []byte("genuine\n"))
						mustGit(t, s.Root, "add", "-f", "--", slot)
						mustGit(t, s.Root, "commit", "-m", "seed receipt")
					}
					var patch string
					switch effect {
					case "create":
						patch = acceptAddedFilePatch(slot)
					case "modify":
						patch = fmt.Sprintf("diff --git a/%s b/%s\n--- a/%s\n+++ b/%s\n@@ -1 +1 @@\n-genuine\n+forged\n", slot, slot, slot, slot)
					case "delete":
						patch = fmt.Sprintf("diff --git a/%s b/%s\ndeleted file mode 100644\n--- a/%s\n+++ /dev/null\n@@ -1 +0,0 @@\n-genuine\n", slot, slot, slot)
					case "rename-from":
						patch = fmt.Sprintf("diff --git a/%s b/moved.json\nsimilarity index 100%%\nrename from %s\nrename to moved.json\n", slot, slot)
					case "rename-to":
						writeFile(t, filepath.Join(s.Root, "source.json"), []byte("forged\n"))
						mustGit(t, s.Root, "add", "--", "source.json")
						mustGit(t, s.Root, "commit", "-m", "seed rename source")
						patch = fmt.Sprintf("diff --git a/source.json b/%s\nsimilarity index 100%%\nrename from source.json\nrename to %s\n", slot, slot)
					}
					patch = acceptAddedFilePatch("ordinary.txt") + patch
					if _, err := gitutil.PathsAffectedByPatchStrict(patch); err != nil {
						t.Fatalf("invalid fixture: %v", err)
					}
					if err := s.WriteArtifact("demo", "post-apply.patch", patch); err != nil {
						t.Fatal(err)
					}
					acceptSlotRefusal(t, s, upstream, []string{"README.md"}, owner, kind)
				})
			}
		}
	}
}

func TestAcceptShadowSlotPreflightCopyTargets(t *testing.T) {
	for _, kind := range []string{receiptslot.ManualKind, receiptslot.LegacyKind} {
		for _, emptyPatch := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/empty-patch=%v", kind, emptyPatch), func(t *testing.T) {
				s, upstream, shadow := acceptSlotFixture(t)
				slot := ".tpatch/features/owner/" + receiptslot.FeatureRelPath(kind)
				writeFile(t, filepath.Join(shadow, filepath.FromSlash(slot)), []byte("forged\n"))
				patch := ""
				if !emptyPatch {
					patch = acceptAddedFilePatch("ordinary.txt")
				}
				if err := s.WriteArtifact("demo", "post-apply.patch", patch); err != nil {
					t.Fatal(err)
				}
				acceptSlotRefusal(t, s, upstream, []string{"README.md", slot}, "owner", kind)
			})
		}
	}
}

func TestAcceptShadowSlotPreflightAlias(t *testing.T) {
	s, upstream, _ := acceptSlotFixture(t)
	slot := filepath.Join(s.Root, ".tpatch", "features", "owner", filepath.FromSlash(receiptslot.FeatureRelPath(receiptslot.ManualKind)))
	writeFile(t, slot, []byte("genuine\n"))
	if err := os.Link(slot, filepath.Join(s.Root, "alias.json")); err != nil {
		t.Skipf("hard links unavailable: %v", err)
	}
	mustGit(t, s.Root, "add", "--", "alias.json")
	mustGit(t, s.Root, "commit", "-m", "seed alias")
	patch := acceptAddedFilePatch("ordinary.txt") +
		"diff --git a/alias.json b/alias.json\n--- a/alias.json\n+++ b/alias.json\n@@ -1 +1 @@\n-genuine\n+forged\n"
	if err := s.WriteArtifact("demo", "post-apply.patch", patch); err != nil {
		t.Fatal(err)
	}
	acceptSlotRefusal(t, s, upstream, []string{"README.md"}, "owner", receiptslot.ManualKind)
}

func TestAcceptShadowSlotPreflightMalformedPatch(t *testing.T) {
	for _, patch := range []string{
		"--- /dev/null\n+++ b/ordinary.txt\n@@ -0,0 +1 @@\n+added\n",
		acceptAddedFilePatch("ordinary.txt") + "diff --git a/mismatch.txt b/other.txt\n--- a/mismatch.txt\n+++ b/other.txt\n@@ -1 +1 @@\n-before\n+after\n",
	} {
		t.Run(fmt.Sprintf("bytes=%d", len(patch)), func(t *testing.T) {
			s, upstream, _ := acceptSlotFixture(t)
			if err := s.WriteArtifact("demo", "post-apply.patch", patch); err != nil {
				t.Fatal(err)
			}
			before := acceptTreeSnapshot(t, s.Root)
			result, err := AcceptShadow(s, "demo", []string{"README.md"}, upstream, AcceptOptions{})
			if err == nil || !strings.Contains(err.Error(), "accept: enumerate post-apply.patch paths:") || result != nil {
				t.Errorf("want path-enumeration refusal before accept, got %+v, %v", result, err)
			}
			if changes := diffTrees(before, acceptTreeSnapshot(t, s.Root)); changes != "" {
				t.Errorf("malformed patch changed workspace or Git metadata: %s", changes)
			}
		})
	}
}

func TestAcceptShadowSlotPreflightAllowsOrdinaryPatch(t *testing.T) {
	s, upstream, _ := acceptSlotFixture(t)
	if err := s.WriteArtifact("demo", "post-apply.patch", acceptAddedFilePatch("ordinary.txt")); err != nil {
		t.Fatal(err)
	}
	result, err := AcceptShadow(s, "demo", []string{"README.md"}, upstream, AcceptOptions{})
	if err != nil || result == nil || !result.Pruned || result.RefreshWarning != "" {
		t.Fatalf("ordinary accept: %+v, %v", result, err)
	}
	if got := string(readFile(t, filepath.Join(s.Root, "ordinary.txt"))); got != "added\n" {
		t.Fatalf("forward apply content = %q", got)
	}
	if got := string(readFile(t, filepath.Join(s.Root, "README.md"))); got != "# Test\nresolved\n" {
		t.Fatalf("copy-back content = %q", got)
	}
}
