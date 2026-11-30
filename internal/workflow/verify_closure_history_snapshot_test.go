package workflow

// A5-T41 / A5-T42: D54's publishing finalize after arbitration. HEAD
// moving gives R30; X's status or generations changing gives R20. Both
// fail V7/V8/V10 with snapshot-unstable and publish nothing.

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func a5SnapshotRun(t *testing.T, mutate func(fx *a5Fixture)) (*a5Fixture, *VerifyReport, *a3RunState) {
	t.Helper()
	oldMeta, oldHook := a3NewRootMeta, a3RunStateHook
	defer func() { a3NewRootMeta, a3RunStateHook = oldMeta, oldHook }()
	var st *a3RunState
	a3RunStateHook = func(s *a3RunState) { st = s }
	fx, slug := a5OneExplained(t)
	fired := false
	a3NewRootMeta = func() rootMeta {
		m := &a5ScriptMeta{inner: oldMeta()}
		m.onClose = func(k int) error {
			// W2 closed: arbitration (the provisional skip) is done.
			if k == 2 && !fired {
				fired = true
				mutate(fx)
			}
			return nil
		}
		return m
	}
	r := fx.verify(slug)
	if !fired || st == nil {
		t.Fatalf("injection point not reached (fired=%v)", fired)
	}
	return fx, r, st
}

func a5RequireWithdrawn(t *testing.T, r *VerifyReport, rem string) {
	t.Helper()
	if r.ExitCode == 0 || r.FailedAt != FailedAtSnapshotUnstable {
		t.Fatalf("exit=%d failed_at=%q, want snapshot-unstable", r.ExitCode, r.FailedAt)
	}
	if len(r.ClosureExplanations) != 0 || r.OverlapAssessment != nil {
		t.Fatalf("published after instability: %+v %+v", r.ClosureExplanations, r.OverlapAssessment)
	}
	if _, ok := advisoryByCode(r, AdvisoryExplainedByRecordedLandings); ok {
		t.Fatal("explained-by-recorded-landings warning after instability")
	}
	for _, id := range []string{CheckRecipeReplayClean, CheckPostApplyPatchReplayClean, CheckWriteFilePreimageFresh} {
		c := checkByID(t, r, id)
		if c.Passed || c.Skipped || !strings.Contains(c.Remediation, rem) {
			t.Fatalf("%s: passed=%v skipped=%v remediation %q, want %q", id, c.Passed, c.Skipped, c.Remediation, rem)
		}
	}
}

func TestA5ClosureRowsSnapshot(t *testing.T) {
	t.Run("A5-T41/head-moves-after-arbitration", func(t *testing.T) {
		var captured string
		_, r, st := a5SnapshotRun(t, func(fx *a5Fixture) {
			captured = strings.TrimSpace(mustGit(t, fx.root, "rev-parse", "HEAD"))
			mustGit(t, fx.root, "commit", "--allow-empty", "-q", "-m", "moved")
		})
		a5RequireWithdrawn(t, r, "verify aborted: captured HEAD "+captured+" could not be confirmed; historical closure evidence supporting client (members: provider) is withdrawn")
		if st.latch == nil || st.latch.reason != "head-unconfirmed" {
			t.Fatalf("latch %+v, want head-unconfirmed", st.latch)
		}
	})
	t.Run("A5-T42/x-status-rejected", func(t *testing.T) {
		_, r, st := a5SnapshotRun(t, func(fx *a5Fixture) {
			s, err := fx.s.LoadFeatureStatus("upgrade")
			if err != nil {
				t.Fatal(err)
			}
			s.State = "rejected"
			if err := fx.s.SaveFeatureStatus(s); err != nil {
				t.Fatal(err)
			}
		})
		a5RequireWithdrawn(t, r, remediationR20("upgrade", "status.json", "client"))
		if st.latch == nil || st.latch.reason != "inventory-unstable" {
			t.Fatalf("latch %+v, want inventory-unstable", st.latch)
		}
	})
	t.Run("A5-T42/x-generations-changed", func(t *testing.T) {
		_, r, _ := a5SnapshotRun(t, func(fx *a5Fixture) {
			m, _ := filepath.Glob(filepath.Join(fx.root, ".tpatch", "*", "upgrade", "artifacts", "patch-generations.json"))
			if len(m) != 1 {
				t.Fatalf("generations file: %v", m)
			}
			b, err := os.ReadFile(m[0])
			if err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(m[0], append(b, '\n'), 0o644); err != nil {
				t.Fatal(err)
			}
		})
		a5RequireWithdrawn(t, r, remediationR20("upgrade", "patch-generations.json", "client"))
	})
}
