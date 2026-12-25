package workflow

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/tesseracode/tesserapatch/internal/patchobs"
	"github.com/tesseracode/tesserapatch/internal/recipereceipt"
	"github.com/tesseracode/tesserapatch/internal/store"
)

func TestCompactOversizedContent(t *testing.T) {
	s := setupVerifyFeature(t, "s5")
	// Each literal quote needs two JSON bytes even without metadata.
	tail := "1\n2\n3\n" + strings.Repeat(`"`, recipereceipt.MaxRecipeBytes/2+1) + "\n"
	pre, post := "old\n"+tail, "new\n"+tail
	path := filepath.Join(s.Root, "a.txt")
	if err := os.WriteFile(path, []byte(pre), 0644); err != nil {
		t.Fatal(err)
	}
	mustGit(t, s.Root, "add", "a.txt")
	mustGit(t, s.Root, "commit", "-qm", "reference")
	if err := os.WriteFile(path, []byte(post), 0644); err != nil {
		t.Fatal(err)
	}
	diff := mustGit(t, s.Root, "diff", "--", "a.txt") + "\n"
	obs := patchobs.Observe(patchobs.Input{RepoRoot: s.Root, Slug: "s5", Producer: patchobs.ProducerRecord,
		Patch: diff, PatchPresent: true, PreimageRef: "HEAD", Capture: patchobs.CaptureDescriptor{Mode: patchobs.CaptureModeWorkingTreeAll}})
	src := compactTestSource(t, s.Root, rgaS3Inputs(t, obs, rgaS3Write("a.txt", pre, post, false)))
	candidate := []byte(`{"feature":"s5","operations":[{"type":"replace-in-file","path":"a.txt","search":"o","replace":"n"},{"type":"replace-in-file","path":"a.txt","search":"ld","replace":"ew"}]}`)
	if len(src.Original) <= recipereceipt.MaxRecipeBytes || len(candidate) >= recipereceipt.MaxRecipeBytes {
		t.Fatal("invalid recipe sizes")
	}
	pin := compactTestPin(src, candidate)
	t.Run("surplus", func(t *testing.T) {
		extra := bytes.Replace(candidate, []byte(`]}`), []byte(`,{"type":"replace-in-file","path":"extra.txt","search":"a","replace":"b"}]}`), 1)
		p := compactTestPin(src, extra)
		_, err := AssessCompactRevision(src, extra, p)
		var refusal *CompactCoverageRefusal
		if !errors.As(err, &refusal) || !slices.Contains(refusal.Reasons, "operation-surplus") || refusal.ExactPostimage ||
			refusal.CoverageSHA256 == "" || refusal.CoverageSHA256 == CoverageSHA256(src.Coverage) {
			t.Fatalf("surplus assessment: %v", err)
		}
		got, err := ProveCompactNoWrite(src, extra, p)
		var blocked *CompactCoverageRefusal
		if got != (CompactNoWriteProof{}) || !errors.As(err, &blocked) || blocked.CoverageSHA256 != refusal.CoverageSHA256 {
			t.Fatalf("surplus proof: %+v %v", got, err)
		}
	})
	t.Run("public-replay-limit", func(t *testing.T) {
		r := ApplyRecipe{Feature: "s5"}
		for i := 0; i <= 4*recipereceipt.MaxTotalProofBytes/len(pre); i++ {
			r.Operations = append(r.Operations, RecipeOperation{Type: "replace-in-file", Path: "a.txt", Search: fmt.Sprintf("%04d", i), Replace: "done"})
		}
		raw, err := EncodeRecipe(r)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := ProveCompactNoWrite(src, raw, compactTestPin(src, raw)); err == nil || !strings.Contains(err.Error(), "replay work limit") {
			t.Fatalf("expected work refusal: %v", err)
		}
	})
	original, coverage := CoverageSHA256(src.Original), CoverageSHA256(src.Coverage)
	_, err := AssessCompactRevision(src, candidate, pin)
	var refusal *CompactCoverageRefusal
	if !errors.As(err, &refusal) || !refusal.ExactPostimage || refusal.AllAlreadyPresent {
		t.Fatalf("v1: %v", err)
	}
	got, err := ProveCompactNoWrite(src, candidate, pin)
	if err != nil || got.ReplacementPaths != 1 || got.Replacements != 2 || got.Assessment.V1CoverageStatus != CoverageIncomplete ||
		got.Assessment.CoverageSHA256 != refusal.CoverageSHA256 || got.ProofSHA256 == "" {
		t.Fatalf("ordered result: %+v %v", got, err)
	}
	if again, err := ProveCompactNoWrite(src, candidate, pin); err != nil || again != got {
		t.Fatalf("repeat: %v", err)
	}
	if compactTestPin(src, candidate) != pin || CoverageSHA256(src.Original) != original || CoverageSHA256(src.Coverage) != coverage ||
		CoverageSHA256(src.Patch) != got.Assessment.PatchSHA256 {
		t.Fatal("source changed")
	}
}

func TestCompactRecordConsumption(t *testing.T) {
	s, in := rgaS5ReadFixture(t)
	base := in.Observation.Reference.Commit
	for _, patch := range []string{
		strings.Replace(rgaS3ModifyPatch, "--- a/a.txt\n+++ b/a.txt", "--- a/other.txt\n+++ b/other.txt", 1),
		strings.Replace(rgaS3ModifyPatch, "+++ b/a.txt", "+++ b/other.txt\n+++ b/a.txt", 1),
		rgaS3ModifyPatch + "\n+hidden\n",
		rgaS3ModifyPatch + "\nGIT binary patch\n",
		strings.Replace(rgaS3ModifyPatch, "@@ -1 +1 @@\n-old\n", "@@ -1 +1,2 @@\n-old\n+\n\\ No newline at end of file\n", 1),
		rgaS3ModifyPatch + "@@ -2 +2 @@\n x\n",
	} {
		obs := patchobs.Observe(patchobs.Input{RepoRoot: s.Root, Slug: "s5", Producer: patchobs.ProducerRecord,
			Patch: patch, PatchPresent: true, PreimageRef: "HEAD",
			Capture: patchobs.CaptureDescriptor{Mode: patchobs.CaptureModeWorkingTreeAll}})
		src := compactTestSource(t, s.Root, rgaS3Inputs(t, obs, rgaS3Write("a.txt", "old\n", "new\n", false)))
		b := []byte(`{"feature":"s5","operations":[{"type":"replace-in-file","path":"a.txt","search":"o","replace":"n"},{"type":"replace-in-file","path":"a.txt","search":"ld","replace":"ew"}]}`)
		pin := compactTestPin(src, b)
		check := func(proof CompactNoWriteProof, err error) {
			t.Helper()
			if proof != (CompactNoWriteProof{}) || err == nil || !strings.Contains(err.Error(), "unsupported record") {
				t.Fatalf("record %q: %+v %v", patch, proof, err)
			}
		}
		check(ProveCompactNoWrite(src, b, pin))
		id := commitCompactFixture(t, s.Root, src, base)
		check(ProveCommittedCompact(s.Root, id, src.Feature, base, b, pin))
		prior := CompactNoWriteProof{SourceCommit: id, Pin: pin, ProofSHA256: strings.Repeat("a", 64)}
		prior.Assessment.BaseCommit = base
		check(RecheckCommittedCompact(s.Root, id, src.Feature, base, b, pin, prior.ProofSHA256, prior))
		if match, err := CompareCompactTarget(s.Root, id, src.Feature, base, base, b, pin, prior.ProofSHA256, prior.ProofSHA256); match != (CompactTargetMatch{}) || err == nil || !strings.Contains(err.Error(), "unsupported record") {
			t.Fatalf("target: %+v %v", match, err)
		}
	}
	testCompactSecondHunk(t, s.Root)
}

