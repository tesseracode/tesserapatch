package workflow

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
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
	preview := c.Verify(child)
	if preview.Verdict != "passed" {
		t.Fatalf("no-write preview: %s", preview.Verdict)
	}
	st, err := c.Store.LoadFeatureStatus(child)
	if err != nil || !reflect.DeepEqual(st.Verify, bad) {
		t.Fatalf("no-write replaced failure: %v %+v", err, st.Verify)
	}
	var want []string
	for i, row := range preview.Checks {
		want = append(want, row.ID)
		preview.Checks[i] = store.VerifyCheckResult{ID: row.ID, Severity: SeverityBlock}
	}
	if ids, _ := verifyFailureCodes(preview); len(ids) != 12 || !slices.Equal(ids, want) {
		t.Fatalf("closed projection %v differs from native vocabulary %v", ids, want)
	}
	intent := filepath.Join(c.Store.Root, ".tpatch", "features", child, "spec.md")
	mustWriteFile(t, intent, "")
	if next := run(); next.Passed || next.FailedAt != "" || !slices.Contains(next.FailedCheckIDs, CheckIntentFilesPresent) || slices.Contains(next.FailedCheckIDs, CheckRecipeReplayClean) {
		t.Fatalf("new failure retained prior codes: %+v", next)
	}
	mustWriteFile(t, intent, "intent\n")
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
	if _, err := RunVerify(c.Store, parent, VerifyOptions{}); err != nil {
		t.Fatal(err)
	}
	check("parent reverify", st, store.LabelVerifiedFresh)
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
	writeRecipeBytes(t, s, "root", `{"feature":"root","operations":[]}`)
	if got := DeriveFreshnessLabel(s, st); got != store.LabelVerifiedStale {
		t.Fatalf("transitive recipe change: %s", got)
	}
}

func TestP16LiveAdmissionAndInputs(t *testing.T) {
	for _, tc := range []struct{ slug, change string }{
		{"c", "duplicate"}, {"p", "folded"}, {"root", "duplicate"}, {"c", "symlink"}, {"p", "symlink"},
		{"root", "missing"}, {"root", "recipe-owner"}, {"c", "state"}, {"c", "base"}, {"p", "base"},
		{"c", "satisfied-by"}, {"p", "satisfied-by"}, {"c", "superseded"}, {"p", "superseded"},
	} {
		t.Run(tc.slug+"-"+tc.change, func(t *testing.T) {
			s := planTestEnv(t, true)
			addPlanFeature(t, s, "root", nil)
			addPlanFeature(t, s, "p", []store.Dependency{{Slug: "root", Kind: store.DependencyKindHard}})
			addPlanFeature(t, s, "c", []store.Dependency{{Slug: "p", Kind: store.DependencyKindHard}})
			setFeatureState(t, s, "p", store.StateApplied)
			child, err := s.LoadFeatureStatus("c")
			if err != nil {
				t.Fatal(err)
			}
			child.Verify = &store.VerifyRecord{Passed: true, ParentSnapshot: map[string]store.FeatureState{"p": store.StateApplied}}
			bindTruthTable(t, s, child)
			dir := filepath.Join(s.Root, ".tpatch", "features", tc.slug)
			path := filepath.Join(dir, "status.json")
			switch tc.change {
			case "duplicate", "folded":
				raw, err := os.ReadFile(path)
				if err != nil {
					t.Fatal(err)
				}
				key := "slug"
				if tc.change == "folded" {
					key = "Slug"
				}
				mustWriteFile(t, path, `{"`+key+`":"foreign",`+strings.TrimPrefix(strings.TrimSpace(string(raw)), "{"))
				if decoded, err := s.LoadFeatureStatus(tc.slug); err != nil || decoded.Slug != tc.slug {
					t.Fatalf("must still decode as %q: %v", tc.slug, err)
				}
			case "symlink":
				other := filepath.Join(s.Root, "moved")
				if err := os.Rename(dir, other); err != nil {
					t.Fatal(err)
				}
				if err := os.Symlink(other, dir); err != nil {
					t.Skipf("symlink unavailable: %v", err)
				}
			case "missing":
				if err := os.Remove(path); err != nil {
					t.Fatal(err)
				}
			case "recipe-owner":
				writeRecipeBytes(t, s, tc.slug, `{"feature":"foreign","feature":"root"}`)
				inv, err := buildInventory(s)
				if err != nil {
					t.Fatal(err)
				}
				if dependencyDigest(child, child.Verify.ParentSnapshot, inv.Statuses(), inv.Entry) != "" {
					t.Fatal("bound contradictory recipe owner")
				}
			case "superseded":
				addPlanFeature(t, s, "replacement", []store.Dependency{{Slug: tc.slug, Kind: store.DependencyKindSupersedes}})
			default:
				st, err := s.LoadFeatureStatus(tc.slug)
				if err != nil {
					t.Fatal(err)
				}
				switch tc.change {
				case "state":
					st.State = store.StateApplied
				case "base":
					st.Apply.BaseCommit = strings.Repeat("a", 40)
				case "satisfied-by":
					st.DependsOn[0].SatisfiedBy = strings.Repeat("b", 40)
				}
				if err := s.SaveFeatureStatus(st); err != nil {
					t.Fatal(err)
				}
				if st.Slug == child.Slug {
					st.Verify = child.Verify
					child = st
				}
			}
			if got := DeriveFreshnessLabel(s, child); got != store.LabelVerifiedStale {
				t.Fatalf("got %s after drift", got)
			}
		})
	}
}

