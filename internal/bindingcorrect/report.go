// Package bindingcorrect implements assessment and explicit publication for GH #29
// (ADR-024 A3–A6, ADR-053): `tpatch feature patch correct-bindings
// <slug>`. It captures one stable inventory of the workspace, proves the
// subject's unchanged canonical patch and its proposed bindings against
// a unique landing and every proposed parent, inventories dependents,
// diagnoses the first inconsistent dependency edge and reports the exact
// receipt and reviewed plan. Preview never writes; explicit mutation
// holds compatible authorities through publication or recovery.
package bindingcorrect

import (
	"encoding/json"
	"fmt"
	"io"
	"sort"
	"strings"

	"github.com/tesseracode/tesserapatch/internal/recipereceipt"
)

// Schema names the report format; SchemaVersion is its version.
const (
	Schema        = "tpatch.binding-correction-assessment"
	SchemaVersion = 2
)

// Results.
const (
	ResultEligible         = "eligible"
	ResultAlreadyPublished = "already-published"
	ResultNotNeeded        = "not-needed"
	ResultBlocked          = "blocked"
	ResultAccepted         = "accepted"
	ResultCleaned          = "cleaned"
	ResultDiscarded        = "discarded-prepared"
)

// Codes this package adds to the recipereceipt vocabulary (ADR-053).
const (
	CodeFeatureAbsent            recipereceipt.Code = "feature-absent"
	CodeStalePlan                recipereceipt.Code = "stale-plan"
	CodeStateIneligible          recipereceipt.Code = "state-ineligible"
	CodeManifestAbsent           recipereceipt.Code = "manifest-absent"
	CodeManifestMalformed        recipereceipt.Code = "manifest-malformed"
	CodePatchAbsent              recipereceipt.Code = "patch-absent"
	CodePatchEmpty               recipereceipt.Code = "patch-empty"
	CodePatchPathUnsupported     recipereceipt.Code = "patch-path-unsupported"
	CodePatchBytesChanged        recipereceipt.Code = "patch-bytes-changed"
	CodePatchIDMismatch          recipereceipt.Code = "patch-id-mismatch"
	CodeLandingAbsent            recipereceipt.Code = "landing-absent"
	CodeLandingAmbiguous         recipereceipt.Code = "landing-ambiguous"
	CodeLandingTrailerStale      recipereceipt.Code = "landing-trailer-stale"
	CodeLandingTrailerMalformed  recipereceipt.Code = "landing-trailer-malformed"
	CodeLandingTopology          recipereceipt.Code = "landing-topology"
	CodeLandingProofFailed       recipereceipt.Code = "landing-proof-failed"
	CodeParentMissing            recipereceipt.Code = "parent-missing"
	CodeParentUnproved           recipereceipt.Code = "parent-unproved"
	CodeParentCorrectionRequired recipereceipt.Code = "parent-correction-required"
	CodeParentReceiptUnavailable recipereceipt.Code = "parent-receipt-unavailable"
	CodeGraphInvalid             recipereceipt.Code = "graph-invalid"
	CodeGraphCycle               recipereceipt.Code = "graph-cycle"
	CodeKindConflict             recipereceipt.Code = "kind-conflict"
	CodePrerequisiteRemoved      recipereceipt.Code = "prerequisite-removed"
	CodeStatementMissing         recipereceipt.Code = "statement-missing"
	CodeStatementInvalid         recipereceipt.Code = "statement-invalid"
	CodeDependentsUnavailable    recipereceipt.Code = "dependents-unavailable"
	CodeOldBindingInvalid        recipereceipt.Code = "old-binding-invalid"
	CodePatchScopeUnsupported    recipereceipt.Code = "patch-scope-unsupported"
	CodeBaseSourceMismatch       recipereceipt.Code = "base-source-mismatch"
	CodeLandingBaseNotAncestor   recipereceipt.Code = "landing-base-not-ancestor"
	CodeReplacementUnproved      recipereceipt.Code = "replacement-unproved"
	CodeSupersessionConflict     recipereceipt.Code = "supersession-conflict"
)

// unknownFacts are the payload facts no correction can assert (A3).
var unknownFacts = []string{"original_capture_time", "original_author", "original_capture_selectors"}

// Identity is a reported artifact identity: presence, raw SHA-256,
// length and permission bits, plus its workspace-relative path. Never a
// body.
type Identity struct {
	Path    string
	Present bool
	SHA256  string
	Length  uint64
	Mode    uint32
}

