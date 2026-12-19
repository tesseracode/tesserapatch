package bindingcorrect

import (
	"fmt"
	"slices"

	rr "github.com/tesseracode/tesserapatch/internal/recipereceipt"
	"github.com/tesseracode/tesserapatch/internal/store"
)

// Only validated current identities enter Generations. Empty observed hashes
// mean unknown; even matching bytes say nothing about replay or landing.
type inventoryGeneration struct {
	Manifest, Entry               rr.Digest
	ID, BaseCommit                string
	Number                        int
	PatchSHA256, RecipeSHA256     string
	ObservedPatch, ObservedRecipe string
	Recorded                      []store.GenerationDependency
}

type inventoryAgreement struct {
	Owner string
	Row   store.GenerationDependency
}

func (g *inventoryGeneration) direct(name, kind string) store.GenerationDependency {
	return store.GenerationDependency{Slug: name, Kind: kind, ParentGeneration: g.Number,
		ParentPatchSHA256: g.PatchSHA256, ParentRecipeSHA256: g.RecipeSHA256}
}

func (r *pinnedInventory) assessGenerations(c *rr.CommittedReader, nodes map[string]store.FeatureStatus) {
	names := append(slices.Clone(r.Closure), r.Old)
	r.Generations = make(map[string]*inventoryGeneration, len(names))
	for _, name := range names {
		path := featureRel(name, relManifest)
		if e, ok := r.read(c, path, rr.EntryBlob); ok {
			r.recordGeneration(c, name, e.Data)
		}
	}
	if next := r.Generations[r.Successor]; next != nil {
		row := next.direct(r.Successor, store.DependencyKindHard)
		r.Proposed = &row
	}
	// Compare the original declarations, not the rewritten graph. OLD's
	// outgoing snapshot is historical, never another traversal root.
	for _, name := range r.Closure {
		if g := r.Generations[name]; g != nil {
			r.compareRows(name, nodes[name].DependsOn, g.Recorded)
		}
	}
	for _, name := range names {
		if g := r.Generations[name]; g != nil {
			g.ObservedPatch = r.artifactHash(c, featureRel(name, relPatch), g.PatchSHA256)
			g.ObservedRecipe = r.artifactHash(c, featureRel(name, relRecipe), g.RecipeSHA256)
		}
	}
}

func (r *pinnedInventory) recordGeneration(c *rr.CommittedReader, name string, data []byte) {
	path := featureRel(name, relManifest)
	sub, err := c.ReadSubject(data)
	if err != nil {
		r.Unknown = append(r.Unknown, fmt.Sprintf("%s: %s: %v", path, rr.CodeOf(err), err))
		return
	}
	m, err := store.DecodePatchGenerations(name, data)
	if err != nil {
		r.Unknown = append(r.Unknown, fmt.Sprintf("%s: %v", path, err))
		return
	}
	g := m.Generations[m.CurrentGeneration-1]
	switch {
	case sub.Index != m.CurrentGeneration-1 || sub.Generation != uint64(g.Generation):
		r.Unknown = append(r.Unknown, path+": ambiguous current generation")
	case len(g.Dependencies) > rr.MaxCorrectionParents:
		r.Unknown = append(r.Unknown, fmt.Sprintf("%s: %s: %d rows", path, rr.CodeLimitExceeded, len(g.Dependencies)))
	case g.Dependencies == nil || g.CanonicalPatch != relPatch || !isFullOID(g.BaseCommit, len(r.Pin)) ||
		(!lowerHex(g.GitPatchID, 40) && !lowerHex(g.GitPatchID, 64)) ||
		!lowerHex(g.PatchSHA256, 64) || !lowerHex(g.RecipeSHA256, 64):
		r.Unknown = append(r.Unknown, path+": incomplete or unsupported current generation")
	case g.GenerationID != store.ComputeGenerationID(name, g.Generation, g.PatchSHA256, g.RecipeSHA256, g.BaseCommit, g.Upper, g.Capture):
		r.Contradicted = append(r.Contradicted, path+": generation ID mismatch")
	default:
		for i, d := range g.Dependencies {
			if !canonical(d.Slug) || d.ParentGeneration < 0 ||
				(d.Kind != store.DependencyKindHard && d.Kind != store.DependencyKindSoft && d.Kind != store.DependencyKindSupersedes) {
				r.Unknown = append(r.Unknown, fmt.Sprintf("%s: unsupported dependency row %d", path, i))
				return
			}
		}
		r.Generations[name] = &inventoryGeneration{Manifest: sub.Manifest, Entry: sub.EntryRaw,
			ID: g.GenerationID, BaseCommit: g.BaseCommit, Number: g.Generation, PatchSHA256: g.PatchSHA256,
			RecipeSHA256: g.RecipeSHA256, Recorded: g.Dependencies}
	}
}

func (r *pinnedInventory) compareRows(owner string, deps []store.Dependency, rows []store.GenerationDependency) {
	declarations := make(map[string]int, len(deps))
	for _, d := range deps {
		declarations[d.Slug]++
	}
	byTarget := make(map[string][]store.GenerationDependency)
	for _, row := range rows {
		byTarget[row.Slug] = append(byTarget[row.Slug], row)
	}
	for _, d := range deps {
		if declarations[d.Slug] != 1 {
			if declarations[d.Slug] > 1 {
				r.Contradicted = append(r.Contradicted, owner+" -> "+d.Slug+": ambiguous declarations")
				delete(declarations, d.Slug)
				delete(byTarget, d.Slug)
			}
			continue
		}
		if d.Kind != store.DependencyKindHard && !(owner == r.Successor && d.Slug == r.Old && d.Kind == store.DependencyKindSupersedes) {
			continue
		}
		label := fmt.Sprintf("%s -> %s (%s): ", owner, d.Slug, d.Kind)
		found := byTarget[d.Slug]
		delete(byTarget, d.Slug)
		parent := r.Generations[d.Slug]
		switch {
		case len(found) == 0:
			r.Contradicted = append(r.Contradicted, label+"absent row")
		case len(found) > 1:
			r.Contradicted = append(r.Contradicted, label+"duplicate rows")
		case found[0].Kind != d.Kind:
			r.Contradicted = append(r.Contradicted, label+"wrong row kind")
		case d.SatisfiedBy != "" || found[0].SatisfiedBy != "" || found[0].SatisfiedPatchID != "":
			r.Unknown = append(r.Unknown, label+"substitution unsupported")
		case parent == nil:
			r.Unknown = append(r.Unknown, label+"parent identity unavailable")
		case found[0] != parent.direct(d.Slug, d.Kind):
			r.Contradicted = append(r.Contradicted, label+"stale parent tuple")
		default:
			r.Agreements = append(r.Agreements, inventoryAgreement{owner, found[0]})
		}
	}
	for _, row := range rows {
		if byTarget[row.Slug] != nil && (row.Kind == store.DependencyKindHard || owner == r.Successor && row.Slug == r.Old && row.Kind == store.DependencyKindSupersedes) {
			r.Contradicted = append(r.Contradicted, owner+" -> "+row.Slug+": unexpected "+row.Kind+" row")
		}
	}
}

func (r *pinnedInventory) artifactHash(c *rr.CommittedReader, path, expected string) string {
	e, ok := r.read(c, path, rr.EntryBlob)
	if !ok {
		return ""
	}
	got := store.SHA256HexBytes(e.Data)
	if got != expected {
		r.Contradicted = append(r.Contradicted, path+": SHA-256 mismatch")
	}
	return got
}
