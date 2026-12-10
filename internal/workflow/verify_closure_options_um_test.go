package workflow

// A6-T25–A6-T33, A6-T35 and A6-T41: D62's upstream-merged opt-in. The
// real-command arm of A6-T25 and A6-T32(c) are in internal/cli.

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tesseracode/tesserapatch/internal/store"
)

func TestA6UpstreamMerged(t *testing.T) { a6GroupUpstream(t, a5RunAll(t)) }

var a6UM = ClosureOptions{AllowUpstreamMerged: true, AllowUpstreamMergedGiven: true}

// a6RequireUMExplained asserts A6-T25's positive surface: passed, the
// landing's state, and the new advisory directly after R28 in the report
// and in human output.
func a6RequireUMExplained(t *testing.T, fx *a5Fixture, r *VerifyReport, walked int) {
	t.Helper()
	a5RequireExplained(t, r, "provider", walked, "upgrade@"+fx.iLanding)
	if got := r.ClosureExplanations[0].Landings[0].State; got != "upstream_merged" {
		t.Fatalf("landing state %q, want upstream_merged", got)
	}
	want := "hard parent provider's historical-closure explanation uses the exact landing(s) upgrade@" + fx.iLanding +
		" of feature(s) in state upstream_merged (allowed by --closure-allow-upstream-merged); their recorded patches reproduced those commits' bytes and modes, but they are retired as upstream-merged and were not verified or replayed"
	at := -1
	for i, a := range r.Advisories {
		if a.Code == AdvisoryExplainedByRecordedLandings {
			at = i
		}
	}
	if at < 0 || at+1 >= len(r.Advisories) {
		t.Fatalf("advisories %+v: no advisory after R28", r.Advisories)
	}
	a := r.Advisories[at+1]
	if a.Code != AdvisoryExplainedByUpstreamMergedLanding || a.Slug != "provider" || a.Severity != "warn" || a.Message != want {
		t.Fatalf("advisory after R28 %+v, want %s %q", a, AdvisoryExplainedByUpstreamMergedLanding, want)
	}
	n := 0
	for _, x := range r.Advisories {
		if x.Code == AdvisoryExplainedByUpstreamMergedLanding {
			n++
		}
	}
	if n != 1 {
		t.Fatalf("%d %s advisories", n, AdvisoryExplainedByUpstreamMergedLanding)
	}
	j, h := a5Rendered(t, r)
	if !strings.Contains(j, `"state": "upstream_merged"`) {
		t.Fatalf("JSON lacks the landing state:\n%s", j)
	}
	r28 := "  ! [warn] " + AdvisoryExplainedByRecordedLandings + " — " + a6R28(t, r) + "\n"
	um := "  ! [warn] " + AdvisoryExplainedByUpstreamMergedLanding + " — " + want + "\n"
	if !strings.Contains(h, r28+um) {
		t.Fatalf("human output lacks R28 directly followed by the advisory:\n%s", h)
	}
	a6RequireOptionRun(t, r, a6Dflt(true))
}

// a6UMRefused asserts an explaining-state refusal with the detail.
func a6UMRefused(t *testing.T, fx *a5Fixture, o ClosureOptions, detail string) *VerifyReport {
	t.Helper()
	r := a6Verify(t, fx, "client", o)
	a6RequireR29(t, r, "provider", a3TokExplainingState, fx.iLanding+", upgrade: "+detail)
	return r
}

// a6UMProve proves provider for client in a fresh context whose
// inventory is captured before after() runs.
func a6UMProve(t *testing.T, fx *a5Fixture, after func()) *closureProof {
	t.Helper()
	ctx := a5ProofCtx(t, fx)
	ctx.setClosureOptions(a6UM)
	after()
	return a3Prove(ctx, "client", "provider", ctx.inv.Entry("provider"), a6Anchor(t, fx), []string{fx.pLanding}, nil)
}

