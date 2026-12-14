package receiptpub

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"slices"
)

// StateKind classifies a slot per the ADR-024 A6 crash table.
type StateKind string

// Slot states.
const (
	// StateNone: final absent, no lane entries.
	StateNone StateKind = "none"
	// StateResidue is reserved. Without a complete ownership journal,
	// prepublication residue now classifies as StateConflict.
	StateResidue StateKind = "residue"
	// StatePending: owned prepared journal, final absent. No acceptance.
	// Resume is a publication and needs explicit reconfirmation.
	StatePending StateKind = "pending"
	// StatePostFinal: the final holds the journal's exact bytes and mode
	// (either phase). Only bounded Cleanup remains.
	StatePostFinal StateKind = "post-final"
	// StatePublished: final present, no lane entries.
	StatePublished StateKind = "published"
	// StateConflict: manual intervention; see Reason. Nothing licenses
	// overwrite, rollback or cleanup.
	StateConflict StateKind = "conflict"
)

// FinalIdentity is the identity of a present final file.
type FinalIdentity struct {
	SHA256 string
	Length uint64
	Mode   fs.FileMode
	// ReceiptID is the final's self-described receipt_id, set only when
	// the final is a valid A3 envelope for the slot's kind and feature
	// whose receipt_id equals its recomputed identity.
	ReceiptID string
}

// State is Inspect's read-only classification of one slot.
type State struct {
	Kind   StateKind
	Reason Reason
	Detail string
	// Journal is the owned decoded journal (StatePending, StatePostFinal).
	Journal *Journal
	// Final is set whenever a regular final file within bounds was read.
	Final *FinalIdentity
	// StagePresent and TempPresent report owned stage and journal temp.
	StagePresent bool
	TempPresent  bool
	// LanePresent reports that the lane directory exists (it may be
	// empty after an interrupted cleanup or discard).
	LanePresent bool
	// Diagnostics are typed non-blocking observations, such as a
	// journal-free empty lane (DiagnosticEmptyLane).
	Diagnostics []Diagnostic
}

// Inspect classifies slot without writing anything. root is the
// workspace root. A conflict is a State, not an error; errors are
// usage or unexpected I/O failures.
func Inspect(root *os.Root, slot Slot) (State, error) {
	paths, err := validateSlot(slot)
	if err != nil {
		return State{}, err
	}
	s, err := inspect(root, paths)
	if err != nil {
		return State{}, err
	}
	defer s.close()
	return s.state, nil
}

// scan holds the read snapshot and the directory handles that later
// mutation steps reuse, so every mutation is relative to the proved
// directories rather than re-resolved paths.
type scan struct {
	paths  slotPaths
	pins   []directoryPin
	tpatch *os.Root
	tinfo  fs.FileInfo
	// lane/finalDir are the deepest existing directories of each
	// chain; laneHave/finalHave count existing components.
	lane      *os.Root
	laneInfo  fs.FileInfo
	laneHave  int
	finalDir  *os.Root
	finalInfo fs.FileInfo
	finalHave int
	final     *fileSnap
	journal   *fileSnap
	temp      *fileSnap
	stage     *fileSnap
	decoded   *Journal
	state     State
	// selfChecked caches selfReceiptID's result for the read final.
	selfChecked bool
	selfID      string
	selfErr     error
}

func (s *scan) laneExists() bool  { return s.lane != nil && s.laneHave == len(s.paths.laneComps) }
func (s *scan) finalExists() bool { return s.finalDir != nil && s.finalHave == len(s.paths.finalDir) }

func (s *scan) close() {
	for _, f := range []*fileSnap{s.final, s.journal, s.temp, s.stage} {
		f.close()
	}
	for _, r := range []*os.Root{s.lane, s.finalDir} {
		if r != nil && r != s.tpatch {
			_ = r.Close()
		}
	}
	if s.tpatch != nil {
		_ = s.tpatch.Close()
	}
	s.lane, s.finalDir, s.tpatch = nil, nil, nil
	closeDirectoryPins(s.pins)
	s.pins = nil
}

func (s *scan) conflict(reason Reason, format string, args ...any) {
	s.state = State{Kind: StateConflict, Reason: reason, Detail: fmt.Sprintf(format, args...), Final: s.finalIdentity()}
}

func inspect(root *os.Root, paths slotPaths) (*scan, error) {
	s := &scan{paths: paths}
	if root == nil {
		return nil, refusef(CodeUsage, "workspace root is nil")
	}
	tpatch, tinfo, err := descend(root, ".tpatch", ".tpatch")
	if errors.Is(err, fs.ErrNotExist) {
		s.state = State{Kind: StateNone}
		return s, nil
	}
	if p, ok := conflictFrom(err); ok {
		s.conflict(p.reason, "%s", p)
		return s, nil
	}
	if err != nil {
		return nil, ioError(err, "open .tpatch")
	}
	s.tpatch, s.tinfo = tpatch, tinfo
	s.pins, err = pinDirectories(root, paths)
	if err != nil {
		if p, ok := conflictFrom(err); ok {
			s.conflict(p.reason, "%s", p)
			return s, nil
		}
		s.close()
		return nil, ioError(err, "pin directory chains")
	}
	if err := s.read(); err != nil {
		if p, ok := conflictFrom(err); ok {
			s.conflict(p.reason, "%s", p)
			return s, nil
		}
		s.close()
		return nil, ioError(err, "inspect slot")
	}
	s.classify()
	return s, nil
}

