package bindingcorrect

import (
	"encoding/json"
	"errors"
	"maps"
	"slices"

	rr "github.com/tesseracode/tesserapatch/internal/recipereceipt"
	"github.com/tesseracode/tesserapatch/internal/store"
)

type preparedEffect struct {
	Scope   rr.Digest
	Checks  []behaviorCheck
	Landing rr.EffectTransition
}

// ExchangeEffect takes compact json.Marshal(EffectRequest) bytes. A
// report with either diagnostic list populated is a refusal. Even a
// successful check establishes consistency only, never authorization.
func ExchangeEffect(root string, raw []byte) ([]byte, error) {
	return exchangeWithBudget(root, raw, rr.NewBudget())
}

func ExchangeEffectWithBudget(root string, raw []byte, budget *rr.Budget) ([]byte, error) {
	return exchangeWithBudget(root, raw, budget)
}

func exchangeWithBudget(root string, raw []byte, budget *rr.Budget) ([]byte, error) {
	if budget.DiagnosticOnly() {
		return nil, errors.New("diagnostic budget cannot produce an effect report")
	}
	q, err := decodeExchange(raw)
	if err != nil {
		return nil, err
	}
	out, err := runExchange(root, q, len(raw), budget)
	if err != nil {
		return nil, err
	}
	return json.Marshal(out)
}

// EffectPlanDiagnostic deliberately carries no executable checks or identities.
type EffectPlanDiagnostic struct {
	Schema, Pin                                string
	MaxTotalBytes, MaxFileBytes, MaxOtherBytes int64
	ChargedBytes, HistoryBlobBytes             int64
	CheckCount                                 int
	Contradicted, Unknown                      []string
	UnverifiedSupersedes                       []SupersessionGap `json:",omitempty"`
	UnmatchedSelectors                         []string          `json:",omitempty"`
}

func DiagnoseEffectPlan(root string, raw []byte, file, total int64, selectors ...string) (EffectPlanDiagnostic, error) {
	var d EffectPlanDiagnostic
	q, err := decodeExchange(raw)
	if err != nil || q.Stage != "plan" || q.Consumed != nil || q.Variants != nil {
		return d, errors.New("expected canonical standalone plan without variants")
	}
	b, err := rr.NewDiagnosticPlanBudget(file, total)
	if err != nil {
		return d, err
	}
	if len(selectors) > 0 {
		return diagnoseSupersession(root, q, len(raw), b, file, total, selectors)
	}
	out, err := runExchange(root, q, len(raw), b)
	if err != nil {
		return d, err
	}
	return EffectPlanDiagnostic{
		Schema: "tpatch/effect-plan-diagnostic/v1", Pin: q.Pin,
		MaxTotalBytes: total, MaxFileBytes: file, MaxOtherBytes: rr.MaxTotalProofBytes,
		ChargedBytes: b.Used(), HistoryBlobBytes: b.HistoryBlobBytes(),
		CheckCount: len(out.Checks), Contradicted: out.Contradicted, Unknown: out.Unknown,
	}, nil
}

func runExchange(root string, q EffectRequest, size int, budget *rr.Budget) (EffectReport, error) {
	repo, err := rr.OpenRepo(root)
	if err != nil {
		return EffectReport{}, err
	}
	c, err := repo.NewCommittedReader(q.Pin, budget)
	if err != nil {
		return EffectReport{}, err
	}
	if err = c.ChargeEffectInput(int64(size)); err != nil {
		return EffectReport{}, err
	}
	var r bindingReport
	out := r.exchange(c, q)
	out.Schema, out.Stage = EffectReportV1, q.Stage
	out.Contradicted, out.Unknown = r.Contradicted, r.Unknown
	return out, nil
}

func (r *bindingReport) exchange(c *rr.CommittedReader, q EffectRequest) (out EffectReport) {
	var plan preparedEffect
	var s bindingScope
	var ok bool
	if q.Consumed != nil {
		s, ok = r.planBinding(c, q.Plan, *q.Consumed, &plan)
	} else {
		plan, ok = r.planStandalone(c, q.Plan, nil)
	}
	if !ok {
		return
	}
	out.Candidate = EffectTarget{c.Commit(), c.EffectTree()}
	out.Original = EffectTarget{plan.Landing.Commit, plan.Landing.Tree}
	out.Structural, out.Scope, out.Checks = r.Structural, plan.Scope, plan.Checks
	trees := map[string]bool{c.EffectTree(): true}
	if q.Stage != "plan" {
		r.checkScopedRuns(c, plan.Scope, plan.Checks, plan.Landing, q.Runs, trees)
		if r.Evidence == (rr.Digest{}) {
			return
		}
		out.Evidence = r.Evidence
		if q.Consumed != nil {
			s.Evidence = r.Evidence
			out.ChildScope = effectDigest("binding-through-successor", s)
			out.ChildCheck = &EffectCheck{Consumer: s.Child.Slug, Obligation: s.Consumed}
			if q.Stage == "check" {
				r.checkChild(c, s, *q.Child, trees)
				out.Binding = r.Binding
			}
		}
	}
	for _, oid := range q.Variants {
		v, valid := r.variant(c, oid, trees)
		if !valid {
			return EffectReport{}
		}
		out.Variants = append(out.Variants, v)
	}
	return
}

