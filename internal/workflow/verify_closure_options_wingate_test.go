package workflow

import "testing"

// ADR-013 Amendment 6 (D65 CI, supervisor choice A6R1-2): the A6 rows
// whose behavior is Windows-relevant run natively as required
// TestA5Windows leaves. Each leaf runs exactly one case of its ordinary
// group, so the leaf and the ordinary test cannot drift apart. Rows that
// need the POSIX Git-count shim (A6-T40's library guard) are not leaves;
// A6-T40's no-persistence arm needs no shim and is one.
func a6WindowsLeaves(add a5Register) {
	for _, g := range []struct {
		group func(*testing.T, a5Runner)
		names []string
	}{
		{a6GroupLimits, []string{"A6-T4/walk-limit-1025-passes", "A6-T4/walk-limit-1024-refuses-with-suffix",
			"A6-T4/default-and-ungiven-no-suffix", "A6-T5/walk-limit-lowered-to-1",
			"A6-T6/three-path-member-at-2-and-3", "A6-T6/513-path-member-default-and-513",
			"A6-T7/touching-33-at-33-and-32", "A6-T8/513-path-x-default-and-513", "A6-T8/three-path-x-at-2",
			"A6-T45/argument-overflow-is-query-failed"}},
		{a6GroupMisc, []string{"A6-T2/explicit-defaults", "A6-T3/false-alone", "A6-T40/no-persistence"}},
		{a6GroupStart, []string{"A6-T15/start-at-L1-passes", "A6-T15/default-run-start-not-clean"}},
		{a6GroupUpstream, []string{"A6-T25/consistent-confirmed-upstreamed", "A6-T25/consistent-legacy-empty-verdict",
			"A6-T25/applied-x-has-no-state", "A6-T41/head-moves-withdraws-upstream-merged"}},
	} {
		for _, n := range g.names {
			add(n, a5Bind2(a5RowLeaf, g.group, n))
		}
	}
	a6ComparatorLeaves(add)
}