func a6GroupUpstream(t *testing.T, sub a5Runner) {
	sub("A6-T25/consistent-confirmed-upstreamed", func(t *testing.T) {
		fx := a6E9(t, a6Retired("confirmed-upstreamed"))
		a6RequireUMExplained(t, fx, a6Verify(t, fx, "client", a6UM), 2)
	})
	sub("A6-T25/consistent-legacy-empty-verdict", func(t *testing.T) {
		fx := a6E9(t, a6Retired(""))
		a6RequireUMExplained(t, fx, a6Verify(t, fx, "client", a6UM), 2)
	})
	sub("A6-T25/applied-x-has-no-state", func(t *testing.T) {
		fx := a6E9(t, nil)
		r := a6Verify(t, fx, "client", a6UM)
		a5RequireExplained(t, r, "provider", 2, "upgrade@"+fx.iLanding)
		if r.ClosureExplanations[0].Landings[0].State != "" {
			t.Fatalf("applied X carries state %q", r.ClosureExplanations[0].Landings[0].State)
		}
		if _, ok := advisoryByCode(r, AdvisoryExplainedByUpstreamMergedLanding); ok {
			t.Fatal("applied X raised the upstream-merged advisory")
		}
		if j, _ := a5Rendered(t, r); strings.Contains(j, `"upstream_merged"`) {
			t.Fatalf("applied X renders a state:\n%s", j)
		}
		a6RequireOptionRun(t, r, a6Dflt(true))
	})
	sub("A6-T26/flag-off-default-run", func(t *testing.T) {
		fx := a6E9(t, a6Retired("confirmed-upstreamed"))
		r := fx.verify("client")
		a6RequireR29(t, r, "provider", a3TokExplainingState, fx.iLanding+", upgrade: state upstream_merged")
		a6RequireDefaultRun(t, r)
	})
	sub("A6-T26/flag-explicitly-false", func(t *testing.T) {
		fx := a6E9(t, a6Retired("confirmed-upstreamed"))
		r := a6UMRefused(t, fx, ClosureOptions{AllowUpstreamMergedGiven: true}, "state upstream_merged")
		a6RequireOptionRun(t, r, a6Dflt(false))
	})
	inconsistent := map[string]func(*store.FeatureStatus){
		"outcome-empty": func(st *store.FeatureStatus) {
			a6Retired("confirmed-upstreamed")(st)
			st.Reconcile.Outcome = ""
		},
		"outcome-reapplied": func(st *store.FeatureStatus) {
			a6Retired("")(st)
			st.Reconcile.Outcome = store.ReconcileReapplied
		},
		"verdict-false-positive": a6Retired("false-positive"),
	}
	for _, name := range []string{"outcome-empty", "outcome-reapplied", "verdict-false-positive"} {
		mutate := inconsistent[name]
		sub("A6-T27/"+name, func(t *testing.T) {
			fx := a6E9(t, mutate)
			a6UMRefused(t, fx, a6UM, "state upstream_merged without confirmed retirement")
		})
	}
	sub("A6-T27/inventory-not-disk", func(t *testing.T) {
		fx := a6E9(t, a6Retired("false-positive"))
		// Captured inconsistent, made consistent on disk afterwards.
		p := a6UMProve(t, fx, func() { a6Status(t, fx, "upgrade", a6Retired("confirmed-upstreamed")) })
		if p.refusal == nil || p.refusal.token != a3TokExplainingState || !strings.Contains(p.refusal.detail, "without confirmed retirement") {
			t.Fatalf("disk read instead of the inventory: %+v", p.refusal)
		}
		// Captured consistent, made inconsistent on disk afterwards.
		fx = a6E9(t, a6Retired("confirmed-upstreamed"))
		p = a6UMProve(t, fx, func() { a6Status(t, fx, "upgrade", a6Retired("false-positive")) })
		if p.refusal != nil || len(p.explanation.Landings) != 1 || p.explanation.Landings[0].State != "upstream_merged" {
			t.Fatalf("disk read instead of the inventory: %+v %+v", p.refusal, p.explanation)
		}
	})
	for _, state := range []store.FeatureState{store.StateRejected, store.StateUnapplied, store.StateBlocked, store.StateDefined} {
		state := state
		sub("A6-T28/"+string(state), func(t *testing.T) {
			fx := a6E9(t, func(st *store.FeatureStatus) {
				st.State = state
				st.Reconcile.Outcome = store.ReconcileUpstreamed
				st.Reconcile.ReviewVerdict = "confirmed-upstreamed"
			})
			a6UMRefused(t, fx, a6UM, "state "+string(state))
		})
	}
	sub("A6-T29/untrailered-adoption", func(t *testing.T) {
		fx := newA5Fixture(t)
		fx.upgrade()
		adopt := a5Amend(t, fx.root, "adopt the upstream upgrade", "no trailers here")
		fx.iLanding = adopt
		a6Status(t, fx, "upgrade", a6Retired("confirmed-upstreamed"))
		fx.client()
		r := a6Verify(t, fx, "client", a6UM)
		a6RequireR29(t, r, "provider", a3TokUnexplainedCommit, adopt+" changes \""+a5Provider+"\" and carries no Tpatch-Feature trailer")
	})
	sub("A6-T30/cherry-pick-with-copied-trailers", func(t *testing.T) {
		fx := newA5Fixture(t)
		fx.upgrade()
		mustGit(t, fx.root, "commit", "-q", "--allow-empty", "-m", "adopt upstream upgrade (cherry-picked)", "-m", a5HeadMessageBlockAt(t, fx.root, fx.iLanding))
		a6Status(t, fx, "upgrade", a6Retired("confirmed-upstreamed"))
		fx.client()
		r := a6Verify(t, fx, "client", a6UM)
		a6RequireR29(t, r, "provider", a3TokExplainingEvidence, fx.iLanding+", upgrade: 2 matching attestations")
	})
	sub("A6-T31/upstream-pointers-are-not-evidence", func(t *testing.T) {
		fx := newA5Fixture(t)
		fx.upgrade()
		adopt := a5Amend(t, fx.root, "adopt the upstream upgrade", "no trailers here")
		a6Status(t, fx, "upgrade", func(st *store.FeatureStatus) {
			a6Retired("confirmed-upstreamed")(st)
			st.Reconcile.UpstreamCommit = adopt
		})
		fx.feature("sdkuser")
		a6Status(t, fx, "sdkuser", func(st *store.FeatureStatus) {
			st.DependsOn = append(st.DependsOn, store.Dependency{Slug: "upgrade", Kind: store.DependencyKindSoft, SatisfiedBy: adopt})
		})
		fx.client()
		r := a6Verify(t, fx, "client", a6UM)
		a6RequireR29(t, r, "provider", a3TokUnexplainedCommit, adopt+" changes \""+a5Provider+"\" and carries no Tpatch-Feature trailer")
	})
	sub("A6-T32/a-patch-removed", func(t *testing.T) {
		fx := a6E9(t, a6Retired("confirmed-upstreamed"))
		if err := os.Remove(artifactPath(fx.root, "upgrade", "post-apply.patch")); err != nil {
			t.Fatal(err)
		}
		r := a6Verify(t, fx, "client", a6UM)
		a6RequireR29(t, r, "provider", a3TokExplainingEvidence, fx.iLanding+" names upgrade, whose canonical patch is absent")
	})
	sub("A6-T32/b-generation-stale", func(t *testing.T) {
		fx := a6E9(t, a6Retired("confirmed-upstreamed"))
		m, err := store.LoadPatchGenerations(fx.s, "upgrade")
		if err != nil {
			t.Fatal(err)
		}
		m.Generations[len(m.Generations)-1].PatchSHA256 = strings.Repeat("0", 64)
		if err := store.SavePatchGenerations(fx.s, m); err != nil {
			t.Fatal(err)
		}
		r := a6Verify(t, fx, "client", a6UM)
		a6RequireR29(t, r, "provider", a3TokExplainingGeneration, fx.iLanding+", upgrade: latest patch generation does not record the current canonical patch")
	})
	sub("A6-T32/c-feature-removed", func(t *testing.T) {
		fx := a6E9(t, a6Retired("confirmed-upstreamed"))
		if err := os.RemoveAll(filepath.Join(fx.root, ".tpatch", "features", "upgrade")); err != nil {
			t.Fatal(err)
		}
		r := a6Verify(t, fx, "client", a6UM)
		a6RequireR29(t, r, "provider", a3TokExplainingEvidence, fx.iLanding+" names upgrade, which is not a readable recorded feature")
	})
	sub("A6-T33/adoption-through-a-merge", func(t *testing.T) {
		fx := newA5Fixture(t)
		main := strings.TrimSpace(mustGit(t, fx.root, "rev-parse", "--abbrev-ref", "HEAD"))
		mustGit(t, fx.root, "checkout", "-q", "-b", "side")
		fx.upgrade()
		mustGit(t, fx.root, "checkout", "-q", main)
		mustGit(t, fx.root, "merge", "-q", "--no-ff", "-m", "merge the upstream adoption", "side")
		merge := gitHeadOf(t, fx.root)
		a6Status(t, fx, "upgrade", a6Retired("confirmed-upstreamed"))
		fx.client()
		r := a6Verify(t, fx, "client", a6UM)
		a6RequireR29(t, r, "provider", a3TokMergeInRange, "commit "+merge+" is a merge with 2 parents")
	})
	sub("A6-T35/upstream-merged-member-skipped-as-released", func(t *testing.T) {
		fx, _ := a5OneExplained(t)
		a6Status(t, fx, "provider", a6Retired("confirmed-upstreamed"))
		def := fx.verify("client")
		r := a6Verify(t, fx, "client", a6UM)
		a6RequireOptionRun(t, r, a6Dflt(true))
		if len(r.ClosureExplanations) != 0 {
			t.Fatalf("an upstream_merged member was proven: %+v", r.ClosureExplanations)
		}
		x := *r
		x.SchemaVersion, x.ClosureOptions = def.SchemaVersion, nil
		a6SameReport(t, &x, def)
	})
	sub("A6-T35/upstream-merged-target-as-released", func(t *testing.T) {
		fx := a6E9(t, a6Retired("confirmed-upstreamed"))
		def := fx.verify("upgrade")
		r := a6Verify(t, fx, "upgrade", a6UM)
		if r.ClosureOptions == nil || r.SchemaVersion != "1.5" {
			t.Fatalf("option run on an upstream_merged target: schema %q options %+v", r.SchemaVersion, r.ClosureOptions)
		}
		x := *r
		x.SchemaVersion, x.ClosureOptions = def.SchemaVersion, nil
		a6SameReport(t, &x, def)
	})
	sub("A6-T35/x-equal-to-target-is-self-landing", func(t *testing.T) {
		fx := a6E9(t, a6Retired("confirmed-upstreamed"))
		ctx := a5ProofCtx(t, fx)
		ctx.setClosureOptions(a6UM)
		p := a3Prove(ctx, "upgrade", "provider", ctx.inv.Entry("provider"), a6Anchor(t, fx), []string{fx.pLanding}, nil)
		if p.refusal == nil || p.refusal.token != a3TokSelfLanding || p.refusal.detail != fx.iLanding+" lands upgrade" {
			t.Fatalf("X = T: %+v, want self-landing", p.refusal)
		}
	})
	sub("A6-T41/head-moves-withdraws-upstream-merged", func(t *testing.T) {
		fx := a6E9(t, a6Retired("confirmed-upstreamed"))
		var captured string
		r := a6SnapshotVerify(t, fx, a6UM, func() {
			captured = gitHeadOf(t, fx.root)
			mustGit(t, fx.root, "commit", "--allow-empty", "-q", "-m", "moved")
		})
		a5RequireWithdrawn(t, r, "verify aborted: captured HEAD "+captured+" could not be confirmed; historical closure evidence supporting client (members: provider) is withdrawn")
		if _, ok := advisoryByCode(r, AdvisoryExplainedByUpstreamMergedLanding); ok {
			t.Fatal("upstream-merged advisory after instability")
		}
		a6RequireOptionRun(t, r, a6Dflt(true))
	})
}

