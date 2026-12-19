package bindingcorrect

import (
	"os"
	"strings"

	"github.com/tesseracode/tesserapatch/internal/receiptpub"
	"github.com/tesseracode/tesserapatch/internal/recipeinventory"
	"github.com/tesseracode/tesserapatch/internal/recipereceipt"
	"github.com/tesseracode/tesserapatch/internal/store"
)

// Options is one assessment request. ArgCount is the number of
// positional arguments the caller received.
type Options struct {
	Path            string
	Slug            string
	ArgCount        int
	AcceptPlan      string
	DiscardPlan     string
	discardReviewed string
}

// testHookBeforeRecheck runs after the decision and before the final
// drift recheck (tests only).
var testHookBeforeRecheck func()

// testHookReceipt observes the encoded proposed receipt (tests only).
var testHookReceipt func(image []byte)

// assessment is one run's state. Everything it decides from was read
// through capture c.
type assessment struct {
	c    *capture
	slug string

	ev map[string]*evidence
	// Non-nil only for ordinary correction assessments. Fix each parent's
	// policy before checkParents can populate the shared evidence cache.
	nativeOnly map[string]bool
	proofs     *parentProofs
	issues     []issue
	fatal      error
	historyErr error

	trailersRead bool
	trailers     []recipereceipt.TrailerCommit
	trailersErr  error

	wsBindings      []recipeinventory.Binding
	modes           map[string]uint32
	publication     *publication
	discardReviewed string
	// bindingOnly loads raw binding evidence only (C3 readers): no
	// patch-id, recipe validation, landing selection or proof.
	bindingOnly bool
}

// Run previews one feature or executes an explicitly reviewed publication
// or discard request. Preview never writes.
func Run(opts Options) Report {
	if opts.AcceptPlan != "" || opts.DiscardPlan != "" {
		return mutate(opts, nil)
	}
	return assess(opts)
}

func assess(opts Options) Report {
	rep := Report{Schema: Schema, SchemaVersion: SchemaVersion}
	if err := checkRequest(opts); err != nil {
		return blockedReport(rep, err)
	}
	rep.Feature = opts.Slug
	if !hostSupported {
		return blockedReport(rep, newRefusal(recipereceipt.CodeWorkspaceUnsafe, recipereceipt.ExitPolicy,
			"this host's native snapshot (recipeinventory) is not qualified, so binding-correction assessment is limited to Linux and macOS (OL-D114)"))
	}
	c, err := discover(opts.Path)
	if err != nil {
		return blockedReport(rep, err)
	}
	defer c.close()
	return assessCaptured(opts, c)
}

// The caller owns the capture. Reconstruction must use the same pinned
// workspace, cached subject bytes and proof budget as its discard review.
func assessCaptured(opts Options, c *capture) Report {
	rep := Report{Schema: Schema, SchemaVersion: SchemaVersion, Feature: opts.Slug}
	a := &assessment{c: c, slug: opts.Slug, ev: map[string]*evidence{}, discardReviewed: opts.discardReviewed}
	out, err := a.run(rep)
	rep.HeadCommit = c.head
	if c.head != "" {
		rep.ObjectFormat = c.repo.ObjectFormat()
	}
	if testHookBeforeRecheck != nil {
		testHookBeforeRecheck()
	}
	if rerr := c.recheck(); rerr != nil {
		return blockedReport(rep, rerr)
	}
	if a.proofs != nil {
		for _, pub := range a.proofs.slots {
			if err := pub.recheck(); err != nil {
				return blockedReport(rep, newRefusal(CodeStalePlan, recipereceipt.ExitPolicy, "parent %s: %v", pub.slot.Slug, err))
			}
		}
	}
	if a.publication != nil {
		if rerr := a.publication.recheck(); rerr != nil {
			return blockedReport(rep, rerr)
		}
	}
	if err != nil {
		return blockedReport(rep, err)
	}
	return out
}

// checkRequest: exactly one argument (usage, exit 1), then a canonical
// slug (exit 2), before any store or Git access.
func checkRequest(opts Options) error {
	if opts.ArgCount != 1 {
		return &recipereceipt.Refusal{Code: recipereceipt.CodeUsage, Exit: recipereceipt.ExitIO,
			Detail: "expected exactly one feature slug"}
	}
	if s, err := recipereceipt.CanonicalSlug(opts.Slug); err != nil || s != opts.Slug {
		return &recipereceipt.Refusal{Code: recipereceipt.CodeSlugInvalid, Exit: recipereceipt.ExitPolicy,
			Detail: "the feature argument is not a canonical slug"}
	}
	return nil
}

