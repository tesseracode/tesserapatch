package workflow

// A5-T54: raw diff-tree records that add an F path, change its type,
// retarget a symlink (120000→120000) or move a gitlink (160000→160000)
// refuse unsupported-footprint-change with commit, path and modes
// retained. Plumbing-built index entries; no worktree checkout.

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/tesseracode/tesserapatch/internal/gitutil"
)

func TestA5ClosureRowsRawRecordModes(t *testing.T) {
	fx := newA5Fixture(t)
	blob := func(body string) string {
		return strings.TrimSpace(mustGitStdin(t, fx.root, body, "hash-object", "-w", "--stdin"))
	}
	head := func() string { return strings.TrimSpace(mustGit(t, fx.root, "rev-parse", "HEAD")) }
	set := func(mode, oid, path string) {
		mustGit(t, fx.root, "update-index", "--add", "--cacheinfo", mode+","+oid+","+path)
	}
	commit := func(msg string) string {
		mustGit(t, fx.root, "commit", "-q", "--allow-empty", "-m", msg)
		return head()
	}
	ctx := a5ProofCtx(t, fx)
	check := func(t *testing.T, l, a, path, status, oldMode, newMode string) {
		t.Helper()
		_, _, _, ref := a3Touch(ctx, "m", l, a, [][2]string{{a, l}}, []string{path}, nil)
		want := a + " changes " + a3Quote(path) + " with status " + status + " and modes " + oldMode + " -> " + newMode
		if ref == nil || ref.token != a3TokUnsupportedFootprintChange || ref.detail != want {
			t.Fatalf("got %+v, want unsupported-footprint-change %q", ref, want)
		}
	}
	t.Run("A5-T54/add", func(t *testing.T) {
		l := head()
		set("100644", blob("new\n"), "raw/add.txt")
		check(t, l, commit("add F path"), "raw/add.txt", "A", "000000", "100644")
	})
	t.Run("A5-T54/type-change", func(t *testing.T) {
		set("100644", blob("file\n"), "raw/type.txt")
		l := commit("seed regular file")
		set("120000", blob("target"), "raw/type.txt")
		check(t, l, commit("file becomes symlink"), "raw/type.txt", "T", "100644", "120000")
	})
	t.Run("A5-T54/symlink-target", func(t *testing.T) {
		set("120000", blob("target-one"), "raw/link")
		l := commit("seed symlink")
		set("120000", blob("target-two"), "raw/link")
		check(t, l, commit("retarget symlink"), "raw/link", "M", "120000", "120000")
	})
	t.Run("A5-T54/gitlink", func(t *testing.T) {
		set("160000", fx.pLanding, "raw/sub")
		l := commit("seed gitlink")
		set("160000", head(), "raw/sub")
		check(t, l, commit("move gitlink"), "raw/sub", "M", "160000", "160000")
	})
	// D49: records are classified within one commit in bytewise path
	// order, so diff.orderFile cannot change which record a refusal
	// names; commit order and the exact query argv are unchanged.
	t.Run("A5-T54/difforder-bytewise", func(t *testing.T) {
		set("100644", blob("a\n"), "raw/order/a.txt")
		set("100644", blob("b\n"), "raw/order/b.txt")
		l := commit("seed order pair")
		set("100755", blob("a\n"), "raw/order/a.txt")
		set("120000", blob("target"), "raw/order/b.txt")
		a := commit("change both")
		paths := []string{"raw/order/a.txt", "raw/order/b.txt"}
		raw := gitutil.DiffTreeTouches(fx.root, [][2]string{{a, l}}, paths)
		f := strings.Split(raw.Stdout, "\x00")
		if len(f) != 6 || f[2] != "raw/order/a.txt" || f[4] != "raw/order/b.txt" {
			t.Fatalf("fixture: unexpected raw output %q", raw.Stdout)
		}
		// Present b before a, as a diff.orderFile/-O ordering would.
		reordered := strings.Join([]string{f[0], f[3], f[4], f[1], f[2], ""}, "\x00")
		var gotArgv []string
		prev := a3DiffTreeTouches
		a3DiffTreeTouches = func(dir string, r [][2]string, fp []string) gitutil.EvidenceGitResult {
			gotArgv = gitutil.DiffTreeTouchArgs(fp)
			res := prev(dir, r, fp)
			res.Stdout = reordered
			return res
		}
		defer func() { a3DiffTreeTouches = prev }()
		wantArgv := []string{"-c", gitutil.PrecomposeOffConfig, "diff-tree", "--stdin", "-r", "--raw", "-z",
			"--no-renames", "--no-abbrev", "--ignore-submodules=none", "--", "raw/order/a.txt", "raw/order/b.txt"}
		want := a + " changes " + a3Quote("raw/order/a.txt") + " with status M and modes 100644 -> 100755"
		_, _, _, ref := a3Touch(ctx, "m", l, a, [][2]string{{a, l}}, paths, nil)
		if ref == nil || ref.token != a3TokUnsupportedFootprintChange || ref.detail != want {
			t.Fatalf("got %+v, want the bytewise-first record %q", ref, want)
		}
		if strings.Join(gotArgv, "\x00") != strings.Join(wantArgv, "\x00") {
			t.Fatalf("touch argv changed: %q", gotArgv)
		}
		a3TestMutation = "raw-record-order"
		defer func() { a3TestMutation = "" }()
		if _, _, _, mref := a3Touch(ctx, "m", l, a, [][2]string{{a, l}}, paths, nil); mref != nil && mref.detail == want {
			t.Fatalf("mutation raw-record-order leaves the refusal unchanged: %+v", mref)
		}
	})
	t.Run("A5-T54/regular-modify-control", func(t *testing.T) {
		set("100644", blob("one\n"), "raw/ok.txt")
		l := commit("seed regular")
		set("100644", blob("two\n"), "raw/ok.txt")
		a := commit("modify regular")
		touching, _, _, ref := a3Touch(ctx, "m", l, a, [][2]string{{a, l}}, []string{"raw/ok.txt"}, nil)
		if ref != nil || len(touching) != 1 {
			t.Fatalf("regular M refused or untouched: %v %+v", touching, ref)
		}
	})
}

