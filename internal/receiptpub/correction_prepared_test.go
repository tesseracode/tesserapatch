package receiptpub

import (
	"bytes"
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/tesseracode/tesserapatch/internal/recipereceipt"
)

func TestReceiptPubReadPreparedCorrection(t *testing.T) {
	for _, point := range []string{boundaryPreparedLinked, boundaryPreparedDirSynced} {
		t.Run(point, func(t *testing.T) {
			f := newFixture(t).native()
			f.req.Kind = string(recipereceipt.KindSameByteBindingCorrection)
			f.req.FinalRel = ".tpatch/features/" + testSlug + "/artifacts/identity-receipts/" + f.req.Kind + "/1.json"
			f.req.Final, f.req.ReceiptID = buildFinal(t, testSlug, f.req.Kind, "caller must decode the correction payload")
			boundaryHook = func(p string) error {
				if p == point {
					return errInjected
				}
				return nil
			}
			if _, err := f.publish(); err == nil {
				t.Fatal("injection did not fire")
			}
			resetSeams()
			before := mustFullSnapshot(t, f.dir)
			want := Expect{ReceiptID: f.req.ReceiptID, Mode: f.req.FinalMode}
			first, err := ReadPreparedCorrection(f.root, f.req.Slot(), want)
			if err != nil || first.State.Kind != StatePending || !first.State.StagePresent || !bytes.Equal(first.Stage, f.req.Final) {
				t.Fatalf("owned read: %+v %v", first, err)
			}
			second, err := ReadPreparedCorrection(f.root, f.req.Slot(), want)
			if err != nil || !reflect.DeepEqual(first, second) {
				t.Fatalf("unstable observation: %+v %v", second, err)
			}
			for _, bad := range []Expect{
				{ReceiptID: "ir_" + strings.Repeat("0", 64), Mode: f.req.FinalMode},
				{ReceiptID: f.req.ReceiptID, Mode: 0o600},
				{Mode: f.req.FinalMode},
			} {
				if _, err := ReadPreparedCorrection(f.root, f.req.Slot(), bad); err == nil {
					t.Fatalf("accepted expectation %+v", bad)
				}
			}
			assertFullUnchanged(t, before, mustFullSnapshot(t, f.dir))
			first.Stage[0] = 'x'
			if bytes.Equal(first.Stage, second.Stage) {
				t.Fatal("stage data aliases another observation")
			}
			if err := os.Remove(f.abs(f.req.LaneRel + "/" + stageNameFor(f.req.ReceiptID))); err != nil {
				t.Fatal(err)
			}
			before = mustFullSnapshot(t, f.dir)
			missing, err := ReadPreparedCorrection(f.root, f.req.Slot(), want)
			if err != nil || missing.State.StagePresent || missing.Stage != nil || missing.State.Journal == nil {
				t.Fatalf("missing stage invented data or lost ownership: %+v %v", missing, err)
			}
			assertFullUnchanged(t, before, mustFullSnapshot(t, f.dir))
		})
	}
}

func TestReceiptPubDiscardPreparedCorrectionBindsObservation(t *testing.T) {
	for _, change := range []string{"none", "journal replacement", "not correction"} {
		t.Run(change, func(t *testing.T) {
			f := newFixture(t).native()
			f.req.Kind = string(recipereceipt.KindSameByteBindingCorrection)
			f.req.FinalRel = ".tpatch/features/" + testSlug + "/artifacts/identity-receipts/" + f.req.Kind + "/1.json"
			f.req.Final, f.req.ReceiptID = buildFinal(t, testSlug, f.req.Kind, "caller must decode the correction payload")
			boundaryHook = func(p string) error {
				if p == boundaryPreparedDirSynced {
					return errInjected
				}
				return nil
			}
			if _, err := f.publish(); err == nil {
				t.Fatal("injection did not fire")
			}
			resetSeams()
			reviewed, err := ReadPreparedCorrection(f.root, f.req.Slot(), Expect{ReceiptID: f.req.ReceiptID, Mode: f.req.FinalMode})
			if err != nil {
				t.Fatal(err)
			}
			req := f.req
			switch change {
			case "none":
				if err := DiscardPreparedCorrection(f.root, req, reviewed); err != nil {
					t.Fatal(err)
				}
				if _, err := os.Lstat(f.abs(req.LaneRel)); !os.IsNotExist(err) {
					t.Fatalf("reviewed transaction was not discarded: %v", err)
				}
				return
			case "journal replacement":
				rel := f.abs(req.LaneRel + "/" + journalName)
				data, err := os.ReadFile(rel)
				if err != nil {
					t.Fatal(err)
				}
				info, err := os.Stat(rel)
				if err != nil {
					t.Fatal(err)
				}
				if err := os.Rename(rel, f.abs("preserved-journal")); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(rel, data, info.Mode().Perm()); err != nil {
					t.Fatal(err)
				}
			case "not correction":
				req.Kind = string(recipereceipt.KindManualRecipeAcceptance)
			}
			before := mustFullSnapshot(t, f.dir)
			err = DiscardPreparedCorrection(f.root, req, reviewed)
			if change == "not correction" {
				if CodeOf(err) != CodeUsage {
					t.Fatalf("non-correction request: %v", err)
				}
			} else if reason, ok := ConflictOf(err); !ok || reason != ReasonJournalMismatch {
				t.Fatalf("replacement was not refused as a conflict: %v", err)
			}
			assertFullUnchanged(t, before, mustFullSnapshot(t, f.dir))
		})
	}
}
