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
// repository. Git never writes an object that already exists in an
// object store it can see: it refreshes that object's timestamp
// instead. So the repository's objects are an alternate only for
// commands that write no object (read-tree and apply --check), and the
// postimage is built in a second store with no alternate, seeded by
// streaming the parent's blobs into it.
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
	for _, sub := range []string{"objects", "post-objects"} {
		if err == nil {
			err = os.Mkdir(filepath.Join(dir, sub), 0o700)
		}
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

// with returns the repository bound to a scratch index and object
// store. Only the read-only store names the repository's objects as an
// alternate.
func (s *scratch) with(index string, readOnly bool) *Repo {
	env := make([]string, 0, len(s.repo.env)+3)
	for _, e := range s.repo.env {
		name, _ := envName(e)
		switch envKey(name) {
		case "GIT_INDEX_FILE", "GIT_OBJECT_DIRECTORY", "GIT_ALTERNATE_OBJECT_DIRECTORIES":
			continue
		}
		env = append(env, e)
	}
	env = append(env, "GIT_INDEX_FILE="+filepath.Join(s.dir, index))
	if readOnly {
		env = append(env,
			"GIT_OBJECT_DIRECTORY="+filepath.Join(s.dir, "objects"),
			"GIT_ALTERNATE_OBJECT_DIRECTORIES="+s.objects)
	} else {
		env = append(env, "GIT_OBJECT_DIRECTORY="+filepath.Join(s.dir, "post-objects"))
	}
	sr := *s.repo
	sr.env = env
	return &sr
}

// git runs a command that writes no object, with the repository's
// objects readable as an alternate.
func (s *scratch) git(index string, stdin []byte, args ...string) (gitOutput, error) {
	return s.with(index, true).run(CodeHistoryUnavailable, stdin, MaxFileBytes, args...)
}

// post runs a command against the isolated postimage store.
func (s *scratch) post(stdin []byte, args ...string) (gitOutput, error) {
	return s.with("post", false).run(CodeHistoryUnavailable, stdin, MaxFileBytes, args...)
}

// CheckLandingPatch proves the canonical patch against a landing in
// private scratch: forward apply at the parent tree, reverse apply at
// the landing tree, and the forward result equal to the landing on
// every path the patch names. Nothing is written to the repository's
// index, object store or work tree, not even an object timestamp; the
// scratch is removed on return.
func (r *Repo) CheckLandingPatch(patch []byte, paths []string, parentTree, landingTree string) (LandingPatchCheck, error) {
	var out LandingPatchCheck
	s, err := r.newScratch()
	if err != nil {
		return out, err
	}
	defer s.close()
	check := []string{"apply", "--cached", "--check", "--whitespace=nowarn"}

	if res, err := s.git("forward", nil, "read-tree", parentTree); err != nil {
		return out, err
	} else if res.exit != 0 {
		return out, r.historyFailure("read-tree", res)
	}
	res, err := s.git("forward", patch, append(check, "-")...)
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
	res, err = s.git("reverse", patch, append(check, "--reverse", "-")...)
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

	parent, err := r.entriesAt(parentTree, paths)
	if err != nil {
		return out, err
	}
	landing, err := r.entriesAt(landingTree, paths)
	if err != nil {
		return out, err
	}
	patched, detail, err := s.patchedEntries(patch, parent)
	if err != nil || detail != "" {
		out.Detail = detail
		return out, err
	}
	out.Postimage = true
	sorted := append([]string(nil), paths...)
	sort.Strings(sorted)
	for _, p := range sorted {
		if patched[p] != landing[p] {
			out.Postimage = false
			if out.Detail == "" {
				out.Detail = "landing differs from the patched parent at " + p
			}
			break
		}
	}
	return out, nil
}

// pathEntry is one non-tree entry: mode, type and object ID.
type pathEntry struct{ mode, kind, oid string }

// entriesAt reads the entries of tree at exactly paths; a path that is
// absent or names a directory has no entry.
func (r *Repo) entriesAt(tree string, paths []string) (map[string]pathEntry, error) {
	want := map[string]bool{}
	for _, p := range paths {
		want[p] = true
	}
	out := map[string]pathEntry{}
	for _, chunk := range pathChunks(paths) {
		args := append([]string{"--literal-pathspecs", "ls-tree", "-r", "-z", "--full-tree", tree, "--"}, chunk...)
		res, err := r.run(CodeHistoryUnavailable, nil, MaxFileBytes, args...)
		if err != nil {
			return nil, err
		}
		if res.exit != 0 {
			return nil, r.historyFailure("ls-tree", res)
		}
		records := strings.Split(string(res.out), "\x00")
		if records[len(records)-1] != "" {
			return nil, ioFailure(CodeHistoryUnavailable, nil, "truncated ls-tree output")
		}
		for _, rec := range records[:len(records)-1] {
			head, path, ok := strings.Cut(rec, "\t")
			f := strings.Fields(head)
			if !ok || len(f) != 3 || !isLowerHex(f[2], r.oidLen) {
				return nil, ioFailure(CodeHistoryUnavailable, nil, "malformed ls-tree record %q", rec)
			}
			if want[path] {
				out[path] = pathEntry{mode: f[0], kind: f[1], oid: f[2]}
			}
		}
	}
	return out, nil
}

// pathChunks bounds each ls-tree argument list well below ARG_MAX.
func pathChunks(paths []string) [][]string {
	const budget = 64 << 10
	var out [][]string
	var cur []string
	size := 0
	for _, p := range paths {
		if len(cur) > 0 && size+len(p)+1 > budget {
			out, cur, size = append(out, cur), nil, 0
		}
		cur, size = append(cur, p), size+len(p)+1
	}
	if len(cur) > 0 {
		out = append(out, cur)
	}
	return out
}

// patchedEntries applies the patch to an index of the parent's patch
// paths in the isolated store and returns the resulting entries. A
// nonempty detail reports an apply that failed there.
func (s *scratch) patchedEntries(patch []byte, parent map[string]pathEntry) (map[string]pathEntry, string, error) {
	keys := make([]string, 0, len(parent))
	for p := range parent {
		keys = append(keys, p)
	}
	sort.Strings(keys)
	var info bytes.Buffer
	for _, p := range keys {
		e := parent[p]
		if e.kind == "blob" {
			if err := s.importBlob(e.oid); err != nil {
				return nil, "", err
			}
		}
		info.WriteString(e.mode + " " + e.kind + " " + e.oid + "\t" + p + "\x00")
	}
	if res, err := s.post(info.Bytes(), "update-index", "-z", "--index-info"); err != nil {
		return nil, "", err
	} else if res.exit != 0 {
		return nil, "", s.repo.historyFailure("update-index", res)
	}
	res, err := s.post(patch, "apply", "--cached", "--whitespace=nowarn", "-")
	if err != nil {
		return nil, "", err
	}
	if res.exit != 0 {
		return nil, "forward apply at the patch paths of the landing parent: " + res.stderr, nil
	}
	res, err = s.post(nil, "ls-files", "-s", "-z")
	if err != nil {
		return nil, "", err
	}
	if res.exit != 0 {
		return nil, "", s.repo.historyFailure("ls-files", res)
	}
	records := strings.Split(string(res.out), "\x00")
	if records[len(records)-1] != "" {
		return nil, "", ioFailure(CodeHistoryUnavailable, nil, "truncated ls-files output")
	}
	out := map[string]pathEntry{}
	for _, rec := range records[:len(records)-1] {
		head, path, ok := strings.Cut(rec, "\t")
		f := strings.Fields(head)
		if !ok || len(f) != 3 || f[2] != "0" || !isLowerHex(f[1], s.repo.oidLen) {
			return nil, "", ioFailure(CodeHistoryUnavailable, nil, "malformed ls-files record %q", rec)
		}
		kind := "blob"
		if f[0] == "160000" {
			kind = "commit"
		}
		out[path] = pathEntry{mode: f[0], kind: kind, oid: f[1]}
	}
	return out, "", nil
}

// importBlob streams one repository blob into the isolated store and
// verifies that it hashes to its object ID there.
func (s *scratch) importBlob(oid string) error {
	src := s.repo.command("cat-file", "blob", oid)
	dst := s.with("post", false).command("hash-object", "-w", "--no-filters", "--stdin")
	rd, wr, err := os.Pipe()
	if err != nil {
		return ioFailure(CodeHistoryUnavailable, err, "pipe blob %s", oid)
	}
	srcErr, dstErr := &capBuffer{limit: 4096}, &capBuffer{limit: 4096}
	got := &capBuffer{limit: 256}
	src.Stdout, src.Stderr = wr, srcErr
	dst.Stdin, dst.Stdout, dst.Stderr = rd, got, dstErr
	if err := src.Start(); err != nil {
		rd.Close()
		wr.Close()
		return ioFailure(CodeHistoryUnavailable, err, "start git cat-file")
	}
	if err := dst.Start(); err != nil {
		rd.Close()
		wr.Close()
		stop(src)
		return ioFailure(CodeHistoryUnavailable, err, "start git hash-object")
	}
	rd.Close()
	wr.Close()
	serr, derr := src.Wait(), dst.Wait()
	if serr != nil {
		return ioFailure(CodeHistoryUnavailable, serr, "read blob %s: %s", oid, srcErr.String())
	}
	if derr != nil {
		return ioFailure(CodeHistoryUnavailable, derr, "copy blob %s: %s", oid, dstErr.String())
	}
	if got.String() != oid {
		return ioFailure(CodeHistoryUnavailable, nil, "blob %s copied as %q", oid, got.String())
	}
	return nil
}
