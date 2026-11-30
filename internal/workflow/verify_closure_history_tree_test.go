package workflow

// A5 tree-check and physical-interpretation rows (ADR-013 Amendment 5
// D48, AE2, AE3, AE8): built with `git mktree -z`, never checked out.

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/tesseracode/tesserapatch/internal/gitutil"
	"github.com/tesseracode/tesserapatch/internal/store"
)

type a5Tree struct {
	t   *testing.T
	dir string
}

func newA5Tree(t *testing.T) *a5Tree {
	t.Helper()
	dir := t.TempDir()
	mustGit(t, dir, "init", "-q")
	return &a5Tree{t: t, dir: dir}
}

func (r *a5Tree) git(stdin string, args ...string) string {
	r.t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = r.dir
	cmd.Stdin = strings.NewReader(stdin)
	out, err := cmd.Output()
	if err != nil {
		r.t.Fatalf("git %v: %v", args, err)
	}
	return strings.TrimSpace(string(out))
}

func (r *a5Tree) blob(content string) string { return r.git(content, "hash-object", "-w", "--stdin") }

// mk builds a tree; each entry is "mode name oid" with an oid or a
// literal "blob:<content>".
func (r *a5Tree) mk(entries ...[3]string) string {
	r.t.Helper()
	var b strings.Builder
	for _, e := range entries {
		mode, name, oid := e[0], e[1], e[2]
		if strings.HasPrefix(oid, "blob:") {
			oid = r.blob(strings.TrimPrefix(oid, "blob:"))
		}
		typ := "blob"
		switch mode {
		case "040000":
			typ = "tree"
		case "160000":
			typ = "commit"
		}
		b.WriteString(mode + " " + typ + " " + oid + "\t" + name + "\x00")
	}
	return r.git(b.String(), "mktree", "-z", "--missing")
}

func (r *a5Tree) ctx() *verifyRunContext {
	return &verifyRunContext{root: r.dir, a3: &a3RunState{listings: map[string][]gitutil.TreeEntry{}}}
}

func a5WantRef(t *testing.T, ref *a3Refusal, tok, detail string) {
	t.Helper()
	if ref == nil || ref.token != tok || ref.detail != detail {
		t.Fatalf("got %+v\nwant %s %q", ref, tok, detail)
	}
}

func a5WantAdmit(t *testing.T, ref *a3Refusal) {
	t.Helper()
	if ref != nil {
		t.Fatalf("refused: %+v", ref)
	}
}

func TestA5ClosureRowsTree(t *testing.T) { a5GroupTree(t, a5RunAll(t)) }

