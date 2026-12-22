package cli

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/tesseracode/tesserapatch/internal/gitutil"
)

func prepareLandPublication(t *testing.T, cs *crashState) *gitutil.IndexTransaction {
	t.Helper()
	body, err := os.ReadFile(cs.retainedPath)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(cs.journalPath); err != nil {
		t.Fatal(err)
	}
	tx, err := gitutil.BeginIndexTransactionAt(cs.repoRoot, cs.retainedPath)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := tx.Close(); err != nil {
			t.Error(err)
		}
	})
	if err := tx.UpdateScratch(func() error { return os.WriteFile(cs.retainedPath, body, 0600) }); err != nil {
		t.Fatal(err)
	}
	if err := tx.LockLive(); err != nil {
		t.Fatal(err)
	}
	return tx
}

func TestLandLastRenameGuard(t *testing.T) {
	for _, flow := range []string{"normal", "recovery"} {
		for _, change := range []string{"lock", "live", "retained"} {
			t.Run(flow+"/"+change, func(t *testing.T) {
				cs := buildCrashState(t, false)
				publish := func() error { return recoverLand(cs.repoRoot, cs.slug, noWarn) }
				if flow == "normal" {
					tx := prepareLandPublication(t, cs)
					if err := writeLandJournal(cs.repoRoot, cs.slug, tx, cs.preHead); err != nil {
						t.Fatal(err)
					}
					if err := refreshLandJournalAfterCommit(cs.repoRoot, cs.slug, tx, landPhaseFailed); err != nil {
						t.Fatal(err)
					}
					publish = tx.PublishLocked
				}
				want := cs.livePre
				called := false
				gitutil.SetPublishRenameHookForTest(func(path string) error {
					if path != cs.livePath {
						return nil
					}
					called = true
					switch change {
					case "lock":
						if err := os.Rename(cs.lockPath, cs.lockPath+".old"); err != nil {
							t.Fatal(err)
						}
						if err := os.WriteFile(cs.lockPath, []byte("foreign"), 0600); err != nil {
							t.Fatal(err)
						}
					case "live":
						want = []byte("concurrent index")
						if err := os.WriteFile(path, want, 0600); err != nil {
							t.Fatal(err)
						}
					case "retained":
						if err := os.Remove(cs.retainedPath); err != nil {
							t.Fatal(err)
						}
					}
					return nil
				})
				defer gitutil.SetPublishRenameHookForTest(nil)
				if err := publish(); err == nil || !called || !strings.Contains(err.Error(), change) {
					t.Fatalf("guard: %v (hook=%t)", err, called)
				}
				if b, err := os.ReadFile(cs.livePath); err != nil || !bytes.Equal(b, want) {
					t.Fatalf("live index overwritten: %v", err)
				}
				if _, err := os.Stat(cs.journalPath); err != nil {
					t.Fatal(err)
				}
				if _, err := os.Stat(cs.retainedPath); change != "retained" && err != nil {
					t.Fatal(err)
				}
				if change == "lock" {
					if b, err := os.ReadFile(cs.lockPath); err != nil || string(b) != "foreign" {
						t.Fatalf("foreign lock %q: %v", b, err)
					}
				}
			})
		}
	}
}

