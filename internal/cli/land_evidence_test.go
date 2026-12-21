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
)

func p11Run(t *testing.T, args ...string) {
	t.Helper()
	if _, stderr, code := runCmdWithError(args...); code != 0 {
		t.Fatalf("%v: %s", args, stderr)
	}
}

func TestP11LandGitConversion(t *testing.T) {
	root, slug, _ := setupLandFixture(t)
	p11Run(t, "record", "--path", root, slug)
	gitRun(t, root, "config", "filter.p11.clean", `sed 's/$/converted/'`)
	gitRun(t, root, "config", "filter.p11.required", "true")
	generationCLIWrite(t, filepath.Join(root, ".tpatch", "FEATURES.md"), []byte("operator edits\n"))
	for _, name := range []string{"post-apply.patch", "patch-generations.json", "status.json", "apply-recipe.json"} {
		generationCLIWrite(t, filepath.Join(root, ".git", "info", "attributes"), []byte(name+" filter=p11\n"))
		err := assertP11Refusal(t, root, slug, "refuses alternate index")
		if !strings.Contains(err.Error(), name) || landJournalPending(root, slug) {
			t.Fatalf("%s: %v", name, err)
		}
	}
}

func TestP11LandCommittedBlobs(t *testing.T) {
	for _, mode := range []string{"generated", "none"} {
		t.Run(mode, func(t *testing.T) {
			root, slug, _ := setupLandFixture(t)
			args := []string{"record", "--path", root, slug}
			if mode == "none" {
				args = append(args, "--no-recipe-autogen")
			}
			p11Run(t, args...)
			history := readArtifact(t, root, slug, "patch-generations.json")
			if history == "" {
				t.Fatal("expected native generation history")
			}
			p11Run(t, "land", "--path", root, slug, "--no-record")
			wantRecipe := "none"
			for _, rel := range []string{"status.json", "artifacts/post-apply.patch", "artifacts/patch-generations.json", "artifacts/apply-recipe.json"} {
				path := ".tpatch/features/" + slug + "/" + rel
				data, err := os.ReadFile(filepath.Join(root, path))
				if mode == "none" && rel == "artifacts/apply-recipe.json" {
					if !os.IsNotExist(err) || gitOut(t, root, "ls-tree", "HEAD", "--", path) != "" {
						t.Fatal("native absent recipe became present")
					}
					continue
				}
				if err != nil {
					t.Fatal(err)
				}
				got, err := runGit(root, "cat-file", "blob", "HEAD:"+path)
				if err != nil || got != string(data) {
					t.Fatalf("%s committed bytes differ: %v", rel, err)
				}
				if rel == "artifacts/patch-generations.json" && got != history {
					t.Fatal("history changed")
				}
				if rel == "artifacts/apply-recipe.json" {
					wantRecipe = sha256Hex(data)
				}
			}
			if got := parsedTrailer(t, root, "Tpatch-Recipe-SHA"); len(got) != 1 || got[0] != wantRecipe {
				t.Fatalf("recipe trailer %v, want %s", got, wantRecipe)
			}
		})
	}
}

func TestP11LandHookAltersCommit(t *testing.T) {
	root, slug, head := setupLandFixture(t)
	p11Run(t, "record", "--path", root, slug, "--no-recipe-autogen")
	path := ".tpatch/features/" + slug + "/artifacts/apply-recipe.json"
	hook := filepath.Join(root, ".git", "hooks", "pre-commit")
	generationCLIWrite(t, hook, []byte("#!/bin/sh\nset -e\necho '{}' > "+path+"\ngit add -- "+path+"\n"))
	if err := os.Chmod(hook, 0755); err != nil {
		t.Fatal(err)
	}
	stdout, stderr, code := runCmdWithError("land", "--path", root, slug, "--no-record")
	if code == 0 || strings.Contains(stdout, "Landed ") || !strings.Contains(stderr, "HEAD advanced") || !strings.Contains(stderr, path) {
		t.Fatalf("unreported hook change: %s %s", stdout, stderr)
	}
	if gitOut(t, root, "rev-parse", "HEAD^") != head || gitOut(t, root, "show", "HEAD:"+path) != "{}" ||
		gitOut(t, root, "diff", "--cached", "--name-only") != "" || landJournalPending(root, slug) {
		t.Fatal("commit was rewritten or index publication did not finish")
	}
}

func TestP11LandRawRows(t *testing.T) {
	root, slug, _ := setupLandFixture(t)
	generationCLIStatus(t, root, slug, `"depends_on":[{"slug":"prior","kind":"supersedes"}]`)
	p11Run(t, "record", "--path", root, slug)
	path := filepath.Join(root, ".tpatch", "features", slug, "artifacts", "patch-generations.json")
	m := loadPatchGenerationsForTest(t, root, slug)
	raw, err := json.Marshal(m)
	if err != nil {
		t.Fatal(err)
	}
	rows, err := json.Marshal(m.Generations[0].Dependencies)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range [][2]string{
		{`"dependencies":` + string(rows), `"dependencies":null`},
		{`"slug":"prior",`, ``},
		{`"kind":"supersedes",`, ``},
		{`"satisfied_by":"",`, ``},
		{`"parent_generation":0,`, ``},
		{`,"parent_patch_sha256":""`, ``},
		{`"parent_generation":0`, `"parent_generation":null`},
		{`"parent_patch_sha256":""`, `"parent_patch_sha256":null`},
		{`"satisfied_by":""`, `"satisfied_by":null`},
		{`"parent_generation":0`, `"parent_generation":0,"satisfied_patch_id":null`},
		{`"parent_generation":0`, `"parent_generation":0,"parent_recipe_sha256":null`},
		{`"parent_generation":0`, `"parent_generation":1`},
		{`"parent_generation":0`, `"parent_generation":0,"parent_recipe_sha256":"` + strings.Repeat("a", 64) + `"`},
	} {
		edited := bytes.Replace(raw, []byte(tc[0]), []byte(tc[1]), 1)
		if bytes.Equal(raw, edited) || !json.Valid(edited) {
			t.Fatalf("invalid fixture: %v", tc)
		}
		generationCLIWrite(t, path, edited)
		if err := assertP11Refusal(t, root, slug, "dependencies"); !errors.Is(err, store.ErrMalformedManifest) {
			t.Fatal(err)
		}
	}
	generationCLIWrite(t, path, raw)
	p11Run(t, "land", "--path", root, slug, "--no-record")
}

