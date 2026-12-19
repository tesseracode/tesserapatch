package recipereceipt

import (
	"bufio"
	"bytes"
	"compress/zlib"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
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
	if s := r.correctionRead; s != nil {
		key := [2]string{a, d}
		if answer, ok := s.ancestry[key]; ok {
			return answer, nil
		}
		if len(s.ancestry) >= MaxOperations {
			return false, refuse(CodeLimitExceeded, "too many correction ancestry checks")
		}
		ok, err := r.isAncestor(a, d)
		if err == nil {
			s.ancestry[key] = ok
		}
		return ok, err
	}
	return r.isAncestor(a, d)
}

func (r *Repo) isAncestor(a, d string) (bool, error) {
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

// ChangedBasePaths compares immutable trees from previously validated commits.
func (r *Repo) ChangedBasePaths(from, to CommitInfo) ([]BlobChange, error) {
	if !isLowerHex(from.Tree, r.oidLen) || !isLowerHex(to.Tree, r.oidLen) {
		return nil, refuse(CodeBaseInvalid, "expected full tree IDs")
	}
	return r.diffTreeRaw(from.Tree, to.Tree)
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

// correctionBlobSetDomain is the blob-set digest domain (ADR-053).
const correctionBlobSetDomain = "tpatch.binding-correction-blob-set/v1"

// BlobSetDigest is the domain-separated digest of a blob set: every row
// as [path, status, old_mode, old_oid, new_mode, new_oid], in ascending
// canonical element-byte order (A3 set order), independent of the
// order of set.
func BlobSetDigest(set []BlobChange) (string, error) {
	rows := make([]Value, len(set))
	for i, c := range set {
		rows[i] = Arr(Str(c.Path), Str(c.Status), Str(c.OldMode), Str(c.OldOID), Str(c.NewMode), Str(c.NewOID))
	}
	rows, err := canonicalMultiset(rows)
	if err != nil {
		return "", err
	}
	return DigestCanonical(correctionBlobSetDomain, Arr(rows...))
}

// LandingPatchCheck is the private-scratch patch proof at a landing.
type LandingPatchCheck struct {
	Forward bool // the patch applies to the parent tree
	Reverse bool // the patch reverse-applies to the landing tree
	// Evaluated reports that the patched parent was built and compared;
	// it is false when the forward apply failed.
	Evaluated bool
	Postimage bool // parent tree + patch equals the landing on every patch path
	Detail    string
}

// scratch is a private Git directory, index and object stores outside
// the repository. Write-capable Git commands run only here: GIT_DIR,
// the index, the object store, the working directory and TMPDIR are all
// private, the repository's local configuration is never loaded (the
// scratch has its own fixed configuration, global and system
// configuration are already /dev/null) and the settings that make Git
// write beside an index or start helpers are pinned off. The only link
// to the repository is its object directory as a read-only alternate,
// and only for commands that write no object: Git never writes an
// object that already exists in a store it can see, it refreshes that
// object's timestamp instead. The postimage is built in a second store
// with no alternate, seeded with the parent's blobs read by one
// content-verified cat-file process.
type scratch struct {
	repo    *Repo
	dir     string
	gitDir  string
	tmp     string
	post    string
	objects string // the repository's object directory
}

// scratchPins are passed to every scratch Git command, ahead of the
// scratch configuration file, so neither it nor a future default can
// split the index, start hooks or maintenance, or cache untracked files.
var scratchPins = []string{
	"-c", "core.splitIndex=false",
	"-c", "core.untrackedCache=false",
	"-c", "core.hooksPath=" + os.DevNull,
	"-c", "gc.auto=0",
	"-c", "maintenance.auto=false",
	"-c", "index.threads=1",
	"-c", "index.skipHash=false",
}

// ScratchParent resolves the directory private scratch is created in
// (os.TempDir) physically and refuses one inside the worktree or the
// private or common Git directory, before anything is created. A
// resolution failure fails closed as host I/O.
func (r *Repo) ScratchParent() (string, error) {
	private, common, err := r.GitDirs()
	if err != nil {
		return "", err
	}
	parent, err := filepath.Abs(os.TempDir())
	if err != nil {
		return "", ioFailure(CodeWorkspaceUnsafe, err, "resolve the temporary directory")
	}
	if parent, err = filepath.EvalSymlinks(parent); err != nil {
		return "", ioFailure(CodeWorkspaceUnsafe, err, "resolve the temporary directory")
	}
	roots, err := r.correctionWorktreeRoots()
	if err != nil {
		return "", err
	}
	for _, guarded := range append(roots, r.root, private, common) {
		inside, err := isWithin(parent, guarded)
		if err != nil {
			return "", ioFailure(CodeWorkspaceUnsafe, err, "compare the temporary directory with %s", guarded)
		}
		if inside {
			return "", refuse(CodeWorkspaceUnsafe, "temporary directory %s is inside %s; set TMPDIR outside the repository", parent, guarded)
		}
	}
	return parent, nil
}

// isWithin reports whether dir is guarded or below it, by file identity
// at every ancestor (so case-insensitive spellings and hard-linked
// names compare equal).
func isWithin(dir, guarded string) (bool, error) {
	g, err := os.Stat(guarded)
	if err != nil {
		return false, err
	}
	for d := dir; ; {
		st, err := os.Stat(d)
		if err != nil {
			return false, err
		}
		if os.SameFile(st, g) {
			return true, nil
		}
		up := filepath.Dir(d)
		if up == d {
			return false, nil
		}
		d = up
	}
}

func (r *Repo) newScratch() (*scratch, error) {
	if r.objectFormat != "sha1" && r.objectFormat != "sha256" {
		return nil, refuse(CodeHistoryUnavailable, "unsupported object format %q", r.objectFormat)
	}
	_, common, err := r.GitDirs()
	if err != nil {
		return nil, err
	}
	objects := filepath.Join(common, "objects")
	if strings.ContainsAny(objects, ":;\n\"") {
		return nil, refuse(CodeWorkspaceUnsafe, "object directory path %q cannot be named as an alternate", objects)
	}
	parent, err := r.ScratchParent()
	if err != nil {
		return nil, err
	}
	dir, err := os.MkdirTemp(parent, "tpatch-binding-correction-")
	if err != nil {
		return nil, ioFailure(CodeWorkspaceUnsafe, err, "create private scratch")
	}
	s := &scratch{repo: r, dir: dir, gitDir: filepath.Join(dir, "git"), tmp: filepath.Join(dir, "tmp"),
		post: filepath.Join(dir, "post-objects"), objects: objects}
	if err := s.prepare(parent); err != nil {
		if cerr := s.close(); cerr != nil {
			cerr.Err = errors.Join(cerr.Err, err)
			return nil, cerr
		}
		if ref, ok := AsRefusal(err); ok {
			return nil, ref
		}
		return nil, ioFailure(CodeWorkspaceUnsafe, err, "prepare private scratch")
	}
	return s, nil
}

// prepare confirms the scratch was created in the checked parent and
// lays out its private Git directory.
func (s *scratch) prepare(parent string) error {
	created, err := os.Stat(filepath.Dir(s.dir))
	if err != nil {
		return err
	}
	checked, err := os.Stat(parent)
	if err != nil {
		return err
	}
	if !os.SameFile(created, checked) {
		return refuse(CodeWorkspaceUnsafe, "private scratch %s was not created in %s", s.dir, parent)
	}
	for _, d := range []string{s.gitDir, filepath.Join(s.gitDir, "objects"), filepath.Join(s.gitDir, "refs"), s.tmp, s.post} {
		if err := os.Mkdir(d, 0o700); err != nil {
			return err
		}
	}
	config := "[core]\n\trepositoryformatversion = 0\n\tbare = true\n\tfilemode = true\n\tignorecase = false\n\tprecomposeunicode = false\n\tsymlinks = true\n"
	if s.repo.objectFormat == "sha256" {
		config = "[core]\n\trepositoryformatversion = 1\n\tbare = true\n\tfilemode = true\n\tignorecase = false\n\tprecomposeunicode = false\n\tsymlinks = true\n[extensions]\n\tobjectformat = sha256\n"
	}
	if err := os.WriteFile(filepath.Join(s.gitDir, "config"), []byte(config), 0o600); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(s.gitDir, "HEAD"), []byte("ref: refs/heads/scratch\n"), 0o600)
}

// close removes the scratch; a failure is returned, never ignored.
func (s *scratch) close() *Refusal {
	if err := os.RemoveAll(s.dir); err != nil {
		return ioFailure(CodeWorkspaceUnsafe, err, "remove private scratch %s", s.dir)
	}
	return nil
}

// command is a Git command in the scratch: private GIT_DIR, index and
// TMPDIR, the given object store and, only when alternate is set, the
// repository's objects as a read-only alternate.
func (s *scratch) command(index, objects string, alternate bool, args ...string) *exec.Cmd {
	env := make([]string, 0, len(s.repo.env)+8)
	for _, e := range s.repo.env {
		name, _ := envName(e)
		switch envKey(name) {
		case "TMPDIR", "TMP", "TEMP":
			continue
		}
		env = append(env, e)
	}
	env = append(env,
		"GIT_DIR="+s.gitDir,
		"GIT_INDEX_FILE="+filepath.Join(s.dir, index),
		"GIT_OBJECT_DIRECTORY="+objects,
		"TMPDIR="+s.tmp, "TMP="+s.tmp, "TEMP="+s.tmp)
	if alternate {
		env = append(env, "GIT_ALTERNATE_OBJECT_DIRECTORIES="+s.objects)
	}
	cmd := s.repo.command(append(append([]string(nil), scratchPins...), args...)...)
	cmd.Dir = s.dir
	cmd.Env = env
	return cmd
}

// git runs a command that writes no object, with the repository's
// objects readable as an alternate.
func (s *scratch) git(index string, stdin []byte, args ...string) (gitOutput, error) {
	return runCommand(s.command(index, filepath.Join(s.gitDir, "objects"), true, args...), CodeHistoryUnavailable, stdin, MaxFileBytes, args[0])
}

// postGit runs a command against the isolated postimage store.
func (s *scratch) postGit(stdin []byte, args ...string) (gitOutput, error) {
	return runCommand(s.command("post", s.post, false, args...), CodeHistoryUnavailable, stdin, MaxFileBytes, args[0])
}

// runCommand is Repo.run for a prepared command.
func runCommand(cmd *exec.Cmd, code Code, stdin []byte, limit int64, name string) (gitOutput, error) {
	if stdin != nil {
		cmd.Stdin = bytes.NewReader(stdin)
	}
	stderr := &capBuffer{limit: 4096}
	cmd.Stderr = stderr
	pipe, err := cmd.StdoutPipe()
	if err != nil {
		return gitOutput{}, ioFailure(code, err, "git %s", name)
	}
	if err := cmd.Start(); err != nil {
		return gitOutput{}, ioFailure(code, err, "start git %s", name)
	}
	out, rerr := io.ReadAll(io.LimitReader(pipe, limit+1))
	if rerr != nil {
		stop(cmd)
		return gitOutput{}, ioFailure(code, rerr, "read git %s", name)
	}
	if int64(len(out)) > limit {
		stop(cmd)
		return gitOutput{}, refuse(CodeLimitExceeded, "git %s output exceeds %d bytes", name, limit)
	}
	werr := cmd.Wait()
	res := gitOutput{out: out, stderr: stderr.String(), stderrOverflow: stderr.overflow, err: werr}
	var exitErr *exec.ExitError
	if errors.As(werr, &exitErr) && exitErr.ExitCode() > 0 {
		res.exit = exitErr.ExitCode()
		return res, nil
	}
	if werr != nil {
		return gitOutput{}, ioFailure(code, werr, "git %s", name)
	}
	return res, nil
}

// PatchPresentAt reports whether the canonical patch's postimage is
// present in tree: the patch applies in reverse to it in private
// scratch, with the same isolation as CheckLandingPatch. detail is
// Git's refusal when it does not.
func (r *Repo) PatchPresentAt(patch []byte, tree string) (present bool, detail string, err error) {
	s, err := r.newScratch()
	if err != nil {
		return false, "", err
	}
	defer func() {
		if cerr := s.close(); cerr != nil {
			if err != nil {
				cerr.Err = errors.Join(cerr.Err, err)
			}
			present, detail, err = false, "", cerr
		}
	}()
	if res, err := s.git("current", nil, "read-tree", tree); err != nil {
		return false, "", err
	} else if res.exit != 0 {
		return false, "", r.historyFailure("read-tree", res)
	}
	res, err := s.git("current", patch, "apply", "--cached", "--check", "--whitespace=nowarn", "--reverse", "-")
	if err != nil {
		return false, "", err
	}
	if res.exit != 0 {
		return false, "reverse apply at " + tree + ": " + res.stderr, nil
	}
	return true, "", nil
}

// CheckLandingPatch proves the canonical patch against a landing in
// private scratch: forward apply at the parent tree, reverse apply at
// the landing tree, and the forward result equal to the landing on
// every path the patch names. Nothing is written to the repository's
// directories, index, object store or work tree, not even an object
// timestamp (see scratch). Imported parent blobs are charged to b. The
// scratch is removed on return; a removal failure is returned.
func (r *Repo) CheckLandingPatch(patch []byte, paths []string, parentTree, landingTree string, b *Budget) (out LandingPatchCheck, err error) {
	s, err := r.newScratch()
	if err != nil {
		return out, err
	}
	defer func() {
		if cerr := s.close(); cerr != nil {
			if err != nil {
				cerr.Err = errors.Join(cerr.Err, err)
			}
			out, err = LandingPatchCheck{}, cerr
		}
	}()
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
	patched, detail, err := s.patchedEntries(patch, parent, b)
	if err != nil || detail != "" {
		out.Detail = detail
		return out, err
	}
	out.Evaluated, out.Postimage = true, true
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
func (s *scratch) patchedEntries(patch []byte, parent map[string]pathEntry, b *Budget) (map[string]pathEntry, string, error) {
	keys := make([]string, 0, len(parent))
	for p := range parent {
		keys = append(keys, p)
	}
	sort.Strings(keys)
	var info bytes.Buffer
	var blobs []string
	seen := map[string]bool{}
	for _, p := range keys {
		e := parent[p]
		if e.kind == "blob" && !seen[e.oid] {
			seen[e.oid] = true
			blobs = append(blobs, e.oid)
		}
		info.WriteString(e.mode + " " + e.kind + " " + e.oid + "\t" + p + "\x00")
	}
	if err := s.importBlobs(blobs, b); err != nil {
		return nil, "", err
	}
	if res, err := s.postGit(info.Bytes(), "update-index", "-z", "--index-info"); err != nil {
		return nil, "", err
	} else if res.exit != 0 {
		return nil, "", s.repo.historyFailure("update-index", res)
	}
	res, err := s.postGit(patch, "apply", "--cached", "--whitespace=nowarn", "-")
	if err != nil {
		return nil, "", err
	}
	if res.exit != 0 {
		return nil, "forward apply at the patch paths of the landing parent: " + res.stderr, nil
	}
	res, err = s.postGit(nil, "ls-files", "-s", "-z")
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

// importBlobs copies each distinct parent blob into the isolated store
// through one `cat-file --batch` process: every object's declared type
// and size are checked against the file allowance and charged to b before it
// is read, its content address is verified, and it is written as a
// loose object by this process, so no repository object is touched.
func (s *scratch) importBlobs(oids []string, b *Budget) error {
	if len(oids) == 0 {
		return nil
	}
	cmd := s.repo.command("cat-file", "--batch")
	cmd.Stdin = strings.NewReader(strings.Join(oids, "\n") + "\n")
	stderr := &capBuffer{limit: 4096}
	cmd.Stderr = stderr
	pipe, err := cmd.StdoutPipe()
	if err != nil {
		return ioFailure(CodeHistoryUnavailable, err, "cat-file")
	}
	if err := cmd.Start(); err != nil {
		return ioFailure(CodeHistoryUnavailable, err, "start git cat-file")
	}
	br := bufio.NewReaderSize(pipe, 1<<16)
	for _, oid := range oids {
		data, err := s.nextBlob(br, oid, b, stderr)
		if err != nil {
			stop(cmd)
			return err
		}
		if err := s.writeLoose(oid, data); err != nil {
			stop(cmd)
			return ioFailure(CodeHistoryUnavailable, err, "write blob %s to private scratch", oid)
		}
	}
	if _, err := br.ReadByte(); !errors.Is(err, io.EOF) {
		stop(cmd)
		return ioFailure(CodeHistoryUnavailable, err, "trailing cat-file output")
	}
	if err := cmd.Wait(); err != nil {
		return ioFailure(CodeHistoryUnavailable, err, "cat-file: %s", stderr.String())
	}
	return nil
}

// nextBlob reads one record of a cat-file batch: header, charged and
// capped content, terminator, then the content-address check.
func (s *scratch) nextBlob(br *bufio.Reader, oid string, b *Budget, stderr *capBuffer) ([]byte, error) {
	header, ok := readHeader(br)
	if !ok {
		return nil, ioFailure(CodeHistoryUnavailable, nil, "cat-file gave no object header for %s: %s", oid, stderr.String())
	}
	typ, size, missing, err := parseObjectHeader(CodeHistoryUnavailable, oid, header)
	if err != nil {
		return nil, err
	}
	if missing {
		return nil, refuse(CodeHistoryUnavailable, "object %s is missing locally", oid)
	}
	if typ != "blob" {
		return nil, &Refusal{Code: CodeHistoryUnavailable, Exit: ExitPolicy, Detail: fmt.Sprintf("object %s is a %s, not a blob", oid, typ), Err: wrongTypeError{typ}}
	}
	if size > b.fileLimit() {
		return nil, refuse(CodeLimitExceeded, "blob %s is %d bytes, cap %d", oid, size, b.fileLimit())
	}
	if err := b.Charge(size); err != nil {
		return nil, err
	}
	data := make([]byte, size)
	if _, err := io.ReadFull(br, data); err != nil {
		return nil, ioFailure(CodeHistoryUnavailable, err, "short cat-file content for %s: %s", oid, stderr.String())
	}
	if c, err := br.ReadByte(); err != nil || c != '\n' {
		return nil, ioFailure(CodeHistoryUnavailable, err, "cat-file content for %s lacks its terminator", oid)
	}
	h := s.repo.newHash()
	fmt.Fprintf(h, "blob %d\x00", size)
	h.Write(data)
	if got := hex.EncodeToString(h.Sum(nil)); got != oid {
		return nil, refuse(CodeHistoryUnavailable, "object %s content hashes to %s", oid, got)
	}
	return data, nil
}

// writeLoose stores a verified blob as a loose object in the isolated
// postimage store.
func (s *scratch) writeLoose(oid string, data []byte) error {
	dir := filepath.Join(s.post, oid[:2])
	if err := os.Mkdir(dir, 0o700); err != nil && !errors.Is(err, os.ErrExist) {
		return err
	}
	var buf bytes.Buffer
	zw := zlib.NewWriter(&buf)
	fmt.Fprintf(zw, "blob %d\x00", len(data))
	if _, err := zw.Write(data); err != nil {
		return err
	}
	if err := zw.Close(); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, oid[2:]), buf.Bytes(), 0o600)
}
