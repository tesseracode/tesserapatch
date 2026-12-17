package bindingcorrect

import (
	"bytes"
	"fmt"
	"maps"
	"slices"

	rr "github.com/tesseracode/tesserapatch/internal/recipereceipt"
	"github.com/tesseracode/tesserapatch/internal/store"
)

const maxBehaviorChecks = 4096

type observable struct {
	Name, Required, Forbidden string
}

type effectObligation struct {
	Original, Candidate observable
	Replacement         effectKey // zero for preservation
	Retirement          []retirementReview
}

type retirementReview struct {
	Consumer         string
	NoLongerRequired bool
}

// Fixed independently of the submitted runs. A nil external inventory
// means not reviewed; a non-nil empty one explicitly reports no users.
type behaviorPlan struct {
	Original         effectKey
	Obligations      []effectObligation
	External         []string
	Child, Successor string // both empty for standalone review
}

type behaviorCheck struct {
	Consumer   string
	Obligation observable
	Landing    bool
}

type behaviorScope struct {
	Structural, Before, After rr.Digest
	Plan                      behaviorPlan
	Checks                    []behaviorCheck
}

type behaviorArtifact struct {
	Data   []byte
	Digest rr.Digest
}

type behaviorRun struct {
	Test, Inputs, Environment behaviorArtifact
	Passing                   behaviorArtifact
	Controls                  []brokenControl
}

type brokenControl struct {
	Commit string
	Result behaviorArtifact
}

type behaviorObservation struct {
	Scope                      rr.Digest
	Check                      behaviorCheck
	Test, Inputs, Environment  rr.Digest
	Commit, Tree               string
	Delta                      rr.Digest
	Setup, Required, Forbidden string
}

type behaviorReport struct {
	Structural, Evidence  rr.Digest
	Contradicted, Unknown []string
}

func (r *behaviorReport) reject(reason string) {
	r.Contradicted = append(r.Contradicted, reason)
}

func (r *behaviorReport) unavailable(err error) {
	r.Unknown = append(r.Unknown, fmt.Sprintf("%s: %v", rr.CodeOf(err), err))
}

func behaviorName(s string) bool { return len(s) <= 128 && canonical(s) }

func (o observable) valid() bool {
	return behaviorName(o.Name) && behaviorName(o.Required) && behaviorName(o.Forbidden) && o.Required != o.Forbidden
}

// Never reuse a visited set across graphs: a shared intermediate can
// have different downstream users on either side of the proposed edge.
func effectConsumers(producers []string, graphs ...map[string][]store.Dependency) []string {
	union := map[string]bool{}
	for _, graph := range graphs {
		reverse := map[string][]string{}
		for owner, edges := range graph {
			for _, d := range edges {
				if d.Kind == store.DependencyKindHard || d.Kind == store.DependencyKindSoft {
					reverse[d.Slug] = append(reverse[d.Slug], owner)
				}
			}
		}
		seen := map[string]bool{}
		queue := slices.Clone(producers)
		for i := 0; i < len(queue); i++ {
			name := queue[i]
			if _, ok := graph[name]; !ok {
				return nil
			}
			if !seen[name] {
				seen[name], union[name] = true, true
				queue = append(queue, reverse[name]...)
			}
		}
	}
	return slices.Sorted(maps.Keys(union))
}

func (p behaviorPlan) bounded() bool {
	if !behaviorName(p.Original.Slug) || p.Original.Number < 1 || len(p.Obligations) == 0 || len(p.Obligations) > maxBehaviorChecks ||
		p.External == nil || len(p.External) > maxBehaviorChecks ||
		(p.Child != "" || p.Successor != "") && (!behaviorName(p.Child) || !behaviorName(p.Successor) || p.Child == p.Successor || p.Child == p.Original.Slug || p.Successor == p.Original.Slug) {
		return false
	}
	for i, s := range p.External {
		if !behaviorName(s) || i > 0 && p.External[i-1] >= s {
			return false
		}
	}
	left := maxBehaviorChecks
	names := map[string]bool{}
	for i, o := range p.Obligations {
		if !o.Original.valid() || !o.Candidate.valid() || names[o.Original.Name] || names[o.Candidate.Name] ||
			i > 0 && p.Obligations[i-1].Original.Name >= o.Original.Name {
			return false
		}
		names[o.Original.Name], names[o.Candidate.Name] = true, true
		if o.Replacement == (effectKey{}) {
			if o.Original != o.Candidate || o.Retirement != nil {
				return false
			}
			continue
		}
		if !behaviorName(o.Replacement.Slug) || o.Replacement.Number < 1 || o.Original.Name == o.Candidate.Name || len(o.Retirement) > left {
			return false
		}
		left -= len(o.Retirement)
		for _, v := range o.Retirement {
			if !behaviorName(v.Consumer) || !v.NoLongerRequired {
				return false
			}
		}
	}
	return true
}

