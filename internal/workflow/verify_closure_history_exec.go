package workflow

// Execution records, AE6 branch shapes and D54 publication for A3.

import (
	"fmt"
	"os"
	"sort"

	"github.com/tesseracode/tesserapatch/internal/store"
)

// Boundary seams: fault the returned error in tests, not the shared
// snapshot or reset implementation/cleanup.
var a3Snapshot = snapshotShadowTree
var a3Reset = resetShadowToTree

// a3BeginExec opens the execution record for one landed target's shadow
// allocation: first acquisition immediately after creation, then W1
// over the envelope's dependency prefixes. Only filesystem reads run
// here; Git admission waits for the first trigger.
func (ctx *verifyRunContext) a3BeginExec(slug, shadowPath, shadowCommit string) *a3Exec {
	alloc := ctx.a3NewAlloc(slug, ctx.shadowOwner(slug), shadowPath)
	alloc.baseCommit = shadowCommit
	ex := &a3Exec{
		target:         slug,
		alloc:          alloc,
		env:            a3BuildEnvelope(ctx, slug, !ctx.overlapNested),
		anchors:        map[string]string{},
		checkedAnchors: map[string]bool{},
	}
	if ctx.a3.rootRefusal == nil && ctx.a3.latch == nil {
		ctx.a3AdmitAllocation(alloc)
	}
	if ctx.a3.captureOff {
		return ex
	}
	if ex.env.refusal != nil && !(ex.env.lexicalVeto && a3Mut("prefix-before-lexical")) {
		// AE3 Domain: a vetoed envelope makes no W observation at all;
		// every A3 claim of this execution already refuses at G1.
		tr := "envelope-refused"
		if ex.env.lexicalVeto {
			tr = "lexical-veto"
		}
		alloc.w1 = &a3PhaseRecord{name: "W1", obs: map[string]string{}, trace: []string{tr}}
		return ex
	}
	ctx.a3CaptureW1(alloc, a3Prefixes(ex.env.execution))
	return ex
}

// a3FreezeSkip records AE6's frozen fail() at the first provisional skip:
// the released D13 shape at M with advisories deep-copied before M's own
// appends and no member baselines.
func (ex *a3Exec) a3FreezeSkip(member, remediation string, v7Mode, v8Mode, v10Mode string, advisories []VerifyAdvisory) {
	if ex.firstSkip != nil {
		return
	}
	ex.firstSkip = &dynamicPhase{
		v7:         withMode(store.VerifyCheckResult{ID: CheckRecipeReplayClean, Severity: SeverityBlock, Passed: false, Remediation: remediation}, v7Mode),
		v8:         withMode(skipV8Because("skipped: parent-replay aborted before V8"), v8Mode),
		v10:        withMode(skipV10Because("skipped: parent-replay aborted before V10"), v10Mode),
		failedAt:   FailedAtParentLandingDrift,
		parentSlug: member,
		advisories: append([]VerifyAdvisory(nil), advisories...),
	}
}

// a3Frozen returns the frozen first-skip failure plus R29 (B4/B8/B11 and
// the publishing-bracket Local).
func (ex *a3Exec) a3Frozen(ref *a3Refusal) dynamicPhase {
	f := *ex.firstSkip
	f.advisories = append([]VerifyAdvisory(nil), ex.firstSkip.advisories...)
	f.v7.Remediation += ref.suffix()
	return f
}

// a3PendingRefusal resolves the refusal after a gate: a latch observed
// during this execution after a provisional skip is B11.
func (ctx *verifyRunContext) a3GateOutcome(ref *a3Refusal) *a3Refusal {
	if ctx.a3.latch != nil {
		return ctx.a3.latchRefusal()
	}
	return ref
}

// a3AfterSnapshot captures W2 and runs G2 when explanations are pending.
func (ctx *verifyRunContext) a3AfterSnapshot(ex *a3Exec, closureTree string) *a3Refusal {
	if ex == nil || ctx.a3.captureOff {
		return nil
	}
	ex.baselineTree = closureTree
	if ex.env.refusal == nil {
		ex.alloc.w2 = ctx.a3CaptureW23(ex.alloc, "W2", a3Prefixes(ex.env.execution))
	}
	if len(ex.pending) == 0 {
		return nil
	}
	if ref := a3GateG2(ctx, ex, closureTree); ref != nil {
		return ctx.a3GateOutcome(ref)
	}
	return ctx.a3GateOutcome(nil)
}

// a3AfterReset captures W3 and runs G3 when explanations are pending.
func (ctx *verifyRunContext) a3AfterReset(ex *a3Exec) *a3Refusal {
	if ex == nil || ctx.a3.captureOff {
		return nil
	}
	ex.resetRan = true
	if ex.env.refusal == nil {
		ex.alloc.w3 = ctx.a3CaptureW23(ex.alloc, "W3", a3Prefixes(ex.env.execution))
	}
	if len(ex.pending) == 0 {
		return nil
	}
	if ref := a3GateG3(ctx, ex); ref != nil {
		return ctx.a3GateOutcome(ref)
	}
	return ctx.a3GateOutcome(nil)
}

// a3Members returns the sorted distinct members of explanations.
func a3Members(expl []VerifyClosureExplanation) []string {
	seen := map[string]bool{}
	var out []string
	for _, e := range expl {
		if !seen[e.Member] {
			seen[e.Member] = true
			out = append(out, e.Member)
		}
	}
	sort.Strings(out)
	return out
}

