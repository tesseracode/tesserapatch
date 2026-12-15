package bindingcorrect

import (
	"fmt"
	"io"
	"strings"
)

// Binding-only read results (ADR-024 A5, C3). None is "valid": the
// readers recheck bindings, not the recorded landing proof.
const (
	// ReadProofNotRechecked: every binding matches; the recorded proof
	// scope and landing are reported, not rechecked.
	ReadProofNotRechecked = "proof-not-rechecked"
	// ReadStale: a binding the receipt names changed since publication.
	ReadStale = "stale"
	// ReadInvalid: the receipt disagrees with itself, its unchanged
	// subject or the object graph it records.
	ReadInvalid = "invalid"
	// ReadUnavailable: a needed fact could not be established (missing
	// object, unreadable file, bound exceeded).
	ReadUnavailable = "unavailable"
	// ReadUnstable: the workspace changed during the read.
	ReadUnstable = "unstable"
	// ReadConflict: the slot is not a cleanly published final; Code is
	// the receiptpub code.
	ReadConflict = "conflict"
	// ReadAuditOnly: decoded and diagnosed for audit, never applied to
	// the current generation.
	ReadAuditOnly = "audit-only"
)

// Projection roles.
const (
	RoleActive    = "active"
	RoleAuditOnly = "audit-only"
)

// Raw manifest validation results.
const (
	ManifestLoaded      = "loaded"
	ManifestAbsent      = "absent"
	ManifestMalformed   = "malformed"
	ManifestUnavailable = "unavailable"
)

// Readout is one binding-only read over the requested features. A
// feature with a stable missing or empty slot directory is absent.
type Readout struct {
	Features []FeatureCorrections `json:"features"`
}

// Empty reports a read that found no correction slot.
func (r Readout) Empty() bool { return len(r.Features) == 0 }

// Find returns slug's result, or nil.
func (r Readout) Find(slug string) *FeatureCorrections {
	for i := range r.Features {
		if r.Features[i].Feature == slug {
			return &r.Features[i]
		}
	}
	return nil
}

// FeatureCorrections is one feature's correction annotation. Status is
// the feature-level failure (including a limit on any slot), otherwise
// the active projection's status, or audit-only with no active slot. The
// raw manifest result, the active projection, audit-only projections
// and the recomputed dependents are separate fields; none changes the
// feature's lifecycle, freshness or verdicts.
type FeatureCorrections struct {
	Feature    string         `json:"feature"`
	Status     string         `json:"status"`
	Code       string         `json:"code,omitempty"`
	Detail     string         `json:"detail,omitempty"`
	Manifest   *ManifestCheck `json:"manifest,omitempty"`
	Active     *Projection    `json:"active,omitempty"`
	AuditOnly  []Projection   `json:"audit_only,omitempty"`
	Dependents *Dependents    `json:"dependents,omitempty"`
}

// ManifestCheck is the raw manifest validation result, reported apart
// from every receipt projection (doctor D2: no masking).
type ManifestCheck struct {
	Path       string `json:"path"`
	Result     string `json:"result"`
	Code       string `json:"code,omitempty"`
	Detail     string `json:"detail,omitempty"`
	Generation uint64 `json:"selected_generation,omitempty"`
}

// Projection is one correction slot's binding-only result. Original is
// the receipt's historical (old) bindings, Prospective the bindings it
// supplies and Recorded the recorded landing proof, which the reader
// never reruns.
type Projection struct {
	Generation     uint64          `json:"generation,omitempty"`
	Path           string          `json:"path"`
	Role           string          `json:"role"`
	Status         string          `json:"status"`
	Code           string          `json:"code,omitempty"`
	Reason         string          `json:"reason,omitempty"`
	Binding        string          `json:"binding,omitempty"`
	Detail         string          `json:"detail,omitempty"`
	ReceiptID      string          `json:"receipt_id,omitempty"`
	Original       *OldBindings    `json:"original,omitempty"`
	Prospective    *Prospective    `json:"prospective,omitempty"`
	Recorded       *RecordedProof  `json:"recorded,omitempty"`
	ParentReceipts []ParentReceipt `json:"parent_receipts,omitempty"`
	Notes          []string        `json:"notes,omitempty"`
}

