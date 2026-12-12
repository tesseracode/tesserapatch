package recipeassess

import (
	"bytes"
	"errors"
	"fmt"
	"reflect"
	"sort"
	"time"

	"github.com/tesseracode/tesserapatch/internal/recipereceipt"
	"github.com/tesseracode/tesserapatch/internal/store"
	"github.com/tesseracode/tesserapatch/internal/workflow"
)

// Feature-relative artifact names (A7.2 step 3 roles).
const (
	relStatus     = "status.json"
	relRecipe     = "artifacts/apply-recipe.json"
	relProvenance = "artifacts/recipe-provenance.json"
	relManifest   = "artifacts/patch-generations.json"
	relPatch      = "artifacts/post-apply.patch"
	relStale      = "artifacts/recipe-stale.json"
	relUnapply    = "artifacts/unapply"
	relIndex      = ".tpatch/FEATURES.md"
	relConfig     = ".tpatch/config.yaml"
	relFeatures   = ".tpatch/features"
)

// slotKinds is the fixed slot role order: manual slot, then legacy slot.
var slotKinds = [2]recipereceipt.ReceiptKind{
	recipereceipt.KindManualRecipeAcceptance,
	recipereceipt.KindLegacyRecipeAdoption,
}

func slotRel(kind recipereceipt.ReceiptKind) string {
	p, err := recipereceipt.SlotPath(kind)
	if err != nil {
		panic(err) // fixed kinds
	}
	return p
}

type statusEvidence struct {
	present bool
	raw     []byte
	status  store.FeatureStatus
	err     error // strict decode failure
}

type provenance struct {
	base        string
	hash        string
	hashPresent bool
}

type provenanceEvidence struct {
	present bool
	raw     []byte
	value   provenance
	err     error
}

type manifestEvidence struct {
	present bool
	value   store.PatchGenerationsManifest
	err     error
}

type slotEvidence struct {
	present bool
	raw     []byte
	mode    string // committed Git mode
	exec    bool   // live permission bits include execute
	receipt recipereceipt.Receipt
	id      string
	err     error
}

// side is one view of the owner's namespace: live (working tree) or
// committed (literal reads at H).
type side struct {
	namespace  bool // committed only: the feature directory is a tree at H
	status     statusEvidence
	provenance provenanceEvidence
	slots      [2]slotEvidence
	manifest   manifestEvidence
	unapply    bool
}

// decodeProvenance strictly decodes an old-schema provenance sidecar:
// one object, only the three known members, a full lowercase base
// assertion, an RFC 3339 generation-time assertion and an optional exact
// raw recipe hash. Null is never omission.
func decodeProvenance(repo *recipereceipt.Repo, raw []byte) (provenance, error) {
	v, err := recipereceipt.ParseStrict(raw)
	if err != nil {
		return provenance{}, err
	}
	if v.Kind != recipereceipt.KindObject {
		return provenance{}, errors.New("provenance is not an object")
	}
	var p provenance
	var generated string
	var haveBase, haveGenerated bool
	for _, m := range v.Members {
		if m.Value.Kind != recipereceipt.KindString {
			return provenance{}, fmt.Errorf("provenance %s is not a string", m.Key)
		}
		switch m.Key {
		case "base_commit":
			p.base, haveBase = m.Value.String, true
		case "generated_at":
			generated, haveGenerated = m.Value.String, true
		case "recipe_sha256":
			p.hash, p.hashPresent = m.Value.String, true
		default:
			return provenance{}, fmt.Errorf("provenance has unknown member %q", m.Key)
		}
	}
	if !haveBase || !haveGenerated {
		return provenance{}, errors.New("provenance lacks base_commit or generated_at")
	}
	if err := repo.CheckBaseSpelling(p.base); err != nil {
		return provenance{}, fmt.Errorf("provenance base: %w", err)
	}
	if _, err := time.Parse(time.RFC3339, generated); err != nil {
		return provenance{}, errors.New("provenance generated_at is not RFC 3339")
	}
	if p.hashPresent && !lowerHex(p.hash, 64) {
		return provenance{}, errors.New("provenance recipe_sha256 is not 64 lowercase hex")
	}
	return p, nil
}

