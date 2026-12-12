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

func ownerReconcileFixture(t *testing.T, slugs ...string) *store.Store {
	t.Helper()
	s, _, _ := s1ImplementFixture(t)
	for _, slug := range slugs {
		if slug != "demo" {
			if _, err := s.AddFeature(store.AddFeatureInput{Slug: slug, Title: slug, Request: slug}); err != nil {
				t.Fatal(err)
			}
		}
		if err := s.MarkFeatureState(slug, store.StateApplied, "apply", ""); err != nil {
			t.Fatal(err)
		}
		if err := s.WriteArtifact(slug, "apply-recipe.json", fmt.Sprintf(
			`{"feature":%q,"operations":[{"type":"write-file","path":"a.txt","content":"hi\n"}]}`, slug)); err != nil {
			t.Fatal(err)
		}
		if err := s.WriteArtifact(slug, "post-apply.patch",
			"diff --git a/a.txt b/a.txt\n--- a/a.txt\n+++ b/a.txt\n@@ -1 +1 @@\n-hi\n+not-present\n"); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(s.Root, "a.txt"), []byte("hi\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	gitAdd(t, s.Root, ".")
	gitCommit(t, s.Root, "reconcile owner fixture")
	return s
}

func TestRecipeOwnerReconcileControls(t *testing.T) {
	for _, recipe := range []string{"same-owner", "absent", "empty", "undecodable"} {
		t.Run(recipe, func(t *testing.T) {
			s := ownerReconcileFixture(t, "demo")
			switch recipe {
			case "absent":
				if err := os.Remove(filepath.Join(s.TpatchDir(), "features/demo/artifacts/apply-recipe.json")); err != nil {
					t.Fatal(err)
				}
			case "empty", "undecodable":
				raw := ""
				if recipe == "undecodable" {
					raw = "{"
				}
				if err := s.WriteArtifact("demo", "apply-recipe.json", raw); err != nil {
					t.Fatal(err)
				}
			}
			results, err := RunReconcile(context.Background(), s, []string{"demo"}, "HEAD", nil, provider.Config{}, ReconcileOptions{})
			if err != nil || len(results) != 1 {
				t.Fatalf("legacy control: results=%+v err=%v", results, err)
			}
			if recipe == "same-owner" {
				if results[0].Phase != "phase-2-operation-level" || results[0].Outcome != store.ReconcileBlocked {
					t.Fatalf("same-owner route changed: %+v", results[0])
				}
			} else if results[0].Phase != "phase-4-forward-apply-strict" || results[0].Outcome != store.ReconcileReapplied {
				t.Fatalf("patch-only route changed: %+v", results[0])
			}
		})
	}
}

func TestRecipeOwnerReconcileNoWrites(t *testing.T) {
	for _, enabled := range []bool{false, true} {
		for _, cumulative := range []bool{false, true} {
			for _, badStatus := range []bool{false, true} {
				t.Run(fmt.Sprintf("candidate=%v/cumulative=%v/status=%v", enabled, cumulative, badStatus), func(t *testing.T) {
					s := ownerReconcileFixture(t, "aaa", "demo")
					cfg, err := s.LoadConfig()
					if err != nil {
						t.Fatal(err)
					}

					cfg.OperationCandidateEnabled = enabled
					if err := s.SaveConfig(cfg); err != nil {
						t.Fatal(err)
					}
					if badStatus {
						status, err := s.LoadFeatureStatus("demo")
						if err != nil {
							t.Fatal(err)
						}
						status.Slug = "foreign"
						raw, err := json.Marshal(status)
						if err != nil {
							t.Fatal(err)
						}
						if err := os.WriteFile(filepath.Join(s.TpatchDir(), "features/demo/status.json"), raw, 0o644); err != nil {
							t.Fatal(err)
						}
					} else if err := s.WriteArtifact("demo", "apply-recipe.json",
						`{"feature":"foreign","operations":[{"type":"write-file","path":"a.txt","content":"hi\n"}]}`); err != nil {
						t.Fatal(err)
					}
					p := &ownerProvider{raw: "unused"}
					before := ownerTree(t, s.Root)
					results, err := RunReconcile(context.Background(), s, []string{"aaa", "demo"}, "HEAD", p,
						provider.Config{Type: "openai-compatible", BaseURL: "http://unused.invalid", Model: "m"},
						ReconcileOptions{CumulativeLegacy: cumulative})
					if !recipereceipt.IsOwnerError(err) || results != nil || p.calls != 0 {
						t.Fatalf("reconcile consumed foreign owner: results=%+v err=%v calls=%d", results, err, p.calls)
					}
					ownerSameTree(t, before, ownerTree(t, s.Root))
				})
			}
		}
	}
}

func ownerSetStatus(t *testing.T, s *store.Store, dir string, edit func(*store.FeatureStatus)) {
	t.Helper()
	st, err := s.LoadFeatureStatus(dir)
	if err != nil {
		t.Fatal(err)
	}
	edit(&st)
	raw, err := json.Marshal(st)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(s.TpatchDir(), "features", dir, "status.json"), raw, 0o644); err != nil {
		t.Fatal(err)
	}
}

// The DAG planner may add hard parents the input admission never saw,
// including a parent the default sweep dropped as superseded, and indexes
// decoded status slugs rather than directories.
func TestRecipeOwnerReconcileExpandedClosure(t *testing.T) {
	refusals := map[string]bool{
		"explicit-hard": true, "default-inactive-parent": true, "default-superseded-parent": true,
		"transitive-hard": true, "alias-claims-member": true, "alias-only-parent": true,
		"ambiguous-parent-status": true, "alias-without-expansion": true,
		"case-variant-parent": true, "alias-after-unrelated": true,
	}
	for _, scenario := range []string{
		"explicit-hard", "default-inactive-parent", "default-superseded-parent", "transitive-hard",
		"alias-claims-member", "alias-only-parent",
		"ambiguous-parent-status", "alias-without-expansion", "case-variant-parent", "alias-after-unrelated",
		"same-owner", "soft-excluded", "dag-disabled", "cumulative-excluded", "unrelated-alias",
	} {
		t.Run(scenario, func(t *testing.T) {
			s := ownerReconcileFixture(t, "demo", "parent", "grandparent")
			cfg, err := s.LoadConfig()
			if err != nil {
				t.Fatal(err)
			}
			cfg.FeaturesDependencies = scenario != "dag-disabled"
			if err := s.SaveConfig(cfg); err != nil {
				t.Fatal(err)
			}
			kind := store.DependencyKindHard
			if scenario == "soft-excluded" {
				kind = store.DependencyKindSoft
			}
			ownerSetStatus(t, s, "demo", func(st *store.FeatureStatus) {
				st.DependsOn = []store.Dependency{{Slug: "parent", Kind: kind}}
			})
			for _, dir := range []string{"parent", "grandparent"} {
				ownerSetStatus(t, s, dir, func(st *store.FeatureStatus) { st.State = store.StateImplementing })
			}
			foreign := ""
			switch scenario {
			case "explicit-hard", "default-inactive-parent", "soft-excluded", "dag-disabled", "cumulative-excluded":
				foreign = "parent"
			case "transitive-hard":
				ownerSetStatus(t, s, "parent", func(st *store.FeatureStatus) {
					st.DependsOn = []store.Dependency{{Slug: "grandparent", Kind: store.DependencyKindHard}}
				})
				foreign = "grandparent"
			case "default-superseded-parent":
				ownerSetStatus(t, s, "parent", func(st *store.FeatureStatus) { st.State = store.StateApplied })
				ownerSetStatus(t, s, "demo", func(st *store.FeatureStatus) {
					st.DependsOn = append(st.DependsOn, store.Dependency{Slug: "parent", Kind: store.DependencyKindSupersedes})
				})
				foreign = "parent"
			case "alias-claims-member", "unrelated-alias":
				claim := map[string]string{"alias-claims-member": "parent", "unrelated-alias": "elsewhere"}[scenario]
				ownerSetStatus(t, s, "grandparent", func(st *store.FeatureStatus) { st.Slug = claim })
			case "alias-only-parent":
				ownerSetStatus(t, s, "grandparent", func(st *store.FeatureStatus) { st.Slug = "parent" })
				if err := os.RemoveAll(filepath.Join(s.TpatchDir(), "features", "parent")); err != nil {
					t.Fatal(err)
				}
			case "ambiguous-parent-status":
				// The planner decodes "parent" and the recipe matches; only
				// checking the raw status owner can distinguish this case.
				status := `{"slug":"parent","Slug":"parent","state":"implementing"}`
				if err := s.WriteFeatureFile("parent", "status.json", status); err != nil {
					t.Fatal(err)
				}
			case "alias-without-expansion":
				ownerSetStatus(t, s, "demo", func(st *store.FeatureStatus) { st.DependsOn = nil })
				ownerSetStatus(t, s, "grandparent", func(st *store.FeatureStatus) { st.Slug = "demo" })
			case "case-variant-parent":
				dirs := filepath.Join(s.TpatchDir(), "features")
				// Use a distinct intermediate name even on case-insensitive volumes.
				tmp := filepath.Join(dirs, "renamed-parent")
				if err := os.Rename(filepath.Join(dirs, "parent"), tmp); err != nil {
					t.Fatal(err)
				}
				if err := os.Rename(tmp, filepath.Join(dirs, "PARENT")); err != nil {
					t.Fatal(err)
				}
			case "alias-after-unrelated":
				if _, err := s.AddFeature(store.AddFeatureInput{Slug: "zzz", Title: "zzz", Request: "zzz"}); err != nil {
					t.Fatal(err)
				}
				ownerSetStatus(t, s, "grandparent", func(st *store.FeatureStatus) { st.Slug = "elsewhere" })
				ownerSetStatus(t, s, "zzz", func(st *store.FeatureStatus) { st.Slug = "parent" })
			}
			if foreign != "" {
				if err := s.WriteArtifact(foreign, "apply-recipe.json",
					`{"feature":"foreign","operations":[{"type":"write-file","path":"a.txt","content":"hi\n"}]}`); err != nil {
					t.Fatal(err)
				}
			}
			var args []string
			if !strings.HasPrefix(scenario, "default-") {
				args = []string{"demo"}
			}
			cumulative := scenario == "cumulative-excluded"
			p := &ownerProvider{raw: "unused"}
			before := ownerTree(t, s.Root)
			effective, admissionErr := EffectiveReconcileSlugs(s, args, cumulative)
			ownerSameTree(t, before, ownerTree(t, s.Root))
			results, err := RunReconcile(context.Background(), s, args, "HEAD", p,
				provider.Config{Type: "openai-compatible", BaseURL: "http://unused.invalid", Model: "m"},
				ReconcileOptions{CumulativeLegacy: cumulative})
			if refusals[scenario] {
				if !recipereceipt.IsOwnerError(admissionErr) || !recipereceipt.IsOwnerError(err) || results != nil || p.calls != 0 {
					t.Fatalf("expanded member not refused before work: effective=%v admission=%v err=%v results=%d calls=%d",
						effective, admissionErr, err, len(results), p.calls)
				}
				ownerSameTree(t, before, ownerTree(t, s.Root))
				return
			}
			want := []string{"demo"}
			if scenario == "same-owner" || scenario == "unrelated-alias" {
				want = []string{"parent", "demo"}
			}
			if admissionErr != nil || err != nil || fmt.Sprint(effective) != fmt.Sprint(want) || len(results) != len(want) {
				t.Fatalf("control: effective=%v admission=%v err=%v results=%d want=%v", effective, admissionErr, err, len(results), want)
			}
		})
	}
}
