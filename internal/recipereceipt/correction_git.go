package recipereceipt

import (
	"bytes"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// Correction proof codes (ADR-024 A9).
const (
	// CodePatchUnparseable is a canonical patch Git cannot parse for
	// patch-id or apply.
	CodePatchUnparseable Code = "patch-unparseable"
)

// CommitInfo is a content-verified commit's tree and parents.
type CommitInfo struct {
	OID     string
	Tree    string
	Parents []string
}

// ReadCommit reads one commit by full OID (content-address verified,
// charged to b) and parses its tree and parent headers.
func (r *Repo) ReadCommit(oid string, b *Budget) (CommitInfo, error) {
	if !isLowerHex(oid, r.oidLen) {
		return CommitInfo{}, refuse(CodeBaseInvalid, "%q is not a full %s object ID", oid, r.objectFormat)
	}
	data, err := r.readObject(CodeHistoryUnavailable, oid, "commit", b)
	if err != nil {
		return CommitInfo{}, err
	}
	header, _, _ := bytes.Cut(data, []byte("\n\n"))
	lines := strings.Split(string(header), "\n")
	tree, ok := strings.CutPrefix(lines[0], "tree ")
	if !ok || !isLowerHex(tree, r.oidLen) {
		return CommitInfo{}, refuse(CodeHistoryUnavailable, "commit %s has a malformed tree header", oid)
	}
	info := CommitInfo{OID: oid, Tree: tree}
	for _, line := range lines[1:] {
		p, ok := strings.CutPrefix(line, "parent ")
		if !ok {
			break
		}
		if !isLowerHex(p, r.oidLen) {
			return CommitInfo{}, refuse(CodeHistoryUnavailable, "commit %s has a malformed parent header", oid)
		}
		info.Parents = append(info.Parents, p)
	}
	return info, nil
}

// IsAncestor reports whether a is an ancestor of, or equal to, d.
func (r *Repo) IsAncestor(a, d string) (bool, error) {
	if a == d {
		return true, nil
	}
	res, err := r.run(CodeHistoryUnavailable, nil, 1<<12, "merge-base", "--is-ancestor", a, d)
	if err != nil {
		return false, err
	}
	switch {
	case res.exit == 0 && len(res.out) == 0:
		return true, nil
	case res.exit == 1 && res.stderr == "" && len(res.out) == 0:
		return false, nil
	}
	return false, r.historyFailure("merge-base", res)
}

// PatchIDStable is `git patch-id --stable` over raw patch bytes. A
// patch with no hunk Git recognizes is patch-unparseable.
func (r *Repo) PatchIDStable(patch []byte) (string, error) {
	res, err := r.run(CodePatchUnparseable, patch, 1<<12, "patch-id", "--stable")
	if err != nil {
		return "", err
	}
	if res.exit != 0 {
		return "", refuse(CodePatchUnparseable, "git patch-id exited %d: %s", res.exit, res.stderr)
	}
	line, _, _ := strings.Cut(string(res.out), "\n")
	fields := strings.Fields(line)
	if len(fields) == 0 {
		return "", refuse(CodePatchUnparseable, "git patch-id found no hunk")
	}
	if !isLowerHex(fields[0], r.oidLen) {
		return "", ioFailure(CodePatchUnparseable, nil, "malformed patch-id output %q", line)
	}
	return fields[0], nil
}

// BlobChange is one path's raw tree change between two commits.
type BlobChange struct {
	Path             string
	OldMode, NewMode string
	OldOID, NewOID   string
	Status           string
}

// diffTreeRaw lists every changed path between two trees, without
// rename detection and with full OIDs.
func (r *Repo) diffTreeRaw(from, to string) ([]BlobChange, error) {
	res, err := r.run(CodeHistoryUnavailable, nil, MaxFileBytes, "diff-tree", "-r", "-z", "--no-renames", "--no-abbrev", "--no-ext-diff", "--no-textconv", from, to)
	if err != nil {
		return nil, err
	}
	if res.exit != 0 {
		return nil, r.historyFailure("diff-tree", res)
	}
	fields := strings.Split(string(res.out), "\x00")
	var out []BlobChange
	for i := 0; i+1 < len(fields); i += 2 {
		head := strings.Fields(strings.TrimPrefix(fields[i], ":"))
		if !strings.HasPrefix(fields[i], ":") || len(head) != 5 {
			return nil, ioFailure(CodeHistoryUnavailable, nil, "malformed diff-tree record %q", fields[i])
		}
		out = append(out, BlobChange{Path: fields[i+1], OldMode: head[0], NewMode: head[1], OldOID: head[2], NewOID: head[3], Status: head[4]})
	}
	if len(fields)%2 != 1 || fields[len(fields)-1] != "" {
		return nil, ioFailure(CodeHistoryUnavailable, nil, "truncated diff-tree output")
	}
	return out, nil
}

// BlobSet returns the raw changes between from and to restricted to
// paths, sorted by path. It is the immutable blob set a landing proof
// binds: pre- and post-image modes and blob OIDs of every patch path.
func (r *Repo) BlobSet(from, to string, paths []string) ([]BlobChange, error) {
	all, err := r.diffTreeRaw(from, to)
	if err != nil {
		return nil, err
	}
	want := map[string]bool{}
	for _, p := range paths {
		want[p] = true
	}
	var out []BlobChange
	for _, c := range all {
		if want[c.Path] {
			out = append(out, c)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Path < out[j].Path })
	return out, nil
}

// BlobSetDigest is the domain-separated digest of a blob set.
func BlobSetDigest(set []BlobChange) (string, error) {
	rows := make([]Value, len(set))
	for i, c := range set {
		rows[i] = Arr(Str(c.Path), Str(c.Status), Str(c.OldMode), Str(c.OldOID), Str(c.NewMode), Str(c.NewOID))
	}
	return DigestCanonical("tpatch.binding-correction-blob-set/v1", Arr(rows...))
}

// LandingPatchCheck is the private-scratch patch proof at a landing.
type LandingPatchCheck struct {
	Forward   bool // the patch applies to the parent tree
	Reverse   bool // the patch reverse-applies to the landing tree
	Postimage bool // parent tree + patch equals the landing on every patch path
	Detail    string
}

// scratch is a private Git index and object store outside the
// repository: Git reads the repository's objects as an alternate and
// writes every new object and index only into the scratch directory.
type scratch struct {
	repo    *Repo
	dir     string
	objects string
}

func (r *Repo) newScratch() (*scratch, error) {
	_, common, err := r.GitDirs()
	if err != nil {
		return nil, err
	}
	objects := filepath.Join(common, "objects")
	if strings.ContainsAny(objects, ":;\n") {
		return nil, refuse(CodeWorkspaceUnsafe, "object directory path %q cannot be named as an alternate", objects)
	}
	dir, err := os.MkdirTemp("", "tpatch-binding-correction-")
	if err != nil {
		return nil, ioFailure(CodeWorkspaceUnsafe, err, "create private scratch")
	}
	s := &scratch{repo: r, dir: dir, objects: objects}
	real, err := filepath.EvalSymlinks(dir)
	if err == nil {
		for _, inside := range []string{r.root, common} {
			base, berr := filepath.EvalSymlinks(inside)
			if berr == nil && (real == base || strings.HasPrefix(real, base+string(filepath.Separator))) {
				err = refuse(CodeWorkspaceUnsafe, "private scratch %s is inside the repository", real)
			}
		}
	}
	if err == nil {
		err = os.Mkdir(filepath.Join(dir, "objects"), 0o700)
	}
	if err != nil {
		s.close()
		if _, ok := AsRefusal(err); ok {
			return nil, err
		}
		return nil, ioFailure(CodeWorkspaceUnsafe, err, "prepare private scratch")
	}
	return s, nil
}

func (s *scratch) close() { _ = os.RemoveAll(s.dir) }

// git runs with the scratch index name and object store.
func (s *scratch) git(index string, stdin []byte, args ...string) (gitOutput, error) {
	env := make([]string, 0, len(s.repo.env)+3)
	for _, e := range s.repo.env {
		name, _ := envName(e)
		switch envKey(name) {
		case "GIT_INDEX_FILE", "GIT_OBJECT_DIRECTORY", "GIT_ALTERNATE_OBJECT_DIRECTORIES":
			continue
		}
		env = append(env, e)
	}
	env = append(env,
		"GIT_INDEX_FILE="+filepath.Join(s.dir, index),
		"GIT_OBJECT_DIRECTORY="+filepath.Join(s.dir, "objects"),
		"GIT_ALTERNATE_OBJECT_DIRECTORIES="+s.objects,
	)
	sr := *s.repo
	sr.env = env
	return sr.run(CodeHistoryUnavailable, stdin, MaxFileBytes, args...)
}

// CheckLandingPatch proves the canonical patch against a landing in
// private scratch: forward apply at the parent tree, reverse apply at
// the landing tree, and the forward result equal to the landing on
// every path the patch names. Nothing is written to the repository's
// index, object store or work tree; the scratch is removed on return.
func (r *Repo) CheckLandingPatch(patch []byte, paths []string, parentTree, landingTree string) (LandingPatchCheck, error) {
	var out LandingPatchCheck
	s, err := r.newScratch()
	if err != nil {
		return out, err
	}
	defer s.close()
	apply := []string{"apply", "--cached", "--whitespace=nowarn"}

	if res, err := s.git("forward", nil, "read-tree", parentTree); err != nil {
		return out, err
	} else if res.exit != 0 {
		return out, r.historyFailure("read-tree", res)
	}
	res, err := s.git("forward", patch, append(apply, "-")...)
	if err != nil {
		return out, err
	}
	out.Forward = res.exit == 0
	if !out.Forward {
		out.Detail = "forward apply at the landing parent: " + res.stderr
	}

	if res, err := s.git("reverse", nil, "read-tree", landingTree); err != nil {
		return out, err
	} else if res.exit != 0 {
		return out, r.historyFailure("read-tree", res)
	}
	res, err = s.git("reverse", patch, append(apply, "--check", "--reverse", "-")...)
	if err != nil {
		return out, err
	}
	out.Reverse = res.exit == 0
	if !out.Reverse && out.Detail == "" {
		out.Detail = "reverse apply at the landing: " + res.stderr
	}
	if !out.Forward {
		return out, nil
	}

	res, err = s.git("forward", nil, "write-tree")
	if err != nil {
		return out, err
	}
	tree, ok := strings.CutSuffix(string(res.out), "\n")
	if res.exit != 0 || !ok || !isLowerHex(tree, r.oidLen) {
		return out, ioFailure(CodeHistoryUnavailable, res.err, "scratch write-tree: %s", res.stderr)
	}
	diff, err := s.diffTrees(tree, landingTree)
	if err != nil {
		return out, err
	}
	want := map[string]bool{}
	for _, p := range paths {
		want[p] = true
	}
	out.Postimage = true
	for _, c := range diff {
		if want[c] {
			out.Postimage = false
			if out.Detail == "" {
				out.Detail = "landing differs from the patched parent at " + c
			}
			break
		}
	}
	return out, nil
}

func (s *scratch) diffTrees(a, b string) ([]string, error) {
	res, err := s.git("forward", nil, "diff-tree", "-r", "-z", "--no-renames", "--name-only", "--no-ext-diff", "--no-textconv", a, b)
	if err != nil {
		return nil, err
	}
	if res.exit != 0 {
		return nil, s.repo.historyFailure("diff-tree", res)
	}
	var out []string
	for _, p := range strings.Split(string(res.out), "\x00") {
		if p != "" {
			out = append(out, p)
		}
	}
	return out, nil
}