func a5GroupTree(t *testing.T, a5Sub a5Runner) {
	r := newA5Tree(t)
	srcTree := r.mk([3]string{"100644", "new.go", "blob:old\n"})
	root := r.mk([3]string{"040000", "src", srcTree})
	rec := func(slug, p string, ops ...string) a3PathTuple {
		return a3PathTuple{slug: slug, kind: "recipe-op", path: p, ops: ops}
	}
	alias := func(sub string, tp a3PathTuple, role, tree, entry string) string {
		return "A3 requires alias-free dependency paths: " + sub + ": " + a3LexDetail(tp) + " in " + role + " " + tree + "; conflicts with entry " + a3Quote(entry)
	}

	a5Sub("A5-T78/member-alias", func(t *testing.T) {
		for _, c := range []struct {
			tp    a3PathTuple
			entry string
		}{
			{rec("m", "src/New.go", "write-file"), "new.go"},
			{rec("m", "SRC/new.go", "write-file"), "src"},
			{a3PathTuple{slug: "m", kind: "patch", path: "src/New.go"}, "new.go"},
		} {
			ref := r.ctx().a3TreeCheck("shadow-base", root, []a3PathTuple{c.tp}, map[string]a3TreeExpect{})
			a5WantRef(t, ref, a3TokPathAliasHazard, alias("case-fold-sibling", c.tp, "shadow-base", root, c.entry))
		}
		// Sole member-anchor variant: H clean, only M's anchor holds the alias.
		clean := r.mk([3]string{"040000", "src", r.mk([3]string{"100644", "new.go", "blob:x\n"})})
		anchor := r.mk([3]string{"040000", "src", r.mk([3]string{"100644", "New.go", "blob:y\n"}, [3]string{"100644", "new.go", "blob:x\n"})})
		tp := rec("m", "src/new.go", "write-file")
		a5WantAdmit(t, r.ctx().a3TreeCheck("shadow-base", clean, []a3PathTuple{tp}, map[string]a3TreeExpect{}))
		a5WantRef(t, r.ctx().a3TreeCheck("member-anchor:m", anchor, []a3PathTuple{tp}, map[string]a3TreeExpect{}),
			a3TokPathAliasHazard, alias("case-fold-sibling", tp, "member-anchor:m", anchor, "New.go"))
	})
	a5Sub("A5-T78/helper-prefix-forms", func(t *testing.T) {
		helper := r.mk(
			[3]string{"100644", "stream.go", "blob:s\n"},
			[3]string{"100644", "stream.go:payload", "blob:p\n"},
			[3]string{"040000", "dir", r.mk([3]string{"100644", "f", "blob:f\n"})},
			[3]string{"100644", `dir\child`, "blob:c\n"},
		)
		for _, c := range []struct{ dep, entry string }{{"stream.go", "stream.go:payload"}, {"dir/f", `dir\child`}} {
			tp := rec("m", c.dep, "replace-in-file")
			a5WantRef(t, r.ctx().a3TreeCheck("shadow-base", helper, []a3PathTuple{tp}, map[string]a3TreeExpect{}),
				a3TokPathAliasHazard, alias("case-fold-sibling", tp, "shadow-base", helper, c.entry))
		}
	})
	a5Sub("A5-T81/exact-spelling-admitted", func(t *testing.T) {
		exp := map[string]a3TreeExpect{}
		a5WantAdmit(t, r.ctx().a3TreeCheck("shadow-base", root, []a3PathTuple{rec("m", "src/new.go", "write-file")}, exp))
		if exp["src"].class != "dir" || exp["src/new.go"].class != "file" {
			t.Fatalf("expectations %v", exp)
		}
		ph := &a3PhaseRecord{name: "W1", complete: true, obs: map[string]string{"src": "dir", "src/new.go": "file"}}
		a5WantAdmit(t, a3Interpret(ph, exp, []a3PathTuple{rec("m", "src/new.go", "write-file")}, "shadow-base"))
	})
	a5Sub("A5-T82/truly-absent-admitted", func(t *testing.T) {
		tp := rec("m", "src/fresh.go", "write-file")
		exp := map[string]a3TreeExpect{}
		a5WantAdmit(t, r.ctx().a3TreeCheck("shadow-base", root, []a3PathTuple{tp}, exp))
		if exp["src/fresh.go"].class != "absent" {
			t.Fatalf("expectations %v", exp)
		}
		for _, w := range []string{"W1", "W2", "W3"} {
			ph := &a3PhaseRecord{name: w, complete: true, obs: map[string]string{"src": "dir", "src/fresh.go": "absent"}}
			a5WantAdmit(t, a3Interpret(ph, exp, []a3PathTuple{tp}, "closure-baseline"))
		}
	})
	a5Sub("A5-T84/non-ascii-siblings", func(t *testing.T) {
		for _, c := range []struct{ dep, entry, sub string }{
			{"file.go", "\uFB01le.go", "unicode-sibling"},
			{"new.go", "ne\u200Cw.go", "unicode-sibling"},
			{"new.go", "ne\u200Cw.go.\u200B", "unicode-sibling"},
			{"readme.md", "日本.md", "unicode-sibling"},
			{"new.go", "new.go.\u200B", "case-fold-sibling"},
			{"new.go", "new.go\u200B.", "case-fold-sibling"},
			{"readme.md", "café.md", ""},
		} {
			tree := r.mk([3]string{"100644", c.dep, "blob:d\n"}, [3]string{"100644", c.entry, "blob:e\n"})
			tp := rec("m", c.dep, "replace-in-file")
			ref := r.ctx().a3TreeCheck("closure-baseline", tree, []a3PathTuple{tp}, map[string]a3TreeExpect{})
			if c.sub == "" {
				a5WantAdmit(t, ref)
				continue
			}
			a5WantRef(t, ref, a3TokPathAliasHazard, alias(c.sub, tp, "closure-baseline", tree, c.entry))
		}
	})
	a5Sub("A5-T86/component-types", func(t *testing.T) {
		gl := strings.Repeat("ab", 20)
		tree := r.mk(
			[3]string{"100644", "plain.txt", "blob:p\n"},
			[3]string{"120000", "link", "blob:target"},
			[3]string{"160000", "gitsub", gl},
			[3]string{"040000", "dir", r.mk([3]string{"100644", "f", "blob:f\n"})},
		)
		nd := func(tp a3PathTuple, comp, tail string) string {
			return "A3 requires alias-free dependency paths: non-directory-component: " + a3LexDetail(tp) + " in shadow-base " + tree + "; component " + a3Quote(comp) + tail
		}
		cases := []struct {
			tp         a3PathTuple
			comp, tail string
		}{
			{rec("m", "plain.txt/x", "write-file"), "plain.txt", " has mode 100644"},
			{rec("m", "link", "replace-in-file"), "link", " has mode 120000"},
			{rec("m", "gitsub", "write-file"), "gitsub", " has mode 160000"},
			{rec("m", "link/x", "write-file"), "link", " has mode 120000"},
			{rec("m", "gitsub/x", "write-file"), "gitsub", " has mode 160000"},
			{rec("m", "dir", "append-file"), "dir", " does not fit append-file"},
			{rec("m", "dir", "replace-in-file"), "dir", " does not fit replace-in-file"},
			{rec("m", "dir", "write-file"), "dir", " does not fit write-file"},
			{rec("m", "plain.txt", "ensure-directory"), "plain.txt", " does not fit ensure-directory"},
			{a3PathTuple{slug: "m", kind: "footprint", path: "link"}, "link", " has mode 120000"},
			{a3PathTuple{slug: "m", kind: "footprint", path: "dir"}, "dir", " does not fit footprint"},
			// Shared path: both requirements retained, first failing type in AE8 order.
			{rec("m", "dir", "ensure-directory", "write-file"), "dir", " does not fit write-file"},
			{rec("m", "dir", "write-file", "ensure-directory"), "dir", " does not fit write-file"},
			{rec("m", "plain.txt", "write-file", "ensure-directory"), "plain.txt", " does not fit ensure-directory"},
		}
		for _, c := range cases {
			ref := r.ctx().a3TreeCheck("shadow-base", tree, []a3PathTuple{c.tp}, map[string]a3TreeExpect{})
			a5WantRef(t, ref, a3TokPathAliasHazard, nd(c.tp, c.comp, c.tail))
		}
		a5WantAdmit(t, r.ctx().a3TreeCheck("shadow-base", tree, []a3PathTuple{rec("m", "dir", "ensure-directory")}, map[string]a3TreeExpect{}))
	})
	a5Sub("A5-T90/listing-reads", func(t *testing.T) {
		shared := r.mk([3]string{"100644", "a.go", "blob:a\n"})
		other := r.mk([3]string{"100644", "z.go", "blob:z\n"})
		root1 := r.mk([3]string{"040000", "src", shared}, [3]string{"040000", "other", other})
		root2 := r.mk([3]string{"040000", "src", shared}, [3]string{"100644", "top", "blob:t\n"})
		var reads []string
		orig := a3LsTreeHook
		t.Cleanup(func() { a3LsTreeHook = orig })
		a3LsTreeHook = func(dir, oid string) ([]gitutil.TreeEntry, gitutil.EvidenceGitResult, error) {
			reads = append(reads, strings.Join(gitutil.LsTreeArgs(oid), " "))
			return orig(dir, oid)
		}
		ctx := r.ctx()
		tp := []a3PathTuple{rec("m", "src/a.go", "replace-in-file")}
		a5WantAdmit(t, ctx.a3TreeCheck("shadow-base", root1, tp, map[string]a3TreeExpect{}))
		a5WantAdmit(t, ctx.a3TreeCheck("closure-baseline", root2, tp, map[string]a3TreeExpect{}))
		want := []string{"ls-tree -z " + root1, "ls-tree -z " + shared, "ls-tree -z " + root2}
		if strings.Join(reads, "|") != strings.Join(want, "|") {
			t.Fatalf("reads %q, want %q", reads, want)
		}
		for _, rd := range reads {
			if strings.Contains(rd, " -r") || strings.Contains(rd, other) || strings.Count(rd, " ") != 2 {
				t.Fatalf("forbidden read %q", rd)
			}
		}
		missing := strings.Repeat("0", 39) + "1"
		ref := r.ctx().a3TreeCheck("shadow-base", missing, tp, map[string]a3TreeExpect{})
		if ref == nil || ref.token != a3TokObjectMissing || !strings.Contains(ref.detail, "(ls-tree)") {
			t.Fatalf("missing tree: %+v", ref)
		}
		a3LsTreeHook = func(string, string) ([]gitutil.TreeEntry, gitutil.EvidenceGitResult, error) {
			return nil, gitutil.EvidenceGitResult{Ran: true, ExitCode: 129}, errors.New("x")
		}
		ref = r.ctx().a3TreeCheck("shadow-base", root1, tp, map[string]a3TreeExpect{})
		if ref == nil || ref.token != a3TokQueryFailed || ref.detail != "ls-tree exited 129 for "+root1+" in shadow-base" {
			t.Fatalf("exit: %+v", ref)
		}
		a3LsTreeHook = func(string, string) ([]gitutil.TreeEntry, gitutil.EvidenceGitResult, error) {
			return nil, gitutil.EvidenceGitResult{Ran: true, ExitCode: 0}, errors.New("malformed")
		}
		ref = r.ctx().a3TreeCheck("shadow-base", root1, tp, map[string]a3TreeExpect{})
		if ref == nil || ref.token != a3TokQueryFailed || !strings.Contains(ref.detail, "ls-tree output") {
			t.Fatalf("parse: %+v", ref)
		}
		if _, err := gitutil.ParseLsTree("100644 blob abc\x00"); err == nil {
			t.Fatal("malformed record parsed")
		}
	})
}

