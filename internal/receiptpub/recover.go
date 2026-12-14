package receiptpub

import (
	"errors"
	"io/fs"
	"os"
)

// Recheck is the caller's fresh full A5 recheck of the P-owned bindings
// and proof for the inspected slot, run under the caller's holds before
// Cleanup writes anything. Diagnostics unrelated to P-owned inputs must
// not fail it (ADR-024 A6).
type Recheck func(State) error

// Cleanup finishes a publication after the final was installed.
//
// StatePostFinal (journal-backed, CleanupEvidenceRemoved): the slot holds
// the journal's exact final bytes and mode (either journal phase), the
// journal and directories are proved owned, and the stage is owned or
// already removed. It completes final-file and directory sync, advances
// a prepared journal to installed, then removes the owned stage, syncs
// the lane, removes the journal, syncs the lane and removes the empty
// lane directory.
//
// StatePublished (journal-free, CleanupSyncOnly, OL-D110): the final must
// pass ValidateFinal's slot checks and the caller's recheck. Cleanup then
// fsyncs only the existing pinned directories and the workspace root;
// it creates, removes, renames and chmods nothing. This closes the
// journal-free tail Publish reports as CodeCleanupIncomplete. An empty
// lane without a journal has no provenance: it is left in place and
// reported as DiagnosticEmptyLane. A sync-only Cleanup acknowledges no
// transaction and is not an A5 acceptance; the recheck must bind the
// final to the caller's reviewed plan (State.Final.ReceiptID, SHA256 and
// Mode), since a self-consistent foreign final passes slot validation.
//
// A missing final with no journal refuses (CodeNotApplicable, or a
// ReasonUnownedLane conflict if an empty lane exists); an invalid final
// and every other state refuse before the recheck runs.
func Cleanup(root *os.Root, slot Slot, recheck Recheck) (CleanupResult, error) {
	if recheck == nil {
		return CleanupResult{}, refusef(CodeUsage, "recheck is required")
	}
	paths, err := validateSlot(slot)
	if err != nil {
		return CleanupResult{}, err
	}
	s, err := inspect(root, paths)
	if err != nil {
		return CleanupResult{}, err
	}
	defer s.close()
	if s.state.Kind == StatePublished {
		return cleanupSyncOnly(root, s, recheck)
	}
	if s.state.Kind == StateNone && s.laneExists() {
		return CleanupResult{}, &Error{Code: CodeConflict, Reason: ReasonUnownedLane, Detail: "empty lane has no recovery provenance and no final; preserved"}
	}
	if s.state.Kind != StatePostFinal {
		return CleanupResult{}, stateRefusal(s.state)
	}
	if _, err := s.decoded.withPhase(PhaseInstalled).encode(); err != nil {
		return CleanupResult{}, err
	}
	if err := recheck(s.state); err != nil {
		return CleanupResult{}, &Error{Code: CodeRecheckFailed, Detail: "the full recheck refused; nothing was cleaned", Err: err}
	}
	if err := qualifyPair(s.lane, s.finalDir); err != nil {
		return CleanupResult{}, err
	}
	t := scanTxn(root, s, paths)
	defer t.close()
	if err := t.syncReachability(); err != nil {
		return CleanupResult{}, uncertain(err, "restore ancestor durability")
	}
	if err := t.syncFinal(); err != nil {
		return CleanupResult{}, err
	}
	if err := t.advance(); err != nil {
		return CleanupResult{}, err
	}
	if err := t.cleanup(); err != nil {
		return CleanupResult{}, err
	}
	return CleanupResult{Outcome: CleanupEvidenceRemoved}, nil
}

// DiscardPrepared removes proved-owned prepublication evidence while the
// final is absent and a complete prepared journal matches req exactly.
// The caller derives req from the explicitly reviewed plan, never just
// a slot shared across generations. Stage, temp and journal are removed
// in order, each with the necessary lane barrier. Prejournal residue,
// partial temps and empty lanes are ambiguous and are preserved.
func DiscardPrepared(root *os.Root, req Request) error {
	return discardPrepared(root, req, nil)
}

