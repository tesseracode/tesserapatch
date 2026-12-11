package cli

// ADR-013 Amendment 6 (D58, D65 "New A6 goldens cover option runs"):
// option-run goldens through the real command, on the frozen A6.1 shapes
// of ../workflow/testdata/a6-comparator. Every case is an option run, so
// each JSON is schema 1.5 (aggregate 1.1 for --all) with
// `closure_options`, and each human report carries the closure-options
// line. The goldens were recorded from this candidate; the semantic
// assertions below keep a re-recording from silently accepting a changed
// outcome.

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

const a6OptionsGoldenDir = "testdata/a6-options"

type a6OptionsCase struct {
	name    string
	fixture string
	all     bool
	flags   []string
	exit    int
	// outcome is a substring every human form must contain.
	outcome string
}

var a6OptionsCases = []a6OptionsCase{
	{"e1-explicit-default", "a6-e1", false, []string{"--closure-walk-limit=1024"}, 0,
		"closure options: walk-limit=1024 footprint-limit=512 touching-limit=32 explaining-paths-limit=512 upstream-merged=off"},
	{"e3-walk-1025", "a6-e3", false, []string{"--closure-walk-limit=1025"}, 0, "walk-limit=1025"},
	{"e3-walk-1024", "a6-e3", false, []string{"--closure-walk-limit=1024"}, 2,
		"walk-bound: more than 1024 commits"},
	{"e6-k33-touching-33", "a6-e6-k33", false, []string{"--closure-touching-limit=33"}, 0, "touching-limit=33"},
	{"e9-upstream-merged", "a6-e9", false, []string{"--closure-allow-upstream-merged"}, 0, "upstream-merged=on"},
	{"e9-upstream-merged-false", "a6-e9", false, []string{"--closure-allow-upstream-merged=false"}, 2,
		"explaining-state:"},
	{"all-e1-explicit-default", "a6-e1", true, []string{"--closure-walk-limit=1024"}, 0, "walk-limit=1024"},
	{"all-e9-upstream-merged", "a6-e9", true, []string{"--closure-allow-upstream-merged"}, 0, "upstream-merged=on"},
}

func a6OptionsFormat(forms []a6IdentityForm) []byte {
	var b bytes.Buffer
	for _, f := range forms {
		fmt.Fprintf(&b, "$ %s\nexit %d\nstdout %d\n", strings.Join(f.argv, " "), f.exit, len(f.stdout))
		b.Write(f.stdout)
		fmt.Fprintf(&b, "\nstderr %d\n", len(f.stderr))
		b.Write(f.stderr)
		b.WriteByte('\n')
	}
	return b.Bytes()
}

// a6OptionsArgv is the three recorded forms: JSON, human, quiet.
func a6OptionsArgv(c a6OptionsCase) [][]string {
	base := []string{"verify"}
	if c.all {
		base = append(base, "--all")
	} else {
		base = append(base, "client")
	}
	base = append(base, "--no-write")
	base = append(base, c.flags...)
	with := func(extra ...string) []string { return append(append([]string{}, base...), extra...) }
	return [][]string{with("--json", "--quiet"), with(), with("--quiet")}
}

// a6OptionsRun runs every form of c on a fresh restoration and returns
// what the candidate printed, with the JSON clock blanked.
func a6OptionsRun(t *testing.T, c a6OptionsCase) []a6IdentityForm {
	t.Helper()
	archive := a6IdentityRead(t, "a6-comparator/"+c.fixture+".tar.gz")
	var forms []a6IdentityForm
	for i, argv := range a6OptionsArgv(c) {
		root := a6IdentityRestore(t, archive)
		stdout, stderr, code := runCmdExit(append([]string{"--path", root}, argv...)...)
		out := []byte(stdout)
		if i == 0 {
			out = a6IdentityJSON(t, out, "", false)
		}
		if strings.Contains(stdout, root) || strings.Contains(stderr, root) {
			t.Fatalf("%s %v prints the fixture path", c.name, argv)
		}
		forms = append(forms, a6IdentityForm{argv: argv, exit: code, stdout: out, stderr: []byte(stderr)})
	}
	return forms
}

