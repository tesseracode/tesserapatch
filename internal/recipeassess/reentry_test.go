//go:build darwin || linux

package recipeassess

import (
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/tesseracode/tesserapatch/internal/recipereceipt"
	"github.com/tesseracode/tesserapatch/internal/store"
	"github.com/tesseracode/tesserapatch/internal/workflow"
)

func wantAccepted(t *testing.T, rep Report, receiptID string) {
	t.Helper()
	if rep.Result != ResultAlreadyAccepted || rep.Exit != 0 || rep.Blocker != nil || rep.PublicationSupported {
		t.Fatalf("want already-accepted, got %s exit %d %+v", rep.Result, rep.Exit, rep.Blocker)
	}
	if rep.ReceiptID != receiptID || !planIDPattern.MatchString(rep.PlanID) || !strings.HasSuffix(rep.PlanID, "."+receiptID) {
		t.Fatalf("receipt %s plan %s, want receipt %s", rep.ReceiptID, rep.PlanID, receiptID)
	}
	if rep.FinalWriteRoles != nil || rep.Note != noteAlreadyAccepted {
		t.Fatalf("terminal no-op advertises writes: %+v", rep)
	}
}

func TestAssessManualReentry(t *testing.T) {
	statusRel := featureRel(relStatus)
	evName, sumName := workflow.ManualCheckpointArtifacts()
	ev, sum := featureRel(evName), featureRel(sumName)
	t.Run("accepted", func(t *testing.T) {
		f := newFixture(t)
		id := f.acceptManual()
		rep := f.run(ActionAssess)
		wantAccepted(t, rep, id)
		if rep.BaseCommit != f.head() || rep.BaseSource != recipereceipt.BaseSourceCheckpointHead {
			t.Fatalf("base %s (%s)", rep.BaseCommit, rep.BaseSource)
		}
	})
	t.Run("accepted after HEAD moved", func(t *testing.T) {
		f := newFixture(t)
		base := f.head()
		id := f.acceptManual()
		f.write("later.txt", "x")
		head := f.commit("later") // commits the receipt and checkpoint too
		rep := f.run(ActionAssess)
		wantAccepted(t, rep, id)
		if rep.BaseCommit != base || rep.HeadCommit != head {
			t.Fatalf("base %s head %s", rep.BaseCommit, rep.HeadCommit)
		}
	})
	// A presence-only P6 fact survives marker body, mode and inode
	// changes; only presence is an input.
	t.Run("marker body and inode change", func(t *testing.T) {
		f := newFixture(t)
		f.write(featureRel(relStale), "{}")
		id := f.acceptManual()
		f.swapSameBytes(featureRel(relStale))
		f.writeMode(featureRel(relStale), `{"changed":true}`, 0o600)
		wantAccepted(t, f.run(ActionAssess), id)
		f.remove(featureRel(relStale))
		wantBlocked(t, f.run(ActionAssess), CodeCheckpointInconsistent, policy)
	})
	for _, tc := range []struct {
		name   string
		mutate func(f *fixture)
		code   recipereceipt.Code
		field  string
	}{
		{"stale marker appeared", func(f *fixture) { f.write(featureRel(relStale), "{}") }, CodeCheckpointInconsistent, ev},
		{"event removed", func(f *fixture) { f.remove(ev) }, CodeCheckpointInconsistent, ev},
		{"summary removed", func(f *fixture) { f.remove(sum) }, CodeCheckpointInconsistent, sum},
		{"index changed", func(f *fixture) { f.write(relIndex, f.read(relIndex)+"\n") }, CodeCheckpointInconsistent, relIndex},
		{"index removed", func(f *fixture) { f.remove(relIndex) }, CodeCheckpointInconsistent, relIndex},
		{"another feature changes the index", func(f *fixture) {
			s := baseStatus()
			s.ID, s.Slug, s.Title = "other", "other", "Other"
			f.write(".tpatch/features/other/status.json", statusJSON(f.t, s))
		}, CodeCheckpointInconsistent, relIndex},
		{"state advanced", func(f *fixture) {
			s := baseStatus()
			s.State, s.LastCommand = store.StateApplied, "apply"
			f.setStatus(s)
		}, CodeCheckpointAdvanced, statusRel},
		{"note replaced", func(f *fixture) {
			s := baseStatus()
			s.State, s.LastCommand, s.Notes = store.StateImplementing, "implement", "later"
			f.setStatus(s)
		}, CodeCheckpointAdvanced, statusRel},
		{"recipe changed", func(f *fixture) { f.setRecipe(recipeJSON(slug, writeOp("a.txt", "bye!\n", gateOf("hi\n")))) }, recipereceipt.CodeBindingConflict, featureRel(slotRel(slotKinds[0]))},
		{"provenance appeared", func(f *fixture) {
			f.write(featureRel(relProvenance), `{"base_commit":"`+f.head()+`","generated_at":"2020-01-01T00:00:00Z"}`)
		}, recipereceipt.CodeBindingConflict, featureRel(slotRel(slotKinds[0]))},
		{"patch with effects", func(f *fixture) {
			f.write(featureRel(relPatch), "diff --git a/a.txt b/a.txt\n--- a/a.txt\n+++ b/a.txt\n@@ -1 +1 @@\n-hi\n+bye\n")
		}, recipereceipt.CodeProofUnsupported, featureRel(relPatch)},
		{"history became shallow", func(f *fixture) { f.write(".git/shallow", f.head()+"\n") }, recipereceipt.CodeHistoryUnavailable, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newFixture(t)
			f.acceptManual()
			tc.mutate(f)
			rep := f.run(ActionAssess)
			wantBlocked(t, rep, tc.code, policy)
			if tc.field != "" && rep.Blocker.Field != tc.field {
				t.Fatalf("field %q, want %q", rep.Blocker.Field, tc.field)
			}
		})
	}
	t.Run("base no longer reachable", func(t *testing.T) {
		f := newFixture(t)
		f.acceptManual()
		f.git("checkout", "-q", "--orphan", "rewritten")
		f.commit("orphan")
		wantBlocked(t, f.run(ActionAssess), recipereceipt.CodeBaseUnreachable, policy)
	})
	t.Run("adopt sees the manual receipt as competing", func(t *testing.T) {
		f := newFixture(t)
		f.acceptManual()
		wantBlocked(t, f.run(ActionAdopt), recipereceipt.CodeBindingConflict, policy)
	})
}

