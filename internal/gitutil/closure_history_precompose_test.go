package gitutil

// A5-T56: D49's precompose-off operand. A structural guard (every OS)
// pins exactly the three D49 command builders, the flag before the
// subcommand, and its absence from ApplyCheck; an argv spy pins
// ApplyCached's include and no-include forms; the behavioral
// flag-removal sensitivity runs on darwin only, as the row requires.

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"testing"
)

// a5PrecomposeSites returns "<func>:<subcommand>" for every composite
// literal that uses PrecomposeOffConfig, or "<func>:misplaced" when the
// literal does not start with "-c", PrecomposeOffConfig, <subcommand>.
func a5PrecomposeSites(name, src string) ([]string, error) {
	fs := token.NewFileSet()
	f, err := parser.ParseFile(fs, name, src, parser.SkipObjectResolution)
	if err != nil {
		return nil, err
	}
	var sites []string
	for _, d := range f.Decls {
		fd, ok := d.(*ast.FuncDecl)
		if !ok || fd.Body == nil {
			continue
		}
		ast.Inspect(fd.Body, func(n ast.Node) bool {
			id, ok := n.(*ast.Ident)
			if !ok || id.Name != "PrecomposeOffConfig" {
				return true
			}
			sites = append(sites, fd.Name.Name+":use")
			return true
		})
		ast.Inspect(fd.Body, func(n ast.Node) bool {
			cl, ok := n.(*ast.CompositeLit)
			if !ok {
				return true
			}
			at := -1
			for i, e := range cl.Elts {
				if id, ok := e.(*ast.Ident); ok && id.Name == "PrecomposeOffConfig" {
					at = i
				}
			}
			if at < 0 {
				return true
			}
			lit := func(i int) string {
				if i < 0 || i >= len(cl.Elts) {
					return ""
				}
				b, ok := cl.Elts[i].(*ast.BasicLit)
				if !ok {
					return ""
				}
				s, _ := strconv.Unquote(b.Value)
				return s
			}
			if at != 1 || lit(0) != "-c" || lit(2) == "" || strings.HasPrefix(lit(2), "-") {
				sites = append(sites, fd.Name.Name+":misplaced")
			} else {
				sites = append(sites, fd.Name.Name+":"+lit(2))
			}
			return true
		})
	}
	sort.Strings(sites)
	return sites, nil
}

var a5PrecomposeWant = []string{
	"ApplyCached:apply", "ApplyCached:use",
	"DiffCachedQuiet:diff-index", "DiffCachedQuiet:use",
	"DiffTreeTouchArgs:diff-tree", "DiffTreeTouchArgs:use",
}

func a5PrecomposeAll(t *testing.T, override map[string]string) []string {
	t.Helper()
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	var all []string
	for _, name := range files {
		if strings.HasSuffix(name, "_test.go") {
			continue
		}
		raw, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		src := string(raw)
		if o, ok := override[name]; ok {
			src = o
		}
		s, err := a5PrecomposeSites(name, src)
		if err != nil {
			t.Fatal(err)
		}
		all = append(all, s...)
	}
	sort.Strings(all)
	return all
}

