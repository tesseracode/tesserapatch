// Package recipeassess is the read-only assessment half of GH #19 slice 1b
// (ADR-013 Amendment 7): `tpatch recipe assess <slug> --manual` and
// `tpatch recipe adopt <slug>`. It captures one stable inventory of the
// workspace and of the recipe owner's committed namespace at the captured
// HEAD, walks the A7.5 ladder through row 8 and reports a deterministic
// plan. It never writes: there is no qualified publisher in this slice.
package recipeassess

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"github.com/tesseracode/tesserapatch/internal/recipereceipt"
)

// SchemaVersion is the assessment report schema (A7.4).
const SchemaVersion = 1

// Action is the assessment surface.
type Action string

const (
	// ActionAssess is `recipe assess <slug> --manual`.
	ActionAssess Action = "assess"
	// ActionAdopt is `recipe adopt <slug>` (historical adoption).
	ActionAdopt Action = "adopt"
)

// Results (A7.4).
const (
	ResultEligible        = "eligible"
	ResultAlreadyAccepted = "already-accepted"
	ResultNotNeeded       = "not-needed"
	ResultBlocked         = "blocked"
)

// A7.5 codes that the reviewed library does not define.
const (
	CodeFeatureAbsent          recipereceipt.Code = "feature-absent"
	CodeRecoveryConflict                          = recipereceipt.CodeRecoveryConflict
	CodeRecoveryRequired                          = recipereceipt.CodeRecoveryRequired
	CodeCheckpointIneligible   recipereceipt.Code = "checkpoint-ineligible"
	CodeAnchorNotNeeded        recipereceipt.Code = "anchor-not-needed"
	CodeCheckpointAdvanced     recipereceipt.Code = "checkpoint-advanced"
	CodeCheckpointInconsistent recipereceipt.Code = "checkpoint-inconsistent"
	CodeStalePlan              recipereceipt.Code = "stale-plan"
)

// Identity is a reported artifact identity: presence, raw SHA-256,
// length and permission bits (as the receipt binds them), plus a
// workspace-relative path where one is reported. Never a body.
type Identity struct {
	Path    string
	Present bool
	SHA256  string
	Length  uint64
	Mode    uint32
}

// MarshalJSON emits {present:false} for an absent identity and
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

// ProofRow is one ordered operation's literal gate result at B.
type ProofRow struct {
	Op      int    `json:"op"`
	Type    string `json:"type"`
	Path    string `json:"path"`
	Gate    string `json:"gate"`
	SHA256  string `json:"sha256,omitempty"`
	Blob    string `json:"blob,omitempty"`
	GitMode string `json:"git_mode,omitempty"`
}

// PriorBinding is the receipt's bindings member as it would be written.
type PriorBinding struct {
	PriorProvenance Identity `json:"prior_provenance"`
	Prerequisites   string   `json:"prerequisites"`
}

// Blocker is the first failing A7.5 condition.
type Blocker struct {
	Code   string `json:"code"`
	Op     int    `json:"op,omitempty"`
	Field  string `json:"field,omitempty"`
	Detail string `json:"detail,omitempty"`
}

// Report is the schema-v1 assessment report. Unavailable fields are
// omitted, never faked.
type Report struct {
	SchemaVersion        int           `json:"schema_version"`
	Action               Action        `json:"action"`
	Feature              string        `json:"feature,omitempty"`
	Origin               string        `json:"origin"`
	Result               string        `json:"result"`
	BaseSource           string        `json:"base_source,omitempty"`
	BaseCommit           string        `json:"base_commit,omitempty"`
	HeadCommit           string        `json:"head_commit,omitempty"`
	ObjectFormat         string        `json:"object_format,omitempty"`
	Recipe               *Identity     `json:"recipe,omitempty"`
	ProofScope           []ProofRow    `json:"proof_scope,omitempty"`
	PriorBinding         *PriorBinding `json:"prior_binding,omitempty"`
	FinalWriteRoles      []string      `json:"final_write_roles,omitempty"`
	ReceiptID            string        `json:"receipt_id,omitempty"`
	PlanID               string        `json:"plan_id,omitempty"`
	PublicationSupported bool          `json:"publication_supported"`
	Blocker              *Blocker      `json:"blocker,omitempty"`
	Remediation          string        `json:"remediation,omitempty"`
	// Note is a human-only reminder of what the result does not mean.
	Note string `json:"-"`

	// Exit is the A7.5 process exit class: 0, 1 (usage/I/O) or 2 (policy).
	Exit int `json:"-"`
}