func TestAssessAdoptReentry(t *testing.T) {
	legacySlot := featureRel(slotRel(slotKinds[1]))
	accept := func(f *fixture, base string) string {
		_, id, file := f.expectedReceipt(recipereceipt.KindLegacyRecipeAdoption, base,
			[]recipereceipt.GateResult{f.gate(base, "a.txt")}, recipereceipt.Prerequisites{})
		f.write(legacySlot, string(file))
		return id
	}
	t.Run("live receipt", func(t *testing.T) {
		f, base, _ := newAdoptFixture(t)
		eligible := f.run(ActionAdopt)
		id := accept(f, base)
		if id != eligible.ReceiptID {
			t.Fatalf("assessed %s, simulated %s", eligible.ReceiptID, id)
		}
		wantAccepted(t, f.run(ActionAdopt), id)
	})
	t.Run("committed receipt after HEAD moved", func(t *testing.T) {
		f, base, _ := newAdoptFixture(t)
		id := accept(f, base)
		f.commit("adopted")
		f.write("later.txt", "x")
		f.commit("later")
		rep := f.run(ActionAdopt)
		wantAccepted(t, rep, id)
		if rep.BaseCommit != base || rep.BaseSource != recipereceipt.BaseSourceStatusApplyBase {
			t.Fatalf("base %s (%s)", rep.BaseCommit, rep.BaseSource)
		}
	})
	// An existing receipt is terminal evidence before the not-needed
	// route: an ungated recipe under it is a changed subject, not a
	// reason to skip the receipt.
	t.Run("receipt over a recipe that lost its gate", func(t *testing.T) {
		f, base, _ := newAdoptFixture(t)
		accept(f, base)
		f.setRecipe(recipeJSON(slug, writeOp("a.txt", "bye\n", "")))
		rep := f.run(ActionAdopt)
		wantBlocked(t, rep, recipereceipt.CodeBindingConflict, policy)
		if rep.Blocker.Field != legacySlot {
			t.Fatalf("field %q", rep.Blocker.Field)
		}
	})
	for _, tc := range []struct {
		name   string
		mutate func(f *fixture, base, head string)
		code   recipereceipt.Code
		field  string
	}{
		{"receipt binds another base", func(f *fixture, base, head string) {
			_, _, file := f.expectedReceipt(recipereceipt.KindLegacyRecipeAdoption, head,
				[]recipereceipt.GateResult{f.gate(head, "a.txt")}, recipereceipt.Prerequisites{})
			f.write(legacySlot, string(file))
		}, recipereceipt.CodeBaseSourceConflict, legacySlot},
		{"receipt binds another recipe", func(f *fixture, base, head string) {
			accept(f, base)
			f.setRecipe(recipeJSON(slug, writeOp("a.txt", "bye!\n", gateOf("hi\n"))))
		}, recipereceipt.CodeBindingConflict, legacySlot},
		{"receipt bytes differ from the exact receipt", func(f *fixture, base, head string) {
			accept(f, base)
			f.write(legacySlot, strings.TrimSuffix(f.read(legacySlot), "\n")+" \n")
		}, "", legacySlot},
		{"history became shallow", func(f *fixture, base, head string) {
			accept(f, base)
			f.write(".git/shallow", head+"\n")
		}, recipereceipt.CodeHistoryUnavailable, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f, base, head := newAdoptFixture(t)
			tc.mutate(f, base, head)
			rep := f.run(ActionAdopt)
			if tc.code == "" {
				if rep.Result != ResultBlocked || rep.Blocker.Field != tc.field {
					t.Fatalf("want a refusal on %s, got %s %+v", tc.field, rep.Result, rep.Blocker)
				}
				if rep.Blocker.Code != string(recipereceipt.CodeBindingMalformed) && rep.Blocker.Code != string(recipereceipt.CodeBindingConflict) {
					t.Fatalf("non-canonical receipt bytes: %+v", rep.Blocker)
				}
				return
			}
			wantBlocked(t, rep, tc.code, policy)
			if tc.field != "" && rep.Blocker.Field != tc.field {
				t.Fatalf("field %q, want %q", rep.Blocker.Field, tc.field)
			}
		})
	}
}