func TestA5ClosureGitutil_A5T56_PrecomposeStructuralGuard(t *testing.T) {
	if got := strings.Join(a5PrecomposeAll(t, nil), ","); got != strings.Join(a5PrecomposeWant, ",") {
		t.Fatalf("precompose-off sites = %s\nwant exactly %s", got, strings.Join(a5PrecomposeWant, ","))
	}
	raw, err := os.ReadFile("trailers.go")
	if err != nil {
		t.Fatal(err)
	}
	src := string(raw)
	mutants := map[string]string{
		"flag-after-subcommand": strings.Replace(src, `"-c", PrecomposeOffConfig, "apply", "--cached"`, `"apply", "-c", PrecomposeOffConfig, "--cached"`, 1),
		"flag-removed":          strings.Replace(src, `"-c", PrecomposeOffConfig, "diff-index"`, `"diff-index"`, 1),
		"flag-on-apply-check":   strings.Replace(src, `func (t *TempIndex) ApplyCheck(opts ApplyCheckOptions) ApplyCheckResult {`, "func (t *TempIndex) ApplyCheck(opts ApplyCheckOptions) ApplyCheckResult {\n\t_ = []string{\"-c\", PrecomposeOffConfig, \"apply\"}", 1),
	}
	for name, m := range mutants {
		if m == src {
			t.Fatalf("mutant %s did not apply", name)
		}
		if got := strings.Join(a5PrecomposeAll(t, map[string]string{"trailers.go": m}), ","); got == strings.Join(a5PrecomposeWant, ",") {
			t.Errorf("mutant %s not caught", name)
		}
	}
}

// a5NFDFixture holds a tree with an NFD-named file (mktree -z, never a
// checkout) and a patch changing it.
func a5NFDFixture(t *testing.T) (repo, commit, patchPath, nfd string) {
	repo = newApplyFixtureRepo(t)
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
	nfd = "d/cafe\u0301.txt"
	blob := git("x\n", "hash-object", "-w", "--stdin")
	sub := git("100644 blob "+blob+"\tcafe\u0301.txt\x00", "mktree", "-z")
	root := git("040000 tree "+sub+"\td\x00", "mktree", "-z")
	commit = git("", "commit-tree", root, "-m", "nfd")
	q := `d/cafe\314\201.txt`
	patch := "diff --git \"a/" + q + "\" \"b/" + q + "\"\n--- \"a/" + q + "\"\n+++ \"b/" + q + "\"\n@@ -1 +1 @@\n-x\n+y\n"
	patchPath = filepath.Join(t.TempDir(), "nfd.patch")
	if err := os.WriteFile(patchPath, []byte(patch), 0o644); err != nil {
		t.Fatal(err)
	}
	return repo, commit, patchPath, nfd
}

func TestA5ClosureGitutil_A5T56_ApplyCachedArgvAndNFD(t *testing.T) {
	repo, commit, patchPath, nfd := a5NFDFixture(t)
	idx, err := NewTempIndex(repo, filepath.Join(repo, ".git", "tpatch-verify"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = idx.Close() })
	if err := idx.ReadTree(commit); err != nil {
		t.Fatal(err)
	}
	t.Run("argv-no-include", func(t *testing.T) {
		absent := filepath.Join(t.TempDir(), "absent.patch")
		res := idx.ApplyCached(absent, nil)
		want := []string{"-c", PrecomposeOffConfig, "apply", "--cached", "--whitespace=nowarn", absent}
		if strings.Join(res.Args, "\x00") != strings.Join(want, "\x00") {
			t.Fatalf("argv %q, want %q", res.Args, want)
		}
	})
	t.Run("byte-exact-nfd-include", func(t *testing.T) {
		res := idx.ApplyCached(patchPath, []string{nfd})
		if !res.OK {
			t.Fatalf("ApplyCached NFD: exit %d: %s", res.ExitCode, res.Stderr)
		}
		want := []string{"-c", PrecomposeOffConfig, "apply", "--cached", "--whitespace=nowarn", "--include=" + nfd, patchPath}
		if strings.Join(res.Args, "\x00") != strings.Join(want, "\x00") {
			t.Fatalf("argv %q, want %q", res.Args, want)
		}
		if d := idx.DiffCachedQuiet(commit, []string{nfd}); !d.Answered || d.Equal {
			t.Fatalf("the NFD hunk was not applied / NFD mismatch not seen: %+v", d)
		}
	})
	t.Run("darwin-flag-removal-sensitivity", func(t *testing.T) {
		if runtime.GOOS != "darwin" {
			t.Skip("A5-T56: behavioral precompose sensitivity is macOS-only; structural guard and byte-exact controls ran")
		}
		// With precomposition on (the flag removed and the injected
		// setting winning), the NFD diff-index path is precomposed to NFC
		// and the real NFD mismatch is hidden.
		cmd := exec.Command("git", "-c", "core.precomposeUnicode=true", "diff-index", "--cached", "--quiet", "--ignore-submodules=none", commit, "--", nfd)
		cmd.Dir = repo
		cmd.Env = append(append(os.Environ(), idx.Env()...), LiteralPathspecsEnv)
		if err := cmd.Run(); err != nil {
			t.Fatalf("precomposing diff-index did not hide the NFD mismatch (exit %v): the flag-removal mutation would go unnoticed", err)
		}
	})
}