// A5-T64: a raw ff byte in any dependency refuses non-ascii-path with
// deterministic C-quoted bytes (\377, escaped again in JSON, never
// U+FFFD); a backslash refuses platform-spelling; glob, quote,
// control-byte and space names keep prior (admitted) behavior; a raw
// non-ASCII child of an F path refuses before type handling.
func TestA5ClosureRowsRawBytePaths(t *testing.T) {
	kinds := []string{"patch", "recipe-op", "touch"}
	lex := func(kind, path string) *a3Refusal {
		return a3LexicalCheck([]a3PathTuple{{slug: "m", kind: kind, path: path, ops: []string{"write-file"}}})
	}
	t.Run("A5-T64/raw-ff-refuses", func(t *testing.T) {
		for _, k := range kinds {
			ref := lex(k, "src/\xff.txt")
			want := `A3 requires ASCII dependency paths: m ` + k + ` "src/\377.txt"`
			if ref == nil || ref.token != a3TokNonASCIIPath || ref.detail != want {
				t.Fatalf("%s: %+v, want %q", k, ref, want)
			}
			if strings.ContainsRune(ref.detail, '\uFFFD') || strings.Contains(ref.detail, "\xff") {
				t.Fatalf("%s: raw or replacement byte in detail %q", k, ref.detail)
			}
			blob, _ := json.Marshal(ref.detail)
			if !strings.Contains(string(blob), `\\377`) {
				t.Fatalf("%s: JSON does not escape the octal quote: %s", k, blob)
			}
		}
	})
	t.Run("A5-T64/backslash-platform-spelling", func(t *testing.T) {
		for _, k := range kinds {
			ref := lex(k, `src/a\b`)
			if ref == nil || ref.token != a3TokPathAliasHazard || !strings.Contains(ref.detail, "platform-spelling: m "+k) {
				t.Fatalf("%s: %+v, want path-alias-hazard platform-spelling", k, ref)
			}
		}
	})
	t.Run("A5-T64/canonical-controls-admitted", func(t *testing.T) {
		for _, p := range []string{"src/a*b", "src/a?b", "src/a[b", "src/a]b", "src/a\tb", "src/a\"b", "src/a b", "src/a\x01b"} {
			for _, k := range kinds {
				if ref := lex(k, p); ref != nil {
					t.Fatalf("%q %s: %+v, want admitted", p, k, ref)
				}
			}
		}
	})
	t.Run("A5-T64/raw-child-of-F-before-type-handling", func(t *testing.T) {
		fx := newA5Fixture(t)
		head := func() string { return strings.TrimSpace(mustGit(t, fx.root, "rev-parse", "HEAD")) }
		b := strings.TrimSpace(mustGitStdin(t, fx.root, "x\n", "hash-object", "-w", "--stdin"))
		mustGit(t, fx.root, "update-index", "--add", "--cacheinfo", "100644,"+b+",raw/dir")
		mustGit(t, fx.root, "commit", "-q", "-m", "seed F file")
		l := head()
		mustGit(t, fx.root, "update-index", "--force-remove", "raw/dir")
		// The raw child goes over stdin, never argv: a re-encoding argv
		// (Windows) would store U+FFFD instead of byte 0xff (D49).
		mustGitStdin(t, fx.root, "100644 "+b+"\traw/dir/\xff\x00", "update-index", "-z", "--index-info")
		mustGit(t, fx.root, "commit", "-q", "-m", "F becomes a directory with a raw child")
		a := head()
		ctx := a5ProofCtx(t, fx)
		_, _, _, ref := a3Touch(ctx, "m", l, a, [][2]string{{a, l}}, []string{"raw/dir"}, nil)
		want := `A3 requires ASCII dependency paths: m touch "raw/dir/\377" at ` + a
		if ref == nil || ref.token != a3TokNonASCIIPath || ref.detail != want {
			t.Fatalf("got %+v, want non-ascii-path %q", ref, want)
		}
	})
}

