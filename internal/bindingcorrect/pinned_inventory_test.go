//go:build (darwin && !ios) || (linux && !android)

package bindingcorrect

import (
	"encoding/json"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"

	rr "github.com/tesseracode/tesserapatch/internal/recipereceipt"
	"github.com/tesseracode/tesserapatch/internal/store"
)

func inventoryDiamond() map[string]store.FeatureStatus {
	nodes := map[string]store.FeatureStatus{}
	for name, edges := range map[string][]store.Dependency{
		"child": {{Slug: "old", Kind: "hard"}, {Slug: "left", Kind: "hard"}, {Slug: "other", Kind: "soft"}},
		"old":   nil,
		"next":  {{Slug: "old", Kind: "supersedes"}, {Slug: "base", Kind: "hard"}},
		"left":  {{Slug: "base", Kind: "hard"}},
		"base":  nil,
		"other": {{Slug: "old", Kind: "hard"}},
	} {
		nodes[name] = store.FeatureStatus{Slug: name, State: store.StateApplied, DependsOn: edges}
	}
	return nodes
}

func inventoryRead(t *testing.T, root, pin string, b *rr.Budget) pinnedInventory {
	t.Helper()
	repo, err := rr.OpenRepo(root)
	if err != nil {
		t.Fatal(err)
	}
	c, err := repo.NewCommittedReader(pin, b)
	if err != nil {
		t.Fatal(err)
	}
	return diagnosePinnedInventory(c, "child", "old", "next")
}

func TestPinnedInventoryDiamond(t *testing.T) {
	f := newFixture(t, "sha256")
	total := 0
	for name, st := range inventoryDiamond() {
		data, err := json.Marshal(st)
		if err != nil {
			t.Fatal(err)
		}
		f.write(featureRel(name, relStatus), string(data))
		total += len(data)
	}
	pin := f.commit("diamond")
	f.write(relConfig, "features_dependencies: false\n")
	f.write(featureRel("other", relStatus), "broken")
	head := f.commit("not the pin")
	b := rr.NewBudget()
	got := inventoryRead(t, f.root, pin, b)
	want := inventoryGraph{Hard: 5, Soft: 1, Supersedes: 1}
	if got.Pin != pin || got.Statuses != 6 || got.StatusBytes != total || !reflect.DeepEqual(got.Before, &want) || !reflect.DeepEqual(got.After, &want) || !slices.Equal(got.Closure, []string{"base", "child", "left", "next"}) || len(got.Contradicted) != 0 {
		t.Fatalf("%+v before=%+v after=%+v", got, got.Before, got.After)
	}
	var missing []string
	for _, name := range []string{"base", "child", "left", "next", "old"} {
		missing = append(missing, featureRel(name, relManifest)+": expected blob, found absent")
	}
	if !slices.Equal(got.Unknown, missing) || got.Proposed != nil || len(got.Agreements) != 0 {
		t.Fatalf("missing manifests: %+v", got)
	}
	for _, extra := range []int64{0, 1} {
		shared := rr.NewBudget()
		if err := shared.Charge(rr.MaxTotalProofBytes - b.Used() + extra); err != nil {
			t.Fatal(err)
		}
		again := inventoryRead(t, f.root, pin, shared)
		if extra == 0 {
			if !reflect.DeepEqual(got, again) || shared.Used() != rr.MaxTotalProofBytes {
				t.Fatalf("exact cap: %+v", again)
			}
		} else if again.Statuses != 5 || again.Before != nil || again.After != nil || again.Closure != nil || !strings.Contains(strings.Join(again.Unknown, " "), "limit-exceeded") {
			t.Fatalf("cumulative cap: %+v", again)
		}
	}
	if f.head() != head || f.git("status", "--porcelain") != "" {
		t.Fatal("changed workspace")
	}
}

