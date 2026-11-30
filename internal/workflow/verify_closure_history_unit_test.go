package workflow

// Unit-level A5 rows: the (T, M, A) proof memo (A5-T12, A5-T13), the
// synthetic shallow walk (A5-T31), the X-patch bound and parser
// (A5-T51) and the inherited relative config-file selection (A5-T74).

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/tesseracode/tesserapatch/internal/gitutil"
	"github.com/tesseracode/tesserapatch/internal/store"
)

func a5ProofCtx(t *testing.T, fx *a5Fixture) *verifyRunContext {
	t.Helper()
	s, err := store.Open(fx.root)
	if err != nil {
		t.Fatal(err)
	}
	ctx := newVerifyRunContext(s)
	if ctx.a3 == nil || ctx.a3.rootRefusal != nil {
		t.Fatalf("precondition: clean A3 admission, got %+v", ctx.a3)
	}
	return ctx
}

type a5ProofView struct {
	token, detail string
	expl          VerifyClosureExplanation
}

func a5View(p *closureProof) a5ProofView {
	v := a5ProofView{expl: p.explanation}
	v.expl.Landings = append([]VerifyClosureLanding(nil), p.explanation.Landings...)
	if p.refusal != nil {
		v.token, v.detail = p.refusal.token, p.refusal.detail
	}
	return v
}

