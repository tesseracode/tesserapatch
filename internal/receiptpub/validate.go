package receiptpub

import (
	"bytes"
	"io/fs"
	"os"
	"path"
)

// DiagnosticCode names a non-blocking observation about a slot.
type DiagnosticCode string

// Diagnostic codes.
const (
	// DiagnosticEmptyLane: the lane directory exists, is empty and no
	// journal records it. It is neither evidence nor pending work
	// (OL-D110) and is left in place: only a transaction that pinned
	// that lane identity may remove it.
	DiagnosticEmptyLane DiagnosticCode = "empty-lane"
)

// Diagnostic is a typed, non-blocking observation.
type Diagnostic struct {
	Code   DiagnosticCode
	Path   string
	Detail string
}

// CleanupOutcome distinguishes what a successful Cleanup did.
type CleanupOutcome string

// Cleanup outcomes.
const (
	// CleanupEvidenceRemoved: a journal-backed post-final cleanup synced
	// the final, advanced the journal and removed the owned evidence.
	CleanupEvidenceRemoved CleanupOutcome = "evidence-removed"
	// CleanupSyncOnly: the slot was journal-free; the validated final's
	// existing pinned directory chain was fsynced and nothing was
	// created, removed, renamed or chmodded. It acknowledges no
	// transaction and is not an A5 acceptance.
	CleanupSyncOnly CleanupOutcome = "sync-only"
)

// CleanupResult describes a successful Cleanup.
type CleanupResult struct {
	Outcome     CleanupOutcome
	Diagnostics []Diagnostic
}

// Expect is what a consumer requires of a final before using it.
type Expect struct {
	// ReceiptID, when set, must equal the final's self-described and
	// recomputed receipt ID. A consumer that holds an expected ID (a
	// reviewed plan, a pointer, an index) must pass it.
	ReceiptID string
	// Mode is the required final permission mode; it must be valid.
	Mode fs.FileMode
}

// ValidatedFinal is a final that passed ValidateFinal.
type ValidatedFinal struct {
	ReceiptID   string
	Final       []byte
	Identity    FinalIdentity
	Diagnostics []Diagnostic
}

// ValidateFinal is the consumer entry point (OL-D110): it fully
// validates the published final of slot before a consumer (C2b rerun,
// C3 readers) uses it, and writes nothing. It accepts only a
// StatePublished or proved-owned StatePostFinal slot whose final is a
// regular file with no unaccounted links, mode equal to want.Mode, and a
// canonical A3 envelope for the slot's kind and feature whose
// receipt_id equals its recomputed identity and, when set,
// want.ReceiptID. Every other state refuses with Publish's state codes.
// A journal-free empty lane does not refuse; it is reported as
// DiagnosticEmptyLane. Validation is detection, not prevention: a
// noncooperating writer can still change the slot afterwards, so callers
// validate under their holds immediately before use and use only the
// returned bytes.
func ValidateFinal(root *os.Root, slot Slot, want Expect) (ValidatedFinal, error) {
	paths, err := validateSlot(slot)
	if err != nil {
		return ValidatedFinal{}, err
	}
	if !validMode(want.Mode) {
		return ValidatedFinal{}, refusef(CodeUsage, "expected mode %v is not a valid receipt mode", want.Mode)
	}
	s, err := inspect(root, paths)
	if err != nil {
		return ValidatedFinal{}, err
	}
	defer s.close()
	var id string
	if s.state.Kind == StatePostFinal {
		id, err = s.selfReceiptID()
	} else {
		id, err = s.validatePublished()
	}
	if err != nil {
		return ValidatedFinal{}, err
	}
	if want.ReceiptID != "" && id != want.ReceiptID {
		return ValidatedFinal{}, &Error{Code: CodeConflict, Reason: ReasonFinalDiffers, Detail: "the final's receipt ID is not the expected " + want.ReceiptID}
	}
	if s.final.mode() != want.Mode {
		return ValidatedFinal{}, &Error{Code: CodeConflict, Reason: ReasonFinalDiffers, Detail: "the final's mode is not the expected mode"}
	}
	t := scanTxn(root, s, paths)
	t.laneRemoved = !s.laneExists()
	if err := t.check(); err != nil {
		return ValidatedFinal{}, err
	}
	return ValidatedFinal{
		ReceiptID:   id,
		Final:       bytes.Clone(s.final.data),
		Identity:    *s.finalIdentity(),
		Diagnostics: s.state.Diagnostics,
	}, nil
}

