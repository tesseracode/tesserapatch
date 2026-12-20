//go:build (darwin && !ios) || (linux && !android)

package bindingcorrect

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	rr "github.com/tesseracode/tesserapatch/internal/recipereceipt"
	"github.com/tesseracode/tesserapatch/internal/store"
)

func exchangeReport(t *testing.T, f *fixture, q EffectRequest) EffectReport {
	t.Helper()
	raw, err := ExchangeEffect(f.root, wire(t, q))
	if err != nil {
		t.Fatal(err)
	}
	var out EffectReport
	if err = json.Unmarshal(raw, &out); err != nil || out.Schema != EffectReportV1 || out.Stage != q.Stage {
		t.Fatalf("report %s: %v", raw, err)
	}
	return out
}

func exchangeRuns(t *testing.T, p EffectReport) []EffectRun {
	checks, scope := p.Checks, p.Scope
	if p.ChildCheck != nil {
		checks, scope = []EffectCheck{*p.ChildCheck}, p.ChildScope
	}
	var runs []EffectRun
	variants := p.Variants
	for _, check := range checks {
		row := EffectRun{Test: NewEffectArtifact([]byte("definition")), Inputs: NewEffectArtifact([]byte("inputs")), Environment: NewEffectArtifact([]byte("runtime"))}
		target := p.Candidate
		if check.Landing {
			target = p.Original
		}
		obs := EffectObservation{Scope: scope, Check: check, Test: row.Test.Digest, Inputs: row.Inputs.Digest, Environment: row.Environment.Digest, Commit: target.Commit, Tree: target.Tree, Setup: "pass", Required: "pass", Forbidden: "pass"}
		result := func(o EffectObservation) EffectArtifact {
			return NewEffectArtifact(wire(t, EffectResult{EffectObservationV1, o}))
		}
		row.Passing = result(obs)
		if !check.Landing {
			for j := range 2 {
				v := variants[0]
				variants = variants[1:]
				b := obs
				b.Commit, b.Tree, b.Delta = v.Commit, v.Tree, v.Delta
				if j == 0 {
					b.Required = "fail"
				} else {
					b.Forbidden = "fail"
				}
				row.Controls = append(row.Controls, EffectControl{v.Commit, result(b)})
			}
		}
		runs = append(runs, row)
	}
	return runs
}

func TestEffectDiagnosticIsolation(t *testing.T) {
	for _, total := range []int64{64 << 20, 10240 << 20} {
		b, err := rr.NewDiagnosticPlanBudget(rr.MaxFileBytes, total)
		if err != nil {
			t.Fatal(err)
		}
		if out, err := ExchangeEffectWithBudget("", nil, b); out != nil || err == nil || !strings.Contains(err.Error(), "diagnostic budget") {
			t.Fatalf("exchange did not reject diagnostic budget: %s %v", out, err)
		}
		got := CompareEffectDecisionWithBudget("", "", rr.Digest{}, EffectDecisionInputs{}, b)
		if got.Status != DecisionUnavailable || len(got.Contradicted) != 0 || len(got.Unknown) != 1 || !strings.Contains(got.Unknown[0], "diagnostic budget") || b.Used() != 0 {
			t.Fatalf("comparison did not reject diagnostic budget: %+v", got)
		}
	}
}

func TestEffectDiagnosticHistory(t *testing.T) {
	f := newFixture(t, "sha1")
	f.land(spec{slug: "alpha", recipe: true})
	for i := range 8 {
		f.write("unrelated", strings.Repeat(string(rune('a'+i)), 8<<20))
		f.commit("unrelated history")
	}
	q := exchangeRequest(f.head())
	normal := exchangeReport(t, f, q)
	if !strings.Contains(strings.Join(normal.Unknown, " "), "post-landing history") {
		t.Fatal(normal.Unknown)
	}
	raw := wire(t, q)
	d, err := DiagnoseEffectPlan(f.root, raw, rr.MaxFileBytes, 64<<20)
	if err != nil || d.CheckCount != 0 || strings.Join(normal.Unknown, " ") != strings.Join(d.Unknown, " ") {
		t.Fatal(d, err)
	}
	d, err = DiagnoseEffectPlan(f.root, raw, rr.MaxFileBytes, 65<<20)
	if err != nil || d.CheckCount != 2 || len(d.Unknown)+len(d.Contradicted) != 0 || d.HistoryBlobBytes < 64<<20 || d.ChargedBytes > 65<<20 {
		t.Fatal(d, err)
	}
}

