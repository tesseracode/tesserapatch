package workflow

import (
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
	budget, err := recipereceipt.NewEffectBudget(recipereceipt.MaxEffectFileBytes)
	if err != nil {
		return zero, err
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
	return proveCompactNoWrite(src, candidate, pin, info.OID, budget)
}
