package bindingcorrect

import (
	"path/filepath"
	"sort"
	"unicode/utf8"

	"github.com/tesseracode/tesserapatch/internal/recipeinventory"
	"github.com/tesseracode/tesserapatch/internal/recipereceipt"
	"github.com/tesseracode/tesserapatch/internal/store"
)

// maxPlanRoles bounds the bound roles a plan may carry.
const maxPlanRoles = 4096

const planSchema = "tpatch.binding-correction-plan"

// bindModes reads every bound identity once, after all reads, and keeps
// the regular files' permission bits for reported identities.
func (a *assessment) bindModes() error {
	ws, err := a.c.ws.Bindings()
	if err != nil {
		return fsRefusal("workspace recheck", err)
	}
	a.wsBindings = ws
	a.modes = map[string]uint32{}
	for _, b := range ws {
		if b.Kind == "regular" {
			a.modes[b.Path] = b.Mode
		}
	}
	return nil
}

// identity is a captured read's reported identity.
func (a *assessment) identity(rel string) Identity {
	r, ok := a.c.live[rel]
	if !ok || !r.present {
		return Identity{Path: rel}
	}
	d := recipereceipt.DigestOf(r.data)
	return Identity{Path: rel, Present: true, SHA256: d.SHA256, Length: d.Length, Mode: a.modes[rel]}
}

func oldRows(e *store.PatchGeneration) []DependencyRow {
	rows := []DependencyRow{}
	for _, d := range e.Dependencies {
		rows = append(rows, DependencyRow{
			Slug: d.Slug, Kind: d.Kind, SatisfiedBy: d.SatisfiedBy, SatisfiedPatchID: d.SatisfiedPatchID,
			ParentGeneration: d.ParentGeneration, ParentPatchSHA256: d.ParentPatchSHA256, ParentRecipeSHA256: d.ParentRecipeSHA256,
		})
	}
	return rows
}

// parentRow is a proved parent's complete proposed row.
func (a *assessment) parentRow(d store.Dependency) ParentRow {
	pev := a.ev[d.Slug]
	var citation string
	if a.proofs != nil {
		citation = a.proofs.completed[d.Slug].id
	}
	return ParentRow{
		Receipt: citation,
		Slug:    d.Slug, Kind: d.Kind, SatisfiedBy: d.SatisfiedBy,
		Generation: uint64(pev.entry.Generation), GenerationID: pev.entry.GenerationID,
		Manifest:      a.identity(featureRel(d.Slug, relManifest)),
		Entry:         Digest{SHA256: pev.subj.EntryRaw.SHA256, Length: pev.subj.EntryRaw.Length},
		Patch:         a.identity(featureRel(d.Slug, relPatch)),
		Recipe:        a.identity(featureRel(d.Slug, relRecipe)),
		Landing:       LandingRef{Commit: pev.landing.OID, Parent: pev.parent},
		BlobSetSHA256: pev.blobSetSHA,
	}
}

// proposedRows are the dependency snapshot rows a fresh capture would
// record today: the live edges against each parent's current evidence.
func (a *assessment) proposedRows(live []store.Dependency) []DependencyRow {
	rows := []DependencyRow{}
	for _, d := range live {
		pev := a.ev[d.Slug]
		rows = append(rows, DependencyRow{
			Slug: d.Slug, Kind: d.Kind, SatisfiedBy: d.SatisfiedBy,
			ParentGeneration: pev.entry.Generation, ParentPatchSHA256: pev.entry.PatchSHA256, ParentRecipeSHA256: pev.recipeSHA,
		})
	}
	return rows
}

// rowsEqual compares dependency rows as a multiset ordered by slug and
// kind.
func rowsEqual(x, y []DependencyRow) bool {
	if len(x) != len(y) {
		return false
	}
	sorted := func(in []DependencyRow) []DependencyRow {
		out := append([]DependencyRow(nil), in...)
		sort.Slice(out, func(i, j int) bool {
			if out[i].Slug != out[j].Slug {
				return out[i].Slug < out[j].Slug
			}
			return out[i].Kind < out[j].Kind
		})
		return out
	}
	xs, ys := sorted(x), sorted(y)
	for i := range xs {
		if xs[i] != ys[i] {
			return false
		}
	}
	return true
}

