package workflow

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/tesseracode/tesserapatch/internal/patchobs"
	"github.com/tesseracode/tesserapatch/internal/store"
)

// CoveragePublicationInput binds one event to its immutable pre-write capture
// and exact final recipe bytes. Events describe successful writes/checkpoints,
// not intended writes or producer labels.
type CoveragePublicationInput struct {
	Observation         patchobs.Observation
	Recipe              CoverageArtifact
	Provenance          CoverageArtifact
	Events              CoverageEvents
	Autogen             *AutogenOutcome
	Generation          *PatchGenerationInput
	DeferRecipeWrites   bool
	priorCoverage       []byte
	priorCaptureEvent   []byte
	priorPatch          CoverageArtifact
	priorRecipe         CoverageArtifact
	priorObservation    *patchobs.Observation
	observationErr      error
	beforePairWrite     func(string) error
	candidateAcceptance *operationCandidateTransaction
}

// ErrCoveragePublication distinguishes an owed publication failure from
// pre-event/best-effort refresh diagnostics, without inspecting error text.
var ErrCoveragePublication = errors.New("coverage publication failed")

// ObserveCoveragePublication snapshots the other bound input before a producer
// starts writing. It does not emit an event or publish anything.
func ObserveCoveragePublication(s *store.Store, obs patchobs.Observation) CoveragePublicationInput {
	path := filepath.Join(s.TpatchDir(), "features", obs.Slug, "artifacts", "apply-recipe.json")
	data, err := s.ReadFeatureFile(obs.Slug, "artifacts/apply-recipe.json")
	recipe := CoverageArtifact{Path: path, Present: err == nil, ReadError: err}
	if err == nil {
		recipe.Bytes = []byte(data)
	} else if errors.Is(err, fs.ErrNotExist) {
		recipe.ReadError = nil
	}
	stalePath := filepath.Join(s.TpatchDir(), "features", obs.Slug, "artifacts", "recipe-stale.json")
	_, staleErr := os.Lstat(stalePath)
	var observationErr error
	if staleErr != nil && !errors.Is(staleErr, fs.ErrNotExist) {
		observationErr = fmt.Errorf("observe recipe stale marker: %w", staleErr)
	}
	provenancePath := filepath.Join(s.TpatchDir(), "features", obs.Slug, "artifacts", "recipe-provenance.json")
	provenanceBytes, provenanceErr := s.ReadFeatureFile(obs.Slug, "artifacts/recipe-provenance.json")
	provenance := CoverageArtifact{Path: provenancePath, Present: provenanceErr == nil, ReadError: provenanceErr}
	if provenanceErr == nil {
		provenance.Bytes = []byte(provenanceBytes)
	} else if errors.Is(provenanceErr, fs.ErrNotExist) {
		provenance.ReadError = nil
	}
	prior, _ := s.ReadFeatureFile(obs.Slug, "artifacts/recipe-coverage.json")
	priorEvent, _ := s.ReadFeatureFile(obs.Slug, "artifacts/recipe-capture-event.json")
	in := CoveragePublicationInput{
		Observation: obs, Recipe: recipe,
		Provenance:        provenance,
		Events:            CoverageEvents{StaleMarkerPresent: staleErr == nil},
		priorCoverage:     []byte(prior),
		priorCaptureEvent: []byte(priorEvent),
		observationErr:    observationErr,
	}
	if obs.Producer == patchobs.ProducerEdit {
		priorPatch, readErr := s.ReadFeatureFile(obs.Slug, "artifacts/post-apply.patch")
		in.priorPatch = CoverageArtifact{Present: readErr == nil, Path: "artifacts/post-apply.patch", ReadError: readErr}
		if readErr == nil {
			in.priorPatch.Bytes = []byte(priorPatch)
		} else if errors.Is(readErr, fs.ErrNotExist) {
			in.priorPatch.ReadError = nil
		}
		in.priorRecipe = recipe
		in.priorObservation = reconstructPriorCoverage(s, in)
	}
	return in
}