func TestLandMissingStagedEvidence(t *testing.T) {
	for _, step := range []string{"create", "refresh", "publish", "sync"} {
		t.Run(step, func(t *testing.T) {
			cs := buildCrashState(t, false)
			tx := prepareLandPublication(t, cs)
			create := func() error { return writeLandJournal(cs.repoRoot, cs.slug, tx, cs.preHead) }
			refresh := func() error { return refreshLandJournalAfterCommit(cs.repoRoot, cs.slug, tx, landPhaseFailed) }
			run := create
			if step == "refresh" || step == "publish" {
				if err := create(); err != nil {
					t.Fatal(err)
				}
				run = refresh
				if step == "publish" {
					if err := refresh(); err != nil {
						t.Fatal(err)
					}
					run = tx.PublishLocked
				}
			}
			before, readErr := os.ReadFile(cs.journalPath)
			if step == "sync" {
				old := syncLandAlternate
				defer func() { syncLandAlternate = old }()
				syncLandAlternate = func(*gitutil.IndexTransaction) error { return errors.New("normal retained barrier") }
			} else if err := os.Remove(cs.retainedPath); err != nil {
				t.Fatal(err)
			}
			if err := run(); err == nil || !strings.Contains(err.Error(), "retained") || step == "sync" && !strings.Contains(err.Error(), "normal retained barrier") {
				t.Fatalf("%s: %v", step, err)
			}
			after, err := os.ReadFile(cs.journalPath)
			if os.IsNotExist(err) != os.IsNotExist(readErr) || !bytes.Equal(before, after) {
				t.Fatalf("journal changed: %v", err)
			}
			if b, err := os.ReadFile(cs.livePath); err != nil || !bytes.Equal(b, cs.livePre) {
				t.Fatalf("live changed: %v", err)
			}
		})
	}
}

func TestLandRealPublishBarrierRetry(t *testing.T) {
	for _, flow := range []string{"normal", "recovery"} {
		t.Run(flow, func(t *testing.T) {
			cs := buildCrashState(t, false)
			if runtime.GOOS != "windows" {
				// Do not depend on the test runner's umask.
				if err := os.Chmod(cs.livePath, 0644); err != nil {
					t.Fatal(err)
				}
				mutateJournal(t, cs, func(j *landJournal) { j.LiveIndexPre.Mode = 0644 })
			}
			publish := func() error { return recoverLand(cs.repoRoot, cs.slug, noWarn) }
			if flow == "normal" {
				tx := prepareLandPublication(t, cs)
				if err := tx.UpdateScratch(func() error { return os.Chmod(cs.retainedPath, 0600) }); err != nil {
					t.Fatal(err)
				}
				if err := writeLandJournal(cs.repoRoot, cs.slug, tx, cs.preHead); err != nil {
					t.Fatal(err)
				}
				publish = tx.PublishLocked
			} else if runtime.GOOS == "windows" {
				// Windows reports writable files as 0666. A read-only
				// retained pre-commit snapshot gives distinct actual modes.
				if err := os.Chmod(cs.retainedPath, 0400); err != nil {
					t.Fatal(err)
				}
				state, err := journalFileIdentity(cs.retainedPath)
				if err != nil {
					t.Fatal(err)
				}
				mutateJournal(t, cs, func(j *landJournal) { j.RetainedPre = state })
			}
			j, err := readLandJournal(cs.repoRoot, cs.slug)
			if err != nil || j == nil {
				t.Fatalf("journal: %v", err)
			}
			if j.LiveIndexPre.Mode == j.RetainedPre.Mode && (runtime.GOOS != "windows" || flow == "recovery") {
				t.Fatal("fixture needs distinct modes")
			}
			gitutil.SetPublishDirSyncHookForTest(func(path string) error {
				if path == cs.livePath {
					return errors.New("installed barrier")
				}
				return nil
			})
			defer gitutil.SetPublishDirSyncHookForTest(nil)
			if err := publish(); err == nil || !strings.Contains(err.Error(), "installed barrier") {
				t.Fatalf("first publish: %v", err)
			}
			state, err := journalFileIdentity(cs.livePath)
			if err != nil || state.SHA256 != j.RetainedPre.SHA256 || state.Mode != j.LiveIndexPre.Mode {
				t.Fatalf("installed: %+v %v", state, err)
			}
			gitutil.SetPublishRenameHookForTest(func(string) error { t.Fatal("rewrote postimage"); return nil })
			defer gitutil.SetPublishRenameHookForTest(nil)
			if err := recoverLand(cs.repoRoot, cs.slug, noWarn); err != nil {
				t.Fatal(err)
			}
			for _, path := range []string{cs.journalPath, cs.retainedPath, cs.lockPath} {
				if _, err := os.Stat(path); !os.IsNotExist(err) {
					t.Fatalf("residue %s: %v", path, err)
				}
			}
		})
	}
}