func TestA5ClosureRowsUnitProof(t *testing.T) {
	fx, _ := a5OneExplained(t)
	att := []string{fx.pLanding}
	prove := func(ctx *verifyRunContext, target string) *closureProof {
		e := ctx.inv.Entry("provider")
		if e == nil {
			t.Fatal("provider entry missing")
		}
		return a3Prove(ctx, target, "provider", e, fx.iLanding, att, nil)
	}
	fresh := map[string]a5ProofView{}
	for _, target := range []string{"upgrade", "client"} {
		fresh[target] = a5View(prove(a5ProofCtx(t, fx), target))
	}
	if fresh["upgrade"].token != a3TokSelfLanding || !strings.Contains(fresh["upgrade"].detail, fx.iLanding+" lands upgrade") {
		t.Fatalf("T = X: %+v, want self-landing", fresh["upgrade"])
	}
	if fresh["client"].token != "" || len(fresh["client"].expl.Landings) != 1 ||
		fresh["client"].expl.Landings[0] != (VerifyClosureLanding{Slug: "upgrade", Commit: fx.iLanding}) {
		t.Fatalf("T' explained: %+v", fresh["client"])
	}
	for _, order := range [][]string{{"upgrade", "client"}, {"client", "upgrade"}} {
		order := order
		t.Run("A5-T13/"+order[0]+"-first", func(t *testing.T) {
			ctx := a5ProofCtx(t, fx)
			for _, target := range order {
				if got := a5View(prove(ctx, target)); !reflect.DeepEqual(got, fresh[target]) {
					t.Fatalf("%s on a shared context: %+v, fresh %+v", target, got, fresh[target])
				}
			}
			for _, target := range order {
				if got := a5View(prove(ctx, target)); !reflect.DeepEqual(got, fresh[target]) {
					t.Fatalf("%s memo hit: %+v, fresh %+v", target, got, fresh[target])
				}
			}
		})
	}
	t.Run("A5-T13/cached-result-mutated-by-caller", func(t *testing.T) {
		ctx := a5ProofCtx(t, fx)
		p := prove(ctx, "client")
		p.explanation.Landings[0].Slug = "mutated"
		p.explanation.Member = "mutated"
		p.lexTuples = nil
		q := prove(ctx, "upgrade")
		q.refusal.token = "mutated"
		if got := a5View(prove(ctx, "client")); !reflect.DeepEqual(got, fresh["client"]) {
			t.Fatalf("caller mutation reached the memo: %+v", got)
		}
		if got := a5View(prove(ctx, "upgrade")); !reflect.DeepEqual(got, fresh["upgrade"]) {
			t.Fatalf("caller mutation reached the memo: %+v", got)
		}
	})
	t.Run("A5-T12/nested-landing-slice-mutated", func(t *testing.T) {
		ctx := a5ProofCtx(t, fx)
		p := prove(ctx, "client")
		l := p.explanation.Landings
		l[0] = VerifyClosureLanding{Slug: "x", Commit: "y"}
		_ = append(l[:0], VerifyClosureLanding{Slug: "z"})
		if got := a5View(prove(ctx, "client")); !reflect.DeepEqual(got, fresh["client"]) {
			t.Fatalf("a later fresh copy is not intact: %+v", got)
		}
	})
	t.Run("A5-T12/x-mutable-memo-seeded-terminal", func(t *testing.T) {
		ctx := a5ProofCtx(t, fx)
		// The released mutable memo is X's terminal stale state; D50
		// reads only its own private evidence.
		ctx.evidenceMemo["upgrade"] = &landingEvidenceResult{Evidence: VerifyLandingEvidence{State: EvidenceStale}}
		if got := a5View(prove(ctx, "client")); !reflect.DeepEqual(got, fresh["client"]) {
			t.Fatalf("X's mutable memo changed the closure: %+v", got)
		}
		if ctx.evidenceMemo["upgrade"].Evidence.State != EvidenceStale {
			t.Fatal("the closure rewrote the released memo")
		}
		// X's private evidence handed out is a copy.
		e := ctx.closureEvidence("upgrade")
		e.Evidence.State = EvidenceStale
		e.wellFormed = nil
		if ctx.closureEvidence("upgrade").Evidence.State != EvidenceExact {
			t.Fatal("private evidence copy shared with the caller")
		}
	})
	t.Run("A5-T12/m-terminal-preempts", func(t *testing.T) {
		// M terminal (stale: its canonical patch no longer matches the
		// attested digest) still preempts A3 exactly as released: no
		// walk and no R29.
		fx, slug := a5OneExplained(t)
		other, err := fx.s.ReadFeatureFile("client", "artifacts/post-apply.patch")
		if err != nil {
			t.Fatal(err)
		}
		if err := fx.s.WriteArtifact("provider", "post-apply.patch", other); err != nil {
			t.Fatal(err)
		}
		oldHook := a3RunStateHook
		defer func() { a3RunStateHook = oldHook }()
		var st *a3RunState
		a3RunStateHook = func(s *a3RunState) { st = s }
		r := fx.verify(slug)
		if st == nil {
			t.Fatal("no A3 run state")
		}
		if r.ExitCode == 0 || len(r.ClosureExplanations) != 0 {
			t.Fatalf("terminal member rescued: exit=%d %+v", r.ExitCode, r.ClosureExplanations)
		}
		for _, c := range r.Checks {
			if strings.Contains(c.Remediation, "historical closure") {
				t.Fatalf("A3 entered for a terminal member: %s", c.Remediation)
			}
		}
		if len(st.closureMemo) != 0 {
			t.Fatalf("a closure walk ran: %d proofs", len(st.closureMemo))
		}
	})
}

