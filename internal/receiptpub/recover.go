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

// Cleanup finishes a post-final publication: the slot holds the
// journal's exact final bytes and mode (either journal phase), the
// journal and directories are proved owned, and the stage is owned or
// already removed. It completes final-file and directory sync, advances
// a prepared journal to installed, then removes the owned stage, syncs
// the lane, removes the journal, syncs the lane and removes the empty
// lane directory. A published slot whose empty lane directory remains
// only has that directory removed. Every other state refuses unchanged.
func Cleanup(root *os.Root, slot Slot, recheck Recheck) error {
	if recheck == nil {
		return refusef(CodeUsage, "recheck is required")
	}
	paths, err := validateSlot(slot)
	if err != nil {
		return err
	}
	s, err := inspect(root, paths)
	if err != nil {
		return err
	}
	defer s.close()
	emptyLane := s.state.Kind == StatePublished && s.laneExists()
	if s.state.Kind != StatePostFinal && !emptyLane {
		return stateRefusal(s.state)
	}
	if err := recheck(s.state); err != nil {
		return &Error{Code: CodeRecheckFailed, Detail: "the full recheck refused; nothing was cleaned", Err: err}
	}
	if err := qualifyPair(s.lane, s.finalDir); err != nil {
		return err
	}
	t := scanTxn(root, s, paths)
	if emptyLane {
		if err := t.removeLane(); err != nil {
			return incomplete(err, "remove the empty lane directory")
		}
		return nil
	}
	if err := t.syncFinal(); err != nil {
		return err
	}
	if err := t.advance(); err != nil {
		return err
	}
	return t.cleanup()
}

// DiscardPrepared removes proved-owned prepublication evidence while the
// final is absent: residue without a journal (temp, then stage), or a
// pending prepared publication (stage, temp, then journal, each followed
// by a lane sync), then the empty lane directory. An empty lane
// directory left beside an absent final (an interrupted discard) is
// only removed. It refuses for an installed journal, a present final,
// or anything not proved owned. It never abandons or rewrites a
// published receipt.
func DiscardPrepared(root *os.Root, slot Slot) error {
	paths, err := validateSlot(slot)
	if err != nil {
		return err
	}
	s, err := inspect(root, paths)
	if err != nil {
		return err
	}
	defer s.close()
	emptyLane := s.state.Kind == StateNone && s.laneExists()
	if s.state.Kind != StateResidue && s.state.Kind != StatePending && !emptyLane {
		return stateRefusal(s.state)
	}
	if err := qualifyPair(s.lane, s.finalDir); err != nil {
		return err
	}
	t := scanTxn(root, s, paths)
	fail := func(err error, what string) error {
		if c, ok := conflictErr(err); ok {
			c.Detail = what + ": " + c.Detail
			return c
		}
		return &Error{Code: CodeCleanupIncomplete, Detail: what + "; DiscardPrepared may be rerun", Err: err}
	}
	removeTemp := func() error {
		if !t.hasTemp {
			return nil
		}
		if err := removeOwned(t.lane, tempName, t.tempIno, paths.LaneRel+"/"+tempName); err != nil {
			return fail(err, "remove the owned journal temp")
		}
		t.hasTemp = false
		if err := syncDir(t.lane, syncTempRemoval); err != nil {
			return fail(err, "sync the lane after temp removal")
		}
		return nil
	}
	removeStage := func() error {
		if !t.hasStage {
			return nil
		}
		if err := removeOwned(t.lane, t.stageName, t.stageIno, paths.LaneRel+"/"+t.stageName); err != nil {
			return fail(err, "remove the owned stage")
		}
		t.hasStage = false
		if err := boundary(boundaryStageRemoved); err != nil {
			return fail(err, "stopped after stage removal")
		}
		if err := syncDir(t.lane, syncStageRemoval); err != nil {
			return fail(err, "sync the lane after stage removal")
		}
		if err := boundary(boundaryStageRemovalSynced); err != nil {
			return fail(err, "stopped after stage removal sync")
		}
		return nil
	}
	switch {
	case emptyLane:
	case s.state.Kind == StateResidue:
		if err := removeTemp(); err != nil {
			return err
		}
		if err := removeStage(); err != nil {
			return err
		}
	default:
		if err := removeStage(); err != nil {
			return err
		}
		if err := removeTemp(); err != nil {
			return err
		}
		if _, err := t.finalDir.Lstat(paths.finalLeaf); !errors.Is(err, fs.ErrNotExist) {
			return &Error{Code: CodeConflict, Reason: ReasonFinalDiffers, Detail: "the final is no longer absent; the pending journal is preserved", Err: err}
		}
		if err := removeOwned(t.lane, journalName, t.journalNo, paths.LaneRel+"/"+journalName); err != nil {
			return fail(err, "remove the pending journal")
		}
		if err := boundary(boundaryJournalRemoved); err != nil {
			return fail(err, "stopped after journal removal")
		}
		if err := syncDir(t.lane, syncJournalRemoval); err != nil {
			return fail(err, "sync the lane after journal removal")
		}
		if err := boundary(boundaryJournalRemovalSynced); err != nil {
			return fail(err, "stopped after journal removal sync")
		}
	}
	if err := t.removeLane(); err != nil {
		return fail(err, "remove the empty lane directory")
	}
	return nil
}
