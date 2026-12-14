//go:build (darwin && !ios) || (linux && !android)

package bindingcorrect

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/tesseracode/tesserapatch/internal/recipereceipt"
	"github.com/tesseracode/tesserapatch/internal/store"
)

// stopPrepared leaves one genuine owned prepared correction and returns
// the original reviewed discard request.
func stopPrepared(t *testing.T) (*fixture, Options, Report) {
	t.Helper()
	f, _, _ := caseA(t, "sha1")
	preview := f.run(demo)
	wantEligible(t, preview, demo)
	stopAccept(t, f, preview.PlanID)
	return f, Options{Path: f.root, Slug: demo, ArgCount: 1, DiscardPlan: preview.PlanID}, preview
}

func stopAccept(t *testing.T, f *fixture, plan string) {
	t.Helper()
	reached := false
	discardBoundaryHook = func(point string) error {
		if point == "prepared-dir-synced" {
			reached = true
			return errors.New("stop with owned prepared evidence")
		}
		return nil
	}
	t.Cleanup(func() { discardBoundaryHook = nil })
	rep := Run(Options{Path: f.root, Slug: demo, ArgCount: 1, AcceptPlan: plan})
	discardBoundaryHook = nil
	if !reached || rep.Exit == 0 {
		t.Fatalf("prepared evidence was not left: %+v", rep.Blockers)
	}
}

func TestCorrectionMissingStageDiscardSharesSessionBudget(t *testing.T) {
	for _, tc := range []struct {
		name      string
		proofOnly bool
		extra     int64
	}{{"cap", false, 0}, {"cap+1", false, 1}, {"proof-cap+1", true, 1}} {
		t.Run(tc.name, func(t *testing.T) {
			f, opts, preview := stopPrepared(t)
			image := int64(len(preview.proposal.request.Final))
			if err := os.Remove(f.path(LaneDir(demo) + "/stage-" + preview.ReceiptID[3:])); err != nil {
				t.Fatal(err)
			}
			const fillers = 8
			for i := range fillers {
				f.setStatus(fmt.Sprintf("filler-%d", i), store.StateApplied, nil)
			}
			nested := Options{Path: f.root, Slug: demo, ArgCount: 1, discardReviewed: preview.PlanID}
			measure := func() int64 {
				t.Helper()
				rep := assess(nested)
				if rep.Exit != 0 || rep.proposal == nil || rep.PlanID != preview.PlanID ||
					int64(len(rep.proposal.request.Final)) != image {
					t.Fatalf("full proof no longer reconstructs the reviewed receipt: %+v", rep.Blockers)
				}
				return rep.budgetUsed
			}
			target := recipereceipt.MaxTotalProofBytes + tc.extra
			if !tc.proofOnly {
				target -= image
			}
			delta := target - measure()
			for i := range fillers {
				rel := featureRel(fmt.Sprintf("filler-%d", i), relStatus)
				add := delta / fillers
				if int64(i) < delta%fillers {
					add++
				}
				data := f.read(rel) + strings.Repeat(" ", int(add))
				if len(data) > recipereceipt.MaxFileBytes {
					t.Fatalf("filler exceeds the per-file cap: %d", len(data))
				}
				f.write(rel, data)
			}
			if tc.proofOnly {
				wantBlocked(t, assess(nested), string(recipereceipt.CodeLimitExceeded), recipereceipt.ExitPolicy)
			} else if used := measure(); used+image != recipereceipt.MaxTotalProofBytes+tc.extra {
				t.Fatalf("fixture uses %d+%d", used, image)
			}
			for _, rel := range []string{".tpatch/locks/reconcile/demo.lock", ".tpatch/locks/worktree-mutation.lock"} {
				if err := os.Remove(f.path(rel)); err != nil {
					t.Fatal(err)
				}
			}
			before := treeState(t, f.dir)
			rep := Run(opts)
			if tc.name == "cap" {
				if rep.Exit != 0 || rep.Result != ResultDiscarded {
					t.Fatalf("exact allowance did not discard: %+v", rep)
				}
				return
			}
			wantBlocked(t, rep, string(recipereceipt.CodeLimitExceeded), recipereceipt.ExitPolicy)
			assertSameTree(t, before, treeState(t, f.dir))
		})
	}
}

func TestCorrectionDiscardBindsReviewedTransaction(t *testing.T) {
	for _, cut := range []string{"before-discard", "after-discard-review"} {
		t.Run(cut, func(t *testing.T) {
			f, opts, preview := stopPrepared(t)
			lane := f.path(LaneDir(demo))
			first, err := os.Stat(lane)
			if err != nil {
				t.Fatal(err)
			}
			if err := os.Rename(lane, f.path(".tpatch/local/first-attempt")); err != nil {
				t.Fatal(err)
			}
			stopAccept(t, f, preview.PlanID)
			second, err := os.Stat(lane)
			if err != nil || os.SameFile(first, second) {
				t.Fatalf("second genuine attempt did not use a distinct lane: %v", err)
			}
			f.write(featureRel(demo, relRecipe), "{}")
			var before map[string]entryState
			rep := mutate(opts, func(point string) {
				if point != cut {
					return
				}
				if err := os.Rename(lane, f.path(".tpatch/local/second-attempt")); err != nil {
					t.Fatal(err)
				}
				if err := os.Rename(f.path(".tpatch/local/first-attempt"), lane); err != nil {
					t.Fatal(err)
				}
				before = treeState(t, f.dir)
			})
			if before == nil {
				t.Fatalf("did not reach %s: %+v", cut, rep.Blockers)
			}
			assertSameTree(t, before, treeState(t, f.dir))
			if rep.Exit != 2 || rep.Result != ResultBlocked {
				t.Fatalf("substituted transaction was discarded: %+v", rep)
			}
		})
	}
}

func TestCorrectionSlotModeHumanText(t *testing.T) {
	for _, tc := range []struct {
		state string
		mode  uint32
		want  string
	}{{SlotIdentical, 0o644, "; installed mode 0644\n"}, {SlotInvalid, 0o600, "; installed mode 0600\n"}} {
		var human bytes.Buffer
		rep := Report{Slot: &SlotView{Path: "slot.json", State: tc.state, Mode: tc.mode}}
		if err := rep.WriteHuman(&human); err != nil {
			t.Fatal(err)
		}
		if out := human.String(); !strings.Contains(out, "slot: slot.json ("+tc.state+")"+tc.want) || strings.Contains(out, "not compared") {
			t.Fatalf("%s slot mode text: %q", tc.state, out)
		}
	}
}