// discardPrepared binds an optional caller expectation to the same held
// scan that performs the removal.
func discardPrepared(root *os.Root, req Request, expect func(*scan) error) error {
	v, err := validateRequest(req)
	if err != nil {
		return err
	}
	paths := v.paths
	s, err := inspect(root, paths)
	if err != nil {
		return err
	}
	defer s.close()
	if (s.state.Kind == StateNone || s.state.Kind == StatePublished) && s.laneExists() {
		return &Error{Code: CodeConflict, Reason: ReasonUnownedLane, Detail: "empty lane has no recovery provenance; preserved"}
	}
	if s.state.Kind != StatePending {
		return stateRefusal(s.state)
	}
	if !s.decoded.matchesRequest(v) {
		return refusef(CodeJournalMismatch, "discard request differs from the reviewed pending journal")
	}
	if expect != nil {
		if err := expect(s); err != nil {
			return err
		}
	}
	if err := qualifyPair(s.lane, s.finalDir); err != nil {
		return err
	}
	t := scanTxn(root, s, paths)
	defer t.close()
	fail := func(err error, what string) error {
		if c, ok := conflictErr(err); ok {
			c.Detail = what + ": " + c.Detail
			return c
		}
		return &Error{Code: CodeCleanupIncomplete, Detail: what + "; DiscardPrepared may be rerun", Err: err}
	}
	if err := t.syncReachability(); err != nil {
		return fail(err, "restore ancestor durability")
	}
	check := func() error {
		if err := t.check(); err != nil {
			return err
		}
		if _, err := t.finalDir.Lstat(paths.finalLeaf); !errors.Is(err, fs.ErrNotExist) {
			return &Error{Code: CodeConflict, Reason: ReasonFinalDiffers, Detail: "the final is no longer absent; pending evidence is preserved", Err: err}
		}
		return nil
	}
	removeTemp := func() error {
		if !t.hasTemp {
			return nil
		}
		if err := check(); err != nil {
			return err
		}
		if err := removeOwned(t.lane, t.tempSnap, t.journalLinks(), paths.LaneRel+"/"+tempName); err != nil {
			return fail(err, "remove the owned journal temp")
		}
		t.hasTemp, t.tempSnap = false, nil
		if err := syncDir(t.lane, syncTempRemoval); err != nil {
			return fail(err, "sync the lane after temp removal")
		}
		return nil
	}
	removeStage := func() error {
		if err := check(); err != nil {
			return err
		}
		if t.hasStage {
			if err := removeOwned(t.lane, t.stageSnap, 1, paths.LaneRel+"/"+t.stageName); err != nil {
				return fail(err, "remove the owned stage")
			}
			t.hasStage = false
			if err := boundary(boundaryStageRemoved); err != nil {
				return fail(err, "stopped after stage removal")
			}
		}
		if err := syncDir(t.lane, syncStageRemoval); err != nil {
			return fail(err, "sync the lane after stage removal")
		}
		if err := t.after(boundaryStageRemovalSynced); err != nil {
			return fail(err, "stopped after stage removal sync")
		}
		return nil
	}
	if err := removeStage(); err != nil {
		return err
	}
	if err := removeTemp(); err != nil {
		return err
	}
	if err := check(); err != nil {
		return err
	}
	if err := removeOwned(t.lane, t.journalSnap, 1, paths.LaneRel+"/"+journalName); err != nil {
		return fail(err, "remove the pending journal")
	}
	t.journalSnap = nil
	if err := boundary(boundaryJournalRemoved); err != nil {
		return fail(err, "stopped after journal removal")
	}
	if err := syncDir(t.lane, syncJournalRemoval); err != nil {
		return fail(err, "sync the lane after journal removal")
	}
	if err := t.after(boundaryJournalRemovalSynced); err != nil {
		return fail(err, "stopped after journal removal sync")
	}
	if err := t.removeLane(); err != nil {
		return fail(err, "remove the empty lane directory")
	}
	return nil
}