func TestA5ClosureRowsUnitWalk(t *testing.T) {
	rec := func(sha string, parents ...string) gitutil.CommitRecord {
		return gitutil.CommitRecord{SHA: sha, Parents: parents}
	}
	mk := func(facts gitutil.RepoFacts, commits ...gitutil.CommitRecord) *verifyRunContext {
		return &verifyRunContext{facts: facts, commits: commits, a3: &a3RunState{}}
	}
	walk := func(t *testing.T, ctx *verifyRunContext, att ...string) (string, [][2]string, *a3Refusal) {
		t.Helper()
		return a3Walk(ctx, "c3", "m", att)
	}
	want := func(t *testing.T, ref *a3Refusal, tok, detail string) {
		t.Helper()
		if ref == nil || ref.token != tok || ref.detail != detail {
			t.Fatalf("got %+v, want %s %q", ref, tok, detail)
		}
	}
	chain := []gitutil.CommitRecord{rec("c3", "c2"), rec("c2", "c1"), rec("c1")}
	t.Run("A5-T31/walked-commit-in-shallow-boundary", func(t *testing.T) {
		_, _, ref := walk(t, mk(gitutil.RepoFacts{Shallow: true, ShallowBoundary: map[string]bool{"c2": true}}, chain...), "c0")
		want(t, ref, a3TokShallowBoundary, "commit c2 has hidden parents; run git fetch --deepen=<n> or git fetch --unshallow and re-run verify")
	})
	t.Run("A5-T31/zero-parent-shallow", func(t *testing.T) {
		_, _, ref := walk(t, mk(gitutil.RepoFacts{Shallow: true}, chain...), "c0")
		want(t, ref, a3TokShallowBoundary, "commit c1 has hidden parents; run git fetch --deepen=<n> or git fetch --unshallow and re-run verify")
	})
	t.Run("A5-T31/zero-parent-not-shallow", func(t *testing.T) {
		_, _, ref := walk(t, mk(gitutil.RepoFacts{}, chain...), "c0")
		want(t, ref, a3TokNotFirstParent, "the root commit c1 was reached before a landing of m")
	})
	t.Run("A5-T31/landing-above-boundary-control", func(t *testing.T) {
		l, r, ref := walk(t, mk(gitutil.RepoFacts{Shallow: true, ShallowBoundary: map[string]bool{"c1": true}}, chain...), "c1")
		if ref != nil || l != "c1" || !reflect.DeepEqual(r, [][2]string{{"c2", "c1"}, {"c3", "c2"}}) {
			t.Fatalf("got %s %v %+v", l, r, ref)
		}
	})
	t.Run("A5-T31/merge-in-range", func(t *testing.T) {
		_, _, ref := walk(t, mk(gitutil.RepoFacts{}, rec("c3", "c2", "cx"), rec("c2", "c1"), rec("c1")), "c1")
		want(t, ref, a3TokMergeInRange, "commit c3 is a merge with 2 parents")
	})
}

func TestA5ClosureRowsUnitXPatch(t *testing.T) {
	// A5-T51: X's whole-patch footprint bound is 512 paths, one touching
	// F and the rest disjoint.
	land := func(t *testing.T, n int) (*a5Fixture, *VerifyReport) {
		fx := newA5Fixture(t)
		fx.feature("upgrade", "provider")
		pb := []string{a5Provider, a5Body("UPGRADE")}
		for i := 1; i < n; i++ {
			pb = append(pb, fmt.Sprintf("gen/f%03d.txt", i), fmt.Sprintf("f%d\n", i))
		}
		fx.iLanding = fx.landFiles("upgrade", true, pb...)
		fx.client()
		return fx, fx.verify("client")
	}
	t.Run("A5-T51/x-footprint-512-composes", func(t *testing.T) {
		fx, r := land(t, 512)
		a5RequireExplained(t, r, "provider", 1, "upgrade@"+fx.iLanding)
	})
	t.Run("A5-T51/x-footprint-513-refuses", func(t *testing.T) {
		fx, r := land(t, 513)
		a5RequireRefusedNaming(t, r, "provider", a3TokExplainingPatch, fx.iLanding+", upgrade: 513 paths exceed the limit 512")
	})
	t.Run("A5-T51/x-patch-parse-failure", func(t *testing.T) {
		fx, _ := a5OneExplained(t)
		if err := fx.s.WriteArtifact("upgrade", "post-apply.patch", "diff --git a/x\nnot a patch\n"); err != nil {
			t.Fatal(err)
		}
		ctx := a5ProofCtx(t, fx)
		var lex []a3PathTuple
		x, ref := a3ExplainCommit(ctx, "client", "provider", fx.iLanding, fx.pLanding, []string{a5Provider}, a5Provider, &lex)
		if x != "upgrade" || ref == nil || ref.token != a3TokExplainingPatch || ref.detail != fx.iLanding+", upgrade: cannot be parsed" {
			t.Fatalf("got %s %+v", x, ref)
		}
	})
}

