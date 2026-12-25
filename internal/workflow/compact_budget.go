package workflow

import (
	"fmt"

	"github.com/tesseracode/tesserapatch/internal/patchobs"
	"github.com/tesseracode/tesserapatch/internal/recipereceipt"
)

func chargeCompactInputs(b *recipereceipt.Budget, src CompactRevisionSource, candidate []byte) error {
	// A historical recipe is read only as evidence, never as an executable
	// candidate. Its diagnostic allowance does not change the recipe limit.
	for _, item := range []struct {
		name  string
		data  []byte
		limit int
	}{
		{"candidate", candidate, recipereceipt.MaxRecipeBytes},
		{"historical recipe", src.Original, recipereceipt.MaxEffectFileBytes},
		{"patch", src.Patch, recipereceipt.MaxFileBytes},
		{"manifest", src.Manifest, recipereceipt.MaxFileBytes},
		{"status", src.Status, recipereceipt.MaxFileBytes},
		{"event", src.Event, recipereceipt.MaxSidecarBytes},
		{"coverage", src.Coverage, recipereceipt.MaxSidecarBytes},
	} {
		if len(item.data) == 0 || len(item.data) > item.limit {
			return fmt.Errorf("compact revision: %s must be 1..%d bytes", item.name, item.limit)
		}
		if err := b.Charge(int64(len(item.data))); err != nil {
			return err
		}
	}
	return nil
}

// Bound one ordered replay before simulation. Charge each operation for
// the largest possible intermediate image, including all positive growth.
func checkCompactWork(obs patchobs.Observation, raw []byte) error {
	r, err := decodeCoverageRecipe(raw)
	if err != nil {
		return err
	}
	if len(r.Operations) > recipereceipt.MaxOperations {
		return fmt.Errorf("compact revision: operation limit exceeded")
	}
	// Only assigned operations replay. Let coverage report surplus operations
	// with the fresh assessment digest, even when other groups are valid.
	groups, _, err := coverageAssignments(obs, r)
	if err != nil {
		return err
	}
	remaining := int64(4 * recipereceipt.MaxTotalProofBytes)
	for i, group := range groups {
		image := obs.Effects[i].Bytes
		peak := int64(len(image.Preimage))
		for _, idx := range group {
			op := r.Operations[idx-1]
			peak += int64(max(0, len(op.Replace)-len(op.Search)))
		}
		remaining -= max(peak, int64(len(image.Postimage))) * int64(len(group))
		if remaining < 0 {
			return fmt.Errorf("compact revision: replay work limit exceeded")
		}
	}
	return nil
}