// MarshalJSON emits {path?,present:false} for an absent identity and
// {path?,present:true,sha256,length,mode} otherwise.
func (id Identity) MarshalJSON() ([]byte, error) {
	var b strings.Builder
	b.WriteByte('{')
	if id.Path != "" {
		p, err := json.Marshal(id.Path)
		if err != nil {
			return nil, err
		}
		b.WriteString(`"path":`)
		b.Write(p)
		b.WriteByte(',')
	}
	if !id.Present {
		b.WriteString(`"present":false}`)
		return []byte(b.String()), nil
	}
	fmt.Fprintf(&b, `"present":true,"sha256":%q,"length":%d,"mode":%d}`, id.SHA256, id.Length, id.Mode)
	return []byte(b.String()), nil
}

func (id Identity) human() string {
	if !id.Present {
		return "absent"
	}
	return fmt.Sprintf("sha256:%s length %d mode %04o", id.SHA256, id.Length, id.Mode)
}

func (id Identity) receipt() recipereceipt.Identity {
	if !id.Present {
		return recipereceipt.Identity{}
	}
	return recipereceipt.Identity{Present: true, SHA256: id.SHA256, Length: id.Length, Mode: id.Mode}
}

// Digest is a raw byte identity without a mode.
type Digest struct {
	SHA256 string `json:"sha256"`
	Length uint64 `json:"length"`
}

// SubjectView is the selected current generation.
type SubjectView struct {
	Manifest               Identity `json:"manifest"`
	Entry                  Digest   `json:"entry"`
	Generation             uint64   `json:"generation"`
	GenerationID           string   `json:"generation_id"`
	RecomputedGenerationID string   `json:"recomputed_generation_id"`
	GenerationIDMatch      bool     `json:"generation_id_match"`
}

// PatchView is the canonical patch identity.
type PatchView struct {
	Canonical     Identity `json:"canonical"`
	PatchID       string   `json:"patch_id,omitempty"`
	EffectsSHA256 string   `json:"effects_sha256,omitempty"`
	Paths         []string `json:"paths,omitempty"`
	// ScopeNotes name paths under a natively excluded skill-asset
	// prefix (D2); a .tpatch/ path is a patch-scope-unsupported blocker.
	ScopeNotes []string `json:"scope_notes,omitempty"`
}

// Upper is the recorded upper assertion.
type Upper struct {
	Kind   string `json:"kind"`
	Ref    string `json:"ref"`
	Commit string `json:"commit"`
}

// BaseView is the unchanged base assertion. BaseCommit is proof (a
// commit reachable from HEAD and an ancestor of the landing parent);
// ApplyBaseCommit is the producer's source it is cross-checked against
// when recorded. A recorded upper commit resolves to a commit; the
// fields in HistoricalOnly are assertions this assessment cannot prove.
type BaseView struct {
	BaseCommit      string   `json:"base_commit"`
	ApplyBaseCommit string   `json:"apply_base_commit"`
	Upper           Upper    `json:"upper"`
	HistoricalOnly  []string `json:"historical_only"`
}

// DependencyRow is one old dependency snapshot row.
type DependencyRow struct {
	Slug               string `json:"slug"`
	Kind               string `json:"kind"`
	SatisfiedBy        string `json:"satisfied_by"`
	SatisfiedPatchID   string `json:"satisfied_patch_id,omitempty"`
	ParentGeneration   int    `json:"parent_generation"`
	ParentPatchSHA256  string `json:"parent_patch_sha256"`
	ParentRecipeSHA256 string `json:"parent_recipe_sha256"`
}

// OldBindings are the selected entry's recorded bindings.
type OldBindings struct {
	RecipeSHA256 string          `json:"recipe_sha256"`
	Dependencies []DependencyRow `json:"dependencies"`
}

// LandingRef is a landing commit and its single parent.
type LandingRef struct {
	Commit string `json:"commit"`
	Parent string `json:"parent"`
}

// ParentRow is one independently proved proposed parent.
type ParentRow struct {
	Slug             string     `json:"slug"`
	Kind             string     `json:"kind"`
	SatisfiedBy      string     `json:"satisfied_by"`
	SatisfiedPatchID string     `json:"satisfied_patch_id,omitempty"`
	Generation       uint64     `json:"generation"`
	GenerationID     string     `json:"generation_id"`
	Manifest         Identity   `json:"manifest"`
	Entry            Digest     `json:"entry"`
	Patch            Identity   `json:"patch"`
	Recipe           Identity   `json:"recipe"`
	Landing          LandingRef `json:"landing"`
	BlobSetSHA256    string     `json:"blob_set_sha256"`
	Receipt          string     `json:"receipt,omitempty"`
}

