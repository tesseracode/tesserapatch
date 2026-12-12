package recipereceipt

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func gitT(t *testing.T, dir string, args ...string) string {
	t.Helper()
	out, err := gitCmd(dir, args...).CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

func gitCmd(dir string, args ...string) *exec.Cmd {
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(),
		"GIT_CONFIG_GLOBAL="+os.DevNull, "GIT_CONFIG_NOSYSTEM=1",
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

func proveT(t *testing.T, dir, base string, ops ...string) (*ProofResult, error) {
	t.Helper()
	repo, err := OpenRepo(dir)
	if err != nil {
		t.Fatalf("OpenRepo: %v", err)
	}
	r := decodeOK(t, recipeJSON("demo", ops...))
	if _, err := r.ValidateOperations(Prerequisites{}); err != nil {
		t.Fatalf("ValidateOperations: %v", err)
	}
	return repo.Prove(r, base)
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
			repo, err := OpenRepo(dir)
			if err != nil {
				t.Fatal(err)
			}
			if repo.ObjectFormat() != format || len(head) != map[string]int{"sha1": 40, "sha256": 64}[format] {
				t.Fatalf("format %s head %s", repo.ObjectFormat(), head)
			}
			if err := repo.ValidateBase(head, head); err != nil {
				t.Fatal(err)
			}
			wantCode(t, repo.ValidateBase(head[:12], head), CodeBaseAmbiguous)
			// The other format's length: too long for sha1; for sha256 a
			// 40-hex spelling is indistinguishable from an abbreviation.
			other, code := strings.Repeat("a", 64), CodeBaseInvalid
			if format == "sha256" {
				other, code = strings.Repeat("a", 40), CodeBaseAmbiguous
			}
			wantCode(t, repo.ValidateBase(other, head), code)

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
	repo, _ := OpenRepo(dir)
	bad := &Recipe{Feature: "demo", Operations: []Operation{{Type: OpWriteFile, Path: "../x", HasType: true, HasPath: true, HasContent: true}}}
	_, err := repo.Prove(bad, head)
	wantCode(t, err, CodePathUnsafe)
}

func TestProveRefusesNonRegularAndAliasedEntries(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("fixture needs unprivileged symlinks")
	}
	dir := newRepo(t, "sha1")
	writeT(t, dir, "keep.txt", "k", 0o644)
	writeT(t, dir, "LONGNA~1", "s", 0o644)
	writeT(t, dir, "a\u200cb.txt", "h", 0o644)
	if err := os.Symlink("keep.txt", filepath.Join(dir, "link")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("dir-target", filepath.Join(dir, "dlink")); err != nil {
		t.Fatal(err)
	}
	first := commitT(t, dir, "first")
	gitT(t, dir, "update-index", "--add", "--cacheinfo", "160000,"+first+",sub")
	gitT(t, dir, "commit", "-q", "-m", "gitlink") // not commitT: add -A would drop the gitlink
	head := gitT(t, dir, "rev-parse", "HEAD")
	if mode := gitT(t, dir, "ls-tree", head, "sub"); !strings.HasPrefix(mode, "160000 commit ") {
		t.Fatalf("fixture lacks a gitlink: %q", mode)
	}
	for name, ops := range map[string][]string{
		"gate on symlink":       {w("link", "x", emptyGate)},
		"write symlink":         {w("link", "x")},
		"append symlink":        {op(OpAppendFile, "link", "x", "", "")},
		"through symlink":       {w("dlink/x", "x")},
		"write gitlink":         {w("sub", "x")},
		"through gitlink":       {w("sub/x", "x", emptyGate)},
		"case alias":            {w("Keep.txt", "x")},
		"short-name alias":      {w("longname.txt", "x", emptyGate)},
		"HFS ignorable alias":   {w("ab.txt", "x")},
		"alias at intermediate": {op(OpEnsureDirectory, "KEEP.TXT/d", "", "", "")},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := proveT(t, dir, head, ops...)
			wantCode(t, err, CodeProofUnsupported)
		})
	}
	if _, err := proveT(t, dir, head, w("keep.txt", "x", gateOf("k")), w("other.txt", "o", emptyGate)); err != nil {
		t.Fatalf("exact names are not aliases: %v", err)
	}
}

func removeObject(t *testing.T, dir, oid string) {
	t.Helper()
	if err := os.Remove(filepath.Join(dir, ".git", "objects", oid[:2], oid[2:])); err != nil {
		t.Fatal(err)
	}
}