func commitCompactFixture(t *testing.T, root string, src CompactRevisionSource, base string) string {
	t.Helper()
	dir := filepath.Join(root, ".tpatch", "features", src.Feature)
	if err := os.MkdirAll(filepath.Join(dir, "artifacts"), 0755); err != nil {
		t.Fatal(err)
	}
	for name, data := range map[string][]byte{
		"status.json": src.Status, "artifacts/post-apply.patch": src.Patch,
		"artifacts/patch-generations.json": src.Manifest, "artifacts/apply-recipe.json": src.Original,
		"artifacts/recipe-coverage.json": src.Coverage, "artifacts/recipe-capture-event.json": src.Event,
	} {
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, data, 0644); err != nil {
			t.Fatal(err)
		}
		mustGit(t, root, "add", "-f", "--", path)
	}
	return mustGit(t, root, "commit-tree", mustGit(t, root, "write-tree"), "-p", base, "-m", "mixed evidence")
}

func testCompactSecondHunk(t *testing.T, root string) {
	if err := os.WriteFile(filepath.Join(root, "a.txt"), []byte("old\nx\n"), 0644); err != nil {
		t.Fatal(err)
	}
	mustGit(t, root, "add", "a.txt")
	id := mustGit(t, root, "commit-tree", mustGit(t, root, "write-tree"), "-m", "two lines")
	const second = "@@ -2 +2 @@\n-x\n+y\n"
	if rows, err := compactImages(root, id, rgaS3ModifyPatch+second, 32, recipereceipt.NewBudget()); err != nil || len(rows) != 1 || string(rows[0].Post.Bytes) != "new\ny\n" {
		t.Fatalf("two hunks: %v", err)
	}
	if rows, err := compactImages(root, id, rgaS3ModifyPatch+"\n--- a/hidden\n+++ b/hidden\n"+second, 32, recipereceipt.NewBudget()); rows != nil || err == nil || !strings.Contains(err.Error(), "unsupported record") {
		t.Fatalf("misassigned hunk: %v", err)
	}
}

func TestCompactBaseEntries(t *testing.T) {
	s, in := rgaS5ReadFixture(t)
	base := in.Observation.Reference.Commit
	const hidden = "--- /dev/null\n+++ b/hidden\n@@ -0,0 +1 @@\n+hidden\n"
	if rows, err := compactImages(s.Root, base, hidden+rgaS3ModifyPatch, 32, recipereceipt.NewBudget()); rows != nil || err == nil || !strings.Contains(err.Error(), "uncovered patch bytes") {
		t.Fatalf("unassigned prefix: %d rows, %v", len(rows), err)
	}
	obs := patchobs.Observe(patchobs.Input{RepoRoot: s.Root, Slug: "s5", Producer: patchobs.ProducerRecord,
		Patch: hidden + rgaS3ModifyPatch, PatchPresent: true, PreimageRef: "HEAD",
		Capture: patchobs.CaptureDescriptor{Mode: patchobs.CaptureModeWorkingTreeAll}})
	src := compactTestSource(t, s.Root, rgaS3Inputs(t, obs, rgaS3Write("a.txt", "old\n", "new\n", false)))
	candidate := []byte(`{"feature":"s5","operations":[{"type":"replace-in-file","path":"a.txt","search":"o","replace":"n"},{"type":"replace-in-file","path":"a.txt","search":"ld","replace":"ew"}]}`)
	if proof, err := ProveCompactNoWrite(src, candidate, compactTestPin(src, candidate)); err == nil || !strings.Contains(err.Error(), "uncovered patch bytes") || proof != (CompactNoWriteProof{}) {
		t.Fatalf("repinned prefix: %+v %v", proof, err)
	}
	git := func(args ...string) string { return mustGit(t, s.Root, args...) }
	blob := git("rev-parse", base+":a.txt")
	rawID, err := hex.DecodeString(blob)
	if err != nil {
		t.Fatal(err)
	}
	entry := append([]byte("100644 a.txt\x00"), rawID...)
	if err := os.WriteFile(filepath.Join(s.Root, "duplicate-tree"), bytes.Repeat(entry, 2), 0600); err != nil {
		t.Fatal(err)
	}
	tree := git("hash-object", "-w", "--literally", "-t", "tree", "duplicate-tree")
	duplicate := git("commit-tree", tree, "-m", "duplicate base name")
	if rows, err := compactImages(s.Root, duplicate, rgaS3ModifyPatch, 8, recipereceipt.NewBudget()); rows != nil || recipereceipt.CodeOf(err) != recipereceipt.CodeProofUnsupported || !strings.Contains(err.Error(), `lists "a.txt" twice`) {
		t.Fatalf("duplicate base entry: %+v %v", rows, err)
	}
	const typeChange = "diff --git a/a.txt b/a.txt\ndeleted file mode 100644\n" +
		"index 3367afd..0000000\n--- a/a.txt\n+++ /dev/null\n@@ -1 +0,0 @@\n-old\n" +
		"diff --git a/a.txt b/a.txt\nnew file mode 120000\n" +
		"index 0000000..2222222\n--- /dev/null\n+++ b/a.txt\n@@ -0,0 +1 @@\n+target\n\\ No newline at end of file\n"
	if rows, err := compactImages(s.Root, base, typeChange, 32, recipereceipt.NewBudget()); rows != nil || err == nil || !strings.Contains(err.Error(), "unsupported postimage mode") {
		t.Fatalf("coalesced type change: %+v %v", rows, err)
	}
	for _, id := range []string{blob, git("rev-parse", base+"^{tree}"), strings.Repeat("1", len(base))} {
		if rows, err := compactImages(s.Root, id, rgaS3ModifyPatch, 8, recipereceipt.NewBudget()); rows != nil || recipereceipt.CodeOf(err) != recipereceipt.CodeHistoryUnavailable {
			t.Fatalf("invalid base %s: %+v %v", id, rows, err)
		}
	}
	for _, tc := range []struct{ mode, oid, kind string }{
		{"120000", blob, "symlink"}, {"160000", base, "gitlink"},
	} {
		git("update-index", "--add", "--cacheinfo", tc.mode, tc.oid, "a.txt")
		id := git("commit-tree", git("write-tree"), "-m", tc.kind)
		if rows, err := compactImages(s.Root, id, rgaS3ModifyPatch, 8, recipereceipt.NewBudget()); rows != nil || recipereceipt.CodeOf(err) != recipereceipt.CodeProofUnsupported || !strings.Contains(err.Error(), tc.kind) {
			t.Fatalf("%s: %+v %v", tc.kind, rows, err)
		}
	}
	git("update-index", "--force-remove", "a.txt")
	git("update-index", "--add", "--cacheinfo", "100644", blob, "a.txt/nested")
	id := git("commit-tree", git("write-tree"), "-m", "directory")
	if rows, err := compactImages(s.Root, id, rgaS3ModifyPatch, 8, recipereceipt.NewBudget()); rows != nil || err == nil || !strings.Contains(err.Error(), "unsupported base") {
		t.Fatalf("directory: %+v %v", rows, err)
	}
}