// buildReceipt assembles the proposed correction receipt from proved
// evidence and encodes it.
func (a *assessment) buildReceipt(sub *evidence, parents []ParentRow, stmts []StatementRow) (recipereceipt.Correction, string, []byte, error) {
	e := sub.entry
	man := a.identity(featureRel(sub.slug, relManifest))
	patch := a.identity(featureRel(sub.slug, relPatch))
	recipe := a.identity(featureRel(sub.slug, relRecipe))
	c := recipereceipt.Correction{
		Feature:                sub.slug,
		ObjectFormat:           a.c.repo.ObjectFormat(),
		Manifest:               man.receipt(),
		Entry:                  sub.subj.EntryRaw,
		Generation:             uint64(e.Generation),
		GenerationID:           e.GenerationID,
		RecomputedGenerationID: sub.recomputed,
		Patch:                  patch.receipt(),
		PatchID:                sub.patchID,
		EffectsSHA256:          sub.effectsSHA,
		BaseCommit:             e.BaseCommit,
		Upper:                  recipereceipt.CorrectionUpper{Kind: e.Upper.Kind, Ref: e.Upper.Ref, Commit: e.Upper.Commit},
		OldRecipeSHA256:        e.RecipeSHA256,
		Recipe:                 recipe.receipt(),
		Landing:                recipereceipt.CorrectionLanding{Commit: sub.landing.OID, Parent: sub.parent},
		LandingParentTree:      sub.parentTree,
		Trailers: recipereceipt.CorrectionTrailers{
			Feature: sub.slug, PatchSHA256: e.PatchSHA256, RecipeSHA256: sub.trailerRecipe(), BaseCommit: e.BaseCommit,
		},
		BlobSetSHA256: sub.blobSetSHA,
		Baselines:     baselines(sub).receipt(),
	}
	for _, d := range e.Dependencies {
		c.OldDependencies = append(c.OldDependencies, recipereceipt.CorrectionDependency{
			Slug: d.Slug, Kind: d.Kind, SatisfiedBy: d.SatisfiedBy, SatisfiedPatchID: d.SatisfiedPatchID,
			ParentGeneration: uint64(d.ParentGeneration), ParentPatchSHA256: d.ParentPatchSHA256, ParentRecipeSHA256: d.ParentRecipeSHA256,
		})
	}
	for _, p := range parents {
		c.Parents = append(c.Parents, recipereceipt.CorrectionParent{
			Slug: p.Slug, Kind: p.Kind, SatisfiedBy: p.SatisfiedBy, SatisfiedPatchID: p.SatisfiedPatchID,
			Generation: p.Generation, GenerationID: p.GenerationID,
			Manifest: p.Manifest.receipt(), Entry: recipereceipt.Digest{SHA256: p.Entry.SHA256, Length: p.Entry.Length},
			Patch: p.Patch.receipt(), Recipe: p.Recipe.receipt(),
			Landing:       recipereceipt.CorrectionLanding{Commit: p.Landing.Commit, Parent: p.Landing.Parent},
			BlobSetSHA256: p.BlobSetSHA256, Receipt: p.Receipt,
		})
	}
	for _, s := range stmts {
		c.Statements = append(c.Statements, recipereceipt.CorrectionStatement{
			Parent: s.Parent, Digest: recipereceipt.Digest{SHA256: s.File.SHA256, Length: s.File.Length},
		})
	}
	var err error
	if c.DependsOnSHA256, err = dependsOnDigest(sub); err != nil {
		return c, "", nil, err
	}
	for _, name := range recipereceipt.CorrectionCheckNames() {
		c.Checks = append(c.Checks, recipereceipt.CorrectionCheck{Name: name, Result: sub.checks[name]})
	}
	if c.InputsSHA256, err = recipereceipt.CorrectionInputsDigest(c); err != nil {
		return c, "", nil, err
	}
	id, image, err := c.Encode()
	return c, id, image, err
}

