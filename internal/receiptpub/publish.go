package receiptpub

import (
	"bytes"
	"errors"
	"io/fs"
	"os"
	"strings"
	"syscall"
)

// Outcome is a successful publication's result.
type Outcome string

// Outcomes.
const (
	// OutcomeInstalled: this call linked the final file.
	OutcomeInstalled Outcome = "installed"
	// OutcomeIdenticalExisting: a competing publisher installed the
	// exact bytes and mode first; this call finished its own cleanup.
	OutcomeIdenticalExisting Outcome = "identical-existing"
	// OutcomeNoOp is a checked equality result; revalidate was not called.
	// It does not acknowledge durability or A5 acceptance. It writes
	// nothing: every attribute except kernel access time is unchanged
	// (OL-D110). A journal-free empty lane is reported in Diagnostics.
	OutcomeNoOp Outcome = "no-op"
)

// Result describes a successful Publish or Resume.
type Result struct {
	Outcome   Outcome
	ReceiptID string
	FinalRel  string
	SHA256    string
	// Diagnostics are typed non-blocking observations (OutcomeNoOp).
	Diagnostics []Diagnostic
}

func (v validated) result(o Outcome) Result {
	return Result{Outcome: o, ReceiptID: v.req.ReceiptID, FinalRel: v.req.FinalRel, SHA256: v.sum}
}

// Check names when the caller's revalidation runs.
type Check string

// Revalidation points.
const (
	// CheckBeforeInstall runs after the prepared journal is durable and
	// before the no-replace link: approval and reviewed inputs must still
	// hold. A refusal leaves the publication pending.
	CheckBeforeInstall Check = "before-install"
	// CheckAfterInstall runs after the installed bytes were rechecked
	// and before final sync: the inputs must still hold. A refusal leaves
	// the visible final and its prepared journal as evidence (A6
	// conflict row); nothing is rolled back.
	CheckAfterInstall Check = "after-install"
)

// Revalidate is the caller's revalidation, run under the caller's holds.
type Revalidate func(Check) error

func stateRefusal(st State) error {
	switch st.Kind {
	case StatePending:
		return refusef(CodePending, "a prepared publication is pending with the final absent; Resume after explicit reconfirmation, or DiscardPrepared")
	case StateResidue:
		return refusef(CodeResidue, "prepublication residue has no cleanup authority")
	case StatePostFinal:
		return refusef(CodeCleanupRequired, "the final is installed and its journal remains; run Cleanup")
	case StateConflict:
		return &Error{Code: CodeConflict, Reason: st.Reason, Detail: st.Detail}
	}
	return refusef(CodeNotApplicable, "the slot is %s", st.Kind)
}

// Publish installs req.Final at req.FinalRel exactly once. The caller
// must hold the locks listed in the package documentation for the whole
// call. An already-published identical slot returns an equality no-op;
// every other existing state refuses with its code. Publication refuses
// before creating anything unless the lane and final directories are on
// one qualified filesystem.
func Publish(root *os.Root, req Request, revalidate Revalidate) (Result, error) {
	if revalidate == nil {
		return Result{}, refusef(CodeUsage, "revalidate is required")
	}
	v, err := validateRequest(req)
	if err != nil {
		return Result{}, err
	}
	s, err := inspect(root, v.paths)
	if err != nil {
		return Result{}, err
	}
	defer s.close()
	switch s.state.Kind {
	case StateNone:
	case StatePublished:
		if s.finalMatches(v.sum, uint64(len(v.req.Final)), v.req.FinalMode) && bytes.Equal(s.final.data, v.req.Final) {
			t := scanTxn(root, s, v.paths)
			// This is equality only, not a durability or A5 acceptance
			// proof. A journal-free empty lane is reported, not removed.
			t.laneRemoved = !s.laneExists()
			if err := t.check(); err != nil {
				return Result{}, err
			}
			res := v.result(OutcomeNoOp)
			res.Diagnostics = s.state.Diagnostics
			return res, nil
		}
		return Result{}, &Error{Code: CodeConflict, Reason: ReasonFinalDiffers, Detail: "a different final already occupies " + v.req.FinalRel}
	default:
		return Result{}, stateRefusal(s.state)
	}
	t := &txn{root: root, s: s, paths: v.paths, v: v, stageName: v.stage}
	defer t.close()
	if err := t.prepare(); err != nil {
		return Result{}, err
	}
	return t.install(revalidate)
}

