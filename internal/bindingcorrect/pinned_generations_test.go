//go:build (darwin && !ios) || (linux && !android)

package bindingcorrect

import (
	"encoding/json"
	"reflect"
	"slices"
	"strings"
	"testing"

	rr "github.com/tesseracode/tesserapatch/internal/recipereceipt"
	"github.com/tesseracode/tesserapatch/internal/store"
)

func diamondRow(name, kind string) store.GenerationDependency {
	return store.GenerationDependency{Slug: name, Kind: kind, ParentGeneration: 1,
		ParentPatchSHA256: shaHex(name + " patch"), ParentRecipeSHA256: shaHex(name + " recipe")}
}

func TestPinnedGenerationsDiamond(t *testing.T) {
	f := newFixture(t, "sha256")
	base := f.head()
	nodes := inventoryDiamond()
	old := nodes["old"]
	old.DependsOn = []store.Dependency{{Slug: "base", Kind: "hard"}}
	nodes["old"] = old
	for name, st := range nodes {
		data, err := json.Marshal(st)
		if err != nil {
			t.Fatal(err)
		}
		f.write(featureRel(name, relStatus), string(data))
		if name == "other" {
			continue
		}
		rows := []store.GenerationDependency{}
		for _, d := range st.DependsOn {
			rows = append(rows, diamondRow(d.Slug, d.Kind))
		}
		if name == "old" {
			rows[0].ParentRecipeSHA256 = shaHex("historical")
		}
		f.write(featureRel(name, relPatch), name+" patch")
		f.write(featureRel(name, relRecipe), name+" recipe")
		f.gens[name] = []store.PatchGeneration{f.generation(name, 1, shaHex(name+" patch"), shaHex(name), shaHex(name+" recipe"), base, "src", rows)}
		f.saveManifest(name)
	}
	pin := f.commit("generation diamond")
	f.latest("next").Dependencies[1].ParentGeneration++
	f.saveManifest("next")
	stale := f.commit("second incoming edge is stale")
	f.latest("next").Dependencies[1].ParentGeneration--
	f.saveManifest("next")
	f.write(featureRel("next", relRecipe), strings.Repeat("x", rr.MaxRecipeBytes+1))
	f.write(featureRel("left", relPatch), "changed")
	f.git("rm", "-q", featureRel("base", relRecipe))
	bad := f.commit("artifact failures")
	f.write(featureRel("next", relManifest), "broken")
	head := f.commit("different head")
	b := rr.NewBudget()
	r := inventoryRead(t, f.root, pin, b)
	want := []inventoryAgreement{
		{"child", diamondRow("old", "hard")}, {"child", diamondRow("left", "hard")},
		{"left", diamondRow("base", "hard")}, {"next", diamondRow("old", "supersedes")}, {"next", diamondRow("base", "hard")},
	}
	if len(r.Generations) != 5 || len(r.Contradicted)+len(r.Unknown) != 0 || !slices.Equal(r.Agreements, want) ||
		r.Proposed == nil || *r.Proposed != diamondRow("next", "hard") || !slices.Equal(r.Generations["old"].Recorded, f.latest("old").Dependencies) {
		t.Fatalf("%+v", r)
	}
	for name, g := range r.Generations {
		if g.ObservedPatch != shaHex(name+" patch") || g.ObservedRecipe != shaHex(name+" recipe") || g.ID != f.latest(name).GenerationID || g.Manifest.Length == 0 || g.Entry.Length == 0 {
			t.Errorf("%s: %+v", name, g)
		}
	}
	for _, extra := range []int64{0, 1} {
		shared := rr.NewBudget()
		if err := shared.Charge(rr.MaxTotalProofBytes - b.Used() + extra); err != nil {
			t.Fatal(err)
		}
		got := inventoryRead(t, f.root, pin, shared)
		if extra == 0 {
			if !reflect.DeepEqual(r, got) || shared.Used() != rr.MaxTotalProofBytes {
				t.Fatal(got)
			}
		} else if len(got.Unknown) != 1 || !strings.Contains(got.Unknown[0], "limit-exceeded") || got.Generations["old"].ObservedRecipe != "" || !slices.Equal(got.Agreements, want) {
			t.Fatal(got)
		}
	}
	second := inventoryRead(t, f.root, stale, rr.NewBudget())
	if !slices.Equal(second.Agreements, want[:4]) || !slices.Equal(second.Contradicted, []string{"next -> base (hard): stale parent tuple"}) {
		t.Fatal(second)
	}
	got := inventoryRead(t, f.root, bad, rr.NewBudget())
	if !slices.Equal(got.Agreements, want) || got.Proposed == nil || *got.Proposed != *r.Proposed ||
		len(got.Unknown) != 2 || !strings.Contains(got.Unknown[0], "absent") || !strings.Contains(got.Unknown[1], "limit-exceeded") ||
		got.Generations["next"].ObservedRecipe != "" || got.Generations["base"].ObservedRecipe != "" ||
		!slices.Equal(got.Contradicted, []string{featureRel("left", relPatch) + ": SHA-256 mismatch"}) {
		t.Fatal(got)
	}
	if f.head() != head || f.git("status", "--porcelain") != "" {
		t.Fatal("changed workspace")
	}
}

