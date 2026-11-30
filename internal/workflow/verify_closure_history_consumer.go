package workflow

import (
	"maps"
	"slices"
	"strings"
)

// Context receipts are shared (in particular, loss is monotone); the slice
// and member provenance belong to the consumer, not its memoized children.
type a3Dependencies struct {
	closureEvidenceMembers []string
	contexts               []*a3Alloc
}

func (d a3Dependencies) withContext(a *a3Alloc) a3Dependencies {
	return d.union(a3Dependencies{contexts: []*a3Alloc{a}})
}

func (d a3Dependencies) union(o a3Dependencies) a3Dependencies {
	m := append(slices.Clone(d.closureEvidenceMembers), o.closureEvidenceMembers...)
	slices.Sort(m)
	cs := append(slices.Clone(d.contexts), o.contexts...)
	slices.SortFunc(cs, func(a, b *a3Alloc) int { return strings.Compare(a.label, b.label) })
	return a3Dependencies{slices.Compact(m), slices.Compact(cs)}
}

// A pass keeps the observations of the allocation that produced it. The
// consumer may query immutable Git trees, but never samples the disk again.
type a3Record struct {
	policy                        string
	target, label, base, baseline string
	tuple                         a3Tuple
	tupleOK, reset                bool
	alloc                         *a3Alloc
	env                           *a3Envelope // inventory-owned, immutable after construction
	anchors                       map[string]string
	extra                         []a3PathTuple
	w1, w2, w3                    *a3PhaseRecord
}

func a3FreezeRecord(e *a3Exec) *a3Record {
	if e == nil || e.alloc == nil {
		return nil
	}
	a := e.alloc
	clone := func(p *a3PhaseRecord) *a3PhaseRecord {
		if p == nil {
			return nil
		}
		r := *p
		r.obs, r.trace = maps.Clone(p.obs), slices.Clone(p.trace)
		return &r
	}
	return &a3Record{policy: "alias-v2", target: e.target, label: a.label, base: a.baseCommit, baseline: e.baselineTree,
		tuple: a.tuple, tupleOK: a.tupleOK, reset: e.resetRan, alloc: a, env: e.env,
		anchors: maps.Clone(e.anchors), extra: slices.Clone(e.proofLex),
		w1: clone(a.w1), w2: clone(a.w2), w3: clone(a.w3)}
}

func a3CloneExplanations(xs []VerifyClosureExplanation) []VerifyClosureExplanation {
	out := slices.Clone(xs)
	for i := range out {
		out[i].Landings = slices.Clone(out[i].Landings)
	}
	return out
}

func a3ConsumerDetail(prefix string, ref *a3Refusal) string {
	return "its own same-run verify passed, but historical closure (ADR-013 Amendment 5) cannot rely on it — " + ref.token + ": " + prefix + " " + ref.detail
}

func (ctx *verifyRunContext) a3ValidateRecord(r *a3Record, slug string, extra []a3PathTuple) *a3Refusal {
	if ctx.a3.latch != nil {
		return ctx.a3.latchRefusal()
	}
	if ctx.a3.rootRefusal != nil {
		return ctx.a3.rootRefusal
	}
	if r == nil || r.alloc == nil || r.target != slug || r.label != r.alloc.label || r.tuple != r.alloc.tuple || r.env == nil {
		return a3Refuse(a3TokPathAliasHazard, "A3 requires physical evidence for dependency paths: evidence-unavailable: no execution record in shadow-base@W1")
	}
	if r.alloc.admissionRef != nil {
		return r.alloc.admissionRef
	}
	if !r.tupleOK || !r.alloc.admitted || len(r.alloc.binding) == 0 {
		return a3LocalD47(r.alloc, "identity-unavailable")
	}
	if r.env.refusal != nil {
		return r.env.refusal
	}
	ts := append(slices.Clone(r.env.lexical), r.extra...)
	if ref := a3LexicalCheck(append(ts, extra...)); ref != nil {
		return ref
	}
	base, ok := ctx.a3TreeOf(r.base)
	if !ok {
		return a3Refuse(a3TokQueryFailed, "shadow-base tree could not be resolved")
	}
	entries := r.env.execution
	phase := func(p *a3PhaseRecord) *a3PhaseRecord {
		if p != nil && p.label == r.label {
			return p
		}
		return nil
	}
	baseExp := map[string]a3TreeExpect{}
	if ref := ctx.a3TreeCheck("shadow-base", base, entries, baseExp); ref != nil {
		return ref
	}
	ex := &a3Exec{anchors: r.anchors, env: r.env, checkedAnchors: map[string]bool{}}
	if ref := a3MemberAnchorChecks(ctx, ex); ref != nil {
		return ref
	}
	baselineExp := map[string]a3TreeExpect{}
	w2 := phase(r.w2)
	if r.baseline == "" {
		w2 = nil // Missing recorded baseline: no W2 witness, not a Git query failure.
	} else if ref := ctx.a3TreeCheck("closure-baseline", r.baseline, entries, baselineExp); ref != nil {
		return ref
	}
	if ref := a3InterpretPhase(phase(r.w1), "W1", baseExp, entries, "shadow-base"); ref != nil {
		return ref
	}
	if ref := a3InterpretPhase(w2, "W2", baselineExp, entries, "closure-baseline"); ref != nil {
		return ref
	}
	if r.reset {
		return a3InterpretPhase(phase(r.w3), "W3", baselineExp, entries, "closure-baseline")
	}
	return nil
}

func (ctx *verifyRunContext) a3ConsumePasses(in anchoredInput, cs []*overlapCandidate) a3Dependencies {
	dependent := in.a3OwnClosure
	for _, c := range cs {
		if c.pass != nil && len(c.pass.closureEvidenceMembers) > 0 {
			dependent = true
		}
	}
	var d a3Dependencies
	var self *a3Record
	if dependent {
		self = a3FreezeRecord(in.self)
	}
	for _, c := range cs {
		n := c.pass
		if n == nil {
			continue
		}
		if dependent && !a3Mut("e6-recheck") && !(a3Mut("one-direction-consumer") && !in.a3OwnClosure) && !(a3Mut("boolean-oid-stand-in") && n.record == nil) {
			var extra []a3PathTuple
			if n.record != nil {
				extra = n.record.extra
			}
			if ref := ctx.a3ValidateRecord(self, in.slug, extra); ref != nil {
				c.fail(OverlapRuleE6, a3ConsumerDetail("self", ref))
				continue
			}
			if ref := ctx.a3ValidateRecord(n.record, c.slug, nil); ref != nil {
				c.fail(OverlapRuleE6, a3ConsumerDetail("child:"+c.slug, ref))
				continue
			}
		}
		d = d.union(n.a3Dependencies)
		c.out.ClosureExplanations = a3CloneExplanations(n.closure)
	}
	return d
}

func (ctx *verifyRunContext) closeA3() {
	if ctx.a3 == nil || ctx.a3.captureOff {
		return
	}
	for _, a := range ctx.a3.allocs {
		ctx.pruneShadowAt(a)
	}
	ctx.overlapVerifyMemo = nil
}

func (ctx *verifyRunContext) invalidateA3Memo() {
	if ctx.a3 == nil || ctx.a3.latch == nil {
		return
	}
	for slug, n := range ctx.overlapVerifyMemo {
		if len(n.closureEvidenceMembers) > 0 {
			ctx.overlapVerifyMemo[slug] = overlapNestedVerify{detail: "its own same-run verify failed at " + FailedAtSnapshotUnstable}
		}
	}
}
