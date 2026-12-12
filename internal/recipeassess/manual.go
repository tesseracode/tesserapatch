package recipeassess

import (
	"bytes"
	"errors"

	"github.com/tesseracode/tesserapatch/internal/recipeinventory"
	"github.com/tesseracode/tesserapatch/internal/recipereceipt"
	"github.com/tesseracode/tesserapatch/internal/store"
	"github.com/tesseracode/tesserapatch/internal/workflow"
)

// indexInput is one other feature's index-renderer input, mirroring
// ListFeatures: a non-directory entry, a missing status or a status
// that does not decode is skipped exactly as the renderer skips it.
type indexInput struct {
	name   string
	status store.FeatureStatus
	ok     bool
}

// readIndexInput binds one other feature entry for the manual index
// render. A regular-file entry is bound as such and skipped; a link or
// any entry the snapshot cannot classify safely refuses (never skipped
// as absent).
func (a *assessment) readIndexInput(name string) error {
	rel := relFeatures + "/" + name
	_, _, err := a.c.ws.ReadDir(rel)
	if err != nil {
		if errors.Is(err, recipeinventory.ErrUnsafe) && !isShapeRefusal(err) {
			if _, rerr := a.c.read(rel, capArtifact); rerr != nil {
				return rerr
			}
			a.indexInputs = append(a.indexInputs, indexInput{name: name})
			return nil
		}
		return fsRefusal(rel, err)
	}
	r, err := a.c.read(rel+"/"+relStatus, capArtifact)
	if err != nil {
		return err
	}
	in := indexInput{name: name}
	if r.present {
		in.status, in.ok = lenientStatus(r.data)
	}
	a.indexInputs = append(a.indexInputs, in)
	return nil
}

// renderIndex renders FEATURES.md from the complete frozen list in
// directory-name order with S's status substituted, then ListFeatures'
// slug order.
func (a *assessment) renderIndex(own store.FeatureStatus) []byte {
	var list []store.FeatureStatus
	byName := map[string]indexInput{}
	for _, in := range a.indexInputs {
		byName[in.name] = in
	}
	for _, name := range a.featureNames {
		if name == a.slug {
			list = append(list, own)
			continue
		}
		if in, ok := byName[name]; ok && in.ok {
			list = append(list, in.status)
		}
	}
	store.SortFeatureStatuses(list)
	return []byte(store.RenderFeaturesIndex(list))
}

// manualInput is the frozen P6 input over the captured recipe, patch
// and stale-marker presence.
func (a *assessment) manualInput() workflow.ManualCheckpointInput {
	patch := a.c.live[a.featureRel(relPatch)]
	return workflow.ManualCheckpointInput{
		RepoRoot:           a.c.root,
		Slug:               a.slug,
		Recipe:             a.recipeRaw,
		Patch:              patch.data,
		PatchPresent:       patch.present,
		StaleMarkerPresent: a.c.live[a.featureRel(relStale)].present,
	}
}

// produce checks a produced image against its role cap (refusing cap+1)
// and charges it to the shared budget.
func (a *assessment) produce(role string, image []byte) error {
	return a.produceCapped(role, image, capArtifact)
}

func (a *assessment) produceCapped(role string, image []byte, roleCap int64) error {
	if int64(len(image)) > roleCap {
		return &recipereceipt.Refusal{Code: recipereceipt.CodeLimitExceeded, Exit: recipereceipt.ExitPolicy,
			Field: role, Detail: "produced image exceeds its bound"}
	}
	return a.c.budget.Charge(int64(len(image)))
}

// patchEffects refuses a current patch with effects: their working-tree
// postimages are outside the frozen inventory, so the owed P6 pair
// cannot be derived without reading them.
func (a *assessment) patchEffects() error {
	in := a.manualInput()
	if workflow.ManualCheckpointPatchEffects(in.Patch, in.PatchPresent) > 0 {
		return refuseRole(recipereceipt.CodeProofUnsupported, a.featureRel(relPatch),
			"the current patch has effects whose postimages are not part of the frozen inventory")
	}
	return nil
}

// stagePair derives the owed implement P6 pair; a pair the shared
// builder cannot derive from the frozen inputs is not provable here.
func (a *assessment) stagePair() (workflow.ManualCheckpointImages, error) {
	images, err := workflow.StageManualCheckpoint(a.manualInput())
	if err != nil {
		return images, &recipereceipt.Refusal{Code: recipereceipt.CodeProofUnsupported, Exit: recipereceipt.ExitPolicy,
			Field: a.featureRel(a.summaryRel), Detail: "the owed derived pair cannot be staged from the frozen inputs", Err: err}
	}
	return images, nil
}

// stageFresh derives the four manual non-receipt images (status, index,
// E, C) from the frozen inputs. They are bounded and charged, never
// written, and never hashed into the plan.
func (a *assessment) stageFresh() error {
	own, statusImage, err := stageStatus(a.live.status.status, a.base, a.receiptID)
	if err != nil {
		return err
	}
	if err := a.produce("status", statusImage); err != nil {
		return err
	}
	if err := a.produce("index", a.renderIndex(own)); err != nil {
		return err
	}
	images, err := a.stagePair()
	if err != nil {
		return err
	}
	if err := a.produce("event", images.Event); err != nil {
		return err
	}
	return a.produce("summary", images.Summary)
}

// checkReentry is row 8 for an existing manual receipt that revalidated
// at its recorded B: the expected checkpoint status, a matching current
// P6 pair over the current recipe, patch and stale-marker presence, and
// a consistent derived index. A later producer or lifecycle is
// checkpoint-advanced; missing or mismatching outputs are
// checkpoint-inconsistent. Neither is rewritten.
func (a *assessment) checkReentry() error {
	statusRel := a.featureRel(relStatus)
	s := a.live.status.status
	if s.State != store.StateImplementing || s.LastCommand != "implement" || s.Notes != manualNote(a.base, a.receiptID) {
		return refuseRole(CodeCheckpointAdvanced, statusRel, "status is no longer the manual checkpoint for this receipt")
	}
	if err := a.patchEffects(); err != nil {
		return err
	}
	images, err := a.stagePair()
	if err != nil {
		return err
	}
	if err := a.produce("event", images.Event); err != nil {
		return err
	}
	if err := a.produce("summary", images.Summary); err != nil {
		return err
	}
	e, c := a.c.live[a.featureRel(a.eventRel)], a.c.live[a.featureRel(a.summaryRel)]
	switch workflow.CompareManualCheckpoint(images, a.slug, e.data, c.data, e.present, c.present) {
	case workflow.ManualCheckpointAdvanced:
		return refuseRole(CodeCheckpointAdvanced, a.featureRel(a.summaryRel), "a later producer observation replaced the checkpoint's derived pair")
	case workflow.ManualCheckpointInconsistent:
		field := a.featureRel(a.eventRel)
		if e.present && !c.present {
			field = a.featureRel(a.summaryRel)
		}
		return refuseRole(CodeCheckpointInconsistent, field, "the derived pair does not match the checkpoint over the current inputs")
	}
	index := a.renderIndex(s)
	if err := a.produce("index", index); err != nil {
		return err
	}
	if live := a.c.live[relIndex]; !live.present || !bytes.Equal(live.data, index) {
		return refuseRole(CodeCheckpointInconsistent, relIndex, "the derived feature index does not match the current statuses")
	}
	return nil
}