func TestCompactImageAdmission(t *testing.T) {
	s, in := rgaS5ReadFixture(t)
	base := in.Observation.Reference.Commit
	limited, err := patchobs.ReconstructOfflineLimited(s.Root, base, rgaS3ModifyPatch, 8, 3)
	if err != nil || len(limited) != 1 || !limited[0].Pre.Available || limited[0].Post.Available {
		t.Fatalf("per-file postimage cap: %+v %v", limited, err)
	}
	acquired := recipereceipt.NewBudget()
	if err := acquired.Charge(recipereceipt.MaxTotalProofBytes - 3); err != nil {
		t.Fatal(err)
	}
	src := compactTestSource(t, s.Root, in)
	var buf bytes.Buffer
	if err := json.Compact(&buf, src.Original); err != nil {
		t.Fatal(err)
	}
	if _, err := proveCompactNoWrite(src, buf.Bytes(), compactTestPin(src, buf.Bytes()), base, acquired); err == nil || recipereceipt.CodeOf(err) != recipereceipt.CodeLimitExceeded || !strings.Contains(err.Error(), "base commit") {
		t.Fatalf("acquisition charge lost: %v", err)
	}
	account := recipereceipt.NewBudget()
	rows, err := compactImages(s.Root, base, rgaS3ModifyPatch, 8, account)
	if err != nil || len(rows) != 1 || !rows[0].Post.Available {
		t.Fatalf("exact budget: %v %+v", err, rows)
	}
	metadata := mustGit(t, s.Root, "cat-file", "-s", base)
	treeSize := mustGit(t, s.Root, "cat-file", "-s", base+"^{tree}")
	var commitBytes, treeBytes int64
	if _, err := fmt.Sscan(metadata+" "+treeSize, &commitBytes, &treeBytes); err != nil || account.Used() != commitBytes+treeBytes+8 {
		t.Fatalf("base metadata and images: charged %d, commit %s tree %s: %v", account.Used(), metadata, treeSize, err)
	}
	for _, short := range []int64{0, 1} {
		shared := recipereceipt.NewBudget()
		if err := shared.Charge(recipereceipt.MaxTotalProofBytes - (commitBytes + treeBytes + 8) + short); err != nil {
			t.Fatal(err)
		}
		got, err := compactImages(s.Root, base, rgaS3ModifyPatch, patchobs.ImageRetentionLimit, shared)
		if short == 0 {
			if err != nil || len(got) != 1 || shared.Used() != recipereceipt.MaxTotalProofBytes {
				t.Fatalf("exact shared allowance: %+v %v", got, err)
			}
		} else if err == nil || got != nil || recipereceipt.CodeOf(err) != recipereceipt.CodeLimitExceeded || !strings.Contains(err.Error(), "shared postimage budget") {
			t.Fatalf("shared postimage overflow: %+v %v", got, err)
		}
	}
	rows, err = compactImages(s.Root, base, rgaS3ModifyPatch, 7, recipereceipt.NewBudget())
	if err == nil || rows != nil || !strings.Contains(err.Error(), "image unavailable") || recipereceipt.CodeOf(err) == recipereceipt.CodeLimitExceeded {
		t.Fatalf("expected postimage refusal: %+v %v", rows, err)
	}
	if _, err := compactImages(s.Root, base, rgaS3ModifyPatch, 3, recipereceipt.NewBudget()); err == nil || !strings.Contains(err.Error(), "preimage budget exceeded") {
		t.Fatalf("oversized preimage: %v", err)
	}
	git := func(args ...string) string { return mustGit(t, s.Root, args...) }
	old := git("rev-parse", base+":a.txt")
	git("update-index", "--add", "--cacheinfo", "100644", old, "b.txt")
	sharedTree := git("write-tree")
	sharedBase := git("commit-tree", sharedTree, "-p", base, "-m", "shared blob")
	pair := rgaS3ModifyPatch + strings.ReplaceAll(strings.ReplaceAll(rgaS3ModifyPatch, "a.txt", "b.txt"), "+new", "+two")
	logical := recipereceipt.NewBudget()
	pairRows, err := compactImages(s.Root, sharedBase, pair, 12, logical)
	if err != nil || len(pairRows) != 2 || !bytes.Equal(pairRows[0].Post.Bytes, []byte("new\n")) || !bytes.Equal(pairRows[1].Post.Bytes, []byte("two\n")) {
		t.Fatalf("shared retention: %+v %v", pairRows, err)
	}
	if _, err := fmt.Sscan(git("cat-file", "-s", sharedBase)+" "+git("cat-file", "-s", sharedTree), &commitBytes, &treeBytes); err != nil || logical.Used() != commitBytes+treeBytes+16 {
		t.Fatalf("logical charges: %d %v", logical.Used(), err)
	}
	git("update-index", "--cacheinfo", "100755", old, "b.txt")
	executable := git("commit-tree", git("write-tree"), "-p", base, "-m", "same blob different mode")
	if got, err := compactImages(s.Root, executable, pair, 12, recipereceipt.NewBudget()); err == nil || got != nil || !strings.Contains(err.Error(), "unsupported base") {
		t.Fatalf("shared mode: %+v %v", got, err)
	}
	const addition = "diff --git a/nested/new b/nested/new\nnew file mode 100644\n--- /dev/null\n+++ b/nested/new\n@@ -0,0 +1 @@\n+new\n"
	if got, err := compactImages(s.Root, base, addition, 4, recipereceipt.NewBudget()); err != nil || len(got) != 1 || got[0].Pre.Present || string(got[0].Post.Bytes) != "new\n" {
		t.Fatalf("nested addition: %+v %v", got, err)
	}
	for _, tc := range []struct{ patch, reason string }{
		{strings.ReplaceAll(addition, "nested/new", "a.txt"), "unsupported base"},
		{strings.ReplaceAll(addition, "nested/new", "a.txt/new"), "not a directory"},
		{strings.ReplaceAll(rgaS3ModifyPatch, "a.txt", "absent.txt"), "unsupported base"},
	} {
		if got, err := compactImages(s.Root, base, tc.patch, 12, recipereceipt.NewBudget()); err == nil || got != nil || !strings.Contains(err.Error(), tc.reason) {
			t.Fatalf("%s: %+v %v", tc.reason, got, err)
		}
	}
	var diff strings.Builder
	for i := 0; i <= int(patchobs.ImageRetentionLimit)/recipereceipt.MaxFileBytes; i++ {
		if err := os.WriteFile(filepath.Join(s.Root, "payload"), bytes.Repeat([]byte{byte('a' + i)}, recipereceipt.MaxFileBytes), 0644); err != nil {
			t.Fatal(err)
		}
		oid := git("hash-object", "-w", "--no-filters", "payload")
		p := fmt.Sprintf("input%d.txt", i)
		git("update-index", "--add", "--cacheinfo", "100644", oid, p)
		diff.WriteString(strings.ReplaceAll(rgaS3ModifyPatch, "a.txt", p))
	}
	large := git("commit-tree", git("write-tree"), "-p", base, "-m", "aggregate preimages")
	if _, err := compactImages(s.Root, large, diff.String(), recipereceipt.MaxTotalProofBytes, recipereceipt.NewBudget()); err == nil || !strings.Contains(err.Error(), "preimage budget exceeded") {
		t.Fatalf("aggregate retention clamp: %v", err)
	}
}