func TestPinnedGenerationsDuplicateDeclarations(t *testing.T) {
	row := diamondRow("base", "hard")
	for _, kinds := range [][2]string{{"hard", "hard"}, {"soft", "hard"}, {"hard", "soft"}, {"supersedes", "hard"}, {"hard", "supersedes"}} {
		for _, rows := range [][]store.GenerationDependency{{row}, {row, row}} {
			r := pinnedInventory{Generations: map[string]*inventoryGeneration{
				"base": {Number: row.ParentGeneration, PatchSHA256: row.ParentPatchSHA256, RecipeSHA256: row.ParentRecipeSHA256},
			}}
			r.compareRows("left", []store.Dependency{{Slug: "base", Kind: kinds[0]}, {Slug: "base", Kind: kinds[1]}}, rows)
			r.compareRows("next", []store.Dependency{{Slug: "base", Kind: "hard"}}, []store.GenerationDependency{row})
			if !slices.Equal(r.Contradicted, []string{"left -> base: ambiguous declarations"}) ||
				!slices.Equal(r.Agreements, []inventoryAgreement{{"next", row}}) || len(r.Unknown) != 0 {
				t.Errorf("%v with %d rows: %v, agreements %d", kinds, len(rows), r.Contradicted, len(r.Agreements))
			}
		}
	}
}

func TestPinnedGenerationsRows(t *testing.T) {
	nodes := inventoryDiamond()
	for _, tc := range []struct{ owner, target, kind string }{
		{"child", "old", "hard"}, {"next", "old", "supersedes"}, {"next", "base", "hard"}, {"left", "base", "hard"},
	} {
		row := diamondRow(tc.target, tc.kind)
		for _, reason := range []string{"absent", "duplicate", "wrong row kind", "generation", "patch", "recipe", "satisfied_by", "satisfied_patch_id", "extra"} {
			r := pinnedInventory{Old: "old", Successor: "next", Generations: map[string]*inventoryGeneration{}}
			var rows []store.GenerationDependency
			for _, d := range nodes[tc.owner].DependsOn {
				x := diamondRow(d.Slug, d.Kind)
				r.Generations[d.Slug] = &inventoryGeneration{Number: 1, PatchSHA256: x.ParentPatchSHA256, RecipeSHA256: x.ParentRecipeSHA256}
				if d.Slug == tc.target {
					switch reason {
					case "absent":
						continue
					case "duplicate":
						rows = append(rows, x)
					case "wrong row kind":
						x.Kind = "soft"
					case "generation":
						x.ParentGeneration++
					case "patch":
						x.ParentPatchSHA256 = shaHex("stale")
					case "recipe":
						x.ParentRecipeSHA256 = shaHex("stale")
					case "satisfied_by":
						x.SatisfiedBy = strings.Repeat("a", 40)
					case "satisfied_patch_id":
						x.SatisfiedPatchID = strings.Repeat("b", 40)
					case "extra":
						rows = append(rows, diamondRow("extra", "hard"))
					}
				}
				rows = append(rows, x)
			}
			r.compareRows(tc.owner, nodes[tc.owner].DependsOn, rows)
			want := reason
			problems := r.Contradicted
			switch reason {
			case "generation", "patch", "recipe":
				want = "stale parent tuple"
			case "satisfied_by", "satisfied_patch_id":
				want = "substitution unsupported"
				problems = r.Unknown
			case "extra":
				want = "unexpected hard row"
			}
			if len(problems) != 1 || !strings.Contains(problems[0], want) || slices.Contains(r.Agreements, inventoryAgreement{tc.owner, row}) != (reason == "extra") {
				t.Errorf("%v %s: %+v", tc, reason, r)
			}
		}
	}
}

func TestPinnedGenerationsManifest(t *testing.T) {
	f := newFixture(t, "sha1")
	base := f.head()
	first := f.generation("next", 1, shaHex("first"), base, shaHex("recipe"), base, "src", []store.GenerationDependency{})
	last := f.generation("next", 2, shaHex("last"), base, shaHex("recipe"), base, "src", []store.GenerationDependency{})
	for _, reason := range []string{"valid", "owner", "duplicate", "selection", "id", "digest", "path", "rows", "kind"} {
		m := store.PatchGenerationsManifest{Version: 1, Feature: "next", CurrentGeneration: 2, Generations: []store.PatchGeneration{first, last}}
		g := &m.Generations[1]
		switch reason {
		case "owner":
			m.Feature = "other"
		case "selection":
			m.CurrentGeneration = 1
		case "id":
			g.GenerationID = "pg_000000000000"
		case "digest":
			g.PatchSHA256 = "bad"
			g.GenerationID = store.ComputeGenerationID("next", 2, g.PatchSHA256, g.RecipeSHA256, base, g.Upper, g.Capture)
		case "path":
			g.CanonicalPatch = "../patch"
		case "rows":
			g.Dependencies = make([]store.GenerationDependency, rr.MaxCorrectionParents+1)
		case "kind":
			g.Dependencies = []store.GenerationDependency{diamondRow("old", "future")}
		}
		data, err := json.Marshal(m)
		if err != nil {
			t.Fatal(err)
		}
		if reason == "duplicate" {
			data = append([]byte(`{"feature":"next",`), data[1:]...)
		}
		r := pinnedInventory{Pin: base, Generations: map[string]*inventoryGeneration{}}
		r.recordGeneration(&rr.CommittedReader{}, "next", data)
		got := r.Generations["next"]
		if reason == "valid" {
			if got == nil || got.ID != last.GenerationID || got.Number != 2 {
				t.Fatal(r)
			}
		} else if got != nil || len(r.Contradicted)+len(r.Unknown) != 1 || (reason == "id") != (len(r.Contradicted) == 1) {
			t.Errorf("%s: %+v", reason, r)
		}
	}
}
