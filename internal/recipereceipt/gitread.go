package recipereceipt

import (
	"bufio"
	"bytes"
	"crypto/sha1"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"hash"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"

	"github.com/tesseracode/tesserapatch/internal/gitutil"
)

// Repo is a pinned, read-only view of one worktree's object database
// for literal proofs. Every Git child runs with an environment built
// from a fixed allowlist plus the gitutil.HardenedNoLazyGitEnv pins
// (no global/system config, no replacement objects, no lazy fetch, no
// prompts, C locale), optional locks off, no network protocols and no
// fsmonitor or commit-graph.
type Repo struct {
	root         string
	env          []string
	objectFormat string
	oidLen       int
}

// ObjectFormat returns "sha1" or "sha256".
func (r *Repo) ObjectFormat() string { return r.objectFormat }

// Budget is A7.4's single 64 MiB proof/capture allowance. One Budget
// accounts for the captured recipe bytes (ValidateRecipe charges them),
// every Git object byte read for the proof and every produced file
// image. Slice 1b's capture must charge its own reads to the same
// Budget so the total stays one allowance. A Budget is not safe for
// concurrent use.
type Budget struct{ used int64 }

// NewBudget returns an empty allowance.
func NewBudget() *Budget { return &Budget{} }

// Used reports the bytes charged so far.
func (b *Budget) Used() int64 { return b.used }

// Charge reserves n bytes before they are read or constructed. It
// refuses limit-exceeded at cap+1 and leaves the allowance unchanged.
func (b *Budget) Charge(n int64) error {
	if n < 0 || n > MaxTotalProofBytes-b.used {
		return refuse(CodeLimitExceeded, "proof/capture bytes would reach %d+%d, cap %d", b.used, n, MaxTotalProofBytes)
	}
	b.used += n
	return nil
}

// gitEnvSelectors redirect which repository, objects or history Git
// reads. A7.2 step 5 requires denying an ambiguous Git environment, so
// their presence refuses (ladder row 2, workspace-unsafe: the root
// binding is not established) instead of being silently scrubbed.
//
// Configuration injection (GIT_CONFIG, GIT_CONFIG_PARAMETERS,
// GIT_CONFIG_COUNT/KEY_n/VALUE_n) is deliberately not a selector: agent
// harnesses routinely export hardening settings that way. It is dropped
// by the gitEnvInherited allowlist and the gitEnvPinned /dev/null config
// sources, so no injected setting reaches a proof child; released
// gitutil.HardenedNoLazyGitEnv scrubs the same variables (operator
// decision OL-D68). GIT_CONFIG_GLOBAL/SYSTEM/NOSYSTEM are pinned too.
var gitEnvSelectors = map[string]bool{
	"GIT_DIR": true, "GIT_WORK_TREE": true, "GIT_COMMON_DIR": true, "GIT_INDEX_FILE": true,
	"GIT_OBJECT_DIRECTORY": true, "GIT_ALTERNATE_OBJECT_DIRECTORIES": true,
	"GIT_GRAFT_FILE": true, "GIT_SHALLOW_FILE": true, "GIT_REPLACE_REF_BASE": true,
	"GIT_NAMESPACE": true,
}

// gitEnvInherited is the only parent environment a child Git sees.
// Everything else (GIT_TRACE*, GIT_EXEC_PATH, GIT_CEILING_DIRECTORIES,
// HOME, …) is dropped.
var gitEnvInherited = []string{"PATH", "PATHEXT", "SYSTEMROOT", "SYSTEMDRIVE", "WINDIR", "TEMP", "TMP", "TMPDIR"}

// gitEnvPinned are the hardening values taken from
// gitutil.HardenedNoLazyGitEnv; its inherited remainder is discarded.
var gitEnvPinned = []string{
	"GIT_CONFIG_GLOBAL", "GIT_CONFIG_SYSTEM", "GIT_CONFIG_NOSYSTEM", "GIT_TERMINAL_PROMPT",
	"GIT_NO_REPLACE_OBJECTS", "GIT_NO_LAZY_FETCH", "LC_ALL", "LANG", "GIT_OPTIONAL_LOCKS",
}

func envName(entry string) (string, bool) {
	name, _, ok := strings.Cut(entry, "=")
	return name, ok && name != ""
}

