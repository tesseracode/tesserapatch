package receiptpub

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"testing"
)

// seamsAtInit records the seams before any test can set them.
var seamsAtInit = []bool{boundaryHook == nil, linkFault == nil, fsyncFault == nil, renameFault == nil, statfsFault == nil}

var seamNames = []string{"boundaryHook", "linkFault", "fsyncFault", "renameFault", "statfsFault"}

func TestReceiptPubSeamsNilInProduction(t *testing.T) {
	for i, ok := range seamsAtInit {
		if !ok {
			t.Fatalf("seam %s is non-nil at package initialisation", seamNames[i])
		}
	}
}

// forbiddenOS are os functions that resolve or mutate paths outside a
// held os.Root (or read unbounded); production code must use os.Root.
var forbiddenOS = []string{
	"Chdir", "Chmod", "Chown", "Chtimes", "Create", "CreateTemp", "DirFS", "Lchown", "Link",
	"Lstat", "Mkdir", "MkdirAll", "MkdirTemp", "Open", "OpenFile", "OpenInRoot", "OpenRoot",
	"ReadDir", "ReadFile", "Readlink", "Remove", "RemoveAll", "Rename", "StartProcess",
	"Stat", "Symlink", "Truncate", "WriteFile",
}

// allowedSyscall is the complete syscall surface production code uses.
var allowedSyscall = []string{"EXDEV", "Fstatfs", "O_NONBLOCK", "O_RDONLY", "Stat_t", "Statfs_t"}

var forbiddenImports = []string{"io/ioutil", "os/exec", "path/filepath"}

const mountinfoPath = "/proc/self/mountinfo"

// guardSource reports the first source-guard violation in one file.
func guardSource(filename string, src []byte) (string, error) {
	file, err := parser.ParseFile(token.NewFileSet(), filename, src, parser.SkipObjectResolution)
	if err != nil {
		return "", err
	}
	names := map[string]string{}
	for _, spec := range file.Imports {
		p, err := strconv.Unquote(spec.Path.Value)
		if err != nil {
			return "", err
		}
		for _, f := range forbiddenImports {
			if p == f {
				return "import " + p, nil
			}
		}
		name := path.Base(p)
		if spec.Name != nil {
			name = spec.Name.Name
		}
		if (p == "os" || p == "syscall") && name == "." {
			return "dot import " + p, nil
		}
		names[name] = p
	}
	isSeam := func(e ast.Expr) (string, bool) {
		for {
			p, ok := e.(*ast.ParenExpr)
			if !ok {
				break
			}
			e = p.X
		}
		id, ok := e.(*ast.Ident)
		if !ok {
			return "", false
		}
		for _, s := range seamNames {
			if id.Name == s {
				return s, true
			}
		}
		return "", false
	}
	allowed := map[*ast.SelectorExpr]bool{}
	ast.Inspect(file, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok || len(call.Args) != 1 {
			return true
		}
		sel, ok := call.Fun.(*ast.SelectorExpr)
		lit, isLit := call.Args[0].(*ast.BasicLit)
		if ok && isLit && sel.Sel.Name == "Open" && lit.Value == strconv.Quote(mountinfoPath) {
			if id, ok := sel.X.(*ast.Ident); ok && names[id.Name] == "os" {
				allowed[sel] = true
			}
		}
		return true
	})
	var bad string
	ast.Inspect(file, func(n ast.Node) bool {
		if bad != "" {
			return false
		}
		switch x := n.(type) {
		case *ast.SelectorExpr:
			id, ok := x.X.(*ast.Ident)
			if !ok {
				return true
			}
			switch names[id.Name] {
			case "os":
				if !allowed[x] && contains(forbiddenOS, x.Sel.Name) {
					bad = "os." + x.Sel.Name
				}
			case "syscall":
				if !contains(allowedSyscall, x.Sel.Name) {
					bad = "syscall." + x.Sel.Name
				}
			}
		case *ast.AssignStmt:
			for _, lhs := range x.Lhs {
				if s, ok := isSeam(lhs); ok {
					bad = "assignment to seam " + s
				}
			}
		case *ast.RangeStmt:
			for _, lhs := range []ast.Expr{x.Key, x.Value} {
				if s, ok := isSeam(lhs); ok {
					bad = "range assignment to seam " + s
				}
			}
		case *ast.IncDecStmt:
			if s, ok := isSeam(x.X); ok {
				bad = "assignment to seam " + s
			}
		case *ast.UnaryExpr:
			if s, ok := isSeam(x.X); ok && x.Op == token.AND {
				bad = "address of seam " + s
			}
		case *ast.ValueSpec:
			for _, id := range x.Names {
				if _, ok := isSeam(id); !ok {
					continue
				}
				if filename != "injection.go" {
					bad = "seam " + id.Name + " declared outside injection.go"
				} else if len(x.Values) != 0 {
					bad = "seam " + id.Name + " has an initializer"
				}
			}
		}
		return bad == ""
	})
	return bad, nil
}

