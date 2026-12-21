package cli

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tesseracode/tesserapatch/internal/recipereceipt"
	"github.com/tesseracode/tesserapatch/internal/store"
)

func generationCLIWrite(t *testing.T, path string, data []byte) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, data, 0644); err != nil {
		t.Fatal(err)
	}
}

func generationCLIStatus(t *testing.T, root, slug, fields string) {
	t.Helper()
	path := filepath.Join(root, ".tpatch", "features", slug, "status.json")
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	raw = bytes.TrimSpace(raw)
	generationCLIWrite(t, path, append([]byte("{"+fields+","), raw[1:]...))
}

func TestP03GenerationSnapshotRootAlias(t *testing.T) {
	root, slug, _ := setupLandFixture(t)
	alias := filepath.Join(t.TempDir(), "checkout")
	if err := os.Symlink(root, alias); err != nil {
		t.Skip(err)
	}
	// Generation reads accept the alias, but record's independent
	// publication check has always refused a symlinked checkout.
	if _, stderr, code := runCmdWithError("record", "--path", alias, slug); code == 0 || !strings.Contains(stderr, "publication path is a symlink") {
		t.Fatalf("expected publication refusal: %s", stderr)
	}
	if _, stderr, code := runCmdWithError("record", "--path", root, slug); code != 0 {
		t.Fatal(stderr)
	}
	if _, stderr, code := runCmdWithError("feature", "patch", "refresh", "--path", alias, slug); code != 0 || !strings.Contains(stderr, "refresh skipped") {
		t.Fatalf("expected same-byte skip: %s", stderr)
	}
	if got := len(loadPatchGenerationsForTest(t, root, slug).Generations); got != 1 {
		t.Fatalf("refresh: got %d generations, want one", got)
	}
	generationCLIWrite(t, filepath.Join(root, "src", "tracked.txt"), []byte("alias amendment\n"))
	if _, stderr, code := runCmdWithError("feature", "patch", "fixup", "--path", alias, slug, "--reason", "alias"); code != 0 {
		t.Fatal(stderr)
	}
	if got := len(loadPatchGenerationsForTest(t, root, slug).Generations); got != 2 {
		t.Fatalf("fixup: got %d generations, want two", got)
	}
}

func TestP03GenerationSnapshotLandStatusLimit(t *testing.T) {
	root, slug, head := setupLandFixture(t)
	tree := filepath.Join(root, ".tpatch", "features")
	path := filepath.Join(tree, slug, "status.json")
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	padded := append(raw, bytes.Repeat([]byte(" "), int(recipereceipt.MaxFileBytes)-len(raw)+1)...)
	for _, suffix := range []byte{' ', '{'} {
		padded[len(padded)-1] = suffix
		generationCLIWrite(t, path, padded)
		before := readTree(t, tree)
		cmd := buildRootCmd()
		cmd.SetOut(&bytes.Buffer{})
		cmd.SetErr(&bytes.Buffer{})
		cmd.SetArgs([]string{"land", "--path", root, slug})
		if err := cmd.Execute(); err == nil || recipereceipt.CodeOf(err) != recipereceipt.CodeLimitExceeded {
			t.Fatalf("suffix %q: expected limit before decode, got %v", suffix, err)
		}
		if !bytes.Equal(before, readTree(t, tree)) || gitHead(t, root) != head {
			t.Fatal("oversized status refusal changed feature files or HEAD")
		}
	}
}