func TestP11LandSamePatchRecipeRetry(t *testing.T) {
	root, slug, _ := setupLandFixture(t)
	p11Run(t, "record", "--path", root, slug, "--no-recipe-autogen")
	history := readArtifact(t, root, slug, "patch-generations.json")
	patch := readArtifact(t, root, slug, "post-apply.patch")
	hook := filepath.Join(root, ".git", "hooks", "pre-commit")
	generationCLIWrite(t, hook, []byte("#!/bin/sh\necho P11_STOP >&2\nexit 1\n"))
	if err := os.Chmod(hook, 0755); err != nil {
		t.Fatal(err)
	}
	_, stderr, code := runCmdWithError("land", "--path", root, slug)
	if code == 0 || !strings.Contains(stderr, "P11_STOP") || !strings.Contains(stderr, "only if recorded evidence still matches") ||
		!strings.Contains(stderr, "tpatch land "+slug+"`") || !strings.Contains(stderr, "unstaged") || strings.Contains(stderr, "commit the existing index") {
		t.Fatalf("conditional retry advice: %s", stderr)
	}
	if err := os.Remove(hook); err != nil {
		t.Fatal(err)
	}
	if history == "" || history != readArtifact(t, root, slug, "patch-generations.json") ||
		patch != readArtifact(t, root, slug, "post-apply.patch") || readArtifact(t, root, slug, "apply-recipe.json") == "" {
		t.Fatal("expected same-patch recipe creation without a generation append")
	}
	assertP11Refusal(t, root, slug, "apply-recipe.json")
	if got := gitOut(t, root, "diff", "--name-only", "--", "src"); got != "" {
		t.Fatalf("expected fully staged source changes, got unstaged paths: %s", got)
	}
	gitRun(t, root, "restore", "--staged", "--", "src/tracked.txt", "src/feature.txt")
	p11Run(t, "land", "--path", root, slug)
	if got := readArtifact(t, root, slug, "post-apply.patch"); got != patch {
		t.Fatal("recapture changed the source patch")
	}
}

func TestP11LandRecoveryBeforeStaleEvidence(t *testing.T) {
	cs := buildCrashState(t, false)
	m := store.PatchGenerationsManifest{Feature: cs.slug}
	g := store.PatchGeneration{Kind: "record", Upper: store.GenerationUpper{Kind: "working-tree"},
		PatchSHA256: store.SHA256HexString("different patch"), Dependencies: []store.GenerationDependency{}}
	if changed, err := store.AppendPatchGeneration(&m, g); err != nil || !changed {
		t.Fatalf("seed generation: %v, %v", changed, err)
	}
	tree := filepath.Join(cs.repoRoot, ".tpatch", "features")
	writeP11Manifest(t, filepath.Join(tree, cs.slug, "artifacts", "patch-generations.json"), m)
	before := readTree(t, tree)
	retained, err := os.ReadFile(cs.retainedPath)
	if err != nil {
		t.Fatal(err)
	}
	_, stderr, code := runCmdWithError("land", "--path", cs.repoRoot, cs.slug, "--no-record")
	if code == 0 || !strings.Contains(stderr, "recovering an interrupted") || !strings.Contains(stderr, "post-apply.patch") {
		t.Fatalf("expected recovery followed by stale refusal: %s", stderr)
	}
	live, err := os.ReadFile(cs.livePath)
	if err != nil || !bytes.Equal(live, retained) || landJournalPending(cs.repoRoot, cs.slug) ||
		gitHead(t, cs.repoRoot) != cs.preHead || !bytes.Equal(before, readTree(t, tree)) {
		t.Fatalf("prior publication incomplete or new transaction mutated state: %v", err)
	}
}

func TestP11LandParentAdvanceDAGDisabled(t *testing.T) {
	root, slug, _ := setupLandFixture(t)
	s, err := store.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	cfg, err := s.LoadConfig()
	if err != nil {
		t.Fatal(err)
	}
	cfg.FeaturesDependencies = false
	if err := s.SaveConfig(cfg); err != nil {
		t.Fatal(err)
	}
	p11Run(t, "add", "--path", root, "Parent")
	modesWriteFile(t, root, "parent.txt", "one\n")
	p11Run(t, "record", "--path", root, "parent", "--files", "parent.txt")
	p11Run(t, "feature", "deps", "--path", root, slug, "add", "parent")
	p11Run(t, "record", "--path", root, slug, "--files", "src/tracked.txt")
	p11Run(t, "feature", "deps", "--path", root, slug, "remove", "parent")
	assertP11Refusal(t, root, slug, "lost hard parent")
	p11Run(t, "feature", "deps", "--path", root, slug, "add", "parent")
	modesWriteFile(t, root, "parent.txt", "two\n")
	p11Run(t, "record", "--path", root, "parent", "--files", "parent.txt")
	if loadPatchGenerationsForTest(t, root, "parent").CurrentGeneration != 2 {
		t.Fatal("parent did not advance")
	}
	assertP11Refusal(t, root, slug, "hard parent")
}
