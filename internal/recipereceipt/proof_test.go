package recipereceipt

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"testing"
)

// TestMain makes the suite hermetic. Harnesses and test helpers export
// Git variables (selectors that OpenRepo refuses, or injected
// GIT_CONFIG_COUNT/KEY/VALUE hardening that it strips); tests that need
// one set it themselves.
func TestMain(m *testing.M) {
	if len(os.Args) > 2 && os.Args[1] == "-c" && os.Args[2] == "core.fsmonitor=false" {
		os.Exit(serveGitReply())
	}
	for _, e := range os.Environ() {
		if name, _, _ := strings.Cut(e, "="); strings.HasPrefix(strings.ToUpper(name), "GIT_") {
			_ = os.Unsetenv(name)
		}
	}
	os.Exit(m.Run())
}

func gitT(t *testing.T, dir string, args ...string) string {
	t.Helper()
	return gitIn(t, dir, nil, args...)
}

func gitIn(t *testing.T, dir string, stdin []byte, args ...string) string {
	t.Helper()
	cmd := gitCmd(dir, args...)
	if stdin != nil {
		cmd.Stdin = bytes.NewReader(stdin)
	}
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

// fixtureEnv is the parent environment without any GIT_* variable, so a
// test's own selector or trace variables never redirect fixture writes.
func fixtureEnv() []string {
	var env []string
	for _, e := range os.Environ() {
		if !strings.HasPrefix(strings.ToUpper(e), "GIT_") {
			env = append(env, e)
		}
	}
	return env
}

func gitCmd(dir string, args ...string) *exec.Cmd {
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	cmd.Env = append(fixtureEnv(),
		"GIT_CONFIG_GLOBAL="+os.DevNull, "GIT_CONFIG_NOSYSTEM=1",
		// No detached auto-maintenance racing t.TempDir teardown.
		"GIT_CONFIG_COUNT=2", "GIT_CONFIG_KEY_0=gc.auto", "GIT_CONFIG_VALUE_0=0",
		"GIT_CONFIG_KEY_1=maintenance.auto", "GIT_CONFIG_VALUE_1=false",
		"GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@example.com", "GIT_AUTHOR_DATE=2020-01-01T00:00:00Z",
		"GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@example.com", "GIT_COMMITTER_DATE=2020-01-01T00:00:00Z")
	return cmd
}

func newRepo(t *testing.T, format string) string {
	t.Helper()
	dir := t.TempDir()
	if out, err := gitCmd(dir, "init", "-q", "--object-format="+format).CombinedOutput(); err != nil {
		if format != "sha1" {
			t.Skipf("local git cannot init a %s repository: %v %s", format, err, out)
		}
		t.Fatalf("git init: %v %s", err, out)
	}
	return dir
}

func writeT(t *testing.T, dir, rel, data string, mode os.FileMode) {
	t.Helper()
	p := filepath.Join(dir, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(data), mode); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(p, mode); err != nil {
		t.Fatal(err)
	}
	if mode&0o111 != 0 {
		// Record the exec bit in the index explicitly so the fixture is
		// the same where core.fileMode is false (Windows).
		gitT(t, dir, "add", "--", rel)
		gitT(t, dir, "update-index", "--chmod=+x", "--", rel)
	}
}

func commitT(t *testing.T, dir, msg string) string {
	t.Helper()
	gitT(t, dir, "add", "-A")
	gitT(t, dir, "commit", "-q", "--allow-empty", "-m", msg)
	return gitT(t, dir, "rev-parse", "HEAD")
}

func shaHex(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:])
}

func gateOf(s string) string { return `"preimage_hash":"sha256:` + shaHex(s) + `"` }

const emptyGate = `"preimage_hash":""`

func w(path, content string, extra ...string) string {
	return op(OpWriteFile, path, content, "", "", extra...)
}

func validT(t *testing.T, ops ...string) *ValidatedRecipe {
	t.Helper()
	v, err := ValidateRecipe([]byte(recipeJSON("demo", ops...)), "demo", Prerequisites{}, nil)
	if err != nil {
		t.Fatalf("ValidateRecipe: %v", err)
	}
	return v
}

func openT(t *testing.T, dir string) *Repo {
	t.Helper()
	repo, err := OpenRepo(dir)
	if err != nil {
		t.Fatalf("OpenRepo: %v", err)
	}
	return repo
}

func baseErr(repo *Repo, v *ValidatedRecipe, base, head string) error {
	_, err := repo.ValidateBase(v, base, head)
	return err
}

// proveT runs the ordered entry points with B as the captured HEAD.
func proveT(t *testing.T, dir, base string, ops ...string) (*ProofResult, error) {
	t.Helper()
	vb, err := openT(t, dir).ValidateBase(validT(t, ops...), base, base)
	if err != nil {
		t.Fatalf("ValidateBase: %v", err)
	}
	return vb.Prove()
}

// wantExit is wantCode plus the exit class.
func wantExit(t *testing.T, err error, code Code, exit int) *Refusal {
	t.Helper()
	r := wantCode(t, err, code)
	if r.Exit != exit {
		t.Fatalf("%s: exit %d, want %d (%v)", code, r.Exit, exit, err)
	}
	return r
}

// Literal object fixtures: trees are written as raw bytes with
// hash-object --literally, so names and modes reach B exactly as given,
// with no checkout, filesystem or symlink involved (portable to Windows).
type rawEnt struct{ mode, name, oid string }

func blobT(t *testing.T, dir, content string) string {
	t.Helper()
	return gitIn(t, dir, []byte(content), "hash-object", "-w", "--stdin")
}

func rawTreeBytes(t *testing.T, ents ...rawEnt) []byte {
	t.Helper()
	var b bytes.Buffer
	for _, e := range ents {
		bin, err := hex.DecodeString(e.oid)
		if err != nil {
			t.Fatal(err)
		}
		b.WriteString(e.mode + " " + e.name + "\x00")
		b.Write(bin)
	}
	return b.Bytes()
}

func writeRawTree(t *testing.T, dir string, raw []byte) string {
	t.Helper()
	return gitIn(t, dir, raw, "hash-object", "-t", "tree", "-w", "--literally", "--stdin")
}

// treeT writes a tree with its entries in Git's canonical order.
func treeT(t *testing.T, dir string, ents ...rawEnt) string {
	t.Helper()
	key := func(e rawEnt) string {
		if e.mode == "40000" {
			return e.name + "/"
		}
		return e.name
	}
	sorted := append([]rawEnt{}, ents...)
	sort.Slice(sorted, func(i, j int) bool { return key(sorted[i]) < key(sorted[j]) })
	return writeRawTree(t, dir, rawTreeBytes(t, sorted...))
}

func commitTreeT(t *testing.T, dir, tree string) string {
	t.Helper()
	return gitT(t, dir, "commit-tree", tree, "-m", "b")
}

func fileEnt(t *testing.T, dir, name, content string) rawEnt {
	return rawEnt{"100644", name, blobT(t, dir, content)}
}

func dirEnt(t *testing.T, dir, name string, ents ...rawEnt) rawEnt {
	return rawEnt{"40000", name, treeT(t, dir, ents...)}
}

// looseObject is the loose-object path of oid.
func looseObject(dir, oid string) string {
	return filepath.Join(dir, ".git", "objects", oid[:2], oid[2:])
}

func finalMap(res *ProofResult) map[string]string {
	out := map[string]string{}
	for _, e := range res.Final {
		if e.Dir {
			out[e.Path] = "dir"
		} else {
			out[e.Path] = e.GitMode + ":" + string(e.Content)
		}
	}
	return out
}

func wantFinal(t *testing.T, res *ProofResult, want map[string]string) {
	t.Helper()
	got := finalMap(res)
	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Fatalf("final overlay\n got %v\nwant %v", got, want)
	}
}

