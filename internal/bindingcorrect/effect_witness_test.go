//go:build (darwin && !ios) || (linux && !android)

package bindingcorrect

import (
	"fmt"
	"strings"
	"testing"

	rr "github.com/tesseracode/tesserapatch/internal/recipereceipt"
	"github.com/tesseracode/tesserapatch/internal/store"
)

func witnessRoot(f *fixture, slug string) effectRoot {
	return effectRoot{slug, effectTuple(f.latest(slug))}
}

func witnessRead(f *fixture, pin string, charge int64, roots ...effectRoot) (effectWitnesses, int64) {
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
	if err := b.Charge(charge); err != nil {
		f.t.Fatal(err)
	}
	r := proveEffectWitnesses(c, roots...)
	return r, b.Used()
}

func TestEffectWitnessMalformedParent(t *testing.T) {
	f := newFixture(t, "sha1")
	parent := f.land(spec{slug: "parent", recipe: true})
	child := f.land(spec{slug: "child", recipe: true, deps: hard("parent")})
	tree := f.git("rev-parse", child.commit+"^{tree}")
	for _, sep := range []string{" ", ":: ", "\t= :\t"} {
		msg := strings.Replace(parent.trailers.message("parent"), "Feature: parent", "Feature"+sep+"parent", 1)
		pin := f.git("commit-tree", tree, "-p", child.commit, "-m", msg+"\nnotes\n")
		r, _ := witnessRead(f, pin, 0, witnessRoot(f, "child"))
		if len(r.Historical) != 0 || r.relation(effectKey{"child", 1}, effectKey{"parent", 1}, "hard") ||
			!strings.Contains(strings.Join(r.Unknown, " "), "malformed native landing") {
			t.Errorf("separator %q: %+v", sep, r)
		}
	}
}

func TestEffectWitnessDiamond(t *testing.T) {
	f := newFixture(t, "sha256")
	f.land(spec{slug: "base", recipe: true})
	f.land(spec{slug: "left", recipe: true, deps: hard("base")})
	f.land(spec{slug: "right", recipe: true, deps: hard("base")})
	f.land(spec{slug: "child", recipe: true, deps: hard("left", "right")})
	f.land(spec{slug: "next", recipe: true, deps: []store.Dependency{{Slug: "child", Kind: "supersedes"}, {Slug: "right", Kind: "soft"}}})
	f.land(spec{slug: "last", recipe: true, deps: hard("next")})
	f.land(spec{slug: "base", recipe: true})
	f.setStatus("child", store.StateApplied, hard("next"))
	pin := f.commit("proposed replacement only")
	roots := []effectRoot{witnessRoot(f, "last"), witnessRoot(f, "base")}
	before := treeState(t, f.dir)
	r, used := witnessRead(f, pin, 0, roots...)
	assertSameTree(t, before, treeState(t, f.dir))
	old, current := effectKey{"base", 1}, effectKey{"base", 2}
	child, next, last, right := effectKey{"child", 1}, effectKey{"next", 1}, effectKey{"last", 1}, effectKey{"right", 1}
	if len(r.Historical) != 7 || !r.relation(child, old, "hard") || r.relation(child, current, "hard") ||
		!r.relation(next, child, "supersedes") || r.relation(next, old, "supersedes") ||
		r.relation(last, child, "supersedes") || r.relation(last, child, "hard") ||
		!r.relation(next, right, "soft") || r.relation(next, right, "hard") || r.relation(next, old, "hard") ||
		r.relation(child, next, "hard") || earlierEffectLanding(r.Historical[current], r.Historical[child]) {
		t.Fatalf("relations: %+v", r)
	}
	again, n := witnessRead(f, pin, rr.MaxTotalProofBytes-used, append(roots, witnessRoot(f, "child"))...)
	if len(again.Historical) != 7 || n != rr.MaxTotalProofBytes {
		t.Fatalf("memoization: %+v %d", again, n)
	}
	short, _ := witnessRead(f, pin, rr.MaxTotalProofBytes-used+1, roots...)
	if short.Historical != nil || !strings.Contains(strings.Join(short.Unknown, " "), string(rr.CodeLimitExceeded)) {
		t.Fatalf("budget: %+v", short)
	}
}

