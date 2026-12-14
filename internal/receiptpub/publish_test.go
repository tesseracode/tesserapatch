package receiptpub

import (
	"errors"
	"os"
	"slices"
	"syscall"
	"testing"
)

// crashCase is one row of the A6 crash table: an injected stop, the
// error it surfaces, the state Inspect then reports, and the recovery.
type crashCase struct {
	name    string
	inject  func(f *fixture)
	code    Code
	state   StateKind
	stage   bool
	temp    bool
	lane    bool
	phase   Phase
	recover string // blocked, discard, resume, cleanup, sync-only, sync-only-lane, none-publish or none
}

func boundaryAt(point string) func(*fixture) {
	return func(*fixture) { boundaryHook = failAt(point) }
}

func fsyncAt(target string) func(*fixture) {
	return func(*fixture) { fsyncFault = failAt(target) }
}

func renameAt(phase string) func(*fixture) {
	return func(*fixture) { renameFault = failAt(phase) }
}

func linkFails(err error) func(*fixture) {
	return func(*fixture) { linkFault = func() error { return &os.LinkError{Op: "link", Err: err} } }
}

func runCrashTable(t *testing.T, cases []crashCase) {
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			f := newFixture(t).native()
			c.inject(f)
			_, err := f.publish()
			resetSeams()
			e := wantCode(t, err, c.code)
			installed := c.state == StatePostFinal || c.state == StatePublished
			if c.code != CodeIO && e.FinalInstalled != installed {
				t.Fatalf("FinalInstalled %v, want %v", e.FinalInstalled, installed)
			}
			st := f.inspect()
			reason := Reason("")
			if c.state == StateConflict {
				reason = ReasonForeignStage
				if c.temp {
					reason = ReasonForeignTemp
				}
			}
			wantState(t, st, c.state, reason)
			emptyLane := c.lane && (c.state == StatePublished || c.state == StateNone)
			if got := diagCodes(st.Diagnostics); emptyLane != slices.Equal(got, []DiagnosticCode{DiagnosticEmptyLane}) || (!emptyLane && len(got) != 0) {
				t.Fatalf("diagnostics %+v, empty lane %v", st.Diagnostics, emptyLane)
			}
			if c.recover == "blocked" {
				before := snapshot(t, f.dir)
				wantCode(t, DiscardPrepared(f.root, f.req), CodeConflict)
				wantCode(t, cleanupErr(f.root, f.req.Slot(), okRecheck), CodeConflict)
				_, err := f.publish()
				wantCode(t, err, CodeConflict)
				assertUnchanged(t, before, snapshot(t, f.dir))
				return
			}
			if st.StagePresent != c.stage || st.TempPresent != c.temp || st.LanePresent != c.lane {
				t.Fatalf("stage/temp/lane %v/%v/%v, want %v/%v/%v", st.StagePresent, st.TempPresent, st.LanePresent, c.stage, c.temp, c.lane)
			}
			if c.phase != "" && (st.Journal == nil || st.Journal.Phase != c.phase) {
				t.Fatalf("journal %+v, want phase %s", st.Journal, c.phase)
			}
			assertEvidencePreserved(t, f, st)
			switch c.recover {
			case "discard":
				if err := DiscardPrepared(f.root, f.req); err != nil {
					t.Fatalf("DiscardPrepared: %v", err)
				}
				if st := f.inspect(); st.Kind != StateNone || st.LanePresent {
					t.Fatalf("after discard: %+v", st)
				}
				f.mustPublish(OutcomeInstalled)
			case "resume":
				res, err := Resume(f.root, f.req, okRevalidate)
				if err != nil || res.Outcome != OutcomeInstalled {
					t.Fatalf("Resume: %+v, %v", res, err)
				}
			case "cleanup":
				var seen State
				res, err := Cleanup(f.root, f.req.Slot(), func(s State) error { seen = s; return nil })
				if err != nil || res.Outcome != CleanupEvidenceRemoved || len(res.Diagnostics) != 0 {
					t.Fatalf("Cleanup: %+v, %v", res, err)
				}
				if seen.Kind != st.Kind {
					t.Fatalf("recheck saw %q, want %q", seen.Kind, st.Kind)
				}
			case "none-publish":
				f.mustPublish(OutcomeInstalled)
			case "none":
			case "sync-only":
				// A journal-free tail (OL-D110): explicit Cleanup only
				// fsyncs the existing pinned chain, and stays sync-only.
				f.mustSyncOnly()
				f.mustSyncOnly()
			case "sync-only-lane":
				// The empty unjournaled lane is reported, never removed.
				lane, err := os.Lstat(f.abs(testLane))
				if err != nil {
					t.Fatal(err)
				}
				f.mustSyncOnly(DiagnosticEmptyLane)
				f.mustSyncOnly(DiagnosticEmptyLane)
				if after, err := os.Lstat(f.abs(testLane)); err != nil || !os.SameFile(lane, after) {
					t.Fatalf("lane changed: %v", err)
				}
				return
			default:
				t.Fatalf("unknown recovery %q", c.recover)
			}
			f.assertPublished()
		})
	}
}

