package gitutil

// ADR-013 Amendment 5 — gitutil units for the A3 touch query and the
// byte-preserving include chain. Every row names the mutation it catches.

import (
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

const (
	a5OIDa = "1111111111111111111111111111111111111111"
	a5OIDb = "2222222222222222222222222222222222222222"
	a5OIDc = "3333333333333333333333333333333333333333"
	a5Blob = "4444444444444444444444444444444444444444"
	a5Zero = "0000000000000000000000000000000000000000"
)

func a5Rec(path string) string {
	return ":100644 100644 " + a5Zero + " " + a5Blob + " M\x00" + path + "\x00"
}

// A5-T44: the strict diff-tree parser. Mutation caught: an unparsable
// output read as empty (which would yield `footprint-unchanged`), or a
// lenient parser accepting an abbreviated name, a repeated or
// out-of-order header, a header with no record, or a path outside F.
func TestA5ClosureGitutil_A5T44_ParseDiffTreeTouches(t *testing.T) {
	order := []string{a5OIDa, a5OIDb, a5OIDc}
	f := []string{"product/provider.txt", "dir"}
	good := a5OIDa + "\x00" + a5Rec("product/provider.txt") + a5OIDc + "\x00" + a5Rec("dir/child")
	recs, err := ParseDiffTreeTouches(good, order, f)
	if err != nil {
		t.Fatalf("valid output refused: %v", err)
	}
	if len(recs) != 2 || recs[0].Commit != a5OIDa || recs[1].Commit != a5OIDc ||
		recs[0].Path != "product/provider.txt" || recs[1].Path != "dir/child" || recs[0].Status != "M" {
		t.Fatalf("records = %+v", recs)
	}
	if recs, err := ParseDiffTreeTouches("", order, f); err != nil || len(recs) != 0 {
		t.Fatalf("empty output: %v %+v", err, recs)
	}
	bad := map[string]string{
		"malformed-record":      a5OIDa + "\x00:100644 100644 " + a5Zero + " M\x00product/provider.txt\x00",
		"abbreviated-header":    a5OIDa[:12] + "\x00" + a5Rec("product/provider.txt"),
		"abbreviated-object":    a5OIDa + "\x00:100644 100644 " + a5Zero[:7] + " " + a5Blob + " M\x00product/provider.txt\x00",
		"out-of-order-header":   a5OIDb + "\x00" + a5Rec("dir") + a5OIDa + "\x00" + a5Rec("dir"),
		"repeated-header":       a5OIDa + "\x00" + a5Rec("dir") + a5OIDa + "\x00" + a5Rec("dir"),
		"header-without-record": a5OIDa + "\x00" + a5OIDb + "\x00" + a5Rec("dir"),
		"trailing-bare-header":  a5OIDa + "\x00" + a5Rec("dir") + a5OIDb + "\x00",
		"path-outside-F":        a5OIDa + "\x00" + a5Rec("product/sdk.txt"),
		"prefix-not-child":      a5OIDa + "\x00" + a5Rec("dirx"),
		"header-outside-walk":   strings.Repeat("9", 40) + "\x00" + a5Rec("dir"),
		"record-before-header":  a5Rec("dir"),
		"unterminated-field":    a5OIDa,
		"unterminated-path":     a5OIDa + "\x00:100644 100644 " + a5Zero + " " + a5Blob + " M\x00dir",
		"bad-status":            a5OIDa + "\x00:100644 100644 " + a5Zero + " " + a5Blob + " Q\x00dir\x00",
		"bad-mode":              a5OIDa + "\x00:100648 100644 " + a5Zero + " " + a5Blob + " M\x00dir\x00",
		"empty-path":            a5OIDa + "\x00:100644 100644 " + a5Zero + " " + a5Blob + " M\x00\x00",
	}
	for name, out := range bad {
		t.Run(name, func(t *testing.T) {
			if recs, err := ParseDiffTreeTouches(out, order, f); err == nil {
				t.Fatalf("accepted malformed output: %+v", recs)
			}
		})
	}
}

// A5-T44: the touch query's exact argv. Mutation caught: dropping
// `--no-abbrev`, `--no-renames`, `--ignore-submodules=none`, `-z`, or the
// precompose-off `-c` operand ahead of the subcommand.
func TestA5ClosureGitutil_A5T44_DiffTreeTouchArgsExact(t *testing.T) {
	got := DiffTreeTouchArgs([]string{"a", "b c"})
	want := []string{"-c", "core.precomposeUnicode=false", "diff-tree", "--stdin", "-r", "--raw", "-z",
		"--no-renames", "--no-abbrev", "--ignore-submodules=none", "--", "a", "b c"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("argv = %q\nwant %q", got, want)
	}
	if !reflect.DeepEqual(ConfigSelectionArgs, []string{"config", "--null", "--show-scope", "--name-only",
		"--get-regexp", `^core\.(worktree|bare)$`}) {
		t.Fatalf("config selection argv = %q", ConfigSelectionArgs)
	}
	if !reflect.DeepEqual(LsTreeArgs("T"), []string{"ls-tree", "-z", "T"}) {
		t.Fatalf("ls-tree argv = %q", LsTreeArgs("T"))
	}
}

// A5-T44: the D50 matching-count prefilter. Mutation caught: counting
// only exact values, or only the first match.
func TestA5ClosureGitutil_A5T44_RawBodyTrailerKeyCount(t *testing.T) {
	body := "subject\n\nbody\n\nTpatch-Feature: a\ntpatch-feature: b \r\nTPATCH-FEATURE :c\nTpatch-Featurex: d\nno colon\n"
	if n := RawBodyTrailerKeyCount(body, "Tpatch-Feature"); n != 3 {
		t.Fatalf("count = %d, want 3", n)
	}
	if n := RawBodyTrailerKeyCount("", "Tpatch-Feature"); n != 0 {
		t.Fatalf("empty body count = %d", n)
	}
}

// A5-T65: the real patch parser feeds the shared WildmatchLiteral and the
// ApplyCached include argument byte for byte. Only `\`, `*`, `?` and `[`
// are escaped; an invalid byte and its U+FFFD lookalike stay distinct.
// Mutation caught: rune iteration / WriteRune (rewrites 0xff to U+FFFD),
// any normalization, or losing or adding a metacharacter escape.
func TestA5ClosureGitutil_A5T65_ByteExactIncludeChain(t *testing.T) {
	cases := []struct {
		name, path, quoted, want string
	}{
		{"octal-ff", "d/\xff.txt", `"d/\377.txt"`, "d/\xff.txt"},
		{"fffd-lookalike", "d/\uFFFD.txt", `"d/\357\277\275.txt"`, "d/\uFFFD.txt"},
		{"multibyte", "d/caf\u00e9.txt", `"d/caf\303\251.txt"`, "d/caf\u00e9.txt"},
		{"backslash", `d/b\s.txt`, `"d/b\\s.txt"`, `d/b\\s.txt`},
		{"star", "d/s*.txt", "d/s*.txt", `d/s\*.txt`},
		{"question", "d/q?.txt", "d/q?.txt", `d/q\?.txt`},
		{"open-bracket", "d/[o.txt", "d/[o.txt", `d/\[o.txt`},
		{"close-bracket", "d/c].txt", "d/c].txt", "d/c].txt"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			a, b := c.quoted, c.quoted
			if strings.HasPrefix(c.quoted, `"`) {
				a = `"a/` + c.quoted[1:]
				b = `"b/` + c.quoted[1:]
			} else {
				a, b = "a/"+c.quoted, "b/"+c.quoted
			}
			patch := "diff --git " + a + " " + b + "\nindex " + a5Zero[:7] + ".." + a5Blob[:7] + " 100644\n--- " + a +
				"\n+++ " + b + "\n@@ -1 +1 @@\n-x\n+y\n"
			paths, err := PathsAffectedByPatchStrict(patch)
			if err != nil {
				t.Fatalf("parse: %v", err)
			}
			if len(paths) != 1 || paths[0] != c.path {
				t.Fatalf("parsed %q, want %q", paths, c.path)
			}
			if got := WildmatchLiteral(paths[0]); got != c.want {
				t.Fatalf("WildmatchLiteral = %q, want %q", got, c.want)
			}
		})
	}
	if WildmatchLiteral("\xff") == WildmatchLiteral("\uFFFD") {
		t.Fatal("an invalid byte and its U+FFFD lookalike collapsed")
	}
}

