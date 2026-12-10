package workflow

// A6-T4–A6-T8 and A6-T45: D59's four limits. Each given limit replaces
// its released bound for every proof of the run and adds the
// "(limit set by --<flag>)" suffix to its own refusal only.

import (
	"fmt"
	"strings"
	"testing"

	"github.com/tesseracode/tesserapatch/internal/gitutil"
)

func TestA6Limits(t *testing.T) { a6GroupLimits(t, a5RunAll(t)) }

// a6ThreePathM lands provider over three paths, then U and F.
func a6ThreePathM(t *testing.T) *a5Fixture {
	t.Helper()
	fx := a5Seeded(t)
	fx.feature("provider")
	fx.pLanding = fx.landFiles("provider", true, a5Provider, a5Body("PROVIDER"), "product/m/f1.txt", "m1\n", "product/m/f2.txt", "m2\n")
	fx.upgrade()
	fx.client()
	return fx
}

// a6WideM lands provider over n paths (A5-T34's shape), then U and F.
func a6WideM(t *testing.T, n int) *a5Fixture {
	t.Helper()
	fx := a5Seeded(t)
	fx.feature("provider")
	pairs := []string{a5Provider, a5Body("PROVIDER")}
	for i := 1; i < n; i++ {
		pairs = append(pairs, "product/m/f"+itoa(i)+".txt", "m\n")
	}
	fx.pLanding = fx.landFiles("provider", true, pairs...)
	fx.upgrade()
	fx.client()
	return fx
}

// a6WideX lands upgrade over n paths (A5-T51's shape), one touching F.
func a6WideX(t *testing.T, n int) *a5Fixture {
	t.Helper()
	fx := newA5Fixture(t)
	fx.feature("upgrade", "provider")
	pb := []string{a5Provider, a5Body("UPGRADE")}
	for i := 1; i < n; i++ {
		pb = append(pb, fmt.Sprintf("gen/f%03d.txt", i), fmt.Sprintf("f%d\n", i))
	}
	fx.iLanding = fx.landFiles("upgrade", true, pb...)
	fx.client()
	return fx
}