// Resume re-runs the install path for a pending publication (prepared
// journal, final absent). It is a publication: call it only after the
// operator explicitly reconfirmed it. req must equal the journaled
// request exactly; any difference refuses.
func Resume(root *os.Root, req Request, revalidate Revalidate) (Result, error) {
	if revalidate == nil {
		return Result{}, refusef(CodeUsage, "revalidate is required")
	}
	v, err := validateRequest(req)
	if err != nil {
		return Result{}, err
	}
	s, err := inspect(root, v.paths)
	if err != nil {
		return Result{}, err
	}
	defer s.close()
	if s.state.Kind != StatePending {
		return Result{}, stateRefusal(s.state)
	}
	j := s.decoded
	if !j.matchesRequest(v) {
		return Result{}, refusef(CodeJournalMismatch, "the request differs from the pending journal")
	}
	if s.stage == nil {
		return Result{}, refusef(CodeNotApplicable, "the pending journal's owned stage is missing; DiscardPrepared, then publish again")
	}
	if err := qualifyPair(s.lane, s.finalDir); err != nil {
		return Result{}, err
	}
	t := scanTxn(root, s, v.paths)
	defer t.close()
	t.v = v
	if err := t.restorePrepared(); err != nil {
		if c, ok := conflictErr(err); ok {
			c.Detail = "restore prepared durability: " + c.Detail
			return Result{}, c
		}
		if _, ok := ConflictOf(err); ok {
			return Result{}, err
		}
		return Result{}, ioError(err, "restore prepared durability")
	}
	return t.install(revalidate)
}

// txn carries one mutating operation's proved directory handles.
type txn struct {
	root        *os.Root
	s           *scan
	paths       slotPaths
	v           validated
	lane        *os.Root
	laneInfo    fs.FileInfo
	finalDir    *os.Root
	finalInfo   fs.FileInfo
	opened      []*os.Root
	stageName   string
	stageIno    uint64
	hasStage    bool
	hasTemp     bool
	phase       Phase
	stageSnap   *fileSnap
	tempSnap    *fileSnap
	journalSnap *fileSnap
	finalSnap   *fileSnap
	files       []*fileSnap
	laneRemoved bool
	pins        []directoryPin
}

// scanTxn builds a txn over an inspected slot whose lane and final
// directories exist and whose journal state was proved owned.
func scanTxn(root *os.Root, s *scan, p slotPaths) *txn {
	t := &txn{root: root, s: s, paths: p, lane: s.lane, laneInfo: s.laneInfo, finalDir: s.finalDir, finalInfo: s.finalInfo}
	t.stageSnap, t.tempSnap, t.journalSnap, t.finalSnap = s.stage, s.temp, s.journal, s.final
	if s.decoded != nil {
		t.stageName, t.phase, t.stageIno = s.decoded.StageName, s.decoded.Phase, s.decoded.StageIno
	}
	if s.stage != nil {
		t.stageName, t.stageIno, t.hasStage = s.stage.name, s.stage.id.Ino, true
	}
	if s.temp != nil {
		t.hasTemp = true
	}
	return t
}

func (t *txn) close() {
	closeDirectoryPins(t.pins)
	t.pins = nil
	for _, f := range t.files {
		f.close()
	}
	t.files = nil
	for _, r := range t.opened {
		_ = r.Close()
	}
	t.opened = nil
}

