package workflow

import (
	"fmt"

	"github.com/tesseracode/tesserapatch/internal/recipereceipt"
)

// CompactTargetMatch binds only covered regular postimages to a Git snapshot.
// It says nothing about target metadata, ancestry or execution eligibility.
type CompactTargetMatch struct {
	Target, Tree, ImageCoverageSHA256 string
	Effects                           int
}

// CompareCompactTarget requires independently selected source, target and
// digests. Rebuild on every use; a matching snapshot need not be current.
func CompareCompactTarget(root, source, feature, base, target string, candidate []byte, pin CompactRevisionPin, expectedProof, expectedImages string) (CompactTargetMatch, error) {
	var zero CompactTargetMatch
	budget, err := recipereceipt.NewEffectBudget(recipereceipt.MaxEffectFileBytes)
	if err != nil {
		return zero, err
	}
	return compareCompactTarget(root, source, feature, base, target, candidate, pin, expectedProof, expectedImages, budget)
}

func compareCompactTarget(root, source, feature, base, target string, candidate []byte, pin CompactRevisionPin, expectedProof, expectedImages string, budget *recipereceipt.Budget) (CompactTargetMatch, error) {
	var zero CompactTargetMatch
	images, err := buildCompactImages(root, source, feature, base, candidate, pin, expectedProof, budget)
	if err != nil {
		return zero, err
	}
	if images.ImageCoverageSHA256 != expectedImages {
		return zero, fmt.Errorf("compact target: image selection mismatch")
	}
	repo, err := recipereceipt.OpenRepo(root)
	if err != nil {
		return zero, err
	}
	if err := repo.CheckHistory(); err != nil {
		return zero, err
	}
	reader, err := repo.NewCommittedReader(target, budget)
	if err != nil {
		return zero, err
	}
	for _, row := range images.Rows {
		entry, err := reader.Lookup(row.Path, recipereceipt.MaxFileBytes, true)
		if err != nil {
			return zero, fmt.Errorf("compact target: %q: %w", row.Path, err)
		}
		if entry.Kind != recipereceipt.EntryBlob || entry.Mode != recipereceipt.CommittedModeRegular || entry.Mode != row.NewMode || CoverageSHA256(entry.Data) != row.PostimageSHA256 {
			return zero, fmt.Errorf("compact target: postimage mismatch for %q", row.Path)
		}
	}
	return CompactTargetMatch{Target: target, Tree: reader.EffectTree(), ImageCoverageSHA256: expectedImages, Effects: len(images.Rows)}, nil
}
