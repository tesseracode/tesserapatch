//go:build (linux && !android) || (darwin && !ios)

package cli

import (
	"bytes"
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// GH #25 A3 (ADR-013 D56): the native Windows evidence step. These guards
// pin the step exactly, then execute the extracted step script against
// synthetic `go test -v` logs and manifests through a fake `go`, so each
// per-leaf check is shown to reject what it must reject. The manifest's
// content (which leaves are required) is guarded with the A3 tests in
// internal/workflow; this file guards the CI step that consumes it.

const (
	a3WindowsCIStep     = "Test (Windows GH #25 A3 native leaves — blocking)"
	a3WindowsCICommand  = "go test -count=1 -v -timeout 40m -run '^TestA5Windows' ./internal/workflow"
	a3WindowsCIManifest = "internal/workflow/testdata/a5-windows-leaves.txt"
	a3WindowsCITopLevel = "TestA5Windows"
	// a3WindowsInventoryStep is the GH #17 allowed-failure inventory. Its
	// exact command names TestA5Windows only to skip it (U16-118).
	a3WindowsInventoryStep = "Test (Windows full suite — allowed to fail, owned by GH #17)"
)

const a3WindowsCIScript = `set -euo pipefail
manifest="internal/workflow/testdata/a5-windows-leaves.txt"
log="${RUNNER_TEMP}/a5-windows-leaves.log"
if [ ! -s "$manifest" ]; then
  echo "::error::${manifest} is missing or empty"
  exit 1
fi
go test -count=1 -v -timeout 40m -run '^TestA5Windows' ./internal/workflow 2>&1 | tee "$log"
LC_ALL=C awk -v manifest="$manifest" '
  function fail(message) {
    print "::error::" message
    failures++
  }
  BEGIN {
    entry_re = "^TestA5Windows(/[A-Za-z0-9._-]+)+$"
    section = ""
    while ((status = (getline line < manifest)) > 0) {
      sub(/\r$/, "", line)
      if (line ~ /^[ \t]*$/ || substr(line, 1, 1) == "#") {
        continue
      }
      if (line == "[required]") {
        required_headers++
        if (required_headers > 1 || optional_headers > 0) {
          fail("manifest [required] header is repeated or misplaced")
        }
        section = "required"
        continue
      }
      if (line == "[optional]") {
        optional_headers++
        if (optional_headers > 1 || required_headers == 0) {
          fail("manifest [optional] header is repeated or misplaced")
        }
        section = "optional"
        continue
      }
      if (section == "") {
        fail("manifest line precedes [required]: " line)
        continue
      }
      if (line !~ entry_re) {
        fail("manifest entry is malformed: " line)
        continue
      }
      if (line in kind) {
        fail("manifest entry is duplicated: " line)
        continue
      }
      kind[line] = section
      entries++
      order[entries] = line
      if (section == "required") {
        required_entries++
      }
    }
    if (status < 0) {
      fail("cannot read manifest " manifest)
    }
    close(manifest)
    if (required_headers != 1 || optional_headers != 1) {
      fail("manifest needs one [required] header and then one [optional] header")
    }
    if (required_entries == 0) {
      fail("manifest [required] section is empty")
    }
    for (i = 1; i <= entries; i++) {
      for (j = 1; j <= entries; j++) {
        if (index(order[j], order[i] "/") == 1) {
          fail("manifest entry " order[i] " is a parent of " order[j])
        }
      }
    }
  }
  {
    sub(/\r$/, "")
    if (index($0, "--- FAIL:") > 0) {
      fail("go test reported a failure: " $0)
    }
    text = $0
    sub(/^[ \t]+/, "", text)
    fields = split(text, f, " ")
    if (f[1] != "---" || (f[2] != "PASS:" && f[2] != "SKIP:" && f[2] != "FAIL:")) {
      next
    }
    result = substr(f[2], 1, 4)
    name = f[3]
    if (name != "TestA5Windows" && index(name, "TestA5Windows/") != 1) {
      if (index(name, "TestA5Windows") == 1) {
        fail("unexpected top-level test " name)
      }
      next
    }
    seen[result, name]++
    if (fields == 4 && f[4] ~ /^[(][0-9]+[.][0-9]+s[)]$/ && text == "--- " f[2] " " name " " f[4]) {
      exact[result, name]++
    }
    if (name != "TestA5Windows") {
      reported[name] = 1
    }
  }
  END {
    if (seen["PASS", "TestA5Windows"] != 1 || exact["PASS", "TestA5Windows"] != 1) {
      fail("TestA5Windows did not PASS exactly once")
    }
    for (i = 1; i <= entries; i++) {
      name = order[i]
      if (kind[name] == "required") {
        if (seen["PASS", name] != 1 || exact["PASS", name] != 1) {
          fail("required leaf " name " did not PASS exactly once")
        }
        if (seen["SKIP", name] + seen["FAIL", name] > 0) {
          fail("required leaf " name " was skipped or failed")
        }
      } else {
        if (seen["PASS", name] + seen["SKIP", name] != 1 || exact["PASS", name] + exact["SKIP", name] != 1) {
          fail("optional leaf " name " did not PASS or SKIP exactly once")
        }
        if (seen["FAIL", name] > 0) {
          fail("optional leaf " name " failed")
        }
      }
    }
    leaves = 0
    for (name in reported) {
      leaf = 1
      for (other in reported) {
        if (index(other, name "/") == 1) {
          leaf = 0
        }
      }
      if (leaf == 0) {
        if (name in kind) {
          fail("manifest entry " name " is not a leaf")
        }
        continue
      }
      leaves++
      if (!(name in kind)) {
        fail("leaf " name " is not in the manifest")
      }
    }
    if (leaves != entries) {
      fail("leaf count " leaves " does not equal manifest count " entries)
    }
    if (failures > 0) {
      exit 1
    }
    print "verified " entries " A3 Windows leaves (" required_entries " required) from " manifest
  }
' "$log"`

// a3ValidateWindowsCIStep requires the A3 step to be the exact blocking
// step of the Windows leg of the `test` matrix job, and the only step in
// the workflow that runs the A3 selector or reads its manifest.
func a3ValidateWindowsCIStep(workflow string) error {
	if err := validateS7CIFullSuiteTimeouts(workflow); err != nil {
		return fmt.Errorf("existing CI contracts changed: %w", err)
	}
	steps, err := parseS7CITimeoutSteps(workflow)
	if err != nil {
		return err
	}
	var found []s7CITimeoutStep
	for _, step := range steps {
		if step.name == a3WindowsCIStep {
			found = append(found, step)
		}
	}
	mentions, err := a3CountSelectorSteps(steps)
	if err != nil {
		return err
	}
	if len(found) != 1 {
		return fmt.Errorf("A3 native Windows step count = %d, want exactly one", len(found))
	}
	if mentions != 1 {
		return fmt.Errorf("steps running the A3 selector or reading its manifest = %d, want exactly one", mentions)
	}
	step := found[0]
	keys := map[string]int{"name": 1, "if": 1, "shell": 1, "env": 1, "run": 1}
	environment := map[string]string{
		"BASH_ENV": "/dev/null", "GOFLAGS": "", "GOENV": "off",
		"GOMAXPROCS": "1", "GOMEMLIMIT": "3GiB",
	}
	if step.job != "test" {
		return fmt.Errorf("A3 native Windows step belongs to job %q, want test", step.job)
	}
	if step.condition != "runner.os == 'Windows'" || step.continueOnError != "" {
		return errors.New("A3 native Windows step is not an unconditional blocking Windows step")
	}
	if step.shell != "bash" || step.runStyle != "|" ||
		!maps.Equal(step.keys, keys) || !maps.Equal(step.environment, environment) {
		return errors.New("A3 native Windows step keys, shell or hardened environment changed")
	}
	if strings.TrimSpace(step.run) != a3WindowsCIScript {
		return errors.New("A3 native Windows selector, manifest path or per-leaf verification changed")
	}
	invocations, err := parseS7ShellInvocations(step.run)
	if err != nil {
		return err
	}
	goTests := 0
	for _, argv := range invocations {
		if args, ok := s7GoTestArgs(argv); ok {
			goTests++
			// The S7 tokenizer ends `2>&1` at the `&`, leaving `2>`.
			args = slices.Clone(args)
			if len(args) > 0 && args[len(args)-1] == "2>" {
				args = args[:len(args)-1]
			}
			want := []string{"-count=1", "-v", "-timeout", "40m", "-run", "^TestA5Windows", "./internal/workflow"}
			if strings.Join(args, "\x00") != strings.Join(want, "\x00") {
				return fmt.Errorf("A3 native Windows go test argv = %q, want %q", args, want)
			}
		}
	}
	if goTests != 1 {
		return fmt.Errorf("A3 native Windows step runs %d go test commands, want exactly one", goTests)
	}
	return nil
}

// a3CountSelectorSteps counts the steps that name the A3 top-level test
// or read its manifest. Check the inventory independently of the S7 pin:
// changing that pin and the workflow together must not widen the skip.
func a3CountSelectorSteps(steps []s7CITimeoutStep) (int, error) {
	mentions := 0
	inventory := false
	for _, step := range steps {
		if step.name == a3WindowsInventoryStep {
			if inventory || step.job != "test" || step.condition != "runner.os == 'Windows'" || step.continueOnError != "true" {
				return 0, errors.New("expected one advisory Windows inventory in the test job")
			}
			inventory = true
			want := "go test ./... -count=1 -timeout 40m -skip '^" + a3WindowsCITopLevel + "$'"
			if strings.TrimSpace(step.run) != want {
				return 0, fmt.Errorf("GH #17 inventory must skip exactly %s and use no other filters", a3WindowsCITopLevel)
			}
			continue
		}
		if strings.Contains(step.run, a3WindowsCITopLevel) || strings.Contains(step.run, a3WindowsCIManifest) {
			mentions++
		}
		if step.job == "test" && step.name != a3WindowsCIStep && step.condition != "runner.os != 'Windows'" {
			// A package-wide run or a shorter -run expression can select
			// the test without mentioning its name.
			n, err := a3CountTopLevelSelections(step.run, a3WindowsCITopLevel)
			if err != nil {
				return 0, fmt.Errorf("Windows selection in %q: %w", step.name, err)
			}
			if n != 0 {
				return 0, fmt.Errorf("step %q also selects %s", step.name, a3WindowsCITopLevel)
			}
		}
	}
	if !inventory {
		return 0, errors.New("missing GH #17 Windows inventory")
	}
	return mentions, nil
}

// The inventory skip is module-wide, but the blocking Windows step runs
// only internal/workflow. A second package must not quietly lose coverage.
func a3ValidateInventoryOwner(root string) error {
	var owners []string
	err := walkRootModuleTestFiles(root, func(path string, content []byte) error {
		if !bytes.Contains(content, []byte(a3WindowsCITopLevel)) {
			return nil
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		// The ./... wildcard does not include fixture, vendored or
		// hidden packages. Go also ignores files starting with . or _.
		for _, part := range strings.Split(filepath.ToSlash(rel), "/") {
			if part == "testdata" || part == "vendor" || strings.HasPrefix(part, ".") || strings.HasPrefix(part, "_") {
				return nil
			}
		}
		f, err := parser.ParseFile(token.NewFileSet(), path, content, parser.SkipObjectResolution)
		if err != nil {
			return err
		}
		for _, decl := range f.Decls {
			if fn, ok := decl.(*ast.FuncDecl); ok && fn.Recv == nil && fn.Name.Name == a3WindowsCITopLevel {
				owners = append(owners, filepath.ToSlash(filepath.Dir(rel)))
			}
		}
		return nil
	})
	if err != nil {
		return err
	}
	if !slices.Equal(owners, []string{a3WorkflowPackage}) {
		return fmt.Errorf("owners of %s = %q, want only %s", a3WindowsCITopLevel, owners, a3WorkflowPackage)
	}
	return nil
}

// a3CountTopLevelSelections counts the `go test` invocations that both
// cover the workflow package and select the top-level test name. Flags
// may use the separate or `=` form, one or two dashes and the `test.`
// prefix; the last -run/-skip wins, as in the testing package; `-c`
// compiles without running and selects nothing. Unknown
// flags, unclassifiable package patterns and subtest patterns fail closed.
func a3CountTopLevelSelections(script, name string) (int, error) {
	invocations, err := parseS7ShellInvocations(script)
	if err != nil {
		return 0, err
	}
	count := 0
	for _, argv := range invocations {
		args, ok := s7GoTestArgs(argv)
		if !ok {
			continue
		}
		// parseS7ShellInvocations leaves a final "2>" for "2>&1 | tee".
		if len(args) > 0 && args[len(args)-1] == "2>" {
			args = args[:len(args)-1]
		}
		covers, compileOnly := false, false
		run, skip := "", ""
		for index := 0; index < len(args); index++ {
			arg := args[index]
			if !strings.HasPrefix(arg, "-") || arg == "-" {
				packageCovers, err := a3PatternCoversWorkflow(arg)
				if err != nil {
					return 0, fmt.Errorf("%v in %q", err, argv)
				}
				covers = covers || packageCovers
				continue
			}
			if arg == "--" {
				return 0, fmt.Errorf("go test argument terminator is unsupported by this guard: %q", argv)
			}
			flag, value, inline := strings.Cut(strings.TrimPrefix(strings.TrimPrefix(arg, "-"), "-"), "=")
			flag = strings.TrimPrefix(flag, "test.")
			switch {
			case flag == "c":
				compileOnly = true
				continue
			case a3GoTestBoolFlags[flag]:
				continue
			case a3GoTestValueFlags[flag]:
			default:
				return 0, fmt.Errorf("go test flag %q is unsupported by this guard in %q", arg, argv)
			}
			if !inline {
				if index+1 >= len(args) {
					return 0, fmt.Errorf("%s has no value in %q", arg, argv)
				}
				index++
				value = args[index]
			}
			if flag != "run" && flag != "skip" {
				continue
			}
			if strings.Contains(value, "/") {
				return 0, fmt.Errorf("subtest pattern %q is unsupported by this guard", value)
			}
			if _, err := regexp.Compile(value); err != nil {
				return 0, err
			}
			if flag == "run" {
				run = value
			} else {
				skip = value
			}
		}
		if !covers || compileOnly {
			continue
		}
		if !regexp.MustCompile(run).MatchString(name) {
			continue
		}
		if skip != "" && regexp.MustCompile(skip).MatchString(name) {
			continue
		}
		count++
	}
	return count, nil
}

var a3GoTestBoolFlags = map[string]bool{
	"v": true, "race": true, "short": true, "failfast": true, "json": true,
	"cover": true, "x": true, "n": true, "a": true, "trimpath": true,
}

var a3GoTestValueFlags = map[string]bool{
	"run": true, "skip": true, "count": true, "timeout": true, "p": true,
	"parallel": true, "cpu": true, "tags": true, "coverpkg": true,
	"covermode": true, "coverprofile": true, "shuffle": true, "vet": true,
	"o": true, "exec": true, "mod": true, "list": true, "bench": true,
	"benchtime": true,
}

const a3WorkflowPackage = "internal/workflow"

// a3PatternCoversWorkflow reports whether one `go test` package pattern
// includes the workflow package. Patterns with `...` anywhere other than
// a whole trailing element fail closed.
func a3PatternCoversWorkflow(pattern string) (bool, error) {
	p := pattern
	switch {
	case p == "." || p == "./":
		return false, nil
	case strings.HasPrefix(p, "./"):
		p = strings.TrimPrefix(p, "./")
	case p == "github.com/tesseracode/tesserapatch":
		return false, nil
	case strings.HasPrefix(p, "github.com/tesseracode/tesserapatch/"):
		p = strings.TrimPrefix(p, "github.com/tesseracode/tesserapatch/")
	case p == "all" || p == "github.com/tesseracode/tesserapatch/...":
		return true, nil
	default:
		return false, fmt.Errorf("package pattern %q is unsupported by this guard", pattern)
	}
	if p == "..." {
		return true, nil
	}
	prefix, wildcard := strings.CutSuffix(p, "/...")
	if strings.Contains(prefix, "...") || strings.Contains(prefix, "..") ||
		strings.HasPrefix(prefix, "/") || prefix == "" {
		return false, fmt.Errorf("package pattern %q is unsupported by this guard", pattern)
	}
	if wildcard {
		return prefix == a3WorkflowPackage || strings.HasPrefix(a3WorkflowPackage, prefix+"/"), nil
	}
	return p == a3WorkflowPackage, nil
}

// a3ValidateNonWindowsSelection requires Ubuntu and macOS to run
// TestA5Windows in exactly one blocking all-package invocation, in CI and
// in the wave-close serial partition.
func a3ValidateNonWindowsSelection(workflow, shards string) error {
	steps, err := parseS7CITimeoutSteps(workflow)
	if err != nil {
		return err
	}
	ciCount := 0
	for _, step := range steps {
		if step.job != "test" || step.condition != "runner.os != 'Windows'" ||
			step.continueOnError != "" {
			continue
		}
		count, err := a3CountTopLevelSelections(step.run, a3WindowsCITopLevel)
		if err != nil {
			return err
		}
		ciCount += count
	}
	if ciCount != 1 {
		return fmt.Errorf("blocking non-Windows CI invocations selecting %s = %d, want exactly one",
			a3WindowsCITopLevel, ciCount)
	}
	shardCount, err := a3CountTopLevelSelections(shards, a3WindowsCITopLevel)
	if err != nil {
		return err
	}
	if shardCount != 1 {
		return fmt.Errorf("wave-close shards selecting %s = %d, want exactly one",
			a3WindowsCITopLevel, shardCount)
	}
	return nil
}

type a3WindowsCIScenario struct {
	name     string
	manifest string
	absent   bool
	log      string
	goExit   int
	pass     bool
	want     []string
}

const a3WindowsCIGoodManifest = `# A3 native Windows leaves (synthetic)
[required]
TestA5Windows/T85/glob.a
TestA5Windows/T85/glob-b
TestA5Windows/T122/real_replace

[optional]
TestA5Windows/T121/symlink
TestA5Windows/T121/junction
`

const a3WindowsCIGoodLog = `=== RUN   TestA5Windows
=== RUN   TestA5Windows/T85
=== RUN   TestA5Windows/T85/glob.a
=== RUN   TestA5Windows/T85/glob-b
=== RUN   TestA5Windows/T122
=== RUN   TestA5Windows/T122/real_replace
=== RUN   TestA5Windows/T121
=== RUN   TestA5Windows/T121/symlink
    a5_windows_test.go:12: symlink privilege unavailable
=== RUN   TestA5Windows/T121/junction
--- PASS: TestA5Windows (0.12s)
    --- PASS: TestA5Windows/T85 (0.01s)
        --- PASS: TestA5Windows/T85/glob.a (0.00s)
        --- PASS: TestA5Windows/T85/glob-b (0.00s)
    --- PASS: TestA5Windows/T122 (0.02s)
        --- PASS: TestA5Windows/T122/real_replace (0.01s)
    --- PASS: TestA5Windows/T121 (0.00s)
        --- SKIP: TestA5Windows/T121/symlink (0.00s)
        --- PASS: TestA5Windows/T121/junction (0.00s)
PASS
ok  	github.com/tesseracode/tesserapatch/internal/workflow	0.456s
`

func a3WindowsCIScenarios(t *testing.T) []a3WindowsCIScenario {
	t.Helper()
	edit := func(source, from, to string) string {
		t.Helper()
		if !strings.Contains(source, from) {
			t.Fatalf("scenario edit anchor %q is missing", from)
		}
		return strings.Replace(source, from, to, 1)
	}
	const (
		manifest = a3WindowsCIGoodManifest
		log      = a3WindowsCIGoodLog
		globB    = "        --- PASS: TestA5Windows/T85/glob-b (0.00s)\n"
		junction = "        --- PASS: TestA5Windows/T121/junction (0.00s)\n"
		symlink  = "        --- SKIP: TestA5Windows/T121/symlink (0.00s)\n"
		real     = "        --- PASS: TestA5Windows/T122/real_replace (0.01s)\n"
		top      = "--- PASS: TestA5Windows (0.12s)\n"
	)
	allPass := edit(log, symlink, "        --- PASS: TestA5Windows/T121/symlink (0.00s)\n")
	requiredOnly := edit(edit(allPass, junction, ""), "        --- PASS: TestA5Windows/T121/symlink (0.00s)\n", "")
	requiredOnly = edit(requiredOnly, "    --- PASS: TestA5Windows/T121 (0.00s)\n", "")
	verified := "verified 5 A3 Windows leaves (3 required)"
	globBRequired := "required leaf TestA5Windows/T85/glob-b did not PASS exactly once"
	return []a3WindowsCIScenario{
		{name: "good", manifest: manifest, log: log, pass: true, want: []string{verified}},
		{name: "crlf-manifest-and-log", manifest: strings.ReplaceAll(manifest, "\n", "\r\n"),
			log: strings.ReplaceAll(log, "\n", "\r\n"), pass: true, want: []string{verified}},
		{name: "optional-all-skip", manifest: manifest,
			log:  edit(log, junction, "        --- SKIP: TestA5Windows/T121/junction (0.00s)\n"),
			pass: true, want: []string{verified}},
		{name: "optional-all-pass", manifest: manifest, log: allPass, pass: true, want: []string{verified}},
		{name: "missing-required-pass", manifest: manifest, log: edit(log, globB, ""),
			want: []string{globBRequired, "leaf count 4 does not equal manifest count 5"}},
		{name: "duplicate-required-pass", manifest: manifest, log: log + globB, want: []string{globBRequired}},
		{name: "required-pass-without-duration", manifest: manifest,
			log: edit(log, globB, "        --- PASS: TestA5Windows/T85/glob-b\n"), want: []string{globBRequired}},
		{name: "required-pass-bad-duration", manifest: manifest,
			log: edit(log, globB, "        --- PASS: TestA5Windows/T85/glob-b (0.00)\n"), want: []string{globBRequired}},
		{name: "required-pass-trailing-text", manifest: manifest,
			log: edit(log, globB, "        --- PASS: TestA5Windows/T85/glob-b (0.00s) extra\n"), want: []string{globBRequired}},
		{name: "required-pass-double-space", manifest: manifest,
			log: edit(log, globB, "        --- PASS:  TestA5Windows/T85/glob-b (0.00s)\n"), want: []string{globBRequired}},
		{name: "required-pass-prefix-name", manifest: manifest,
			log:  edit(log, globB, "        --- PASS: TestA5Windows/T85/glob-bb (0.00s)\n"),
			want: []string{globBRequired, "leaf TestA5Windows/T85/glob-bb is not in the manifest"}},
		{name: "required-pass-dot-is-literal", manifest: manifest,
			log:  edit(log, "--- PASS: TestA5Windows/T85/glob.a ", "--- PASS: TestA5Windows/T85/globXa "),
			want: []string{"required leaf TestA5Windows/T85/glob.a did not PASS exactly once"}},
		{name: "required-skip", manifest: manifest,
			log:  edit(log, globB, "        --- SKIP: TestA5Windows/T85/glob-b (0.00s)\n"),
			want: []string{"required leaf TestA5Windows/T85/glob-b was skipped or failed"}},
		{name: "required-pass-and-skip", manifest: manifest,
			log:  log + "        --- SKIP: TestA5Windows/T85/glob-b (0.00s)\n",
			want: []string{"required leaf TestA5Windows/T85/glob-b was skipped or failed"}},
		{name: "required-fail-exit-zero", manifest: manifest,
			log:  edit(log, globB, "        --- FAIL: TestA5Windows/T85/glob-b (0.00s)\n"),
			want: []string{"go test reported a failure", "required leaf TestA5Windows/T85/glob-b was skipped or failed"}},
		{name: "unrelated-fail-exit-zero", manifest: manifest, log: log + "--- FAIL: TestUnrelated (0.00s)\n",
			want: []string{"go test reported a failure: --- FAIL: TestUnrelated (0.00s)"}},
		{name: "optional-fail-exit-zero", manifest: manifest,
			log:  edit(log, symlink, "        --- FAIL: TestA5Windows/T121/symlink (0.00s)\n"),
			want: []string{"optional leaf TestA5Windows/T121/symlink failed"}},
		{name: "optional-missing", manifest: manifest, log: edit(log, junction, ""),
			want: []string{"optional leaf TestA5Windows/T121/junction did not PASS or SKIP exactly once"}},
		{name: "optional-pass-and-skip", manifest: manifest,
			log:  log + "        --- SKIP: TestA5Windows/T121/junction (0.00s)\n",
			want: []string{"optional leaf TestA5Windows/T121/junction did not PASS or SKIP exactly once"}},
		{name: "extra-unlisted-leaf", manifest: manifest,
			log: log + "        --- PASS: TestA5Windows/T85/glob-c (0.00s)\n",
			want: []string{"leaf TestA5Windows/T85/glob-c is not in the manifest",
				"leaf count 6 does not equal manifest count 5"}},
		{name: "optional-cannot-satisfy-required",
			manifest: edit(manifest, "TestA5Windows/T121/junction\n", "TestA5Windows/T122/injected_replace\n"),
			log: edit(edit(log, junction, ""), real,
				"        --- PASS: TestA5Windows/T122/injected_replace (0.00s)\n"),
			want: []string{"required leaf TestA5Windows/T122/real_replace did not PASS exactly once"}},
		{name: "manifest-entry-in-both-sections", manifest: manifest + "TestA5Windows/T122/real_replace\n",
			log: log, want: []string{"manifest entry is duplicated: TestA5Windows/T122/real_replace"}},
		{name: "manifest-duplicate-required-entry",
			manifest: edit(manifest, "[required]\n", "[required]\nTestA5Windows/T85/glob.a\n"),
			log:      log, want: []string{"manifest entry is duplicated: TestA5Windows/T85/glob.a"}},
		{name: "manifest-parent-entry-not-leaf",
			manifest: edit(edit(manifest, "TestA5Windows/T121/junction\n", ""),
				"TestA5Windows/T121/symlink\n", "TestA5Windows/T121\n"),
			log: log, want: []string{"manifest entry TestA5Windows/T121 is not a leaf"}},
		{name: "manifest-parent-of-entry", manifest: manifest + "TestA5Windows/T85\n", log: log,
			want: []string{"manifest entry TestA5Windows/T85 is a parent of TestA5Windows/T85/glob.a"}},
		{name: "manifest-no-required-header", manifest: edit(manifest, "[required]\n", ""), log: log,
			want: []string{"manifest line precedes [required]: TestA5Windows/T85/glob.a"}},
		{name: "manifest-two-required-headers", manifest: "[required]\n" + manifest, log: log,
			want: []string{"manifest [required] header is repeated or misplaced"}},
		{name: "manifest-optional-first",
			manifest: "[optional]\n" + edit(manifest, "[optional]\n", ""), log: allPass,
			want: []string{"manifest [optional] header is repeated or misplaced"}},
		{name: "manifest-no-optional-header", manifest: edit(manifest, "[optional]\n", ""), log: allPass,
			want: []string{"manifest needs one [required] header and then one [optional] header"}},
		{name: "manifest-two-optional-headers", manifest: manifest + "[optional]\n", log: log,
			want: []string{"manifest [optional] header is repeated or misplaced"}},
		{name: "manifest-empty-required",
			manifest: "[required]\n[optional]\nTestA5Windows/T122/real_replace\n",
			log: edit(edit(edit(requiredOnly, "        --- PASS: TestA5Windows/T85/glob.a (0.00s)\n", ""), globB, ""),
				"    --- PASS: TestA5Windows/T85 (0.01s)\n", ""),
			want: []string{"manifest [required] section is empty"}},
		{name: "manifest-entry-with-space", manifest: manifest + "TestA5Windows/T85/glob a\n", log: log,
			want: []string{"manifest entry is malformed: TestA5Windows/T85/glob a"}},
		{name: "manifest-foreign-entry", manifest: manifest + "TestOther/x\n", log: log,
			want: []string{"manifest entry is malformed: TestOther/x"}},
		{name: "manifest-top-level-entry", manifest: manifest + "TestA5Windows\n", log: log,
			want: []string{"manifest entry is malformed: TestA5Windows"}},
		{name: "manifest-trailing-space", manifest: manifest + "TestA5Windows/T85/glob.a \n", log: log,
			want: []string{"manifest entry is malformed: TestA5Windows/T85/glob.a "}},
		{name: "manifest-indented-comment", manifest: "  # indented\n" + manifest, log: log,
			want: []string{"manifest line precedes [required]:   # indented"}},
		{name: "manifest-unknown-header", manifest: "[section]\n" + manifest, log: log,
			want: []string{"manifest line precedes [required]: [section]"}},
		{name: "manifest-missing", absent: true, log: log,
			want: []string{"::error::" + a3WindowsCIManifest + " is missing or empty"}},
		{name: "manifest-empty", manifest: "", log: log,
			want: []string{"::error::" + a3WindowsCIManifest + " is missing or empty"}},
		{name: "manifest-comment-only", manifest: "# nothing\n", log: log,
			want: []string{"manifest needs one [required] header and then one [optional] header",
				"manifest [required] section is empty"}},
		{name: "package-exit-nonzero", manifest: manifest, log: log, goExit: 1},
		{name: "extra-top-level-test", manifest: manifest, log: log + "--- PASS: TestA5WindowsExtra (0.00s)\n",
			want: []string{"unexpected top-level test TestA5WindowsExtra"}},
		{name: "missing-top-level-pass", manifest: manifest, log: edit(log, top, ""),
			want: []string{"TestA5Windows did not PASS exactly once"}},
		{name: "no-tests-ran", manifest: manifest,
			log:  "testing: warning: no tests to run\nPASS\nok  \tgithub.com/tesseracode/tesserapatch/internal/workflow\t0.01s [no tests to run]\n",
			want: []string{"TestA5Windows did not PASS exactly once"}},
	}
}

// a3RunWindowsCIScript runs a step script the way the Windows leg does,
// except that bash gets no -e/-o pipefail of its own, so the script's own
// `set -euo pipefail` must carry the blocking semantics.
func a3RunWindowsCIScript(t *testing.T, bash, script string, scenario a3WindowsCIScenario) (int, string) {
	t.Helper()
	dir := t.TempDir()
	repo := filepath.Join(dir, "repo")
	fakeBin := filepath.Join(dir, "bin")
	runnerTemp := filepath.Join(dir, "runner-temp")
	for _, path := range []string{filepath.Join(repo, filepath.Dir(a3WindowsCIManifest)), fakeBin, runnerTemp} {
		if err := os.MkdirAll(path, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if !scenario.absent {
		if err := os.WriteFile(filepath.Join(repo, a3WindowsCIManifest), []byte(scenario.manifest), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	logPath := filepath.Join(dir, "go-test.log")
	if err := os.WriteFile(logPath, []byte(scenario.log), 0o644); err != nil {
		t.Fatal(err)
	}
	fakeGo := "#!/bin/sh\n" +
		"if [ \"$*\" != \"" + strings.TrimPrefix(strings.ReplaceAll(a3WindowsCICommand, "'", ""), "go ") + "\" ]; then\n" +
		"  echo \"fake go: unexpected argv: $*\" >&2\n  exit 97\nfi\n" +
		"cat \"$A3_FAKE_GO_LOG\"\nexit \"$A3_FAKE_GO_EXIT\"\n"
	if err := os.WriteFile(filepath.Join(fakeBin, "go"), []byte(fakeGo), 0o755); err != nil {
		t.Fatal(err)
	}
	stepPath := filepath.Join(dir, "step.sh")
	if err := os.WriteFile(stepPath, []byte(script+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(bash, "--noprofile", "--norc", stepPath)
	cmd.Dir = repo
	cmd.Env = []string{
		"PATH=" + fakeBin + string(os.PathListSeparator) + os.Getenv("PATH"),
		"HOME=" + dir,
		"BASH_ENV=/dev/null",
		"RUNNER_TEMP=" + runnerTemp,
		"A3_FAKE_GO_LOG=" + logPath,
		"A3_FAKE_GO_EXIT=" + strconv.Itoa(scenario.goExit),
	}
	output, err := cmd.CombinedOutput()
	if err == nil {
		return 0, string(output)
	}
	var exitErr *exec.ExitError
	if !errors.As(err, &exitErr) {
		t.Fatalf("run A3 step script: %v", err)
	}
	return exitErr.ExitCode(), string(output)
}

// a3CheckWindowsCIBehavior returns the first scenario whose outcome
// differs from the step contract.
func a3CheckWindowsCIBehavior(t *testing.T, bash, script string, scenarios []a3WindowsCIScenario) error {
	t.Helper()
	for _, scenario := range scenarios {
		code, output := a3RunWindowsCIScript(t, bash, script, scenario)
		succeeded := strings.Contains(output, "\nverified ") || strings.HasPrefix(output, "verified ")
		if scenario.pass && (code != 0 || !succeeded) {
			return fmt.Errorf("scenario %s: exit %d, want success\n%s", scenario.name, code, output)
		}
		if !scenario.pass && (code == 0 || succeeded) {
			return fmt.Errorf("scenario %s: exit %d, want failure\n%s", scenario.name, code, output)
		}
		for _, want := range scenario.want {
			if !strings.Contains(output, want) {
				return fmt.Errorf("scenario %s: output lacks %q\n%s", scenario.name, want, output)
			}
		}
	}
	return nil
}

func a3WindowsCISource(t *testing.T) string {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(avpRepoRoot(t), ".github", "workflows", "ci.yml"))
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

func a3WindowsCIStepScript(t *testing.T, workflow string) (string, bool) {
	t.Helper()
	steps, err := parseS7CITimeoutSteps(workflow)
	if err != nil {
		return "", false
	}
	script, count := "", 0
	for _, step := range steps {
		if step.name == a3WindowsCIStep {
			script = strings.TrimSpace(step.run)
			count++
		}
	}
	return script, count == 1
}

func TestA3WindowsCIStepGuard(t *testing.T) {
	source := a3WindowsCISource(t)
	if err := a3ValidateInventoryOwner(avpRepoRoot(t)); err != nil {
		t.Fatal(err)
	}
	if err := a3ValidateWindowsCIStep(source); err != nil {
		t.Fatal(err)
	}
	shards, err := os.ReadFile(filepath.Join(avpRepoRoot(t), "scripts", "wave-close-test-shards.sh"))
	if err != nil {
		t.Fatal(err)
	}
	if err := a3ValidateNonWindowsSelection(source, string(shards)); err != nil {
		t.Fatal(err)
	}
	script, ok := a3WindowsCIStepScript(t, source)
	if !ok {
		t.Fatal("A3 native Windows step script is not extractable")
	}
	bash, err := exec.LookPath("bash")
	if err != nil {
		t.Fatal(err)
	}
	if err := a3CheckWindowsCIBehavior(t, bash, script, a3WindowsCIScenarios(t)); err != nil {
		t.Fatal(err)
	}
}

func TestA3WindowsCIStepGuardMutations(t *testing.T) {
	source := a3WindowsCISource(t)
	shards, err := os.ReadFile(filepath.Join(avpRepoRoot(t), "scripts", "wave-close-test-shards.sh"))
	if err != nil {
		t.Fatal(err)
	}
	bash, err := exec.LookPath("bash")
	if err != nil {
		t.Fatal(err)
	}
	scenarios := a3WindowsCIScenarios(t)
	header := `      - name: "` + a3WindowsCIStep + `"`
	start := strings.Index(source, header)
	if start < 0 {
		t.Fatal("A3 native Windows step mutation anchor is missing")
	}
	length := strings.Index(source[start:], "\n\n")
	if length < 0 {
		t.Fatal("A3 native Windows step has no terminating blank line")
	}
	end := start + length
	block := source[start:end]
	if !strings.HasSuffix(block, `' "$log"`) {
		t.Fatalf("A3 native Windows step block ends unexpectedly: %q", block[max(0, len(block)-40):])
	}
	observerSteps := "\n  s7-observers:"
	type edit struct{ from, to string }
	for _, mutation := range []struct {
		name string
		// behavior marks run-script mutations that the executed scenarios
		// must also reject, not only the exact-text pin.
		behavior bool
		edits    []edit
		apply    func() string
	}{
		{name: "missing-step", edits: []edit{{block, ""}}},
		{name: "commented-step", edits: []edit{{block, "# " + strings.ReplaceAll(block, "\n", "\n# ")}}},
		{name: "duplicate-step", edits: []edit{{block, block + "\n" + block}}},
		{name: "moved-to-observer-job", apply: func() string {
			removed := source[:start] + strings.TrimPrefix(source[end:], "\n")
			job := strings.Index(removed, observerSteps)
			if job < 0 {
				t.Fatal("observer job anchor is missing")
			}
			stepsAt := strings.Index(removed[job:], "\n    steps:\n")
			if stepsAt < 0 {
				t.Fatal("observer steps anchor is missing")
			}
			at := job + stepsAt + len("\n    steps:\n")
			return removed[:at] + block + "\n" + removed[at:]
		}},
		{name: "non-windows-condition", edits: []edit{{"if: runner.os == 'Windows'", "if: runner.os != 'Windows'"}}},
		{name: "narrowed-condition", edits: []edit{{"if: runner.os == 'Windows'", "if: runner.os == 'Windows' && false"}}},
		{name: "always-condition", edits: []edit{{"if: runner.os == 'Windows'", "if: always()"}}},
		{name: "removed-condition", edits: []edit{{"        if: runner.os == 'Windows'\n", ""}}},
		{name: "continue-on-error", edits: []edit{{"shell: bash", "continue-on-error: true\n        shell: bash"}}},
		{name: "continue-on-error-expression", edits: []edit{{"shell: bash", "continue-on-error: ${{ true }}\n        shell: bash"}}},
		{name: "powershell", edits: []edit{{"shell: bash", "shell: pwsh"}}},
		{name: "ambient-list-only", edits: []edit{{`GOFLAGS: ""`, `GOFLAGS: "-list=."`}}},
		{name: "ambient-bash-env", edits: []edit{{"          BASH_ENV: /dev/null\n", ""}}},
		{name: "folded-run", edits: []edit{{"run: |", "run: >"}}},
		{name: "stale-log", edits: []edit{{`tee "$log"`, `tee -a "$log"`}}},
		{name: "missing-pipefail", behavior: true, edits: []edit{{"set -euo pipefail", "set -eu"}}},
		{name: "missing-errexit", behavior: true, edits: []edit{{"set -euo pipefail", "set -uo pipefail"}}},
		{name: "swallowed-test-failure", behavior: true, edits: []edit{{`2>&1 | tee "$log"`, `2>&1 | tee "$log" || true`}}},
		{name: "swallowed-verifier", behavior: true, edits: []edit{{`' "$log"`, `' "$log" || true`}}},
		{name: "bypassed-runtime", behavior: true, edits: []edit{{a3WindowsCICommand, ":"}}},
		{name: "unanchored-selector", behavior: true, edits: []edit{{"-run '^TestA5Windows'", "-run 'TestA5Windows'"}}},
		{name: "narrowed-selector", behavior: true, edits: []edit{{"-run '^TestA5Windows'", "-run '^TestA5Windows$/^T85$'"}}},
		{name: "changed-package", behavior: true, edits: []edit{{"./internal/workflow 2>&1", "./internal/... 2>&1"}}},
		{name: "cached", behavior: true, edits: []edit{{"-count=1 ", ""}}},
		{name: "nonverbose", behavior: true, edits: []edit{{"-v -timeout", "-timeout"}}},
		{name: "disabled-timeout", behavior: true, edits: []edit{{"-timeout 40m", "-timeout 0"}}},
		{name: "timeout-restored-to-20m", behavior: true, edits: []edit{{"-timeout 40m", "-timeout 20m"}}},
		{name: "skipped-leaf", behavior: true, edits: []edit{{"-count=1 -v", "-count=1 -v -skip '^TestA5Windows/T85$'"}}},
		{name: "changed-manifest-path", behavior: true, edits: []edit{{`manifest="internal/workflow/testdata/a5-windows-leaves.txt"`, `manifest="internal/workflow/testdata/a5-windows-leaves.bak"`}}},
		{name: "manifest-presence-check-removed", behavior: true, edits: []edit{{"if [ ! -s \"$manifest\" ]; then\n            echo \"::error::${manifest} is missing or empty\"\n            exit 1\n          fi\n", ""}}},
		{name: "manifest-presence-refusal-succeeds", behavior: true, edits: []edit{{"exit 1", "exit 0"}}},
		{name: "required-pass-at-least-once", behavior: true, edits: []edit{{`if (seen["PASS", name] != 1 || exact["PASS", name] != 1) {`, `if (seen["PASS", name] < 1) {`}}},
		{name: "required-pass-any-format", behavior: true, edits: []edit{{`if (seen["PASS", name] != 1 || exact["PASS", name] != 1) {`, `if (seen["PASS", name] != 1) {`}}},
		{name: "required-skip-allowed", behavior: true, edits: []edit{{`if (seen["SKIP", name] + seen["FAIL", name] > 0) {`, `if (seen["FAIL", name] > 0) {`}}},
		{name: "required-treated-as-optional", behavior: true, edits: []edit{{`if (kind[name] == "required") {`, `if (kind[name] == "mandatory") {`}}},
		{name: "every-entry-optional", behavior: true, edits: []edit{{"kind[line] = section", `kind[line] = "optional"`}}},
		{name: "optional-check-removed", behavior: true, edits: []edit{{`if (seen["PASS", name] + seen["SKIP", name] != 1 || exact["PASS", name] + exact["SKIP", name] != 1) {`, "if (0) {"}}},
		{name: "optional-fail-check-removed", behavior: true, edits: []edit{{`if (seen["FAIL", name] > 0) {`, "if (0) {"}}},
		{name: "global-fail-check-removed", behavior: true, edits: []edit{{`if (index($0, "--- FAIL:") > 0) {`, "if (0) {"}}},
		{name: "leaf-count-check-removed", behavior: true, edits: []edit{{"if (leaves != entries) {", "if (0) {"}}},
		{name: "unlisted-leaf-check-removed", behavior: true, edits: []edit{{`if (!(name in kind)) {`, "if (0) {"}}},
		{name: "leaf-set-check-removed", behavior: true, edits: []edit{{"if (leaves != entries) {", "if (0) {"}, {`if (!(name in kind)) {`, "if (0) {"}}},
		{name: "non-leaf-entry-allowed", behavior: true, edits: []edit{{"if (name in kind) {", "if (0) {"}}},
		{name: "top-level-pass-check-removed", behavior: true, edits: []edit{{`if (seen["PASS", "TestA5Windows"] != 1 || exact["PASS", "TestA5Windows"] != 1) {`, "if (0) {"}}},
		{name: "extra-top-level-allowed", behavior: true, edits: []edit{{`if (index(name, "TestA5Windows") == 1) {`, "if (0) {"}}},
		{name: "loosened-duration", behavior: true, edits: []edit{{`f[4] ~ /^[(][0-9]+[.][0-9]+s[)]$/`, `f[4] ~ /[)]$/`}}},
		{name: "loosened-line-shape", behavior: true, edits: []edit{{` && text == "--- " f[2] " " name " " f[4]`, ""}}},
		{name: "duplicate-entry-check-removed", behavior: true, edits: []edit{{"if (line in kind) {", "if (0) {"}}},
		{name: "entry-shape-check-removed", behavior: true, edits: []edit{{"if (line !~ entry_re) {", "if (0) {"}}},
		{name: "loosened-entry-shape", behavior: true, edits: []edit{{`entry_re = "^TestA5Windows(/[A-Za-z0-9._-]+)+$"`, `entry_re = "^TestA5Windows"`}}},
		{name: "header-check-removed", behavior: true, edits: []edit{{"if (required_headers != 1 || optional_headers != 1) {", "if (0) {"}}},
		{name: "section-order-check-removed", behavior: true, edits: []edit{{"if (optional_headers > 1 || required_headers == 0) {", "if (0) {"}}},
		{name: "empty-required-check-removed", behavior: true, edits: []edit{{"if (required_entries == 0) {", "if (0) {"}}},
		{name: "headerless-entry-allowed", behavior: true, edits: []edit{{`if (section == "") {`, "if (0) {"}}},
		{name: "parent-entry-check-removed", behavior: true, edits: []edit{{`if (index(order[j], order[i] "/") == 1) {`, "if (0) {"}}},
		{name: "unreadable-manifest-allowed", edits: []edit{{"if (status < 0) {", "if (0) {"}}},
		{name: "verifier-failure-succeeds", behavior: true, edits: []edit{{"if (failures > 0) {\n                exit 1", "if (failures > 0) {\n                exit 0"}}},
		{name: "manifest-crlf-unhandled", behavior: true, edits: []edit{{`sub(/\r$/, "", line)`, "line = line"}}},
		{name: "log-crlf-unhandled", behavior: true, edits: []edit{{"sub(/\\r$/, \"\")\n", "\n"}}},
	} {
		t.Run(mutation.name, func(t *testing.T) {
			var mutant string
			if mutation.apply != nil {
				mutant = mutation.apply()
			} else {
				changed := block
				for _, edit := range mutation.edits {
					next := strings.Replace(changed, edit.from, edit.to, 1)
					if next == changed {
						t.Fatalf("CI mutation %q did not change the A3 step", edit.from)
					}
					changed = next
				}
				mutant = source[:start] + changed + source[end:]
			}
			err := a3ValidateWindowsCIStep(mutant)
			if err == nil {
				t.Fatal("A3 CI validator accepted a weakened native Windows step")
			}
			t.Logf("validator: %v", err)
			if !mutation.behavior {
				return
			}
			script, ok := a3WindowsCIStepScript(t, mutant)
			if !ok {
				t.Fatal("mutated A3 step script is not extractable")
			}
			if script == a3WindowsCIScript {
				t.Fatal("run-script mutation did not change the extracted script")
			}
			err = a3CheckWindowsCIBehavior(t, bash, script, scenarios)
			if err == nil {
				t.Fatal("executed A3 scenarios accepted a weakened step script")
			}
			first, _, _ := strings.Cut(err.Error(), "\n")
			t.Logf("behavior: %s", first)
		})
	}
	// OL-D32: TestA5Windows runs in the ^TestA5.*$ split shard, and shard 1
	// skips the whole A5 family.
	const a5Run = `-run '^TestA5.*$'`
	const shard1Skip = `-skip '^Test(S6[A-Z].*|S7[A-Z].*|AVP.*|A5.*|[B-HJ-R].*)$'`
	const shard1SkipKeepsA5 = `-skip '^Test(S6[A-Z].*|S7[A-Z].*|AVP.*|[B-HJ-R].*)$'`
	t.Run("non-windows-skip-drops-a5", func(t *testing.T) {
		mutant := strings.Replace(source, a5Run, a5Run+` -skip '^TestA5Windows$'`, 1)
		if mutant == source {
			t.Fatal("non-Windows A5 split anchor is missing")
		}
		if err := a3ValidateNonWindowsSelection(mutant, string(shards)); err == nil {
			t.Fatal("non-Windows selection guard accepted a CI line that skips TestA5Windows")
		}
	})
	t.Run("wave-close-skip-drops-a5", func(t *testing.T) {
		mutant := strings.Replace(string(shards), a5Run, a5Run+` -skip '^TestA5Windows$'`, 1)
		if mutant == string(shards) {
			t.Fatal("wave-close A5 split anchor is missing")
		}
		if err := a3ValidateNonWindowsSelection(source, mutant); err == nil {
			t.Fatal("non-Windows selection guard accepted a wave-close partition that skips TestA5Windows")
		}
	})
	t.Run("non-windows-shard-1-keeps-a5", func(t *testing.T) {
		mutant := strings.Replace(source, shard1Skip, shard1SkipKeepsA5, 1)
		if mutant == source {
			t.Fatal("non-Windows shard 1 skip anchor is missing")
		}
		if err := a3ValidateNonWindowsSelection(mutant, string(shards)); err == nil {
			t.Fatal("non-Windows selection guard accepted a CI partition that selects TestA5Windows twice")
		}
	})
	t.Run("wave-close-shard-1-keeps-a5", func(t *testing.T) {
		mutant := strings.Replace(string(shards), shard1Skip, shard1SkipKeepsA5, 1)
		if mutant == string(shards) {
			t.Fatal("wave-close shard 1 skip anchor is missing")
		}
		if err := a3ValidateNonWindowsSelection(source, mutant); err == nil {
			t.Fatal("non-Windows selection guard accepted a wave-close partition that selects TestA5Windows twice")
		}
	})
	t.Run("wave-close-double-selection", func(t *testing.T) {
		mutant := string(shards) + "go test -p=1 ./... -count=1 -timeout 40m -run '^TestA5Windows$'\n"
		if err := a3ValidateNonWindowsSelection(source, mutant); err == nil {
			t.Fatal("non-Windows selection guard accepted a duplicated TestA5Windows selection")
		}
	})
	// U16-118: the GH #17 inventory may name TestA5Windows only through
	// its exact pinned skip. Every other inventory text is rejected by the
	// full validator and by the selector-step count on its own.
	inventoryRun := "        run: " + s7CIWindowsFullSuiteCommand + "\n"
	inventoryName := `      - name: "` + a3WindowsInventoryStep + `"`
	if steps, err := parseS7CITimeoutSteps(source); err != nil {
		t.Fatal(err)
	} else if mentions, err := a3CountSelectorSteps(steps); err != nil || mentions != 1 {
		t.Fatalf("selector-step count on the real workflow = %d, %v; want 1", mentions, err)
	}
	t.Run("inventory-ownership", func(t *testing.T) {
		step := s7CITimeoutStep{name: a3WindowsInventoryStep, job: "test", condition: "runner.os == 'Windows'", continueOnError: "true", run: s7CIWindowsFullSuiteCommand}
		if n, err := a3CountSelectorSteps([]s7CITimeoutStep{step}); err != nil || n != 0 {
			t.Fatalf("canonical inventory alone: count %d, error %v", n, err)
		}
		wrongJob, wrongOS, blocking := step, step, step
		wrongJob.job, wrongOS.condition, blocking.continueOnError = "other", "runner.os != 'Windows'", ""
		for _, steps := range [][]s7CITimeoutStep{{step, step}, {wrongJob}, {wrongOS}, {blocking}} {
			if _, err := a3CountSelectorSteps(steps); err == nil {
				t.Fatalf("accepted incorrect inventory ownership: %+v", steps)
			}
		}
	})
	for _, extra := range []string{
		"go test -count=1 -run '^TestA5W' ./internal/workflow",
		"go test -count=1 ./internal/workflow",
	} {
		step := "      - name: Extra Windows tests\n        if: runner.os == 'Windows'\n        run: " + extra + "\n"
		mutant := strings.Replace(source, inventoryName, step+inventoryName, 1)
		if err := a3ValidateWindowsCIStep(mutant); err == nil || !strings.Contains(err.Error(), "also selects "+a3WindowsCITopLevel) {
			t.Fatalf("extra command %q: expected duplicate selection, got %v", extra, err)
		}
	}
	t.Run("inventory-duplicate-owner", func(t *testing.T) {
		root := t.TempDir()
		for _, dir := range []string{a3WorkflowPackage, "testdata/other", "other"} {
			pkg := filepath.Join(root, dir)
			if err := os.MkdirAll(pkg, 0755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(pkg, "owner_test.go"), []byte("package fixture\nimport \"testing\"\nfunc TestA5Windows(t *testing.T) {}\n"), 0644); err != nil {
				t.Fatal(err)
			}
			err := a3ValidateInventoryOwner(root)
			if dir != "other" && err != nil || dir == "other" && (err == nil || !strings.Contains(err.Error(), "owners of TestA5Windows")) {
				t.Fatalf("owners after adding %s: %v", dir, err)
			}
		}
	})
	for _, mutation := range []struct {
		name, from, to string
	}{
		{"inventory-skip-removed", inventoryRun, "        run: go test ./... -count=1 -timeout 40m\n"},
		{"inventory-selects-a5", inventoryRun, "        run: go test ./... -count=1 -timeout 40m -run '^TestA5Windows$'\n"},
		{"inventory-skip-overridden", inventoryRun, "        run: " + s7CIWindowsFullSuiteCommand + " -skip '^$'\n"},
		{"inventory-reads-manifest", inventoryRun, "        run: " + s7CIWindowsFullSuiteCommand + " " + a3WindowsCIManifest + "\n"},
		{"inventory-renamed", inventoryName, `      - name: "Test (Windows full suite)"`},
		{"inventory-skip-widened", inventoryRun, strings.Replace(inventoryRun, "TestA5Windows", "(TestA5Windows|TestA5ClosureRows)", 1)},
		{"inventory-skip-unanchored", inventoryRun, strings.Replace(inventoryRun, "^TestA5Windows$", "TestA5Windows", 1)},
		{"inventory-skip-misses-test", inventoryRun, strings.Replace(inventoryRun, "TestA5Windows", "TestA5WindowsX", 1)},
	} {
		t.Run(mutation.name, func(t *testing.T) {
			mutant := strings.Replace(source, mutation.from, mutation.to, 1)
			if mutant == source {
				t.Fatal("GH #17 inventory anchor is missing")
			}
			if err := a3ValidateWindowsCIStep(mutant); err == nil {
				t.Fatal("A3 CI validator accepted a changed GH #17 inventory")
			} else {
				t.Logf("validator: %v", err)
			}
			steps, err := parseS7CITimeoutSteps(mutant)
			if err != nil {
				t.Fatal(err)
			}
			if mentions, err := a3CountSelectorSteps(steps); err == nil && mentions == 1 {
				t.Fatal("selector-step count accepted a changed GH #17 inventory")
			}
		})
	}
	const ciA5 = `go test ./... -count=1 -timeout 40m -run '^TestA5.*$'`
	const shardA5 = `go test -p=1 ./... -count=1 -timeout 40m -run '^TestA5.*$'`
	for _, mutation := range []struct {
		name, from, to string
		ci             bool
	}{
		{"ci-skip-equals-drops-a5", ciA5,
			ciA5 + ` -skip='^Test(S6[A-Z].*|A5Windows)$'`, true},
		{"ci-double-dash-skip-drops-a5", ciA5,
			ciA5 + ` --skip='^Test(S6[A-Z].*|A5Windows)$'`, true},
		{"ci-test-prefixed-skip-drops-a5", ciA5,
			ciA5 + ` -test.skip '^Test(S6[A-Z].*|A5Windows)$'`, true},
		{"ci-run-equals-excludes-a5", ciA5,
			ciA5 + ` -run='^TestNotA5$'`, true},
		{"ci-last-run-excludes-a5", ciA5,
			ciA5 + ` -run '^TestA5Windows$' -run '^TestNotA5$'`, true},
		{"ci-exact-package-duplicate", ciA5,
			ciA5 + "\n          go test ./internal/workflow -count=1 -timeout 40m -run '^TestA5Windows$'", true},
		{"ci-subtree-package-duplicate", ciA5,
			ciA5 + "\n          go test ./internal/... -count=1 -timeout 40m -run='^TestA5Windows$'", true},
		{"ci-import-path-duplicate", ciA5,
			ciA5 + "\n          go test github.com/tesseracode/tesserapatch/internal/workflow -count=1 -timeout 40m -run '^TestA5Windows$'", true},
		{"ci-only-other-package", ciA5,
			`go test ./internal/cli -count=1 -timeout 40m -run '^TestA5.*$'`, true},
		{"ci-unknown-flag", ciA5,
			ciA5 + ` -unknownflag x`, true},
		{"shard-skip-equals-drops-a5", shardA5,
			shardA5 + ` -skip='^Test(S6[A-Z].*|A5Windows)$'`, false},
		{"shard-exact-package-duplicate", shardA5,
			shardA5 + "\ngo test -p=1 ./internal/workflow -count=1 -timeout 40m -run='^TestA5Windows$'", false},
	} {
		t.Run(mutation.name, func(t *testing.T) {
			ci, shard := source, string(shards)
			if mutation.ci {
				ci = strings.Replace(source, mutation.from, mutation.to, 1)
				if ci == source {
					t.Fatal("non-Windows CI anchor is missing")
				}
			} else {
				shard = strings.Replace(shard, mutation.from, mutation.to, 1)
				if shard == string(shards) {
					t.Fatal("wave-close anchor is missing")
				}
			}
			err := a3ValidateNonWindowsSelection(ci, shard)
			if err == nil {
				t.Fatal("non-Windows selection guard accepted a mutated TestA5Windows selection")
			}
			t.Logf("validator: %v", err)
		})
	}
}
