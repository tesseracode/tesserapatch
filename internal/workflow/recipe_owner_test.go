package workflow

import (
	"context"
	"encoding/json"
	"fmt"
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
	if _, err := replayRecipeOpsInShadow(s.Root, s.Root, "target", recipe); !recipereceipt.IsOwnerError(err) {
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

func TestRecipeOwnerBeforeCoverageBinding(t *testing.T) {
	s, in := rgaS5ReadFixture(t)
	snap := rgaS5ReadSnapshot(t, in)
	if a := AssessRecipeCoverage(s.Root, "s5", snap, nil); a.Rung != 6 {
		t.Fatalf("coverage control: %+v", a)
	}
	var recipe ApplyRecipe
	if err := json.Unmarshal(snap.Recipe.Bytes, &recipe); err != nil {
		t.Fatal(err)
	}
	recipe.Feature = "foreign"
	var err error
	snap.Recipe.Bytes, err = json.Marshal(recipe)
	if err != nil {
		t.Fatal(err)
	}
	if a := AssessRecipeCoverage(s.Root, "s5", snap, nil); a.Code != "recipe-coverage-recipe-changed" {
		t.Fatalf("stale binding control: %+v", a)
	}
	status, err := s.LoadFeatureStatus("s5")
	if err != nil {
		t.Fatal(err)
	}
	before := ownerTree(t, s.Root)
	_, warning, refusal, err := RecipeExecutePreflight(s.Root, "s5", status, snap)
	if !recipereceipt.IsOwnerError(err) || warning != "" || refusal != "" {
		t.Fatalf("binding preempted owner: warning=%q refusal=%q err=%v", warning, refusal, err)
	}
	ownerSameTree(t, before, ownerTree(t, s.Root))
}

type ownerProvider struct {
	calls     int
	raw       string
	responses []string
}

func (p *ownerProvider) Check(context.Context, provider.Config) (*provider.Health, error) {
	p.calls++
	return &provider.Health{}, nil
}
func (p *ownerProvider) Generate(context.Context, provider.Config, provider.GenerateRequest) (string, error) {
	p.calls++
	if len(p.responses) >= p.calls {
		return p.responses[p.calls-1], nil
	}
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
			before := ownerTree(t, s.Root)
			err := RunImplement(context.Background(), s, "demo", p, cfg)
			ownerSameTree(t, before, ownerTree(t, s.Root))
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

type ownerTreeEntry struct {
	info os.FileInfo
	data string
}

func ownerTree(t *testing.T, root string) map[string]ownerTreeEntry {
	t.Helper()
	tree := make(map[string]ownerTreeEntry)
	err := filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		entry := ownerTreeEntry{info: info}
		if info.Mode().IsRegular() {
			b, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			entry.data = string(b)
		} else if info.Mode()&os.ModeSymlink != 0 {
			entry.data, err = os.Readlink(path)
			if err != nil {
				return err
			}
		}
		tree[path] = entry
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return tree
}

func ownerSameTree(t *testing.T, before, after map[string]ownerTreeEntry) {
	t.Helper()
	for path, b := range before {
		a, ok := after[path]
		if !ok || b.data != a.data || b.info.Mode() != a.info.Mode() ||
			b.info.Size() != a.info.Size() || !b.info.ModTime().Equal(a.info.ModTime()) ||
			!os.SameFile(b.info, a.info) {
			t.Errorf("owner refusal changed %s", path)
		}
	}
	for path := range after {
		if _, ok := before[path]; !ok {
			t.Errorf("owner refusal created %s", path)
		}
	}
}

func TestRecipeOwnerGeneratedRetryNoWrites(t *testing.T) {
	for _, raw := range []string{
		`{"feature":"foreign","operations":[]}`,
		"```json\n{\"feature\":\"foreign\",\"operations\":[]}\n```",
		`{"feature":"foreign","feature":"demo","operations":[]}`,
		`{"feature":"demo","FEATURE":"demo","operations":[]}`,
	} {
		t.Run(raw, func(t *testing.T) {
			s, _, slug := s1ImplementFixture(t)
			cfg, err := s.LoadConfig()
			if err != nil {
				t.Fatal(err)
			}
			cfg.MaxRetries = 3
			if err := s.SaveConfig(cfg); err != nil {
				t.Fatal(err)
			}
			p := &ownerProvider{responses: []string{"not JSON", raw}, raw: `{"feature":"demo","operations":[]}`}
			before := ownerTree(t, s.Root)
			err = RunImplement(context.Background(), s, slug, p, provider.Config{
				Type: "openai-compatible", BaseURL: "http://unused.invalid", Model: "m",
			})
			if !recipereceipt.IsOwnerError(err) || p.calls != 2 {
				t.Fatalf("owner refusal retried or fell back: calls=%d err=%v", p.calls, err)
			}
			ownerSameTree(t, before, ownerTree(t, s.Root))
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

func TestRecipeOwnerGeneratedDiagnosticControls(t *testing.T) {
	valid := `{"feature":"demo","operations":[]}`
	for _, responses := range [][]string{{valid}, {"undecodable", valid}, {"undecodable", "still undecodable"}} {
		t.Run(strings.Join(responses, "/"), func(t *testing.T) {
			s, _, slug := s1ImplementFixture(t)
			cfg, err := s.LoadConfig()
			if err != nil {
				t.Fatal(err)
			}
			cfg.MaxRetries = len(responses) - 1
			if err := s.SaveConfig(cfg); err != nil {
				t.Fatal(err)
			}
			p := &ownerProvider{responses: responses}
			if err := RunImplement(context.Background(), s, slug, p, provider.Config{
				Type: "openai-compatible", BaseURL: "http://unused.invalid", Model: "m",
			}); err != nil {
				t.Fatal(err)
			}
			if p.calls != len(responses) {
				t.Fatalf("admitted retry count changed: %d", p.calls)
			}
			for i, raw := range responses {
				got, err := s.ReadFeatureFile(slug, fmt.Sprintf("artifacts/raw-implement-response-%d.txt", i+1))
				if err != nil || got != raw {
					t.Fatalf("admitted diagnostic lost: %q %v", got, err)
				}
			}
		})
	}
}

func TestRecipeOwnerDirectStatusRefusal(t *testing.T) {
	for _, raw := range []string{`{"slug":"foreign"}`, `{"slug":42}`, `{"slug":`} {
		t.Run(raw, func(t *testing.T) {
			s, _, slug := s1ImplementFixture(t)
			if err := os.WriteFile(filepath.Join(s.TpatchDir(), "features/demo/status.json"), []byte(raw), 0o644); err != nil {
				t.Fatal(err)
			}
			recipe := ApplyRecipe{Feature: slug, Operations: []RecipeOperation{
				{Type: "write-file", Path: "must-not-write", Content: "bad"},
			}}
			before := ownerTree(t, s.Root)
			for _, run := range []func(*store.Store, string, ApplyRecipe) RecipeExecResult{DryRunRecipe, ExecuteRecipe} {
				r := run(s, slug, recipe)
				if r.Success || r.Applied != 0 || len(r.Errors) != 1 {
					t.Fatalf("status refusal: %+v", r)
				}
			}
			ownerSameTree(t, before, ownerTree(t, s.Root))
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
