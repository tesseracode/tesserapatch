package workflow

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"testing"
)

const a5BindingFile = "verify_closure_history_bindings_test.go"

var a5BinderArity = map[string]int{"a5Fixed": 1, "a5Bind1": 2, "a5Bind2": 3, "a5Bind3": 4, "a5Bind4": 5}

// Keep parser object resolution enabled: a local variable with the same
// spelling as a top-level function is not that function.
func a5CheckBindingSources(t *testing.T) error {
	t.Helper()
	names, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	fs := token.NewFileSet()
	var files []*ast.File
	for _, name := range names {
		f, err := parser.ParseFile(fs, name, nil, 0)
		if err != nil {
			return err
		}
		if f.Name.Name == "workflow" {
			files = append(files, f)
		}
	}
	return a5BindingAST(fs, files)
}

func a5BindingAST(fs *token.FileSet, files []*ast.File) error {
	funcs := map[string]bool{}
	for _, f := range files {
		for _, d := range f.Decls {
			if fd, ok := d.(*ast.FuncDecl); ok && fd.Recv == nil {
				funcs[fd.Name.Name] = true
			}
		}
	}
	packageFunc := func(id *ast.Ident) bool {
		if !funcs[id.Name] {
			return false
		}
		// A cross-file reference is unresolved by ParseFile.
		return id.Obj == nil || id.Obj.Kind == ast.Fun
	}
	for _, f := range files {
		if filepath.Base(fs.Position(f.Pos()).Filename) == a5BindingFile {
			continue
		}
		// Outside the constructors, the concrete case is only ever
		// passed directly to a registrar. Permit its name only in the
		// registrar signatures (never a return type, alias or conversion).
		allowed := map[*ast.Ident]bool{}
		for _, d := range f.Decls {
			if gd, ok := d.(*ast.GenDecl); ok {
				for _, s := range gd.Specs {
					ts, ok := s.(*ast.TypeSpec)
					if !ok || ts.Name.Name != "a5Leaf" {
						continue
					}
					if st, ok := ts.Type.(*ast.StructType); ok {
						for _, field := range st.Fields.List {
							if p, ok := field.Type.(*ast.StarExpr); ok && len(field.Names) == 1 && field.Names[0].Name == "run" {
								if id, ok := p.X.(*ast.Ident); ok && id.Name == "a5Bound" {
									allowed[id] = true
								}
							}
						}
					}
				}
			}
			fd, ok := d.(*ast.FuncDecl)
			if !ok {
				continue
			}
			table := fd.Name.Name == "a5WindowsTable"
			registrar := false
			for _, p := range fd.Type.Params.List {
				if len(p.Names) != 1 || p.Names[0].Name != "add" {
					continue
				}
				switch typ := p.Type.(type) {
				case *ast.Ident:
					registrar = typ.Name == "a5Register"
				case *ast.FuncType:
					if len(typ.Params.List) == 2 {
						id, ok := typ.Params.List[1].Type.(*ast.Ident)
						if ok && id.Name == "a5Case" {
							registrar, allowed[id] = true, true
						}
					}
				}
			}
			if !table && !registrar {
				continue
			}
			var violation error
			ast.Inspect(fd.Body, func(n ast.Node) bool {
				if violation != nil {
					return false
				}
				switch x := n.(type) {
				case *ast.AssignStmt:
					if !table || x.Tok != token.DEFINE || len(x.Lhs) != 1 || len(x.Rhs) != 1 {
						break
					}
					id, named := x.Lhs[0].(*ast.Ident)
					lit, literal := x.Rhs[0].(*ast.FuncLit)
					if !named || (id.Name != "add" && id.Name != "opt") || !literal {
						break
					}
					last := lit.Type.Params.List[len(lit.Type.Params.List)-1]
					if typ, ok := last.Type.(*ast.Ident); ok && typ.Name == "a5Case" && len(last.Names) == 1 {
						allowed[typ] = true
						// Only forward the concrete value unchanged as run: run.
						param := last.Names[0]
						ast.Inspect(lit.Body, func(n ast.Node) bool {
							if kv, ok := n.(*ast.KeyValueExpr); ok {
								k, _ := kv.Key.(*ast.Ident)
								v, _ := kv.Value.(*ast.Ident)
								if k != nil && k.Name == "run" && v != nil && v.Obj == param.Obj {
									allowed[k], allowed[v] = true, true
								}
							}
							if id, ok := n.(*ast.Ident); ok && id.Obj == param.Obj && !allowed[id] {
								violation = fmt.Errorf("%s: registrar case escaped", fs.Position(id.Pos()))
							}
							return true
						})
					}
				case *ast.CallExpr:
					id, ok := x.Fun.(*ast.Ident)
					if !ok || (id.Name != "add" && id.Name != "opt") {
						break
					}
					if len(x.Args) != 0 {
						if c, ok := x.Args[len(x.Args)-1].(*ast.CallExpr); ok && len(c.Args) > 0 {
							b, bok := c.Fun.(*ast.Ident)
							cb, cok := c.Args[0].(*ast.Ident)
							if bok && cok && a5BinderArity[b.Name] == len(c.Args) && packageFunc(b) && packageFunc(cb) {
								allowed[b] = true
								break
							}
						}
					}
					violation = fmt.Errorf("%s: %s binding must directly bind a package function", fs.Position(x.Pos()), id.Name)
				}
				return true
			})
			if violation != nil {
				return violation
			}
		}
		for n := range ast.Preorder(f) {
			if i, ok := n.(*ast.Ident); ok && !allowed[i] && (i.Name == "a5Case" || i.Name == "a5Bound" || i.Name == "a5BoundKey" || i.Name == "a5BoundCallback" || a5BinderArity[i.Name] != 0) {
				return fmt.Errorf("%s: %s outside direct registration", fs.Position(i.Pos()), i.Name)
			}
		}
	}
	return nil
}

