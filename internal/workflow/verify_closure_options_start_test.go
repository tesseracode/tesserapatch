package workflow

// A6-T15–A6-T22, A6-T24 and A6-T46: D61's requested walk start.

import (
	"encoding/json"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestA6Start(t *testing.T) { a6GroupStart(t, a5RunAll(t)) }

// a6Start is one --closure-start for provider.
func a6Start(commit string) ClosureOptions {
	return ClosureOptions{WalkStarts: []ClosureWalkStart{{Member: "provider", Commit: commit}}}
}

// a6ForgedAttestation is an empty commit carrying provider's trailers
// with a patch digest that is not provider's: not an exact landing.
func a6ForgedAttestation(t *testing.T, fx *a5Fixture) string {
	t.Helper()
	lines := strings.Split(trailerBlockFor(t, fx.s, fx.root, "provider"), "\n")
	for i, l := range lines {
		if strings.HasPrefix(l, "Tpatch-Patch-SHA: ") {
			lines[i] = "Tpatch-Patch-SHA: " + strings.Repeat("1", 64)
		}
	}
	mustGit(t, fx.root, "commit", "-q", "--allow-empty", "-m", "inexact provider attestation", "-m", strings.Join(lines, "\n"))
	return gitHeadOf(t, fx.root)
}

// a6Attest is an empty exact landing of provider at HEAD.
func a6Attest(t *testing.T, fx *a5Fixture) string {
	t.Helper()
	mustGit(t, fx.root, "commit", "-q", "--allow-empty", "-m", "attest provider", "-m", trailerBlockFor(t, fx.s, fx.root, "provider"))
	return gitHeadOf(t, fx.root)
}

// a6SameReport requires two reports to render identical JSON and human
// bytes, and the same persisted record, apart from verified_at.
func a6SameReport(t *testing.T, a, b *VerifyReport) {
	t.Helper()
	x, y := *a, *b
	x.VerifiedAt, y.VerifiedAt = "", ""
	x.Persisted.VerifiedAt, y.Persisted.VerifiedAt = "", ""
	if ja, jb := a5RenderedNoTime(t, &x), a5RenderedNoTime(t, &y); ja != jb {
		t.Fatalf("rendered reports differ:\n%s\n---\n%s", ja, jb)
	}
	pa, _ := json.Marshal(x.Persisted)
	pb, _ := json.Marshal(y.Persisted)
	if string(pa) != string(pb) {
		t.Fatalf("persisted records differ: %s vs %s", pa, pb)
	}
}

func a5RenderedNoTime(t *testing.T, r *VerifyReport) string {
	t.Helper()
	j, h := a5Rendered(t, r)
	return j + "\n" + h
}

func a6GroupStart(t *testing.T, sub a5Runner) {
	sub("A6-T15/start-at-L1-passes", func(t *testing.T) {
		e := a6E7(t)
		r := a6Verify(t, e.a5Fixture, "client", a6Start(e.l1))
		a5RequireExplained(t, r, "provider", 2, "upgrade@"+e.iLanding)
		x := r.ClosureExplanations[0]
		if x.MemberLandingCommit != e.l1 || x.DefaultStartCommit != e.l2 {
			t.Fatalf("explanation %+v, want member_landing_commit L1 %s and default_start_commit L2 %s", x, e.l1, e.l2)
		}
		want := "; the walk started at the requested landing " + e.l1 + " (--closure-start), not at the default start " + e.l2 + ", and examined 2 commits"
		if !strings.HasSuffix(a6R28(t, r), want) {
			t.Fatalf("R28 %q lacks the start suffix %q", a6R28(t, r), want)
		}
		a6RequireOptionRun(t, r, a6Dflt(false, "provider", e.l1))
		if !strings.Contains(r.ClosureOptions.HumanLine(), " starts=provider@"+e.l1) {
			t.Fatal(r.ClosureOptions.HumanLine())
		}
		j, _ := a5Rendered(t, r)
		if !strings.Contains(j, `"default_start_commit": "`+e.l2+`"`) {
			t.Fatalf("JSON lacks default_start_commit:\n%s", j)
		}
	})
	sub("A6-T15/default-run-start-not-clean", func(t *testing.T) {
		e := a6E7(t)
		r := e.verify("client")
		a5RequireRefusedNaming(t, r, "provider", a3TokStartNotClean, e.l2+": ")
		a6RequireDefaultRun(t, r)
	})
	sub("A6-T16/start-equals-default", func(t *testing.T) {
		fx, _ := a5OneExplained(t)
		def := fx.verify("client")
		r := a6Verify(t, fx, "client", a6Start(fx.pLanding))
		a5RequireExplained(t, r, "provider", 1, "upgrade@"+fx.iLanding)
		x, d := r.ClosureExplanations[0], def.ClosureExplanations[0]
		if x.DefaultStartCommit != fx.pLanding || x.MemberLandingCommit != fx.pLanding {
			t.Fatalf("explanation %+v: default_start_commit must equal member_landing_commit", x)
		}
		x.DefaultStartCommit = ""
		if !reflect.DeepEqual(x, d) {
			t.Fatalf("start = default changed the explanation: %+v vs %+v", x, d)
		}
		want := a6R28(t, def) + "; the walk started at the requested landing " + fx.pLanding + " (--closure-start), which is also the default start, and examined 1 commits"
		if got := a6R28(t, r); got != want {
			t.Fatalf("R28 %q, want %q", got, want)
		}
		j, _ := a5Rendered(t, r)
		if !strings.Contains(j, `"default_start_commit": "`+fx.pLanding+`"`) {
			t.Fatalf("JSON omits an equal default_start_commit:\n%s", j)
		}
	})
	ineligible := func(t *testing.T, fx *a5Fixture, s string) {
		t.Helper()
		n := a6CountDiffTree(t)
		r := a6Verify(t, fx, "client", a6Start(s))
		a6RequireR29(t, r, "provider", a3TokWalkStartIneligible, s+" is not an exact landing of provider reachable from the captured HEAD")
		if n() != 0 {
			t.Fatalf("%d diff-tree touch queries ran before the ineligible start refused", n())
		}
		a6RequireOptionRun(t, r, a6Dflt(false, "provider", s))
	}
	sub("A6-T17/a-unknown-full-id", func(t *testing.T) {
		fx, _ := a5OneExplained(t)
		ineligible(t, fx, strings.Repeat("0123456789", 4))
	})
	sub("A6-T17/b-another-features-landing", func(t *testing.T) {
		fx, _ := a5OneExplained(t)
		ineligible(t, fx, fx.iLanding)
	})
	sub("A6-T17/c-inexact-trailers", func(t *testing.T) {
		fx := newA5Fixture(t)
		forged := a6ForgedAttestation(t, fx)
		fx.upgrade()
		fx.client()
		ineligible(t, fx, forged)
	})
	sub("A6-T17/d-untrailered-content-commit", func(t *testing.T) {
		e := a6E7(t)
		ineligible(t, e.a5Fixture, e.c0)
	})
	sub("A6-T18/second-parent-only", func(t *testing.T) {
		fx, _, _ := a6UntraileredM(t)
		main := strings.TrimSpace(mustGit(t, fx.root, "rev-parse", "--abbrev-ref", "HEAD"))
		mustGit(t, fx.root, "checkout", "-q", "-b", "side")
		s := a6Attest(t, fx)
		mustGit(t, fx.root, "checkout", "-q", main)
		fx.upgrade()
		mustGit(t, fx.root, "merge", "-q", "--no-ff", "-m", "merge side", "side")
		fx.client()
		r := a6Verify(t, fx, "client", a6Start(s))
		a6RequireR29(t, r, "provider", a3TokWalkStartNotReached, "the requested landing "+s+" of provider is not on the first-parent chain from "+a6Anchor(t, fx))
	})
	sub("A6-T18/newer-than-anchor", func(t *testing.T) {
		e := a6E7(t)
		s := a6Attest(t, e.a5Fixture)
		r := a6Verify(t, e.a5Fixture, "client", a6Start(s))
		a6RequireR29(t, r, "provider", a3TokWalkStartNotReached, "the requested landing "+s+" of provider is not on the first-parent chain from "+e.l2)
		a6RequireOptionRun(t, r, a6Dflt(false, "provider", s))
	})
	sub("A6-T19/newer-touching-landing-of-member", func(t *testing.T) {
		fx := newA5Fixture(t)
		// undo (a recorded feature) restores the seed; L' is a newer
		// exact landing of provider that changes F the same way P did.
		fx.feature("undo")
		undo := fx.land("undo", a5Provider, a5Body(""), true)
		mustWriteFile(t, filepath.Join(fx.root, a5Provider), a5Body("PROVIDER"))
		mustGit(t, fx.root, "add", "-A")
		mustGit(t, fx.root, "commit", "-q", "-m", "provider again", "-m", trailerBlockFor(t, fx.s, fx.root, "provider"))
		newer := gitHeadOf(t, fx.root)
		fx.upgrade()
		fx.client()
		a5RequireExplained(t, fx.verify("client"), "provider", 1, "upgrade@"+fx.iLanding)
		r := a6Verify(t, fx, "client", a6Start(fx.pLanding))
		a6RequireR29(t, r, "provider", a3TokSelfLanding, newer+" lands provider")
		_ = undo
	})
	sub("A6-T21/start-beyond-the-walk-bound", func(t *testing.T) {
		fx := a6E3(t)
		r := a6Verify(t, fx, "client", a6Start(fx.pLanding))
		a6RequireR29(t, r, "provider", a3TokWalkBound, "more than 1024 commits from "+a6Anchor(t, fx)+" back to the requested landing "+fx.pLanding+" of provider")
		a6RequireOptionRun(t, r, a6Dflt(false, "provider", fx.pLanding))
	})
	sub("A6-T22/merge-between-anchor-and-start", func(t *testing.T) {
		fx := newA5Fixture(t)
		main := strings.TrimSpace(mustGit(t, fx.root, "rev-parse", "--abbrev-ref", "HEAD"))
		mustGit(t, fx.root, "checkout", "-q", "-b", "side")
		mustWriteFile(t, filepath.Join(fx.root, "src", "side.txt"), "side\n")
		mustGit(t, fx.root, "add", "-A")
		mustGit(t, fx.root, "commit", "-q", "-m", "side")
		mustGit(t, fx.root, "checkout", "-q", main)
		mustGit(t, fx.root, "merge", "-q", "--no-ff", "-m", "merge side", "side")
		merge := gitHeadOf(t, fx.root)
		fx.upgrade()
		fx.client()
		r := a6Verify(t, fx, "client", a6Start(fx.pLanding))
		a6RequireR29(t, r, "provider", a3TokMergeInRange, "commit "+merge+" is a merge with 2 parents")
	})
	sub("A6-T24/unused-start", func(t *testing.T) {
		fx, _ := a5OneExplained(t)
		def := fx.verify("client")
		o := ClosureOptions{WalkStarts: []ClosureWalkStart{{Member: "upgrade", Commit: fx.iLanding}}}
		r := a6Verify(t, fx, "client", o)
		a6RequireOptionRun(t, r, a6Dflt(false, "upgrade", fx.iLanding))
		x := *r
		x.SchemaVersion, x.ClosureOptions = def.SchemaVersion, nil
		a6SameReport(t, &x, def)
	})
	sub("A6-T46/start-order-is-irrelevant", func(t *testing.T) {
		e := a6E7(t)
		a := ClosureOptions{WalkStarts: []ClosureWalkStart{{Member: "provider", Commit: e.l1}, {Member: "upgrade", Commit: e.iLanding}}}
		b := ClosureOptions{WalkStarts: []ClosureWalkStart{{Member: "upgrade", Commit: e.iLanding}, {Member: "provider", Commit: e.l1}}}
		ra := a6Verify(t, e.a5Fixture, "client", a)
		rb := a6Verify(t, e.a5Fixture, "client", b)
		a6RequireOptionRun(t, ra, a6Dflt(false, "provider", e.l1, "upgrade", e.iLanding))
		a6SameReport(t, ra, rb)
	})
	sub("A6-T20/shallow-boundary-before-start", func(t *testing.T) {
		fx, _ := a5OneExplained(t)
		ctx := a5ProofCtx(t, fx)
		ctx.setClosureOptions(a6Start(fx.pLanding))
		// U's parents are hidden: S lies beyond the boundary.
		ctx.facts.ShallowBoundary = map[string]bool{fx.iLanding: true}
		if ref := a3StartPrecheck(ctx, fx.iLanding, "provider", fx.pLanding); ref != nil {
			t.Fatalf("precheck refused at a shallow boundary: %+v", ref)
		}
		p := a3Prove(ctx, "client", "provider", ctx.inv.Entry("provider"), fx.iLanding, []string{fx.pLanding}, nil)
		if p.refusal == nil || p.refusal.token != a3TokShallowBoundary {
			t.Fatalf("want shallow-boundary, got %+v", p.refusal)
		}
	})
	sub("A6-T20/shallow-root-is-not-a-true-root", func(t *testing.T) {
		fx, _ := a5OneExplained(t)
		s := a6Attest(t, fx)
		ctx := a5ProofCtx(t, fx)
		ctx.setClosureOptions(a6Start(s))
		ctx.facts.Shallow = true
		if ref := a3StartPrecheck(ctx, fx.iLanding, "provider", s); ref != nil {
			t.Fatalf("precheck refused at a shallow root: %+v", ref)
		}
		p := a3Prove(ctx, "client", "provider", ctx.inv.Entry("provider"), fx.iLanding, []string{fx.pLanding, s}, nil)
		if p.refusal == nil || p.refusal.token != a3TokShallowBoundary {
			t.Fatalf("want shallow-boundary, got %+v", p.refusal)
		}
		// The same history unshallow is a true root: walk-start-not-reached.
		ctx = a5ProofCtx(t, fx)
		ctx.setClosureOptions(a6Start(s))
		p = a3Prove(ctx, "client", "provider", ctx.inv.Entry("provider"), fx.iLanding, []string{fx.pLanding, s}, nil)
		if p.refusal == nil || p.refusal.token != a3TokWalkStartNotReached {
			t.Fatalf("want walk-start-not-reached, got %+v", p.refusal)
		}
	})
}