// Fixed result notes. A validated base is not a generation base and an
// eligible plan is not a statement that applying now is safe.
const (
	noteEligible        = "validated at the reported base only: not evidence that the recipe was generated there or is safe to apply now; no qualified publisher exists, nothing was written"
	noteAlreadyAccepted = "a valid receipt for this subject already exists; nothing was written"
	noteNotNeeded       = "no operation carries a preimage gate, so no historical receipt is needed; nothing was written"
)

// remediation is per code (A7.5). It names no writer, command, flag or
// recovery procedure, and never suggests copying a timestamp,
// hand-writing a sidecar or deleting a gate.
var remediation = map[recipereceipt.Code]string{
	recipereceipt.CodeUsage:               "Supply exactly one feature slug and the mode the action requires.",
	recipereceipt.CodeSlugInvalid:         "Use the canonical feature slug exactly as stored.",
	recipereceipt.CodeWorkspaceUnsafe:     "Use a plain local Git worktree whose root holds the patch workspace, on a supported host, without symlinked, multiply-linked or unreadable components or a redirecting Git environment.",
	CodeRecoveryConflict:                  "A pending transaction lane holds entries this build does not recognize; inspect and preserve it. Nothing was assessed.",
	CodeRecoveryRequired:                  "A pending transaction exists for this workspace or feature; complete or recover it with its own procedure before assessment. Nothing was assessed.",
	CodeFeatureAbsent:                     "The feature is not tracked in this workspace.",
	recipereceipt.CodeRecipeAbsent:        "The feature has no apply recipe to assess.",
	recipereceipt.CodeLimitExceeded:       "An input exceeds a fixed assessment bound; nothing beyond it was read.",
	recipereceipt.CodeRecipeInvalid:       "The recipe is not one strict recipe object; repair it before assessment.",
	recipereceipt.CodeOwnerMismatch:       "The recipe or status names a different feature; it is not this feature's evidence.",
	recipereceipt.CodeOperationInvalid:    "Repair the reported operation's form.",
	recipereceipt.CodePathUnsafe:          "The reported operation's path is outside the supported portable path domain.",
	recipereceipt.CodeGateMalformed:       "Repair the reported preimage gate's spelling; gates are legal only on write-file.",
	recipereceipt.CodePrerequisiteInvalid: "The reported created_by parent is not a declared hard or soft dependency of this feature.",
	recipereceipt.CodeBindingMalformed:    "Existing binding evidence is malformed; inspect and preserve it, do not overwrite it.",
	recipereceipt.CodeBindingConflict:     "Existing receipt or provenance evidence disagrees with this subject or its committed copy; inspect and preserve it, do not overwrite it.",
	recipereceipt.CodeBaseSourceConflict:  "Committed and working-tree lifecycle evidence disagree; inspect and reconcile them after review. No other base is searched.",
	CodeCheckpointIneligible:              "The feature has recorded apply, generation or unapply work, so a fresh manual checkpoint is not available; the recorded work is not replaced by the current HEAD.",
	CodeAnchorNotNeeded:                   "No operation carries a preimage gate, so no historical receipt is needed.",
	recipereceipt.CodeBaseMissing:         "No recorded base is available for this route; restore the recorded local history or genuinely re-author the recipe.",
	recipereceipt.CodeBaseAmbiguous:       "The recorded base is abbreviated or asserted more than once; inspect and preserve the evidence.",
	recipereceipt.CodeBaseInvalid:         "The recorded base is not a full lowercase object ID; inspect and preserve the evidence.",
	recipereceipt.CodeHistoryUnavailable:  "Required local history or objects are missing or unreadable; restore the recorded local history or genuinely re-author the recipe.",
	recipereceipt.CodeBaseNotCommit:       "The recorded base must name a commit object itself; inspect and preserve the evidence.",
	recipereceipt.CodeBaseUnreachable:     "The recorded base is not an ancestor of the current HEAD; restore the recorded local history or genuinely re-author the recipe.",
	recipereceipt.CodeGateDisagrees:       "A preimage gate does not hold at the reported base; reconcile or re-author after review. No other base is searched.",
	recipereceipt.CodeProofUnsupported:    "The assessment met an object, path or input it cannot prove; nothing was accepted.",
	recipereceipt.CodeProofFailed:         "Ordered execution of the recipe fails at the reported base; reconcile or re-author after review. No other base is searched.",
	CodeCheckpointAdvanced:                "The feature's lifecycle advanced past the accepted manual checkpoint; the receipt remains evidence and nothing is rewound or rewritten.",
	CodeCheckpointInconsistent:            "The accepted manual checkpoint's derived artifacts no longer match it; the receipt remains evidence and nothing is rewound or rewritten.",
	CodeStalePlan:                         "Inputs changed during assessment; assess again once the workspace is quiescent.",
}