func TestPinnedInventoryUnknown(t *testing.T) {
	f := newFixture(t, "sha1")
	for _, tc := range []struct{ path, data, reason string }{
		{"other/keep", "x", "absent"},
		{"other/status.json", `{"slug":"other","state":"active","state":"blocked"}`, "ambiguous"},
		{"other/status.json", `{"slug":"wrong","state":"active"}`, "mismatched"},
		{"other/status.json", `{"slug":"other","state":"future"}`, "Rule 6"},
		{"other/status.json", `{"slug":"other","state":"active","depends_on":[` + strings.Repeat("{},", rr.MaxCorrectionParents) + `{}]}`, "limit-exceeded"},
		{"Bad/status.json", "{}", "unsupported owner"},
	} {
		f.write(relFeatures+"/"+tc.path, tc.data)
		r := inventoryRead(t, f.root, f.commit(tc.reason), rr.NewBudget())
		if !strings.Contains(strings.Join(r.Unknown, " "), tc.reason) || r.Before != nil || r.After != nil || r.Closure != nil {
			t.Fatalf("%s: %+v", tc.reason, r)
		}
	}
	f.write(relConfig, "features_dependencies: true\nfeatures_dependencies: false\n")
	if r := inventoryRead(t, f.root, f.commit("ambiguous config"), rr.NewBudget()); !strings.Contains(strings.Join(r.Unknown, " "), relConfig) {
		t.Fatal(r)
	}
}

func TestPinnedInventoryGraphs(t *testing.T) {
	for _, tc := range []struct{ owner, target, kind, reason string }{
		{"other", "old", "supersedes", "competing healthy superseders [next other]"},
		{"other", "base", "supersedes", "base: superseded by [other]"},
		{"child", "next", "soft", "duplicate target"},
		{"next", "child", "soft", "cycle"},
		{"other", "lost", "soft", "missing target"},
		{"other", "Old", "soft", "unsupported target"},
		{"other", "left", "future", "unsupported kind"},
		{"left", "old", "hard", "hard closure still requires old"},
		{"child", "old", "hard", "expected one direct"},
	} {
		t.Run(tc.reason, func(t *testing.T) {
			nodes := inventoryDiamond()
			st := nodes[tc.owner]
			if tc.owner == "other" {
				st.DependsOn = nil
			}
			st.DependsOn = append(st.DependsOn, store.Dependency{Slug: tc.target, Kind: tc.kind})
			nodes[tc.owner] = st
			r := pinnedInventory{Child: "child", Old: "old", Successor: "next"}
			r.assessGraphs(nodes)
			if len(r.Contradicted) == 0 || nodes["child"].DependsOn[0].Slug != "old" {
				t.Fatal(r)
			}
			if tc.reason == "cycle" {
				if len(r.Before.Cycle) != 0 || len(r.After.Cycle) == 0 {
					t.Fatal(r)
				}
				return
			}
			msg := strings.Join(r.Contradicted, " ")
			if r.After != nil {
				msg += " " + strings.Join(r.After.Problems, " ")
			}
			if !strings.Contains(msg, tc.reason) {
				t.Fatal(msg)
			}
		})
	}
}

func TestPinnedInventorySatisfiedByGrammar(t *testing.T) {
	for _, width := range []int{40, 64} {
		for _, oid := range []string{strings.Repeat("A", 40), strings.Repeat("a", 64), strings.Repeat("g", 40)} {
			nodes := inventoryDiamond()
			nodes["old"] = store.FeatureStatus{Slug: "old", State: store.StateUpstreamMerged}
			nodes["other"].DependsOn[0].SatisfiedBy = oid
			r := pinnedInventory{Pin: strings.Repeat("b", width), Child: "child", Old: "old", Successor: "next"}
			r.assessGraphs(nodes)
			for phase, g := range map[string]*inventoryGraph{"before": r.Before, "after": r.After} {
				unknown := slices.Contains(r.Unknown, phase+": other -> old: satisfied_by ancestry not assessed")
				invalid := slices.Contains(g.Problems, `other -> "old": invalid satisfied_by OID`)
				if unknown != strings.HasPrefix(oid, "A") || invalid == unknown {
					t.Errorf("%s pin width %d oid %s: %+v %v", phase, width, oid, g, r.Unknown)
				}
			}
		}
	}
}