func conflictErr(err error) (*Error, bool) {
	if p, ok := conflictFrom(err); ok {
		return &Error{Code: CodeConflict, Reason: p.reason, Detail: p.Error()}, true
	}
	return nil, false
}

// ensure returns the chain's leaf, creating the missing tail.
func (t *txn) ensure(have *os.Root, haveInfo fs.FileInfo, comps []string, n int, mode fs.FileMode) (*os.Root, fs.FileInfo, error) {
	if n == len(comps) {
		return have, haveInfo, nil
	}
	display := strings.Join(append([]string{".tpatch"}, comps[:n]...), "/")
	leaf, info, err := mkdirChain(have, comps[n:], mode, display)
	if err != nil {
		if c, ok := conflictErr(err); ok {
			return nil, nil, c
		}
		return nil, nil, ioError(err, "create %s", display)
	}
	t.opened = append(t.opened, leaf)
	return leaf, info, nil
}

// prepare qualifies, creates the directories, and durably writes the
// owned stage and the prepared journal.
func (t *txn) prepare() error {
	s, p := t.s, t.paths
	if s.tpatch == nil || s.finalHave < 2 {
		return refusef(CodeFeatureMissing, "feature %q has no .tpatch/features/%s directory", p.Slug, p.Slug)
	}
	if err := qualifyPair(s.lane, s.finalDir); err != nil {
		return err
	}
	var err error
	if t.lane, t.laneInfo, err = t.ensure(s.lane, s.laneInfo, p.laneComps, s.laneHave, 0o700); err != nil {
		return err
	}
	if t.finalDir, t.finalInfo, err = t.ensure(s.finalDir, s.finalInfo, p.finalDir, s.finalHave, 0o755); err != nil {
		return err
	}
	if err := qualifyPair(t.lane, t.finalDir); err != nil {
		return err
	}
	t.pins, err = pinDirectories(t.root, p)
	if err != nil {
		return drift(err)
	}
	if err := t.syncReachability(); err != nil {
		return ioError(err, "sync publication ancestors")
	}
	laneID, ok1 := idOf(t.laneInfo)
	finalID, ok2 := idOf(t.finalInfo)
	if !ok1 || !ok2 {
		return &Error{Code: CodeConflict, Reason: ReasonIdentityUnavailable, Detail: "directory identity is unavailable"}
	}
	if err := t.writeStage(); err != nil {
		return err
	}
	j := t.v.journal(PhasePrepared, laneID.dir(), finalID.dir(), t.stageIno)
	if err := t.writeJournal(j); err != nil {
		return ioError(err, "write the prepared journal")
	}
	return nil
}

func (t *txn) writeStage() error {
	f, err := t.lane.OpenFile(t.stageName, os.O_RDWR|os.O_CREATE|os.O_EXCL, 0o600)
	if errors.Is(err, fs.ErrExist) {
		return &Error{Code: CodeConflict, Reason: ReasonForeignStage, Detail: "the stage appeared concurrently", Err: err}
	}
	if err != nil {
		return ioError(err, "create the owned stage")
	}
	werr := func() error {
		if err := boundary(boundaryStageCreated); err != nil {
			return err
		}
		if err := f.Chmod(t.v.req.FinalMode); err != nil {
			return err
		}
		if _, err := f.Write(t.v.req.Final); err != nil {
			return err
		}
		if err := boundary(boundaryStageWritten); err != nil {
			return err
		}
		if err := syncFile(f, syncStage); err != nil {
			return err
		}
		info, err := f.Stat()
		if err != nil {
			return err
		}
		id, ok := idOf(info)
		if !ok {
			return errors.New("stage identity unavailable")
		}
		t.stageIno, t.hasStage = id.Ino, true
		t.stageSnap, err = snapshotFile(f, t.stageName, info, MaxFinalBytes)
		if err != nil {
			return err
		}
		t.files = append(t.files, t.stageSnap)
		if !t.snapMatches(t.stageSnap) {
			return drift(&pathError{ReasonForeignStage, t.stageName})
		}
		return boundary(boundaryStageSynced)
	}()
	if t.stageSnap == nil {
		_ = f.Close()
	}
	if werr != nil {
		return ioError(werr, "write the owned stage")
	}
	return nil
}

