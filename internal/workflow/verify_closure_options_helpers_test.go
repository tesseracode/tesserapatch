package workflow

// ADR-013 Amendment 6 (D58–D65) test helpers and the A6.1 fixture shapes.
// Every A6 test or subtest name carries its A6-T row id.

import (
	"bytes"
	"encoding/json"
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/tesseracode/tesserapatch/internal/gitutil"
	"github.com/tesseracode/tesserapatch/internal/store"
)

// a6Verify runs one option (or default, with a zero o) verify of slug.
func a6Verify(t *testing.T, fx *a5Fixture, slug string, o ClosureOptions) *VerifyReport {
	t.Helper()
	r, err := RunVerify(fx.s, slug, VerifyOptions{NoWrite: true, Closure: o})
	if r == nil {
		t.Fatalf("RunVerify %s: %v", slug, err)
	}
	return r
}

// a6Eff is an expected `closure_options`; starts are member, commit pairs
// in member order.
func a6Eff(w, f, tc, x int, um bool, starts ...string) *VerifyClosureOptions {
	o := &VerifyClosureOptions{WalkLimit: w, FootprintLimit: f, TouchingLimit: tc, ExplainingPathsLimit: x,
		AllowUpstreamMerged: um, WalkStarts: []VerifyClosureWalkStart{}}
	for i := 0; i+1 < len(starts); i += 2 {
		o.WalkStarts = append(o.WalkStarts, VerifyClosureWalkStart{Member: starts[i], Commit: starts[i+1]})
	}
	return o
}

func a6Dflt(um bool, starts ...string) *VerifyClosureOptions {
	return a6Eff(1024, 512, 32, 512, um, starts...)
}

// a6RequireOptionRun asserts D58's option-run surface: schema 1.5, the
// effective options, all six JSON keys, and the human line directly after
// the verdict line.
func a6RequireOptionRun(t *testing.T, r *VerifyReport, want *VerifyClosureOptions) {
	t.Helper()
	if r.SchemaVersion != "1.5" {
		t.Fatalf("schema_version %q, want 1.5", r.SchemaVersion)
	}
	if !reflect.DeepEqual(r.ClosureOptions, want) {
		t.Fatalf("closure_options %+v, want %+v", r.ClosureOptions, want)
	}
	var j bytes.Buffer
	if err := r.WriteJSONReport(&j); err != nil {
		t.Fatal(err)
	}
	var m map[string]json.RawMessage
	if err := json.Unmarshal(j.Bytes(), &m); err != nil {
		t.Fatal(err)
	}
	var co map[string]json.RawMessage
	if err := json.Unmarshal(m["closure_options"], &co); err != nil {
		t.Fatalf("closure_options not an object: %s", m["closure_options"])
	}
	keys := []string{}
	for k := range co {
		keys = append(keys, k)
	}
	if len(co) != 6 || co["walk_limit"] == nil || co["footprint_limit"] == nil || co["touching_limit"] == nil ||
		co["explaining_paths_limit"] == nil || co["allow_upstream_merged"] == nil || co["walk_starts"] == nil {
		t.Fatalf("closure_options keys %v", keys)
	}
	var h bytes.Buffer
	r.WriteHumanReport(&h)
	lines := strings.Split(h.String(), "\n")
	if len(lines) < 2 || lines[0] != fmt.Sprintf("verify %s — %s", r.Slug, r.Verdict) || lines[1] != want.HumanLine() {
		t.Fatalf("human head %q, want the verdict line then %q", lines[:2], want.HumanLine())
	}
}

// a6RequireDefaultRun asserts a default run's released surface: schema
// 1.4 and none of the Amendment 6 fields or texts.
func a6RequireDefaultRun(t *testing.T, r *VerifyReport) {
	t.Helper()
	if r.SchemaVersion != "1.4" || r.ClosureOptions != nil {
		t.Fatalf("default run: schema %q closure_options %+v", r.SchemaVersion, r.ClosureOptions)
	}
	j, h := a5Rendered(t, r)
	for _, s := range []string{`"closure_options"`, `"default_start_commit"`, "limit set by", "closure options:", "--closure-", AdvisoryExplainedByUpstreamMergedLanding, `"state": "upstream_merged"`} {
		if strings.Contains(j, s) || strings.Contains(h, s) {
			t.Fatalf("default run carries %q", s)
		}
	}
}

// a6RequireR29 is a5RequireRefused plus the exact R29 detail, which ends
// V7's remediation.
func a6RequireR29(t *testing.T, r *VerifyReport, member, token, detail string) {
	t.Helper()
	a5RequireRefused(t, r, member, token)
	v7 := checkByID(t, r, CheckRecipeReplayClean).Remediation
	if !strings.HasSuffix(v7, remediationR29(token, detail)) {
		t.Fatalf("V7 remediation does not end with R29 %s: %q:\n%s", token, detail, v7)
	}
	if _, ok := advisoryByCode(r, AdvisoryExplainedByUpstreamMergedLanding); ok {
		t.Fatalf("a refused run carries %s", AdvisoryExplainedByUpstreamMergedLanding)
	}
}

