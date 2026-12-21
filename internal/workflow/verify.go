package workflow

// Freshness-overlay verify pipeline (PRD-verify-freshness, ADR-013).
//
// Slice A shipped V0-V2 as the initial real checks; Slice C completed
// V3-V9 as real implementations; Wave β rev-1 added V10. Current state:
//
//   - `tpatch verify <slug>` cobra shell wires through `RunVerify`.
//   - V0-V10 all execute as real checks (status_loaded, intent_files_present,
//     recipe_parses, recipe_op_targets_resolve, dep_metadata_valid,
//     satisfied_by_reachable, dependency_gate_satisfied, closure_replay
//     hard-parent closure, closure_replay patch-replay,
//     reconcile_outcome_consistent, and write_file_preimage_fresh).
//     Individual checks may still report `passed: true, skipped: true`
//     when their documented preconditions are absent (e.g., V8 when no
//     `post-apply.patch` exists on disk).
//   - The persisted `Verify` record carries freshness evidence or bounded
//     failure codes, never check prose. The full
//     check array is built in-memory and emitted on `--json` stdout so
//     the report shape stays byte-stable for harness consumers.
//   - When V0 (status_loaded) aborts, `stubChecksAfterAbort` populates
//     the remaining ten entries with `passed: true, skipped: true` so
//     the JSON report shape remains stable even without a status.json.
//     This is an abort-path shape helper, not a stub of a real check.
//   - `ComposeLabels` freshness-derivation lives in the freshness overlay
//     surface (Slice B).

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/tesseracode/tesserapatch/internal/recipereceipt"
	"github.com/tesseracode/tesserapatch/internal/safety"
	"github.com/tesseracode/tesserapatch/internal/store"
)

// Verify check IDs. Frozen vocabulary; consumers may switch on these.
const (
	CheckStatusLoaded               = "status_loaded"
	CheckIntentFilesPresent         = "intent_files_present"
	CheckRecipeParses               = "recipe_parses"
	CheckRecipeOpTargetsResolve     = "recipe_op_targets_resolve"
	CheckDepMetadataValid           = "dep_metadata_valid"
	CheckSatisfiedByReachable       = "satisfied_by_reachable"
	CheckDependencyGateSatisfied    = "dependency_gate_satisfied"
	CheckRecipeReplayClean          = "recipe_replay_clean"
	CheckPostApplyPatchReplayClean  = "post_apply_patch_replay_clean"
	CheckReconcileOutcomeConsistent = "reconcile_outcome_consistent"
	// CheckWriteFilePreimageFresh — v0.12.0 Wave β rev-1 Slice R4 /
	// PRD-write-file-recipe-safety AC-9 + §5:130 verify integration:
	// each write-file operation in the feature's apply-recipe must
	// carry a preimage_hash that still matches the current on-disk
	// file. Severity is SeverityBlock for effective features and
	// downgraded to SeverityWarn when the feature is superseded by an
	// active superseder (D7 + Slice 4 supersession-controls-severity
	// coupling). PRD §7.2 answer to open Q2 ("v1 blocks only on
	// preimage mismatch") makes this the sole shipped-surface refusal
	// signal at both apply-time and verify-time.
	CheckWriteFilePreimageFresh   = "write_file_preimage_fresh"
	CheckRecipeGenerationCoverage = "recipe_generation_coverage"
)

// Severity vocabulary (ADR-013 / PRD §3.2).
const (
	SeverityBlock      = "block"
	SeverityBlockAbort = "block-abort"
	SeverityWarn       = "warn"
)

// verifySchemaVersion is the PRD §4.3 schema_version field for the
// `--json` report. Bumping is a breaking change for harness consumers.
// Default runs emit 1.4; option runs (ADR-013 Amendment 6 D58) emit the
// additive superset 1.5.
const verifySchemaVersion = "1.4"

// VerifyOptions controls a single `RunVerify` invocation.
type VerifyOptions struct {
	NoWrite bool // when true, skip persistence of the Verify record.
	// Closure carries the historical-closure options (Amendment 6 D58).
	// RunVerify and RunVerifyAll copy it into the run context; nothing
	// else reads it.
	Closure ClosureOptions
}

// RefusedError is returned by RunVerify when the feature's lifecycle
// state is one of the pre-apply / mid-flight states for which verify
// has nothing meaningful to assert (PRD-verify-freshness §3.4.5 + §5).
// The CLI maps this to exit code 2 via ExitCodeError. RunVerify must
// NOT persist a freshness record on this path.
type RefusedError struct {
	Slug   string
	State  store.FeatureState
	Reason string
}

func (e *RefusedError) Error() string {
	if e == nil {
		return ""
	}
	return e.Reason
}

// IsRefused reports whether err is a *RefusedError.
func IsRefused(err error) bool {
	var r *RefusedError
	return errors.As(err, &r)
}

// postApplyVerifyStates is the set of lifecycle states for which
// `tpatch verify` is allowed to run. Any state outside this set is
// refused per PRD §5 ("feature is pre-apply, nothing to verify"). The
// freshness overlay is meaningful only after `apply` has produced the
// recipe + patch artifacts the checks operate on.
//
// `blocked` is allowed because the apply attempt has completed (the
// blocker is downstream); `upstream_merged` is allowed because the
// artifacts may still be inspectable post-retirement.
//
// StateUnapplied is intentionally omitted: its patch is absent from the
// working tree and successful unapply clears Verify, so a fresh verification
// is meaningful only after `tpatch apply` materializes the patch again.
func postApplyVerifyStates() map[store.FeatureState]bool {
	return map[store.FeatureState]bool{
		store.StateApplied:        true,
		store.StateActive:         true,
		store.StateUpstreamMerged: true,
		store.StateBlocked:        true,
	}
}

