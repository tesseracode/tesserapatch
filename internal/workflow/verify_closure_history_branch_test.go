package workflow

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/tesseracode/tesserapatch/internal/store"
)

// ADR-013 Amendment 5 D52 branch shapes (A5-T106, A5-T110, A5-T111):
// ordinary snapshot/reset/apply errors after provisional explanations
// keep released verify's result and discard the explanations.

// a5FailGitShim makes the shell `case` pattern pat fail with exit code
// code and the stderr "injected"; every other Git call runs real Git.
func a5FailGitShim(t *testing.T, pat string, code string) {
	t.Helper()
	skipWithoutPOSIXGitShim(t)
	realGit := mustLookGit(t)
	dir := t.TempDir()
	script := "#!/bin/sh\ncase \"$*\" in " + pat + ") echo injected >&2; exit " + code + ";; esac\nexec " + realGit + " \"$@\"\n"
	if err := os.WriteFile(filepath.Join(dir, "git"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
}

var a5HexRE = regexp.MustCompile(`[0-9a-f]{40,64}`)

// a5DynRows renders V7, V8, V10, failed_at and exit with object names
// normalized, for byte comparison against the A3-not-triggered control.
func a5DynRows(t *testing.T, r *VerifyReport) string {
	t.Helper()
	rows := []store.VerifyCheckResult{
		checkByID(t, r, CheckRecipeReplayClean),
		checkByID(t, r, CheckPostApplyPatchReplayClean),
		checkByID(t, r, CheckWriteFilePreimageFresh),
	}
	b, _ := json.Marshal(struct {
		Rows     []store.VerifyCheckResult
		FailedAt string
		Exit     int
	}{rows, r.FailedAt, r.ExitCode})
	return a5HexRE.ReplaceAllString(string(b), "<oid>")
}

// a5RequireDiscarded asserts no A3 field, R28, R29, R30 or latch.
func a5RequireDiscarded(t *testing.T, r *VerifyReport) {
	t.Helper()
	blob, _ := json.Marshal(r)
	for _, bad := range []string{"closure_explanations", AdvisoryExplainedByRecordedLandings, "Amendment 5", a3TokContextInvalidated} {
		if strings.Contains(string(blob), bad) {
			t.Fatalf("discarded branch carries %q:\n%s", bad, blob)
		}
	}
	if r.FailedAt == FailedAtSnapshotUnstable || r.FailedAt == FailedAtParentLandingDrift {
		t.Fatalf("ordinary error converted to %s", r.FailedAt)
	}
}

// a5OneExplained is the A5-E1 shape (one provisional explanation);
// a5TwoExplained adds sdkp so client carries two.
func a5OneExplained(t *testing.T) (*a5Fixture, string) {
	fx := newA5Fixture(t)
	fx.upgrade()
	fx.client()
	return fx, "client"
}

func a5TwoExplained(t *testing.T) (*a5Fixture, string) {
	fx := newA5Fixture(t)
	fx.feature("sdkp")
	fx.land("sdkp", a5SDK, a5Body("SDKP"), true)
	fx.upgrade()
	fx.feature("client", "provider", "sdkp")
	fx.fLanding = fx.land("client", a5Client, a5Body("CLIENT"), true)
	return fx, "client"
}

// a5Control and a5ControlTwo are the same targets with no drift: A3 is
// not triggered.
func a5Control(t *testing.T) (*a5Fixture, string) {
	fx := newA5Fixture(t)
	fx.client()
	return fx, "client"
}

func a5ControlTwo(t *testing.T) (*a5Fixture, string) {
	fx := newA5Fixture(t)
	fx.feature("sdkp")
	fx.land("sdkp", a5SDK, a5Body("SDKP"), true)
	fx.feature("client", "provider", "sdkp")
	fx.fLanding = fx.land("client", a5Client, a5Body("CLIENT"), true)
	return fx, "client"
}

func TestA5ClosureRowsBranches(t *testing.T) {
	type mk func(*testing.T) (*a5Fixture, string)
	// Sanity: without injection the triggered fixtures explain.
	for name, f := range map[string]mk{"one": a5OneExplained, "two": a5TwoExplained} {
		fx, slug := f(t)
		r := fx.verify(slug)
		if r.ExitCode != 0 || len(r.ClosureExplanations) == 0 {
			t.Fatalf("%s: fixture does not explain: exit=%d failed_at=%q", name, r.ExitCode, r.FailedAt)
		}
	}
	shapes := []struct {
		row, pat, code, want string
	}{
		{"A5-T106/snapshot-error", "write-tree", "1", "cannot snapshot closure-replayed baseline: git write-tree: exit status 1: injected"},
		{"A5-T110/reset-error", "'read-tree --reset -u '*", "1", "cannot reset shadow to closure-replayed baseline before V8: git read-tree --reset -u"},
		{"A5-T110/terminal-apply-after-g3", "'apply --check /'*", "128", "the historical post-apply.patch check could not run"},
	}
	for _, sh := range shapes {
		for _, arm := range []struct {
			name    string
			f, ctrl mk
		}{{"one-explanation", a5OneExplained, a5Control}, {"two-explanations", a5TwoExplained, a5ControlTwo}} {
			sh, arm := sh, arm
			t.Run(sh.row+"/"+arm.name, func(t *testing.T) {
				cfx, cslug := arm.ctrl(t)
				fx, slug := arm.f(t)
				a5FailGitShim(t, sh.pat, sh.code)
				control := cfx.verify(cslug)
				r := fx.verify(slug)
				a5RequireDiscarded(t, r)
				blob, _ := json.Marshal(r)
				if !strings.Contains(string(blob), sh.want) {
					t.Fatalf("result lacks the released failure %q:\n%s", sh.want, blob)
				}
				if got, want := a5DynRows(t, r), a5DynRows(t, control); got != want {
					t.Fatalf("not the released result:\n got %s\nwant %s", got, want)
				}
				if r.ExitCode == 0 {
					t.Fatal("ordinary error passed")
				}
			})
		}
	}
	t.Run("A5-T110/terminal-apply-no-reset", func(t *testing.T) {
		// Patch present, recipe absent: no reset, so no W3; the terminal
		// apply error is B9, never B6 publication.
		build := func(drift bool) (*a5Fixture, string) {
			fx := newA5Fixture(t)
			if drift {
				fx.upgrade()
			}
			fx.feature("client", "provider")
			fx.fLanding = fx.a5LandWith("client", nil, false, a5Client, a5Body("CLIENT"))
			return fx, "client"
		}
		cfx, cslug := build(false)
		fx, slug := build(true)
		if r := fx.verify(slug); r.ExitCode != 0 || len(r.ClosureExplanations) != 1 {
			t.Fatalf("no-recipe fixture does not explain: exit=%d failed_at=%q", r.ExitCode, r.FailedAt)
		}
		a5FailGitShim(t, "'apply --check /'*", "128")
		control := cfx.verify(cslug)
		r := fx.verify(slug)
		a5RequireDiscarded(t, r)
		if r.FailedAt != FailedAtLandingEvidence {
			t.Fatalf("failed_at=%q want %s", r.FailedAt, FailedAtLandingEvidence)
		}
		if got, want := a5DynRows(t, r), a5DynRows(t, control); got != want {
			t.Fatalf("not the released result:\n got %s\nwant %s", got, want)
		}
	})
}

func TestA5ClosureRowsTargetFailure(t *testing.T) { a5GroupTargetFailure(t, a5RunAll(t)) }

func a5GroupTargetFailure(t *testing.T, a5Sub a5Runner) {
	r28 := func(t *testing.T, r *VerifyReport) {
		t.Helper()
		if len(r.ClosureExplanations) != 1 || r.ClosureExplanations[0].Member != "provider" {
			t.Fatalf("complete admission lost the field: %+v", r.ClosureExplanations)
		}
		if a, ok := advisoryByCode(r, AdvisoryExplainedByRecordedLandings); !ok || a.Slug != "provider" {
			t.Fatalf("complete admission lost R28: %+v", r.Advisories)
		}
		if strings.Contains(checkByID(t, r, CheckRecipeReplayClean).Remediation, "Amendment 5") {
			t.Fatal("R29 on a complete admission")
		}
	}
	setup := func(t *testing.T) *a5Fixture {
		fx := newA5Fixture(t)
		fx.upgrade()
		fx.feature("client", "provider")
		return fx
	}
	a5Sub("A5-T111/i-g2-refuses-before-target-v10", func(t *testing.T) {
		fx := setup(t)
		fx.fLanding = fx.a5LandOps("client", []RecipeOperation{{PreimageHash: a5Empty(), Type: "write-file", Path: a5SDK, Content: "collides\n"}}, a5Client, a5Body("CLIENT"))
		// The W2 witness (second opened root) cannot classify a
		// dependency prefix: G2 refuses before the target's V10.
		saved := a3NewRootMeta
		a3NewRootMeta = func() rootMeta { return &a5W2Inconclusive{rootMeta: saved()} }
		defer func() { a3NewRootMeta = saved }()
		r := fx.verify("client")
		a5RequireRefused(t, r, "provider", a3TokPathAliasHazard)
		v7 := checkByID(t, r, CheckRecipeReplayClean).Remediation
		if !strings.Contains(v7, "@W2; prefix ") {
			t.Fatalf("not refused at G2:\n%s", v7)
		}
		if strings.Contains(checkByID(t, r, CheckWriteFilePreimageFresh).Remediation, "new-file collision") {
			t.Fatal("target V10 published before G2's refusal")
		}
	})
	a5Sub("A5-T111/ii-target-v10-fails-after-complete-admission", func(t *testing.T) {
		fx := setup(t)
		fx.fLanding = fx.a5LandOps("client", []RecipeOperation{{PreimageHash: a5Empty(), Type: "write-file", Path: a5SDK, Content: "collides\n"}}, a5Client, a5Body("CLIENT"))
		r := fx.verify("client")
		v10 := checkByID(t, r, CheckWriteFilePreimageFresh)
		if r.ExitCode == 0 || v10.Passed || !strings.Contains(v10.Remediation+v10.Reason, "new-file collision") {
			t.Fatalf("target V10 failure lost: exit=%d %+v", r.ExitCode, v10)
		}
		if v8 := checkByID(t, r, CheckPostApplyPatchReplayClean); !v8.Passed || v8.Skipped {
			t.Fatalf("V10 failure bypassed V8: %+v", v8)
		}
		r28(t, r)
	})
	a5Sub("A5-T111/iii-target-replay-fails-before-reset", func(t *testing.T) {
		fx := setup(t)
		fx.fLanding = fx.a5LandOps("client", []RecipeOperation{{Type: "replace-in-file", Path: a5Client, Search: "NOT-PRESENT", Replace: "x"}}, a5Client, a5Body("CLIENT"))
		r := fx.verify("client")
		v7 := checkByID(t, r, CheckRecipeReplayClean)
		if r.ExitCode == 0 || v7.Passed || r.FailedAt != FailedAtLandedBaseline {
			t.Fatalf("target replay failure lost: exit=%d failed_at=%q %+v", r.ExitCode, r.FailedAt, v7)
		}
		if v8 := checkByID(t, r, CheckPostApplyPatchReplayClean); !v8.Skipped {
			t.Fatalf("V8 ran after B5: %+v", v8)
		}
		r28(t, r)
	})
}

// a5W2Inconclusive answers inconclusive for every dependency prefix
// inside the second opened root (W2).
type a5W2Inconclusive struct {
	rootMeta
	opened int
	w2     *os.Root
}

func (m *a5W2Inconclusive) openRoot(path string) (*os.Root, error) {
	r, err := m.rootMeta.openRoot(path)
	m.opened++
	if m.opened == 2 {
		m.w2 = r
	}
	return r, err
}

func (m *a5W2Inconclusive) depLstat(r *os.Root, rel string) string {
	if r != nil && r == m.w2 {
		return "inconclusive"
	}
	return m.rootMeta.depLstat(r, rel)
}

// a5CountOpens counts the W phases that opened a root.
type a5CountOpens struct {
	rootMeta
	opened *int
}

func (m a5CountOpens) openRoot(path string) (*os.Root, error) {
	*m.opened++
	return m.rootMeta.openRoot(path)
}

func TestA5ClosureRowsNoReset(t *testing.T) { a5GroupNoReset(t, a5RunAll(t)) }

func a5GroupNoReset(t *testing.T, a5Sub a5Runner) {
	run := func(t *testing.T, withRecipe bool) (*VerifyReport, int) {
		fx := newA5Fixture(t)
		fx.upgrade()
		fx.feature("client", "provider")
		fx.fLanding = fx.a5LandWith("client", nil, withRecipe, a5Client, a5Body("CLIENT"))
		n := 0
		saved := a3NewRootMeta
		a3NewRootMeta = func() rootMeta { return a5CountOpens{rootMeta: saved(), opened: &n} }
		defer func() { a3NewRootMeta = saved }()
		return fx.verify("client"), n
	}
	a5Sub("A5-T109/patch-present-recipe-absent", func(t *testing.T) {
		r, n := run(t, false)
		a5RequireExplained(t, r, "provider", 1, "upgrade@"+r.ClosureExplanations[0].Landings[0].Commit)
		if n != 2 {
			t.Fatalf("W phases opened %d roots, want W1 and W2 only (no reset, no W3)", n)
		}
		if v8 := checkByID(t, r, CheckPostApplyPatchReplayClean); !v8.Passed || v8.Skipped {
			t.Fatalf("V8 at W2's state: %+v", v8)
		}
	})
	a5Sub("A5-T109/reset-control-makes-W3", func(t *testing.T) {
		r, n := run(t, true)
		if r.ExitCode != 0 || len(r.ClosureExplanations) != 1 {
			t.Fatalf("control: exit=%d", r.ExitCode)
		}
		if n != 3 {
			t.Fatalf("reset path opened %d roots, want W1, W2 and W3", n)
		}
	})
}

// TestA5ClosureRowsMemberV10 is A5-T125 (B2): G1 provisionally explains
// M, then a member's unchanged V10 blocks. Pending explanations are
// discarded and the failing member's ordinary result is returned, equal
// to the A3-not-triggered control. Mutation caught: publishing before
// member V10, restricting B2 to another member, or using a rollback
// snapshot for B2.
func TestA5ClosureRowsMemberV10(t *testing.T) { a5GroupMemberV10(t, a5RunAll(t)) }

func a5GroupMemberV10(t *testing.T, a5Sub a5Runner) {
	bogus := "sha256:" + strings.Repeat("ab", 32)
	bad := func(path string) []RecipeOperation {
		return []RecipeOperation{{Type: "write-file", Path: path, Content: "x\n", PreimageHash: &bogus}}
	}
	a5Sub("A5-T125/own-member-v10-blocks", func(t *testing.T) {
		build := func(drift bool) (*a5Fixture, string) {
			f := newA5OverlapFixture(t)
			mustWriteFile(t, filepath.Join(f.root, a5Provider), a5Body(""))
			mustWriteFile(t, filepath.Join(f.root, a5SDK), a5Body(""))
			mustWriteFile(t, filepath.Join(f.root, a5Client), a5Body(""))
			mustGit(t, f.root, "add", "-A")
			mustGit(t, f.root, "commit", "-q", "-m", "product seed")
			fx := &a5Fixture{overlapFixture: f}
			f.feature("provider")
			fx.pLanding = fx.a5LandOps("provider", bad(a5SDK), a5Provider, a5Body("PROVIDER"))
			if drift {
				fx.upgrade()
			}
			fx.client()
			return fx, "client"
		}
		cfx, cslug := build(false)
		control := cfx.verify(cslug)
		fx, slug := build(true)
		n := 0
		saved := a3NewRootMeta
		a3NewRootMeta = func() rootMeta { return a5CountOpens{rootMeta: saved(), opened: &n} }
		r := fx.verify(slug)
		a3NewRootMeta = saved
		if n == 0 {
			t.Fatal("A3 was not triggered: the B2 arm never reached G1")
		}
		a5RequireNoA3(t, r)
		if r.ExitCode == 0 {
			t.Fatal("member V10 failure passed")
		}
		if got, want := a5DynRows(t, r), a5DynRows(t, control); got != want {
			t.Fatalf("not the member's ordinary fail():\n got %s\nwant %s", got, want)
		}
	})
	a5Sub("A5-T125/later-member-v10-blocks", func(t *testing.T) {
		const other = "product/other.txt"
		build := func(drift bool) (*a5Fixture, string) {
			fx := newA5Fixture(t)
			mustWriteFile(t, filepath.Join(fx.root, other), a5Body(""))
			mustGit(t, fx.root, "add", "-A")
			mustGit(t, fx.root, "commit", "-q", "-m", "other seed")
			fx.feature("otherp")
			fx.a5LandOps("otherp", bad(other), other, a5Body("OTHER"))
			if drift {
				fx.upgrade()
			}
			fx.feature("client", "provider", "otherp")
			fx.fLanding = fx.land("client", a5Client, a5Body("CLIENT"), true)
			return fx, "client"
		}
		cfx, cslug := build(false)
		control := cfx.verify(cslug)
		fx, slug := build(true)
		n := 0
		saved := a3NewRootMeta
		a3NewRootMeta = func() rootMeta { return a5CountOpens{rootMeta: saved(), opened: &n} }
		r := fx.verify(slug)
		a3NewRootMeta = saved
		if n == 0 {
			t.Fatal("A3 was not triggered: the B2 arm never reached G1")
		}
		a5RequireNoA3(t, r)
		if r.ExitCode == 0 {
			t.Fatal("later member V10 failure passed")
		}
		if got, want := a5DynRows(t, r), a5DynRows(t, control); got != want {
			t.Fatalf("not the later member's ordinary fail():\n got %s\nwant %s", got, want)
		}
	})
}

// a5RequireNoA3 asserts a B2 result carries no A3 trace: no field, R28,
// R29 or latch. Unlike a5RequireDiscarded it allows the released member
// failure class (parent-landing-drift), which the control proves.
func a5RequireNoA3(t *testing.T, r *VerifyReport) {
	t.Helper()
	blob, _ := json.Marshal(r)
	for _, bad := range []string{"closure_explanations", AdvisoryExplainedByRecordedLandings, "Amendment 5", a3TokContextInvalidated} {
		if strings.Contains(string(blob), bad) {
			t.Fatalf("B2 result carries %q:\n%s", bad, blob)
		}
	}
}

// TestA5ClosureRowsConsumerVeto covers AE7's consumer gate for a report
// that publishes its own explanation (A5-T103 fault arm, A5-T105
// missing-record arm). T = client is explained (provider by upgrade); a
// later unrecorded commit restores provider, so the hard descendant D
// passes its own same-run verify ordinarily. D overwrites T's path, so
// T's current anchor blocks and A1 assesses D. Inject a single bad
// observation in D's otherwise healthy actual record, or remove only
// a cached receipt. Ordinary nested passes normally have records.
func TestA5ClosureRowsConsumerVeto(t *testing.T) { a5GroupConsumerVeto(t, a5RunAll(t)) }

func a5GroupConsumerVeto(t *testing.T, a5Sub a5Runner) {
	a5Sub("A5-T103/fault-child-record-unavailable-vetoes-E6", func(t *testing.T) {
		fx := a5OwnOrdinary(t)
		if d := fx.verify("dclient"); d.ExitCode != 0 {
			t.Fatalf("D's standalone verify must pass: exit=%d failed_at=%q", d.ExitCode, d.FailedAt)
		}
		ctx := a5Shared(t, fx)
		m := a5FaultRecord(ctx, "dclient", "W1", "src/fresh.go", "file")
		r := a5RunReport(t, ctx, fx, "client")
		if m.hits != 1 || !ctx.overlapVerifyMemo["dclient"].passed {
			t.Fatal("ordinary pass/W1 injection missing")
		}
		if r.ExitCode == 0 {
			t.Fatal("an ordinary child's pass was consumed without its execution record")
		}
		if len(r.ClosureExplanations) != 1 || r.ClosureExplanations[0].Member != "provider" {
			t.Fatalf("the parent's own explanation must stand: %+v", r.ClosureExplanations)
		}
		if _, ok := advisoryByCode(r, AdvisoryExplainedByRecordedLandings); !ok {
			t.Fatal("own R28 lost")
		}
		a := r.OverlapAssessment
		if a == nil {
			t.Fatal("a report with its own explanation must still be assessed")
		}
		want := "descendant dclient cannot be used as an explanation (E6: its own same-run verify passed, but historical closure (ADR-013 Amendment 5) cannot rely on it — path-alias-hazard: child:dclient A3 requires physical evidence for dependency paths: execution-present"
		if a.Class != OverlapInvalidOrMissingEvidence || !strings.HasPrefix(a.Detail, want) {
			t.Fatalf("assessment %s / %q\nwant prefix %q", a.Class, a.Detail, want)
		}
		if len(a.Descendants) != 1 || a.Descendants[0].Slug != "dclient" {
			t.Fatalf("descendants %+v", a.Descendants)
		}
		blob, _ := json.Marshal(a)
		if strings.Contains(string(blob), "closure_explanations") {
			t.Fatalf("a vetoed candidate carries a disclosure: %s", blob)
		}
		if _, ok := advisoryByCode(r, AdvisoryExplainedByDescendant); ok {
			t.Fatal("promotion advisory on a vetoed candidate")
		}
	})
	a5Sub("A5-T105/memo-entry-without-record-refuses-evidence-unavailable", func(t *testing.T) {
		fx := a5OwnOrdinary(t)
		ctx := a5Shared(t, fx)
		n := ctx.sameRunDescendantVerify(fx.s, "dclient")
		if !n.passed || n.record == nil {
			t.Fatal("ordinary pass missing its actual record")
		}
		n.record = nil
		ctx.overlapVerifyMemo["dclient"] = n
		client := a5RunReport(t, ctx, fx, "client")
		if client == nil || client.ExitCode == 0 || client.OverlapAssessment == nil ||
			!strings.Contains(client.OverlapAssessment.Detail, "child:dclient A3 requires physical evidence for dependency paths: evidence-unavailable") {
			t.Fatalf("cached ordinary pass consumed without a record: %+v", client)
		}
	})
}
