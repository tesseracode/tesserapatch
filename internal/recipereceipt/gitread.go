package recipereceipt

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/tesseracode/tesserapatch/internal/gitutil"
)

// Repo is a pinned, read-only view of one worktree's object database
// for literal proofs. Every command runs under
// gitutil.HardenedNoLazyGitEnv with optional locks off, no lazy fetch,
// no replacement objects, no network protocols and no fsmonitor.
type Repo struct {
	root         string
	objectFormat string
	oidLen       int
}

// ObjectFormat returns "sha1" or "sha256".
func (r *Repo) ObjectFormat() string { return r.objectFormat }

type gitResult struct {
	out    []byte
	exit   int
	stderr string
}

var errOutputLimit = errors.New("git output exceeded its bound")

type boundedBuffer struct {
	buf   bytes.Buffer
	limit int
	over  bool
}

// Write keeps draining after overflow so the child never blocks.
func (b *boundedBuffer) Write(p []byte) (int, error) {
	if !b.over {
		if room := b.limit - b.buf.Len(); len(p) > room {
			b.over = true
		} else {
			b.buf.Write(p)
		}
	}
	return len(p), nil
}

// git runs one command. err is non-nil only when git could not run or
// stdout exceeded limit; a nonzero exit is reported in exit.
func (r *Repo) git(stdin string, limit int, args ...string) (gitResult, error) {
	argv := append([]string{
		"-c", "core.fsmonitor=false",
		"-c", "core.commitGraph=false",
		"-c", "protocol.allow=never",
	}, args...)
	cmd := exec.Command("git", argv...)
	cmd.Dir = r.root
	cmd.Env = gitutil.HardenedNoLazyGitEnv("GIT_OPTIONAL_LOCKS=0")
	stdout := &boundedBuffer{limit: limit}
	stderr := &boundedBuffer{limit: 4096}
	cmd.Stdout, cmd.Stderr = stdout, stderr
	if stdin != "" {
		cmd.Stdin = strings.NewReader(stdin)
	}
	err := cmd.Run()
	if stdout.over {
		return gitResult{}, errOutputLimit
	}
	res := gitResult{out: stdout.buf.Bytes(), stderr: strings.TrimSpace(stderr.buf.String())}
	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) {
		res.exit = exitErr.ExitCode()
		return res, nil
	}
	if err != nil {
		return gitResult{}, err
	}
	return res, nil
}

// OpenRepo pins root as the worktree top level and refuses history this
// proof cannot trust: shallow, partial/promisor, grafted or replaced.
func OpenRepo(root string) (*Repo, error) {
	abs, err := filepath.EvalSymlinks(root)
	if err != nil {
		return nil, ioFailure(CodeWorkspaceUnsafe, err, "resolve root")
	}
	r := &Repo{root: abs}
	res, err := r.git("", 1<<16, "rev-parse", "--show-toplevel", "--is-shallow-repository", "--show-object-format", "--git-path", "info/grafts")
	if err != nil {
		return nil, ioFailure(CodeHistoryUnavailable, err, "git rev-parse")
	}
	if res.exit != 0 {
		return nil, &Refusal{Code: CodeWorkspaceUnsafe, Exit: ExitPolicy, Detail: "not a Git worktree: " + res.stderr}
	}
	lines := strings.Split(strings.TrimSuffix(string(res.out), "\n"), "\n")
	if len(lines) != 4 {
		return nil, ioFailure(CodeHistoryUnavailable, nil, "unexpected rev-parse output")
	}
	top, err := filepath.EvalSymlinks(lines[0])
	if err != nil || top != abs {
		return nil, refuse(CodeWorkspaceUnsafe, "Git worktree root %q is not %q", lines[0], abs)
	}
	if lines[1] != "false" {
		return nil, refuse(CodeHistoryUnavailable, "shallow repository")
	}
	n, ok := oidHexLen(lines[2])
	if !ok {
		return nil, refuse(CodeHistoryUnavailable, "unsupported object format %q", lines[2])
	}
	r.objectFormat, r.oidLen = lines[2], n
	grafts := lines[3]
	if !filepath.IsAbs(grafts) {
		grafts = filepath.Join(abs, grafts)
	}
	if _, err := os.Lstat(grafts); err == nil {
		return nil, refuse(CodeHistoryUnavailable, "grafted history (%s)", lines[3])
	} else if !errors.Is(err, os.ErrNotExist) {
		return nil, ioFailure(CodeHistoryUnavailable, err, "inspect grafts")
	}
	res, err = r.git("", 1<<20, "for-each-ref", "--format=%(refname)", "refs/replace/")
	if err != nil || res.exit != 0 {
		return nil, ioFailure(CodeHistoryUnavailable, err, "list replace refs: %s", res.stderr)
	}
	if len(bytes.TrimSpace(res.out)) != 0 {
		return nil, refuse(CodeHistoryUnavailable, "replaced history (refs/replace)")
	}
	res, err = r.git("", 1<<16, "config", "--get-regexp", `^(extensions\.partialclone|remote\..*\.(promisor|partialclonefilter))$`)
	if err != nil || (res.exit != 0 && res.exit != 1) {
		return nil, ioFailure(CodeHistoryUnavailable, err, "read partial-clone config: %s", res.stderr)
	}
	if res.exit == 0 {
		return nil, refuse(CodeHistoryUnavailable, "partial or promisor clone")
	}
	return r, nil
}

