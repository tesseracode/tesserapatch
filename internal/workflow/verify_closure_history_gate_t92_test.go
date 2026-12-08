package workflow

// A5-T92 / A5-T120 executed mutation rows (ADR-013 Amendment 5 D48,
// D56): each leaf removes one check through the test-only a3TestMutation
// seam and evaluates the named row's own vector and assertion. The row's
// assertion must hold unmutated and fail mutated. Go's testing package
// cannot expect a sub-test failure in-process, so the leaf re-evaluates
// the row's predicate instead of re-running the row's test function.

import (
	"os"
	"strings"
	"testing"

	"github.com/tesseracode/tesserapatch/internal/gitutil"
)

type a5Mutation struct {
	row, name string
	// holds reports whether the named row's assertion holds.
	holds func(t *testing.T) bool
}

func a5MutSib(c string, names ...string) (string, string) {
	var l []gitutil.TreeEntry
	for _, n := range names {
		l = append(l, gitutil.TreeEntry{Mode: "100644", Type: "blob", Name: n})
	}
	return a3SiblingCheck(c, l)
}

func a5MutLex(p, tok, sub string) func(*testing.T) bool {
	return func(*testing.T) bool {
		ref := a3LexicalCheck([]a3PathTuple{{slug: "m", kind: "recipe-op", path: p, ops: []string{"write-file"}}})
		return ref != nil && ref.token == tok && strings.Contains(ref.detail, sub)
	}
}

func a5MutSibWant(sub, hit, c string, names ...string) func(*testing.T) bool {
	return func(*testing.T) bool {
		s, h := a5MutSib(c, names...)
		return s == sub && h == hit
	}
}

func a5MutPhase(phase, role, class, got, want string) func(*testing.T) bool {
	return func(*testing.T) bool {
		tp := a3PathTuple{slug: "m", kind: "recipe-op", path: "src/fresh.go", ops: []string{"write-file"}}
		exp := map[string]a3TreeExpect{"src": {class: "dir"}, "src/fresh.go": {class: class}}
		ph := &a3PhaseRecord{name: phase, complete: true, obs: map[string]string{"src": "dir", "src/fresh.go": got}}
		ref := a3Interpret(ph, exp, []a3PathTuple{tp}, role)
		return ref != nil && strings.Contains(ref.detail, want+": m recipe-op \"src/fresh.go\" in "+role+"@"+phase)
	}
}

func a5MutTree(tp a3PathTuple, tail string) func(*testing.T) bool {
	return func(t *testing.T) bool {
		r := newA5Tree(t)
		tree := r.mk(
			[3]string{"100644", "plain.txt", "blob:p\n"},
			[3]string{"120000", "link", "blob:target"},
			[3]string{"040000", "dir", r.mk([3]string{"100644", "f", "blob:f\n"})},
		)
		ref := r.ctx().a3TreeCheck("shadow-base", tree, []a3PathTuple{tp}, map[string]a3TreeExpect{})
		return ref != nil && strings.HasSuffix(ref.detail, tail)
	}
}

func a5T92Mutations() []a5Mutation {
	rec := func(p, op string) a3PathTuple {
		return a3PathTuple{slug: "m", kind: "recipe-op", path: p, ops: []string{op}}
	}
	return []a5Mutation{
		{"A5-T78", "a-separator-prefix", a5MutSibWant("case-fold-sibling", "stream.go:payload", "stream.go", "stream.go", "stream.go:payload")},
		{"A5-T78", "a-case-fold-sibling", a5MutSibWant("case-fold-sibling", "new.go", "New.go", "new.go")},
		{"A5-T84", "b-unicode-sibling", a5MutSibWant("unicode-sibling", "ne\u200Cw.go", "new.go", "new.go", "ne\u200Cw.go")},
		{"A5-T85", "c-separator", a5MutLex(`a\b`, a3TokPathAliasHazard, "platform-spelling")},
		{"A5-T85", "c-trailing-dot-space", a5MutLex("a.", a3TokPathAliasHazard, "platform-spelling")},
		{"A5-T85", "c-tilde-digit", a5MutLex("x~1", a3TokPathAliasHazard, "platform-spelling")},
		{"A5-T85", "c-dos-device", a5MutLex("CON", a3TokPathAliasHazard, "platform-spelling")},
		{"A5-T85", "c-dot-git", a5MutLex(".git", a3TokPathAliasHazard, "platform-spelling")},
		{"A5-T86", "d-non-final-non-tree", a5MutTree(rec("plain.txt/x", "write-file"), `component "plain.txt" has mode 100644`)},
		{"A5-T86", "d-final-link-or-gitlink", a5MutTree(rec("link", "replace-in-file"), `component "link" has mode 120000`)},
		{"A5-T86", "d-type-fit", a5MutTree(rec("dir", "write-file"), `component "dir" does not fit write-file`)},
		{"A5-T83", "e-dependency-collision", func(*testing.T) bool {
			ref := a3LexicalCheck([]a3PathTuple{rec("src/Util.go", "write-file"), rec("src/util.go", "write-file")})
			return ref != nil && strings.Contains(ref.detail, "dependency-collision")
		}},
		{"A5-T87", "no-W1", a5T92RuntimeWitness("W1", 1)},
		{"A5-T87", "no-W2", a5T92RuntimeWitness("W2", 2)},
		{"A5-T89", "per-path-precedence", a5MutLex(":aux\xff", a3TokNonASCIIPath, `":aux\377"`)},
		// The E6 re-check: an A3 parent cannot consume an ordinary
		// child's pass that carries no execution record (A5-T103's vector;
		// T91 names the same consumer gate).
		{"A5-T103", "e6-recheck", func(t *testing.T) bool {
			fx := a5OwnOrdinary(t)
			ctx := a5Shared(t, fx)
			m := a5FaultRecord(ctx, "dclient", "W1", "src/fresh.go", "file")
			r := a5RunReport(t, ctx, fx, "client")
			if m.hits != 1 {
				t.Fatal("mutation control did not reach W1")
			}
			a := r.OverlapAssessment
			return r.ExitCode != 0 && a != nil && a.Class == OverlapInvalidOrMissingEvidence &&
				strings.Contains(a.Detail, "descendant dclient cannot be used as an explanation (E6: its own same-run verify passed, but historical closure (ADR-013 Amendment 5) cannot rely on it")
		}},
		// Deviation 2 is redundant with Deviation 3's prefix forms: only
		// the combined suffix/prefix removal changes T84's outcome.
		{"A5-T84", "combined-suffix-prefix", func(*testing.T) bool {
			s, hit := a5MutSib("new.go", "new.go", "ne\u200Cw.go.\u200B")
			return s == "unicode-sibling" && hit == "ne\u200Cw.go.\u200B"
		}},
	}
}

