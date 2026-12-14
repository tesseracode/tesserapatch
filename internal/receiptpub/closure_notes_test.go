package receiptpub

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"slices"
	"strings"
	"testing"
)

// Drift detected after the final is visible is wrapped under the outer
// durability/cleanup code; ConflictOf exposes it, the detail stops advising
// a rerun, and every later operation refuses or reports the new state.
func TestReceiptPubDriftConflictCause(t *testing.T) {
	intrude := func(t *testing.T, f *fixture) {
		writeFile(t, f.abs(f.req.LaneRel+"/intruder"), []byte("x"), 0o600)
	}
	for _, c := range []struct {
		name, point string
		act         func(*testing.T, *fixture)
		outer       Code
		reason      Reason
		refusesNext bool
	}{
		{"final-synced", boundaryFinalSynced, intrude, CodeUncertainDurability, ReasonForeignEntry, true},
		{"final-dir-synced", boundaryFinalDirSynced, intrude, CodeUncertainDurability, ReasonForeignEntry, true},
		{"installed-dir-synced", boundaryInstalledDirSynced, intrude, CodeCleanupIncomplete, ReasonForeignEntry, true},
		{"stage-removal-synced", boundaryStageRemovalSynced, intrude, CodeCleanupIncomplete, ReasonForeignEntry, true},
		{"lane-recreated", boundaryLaneRemoved, func(t *testing.T, f *fixture) {
			if err := os.Mkdir(f.abs(f.req.LaneRel), 0o700); err != nil {
				t.Fatal(err)
			}
		}, CodeCleanupIncomplete, ReasonDirectoryReplaced, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			f := newFixture(t).native()
			fired := false
			boundaryHook = func(p string) error {
				if p == c.point && !fired {
					fired = true
					c.act(t, f)
				}
				return nil
			}
			_, err := f.publish()
			boundaryHook = nil
			if !fired {
				t.Fatalf("boundary %s not reached", c.point)
			}
			if CodeOf(err) != c.outer {
				t.Fatalf("outer code = %q, want %q: %v", CodeOf(err), c.outer, err)
			}
			if r, ok := ConflictOf(err); !ok || r != c.reason {
				t.Fatalf("ConflictOf = %q/%v, want %q: %v", r, ok, c.reason, err)
			}
			var e *Error
			if !errors.As(err, &e) || strings.Contains(e.Detail, "rerun Cleanup") || !strings.Contains(e.Detail, "Inspect before any rerun") {
				t.Fatalf("detail still advises a rerun: %v", err)
			}
			st := f.inspect()
			cerr := cleanupErr(f.root, f.req.Slot(), planRecheck(f))
			_, perr := f.publish()
			if c.refusesNext {
				if st.Kind != StateConflict || st.Reason != c.reason {
					t.Errorf("Inspect = %s/%s", st.Kind, st.Reason)
				}
				for _, later := range []error{cerr, perr} {
					if CodeOf(later) != CodeConflict || ReasonOf(later) != c.reason {
						t.Errorf("later operation = %v", later)
					}
				}
				return
			}
			// The recreated lane is a new, empty, unjournaled directory: a
			// non-blocking diagnostic, never removed by name.
			if st.Kind != StatePublished || !slices.Equal(diagCodes(st.Diagnostics), []DiagnosticCode{DiagnosticEmptyLane}) {
				t.Errorf("Inspect = %+v", st)
			}
			if cerr != nil || perr != nil {
				t.Errorf("Cleanup = %v, rerun = %v", cerr, perr)
			}
			if _, err := os.Lstat(f.abs(f.req.LaneRel)); err != nil {
				t.Errorf("empty lane removed: %v", err)
			}
		})
	}

	t.Run("resume-restore", func(t *testing.T) {
		f := newFixture(t).native()
		pending(t, f)
		fired := false
		fsyncFault = func(target string) error {
			if target == syncNewDir && !fired {
				fired = true
				intrude(t, f)
			}
			return nil
		}
		_, err := Resume(f.root, f.req, okRevalidate)
		fsyncFault = nil
		if !fired {
			t.Fatal("fsync hook not reached")
		}
		if CodeOf(err) != CodeConflict || ReasonOf(err) != ReasonForeignEntry {
			t.Fatalf("Resume = %v, want conflict/foreign-entry", err)
		}
		if _, err := os.Lstat(f.abs(testFinal)); !errors.Is(err, fs.ErrNotExist) {
			t.Error("final exposed after a restore conflict")
		}
		if st := f.inspect(); st.Kind != StateConflict || st.Reason != ReasonForeignEntry {
			t.Errorf("Inspect = %s/%s", st.Kind, st.Reason)
		}
	})

	t.Run("plain-failures-keep-rerun-advice", func(t *testing.T) {
		for _, err := range []error{incomplete(errors.New("eio"), "sync"), uncertain(errors.New("eio"), "sync")} {
			if _, ok := ConflictOf(err); ok {
				t.Errorf("plain failure reported as conflict: %v", err)
			}
			if strings.Contains(err.Error(), "Inspect before any rerun") {
				t.Errorf("plain failure lost its advice: %v", err)
			}
		}
		if !strings.Contains(incomplete(errors.New("eio"), "sync").Error(), "rerun Cleanup") {
			t.Error("plain cleanup failure lost its rerun advice")
		}
		if _, ok := ConflictOf(nil); ok {
			t.Error("nil reported as conflict")
		}
		wrapped := fmt.Errorf("outer: %w", &Error{Code: CodeIO, Err: &Error{Code: CodeConflict, Reason: ReasonAliases}})
		if r, ok := ConflictOf(wrapped); !ok || r != ReasonAliases {
			t.Errorf("ConflictOf(nested) = %q/%v", r, ok)
		}
	})
}

