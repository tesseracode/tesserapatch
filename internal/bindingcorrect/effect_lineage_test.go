//go:build (darwin && !ios) || (linux && !android)

package bindingcorrect

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	rr "github.com/tesseracode/tesserapatch/internal/recipereceipt"
	"github.com/tesseracode/tesserapatch/internal/store"
)

func lineageReader(f *fixture, pin string, b *rr.Budget) *rr.CommittedReader {
	f.t.Helper()
	repo, err := rr.OpenRepo(f.root)
	if err != nil {
		f.t.Fatal(err)
	}
	c, err := repo.NewCommittedReader(pin, b)
	if err != nil {
		f.t.Fatal(err)
	}
	return c
}

// Unlike fixture.land, write to arbitrary shared paths.
func sharedLanding(f *fixture, slug string, deps []store.Dependency, paths ...string) string {
	f.t.Helper()
	base := f.head()
	var ops []string
	for _, path := range paths {
		gate := ""
		if old, exists := f.readMaybe(path); exists {
			gate = gateOf(old)
		}
		f.write(path, slug+"\n")
		ops = append(ops, writeOp(path, slug+"\n", gate))
	}
	f.git(append([]string{"add", "--"}, paths...)...)
	patch := f.gitIn(nil, "diff", "--cached", "--binary", "--full-index")
	id := strings.Fields(string(f.gitIn(patch, "patch-id", "--stable")))[0]
	recipe := recipeJSON(slug, ops...)
	rows := []store.GenerationDependency{}
	for _, d := range deps {
		g := effectTuple(f.latest(d.Slug))
		rows = append(rows, g.direct(d.Slug, d.Kind))
	}
	g := f.generation(slug, 1, shaHex(string(patch)), id, shaHex(recipe), base, paths[0], rows)
	g.TouchedPaths, g.Capture.Pathspecs = paths, paths
	g.GenerationID = store.ComputeGenerationID(slug, 1, g.PatchSHA256, g.RecipeSHA256, base, g.Upper, g.Capture)
	f.gens[slug] = []store.PatchGeneration{g}
	f.write(featureRel(slug, relPatch), string(patch))
	f.write(featureRel(slug, relRecipe), recipe)
	f.saveManifest(slug)
	f.setStatus(slug, store.StateApplied, deps)
	lt := landingTrailers{feature: slug, patch: g.PatchSHA256, recipe: g.RecipeSHA256, base: base}
	return f.commit(lt.message(slug))
}

func TestEffectLineageDirectory(t *testing.T) {
	f := newFixture(t, "sha1")
	f.write("keep/only", "initial")
	f.commit("seed")
	recipe := recipeJSON("alpha", `{"type":"ensure-directory","path":"keep"}`, writeOp(srcPath("alpha"), "alpha 1\n", ""))
	a := f.land(spec{slug: "alpha", recipeRaw: recipe})
	b := f.land(spec{slug: "beta", recipe: true})
	sharedLanding(f, "gamma", hard("alpha", "beta"), a.src, b.src)
	roots := []effectRoot{witnessRoot(f, "beta"), witnessRoot(f, "alpha")}
	f.write("keep/only", "edited")
	edit := f.commit("child edit")
	f.remove("keep/only")
	loss := f.commit("directory disappears")
	f.write("keep/only", "edited")
	restore := f.commit("directory restored")
	f.remove("keep")
	f.write("keep", "file")
	replaced := f.commit("directory replaced by file")
	for _, pin := range []string{edit, loss, restore, replaced} {
		r := proveEffectLineage(lineageReader(f, pin, rr.NewBudget()), roots...)
		if pin == edit {
			if len(r.Historical) != 3 || len(r.Paths) != 2 || !slices.Equal(r.Directories["keep"], []effectKey{{"alpha", 1}}) {
				t.Fatalf("child edit: %+v", r)
			}
		} else if r.Historical != nil || r.Paths != nil || r.Directories != nil || !strings.Contains(strings.Join(r.Contradicted, " "), "keep") {
			t.Errorf("lost directory at %s: %+v", pin, r)
		}
	}
}

