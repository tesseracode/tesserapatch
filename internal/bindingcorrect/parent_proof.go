package bindingcorrect

import (
	"bytes"
	"fmt"
	"reflect"

	"github.com/tesseracode/tesserapatch/internal/receiptpub"
	"github.com/tesseracode/tesserapatch/internal/recipereceipt"
)

type parentIdentity struct {
	generation int
	id         string
}

// One proof graph per capture. Only the root owns a publication request.
type parentProofs struct {
	active, members map[string]bool
	completed       map[string]parentIdentity
	failed          map[string]bool
	slots           []*publication
}

func (p *parentProofs) checkLimit() error {
	// The root is already in members and does not count as a parent.
	if len(p.members)-1 > recipereceipt.MaxCorrectionParents {
		return newRefusal(recipereceipt.CodeLimitExceeded, recipereceipt.ExitPolicy, "parent proof closure exceeds %d participants", recipereceipt.MaxCorrectionParents)
	}
	return nil
}

func (a *assessment) correctedParent(ev *evidence) bool {
	s := ev.slug
	field := "parents." + s
	refuse := func(reason string) bool {
		a.globalIssue(CodeParentReceiptUnavailable, field, "parent %s: %s", s, reason)
		return false
	}
	fail := func(err error) bool {
		if isStale(err) || recipereceipt.CodeOf(err) == recipereceipt.CodeLimitExceeded {
			a.globalErr(field, err)
			return false
		}
		is := issueOf(field, err)
		a.issues = append(a.issues, issue{code: CodeParentReceiptUnavailable, field: field, detail: fmt.Sprintf("parent %s: %v", s, err), exit: is.exit})
		return false
	}
	has, err := a.hasCorrectionEvidence(s)
	if err != nil {
		return fail(err)
	}
	if !has {
		a.globalIssue(CodeParentCorrectionRequired, field, "generation records recipe %s, live recipe is %s", orNone(ev.entry.RecipeSHA256), orNone(ev.recipeSHA))
		return false
	}
	p := a.proofs
	if p == nil || a.nativeOnly[s] {
		return refuse("native proof required; correction authority is not permitted")
	}
	if !lowerHex(ev.entry.RecipeSHA256, 64) || !lowerHex(ev.recipeSHA, 64) {
		return refuse("recipe-only correction requires two present SHA-256 digests")
	}
	if !ev.proved() {
		return refuse("independent landing, patch or recipe proof failed")
	}
	gen := ev.entry.Generation
	rel, err := recipereceipt.CorrectionSlotPath(uint64(gen))
	if err != nil {
		return fail(err)
	}
	path := featureRel(s, rel)
	// Bind exact final bytes and mode in the plan, independently of lane inspection.
	r, err := a.c.read(path, recipereceipt.MaxFileBytes)
	if err != nil {
		return fail(err)
	}
	final, pub, err := inspectPublication(a.c.root, s, path)
	if pub != nil {
		p.slots = append(p.slots, pub)
	}
	if err != nil {
		return fail(err)
	}
	if pub.state.Kind != receiptpub.StatePublished || !r.present || !bytes.Equal(final.data, r.data) {
		return refuse(fmt.Sprintf("no stable published final for current generation %d (state %s); other generations are audit-only", gen, pub.state.Kind))
	}
	key := parentIdentity{gen, pub.state.Final.ReceiptID}
	if prior, ok := p.completed[s]; ok {
		if prior != key {
			return refuse("inconsistent repeated generation or receipt ID")
		}
		return true
	}
	// A failed branch already supplied the root cause. Do not expand it
	// exponentially through a lattice of other unsuccessful citations.
	if p.failed[s] {
		return refuse("independent proof already failed in this assessment")
	}
	p.active[s] = true
	defer func() {
		delete(p.active, s)
		if _, ok := p.completed[s]; !ok {
			if p.failed == nil {
				p.failed = make(map[string]bool)
			}
			p.failed[s] = true
		}
	}()
	// Share already replayed direct evidence and the single bounded capture,
	// but isolate subject-only graph findings from siblings and the root.
	node := &assessment{slug: s, c: a.c, ev: a.ev, nativeOnly: a.nativeOnly, proofs: p, historyErr: a.historyErr,
		trailersRead: a.trailersRead, trailers: a.trailers, trailersErr: a.trailersErr}
	id, image, err := node.reconstructParent(ev)
	if node.fatal != nil {
		return fail(node.fatal)
	}
	if err != nil {
		return fail(err)
	}
	if len(node.issues) > 0 {
		for _, is := range node.issues {
			is.field = field + "." + is.field
			a.issues = append(a.issues, is)
		}
		return refuse("independent subject or outgoing parent proof failed")
	}
	if key.id != id || !bytes.Equal(image, r.data) || node.modes[path] != FinalMode {
		return refuse(fmt.Sprintf("generation %d final differs from independently reconstructed receipt %s (installed %s)", gen, id, key.id))
	}
	p.completed[s] = key
	return true
}

func (a *assessment) reconstructParent(ev *evidence) (string, []byte, error) {
	// Promotion from direct evidence requires strict subject decoding and
	// original-row validation, not just the graph loader's lenient status.
	sub := *ev
	sub.subject = true
	if !a.loadStatus(&sub) || !a.loadManifest(&sub) || len(sub.issues) > 0 {
		a.issues = append(a.issues, sub.issues...)
		return "", nil, nil
	}
	if !reflect.DeepEqual(sub.status, ev.status) {
		a.globalIssue(CodeGraphInvalid, "status", "strict subject and native graph status disagree")
		return "", nil, nil
	}
	live := a.liveEdges(&sub)
	a.checkClosure(&sub, live)
	a.checkSubstitution(&sub, live)
	a.checkSupersession(&sub, live, nil)
	removed, added := substitution(&sub, live)
	if len(removed)+len(added) > 0 {
		a.globalIssue(CodeParentReceiptUnavailable, "depends_on", "%s changed outgoing edges; not recipe-only", sub.slug)
	}
	if a.fatal != nil || len(a.issues) > 0 {
		return "", nil, nil
	}
	var fresh []string
	for _, d := range live {
		if !a.proofs.members[d.Slug] {
			a.proofs.members[d.Slug] = true
			fresh = append(fresh, d.Slug)
		}
	}
	if err := a.proofs.checkLimit(); err != nil {
		return "", nil, err
	}
	lanes, err := a.c.probeFeatureLanes(fresh, nil)
	if err != nil {
		return "", nil, err
	}
	a.issues = append(a.issues, lanes...)
	bound := a.checkParents(live)
	if a.fatal != nil || len(a.issues) > 0 {
		return "", nil, nil
	}
	if !rowsEqual(oldRows(sub.entry), a.proposedRows(bound)) {
		a.globalIssue(CodeParentReceiptUnavailable, "dependencies", "%s historical rows differ from effective outgoing rows; not recipe-only", sub.slug)
		return "", nil, nil
	}
	if err := a.bindModes(); err != nil {
		return "", nil, err
	}
	var parents []ParentRow
	for _, d := range bound {
		parents = append(parents, a.parentRow(d))
	}
	_, id, image, err := a.buildReceipt(&sub, parents, nil)
	return id, image, err
}
