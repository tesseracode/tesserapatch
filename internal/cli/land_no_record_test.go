package cli

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tesseracode/tesserapatch/internal/store"
	"github.com/tesseracode/tesserapatch/internal/workflow"
)

func assertP11Refusal(t *testing.T, root, slug, want string) error {
	t.Helper()
	index := func() []byte {
		data, err := os.ReadFile(filepath.Join(root, ".git", "index"))
		if err != nil {
			t.Fatal(err)
		}
		return data
	}
	tree := filepath.Join(root, ".tpatch", "features")
	registry := filepath.Join(root, ".tpatch", "FEATURES.md")
	before, readErr := os.ReadFile(registry)
	if readErr != nil {
		t.Fatal(readErr)
	}
	head, staged, features := gitHead(t, root), index(), readTree(t, tree)
	cmd := buildRootCmd()
	cmd.SetOut(&bytes.Buffer{})
	cmd.SetErr(&bytes.Buffer{})
	cmd.SetArgs([]string{"land", "--path", root, slug, "--no-record", "--allow-extra-paths"})
	err := cmd.Execute()
	if err == nil || !strings.Contains(err.Error(), want) {
		t.Fatalf("want refusal containing %q, got %v", want, err)
	}
	if head != gitHead(t, root) || !bytes.Equal(staged, index()) || !bytes.Equal(features, readTree(t, tree)) {
		t.Fatal("refusal changed HEAD, index or feature bytes")
	}
	if after, err := os.ReadFile(registry); err != nil || !bytes.Equal(before, after) {
		t.Fatalf("refusal changed FEATURES.md (read error: %v)", err)
	}
	return err
}

func TestP11LandStagedRetry(t *testing.T) {
	root, slug, head := setupLandFixture(t)
	hook := filepath.Join(root, ".git", "hooks", "pre-commit")
	generationCLIWrite(t, hook, []byte("#!/bin/sh\necho P11_REJECT >&2\nexit 1\n"))
	if err := os.Chmod(hook, 0755); err != nil {
		t.Fatal(err)
	}
	if _, stderr, code := runCmdWithError("land", "--path", root, slug); code == 0 || !strings.Contains(stderr, "P11_REJECT") {
		t.Fatalf("expected hook refusal: %s", stderr)
	}
	if err := os.Remove(hook); err != nil {
		t.Fatal(err)
	}
	if gitHead(t, root) != head || !strings.Contains(gitOut(t, root, "diff", "--cached", "--name-only"), "src/tracked.txt") {
		t.Fatal("missing staged retry")
	}
	dir := filepath.Join(root, ".tpatch", "features", slug, "artifacts")
	history := readArtifact(t, root, slug, "patch-generations.json")
	patch := readArtifact(t, root, slug, "post-apply.patch")
	generationCLIWrite(t, filepath.Join(dir, "post-apply.patch"), []byte(patch+"\n"))
	if err := assertP11Refusal(t, root, slug, "post-apply.patch"); !errors.Is(err, workflow.ErrLandEvidenceChanged) {
		t.Fatal(err)
	}
	if _, stderr, code := runCmdWithError("land", "--path", root, slug, "--no-record", "--dry-run"); code != 0 {
		t.Fatal(stderr)
	}
	generationCLIWrite(t, filepath.Join(dir, "post-apply.patch"), []byte(patch))
	if _, stderr, code := runCmdWithError("land", "--path", root, slug, "--no-record"); code != 0 {
		t.Fatal(stderr)
	}
	if got := parsedTrailer(t, root, "Tpatch-Patch-SHA"); len(got) != 1 || got[0] != sha256Hex([]byte(patch)) ||
		gitHead(t, root) == head || history != readArtifact(t, root, slug, "patch-generations.json") {
		t.Fatal("retry did not land the original generation")
	}
}

func TestP11LandHistory(t *testing.T) {
	root, slug, _ := setupLandFixture(t)
	if _, stderr, code := runCmdWithError("record", "--path", root, slug); code != 0 {
		t.Fatal(stderr)
	}
	dir := filepath.Join(root, ".tpatch", "features", slug, "artifacts")
	manifest := filepath.Join(dir, "patch-generations.json")
	m := loadPatchGenerationsForTest(t, root, slug)
	for _, raw := range []string{`{`, `{"version":1,"feature":"extra-button","current_generation":0,"generations":[]}`,
		readArtifact(t, root, slug, "patch-generations.json") + `{}`} {
		generationCLIWrite(t, manifest, []byte(raw))
		if err := assertP11Refusal(t, root, slug, "patch-generations.json"); !errors.Is(err, store.ErrMalformedManifest) {
			t.Fatal(err)
		}
	}
	m.Generations[0].GenerationID = "pg_abcdef123456"
	writeP11Manifest(t, manifest, m)
	recipe := filepath.Join(dir, "apply-recipe.json")
	original, err := os.ReadFile(recipe)
	if err != nil && !os.IsNotExist(err) {
		t.Fatal(err)
	}
	generationCLIWrite(t, recipe, append(original, '\n'))
	assertP11Refusal(t, root, slug, "apply-recipe.json")
	if err := os.Remove(recipe); err != nil {
		t.Fatal(err)
	}
	if original != nil {
		assertP11Refusal(t, root, slug, "apply-recipe.json")
		generationCLIWrite(t, recipe, original)
	}
	if _, stderr, code := runCmdWithError("land", "--path", root, slug, "--no-record"); code != 0 {
		t.Fatalf("non-recomputing historical ID: %s", stderr)
	}
}

