package recipeassess

import (
	"github.com/tesseracode/tesserapatch/internal/intent"
	"github.com/tesseracode/tesserapatch/internal/recipereceipt"
	"github.com/tesseracode/tesserapatch/internal/store"
	"github.com/tesseracode/tesserapatch/internal/workflow"
)

// Options is one assessment request. ArgCount is the number of
// positional arguments the caller received; Manual is the --manual mode.
type Options struct {
	Path     string
	Slug     string
	Action   Action
	ArgCount int
	Manual   bool
}

// testHookBeforeRecheck runs after the decision and before the final
// drift recheck (tests only).
var testHookBeforeRecheck func()

// assessment is one run's state. Everything it decides from was read
// through capture c.
type assessment struct {
	c      *capture
	slug   string
	action Action
	manual bool

	featureNames []string
	recipeRaw    []byte
	recipe       *recipereceipt.Recipe
	vrec         *recipereceipt.ValidatedRecipe

	live, committed side
	modes           map[string]uint32
	recipeIdentity  recipereceipt.Identity
	terminal        bool

	eventRel, summaryRel string
	indexInputs          []indexInput

	base, baseSource string
	proofBase        *recipereceipt.ValidatedBase
	proof            *recipereceipt.ProofResult
	receipt          recipereceipt.Receipt
	receiptID        string
	result           string
	planID           string
}

// Run assesses one feature and returns its report. It never writes:
// there is no qualified publisher, so publication_supported is false.
func Run(opts Options) Report {
	rep := Report{SchemaVersion: SchemaVersion, Action: opts.Action, Origin: opts.Action.Origin()}
	if err := checkRequest(opts); err != nil {
		return blockedReport(rep, err)
	}
	rep.Feature = opts.Slug
	a := &assessment{slug: opts.Slug, action: opts.Action, manual: opts.Action == ActionAssess}
	a.eventRel, a.summaryRel = workflow.ManualCheckpointArtifacts()
	err := a.run(opts.Path)
	if a.c != nil {
		if testHookBeforeRecheck != nil {
			testHookBeforeRecheck()
		}
		if rerr := a.c.recheck(); rerr != nil {
			stale := rep
			stale.HeadCommit = a.c.head
			a.c.close()
			return blockedReport(stale, rerr)
		}
		a.c.close()
	}
	a.fill(&rep)
	if err != nil {
		return blockedReport(rep, err)
	}
	return a.success(rep)
}

// checkRequest is ladder row 1: exactly one argument, the mode the
// action requires (usage, exit 1), then a canonical slug (exit 2),
// before any store or Git access.
func checkRequest(opts Options) error {
	switch {
	case opts.Action != ActionAssess && opts.Action != ActionAdopt,
		opts.ArgCount != 1,
		opts.Action == ActionAssess && !opts.Manual,
		opts.Action == ActionAdopt && opts.Manual:
		return &recipereceipt.Refusal{Code: recipereceipt.CodeUsage, Exit: recipereceipt.ExitIO,
			Detail: "expected exactly one feature slug and the mode the action requires"}
	}
	if _, err := intent.CanonicalSlug(opts.Slug); err != nil {
		return &recipereceipt.Refusal{Code: recipereceipt.CodeSlugInvalid, Exit: recipereceipt.ExitPolicy,
			Detail: "the feature argument is not a canonical slug"}
	}
	return nil
}

func (a *assessment) run(path string) error {
	if !hostSupported {
		return newRefusal(recipereceipt.CodeWorkspaceUnsafe, recipereceipt.ExitPolicy,
			"this host's native snapshot is not qualified for assessment")
	}
	c, err := discover(path)
	if c != nil {
		a.c = c
	}
	if err != nil {
		return err
	}
	if err := a.rowTwo(); err != nil {
		return err
	}
	if err := a.rowsThreeFour(); err != nil {
		return err
	}
	if err := c.pinHead(); err != nil {
		return err
	}
	if err := a.rowFive(); err != nil {
		return err
	}
	if a.result == ResultNotNeeded {
		return nil
	}
	if err := a.rowSix(); err != nil {
		return err
	}
	if err := a.rowSeven(); err != nil {
		return err
	}
	if err := a.rowEight(); err != nil {
		return err
	}
	return a.buildPlan()
}