// assertEvidencePreserved runs every operation the state does not
// license and requires each to refuse without changing anything.
func assertEvidencePreserved(t *testing.T, f *fixture, st State) {
	t.Helper()
	before := snapshot(t, f.dir)
	slot := f.req.Slot()
	switch st.Kind {
	case StateResidue:
		_, err := f.publish()
		wantCode(t, err, CodeResidue)
		_, err = Resume(f.root, f.req, okRevalidate)
		wantCode(t, err, CodeResidue)
		wantCode(t, cleanupErr(f.root, slot, okRecheck), CodeResidue)
	case StatePending:
		_, err := f.publish()
		wantCode(t, err, CodePending)
		wantCode(t, cleanupErr(f.root, slot, okRecheck), CodePending)
	case StatePostFinal:
		_, err := f.publish()
		wantCode(t, err, CodeCleanupRequired)
		_, err = Resume(f.root, f.req, okRevalidate)
		wantCode(t, err, CodeCleanupRequired)
		wantCode(t, DiscardPrepared(f.root, f.req), CodeCleanupRequired)
		wantCode(t, cleanupErr(f.root, slot, func(State) error { return errInjected }), CodeRecheckFailed)
	case StatePublished:
		_, err := Resume(f.root, f.req, okRevalidate)
		wantCode(t, err, CodeNotApplicable)
		if st.LanePresent {
			if e := wantCode(t, DiscardPrepared(f.root, f.req), CodeConflict); e.Reason != ReasonUnownedLane {
				t.Fatalf("discard beside an empty lane: %+v", e)
			}
			res, err := f.publish()
			if err != nil || res.Outcome != OutcomeNoOp || !slices.Equal(diagCodes(res.Diagnostics), []DiagnosticCode{DiagnosticEmptyLane}) {
				t.Fatalf("identical publish beside an empty lane: %+v, %v", res, err)
			}
		} else {
			wantCode(t, DiscardPrepared(f.root, f.req), CodeNotApplicable)
		}
	}
	assertUnchanged(t, before, snapshot(t, f.dir))
}