func writeP11Manifest(t *testing.T, path string, m store.PatchGenerationsManifest) {
	t.Helper()
	data, err := json.Marshal(m)
	if err != nil {
		t.Fatal(err)
	}

	generationCLIWrite(t, path, data)
}

func TestP11LandHardParent(t *testing.T) {
	root, slug, _ := setupLandFixture(t)
	tree := filepath.Join(root, ".tpatch", "features")
	generationCLIWrite(t, filepath.Join(tree, "parent", "status.json"), []byte(`{"slug":"parent","state":"active"}`))
	parent := filepath.Join(tree, "parent", "artifacts", "patch-generations.json")
	m := store.PatchGenerationsManifest{Feature: "parent"}
	g := store.PatchGeneration{Kind: "record", Upper: store.GenerationUpper{Kind: "working-tree"},
		PatchSHA256: store.SHA256HexString("parent"), RecipeSHA256: store.SHA256HexString("recipe")}
	if changed, err := store.AppendPatchGeneration(&m, g); err != nil || !changed {
		t.Fatalf("parent: %v, %v", changed, err)
	}
	writeP11Manifest(t, parent, m)
	generationCLIStatus(t, root, slug, `"depends_on":[{"slug":"parent","kind":"hard"}]`)
	if _, stderr, code := runCmdWithError("record", "--path", root, slug); code != 0 {
		t.Fatal(stderr)
	}
	m.Generations[0].RecipeSHA256 = store.SHA256HexString("changed")
	writeP11Manifest(t, parent, m)
	assertP11Refusal(t, root, slug, "hard parent")
	m.Generations[0].RecipeSHA256 = g.RecipeSHA256
	writeP11Manifest(t, parent, m)
	statusPath := filepath.Join(tree, slug, "status.json")
	status, err := os.ReadFile(statusPath)
	if err != nil {
		t.Fatal(err)
	}
	generationCLIStatus(t, root, slug, `"depends_on":[]`)
	assertP11Refusal(t, root, slug, "ambiguous dependency list")
	var st store.FeatureStatus
	if err := json.Unmarshal(status, &st); err != nil {
		t.Fatal(err)
	}
	st.DependsOn = nil
	data, err := json.Marshal(st)
	if err != nil {
		t.Fatal(err)
	}
	generationCLIWrite(t, statusPath, data)
	assertP11Refusal(t, root, slug, "lost hard parent")
	generationCLIWrite(t, statusPath, status)
	if _, stderr, code := runCmdWithError("land", "--path", root, slug, "--no-record", "--allow-extra-paths"); code != 0 {
		t.Fatalf("matching recorded parent: %s", stderr)
	}
}

func TestP11LandDirectEdges(t *testing.T) {
	root, slug, _ := setupLandFixture(t)
	tree := filepath.Join(root, ".tpatch", "features")
	generationCLIStatus(t, root, slug, `"depends_on":[{"slug":"prior","kind":"supersedes"},{"slug":"hint","kind":"soft"}]`)
	if _, stderr, code := runCmdWithError("record", "--path", root, slug); code != 0 {
		t.Fatal(stderr)
	}
	m := loadPatchGenerationsForTest(t, root, slug)
	path := filepath.Join(tree, slug, "artifacts", "patch-generations.json")
	g := &m.Generations[0]
	if len(g.Dependencies) != 2 || g.Dependencies[1].Slug != "prior" {
		t.Fatal("missing recorded dependencies")
	}
	original := g.Dependencies[1]
	g.Dependencies = g.Dependencies[:1]
	writeP11Manifest(t, path, m)
	assertP11Refusal(t, root, slug, "depends_on")
	g.Dependencies = append(g.Dependencies, original)
	g.Dependencies[1].Kind = "hard"
	writeP11Manifest(t, path, m)
	assertP11Refusal(t, root, slug, "depends_on")
	g.Dependencies[1] = original
	g.Dependencies[1].SatisfiedBy = "other"
	writeP11Manifest(t, path, m)
	assertP11Refusal(t, root, slug, "depends_on")
	g.Dependencies[1] = original
	g.Dependencies[1].ParentGeneration = 1
	g.Dependencies[1].ParentPatchSHA256 = strings.Repeat("a", 64)
	writeP11Manifest(t, path, m)
	assertP11Refusal(t, root, slug, "supersedes parent")
	parent := filepath.Join(tree, "prior", "artifacts", "patch-generations.json")
	generationCLIWrite(t, parent, []byte("{"))
	var pe *workflow.GenerationParentError
	if err := assertP11Refusal(t, root, slug, "supersedes parent"); !errors.As(err, &pe) || !errors.Is(err, store.ErrMalformedManifest) {
		t.Fatal(err)
	}
	pm := loadPatchGenerationsForTest(t, root, slug)
	pm.Feature = "prior"
	pm.Generations[0].Dependencies = []store.GenerationDependency{}
	writeP11Manifest(t, parent, pm)
	assertP11Refusal(t, root, slug, "supersedes parent")
	g.Dependencies[1] = original
	writeP11Manifest(t, path, m)
	generationCLIWrite(t, filepath.Join(tree, "hint", "artifacts", "patch-generations.json"), []byte("{"))
	if _, stderr, code := runCmdWithError("land", "--path", root, slug, "--no-record", "--allow-extra-paths"); code != 0 {
		t.Fatalf("unknown parent identity and soft history must not block: %s", stderr)
	}
}
