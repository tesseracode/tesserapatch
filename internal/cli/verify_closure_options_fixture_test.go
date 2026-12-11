package cli

// ADR-013 Amendment 6: the CLI-level copy of the workflow package's A5
// closure fixture (A5-E1), built from exported APIs only, so the CLI rows
// (A6-T1, A6-T9–A6-T14, A6-T25, A6-T32(c), A6-T38, A6-T39, A6-T46) run
// the real `tpatch` command tree against a real historical closure.

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tesseracode/tesserapatch/internal/gitutil"
	"github.com/tesseracode/tesserapatch/internal/store"
	"github.com/tesseracode/tesserapatch/internal/workflow"
)

const (
	a6CLIProvider = "product/provider.txt"
	a6CLISDK      = "product/sdk.txt"
	a6CLIClient   = "product/client.txt"
)

// a6CLIFx is A5-E1: P = provider lands provider.txt; U = upgrade (hard
// on provider) rewrites provider.txt and sdk.txt; F = client (hard on
// provider only) lands client.txt.
type a6CLIFx struct {
	t                      *testing.T
	root                   string
	s                      *store.Store
	pLanding, uLanding, fL string
}

func a6CLIBody(tag string) string {
	lines := make([]string, 12)
	for i := range lines {
		lines[i] = "line-" + string(rune('a'+i))
	}
	if tag != "" {
		lines[5] = tag
	}
	return strings.Join(lines, "\n") + "\n"
}