func TestCompactAssignments(t *testing.T) {
	_, in := rgaS5ReadFixture(t)
	recipe := ApplyRecipe{Feature: "s5", Operations: []RecipeOperation{
		{Type: "replace-in-file", Path: "a.txt", Search: "o", Replace: "n"},
		{Type: "replace-in-file", Path: "a.txt", Search: "ld", Replace: "ew"},
	}}
	raw, err := EncodeRecipe(recipe)
	if err != nil {
		t.Fatal(err)
	}
	in.Recipe.Bytes = raw
	fresh, err := BuildRecipeCoverage(in)
	if err != nil {
		t.Fatal(err)
	}
	refusal := &CompactCoverageRefusal{UnclassifiablePaths: 1, UnclassifiableOperations: 2}
	check := func(c RecipeCoverage) error {
		return proveCompactGroups(in.Observation, recipe, c, refusal, &CompactNoWriteProof{})
	}
	if err := check(fresh); err != nil {
		t.Fatalf("valid assignment: %v", err)
	}
	for _, indexes := range [][]int{nil, {0, 2}, {1, 3}, {1, 1}, {2, 1}, {1}} {
		c := fresh
		c.Effects = slices.Clone(c.Effects)
		c.Effects[0].OperationIndexes = indexes
		if err := check(c); err == nil {
			t.Fatalf("accepted indexes %v", indexes)
		}
	}
	fresh.Effects = append(fresh.Effects, fresh.Effects[0])
	if err := check(fresh); err == nil {
		t.Fatal("accepted surplus effect")
	}
}

func TestCompactRevision(t *testing.T) {
	s, in := rgaS5ReadFixture(t)
	src := compactTestSource(t, s.Root, in)
	t.Run("source-budgets", func(t *testing.T) {
		v := src
		raw := make([]byte, recipereceipt.MaxEffectFileBytes+1)
		v.Original = raw[:recipereceipt.MaxEffectFileBytes]
		v.Patch = raw[:recipereceipt.MaxFileBytes]
		if err := chargeCompactInputs(recipereceipt.NewBudget(), v, src.Original); err != nil {
			t.Fatal(err)
		}
		v.Patch = raw[:recipereceipt.MaxFileBytes+1]
		if _, err := AssessCompactRevision(v, src.Original, compactTestPin(v, src.Original)); err == nil || !strings.Contains(err.Error(), "patch must") {
			t.Fatalf("patch cap: %v", err)
		}
		v.Original = raw
		if _, err := ProveCompactNoWrite(v, src.Original, compactTestPin(v, src.Original)); err == nil || !strings.Contains(err.Error(), "historical recipe must") {
			t.Fatalf("source cap: %v", err)
		}
	})
	t.Run("replay-amplification", func(t *testing.T) {
		obs := in.Observation
		before := obs.Effects[0].Bytes.Preimage
		defer func() { obs.Effects[0].Bytes.Preimage = before }()
		obs.Effects[0].Bytes.Preimage = make([]byte, 1<<20)
		r := ApplyRecipe{Feature: "s5"}
		const maxOps = 4 * recipereceipt.MaxTotalProofBytes / (1 << 20)
		for i := 0; i <= maxOps; i++ {
			r.Operations = append(r.Operations, RecipeOperation{Type: "replace-in-file", Path: "a.txt", Search: fmt.Sprintf("%04d", i), Replace: "done"})
		}
		for _, n := range []int{maxOps + 1, maxOps} {
			r.Operations = r.Operations[:n]
			raw, err := EncodeRecipe(r)
			if err != nil {
				t.Fatal(err)
			}
			err = checkCompactWork(obs, raw)
			if n == maxOps && err != nil || n > maxOps && (err == nil || !strings.Contains(err.Error(), "replay work limit")) {
				t.Fatalf("%d operations: %v", n, err)
			}
		}
	})
	var buf bytes.Buffer
	if err := json.Compact(&buf, src.Original); err != nil {
		t.Fatal(err)
	}
	candidate := buf.Bytes()
	pin := compactTestPin(src, candidate)
	result, err := AssessCompactRevision(src, candidate, pin)
	if err != nil || result.Effects != 1 || result.CoverageSHA256 == CoverageSHA256(src.Coverage) || result.CandidateSHA256 != pin.CandidateSHA256 {
		t.Fatalf("assessment: %+v %v", result, err)
	}
	t.Run("oversized-original", func(t *testing.T) {
		padded := in
		padded.Recipe.Bytes = append(bytes.Clone(candidate), bytes.Repeat([]byte(" "), recipereceipt.MaxRecipeBytes+2-len(candidate))...)
		full := compactTestSource(t, s.Root, padded)
		for _, size := range []int{recipereceipt.MaxRecipeBytes, recipereceipt.MaxRecipeBytes + 1} {
			b := padded.Recipe.Bytes[:size]
			got, err := AssessCompactRevision(full, b, compactTestPin(full, b))
			if size == recipereceipt.MaxRecipeBytes {
				if err != nil || got.CoverageSHA256 == CoverageSHA256(full.Coverage) {
					t.Fatalf("at limit: %+v %v", got, err)
				}
			} else if err == nil || !strings.Contains(err.Error(), "1..8388608") {
				t.Fatalf("above limit: %v", err)
			}
		}
	})
	t.Run("ordered-proof", func(t *testing.T) {
		if _, err := ProveCompactNoWrite(src, candidate, pin); err == nil || !strings.Contains(err.Error(), "no ordered replacements") {
			t.Fatalf("fixed writes: %v", err)
		}
		ordered := []byte(`{"feature":"s5","operations":[{"type":"replace-in-file","path":"a.txt","search":"o","replace":"n"},{"type":"replace-in-file","path":"a.txt","search":"ld","replace":"ew"}]}`)
		v := src
		p := compactTestPin(v, ordered)
		_, err := AssessCompactRevision(v, ordered, p)
		var refused *CompactCoverageRefusal
		if !errors.As(err, &refused) || !refused.ExactPostimage || refused.AllAlreadyPresent {
			t.Fatalf("v1: %v", err)
		}
		got, err := ProveCompactNoWrite(v, ordered, p)
		if err != nil || got.Replacements != 2 || got.ReplacementPaths != 1 || got.Assessment.V1CoverageStatus != CoverageIncomplete || got.Assessment.CoverageSHA256 != refused.CoverageSHA256 || got.ProofSHA256 == "" {
			t.Fatalf("proof: %+v %v", got, err)
		}
		if again, err := ProveCompactNoWrite(v, ordered, p); err != nil || again != got {
			t.Fatalf("unstable proof: %+v %v", again, err)
		}
	})
	t.Run("repinned-declaration-drift", func(t *testing.T) {
		v := src
		var status store.FeatureStatus
		if err := json.Unmarshal(v.Status, &status); err != nil {
			t.Fatal(err)
		}
		status.DependsOn = []store.Dependency{{Slug: "unrecorded", Kind: "hard"}}
		v.Status, err = json.Marshal(status)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := AssessCompactRevision(v, candidate, compactTestPin(v, candidate)); err == nil {
			t.Fatal("unrecorded hard dependency accepted")
		}
	})
	checkCompactRefusals(t, src, candidate, pin)
}

