package gitutil

import (
	"bytes"
	"fmt"
	"os/exec"
	"sort"
	"strings"
)

// ApplyRecordPaths returns every path that `git apply` itself reads
// from patch when run in repoRoot with ForwardApplyExcluding's parse
// options (no -p, --directory, --include, --recount or
// --unidiff-zero) and without its --exclude filters, so excluded
// records are named too. It is a parse-only enumeration: `--numstat`
// keeps Git from touching the worktree or index.
//
// The forward run names each record's post-image path, or the deleted
// path; the --reverse run swaps the sides, so it names each record's
// pre-image path, or the created path. Together they name both sides of
// every record Git would execute, in whatever grammar Git recognized it.
// The whitespace action is fixed so a repository's apply.whitespace
// setting cannot fail only one direction.
//
// Any Git error, including input with no records, or output that is not
// the documented `-z` numstat form, is an error. The result is sorted
// and has no duplicates.
func ApplyRecordPaths(repoRoot, patch string) ([]string, error) {
	seen := map[string]bool{}
	for _, reverse := range []bool{false, true} {
		args := []string{"apply", "--numstat", "-z", "--whitespace=nowarn"}
		if reverse {
			args = append(args, "--reverse")
		}
		args = append(args, "-")
		cmd := exec.Command("git", args...)
		cmd.Dir = repoRoot
		cmd.Stdin = strings.NewReader(patch)
		var stdout, stderr bytes.Buffer
		cmd.Stdout = &stdout
		cmd.Stderr = &stderr
		if err := cmd.Run(); err != nil {
			return nil, fmt.Errorf("git %s: %s: %w", strings.Join(args, " "), strings.TrimSpace(stderr.String()), err)
		}
		names, err := parseApplyNumstatZ(stdout.Bytes())
		if err != nil {
			return nil, fmt.Errorf("git %s: %w", strings.Join(args, " "), err)
		}
		for _, name := range names {
			seen[name] = true
		}
	}
	paths := make([]string, 0, len(seen))
	for name := range seen {
		paths = append(paths, name)
	}
	sort.Strings(paths)
	return paths, nil
}

// parseApplyNumstatZ reads `git apply --numstat -z` output: one
// `<added>\t<deleted>\t<path>\x00` entry per record, with `-` for both
// counts of a binary record. The path is everything after the second
// tab, so a path may itself contain tabs or newlines.
func parseApplyNumstatZ(out []byte) ([]string, error) {
	if len(out) == 0 {
		return nil, fmt.Errorf("numstat output names no records")
	}
	if out[len(out)-1] != 0 {
		return nil, fmt.Errorf("numstat output is not NUL-terminated")
	}
	entries := bytes.Split(out[:len(out)-1], []byte{0})
	names := make([]string, 0, len(entries))
	for i, entry := range entries {
		fields := bytes.SplitN(entry, []byte{'\t'}, 3)
		if len(fields) != 3 {
			return nil, fmt.Errorf("numstat entry %d is malformed", i+1)
		}
		added, deleted, name := string(fields[0]), string(fields[1]), string(fields[2])
		binary := added == "-" && deleted == "-"
		if !binary && (!numstatCount(added) || !numstatCount(deleted)) {
			return nil, fmt.Errorf("numstat entry %d has malformed counts", i+1)
		}
		if name == "" {
			return nil, fmt.Errorf("numstat entry %d names no path", i+1)
		}
		names = append(names, name)
	}
	return names, nil
}

func numstatCount(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}
