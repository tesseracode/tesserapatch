package receiptpub

import (
	"bytes"
	"testing"
)

func TestCorrectionConsumerValidatesJournalBackedFinal(t *testing.T) {
	for _, point := range []string{boundaryLinked, boundaryInstalledDirSynced, boundaryStageRemoved} {
		t.Run(point, func(t *testing.T) {
			f := newFixture(t).native()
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
			v, err := ValidateFinal(f.root, f.req.Slot(), Expect{ReceiptID: f.req.ReceiptID, Mode: f.req.FinalMode})
			if err != nil || !bytes.Equal(v.Final, f.req.Final) {
				t.Fatalf("owned post-final receipt must be readable after validation: %v", err)
			}
			assertFullUnchanged(t, before, mustFullSnapshot(t, f.dir))
		})
	}
}
