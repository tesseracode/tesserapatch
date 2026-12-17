//go:build (darwin && !ios) || (linux && !android)

package bindingcorrect

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"

	rr "github.com/tesseracode/tesserapatch/internal/recipereceipt"
	"github.com/tesseracode/tesserapatch/internal/store"
)

func bindingPlan() behaviorPlan {
	o := observable{"lookup", "found", "no-write"}
	return behaviorPlan{Original: effectKey{"alpha", 1}, Child: "child", Successor: "next",
		External: []string{}, Obligations: []effectObligation{{Original: o, Candidate: o}}}
}

func TestEffectBindingEvidence(t *testing.T) {
	for _, shared := range []bool{false, true} {
		f := newFixture(t, "sha1")
		p := bindingPlan()
		o := p.Obligations[0].Candidate
		f.land(spec{slug: "base", recipe: true})
		f.land(spec{slug: "alpha", recipe: true, deps: hard("base")})
		f.land(spec{slug: "child", recipe: true, deps: hard("alpha", "base")})
		path := srcPath("next")
		if shared {
			path = srcPath("alpha")
		}
		pin := sharedLanding(f, "next", []store.Dependency{{Slug: "alpha", Kind: "supersedes"}, {Slug: "base", Kind: "hard"}}, path)
		c := lineageReader(f, pin, rr.NewBudget())
		inv := diagnosePinnedInventory(c, "child", "alpha", "next")
		l := proveEffectLineage(c, witnessRoot(f, "child"), witnessRoot(f, "next"))
		checks := []behaviorCheck{{"alpha", o, true}, {"alpha", o, false}, {"child", o, false}, {"next", o, false}}
		scope := behaviorScope{structuralIdentity(l, c.EffectTree()), graphIdentity(inv.BeforeEdges), graphIdentity(inv.AfterEdges), p, checks}
		if l.Historical == nil || !slices.Equal(p.requirements(l, inv), checks) {
			t.Fatalf("fixture: %+v %+v", inv, l)
		}
		runs := observedRuns(f, c, scope, l.Historical[p.Original].Step)
		var prep bindingReport
		s, ok := prep.prepareBinding(c, p, o, runs, map[string]bool{c.EffectTree(): true})
		if !ok {
			t.Fatalf("prepare: %+v", prep)
		}
		child := scopedRuns(f, c, effectDigest("binding-through-successor", s), checks[2:3], rr.EffectTransition{})[0]
		run := func(b *rr.Budget, rows []behaviorRun, proof behaviorRun) bindingReport {
			return assessEffectBinding(lineageReader(f, pin, b), p, o, rows, proof)
		}
		b := rr.NewBudget()
		got := run(b, runs, child)
		if got.Binding == (rr.Digest{}) || got.Evidence != prep.Evidence || got.Structural != scope.Structural || len(got.Unknown)+len(got.Contradicted) != 0 {
			t.Fatalf("shared=%t: %+v", shared, got)
		}
		if shared {
			continue
		}
		if run(rr.NewBudget(), runs, child).Binding != got.Binding {
			t.Fatal("unstable binding")
		}
		short := rr.NewBudget()
		if err := short.Charge(rr.MaxTotalProofBytes - b.Used() + 1); err != nil {
			t.Fatal(err)
		}
		if bad := run(short, runs, child); bad.Binding != (rr.Digest{}) || len(bad.Unknown) == 0 || bad.Evidence != got.Evidence {
			t.Fatalf("shared budget: %+v", bad)
		}
		for _, name := range []string{"reuse", "partial", "stale", "swapped", "inputs", "missing-e2", "oversize"} {
			bad, rows := child, runs
			bad.Controls = slices.Clone(child.Controls)
			switch name {
			case "reuse":
				bad = runs[2]
			case "partial":
				bad.Controls = bad.Controls[:1]
			case "stale":
				bad.Controls[1].Result = runs[2].Controls[1].Result
			case "swapped":
				slices.Reverse(bad.Controls)
			case "inputs":
				bad.Inputs = evidenceBlob([]byte("different"))
			case "missing-e2":
				rows = runs[:3]
			case "oversize":
				bad.Test = evidenceBlob(make([]byte, rr.MaxFileBytes+1))
			}
			if refused := run(rr.NewBudget(), rows, bad); refused.Binding != (rr.Digest{}) || len(refused.Unknown)+len(refused.Contradicted) == 0 {
				t.Errorf("%s: %+v", name, refused)
			}
		}
	}
}

