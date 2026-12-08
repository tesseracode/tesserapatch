package gitutil

// Git plumbing for historical closure (ADR-013 Amendment 5, slice A3).
// Every command here runs in the evidence environment (evidenceEnv:
// `GIT_NO_LAZY_FETCH=1` and `LC_ALL=C` appended last), never in the
// hardened shadow environment.

import (
	"bytes"
	"errors"
	"fmt"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// runEvidenceGitStdin is runEvidenceGit with stdin (ADR-013 Amendment 5
// D49). It is built on the same evidenceCmd.
func runEvidenceGitStdin(dir string, extraEnv []string, stdin string, args ...string) (string, string, error) {
	cmd := evidenceCmd(dir, extraEnv, args...)
	cmd.Stdin = strings.NewReader(stdin)
	var stdout, stderr strings.Builder
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()
	return stdout.String(), stderr.String(), err
}

// GitExitCode returns the exit code of a git command error, or -1 when
// the command did not run to an exit.
func GitExitCode(err error) int {
	if err == nil {
		return 0
	}
	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) {
		return exitErr.ExitCode()
	}
	return -1
}

// EvidenceGitResult is the raw result of one A3 evidence-environment
// command: stdout, stderr, the exit code and whether the process ran.
type EvidenceGitResult struct {
	Stdout   string
	Stderr   string
	ExitCode int
	// Ran is false when the process could not be started (exec failure).
	Ran bool
}

func evidenceResult(stdout, stderr string, err error) EvidenceGitResult {
	res := EvidenceGitResult{Stdout: stdout, Stderr: stderr, ExitCode: GitExitCode(err), Ran: true}
	if err != nil {
		var exitErr *exec.ExitError
		if !errors.As(err, &exitErr) {
			res.Ran = false
		}
	}
	return res
}

// DiffTreeTouchArgs is the exact argv of D49's touch query.
func DiffTreeTouchArgs(paths []string) []string {
	args := []string{"-c", PrecomposeOffConfig, "diff-tree", "--stdin", "-r", "--raw", "-z",
		"--no-renames", "--no-abbrev", "--ignore-submodules=none", "--"}
	return append(args, paths...)
}

// DiffTreeTouches runs D49's one touch query. pairs are (C, P) in R
// order; paths is the footprint F in bytewise order. The raw output is
// returned unparsed: ParseDiffTreeTouches is the strict parser. A path
// that cannot pass unchanged through this platform's command line
// (ArgvCarries) is refused without running git (Ran false); D48's
// lexical refusal already keeps such paths out of F.
func DiffTreeTouches(repoRoot string, pairs [][2]string, paths []string) EvidenceGitResult {
	if argvRefuses(paths) {
		return EvidenceGitResult{Stderr: argvUnsafeRefusal, ExitCode: -1}
	}
	var in strings.Builder
	for _, p := range pairs {
		in.WriteString(p[0])
		in.WriteByte(' ')
		in.WriteString(p[1])
		in.WriteByte('\n')
	}
	stdout, stderr, err := runEvidenceGitStdin(repoRoot, []string{LiteralPathspecsEnv}, in.String(), DiffTreeTouchArgs(paths)...)
	return evidenceResult(stdout, stderr, err)
}

// DiffTreeRecord is one raw record of D49's touch query.
type DiffTreeRecord struct {
	Commit  string
	OldMode string
	NewMode string
	OldOID  string
	NewOID  string
	Status  string
	Path    string
}

func isOctalMode(s string) bool {
	if len(s) != 6 {
		return false
	}
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '7' {
			return false
		}
	}
	return true
}

func isFullOID(s string) bool {
	if len(s) != 40 && len(s) != 64 {
		return false
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		if !(c >= '0' && c <= '9' || c >= 'a' && c <= 'f') {
			return false
		}
	}
	return true
}