// Prospective are the bindings a correction receipt supplies.
type Prospective struct {
	Recipe          Identity          `json:"recipe"`
	Parents         []ParentRow       `json:"parents"`
	DependsOnSHA256 string            `json:"depends_on_sha256"`
	Statements      []StatementDigest `json:"prerequisite_statements"`
	InputsSHA256    string            `json:"inputs_sha256"`
}

// StatementDigest is one bound prerequisite statement.
type StatementDigest struct {
	Parent string `json:"parent"`
	Digest Digest `json:"digest"`
}

// RecordedProof is the receipt's recorded landing and ordered proof
// scope, reported and not rechecked.
type RecordedProof struct {
	Landing       LandingRef  `json:"landing"`
	ParentTree    string      `json:"landing_parent_tree"`
	Trailers      Trailers    `json:"trailers"`
	BlobSetSHA256 string      `json:"blob_set_sha256,omitempty"`
	Baselines     Baselines   `json:"baselines"`
	ProofScope    []CheckView `json:"proof_scope"`
}

// ParentReceipt is a cited parent correction receipt's own result.
type ParentReceipt struct {
	Feature    string `json:"feature"`
	Generation uint64 `json:"generation"`
	ReceiptID  string `json:"receipt_id"`
	Status     string `json:"status"`
	Code       string `json:"code,omitempty"`
	Binding    string `json:"binding,omitempty"`
	Detail     string `json:"detail,omitempty"`
}

// Summary is a one-line result: status, then code or failing binding.
func (fc FeatureCorrections) Summary() string {
	if p := fc.Active; p != nil && (fc.Code == "" || fc.Code == p.Code) {
		return p.summary()
	}
	s := fc.Status
	switch {
	case fc.Code != "":
		s += " (" + fc.Code + ")"
	case fc.Status == ReadAuditOnly:
		s += fmt.Sprintf(" (%d slot(s), none for the selected generation)", len(fc.AuditOnly))
	}
	return s
}

func (p Projection) summary() string {
	s := p.Status
	var tags []string
	if p.Generation != 0 {
		tags = append(tags, fmt.Sprintf("generation %d", p.Generation))
	}
	if p.Binding != "" {
		tags = append(tags, "binding "+p.Binding)
	}
	if p.Code != "" {
		tags = append(tags, p.Code)
	}
	if p.Reason != "" {
		tags = append(tags, p.Reason)
	}
	if len(tags) > 0 {
		s += " (" + strings.Join(tags, ", ") + ")"
	}
	return s
}

// WriteText writes the correction annotation block shared by status
// and doctor: one entry per feature, the raw manifest result, the
// active projection and every audit-only projection. It writes nothing
// for an empty readout.
func (r Readout) WriteText(w io.Writer, indent string) {
	for _, fc := range r.Features {
		fc.writeText(w, indent)
	}
}

func (fc FeatureCorrections) writeText(w io.Writer, indent string) {
	in := indent + "  "
	fmt.Fprintf(w, "%s%s: %s\n", indent, fc.Feature, fc.Summary())
	if fc.Detail != "" {
		fmt.Fprintf(w, "%s%s\n", in, fc.Detail)
	}
	if m := fc.Manifest; m != nil && m.Result != ManifestLoaded {
		fmt.Fprintf(w, "%smanifest %s: %s", in, m.Path, m.Result)
		if m.Code != "" {
			fmt.Fprintf(w, " (%s)", m.Code)
		}
		if m.Detail != "" {
			fmt.Fprintf(w, ": %s", m.Detail)
		}
		fmt.Fprintln(w)
	}
	if p := fc.Active; p != nil {
		if fc.Code != "" && fc.Code != p.Code {
			fmt.Fprintf(w, "%sactive status: %s\n", in, p.summary())
		}
		p.writeText(w, in)
	}
	for _, p := range fc.AuditOnly {
		fmt.Fprintf(w, "%saudit-only %s: %s", in, p.Path, p.summary())
		if p.Detail != "" {
			fmt.Fprintf(w, ": %s", p.Detail)
		}
		fmt.Fprintln(w)
	}
}