// objectInfo answers type and size for a full OID without reading it.
func (r *Repo) objectInfo(oid string) (typ string, size int64, missing bool, err error) {
	res, err := r.git(oid+"\n", 1<<10, "cat-file", "--batch-check")
	if err != nil {
		return "", 0, false, err
	}
	if res.exit != 0 {
		return "", 0, false, fmt.Errorf("cat-file --batch-check exited %d: %s", res.exit, res.stderr)
	}
	line := strings.TrimSuffix(string(res.out), "\n")
	if line == oid+" missing" {
		return "", 0, true, nil
	}
	f := strings.Split(line, " ")
	if len(f) != 3 || f[0] != oid {
		return "", 0, false, fmt.Errorf("malformed batch-check output %q", line)
	}
	size, perr := strconv.ParseInt(f[2], 10, 64)
	if perr != nil || size < 0 {
		return "", 0, false, fmt.Errorf("malformed batch-check size %q", f[2])
	}
	return f[1], size, false, nil
}

// ValidateBase applies A7.2's base rules to the candidate B against the
// captured HEAD H (ladder row 6). Spelling is checked before any Git read.
func (r *Repo) ValidateBase(assertion, head string) error {
	switch {
	case assertion == "":
		return refuse(CodeBaseMissing, "no base assertion")
	case isLowerHex(assertion, r.oidLen):
	case len(assertion) < r.oidLen && isLowerHex(assertion, len(assertion)):
		return refuse(CodeBaseAmbiguous, "%q is an abbreviated OID", assertion)
	default:
		return refuse(CodeBaseInvalid, "%q is not a full lowercase %s OID", assertion, r.objectFormat)
	}
	if !isLowerHex(head, r.oidLen) {
		return ioFailure(CodeHistoryUnavailable, nil, "captured HEAD %q is not a full OID", head)
	}
	for _, c := range []struct{ oid, role string }{{assertion, "base"}, {head, "HEAD"}} {
		typ, _, missing, err := r.objectInfo(c.oid)
		if err != nil {
			return ioFailure(CodeHistoryUnavailable, err, "inspect %s", c.role)
		}
		if missing {
			return refuse(CodeHistoryUnavailable, "%s %s is missing locally", c.role, c.oid)
		}
		if typ != "commit" {
			if c.role == "base" {
				return refuse(CodeBaseNotCommit, "base %s is a %s, not a commit", c.oid, typ)
			}
			return refuse(CodeHistoryUnavailable, "HEAD %s is a %s", c.oid, typ)
		}
	}
	if assertion == head {
		return nil
	}
	res, err := r.git("", 1<<16, "merge-base", "--is-ancestor", assertion, head)
	if err != nil {
		return ioFailure(CodeHistoryUnavailable, err, "merge-base")
	}
	switch res.exit {
	case 0:
		return nil
	case 1:
		// A negative answer counts only when H's whole commit history is
		// present; otherwise it may hide missing ancestry.
		walk, err := r.git("", 1<<16, "rev-list", "--count", head)
		if err != nil {
			return ioFailure(CodeHistoryUnavailable, err, "rev-list")
		}
		if walk.exit != 0 {
			return refuse(CodeHistoryUnavailable, "incomplete history below HEAD: %s", walk.stderr)
		}
		return refuse(CodeBaseUnreachable, "base %s is not an ancestor of HEAD %s", assertion, head)
	default:
		return refuse(CodeHistoryUnavailable, "ancestry unanswerable: %s", res.stderr)
	}
}

