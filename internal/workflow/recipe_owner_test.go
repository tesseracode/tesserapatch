package workflow

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tesseracode/tesserapatch/internal/provider"
	"github.com/tesseracode/tesserapatch/internal/recipereceipt"
	"github.com/tesseracode/tesserapatch/internal/store"
)

func TestRecipeOwnerDirectBoundaries(t *testing.T) {
	s := slice2Store(t)
	recipe := ApplyRecipe{Feature: "foreign", Operations: []RecipeOperation{
		{Type: "write-file", Path: "untouched.txt", Content: "must not write"},
	}}
	raw, _ := json.Marshal(recipe)
	if _, err := LoadRecipeBytes("target", raw, nil); !recipereceipt.IsOwnerError(err) {
		t.Fatalf("loader: %v", err)
	}
	if _, err := LoadRecipeBytes("target", nil, os.ErrNotExist); recipereceipt.IsOwnerError(err) || err == nil {
		t.Fatalf("true absence conflated with owner: %v", err)
	}
	for _, run := range []func(*store.Store, string, ApplyRecipe) RecipeExecResult{DryRunRecipe, ExecuteRecipe} {
		r := run(s, "target", recipe)
		if r.Success || r.Applied != 0 || len(r.Warnings) != 0 || len(r.Errors) != 1 || !strings.Contains(r.Errors[0], "owner-mismatch") {
			t.Fatalf("direct execution: %+v", r)
		}
	}
	calls := 0
	r := executeRecipeWithOperation(s, "target", recipe, func(*store.Store, string, RecipeOperation) error {
		calls++
		return nil
	})
	if calls != 0 || r.Success {
		t.Fatal("owner refusal reached execution")
	}
	if _, err := os.Stat(filepath.Join(s.Root, "untouched.txt")); !os.IsNotExist(err) {
		t.Fatal("owner refusal wrote product")
	}
	if _, err := replayRecipeOpsInShadow(s.Root, "target", recipe); !recipereceipt.IsOwnerError(err) {
		t.Fatalf("direct shadow replay: %v", err)
	}
	snap := RecipeCoverageSnapshot{Recipe: RecipeArtifactRead{Exists: true, Bytes: raw}}
	_, warning, refusal, err := RecipeExecutePreflight(s.Root, "target", store.FeatureStatus{Slug: "target"}, snap)
	if !recipereceipt.IsOwnerError(err) || warning != "" || refusal != "" {
		t.Fatalf("no-C preflight lost typed error: %q %q %v", warning, refusal, err)
	}
	recipe.Feature = "target"
	raw, _ = json.Marshal(recipe)
	snap.Recipe.Bytes = raw
	_, _, _, err = RecipeExecutePreflight(s.Root, "target", store.FeatureStatus{Slug: "foreign"}, snap)
	if !recipereceipt.IsOwnerError(err) {
		t.Fatalf("status owner became authority: %v", err)
	}
	if r := ExecuteRecipe(s, "target", recipe); !r.Success {
		t.Fatalf("same-owner no-gate control: %+v", r)
	}
}

type ownerProvider struct {
	calls int
	raw   string
}

func (p *ownerProvider) Check(context.Context, provider.Config) (*provider.Health, error) {
	p.calls++
	return &provider.Health{}, nil
}
func (p *ownerProvider) Generate(context.Context, provider.Config, provider.GenerateRequest) (string, error) {
	p.calls++
	return p.raw, nil
}

func TestRecipeOwnerGenerated(t *testing.T) {
	for _, existing := range []bool{false, true} {
		t.Run(map[bool]string{true: "existing-before-provider", false: "response-before-write"}[existing], func(t *testing.T) {
			s := setupVerifyFeature(t, "demo")
			raw := `{"feature":"foreign","operations":[{"type":"ensure-directory","path":"out"}]}`
			if existing {
				if err := s.WriteArtifact("demo", "apply-recipe.json", raw); err != nil {
					t.Fatal(err)
				}
			} else {
				if err := os.Remove(filepath.Join(s.Root, ".tpatch/features/demo/artifacts/apply-recipe.json")); err != nil && !os.IsNotExist(err) {
					t.Fatal(err)
				}
			}
			status, _ := s.ReadFeatureFile("demo", "status.json")
			index, _ := os.ReadFile(filepath.Join(s.TpatchDir(), "FEATURES.md"))
			p := &ownerProvider{raw: raw}
			cfg := provider.Config{Type: "openai-compatible", BaseURL: "http://unused.invalid", Model: "m"}
			err := RunImplement(context.Background(), s, "demo", p, cfg)
			if !recipereceipt.IsOwnerError(err) {
				t.Fatalf("generated owner: %v (calls %d)", err, p.calls)
			}
			if existing && p.calls != 0 || !existing && p.calls != 1 {
				t.Fatalf("provider calls %d", p.calls)
			}
			after, _ := s.ReadFeatureFile("demo", "status.json")
			afterIndex, _ := os.ReadFile(filepath.Join(s.TpatchDir(), "FEATURES.md"))
			if status != after || string(index) != string(afterIndex) {
				t.Fatal("owner refusal changed checkpoint")
			}
			for _, file := range []string{"recipe-provenance.json", "recipe-coverage.json", "recipe-capture-event.json"} {
				if _, err := s.ReadFeatureFile("demo", "artifacts/"+file); !os.IsNotExist(err) {
					t.Fatalf("unexpected %s: %v", file, err)
				}
			}
			got, err := s.ReadFeatureFile("demo", "artifacts/apply-recipe.json")
			if existing && (err != nil || got != raw) || !existing && !os.IsNotExist(err) {
				t.Fatalf("recipe changed: %q %v", got, err)
			}
		})
	}
}

