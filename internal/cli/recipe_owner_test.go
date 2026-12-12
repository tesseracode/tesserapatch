//go:build darwin || linux

package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/spf13/cobra"
	"github.com/tesseracode/tesserapatch/internal/gitutil"
	"github.com/tesseracode/tesserapatch/internal/patchobs"
	"github.com/tesseracode/tesserapatch/internal/store"
	"github.com/tesseracode/tesserapatch/internal/workflow"
)

func ownerWrite(t *testing.T, root, rel, data string) {
	t.Helper()
	p := filepath.Join(root, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(data), 0o644); err != nil {
		t.Fatal(err)
	}
}

func ownerStatus(t *testing.T, root, dir string, edit func(*store.FeatureStatus)) {
	t.Helper()
	p := ".tpatch/features/" + dir + "/status.json"
	b, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(p)))
	if err != nil {
		t.Fatal(err)
	}
	var st store.FeatureStatus
	if err := json.Unmarshal(b, &st); err != nil {
		t.Fatal(err)
	}
	edit(&st)
	b, err = json.Marshal(st)
	if err != nil {
		t.Fatal(err)
	}
	ownerWrite(t, root, p, string(b))
}

func TestRecipeOwnerCLIRefusals(t *testing.T) {
	routes := [][]string{
		{"apply", "demo"},
		{"apply", "demo", "--mode", "execute"},
		{"apply", "demo", "--dry-run"},
		{"implement", "demo", "--manual"},
		{"implement", "demo", "--skip-llm"},
		{"implement", "demo"},
		{"cycle", "demo"},
		{"cycle", "demo", "--skip-execute"},
		{"verify", "demo", "--json"},
		{"verify", "--all", "--json"},
	}
	for _, route := range routes {
		for _, owner := range []string{`"feature":"foreign"`, `"no-feature":true`, `"feature":"foreign","feature":"demo"`, `"feature":"demo","FEATURE":"demo"`} {
			t.Run(strings.Join(route, "-")+"/"+owner, func(t *testing.T) {
				dir, root := raFixture(t)
				ownerStatus(t, root, "demo", func(s *store.FeatureStatus) { s.State = store.StateApplied })
				ownerWrite(t, root, ".tpatch/features/demo/artifacts/apply-recipe.json", `{`+owner+`,"operations":[]}`)
				out, errout, code := raRun(t, dir, append(route, "--path", root)...)
				if code != 2 || out != "" || !strings.Contains(errout, "owner-mismatch") {
					t.Fatalf("exit %d stdout %q stderr %q", code, out, errout)
				}
			})
		}
	}
}

func TestRecipeOwnerCLIForeignSupersession(t *testing.T) {
	for _, stale := range []bool{false, true} {
		for _, sidecar := range []bool{false, true} {
			for _, route := range [][]string{{"apply", "demo"}, {"apply", "demo", "--dry-run"}, {"verify", "demo", "--json"}} {
				t.Run(strings.Join(route, "-")+map[bool]string{false: "/healthy", true: "/stale"}[stale]+map[bool]string{false: "/missing", true: "/passing"}[sidecar], func(t *testing.T) {
					dir, root := raFixture(t)
					ownerStatus(t, root, "demo", func(s *store.FeatureStatus) { s.State = store.StateApplied })
					raw := `{"feature":"foreign","operations":[{"type":"write-file","path":"a.txt","content":"different\n","preimage_hash":"sha256:` + store.SHA256HexString("hi\n") + `"}]}`
					ownerWrite(t, root, ".tpatch/features/demo/artifacts/apply-recipe.json", raw)
					ownerWrite(t, root, ".tpatch/features/foreign/status.json", `{"slug":"foreign","state":"applied"}`)
					succ := store.FeatureStatus{Slug: "successor", State: store.StateApplied, DependsOn: []store.Dependency{{Slug: "foreign", Kind: store.DependencyKindSupersedes}}}
					if stale {
						succ.State = store.StateBlocked
					}
					b, _ := json.Marshal(succ)
					ownerWrite(t, root, ".tpatch/features/successor/status.json", string(b))
					if sidecar {
						head, err := gitutil.HeadCommit(root)
						if err != nil {
							t.Fatal(err)
						}
						p := workflow.RecipeProvenance{BaseCommit: head, GeneratedAt: "2020-01-01T00:00:00Z"}
						hash := store.SHA256HexString(raw)
						p.RecipeSHA256 = &hash
						b, _ := json.Marshal(p)
						ownerWrite(t, root, ".tpatch/features/demo/artifacts/recipe-provenance.json", string(b))
					}
					// No C exists. Auto must refuse before packet preparation.
					out, errout, code := raRun(t, dir, append(route, "--path", root)...)
					if code != 2 || out != "" || !strings.Contains(errout, "owner-mismatch") || strings.Contains(errout, "downgraded") {
						t.Fatalf("exit %d stdout %q stderr %q", code, out, errout)
					}
				})
			}
		}
	}
}