// Initial installation is no-replace; phase updates replace only the
// pinned old image under the caller's compatible holds.
func (t *txn) writeJournal(j Journal) error {
	enc, err := j.encode()
	if err != nil {
		return err
	}
	tempSync, dirSync := syncPreparedTemp, syncPreparedDir
	bTemp, bRenamed, bDir := boundaryPreparedTempSynced, boundaryPreparedRenamed, boundaryPreparedDirSynced
	if j.Phase == PhaseInstalled {
		tempSync, dirSync = syncInstalledTemp, syncInstalledDir
		bTemp, bRenamed, bDir = boundaryInstalledTempSynced, boundaryInstalledRenamed, boundaryInstalledDirSynced
	}
	if err := t.check(); err != nil {
		return err
	}
	f, err := t.lane.OpenFile(tempName, os.O_RDWR|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return err
	}
	werr := f.Chmod(0o600)
	if werr == nil {
		_, werr = f.Write(enc)
	}
	if werr == nil {
		werr = syncFile(f, tempSync)
	}
	if werr == nil {
		var info fs.FileInfo
		if info, werr = f.Stat(); werr == nil {
			t.tempSnap, werr = snapshotFile(f, tempName, info, MaxJournalBytes)
			if werr == nil {
				t.files = append(t.files, t.tempSnap)
				t.hasTemp = true
				if !bytes.Equal(t.tempSnap.data, enc) || t.tempSnap.mode() != 0o600 || t.tempSnap.id.Nlink != 1 {
					werr = &pathError{ReasonForeignTemp, tempName}
				}
			}
		}
	}
	if t.tempSnap == nil {
		_ = f.Close()
	}
	if werr != nil {
		return werr
	}
	if err := boundary(bTemp); err != nil {
		return err
	}
	if renameFault != nil {
		if err := renameFault(string(j.Phase)); err != nil {
			return err
		}
	}
	if err := t.check(); err != nil {
		return err
	}
	if j.Phase == PhasePrepared {
		if t.journalSnap != nil {
			return drift(&pathError{ReasonJournalUnowned, journalName})
		}
		if err := t.lane.Link(tempName, journalName); err != nil {
			return err
		}
		snap, err := readRegular(t.lane, journalName, journalName, MaxJournalBytes)
		if err != nil {
			return err
		}
		t.files = append(t.files, snap)
		t.journalSnap = snap
		if snap.id.dir() != t.tempSnap.id.dir() || !bytes.Equal(snap.data, enc) {
			return drift(&pathError{ReasonJournalUnowned, journalName})
		}
		if err := t.after(boundaryPreparedLinked); err != nil {
			return err
		}
		if err := removeOwned(t.lane, t.tempSnap, 2, tempName); err != nil {
			return err
		}
	} else {
		if t.journalSnap == nil || t.phase != PhasePrepared {
			return refusef(CodeConflict, "phase update lacks prepared evidence")
		}
		old, err := decodeJournal(t.journalSnap.data)
		if err != nil {
			return err
		}
		want, err := old.withPhase(PhaseInstalled).encode()
		if err != nil {
			return err
		}
		if !bytes.Equal(want, enc) {
			return refusef(CodeConflict, "phase update changes journal identity")
		}
		if err := t.lane.Rename(tempName, journalName); err != nil {
			return err
		}
		t.journalSnap = t.tempSnap
		t.journalSnap.name = journalName
	}
	t.hasTemp, t.tempSnap = false, nil
	t.phase = j.Phase
	if err := boundary(bRenamed); err != nil {
		return err
	}
	if err := syncDir(t.lane, dirSync); err != nil {
		return err
	}
	return t.after(bDir)
}

