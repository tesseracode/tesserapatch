//go:build (darwin && !ios) || (linux && !android)

package cli

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tesseracode/tesserapatch/internal/candidatelock"
	"github.com/tesseracode/tesserapatch/internal/intentlock"
	"github.com/tesseracode/tesserapatch/internal/store"
)

func TestCorrectBindingsDiscardRecoveryAndRefusals(t *testing.T) {
	for _, which := range []string{"context drift", "receipt drift", "missing stage", "installed absent", "foreign journal"} {
		t.Run(which, func(t *testing.T) {
			dir, root := cbFixture(t)
			plan := cbPreviewPlan(t, dir, root)
			point := "prepared-dir-synced"
			if which == "installed absent" {
				point = "installed-dir-synced"
			}
			cbCrash(t, root, plan, point)
			lane := filepath.Join(root, ".tpatch/local/identity-receipts/demo/binding-correction")
			switch which {
			case "context drift":
				spWrite(t, filepath.Join(root, ".tpatch/config.yaml"), "features_dependencies: true\n# drift\n")
			case "receipt drift":
				spWrite(t, filepath.Join(root, ".tpatch/features/demo/artifacts/apply-recipe.json"), "{}")
			case "missing stage":
				entries, err := os.ReadDir(lane)
				if err != nil {
					t.Fatal(err)
				}
				for _, entry := range entries {
					if strings.HasPrefix(entry.Name(), "stage-") {
						if err := os.Remove(filepath.Join(lane, entry.Name())); err != nil {
							t.Fatal(err)
						}
					}
				}
			case "installed absent":
				if err := os.Remove(filepath.Join(root, ".tpatch/features/demo/artifacts/identity-receipts/same-byte-binding-correction/1.json")); err != nil {
					t.Fatal(err)
				}
			case "foreign journal":
				spWrite(t, filepath.Join(lane, "journal.json"), "{}\n")
			}
			args := []string{"feature", "patch", "correct-bindings", "demo", "--json", "--path", root, "--discard-prepared", plan}
			if which == "context drift" || which == "receipt drift" || which == "missing stage" {
				before := cbTree(t, dir)
				out, stderr, code := runCmdExit(args...)
				if code != 0 || raJSON(t, out)["result"] != "discarded-prepared" {
					t.Fatalf("owned discard: %d %s\n%s", code, stderr, out)
				}
				cbDiscardOnly(t, dir, root, before)
			} else {
				out, stderr, code := cbRun(t, dir, args...)
				if code != 2 {
					t.Fatalf("discard refusal: %d %s\n%s", code, stderr, out)
				}
			}
		})
	}
}

func TestCorrectBindingsCleanupRefusesChangedProof(t *testing.T) {
	dir, root := cbFixture(t)
	plan := cbPreviewPlan(t, dir, root)
	cbCrash(t, root, plan, "installed-dir-synced")
	spWrite(t, filepath.Join(root, ".tpatch/features/demo/artifacts/apply-recipe.json"), "{}")
	out, stderr, code := cbRun(t, dir, "feature", "patch", "correct-bindings", "demo", "--json", "--path", root, "--accept", plan)
	if code != 2 {
		t.Fatalf("changed P-owned proof: %d %s\n%s", code, stderr, out)
	}
}

func TestCorrectBindingsCleanupUnrelatedContext(t *testing.T) {
	dir, root := cbFixture(t)
	plan := cbPreviewPlan(t, dir, root)
	cbCrash(t, root, plan, "installed-dir-synced")
	spWrite(t, filepath.Join(root, ".tpatch/features/unknown/status.json"), "{")
	p := filepath.Join(root, ".tpatch/features/demo/status.json")
	raw, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	var status store.FeatureStatus
	if err := json.Unmarshal(raw, &status); err != nil {
		t.Fatal(err)
	}
	status.State = store.StateRejected
	raw, err = json.Marshal(status)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, raw, 0o644); err != nil {
		t.Fatal(err)
	}
	raGit(t, root, "commit", "--allow-empty", "-q", "-m", "unrelated HEAD advance")
	out, stderr, code := runCmdExit("feature", "patch", "correct-bindings", "demo", "--json", "--path", root, "--accept", plan)
	if code != 0 || raJSON(t, out)["result"] != "cleaned" || !strings.Contains(out, "admission_diagnostics") {
		t.Fatalf("cleanup with unrelated changes: %d %s\n%s", code, stderr, out)
	}
	// No journal remains. A newly assessed no-op plan is read-only even
	// though the dependent inventory remains incomplete.
	current := cbPreviewPlan(t, dir, root)
	out, stderr, code = cbRun(t, dir, "feature", "patch", "correct-bindings", "demo", "--json", "--path", root, "--accept", current)
	if code != 0 || raJSON(t, out)["result"] != "already-published" {
		t.Fatalf("no-op: %d %s\n%s", code, stderr, out)
	}
}