func (a *assessment) featureRel(name string) string { return relFeatures + "/" + a.slug + "/" + name }

// readEvidence performs row 5's reads in the fixed role order (status,
// provenance, manual slot, legacy slot, manifest, then on manual patch,
// E, C, index and stale marker, then the remaining roles in byte
// order). Each role reads its literal committed copy at H first, then
// its live copy. A read that cannot be answered refuses at that read,
// never as absence. The status and recipe were captured at rows 3–4.
func (a *assessment) readEvidence() error {
	if err := a.readLifetimeBindings(); err != nil {
		return err
	}
	c := a.c
	e, err := a.committedBlob("manifest", relManifest, capArtifact)
	if err != nil {
		return err
	}
	var r liveRead
	if e.Kind == recipereceipt.EntryBlob {
		cm := &a.committed.manifest
		cm.present = true
		cm.value, cm.err = store.DecodePatchGenerations(a.slug, e.Data)
	}
	if r, err = c.read(a.featureRel(relManifest), capArtifact); err != nil {
		return err
	}
	if r.present {
		lm := &a.live.manifest
		lm.present = true
		lm.value, lm.err = store.DecodePatchGenerations(a.slug, r.data)
	}

	if a.manual {
		for _, rel := range []string{a.featureRel(relPatch), a.featureRel(a.eventRel), a.featureRel(a.summaryRel), relIndex, a.featureRel(relStale)} {
			if _, err := c.read(rel, capArtifact); err != nil {
				return err
			}
		}
	}

	// Remaining roles in byte order: S's unapply evidence and, on
	// manual only, every other feature's index-renderer input.
	type remaining struct {
		path string
		read func() error
	}
	unapplyRel := a.featureRel(relUnapply)
	rest := []remaining{{unapplyRel, func() error {
		u, err := c.committed("unapply", a.slug, unapplyRel, 0, false)
		if err != nil {
			return err
		}
		a.committed.unapply = u.Kind != recipereceipt.EntryAbsent
		_, present, err := c.readDir(unapplyRel)
		a.live.unapply = present
		return err
	}}}
	if a.manual {
		for _, name := range a.featureNames {
			if name == a.slug {
				continue
			}
			name := name
			rest = append(rest, remaining{relFeatures + "/" + name + "/" + relStatus, func() error { return a.readIndexInput(name) }})
		}
	}
	sort.Slice(rest, func(i, j int) bool { return rest[i].path < rest[j].path })
	for _, item := range rest {
		if err := item.read(); err != nil {
			return err
		}
	}
	return a.bindModes()
}

func (a *assessment) committedBlob(role, name string, limit int64) (recipereceipt.CommittedEntry, error) {
	e, err := a.c.committed(role, a.slug, a.featureRel(name), limit, true)
	if err != nil {
		return e, err
	}
	if e.Kind == recipereceipt.EntryTree {
		return e, &recipereceipt.Refusal{Code: recipereceipt.CodeProofUnsupported, Exit: recipereceipt.ExitPolicy,
			Field: a.featureRel(name), Detail: "committed " + role + " is a tree"}
	}
	return e, nil
}

