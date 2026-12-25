package workflow

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/tesseracode/tesserapatch/internal/recipereceipt"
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
	t.Run("unavailable base after successful proof", func(t *testing.T) {
		id := src.BaseCommit
		path := filepath.Join(s.Root, ".git", "objects", id[:2], id[2:])
		if err := os.Rename(path, path+".held"); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() {
			if err := os.Rename(path+".held", path); err != nil {
				t.Fatal(err)
			}
		})
		for name, run := range map[string]func() (CompactNoWriteProof, error){
			"supplied":  func() (CompactNoWriteProof, error) { return ProveCompactNoWrite(src, b, pin) },
			"committed": func() (CompactNoWriteProof, error) { return prove(complete) },
		} {
			got, err := run()
			if got != (CompactNoWriteProof{}) || recipereceipt.CodeOf(err) != recipereceipt.CodeHistoryUnavailable || !strings.Contains(err.Error(), "base commit") {
				t.Errorf("%s: %+v %v", name, got, err)
			}
		}
	})
	other, err := prove(same)
	if err != nil || other.Assessment != a.Assessment || other.ProofSHA256 == a.ProofSHA256 {
		t.Fatalf("unbound commit: %+v %v", other, err)
	}
	images := func(commit string) (CompactImageCoverage, error) {
		return BuildCommittedCompactImages(s.Root, commit, src.Feature, src.BaseCommit, b, pin, a.ProofSHA256)
	}
	fresh, err := images(complete)
	if err != nil || fresh.Proof != a || a.Assessment.V1CoverageStatus != CoverageIncomplete || len(fresh.Rows) != 1 ||
		!fresh.Rows[0].OrderedReplacement || fresh.Rows[0].Path != "a.txt" || !slices.Equal(fresh.Rows[0].OperationIndexes, []int{1, 2}) ||
		len(fresh.ImageCoverageSHA256) != 64 || fresh.ImageCoverageSHA256 == a.Assessment.CoverageSHA256 {
		t.Fatalf("fresh image coverage: %+v %v", fresh, err)
	}
	unsigned := fresh
	unsigned.ImageCoverageSHA256 = ""
	rawImages, err := json.Marshal(unsigned)
	if err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(append([]byte("compact-image-coverage/v1\x00"), rawImages...))
	if hex.EncodeToString(sum[:]) != fresh.ImageCoverageSHA256 {
		t.Fatal("image coverage digest mismatch")
	}
	for _, field := range []string{`"content":"x"`, `"created_by":""`} {
		malformed := bytes.Replace(b, []byte(`"search":`), []byte(field+`,"search":`), 1)
		got, err := BuildCommittedCompactImages(s.Root, complete, src.Feature, src.BaseCommit, malformed, compactTestPin(src, malformed), a.ProofSHA256)
		if err == nil || recipereceipt.CodeOf(err) != recipereceipt.CodeOperationInvalid || got.Rows != nil || got.Proof != (CompactNoWriteProof{}) || got.ImageCoverageSHA256 != "" {
			t.Fatalf("repinned %s: %+v %v", field, got, err)
		}
	}
	fresh.Rows[0].OperationIndexes[0] = 2
	if rebuilt, err := images(complete); err != nil || rebuilt.ImageCoverageSHA256 != fresh.ImageCoverageSHA256 || rebuilt.Rows[0].OperationIndexes[0] != 1 {
		t.Fatalf("independent rebuild: %+v %v", rebuilt, err)
	}
	if refused, err := images(same); err == nil || refused.Rows != nil || refused.Proof != (CompactNoWriteProof{}) || refused.ImageCoverageSHA256 != "" {
		t.Fatalf("stale image coverage: %+v %v", refused, err)
	}
	recheck := func(commit string, candidate []byte, digest string, prior CompactNoWriteProof) (CompactNoWriteProof, error) {
		return RecheckCommittedCompact(s.Root, commit, src.Feature, src.BaseCommit, candidate, pin, digest, prior)
	}
	if got, err := recheck(complete, b, a.ProofSHA256, a); err != nil || got != a {
		t.Fatalf("fresh proof: %+v %v", got, err)
	}
	wrongPin := pin
	wrongPin.EventSHA256 = pin.ManifestSHA256
	for _, tc := range []struct {
		base string
		pin  CompactRevisionPin
	}{{same, pin}, {src.BaseCommit, wrongPin}} {
		got, err := RecheckCommittedCompact(s.Root, complete, src.Feature, tc.base, b, tc.pin, a.ProofSHA256, a)
		if err == nil || !strings.Contains(err.Error(), "stale proof selection") || got != (CompactNoWriteProof{}) {
			t.Fatalf("changed base or pin: %+v %v", got, err)
		}
	}
	extra := bytes.Replace(b, []byte(`]}`), []byte(`,{"type":"replace-in-file","path":"extra.txt","search":"a","replace":"b"}]}`), 1)
	forged := a
	forged.Pin = compactTestPin(src, extra)
	got, err := RecheckCommittedCompact(s.Root, complete, src.Feature, src.BaseCommit, extra, forged.Pin, a.ProofSHA256, forged)
	var refusal *CompactCoverageRefusal
	if got != (CompactNoWriteProof{}) || !errors.As(err, &refusal) || !slices.Contains(refusal.Reasons, "operation-surplus") ||
		refusal.CoverageSHA256 == "" || refusal.CoverageSHA256 == a.Assessment.CoverageSHA256 {
		t.Fatalf("expected fresh surplus refusal: %+v %v", got, err)
	}
	tampered := a
	tampered.Assessment.CoverageSHA256 = CoverageSHA256(src.Coverage)
	promoted := a
	promoted.Assessment.V1CoverageStatus = CoverageComplete
	substituted := a
	substituted.ProofSHA256 = other.ProofSHA256
	for _, tc := range []struct {
		name, commit, digest, reason string
		prior                        CompactNoWriteProof
	}{
		{"same tree", same, a.ProofSHA256, "stale proof selection", a},
		{"wrong digest", complete, other.ProofSHA256, "stale proof selection", a},
		{"matching substituted digests", complete, other.ProofSHA256, "fresh reconstruction", substituted},
		{"old coverage", complete, a.ProofSHA256, "fresh reconstruction", tampered},
		{"promoted verdict", complete, a.ProofSHA256, "fresh reconstruction", promoted},
	} {
		if got, err := recheck(tc.commit, b, tc.digest, tc.prior); err == nil || !strings.Contains(err.Error(), tc.reason) || got != (CompactNoWriteProof{}) {
			t.Fatalf("%s: %+v %v", tc.name, got, err)
		}
	}
	if got, err := recheck(complete, append([]byte(" "), b...), a.ProofSHA256, a); err == nil || !strings.Contains(err.Error(), "unpinned candidate") || got != (CompactNoWriteProof{}) {
		t.Fatalf("changed proposal: %+v %v", got, err)
	}
	for commit, reason := range map[string]string{missing: "recipe-capture-event.json", stale: "committed stale marker", "HEAD": "not a full", complete[:12]: "not a full", strings.ToUpper(complete): "not a full"} {
		if got, err := prove(commit); err == nil || !strings.Contains(err.Error(), reason) || got != (CompactNoWriteProof{}) {
			t.Fatalf("%s: %+v %v", reason, got, err)
		}
	}
	if got, err := ProveCommittedCompact(s.Root, complete, src.Feature, same, b, pin); err == nil || !strings.Contains(err.Error(), "generation, base") || got != (CompactNoWriteProof{}) {
		t.Fatalf("mismatched base: %+v %v", got, err)
	}
	git := func(args ...string) string { return mustGit(t, s.Root, args...) }
	prefix := ".tpatch/features/" + src.Feature + "/"
	status := prefix + "status.json"
	oid := git("rev-parse", complete+":"+status)
	bad := git("rev-parse", complete+":"+prefix+"artifacts/post-apply.patch")
	write("artifacts/recipe-coverage.json", make([]byte, (1<<20)+1))
	large := git("rev-parse", ":"+prefix+"artifacts/recipe-coverage.json")
	for _, tc := range []struct{ name, path, mode, object, reason string }{
		{"executable", "status.json", "100755", oid, "expected committed regular file"},
		{"symlink", "status.json", "120000", oid, "is a symlink"},
		{"status", "status.json", "100644", bad, "stale source"},
		{"oversize", "artifacts/recipe-coverage.json", "100644", large, "bytes, cap"},
		{"patch", "artifacts/post-apply.patch", "100644", oid, "generation, base"},
		{"directory", "status.json/child", "100644", oid, "expected committed regular file"},
		{"marker-tree", "artifacts/recipe-stale.json/child", "100644", oid, "committed stale marker"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			git("read-tree", complete)
			if tc.name == "directory" {
				git("update-index", "--force-remove", status)
			}
			git("update-index", "--add", "--cacheinfo", tc.mode, tc.object, prefix+tc.path)
			id := git("commit-tree", git("write-tree"), "-p", complete, "-m", tc.name)
			if got, err := prove(id); err == nil || !strings.Contains(err.Error(), tc.reason) || got != (CompactNoWriteProof{}) {
				t.Fatalf("%+v %v", got, err)
			}
		})
	}
	git("replace", same, complete)
	if got, err := recheck(complete, b, a.ProofSHA256, a); err == nil || !strings.Contains(err.Error(), "replaced history") || got != (CompactNoWriteProof{}) {
		t.Fatalf("stale history: %+v %v", got, err)
	}
	if got, err := prove(complete); err == nil || !strings.Contains(err.Error(), "replaced history") || got != (CompactNoWriteProof{}) {
		t.Fatalf("replacement: %+v %v", got, err)
	}
	git("replace", "-d", same)
	if err := os.WriteFile(filepath.Join(s.Root, ".git", "shallow"), []byte(complete+"\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if got, err := prove(complete); err == nil || !strings.Contains(err.Error(), "shallow") || got != (CompactNoWriteProof{}) {
		t.Fatalf("shallow: %+v %v", got, err)
	}
}
