package recipereceipt

import (
	"bytes"
	"cmp"
	"slices"
)

const MaxEffectTransitions = 256

// EffectState describes a regular file. The zero value means absent.
type EffectState struct {
	Mode, OID string
}

type EffectChange struct {
	Path          string
	Before, After EffectState
}

type EffectTransition struct {
	Commit, Parent, Tree, ParentTree string
	Changes                          []EffectChange
}

// EffectHistory observes (landing, captured commit] in chronological order.
// It neither identifies landings nor decides whether any touch is explained.
func (c *CommittedReader) EffectHistory(landing string) ([]EffectTransition, error) {
	if err := c.repo.CheckHistory(); err != nil {
		return nil, err
	}
	if !isLowerHex(landing, c.repo.oidLen) {
		return nil, refuse(CodeBaseInvalid, "effect landing requires a full commit OID")
	}
	var out []EffectTransition
	var after map[string]EffectState
	verified := make(map[string]bool)
	for oid := c.commit; ; {
		if oid != landing && len(out) == MaxEffectTransitions {
			return nil, refuse(CodeLimitExceeded, "more than %d effect transitions", MaxEffectTransitions)
		}
		tree, parent, err := c.effectCommit(oid)
		if err != nil {
			return nil, err
		}
		if oid != landing && parent == "" {
			return nil, refuse(CodeHistoryUnavailable, "effect landing not reached")
		}
		before := make(map[string]EffectState)
		if err := c.effectFiles(tree, "", before, verified); err != nil {
			return nil, err
		}
		if after != nil {
			step := &out[len(out)-1]
			step.ParentTree = tree
			if err := c.effectChanges(step, before, after); err != nil {
				return nil, err
			}
		}
		if oid == landing {
			slices.Reverse(out)
			return out, nil
		}
		if err := c.budget.Charge(int64(4 * c.repo.oidLen)); err != nil {
			return nil, err
		}
		out = append(out, EffectTransition{Commit: oid, Parent: parent, Tree: tree})
		after, oid = before, parent
	}
}

// Read original headers, not a revision walk. Reject late or duplicate
// parents rather than treating a malformed merge as a linear commit.
func (c *CommittedReader) effectCommit(oid string) (string, string, error) {
	data, err := c.repo.readObject(CodeHistoryUnavailable, oid, "commit", c.budget)
	if err != nil {
		return "", "", err
	}
	header, _, complete := bytes.Cut(data, []byte("\n\n"))
	tree, ok := c.repo.commitTree(data)
	if !complete || !ok || bytes.IndexByte(header, 0) >= 0 || (oid == c.commit && tree != c.root) {
		return "", "", refuse(CodeHistoryUnavailable, "invalid effect commit %s", oid)
	}
	_, rest, _ := bytes.Cut(header, []byte("\n"))
	parent := ""
	first := true
	for line := range bytes.SplitSeq(rest, []byte("\n")) {
		key, value, found := bytes.Cut(line, []byte(" "))
		if !found || bytes.Equal(key, []byte("tree")) {
			return "", "", refuse(CodeHistoryUnavailable, "invalid effect header at %s", oid)
		}
		if bytes.Equal(key, []byte("parent")) {
			if !first || len(value) != c.repo.oidLen || !isLowerHex(string(value), c.repo.oidLen) {
				return "", "", refuse(CodeHistoryUnavailable, "nonlinear or invalid parent at %s", oid)
			}
			parent = string(value)
		}
		first = false
	}
	return tree, parent, nil
}

func (c *CommittedReader) effectFiles(tree, prefix string, files map[string]EffectState, verified map[string]bool) error {
	entries, err := c.tree(tree)
	if err != nil {
		return err
	}
	if prefix != "" && len(entries) == 0 {
		return refuse(CodeProofUnsupported, "empty subtree in effect history")
	}
	for _, e := range entries {
		n := len(prefix) + len(e.name)
		if n > MaxRelativePathBytes || len(e.name) > MaxPathComponentBytes {
			return refuse(CodeLimitExceeded, "effect path too long")
		}
		if componentProblem(e.name) != "" || asciiEqualFold(e.name, ".git") {
			return refuse(CodeProofUnsupported, "unsupported effect path component")
		}
		// Cached subtrees can expand many times. Reserve each expanded
		// path and its identity before constructing the snapshot entry.
		if err := c.budget.Charge(int64(n + 1 + len(e.mode) + len(e.oid))); err != nil {
			return err
		}
		path := prefix + e.name
		switch e.mode {
		case rawModeTree:
			if err := c.effectFiles(e.oid, path+"/", files, verified); err != nil {
				return err
			}
		case modeRegular, modeExecutable:
			if !verified[e.oid] {
				if _, err := c.repo.readObject(CodeHistoryUnavailable, e.oid, "blob", c.budget); err != nil {
					return err
				}
				verified[e.oid] = true
			}
			files[path] = EffectState{e.mode, e.oid}
		default:
			return refuse(CodeProofUnsupported, "unsupported effect entry at %s", path)
		}
	}
	return nil
}

func (c *CommittedReader) effectChanges(step *EffectTransition, before, after map[string]EffectState) error {
	add := func(path string, a, b EffectState) error {
		if err := c.budget.Charge(int64(len(path) + len(a.Mode) + len(a.OID) + len(b.Mode) + len(b.OID))); err != nil {
			return err
		}
		step.Changes = append(step.Changes, EffectChange{path, a, b})
		return nil
	}
	for path, a := range before {
		if b := after[path]; a != b {
			if err := add(path, a, b); err != nil {
				return err
			}
		}
	}
	for path, b := range after {
		if _, found := before[path]; !found {
			if err := add(path, EffectState{}, b); err != nil {
				return err
			}
		}
	}
	slices.SortFunc(step.Changes, func(a, b EffectChange) int { return cmp.Compare(a.Path, b.Path) })
	return nil
}