func TestEffectWitnessOriginal(t *testing.T) {
	for _, tc := range []struct{ name, reason string }{
		{"missing", "missing or inconsistent row"}, {"stale", "stale parent tuple"}, {"later", "expected blob"},
		{"no-native", "exact native landing absent"}, {"late-native", "parent differs from base"},
		{"diamond", "conflicting historical identity"}, {"rows", "conflicting historical identity"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newFixture(t, "sha1")
			f.land(spec{slug: "base", recipe: true})
			s := spec{slug: "parent", recipe: true, deps: hard("base")}
			switch tc.name {
			case "missing":
				s.rows = []store.GenerationDependency{}
			case "stale":
				g := effectTuple(f.latest("base"))
				row := g.direct("base", "hard")
				row.ParentPatchSHA256 = shaHex("wrong")
				s.rows = []store.GenerationDependency{row}
			case "later", "no-native", "late-native":
				s.noTrailers = true
			}
			p := f.land(s)
			switch tc.name {
			case "missing", "stale":
				g := effectTuple(f.latest("base"))
				f.latest("parent").Dependencies = []store.GenerationDependency{g.direct("base", "hard")}
				f.saveManifest("parent")
				f.commit("repair only after landing")
			case "later":
				f.remove(featureRel("parent", relRecipe))
				f.git("add", "-u")
				bad := f.git("commit-tree", f.git("write-tree"), "-p", p.base, "-m", p.trailers.message("parent"))
				f.git("update-ref", "HEAD", bad, p.commit)
				f.write(featureRel("parent", relRecipe), p.recipe)
				f.commit("restore recipe")
			case "diamond", "rows":
				f.land(spec{slug: "left", recipe: true, deps: hard("parent")})
				g := f.latest("parent")
				if tc.name == "rows" {
					g.Dependencies = []store.GenerationDependency{}
				} else {
					g.Upper = store.GenerationUpper{Kind: "commit", Commit: p.base}
					g.GenerationID = store.ComputeGenerationID("parent", g.Generation, g.PatchSHA256, g.RecipeSHA256, g.BaseCommit, g.Upper, g.Capture)
				}
				f.saveManifest("parent")
				f.commit("rewrite parent snapshot")
			}
			f.land(spec{slug: "next", recipe: true, deps: hard("parent")})
			if tc.name == "late-native" {
				f.commit(p.trailers.message("parent"))
			}
			root := witnessRoot(f, "next")
			if p := effectRead(f, f.head(), root.Generation, false); p.Historical == nil {
				t.Fatalf("owner control: %+v", p)
			}
			roots := []effectRoot{root}
			if tc.name == "diamond" || tc.name == "rows" {
				roots = append([]effectRoot{witnessRoot(f, "left")}, roots...)
			}
			r, _ := witnessRead(f, f.head(), 0, roots...)
			if r.Historical != nil || !strings.Contains(strings.Join(append(r.Unknown, r.Contradicted...), " "), tc.reason) {
				t.Fatalf("refusal: %+v", r)
			}
		})
	}
}

func TestEffectWitnessCycle(t *testing.T) {
	f := newFixture(t, "sha1")
	f.land(spec{slug: "first", recipe: true, noTrailers: true})
	f.land(spec{slug: "second", recipe: true, deps: hard("first")})
	// Reuse generation one, so second's snapshot points back to the
	// active key, not an independently provable older generation.
	delete(f.gens, "first")
	f.land(spec{slug: "first", recipe: true, deps: hard("second"), content: "replacement\n"})
	r, _ := witnessRead(f, f.head(), 0, witnessRoot(f, "first"))
	if r.Historical != nil || !strings.Contains(strings.Join(r.Contradicted, " "), "historical cycle") {
		t.Fatalf("cycle: %+v", r)
	}
}

func TestEffectWitnessLimit(t *testing.T) {
	f := newFixture(t, "sha1")
	var roots []effectRoot
	for i := range 16 {
		slug := fmt.Sprintf("node-%d", i)
		var deps []store.Dependency
		if i == 1 {
			deps = hard("node-0")
		}
		f.land(spec{slug: slug, recipe: true, deps: deps})
		if i != 0 {
			roots = append(roots, witnessRoot(f, slug))
		}
	}
	f.land(spec{slug: "node-0", recipe: true})
	r, _ := witnessRead(f, f.head(), 0, roots...)
	if len(r.Historical) != 16 {
		t.Fatalf("at cap: %+v", r)
	}
	r, _ = witnessRead(f, f.head(), 0, append(roots, witnessRoot(f, "node-0"))...)
	if r.Historical != nil || !strings.Contains(strings.Join(r.Unknown, " "), "more than 16") {
		t.Fatalf("overflow: %+v", r)
	}
}

func TestEffectWitnessTransitions(t *testing.T) {
	f := newFixture(t, "sha1")
	f.land(spec{slug: "base", recipe: true})
	f.land(spec{slug: "child", recipe: true, deps: hard("base")})
	root := witnessRoot(f, "child")
	pin, tree := f.head(), f.git("write-tree")
	for range rr.MaxEffectTransitions - 1 {
		pin = f.git("commit-tree", tree, "-p", pin, "-m", "empty")
	}
	r, _ := witnessRead(f, pin, 0, root)
	if len(r.Historical) != 2 {
		t.Fatalf("at cap: %+v", r)
	}
	pin = f.git("commit-tree", tree, "-p", pin, "-m", "overflow")
	r, _ = witnessRead(f, pin, 0, root)
	if r.Historical != nil || !strings.Contains(strings.Join(r.Unknown, " "), "256 effect transitions") {
		t.Fatalf("earliest witness: %+v", r)
	}
}