func TestP16UnavailablePassUsesCaptureOnly(t *testing.T) {
	s := planTestEnv(t, true)
	addPlanFeature(t, s, "c", []store.Dependency{{Slug: "p", Kind: store.DependencyKindHard}})
	inv, err := buildInventory(s)
	if err != nil {
		t.Fatal(err)
	}
	st := *inv.Entry("c").Status
	// A late parent cannot repair the captured binding. Exercise the
	// projection, not the policy that decides whether the run passes.
	addPlanFeature(t, s, "p", nil)
	setFeatureState(t, s, "p", store.StateApplied)
	r := VerifyReport{Slug: "c", Verdict: "passed", Persisted: store.VerifyRecord{Passed: true, ParentSnapshot: map[string]store.FeatureState{"p": store.StateApplied}}}
	bindVerifiedPass(&r.Persisted, st, inv)
	st.Verify = &r.Persisted
	if !st.Verify.Passed || !st.Verify.BindingUnavailable || st.Verify.DependencyDigest != "" || DeriveFreshnessLabel(s, st) != store.LabelVerifiedStale {
		t.Fatalf("unavailable pass: %+v", st.Verify)
	}
	var out strings.Builder
	r.WriteHumanReport(&out)
	if !strings.Contains(out.String(), "freshness binding unavailable") {
		t.Fatalf("missing notice: %s", out.String())
	}
}

func BenchmarkP16FreshnessChain(b *testing.B) {
	for _, n := range []int{8, 32, 128} {
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			s, err := store.Init(b.TempDir())
			if err != nil {
				b.Fatal(err)
			}
			var chain []store.FeatureStatus
			for i := 0; i < n; i++ {
				slug := fmt.Sprintf("node-%d", i)
				if _, err := s.AddFeature(store.AddFeatureInput{Title: slug, Slug: slug, Request: "x"}); err != nil {
					b.Fatal(err)
				}
				st, err := s.LoadFeatureStatus(slug)
				if err != nil {
					b.Fatal(err)
				}
				st.State = store.StateApplied
				st.Verify = &store.VerifyRecord{Passed: true}
				if i > 0 {
					p := chain[i-1].Slug
					st.DependsOn = []store.Dependency{{Slug: p, Kind: store.DependencyKindHard}}
					st.Verify.ParentSnapshot = map[string]store.FeatureState{p: store.StateApplied}
				}
				if err := s.SaveFeatureStatus(st); err != nil {
					b.Fatal(err)
				}
				chain = append(chain, st)
			}
			inv, err := buildInventory(s)
			if err != nil {
				b.Fatal(err)
			}
			for _, st := range chain {
				st.Verify.DependencyDigest = dependencyDigest(st, st.Verify.ParentSnapshot, inv.Statuses(), inv.Entry)
			}
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				for _, st := range chain {
					if got := DeriveFreshnessLabel(s, st); got != store.LabelVerifiedFresh {
						b.Fatalf("%s: %s", st.Slug, got)
					}
				}
			}
		})
	}
}
