package workflow

// A6-T23, A6-T34, A6-T37, A6-T38 (nested and --all), A6-T2, A6-T3,
// A6-T36, A6-T40, A6-T42, A6-T43 and A6-T47.

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/tesseracode/tesserapatch/internal/store"
)

func TestA6Nested(t *testing.T) { a6GroupNested(t, a5RunAll(t)) }

func TestA6Misc(t *testing.T) { a6GroupMisc(t, a5RunAll(t)) }

const a6R27Tail = "; alpha's own same-run verify passed only because historical closure (ADR-013 Amendment 5) explained the drift of its hard parent(s) provider — see overlap_assessment.descendants[0].closure_explanations"

// a6NestedParent asserts the publishing parent's own surface is the
// default run's: no own explanation, the same advisories apart from R27's
// optional upstream-merged clause, and the descendant's explanation.
func a6NestedParent(t *testing.T, r, def *VerifyReport, r27 string) VerifyClosureExplanation {
	t.Helper()
	if r.ExitCode != 0 || len(r.ClosureExplanations) != 0 || r.OverlapAssessment == nil || len(r.OverlapAssessment.Descendants) != 1 {
		t.Fatalf("exit %d %s own %+v assessment %+v", r.ExitCode, r.FailedAt, r.ClosureExplanations, r.OverlapAssessment)
	}
	d := r.OverlapAssessment.Descendants[0]
	if d.Slug != "alpha" || len(d.ClosureExplanations) != 1 || d.ClosureExplanations[0].Member != "provider" {
		t.Fatalf("descendant %+v", d)
	}
	if def == nil {
		if msg, ok := advisoryByCode(r, AdvisoryExplainedByDescendant); !ok || !strings.HasSuffix(msg.Message, r27) {
			t.Fatalf("R27 %+v", msg)
		}
	} else if len(r.Advisories) != len(def.Advisories) {
		t.Fatalf("advisories %+v, default %+v", r.Advisories, def.Advisories)
	}
	for i, a := range r.Advisories {
		if def == nil {
			break
		}
		w := def.Advisories[i]
		if a.Code == AdvisoryExplainedByDescendant {
			if !strings.HasSuffix(a.Message, r27) || a.Message != w.Message+strings.TrimPrefix(r27, a6R27Tail) {
				t.Fatalf("R27 %q, want default %q plus the clause", a.Message, w.Message)
			}
			continue
		}
		if a != w {
			t.Fatalf("advisory %d %+v, default %+v", i, a, w)
		}
	}
	for _, code := range []string{AdvisoryExplainedByRecordedLandings, AdvisoryExplainedByUpstreamMergedLanding} {
		if _, ok := advisoryByCode(r, code); ok {
			t.Fatalf("parent carries %s from a nested proof", code)
		}
	}
	return d.ClosureExplanations[0]
}

// a6InheritedRetired is a5InheritedFixture with upgrade retired as
// upstream-merged before alpha lands.
func a6InheritedRetired(t *testing.T) *a5Fixture {
	t.Helper()
	f := newA5Fixture(t)
	f.feature("client")
	f.fLanding = f.landFiles("client", true, a5Client, a5Body("CLIENT"), "src/mid.txt", a5Body("MID"))
	f.upgrade()
	a6Status(t, f, "upgrade", a6Retired("confirmed-upstreamed"))
	mustGit(t, f.root, "add", "-A")
	mustGit(t, f.root, "commit", "-q", "--allow-empty", "-m", "chore: upgrade adopted upstream (tpatch state only)")
	f.feature("alpha", "client", "provider")
	f.landFiles("alpha", true, a5Client, a5Body("ALPHA"), "src/alpha.go", a5Body("NEW"))
	return f
}

