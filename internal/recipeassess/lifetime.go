package recipeassess

import (
	"bytes"
	"encoding/json"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/tesseracode/tesserapatch/internal/recipereceipt"
	"github.com/tesseracode/tesserapatch/internal/workflow"
)

// LifetimeRequest binds a proposed forward use to the consumer's captured
// workspace, HEAD and exact subject. It is not a public verify option.
// Landed and skipped callers set Forward false; ungated recipes need no proof.
type LifetimeRequest struct {
	Root       string
	Slug       string
	Head       string
	Recipe     []byte
	RecipeMode uint32
	Forward    bool
}

type LifetimeOutcome string

const (
	LifetimeNotUsed  LifetimeOutcome = "not-used"
	LifetimeNoSlot   LifetimeOutcome = "no-live-slot"
	LifetimeSelected LifetimeOutcome = "selected"
	LifetimeRefused  LifetimeOutcome = "refused"
)

// LifetimeAnchor contains only fully re-proved claims. It carries no
// publication, report-schema or persistence authority.
type LifetimeAnchor struct {
	Member    string
	Kind      recipereceipt.ReceiptKind
	ReceiptID string
	Base      string
}

// LifetimeSelection retains the read-only capture until consumption.
// Call Recheck immediately before using its result and Close on every path.
// No refusal exposes an unchecked receipt's kind, ID or base.
type LifetimeSelection struct {
	c       *capture
	outcome LifetimeOutcome
	anchor  LifetimeAnchor
	err     error
	closed  bool
}

// SelectLifetime is deliberately separate from Run's manual terminal checks.
// It never stages P6/status/index, builds a plan, emits a report, or stores a
// verdict. No-live-slot means released D15 (including absent/weak sidecars),
// not a successful typed proof. A typed refusal is never sidecar fallthrough.
func SelectLifetime(req LifetimeRequest) *LifetimeSelection {
	s := &LifetimeSelection{outcome: LifetimeNotUsed}
	if !req.Forward {
		return s
	}
	if len(req.Recipe) > recipereceipt.MaxRecipeBytes {
		s.refuse(newRefusal(recipereceipt.CodeLimitExceeded, recipereceipt.ExitPolicy, "captured recipe exceeds the recipe byte limit"))
		return s
	}
	if err := recipereceipt.CheckJSONOwner(req.Slug, "feature", req.Recipe); err != nil {
		s.refuse(err)
		return s
	}
	gated, err := lifetimeHasGate(req.Recipe)
	if err != nil {
		s.refuse(newRefusal(recipereceipt.CodeRecipeInvalid, recipereceipt.ExitPolicy, "captured recipe is undecodable"))
		return s
	}
	if !gated {
		return s
	}
	if err := s.selectForward(req); err != nil {
		s.refuse(err)
	}
	return s
}

// Use the old decoder's operation semantics, one op at a time. This probe
// must not allocate an unbounded operations slice before the typed limits
// apply, or impose new acceptance syntax on a no-use path.
func lifetimeHasGate(raw []byte) (bool, error) {
	d := json.NewDecoder(bytes.NewReader(raw))
	tok, err := d.Token()
	if err != nil || tok != json.Delim('{') {
		return false, fmt.Errorf("recipe is not an object")
	}
	gated := false
	for d.More() {
		tok, err := d.Token()
		if err != nil {
			return false, err
		}
		key, _ := tok.(string)
		if !strings.EqualFold(key, "operations") {
			var ignored json.RawMessage
			if err := d.Decode(&ignored); err != nil {
				return false, err
			}
			continue
		}
		gated = false // legacy decoding uses the last operations member
		tok, err = d.Token()
		if err != nil {
			return false, err
		}
		if tok == nil {
			continue
		}
		if tok != json.Delim('[') {
			return false, fmt.Errorf("operations is not an array")
		}
		for d.More() {
			var op workflow.RecipeOperation
			if err := d.Decode(&op); err != nil {
				return false, err
			}
			gated = gated || op.Type == "write-file" && op.PreimageHash != nil
		}
		if _, err := d.Token(); err != nil {
			return false, err
		}
	}
	if _, err := d.Token(); err != nil {
		return false, err
	}
	return gated, nil
}

