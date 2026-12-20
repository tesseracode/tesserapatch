package bindingcorrect

import (
	"bytes"
	"encoding/json"

	rr "github.com/tesseracode/tesserapatch/internal/recipereceipt"
)

const (
	EffectReviewV1    = "tpatch/effect-review/v1"
	BindingReviewV1   = "tpatch/binding-review/v1"
	BindingDecisionV1 = "tpatch/binding-decision/v1"
	maxDecisionRecord = 64 << 10
)

type EffectReview struct {
	Schema                               string
	Candidate                            EffectTarget
	Request, Structural, Scope, Evidence rr.Digest
	Reviewer, Verdict                    string
}

type BindingReview struct {
	Schema                                     string
	Candidate                                  EffectTarget
	Request, EffectReview, ChildScope, Binding rr.Digest
	Reviewer, Verdict                          string
}

type BindingDecision struct {
	Schema                               string
	Candidate                            EffectTarget
	Request, EffectReview, BindingReview rr.Digest
	Decider, Verdict                     string
}

type EffectDecisionInputs struct {
	EffectReview, BindingReview, Decision, Request []byte
}

type EffectDecisionStatus string

const (
	DecisionMatch         EffectDecisionStatus = "match"
	DecisionContradiction EffectDecisionStatus = "contradiction"
	DecisionUnavailable   EffectDecisionStatus = "unavailable"
)

type EffectDecisionResult struct {
	Status                EffectDecisionStatus
	Contradicted, Unknown []string
}

// CompareEffectDecision checks byte consistency only, not identity, approval
// or freshness. Supply independent selections and complete inputs; use nil
// for unreadable bytes, never a truncated prefix.
func CompareEffectDecision(root, pin string, selected rr.Digest, in EffectDecisionInputs) EffectDecisionResult {
	return compareDecision(root, pin, selected, in, rr.NewBudget())
}

func CompareEffectDecisionWithBudget(root, pin string, selected rr.Digest, in EffectDecisionInputs, budget *rr.Budget) EffectDecisionResult {
	return compareDecision(root, pin, selected, in, budget)
}

func compareDecision(root, pin string, selected rr.Digest, in EffectDecisionInputs, budget *rr.Budget) EffectDecisionResult {
	if budget.DiagnosticOnly() {
		return EffectDecisionResult{Status: DecisionUnavailable, Unknown: []string{"diagnostic budget cannot compare a decision"}}
	}
	var r EffectDecisionResult
	r.inspect(root, pin, selected, in, budget)
	switch {
	case len(r.Contradicted) > 0:
		r.Status = DecisionContradiction
	case len(r.Unknown) > 0:
		r.Status = DecisionUnavailable
	default:
		r.Status = DecisionMatch
	}
	return r
}

func (r *EffectDecisionResult) require(ok bool, reason string) {
	if !ok {
		r.Contradicted = append(r.Contradicted, reason)
	}
}

func decisionOID(s string) bool { return isFullOID(s, 40) || isFullOID(s, 64) }

func decisionDigest(d rr.Digest) bool { return lowerHex(d.SHA256, 64) && d.Length > 0 }

func decisionPrincipal(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] < 0x21 || s[i] > 0x7e {
			return false
		}
	}
	return s != ""
}

// Keep claims even when their referenced bytes are unavailable: two
// different claims about the same missing input still contradict.
type decisionClaim[T comparable] struct {
	value T
	set   bool
}

func (c *decisionClaim[T]) check(r *EffectDecisionResult, v T, name string) {
	r.require(!c.set || c.value == v, name+" mismatch")
	if !c.set {
		c.value, c.set = v, true
	}
}