func TestLandInterruptedRecoveryRefusesNewLock(t *testing.T) {
	cs := buildCrashState(t, false)
	lock, err := acquireRecoveryLock(cs.livePath)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := lock.release(); err != nil {
			t.Error(err)
		}
	}()
	if err := recoverLand(cs.repoRoot, cs.slug, noWarn); err == nil || !strings.Contains(err.Error(), "belongs to another process") || !strings.Contains(err.Error(), "second interruption") {
		t.Fatalf("retry: %v", err)
	}
	if err := lock.check(); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{cs.journalPath, cs.retainedPath} {
		if _, err := os.Stat(path); err != nil {
			t.Fatal(err)
		}
	}
}

func TestLandAbsentJournalDirectory(t *testing.T) {
	root := t.TempDir()
	if err := recoverLand(root, "demo", noWarn); err != nil {
		t.Fatal(err)
	}
	if err := clearLandJournal(root, "demo"); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("unconfirmed cleanup: %v", err)
	}
	if _, err := os.Stat(landJournalDir(root)); !os.IsNotExist(err) {
		t.Fatalf("journal directory created: %v", err)
	}
}

func TestLandFirstJournalAbortOwnership(t *testing.T) {
	for _, change := range []string{"parent", "identical-file", "ordinary"} {
		t.Run(change, func(t *testing.T) {
			root, slug := setupNestedWorktreeFixture(t)
			if _, stderr, code := runCmdWithError("apply", "--path", root, slug, "--mode", "done"); code != 0 {
				t.Fatal(stderr)
			}
			head := gitHead(t, root)
			dir := landJournalDir(root)
			scratch := retainedIndexAbs(root, slug)
			var foreign []byte
			called := false
			gitutil.SetPublishRenameHookForTest(func(path string) error {
				if filepath.Base(path) != slug+".json" {
					return nil
				}
				called = true
				switch change {
				case "ordinary":
					return errors.New("ordinary journal abort")
				case "parent":
					if err := os.Rename(dir, dir+".original"); err != nil {
						t.Fatal(err)
					}
					if err := os.Mkdir(dir, 0700); err != nil {
						t.Fatal(err)
					}
					foreign = []byte("foreign replacement")
				case "identical-file":
					body, err := os.ReadFile(scratch)
					if err != nil {
						t.Fatal(err)
					}
					foreign = body
					info, err := os.Stat(scratch)
					if err != nil {
						t.Fatal(err)
					}
					if err := os.Rename(scratch, scratch+".original"); err != nil {
						t.Fatal(err)
					}
					if err := os.WriteFile(scratch, body, 0600); err != nil {
						t.Fatal(err)
					}
					return os.Chmod(scratch, info.Mode().Perm())
				}
				return os.WriteFile(scratch, foreign, 0600)
			})
			defer gitutil.SetPublishRenameHookForTest(nil)
			_, stderr, code := runCmdWithError("land", "--path", root, slug, "--files", "README.md,internal/example.go")
			if !called || code == 0 || gitHead(t, root) != head {
				t.Fatalf("expected abort before commit: %s", stderr)
			}
			for _, p := range []string{landJournalPath(root, slug), liveIndexPath(t, root) + ".lock"} {
				if _, err := os.Stat(p); !os.IsNotExist(err) {
					t.Fatalf("unexpected residue %s: %v", p, err)
				}
			}
			got, err := os.ReadFile(scratch)
			if change == "ordinary" {
				if !os.IsNotExist(err) || !strings.Contains(stderr, "ordinary journal abort") || strings.Contains(stderr, "scratch alternate index failed") {
					t.Fatalf("ordinary cleanup: %v; %s", err, stderr)
				}
			} else if err != nil || !bytes.Equal(got, foreign) || !strings.Contains(stderr, "cannot prove scratch ownership") {
				t.Fatalf("replacement not protected: %v; %s", err, stderr)
			}
		})
	}
}