// rowTwo: pending lanes, then the feature namespace and its status
// membership. A missing feature is not a missing recipe.
func (a *assessment) rowTwo() error {
	c := a.c
	if err := c.probeLanes(a.slug, a.manual); err != nil {
		return err
	}
	names, present, err := c.readDir(relFeatures)
	if err != nil {
		return err
	}
	if !present || !contains(names, a.slug) {
		return newRefusal(CodeFeatureAbsent, recipereceipt.ExitPolicy, "no feature %s in this workspace", a.slug)
	}
	a.featureNames = names
	inner, _, err := c.readDir(relFeatures + "/" + a.slug)
	if err != nil {
		return err
	}
	if !contains(inner, relStatus) {
		return newRefusal(CodeFeatureAbsent, recipereceipt.ExitPolicy, "feature %s has no status", a.slug)
	}
	return nil
}

// rowsThreeFour: the recipe (absent, bounded, strict, owner), the
// status's owner, then operation validation against the captured
// prerequisite evidence and the host's absolute path bound.
func (a *assessment) rowsThreeFour() error {
	c := a.c
	recipeRel := a.featureRel(relRecipe)
	r, err := c.readRecipe(recipeRel)
	if err != nil {
		return err
	}
	if !r.present {
		return &recipereceipt.Refusal{Code: recipereceipt.CodeRecipeAbsent, Exit: recipereceipt.ExitPolicy,
			Field: recipeRel, Detail: "the feature has no apply recipe"}
	}
	a.recipeRaw = r.data
	rec, err := recipereceipt.DecodeRecipe(r.data)
	if err != nil {
		return err
	}
	if err := rec.CheckOwner(a.slug); err != nil {
		return err
	}
	a.recipe = rec

	statusRel := a.featureRel(relStatus)
	s, err := c.read(statusRel, capArtifact)
	if err != nil {
		return err
	}
	if !s.present {
		return newRefusal(CodeFeatureAbsent, recipereceipt.ExitPolicy, "feature %s has no status", a.slug)
	}
	ls := &a.live.status
	ls.present, ls.raw = true, s.data
	ls.status, ls.err = decodeStatus(s.data)
	if ls.err == nil && ls.status.Slug != a.slug {
		return &recipereceipt.Refusal{Code: recipereceipt.CodeOwnerMismatch, Exit: recipereceipt.ExitPolicy,
			Field: statusRel, Detail: "status names a different feature"}
	}

	pre, err := a.prerequisites()
	if err != nil {
		return err
	}
	vrec, verr := recipereceipt.ValidateRecipe(r.data, a.slug, pre, c.budget)
	if verr == nil {
		c.reserved = 0
	}
	if err := a.mergeHostPath(verr); err != nil {
		return err
	}
	a.vrec = vrec
	return nil
}

// prerequisites captures row 4's graph evidence only when an operation
// declares a created_by parent. Undecodable status evidence declares no
// dependency, so the first created_by operation is prerequisite-invalid
// in the library's condition-major order.
func (a *assessment) prerequisites() (recipereceipt.Prerequisites, error) {
	need := false
	for _, op := range a.recipe.Operations {
		if op.CreatedBy != "" {
			need = true
			break
		}
	}
	if !need || a.live.status.err != nil {
		return recipereceipt.Prerequisites{}, nil
	}
	r, err := a.c.read(relConfig, capArtifact)
	if err != nil {
		return recipereceipt.Prerequisites{}, err
	}
	cfg := store.ParseConfig(string(r.data))
	pre := recipereceipt.Prerequisites{EffectiveDAG: cfg.DAGEnabled()}
	for _, d := range a.live.status.status.DependsOn {
		pre.DependsOn = append(pre.DependsOn, recipereceipt.Dependency{Slug: d.Slug, Kind: d.Kind})
	}
	return pre, nil
}

