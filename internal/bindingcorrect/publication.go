package bindingcorrect

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"

	"github.com/tesseracode/tesserapatch/internal/candidatelock"
	"github.com/tesseracode/tesserapatch/internal/intentlock"
	"github.com/tesseracode/tesserapatch/internal/receiptpub"
	"github.com/tesseracode/tesserapatch/internal/recipereceipt"
)

// FinalMode matches native artifact writes. Equality always includes mode.
const FinalMode = 0o644

type publication struct {
	root    string
	slot    receiptpub.Slot
	state   receiptpub.State
	failure error
}

type proposal struct {
	*publication
	request receiptpub.Request
	discard *discardObservation
}

func publicationError(err error) error {
	if err == nil {
		return nil
	}
	code, exit := recipereceipt.CodeWorkspaceUnsafe, recipereceipt.ExitIO
	var pub *receiptpub.Error
	var authority *intentlock.Error
	switch {
	case errors.As(err, &pub):
		code, exit = recipereceipt.Code(pub.Code), pub.Exit()
		if pub.Code == receiptpub.CodeEnvelopeInvalid {
			code = recipereceipt.CodeBindingMalformed
		}
	case errors.As(err, &authority):
		code, exit = recipereceipt.Code(authority.Code), recipereceipt.ExitPolicy
	default:
		if _, ok := recipereceipt.AsRefusal(err); ok {
			return err
		}
		var lock *candidatelock.Error
		if errors.As(err, &lock) {
			code, exit = recipereceipt.Code(lock.Code), recipereceipt.ExitPolicy
		}
	}
	return newRefusal(code, exit, "%s", err)
}

func inspectPublication(root, slug, final string) (liveRead, *publication, error) {
	p := &publication{root: root, slot: receiptpub.Slot{
		Slug: slug, Kind: string(recipereceipt.KindSameByteBindingCorrection), LaneRel: LaneDir(slug), FinalRel: final,
	}}
	handle, err := os.OpenRoot(root)
	if err != nil {
		return liveRead{}, nil, publicationError(err)
	}
	defer handle.Close()
	p.state, err = receiptpub.Inspect(handle, p.slot)
	if err != nil {
		return liveRead{}, nil, publicationError(err)
	}
	if p.state.Kind == receiptpub.StateConflict {
		code := recipereceipt.CodeRecoveryConflict
		if p.state.Reason == receiptpub.ReasonOversize {
			code = recipereceipt.CodeLimitExceeded
		}
		p.failure = newRefusal(code, recipereceipt.ExitPolicy,
			"%s: %s; preserve evidence", p.state.Reason, p.state.Detail)
		return liveRead{present: p.state.Final != nil}, p, p.failure
	}
	r := liveRead{}
	if p.state.Final != nil {
		v, err := receiptpub.ValidateFinal(handle, p.slot, receiptpub.Expect{ReceiptID: p.state.Final.ReceiptID, Mode: FinalMode})
		if err != nil {
			p.failure = publicationError(err)
			return liveRead{present: true}, p, p.failure
		}
		r.present, r.data = true, v.Final
	}
	return r, p, nil
}

func (p *publication) recheck() error {
	root, err := os.OpenRoot(p.root)
	if err != nil {
		return publicationError(err)
	}
	defer root.Close()
	state, err := receiptpub.Inspect(root, p.slot)
	if err != nil {
		return publicationError(err)
	}
	if !reflect.DeepEqual(state, p.state) {
		return newRefusal(CodeStalePlan, recipereceipt.ExitPolicy, "receipt publication state changed during assessment")
	}
	return nil
}

func (p *publication) proposal(plan, id string, image []byte, inputs string) *proposal {
	return &proposal{publication: p, request: receiptpub.Request{
		Slug: p.slot.Slug, Kind: p.slot.Kind, ReceiptID: id, LaneRel: p.slot.LaneRel, FinalRel: p.slot.FinalRel,
		Final: image, FinalMode: FinalMode, ContextDigest: strings.TrimPrefix(strings.SplitN(plan, ".", 2)[0], "bc_"),
		Inputs: []receiptpub.Input{{Name: "bindings", SHA256: inputs}},
	}}
}

func (p *proposal) checkReviewedState() error {
	if p.state.Kind != receiptpub.StatePending {
		return nil
	}
	j, r := p.state.Journal, p.request
	if j == nil || j.Kind != r.Kind || j.Feature != r.Slug || j.ReceiptID != r.ReceiptID ||
		j.Lane != r.LaneRel || j.FinalPath != r.FinalRel || j.FinalMode != r.FinalMode ||
		j.FinalSHA256 != recipereceipt.DigestOf(r.Final).SHA256 || j.FinalLength != uint64(len(r.Final)) ||
		j.ContextDigest != r.ContextDigest || !reflect.DeepEqual(j.Inputs, r.Inputs) {
		return newRefusal(CodeStalePlan, recipereceipt.ExitPolicy, "prepared journal differs from the exact reviewed request; preserve evidence")
	}
	return nil
}