func TestLandLegacyAbsentPreimageMode(t *testing.T) {
	j := &landJournal{RetainedPre: landJournalFileState{Exists: true, SHA256: "same", Mode: 0600}}
	legacy := j.RetainedPre
	legacy.Mode = 0644
	if classifyLive(j, legacy) != liveDivergent || classifyLive(j, j.RetainedPre) != livePostimage || classifyLive(j, landJournalFileState{}) != livePreimage {
		t.Fatal("absent-preimage recovery must not guess a legacy publication mode")
	}
}

func TestLandFirstJournalBarrierStopsCommit(t *testing.T) {
	root, slug := setupNestedWorktreeFixture(t)
	if _, stderr, code := runCmdWithError("apply", "--path", root, slug, "--mode", "done"); code != 0 {
		t.Fatal(stderr)
	}
	head := gitHead(t, root)
	gitutil.SetPublishDirSyncHookForTest(func(path string) error {
		if filepath.Base(path) == slug+".json" {
			return errors.New("first journal barrier")
		}
		return nil
	})
	defer gitutil.SetPublishDirSyncHookForTest(nil)
	_, stderr, code := runCmdWithError("land", "--path", root, slug, "--files", "README.md,internal/example.go")
	if code == 0 || !strings.Contains(stderr, "first journal barrier") || !strings.Contains(stderr, "No commit attempted") || gitHead(t, root) != head {
		t.Fatalf("commit not stopped: %s", stderr)
	}
	j, err := readLandJournal(root, slug)
	if err != nil || j == nil {
		t.Fatalf("missing journal: %v", err)
	}
	got, err := journalFileIdentity(retainedIndexAbs(root, slug))
	if err != nil || !got.Exists || !got.matches(j.RetainedPre) {
		t.Fatalf("lost retained evidence: %v", err)
	}
	if _, err := os.Stat(liveIndexPath(t, root) + ".lock"); !os.IsNotExist(err) {
		t.Fatalf("lock residue: %v", err)
	}
}

func TestLandCleanupBarriers(t *testing.T) {
	old := landDirectorySync
	defer func() { landDirectorySync = old }()
	denied := errors.New("cleanup barrier")
	for _, stop := range []int{1, 2} {
		root := t.TempDir()
		if err := os.MkdirAll(landJournalDir(root), 0700); err != nil {
			t.Fatal(err)
		}
		j, r := landJournalPath(root, "demo"), retainedIndexAbs(root, "demo")
		for _, p := range []string{j, r} {
			if err := os.WriteFile(p, []byte("evidence"), 0600); err != nil {
				t.Fatal(err)
			}
		}
		calls := 0
		landDirectorySync = func(d *gitutil.IndexDirectory) error {
			calls++
			if _, err := os.Stat(j); !os.IsNotExist(err) {
				t.Fatalf("journal still present: %v", err)
			}
			_, err := os.Stat(r)
			if calls == 1 && err != nil || calls == 2 && !os.IsNotExist(err) {
				t.Fatalf("retained at barrier %d: %v", calls, err)
			}
			if calls == stop {
				return denied
			}
			return old(d)
		}
		if err := clearLandJournal(root, "demo"); !errors.Is(err, denied) || calls != stop {
			t.Fatalf("barrier %d: %v (%d calls)", stop, err, calls)
		}
		if _, err := os.Stat(r); stop == 1 && err != nil {
			t.Fatalf("lost evidence: %v", err)
		}
	}
}

