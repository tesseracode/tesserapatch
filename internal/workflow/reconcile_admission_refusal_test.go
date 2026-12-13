package workflow

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tesseracode/tesserapatch/internal/gitutil"
	"github.com/tesseracode/tesserapatch/internal/provider"
	"github.com/tesseracode/tesserapatch/internal/receiptslot"
	"github.com/tesseracode/tesserapatch/internal/recipereceipt"
	"github.com/tesseracode/tesserapatch/internal/store"
)

// laneOnResolveProvider opens a pending recipe lane during the resolver's
// provider call, so the resolver's next store write meets the barrier.
type laneOnResolveProvider struct {
	scriptedProvider
	t    *testing.T
	root string
}

func (p *laneOnResolveProvider) Generate(ctx context.Context, cfg provider.Config, req provider.GenerateRequest) (string, error) {
	if strings.Contains(req.UserPrompt, "# File: shared.txt") {
		txn := filepath.Join(p.root, filepath.FromSlash(recipereceipt.RecipeLaneRoot), "feature", "recipe-txn")
		if err := os.MkdirAll(txn, 0o755); err != nil {
			p.t.Error(err)
		}
		if err := os.WriteFile(filepath.Join(txn, "journal.json"), []byte("{}"), 0o600); err != nil {
			p.t.Error(err)
		}
	}
	return p.scriptedProvider.Generate(ctx, cfg, req)
}

// reconcileRefusalState is what a refused reconcile must leave alone:
// the feature's status and reconcile artifacts, upstream.lock, the real
// tree's conflicted file and the index.
func reconcileRefusalState(t *testing.T, s *store.Store, slug string) map[string]string {
	t.Helper()
	out := map[string]string{}
	feature := filepath.Join(".tpatch", "features", slug)
	for _, rel := range []string{
		filepath.Join(feature, "status.json"),
		filepath.Join(feature, "artifacts", "reconcile-session.json"),
		filepath.Join(feature, "artifacts", "reconcile.md"),
		filepath.Join(feature, "reconciliation"),
		filepath.Join(".tpatch", "upstream.lock"),
		"shared.txt",
		filepath.Join(".git", "index"),
	} {
		path := filepath.Join(s.Root, rel)
		info, err := os.Stat(path)
		switch {
		case os.IsNotExist(err):
			out[rel] = "absent"
		case err != nil:
			t.Fatal(err)
		case info.IsDir():
			entries, err := os.ReadDir(path)
			if err != nil {
				t.Fatal(err)
			}
			names := make([]string, 0, len(entries))
			for _, entry := range entries {
				names = append(names, entry.Name())
			}
			out[rel] = "dir:" + strings.Join(names, ",")
		default:
			body, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			out[rel] = string(body)
		}
	}
	return out
}