// mergeHostPath adds the host's full resolved-target bound to row 4's
// path-unsafe condition: root, separator and relative path, plus the
// terminating NUL the host's PATH_MAX includes. Conditions stay
// condition-major: operation-invalid outranks every path condition and
// the lowest path-unsafe operation is reported.
func (a *assessment) mergeHostPath(verr error) error {
	host := 0
	for i, op := range a.recipe.Operations {
		if len(a.c.root)+1+len(op.Path)+1 > hostPathMax {
			host = i + 1
			break
		}
	}
	ref, _ := recipereceipt.AsRefusal(verr)
	switch {
	case verr == nil && host == 0:
		return nil
	case ref != nil && ref.Code == recipereceipt.CodeOperationInvalid:
		return verr
	case ref != nil && ref.Code == recipereceipt.CodePathUnsafe && (host == 0 || ref.Op <= host):
		return verr
	case host != 0 && (ref == nil || ref.Code == recipereceipt.CodePathUnsafe ||
		ref.Code == recipereceipt.CodeGateMalformed || ref.Code == recipereceipt.CodePrerequisiteInvalid):
		return &recipereceipt.Refusal{Code: recipereceipt.CodePathUnsafe, Exit: recipereceipt.ExitPolicy, Op: host,
			Field: "path", Detail: "the resolved target exceeds this host's path length limit"}
	}
	return verr
}

func (a *assessment) ownIndex() int {
	if a.action == ActionAdopt {
		return 1
	}
	return 0
}

// rowFive: the committed/live evidence and its classification.
func (a *assessment) rowFive() error {
	if err := a.readEvidence(); err != nil {
		return err
	}
	a.recipeIdentity = a.identity(a.featureRel(relRecipe))
	a.terminal = a.live.slots[a.ownIndex()].present
	if err := a.checkMalformed(); err != nil {
		return err
	}
	if err := a.checkConflict(); err != nil {
		return err
	}
	if a.terminal {
		return nil
	}
	if err := a.checkRoute(); err != nil {
		return err
	}
	if !a.manual && !a.gated() {
		a.result = ResultNotNeeded
	}
	return nil
}

// rowSix selects exactly one base by route and validates it. No other
// base is searched and HEAD is never a fallback for historical work.
func (a *assessment) rowSix() error {
	statusRel := a.featureRel(relStatus)
	own := a.live.slots[a.ownIndex()]
	a.baseSource, _ = a.action.kind().BaseSource()
	switch {
	case a.manual && !a.terminal:
		a.base = a.c.head
	case a.manual:
		a.base = own.receipt.Base
	default:
		cs := a.committed.status
		if !cs.present || cs.status.Apply.BaseCommit == "" {
			return &recipereceipt.Refusal{Code: recipereceipt.CodeBaseMissing, Exit: recipereceipt.ExitPolicy,
				Field: statusRel, Detail: "no apply base is recorded for this feature at the captured HEAD"}
		}
		b := cs.status.Apply.BaseCommit
		if err := a.c.repo.CheckBaseSpelling(b); err != nil {
			return withField(err, recipereceipt.CodeBaseInvalid, statusRel, "recorded apply base")
		}
		if a.live.status.status.Apply.BaseCommit != b {
			return refuseRole(recipereceipt.CodeBaseSourceConflict, statusRel, "the working-tree apply base differs from the committed one")
		}
		if a.terminal && own.receipt.Base != b {
			return refuseRole(recipereceipt.CodeBaseSourceConflict, a.featureRel(slotRel(a.action.kind())), "the receipt binds a different base")
		}
		a.base = b
	}
	if lp := a.live.provenance; lp.present && lp.value.base != a.base {
		return refuseRole(recipereceipt.CodeBaseSourceConflict, a.featureRel(relProvenance), "provenance asserts a different base")
	}
	vb, err := a.c.repo.ValidateBase(a.vrec, a.base, a.c.head)
	if err != nil {
		return err
	}
	a.proofBase = vb
	return nil
}