func (s *LifetimeSelection) selectForward(req LifetimeRequest) error {
	if _, err := recipereceipt.CanonicalSlug(req.Slug); err != nil {
		return newRefusal(recipereceipt.CodeSlugInvalid, recipereceipt.ExitPolicy, "the subject is not a canonical slug")
	}
	if !hostSupported {
		return newRefusal(recipereceipt.CodeWorkspaceUnsafe, recipereceipt.ExitPolicy, "this host's native snapshot is not qualified for lifetime selection")
	}
	c, err := discoverWorkspace(req.Root)
	if err != nil {
		return err
	}
	s.c = c
	root, err := filepath.Abs(req.Root)
	if err != nil || root != c.root {
		return newRefusal(recipereceipt.CodeWorkspaceUnsafe, recipereceipt.ExitPolicy, "the captured workspace is not the resolved store root")
	}
	a := &assessment{c: c, slug: req.Slug}
	var live [2]liveRead
	for i, kind := range slotKinds {
		r, err := c.read(a.featureRel(slotRel(kind)), capReceipt)
		if err != nil {
			return err
		}
		live[i] = r
	}
	if !live[0].present && !live[1].present {
		s.outcome = LifetimeNoSlot
		return nil // no Git, status, sidecar, or historical slot lookup
	}
	if err := c.probeLanes(req.Slug, false); err != nil {
		return err
	}
	if live[0].present {
		a.action, a.manual = ActionAssess, true
	} else {
		a.action = ActionAdopt
	}
	a.terminal = true
	r, err := c.readRecipe(a.featureRel(relRecipe))
	if err != nil {
		return err
	}
	if !r.present || !bytes.Equal(r.data, req.Recipe) {
		return newRefusal(CodeStalePlan, recipereceipt.ExitPolicy, "the recipe differs from the consumer's captured subject")
	}
	if err := a.rowsThreeFour(); err != nil {
		return err
	}
	if err := c.pinRepo(); err != nil {
		return err
	}
	if err := c.pinHead(); err != nil {
		return err
	}
	if req.Head == "" || c.head != req.Head {
		return newRefusal(CodeStalePlan, recipereceipt.ExitPolicy, "HEAD differs from the consumer's captured commit")
	}
	if err := a.readLifetimeBindings(); err != nil {
		return err
	}
	if err := a.bindModes(); err != nil {
		return err
	}
	a.recipeIdentity = a.identity(a.featureRel(relRecipe))
	if a.recipeIdentity.Mode != req.RecipeMode {
		return newRefusal(CodeStalePlan, recipereceipt.ExitPolicy, "recipe mode differs from the consumer's captured subject")
	}
	if err := a.checkMalformed(); err != nil {
		return err
	}
	if err := a.checkConflict(); err != nil {
		return err
	}
	if err := a.rowSix(); err != nil {
		return err
	}
	if err := a.rowSeven(); err != nil {
		return err
	}
	s.outcome = LifetimeSelected
	s.anchor = LifetimeAnchor{Member: req.Slug, Kind: a.action.kind(), ReceiptID: a.receiptID, Base: a.base}
	return nil
}

func (s *LifetimeSelection) refuse(err error) {
	s.outcome, s.anchor, s.err = LifetimeRefused, LifetimeAnchor{}, err
}

// Recheck returns a claim only while the same captured identities, bytes,
// membership and HEAD still hold. Drift permanently withdraws an earlier
// selection; restoring a pathname does not revive it.
func (s *LifetimeSelection) Recheck() (LifetimeOutcome, *LifetimeAnchor, error) {
	if s.closed {
		s.refuse(newRefusal(CodeStalePlan, recipereceipt.ExitPolicy, "lifetime capture is closed"))
	}
	if !s.closed && s.c != nil {
		if err := s.c.recheck(); err != nil {
			s.refuse(err)
		}
	}
	if s.outcome != LifetimeSelected {
		return s.outcome, nil, s.err
	}
	anchor := s.anchor
	return s.outcome, &anchor, nil
}

func (s *LifetimeSelection) Close() {
	if !s.closed && s.c != nil {
		s.c.close()
	}
	s.closed = true
	s.anchor = LifetimeAnchor{}
}
