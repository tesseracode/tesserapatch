package workflow

// A5-T107: the sole late member-anchor hazard. G1 passes; a later
// effective member's anchor tree, checked only at G2, holds a case-fold
// alias sibling of that member's dependency path.

import (
	"encoding/json"
	"os/exec"
	"strings"
	"testing"
)

// a5T107Fixture is a5TwoExplained where sdkp's member anchor (its own
// landing-parent tree, D48's memberBaselines role) holds product/SDK.txt
// beside sdkp's dependency product/sdk.txt. An unrecorded commit adds
// the sibling by plumbing (skip-worktree, so case-insensitive worktrees
// stay intact) after provider lands and before sdkp lands; another
// removes it right after sdkp lands. Shadow-base, closure-baseline and
// provider's anchor are clean; neither commit touches a member path
// bytewise.
func a5T107Fixture(t *testing.T, alias bool) (*a5Fixture, string) {
	fx := newA5Fixture(t)
	const sib = "product/SDK.txt"
	if alias {
		blob := strings.TrimSpace(mustGitStdin(t, fx.root, "alias\n", "hash-object", "-w", "--stdin"))
		mustGit(t, fx.root, "update-index", "--add", "--cacheinfo", "100644,"+blob+","+sib)
		mustGit(t, fx.root, "update-index", "--skip-worktree", sib)
		mustGit(t, fx.root, "commit", "-q", "-m", "unrecorded: add alias sibling")
	}
	fx.feature("sdkp")
	sdkpLanding := fx.land("sdkp", a5SDK, a5Body("SDKP"), true)
	if alias {
		mustGit(t, fx.root, "update-index", "--force-remove", sib)
		mustGit(t, fx.root, "commit", "-q", "-m", "unrecorded: remove alias sibling")
	}
	fx.upgrade()
	fx.feature("client", "provider", "sdkp")
	fx.fLanding = fx.land("client", a5Client, a5Body("CLIENT"), true)
	if alias {
		for rev, want := range map[string]bool{sdkpLanding + "^": true, fx.pLanding + "^": false, fx.iLanding: false, "HEAD": false} {
			got := strings.Contains(mustGit(t, fx.root, "ls-tree", "--name-only", rev, "product/"), sib)
			if got != want {
				t.Fatalf("precondition: %s in %s = %v, want %v", sib, rev, got, want)
			}
		}
	}
	return fx, "client"
}

func mustGitStdin(t *testing.T, dir, stdin string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	cmd.Stdin = strings.NewReader(stdin)
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("git %v: %v", args, err)
	}
	return string(out)
}

// a5T107Leaves registers A5-T107 in TestA5Windows (D56: A5-T96–A5-T111).
func a5T107Leaves(add a5Register) {
	add("A5-T107/clean-control", a5Fixed(a5T107Clean))
	add("A5-T107/late-anchor-alias", a5Fixed(a5T107Alias))
}

func a5T107Clean(t *testing.T, _ a5Leaf) {
	fx, slug := a5T107Fixture(t, false)
	r := fx.verify(slug)
	if r.ExitCode != 0 || len(r.ClosureExplanations) != 2 {
		blob, _ := json.MarshalIndent(r, "", "  ")
		t.Fatalf("control: want two explanations, got exit %d\n%s", r.ExitCode, blob)
	}

}

func a5T107Alias(t *testing.T, _ a5Leaf) {
	oldHook := a3RunStateHook
	defer func() { a3RunStateHook = oldHook }()
	var st *a3RunState
	a3RunStateHook = func(s *a3RunState) { st = s }
	fx, slug := a5T107Fixture(t, true)
	r := fx.verify(slug)
	// B4: parent-landing-drift at the first provisionally skipped
	// member (provider), R29 naming the late member's anchor role.
	a5RequireRefused(t, r, "provider", a3TokPathAliasHazard)
	v7 := checkByID(t, r, CheckRecipeReplayClean)
	if !strings.Contains(v7.Remediation, "in member-anchor:sdkp") || !strings.Contains(v7.Remediation, `"SDK.txt"`) {
		t.Fatalf("R29 does not name member-anchor:sdkp and the sibling: %s", v7.Remediation)
	}
	if strings.Contains(v7.Remediation, "shadow-base") || strings.Contains(v7.Remediation, "closure-baseline") {
		t.Fatalf("hazard attributed to G1/closure-baseline: %s", v7.Remediation)
	}
	if st == nil || st.latch != nil {
		t.Fatalf("an admission refusal latched: %+v", st)
	}
	// The saved fail() value: the same fixture refused before any
	// skip (root refusal set before the trigger) is the released
	// A3-off value plus R29 (proxy, as in A5-T101).
	a3RunStateHook = func(s *a3RunState) {
		s.rootRefusal = a3Refuse(a3TokRepositorySelection, "control")
	}
	fx2, _ := a5T107Fixture(t, true)
	ctrl := fx2.verify(slug)
	a5RequireRefused(t, ctrl, "provider", a3TokRepositorySelection)
	if got, want := a5DynRows(t, r), a5DynRows(t, ctrl); a5StripR29(got) != a5StripR29(want) {
		t.Fatalf("rows differ from the saved fail():\n got %s\nwant %s", got, want)
	}
	ga, _ := json.Marshal(r.Advisories)
	wa, _ := json.Marshal(ctrl.Advisories)
	if a5HexRE.ReplaceAllString(string(ga), "<oid>") != a5HexRE.ReplaceAllString(string(wa), "<oid>") {
		t.Fatalf("advisories are not the saved fail() list:\n got %s\nwant %s", ga, wa)
	}
	for _, c := range r.Checks {
		if len(c.MemberBaselines) != 0 {
			t.Fatalf("B4 carries member baselines on %s", c.ID)
		}
	}
	if a5StripR29(v7.Remediation) != a5StripR29(checkByID(t, ctrl, CheckRecipeReplayClean).Remediation) {
		t.Fatalf("V7 is not the saved fail() plus R29")
	}

}
