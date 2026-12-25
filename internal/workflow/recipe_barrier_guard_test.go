package workflow

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/parser"
	"go/printer"
	"go/token"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"testing"
)

// The static half of the A7.4 library-boundary barrier rule. See
// TestRecipeBarrierLibraryBoundaryGuard for the contract.

const rbgModule = "github.com/tesseracode/tesserapatch/"

// rbgPackages is every package of this module that store or workflow
// can reach. Parsing fails the guard if an analyzed file imports a
// module package missing here, so no call leaves the analysis unseen.
var rbgPackages = []string{
	"assets",
	"internal/candidate",
	"internal/candidatelock",
	"internal/gitutil",
	"internal/intent",
	"internal/patchobs",
	"internal/provider",
	"internal/receiptslot",
	"internal/recipereceipt",
	"internal/redact",
	"internal/safety",
	"internal/store",
	"internal/workflow",
}

var rbgOSWrites = map[string]bool{
	"Chmod": true, "Chown": true, "Chtimes": true, "Create": true, "CreateTemp": true,
	"Lchown": true, "Link": true, "Mkdir": true, "MkdirAll": true, "MkdirTemp": true,
	"Remove": true, "RemoveAll": true, "Rename": true, "Symlink": true, "Truncate": true,
	"WriteFile": true,
}

var rbgSyscallWrites = map[string]bool{
	"Chmod": true, "Creat": true, "CreateDirectory": true, "DeleteFile": true, "Fchmod": true,
	"Fchmodat": true, "Ftruncate": true, "Link": true, "Linkat": true, "Mkdir": true,
	"Mkdirat": true, "Mkfifo": true, "MoveFile": true, "Pwrite": true, "RemoveDirectory": true,
	"Rename": true, "Renameat": true, "Rmdir": true, "Symlink": true, "Symlinkat": true,
	"Truncate": true, "Unlink": true, "Unlinkat": true, "Write": true, "WriteFile": true,
}

// rbgDecl is one declaration of an analyzed function: a function body,
// or the initializer of a package-level variable, which may hold a
// function that is called through the variable.
type rbgDecl struct {
	file    string
	fd      *ast.FuncDecl // nil for a variable
	body    ast.Node
	imports map[string]string // local name -> import path, module-relative
}

type rbgFunc struct {
	pkg, recv, name string
	decls           []rbgDecl // one per platform variant
}

type rbgEdge struct {
	key  string // an analyzed function the code reaches
	prim string // or a write primitive, or "exec"
}

type rbgIndex struct {
	funcs   map[string]*rbgFunc
	keys    []string
	methods map[string][]string // method name -> keys
	edges   map[string][]rbgEdge
	writes  map[string]string // key -> next hop toward a write
	spawns  map[string]string // key -> next hop toward a subprocess
}

func rbgKey(pkg, recv, name string) string { return pkg + "." + recv + "." + name }

// rbgName spells a key as the tables do: store.Store.Save, workflow.RunDefine.
func rbgName(key string) string {
	parts := strings.Split(key, ".")
	if len(parts) != 3 {
		return key
	}
	if parts[1] == "" {
		return path.Base(parts[0]) + "." + parts[2]
	}
	return path.Base(parts[0]) + "." + parts[1] + "." + parts[2]
}

