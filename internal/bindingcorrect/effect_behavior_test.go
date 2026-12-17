//go:build (darwin && !ios) || (linux && !android)

package bindingcorrect

import (
	"encoding/json"
	"fmt"
	"slices"
	"testing"

	rr "github.com/tesseracode/tesserapatch/internal/recipereceipt"
	"github.com/tesseracode/tesserapatch/internal/store"
)

func TestEffectBehaviorConsumers(t *testing.T) {
	before := map[string][]store.Dependency{
		"old": nil, "next": nil, "child": hard("old"), "left": {{Slug: "child", Kind: "soft"}},
		"right": nil, "other": {{Slug: "next", Kind: "soft"}}, "tail": hard("other"),
		"ignored": {{Slug: "left", Kind: "supersedes"}}, "phantom": nil,
	}
	after := map[string][]store.Dependency{
		"old": nil, "next": nil, "child": hard("next"), "left": nil,
		"right": hard("child"), "other": nil, "tail": nil, "ignored": nil, "phantom": hard("left"),
	}
	got := effectConsumers([]string{"old", "next"}, before, after)
	if !slices.Equal(got, []string{"child", "left", "next", "old", "other", "right", "tail"}) {
		t.Fatal(got)
	}
}

func evidenceBlob(data []byte) behaviorArtifact { return behaviorArtifact{data, rr.DigestOf(data)} }

func observedRuns(f *fixture, c *rr.CommittedReader, s behaviorScope, landing rr.EffectTransition) []behaviorRun {
	return scopedRuns(f, c, effectDigest("effect-scope", s), s.Checks, landing)
}

func scopedRuns(f *fixture, c *rr.CommittedReader, scope rr.Digest, checks []behaviorCheck, landing rr.EffectTransition) []behaviorRun {
	var runs []behaviorRun
	for i, check := range checks {
		run := behaviorRun{Test: evidenceBlob([]byte("definition")), Inputs: evidenceBlob([]byte("fixture")), Environment: evidenceBlob([]byte("runtime"))}
		o := behaviorObservation{scope, check, run.Test.Digest, run.Inputs.Digest, run.Environment.Digest,
			c.Commit(), c.EffectTree(), rr.Digest{}, "pass", "pass", "pass"}
		if check.Landing {
			o.Commit, o.Tree = landing.Commit, landing.Tree
		}
		run.Passing = evidenceBlob(effectBytes("effect-observation", o))
		if !check.Landing {
			for j := range 2 {
				f.write(srcPath("alpha"), fmt.Sprintf("broken %d %d\n", i, j))
				f.git("add", "--", srcPath("alpha"))
				tree := f.git("write-tree")
				oid := f.git("commit-tree", tree, "-p", c.Commit(), "-m", "control")
				v, err := c.EffectView(oid)
				if err != nil {
					f.t.Fatal(err)
				}
				steps, err := v.EffectHistory(c.Commit())
				if err != nil {
					f.t.Fatal(err)
				}
				b := o
				b.Commit, b.Tree, b.Delta = oid, tree, effectDigest("effect-variant", steps[0])
				if j == 0 {
					b.Required = "fail"
				} else {
					b.Forbidden = "fail"
				}
				run.Controls = append(run.Controls, brokenControl{oid, evidenceBlob(effectBytes("effect-observation", b))})
			}
		}
		runs = append(runs, run)
	}
	return runs
}