func TestPinnedInventorySubjectConflict(t *testing.T) {
	for _, state := range []store.FeatureState{store.StateApplied, store.StateBlocked} {
		nodes := inventoryDiamond()
		nodes["target"] = store.FeatureStatus{Slug: "target", State: store.StateApplied}
		for _, name := range []string{"child", "other"} {
			st := nodes[name]
			st.DependsOn = append(st.DependsOn, store.Dependency{Slug: "target", Kind: store.DependencyKindSupersedes})
			st.State = store.StateBlocked
			if name == "other" {
				st.State = state
			}
			nodes[name] = st
		}
		r := pinnedInventory{Child: "child", Old: "old", Successor: "next"}
		r.assessGraphs(nodes)
		conflict := slices.Contains(r.Contradicted, "proposed child write: child and other both supersede target")
		if conflict != (state == store.StateApplied) || len(r.Before.Problems)+len(r.After.Problems) != 0 {
			t.Errorf("outside state %s: %+v", state, r)
		}
	}
}

func TestPinnedInventorySatisfiedBy(t *testing.T) {
	nodes := inventoryDiamond()
	oid := strings.Repeat("a", 40)
	nodes["other"].DependsOn[0].SatisfiedBy = oid
	for _, state := range []store.FeatureState{store.StateBlocked, store.StateUpstreamMerged} {
		nodes["old"] = store.FeatureStatus{Slug: "old", State: state}
		r := pinnedInventory{Pin: oid, Child: "child", Old: "old", Successor: "next"}
		r.assessGraphs(nodes)
		if state == store.StateBlocked {
			for _, g := range []*inventoryGraph{r.Before, r.After} {
				if !strings.Contains(strings.Join(g.Problems, " "), "satisfied_by requires upstream_merged, found blocked") {
					t.Fatal(g)
				}
			}
		} else if len(r.Contradicted) != 0 || len(r.Unknown) != 2 || !strings.Contains(r.Unknown[0], "ancestry not assessed") {
			t.Fatal(r)
		}
	}
}

func TestPinnedInventoryLifecycle(t *testing.T) {
	nodes := inventoryDiamond()
	for name, outcome := range map[string]store.ReconcileOutcome{"next": store.ReconcileShadowAwaiting, "left": store.ReconcileBlockedRequiresHuman, "base": store.ReconcileBlocked} {
		st := nodes[name]
		st.Reconcile.Outcome = outcome
		nodes[name] = st
	}
	r := pinnedInventory{Child: "child", Old: "old", Successor: "next"}
	r.assessGraphs(nodes)
	want := []string{"old: expected sole healthy superseder next, found []", "base: state=applied reconcile=blocked", "left: state=applied reconcile=blocked-requires-human", "next: state=applied reconcile=shadow-awaiting"}
	if !slices.Equal(r.Contradicted, want) {
		t.Fatalf("%+v", r)
	}
}

func TestPinnedInventoryClosureCap(t *testing.T) {
	nodes := inventoryDiamond()
	for i := 1; i <= 12; i++ {
		slug := fmt.Sprintf("p%d", i)
		nodes[slug] = store.FeatureStatus{Slug: slug, State: store.StateActive}
		st := nodes["base"]
		st.DependsOn = append(st.DependsOn, store.Dependency{Slug: slug, Kind: "hard"})
		nodes["base"] = st
		r := pinnedInventory{Child: "child", Old: "old", Successor: "next"}
		r.assessGraphs(nodes)
		if i <= 11 && len(r.Closure) != 4+i || i == 12 && (r.Closure != nil || !strings.Contains(strings.Join(r.Unknown, " "), "limit-exceeded")) {
			t.Fatal(r)
		}
	}
}