// StatementRow is one reviewed prerequisite statement.
type StatementRow struct {
	Parent string   `json:"parent"`
	File   Identity `json:"file"`
}

// ProposedBindings are the bindings the receipt would record.
type ProposedBindings struct {
	Recipe          Identity       `json:"recipe"`
	Parents         []ParentRow    `json:"parents"`
	DependsOnSHA256 string         `json:"depends_on_sha256,omitempty"`
	Statements      []StatementRow `json:"prerequisite_statements"`
	InputsSHA256    string         `json:"inputs_sha256,omitempty"`
}

// Trailers are the landing's D10 trailer values.
type Trailers struct {
	Feature      string `json:"feature"`
	PatchSHA256  string `json:"patch_sha256"`
	RecipeSHA256 string `json:"recipe_sha256"`
	BaseCommit   string `json:"base_commit"`
}

// Baselines name the commit each check ran at.
type Baselines struct {
	PatchForward    string `json:"patch_forward"`
	PatchReverse    string `json:"patch_reverse"`
	RecipeGates     string `json:"recipe_gates"`
	RecipePostimage string `json:"recipe_postimage"`
}

// LandingView is the selected landing and its proof scope.
type LandingView struct {
	Commit        string    `json:"commit"`
	Parent        string    `json:"parent,omitempty"`
	ParentTree    string    `json:"parent_tree,omitempty"`
	Trailers      Trailers  `json:"trailers"`
	BlobSetSHA256 string    `json:"blob_set_sha256,omitempty"`
	Baselines     Baselines `json:"baselines"`
}

// CheckView is one named proof check and its result; a check whose
// prerequisites failed is "not-evaluated", never passed.
type CheckView struct {
	Name   string `json:"name"`
	Result string `json:"result"`
}

// Blocker is one independently established refusal condition.
type Blocker struct {
	Code        string `json:"code"`
	Field       string `json:"field,omitempty"`
	Detail      string `json:"detail,omitempty"`
	Remediation string `json:"remediation,omitempty"`
}

// Edge states of the first-inconsistent-edge diagnostic.
const (
	EdgeConsistent        = "consistent"
	EdgeInconsistent      = "inconsistent"
	EdgeParentProofFailed = "parent-proof-failed"
	EdgeUnknown           = "unknown"
)

// EdgeView is one hard-ancestry edge of the subject: the child's
// current entry row for the parent against the parent's own raw current
// evidence.
type EdgeView struct {
	Child  string `json:"child"`
	Parent string `json:"parent"`
	State  string `json:"state"`
	Detail string `json:"detail,omitempty"`
}

// Diagnostic is the first-inconsistent-edge diagnostic. It never makes
// anything eligible.
//
// FirstInconsistent is the first established inconsistency in
// parents-first order; an unknown edge is never one. Unknown lists the
// edges whose state could not be established, and Caveat says when one
// of them precedes FirstInconsistent. PatchProof and RecipeProof are the
// subject's own patch and recipe check groups, reported independently
// (pass, fail, not-evaluated or, for the recipe, not-applicable).
type Diagnostic struct {
	Edges              []EdgeView `json:"edges"`
	FirstInconsistent  *EdgeView  `json:"first_inconsistent"`
	Unknown            []EdgeView `json:"unknown"`
	Caveat             string     `json:"caveat,omitempty"`
	SubjectProof       string     `json:"subject_proof"`
	PatchProof         string     `json:"patch_proof"`
	RecipeProof        string     `json:"recipe_proof"`
	SubjectProofDetail string     `json:"subject_proof_detail,omitempty"`
}

// Dependent is one affected dependent of the subject.
type Dependent struct {
	Slug           string `json:"slug"`
	Classification string `json:"classification"`
	Live           bool   `json:"live"`
	Historical     []int  `json:"historical_generations"`
	Via            string `json:"via,omitempty"`
	Snapshot       string `json:"snapshot,omitempty"`
}

