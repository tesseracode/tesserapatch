package recipereceipt

import (
	"errors"
	"path/filepath"
	"strings"
)

// This file exposes the literal committed-namespace reads slice 1b's
// assessment needs (A7.2 steps 3–4): the captured HEAD H, the Git
// storage directories to bind, and component-by-component tree/blob
// reads at H through the same hardened Repo, typed object reader,
// strict tree parser and shared Budget as the proof. No path
// expression, pathspec, index, filter or live-file fallback is used.

// HeadCommit captures H: the full OID HEAD names, which must be a commit
// that is locally present. It runs `rev-parse --verify --quiet HEAD`
// (no revision expression of the caller's) and then reads the object
// type by OID. An unborn HEAD, a missing object or a non-commit is
// history-unavailable; a child that cannot run is host I/O.
func (r *Repo) HeadCommit() (string, error) {
	if r.oidLen == 0 {
		if r.historyErr != nil {
			return "", r.historyErr
		}
		return "", refuse(CodeHistoryUnavailable, "repository object format is unknown")
	}
	res, err := r.run(CodeHistoryUnavailable, nil, 1<<10, "rev-parse", "--verify", "--quiet", "HEAD")
	if err != nil {
		return "", err
	}
	if res.exit == 1 && len(res.out) == 0 {
		return "", refuse(CodeHistoryUnavailable, "HEAD does not name a commit (unborn branch)")
	}
	if res.exit != 0 {
		return "", ioFailure(CodeHistoryUnavailable, res.err, "git rev-parse HEAD exited %d: %s", res.exit, res.stderr)
	}
	head, ok := strings.CutSuffix(string(res.out), "\n")
	if !ok || !isLowerHex(head, r.oidLen) {
		return "", ioFailure(CodeHistoryUnavailable, nil, "malformed HEAD answer %q", res.out)
	}
	// HEAD has its own capture and recheck. Neither may consume a slot
	// in the bounded set of objects observed for individual features.
	typ, err := r.lookupObjectType(CodeHistoryUnavailable, head, nil)
	if err != nil {
		return "", err
	}
	if typ != "commit" {
		return "", refuse(CodeHistoryUnavailable, "HEAD %s is a %s", head, typ)
	}
	return head, nil
}

// GitDirs returns the absolute private (`--git-dir`) and common
// (`--git-common-dir`) Git directories of this worktree, as Git reports
// them, so the caller can bind their native identities. Any failure is
// ladder row 2 (workspace-unsafe): without them the root binding is
// incomplete.
func (r *Repo) GitDirs() (private, common string, err error) {
	res, err := r.run(CodeWorkspaceUnsafe, nil, 1<<16, "rev-parse", "--path-format=absolute", "--git-dir", "--git-common-dir")
	if err != nil {
		return "", "", err
	}
	if res.exit != 0 {
		return "", "", ioFailure(CodeWorkspaceUnsafe, res.err, "git rev-parse --git-dir exited %d: %s", res.exit, res.stderr)
	}
	lines := strings.Split(string(res.out), "\n")
	if len(lines) != 3 || lines[2] != "" || !filepath.IsAbs(lines[0]) || !filepath.IsAbs(lines[1]) {
		return "", "", ioFailure(CodeWorkspaceUnsafe, nil, "unexpected rev-parse --git-dir output")
	}
	return lines[0], lines[1], nil
}

// CheckBaseSpelling is ladder row 6's first three conditions
// (base-missing, base-ambiguous, base-invalid) decided from the
// assertion alone, exactly as ValidateBase applies them. Slice 1b uses
// it to report a malformed assertion before comparing base sources.
func (r *Repo) CheckBaseSpelling(assertion string) error { return r.checkBaseSpelling(assertion) }

// EntryKind classifies one committed path.
type EntryKind string

const (
	EntryAbsent EntryKind = "absent"
	EntryBlob   EntryKind = "blob"
	EntryTree   EntryKind = "tree"
)

// Committed modes a Lookup can report.
const (
	CommittedModeRegular    = modeRegular
	CommittedModeExecutable = modeExecutable
	CommittedModeTree       = rawModeTree
)

// CommittedEntry is one literal lookup result at the reader's commit.
// Absent is reported only after the complete parent tree was read and
// parsed. A blob carries its mode, OID and (when read) exact bytes; a
// tree carries its OID and sorted entry names.
type CommittedEntry struct {
	Kind  EntryKind
	Mode  string
	OID   string
	Data  []byte
	Names []string
}

// CommittedReader reads one commit's namespace by literal components.
// Every tree and blob it reads is content-address verified and charged
// once to the shared Budget. It is not safe for concurrent use.
type CommittedReader struct {
	repo   *Repo
	budget *Budget
	commit string
	root   string
	trees  map[string][]treeEntry
}

// NewCommittedReader reads commit's object (charged to budget) and
// pins its root tree. The commit must be a full OID of the repository's
// format; a missing or wrong-typed object is history-unavailable.
//
// Unlike ValidateBase it does not refuse shallow, grafted or alternate
// history: a committed namespace read at H only needs H's own tree,
// which those conditions do not alter (replacement objects and lazy
// fetch stay disabled, and every object is hash-verified). The proof
// still refuses such history at its row 6 position. An unknown object
// format refuses here with the deferred history refusal.
func (r *Repo) NewCommittedReader(commit string, budget *Budget) (*CommittedReader, error) {
	if r.oidLen == 0 {
		if r.historyErr != nil {
			return nil, r.historyErr
		}
		return nil, refuse(CodeHistoryUnavailable, "repository object format is unknown")
	}
	if budget == nil {
		budget = NewBudget()
	}
	if !isLowerHex(commit, r.oidLen) {
		return nil, ioFailure(CodeHistoryUnavailable, nil, "commit %q is not a full OID", commit)
	}
	data, err := r.readObject(CodeHistoryUnavailable, commit, "commit", budget)
	if err != nil {
		var wt wrongTypeError
		if errors.As(err, &wt) {
			return nil, refuse(CodeHistoryUnavailable, "%s is a %s, not a commit", commit, wt.got)
		}
		return nil, err
	}
	tree, ok := r.commitTree(data)
	if !ok {
		return nil, refuse(CodeHistoryUnavailable, "commit %s has a malformed tree header", commit)
	}
	return &CommittedReader{repo: r, budget: budget, commit: commit, root: tree, trees: map[string][]treeEntry{}}, nil
}

