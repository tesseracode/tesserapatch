package workflow

// A5-T40 (ADR-013 Amendment 5 D46–D48): the non-triggering forms keep
// their released remediation byte for byte — R14b-undetermined (failed
// ancestry query), R14b (M's landing not in A's history) and R14 (T in
// forward mode) — with no R29, no walk and no tree listing, while
// pre-capture admission and the Git-free lexical/phase capture (W1) still
// run in every floor-eligible execution, forward mode included. D46 never
// consumes the forward allocation. Mutation caught: capture gated on
// landed mode (the forward arm sees no W1 open), or A3 entered outside the
// trigger (a listing read or an A3 suffix).

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/tesseracode/tesserapatch/internal/gitutil"
)

type a5T40Counts struct{ metas, opens, closes, reads int }

func a5T40Observe(t *testing.T, run func()) a5T40Counts {
	t.Helper()
	oldMeta, oldLs := a3NewRootMeta, a3LsTreeHook
	defer func() { a3NewRootMeta, a3LsTreeHook = oldMeta, oldLs }()
	var metas []*a5ScriptMeta
	a3NewRootMeta = func() rootMeta {
		m := &a5ScriptMeta{inner: oldMeta()}
		metas = append(metas, m)
		return m
	}
	var c a5T40Counts
	a3LsTreeHook = func(root, oid string) ([]gitutil.TreeEntry, gitutil.EvidenceGitResult, error) {
		c.reads++
		return oldLs(root, oid)
	}
	run()
	c.metas = len(metas)
	for _, m := range metas {
		c.opens += m.openN
		c.closes += m.closeN
	}
	return c
}

func a5T40RequireNoA3(t *testing.T, r *VerifyReport, c a5T40Counts) {
	t.Helper()
	if len(r.ClosureExplanations) != 0 {
		t.Fatalf("closure_explanations on a non-triggering form: %+v", r.ClosureExplanations)
	}
	if _, ok := advisoryByCode(r, AdvisoryExplainedByRecordedLandings); ok {
		t.Fatal("R28 on a non-triggering form")
	}
	if v7 := checkByID(t, r, CheckRecipeReplayClean).Remediation; strings.Contains(v7, "Amendment 5") {
		t.Fatalf("A3 entered outside the trigger: %s", v7)
	}
	if c.reads != 0 {
		t.Fatalf("A3 listed %d trees outside the trigger", c.reads)
	}
	// Pre-capture admission ran (one run state) and W1 captured the
	// allocation exactly once (one open, one close).
	if c.metas != 1 || c.opens != 1 || c.closes != 1 {
		t.Fatalf("pre-capture admission / W1 capture: %+v, want one run state and one W1 open/close", c)
	}
}

func TestA5T40NonTriggeringFormsKeepReleasedTextAndCapture(t *testing.T) {
	t.Run("A5-T40/landing-not-in-history-R14b", func(t *testing.T) {
		f, childLanding, parentRelanding := a4T3(t)
		var r *VerifyReport
		c := a5T40Observe(t, func() { r = f.verify("child") })
		anchor := requireReplayAnchor(t, f.root, r, childLanding)
		requireAncestry(t, f.root, parentRelanding, anchor, false)
		if got, want := requireParentLandingDrift(t, r), remediationR14b("parent", parentRelanding, "child", childLanding); got != want {
			t.Fatalf("R14b changed:\n got %q\nwant %q", got, want)
		}
		a5T40RequireNoA3(t, r, c)
	})
	t.Run("A5-T40/ancestry-query-fails-R14b-undetermined", func(t *testing.T) {
		skipWithoutPOSIXGitShim(t)
		f, childLanding, parentRelanding := a4T3(t)
		anchor := requireReplayAnchor(t, f.root, f.verify("child"), childLanding)
		installFailingAncestryGit(t, parentRelanding, anchor)
		var r *VerifyReport
		c := a5T40Observe(t, func() { r = f.verify("child") })
		requireR14bUndetermined(t, requireParentLandingDrift(t, r), "child", childLanding, "simulated object store failure")
		a5T40RequireNoA3(t, r, c)
	})
	t.Run("A5-T40/forward-mode-R14-captures", func(t *testing.T) {
		ch, parent, child := buildLandedParentChain(t, poisonRecipe("parent"), "parent-seed\nPARENT-CHANGE\n")
		parentLanding := gitHeadOf(t, ch.Root)
		mustWriteFile(t, filepath.Join(ch.Root, "src", "parent.txt"), "parent-seed\n")
		mustGit(t, ch.Root, "add", "-A")
		mustGit(t, ch.Root, "commit", "-q", "-m", "revert the parent")
		var r *VerifyReport
		c := a5T40Observe(t, func() { r = ch.Verify(child) })
		if r.LandingEvidence.State != EvidenceNone {
			t.Fatalf("precondition: forward mode needs evidence none; got %s", r.LandingEvidence.State)
		}
		if r.FailedAt != FailedAtParentLandingDrift || r.ParentSlug != parent || r.ExitCode != 2 {
			t.Fatalf("failed_at=%q parent=%q exit=%d", r.FailedAt, r.ParentSlug, r.ExitCode)
		}
		if got, want := checkByID(t, r, CheckRecipeReplayClean).Remediation, remediationR14(parent, parentLanding); got != want {
			t.Fatalf("R14 changed:\n got %q\nwant %q", got, want)
		}
		a5T40RequireNoA3(t, r, c)
	})
}