func TestEffectBehaviorReplacementChain(t *testing.T) {
	f := newFixture(t, "sha1")
	f.land(spec{slug: "alpha", recipe: true})
	f.land(spec{slug: "beta", recipe: true, deps: []store.Dependency{{Slug: "alpha", Kind: "supersedes"}}})
	f.land(spec{slug: "gamma", recipe: true, deps: []store.Dependency{{Slug: "beta", Kind: "supersedes"}}})
	f.setStatus("user", store.StateApplied, hard("gamma"))
	f.setStatus("tail", store.StateApplied, []store.Dependency{{Slug: "user", Kind: "soft"}})
	pin := f.commit("registered consumers")
	c := lineageReader(f, pin, rr.NewBudget())
	roots := []effectRoot{witnessRoot(f, "gamma")}
	l := proveEffectLineage(c, roots...)
	inv := pinnedInventory{Pin: pin, Old: "alpha"}
	inv = inv.readInventory(c, false)
	old := observable{"original", "available", "no-write"}
	p := behaviorPlan{Original: effectKey{"alpha", 1}, External: []string{}, Obligations: []effectObligation{{Original: old, Candidate: old}}}
	users := []string{"alpha", "beta", "gamma", "tail", "user"}
	checks := []behaviorCheck{{"alpha", old, true}}
	for _, user := range users {
		checks = append(checks, behaviorCheck{user, old, false})
	}
	if len(l.Historical) != 3 || len(inv.Unknown)+len(inv.Contradicted) != 0 {
		t.Fatalf("fixture: %+v %+v", l, inv)
	}
	for _, n := range []int{3, len(checks)} {
		scope := behaviorScope{structuralIdentity(l, c.EffectTree()), graphIdentity(inv.BeforeEdges), graphIdentity(inv.AfterEdges), p, checks[:n]}
		runs := observedRuns(f, c, scope, l.Historical[p.Original].Step)
		got := assessEffectBehavior(lineageReader(f, pin, rr.NewBudget()), roots, p, runs)
		if (got.Evidence != (rr.Digest{})) != (n == len(checks)) {
			t.Errorf("%d rows: %+v", n, got)
		}
	}
	partial := proveEffectLineage(c, witnessRoot(f, "beta"))
	if len(partial.Historical) != 2 || p.requirements(partial, inv) != nil {
		t.Error("missing gamma witness did not block coverage")
	}
	o := &p.Obligations[0]
	o.Replacement = effectKey{"beta", 1}
	o.Candidate = observable{"replacement", "ready", "no-leak"}
	for _, user := range users {
		o.Retirement = append(o.Retirement, retirementReview{user, true})
	}
	if len(p.requirements(l, inv)) != len(checks) {
		t.Error("complete retirement coverage refused")
	}
	o.Retirement = o.Retirement[:2]
	if p.requirements(l, inv) != nil || l.relation(effectKey{"gamma", 1}, p.Original, "supersedes") {
		t.Error("incomplete retirement or inferred transitive supersession")
	}
}