func TestEffectLineageExpansion(t *testing.T) {
	f := newFixture(t, "sha256")
	old := f.land(spec{slug: "old", recipe: true})
	a := f.land(spec{slug: "alpha", recipe: true})
	f.land(spec{slug: "bridge", recipe: true, deps: hard("alpha", "old")})
	sharedLanding(f, "beta", hard("bridge"), a.src, srcPath("extra"))
	sharedLanding(f, "gamma", hard("beta"), a.src)
	pin := sharedLanding(f, "delta", []store.Dependency{{Slug: "beta", Kind: "supersedes"}}, srcPath("extra"))
	f.write(a.src, "live only")
	root := witnessRoot(f, "alpha")
	b := rr.NewBudget()
	before := treeState(t, f.dir)
	r := proveEffectLineage(lineageReader(f, pin, b), root)
	assertSameTree(t, before, treeState(t, f.dir))
	if len(r.Historical) != 6 || len(r.Paths) != 4 {
		t.Fatalf("expansion: %+v", r)
	}
	for path, writers := range map[string][]effectKey{
		a.src:             {{"alpha", 1}, {"beta", 1}, {"gamma", 1}},
		srcPath("extra"):  {{"beta", 1}, {"delta", 1}},
		old.src:           {{"old", 1}},
		srcPath("bridge"): {{"bridge", 1}},
	} {
		p := r.Paths[path]
		if !slices.Equal(p.Writers, writers) || p.State.Mode != "100644" || p.State.OID != f.git("rev-parse", pin+":"+path) {
			t.Errorf("%s: %+v", path, p)
		}
	}
	short := rr.NewBudget()
	if err := short.Charge(rr.MaxTotalProofBytes - b.Used() + 1); err != nil {
		t.Fatal(err)
	}
	r = proveEffectLineage(lineageReader(f, pin, short), root)
	if r.Paths != nil || r.Historical != nil || !strings.Contains(strings.Join(r.Unknown, " "), string(rr.CodeLimitExceeded)) {
		t.Fatalf("budget: %+v", r)
	}
}

func TestEffectLineageRefusals(t *testing.T) {
	for _, tc := range []struct{ name, reason string }{
		{"restore", "unexplained touch"}, {"recreate", "unexplained touch"},
		{"last", "unbound owner {beta 1}"}, {"first", "unbound owner {alpha 1}"},
		{"soft", "unbound owner {alpha 1}"}, {"unrelated", "unbound owner {alpha 1}"},
		{"extra", "product paths differ"}, {"earlier", "unexplained touch"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newFixture(t, "sha1")
			if tc.name == "earlier" {
				old := f.land(spec{slug: "old", recipe: true})
				f.write(old.src, "outside edit")
				f.commit("before root")
			}
			a := f.land(spec{slug: "alpha", recipe: true})
			switch tc.name {
			case "restore", "recreate":
				if tc.name == "restore" {
					f.write(a.src, "unrelated")
				} else {
					f.remove(a.src)
				}
				f.commit("outside edit")
				f.write(a.src, a.content)
				f.commit("restore")
			case "last":
				sharedLanding(f, "beta", hard("alpha"), a.src)
				sharedLanding(f, "gamma", hard("alpha"), a.src)
				f.setStatus("gamma", store.StateApplied, hard("alpha", "beta"))
				f.commit("proposed edge")
			case "first":
				sharedLanding(f, "beta", []store.Dependency{{Slug: "alpha", Kind: "supersedes"}}, a.src)
				sharedLanding(f, "gamma", hard("beta"), a.src)
			case "soft":
				sharedLanding(f, "beta", []store.Dependency{{Slug: "alpha", Kind: "soft"}}, a.src)
			case "unrelated":
				sharedLanding(f, "beta", nil, a.src)
			case "extra":
				f.write(srcPath("hidden"), "not in patch")
				sharedLanding(f, "beta", hard("alpha"), a.src)
			case "earlier":
				sharedLanding(f, "beta", hard("alpha", "old"), a.src)
			}
			r := proveEffectLineage(lineageReader(f, f.head(), rr.NewBudget()), witnessRoot(f, "alpha"))
			if r.Paths != nil || r.Historical != nil || !strings.Contains(strings.Join(r.Contradicted, " "), tc.reason) {
				t.Fatalf("refusal: %+v", r)
			}
		})
	}
}