// rootTree reads B's tree OID from its raw commit header.
func (r *Repo) rootTree(commit string, b *budget) (string, error) {
	res, err := r.git("", MaxFileBytes, "cat-file", "commit", commit)
	if errors.Is(err, errOutputLimit) {
		return "", refuse(CodeLimitExceeded, "commit object exceeds %d bytes", MaxFileBytes)
	}
	if err != nil {
		return "", ioFailure(CodeProofUnsupported, err, "read commit")
	}
	if res.exit != 0 {
		return "", refuse(CodeProofUnsupported, "commit %s unreadable: %s", commit, res.stderr)
	}
	if err := b.add(len(res.out)); err != nil {
		return "", err
	}
	first, _, _ := strings.Cut(string(res.out), "\n")
	tree, ok := strings.CutPrefix(first, "tree ")
	if !ok || !isLowerHex(tree, r.oidLen) {
		return "", refuse(CodeProofUnsupported, "commit %s has a malformed tree header", commit)
	}
	return tree, nil
}

// listTree returns one complete, strictly parsed directory listing.
// Any failure is an unanswerable lookup, never an absence.
func (r *Repo) listTree(tree string, b *budget) ([]gitutil.TreeEntry, error) {
	res, err := r.git("", MaxFileBytes, "ls-tree", "-z", "--full-tree", tree)
	if errors.Is(err, errOutputLimit) {
		return nil, refuse(CodeLimitExceeded, "tree %s listing exceeds %d bytes", tree, MaxFileBytes)
	}
	if err != nil {
		return nil, ioFailure(CodeProofUnsupported, err, "ls-tree")
	}
	if res.exit != 0 {
		return nil, refuse(CodeProofUnsupported, "tree %s unreadable: %s", tree, res.stderr)
	}
	if err := b.add(len(res.out)); err != nil {
		return nil, err
	}
	entries, err := gitutil.ParseLsTree(string(res.out))
	if err != nil {
		return nil, &Refusal{Code: CodeProofUnsupported, Exit: ExitPolicy, Detail: "tree " + tree, Err: err}
	}
	for _, e := range entries {
		if len(e.OID) != r.oidLen {
			return nil, refuse(CodeProofUnsupported, "tree %s entry %q has a foreign OID length", tree, e.Name)
		}
	}
	return entries, nil
}

// readBlob reads a blob's exact raw bytes by OID: no filters, textconv,
// CRLF conversion, index or worktree fallback.
func (r *Repo) readBlob(oid string, b *budget) ([]byte, error) {
	typ, size, missing, err := r.objectInfo(oid)
	if err != nil {
		return nil, ioFailure(CodeProofUnsupported, err, "inspect blob")
	}
	if missing {
		return nil, refuse(CodeProofUnsupported, "blob %s is missing locally", oid)
	}
	if typ != "blob" {
		return nil, refuse(CodeProofUnsupported, "object %s is a %s, not a blob", oid, typ)
	}
	if size > MaxFileBytes {
		return nil, refuse(CodeLimitExceeded, "blob %s is %d bytes, cap %d", oid, size, MaxFileBytes)
	}
	if err := b.add(int(size)); err != nil {
		return nil, err
	}
	res, err := r.git("", MaxFileBytes, "cat-file", "blob", oid)
	if err != nil {
		return nil, ioFailure(CodeProofUnsupported, err, "cat-file blob")
	}
	if res.exit != 0 || int64(len(res.out)) != size {
		return nil, refuse(CodeProofUnsupported, "blob %s unreadable: %s", oid, res.stderr)
	}
	return res.out, nil
}

// budget enforces A7.4's 64 MiB total proof bytes: every byte read from
// Git plus every produced file image.
type budget struct{ used int64 }

func (b *budget) add(n int) error {
	b.used += int64(n)
	if b.used > MaxTotalProofBytes {
		return refuse(CodeLimitExceeded, "proof bytes exceed %d", MaxTotalProofBytes)
	}
	return nil
}