// A slot or barrier refusal met during `reconcile --resolve` stops the
// run with its own exit code. It must not be folded into a blocked
// result that persists feature state and lets the CLI exit 0. A feature
// reconciled earlier keeps what it persisted; a later one is not run.
func TestReconcileAutoApplyAdmissionRefusalStopsRun(t *testing.T) {
	for _, tc := range []struct {
		name     string
		scenario string
		apply    bool
	}{
		{"accept-slot-alias", "accept-slot-alias", true},
		{"resolver-barrier", "resolver-barrier", true},
		{"resolver-barrier-resolve-only", "resolver-barrier", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, slug := buildConflictFixture(t)
			t.Cleanup(func() { _ = gitutil.PruneAllShadows(s.Root, slug) })
			// Upstream adopts the earlier feature's change, so reconciling
			// it persists an upstreamed outcome before the refusal.
			writeFile(t, filepath.Join(s.Root, "earlier.txt"), []byte("adopted\n"))
			mustGit(t, s.Root, "add", "--", "earlier.txt")
			mustGit(t, s.Root, "commit", "-m", "upstream adopts earlier")
			earlierPatch := mustGit(t, s.Root, "diff", "HEAD~1", "HEAD") + "\n"
			for _, title := range []string{"Earlier", "Later"} {
				if _, err := s.AddFeature(store.AddFeatureInput{Title: title, Request: "r"}); err != nil {
					t.Fatal(err)
				}
				name := strings.ToLower(title)
				if err := s.MarkFeatureState(name, store.StateApplied, "apply", ""); err != nil {
					t.Fatal(err)
				}
				if err := s.WriteArtifact(name, "post-apply.patch", earlierPatch); err != nil {
					t.Fatal(err)
				}
			}
			// A remote-tracking upstream makes an unrefused run write
			// upstream.lock, so the test can see that this one does not.
			mustGit(t, s.Root, "update-ref", "refs/remotes/origin/main", "HEAD")
			cfg := provider.Config{Type: "openai-compatible", BaseURL: "http://x", Model: "m", AuthEnv: "X"}
			scripted := scriptedProvider{
				responses: []string{`{"verdict":"unclear"}`},
				keyed:     map[string]string{"shared.txt": "a\nB-merged\nc\n"},
			}
			var prov provider.Provider = &scripted
			calls := func() int { return scripted.calls }
			if tc.scenario == "accept-slot-alias" {
				slot := filepath.Join(s.TpatchDir(), "features", slug, filepath.FromSlash(receiptslot.FeatureRelPath(receiptslot.ManualKind)))
				if err := os.MkdirAll(filepath.Dir(slot), 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.Link(filepath.Join(s.Root, "shared.txt"), slot); err != nil {
					t.Skipf("hard links unavailable: %v", err)
				}
			} else {
				lane := &laneOnResolveProvider{scriptedProvider: scripted, t: t, root: s.Root}
				prov = lane
				calls = func() int { return lane.calls }
			}
			before := reconcileRefusalState(t, s, slug)
			laterBefore := reconcileRefusalState(t, s, "later")
			results, err := RunReconcile(context.Background(), s, []string{"earlier", slug, "later"}, "origin/main", prov, cfg, ReconcileOptions{Resolve: true, Apply: tc.apply})
			if results != nil {
				t.Errorf("refused run returned results: %+v", results)
			}
			switch tc.scenario {
			case "accept-slot-alias":
				refusal, ok := recipereceipt.AsSlotProtectedError(err)
				if !ok || refusal.Exit() != 2 || refusal.Feature != slug || refusal.Kind != receiptslot.ManualKind || !refusal.Alias {
					t.Fatalf("want typed slot alias refusal, got %v", err)
				}
			case "resolver-barrier":
				barrier, ok := recipereceipt.AsBarrierError(err)
				if !ok || barrier.Refusal.Exit != 2 {
					t.Fatalf("want typed barrier refusal, got %v", err)
				}
			}
			if !strings.HasPrefix(err.Error(), `reconcile "feature": `) {
				t.Errorf("refusal lost its feature context: %v", err)
			}
			if calls() < 1 {
				t.Fatalf("fixture did not reach the resolver: calls=%d", calls())
			}
			if changes := diffStates(before, reconcileRefusalState(t, s, slug)); changes != "" {
				t.Fatalf("refused run persisted state: %s", changes)
			}
			if changes := diffStates(laterBefore, reconcileRefusalState(t, s, "later")); changes != "" {
				t.Fatalf("refused run reconciled a later feature: %s", changes)
			}
			earlier, statusErr := s.LoadFeatureStatus("earlier")
			if statusErr != nil || earlier.LastCommand != "reconcile" || earlier.State != store.StateUpstreamMerged {
				t.Fatalf("earlier feature lost what it persisted: %+v %v", earlier, statusErr)
			}
			shadows, globErr := filepath.Glob(filepath.Join(s.Root, ".tpatch", "shadow", slug+"-*"))
			if globErr != nil || len(shadows) != 1 {
				t.Fatalf("refused run must preserve the resolver's shadow: %q %v", shadows, globErr)
			}
		})
	}
}

func diffStates(before, after map[string]string) string {
	var changes []string
	for key, value := range before {
		if after[key] != value {
			changes = append(changes, key)
		}
	}
	return strings.Join(changes, ", ")
}

func TestRecipeAdmissionRefusalPreservesPublicationClassification(t *testing.T) {
	causes := map[string]error{
		"slot":    &recipereceipt.SlotProtectedError{Target: "coverage", Alias: true},
		"slot-io": &recipereceipt.SlotProtectedError{Target: "coverage", Err: os.ErrPermission},
		"barrier": &recipereceipt.BarrierError{Refusal: &recipereceipt.Refusal{
			Code: recipereceipt.CodeRecoveryRequired, Exit: recipereceipt.ExitPolicy,
		}},
	}
	for name, cause := range causes {
		t.Run(name, func(t *testing.T) {
			if !isRecipeAdmissionRefusal(fmt.Errorf("pre-write: %w", cause)) {
				t.Fatal("ordinary admission refusal was lost")
			}
			for _, publication := range []error{ErrCoveragePublication, ErrOperationCandidatePersistence, ErrAcceptAfterWrite} {
				for _, wrapped := range []error{
					fmt.Errorf("post-write: %w: %w", publication, cause),
					errors.Join(publication, cause),
				} {
					if isRecipeAdmissionRefusal(wrapped) {
						t.Errorf("publication failure classified as pre-write admission: %v", wrapped)
					}
				}
			}
		})
	}
}

