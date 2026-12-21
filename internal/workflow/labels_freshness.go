package workflow

import (
	"errors"
	"os"

	"github.com/tesseracode/tesserapatch/internal/store"
)

func currentDependencyDigest(s *store.Store, child store.FeatureStatus) string {
	// Use native directory enumeration (exact names, no symlink entries)
	// and the owner check on the same raw bytes that supplied each status.
	entries, err := s.ListFeatureEntries()
	if err != nil {
		return ""
	}
	bySlug := make(map[string]store.FeatureEntry, len(entries))
	var all []store.FeatureStatus
	for _, fe := range entries {
		if fe.Err == nil && fe.Status != nil {
			bySlug[fe.Slug] = fe
			all = append(all, *fe.Status)
		}
	}
	return dependencyDigest(child, child.Verify.ParentSnapshot, all, func(slug string) *inventoryEntry {
		fe, ok := bySlug[slug]
		if !ok || fe.OwnerErr != nil {
			return nil
		}
		if prior, direct := child.Verify.ParentSnapshot[slug]; direct && !satisfiesStateOrBetter(fe.Status.State, prior) {
			return nil
		}
		e := &inventoryEntry{Slug: slug, Status: fe.Status}
		e.Recipe = snapshotArtifact(s.Root, slug, "apply-recipe.json", true)
		e.Patch = snapshotArtifact(s.Root, slug, "post-apply.patch", false)
		if slug == child.Slug && (sha256Hex(e.Recipe.Bytes) != child.Verify.RecipeHashAtVerify ||
			sha256Hex(e.Patch.Bytes) != child.Verify.PatchHashAtVerify) {
			return nil
		}
		e.Generations, e.GenerationsErr = os.ReadFile(s.PatchGenerationsPath(slug))
		if errors.Is(e.GenerationsErr, os.ErrNotExist) {
			e.GenerationsErr = nil
		}
		return e
	})
}