func TestCorrectBindingsCleanupIncompleteExplicitRetry(t *testing.T) {
	for _, point := range []string{"stage-removed", "journal-removed", "lane-removed"} {
		t.Run(point, func(t *testing.T) {
			dir, root := cbFixture(t)
			plan := cbPreviewPlan(t, dir, root)
			cbCrash(t, root, plan, point)
			out, stderr, code := cbRun(t, dir, "feature", "patch", "correct-bindings", "demo", "--json", "--path", root)
			if code != 0 {
				t.Fatalf("inspect: %d %s\n%s", code, stderr, out)
			}
			pub, _ := raJSON(t, out)["publication"].(map[string]any)
			cleanup, _ := pub["cleanup_plan_id"].(string)
			if !cbPlanID.MatchString(cleanup) || cleanup == plan {
				t.Fatalf("no distinct explicit cleanup plan: %s", out)
			}
			args := []string{"feature", "patch", "correct-bindings", "demo", "--json", "--path", root, "--accept", cleanup}
			out, stderr, code = runCmdExit(args...)
			if code != 0 || raJSON(t, out)["result"] != "cleaned" {
				t.Fatalf("cleanup retry: %d %s\n%s", code, stderr, out)
			}
			if point != "stage-removed" && !strings.Contains(out, `"sync-only"`) {
				t.Fatalf("journal-free tail was not sync-only: %s", out)
			}
			out, stderr, code = cbRun(t, dir, "feature", "patch", "correct-bindings", "demo", "--json", "--path", root, "--accept", plan)
			if code != 0 || raJSON(t, out)["result"] != "already-published" {
				t.Fatalf("ordinary rerun: %d %s\n%s", code, stderr, out)
			}
		})
	}
}

func TestCorrectBindingsAcceptCompetesUnderAllHolds(t *testing.T) {
	dir, root := cbFixture(t)
	plan := cbPreviewPlan(t, dir, root)
	entered, resume := make(chan struct{}), make(chan struct{})
	cbBoundaryHook = func(p string) error {
		if p == "prepared-dir-synced" {
			close(entered)
			<-resume
		}
		return nil
	}
	t.Cleanup(func() { cbBoundaryHook = nil })
	type result struct {
		out, stderr string
		code        int
	}
	done := make(chan result, 1)
	args := []string{"feature", "patch", "correct-bindings", "demo", "--json", "--path", root, "--accept", plan}
	go func() { out, stderr, code := runCmdExit(args...); done <- result{out, stderr, code} }()
	<-entered
	// The first publisher is stopped while holding every required lock.
	for _, rel := range []string{"reconcile/demo.lock", "worktree-mutation.lock"} {
		lock, err := candidatelock.TryAcquire(filepath.Join(root, ".tpatch/locks", rel))
		if err == nil {
			_ = lock.Release()
			close(resume)
			<-done
			t.Fatal("publisher did not hold", rel)
		}
	}
	if authority, err := intentlock.Acquire(root); err == nil {
		_ = authority.Release()
		close(resume)
		<-done
		t.Fatal("publisher did not hold workspace authority")
	}
	out, stderr, code := cbRun(t, dir, args...)
	close(resume)
	first := <-done
	cbBoundaryHook = nil
	if code != 2 || !strings.Contains(out+stderr, "transaction-in-progress") || first.code != 0 || raJSON(t, first.out)["result"] != "accepted" {
		t.Fatalf("one winner required: second %d %s %s, first %+v", code, stderr, out, first)
	}
}

func TestCorrectBindingsRevalidationPreservesDriftEvidence(t *testing.T) {
	for _, point := range []string{"prepared-dir-synced", "linked"} {
		t.Run(point, func(t *testing.T) {
			dir, root := cbFixture(t)
			plan := cbPreviewPlan(t, dir, root)
			cbBoundaryHook = func(p string) error {
				if p == point {
					return os.WriteFile(filepath.Join(root, ".tpatch/config.yaml"), []byte("features_dependencies: true\n# drift\n"), 0o644)
				}
				return nil
			}
			t.Cleanup(func() { cbBoundaryHook = nil })
			out, stderr, code := runCmdExit("feature", "patch", "correct-bindings", "demo", "--json", "--path", root, "--accept", plan)
			cbBoundaryHook = nil
			if code == 0 || !strings.Contains(out+stderr, "revalidat") {
				t.Fatalf("drift: %d %s\n%s", code, stderr, out)
			}
			journal := filepath.Join(root, ".tpatch/local/identity-receipts/demo/binding-correction/journal.json")
			if _, err := os.Stat(journal); err != nil {
				t.Fatalf("lost journal: %v", err)
			}
			if point == "prepared-dir-synced" {
				out, stderr, code = cbRun(t, dir, "feature", "patch", "correct-bindings", "demo", "--json", "--path", root, "--accept", plan)
				if code != 2 {
					t.Fatalf("stale resume: %d %s\n%s", code, stderr, out)
				}
			}
		})
	}
}

func TestCorrectBindingsConflictAdviceNoRerun(t *testing.T) {
	_, root := cbFixture(t)
	out, _, _ := runCmdExit("feature", "patch", "correct-bindings", "demo", "--json", "--path", root)
	plan := raJSON(t, out)["plan_id"].(string)
	cbBoundaryHook = func(point string) error {
		if point == "linked" {
			final := filepath.Join(root, ".tpatch/features/demo/artifacts/identity-receipts/same-byte-binding-correction/1.json")
			if err := os.WriteFile(final, []byte("{}\n"), 0o644); err != nil {
				return err
			}
			return errors.New("stop with foreign final")
		}
		return nil
	}
	t.Cleanup(func() { cbBoundaryHook = nil })
	out, stderr, code := runCmdExit("feature", "patch", "correct-bindings", "demo", "--json", "--path", root, "--accept", plan)
	cbBoundaryHook = nil
	if code == 0 || strings.Contains(out, "cleanup-incomplete: inspect, then explicitly retry") {
		t.Fatalf("conflict advised cleanup: %d %s\n%s", code, stderr, out)
	}
}
