package receiptpub

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"strings"
	"testing"

	rr "github.com/tesseracode/tesserapatch/internal/recipereceipt"
)

// Keep the old inode allocated while testing a replacement.
func pinOld(t *testing.T, name string) {
	t.Helper()
	f, err := os.Open(name)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = f.Close() })
}

func replaceFile(t *testing.T, name string, data []byte, mode fs.FileMode) {
	t.Helper()
	pinOld(t, name)
	if err := os.Remove(name); err != nil {
		t.Fatal(err)
	}
	writeFile(t, name, data, mode)
}

func TestReceiptPubRepairDrift(t *testing.T) {
	for _, c := range []struct {
		name, point string
		mutate      func(*testing.T, *fixture)
		prelink     bool
	}{
		{"stage-bytes", boundaryRevalidated, func(t *testing.T, f *fixture) {
			writeFile(t, f.abs(stageOf(t, f)), []byte("wrong bytes"), f.req.FinalMode)
		}, true},
		{"stage-mode", boundaryRevalidated, func(t *testing.T, f *fixture) {
			if err := os.Chmod(f.abs(stageOf(t, f)), 0o600); err != nil {
				t.Fatal(err)
			}
		}, true},
		{"after-check-bytes", "callback", func(t *testing.T, f *fixture) {
			writeFile(t, f.abs(testFinal), []byte("wrong bytes"), f.req.FinalMode)
		}, false},
		{"after-check-mode", "callback", func(t *testing.T, f *fixture) {
			if err := os.Chmod(f.abs(testFinal), 0o600); err != nil {
				t.Fatal(err)
			}
		}, false},
		{"after-check-replacement", "callback", func(t *testing.T, f *fixture) {
			replaceFile(t, f.abs(testFinal), f.req.Final, f.req.FinalMode)
		}, false},
		{"after-check-directory", "callback", func(t *testing.T, f *fixture) {
			swapDir(t, f, path.Dir(testFinal))
		}, false},
		{"after-check-ancestor-same-leaf", "callback", func(t *testing.T, f *fixture) {
			parent := ".tpatch/features/" + testSlug + "/artifacts"
			swapDir(t, f, parent)
			if err := os.Rename(f.abs(parent+"-moved/identity-receipts"), f.abs(parent+"/identity-receipts")); err != nil {
				t.Fatal(err)
			}
		}, false},
		{"after-sync-replacement", boundaryFinalDirSynced, func(t *testing.T, f *fixture) {
			replaceFile(t, f.abs(testFinal), f.req.Final, f.req.FinalMode)
		}, false},
		{"before-cleanup-bytes", boundaryInstalledDirSynced, func(t *testing.T, f *fixture) {
			writeFile(t, f.abs(testFinal), []byte("wrong bytes"), f.req.FinalMode)
		}, false},
		{"before-ack-directory", boundaryLaneRemoved, func(t *testing.T, f *fixture) {
			swapDir(t, f, path.Dir(testFinal))
		}, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			f := newFixture(t).native()
			var after map[string]entry
			mutate := func() { c.mutate(t, f); after = snapshot(t, f.dir) }
			boundaryHook = func(p string) error {
				if p == c.point {
					mutate()
				}
				return nil
			}
			_, err := Publish(f.root, f.req, func(check Check) error {
				if check == CheckAfterInstall && c.point == "callback" {
					mutate()
				}
				return nil
			})
			if err == nil {
				t.Error("acknowledged drift")
			}
			if _, ok := ConflictOf(err); !ok {
				t.Errorf("drift not reported as a conflict: %v", err)
			}
			if (c.prelink || c.point == "callback") && CodeOf(err) != CodeConflict {
				t.Errorf("drift before final sync = %v, want a direct conflict", err)
			}
			if after == nil {
				t.Fatal("mutation did not run")
			}
			assertUnchanged(t, after, snapshot(t, f.dir))
			if c.prelink {
				if _, err := os.Lstat(f.abs(testFinal)); !errors.Is(err, fs.ErrNotExist) {
					t.Error("wrong stage was exposed")
				}
			}
		})
	}
}