func compactTestPin(src CompactRevisionSource, candidate []byte) CompactRevisionPin {
	return CompactRevisionPin{ManifestSHA256: CoverageSHA256(src.Manifest), StatusSHA256: CoverageSHA256(src.Status),
		EventSHA256: CoverageSHA256(src.Event), CandidateSHA256: CoverageSHA256(candidate)}
}

func compactTestSource(t *testing.T, root string, in RecipeCoverageInput) CompactRevisionSource {
	t.Helper()
	snap := rgaS5ReadSnapshot(t, in)
	obs := in.Observation
	var paths []string
	for _, effect := range obs.Effects {
		paths = append(paths, effect.Effect.Path)
	}
	m := store.PatchGenerationsManifest{Version: 1, Feature: obs.Slug}
	if _, err := store.AppendPatchGeneration(&m, store.PatchGeneration{
		Kind: "record", CanonicalPatch: "artifacts/post-apply.patch", PatchSHA256: obs.PatchSHA256,
		RecipeSHA256: CoverageSHA256(snap.Recipe.Bytes), BaseCommit: obs.Reference.Commit,
		Upper: store.GenerationUpper{Kind: "working-tree"}, Capture: store.GenerationCapture{Mode: string(obs.Capture.Mode)},
		TouchedPaths: coverageSortedCopy(paths), GitPatchIDAlgorithm: store.PatchIDAlgorithmStable, Refs: &store.GenerationRefs{},
	}); err != nil {
		t.Fatal(err)
	}
	manifest, err := json.Marshal(m)
	if err != nil {
		t.Fatal(err)
	}
	src := CompactRevisionSource{Root: root, Feature: obs.Slug, BaseCommit: obs.Reference.Commit, Manifest: manifest,
		Patch: snap.Patch.Bytes, Original: snap.Recipe.Bytes, Coverage: snap.Coverage.Bytes, Event: snap.Event.Bytes}
	src.Status, err = json.Marshal(store.FeatureStatus{Slug: obs.Slug, State: store.StateApplied, Apply: store.ApplySummary{HasPatch: true, BaseCommit: obs.Reference.Commit}})
	if err != nil {
		t.Fatal(err)
	}
	return src
}

func TestCompactFragmentProjection(t *testing.T) {
	s, in := rgaS5ReadFixture(t)
	base := in.Observation.Reference.Commit
	const first = "diff --git a/new b/new\nnew file mode 100644\n--- /dev/null\n+++ b/new\n@@ -0,0 +1 @@\n+created\n"
	const last = "diff --git a/tail b/tail\nnew file mode 100644\n--- /dev/null\n+++ b/tail\n@@ -0,0 +1 @@\n+final\n\\ No newline at end of file\n"
	patch := first + rgaS3ModifyPatch + last
	rows, err := compactImages(s.Root, base, patch, 64, recipereceipt.NewBudget())
	if err != nil || len(rows) != 3 {
		t.Fatalf("mixed fragments: %d, %v", len(rows), err)
	}
	start := 0
	for i, fragment := range []string{first, rgaS3ModifyPatch, last} {
		e := rows[i].Effect
		if e.Ordinal != i+1 || e.FragmentStart != start || e.FragmentEnd != start+len(fragment) ||
			e.FragmentSHA256 != CoverageSHA256([]byte(fragment)) || string(rows[i].Post.Bytes) != []string{"created\n", "new\n", "final"}[i] {
			t.Fatalf("fragment %d: %+v", i, rows[i])
		}
		start += len(fragment)
	}
	for _, invalid := range []string{patch + first, strings.Replace(patch, "-old\n", "-wrong\n", 1)} {
		if rows, err := compactImages(s.Root, base, invalid, 64, recipereceipt.NewBudget()); err == nil || rows != nil {
			t.Fatalf("invalid projection: %d, %v", len(rows), err)
		}
	}
}