func TestEffectLineageEndpoints(t *testing.T) {
	f := newFixture(t, "sha1")
	a := f.land(spec{slug: "alpha", recipe: true})
	pin := f.commit("unchanged")
	c := lineageReader(f, pin, rr.NewBudget())
	r := proveEffectLineage(c, witnessRoot(f, "alpha"))
	state := rr.EffectState{Mode: "100644", OID: f.git("rev-parse", pin+":"+a.src)}
	if r.Paths[a.src].State != state {
		t.Fatalf("unchanged: %+v", r)
	}
	absent := srcPath("missing")
	r.checkEndpoints(c, map[string]effectPath{absent: {}})
	if len(r.Contradicted)+len(r.Unknown) != 0 {
		t.Fatalf("absence: %+v", r)
	}
	for _, bad := range []map[string]effectPath{
		{a.src: {}}, {absent: {State: state}},
		{a.src: {State: rr.EffectState{Mode: "100755", OID: state.OID}}},
		{a.src: {State: rr.EffectState{Mode: state.Mode, OID: pin}}},
	} {
		w := effectWitnesses{}
		w.checkEndpoints(c, bad)
		if len(w.Contradicted) != 1 {
			t.Errorf("accepted %+v: %+v", bad, w)
		}
	}
}

func TestEffectLineageTransitions(t *testing.T) {
	f := newFixture(t, "sha1")
	f.land(spec{slug: "old", recipe: true})
	a := f.land(spec{slug: "alpha", recipe: true})
	root := witnessRoot(f, "alpha")
	pin := sharedLanding(f, "beta", hard("alpha", "old"), a.src)
	tree := f.git("write-tree")
	for range rr.MaxEffectTransitions - 2 {
		pin = f.git("commit-tree", tree, "-p", pin, "-m", "empty")
	}
	r := proveEffectLineage(lineageReader(f, pin, rr.NewBudget()), root)
	if len(r.Historical) != 3 || len(r.Paths) != 2 {
		t.Fatalf("at transition cap: %+v", r)
	}
	pin = f.git("commit-tree", tree, "-p", pin, "-m", "overflow")
	r = proveEffectLineage(lineageReader(f, pin, rr.NewBudget()), root)
	if r.Paths != nil || r.Historical != nil || !strings.Contains(strings.Join(r.Unknown, " "), "256 effect transitions") {
		t.Fatalf("expanded history overflow: %+v", r)
	}
}

func TestEffectLineageLimits(t *testing.T) {
	f := newFixture(t, "sha1")
	a := f.land(spec{slug: "alpha", recipe: true})
	root := witnessRoot(f, "alpha")
	prev := "alpha"
	for i := 1; i < maxEffectWitnesses; i++ {
		next := fmt.Sprintf("node-%d", i)
		sharedLanding(f, next, hard(prev), a.src)
		prev = next
	}
	r := proveEffectLineage(lineageReader(f, f.head(), rr.NewBudget()), root)
	if len(r.Paths[a.src].Writers) != 16 {
		t.Fatalf("at limit: %+v", r)
	}
	pin := sharedLanding(f, "overflow", hard(prev), a.src)
	r = proveEffectLineage(lineageReader(f, pin, rr.NewBudget()), root)
	if r.Paths != nil || r.Historical != nil || !strings.Contains(strings.Join(r.Unknown, " "), "more than 16") {
		t.Fatalf("overflow: %+v", r)
	}
}