func TestReceiptPubRepairJournalDrift(t *testing.T) {
	for _, c := range []struct {
		name, point, file string
		same              bool
	}{
		{"initial-foreign-journal", boundaryPreparedTempSynced, journalName, true},
		{"phase-journal-bytes", boundaryInstalledTempSynced, journalName, true},
		{"phase-journal-replaced", boundaryInstalledTempSynced, journalName, false},
		{"phase-temp-bytes", boundaryInstalledTempSynced, tempName, true},
		{"phase-temp-replaced", boundaryInstalledTempSynced, tempName, false},
		{"remove-journal-bytes", boundaryStageRemovalSynced, journalName, true},
	} {
		t.Run(c.name, func(t *testing.T) {
			f := newFixture(t).native()
			var after map[string]entry
			boundaryHook = func(p string) error {
				if p == c.point {
					name := f.abs(testLane + "/" + c.file)
					if !c.same {
						pinOld(t, name)
						if err := os.Remove(name); err != nil {
							t.Fatal(err)
						}
					}
					writeFile(t, name, []byte("foreign evidence\n"), 0o600)
					after = snapshot(t, f.dir)
				}
				return nil
			}
			_, err := f.publish()
			if err == nil {
				t.Error("acknowledged changed evidence")
			}
			if _, ok := ConflictOf(err); !ok {
				t.Errorf("changed evidence not reported as a conflict: %v", err)
			}
			if after == nil {
				t.Fatal("mutation did not run")
			}
			assertUnchanged(t, after, snapshot(t, f.dir))
		})
	}
}

func TestReceiptPubRepairAmbiguousResidue(t *testing.T) {
	for _, suffix := range []string{"", "foreign suffix", "\nforeign suffix"} {
		t.Run(fmt.Sprintf("suffix-%q", suffix), func(t *testing.T) {
			f := newFixture(t).native()
			writeFile(t, f.abs(testLane+"/"+stageNameFor(f.req.ReceiptID)), append(append([]byte{}, f.req.Final...), suffix...), f.req.FinalMode)
			before := snapshot(t, f.dir)
			if err := DiscardPrepared(f.root, f.req); err == nil {
				t.Error("discarded unproved prejournal residue")
			}
			assertUnchanged(t, before, snapshot(t, f.dir))
		})
	}
	for _, final := range []bool{false, true} {
		t.Run(fmt.Sprintf("empty-lane-final-%v", final), func(t *testing.T) {
			f := newFixture(t).native()
			if err := os.MkdirAll(f.abs(testLane), 0o700); err != nil {
				t.Fatal(err)
			}
			if final {
				writeFile(t, f.abs(testFinal), f.req.Final, f.req.FinalMode)
			}
			before := snapshot(t, f.dir)
			if err := DiscardPrepared(f.root, f.req); err == nil {
				t.Error("discarded an unowned empty lane")
			}
			if final {
				// OL-D110: sync-only, the empty lane reported and kept.
				f.mustSyncOnly(DiagnosticEmptyLane)
			} else if err := cleanupErr(f.root, f.req.Slot(), okRecheck); err == nil {
				t.Error("cleaned an unowned empty lane")
			}
			assertUnchanged(t, before, snapshot(t, f.dir))
		})
	}
}