func TestEffectExchangeStages(t *testing.T) {
	f := newFixture(t, "sha1")
	f.land(spec{slug: "alpha", recipe: true})
	original := f.head()
	f.land(spec{slug: "child", recipe: true, deps: hard("alpha")})
	f.land(spec{slug: "next", recipe: true, deps: []store.Dependency{{Slug: "alpha", Kind: "supersedes"}}})
	pin := f.head()
	later := f.commit("different pin")
	var ids []string
	for i := range 8 {
		f.write(srcPath("alpha"), fmt.Sprintf("variant %d\n", i))
		f.git("add", "--", srcPath("alpha"))
		ids = append(ids, f.git("commit-tree", f.git("write-tree"), "-p", pin, "-m", "control"))
	}
	for _, binding := range []bool{false, true} {
		q := exchangeRequest(pin)
		if !binding {
			for _, variants := range [][]string{{ids[0], ids[0]}, {original}, {pin}} {
				q.Variants = variants
				if got := exchangeReport(t, f, q); len(got.Unknown)+len(got.Contradicted) == 0 || got.Variants != nil {
					t.Fatalf("accepted invalid controls: %+v", got)
				}
			}
		}
		if binding {
			q.Plan.Child, q.Plan.Successor = "child", "next"
			q.Consumed = &q.Plan.Obligations[0].Candidate
			if _, err := DiagnoseEffectPlan(f.root, wire(t, q), rr.MaxFileBytes, 128<<20); err == nil {
				t.Fatal("diagnosed binding plan")
			}
		}
		q.Variants = ids[:6]
		if _, err := DiagnoseEffectPlan(f.root, wire(t, q), rr.MaxFileBytes, 128<<20); err == nil {
			t.Fatal("diagnosed variants")
		}
		plan := exchangeReport(t, f, q)
		if plan.Structural.SHA256 == "" || plan.Scope.SHA256 == "" || plan.Original.Commit != original || plan.Candidate.Commit != pin || len(plan.Checks) != 4 || len(plan.Variants) != 6 || plan.ChildCheck != nil || plan.Evidence.SHA256 != "" {
			t.Fatalf("plan: %+v", plan)
		}
		q.Stage, q.Variants, q.Runs = "reproduce", nil, exchangeRuns(t, plan)
		if _, err := DiagnoseEffectPlan(f.root, wire(t, q), rr.MaxFileBytes, 128<<20); err == nil {
			t.Fatal("diagnosed reproduction")
		}
		if binding {
			q.Variants = ids[6:]
		}
		proof := exchangeReport(t, f, q)
		if proof.Evidence.SHA256 == "" || proof.Scope != plan.Scope || (proof.ChildCheck != nil) != binding || proof.Binding.SHA256 != "" {
			t.Fatalf("reproduce: %+v", proof)
		}
		if binding {
			if proof.ChildScope == plan.Scope || proof.ChildScope.SHA256 == "" || len(proof.Variants) != 2 {
				t.Fatal("missing distinct child plan")
			}
			q.Child = &exchangeRuns(t, proof)[0]
		}
		q.Stage, q.Variants = "check", nil
		if _, err := DiagnoseEffectPlan(f.root, wire(t, q), rr.MaxFileBytes, 128<<20); err == nil {
			t.Fatal("diagnosed check")
		}
		final := exchangeReport(t, f, q)
		if final.Evidence != proof.Evidence || (final.Binding.SHA256 != "") != binding || len(final.Contradicted)+len(final.Unknown) != 0 {
			t.Fatalf("check: %+v", final)
		}
		stale := q
		stale.Pin = later
		if bad := exchangeReport(t, f, stale); bad.Evidence.SHA256 != "" || bad.ChildCheck != nil || len(bad.Contradicted) == 0 {
			t.Fatalf("stale: %+v", bad)
		}
		if !binding {
			continue
		}
		raw := wire(t, q)
		budget := rr.NewBudget()
		if _, err := exchangeWithBudget(f.root, raw, budget); err != nil {
			t.Fatal(err)
		}
		short := rr.NewBudget()
		if err := short.Charge(rr.MaxTotalProofBytes - budget.Used() + 1); err != nil {
			t.Fatal(err)
		}
		data, err := exchangeWithBudget(f.root, raw, short)
		var refused EffectReport
		if err != nil || json.Unmarshal(data, &refused) != nil || len(refused.Unknown) == 0 || refused.Binding.SHA256 != "" || refused.Evidence != proof.Evidence {
			t.Fatalf("shared budget: %v %s", err, data)
		}
		bad := q
		bad.Child = &q.Runs[2]
		if got := exchangeReport(t, f, bad); got.Binding.SHA256 != "" || len(got.Contradicted) == 0 {
			t.Fatal("accepted E2 as B1")
		}
		bad = q
		bad.Runs = q.Runs[:3]
		if got := exchangeReport(t, f, bad); got.ChildCheck != nil || len(got.Contradicted) == 0 {
			t.Fatal("accepted partial E2")
		}
		q.Runs[0].Passing = NewEffectArtifact(append(q.Runs[0].Passing.Data, ' '))
		if got := exchangeReport(t, f, q); got.ChildCheck != nil || len(got.Contradicted) == 0 {
			t.Fatal("accepted noncanonical result")
		}
	}
}