func TestProveMissingObjectIsNotAbsence(t *testing.T) {
	dir := newRepo(t, "sha1")
	writeT(t, dir, "top.txt", "t", 0o644)
	writeT(t, dir, "dir/a.txt", "a", 0o644)
	head := commitT(t, dir, "base")
	removeObject(t, dir, gitT(t, dir, "rev-parse", "HEAD:top.txt"))
	removeObject(t, dir, gitT(t, dir, "rev-parse", "HEAD:dir"))
	for name, ops := range map[string][]string{
		"gate reads missing blob":       {w("top.txt", "x", gateOf("t"))},
		"replace reads missing blob":    {op(OpReplaceInFile, "top.txt", "", "t", "u")},
		"empty gate under missing tree": {w("dir/new.txt", "x", emptyGate)},
		"write under missing tree":      {w("dir/new.txt", "x")},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := proveT(t, dir, head, ops...)
			wantCode(t, err, CodeProofUnsupported)
		})
	}
	res, err := proveT(t, dir, head, w("other.txt", "o", emptyGate), w("top.txt", "x"))
	if err != nil {
		t.Fatalf("a complete root listing still proves absence: %v", err)
	}
	if res.Gates[0].Kind != GateAbsent {
		t.Fatal(res.Gates)
	}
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
	repo, err := OpenRepo(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, ok := range [][2]string{{c1, c2}, {c2, c2}, {c1, c3}} {
		if err := repo.ValidateBase(ok[0], ok[1]); err != nil {
			t.Fatalf("%v: %v", ok, err)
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
		"side branch": {c3, CodeBaseUnreachable},
		"missing":     {strings.Repeat("0", 39) + "1", CodeHistoryUnavailable},
	} {
		t.Run(name, func(t *testing.T) {
			wantCode(t, repo.ValidateBase(c.base, c2), c.code)
		})
	}
	wantCode(t, repo.ValidateBase(c2, c1), CodeBaseUnreachable)
	if r := wantCode(t, repo.ValidateBase(c1, "nope"), CodeHistoryUnavailable); r.Exit != ExitIO {
		t.Fatal("a malformed captured HEAD is a caller error, not a policy refusal")
	}

	// Missing ancestry is never a negative answer.
	removeObject(t, dir, c1)
	wantCode(t, repo.ValidateBase(c3, c2), CodeHistoryUnavailable)
	wantCode(t, repo.ValidateBase(c1, c2), CodeHistoryUnavailable)
}

func TestOpenRepoRefusesUntrustedHistory(t *testing.T) {
	src := newRepo(t, "sha1")
	writeT(t, src, "f", "1", 0o644)
	c1 := commitT(t, src, "c1")
	writeT(t, src, "f", "2", 0o644)
	c2 := commitT(t, src, "c2")

	shallow := filepath.Join(t.TempDir(), "shallow")
	gitT(t, src, "clone", "-q", "--depth", "1", "file://"+src, shallow)
	_, err := OpenRepo(shallow)
	wantCode(t, err, CodeHistoryUnavailable)

	for name, setup := range map[string]func(dir string){
		"grafts": func(dir string) {
			writeT(t, dir, ".git/info/grafts", c2+"\n", 0o644)
		},
		"replace refs": func(dir string) { gitT(t, dir, "replace", c2, c1) },
		"promisor":     func(dir string) { gitT(t, dir, "config", "remote.origin.promisor", "true") },
		"partial filter": func(dir string) {
			gitT(t, dir, "config", "remote.origin.partialclonefilter", "blob:none")
		},
	} {
		t.Run(name, func(t *testing.T) {
			dir := filepath.Join(t.TempDir(), "clone")
			gitT(t, src, "clone", "-q", "--no-local", src, dir)
			if _, err := OpenRepo(dir); err != nil {
				t.Fatalf("full clone must open: %v", err)
			}
			setup(dir)
			_, err := OpenRepo(dir)
			wantCode(t, err, CodeHistoryUnavailable)
		})
	}

	_, err = OpenRepo(t.TempDir())
	wantCode(t, err, CodeWorkspaceUnsafe)
	if err := os.Mkdir(filepath.Join(src, "sub"), 0o755); err != nil {
		t.Fatal(err)
	}
	_, err = OpenRepo(filepath.Join(src, "sub"))
	wantCode(t, err, CodeWorkspaceUnsafe)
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
			wantCode(t, err, CodeLimitExceeded)
		})
	}
	if _, err := proveT(t, dir, head, w("big.bin", "x"), op(OpReplaceInFile, "edge.bin", "", "ee", "e")); err != nil {
		t.Fatalf("an ungated overwrite does not read B, and a cap-sized image is allowed: %v", err)
	}
	var b budget
	if err := b.add(MaxTotalProofBytes); err != nil {
		t.Fatal(err)
	}
	wantCode(t, b.add(1), CodeLimitExceeded)
}