func TestReceiptPubRepairAliases(t *testing.T) {
	for _, state := range []string{"published", "pending", "post-final", "collision"} {
		t.Run(state, func(t *testing.T) {
			f := newFixture(t).native()
			switch state {
			case "published":
				f.mustPublish(OutcomeInstalled)
			case "pending":
				pending(t, f)
			case "post-final":
				boundaryHook = failAt(boundaryLinked)
				_, err := f.publish()
				wantCode(t, err, CodeUncertainDurability)
				resetSeams()
			}
			alias := func() {
				target := testFinal
				if state == "pending" {
					target = stageOf(t, f)
				}
				if err := os.Link(f.abs(target), f.abs("foreign-alias")); err != nil {
					t.Fatal(err)
				}
			}
			if state == "collision" {
				var after map[string]entry
				_, err := Publish(f.root, f.req, func(c Check) error {
					if c == CheckBeforeInstall {
						writeFile(t, f.abs(testFinal), f.req.Final, f.req.FinalMode)
						alias()
						after = snapshot(t, f.dir)
					}
					return nil
				})
				if err == nil {
					t.Error("accepted aliased collision")
				}
				assertUnchanged(t, after, snapshot(t, f.dir))
				return
			}
			alias()
			before := snapshot(t, f.dir)
			if st := f.inspect(); st.Kind != StateConflict {
				t.Errorf("accepted alias: %+v", st)
			}
			_, err := f.publish()
			wantCode(t, err, CodeConflict)
			wantCode(t, cleanupErr(f.root, f.req.Slot(), okRecheck), CodeConflict)
			wantCode(t, DiscardPrepared(f.root, f.req), CodeConflict)
			assertUnchanged(t, before, snapshot(t, f.dir))
		})
	}
}

func TestReceiptPubRepairMountinfo(t *testing.T) {
	good := "22 1 8:3 / / rw - ext4 /dev/sda3 rw\n"
	for _, bad := range []string{
		"23 1 8:3 / / rw\n",
		"23 1 8:3 / / rw - ext4\n",
		"23 1 8:3 / / rw - ext4 /dev/sda3 rw extra\n",
		"23 1 8:03 / / rw - ext2 /dev/sda3 rw\n",
		strings.ReplaceAll(good, " ", "\u00a0"),
		strings.TrimSuffix(good, "\n"),
	} {
		if name, ok := ext4FromMountinfo([]byte(good+bad), 0x803); ok {
			t.Errorf("accepted incomplete/malformed evidence %q as %s", bad, name)
		}
	}
}

func TestReceiptPubRepairJournalBound(t *testing.T) {
	j := testJournal(t)
	j.Inputs = nil
	for i := 0; i < 12000; i++ {
		j.Inputs = append(j.Inputs, Input{Name: fmt.Sprintf("a%05d%s", i, strings.Repeat("x", 100)), SHA256: strings.Repeat("0", 64)})
	}
	raw, err := rr.Canonical(j.value())
	if err != nil {
		t.Fatal(err)
	}
	if len(raw)+1 <= MaxJournalBytes {
		t.Fatal("fixture not oversized")
	}
	if _, err := j.encode(); CodeOf(err) != CodeLimitExceeded {
		t.Fatalf("oversize encode accepted: %v", err)
	}
}

func TestReceiptPubRepairJournalEnvelopeID(t *testing.T) {
	f := newFixture(t).native()
	boundaryHook = failAt(boundaryStageRemovalSynced)
	_, err := f.publish()
	wantCode(t, err, CodeCleanupIncomplete)
	resetSeams()
	name := f.abs(testLane + "/" + journalName)
	data, err := os.ReadFile(name)
	if err != nil {
		t.Fatal(err)
	}
	j, err := decodeJournal(data)
	if err != nil {
		t.Fatal(err)
	}
	j.ReceiptID = "ir_" + strings.Repeat("0", 64)
	j.StageName = stageNameFor(j.ReceiptID)
	data, err = j.encode()
	if err != nil {
		t.Fatal(err)
	}
	writeFile(t, name, data, 0o600)
	before := snapshot(t, f.dir)
	if st := f.inspect(); st.Kind != StateConflict {
		t.Errorf("accepted mismatched receipt ID: %+v", st)
	}
	if err := cleanupErr(f.root, f.req.Slot(), okRecheck); err == nil {
		t.Error("cleaned mismatched ID")
	}
	assertUnchanged(t, before, snapshot(t, f.dir))
}