func TestEffectExchangeLifecycleOrder(t *testing.T) {
	f := newFixture(t, "sha1")
	f.land(spec{slug: "alpha", recipe: true})
	f.land(spec{slug: "beta", recipe: true, deps: []store.Dependency{{Slug: "alpha", Kind: "supersedes"}}})
	for _, name := range []string{"beta", "alpha"} {
		path := featureRel(name, relStatus)
		st, err := decodeStatus([]byte(f.read(path)))
		if err != nil {
			t.Fatal(err)
		}
		st.Reconcile.ShadowPath = ".tpatch/shadow/" + name
		f.write(path, string(wire(t, st)))
		f.commit("pending " + name)
	}
	q := exchangeRequest(f.head())
	got := exchangeReport(t, f, q)
	if len(got.Contradicted) != 1 || !strings.HasPrefix(got.Contradicted[0], "alpha: unresolved shadow") || got.Scope.SHA256 != "" {
		t.Fatalf("expected first producer by slug: %+v", got)
	}
}

func TestEffectExchangeStandaloneLifecycle(t *testing.T) {
	f := newFixture(t, "sha1")
	a := f.land(spec{slug: "alpha", recipe: true})
	path := featureRel("alpha", relStatus)
	original := f.read(path)
	for _, kind := range []string{"shadow", "pending"} {
		st, err := decodeStatus([]byte(original))
		if err != nil {
			t.Fatal(err)
		}
		if kind == "shadow" {
			st.Reconcile.ShadowPath = ".tpatch/shadow/alpha"
		} else {
			st.Reconcile.OperationCandidate = &store.OperationCandidateSummary{
				CandidateID: "rc_aaaaaaaaaaaa", Path: ".tpatch/reconcile-candidates/alpha/rc_aaaaaaaaaaaa",
				Status: "pending", SourceFeatureState: "applied",
			}
		}
		f.write(path, string(wire(t, st)))
		f.git("add", "--", path)
		tree := f.git("write-tree")
		landing := f.git("commit-tree", tree, "-p", a.base, "-m", a.trailers.message("alpha"))
		pending := f.git("commit-tree", tree, "-p", a.commit, "-m", "pending")
		restore := f.git("commit-tree", f.git("rev-parse", a.commit+"^{tree}"), "-p", pending, "-m", "restore")
		for _, tc := range []struct{ pin, bad string }{{landing, landing}, {pending, pending}, {restore, pending}} {
			q := exchangeRequest(tc.pin)
			for _, stage := range []string{"plan", "reproduce", "check"} {
				q.Stage = stage
				if stage != "plan" {
					q.Runs = []EffectRun{{}}
				}
				got := exchangeReport(t, f, q)
				if !strings.Contains(strings.Join(got.Contradicted, " "), tc.bad) || got.Scope.SHA256 != "" || got.Evidence.SHA256 != "" || len(got.Checks) != 0 {
					t.Errorf("%s %s at %s: lifecycle refusal missing", kind, stage, tc.pin)
				}
			}
		}
	}
}

func TestEffectExchangeLifecycle(t *testing.T) {
	f := newFixture(t, "sha1")
	f.land(spec{slug: "alpha", recipe: true})
	f.land(spec{slug: "child", recipe: true, deps: hard("alpha")})
	f.land(spec{slug: "next", recipe: true, deps: []store.Dependency{{Slug: "alpha", Kind: "supersedes"}}})
	path := featureRel("child", relStatus)
	original := f.read(path)
	st, err := decodeStatus([]byte(original))
	if err != nil {
		t.Fatal(err)
	}
	st.Reconcile.ShadowPath = ".tpatch/shadow/child"
	f.write(path, string(wire(t, st)))
	shadow := f.commit("unresolved")
	f.write(path, original)
	q := exchangeRequest(f.commit("restore"))
	q.Plan.Child, q.Plan.Successor = "child", "next"
	q.Consumed = &q.Plan.Obligations[0].Candidate
	for _, stage := range []string{"plan", "reproduce", "check"} {
		q.Stage = stage
		if stage != "plan" {
			q.Runs = []EffectRun{{}}
		}
		if stage == "check" {
			q.Child = &EffectRun{}
		}
		got := exchangeReport(t, f, q)
		if !strings.Contains(strings.Join(got.Contradicted, " "), shadow) || got.Scope.SHA256 != "" || got.ChildCheck != nil {
			t.Fatalf("%s: %+v", stage, got)
		}
	}
}
