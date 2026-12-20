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
// Equal subtrees and unchanged blobs need not be available locally.
// It neither identifies landings nor decides whether any touch is explained.
func (c *CommittedReader) EffectHistory(landing string) ([]EffectTransition, error) {
	if err := c.repo.CheckHistory(); err != nil {
		return nil, err
	}
	if !isLowerHex(landing, c.repo.oidLen) {
		return nil, refuse(CodeBaseInvalid, "effect landing requires a full commit OID")
	}
	var out []EffectTransition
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
		if len(out) != 0 {
			step := &out[len(out)-1]
			step.ParentTree = tree
			if err := c.effectChanges(step, "", tree, step.Tree, verified); err != nil {
				return nil, err
			}
			slices.SortFunc(step.Changes, func(a, b EffectChange) int { return cmp.Compare(a.Path, b.Path) })
		}
		if oid == landing {
			slices.Reverse(out)
			return out, nil
		}
		if err := c.budget.Charge(int64(4 * c.repo.oidLen)); err != nil {
			return nil, err
		}
		out = append(out, EffectTransition{Commit: oid, Parent: parent, Tree: tree})
		oid = parent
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

// Git sorts directories as name+"/". Pair by literal name instead, without
// reordering the reader's cache. Charge each visit, including shared aliases.
func (c *CommittedReader) effectEntries(tree, prefix string) ([]treeEntry, error) {
	if tree == "" {
		return nil, nil
	}
	entries, err := c.tree(tree)
	if err != nil {
		return nil, err
	}
	if prefix != "" && len(entries) == 0 {
		return nil, refuse(CodeProofUnsupported, "empty subtree in effect history")
	}
	for _, e := range entries {
		if err := c.budget.Charge(int64(len(prefix) + len(e.name) + 1 + len(e.mode) + len(e.oid))); err != nil {
			return nil, err
		}
	}
	entries = slices.Clone(entries)
	slices.SortFunc(entries, func(a, b treeEntry) int { return cmp.Compare(a.name, b.name) })
	return entries, nil
}

func (c *CommittedReader) verifyHistoryBlob(oid string) error {
	b := c.budget
	if b.diagnosticTotal == 0 || c.repo.correctionRead != nil {
		_, err := c.repo.readObject(CodeHistoryUnavailable, oid, "blob", b)
		return err
	}
	// The body is verified and discarded here, never cached or replayed.
	_, err := c.repo.readObjectLimited(CodeHistoryUnavailable, oid, "blob", b.fileLimit(), func(n int64) error { return b.reserve(n, true) })
	return err
}

func (c *CommittedReader) effectChanges(step *EffectTransition, prefix, before, after string, verified map[string]bool) error {
	if before == after {
		return nil
	}
	left, err := c.effectEntries(before, prefix)
	if err != nil {
		return err
	}
	right, err := c.effectEntries(after, prefix)
	if err != nil {
		return err
	}
	for len(left) > 0 || len(right) > 0 {
		var a, b treeEntry
		if len(left) > 0 && (len(right) == 0 || left[0].name <= right[0].name) {
			a, left = left[0], left[1:]
		}
		if len(right) > 0 && (a.name == "" || a.name == right[0].name) {
			b, right = right[0], right[1:]
		}
		if a == b {
			continue
		}
		name := cmp.Or(a.name, b.name)
		if len(prefix)+len(name) > MaxRelativePathBytes || len(name) > MaxPathComponentBytes {
			return refuse(CodeLimitExceeded, "effect path too long")
		}
		if componentProblem(name) != "" || asciiEqualFold(name, ".git") {
			return refuse(CodeProofUnsupported, "unsupported effect path component")
		}
		path := prefix + name
		var trees [2]string
		var files [2]EffectState
		for i, e := range [...]treeEntry{a, b} {
			switch e.mode {
			case "":
				continue
			case rawModeTree:
				trees[i] = e.oid
			case modeRegular, modeExecutable:
				if !verified[e.oid] {
					if err := c.verifyHistoryBlob(e.oid); err != nil {
						return err
					}

					verified[e.oid] = true
				}
				files[i] = EffectState{e.mode, e.oid}
			default:
				return refuse(CodeProofUnsupported, "unsupported effect entry at %s", path)
			}
		}
		if files[0] != files[1] {
			x, y := files[0], files[1]
			if err := c.budget.Charge(int64(len(path) + len(x.Mode) + len(x.OID) + len(y.Mode) + len(y.OID))); err != nil {
				return err
			}
			step.Changes = append(step.Changes, EffectChange{path, x, y})
		}
		if trees[0] != trees[1] {
			if err := c.effectChanges(step, path+"/", trees[0], trees[1], verified); err != nil {
				return err
			}
		}
	}
	return nil
}