// ParseDiffTreeTouches strictly parses D49's `diff-tree --stdin -r --raw
// -z` output. order is R (the stdin commits, oldest first); footprint is
// F. Every header must name an entry of R in strictly increasing order,
// none twice, each with at least one record; every path must be in F or
// a child `f/...` of a footprint path. Any violation is an error.
func ParseDiffTreeTouches(out string, order []string, footprint []string) ([]DiffTreeRecord, error) {
	pos := map[string]int{}
	for i, c := range order {
		pos[c] = i
	}
	inF := map[string]bool{}
	for _, f := range footprint {
		inF[f] = true
	}
	childOK := func(p string) bool {
		for _, f := range footprint {
			if strings.HasPrefix(p, f+"/") {
				return true
			}
		}
		return false
	}
	var recs []DiffTreeRecord
	data := []byte(out)
	last := -1
	current := ""
	currentCount := 0
	for len(data) > 0 {
		nul := bytes.IndexByte(data, 0)
		if nul < 0 {
			return nil, fmt.Errorf("diff-tree: unterminated field")
		}
		field := string(data[:nul])
		data = data[nul+1:]
		if strings.HasPrefix(field, ":") {
			if current == "" {
				return nil, fmt.Errorf("diff-tree: record before any commit header")
			}
			parts := strings.Split(field[1:], " ")
			if len(parts) != 5 || !isOctalMode(parts[0]) || !isOctalMode(parts[1]) ||
				!isFullOID(parts[2]) || !isFullOID(parts[3]) || !validRawStatus(parts[4]) {
				return nil, fmt.Errorf("diff-tree: malformed raw record")
			}
			nul = bytes.IndexByte(data, 0)
			if nul < 0 {
				return nil, fmt.Errorf("diff-tree: unterminated path")
			}
			path := string(data[:nul])
			data = data[nul+1:]
			if path == "" || !(inF[path] || childOK(path)) {
				return nil, fmt.Errorf("diff-tree: path outside the footprint")
			}
			recs = append(recs, DiffTreeRecord{Commit: current, OldMode: parts[0], NewMode: parts[1],
				OldOID: parts[2], NewOID: parts[3], Status: parts[4], Path: path})
			currentCount++
			continue
		}
		if current != "" && currentCount == 0 {
			return nil, fmt.Errorf("diff-tree: commit header with no record")
		}
		if !isFullOID(field) {
			return nil, fmt.Errorf("diff-tree: malformed commit header")
		}
		i, ok := pos[field]
		if !ok {
			return nil, fmt.Errorf("diff-tree: header names a commit outside the walk")
		}
		if i <= last {
			return nil, fmt.Errorf("diff-tree: out-of-order or repeated commit header")
		}
		last = i
		current = field
		currentCount = 0
	}
	if current != "" && currentCount == 0 {
		return nil, fmt.Errorf("diff-tree: commit header with no record")
	}
	return recs, nil
}

func validRawStatus(s string) bool {
	if s == "" {
		return false
	}
	switch s[0] {
	case 'A', 'C', 'D', 'M', 'R', 'T', 'U', 'X':
	default:
		return false
	}
	for i := 1; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}

// ── D47 admission probes ────────────────────────────────────────────────

// ConfigSelectionArgs is the exact argv of D47's name-only config query.
var ConfigSelectionArgs = []string{"config", "--null", "--show-scope", "--name-only", "--get-regexp", `^core\.(worktree|bare)$`}

// ConfigScopedName is one `--show-scope --name-only --null` record.
type ConfigScopedName struct {
	Scope string
	Name  string
}

// ConfigSelectionNames runs D47's config query in dir. Exit 1 with empty
// output means no such key. Any other non-zero result, or malformed
// output, is an error.
func ConfigSelectionNames(dir string) ([]ConfigScopedName, EvidenceGitResult, error) {
	stdout, stderr, err := runEvidenceGit(dir, nil, ConfigSelectionArgs...)
	res := evidenceResult(stdout, stderr, err)
	if err != nil {
		if res.Ran && res.ExitCode == 1 && stdout == "" {
			return nil, res, nil
		}
		return nil, res, fmt.Errorf("config exited %d", res.ExitCode)
	}
	names, perr := parseScopedNames(stdout)
	if perr != nil {
		return nil, res, perr
	}
	return names, res, nil
}

