package workflow

import (
	"os"
	"slices"
	"testing"

	"github.com/tesseracode/tesserapatch/internal/store"
)

func TestP12FailureCodesClosedAndOrdered(t *testing.T) {
	r := &VerifyReport{FailedAt: "/private/path", Checks: []store.VerifyCheckResult{
		{ID: CheckRecipeGenerationCoverage, Severity: SeverityBlock, Reason: "arbitrary prose"},
		{ID: CheckRecipeParses, Severity: SeverityBlock, Remediation: "/private/path"},
		{ID: CheckRecipeParses, Severity: SeverityBlock},
		{ID: CheckIntentFilesPresent, Severity: SeverityWarn},
		{ID: CheckRecipeReplayClean, Severity: SeverityBlock, Skipped: true},
		{ID: CheckDepMetadataValid, Severity: SeverityBlock, Passed: true},
		{ID: "/private/path", Severity: SeverityBlockAbort},
	}}
	ids, at := verifyFailureCodes(r)
	if at != "" || !slices.Equal(ids, []string{CheckRecipeParses, CheckRecipeGenerationCoverage}) {
		t.Fatalf("unexpected failure projection: %q %q", ids, at)
	}
}

func TestP12LatestNativeFailure(t *testing.T) {
	c, parent, child := buildLandedParentChain(t, poisonRecipe("parent"), "parent-seed\nPARENT-CHANGE\n")
	path := c.Store.PatchGenerationsPath(parent)
	mustWriteFile(t, path, "{ not json")
	run := func() *store.VerifyRecord {
		t.Helper()
		if _, err := RunVerify(c.Store, child, VerifyOptions{}); err != nil {
			t.Fatal(err)
		}
		st, err := c.Store.LoadFeatureStatus(child)
		if err != nil || st.Verify == nil {
			t.Fatalf("missing persisted record: %v", err)
		}
		return st.Verify
	}
	bad := run()
	if bad.Passed || bad.FailedAt != FailedAtInventoryUnreadable || !slices.Contains(bad.FailedCheckIDs, CheckRecipeReplayClean) {
		t.Fatalf("missing native failure: %+v", bad)
	}
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if good := run(); !good.Passed || good.FailedAt != "" || len(good.FailedCheckIDs) != 0 || good.DependencyDigest == "" {
		t.Fatalf("pass did not replace failure: %+v", good)
	}
}

func TestP16NativeDependencyDrift(t *testing.T) {
	c, parent, child := buildLandedParentChain(t, poisonRecipe("parent"), "parent-seed\nPARENT-CHANGE\n")
	if _, err := RunVerify(c.Store, child, VerifyOptions{}); err != nil {
		t.Fatal(err)
	}
	st, err := c.Store.LoadFeatureStatus(child)
	if err != nil || st.Verify == nil || !st.Verify.Passed {
		t.Fatalf("missing pass: %v %+v", err, st.Verify)
	}
	check := func(name string, status store.FeatureStatus, want store.ReconcileLabel) {
		t.Helper()
		if got := DeriveFreshnessLabel(c.Store, status); got != want {
			t.Fatalf("%s: got %s, want %s", name, got, want)
		}
	}
	check("baseline", st, store.LabelVerifiedFresh)
	legacy := *st.Verify
	legacy.DependencyDigest = ""
	changed := st
	changed.Verify = &legacy
	check("legacy", changed, store.LabelVerifiedStale)
	legacy.Passed = false
	check("legacy failure", changed, store.LabelVerifyFailed)
	changed = st
	changed.DependsOn = nil
	check("removed", changed, store.LabelVerifiedStale)
	changed.DependsOn = []store.Dependency{{Slug: parent, Kind: store.DependencyKindSoft}}
	check("kind", changed, store.LabelVerifiedStale)
	changed.DependsOn = append(slices.Clone(st.DependsOn), store.Dependency{Slug: "other", Kind: store.DependencyKindSoft})
	check("added", changed, store.LabelVerifiedStale)
	changed.DependsOn[1].Kind = store.DependencyKindHard
	check("new hard parent", changed, store.LabelVerifiedStale)
	gen := c.Store.PatchGenerationsPath(parent)
	mustWriteFile(t, gen, `{"current_generation":2}`)
	check("generation", st, store.LabelVerifiedStale)
	if err := os.Remove(gen); err != nil {
		t.Fatal(err)
	}
	check("restored", st, store.LabelVerifiedFresh)
	writePatchBytes(t, c.Store, parent, "different bytes")
	check("same-state patch", st, store.LabelVerifiedStale)
}

func TestP16HardClosureCapture(t *testing.T) {
	s := planTestEnv(t, true)
	addPlanFeature(t, s, "root", nil)
	addPlanFeature(t, s, "p", []store.Dependency{{Slug: "root", Kind: store.DependencyKindHard}})
	addPlanFeature(t, s, "c", []store.Dependency{{Slug: "p", Kind: store.DependencyKindHard}, {Slug: "root", Kind: store.DependencyKindSoft}})
	setParentState(t, s, "p", store.StateApplied, store.ReconcileReapplied, "2025-03-01T00:00:00Z")
	st, err := s.LoadFeatureStatus("c")
	if err != nil {
		t.Fatal(err)
	}
	st.Verify = &store.VerifyRecord{Passed: true, ParentSnapshot: map[string]store.FeatureState{"p": store.StateApplied}}
	bindTruthTable(t, s, st)
	slices.Reverse(st.DependsOn)
	if got := DeriveFreshnessLabel(s, st); got != store.LabelVerifiedFresh {
		t.Fatalf("reorder: %s", got)
	}
	writeRecipeBytes(t, s, "root", `{"ops":[]}`)
	if got := DeriveFreshnessLabel(s, st); got != store.LabelVerifiedStale {
		t.Fatalf("transitive recipe change: %s", got)
	}
}
