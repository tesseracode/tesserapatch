package cli

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tesseracode/tesserapatch/internal/gitutil"
)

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
	if code == 0 || !strings.Contains(stderr, "first journal barrier") || gitHead(t, root) != head {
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
	if err := os.Chmod(cs.livePath, 0600); err != nil {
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