func TestRecipeOwnerCLIStatusDirectory(t *testing.T) {
	for _, route := range [][]string{{"apply", "demo"}, {"apply", "demo", "--mode", "execute"}, {"apply", "demo", "--dry-run"}, {"implement", "demo", "--manual"}, {"implement", "demo"}, {"verify", "demo", "--json"}} {
		t.Run(strings.Join(route, "-"), func(t *testing.T) {
			dir, root := raFixture(t)
			ownerStatus(t, root, "demo", func(s *store.FeatureStatus) { s.Slug, s.State = "foreign", store.StateApplied })
			// The recipe agrees with status, not with the requested directory.
			ownerWrite(t, root, ".tpatch/features/demo/artifacts/apply-recipe.json", `{"feature":"foreign","operations":[]}`)
			out, errout, code := raRun(t, dir, append(route, "--path", root)...)
			if code != 2 || out != "" || !strings.Contains(errout, "owner-mismatch") {
				t.Fatalf("exit %d stdout %q stderr %q", code, out, errout)
			}
		})
	}
}

func TestRecipeOwnerCLIStatusAmbiguityAndClosure(t *testing.T) {
	for _, route := range [][]string{{"verify", "demo", "--json"}, {"verify", "--all", "--json"}, {"implement", "demo", "--skip-llm"}, {"apply", "demo"}} {
		t.Run(strings.Join(route, "-"), func(t *testing.T) {
			dir, root := raFixture(t)
			ownerWrite(t, root, ".tpatch/features/demo/status.json", `{"slug":"foreign","slug":"demo","state":"applied"}`)
			out, stderr, code := raRun(t, dir, append(route, "--path", root)...)
			if code != 2 || out != "" || !strings.Contains(stderr, "owner-mismatch") {
				t.Fatalf("ambiguous status: %d %q %q", code, out, stderr)
			}
		})
	}
	for _, route := range [][]string{{"verify", "demo", "--json"}, {"verify", "--all", "--json"}} {
		t.Run("closure-"+strings.Join(route, "-"), func(t *testing.T) {
			dir, root := raFixture(t)
			ownerStatus(t, root, "demo", func(s *store.FeatureStatus) {
				s.State = store.StateApplied
				s.DependsOn = []store.Dependency{{Slug: "parent", Kind: store.DependencyKindHard}}
			})
			ownerWrite(t, root, ".tpatch/features/parent/status.json", `{"slug":"parent","state":"applied"}`)
			ownerWrite(t, root, ".tpatch/features/parent/artifacts/apply-recipe.json", `{"feature":"foreign","operations":[]}`)
			// Aggregate verify must preflight the entire request before
			// persisting even the earlier, individually valid feature.
			ownerWrite(t, root, ".tpatch/features/aaa/status.json", `{"slug":"aaa","state":"applied"}`)
			ownerWrite(t, root, ".tpatch/features/aaa/artifacts/apply-recipe.json", `{"feature":"aaa","operations":[]}`)
			out, stderr, code := raRun(t, dir, append(route, "--path", root)...)
			if code != 2 || out != "" || !strings.Contains(stderr, "owner-mismatch") {
				t.Fatalf("closure: %d %q %q", code, out, stderr)
			}
		})
	}
}

