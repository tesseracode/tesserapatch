package receiptpub

import (
	"os"
	"path"
	"testing"
)

// R2 (OL-D110, within ADR-024 A6 scope): cooperating holds exclude only
// cooperating writers. A noncooperating write in the Root.Link
// check-to-use window can expose changed bytes; that is detected, not
// prevented. A post-link mismatch never acknowledges, never advances the
// journal to installed and never rolls back: it reports a conflict,
// preserves the evidence, and every consumer validation refuses.
func TestReceiptPubRepairLinkWindowDetectsDrift(t *testing.T) {
	for _, c := range []struct {
		name   string
		reason Reason
		mutate func(t *testing.T, f *fixture)
		want   func(f *fixture) []byte
	}{
		{"source-bytes", ReasonFinalDiffers, func(t *testing.T, f *fixture) {
			writeFile(t, f.abs(stageOf(t, f)), []byte("uncooperative change"), f.req.FinalMode)
		}, func(*fixture) []byte { return []byte("uncooperative change") }},
		{"source-valid-foreign-envelope", ReasonFinalDiffers, func(t *testing.T, f *fixture) {
			writeFile(t, f.abs(stageOf(t, f)), testRequest(t, testLane, "foreign").Final, f.req.FinalMode)
		}, func(*fixture) []byte { return testRequest(t, testLane, "foreign").Final }},
		{"destination-directory", ReasonUnstable, func(t *testing.T, f *fixture) {
			swapDir(t, f, path.Dir(testFinal))
		}, func(f *fixture) []byte { return f.req.Final }},
	} {
		t.Run(c.name, func(t *testing.T) {
			f := newFixture(t).native()
			var stage string
			linkFault = func() error {
				stage = stageOf(t, f)
				c.mutate(t, f)
				return nil
			}
			_, err := f.publish()
			if e := wantCode(t, err, CodeConflict); e.Reason != c.reason {
				t.Fatalf("error %+v", e)
			}
			resetSeams()
			data, err := os.ReadFile(f.abs(testFinal))
			if err != nil {
				t.Fatal("probe did not expose the primitive limitation:", err)
			}
			// Never rolled back: the linked bytes stay visible.
			if string(data) != string(c.want(f)) {
				t.Fatalf("unexpected visible bytes: %q", data)
			}
			// Never advanced: the journal is still the prepared image.
			raw, err := os.ReadFile(f.abs(testLane + "/" + journalName))
			if err != nil {
				t.Fatal(err)
			}
			j, err := decodeJournal(raw)
			if err != nil || j.Phase != PhasePrepared || j.ReceiptID != f.req.ReceiptID {
				t.Fatalf("journal %+v, %v; want the prepared image", j, err)
			}
			if _, err := os.Lstat(f.abs(stage)); err != nil {
				t.Fatal("stage evidence lost:", err)
			}
			if _, err := os.Lstat(f.abs(testLane + "/" + tempName)); err == nil {
				t.Fatal("an installed journal image was written")
			}
			// Detected: every operation and the consumer entry point refuse
			// without changing anything.
			before := snapshot(t, f.dir)
			if st := f.inspect(); st.Kind != StateConflict {
				t.Fatalf("state %+v", st)
			}
			_, err = ValidateFinal(f.root, f.req.Slot(), Expect{ReceiptID: f.req.ReceiptID, Mode: f.req.FinalMode})
			wantCode(t, err, CodeConflict)
			_, err = ValidateFinal(f.root, f.req.Slot(), Expect{Mode: f.req.FinalMode})
			wantCode(t, err, CodeConflict)
			wantCode(t, cleanupErr(f.root, f.req.Slot(), okRecheck), CodeConflict)
			wantCode(t, DiscardPrepared(f.root, f.req), CodeConflict)
			_, err = f.publish()
			wantCode(t, err, CodeConflict)
			assertUnchanged(t, before, snapshot(t, f.dir))
		})
	}
}

// After an operator resolves the evidence by hand, a self-consistent
// foreign receipt validates only against its own identity: a consumer
// holding an expected receipt ID must pass it.
func TestReceiptPubValidateFinalBindsExpectedID(t *testing.T) {
	f := newFixture(t).native()
	foreign := testRequest(t, testLane, "foreign")
	writeFile(t, f.abs(testFinal), foreign.Final, f.req.FinalMode)
	before := snapshot(t, f.dir)
	_, err := ValidateFinal(f.root, f.req.Slot(), Expect{ReceiptID: f.req.ReceiptID, Mode: f.req.FinalMode})
	if e := wantCode(t, err, CodeConflict); e.Reason != ReasonFinalDiffers {
		t.Fatalf("error %+v", e)
	}
	v, err := ValidateFinal(f.root, f.req.Slot(), Expect{Mode: f.req.FinalMode})
	if err != nil || v.ReceiptID != foreign.ReceiptID {
		t.Fatalf("self-described validation: %+v, %v", v, err)
	}
	assertUnchanged(t, before, snapshot(t, f.dir))
}