// reconstructPriorCoverage runs before the editor starts. Both prior artifacts
// must bind the independently read inputs and the retained pre-editor images.
func reconstructPriorCoverage(s *store.Store, in CoveragePublicationInput) *patchobs.Observation {
	prior, err := DecodeRecipeCoverage(in.priorCoverage)
	if err != nil || prior.Reference.Kind != patchobs.ReferenceKindCommit {
		return nil
	}
	event, err := DecodeRecipeCaptureEvent(in.priorCaptureEvent)
	if err != nil {
		return nil
	}
	bindings := RecipeCaptureBindings{
		RepoRoot: s.Root, Feature: in.Observation.Slug, Patch: in.priorPatch, Recipe: in.priorRecipe,
	}
	if err := ValidateRecipeCaptureEventPair(event, in.priorCoverage, bindings); err != nil {
		return nil
	}
	obs := patchobs.Observe(patchobs.Input{
		Producer: prior.Producer, RepoRoot: s.Root, Slug: in.Observation.Slug,
		Patch: string(in.priorPatch.Bytes), PatchPresent: in.priorPatch.Present,
		Capture:     patchobs.CaptureDescriptor{Mode: patchobs.CaptureModeWorkingTreeAll},
		PreimageRef: event.Reference.Commit, ParentCreatedPaths: event.ParentCreatedPaths,
	})
	if obs.Reference.Kind != patchobs.ReferenceKindCommit ||
		obs.Reference.PreimageSetSHA256 != event.Reference.PreimageSetSHA256 {
		return nil
	}
	obs.Capture = patchobs.CaptureDescriptor{
		Mode: event.Capture.Mode, Pathspecs: event.Capture.Pathspecs, ClaimIDs: event.Capture.ClaimIDs,
	}
	if err := ValidateRecipeCaptureEventSource(event, in.priorCoverage, RecipeCoverageInput{
		Observation: obs, Recipe: in.priorRecipe, Events: event.events(),
	}); err != nil {
		return nil
	}
	return &obs
}

// ReconstructEditedCoverage only consumes the validated context frozen before
// the editor. A changed patch needs a new observation, never a late live reread.
func ReconstructEditedCoverage(s *store.Store, in CoveragePublicationInput) CoveragePublicationInput {
	if in.priorObservation == nil || in.priorObservation.RepoRoot != s.Root ||
		in.Observation.PatchPresent != in.priorObservation.PatchPresent ||
		!bytes.Equal(in.Observation.PatchBytes, in.priorObservation.PatchBytes) {
		return in
	}
	obs := *in.priorObservation
	obs.Producer = in.Observation.Producer
	obs.Capture = in.Observation.Capture
	obs.ArtifactBefore, obs.ArtifactAfter = in.Observation.ArtifactBefore, in.Observation.ArtifactAfter
	in.Observation = obs
	return in
}

