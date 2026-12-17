package bindingcorrect

import (
	"slices"
	"testing"

	rr "github.com/tesseracode/tesserapatch/internal/recipereceipt"
	"github.com/tesseracode/tesserapatch/internal/store"
)

func TestEffectIdentity(t *testing.T) {
	k := effectKey{"alpha", 1}
	a := &effectLanding{Directories: []string{"keep"}, Step: rr.EffectTransition{Commit: "landing"}}
	l := effectLineage{effectWitnesses{Pin: "pin", Historical: map[effectKey]*effectLanding{k: a}},
		map[string]effectPath{"file": {Writers: []effectKey{k}}}, map[string][]effectKey{"keep": {k}}}
	want := structuralIdentity(l, "tree")
	if want == (rr.Digest{}) || want != structuralIdentity(l, "tree") || want == structuralIdentity(l, "other") {
		t.Fatal("unstable or tree-independent identity")
	}
	for _, change := range []func(){
		func() { delete(l.Directories, "keep") },
		func() { l.Paths["file"] = effectPath{} },
		func() { a.Generation.Entry = rr.DigestOf([]byte("new")) },
		func() { a.Step.Commit = "different" },
		func() { l.Pin = "different" },
	} {
		change()
		got := structuralIdentity(l, "tree")
		if got == want {
			t.Fatal("unbound structural field")
		}
		want = got
	}
	l.Directories = nil
	if structuralIdentity(l, "tree") != (rr.Digest{}) {
		t.Fatal("partial lineage")
	}

	graph := map[string][]store.Dependency{"child": {{Slug: "old", Kind: "hard"}, {Slug: "other", Kind: "soft"}}}
	d := graphIdentity(graph)
	slices.Reverse(graph["child"])
	if graphIdentity(graph) != d {
		t.Fatal("edge order leaked")
	}
	graph["child"][0].Kind = "hard"
	if graphIdentity(graph) == d {
		t.Fatal("edge kind not bound")
	}
}