func TestRecipeOwnerManualCapturedAndLegacyControls(t *testing.T) {
	for _, alias := range []string{"--manual", "--skip-llm"} {
		t.Run(alias, func(t *testing.T) {
			_, root := raFixture(t)
			raw := `{"feature":"demo","operations":[],"unrelated-legacy-key":true}`
			ownerWrite(t, root, ".tpatch/features/demo/artifacts/apply-recipe.json", raw)
			out, stderr, code := runCmdExit("implement", "demo", alias, "--path", root)
			if code != 0 || !strings.Contains(out, "advanced manually") {
				t.Fatalf("same-owner manual compatibility: %d %q %q", code, out, stderr)
			}
			s, err := store.Open(root)
			if err != nil {
				t.Fatal(err)
			}
			var publication workflow.CoveragePublicationInput
			hook := manualCheckpointHook(s, "demo", "implement", &publication)
			err = s.AdvanceStateManuallyWithCheckpoint("demo", "implement", func(c store.ManualCheckpoint) error {
				ownerWrite(t, root, ".tpatch/features/demo/artifacts/apply-recipe.json", `{"feature":"foreign","operations":[]}`)
				return hook(c)
			})
			if err != nil || string(publication.Recipe.Bytes) != raw {
				t.Fatalf("manual capture was reopened: %q %v", publication.Recipe.Bytes, err)
			}
		})
	}
	t.Run("no-gate-apply", func(t *testing.T) {
		_, root := raFixture(t)
		ownerWrite(t, root, ".tpatch/features/demo/artifacts/apply-recipe.json", `{"feature":"demo","operations":[{"type":"write-file","path":"a.txt","content":"legacy\n"}]}`)
		out, stderr, code := runCmdExit("apply", "demo", "--path", root)
		if code != 0 || !strings.Contains(out, "prepared") {
			t.Fatalf("no-gate no-sidecar no-C: %d %q %q", code, out, stderr)
		}
	})
	t.Run("absent-auto", func(t *testing.T) {
		_, root := raFixture(t)
		if err := os.Remove(filepath.Join(root, ".tpatch/features/demo/artifacts/apply-recipe.json")); err != nil {
			t.Fatal(err)
		}
		out, stderr, code := runCmdExit("apply", "demo", "--path", root)
		if code != 1 || !strings.Contains(out, "packet prepared") || !strings.Contains(stderr, "no recipe found") {
			t.Fatalf("released absent fallback: %d %q %q", code, out, stderr)
		}
	})
}

func TestRecipeOwnerCanonicalPatchOnly(t *testing.T) {
	fx := newUnapplyFixture(t, store.StateApplied)
	if _, stderr, code := runRJ("feature", "unapply", fx.slug, "--path", fx.dir); code != 0 {
		t.Fatalf("unapply: %d %s", code, stderr)
	}
	if err := fx.store.WriteArtifact(fx.slug, "apply-recipe.json", `{"feature":"foreign","operations":[]}`); err != nil {
		t.Fatal(err)
	}
	if out, stderr, code := runCmdExit("apply", fx.slug, "--path", fx.dir); code != 0 || !strings.Contains(out, "Canonical patch") {
		t.Fatalf("patch-only reapply acquired recipe owner prerequisite: %d %q %q", code, out, stderr)
	}
}

func TestRecipeOwnerApplyCapturedBytes(t *testing.T) {
	_, root := raFixture(t)
	s, err := store.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	raw := `{"feature":"demo","operations":[{"type":"write-file","path":"a.txt","content":"captured\n"}]}`
	ownerWrite(t, root, ".tpatch/features/demo/artifacts/apply-recipe.json", raw)
	snap := workflow.SnapshotRecipeCoverage(root, "demo")
	ownerWrite(t, root, ".tpatch/features/demo/artifacts/apply-recipe.json", `{"feature":"foreign","operations":[]}`)
	cmd := &cobra.Command{}
	cmd.SetOut(new(strings.Builder))
	cmd.SetErr(new(strings.Builder))
	result, err := runApplyExecuteCaptured(cmd, s, "demo", false, &snap)
	if err != nil || !result.Success {
		t.Fatalf("captured execute: %+v %v", result, err)
	}
	b, _ := os.ReadFile(filepath.Join(root, "a.txt"))
	if string(b) != "captured\n" {
		t.Fatalf("executed reopened recipe: %q", b)
	}
}

func TestRecipeOwnerManualRefusalOwesNoP6(t *testing.T) {
	dir, root := raFixture(t)
	ownerWrite(t, root, ".tpatch/features/demo/artifacts/apply-recipe.json", `{"feature":"foreign","operations":[]}`)
	calls := 0
	restore := patchobs.SetRecorder(rgaS4CLIRecorder(func(patchobs.Observation) { calls++ }))
	defer restore()
	_, _, code := raRun(t, dir, "implement", "demo", "--manual", "--path", root)
	if code != 2 || calls != 0 {
		t.Fatalf("refusal owed a producer event: exit %d events %d", code, calls)
	}
}

func TestRecipeOwnerStoreCheckpoint(t *testing.T) {
	dir, root := raFixture(t)
	s, err := store.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	ownerWrite(t, root, ".tpatch/features/demo/artifacts/apply-recipe.json", `{"feature":"foreign","operations":[]}`)
	before := raTree(t, dir)
	calls := 0
	err = s.AdvanceStateManuallyWithCheckpoint("demo", "implement", func(store.ManualCheckpoint) error {
		calls++
		return nil
	})
	if err == nil || !strings.Contains(err.Error(), "owner-mismatch") || calls != 0 {
		t.Fatalf("direct checkpoint: calls %d err %v", calls, err)
	}
	if err := s.AdvanceStateManually("demo", "implement"); err == nil || !strings.Contains(err.Error(), "owner-mismatch") {
		t.Fatalf("nil-hook store back door: %v", err)
	}
	raSameTree(t, before, raTree(t, dir))
}