// VerifyReport is the full in-memory result of a verify run. The
// `Checks` field carries all eleven check rows; `Persisted` carries the
// minimal field set actually written to status.json (Reviewer Note 1).
type VerifyReport struct {
	a3exec *a3Exec
	a3Dependencies
	SchemaVersion string `json:"schema_version"`
	Slug          string `json:"slug"`
	VerifiedAt    string `json:"verified_at"`
	Verdict       string `json:"verdict"` // "passed" | "failed" | "refused"
	ExitCode      int    `json:"exit_code"`
	Reason        string `json:"reason,omitempty"` // populated on "refused"

	// Schema 1.1 additive landed-verification surface (PRD §4.3.6).
	// Emitted for EVERY feature, forward or landed. `freshness_label`
	// is deliberately NOT a member here (Q16) — the derived label
	// belongs to `tpatch status --json`.
	Repository      *VerifyRepositoryInfo  `json:"repository,omitempty"`
	Baseline        *VerifyBaseline        `json:"baseline,omitempty"`
	LandingEvidence *VerifyLandingEvidence `json:"landing_evidence,omitempty"`
	TargetMode      string                 `json:"target_mode,omitempty"`

	Checks             []store.VerifyCheckResult     `json:"checks"`
	LifecycleState     store.FeatureState            `json:"lifecycle_state"`
	RecipeHashAtVerify string                        `json:"recipe_hash_at_verify,omitempty"`
	PatchHashAtVerify  string                        `json:"patch_hash_at_verify,omitempty"`
	ParentSnapshot     map[string]store.FeatureState `json:"parent_snapshot,omitempty"`

	// FailedAt and ParentSlug are populated by V7's hard-parent
	// closure replay when a parent fails to reconstruct (PRD §3.4.3
	// fail-fast semantics). Both omitempty so the never-failed JSON
	// shape is unchanged.
	FailedAt   string `json:"failed_at,omitempty"`
	ParentSlug string `json:"parent_slug,omitempty"`

	// Advisories is the closed warn-severity vocabulary of §4.3.9.
	// No advisory ever flips `passed` or the exit code.
	Advisories []VerifyAdvisory `json:"advisories,omitempty"`

	// OverlapAssessment (schema 1.2, ADR-013 Amendment 2 D20) explains a
	// blocked anchor-C ladder on a landed target. It never changes the
	// verdict, the exit code, any check's state or the persisted record,
	// and it is never written to status.json.
	OverlapAssessment *VerifyOverlapAssessment `json:"overlap_assessment,omitempty"`

	// ClosureExplanations (schema 1.4, ADR-013 Amendment 5 D52) lists the
	// hard parents whose blocked replay was explained by recorded
	// landings. Present only when non-empty; never written to status.json.
	ClosureExplanations []VerifyClosureExplanation `json:"closure_explanations,omitempty"`

	// ClosureOptions (schema 1.5, Amendment 6 D58) are the effective
	// historical-closure options of an option run; absent otherwise.
	ClosureOptions *VerifyClosureOptions `json:"closure_options,omitempty"`

	// Persisted is the trimmed record that gets written to status.json.
	// It is NOT a separate JSON field on the report — RunVerify uses it
	// internally to call `store.WriteVerifyRecord`. Tests inspect it
	// directly.
	Persisted store.VerifyRecord `json:"-"`
}

// VerifyClosureExplanation is one D52 historical-closure explanation.
type VerifyClosureExplanation struct {
	Member              string                 `json:"member"`
	MemberLandingCommit string                 `json:"member_landing_commit"`
	CommitsWalked       int                    `json:"commits_walked"`
	Landings            []VerifyClosureLanding `json:"landings"`
	// DefaultStartCommit (Amendment 6 D61) is set only when a start was
	// requested for the member: where the default walk would have stopped.
	DefaultStartCommit string `json:"default_start_commit,omitempty"`
}

// VerifyClosureLanding is one explaining feature's exact landing.
type VerifyClosureLanding struct {
	Slug   string `json:"slug"`
	Commit string `json:"commit"`
	// State (Amendment 6 D62) is "upstream_merged" only for an explaining
	// feature admitted by --closure-allow-upstream-merged.
	State string `json:"state,omitempty"`
}

// RunVerify executes the Slice A check set against the named feature
// and (unless opts.NoWrite is true) persists the freshness overlay via
// `store.WriteVerifyRecord`. Returns the in-memory report regardless of
// pass/fail; only structural failures (slug missing, status load error
// in V0) surface as a Go error — and even then a report is produced
// where possible.
func RunVerify(s *store.Store, slug string, opts VerifyOptions) (*VerifyReport, error) {
	if strings.TrimSpace(slug) == "" {
		return nil, errors.New("verify requires a feature slug")
	}
	// Amendment 6 D63: an option run must be --no-write; refused before
	// the run context, so no Git process starts. An invocation rule
	// reads no workspace state, so it precedes the A7.3 barrier, which
	// then gates every otherwise valid call, as CLI dispatch does.
	if err := opts.Closure.admit(opts.NoWrite, false); err != nil {
		return nil, err
	}
	if err := checkRecipeBarrier(s); err != nil {
		return nil, err
	}
	ctx := newVerifyRunContext(s)
	defer ctx.closeA3()
	ctx.setClosureOptions(opts.Closure)
	return runVerifyWithContext(s, slug, opts, ctx)
}

// writeVerifyRecordFrom is the record write, a variable only so tests can
// make persistence fail portably.
var writeVerifyRecordFrom = (*store.Store).WriteVerifyRecordFrom