// A5-T55 (public arm), A5-T62 and A5-T69 (admission arms): D46/D48
// lexical admission refuses an NFD footprint path non-ascii-path and
// pathspec-magic spellings non-canonical-path before any walk, query or
// D18 use; ASCII and plain controls admit. The helper-level NFD walk is
// in gitutil (TestA5ClosureGitutil_A5T55_HelperNFDTouch).
func TestA5ClosureRowsUnicodeAdmission(t *testing.T) {
	lex := func(kind, path string) *a3Refusal {
		return a3LexicalCheck([]a3PathTuple{{slug: "m", kind: kind, path: path, ops: []string{"write-file"}}})
	}
	nfd := "d/cafe\u0301.txt"
	t.Run("A5-T55/public-nfd-refuses", func(t *testing.T) {
		for _, k := range []string{"patch", "recipe-op", "touch"} {
			ref := lex(k, nfd)
			want := `A3 requires ASCII dependency paths: m ` + k + ` "d/cafe\314\201.txt"`
			if ref == nil || ref.token != a3TokNonASCIIPath || ref.detail != want {
				t.Fatalf("%s: %+v, want %q", k, ref, want)
			}
		}
	})
	t.Run("A5-T62/non-ascii-identity-refuses", func(t *testing.T) {
		for _, p := range []string{"cfg/caf\u00e9", nfd, "t/\u00e9-outside-F"} {
			if ref := lex("patch", p); ref == nil || ref.token != a3TokNonASCIIPath {
				t.Fatalf("%q admitted: %+v", p, ref)
			}
		}
		if ref := lex("patch", "cfg/cafe.txt"); ref != nil {
			t.Fatalf("ASCII control refused: %+v", ref)
		}
	})
	t.Run("A5-T69/pathspec-magic-refuses", func(t *testing.T) {
		for _, p := range []string{":cfg", ":(literal)f"} {
			for _, k := range []string{"patch", "recipe-op"} {
				if ref := lex(k, p); ref == nil || ref.token != a3TokNonCanonicalPath {
					t.Fatalf("%s %q: %+v, want non-canonical-path", k, p, ref)
				}
			}
		}
		if ref := lex("patch", "cfg"); ref != nil {
			t.Fatalf("plain cfg control refused: %+v", ref)
		}
	})
}
