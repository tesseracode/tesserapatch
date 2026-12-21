//go:build (darwin && !ios) || (linux && !android)

package bindingcorrect

import (
	"reflect"
	"strings"
	"testing"

	rr "github.com/tesseracode/tesserapatch/internal/recipereceipt"
	"github.com/tesseracode/tesserapatch/internal/store"
)

func TestSupersessionDiagnostic(t *testing.T) {
	for _, kind := range []string{"hard", "soft", "supersedes"} {
		t.Run(kind, func(t *testing.T) {
			f := newFixture(t, "sha1")
			f.land(spec{slug: "alpha", recipe: true})
			f.remove(featureRel("alpha", relManifest))
			f.commit("predecessor is reference only")
			f.land(spec{slug: "next", recipe: true, deps: []store.Dependency{{Slug: "alpha", Kind: kind}}})
			landing := f.head()
			f.saveManifest("alpha")
			q := exchangeRequest(f.commit("restore later"))
			q.Plan.Original.Slug = "next"
			key := landing + ":next:alpha"
			before := treeState(t, f.root)
			raw := wire(t, q)
			probe := func(keys ...string) EffectPlanDiagnostic {
				d, err := DiagnoseEffectPlan(f.root, raw, rr.MaxFileBytes, 64<<20, keys...)
				if err != nil || len(d.Unknown) == 0 {
					t.Fatal(d, err)
				}
				return d
			}
			strict := probe()
			if !strings.Contains(strings.Join(strict.Unknown, " "), "prerequisite at "+landing) {
				t.Fatal(strict)
			}
			d := probe(key)
			if kind != "supersedes" {
				if len(d.UnverifiedSupersedes) != 0 || len(d.UnmatchedSelectors) != 1 || d.CheckCount != 0 || !strings.Contains(strings.Join(d.Unknown, " "), "prerequisite at "+landing) {
					t.Fatal(d)
				}
				return
			}
			if d.CheckCount != 2 || len(d.UnverifiedSupersedes) != 1 || d.UnverifiedSupersedes[0].Recorded.ParentGeneration != 1 || len(d.Unknown) != 1 || len(d.Contradicted) != 0 || len(d.UnmatchedSelectors) != 0 {
				t.Fatalf("probe: %+v", d)
			}
			if wrong := probe(q.Pin + ":next:alpha"); len(wrong.UnverifiedSupersedes) != 0 || len(wrong.UnmatchedSelectors) != 1 || wrong.CheckCount != 0 {
				t.Fatal(wrong)
			}
			for _, bad := range [][]string{{key, key}, {"*"}, {"", key}, {landing + ":next:next"}, make([]string, 65)} {
				if _, err := DiagnoseEffectPlan(f.root, raw, rr.MaxFileBytes, 64<<20, bad...); err == nil {
					t.Fatal(bad)
				}
			}
			if !reflect.DeepEqual(strict, probe()) || !reflect.DeepEqual(before, treeState(t, f.root)) {
				t.Fatal("diagnostic changed strict behavior or repository")
			}
		})
	}
}

func TestSupersessionDiagnosticManifestKinds(t *testing.T) {
	for _, mode := range []string{"zero", "present", "invalid", "missing-object"} {
		t.Run(mode, func(t *testing.T) {
			f := newFixture(t, "sha1")
			f.land(spec{slug: "alpha", recipe: true})
			path := featureRel("alpha", relManifest)
			switch mode {
			case "zero":
				delete(f.gens, "alpha")
				f.remove(path)
			case "invalid":
				f.write(path, "{}")
			}
			f.commit("seed")
			f.land(spec{slug: "next", recipe: true, deps: []store.Dependency{{Slug: "alpha", Kind: "supersedes"}}})
			q := exchangeRequest(f.head())
			q.Plan.Original.Slug = "next"
			if mode == "missing-object" {
				f.remove(looseObject(f.git("rev-parse", q.Pin+":"+path)))
			}
			d, err := DiagnoseEffectPlan(f.root, wire(t, q), rr.MaxFileBytes, 64<<20, q.Pin+":next:alpha")
			if err != nil || len(d.Unknown) == 0 {
				t.Fatal(d, err)
			}
			if mode == "zero" {
				if len(d.UnverifiedSupersedes) != 1 || d.UnverifiedSupersedes[0].Recorded.ParentGeneration != 0 || d.CheckCount != 2 {
					t.Fatal(d)
				}
			} else if len(d.UnverifiedSupersedes) != 0 || len(d.UnmatchedSelectors) != 1 || mode != "present" && d.CheckCount != 0 {
				t.Fatal(d)
			}
		})
	}
}

func TestSupersessionGapCannotAuthorize(t *testing.T) {
	old, next := effectKey{"alpha", 1}, effectKey{"next", 1}
	l := &effectLanding{unverified: map[string]bool{"alpha": true}}
	l.Generation.Recorded = []store.GenerationDependency{{Slug: "alpha", Kind: "supersedes", ParentGeneration: 1}}
	w := effectWitnesses{Historical: map[effectKey]*effectLanding{old: {}, next: l}}
	if w.relation(next, old, "supersedes") {
		t.Fatal("unverified row granted displacement authority")
	}
	delete(l.unverified, "alpha")
	if !w.relation(next, old, "supersedes") {
		t.Fatal("verified relation lost")
	}
}