func dependsOnDigest(sub *evidence) (string, error) {
	edges := []recipereceipt.CorrectionEdge{}
	for _, d := range sub.status.DependsOn {
		edges = append(edges, recipereceipt.CorrectionEdge{Slug: d.Slug, Kind: d.Kind, SatisfiedBy: d.SatisfiedBy})
	}
	return recipereceipt.CorrectionDependsOnDigest(edges)
}

func baselines(ev *evidence) Baselines {
	b := Baselines{PatchForward: ev.parent, PatchReverse: ev.landing.OID}
	if ev.recipePresent {
		b.RecipeGates, b.RecipePostimage = ev.parent, ev.landing.OID
	}
	return b
}

func (b Baselines) receipt() recipereceipt.CorrectionBaselines {
	return recipereceipt.CorrectionBaselines{PatchForward: b.PatchForward, PatchReverse: b.PatchReverse, RecipeGates: b.RecipeGates, RecipePostimage: b.RecipePostimage}
}

// slotState compares the final slot with the proposed image: absent,
// byte-identical, a valid other correction for this slot (competing) or
// invalid for this slot's shape, canonical bytes, owner or generation.
// Byte identity is receipt identity only; the installed file's mode is
// reported beside it and never inferred from the bytes.
func slotState(sub *evidence, existing liveRead, image []byte) (string, string, *issue) {
	if !existing.present {
		return SlotAbsent, "", nil
	}
	err := recipereceipt.CompareCorrectionSlotAt(sub.slug, uint64(sub.entry.Generation), existing.data, image)
	if err == nil {
		return SlotIdentical, "", nil
	}
	is := issueOf("slot", err)
	if is.code == recipereceipt.CodeBindingConflict {
		return SlotCompeting, is.detail, &is
	}
	return SlotInvalid, is.detail, &is
}

// slotShape classifies a present slot when no proposal is compared. An
// image that does not decode as a correction owned by this slot is
// invalid; a valid one is reported as present-not-compared with its ID,
// never as valid proof.
func slotShape(sub *evidence, existing liveRead) (string, string, *issue) {
	if !existing.present {
		return SlotAbsent, "", nil
	}
	_, id, err := recipereceipt.DecodeCorrectionAt(sub.slug, uint64(sub.entry.Generation), existing.data)
	if err != nil {
		is := issueOf("slot", err)
		return SlotInvalid, is.detail, &is
	}
	return SlotPresent, "holds receipt " + id + "; not compared with a proposal", nil
}

