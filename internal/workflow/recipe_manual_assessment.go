package workflow

import (
	"bytes"
	"errors"
	"fmt"
	"path/filepath"
	"reflect"

	"github.com/tesseracode/tesserapatch/internal/gitutil"
	"github.com/tesseracode/tesserapatch/internal/patchobs"
	"github.com/tesseracode/tesserapatch/internal/store"
)

// This file is the pure, read-only half of ADR-013 A7.4's manual
// checkpoint staging for GH #19 slice 1b's assessment. It derives the
// owed implement P6 pair from frozen bytes and compares existing pairs.
// It reads no artifact, tree, Git object or file and writes nothing.

// ManualCheckpointImages are the staged derived P6 pair for a manual
// checkpoint: the event and its summary, as PublishCoverage would write
// them for the same frozen inputs.
type ManualCheckpointImages struct {
	Event   []byte
	Summary []byte
}

// ManualCheckpointInput is the frozen input of one manual checkpoint.
// RepoRoot must be absolute; it never reaches the encoded bytes.
type ManualCheckpointInput struct {
	RepoRoot           string
	Slug               string
	Recipe             []byte
	Patch              []byte
	PatchPresent       bool
	StaleMarkerPresent bool
}

// ErrManualCheckpointEffects reports a current patch with at least one
// effect. Observing it would read working-tree postimages outside the
// frozen inventory, so the staged pair cannot be derived here.
var ErrManualCheckpointEffects = errors.New("manual checkpoint patch has effects whose working-tree postimages are not part of the frozen inventory")

// ManualCheckpointArtifacts returns the feature-relative names of the
// derived pair, event first.
func ManualCheckpointArtifacts() (event, summary string) {
	return "artifacts/recipe-capture-event.json", "artifacts/recipe-coverage.json"
}

// ManualCheckpointPatchEffects counts the strict effects of a present
// patch. An absent or unparseable patch has none, as in P6.
func ManualCheckpointPatchEffects(patch []byte, present bool) int {
	if !present {
		return 0
	}
	effects, err := gitutil.NormalizePatchEffects(string(patch))
	if err != nil {
		return 0
	}
	return len(effects)
}

// StageManualCheckpoint derives the implement P6 pair with
// ObserveImplementCheckpoint's descriptor (no-capture, empty selectors,
// unavailable reference) over the frozen recipe, patch and stale-marker
// presence, through PublishCoverage's shared staging. It never emits,
// publishes or reads the stale marker itself.
func StageManualCheckpoint(in ManualCheckpointInput) (ManualCheckpointImages, error) {
	if !filepath.IsAbs(in.RepoRoot) {
		return ManualCheckpointImages{}, fmt.Errorf("manual checkpoint: repository root must be absolute")
	}
	if n := ManualCheckpointPatchEffects(in.Patch, in.PatchPresent); n > 0 {
		return ManualCheckpointImages{}, fmt.Errorf("%w (%d effects)", ErrManualCheckpointEffects, n)
	}
	obs := patchobs.Observe(patchobs.Input{
		Producer:     patchobs.ProducerImplement,
		RepoRoot:     in.RepoRoot,
		Slug:         in.Slug,
		Patch:        string(in.Patch),
		PatchPresent: in.PatchPresent,
		Capture:      patchobs.CaptureDescriptor{Mode: patchobs.CaptureModeNoCapture},
	})
	recipePath := filepath.Join(in.RepoRoot, ".tpatch", "features", in.Slug, "artifacts", "apply-recipe.json")
	recipe := append([]byte(nil), in.Recipe...)
	obs.ArtifactAfter = &patchobs.ArtifactSnapshot{
		Path:     recipePath,
		Observed: true,
		Present:  true,
		Bytes:    recipe,
		SHA256:   store.SHA256HexString(string(recipe)),
	}
	staged, summary, event, err := StageCoveragePair(RecipeCoverageInput{
		Observation: obs,
		Recipe:      CoverageArtifact{Present: true, Bytes: recipe, Path: recipePath},
		Events:      CoverageEvents{StaleMarkerPresent: in.StaleMarkerPresent},
	})
	if err != nil {
		return ManualCheckpointImages{}, err
	}
	if staged.CoverageStatus != CoverageIncomplete {
		return ManualCheckpointImages{}, fmt.Errorf("manual checkpoint: staged summary is %q, want incomplete", staged.CoverageStatus)
	}
	return ManualCheckpointImages{Event: event, Summary: summary}, nil
}

// CheckManualCheckpointPair validates an existing pair as an absent pair
// or an independently decodable, cross-bound event and summary owned by
// slug. Any producer's truthful observation is accepted; the live recipe
// and patch are deliberately not compared here.
func CheckManualCheckpointPair(slug string, event, summary []byte, eventPresent, summaryPresent bool) error {
	switch {
	case !eventPresent && !summaryPresent:
		return nil
	case eventPresent != summaryPresent:
		return fmt.Errorf("derived pair is half present")
	}
	_, _, err := decodeManualCheckpointPair(slug, event, summary)
	return err
}

func decodeManualCheckpointPair(slug string, event, summary []byte) (RecipeCaptureEvent, RecipeCoverage, error) {
	e, err := DecodeRecipeCaptureEvent(event)
	if err != nil {
		return RecipeCaptureEvent{}, RecipeCoverage{}, fmt.Errorf("derived event: %w", err)
	}
	c, err := DecodeRecipeCoverage(summary)
	if err != nil {
		return RecipeCaptureEvent{}, RecipeCoverage{}, fmt.Errorf("derived summary: %w", err)
	}
	if e.Feature != slug || c.Feature != slug {
		return RecipeCaptureEvent{}, RecipeCoverage{}, fmt.Errorf("derived pair owner differs")
	}
	if e.CoverageSHA256 != CoverageSHA256(summary) {
		return RecipeCaptureEvent{}, RecipeCoverage{}, fmt.Errorf("derived event does not bind its summary")
	}
	return e, c, nil
}

// ManualCheckpointState classifies a live pair against the pair staged
// from the current frozen inputs at manual re-entry (A7.5).
type ManualCheckpointState int

const (
	// ManualCheckpointConsistent: the live pair is exactly the staged one.
	ManualCheckpointConsistent ManualCheckpointState = iota
	// ManualCheckpointAdvanced: a later, different producer observation.
	ManualCheckpointAdvanced
	// ManualCheckpointInconsistent: missing, corrupt or a different
	// implement observation of the same checkpoint.
	ManualCheckpointInconsistent
)

// CompareManualCheckpoint compares a live pair with the staged one.
func CompareManualCheckpoint(staged ManualCheckpointImages, slug string, event, summary []byte, eventPresent, summaryPresent bool) ManualCheckpointState {
	if !eventPresent || !summaryPresent {
		return ManualCheckpointInconsistent
	}
	_, live, err := decodeManualCheckpointPair(slug, event, summary)
	if err != nil {
		return ManualCheckpointInconsistent
	}
	want, err := DecodeRecipeCoverage(staged.Summary)
	if err != nil {
		return ManualCheckpointInconsistent
	}
	if live.Producer != patchobs.ProducerImplement || live.Reference != want.Reference ||
		!reflect.DeepEqual(live.Capture, want.Capture) {
		return ManualCheckpointAdvanced
	}
	if bytes.Equal(event, staged.Event) && bytes.Equal(summary, staged.Summary) {
		return ManualCheckpointConsistent
	}
	return ManualCheckpointInconsistent
}