func TestProveGatesModesAndCRLF(t *testing.T) {
	for _, format := range []string{"sha1", "sha256"} {
		t.Run(format, func(t *testing.T) {
			dir := newRepo(t, format)
			crlf := "a\r\nb\r\n"
			writeT(t, dir, "crlf.txt", crlf, 0o644)
			writeT(t, dir, "run.sh", "#!/bin/sh\n", 0o755)
			head := commitT(t, dir, "base")
			repo := openT(t, dir)
			if repo.ObjectFormat() != format || len(head) != map[string]int{"sha1": 40, "sha256": 64}[format] {
				t.Fatalf("format %s head %s", repo.ObjectFormat(), head)
			}
			v := validT(t, w("crlf.txt", "x"))
			if err := baseErr(repo, v, head, head); err != nil {
				t.Fatal(err)
			}
			wantExit(t, baseErr(repo, v, head[:12], head), CodeBaseAmbiguous, ExitPolicy)
			// The other format's length: too long for sha1; for sha256 a
			// 40-hex spelling is indistinguishable from an abbreviation.
			other, code := strings.Repeat("a", 64), CodeBaseInvalid
			if format == "sha256" {
				other, code = strings.Repeat("a", 40), CodeBaseAmbiguous
			}
			wantExit(t, baseErr(repo, v, other, head), code, ExitPolicy)

			res, err := proveT(t, dir, head,
				w("crlf.txt", "x", gateOf(crlf)),
				w("run.sh", "#!/bin/sh\necho\n", gateOf("#!/bin/sh\n")),
				w("new.txt", "n", emptyGate),
				w("free.txt", "k"),
				op(OpAppendFile, "run.sh", "# end\n", "", ""),
				op(OpReplaceInFile, "crlf.txt", "", "x", "y"),
				op(OpEnsureDirectory, "made/deep", "", "", ""),
			)
			if err != nil {
				t.Fatal(err)
			}
			want := []GateResult{
				{Kind: GateSHA256Match, SHA256: shaHex(crlf), Blob: gitT(t, dir, "rev-parse", "HEAD:crlf.txt"), GitMode: "100644"},
				{Kind: GateSHA256Match, SHA256: shaHex("#!/bin/sh\n"), Blob: gitT(t, dir, "rev-parse", "HEAD:run.sh"), GitMode: "100755"},
				{Kind: GateAbsent}, {Kind: GateUngated}, {Kind: GateNotWriteFile}, {Kind: GateNotWriteFile}, {Kind: GateNotWriteFile},
			}
			if fmt.Sprint(res.Gates) != fmt.Sprint(want) {
				t.Fatalf("gates\n got %+v\nwant %+v", res.Gates, want)
			}
			wantFinal(t, res, map[string]string{
				"crlf.txt": "100644:y", "free.txt": "100644:k", "made": "dir", "made/deep": "dir",
				"new.txt": "100644:n", "run.sh": "100755:#!/bin/sh\necho\n# end\n",
			})

			// Raw bytes, not a normalized checkout: the LF spelling disagrees.
			_, err = proveT(t, dir, head, w("crlf.txt", "x", gateOf("a\nb\n")))
			wantCode(t, err, CodeGateDisagrees)

			// The proof result feeds the receipt codec unchanged.
			rcpt := Receipt{Kind: KindManualRecipeAcceptance, Feature: "demo", ObjectFormat: format,
				Recipe: Identity{Present: true, SHA256: strings.Repeat("a", 64), Length: 10, Mode: 0o644},
				Base:   head, Prerequisites: shaHex("[false,[]]"), Proof: res.Gates}
			_, file, err := rcpt.Encode()
			if err != nil {
				t.Fatal(err)
			}
			if _, _, err := DecodeReceipt(file); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestProveGateCollisionsAndOrder(t *testing.T) {
	dir := newRepo(t, "sha1")
	writeT(t, dir, "a.txt", "new", 0o644)
	writeT(t, dir, "dir/b.txt", "b", 0o644)
	head := commitT(t, dir, "base")
	for name, c := range map[string]struct {
		ops  []string
		code Code
		op   int
	}{
		"equal postimage, wrong gate": {[]string{w("a.txt", "new", gateOf("old"))}, CodeGateDisagrees, 1},
		"empty gate collision":        {[]string{w("a.txt", "new", emptyGate)}, CodeGateDisagrees, 1},
		"empty gate on directory":     {[]string{w("dir", "x", emptyGate)}, CodeGateDisagrees, 1},
		"hash gate on directory":      {[]string{w("dir", "x", gateOf("b"))}, CodeGateDisagrees, 1},
		"hash gate on absent":         {[]string{w("c.txt", "x", gateOf(""))}, CodeGateDisagrees, 1},
		"gate below a file":           {[]string{w("a.txt/x", "x", emptyGate)}, CodeProofUnsupported, 1},
		// Every gate is checked against initial B before any simulation.
		"gates before simulation": {[]string{op(OpReplaceInFile, "a.txt", "", "zzz", "y"), w("a.txt", "x", emptyGate)}, CodeGateDisagrees, 2},
		"mixed gates, later wrong": {[]string{w("a.txt", "x", gateOf("new")), w("c.txt", "c"), w("d.txt", "d", emptyGate),
			w("dir/b.txt", "x", gateOf("B"))}, CodeGateDisagrees, 4},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := proveT(t, dir, head, c.ops...)
			if r := wantCode(t, err, c.code); r.Op != c.op {
				t.Fatalf("op %d, want %d", r.Op, c.op)
			}
		})
	}
	res, err := proveT(t, dir, head, w("a.txt", "new", gateOf("new")), w("c.txt", "c"), w("d.txt", "d", emptyGate), w("dir/b.txt", "x", gateOf("b")))
	if err != nil {
		t.Fatal(err)
	}
	if res.Gates[0].Kind != GateSHA256Match || res.Gates[1].Kind != GateUngated || res.Gates[2].Kind != GateAbsent || res.Gates[3].Kind != GateSHA256Match {
		t.Fatalf("mixed gates %+v", res.Gates)
	}
}

// A7.6 R8: ordered proof uses execute semantics, and every gate is a
// literal initial-B fact rather than a fact about an earlier op's output.
func TestProveR8OrderedProof(t *testing.T) {
	dir := newRepo(t, "sha1")
	writeT(t, dir, "keep.txt", "k", 0o644)
	head := commitT(t, dir, "base")
	write := w("nested/new.txt", "one", emptyGate)
	replace := op(OpReplaceInFile, "nested/new.txt", "", "one", "two")

	res, err := proveT(t, dir, head, write, replace)
	if err != nil {
		t.Fatal(err)
	}
	wantFinal(t, res, map[string]string{"nested": "dir", "nested/new.txt": "100644:two"})

	_, err = proveT(t, dir, head, replace)
	if r := wantCode(t, err, CodeProofFailed); r.Op != 1 {
		t.Fatalf("op %d", r.Op)
	}
	_, err = proveT(t, dir, head, write, replace, w("nested/new.txt", "three", gateOf("two")))
	if r := wantCode(t, err, CodeGateDisagrees); r.Op != 3 {
		t.Fatalf("op %d", r.Op)
	}
}

func TestProveExecuteSemantics(t *testing.T) {
	dir := newRepo(t, "sha1")
	writeT(t, dir, "a.txt", "one one\n", 0o644)
	writeT(t, dir, "dir/b.txt", "b", 0o644)
	writeT(t, dir, "exec.sh", "x", 0o755)
	head := commitT(t, dir, "base")
	for name, c := range map[string]struct {
		ops  []string
		code Code
		want map[string]string
	}{
		"append missing":        {ops: []string{op(OpAppendFile, "nope.txt", "x", "", "")}, code: CodeProofFailed},
		"append in missing dir": {ops: []string{op(OpAppendFile, "q/r.txt", "x", "", "")}, code: CodeProofFailed},
		"append to directory":   {ops: []string{op(OpAppendFile, "dir", "x", "", "")}, code: CodeProofFailed},
		"replace missing":       {ops: []string{op(OpReplaceInFile, "nope.txt", "", "a", "b")}, code: CodeProofFailed},
		"replace not found":     {ops: []string{op(OpReplaceInFile, "a.txt", "", "zzz", "b")}, code: CodeProofFailed},
		"write onto directory":  {ops: []string{w("dir", "x")}, code: CodeProofFailed},
		"write below file":      {ops: []string{w("a.txt/x", "x")}, code: CodeProofFailed},
		"ensure over file":      {ops: []string{op(OpEnsureDirectory, "a.txt", "", "", "")}, code: CodeProofFailed},
		"ensure below file":     {ops: []string{op(OpEnsureDirectory, "exec.sh/d", "", "", "")}, code: CodeProofFailed},
		"replace first only": {ops: []string{op(OpReplaceInFile, "a.txt", "", "one", "two")},
			want: map[string]string{"a.txt": "100644:two one\n"}},
		"write creates parents": {ops: []string{w("x/y/z.txt", "z")},
			want: map[string]string{"x": "dir", "x/y": "dir", "x/y/z.txt": "100644:z"}},
		"modes survive rewrite": {ops: []string{w("exec.sh", "y"), op(OpReplaceInFile, "exec.sh", "", "y", "z"), op(OpAppendFile, "exec.sh", "!", "", "")},
			want: map[string]string{"exec.sh": "100755:z!"}},
		"existing directory": {ops: []string{op(OpEnsureDirectory, "dir", "", "", ""), w("dir/b.txt", "1"), op(OpAppendFile, "dir/b.txt", "2", "", "")},
			want: map[string]string{"dir/b.txt": "100644:12"}},
		"empty content write": {ops: []string{w("a.txt", ""), op(OpAppendFile, "a.txt", "", "", "")},
			want: map[string]string{"a.txt": "100644:"}},
		"ensure then write inside": {ops: []string{op(OpEnsureDirectory, "n/m", "", "", ""), w("n/m/f", "f")},
			want: map[string]string{"n": "dir", "n/m": "dir", "n/m/f": "100644:f"}},
	} {
		t.Run(name, func(t *testing.T) {
			res, err := proveT(t, dir, head, c.ops...)
			if c.code != "" {
				wantCode(t, err, c.code)
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			wantFinal(t, res, c.want)
		})
	}
	// Prove re-checks the shape even of a hand-built ValidatedRecipe.
	bad := &ValidatedRecipe{budget: NewBudget(), recipe: &Recipe{Feature: "demo",
		Operations: []Operation{{Type: OpWriteFile, Path: "../x", HasType: true, HasPath: true, HasContent: true}}}}
	vb, err := openT(t, dir).ValidateBase(bad, head, head)
	if err != nil {
		t.Fatal(err)
	}
	_, err = vb.Prove()
	wantCode(t, err, CodePathUnsafe)
}

func removeObject(t *testing.T, dir, oid string) {
	t.Helper()
	p := looseObject(dir, oid)
	_ = os.Chmod(p, 0o644) // loose objects are read-only; Windows refuses to remove those
	if err := os.Remove(p); err != nil {
		t.Fatal(err)
	}
}

// misfileObject stores src's loose object bytes under dst's OID path,
// so the store serves well-formed but mis-addressed content for dst.
func misfileObject(t *testing.T, dir, src, dst string) {
	t.Helper()
	data, err := os.ReadFile(looseObject(dir, src))
	if err != nil {
		t.Fatal(err)
	}
	removeObject(t, dir, dst)
	if err := os.WriteFile(looseObject(dir, dst), data, 0o444); err != nil {
		t.Fatal(err)
	}
}

// literalBase writes root as B's tree (canonical order) and returns B.
func literalBase(t *testing.T, dir string, root ...rawEnt) string {
	t.Helper()
	return commitTreeT(t, dir, treeT(t, dir, root...))
}

func TestProveRefusesNonRegularEntries(t *testing.T) {
	dir := newRepo(t, "sha1")
	keep := fileEnt(t, dir, "keep.txt", "k")
	sub := literalBase(t, dir, keep)
	head := literalBase(t, dir, keep,
		rawEnt{"120000", "link", blobT(t, dir, "keep.txt")},
		rawEnt{"120000", "dlink", blobT(t, dir, "dir-target")},
		rawEnt{"160000", "sub", sub})
	for name, ops := range map[string][]string{
		"gate on symlink": {w("link", "x", emptyGate)},
		"write symlink":   {w("link", "x")},
		"append symlink":  {op(OpAppendFile, "link", "x", "", "")},
		"through symlink": {w("dlink/x", "x")},
		"write gitlink":   {w("sub", "x")},
		"through gitlink": {w("sub/x", "x", emptyGate)},
		"ensure gitlink":  {op(OpEnsureDirectory, "sub", "", "", "")},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := proveT(t, dir, head, ops...)
			wantExit(t, err, CodeProofUnsupported, ExitPolicy)
		})
	}
	if _, err := proveT(t, dir, head, w("keep.txt", "x", gateOf("k")), w("other.txt", "o", emptyGate)); err != nil {
		t.Fatalf("regular entries next to symlinks and gitlinks still prove: %v", err)
	}
}

// F1/F10/F12: B-side names come from literal tree entries (no checkout),
// so every alias class is exercised on every host, including Windows.
func TestProveAliasDomainAtB(t *testing.T) {
	dir := newRepo(t, "sha1")
	f := func(name string) rawEnt { return fileEnt(t, dir, name, "s") }
	d := func(name string, ents ...rawEnt) rawEnt { return dirEnt(t, dir, name, ents...) }
	for name, c := range map[string]struct {
		root []rawEnt
		ops  []string
	}{
		"sharp s vs STRASSE":       {[]rawEnt{f("Stra\u00dfe")}, []string{w("STRASSE", "x", emptyGate)}},
		"sharp s vs strasse":       {[]rawEnt{f("stra\u00dfe")}, []string{w("strasse", "x")}},
		"long s vs s":              {[]rawEnt{f("\u017fecret.txt")}, []string{w("secret.txt", "x", emptyGate)}},
		"NFC sibling":              {[]rawEnt{f("caf\u00e9")}, []string{w("cafe", "x", emptyGate)}},
		"NFD sibling":              {[]rawEnt{f("cafe\u0301")}, []string{w("cafe", "x", emptyGate)}},
		"NFC and NFD siblings":     {[]rawEnt{f("caf\u00e9"), f("cafe\u0301")}, []string{w("other.txt", "x", emptyGate)}},
		"HFS ignorable code point": {[]rawEnt{f("a\u200cb.txt")}, []string{w("ab.txt", "x")}},
		"trailing dot sibling":     {[]rawEnt{f("foo.")}, []string{w("foo", "x", emptyGate)}},
		"trailing space sibling":   {[]rawEnt{f("foo ")}, []string{w("foo", "x", emptyGate)}},
		"backslash sibling":        {[]rawEnt{f(`d\x`)}, []string{op(OpEnsureDirectory, "d", "", "", "")}},
		"reserved sibling":         {[]rawEnt{f("aux.c")}, []string{w("auxiliary.c", "x", emptyGate)}},
		"ASCII case":               {[]rawEnt{f("Keep.txt")}, []string{w("keep.txt", "x")}},
		"case at intermediate":     {[]rawEnt{f("keep.txt")}, []string{op(OpEnsureDirectory, "KEEP.TXT/d", "", "", "")}},
		"case of directory":        {[]rawEnt{d("Dir", f("a"))}, []string{w("dir/a", "x")}},
		"short name with ext":      {[]rawEnt{f("LONGNA~1.TXT")}, []string{w("longname.txt", "x", emptyGate)}},
		"short name without ext":   {[]rawEnt{f("ABCDEF~1")}, []string{w("abcdef", "x")}},
		"hashed short name":        {[]rawEnt{f("AB12F3~1.TXT")}, []string{w("abzzzz.txt", "x", emptyGate)}},
		// N1: generated short names keep '~' in BASE and EXT.
		"tilde-led short name":    {[]rawEnt{f("~ABCDE~1")}, []string{w("~abcdefgh", "x", emptyGate)}},
		"inner tilde short name":  {[]rawEnt{f("AB~CDE~1")}, []string{w("ab~cdefgh", "x", emptyGate)}},
		"tilde digit short name":  {[]rawEnt{f("A~1BCD~1")}, []string{w("a~1bcdefg", "x", emptyGate)}},
		"tilde ext short name":    {[]rawEnt{f("ABCDEF~1.T~T")}, []string{w("abcdefgh.t~t", "x", emptyGate)}},
		"Office lock short name":  {[]rawEnt{f("~$DOCU~1.DOC")}, []string{w("~$document.docx", "x", emptyGate)}},
		"hashed tilde short name": {[]rawEnt{f("~A12F3~1")}, []string{w("~azzzzzzz", "x", emptyGate)}},
		"empty-BASE short name":   {[]rawEnt{f("~1.ABC")}, []string{w("..abc", "x", emptyGate)}},
		"empty-BASE hashed name":  {[]rawEnt{f("1A2B~1.ABC")}, []string{w(" .abcdef", "x", emptyGate)}},
		"nested sharp s":          {[]rawEnt{d("dir", f("Stra\u00dfe"))}, []string{w("dir/strasse", "x", emptyGate)}},
		"ambiguous dir, later op": {[]rawEnt{f("keep.txt"), d("dir", f("caf\u00e9"))}, []string{w("keep.txt", "x"), op(OpAppendFile, "dir/new", "x", "", "")}},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := proveT(t, dir, literalBase(t, dir, c.root...), c.ops...)
			if r := wantExit(t, err, CodeProofUnsupported, ExitPolicy); r.Op != len(c.ops) {
				t.Fatalf("op %d, want %d: %v", r.Op, len(c.ops), err)
			}
		})
	}
	for name, c := range map[string]struct {
		root []rawEnt
		ops  []string
	}{
		"tilde long name target":      {[]rawEnt{f("keep.txt")}, []string{w("release~1-notes.txt", "n", emptyGate)}},
		"tilde long name sibling":     {[]rawEnt{f("abc~1-notes.txt")}, []string{w("abcdef", "x", emptyGate)}},
		"incompatible short name":     {[]rawEnt{f("XYZ~1.TXT"), f("ABCDEG~1")}, []string{w("abcdef", "x", emptyGate)}},
		"unrelated ASCII siblings":    {[]rawEnt{f("Keep2.txt"), f("OTHER.TXT"), f("keep.txt.bak")}, []string{w("keep.txt", "x", emptyGate)}},
		"non-ASCII in unrelated dir":  {[]rawEnt{f("keep.txt"), d("other", f("Stra\u00dfe"))}, []string{w("keep.txt", "y", gateOf("s")), w("new/x", "x", emptyGate)}},
		"exact existing name":         {[]rawEnt{f("keep.txt"), d("dir", f("a"))}, []string{w("keep.txt", "y", gateOf("s")), w("dir/a", "b", gateOf("s"))}},
		"absent below created parent": {[]rawEnt{f("keep.txt")}, []string{op(OpEnsureDirectory, "n", "", "", ""), w("n/x", "x", emptyGate)}},
		// N1 positive controls.
		"tilde long names at B":    {[]rawEnt{f("~abcdefgh"), f("~$document.docx"), f("a~1bcdefg")}, []string{w("~abcdefgz", "x", emptyGate)}},
		"tilde short, other stem":  {[]rawEnt{f("~ABCDE~1"), f("~$DOCU~1.DOC")}, []string{w("~xbcdefgh", "x", emptyGate), w("~$dozzz.docx", "x", emptyGate)}},
		"hex short, nonempty stem": {[]rawEnt{f("CAFE~1.TXT")}, []string{w("x.txt", "x", emptyGate)}},
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := proveT(t, dir, literalBase(t, dir, c.root...), c.ops...); err != nil {
				t.Fatalf("provably distinct names must prove: %v", err)
			}
		})
	}
	// N1: writing the generated short name of a long name tracked at B
	// is refused at row 4, before B is consulted, so its absence is never
	// certified; the same name in op 2 after op 1's long name likewise.
	for _, p := range [][2]string{
		{"~abcdefgh", "~abcde~1"}, {"ab~cdefgh", "ab~cde~1"}, {"a~1bcdefg", "a~1bcd~1"},
		{"abcdefgh.t~t", "abcdef~1.t~t"}, {"~$document.docx", "~$docu~1.doc"}, {"..abc", "~1.abc"},
	} {
		if keys, alias := shortNameKeys(p[1]), aliasKeys(p[0]); len(keys) == 0 || !containsAny(alias, keys) {
			t.Fatalf("%q is not a compatible short name of %q: keys %q", p[1], p[0], keys)
		}
		_, err := ValidateRecipe([]byte(recipeJSON("demo", w(p[1], "x", emptyGate))), "demo", Prerequisites{}, nil)
		wantExit(t, err, CodePathUnsafe, ExitPolicy)
		_, err = ValidateRecipe([]byte(recipeJSON("demo", w(p[0], "first"), w(p[1], "second", emptyGate))), "demo", Prerequisites{}, nil)
		if r := wantExit(t, err, CodePathUnsafe, ExitPolicy); r.Op != 2 {
			t.Fatalf("%q after %q: op %d, want 2", p[1], p[0], r.Op)
		}
	}
}