func checkPlan(rep Report, plan string, discard bool) error {
	if !strings.HasPrefix(plan, "bc_") || len(plan) != 135 || plan[67:71] != ".ir_" ||
		!lowerHex(plan[3:67], 64) || !lowerHex(plan[71:], 64) {
		return newRefusal(recipereceipt.CodeUsage, recipereceipt.ExitIO, "plan ID must be bc_<64 lowercase hex>.ir_<64 lowercase hex>")
	}
	if rep.Exit != 0 || rep.proposal == nil {
		return newRefusal(CodeStalePlan, recipereceipt.ExitPolicy, "the fresh full assessment does not authorize publication")
	}
	if plan != rep.PlanID && !(!discard && cleanupRequested(rep, plan)) {
		return newRefusal(CodeStalePlan, recipereceipt.ExitPolicy, "the supplied plan ID differs from the fresh assessment")
	}
	if discard && rep.proposal.state.Kind != receiptpub.StatePending {
		return newRefusal(recipereceipt.CodeRecoveryConflict, recipereceipt.ExitPolicy, "discard requires proved-owned prepared evidence and an absent final")
	}
	return nil
}

func (p *proposal) cleanupPlanID() string {
	context := "tpatch.binding-correction-cleanup/v1\x00" + p.request.ReceiptID +
		"\x00" + recipereceipt.DigestOf(p.request.Final).SHA256 + "\x000644"
	return "bc_" + recipereceipt.DigestOf([]byte(context)).SHA256 + "." + p.request.ReceiptID
}

func cleanupRequested(rep Report, plan string) bool {
	return rep.Publication != nil && rep.Publication.CleanupPlanID != "" && plan == rep.Publication.CleanupPlanID
}