// a3Publish is D54's publishing finalize for a report with own pending
// explanations. It returns true when the explanations were attached.
// Inventory instability has already been handled by the caller.
func (ctx *verifyRunContext) a3Publish(report *VerifyReport, slug string, phase dynamicPhase, preAdv, postAdv []VerifyAdvisory) {
	ex := phase.a3exec
	expl := phase.closure
	st := ctx.a3
	members := phase.deps.closureEvidenceMembers
	withdraw := func(detail string) {
		ctx.a3Withdraw(report, slug, members, detail)
	}
	if st.latch != nil {
		withdraw("historical closure context already invalidated (" + st.latch.String() + ")")
		return
	}
	if !ctx.headStillCaptured() {
		st.setLatch(a3Cause{reason: "head-unconfirmed", probe: "captured-head", context: "root"})
		withdraw(fmt.Sprintf("captured HEAD %s could not be confirmed", ctx.head))
		return
	}
	if ref, cause := a3AdmitSelectorEnv(os.LookupEnv); ref != nil {
		st.setLatch(*cause)
		if cause.reason == a3TokRepositorySelection {
			withdraw("unsupported repository selection observed (" + a3SelectorNamesFromRefusal(ref) + ", root)")
		} else {
			withdraw("replace refs or grafts appeared (" + a3MechanismFromRefusal(ref) + ")")
		}
		return
	}
	if ref := a3AdmitContextHook(ctx.root, "root"); ref != nil {
		c := a3CauseFromRefusal(ref, "root")
		st.setLatch(c)
		withdraw(c.detail)
		return
	}
	if ex == nil || ex.alloc == nil {
		withdraw("historical closure revalidation probe failed (context-cwd, query-failed, root)")
		return
	}
	for _, a := range phase.deps.contexts {
		ref := a.admissionRef
		if !a.admitted || len(a.binding) == 0 && ref == nil {
			ref = a3LocalD47(a, "identity-unavailable")
		}
		if ref == nil {
			ref = ctx.a3BindContext(a, true)
		}
		if st.latch != nil {
			withdraw(st.latchCauseDetail())
			return
		}
		if ref != nil {
			if len(expl) > 0 {
				ctx.a3ApplyFrozen(report, ex.a3Frozen(ref), preAdv, postAdv)
			} else {
				a3RebuildEligibility(report, phase, a, ref)
			}
			return
		}
	}
	report.ClosureExplanations = a3CloneExplanations(expl)
	shallow := ctx.facts.Shallow || ctx.factsErr != nil
	for _, e := range expl {
		// A is the verification baseline the member's ladder blocked at:
		// the target's historical anchor, which is the shadow base.
		base := ex.alloc.baseCommit
		msg := remediationR28(e.Member, base, e.MemberLandingCommit, e.Landings, shallow)
		if ctx.a3Opts().starts[e.Member] != "" {
			msg += remediationR28Start(e)
		}
		report.Advisories = append(report.Advisories, warnAdvisory(AdvisoryExplainedByRecordedLandings, e.Member, "", msg))
		// Amendment 6 D62: directly after this explanation's R28.
		if adv := a3UpstreamMergedAdvisory(e); adv != nil {
			report.Advisories = append(report.Advisories, *adv)
		}
	}
}

// latchCauseDetail renders the first cause as an R30 detail.
func (st *a3RunState) latchCauseDetail() string {
	if st.latch.detail != "" {
		return st.latch.detail
	}
	return "historical closure context already invalidated (" + st.latch.String() + ")"
}

func a3SelectorNamesFromRefusal(r *a3Refusal) string {
	const p = "unsupported Git repository selection: "
	d := r.detail
	if len(d) > len(p) && d[:len(p)] == p {
		d = d[len(p):]
	}
	for i := 0; i < len(d); i++ {
		if d[i] == ';' {
			return d[:i]
		}
	}
	return d
}

func a3MechanismFromRefusal(r *a3Refusal) string {
	for i := 0; i < len(r.detail); i++ {
		if r.detail[i] == ';' {
			return r.detail[:i]
		}
	}
	return r.detail
}

// a3Withdraw is D54's withdrawal: V7, V8 and V10 fail with R30 and
// failed_at snapshot-unstable; no explanation, assessment or promotion.
func (ctx *verifyRunContext) a3Withdraw(report *VerifyReport, slug string, members []string, detail string) {
	rem := remediationR30(detail, slug, members)
	for i := range report.Checks {
		switch report.Checks[i].ID {
		case CheckRecipeReplayClean, CheckPostApplyPatchReplayClean, CheckWriteFilePreimageFresh:
			c := &report.Checks[i]
			c.Passed = false
			c.Skipped = false
			c.Reason = ""
			c.Remediation = rem
		}
	}
	report.FailedAt = FailedAtSnapshotUnstable
	report.ClosureExplanations = nil
	clearOverlapAssessment(report)
}

// a3ApplyFrozen replaces the dynamic rows of report with a frozen phase.
func (ctx *verifyRunContext) a3ApplyFrozen(report *VerifyReport, f dynamicPhase, preAdv, postAdv []VerifyAdvisory) {
	adv := append([]VerifyAdvisory(nil), preAdv...)
	adv = append(adv, f.advisories...)
	report.Advisories = append(adv, postAdv...)
	for i := range report.Checks {
		switch report.Checks[i].ID {
		case CheckRecipeReplayClean:
			report.Checks[i] = f.v7
		case CheckPostApplyPatchReplayClean:
			report.Checks[i] = f.v8
		case CheckWriteFilePreimageFresh:
			report.Checks[i] = f.v10
		}
	}
	report.FailedAt = f.failedAt
	report.ParentSlug = f.parentSlug
	report.ClosureExplanations = nil
	clearOverlapAssessment(report)
}
