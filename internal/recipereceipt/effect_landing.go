package recipereceipt

import (
	"bytes"
	"errors"
	"fmt"
	"maps"
)

// ChargeEffectInput reserves one external evidence input on the replay budget.
func (c *CommittedReader) ChargeEffectInput(n int64) error {
	if n > MaxFileBytes {
		return refuse(CodeLimitExceeded, "effect input exceeds %d bytes", MaxFileBytes)
	}
	return c.budget.Charge(n)
}

func (c *CommittedReader) EffectTree() string { return c.root }

// EffectTrailers uses the native index for discovery only. Reparse the
// original messages, never an attribution extension or recoded log text.
func (c *CommittedReader) EffectTrailers() ([]TrailerCommit, error) {
	if err := c.repo.CheckHistory(); err != nil {
		return nil, err
	}
	hints, err := c.repo.TrailerCommits(c.commit)
	if err != nil {
		return nil, err
	}
	for i := range hints {
		h := &hints[i]
		if err := c.budget.Charge(int64(len(h.Body) + len(h.OID)*(1+len(h.Parents)))); err != nil {
			return nil, err
		}
		raw, err := c.repo.readObject(CodeHistoryUnavailable, h.OID, "commit", c.budget)
		if err != nil {
			return nil, err
		}
		header, body, ok := bytes.Cut(raw, []byte("\n\n"))
		if !ok || !matchingCommitHeader(string(header), h.Parents, c.repo.oidLen) ||
			bytes.ContainsAny(raw, "\x00") || string(body) != h.Body {
			return nil, refuse(CodeHistoryUnavailable, "inconsistent original landing message at %s", h.OID)
		}
		t := ParseLandingTrailers(h.Body)
		h.Feature, h.PatchSHA256, h.RecipeSHA256, h.BaseCommit = t.Feature, t.PatchSHA256, t.RecipeSHA256, t.BaseCommit
	}
	return hints, nil
}

// CheckEffectUpper verifies the generation source on the same proof budget.
func (c *CommittedReader) CheckEffectUpper(oid string) error {
	_, err := c.repo.ReadCommit(oid, c.budget)
	return err
}

// EffectView opens an original commit without resetting the proof budget or caches.
func (c *CommittedReader) EffectView(oid string) (*CommittedReader, error) {
	if !isLowerHex(oid, c.repo.oidLen) {
		return nil, refuse(CodeBaseInvalid, "effect view requires a full commit OID")
	}
	tree, _, err := c.effectCommit(oid)
	if err != nil {
		return nil, err
	}
	view := *c
	view.commit, view.root = oid, tree
	return &view, nil
}

func landingLimitContext(phase string, err error) error {
	if CodeOf(err) == CodeLimitExceeded {
		return fmt.Errorf("%s: %w", phase, err)
	}
	return err
}

// EffectLanding pairs the landing separately: it does not consume one
// of the 256 transitions allowed *after* it. All views share one budget.
func (c *CommittedReader) EffectLanding(oid, base string) (*CommittedReader, EffectTransition, []EffectTransition, error) {
	later, err := c.EffectHistory(oid)
	if err != nil {
		return nil, EffectTransition{}, nil, landingLimitContext("post-landing history", err)
	}
	tree, parent, err := c.effectCommit(oid)
	if err != nil {
		return nil, EffectTransition{}, nil, landingLimitContext("landing commit", err)
	}
	if parent == "" || parent != base {
		return nil, EffectTransition{}, nil, refuse(CodeBaseInvalid, "landing parent differs from base")
	}
	view := *c
	view.commit, view.root = oid, tree
	steps, err := view.EffectHistory(base)
	if err != nil {
		return nil, EffectTransition{}, nil, landingLimitContext("landing transition", err)
	}
	return &view, steps[0], later, nil
}

// EffectRecipe executes only at the verified immediate parent.
func (c *CommittedReader) EffectRecipe(raw []byte, slug string, pre Prerequisites, base string) (*Recipe, *ProofResult, error) {
	v, err := ValidateRecipe(raw, slug, pre, c.budget)
	if err != nil {
		return nil, nil, err
	}
	b, err := c.repo.ValidateBase(v, base, c.commit)
	if err != nil {
		return nil, nil, err
	}
	proof, err := b.Prove()
	return v.Recipe(), proof, err
}

// EffectPatch compares the *whole* isolated index, not a projection
// onto paths claimed by the patch parser.
func (c *CommittedReader) EffectPatch(raw []byte, id string, delta []EffectChange) (match bool, err error) {
	if err := c.repo.PatchApplyParses(raw); err != nil {
		return false, err
	}
	got, err := c.repo.PatchIDStable(raw)
	if err != nil || got != id {
		return false, err
	}
	before, after := map[string]pathEntry{}, map[string]pathEntry{}
	for _, d := range delta {
		if d.Before.OID != "" {
			before[d.Path] = pathEntry{d.Before.Mode, "blob", d.Before.OID}
		}
		if d.After.OID != "" {
			after[d.Path] = pathEntry{d.After.Mode, "blob", d.After.OID}
		}
	}
	s, err := c.repo.newScratch()
	if err != nil {
		return false, err
	}
	defer func() {
		if e := s.close(); e != nil {
			match, err = false, errors.Join(e, err)
		}
	}()
	patched, detail, err := s.patchedEntries(raw, before, c.budget)
	return err == nil && detail == "" && maps.Equal(patched, after), err
}