// a5HeadMessageBlockAt is the trailer block of commit c.
func a5HeadMessageBlockAt(t *testing.T, root, c string) string {
	t.Helper()
	msg := mustGit(t, root, "log", "-1", "--format=%B", c)
	parts := strings.Split(strings.TrimSpace(msg), "\n\n")
	return parts[len(parts)-1]
}

// a6SnapshotVerify is a5SnapshotRun for an option run on fx: mutate runs
// once W2 has closed (arbitration done).
func a6SnapshotVerify(t *testing.T, fx *a5Fixture, o ClosureOptions, mutate func()) *VerifyReport {
	t.Helper()
	oldMeta, oldHook := a3NewRootMeta, a3RunStateHook
	defer func() { a3NewRootMeta, a3RunStateHook = oldMeta, oldHook }()
	var st *a3RunState
	a3RunStateHook = func(s *a3RunState) { st = s }
	fired := false
	a3NewRootMeta = func() rootMeta {
		m := &a5ScriptMeta{inner: oldMeta()}
		m.onClose = func(k int) error {
			if k == 2 && !fired {
				fired = true
				mutate()
			}
			return nil
		}
		return m
	}
	r := a6Verify(t, fx, "client", o)
	if !fired || st == nil {
		t.Fatalf("injection point not reached (fired=%v)", fired)
	}
	return r
}