// a6Anchor is A: the target landing's first parent.
func a6Anchor(t *testing.T, fx *a5Fixture) string {
	t.Helper()
	return strings.TrimSpace(mustGit(t, fx.root, "rev-parse", fx.fLanding+"^"))
}

// a6E3 is A6-E3: 1024 untouching commits between U and F, a 1025-commit
// walk.
func a6E3(t *testing.T) *a5Fixture {
	t.Helper()
	fx := newA5Fixture(t)
	fx.upgrade()
	a5EmptyCommits(t, fx.root, 1024)
	fx.client()
	if got := a5RevCount(t, fx.root, fx.pLanding+".."+fx.fLanding+"^"); got != 1025 {
		t.Fatalf("fixture: R has %d commits", got)
	}
	return fx
}

// a6E6 is A6-E6: k touching landings of distinct features, then F.
func a6E6(t *testing.T, k int) (*a5Fixture, []string) {
	t.Helper()
	fx := newA5Fixture(t)
	var want []string
	for i := 0; i < k; i++ {
		slug := fmt.Sprintf("up%03d", i)
		fx.feature(slug)
		want = append(want, slug+"@"+fx.land(slug, a5Provider, a5Body(fmt.Sprintf("UP-%03d", i)), true))
	}
	fx.client()
	return fx, want
}

// a6E7Shape names A6-E7's commits.
type a6E7Shape struct {
	*a5Fixture
	c0, l1, l2 string
}

// a6E7 is A6-E7: M's content lands untrailered (C0); L1 is an empty exact
// landing of M; U upgrades; L2 is a second empty exact landing; F lands,
// so A = L2.
func a6E7(t *testing.T) *a6E7Shape {
	t.Helper()
	fx, c0, l1 := a6UntraileredM(t)
	fx.upgrade()
	mustGit(t, fx.root, "commit", "-q", "--allow-empty", "-m", "attest provider again", "-m", trailerBlockFor(t, fx.s, fx.root, "provider"))
	l2 := gitHeadOf(t, fx.root)
	fx.client()
	return &a6E7Shape{a5Fixture: fx, c0: c0, l1: l1, l2: l2}
}

// a6UntraileredM is A6-E7's prefix: M's content lands untrailered (C0)
// and L1 is an empty exact landing of M. Every exact landing of M in
// shapes built on it is empty, so their identities are equivalent.
func a6UntraileredM(t *testing.T) (fx *a5Fixture, c0, l1 string) {
	t.Helper()
	fx = a5Seeded(t)
	fx.feature("provider")
	fx.landFiles("provider", true, a5Provider, a5Body("PROVIDER"))
	mustGit(t, fx.root, "reset", "-q", "--soft", "HEAD~1")
	mustGit(t, fx.root, "commit", "-q", "-m", "provider content (no trailer)")
	c0 = gitHeadOf(t, fx.root)
	mustGit(t, fx.root, "commit", "-q", "--allow-empty", "-m", "attest provider", "-m", trailerBlockFor(t, fx.s, fx.root, "provider"))
	l1 = gitHeadOf(t, fx.root)
	fx.pLanding = l1
	return fx, c0, l1
}

// a6Status rewrites slug's status.json through the store.
func a6Status(t *testing.T, fx *a5Fixture, slug string, mutate func(*store.FeatureStatus)) {
	t.Helper()
	st, err := fx.s.LoadFeatureStatus(slug)
	if err != nil {
		t.Fatal(err)
	}
	mutate(&st)
	if err := fx.s.SaveFeatureStatus(st); err != nil {
		t.Fatal(err)
	}
}

// a6Retired is D62's consistent retirement.
func a6Retired(verdict string) func(*store.FeatureStatus) {
	return func(st *store.FeatureStatus) {
		st.State = store.StateUpstreamMerged
		st.Reconcile.Outcome = store.ReconcileUpstreamed
		st.Reconcile.ReviewVerdict = verdict
	}
}

// a6E9 is A6-E9: after U, a tpatch-state-only commit records upgrade's
// state (mutate), then F lands. A6-E10 is mutate = nil (applied).
func a6E9(t *testing.T, mutate func(*store.FeatureStatus)) *a5Fixture {
	t.Helper()
	fx := newA5Fixture(t)
	fx.upgrade()
	if mutate != nil {
		a6Status(t, fx, "upgrade", mutate)
	}
	mustGit(t, fx.root, "add", "-A")
	mustGit(t, fx.root, "commit", "-q", "--allow-empty", "-m", "chore: upgrade adopted upstream (tpatch state only)")
	fx.client()
	return fx
}

// a6CountDiffTree counts touch queries; the returned func reads the count.
func a6CountDiffTree(t *testing.T) func() int {
	t.Helper()
	saved := a3DiffTreeTouches
	n := 0
	a3DiffTreeTouches = func(root string, r [][2]string, paths []string) gitutil.EvidenceGitResult {
		n++
		return saved(root, r, paths)
	}
	t.Cleanup(func() { a3DiffTreeTouches = saved })
	return func() int { return n }
}

func a6R28(t *testing.T, r *VerifyReport) string {
	t.Helper()
	a, ok := advisoryByCode(r, AdvisoryExplainedByRecordedLandings)
	if !ok {
		t.Fatal("no R28")
	}
	return a.Message
}
