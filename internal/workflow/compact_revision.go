package workflow

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"github.com/tesseracode/tesserapatch/internal/patchobs"
	"github.com/tesseracode/tesserapatch/internal/recipereceipt"
	"github.com/tesseracode/tesserapatch/internal/store"
)

// CompactRevisionSource is an immutable historical snapshot, not a checkout
// overlay. The original recipe is evidence, never input to an executor.
type CompactRevisionSource struct {
	Root, Feature, BaseCommit                          string
	Manifest, Status, Patch, Original, Coverage, Event []byte
	Stale                                              bool
}

// CompactRevisionPin must come from the selected source and proposal, not
// from whatever happens to be current when rechecking a prior assessment.
type CompactRevisionPin struct {
	ManifestSHA256, StatusSHA256, EventSHA256, CandidateSHA256 string
}

// CompactRevisionDiagnostic deliberately carries no publishable sidecar,
// generation or reusable authorization.
type CompactRevisionDiagnostic struct {
	GenerationID, BaseCommit, PatchSHA256, OriginalSHA256 string
	CandidateSHA256, CoverageSHA256, CrossBaseStatus      string
	V1CoverageStatus                                      string
	Effects                                               int
}

// CompactCoverageRefusal separates exact transformation from safe no-write
// recognition. An exact postimage alone does not satisfy v1 coverage.
type CompactCoverageRefusal struct {
	CoverageSHA256                                         string
	Effects, UnclassifiablePaths, UnclassifiableOperations int
	ExactPostimage, AllAlreadyPresent                      bool
	Reasons                                                []string
}

func (r *CompactCoverageRefusal) Error() string {
	return fmt.Sprintf("compact revision: incomplete candidate coverage: %v; exact postimage=%t, no-write recognition=%t, unreclassifiable paths=%d operations=%d",
		r.Reasons, r.ExactPostimage, r.AllAlreadyPresent, r.UnclassifiablePaths, r.UnclassifiableOperations)
}

// AssessCompactRevision checks same-base equivalence for review only.
// It cannot establish current target ancestry, ownership or approval.
func AssessCompactRevision(src CompactRevisionSource, candidate []byte, pin CompactRevisionPin) (CompactRevisionDiagnostic, error) {
	return assessCompactRevision(src, candidate, pin, nil, nil, nil)
}

// encoding/json also accepts case-folded aliases. Only inspect the fields
// used as evidence; unrelated status extensions may have arbitrary map keys.
func checkCompactStatusKeys(node store.CanonNode, names ...string) error {
	for _, field := range node.Object {
		for _, name := range names {
			if field.Key != name && strings.EqualFold(field.Key, name) {
				return fmt.Errorf("compact revision: ambiguous status field %q", field.Key)
			}
		}
	}
	return nil
}

