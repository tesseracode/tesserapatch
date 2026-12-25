package workflow

import (
	"fmt"
	"slices"

	"github.com/tesseracode/tesserapatch/internal/gitutil"
	"github.com/tesseracode/tesserapatch/internal/recipereceipt"
	"github.com/tesseracode/tesserapatch/internal/store"
)

// NativeScopePin selects a historical path inventory independently of the
// target lineage. The historical commit need not be a target ancestor.
type NativeScopePin struct {
	Source, Feature, GenerationID string
	Manifest                      recipereceipt.Digest
}

// NativeScope describes paths for ownership review, not an owner, a
// historical content match, or permission to alter a dependency.
type NativeScope struct {
	Pin        NativeScopePin
	Patch      recipereceipt.Digest
	Continuity NativeContinuity
}

func InspectNativeScope(root, target, introduction string, pin NativeScopePin) (NativeScope, error) {
	var zero NativeScope
	if _, err := recipereceipt.CanonicalSlug(pin.Feature); err != nil {
		return zero, err
	}
	repo, err := recipereceipt.OpenRepo(root)
	if err != nil {
		return zero, err
	}
	if err := repo.CheckHistory(); err != nil {
		return zero, err
	}
	budget := recipereceipt.NewBudget()
	source, err := repo.ReadCommit(pin.Source, budget)
	if err != nil {
		return zero, err
	}
	reader, err := repo.NewCommittedReader(source.OID, budget)
	if err != nil {
		return zero, err
	}
	read := func(name string) ([]byte, error) {
		entry, err := reader.Lookup(".tpatch/features/"+pin.Feature+"/artifacts/"+name, recipereceipt.MaxFileBytes, true)
		if err != nil {
			return nil, err
		}
		if entry.Kind != recipereceipt.EntryBlob || entry.Mode != recipereceipt.CommittedModeRegular {
			return nil, fmt.Errorf("native scope: expected regular %s", name)
		}
		return entry.Data, nil
	}
	raw, err := read("patch-generations.json")
	if err != nil {
		return zero, err
	}
	if recipereceipt.DigestOf(raw) != pin.Manifest {
		return zero, fmt.Errorf("native scope: manifest drift")
	}
	m, err := store.DecodePatchGenerations(pin.Feature, raw)
	if err != nil {
		return zero, err
	}
	subject, err := recipereceipt.ReadSubject(raw)
	if err != nil {
		return zero, err
	}
	g, ok := store.LatestPatchGeneration(m)
	if !ok || subject.Index != len(m.Generations)-1 || subject.Generation != uint64(g.Generation) ||
		g.GenerationID != pin.GenerationID || g.GenerationID != store.ComputeGenerationID(pin.Feature, g.Generation, g.PatchSHA256, g.RecipeSHA256, g.BaseCommit, g.Upper, g.Capture) ||
		g.CanonicalPatch != "artifacts/post-apply.patch" {
		return zero, fmt.Errorf("native scope: generation drift")
	}
	patch, err := read("post-apply.patch")
	if err != nil {
		return zero, err
	}
	digest := recipereceipt.DigestOf(patch)
	if digest.SHA256 != g.PatchSHA256 {
		return zero, fmt.Errorf("native scope: patch drift")
	}
	views, err := patchEffectViews(string(patch))
	if err != nil {
		return zero, err
	}
	if len(views) == 0 || len(views) > recipereceipt.MaxOperations || len(views) != len(g.TouchedPaths) {
		return zero, fmt.Errorf("native scope: path count mismatch")
	}
	paths := make([]string, len(views))
	for i, v := range views {
		if v.ChangeKind != gitutil.ChangeKindAdd || v.OldPath != "" {
			return zero, fmt.Errorf("native scope: expected addition for %q", v.Path)
		}
		paths[i] = v.Path
	}
	slices.Sort(paths)
	slices.Sort(g.TouchedPaths)
	if !slices.Equal(paths, g.TouchedPaths) {
		return zero, fmt.Errorf("native scope: path mismatch")
	}
	continuity, err := inspectNativeContinuity(repo, target, introduction, paths, 64, budget)
	if err != nil {
		return zero, err
	}
	return NativeScope{Pin: pin, Patch: digest, Continuity: continuity}, nil
}
