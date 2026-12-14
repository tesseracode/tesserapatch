//go:build (darwin && !ios) || (linux && !android)

package bindingcorrect

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	_ "unsafe"

	"github.com/tesseracode/tesserapatch/internal/candidatelock"
	"github.com/tesseracode/tesserapatch/internal/intentlock"
)

//go:linkname discardBoundaryHook github.com/tesseracode/tesserapatch/internal/receiptpub.boundaryHook
var discardBoundaryHook func(string) error

func TestCorrectionDiscardHoldsThroughRemoval(t *testing.T) {
	f, _, _ := caseA(t, "sha1")
	preview := f.run(demo)
	wantEligible(t, preview, demo)
	discardBoundaryHook = func(point string) error {
		if point == "prepared-dir-synced" {
			return errors.New("stop with owned prepared evidence")
		}
		return nil
	}
	t.Cleanup(func() { discardBoundaryHook = nil })
	rep := Run(Options{Path: f.root, Slug: demo, ArgCount: 1, AcceptPlan: preview.PlanID})
	if rep.Exit == 0 {
		t.Fatal("injection did not fire")
	}
	f.write(featureRel(demo, relRecipe), "{}")
	removed := false
	discardBoundaryHook = func(point string) error {
		if point != "stage-removed" {
			return nil
		}
		removed = true
		if authority, err := intentlock.Acquire(f.root); err == nil {
			if err := authority.Release(); err != nil {
				t.Fatal(err)
			}
			t.Fatal("discard did not retain workspace authority")
		}
		for _, rel := range []string{".tpatch/locks/reconcile/demo.lock", ".tpatch/locks/worktree-mutation.lock"} {
			if lock, err := candidatelock.TryAcquire(f.path(rel)); err == nil {
				if err := lock.Release(); err != nil {
					t.Fatal(err)
				}
				t.Fatal("discard did not retain", rel)
			}
		}
		return nil
	}
	rep = Run(Options{Path: f.root, Slug: demo, ArgCount: 1, DiscardPlan: preview.PlanID})
	discardBoundaryHook = nil
	if !removed || rep.Exit != 0 || rep.Result != ResultDiscarded {
		t.Fatalf("owned discard did not complete under all holds: %+v", rep)
	}
}

func TestCorrectionDiscardRechecksOwnedEvidenceUnderHolds(t *testing.T) {
	for _, boundary := range []string{"workspace", "native", "before-discard", "after-discard-review"} {
		for _, change := range []string{"stage", "journal replacement", "ancestor replacement", "final", "subject"} {
			if boundary == "after-discard-review" && change == "subject" {
				// Removal binds owned evidence, not later subject edits.
				continue
			}
			t.Run(boundary+"/"+change, func(t *testing.T) {
				f, _, _ := caseA(t, "sha1")
				preview := f.run(demo)
				wantEligible(t, preview, demo)
				discardBoundaryHook = func(point string) error {
					if point == "prepared-dir-synced" {
						return errors.New("stop with owned prepared evidence")
					}
					return nil
				}
				t.Cleanup(func() { discardBoundaryHook = nil })
				rep := Run(Options{Path: f.root, Slug: demo, ArgCount: 1, AcceptPlan: preview.PlanID})
				discardBoundaryHook = nil
				if rep.Exit == 0 {
					t.Fatal("injection did not fire")
				}
				f.write(featureRel(demo, relRecipe), "{}")
				var snapshot map[string]entryState
				rep = mutate(Options{Path: f.root, Slug: demo, ArgCount: 1, DiscardPlan: preview.PlanID}, func(point string) {
					if point != boundary {
						return
					}
					switch change {
					case "stage":
						f.write(LaneDir(demo)+"/stage-"+preview.ReceiptID[3:], "{}\n")
					case "journal replacement":
						rel := LaneDir(demo) + "/journal.json"
						data, err := os.ReadFile(f.path(rel))
						if err != nil {
							t.Fatal(err)
						}
						if err := os.Rename(f.path(rel), f.path("preserved-journal")); err != nil {
							t.Fatal(err)
						}
						if err := os.WriteFile(f.path(rel), data, 0o600); err != nil {
							t.Fatal(err)
						}
					case "ancestor replacement":
						if err := os.Rename(f.path(".tpatch/local"), f.path("preserved-local")); err != nil {
							t.Fatal(err)
						}
						f.mkdir(".tpatch/local")
						if err := os.Rename(f.path("preserved-local/identity-receipts"), f.path(".tpatch/local/identity-receipts")); err != nil {
							t.Fatal(err)
						}
					case "final":
						f.write(filepath.ToSlash(preview.proposal.slot.FinalRel), "foreign\n")
					case "subject":
						f.write(featureRel(demo, relStatus), "{")
					}
					snapshot = treeState(t, f.dir)
				})
				if snapshot == nil {
					t.Fatalf("did not reach %s: %+v", boundary, rep.Blockers)
				}
				assertSameTree(t, snapshot, treeState(t, f.dir))
				if rep.Exit != 2 || rep.Result != ResultBlocked {
					t.Fatalf("drift authorized discard: %+v", rep)
				}
				if change == "journal replacement" || change == "ancestor replacement" {
					want := "between reviews"
					if boundary == "after-discard-review" {
						want = "differs from the reviewed observation"
					}
					if !strings.Contains(rep.Blockers[0].Detail, want) {
						t.Fatalf("replacement was not caught by the pinned review: %+v", rep.Blockers)
					}
				}
			})
		}
	}
}