func envKey(name string) string {
	if runtime.GOOS == "windows" {
		return strings.ToUpper(name)
	}
	return name
}

// checkGitEnv refuses a parent environment that selects a repository,
// object store or history. Injected configuration is stripped, not
// refused (see gitEnvSelectors).
func checkGitEnv(parent []string) error {
	for _, entry := range parent {
		name, ok := envName(entry)
		if !ok {
			continue
		}
		key := envKey(name) // Windows names are case-insensitive
		if gitEnvSelectors[key] {
			return refuse(CodeWorkspaceUnsafe, "ambiguous Git environment: %s is set", name)
		}
	}
	return nil
}

// childGitEnv builds the child environment from the allowlist and the
// pinned hardening values. A missing pin is an internal failure.
func childGitEnv(parent []string) ([]string, error) {
	allowed := map[string]bool{}
	for _, n := range gitEnvInherited {
		allowed[envKey(n)] = true
	}
	var env []string
	for _, entry := range parent {
		if name, ok := envName(entry); ok && allowed[envKey(name)] {
			env = append(env, entry)
		}
	}
	pinned := map[string]string{}
	for _, entry := range gitutil.HardenedNoLazyGitEnv("GIT_OPTIONAL_LOCKS=0") {
		name, ok := envName(entry)
		if !ok {
			continue
		}
		for _, p := range gitEnvPinned {
			if envKey(name) == envKey(p) {
				pinned[p] = entry // last value wins, as in exec
			}
		}
	}
	for _, p := range gitEnvPinned {
		entry, ok := pinned[p]
		if !ok {
			return nil, ioFailure(CodeWorkspaceUnsafe, nil, "hardening pin %s unavailable", p)
		}
		env = append(env, entry)
	}
	return env, nil
}

type capBuffer struct {
	buf   bytes.Buffer
	limit int
}

// Write discards beyond limit so a chatty child never blocks on stderr.
func (c *capBuffer) Write(p []byte) (int, error) {
	if room := c.limit - c.buf.Len(); room > 0 {
		if len(p) < room {
			room = len(p)
		}
		c.buf.Write(p[:room])
	}
	return len(p), nil
}

func (c *capBuffer) String() string { return strings.TrimSpace(c.buf.String()) }

type gitOutput struct {
	out    []byte
	exit   int
	stderr string
	err    error
}

func (r *Repo) command(args ...string) *exec.Cmd {
	argv := append([]string{
		"-c", "core.fsmonitor=false",
		"-c", "core.commitGraph=false",
		"-c", "protocol.allow=never",
	}, args...)
	cmd := exec.Command("git", argv...)
	cmd.Dir = r.root
	cmd.Env = r.env
	return cmd
}

func stop(cmd *exec.Cmd) {
	_ = cmd.Process.Kill()
	_ = cmd.Wait()
}

// run executes one Git command and reads at most limit+1 stdout bytes.
// Overflow stops reading, kills the child and refuses limit-exceeded
// (A7.4: bound reads by cap+1). Errors are classified by cause: a child
// that cannot start, an unreadable pipe or a signal is host I/O (exit
// 1, code); a nonzero exit is returned for the caller to classify.
func (r *Repo) run(code Code, stdin []byte, limit int64, args ...string) (gitOutput, error) {
	cmd := r.command(args...)
	if stdin != nil {
		cmd.Stdin = bytes.NewReader(stdin)
	}
	stderr := &capBuffer{limit: 4096}
	cmd.Stderr = stderr
	pipe, err := cmd.StdoutPipe()
	if err != nil {
		return gitOutput{}, ioFailure(code, err, "git %s", args[0])
	}
	if err := cmd.Start(); err != nil {
		return gitOutput{}, ioFailure(code, err, "start git %s", args[0])
	}
	out, rerr := io.ReadAll(io.LimitReader(pipe, limit+1))
	if rerr != nil {
		stop(cmd)
		return gitOutput{}, ioFailure(code, rerr, "read git %s", args[0])
	}
	if int64(len(out)) > limit {
		stop(cmd)
		return gitOutput{}, refuse(CodeLimitExceeded, "git %s output exceeds %d bytes", args[0], limit)
	}
	werr := cmd.Wait()
	res := gitOutput{out: out, stderr: stderr.String(), err: werr}
	var exitErr *exec.ExitError
	if errors.As(werr, &exitErr) && exitErr.ExitCode() > 0 {
		res.exit = exitErr.ExitCode()
		return res, nil
	}
	if werr != nil {
		return gitOutput{}, ioFailure(code, werr, "git %s", args[0])
	}
	return res, nil
}