func a6GroupNested(t *testing.T, sub a5Runner) {
	sub("A6-T23/nested-start", func(t *testing.T) {
		f := a5InheritedFixture(t, false)
		def := f.verify("client")
		o := ClosureOptions{WalkStarts: []ClosureWalkStart{{Member: "provider", Commit: f.pLanding}}}
		r := a6Verify(t, f, "client", o)
		e := a6NestedParent(t, r, def, a6R27Tail)
		if e.DefaultStartCommit != f.pLanding || e.MemberLandingCommit != f.pLanding {
			t.Fatalf("nested explanation %+v, want default_start_commit %s", e, f.pLanding)
		}
		j, _ := a5Rendered(t, r)
		if strings.Count(j, `"default_start_commit": "`+f.pLanding+`"`) != 1 {
			t.Fatalf("JSON lacks the nested default_start_commit:\n%s", j)
		}
		if e2 := def.OverlapAssessment.Descendants[0].ClosureExplanations[0]; e2.DefaultStartCommit != "" {
			t.Fatalf("default run carries default_start_commit %q", e2.DefaultStartCommit)
		}
		a6RequireOptionRun(t, r, a6Dflt(false, "provider", f.pLanding))
	})
	sub("A6-T34/nested-upstream-merged", func(t *testing.T) {
		f := a6InheritedRetired(t)
		def := f.verify("client")
		if def.ExitCode == 0 {
			t.Fatal("default run passed an upstream_merged explanation")
		}
		r := a6Verify(t, f, "client", a6UM)
		// The default run fails, so compare the parent's other advisories
		// against the option run's own R27 clause only.
		if r.ExitCode != 0 || len(r.ClosureExplanations) != 0 || r.OverlapAssessment == nil || len(r.OverlapAssessment.Descendants) != 1 {
			t.Fatalf("exit %d %s own %+v", r.ExitCode, r.FailedAt, r.ClosureExplanations)
		}
		e := r.OverlapAssessment.Descendants[0].ClosureExplanations[0]
		if len(e.Landings) != 1 || e.Landings[0].Slug != "upgrade" || e.Landings[0].State != "upstream_merged" {
			t.Fatalf("nested landings %+v", e.Landings)
		}
		msg, ok := advisoryByCode(r, AdvisoryExplainedByDescendant)
		if !ok || !strings.HasSuffix(msg.Message, a6R27Tail+"; at least one of those explanations used a landing of a feature in state upstream_merged (--closure-allow-upstream-merged)") {
			t.Fatalf("R27 lacks the upstream-merged clause: %+v", msg)
		}
		n := 0
		for _, a := range r.Advisories {
			if a.Code == AdvisoryExplainedByUpstreamMergedLanding || a.Code == AdvisoryExplainedByRecordedLandings {
				n++
			}
		}
		if n != 0 {
			t.Fatalf("nested advisories merged into the parent: %+v", r.Advisories)
		}
		a6RequireOptionRun(t, r, a6Dflt(true))
	})
	sub("A6-T23/A6-T34/applied-nested-has-no-clause", func(t *testing.T) {
		f := a5InheritedFixture(t, false)
		def := f.verify("client")
		r := a6Verify(t, f, "client", a6UM)
		e := a6NestedParent(t, r, def, a6R27Tail)
		if e.DefaultStartCommit != "" || e.Landings[0].State != "" {
			t.Fatalf("unrequested nested fields: %+v", e)
		}
	})
	sub("A6-T37/nested-raised-walk-limit", func(t *testing.T) {
		f := newA5Fixture(t)
		f.feature("client")
		f.fLanding = f.landFiles("client", true, a5Client, a5Body("CLIENT"), "src/mid.txt", a5Body("MID"))
		f.upgrade()
		a5EmptyCommits(t, f.root, 1023)
		f.feature("alpha", "client", "provider")
		alpha := f.landFiles("alpha", true, a5Client, a5Body("ALPHA"), "src/alpha.go", a5Body("NEW"))
		if got := a5RevCount(t, f.root, f.pLanding+".."+alpha+"^"); got != 1025 {
			t.Fatalf("fixture: nested R has %d commits", got)
		}
		def := f.verify("client")
		if def.ExitCode == 0 || def.OverlapAssessment == nil || len(def.OverlapAssessment.Descendants) != 1 ||
			def.OverlapAssessment.Descendants[0].Detail != "its own same-run verify failed at parent-landing-drift" {
			t.Fatalf("default nested proof passed past the walk limit: %+v", def.OverlapAssessment)
		}
		r := a6Verify(t, f, "client", ClosureOptions{WalkLimit: 1025})
		e := a6NestedParent(t, r, nil, a6R27Tail)
		if e.CommitsWalked != 1025 {
			t.Fatalf("nested walk %d", e.CommitsWalked)
		}
		r = a6Verify(t, f, "client", ClosureOptions{WalkLimit: 1024})
		if r.ExitCode == 0 {
			t.Fatal("nested proof passed at walk-limit 1024")
		}
	})
	sub("A6-T38/all-option-run", func(t *testing.T) {
		f := a5InheritedFixture(t, false)
		o := ClosureOptions{WalkLimit: 1024}
		agg, err := RunVerifyAll(f.s, VerifyOptions{NoWrite: true, Closure: o})
		if err != nil {
			t.Fatal(err)
		}
		want := a6Dflt(false)
		if agg.SchemaVersion != "1.1" || !reflect.DeepEqual(agg.ClosureOptions, want) {
			t.Fatalf("aggregate %q %+v", agg.SchemaVersion, agg.ClosureOptions)
		}
		n := 0
		for _, e := range agg.Features {
			if e.Report == nil {
				continue
			}
			n++
			if e.Report.SchemaVersion != "1.5" || !reflect.DeepEqual(e.Report.ClosureOptions, want) {
				t.Fatalf("%s: %q %+v", e.Slug, e.Report.SchemaVersion, e.Report.ClosureOptions)
			}
		}
		if n < 4 {
			t.Fatalf("%d reports", n)
		}
		var h strings.Builder
		agg.WriteHumanAggregate(&h)
		lines := strings.SplitN(h.String(), "\n", 3)
		if lines[1] != want.HumanLine() || strings.Count(h.String(), want.HumanLine()+"\n") != 1+n {
			t.Fatalf("aggregate human head %q", lines[:2])
		}
		def, err := RunVerifyAll(f.s, VerifyOptions{NoWrite: true})
		if err != nil || def.SchemaVersion != "1.0" || def.ClosureOptions != nil {
			t.Fatalf("default aggregate %v %+v", err, def)
		}
	})
	sub("A6-T38/all-skipped-or-error", func(t *testing.T) {
		f := newOverlapFixture(t)
		if _, err := f.s.AddFeature(store.AddFeatureInput{Title: "draft", Slug: "draft", Request: "x"}); err != nil {
			t.Fatal(err)
		}
		if _, err := f.s.AddFeature(store.AddFeatureInput{Title: "broken", Slug: "broken", Request: "x"}); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(f.root, ".tpatch", "features", "broken", "status.json"), []byte("{not json"), 0o644); err != nil {
			t.Fatal(err)
		}
		agg, err := RunVerifyAll(f.s, VerifyOptions{NoWrite: true, Closure: a6UM})
		if err != nil {
			t.Fatal(err)
		}
		if agg.Summary.Passed+agg.Summary.Failed != 0 || agg.Summary.Skipped != 1 || agg.Summary.Error != 1 {
			t.Fatalf("summary %+v", agg.Summary)
		}
		if agg.SchemaVersion != "1.1" || !reflect.DeepEqual(agg.ClosureOptions, a6Dflt(true)) {
			t.Fatalf("all-skipped aggregate %q %+v", agg.SchemaVersion, agg.ClosureOptions)
		}
		j, err := json.Marshal(agg)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(j), `"closure_options":{`) || !strings.Contains(string(j), `"schema_version":"1.1"`) {
			t.Fatalf("aggregate JSON:\n%s", j)
		}
	})
	sub("A6-T38/limits-apply-to-every-feature", func(t *testing.T) {
		fx := a6E9(t, nil)
		agg, err := RunVerifyAll(fx.s, VerifyOptions{NoWrite: true, Closure: ClosureOptions{WalkLimit: 1}})
		if err != nil {
			t.Fatal(err)
		}
		for _, e := range agg.Features {
			if e.Slug != "client" {
				continue
			}
			v7 := checkByID(t, e.Report, CheckRecipeReplayClean).Remediation
			if e.Status != AggregateStatusFailed || !strings.HasSuffix(v7, remediationR29(a3TokWalkBound, "more than 1 commits from "+a6Anchor(t, fx)+" back to a landing of provider (limit set by --closure-walk-limit)")) {
				t.Fatalf("client under --all walk-limit 1: %s\n%s", e.Status, v7)
			}
			return
		}
		t.Fatal("no client row")
	})
}