func (p behaviorPlan) requirements(l effectLineage, inv pinnedInventory) []behaviorCheck {
	if l.Historical[p.Original] == nil {
		return nil
	}
	// Expand coverage, not displacement authority. Each registered hop
	// needs its own generation-specific witness, even for preservation.
	queue := []effectKey{p.Original}
	seen := map[effectKey]bool{p.Original: true}
	var producers []string
	direct := false
	for i := 0; i < len(queue); i++ {
		parent := queue[i]
		producers = append(producers, parent.Slug)
		witnessed := map[string]bool{}
		for key := range l.Historical {
			if !l.relation(key, parent, store.DependencyKindSupersedes) {
				continue
			}
			witnessed[key.Slug] = true
			if !seen[key] {
				seen[key] = true
				queue = append(queue, key)
			}
		}
		if parent == p.Original {
			direct = witnessed[p.Successor]
		}
		for owner, edges := range inv.BeforeEdges {
			for _, d := range edges {
				if d.Kind == store.DependencyKindSupersedes && d.Slug == parent.Slug && !witnessed[owner] {
					return nil
				}
			}
		}
	}
	for _, o := range p.Obligations {
		if o.Replacement != (effectKey{}) {
			if !l.relation(o.Replacement, p.Original, store.DependencyKindSupersedes) {
				return nil
			}
		}
	}
	graphs := []map[string][]store.Dependency{inv.BeforeEdges}
	if p.Child != "" {
		graphs = append(graphs, inv.AfterEdges)
		if !direct {
			return nil
		}
	}
	users := effectConsumers(producers, graphs...)
	if users == nil {
		return nil
	}
	for _, name := range p.External {
		if _, registered := inv.BeforeEdges[name]; registered {
			return nil
		}
		users = append(users, name)
	}
	slices.Sort(users)
	if len(users)+1 > maxBehaviorChecks/len(p.Obligations) {
		return nil
	}
	var checks []behaviorCheck
	for _, o := range p.Obligations {
		checks = append(checks, behaviorCheck{p.Original.Slug, o.Original, true})
		for i, u := range users {
			if o.Replacement != (effectKey{}) && (len(o.Retirement) != len(users) || o.Retirement[i].Consumer != u) {
				return nil
			}
			checks = append(checks, behaviorCheck{u, o.Candidate, false})
		}
	}
	return checks
}

// The only entry point: derive both records on one reader. A digest
// identifies consistent observations, not adequate tests or trusted review.
func assessEffectBehavior(c *rr.CommittedReader, roots []effectRoot, p behaviorPlan, runs []behaviorRun) behaviorReport {
	var r behaviorReport
	if !p.bounded() || len(roots) > maxEffectWitnesses {
		r.reject("invalid or unbounded review plan")
		return r
	}
	if err := c.ChargeEffectInput(int64(len(effectBytes("effect-plan", p)))); err != nil {
		r.unavailable(err)
		return r
	}
	l := proveEffectLineage(c, roots...)
	if l.Historical == nil {
		r.Contradicted, r.Unknown = l.Contradicted, l.Unknown
		return r
	}
	r.Structural = structuralIdentity(l, c.EffectTree())
	inv := pinnedInventory{Pin: c.Commit(), Child: p.Child, Old: p.Original.Slug, Successor: p.Successor}
	inv = inv.readInventory(c, false)
	if len(inv.Unknown)+len(inv.Contradicted) != 0 {
		r.Contradicted, r.Unknown = inv.Contradicted, inv.Unknown
		return r
	}
	checks := p.requirements(l, inv)
	if checks == nil || len(checks) != len(runs) {
		r.reject("incomplete producer, retirement or consumer coverage")
		return r
	}
	scope := behaviorScope{r.Structural, graphIdentity(inv.BeforeEdges), graphIdentity(inv.AfterEdges), p, checks}
	r.checkRuns(c, scope, l.Historical[p.Original].Step, runs)
	return r
}

