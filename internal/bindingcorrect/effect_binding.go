package bindingcorrect

import (
	"cmp"
	"maps"
	"slices"
	"strings"

	"github.com/tesseracode/tesserapatch/internal/candidate"
	rr "github.com/tesseracode/tesserapatch/internal/recipereceipt"
	"github.com/tesseracode/tesserapatch/internal/store"
	"github.com/tesseracode/tesserapatch/internal/workflow"
)

type bindingScope struct {
	Pin, Tree                           string
	Before, After, Structural, Evidence rr.Digest
	Child, Old, Successor               effectRoot
	Original, Proposed                  store.GenerationDependency
	Consumed                            observable
}

type bindingReport struct {
	behaviorReport
	Binding rr.Digest
}

// Consistency only. Neither the proposed row nor a caller's E1/E2 digest
// is an input to historical replay.
func assessEffectBinding(c *rr.CommittedReader, p behaviorPlan, consumed observable, runs []behaviorRun, child behaviorRun) bindingReport {
	var r bindingReport
	trees := map[string]bool{c.EffectTree(): true}
	s, ok := r.prepareBinding(c, p, consumed, runs, trees)
	if !ok {
		return r
	}
	r.checkChild(c, s, child, trees)
	return r
}

func (r *bindingReport) checkChild(c *rr.CommittedReader, s bindingScope, child behaviorRun, trees map[string]bool) {
	var proof behaviorReport
	proof.checkScopedRuns(c, effectDigest("binding-through-successor", s),
		[]behaviorCheck{{Consumer: s.Child.Slug, Obligation: s.Consumed}}, rr.EffectTransition{}, []behaviorRun{child}, trees)
	if proof.Evidence == (rr.Digest{}) {
		r.Unknown, r.Contradicted = proof.Unknown, proof.Contradicted
		return
	}
	r.Binding = effectDigest("prospective-binding", struct {
		Scope      bindingScope
		ChildProof rr.Digest
	}{s, proof.Evidence})
}

func (r *bindingReport) prepareBinding(c *rr.CommittedReader, p behaviorPlan, consumed observable, runs []behaviorRun, trees map[string]bool) (bindingScope, bool) {
	var plan preparedEffect
	s, ok := r.planBinding(c, p, consumed, &plan)
	if !ok {
		return s, false
	}
	if len(plan.Checks) != len(runs) {
		r.reject("incomplete producer, retirement or consumer coverage")
		return s, false
	}
	r.checkScopedRuns(c, plan.Scope, plan.Checks, plan.Landing, runs, trees)
	s.Evidence = r.Evidence
	return s, r.Evidence != (rr.Digest{})
}

func (r *bindingReport) planBinding(c *rr.CommittedReader, p behaviorPlan, consumed observable, plan *preparedEffect) (bindingScope, bool) {
	var s bindingScope
	if !p.bounded() || p.Child == "" || !consumed.valid() {
		r.reject("invalid prospective plan")
		return s, false
	}
	if err := c.ChargeEffectInput(int64(len(effectBytes("binding-plan", struct {
		Plan     behaviorPlan
		Consumed observable
	}{p, consumed})))); err != nil {
		r.unavailable(err)
		return s, false
	}
	inv := diagnosePinnedInventory(c, p.Child, p.Original.Slug, p.Successor)
	if len(inv.Unknown)+len(inv.Contradicted) != 0 {
		r.Unknown, r.Contradicted = inv.Unknown, inv.Contradicted
		return s, false
	}
	root := func(name string) effectRoot { return effectRoot{name, *inv.Generations[name]} }
	s.Child, s.Old, s.Successor = root(inv.Child), root(inv.Old), root(inv.Successor)
	next := effectKey{inv.Successor, s.Successor.Generation.Number}
	if p.Original.Number != s.Old.Generation.Number || !slices.ContainsFunc(p.Obligations, func(o effectObligation) bool {
		return o.Candidate == consumed && (o.Replacement == (effectKey{}) || o.Replacement == next)
	}) {
		r.reject("wrong original generation or consumed successor obligation")
		return s, false
	}

	// Pin every retained hard prerequisite independently, including shared
	// ancestors. OLD's own dependencies recurse only at their recorded epochs.
	roots := []effectRoot{s.Old}
	for _, name := range inv.Closure {
		roots = append(roots, root(name))
	}
	l := proveEffectLineage(c, roots...)
	if l.Historical == nil {
		r.Unknown, r.Contradicted = l.Unknown, l.Contradicted
		return s, false
	}
	for _, fixed := range roots {
		key := effectKey{fixed.Slug, fixed.Generation.Number}
		landing := l.Historical[key]
		if graphIdentity(map[string][]store.Dependency{key.Slug: landing.Declarations}) !=
			graphIdentity(map[string][]store.Dependency{key.Slug: inv.BeforeEdges[key.Slug]}) {
			r.reject(key.Slug + ": declarations changed since landing")
			return s, false
		}
	}
	s.Original = s.Old.Generation.direct(inv.Old, store.DependencyKindHard)
	s.Proposed = *inv.Proposed
	// Full entry equality was proved by E1, including uniqueness and
	// landing-time declarations. Hard reachability alone isn't directness.
	if !slices.Contains(s.Child.Generation.Recorded, s.Original) ||
		!slices.Contains(s.Successor.Generation.Recorded, s.Old.Generation.direct(inv.Old, store.DependencyKindSupersedes)) {
		r.reject("missing direct original or successor row")
		return s, false
	}
	if !r.checkEffectLifecycle(c, l) {
		return s, false
	}
	checks := p.requirements(l, inv)
	if checks == nil {
		r.reject("incomplete producer, retirement or consumer coverage")
		return s, false
	}
	s.Pin, s.Tree = c.Commit(), c.EffectTree()
	s.Before, s.After = graphIdentity(inv.BeforeEdges), graphIdentity(inv.AfterEdges)
	r.Structural = structuralIdentity(l, s.Tree)
	scope := behaviorScope{r.Structural, s.Before, s.After, p, checks}
	*plan = preparedEffect{effectDigest("effect-scope", scope), checks, l.Historical[p.Original].Step}
	s.Structural, s.Consumed = r.Structural, consumed
	return s, true
}

