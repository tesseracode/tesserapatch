package cli

// ADR-013 Amendment 6, CLI rows: A6-T2 and A6-T3 (command-line arms),
// A6-T9–A6-T14 (value grammar, repetition and combination order),
// A6-T25 and A6-T32(c) (real `tpatch reconcile` commands), A6-T39
// (human placement) and A6-T46 (start order determinism).

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"

	"github.com/tesseracode/tesserapatch/internal/store"
	"github.com/tesseracode/tesserapatch/internal/workflow"
)

// a6GitCounter puts a counting git shim first on PATH. The returned func
// reports how many git processes started since the call; on Windows the
// shim is not installed and the func returns -1 (only the count is
// skipped there, never the outcome assertions).
func a6GitCounter(t *testing.T) func() int {
	t.Helper()
	if runtime.GOOS == "windows" {
		return func() int { return -1 }
	}
	realGit, err := exec.LookPath("git")
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	log := filepath.Join(dir, "calls.log")
	script := "#!/bin/sh\necho x >> '" + log + "'\nexec '" + realGit + "' \"$@\"\n"
	if err := os.WriteFile(filepath.Join(dir, "git"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	return func() int {
		b, err := os.ReadFile(log)
		if os.IsNotExist(err) {
			return 0
		}
		if err != nil {
			t.Fatal(err)
		}
		return strings.Count(string(b), "\n")
	}
}

func a6RequireNoGit(t *testing.T, count func() int) {
	t.Helper()
	if n := count(); n > 0 {
		t.Fatalf("%d git process(es) started; want none", n)
	}
}

// a6NonTpatchDir is a directory with no .tpatch anywhere above it that
// the test controls.
func a6NonTpatchDir(t *testing.T) string {
	t.Helper()
	d, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	return d
}

var a6OID40 = strings.Repeat("a", 40)

type a6LimitFlag struct {
	name    string
	ceiling int
	dflt    int
}

var a6LimitFlags = []a6LimitFlag{
	{workflow.ClosureWalkLimitFlag, workflow.ClosureWalkLimitCeiling, 1024},
	{workflow.ClosureFootprintLimitFlag, workflow.ClosureFootprintLimitCeiling, 512},
	{workflow.ClosureTouchingLimitFlag, workflow.ClosureTouchingLimitCeiling, 32},
	{workflow.ClosureExplainingPathsLimitFlag, workflow.ClosureExplainingPathsLimitCeiling, 512},
}

// a6ValueError asserts a flag-parse failure: exit 1, pflag's
// `invalid argument "<v>" for "--<flag>" flag: <msg>`, nothing on stdout
// and no Git.
func a6ValueError(t *testing.T, count func() int, flag, value, msg string, args ...string) {
	t.Helper()
	out, errOut, code := runCmdExit(args...)
	if code != 1 {
		t.Fatalf("%v: exit %d, want 1\nstderr=%s", args, code, errOut)
	}
	want := fmt.Sprintf("invalid argument %q for %q flag: %s", value, "--"+flag, msg)
	if !strings.Contains(errOut, want) {
		t.Fatalf("%v: stderr lacks %q:\n%s", args, want, errOut)
	}
	if out != "" {
		t.Fatalf("%v: stdout %q", args, out)
	}
	a6RequireNoGit(t, count)
}

// a6Exit2 asserts an exit-2 refusal with an exact error line and no Git.
func a6Exit2(t *testing.T, count func() int, msg string, args ...string) {
	t.Helper()
	out, errOut, code := runCmdExit(args...)
	if code != 2 || errOut != "error: "+msg+"\n" || out != "" {
		t.Fatalf("%v: exit %d stdout %q stderr %q; want exit 2 and %q", args, code, out, errOut, msg)
	}
	a6RequireNoGit(t, count)
}

func TestA6CLIValueGrammar(t *testing.T) {
	dir := a6NonTpatchDir(t)
	count := a6GitCounter(t)
	base := []string{"verify", "--path", dir, "--no-write"}
	aborted := func(t *testing.T, args ...string) {
		t.Helper()
		_, errOut, code := runCmdExit(args...)
		if code != 2 || !strings.HasPrefix(errOut, "error: verify aborted: ") {
			t.Fatalf("%v: exit %d stderr %q; want the store-open refusal (parse accepted)", args, code, errOut)
		}
		a6RequireNoGit(t, count)
	}
	for _, f := range a6LimitFlags {
		t.Run("A6-T9/"+f.name+"/ceiling-accepted", func(t *testing.T) {
			aborted(t, append(base, "--"+f.name, strconv.Itoa(f.ceiling), "x")...)
			aborted(t, append(base, "--"+f.name+"="+strconv.Itoa(f.ceiling), "x")...)
			aborted(t, append(base, "--"+f.name, "1", "x")...)
		})
		t.Run("A6-T9/"+f.name+"/ceiling-plus-one", func(t *testing.T) {
			v := strconv.Itoa(f.ceiling + 1)
			a6ValueError(t, count, f.name, v, fmt.Sprintf("must be a decimal integer from 1 to %d", f.ceiling),
				append(base, "--"+f.name, v, "x")...)
		})
		for _, v := range []string{"0", "-1", "+5", "010", "0x10", "1_024", "1e3", " 7", "7 ", "", "１", "٧", strings.Repeat("9", 25)} {
			t.Run(fmt.Sprintf("A6-T10/%s/%q", f.name, v), func(t *testing.T) {
				a6ValueError(t, count, f.name, v, fmt.Sprintf("must be a decimal integer from 1 to %d", f.ceiling),
					append(base, "--"+f.name+"="+v, "x")...)
			})
		}
		t.Run("A6-T11/"+f.name+"/twice", func(t *testing.T) {
			a6ValueError(t, count, f.name, "5", "may be given at most once",
				append(base, "--"+f.name, "5", "--"+f.name, "5", "x")...)
		})
	}
	t.Run("A6-T10/first-bad-flag-in-argv-order", func(t *testing.T) {
		a6ValueError(t, count, workflow.ClosureTouchingLimitFlag, "0", "must be a decimal integer from 1 to 256",
			append(base, "--closure-touching-limit=0", "--closure-walk-limit=0", "x")...)
	})
	t.Run("A6-T11/start-member-twice", func(t *testing.T) {
		a6ValueError(t, count, workflow.ClosureStartFlag, "provider="+strings.Repeat("b", 40), "member provider is named more than once",
			append(base, "--closure-start", "provider="+a6OID40, "--closure-start", "provider="+strings.Repeat("b", 40), "x")...)
	})
	t.Run("A6-T11/two-members-accepted", func(t *testing.T) {
		aborted(t, append(base, "--closure-start", "provider="+a6OID40, "--closure-start", "upgrade="+strings.Repeat("b", 64), "x")...)
	})
	t.Run("A6-T11/allow-upstream-merged-twice", func(t *testing.T) {
		a6ValueError(t, count, workflow.ClosureAllowUpstreamMergedFlag, "false", "may be given at most once",
			append(base, "--closure-allow-upstream-merged", "--closure-allow-upstream-merged=false", "x")...)
		a6ValueError(t, count, workflow.ClosureAllowUpstreamMergedFlag, "true", "may be given at most once",
			append(base, "--closure-allow-upstream-merged=true", "--closure-allow-upstream-merged", "x")...)
	})
	t.Run("A6-T3/strict-boolean-values", func(t *testing.T) {
		for _, v := range []string{"1", "0", "t", "f", "TRUE", "False", "yes", ""} {
			a6ValueError(t, count, workflow.ClosureAllowUpstreamMergedFlag, v,
				"must be true or false (use --closure-allow-upstream-merged=false)",
				append(base, "--closure-allow-upstream-merged="+v, "x")...)
		}
		aborted(t, append(base, "--closure-allow-upstream-merged=false", "x")...)
		aborted(t, append(base, "--closure-allow-upstream-merged", "x")...)
	})
	const slugMsg = "the member must be a feature slug: [a-z0-9] runs joined by single hyphens, at most 60 bytes"
	const oidMsg = "the commit must be a full 40- or 64-character lowercase hexadecimal object ID"
	const shapeMsg = "must be <member>=<commit> with exactly one '='"
	for _, c := range []struct{ name, v, msg string }{
		{"no-equals", "provider" + a6OID40, shapeMsg},
		{"two-equals", "provider=" + a6OID40 + "=x", shapeMsg},
		{"empty-member", "=" + a6OID40, slugMsg},
		{"empty-commit", "provider=", oidMsg},
		{"uppercase-member", "Provider=" + a6OID40, slugMsg},
		{"double-hyphen", "a--b=" + a6OID40, slugMsg},
		{"leading-hyphen", "-a=" + a6OID40, slugMsg},
		{"61-byte-slug", strings.Repeat("a", 61) + "=" + a6OID40, slugMsg},
		{"non-ascii-slug", "prövider=" + a6OID40, slugMsg},
		{"uppercase-hex", "provider=" + strings.Repeat("A", 40), oidMsg},
		{"7-char-prefix", "provider=" + a6OID40[:7], oidMsg},
		{"39-char-prefix", "provider=" + a6OID40[:39], oidMsg},
		{"41-chars", "provider=" + a6OID40 + "a", oidMsg},
		{"HEAD", "provider=HEAD", oidMsg},
		{"main", "provider=main", oidMsg},
		{"tag", "provider=v0.23.0", oidMsg},
		{"HEAD~1", "provider=HEAD~1", oidMsg},
	} {
		t.Run("A6-T12/"+c.name, func(t *testing.T) {
			a6ValueError(t, count, workflow.ClosureStartFlag, c.v, c.msg, append(base, "--closure-start="+c.v, "x")...)
		})
	}
	t.Run("A6-T12/60-byte-slug-and-64-char-oid-accepted", func(t *testing.T) {
		aborted(t, append(base, "--closure-start", strings.Repeat("a", 60)+"="+strings.Repeat("0", 64), "x")...)
	})
}

// A6-T13: slug shape, then --closure-start with --all, then --no-write,
// all before the store opens (a non-tpatch directory would otherwise
// report "verify aborted").
func TestA6CLICombinationOrder(t *testing.T) {
	dir := a6NonTpatchDir(t)
	count := a6GitCounter(t)
	start := "--closure-start=provider=" + a6OID40
	t.Run("A6-T13/slug-shape-first-all-with-slug", func(t *testing.T) {
		a6Exit2(t, count, "verify --all takes no slug argument", "verify", "--path", dir, "--all", start, "x")
	})
	t.Run("A6-T13/slug-shape-first-no-slug", func(t *testing.T) {
		a6Exit2(t, count, "verify requires exactly one slug (or pass --all)", "verify", "--path", dir, start)
	})
	t.Run("A6-T13/start-with-all-before-no-write", func(t *testing.T) {
		a6Exit2(t, count, workflow.ClosureStartWithAllMessage, "verify", "--path", dir, "--all", start)
		a6Exit2(t, count, workflow.ClosureStartWithAllMessage, "verify", "--path", dir, "--all", "--no-write", start)
	})
	for _, flag := range []string{
		"--closure-walk-limit=1024", "--closure-footprint-limit=512", "--closure-touching-limit=32",
		"--closure-explaining-paths-limit=512", start, "--closure-allow-upstream-merged=false",
	} {
		t.Run("A6-T13/no-write-before-store/"+strings.SplitN(flag, "=", 2)[0], func(t *testing.T) {
			a6Exit2(t, count, workflow.ClosureNoWriteMessage, "verify", "--path", dir, flag, "x")
			if !strings.HasPrefix(flag, "--closure-start") {
				a6Exit2(t, count, workflow.ClosureNoWriteMessage, "verify", "--path", dir, "--all", flag)
			}
		})
	}
	t.Run("A6-T13/default-run-unchanged", func(t *testing.T) {
		_, errOut, code := runCmdExit("verify", "--path", dir, "x")
		if code != 2 || !strings.HasPrefix(errOut, "error: verify aborted: ") {
			t.Fatalf("default run: exit %d stderr %q", code, errOut)
		}
	})
}

// A6-T14: an unknown start member refuses after the store opens, in
// sorted member order, with no Git.
func TestA6CLIUnknownStartMember(t *testing.T) {
	root := a6NonTpatchDir(t)
	if _, err := store.Init(root); err != nil {
		t.Fatal(err)
	}
	s, err := store.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.AddFeature(store.AddFeatureInput{Title: "provider", Slug: "provider", Request: "x"}); err != nil {
		t.Fatal(err)
	}
	count := a6GitCounter(t)
	t.Run("A6-T14/unknown-member", func(t *testing.T) {
		a6Exit2(t, count, "verify aborted: --closure-start names unknown feature ghost",
			"verify", "--path", root, "--no-write", "--closure-start", "ghost="+a6OID40, "provider")
	})
	t.Run("A6-T14/first-unknown-in-member-order", func(t *testing.T) {
		a6Exit2(t, count, "verify aborted: --closure-start names unknown feature alpha",
			"verify", "--path", root, "--no-write", "--closure-start", "zulu="+a6OID40, "--closure-start", "provider="+a6OID40, "--closure-start", "alpha="+a6OID40, "provider")
	})
	t.Run("A6-T14/known-member-proceeds", func(t *testing.T) {
		_, errOut, _ := runCmdExit("verify", "--path", root, "--no-write", "--closure-start", "provider="+a6OID40, "provider")
		if strings.Contains(errOut, "unknown feature") {
			t.Fatalf("a recorded member was refused: %s", errOut)
		}
		// Positive control: the zero-Git assertions above are vacuous
		// unless the counter sees the Git processes of a proceeding run.
		if count() == 0 {
			t.Fatal("git counter saw no Git process on a proceeding run")
		}
	})
}

// a6CLIDecode decodes a single verify JSON report.
func a6CLIDecode(t *testing.T, stdout string) *workflow.VerifyReport {
	t.Helper()
	var r workflow.VerifyReport
	if err := json.Unmarshal([]byte(stdout), &r); err != nil {
		t.Fatalf("verify JSON: %v\n%s", err, stdout)
	}
	return &r
}

// a6CLIWithoutVolatile strips verified_at (and, for option runs, the two
// option-run fields) so a report can be compared with another.
func a6CLIWithoutVolatile(t *testing.T, stdout string, dropOptions bool) map[string]any {
	t.Helper()
	var m map[string]any
	if err := json.Unmarshal([]byte(stdout), &m); err != nil {
		t.Fatalf("verify JSON: %v\n%s", err, stdout)
	}
	delete(m, "verified_at")
	if dropOptions {
		delete(m, "schema_version")
		delete(m, "closure_options")
	}
	return m
}

func a6CLIJSONEqual(a, b map[string]any) bool {
	x, _ := json.Marshal(a)
	y, _ := json.Marshal(b)
	return string(x) == string(y)
}

// a6CLIE1 is A5-E1 at the CLI: client's hard parent provider drifted
// through upgrade's exact landing, explained by default.
func a6CLIE1(t *testing.T) *a6CLIFx {
	t.Helper()
	fx := newA6CLIFx(t)
	fx.upgrade()
	fx.client()
	return fx
}

func TestA6CLIOptionRunShape(t *testing.T) {
	fx := a6CLIE1(t)
	defOut, _, defCode := fx.verify("--json", "--quiet", "--no-write", "client")
	if defCode != 0 {
		t.Fatalf("default run exit %d\n%s", defCode, defOut)
	}
	def := a6CLIDecode(t, defOut)
	if def.SchemaVersion != "1.4" || def.ClosureOptions != nil || strings.Contains(defOut, "closure_options") {
		t.Fatalf("default run: schema %q closure_options %v", def.SchemaVersion, def.ClosureOptions)
	}
	t.Run("A6-T2/cli-explicit-defaults", func(t *testing.T) {
		out, _, code := fx.verify("--json", "--quiet", "--no-write",
			"--closure-walk-limit=1024", "--closure-footprint-limit=512", "--closure-touching-limit=32",
			"--closure-explaining-paths-limit=512", "--closure-allow-upstream-merged=false",
			"--closure-start=provider="+fx.pLanding, "client")
		if code != 0 {
			t.Fatalf("exit %d\n%s", code, out)
		}
		r := a6CLIDecode(t, out)
		want := workflow.VerifyClosureOptions{WalkLimit: 1024, FootprintLimit: 512, TouchingLimit: 32, ExplainingPathsLimit: 512,
			WalkStarts: []workflow.VerifyClosureWalkStart{{Member: "provider", Commit: fx.pLanding}}}
		if r.SchemaVersion != "1.5" || r.ClosureOptions == nil || fmt.Sprint(*r.ClosureOptions) != fmt.Sprint(want) {
			t.Fatalf("schema %q closure_options %+v; want 1.5 and %+v", r.SchemaVersion, r.ClosureOptions, want)
		}
		if len(r.ClosureExplanations) != 1 || r.ClosureExplanations[0].DefaultStartCommit != fx.pLanding {
			t.Fatalf("explanations %+v: the explicit default start must disclose default_start_commit", r.ClosureExplanations)
		}
		// Every limit and the boolean alone: otherwise the default bytes.
		for _, flag := range []string{"--closure-walk-limit=1024", "--closure-footprint-limit=512", "--closure-touching-limit=32",
			"--closure-explaining-paths-limit=512", "--closure-allow-upstream-merged=false"} {
			out, _, code := fx.verify("--json", "--quiet", "--no-write", flag, "client")
			if code != 0 {
				t.Fatalf("%s: exit %d", flag, code)
			}
			if r := a6CLIDecode(t, out); r.SchemaVersion != "1.5" || r.ClosureOptions == nil {
				t.Fatalf("%s: not an option run: %q %+v", flag, r.SchemaVersion, r.ClosureOptions)
			}
			if !a6CLIJSONEqual(a6CLIWithoutVolatile(t, out, true), a6CLIWithoutVolatile(t, defOut, true)) {
				t.Fatalf("%s: explicit default changed the report beyond schema_version and closure_options:\n%s\n---\n%s", flag, out, defOut)
			}
		}
	})
	t.Run("A6-T3/cli-bare-false-alone", func(t *testing.T) {
		out, _, code := fx.verify("--no-write", "--closure-allow-upstream-merged=false", "client")
		if code != 0 {
			t.Fatalf("exit %d\n%s", code, out)
		}
		line := "closure options: walk-limit=1024 footprint-limit=512 touching-limit=32 explaining-paths-limit=512 upstream-merged=off starts=none"
		if lines := strings.SplitN(out, "\n", 3); len(lines) < 2 || lines[1] != line {
			t.Fatalf("human output does not carry %q as its second line:\n%s", line, out)
		}
	})
	t.Run("A6-T39/human-placement", func(t *testing.T) {
		opt := []string{"--no-write", "--closure-touching-limit=33", "client"}
		line := "closure options: walk-limit=1024 footprint-limit=512 touching-limit=33 explaining-paths-limit=512 upstream-merged=off starts=none"
		verdict := "verify client — passed"
		// normal: stdout, directly after the verdict line; nothing on stderr.
		out, errOut, code := fx.verify(opt...)
		if code != 0 || errOut != "" || !strings.HasPrefix(out, verdict+"\n"+line+"\n") || strings.Count(out, line) != 1 {
			t.Fatalf("normal: exit %d stderr %q stdout:\n%s", code, errOut, out)
		}
		// quiet: exactly the verdict line and the options line.
		out, errOut, code = fx.verify(append([]string{"--quiet"}, opt...)...)
		if code != 0 || errOut != "" || out != verdict+"\n"+line+"\n" {
			t.Fatalf("quiet: exit %d stderr %q stdout %q", code, errOut, out)
		}
		// --json: JSON on stdout, the human report (with the line) on stderr.
		out, errOut, code = fx.verify(append([]string{"--json"}, opt...)...)
		if code != 0 || strings.Contains(out, "closure options:") || !strings.HasPrefix(errOut, verdict+"\n"+line+"\n") {
			t.Fatalf("json: exit %d stdout:\n%s\nstderr:\n%s", code, out, errOut)
		}
		a6CLIDecode(t, out)
		// --json --quiet: no human text at all.
		out, errOut, code = fx.verify(append([]string{"--json", "--quiet"}, opt...)...)
		if code != 0 || errOut != "" || strings.Contains(out, "closure options:") {
			t.Fatalf("json quiet: exit %d stderr %q stdout:\n%s", code, errOut, out)
		}
		a6CLIDecode(t, out)
		// Default runs print no options line in any mode.
		for _, mode := range [][]string{{}, {"--quiet"}, {"--json"}} {
			out, errOut, _ := fx.verify(append(mode, "--no-write", "client")...)
			if strings.Contains(out+errOut, "closure options:") {
				t.Fatalf("default %v printed the options line", mode)
			}
		}
	})
	t.Run("A6-T39/all-quiet-footer", func(t *testing.T) {
		out, errOut, code := fx.verify("--all", "--quiet", "--no-write", "--closure-walk-limit=2048")
		line := "closure options: walk-limit=2048 footprint-limit=512 touching-limit=32 explaining-paths-limit=512 upstream-merged=off starts=none"
		lines := strings.Split(strings.TrimSuffix(out, "\n"), "\n")
		if code != 0 || errOut != "" || len(lines) != 2 || !strings.HasPrefix(lines[0], "verify --all: ") || lines[1] != line {
			t.Fatalf("--all --quiet: exit %d stderr %q stdout %q", code, errOut, out)
		}
		out, errOut, code = fx.verify("--all", "--json", "--quiet", "--no-write", "--closure-walk-limit=2048")
		if code != 0 || errOut != "" || strings.Contains(out, "closure options:") || !strings.Contains(out, `"schema_version": "1.1"`) {
			t.Fatalf("--all --json --quiet: exit %d stderr %q stdout:\n%s", code, errOut, out)
		}
		out, errOut, code = fx.verify("--all", "--json", "--no-write", "--closure-walk-limit=2048")
		if code != 0 || strings.Contains(out, "closure options:") || !strings.HasPrefix(errOut, "verify --all (") || strings.Split(errOut, "\n")[1] != line {
			t.Fatalf("--all --json: exit %d stderr:\n%s", code, errOut)
		}
	})
	t.Run("A6-T46/start-argv-order", func(t *testing.T) {
		a := []string{"--closure-start", "provider=" + fx.pLanding, "--closure-start", "upgrade=" + fx.uLanding}
		b := []string{"--closure-start", "upgrade=" + fx.uLanding, "--closure-start", "provider=" + fx.pLanding}
		run := func(starts []string) (string, string) {
			j, _, code := fx.verify(append(append([]string{"--json", "--quiet", "--no-write"}, starts...), "client")...)
			if code != 0 {
				t.Fatalf("exit %d\n%s", code, j)
			}
			h, _, _ := fx.verify(append(append([]string{"--no-write"}, starts...), "client")...)
			return j, h
		}
		j1, h1 := run(a)
		j2, h2 := run(b)
		if !a6CLIJSONEqual(a6CLIWithoutVolatile(t, j1, false), a6CLIWithoutVolatile(t, j2, false)) || h1 != h2 {
			t.Fatalf("argv order changed the report:\n%s\n---\n%s\n---\n%s\n---\n%s", j1, j2, h1, h2)
		}
		r := a6CLIDecode(t, j1)
		if len(r.ClosureOptions.WalkStarts) != 2 || r.ClosureOptions.WalkStarts[0].Member != "provider" || r.ClosureOptions.WalkStarts[1].Member != "upgrade" {
			t.Fatalf("walk_starts %+v: want member order", r.ClosureOptions.WalkStarts)
		}
		if !strings.Contains(h1, "starts=provider@"+fx.pLanding+",upgrade@"+fx.uLanding+"\n") {
			t.Fatalf("human line lacks member-ordered starts:\n%s", h1)
		}
	})
}

// a6CLIRequireUM asserts A6-T25's positive surface through the real
// command: passed, the landing's state, and the new advisory directly
// after R28 in the report and in human output.
func a6CLIRequireUM(t *testing.T, fx *a6CLIFx) {
	t.Helper()
	out, errOut, code := fx.verify("--json", "--quiet", "--no-write", "--closure-allow-upstream-merged", "client")
	if code != 0 {
		t.Fatalf("exit %d\n%s\n%s", code, out, errOut)
	}
	r := a6CLIDecode(t, out)
	if r.Verdict != "passed" || len(r.ClosureExplanations) != 1 || len(r.ClosureExplanations[0].Landings) != 1 {
		t.Fatalf("report %+v", r)
	}
	l := r.ClosureExplanations[0].Landings[0]
	if l.Slug != "upgrade" || l.Commit != fx.uLanding || l.State != "upstream_merged" {
		t.Fatalf("landing %+v; want upgrade@%s in state upstream_merged", l, fx.uLanding)
	}
	at := -1
	for i, a := range r.Advisories {
		if a.Code == workflow.AdvisoryExplainedByRecordedLandings {
			at = i
		}
	}
	if at < 0 || at+1 >= len(r.Advisories) || r.Advisories[at+1].Code != workflow.AdvisoryExplainedByUpstreamMergedLanding {
		t.Fatalf("advisories %+v: want %s directly after R28", r.Advisories, workflow.AdvisoryExplainedByUpstreamMergedLanding)
	}
	um := r.Advisories[at+1]
	want := "hard parent provider's historical-closure explanation uses the exact landing(s) upgrade@" + fx.uLanding +
		" of feature(s) in state upstream_merged (allowed by --closure-allow-upstream-merged); their recorded patches reproduced those commits' bytes and modes, but they are retired as upstream-merged and were not verified or replayed"
	if um.Slug != "provider" || um.Severity != "warn" || um.Message != want {
		t.Fatalf("advisory %+v; want %q", um, want)
	}
	human, _, code := fx.verify("--no-write", "--closure-allow-upstream-merged", "client")
	if code != 0 {
		t.Fatalf("human exit %d", code)
	}
	pair := "  ! [warn] " + workflow.AdvisoryExplainedByRecordedLandings + " — " + r.Advisories[at].Message + "\n" +
		"  ! [warn] " + workflow.AdvisoryExplainedByUpstreamMergedLanding + " — " + want + "\n"
	if !strings.Contains(human, pair) {
		t.Fatalf("human output lacks R28 directly followed by the advisory:\n%s", human)
	}
	// Flag off: the released explaining-state refusal.
	out, _, code = fx.verify("--json", "--quiet", "--no-write", "client")
	if code != 2 || !strings.Contains(out, "explaining-state: "+fx.uLanding+", upgrade:") {
		t.Fatalf("flag off: exit %d\n%s", code, out)
	}
}

func a6CLIStatus(t *testing.T, root, slug string) store.FeatureStatus {
	t.Helper()
	s, err := store.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	st, err := s.LoadFeatureStatus(slug)
	if err != nil {
		t.Fatal(err)
	}
	return st
}

func TestA6CLIUpstreamMergedRealCommands(t *testing.T) {
	t.Run("A6-T25/real-reconcile-upstreamed", func(t *testing.T) {
		fx := newA6CLIFx(t)
		fx.upgrade()
		pre := a6CLIGit(t, fx.root, "rev-parse", "HEAD")
		out, errOut, code := runCmdExit("reconcile", "--path", fx.root, "--upstream-ref", fx.uLanding, "upgrade")
		if code != 0 {
			t.Fatalf("reconcile exit %d\n%s\n%s", code, out, errOut)
		}
		fx.restoreParent(pre, "provider")
		st := a6CLIStatus(t, fx.root, "upgrade")
		if st.State != store.StateUpstreamMerged || st.Reconcile.Outcome != store.ReconcileUpstreamed {
			t.Fatalf("reconcile left state %q outcome %q", st.State, st.Reconcile.Outcome)
		}
		fx.commitState("chore: upgrade adopted upstream (tpatch state only)")
		fx.client()
		a6CLIRequireUM(t, fx)
	})
	t.Run("A6-T25/real-confirm-upstreamed", func(t *testing.T) {
		fx := newA6CLIFx(t)
		fx.upgrade()
		// The human review revision is appended through the store, as the
		// released review-path fixtures do (see the handback Q/A).
		review := store.ReconcileRevision{
			SchemaVersion:       store.ReconcileRevisionSchemaVersion,
			FeatureSlug:         "upgrade",
			EvidenceAttemptID:   "re_a6t25000001",
			RawReconcileVerdict: string(store.ReconcileUpstreamed),
			ReviewVerdict:       store.ReviewVerdictConfirmed,
			FinalFeatureState:   store.StateUpstreamMerged,
			ActionTaken:         store.ReconcileActionConfirmedRetired,
			ReasonCode:          "manual-review",
			ValidationRefs:      []store.ValidationRef{},
		}
		review.EntryID = store.ComputeRevisionID(review)
		if err := store.AppendReconcileRevision(fx.s, "upgrade", review); err != nil {
			t.Fatal(err)
		}
		out, errOut, code := runCmdExit("reconcile", "confirm-upstreamed", "--path", fx.root, "upgrade", "--upstream-commit", fx.uLanding)
		if code != 0 {
			t.Fatalf("confirm-upstreamed exit %d\n%s\n%s", code, out, errOut)
		}
		st := a6CLIStatus(t, fx.root, "upgrade")
		if st.State != store.StateUpstreamMerged || st.Reconcile.Outcome != store.ReconcileUpstreamed || st.Reconcile.ReviewVerdict != "confirmed-upstreamed" {
			t.Fatalf("confirm-upstreamed left state %q outcome %q verdict %q", st.State, st.Reconcile.Outcome, st.Reconcile.ReviewVerdict)
		}
		fx.commitState("chore: upgrade adopted upstream (tpatch state only)")
		fx.client()
		a6CLIRequireUM(t, fx)
	})
	t.Run("A6-T32/c-real-auto-drop-merged", func(t *testing.T) {
		fx := newA6CLIFx(t)
		cfg, err := fx.s.LoadConfig()
		if err != nil {
			t.Fatal(err)
		}
		cfg.PatchIDDetectorEnabled = true
		if err := fx.s.SaveConfig(cfg); err != nil {
			t.Fatal(err)
		}
		lock := "remote: \"origin\"\nbranch: \"main\"\ncommit: \"" + fx.pLanding + "\"\nurl: \"\"\n"
		a6CLIWrite(t, fx.root, ".tpatch/upstream.lock", lock)
		fx.commitState("chore: enable the patch-id detector")
		// upgrade's landing carries only its product diff, so its commit
		// patch-id equals the canonical patch's; the record follows.
		fx.feature("upgrade", "provider")
		fx.uLanding = fx.landProductOnly("upgrade", a6CLIProvider, a6CLIBody("UPGRADE"), a6CLISDK, a6CLIBody("SDK-UPGRADE"))
		fx.commitState("chore: record upgrade")
		// A later sdk.txt edit (outside provider's footprint) makes the
		// reverse-apply phase miss, so phase 1.5 is what matches.
		a6CLIWrite(t, fx.root, a6CLISDK, a6CLIBody("SDK-LATER"))
		fx.commitState("upstream: later sdk change")
		pre := a6CLIGit(t, fx.root, "rev-parse", "HEAD")
		out, errOut, code := runCmdExit("reconcile", "--path", fx.root, "--upstream-ref", "HEAD", "--allow-stale-lock", "--auto-drop-merged", "upgrade")
		if code != 0 {
			t.Fatalf("reconcile --auto-drop-merged exit %d\n%s\n%s", code, out, errOut)
		}
		if !strings.Contains(out, "upgrade") || !strings.Contains(out, "phase-1.5-patch-id-match") {
			t.Fatalf("reconcile did not match upgrade by patch-id:\n%s\n%s", out, errOut)
		}
		if _, err := os.Stat(filepath.Join(fx.root, ".tpatch", "features", "upgrade")); !os.IsNotExist(err) {
			t.Fatalf("auto-drop kept the feature directory (stat err %v)\n%s\n%s", err, out, errOut)
		}
		if msg := a6CLIGit(t, fx.root, "log", "-1", "--format=%B"); !strings.Contains(msg, "Tpatch-Slug: upgrade") {
			t.Fatalf("no removal commit:\n%s", msg)
		}
		fx.restoreParent(pre, "provider")
		fx.client()
		out, _, code = fx.verify("--json", "--quiet", "--no-write", "--closure-allow-upstream-merged", "client")
		r := a6CLIDecode(t, out)
		detail := "explaining-evidence: " + fx.uLanding + " names upgrade, which is not a readable recorded feature"
		if code != 2 || r.Verdict != "failed" || r.FailedAt != workflow.FailedAtParentLandingDrift || r.ParentSlug != "provider" ||
			!strings.Contains(out, detail) || len(r.ClosureExplanations) != 0 {
			t.Fatalf("exit %d verdict %q failed_at %q parent %q; want the %q refusal\n%s", code, r.Verdict, r.FailedAt, r.ParentSlug, detail, out)
		}
		for _, a := range r.Advisories {
			if a.Code == workflow.AdvisoryExplainedByUpstreamMergedLanding || a.Code == workflow.AdvisoryExplainedByRecordedLandings {
				t.Fatalf("refused run carries advisory %+v", a)
			}
		}
	})
}
