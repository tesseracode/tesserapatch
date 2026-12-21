package workflow

import (
	"cmp"
	"encoding/json"
	"slices"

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

func bindVerifiedPass(record *store.VerifyRecord, status store.FeatureStatus, inv *featureInventory) {
	record.DependencyDigest = dependencyDigest(status, record.ParentSnapshot, inv.Statuses(), inv.Entry)
	record.BindingUnavailable = record.DependencyDigest == ""
}

// Freeze the v1 tuple independently of store.Dependency's future JSON shape.
type evidenceEdge [3]string

func evidenceEdges(deps []store.Dependency) []evidenceEdge {
	edges := make([]evidenceEdge, len(deps))
	for i, d := range deps {
		edges[i] = evidenceEdge{d.Slug, d.Kind, d.SatisfiedBy}
	}
	slices.SortFunc(edges, func(a, b evidenceEdge) int {
		return cmp.Or(cmp.Compare(a[0], b[0]), cmp.Compare(a[1], b[1]), cmp.Compare(a[2], b[2]))
	})
	return edges
}

// Only the captured inventory may supply the writer. The live label reader
// supplies the same status ordering but loads artifacts only on demand.
func dependencyDigest(child store.FeatureStatus, parents map[string]store.FeatureState, all []store.FeatureStatus, load func(string) *inventoryEntry) string {
	type member struct {
		Edges                      []evidenceEdge `json:"edges,omitempty"`
		State                      store.FeatureState
		BaseCommit, Superseder     string
		Superseded                 bool
		Recipe, Patch, Generations string
	}
	// Preserve native candidate order and healthy/stale arbitration without
	// rescanning every unrelated status for each ancestor.
	incoming := make(map[string][]store.FeatureStatus)
	for _, f := range all {
		for _, d := range f.DependsOn {
			if d.Kind == store.DependencyKindSupersedes {
				incoming[d.Slug] = append(incoming[d.Slug], f)
			}
		}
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
		if e == nil || e.Err != nil || e.Status == nil || e.Slug != slug || e.recipeOwnerError() != nil ||
			e.Recipe.Err != nil || e.Patch.Err != nil || e.GenerationsErr != nil {
			return ""
		}
		m := member{Edges: evidenceEdges(e.Status.DependsOn), State: e.Status.State, BaseCommit: e.Status.Apply.BaseCommit}
		m.Superseder, m.Superseded = isFeatureSupersededIn(incoming[slug], slug)
		if slug == child.Slug {
			if m.State != child.State || m.BaseCommit != child.Apply.BaseCommit || !slices.Equal(m.Edges, evidenceEdges(child.DependsOn)) {
				return ""
			}
		} else if direct[slug] {
			// Direct parents retain D5 state-or-better, not exact equality.
			if !satisfiesStateOrBetter(m.State, parents[slug]) {
				return ""
			}
			m.State = parents[slug]
		}
		if e.Generations != nil {
			m.Generations = "present:" + sha256Hex(e.Generations)
		}
		m.Recipe = string(e.Recipe.Presence) + ":" + sha256Hex(e.Recipe.Bytes)
		m.Patch = string(e.Patch.Presence) + ":" + sha256Hex(e.Patch.Bytes)
		for _, dep := range e.Status.DependsOn {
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