type a5FakeInfo struct{ mode fs.FileMode }

func (f a5FakeInfo) Name() string       { return "x" }
func (f a5FakeInfo) Size() int64        { return 0 }
func (f a5FakeInfo) Mode() fs.FileMode  { return f.mode }
func (f a5FakeInfo) ModTime() time.Time { return time.Time{} }
func (f a5FakeInfo) IsDir() bool        { return f.mode.IsDir() }
func (f a5FakeInfo) Sys() any           { return nil }

func TestA5ClosureRowsWitness(t *testing.T) { a5GroupWitness(t, a5RunAll(t)) }

func a5GroupWitness(t *testing.T, a5Sub a5Runner) {
	a5Sub("A5-T87/injected-lstat", func(t *testing.T) {
		perr := func(e error) error { return &fs.PathError{Op: "lstat", Path: "/secret/abs/path", Err: e} }
		classes := []struct {
			fi    fs.FileInfo
			err   error
			class string
		}{
			{a5FakeInfo{0o644}, nil, "file"},
			{a5FakeInfo{fs.ModeDir | 0o755}, nil, "dir"},
			{nil, perr(fs.ErrNotExist), "absent"},
			{nil, perr(syscall.ENOENT), "absent"},
			{nil, perr(syscall.EACCES), "inconclusive"},
			{nil, perr(a5ErrNotADirectory()), "inconclusive"},
			{nil, perr(errors.New("other")), "inconclusive"},
		}
		for _, c := range classes {
			if got := a3DepClass(c.fi, c.err, false, true); got != c.class {
				t.Fatalf("a3DepClass(%v, %v) = %s, want %s", c.fi, c.err, got, c.class)
			}
		}
		tp := a3PathTuple{slug: "m", kind: "recipe-op", path: "src/fresh.go", ops: []string{"write-file"}}
		exp := map[string]a3TreeExpect{"src": {class: "dir"}, "src/fresh.go": {class: "absent"}}
		for _, w := range []struct{ phase, role string }{{"W1", "shadow-base"}, {"W2", "closure-baseline"}} {
			base := "A3 requires physical evidence for dependency paths: %s: m recipe-op \"src/fresh.go\" in " + w.role + "@" + w.phase + "; prefix \"src/fresh.go\"; found "
			for got, sub := range map[string]string{"file": "execution-present", "dir": "execution-present", "inconclusive": "execution-inconclusive"} {
				ph := &a3PhaseRecord{name: w.phase, complete: true, obs: map[string]string{"src": "dir", "src/fresh.go": got}}
				ref := a3Interpret(ph, exp, []a3PathTuple{tp}, w.role)
				a5WantRef(t, ref, a3TokPathAliasHazard, strings.Replace(base, "%s", sub, 1)+got)
				if strings.Contains(ref.detail, "/secret") || strings.Contains(ref.detail, "permission") {
					t.Fatalf("OS text leaked: %s", ref.detail)
				}
			}
			ph := &a3PhaseRecord{name: w.phase, complete: true, obs: map[string]string{"src": "dir", "src/fresh.go": "absent"}}
			a5WantAdmit(t, a3Interpret(ph, exp, []a3PathTuple{tp}, w.role))
		}
		// ensure-directory-only member: the replayed empty directory is
		// present at W2 where the closure baseline is absent (disclosed
		// over-refusal).
		ed := a3PathTuple{slug: "m", kind: "recipe-op", path: "newdir", ops: []string{"ensure-directory"}}
		ph := &a3PhaseRecord{name: "W2", complete: true, obs: map[string]string{"newdir": "dir"}}
		ref := a3Interpret(ph, map[string]a3TreeExpect{"newdir": {class: "absent"}}, []a3PathTuple{ed}, "closure-baseline")
		if ref == nil || !strings.Contains(ref.detail, "execution-present: m recipe-op \"newdir\" in closure-baseline@W2") {
			t.Fatalf("empty directory: %+v", ref)
		}
	})
	a5Sub("A5-T87/real-root-observer", func(t *testing.T) {
		dir := t.TempDir()
		if err := os.MkdirAll(dir+string(os.PathSeparator)+"src", 0o755); err != nil {
			t.Fatal(err)
		}
		mustWriteFile(t, dir+string(os.PathSeparator)+"src"+string(os.PathSeparator)+"here.go", "x")
		r, err := os.OpenRoot(dir)
		if err != nil {
			t.Fatal(err)
		}
		defer r.Close()
		for p, want := range map[string]string{"src": "dir", "src/here.go": "file", "src/gone.go": "absent"} {
			fi, err := r.Lstat(strings.ReplaceAll(p, "/", string(os.PathSeparator)))
			if got := a3DepClass(fi, err, false, true); got != want {
				t.Fatalf("%s: %s, want %s", p, got, want)
			}
		}
	})
}

