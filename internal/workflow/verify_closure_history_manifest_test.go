package workflow

// TestA5LeafManifestMatchesWindowsGate guards the supervisor-fixed leaf
// manifest testdata/a5-windows-leaves.txt that the Windows CI step
// parses: format, set equality with a5WindowsTable (the table that
// drives TestA5Windows), the D56 required native leaves, and the rule
// that only capability-gated Windows-optional leaves can skip.

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"
	"testing"
)

const a5ManifestPath = "testdata/a5-windows-leaves.txt"

var a5ManifestEntry = regexp.MustCompile(`^TestA5Windows(/[A-Za-z0-9._-]+)+$`)

// a5ParseManifest parses the fixed format: comment lines start with '#'
// in column 1, blank lines are ignored, exactly one "[required]" line
// followed later by exactly one "[optional]" line, every other line one
// unique entry.
func a5ParseManifest(text string) (req, opt []string, err error) {
	section := ""
	seen := map[string]bool{}
	nreq, nopt := 0, 0
	for i, line := range strings.Split(text, "\n") {
		ln := i + 1
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if strings.TrimSpace(line) != line {
			return nil, nil, fmt.Errorf("line %d: leading or trailing whitespace", ln)
		}
		switch line {
		case "[required]":
			nreq++
			if nreq > 1 || nopt > 0 {
				return nil, nil, fmt.Errorf("line %d: [required] must appear once, before [optional]", ln)
			}
			section = "required"
			continue
		case "[optional]":
			nopt++
			if nopt > 1 || nreq == 0 {
				return nil, nil, fmt.Errorf("line %d: [optional] must appear once, after [required]", ln)
			}
			section = "optional"
			continue
		}
		if section == "" {
			return nil, nil, fmt.Errorf("line %d: entry before [required]", ln)
		}
		if !a5ManifestEntry.MatchString(line) {
			return nil, nil, fmt.Errorf("line %d: malformed entry %q", ln, line)
		}
		if seen[line] {
			return nil, nil, fmt.Errorf("line %d: duplicate entry %q", ln, line)
		}
		seen[line] = true
		if section == "required" {
			req = append(req, line)
		} else {
			opt = append(opt, line)
		}
	}
	if nreq != 1 || nopt != 1 {
		return nil, nil, fmt.Errorf("want exactly one [required] and one [optional], got %d and %d", nreq, nopt)
	}
	return req, opt, nil
}

// a5WindowsOptionalAllowed lists the only leaf families D56 makes
// optional on Windows: A5-T121, and T142's real alias/symlink variants
// ((b), (b′), (c)); T144's real-symlink variants when present.
var a5WindowsOptionalAllowed = []string{
	"TestA5Windows/A5-T121/real/",
	"TestA5Windows/A5-T142/real/b/",
	"TestA5Windows/A5-T142/real/b-prime/",
	"TestA5Windows/A5-T142/real/c/",
	"TestA5Windows/A5-T144/real-symlink/",
}

