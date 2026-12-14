package receiptpub

import (
	"os"
	"path"
	"strings"
	"testing"
)

// stageOf returns the lane-relative path of the single owned stage.
func stageOf(t *testing.T, f *fixture) string {
	t.Helper()
	entries, err := os.ReadDir(f.abs(f.req.LaneRel))
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if strings.HasPrefix(e.Name(), stagePrefix) {
			return f.req.LaneRel + "/" + e.Name()
		}
	}
	t.Fatal("no stage in the lane")
	return ""
}

// swapDir moves rel aside and creates a fresh directory in its place.
func swapDir(t *testing.T, f *fixture, rel string) {
	t.Helper()
	if err := os.Rename(f.abs(rel), f.abs(rel+"-moved")); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(f.abs(rel), 0o755); err != nil {
		t.Fatal(err)
	}
}

// The pre-link reprove refuses any directory or stage replaced after the
// chains were proved, so a swap during revalidation never installs.
func TestReceiptPubReproveRefusesSwaps(t *testing.T) {
	finalDir := path.Dir(testFinal)
	cases := []struct {
		name   string
		swap   func(t *testing.T, f *fixture)
		reason Reason
	}{
		{"tpatch-replaced", func(t *testing.T, f *fixture) { swapDir(t, f, ".tpatch") }, ReasonDirectoryReplaced},
		{"final-dir-replaced", func(t *testing.T, f *fixture) { swapDir(t, f, finalDir) }, ReasonDirectoryReplaced},
		{"final-ancestor-replaced", func(t *testing.T, f *fixture) { swapDir(t, f, path.Dir(finalDir)) }, ReasonDirectoryReplaced},
		{"lane-replaced", func(t *testing.T, f *fixture) { swapDir(t, f, testLane) }, ReasonDirectoryReplaced},
		{"lane-slug-replaced", func(t *testing.T, f *fixture) { swapDir(t, f, path.Dir(testLane)) }, ReasonDirectoryReplaced},
		{"stage-replaced", func(t *testing.T, f *fixture) {
			stage := stageOf(t, f)
			pinOld(t, f.abs(stage))
			if err := os.Remove(f.abs(stage)); err != nil {
				t.Fatal(err)
			}
			writeFile(t, f.abs(stage), f.req.Final, f.req.FinalMode)
		}, ReasonForeignStage},
		{"stage-hardlinked", func(t *testing.T, f *fixture) {
			if err := os.Link(f.abs(stageOf(t, f)), f.abs("extra-link")); err != nil {
				t.Skipf("hard link unavailable: %v", err)
			}
		}, ReasonForeignStage},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			f := newFixture(t).native()
			_, err := Publish(f.root, f.req, func(ch Check) error {
				if ch == CheckBeforeInstall {
					c.swap(t, f)
				}
				return nil
			})
			if e := wantCode(t, err, CodeConflict); e.Reason != c.reason || e.FinalInstalled {
				t.Fatalf("error %+v, want reason %s", e, c.reason)
			}
			for rel := range snapshot(t, f.dir) {
				if path.Base(rel) == path.Base(testFinal) {
					t.Fatalf("final installed at %s despite the swap", rel)
				}
			}
		})
	}
}

// After the link the installed final must be this publication's inode:
// a same-bytes replacement in the window is not accepted as installed.
func TestReceiptPubPostLinkRecheckRefusesForeignInode(t *testing.T) {
	f := newFixture(t).native()
	boundaryHook = func(point string) error {
		if point == boundaryLinked {
			pinOld(t, f.abs(testFinal))
			if err := os.Remove(f.abs(testFinal)); err != nil {
				t.Fatal(err)
			}
			writeFile(t, f.abs(testFinal), f.req.Final, f.req.FinalMode)
		}
		return nil
	}
	_, err := f.publish()
	if e := wantCode(t, err, CodeConflict); e.Reason != ReasonFinalDiffers {
		t.Fatalf("error %+v", e)
	}
	if _, err := os.Lstat(f.abs(stageOf(t, f))); err != nil {
		t.Fatalf("stage evidence lost: %v", err)
	}
}

// The empty lane directory is removed only while it is still the
// directory that was proved; a replacement is left in place.
func TestReceiptPubLaneRemovalRefusesSwappedLane(t *testing.T) {
	assertSwapped := func(t *testing.T, f *fixture, err error) {
		t.Helper()
		if e := wantCode(t, err, CodeCleanupIncomplete); !e.FinalInstalled {
			t.Fatalf("error %+v", e)
		}
		for _, rel := range []string{testLane, testLane + "-moved"} {
			if info, err := os.Lstat(f.abs(rel)); err != nil || !info.IsDir() {
				t.Fatalf("%s: %v", rel, err)
			}
		}
	}
	t.Run("publish", func(t *testing.T) {
		f := newFixture(t).native()
		boundaryHook = func(point string) error {
			if point == boundaryJournalRemovalSynced {
				swapDir(t, f, testLane)
			}
			return nil
		}
		_, err := f.publish()
		assertSwapped(t, f, err)
	})
	t.Run("cleanup-empty-lane", func(t *testing.T) {
		f := newFixture(t).native()
		f.mustPublish(OutcomeInstalled)
		if err := os.Mkdir(f.abs(testLane), 0o700); err != nil {
			t.Fatal(err)
		}
		if st := f.inspect(); st.Kind != StatePublished || !st.LanePresent {
			t.Fatalf("state %+v", st)
		}
		before := snapshot(t, f.dir)
		err := Cleanup(f.root, f.req.Slot(), func(State) error {
			t.Error("unproved empty lane invoked recheck")
			return nil
		})
		wantCode(t, err, CodeConflict)
		assertUnchanged(t, before, snapshot(t, f.dir))
	})
}

// Owned lane files are removed only while they are still the proved
// inode; a foreign replacement under the same name is preserved.
func TestReceiptPubRemovalRefusesReplacedFile(t *testing.T) {
	for _, c := range []struct {
		name, at string
		target   func(t *testing.T, f *fixture) string
	}{
		{"stage", boundaryInstalledDirSynced, stageOf},
		{"journal", boundaryStageRemovalSynced, func(*testing.T, *fixture) string { return testLane + "/" + journalName }},
	} {
		t.Run(c.name, func(t *testing.T) {
			f := newFixture(t).native()
			foreign := []byte("foreign\n")
			var rel string
			boundaryHook = func(point string) error {
				if point == c.at {
					rel = c.target(t, f)
					pinOld(t, f.abs(rel))
					if err := os.Remove(f.abs(rel)); err != nil {
						t.Fatal(err)
					}
					writeFile(t, f.abs(rel), foreign, 0o600)
				}
				return nil
			}
			_, err := f.publish()
			if e := wantCode(t, err, CodeCleanupIncomplete); !e.FinalInstalled {
				t.Fatalf("error %+v", e)
			}
			if data, err := os.ReadFile(f.abs(rel)); err != nil || string(data) != string(foreign) {
				t.Fatalf("foreign %s not preserved: %q, %v", rel, data, err)
			}
		})
	}
}