func TestRecoverLandPostimageRequiresBarrier(t *testing.T) {
	cs := buildCrashState(t, false)
	body, err := os.ReadFile(cs.retainedPath)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(cs.livePath, body, 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(cs.livePath, cs.liveMode); err != nil {
		t.Fatal(err)
	}
	old := landDirectorySync
	defer func() { landDirectorySync = old }()
	landDirectorySync = func(*gitutil.IndexDirectory) error { return errors.New("live barrier") }
	if err := recoverLand(cs.repoRoot, cs.slug, noWarn); err == nil || !strings.Contains(err.Error(), "live barrier") {
		t.Fatalf("postimage: %v", err)
	}
	for _, path := range []string{cs.journalPath, cs.retainedPath} {
		if _, err := os.Stat(path); err != nil {
			t.Fatal(err)
		}
	}
	landDirectorySync = old
	if err := recoverLand(cs.repoRoot, cs.slug, noWarn); err != nil {
		t.Fatal(err)
	}
}

func TestRecoverLandSyncBeforeIdentityRefresh(t *testing.T) {
	cs := buildCrashState(t, false)
	cmd := exec.Command("git", "-c", "commit.gpgsign=false", "commit", "-m", "land\n\nTpatch-Feature: "+cs.slug)
	cmd.Dir = cs.repoRoot
	cmd.Env = append(os.Environ(), "GIT_INDEX_FILE="+cs.retainedPath)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%s: %v", out, err)
	}
	mutateJournal(t, cs, func(j *landJournal) { j.RetainedPre.SHA256 = strings.Repeat("0", 64) })
	before, err := os.ReadFile(cs.journalPath)
	if err != nil {
		t.Fatal(err)
	}
	old := landRetainedSync
	defer func() { landRetainedSync = old }()
	landRetainedSync = func(*gitutil.IndexDirectory, string) error { return errors.New("retained barrier") }
	if err := recoverLand(cs.repoRoot, cs.slug, noWarn); err == nil || !strings.Contains(err.Error(), "retained barrier") {
		t.Fatalf("refresh: %v", err)
	}
	if b, err := os.ReadFile(cs.journalPath); err != nil || !bytes.Equal(b, before) {
		t.Fatalf("journal changed: %v", err)
	}
	if b, err := os.ReadFile(cs.livePath); err != nil || !bytes.Equal(b, cs.livePre) {
		t.Fatalf("live changed: %v", err)
	}
	landRetainedSync = old
	if err := recoverLand(cs.repoRoot, cs.slug, noWarn); err != nil {
		t.Fatal(err)
	}
}

func TestLandRecoverySentinelFailures(t *testing.T) {
	for _, step := range []string{"nonce", "write", "sync", "close", "compound"} {
		t.Run(step, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "index")
			primary, secondary := errors.New("sentinel failure"), errors.New("close failure")
			nonce, write, sync, closeFile := newRecoveryNonce, writeRecoverySentinel, syncRecoverySentinel, closeRecoverySentinel
			defer func() {
				newRecoveryNonce, writeRecoverySentinel, syncRecoverySentinel, closeRecoverySentinel = nonce, write, sync, closeFile
			}()
			switch step {
			case "nonce":
				newRecoveryNonce = func() (string, error) { return "", primary }
			case "write":
				writeRecoverySentinel = func(*os.File, string) (int, error) { return 0, primary }
			case "sync":
				syncRecoverySentinel = func(*os.File) error { return primary }
			case "close":
				closeRecoverySentinel = func(f *os.File) error { return errors.Join(f.Close(), primary) }
			case "compound":
				syncRecoverySentinel = func(*os.File) error { return primary }
				closeRecoverySentinel = func(f *os.File) error {
					if err := f.Close(); err != nil {
						t.Fatal(err)
					}
					if err := os.Rename(f.Name(), f.Name()+".old"); err != nil {
						t.Fatal(err)
					}
					if err := os.WriteFile(f.Name(), []byte("foreign"), 0600); err != nil {
						t.Fatal(err)
					}
					return secondary
				}
			}
			lock, err := acquireRecoveryLock(path)
			if lock != nil || !errors.Is(err, primary) {
				t.Fatalf("lost %s error: %v", step, err)
			}
			b, rerr := os.ReadFile(path + ".lock")
			if step == "compound" {
				if !errors.Is(err, secondary) || !strings.Contains(err.Error(), "left untouched") || rerr != nil || string(b) != "foreign" {
					t.Fatalf("compound: %v; lock %q: %v", err, b, rerr)
				}
			} else if !os.IsNotExist(rerr) {
				t.Fatalf("lock residue: %v", rerr)
			}
		})
	}
}