func TestEffectBehaviorEvidence(t *testing.T) {
	for _, retire := range []bool{false, true} {
		t.Run(fmt.Sprint(retire), func(t *testing.T) {
			f := newFixture(t, "sha1")
			a := f.land(spec{slug: "alpha", recipe: true})
			old := observable{"original", "available", "no-write"}
			o := effectObligation{Original: old, Candidate: old}
			p := behaviorPlan{Original: effectKey{"alpha", 1}, External: []string{}}
			roots := []effectRoot{witnessRoot(f, "alpha")}
			users := []string{"alpha"}
			if retire {
				sharedLanding(f, "beta", []store.Dependency{{Slug: "alpha", Kind: "supersedes"}}, a.src)
				f.setStatus("child", store.StateApplied, hard("alpha"))
				f.setStatus("tail", store.StateApplied, []store.Dependency{{Slug: "beta", Kind: "soft"}})
				f.commit("users")
				p.Child, p.Successor = "child", "beta"
				p.External = []string{"external"}
				users = []string{"alpha", "beta", "child", "external", "tail"}
				o.Candidate = observable{"replacement", "ready", "no-leak"}
				o.Replacement = effectKey{"beta", 1}
				for _, u := range users {
					o.Retirement = append(o.Retirement, retirementReview{u, true})
				}
			}
			p.Obligations = []effectObligation{o}
			pin := f.head()
			c := lineageReader(f, pin, rr.NewBudget())
			l := proveEffectLineage(c, roots...)
			inv := pinnedInventory{Pin: pin, Child: p.Child, Old: "alpha", Successor: p.Successor}
			inv = inv.readInventory(c, false)
			checks := []behaviorCheck{{"alpha", old, true}}
			for _, u := range users {
				checks = append(checks, behaviorCheck{u, o.Candidate, false})
			}
			if !slices.Equal(p.requirements(l, inv), checks) {
				t.Fatalf("scope: %+v %+v", l, inv)
			}
			s := behaviorScope{structuralIdentity(l, c.EffectTree()), graphIdentity(inv.BeforeEdges), graphIdentity(inv.AfterEdges), p, checks}
			landing := l.Historical[p.Original].Step
			runs := observedRuns(f, c, s, landing)
			b := rr.NewBudget()
			got := assessEffectBehavior(lineageReader(f, pin, b), roots, p, runs)
			if got.Evidence == (rr.Digest{}) || got.Structural != s.Structural {
				t.Fatalf("%+v", got)
			}
			if retire {
				o.Retirement[2].NoLongerRequired = false
				if p.bounded() {
					t.Fatal("still required")
				}
				o.Retirement[2].NoLongerRequired = true
				o.Retirement[2].Consumer = "external"
				if p.requirements(l, inv) != nil {
					t.Fatal("duplicate retirement")
				}
				return
			}
			for _, extra := range []int64{0, 1} {
				budget := rr.NewBudget()
				if err := budget.Charge(rr.MaxTotalProofBytes - b.Used() + extra); err != nil {
					t.Fatal(err)
				}
				again := assessEffectBehavior(lineageReader(f, pin, budget), roots, p, runs)
				if extra == 0 && (again.Evidence != got.Evidence || budget.Used() != rr.MaxTotalProofBytes) ||
					extra == 1 && (again.Evidence != (rr.Digest{}) || len(again.Unknown) == 0) {
					t.Fatalf("extra %d: %+v", extra, again)
				}
			}
			for _, bad := range [][]behaviorRun{runs[1:], append(slices.Clone(runs), runs[1]), {runs[0], runs[0]}} {
				if assessEffectBehavior(lineageReader(f, pin, rr.NewBudget()), roots, p, bad).Evidence != (rr.Digest{}) {
					t.Fatal("wrong row set")
				}
			}
			for name, change := range map[string]func(*behaviorRun){
				"hash":            func(r *behaviorRun) { r.Passing.Digest.Length++ },
				"inputs":          func(r *behaviorRun) { r.Inputs = evidenceBlob([]byte("other")) },
				"environment":     func(r *behaviorRun) { r.Environment = evidenceBlob([]byte("other")) },
				"test":            func(r *behaviorRun) { r.Test = evidenceBlob([]byte("other")) },
				"missing":         func(r *behaviorRun) { r.Controls = r.Controls[:1] },
				"reused":          func(r *behaviorRun) { r.Controls[1] = r.Controls[0] },
				"wrong assertion": func(r *behaviorRun) { slices.Reverse(r.Controls) },
				"pin":             func(r *behaviorRun) { r.Controls[0].Commit = pin },
				"noncanonical":    func(r *behaviorRun) { r.Passing = evidenceBlob(append(slices.Clone(r.Passing.Data), '\n')) },
				"oversize":        func(r *behaviorRun) { r.Test = evidenceBlob(make([]byte, rr.MaxFileBytes+1)) },
			} {
				t.Run(name, func(t *testing.T) {
					bad := slices.Clone(runs)
					bad[1].Controls = slices.Clone(runs[1].Controls)
					change(&bad[1])
					var report behaviorReport
					report.checkRuns(c, s, landing, bad)
					if report.Evidence != (rr.Digest{}) || len(report.Unknown)+len(report.Contradicted) == 0 {
						t.Fatal("accepted")
					}
				})
			}
			for field, mutate := range map[string]func(*behaviorObservation){
				"setup":       func(o *behaviorObservation) { o.Setup = "fail" },
				"unknown":     func(o *behaviorObservation) { o.Required = "unknown" },
				"both":        func(o *behaviorObservation) { o.Forbidden = "fail" },
				"tree":        func(o *behaviorObservation) { o.Tree = c.EffectTree() },
				"delta":       func(o *behaviorObservation) { o.Delta.Length++ },
				"scope":       func(o *behaviorObservation) { o.Scope.Length++ },
				"environment": func(o *behaviorObservation) { o.Environment.Length++ },
			} {
				bad := slices.Clone(runs)
				bad[1].Controls = slices.Clone(runs[1].Controls)
				raw := bad[1].Controls[0].Result.Data
				var decoded struct{ Record behaviorObservation }
				if err := json.Unmarshal(raw, &decoded); err != nil {
					t.Fatal(err)
				}
				mutate(&decoded.Record)
				bad[1].Controls[0].Result = evidenceBlob(effectBytes("effect-observation", decoded.Record))
				var report behaviorReport
				report.checkRuns(c, s, landing, bad)
				if report.Evidence != (rr.Digest{}) {
					t.Fatal(field)
				}
			}
			p.External = nil
			if p.bounded() {
				t.Fatal("unreviewed users")
			}
		})
	}
}