// allowedExtensions are the repository extensions whose meaning this
// proof understands; any other one is unsupported history.
var allowedExtensions = map[string]bool{
	"extensions.objectformat": true, "extensions.worktreeconfig": true,
	"extensions.refstorage": true, "extensions.preciousobjects": true, "extensions.noop": true,
}

const maxPackDirEntries = 1 << 16

// OpenRepo pins root as the worktree top level and refuses a Git
// environment or history this proof cannot trust: repository
// selectors in the parent environment, shallow, partial/promisor,
// alternates, grafted or replaced history, and unknown extensions.
func OpenRepo(root string) (*Repo, error) { return openRepo(root, os.Environ()) }

func openRepo(root string, parent []string) (*Repo, error) {
	if err := checkGitEnv(parent); err != nil {
		return nil, err
	}
	env, err := childGitEnv(parent)
	if err != nil {
		return nil, err
	}
	abs, err := filepath.Abs(root)
	if err != nil {
		return nil, ioFailure(CodeWorkspaceUnsafe, err, "resolve root")
	}
	abs, err = filepath.EvalSymlinks(abs)
	if err != nil {
		return nil, ioFailure(CodeWorkspaceUnsafe, err, "resolve root")
	}
	r := &Repo{root: abs, env: env}
	res, err := r.run(CodeWorkspaceUnsafe, nil, 1<<16, "rev-parse", "--path-format=absolute",
		"--show-toplevel", "--is-shallow-repository", "--show-object-format",
		"--git-path", "info/grafts", "--git-path", "shallow",
		"--git-path", "objects/info/alternates", "--git-path", "objects/pack")
	if err != nil {
		return nil, err
	}
	if res.exit != 0 {
		// Known answers are policy (stderr is pinned to the C locale);
		// anything else (an unreadable config, a crash) is host I/O with
		// the cause kept.
		for _, s := range []string{"not a git repository", "must be run in a work tree", "dubious ownership"} {
			if strings.Contains(res.stderr, s) {
				return nil, refuse(CodeWorkspaceUnsafe, "not a usable Git worktree: %s", res.stderr)
			}
		}
		for _, s := range []string{"unknown repository extension", "repo version"} {
			if strings.Contains(res.stderr, s) {
				return nil, refuse(CodeHistoryUnavailable, "unsupported repository format: %s", res.stderr)
			}
		}
		return nil, ioFailure(CodeWorkspaceUnsafe, res.err, "git rev-parse exited %d: %s", res.exit, res.stderr)
	}
	lines := strings.Split(string(res.out), "\n")
	if len(lines) != 8 || lines[7] != "" {
		return nil, ioFailure(CodeWorkspaceUnsafe, nil, "unexpected rev-parse output")
	}
	top, err := filepath.EvalSymlinks(lines[0])
	if err != nil {
		return nil, ioFailure(CodeWorkspaceUnsafe, err, "resolve Git top level")
	}
	if top != abs {
		return nil, refuse(CodeWorkspaceUnsafe, "Git worktree root %q is not %q", lines[0], abs)
	}
	switch lines[1] {
	case "false":
	case "true":
		return nil, refuse(CodeHistoryUnavailable, "shallow repository")
	default:
		return nil, ioFailure(CodeHistoryUnavailable, nil, "unexpected shallow answer %q", lines[1])
	}
	n, ok := oidHexLen(lines[2])
	if !ok {
		return nil, refuse(CodeHistoryUnavailable, "unsupported object format %q", lines[2])
	}
	r.objectFormat, r.oidLen = lines[2], n
	for _, p := range []struct{ path, what string }{{lines[3], "grafted history"}, {lines[4], "shallow history"}, {lines[5], "alternate object store"}} {
		if !filepath.IsAbs(p.path) {
			return nil, ioFailure(CodeHistoryUnavailable, nil, "relative Git path %q", p.path)
		}
		if _, err := os.Lstat(p.path); err == nil {
			return nil, refuse(CodeHistoryUnavailable, "%s (%s)", p.what, p.path)
		} else if !errors.Is(err, os.ErrNotExist) {
			return nil, ioFailure(CodeHistoryUnavailable, err, "inspect %s", p.path)
		}
	}
	res, err = r.run(CodeHistoryUnavailable, nil, 1<<12, "for-each-ref", "--count=1", "--format=%(refname)", "refs/replace/")
	if err != nil {
		return nil, err
	}
	if res.exit != 0 {
		return nil, ioFailure(CodeHistoryUnavailable, res.err, "list replace refs exited %d: %s", res.exit, res.stderr)
	}
	if len(bytes.TrimSpace(res.out)) != 0 {
		return nil, refuse(CodeHistoryUnavailable, "replaced history (refs/replace)")
	}
	res, err = r.run(CodeHistoryUnavailable, nil, 1<<16, "config", "-z", "--get-regexp", `^(extensions\..*|remote\..*\.(promisor|partialclonefilter))$`)
	if err != nil {
		return nil, err
	}
	switch res.exit {
	case 0:
		for _, rec := range strings.Split(strings.TrimSuffix(string(res.out), "\x00"), "\x00") {
			key, _, _ := strings.Cut(rec, "\n")
			if !allowedExtensions[strings.ToLower(key)] {
				return nil, refuse(CodeHistoryUnavailable, "unsupported repository setting %s", key)
			}
		}
	case 1: // no matching key
	default:
		return nil, ioFailure(CodeHistoryUnavailable, res.err, "read repository config exited %d: %s", res.exit, res.stderr)
	}
	if err := checkPromisorPacks(lines[6]); err != nil {
		return nil, err
	}
	return r, nil
}