// Drift seen before the final is synchronized refuses as a direct conflict
// without any final fsync (kills dropping the pre-sync checks).
func TestReceiptPubPreSyncDriftRefusesBeforeFinalSync(t *testing.T) {
	t.Run("link-window-foreign-lane-entry", func(t *testing.T) {
		f := newFixture(t).native()
		linkFault = func() error {
			writeFile(t, f.abs(f.req.LaneRel+"/intruder"), []byte("x"), 0o600)
			return nil
		}
		var syncs []string
		fsyncFault = func(target string) error { syncs = append(syncs, target); return nil }
		_, err := f.publish()
		linkFault, fsyncFault = nil, nil
		if CodeOf(err) != CodeConflict || ReasonOf(err) != ReasonForeignEntry || slices.Contains(syncs, syncFinal) {
			t.Errorf("err = %v, final synced = %v", err, slices.Contains(syncs, syncFinal))
		}
	})
	t.Run("after-install-callback-directory", func(t *testing.T) {
		f := newFixture(t).native()
		var syncs []string
		fsyncFault = func(target string) error { syncs = append(syncs, target); return nil }
		_, err := Publish(f.root, f.req, func(c Check) error {
			if c == CheckAfterInstall {
				swapDir(t, f, path.Dir(testFinal))
			}
			return nil
		})
		fsyncFault = nil
		if CodeOf(err) != CodeConflict || slices.Contains(syncs, syncFinal) {
			t.Errorf("err = %v, final synced = %v", err, slices.Contains(syncs, syncFinal))
		}
	})
}

// The exact-spelling scan accepts a directory of exactly limit entries and
// refuses limit+1 entries, at a non-multiple and a multiple of the batch.
func TestReceiptPubExactNameScanBound(t *testing.T) {
	if exactNameScanLimit != 65536 {
		t.Fatalf("scan limit = %d", exactNameScanLimit)
	}
	for _, limit := range []int{300, 512} {
		t.Run(fmt.Sprint(limit), func(t *testing.T) {
			dir := t.TempDir()
			writeFile(t, dir+"/target", nil, 0o600)
			for i := 1; i < limit; i++ {
				writeFile(t, fmt.Sprintf("%s/pad-%06d", dir, i), nil, 0o600)
			}
			root, err := os.OpenRoot(dir)
			if err != nil {
				t.Fatal(err)
			}
			defer root.Close()
			if err := exactNameBounded(root, "target", "d/target", limit); err != nil {
				t.Fatalf("%d entries refused: %v", limit, err)
			}
			if err := exactNameBounded(root, "absent", "d/absent", limit); !errors.Is(err, fs.ErrNotExist) {
				t.Fatalf("absent name = %v", err)
			}
			writeFile(t, dir+"/pad-extra", nil, 0o600)
			err = exactNameBounded(root, "target", "d/target", limit)
			if p, ok := conflictFrom(err); !ok || p.reason != ReasonSpelling || !strings.Contains(p.path, "entry scan limit") {
				t.Fatalf("%d entries = %v, want spelling scan-limit refusal", limit+1, err)
			}
		})
	}
}