// parseScopedNames parses NUL-delimited (scope, key) pairs (A5-E15):
// with --null, --show-scope and --name-only Git prints
// `<scope>\0<key>\0` per entry.
func parseScopedNames(out string) ([]ConfigScopedName, error) {
	if out == "" {
		return nil, fmt.Errorf("config: empty output on success")
	}
	if !strings.HasSuffix(out, "\x00") {
		return nil, fmt.Errorf("config: unterminated record")
	}
	fields := strings.Split(strings.TrimSuffix(out, "\x00"), "\x00")
	if len(fields)%2 != 0 {
		return nil, fmt.Errorf("config: malformed pairs")
	}
	var names []ConfigScopedName
	for i := 0; i < len(fields); i += 2 {
		scope, name := fields[i], strings.ToLower(fields[i+1])
		switch scope {
		case "system", "global", "local", "worktree", "command":
		default:
			return nil, fmt.Errorf("config: unknown scope")
		}
		if name != "core.worktree" && name != "core.bare" {
			return nil, fmt.Errorf("config: unexpected key")
		}
		names = append(names, ConfigScopedName{Scope: scope, Name: name})
	}
	return names, nil
}

// ReplaceRefArgs is the exact argv of D47's replace-ref probe.
var ReplaceRefArgs = []string{"for-each-ref", "--count=1", "--format=%(refname)", "refs/replace/"}

// ReplaceRefsPresent runs D47's replace-ref probe in dir.
func ReplaceRefsPresent(dir string) (bool, EvidenceGitResult, error) {
	stdout, stderr, err := runEvidenceGit(dir, nil, ReplaceRefArgs...)
	res := evidenceResult(stdout, stderr, err)
	if err != nil {
		return false, res, fmt.Errorf("for-each-ref exited %d", res.ExitCode)
	}
	return strings.TrimSpace(stdout) != "", res, nil
}

// GraftsPathArgs is the exact argv of D47's grafts path query.
var GraftsPathArgs = []string{"rev-parse", "--path-format=absolute", "--git-path", "info/grafts"}

// GraftsPath resolves the grafts file path in dir.
func GraftsPath(dir string) (string, EvidenceGitResult, error) {
	stdout, stderr, err := runEvidenceGit(dir, nil, GraftsPathArgs...)
	res := evidenceResult(stdout, stderr, err)
	if err != nil {
		return "", res, fmt.Errorf("rev-parse exited %d", res.ExitCode)
	}
	if !strings.HasSuffix(stdout, "\n") || strings.Count(stdout, "\n") != 1 {
		return "", res, fmt.Errorf("rev-parse: malformed grafts path")
	}
	p := strings.TrimSuffix(stdout, "\n")
	if p == "" {
		return "", res, fmt.Errorf("rev-parse: empty grafts path")
	}
	return p, res, nil
}

// BindingQueryArgs is the exact argv of D47's binding query (step 4).
var BindingQueryArgs = []string{"rev-parse", "--path-format=absolute", "--show-toplevel", "--absolute-git-dir"}

// BindingQuery runs D47's binding query in dir and returns exactly the
// two LF-terminated records (top-level, admin directory).
func BindingQuery(dir string) (string, string, EvidenceGitResult, error) {
	stdout, stderr, err := runEvidenceGit(dir, nil, BindingQueryArgs...)
	res := evidenceResult(stdout, stderr, err)
	if err != nil {
		return "", "", res, fmt.Errorf("rev-parse exited %d", res.ExitCode)
	}
	if !strings.HasSuffix(stdout, "\n") {
		return "", "", res, fmt.Errorf("rev-parse: unterminated binding record")
	}
	recs := strings.Split(strings.TrimSuffix(stdout, "\n"), "\n")
	if len(recs) != 2 || recs[0] == "" || recs[1] == "" {
		return "", "", res, fmt.Errorf("rev-parse: binding needs exactly two records")
	}
	return recs[0], recs[1], res, nil
}

// TreeEntry is one strict `ls-tree -z` record.
type TreeEntry struct {
	Mode string
	Type string
	OID  string
	Name string
}

// LsTreeArgs is the exact argv of D48's listing read.
func LsTreeArgs(tree string) []string { return []string{"ls-tree", "-z", tree} }

// LsTree reads one non-recursive tree listing (D48 listing reads).
func LsTree(repoRoot, tree string) ([]TreeEntry, EvidenceGitResult, error) {
	stdout, stderr, err := runEvidenceGit(repoRoot, nil, LsTreeArgs(tree)...)
	res := evidenceResult(stdout, stderr, err)
	if err != nil {
		return nil, res, fmt.Errorf("ls-tree exited %d", res.ExitCode)
	}
	entries, perr := ParseLsTree(stdout)
	if perr != nil {
		return nil, res, perr
	}
	return entries, res, nil
}