func (r *EffectDecisionResult) inspect(root, pin string, selected rr.Digest, in EffectDecisionInputs, budget *rr.Budget) {
	var commit, tree decisionClaim[string]
	var request, effect, binding decisionClaim[rr.Digest]
	if pin == "" {
		r.Unknown = append(r.Unknown, "missing selected commit")
	} else {
		r.require(decisionOID(pin), "invalid selected commit")
		commit.check(r, pin, "commit")
	}
	if selected == (rr.Digest{}) {
		r.Unknown = append(r.Unknown, "missing selected decision digest")
	} else {
		r.require(decisionDigest(selected), "invalid selected decision digest")
	}

	var e EffectReview
	var b BindingReview
	var d BindingDecision
	var haveE, haveB bool
	var principals []string
	check := func(name, schema, want string, c EffectTarget, q rr.Digest, id, verdict string, fields ...rr.Digest) {
		r.require(schema == want, name+" schema")
		r.require(decisionOID(c.Commit) && isFullOID(c.Tree, len(c.Commit)), name+" candidate")
		commit.check(r, c.Commit, "commit")
		tree.check(r, c.Tree, "tree")
		request.check(r, q, "request")
		for _, v := range append(fields, q) {
			r.require(decisionDigest(v), name+" invalid digest")
		}
		r.require(decisionPrincipal(id), name+" principal")
		for _, prev := range principals {
			r.require(prev != id, name+" role collision")
		}
		principals = append(principals, id)
		r.require(verdict == "approve", name+" verdict")
	}
	for _, rec := range []struct {
		name string
		raw  []byte
		dst  any
	}{
		{"effect review", in.EffectReview, &e},
		{"binding review", in.BindingReview, &b},
		{"decision", in.Decision, &d},
	} {
		if len(rec.raw) == 0 || len(rec.raw) > maxDecisionRecord {
			r.Unknown = append(r.Unknown, rec.name+" unavailable")
			continue
		}
		if budget.Charge(int64(len(rec.raw))) != nil {
			r.Unknown = append(r.Unknown, "decision record budget exhausted")
			return
		}
		sum := rr.DigestOf(rec.raw)
		switch rec.dst {
		case &e:
			effect.check(r, sum, rec.name)
		case &b:
			binding.check(r, sum, rec.name)
		case &d:
			r.require(selected == (rr.Digest{}) || selected == sum, "selected decision mismatch")
		}
		err := json.Unmarshal(rec.raw, rec.dst)
		canonical, encErr := json.Marshal(rec.dst)
		if err != nil || encErr != nil || !bytes.Equal(canonical, rec.raw) {
			r.require(false, "invalid "+rec.name)
			continue
		}
		switch rec.dst {
		case &e:
			haveE = true
			check(rec.name, e.Schema, EffectReviewV1, e.Candidate, e.Request, e.Reviewer, e.Verdict, e.Structural, e.Scope, e.Evidence)
		case &b:
			haveB = true
			check(rec.name, b.Schema, BindingReviewV1, b.Candidate, b.Request, b.Reviewer, b.Verdict, b.EffectReview, b.ChildScope, b.Binding)
			effect.check(r, b.EffectReview, "effect review")
		case &d:
			check(rec.name, d.Schema, BindingDecisionV1, d.Candidate, d.Request, d.Decider, d.Verdict, d.EffectReview, d.BindingReview)
			effect.check(r, d.EffectReview, "effect review")
			binding.check(r, d.BindingReview, "binding review")
		}
	}
	raw := bytes.TrimSuffix(in.Request, []byte{'\n'})
	if len(in.Request) == 0 || len(raw) > rr.MaxFileBytes {
		r.Unknown = append(r.Unknown, "request unavailable")
		return
	}
	request.check(r, rr.DigestOf(raw), "request")
	q, err := decodeExchange(raw)
	if err != nil {
		r.require(false, "invalid effect request")
		return
	}
	commit.check(r, q.Pin, "request commit")
	if q.Stage != "check" || q.Consumed == nil || q.Child == nil || q.Variants != nil {
		r.require(false, "expected binding check")
		return
	}
	out, err := exchangeWithBudget(root, raw, budget)
	var report EffectReport
	if err != nil || json.Unmarshal(out, &report) != nil {
		r.Unknown = append(r.Unknown, "effect replay unavailable")
		return
	}
	if !r.complete(report) {
		return
	}
	commit.check(r, report.Candidate.Commit, "replay commit")
	tree.check(r, report.Candidate.Tree, "replay tree")
	if haveE {
		r.require(e.Structural == report.Structural, "structural mismatch")
		r.require(e.Scope == report.Scope, "scope mismatch")
		r.require(e.Evidence == report.Evidence, "evidence mismatch")
	}
	if haveB {
		r.require(b.ChildScope == report.ChildScope, "child scope mismatch")
		r.require(b.Binding == report.Binding, "binding mismatch")
	}
}

func (r *EffectDecisionResult) complete(p EffectReport) bool {
	r.Contradicted = append(r.Contradicted, p.Contradicted...)
	r.Unknown = append(r.Unknown, p.Unknown...)
	if len(p.Contradicted)+len(p.Unknown) > 0 {
		return false
	}
	if p.Schema != EffectReportV1 || p.Stage != "check" || !decisionOID(p.Candidate.Commit) ||
		!isFullOID(p.Candidate.Tree, len(p.Candidate.Commit)) ||
		!decisionDigest(p.Structural) || !decisionDigest(p.Scope) || !decisionDigest(p.Evidence) ||
		!decisionDigest(p.ChildScope) || !decisionDigest(p.Binding) {
		r.Unknown = append(r.Unknown, "incomplete effect replay")
		return false
	}
	return true
}