// run performs every stage whose prerequisites hold and collects every
// independently established blocker. A returned error is fatal: only
// it is reported.
func (a *assessment) run(rep Report) (Report, error) {
	c := a.c
	// The landing proof's private scratch must be creatable outside the
	// repository; refuse before anything is created anywhere.
	if _, err := c.repo.ScratchParent(); err != nil {
		return rep, err
	}
	head, err := c.repo.HeadCommit()
	if err != nil {
		return rep, err
	}
	c.head = head
	rep.HeadCommit, rep.ObjectFormat = c.head, c.repo.ObjectFormat()
	if a.historyErr = c.repo.CheckHistory(); a.historyErr != nil {
		a.issues = append(a.issues, issueOf("history", a.historyErr))
	}

	a.nativeOnly = make(map[string]bool)
	sub := a.evidenceOf(a.slug, true)
	if a.fatal != nil {
		return rep, a.fatal
	}
	if sub.missing {
		lanes, err := c.probeLanes([]string{a.slug})
		if err != nil {
			return rep, err
		}
		a.issues = append(a.issues, lanes...)
		return a.finish(rep, sub, nil, nil, nil, nil, nil)
	}

	var live, bindable []store.Dependency
	var closure []string
	if sub.statusOK {
		live = a.liveEdges(sub)
		a.checkClosure(sub, live)
		if a.fatal == nil && sub.entry != nil {
			closure = a.replacementClosure(sub, live)
		}
	}
	slugs := []string{a.slug}
	listed := map[string]bool{a.slug: true}
	for _, d := range live {
		if !listed[d.Slug] {
			listed[d.Slug] = true
			slugs = append(slugs, d.Slug)
		}
	}
	for _, s := range closure {
		a.nativeOnly[s] = true
		if !listed[s] {
			listed[s] = true
			slugs = append(slugs, s)
		}
	}
	a.proofs = &parentProofs{active: map[string]bool{a.slug: true}, members: listed, completed: make(map[string]parentIdentity)}
	lanes, err := c.probeLanes(slugs)
	if err != nil {
		return rep, err
	}
	a.issues = append(a.issues, lanes...)
	if a.fatal == nil {
		bindable = a.checkParents(live)
	}
	var stmts []statement
	if a.fatal == nil && sub.entry != nil && sub.statusOK {
		stmts = a.checkSubstitution(sub, live)
	}
	if a.fatal == nil {
		a.checkReplacements(closure, live)
	}
	if a.fatal == nil && sub.statusOK {
		a.checkSupersession(sub, live, closure)
	}
	var slot *liveRead
	if a.fatal == nil && sub.entry != nil {
		rel, err := recipereceipt.CorrectionSlotPath(uint64(sub.entry.Generation))
		if err == nil {
			r, pub, rerr := inspectPublication(c.root, a.slug, featureRel(a.slug, rel))
			if rerr != nil {
				a.globalErr("slot", rerr)
			}
			if pub != nil {
				slot = &r
				a.publication = pub
			}
		}
	}
	var diag *Diagnostic
	var deps *Dependents
	if a.fatal == nil {
		diag = a.diagnose(sub)
	}
	if a.fatal == nil {
		deps = a.dependents(sub)
	}
	if a.fatal != nil {
		return rep, a.fatal
	}
	return a.finish(rep, sub, live, bindable, stmts, slot, &reportExtras{diag: diag, deps: deps})
}

type reportExtras struct {
	diag *Diagnostic
	deps *Dependents
}

