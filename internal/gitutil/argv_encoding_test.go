package gitutil

// ADR-013 Amendment 5 D49 "Platform argv encoding": the predicate that
// decides whether a path operand reaches Git byte-for-byte, its
// agreement with the host's real argv channel, and the refusal's
// classification as an execution failure.

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// a5ArgvEchoes reports whether arg reaches a Git process unchanged on
// this host: `git rev-parse --sq-quote` echoes its operands, so the
// echo equals the input exactly when the argv channel is
// byte-transparent for it. arg must contain no `'`, `!` or NUL.
func a5ArgvEchoes(t *testing.T, arg string) bool {
	t.Helper()
	cmd := exec.Command("git", "-c", PrecomposeOffConfig, "rev-parse", "--sq-quote", arg)
	cmd.Dir = t.TempDir()
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("argv probe: %v", err)
	}
	return string(out) == " '"+arg+"'\n"
}

func TestA5ClosureGitutil_ArgvCarries(t *testing.T) {
	cases := []struct {
		name, arg            string
		transparent, reencod bool
	}{
		{"ascii", "d/a.txt", true, true},
		{"ascii-glob", "d/a*b?[c].txt", true, true},
		{"nfd", "d/cafe\u0301.txt", true, true},
		{"replacement-char", "d/\uFFFD.txt", true, true},
		{"raw-ff", "d/\xff.txt", true, false},
		{"truncated-sequence", "d/\xc3.txt", true, false},
		{"surrogate-encoding", "d/\xed\xa0\x80.txt", true, false},
		{"nul", "d/a\x00b.txt", false, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			restore := SetArgvReencodesForTest(false)
			got := ArgvCarries(c.arg)
			restore()
			if got != c.transparent {
				t.Errorf("byte-transparent platform: ArgvCarries(%q) = %v, want %v", c.arg, got, c.transparent)
			}
			restore = SetArgvReencodesForTest(true)
			got = ArgvCarries(c.arg)
			restore()
			if got != c.reencod {
				t.Errorf("re-encoding platform: ArgvCarries(%q) = %v, want %v", c.arg, got, c.reencod)
			}
		})
	}
	// The unmodified predicate is sound on this host: every operand it
	// passes reaches Git unchanged. (It may refuse more than the host
	// loses, e.g. a surrogate encoding; T65/T66 pin the 0xff case exactly.)
	t.Run("sound-on-host", func(t *testing.T) {
		for _, c := range cases {
			if strings.IndexByte(c.arg, 0) >= 0 {
				continue
			}
			if ArgvCarries(c.arg) && !a5ArgvEchoes(t, c.arg) {
				t.Errorf("%s: ArgvCarries(%q) is true, but the host argv channel changed it", c.name, c.arg)
			}
		}
	})
}

// The refusal is an execution failure to every classifier, so callers
// map it to their unanswered/inconclusive outcome, never to an answer,
// a missing object (`git fetch --refetch`) or a network failure; Git is
// not run (a nonexistent patch file would otherwise produce Git's own
// diagnostic). Mutation caught: a refusal text that reads as an answer
// or as a missing object, or a guard placed after the Git call.
func TestA5ClosureGitutil_ArgvRefusalIsAnExecutionFailure(t *testing.T) {
	if IsMissingObjectError(argvUnsafeRefusal) || IsNetworkFetchError(argvUnsafeRefusal) || IsMalformedPatchDiagnostic(argvUnsafeRefusal) {
		t.Fatalf("refusal text matches a Git diagnostic class: %q", argvUnsafeRefusal)
	}
	for _, code := range []int{-1, 128} {
		if ApplyProbeAnswered(code, false, argvUnsafeRefusal) {
			t.Fatalf("refusal read as an apply answer at exit %d", code)
		}
	}
	repo := newApplyFixtureRepo(t)
	idx, err := NewTempIndex(repo, filepath.Join(repo, ".git", "tpatch-verify"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = idx.Close() })
	if err := idx.ReadTree("HEAD"); err != nil {
		t.Fatal(err)
	}
	missing := filepath.Join(t.TempDir(), "absent.patch")
	for _, mode := range []bool{false, true} {
		restore := SetArgvReencodesForTest(mode)
		for _, p := range []string{"d/a\x00b.txt", "d/\xff.txt"} {
			if ArgvCarries(p) {
				continue
			}
			if res := idx.ApplyCached(missing, []string{"f.txt", p}); res.OK || res.ExitCode != -1 || res.Stderr != argvUnsafeRefusal || res.ApplyAnswered() {
				t.Errorf("reencodes=%v ApplyCached(%q): %+v", mode, p, res)
			}
			if d := idx.DiffCachedQuiet("HEAD", []string{"f.txt", p}); d.Answered || d.Equal || d.ExitCode != -1 || d.Stderr != argvUnsafeRefusal {
				t.Errorf("reencodes=%v DiffCachedQuiet(%q): %+v", mode, p, d)
			}
			if r := DiffTreeTouches(repo, nil, []string{"f.txt", p}); r.Ran || r.ExitCode != -1 || r.Stderr != argvUnsafeRefusal {
				t.Errorf("reencodes=%v DiffTreeTouches(%q): %+v", mode, p, r)
			}
		}
		restore()
	}
	// Control: an operand the platform carries still reaches Git.
	defer SetArgvReencodesForTest(true)()
	if res := idx.ApplyCached(missing, []string{"d/\uFFFD.txt"}); res.ExitCode == -1 || res.Stderr == argvUnsafeRefusal {
		t.Fatalf("a carried include did not reach Git: %+v", res)
	}
	if d := idx.DiffCachedQuiet("HEAD", []string{"f.txt", "d/\uFFFD.txt"}); !d.Answered || !d.Equal {
		t.Fatalf("a carried pathspec did not reach Git: %+v", d)
	}
	if _, err := os.Stat(missing); !os.IsNotExist(err) {
		t.Fatalf("fixture: %v", err)
	}
}
