package workflow

// Row groups shared by their ordinary top-level tests and TestA5Windows:
// a group registers its cases through an a5Runner; the top-level test
// runs every case as a subtest, and a TestA5Windows leaf runs the group's
// shared setup in the leaf and exactly one named case in the leaf itself.

import "testing"

type a5Runner func(name string, fn func(*testing.T))

func a5RunAll(t *testing.T) a5Runner {
	return func(name string, fn func(*testing.T)) { t.Run(name, fn) }
}

// a5RowLeaf runs exactly one case of group as a terminal leaf.
func a5RowLeaf(group func(*testing.T, a5Runner), name string) func(*testing.T, a5Leaf) {
	return func(t *testing.T, _ a5Leaf) {
		ran := 0
		group(t, func(n string, fn func(*testing.T)) {
			if n == name {
				ran++
				fn(t)
			}
		})
		if ran != 1 {
			t.Fatalf("row case %q ran %d times", name, ran)
		}
	}
}

// a5RowLeaves are the D56 rows whose ordinary tests are also native
// TestA5Windows leaves: lexical, sibling, (d), collision, injected and
// real-Git rows, diagnostics, cost and clean controls.
func a5RowLeaves(add a5Register) {
	for _, g := range []struct {
		group func(*testing.T, a5Runner)
		names []string
	}{
		{a5GroupTree, []string{"A5-T78/member-alias", "A5-T78/helper-prefix-forms", "A5-T81/exact-spelling-admitted",
			"A5-T82/truly-absent-admitted", "A5-T84/non-ascii-siblings", "A5-T86/component-types", "A5-T90/listing-reads"}},
		{a5GroupWitness, []string{"A5-T87/injected-lstat", "A5-T87/real-root-observer"}},
		{a5GroupAliasPublic, []string{"A5-T78/member-alias-public", "A5-T82/truly-absent-public",
			"A5-T81/exact-spelling-public", "A5-T81/exact-spelling-equal-content",
			"A5-T79/target-alias-dependency-collision", "A5-T79/target-alias-case-fold-sibling"}},
		{a5GroupRecordScope, []string{"A5-T102/success", "A5-T102/panic"}},
		{a5GroupSiblingForms, []string{"A5-T112/composed-forms", "A5-T113/precedence", "A5-T93/glob-controls"}},
		{a5GroupLexical, []string{"A5-T83/dependency-collision", "A5-T85/platform-spellings", "A5-T89/token-precedence"}},
		{a5GroupTargetFailure, []string{"A5-T111/i-g2-refuses-before-target-v10",
			"A5-T111/ii-target-v10-fails-after-complete-admission", "A5-T111/iii-target-replay-fails-before-reset"}},
		{a5GroupNoReset, []string{"A5-T109/patch-present-recipe-absent", "A5-T109/reset-control-makes-W3"}},
		{a5GroupMemberV10, []string{"A5-T125/own-member-v10-blocks", "A5-T125/later-member-v10-blocks"}},
		{a5GroupConsumerVeto, []string{"A5-T103/fault-child-record-unavailable-vetoes-E6",
			"A5-T105/memo-entry-without-record-refuses-evidence-unavailable"}},
	} {
		for _, n := range g.names {
			add(n, a5Bind2(a5RowLeaf, g.group, n))
		}
	}
}