// runDrift assesses with a mutation injected after the decision and
// before the final recheck. The tree is unchanged by the assessment
// both before the mutation and after it.
func runDrift(t *testing.T, f *fixture, o Options, mutate func()) Report {
	t.Helper()
	before := treeState(t, f.dir)
	var mid map[string]entryState
	testHookBeforeRecheck = func() {
		assertSameTree(t, before, treeState(t, f.dir))
		mutate()
		mid = treeState(t, f.dir)
	}
	defer func() { testHookBeforeRecheck = nil }()
	rep := Run(o)
	if mid == nil {
		t.Fatal("drift hook did not run")
	}
	assertSameTree(t, mid, treeState(t, f.dir))
	return rep
}

func TestAssessStalePlan(t *testing.T) {
	for _, tc := range []struct {
		name   string
		action Action
		adopt  bool
		sub    string
		mutate func(f *fixture)
	}{
		{name: "same-byte status swap", action: ActionAdopt, adopt: true, mutate: func(f *fixture) { f.swapSameBytes(featureRel(relStatus)) }},
		{name: "same-byte recipe swap", mutate: func(f *fixture) { f.swapSameBytes(featureRel(relRecipe)) }},
		{name: "same-byte index swap manual", mutate: func(f *fixture) {
			f.write(relIndex, "x")
			f.swapSameBytes(relIndex)
		}},
		{name: "HEAD moved", action: ActionAdopt, adopt: true, mutate: func(f *fixture) { f.git("commit", "-q", "--allow-empty", "-m", "moved") }},
		{name: "artifact membership", mutate: func(f *fixture) { f.write(featureRel("artifacts/new.txt"), "") }},
		{name: "absent provenance appeared", action: ActionAdopt, adopt: true, mutate: func(f *fixture) {
			f.write(featureRel(relProvenance), "{}")
		}},
		{name: "shallow control appeared", mutate: func(f *fixture) { f.write(".git/shallow", f.head()+"\n") }},
		{name: "workspace at a discovery level", sub: "sub", mutate: func(f *fixture) { f.mkdir("sub/.tpatch") }},
		{name: "discovery leaf membership", action: ActionAdopt, adopt: true, sub: "sub/dir", mutate: func(f *fixture) {
			f.write("sub/dir/new.txt", "")
		}},
		{name: "discovery ancestor membership", sub: "sub/dir", mutate: func(f *fixture) {
			f.write("sub/new.txt", "")
		}},
		{name: "same-membership discovery directory swap", action: ActionAdopt, adopt: true, sub: "sub/dir", mutate: func(f *fixture) {
			if err := os.Rename(f.path("sub/dir"), f.dir+"/saved"); err != nil {
				f.t.Fatal(err)
			}
			f.mkdir("sub/dir")
		}},
		{name: "stale plan outranks a refusal", action: ActionAdopt, mutate: func(f *fixture) { f.swapSameBytes(featureRel(relStatus)) }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var f *fixture
			if tc.adopt {
				f, _, _ = newAdoptFixture(t)
			} else {
				f = newFixture(t)
			}
			action := tc.action
			if action == "" {
				action = ActionAssess
			}
			path := f.root
			if tc.sub != "" {
				f.mkdir(tc.sub)
				path = f.path(tc.sub)
			}
			head := f.head()
			rep := runDrift(t, f, opts(action, path), func() { tc.mutate(f) })
			wantBlocked(t, rep, CodeStalePlan, policy)
			want := Report{SchemaVersion: 1, Action: action, Feature: slug, Origin: action.Origin(), Result: ResultBlocked,
				HeadCommit: head, Blocker: rep.Blocker, Remediation: remediation[CodeStalePlan], Exit: policy}
			if fmt.Sprintf("%+v", rep) != fmt.Sprintf("%+v", want) {
				t.Fatalf("stale report carries decision fields:\n got %+v\nwant %+v", rep, want)
			}
		})
	}
}