func rbgSorted[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

func rbgPrint(n ast.Node) string {
	var b bytes.Buffer
	if err := printer.Fprint(&b, token.NewFileSet(), n); err != nil {
		return fmt.Sprintf("<%v>", err)
	}
	return b.String()
}

// rbgReadSources reads the non-test Go files of rbgPackages, for every
// platform, under the module root.
func rbgReadSources(root string) (map[string]map[string]string, error) {
	out := map[string]map[string]string{}
	for _, pkg := range rbgPackages {
		files, err := filepath.Glob(filepath.Join(root, filepath.FromSlash(pkg), "*.go"))
		if err != nil {
			return nil, err
		}
		out[pkg] = map[string]string{}
		for _, f := range files {
			if strings.HasSuffix(f, "_test.go") {
				continue
			}
			data, err := os.ReadFile(f)
			if err != nil {
				return nil, err
			}
			out[pkg][filepath.Base(f)] = string(data)
		}
		if len(out[pkg]) == 0 {
			return nil, fmt.Errorf("%s: no Go files", pkg)
		}
	}
	return out, nil
}

func rbgRecv(fd *ast.FuncDecl) string {
	if fd.Recv == nil || len(fd.Recv.List) == 0 {
		return ""
	}
	t := fd.Recv.List[0].Type
	if st, ok := t.(*ast.StarExpr); ok {
		t = st.X
	}
	switch tt := t.(type) {
	case *ast.IndexExpr:
		t = tt.X
	case *ast.IndexListExpr:
		t = tt.X
	}
	if id, ok := t.(*ast.Ident); ok {
		return id.Name
	}
	return "?"
}

// rbgParse indexes sources (package -> file -> source) and computes
// which functions can reach a write or a subprocess. The problems name
// imports of module packages that sources does not include.
func rbgParse(sources map[string]map[string]string) (*rbgIndex, []string, error) {
	x := &rbgIndex{funcs: map[string]*rbgFunc{}, methods: map[string][]string{}, edges: map[string][]rbgEdge{}}
	var problems []string
	fset := token.NewFileSet()
	add := func(pkg, recv, name string, d rbgDecl) {
		k := rbgKey(pkg, recv, name)
		f := x.funcs[k]
		if f == nil {
			f = &rbgFunc{pkg: pkg, recv: recv, name: name}
			x.funcs[k] = f
			x.keys = append(x.keys, k)
			if recv != "" {
				x.methods[name] = append(x.methods[name], k)
			}
		}
		f.decls = append(f.decls, d)
	}
	for _, pkg := range rbgSorted(sources) {
		for _, file := range rbgSorted(sources[pkg]) {
			af, err := parser.ParseFile(fset, pkg+"/"+file, sources[pkg][file], parser.SkipObjectResolution)
			if err != nil {
				return nil, nil, err
			}
			imports := map[string]string{}
			for _, im := range af.Imports {
				p, err := strconv.Unquote(im.Path.Value)
				if err != nil {
					return nil, nil, err
				}
				if rel, ok := strings.CutPrefix(p, rbgModule); ok {
					p = rel
					if _, ok := sources[p]; !ok {
						problems = append(problems, fmt.Sprintf("%s/%s imports %s, which the guard does not analyze; add it to rbgPackages", pkg, file, p))
					}
				}
				local := p[strings.LastIndex(p, "/")+1:]
				if im.Name != nil {
					local = im.Name.Name
				}
				imports[local] = p
			}
			for _, decl := range af.Decls {
				switch d := decl.(type) {
				case *ast.FuncDecl:
					if d.Body != nil {
						add(pkg, rbgRecv(d), d.Name.Name, rbgDecl{file: file, fd: d, body: d.Body, imports: imports})
					}
				case *ast.GenDecl:
					if d.Tok != token.VAR {
						continue
					}
					for _, spec := range d.Specs {
						vs := spec.(*ast.ValueSpec)
						for i, n := range vs.Names {
							if i < len(vs.Values) && n.Name != "_" {
								add(pkg, "", n.Name, rbgDecl{file: file, body: vs.Values[i], imports: imports})
							}
						}
					}
				}
			}
		}
	}
	sort.Strings(x.keys)
	for _, k := range x.keys {
		f := x.funcs[k]
		for _, d := range f.decls {
			x.edges[k] = append(x.edges[k], x.edgesOf(f.pkg, d, d.body)...)
		}
	}
	x.writes = x.reach(false)
	x.spawns = x.reach(true)
	return x, problems, nil
}

// rbgTypes maps the receiver and parameter names of d to their named
// type, as package + "." + type.
func rbgTypes(pkg string, d rbgDecl) map[string]string {
	out := map[string]string{}
	if d.fd == nil {
		return out
	}
	for _, fl := range []*ast.FieldList{d.fd.Recv, d.fd.Type.Params} {
		if fl == nil {
			continue
		}
		for _, f := range fl.List {
			t := f.Type
			if st, ok := t.(*ast.StarExpr); ok {
				t = st.X
			}
			typ := ""
			switch tt := t.(type) {
			case *ast.Ident:
				typ = pkg + "." + tt.Name
			case *ast.SelectorExpr:
				if id, ok := tt.X.(*ast.Ident); ok && d.imports[id.Name] != "" {
					typ = d.imports[id.Name] + "." + tt.Sel.Name
				}
			}
			for _, n := range f.Names {
				if typ != "" {
					out[n.Name] = typ
				}
			}
		}
	}
	return out
}

// rbgFlagWrites reports whether an open-flag expression can write; an
// expression naming no O_ flag at all is assumed to.
func rbgFlagWrites(e ast.Expr) bool {
	write, seen := false, false
	ast.Inspect(e, func(n ast.Node) bool {
		if s, ok := n.(*ast.SelectorExpr); ok && strings.HasPrefix(s.Sel.Name, "O_") {
			seen = true
			switch s.Sel.Name {
			case "O_WRONLY", "O_RDWR", "O_CREATE", "O_CREAT", "O_TRUNC", "O_APPEND", "O_EXCL":
				write = true
			}
		}
		return true
	})
	return write || !seen
}

func rbgImports(d rbgDecl, pkg string) bool {
	for _, p := range d.imports {
		if p == pkg {
			return true
		}
	}
	return false
}

// edgesOf lists the analyzed functions and primitives that nodes, inside
// declaration d of package pkg, call or take as a value.
func (x *rbgIndex) edgesOf(pkg string, d rbgDecl, nodes ...ast.Node) []rbgEdge {
	types := rbgTypes(pkg, d)
	var out []rbgEdge
	edge := func(k string) bool {
		if x.funcs[k] == nil {
			return false
		}
		out = append(out, rbgEdge{key: k})
		return true
	}
	prim := func(p string) { out = append(out, rbgEdge{prim: p}) }
	// sel resolves a selector that is called (call != nil) or used as a value.
	sel := func(f *ast.SelectorExpr, call *ast.CallExpr) {
		name := f.Sel.Name
		if id, ok := f.X.(*ast.Ident); ok {
			if p, ok := d.imports[id.Name]; ok && types[id.Name] == "" {
				switch {
				case p == "os" && rbgOSWrites[name]:
					prim("os." + name)
				case p == "os" && name == "OpenFile":
					if call == nil || len(call.Args) < 2 || rbgFlagWrites(call.Args[1]) {
						prim("os.OpenFile(write)")
					}
				case p == "io/ioutil" && (name == "WriteFile" || name == "TempFile" || name == "TempDir"):
					prim("ioutil." + name)
				case p == "syscall" && rbgSyscallWrites[name]:
					prim("syscall." + name)
				case p == "syscall" && (name == "Open" || name == "Openat"):
					if call == nil || len(call.Args) < 2 || rbgFlagWrites(call.Args[len(call.Args)-2]) {
						prim("syscall." + name + "(write)")
					}
				case p == "os/exec" && (name == "Command" || name == "CommandContext"):
					prim("exec")
				default:
					edge(rbgKey(p, "", name))
				}
				return
			}
			if t := types[id.Name]; t != "" {
				i := strings.LastIndex(t, ".")
				if edge(rbgKey(t[:i], t[i+1:], name)) {
					return
				}
			}
		}
		var reachable []string
		for _, k := range x.methods[name] {
			if p := x.funcs[k].pkg; p == pkg || rbgImports(d, p) {
				reachable = append(reachable, k)
			}
		}
		switch {
		case (pkg == "internal/store" || rbgImports(d, "internal/store")) && edge(rbgKey("internal/store", "Store", name)):
		case len(reachable) == 1:
			edge(reachable[0])
		case call != nil && (rbgOSWrites[name] || name == "OpenFile"):
			prim("?." + name)
		}
	}
	var visit func(n ast.Node) bool
	visit = func(n ast.Node) bool {
		switch v := n.(type) {
		case *ast.CallExpr:
			f, ok := v.Fun.(*ast.SelectorExpr)
			if !ok {
				return true
			}
			sel(f, v)
			ast.Inspect(f.X, visit)
			for _, a := range v.Args {
				ast.Inspect(a, visit)
			}
			return false
		case *ast.SelectorExpr:
			sel(v, nil)
			ast.Inspect(v.X, visit)
			return false
		case *ast.Ident:
			edge(rbgKey(pkg, "", v.Name))
		}
		return true
	}
	for _, n := range nodes {
		ast.Inspect(n, visit)
	}
	return out
}

// reach maps each function that can reach a write (spawn: a subprocess)
// to the next hop on one such path, by fixed point over sorted keys.
func (x *rbgIndex) reach(spawn bool) map[string]string {
	out := map[string]string{}
	for _, k := range x.keys {
		for _, e := range x.edges[k] {
			if e.prim != "" && (e.prim == "exec") == spawn {
				out[k] = e.prim
				break
			}
		}
	}
	for changed := true; changed; {
		changed = false
		for _, k := range x.keys {
			if _, ok := out[k]; ok {
				continue
			}
			for _, e := range x.edges[k] {
				if _, ok := out[e.key]; ok && e.key != "" {
					out[k] = e.key
					changed = true
					break
				}
			}
		}
	}
	return out
}

// path spells one write or subprocess path from k.
func (x *rbgIndex) path(k string, via map[string]string) string {
	var hops []string
	for i := 0; i < 16; i++ {
		next, ok := via[k]
		if !ok {
			break
		}
		if x.funcs[next] == nil {
			hops = append(hops, next)
			break
		}
		hops = append(hops, rbgName(next))
		k = next
	}
	return strings.Join(hops, " -> ")
}

// effect describes the write or subprocess that edge e can reach.
func (x *rbgIndex) effect(e rbgEdge) string {
	switch {
	case e.prim != "":
		return e.prim
	case x.writes[e.key] != "":
		return rbgName(e.key) + " -> " + x.path(e.key, x.writes)
	case x.spawns[e.key] != "":
		return rbgName(e.key) + " -> " + x.path(e.key, x.spawns)
	}
	return ""
}

type rbgGate struct {
	index int    // body statement holding the barrier
	arg   string // the barrier's argument, as printed
	allow string // the one function statements before the barrier may call although it can reach a write
}

type rbgDelegate struct {
	call   string // the first statement's callee, as printed
	target string // the gated function it names
}

type rbgTables struct {
	gated     map[string]rbgGate
	delegates map[string]rbgDelegate
	reads     map[string]bool   // true: runs read-only git
	outside   map[string]string // writer that is not a boundary -> why
}

func rbgExported(f *rbgFunc) bool {
	return ast.IsExported(f.name) && (f.recv == "" || ast.IsExported(f.recv))
}

// boundary reports whether f is a library boundary: a store or workflow
// function that takes the store, as receiver or parameter, or a
// parameter named for a root.
func (x *rbgIndex) boundary(f *rbgFunc) bool {
	d := f.decls[0]
	if d.fd == nil || f.pkg != "internal/store" && f.pkg != "internal/workflow" {
		return false
	}
	if f.pkg == "internal/store" && f.recv == "Store" {
		return true
	}
	for _, p := range d.fd.Type.Params.List {
		if st, ok := p.Type.(*ast.StarExpr); ok {
			switch t := st.X.(type) {
			case *ast.Ident:
				if f.pkg == "internal/store" && t.Name == "Store" {
					return true
				}
			case *ast.SelectorExpr:
				if id, ok := t.X.(*ast.Ident); ok && d.imports[id.Name] == "internal/store" && t.Sel.Name == "Store" {
					return true
				}
			}
		}
		for _, n := range p.Names {
			if strings.Contains(strings.ToLower(n.Name), "root") {
				return true
			}
		}
	}
	return false
}

// rbgAudit returns every way the tables and the code disagree.
func rbgAudit(x *rbgIndex, tb rbgTables) []string {
	var problems []string
	fail := func(format string, args ...any) { problems = append(problems, fmt.Sprintf(format, args...)) }
	byName := map[string]string{}
	population := map[string]bool{}
	targets := map[string]bool{}
	for _, dl := range tb.delegates {
		targets[dl.target] = true
	}
	for _, k := range x.keys {
		f := x.funcs[k]
		name := rbgName(k)
		byName[name] = k
		if f.pkg != "internal/store" && f.pkg != "internal/workflow" || !rbgExported(f) {
			continue
		}
		if x.boundary(f) {
			population[name] = true
			n := 0
			if _, ok := tb.gated[name]; ok {
				n++
			}
			if _, ok := tb.delegates[name]; ok {
				n++
			}
			if _, ok := tb.reads[name]; ok {
				n++
			}
			if n != 1 {
				fail("%s: library boundary classified %d times; gate it, or list it as a delegate or a reader", name, n)
			}
			continue
		}
		_, listed := tb.outside[name]
		switch w := x.writes[k]; {
		case w != "" && !listed:
			fail("%s can write (%s) but takes no store or root: gate it or justify it in rbgOutside", name, x.path(k, x.writes))
		case w == "" && listed:
			fail("%s: stale rbgOutside entry; it can no longer write", name)
		}
	}
	for _, name := range rbgSorted(tb.outside) {
		if _, ok := byName[name]; !ok || population[name] {
			fail("%s: rbgOutside entry is not an exported store or workflow function outside the boundaries", name)
		}
	}
	for _, name := range rbgSorted(tb.gated) {
		k, ok := byName[name]
		if !ok || !population[name] && !targets[name] {
			fail("%s: gated entry is neither a library boundary nor a delegate target", name)
			continue
		}
		f := x.funcs[k]
		for _, d := range f.decls {
			if msg := x.checkGate(f.pkg, d, tb.gated[name]); msg != "" {
				fail("%s (%s): %s", name, d.file, msg)
			}
		}
	}
	for _, name := range rbgSorted(tb.delegates) {
		k, ok := byName[name]
		if !ok || !population[name] {
			fail("%s: delegate entry is not a library boundary", name)
			continue
		}
		dl := tb.delegates[name]
		if _, ok := tb.gated[dl.target]; !ok {
			fail("%s delegates to %s, which is not gated", name, dl.target)
		}
		f := x.funcs[k]
		for _, d := range f.decls {
			if msg := x.checkDelegate(f.pkg, d, dl); msg != "" {
				fail("%s (%s): %s", name, d.file, msg)
			}
		}
	}
	for _, name := range rbgSorted(tb.reads) {
		k, ok := byName[name]
		if !ok || !population[name] {
			fail("%s: reader entry is not a library boundary", name)
			continue
		}
		if x.writes[k] != "" {
			fail("%s is listed as a reader but can write: %s", name, x.path(k, x.writes))
		}
		if git := x.spawns[k] != ""; git != tb.reads[name] {
			fail("%s: runs a subprocess = %v, table says %v (%s)", name, git, tb.reads[name], x.path(k, x.spawns))
		}
	}
	return problems
}

// checkGate checks that statement g.index of d is the barrier, that it
// returns its error, and that nothing before it writes or spawns.
func (x *rbgIndex) checkGate(pkg string, d rbgDecl, g rbgGate) string {
	if d.fd == nil {
		return "not a function"
	}
	body := d.fd.Body.List
	if g.index >= len(body) {
		return fmt.Sprintf("no statement %d", g.index)
	}
	const shape = "is not `if err := <barrier>(<arg>); err != nil { ... return }`"
	is, ok := body[g.index].(*ast.IfStmt)
	if !ok || is.Init == nil || is.Else != nil {
		return fmt.Sprintf("statement %d %s", g.index, shape)
	}
	as, ok := is.Init.(*ast.AssignStmt)
	if !ok || as.Tok != token.DEFINE || len(as.Lhs) != 1 || len(as.Rhs) != 1 || rbgPrint(as.Lhs[0]) != "err" {
		return fmt.Sprintf("statement %d %s", g.index, shape)
	}
	call, ok := as.Rhs[0].(*ast.CallExpr)
	if !ok || len(call.Args) != 1 {
		return fmt.Sprintf("statement %d %s", g.index, shape)
	}
	switch fn := call.Fun.(type) {
	case *ast.Ident:
		if pkg != "internal/workflow" || fn.Name != "checkRecipeBarrier" {
			return "barrier call is " + fn.Name
		}
	case *ast.SelectorExpr:
		id, ok := fn.X.(*ast.Ident)
		if !ok || d.imports[id.Name] != "internal/recipereceipt" || fn.Sel.Name != "CheckPendingRecipeLanes" {
			return "barrier call is " + rbgPrint(fn)
		}
	default:
		return "barrier call is " + rbgPrint(call.Fun)
	}
	if got := rbgPrint(call.Args[0]); got != g.arg {
		return fmt.Sprintf("barrier checks %s, want %s", got, g.arg)
	}
	if rbgPrint(is.Cond) != "err != nil" {
		return "barrier condition is " + rbgPrint(is.Cond)
	}
	if !rbgReturnsErr(is.Body) {
		return "barrier does not return its error"
	}
	var prelude []ast.Node
	for _, st := range body[:g.index] {
		prelude = append(prelude, st)
	}
	allowed := false
	for _, e := range x.edgesOf(pkg, d, prelude...) {
		eff := x.effect(e)
		switch {
		case eff == "":
		case e.key != "" && rbgName(e.key) == g.allow:
			allowed = true
		default:
			return "statements before the barrier can reach " + eff
		}
	}
	if g.allow != "" && !allowed {
		return "stale allowance: nothing before the barrier calls " + g.allow + " or it can no longer write"
	}
	return ""
}

func rbgMentions(n ast.Node, name string) bool {
	found := false
	ast.Inspect(n, func(n ast.Node) bool {
		if id, ok := n.(*ast.Ident); ok && id.Name == name {
			found = true
		}
		return !found
	})
	return found
}

// rbgReturnsErr reports whether a barrier's error block is
// `return ..., err, ...`, or one assignment storing err in what the
// following return yields.
func rbgReturnsErr(b *ast.BlockStmt) bool {
	list := b.List
	if len(list) == 0 || len(list) > 2 {
		return false
	}
	ret, ok := list[len(list)-1].(*ast.ReturnStmt)
	if !ok {
		return false
	}
	if len(list) == 1 {
		return rbgMentions(ret, "err")
	}
	as, ok := list[0].(*ast.AssignStmt)
	if !ok || as.Tok != token.ASSIGN || len(as.Lhs) != 1 || len(as.Rhs) != 1 || !rbgMentions(as.Rhs[0], "err") {
		return false
	}
	root := as.Lhs[0]
	for {
		if s, ok := root.(*ast.SelectorExpr); ok {
			root = s.X
		} else if ix, ok := root.(*ast.IndexExpr); ok {
			root = ix.X
		} else {
			break
		}
	}
	id, ok := root.(*ast.Ident)
	return ok && id.Name != "_" && rbgMentions(ret, id.Name)
}

// checkDelegate checks that d's first statement calls dl.call, which
// resolves to dl.target, with arguments that call nothing.
func (x *rbgIndex) checkDelegate(pkg string, d rbgDecl, dl rbgDelegate) string {
	if d.fd == nil || len(d.fd.Body.List) == 0 {
		return "empty body"
	}
	var call *ast.CallExpr
	switch st := d.fd.Body.List[0].(type) {
	case *ast.ReturnStmt:
		if len(st.Results) == 1 {
			call, _ = st.Results[0].(*ast.CallExpr)
		}
	case *ast.AssignStmt:
		if len(st.Rhs) == 1 {
			call, _ = st.Rhs[0].(*ast.CallExpr)
		}
	case *ast.ExprStmt:
		call, _ = st.X.(*ast.CallExpr)
	}
	if call == nil || rbgPrint(call.Fun) != dl.call {
		return "first statement does not call " + dl.call
	}
	for _, a := range call.Args {
		calls := false
		ast.Inspect(a, func(n ast.Node) bool {
			_, ok := n.(*ast.CallExpr)
			calls = calls || ok
			return !calls
		})
		if calls {
			return "an argument to " + dl.call + " is computed by a call before the barrier"
		}
	}
	for _, e := range x.edgesOf(pkg, d, call.Fun) {
		if e.key != "" && rbgName(e.key) == dl.target {
			return ""
		}
	}
	return dl.call + " does not resolve to " + dl.target
}

// TestRecipeBarrierLibraryBoundaryGuard pins the library half of ADR-013
// A7.4's barrier rule: "check at CLI dispatch and at library
// transaction/consumer boundaries".
//
// A library boundary is an exported store or workflow function that
// takes the store, as receiver or parameter, or a parameter named for a
// root. Each is classified exactly once in rbgShipped:
//
//   - gated: body statement index is
//     `if err := <barrier>(<arg>); err != nil { return ..., err }`, the
//     barrier being checkRecipeBarrier or
//     recipereceipt.CheckPendingRecipeLanes (the block may first store err
//     in what it returns), and nothing before it reaching a write or a
//     subprocess, except through the one callee an entry allows, with its
//     reason beside the entry;
//   - a delegate: its first statement calls a gated function, with
//     arguments that call nothing;
//   - a reader: it can reach no write. A reader that runs git says so,
//     and must only read (CheckAppliedOnly, which only reads, is gated
//     because A7.4 lists apply/preview).
//
// Any other exported store or workflow function that can reach a write
// must be justified in rbgShipped.outside. Stale entries fail as well.
//
// "Can reach a write" is a conservative call graph over every package of
// this module that store and workflow import. It follows calls,
// function and method values, and package-level variables; it resolves
// a method by the declared receiver or parameter type, then by the
// store's method of that name, then by a unique method name among the
// packages the file imports, and otherwise counts a write-named call as
// a write. It cannot see:
//   - writes through interface values, such as store's intent-archive
//     purge through a caller-supplied IntentArchiveStorage, whose shipped
//     implementation only CLI commands build, behind the dispatch barrier;
//   - what a subprocess changes; git is pinned per reader instead, and
//     the worktree-mutating git paths sit behind gated entries;
//   - reflection, assembly and cgo.
//
// TestRecipeBarrierLibraryConsumers is the runtime half: it calls every
// gated function and delegate against pending and unrecognized lanes.
func TestRecipeBarrierLibraryBoundaryGuard(t *testing.T) {
	sources, err := rbgReadSources(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	x, problems, err := rbgParse(sources)
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range append(problems, rbgAudit(x, rbgShipped)...) {
		t.Error(p)
	}
}

const rbgGlobalConfig = "user-global configuration, not workspace state; the exempt copilot login/logout write it"

var rbgShipped = rbgTables{
	gated: map[string]rbgGate{
		"store.Init":                                     {index: 2, arg: "absRoot"},
		"store.AppendReconcileEvidence":                  {arg: "s.Root"},
		"store.AppendReconcileRevision":                  {arg: "s.Root"},
		"store.SaveClaims":                               {arg: "s.Root"},
		"store.SavePatchGenerations":                     {arg: "s.Root"},
		"store.SaveResources":                            {arg: "s.Root"},
		"store.Store.AddFeature":                         {arg: "s.Root"},
		"store.Store.AdvanceStateManuallyWithCheckpoint": {arg: "s.Root"},
		"store.Store.EnsureResourceCaptureTree":          {arg: "s.Root"},
		"store.Store.ListFeatureEntries":                 {arg: "s.Root"},
		"store.Store.ListFeatures":                       {arg: "s.Root"},
		"store.Store.MarkFeatureState":                   {arg: "s.Root"},
		"store.Store.PublishBatch":                       {index: 1, arg: "s.Root"},
		"store.Store.PurgeSession":                       {arg: "s.Root"},
		"store.Store.RefreshFeaturesIndex":               {arg: "s.Root"},
		"store.Store.RemoveFeature":                      {arg: "s.Root"},
		"store.Store.SaveApplySession":                   {arg: "s.Root"},
		"store.Store.SaveConfig":                         {arg: "s.Root"},
		"store.Store.SaveContextSummary":                 {arg: "s.Root"},
		"store.Store.SaveFeatureStatus":                  {arg: "s.Root"},
		"store.Store.SaveLandingStatus":                  {arg: "s.Root"},
		"store.Store.SaveSession":                        {arg: "s.Root"},
		"store.Store.SweepTrackedTempArtifacts":          {arg: "s.Root"},
		"store.Store.WriteArtifact":                      {arg: "s.Root"},
		"store.Store.WriteArtifactAtomic":                {arg: "s.Root"},
		"store.Store.WriteFeatureFile":                   {arg: "s.Root"},
		"store.Store.WritePatch":                         {arg: "s.Root"},
		"store.Store.WriteVerifyRecord":                  {arg: "s.Root"},
		"store.Store.WriteVerifyRecordFrom":              {arg: "s.Root"},

		"workflow.AcceptOperationCandidate":                 {arg: "s"},
		"workflow.AcceptShadow":                             {index: 1, arg: "s"},
		"workflow.AppendPatchGenerationForFeature":          {arg: "s"},
		"workflow.AppendRetirementCleanupRevisions":         {arg: "s"},
		"workflow.AutogenRecipeForRecord":                   {arg: "s"},
		"workflow.CheckAppliedOnly":                         {arg: "s"},
		"workflow.ClearOperationCandidateRejections":        {arg: "s"},
		"workflow.DiffOperationCandidate":                   {arg: "s"},
		"workflow.DryRunRecipe":                             {index: 1, arg: "s"},
		"workflow.EnsureLocalGitignoreRuleStatus":           {arg: "repoRoot"},
		"workflow.LoadGenerationHistory":                    {arg: "s"},
		"workflow.LoadGenerationStatus":                     {arg: "s"},
		"workflow.LoadRecipe":                               {arg: "s"},
		"workflow.PreflightGenerationDependencies":          {arg: "s"},
		"workflow.PublishCoverage":                          {arg: "s"},
		"workflow.ReadLandEvidence":                         {arg: "s"},
		"workflow.RefreshAfterAccept":                       {arg: "s"},
		"workflow.RefuseReconcileCandidateRecovery":         {arg: "s"},
		"workflow.RefuseResolverActionWhenCandidatePending": {arg: "s"},
		"workflow.RejectOperationCandidate":                 {arg: "s"},
		"workflow.ResumeOperationCandidateRecovery":         {arg: "s"},
		"workflow.RunAnalysis":                              {arg: "s"},
		"workflow.RunConflictResolve":                       {arg: "s"},
		"workflow.RunDefine":                                {arg: "s"},
		// Usage errors precede the barrier (OL-D89 D63). selectDoctorChecks
		// only builds the check registry, taking the checks as values; they
		// run after the barrier.
		"workflow.RunDoctor":                  {index: 4, arg: "s", allow: "workflow.selectDoctorChecks"},
		"workflow.RunExplore":                 {arg: "s"},
		"workflow.RunImplement":               {arg: "s"},
		"workflow.RunReconcile":               {arg: "s"},
		"workflow.RunVerify":                  {index: 2, arg: "s"},
		"workflow.RunVerifyAll":               {index: 2, arg: "s"},
		"workflow.executeRecipeWithOperation": {index: 1, arg: "s"},
	},
	delegates: map[string]rbgDelegate{
		"store.Store.AdvanceStateManually":  {call: "s.AdvanceStateManuallyWithCheckpoint", target: "store.Store.AdvanceStateManuallyWithCheckpoint"},
		"workflow.EnsureLocalGitignoreRule": {call: "EnsureLocalGitignoreRuleStatus", target: "workflow.EnsureLocalGitignoreRuleStatus"},
		"workflow.ExecuteRecipe":            {call: "executeRecipeWithOperation", target: "workflow.executeRecipeWithOperation"},
	},
	reads: map[string]bool{
		"store.CollectBrokenRefs":        true,
		"store.CollectDependentSHAs":     false,
		"store.LoadClaims":               false,
		"store.LoadPatchGenerations":     false,
		"store.LoadReconcileEvidence":    false,
		"store.LoadReconcileRevisions":   false,
		"store.LoadResources":            false,
		"store.LoadUpstreamLock":         false,
		"store.MatchClaim":               false,
		"store.NewFeatureSnapshot":       false,
		"store.NormalizeClaimPath":       false,
		"store.NormalizeClaimPathShape":  false,
		"store.Open":                     false,
		"store.ResolveActorIn":           true,
		"store.ValidateAllFeatures":      true,
		"store.ValidateDependencies":     true,
		"store.ValidateDependenciesWith": true,

		"store.Store.CheckRecipeStatusOwner":    false,
		"store.Store.ClaimsPath":                false,
		"store.Store.ConfigPath":                false,
		"store.Store.FeatureContextDir":         false,
		"store.Store.FeatureContextSummaryPath": false,
		"store.Store.FeatureExists":             false,
		"store.Store.HasPatchingInstructions":   false,
		"store.Store.ListSessions":              false,
		"store.Store.LoadBatch":                 false,
		"store.Store.LoadConfig":                false,
		"store.Store.LoadContextSummary":        false,
		"store.Store.LoadCurrentPointer":        false,
		"store.Store.LoadFeatureStatus":         false,
		"store.Store.LoadMergedConfig":          false,
		"store.Store.LoadSession":               false,
		"store.Store.LocalCaptureDir":           false,
		"store.Store.LocalDir":                  false,
		"store.Store.NextPatchNumber":           false,
		"store.Store.PatchGenerationsPath":      false,
		"store.Store.ReadFeatureFile":           false,
		"store.Store.ReconcileEvidencePath":     false,
		"store.Store.ReconcileRevisionsPath":    false,
		"store.Store.ResourceBatchPath":         false,
		"store.Store.ResourceBatchesDir":        false,
		"store.Store.ResourceCapturesDir":       false,
		"store.Store.ResourceCurrentPath":       false,
		"store.Store.ResourceCurrentTempPath":   false,
		"store.Store.ResourcesPath":             false,
		"store.Store.SessionDir":                false,
		"store.Store.SessionManifestPath":       false,
		"store.Store.TpatchDir":                 false,
		"store.Store.UpstreamLockPath":          false,

		"workflow.AssessRecipeCoverage":                     true,
		"workflow.ProveCommittedCompact":                    true,
		"workflow.BuildCommittedCompactImages":              true,
		"workflow.CompareCompactTarget":                     true,
		"workflow.RecheckCommittedCompact":                  true,
		"workflow.AuditRetirement":                          true,
		"workflow.CaptureRecordDiffStat":                    true,
		"workflow.CheckDependencyGate":                      false,
		"workflow.CheckDependencyGateSnapshot":              false,
		"workflow.CheckGenerationDependencyGate":            false,
		"workflow.CheckImplementOwner":                      false,
		"workflow.CheckRecipeSlotTargets":                   false,
		"workflow.ClassifyFileNovelty":                      true,
		"workflow.ComposeLabels":                            false,
		"workflow.DeriveFreshnessLabel":                     false,
		"workflow.DeriveSupersessionLabels":                 false,
		"workflow.DetectHunkOverlap":                        true,
		"workflow.DetectReconcileLaterTouchWarnings":        false,
		"workflow.DetectReconcileLaterTouchWarningsByOwner": false,
		"workflow.DetectRecordAmendOrphans":                 true,
		"workflow.DetectRecordLaterTouchWarnings":           false,
		"workflow.EffectiveReconcileSlugs":                  false,
		"workflow.EnsureDoctorBackup":                       false,
		"workflow.EnsureLocalIgnoreContract":                true,
		"workflow.IsFeatureSuperseded":                      false,
		"workflow.ObserveCoveragePublication":               true,
		"workflow.ObserveImplementCheckpoint":               true,
		"workflow.ParentGenerationStale":                    false,
		"workflow.ParentGenerationStaleDependencies":        false,
		"workflow.PlanDefaultRecord":                        true,
		"workflow.PlanReconcile":                            false,
		"workflow.PlanRecord":                               true,
		"workflow.RecipeExecutePreflight":                   true,
		"workflow.ReconstructEditedCoverage":                false,
		"workflow.ScanRecordCollisions":                     false,
		"workflow.SnapshotRecipeCoverage":                   false,
		"workflow.StoreLocalCaptureDir":                     false,
	},
	outside: map[string]string{
		"store.AcknowledgeCopilotAUP":         rbgGlobalConfig,
		"store.AcknowledgeCopilotNativeOptIn": rbgGlobalConfig,
		"store.SaveGlobalConfig":              rbgGlobalConfig,
		"store.MkdirAllAndSyncChain":          "path-generic durability helper; its feature-state caller EnsureResourceCaptureTree is gated",
		"workflow.GenerateWithRetry":          "writes raw responses only through RetryOptions.Store.WriteArtifact, which is gated",
		"workflow.DoctorCheckIDs":             "analysis over-approximation: takes the doctor checks as values but never runs them",
		"workflow.ValidateDoctorCheckIDs":     "analysis over-approximation: takes the doctor checks as values but never runs them",
	},
}

// rbgFixture is a minimal module the guard accepts: a gated store writer
// behind a seam variable, a delegate, two readers, a gated workflow
// entry and a pure exported helper.
func rbgFixture() (map[string]map[string]string, rbgTables) {
	sources := map[string]map[string]string{
		"internal/recipereceipt": {"lanes.go": `package recipereceipt

import "os"

func CheckPendingRecipeLanes(root string) error {
	_, err := os.Stat(root)
	return err
}
`},
		"internal/store": {"store.go": `package store

import (
	"os"
	"os/exec"

	"github.com/tesseracode/tesserapatch/internal/recipereceipt"
)

type Store struct{ Root string }

var writeFile = os.WriteFile

func (s *Store) Save(b []byte) error {
	if err := recipereceipt.CheckPendingRecipeLanes(s.Root); err != nil {
		return err
	}
	return writeFile(s.Root+"/x", b, 0o644)
}

func (s *Store) Touch() error { return s.Save(nil) }

func (s *Store) Load() ([]byte, error) { return os.ReadFile(s.Root + "/x") }

func Path(root string) string { return root + "/x" }

func Join(a, b string) string { return a + b }

func apply(f func(string) error, p string) error { return f(p) }

func remove(p string) error { return os.Remove(p) }

func probe() error { return exec.Command("true").Run() }
`},
		"internal/workflow": {"run.go": `package workflow

import (
	"github.com/tesseracode/tesserapatch/internal/recipereceipt"
	"github.com/tesseracode/tesserapatch/internal/store"
)

func checkRecipeBarrier(s *store.Store) error {
	return recipereceipt.CheckPendingRecipeLanes(s.Root)
}

func Run(s *store.Store) error {
	if err := checkRecipeBarrier(s); err != nil {
		return err
	}
	return s.Touch()
}
`},
	}
	return sources, rbgTables{
		gated: map[string]rbgGate{
			"store.Store.Save": {arg: "s.Root"},
			"workflow.Run":     {arg: "s"},
		},
		delegates: map[string]rbgDelegate{
			"store.Store.Touch": {call: "s.Save", target: "store.Store.Save"},
		},
		reads:   map[string]bool{"store.Store.Load": false, "store.Path": false},
		outside: map[string]string{},
	}
}

// TestRecipeBarrierLibraryBoundaryGuardRejects proves the guard fails
// for each way a library boundary can lose or bypass the barrier, and
// for each stale or wrong table entry.
func TestRecipeBarrierLibraryBoundaryGuardRejects(t *testing.T) {
	check := func(t *testing.T, sources map[string]map[string]string, tb rbgTables) []string {
		t.Helper()
		x, problems, err := rbgParse(sources)
		if err != nil {
			t.Fatal(err)
		}
		return append(problems, rbgAudit(x, tb)...)
	}
	sources, tb := rbgFixture()
	if got := check(t, sources, tb); len(got) != 0 {
		t.Fatalf("the clean fixture fails the guard: %q", got)
	}
	type edit struct{ pkg, file, old, new string } // empty old appends
	const (
		st      = "internal/store"
		wf      = "internal/workflow"
		barrier = "if err := recipereceipt.CheckPendingRecipeLanes(s.Root); err != nil {\n\t\treturn err\n\t}\n\t"
		load    = "func (s *Store) Load() ([]byte, error) { return os.ReadFile(s.Root + \"/x\") }"
	)
	reader := func(body string) []edit {
		return []edit{{st, "store.go", load, "func (s *Store) Load() ([]byte, error) { " + body + " }"}}
	}
	cases := []struct {
		name  string
		edits []edit
		table func(*rbgTables)
		want  string
	}{
		{name: "barrier removed", edits: []edit{{st, "store.go", barrier, ""}}, want: "statement 0 is not"},
		{name: "barrier missing in a platform variant", edits: []edit{{st, "save_windows.go", "", "package store\n\nfunc (s *Store) Save(b []byte) error { return writeFile(s.Root, b, 0o644) }\n"}}, want: "(save_windows.go): statement 0 is not"},
		{name: "barrier at another index", table: func(tb *rbgTables) { tb.gated["store.Store.Save"] = rbgGate{index: 1, arg: "s.Root"} }, want: "statement 1 is not"},
		{name: "barrier on another root", edits: []edit{{st, "store.go", "CheckPendingRecipeLanes(s.Root)", `CheckPendingRecipeLanes(".")`}}, want: `barrier checks "."`},
		{name: "another function as barrier", edits: []edit{{wf, "run.go", "err := checkRecipeBarrier(s); err", "err := validate(s); err"}}, want: "barrier call is validate"},
		{name: "another package function as barrier", edits: []edit{{st, "store.go", "recipereceipt.CheckPendingRecipeLanes(s.Root); err", "recipereceipt.CheckLanes(s.Root); err"}}, want: "barrier call is recipereceipt.CheckLanes"},
		{name: "barrier error swallowed", edits: []edit{{wf, "run.go", "\t\treturn err\n", "\t\t_ = err\n\t\treturn nil\n"}}, want: "does not return its error"},
		{name: "write before the barrier", edits: []edit{{st, "store.go", "error {\n\tif err", "error {\n\t_ = writeFile(s.Root, b, 0o644)\n\tif err"}}, table: func(tb *rbgTables) { tb.gated["store.Store.Save"] = rbgGate{index: 1, arg: "s.Root"} }, want: "before the barrier can reach store.writeFile -> os.WriteFile"},
		{name: "stale allowance", table: func(tb *rbgTables) { tb.gated["store.Store.Save"] = rbgGate{arg: "s.Root", allow: "store.remove"} }, want: "stale allowance"},
		{name: "allowance covers only its function", edits: []edit{{st, "store.go", "error {\n\tif err", "error {\n\t_ = remove(s.Root)\n\t_ = writeFile(s.Root, b, 0o644)\n\tif err"}}, table: func(tb *rbgTables) {
			tb.gated["store.Store.Save"] = rbgGate{index: 2, arg: "s.Root", allow: "store.remove"}
		}, want: "before the barrier can reach store.writeFile -> os.WriteFile"},
		{name: "unclassified boundary", edits: []edit{{st, "store.go", "", "\nfunc (s *Store) Drop() error { return os.Remove(s.Root) }\n"}}, want: "store.Store.Drop: library boundary classified 0 times"},
		{name: "boundary classified twice", table: func(tb *rbgTables) { tb.reads["store.Store.Save"] = false }, want: "store.Store.Save: library boundary classified 2 times"},
		{name: "reader calls a writer", edits: reader("return nil, s.Save(nil)"), want: "store.Store.Load is listed as a reader but can write"},
		{name: "reader writes through a seam variable", edits: reader(`return nil, writeFile(s.Root, nil, 0o644)`), want: "reader but can write: store.writeFile -> os.WriteFile"},
		{name: "reader passes a writer as a value", edits: reader("return nil, apply(remove, s.Root)"), want: "reader but can write: store.remove -> os.Remove"},
		{name: "reader passes a primitive as a value", edits: reader("return nil, apply(os.Remove, s.Root)"), want: "reader but can write: os.Remove"},
		{name: "reader takes a method value", edits: reader("f := s.Save; return nil, f(nil)"), want: "reader but can write: store.Store.Save"},
		{name: "reader opens for writing", edits: reader("f, err := os.OpenFile(s.Root, os.O_RDWR, 0); f.Close(); return nil, err"), want: "reader but can write: os.OpenFile(write)"},
		{name: "reader runs an unlisted subprocess", edits: reader("return nil, probe()"), want: "store.Store.Load: runs a subprocess = true, table says false"},
		{name: "reader lists a subprocess it does not run", table: func(tb *rbgTables) { tb.reads["store.Path"] = true }, want: "store.Path: runs a subprocess = false, table says true"},
		{name: "unlisted writer outside the boundaries", edits: []edit{{st, "store.go", "", "\nfunc Wipe(dir string) error { return os.RemoveAll(dir) }\n"}}, want: "store.Wipe can write (os.RemoveAll) but takes no store or root"},
		{name: "unlisted writer in an exported variable", edits: []edit{{st, "store.go", "", "\nvar Wipe = func(dir string) error { return os.RemoveAll(dir) }\n"}}, want: "store.Wipe can write"},
		{name: "stale outside entry", table: func(tb *rbgTables) { tb.outside["store.Join"] = "x" }, want: "store.Join: stale rbgOutside entry"},
		{name: "outside entry names a boundary", table: func(tb *rbgTables) { tb.outside["store.Path"] = "x" }, want: "store.Path: rbgOutside entry is not"},
		{name: "gated entry is no boundary", table: func(tb *rbgTables) { tb.gated["store.Join"] = rbgGate{arg: "s.Root"} }, want: "store.Join: gated entry is neither"},
		{name: "reader entry is no boundary", table: func(tb *rbgTables) { tb.reads["store.Join"] = false }, want: "store.Join: reader entry is not"},
		{name: "delegate entry is no boundary", table: func(tb *rbgTables) {
			tb.delegates["store.Join"] = rbgDelegate{call: "s.Save", target: "store.Store.Save"}
		}, want: "store.Join: delegate entry is not"},
		{name: "delegate does something first", edits: []edit{{st, "store.go", "Touch() error { return s.Save(nil) }", "Touch() error { b, _ := s.Load(); return s.Save(b) }"}}, want: "first statement does not call s.Save"},
		{name: "delegate computes an argument", edits: []edit{{st, "store.go", "s.Save(nil) }", "s.Save([]byte(Path(s.Root))) }"}}, want: "computed by a call"},
		{name: "delegate to an ungated target", table: func(tb *rbgTables) {
			delete(tb.gated, "store.Store.Save")
			tb.reads["store.Store.Save"] = false
		}, want: "delegates to store.Store.Save, which is not gated"},
		{name: "delegate call resolves elsewhere", table: func(tb *rbgTables) {
			tb.delegates["store.Store.Touch"] = rbgDelegate{call: "s.Save", target: "workflow.Run"}
		}, want: "s.Save does not resolve to workflow.Run"},
		{name: "uncovered module import", edits: []edit{{wf, "run.go", "internal/store\"\n", "internal/store\"\n\t_ \"github.com/tesseracode/tesserapatch/internal/extra\"\n"}}, want: "imports internal/extra, which the guard does not analyze"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			sources, tb := rbgFixture()
			for _, e := range c.edits {
				src := sources[e.pkg][e.file]
				if e.old == "" {
					sources[e.pkg][e.file] = src + e.new
					continue
				}
				if !strings.Contains(src, e.old) {
					t.Fatalf("fixture edit: %q is not in %s/%s", e.old, e.pkg, e.file)
				}
				sources[e.pkg][e.file] = strings.Replace(src, e.old, e.new, 1)
			}
			if c.table != nil {
				c.table(&tb)
			}
			got := check(t, sources, tb)
			for _, p := range got {
				if strings.Contains(p, c.want) {
					return
				}
			}
			t.Errorf("want a problem containing %q, got %q", c.want, got)
		})
	}
}