// finish binds every identity once, fills the report and decides.
func (a *assessment) finish(rep Report, sub *evidence, live, bindable []store.Dependency, stmts []statement, slot *liveRead, x *reportExtras) (Report, error) {
	if err := a.bindModes(); err != nil {
		return rep, err
	}
	rep.Unknowns = unknownFacts
	rep.LaneDiagnostics = a.c.laneDiagnostics
	issues := append(append([]issue{}, sub.issues...), a.issues...)

	if e := sub.entry; e != nil {
		rep.Subject = &SubjectView{
			Manifest:               a.identity(featureRel(sub.slug, relManifest)),
			Entry:                  Digest{SHA256: sub.subj.EntryRaw.SHA256, Length: sub.subj.EntryRaw.Length},
			Generation:             uint64(e.Generation),
			GenerationID:           e.GenerationID,
			RecomputedGenerationID: sub.recomputed,
			GenerationIDMatch:      e.GenerationID == sub.recomputed,
		}
		rep.Patch = &PatchView{Canonical: a.identity(featureRel(sub.slug, relPatch)), PatchID: sub.patchID, EffectsSHA256: sub.effectsSHA, Paths: sub.paths, ScopeNotes: sub.scopeNotes}
		rep.Base = &BaseView{
			BaseCommit: e.BaseCommit, ApplyBaseCommit: sub.status.Apply.BaseCommit,
			Upper:          Upper{Kind: e.Upper.Kind, Ref: e.Upper.Ref, Commit: e.Upper.Commit},
			HistoricalOnly: []string{"upper.kind", "upper.ref", "upper.commit ancestry"},
		}
		rep.OldBindings = &OldBindings{RecipeSHA256: e.RecipeSHA256, Dependencies: oldRows(e)}
	}
	var parents []ParentRow
	for _, d := range bindable {
		parents = append(parents, a.parentRow(d))
	}
	var stmtRows []StatementRow
	for _, s := range stmts {
		stmtRows = append(stmtRows, StatementRow{Parent: s.parent, File: a.identity(s.rel)})
	}
	if sub.recipeRead {
		rep.ProposedBindings = &ProposedBindings{
			Recipe:     a.identity(featureRel(sub.slug, relRecipe)),
			Parents:    append([]ParentRow{}, parents...),
			Statements: append([]StatementRow{}, stmtRows...),
		}
		if sub.statusOK {
			sha, err := dependsOnDigest(sub)
			if err != nil {
				issues = append(issues, issueOf("depends_on", err))
			}
			rep.ProposedBindings.DependsOnSHA256 = sha
		}
	}
	if sub.landing != nil {
		rep.Landing = &LandingView{
			Commit: sub.landing.OID, Parent: sub.parent, ParentTree: sub.parentTree,
			Trailers: Trailers{
				Feature: sub.slug, PatchSHA256: sub.landing.PatchSHA256[0],
				RecipeSHA256: sub.landing.RecipeSHA256[0], BaseCommit: sub.landing.BaseCommit[0],
			},
			BlobSetSHA256: sub.blobSetSHA,
		}
		if sub.parent != "" {
			rep.Landing.Baselines = baselines(sub)
		}
	}
	rep.NotEvaluated = []string{}
	for _, name := range recipereceipt.CorrectionCheckNames() {
		rep.ProofScope = append(rep.ProofScope, CheckView{Name: name, Result: sub.checks[name]})
		if sub.checks[name] == resultNotEvaluated {
			rep.NotEvaluated = append(rep.NotEvaluated, name)
		}
	}
	if x != nil {
		rep.Diagnostic, rep.Dependents = x.diag, x.deps
	}
	var slotRel string
	if sub.entry != nil {
		if rel, err := recipereceipt.CorrectionSlotPath(uint64(sub.entry.Generation)); err == nil {
			slotRel = featureRel(sub.slug, rel)
			rep.Slot = &SlotView{Path: slotRel, State: SlotUnreadable}
			if slot != nil && slot.present {
				rep.Slot.Mode = uint32(a.publication.state.Final.Mode)
			}
		}
	}

	// The subject's own findings decide P's receipt; an unavailable
	// dependents inventory blocks only a new publication (A10 Q5).
	var own, inventory []issue
	for _, is := range issues {
		if is.code == CodeStateIneligible && a.publication != nil && a.publication.state.Final != nil {
			rep.AdmissionDiagnostics = append(rep.AdmissionDiagnostics, is.blocker())
		} else if is.code == CodeDependentsUnavailable {
			inventory = append(inventory, is)
		} else {
			own = append(own, is)
		}
	}
	issues = append(append([]issue{}, own...), inventory...)
	depsComplete := rep.Dependents != nil && rep.Dependents.State == DependentsComplete
	decide := func() {
		if a.publication != nil && a.publication.failure != nil {
			rep.Slot.State, rep.Slot.Detail = SlotInvalid, a.publication.failure.Error()
			return
		}
		if len(own) > 0 {
			state, detail, is := slotShape(sub, *slot)
			rep.Slot.State, rep.Slot.Detail = state, detail
			if is != nil {
				issues = append(issues, *is)
			}
			return
		}
		if sub.entry.RecipeSHA256 == sub.recipeSHA && rowsEqual(oldRows(sub.entry), a.proposedRows(live)) {
			state, detail, is := slotShape(sub, *slot)
			rep.Slot.State, rep.Slot.Detail = state, detail
			switch {
			case is != nil:
				issues = append(issues, *is)
			case state == SlotPresent:
				rep.Slot.State = SlotCompeting
				issues = append(issues, issue{code: recipereceipt.CodeBindingConflict, field: "slot", exit: recipereceipt.ExitPolicy,
					detail: "the slot " + strings.TrimSuffix(detail, "; not compared with a proposal") + " although the recorded bindings already equal the proposal"})
			case depsComplete:
				rep.Result, rep.Note = ResultNotNeeded, noteNotNeeded
			}
			return
		}
		receipt, id, image, err := a.buildReceipt(sub, parents, stmtRows)
		if err != nil {
			issues = append(issues, issueOf("receipt", err))
			return
		}
		if testHookReceipt != nil {
			testHookReceipt(image)
		}
		rep.ProposedBindings.InputsSHA256 = receipt.InputsSHA256
		rep.ReceiptID = id
		state, detail, is := slotState(sub, *slot, image)
		rep.Slot.State, rep.Slot.Detail = state, detail
		switch {
		case is != nil:
			issues = append(issues, *is)
		case state == SlotIdentical:
			// An installed identical final is P's own receipt; the
			// inventory stays a diagnostic beside it.
			rep.Result, rep.Note = ResultAlreadyPublished, notePublished
			if rep.Dependents != nil {
				rep.Dependents.Findings = blockersOf(inventory)
			}
			issues = own
		case depsComplete:
			rep.Result, rep.Note = ResultEligible, noteEligible
			rep.WriteSet = []string{slotRel, LaneDir(sub.slug)}
		}
		if rep.Result == ResultEligible || rep.Result == ResultAlreadyPublished {
			planID, err := a.buildPlan(id, rep.Dependents)
			if err != nil {
				issues = append(issues, issueOf("plan", err))
				return
			}
			rep.PlanID = planID
			rep.proposal = a.publication.proposal(planID, id, image, receipt.InputsSHA256)
			if a.discardReviewed != "" && a.publication.state.Journal != nil &&
				a.discardReviewed == "bc_"+a.publication.state.Journal.ContextDigest+"."+id {
				rep.proposal.request.ContextDigest = a.publication.state.Journal.ContextDigest
				rep.PlanID = a.discardReviewed
			}
			if err := rep.proposal.checkReviewedState(); err != nil {
				issues = append(issues, issueOf("publication", err))
			}
		}
	}
	if sub.entry != nil && slot != nil && rep.Slot != nil {
		decide()
	}
	if a.publication != nil {
		rep.Publication = &PublicationView{State: string(a.publication.state.Kind)}
		switch a.publication.state.Kind {
		case receiptpub.StatePending:
			rep.Publication.Detail = "Resume through --accept still requires the original plan and fresh full proof. " + discardDirection +
				" If the stage is absent, its exact bytes must be independently reconstructed or the journal preserved for manual investigation."
		case receiptpub.StateConflict:
			rep.Publication.Detail = unprovedDirection
		}
		if rep.proposal != nil && a.publication.state.Final != nil {
			rep.Publication.CleanupPlanID = rep.proposal.cleanupPlanID()
		}
		if rep.proposal != nil && a.publication.state.Journal != nil && rep.Result == ResultAlreadyPublished {
			// Post-final cleanup binds P's proof, not obsolete admission
			// context. The original plan remains journal evidence only.
			rep.PlanID = "bc_" + a.publication.state.Journal.ContextDigest + "." + rep.ReceiptID
		}
	}

	rep.Blockers = []Blocker{}
	seen := map[issue]bool{}
	exit := 0
	for _, is := range issues {
		if seen[is] {
			continue
		}
		seen[is] = true
		rep.Blockers = append(rep.Blockers, is.blocker())
		if is.exit == recipereceipt.ExitIO {
			exit = recipereceipt.ExitIO
		} else if exit == 0 {
			exit = recipereceipt.ExitPolicy
		}
	}
	rep.Blockers = sortBlockers(rep.Blockers)
	if len(rep.Blockers) > 0 || rep.Result == "" {
		rep.Result, rep.Note, rep.ReceiptID, rep.PlanID, rep.WriteSet = ResultBlocked, "", "", "", nil
		if exit == 0 {
			exit = recipereceipt.ExitPolicy
		}
		rep.Exit = exit
	}
	if rep.Exit == 0 && rep.proposal != nil {
		err := withPublicationRoot(a.c.root, func(root *os.Root) error {
			return receiptpub.Qualify(root, a.publication.slot)
		})
		rep.PublicationSupported = err == nil
		if err != nil {
			rep.Publication.Detail = err.Error()
		}
	}
	return rep, nil
}

// blockersOf reports issues as unique, sorted blockers.
func blockersOf(issues []issue) []Blocker {
	out := []Blocker{}
	seen := map[issue]bool{}
	for _, is := range issues {
		if !seen[is] {
			seen[is] = true
			out = append(out, is.blocker())
		}
	}
	return sortBlockers(out)
}