func a6CLIGit(t *testing.T, dir string, args ...string) string {
	t.Helper()
	c := exec.Command("git", args...)
	c.Dir = dir
	out, err := c.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v: %s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

func a6CLIWrite(t *testing.T, root, rel, body string) {
	t.Helper()
	p := filepath.Join(root, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

// newA6CLIFx builds P on a canonical root with LF bytes.
func newA6CLIFx(t *testing.T) *a6CLIFx {
	t.Helper()
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	for _, a := range [][]string{
		{"init", "-q", "-b", "main"},
		{"config", "user.email", "tpatch-test@example.com"},
		{"config", "user.name", "tpatch test"},
		{"config", "commit.gpgsign", "false"},
		{"config", "core.autocrlf", "false"},
	} {
		a6CLIGit(t, root, a...)
	}
	a6CLIWrite(t, root, "src/app.txt", "seed\n")
	a6CLIGit(t, root, "add", "-A")
	a6CLIGit(t, root, "commit", "-q", "-m", "seed")
	s, err := store.Init(root)
	if err != nil {
		t.Fatal(err)
	}
	a6CLIGit(t, root, "add", "-A")
	a6CLIGit(t, root, "commit", "-q", "-m", "tpatch scaffolding")
	for _, p := range []string{a6CLIProvider, a6CLISDK, a6CLIClient} {
		a6CLIWrite(t, root, p, a6CLIBody(""))
	}
	a6CLIGit(t, root, "add", "-A")
	a6CLIGit(t, root, "commit", "-q", "-m", "product seed")
	fx := &a6CLIFx{t: t, root: root, s: s}
	fx.feature("provider")
	fx.pLanding = fx.land("provider", a6CLIProvider, a6CLIBody("PROVIDER"))
	return fx
}

func (fx *a6CLIFx) feature(slug string, hardDeps ...string) {
	t := fx.t
	t.Helper()
	if _, err := fx.s.AddFeature(store.AddFeatureInput{Title: slug, Slug: slug, Request: "x"}); err != nil {
		t.Fatal(err)
	}
	if err := fx.s.MarkFeatureState(slug, store.StateApplied, "apply", ""); err != nil {
		t.Fatal(err)
	}
	for name, body := range map[string]string{"spec.md": "intent text", "exploration.md": "exploration notes"} {
		if err := fx.s.WriteFeatureFile(slug, name, body); err != nil {
			t.Fatal(err)
		}
	}
	if len(hardDeps) == 0 {
		return
	}
	st, err := fx.s.LoadFeatureStatus(slug)
	if err != nil {
		t.Fatal(err)
	}
	for _, d := range hardDeps {
		st.DependsOn = append(st.DependsOn, store.Dependency{Slug: d, Kind: store.DependencyKindHard})
	}
	if err := fx.s.SaveFeatureStatus(st); err != nil {
		t.Fatal(err)
	}
}

// land records slug over path/body pairs against HEAD, appends a record
// generation, and commits everything with the exact four-trailer block
// `land` emits.
func (fx *a6CLIFx) land(slug string, pathBodies ...string) string {
	fx.t.Helper()
	_, block := fx.record(slug, pathBodies...)
	a6CLIGit(fx.t, fx.root, "add", "-A")
	a6CLIGit(fx.t, fx.root, "commit", "-q", "-m", "feat: land "+slug, "-m", block)
	return a6CLIGit(fx.t, fx.root, "rev-parse", "HEAD")
}

// landProductOnly is land whose commit carries only the product paths;
// the .tpatch record stays uncommitted for a later commit.
func (fx *a6CLIFx) landProductOnly(slug string, pathBodies ...string) string {
	fx.t.Helper()
	paths, block := fx.record(slug, pathBodies...)
	a6CLIGit(fx.t, fx.root, append([]string{"add", "--"}, paths...)...)
	a6CLIGit(fx.t, fx.root, "commit", "-q", "-m", "feat: land "+slug, "-m", block)
	return a6CLIGit(fx.t, fx.root, "rev-parse", "HEAD")
}

// record writes the product files and slug's record and returns the
// paths and the trailer block.
func (fx *a6CLIFx) record(slug string, pathBodies ...string) ([]string, string) {
	t := fx.t
	t.Helper()
	var paths []string
	var ops []workflow.RecipeOperation
	for i := 0; i+1 < len(pathBodies); i += 2 {
		a6CLIWrite(t, fx.root, pathBodies[i], pathBodies[i+1])
		paths = append(paths, pathBodies[i])
		ops = append(ops, workflow.RecipeOperation{Type: "write-file", Path: pathBodies[i], Content: pathBodies[i+1]})
	}
	patch, err := gitutil.CapturePatchScoped(fx.root, paths)
	if err != nil || strings.TrimSpace(patch) == "" {
		t.Fatalf("capture %s: %v", slug, err)
	}
	if err := fx.s.WriteArtifact(slug, "post-apply.patch", patch); err != nil {
		t.Fatal(err)
	}
	recipe, err := json.Marshal(workflow.ApplyRecipe{Feature: slug, Operations: ops})
	if err != nil {
		t.Fatal(err)
	}
	if err := fx.s.WriteArtifact(slug, "apply-recipe.json", string(recipe)); err != nil {
		t.Fatal(err)
	}
	head := a6CLIGit(t, fx.root, "rev-parse", "HEAD")
	st, err := fx.s.LoadFeatureStatus(slug)
	if err != nil {
		t.Fatal(err)
	}
	st.Apply.BaseCommit = head
	st.Apply.HasPatch = true
	if err := fx.s.SaveFeatureStatus(st); err != nil {
		t.Fatal(err)
	}
	if _, err := workflow.AppendPatchGenerationForFeature(fx.s, slug, workflow.PatchGenerationInput{
		Kind: store.PatchGenerationKindRecord, Patch: patch, AuditPatch: "artifacts/post-apply.patch",
		BaseCommit: head, Reason: "a6 cli fixture",
		Upper:   store.GenerationUpper{Kind: "working-tree", Ref: "working-tree"},
		Capture: store.GenerationCapture{Mode: "working-tree-all", Pathspecs: []string{}, ClaimIDs: []string{}},
	}); err != nil {
		t.Fatal(err)
	}
	sum := func(b []byte) string { h := sha256.Sum256(b); return hex.EncodeToString(h[:]) }
	return paths, fmt.Sprintf("Tpatch-Feature: %s\nTpatch-Patch-SHA: %s\nTpatch-Recipe-SHA: %s\nTpatch-Base-Commit: %s\n",
		slug, sum([]byte(patch)), sum(recipe), head)
}

func (fx *a6CLIFx) upgrade() {
	fx.feature("upgrade", "provider")
	fx.uLanding = fx.land("upgrade", a6CLIProvider, a6CLIBody("UPGRADE"), a6CLISDK, a6CLIBody("SDK-UPGRADE"))
}

func (fx *a6CLIFx) client() {
	fx.feature("client", "provider")
	fx.fL = fx.land("client", a6CLIClient, a6CLIBody("CLIENT"))
}

// commitState commits uncommitted .tpatch state (A6-E9's "tpatch state
// only" commit), or nothing when the tree is clean.
func (fx *a6CLIFx) commitState(msg string) {
	fx.t.Helper()
	a6CLIGit(fx.t, fx.root, "add", "-A")
	a6CLIGit(fx.t, fx.root, "commit", "-q", "--allow-empty", "-m", msg)
}

// verify runs the real `tpatch verify` and returns stdout, stderr and
// the process exit code.
func (fx *a6CLIFx) verify(args ...string) (string, string, int) {
	fx.t.Helper()
	return runCmdExit(append([]string{"verify", "--path", fx.root}, args...)...)
}

// restoreParent undoes the incidental reconcile of the hard parent slug
// (reconcile expands a named slug's hard parents): slug's record goes
// back to its bytes at commit pre, and the restore is committed.
func (fx *a6CLIFx) restoreParent(pre, slug string) {
	t := fx.t
	t.Helper()
	dir := ".tpatch/features/" + slug
	a6CLIGit(t, fx.root, "checkout", pre, "--", dir)
	a6CLIGit(t, fx.root, "clean", "-fdq", "--", dir)
	s, err := store.Open(fx.root)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.RefreshFeaturesIndex(); err != nil {
		t.Fatal(err)
	}
	if st, err := s.LoadFeatureStatus(slug); err != nil || st.State != store.StateApplied {
		t.Fatalf("restored %s: state %q err %v", slug, st.State, err)
	}
	fx.commitState("chore: restore " + slug + " record")
}