func TestReceiptPubPublishInstalls(t *testing.T) {
	f := newFixture(t).native()
	var checks []Check
	res, err := Publish(f.root, f.req, func(c Check) error { checks = append(checks, c); return nil })
	if err != nil {
		t.Fatal(err)
	}
	if res.Outcome != OutcomeInstalled || res.ReceiptID != f.req.ReceiptID || res.FinalRel != testFinal || res.SHA256 != sha256Hex(f.req.Final) {
		t.Fatalf("result %+v", res)
	}
	if len(checks) != 2 || checks[0] != CheckBeforeInstall || checks[1] != CheckAfterInstall {
		t.Fatalf("revalidate checks %v", checks)
	}
	f.assertPublished()
	for _, dir := range []struct {
		rel  string
		mode os.FileMode
	}{{".tpatch/local", 0o700}, {LaneRoot + "/" + testSlug, 0o700}, {".tpatch/features/" + testSlug + "/artifacts/identity-receipts/" + testKind, 0o755}} {
		info, err := os.Lstat(f.abs(dir.rel))
		if err != nil || info.Mode().Perm() != dir.mode {
			t.Fatalf("%s: %v %v, want %v", dir.rel, info.Mode(), err, dir.mode)
		}
	}
	other := testRequest(t, testLane, "second")
	other.FinalRel = ".tpatch/features/" + testSlug + "/artifacts/identity-receipts/" + testKind + "/next.json"
	other.FinalMode = 0o600
	g := &fixture{t: t, dir: f.dir, root: f.root, req: other}
	g.mustPublish(OutcomeInstalled)
	g.assertPublished()
}

func TestReceiptPubPublishRefusesDifferentFinal(t *testing.T) {
	for name, setup := range map[string]func(*fixture){
		"different-bytes": func(f *fixture) {
			writeFile(t, f.abs(testFinal), testRequest(t, testLane, "other").Final, 0o644)
		},
		"different-mode": func(f *fixture) { writeFile(t, f.abs(testFinal), f.req.Final, 0o600) },
	} {
		t.Run(name, func(t *testing.T) {
			f := newFixture(t).native()
			setup(f)
			before := snapshot(t, f.dir)
			_, err := f.publish()
			if e := wantCode(t, err, CodeConflict); e.Reason != ReasonFinalDiffers {
				t.Fatalf("reason %q", e.Reason)
			}
			// A self-consistent foreign final passes slot validation;
			// only the caller's plan-bound recheck refuses it, and
			// nothing is synchronized.
			tr := opTrace()
			wantCode(t, cleanupErr(f.root, f.req.Slot(), planRecheck(f)), CodeRecheckFailed)
			if len(*tr) != 0 {
				t.Fatalf("refusal synced: %v", *tr)
			}
			assertUnchanged(t, before, snapshot(t, f.dir))
		})
	}
}

func TestReceiptPubCrashBoundaries(t *testing.T) {
	runCrashTable(t, []crashCase{
		{"stage-created", boundaryAt(boundaryStageCreated), CodeIO, StateConflict, true, false, true, "", "blocked"},
		{"stage-written", boundaryAt(boundaryStageWritten), CodeIO, StateConflict, true, false, true, "", "blocked"},
		{"stage-synced", boundaryAt(boundaryStageSynced), CodeIO, StateConflict, true, false, true, "", "blocked"},
		{"prepared-temp-synced", boundaryAt(boundaryPreparedTempSynced), CodeIO, StateConflict, true, true, true, "", "blocked"},
		{"prepared-linked", boundaryAt(boundaryPreparedLinked), CodeIO, StatePending, true, true, true, PhasePrepared, "resume"},
		{"prepared-renamed", boundaryAt(boundaryPreparedRenamed), CodeIO, StatePending, true, false, true, PhasePrepared, "resume"},
		{"prepared-dir-synced", boundaryAt(boundaryPreparedDirSynced), CodeIO, StatePending, true, false, true, PhasePrepared, "discard"},
		{"revalidated", boundaryAt(boundaryRevalidated), CodeIO, StatePending, true, false, true, PhasePrepared, "resume"},
		{"linked", boundaryAt(boundaryLinked), CodeUncertainDurability, StatePostFinal, true, false, true, PhasePrepared, "cleanup"},
		{"final-rechecked", boundaryAt(boundaryFinalRechecked), CodeUncertainDurability, StatePostFinal, true, false, true, PhasePrepared, "cleanup"},
		{"final-synced", boundaryAt(boundaryFinalSynced), CodeUncertainDurability, StatePostFinal, true, false, true, PhasePrepared, "cleanup"},
		{"final-dir-synced", boundaryAt(boundaryFinalDirSynced), CodeUncertainDurability, StatePostFinal, true, false, true, PhasePrepared, "cleanup"},
		{"installed-temp-synced", boundaryAt(boundaryInstalledTempSynced), CodeCleanupIncomplete, StatePostFinal, true, true, true, PhasePrepared, "cleanup"},
		{"installed-renamed", boundaryAt(boundaryInstalledRenamed), CodeCleanupIncomplete, StatePostFinal, true, false, true, PhaseInstalled, "cleanup"},
		{"installed-dir-synced", boundaryAt(boundaryInstalledDirSynced), CodeCleanupIncomplete, StatePostFinal, true, false, true, PhaseInstalled, "cleanup"},
		{"stage-removed", boundaryAt(boundaryStageRemoved), CodeCleanupIncomplete, StatePostFinal, false, false, true, PhaseInstalled, "cleanup"},
		{"stage-removal-synced", boundaryAt(boundaryStageRemovalSynced), CodeCleanupIncomplete, StatePostFinal, false, false, true, PhaseInstalled, "cleanup"},
		{"journal-removed", boundaryAt(boundaryJournalRemoved), CodeCleanupIncomplete, StatePublished, false, false, true, "", "sync-only-lane"},
		{"journal-removal-synced", boundaryAt(boundaryJournalRemovalSynced), CodeCleanupIncomplete, StatePublished, false, false, true, "", "sync-only-lane"},
		{"lane-removed", boundaryAt(boundaryLaneRemoved), CodeCleanupIncomplete, StatePublished, false, false, false, "", "sync-only"},
	})
}

