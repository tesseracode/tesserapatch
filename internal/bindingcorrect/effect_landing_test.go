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
	scan := effectScan{reader: c}
	return scan.replayEffectParticipant("next", want)
}

func TestEffectLandingNativeBlock(t *testing.T) {
	f := newFixture(t, "sha1")
	land := f.land(spec{slug: "next", recipe: true})
	want := effectTuple(f.latest("next"))
	msg := land.trailers.message("next")
	equals := strings.Replace(msg, "Tpatch-Feature: next", "Tpatch-Feature=next", 1)
	folded := strings.Replace(msg, "Tpatch-Feature: next", "Tpatch-Feature:\n next", 1)
	tree := f.git("rev-parse", land.commit+"^{tree}")
	for _, tc := range []struct {
		name, message, parent string
		valid                 bool
	}{
		{"conflict", "Tpatch-Feature: other\n\n" + msg, land.base, false},
		{"prose", msg + "not a trailer\n", land.base, false},
		{"competitor", msg + "not a trailer\n", land.commit, false},
		{"folded", folded, land.commit, false},
		{"folded-prose", folded + "\nnotes\n", land.commit, false},
		{"equals-credit", equals + "\nCo-authored-by: Example <author@example.org>\n", land.commit, false},
		{"equals-prose", equals + "\nnotes\n", land.commit, false},
		{"two-blocks", equals + "\n" + msg, land.base, false},
		{"different-slug", strings.Replace(equals, "=next", "=next-item", 1) + "\nnotes\n", land.commit, true},
		{"example", "example\n\nTpatch-Feature=next\n\nnotes\n", land.commit, true},
		{"native", msg + "Co-authored-by: Copilot <223556219+Copilot@users.noreply.github.com>\n", land.base, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			pin := f.git("commit-tree", tree, "-p", tc.parent, "-m", tc.message)
			r := effectRead(f, pin, want, false)
			if (r.Historical != nil) != tc.valid || !tc.valid && !strings.Contains(strings.Join(r.Unknown, " "), "malformed native landing") {
				t.Fatalf("native block: %+v", r)
			}
		})
	}
}

func TestEffectLandingUpper(t *testing.T) {
	f := newFixture(t, "sha256")
	land := f.land(spec{slug: "next", recipe: true})
	g := f.latest("next")
	for _, tc := range []struct{ name, oid string }{
		{"tree", f.git("rev-parse", land.base+"^{tree}")},
		{"missing", strings.Repeat("e", 64)},
		{"commit", land.base},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g.Upper = store.GenerationUpper{Kind: "commit", Commit: tc.oid}
			g.GenerationID = store.ComputeGenerationID("next", g.Generation, g.PatchSHA256, g.RecipeSHA256, g.BaseCommit, g.Upper, g.Capture)
			f.saveManifest("next")
			f.git("add", featureRel("next", relManifest))
			pin := f.git("commit-tree", f.git("write-tree"), "-p", land.base, "-m", land.trailers.message("next"))
			r := effectRead(f, pin, effectTuple(g), false)
			findings := r.Contradicted
			if tc.name == "missing" {
				findings = r.Unknown
			}
			if (r.Historical != nil) != (tc.name == "commit") || r.Historical == nil && !strings.Contains(strings.Join(findings, " "), "upper.commit") {
				t.Fatalf("upper: %+v", r)
			}
		})
	}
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