// Remediation returns the fixed remediation text for a code.
func Remediation(code recipereceipt.Code) string { return remediation[code] }

// Origin returns the receipt kind string the action concerns.
func (a Action) Origin() string {
	if a == ActionAdopt {
		return string(recipereceipt.KindLegacyRecipeAdoption)
	}
	return string(recipereceipt.KindManualRecipeAcceptance)
}

func (a Action) kind() recipereceipt.ReceiptKind {
	return recipereceipt.ReceiptKind(a.Origin())
}

// blockedReport builds the report for a refusal. Ordinary refusals keep
// the library's exit class; anything untyped is host I/O (exit 1).
func blockedReport(base Report, err error) Report {
	r := base
	r.Result = ResultBlocked
	r.PlanID, r.ReceiptID, r.Note, r.FinalWriteRoles = "", "", "", nil
	ref, ok := recipereceipt.AsRefusal(err)
	if !ok {
		ref = &recipereceipt.Refusal{Code: recipereceipt.CodeWorkspaceUnsafe, Exit: recipereceipt.ExitIO, Err: err}
	}
	detail := ref.Detail
	if ref.Err != nil {
		if detail != "" {
			detail += ": "
		}
		detail += ref.Err.Error()
	}
	r.Blocker = &Blocker{Code: string(ref.Code), Op: ref.Op, Field: ref.Field, Detail: detail}
	r.Remediation = remediation[ref.Code]
	r.Exit = ref.Exit
	if r.Exit == 0 {
		r.Exit = recipereceipt.ExitPolicy
	}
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

// WriteHuman writes paths, indexes, codes and hashes, never bodies.
func (r Report) WriteHuman(w io.Writer) error {
	var b strings.Builder
	fmt.Fprintf(&b, "recipe %s %s: %s\n", r.Action, r.Feature, r.Result)
	fmt.Fprintf(&b, "origin: %s\n", r.Origin)
	if r.BaseCommit != "" {
		fmt.Fprintf(&b, "base: %s (%s)\n", r.BaseCommit, r.BaseSource)
	}
	if r.HeadCommit != "" {
		fmt.Fprintf(&b, "head: %s\n", r.HeadCommit)
	}
	if r.ObjectFormat != "" {
		fmt.Fprintf(&b, "object format: %s\n", r.ObjectFormat)
	}
	if r.Recipe != nil {
		fmt.Fprintf(&b, "recipe: %s %s\n", r.Recipe.Path, r.Recipe.human())
	}
	if len(r.ProofScope) > 0 {
		b.WriteString("proof scope:\n")
		for _, row := range r.ProofScope {
			fmt.Fprintf(&b, "  op %d %s %s: %s", row.Op, row.Type, row.Path, row.Gate)
			if row.SHA256 != "" {
				fmt.Fprintf(&b, " sha256:%s blob %s mode %s", row.SHA256, row.Blob, row.GitMode)
			}
			b.WriteString("\n")
		}
	}
	if p := r.PriorBinding; p != nil {
		fmt.Fprintf(&b, "prior provenance: %s\n", p.PriorProvenance.human())
		fmt.Fprintf(&b, "prerequisites: %s\n", p.Prerequisites)
	}
	if len(r.FinalWriteRoles) > 0 {
		fmt.Fprintf(&b, "final write roles: %s\n", strings.Join(r.FinalWriteRoles, ", "))
	}
	if r.ReceiptID != "" {
		fmt.Fprintf(&b, "receipt id: %s\n", r.ReceiptID)
	}
	if r.PlanID != "" {
		fmt.Fprintf(&b, "plan id: %s\n", r.PlanID)
	}
	fmt.Fprintf(&b, "publication supported: %t\n", r.PublicationSupported)
	if r.Blocker != nil {
		fmt.Fprintf(&b, "code: %s", r.Blocker.Code)
		if r.Blocker.Op > 0 {
			fmt.Fprintf(&b, " (op %d", r.Blocker.Op)
			if r.Blocker.Field != "" {
				fmt.Fprintf(&b, " field %s", r.Blocker.Field)
			}
			b.WriteString(")")
		} else if r.Blocker.Field != "" {
			fmt.Fprintf(&b, " (field %s)", r.Blocker.Field)
		}
		b.WriteString("\n")
		if r.Blocker.Detail != "" {
			fmt.Fprintf(&b, "detail: %s\n", r.Blocker.Detail)
		}
	}
	if r.Remediation != "" {
		fmt.Fprintf(&b, "remediation: %s\n", r.Remediation)
	}
	if r.Note != "" {
		fmt.Fprintf(&b, "note: %s\n", r.Note)
	}
	_, err := io.WriteString(w, b.String())
	return err
}