func a6GroupLimits(t *testing.T, sub a5Runner) {
	sub("A6-T4/walk-limit-1025-passes", func(t *testing.T) {
		fx := a6E3(t)
		r := a6Verify(t, fx, "client", ClosureOptions{WalkLimit: 1025})
		a5RequireExplained(t, r, "provider", 1025, "upgrade@"+fx.iLanding)
		a6RequireOptionRun(t, r, a6Eff(1025, 512, 32, 512, false))
	})
	sub("A6-T4/walk-limit-1024-refuses-with-suffix", func(t *testing.T) {
		fx := a6E3(t)
		r := a6Verify(t, fx, "client", ClosureOptions{WalkLimit: 1024})
		a6RequireR29(t, r, "provider", a3TokWalkBound, "more than 1024 commits from "+a6Anchor(t, fx)+" back to a landing of provider (limit set by --closure-walk-limit)")
		a6RequireOptionRun(t, r, a6Eff(1024, 512, 32, 512, false))
	})
	sub("A6-T4/default-and-ungiven-no-suffix", func(t *testing.T) {
		fx := a6E3(t)
		want := "more than 1024 commits from " + a6Anchor(t, fx) + " back to a landing of provider"
		r := fx.verify("client")
		a6RequireR29(t, r, "provider", a3TokWalkBound, want)
		a6RequireDefaultRun(t, r)
		r = a6Verify(t, fx, "client", ClosureOptions{TouchingLimit: 32})
		a6RequireR29(t, r, "provider", a3TokWalkBound, want)
		a6RequireOptionRun(t, r, a6Eff(1024, 512, 32, 512, false))
	})
	sub("A6-T5/walk-limit-lowered-to-1", func(t *testing.T) {
		fx := a6E9(t, nil)
		a5RequireExplained(t, fx.verify("client"), "provider", 2, "upgrade@"+fx.iLanding)
		r := a6Verify(t, fx, "client", ClosureOptions{WalkLimit: 1})
		a6RequireR29(t, r, "provider", a3TokWalkBound, "more than 1 commits from "+a6Anchor(t, fx)+" back to a landing of provider (limit set by --closure-walk-limit)")
		a6RequireOptionRun(t, r, a6Eff(1, 512, 32, 512, false))
		r = a6Verify(t, fx, "client", ClosureOptions{WalkLimit: 2})
		a5RequireExplained(t, r, "provider", 2, "upgrade@"+fx.iLanding)
	})
	sub("A6-T6/three-path-member-at-2-and-3", func(t *testing.T) {
		fx := a6ThreePathM(t)
		r := a6Verify(t, fx, "client", ClosureOptions{FootprintLimit: 2})
		a6RequireR29(t, r, "provider", a3TokFootprintBound, "3 paths exceed the limit 2 (limit set by --closure-footprint-limit)")
		a6RequireOptionRun(t, r, a6Eff(1024, 2, 32, 512, false))
		r = a6Verify(t, fx, "client", ClosureOptions{FootprintLimit: 3})
		a5RequireExplained(t, r, "provider", 1, "upgrade@"+fx.iLanding)
		a6RequireOptionRun(t, r, a6Eff(1024, 3, 32, 512, false))
	})
	sub("A6-T6/513-path-member-default-and-513", func(t *testing.T) {
		fx := a6WideM(t, 513)
		r := fx.verify("client")
		a6RequireR29(t, r, "provider", a3TokFootprintBound, "513 paths exceed the limit 512")
		a6RequireDefaultRun(t, r)
		r = a6Verify(t, fx, "client", ClosureOptions{FootprintLimit: 513})
		a5RequireExplained(t, r, "provider", 1, "upgrade@"+fx.iLanding)
		a6RequireOptionRun(t, r, a6Eff(1024, 513, 32, 512, false))
	})
	sub("A6-T7/touching-33-at-33-and-32", func(t *testing.T) {
		fx, want := a6E6(t, 33)
		r := a6Verify(t, fx, "client", ClosureOptions{TouchingLimit: 33})
		a5RequireExplained(t, r, "provider", 33, want...)
		a6RequireOptionRun(t, r, a6Eff(1024, 512, 33, 512, false))
		r = a6Verify(t, fx, "client", ClosureOptions{TouchingLimit: 32})
		a6RequireR29(t, r, "provider", a3TokLandingsBound, "33 touching commits exceed the limit 32 (limit set by --closure-touching-limit)")
		r = a6Verify(t, fx, "client", ClosureOptions{WalkLimit: 1024})
		a6RequireR29(t, r, "provider", a3TokLandingsBound, "33 touching commits exceed the limit 32")
		a6RequireOptionRun(t, r, a6Eff(1024, 512, 32, 512, false))
		r = fx.verify("client")
		a6RequireR29(t, r, "provider", a3TokLandingsBound, "33 touching commits exceed the limit 32")
		a6RequireDefaultRun(t, r)
	})
	sub("A6-T8/513-path-x-default-and-513", func(t *testing.T) {
		fx := a6WideX(t, 513)
		r := fx.verify("client")
		a6RequireR29(t, r, "provider", a3TokExplainingPatch, fx.iLanding+", upgrade: 513 paths exceed the limit 512")
		a6RequireDefaultRun(t, r)
		r = a6Verify(t, fx, "client", ClosureOptions{ExplainingPathsLimit: 513})
		a5RequireExplained(t, r, "provider", 1, "upgrade@"+fx.iLanding)
		a6RequireOptionRun(t, r, a6Eff(1024, 512, 32, 513, false))
	})
	sub("A6-T8/three-path-x-at-2", func(t *testing.T) {
		fx := a6WideX(t, 3)
		r := a6Verify(t, fx, "client", ClosureOptions{ExplainingPathsLimit: 2})
		a6RequireR29(t, r, "provider", a3TokExplainingPatch, fx.iLanding+", upgrade: 3 paths exceed the limit 2 (limit set by --closure-explaining-paths-limit)")
		a6RequireOptionRun(t, r, a6Eff(1024, 512, 32, 2, false))
		r = a6Verify(t, fx, "client", ClosureOptions{ExplainingPathsLimit: 3})
		a5RequireExplained(t, r, "provider", 1, "upgrade@"+fx.iLanding)
	})
	sub("A6-T45/argument-overflow-is-query-failed", func(t *testing.T) {
		fx := a6WideM(t, 513)
		saved := a3DiffTreeTouches
		defer func() { a3DiffTreeTouches = saved }()
		failed := 0
		// The shim is an over-long argument list: the process cannot start.
		a3DiffTreeTouches = func(root string, r [][2]string, paths []string) gitutil.EvidenceGitResult {
			if len(paths) > 512 {
				failed++
				return gitutil.EvidenceGitResult{Stderr: "fork/exec git: argument list too long", ExitCode: -1}
			}
			return saved(root, r, paths)
		}
		r := a6Verify(t, fx, "client", ClosureOptions{FootprintLimit: 4096})
		if failed != 1 {
			t.Fatalf("touch query shim ran %d times", failed)
		}
		a6RequireR29(t, r, "provider", a3TokQueryFailed, "diff-tree exited -1")
		a6RequireOptionRun(t, r, a6Eff(1024, 4096, 32, 512, false))
		if strings.Contains(checkByID(t, r, CheckRecipeReplayClean).Remediation, a3TokFootprintBound) {
			t.Fatal("overflow reported as footprint-bound")
		}
	})
}
