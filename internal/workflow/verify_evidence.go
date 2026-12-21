package workflow

import (
	"cmp"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/tesseracode/tesserapatch/internal/store"
)

// Project only closed vocabularies, in check order independent of report order.
func verifyFailureCodes(r *VerifyReport) (ids []string, at string) {
	for _, id := range []string{
		CheckStatusLoaded, CheckIntentFilesPresent, CheckRecipeParses,
		CheckRecipeOpTargetsResolve, CheckDepMetadataValid, CheckSatisfiedByReachable,
		CheckDependencyGateSatisfied, CheckRecipeReplayClean, CheckPostApplyPatchReplayClean,
		CheckReconcileOutcomeConsistent, CheckWriteFilePreimageFresh, CheckRecipeGenerationCoverage,
	} {
		for _, c := range r.Checks {
			if c.ID == id && !c.Passed && !c.Skipped && (c.Severity == SeverityBlock || c.Severity == SeverityBlockAbort) {
				ids = append(ids, id)
				break
			}
		}
	}
	if slices.Contains(FailedAtVocabulary(), r.FailedAt) {
		at = r.FailedAt
	}
	return ids, at
}

// The writer supplies only D17 inventory entries. The reader loads just the
// reachable hard closure. Never bind another feature's Verify or timestamps.
func dependencyDigest(child store.FeatureStatus, parents map[string]store.FeatureState, load func(string) *inventoryEntry) string {
	type member struct {
		Edges                      []store.Dependency `json:"edges,omitempty"`
		State                      store.FeatureState
		Recipe, Patch, Generations string
	}
	members := make(map[string]member)
	direct := make(map[string]bool)
	queue := []string{child.Slug}
	for len(queue) != 0 {
		slug := queue[0]
		queue = queue[1:]
		if _, seen := members[slug]; seen {
			continue
		}
		e := load(slug)
		if e == nil || e.Err != nil || e.Status == nil || e.Status.Slug != slug ||
			e.Recipe.Err != nil || e.Patch.Err != nil || e.GenerationsErr != nil {
			return ""
		}
		m := member{Edges: slices.Clone(e.Status.DependsOn), State: e.Status.State}
		if slug == child.Slug {
			m.State = ""
		} else if direct[slug] {
			// Direct parents retain D5 state-or-better, not exact equality.
			m.State = parents[slug]
		}
		if e.Generations != nil {
			m.Generations = "present:" + sha256Hex(e.Generations)
		}
		m.Recipe = string(e.Recipe.Presence) + ":" + sha256Hex(e.Recipe.Bytes)
		m.Patch = string(e.Patch.Presence) + ":" + sha256Hex(e.Patch.Bytes)
		slices.SortFunc(m.Edges, func(a, b store.Dependency) int {
			return cmp.Or(cmp.Compare(a.Slug, b.Slug), cmp.Compare(a.Kind, b.Kind), cmp.Compare(a.SatisfiedBy, b.SatisfiedBy))
		})
		for _, dep := range m.Edges {
			if dep.Kind == store.DependencyKindHard {
				if slug == child.Slug {
					if parents[dep.Slug] == "" {
						return ""
					}
					direct[dep.Slug] = true
				}
				queue = append(queue, dep.Slug)
			}
		}
		members[slug] = m
	}
	if len(direct) != len(parents) {
		return ""
	}
	data, err := json.Marshal(members)
	if err != nil {
		return ""
	}
	return "v1:" + sha256Hex(data)
}

func currentDependencyDigest(s *store.Store, child store.FeatureStatus) string {
	return dependencyDigest(child, child.Verify.ParentSnapshot, func(slug string) *inventoryEntry {
		if !filepath.IsLocal(slug) || slug == "." || strings.ContainsAny(slug, `/\`) {
			return nil
		}
		st := child
		if slug != child.Slug {
			var err error
			st, err = s.LoadFeatureStatus(slug)
			if err != nil {
				return nil
			}
			if state, ok := child.Verify.ParentSnapshot[slug]; ok && !satisfiesStateOrBetter(st.State, state) {
				return nil
			}
		}
		e := &inventoryEntry{Status: &st}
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
