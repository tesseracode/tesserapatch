package receiptpub

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func reviewTrace() *[]string {
	var events []string
	fsyncFault = func(name string) error {
		events = append(events, "sync:"+name)
		return nil
	}
	boundaryHook = func(name string) error {
		events = append(events, name)
		return nil
	}
	return &events
}

func reviewOrder(t *testing.T, events []string, needed, before string) {
	t.Helper()
	t.Logf("retry trace: %v", events)
	at := slices.Index(events, before)
	if at < 0 || !slices.Contains(events[:at], "sync:"+needed) {
		t.Errorf("missing sync %s before %s", needed, before)
	}
}

func TestReceiptPubReviewerResumeRestoresPreparedSync(t *testing.T) {
	f := newFixture(t).native()
	fsyncFault = failAt(syncPreparedDir)
	_, err := f.publish()
	wantCode(t, err, CodeIO)
	tr := reviewTrace()
	if _, err := Resume(f.root, f.req, okRevalidate); err != nil {
		t.Fatal(err)
	}
	reviewOrder(t, *tr, syncPreparedDir, boundaryLinked)
}

func TestReceiptPubReviewerCleanupRestoresStageSync(t *testing.T) {
	f := newFixture(t).native()
	fsyncFault = failAt(syncStageRemoval)
	_, err := f.publish()
	wantCode(t, err, CodeCleanupIncomplete)
	tr := reviewTrace()
	if err := cleanupErr(f.root, f.req.Slot(), okRecheck); err != nil {
		t.Fatal(err)
	}
	reviewOrder(t, *tr, syncStageRemoval, boundaryJournalRemoved)
}

func TestReceiptPubReviewerCleanupRestoresInstalledSync(t *testing.T) {
	f := newFixture(t).native()
	fsyncFault = failAt(syncInstalledDir)
	_, err := f.publish()
	wantCode(t, err, CodeCleanupIncomplete)
	tr := reviewTrace()
	if err := cleanupErr(f.root, f.req.Slot(), okRecheck); err != nil {
		t.Fatal(err)
	}
	reviewOrder(t, *tr, syncInstalledDir, boundaryStageRemoved)
}

func TestReceiptPubReviewerRetryRestoresFinalParentSync(t *testing.T) {
	f := newFixture(t).native()
	finalParent := filepath.Dir(filepath.Dir(f.abs(testFinal)))
	for _, path := range []string{finalParent, f.abs(testLane)} {
		if err := os.MkdirAll(path, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	fsyncFault = failAt(syncNewDirParent)
	_, err := f.publish()
	wantCode(t, err, CodeIO)
	tr := reviewTrace()
	f.mustPublish(OutcomeInstalled)
	reviewOrder(t, *tr, syncNewDirParent, boundaryLinked)
}