func TestA5BindingGuardMutants(t *testing.T) {
	const pre = `package workflow
func a5WindowsTable() {
	add := func(path string, run a5Case) { _ = a5Leaf{run: run} }
	`
	const post = `
}
func leaf() {}
`
	for _, tc := range []struct {
		name, src string
		good      bool
	}{
		{"direct", `add("p", a5Fixed(leaf))`, true},
		{"wrapper-forged-id", `add("p", func(tt *testing.T, l a5Leaf) string { if tt == nil { return a5Key(leaf) }; return removal(tt, l) })`, false},
		{"free-id-with-edited-row", `add("p", named("cmp-replacement", removalCase))`, false},
		{"closure-collision", `add("p", a5Fixed(leaf("W1")))`, false},
		{"literal-callback", `add("p", a5Fixed(func(*testing.T, a5Leaf) {}))`, false},
		{"shadowed-function", `leaf := removal; add("p", a5Fixed(leaf))`, false},
		{"shadowed-binder", `a5Fixed := forge; add("p", a5Fixed(leaf))`, false},
		{"concrete-case", `x := a5Case(nil); _ = x`, false},
		{"inferred-case", `x := a5Fixed(leaf); _ = x`, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fs := token.NewFileSet()
			f, err := parser.ParseFile(fs, "registry.go", pre+tc.src+post, 0)
			if err != nil {
				t.Fatal(err)
			}
			b, err := parser.ParseFile(fs, a5BindingFile, "package workflow; func a5Fixed() {}", 0)
			if err != nil {
				t.Fatal(err)
			}
			err = a5BindingAST(fs, []*ast.File{b, f})
			if (err == nil) != tc.good {
				t.Fatalf("source guard: %v", err)
			}
			if tc.name == "free-id-with-edited-row" {
				row := "TestA5Windows/A5-T122/native/W2/replacement\trequired\tcmp-replacement"
				if _, err := a5ParseAnchors(row); err == nil {
					t.Fatal("edited TSV accepted a free ID")
				}
			}
		})
	}
	for _, k := range []string{`leaf( "W1")`, `leaf("\x57\x31")`, `pkg.leaf()`, `leaf(other())`, `leaf() // forged`} {
		if a5CanonicalKey(k) {
			t.Errorf("accepted non-canonical TSV binding %q", k)
		}
	}
}