// runVerifyWithContext is the single-feature pipeline over a run context
// that may be SHARED across a `verify --all` run (D10/D17: one git
// enumeration, one inventory, one preflight for the whole invocation).
func runVerifyWithContext(s *store.Store, slug string, opts VerifyOptions, ctx *verifyRunContext) (*VerifyReport, error) {
	if ctx.a3 != nil && !ctx.a3.captureOff {
		from := len(ctx.a3.allocs)
		// Includes early failure or panic before a dynamic phase returned.
		defer func() {
			for _, a := range ctx.a3.allocs[from:] {
				if !a.retained {
					ctx.pruneShadowAt(a)
				}
			}
		}()
	}
	report := &VerifyReport{
		SchemaVersion:  ctx.reportSchemaVersion(),
		Slug:           slug,
		VerifiedAt:     time.Now().UTC().Format(time.RFC3339),
		Checks:         make([]store.VerifyCheckResult, 0, 12),
		Repository:     ctx.repositoryInfo(),
		ClosureOptions: ctx.reportClosureOptions(),
	}

	// V0 — status_loaded (severity: block-abort). Answered from the ONE
	// immutable inventory captured at run start (D17): no second read,
	// and an unreadable feature is an explicit Err row rather than a
	// silent drop.
	status, err := ctx.inv.Snapshot().Load(slug)
	if ctx.invErr != nil {
		err = ctx.invErr
	}
	if err != nil {
		report.Checks = append(report.Checks, store.VerifyCheckResult{
			ID:          CheckStatusLoaded,
			Severity:    SeverityBlockAbort,
			Passed:      false,
			Remediation: fmt.Sprintf("could not load status.json: %v", err),
		})
		// Append the remaining eleven abort-path shape entries so the JSON
		// report stays byte-stable when V0 aborts.
		for _, c := range stubChecksAfterAbort() {
			report.Checks = append(report.Checks, c)
		}
		report.Verdict = "failed"
		report.ExitCode = 2
		// Cannot persist without a status.json — return the report and
		// the error.
		return report, fmt.Errorf("verify aborted: %w", err)
	}
	report.Checks = append(report.Checks, store.VerifyCheckResult{
		ID:       CheckStatusLoaded,
		Severity: SeverityBlockAbort,
		Passed:   true,
	})
	report.LifecycleState = status.State

	// F2 / PRD §3.4.5 + §5: refuse pre-apply / mid-flight lifecycle
	// states. No persistence on refusal — even with --no-write unset,
	// status.json must NOT gain a Verify field. The CLI maps this
	// RefusedError onto exit code 2 (PRD §6 Q7).
	if !postApplyVerifyStates()[status.State] {
		reason := fmt.Sprintf("feature %s is in lifecycle state %q; verify refuses pre-apply / mid-flight states (PRD §5)", slug, status.State)
		refused := &VerifyReport{
			SchemaVersion:  ctx.reportSchemaVersion(),
			Slug:           slug,
			VerifiedAt:     report.VerifiedAt,
			Verdict:        "refused",
			ExitCode:       2,
			Reason:         reason,
			Checks:         []store.VerifyCheckResult{},
			LifecycleState: status.State,
			ClosureOptions: ctx.reportClosureOptions(),
		}
		return refused, &RefusedError{Slug: slug, State: status.State, Reason: reason}
	}

	// V1 — intent_files_present (severity: block). PRD §3.1 row V1
	// requires `spec.md` AND `exploration.md` exist on disk under
	// `.tpatch/features/<slug>/` and be non-empty.
	if err := verifyRecipeOwners(ctx, slug); err != nil {
		return nil, err
	}
	report.Checks = append(report.Checks, checkIntentFilesPresent(s, slug))

	// V2 — recipe_parses (severity: block).
	parseCheck, recipe, recipeBytes := checkRecipeParses(ctx, slug)
	recipePresent := parseCheck.Passed && !parseCheck.Skipped
	report.Checks = append(report.Checks, parseCheck)

	// V3 — recipe_op_targets_resolve (severity: block).
	report.Checks = append(report.Checks, checkRecipeOpTargetsResolve(ctx, s, status, recipe, recipePresent))

	// V4 — dep_metadata_valid (severity: block).
	report.Checks = append(report.Checks, checkDepMetadataValid(ctx, s, slug, status))

	// V5 — satisfied_by_reachable (severity: block).
	report.Checks = append(report.Checks, checkSatisfiedByReachable(ctx, s, slug, status))

	// V6 — dependency_gate_satisfied (severity: warn, gated on
	// Config.DAGEnabled).
	report.Checks = append(report.Checks, checkDependencyGateSatisfied(ctx, s, slug, status))

	// V7 + V8 + V10 — the anchored dynamic phase (ADR-013 Amendment 1).
	// The evidence classification decides forward vs landed mode; the
	// dynamic phase owns the shadow, the arbitration and both anchors.
	if ctx.a3 != nil {
		a3BuildEnvelope(ctx, slug, !ctx.overlapNested)
	}
	evidence := ctx.classifyEvidence(slug)
	report.LandingEvidence = &evidence.Evidence
	report.TargetMode = TargetModeForward
	if evidence.Landed() || evidence.Terminal() || evidence.ArtifactsAbsent {
		report.TargetMode = TargetModeLanded
	}

	phase := runDynamicPhase(anchoredInput{
		ctx:           ctx,
		store:         s,
		slug:          slug,
		status:        status,
		recipe:        recipe,
		recipePresent: recipePresent,
		entry:         inventoryEntryOrEmpty(ctx, slug),
		evidence:      evidence,
		staticFailed:  anyBlockFailed(report.Checks),
	})
	if ctx.recipeOwnerErr != nil {
		return nil, ctx.recipeOwnerErr
	}
	baseline := phase.baseline
	report.Baseline = &baseline
	report.Checks = append(report.Checks, phase.v7, phase.v8)
	if phase.failedAt != "" {
		report.FailedAt = phase.failedAt
		report.ParentSlug = phase.parentSlug
	}

	// V9 — reconcile_outcome_consistent (severity: warn). Reads
	// status.Reconcile.Outcome ONLY (ADR-013 D6).
	report.Checks = append(report.Checks, checkReconcileOutcomeConsistent(status))

	// V10 — write_file_preimage_fresh, produced by the dynamic phase so
	// each member is evaluated at its OWN baseline (D15).
	report.Checks = append(report.Checks, phase.v10)
	report.Checks = append(report.Checks, checkRecipeGenerationCoverage(ctx, s, slug))
	preAdvisories := append(append([]VerifyAdvisory(nil), report.Advisories...), evidence.Advisories...)
	postAdvisories := ctx.inventoryAdvisories(slug)
	report.Advisories = append(report.Advisories, evidence.Advisories...)
	report.Advisories = append(report.Advisories, phase.advisories...)
	report.Advisories = append(report.Advisories, postAdvisories...)

	// Hashes for the persisted record — computed from the IMMUTABLE
	// inventory bytes, never a fresh disk read (D17 / AC-L109).
	// Both hashes come from the CAPTURED bytes — the same ones V2
	// parsed — so the persisted record can never describe a mixture of
	// two artifact versions (rev-2 finding 1).
	report.RecipeHashAtVerify = sha256Hex(recipeBytes)
	report.PatchHashAtVerify = sha256Hex(inventoryPatchBytes(ctx, slug))

	// Parent snapshot: iterate hard deps and read each parent's
	// FeatureState.
	report.ParentSnapshot = parentSnapshot(ctx, status)

	report.OverlapAssessment = phase.overlap
	phase.deps = phase.deps.union(a3Dependencies{closureEvidenceMembers: a3Members(phase.closure)})
	if phase.a3exec != nil {
		phase.deps = phase.deps.withContext(phase.a3exec.alloc)
	}

	// Instability detection (D17): re-state the inventory and fail the
	// run if any feature was added, removed or changed while it ran.
	if unstable := inventoryInstability(s, ctx.inv); unstable != "" {
		markSnapshotUnstable(report, slug, unstable)
		// R20 already replaced the V8 remediation; only the field goes.
		report.OverlapAssessment = nil
		// Amendment 5 D54: observed inventory instability latches;
		// nothing is published.
		if ctx.a3 != nil {
			ctx.a3.setLatch(a3Cause{reason: "inventory-unstable", probe: "inventory", context: "root"})
		}
	} else if len(phase.deps.closureEvidenceMembers) > 0 {
		ctx.a3Publish(report, slug, phase, preAdvisories, postAdvisories)
	} else if report.OverlapAssessment != nil && !ctx.headStillCaptured() {
		if ctx.a3 != nil {
			ctx.a3.setLatch(a3Cause{reason: "head-unconfirmed", probe: "captured-head", context: "root"})
		}
		dropOverlapAssessment(report, phase)
	}
	// Amendment 3 (D33): only an assessment that survived both drops may
	// pass V8's current half.
	promoteExplainedCurrentAnchor(report, phase)
	ctx.invalidateA3Memo()

	// Verdict: failed if any non-skipped, non-warn check failed.
	report.Verdict, report.ExitCode = computeVerdict(report.Checks)
	if report.ExitCode == 0 && ctx.a3 != nil && !ctx.a3.captureOff {
		report.a3exec = phase.a3exec
		report.a3Dependencies = phase.deps.union(a3Dependencies{})
	}

	report.Persisted = store.VerifyRecord{
		VerifiedAt:         report.VerifiedAt,
		Passed:             report.Verdict == "passed",
		RecipeHashAtVerify: report.RecipeHashAtVerify,
		PatchHashAtVerify:  report.PatchHashAtVerify,
		ParentSnapshot:     report.ParentSnapshot,
	}
	if report.Persisted.Passed {
		bindVerifiedPass(&report.Persisted, status, ctx.inv)
	} else {
		report.Persisted.FailedCheckIDs, report.Persisted.FailedAt = verifyFailureCodes(report)
	}

	if !opts.NoWrite {
		// Persist from the CAPTURED status — no reload — and fold the
		// exact persisted value back into the capture, so a shared
		// `verify --all` context never reads its own documented write as
		// instability (D17, rev-1 adjudication finding 2).
		persisted, werr := writeVerifyRecordFrom(s, status, report.Persisted)
		if werr != nil {
			return report, fmt.Errorf("verify ran but persistence failed: %w", werr)
		}
		ctx.refreshAfterOwnWrite(slug, persisted)
	}

	// Use `recipe` only to suppress the unused-var warning when no
	// fields are read — it carries semantic intent for future slices.
	_ = recipe

	if report.a3exec != nil && (ctx.overlapNested || len(report.closureEvidenceMembers) != 0) {
		report.a3exec.alloc.retained = true
	}
	return report, nil
}