// readLifetimeBindings excludes mutable publication/checkpoint outputs.
// Both assessment and forward selection use these exact H/live reads.
func (a *assessment) readLifetimeBindings() error {
	c := a.c
	ns, err := c.committed("namespace", a.slug, relFeatures+"/"+a.slug, 0, false)
	if err != nil {
		return err
	}
	a.committed.namespace = ns.Kind != recipereceipt.EntryAbsent
	e, err := a.committedBlob("status", relStatus, capArtifact)
	if err != nil {
		return err
	}
	if e.Kind == recipereceipt.EntryBlob {
		cs := &a.committed.status
		cs.present, cs.raw = true, e.Data
		cs.status, cs.err = decodeStatus(e.Data)
	}

	if e, err = a.committedBlob("provenance", relProvenance, capSidecar); err != nil {
		return err
	}
	if e.Kind == recipereceipt.EntryBlob {
		cp := &a.committed.provenance
		cp.present, cp.raw = true, e.Data
		cp.value, cp.err = decodeProvenance(c.repo, e.Data)
	}
	r, err := c.read(a.featureRel(relProvenance), capSidecar)
	if err != nil {
		return err
	}
	if r.present {
		lp := &a.live.provenance
		lp.present, lp.raw = true, r.data
		lp.value, lp.err = decodeProvenance(c.repo, r.data)
	}

	for i, kind := range slotKinds {
		if e, err = a.committedBlob(string(kind), slotRel(kind), capReceipt); err != nil {
			return err
		}
		if e.Kind == recipereceipt.EntryBlob {
			cs := &a.committed.slots[i]
			cs.present, cs.raw, cs.mode = true, e.Data, e.Mode
			cs.receipt, cs.id, cs.err = recipereceipt.DecodeReceiptAt(kind, a.slug, e.Data)
		}
		r, err := c.read(a.featureRel(slotRel(kind)), capReceipt)
		if err != nil {
			return err
		}
		if r.present {
			ls := &a.live.slots[i]
			ls.present, ls.raw = true, r.data
			ls.receipt, ls.id, ls.err = recipereceipt.DecodeReceiptAt(kind, a.slug, r.data)
		}
	}

	return nil
}

// bindModes reads the permission bits of the captured leaves from the
// workspace bindings (one recheck of everything captured so far).
func (a *assessment) bindModes() error {
	bindings, err := a.c.ws.Bindings()
	if err != nil {
		return fsRefusal("workspace recheck", err)
	}
	a.modes = map[string]uint32{}
	for _, b := range bindings {
		if b.Kind == "regular" {
			a.modes[b.Path] = b.Mode
		}
	}
	for i, kind := range slotKinds {
		if a.live.slots[i].present {
			a.live.slots[i].exec = a.modes[a.featureRel(slotRel(kind))]&0o111 != 0
		}
	}
	return nil
}

func (a *assessment) identity(rel string) recipereceipt.Identity {
	r, ok := a.c.live[rel]
	if !ok || !r.present {
		return recipereceipt.Identity{}
	}
	return recipereceipt.Identity{Present: true, SHA256: store.SHA256HexString(string(r.data)),
		Length: uint64(len(r.data)), Mode: a.modes[rel]}
}

func refuseRole(code recipereceipt.Code, field, format string, args ...any) error {
	return &recipereceipt.Refusal{Code: code, Exit: recipereceipt.ExitPolicy, Field: field, Detail: fmt.Sprintf(format, args...)}
}

func withField(err error, code recipereceipt.Code, field, role string) error {
	ref, ok := recipereceipt.AsRefusal(err)
	if !ok || ref.Code == "" {
		return &recipereceipt.Refusal{Code: code, Exit: recipereceipt.ExitPolicy, Field: field, Detail: role, Err: err}
	}
	out := *ref
	if out.Field == "" {
		out.Field = field
	}
	return &out
}