// validatePublished requires a journal-free published final that is a
// self-consistent receipt for the slot, and returns its receipt ID.
func (s *scan) validatePublished() (string, error) {
	if s.state.Kind != StatePublished {
		return "", stateRefusal(s.state)
	}
	if !identitySupported {
		return "", &Error{Code: CodeConflict, Reason: ReasonIdentityUnavailable, Detail: "final link count cannot be proved on this platform"}
	}
	if s.final.id.Nlink != 1 {
		return "", &Error{Code: CodeConflict, Reason: ReasonAliases, Detail: "final has unaccounted links"}
	}
	if !validMode(s.final.mode()) {
		return "", &Error{Code: CodeConflict, Reason: ReasonFinalDiffers, Detail: "the final's mode is not a valid receipt mode"}
	}
	return s.selfReceiptID()
}

// selfReceiptID validates the read final as an envelope for the slot's
// kind and feature and returns its recomputed receipt ID.
func (s *scan) selfReceiptID() (string, error) {
	if s.final == nil || s.final.oversize {
		return "", refusef(CodeEnvelopeInvalid, "no final within bounds was read")
	}
	if !s.selfChecked {
		s.selfID, s.selfErr = envelopeReceiptID(s.final.data, s.paths.Kind, s.paths.Slug)
		s.selfChecked = true
	}
	return s.selfID, s.selfErr
}

// cleanupSyncOnly is Cleanup for a journal-free slot (OL-D110 R1). It
// validates the final, runs the caller's recheck, proves the pinned
// chains and the final unchanged, then fsyncs every existing pinned
// directory and the workspace root, and proves them unchanged again. It
// creates, removes, renames and chmods nothing, and leaves an empty
// lane in place, reporting it as a diagnostic.
func cleanupSyncOnly(root *os.Root, s *scan, recheck Recheck) (CleanupResult, error) {
	if _, err := s.validatePublished(); err != nil {
		return CleanupResult{}, err
	}
	if err := recheck(s.state); err != nil {
		return CleanupResult{}, &Error{Code: CodeRecheckFailed, Detail: "the full recheck refused; nothing was synchronized", Err: err}
	}
	if err := qualifyPair(s.lane, s.finalDir); err != nil {
		return CleanupResult{}, err
	}
	t := scanTxn(root, s, s.paths)
	t.laneRemoved = !s.laneExists()
	if err := t.check(); err != nil {
		return CleanupResult{}, err
	}
	incomplete := func(rel string, err error) error {
		return &Error{Code: CodeCleanupIncomplete, FinalInstalled: true, Detail: "sync-only cleanup could not synchronize " + rel + "; nothing was changed; rerun Cleanup", Err: err}
	}
	laneParent, finalDir := path.Dir(s.paths.LaneRel), path.Dir(s.paths.FinalRel)
	seen := map[string]bool{}
	for _, pin := range s.pins {
		if seen[pin.rel] {
			continue
		}
		seen[pin.rel] = true
		label := syncNewDir
		switch pin.rel {
		case s.paths.LaneRel:
			label = syncJournalRemoval
		case laneParent:
			label = syncLaneParent
		case finalDir:
			label = syncFinalDir
		}
		if err := syncDir(pin.held, label); err != nil {
			return CleanupResult{}, incomplete(pin.rel, err)
		}
	}
	if err := syncDir(root, syncNewDirParent); err != nil {
		return CleanupResult{}, incomplete("the workspace root", err)
	}
	if err := t.check(); err != nil {
		return CleanupResult{}, err
	}
	return CleanupResult{Outcome: CleanupSyncOnly, Diagnostics: s.state.Diagnostics}, nil
}
