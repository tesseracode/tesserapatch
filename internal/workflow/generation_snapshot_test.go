package workflow

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/tesseracode/tesserapatch/internal/store"
)

func snapshotFixture(t *testing.T, deps ...store.Dependency) (*store.Store, PatchGenerationInput) {
	t.Helper()
	s, err := store.Init(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	status, err := json.Marshal(store.FeatureStatus{Slug: "child", DependsOn: deps})
	if err != nil {
		t.Fatal(err)
	}
	mustWriteFile(t, filepath.Join(s.Root, ".tpatch", "features", "child", "status.json"), string(status))
	return s, PatchGenerationInput{Kind: "record", Upper: store.GenerationUpper{Kind: "working-tree"}}
}

func snapshotParentFixture(t *testing.T, s *store.Store, slug, recipe string) string {
	t.Helper()
	path := s.PatchGenerationsPath(slug)
	m := store.PatchGenerationsManifest{Feature: slug}
	g := store.PatchGeneration{Kind: "record", Upper: store.GenerationUpper{Kind: "working-tree"}}
	if recipe != "" {
		g.RecipeSHA256 = store.SHA256HexString(recipe)
		mustWriteFile(t, filepath.Join(filepath.Dir(path), "apply-recipe.json"), recipe)
	}
	for _, patch := range []string{"previous", "current"} {
		g.PatchSHA256 = store.SHA256HexString(patch)
		if changed, err := store.AppendPatchGeneration(&m, g); err != nil || !changed {
			t.Fatalf("fixture append: %v, %v", changed, err)
		}
		mustWriteFile(t, filepath.Join(filepath.Dir(path), "post-apply.patch"), patch)
	}
	raw, err := json.Marshal(m)
	if err != nil {
		t.Fatal(err)
	}
	mustWriteFile(t, path, string(raw))
	return string(raw)
}

func snapshotRows(t *testing.T, s *store.Store, in PatchGenerationInput) []store.GenerationDependency {
	t.Helper()
	if changed, err := AppendPatchGenerationForFeature(s, "child", in); err != nil || !changed {
		t.Fatalf("child append: %v, %v", changed, err)
	}
	m, err := store.LoadPatchGenerations(s, "child")
	if err != nil || len(m.Generations) != 1 {
		t.Fatalf("child history: %+v, %v", m, err)
	}
	return m.Generations[0].Dependencies
}

func TestP03GenerationSnapshot(t *testing.T) {
	s, in := snapshotFixture(t, store.Dependency{Slug: "parent", Kind: "hard"},
		store.Dependency{Slug: "legacy", Kind: "hard"}, store.Dependency{Slug: "gone", Kind: "hard", SatisfiedBy: "absorbed"})
	snapshotParentFixture(t, s, "parent", "")
	mustWriteFile(t, filepath.Join(filepath.Dir(s.PatchGenerationsPath("legacy")), "post-apply.patch"), "legacy")
	mustWriteFile(t, filepath.Join(filepath.Dir(s.PatchGenerationsPath("parent")), "apply-recipe.json"), `{"feature":"parent"}`)
	want := []store.GenerationDependency{
		{Slug: "gone", Kind: "hard", SatisfiedBy: "absorbed"},
		{Slug: "legacy", Kind: "hard"},
		{Slug: "parent", Kind: "hard", ParentGeneration: 2, ParentPatchSHA256: store.SHA256HexString("current")},
	}
	if got := snapshotRows(t, s, in); !slices.Equal(got, want) {
		t.Fatalf("dependencies: %+v", got)
	}
	for name, status := range map[string]string{
		"missing": "", "broken": "{", "owner": `{"slug":"other"}`,
		"null":      `{"slug":"child","depends_on":null}`,
		"duplicate": `{"slug":"child","depends_on":[],"depends_on":[]}`,
		"alias":     `{"slug":"child","Depends_On":[]}`,
		"ambiguous": `{"slug":"child","depends_on":[{"slug":"parent","kind":"hard","kind":"soft"}]}`,
		"unsafe":    `{"slug":"child","depends_on":[{"slug":"../parent","kind":"hard"}]}`,
	} {
		t.Run(name, func(t *testing.T) {
			s, in := snapshotFixture(t)
			path := filepath.Join(s.Root, ".tpatch", "features", "child", "status.json")
			if status == "" {
				if err := os.Remove(path); err != nil {
					t.Fatal(err)
				}
			} else {
				mustWriteFile(t, path, status)
			}
			if changed, err := AppendPatchGenerationForFeature(s, "child", in); changed || err == nil || !strings.Contains(err.Error(), "status.json") {
				t.Fatalf("bad child: %v, %v", changed, err)
			}
			if _, err := os.Stat(s.PatchGenerationsPath("child")); !errors.Is(err, os.ErrNotExist) {
				t.Fatalf("unexpected child manifest: %v", err)
			}
		})
	}
}

func TestP04GenerationSnapshot(t *testing.T) {
	const recipe = `{"feature":"parent"}`
	for name, cause := range map[string]string{
		"valid": "", "directory": "regular file", "dangling": "regular file",
		"empty": "no current generation", "broken": "malformed manifest",
		"duplicate": "ambiguous", "trailing": "ambiguous", "alias": "ambiguous",
		"counter": "current_generation", "id": "generation_id",
		"patch": "patch_sha256", "recipe": "recipe_sha256",
		"missing patch": "missing post-apply.patch", "missing recipe": "missing apply-recipe.json",
	} {
		t.Run(name, func(t *testing.T) {
			s, in := snapshotFixture(t, store.Dependency{Slug: "first", Kind: "hard"}, store.Dependency{Slug: "parent", Kind: "hard"})
			snapshotParentFixture(t, s, "first", "")
			raw := snapshotParentFixture(t, s, "parent", recipe)
			path := s.PatchGenerationsPath("parent")
			switch name {
			case "valid":
				rows := snapshotRows(t, s, in)
				if len(rows) != 2 || rows[1].ParentGeneration != 2 || rows[1].ParentRecipeSHA256 != store.SHA256HexString(recipe) {
					t.Fatalf("dependencies: %+v", rows)
				}
				return
			case "directory", "dangling":
				if err := os.Remove(path); err != nil {
					t.Fatal(err)
				}
				if name == "directory" {
					if err := os.Mkdir(path, 0755); err != nil {
						t.Fatal(err)
					}
				} else if err := os.Symlink("absent", path); err != nil {
					t.Skip(err)
				}
			case "empty":
				mustWriteFile(t, path, `{"version":1,"feature":"parent","current_generation":0,"generations":[]}`)
			case "broken":
				mustWriteFile(t, path, "{")
			case "duplicate", "alias":
				key := "current_generation"
				if name == "alias" {
					key = "CURRENT_GENERATION"
				}
				mustWriteFile(t, path, `{"`+key+`":1,`+raw[1:])
			case "trailing":
				mustWriteFile(t, path, raw+"{}")
			case "counter":
				mustWriteFile(t, path, strings.Replace(raw, `"current_generation":2`, `"current_generation":1`, 1))
			case "id":
				mustWriteFile(t, path, strings.ReplaceAll(raw, `"generation_id":"pg_`, `"generation_id":"pg_0`))
			case "patch", "recipe", "missing patch", "missing recipe":
				file := "post-apply.patch"
				if strings.HasSuffix(name, "recipe") {
					file = "apply-recipe.json"
				}
				target := filepath.Join(filepath.Dir(path), file)
				if strings.HasPrefix(name, "missing") {
					if err := os.Remove(target); err != nil {
						t.Fatal(err)
					}
				} else {
					mustWriteFile(t, target, "different")
				}
			}
			prior := []byte(snapshotParentFixture(t, s, "child", ""))
			in.AllowMalformedManifest = true
			for _, staged := range []bool{false, true} {
				if staged {
					in.Kind = "reconcile"
					in.candidateStage = &operationCandidateGenerationStage{priorPresent: true, priorManifest: prior}
				}
				changed, err := AppendPatchGenerationForFeature(s, "child", in)
				if changed || err == nil || !strings.Contains(err.Error(), `hard parent "parent"`) || !strings.Contains(err.Error(), cause) {
					t.Fatalf("staged=%v: %v, %v", staged, changed, err)
				}
				if staged && in.candidateStage.manifest != nil {
					t.Fatal("partial candidate manifest")
				}
				if after, err := os.ReadFile(s.PatchGenerationsPath("child")); err != nil || !bytes.Equal(after, prior) {
					t.Fatalf("child history changed: %v", err)
				}
			}
		})
	}
}

func TestP08GenerationSnapshot(t *testing.T) {
	for _, kind := range []string{"soft", "supersedes"} {
		t.Run(kind, func(t *testing.T) {
			s, in := snapshotFixture(t, store.Dependency{Slug: "parent", Kind: kind})
			snapshotParentFixture(t, s, "parent", "")
			want := store.GenerationDependency{Slug: "parent", Kind: kind, ParentGeneration: 2, ParentPatchSHA256: store.SHA256HexString("current")}
			if rows := snapshotRows(t, s, in); !slices.Equal(rows, []store.GenerationDependency{want}) {
				t.Fatalf("edge changed: %+v", rows)
			}
			mustWriteFile(t, s.PatchGenerationsPath("parent"), "{")
			if changed, err := AppendPatchGenerationForFeature(s, "child", in); changed || err != nil {
				t.Fatalf("same-byte skip: %v, %v", changed, err)
			}
			in.Patch = "\n"
			warnings, err := os.CreateTemp(t.TempDir(), "warnings")
			if err != nil {
				t.Fatal(err)
			}
			defer warnings.Close()
			stderr := os.Stderr
			defer func() { os.Stderr = stderr }()
			os.Stderr = warnings
			changed, err := AppendPatchGenerationForFeature(s, "child", in)
			os.Stderr = stderr
			if kind == "supersedes" {
				if changed || err == nil || !strings.Contains(err.Error(), `supersedes parent "parent"`) {
					t.Fatalf("replacement: %v, %v", changed, err)
				}
				return
			}
			if !changed || err != nil {
				t.Fatalf("ordering hint blocked capture: %v, %v", changed, err)
			}
			if b, err := os.ReadFile(warnings.Name()); err != nil || !bytes.Contains(b, []byte(`soft parent "parent"`)) || !bytes.Contains(b, []byte("malformed manifest")) {
				t.Fatalf("missing soft diagnostic: %q, %v", b, err)
			}
			m, err := store.LoadPatchGenerations(s, "child")
			if err != nil || len(m.Generations) != 2 || !slices.Equal(m.Generations[1].Dependencies, []store.GenerationDependency{{Slug: "parent", Kind: "soft"}}) {
				t.Fatalf("ordering-only history: %+v, %v", m, err)
			}
		})
	}
}