// A5-T65: a real ApplyCached run with the byte-exact include of a path
// holding byte 0xff (built with mktree -z, never a filesystem checkout)
// applies that path and not its U+FFFD lookalike sibling. Mutation
// caught: a rune-rewritten include matching nothing (0xff left
// unapplied) or matching the lookalike. D49 "Platform argv encoding":
// where process arguments are re-encoded (Windows) the 0xff include and
// pathspec cannot reach Git, so both helpers refuse them unanswered,
// without running Git, and leave the index unchanged; the valid U+FFFD
// lookalike still runs. The host arm follows a runtime probe of the argv
// channel, never GOOS; the reencoding-platform arm injects that platform
// on every OS. Mutation caught: a guard missing from either helper (the
// lookalike is changed or compared instead).
func TestA5ClosureGitutil_A5T65_ApplyCachedRawByteInclude(t *testing.T) {
	repo := newApplyFixtureRepo(t)
	git := func(stdin string, args ...string) string {
		cmd := exec.Command("git", args...)
		cmd.Dir = repo
		cmd.Stdin = strings.NewReader(stdin)
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %v: %s", args, err, out)
		}
		return strings.TrimSpace(string(out))
	}
	blob := git("x\n", "hash-object", "-w", "--stdin")
	sub := git("100644 blob "+blob+"\t\xff.txt\x00100644 blob "+blob+"\t\uFFFD.txt\x00", "mktree", "-z")
	root := git("040000 tree "+sub+"\td\x00", "mktree", "-z")
	commit := git("", "commit-tree", root, "-m", "raw")
	patch := "diff --git \"a/d/\\377.txt\" \"b/d/\\377.txt\"\n--- \"a/d/\\377.txt\"\n+++ \"b/d/\\377.txt\"\n@@ -1 +1 @@\n-x\n+y\n" +
		"diff --git \"a/d/\\357\\277\\275.txt\" \"b/d/\\357\\277\\275.txt\"\n--- \"a/d/\\357\\277\\275.txt\"\n+++ \"b/d/\\357\\277\\275.txt\"\n@@ -1 +1 @@\n-x\n+y\n"
	patchPath := filepath.Join(t.TempDir(), "raw.patch")
	if err := os.WriteFile(patchPath, []byte(patch), 0o644); err != nil {
		t.Fatal(err)
	}
	paths, err := PathsAffectedByPatchStrict(patch)
	if err != nil || len(paths) != 2 {
		t.Fatalf("parse: %v %q", err, paths)
	}
	open := func(t *testing.T) *TempIndex {
		t.Helper()
		idx, err := NewTempIndex(repo, filepath.Join(repo, ".git", "tpatch-verify"))
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = idx.Close() })
		if err := idx.ReadTree(commit); err != nil {
			t.Fatal(err)
		}
		return idx
	}
	byteExact := func(t *testing.T) {
		idx := open(t)
		if res := idx.ApplyCached(patchPath, []string{"d/\xff.txt"}); !res.OK {
			t.Fatalf("ApplyCached: exit %d: %s", res.ExitCode, res.Stderr)
		}
		if d := idx.DiffCachedQuiet(commit, []string{"d/\xff.txt"}); !d.Answered || d.Equal {
			t.Fatalf("the 0xff path was not applied: %+v", d)
		}
		if d := idx.DiffCachedQuiet(commit, []string{"d/\uFFFD.txt"}); !d.Answered || !d.Equal {
			t.Fatalf("the U+FFFD lookalike changed through the 0xff include: %+v", d)
		}
	}
	failClosed := func(t *testing.T) {
		idx := open(t)
		res := idx.ApplyCached(patchPath, []string{"d/\xff.txt"})
		if res.OK || res.ExitCode != -1 || res.ApplyAnswered() || res.Stderr != argvUnsafeRefusal {
			t.Fatalf("ApplyCached with a 0xff include did not refuse unanswered: %+v", res)
		}
		if d := idx.DiffCachedQuiet(commit, []string{"a.txt", "d/\xff.txt"}); d.Answered || d.Equal || d.Stderr != argvUnsafeRefusal {
			t.Fatalf("DiffCachedQuiet on the 0xff path did not refuse unanswered: %+v", d)
		}
		// The refused apply left the index unchanged: the lookalike (a
		// valid UTF-8 operand, still compared) equals the commit.
		if d := idx.DiffCachedQuiet(commit, []string{"d/\uFFFD.txt"}); !d.Answered || !d.Equal {
			t.Fatalf("the refused apply changed the index: %+v", d)
		}
		if res := idx.ApplyCached(patchPath, []string{"d/\uFFFD.txt"}); !res.OK {
			t.Fatalf("the valid U+FFFD include was refused: exit %d: %s", res.ExitCode, res.Stderr)
		}
		if d := idx.DiffCachedQuiet(commit, []string{"d/\uFFFD.txt"}); !d.Answered || d.Equal {
			t.Fatalf("the valid U+FFFD include did not apply its own hunk: %+v", d)
		}
	}
	t.Run("host", func(t *testing.T) {
		carries := a5ArgvEchoes(t, "d/\xff.txt")
		if carries != ArgvCarries("d/\xff.txt") {
			t.Fatalf("ArgvCarries disagrees with the host argv channel (carries=%v)", carries)
		}
		if carries {
			byteExact(t)
		} else {
			failClosed(t)
		}
	})
	t.Run("reencoding-platform", func(t *testing.T) {
		defer SetArgvReencodesForTest(true)()
		failClosed(t)
	})
}