func TestReceiptPubRepairCleanupCallbackDrift(t *testing.T) {
	for _, change := range []string{"replace-final", "bytes", "mode", "stage", "directory", "journal"} {
		t.Run(change, func(t *testing.T) {
			f := newFixture(t).native()
			boundaryHook = failAt(boundaryLinked)
			_, err := f.publish()
			wantCode(t, err, CodeUncertainDurability)
			resetSeams()
			var after map[string]entry
			err = cleanupErr(f.root, f.req.Slot(), func(State) error {
				switch change {
				case "replace-final":
					replaceFile(t, f.abs(testFinal), f.req.Final, f.req.FinalMode)
				case "bytes":
					writeFile(t, f.abs(testFinal), []byte("changed"), f.req.FinalMode)
				case "mode":
					if err := os.Chmod(f.abs(testFinal), 0o600); err != nil {
						t.Fatal(err)
					}
				case "stage":
					replaceFile(t, f.abs(stageOf(t, f)), f.req.Final, f.req.FinalMode)
				case "directory":
					swapDir(t, f, path.Dir(testFinal))
				case "journal":
					writeFile(t, f.abs(testLane+"/"+journalName), []byte("changed"), 0o600)
				}
				after = snapshot(t, f.dir)
				return nil
			})
			if err == nil {
				t.Error("acknowledged drift after full recheck")
			}
			assertUnchanged(t, after, snapshot(t, f.dir))
		})
	}
}

func TestReceiptPubRepairDiscardRetryOrder(t *testing.T) {
	f := newFixture(t).native()
	pending(t, f)
	fsyncFault = failAt(syncStageRemoval)
	wantCode(t, DiscardPrepared(f.root, f.req), CodeCleanupIncomplete)
	before := snapshot(t, f.dir)
	// A failed retry barrier must preserve the still-visible journal.
	err := DiscardPrepared(f.root, f.req)
	if !errors.Is(err, errInjected) {
		t.Errorf("missing retry barrier: %v", err)
	}
	assertUnchanged(t, before, snapshot(t, f.dir))
}

func TestReceiptPubRepairTempSuffix(t *testing.T) {
	f := newFixture(t).native()
	boundaryHook = failAt(boundaryInstalledTempSynced)
	_, err := f.publish()
	wantCode(t, err, CodeCleanupIncomplete)
	resetSeams()
	name := f.abs(testLane + "/" + tempName)
	data, err := os.ReadFile(name)
	if err != nil {
		t.Fatal(err)
	}

	writeFile(t, name, bytes.Join([][]byte{data, []byte("foreign suffix")}, nil), 0o600)
	before := snapshot(t, f.dir)
	if err := cleanupErr(f.root, f.req.Slot(), okRecheck); err == nil {
		t.Error("deleted temp with a foreign suffix")
	}
	assertUnchanged(t, before, snapshot(t, f.dir))
}

func TestReceiptPubRepairDiscardBindsPlan(t *testing.T) {
	for _, change := range []string{"receipt", "context", "inputs", "mode"} {
		t.Run(change, func(t *testing.T) {
			f := newFixture(t).native()
			pending(t, f)
			other := f.req
			switch change {
			case "receipt":
				other = testRequest(t, testLane, "other generation")
			case "context":
				other.ContextDigest = sha256Hex([]byte("other plan"))
			case "inputs":
				other.Inputs = other.Inputs[:1]
			case "mode":
				other.FinalMode = 0o600
			}
			before := snapshot(t, f.dir)
			wantCode(t, DiscardPrepared(f.root, other), CodeJournalMismatch)
			assertUnchanged(t, before, snapshot(t, f.dir))
		})
	}
}