// Dependents is the affected-dependents inventory (plan only, never the
// receipt).
//
// Findings lists every independent reason the inventory is unavailable
// when they are diagnostics beside an already-installed identical final
// (A10 Q5); otherwise those reasons are blockers.
type Dependents struct {
	State    string      `json:"state"`
	Detail   string      `json:"detail,omitempty"`
	Entries  []Dependent `json:"entries"`
	Findings []Blocker   `json:"findings,omitempty"`
}

// Slot states.
const (
	SlotAbsent     = "absent"
	SlotIdentical  = "identical"
	SlotCompeting  = "competing"
	SlotInvalid    = "invalid"
	SlotUnreadable = "unreadable"
	SlotPresent    = "present-not-compared"
)

// SlotView is the inspected final receipt slot before any requested mutation.
//
// Mode is the present slot file's permission bits. Identical requires exact
// bytes, receipt identity and FinalMode; mode is never inferred from bytes.
type SlotView struct {
	Path   string `json:"path"`
	State  string `json:"state"`
	Detail string `json:"detail,omitempty"`
	Mode   uint32 `json:"mode,omitempty"`
}

// DiagnosticEmptyLane names an empty, unjournaled binding-correction
// lane: neither evidence nor pending work (OL-D110 R1).
const DiagnosticEmptyLane = "empty-lane"

// LaneDiagnostic is a non-blocking lane observation. It never blocks and
// never makes anything eligible.
type LaneDiagnostic struct {
	Code   string `json:"code"`
	Path   string `json:"path"`
	Detail string `json:"detail,omitempty"`
}

// Report is the schema-v2 assessment/publication report. Unavailable members are
// omitted, never faked.
type Report struct {
	Schema               string            `json:"schema"`
	SchemaVersion        int               `json:"schema_version"`
	Feature              string            `json:"feature,omitempty"`
	Result               string            `json:"result"`
	HeadCommit           string            `json:"head_commit,omitempty"`
	ObjectFormat         string            `json:"object_format,omitempty"`
	Subject              *SubjectView      `json:"subject,omitempty"`
	Patch                *PatchView        `json:"patch,omitempty"`
	Base                 *BaseView         `json:"base,omitempty"`
	OldBindings          *OldBindings      `json:"old_bindings,omitempty"`
	ProposedBindings     *ProposedBindings `json:"proposed_bindings,omitempty"`
	Landing              *LandingView      `json:"landing,omitempty"`
	ProofScope           []CheckView       `json:"proof_scope,omitempty"`
	Unknowns             []string          `json:"unknowns"`
	Blockers             []Blocker         `json:"blockers"`
	NotEvaluated         []string          `json:"not_evaluated"`
	Diagnostic           *Diagnostic       `json:"diagnostic,omitempty"`
	Dependents           *Dependents       `json:"dependents,omitempty"`
	Slot                 *SlotView         `json:"slot,omitempty"`
	LaneDiagnostics      []LaneDiagnostic  `json:"lane_diagnostics,omitempty"`
	WriteSet             []string          `json:"write_set,omitempty"`
	ReceiptID            string            `json:"receipt_id,omitempty"`
	PlanID               string            `json:"plan_id,omitempty"`
	PublicationSupported bool              `json:"publication_supported"`
	Publication          *PublicationView  `json:"publication,omitempty"`
	AdmissionDiagnostics []Blocker         `json:"admission_diagnostics,omitempty"`
	proposal             *proposal
	// Note is a human-only reminder of what the result does not mean.
	Note string `json:"-"`
	// Exit is the process exit class: 0, 1 (usage/I/O) or 2 (blocked).
	Exit int `json:"-"`
}

// Result notes.
const (
	noteEligible  = "preview only: nothing was written; --accept requires this exact plan ID and a fresh full proof"
	notePublished = "the final slot already holds exactly this receipt; nothing was written"
	noteNotNeeded = "the recorded recipe digest and dependency rows already equal the proposal; nothing was written"
)

// PublicationView distinguishes acceptance from equality and recovery.
// State is the inspected state before mutation; Outcome describes this call.
type PublicationView struct {
	State         string `json:"state"`
	Outcome       string `json:"outcome,omitempty"`
	Detail        string `json:"detail,omitempty"`
	CleanupPlanID string `json:"cleanup_plan_id,omitempty"`
}