func a5T120Mutations() []a5Mutation {
	return []a5Mutation{
		{"A5-T97", "following-links", func(t *testing.T) bool {
			p := &a5ProbeLink{}
			_, _ = a3RootLstat(p, "link")
			return p.lstat == 1 && p.stat == 0
		}},
		{"A5-T106", "publish-on-snapshot-error", func(t *testing.T) bool { return a5NativeErrorCase(t, "snapshot", 2) }},
		{"A5-T110", "publish-on-reset-error", func(t *testing.T) bool { return a5NativeErrorCase(t, "reset", 2) }},
		{"A5-T104", "one-direction-consumer", func(t *testing.T) bool { return a5ConsumerMutationCase(t, "one-direction-consumer") }},
		{"A5-T105", "boolean-oid-stand-in", func(t *testing.T) bool { return a5ConsumerMutationCase(t, "boolean-oid-stand-in") }},
		{"A5-T108", "no-W3", a5MutPhase("W3", "closure-baseline", "absent", "dir", "execution-present")},
		{"A5-T97", "absence-only-observation", a5MutPhase("W1", "shadow-base", "file", "dir", "execution-type")},
		{"A5-T101", "no-root-identity", func(*testing.T) bool {
			want := a3Tuple{vol: 1, id: [16]byte{1}}
			got := a3RootObs{kind: a3ObsDir, tuple: a3Tuple{vol: 1, id: [16]byte{2}}}
			return a3CheckOpenedRoot(want, got) == a3ObsWrongType && a3CheckOpenedRoot(want, a3RootObs{kind: a3ObsDir, tuple: want}) == a3ObsDir
		}},
		{"A5-T112", "non-ascii-run-prefix", a5MutSibWant("case-fold-sibling", "KEY\u00A0x", "key", "key", "KEY\u00A0x")},
		{"A5-T113", "listing-order-precedence", a5MutSibWant("case-fold-sibling", "Foo", "foo", "foo", "FO\u200BO", "Foo")},
		// A5-T98's lexical veto makes no W observation; reading the
		// envelope's dependency prefixes first turns it red.
		{"A5-T98", "prefix-before-lexical", func(t *testing.T) bool {
			mk := func(t *testing.T) (*a5Fixture, string) {
				fx := newA5Fixture(t)
				fx.upgrade()
				fx.feature("client", "provider")
				fx.fLanding = fx.a5LandOps("client", []RecipeOperation{{PreimageHash: a5Empty(), Type: "write-file", Path: "src/a./x", Content: "veto\n"}}, a5Client, a5Body("CLIENT"))
				return fx, "client"
			}
			r, m, st, rels := a5T98Run(t, mk, nil)
			quiet := m.openN == 0 && m.handleN == 0 && m.deps == 0 && len(rels) == 0
			veto := len(st.allocs) > 0 && st.allocs[0].w1 != nil && strings.Join(st.allocs[0].w1.trace, ",") == "lexical-veto"
			refused := r.ExitCode != 0 && strings.Contains(checkByID(t, r, CheckRecipeReplayClean).Remediation, "platform-spelling")
			return quiet && veto && refused
		}},
	}
}