func TestReceiptPubSyscallFaults(t *testing.T) {
	runCrashTable(t, []crashCase{
		{"fsync-new-dir", fsyncAt(syncNewDir), CodeIO, StateNone, false, false, false, "", "none-publish"},
		{"fsync-new-dir-parent", fsyncAt(syncNewDirParent), CodeIO, StateNone, false, false, false, "", "none-publish"},
		{"fsync-stage", fsyncAt(syncStage), CodeIO, StateConflict, true, false, true, "", "blocked"},
		{"fsync-prepared-temp", fsyncAt(syncPreparedTemp), CodeIO, StateConflict, true, true, true, "", "blocked"},
		{"fsync-prepared-dir", fsyncAt(syncPreparedDir), CodeIO, StatePending, true, false, true, PhasePrepared, "resume"},
		{"fsync-final", fsyncAt(syncFinal), CodeUncertainDurability, StatePostFinal, true, false, true, PhasePrepared, "cleanup"},
		{"fsync-final-dir", fsyncAt(syncFinalDir), CodeUncertainDurability, StatePostFinal, true, false, true, PhasePrepared, "cleanup"},
		{"fsync-installed-temp", fsyncAt(syncInstalledTemp), CodeCleanupIncomplete, StatePostFinal, true, true, true, PhasePrepared, "cleanup"},
		{"fsync-installed-dir", fsyncAt(syncInstalledDir), CodeCleanupIncomplete, StatePostFinal, true, false, true, PhaseInstalled, "cleanup"},
		{"fsync-stage-removal", fsyncAt(syncStageRemoval), CodeCleanupIncomplete, StatePostFinal, false, false, true, PhaseInstalled, "cleanup"},
		{"fsync-journal-removal", fsyncAt(syncJournalRemoval), CodeCleanupIncomplete, StatePublished, false, false, true, "", "sync-only-lane"},
		{"fsync-lane-parent", fsyncAt(syncLaneParent), CodeCleanupIncomplete, StatePublished, false, false, false, "", "sync-only"},
		{"rename-prepared", renameAt(string(PhasePrepared)), CodeIO, StateConflict, true, true, true, "", "blocked"},
		{"rename-installed", renameAt(string(PhaseInstalled)), CodeCleanupIncomplete, StatePostFinal, true, true, true, PhasePrepared, "cleanup"},
		{"link-eexist-absent", linkFails(syscall.EEXIST), CodeLinkFailed, StatePending, true, false, true, PhasePrepared, "resume"},
		{"link-exdev", linkFails(syscall.EXDEV), CodeCrossDevice, StatePending, true, false, true, PhasePrepared, "resume"},
		{"link-eperm", linkFails(syscall.EPERM), CodeLinkFailed, StatePending, true, false, true, PhasePrepared, "discard"},
	})
}

