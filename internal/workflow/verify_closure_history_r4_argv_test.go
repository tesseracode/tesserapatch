package workflow

import (
	"crypto/sha256"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// a5T117LogFormat is the enumeration format of D17's single log, copied
// as a literal so the oracle does not share the product constant.
const a5T117LogFormat = "--format=%H%x1f%P%x1f%(trailers:key=Tpatch-Feature,valueonly,separator=%x1e)%x1f%(trailers:key=Tpatch-Patch-SHA,valueonly,separator=%x1e)%x1f%(trailers:key=Tpatch-Recipe-SHA,valueonly,separator=%x1e)%x1f%(trailers:key=Tpatch-Base-Commit,valueonly,separator=%x1e)%x1f%B"

// a5T117Symbols names every commit, root tree and product subtree by
// fixture-side Git (commit subjects), and every captured patch by the
// sha256 of the stored artifact, without calling product code.
func a5T117Symbols(t *testing.T, root string) map[string]string {
	t.Helper()
	sym := map[string]string{}
	name := func(v, s string) {
		if _, ok := sym[v]; !ok {
			sym[v] = s
		}
	}
	for _, line := range strings.Split(mustGit(t, root, "log", "--format=%H %s", "HEAD"), "\n") {
		oid, subject, ok := strings.Cut(line, " ")
		if !ok {
			t.Fatalf("fixture log line %q", line)
		}
		s := strings.ReplaceAll(subject, " ", "-")
		if old, dup := sym[oid]; dup {
			t.Fatalf("fixture commit %s named twice (%s, %s)", oid, old, s)
		}
		sym[oid] = "C[" + s + "]"
	}
	for _, line := range strings.Split(mustGit(t, root, "log", "--format=%H %s", "HEAD"), "\n") {
		oid, subject, _ := strings.Cut(line, " ")
		s := strings.ReplaceAll(subject, " ", "-")
		name(mustGit(t, root, "rev-parse", oid+"^{tree}"), "T["+s+"]")
		if out, err := a5GitOutput(root, "rev-parse", "--verify", "-q", oid+":product"); err == nil {
			name(out, "T["+s+":product]")
		}
	}
	entries, err := os.ReadDir(filepath.Join(root, ".tpatch", "features"))
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		b, err := os.ReadFile(filepath.Join(root, ".tpatch", "features", e.Name(), "artifacts", "post-apply.patch"))
		if err != nil {
			continue
		}
		hash := fmt.Sprintf("%x", sha256.Sum256(b))
		if old, dup := sym[hash]; dup {
			t.Fatalf("fixture patch %s has the same bytes as %s", e.Name(), old)
		}
		sym[hash] = "P[" + e.Name() + "]"
	}
	byName := make(map[string]string, len(sym))
	for value, symbol := range sym {
		if prior, dup := byName[symbol]; dup {
			t.Fatalf("fixture symbol %s represents both %s and %s", symbol, prior, value)
		}
		byName[symbol] = value
	}
	return sym
}

func a5GitOutput(dir string, args ...string) (string, error) {
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	out, err := cmd.Output()
	return strings.TrimSpace(string(out)), err
}

var a5T117PatchArg = regexp.MustCompile(`^<(captured-patch|overlap-patch)-sha256:([0-9a-f]{64})>$`)

// a5T117Symbolic renders every normalized Git event as "cwd|argv" with
// commits, trees and patches replaced by fixture symbols. An unnamed
// object id or patch input fails the leaf: the oracle names every operand.
func a5T117Symbolic(t *testing.T, events []a5ComparatorEvent, sym map[string]string) []string {
	t.Helper()
	var out []string
	for _, e := range events {
		cwd := map[string]string{"<root>": "R", "<shadow-1>": "S"}[e.CWD]
		if cwd == "" {
			t.Fatalf("Git cwd %q is neither the root nor the single shadow", e.CWD)
		}
		args := make([]string, len(e.Argv))
		for i, arg := range e.Argv {
			if m := a5T117PatchArg.FindStringSubmatch(arg); m != nil {
				s, ok := sym[m[2]]
				if !ok {
					t.Fatalf("%s input %s is not a stored post-apply artifact", m[1], m[2])
				}
				args[i] = m[1] + ":" + s
				continue
			}
			if strings.HasPrefix(arg, "--format=%H") {
				if arg != a5T117LogFormat {
					t.Fatalf("enumeration format %q", arg)
				}
				args[i] = "--format=<D17>"
				continue
			}
			base, suffix := arg, ""
			if k := strings.Index(arg, "^"); k >= 0 {
				base, suffix = arg[:k], arg[k:]
			}
			if len(base) == 40 && strings.Trim(base, "0123456789abcdef") == "" {
				s, ok := sym[base]
				if !ok {
					t.Fatalf("object id %s in %q is not a fixture commit, tree or product subtree", base, e.Argv)
				}
				args[i] = s + suffix
				continue
			}
			args[i] = arg
		}
		out = append(out, cwd+"|"+strings.Join(args, " "))
	}
	return out
}

var a5T117Prefix = []string{
	"R|--version",
	"R|config --null --show-scope --name-only --get-regexp ^core\\.(worktree|bare)$",
	"R|for-each-ref --count=1 --format=%(refname) refs/replace/",
	"R|rev-parse --path-format=absolute --git-path info/grafts",
	"R|rev-parse --path-format=absolute --show-object-format --is-shallow-repository --git-dir",
	"R|config --get-regexp ^remote\\..*\\.(promisor|partialclonefilter)$",
	"R|rev-parse HEAD",
}

