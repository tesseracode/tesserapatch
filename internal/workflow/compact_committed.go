package workflow

import (
	"encoding/json"
	"fmt"

	"github.com/tesseracode/tesserapatch/internal/recipereceipt"
)

// RecheckCommittedCompact reproduces historical evidence, not live eligibility.
// The caller must select the source, pins and expected digest independently
// of the supplied proof. Only the newly reconstructed result is returned.
func RecheckCommittedCompact(root, commit, feature, base string, candidate []byte, pin CompactRevisionPin, expectedSHA256 string, prior CompactNoWriteProof) (CompactNoWriteProof, error) {
	var zero CompactNoWriteProof
	if commit == "" || prior.SourceCommit != commit || prior.Pin != pin ||
		prior.Assessment.BaseCommit != base || len(expectedSHA256) != 64 || prior.ProofSHA256 != expectedSHA256 {
		return zero, fmt.Errorf("compact revision: stale proof selection")
	}
	fresh, err := ProveCommittedCompact(root, commit, feature, base, candidate, pin)
	if err != nil {
		return zero, err
	}
	if fresh != prior {
		return zero, fmt.Errorf("compact revision: proof differs from fresh reconstruction")
	}
	return fresh, nil
}

// ProveCommittedCompact reads one immutable evidence tree. It makes no
// claim about the current checkout or whether this commit is a landing.
func ProveCommittedCompact(root, commit, feature, base string, candidate []byte, pin CompactRevisionPin) (CompactNoWriteProof, error) {
	return committedCompactImages(root, commit, feature, base, candidate, pin, nil, nil)
}

type CompactImageRow struct {
	Path, PreimageSHA256, PostimageSHA256 string
	OldMode, NewMode                      string
	OperationIndexes                      []int
	OrderedReplacement                    bool
}

// CompactImageCoverage is an in-memory projection of a single historical
// generation. It is neither a v1 receipt nor evidence about a current target.
type CompactImageCoverage struct {
	Feature             string
	Proof               CompactNoWriteProof
	Rows                []CompactImageRow
	ImageCoverageSHA256 string
}

// BuildCommittedCompactImages rebuilds all assignments and compares against
// an independently selected historical proof digest, never caller-supplied rows.
func BuildCommittedCompactImages(root, commit, feature, base string, candidate []byte, pin CompactRevisionPin, expectedProof string) (CompactImageCoverage, error) {
	return buildCompactImages(root, commit, feature, base, candidate, pin, expectedProof, nil)
}

func buildCompactImages(root, commit, feature, base string, candidate []byte, pin CompactRevisionPin, expectedProof string, budget *recipereceipt.Budget) (CompactImageCoverage, error) {
	var zero CompactImageCoverage
	out := CompactImageCoverage{Feature: feature}
	proof, err := committedCompactImages(root, commit, feature, base, candidate, pin, &out.Rows, budget)
	if err != nil {
		return zero, err
	}
	if proof.ProofSHA256 != expectedProof || proof.Assessment.V1CoverageStatus != CoverageIncomplete || len(out.Rows) != proof.Assessment.Effects {
		return zero, fmt.Errorf("compact revision: image coverage selection mismatch")
	}
	out.Proof = proof
	raw, err := json.Marshal(out)
	if err != nil {
		return zero, err
	}
	if len(raw) > recipereceipt.MaxSidecarBytes {
		return zero, fmt.Errorf("compact revision: image coverage exceeds limit")
	}
	out.ImageCoverageSHA256 = CoverageSHA256(append([]byte("compact-image-coverage/v1\x00"), raw...))
	return out, nil
}

func committedCompactImages(root, commit, feature, base string, candidate []byte, pin CompactRevisionPin, rows *[]CompactImageRow, budget *recipereceipt.Budget) (CompactNoWriteProof, error) {
	var zero CompactNoWriteProof
	if _, err := recipereceipt.CanonicalSlug(feature); err != nil {
		return zero, err
	}
	if len(candidate) == 0 || len(candidate) > recipereceipt.MaxRecipeBytes || CoverageSHA256(candidate) != pin.CandidateSHA256 {
		return zero, fmt.Errorf("compact revision: invalid or unpinned candidate")
	}
	repo, err := recipereceipt.OpenRepo(root)
	if err != nil {
		return zero, err
	}
	if err := repo.CheckHistory(); err != nil {
		return zero, err
	}
	if budget == nil {
		budget, err = recipereceipt.NewEffectBudget(recipereceipt.MaxEffectFileBytes)
		if err != nil {
			return zero, err
		}
	}
	if err := budget.Charge(int64(len(candidate))); err != nil {
		return zero, err
	}
	info, err := repo.ReadCommit(commit, budget)
	if err != nil {
		return zero, err
	}
	reader, err := repo.NewCommittedReader(info.OID, budget)
	if err != nil {
		return zero, err
	}
	dir := ".tpatch/features/" + feature + "/"
	marker, err := reader.Lookup(dir+"artifacts/recipe-stale.json", 0, false)
	if err != nil {
		return zero, err
	}
	if marker.Kind != recipereceipt.EntryAbsent {
		return zero, fmt.Errorf("compact revision: committed stale marker")
	}
	src := CompactRevisionSource{Root: root, Feature: feature, BaseCommit: base}
	for _, file := range []struct {
		path  string
		limit int64
		dst   *[]byte
	}{
		{"status.json", recipereceipt.MaxFileBytes, &src.Status},
		{"artifacts/patch-generations.json", recipereceipt.MaxFileBytes, &src.Manifest},
		{"artifacts/recipe-capture-event.json", recipereceipt.MaxSidecarBytes, &src.Event},
		{"artifacts/recipe-coverage.json", recipereceipt.MaxSidecarBytes, &src.Coverage},
		{"artifacts/post-apply.patch", recipereceipt.MaxFileBytes, &src.Patch},
		{"artifacts/apply-recipe.json", recipereceipt.MaxEffectFileBytes, &src.Original},
	} {
		entry, err := reader.Lookup(dir+file.path, file.limit, true)
		if err != nil {
			return zero, err
		}
		if entry.Kind != recipereceipt.EntryBlob || entry.Mode != recipereceipt.CommittedModeRegular || len(entry.Data) == 0 {
			return zero, fmt.Errorf("compact revision: expected committed regular file %s", file.path)
		}
		*file.dst = entry.Data
	}
	return proveCompactImages(src, candidate, pin, info.OID, budget, rows)
}
