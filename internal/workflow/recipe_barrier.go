package workflow

import (
	"github.com/tesseracode/tesserapatch/internal/recipereceipt"
	"github.com/tesseracode/tesserapatch/internal/store"
)

// checkRecipeBarrier is the library consumer-boundary half of the ADR-013
// A7.3 workspace barrier: a direct caller that bypasses CLI dispatch
// still refuses, before any side effect, while any #19 recipe
// transaction lane is pending or unrecognized. It only reads lane
// membership; it is not exclusion and never cleans anything up.
func checkRecipeBarrier(s *store.Store) error {
	if s == nil {
		return nil
	}
	return recipereceipt.CheckPendingRecipeLanes(s.Root)
}
