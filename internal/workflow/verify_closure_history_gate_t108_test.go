package workflow

// A5-T108 W3 (real Git, every OS): a nested repository injected under a
// tree-absent relied-on path survives the real reset; G3 refuses with
// G2's retained expectations and no tree read.

import (
	"strings"
	"testing"

	"github.com/tesseracode/tesserapatch/internal/gitutil"
)

func a5T108(residue bool) func(*testing.T, a5Leaf) {
	return func(t *testing.T, _ a5Leaf) {
		oldMeta, oldHook, oldLs := a3NewRootMeta, a3RunStateHook, a3LsTreeHook
		defer func() { a3NewRootMeta, a3RunStateHook, a3LsTreeHook = oldMeta, oldHook, oldLs }()
		var st *a3RunState
		var m *a5ScriptMeta
		lsN, lsAtW3 := 0, -1
		a3LsTreeHook = func(root, oid string) ([]gitutil.TreeEntry, gitutil.EvidenceGitResult, error) {
			lsN++
			return oldLs(root, oid)
		}
		a3RunStateHook = func(s *a3RunState) { st = s }
		injected := false
		a3NewRootMeta = func() rootMeta {
			m = &a5ScriptMeta{inner: oldMeta()}
			m.onOpen = func(k int) error {
				if k == 3 {
					lsAtW3 = lsN
				}
				return nil
			}
			m.onClose = func(k int) error {
				// After W2 closed: before the target replay and reset.
				if k == 2 && residue && st != nil && len(st.allocs) == 1 {
					mustGit(t, st.allocs[0].path, "init", "-q", "gen")
					injected = true
				}
				return nil
			}
			return m
		}
		fx := newA5Fixture(t)
		fx.upgrade()
		fx.feature("client", "provider")
		fx.fLanding = fx.a5LandOps("client", nil, a5Client, a5Body("CLIENT"), "gen/fresh.go", "fresh\n")
		r := fx.verify("client")
		if st == nil || m == nil || lsAtW3 < 0 {
			t.Fatalf("W3 not reached (st=%v opens=%d)", st != nil, m.openN)
		}
		if lsN != lsAtW3 {
			t.Fatalf("G3 read %d tree listings", lsN-lsAtW3)
		}
		if st.latch != nil {
			t.Fatalf("latched: %v", st.latch)
		}
		if !residue {
			a5RequireExplained(t, r, "provider", 1, "upgrade@"+fx.iLanding)
			return
		}
		if !injected {
			t.Fatal("residue was not injected")
		}
		a5RequireRefused(t, r, "provider", "path-alias-hazard")
		v7 := checkByID(t, r, CheckRecipeReplayClean)
		if !strings.Contains(v7.Remediation, `execution-present: `) || !strings.Contains(v7.Remediation, `in closure-baseline@W3; prefix "gen"; found dir`) {
			t.Fatalf("want execution-present at closure-baseline@W3 prefix gen: %s", v7.Remediation)
		}
		if len(r.ClosureExplanations) != 0 {
			t.Fatalf("target results kept: %+v", r.ClosureExplanations)
		}
		if _, ok := advisoryByCode(r, AdvisoryExplainedByRecordedLandings); ok {
			t.Fatal("R28 on a refused W3")
		}
	}
}

func a5T108Leaves(add a5Register) {
	add("A5-T108/real/nested-repository-residue", a5Bind1(a5T108, true))
	add("A5-T108/real/ordinary-reset-control", a5Bind1(a5T108, false))
}