// checkPromisorPacks refuses a promisor pack marker even when no
// configuration names a promisor remote; its listing is bounded.
func checkPromisorPacks(dir string) error {
	f, err := os.Open(dir)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return ioFailure(CodeHistoryUnavailable, err, "open pack directory")
	}
	defer f.Close()
	seen := 0
	for {
		names, err := f.Readdirnames(1024)
		for _, name := range names {
			if strings.HasSuffix(strings.ToLower(name), ".promisor") {
				return refuse(CodeHistoryUnavailable, "promisor pack marker %s", name)
			}
		}
		seen += len(names)
		if seen > maxPackDirEntries {
			return refuse(CodeLimitExceeded, "pack directory exceeds %d entries", maxPackDirEntries)
		}
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return ioFailure(CodeHistoryUnavailable, err, "list pack directory")
		}
	}
}

func (r *Repo) newHash() hash.Hash {
	if r.objectFormat == "sha256" {
		return sha256.New()
	}
	return sha1.New()
}

// wrongTypeError records an object that exists with another type.
type wrongTypeError struct{ got string }

func (e wrongTypeError) Error() string { return "object is a " + e.got }

func readHeader(br *bufio.Reader) (string, bool) {
	var line []byte
	for len(line) <= 256 {
		c, err := br.ReadByte()
		if err != nil {
			return "", false
		}
		if c == '\n' {
			return string(line), true
		}
		line = append(line, c)
	}
	return "", false
}

// parseObjectHeader validates the complete default batch/batch-check
// record before its type or size can be used as evidence.
func parseObjectHeader(code Code, oid, header string) (typ string, size int64, missing bool, err error) {
	if header == oid+" missing" {
		return "", 0, true, nil
	}
	f := strings.Split(header, " ")
	if len(f) != 3 || f[0] != oid {
		return "", 0, false, ioFailure(code, nil, "malformed cat-file header %q", header)
	}
	switch f[1] {
	case "blob", "tree", "commit", "tag":
	default:
		return "", 0, false, ioFailure(code, nil, "malformed cat-file type %q", f[1])
	}
	size, err = strconv.ParseInt(f[2], 10, 64)
	if err != nil || size < 0 || f[2] != strconv.FormatInt(size, 10) {
		return "", 0, false, ioFailure(code, err, "malformed cat-file size %q", f[2])
	}
	return f[1], size, false, nil
}