// dropOverlapAssessment removes an overlap assessment the run can no
// longer stand behind (Amendment 2 D21) and restores the V8 remediation
// it replaced, if it replaced one: a context-only-drift assessment leaves
// V8's remediation (for example a historical R5) untouched.
func dropOverlapAssessment(report *VerifyReport, phase dynamicPhase) {
	if report.OverlapAssessment == nil {
		return
	}
	report.OverlapAssessment = nil
	if !phase.overlapReplacedV8 {
		return
	}
	for i := range report.Checks {
		if report.Checks[i].ID == CheckPostApplyPatchReplayClean {
			report.Checks[i].Remediation = phase.plainV8Remediation
		}
	}
}

// WriteJSONReport emits the report to w with stable indentation.
func (r *VerifyReport) WriteJSONReport(w io.Writer) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(r)
}

// WriteHumanReport emits a brief per-check summary suitable for stderr.
func (r *VerifyReport) WriteHumanReport(w io.Writer) {
	fmt.Fprintf(w, "verify %s — %s\n", r.Slug, r.Verdict)
	if r.Persisted.BindingUnavailable {
		fmt.Fprintln(w, "  freshness binding unavailable; this pass cannot establish verified-fresh")
	}
	if r.ClosureOptions != nil {
		fmt.Fprintln(w, r.ClosureOptions.HumanLine())
	}
	// §3.6.9: two lines above the check list naming both anchors, the
	// replay anchor when it differs from the attestation, and the
	// isolated-index probe.
	if sw, ok := w.(io.StringWriter); ok {
		writeLandedHeader(sw, r)
	} else {
		var buf strings.Builder
		writeLandedHeader(&buf, r)
		fmt.Fprint(w, buf.String())
	}
	for _, c := range r.Checks {
		marker := "✓"
		switch {
		case c.Skipped:
			marker = "⊘"
		case !c.Passed:
			marker = "✗"
		}
		line := fmt.Sprintf("  %s [%s] %s", marker, c.Severity, c.ID)
		if c.Skipped && c.Reason != "" {
			line += " — " + c.Reason
		}
		if !c.Passed && c.Remediation != "" {
			line += " — " + c.Remediation
		}
		fmt.Fprintln(w, line)
	}
	for _, a := range r.Advisories {
		fmt.Fprintf(w, "  ! [warn] %s — %s\n", a.Code, a.Message)
	}
	writeOverlapAssessment(w, r.OverlapAssessment)
}

// ── Real checks ──────────────────────────────────────────────────────────

