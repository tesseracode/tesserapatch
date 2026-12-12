package workflow

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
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
