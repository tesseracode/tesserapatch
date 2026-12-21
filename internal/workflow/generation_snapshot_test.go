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

	"github.com/tesseracode/tesserapatch/internal/recipereceipt"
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
		"null patch": "patch_sha256", "null recipe": "recipe_sha256",
		"limit": "limit-exceeded", "link": "regular file", "alias path": "ambiguous spelling",
	} {
		t.Run(name, func(t *testing.T) {
			s, in := snapshotFixture(t, store.Dependency{Slug: "first", Kind: "hard"}, store.Dependency{Slug: "parent", Kind: "hard"})
			snapshotParentFixture(t, s, "first", "")
			raw := snapshotParentFixture(t, s, "parent", recipe)
			path := s.PatchGenerationsPath("parent")
			_, original, err := LoadGenerationStatus(s, "child")
			if err != nil {
				t.Fatal(err)
			}
			if err := PreflightGenerationDependencies(s, "child", original); err != nil {
				t.Fatal(err)
			}
			switch name {
			case "valid":
				rows := snapshotRows(t, s, in)
				if len(rows) != 2 || rows[1].ParentGeneration != 2 || rows[1].ParentRecipeSHA256 != store.SHA256HexString(recipe) {
					t.Fatalf("dependencies: %+v", rows)
				}
				return
			case "limit":
				if err := os.Truncate(path, recipereceipt.MaxFileBytes+1); err != nil {
					t.Fatal(err)
				}
			case "alias path":
				if err := os.Rename(path, filepath.Join(filepath.Dir(path), "Patch-Generations.json")); err != nil {
					t.Fatal(err)
				}
			case "directory", "dangling", "link":
				if err := os.Remove(path); err != nil {
					t.Fatal(err)
				}
				if name == "directory" {
					if err := os.Mkdir(path, 0755); err != nil {
						t.Fatal(err)
					}
				} else {
					if name == "link" {
						mustWriteFile(t, filepath.Join(filepath.Dir(path), "target"), raw)
					}
					if err := os.Symlink("target", path); err != nil {
						t.Skip(err)
					}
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
			case "patch", "recipe", "null patch", "null recipe":
				digest := store.SHA256HexString("current")
				if strings.HasSuffix(name, "recipe") {
					digest = store.SHA256HexString(recipe)
				}
				value := `"` + strings.Repeat("A", 64) + `"`
				if strings.HasPrefix(name, "null") {
					value = "null"
				}
				mustWriteFile(t, path, strings.ReplaceAll(raw, `"`+digest+`"`, value))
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
				var parentErr *GenerationParentError
				if !errors.As(err, &parentErr) || parentErr.Slug != "parent" || parentErr.Kind != "hard" {
					t.Fatalf("missing parent context: %v", err)
				}
				switch name {
				case "limit":
					if recipereceipt.CodeOf(err) != recipereceipt.CodeLimitExceeded || errors.Is(err, store.ErrMalformedManifest) {
						t.Fatalf("lost limit cause: %v", err)
					}

				case "directory", "dangling", "link", "alias path":
					if !errors.Is(err, os.ErrInvalid) || errors.Is(err, store.ErrMalformedManifest) {
						t.Fatalf("lost path cause: %v", err)
					}
				case "duplicate", "trailing", "alias":
					if recipereceipt.CodeOf(err) != recipereceipt.CodeSubjectAmbiguous {
						t.Fatalf("lost subject refusal: %v", err)
					}
				default:
					if !errors.Is(err, store.ErrMalformedManifest) {
						t.Fatalf("lost malformed cause: %v", err)
					}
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

func TestP04GenerationSnapshotPublicationLimit(t *testing.T) {
	s, in := snapshotFixture(t)
	in.Reason = strings.Repeat("x", recipereceipt.MaxFileBytes)
	for _, staged := range []bool{false, true} {
		if staged {
			in.Kind = "reconcile"
			in.candidateStage = &operationCandidateGenerationStage{}
		}
		changed, err := AppendPatchGenerationForFeature(s, "child", in)
		if changed || err == nil || recipereceipt.CodeOf(err) != recipereceipt.CodeLimitExceeded {
			t.Fatalf("staged=%v: changed=%v, expected publication limit, got %v", staged, changed, err)
		}
		if staged && in.candidateStage.manifest != nil {
			t.Fatal("oversized candidate staged")
		}
		if _, err := os.Stat(s.PatchGenerationsPath("child")); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("unexpected child history: %v", err)
		}
	}
}

func TestP04GenerationSnapshotChildLimit(t *testing.T) {
	s, in := snapshotFixture(t)
	path := s.PatchGenerationsPath("child")
	mustWriteFile(t, path, "{")
	if err := os.Truncate(path, recipereceipt.MaxFileBytes+1); err != nil {
		t.Fatal(err)
	}
	in.AllowMalformedManifest = true
	changed, err := AppendPatchGenerationForFeature(s, "child", in)
	var parentErr *GenerationParentError
	if changed || recipereceipt.CodeOf(err) != recipereceipt.CodeLimitExceeded || errors.Is(err, store.ErrMalformedManifest) || errors.As(err, &parentErr) {
		t.Fatalf("child limit must not be skipped or blamed on parent: %v, %v", changed, err)
	}
}

func TestP08GenerationSnapshot(t *testing.T) {
	for _, kind := range []string{"soft", "supersedes"} {
		t.Run(kind, func(t *testing.T) {
			provenance := ""
			if kind == "soft" {
				provenance = strings.Repeat("a", 40)
			}
			s, in := snapshotFixture(t, store.Dependency{Slug: "parent", Kind: kind, SatisfiedBy: provenance})
			snapshotParentFixture(t, s, "parent", "")
			want := store.GenerationDependency{Slug: "parent", Kind: kind, SatisfiedBy: provenance, ParentGeneration: 2, ParentPatchSHA256: store.SHA256HexString("current")}
			if rows := snapshotRows(t, s, in); !slices.Equal(rows, []store.GenerationDependency{want}) {
				t.Fatalf("edge changed: %+v", rows)
			}
			mustWriteFile(t, s.PatchGenerationsPath("parent"), "{")
			if changed, err := AppendPatchGenerationForFeature(s, "child", in); changed || err != nil {
				t.Fatalf("same-byte skip: %v, %v", changed, err)
			}
			in.Patch = "\n"
			prior, err := os.ReadFile(s.PatchGenerationsPath("child"))
			if err != nil {
				t.Fatal(err)
			}
			var warnings bytes.Buffer
			in.Warnings = &warnings
			changed, err := AppendPatchGenerationForFeature(s, "child", in)
			if kind == "supersedes" {
				if changed || err == nil || !strings.Contains(err.Error(), `supersedes parent "parent"`) {
					t.Fatalf("replacement: %v, %v", changed, err)
				}
				if after, err := os.ReadFile(s.PatchGenerationsPath("child")); err != nil || !bytes.Equal(after, prior) {
					t.Fatalf("replacement changed history: %v", err)
				}
				return
			}
			if !changed || err != nil {
				t.Fatalf("ordering hint blocked capture: %v, %v", changed, err)
			}
			if b := warnings.String(); !strings.Contains(b, `soft parent "parent"`) || !strings.Contains(b, "malformed manifest") {
				t.Fatalf("missing soft diagnostic: %q", b)
			}
			m, err := store.LoadPatchGenerations(s, "child")
			if err != nil || len(m.Generations) != 2 || !slices.Equal(m.Generations[1].Dependencies, []store.GenerationDependency{{Slug: "parent", Kind: "soft", SatisfiedBy: provenance}}) {
				t.Fatalf("ordering-only history: %+v, %v", m, err)
			}
		})
	}
}