// remediation is per code. It never suggests copying a hash, editing a
// manifest or removing evidence without proved transaction ownership.
var remediation = map[recipereceipt.Code]string{
	recipereceipt.CodeUsage:               "Supply exactly one feature slug.",
	recipereceipt.CodeSlugInvalid:         "Use the canonical feature slug exactly as stored.",
	recipereceipt.CodeWorkspaceUnsafe:     "Use a plain local Git worktree whose root holds the patch workspace, on a supported host, without symlinked, multiply-linked, non-regular or unreadable components.",
	recipereceipt.CodeRecoveryConflict:    unprovedDirection + " Conflicting or installed evidence is not discarded.",
	recipereceipt.CodeRecoveryRequired:    "Inspect read-only with tpatch recipe recover <slug> and preserve evidence for the lane's own recovery rules. Inspection is not clearing or admission.",
	recipereceipt.CodeLimitExceeded:       "An input exceeds a fixed assessment bound; nothing beyond it was read.",
	recipereceipt.CodeRecipeAbsent:        "The selected generation records a recipe but the feature has none; a correction cannot remove the recipe.",
	recipereceipt.CodeRecipeInvalid:       "The recipe is not one strict recipe object; repair it and assess again.",
	recipereceipt.CodeOwnerMismatch:       "The recipe or status names a different feature; it is not this feature's evidence.",
	recipereceipt.CodeOperationInvalid:    "Repair the reported recipe operation's form.",
	recipereceipt.CodePathUnsafe:          "The reported recipe operation's path is outside the supported portable path domain.",
	recipereceipt.CodeGateMalformed:       "Repair the reported preimage gate's spelling.",
	recipereceipt.CodePrerequisiteInvalid: "The reported created_by parent is not a declared hard or soft dependency of this feature.",
	recipereceipt.CodeBindingMalformed:    "Recorded evidence (status or correction file) is malformed; inspect and preserve it, do not overwrite it.",
	recipereceipt.CodeBindingConflict:     "Correction evidence does not match the selected subject or reviewed receipt; preserve it, do not overwrite or discard it.",
	recipereceipt.CodeBaseMissing:         "The selected generation records no base commit; a correction never edits the base.",
	recipereceipt.CodeBaseAmbiguous:       "A recorded object ID is abbreviated; a correction never edits it.",
	recipereceipt.CodeBaseInvalid:         "A recorded object ID is not a full lowercase object ID of this repository's format; a correction never edits it.",
	recipereceipt.CodeHistoryUnavailable:  "Required local history or objects are missing or unreadable; restore the recorded local history.",
	recipereceipt.CodeBaseNotCommit:       "The recorded base must name a commit object itself.",
	recipereceipt.CodeBaseUnreachable:     "The recorded commit is not an ancestor of the current HEAD. Check the intended lineage; fetching an already-present commit will not change its ancestry.",
	CodeBaseSourceMismatch:                "Inspect the parent generation and producer landing independently. Tree comparison is diagnostic only; do not substitute a base or edit the manifest.",
	recipereceipt.CodeGateDisagrees:       "A recipe preimage gate does not hold at the landing's parent; the recipe is not the landed one.",
	recipereceipt.CodeProofUnsupported:    "The assessment met an object, path or input it cannot prove; nothing is eligible.",
	recipereceipt.CodeProofFailed:         "Ordered recipe execution fails at the landing's parent; the recipe is not the landed one.",
	recipereceipt.CodeSubjectAmbiguous:    "The generation manifest does not select one unambiguous current entry; inspect and preserve it.",
	recipereceipt.CodeSubjectAbsent:       "The generation manifest records no generation, so there is nothing to correct.",
	recipereceipt.CodePatchUnparseable:    "The canonical patch is not a patch Git parses; a correction never edits the patch.",
	CodeFeatureAbsent:                     "The feature is not tracked in this workspace.",
	CodeStalePlan:                         "Review changed inputs; a stale plan cannot resume publication. " + discardDirection + " Unproved residue needs manual investigation, not repeated preview.",
	CodeStateIneligible:                   "The feature is rejected, reconciling or has a pending unapply baseline; finish that work first.",
	CodeManifestAbsent:                    "The feature has no generation manifest; this is a legacy-adoption (#20) case, not a correction.",
	CodeManifestMalformed:                 "The generation manifest is not one the native loader accepts; inspect and preserve it.",
	CodePatchAbsent:                       "The canonical patch is missing; a correction binds the unchanged recorded patch only.",
	CodePatchEmpty:                        "The canonical patch is empty; a correction binds the unchanged recorded patch only.",
	CodePatchPathUnsupported:              "The selected generation names a canonical patch path this build does not read.",
	CodePatchBytesChanged:                 "The canonical patch bytes differ from the selected generation's digest (even with the same patch-id); record a new generation instead.",
	CodePatchIDMismatch:                   "The canonical patch's stable patch-id differs from the recorded one; inspect and preserve the evidence.",
	CodeLandingAbsent:                     "No reachable commit carries landing trailers for this feature; a correction needs a unique landing.",
	CodeLandingAmbiguous:                  "More than one reachable commit carries matching landing trailers; a correction needs a unique landing.",
	CodeLandingTrailerStale:               "Landing trailers exist but none names the current patch, recipe and base.",
	CodeLandingTrailerMalformed:           "A landing commit's trailers are malformed, repeated or inconsistent with its message; inspect and preserve it.",
	CodeLandingTopology:                   "The landing commit must have exactly one parent.",
	CodeLandingProofFailed:                "The canonical patch does not reproduce the landing from its parent; matching trailers are not proof.",
	CodeParentMissing:                     "A declared parent is not a tracked feature.",
	CodeParentUnproved:                    "A proposed parent's own evidence or landing does not prove; a child's copied snapshot proves nothing.",
	CodeParentCorrectionRequired:          "A proposed parent's recipe or manifest disagrees with its own evidence; the parent needs its own correction first.",
	CodeParentReceiptUnavailable:          "Inspect the named parent's final and transaction lane. Only an independently reproduced, current recipe-only correction can authorize this edge.",
	CodeGraphInvalid:                      "The live dependency graph is invalid for this feature; repair status.depends_on first.",
	CodeGraphCycle:                        "The live dependency graph has a cycle through this feature's closure.",
	CodeKindConflict:                      "A parent is declared more than once with different kinds.",
	CodePrerequisiteRemoved:               "A recorded hard prerequisite was removed with no reviewed replacement.",
	CodeStatementMissing:                  "A prerequisite substitution needs a reviewed statement for each added parent.",
	CodeStatementInvalid:                  "A prerequisite statement must be a nonempty UTF-8 regular file of at most 64 KiB.",
	CodeDependentsUnavailable:             "The dependents inventory is unreadable or incomplete; it must be complete before any publication.",
}

