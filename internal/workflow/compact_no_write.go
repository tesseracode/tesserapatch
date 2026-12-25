package workflow

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/tesseracode/tesserapatch/internal/patchobs"
	"github.com/tesseracode/tesserapatch/internal/recipereceipt"
)

// CompactNoWriteProof covers only the reconstructed postimages. Its
// CoverageSHA256 identifies the unmodified v1 assessment, not a new receipt.
type CompactNoWriteProof struct {
	SourceCommit                   string `json:",omitempty"`
	Assessment                     CompactRevisionDiagnostic
	Pin                            CompactRevisionPin
	ReplacementPaths, Replacements int
	ProofSHA256                    string
}

// ProveCompactNoWrite recognizes exact images without invoking the executor.
// A missing search would be an execution error, not a successful repeat.
func ProveCompactNoWrite(src CompactRevisionSource, candidate []byte, pin CompactRevisionPin) (CompactNoWriteProof, error) {
	return proveCompactNoWrite(src, candidate, pin, "", nil)
}

func proveCompactNoWrite(src CompactRevisionSource, candidate []byte, pin CompactRevisionPin, commit string, acquired *recipereceipt.Budget) (CompactNoWriteProof, error) {
	return proveCompactImages(src, candidate, pin, commit, acquired, nil)
}

func proveCompactImages(src CompactRevisionSource, candidate []byte, pin CompactRevisionPin, commit string, acquired *recipereceipt.Budget, rows *[]CompactImageRow) (CompactNoWriteProof, error) {
	proof := CompactNoWriteProof{Pin: pin, SourceCommit: commit}
	result, err := assessCompactRevision(src, candidate, pin, &proof, acquired, rows)
	if err != nil {
		return CompactNoWriteProof{}, err
	}
	if proof.Replacements == 0 {
		return CompactNoWriteProof{}, fmt.Errorf("compact revision: no ordered replacements to prove")
	}
	proof.Assessment = result
	raw, err := json.Marshal(proof)
	if err != nil {
		return CompactNoWriteProof{}, err
	}
	proof.ProofSHA256 = CoverageSHA256(append([]byte("compact-exact-postimage/v1\x00"), raw...))
	return proof, nil
}

func proveCompactGroups(obs patchobs.Observation, recipe ApplyRecipe, fresh RecipeCoverage, refusal *CompactCoverageRefusal, proof *CompactNoWriteProof) error {
	if len(fresh.Effects) != len(obs.Effects) {
		return refusal
	}
	seen := make([]bool, len(recipe.Operations))
	for i, row := range fresh.Effects {
		entry := obs.Effects[i]
		indexes := row.OperationIndexes
		if len(indexes) == 0 || row.Path != entry.Effect.Path {
			return refusal
		}
		for j, index := range indexes {
			if index < 1 || index > len(seen) || seen[index-1] || (j > 0 && index <= indexes[j-1]) || recipe.Operations[index-1].Path != row.Path {
				return refusal
			}
			seen[index-1] = true
		}
		if len(indexes) == 1 {
			exact, present := simulateCoverageOperation(entry, recipe.Operations[indexes[0]-1], true)
			if exact && present && row.Disposition == "represented" {
				continue
			}
		}
		if len(row.ReasonCodes) != 1 || row.ReasonCodes[0] != "operation-not-reclassifiable" ||
			!entry.Effect.PreimagePresent || !entry.Effect.PostimagePresent {
			return refusal
		}
		if err := proveOrderedGroup(string(entry.Bytes.Preimage), string(entry.Bytes.Postimage), recipe, indexes); err != nil {
			return fmt.Errorf("compact revision: %s: %v: %w", row.Path, err, refusal)
		}
		proof.ReplacementPaths++
		proof.Replacements += len(indexes)
	}
	for _, assigned := range seen {
		if !assigned {
			return refusal
		}
	}
	if proof.ReplacementPaths == 0 || proof.ReplacementPaths != refusal.UnclassifiablePaths || proof.Replacements != refusal.UnclassifiableOperations {
		return refusal
	}
	return nil
}

func proveOrderedGroup(pre, post string, recipe ApplyRecipe, indexes []int) error {
	if len(indexes) == 0 || pre == post {
		return fmt.Errorf("no distinct transition")
	}
	// Check every operation against the same final image, not its prefix.
	// Count overlapping matches, which strings.Count would miss.
	for _, index := range indexes {
		op := recipe.Operations[index-1]
		at := strings.Index(post, op.Replace)
		if op.Type != "replace-in-file" || op.PreimageHash != nil || op.CreatedBy != "" ||
			op.Search == "" || op.Replace == "" || strings.Contains(post, op.Search) ||
			at < 0 || strings.Contains(post[at+1:], op.Replace) {
			return fmt.Errorf("operation %d: ambiguous final state", index)
		}
	}
	got, err := replayReplacements(pre, recipe, indexes)
	if err != nil || got != post {
		return fmt.Errorf("forward image mismatch")
	}
	text := post
	for i := len(indexes) - 1; i >= 0; i-- {
		forward := recipe.Operations[indexes[i]-1]
		op := RecipeOperation{Type: forward.Type, Path: forward.Path, Search: forward.Replace, Replace: forward.Search}
		at := strings.Index(text, op.Search)
		if at < 0 || strings.Contains(text[at+1:], op.Search) {
			return fmt.Errorf("operation %d: ambiguous inverse", indexes[i])
		}
		text, _, err = replaceRecipeText(text, op, recipePrefixMaxBytes)
		if err != nil {
			return err
		}
	}
	if text != pre {
		return fmt.Errorf("inverse image mismatch")
	}
	return nil
}