// reprove re-walks both chains from the held .tpatch handle and requires
// the same directories and the owned stage before the link.
func (t *txn) reprove() error {
	if err := t.checkDirs(); err != nil {
		return drift(err)
	}
	st, err := t.lane.Lstat(t.stageName)
	id, ok := idOf(st)
	if err != nil || !st.Mode().IsRegular() || !ok || id.Ino != t.stageIno || id.Nlink != 1 {
		return &Error{Code: CodeConflict, Reason: ReasonForeignStage, Detail: "the owned stage changed since it was proved"}
	}
	if !t.snapMatches(t.stageSnap) {
		return drift(&pathError{ReasonForeignStage, t.stageName})
	}
	return t.check()
}

func (t *txn) snapMatches(snap *fileSnap) bool {
	if snap == nil || snap.oversize {
		return false
	}
	return string(snap.data) == string(t.v.req.Final) && (!identitySupported || snap.mode() == t.v.req.FinalMode)
}

// conflictAdvice replaces retry advice when the wrapped cause is a conflict.
func conflictAdvice(err error) (string, bool) {
	if r, ok := ConflictOf(err); ok {
		return "; a conflict (" + string(r) + ") was detected: evidence is preserved and later operations refuse; Inspect before any rerun", true
	}
	return "", false
}

func uncertain(err error, what string) error {
	if advice, ok := conflictAdvice(err); ok {
		return &Error{Code: CodeUncertainDurability, FinalInstalled: true, Detail: what + "; the final is visible but its durability is not acknowledged (never rolled back)" + advice, Err: err}
	}
	return &Error{Code: CodeUncertainDurability, FinalInstalled: true, Detail: what + "; the final is visible but its durability is not acknowledged (never rolled back)", Err: err}
}

func incomplete(err error, what string) error {
	if advice, ok := conflictAdvice(err); ok {
		return &Error{Code: CodeCleanupIncomplete, FinalInstalled: true, Detail: what + "; the checked final was synchronized" + advice, Err: err}
	}
	return &Error{Code: CodeCleanupIncomplete, FinalInstalled: true, Detail: what + "; the checked final was synchronized; rerun Cleanup (journal-backed while the journal remains, sync-only once it is gone)", Err: err}
}

func (t *txn) link() error {
	if linkFault != nil {
		if err := linkFault(); err != nil {
			return err
		}
	}
	return t.s.tpatch.Link(t.paths.laneLink(t.stageName), t.paths.finalLink())
}

