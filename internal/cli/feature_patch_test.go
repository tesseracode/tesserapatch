package cli

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tesseracode/tesserapatch/internal/store"
	"github.com/tesseracode/tesserapatch/internal/workflow"
)

func TestFeaturePatchRefreshAndFixupWriteAmendGenerations(t *testing.T) {
	tmpDir, baseSha, _, tip := setupRecordRangeFixture(t)
	runCmd("init", "--path", tmpDir)
	runCmd("add", "--path", tmpDir, "Patch amend")
	slug := "patch-amend"
	if _, stderr, code := recordSameContent(t, tmpDir, slug, baseSha); code != 0 {
		t.Fatalf("first record failed: %s", stderr)
	}
	first := loadPatchGenerationsForTest(t, tmpDir, slug).Generations[0]
	s, err := store.Open(tmpDir)
	if err != nil {
		t.Fatal(err)
	}
	// Verify the forward patch against its actual preimage, then return
	// to the recorded tip for the refresh/fixup sequence.
	(&gh8Fixture{t: t, Dir: tmpDir, Slug: slug}).writeIntent()
	switchTo := func(commit string) {
		t.Helper()
		cmd := exec.Command("git", "switch", "--detach", commit)
		cmd.Dir = tmpDir
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("switch: %v: %s", err, out)
		}
	}
	switchTo(baseSha)
	if r, err := workflow.RunVerify(s, slug, workflow.VerifyOptions{}); err != nil || r == nil || r.ExitCode != 0 {
		t.Fatalf("native verify: %v %+v", err, r)
	}
	switchTo(tip)
	st, err := s.LoadFeatureStatus(slug)
	if err != nil || workflow.DeriveFreshnessLabel(s, st) != store.LabelVerifiedFresh {
		t.Fatalf("expected fresh before refresh: %v %+v", err, st.Verify)
	}

	if err := os.WriteFile(filepath.Join(tmpDir, "src", "a.txt"), []byte("a refresh\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, stderr, code := runCmdWithError("feature", "patch", "refresh", "--path", tmpDir, slug, "--reason", "complete case"); code != 0 {
		t.Fatalf("feature patch refresh failed: %s", stderr)
	}
	m := loadPatchGenerationsForTest(t, tmpDir, slug)
	if len(m.Generations) != 2 || m.Generations[1].Kind != store.PatchGenerationKindAmendRefresh || m.Generations[1].Reason != "complete case" {
		t.Fatalf("refresh generation mismatch: %+v", m.Generations)
	}
	if m.Generations[0].GenerationID != first.GenerationID || m.Generations[0].CanonicalPatch != "" || m.Generations[1].CanonicalPatch != "artifacts/post-apply.patch" {
		t.Fatalf("canonical generation history mismatch: %+v", m.Generations)
	}
	st, err = s.LoadFeatureStatus(slug)
	if err != nil {
		t.Fatal(err)
	}
	if got := workflow.DeriveFreshnessLabel(s, st); got != store.LabelVerifiedStale {
		t.Fatalf("patch-content amend should stale verify by patch/recipe hash input, got %q", got)
	}

	if err := os.WriteFile(filepath.Join(tmpDir, "src", "a.txt"), []byte("a fixup\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	previouslyCurrent := m.Generations[1].GenerationID
	if _, stderr, code := runCmdWithError("feature", "patch", "fixup", "--path", tmpDir, slug, "--reason", "cover empty response"); code != 0 {
		t.Fatalf("feature patch fixup failed: %s", stderr)
	}
	m = loadPatchGenerationsForTest(t, tmpDir, slug)
	if len(m.Generations) != 3 {
		t.Fatalf("expected three generations: %+v", m)
	}
	fixup := m.Generations[2]
	if fixup.Kind != store.PatchGenerationKindAmendFixup || fixup.Reason != "cover empty response" || fixup.FixupOfGeneration != previouslyCurrent {
		t.Fatalf("fixup generation mismatch: %+v", fixup)
	}
}

func TestFeaturePatchFixupRequiresReasonBeforeCapture(t *testing.T) {
	tmpDir, baseSha, _, _ := setupRecordRangeFixture(t)
	runCmd("init", "--path", tmpDir)
	runCmd("add", "--path", tmpDir, "Fixup validation")
	slug := "fixup-validation"
	if _, stderr, code := recordSameContent(t, tmpDir, slug, baseSha); code != 0 {
		t.Fatalf("first record failed: %s", stderr)
	}
	before := loadPatchGenerationsForTest(t, tmpDir, slug)
	if err := os.WriteFile(filepath.Join(tmpDir, "src", "a.txt"), []byte("a fixup\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	_, stderr, code := runCmdWithError("feature", "patch", "fixup", "--path", tmpDir, slug)
	if code == 0 || !strings.Contains(stderr, "requires --reason") {
		t.Fatalf("expected missing reason refusal, code=%d stderr=%q", code, stderr)
	}
	after := loadPatchGenerationsForTest(t, tmpDir, slug)
	if len(after.Generations) != len(before.Generations) {
		t.Fatalf("fixup refusal must not append generations: before=%+v after=%+v", before, after)
	}
}

func TestFeaturePatchFixupRejectsTargetFlag(t *testing.T) {
	tmpDir, baseSha, _, _ := setupRecordRangeFixture(t)
	runCmd("init", "--path", tmpDir)
	runCmd("add", "--path", tmpDir, "Fixup target removed")
	slug := "fixup-target-removed"
	if _, stderr, code := recordSameContent(t, tmpDir, slug, baseSha); code != 0 {
		t.Fatalf("first record failed: %s", stderr)
	}
	before := loadPatchGenerationsForTest(t, tmpDir, slug)
	if err := os.WriteFile(filepath.Join(tmpDir, "src", "a.txt"), []byte("a fixup\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	_, stderr, code := runCmdWithError("feature", "patch", "fixup", "--path", tmpDir, slug, "--target", before.Generations[0].GenerationID, "--reason", "why")
	if code == 0 || !strings.Contains(stderr, "unknown flag: --target") {
		t.Fatalf("expected unknown --target refusal, code=%d stderr=%q", code, stderr)
	}
	after := loadPatchGenerationsForTest(t, tmpDir, slug)
	if len(after.Generations) != len(before.Generations) {
		t.Fatalf("unknown flag refusal must not append generations: before=%+v after=%+v", before, after)
	}
}

func TestFeaturePatchFixupRefusesWithoutPriorGenerations(t *testing.T) {
	tmpDir, _, _, _ := setupRecordRangeFixture(t)
	runCmd("init", "--path", tmpDir)
	runCmd("add", "--path", tmpDir, "Empty fixup")
	slug := "empty-fixup"
	if err := os.WriteFile(filepath.Join(tmpDir, "src", "a.txt"), []byte("a fixup\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	_, stderr, code := runCmdWithError("feature", "patch", "fixup", "--path", tmpDir, slug, "--reason", "why")
	if code == 0 || !strings.Contains(stderr, "no prior generations to fix up; record first") {
		t.Fatalf("expected no-prior-generations refusal, code=%d stderr=%q", code, stderr)
	}
	s, err := store.Open(tmpDir)
	if err != nil {
		t.Fatal(err)
	}
	after, err := store.LoadPatchGenerations(s, slug)
	if err != nil {
		t.Fatal(err)
	}
	if len(after.Generations) != 0 {
		t.Fatalf("no-prior-generations refusal must not append generations: %+v", after)
	}
}

func TestFeaturePatchRefreshNoByteChangeSkips(t *testing.T) {
	tmpDir, baseSha, _, _ := setupRecordRangeFixture(t)
	runCmd("init", "--path", tmpDir)
	// Wave γ: `tpatch init` writes `.gitignore` per PRD-active-feature-session
	// §4 D6 mandate 1. This test asserts a byte-identical refresh is a no-op,
	// which requires the working tree be clean relative to HEAD. Commit the
	// gitignore addition so a subsequent working-tree capture returns empty
	// bytes and the "refresh skipped" branch fires.
	for _, args := range [][]string{
		{"git", "add", ".gitignore"},
		{"git", "-c", "commit.gpgsign=false", "commit", "-q", "-m", "chore: gitignore"},
	} {
		c := exec.Command(args[0], args[1:]...)
		c.Dir = tmpDir
		if out, err := c.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %s: %v", args, out, err)
		}
	}
	runCmd("add", "--path", tmpDir, "No byte refresh")
	slug := "no-byte-refresh"
	if _, stderr, code := runCmdWithError("record", "--path", tmpDir, slug, "--from", baseSha, "--to", "HEAD", "--lenient"); code != 0 {
		t.Fatalf("first record failed: %s", stderr)
	}
	before := loadPatchGenerationsForTest(t, tmpDir, slug)
	_, stderr, code := runCmdWithError("feature", "patch", "refresh", "--path", tmpDir, slug)
	if code != 0 || !strings.Contains(stderr, "refresh skipped") {
		t.Fatalf("expected no-op refresh success, code=%d stderr=%q", code, stderr)
	}
	after := loadPatchGenerationsForTest(t, tmpDir, slug)
	if len(after.Generations) != len(before.Generations) {
		t.Fatalf("no-byte refresh appended: before=%+v after=%+v", before, after)
	}
}

func TestStatusJSONSurfacesParentGenerationStale(t *testing.T) {
	tmpDir, baseSha, shaA, _ := setupRecordRangeFixture(t)
	runCmd("init", "--path", tmpDir)
	runCmd("add", "--path", tmpDir, "Parent")
	if _, stderr, code := runCmdWithError("record", "--path", tmpDir, "parent", "--from", baseSha, "--to", shaA, "--lenient"); code != 0 {
		t.Fatalf("parent record failed: %s", stderr)
	}
	runCmd("add", "--path", tmpDir, "Child")
	s, err := store.Open(tmpDir)
	if err != nil {
		t.Fatal(err)
	}
	child, err := s.LoadFeatureStatus("child")
	if err != nil {
		t.Fatal(err)
	}
	child.DependsOn = []store.Dependency{{Slug: "parent", Kind: store.DependencyKindSoft}}
	if err := s.SaveFeatureStatus(child); err != nil {
		t.Fatal(err)
	}
	if _, stderr, code := runCmdWithError("record", "--path", tmpDir, "child", "--from", baseSha, "--lenient", "--files", "noise.txt"); code != 0 {
		t.Fatalf("child record failed: %s", stderr)
	}
	if err := os.WriteFile(filepath.Join(tmpDir, "src", "a.txt"), []byte("parent refresh\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, stderr, code := runCmdWithError("feature", "patch", "refresh", "--path", tmpDir, "parent"); code != 0 {
		t.Fatalf("parent refresh failed: %s", stderr)
	}
	stdout, stderr, code := runCmdWithError("status", "--path", tmpDir, "--json")
	if code != 0 {
		t.Fatalf("status --json failed: %s", stderr)
	}
	var payload struct {
		Features []struct {
			Slug                  string                 `json:"slug"`
			ParentGenerationStale bool                   `json:"parent_generation_stale"`
			RenderedLabels        []store.ReconcileLabel `json:"labels_rendered"`
		} `json:"features"`
	}
	if err := json.Unmarshal([]byte(stdout), &payload); err != nil {
		t.Fatalf("status json parse: %v\n%s", err, stdout)
	}
	for _, f := range payload.Features {
		if f.Slug != "child" {
			continue
		}
		if !f.ParentGenerationStale {
			t.Fatalf("child missing parent_generation_stale: %+v", f)
		}
		for _, label := range f.RenderedLabels {
			if label == store.LabelParentGenerationStale {
				return
			}
		}
		t.Fatalf("child missing rendered parent-generation-stale label: %+v", f)
	}
	t.Fatalf("child not found in status payload: %+v", payload.Features)
}