func a5RunMutation(t *testing.T, m a5Mutation) {
	if a3TestMutation != "" {
		t.Fatalf("mutation seam not empty at start: %q", a3TestMutation)
	}
	if !m.holds(t) {
		t.Fatalf("%s: row assertion fails unmutated", m.row)
	}
	a3TestMutation = m.name
	defer func() { a3TestMutation = "" }()
	if m.holds(t) {
		t.Fatalf("mutation %s leaves %s green", m.name, m.row)
	}
	t.Logf("mutation %s turns %s red", m.name, m.row)
}

func a5T92Leaves(add a5Register) {
	for _, set := range []struct {
		row  string
		muts []a5Mutation
	}{{"A5-T92", a5T92Mutations()}, {"A5-T120", a5T120Mutations()}} {
		for _, m := range set.muts {
			add(set.row+"/mutation/"+m.name, a5Bind3(a5MutationCase, set.row, m.row, m.name))
		}
	}
	// Removing Deviation 3's prefix alone is redundant for T84's
	// suffix vector: admission is unchanged (no false claim).
	add("A5-T92/redundant-single-rule-control", a5Fixed(a5T92Redundant))
	// The seam is test-only: production code declares and reads it and
	// never assigns it.
	add("A5-T92/seam-never-set-in-product", a5Fixed(a5T92Seam))
}

func a5MutationCase(family, row, name string) a5Callback {
	return func(t *testing.T, _ a5Leaf) {
		var ms []a5Mutation
		switch family {
		case "A5-T92":
			ms = a5T92Mutations()
		case "A5-T120":
			ms = a5T120Mutations()
		}
		for _, m := range ms {
			if m.row == row && m.name == name {
				a5RunMutation(t, m)
				return
			}
		}
		t.Fatalf("no mutation %s/%s/%s", family, row, name)
	}
}

func a5T92Redundant(t *testing.T, _ a5Leaf) {
	defer func() { a3TestMutation = "" }()
	const entry = "ne\u200Cw.go.\u200B"
	for _, name := range []string{"", "non-ascii-run-prefix"} {
		a3TestMutation = name
		if s, hit := a5MutSib("new.go", "new.go", entry); s != "unicode-sibling" || hit != entry {
			t.Fatalf("mutation %q: %q/%q for T84's suffix vector", name, s, hit)
		}
	}
	// Isolate U16-11's original strip before exact skeleton matching.
	// Capture forms *before* disabling suffix tolerance in that matcher;
	// otherwise the combined seam would also remove the very prefix
	// whose independent effect A5-E22 measures.
	for _, prefixes := range []bool{true, false} {
		a3TestMutation = ""
		if !prefixes {
			a3TestMutation = "non-ascii-run-prefix"
		}
		forms := a3VisibleForms(entry)
		a3TestMutation = "combined-suffix-prefix"
		matched := false
		for _, form := range forms {
			if a3SkeletonMatch(strings.TrimRight(form, ". "), "new.go") {
				matched = true
			}
		}
		if matched != prefixes {
			t.Fatalf("U16-11 strip: prefixes=%t forms=%q matched=%t", prefixes, forms, matched)
		}
	}
}

func a5T92RuntimeWitness(phase string, open int) func(*testing.T) bool {
	return func(t *testing.T) bool {
		hits := 0
		r, _, _, _ := a5T98Run(t, a5OneExplained, func(m *a5ScriptMeta) {
			m.onDepClass = func(rel, class string) string {
				if rel == "product" && m.openN == open {
					hits++
					return "inconclusive"
				}
				return class
			}
		})
		if hits != 1 {
			t.Fatalf("fault at %s did not reach exactly one actual observation: %d", phase, hits)
		}
		rem := checkByID(t, r, CheckRecipeReplayClean).Remediation
		return r.ExitCode == 2 && r.FailedAt == FailedAtParentLandingDrift && strings.Contains(rem, "execution-inconclusive:") && strings.Contains(rem, "@"+phase+`; prefix "product"`)
	}
}

func a5T92Seam(t *testing.T, _ a5Leaf) {
	ents, err := os.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range ents {
		n := e.Name()
		if !strings.HasSuffix(n, ".go") || strings.HasSuffix(n, "_test.go") {
			continue
		}
		b, err := os.ReadFile(n)
		if err != nil {
			t.Fatal(err)
		}
		src := strings.ReplaceAll(string(b), "\r\n", "\n")
		for _, line := range strings.Split(src, "\n") {
			if strings.HasPrefix(strings.TrimSpace(line), "//") {
				continue
			}
			if strings.Contains(line, "a3TestMutation") && line != "var a3TestMutation string" && line != "func a3Mut(name string) bool { return a3TestMutation == name }" {
				t.Fatalf("%s: unexpected seam use %q", n, line)
			}
		}
	}

}