func TestCompactEmptyCreation(t *testing.T) {
	s, in := rgaS5ReadFixture(t)
	const empty = "diff --git a/empty b/empty\nnew file mode 100644\nindex 0000000..e69de29\n"
	obs := patchobs.Observe(patchobs.Input{RepoRoot: s.Root, Slug: "s5", Producer: patchobs.ProducerRecord,
		Patch: rgaS3ModifyPatch + empty, PatchPresent: true, PreimageRef: "HEAD",
		Capture: patchobs.CaptureDescriptor{Mode: patchobs.CaptureModeWorkingTreeAll}})
	create := rgaS3Write("empty", "", "", true)
	src := compactTestSource(t, s.Root, rgaS3Inputs(t, obs, rgaS3Write("a.txt", "old\n", "new\n", false), create))
	base := in.Observation.Reference.Commit
	rows, err := compactImages(s.Root, base, rgaS3ModifyPatch+empty, 32, recipereceipt.NewBudget())
	if err != nil || len(rows) != 2 || !rows[1].Post.Present || len(rows[1].Post.Bytes) != 0 {
		t.Fatalf("empty reconstruction: %+v %v", rows, err)
	}
	coverage, err := DecodeRecipeCoverage(src.Coverage)
	if err != nil || coverage.CoverageStatus != CoverageIncomplete || len(coverage.Reasons) != 1 || coverage.Reasons[0] != "simulation-mismatch" {
		t.Fatalf("unexpected v1 coverage: %+v %v", coverage, err)
	}
	raw, err := EncodeRecipe(ApplyRecipe{Feature: "s5", Operations: []RecipeOperation{
		{Type: "replace-in-file", Path: "a.txt", Search: "o", Replace: "n"},
		{Type: "replace-in-file", Path: "a.txt", Search: "ld", Replace: "ew"}, create,
	}})
	if err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	if err := json.Compact(&buf, raw); err != nil {
		t.Fatal(err)
	}
	b := buf.Bytes()
	pin := compactTestPin(src, b)
	check := func(p CompactNoWriteProof, err error) {
		t.Helper()
		if err == nil || !strings.Contains(err.Error(), "stale, incomplete or divergent capture") || p != (CompactNoWriteProof{}) {
			t.Fatalf("empty addition: %+v %v", p, err)
		}
	}
	check(ProveCompactNoWrite(src, b, pin))
	id := commitCompactFixture(t, s.Root, src, in.Observation.Reference.Commit)
	check(ProveCommittedCompact(s.Root, id, src.Feature, in.Observation.Reference.Commit, b, pin))
}