func containsAny(set, want []string) bool {
	for _, s := range set {
		for _, w := range want {
			if s == w {
				return true
			}
		}
	}
	return false
}

// F2/F3: every relied-on object is read or typed literally, by OID, and
// verified; incomplete or inconsistent evidence is never absence.
func TestProveVerifiesLiteralObjects(t *testing.T) {
	type fixture struct {
		head string
		ops  []string
	}
	raw := func(t *testing.T, dir string, ents ...rawEnt) string {
		return commitTreeT(t, dir, writeRawTree(t, dir, rawTreeBytes(t, ents...)))
	}
	for name, build := range map[string]func(t *testing.T, dir string) fixture{
		"missing blob under ungated write": func(t *testing.T, dir string) fixture {
			top := fileEnt(t, dir, "top.txt", "t")
			head := literalBase(t, dir, top)
			removeObject(t, dir, top.oid)
			return fixture{head, []string{w("top.txt", "x")}}
		},
		"missing blob read by gate": func(t *testing.T, dir string) fixture {
			top := fileEnt(t, dir, "top.txt", "t")
			head := literalBase(t, dir, top)
			removeObject(t, dir, top.oid)
			return fixture{head, []string{w("top.txt", "x", gateOf("t"))}}
		},
		"missing tree under ensure-directory": func(t *testing.T, dir string) fixture {
			sub := dirEnt(t, dir, "d", fileEnt(t, dir, "f", "f"))
			head := literalBase(t, dir, sub)
			removeObject(t, dir, sub.oid)
			return fixture{head, []string{op(OpEnsureDirectory, "d", "", "", "")}}
		},
		"missing tree under empty gate": func(t *testing.T, dir string) fixture {
			sub := dirEnt(t, dir, "d", fileEnt(t, dir, "f", "f"))
			head := literalBase(t, dir, sub)
			removeObject(t, dir, sub.oid)
			return fixture{head, []string{w("d/new.txt", "x", emptyGate)}}
		},
		"missing root tree": func(t *testing.T, dir string) fixture {
			root := treeT(t, dir, fileEnt(t, dir, "f", "f"))
			head := commitTreeT(t, dir, root)
			removeObject(t, dir, root)
			return fixture{head, []string{w("new.txt", "x", emptyGate)}}
		},
		"tree entry names a commit": func(t *testing.T, dir string) fixture {
			c := literalBase(t, dir, fileEnt(t, dir, "f", "f"))
			return fixture{literalBase(t, dir, rawEnt{"40000", "d", c}), []string{w("d/x", "x")}}
		},
		"tree entry names a commit, ensured": func(t *testing.T, dir string) fixture {
			c := literalBase(t, dir, fileEnt(t, dir, "f", "f"))
			return fixture{literalBase(t, dir, rawEnt{"40000", "d", c}), []string{op(OpEnsureDirectory, "d", "", "", "")}}
		},
		"file entry names a tree": func(t *testing.T, dir string) fixture {
			tr := treeT(t, dir, fileEnt(t, dir, "f", "f"))
			return fixture{literalBase(t, dir, rawEnt{"100644", "f", tr}), []string{w("f", "x")}}
		},
		"gated file entry names a tree": func(t *testing.T, dir string) fixture {
			tr := treeT(t, dir, fileEnt(t, dir, "f", "f"))
			return fixture{literalBase(t, dir, rawEnt{"100644", "f", tr}), []string{w("f", "x", gateOf("f"))}}
		},
		"executable entry names a commit": func(t *testing.T, dir string) fixture {
			c := literalBase(t, dir, fileEnt(t, dir, "f", "f"))
			return fixture{literalBase(t, dir, rawEnt{"100755", "f", c}), []string{op(OpAppendFile, "f", "x", "", "")}}
		},
		"duplicate names": func(t *testing.T, dir string) fixture {
			a, b := blobT(t, dir, "1"), blobT(t, dir, "2")
			return fixture{raw(t, dir, rawEnt{"100644", "a", a}, rawEnt{"100644", "a", b}), []string{w("other", "x")}}
		},
		"duplicate file and tree name": func(t *testing.T, dir string) fixture {
			a := blobT(t, dir, "1")
			tr := treeT(t, dir, fileEnt(t, dir, "f", "f"))
			return fixture{raw(t, dir, rawEnt{"100644", "a", a}, rawEnt{"40000", "a", tr}), []string{w("a", "x", gateOf("1"))}}
		},
		"zero-padded tree mode": func(t *testing.T, dir string) fixture {
			tr := treeT(t, dir, fileEnt(t, dir, "f", "f"))
			return fixture{raw(t, dir, rawEnt{"040000", "d", tr}), []string{w("x", "x")}}
		},
		"unknown mode": func(t *testing.T, dir string) fixture {
			return fixture{raw(t, dir, rawEnt{"100664", "f", blobT(t, dir, "f")}), []string{w("x", "x")}}
		},
		"unsorted entries": func(t *testing.T, dir string) fixture {
			return fixture{raw(t, dir, fileEnt(t, dir, "b", "b"), fileEnt(t, dir, "a", "a")), []string{w("c", "x")}}
		},
		"truncated entry": func(t *testing.T, dir string) fixture {
			data := append(rawTreeBytes(t, fileEnt(t, dir, "a", "a")), []byte("100644 b\x00abc")...)
			return fixture{commitTreeT(t, dir, writeRawTree(t, dir, data)), []string{w("c", "x")}}
		},
		"misfiled blob read by gate": func(t *testing.T, dir string) fixture {
			a, b := fileEnt(t, dir, "a.txt", "aaa"), fileEnt(t, dir, "b.txt", "bbb")
			head := literalBase(t, dir, a, b)
			misfileObject(t, dir, a.oid, b.oid)
			return fixture{head, []string{w("b.txt", "x", gateOf("bbb"))}}
		},
		"misfiled blob read by replace": func(t *testing.T, dir string) fixture {
			a, b := fileEnt(t, dir, "a.txt", "aaa"), fileEnt(t, dir, "b.txt", "bbb")
			head := literalBase(t, dir, a, b)
			misfileObject(t, dir, a.oid, b.oid)
			return fixture{head, []string{op(OpReplaceInFile, "b.txt", "", "a", "c")}}
		},
		"misfiled root tree": func(t *testing.T, dir string) fixture {
			t1 := treeT(t, dir, fileEnt(t, dir, "a", "1"))
			t2 := treeT(t, dir, fileEnt(t, dir, "b", "2"))
			head := commitTreeT(t, dir, t1)
			misfileObject(t, dir, t2, t1)
			return fixture{head, []string{w("b", "x", emptyGate)}}
		},
		"corrupt loose blob": func(t *testing.T, dir string) fixture {
			a := fileEnt(t, dir, "a.txt", "aaa")
			head := literalBase(t, dir, a)
			removeObject(t, dir, a.oid)
			if err := os.WriteFile(looseObject(dir, a.oid), []byte("not zlib"), 0o444); err != nil {
				t.Fatal(err)
			}
			return fixture{head, []string{w("a.txt", "x", gateOf("aaa"))}}
		},
	} {
		t.Run(name, func(t *testing.T) {
			dir := newRepo(t, "sha1")
			fx := build(t, dir)
			_, err := proveT(t, dir, fx.head, fx.ops...)
			wantExit(t, err, CodeProofUnsupported, ExitPolicy)
		})
	}

	// B's own commit is verified by content address too.
	dir := newRepo(t, "sha1")
	c1 := literalBase(t, dir, fileEnt(t, dir, "a", "1"))
	c2 := literalBase(t, dir, fileEnt(t, dir, "b", "2"))
	misfileObject(t, dir, c2, c1)
	wantExit(t, baseErr(openT(t, dir), validT(t, w("x", "x")), c1, c1), CodeHistoryUnavailable, ExitPolicy)
}

