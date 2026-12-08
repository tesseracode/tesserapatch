package workflow

// A5-T96 sparse shadow (real Git, every OS): the repository's
// sparse-checkout omits the dependency directory, so the shadow
// materializes no tree-present preimage.

import (
	"strings"
	"testing"
)

func a5T96(arm string) func(*testing.T, a5Leaf) {
	return func(t *testing.T, _ a5Leaf) {
		oldHook := a3RunStateHook
		defer func() { a3RunStateHook = oldHook }()
		var st *a3RunState
		a3RunStateHook = func(s *a3RunState) { st = s }
		fx, slug := a5OneExplained(t)
		var cfgBefore, patBefore, idxBefore string
		if arm == "sparse" {
			mustGit(t, fx.root, "sparse-checkout", "set", "--no-cone", "/*", "!/product/")
			cfgBefore = mustGit(t, fx.root, "config", "--show-scope", "--list")
			patBefore = mustGit(t, fx.root, "sparse-checkout", "list")
			idxBefore = mustGit(t, fx.root, "ls-files", "-s", "-t")
		}
		r := fx.verify(slug)
		if st == nil {
			t.Fatal("A3 run state not observed")
		}
		if arm == "materialized" {
			a5RequireExplained(t, r, "provider", 1, "upgrade@"+fx.iLanding)
			return
		}
		a5RequireRefused(t, r, "provider", "path-alias-hazard")
		v7 := checkByID(t, r, CheckRecipeReplayClean)
		if !strings.Contains(v7.Remediation, `execution-missing: `) || !strings.Contains(v7.Remediation, `in shadow-base@W1; prefix "product"; tree dir; found absent`) {
			t.Fatalf("want execution-missing at shadow-base@W1 prefix product: %s", v7.Remediation)
		}
		if st.latch != nil {
			t.Fatalf("sparse absence latched: %v", st.latch)
		}
		if got := mustGit(t, fx.root, "config", "--show-scope", "--list"); got != cfgBefore {
			t.Fatalf("configuration changed:\n%s\nvs\n%s", cfgBefore, got)
		}
		if got := mustGit(t, fx.root, "sparse-checkout", "list"); got != patBefore {
			t.Fatalf("sparse patterns changed: %q vs %q", patBefore, got)
		}
		if got := mustGit(t, fx.root, "ls-files", "-s", "-t"); got != idxBefore {
			t.Fatal("the caller's index changed")
		}
	}
}

func a5T96Leaves(add a5Register) {
	add("A5-T96/real/sparse-execution-missing", a5Bind1(a5T96, "sparse"))
	add("A5-T96/real/materialized-control", a5Bind1(a5T96, "materialized"))
}