// a5CheckManifest returns every violation of the manifest against the
// table, empty when they match.
func a5CheckManifest(text string, table []a5Leaf) []string {
	var bad []string
	req, opt, err := a5ParseManifest(text)
	if err != nil {
		return []string{"unparseable manifest: " + err.Error()}
	}
	if _, err := a5BuildTree(table); err != nil {
		bad = append(bad, "table: "+err.Error())
	}
	want := map[string]a5Leaf{}
	for _, l := range table {
		want["TestA5Windows/"+l.path] = l
	}
	for full := range want {
		for other := range want {
			if strings.HasPrefix(other, full+"/") {
				bad = append(bad, "table entry "+full+" is not a leaf")
			}
		}
	}
	got := map[string]bool{}
	for _, e := range req {
		got[e] = false
	}
	for _, e := range opt {
		got[e] = true
	}
	for full, l := range want {
		gopt, ok := got[full]
		switch {
		case !ok:
			bad = append(bad, "missing from manifest: "+full)
		case gopt != l.optional:
			bad = append(bad, fmt.Sprintf("section mismatch for %s: manifest optional=%v table optional=%v", full, gopt, l.optional))
		}
	}
	for e := range got {
		if _, ok := want[e]; !ok {
			bad = append(bad, "manifest entry is not a TestA5Windows leaf: "+e)
		}
	}
	for full, l := range want {
		if !l.optional {
			continue
		}
		allowed := false
		for _, p := range a5WindowsOptionalAllowed {
			if strings.HasPrefix(full, p) {
				allowed = true
			}
		}
		if !allowed {
			bad = append(bad, "leaf is optional but D56 does not permit it: "+full)
		}
	}
	anchors, err := a5MandatoryAnchors()
	if err != nil {
		return append(bad, err.Error())
	}
	for name, an := range anchors {
		l, inTable := want[name]
		gopt, listed := got[name]
		switch {
		case !inTable:
			bad = append(bad, "mandatory leaf absent from the table: "+name)
		case l.optional != an.optional:
			bad = append(bad, fmt.Sprintf("mandatory leaf %s: table optional=%v, anchor optional=%v", name, l.optional, an.optional))
		case l.run.binding() != an.binding:
			bad = append(bad, "mandatory leaf runs a different callback than its anchor: "+name)
		case !slices.Equal(l.requiredOn, an.requiredOn):
			bad = append(bad, fmt.Sprintf("mandatory leaf %s: platform policy %v, anchor %v", name, l.requiredOn, an.requiredOn))
		}
		if !listed || gopt != an.optional {
			bad = append(bad, "mandatory leaf absent from its manifest section: "+name)
		}
	}
	for full, l := range want {
		if _, ok := anchors[full]; !ok {
			bad = append(bad, fmt.Sprintf("unanchored binding: %s\t%s\t%s", full, a5Policy(l), l.run.binding()))
		}
	}
	for _, e := range req {
		if strings.HasPrefix(e, "TestA5Windows/A5-T122/") || strings.HasPrefix(e, "TestA5Windows/A5-T123/") {
			if !strings.Contains(e+"/", "/native/") {
				bad = append(bad, "T122/T123 required leaf without a native segment: "+e)
			}
		}
	}
	// A required leaf never reaches a skip: the policy fails it on every
	// platform when its capability is absent.
	for full, l := range want {
		for _, goos := range []string{"windows", "darwin", "linux", "freebsd"} {
			d := a5CapabilityDecision(l, false, goos)
			if !l.optional && d != "fail" {
				bad = append(bad, fmt.Sprintf("required leaf %s would %s on %s", full, d, goos))
			}
			if l.optional && goos == "windows" && d != "skip" {
				bad = append(bad, fmt.Sprintf("Windows-optional leaf %s would %s on windows", full, d))
			}
		}
		if a5CapabilityDecision(l, true, "windows") != "run" {
			bad = append(bad, "leaf with capability present does not run: "+full)
		}
	}
	sort.Strings(bad)
	return bad
}

// a5RenderManifest renders the canonical manifest for the table.
func a5RenderManifest(table []a5Leaf) string {
	var b strings.Builder
	b.WriteString("# TestA5Windows leaf manifest (ADR-013 Amendment 5, D56 native Windows evidence).\n")
	b.WriteString("# Every terminal leaf of TestA5Windows, by its full `go test -v` name.\n")
	b.WriteString("# [required] leaves must PASS natively on windows-latest; [optional] leaves are\n")
	b.WriteString("# capability-gated and optional on Windows (A5-T121, real link/alias variants).\n")
	b.WriteString("# Checked against a5WindowsTable by TestA5LeafManifestMatchesWindowsGate.\n")
	b.WriteString("[required]\n")
	for _, l := range table {
		if !l.optional {
			b.WriteString("TestA5Windows/" + l.path + "\n")
		}
	}
	b.WriteString("[optional]\n")
	for _, l := range table {
		if l.optional {
			b.WriteString("TestA5Windows/" + l.path + "\n")
		}
	}
	return b.String()
}

// a5SkipSites lists every function in the gate files that calls a
// testing skip method.
func a5SkipSites(t *testing.T) []string {
	t.Helper()
	files, err := filepath.Glob("verify_closure_history_*_test.go")
	if err != nil {
		t.Fatal(err)
	}
	var sites []string
	for _, name := range files {
		fs := token.NewFileSet()
		f, err := parser.ParseFile(fs, name, nil, parser.SkipObjectResolution)
		if err != nil {
			t.Fatal(err)
		}
		for _, d := range f.Decls {
			fd, ok := d.(*ast.FuncDecl)
			if !ok || fd.Body == nil {
				continue
			}
			ast.Inspect(fd.Body, func(n ast.Node) bool {
				if se, ok := n.(*ast.SelectorExpr); ok {
					switch se.Sel.Name {
					case "Skip", "Skipf", "SkipNow":
						sites = append(sites, filepath.Base(name)+":"+fd.Name.Name)
					}
				}
				return true
			})
		}
	}
	sort.Strings(sites)
	return sites
}