func TestValidateBase(t *testing.T) {
	dir := newRepo(t, "sha1")
	writeT(t, dir, "f", "1", 0o644)
	c1 := commitT(t, dir, "c1")
	writeT(t, dir, "f", "2", 0o644)
	c2 := commitT(t, dir, "c2")
	gitT(t, dir, "checkout", "-q", "-b", "side", c1)
	writeT(t, dir, "g", "3", 0o644)
	c3 := commitT(t, dir, "c3")
	gitT(t, dir, "checkout", "-q", "-")
	gitT(t, dir, "tag", "-a", "v1", "-m", "v1", c1)
	tag := gitT(t, dir, "rev-parse", "v1")
	repo := openT(t, dir)
	v := validT(t, w("f", "x"))
	for _, ok := range [][2]string{{c1, c2}, {c2, c2}, {c1, c3}} {
		vb, err := repo.ValidateBase(v, ok[0], ok[1])
		if err != nil {
			t.Fatalf("%v: %v", ok, err)
		}
		if vb.Base() != ok[0] {
			t.Fatalf("base %s", vb.Base())
		}
	}
	for name, c := range map[string]struct {
		base string
		code Code
	}{
		"empty":       {"", CodeBaseMissing},
		"short":       {c1[:7], CodeBaseAmbiguous},
		"uppercase":   {strings.ToUpper(c1), CodeBaseInvalid},
		"too long":    {c1 + "0", CodeBaseInvalid},
		"non hex":     {strings.Repeat("g", 40), CodeBaseInvalid},
		"ref name":    {"HEAD", CodeBaseInvalid},
		"peelable":    {c1 + "^{commit}", CodeBaseInvalid},
		"tag object":  {tag, CodeBaseNotCommit},
		"tree object": {gitT(t, dir, "rev-parse", c1+"^{tree}"), CodeBaseNotCommit},
		"blob object": {gitT(t, dir, "rev-parse", c1+":f"), CodeBaseNotCommit},
		"side branch": {c3, CodeBaseUnreachable},
		"missing":     {strings.Repeat("0", 39) + "1", CodeHistoryUnavailable},
	} {
		t.Run(name, func(t *testing.T) {
			wantExit(t, baseErr(repo, v, c.base, c2), c.code, ExitPolicy)
		})
	}
	wantExit(t, baseErr(repo, v, c2, c1), CodeBaseUnreachable, ExitPolicy)
	wantExit(t, baseErr(repo, v, c1, "nope"), CodeHistoryUnavailable, ExitIO) // caller error, not policy
	wantExit(t, baseErr(repo, v, c1, gitT(t, dir, "rev-parse", c1+"^{tree}")), CodeHistoryUnavailable, ExitPolicy)
	wantExit(t, baseErr(repo, nil, c1, c2), CodeUsage, ExitIO)

	// Missing ancestry is never a negative answer, and is policy, not I/O.
	removeObject(t, dir, c1)
	wantExit(t, baseErr(repo, v, c3, c2), CodeHistoryUnavailable, ExitPolicy)
	wantExit(t, baseErr(repo, v, c1, c2), CodeHistoryUnavailable, ExitPolicy)
}