func TestA5ClosureRowsUnitRelativeConfig(t *testing.T) {
	type arm struct {
		name   string
		env    map[string]string
		names  string
		refuse bool
	}
	abs := filepath.Join(a5CanonicalDir(t), "harmless.cfg")
	if err := os.WriteFile(abs, []byte("[gc]\n\tauto = 0\n[user]\n\tname = A5\n\temail = a5@example.invalid\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	arms := []arm{
		{"global-relative", map[string]string{"GIT_CONFIG_GLOBAL": a5Client}, "GIT_CONFIG_GLOBAL", true},
		{"system-relative", map[string]string{"GIT_CONFIG_SYSTEM": "rel.cfg"}, "GIT_CONFIG_SYSTEM", true},
		{"both-relative", map[string]string{"GIT_CONFIG_SYSTEM": "rel.cfg", "GIT_CONFIG_GLOBAL": "rel.cfg"}, "GIT_CONFIG_GLOBAL, GIT_CONFIG_SYSTEM", true},
		{"global-empty", map[string]string{"GIT_CONFIG_GLOBAL": ""}, "GIT_CONFIG_GLOBAL", true},
		{"system-empty", map[string]string{"GIT_CONFIG_SYSTEM": ""}, "GIT_CONFIG_SYSTEM", true},
		{"absolute-harmless-control", map[string]string{"GIT_CONFIG_GLOBAL": abs, "GIT_CONFIG_SYSTEM": abs}, "", false},
	}
	for _, a := range arms {
		a := a
		t.Run("A5-T74/"+a.name, func(t *testing.T) {
			fx, slug := a5OneExplained(t)
			for k, v := range a.env {
				t.Setenv(k, v)
			}
			old := a3LsTreeHook
			defer func() { a3LsTreeHook = old }()
			reads := 0
			a3LsTreeHook = func(root, oid string) ([]gitutil.TreeEntry, gitutil.EvidenceGitResult, error) {
				reads++
				return old(root, oid)
			}
			r := fx.verify(slug)
			if !a.refuse {
				a5RequireExplained(t, r, "provider", 1, "upgrade@"+fx.iLanding)
				return
			}
			want := "repository-selection: unsupported Git repository selection: " + a.names + "; historical closure was not attempted"
			a5RequireRefusedNaming(t, r, "provider", a3TokRepositorySelection, want)
			v7 := checkByID(t, r, CheckRecipeReplayClean).Remediation
			if strings.Contains(v7, "rel.cfg") || strings.Contains(v7, a5Client+";") {
				t.Fatalf("R29 discloses a literal value:\n%s", v7)
			}
			if reads != 0 {
				t.Fatalf("A3 listed %d trees after an inherited-preflight refusal", reads)
			}
		})
	}
}

// a5DropBlob deletes the loose object of rev:path, as a partial clone
// missing that blob.
func a5DropBlob(t *testing.T, root, rev, path string) string {
	t.Helper()
	oid := strings.TrimSpace(mustGit(t, root, "rev-parse", rev+":"+path))
	gd := strings.TrimSpace(mustGit(t, root, "rev-parse", "--absolute-git-dir"))
	p := filepath.Join(gd, "objects", oid[:2], oid[2:])
	if err := os.Remove(p); err != nil {
		t.Fatalf("blob %s is not loose: %v", oid, err)
	}
	return oid
}

func TestA5ClosureRowsUnitMissingObject(t *testing.T) {
	t.Run("A5-T32/blob-of-l-at-start", func(t *testing.T) {
		fx, _ := a5OneExplained(t)
		a5DropBlob(t, fx.root, fx.pLanding, a5Provider)
		ctx := a5ProofCtx(t, fx)
		p := a3Prove(ctx, "client", "provider", ctx.inv.Entry("provider"), fx.iLanding, []string{fx.pLanding}, nil)
		if p.refusal == nil || p.refusal.token != a3TokObjectMissing || p.refusal.detail != fx.pLanding+" could not be read; run git fetch --refetch" {
			t.Fatalf("got %+v, want object-missing at L", p.refusal)
		}
	})
	t.Run("A5-T32/blob-of-p-at-step-6", func(t *testing.T) {
		fx := newA5Fixture(t)
		const xonly = "product/xonly.txt"
		mustWriteFile(t, filepath.Join(fx.root, filepath.FromSlash(xonly)), "x-only seed, unique\n")
		mustGit(t, fx.root, "add", "-A")
		mustGit(t, fx.root, "commit", "-q", "-m", "x-only seed")
		parent := strings.TrimSpace(mustGit(t, fx.root, "rev-parse", "HEAD"))
		fx.feature("upgrade", "provider")
		fx.iLanding = fx.landFiles("upgrade", true, a5Provider, a5Body("UPGRADE"), xonly, "x-only changed\n")
		fx.client()
		a5DropBlob(t, fx.root, parent, xonly)
		ctx := a5ProofCtx(t, fx)
		var lex []a3PathTuple
		x, ref := a3ExplainCommit(ctx, "client", "provider", fx.iLanding, parent, []string{a5Provider}, a5Provider, &lex)
		if x != "upgrade" || ref == nil || ref.token != a3TokObjectMissing || ref.detail != parent+" could not be read; run git fetch --refetch" {
			t.Fatalf("got %s %+v, want object-missing at P", x, ref)
		}
	})
}

func TestA5ClosureRowsUnitFootprintUnchanged(t *testing.T) {
	// A5-T48: M deletes a/b at L; a later recorded commit adds a file a.
	// No commit in R changes F, so the touching set is empty.
	fx := newA5Fixture(t)
	mustWriteFile(t, filepath.Join(fx.root, "a", "b"), "b\n")
	mustGit(t, fx.root, "add", "-A")
	mustGit(t, fx.root, "commit", "-q", "-m", "seed a/b")
	mustGit(t, fx.root, "rm", "-q", "a/b")
	mustGit(t, fx.root, "commit", "-q", "-m", "m deletes a/b")
	l := strings.TrimSpace(mustGit(t, fx.root, "rev-parse", "HEAD"))
	mustWriteFile(t, filepath.Join(fx.root, "a"), "file a\n")
	mustGit(t, fx.root, "add", "-A")
	mustGit(t, fx.root, "commit", "-q", "-m", "x adds a\n\nTpatch-Feature: upgrade\n")
	a := strings.TrimSpace(mustGit(t, fx.root, "rev-parse", "HEAD"))
	ctx := a5ProofCtx(t, fx)
	want := "no commit from " + l + " to " + a + " changed m's paths, so the block is outside them"
	t.Run("A5-T48/df-shape-empty-touching-set", func(t *testing.T) {
		touching, _, _, ref := a3Touch(ctx, "m", l, a, [][2]string{{a, l}}, []string{"a/b"}, nil)
		if touching != nil || ref == nil || ref.token != a3TokFootprintUnchanged || ref.detail != want {
			t.Fatalf("got %v %+v, want footprint-unchanged %q", touching, ref, want)
		}
	})
	t.Run("A5-T48/empty-range", func(t *testing.T) {
		_, _, _, ref := a3Touch(ctx, "m", l, l, nil, []string{"a/b"}, nil)
		if ref == nil || ref.token != a3TokFootprintUnchanged {
			t.Fatalf("got %+v", ref)
		}
	})
	t.Run("A5-T48/touching-control", func(t *testing.T) {
		// With F = {a} the same commit touches F (an addition, which
		// D49 does not explain): the empty-set token is not used.
		_, _, _, ref := a3Touch(ctx, "m", l, a, [][2]string{{a, l}}, []string{"a"}, nil)
		if ref == nil || ref.token != a3TokUnsupportedFootprintChange || !strings.Contains(ref.detail, a+` changes "a" with status A`) {
			t.Fatalf("got %+v", ref)
		}
	})
}