// Commit returns the commit this reader is pinned to.
func (c *CommittedReader) Commit() string { return c.commit }

func (c *CommittedReader) tree(oid string) ([]treeEntry, error) {
	if entries, ok := c.trees[oid]; ok {
		return entries, nil
	}
	data, err := c.repo.readObject(CodeHistoryUnavailable, oid, "tree", c.budget)
	if err != nil {
		var wt wrongTypeError
		if errors.As(err, &wt) {
			return nil, refuse(CodeProofUnsupported, "object %s is a %s, not a tree", oid, wt.got)
		}
		return nil, err
	}
	entries, err := c.repo.parseTree(oid, data)
	if err != nil {
		return nil, err
	}
	c.trees[oid] = entries
	return entries, nil
}

// Lookup resolves a slash-separated repository-relative path one
// literal component at a time from the commit's root tree. A missing
// name after a complete parent lookup is EntryAbsent. A symlink or
// gitlink on the path, or a blob where a directory is needed, is
// proof-unsupported, never absence; a missing object is
// history-unavailable. A regular blob (100644/100755) at the leaf is
// read in full only when read is true: its size is checked against
// limit first (limit-exceeded at limit+1) and charged to the Budget.
// A symlink or gitlink leaf is proof-unsupported.
func (c *CommittedReader) Lookup(path string, limit int64, read bool) (CommittedEntry, error) {
	components := strings.Split(path, "/")
	for _, comp := range components {
		if comp == "" || comp == "." || comp == ".." {
			return CommittedEntry{}, &Refusal{Code: CodeUsage, Exit: ExitIO, Detail: "committed lookup path " + path + " is not canonical"}
		}
	}
	treeOID := c.root
	for i, comp := range components {
		entries, err := c.tree(treeOID)
		if err != nil {
			return CommittedEntry{}, err
		}
		var found *treeEntry
		for j := range entries {
			if entries[j].name == comp {
				found = &entries[j]
				break
			}
		}
		if found == nil {
			return CommittedEntry{Kind: EntryAbsent}, nil
		}
		prefix := strings.Join(components[:i+1], "/")
		last := i == len(components)-1
		switch found.mode {
		case rawModeSymlink:
			return CommittedEntry{}, refuse(CodeProofUnsupported, "%s is a symlink at %s", prefix, c.commit)
		case rawModeGitlink:
			return CommittedEntry{}, refuse(CodeProofUnsupported, "%s is a gitlink at %s", prefix, c.commit)
		case rawModeTree:
			if last {
				sub, err := c.tree(found.oid)
				if err != nil {
					return CommittedEntry{}, err
				}
				names := make([]string, 0, len(sub))
				for _, e := range sub {
					names = append(names, e.name)
				}
				return CommittedEntry{Kind: EntryTree, Mode: rawModeTree, OID: found.oid, Names: names}, nil
			}
			treeOID = found.oid
		default: // modeRegular, modeExecutable
			if !last {
				return CommittedEntry{}, refuse(CodeProofUnsupported, "%s is a file, not a directory, at %s", prefix, c.commit)
			}
			entry := CommittedEntry{Kind: EntryBlob, Mode: found.mode, OID: found.oid}
			if !read {
				return entry, nil
			}
			data, err := c.readBlob(found.oid, limit)
			if err != nil {
				return CommittedEntry{}, err
			}
			entry.Data = data
			return entry, nil
		}
	}
	return CommittedEntry{}, refuse(CodeProofUnsupported, "empty committed path")
}

func (c *CommittedReader) FileLimit() int64 { return c.budget.fileLimit() }

func (c *CommittedReader) readBlob(oid string, limit int64) ([]byte, error) {
	if limit < 0 || limit > c.FileLimit() {
		limit = c.FileLimit()
	}
	res, err := c.repo.run(CodeHistoryUnavailable, []byte(oid+"\n"), 1<<10, "cat-file", "--batch-check")
	if err != nil {
		return nil, err
	}
	line, ok := strings.CutSuffix(string(res.out), "\n")
	if !ok || strings.Contains(line, "\n") {
		return nil, ioFailure(CodeHistoryUnavailable, res.err, "malformed cat-file --batch-check reply %q: %s", res.out, res.stderr)
	}
	typ, size, missing, err := parseObjectHeader(CodeHistoryUnavailable, oid, line)
	if err != nil {
		return nil, err
	}
	if missing {
		return nil, refuse(CodeHistoryUnavailable, "object %s is missing locally", oid)
	}
	if res.exit != 0 {
		return nil, ioFailure(CodeHistoryUnavailable, res.err, "cat-file --batch-check exited %d: %s", res.exit, res.stderr)
	}
	if typ != "blob" {
		return nil, refuse(CodeProofUnsupported, "object %s is a %s, not a blob", oid, typ)
	}
	if size > limit {
		return nil, refuse(CodeLimitExceeded, "blob %s is %d bytes, cap %d", oid, size, limit)
	}
	return c.repo.readObject(CodeHistoryUnavailable, oid, "blob", c.budget)
}