// rowSeven proves the recipe at B, builds the exact receipt and, on the
// terminal branch, requires the existing slot to be that receipt.
func (a *assessment) rowSeven() error {
	proof, err := a.proofBase.Prove()
	if err != nil {
		return err
	}
	a.proof = proof
	if a.manual && !a.terminal {
		if err := a.patchEffects(); err != nil {
			return err
		}
	}
	r := recipereceipt.Receipt{
		Kind:            a.action.kind(),
		Feature:         a.slug,
		ObjectFormat:    a.c.repo.ObjectFormat(),
		Recipe:          a.recipeIdentity,
		Base:            a.base,
		PriorProvenance: a.identity(a.featureRel(relProvenance)),
		Prerequisites:   a.vrec.Projection().Digest(),
		Proof:           proof.Gates,
	}
	id, file, err := r.Encode()
	if err != nil {
		return err
	}
	if err := a.produceCapped("receipt", file, capReceipt); err != nil {
		return err
	}
	a.receipt, a.receiptID = r, id
	if a.terminal {
		own := a.live.slots[a.ownIndex()]
		if err := recipereceipt.CompareSlot(own.raw, file); err != nil {
			return withField(err, recipereceipt.CodeBindingConflict, a.featureRel(slotRel(a.action.kind())), "existing receipt")
		}
	}
	return nil
}

// rowEight: the terminal checks, or the fresh manual staging.
func (a *assessment) rowEight() error {
	switch {
	case a.terminal && a.manual:
		if err := a.checkReentry(); err != nil {
			return err
		}
		a.result = ResultAlreadyAccepted
	case a.terminal:
		a.result = ResultAlreadyAccepted
	case a.manual:
		if err := a.stageFresh(); err != nil {
			return err
		}
		a.result = ResultEligible
	default:
		a.result = ResultEligible
	}
	return nil
}

// fill copies every determined, non-faked field into the report.
func (a *assessment) fill(rep *Report) {
	if a.c == nil {
		return
	}
	rep.HeadCommit = a.c.head
	if a.c.head != "" {
		rep.ObjectFormat = a.c.repo.ObjectFormat()
	}
	if a.modes != nil {
		id := Identity{Path: a.featureRel(relRecipe), Present: a.recipeIdentity.Present, SHA256: a.recipeIdentity.SHA256,
			Length: a.recipeIdentity.Length, Mode: a.recipeIdentity.Mode}
		rep.Recipe = &id
	}
	if a.proofBase != nil {
		rep.BaseCommit, rep.BaseSource = a.base, a.baseSource
	}
	if a.proof != nil {
		rep.ProofScope = a.proofRows()
	}
	if a.receiptID != "" {
		prior := a.receipt.PriorProvenance
		rep.PriorBinding = &PriorBinding{
			PriorProvenance: Identity{Path: a.featureRel(relProvenance), Present: prior.Present, SHA256: prior.SHA256, Length: prior.Length, Mode: prior.Mode},
			Prerequisites:   a.receipt.Prerequisites,
		}
	}
}

func (a *assessment) proofRows() []ProofRow {
	rows := make([]ProofRow, 0, len(a.proof.Gates))
	for i, g := range a.proof.Gates {
		op := a.recipe.Operations[i]
		rows = append(rows, ProofRow{Op: i + 1, Type: op.Type, Path: op.Path, Gate: g.Kind, SHA256: g.SHA256, Blob: g.Blob, GitMode: g.GitMode})
	}
	return rows
}

// success reports a decision that is not a refusal.
func (a *assessment) success(rep Report) Report {
	rep.Result = a.result
	switch a.result {
	case ResultNotNeeded:
		rep.Blocker = &Blocker{Code: string(CodeAnchorNotNeeded)}
		rep.Remediation = remediation[CodeAnchorNotNeeded]
		rep.Note = noteNotNeeded
	case ResultAlreadyAccepted:
		rep.ReceiptID, rep.PlanID = a.receiptID, a.planID
		rep.Note = noteAlreadyAccepted
	case ResultEligible:
		rep.ReceiptID, rep.PlanID = a.receiptID, a.planID
		rep.FinalWriteRoles = a.finalWriteRoles()
		rep.Note = noteEligible
	}
	return rep
}

// finalWriteRoles is the closed registry of roles a qualified publisher
// would write for an eligible plan (A7.4); nothing here writes them.
func (a *assessment) finalWriteRoles() []string {
	if a.result != ResultEligible {
		return nil
	}
	if a.manual {
		return []string{"receipt", "status", "index", "event", "summary"}
	}
	return []string{"receipt"}
}