func a6OptionsRequireSemantics(t *testing.T, c a6OptionsCase, forms []a6IdentityForm) {
	t.Helper()
	for _, f := range forms {
		if f.exit != c.exit {
			t.Errorf("%s %v exit %d want %d", c.name, f.argv, f.exit, c.exit)
		}
	}
	var m map[string]any
	if err := json.Unmarshal(forms[0].stdout, &m); err != nil {
		t.Fatalf("%s: JSON form: %v", c.name, err)
	}
	reports := []map[string]any{m}
	if c.all {
		if m["schema_version"] != "1.1" || m["closure_options"] == nil {
			t.Errorf("%s: aggregate schema_version=%v closure_options=%v want 1.1 with options", c.name, m["schema_version"], m["closure_options"])
		}
		reports = nil
		fs, _ := m["features"].([]any)
		for _, f := range fs {
			fm, _ := f.(map[string]any)
			if rm, ok := fm["report"].(map[string]any); ok {
				reports = append(reports, rm)
			}
		}
		if len(reports) == 0 {
			t.Fatalf("%s: aggregate has no reports", c.name)
		}
	}
	for _, r := range reports {
		if r["schema_version"] != "1.5" || r["closure_options"] == nil {
			t.Errorf("%s: report %v schema_version=%v closure_options=%v, want 1.5 with options",
				c.name, r["slug"], r["schema_version"], r["closure_options"])
		}
	}
	for _, f := range forms[1:] {
		if !strings.Contains(string(f.stdout), "closure options: ") {
			t.Errorf("%s %v: human output lacks the closure-options line", c.name, f.argv)
		}
	}
	if !strings.Contains(string(forms[1].stdout), c.outcome) && !strings.Contains(string(forms[0].stdout), c.outcome) {
		t.Errorf("%s: output lacks %q", c.name, c.outcome)
	}
}

func TestA6OptionRunGoldens(t *testing.T) {
	out, err := exec.Command("git", "--version").Output()
	if err != nil {
		t.Fatal(err)
	}
	host := strings.TrimSpace(string(out))
	entries, err := os.ReadDir(a6OptionsGoldenDir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != len(a6OptionsCases)+1 {
		t.Fatalf("%s has %d entries, want one golden per case plus .gitattributes", a6OptionsGoldenDir, len(entries))
	}
	for _, c := range a6OptionsCases {
		c := c
		t.Run("A6-T2/"+c.name, func(t *testing.T) {
			b, err := os.ReadFile(filepath.Join(a6OptionsGoldenDir, c.name+".golden"))
			if err != nil {
				t.Fatal(err)
			}
			want := a6IdentityParse(t, b)
			if !bytes.Equal(a6OptionsFormat(want), b) {
				t.Fatal("option-run golden does not round-trip")
			}
			a6OptionsRequireSemantics(t, c, want)
			got := a6OptionsRun(t, c)
			a6OptionsRequireSemantics(t, c, got)
			if len(got) != len(want) {
				t.Fatalf("%d forms, golden has %d", len(got), len(want))
			}
			for i := range got {
				w := want[i]
				ws := w.stdout
				if i == 0 {
					ws = a6IdentityJSON(t, ws, host, true)
				}
				if strings.Join(got[i].argv, " ") != strings.Join(w.argv, " ") || got[i].exit != w.exit ||
					!bytes.Equal(got[i].stdout, ws) || !bytes.Equal(got[i].stderr, w.stderr) {
					t.Errorf("%s %v differs from its option-run golden:\n got exit %d stdout %q stderr %q\nwant exit %d stdout %q stderr %q",
						c.name, got[i].argv, got[i].exit, got[i].stdout, got[i].stderr, w.exit, ws, w.stderr)
				}
			}
		})
	}
}