// Restrict this assessment to committed candidates without transaction
// residue. Absence here says nothing about any live workspace.
func (r *behaviorReport) checkEffectLifecycle(c *rr.CommittedReader, l effectLineage) bool {
	lanes := []string{rr.RecipeLaneRoot, ".tpatch/local/intent-prepare", ".tpatch/local/land-journal", ".tpatch/reconcile-candidates"}
	for _, path := range lanes {
		e, err := c.Lookup(path, rr.MaxFileBytes, false)
		if err != nil {
			r.unavailable(err)
			return false
		}
		if e.Kind != rr.EntryAbsent {
			r.Unknown = append(r.Unknown, path+": pending lane clearance unproven")
			return false
		}
	}
	keys := slices.SortedFunc(maps.Keys(l.Historical), func(a, b effectKey) int {
		return cmp.Or(cmp.Compare(a.Slug, b.Slug), cmp.Compare(a.Number, b.Number))
	})
	for _, key := range keys {
		landing := l.Historical[key]
		path := featureRel(key.Slug, relStatus)
		if !r.checkBindingStatus(c, key.Slug, landing.Step.Commit) {
			return false
		}
		for _, step := range landing.Later {
			for _, change := range step.Changes {
				if change.Path == path && !r.checkBindingStatus(c, key.Slug, step.Commit) {
					return false
				}
				for _, lane := range lanes {
					if change.Path == lane || strings.HasPrefix(change.Path, lane+"/") {
						r.Unknown = append(r.Unknown, lane+": unresolved historical lane change")
						return false
					}
				}
			}
		}
	}
	return true
}

func (r *behaviorReport) checkBindingStatus(c *rr.CommittedReader, name, oid string) bool {
	view, err := c.EffectView(oid)
	if err != nil {
		r.unavailable(err)
		return false
	}
	e, err := view.Lookup(featureRel(name, relStatus), view.FileLimit(), true)
	if err != nil {
		r.unavailable(err)
		return false
	}
	st, err := decodeStatus(e.Data)
	if err != nil || st.Slug != name || !store.ValidFeatureState(st.State) {
		r.Unknown = append(r.Unknown, name+": lifecycle unavailable at "+oid)
		return false
	}
	if ptr := st.Reconcile.OperationCandidate; ptr != nil {
		expected, err := candidate.CandidateDirectoryRelative(name, ptr.CandidateID)
		if err != nil || store.ValidateOperationCandidateSummary(ptr) != nil || ptr.Path != expected {
			r.Unknown = append(r.Unknown, name+": invalid operation candidate at "+oid)
			return false
		}
		if ptr.Status == candidate.CandidateStatusPending || ptr.Status == candidate.CandidateStatusStale {
			r.reject(name + ": unresolved operation candidate at " + oid)
			return false
		}
	}
	if st.Reconcile.ShadowPath != "" {
		r.reject(name + ": unresolved shadow at " + oid)
		return false
	}
	if !supersederHealthy(st) || st.Rejection != nil || workflow.RecordPendingBaselineCandidate(st) ||
		st.Verify != nil && !st.Verify.Passed || st.Reconcile.FailedFiles != 0 {
		r.reject(name + ": lifecycle or failed attempt at " + oid)
		return false
	}
	switch st.Reconcile.Outcome {
	case "", store.ReconcileUpstreamed, store.ReconcileReapplied, store.ReconcileStillNeeded:
		return true
	default:
		r.Unknown = append(r.Unknown, name+": unsupported reconcile outcome at "+oid)
		return false
	}
}
