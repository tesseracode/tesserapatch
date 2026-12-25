package workflow

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCompactCommitted(t *testing.T) {
	s, in := rgaS5ReadFixture(t)
	src := compactTestSource(t, s.Root, in)
	dir := filepath.Join(s.Root, ".tpatch", "features", src.Feature)
	write := func(name string, data []byte) {
		p := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(p), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, data, 0644); err != nil {
			t.Fatal(err)
		}
		mustGit(t, s.Root, "add", "-f", "--", p)
	}
	write("status.json", src.Status)
	write("artifacts/post-apply.patch", src.Patch)
	write("artifacts/patch-generations.json", src.Manifest)
	write("artifacts/apply-recipe.json", src.Original)
	write("artifacts/recipe-coverage.json", src.Coverage)
	mustGit(t, s.Root, "commit", "-qm", "missing event")
	missing := mustGit(t, s.Root, "rev-parse", "HEAD")
	write("artifacts/recipe-capture-event.json", src.Event)
	mustGit(t, s.Root, "commit", "-qm", "complete evidence")
	complete := mustGit(t, s.Root, "rev-parse", "HEAD")
	mustGit(t, s.Root, "commit", "--allow-empty", "-qm", "same tree")
	same := mustGit(t, s.Root, "rev-parse", "HEAD")
	write("artifacts/recipe-stale.json", nil)
	mustGit(t, s.Root, "commit", "-qm", "stale")
	stale := mustGit(t, s.Root, "rev-parse", "HEAD")
	if err := os.Remove(filepath.Join(dir, "artifacts/recipe-stale.json")); err != nil {
		t.Fatal(err)
	}
	write("status.json", []byte("{}"))
	b := []byte(`{"feature":"s5","operations":[{"type":"replace-in-file","path":"a.txt","search":"o","replace":"n"},{"type":"replace-in-file","path":"a.txt","search":"ld","replace":"ew"}]}`)
	pin := compactTestPin(src, b)
	prove := func(commit string) (CompactNoWriteProof, error) {
		return ProveCommittedCompact(s.Root, commit, src.Feature, src.BaseCommit, b, pin)
	}
	a, err := prove(complete)
	if err != nil || a.SourceCommit != complete || a.Replacements != 2 {
		t.Fatalf("historical assessment: %+v %v", a, err)
	}
	other, err := prove(same)
	if err != nil || other.Assessment != a.Assessment || other.ProofSHA256 == a.ProofSHA256 {
		t.Fatalf("unbound commit: %+v %v", other, err)
	}
	for commit, reason := range map[string]string{missing: "recipe-capture-event.json", stale: "committed stale marker", "HEAD": "not a full"} {
		if got, err := prove(commit); err == nil || !strings.Contains(err.Error(), reason) || got != (CompactNoWriteProof{}) {
			t.Fatalf("%s: %+v %v", reason, got, err)
		}
	}
}