// mutate reviews before any write-producing lock, then repeats the review
// under continuous workspace, feature and worktree holds. Discard reviews
// only old owned evidence; publication requires the full current proof.
func mutate(opts Options, afterLock func(string)) (rep Report) {
	plan, discard := opts.AcceptPlan, opts.DiscardPlan != ""
	if discard {
		plan = opts.DiscardPlan
	}
	if opts.AcceptPlan != "" && opts.DiscardPlan != "" {
		return blockedReport(Report{Schema: Schema, SchemaVersion: SchemaVersion}, newRefusal(recipereceipt.CodeUsage, recipereceipt.ExitIO, "--accept and --discard-prepared are mutually exclusive"))
	}
	opts.AcceptPlan, opts.DiscardPlan = "", ""
	review := assess
	if discard {
		opts.discardReviewed = plan
		review = assessDiscard
	}
	rep = review(opts)
	if rep.Exit != 0 {
		return rep
	}
	if err := checkPlan(rep, plan, discard); err != nil {
		return blockedReport(rep, err)
	}
	p := rep.proposal
	original := p
	checkReview := func(rep Report) error {
		if err := checkPlan(rep, plan, discard); err != nil {
			return err
		}
		if discard {
			return checkDiscardReview(original, rep)
		}
		return nil
	}
	if !discard && p.state.Kind == receiptpub.StatePublished && !cleanupRequested(rep, plan) {
		rep.Publication.Outcome = string(receiptpub.OutcomeNoOp)
		return rep
	}
	err := withPublicationRoot(p.root, func(root *os.Root) error {
		return receiptpub.Qualify(root, p.slot)
	})
	if err != nil {
		return blockedReport(rep, publicationError(err))
	}
	authority, err := intentlock.Acquire(p.root)
	if err != nil {
		return blockedReport(rep, publicationError(err))
	}
	defer func() {
		if err := authority.Release(); err != nil {
			rep = failedPublication(rep, err, discard)
		}
	}()
	// Refuse contention/drift before creating native lock files.
	if afterLock != nil {
		afterLock("workspace")
	}
	rep = review(opts)
	if rep.Exit != 0 {
		return rep
	}
	if err := checkReview(rep); err != nil {
		return blockedReport(rep, err)
	}
	if !discard && rep.proposal.state.Kind == receiptpub.StatePublished && !cleanupRequested(rep, plan) {
		rep.Publication.Outcome = string(receiptpub.OutcomeNoOp)
		return rep
	}
	for _, rel := range []string{".tpatch/locks/reconcile/" + p.slot.Slug + ".lock", ".tpatch/locks/worktree-mutation.lock"} {
		lock, err := candidatelock.TryAcquire(filepath.Join(p.root, filepath.FromSlash(rel)))
		if err != nil {
			return failedPublication(rep, err, discard)
		}
		defer func() {
			if err := lock.Release(); err != nil {
				rep = failedPublication(rep, err, discard)
			}
		}()
	}
	if afterLock != nil {
		afterLock("native")
	}
	rep = review(opts)
	if rep.Exit != 0 {
		return rep
	}
	if err := checkReview(rep); err != nil {
		return blockedReport(rep, err)
	}
	p = rep.proposal
	err = authority.WithRoot(func(root *os.Root) error {
		if err := authority.ValidateOriginalPath(false); err != nil {
			return err
		}
		revalidate := func(point receiptpub.Check) error {
			if err := authority.ValidateOriginalPath(point == receiptpub.CheckAfterInstall); err != nil {
				return err
			}
			again := assess(opts)
			if again.Exit != 0 || again.proposal == nil {
				return newRefusal(CodeStalePlan, recipereceipt.ExitPolicy, "full revalidation refused: %v", again.Blockers)
			}
			if !reflect.DeepEqual(again.proposal.request, p.request) {
				return newRefusal(CodeStalePlan, recipereceipt.ExitPolicy, "reviewed identities changed under the holds")
			}
			return nil
		}
		if discard {
			if afterLock != nil {
				afterLock("before-discard")
			}
			again := review(opts)
			if again.Exit != 0 {
				rep = again
				return newRefusal(CodeStalePlan, recipereceipt.ExitPolicy, "discard recheck refused: %v", again.Blockers)
			}
			if err := checkReview(again); err != nil {
				return err
			}
			if err := authority.ValidateOriginalPath(false); err != nil {
				return err
			}
			if afterLock != nil {
				afterLock("after-discard-review")
			}
			if err := receiptpub.DiscardPreparedCorrection(root, p.request, original.discard.evidence); err != nil {
				return err
			}
			rep.Result, rep.Note = ResultDiscarded, "only proved-owned prepublication evidence discarded; no receipt accepted, no current eligibility established"
			rep.PublicationSupported = true
			rep.Publication.Outcome = "discarded-prepared"
			return nil
		}
		if p.state.Kind == receiptpub.StatePostFinal || cleanupRequested(rep, plan) {
			result, err := receiptpub.Cleanup(root, p.slot, func(state receiptpub.State) error {
				if err := authority.ValidateOriginalPath(true); err != nil {
					return err
				}
				again := assess(opts)
				if again.Exit != 0 || again.proposal == nil || !bytes.Equal(again.proposal.request.Final, p.request.Final) {
					return newRefusal(CodeStalePlan, recipereceipt.ExitPolicy, "P-owned full recheck refused: %v", again.Blockers)
				}
				want := receiptpub.FinalIdentity{ReceiptID: p.request.ReceiptID, SHA256: recipereceipt.DigestOf(p.request.Final).SHA256, Length: uint64(len(p.request.Final)), Mode: FinalMode}
				if state.Final == nil || *state.Final != want {
					return newRefusal(CodeStalePlan, recipereceipt.ExitPolicy, "cleanup final identity does not match the reviewed receipt")
				}
				return nil
			})
			if err != nil {
				return err
			}
			rep.Result, rep.Note = ResultCleaned, "post-final cleanup completed; not another acceptance"
			rep.Publication.Outcome = string(result.Outcome)
			return nil
		}
		var result receiptpub.Result
		var err error
		if p.state.Kind == receiptpub.StatePending {
			result, err = receiptpub.Resume(root, p.request, revalidate)
		} else {
			result, err = receiptpub.Publish(root, p.request, revalidate)
		}
		if err != nil {
			return err
		}
		rep.Publication.Outcome = string(result.Outcome)
		if result.Outcome == receiptpub.OutcomeInstalled {
			rep.Result, rep.Note = ResultAccepted, "one immutable correction published; verify authority and historical evidence are unchanged"
		} else {
			rep.Result, rep.Note = ResultAlreadyPublished, "identical receipt already present; not another acceptance"
		}
		return nil
	})
	if err != nil {
		return failedPublication(rep, err, discard)
	}
	return rep
}

func withPublicationRoot(path string, fn func(*os.Root) error) error {
	root, err := os.OpenRoot(path)
	if err != nil {
		return err
	}
	return errors.Join(fn(root), root.Close())
}

func failedPublication(rep Report, err error, discard bool) Report {
	pub := rep.Publication
	proposal := rep.proposal
	rep = blockedReport(rep, publicationError(err))
	rep.Publication = pub
	if rep.Publication == nil {
		rep.Publication = &PublicationView{}
	}
	switch {
	case hasPublicationConflict(err):
		rep.Publication.Detail = "conflict: preserve evidence and inspect before any rerun"
	case discard && receiptpub.CodeOf(err) == receiptpub.CodeCleanupIncomplete:
		rep.Publication.Detail = "discard incomplete: preserve evidence; retry --discard-prepared with the original reviewed plan only if the exact old request can still be proved. If the stage is gone and its exact bytes cannot be reconstructed, preserve the journal for manual investigation; no slot-only discard is available"
	case receiptpub.CodeOf(err) == receiptpub.CodeCleanupIncomplete:
		rep.Publication.Detail = "cleanup-incomplete: inspect, then explicitly retry cleanup with --accept of the inspected plan; not acceptance"
		if proposal != nil {
			rep.Publication.CleanupPlanID = proposal.cleanupPlanID()
		}
	default:
		rep.Publication.Detail = fmt.Sprintf("publication refused or interrupted: %s; evidence is preserved", err)
	}
	return rep
}

func hasPublicationConflict(err error) bool {
	_, ok := receiptpub.ConflictOf(err)
	return ok
}