// PublishCoverage is the single publication boundary for P1-P7. Ordinary
// producers call it after their writes and state attempt; candidate acceptance
// uses the private staging/journaled variant. Outputs are planned from immutable
// inputs, with E before C and coverage last. Atomicity is single-file.
func PublishCoverage(s *store.Store, in CoveragePublicationInput) (coverage RecipeCoverage, retErr error) {
	if err := checkRecipeBarrier(s); err != nil {
		return RecipeCoverage{}, err
	}
	defer func() {
		if retErr != nil {
			retErr = fmt.Errorf("%w: %w", ErrCoveragePublication, retErr)
		}
	}()
	if s.Root != in.Observation.RepoRoot {
		return RecipeCoverage{}, fmt.Errorf("publish coverage: observation belongs to a different repository")
	}
	if in.observationErr != nil {
		return RecipeCoverage{}, fmt.Errorf("publish coverage: %w", in.observationErr)
	}
	if in.Observation.Capture.Mode == patchobs.CaptureModeNoCapture &&
		in.Observation.Reference.Kind == patchobs.ReferenceKindCommit &&
		(in.priorObservation == nil || in.Observation.Reference != in.priorObservation.Reference) {
		return RecipeCoverage{}, fmt.Errorf("publish coverage: no-capture durable reference lacks a validated frozen prior evidence pair")
	}
	if in.Autogen != nil {
		if in.Observation.Producer != patchobs.ProducerRecord && in.Observation.Producer != patchobs.ProducerFeaturePatch {
			return RecipeCoverage{}, fmt.Errorf("publish coverage: recipe derivation is not owned by this producer")
		}
		if in.Autogen.plan != nil && in.Autogen.plan.recipe != nil &&
			!bytes.Equal(in.Autogen.plan.recipe, in.Autogen.Recipe.Bytes) {
			return RecipeCoverage{}, fmt.Errorf("publish coverage: planned recipe bytes changed after derivation")
		}
		in.Recipe = in.Autogen.Recipe
		in.Events.RecipeRegenerated = in.Autogen.RecipeWritten
		in.Events.StaleMarkerPresent = in.Autogen.StaleMarkerPresent
	}
	if in.Generation != nil && in.Generation.Patch != string(in.Observation.PatchBytes) {
		return RecipeCoverage{}, fmt.Errorf("publish coverage: generation patch differs from immutable observation")
	}
	core, c, err := stageCoverageCore(RecipeCoverageInput{Observation: in.Observation, Recipe: in.Recipe, Events: in.Events})
	if err != nil {
		return RecipeCoverage{}, err
	}
	in.Observation = core.Observation
	if in.Observation.Producer == patchobs.ProducerFeaturePatch && in.Events.PatchRewritten && c.CoverageStatus == CoverageComplete {
		derived, derr := DeriveRecipe(in.Observation)
		if derr != nil {
			return RecipeCoverage{}, fmt.Errorf("publish coverage: derive P2 origin: %w", derr)
		}
		if !derived.ProvesOrigin(in.Recipe.Bytes) {
			// D15's extra origin requirement governs the patch P2 wrote.
			// Its coverage-only checkpoint makes no origin/provenance claim.
			return RecipeCoverage{}, fmt.Errorf("publish coverage: P2 patch-writing event cannot publish complete coverage without D16 canonical-byte origin")
		}
	}
	data, eventData, err := stageCoverageImages(core, c)
	if err != nil {
		return RecipeCoverage{}, err
	}
	if transaction := in.candidateAcceptance; transaction != nil {
		if err := transaction.publishInputs(s, in, c); err != nil {
			return RecipeCoverage{}, err
		}
		if err := transaction.writePublicationFile("artifacts/recipe-capture-event.json", eventData); err != nil {
			return RecipeCoverage{}, fmt.Errorf("publish recipe-capture-event.json: %w", err)
		}
		if err := transaction.writePublicationFile("artifacts/recipe-coverage.json", data); err != nil {
			return RecipeCoverage{}, fmt.Errorf("publish recipe-coverage.json: %w", err)
		}
		return c, nil
	}
	if in.Autogen != nil && in.Autogen.plan != nil {
		if err := publishRecordRecipePlan(s, in.Observation.Slug, in.Autogen); err != nil {
			return RecipeCoverage{}, err
		}
	}
	if in.Generation != nil {
		if _, err := AppendPatchGenerationForFeature(s, in.Observation.Slug, *in.Generation); err != nil {
			return RecipeCoverage{}, fmt.Errorf("record patch generation: %w", err)
		}
	}
	if in.beforePairWrite != nil {
		if err := in.beforePairWrite("recipe-capture-event.json"); err != nil {
			return RecipeCoverage{}, fmt.Errorf("publish recipe-capture-event.json: %w", err)
		}
	}
	if err := s.WriteArtifactAtomic(in.Observation.Slug, "recipe-capture-event.json", string(eventData)); err != nil {
		return RecipeCoverage{}, fmt.Errorf("publish recipe-capture-event.json: %w", err)
	}
	if in.beforePairWrite != nil {
		if err := in.beforePairWrite("recipe-coverage.json"); err != nil {
			return RecipeCoverage{}, fmt.Errorf("publish recipe-coverage.json: %w", err)
		}
	}
	if err := s.WriteArtifactAtomic(in.Observation.Slug, "recipe-coverage.json", string(data)); err != nil {
		return RecipeCoverage{}, fmt.Errorf("publish recipe-coverage.json: %w", err)
	}
	return c, nil
}