// checkMalformed is row 5's first condition over the fixed role order.
func (a *assessment) checkMalformed() error {
	statusRel := a.featureRel(relStatus)
	if a.live.status.err != nil {
		return withField(a.live.status.err, recipereceipt.CodeBindingMalformed, statusRel, "live status")
	}
	if a.manual && !a.terminal && !losslessStatus(a.live.status.raw, a.live.status.status) {
		return refuseRole(recipereceipt.CodeBindingMalformed, statusRel, "live status does not round-trip losslessly through the status schema")
	}
	if a.committed.status.present && a.committed.status.err != nil {
		return withField(a.committed.status.err, recipereceipt.CodeBindingMalformed, statusRel, "committed status")
	}
	provRel := a.featureRel(relProvenance)
	if a.live.provenance.err != nil {
		return withField(a.live.provenance.err, recipereceipt.CodeBindingMalformed, provRel, "live provenance")
	}
	if a.committed.provenance.err != nil {
		return withField(a.committed.provenance.err, recipereceipt.CodeBindingMalformed, provRel, "committed provenance")
	}
	for i, kind := range slotKinds {
		rel := a.featureRel(slotRel(kind))
		cs, ls := a.committed.slots[i], a.live.slots[i]
		if cs.present && cs.mode != recipereceipt.CommittedModeRegular {
			return refuseRole(recipereceipt.CodeBindingMalformed, rel, "committed slot has Git mode %s", cs.mode)
		}
		if cs.present && cs.err != nil {
			return withField(cs.err, recipereceipt.CodeBindingMalformed, rel, "committed slot")
		}
		if ls.present && ls.err != nil {
			return withField(ls.err, recipereceipt.CodeBindingMalformed, rel, "live slot")
		}
		if ls.present && ls.exec && !cs.present {
			return refuseRole(recipereceipt.CodeBindingMalformed, rel, "live slot is executable")
		}
	}
	manRel := a.featureRel(relManifest)
	if a.live.manifest.err != nil {
		return withField(a.live.manifest.err, recipereceipt.CodeBindingMalformed, manRel, "live manifest")
	}
	if a.committed.manifest.err != nil {
		return withField(a.committed.manifest.err, recipereceipt.CodeBindingMalformed, manRel, "committed manifest")
	}
	if a.manual && !a.terminal {
		e, cv := a.c.live[a.featureRel(a.eventRel)], a.c.live[a.featureRel(a.summaryRel)]
		if err := workflow.CheckManualCheckpointPair(a.slug, e.data, cv.data, e.present, cv.present); err != nil {
			field := a.featureRel(a.eventRel)
			if e.present && !cv.present {
				field = a.featureRel(a.summaryRel)
			}
			return refuseRole(recipereceipt.CodeBindingMalformed, field, "existing derived pair: %v", err)
		}
	}
	return nil
}

// checkConflict is row 5's second condition: competing or substituted
// evidence, two-slot committed/live agreement and, on the terminal
// branch, the existing receipt's subject bindings.
func (a *assessment) checkConflict() error {
	statusRel := a.featureRel(relStatus)
	if cs := a.committed.status; cs.present && cs.status.Slug != a.slug {
		return refuseRole(recipereceipt.CodeBindingConflict, statusRel, "committed status names feature %q", cs.status.Slug)
	}
	if lp := a.live.provenance; lp.present && lp.value.hashPresent && lp.value.hash != a.recipe.SHA256 {
		return refuseRole(recipereceipt.CodeBindingConflict, a.featureRel(relProvenance),
			"provenance asserts recipe sha256:%s, recipe is sha256:%s", lp.value.hash, a.recipe.SHA256)
	}
	own := a.action.kind()
	for i, kind := range slotKinds {
		rel := a.featureRel(slotRel(kind))
		cs, ls := a.committed.slots[i], a.live.slots[i]
		if cs.present {
			switch {
			case !ls.present:
				return refuseRole(recipereceipt.CodeBindingConflict, rel, "slot exists at %s but is missing from the working tree", a.c.head)
			case !bytes.Equal(cs.raw, ls.raw):
				return refuseRole(recipereceipt.CodeBindingConflict, rel, "working-tree slot differs from its copy at %s", a.c.head)
			case ls.exec:
				return refuseRole(recipereceipt.CodeBindingConflict, rel, "working-tree slot is executable")
			}
		}
		if kind != own && (cs.present || ls.present) {
			return refuseRole(recipereceipt.CodeBindingConflict, rel, "a competing %s receipt exists", kind)
		}
	}
	if !a.terminal {
		return nil
	}
	i := 0
	if own == recipereceipt.KindLegacyRecipeAdoption {
		i = 1
	}
	rel := a.featureRel(slotRel(own))
	r := a.live.slots[i].receipt
	switch {
	case r.Recipe != a.recipeIdentity:
		return refuseRole(recipereceipt.CodeBindingConflict, rel, "receipt binds a different recipe identity")
	case r.PriorProvenance != a.identity(a.featureRel(relProvenance)):
		return refuseRole(recipereceipt.CodeBindingConflict, rel, "receipt binds a different prior provenance identity")
	case r.Prerequisites != a.vrec.Projection().Digest():
		return refuseRole(recipereceipt.CodeBindingConflict, rel, "receipt binds different prerequisites")
	case r.ObjectFormat != a.c.repo.ObjectFormat():
		return refuseRole(recipereceipt.CodeBindingConflict, rel, "receipt binds object format %s", r.ObjectFormat)
	}
	return nil
}