var a5T117Bracket = []string{
	"S|config --null --show-scope --name-only --get-regexp ^core\\.(worktree|bare)$",
	"S|for-each-ref --count=1 --format=%(refname) refs/replace/",
	"S|rev-parse --path-format=absolute --git-path info/grafts",
	"S|rev-parse --path-format=absolute --show-toplevel --absolute-git-dir",
}

var a5T117Cleanup = []string{
	"R|worktree remove --force <shadow-1>",
	"R|worktree prune",
}

func a5T117Join(parts ...[]string) []string {
	var out []string
	for _, p := range parts {
		out = append(out, p...)
	}
	return out
}

// a5T117ArgvOracle is the independent full-argv oracle for each mode:
// every Git command, in order, with cwd, including the D47 bracket and
// cleanup. Commits are named by fixture subject (C[...]), trees by the
// commit they belong to (T[...]) and patch operands by the stored
// artifact whose bytes Git received (P[slug]).
func a5T117ArgvOracle(mode string) []string {
	const (
		client   = "C[feat:-land-client]"
		provider = "C[feat:-land-provider]"
		upgrade  = "C[feat:-land-upgrade]"
		seed     = "C[product-seed]"
	)
	enumerate := func(head string) []string {
		return []string{"R|log --topo-order --reverse -z --format=<D17> --end-of-options " + head}
	}
	// The target's own landed patch: forward at its parent, reverse at
	// its commit.
	target := []string{
		"R|read-tree " + client + "^",
		"R|apply --check --cached -C1 captured-patch:P[client]",
		"R|read-tree " + client,
		"R|apply --check --cached --reverse captured-patch:P[client]",
	}
	shadow := func(at string) []string {
		return append([]string{"R|worktree add --detach -q <shadow-1> " + at}, a5T117Bracket...)
	}
	snapshot := []string{"S|add -A -f", "S|write-tree"}
	terminal := func(tree string) []string {
		return []string{
			"S|read-tree --reset -u " + tree,
			"S|clean -fdx",
			"S|apply --check captured-patch:P[client]",
		}
	}
	switch mode {
	case "forward":
		return a5T117Join(a5T117Prefix, enumerate(provider), []string{
			"R|worktree add --detach -q <shadow-1> " + provider,
		}, a5T117Bracket, snapshot, a5T117Cleanup)
	case "dormant":
		return a5T117Join(a5T117Prefix, enumerate(client),
			[]string{"R|merge-base --is-ancestor " + provider + " " + client},
			target,
			shadow(provider),
			[]string{
				"R|merge-base --is-ancestor " + seed + " " + client,
				"R|read-tree " + provider,
				"R|apply --check --cached --reverse captured-patch:P[provider]",
				"R|read-tree " + provider + "^",
				"R|apply --check --cached -C1 captured-patch:P[provider]",
			},
			snapshot,
			terminal("T[feat:-land-provider]"),
			a5T117Cleanup)
	case "triggered":
		return a5T117Join(a5T117Prefix, enumerate(client),
			[]string{"R|merge-base --is-ancestor " + upgrade + " " + client},
			target,
			shadow(upgrade),
			[]string{
				"R|merge-base --is-ancestor " + seed + " " + client,
				// The dependency's reverse check fails at the upgrade.
				"R|read-tree " + upgrade,
				"R|apply --check --cached --reverse captured-patch:P[provider]",
				"R|apply --check --cached --reverse -C0 --verbose captured-patch:P[provider]",
				// Historical closure: the upgrade over the provider landing.
				"R|merge-base --is-ancestor " + provider + " " + upgrade,
				"R|rev-parse --verify --end-of-options " + upgrade + "^{tree}",
				"R|ls-tree -z T[feat:-land-upgrade]",
				"R|ls-tree -z T[feat:-land-upgrade:product]",
				"R|read-tree " + provider,
				"R|apply --check --cached --reverse captured-patch:P[provider]",
				"R|-c core.precomposeUnicode=false diff-tree --stdin -r --raw -z --no-renames --no-abbrev --ignore-submodules=none -- product/provider.txt",
				"R|merge-base --is-ancestor " + provider + " " + client,
				"R|read-tree " + provider,
				"R|-c core.precomposeUnicode=false apply --cached --whitespace=nowarn captured-patch:P[upgrade]",
				"R|-c core.precomposeUnicode=false diff-index --cached --quiet --ignore-submodules=none " + upgrade + " -- product/provider.txt product/sdk.txt",
				"R|read-tree " + provider + "^",
				"R|apply --check --cached -C1 captured-patch:P[provider]",
			},
			snapshot,
			[]string{
				"R|rev-parse --verify --end-of-options " + seed + "^{tree}",
				"R|ls-tree -z T[product-seed]",
				"R|ls-tree -z T[product-seed:product]",
				"R|rev-parse --verify --end-of-options T[feat:-land-upgrade]^{tree}",
			},
			terminal("T[feat:-land-upgrade]"),
			// Explanation publication: HEAD recheck, root selectors,
			// then the retained shadow's closing D47 bracket.
			[]string{"R|rev-parse HEAD"},
			a5T117Prefix[1:4],
			a5T117Bracket,
			a5T117Cleanup)
	}
	return nil
}

func a5T117CheckArgv(t *testing.T, mode string, events []a5ComparatorEvent, root string) {
	t.Helper()
	got := a5T117Symbolic(t, a5ComparatorGit(events, root), a5T117Symbols(t, root))
	want := a5T117ArgvOracle(mode)
	if !slices.Equal(got, want) {
		t.Fatalf("%s full Git argv/cwd differs from the oracle:\n got:\n  %s\nwant:\n  %s", mode, strings.Join(got, "\n  "), strings.Join(want, "\n  "))
	}
}