// Include registered replacements even when they touched disjoint
// paths. E1 must still prove each generation and each historical hop.
func (r *behaviorReport) planStandalone(c *rr.CommittedReader, p behaviorPlan, gaps *supersessionProbe) (preparedEffect, bool) {
	var zero preparedEffect
	inv := pinnedInventory{Pin: c.Commit(), Old: p.Original.Slug}
	inv = inv.readInventory(c, false)
	if len(inv.Unknown)+len(inv.Contradicted) != 0 {
		r.Unknown, r.Contradicted = inv.Unknown, inv.Contradicted
		return zero, false
	}
	reverse := map[string][]string{}
	for _, owner := range slices.Sorted(maps.Keys(inv.BeforeEdges)) {
		for _, edge := range inv.BeforeEdges[owner] {
			if edge.Kind == store.DependencyKindSupersedes {
				reverse[edge.Slug] = append(reverse[edge.Slug], owner)
			}
		}
	}
	names := []string{inv.Old}
	for i := 0; i < len(names); i++ {
		for _, name := range reverse[names[i]] {
			if !slices.Contains(names, name) {
				names = append(names, name)
			}
			if len(names) > maxEffectWitnesses {
				r.reject("too many effect producers")
				return zero, false
			}
		}
	}
	inv.Generations = map[string]*inventoryGeneration{}
	var roots []effectRoot
	for _, name := range names {
		e, ok := inv.effectManifest(c, name, "candidate")
		if ok {
			inv.recordGeneration(c, name, e.Data)
		}
		g := inv.Generations[name]
		if g == nil {
			r.Unknown, r.Contradicted = inv.Unknown, inv.Contradicted
			return zero, false
		}
		g.ObservedPatch = inv.artifactHash(c, featureRel(name, relPatch), g.PatchSHA256)
		g.ObservedRecipe = inv.artifactHash(c, featureRel(name, relRecipe), g.RecipeSHA256)
		if len(inv.Unknown)+len(inv.Contradicted) != 0 {
			r.Unknown, r.Contradicted = inv.Unknown, inv.Contradicted
			return zero, false
		}
		roots = append(roots, effectRoot{name, *g})
	}
	if roots[0].Generation.Number != p.Original.Number {
		r.reject("wrong original generation")
		return zero, false
	}
	l := (&effectScan{reader: c, gaps: gaps}).lineage(roots...)
	if l.Historical == nil {
		r.Unknown, r.Contradicted = l.Unknown, l.Contradicted
		return zero, false
	}
	if !r.checkEffectLifecycle(c, l) {
		return zero, false
	}
	checks := p.requirements(l, inv)
	if checks == nil {
		r.reject("incomplete producer, retirement or consumer coverage")
		return zero, false
	}
	if gaps != nil {
		gaps.count = len(checks)
		return zero, false
	}
	r.Structural = structuralIdentity(l, c.EffectTree())
	scope := behaviorScope{r.Structural, graphIdentity(inv.BeforeEdges), graphIdentity(inv.AfterEdges), p, checks}
	return preparedEffect{effectDigest("effect-scope", scope), checks, l.Historical[p.Original].Step}, true
}

func (r *behaviorReport) variant(c *rr.CommittedReader, oid string, trees map[string]bool) (EffectVariant, bool) {
	var zero EffectVariant
	if !isFullOID(oid, len(c.Commit())) {
		r.reject("invalid variant commit")
		return zero, false
	}
	view, err := c.EffectView(oid)
	if err != nil {
		r.unavailable(err)
		return zero, false
	}
	if trees[view.EffectTree()] {
		r.reject("unchanged or reused control tree")
		return zero, false
	}
	steps, err := view.EffectHistory(c.Commit())
	if err != nil {
		r.unavailable(err)
		return zero, false
	}
	if len(steps) != 1 || len(steps[0].Changes) == 0 || steps[0].ParentTree != c.EffectTree() {
		r.reject("expected a nonempty direct variant of the pin")
		return zero, false
	}
	trees[view.EffectTree()] = true
	return EffectVariant{oid, view.EffectTree(), effectDigest("effect-variant", steps[0])}, true
}
