package bindingcorrect

import (
	"os"
	"reflect"

	"github.com/tesseracode/tesserapatch/internal/receiptpub"
	"github.com/tesseracode/tesserapatch/internal/recipeinventory"
	"github.com/tesseracode/tesserapatch/internal/recipereceipt"
)

const discardDirection = "Preserve evidence before deliberate discard. Only --discard-prepared with the original reviewed plan can clear proved-owned prepared evidence with an absent final; it does not accept a receipt or establish current eligibility."

const unprovedDirection = "Preserve every entry for manual investigation; do not remove a lane by name. A stage or temp without a complete matching journal may be an interrupted operation, but its ownership is unproved. Repeated preview, --accept and --discard-prepared cannot clear unproved residue."

type discardObservation struct {
	evidence receiptpub.PreparedCorrection
	bindings []recipeinventory.Binding
}

// testHookReconstruction brackets missing-stage reconstruction (tests only).
var testHookReconstruction func(enter bool)

// assessDiscard proves only the old request's subject and owned pending
// evidence. Today's recipe, landing proof and admission are not discard
// authority. Nothing from this path can authorize Resume or Cleanup.
func assessDiscard(opts Options) (rep Report) {
	rep = Report{Schema: Schema, SchemaVersion: SchemaVersion, Feature: opts.Slug,
		Unknowns: unknownFacts, Blockers: []Blocker{}, NotEvaluated: recipereceipt.CorrectionCheckNames()}
	fail := func(err error) Report {
		rep = blockedReport(rep, err)
		rep.Publication = &PublicationView{Detail: discardDirection + " " + unprovedDirection}
		return rep
	}
	if err := checkRequest(opts); err != nil {
		return fail(err)
	}
	context, id, err := recipereceipt.ParseCorrectionPlanID(opts.discardReviewed)
	if err != nil {
		return fail(newRefusal(recipereceipt.CodeUsage, recipereceipt.ExitIO, "%s", err))
	}
	if !hostSupported {
		return fail(newRefusal(recipereceipt.CodeWorkspaceUnsafe, recipereceipt.ExitPolicy, "discard assessment requires a qualified Linux or macOS snapshot"))
	}
	c, err := discover(opts.Path)
	if err != nil {
		return fail(err)
	}
	defer c.close()
	if _, err := c.repo.ScratchParent(); err != nil {
		return fail(err)
	}
	a := &assessment{c: c, slug: opts.Slug}
	sub := &evidence{slug: opts.Slug, subject: true}
	a.loadStatus(sub)
	if sub.statusOK {
		a.loadManifest(sub)
	}
	if a.fatal != nil {
		return fail(a.fatal)
	}
	for _, is := range sub.issues {
		if is.code != CodeStateIneligible {
			return fail(newRefusal(is.code, is.exit, "%s: %s", is.field, is.detail))
		}
	}
	if sub.entry == nil || !sub.statusOK {
		return fail(newRefusal(recipereceipt.CodeSubjectAbsent, recipereceipt.ExitPolicy, "discard cannot strictly select the current subject"))
	}
	lanes, err := c.probeLanes([]string{opts.Slug})
	if err != nil {
		return fail(err)
	}
	for _, is := range lanes {
		return fail(newRefusal(is.code, is.exit, "%s: %s", is.field, is.detail))
	}
	final, err := recipereceipt.CorrectionSlotPath(sub.subj.Generation)
	if err != nil {
		return fail(err)
	}
	p := &publication{root: c.root, slot: receiptpub.Slot{Slug: opts.Slug,
		Kind: string(recipereceipt.KindSameByteBindingCorrection), LaneRel: LaneDir(opts.Slug), FinalRel: featureRel(opts.Slug, final)}}
	read := func() (out receiptpub.PreparedCorrection, err error) {
		err = withPublicationRoot(c.root, func(root *os.Root) error {
			out, err = receiptpub.ReadPreparedCorrection(root, p.slot, receiptpub.Expect{ReceiptID: id, Mode: FinalMode})
			return err
		})
		return out, publicationError(err)
	}
	owned, err := read()
	if err != nil {
		return fail(err)
	}
	p.state = owned.State
	if p.state.Journal.ContextDigest != context {
		return fail(newRefusal(CodeStalePlan, recipereceipt.ExitPolicy, "discard requires the original reviewed context and receipt ID, not a new assessment plan"))
	}
	// Only the ownership inputs bind successive discard reviews. The full
	// proof may extend this snapshot, but does not grant discard authority.
	if err := a.bindModes(); err != nil {
		return fail(err)
	}
	image := owned.Stage
	if !owned.State.StagePresent {
		// The journal binds a digest, not recoverable receipt bytes. Keep
		// the former full-proof route only when it reproduces the old image.
		if testHookReconstruction != nil {
			testHookReconstruction(true)
		}
		c.laneDiagnostics = nil // The full proof repeats the lane inventory.
		again := assessCaptured(opts, c)
		if testHookReconstruction != nil {
			testHookReconstruction(false)
		}
		for _, b := range again.Blockers {
			if b.Code == string(recipereceipt.CodeLimitExceeded) {
				return fail(newRefusal(recipereceipt.CodeLimitExceeded, recipereceipt.ExitPolicy,
					"exact original receipt reconstruction reached a fixed bound: %s; preserve journal and current inputs for manual investigation", b.Detail))
			}
		}
		if again.Exit != 0 || again.proposal == nil {
			return fail(newRefusal(recipereceipt.CodeRecoveryConflict, recipereceipt.ExitPolicy,
				"owned stage is absent and the exact original receipt cannot be reconstructed: %v; preserve journal and current inputs for manual investigation; no slot-only discard is available", again.Blockers))
		}
		image = again.proposal.request.Final
	}
	if err := c.budget.Charge(int64(len(image))); err != nil {
		return fail(err)
	}
	correction, actualID, err := recipereceipt.DecodeCorrectionAt(opts.Slug, sub.subj.Generation, image)
	if err != nil {
		return fail(err)
	}
	if actualID != id || correction.ObjectFormat != c.repo.ObjectFormat() ||
		correction.Entry != sub.subj.EntryRaw || correction.GenerationID != sub.entry.GenerationID ||
		correction.RecomputedGenerationID != sub.recomputed {
		return fail(newRefusal(recipereceipt.CodeBindingConflict, recipereceipt.ExitPolicy, "prepared correction is not the original reviewed receipt for the exact current subject entry"))
	}
	inputs, err := recipereceipt.CorrectionInputsDigest(correction)
	if err != nil {
		return fail(err)
	}
	proposed := p.proposal(opts.discardReviewed, actualID, image, inputs)
	if err := proposed.checkReviewedState(); err != nil {
		return fail(err)
	}
	if err := c.recheck(); err != nil {
		return fail(err)
	}
	again, err := read()
	if err != nil {
		return fail(err)
	}
	if !reflect.DeepEqual(owned, again) {
		return fail(newRefusal(CodeStalePlan, recipereceipt.ExitPolicy, "owned prepared evidence changed during discard review"))
	}
	proposed.discard = &discardObservation{evidence: owned, bindings: a.planBindings()}
	rep.proposal, rep.PlanID, rep.ReceiptID = proposed, opts.discardReviewed, actualID
	rep.ObjectFormat = c.repo.ObjectFormat()
	rep.Slot = &SlotView{Path: p.slot.FinalRel, State: SlotAbsent}
	rep.Publication = &PublicationView{State: string(p.state.Kind), Detail: discardDirection}
	rep.LaneDiagnostics = c.laneDiagnostics
	return rep
}

func checkDiscardReview(original *proposal, rep Report) error {
	if rep.proposal == nil || original == nil || original.discard == nil ||
		!reflect.DeepEqual(original.request, rep.proposal.request) ||
		!reflect.DeepEqual(original.discard, rep.proposal.discard) || original.root != rep.proposal.root {
		return newRefusal(CodeStalePlan, recipereceipt.ExitPolicy, "discard subject or owned evidence changed between reviews; preserve evidence")
	}
	return nil
}