func TestReceiptPubRepairRecoveryBarrierFailure(t *testing.T) {
	for _, c := range []struct {
		initial, retry string
		resume         bool
	}{
		{syncPreparedDir, syncStage, true},
		{syncPreparedDir, syncPreparedTemp, true},
		{syncPreparedDir, syncPreparedDir, true},
		{syncInstalledDir, syncInstalledTemp, false},
		{syncInstalledDir, syncInstalledDir, false},
		{syncStageRemoval, syncStageRemoval, false},
		{syncInstalledDir, syncNewDirParent, false},
	} {
		t.Run(c.initial+"/"+c.retry, func(t *testing.T) {
			f := newFixture(t).native()
			fsyncFault = failAt(c.initial)
			_, err := f.publish()
			if err == nil {
				t.Fatal("initial barrier did not fail")
			}
			before := snapshot(t, f.dir)
			fsyncFault = failAt(c.retry)
			if c.resume {
				_, err = Resume(f.root, f.req, okRevalidate)
			} else {
				err = cleanupErr(f.root, f.req.Slot(), okRecheck)
			}
			if !errors.Is(err, errInjected) {
				t.Fatalf("retry did not restore %s: %v", c.retry, err)
			}
			assertUnchanged(t, before, snapshot(t, f.dir))
		})
	}
}

func TestReceiptPubRepairMountinfoBound(t *testing.T) {
	if _, err := readMountinfo(bytes.NewReader(make([]byte, maxMountinfoBytes+1))); err == nil {
		t.Fatal("accepted truncated mountinfo")
	}
	got, err := readMountinfo(bytes.NewReader(make([]byte, maxMountinfoBytes)))
	if err != nil || len(got) != maxMountinfoBytes {
		t.Fatalf("exact bound: %d %v", len(got), err)
	}
}

func TestReceiptPubRepairCanonicalSpelling(t *testing.T) {
	for _, rel := range []string{".tpatch", testLane, path.Dir(testFinal), testFinal} {
		t.Run(rel, func(t *testing.T) {
			f := newFixture(t).native()
			pending(t, f)
			if rel == testFinal {
				if _, err := Resume(f.root, f.req, okRevalidate); err != nil {
					t.Fatal(err)
				}
			}
			other := path.Join(path.Dir(rel), strings.ToUpper(path.Base(rel)))
			if err := os.Rename(f.abs(rel), f.abs(other)); err != nil {
				t.Fatal(err)
			}
			before := snapshot(t, f.dir)
			_, err := f.publish()
			// On case-sensitive filesystems the canonical path is absent.
			if err == nil {
				t.Fatal("accepted alternate component spelling")
			}
			assertUnchanged(t, before, snapshot(t, f.dir))
		})
	}
}

func TestReceiptPubRepairPhaseGrowth(t *testing.T) {
	f := newFixture(t).native()
	boundaryHook = failAt(boundaryLinked)
	_, err := f.publish()
	wantCode(t, err, CodeUncertainDurability)
	resetSeams()
	name := f.abs(testLane + "/" + journalName)
	data, err := os.ReadFile(name)
	if err != nil {
		t.Fatal(err)
	}
	j, err := decodeJournal(data)
	if err != nil {
		t.Fatal(err)
	}
	j.Inputs = make([]Input, MaxInputs)
	for i := range j.Inputs {
		j.Inputs[i] = Input{Name: fmt.Sprintf("a%05d", i), SHA256: strings.Repeat("0", 64)}
	}
	raw, err := rr.Canonical(j.value())
	if err != nil {
		t.Fatal(err)
	}
	fill := MaxJournalBytes - (len(raw) + 1)
	if fill <= 0 {
		t.Fatal("bad bound fixture")
	}
	for i := range j.Inputs {
		n := min(fill, MaxInputNameBytes-len(j.Inputs[i].Name))
		j.Inputs[i].Name += strings.Repeat("x", n)
		fill -= n
	}
	if fill != 0 {
		t.Fatal("could not fill bound")
	}
	raw, err = j.encode()
	if err != nil || len(raw) != MaxJournalBytes {
		t.Fatalf("prepared bound: %d %v", len(raw), err)
	}
	if _, err := decodeJournal(raw); err != nil {
		t.Fatal(err)
	}
	writeFile(t, name, raw, 0o600)
	before := snapshot(t, f.dir)
	wantCode(t, cleanupErr(f.root, f.req.Slot(), okRecheck), CodeLimitExceeded)
	assertUnchanged(t, before, snapshot(t, f.dir))
}