func (p Projection) writeRecorded(w io.Writer, in string) {
	if rec := p.Recorded; rec != nil {
		var scope []string
		for _, c := range rec.ProofScope {
			scope = append(scope, c.Name+"="+c.Result)
		}
		fmt.Fprintf(w, "%srecorded landing %s (parent %s), not rechecked; proof scope: %s\n", in, rec.Landing.Commit, rec.Landing.Parent, strings.Join(scope, ", "))
	}
}

func (p Projection) writeText(w io.Writer, in string) {
	fmt.Fprintf(w, "%sactive %s", in, p.Path)
	if p.ReceiptID != "" {
		fmt.Fprintf(w, " receipt %s", p.ReceiptID)
	}
	fmt.Fprintln(w)
	if p.Detail != "" {
		fmt.Fprintf(w, "%s%s\n", in, p.Detail)
	}
	p.writeRecorded(w, in)
	if o := p.Original; o != nil {
		fmt.Fprintf(w, "%soriginal: recipe_sha256 %s, %d dependency row(s)\n", in, orNone(o.RecipeSHA256), len(o.Dependencies))
	}
	if pr := p.Prospective; pr != nil {
		var parents []string
		for _, row := range pr.Parents {
			parents = append(parents, row.Slug)
		}
		fmt.Fprintf(w, "%sprospective: recipe %s; parents: %s\n", in, pr.Recipe.human(), orNone(strings.Join(parents, ", ")))
	}
	for _, pr := range p.ParentReceipts {
		fmt.Fprintf(w, "%sparent receipt %s generation %d %s: %s", in, pr.Feature, pr.Generation, pr.ReceiptID, pr.Status)
		if pr.Binding != "" {
			fmt.Fprintf(w, " (binding %s)", pr.Binding)
		}
		fmt.Fprintln(w)
	}
	for _, n := range p.Notes {
		fmt.Fprintf(w, "%snote: %s\n", in, n)
	}
}

// WriteDependencyViews writes the dependency display's correction views
// for one feature: historical (the receipt's original rows), prospective
// (its parents with full parent receipt IDs) and the recomputed
// dependents, each separate from the live depends_on view.
func (fc FeatureCorrections) WriteDependencyViews(w io.Writer) {
	fmt.Fprintf(w, "\nBinding correction: %s\n", fc.Summary())
	if fc.Detail != "" {
		fmt.Fprintf(w, "  %s\n", fc.Detail)
	}
	views := func(p Projection, label string) {
		fmt.Fprintf(w, "  %s %s", label, p.Path)
		if p.ReceiptID != "" {
			fmt.Fprintf(w, " receipt %s", p.ReceiptID)
		}
		fmt.Fprintf(w, ": %s\n", p.summary())
		if p.Detail != "" {
			fmt.Fprintf(w, "    %s\n", p.Detail)
		}
		p.writeRecorded(w, "    ")
		if o := p.Original; o != nil {
			fmt.Fprintf(w, "    historical (original): %d row(s)\n", len(o.Dependencies))
			for _, d := range o.Dependencies {
				fmt.Fprintf(w, "      - %s (%s) satisfied_by=%s parent_generation=%d\n", d.Slug, d.Kind, orNone(d.SatisfiedBy), d.ParentGeneration)
			}
		}
		if pr := p.Prospective; pr != nil {
			fmt.Fprintf(w, "    prospective: %d parent(s)\n", len(pr.Parents))
			for _, row := range pr.Parents {
				fmt.Fprintf(w, "      - %s (%s) satisfied_by=%s generation=%d", row.Slug, row.Kind, orNone(row.SatisfiedBy), row.Generation)
				if row.Receipt != "" {
					fmt.Fprintf(w, " receipt=%s", row.Receipt)
				}
				fmt.Fprintln(w)
			}
		}
	}
	if fc.Active != nil {
		views(*fc.Active, "active")
	}
	for _, p := range fc.AuditOnly {
		views(p, "audit-only")
	}
	if d := fc.Dependents; d != nil {
		fmt.Fprintf(w, "  recomputed dependents (diagnostic): %s", d.State)
		if d.Detail != "" {
			fmt.Fprintf(w, ": %s", d.Detail)
		}
		fmt.Fprintln(w)
		for _, e := range d.Entries {
			fmt.Fprintf(w, "    - %s (%s)\n", e.Slug, e.Classification)
		}
	}
}