// readObject reads one object by full OID with `cat-file --batch`,
// which never peels, and returns its exact content only after checking
// the declared type, the size cap, the shared budget and the content
// address hash("<type> <size>\0"+content) == oid. A structured missing,
// wrong-typed or mis-addressed object refuses with code
// (policy: incomplete evidence is not absence); a child that cannot run
// or speaks garbage (including a truncated batch response) is host I/O.
func (r *Repo) readObject(code Code, oid, want string, b *Budget) ([]byte, error) {
	cmd := r.command("cat-file", "--batch")
	cmd.Stdin = strings.NewReader(oid + "\n")
	stderr := &capBuffer{limit: 4096}
	cmd.Stderr = stderr
	pipe, err := cmd.StdoutPipe()
	if err != nil {
		return nil, ioFailure(code, err, "cat-file")
	}
	if err := cmd.Start(); err != nil {
		return nil, ioFailure(code, err, "start git cat-file")
	}
	br := bufio.NewReaderSize(pipe, 1<<16)
	header, ok := readHeader(br)
	if !ok {
		stop(cmd)
		return nil, ioFailure(code, nil, "cat-file gave no object header for %s: %s", oid, stderr.String())
	}
	typ, size, missing, err := parseObjectHeader(code, oid, header)
	if err != nil {
		stop(cmd)
		return nil, err
	}
	if missing {
		if _, err := br.ReadByte(); !errors.Is(err, io.EOF) {
			stop(cmd)
			return nil, ioFailure(code, err, "trailing cat-file output after missing %s", oid)
		}
		if err := cmd.Wait(); err != nil {
			var exitErr *exec.ExitError
			if !errors.As(err, &exitErr) || exitErr.ExitCode() <= 0 {
				return nil, ioFailure(code, err, "cat-file: %s", stderr.String())
			}
		}
		return nil, refuse(code, "object %s is missing locally", oid)
	}
	if typ != want {
		stop(cmd)
		return nil, &Refusal{Code: code, Exit: ExitPolicy, Detail: fmt.Sprintf("object %s is a %s, not a %s", oid, typ, want), Err: wrongTypeError{typ}}
	}
	if size > MaxFileBytes {
		stop(cmd)
		return nil, refuse(CodeLimitExceeded, "%s %s is %d bytes, cap %d", want, oid, size, MaxFileBytes)
	}
	if err := b.Charge(size); err != nil {
		stop(cmd)
		return nil, err
	}
	data := make([]byte, size)
	if _, err := io.ReadFull(br, data); err != nil {
		werr := cmd.Wait()
		return nil, ioFailure(code, errors.Join(err, werr), "short cat-file content for %s: %s", oid, stderr.String())
	}
	if c, err := br.ReadByte(); err != nil || c != '\n' {
		stop(cmd)
		return nil, ioFailure(code, err, "cat-file content for %s lacks its terminator", oid)
	}
	if _, err := br.ReadByte(); !errors.Is(err, io.EOF) {
		stop(cmd)
		return nil, ioFailure(code, err, "trailing cat-file output after %s", oid)
	}
	if err := cmd.Wait(); err != nil {
		return nil, ioFailure(code, err, "cat-file: %s", stderr.String())
	}
	h := r.newHash()
	fmt.Fprintf(h, "%s %d\x00", want, size)
	h.Write(data)
	if got := hex.EncodeToString(h.Sum(nil)); got != oid {
		return nil, refuse(code, "object %s content hashes to %s", oid, got)
	}
	return data, nil
}

// objectType answers an object's type and local availability without
// reading it (`cat-file --batch-check`, no peeling). Structured output
// is classified first, whatever the exit status.
func (r *Repo) objectType(code Code, oid string) (string, error) {
	res, err := r.run(code, []byte(oid+"\n"), 1<<10, "cat-file", "--batch-check")
	if err != nil {
		return "", err
	}
	line, ok := strings.CutSuffix(string(res.out), "\n")
	if !ok || strings.Contains(line, "\n") {
		return "", ioFailure(code, res.err, "malformed cat-file --batch-check reply %q: %s", res.out, res.stderr)
	}
	typ, _, missing, err := parseObjectHeader(code, oid, line)
	if err != nil {
		return "", err
	}
	if missing {
		return "", refuse(code, "object %s is missing locally", oid)
	}
	if res.exit != 0 {
		return "", ioFailure(code, res.err, "cat-file --batch-check exited %d: %s", res.exit, res.stderr)
	}
	return typ, nil
}