// Untrusted history is ladder row 6: OpenRepo (row 2) opens the
// repository and defers the refusal, and ValidateBase returns it for a
// well-spelled base (N4).
func TestOpenRepoRefusesUntrustedHistory(t *testing.T) {
	src := newRepo(t, "sha1")
	writeT(t, src, "f", "1", 0o644)
	c1 := commitT(t, src, "c1")
	writeT(t, src, "f", "2", 0o644)
	c2 := commitT(t, src, "c2")
	v := validT(t, w("f", "x"))
	deferred := func(t *testing.T, dir string) {
		t.Helper()
		repo, err := OpenRepo(dir)
		if err != nil {
			t.Fatalf("untrusted history is not a row 2 refusal: %v", err)
		}
		wantExit(t, repo.CheckHistory(), CodeHistoryUnavailable, ExitPolicy)
		wantExit(t, baseErr(repo, v, c2, c2), CodeHistoryUnavailable, ExitPolicy)
	}

	shallow := filepath.Join(t.TempDir(), "shallow")
	gitT(t, src, "clone", "-q", "--no-local", "--depth", "1", src, shallow)
	deferred(t, shallow)

	for name, setup := range map[string]func(dir string){
		"grafts":       func(dir string) { writeT(t, dir, ".git/info/grafts", c2+"\n", 0o644) },
		"empty grafts": func(dir string) { writeT(t, dir, ".git/info/grafts", "", 0o644) },
		"shallow file": func(dir string) { writeT(t, dir, ".git/shallow", c1+"\n", 0o644) },
		"alternates": func(dir string) {
			writeT(t, dir, ".git/objects/info/alternates", filepath.Join(src, ".git", "objects")+"\n", 0o644)
		},
		"replace refs":   func(dir string) { gitT(t, dir, "replace", c2, c1) },
		"promisor":       func(dir string) { gitT(t, dir, "config", "remote.origin.promisor", "true") },
		"partial filter": func(dir string) { gitT(t, dir, "config", "remote.origin.partialclonefilter", "blob:none") },
		"promisor marker without config": func(dir string) {
			writeT(t, dir, ".git/objects/pack/pack-0000000000000000000000000000000000000000.promisor", "", 0o644)
		},
		"unknown extension, v0": func(dir string) { gitT(t, dir, "config", "extensions.frobnicate", "true") },
		"unknown extension, v1": func(dir string) {
			gitT(t, dir, "config", "core.repositoryformatversion", "1")
			gitT(t, dir, "config", "extensions.frobnicate", "true")
		},
		"future format version": func(dir string) { gitT(t, dir, "config", "core.repositoryformatversion", "9") },
	} {
		t.Run(name, func(t *testing.T) {
			dir := filepath.Join(t.TempDir(), "clone")
			gitT(t, src, "clone", "-q", "--no-local", src, dir)
			if err := openT(t, dir).CheckHistory(); err != nil {
				t.Fatalf("full clone must be trusted: %v", err)
			}
			setup(dir)
			deferred(t, dir)
		})
	}
}

