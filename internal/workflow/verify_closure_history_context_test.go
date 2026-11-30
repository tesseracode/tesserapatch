package workflow

// A5-T28: X's recorded patch applies to its landing parent P only with
// reduced context. Step 6 applies with full context, so the commit is
// unexplained; the control with exact context explains.

import (
	"fmt"
	"os/exec"
	"strings"
	"testing"

	"github.com/tesseracode/tesserapatch/internal/store"
)

func a5HashBlob(t *testing.T, root, content string) string {
	t.Helper()
	cmd := exec.Command("git", "hash-object", "--stdin")
	cmd.Dir = root
	cmd.Stdin = strings.NewReader(content)
	out, err := cmd.Output()
	if err != nil {
		t.Fatal(err)
	}
	return strings.TrimSpace(string(out))
}

// a5T28Fixture: upgrade's landing changes provider.txt line g only. Its
// recorded patch (artifact, generation and trailers agree) carries the
// leading context line f as ctxF: "PROVIDER" (exact) or "line-f"
// (stale; applies only with -C0 or the (0/0) ladder step).
func a5T28Fixture(t *testing.T, ctxF string) *a5Fixture {
	fx := newA5Fixture(t)
	fx.feature("upgrade", "provider")
	post := strings.Replace(a5Body("PROVIDER"), "line-g\n", "UPGRADE-G\n", 1)
	pre := strings.Replace(a5Body("PROVIDER"), "PROVIDER\n", ctxF+"\n", 1)
	prePost := strings.Replace(pre, "line-g\n", "UPGRADE-G\n", 1)
	patch := fmt.Sprintf("diff --git a/%[1]s b/%[1]s\nindex %[2]s..%[3]s 100644\n--- a/%[1]s\n+++ b/%[1]s\n@@ -4,7 +4,7 @@\n line-d\n line-e\n %[4]s\n-line-g\n+UPGRADE-G\n line-h\n line-i\n line-j\n",
		a5Provider, a5HashBlob(t, fx.root, pre), a5HashBlob(t, fx.root, prePost), ctxF)
	if err := fx.s.WriteArtifact("upgrade", "post-apply.patch", patch); err != nil {
		t.Fatal(err)
	}
	if err := fx.s.WriteArtifact("upgrade", "apply-recipe.json", mustJSON(t, ApplyRecipe{Feature: "upgrade", Operations: []RecipeOperation{
		{Type: "write-file", Path: a5Provider, Content: post},
	}})); err != nil {
		t.Fatal(err)
	}
	head := gitHeadOf(t, fx.root)
	st, err := fx.s.LoadFeatureStatus("upgrade")
	if err != nil {
		t.Fatal(err)
	}
	st.Apply.BaseCommit = head
	st.Apply.HasPatch = true
	if err := fx.s.SaveFeatureStatus(st); err != nil {
		t.Fatal(err)
	}
	if _, err := AppendPatchGenerationForFeature(fx.s, "upgrade", PatchGenerationInput{
		Kind: store.PatchGenerationKindRecord, Patch: patch, AuditPatch: "artifacts/post-apply.patch",
		BaseCommit: head, Reason: "a5 T28",
		Upper:   store.GenerationUpper{Kind: "working-tree", Ref: "working-tree"},
		Capture: store.GenerationCapture{Mode: "working-tree-all", Pathspecs: []string{}, ClaimIDs: []string{}},
	}); err != nil {
		t.Fatal(err)
	}
	mustWriteFile(t, fx.root+"/"+a5Provider, post)
	block := trailerBlockFor(t, fx.s, fx.root, "upgrade")
	mustGit(t, fx.root, "add", "-A")
	mustGit(t, fx.root, "commit", "-q", "-m", "feat: land upgrade", "-m", block)
	fx.iLanding = gitHeadOf(t, fx.root)
	// Precondition: the stale patch applies to P only with reduced context.
	if ctxF != "PROVIDER" {
		if _, err := tryGit(fx.root, "apply", "--check", "-R", artifactPath(fx.root, "upgrade", "post-apply.patch")); err == nil {
			t.Fatal("precondition: stale-context patch reverse-applies strictly at the tip")
		}
		if out, err := tryGit(fx.root, "apply", "--check", "-R", "-C0", artifactPath(fx.root, "upgrade", "post-apply.patch")); err != nil {
			t.Fatalf("precondition: stale-context patch does not reverse-apply with -C0: %s", out)
		}
	}
	fx.client()
	return fx
}

func TestA5ClosureRowsReducedContext(t *testing.T) {
	t.Run("A5-T28/exact-context-control", func(t *testing.T) {
		fx := a5T28Fixture(t, "PROVIDER")
		r := fx.verify("client")
		a5RequireExplained(t, r, "provider", 1, "upgrade@"+fx.iLanding)
	})
	t.Run("A5-T28/reduced-context-only", func(t *testing.T) {
		fx := a5T28Fixture(t, "line-f")
		r := fx.verify("client")
		want := fmt.Sprintf("unexplained-commit: %s changes %q; upgrade's recorded patch does not apply to %s", fx.iLanding, a5Provider, fx.pLanding)
		a5RequireRefusedNaming(t, r, "provider", a3TokUnexplainedCommit, want)
	})
}