// Remediation returns the fixed remediation text for a code.
func Remediation(code recipereceipt.Code) string { return remediation[code] }

// issue is one blocker before reporting, with its exit class.
type issue struct {
	code   recipereceipt.Code
	field  string
	detail string
	exit   int
}

func issueOf(field string, err error) issue {
	ref, ok := recipereceipt.AsRefusal(err)
	if !ok {
		return issue{code: recipereceipt.CodeWorkspaceUnsafe, field: field, detail: err.Error(), exit: recipereceipt.ExitIO}
	}
	detail := ref.Detail
	if ref.Err != nil {
		if detail != "" {
			detail += ": "
		}
		detail += ref.Err.Error()
	}
	if ref.Op > 0 {
		detail = fmt.Sprintf("op %d: %s", ref.Op, detail)
	}
	f := field
	if ref.Field != "" {
		if f != "" {
			f += "."
		}
		f += ref.Field
	}
	exit := ref.Exit
	if exit == 0 {
		exit = recipereceipt.ExitPolicy
	}
	return issue{code: ref.Code, field: f, detail: detail, exit: exit}
}

func (i issue) blocker() Blocker {
	advice := remediation[i.code]
	if advice == "" {
		advice = "Inspect the reported condition and preserve publication evidence; no overwrite, rollback or automatic recovery is authorized."
	}
	return Blocker{Code: string(i.code), Field: i.field, Detail: i.detail, Remediation: advice}
}

// blockedReport is the report for a fatal refusal: only the stable
// envelope, the HEAD and that one blocker survive.
func blockedReport(base Report, err error) Report {
	r := Report{Schema: Schema, SchemaVersion: SchemaVersion, Feature: base.Feature, HeadCommit: base.HeadCommit,
		ObjectFormat: base.ObjectFormat, Unknowns: unknownFacts, NotEvaluated: []string{}}
	i := issueOf("", err)
	r.Result = ResultBlocked
	r.Blockers = []Blocker{i.blocker()}
	r.Exit = i.exit
	return r
}

