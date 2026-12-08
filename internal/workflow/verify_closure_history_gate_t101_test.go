package workflow

// Injected A5-T101 leaves (post-skip B11 root loss) for TestA5Windows.
// Mandatory on every OS: the observer is the real adapter decorated so
// that, after the W1 (or W2) phase closed, every root path observation of
// the allocation reports removal, a replaced identity or a link/reparse
// class. The real ordinary-directory cases are A5-T122; real link cases
// are the optional A5-T121.

import (
	"encoding/json"
	"strings"
	"testing"
)

// a5T101Run verifies mk's target with the root decorated. phase 0 is the
// B1 control (W1's pre-open path reports removal, before any skip);
// phase 1 or 2 arms the fault from W2's (or W3's) pre-open path
// observation on, located by a clean recording run: the path
// observation that immediately precedes the phase's open.
func a5T101Run(t *testing.T, mk func(*testing.T) (*a5Fixture, string), phase int, arm string) (*VerifyReport, *a5ScriptMeta, *a3RunState) {
	t.Helper()
	oldMeta, oldHook := a3NewRootMeta, a3RunStateHook
	defer func() { a3NewRootMeta, a3RunStateHook = oldMeta, oldHook }()
	fireFrom := 4 // acquisition, binding endpoints, W1 pre-open
	if phase > 0 {
		var rec *a5ScriptMeta
		var openAt []int
		a3NewRootMeta = func() rootMeta {
			rec = &a5ScriptMeta{inner: oldMeta()}
			rec.onOpen = func(int) error { openAt = append(openAt, rec.pathN); return nil }
			return rec
		}
		fx, slug := mk(t)
		r := fx.verify(slug)
		if r.ExitCode != 0 || len(openAt) < 3 {
			t.Fatalf("clean recording run: exit %d, W opens at %v (want W1, W2, W3 reached)", r.ExitCode, openAt)
		}
		fireFrom = openAt[phase]
	}
	var m *a5ScriptMeta
	var st *a3RunState
	armed := false
	opensAt, depsAt := -1, -1
	a3NewRootMeta = func() rootMeta {
		m = &a5ScriptMeta{inner: oldMeta()}
		m.onPath = func(k int, o a3RootObs) a3RootObs {
			if k < fireFrom || (phase == 0 && k != fireFrom) {
				return o
			}
			if !armed {
				armed = true
				opensAt, depsAt = m.opens, m.deps
			}
			switch arm {
			case "replacement":
				return a5Other(o)
			case "link":
				return a5WrongType
			}
			return a5NotExist
		}
		return m
	}
	a3RunStateHook = func(s *a3RunState) { st = s }
	fx, slug := mk(t)
	r := fx.verify(slug)
	if m == nil || st == nil {
		t.Fatal("the decorated adapter was not installed")
	}
	if !armed {
		t.Fatalf("injection never fired (paths=%d opens=%d closes=%d deps=%d)", m.pathN, m.opens, m.closeN, m.deps)
	}
	if m.opens != opensAt || m.deps != depsAt {
		t.Fatalf("a known lost/replaced/link root was opened or read: opens %d→%d deps %d→%d", opensAt, m.opens, depsAt, m.deps)
	}
	return r, m, st
}

// a5StripR29 removes the A3 suffix from the V7 remediation, leaving the
// released fail() value.
func a5StripR29(s string) string {
	if i := strings.Index(s, "; historical closure (ADR-013 Amendment 5) could not explain it"); i >= 0 {
		s = s[:i]
	}
	// Separate fixture instances differ only in commit OIDs.
	return a5HexRE.ReplaceAllString(s, "<oid>")
}

func a5T101(phase, arm string, two bool) func(*testing.T, a5Leaf) {
	return func(t *testing.T, _ a5Leaf) {
		mk := a5OneExplained
		if two {
			mk = a5TwoExplained
		}
		after := 1
		if phase == "w2-w3" {
			after = 2
		}
		// The B1 control is the same fixture refused before any skip:
		// the released (A3-off) fail() at the first member plus R29.
		ctrl, _, _ := a5T101Run(t, mk, 0, "removal")
		a5RequireRefused(t, ctrl, "provider", "context-invalidated")
		r, _, st := a5T101Run(t, mk, after, arm)
		// B11: D13 fail-fast shape at the first provisionally skipped
		// member + R29 context-invalidated, with the latch set.
		a5RequireRefused(t, r, "provider", "context-invalidated")
		if st.latch == nil || !strings.HasPrefix(st.latch.String(), "query-failed/context-cwd@shadow:") {
			t.Fatalf("D54 latch %v want query-failed/context-cwd@shadow:<slug>:<n>", st.latch)
		}
		v7 := checkByID(t, r, CheckRecipeReplayClean)
		if !strings.Contains(v7.Remediation, "context-invalidated") {
			t.Fatalf("R29 lacks context-invalidated: %s", v7.Remediation)
		}
		// The frozen value is the released fail() at the first skipped
		// member: the B1 control (refused before any skip) has the same
		// advisories, rows, member baselines and released remediation.
		if got, want := a5DynRows(t, r), a5DynRows(t, ctrl); got != want {
			t.Fatalf("B11 rows differ from the first-skip control:\n got %s\nwant %s", got, want)
		}
		ga, _ := json.Marshal(r.Advisories)
		wa, _ := json.Marshal(ctrl.Advisories)
		if string(ga) != string(wa) {
			t.Fatalf("B11 advisories are not the first-skip saved list:\n got %s\nwant %s", ga, wa)
		}
		for _, c := range r.Checks {
			if len(c.MemberBaselines) != 0 {
				t.Fatalf("B11 carries member baselines on %s: %v", c.ID, c.MemberBaselines)
			}
		}
		cv7 := checkByID(t, ctrl, CheckRecipeReplayClean)
		if a5StripR29(v7.Remediation) != a5StripR29(cv7.Remediation) || !strings.Contains(v7.Remediation, "; historical closure (ADR-013 Amendment 5) could not explain it — context-invalidated: ") {
			t.Fatalf("B11 is not the released fail() value plus R29:\n got %s\nctrl %s", v7.Remediation, cv7.Remediation)
		}
		if strings.Contains(string(ga), AdvisoryLaterTouch) {
			t.Fatalf("B11 advisories include M's or later members' appends: %s", ga)
		}
	}
}

func a5T101Leaves(add a5Register) {
	for _, phase := range []string{"w1-w2", "w2-w3"} {
		for _, arm := range []string{"removal", "replacement", "link"} {
			add("A5-T101/injected/"+phase+"/"+arm, a5Bind3(a5T101, phase, arm, false))
		}
		add("A5-T101/injected/"+phase+"/removal-two-members", a5Bind3(a5T101, phase, "removal", true))
	}
}