// commitTree parses a verified raw commit's leading tree header.
func (r *Repo) commitTree(data []byte) (string, bool) {
	first, _, ok := bytes.Cut(data, []byte("\n"))
	if !ok {
		return "", false
	}
	tree, ok := strings.CutPrefix(string(first), "tree ")
	return tree, ok && isLowerHex(tree, r.oidLen)
}

// Raw tree entry modes Git writes canonically. 40000 (no leading zero)
// is a tree; the zero-padded 040000 spelling is non-canonical.
const (
	rawModeTree    = "40000"
	rawModeSymlink = "120000"
	rawModeGitlink = "160000"
)

type treeEntry struct {
	mode string // modeRegular, modeExecutable, rawModeTree, rawModeSymlink, rawModeGitlink
	name string
	oid  string
}

// parseTree strictly parses raw tree bytes: "<mode> <name>\0<oid>"
// records with a binary OID of the format's width. It refuses unknown
// or non-canonical modes, empty, "." , ".." or slash names, duplicate
// names, entries out of Git's canonical order and truncation.
func (r *Repo) parseTree(oid string, data []byte) ([]treeEntry, error) {
	width := r.oidLen / 2
	var out []treeEntry
	seen := map[string]bool{}
	prevKey := ""
	for len(data) > 0 {
		sp := bytes.IndexByte(data, ' ')
		if sp <= 0 {
			return nil, refuse(CodeProofUnsupported, "tree %s has a malformed entry", oid)
		}
		mode := string(data[:sp])
		switch mode {
		case modeRegular, modeExecutable, rawModeTree, rawModeSymlink, rawModeGitlink:
		default:
			return nil, refuse(CodeProofUnsupported, "tree %s has unsupported mode %q", oid, mode)
		}
		data = data[sp+1:]
		nul := bytes.IndexByte(data, 0)
		if nul < 0 || len(data) < nul+1+width {
			return nil, refuse(CodeProofUnsupported, "tree %s is truncated", oid)
		}
		name := string(data[:nul])
		if name == "" || name == "." || name == ".." || strings.Contains(name, "/") {
			return nil, refuse(CodeProofUnsupported, "tree %s has invalid name %q", oid, name)
		}
		if seen[name] {
			return nil, refuse(CodeProofUnsupported, "tree %s lists %q twice", oid, name)
		}
		seen[name] = true
		key := name
		if mode == rawModeTree {
			key += "/"
		}
		if len(out) > 0 && key <= prevKey {
			return nil, refuse(CodeProofUnsupported, "tree %s is not in canonical order at %q", oid, name)
		}
		prevKey = key
		out = append(out, treeEntry{mode: mode, name: name, oid: hex.EncodeToString(data[nul+1 : nul+1+width])})
		data = data[nul+1+width:]
	}
	return out, nil
}

// ValidatedBase is a base commit B that passed A7.2's base rules for
// one ValidatedRecipe in one Repo. Prove runs the literal proof at B.
type ValidatedBase struct {
	repo   *Repo
	recipe *ValidatedRecipe
	base   string
	tree   string
}

// Base returns B's full OID.
func (v *ValidatedBase) Base() string { return v.base }

