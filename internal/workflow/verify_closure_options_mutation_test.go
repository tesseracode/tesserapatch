package workflow

import (
	"strings"
	"testing"
)

// TestA6Mutations runs each A6 row whose named mutation is a product
// seam (a3Mut) twice: unmutated it holds, mutated it turns red.
func TestA6Mutations(t *testing.T) {
	for _, m := range a6Mutations() {
		m := m
		t.Run(m.row+"/mutation/"+m.name, func(t *testing.T) { a5RunMutation(t, m) })
	}
}

// a6R29Holds reports whether r refused member with R29 token and detail.
func a6R29Holds(t *testing.T, r *VerifyReport, token, detail string) bool {
	t.Helper()
	if r.ExitCode == 0 {
		return false
	}
	return strings.HasSuffix(checkByID(t, r, CheckRecipeReplayClean).Remediation, remediationR29(token, detail))
}

func a6Mutations() []a5Mutation {
	return []a5Mutation{
		// A6-T27: "state check only".
		{"A6-T27", "a6-um-state-only", func(t *testing.T) bool {
			fx := a6E9(t, a6Retired("false-positive"))
			r := a6Verify(t, fx, "client", a6UM)
			return r.ExitCode != 0 && strings.Contains(checkByID(t, r, CheckRecipeReplayClean).Remediation, "without confirmed retirement")
		}},
		// A6-T17: "fall back to the default start".
		{"A6-T17", "a6-start-ineligible-default", func(t *testing.T) bool {
			fx, _ := a5OneExplained(t)
			r := a6Verify(t, fx, "client", a6Start(fx.iLanding))
			return a6R29Holds(t, r, a3TokWalkStartIneligible, fx.iLanding+" is not an exact landing of provider reachable from the captured HEAD")
		}},
		// A6-T18: "report walk-bound or the root-reached not-first-parent".
		{"A6-T18", "a6-no-precheck", func(t *testing.T) bool {
			e := a6E7(t)
			s := a6Attest(t, e.a5Fixture)
			r := a6Verify(t, e.a5Fixture, "client", a6Start(s))
			return a6R29Holds(t, r, a3TokWalkStartNotReached, "the requested landing "+s+" of provider is not on the first-parent chain from "+e.l2)
		}},
		// A6-T20: "treat a shallow root as a true root".
		{"A6-T20", "a6-precheck-shallow-root", func(t *testing.T) bool {
			fx, _ := a5OneExplained(t)
			s := a6Attest(t, fx)
			ctx := a5ProofCtx(t, fx)
			ctx.setClosureOptions(a6Start(s))
			ctx.facts.Shallow = true
			if a3StartPrecheck(ctx, fx.iLanding, "provider", s) != nil {
				return false
			}
			p := a3Prove(ctx, "client", "provider", ctx.inv.Entry("provider"), fx.iLanding, []string{fx.pLanding, s}, nil)
			return p.refusal != nil && p.refusal.token == a3TokShallowBoundary
		}},
		// A6-T16: "omit the field when equal".
		{"A6-T16", "a6-omit-default-start", func(t *testing.T) bool {
			fx, _ := a5OneExplained(t)
			r := a6Verify(t, fx, "client", a6Start(fx.pLanding))
			if r.ExitCode != 0 || len(r.ClosureExplanations) != 1 {
				return false
			}
			j, _ := a5Rendered(t, r)
			return r.ClosureExplanations[0].DefaultStartCommit == fx.pLanding && strings.Contains(j, `"default_start_commit": "`+fx.pLanding+`"`)
		}},
		// A6-T23: the nested start's default_start_commit is reported.
		{"A6-T23", "a6-omit-default-start", func(t *testing.T) bool {
			f := a5InheritedFixture(t, false)
			r := a6Verify(t, f, "client", ClosureOptions{WalkStarts: []ClosureWalkStart{{Member: "provider", Commit: f.pLanding}}})
			if r.ExitCode != 0 || r.OverlapAssessment == nil || len(r.OverlapAssessment.Descendants) != 1 {
				return false
			}
			xs := r.OverlapAssessment.Descendants[0].ClosureExplanations
			return len(xs) == 1 && xs[0].DefaultStartCommit == f.pLanding
		}},
		// A6-T1: "emit 1.5 unconditionally" (released E1 default bytes).
		{"A6-T1", "a6-default-schema-1.5", func(t *testing.T) bool {
			return a6ComparatorDefaultHolds(t, "a6-e1")
		}},
		// A6-T1: "add a suffix to default details" (released E3 R29 bytes).
		{"A6-T1", "a6-default-suffix", func(t *testing.T) bool {
			return a6ComparatorDefaultHolds(t, "a6-e3")
		}},
	}
}