// a5LandOps is overlapFixture.landFiles with extra recipe operations
// recorded before the landing commit (the recipe the trailer binds).
func (fx *a5Fixture) a5LandOps(slug string, extra []RecipeOperation, pathBodies ...string) string {
	return fx.a5LandWith(slug, extra, true, pathBodies...)
}

// a5LandWith lands like a5LandOps; withRecipe false records no recipe.
func (fx *a5Fixture) a5LandWith(slug string, extra []RecipeOperation, withRecipe bool, pathBodies ...string) string {
	f := fx.overlapFixture
	f.t.Helper()
	var paths []string
	var ops []RecipeOperation
	for i := 0; i+1 < len(pathBodies); i += 2 {
		mustWriteFile(f.t, filepath.Join(f.root, pathBodies[i]), pathBodies[i+1])
		paths = append(paths, pathBodies[i])
		ops = append(ops, RecipeOperation{Type: "write-file", Path: pathBodies[i], Content: pathBodies[i+1]})
	}
	ops = append(ops, extra...)
	patch, err := gitutil.CapturePatchScoped(f.root, paths)
	if err != nil {
		f.t.Fatal(err)
	}
	if err := f.s.WriteArtifact(slug, "post-apply.patch", patch); err != nil {
		f.t.Fatal(err)
	}
	if withRecipe {
		if err := f.s.WriteArtifact(slug, "apply-recipe.json", mustJSON(f.t, ApplyRecipe{Feature: slug, Operations: ops})); err != nil {
			f.t.Fatal(err)
		}
	}
	head := gitHeadOf(f.t, f.root)
	st, err := f.s.LoadFeatureStatus(slug)
	if err != nil {
		f.t.Fatal(err)
	}
	st.Apply.BaseCommit = head
	st.Apply.HasPatch = true
	if err := f.s.SaveFeatureStatus(st); err != nil {
		f.t.Fatal(err)
	}
	if _, err := AppendPatchGenerationForFeature(f.s, slug, PatchGenerationInput{
		Kind: store.PatchGenerationKindRecord, Patch: patch, AuditPatch: "artifacts/post-apply.patch",
		BaseCommit: head, Reason: "a5 fixture",
		Upper:   store.GenerationUpper{Kind: "working-tree", Ref: "working-tree"},
		Capture: store.GenerationCapture{Mode: "working-tree-all", Pathspecs: []string{}, ClaimIDs: []string{}},
	}); err != nil {
		f.t.Fatal(err)
	}
	block := trailerBlockFor(f.t, f.s, f.root, slug)
	mustGit(f.t, f.root, "add", "-A")
	mustGit(f.t, f.root, "commit", "-q", "-m", "feat: land "+slug, "-m", block)
	return gitHeadOf(f.t, f.root)
}