func TestReconcileAutoApplyPublicationSlotRefusalKeepsRecovery(t *testing.T) {
	for _, artifact := range []string{"recipe-capture-event.json", "recipe-coverage.json"} {
		t.Run(artifact, func(t *testing.T) {
			s, slug := buildConflictFixture(t)
			t.Cleanup(func() { _ = gitutil.PruneAllShadows(s.Root, slug) })
			writeFile(t, filepath.Join(s.Root, "later.txt"), []byte("adopted\n"))
			mustGit(t, s.Root, "add", "--", "later.txt")
			mustGit(t, s.Root, "commit", "-m", "upstream adopts later")
			laterPatch := mustGit(t, s.Root, "diff", "HEAD~1", "HEAD") + "\n"
			if _, err := s.AddFeature(store.AddFeatureInput{Title: "Later", Request: "r"}); err != nil {
				t.Fatal(err)
			}
			if err := s.MarkFeatureState("later", store.StateApplied, "apply", ""); err != nil {
				t.Fatal(err)
			}
			if err := s.WriteArtifact("later", "post-apply.patch", laterPatch); err != nil {
				t.Fatal(err)
			}
			mustGit(t, s.Root, "update-ref", "refs/remotes/origin/main", "HEAD")
			slot := filepath.Join(s.TpatchDir(), "features", slug, filepath.FromSlash(receiptslot.FeatureRelPath(receiptslot.ManualKind)))
			writeFile(t, slot, []byte("receipt\n"))
			alias := filepath.Join(s.TpatchDir(), "features", slug, "artifacts", artifact)
			if err := os.Link(slot, alias); err != nil {
				t.Skipf("hard links unavailable: %v", err)
			}
			prov := &scriptedProvider{
				responses: []string{`{"verdict":"unclear"}`},
				keyed:     map[string]string{"shared.txt": "a\nB-merged\nc\n"},
			}
			cfg := provider.Config{Type: "openai-compatible", BaseURL: "http://x", Model: "m", AuthEnv: "X"}
			results, err := RunReconcile(context.Background(), s, []string{slug, "later"}, "origin/main", prov, cfg, ReconcileOptions{Resolve: true, Apply: true})
			refusal, typed := recipereceipt.AsSlotProtectedError(err)
			if !errors.Is(err, ErrCoveragePublication) || !typed || !refusal.Alias || refusal.Exit() != 2 {
				t.Fatalf("lost typed publication failure: %v", err)
			}
			if got := readFile(t, filepath.Join(s.Root, "shared.txt")); string(got) != "a\nB-merged\nc\n" {
				t.Fatalf("fixture did not accept files before publication: %q", got)
			}
			patch, readErr := s.ReadFeatureFile(slug, "artifacts/post-apply.patch")
			if readErr != nil || !strings.Contains(patch, "+B-merged") {
				t.Fatalf("fixture did not refresh canonical patch: %q %v", patch, readErr)
			}
			state, stateErr := s.LoadFeatureStatus(slug)
			if stateErr != nil || state.State != store.StateBlocked || state.LastCommand != "reconcile" ||
				state.Reconcile.ShadowPath == "" || state.Reconcile.ResolveSession == "" {
				t.Fatalf("post-write failure lost blocked recovery state: %+v %v", state, stateErr)
			}
			if _, err := os.Stat(state.Reconcile.ShadowPath); err != nil {
				t.Fatalf("recovery shadow is missing: %v", err)
			}
			if len(results) != 2 || results[0].Slug != slug || results[0].Outcome != store.ReconcileBlockedRequiresHuman ||
				results[0].ShadowPath != state.Reconcile.ShadowPath || results[1].Slug != "later" ||
				results[1].Outcome != store.ReconcileUpstreamed {
				t.Fatalf("publication failure lost structured results or later feature: %+v", results)
			}
			later, err := s.LoadFeatureStatus("later")
			if err != nil || later.State != store.StateUpstreamMerged || later.LastCommand != "reconcile" {
				t.Fatalf("later feature did not reconcile: %+v %v", later, err)
			}
			lock := readFile(t, filepath.Join(s.TpatchDir(), "upstream.lock"))
			if !strings.Contains(string(lock), gitHeadOf(t, s.Root)) {
				t.Fatalf("upstream.lock was not updated: %q", lock)
			}
			report, err := s.ReadFeatureFile(slug, "artifacts/reconcile-session.json")
			if err != nil {
				t.Fatal(err)
			}
			var persisted ReconcileResult
			if err := json.Unmarshal([]byte(report), &persisted); err != nil ||
				persisted.ShadowPath != state.Reconcile.ShadowPath || persisted.Outcome != store.ReconcileBlockedRequiresHuman {
				t.Fatalf("persisted reconcile result lost recovery shadow: %q %v", report, err)
			}
			if got := readFile(t, slot); string(got) != "receipt\n" {
				t.Fatalf("receipt changed during publication: %q", got)
			}
		})
	}
}

