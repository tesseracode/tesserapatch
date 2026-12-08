package workflow

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"github.com/tesseracode/tesserapatch/internal/gitutil"
	"github.com/tesseracode/tesserapatch/internal/store"
)

func a5T73Stable(arm, order string) a5Callback {
	return func(t *testing.T, _ a5Leaf) {
		f := newA5Fixture(t)
		f.feature("sdkp")
		f.land("sdkp", a5SDK, a5Body("SDKP"), true)
		f.upgrade()
		if arm == "r29" {
			f.edit(a5SDK, a5Body("UNRECORDED"))
		}
		first, second := "target-m", "target-z"
		if order == "pass-first" {
			second = "target-a"
		}
		f.feature(second, "provider")
		f.land(second, a5Client, a5Body("PARENT"), true)
		if order == "nested" {
			f.feature(first, "provider", "sdkp", second)
			f.land(first, a5Client, a5Body("CHILD"), true)
		} else {
			f.feature(first, "provider", "sdkp")
			f.land(first, "product/other.txt", a5Body("INDEPENDENT"), true)
		}
		if arm == "d13" {
			if err := f.s.MarkFeatureState("sdkp", store.StateUnapplied, "unapply", ""); err != nil {
				t.Fatal(err)
			}
		}
		oldState, oldDiff := a3RunStateHook, a3DiffTreeTouches
		defer func() { a3RunStateHook, a3DiffTreeTouches = oldState, oldDiff }()
		var state *a3RunState
		a3RunStateHook = func(s *a3RunState) { state = s }
		if arm == "d49" {
			a3DiffTreeTouches = func(root string, r [][2]string, paths []string) gitutil.EvidenceGitResult {
				if slices.Equal(paths, []string{a5SDK}) {
					return gitutil.EvidenceGitResult{Ran: true, ExitCode: 129}
				}
				return oldDiff(root, r, paths)
			}
		}
		requireM1 := func() {
			t.Helper()
			if state == nil || state.latch != nil {
				t.Fatal("stable arbitration did not keep a clear latch")
			}
			for k, p := range state.closureMemo {
				if k.target == first && k.member == "provider" && p.refusal == nil && len(p.explanation.Landings) == 1 &&
					p.explanation.Landings[0].Commit == f.iLanding {
					return
				}
			}
			t.Fatal("no successful M1 proof for failing target")
		}
		d := f.verify(first)
		requireM1()
		if arm == "d13" {
			if d.FailedAt != FailedAtParentUnapplied || d.ParentSlug != "sdkp" || d.ExitCode != 2 ||
				checkByID(t, d, CheckRecipeReplayClean).Remediation != remediationR16("sdkp", first) {
				t.Fatalf("not original D13 failure: %+v", d)
			}
			a5RequireDiscarded(t, d)
		} else {
			token := a3TokUnexplainedCommit
			if arm == "d49" {
				token = a3TokQueryFailed
				if !strings.HasSuffix(checkByID(t, d, CheckRecipeReplayClean).Remediation, "query-failed: diff-tree exited 129") {
					t.Fatal("not the injected D49 refusal")
				}
			}
			a5RequireRefused(t, d, "sdkp", token)
		}
		for _, c := range []struct{ id, reason string }{
			{CheckPostApplyPatchReplayClean, "skipped: parent-replay aborted before V8"},
			{CheckWriteFilePreimageFresh, "skipped: parent-replay aborted before V10"},
		} {
			if got := checkByID(t, d, c.id); !got.Skipped || got.Reason != c.reason {
				t.Fatalf("wrong stable skip for %s: %+v", c.id, got)
			}
		}
		p := f.verify(second)
		if order == "nested" {
			requireM1()
			if p.ExitCode != 2 || len(p.ClosureExplanations) != 1 || p.ClosureExplanations[0].Member != "provider" ||
				p.OverlapAssessment == nil || len(p.OverlapAssessment.Descendants) != 1 {
				t.Fatalf("F lost own evidence or child: exit=%d own=%+v assessment=%+v", p.ExitCode, p.ClosureExplanations, p.OverlapAssessment)
			}
			row := p.OverlapAssessment.Descendants[0]
			r28, ok := advisoryByCode(p, AdvisoryExplainedByRecordedLandings)
			_, promoted := advisoryByCode(p, AdvisoryExplainedByDescendant)
			if !ok || r28.Slug != "provider" || promoted || row.Slug != first || row.FailedRule != OverlapRuleE6 ||
				row.Detail != "its own same-run verify failed at "+d.FailedAt || len(row.ClosureExplanations) != 0 {
				t.Fatalf("wrong E6 row/advisories: %+v %+v", row, p.Advisories)
			}
			return
		}
		if p.ExitCode != 0 || len(p.ClosureExplanations) != 1 || p.ClosureExplanations[0].Member != "provider" {
			t.Fatalf("independent T2 did not explain: %+v", p)
		}
		if a, ok := advisoryByCode(p, AdvisoryExplainedByRecordedLandings); !ok || a.Slug != "provider" {
			t.Fatal("independent T2 missing R28")
		}
		agg, err := RunVerifyAll(f.s, VerifyOptions{NoWrite: true})
		if err != nil {
			t.Fatal(err)
		}
		requireM1()
		var seen []string
		for _, e := range agg.Features {
			if e.Slug != first && e.Slug != second {
				continue
			}
			seen = append(seen, e.Slug)
			want := d
			if e.Slug == second {
				want = p
			}
			if e.Report == nil {
				t.Fatalf("missing --all report for %s", e.Slug)
			}
			got := *e.Report
			got.VerifiedAt = want.VerifiedAt
			b, err := json.Marshal(got)
			if err != nil {
				t.Fatal(err)
			}
			w, err := json.Marshal(want)
			if err != nil || string(b) != string(w) {
				t.Fatalf("--all differs for %s: %v\n%s\n%s", e.Slug, err, b, w)
			}
		}
		wantOrder := []string{first, second}
		if order == "pass-first" {
			slices.Reverse(wantOrder)
		}
		if !slices.Equal(seen, wantOrder) {
			t.Fatalf("actual aggregate order %v, want %v", seen, wantOrder)
		}
	}
}