// WriteJSON writes the report as one JSON object and LF.
func (r Report) WriteJSON(w io.Writer) error {
	b, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		return err
	}
	_, err = w.Write(append(b, '\n'))
	return err
}

// WriteHuman writes paths, codes and hashes, never bodies.
func (r Report) WriteHuman(w io.Writer) error {
	var b strings.Builder
	fmt.Fprintf(&b, "correct-bindings %s: %s\n", r.Feature, r.Result)
	if r.HeadCommit != "" {
		fmt.Fprintf(&b, "head: %s (%s)\n", r.HeadCommit, r.ObjectFormat)
	}
	if len(r.Unknowns) > 0 {
		fmt.Fprintf(&b, "unknown capture facts (never asserted): %s\n", strings.Join(r.Unknowns, ", "))
	}
	if s := r.Subject; s != nil {
		fmt.Fprintf(&b, "subject: generation %d %s (recomputed %s, match %t)\n", s.Generation, s.GenerationID, s.RecomputedGenerationID, s.GenerationIDMatch)
		fmt.Fprintf(&b, "manifest: %s %s\n", s.Manifest.Path, s.Manifest.human())
	}
	if p := r.Patch; p != nil {
		fmt.Fprintf(&b, "patch: %s %s", p.Canonical.Path, p.Canonical.human())
		if p.PatchID != "" {
			fmt.Fprintf(&b, " patch-id %s", p.PatchID)
		}
		b.WriteString("\n")
	}
	if p := r.Base; p != nil {
		fmt.Fprintf(&b, "base: %s (unchanged)\n", p.BaseCommit)
	}
	if o := r.OldBindings; o != nil {
		fmt.Fprintf(&b, "old recipe: %s\n", orNone(o.RecipeSHA256))
		for _, d := range o.Dependencies {
			fmt.Fprintf(&b, "  old parent %s (%s): generation %d patch %s recipe %s%s\n", d.Slug, d.Kind, d.ParentGeneration, orNone(d.ParentPatchSHA256), orNone(d.ParentRecipeSHA256), satisfaction(d.SatisfiedBy, d.SatisfiedPatchID))
		}
	}
	if p := r.ProposedBindings; p != nil {
		fmt.Fprintf(&b, "proposed recipe: %s %s\n", p.Recipe.Path, p.Recipe.human())
		for _, row := range p.Parents {
			fmt.Fprintf(&b, "  proposed parent %s (%s): generation %d patch %s recipe %s landing %s%s\n", row.Slug, row.Kind, row.Generation, row.Patch.SHA256, orNone(row.Recipe.SHA256), row.Landing.Commit, satisfaction(row.SatisfiedBy, row.SatisfiedPatchID))
			if row.Receipt != "" {
				fmt.Fprintf(&b, "    parent receipt: %s\n", row.Receipt)
			}
		}
		for _, s := range p.Statements {
			fmt.Fprintf(&b, "  statement %s: %s %s\n", s.Parent, s.File.Path, s.File.human())
		}
	}
	if l := r.Landing; l != nil {
		fmt.Fprintf(&b, "landing: %s parent %s\n", l.Commit, l.Parent)
	}
	for _, c := range r.ProofScope {
		fmt.Fprintf(&b, "  check %s: %s\n", c.Name, c.Result)
	}
	if d := r.Diagnostic; d != nil {
		if d.FirstInconsistent != nil {
			fmt.Fprintf(&b, "first inconsistent edge: %s -> %s (%s)", d.FirstInconsistent.Child, d.FirstInconsistent.Parent, d.FirstInconsistent.State)
			if d.FirstInconsistent.Detail != "" {
				fmt.Fprintf(&b, ": %s", d.FirstInconsistent.Detail)
			}
			b.WriteString("\n")
		} else {
			b.WriteString("first inconsistent edge: none established\n")
		}
		if d.Caveat != "" {
			fmt.Fprintf(&b, "  caveat: %s\n", d.Caveat)
		}
		for _, e := range d.Unknown {
			fmt.Fprintf(&b, "  unknown edge: %s -> %s: %s\n", e.Child, e.Parent, e.Detail)
		}
		fmt.Fprintf(&b, "subject proof: %s (patch %s, recipe %s)\n", d.SubjectProof, d.PatchProof, d.RecipeProof)
	}
	if d := r.Dependents; d != nil {
		fmt.Fprintf(&b, "dependents: %s (%d)\n", d.State, len(d.Entries))
		for _, e := range d.Entries {
			fmt.Fprintf(&b, "  %s: %s", e.Slug, e.Classification)
			if e.Via != "" {
				fmt.Fprintf(&b, " via %s", e.Via)
			}
			if len(e.Historical) > 0 {
				gens := make([]string, len(e.Historical))
				for i, g := range e.Historical {
					gens[i] = fmt.Sprint(g)
				}
				fmt.Fprintf(&b, " historical generations %s", strings.Join(gens, ","))
			}
			if e.Snapshot != "" {
				fmt.Fprintf(&b, " current snapshot %s", e.Snapshot)
			}
			b.WriteString("\n")
		}
		for _, f := range d.Findings {
			fmt.Fprintf(&b, "  inventory finding %s (field %s): %s\n", f.Code, f.Field, f.Detail)
		}
	}
	if s := r.Slot; s != nil {
		fmt.Fprintf(&b, "slot: %s (%s)", s.Path, s.State)
		if s.Detail != "" {
			fmt.Fprintf(&b, ": %s", s.Detail)
		}
		if s.Mode != 0 {
			fmt.Fprintf(&b, "; installed mode %04o", s.Mode)
		}
		b.WriteString("\n")
	}
	for _, d := range r.LaneDiagnostics {
		fmt.Fprintf(&b, "lane diagnostic %s: %s: %s\n", d.Code, d.Path, d.Detail)
	}
	if len(r.WriteSet) > 0 {
		fmt.Fprintf(&b, "write set: %s\n", strings.Join(r.WriteSet, ", "))
	}
	if r.ReceiptID != "" {
		fmt.Fprintf(&b, "receipt id: %s\n", r.ReceiptID)
	}
	if r.PlanID != "" {
		fmt.Fprintf(&b, "plan id: %s\n", r.PlanID)
	}
	fmt.Fprintf(&b, "publication supported: %t\n", r.PublicationSupported)
	for _, diagnostic := range r.AdmissionDiagnostics {
		fmt.Fprintf(&b, "admission diagnostic %s: %s\n", diagnostic.Code, diagnostic.Detail)
	}
	if r.Publication != nil {
		fmt.Fprintf(&b, "publication: %s", r.Publication.State)
		if r.Publication.Outcome != "" {
			fmt.Fprintf(&b, " (%s)", r.Publication.Outcome)
		}
		if r.Publication.Detail != "" {
			fmt.Fprintf(&b, ": %s", r.Publication.Detail)
		}
		b.WriteByte('\n')
		if r.Publication.CleanupPlanID != "" {
			fmt.Fprintf(&b, "explicit cleanup plan id: %s\n", r.Publication.CleanupPlanID)
		}
	}
	for _, bl := range r.Blockers {
		fmt.Fprintf(&b, "blocker %s", bl.Code)
		if bl.Field != "" {
			fmt.Fprintf(&b, " (field %s)", bl.Field)
		}
		if bl.Detail != "" {
			fmt.Fprintf(&b, ": %s", bl.Detail)
		}
		b.WriteString("\n")
		if bl.Remediation != "" {
			fmt.Fprintf(&b, "  remediation: %s\n", bl.Remediation)
		}
	}
	if len(r.NotEvaluated) > 0 {
		fmt.Fprintf(&b, "not evaluated: %s\n", strings.Join(r.NotEvaluated, ", "))
	}
	if r.Note != "" {
		fmt.Fprintf(&b, "note: %s\n", r.Note)
	}
	_, err := io.WriteString(w, b.String())
	return err
}

func satisfaction(by, patchID string) string {
	out := ""
	if by != "" {
		out += " satisfied_by " + by
	}
	if patchID != "" {
		out += " satisfied_patch_id " + patchID
	}
	return out
}

func orNone(s string) string {
	if s == "" {
		return "none"
	}
	return s
}

// sortBlockers orders blockers deterministically by code, field and
// detail, dropping exact duplicates.
func sortBlockers(in []Blocker) []Blocker {
	sort.SliceStable(in, func(i, j int) bool {
		a, b := in[i], in[j]
		if a.Code != b.Code {
			return a.Code < b.Code
		}
		if a.Field != b.Field {
			return a.Field < b.Field
		}
		return a.Detail < b.Detail
	})
	out := in[:0]
	for i, bl := range in {
		if i > 0 && bl == in[i-1] {
			continue
		}
		out = append(out, bl)
	}
	return out
}