// checkIntentFilesPresent verifies that BOTH `spec.md` and
// `exploration.md` exist under `.tpatch/features/<slug>/` and are
// non-empty (PRD-verify-freshness §3.1 V1).
func checkIntentFilesPresent(s *store.Store, slug string) store.VerifyCheckResult {
	for _, name := range []string{"spec.md", "exploration.md"} {
		path := filepath.Join(s.Root, ".tpatch", "features", slug, name)
		info, err := os.Stat(path)
		if err != nil {
			return store.VerifyCheckResult{
				ID:          CheckIntentFilesPresent,
				Severity:    SeverityBlock,
				Passed:      false,
				Remediation: fmt.Sprintf("%s missing for %s — re-run the corresponding phase (`tpatch define %s` / `tpatch explore %s`)", name, slug, slug, slug),
			}
		}
		if info.Size() == 0 {
			return store.VerifyCheckResult{
				ID:          CheckIntentFilesPresent,
				Severity:    SeverityBlock,
				Passed:      false,
				Remediation: fmt.Sprintf("%s is empty for %s — re-run the corresponding phase", name, slug),
			}
		}
	}
	return store.VerifyCheckResult{
		ID:       CheckIntentFilesPresent,
		Severity: SeverityBlock,
		Passed:   true,
	}
}

// checkRecipeParses runs PRD §3.1 V2: parse `apply-recipe.json` with
// strict (DisallowUnknownFields) decoding. An absent recipe is
// `passed: true, skipped: true` (Reviewer Note 2). Returns the parsed
// recipe and its raw bytes for hashing on the persisted record.
//
// PRD's V3 (`recipe_op_targets_resolve`) is a real check on its own
// (see `checkRecipeOpTargetsResolve`) — it runs immediately after V2
// once a recipe successfully parses.
// v0.15.1 Wave C rev-2 (adjudication finding 1): V2 parses the bytes the
// run CAPTURED, never the file. Rev-1 re-read `apply-recipe.json` here,
// so a concurrent write between the capture and V2 produced a report
// built from two different versions of the same artifact — the exact
// split the immutable-inventory contract exists to prevent. The parsed
// value returned here is the ONE the whole run uses: V3's op targets,
// V7's replay, V10's preimages and `recipe_hash_at_verify`.
func checkRecipeParses(ctx *verifyRunContext, slug string) (parse store.VerifyCheckResult, recipe ApplyRecipe, raw []byte) {
	entry := inventoryEntryOrEmpty(ctx, slug)
	if err := entry.recipeOwnerError(); err != nil {
		return store.VerifyCheckResult{ID: CheckRecipeParses, Severity: SeverityBlock,
			Remediation: err.Error()}, ApplyRecipe{}, entry.Recipe.Bytes
	}

	// A NON-absence read failure is never reported as "no recipe": the
	// dynamic phase turns it into `inventory-unreadable` (D17), and V2
	// must not contradict that with a skip.
	if entry.Recipe.Err != nil {
		return store.VerifyCheckResult{
			ID:          CheckRecipeParses,
			Severity:    SeverityBlock,
			Passed:      false,
			Remediation: fmt.Sprintf("cannot read apply-recipe.json: %v", entry.Recipe.Err),
		}, ApplyRecipe{}, nil
	}
	if entry.Recipe.Presence == PresenceAbsent {
		return store.VerifyCheckResult{
			ID:       CheckRecipeParses,
			Severity: SeverityBlock,
			Passed:   true,
			Skipped:  true,
			Reason:   "no apply-recipe.json (legacy / pre-autogen-era feature)",
		}, ApplyRecipe{}, nil
	}

	data := entry.Recipe.Bytes

	// Strict-decode: reject unknown fields. Mirrors the canonical
	// pattern guarded by `TestRecipeUnmarshal_DisallowsUnknownFields`
	// (recipe_createdby_test.go) so a confused agent's invented op
	// fields fail closed at verify time.
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if jsonErr := dec.Decode(&recipe); jsonErr != nil {
		return store.VerifyCheckResult{
			ID:          CheckRecipeParses,
			Severity:    SeverityBlock,
			Passed:      false,
			Remediation: fmt.Sprintf("apply-recipe.json failed to parse: %v", jsonErr),
		}, ApplyRecipe{}, data
	}

	return store.VerifyCheckResult{
		ID:       CheckRecipeParses,
		Severity: SeverityBlock,
		Passed:   true,
	}, recipe, data
}

// ── Stubs ────────────────────────────────────────────────────────────────

func stubChecksAfterAbort() []store.VerifyCheckResult {
	// Used when V0 fails: we still emit the remaining ten entries so
	// the report shape is byte-stable for harness consumers.
	out := make([]store.VerifyCheckResult, 0, 10)
	for _, id := range []string{
		CheckIntentFilesPresent,
		CheckRecipeParses,
		CheckRecipeOpTargetsResolve,
		CheckDepMetadataValid,
		CheckSatisfiedByReachable,
	} {
		out = append(out, store.VerifyCheckResult{
			ID:       id,
			Severity: SeverityBlock,
			Passed:   true,
			Skipped:  true,
			Reason:   "skipped: V0 (status_loaded) aborted the run",
		})
	}
	out = append(out, store.VerifyCheckResult{
		ID:       CheckDependencyGateSatisfied,
		Severity: SeverityWarn,
		Passed:   true,
		Skipped:  true,
		Reason:   "skipped: V0 (status_loaded) aborted the run",
	})
	for _, id := range []string{
		CheckRecipeReplayClean,
		CheckPostApplyPatchReplayClean,
	} {
		out = append(out, store.VerifyCheckResult{
			ID:       id,
			Severity: SeverityBlock,
			Passed:   true,
			Skipped:  true,
			Reason:   "skipped: V0 (status_loaded) aborted the run",
		})
	}
	out = append(out, store.VerifyCheckResult{
		ID:       CheckReconcileOutcomeConsistent,
		Severity: SeverityWarn,
		Passed:   true,
		Skipped:  true,
		Reason:   "skipped: V0 (status_loaded) aborted the run",
	})
	// V10 — write_file_preimage_fresh (v0.12.0 Wave β rev-1 R4).
	// SeverityBlock at the stub layer; per-feature supersession
	// downgrade only applies when the check actually runs.
	out = append(out, store.VerifyCheckResult{
		ID:       CheckWriteFilePreimageFresh,
		Severity: SeverityBlock,
		Passed:   true,
		Skipped:  true,
		Reason:   "skipped: V0 (status_loaded) aborted the run",
	})
	out = append(out, store.VerifyCheckResult{
		ID: CheckRecipeGenerationCoverage, Severity: SeverityBlock, Passed: false,
		Skipped: true, Reason: "skipped: V0 (status_loaded) aborted the run",
	})
	return out
}

