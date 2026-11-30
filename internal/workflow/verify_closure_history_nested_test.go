package workflow

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/tesseracode/tesserapatch/internal/store"
)

// alpha's own verification needs provider's explanation. The publishing
// client has no hard parents. zulu, when present, is an ordinary E6 pass.
func a5InheritedFixture(t *testing.T, sibling bool) *a5Fixture {
	f := newA5Fixture(t)
	f.feature("client")
	f.fLanding = f.landFiles("client", true, a5Client, a5Body("CLIENT"), "src/mid.txt", a5Body("MID"))
	if sibling {
		f.feature("zulu", "client")
		f.land("zulu", "src/mid.txt", a5Body("ZULU"), true)
	}
	f.upgrade()
	f.feature("alpha", "client", "provider")
	f.landFiles("alpha", true, a5Client, a5Body("ALPHA"), "src/alpha.go", a5Body("NEW"))
	return f
}

func a5Shared(t *testing.T, f *a5Fixture) *verifyRunContext {
	t.Helper()
	ctx := newVerifyRunContext(f.s)
	t.Cleanup(ctx.closeA3)
	return ctx
}

func a5RunReport(t *testing.T, ctx *verifyRunContext, f *a5Fixture, slug string) *VerifyReport {
	t.Helper()
	r, err := runVerifyWithContext(f.s, slug, VerifyOptions{NoWrite: true}, ctx)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func a5Rendered(t *testing.T, r *VerifyReport) (string, string) {
	t.Helper()
	var j, h bytes.Buffer
	if err := r.WriteJSONReport(&j); err != nil {
		t.Fatal(err)
	}
	r.WriteHumanReport(&h)
	return j.String(), h.String()
}

func a5CleanInherited(t *testing.T, r *VerifyReport, nested overlapNestedVerify) {
	t.Helper()
	a := r.OverlapAssessment
	if !nested.passed || !nested.currentClean || nested.record == nil || len(nested.closure) != 1 || nested.closure[0].Member != "provider" {
		t.Fatalf("child did not independently pass through A3: %+v", nested)
	}
	if r.ExitCode != 0 || len(r.ClosureExplanations) != 0 || a == nil || len(a.Descendants) != 1 || !reflect.DeepEqual(a.Descendants[0].ClosureExplanations, nested.closure) {
		t.Fatalf("no clean inherited disclosure: exit %d %s, assessment %+v, own %+v", r.ExitCode, r.FailedAt, a, r.ClosureExplanations)
	}
	if _, ok := advisoryByCode(r, AdvisoryExplainedByRecordedLandings); ok {
		t.Fatal("inherited R28 on parent")
	}
	msg, ok := advisoryByCode(r, AdvisoryExplainedByDescendant)
	if !ok || !strings.HasSuffix(msg.Message, "; alpha's own same-run verify passed only because historical closure (ADR-013 Amendment 5) explained the drift of its hard parent(s) provider — see overlap_assessment.descendants[0].closure_explanations") {
		t.Fatalf("missing R27 disclosure: %+v", msg)
	}
}

func TestA5NestedReports(t *testing.T) {
	t.Run("A5-T3/composed-tip", func(t *testing.T) {
		f := newA5Fixture(t)
		f.upgrade()
		f.client()
		f.feature("split", "client")
		f.land("split", a5Client, a5Body("SPLIT"), true)
		d := f.verify("split")
		r := f.verify("client")
		if d.ExitCode != 0 || len(d.ClosureExplanations) != 1 || r.ExitCode != 0 || len(r.ClosureExplanations) != 1 || r.OverlapAssessment == nil || len(r.OverlapAssessment.Descendants) != 1 || !reflect.DeepEqual(r.OverlapAssessment.Descendants[0].ClosureExplanations, d.ClosureExplanations) {
			t.Fatalf("D=%+v F exit=%d, own=%+v assessment=%+v", d.ClosureExplanations, r.ExitCode, r.ClosureExplanations, r.OverlapAssessment)
		}
		msg, ok := advisoryByCode(r, AdvisoryExplainedByDescendant)
		if !ok || !strings.Contains(msg.Message, "split's own same-run verify passed only because historical closure") || checkByID(t, r, CheckPostApplyPatchReplayClean).AnchorResults["current"] != CurrentExplainedByDescendant {
			t.Fatal("missing A1 promotion/disclosure")
		}
	})
	t.Run("A5-T49/unrecorded-before-descendant", func(t *testing.T) {
		f := newA5Fixture(t)
		f.upgrade()
		f.client()
		f.edit(a5Provider, a5Body("UNRECORDED"))
		f.feature("split", "client")
		f.land("split", a5Client, a5Body("SPLIT"), true)
		r := f.verify("client")
		if r.ExitCode != 2 || r.OverlapAssessment == nil || len(r.OverlapAssessment.Descendants) != 1 || len(r.ClosureExplanations) != 1 {
			t.Fatalf("unexpected failure: %+v", r)
		}
		row := r.OverlapAssessment.Descendants[0]
		if row.FailedRule != "E6" || row.Detail != "its own same-run verify failed at parent-landing-drift" || row.ClosureExplanations != nil {
			t.Fatalf("failed child leaked evidence: %+v", row)
		}
	})
}

// A metadata decorator that faults only one phase of one allocation.
type a5WitnessFault struct {
	rootMeta
	slug, phase, rel, class string
	st                      *a3RunState
	hits                    int
}

func (m *a5WitnessFault) depLstat(r *os.Root, rel string) string {
	for _, a := range m.st.allocs {
		if a.slug != m.slug || a.path != r.Name() {
			continue
		}
		ph := "W1"
		if a.w2 != nil {
			ph = "W3"
		} else if a.w1 != nil && a.w1.complete {
			ph = "W2"
		}
		if ph == m.phase && filepath.ToSlash(rel) == m.rel {
			m.hits++
			return m.class
		}
	}
	return m.rootMeta.depLstat(r, rel)
}

func a5FaultRecord(ctx *verifyRunContext, slug, phase, rel, class string) *a5WitnessFault {
	m := &a5WitnessFault{rootMeta: ctx.a3.meta, st: ctx.a3, slug: slug, phase: phase, rel: rel, class: class}
	ctx.a3.meta = m
	return m
}

func a5OwnOrdinary(t *testing.T) *a5Fixture {
	f := newA5Fixture(t)
	f.upgrade()
	f.client()
	f.edit(a5Provider, a5Body("PROVIDER"))
	f.feature("dclient", "client")
	f.landFiles("dclient", true, a5Client, a5Body("DCLIENT"), "src/fresh.go", a5Body("FRESH"))
	return f
}

// The publishing bracket's step 7 occurs after 6a; admission has
// a distinct endpoint and a retained context may publish several times.
type a5LastEqualFault struct {
	rootMeta
	st    *a3RunState
	label string
	armed bool
	hits  int
}

func (m *a5LastEqualFault) pathObserve(path string) a3RootObs {
	o := m.rootMeta.pathObserve(path)
	if m.armed {
		for _, a := range m.st.allocs {
			if a.path == path && a.label == m.label && len(a.binding) > 0 && len(a.trace) > 0 && a.trace[len(a.trace)-1] == "6a" {
				m.hits++
				m.armed = false
				return a5Local
			}
		}
	}
	return o
}

func a5T143(arm string) func(*testing.T, a5Leaf) {
	return func(t *testing.T, _ a5Leaf) {
		f := a5InheritedFixture(t, true)
		ctx := a5Shared(t, f)
		d := ctx.sameRunDescendantVerify(f.s, "alpha")
		s := ctx.sameRunDescendantVerify(f.s, "zulu")
		if !d.passed || len(d.closure) == 0 || !s.passed || s.record == nil || len(s.closure) != 0 {
			t.Fatalf("cache precondition: D=%+v S=%+v", d, s)
		}
		label := "shadow:zulu:1"
		if arm == "self" {
			label = "shadow:client:1"
		}
		m := &a5LastEqualFault{rootMeta: ctx.a3.meta, st: ctx.a3, label: label, armed: true}
		ctx.a3.meta = m
		r := a5RunReport(t, ctx, f, "client")
		j, h := a5Rendered(t, r)
		a := r.OverlapAssessment
		if m.hits != 1 || ctx.a3.latch != nil || r.SchemaVersion != "1.4" || r.ExitCode != 2 || r.FailedAt != FailedAtLandedContentAbsent || a == nil || a.Class != OverlapInvalidOrMissingEvidence || a.FailedStep != OverlapStepEligibility || len(a.Descendants) != 2 || a.Descendants[0].Slug != "alpha" || a.Descendants[0].FailedRule != "" || a.Descendants[1].Slug != "zulu" {
			t.Fatalf("publishing Local not observed: hits=%d latch=%v %s", m.hits, ctx.a3.latch, j)
		}
		want := "historical closure (ADR-013 Amendment 5) cannot rely on this run's evidence for descendants alpha, zulu — query-failed: self context-cwd@shadow:client:1: identity-unavailable"
		rem := remediationR26Execution("client", "eligibility", want)
		if arm != "self" {
			inner := "its own same-run verify passed, but historical closure (ADR-013 Amendment 5) cannot rely on it — query-failed: child:zulu context-cwd@shadow:zulu:1: identity-unavailable"
			want = "descendant zulu cannot be used as an explanation (E6: " + inner + ")"
			rem = remediationR26("client", "zulu", "E6", inner)
			if a.Descendants[1].FailedRule != "E6" || a.Descendants[1].Detail != inner {
				t.Fatal(a.Descendants[1])
			}
		} else if a.Descendants[1].FailedRule != "" {
			t.Fatal("self marked a candidate")
		}
		if a.Detail != want || checkByID(t, r, CheckPostApplyPatchReplayClean).Remediation != rem || !strings.Contains(h, rem) || strings.Contains(j+h, "closure_explanations") || strings.Contains(j+h, "explained-by-") || strings.Contains(j+h, "is withdrawn") {
			t.Fatalf("wrong Local renderer\n%s\n%s", j, h)
		}
		if arm == "clean-consumer" {
			clean := a5RunReport(t, ctx, f, "client")
			cj, ch := a5Rendered(t, clean)
			if clean.OverlapAssessment == nil || clean.OverlapAssessment.Class != OverlapRecordedDescendantEvolution || len(clean.OverlapAssessment.Descendants) != 2 || clean.OverlapAssessment.Descendants[0].Slug != "zulu" || clean.OverlapAssessment.Descendants[1].Slug != "alpha" || !reflect.DeepEqual(clean.OverlapAssessment.Descendants[1].ClosureExplanations, d.closure) || len(clean.OverlapAssessment.Descendants[0].ClosureExplanations) != 0 || !strings.Contains(cj, "closure_explanations") || !strings.Contains(ch, "only a single direct hard child") {
				t.Fatalf("clean consumer did not publish R25/disclosure: %s\n%s", cj, ch)
			}
		}
		if !reflect.DeepEqual(ctx.overlapVerifyMemo["alpha"], d) || !reflect.DeepEqual(ctx.overlapVerifyMemo["zulu"], s) || ctx.a3.ordinals["alpha"] != 1 || ctx.a3.ordinals["zulu"] != 1 {
			t.Fatal("Local mutated a memo or repeated child verify")
		}
	}
}

func a5T144c(realLink bool) func(*testing.T, a5Leaf) {
	return func(t *testing.T, lf a5Leaf) {
		if realLink {
			err := os.Symlink(a5CanonicalDir(t), filepath.Join(a5CanonicalDir(t), "probe"))
			a5Capability(t, lf, err == nil, "os.Symlink: "+errString(err))
		}
		f := a5InheritedFixture(t, false)
		main := f.root
		caller := filepath.Join(a5CanonicalDir(t), "caller")
		mustGit(t, main, "worktree", "add", "--detach", "-q", caller, "HEAD")
		s, err := store.Open(caller)
		if err != nil {
			t.Fatal(err)
		}
		f.root, f.s = caller, s
		ctx := a5Shared(t, f)
		prev := a5RunReport(t, ctx, f, "alpha")
		prevj, _ := a5Rendered(t, prev)
		d := ctx.sameRunDescendantVerify(s, "alpha")
		if !d.passed || d.record == nil || len(d.closure) != 1 || len(d.closureEvidenceMembers) != 1 || d.record.alloc.slug != "alpha" {
			t.Fatalf("no A3 child: %+v", d)
		}
		b := d.record.alloc
		before := slices.Clone(b.binding)
		if len(before) == 0 {
			t.Fatal("no retained binding")
		}
		var transition func()
		if realLink {
			l := &a5Linked{main: main, r: caller, admin: filepath.Join(main, ".git", "worktrees", "caller"), a5Nat: &a5Nat{commit: ctx.head}}
			_, otherAdmin := a5OtherView(t, l)
			wl := filepath.Join(main, ".git", "wl")
			transition = func() {
				if err := os.Symlink(filepath.Dir(otherAdmin), wl); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(filepath.Join(caller, ".git"), []byte("gitdir: "+filepath.Join(wl, "caller")+"\n"), 0644); err != nil {
					t.Fatal(err)
				}
				if head := mustGit(t, caller, "rev-parse", "HEAD"); head != ctx.head {
					t.Fatal("changed HEAD")
				}
			}
		} else {
			armed := false
			transition = func() { armed = true }
			a5Reader(t, func(p string, g bool, real func() a3RawMeta) a3RawMeta {
				if armed && p == filepath.Join(caller, ".git") && b.trace[len(b.trace)-1] == "6a" {
					return a3RawMeta{bytes: []byte("gitdir: " + caller + "\n")}
				}
				return real()
			})
		}
		hook := a3AdmitContextHook
		defer func() { a3AdmitContextHook = hook }()
		changed := false
		a3AdmitContextHook = func(dir, label string) *a3Refusal {
			ref := hook(dir, label)
			if label == "root" && !changed {
				changed = true
				transition()
			}
			return ref
		}
		n := len(b.trace)
		r := a5RunReport(t, ctx, f, "client")
		j, h := a5Rendered(t, r)
		want := remediationR30("historical closure revalidation probe failed (context-cwd, noncanonical-root, root)", "client", []string{"provider"})
		if !changed || ctx.a3.latch == nil || ctx.a3.latch.String() != "query-failed/context-cwd@root" || b.lost || !bytes.Equal(b.binding, before) || !slices.Equal(b.trace[n:], []string{"bracket", "first-equal", "probes", "query", "parse", "registration", "6a"}) || r.ExitCode != 2 || r.FailedAt != FailedAtSnapshotUnstable || strings.Contains(j+h, "overlap_assessment") || strings.Contains(j+h, "closure_explanations") || strings.Contains(j+h, "cannot rely on") || strings.Contains(j+h, "explained-by-") || !strings.Contains(h, want) {
			t.Fatalf("wrong withdrawal trace=%v, latch=%+v\n%s\n%s", b.trace[n:], ctx.a3.latch, j, h)
		}
		for _, id := range []string{CheckRecipeReplayClean, CheckPostApplyPatchReplayClean, CheckWriteFilePreimageFresh} {
			c := checkByID(t, r, id)
			if c.Passed || c.Skipped || c.Remediation != want || c.Reason != "" {
				t.Fatalf("R30 %s: %+v", id, c)
			}
		}
		if cached := ctx.overlapVerifyMemo["alpha"]; cached.passed || cached.currentClean || len(cached.closure) > 0 || cached.record != nil {
			t.Fatal("withdrawal left a consumable memo")
		}
		nextj, _ := a5Rendered(t, prev)
		if nextj != prevj {
			t.Fatal("previous report changed")
		}
		if realLink {
			if err := os.WriteFile(filepath.Join(caller, ".git"), []byte("gitdir: "+filepath.Join(main, ".git", "worktrees", "caller")+"\n"), 0644); err != nil {
				t.Fatal(err)
			}
		}
		for _, fresh := range []bool{false, true} {
			if fresh {
				clear(ctx.a3.closureMemo)
			}
			r := a5RunReport(t, ctx, f, "alpha")
			a5RequireRefused(t, r, "provider", a3TokContextInvalidated)
			if !strings.Contains(checkByID(t, r, CheckRecipeReplayClean).Remediation, "query-failed/context-cwd@root") || fresh && len(ctx.a3.closureMemo) != 0 {
				t.Fatal("fresh or cached proof crossed latch")
			}
		}
		if realLink {
			ctx.closeA3()
			if b.outcome != "prune-completed" || !a5HasTrace(b.trace, "delegate") {
				t.Fatalf("cleanup: %s %v", b.outcome, b.outcomeErr)
			}
			if _, err := os.Lstat(b.path); !errors.Is(err, os.ErrNotExist) {
				t.Fatalf("retained B survived: %v", err)
			}
		}
	}
}