// The total shared budget refuses at cap+1, before the bytes are read.
func TestAssessSharedBudget(t *testing.T) {
	f := newFixture(t)
	f.write("ten.txt", "0123456789")
	f.write("eleven.txt", "0123456789a")
	for _, tc := range []struct {
		file string
		ok   bool
	}{{"ten.txt", true}, {"eleven.txt", false}} {
		t.Run(tc.file, func(t *testing.T) {
			c, err := discover(f.root)
			if err != nil {
				t.Fatal(err)
			}
			defer c.close()
			if err := c.budget.Charge(recipereceipt.MaxTotalProofBytes - 10); err != nil {
				t.Fatal(err)
			}
			_, err = c.read(tc.file, capArtifact)
			if tc.ok {
				if err != nil || c.budget.Used() != recipereceipt.MaxTotalProofBytes {
					t.Fatalf("read at the total cap: %v (used %d)", err, c.budget.Used())
				}
				// Nothing else fits, not even a produced image.
				a := &assessment{c: c}
				ref, _ := recipereceipt.AsRefusal(a.produce("status", []byte("x")))
				if ref == nil || ref.Code != recipereceipt.CodeLimitExceeded {
					t.Fatalf("produced byte past the total cap: %v", ref)
				}
				return
			}
			ref, _ := recipereceipt.AsRefusal(err)
			if ref == nil || ref.Code != recipereceipt.CodeLimitExceeded || c.budget.Used() != recipereceipt.MaxTotalProofBytes-10 {
				t.Fatalf("read past the total cap: %v (used %d)", err, c.budget.Used())
			}
		})
	}
}

// Produced images are bounded per role at cap+1.
func TestAssessProducedRoleCap(t *testing.T) {
	f := newFixture(t)
	c, err := discover(f.root)
	if err != nil {
		t.Fatal(err)
	}
	defer c.close()
	a := &assessment{c: c}
	if err := a.produceCapped("receipt", make([]byte, capReceipt), capReceipt); err != nil {
		t.Fatalf("receipt at its cap: %v", err)
	}
	ref, _ := recipereceipt.AsRefusal(a.produceCapped("receipt", make([]byte, capReceipt+1), capReceipt))
	if ref == nil || ref.Code != recipereceipt.CodeLimitExceeded || ref.Field != "receipt" {
		t.Fatalf("receipt past its cap: %+v", ref)
	}
	if c.budget.Used() != capReceipt {
		t.Fatalf("a refused image was charged: used %d", c.budget.Used())
	}
}

// The plan binds at most 4096 roles; 4097 refuses. Each other feature
// entry is a bound index input: an empty directory binds itself and its
// missing status, a regular file binds itself. (The reviewed snapshot's
// per-open spelling check reads the parent's names, so the fill uses
// directories to halve the entry count.)
func TestAssessPlanRoleCap(t *testing.T) {
	f := newFixture(t)
	var n int
	testHookPlanRoles = func(got int) { n = got }
	defer func() { testHookPlanRoles = nil }()
	step := func(add func(), want int) {
		t.Helper()
		prev := n
		add()
		wantResult(t, f.run(ActionAssess), ResultEligible)
		if n-prev != want {
			t.Fatalf("entry added %d roles, want %d", n-prev, want)
		}
	}
	wantResult(t, f.run(ActionAssess), ResultEligible)
	step(func() { f.mkdir(relFeatures + "/d0000") }, 2)
	step(func() { f.write(relFeatures+"/x", "") }, 1)
	f.mkdir("sub/dir")
	o := opts(ActionAssess, f.path("sub/dir"))
	rootRoles := n
	wantResult(t, f.runOpts(o), ResultEligible)
	if n != rootRoles+2 {
		t.Fatalf("nested discovery added %d roles, want 2", n-rootRoles)
	}
	rest := maxPlanRoles - n
	for i := 1; i <= rest/2; i++ {
		if err := os.Mkdir(f.path(fmt.Sprintf("%s/d%04d", relFeatures, i)), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if rest%2 == 1 {
		f.write(relFeatures+"/y", "")
	}
	rep := f.runOpts(o)
	if n != maxPlanRoles {
		t.Fatalf("bound %d roles, want %d", n, maxPlanRoles)
	}
	wantResult(t, rep, ResultEligible)
	f.write(relFeatures+"/z", "")
	rep = f.runOpts(o)
	if n != maxPlanRoles+1 {
		t.Fatalf("bound %d roles, want %d", n, maxPlanRoles+1)
	}
	wantBlocked(t, rep, recipereceipt.CodeLimitExceeded, policy)
	if !strings.Contains(rep.Blocker.Detail, "4097 roles") {
		t.Fatalf("refused by another bound: %+v", rep.Blocker)
	}
}
