package workflow

// Allocation-lifetime acceptance (D47/D53, A5-T117/A5-T123/A5-T124),
// ported from the U16-76 independent review of the frozen first handback:
// every production allocation is admitted (bound) before its first W1
// dependency read, ordinary and triggered executions reach W1/W2/W3, and
// every allocation makes exactly one captured-path cleanup decision, also
// when W1 panics.

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestA5ReviewAllocationLifetime(t *testing.T) {
	for _, arm := range []string{"ordinary", "triggered"} {
		t.Run("A5-T117/"+arm, func(t *testing.T) {
			fx := a5T117Fixture(t, 0, arm == "triggered")
			oldMeta, oldHook := a3NewRootMeta, a3RunStateHook
			defer func() { a3NewRootMeta, a3RunStateHook = oldMeta, oldHook }()
			var st *a3RunState
			var observed, boundAtFirstRead bool
			a3RunStateHook = func(s *a3RunState) { st = s }
			a3NewRootMeta = func() rootMeta {
				m := &a5ScriptMeta{inner: oldMeta()}
				m.onDep = func(string) {
					if !observed && st != nil && len(st.allocs) != 0 {
						observed = true
						a := st.allocs[len(st.allocs)-1]
						boundAtFirstRead = len(a.binding) != 0
					}
				}
				return m
			}
			r := fx.verify("client")
			if r.ExitCode != 0 || st == nil || len(st.allocs) != 1 {
				t.Fatalf("clean single-allocation fixture: exit=%d, state=%v", r.ExitCode, st != nil)
			}
			if arm == "triggered" {
				a5RequireExplained(t, r, "provider", 1, "upgrade@"+fx.iLanding)
			} else if len(r.ClosureExplanations) != 0 {
				t.Fatal("ordinary control acquired an explanation")
			}
			a := st.allocs[0]
			if !observed || !boundAtFirstRead {
				t.Errorf("first W1 dependency read did not follow successful initial binding (observed=%v bound=%v)", observed, boundAtFirstRead)
			}
			if !a.admitted || a.admissionRef != nil || a.w1 == nil || a.w2 == nil || a.w3 == nil {
				t.Errorf("clean execution: admitted=%v ref=%v W1/W2/W3=%v/%v/%v", a.admitted, a.admissionRef, a.w1 != nil, a.w2 != nil, a.w3 != nil)
			}
			if !a.finalized || a.outcome != "prune-completed" {
				t.Errorf("clean owned allocation receipt: finalized=%v outcome=%q", a.finalized, a.outcome)
			}
			if _, err := os.Lstat(a.path); !os.IsNotExist(err) {
				t.Errorf("captured path survives cleanup: %v", err)
			}
		})
	}
	t.Run("A5-T124/W1-panic-unwind", func(t *testing.T) {
		fx := a5T117Fixture(t, 0, false)
		oldMeta, oldHook := a3NewRootMeta, a3RunStateHook
		defer func() { a3NewRootMeta, a3RunStateHook = oldMeta, oldHook }()
		var st *a3RunState
		var m *a5ScriptMeta
		a3RunStateHook = func(s *a3RunState) { st = s }
		a3NewRootMeta = func() rootMeta {
			m = &a5ScriptMeta{inner: oldMeta()}
			m.onDep = func(string) { panic("review-w1-unwind") }
			return m
		}
		defer func() {
			got := recover()
			if got != "review-w1-unwind" || st == nil || len(st.allocs) != 1 {
				t.Fatalf("unexpected unwind: %v (state=%v)", got, st != nil)
			}
			a := st.allocs[0]
			if m.opens != 1 || m.closes != 1 {
				t.Fatalf("phase root: opens=%d closes=%d", m.opens, m.closes)
			}
			_, err := os.Lstat(a.path)
			if !a.finalized || a.outcome != "prune-completed" || !os.IsNotExist(err) {
				t.Errorf("panic did not finalize the owned allocation: finalized=%v outcome=%q lstat=%v", a.finalized, a.outcome, err)
			}
		}()
		fx.verify("client")
	})
	t.Run("A5-T137/share-delete-operands", func(t *testing.T) {
		src := a5ReadAdapterSources(t)
		f := "verify_closure_history_windows.go"
		if bad := a5AdapterGuard(src); len(bad) != 0 {
			t.Fatalf("unmutated adapter sources fail the guard: %v", bad)
		}
		orig := src[f]
		src[f] = strings.Replace(orig, "syscall.FILE_SHARE_READ|syscall.FILE_SHARE_WRITE|syscall.FILE_SHARE_DELETE",
			"syscall.FILE_SHARE_READ|syscall.FILE_SHARE_WRITE", 1)
		if src[f] == orig {
			t.Fatal("source fixture did not match")
		}
		if bad := a5AdapterGuard(src); len(bad) == 0 {
			t.Error("adapter source validator did not require all three share operands")
		}
	})
}

// TestA5ReviewOrdinaryHeadUnconfirmed: an ordinary (non-A3) assessment
// whose captured HEAD cannot be confirmed after arbitration is dropped
// (released D21) and also latches the run (D54 observed instability), so
// a later --all entry cannot attempt A3 after the instability was
// observed. Fixture: released TestOverlapDroppedWhenHeadMoves.
func TestA5ReviewOrdinaryHeadUnconfirmed(t *testing.T) {
	t.Run("A5-T41/ordinary-head-unconfirmed-latches", func(t *testing.T) {
		f, _, _ := overlapAC1(t)
		moved := strings.TrimSpace(mustGit(t, f.root, "commit-tree", "HEAD^{tree}", "-p", "HEAD", "-m", "moved"))
		realGit := mustLookGit(t)
		dir := t.TempDir()
		script := fmt.Sprintf(`#!/bin/sh
%q "$@"; rc=$?
case " $* " in *" diff-index "*)
  if [ ! -f %q ]; then : > %q; %q -C %q update-ref refs/heads/main %s; fi;;
esac
exit $rc
`, realGit, filepath.Join(dir, "done"), filepath.Join(dir, "done"), realGit, f.root, moved)
		if err := os.WriteFile(filepath.Join(dir, "git"), []byte(script), 0o755); err != nil {
			t.Fatal(err)
		}
		t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
		oldHook := a3RunStateHook
		defer func() { a3RunStateHook = oldHook }()
		var st *a3RunState
		a3RunStateHook = func(s *a3RunState) { st = s }
		r := f.verify("parent")
		if _, err := os.Stat(filepath.Join(dir, "done")); err != nil {
			t.Fatal("the shim never saw the compare step")
		}
		if r.OverlapAssessment != nil || len(r.ClosureExplanations) != 0 {
			t.Fatalf("ordinary assessment survived an unconfirmed HEAD: %+v", r.OverlapAssessment)
		}
		if st == nil || st.latch == nil || st.latch.reason != "head-unconfirmed" {
			t.Fatalf("run state %v: want sticky head-unconfirmed latch", st)
		}
		if ref := st.latchRefusal(); ref == nil || ref.token != a3TokContextInvalidated {
			t.Fatalf("later A3 attempt is not refused by the latch: %+v", ref)
		}
	})
}
