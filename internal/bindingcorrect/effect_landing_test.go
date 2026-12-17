//go:build (darwin && !ios) || (linux && !android)

package bindingcorrect

import (
	"strings"
	"testing"

	rr "github.com/tesseracode/tesserapatch/internal/recipereceipt"
	"github.com/tesseracode/tesserapatch/internal/store"
)

func effectTuple(g *store.PatchGeneration) inventoryGeneration {
	return inventoryGeneration{ID: g.GenerationID, Number: g.Generation, BaseCommit: g.BaseCommit, PatchSHA256: g.PatchSHA256, RecipeSHA256: g.RecipeSHA256}
}

func effectRead(f *fixture, pin string, want inventoryGeneration, exhaust bool) effectParticipant {
	f.t.Helper()
	repo, err := rr.OpenRepo(f.root)
	if err != nil {
		f.t.Fatal(err)
	}
	b := rr.NewBudget()
	c, err := repo.NewCommittedReader(pin, b)
	if err != nil {
		f.t.Fatal(err)
	}
	if exhaust {
		if err := b.Charge(rr.MaxTotalProofBytes - b.Used()); err != nil {
			f.t.Fatal(err)
		}
	}
	return replayEffectParticipant(c, "next", want)
}

func TestEffectLandingCreation(t *testing.T) {
	f := newFixture(t, "sha256")
	land := f.land(spec{slug: "next", recipe: true})
	r := effectRead(f, land.commit, effectTuple(f.latest("next")), false)
	l := r.Historical
	if l == nil || len(l.Product) != 1 || l.Product[0].Before != (rr.EffectState{}) ||
		l.Product[0].After.OID != f.git("rev-parse", land.commit+":"+land.src) {
		t.Fatalf("creation: %+v %+v", r, l)
	}
}

func TestEffectLandingHistorical(t *testing.T) {
	f := newFixture(t, "sha1")
	f.land(spec{slug: "old", recipe: true})
	f.land(spec{slug: "other", recipe: true})
	f.land(spec{slug: "next", recipe: true})
	deps := []store.Dependency{{Slug: "old", Kind: "supersedes"}, {Slug: "other", Kind: "hard"}}
	land := f.land(spec{slug: "next", recipe: true, deps: deps})
	want := effectTuple(f.latest("next"))
	f.setStatus("next", store.StateApplied, nil)
	f.latest("next").Dependencies = []store.GenerationDependency{}
	f.saveManifest("next")
	f.write(featureRel("next", relRecipe), "later")
	pin := f.commit("candidate metadata drift")
	f.commit(land.trailers.message("next"))
	before := treeState(t, f.dir)
	r := effectRead(f, pin, want, false)
	assertSameTree(t, before, treeState(t, f.dir))
	l := r.Historical
	if l == nil || l.Step.Commit != land.commit || l.Step.Parent != land.base || len(l.Later) != 1 || l.Later[0].Commit != pin ||
		len(l.Product) != 1 || l.Product[0].Before.OID == "" || l.Product[0].After.Mode != "100644" ||
		len(l.Declarations) != 2 || len(l.Generation.Recorded) != 2 || l.Generation.Number != 2 || l.Generation.ObservedRecipe != want.RecipeSHA256 {
		t.Fatalf("historical record: %+v %+v", r, l)
	}
}

func TestEffectLandingRefusals(t *testing.T) {
	for _, tc := range []struct {
		name, reason string
		unknown      bool
	}{
		{"forged", "stale parent tuple", false}, {"missing", "missing or inconsistent row", false},
		{"extra", "product paths", false}, {"metadata", "unexpected excluded path", false},
		{"duplicate", "duplicate native landing", false}, {"recipe", "recipe postimage", false},
		{"patch", "patch identity", false}, {"mode", "patch identity", false},
		{"later", "expected blob", true}, {"budget", string(rr.CodeLimitExceeded), true},
		{"attribution", "malformed native landing", true}, {"generation", "fixed tuple", false},
		{"mixed", "SHA-256 mismatch", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newFixture(t, "sha1")
			f.land(spec{slug: "old", recipe: true})
			s := spec{slug: "next", recipe: true, deps: []store.Dependency{{Slug: "old", Kind: "supersedes"}}}
			switch tc.name {
			case "forged":
				s.rows = []store.GenerationDependency{{Slug: "old", Kind: "supersedes", ParentGeneration: 1, ParentPatchSHA256: shaHex("fake"), ParentRecipeSHA256: f.latest("old").RecipeSHA256}}
			case "missing":
				s.rows = []store.GenerationDependency{}
			case "recipe":
				s.recipeRaw = recipeJSON("next", writeOp(srcPath("next"), "wrong\n", ""))
			case "patch":
				s.landedContent = "wrong\n"
			case "attribution":
				s.trailers = func(lt *landingTrailers) {
					lt.extra = "\nCo-authored-by: Copilot <223556219+Copilot@users.noreply.github.com>\n"
				}
			}
			land := f.land(s)
			want := effectTuple(f.latest("next"))
			switch tc.name {
			case "extra":
				f.write("unrelated", "extra")
			case "metadata":
				f.write(featureRel("next", "notes.txt"), "extra")
			case "duplicate":
				f.commit(land.trailers.message("next"))
			case "mode":
				f.git("update-index", "--chmod=+x", land.src)
			case "mixed":
				f.write(featureRel("next", relPatch), "bad")
				f.remove(featureRel("next", relRecipe))
			case "later":
				f.remove(featureRel("next", relRecipe))
			case "generation":
				want.Number++
			}
			switch tc.name {
			case "extra", "metadata", "mode", "later", "mixed":
				if tc.name != "mode" {
					f.git("add", "-A")
				}
				f.git("commit", "--amend", "--no-edit", "-q")
				if tc.name == "later" {
					f.write(featureRel("next", relRecipe), land.recipe)
					f.commit("backfill")
				}
			}
			r := effectRead(f, f.head(), want, tc.name == "budget")
			findings := r.Contradicted
			if tc.unknown {
				findings = r.Unknown
			}
			if r.Historical != nil || !strings.Contains(strings.Join(findings, " "), tc.reason) || tc.name == "mixed" && len(r.Unknown) == 0 {
				t.Fatalf("expected %q: %+v", tc.reason, r)
			}
		})
	}
}