// A refusal raised after accept has written (here, the final status
// write) keeps the blocked result and later features, and still reaches
// the caller with its typed exit instead of a silent blocked success.
func TestReconcileAutoApplyPartialAcceptSlotRefusalKeepsExit(t *testing.T) {
	s, slug := buildConflictFixture(t)
	t.Cleanup(func() { _ = gitutil.PruneAllShadows(s.Root, slug) })
	writeFile(t, filepath.Join(s.Root, "later.txt"), []byte("adopted\n"))
	mustGit(t, s.Root, "add", "--", "later.txt")
	mustGit(t, s.Root, "commit", "-m", "upstream adopts later")
	laterPatch := mustGit(t, s.Root, "diff", "HEAD~1", "HEAD") + "\n"
	if _, err := s.AddFeature(store.AddFeatureInput{Title: "Later", Request: "r"}); err != nil {
		t.Fatal(err)
	}
	if err := s.MarkFeatureState("later", store.StateApplied, "apply", ""); err != nil {
		t.Fatal(err)
	}
	if err := s.WriteArtifact("later", "post-apply.patch", laterPatch); err != nil {
		t.Fatal(err)
	}
	mustGit(t, s.Root, "update-ref", "refs/remotes/origin/main", "HEAD")
	statusPath := filepath.Join(s.TpatchDir(), "features", slug, "status.json")
	statusBefore := readFile(t, statusPath)
	slot := filepath.Join(s.TpatchDir(), "features", slug, filepath.FromSlash(receiptslot.FeatureRelPath(receiptslot.ManualKind)))
	if err := os.MkdirAll(filepath.Dir(slot), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Link(statusPath, slot); err != nil {
		t.Skipf("hard links unavailable: %v", err)
	}
	prov := &scriptedProvider{
		responses: []string{`{"verdict":"unclear"}`},
		keyed:     map[string]string{"shared.txt": "a\nB-merged\nc\n"},
	}
	cfg := provider.Config{Type: "openai-compatible", BaseURL: "http://x", Model: "m", AuthEnv: "X"}
	results, err := RunReconcile(context.Background(), s, []string{slug, "later"}, "origin/main", prov, cfg, ReconcileOptions{Resolve: true, Apply: true})
	refusal, typed := recipereceipt.AsSlotProtectedError(err)
	if !errors.Is(err, ErrAcceptAfterWrite) || errors.Is(err, ErrCoveragePublication) || !typed || !refusal.Alias || refusal.Exit() != 2 {
		t.Fatalf("lost typed post-write accept refusal: %v", err)
	}
	if got := readFile(t, filepath.Join(s.Root, "shared.txt")); string(got) != "a\nB-merged\nc\n" {
		t.Fatalf("fixture did not accept files before the status write: %q", got)
	}
	patch, readErr := s.ReadFeatureFile(slug, "artifacts/post-apply.patch")
	if readErr != nil || !strings.Contains(patch, "+B-merged") {
		t.Fatalf("fixture did not refresh canonical patch: %q %v", patch, readErr)
	}
	if len(results) != 2 || results[0].Slug != slug || results[0].Outcome != store.ReconcileBlockedRequiresHuman ||
		results[0].ShadowPath == "" || results[1].Slug != "later" || results[1].Outcome != store.ReconcileUpstreamed {
		t.Fatalf("post-write refusal lost structured results or later feature: %+v", results)
	}
	if _, err := os.Stat(results[0].ShadowPath); err != nil {
		t.Fatalf("recovery shadow is missing: %v", err)
	}
	report, err := s.ReadFeatureFile(slug, "artifacts/reconcile-session.json")
	if err != nil {
		t.Fatal(err)
	}
	var persisted ReconcileResult
	if err := json.Unmarshal([]byte(report), &persisted); err != nil ||
		persisted.ShadowPath != results[0].ShadowPath || persisted.Outcome != store.ReconcileBlockedRequiresHuman {
		t.Fatalf("persisted reconcile result lost recovery shadow: %q %v", report, err)
	}
	later, err := s.LoadFeatureStatus("later")
	if err != nil || later.State != store.StateUpstreamMerged || later.LastCommand != "reconcile" {
		t.Fatalf("later feature did not reconcile: %+v %v", later, err)
	}
	lock := readFile(t, filepath.Join(s.TpatchDir(), "upstream.lock"))
	if !strings.Contains(string(lock), gitHeadOf(t, s.Root)) {
		t.Fatalf("upstream.lock was not updated: %q", lock)
	}
	// The protected status target refuses every write, so it and its
	// slot alias keep their bytes.
	if got := readFile(t, slot); string(got) != string(statusBefore) {
		t.Fatalf("receipt slot changed: %q", got)
	}
}
