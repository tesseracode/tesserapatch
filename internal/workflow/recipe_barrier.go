package workflow

import (
	"github.com/tesseracode/tesserapatch/internal/recipereceipt"
	"github.com/tesseracode/tesserapatch/internal/store"
)

// checkRecipeBarrier is the workflow library-boundary half of the ADR-013
// A7.3 workspace barrier, which A7.4 checks at CLI dispatch and at
// library transaction/consumer boundaries. A direct caller that bypasses
// CLI dispatch still refuses, before any side effect, while any #19
// recipe transaction lane is pending or unrecognized. Every exported
// workflow entry that takes a store or repository root and can write
// checks it first; the store's own writers and feature listings check
// recipereceipt.CheckPendingRecipeLanes directly, so nested calls refuse
// again harmlessly. Generation evidence loaders and preflight also
// check the barrier: the guard cannot prove held-root OpenFile flags
// are read-only. Ordinary getters remain ungated.
// TestRecipeBarrierLibraryBoundaryGuard pins that classification.
//
// It only reads lane membership: it is not exclusion and never cleans
// anything up. A future #19 writer or recovery command that must run
// while its own lane is pending cannot use these entries; it has to
// carry its admission explicitly rather than skip the check.
func checkRecipeBarrier(s *store.Store) error {
	if s == nil {
		return nil
	}
	return recipereceipt.CheckPendingRecipeLanes(s.Root)
}
