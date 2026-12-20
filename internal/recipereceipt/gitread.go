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
	// historyErr is the deferred ladder row 6 refusal found when the
	// repository was opened; see CheckHistory.
	historyErr     error
	correctionRead *CorrectionObjects
}

// ObjectFormat returns "sha1" or "sha256", or "" when Git rejected the
// repository format or reported one this proof does not support
// (CheckHistory then refuses, and base spelling accepts either length).
func (r *Repo) ObjectFormat() string { return r.objectFormat }

// CheckHistory returns the history-trust refusal (ladder row 6,
// history-unavailable, or the I/O or limit-exceeded failure of that
// inspection) that OpenRepo found and deferred, or nil. ValidateBase
// returns it at its row 6 position. A slice 1b read that fails before
// row 6 (for example a committed-slot read at row 5, which A7.5 says
// refuses at that read with its row 6/7 code) may consult it to report
// the underlying cause.
func (r *Repo) CheckHistory() error { return r.historyErr }

// Budget is A7.4's single 64 MiB proof/capture allowance. One Budget
// accounts for the captured recipe bytes (ValidateRecipe charges them),
// every Git object byte read for the proof and every produced file
// image. Slice 1b's capture must charge its own reads to the same
// Budget so the total stays one allowance. A Budget is not safe for
// concurrent use.
type Budget struct {
	used            int64
	effectFileBytes int64
	diagnosticTotal int64
	historyBytes    int64
}

// NewDiagnosticPlanBudget permits extra bytes only for transient verified
// history bodies. Never enlarge the allowance for retained proof data.
func NewDiagnosticPlanBudget(file, total int64) (*Budget, error) {
	if total < MaxTotalProofBytes || total > 10240<<20 {
		return nil, fmt.Errorf("diagnostic total must be 64-10240 MiB")
	}
	b, err := NewEffectBudget(file)
	if err != nil {
		return nil, err
	}
	b.diagnosticTotal = total
	return b, nil
}

func (b *Budget) HistoryBlobBytes() int64 { return b.historyBytes }
func (b *Budget) DiagnosticOnly() bool    { return b != nil && b.diagnosticTotal != 0 }
func (b *Budget) FileLimitBytes() int64   { return b.fileLimit() }

const MaxEffectFileBytes = 16 << 20

// NewEffectBudget changes only the per-file ceiling for read-only replay.
func NewEffectBudget(limit int64) (*Budget, error) {
	if limit < MaxFileBytes || limit > MaxEffectFileBytes {
		return nil, fmt.Errorf("effect file limit must be between %d and %d bytes", MaxFileBytes, MaxEffectFileBytes)
	}
	return &Budget{effectFileBytes: limit}, nil
}

func (b *Budget) fileLimit() int64 {
	if b != nil && b.effectFileBytes != 0 {
		return b.effectFileBytes
	}
	return MaxFileBytes
}

// NewBudget returns an empty allowance.
func NewBudget() *Budget { return &Budget{} }

// Used reports the bytes charged so far.
func (b *Budget) Used() int64 { return b.used }

// Charge reserves n bytes before they are read or constructed. It
// refuses limit-exceeded at cap+1 and leaves the allowance unchanged.
func (b *Budget) Charge(n int64) error {
	return b.reserve(n, false)
}