// ValidateBase applies A7.2's base rules (ladder row 6) to the candidate
// B against the captured HEAD H for an already validated recipe. Rows
// 1–4 must precede it, so it requires a ValidatedRecipe. Spelling is
// checked before any Git read. B's commit is read in full by OID,
// content-address verified and charged to the recipe's budget.
func (r *Repo) ValidateBase(v *ValidatedRecipe, assertion, head string) (*ValidatedBase, error) {
	if v == nil {
		return nil, &Refusal{Code: CodeUsage, Exit: ExitIO, Detail: "ValidateBase needs a ValidatedRecipe"}
	}
	switch {
	case assertion == "":
		return nil, refuse(CodeBaseMissing, "no base assertion")
	case isLowerHex(assertion, r.oidLen):
	case len(assertion) < r.oidLen && isLowerHex(assertion, len(assertion)):
		return nil, refuse(CodeBaseAmbiguous, "%q is an abbreviated OID", assertion)
	default:
		return nil, refuse(CodeBaseInvalid, "%q is not a full lowercase %s OID", assertion, r.objectFormat)
	}
	if !isLowerHex(head, r.oidLen) {
		return nil, ioFailure(CodeHistoryUnavailable, nil, "captured HEAD %q is not a full OID", head)
	}
	commit, err := r.readObject(CodeHistoryUnavailable, assertion, "commit", v.budget)
	if err != nil {
		var wt wrongTypeError
		if errors.As(err, &wt) {
			return nil, refuse(CodeBaseNotCommit, "base %s is a %s, not a commit", assertion, wt.got)
		}
		return nil, err
	}
	tree, ok := r.commitTree(commit)
	if !ok {
		return nil, refuse(CodeHistoryUnavailable, "base %s has a malformed tree header", assertion)
	}
	typ, err := r.objectType(CodeHistoryUnavailable, head)
	if err != nil {
		return nil, err
	}
	if typ != "commit" {
		return nil, refuse(CodeHistoryUnavailable, "HEAD %s is a %s", head, typ)
	}
	out := &ValidatedBase{repo: r, recipe: v, base: assertion, tree: tree}
	if assertion == head {
		return out, nil
	}
	res, err := r.run(CodeHistoryUnavailable, nil, 1<<12, "merge-base", "--is-ancestor", assertion, head)
	if err != nil {
		return nil, err
	}
	if len(res.out) != 0 {
		return nil, ioFailure(CodeHistoryUnavailable, res.err, "unexpected merge-base output")
	}
	switch res.exit {
	case 0:
		return out, nil
	case 1:
		if res.stderr != "" {
			return nil, r.historyFailure("merge-base", res)
		}
		// A negative answer counts only when H's whole commit history is
		// present; otherwise it may hide missing ancestry.
		walk, err := r.run(CodeHistoryUnavailable, nil, 1<<12, "rev-list", "--count", head)
		if err != nil {
			return nil, err
		}
		if walk.exit != 0 {
			return nil, r.historyFailure("rev-list", walk)
		}
		count, ok := strings.CutSuffix(string(walk.out), "\n")
		n, err := strconv.ParseUint(count, 10, 64)
		if !ok || err != nil || n == 0 || count != strconv.FormatUint(n, 10) {
			return nil, ioFailure(CodeHistoryUnavailable, err, "malformed rev-list count %q", walk.out)
		}
		return nil, refuse(CodeBaseUnreachable, "base %s is not an ancestor of HEAD %s", assertion, head)
	default:
		return nil, r.historyFailure("merge-base", res)
	}
}

// A7.2 step 4 / A7.5 distinguish missing ancestry from host failures.
// Diagnostics alone are not proof of missing objects: only recognize
// Git's full-OID traversal diagnostics, then require a structured missing
// answer from cat-file. Unknown or mixed diagnostics remain I/O failures.
func (r *Repo) historyFailure(command string, res gitOutput) error {
	failure := ioFailure(CodeHistoryUnavailable, res.err, "git %s exited %d: %s", command, res.exit, res.stderr)
	var oids []string
	for _, line := range strings.Split(res.stderr, "\n") {
		oid := ""
		for _, prefix := range []string{
			"error: Could not read ",
			"error: could not parse commit ",
			"fatal: Failed to traverse parents of commit ",
			"fatal: bad object ",
			"fatal: Not a valid commit name ",
		} {
			if rest, ok := strings.CutPrefix(line, prefix); ok {
				oid = rest
				break
			}
		}
		if !isLowerHex(oid, r.oidLen) {
			return failure
		}
		oids = append(oids, oid)
	}
	var missing error
	for _, oid := range oids {
		if _, err := r.objectType(CodeHistoryUnavailable, oid); err != nil {
			refusal, ok := AsRefusal(err)
			if !ok || refusal.Exit != ExitPolicy || refusal.Code != CodeHistoryUnavailable {
				failure.Err = errors.Join(res.err, err)
				return failure
			}
			missing = err
		}
	}
	if missing != nil {
		return missing
	}
	return failure
}