// install runs the A6 install path from a durable prepared journal.
func (t *txn) install(revalidate Revalidate) (Result, error) {
	p := t.paths
	if err := revalidate(CheckBeforeInstall); err != nil {
		return Result{}, &Error{Code: CodeRevalidationFailed, Detail: "revalidation refused before install; the publication is pending", Err: err}
	}
	if err := boundary(boundaryRevalidated); err != nil {
		return Result{}, ioError(err, "stopped after revalidation")
	}
	if err := t.reprove(); err != nil {
		return Result{}, err
	}
	outcome := OutcomeInstalled
	if err := t.link(); err != nil {
		switch {
		case errors.Is(err, fs.ErrExist):
			snap, rerr := readRegular(t.finalDir, p.finalLeaf, p.FinalRel, MaxFinalBytes)
			if snap != nil {
				t.files = append(t.files, snap)
			}
			if errors.Is(rerr, fs.ErrNotExist) {
				return Result{}, &Error{Code: CodeLinkFailed, Detail: "link reported an existing final that is absent; the publication is pending", Err: err}
			}
			if c, ok := conflictErr(rerr); ok {
				return Result{}, c
			}
			if rerr != nil {
				return Result{}, ioError(rerr, "read the existing final")
			}
			if !t.snapMatches(snap) {
				return Result{}, &Error{Code: CodeConflict, Reason: ReasonFinalDiffers, Detail: "a different final won the slot; this publication's lane is preserved as evidence", Err: err}
			}
			if snap.id.Nlink != 1 {
				return Result{}, &Error{Code: CodeConflict, Reason: ReasonAliases, Detail: "the competing final has an unaccounted alias; retry only after its publisher finishes"}
			}
			t.finalSnap = snap
			outcome = OutcomeIdenticalExisting
		case errors.Is(err, syscall.EXDEV):
			return Result{}, &Error{Code: CodeCrossDevice, Detail: "the no-replace link crossed devices; the publication is pending", Err: err}
		default:
			return Result{}, &Error{Code: CodeLinkFailed, Detail: "the no-replace link failed; the publication is pending", Err: err}
		}
	}
	if err := boundary(boundaryLinked); err != nil {
		return Result{}, uncertain(err, "stopped after link")
	}
	snap, err := readRegular(t.finalDir, p.finalLeaf, p.FinalRel, MaxFinalBytes)
	if snap != nil {
		t.files = append(t.files, snap)
	}
	if c, ok := conflictErr(err); ok {
		return Result{}, c
	}
	if errors.Is(err, fs.ErrNotExist) {
		return Result{}, &Error{Code: CodeConflict, Reason: ReasonUnstable, Detail: "the final vanished from the proved directory after the link"}
	}
	if err != nil {
		return Result{}, uncertain(err, "recheck the installed final")
	}
	if !t.snapMatches(snap) || (outcome == OutcomeInstalled && snap.id.dir() != t.stageSnap.id.dir()) {
		return Result{}, &Error{Code: CodeConflict, Reason: ReasonFinalDiffers, Detail: "the installed final is not this publication's bytes, mode and inode"}
	}
	if t.finalSnap != nil && snap.id.dir() != t.finalSnap.id.dir() {
		return Result{}, drift(&pathError{ReasonUnstable, p.FinalRel})
	}
	t.finalSnap = snap
	if err := t.check(); err != nil {
		return Result{}, err
	}
	if err := boundary(boundaryFinalRechecked); err != nil {
		return Result{}, uncertain(err, "stopped after recheck")
	}
	if err := revalidate(CheckAfterInstall); err != nil {
		return Result{}, &Error{Code: CodeRevalidationFailed, FinalInstalled: true, Detail: "inputs changed after install; the final and its journal are preserved for manual intervention", Err: err}
	}
	if err := t.syncFinal(); err != nil {
		return Result{}, err
	}
	if err := t.advance(); err != nil {
		return Result{}, err
	}
	if err := t.cleanup(); err != nil {
		return Result{}, err
	}
	return t.v.result(outcome), nil
}

// syncFinal fsyncs the final file and its directory.
func (t *txn) syncFinal() error {
	if err := t.check(); err != nil {
		return err
	}
	err := syncFile(t.finalSnap.file, syncFinal)
	if err == nil {
		err = t.after(boundaryFinalSynced)
	}
	if err != nil {
		return uncertain(err, "sync the final")
	}
	if err := syncDir(t.finalDir, syncFinalDir); err != nil {
		return uncertain(err, "sync the final directory")
	}
	if err := t.after(boundaryFinalDirSynced); err != nil {
		return uncertain(err, "stopped after final directory sync")
	}
	return nil
}