func (b *Budget) reserve(n int64, history bool) error {
	total := max(int64(MaxTotalProofBytes), b.diagnosticTotal)
	if n < 0 || n > total-b.used {
		return refuse(CodeLimitExceeded, "proof/capture bytes would reach %d+%d, cap %d", b.used, n, total)
	}
	if history {
		b.historyBytes += n
	} else if other := b.used - b.historyBytes; n > MaxTotalProofBytes-other {
		return refuse(CodeLimitExceeded, "non-history-body proof/capture bytes would reach %d+%d, cap %d", other, n, MaxTotalProofBytes)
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
	buf      bytes.Buffer
	limit    int
	overflow bool // bytes beyond limit were discarded
}

// Write discards beyond limit so a chatty child never blocks on stderr,
// and records that it did: a truncated diagnostic may hide lines, so it
// must never be classified as if it were complete (GH #19 N3).
func (c *capBuffer) Write(p []byte) (int, error) {
	room := c.limit - c.buf.Len()
	if room < 0 {
		room = 0
	}
	if len(p) > room {
		c.overflow = true
	}
	c.buf.Write(p[:min(room, len(p))])
	return len(p), nil
}

func (c *capBuffer) String() string { return strings.TrimSpace(c.buf.String()) }

type gitOutput struct {
	out    []byte
	exit   int
	stderr string
	// stderrOverflow reports that stderr exceeded its cap and holds only
	// a prefix of the child's diagnostics.
	stderrOverflow bool
	err            error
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
	res := gitOutput{out: out, stderr: stderr.String(), stderrOverflow: stderr.overflow, err: werr}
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

// OpenRepo is A7.5 ladder row 2 for Git. It refuses repository
// selectors in the parent environment (injected configuration is
// stripped, not refused) and binds root to the worktree top level. It
// returns only row 2 refusals: workspace-unsafe, as policy (exit 2) or
// as host I/O (exit 1).
//
// It also inspects, eagerly, whether the history can be trusted:
// shallow, partial/promisor, alternate-backed, grafted or replaced
// history, an unsupported object format and unknown extensions. Those
// are row 6 (history-unavailable), so OpenRepo does not return them. It
// records the first one, and ValidateBase returns it at its row 6
// position (see CheckHistory).
//
// Callers must follow the ladder order, first refusal wins (row 1, the
// argv slug, is the caller's and comes before OpenRepo):
//
//	OpenRepo (row 2) → ValidateRecipe (rows 3a–4) →
//	[slice 1b: binding, row 5] → ValidateBase (row 6) → Prove (row 7)
//
// A Git read that slice 1b performs through this Repo before
// ValidateBase may rely on the hardened child environment: replacement
// objects (refs/replace) and lazy fetch are disabled, network protocols
// are refused, and an object read in full is content-address verified
// against its OID. It must not rely on the history being complete or
// trusted, because shallow, grafted, alternate-backed and promisor
// repositories open successfully. It must not rely on ObjectFormat
// being known either: when Git rejects the repository format,
// ObjectFormat is "" and every Git read fails. A failed or missing read
// is never absence.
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
				return r.rejectedFormat(res.stderr)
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
	r.historyErr = r.inspectHistory(lines)
	return r, nil
}

// rejectedFormat handles Git refusing the repository format before it
// reports the top level. An empty .git directory may have been skipped
// during discovery. Require the same rejection from this exact .git
// entry (including a linked worktree's gitfile), without parent discovery.
func (r *Repo) rejectedFormat(stderr string) (*Repo, error) {
	dotGit := filepath.Join(r.root, ".git")
	if _, err := os.Lstat(dotGit); errors.Is(err, os.ErrNotExist) {
		return nil, refuse(CodeWorkspaceUnsafe, "%q is not a Git worktree top level: %s", r.root, stderr)
	} else if err != nil {
		return nil, ioFailure(CodeWorkspaceUnsafe, err, "inspect %s", dotGit)
	}
	res, err := r.run(CodeWorkspaceUnsafe, nil, 1<<16, "--git-dir="+dotGit, "rev-parse", "--show-object-format")
	if err != nil {
		return nil, err
	}
	if res.exit == 0 || (!res.stderrOverflow && strings.HasPrefix(res.stderr, "fatal: not a git repository:")) {
		return nil, refuse(CodeWorkspaceUnsafe, "format rejection did not bind to %q", dotGit)
	}
	if res.stderrOverflow || res.stderr != stderr {
		return nil, ioFailure(CodeWorkspaceUnsafe, res.err, "cannot confirm repository format rejection at %s", dotGit)
	}
	r.historyErr = refuse(CodeHistoryUnavailable, "unsupported repository format: %s", stderr)
	return r, nil
}

// inspectHistory returns the first reason (ladder row 6) the history
// cannot be trusted, given rev-parse's answers in OpenRepo, or nil.
func (r *Repo) inspectHistory(lines []string) error {
	n, ok := oidHexLen(lines[2])
	if !ok {
		return refuse(CodeHistoryUnavailable, "unsupported object format %q", lines[2])
	}
	r.objectFormat, r.oidLen = lines[2], n
	switch lines[1] {
	case "false":
	case "true":
		return refuse(CodeHistoryUnavailable, "shallow repository")
	default:
		return ioFailure(CodeHistoryUnavailable, nil, "unexpected shallow answer %q", lines[1])
	}
	for _, p := range []struct{ path, what string }{{lines[3], "grafted history"}, {lines[4], "shallow history"}, {lines[5], "alternate object store"}} {
		if !filepath.IsAbs(p.path) {
			return ioFailure(CodeHistoryUnavailable, nil, "relative Git path %q", p.path)
		}
		if _, err := os.Lstat(p.path); err == nil {
			return refuse(CodeHistoryUnavailable, "%s (%s)", p.what, p.path)
		} else if !errors.Is(err, os.ErrNotExist) {
			return ioFailure(CodeHistoryUnavailable, err, "inspect %s", p.path)
		}
	}
	res, err := r.run(CodeHistoryUnavailable, nil, 1<<12, "for-each-ref", "--count=1", "--format=%(refname)", "refs/replace/")
	if err != nil {
		return err
	}
	if res.exit != 0 {
		return ioFailure(CodeHistoryUnavailable, res.err, "list replace refs exited %d: %s", res.exit, res.stderr)
	}
	if len(bytes.TrimSpace(res.out)) != 0 {
		return refuse(CodeHistoryUnavailable, "replaced history (refs/replace)")
	}
	res, err = r.run(CodeHistoryUnavailable, nil, 1<<16, "config", "-z", "--get-regexp", `^(extensions\..*|remote\..*\.(promisor|partialclonefilter))$`)
	if err != nil {
		return err
	}
	switch res.exit {
	case 0:
		for _, rec := range strings.Split(strings.TrimSuffix(string(res.out), "\x00"), "\x00") {
			key, _, _ := strings.Cut(rec, "\n")
			if !allowedExtensions[strings.ToLower(key)] {
				return refuse(CodeHistoryUnavailable, "unsupported repository setting %s", key)
			}
		}
	case 1: // no matching key
	default:
		return ioFailure(CodeHistoryUnavailable, res.err, "read repository config exited %d: %s", res.exit, res.stderr)
	}
	return checkPromisorPacks(lines[6])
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
	if r.correctionRead != nil {
		return r.correctionRead.readBody(code, oid, want, b)
	}
	if want == "blob" {
		return r.readObjectLimited(code, oid, want, b.fileLimit(), b.Charge)
	}
	return r.readObjectBatch(code, oid, want, b.Charge)
}

func (r *Repo) readObjectBatch(code Code, oid, want string, reserve func(int64) error) ([]byte, error) {
	return r.readObjectLimited(code, oid, want, MaxFileBytes, reserve)
}

func (r *Repo) readObjectLimited(code Code, oid, want string, limit int64, reserve func(int64) error) ([]byte, error) {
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
	if r.correctionRead != nil {
		if err := r.correctionRead.observe(oid, header); err != nil {
			stop(cmd)
			return nil, err
		}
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
	if size > limit {
		stop(cmd)
		return nil, refuse(CodeLimitExceeded, "%s %s is %d bytes, cap %d", want, oid, size, limit)
	}
	if err := reserve(size); err != nil {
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
	return r.lookupObjectType(code, oid, r.correctionRead)
}

func (r *Repo) lookupObjectType(code Code, oid string, observations *CorrectionObjects) (string, error) {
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
	// An ancestry failure can be the only observation of a missing commit.
	if observations != nil {
		if err := observations.observe(oid, line); err != nil {
			return "", err
		}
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
// It does not establish that a target path fits the host: slice 1b must
// check len(root)+1+len(path) against the host's path limit before it
// reports any target compatible (see MaxRelativePathBytes).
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
// 1–4 must precede it, so it requires a ValidatedRecipe; slice 1b's
// binding checks (row 5) go between ValidateRecipe and ValidateBase.
// Row 6 is tested in order: base-missing, base-ambiguous and
// base-invalid from the spelling alone, then (base-source-conflict is
// slice 1b's) the history-unavailable refusal OpenRepo deferred, then
// base-not-commit and base-unreachable. B's commit is read in full by
// OID, content-address verified and charged to the recipe's budget.
//
// A ValidatedBase does not make a target path usable on the host:
// MaxRelativePathBytes bounds the repository-relative path only.
// Slice 1b must check len(root)+1+len(path) against the host's limit
// (macOS PATH_MAX is 1024 bytes including the NUL; Windows MAX_PATH)
// before it reports any target compatible.
func (r *Repo) ValidateBase(v *ValidatedRecipe, assertion, head string) (*ValidatedBase, error) {
	if v == nil {
		return nil, &Refusal{Code: CodeUsage, Exit: ExitIO, Detail: "ValidateBase needs a ValidatedRecipe"}
	}
	if err := r.checkBaseSpelling(assertion); err != nil {
		return nil, err
	}
	if r.historyErr != nil {
		return nil, r.historyErr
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

// checkBaseSpelling is row 6's first three conditions, decided from the
// assertion alone. When Git rejected the repository format the OID
// length is unknown, so either supported length passes here and the
// deferred history-unavailable refusal follows.
func (r *Repo) checkBaseSpelling(assertion string) error {
	lens, format := []int{r.oidLen}, r.objectFormat
	if r.oidLen == 0 {
		lens, format = []int{40, 64}, "sha1 or sha256"
	}
	if assertion == "" {
		return refuse(CodeBaseMissing, "no base assertion")
	}
	for _, n := range lens {
		if isLowerHex(assertion, n) {
			return nil
		}
	}
	if len(assertion) < lens[len(lens)-1] && isLowerHex(assertion, len(assertion)) {
		return refuse(CodeBaseAmbiguous, "%q is an abbreviated OID", assertion)
	}
	return refuse(CodeBaseInvalid, "%q is not a full lowercase %s OID", assertion, format)
}

// A7.2 step 4 / A7.5 distinguish missing ancestry from host failures.
// Diagnostics alone are not proof of missing objects: only recognize
// Git's full-OID traversal diagnostics, then require a structured missing
// answer from cat-file. Unknown or mixed diagnostics remain I/O failures,
// and so does stderr that overflowed its cap: the discarded tail may hold
// an unrecognized line (GH #19 N3).
func (r *Repo) historyFailure(command string, res gitOutput) error {
	failure := ioFailure(CodeHistoryUnavailable, res.err, "git %s exited %d: %s", command, res.exit, res.stderr)
	if res.stderrOverflow {
		failure.Detail += " (stderr truncated)"
		return failure
	}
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
			if r.correctionRead != nil && ok && refusal.Code == CodeLimitExceeded {
				return err
			}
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