// Revalidation refusals: before install the publication stays pending;
// after install the final and prepared journal remain as evidence and
// only a passing full recheck lets Cleanup finish.
func TestReceiptPubRevalidationRefusals(t *testing.T) {
	t.Run("before-install", func(t *testing.T) {
		f := newFixture(t).native()
		_, err := Publish(f.root, f.req, func(c Check) error {
			if c == CheckBeforeInstall {
				return errInjected
			}
			return nil
		})
		if e := wantCode(t, err, CodeRevalidationFailed); e.FinalInstalled || !errors.Is(err, errInjected) {
			t.Fatalf("error %+v", e)
		}
		wantState(t, f.inspect(), StatePending, "")
		res, err := Resume(f.root, f.req, okRevalidate)
		if err != nil || res.Outcome != OutcomeInstalled {
			t.Fatalf("Resume: %+v, %v", res, err)
		}
		f.assertPublished()
	})
	t.Run("after-install", func(t *testing.T) {
		f := newFixture(t).native()
		_, err := Publish(f.root, f.req, func(c Check) error {
			if c == CheckAfterInstall {
				return errInjected
			}
			return nil
		})
		if e := wantCode(t, err, CodeRevalidationFailed); !e.FinalInstalled {
			t.Fatalf("error %+v", e)
		}
		st := f.inspect()
		wantState(t, st, StatePostFinal, "")
		if st.Journal.Phase != PhasePrepared || !st.StagePresent {
			t.Fatalf("state %+v", st)
		}
		assertEvidencePreserved(t, f, st)
		if err := cleanupErr(f.root, f.req.Slot(), okRecheck); err != nil {
			t.Fatal(err)
		}
		f.assertPublished()
	})
}

func TestReceiptPubOperationsRefuseWrongState(t *testing.T) {
	f := newFixture(t).native()
	slot := f.req.Slot()
	before := snapshot(t, f.dir)
	_, err := Resume(f.root, f.req, okRevalidate)
	wantCode(t, err, CodeNotApplicable)
	wantCode(t, cleanupErr(f.root, slot, okRecheck), CodeNotApplicable)
	wantCode(t, DiscardPrepared(f.root, f.req), CodeNotApplicable)
	_, err = Publish(f.root, f.req, nil)
	wantCode(t, err, CodeUsage)
	_, err = Resume(f.root, f.req, nil)
	wantCode(t, err, CodeUsage)
	wantCode(t, cleanupErr(f.root, slot, nil), CodeUsage)
	_, err = Publish(nil, f.req, okRevalidate)
	wantCode(t, err, CodeUsage)
	assertUnchanged(t, before, snapshot(t, f.dir))
}

// pending leaves a durable prepared journal with the final absent.
func pending(t *testing.T, f *fixture) {
	t.Helper()
	boundaryHook = failAt(boundaryPreparedDirSynced)
	_, err := f.publish()
	boundaryHook = nil
	wantCode(t, err, CodeIO)
	wantState(t, f.inspect(), StatePending, "")
}

func TestReceiptPubResumeRequiresTheJournaledRequest(t *testing.T) {
	for name, edit := range map[string]func(*Request){
		"different-final":   func(r *Request) { o := testRequest(t, r.LaneRel, "other"); r.Final, r.ReceiptID = o.Final, o.ReceiptID },
		"different-mode":    func(r *Request) { r.FinalMode = 0o600 },
		"different-context": func(r *Request) { r.ContextDigest = sha256Hex([]byte("other")) },
		"different-inputs":  func(r *Request) { r.Inputs = r.Inputs[:1] },
	} {
		t.Run(name, func(t *testing.T) {
			f := newFixture(t).native()
			pending(t, f)
			req := f.req
			req.Inputs = append([]Input{}, f.req.Inputs...)
			edit(&req)
			before := snapshot(t, f.dir)
			_, err := Resume(f.root, req, okRevalidate)
			wantCode(t, err, CodeJournalMismatch)
			assertUnchanged(t, before, snapshot(t, f.dir))
		})
	}
}