// buildPlan binds the canonical reviewed local plan: HEAD, every bound
// workspace identity, byte and membership (status, config, manifests,
// patches, recipes, statements, slot, lanes, dependents), the discovery
// levels, the Git directory identities, the dependents inventory and
// the proposed receipt ID. There is no clock and no machine path.
func (a *assessment) buildPlan(receiptID string, deps *Dependents) (string, error) {
	errNames := newRefusal(recipereceipt.CodeProofUnsupported, recipereceipt.ExitPolicy, "a bound entry name is not valid UTF-8 and cannot be bound into the plan")
	if !validNames(a.wsBindings) {
		return "", errNames
	}
	var ws []recipereceipt.Value
	for _, b := range a.planBindings() {
		ws = append(ws, bindingValue(b))
	}
	var levels []recipereceipt.Value
	for _, level := range a.c.levels {
		bindings, err := level.snapshot.Bindings()
		if err != nil {
			return "", fsRefusal("workspace discovery recheck", err)
		}
		if !validNames(bindings) {
			return "", errNames
		}
		rel, err := filepath.Rel(a.c.root, level.root)
		if err != nil {
			return "", fsRefusal("workspace discovery path", err)
		}
		for _, b := range bindings {
			b.Path = filepath.ToSlash(filepath.Join(rel, b.Path))
			levels = append(levels, bindingValue(b))
		}
	}
	private, err := a.c.gitPrivate.Bindings()
	if err != nil {
		return "", fsRefusal("git directory recheck", err)
	}
	common := private
	if a.c.gitCommon != a.c.gitPrivate {
		if common, err = a.c.gitCommon.Bindings(); err != nil {
			return "", fsRefusal("git directory recheck", err)
		}
	}
	if !validNames(private) || !validNames(common) {
		return "", errNames
	}
	var git []recipereceipt.Value
	for _, b := range private {
		if b.Path == "." {
			git = append(git, recipereceipt.Obj(recipereceipt.M("role", recipereceipt.Str("git-private")), recipereceipt.M("binding", bindingValue(b))))
		}
	}
	for _, b := range common {
		git = append(git, recipereceipt.Obj(recipereceipt.M("role", recipereceipt.Str("git-common")), recipereceipt.M("binding", bindingValue(b))))
	}
	if n := len(ws) + len(levels) + len(git); n > maxPlanRoles {
		return "", newRefusal(recipereceipt.CodeLimitExceeded, recipereceipt.ExitPolicy, "the plan binds %d roles, cap %d", n, maxPlanRoles)
	}
	var dependents []recipereceipt.Value
	for _, d := range deps.Entries {
		hist := []recipereceipt.Value{}
		for _, g := range d.Historical {
			hist = append(hist, recipereceipt.Uint(uint64(g)))
		}
		dependents = append(dependents, recipereceipt.Obj(
			recipereceipt.M("slug", recipereceipt.Str(d.Slug)),
			recipereceipt.M("classification", recipereceipt.Str(d.Classification)),
			recipereceipt.M("live", recipereceipt.BoolValue(d.Live)),
			recipereceipt.M("historical_generations", recipereceipt.Arr(hist...)),
			recipereceipt.M("via", recipereceipt.Str(d.Via)),
			recipereceipt.M("snapshot", recipereceipt.Str(d.Snapshot)),
		))
	}
	plan := recipereceipt.Obj(
		recipereceipt.M("schema", recipereceipt.Str(planSchema)),
		recipereceipt.M("schema_version", recipereceipt.Uint(2)),
		recipereceipt.M("feature", recipereceipt.Str(a.slug)),
		recipereceipt.M("head_commit", recipereceipt.Str(a.c.head)),
		recipereceipt.M("object_format", recipereceipt.Str(a.c.repo.ObjectFormat())),
		recipereceipt.M("workspace", recipereceipt.Arr(ws...)),
		recipereceipt.M("discovery", recipereceipt.Arr(levels...)),
		recipereceipt.M("git", recipereceipt.Arr(git...)),
		recipereceipt.M("dependents", recipereceipt.Arr(dependents...)),
		recipereceipt.M("receipt_id", recipereceipt.Str(receiptID)),
	)
	return recipereceipt.CorrectionPlanID(plan, receiptID)
}

func bindingValue(b recipeinventory.Binding) recipereceipt.Value {
	members := []recipereceipt.Member{
		recipereceipt.M("path", recipereceipt.Str(b.Path)),
		recipereceipt.M("kind", recipereceipt.Str(b.Kind)),
	}
	if b.Identity != nil {
		members = append(members,
			recipereceipt.M("device", recipereceipt.Uint(b.Identity.Device)),
			recipereceipt.M("inode", recipereceipt.Uint(b.Identity.Inode)),
			recipereceipt.M("mode", recipereceipt.Uint(uint64(b.Mode))))
	}
	if b.Kind == "regular" {
		members = append(members,
			recipereceipt.M("length", recipereceipt.Uint(uint64(b.Length))),
			recipereceipt.M("sha256", recipereceipt.Str(b.SHA256)))
	}
	if b.Kind == "directory" {
		members = append(members, recipereceipt.M("listed", recipereceipt.BoolValue(b.Listed)))
		if b.Listed {
			names := make([]recipereceipt.Value, 0, len(b.Names))
			for _, n := range b.Names {
				names = append(names, recipereceipt.Str(n))
			}
			members = append(members, recipereceipt.M("names", recipereceipt.Arr(names...)))
		}
	}
	return recipereceipt.Obj(members...)
}

func validNames(bindings []recipeinventory.Binding) bool {
	for _, b := range bindings {
		if !utf8.ValidString(b.Path) {
			return false
		}
		for _, n := range b.Names {
			if !utf8.ValidString(n) {
				return false
			}
		}
	}
	return true
}