func TestP03GenerationSnapshotLandDeclaration(t *testing.T) {
	root, slug, head := setupLandFixture(t)
	tree := filepath.Join(root, ".tpatch", "features")
	path := filepath.Join(tree, slug, "status.json")
	original, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ edges, want string }{
		{`[{"slug":"parent","kind":"hard"},{"slug":"parent","kind":"soft"}]`, "depends_on[1]: invalid, self or duplicate parent slug"},
		{`[{"slug":"bad slug","kind":"hard"}]`, "depends_on[0]: invalid, self or duplicate parent slug"},
		{`[{"slug":"` + slug + `","kind":"hard"}]`, "depends_on[0]: invalid, self or duplicate parent slug"},
		{`[{"slug":"parent","kind":"hard"},{"slug":"other","kind":"unknown"}]`, "depends_on[1]: invalid kind"},
	} {
		generationCLIWrite(t, path, original)
		generationCLIStatus(t, root, slug, `"depends_on":`+tc.edges)
		before := readTree(t, tree)
		_, stderr, code := runCmdWithError("land", "--path", root, slug)
		if code == 0 || !strings.Contains(stderr, tc.want) {
			t.Fatalf("%s: expected %q before parent lookup: %s", tc.edges, tc.want, stderr)
		}
		if !bytes.Equal(before, readTree(t, tree)) || gitHead(t, root) != head {
			t.Fatal("declaration refusal changed feature files or HEAD")
		}
	}
}

func TestP03GenerationSnapshotCommands(t *testing.T) {
	for _, verb := range []string{"record", "land", "refresh", "fixup"} {
		t.Run(verb, func(t *testing.T) {
			root, slug, head := setupLandFixture(t)
			args := []string{verb, "--path", root, slug}
			if verb == "refresh" || verb == "fixup" {
				if _, stderr, code := runCmdWithError("record", "--path", root, slug); code != 0 {
					t.Fatal(stderr)
				}
				generationCLIWrite(t, filepath.Join(root, "src", "tracked.txt"), []byte("amended\n"))
				args = []string{"feature", "patch", verb, "--path", root, slug, "--reason", "snapshot control"}
			}
			tree := filepath.Join(root, ".tpatch", "features")
			path := filepath.Join(tree, slug, "status.json")
			original, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			for _, fields := range []string{
				`"depends_on":[{"slug":"parent","kind":"hard"}],"depends_on":[]`,
				`"depends_on":[{"slug":"parent","kind":"hard"}],"Depends_On":[]`,
				`"depends_on":[{"slug":"parent","kind":"hard"}],"depends\u005fon":[]`,
				`"depends_on":[],"depends_on":[{"slug":"parent","kind":"hard"}]`,
			} {
				generationCLIWrite(t, path, original)
				generationCLIStatus(t, root, slug, fields)
				before := readTree(t, tree)
				_, stderr, code := runCmdWithError(args...)
				if code == 0 || !strings.Contains(stderr, "ambiguous dependency list") {
					t.Fatalf("%s: expected raw edge refusal: %s", fields, stderr)
				}
				if !bytes.Equal(before, readTree(t, tree)) || gitHead(t, root) != head {
					t.Fatal("refusal changed feature files or HEAD")
				}
			}
			generationCLIWrite(t, path, original)
			generationCLIStatus(t, root, slug, `"depends_on":[{"slug":"parent","kind":"supersedes"}]`)
			generationCLIWrite(t, filepath.Join(tree, "parent", "artifacts", "patch-generations.json"), []byte("{"))
			before := readTree(t, tree)
			_, stderr, code := runCmdWithError(args...)
			if code == 0 || !strings.Contains(stderr, `supersedes parent "parent"`) || !strings.Contains(stderr, "malformed manifest") {
				t.Fatalf("parent preflight: %s", stderr)
			}
			if !bytes.Equal(before, readTree(t, tree)) || gitHead(t, root) != head {
				t.Fatal("parent refusal changed feature files or HEAD")
			}
		})
	}
}