func assessCompactRevision(src CompactRevisionSource, candidate []byte, pin CompactRevisionPin, proof *CompactNoWriteProof, budget *recipereceipt.Budget, rowsOut *[]CompactImageRow) (CompactRevisionDiagnostic, error) {
	var zero CompactRevisionDiagnostic
	// Committed acquisition already charged the candidate, metadata and
	// all six bodies. Caller-supplied evidence starts a fresh budget.
	if budget == nil {
		budget = recipereceipt.NewBudget()
		if err := chargeCompactInputs(budget, src, candidate); err != nil {
			return zero, err
		}
	}
	if src.Stale || CoverageSHA256(src.Manifest) != pin.ManifestSHA256 || CoverageSHA256(src.Event) != pin.EventSHA256 ||
		CoverageSHA256(src.Status) != pin.StatusSHA256 {
		return zero, fmt.Errorf("compact revision: stale source or changed generation history")
	}
	if len(candidate) >= len(src.Original) || CoverageSHA256(candidate) != pin.CandidateSHA256 {
		return zero, fmt.Errorf("compact revision: expected a smaller candidate matching the pinned digest")
	}
	decoded, err := recipereceipt.DecodeRecipe(candidate)
	if err != nil {
		return zero, fmt.Errorf("compact revision: candidate: %w", err)
	}
	// Historical image evidence cannot supply a created_by prerequisite.
	if _, err := decoded.ValidateOperations(recipereceipt.Prerequisites{}); err != nil {
		return zero, fmt.Errorf("compact revision: candidate operations: %w", err)
	}
	if _, err := coverageJSONNode(src.Manifest); err != nil {
		return zero, fmt.Errorf("compact revision: malformed manifest: %w", err)
	}
	m, err := store.DecodePatchGenerations(src.Feature, src.Manifest)
	if err != nil {
		return zero, err
	}
	subject, err := recipereceipt.ReadSubject(src.Manifest)
	if err != nil {
		return zero, fmt.Errorf("compact revision: manifest subject: %w", err)
	}
	g, ok := store.LatestPatchGeneration(m)
	if !ok || subject.Index != m.CurrentGeneration-1 || subject.Generation != uint64(g.Generation) ||
		!fullRecipeBaseCommit(src.BaseCommit) || src.BaseCommit != g.BaseCommit ||
		g.CanonicalPatch != "artifacts/post-apply.patch" || g.PatchSHA256 != CoverageSHA256(src.Patch) ||
		g.RecipeSHA256 != CoverageSHA256(src.Original) ||
		g.GenerationID != store.ComputeGenerationID(src.Feature, g.Generation, g.PatchSHA256, g.RecipeSHA256, g.BaseCommit, g.Upper, g.Capture) {
		return zero, fmt.Errorf("compact revision: generation, base, patch or original recipe drift")
	}
	statusNode, err := coverageJSONNode(src.Status)
	if err != nil {
		return zero, fmt.Errorf("compact revision: malformed status: %w", err)
	}
	if err := checkCompactStatusKeys(statusNode, "slug", "state", "apply", "depends_on"); err != nil {
		return zero, err
	}
	for _, field := range statusNode.Object {
		switch field.Key {
		case "apply":
			if err := checkCompactStatusKeys(field.Value, "has_patch", "base_commit"); err != nil {
				return zero, err
			}
		case "depends_on":
			for _, dep := range field.Value.Array {
				if err := checkCompactStatusKeys(dep, "slug", "kind", "satisfied_by"); err != nil {
					return zero, err
				}
			}
		}
	}
	var status store.FeatureStatus
	if err := json.Unmarshal(src.Status, &status); err != nil {
		return zero, err
	}
	if status.Slug != src.Feature || status.State != store.StateApplied || !status.Apply.HasPatch || status.Apply.BaseCommit != g.BaseCommit {
		return zero, fmt.Errorf("compact revision: status drift")
	}
	checkCompactDeclarations := func(slug string, live []store.Dependency, g store.PatchGeneration) error {
		rows := make(map[string]store.GenerationDependency)
		for _, row := range g.Dependencies {
			_, duplicate := rows[row.Slug]
			if _, err := recipereceipt.CanonicalSlug(row.Slug); err != nil || duplicate || row.Slug == slug {
				return fmt.Errorf("compact revision: invalid generation dependency")
			}
			switch row.Kind {
			case store.DependencyKindSoft, store.DependencyKindHard, store.DependencyKindSupersedes:
				rows[row.Slug] = row
			default:
				return fmt.Errorf("compact revision: invalid dependency kind")
			}
		}
		for _, dep := range live {
			if dep.Kind == store.DependencyKindSoft {
				continue
			}
			row, ok := rows[dep.Slug]
			if !ok || dep.Kind != row.Kind || dep.SatisfiedBy != row.SatisfiedBy {
				return fmt.Errorf("compact revision: changed dependency %q", dep.Slug)
			}
			delete(rows, dep.Slug)
		}
		for _, row := range g.Dependencies {
			if _, missing := rows[row.Slug]; missing && row.Kind != store.DependencyKindSoft {
				return fmt.Errorf("compact revision: missing dependency %q", row.Slug)
			}
		}
		return nil
	}
	if err := checkCompactDeclarations(src.Feature, status.DependsOn, g); err != nil {
		return zero, err
	}
	e, err := DecodeRecipeCaptureEvent(src.Event)
	if err != nil {
		return zero, err
	}
	c, err := DecodeRecipeCoverage(src.Coverage)
	if err != nil {
		return zero, err
	}
	if e.Event.StaleMarkerPresent || e.Reference.Kind != patchobs.ReferenceKindCommit || e.Reference.Commit != g.BaseCommit ||
		c.CoverageStatus != CoverageComplete || string(e.Capture.Mode) != g.Capture.Mode ||
		!slices.Equal(e.Capture.Pathspecs, coverageSortedCopy(g.Capture.Pathspecs)) ||
		!slices.Equal(e.Capture.ClaimIDs, coverageSortedCopy(g.Capture.ClaimIDs)) {
		return zero, fmt.Errorf("compact revision: stale, incomplete or divergent capture")
	}
	patch := CoverageArtifact{Present: true, Bytes: src.Patch, Path: g.CanonicalPatch}
	original := CoverageArtifact{Present: true, Bytes: src.Original, Path: "artifacts/apply-recipe.json"}
	if err := ValidateRecipeCaptureEventPair(e, src.Coverage, RecipeCaptureBindings{
		RepoRoot: src.Root, Feature: src.Feature, Patch: patch, Recipe: original,
	}); err != nil {
		return zero, fmt.Errorf("compact revision: original pair: %w", err)
	}
	if len(g.TouchedPaths) > recipereceipt.MaxOperations || len(c.Effects) > recipereceipt.MaxOperations {
		return zero, fmt.Errorf("compact revision: effect limit exceeded")
	}
	rows, err := compactImages(src.Root, g.BaseCommit, string(src.Patch), recipereceipt.MaxTotalProofBytes-budget.Used())
	if err != nil {
		return zero, fmt.Errorf("compact revision: reconstruct: %w", err)
	}
	obs := reconstructedObservation(src.Root, c, e, patch)
	var paths []string
	for _, row := range rows {
		if err := budget.Charge(int64(len(row.Pre.Bytes)) + int64(len(row.Post.Bytes))); err != nil {
			return zero, err
		}
		effect := row.Effect
		effect.PreimageObserved, effect.PreimagePresent, effect.PreimageSHA256 = true, row.Pre.Present, row.Pre.SHA256
		effect.PostimageObserved, effect.PostimagePresent, effect.PostimageSHA256 = true, row.Post.Present, row.Post.SHA256
		effect.OldMode, effect.NewMode = row.Pre.Mode, row.Post.Mode
		bodies := patchobs.SideBytes{Preimage: row.Pre.Bytes, Postimage: row.Post.Bytes}
		effect.ContentKind, effect.ObjectKind = patchobs.ClassifyEffectObservation(effect, bodies)
		obs.Effects = append(obs.Effects, patchobs.EffectObservation{Effect: effect, Bytes: bodies})
		paths = append(paths, effect.Path)
	}
	if !slices.Equal(coverageSortedCopy(paths), coverageSortedCopy(g.TouchedPaths)) ||
		patchobs.PreimageSetDigest(obs.Effects) != e.Reference.PreimageSetSHA256 {
		return zero, fmt.Errorf("compact revision: path or preimage drift")
	}
	for _, raw := range [][]byte{src.Original, candidate} {
		if err := checkCompactWork(obs, raw); err != nil {
			return zero, err
		}
	}
	if err := ValidateRecipeCaptureEventSource(e, src.Coverage, RecipeCoverageInput{Observation: obs, Recipe: original, Events: e.events()}); err != nil {
		return zero, fmt.Errorf("compact revision: original reconstruction: %w", err)
	}
	// Reuse the observed patch, never the earlier recipe's coverage verdict
	// or regeneration flags. No new capture event actually occurred.
	proposal, err := recipeCaptureInput(RecipeCoverageInput{Observation: obs, Recipe: CoverageArtifact{
		Present: true, Bytes: candidate, Path: original.Path,
	}})
	if err != nil {
		return zero, err
	}
	fresh, err := BuildRecipeCoverage(proposal)
	if err != nil {
		return zero, err
	}
	if fresh.RecipeSHA256 != pin.CandidateSHA256 || fresh.PatchSHA256 != g.PatchSHA256 {
		return zero, fmt.Errorf("compact revision: candidate binding drift")
	}
	raw, err := EncodeRecipeCoverage(fresh)
	if err != nil {
		return zero, err
	}
	if fresh.CoverageStatus != CoverageComplete {
		recipe, err := decodeCoverageRecipe(candidate)
		if err != nil {
			return zero, fmt.Errorf("compact revision: invalid candidate: %w", err)
		}
		simulation, err := SimulateRecipeCoverage(obs, recipe)
		if err != nil {
			return zero, err
		}
		refusal := &CompactCoverageRefusal{
			CoverageSHA256: CoverageSHA256(raw), Effects: len(rows), Reasons: slices.Clone(fresh.Reasons),
			ExactPostimage: simulation.ExactPostimage, AllAlreadyPresent: simulation.AllAlreadyPresent,
			UnclassifiableOperations: len(simulation.UnreclassifiableOperations),
		}
		for _, effect := range fresh.Effects {
			if slices.Contains(effect.ReasonCodes, "operation-not-reclassifiable") {
				refusal.UnclassifiablePaths++
			}
			for _, reason := range effect.ReasonCodes {
				if !slices.Contains(refusal.Reasons, reason) {
					refusal.Reasons = append(refusal.Reasons, reason)
				}
			}
		}
		if proof == nil || !simulation.ExactPostimage || !slices.Equal(refusal.Reasons, []string{"operation-not-reclassifiable"}) {
			return zero, refusal
		}
		if err := proveCompactGroups(obs, recipe, fresh, refusal, proof); err != nil {
			return zero, err
		}
		if rowsOut != nil {
			for i, row := range fresh.Effects {
				e := obs.Effects[i].Effect
				*rowsOut = append(*rowsOut, CompactImageRow{
					Path: e.Path, PreimageSHA256: e.PreimageSHA256, PostimageSHA256: e.PostimageSHA256,
					OldMode: e.OldMode, NewMode: e.NewMode, OperationIndexes: slices.Clone(row.OperationIndexes),
					OrderedReplacement: row.Disposition != "represented",
				})
			}
		}
	}
	return CompactRevisionDiagnostic{
		GenerationID: g.GenerationID, BaseCommit: g.BaseCommit, PatchSHA256: g.PatchSHA256, OriginalSHA256: g.RecipeSHA256,
		CandidateSHA256: fresh.RecipeSHA256, CoverageSHA256: CoverageSHA256(raw), V1CoverageStatus: fresh.CoverageStatus, CrossBaseStatus: fresh.CrossBaseStatus, Effects: len(rows),
	}, nil
}