func TestA5LeafManifestMatchesWindowsGate(t *testing.T) {
	if err := a5CheckBindingSources(t); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(a5ManifestPath)
	if err != nil {
		t.Fatal(err)
	}
	// A Windows checkout may convert the committed LF manifest to CRLF
	// (no .gitattributes); the CI step strips CR per line, so do the same
	// and refuse only a stray CR that conversion cannot produce.
	text := strings.ReplaceAll(string(raw), "\r\n", "\n")
	table := a5WindowsTable()
	if bad := a5CheckManifest(text, table); len(bad) > 0 {
		t.Fatalf("manifest %s does not match TestA5Windows:\n%s\ncanonical manifest:\n%s", a5ManifestPath, strings.Join(bad, "\n"), a5RenderManifest(table))
	}
	if strings.Contains(text, "\r") {
		t.Fatalf("manifest has a stray CR outside a CRLF line ending")
	}

	t.Run("skip-sites", func(t *testing.T) {
		got := strings.Join(a5SkipSites(t), ",")
		if got != "verify_closure_history_gate_test.go:a5Capability" {
			t.Fatalf("only a5Capability may skip in TestA5Windows code, found: %s", got)
		}
		for _, l := range table {
			if !l.optional && l.requiredOn != nil {
				t.Fatalf("required leaf %s carries a platform policy", l.path)
			}
		}
	})

	t.Run("mutations", func(t *testing.T) {
		var pins []string
		anchors, err := a5MandatoryAnchors()
		if err != nil {
			t.Fatal(err)
		}
		for name := range anchors {
			pins = append(pins, name)
		}
		sort.Strings(pins)
		for _, pin := range pins {
			trimmed := make([]a5Leaf, 0, len(table))
			for _, l := range table {
				if "TestA5Windows/"+l.path != pin {
					trimmed = append(trimmed, l)
				}
			}
			if len(a5CheckManifest(strings.Replace(text, pin+"\n", "", 1), trimmed)) == 0 {
				t.Errorf("removing %s from BOTH lists went undetected", pin)
			}
		}
		lines := strings.Split(text, "\n")
		firstReq := ""
		for _, ln := range lines {
			if strings.HasPrefix(ln, "TestA5Windows/A5-T122/native/W2/removal") {
				firstReq = ln
			}
		}
		if firstReq == "" {
			t.Fatal("anchor leaf missing")
		}
		replace := func(from, to string) string { return strings.Replace(text, from+"\n", to, 1) }
		mutants := []struct{ name, text string }{
			{"drop-leaf", replace(firstReq, "")},
			{"extra-leaf", strings.Replace(text, "[optional]\n", "TestA5Windows/A5-T999/extra\n[optional]\n", 1)},
			{"t122-native-to-optional", replace(firstReq, "") + firstReq + "\n"},
			{"t122-renamed-injected", replace(firstReq, strings.Replace(firstReq, "/native/", "/injected/", 1)+"\n")},
			{"t123-to-optional", replace("TestA5Windows/A5-T123/native/W3/same-owner-alloc", "") + "TestA5Windows/A5-T123/native/W3/same-owner-alloc\n"},
			{"t138-to-optional", replace("TestA5Windows/A5-T138/native/identity-positive", "") + "TestA5Windows/A5-T138/native/identity-positive\n"},
			{"t140-to-optional", replace("TestA5Windows/A5-T140/real/nested", "") + "TestA5Windows/A5-T140/real/nested\n"},
			{"t141-renamed", replace("TestA5Windows/A5-T141/real/f-wrong-backlink", "TestA5Windows/A5-T141/injected/f-wrong-backlink\n")},
			{"t136-renamed", replace("TestA5Windows/A5-T136/real/bare/i-prior-prune", "TestA5Windows/A5-T136/injected/bare/i-prior-prune\n")},
			{"duplicate", strings.Replace(text, "[optional]\n", firstReq+"\n[optional]\n", 1)},
			{"header-order", strings.Replace(strings.Replace(strings.Replace(text, "[required]\n", "@@\n", 1), "[optional]\n", "[required]\n", 1), "@@\n", "[optional]\n", 1)},
			{"missing-optional", strings.Replace(text, "[optional]\n", "", 1)},
			{"second-required", strings.Replace(text, "[optional]\n", "[required]\n[optional]\n", 1)},
			{"entry-before-required", firstReq + "\n" + text},
			{"bad-character", replace(firstReq, firstReq+" x\n")},
			{"dup-suffix", replace(firstReq, firstReq+"#01\n")},
			{"trailing-space", replace(firstReq, firstReq+" \n")},
			{"indented-comment", strings.Replace(text, "[required]\n", " # comment\n[required]\n", 1)},
			{"parent-entry", strings.Replace(text, "[optional]\n", "TestA5Windows/A5-T122/native\n[optional]\n", 1)},
		}
		for _, m := range mutants {
			if m.text == text {
				t.Fatalf("mutant %s did not change the manifest", m.name)
			}
			if bad := a5CheckManifest(m.text, table); len(bad) == 0 {
				t.Errorf("manifest mutant %s left the guard green", m.name)
			}
		}
		// Table mutants: the manifest stays, the table drifts.
		mutTable := func(f func([]a5Leaf) []a5Leaf) []a5Leaf {
			c := append([]a5Leaf(nil), table...)
			return f(c)
		}
		find := func(ls []a5Leaf, p string) int {
			for i, l := range ls {
				if l.path == p {
					return i
				}
			}
			t.Fatalf("table leaf %s missing", p)
			return -1
		}
		tmutants := []struct {
			name  string
			table []a5Leaf
		}{
			{"t123-marked-optional", mutTable(func(c []a5Leaf) []a5Leaf {
				c[find(c, "A5-T123/native/W1/own-cleanup")].optional = true
				return c
			})},
			{"t122-renamed", mutTable(func(c []a5Leaf) []a5Leaf {
				c[find(c, "A5-T122/native/W3/replacement")].path = "A5-T122/injected/W3/replacement"
				return c
			})},
			{"leaf-dropped", mutTable(func(c []a5Leaf) []a5Leaf {
				i := find(c, "A5-T140/real/bare")
				return append(c[:i:i], c[i+1:]...)
			})},
			{"leaf-added", mutTable(func(c []a5Leaf) []a5Leaf {
				return append(c, a5Leaf{path: "A5-T999/extra"})
			})},
			{"optional-not-permitted", mutTable(func(c []a5Leaf) []a5Leaf {
				c[find(c, "A5-T137/guard/unmutated")].optional = true
				return c
			})},
			{"optional-required-on-windows", mutTable(func(c []a5Leaf) []a5Leaf {
				i := find(c, "A5-T142/real/c/case-alias")
				c[i].requiredOn = append([]string{"windows"}, c[i].requiredOn...)
				return c
			})},
		}
		for _, m := range tmutants {
			if bad := a5CheckManifest(text, m.table); len(bad) == 0 {
				t.Errorf("table mutant %s left the guard green", m.name)
			}
		}
		// Review U16-76 registry mutants, each applied to the table and
		// the rendered manifest together so the two stay consistent.
		both := []struct {
			name string
			f    func([]a5Leaf) []a5Leaf
		}{
			{"review-t122-late-removed-from-both", func(c []a5Leaf) []a5Leaf {
				i := find(c, "A5-T122/native/late/replacement")
				return append(c[:i:i], c[i+1:]...)
			}},
			{"review-t122-replacement-runs-removal", func(c []a5Leaf) []a5Leaf {
				c[find(c, "A5-T122/native/W2/replacement")].run = c[find(c, "A5-T122/native/W2/removal")].run
				return c
			}},
			{"review-t132-raw-family-removed-from-both", func(c []a5Leaf) []a5Leaf {
				i := find(c, "A5-T132/injected/raw-inputs-and-m1")
				return append(c[:i:i], c[i+1:]...)
			}},
			{"review-t138-pure-classifier-runner", func(c []a5Leaf) []a5Leaf {
				c[find(c, "A5-T138/native/identity-positive")].run = c[find(c, "A5-T144/pure/g/classifier")].run
				return c
			}},
			{"review-t144a-required-on-dropped", func(c []a5Leaf) []a5Leaf {
				c[find(c, "A5-T144/real-symlink/a/between-allocations")].requiredOn = nil
				return c
			}},
			{"t142c-required-on-dropped", func(c []a5Leaf) []a5Leaf {
				c[find(c, "A5-T142/real/c/case-alias")].requiredOn = nil
				return c
			}},
			{"t123-w2-same-owner-removed-from-both", func(c []a5Leaf) []a5Leaf {
				i := find(c, "A5-T123/native/W2/same-owner-alloc")
				return append(c[:i:i], c[i+1:]...)
			}},
		}
		for _, m := range both {
			mt := mutTable(m.f)
			if bad := a5CheckManifest(a5RenderManifest(mt), mt); len(bad) == 0 {
				t.Errorf("table+manifest mutant %s left the guard green", m.name)
			} else {
				t.Logf("%s rejected: %s", m.name, bad[0])
			}
		}
		if bad := a5CheckManifest(a5RenderManifest(table), table); len(bad) != 0 {
			t.Errorf("unchanged table with its rendered manifest is red: %v", bad)
		}
		if l := table[find(table, "A5-T144/real-symlink/a/between-allocations")]; a5CapabilityDecision(l, false, "darwin") != "fail" {
			t.Errorf("T144(a) real-symlink must fail on darwin when the capability is absent")
		}
		// Policy mutant: a decision that lets a required leaf skip.
		req := a5Leaf{path: "A5-T138/native/identity-positive"}
		if a5CapabilityDecision(req, false, "windows") != "fail" || a5CapabilityDecision(req, false, "linux") != "fail" {
			t.Errorf("required leaf may skip")
		}
	})
}