func TestCompactMixedEffects(t *testing.T) {
	s := setupVerifyFeature(t, "s5")
	paths := []string{"z.txt", "a.txt", "m.txt"}
	write := func(body string) {
		for _, p := range paths {
			if err := os.WriteFile(filepath.Join(s.Root, p), []byte(body), 0644); err != nil {
				t.Fatal(err)
			}
		}
	}
	write("old\n")
	mustGit(t, s.Root, "add", "z.txt", "a.txt", "m.txt")
	mustGit(t, s.Root, "commit", "-qm", "reference")
	write("new\n")
	var diff strings.Builder
	var ops []RecipeOperation
	for _, p := range paths {
		diff.WriteString(mustGit(t, s.Root, "diff", "--", p) + "\n")
		ops = append(ops, rgaS3Write(p, "old\n", "new\n", false))
	}
	obs := patchobs.Observe(patchobs.Input{RepoRoot: s.Root, Slug: "s5", Producer: patchobs.ProducerRecord,
		Patch: diff.String(), PatchPresent: true, PreimageRef: "HEAD", Capture: patchobs.CaptureDescriptor{Mode: patchobs.CaptureModeWorkingTreeAll}})
	src := compactTestSource(t, s.Root, rgaS3Inputs(t, obs, ops...))
	raw, err := EncodeRecipe(ApplyRecipe{Feature: "s5", Operations: []RecipeOperation{
		{Type: "replace-in-file", Path: "m.txt", Search: "o", Replace: "n"},
		ops[0],
		{Type: "replace-in-file", Path: "a.txt", Search: "old", Replace: "new"},
		{Type: "replace-in-file", Path: "m.txt", Search: "ld", Replace: "ew"},
	}})
	if err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	if err := json.Compact(&buf, raw); err != nil {
		t.Fatal(err)
	}
	b := buf.Bytes()
	got, err := ProveCompactNoWrite(src, b, compactTestPin(src, b))
	if err != nil || got.Assessment.Effects != 3 || got.Replacements != 3 || got.ReplacementPaths != 2 || got.Assessment.V1CoverageStatus != CoverageIncomplete {
		t.Fatalf("mixed proof: %+v %v", got, err)
	}
	dir := filepath.Join(s.Root, ".tpatch", "features", src.Feature)
	if err := os.MkdirAll(filepath.Join(dir, "artifacts"), 0755); err != nil {
		t.Fatal(err)
	}
	for name, data := range map[string][]byte{
		"status.json": src.Status, "artifacts/post-apply.patch": src.Patch,
		"artifacts/patch-generations.json": src.Manifest, "artifacts/apply-recipe.json": src.Original,
		"artifacts/recipe-coverage.json": src.Coverage, "artifacts/recipe-capture-event.json": src.Event,
	} {
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, data, 0644); err != nil {
			t.Fatal(err)
		}
		mustGit(t, s.Root, "add", "-f", "--", path)
	}
	mustGit(t, s.Root, "commit", "-qm", "mixed evidence")
	commit := mustGit(t, s.Root, "rev-parse", "HEAD")
	pin := compactTestPin(src, b)
	proof, err := ProveCommittedCompact(s.Root, commit, src.Feature, src.BaseCommit, b, pin)
	if err != nil {
		t.Fatal(err)
	}
	images, err := BuildCommittedCompactImages(s.Root, commit, src.Feature, src.BaseCommit, b, pin, proof.ProofSHA256)
	if err != nil || len(images.Rows) != 3 {
		t.Fatalf("mixed images: %+v %v", images, err)
	}
	want := [][]int{{2}, {3}, {1, 4}}
	for i, row := range images.Rows {
		if row.Path != paths[i] || !slices.Equal(row.OperationIndexes, want[i]) || row.OrderedReplacement != (i != 0) ||
			row.OldMode != "100644" || row.NewMode != "100644" ||
			row.PreimageSHA256 != CoverageSHA256([]byte("old\n")) || row.PostimageSHA256 != CoverageSHA256([]byte("new\n")) {
			t.Fatalf("mixed row %d: %+v", i, row)
		}
	}
	mustGit(t, s.Root, "add", "--", "z.txt", "a.txt", "m.txt")
	tree := mustGit(t, s.Root, "write-tree")
	target := mustGit(t, s.Root, "commit-tree", tree, "-p", commit, "-m", "exact target")
	other := mustGit(t, s.Root, "commit-tree", tree, "-p", commit, "-m", "same images")
	withBudget := func(precharge int64) (CompactTargetMatch, int64, error) {
		t.Helper()
		budget, err := recipereceipt.NewEffectBudget(recipereceipt.MaxEffectFileBytes)
		if err != nil {
			t.Fatal(err)
		}
		if err := budget.Charge(precharge); err != nil {
			t.Fatal(err)
		}
		match, err := compareCompactTarget(s.Root, commit, src.Feature, src.BaseCommit, target, b, pin, proof.ProofSHA256, images.ImageCoverageSHA256, budget)
		return match, budget.Used(), err
	}
	objectBytes := func(spec string) int64 {
		t.Helper()
		var size int64
		if _, err := fmt.Sscan(mustGit(t, s.Root, "cat-file", "-s", spec), &size); err != nil {
			t.Fatal(err)
		}
		return size
	}
	// Source parent validation and namespace acquisition each read the commit.
	sourceBytes := 2*objectBytes(commit) + objectBytes(commit+"^{tree}")
	featureDir := commit + ":.tpatch/features/" + src.Feature
	for _, spec := range []string{commit + ":.tpatch", commit + ":.tpatch/features", featureDir, featureDir + "/artifacts"} {
		sourceBytes += objectBytes(spec)
	}
	sourceBytes += int64(len(b) + len(src.Status) + len(src.Manifest) + len(src.Event) + len(src.Coverage) + len(src.Patch) + len(src.Original))
	// Each flat path contributes a logical preimage, postimage and target blob.
	baseBytes := objectBytes(src.BaseCommit) + objectBytes(src.BaseCommit+"^{tree}")
	targetBytes := objectBytes(target) + objectBytes(tree)
	expected := sourceBytes + baseBytes + targetBytes + int64(len(paths)*(len("old\n")+2*len("new\n")))
	exact, used, err := withBudget(0)
	if err != nil || exact.Target != target || used != expected {
		t.Fatalf("budget baseline: %+v charged %d want %d: %v", exact, used, expected, err)
	}
	left := recipereceipt.MaxTotalProofBytes - expected
	if match, charged, err := withBudget(left); err != nil || match != exact || charged != recipereceipt.MaxTotalProofBytes {
		t.Fatalf("exact allowance: %+v %d %v", match, charged, err)
	}
	if match, _, err := withBudget(left + 1); err == nil || recipereceipt.CodeOf(err) != recipereceipt.CodeLimitExceeded || !strings.Contains(err.Error(), "compact target:") || match != (CompactTargetMatch{}) {
		t.Fatalf("aggregate allowance: %+v %v", match, err)
	}
	compare := func(id, digest string) (CompactTargetMatch, error) {
		return CompareCompactTarget(s.Root, commit, src.Feature, src.BaseCommit, id, b, pin, proof.ProofSHA256, digest)
	}
	sameSourceTree := mustGit(t, s.Root, "rev-parse", commit+"^{tree}")
	reselected := mustGit(t, s.Root, "commit-tree", sameSourceTree, "-p", commit, "-m", "identical evidence, new source")
	reproof, err := ProveCommittedCompact(s.Root, reselected, src.Feature, src.BaseCommit, b, pin)
	if err != nil || reproof.ProofSHA256 == proof.ProofSHA256 {
		t.Fatalf("reselected source proof: %+v %v", reproof, err)
	}
	for _, tc := range []struct{ source, digest, reason string }{
		{commit, reproof.ProofSHA256, "image coverage selection mismatch"},
		{reselected, proof.ProofSHA256, "image coverage selection mismatch"},
		{reselected, reproof.ProofSHA256, "compact target: image selection mismatch"},
	} {
		match, err := CompareCompactTarget(s.Root, tc.source, src.Feature, src.BaseCommit, target, b, pin, tc.digest, images.ImageCoverageSHA256)
		if err == nil || !strings.Contains(err.Error(), tc.reason) || match != (CompactTargetMatch{}) {
			t.Fatalf("reused selection %s: %+v %v", tc.reason, match, err)
		}
	}
	reimages, err := BuildCommittedCompactImages(s.Root, reselected, src.Feature, src.BaseCommit, b, pin, reproof.ProofSHA256)
	if err != nil || reimages.ImageCoverageSHA256 == images.ImageCoverageSHA256 {
		t.Fatalf("reselected image coverage: %v", err)
	}
	if match, err := CompareCompactTarget(s.Root, reselected, src.Feature, src.BaseCommit, target, b, pin, reproof.ProofSHA256, reimages.ImageCoverageSHA256); err != nil || match.Target != target || match.ImageCoverageSHA256 != reimages.ImageCoverageSHA256 {
		t.Fatalf("fresh source selection: %+v %v", match, err)
	}
	mustGit(t, s.Root, "update-index", "--chmod=+x", "m.txt")
	mode := mustGit(t, s.Root, "commit-tree", mustGit(t, s.Root, "write-tree"), "-p", target, "-m", "changed mode")
	snapshot := func() string {
		return mustGit(t, s.Root, "commit-tree", mustGit(t, s.Root, "write-tree"), "-p", target, "-m", "target variant")
	}
	indexEntry := func(mode, oid, path string) string {
		mustGit(t, s.Root, "update-index", "--add", "--cacheinfo", mode, oid, path)
		return snapshot()
	}
	oldBlob := mustGit(t, s.Root, "rev-parse", commit+":m.txt")
	newBlob := mustGit(t, s.Root, "rev-parse", target+":m.txt")
	if err := os.WriteFile(filepath.Join(s.Root, "oversized-target"), bytes.Repeat([]byte{'x'}, recipereceipt.MaxFileBytes+1), 0600); err != nil {
		t.Fatal(err)
	}
	largeBlob := mustGit(t, s.Root, "hash-object", "-w", "--no-filters", "oversized-target")
	oversized := indexEntry("100644", largeBlob, "m.txt")
	if match, err := compare(oversized, images.ImageCoverageSHA256); recipereceipt.CodeOf(err) != recipereceipt.CodeLimitExceeded || !strings.Contains(err.Error(), `compact target: "m.txt"`) || match != (CompactTargetMatch{}) {
		t.Fatalf("oversized target: %+v %v", match, err)
	}
	drift := indexEntry("100644", oldBlob, "m.txt")
	link := indexEntry("120000", newBlob, "m.txt")
	gitlink := indexEntry("160000", target, "m.txt")
	mustGit(t, s.Root, "update-index", "--force-remove", "m.txt")
	missing := snapshot()
	directory := indexEntry("100644", newBlob, "m.txt/child")
	mustGit(t, s.Root, "read-tree", tree)
	unrelated := indexEntry("100644", oldBlob, "unrelated.txt")
	if match, err := compare(unrelated, images.ImageCoverageSHA256); err != nil || match.Target != unrelated || match.Tree == tree || match.Effects != 3 {
		t.Fatalf("unrelated target change: %+v %v", match, err)
	}
	for _, id := range []string{target, other} {
		match, err := compare(id, images.ImageCoverageSHA256)
		if err != nil || match != (CompactTargetMatch{Target: id, Tree: tree, ImageCoverageSHA256: images.ImageCoverageSHA256, Effects: 3}) {
			t.Fatalf("target match: %+v %v", match, err)
		}
	}
	for _, tc := range []struct{ id, digest, reason string }{
		{commit, images.ImageCoverageSHA256, "postimage mismatch"},
		{mode, images.ImageCoverageSHA256, "postimage mismatch"},
		{drift, images.ImageCoverageSHA256, `postimage mismatch for "m.txt"`},
		{link, images.ImageCoverageSHA256, "m.txt is a symlink"},
		{gitlink, images.ImageCoverageSHA256, "m.txt is a gitlink"},
		{missing, images.ImageCoverageSHA256, "postimage mismatch"},
		{directory, images.ImageCoverageSHA256, "postimage mismatch"},
		{target, proof.ProofSHA256, "image selection mismatch"},
		{target[:10], images.ImageCoverageSHA256, "full OID"},
		{tree, images.ImageCoverageSHA256, "not a commit"},
		{newBlob, images.ImageCoverageSHA256, "not a commit"},
	} {
		if match, err := compare(tc.id, tc.digest); err == nil || !strings.Contains(err.Error(), tc.reason) || match != (CompactTargetMatch{}) {
			t.Fatalf("%s: %+v %v", tc.reason, match, err)
		} else if (tc.id == link || tc.id == gitlink) && recipereceipt.CodeOf(err) != recipereceipt.CodeProofUnsupported {
			t.Fatalf("lost typed refusal: %v", err)
		}
	}
	for _, prefix := range []string{
		`"STATE":"unapplied",`, `"APPLY":{"has_patch":false},`,
		`"depends_on":[{"slug":"parent","kind":"hard","KIND":"soft"}],`,
	} {
		bad := src
		bad.Status = bytes.Replace(src.Status, []byte("{"), []byte("{"+prefix), 1)
		if got, err := ProveCompactNoWrite(bad, b, compactTestPin(bad, b)); err == nil || !strings.Contains(err.Error(), "ambiguous status field") || got != (CompactNoWriteProof{}) {
			t.Fatalf("repinned %s: %+v %v", prefix, got, err)
		}
	}
	badApply := src
	badApply.Status = bytes.Replace(src.Status, []byte(`"has_patch":`), []byte(`"HAS_PATCH":false,"has_patch":`), 1)
	if got, err := ProveCompactNoWrite(badApply, b, compactTestPin(badApply, b)); err == nil || !strings.Contains(err.Error(), "ambiguous status field") || got != (CompactNoWriteProof{}) {
		t.Fatalf("repinned apply: %+v %v", got, err)
	}
	alias := src
	alias.Manifest = bytes.Replace(src.Manifest, []byte(`"current_generation"`), []byte(`"current_generation":2,"CURRENT_GENERATION"`), 1)
	if result, err := ProveCompactNoWrite(alias, b, compactTestPin(alias, b)); err == nil || recipereceipt.CodeOf(err) != recipereceipt.CodeSubjectAmbiguous || result != (CompactNoWriteProof{}) {
		t.Fatalf("repinned manifest alias: %+v %v", result, err)
	}
	m, err := store.DecodePatchGenerations(src.Feature, src.Manifest)
	if err != nil {
		t.Fatal(err)
	}
	next := m.Generations[0]
	next.Generation, next.GenerationID, next.PatchSHA256 = 0, "", CoverageSHA256([]byte("different patch"))
	if _, err := store.AppendPatchGeneration(&m, next); err != nil {
		t.Fatal(err)
	}
	src.Manifest, err = json.Marshal(m)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := ProveCompactNoWrite(src, b, compactTestPin(src, b)); err == nil || !strings.Contains(err.Error(), "generation, base, patch or original recipe drift") {
		t.Fatalf("repinned stale generation: %v", err)
	}
}

