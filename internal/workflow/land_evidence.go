package workflow

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/tesseracode/tesserapatch/internal/recipereceipt"
	"github.com/tesseracode/tesserapatch/internal/store"
)

// ErrLandEvidenceChanged means the selected record no longer describes
// the landing inputs. It is distinct from unreadable or malformed history.
var ErrLandEvidenceChanged = errors.New("recorded landing evidence changed")

// LandEvidence retains the exact checked bytes. Only nil denotes absence.
type LandEvidence struct {
	Patch, Recipe, Manifest []byte
	RecipeTrailer           string
}

func ReadLandEvidence(s *store.Store, slug string, status store.FeatureStatus, original []byte) (LandEvidence, error) {
	if err := checkRecipeBarrier(s); err != nil {
		return LandEvidence{}, err
	}
	if err := checkGenerationDeclaration(slug, original, status); err != nil {
		return LandEvidence{}, err
	}
	raw, err := generationFile(s, slug, "artifacts/patch-generations.json")
	if err != nil {
		return LandEvidence{}, fmt.Errorf("patch-generations.json: %w", err)
	}
	var fields map[string]json.RawMessage
	g, err := selectRecordedGeneration(slug, raw, &fields)
	if err != nil {
		return LandEvidence{}, fmt.Errorf("patch-generations.json: %w", err)
	}
	if err := checkLandRows(fields["dependencies"], g.Dependencies); err != nil {
		return LandEvidence{}, fmt.Errorf("%w: dependencies: %w", store.ErrMalformedManifest, err)
	}
	patch, err := generationFile(s, slug, "artifacts/post-apply.patch")
	if err != nil {
		return LandEvidence{}, fmt.Errorf("post-apply.patch: %w", err)
	}
	if len(bytes.TrimSpace(patch)) == 0 || g.Generation != 0 && store.SHA256HexBytes(patch) != g.PatchSHA256 {
		return LandEvidence{}, fmt.Errorf("%w: post-apply.patch is missing, empty or differs from generation %d", ErrLandEvidenceChanged, g.Generation)
	}
	recipe, err := generationFile(s, slug, "artifacts/apply-recipe.json")
	if err != nil {
		return LandEvidence{}, fmt.Errorf("apply-recipe.json: %w", err)
	}
	digest := ""
	if recipe != nil {
		digest = store.SHA256HexBytes(recipe)
	}
	if g.Generation != 0 && digest != g.RecipeSHA256 {
		return LandEvidence{}, fmt.Errorf("%w: apply-recipe.json differs from generation %d", ErrLandEvidenceChanged, g.Generation)
	}
	if err := checkLandDependencies(s, slug, status.DependsOn, g); err != nil {
		return LandEvidence{}, err
	}
	if len(bytes.TrimSpace(recipe)) == 0 {
		digest = "none"
	}
	return LandEvidence{Patch: patch, Recipe: recipe, Manifest: raw, RecipeTrailer: digest}, nil
}

func checkLandRows(raw json.RawMessage, deps []store.GenerationDependency) error {
	if raw == nil && len(deps) == 0 {
		return nil
	}
	var rows []map[string]json.RawMessage
	if err := json.Unmarshal(raw, &rows); err != nil || rows == nil || len(rows) != len(deps) {
		return errors.New("expected an array of dependency rows")
	}
	for i, fields := range rows {
		for _, key := range []string{"slug", "kind", "satisfied_by", "parent_generation", "parent_patch_sha256"} {
			if fields[key] == nil {
				return fmt.Errorf("row %d: missing %s", i, key)
			}
		}
		for _, key := range []string{"slug", "kind", "satisfied_by", "parent_generation", "parent_patch_sha256", "parent_recipe_sha256", "satisfied_patch_id"} {
			if bytes.Equal(fields[key], []byte("null")) {
				return fmt.Errorf("row %d: null %s", i, key)
			}
		}
		row := deps[i]
		if row.ParentGeneration == 0 && row.ParentPatchSHA256 == "" && row.ParentRecipeSHA256 == "" {
			continue
		}
		if row.ParentGeneration <= 0 || len(row.ParentPatchSHA256) != 64 || !isLowercaseHex(row.ParentPatchSHA256) ||
			row.ParentRecipeSHA256 != "" && (len(row.ParentRecipeSHA256) != 64 || !isLowercaseHex(row.ParentRecipeSHA256)) {
			return fmt.Errorf("row %d: incomplete or invalid parent identity for %q", i, row.Slug)
		}
	}
	return nil
}

func checkLandDependencies(s *store.Store, slug string, live []store.Dependency, g store.PatchGeneration) error {
	rows := make(map[string]store.GenerationDependency, len(g.Dependencies))
	for i, row := range g.Dependencies {
		_, duplicate := rows[row.Slug]
		if _, err := recipereceipt.CanonicalSlug(row.Slug); err != nil || duplicate || row.Slug == slug {
			return fmt.Errorf("%w: dependencies[%d]: invalid, duplicate or self edge", store.ErrMalformedManifest, i)
		}
		switch row.Kind {
		case store.DependencyKindHard, store.DependencyKindSupersedes, store.DependencyKindSoft:
		default:
			return fmt.Errorf("%w: dependencies[%d]: invalid kind", store.ErrMalformedManifest, i)
		}
		rows[row.Slug] = row
	}
	for _, dep := range live {
		if dep.Kind == store.DependencyKindSoft {
			continue
		}
		row, ok := rows[dep.Slug]
		if g.Generation != 0 && (!ok || dep.Kind != row.Kind || dep.SatisfiedBy != row.SatisfiedBy) {
			return fmt.Errorf("%w: depends_on for %q differs from generation %d", ErrLandEvidenceChanged, dep.Slug, g.Generation)
		}
		delete(rows, dep.Slug)
		parent, err := generationParent(s, dep.Slug)
		if err != nil {
			return &GenerationParentError{Slug: dep.Slug, Kind: dep.Kind, Err: err}
		}
		// D5's all-zero snapshot makes no claim, even if the parent
		// acquired a generation later. Never fill it from current bytes.
		if row.ParentGeneration == 0 && row.ParentPatchSHA256 == "" && row.ParentRecipeSHA256 == "" {
			continue
		}
		if row.ParentGeneration != parent.Generation || row.ParentPatchSHA256 != parent.PatchSHA256 || row.ParentRecipeSHA256 != parent.RecipeSHA256 {
			return fmt.Errorf("%w: %s parent %q no longer matches generation %d's snapshot", ErrLandEvidenceChanged, dep.Kind, dep.Slug, g.Generation)
		}
	}
	for _, row := range g.Dependencies {
		if _, missing := rows[row.Slug]; missing && row.Kind != store.DependencyKindSoft {
			return fmt.Errorf("%w: depends_on lost %s parent %q", ErrLandEvidenceChanged, row.Kind, row.Slug)
		}
	}
	return nil
}