// ── Helpers ──────────────────────────────────────────────────────────────

func sha256Hex(b []byte) string {
	if len(b) == 0 {
		return ""
	}
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:])
}

// parentSnapshot returns a deterministic map of parent slug → current
// FeatureState for every hard dep declared on `status`. Soft deps are
// not part of the snapshot — the freshness overlay only tracks the
// closure that the apply gate enforces (ADR-013 D5).
//
// Missing parents (slug declared as a hard dep but no
// `.tpatch/features/<slug>/` on disk — typo, manual deletion, never
// created) are omitted from the map entirely. Recording an empty
// string would not be a valid FeatureState enum and would defer a
// crash to the freshness derivation's satisfies_state_or_better
// comparison. Detecting a structurally missing parent is the job of
// `tpatch status` / dependency validation, not the freshness layer.
//
// Note on shape: the field is tagged `omitempty`, so an empty result
// (zero hard deps, or all hard parents missing) serializes as an
// absent key rather than `"parent_snapshot": {}`. We return nil in
// that case to keep the JSON byte-identical to the never-verified
// baseline (ADR-013 D4).
func parentSnapshot(ctx *verifyRunContext, status store.FeatureStatus) map[string]store.FeatureState {
	if len(status.DependsOn) == 0 {
		return nil
	}
	keys := make([]string, 0, len(status.DependsOn))
	for _, dep := range status.DependsOn {
		if dep.Kind != store.DependencyKindHard {
			continue
		}
		keys = append(keys, dep.Slug)
	}
	sort.Strings(keys)
	out := map[string]store.FeatureState{}
	for _, slug := range keys {
		ps, err := ctx.inv.Snapshot().Load(slug)
		if err != nil {
			// Parent missing or unreadable — omit from snapshot. See
			// the function doc; the inventory reports it separately.
			continue
		}
		out[slug] = ps.State
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

// computeVerdict mirrors PRD §3.2 + §4.3: any non-skipped check whose
// severity is `block` or `block-abort` and `passed=false` flips the
// verdict to "failed" with exit 2. Warn-severity failures do not change
// the verdict.
func computeVerdict(checks []store.VerifyCheckResult) (string, int) {
	for _, c := range checks {
		if c.Skipped {
			continue
		}
		if c.Passed {
			continue
		}
		if c.Severity == SeverityBlock || c.Severity == SeverityBlockAbort {
			return "failed", 2
		}
	}
	return "passed", 0
}

// anyBlockFailed returns true when any non-skipped block / block-abort
// check in checks has Passed=false. Used to short-circuit V7/V8 (the
// dynamic phase) so we don't allocate a shadow when static inputs are
// already broken.
func anyBlockFailed(checks []store.VerifyCheckResult) bool {
	for _, c := range checks {
		if c.Skipped || c.Passed {
			continue
		}
		if c.Severity == SeverityBlock || c.Severity == SeverityBlockAbort {
			return true
		}
	}
	return false
}

// ── V3 — recipe_op_targets_resolve ──────────────────────────────────────
//
// Per PRD §3.1 V3, every op's Path must exist OR carry a `created_by`
// whose parent is a declared hard dep currently in `applied` /
// `upstream_merged`. Mirrors the apply-time `created_by` gate
// (`internal/workflow/created_by_gate.go:57`) — only ops whose semantics
// require a pre-existing target (replace-in-file, append-file) trigger
// the existence check; write-file and ensure-directory create their
// targets and pass trivially.
func checkRecipeOpTargetsResolve(ctx *verifyRunContext, s *store.Store, status store.FeatureStatus, recipe ApplyRecipe, recipePresent bool) store.VerifyCheckResult {
	if !recipePresent {
		return store.VerifyCheckResult{
			ID:       CheckRecipeOpTargetsResolve,
			Severity: SeverityBlock,
			Passed:   true,
			Skipped:  true,
			Reason:   "no apply-recipe.json (precondition not met)",
		}
	}

	hardParentState := map[string]store.FeatureState{}
	for _, dep := range status.DependsOn {
		if dep.Kind != store.DependencyKindHard {
			continue
		}
		ps, err := ctx.inv.Snapshot().Load(dep.Slug)
		if err != nil {
			continue
		}
		hardParentState[dep.Slug] = ps.State
	}

	for i, op := range recipe.Operations {
		switch op.Type {
		case "replace-in-file", "append-file":
			// fall through — pre-existing target required
		default:
			continue
		}
		target := filepath.Join(s.Root, op.Path)
		if _, err := os.Stat(target); err == nil {
			continue
		}
		if op.CreatedBy != "" {
			st, ok := hardParentState[op.CreatedBy]
			if ok && (st == store.StateApplied || st == store.StateUpstreamMerged) {
				continue
			}
		}
		// PRD §3.1.2 V3 — verbatim template.
		return store.VerifyCheckResult{
			ID:          CheckRecipeOpTargetsResolve,
			Severity:    SeverityBlock,
			Passed:      false,
			Remediation: fmt.Sprintf("recipe op #%d path '%s' missing and created_by empty; declare created_by=<parent> or apply <parent>", i+1, op.Path),
		}
	}

	return store.VerifyCheckResult{
		ID:       CheckRecipeOpTargetsResolve,
		Severity: SeverityBlock,
		Passed:   true,
	}
}

// ── V4 — dep_metadata_valid ─────────────────────────────────────────────
//
// PRD §3.1 V4 wraps `store.ValidateDependencies(s, slug, status.DependsOn)`
// (`internal/store/validation.go:66`). Per §3.1.2 the remediation
// surfaces the validation sentinel verbatim.
func checkDepMetadataValid(ctx *verifyRunContext, s *store.Store, slug string, status store.FeatureStatus) store.VerifyCheckResult {
	// The validator reads parents and resolves ancestry. Both go through
	// the run's single capture and its floor-validated offline gateway
	// (rev-1 adjudication findings 1 + 2): below the 2.36 floor the
	// ancestry resolver refuses without spawning git.
	env := store.ValidationEnv{
		Snapshot: ctx.inv.Snapshot(),
		IsAncestor: func(_, ancestor, descendant string) (bool, error) {
			// The validator names the live HEAD; verify answers at the
			// run's captured commit (Amendment 3 D36).
			if descendant == "HEAD" {
				descendant = ctx.headRev()
			}
			return ctx.isAncestorChecked(ancestor, descendant)
		},
	}
	if err := store.ValidateDependenciesWith(s, slug, status.DependsOn, env); err != nil {
		return store.VerifyCheckResult{
			ID:          CheckDepMetadataValid,
			Severity:    SeverityBlock,
			Passed:      false,
			Remediation: err.Error(),
		}
	}
	return store.VerifyCheckResult{
		ID:       CheckDepMetadataValid,
		Severity: SeverityBlock,
		Passed:   true,
	}
}

// ── V5 — satisfied_by_reachable ─────────────────────────────────────────
//
// PRD §3.1 V5: every dep with `satisfied_by` set must match the 40-hex
// SHA regex AND the run context's floor-validated ancestry probe must return
// true. Skipped (passed) when no dep carries satisfied_by.
func checkSatisfiedByReachable(ctx *verifyRunContext, s *store.Store, slug string, status store.FeatureStatus) store.VerifyCheckResult {
	var checked int
	for _, dep := range status.DependsOn {
		if dep.SatisfiedBy == "" {
			continue
		}
		checked++
		if !satisfiedBySHA.MatchString(dep.SatisfiedBy) {
			return store.VerifyCheckResult{
				ID:          CheckSatisfiedByReachable,
				Severity:    SeverityBlock,
				Passed:      false,
				Remediation: fmt.Sprintf("satisfied_by SHA %s for parent %s is no longer reachable from HEAD; re-run tpatch amend %s --remove-depends-on %s --depends-on %s", dep.SatisfiedBy, dep.Slug, slug, dep.Slug, dep.Slug),
			}
		}
		// Routed through the floor-validated offline gateway: below the
		// 2.36 floor this refuses WITHOUT issuing a git command, so a
		// below-floor run still spawns nothing but `git --version`
		// (rev-1 adjudication finding 1).
		ok, err := ctx.isAncestorChecked(dep.SatisfiedBy, ctx.headRev())
		if errors.Is(err, errGitBelowFloor) {
			return store.VerifyCheckResult{
				ID:          CheckSatisfiedByReachable,
				Severity:    SeverityBlock,
				Passed:      false,
				Remediation: fmt.Sprintf("satisfied_by reachability for parent %s cannot be checked: %v; verify requires git >= 2.36", dep.Slug, err),
			}
		}
		if err != nil || !ok {
			return store.VerifyCheckResult{
				ID:          CheckSatisfiedByReachable,
				Severity:    SeverityBlock,
				Passed:      false,
				Remediation: fmt.Sprintf("satisfied_by SHA %s for parent %s is no longer reachable from HEAD; re-run tpatch amend %s --remove-depends-on %s --depends-on %s", dep.SatisfiedBy, dep.Slug, slug, dep.Slug, dep.Slug),
			}
		}
	}
	if checked == 0 {
		return store.VerifyCheckResult{
			ID:       CheckSatisfiedByReachable,
			Severity: SeverityBlock,
			Passed:   true,
			Skipped:  true,
			Reason:   "no satisfied_by deps to check",
		}
	}
	return store.VerifyCheckResult{
		ID:       CheckSatisfiedByReachable,
		Severity: SeverityBlock,
		Passed:   true,
	}
}

// ── V6 — dependency_gate_satisfied ──────────────────────────────────────
//
// PRD §3.1 V6 (warn). Gated on `Config.DAGEnabled()` — when the flag is
// off, V6 is a passed+skipped no-op. Otherwise calls
// `workflow.CheckDependencyGate` (`internal/workflow/dependency_gate.go:42`)
// and reports the first hard parent in a non-{applied,upstream_merged}
// state per PRD §3.1.2 V6.
func checkDependencyGateSatisfied(ctx *verifyRunContext, s *store.Store, slug string, status store.FeatureStatus) store.VerifyCheckResult {
	cfg, err := s.LoadConfig()
	if err != nil {
		return store.VerifyCheckResult{
			ID:       CheckDependencyGateSatisfied,
			Severity: SeverityWarn,
			Passed:   true,
			Skipped:  true,
			Reason:   fmt.Sprintf("cannot load config: %v", err),
		}
	}
	if !cfg.DAGEnabled() {
		return store.VerifyCheckResult{
			ID:       CheckDependencyGateSatisfied,
			Severity: SeverityWarn,
			Passed:   true,
			Skipped:  true,
			Reason:   "DAG disabled in config",
		}
	}
	if gateErr := CheckDependencyGateSnapshot(s, slug, ctx.inv.Snapshot()); gateErr != nil {
		// Locate the first hard parent that fails the apply-gate so the
		// remediation can name slug + state.
		for _, dep := range status.DependsOn {
			if dep.Kind != store.DependencyKindHard {
				continue
			}
			ps, perr := ctx.inv.Snapshot().Load(dep.Slug)
			label := "<missing>"
			if perr == nil {
				if ps.State == store.StateApplied || ps.State == store.StateUpstreamMerged {
					continue
				}
				label = string(ps.State)
			}
			return store.VerifyCheckResult{
				ID:          CheckDependencyGateSatisfied,
				Severity:    SeverityWarn,
				Passed:      false,
				Remediation: fmt.Sprintf("hard parent %s in state=%s (warn-only at verify time)", dep.Slug, label),
			}
		}
		// Fallback if no specific parent could be identified.
		return store.VerifyCheckResult{
			ID:          CheckDependencyGateSatisfied,
			Severity:    SeverityWarn,
			Passed:      false,
			Remediation: gateErr.Error(),
		}
	}
	return store.VerifyCheckResult{
		ID:       CheckDependencyGateSatisfied,
		Severity: SeverityWarn,
		Passed:   true,
	}
}

// ── V9 — reconcile_outcome_consistent ───────────────────────────────────
//
// PRD §3.1 V9 (warn). ADR-013 D6 is binding: this check reads
// `status.Reconcile.Outcome` and ONLY that field. It must not stat or
// open any file under `artifacts/` (the recipe and post-apply patch are
// touched by V2/V3/V7/V8 only) and must never read
// `reconcile-session.json`.
func checkReconcileOutcomeConsistent(status store.FeatureStatus) store.VerifyCheckResult {
	outcome := status.Reconcile.Outcome
	if outcome == "" {
		return store.VerifyCheckResult{
			ID:       CheckReconcileOutcomeConsistent,
			Severity: SeverityWarn,
			Passed:   true,
			Skipped:  true,
			Reason:   "no Reconcile.Outcome set",
		}
	}
	switch outcome {
	case store.ReconcileReapplied, store.ReconcileUpstreamed, store.ReconcileStillNeeded:
		return store.VerifyCheckResult{
			ID:       CheckReconcileOutcomeConsistent,
			Severity: SeverityWarn,
			Passed:   true,
		}
	}
	return store.VerifyCheckResult{
		ID:          CheckReconcileOutcomeConsistent,
		Severity:    SeverityWarn,
		Passed:      false,
		Remediation: fmt.Sprintf("reconcile outcome is %s; verify cannot vouch for reconcile health (warn-only)", outcome),
	}
}

// ── V7 + V8 — hard-parent topological closure replay ────────────────────
//
// PRD §3.4.3 spec. ONE shadow is allocated for the run; V7 replays the
// hard-parent closure into it (parents in topological order) and then
// applies the target's recipe. V8 independently `git apply --check`s the
// target's `post-apply.patch` against the closure-replayed baseline by
// resetting the shadow after V7. Shadow is pruned via deferred call
// regardless of pass/fail (ADR-013 D7).
//
// The closure-replay primitive lives ONLY in this file (ADR-010 D2 +
// ADR-013 §3.4.3 "Why this is verify-only"). Do not factor out into a
// shared helper without an ADR amendment.
func skipV8Because(reason string) store.VerifyCheckResult {
	return store.VerifyCheckResult{
		ID:       CheckPostApplyPatchReplayClean,
		Severity: SeverityBlock,
		Passed:   true,
		Skipped:  true,
		Reason:   reason,
	}
}

func filterHardDeps(deps []store.Dependency) []store.Dependency {
	var out []store.Dependency
	for _, d := range deps {
		if d.Kind == store.DependencyKindHard {
			out = append(out, d)
		}
	}
	return out
}

func snapshotShadowTree(ctx *verifyRunContext, shadowPath string) (string, error) {
	if err := runShadowGit(ctx, shadowPath, "add", "-A", "-f"); err != nil {
		return "", err
	}
	out, stderr, err := ctx.runShadowGit(shadowPath, "write-tree")
	if err != nil {
		return "", fmt.Errorf("git write-tree: %v: %s", err, strings.TrimSpace(stderr))
	}
	tree := strings.TrimSpace(out)
	if tree == "" {
		return "", fmt.Errorf("git write-tree returned empty tree")
	}
	return tree, nil
}

func resetShadowToTree(ctx *verifyRunContext, shadowPath, tree string) error {
	if err := runShadowGit(ctx, shadowPath, "read-tree", "--reset", "-u", tree); err != nil {
		return err
	}
	return runShadowGit(ctx, shadowPath, "clean", "-fdx")
}

// runShadowGit runs a git command inside the shadow worktree under the
// offline discipline (ADR-013 D11: every object and materialization
// command carries GIT_NO_LAZY_FETCH=1).
func runShadowGit(ctx *verifyRunContext, shadowPath string, args ...string) error {
	_, stderr, err := ctx.runShadowGit(shadowPath, args...)
	if err != nil {
		return fmt.Errorf("git %s: %v: %s", strings.Join(args, " "), err, strings.TrimSpace(stderr))
	}
	return nil
}

func depSlugsHard(deps []store.Dependency) []string {
	var out []string
	for _, d := range deps {
		if d.Kind == store.DependencyKindHard {
			out = append(out, d.Slug)
		}
	}
	return out
}

// replayRecipeOpsInShadow applies recipe ops directly against the
// shadow worktree. It deliberately does NOT call ExecuteRecipe — that
// path consults `s.LoadConfig()` and the M14 `created_by` apply-time
// gate, both of which assume a real `.tpatch/` workspace at the store
// root. The shadow is a bare `git worktree` checkout of HEAD with no
// `.tpatch/` of its own.
//
// Returns (opIndex, err) where opIndex is 1-based and 0 on success.
// Before the first operation, every target is checked against the
// receipt slots of the workspace rooted at workspaceRoot, which holds
// the shadow: a link in the shadow checkout could otherwise reach a
// live slot (ADR-013 A7.3).
func replayRecipeOpsInShadow(workspaceRoot, shadowRoot, slug string, recipe ApplyRecipe) (int, error) {
	if err := recipereceipt.CheckOwner(slug, recipe.Feature, "recipe.feature"); err != nil {
		return 0, err
	}
	if i, err := recipeSlotRefusal(workspaceRoot, shadowRoot, recipe.Operations); err != nil {
		op := recipe.Operations[i]
		return i + 1, fmt.Errorf("[%s %s] %w", op.Type, op.Path, err)
	}
	for i, op := range recipe.Operations {
		if err := replayOpInShadow(shadowRoot, op); err != nil {
			return i + 1, fmt.Errorf("[%s %s] %w", op.Type, op.Path, err)
		}
	}
	return 0, nil
}

func replayOpInShadow(shadowRoot string, op RecipeOperation) error {
	target := filepath.Join(shadowRoot, op.Path)
	if err := safety.EnsureSafeRepoPath(shadowRoot, target); err != nil {
		return fmt.Errorf("path safety: %w", err)
	}
	switch op.Type {
	case "write-file":
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return err
		}
		return os.WriteFile(target, []byte(op.Content), 0o644)
	case "replace-in-file":
		content, err := os.ReadFile(target)
		if err != nil {
			return fmt.Errorf("file not found: %w", err)
		}
		text := string(content)
		if !strings.Contains(text, op.Search) {
			return fmt.Errorf("search text not found")
		}
		replaced := strings.Replace(text, op.Search, op.Replace, 1)
		return os.WriteFile(target, []byte(replaced), 0o644)
	case "append-file":
		f, err := os.OpenFile(target, os.O_APPEND|os.O_WRONLY, 0o644)
		if err != nil {
			return err
		}
		defer f.Close()
		_, err = f.WriteString(op.Content)
		return err
	case "ensure-directory":
		return os.MkdirAll(target, 0o755)
	default:
		return fmt.Errorf("unknown operation type %q", op.Type)
	}
}