func checkCompactRefusals(t *testing.T, src CompactRevisionSource, candidate []byte, pin CompactRevisionPin) {
	t.Helper()
	for _, tc := range []struct {
		name     string
		mutate   func(*CompactRevisionSource)
		proposal []byte
		repin    bool
	}{
		{"base", func(v *CompactRevisionSource) { v.BaseCommit = strings.Repeat("0", 40) }, nil, false},
		{"patch", func(v *CompactRevisionSource) { v.Patch = bytes.TrimSpace(v.Patch) }, nil, false},
		{"original", func(v *CompactRevisionSource) { v.Original = bytes.Repeat([]byte("x"), len(v.Original)) }, nil, false},
		{"manifest", func(v *CompactRevisionSource) { v.Manifest = append(bytes.Clone(v.Manifest), ' ') }, nil, false},
		{"event", func(v *CompactRevisionSource) { v.Event = append(bytes.Clone(v.Event), ' ') }, nil, false},
		{"old-coverage-edited", func(v *CompactRevisionSource) { v.Coverage = append(bytes.Clone(v.Coverage), ' ') }, nil, false},
		{"stale", func(v *CompactRevisionSource) { v.Stale = true }, nil, false},
		{"status", func(v *CompactRevisionSource) { v.Status = append(bytes.Clone(v.Status), ' ') }, nil, false},
		{"candidate-reused", nil, append(bytes.Clone(candidate), ' '), false},
		{"wrong-effect", nil, bytes.Replace(candidate, []byte("new"), []byte("bad"), 1), true},
		{"wrong-owner", nil, bytes.Replace(candidate, []byte("s5"), []byte("s6"), 1), true},
		{"no-revision", nil, src.Original, true},
		{"invalid", nil, []byte(`{}`), true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			v, p, b := src, pin, candidate
			if tc.mutate != nil {
				tc.mutate(&v)
			}
			if tc.proposal != nil {
				b = tc.proposal
			}
			if tc.repin {
				p.CandidateSHA256 = CoverageSHA256(b)
			}
			if got, err := AssessCompactRevision(v, b, p); err == nil || got != (CompactRevisionDiagnostic{}) {
				t.Fatalf("unsafe result: %+v %v", got, err)
			}
			if got, err := ProveCompactNoWrite(v, b, p); err == nil || got != (CompactNoWriteProof{}) {
				t.Fatalf("unsafe no-write proof: %+v %v", got, err)
			}
		})
	}
}

func TestCompactOrderedGroup(t *testing.T) {
	for _, tc := range []struct {
		name, pre, post, a, b, c, d string
		ok                          bool
	}{
		{"exact", "a b", "x y", "a", "x", "b", "y", true},
		{"retained-search", "a b", "ax y", "a", "ax", "b", "y", false},
		{"overlapping-search", "aaa b", "xa y", "aa", "x", "b", "y", false},
		{"overlapping-result", "ax b", "xxx y", "a", "xx", "b", "y", false},
		{"lost-intermediate", "a", "y", "a", "x", "x", "y", false},
		{"ambiguous-inverse", "a x", "x y", "a", "x", "x x", "x y", false},
		{"drift", "a b", "x y!", "a", "x", "b", "y", false},
		{"reintroduced", "a b", "x a", "a", "x", "b", "a", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := ApplyRecipe{Operations: []RecipeOperation{{Type: "replace-in-file", Search: tc.a, Replace: tc.b}, {Type: "replace-in-file", Search: tc.c, Replace: tc.d}}}
			if err := proveOrderedGroup(tc.pre, tc.post, r, []int{1, 2}); (err == nil) != tc.ok {
				t.Fatalf("unexpected result: %v", err)
			}
		})
	}
}