// A discard interrupted at each of its own boundaries stays a
// recognised state from which a rerun finishes the discard.
func TestReceiptPubDiscardInterrupted(t *testing.T) {
	for _, c := range []struct {
		point string
		state StateKind
		stage bool
	}{
		{boundaryStageRemoved, StatePending, false},
		{boundaryStageRemovalSynced, StatePending, false},
		{boundaryJournalRemoved, StateNone, false},
		{boundaryJournalRemovalSynced, StateNone, false},
	} {
		t.Run(c.point, func(t *testing.T) {
			f := newFixture(t).native()
			pending(t, f)
			boundaryHook = failAt(c.point)
			wantCode(t, DiscardPrepared(f.root, f.req), CodeCleanupIncomplete)
			boundaryHook = nil
			st := f.inspect()
			wantState(t, st, c.state, "")
			if st.StagePresent != c.stage || !st.LanePresent {
				t.Fatalf("state %+v", st)
			}
			before := snapshot(t, f.dir)
			_, err := Resume(f.root, f.req, okRevalidate)
			wantCode(t, err, CodeNotApplicable)
			wantCode(t, cleanupErr(f.root, f.req.Slot(), okRecheck), map[StateKind]Code{StatePending: CodePending, StateNone: CodeConflict}[c.state])
			assertUnchanged(t, before, snapshot(t, f.dir))
			if c.state == StateNone {
				wantCode(t, DiscardPrepared(f.root, f.req), CodeConflict)
				assertUnchanged(t, before, snapshot(t, f.dir))
				return
			}
			if err := DiscardPrepared(f.root, f.req); err != nil {
				t.Fatal(err)
			}
			if st := f.inspect(); st.Kind != StateNone || st.LanePresent {
				t.Fatalf("after rerun: %+v", st)
			}
			f.mustPublish(OutcomeInstalled)
			f.assertPublished()
		})
	}
}

// Cleanup interrupted inside its own recovery can be rerun.
func TestReceiptPubCleanupInterrupted(t *testing.T) {
	f := newFixture(t).native()
	boundaryHook = failAt(boundaryInstalledTempSynced)
	_, err := f.publish()
	boundaryHook = nil
	wantCode(t, err, CodeCleanupIncomplete)
	fsyncFault = failAt(syncTempRemoval)
	wantCode(t, cleanupErr(f.root, f.req.Slot(), okRecheck), CodeCleanupIncomplete)
	fsyncFault = nil
	st := f.inspect()
	wantState(t, st, StatePostFinal, "")
	if st.TempPresent || st.Journal.Phase != PhasePrepared {
		t.Fatalf("state %+v", st)
	}
	fsyncFault = failAt(syncFinal)
	wantCode(t, cleanupErr(f.root, f.req.Slot(), okRecheck), CodeUncertainDurability)
	fsyncFault = nil
	if err := cleanupErr(f.root, f.req.Slot(), okRecheck); err != nil {
		t.Fatal(err)
	}
	f.assertPublished()
}