// A5-T56 mixed arms: a tree stores one spelling, the patch names the
// other; the modify preimage must fail, never cross-match. The
// both-spelling control changes only the named spelling.
func TestA5ClosureGitutil_A5T56_MixedSpellings(t *testing.T) {
	nfd, nfc := "cafe\u0301.txt", "caf\u00e9.txt"
	quote := func(name string) string {
		var b strings.Builder
		for i := 0; i < len(name); i++ {
			c := name[i]
			if c >= 0x80 {
				b.WriteString(`\` + strconv.FormatInt(int64(c), 8))
			} else {
				b.WriteByte(c)
			}
		}
		return `d/` + b.String()
	}
	build := func(t *testing.T, stored []string, patched string) (*TempIndex, string, string) {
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
		sort.Strings(stored)
		var entries strings.Builder
		for _, s := range stored {
			entries.WriteString("100644 blob " + blob + "\t" + s + "\x00")
		}
		sub := git(entries.String(), "mktree", "-z")
		root := git("040000 tree "+sub+"\td\x00", "mktree", "-z")
		commit := git("", "commit-tree", root, "-m", "mixed")
		q := quote(patched)
		patch := "diff --git \"a/" + q + "\" \"b/" + q + "\"\n--- \"a/" + q + "\"\n+++ \"b/" + q + "\"\n@@ -1 +1 @@\n-x\n+y\n"
		pp := filepath.Join(t.TempDir(), "p.patch")
		if err := os.WriteFile(pp, []byte(patch), 0o644); err != nil {
			t.Fatal(err)
		}
		idx, err := NewTempIndex(repo, filepath.Join(repo, ".git", "tpatch-verify"))
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = idx.Close() })
		if err := idx.ReadTree(commit); err != nil {
			t.Fatal(err)
		}
		return idx, commit, pp
	}
	for _, c := range []struct{ name, stored, patched string }{
		{"stored-nfd-patch-nfc", nfd, nfc},
		{"stored-nfc-patch-nfd", nfc, nfd},
	} {
		t.Run(c.name, func(t *testing.T) {
			idx, commit, pp := build(t, []string{c.stored}, c.patched)
			if res := idx.ApplyCached(pp, []string{"d/" + c.patched}); res.OK {
				t.Fatal("a modify of one spelling cross-matched the other spelling's preimage")
			}
			if d := idx.DiffCachedQuiet(commit, []string{"d/" + c.stored}); !d.Answered || !d.Equal {
				t.Fatalf("stored spelling changed: %+v", d)
			}
		})
	}
	t.Run("both-spelling-control", func(t *testing.T) {
		idx, commit, pp := build(t, []string{nfd, nfc}, nfd)
		if res := idx.ApplyCached(pp, []string{"d/" + nfd}); !res.OK {
			t.Fatalf("NFD apply: exit %d: %s", res.ExitCode, res.Stderr)
		}
		if d := idx.DiffCachedQuiet(commit, []string{"d/" + nfd}); !d.Answered || d.Equal {
			t.Fatalf("NFD entry not changed: %+v", d)
		}
		if d := idx.DiffCachedQuiet(commit, []string{"d/" + nfc}); !d.Answered || !d.Equal {
			t.Fatalf("NFC twin changed or compare cross-matched: %+v", d)
		}
	})
}

// A5-T55 helper-only variant: the inner touch query, invoked without D48
// admission (public A3 refuses non-ascii-path first; see the workflow
// A5-T55 arm), names A's NFD-only F edit beside C's ASCII F edit, so a
// walk would stop at A, not explain past it. On darwin, removing the
// query flag (precomposition on) hides A while C keeps the touching set
// nonempty. This helper bypass is not a supported A3 path.
func TestA5ClosureGitutil_A5T55_HelperNFDTouch(t *testing.T) {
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
	nfdName := "cafe\u0301.txt"
	nfd := "d/" + nfdName
	x := git("x\n", "hash-object", "-w", "--stdin")
	y := git("y\n", "hash-object", "-w", "--stdin")
	tree := func(ascii, uni string) string {
		sub := git("100644 blob "+uni+"\t"+nfdName+"\x00", "mktree", "-z")
		return git("100644 blob "+ascii+"\ta.txt\x00040000 tree "+sub+"\td\x00", "mktree", "-z")
	}
	b0 := git("", "commit-tree", tree(x, x), "-m", "base")
	c := git("", "commit-tree", tree(y, x), "-p", b0, "-m", "C ascii")
	a := git("", "commit-tree", tree(y, y), "-p", c, "-m", "A nfd-only")
	order := []string{c, a}
	pairs := [][2]string{{c, b0}, {a, c}}
	f := []string{"a.txt", nfd}
	res := DiffTreeTouches(repo, pairs, f)
	if !res.Ran || res.ExitCode != 0 {
		t.Fatalf("touch query: %+v", res)
	}
	recs, err := ParseDiffTreeTouches(res.Stdout, order, f)
	if err != nil {
		t.Fatal(err)
	}
	var sawA bool
	for _, r := range recs {
		if r.Commit == a {
			if r.Path != nfd {
				t.Fatalf("A touches %q, want the byte-exact NFD path", r.Path)
			}
			sawA = true
		}
	}
	if !sawA {
		t.Fatalf("A's NFD-only F edit was not reported: %+v", recs)
	}
	t.Run("darwin-flag-removal-hides-A", func(t *testing.T) {
		if runtime.GOOS != "darwin" {
			t.Skip("A5-T55: precomposition sensitivity is macOS-only")
		}
		args := DiffTreeTouchArgs(f)
		args[1] = "core.precomposeUnicode=true"
		cmd := exec.Command("git", args...)
		cmd.Dir = repo
		cmd.Env = append(os.Environ(), LiteralPathspecsEnv)
		cmd.Stdin = strings.NewReader(c + " " + b0 + "\n" + a + " " + c + "\n")
		out, err := cmd.Output()
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(string(out), a) {
			t.Fatal("precomposition on did not hide A: the flag-removal mutation would go unnoticed")
		}
		if !strings.Contains(string(out), c) {
			t.Fatal("C no longer keeps the touching set nonempty")
		}
	})
}

// A5-T66 (raw 0xff, all platforms) and A5-T57 (NFD, helper level): the
// E-series replay boundary. The recorded child changes an ASCII path and
// the special path; replaying it onto the target landing through the
// shared helpers and comparing against HEAD on the special path must
// differ when HEAD undid only the special hunk, and match for the child
// itself and when HEAD changed only the outside lookalike twin. The
// lossy-encoder negative shows a rune-rewritten include skipping the
// hunk with exit 0 and a false equal. No native verify success claimed.
//
// D49 "Platform argv encoding": where process arguments are re-encoded
// (Windows), a special path that is not valid UTF-8 cannot reach Git, so
// every arm that names it fails closed: the replay or the compare is
// unanswered, never Equal. The host arms follow a runtime probe of the
// argv channel (a5ArgvEchoes), never GOOS; the reencoding-platform arms
// inject that platform on every OS. The NFD row is valid UTF-8 and keeps
// its byte-exact expectations everywhere.
func TestA5ClosureGitutil_A5T66_A5T57_ReplayBoundary(t *testing.T) {
	type spec struct {
		row, special, twin, quoted, twinQuoted string
	}
	for _, s := range []spec{
		{"A5-T66", "\xff.txt", "\uFFFD.txt", `\377.txt`, `\357\277\275.txt`},
		{"A5-T57", "cafe\u0301.txt", "caf\u00e9.txt", `cafe\314\201.txt`, `caf\303\251.txt`},
	} {
		t.Run(s.row, func(t *testing.T) {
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
			x := git("x\n", "hash-object", "-w", "--stdin")
			y := git("y\n", "hash-object", "-w", "--stdin")
			commit := func(ascii, special, twin string) string {
				ents := []string{"100644 blob " + special + "\t" + s.special, "100644 blob " + twin + "\t" + s.twin}
				sort.Slice(ents, func(i, j int) bool {
					return strings.SplitN(ents[i], "\t", 2)[1] < strings.SplitN(ents[j], "\t", 2)[1]
				})
				sub := git(strings.Join(ents, "\x00")+"\x00", "mktree", "-z")
				root := git("100644 blob "+ascii+"\ta.txt\x00040000 tree "+sub+"\td\x00", "mktree", "-z")
				return git("", "commit-tree", root, "-m", "c")
			}
			target := commit(x, x, x)
			child := commit(y, y, x)
			undone := commit(y, x, x)
			twinOnly := commit(y, y, y)
			hunk := func(q string) string {
				return "diff --git \"a/d/" + q + "\" \"b/d/" + q + "\"\n--- \"a/d/" + q + "\"\n+++ \"b/d/" + q + "\"\n@@ -1 +1 @@\n-x\n+y\n"
			}
			patch := "diff --git a/a.txt b/a.txt\n--- a/a.txt\n+++ b/a.txt\n@@ -1 +1 @@\n-x\n+y\n" + hunk(s.quoted)
			pp := filepath.Join(t.TempDir(), "child.patch")
			if err := os.WriteFile(pp, []byte(patch), 0o644); err != nil {
				t.Fatal(err)
			}
			paths, err := PathsAffectedByPatchStrict(patch)
			if err != nil || len(paths) != 2 {
				t.Fatalf("parse: %v %q", err, paths)
			}
			special := "d/" + s.special
			// replay returns the compare, or an unanswered result carrying
			// the apply failure when the replay itself was refused for an
			// operand the platform's argv cannot carry. Any other apply
			// failure is a fixture error.
			replay := func(t *testing.T, include []string, head string) DiffCachedResult {
				idx, err := NewTempIndex(repo, filepath.Join(repo, ".git", "tpatch-verify"))
				if err != nil {
					t.Fatal(err)
				}
				defer idx.Close()
				if err := idx.ReadTree(target); err != nil {
					t.Fatal(err)
				}
				if res := idx.ApplyCached(pp, include); !res.OK {
					if res.Stderr != argvUnsafeRefusal || res.ExitCode != -1 || res.ApplyAnswered() {
						t.Fatalf("replay apply: exit %d: %s", res.ExitCode, res.Stderr)
					}
					return DiffCachedResult{ExitCode: res.ExitCode, Stderr: res.Stderr}
				}
				return idx.DiffCachedQuiet(head, []string{"a.txt", special})
			}
			// failClosed: an arm naming an operand the argv cannot carry
			// must be unanswered by the argv refusal and never Equal.
			failClosed := func(t *testing.T, what string, d DiffCachedResult) {
				t.Helper()
				if d.Answered || d.Equal || d.ExitCode != -1 || d.Stderr != argvUnsafeRefusal {
					t.Fatalf("%s did not fail closed on a re-encoding platform: %+v", what, d)
				}
			}
			arms := func(t *testing.T) {
				lossy := !ArgvCarries(special)
				t.Run("head-undid-special-differs", func(t *testing.T) {
					d := replay(t, paths, undone)
					if lossy {
						failClosed(t, "undone special hunk", d)
					} else if !d.Answered || d.Equal {
						t.Fatalf("undone special hunk compared equal: %+v", d)
					}
				})
				t.Run("child-control-matches", func(t *testing.T) {
					d := replay(t, paths, child)
					if lossy {
						failClosed(t, "child control", d)
					} else if !d.Answered || !d.Equal {
						t.Fatalf("child control differs: %+v", d)
					}
				})
				t.Run("outside-twin-control-matches", func(t *testing.T) {
					d := replay(t, paths, twinOnly)
					if lossy {
						failClosed(t, "outside twin control", d)
					} else if !d.Answered || !d.Equal {
						t.Fatalf("outside twin edit leaked into the compare: %+v", d)
					}
				})
				t.Run("lossy-encoder-negative", func(t *testing.T) {
					enc := []string{"a.txt", "d/" + strings.ToValidUTF8(s.special, "\uFFFD")}
					if s.row == "A5-T57" {
						enc[1] = "d/" + s.twin // an NFC-normalizing encoder
					}
					d := replay(t, enc, undone)
					if lossy {
						// The lossy include is valid UTF-8 and skips the hunk
						// with exit 0; the compare on the real path is what
						// refuses, so the false equal cannot form.
						failClosed(t, "compare after the lossy include", d)
						return
					}
					if !d.Answered {
						t.Fatalf("lossy replay unanswered: %+v", d)
					} else if d.Equal {
						return // false equal demonstrated with exit-0 skipped hunk
					}
					t.Fatal("the lossy include did not reproduce the skipped-hunk false equal")
				})
			}
			if carries := a5ArgvEchoes(t, special); carries != ArgvCarries(special) {
				t.Fatalf("ArgvCarries(%q) = %v, but the host argv channel carries it: %v", special, !carries, carries)
			}
			arms(t)
			t.Run("reencoding-platform", func(t *testing.T) {
				defer SetArgvReencodesForTest(true)()
				if want := s.row == "A5-T57"; ArgvCarries(special) != want {
					t.Fatalf("injected re-encoding: ArgvCarries(%q) = %v, want %v", special, !want, want)
				}
				arms(t)
			})
			if s.row != "A5-T57" {
				return
			}
			// Both config injection mechanisms try core.precomposeUnicode=
			// true; the shared helpers' operand must still win.
			for _, mech := range []struct {
				name string
				env  [][2]string
			}{
				{"config-injection-parameters", [][2]string{{"GIT_CONFIG_PARAMETERS", "'core.precomposeunicode'='true'"}}},
				{"config-injection-count", [][2]string{{"GIT_CONFIG_COUNT", "1"}, {"GIT_CONFIG_KEY_0", "core.precomposeUnicode"}, {"GIT_CONFIG_VALUE_0", "true"}}},
			} {
				t.Run(mech.name, func(t *testing.T) {
					for _, kv := range mech.env {
						t.Setenv(kv[0], kv[1])
					}
					if got := git("", "config", "--get", "core.precomposeUnicode"); got != "true" {
						t.Fatalf("fixture: injection not visible to git: %q", got)
					}
					if d := replay(t, paths, undone); !d.Answered || d.Equal {
						t.Fatalf("injected precompose made the undone special hunk compare equal: %+v", d)
					}
					if d := replay(t, paths, child); !d.Answered || !d.Equal {
						t.Fatalf("injected precompose broke the child control: %+v", d)
					}
					if d := replay(t, paths, twinOnly); !d.Answered || !d.Equal {
						t.Fatalf("injected precompose leaked the outside twin: %+v", d)
					}
				})
			}
		})
	}
}