// a6Tree snapshots every regular file under dir (path → bytes).
func a6Tree(t *testing.T, dir string) map[string]string {
	t.Helper()
	m := map[string]string{}
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(dir, p)
		if d.IsDir() {
			if d.Name() == ".git" {
				return filepath.SkipDir
			}
			m[rel+"/"] = ""
			return nil
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		m[rel] = string(b)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return m
}

// a6GitCounter puts a counting git shim on PATH; the func reads the count.
func a6GitCounter(t *testing.T) func() int {
	t.Helper()
	skipWithoutPOSIXGitShim(t)
	realGit := mustLookGit(t)
	dir := t.TempDir()
	log := filepath.Join(dir, "calls")
	script := "#!/bin/sh\necho x >> '" + log + "'\nexec " + realGit + " \"$@\"\n"
	if err := os.WriteFile(filepath.Join(dir, "git"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	return func() int {
		b, err := os.ReadFile(log)
		if errors.Is(err, fs.ErrNotExist) {
			return 0
		}
		if err != nil {
			t.Fatal(err)
		}
		return strings.Count(string(b), "x\n")
	}
}

func a6GroupMisc(t *testing.T, sub a5Runner) {
	sub("A6-T2/explicit-defaults", func(t *testing.T) {
		fx, _ := a5OneExplained(t)
		def := fx.verify("client")
		o := ClosureOptions{WalkLimit: 1024, FootprintLimit: 512, TouchingLimit: 32, ExplainingPathsLimit: 512, AllowUpstreamMergedGiven: true}
		r := a6Verify(t, fx, "client", o)
		a6RequireOptionRun(t, r, a6Dflt(false))
		x := *r
		x.SchemaVersion, x.ClosureOptions = def.SchemaVersion, nil
		a6SameReport(t, &x, def)
	})
	for name, o := range map[string]ClosureOptions{
		"walk": {WalkLimit: 1024}, "footprint": {FootprintLimit: 512}, "touching": {TouchingLimit: 32}, "explaining-paths": {ExplainingPathsLimit: 512},
	} {
		o := o
		sub("A6-T2/one-default-"+name, func(t *testing.T) {
			fx, _ := a5OneExplained(t)
			a6RequireOptionRun(t, a6Verify(t, fx, "client", o), a6Dflt(false))
		})
	}
	sub("A6-T3/false-alone", func(t *testing.T) {
		fx, _ := a5OneExplained(t)
		r := a6Verify(t, fx, "client", ClosureOptions{AllowUpstreamMergedGiven: true})
		a6RequireOptionRun(t, r, a6Dflt(false))
		if !strings.Contains(r.ClosureOptions.HumanLine(), " upstream-merged=off ") {
			t.Fatalf("human line %q", r.ClosureOptions.HumanLine())
		}
	})
	sub("A6-T36/memo-key", func(t *testing.T) {
		fx := a6E9(t, nil)
		ctx := a5ProofCtx(t, fx)
		anchor := a6Anchor(t, fx)
		count := a6CountDiffTree(t)
		base := func() a3Options {
			o := a3DefaultOptions
			o.starts = map[string]string{}
			return o
		}
		variants := []func(*a3Options){
			nil,
			func(o *a3Options) { o.walk++ },
			func(o *a3Options) { o.footprint++ },
			func(o *a3Options) { o.touching++ },
			func(o *a3Options) { o.xpaths++ },
			func(o *a3Options) { o.allowUpstreamMerged = true },
			func(o *a3Options) { o.starts["provider"] = fx.pLanding },
		}
		prove := func(v func(*a3Options)) {
			o := base()
			if v != nil {
				v(&o)
			}
			ctx.closureOptions = &o
			p := a3Prove(ctx, "client", "provider", ctx.inv.Entry("provider"), anchor, []string{fx.pLanding}, nil)
			if p.refusal != nil {
				t.Fatalf("proof refused: %+v", p.refusal)
			}
		}
		for _, v := range variants {
			prove(v)
		}
		if len(ctx.a3.closureMemo) != len(variants) {
			t.Fatalf("%d memo entries for %d distinct option sets", len(ctx.a3.closureMemo), len(variants))
		}
		calls := count()
		for _, v := range variants {
			prove(v)
		}
		// Equal components share: a start for another member, and the
		// given bits, do not split the key.
		prove(func(o *a3Options) { o.starts["other"] = fx.iLanding })
		prove(func(o *a3Options) { o.walkGiven, o.footprintGiven = true, true })
		if len(ctx.a3.closureMemo) != len(variants) || count() != calls {
			t.Fatalf("memo entries %d (want %d), diff-tree calls %d → %d", len(ctx.a3.closureMemo), len(variants), calls, count())
		}
	})
	sub("A6-T40/no-persistence", func(t *testing.T) {
		fx, _ := a5OneExplained(t)
		files := func(m map[string]string) map[string]string {
			out := map[string]string{}
			for k, v := range m {
				if !strings.HasSuffix(k, "/") {
					out[k] = v
				}
			}
			return out
		}
		first := files(a6Tree(t, fx.root))
		// A released --no-write run first, so directories it leaves
		// (the shadow parent) are part of the baseline.
		if d := fx.verify("client"); d.ExitCode != 0 {
			t.Fatalf("default run failed: %s", d.FailedAt)
		}
		before := a6Tree(t, fx.root)
		if !reflect.DeepEqual(first, files(before)) {
			t.Fatal("fixture: the default --no-write run changed a file")
		}
		r := a6Verify(t, fx, "client", a6UM)
		if r.ExitCode != 0 {
			t.Fatalf("option run failed: %s", r.FailedAt)
		}
		after := a6Tree(t, fx.root)
		if !reflect.DeepEqual(before, after) {
			for k, v := range after {
				if b, ok := before[k]; !ok || b != v {
					t.Errorf("changed or created: %s", k)
				}
			}
			for k := range before {
				if _, ok := after[k]; !ok {
					t.Errorf("removed: %s", k)
				}
			}
			t.FailNow()
		}
	})
	sub("A6-T40/library-guard-before-any-git", func(t *testing.T) {
		fx, _ := a5OneExplained(t)
		calls := a6GitCounter(t)
		before := a6Tree(t, fx.root)
		for _, o := range []ClosureOptions{a6UM, {WalkLimit: 1024}, {AllowUpstreamMergedGiven: true}} {
			r, err := RunVerify(fx.s, "client", VerifyOptions{Closure: o})
			if r != nil || err == nil || err.Error() != ClosureNoWriteMessage {
				t.Fatalf("RunVerify without NoWrite: %v %v", r, err)
			}
			a, err := RunVerifyAll(fx.s, VerifyOptions{Closure: o})
			if a != nil || err == nil || err.Error() != ClosureNoWriteMessage {
				t.Fatalf("RunVerifyAll without NoWrite: %v %v", a, err)
			}
		}
		if n := calls(); n != 0 {
			t.Fatalf("%d Git processes before the guard", n)
		}
		if !reflect.DeepEqual(before, a6Tree(t, fx.root)) {
			t.Fatal("the guard changed the store")
		}
		// Control: building the run context starts Git, so a guard
		// placed after it would be caught above.
		ctx := newVerifyRunContext(fx.s)
		ctx.closeA3()
		if calls() == 0 {
			t.Fatal("control: newVerifyRunContext started no Git process")
		}
	})
	sub("A6-T42/refused-report", func(t *testing.T) {
		fx := newA5Fixture(t)
		if _, err := fx.s.AddFeature(store.AddFeatureInput{Title: "draft", Slug: "draft", Request: "x"}); err != nil {
			t.Fatal(err)
		}
		r, err := RunVerify(fx.s, "draft", VerifyOptions{NoWrite: true, Closure: a6UM})
		if !IsRefused(err) || r == nil {
			t.Fatalf("pre-apply option run: %v %v", r, err)
		}
		a6RequireOptionRun(t, r, a6Dflt(true))
		d, err := RunVerify(fx.s, "draft", VerifyOptions{NoWrite: true})
		if !IsRefused(err) || d == nil {
			t.Fatalf("pre-apply default run: %v %v", d, err)
		}
		a6RequireDefaultRun(t, d)
		r.SchemaVersion, r.ClosureOptions = d.SchemaVersion, nil
		a6SameReport(t, r, d)
	})
	sub("A6-T43/r29-vocabulary", func(t *testing.T) {
		released := []string{
			"query-failed", "repository-selection", "non-ascii-path", "non-canonical-path",
			"path-alias-hazard", "context-invalidated", "replaced-history", "object-missing",
			"not-first-parent", "shallow-boundary", "merge-in-range", "walk-bound",
			"unsupported-member-patch", "footprint-bound", "start-not-clean",
			"unsupported-footprint-change", "footprint-unchanged", "landings-bound",
			"unexplained-commit", "multiple-attestations", "self-landing",
			"explaining-evidence", "explaining-state", "explaining-generation", "explaining-patch",
		}
		want := append(append([]string{}, released...), "walk-start-ineligible", "walk-start-not-reached")
		if !reflect.DeepEqual(a3R29Tokens, want) {
			t.Fatalf("R29 vocabulary %v, want %v", a3R29Tokens, want)
		}
		if got := remediationR29("walk-start-not-reached", "d"); got != "; historical closure (ADR-013 Amendment 5) could not explain it — walk-start-not-reached: d" {
			t.Fatalf("R29 text %q", got)
		}
	})
	a6GroupT47(sub)
}

// a6Permissive is every limit at its ceiling with upstream-merged on.
var a6Permissive = ClosureOptions{WalkLimit: ClosureWalkLimitCeiling, FootprintLimit: ClosureFootprintLimitCeiling,
	TouchingLimit: ClosureTouchingLimitCeiling, ExplainingPathsLimit: ClosureExplainingPathsLimitCeiling,
	AllowUpstreamMerged: true, AllowUpstreamMergedGiven: true}

// a6SameRefusal runs the default and the permissive option run of s and
// requires the same refusal and the same report apart from D58's fields.
func a6SameRefusal(t *testing.T, s *store.Store, token string, extra ...ClosureWalkStart) {
	t.Helper()
	def, _ := RunVerify(s, "client", VerifyOptions{NoWrite: true})
	o := a6Permissive
	o.WalkStarts = extra
	r, _ := RunVerify(s, "client", VerifyOptions{NoWrite: true, Closure: o})
	if def == nil || r == nil {
		t.Fatal("nil report")
	}
	if token == "" {
		if def.ExitCode == 0 || r.ExitCode != def.ExitCode || r.FailedAt != def.FailedAt {
			t.Fatalf("default exit %d %s, option run exit %d %s", def.ExitCode, def.FailedAt, r.ExitCode, r.FailedAt)
		}
	} else {
		a5RequireRefused(t, def, "provider", token)
		a5RequireRefused(t, r, "provider", token)
	}
	if r.SchemaVersion != "1.5" || r.ClosureOptions == nil {
		t.Fatalf("not an option run: %q", r.SchemaVersion)
	}
	r.SchemaVersion, r.ClosureOptions = def.SchemaVersion, nil
	a6SameReport(t, r, def)
}

func a6GroupT47(sub a5Runner) {
	start := func(fx *a5Fixture) []ClosureWalkStart {
		return []ClosureWalkStart{{Member: "provider", Commit: fx.pLanding}}
	}
	sub("A6-T47/repository-selection", func(t *testing.T) {
		fx := newA5Fixture(t)
		fx.upgrade()
		fx.client()
		t.Setenv("GIT_NAMESPACE", "")
		a6SameRefusal(t, fx.s, a3TokRepositorySelection, start(fx)...)
	})
	for _, s := range []struct{ name, op, existing, token string }{
		{"non-ascii-path", "src/cafe\u0301.go", "src/cafe\u0301.go", a3TokNonASCIIPath},
		{"non-canonical-path", "src/./new.go", "src/new.go", a3TokNonCanonicalPath},
	} {
		s := s
		sub("A6-T47/"+s.name, func(t *testing.T) {
			f := newA5Fixture(t)
			mustGit(t, f.root, "config", "core.precomposeUnicode", "false")
			f.edit(s.existing, "existing content\n")
			f.upgrade()
			f.feature("client", "provider")
			f.a5LandOps("client", []RecipeOperation{{Type: "write-file", Path: s.op, Content: "new content\n", PreimageHash: a5Empty()}}, a5Client, a5Body("CLIENT"))
			mustGit(t, f.root, "config", "core.precomposeUnicode", "true")
			a6SameRefusal(t, f.s, s.token, start(f)...)
		})
	}
	sub("A6-T47/path-alias-hazard-at-execution-root-W2", func(t *testing.T) {
		fx := newA5Fixture(t)
		fx.upgrade()
		fx.feature("client", "provider")
		fx.fLanding = fx.a5LandOps("client", []RecipeOperation{{PreimageHash: a5Empty(), Type: "write-file", Path: a5SDK, Content: "collides\n"}}, a5Client, a5Body("CLIENT"))
		saved := a3NewRootMeta
		a3NewRootMeta = func() rootMeta { return &a5W2Inconclusive{rootMeta: saved()} }
		defer func() { a3NewRootMeta = saved }()
		a6SameRefusal(t, fx.s, a3TokPathAliasHazard, start(fx)...)
	})
	sub("A6-T47/replaced-history", func(t *testing.T) {
		fx := newA5Fixture(t)
		fx.edit(a5Provider, a5Body("UNRECORDED"))
		c := fx.upgrade()
		fx.client()
		mustGit(t, fx.root, "replace", "--graft", c, fx.pLanding)
		a6SameRefusal(t, fx.s, a3TokReplacedHistory, start(fx)...)
	})
	sub("A6-T47/shallow-boundary", func(t *testing.T) {
		// White-box: U's parents are hidden (A6-T20's synthetic boundary).
		fx, _ := a5OneExplained(t)
		var got []*a3Refusal
		for _, o := range []ClosureOptions{{}, a6Permissive} {
			ctx := a5ProofCtx(t, fx)
			ctx.setClosureOptions(o)
			ctx.facts.ShallowBoundary = map[string]bool{fx.iLanding: true}
			p := a3Prove(ctx, "client", "provider", ctx.inv.Entry("provider"), a6Anchor(t, fx), []string{fx.pLanding}, nil)
			got = append(got, p.refusal)
		}
		if got[0] == nil || got[0].token != a3TokShallowBoundary || got[1] == nil || *got[0] != *got[1] {
			t.Fatalf("default %+v, permissive %+v", got[0], got[1])
		}
	})
	sub("A6-T47/execution-root-admission", func(t *testing.T) {
		fx := newA5Fixture(t)
		fx.upgrade()
		fx.client()
		saved := a3AdmitContextHook
		defer func() { a3AdmitContextHook = saved }()
		a3AdmitContextHook = func(dir, lab string) *a3Refusal {
			if lab == "root" {
				return a3Refuse(a3TokQueryFailed, "config-names@root")
			}
			return saved(dir, lab)
		}
		a6SameRefusal(t, fx.s, "", start(fx)...)
	})
}
