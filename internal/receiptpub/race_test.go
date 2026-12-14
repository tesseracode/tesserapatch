package receiptpub

import (
	"os"
	"sync"
	"testing"
)

// Two publishers with distinct lanes race on one final slot. The
// no-replace link admits exactly one installer; the other finishes as
// identical or refuses a different final, and the winner's bytes stay.
func TestReceiptPubCompetingPublishers(t *testing.T) {
	for _, same := range []bool{true, false} {
		name := "different"
		if same {
			name = "identical"
		}
		t.Run(name, func(t *testing.T) {
			for i := 0; i < 16; i++ {
				f := newFixture(t).native()
				a := testRequest(t, testLane, "same")
				b := testRequest(t, testLaneB, "same")
				if !same {
					b = testRequest(t, testLaneB, "other")
				}
				reqs := []Request{a, b}
				results := make([]Result, 2)
				errs := make([]error, 2)
				start := make(chan struct{})
				var wg sync.WaitGroup
				for k := range reqs {
					wg.Add(1)
					go func(k int) {
						defer wg.Done()
						<-start
						results[k], errs[k] = Publish(f.root, reqs[k], okRevalidate)
					}(k)
				}
				close(start)
				wg.Wait()
				installed := -1
				for k := range reqs {
					if errs[k] == nil && results[k].Outcome == OutcomeInstalled {
						if installed >= 0 {
							t.Fatalf("iteration %d: both publishers installed", i)
						}
						installed = k
					}
				}
				if installed < 0 {
					t.Fatalf("iteration %d: no installer: %+v %v", i, results, errs)
				}
				loser := 1 - installed
				if same {
					if errs[loser] != nil {
						if e := wantCode(t, errs[loser], CodeConflict); e.Reason != ReasonAliases {
							t.Fatalf("iteration %d: loser %+v", i, e)
						}
					} else if results[loser].Outcome != OutcomeIdenticalExisting && results[loser].Outcome != OutcomeNoOp {
						t.Fatalf("iteration %d: loser %+v, %v", i, results[loser], errs[loser])
					}
				} else if e := wantCode(t, errs[loser], CodeConflict); e.Reason != ReasonFinalDiffers && e.Reason != ReasonAliases {
					t.Fatalf("iteration %d: loser reason %q", i, e.Reason)
				}
				data, err := os.ReadFile(f.abs(testFinal))
				if err != nil || string(data) != string(reqs[installed].Final) {
					t.Fatalf("iteration %d: final is not the winner's bytes (%v)", i, err)
				}
				f.req = reqs[installed]
				f.assertPublished()
			}
		})
	}
}