// advance durably moves a prepared journal to installed, removing an
// owned stale temp first.
func (t *txn) advance() error {
	installed, err := t.installedJournal()
	if err != nil {
		return err
	}
	// Check phase growth before even removing a stale temp.
	if _, err := installed.encode(); err != nil {
		return err
	}
	if err := t.check(); err != nil {
		return err
	}
	if t.phase == PhaseInstalled {
		if err := syncFile(t.journalSnap.file, syncInstalledTemp); err != nil {
			return incomplete(err, "sync the installed journal")
		}
		if err := syncDir(t.lane, syncInstalledDir); err != nil {
			return incomplete(err, "sync the installed journal directory")
		}
		return t.check()
	}
	if t.hasTemp {
		if err := removeOwned(t.lane, t.tempSnap, t.journalLinks(), t.paths.LaneRel+"/"+tempName); err != nil {
			return incomplete(err, "remove the stale journal temp")
		}
		t.hasTemp, t.tempSnap = false, nil
		if err := syncDir(t.lane, syncTempRemoval); err != nil {
			return incomplete(err, "sync the lane after temp removal")
		}
	}
	if err := t.writeJournal(installed); err != nil {
		return incomplete(err, "advance the journal to installed")
	}
	return nil
}

func (t *txn) installedJournal() (Journal, error) {
	if t.s.decoded != nil {
		return t.s.decoded.withPhase(PhaseInstalled), nil
	}
	laneID, ok1 := idOf(t.laneInfo)
	finalID, ok2 := idOf(t.finalInfo)
	if !ok1 || !ok2 {
		return Journal{}, errors.New("directory identity unavailable")
	}
	return t.v.journal(PhaseInstalled, laneID.dir(), finalID.dir(), t.stageIno), nil
}

// cleanup removes the owned stage, syncs the lane, removes the journal,
// syncs the lane (A6 order), then removes the empty lane directory.
func (t *txn) cleanup() error {
	p := t.paths
	if err := t.check(); err != nil {
		return err
	}
	if t.hasStage {
		if err := removeOwned(t.lane, t.stageSnap, t.stageLinks(), p.LaneRel+"/"+t.stageName); err != nil {
			return incomplete(err, "remove the owned stage")
		}
		t.hasStage = false
		if err := boundary(boundaryStageRemoved); err != nil {
			return incomplete(err, "stopped after stage removal")
		}
	}
	// Absence on retry is not proof that the unlink was synced.
	if err := syncDir(t.lane, syncStageRemoval); err != nil {
		return incomplete(err, "sync the lane after stage removal")
	}
	if err := t.after(boundaryStageRemovalSynced); err != nil {
		return incomplete(err, "stopped after stage removal sync")
	}
	if err := removeOwned(t.lane, t.journalSnap, 1, p.LaneRel+"/"+journalName); err != nil {
		return incomplete(err, "remove the journal")
	}
	t.journalSnap = nil
	if err := boundary(boundaryJournalRemoved); err != nil {
		return incomplete(err, "stopped after journal removal")
	}
	if err := syncDir(t.lane, syncJournalRemoval); err != nil {
		return incomplete(err, "sync the lane after journal removal")
	}
	if err := t.after(boundaryJournalRemovalSynced); err != nil {
		return incomplete(err, "stopped after journal removal sync")
	}
	if err := t.removeLane(); err != nil {
		return incomplete(err, "remove the empty lane directory")
	}
	return nil
}

// removeLane removes the now-empty lane directory (never its contents)
// so no idle lane outlives its publication, and syncs its parent.
func (t *txn) removeLane() error {
	if err := t.check(); err != nil {
		return err
	}
	p := t.paths
	parentComps := p.laneComps[:len(p.laneComps)-1]
	parent, _, n, err := walk(t.s.tpatch, t.s.tinfo, parentComps, ".tpatch")
	if err != nil {
		return err
	}
	if parent != t.s.tpatch {
		defer parent.Close()
	}
	if n != len(parentComps) {
		return &pathError{ReasonDirectoryReplaced, p.LaneRel}
	}
	if err := removeDir(parent, p.laneName, t.laneInfo, p.LaneRel); err != nil {
		return err
	}
	t.laneRemoved = true
	if err := boundary(boundaryLaneRemoved); err != nil {
		return err
	}
	if err := syncDir(parent, syncLaneParent); err != nil {
		return err
	}
	return t.check()
}
