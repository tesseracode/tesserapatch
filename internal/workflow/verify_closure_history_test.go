package workflow

// ADR-013 Amendment 5 (slice A3) behavior rows. Every test or subtest
// name carries its A5-T row id.

import (
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tesseracode/tesserapatch/internal/store"
)

const (
	a5Provider = "product/provider.txt"
	a5SDK      = "product/sdk.txt"
	a5Client   = "product/client.txt"
)

// a5Fixture is the synthetic GH #25 shape (A5-E1): P = provider lands
// provider.txt; I = upgrade (hard on P) rewrites provider.txt and
// sdk.txt; F = client (hard on P, not I) lands client.txt.
type a5Fixture struct {
	*overlapFixture
	pLanding, iLanding, fLanding string
}

func a5Body(tag string) string {
	lines := make([]string, 12)
	for i := range lines {
		lines[i] = "line-" + string(rune('a'+i))
	}
	if tag != "" {
		lines[5] = tag
	}
	return strings.Join(lines, "\n") + "\n"
}

// a5CanonicalDir is a fresh temp directory under its physical spelling:
// positive A3 fixtures keep canonical roots (A5-T142).
func a5CanonicalDir(t *testing.T) string {
	t.Helper()
	d, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func newA5OverlapFixture(t *testing.T) *overlapFixture {
	t.Helper()
	return newA5OverlapFixtureAt(t, a5CanonicalDir(t))
}

func newA5OverlapFixtureAt(t *testing.T, root string) *overlapFixture {
	t.Helper()
	gitInitVerifyTest(t, root)
	mustGit(t, root, "config", "core.autocrlf", "false")
	mustWriteFile(t, filepath.Join(root, ovPath), ladderBody(nil))
	mustWriteFile(t, filepath.Join(root, "src", "mid.txt"), "mid-seed\n")
	mustGit(t, root, "add", "-A")
	mustGit(t, root, "commit", "-q", "-m", "seed")
	s, err := store.Init(root)
	if err != nil {
		t.Fatalf("store.Init: %v", err)
	}
	mustGit(t, root, "add", "-A")
	mustGit(t, root, "commit", "-q", "-m", "tpatch scaffolding")
	return &overlapFixture{t: t, s: s, root: root}
}

func newA5Fixture(t *testing.T) *a5Fixture {
	t.Helper()
	f := newA5OverlapFixture(t)
	mustWriteFile(t, filepath.Join(f.root, a5Provider), a5Body(""))
	mustWriteFile(t, filepath.Join(f.root, a5SDK), a5Body(""))
	mustWriteFile(t, filepath.Join(f.root, a5Client), a5Body(""))
	mustGit(t, f.root, "add", "-A")
	mustGit(t, f.root, "commit", "-q", "-m", "product seed")
	fx := &a5Fixture{overlapFixture: f}
	f.feature("provider")
	fx.pLanding = f.land("provider", a5Provider, a5Body("PROVIDER"), true)
	return fx
}

// upgrade lands I over provider.txt and sdk.txt.
func (fx *a5Fixture) upgrade() string {
	fx.feature("upgrade", "provider")
	fx.iLanding = fx.landFiles("upgrade", true, a5Provider, a5Body("UPGRADE"), a5SDK, a5Body("SDK-UPGRADE"))
	return fx.iLanding
}

// client lands F, hard on provider only.
func (fx *a5Fixture) client() string {
	fx.feature("client", "provider")
	fx.fLanding = fx.land("client", a5Client, a5Body("CLIENT"), true)
	return fx.fLanding
}

func a5RequireExplained(t *testing.T, r *VerifyReport, member string, walked int, landings ...string) {
	t.Helper()
	if r.ExitCode != 0 || r.FailedAt != "" {
		blob, _ := json.MarshalIndent(r, "", "  ")
		t.Fatalf("want exit 0, got exit=%d failed_at=%q\n%s", r.ExitCode, r.FailedAt, blob)
	}
	if len(r.ClosureExplanations) != 1 {
		t.Fatalf("want one closure explanation, got %+v", r.ClosureExplanations)
	}
	e := r.ClosureExplanations[0]
	if e.Member != member || e.CommitsWalked != walked || len(e.Landings) != len(landings) {
		t.Fatalf("explanation %+v; want member %s walked %d landings %v", e, member, walked, landings)
	}
	for i, l := range landings {
		if e.Landings[i].Slug+"@"+e.Landings[i].Commit != l {
			t.Fatalf("landing[%d] = %s@%s, want %s", i, e.Landings[i].Slug, e.Landings[i].Commit, l)
		}
	}
	n := 0
	for _, a := range r.Advisories {
		if a.Code == AdvisoryExplainedByRecordedLandings {
			n++
			if a.Slug != member || a.Severity != "warn" || !strings.Contains(a.Message, "is not a verify of "+member) {
				t.Fatalf("advisory %+v", a)
			}
		}
	}
	if n != 1 {
		t.Fatalf("want exactly one %s advisory, got %d: %+v", AdvisoryExplainedByRecordedLandings, n, r.Advisories)
	}
}

func a5RequireRefused(t *testing.T, r *VerifyReport, member, token string) {
	t.Helper()
	if r.ExitCode != 2 || r.FailedAt != FailedAtParentLandingDrift || r.ParentSlug != member {
		blob, _ := json.MarshalIndent(r, "", "  ")
		t.Fatalf("want parent-landing-drift at %s, got exit=%d failed_at=%q parent=%q\n%s", member, r.ExitCode, r.FailedAt, r.ParentSlug, blob)
	}
	v7 := checkByID(t, r, CheckRecipeReplayClean)
	want := "historical closure (ADR-013 Amendment 5) could not explain it — " + token + ":"
	if !strings.Contains(v7.Remediation, want) {
		t.Fatalf("V7 remediation lacks %q:\n%s", want, v7.Remediation)
	}
	if len(r.ClosureExplanations) != 0 {
		t.Fatalf("a refused run carries closure_explanations: %+v", r.ClosureExplanations)
	}
	if _, ok := advisoryByCode(r, AdvisoryExplainedByRecordedLandings); ok {
		t.Fatalf("a refused run carries %s", AdvisoryExplainedByRecordedLandings)
	}
}

func TestA5T1SyntheticFAtOwnLanding(t *testing.T) {
	fx := newA5Fixture(t)
	fx.upgrade()
	fx.client()
	r := fx.verify("client")
	a5RequireExplained(t, r, "provider", 1, "upgrade@"+fx.iLanding)
	if checkByID(t, r, CheckPostApplyPatchReplayClean).Passed != true {
		t.Fatalf("V8 must pass")
	}
}
