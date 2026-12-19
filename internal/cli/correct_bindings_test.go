//go:build (darwin && !ios) || (linux && !android)

package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tesseracode/tesserapatch/internal/bindingcorrect"
	"github.com/tesseracode/tesserapatch/internal/store"
)

func TestCorrectBindingsCitedParent(t *testing.T) {
	dir, root := cbFixture(t)
	plan := cbPreviewPlan(t, dir, root)
	out, stderr, code := runCmdExit("feature", "patch", "correct-bindings", "demo", "--path", root, "--json", "--accept", plan)
	if code != 0 {
		t.Fatalf("parent: %s %s", stderr, out)
	}
	id, _ := raJSON(t, out)["receipt_id"].(string)
	if !strings.HasPrefix(id, "ir_") || len(id) != 67 {
		t.Fatal(id)
	}

	base := strings.TrimSpace(cbGitOut(t, root, nil, "rev-parse", "HEAD"))
	const src = "src/child.txt"
	if err := os.WriteFile(filepath.Join(root, src), []byte("child\n"), 0644); err != nil {
		t.Fatal(err)
	}
	raGit(t, root, "add", "--", src)
	patch := cbGitOut(t, root, nil, "diff", "--cached", "--binary", "--full-index", "--no-ext-diff", "--no-textconv")
	recipe := `{"feature":"child","operations":[{"type":"write-file","path":"src/child.txt","content":"child\n"}]}`
	art := filepath.Join(root, ".tpatch/features/child/artifacts")
	if err := os.MkdirAll(art, 0755); err != nil {
		t.Fatal(err)
	}
	write := func(name, data string) {
		if err := os.WriteFile(filepath.Join(art, name), []byte(data), 0644); err != nil {
			t.Fatal(err)
		}
	}
	write("post-apply.patch", patch)
	write("apply-recipe.json", recipe)
	gen := store.PatchGeneration{Generation: 1, Kind: "record", BaseCommit: base, PatchSHA256: cbSHA(patch), RecipeSHA256: cbSHA(recipe),
		GitPatchID: strings.Fields(cbGitOut(t, root, []byte(patch), "patch-id", "--stable"))[0], GitPatchIDAlgorithm: store.PatchIDAlgorithmStable,
		CanonicalPatch: "artifacts/post-apply.patch", Upper: store.GenerationUpper{Kind: "working-tree"},
		Capture:      store.GenerationCapture{Mode: "pathspec", Pathspecs: []string{src}, ClaimIDs: []string{}},
		TouchedPaths: []string{src}, Dependencies: []store.GenerationDependency{}, Refs: &store.GenerationRefs{}}
	gen.GenerationID = store.ComputeGenerationID("child", 1, gen.PatchSHA256, gen.RecipeSHA256, base, gen.Upper, gen.Capture)
	writeJSON := func(name string, v any) {
		b, err := json.Marshal(v)
		if err != nil {
			t.Fatal(err)
		}
		write(name, string(b))
	}
	writeJSON("patch-generations.json", store.PatchGenerationsManifest{Version: store.PatchGenerationsManifestVersion, Feature: "child", CurrentGeneration: 1, Generations: []store.PatchGeneration{gen}})
	writeJSON("../status.json", store.FeatureStatus{ID: "child", Slug: "child", Title: "child", State: store.StateApplied, DependsOn: []store.Dependency{{Slug: "demo", Kind: store.DependencyKindHard}}})
	raGit(t, root, "commit", "-q", "-m", "land child\n\nTpatch-Feature: child\nTpatch-Patch-SHA: "+gen.PatchSHA256+"\nTpatch-Recipe-SHA: "+gen.RecipeSHA256+"\nTpatch-Base-Commit: "+base)
	args := []string{"feature", "patch", "correct-bindings", "child", "--path", root}
	out, stderr, code = cbRun(t, dir, append(args, "--json")...)
	var r bindingcorrect.Report
	if code != 0 || json.Unmarshal([]byte(out), &r) != nil || r.ProposedBindings == nil || len(r.ProposedBindings.Parents) != 1 || r.ProposedBindings.Parents[0].Receipt != id {
		t.Fatalf("JSON: %s %s", stderr, out)
	}
	out, stderr, code = cbRun(t, dir, args...)
	if code != 0 || !strings.Contains(out, "parent receipt: "+id) {
		t.Fatalf("human: %s %s", stderr, out)
	}
	out, stderr, code = runCmdExit(append(args, "--json", "--accept", r.PlanID)...)
	var accepted bindingcorrect.Report
	if code != 0 || json.Unmarshal([]byte(out), &accepted) != nil || accepted.Result != bindingcorrect.ResultAccepted ||
		accepted.ReceiptID != r.ReceiptID || accepted.ProposedBindings == nil || len(accepted.ProposedBindings.Parents) != 1 ||
		accepted.ProposedBindings.Parents[0].Receipt != id {
		t.Fatalf("child acceptance: %s %s", stderr, out)
	}
}
