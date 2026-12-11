package cli

// ADR-013 Amendment 6, A6-T1 at the process boundary: with no closure
// flag, the candidate CLI's stdout, stderr and exit for every non-fault
// case of the frozen v0.23.0 release corpus
// (../workflow/testdata/a6-comparator) are the released bytes. Fault
// cases need the workflow package's Git shim and run there (A6-T49).

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"encoding/json"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

const a6IdentityDir = "../workflow/testdata"

const a6IdentityRecordedGit = "git version 2.55.0"

var (
	a6IdentityClock = regexp.MustCompile(`("verified_at": )"[^"]*"`)
	a6IdentityGit   = regexp.MustCompile(`("git_version": )"[^"]*"`)
)

type a6IdentityCase struct {
	Name    string `json:"name"`
	Mode    string `json:"mode"`
	Corpus  string `json:"corpus"`
	Fixture string `json:"fixture"`
	Slug    string `json:"slug"`
	Fault   string `json:"fault"`
}

type a6IdentityForm struct {
	argv           []string
	exit           int
	stdout, stderr []byte
}

func a6IdentityRead(t *testing.T, rel string) []byte {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(a6IdentityDir, filepath.FromSlash(rel)))
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// a6IdentityParse reads the comparator golden framing strictly: every
// block is "$ argv", "exit N", "stdout LEN", bytes, "stderr LEN", bytes.
func a6IdentityParse(t *testing.T, b []byte) []a6IdentityForm {
	t.Helper()
	rest := b
	line := func() string {
		i := bytes.IndexByte(rest, '\n')
		if i < 0 {
			t.Fatal("truncated comparator golden")
		}
		s := string(rest[:i])
		rest = rest[i+1:]
		return s
	}
	num := func(prefix string) int {
		s, ok := strings.CutPrefix(line(), prefix+" ")
		n, err := strconv.Atoi(s)
		if !ok || err != nil || n < 0 || strconv.Itoa(n) != s {
			t.Fatalf("invalid comparator golden %s line", prefix)
		}
		return n
	}
	chunk := func(n int) []byte {
		if len(rest) < n+1 || rest[n] != '\n' {
			t.Fatal("comparator golden stream length mismatch")
		}
		out := rest[:n:n]
		rest = rest[n+1:]
		return out
	}
	var forms []a6IdentityForm
	for len(rest) > 0 {
		argv, ok := strings.CutPrefix(line(), "$ ")
		if !ok {
			t.Fatal("comparator golden block does not start with $")
		}
		f := a6IdentityForm{argv: strings.Split(argv, " "), exit: num("exit")}
		f.stdout = chunk(num("stdout"))
		f.stderr = chunk(num("stderr"))
		forms = append(forms, f)
	}
	return forms
}

func a6IdentityRestore(t *testing.T, archive []byte) string {
	t.Helper()
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	z, err := gzip.NewReader(bytes.NewReader(archive))
	if err != nil {
		t.Fatal(err)
	}
	tr := tar.NewReader(z)
	for {
		h, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		name := strings.TrimSuffix(h.Name, "/")
		if !filepath.IsLocal(filepath.FromSlash(name)) || strings.ContainsAny(name, "\\:") {
			t.Fatalf("unsafe frozen fixture path %q", h.Name)
		}
		path := filepath.Join(root, filepath.FromSlash(name))
		switch h.Typeflag {
		case tar.TypeDir:
			if err := os.MkdirAll(path, 0o755); err != nil {
				t.Fatal(err)
			}
		case tar.TypeReg:
			if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
				t.Fatal(err)
			}
			b, err := io.ReadAll(io.LimitReader(tr, 32<<20))
			if err != nil || int64(len(b)) != h.Size {
				t.Fatalf("read fixture member %s: %v", h.Name, err)
			}
			if err := os.WriteFile(path, b, 0o644); err != nil {
				t.Fatal(err)
			}
		default:
			t.Fatalf("fixture is not portable regular-file data: %s", h.Name)
		}
	}
	return root
}

// a6IdentityJSON blanks the clock and, in expected bytes only, replaces
// the reference host's Git version with this host's (U16-97).
func a6IdentityJSON(t *testing.T, b []byte, host string, expected bool) []byte {
	t.Helper()
	if !json.Valid(b) {
		t.Fatalf("not a JSON report: %s", b)
	}
	b = a6IdentityClock.ReplaceAll(b, []byte(`${1}""`))
	if !expected {
		return b
	}
	if len(a6IdentityGit.FindAll(b, -1)) != bytes.Count(b, []byte(`"git_version": "`+a6IdentityRecordedGit+`"`)) {
		t.Fatalf("golden carries a git_version other than %q", a6IdentityRecordedGit)
	}
	quoted, _ := json.Marshal(host)
	return a6IdentityGit.ReplaceAllLiteral(b, append([]byte(`"git_version": `), quoted...))
}

func TestA6T1DefaultIdentityCLI(t *testing.T) {
	var cases []a6IdentityCase
	if err := json.Unmarshal(a6IdentityRead(t, "a6-comparator/cases.json"), &cases); err != nil {
		t.Fatal(err)
	}
	out, err := exec.Command("git", "--version").Output()
	if err != nil {
		t.Fatal(err)
	}
	host := strings.TrimSpace(string(out))
	ran := 0
	for _, c := range cases {
		if c.Fault != "" {
			continue
		}
		c := c
		t.Run("A6-T1/"+c.Name, func(t *testing.T) {
			archive := a6IdentityRead(t, c.Corpus+"-comparator/"+c.Fixture+".tar.gz")
			forms := a6IdentityParse(t, a6IdentityRead(t, "a6-comparator/"+c.Name+".golden"))
			if len(forms) < 3 || forms[0].argv[0] != "verify" {
				t.Fatalf("%s: unexpected golden shape", c.Name)
			}
			for _, f := range forms {
				for _, a := range f.argv {
					if strings.HasPrefix(a, "--closure-") {
						t.Fatalf("%s: release form carries a closure flag: %v", c.Name, f.argv)
					}
				}
				root := a6IdentityRestore(t, archive)
				stdout, stderr, code := runCmdExit(append([]string{"--path", root}, f.argv...)...)
				gotOut, wantOut := []byte(stdout), f.stdout
				if bytes.Contains([]byte(strings.Join(f.argv, " ")), []byte("--json")) {
					gotOut = a6IdentityJSON(t, gotOut, host, false)
					wantOut = a6IdentityJSON(t, wantOut, host, true)
				}
				if code != f.exit || !bytes.Equal(gotOut, wantOut) || stderr != string(f.stderr) {
					t.Errorf("%s %v differs from v0.23.0:\n got exit %d stdout %q stderr %q\nwant exit %d stdout %q stderr %q",
						c.Name, f.argv, code, gotOut, stderr, f.exit, wantOut, f.stderr)
				}
			}
		})
		ran++
	}
	if ran != 43 {
		t.Fatalf("ran %d non-fault release cases, want 43", ran)
	}
}