func TestEffectBindingPointers(t *testing.T) {
	f := newFixture(t, "sha1")
	f.land(spec{slug: "alpha", recipe: true})
	child := f.land(spec{slug: "child", recipe: true, deps: hard("alpha")})
	f.land(spec{slug: "next", recipe: true, deps: []store.Dependency{{Slug: "alpha", Kind: "supersedes"}}})
	base := f.head()
	path := featureRel("child", relStatus)
	original := f.read(path)
	p := bindingPlan()
	for _, name := range []string{"pending", "shadow", "stale", "malformed"} {
		t.Run(name, func(t *testing.T) {
			st, err := decodeStatus([]byte(original))
			if err != nil {
				t.Fatal(err)
			}
			if name == "shadow" {
				st.Reconcile.ShadowPath = ".tpatch/shadow/child"
			} else {
				ptr := &store.OperationCandidateSummary{CandidateID: "rc_aaaaaaaaaaaa", Path: ".tpatch/reconcile-candidates/child/rc_aaaaaaaaaaaa", Status: name, SourceFeatureState: "applied"}
				if (store.ValidateOperationCandidateSummary(ptr) != nil) != (name == "malformed") {
					t.Fatal("unexpected fixture validity")
				}
				st.Reconcile.OperationCandidate = ptr
			}
			data, err := json.Marshal(st)
			if err != nil {
				t.Fatal(err)
			}
			f.write(path, string(data))
			f.git("add", "--", path)
			pin := f.git("commit-tree", f.git("write-tree"), "-p", base, "-m", "unresolved pointer")
			restored := f.git("commit-tree", f.git("rev-parse", base+"^{tree}"), "-p", pin, "-m", "restore status")
			f.write(path, original)
			f.git("add", "--", path)
			for _, at := range []string{pin, restored} {
				r := assessEffectBinding(lineageReader(f, at, rr.NewBudget()), p, p.Obligations[0].Candidate, nil, behaviorRun{})
				findings := r.Contradicted
				if name == "malformed" {
					findings = r.Unknown
				}
				if r.Binding != (rr.Digest{}) || !strings.Contains(strings.Join(findings, " "), "child:") || !strings.Contains(strings.Join(findings, " "), pin) {
					t.Errorf("expected pointer refusal at %s: %+v", pin, r)
				}
			}
			var report bindingReport
			if !report.checkBindingStatus(lineageReader(f, base, rr.NewBudget()), "child", child.commit) {
				t.Fatal("clean original status refused")
			}
		})
	}
}

func TestEffectBindingHistory(t *testing.T) {
	for _, name := range []string{"later-child", "later-next", "wrong-generation", "cycle", "proposed-only", "pending", "blocked", "old-history", "retained-stale"} {
		t.Run(name, func(t *testing.T) {
			f := newFixture(t, "sha1")
			p := bindingPlan()
			f.land(spec{slug: "base", recipe: true})
			f.land(spec{slug: "alpha", recipe: true, deps: hard("base")})
			child, next := hard("alpha"), []store.Dependency{{Slug: "alpha", Kind: "supersedes"}}
			if name == "later-child" {
				child = nil
			}
			if name == "later-next" {
				next = nil
			}
			if name == "retained-stale" {
				child = hard("alpha", "base")
			}
			if name == "proposed-only" {
				f.land(spec{slug: "next", recipe: true, deps: next})
				sharedLanding(f, "child", child, srcPath("next"))
			} else {
				f.land(spec{slug: "child", recipe: true, deps: child})
				if name == "cycle" {
					next = append(next, hard("child")...)
				}
				f.land(spec{slug: "next", recipe: true, deps: next})
			}
			want := "conflicting historical identity"
			switch name {
			case "later-child", "later-next":
				owner, kind := "child", "hard"
				if name == "later-next" {
					owner, kind = "next", "supersedes"
				}
				g := effectTuple(f.latest("alpha"))
				f.latest(owner).Dependencies = []store.GenerationDependency{g.direct("alpha", kind)}
				f.saveManifest(owner)
				f.setStatus(owner, store.StateApplied, []store.Dependency{{Slug: "alpha", Kind: kind}})
			case "wrong-generation":
				f.latest("next").Dependencies[0].ParentGeneration++
				f.saveManifest("next")
				want = "stale parent tuple"
			case "cycle":
				want = "after: invalid graph"
			case "proposed-only":
				want = "displaced unbound owner"
			case "pending":
				f.write(rr.RecipeLaneRoot+"/child/recipe-txn/journal.json", "{}")
				want = "pending lane"
			case "blocked":
				f.setStatus("child", store.StateUnapplied, child)
				f.commit("blocked")
				f.setStatus("child", store.StateApplied, child)
				want = "lifecycle"
			case "old-history", "retained-stale":
				g := f.latest("base")
				f.gens["base"] = append(f.gens["base"], f.generation("base", 2, g.PatchSHA256, g.GitPatchID, g.RecipeSHA256, f.head(), srcPath("base"), []store.GenerationDependency{}))
				f.saveManifest("base")
				want = "stale parent tuple"
				if name == "old-history" {
					// Keep the historical product intact; only the pinned
					// manifest advances outside the retained closure.
					want = "incomplete producer"
				}
			}
			pin := f.commit("candidate")
			got := assessEffectBinding(lineageReader(f, pin, rr.NewBudget()), p, p.Obligations[0].Candidate, nil, behaviorRun{})
			if got.Binding != (rr.Digest{}) || !strings.Contains(strings.Join(append(got.Unknown, got.Contradicted...), " "), want) {
				t.Fatalf("want %s: %+v", want, got)
			}
		})
	}
}