func TestReceiptPubFinalRemovedAfterInstall(t *testing.T) {
	t.Run("installed-journal", func(t *testing.T) {
		f := newFixture(t).native()
		boundaryHook = failAt(boundaryInstalledDirSynced)
		_, err := f.publish()
		boundaryHook = nil
		wantCode(t, err, CodeCleanupIncomplete)
		if err := os.Remove(f.abs(testFinal)); err != nil {
			t.Fatal(err)
		}
		wantState(t, f.inspect(), StateConflict, ReasonInstalledFinalMissing)
		before := snapshot(t, f.dir)
		_, err = f.publish()
		wantCode(t, err, CodeConflict)
		_, err = Resume(f.root, f.req, okRevalidate)
		wantCode(t, err, CodeConflict)
		wantCode(t, cleanupErr(f.root, f.req.Slot(), okRecheck), CodeConflict)
		wantCode(t, DiscardPrepared(f.root, f.req), CodeConflict)
		assertUnchanged(t, before, snapshot(t, f.dir))
	})
	t.Run("prepared-journal", func(t *testing.T) {
		f := newFixture(t).native()
		boundaryHook = failAt(boundaryLinked)
		_, err := f.publish()
		boundaryHook = nil
		wantCode(t, err, CodeUncertainDurability)
		if err := os.Remove(f.abs(testFinal)); err != nil {
			t.Fatal(err)
		}
		wantState(t, f.inspect(), StatePending, "")
		res, err := Resume(f.root, f.req, okRevalidate)
		if err != nil || res.Outcome != OutcomeInstalled {
			t.Fatalf("Resume: %+v, %v", res, err)
		}
		f.assertPublished()
	})
}

// Tampered lane evidence is a conflict that every operation refuses
// without touching anything.
func TestReceiptPubTamperedEvidenceRefuses(t *testing.T) {
	stage := func(f *fixture) string { return f.abs(testLane + "/" + stageNameFor(f.req.ReceiptID)) }
	journal := func(f *fixture) string { return f.abs(testLane + "/" + journalName) }
	finalDir := ".tpatch/features/" + testSlug + "/artifacts/identity-receipts/" + testKind
	replaceDir := func(f *fixture, rel string) {
		if err := os.Rename(f.abs(rel), f.abs(rel+"-old")); err != nil {
			t.Fatal(err)
		}
		if err := os.Mkdir(f.abs(rel), 0o755); err != nil {
			t.Fatal(err)
		}
		entries, err := os.ReadDir(f.abs(rel + "-old"))
		if err != nil {
			t.Fatal(err)
		}
		for _, e := range entries {
			data, err := os.ReadFile(f.abs(rel + "-old/" + e.Name()))
			if err != nil {
				t.Fatal(err)
			}
			info, _ := e.Info()
			writeFile(t, f.abs(rel+"/"+e.Name()), data, info.Mode().Perm())
		}
	}
	for _, c := range []struct {
		name   string
		tamper func(f *fixture)
		reason Reason
	}{
		{"journal-truncated", func(f *fixture) {
			data, _ := os.ReadFile(journal(f))
			writeFile(t, journal(f), data[:len(data)/2], 0o600)
		}, ReasonJournalMalformed},
		{"journal-hardlinked", func(f *fixture) {
			if err := os.Link(journal(f), f.abs(".tpatch/journal-copy")); err != nil {
				t.Fatal(err)
			}
		}, ReasonJournalUnowned},
		{"journal-symlink", func(f *fixture) {
			data, _ := os.ReadFile(journal(f))
			writeFile(t, f.abs(".tpatch/journal-target"), data, 0o600)
			_ = os.Remove(journal(f))
			if err := os.Symlink(f.abs(".tpatch/journal-target"), journal(f)); err != nil {
				t.Fatal(err)
			}
		}, ReasonJournalUnowned},
		{"stage-bytes", func(f *fixture) {
			data, _ := os.ReadFile(stage(f))
			data[len(data)-2] = ' '
			writeFile(t, stage(f), data, 0o644)
		}, ReasonForeignStage},
		{"stage-replaced", func(f *fixture) {
			data, _ := os.ReadFile(stage(f))
			pinOld(t, stage(f))
			_ = os.Remove(stage(f))
			writeFile(t, stage(f), data, 0o644)
		}, ReasonForeignStage},
		{"stage-mode", func(f *fixture) { _ = os.Chmod(stage(f), 0o600) }, ReasonForeignStage},
		{"foreign-temp", func(f *fixture) { writeFile(t, f.abs(testLane+"/"+tempName), []byte("{\"x\":1}\n"), 0o600) }, ReasonForeignTemp},
		{"foreign-entry", func(f *fixture) { writeFile(t, f.abs(testLane+"/extra"), nil, 0o600) }, ReasonForeignEntry},
		{"lane-replaced", func(f *fixture) { replaceDir(f, testLane) }, ReasonDirectoryReplaced},
		{"final-dir-replaced", func(f *fixture) { replaceDir(f, finalDir) }, ReasonDirectoryReplaced},
		{"final-dir-removed", func(f *fixture) {
			if err := os.Remove(f.abs(finalDir)); err != nil {
				t.Fatal(err)
			}
		}, ReasonDirectoryReplaced},
		{"final-different", func(f *fixture) {
			writeFile(t, f.abs(testFinal), testRequest(t, testLane, "other").Final, 0o644)
		}, ReasonFinalDiffers},
		{"journal-other-slot", func(f *fixture) {
			data, _ := os.ReadFile(journal(f))
			writeFile(t, f.abs(testLaneB+"/"+journalName), data, 0o600)
			f.req.LaneRel = testLaneB
		}, ReasonJournalMismatch},
	} {
		t.Run(c.name, func(t *testing.T) {
			f := newFixture(t).native()
			pending(t, f)
			c.tamper(f)
			wantState(t, f.inspect(), StateConflict, c.reason)
			before := snapshot(t, f.dir)
			for op, err := range map[string]error{
				"publish": func() error { _, err := f.publish(); return err }(),
				"resume":  func() error { _, err := Resume(f.root, f.req, okRevalidate); return err }(),
				"cleanup": cleanupErr(f.root, f.req.Slot(), okRecheck),
				"discard": DiscardPrepared(f.root, f.req),
			} {
				if e := wantCode(t, err, CodeConflict); e.Reason != c.reason {
					t.Fatalf("%s reason %q, want %q", op, e.Reason, c.reason)
				}
			}
			assertUnchanged(t, before, snapshot(t, f.dir))
		})
	}
}