// TestA5ClosureRowsAliasPublic drives D48's alias admission through the
// public verify path on the T1 shape (M = provider explained by I).
func TestA5ClosureRowsAliasPublic(t *testing.T) { a5GroupAliasPublic(t, a5RunAll(t)) }

func a5GroupAliasPublic(t *testing.T, a5Sub a5Runner) {
	const readme = "product/readme.txt"
	setup := func(t *testing.T) *a5Fixture {
		fx := newA5Fixture(t)
		fx.edit(readme, "readme\n")
		fx.upgrade()
		fx.feature("client", "provider")
		return fx
	}
	v7 := func(t *testing.T, r *VerifyReport) string { return checkByID(t, r, CheckRecipeReplayClean).Remediation }
	a5Sub("A5-T79/target-alias-dependency-collision", func(t *testing.T) {
		fx := setup(t)
		fx.fLanding = fx.a5LandOps("client", []RecipeOperation{{PreimageHash: a5Empty(), Type: "write-file", Path: "product/Client.txt", Content: "alias\n"}}, a5Client, a5Body("CLIENT"))
		r := fx.verify("client")
		a5RequireRefused(t, r, "provider", a3TokPathAliasHazard)
		want := `A3 requires alias-free dependency paths: dependency-collision: client patch "product/client.txt" in lexical; conflicts with client recipe-op "product/Client.txt"`
		if !strings.Contains(v7(t, r), want) {
			t.Fatalf("V7 lacks %q:\n%s", want, v7(t, r))
		}
	})
	a5Sub("A5-T79/target-alias-case-fold-sibling", func(t *testing.T) {
		fx := setup(t)
		fx.fLanding = fx.a5LandOps("client", []RecipeOperation{{PreimageHash: a5Empty(), Type: "write-file", Path: "product/README.txt", Content: "alias\n"}}, a5Client, a5Body("CLIENT"))
		r := fx.verify("client")
		a5RequireRefused(t, r, "provider", a3TokPathAliasHazard)
		want := `A3 requires alias-free dependency paths: case-fold-sibling: client recipe-op "product/README.txt" in shadow-base `
		if !strings.Contains(v7(t, r), want) || !strings.Contains(v7(t, r), `; conflicts with entry "readme.txt"`) {
			t.Fatalf("V7 lacks %q:\n%s", want, v7(t, r))
		}
	})
	a5Sub("A5-T78/member-alias-public", func(t *testing.T) {
		fx := newA5Fixture(t)
		fx.edit(readme, "readme\n")
		// Re-land provider with an alias op so M's recipe carries it.
		fx.pLanding = fx.a5LandOps("provider", []RecipeOperation{{PreimageHash: a5Empty(), Type: "write-file", Path: "product/README.txt", Content: "alias\n"}}, a5Provider, a5Body("PROVIDER2"))
		fx.upgrade()
		fx.client()
		r := fx.verify("client")
		if r.ExitCode == 0 || len(r.ClosureExplanations) != 0 {
			t.Fatalf("member alias passed: exit=%d %+v", r.ExitCode, r.ClosureExplanations)
		}
		a5RequireRefused(t, r, "provider", a3TokPathAliasHazard)
		if !strings.Contains(v7(t, r), `case-fold-sibling: provider recipe-op "product/README.txt" in shadow-base `) {
			t.Fatalf("V7:\n%s", v7(t, r))
		}
	})
	a5Sub("A5-T82/truly-absent-public", func(t *testing.T) {
		fx := setup(t)
		fx.fLanding = fx.a5LandOps("client", []RecipeOperation{{PreimageHash: a5Empty(), Type: "write-file", Path: "product/fresh.txt", Content: "fresh\n"}}, a5Client, a5Body("CLIENT"))
		r := fx.verify("client")
		a5RequireExplained(t, r, "provider", 2, "upgrade@"+fx.iLanding)
	})
	a5Sub("A5-T81/exact-spelling-public", func(t *testing.T) {
		fx := setup(t)
		fx.fLanding = fx.a5LandOps("client", []RecipeOperation{{PreimageHash: a5Empty(), Type: "write-file", Path: readme, Content: "different\n"}}, a5Client, a5Body("CLIENT"))
		r := fx.verify("client")
		if strings.Contains(v7(t, r), a3TokPathAliasHazard) {
			t.Fatalf("exact spelling refused by the alias step:\n%s", v7(t, r))
		}
		v10 := checkByID(t, r, CheckWriteFilePreimageFresh)
		if r.ExitCode == 0 || v10.Passed || !strings.Contains(v10.Remediation+v10.Reason, "new-file collision") {
			blob, _ := json.MarshalIndent(r, "", "  ")
			t.Fatalf("unequal-content new-file collision not reported by V10:\n%s", blob)
		}
	})
	a5Sub("A5-T81/exact-spelling-equal-content", func(t *testing.T) {
		fx := setup(t)
		fx.fLanding = fx.a5LandOps("client", []RecipeOperation{{PreimageHash: a5Empty(), Type: "write-file", Path: readme, Content: "readme\n"}}, a5Client, a5Body("CLIENT"))
		r := fx.verify("client")
		a5RequireExplained(t, r, "provider", 2, "upgrade@"+fx.iLanding)
		if !checkByID(t, r, CheckWriteFilePreimageFresh).Passed {
			t.Fatal("equal-content idempotent control failed V10")
		}
	})
}