func (s *scan) read() error {
	var err error
	s.lane, s.laneInfo, s.laneHave, err = walk(s.tpatch, s.tinfo, s.paths.laneComps, ".tpatch")
	if err != nil {
		return err
	}
	s.finalDir, s.finalInfo, s.finalHave, err = walk(s.tpatch, s.tinfo, s.paths.finalDir, ".tpatch")
	if err != nil {
		return err
	}
	if s.finalExists() {
		s.final, err = readRegular(s.finalDir, s.paths.finalLeaf, s.paths.FinalRel, MaxFinalBytes)
		if errors.Is(err, fs.ErrNotExist) {
			s.final, err = nil, nil
		}
		if err != nil {
			return err
		}
	}
	if !s.laneExists() {
		return nil
	}
	names, err := listDir(s.lane, 3)
	if err != nil {
		return err
	}
	slices.Sort(names)
	for _, name := range names {
		display := s.paths.LaneRel + "/" + name
		var snap *fileSnap
		var unowned Reason
		switch {
		case name == journalName:
			snap, err = readRegular(s.lane, name, display, MaxJournalBytes)
			s.journal, unowned = snap, ReasonJournalUnowned
		case name == tempName:
			snap, err = readRegular(s.lane, name, display, MaxJournalBytes)
			s.temp, unowned = snap, ReasonForeignTemp
		case isStageName(name) && s.stage == nil:
			snap, err = readRegular(s.lane, name, display, MaxFinalBytes)
			s.stage, unowned = snap, ReasonForeignStage
		default:
			return &pathError{ReasonForeignEntry, display}
		}
		if p, ok := conflictFrom(err); ok && p.reason != ReasonUnstable {
			return &pathError{unowned, display}
		}
		if err != nil {
			return err
		}
	}
	return nil
}

func (s *scan) finalIdentity() *FinalIdentity {
	if s.final == nil || s.final.oversize {
		return nil
	}
	id := &FinalIdentity{SHA256: sha256Hex(s.final.data), Length: uint64(len(s.final.data)), Mode: s.final.mode()}
	if rid, err := s.selfReceiptID(); err == nil {
		id.ReceiptID = rid
	}
	return id
}

// finalMatches reports whether the present final has exactly the
// digest, length and mode. Mode is compared only where the platform
// reports POSIX permission bits.
func (s *scan) finalMatches(sum string, length uint64, mode fs.FileMode) bool {
	id := s.finalIdentity()
	if id == nil {
		return false
	}
	return id.SHA256 == sum && id.Length == length && (!identitySupported || id.Mode == mode)
}

func (s *scan) classify() {
	s.state = State{Final: s.finalIdentity()}
	if s.final != nil && s.final.oversize {
		s.conflict(ReasonOversize, "%s exceeds %d bytes", s.paths.FinalRel, MaxFinalBytes)
		return
	}
	if s.journal != nil {
		s.classifyJournal()
	} else if s.stage != nil || s.temp != nil {
		s.classifyResidue()
	} else if s.final != nil {
		if identitySupported && s.final.id.Nlink != 1 {
			s.conflict(ReasonAliases, "final has unaccounted links")
		} else {
			s.state.Kind = StatePublished
		}
	} else {
		s.state.Kind = StateNone
	}
	if s.state.Kind != StateConflict {
		s.state.Final = s.finalIdentity()
		s.state.StagePresent = s.stage != nil
		s.state.TempPresent = s.temp != nil
		s.state.LanePresent = s.laneExists()
		s.state.Journal = s.decoded
		if s.journal == nil && s.state.LanePresent {
			// Only None or Published reach here with a lane: any lane
			// entry without a journal classifies as a conflict.
			s.state.Diagnostics = []Diagnostic{{
				Code:   DiagnosticEmptyLane,
				Path:   s.paths.LaneRel,
				Detail: "empty lane without a journal: not evidence and not pending work; left in place",
			}}
		}
	}
}