// ParseLsTree parses `<mode> SP <type> SP <oid> TAB <name> NUL` records.
func ParseLsTree(out string) ([]TreeEntry, error) {
	if out == "" {
		return nil, nil
	}
	if !strings.HasSuffix(out, "\x00") {
		return nil, fmt.Errorf("ls-tree: unterminated record")
	}
	var entries []TreeEntry
	for _, rec := range strings.Split(strings.TrimSuffix(out, "\x00"), "\x00") {
		tab := strings.IndexByte(rec, '\t')
		if tab < 0 {
			return nil, fmt.Errorf("ls-tree: malformed record")
		}
		meta := strings.Split(rec[:tab], " ")
		name := rec[tab+1:]
		if len(meta) != 3 || !isOctalMode(meta[0]) || !isFullOID(meta[2]) || name == "" || strings.Contains(name, "/") {
			return nil, fmt.Errorf("ls-tree: malformed record")
		}
		switch meta[1] {
		case "blob", "tree", "commit":
		default:
			return nil, fmt.Errorf("ls-tree: unknown object type")
		}
		entries = append(entries, TreeEntry{Mode: meta[0], Type: meta[1], OID: meta[2], Name: name})
	}
	return entries, nil
}

// RawBodyTrailerKeyCount counts the raw body lines whose key matches key
// case-insensitively, with the same line rule as RawBodyHasTrailerLine
// but any value (ADR-013 Amendment 5 D50 prefilter).
func RawBodyTrailerKeyCount(body, key string) int {
	wantKey := strings.ToLower(key)
	n := 0
	for _, line := range strings.Split(body, "\n") {
		line = strings.TrimRight(line, " \t\r")
		idx := strings.Index(line, ":")
		if idx < 0 {
			continue
		}
		if strings.ToLower(strings.TrimSpace(line[:idx])) == wantKey {
			n++
		}
	}
	return n
}

// ShadowPathOwned reports whether path has the lexical shape of a shadow
// allocated for owner under repoRoot: absolute, parent
// `<abs repoRoot>/.tpatch/shadow`, base `<owner>-<ts>` with ts in the
// allocator's timestamp layout. It makes no filesystem observation.
func ShadowPathOwned(repoRoot, owner, path string) bool {
	if !filepath.IsAbs(path) || owner == "" {
		return false
	}
	absRoot, err := filepath.Abs(repoRoot)
	if err != nil {
		return false
	}
	if filepath.Dir(path) != filepath.Join(absRoot, filepath.FromSlash(shadowDir)) {
		return false
	}
	base := filepath.Base(path)
	if !strings.HasPrefix(base, owner+"-") {
		return false
	}
	_, perr := time.Parse(shadowTimestampLayout, strings.TrimPrefix(base, owner+"-"))
	return perr == nil
}

// PruneShadowPathEnv removes exactly the shadow worktree at path. It is
// the additive path-targeted delegate of ADR-013 Amendment 5 D47: the
// captured-path finalizer dispatches the frozen allocation path here
// instead of resolving the owner to its newest shadow. It checks the
// lexical owner/path shape, then reuses the unchanged pruneShadowPath.
func PruneShadowPathEnv(repoRoot, owner, path string, extraEnv []string) error {
	if !ShadowPathOwned(repoRoot, owner, path) {
		return fmt.Errorf("prune shadow: %q is not a shadow path of owner %q", path, owner)
	}
	return pruneShadowPath(repoRoot, path, extraEnv)
}

// TreeOfCommitArgs is the argv resolving a commit-ish to its tree.
func TreeOfCommitArgs(rev string) []string {
	return []string{"rev-parse", "--verify", "--end-of-options", rev + "^{tree}"}
}

// TreeOfCommit resolves rev to its tree object ID offline.
func TreeOfCommit(repoRoot, rev string) (string, EvidenceGitResult, error) {
	stdout, stderr, err := runEvidenceGit(repoRoot, nil, TreeOfCommitArgs(rev)...)
	res := evidenceResult(stdout, stderr, err)
	if err != nil {
		return "", res, fmt.Errorf("rev-parse exited %d", res.ExitCode)
	}
	out := strings.TrimSuffix(stdout, "\n")
	if out == "" || strings.ContainsAny(out, "\n\r\x00 ") {
		return "", res, fmt.Errorf("rev-parse output malformed")
	}
	return out, res, nil
}