func a5Empty() *string { e := ""; return &e }

func TestA5ClosureRowsSiblingForms(t *testing.T) { a5GroupSiblingForms(t, a5RunAll(t)) }

func a5GroupSiblingForms(t *testing.T, a5Sub a5Runner) {
	r := newA5Tree(t)
	rec := func(p string) a3PathTuple {
		return a3PathTuple{slug: "m", kind: "recipe-op", path: p, ops: []string{"replace-in-file"}}
	}
	check := func(t *testing.T, role, dep, entry string) *a3Refusal {
		tree := r.mk([3]string{"100644", dep, "blob:d\n"}, [3]string{"100644", entry, "blob:e\n"})
		return r.ctx().a3TreeCheck(role, tree, []a3PathTuple{rec(dep)}, map[string]a3TreeExpect{})
	}
	a5Sub("A5-T112/composed-forms", func(t *testing.T) {
		for _, c := range []struct{ dep, entry, sub string }{
			{"key", "\u212Aey:notes", "unicode-sibling"},
			{"key", "\u212Aey\\child", "unicode-sibling"},
			{"key", "Key:notes", "case-fold-sibling"},
			{"key", "KEY\u00A0x", "case-fold-sibling"},
			{"key", "key\uFF1Anotes", "case-fold-sibling"},
			{"readme", "readme\u2013old.md", "case-fold-sibling"},
			{"key", "keyring", ""},
			{"key", "key-notes.md", ""},
			{"readme.md", "café.md", ""},
		} {
			ref := check(t, "shadow-base", c.dep, c.entry)
			if c.sub == "" {
				a5WantAdmit(t, ref)
				continue
			}
			if ref == nil || !strings.Contains(ref.detail, c.sub+": m recipe-op "+a3Quote(c.dep)) || !strings.HasSuffix(ref.detail, "; conflicts with entry "+a3Quote(c.entry)) {
				t.Fatalf("%q beside %q: %+v, want %s", c.entry, c.dep, ref, c.sub)
			}
		}
		a5WantAdmit(t, check(t, "member-anchor:m", "key", "日本.txt"))
	})
	a5Sub("A5-T113/precedence", func(t *testing.T) {
		le := func(names ...string) []gitutil.TreeEntry {
			var out []gitutil.TreeEntry
			for _, n := range names {
				out = append(out, gitutil.TreeEntry{Mode: "100644", Type: "blob", Name: n})
			}
			return out
		}
		for _, c := range []struct{ a, b, hit string }{
			{"FO\u200BO", "Foo", "Foo"},
			{"FOO\u200B", "Foo", "FOO\u200B"},
		} {
			for _, l := range [][]gitutil.TreeEntry{le("foo", c.a, c.b), le(c.b, "foo", c.a)} {
				sub, hit := a3SiblingCheck("foo", l)
				if sub != "case-fold-sibling" || hit != c.hit {
					t.Fatalf("%v: %s %q, want case-fold-sibling %q", l, sub, hit, c.hit)
				}
			}
		}
	})
	a5Sub("A5-T93/glob-controls", func(t *testing.T) {
		for _, p := range []string{"a*b", "a?b", "a[b]", "a]b"} {
			for _, kind := range []string{"recipe-op", "patch"} {
				tp := a3PathTuple{slug: "m", kind: kind, path: "src/" + p}
				if kind == "recipe-op" {
					tp.ops = []string{"write-file"}
				}
				if ref := a3LexicalCheck([]a3PathTuple{tp}); ref != nil {
					t.Fatalf("lexical refused %q: %+v", p, ref)
				}
				tree := r.mk([3]string{"040000", "src", r.mk([3]string{"100644", p, "blob:g\n"}, [3]string{"100644", "ab", "blob:h\n"})})
				exp := map[string]a3TreeExpect{}
				a5WantAdmit(t, r.ctx().a3TreeCheck("shadow-base", tree, []a3PathTuple{tp}, exp))
				ph := &a3PhaseRecord{name: "W1", complete: true, obs: map[string]string{"src": "dir", "src/" + p: "file"}}
				a5WantAdmit(t, a3Interpret(ph, exp, []a3PathTuple{tp}, "shadow-base"))
				ph.obs["src/"+p] = "inconclusive"
				if ref := a3Interpret(ph, exp, []a3PathTuple{tp}, "shadow-base"); ref == nil || !strings.Contains(ref.detail, "execution-inconclusive") {
					t.Fatalf("inconclusive witness admitted %q: %+v", p, ref)
				}
			}
		}
	})
}