func contains(list []string, s string) bool {
	for _, v := range list {
		if v == s {
			return true
		}
	}
	return false
}

func TestReceiptPubSourceGuard(t *testing.T) {
	_, current, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("cannot locate package source")
	}
	dir := current[:strings.LastIndexAny(current, `/\`)]
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	var checked []string
	for _, e := range entries {
		name := e.Name()
		if e.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		src, err := os.ReadFile(dir + "/" + name)
		if err != nil {
			t.Fatal(err)
		}
		bad, err := guardSource(name, src)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if bad != "" {
			t.Errorf("%s: forbidden %s", name, bad)
		}
		checked = append(checked, name)
	}
	sort.Strings(checked)
	for _, want := range []string{"fsys.go", "injection.go", "inspect.go", "publish.go", "qualify_linux.go", "recover.go"} {
		if !contains(checked, want) {
			t.Fatalf("guard did not check %s (checked %v)", want, checked)
		}
	}
}

func TestReceiptPubSourceGuardSensitivity(t *testing.T) {
	trips := map[string]struct{ file, src string }{
		"os-rename":          {"x.go", `package p; import "os"; func f(){ os.Rename("a", "b") }`},
		"os-remove-all":      {"x.go", `package p; import "os"; func f(){ os.RemoveAll("a") }`},
		"aliased-os":         {"x.go", `package p; import fsys "os"; func f(){ fsys.WriteFile("a", nil, 0600) }`},
		"os-function-value":  {"x.go", `package p; import "os"; var g = os.Link`},
		"os-open-variable":   {"x.go", `package p; import "os"; func f(n string){ os.Open(n) }`},
		"os-open-other":      {"x.go", `package p; import "os"; func f(){ os.Open("/etc/passwd") }`},
		"os-openfile":        {"x.go", `package p; import "os"; func f(){ os.OpenFile("/proc/self/mountinfo", 0, 0) }`},
		"os-open-root":       {"x.go", `package p; import "os"; func f(){ os.OpenRoot("/") }`},
		"dot-os":             {"x.go", `package p; import . "os"; func f(){ Remove("a") }`},
		"syscall-unlink":     {"x.go", `package p; import "syscall"; func f(){ syscall.Unlink("a") }`},
		"syscall-rename":     {"x.go", `package p; import sc "syscall"; func f(){ sc.Rename("a", "b") }`},
		"filepath":           {"x.go", `package p; import "path/filepath"; var _ = filepath.Join`},
		"ioutil":             {"x.go", `package p; import "io/ioutil"; var _ = ioutil.ReadFile`},
		"seam-assign":        {"x.go", `package p; func f(){ linkFault = nil }`},
		"seam-assign-multi":  {"x.go", `package p; func f(){ _, fsyncFault = 1, nil }`},
		"seam-range":         {"x.go", `package p; func f(){ for _, linkFault = range hooks {} }`},
		"seam-parens":        {"x.go", `package p; func f(){ (linkFault) = nil }`},
		"seam-paren-address": {"x.go", `package p; var q = &(linkFault)`},
		"seam-tuple-init":    {"injection.go", `package p; var x, linkFault = hooks()`},
		"seam-address":       {"x.go", `package p; var q = &renameFault`},
		"seam-declared":      {"x.go", `package p; var statfsFault func()`},
		"seam-initialized":   {"injection.go", `package p; var boundaryHook = func(string) error { return nil }`},
		"seam-init-in-group": {"injection.go", `package p; var ( a int; boundaryHook func(string) error = nil )`},
	}
	for name, c := range trips {
		bad, err := guardSource(c.file, []byte(c.src))
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if bad == "" {
			t.Errorf("%s did not trip the source guard", name)
		}
	}
	passes := map[string]struct{ file, src string }{
		"root-ops":    {"x.go", `package p; import "os"; func f(r *os.Root){ r.Rename("a", "b"); r.Remove("a"); r.Link("a", "b"); r.Mkdir("a", 0700) }`},
		"mountinfo":   {"x.go", `package p; import "os"; func f(){ os.Open("/proc/self/mountinfo") }`},
		"os-types":    {"x.go", `package p; import "os"; var _ *os.File; var _ = os.O_CREATE|os.O_EXCL`},
		"syscall-ok":  {"x.go", `package p; import "syscall"; var _ = syscall.EXDEV; var _ syscall.Statfs_t`},
		"seam-read":   {"x.go", `package p; func f() error { if linkFault != nil { return linkFault() }; return nil }`},
		"seam-decl":   {"injection.go", `package p; var ( boundaryHook func(string) error; linkFault func() error )`},
		"other-vars":  {"x.go", `package p; func f(){ hook := 1; hook = 2; _ = &hook }`},
		"io-is-legal": {"x.go", `package p; import "io"; var _ = io.ReadAll`},
	}
	for name, c := range passes {
		bad, err := guardSource(c.file, []byte(c.src))
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if bad != "" {
			t.Errorf("%s incorrectly tripped the source guard: %s", name, bad)
		}
	}
}