// ladderT runs the documented entry-point order and returns the first
// refusal: OpenRepo (row 2) → ValidateRecipe (rows 3a–4) → ValidateBase
// (row 6) → Prove (row 7). Slice 1a has no row 5.
func ladderT(dir string, parent []string, raw, base string) error {
	repo, err := openRepo(dir, parent)
	if err != nil {
		return err
	}
	v, err := ValidateRecipe([]byte(raw), "demo", Prerequisites{}, nil)
	if err != nil {
		return err
	}
	vb, err := repo.ValidateBase(v, base, base)
	if err != nil {
		return err
	}
	_, err = vb.Prove()
	return err
}

// N4: OpenRepo returns only row 2 refusals, and the untrusted-history
// refusal surfaces from ValidateBase at its row 6 position: after the
// spelling codes, before any Git read of B.
func TestLadderOrderHistoryIsRowSix(t *testing.T) {
	src := newRepo(t, "sha1")
	writeT(t, src, "f", "1", 0o644)
	commitT(t, src, "c1")
	writeT(t, src, "f", "2", 0o644)
	head := commitT(t, src, "c2")
	shallow := filepath.Join(t.TempDir(), "shallow")
	gitT(t, src, "clone", "-q", "--no-local", "--depth", "1", src, shallow)
	future := filepath.Join(t.TempDir(), "future")
	gitT(t, src, "clone", "-q", "--no-local", src, future)
	linked := filepath.Join(t.TempDir(), "linked")
	gitT(t, future, "worktree", "add", "-q", "--detach", linked, head)
	gitT(t, future, "config", "core.repositoryformatversion", "9")
	if err := os.Mkdir(filepath.Join(future, "sub"), 0o755); err != nil {
		t.Fatal(err)
	}
	empty := filepath.Join(future, "empty")
	if err := os.MkdirAll(filepath.Join(empty, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}

	env := os.Environ()
	good := recipeJSON("demo", w("f", "x", gateOf("2")))
	unsafe := recipeJSON("demo", w("f", "x"), w("../escape", "x"))
	missing := strings.Repeat("0", 39) + "1"

	for name, c := range map[string]struct {
		dir, raw, base string
		parent         []string
		code           Code
		exit           int
	}{
		// Row 4 before row 6: the shallow repository opens.
		"shallow, path-unsafe recipe": {shallow, unsafe, head, env, CodePathUnsafe, ExitPolicy},
		"future format, path-unsafe":  {future, unsafe, head, env, CodePathUnsafe, ExitPolicy},
		// Row 2 before row 4.
		"selector, path-unsafe recipe": {src, unsafe, head, append(env[:len(env):len(env)], "GIT_DIR="+filepath.Join(src, ".git")), CodeWorkspaceUnsafe, ExitPolicy},
		"selector, shallow":            {shallow, good, head, append(env[:len(env):len(env)], "GIT_SHALLOW_FILE=/dev/null"), CodeWorkspaceUnsafe, ExitPolicy},
		"future format, not top level": {filepath.Join(future, "sub"), unsafe, head, env, CodeWorkspaceUnsafe, ExitPolicy},
		"future parent, empty .git":    {empty, unsafe, head, env, CodeWorkspaceUnsafe, ExitPolicy},
		// Within row 6, spelling precedes history-unavailable.
		"shallow, no base":           {shallow, good, "", env, CodeBaseMissing, ExitPolicy},
		"shallow, abbreviated base":  {shallow, good, head[:12], env, CodeBaseAmbiguous, ExitPolicy},
		"shallow, invalid base":      {shallow, good, strings.ToUpper(head), env, CodeBaseInvalid, ExitPolicy},
		"shallow, ref name":          {shallow, good, "HEAD", env, CodeBaseInvalid, ExitPolicy},
		"shallow, sha256 spelled":    {shallow, good, strings.Repeat("a", 64), env, CodeBaseInvalid, ExitPolicy},
		"future format, no base":     {future, good, "", env, CodeBaseMissing, ExitPolicy},
		"future format, abbreviated": {future, good, head[:12], env, CodeBaseAmbiguous, ExitPolicy},
		"future format, 41 hex":      {future, good, head + "0", env, CodeBaseAmbiguous, ExitPolicy},
		"future format, invalid":     {future, good, strings.Repeat("0", 65), env, CodeBaseInvalid, ExitPolicy},
		// ...and history-unavailable precedes base-not-commit and
		// base-unreachable, which need Git reads.
		"shallow, valid base":           {shallow, good, head, env, CodeHistoryUnavailable, ExitPolicy},
		"shallow, absent base":          {shallow, good, missing, env, CodeHistoryUnavailable, ExitPolicy},
		"shallow, tree as base":         {shallow, good, gitT(t, shallow, "rev-parse", "HEAD^{tree}"), env, CodeHistoryUnavailable, ExitPolicy},
		"future format, valid base":     {future, good, head, env, CodeHistoryUnavailable, ExitPolicy},
		"future format, linked root":    {linked, good, head, env, CodeHistoryUnavailable, ExitPolicy},
		"future format, sha256 spelled": {future, good, strings.Repeat("a", 64), env, CodeHistoryUnavailable, ExitPolicy},
	} {
		t.Run(name, func(t *testing.T) {
			wantExit(t, ladderT(c.dir, c.parent, c.raw, c.base), c.code, c.exit)
		})
	}
	// Controls: the same recipes and base on the trusted source.
	if err := ladderT(src, env, good, head); err != nil {
		t.Fatalf("trusted control: %v", err)
	}
	if err := ladderT(src, env, unsafe, head); CodeOf(err) != CodePathUnsafe {
		t.Fatalf("trusted control, unsafe recipe: %v", err)
	}
	repo, err := OpenRepo(future)
	if err != nil {
		t.Fatal(err)
	}
	if repo.ObjectFormat() != "" {
		t.Fatalf("rejected format reported as %q", repo.ObjectFormat())
	}
	// A shallow repository still reports its object format, so base
	// spelling is checked against it before history-unavailable.
	if f := openT(t, shallow).ObjectFormat(); f != "sha1" {
		t.Fatalf("shallow repository format %q", f)
	}
}

// F11: classification by cause. Known non-worktree answers are policy;
// an unreadable configuration or an unstartable Git is host I/O.
func TestGitFailureClasses(t *testing.T) {
	_, err := OpenRepo(t.TempDir())
	wantExit(t, err, CodeWorkspaceUnsafe, ExitPolicy)

	dir := newRepo(t, "sha1")
	writeT(t, dir, "big.txt", strings.Repeat("x", 100), 0o644)
	head := commitT(t, dir, "base")
	if err := os.Mkdir(filepath.Join(dir, "sub"), 0o755); err != nil {
		t.Fatal(err)
	}
	_, err = OpenRepo(filepath.Join(dir, "sub"))
	wantExit(t, err, CodeWorkspaceUnsafe, ExitPolicy)
	_, err = OpenRepo(filepath.Join(dir, "missing"))
	wantExit(t, err, CodeWorkspaceUnsafe, ExitIO)

	repo := openT(t, dir)
	// A bounded read stops at cap+1 and refuses as a limit (policy).
	_, err = repo.run(CodeProofUnsupported, nil, 10, "cat-file", "blob", gitT(t, dir, "rev-parse", "HEAD:big.txt"))
	wantExit(t, err, CodeLimitExceeded, ExitPolicy)

	broken := newRepo(t, "sha1")
	if err := os.WriteFile(filepath.Join(broken, ".git", "config"), []byte("[core\nbad"), 0o644); err != nil {
		t.Fatal(err)
	}
	_, err = OpenRepo(broken)
	wantExit(t, err, CodeWorkspaceUnsafe, ExitIO)

	v := validT(t, w("big.txt", "y", gateOf(strings.Repeat("x", 100))))
	t.Setenv("PATH", "")
	_, err = OpenRepo(dir)
	wantExit(t, err, CodeWorkspaceUnsafe, ExitIO)
	wantExit(t, baseErr(repo, v, head, head), CodeHistoryUnavailable, ExitIO)
}

// LOW: a relative root is made absolute before Git's top level is compared.
func TestOpenRepoRelativeRoot(t *testing.T) {
	dir := newRepo(t, "sha1")
	t.Chdir(filepath.Dir(dir))
	if _, err := OpenRepo(filepath.Base(dir)); err != nil {
		t.Fatalf("relative root: %v", err)
	}
	if _, err := OpenRepo(filepath.Join(filepath.Base(dir), ".")); err != nil {
		t.Fatalf("relative root with dot: %v", err)
	}
}

// F6: the parent environment never reaches Git; selectors refuse.
func TestOpenRepoRefusesGitSelectors(t *testing.T) {
	dir := newRepo(t, "sha1")
	for _, name := range []string{
		"GIT_DIR", "GIT_WORK_TREE", "GIT_COMMON_DIR", "GIT_INDEX_FILE", "GIT_OBJECT_DIRECTORY",
		"GIT_ALTERNATE_OBJECT_DIRECTORIES", "GIT_GRAFT_FILE", "GIT_SHALLOW_FILE", "GIT_REPLACE_REF_BASE",
		"GIT_NAMESPACE",
	} {
		t.Run(name, func(t *testing.T) {
			t.Setenv(name, filepath.Join(dir, "x"))
			_, err := OpenRepo(dir)
			wantExit(t, err, CodeWorkspaceUnsafe, ExitPolicy)
		})
	}
	err := checkGitEnv([]string{"git_dir=/x"})
	if runtime.GOOS == "windows" {
		wantExit(t, err, CodeWorkspaceUnsafe, ExitPolicy) // names are case-insensitive there
	} else if err != nil {
		t.Fatalf("git_dir is not GIT_DIR here: %v", err)
	}
}

// OL-D68: injected configuration is stripped, not refused. Each case is
// malformed so that an ordinary Git child dies on it (the control); a
// proof child succeeds only if the injection never reaches it. (Trace2
// targets cannot discriminate: Git reads them ignoring command-line
// configuration.)
func TestOpenRepoStripsInjectedConfig(t *testing.T) {
	dir := newRepo(t, "sha1")
	writeT(t, dir, "a.txt", "a", 0o644)
	head := commitT(t, dir, "base")
	cases := map[string]map[string]string{
		"count-missing-key": {"GIT_CONFIG_COUNT": "2", "GIT_CONFIG_KEY_0": "safe.bareRepository", "GIT_CONFIG_VALUE_0": "explicit"},
		"count-bogus":       {"GIT_CONFIG_COUNT": "not-a-number"},
		"parameters-bogus":  {"GIT_CONFIG_PARAMETERS": "'unterminated"},
		"harness-shape": {"GIT_CONFIG_COUNT": "1", "GIT_CONFIG_KEY_0": "credential.interactive", "GIT_CONFIG_VALUE_0": "never",
			"GIT_CONFIG_PARAMETERS": "'core.fsmonitor'='false' 'bogus", "GIT_CONFIG": filepath.Join(t.TempDir(), "absent.cfg")},
	}
	for name, inject := range cases {
		t.Run(name, func(t *testing.T) {
			control := exec.Command("git", "rev-parse", "HEAD")
			control.Dir = dir
			control.Env = fixtureEnv()
			for k, v := range inject {
				control.Env = append(control.Env, k+"="+v)
			}
			if out, err := control.CombinedOutput(); err == nil {
				t.Fatalf("control: injected config did not reach plain Git:\n%s", out)
			}
			for k, v := range inject {
				t.Setenv(k, v)
			}
			env, err := childGitEnv(os.Environ())
			if err != nil {
				t.Fatal(err)
			}
			for _, e := range env {
				k, _, _ := strings.Cut(e, "=")
				if _, injected := inject[strings.ToUpper(k)]; injected {
					t.Fatalf("child env carries injected %s", k)
				}
			}
			vb, err := openT(t, dir).ValidateBase(validT(t, w("a.txt", "x", gateOf("a"))), head, head)
			if err != nil {
				t.Fatalf("injected config must be stripped, not refused: %v", err)
			}
			if _, err := vb.Prove(); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestGitChildEnvironmentIsAllowlisted(t *testing.T) {
	env, err := childGitEnv([]string{"PATH=/bin", "TMPDIR=/tmp", "HOME=/h", "GIT_TRACE=/t", "GIT_EXEC_PATH=/e",
		"GIT_CEILING_DIRECTORIES=/c", "XDG_CONFIG_HOME=/x", "LC_ALL=fr_FR.UTF-8", "GIT_CONFIG_NOSYSTEM=0", "GIT_NO_REPLACE_OBJECTS=0",
		"GIT_CONFIG_COUNT=1", "GIT_CONFIG_KEY_0=core.fsmonitor", "GIT_CONFIG_VALUE_0=true", "GIT_CONFIG_PARAMETERS='a.b'='c'", "GIT_CONFIG=/g"})
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]string{}
	for _, e := range env {
		name, value, _ := strings.Cut(e, "=")
		if _, dup := seen[name]; dup {
			t.Fatalf("%s listed twice", name)
		}
		seen[name] = value
	}
	want := map[string]string{
		"PATH": "/bin", "TMPDIR": "/tmp", "GIT_CONFIG_GLOBAL": os.DevNull, "GIT_CONFIG_SYSTEM": os.DevNull,
		"GIT_CONFIG_NOSYSTEM": "1", "GIT_TERMINAL_PROMPT": "0", "GIT_NO_REPLACE_OBJECTS": "1",
		"GIT_NO_LAZY_FETCH": "1", "LC_ALL": "C", "LANG": "C", "GIT_OPTIONAL_LOCKS": "0",
	}
	if fmt.Sprint(seen) != fmt.Sprint(want) {
		t.Fatalf("child env\n got %v\nwant %v", seen, want)
	}
}

func TestGitTraceDoesNotReachChildren(t *testing.T) {
	dir := newRepo(t, "sha1")
	writeT(t, dir, "a.txt", "a", 0o644)
	writeT(t, dir, "d/b.txt", "b", 0o644)
	head := commitT(t, dir, "base")
	traces := map[string]string{}
	for _, name := range []string{"GIT_TRACE", "GIT_TRACE2", "GIT_TRACE2_EVENT", "GIT_TRACE2_PERF", "GIT_TRACE_PACKET", "GIT_TRACE_SETUP", "GIT_TRACE_PERFORMANCE"} {
		traces[name] = filepath.Join(dir, strings.ToLower(name)+".log")
		t.Setenv(name, traces[name])
	}
	vb, err := openT(t, dir).ValidateBase(validT(t, w("a.txt", "x", gateOf("a")), op(OpAppendFile, "d/b.txt", "c", "", "")), head, head)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := vb.Prove(); err != nil {
		t.Fatal(err)
	}
	for name, p := range traces {
		if _, err := os.Lstat(p); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("%s reached a Git child (wrote %s): %v", name, p, err)
		}
	}
}

func TestProveByteCaps(t *testing.T) {
	dir := newRepo(t, "sha1")
	writeT(t, dir, "big.bin", strings.Repeat("b", MaxFileBytes+1), 0o644)
	writeT(t, dir, "edge.bin", strings.Repeat("e", MaxFileBytes), 0o644)
	head := commitT(t, dir, "base")
	for name, ops := range map[string][]string{
		"gate read over cap":  {w("big.bin", "x", gateOf("b"))},
		"append read over":    {op(OpAppendFile, "big.bin", "x", "", "")},
		"produced over cap":   {op(OpAppendFile, "edge.bin", "x", "", "")},
		"replace grows image": {op(OpReplaceInFile, "edge.bin", "", "e", "ee")},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := proveT(t, dir, head, ops...)
			wantExit(t, err, CodeLimitExceeded, ExitPolicy)
		})
	}
	if _, err := proveT(t, dir, head, w("big.bin", "x"), op(OpReplaceInFile, "edge.bin", "", "ee", "e")); err != nil {
		t.Fatalf("an ungated overwrite only types B's blob, and a cap-sized image is allowed: %v", err)
	}

	b := NewBudget()
	if err := b.Charge(MaxTotalProofBytes); err != nil {
		t.Fatal(err)
	}
	wantExit(t, b.Charge(1), CodeLimitExceeded, ExitPolicy)
	wantExit(t, NewBudget().Charge(-1), CodeLimitExceeded, ExitPolicy)
	if b.Used() != MaxTotalProofBytes {
		t.Fatal("a refused charge must not consume the allowance")
	}
}

// F8: one shared allowance covers the captured recipe bytes, B's commit,
// every tree and blob read and every produced image; cap+1 refuses
// inside Prove.
func TestProveSharedBudgetBoundary(t *testing.T) {
	dir := newRepo(t, "sha1")
	writeT(t, dir, "a.txt", "aaaa", 0o644)
	head := commitT(t, dir, "base")
	size := func(rev string) int64 {
		n, err := strconv.ParseInt(gitT(t, dir, "cat-file", "-s", rev), 10, 64)
		if err != nil {
			t.Fatal(err)
		}
		return n
	}
	raw := []byte(recipeJSON("demo", w("a.txt", "xyz", gateOf("aaaa")), op(OpAppendFile, "a.txt", "!", "", "")))
	// recipe + commit + root tree + gated blob + "xyz" + "xyz!".
	need := int64(len(raw)) + size(head) + size(head+"^{tree}") + 4 + 3 + 4
	for _, over := range []int64{0, 1} {
		b := NewBudget()
		if err := b.Charge(MaxTotalProofBytes - need + over); err != nil {
			t.Fatal(err)
		}
		v, err := ValidateRecipe(raw, "demo", Prerequisites{}, b)
		if err != nil {
			t.Fatal(err)
		}
		vb, err := openT(t, dir).ValidateBase(v, head, head)
		if err != nil {
			t.Fatal(err)
		}
		_, err = vb.Prove()
		if over == 0 {
			if err != nil || b.Used() != MaxTotalProofBytes {
				t.Fatalf("exact allowance: used %d of %d: %v", b.Used(), MaxTotalProofBytes, err)
			}
			continue
		}
		if r := wantExit(t, err, CodeLimitExceeded, ExitPolicy); r.Op != 2 {
			t.Fatalf("cap+1 at op %d, want 2", r.Op)
		}
		if b.Used() != MaxTotalProofBytes-3 {
			t.Fatalf("used %d after refusal", b.Used())
		}
	}
}