func (s *scan) classifyJournal() {
	if !identitySupported {
		s.conflict(ReasonIdentityUnavailable, "lane ownership cannot be proved on this platform")
		return
	}
	sharedTemp := s.temp != nil && s.temp.id.dir() == s.journal.id.dir()
	journalLinks := uint64(1)
	if sharedTemp {
		journalLinks = 2
	}
	laneID, _ := idOf(s.laneInfo)
	if s.journal.id.Nlink != journalLinks || s.journal.mode() != 0o600 || s.journal.id.Dev != laneID.Dev {
		s.conflict(ReasonJournalUnowned, "%s/%s has %d links", s.paths.LaneRel, journalName, s.journal.id.Nlink)
		return
	}
	if s.journal.oversize {
		s.conflict(ReasonJournalMalformed, "journal exceeds %d bytes", MaxJournalBytes)
		return
	}
	j, err := decodeJournal(s.journal.data)
	if err != nil {
		s.conflict(ReasonJournalMalformed, "%v", err)
		return
	}
	p := s.paths
	if j.Kind != p.Kind || j.Feature != p.Slug || j.Lane != p.LaneRel || j.FinalPath != p.FinalRel {
		s.conflict(ReasonJournalMismatch, "journal binds another slot")
		return
	}
	if laneID.dir() != j.LaneDir {
		s.conflict(ReasonDirectoryReplaced, "lane directory identity differs from the journal")
		return
	}
	if !s.finalExists() {
		s.conflict(ReasonDirectoryReplaced, "final directory is missing")
		return
	}
	if finalID, _ := idOf(s.finalInfo); finalID.dir() != j.FinalDir {
		s.conflict(ReasonDirectoryReplaced, "final directory identity differs from the journal")
		return
	}
	if s.stage != nil {
		st := s.stage
		allowedLinks := uint64(1)
		if s.final != nil && s.final.id.Dev == st.id.Dev && s.final.id.Ino == st.id.Ino {
			allowedLinks = 2
		}
		switch {
		case st.name != j.StageName:
			s.conflict(ReasonForeignStage, "stage %s is not the journal's %s", st.name, j.StageName)
		case st.id.Ino != j.StageIno || st.id.Dev != j.LaneDir.Dev:
			s.conflict(ReasonForeignStage, "stage inode differs from the journal")
		case st.oversize || sha256Hex(st.data) != j.FinalSHA256 || uint64(len(st.data)) != j.FinalLength || st.mode() != j.FinalMode:
			s.conflict(ReasonForeignStage, "stage bytes or mode differ from the journal")
		case st.id.Nlink != allowedLinks:
			s.conflict(ReasonForeignStage, "stage has %d links, want %d", st.id.Nlink, allowedLinks)
		case checkEnvelope(st.data, j.Kind, j.Feature, j.ReceiptID) != nil:
			s.conflict(ReasonJournalMismatch, "journal receipt ID disagrees with the stage envelope")
		}
		if s.state.Kind == StateConflict {
			return
		}
	}
	if s.temp != nil {
		expected := j.withPhase(PhaseInstalled)
		if sharedTemp {
			expected = j
		}
		encoded, err := expected.encode()
		if err != nil || j.Phase != PhasePrepared || s.temp.id.Nlink != journalLinks || s.temp.id.Dev != j.LaneDir.Dev || s.temp.mode() != 0o600 || s.temp.oversize || !bytes.Equal(s.temp.data, encoded) {
			s.conflict(ReasonForeignTemp, "journal temp is not a complete owned journal image")
			return
		}
	}
	s.decoded = &j
	if s.final == nil {
		if j.Phase == PhaseInstalled {
			s.conflict(ReasonInstalledFinalMissing, "journal acknowledged the final, which is now missing; never resurrected")
			return
		}
		s.state.Kind = StatePending
		return
	}
	if !s.finalMatches(j.FinalSHA256, j.FinalLength, j.FinalMode) {
		s.conflict(ReasonFinalDiffers, "final bytes or mode differ from the journal")
		return
	}
	if checkEnvelope(s.final.data, j.Kind, j.Feature, j.ReceiptID) != nil {
		s.conflict(ReasonJournalMismatch, "journal receipt ID disagrees with the final envelope")
		return
	}
	links := uint64(1)
	if s.stage != nil && s.stage.id.dir() == s.final.id.dir() {
		links = 2
	}
	if s.final.id.Nlink != links || s.final.id.Dev != j.FinalDir.Dev {
		s.conflict(ReasonAliases, "final has unaccounted links")
		return
	}
	s.state.Kind = StatePostFinal
}

// Without a complete journal there is no trusted ownership record.
// Even exact request bytes or a plausible name are not provenance.
func (s *scan) classifyResidue() {
	if !identitySupported {
		s.conflict(ReasonIdentityUnavailable, "lane ownership cannot be proved on this platform")
		return
	}
	if s.final != nil {
		s.conflict(ReasonResidueBesideFinal, "prepublication residue beside a present final")
		return
	}
	if s.temp != nil {
		s.conflict(ReasonForeignTemp, "prejournal temp has no ownership record")
	} else {
		s.conflict(ReasonForeignStage, "prejournal stage has no ownership record")
	}
}