func TestRecipeOwnerGeneratedRawControl(t *testing.T) {
	for _, raw := range []string{"undecodable raw response", `{"feature":"foreign","operations":42}`} {
		t.Run(raw, func(t *testing.T) {
			s, _, slug := s1ImplementFixture(t)
			old := implementRecipeContentHook
			implementRecipeContentHook = func(string) string { return raw }
			t.Cleanup(func() { implementRecipeContentHook = old })
			if err := RunImplement(context.Background(), s, slug, nil, provider.Config{}); err != nil {
				t.Fatal(err)
			}
			got, err := s.ReadFeatureFile(slug, "artifacts/apply-recipe.json")
			if err != nil || got != raw {
				t.Fatalf("raw producer changed: %q %v", got, err)
			}
			if c := rgaS4ReadCoverage(t, s, slug); c.RecipeDecodable || !c.RecipePresent {
				t.Fatalf("raw P6 changed: %+v", c)
			}
		})
	}
}

func TestRecipeOwnerVerifyCaptureAndClosure(t *testing.T) {
	for _, member := range []string{"leaf", "mid", "root"} {
		t.Run(member, func(t *testing.T) {
			s := setupVerifyFeature(t, "scratch")
			_, _, leaf := addChain(t, s)
			writeIntent(t, s, leaf)
			raw := `{"feature":"foreign","operations":[]}`
			if err := s.WriteArtifact(member, "apply-recipe.json", raw); err != nil {
				t.Fatal(err)
			}
			ctx := newVerifyRunContext(s)
			defer ctx.closeA3()
			// The replacement cannot hide the foreign captured owner.
			if err := s.WriteArtifact(member, "apply-recipe.json", `{"feature":"`+member+`","operations":[]}`); err != nil {
				t.Fatal(err)
			}
			rep, err := runVerifyWithContext(s, leaf, VerifyOptions{}, ctx)
			if rep != nil || !recipereceipt.IsOwnerError(err) {
				t.Fatalf("captured closure owner: %+v %v", rep, err)
			}
			st, _ := s.LoadFeatureStatus(leaf)
			if st.Verify != nil {
				t.Fatal("owner-refused verify persisted")
			}
			entry := ctx.inv.Entry(member)
			if _, err := loadParentRecipeFromInventory(member, entry); !recipereceipt.IsOwnerError(err) {
				t.Fatalf("direct member loader: %v", err)
			}
			if got := evaluateMemberV10(ctx, member, entry, leaf); !got.blocked {
				t.Fatalf("materialized member consumed foreign owner: %+v", got)
			}
			ctx.overlapNested = true
			if rep, err := runVerifyWithContext(s, leaf, VerifyOptions{NoWrite: true}, ctx); rep != nil || !recipereceipt.IsOwnerError(err) {
				t.Fatalf("nested verify: %+v %v", rep, err)
			}
		})
	}
}

func TestRecipeOwnerNestedRefusalLatches(t *testing.T) {
	s := setupVerifyFeature(t, "scratch")
	_, _, leaf := addChain(t, s)
	if err := s.WriteArtifact(leaf, "apply-recipe.json", `{"feature":"foreign","operations":[]}`); err != nil {
		t.Fatal(err)
	}
	ctx := newVerifyRunContext(s)
	defer ctx.closeA3()
	if nested := ctx.sameRunDescendantVerify(s, leaf); nested.passed {
		t.Fatal("foreign nested recipe passed")
	}
	if !recipereceipt.IsOwnerError(ctx.recipeOwnerErr) {
		t.Fatalf("nested owner error lost: %v", ctx.recipeOwnerErr)
	}
	rep, err := runVerifyWithContext(s, "scratch", VerifyOptions{}, ctx)
	if rep != nil || !recipereceipt.IsOwnerError(err) {
		t.Fatalf("enclosing run swallowed nested refusal: %+v %v", rep, err)
	}
	st, err := s.LoadFeatureStatus("scratch")
	if err != nil || st.Verify != nil {
		t.Fatalf("enclosing run persisted: %+v %v", st.Verify, err)
	}
}