func TestP04GenerationSnapshotCommands(t *testing.T) {
	for _, scenario := range []string{"legacy ID and drift", "null digest", "limit", "symlink", "soft"} {
		t.Run(scenario, func(t *testing.T) {
			root, slug, _ := setupLandFixture(t)
			kind := "hard"
			if scenario == "soft" {
				kind = "soft"
			}
			provenance := strings.Repeat("a", 40)
			generationCLIStatus(t, root, slug, `"depends_on":[{"slug":"parent","kind":"`+kind+`","satisfied_by":"`+provenance+`"}]`)
			tree := filepath.Join(root, ".tpatch", "features")
			dir := filepath.Join(tree, "parent", "artifacts")
			generationCLIWrite(t, filepath.Join(tree, "parent", "status.json"), []byte(`{"slug":"parent","state":"active"}`))
			path := filepath.Join(dir, "patch-generations.json")
			m := store.PatchGenerationsManifest{Feature: "parent"}
			g := store.PatchGeneration{Kind: "record", GenerationID: "pg_0123456789ab",
				Upper: store.GenerationUpper{Kind: "working-tree"}, PatchSHA256: store.SHA256HexString("old patch"),
				RecipeSHA256: store.SHA256HexString("old recipe")}
			if changed, err := store.AppendPatchGeneration(&m, g); err != nil || !changed {
				t.Fatalf("seed: %v, %v", changed, err)
			}
			raw, err := json.Marshal(m)
			if err != nil {
				t.Fatal(err)
			}
			generationCLIWrite(t, path, raw)
			switch scenario {
			case "legacy ID and drift":
				generationCLIWrite(t, filepath.Join(dir, "apply-recipe.json"), []byte(`{"feature":"parent","operations":[]}`))
				generationCLIWrite(t, filepath.Join(dir, "post-apply.patch"), []byte("later bytes"))
			case "null digest", "soft":
				generationCLIWrite(t, path, bytes.Replace(raw, []byte(`"`+g.RecipeSHA256+`"`), []byte("null"), 1))
			case "limit":
				if err := os.Truncate(path, recipereceipt.MaxFileBytes+1); err != nil {
					t.Fatal(err)
				}
			case "symlink":
				if err := os.Rename(path, path+".target"); err != nil {
					t.Fatal(err)
				}
				if err := os.Symlink(filepath.Base(path)+".target", path); err != nil {
					t.Skip(err)
				}
			}
			before := readTree(t, tree)
			var output, warnings bytes.Buffer
			cmd := buildRootCmd()
			cmd.SetOut(&output)
			cmd.SetErr(&warnings)
			cmd.SetArgs([]string{"record", "--path", root, slug})
			err = cmd.Execute()
			if scenario != "legacy ID and drift" && scenario != "soft" {
				if err == nil || !strings.Contains(err.Error(), `hard parent "parent"`) || !bytes.Equal(before, readTree(t, tree)) {
					t.Fatalf("expected refusal without writes: %v", err)
				}
				switch scenario {
				case "limit":
					if recipereceipt.CodeOf(err) != recipereceipt.CodeLimitExceeded || errors.Is(err, store.ErrMalformedManifest) {
						t.Fatalf("limit: %v", err)
					}
				case "symlink":
					if !errors.Is(err, os.ErrInvalid) {
						t.Fatalf("path: %v", err)
					}
				case "null digest":
					if !errors.Is(err, store.ErrMalformedManifest) || !strings.Contains(err.Error(), "recipe_sha256") {
						t.Fatalf("digest: %v", err)
					}
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			want := store.GenerationDependency{Slug: "parent", Kind: kind, SatisfiedBy: provenance}
			if kind == "soft" {
				if strings.Count(warnings.String(), `soft parent "parent"`) != 1 {
					t.Fatalf("expected one command warning: %s", warnings.String())
				}
			} else {
				want.ParentGeneration, want.ParentPatchSHA256, want.ParentRecipeSHA256 = 1, g.PatchSHA256, g.RecipeSHA256
			}
			history := loadPatchGenerationsForTest(t, root, slug)
			if len(history.Generations) != 1 || len(history.Generations[0].Dependencies) != 1 || history.Generations[0].Dependencies[0] != want {
				t.Fatalf("wrong recorded tuple: %+v", history)
			}
			generationCLIWrite(t, path, []byte("{"))
			generationCLIStatus(t, root, slug, `"depends_on":[]`)
			if _, stderr, code := runCmdWithError("feature", "patch", "refresh", "--path", root, slug); code != 0 || !strings.Contains(stderr, "refresh skipped") {
				t.Fatalf("same-byte refresh: %s", stderr)
			}
		})
	}
}
