package workflow

// A5-T94: the deterministic refusal tests contain no GOOS branch and skip
// only in the probe-gated capability helper. This source guard is
// supplementary (R6-9); Windows evidence is the CI manifest step.

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

// a5GOOSAllowed names the only functions that may read runtime.GOOS:
// the capability policy (FAIL vs SKIP after a failed probe) and the
// T142(a″) oracle choice (filepath.VolumeName is only meaningful on
// Windows). Neither selects a refusal outcome.
var a5GOOSAllowed = map[string]bool{
	"verify_closure_history_gate_test.go:a5Capability":           true,
	"verify_closure_history_gate_src_test.go:a5T142aDoublePrime": true,
}

// a5PlatformSitesIn lists "<file>:<func>" for every runtime.GOOS read and
// every testing skip call in one source file.
func a5PlatformSitesIn(name, src string) ([]string, error) {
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
			se, ok := n.(*ast.SelectorExpr)
			if !ok {
				return true
			}
			if id, ok := se.X.(*ast.Ident); ok && id.Name == "runtime" && se.Sel.Name == "GOOS" {
				sites = append(sites, "goos "+filepath.Base(name)+":"+fd.Name.Name)
			}
			switch se.Sel.Name {
			case "Skip", "Skipf", "SkipNow":
				sites = append(sites, "skip "+filepath.Base(name)+":"+fd.Name.Name)
			}
			return true
		})
	}
	return sites, nil
}

func a5PlatformViolations(sites []string) []string {
	var bad []string
	for _, s := range sites {
		kind, site, _ := strings.Cut(s, " ")
		switch kind {
		case "goos":
			if !a5GOOSAllowed[site] {
				bad = append(bad, s)
			}
		case "skip":
			if site != "verify_closure_history_gate_test.go:a5Capability" {
				bad = append(bad, s)
			}
		}
	}
	sort.Strings(bad)
	return bad
}

func TestA5ClosureRowsDeterminismGuard(t *testing.T) {
	files, err := filepath.Glob("verify_closure_history*_test.go")
	if err != nil || len(files) == 0 {
		t.Fatalf("glob: %v %d", err, len(files))
	}
	var all []string
	for _, name := range files {
		raw, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		s, err := a5PlatformSitesIn(name, string(raw))
		if err != nil {
			t.Fatal(err)
		}
		all = append(all, s...)
	}
	t.Run("A5-T94/source-guard", func(t *testing.T) {
		if bad := a5PlatformViolations(all); len(bad) > 0 {
			t.Fatalf("GOOS branch or skip outside the capability helper: %v", bad)
		}
	})
	t.Run("A5-T94/mutations", func(t *testing.T) {
		mutants := map[string]string{
			"goos-branch": "package workflow\nimport (\"runtime\"; \"testing\")\nfunc a5Refusal(t *testing.T) { if runtime.GOOS == \"windows\" { return } }\n",
			"skip":        "package workflow\nimport \"testing\"\nfunc a5Refusal(t *testing.T) { t.Skip(\"x\") }\n",
			"skipnow":     "package workflow\nimport \"testing\"\nfunc a5Refusal(t *testing.T) { t.SkipNow() }\n",
		}
		for name, src := range mutants {
			s, err := a5PlatformSitesIn("verify_closure_history_mutant_test.go", src)
			if err != nil {
				t.Fatal(err)
			}
			if len(a5PlatformViolations(s)) == 0 {
				t.Errorf("mutant %s not caught", name)
			}
		}
	})
}