// stageCoverageCore normalizes the frozen inputs and builds C's record.
func stageCoverageCore(in RecipeCoverageInput) (RecipeCoverageInput, RecipeCoverage, error) {
	core, err := recipeCaptureInput(in)
	if err != nil {
		return RecipeCoverageInput{}, RecipeCoverage{}, fmt.Errorf("publish coverage: %w", err)
	}
	c, err := BuildRecipeCoverage(core)
	if err != nil {
		return RecipeCoverageInput{}, RecipeCoverage{}, fmt.Errorf("publish coverage: %w", err)
	}
	return core, c, nil
}

// stageCoverageImages encodes C, then builds, source-validates and encodes
// E over C's exact bytes. It writes nothing.
func stageCoverageImages(core RecipeCoverageInput, c RecipeCoverage) (coverage, event []byte, err error) {
	data, err := EncodeRecipeCoverage(c)
	if err != nil {
		return nil, nil, fmt.Errorf("publish coverage: encode: %w", err)
	}
	captureEvent, err := BuildRecipeCaptureEvent(core, data)
	if err != nil {
		return nil, nil, fmt.Errorf("publish capture event: %w", err)
	}
	if err := ValidateRecipeCaptureEventSource(captureEvent, data, core); err != nil {
		return nil, nil, fmt.Errorf("publish capture event: %w", err)
	}
	eventData, err := EncodeRecipeCaptureEvent(captureEvent)
	if err != nil {
		return nil, nil, fmt.Errorf("publish capture event: encode: %w", err)
	}
	return data, eventData, nil
}

// StageCoveragePair is PublishCoverage's shared builder, encoder and source
// validator for a producer whose publication has no autogen, generation,
// P2 origin or prior-pair step (the implement checkpoint, P6). It returns
// C's record and the exact E and C images PublishCoverage would write for
// the same frozen inputs, and performs no artifact, tree, Git or
// filesystem read or write. The caller supplies an observation it froze
// itself; a no-capture commit reference, which needs a validated prior
// pair, is refused.
func StageCoveragePair(in RecipeCoverageInput) (coverage RecipeCoverage, coverageData, eventData []byte, err error) {
	if in.Observation.Producer != patchobs.ProducerImplement {
		return RecipeCoverage{}, nil, nil, fmt.Errorf("stage coverage: producer %q is not the implement checkpoint", in.Observation.Producer)
	}
	if in.Observation.Capture.Mode == patchobs.CaptureModeNoCapture && in.Observation.Reference.Kind == patchobs.ReferenceKindCommit {
		return RecipeCoverage{}, nil, nil, fmt.Errorf("publish coverage: no-capture durable reference lacks a validated frozen prior evidence pair")
	}
	core, c, err := stageCoverageCore(in)
	if err != nil {
		return RecipeCoverage{}, nil, nil, err
	}
	coverageData, eventData, err = stageCoverageImages(core, c)
	if err != nil {
		return RecipeCoverage{}, nil, nil, err
	}
	return c, coverageData, eventData, nil
}

// ReportCoverageStatus is the common completion path for a publication. Status
// is a stderr diagnostic, not part of a command's JSON/stdout result. The input
// is the successfully published record; failed publications emit no status.
func ReportCoverageStatus(w io.Writer, coverage RecipeCoverage, publicationErr error) error {
	if publicationErr != nil {
		return publicationErr
	}
	if w == nil {
		w = os.Stderr
	}
	line := "recipe coverage: " + coverage.CoverageStatus
	switch coverage.CoverageStatus {
	case CoverageComplete:
	case CoverageIncomplete:
		reasons := append([]string{}, coverage.Reasons...)
		for _, effect := range coverage.Effects {
			reasons = append(reasons, effect.ReasonCodes...)
		}
		line += " (" + strings.Join(coverageSortedCopy(reasons), ", ") + ")"
	default:
		return fmt.Errorf("%w: cannot report unknown coverage status %q", ErrCoveragePublication, coverage.CoverageStatus)
	}
	fmt.Fprintln(w, line)
	return nil
}