func manifestPrefix(prefix, full store.PatchGenerationsManifest) bool {
	if prefix.Version != full.Version || prefix.Feature != full.Feature || len(prefix.Generations) > len(full.Generations) {
		return false
	}
	return reflect.DeepEqual(prefix.Generations, full.Generations[:len(prefix.Generations)])
}

// checkRoute is A7.2 step 4's route classification on the non-terminal
// branch of both commands: committed evidence that the working tree
// removed or changed is unresolved disagreement (base-source-conflict),
// since missing local evidence does not erase a committed observation.
// On manual, a partial committed namespace or a state rewound to a
// pre-apply state is not fresh either, and consistently recorded or
// pending-unapply work makes a fresh checkpoint ineligible. Neither is a
// request to use H.
func (a *assessment) checkRoute() error {
	statusRel := a.featureRel(relStatus)
	cs, ls := a.committed.status, a.live.status.status
	if a.manual && a.committed.namespace && !cs.present {
		return refuseRole(recipereceipt.CodeBaseSourceConflict, statusRel, "feature namespace exists at %s without a status", a.c.head)
	}
	if cs.present {
		c := cs.status
		switch {
		case applyRecorded(c.Apply) && !applyRecorded(ls.Apply):
			return refuseRole(recipereceipt.CodeBaseSourceConflict, statusRel, "apply evidence recorded at %s is missing from the working tree", a.c.head)
		case c.Apply.BaseCommit != "" && ls.Apply.BaseCommit != c.Apply.BaseCommit:
			return refuseRole(recipereceipt.CodeBaseSourceConflict, statusRel, "apply base recorded at %s differs in the working tree", a.c.head)
		case pendingUnapply(c) && !pendingUnapply(ls):
			return refuseRole(recipereceipt.CodeBaseSourceConflict, statusRel, "pending unapply evidence recorded at %s is missing from the working tree", a.c.head)
		case a.manual && !permittedPreApply(c.State) && permittedPreApply(ls.State):
			return refuseRole(recipereceipt.CodeBaseSourceConflict, statusRel, "state %s recorded at %s was rewound in the working tree", c.State, a.c.head)
		}
	}
	if cp := a.committed.provenance; cp.present {
		if lp := a.live.provenance; !lp.present || !bytes.Equal(lp.raw, cp.raw) {
			return refuseRole(recipereceipt.CodeBaseSourceConflict, a.featureRel(relProvenance), "provenance recorded at %s was removed or changed in the working tree", a.c.head)
		}
	}
	if cm := a.committed.manifest; cm.present {
		if lm := a.live.manifest; !lm.present || !manifestPrefix(cm.value, lm.value) {
			return refuseRole(recipereceipt.CodeBaseSourceConflict, a.featureRel(relManifest), "generations recorded at %s were removed or changed in the working tree", a.c.head)
		}
	}
	if a.committed.unapply && !a.live.unapply {
		return refuseRole(recipereceipt.CodeBaseSourceConflict, a.featureRel(relUnapply), "unapply evidence recorded at %s is missing from the working tree", a.c.head)
	}
	if !a.manual {
		return nil
	}

	switch {
	case !permittedPreApply(ls.State):
		return refuseRole(CodeCheckpointIneligible, statusRel, "state %s is not a pre-apply state", ls.State)
	case applyRecorded(ls.Apply):
		return refuseRole(CodeCheckpointIneligible, statusRel, "apply work is recorded")
	case pendingUnapply(ls):
		return refuseRole(CodeCheckpointIneligible, statusRel, "an unapply baseline is pending")
	case a.live.manifest.present:
		return refuseRole(CodeCheckpointIneligible, a.featureRel(relManifest), "patch generations are recorded")
	case a.live.unapply:
		return refuseRole(CodeCheckpointIneligible, a.featureRel(relUnapply), "unapply evidence is recorded")
	}
	return nil
}

// gated reports whether any operation carries a preimage gate.
func (a *assessment) gated() bool {
	for _, op := range a.recipe.Operations {
		if op.PreimageHash != nil {
			return true
		}
	}
	return false
}