func (r *behaviorReport) artifact(c *rr.CommittedReader, a behaviorArtifact) bool {
	if err := c.ChargeEffectInput(int64(len(a.Data))); err != nil {
		r.unavailable(err)
		return false
	}
	if len(a.Data) == 0 || rr.DigestOf(a.Data) != a.Digest {
		r.reject("missing or mismatched artifact")
		return false
	}
	return true
}

// The raw result is the exact canonical observation, not a free-standing
// success flag beside opaque output. No command is parsed or executed.
func (r *behaviorReport) result(c *rr.CommittedReader, a behaviorArtifact, want behaviorObservation) bool {
	if !r.artifact(c, a) {
		return false
	}
	if !bytes.Equal(a.Data, effectBytes("effect-observation", want)) {
		r.reject("unexpected observation for " + want.Check.Consumer + ": " + want.Check.Obligation.Name)
		return false
	}
	return true
}

func (r *behaviorReport) checkRuns(c *rr.CommittedReader, s behaviorScope, landing rr.EffectTransition, runs []behaviorRun) {
	r.checkScopedRuns(c, effectDigest("effect-scope", s), s.Checks, landing, runs, map[string]bool{c.EffectTree(): true})
}

func (r *behaviorReport) checkScopedRuns(c *rr.CommittedReader, scope rr.Digest, checks []behaviorCheck, landing rr.EffectTransition, runs []behaviorRun, trees map[string]bool) {
	if len(checks) == 0 || len(checks) != len(runs) {
		r.reject("incomplete observation set")
		return
	}
	var results []rr.Digest
	for i, check := range checks {
		run := runs[i]
		if !r.artifact(c, run.Test) || !r.artifact(c, run.Inputs) || !r.artifact(c, run.Environment) {
			return
		}
		want := behaviorObservation{Scope: scope, Check: check, Test: run.Test.Digest, Inputs: run.Inputs.Digest, Environment: run.Environment.Digest,
			Commit: c.Commit(), Tree: c.EffectTree(), Setup: "pass", Required: "pass", Forbidden: "pass"}
		count := 2
		if check.Landing {
			want.Commit, want.Tree = landing.Commit, landing.Tree
			count = 0
		}
		if len(run.Controls) != count {
			r.reject("wrong control count")
			return
		}
		if !r.result(c, run.Passing, want) {
			return
		}
		results = append(results, run.Passing.Digest)
		for j, b := range run.Controls {
			if !isFullOID(b.Commit, len(c.Commit())) {
				r.reject("invalid variant commit")
				return
			}
			view, err := c.EffectView(b.Commit)
			if err != nil {
				r.unavailable(err)
				return
			}
			if trees[view.EffectTree()] {
				r.reject("unchanged or reused control tree")
				return
			}
			trees[view.EffectTree()] = true
			steps, err := view.EffectHistory(c.Commit())
			if err != nil {
				r.unavailable(err)
				return
			}
			if len(steps) != 1 || len(steps[0].Changes) == 0 || steps[0].ParentTree != c.EffectTree() {
				r.reject("expected a nonempty direct variant of the pin")
				return
			}
			failed := want
			failed.Commit, failed.Tree = b.Commit, view.EffectTree()
			failed.Delta = effectDigest("effect-variant", steps[0])
			if j == 0 {
				failed.Required = "fail"
			} else {
				failed.Forbidden = "fail"
			}
			if !r.result(c, b.Result, failed) {
				return
			}
			results = append(results, b.Result.Digest)
		}
	}
	r.Evidence = effectDigest("effect-evidence", struct {
		Scope   rr.Digest
		Results []rr.Digest
	}{scope, results})
}