// A real no-replace collision: a competing final appears between the
// prepared journal and the link.
func TestReceiptPubLinkCollision(t *testing.T) {
	t.Run("identical", func(t *testing.T) {
		f := newFixture(t).native()
		res, err := Publish(f.root, f.req, func(c Check) error {
			if c == CheckBeforeInstall {
				writeFile(t, f.abs(testFinal), f.req.Final, f.req.FinalMode)
			}
			return nil
		})
		if err != nil || res.Outcome != OutcomeIdenticalExisting {
			t.Fatalf("Publish: %+v, %v", res, err)
		}
		f.assertPublished()
	})
	t.Run("different", func(t *testing.T) {
		f := newFixture(t).native()
		winner := testRequest(t, testLaneB, "winner").Final
		_, err := Publish(f.root, f.req, func(c Check) error {
			if c == CheckBeforeInstall {
				writeFile(t, f.abs(testFinal), winner, 0o644)
			}
			return nil
		})
		if e := wantCode(t, err, CodeConflict); e.Reason != ReasonFinalDiffers || e.FinalInstalled {
			t.Fatalf("error %+v", e)
		}
		st := f.inspect()
		wantState(t, st, StateConflict, ReasonFinalDiffers)
		if st.Final == nil || st.Final.SHA256 != sha256Hex(winner) {
			t.Fatalf("state %+v", st)
		}
		before := snapshot(t, f.dir)
		wantCode(t, DiscardPrepared(f.root, f.req), CodeConflict)
		wantCode(t, cleanupErr(f.root, f.req.Slot(), okRecheck), CodeConflict)
		assertUnchanged(t, before, snapshot(t, f.dir))
		if data, _ := os.ReadFile(f.abs(testFinal)); string(data) != string(winner) {
			t.Fatal("the winner's final was changed")
		}
	})
}
