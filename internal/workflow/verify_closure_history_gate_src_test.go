package workflow

// TestA5Windows source guard (A5-T137), spelling preflight (A5-T142),
// bracket (A5-T141), optional real-volume controls (A5-T121) and the
// leaf table.

import (
	"bytes"
	"errors"
	"go/ast"
	"go/parser"
	"go/printer"
	"go/token"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/tesseracode/tesserapatch/internal/gitutil"
	"github.com/tesseracode/tesserapatch/internal/store"
)

// ── A5-T137 positive operand/data-flow source guard ──────────────────────

var a5AdapterFiles = []string{
	"verify_closure_history_windows.go",
	"verify_closure_history_unix.go",
	"verify_closure_history_root.go",
	"verify_closure_history_raw.go",
}

func a5ReadAdapterSources(t *testing.T) map[string]string {
	t.Helper()
	src := map[string]string{}
	for _, f := range a5AdapterFiles {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		// A CRLF Windows checkout must not defeat the LF mutation anchors.
		src[f] = strings.ReplaceAll(string(b), "\r\n", "\n")
	}
	return src
}

// a5FuncDecl finds a (method) declaration by receiver and name.
func a5FuncDecl(f *ast.File, recv, name string) *ast.FuncDecl {
	for _, d := range f.Decls {
		fd, ok := d.(*ast.FuncDecl)
		if !ok || fd.Name.Name != name {
			continue
		}
		got := ""
		if fd.Recv != nil && len(fd.Recv.List) == 1 {
			switch x := fd.Recv.List[0].Type.(type) {
			case *ast.Ident:
				got = x.Name
			case *ast.StarExpr:
				if id, ok := x.X.(*ast.Ident); ok {
					got = "*" + id.Name
				}
			}
		}
		if got == recv {
			return fd
		}
	}
	return nil
}

func a5ExprString(fs *token.FileSet, e ast.Node, src string) string {
	return src[fs.Position(e.Pos()).Offset:fs.Position(e.End()).Offset]
}

// a5Calls lists every call in a function body as "fun(args...)" text.
func a5Calls(fs *token.FileSet, fd *ast.FuncDecl, src string) []string {
	var out []string
	if fd == nil || fd.Body == nil {
		return nil
	}
	ast.Inspect(fd.Body, func(n ast.Node) bool {
		if c, ok := n.(*ast.CallExpr); ok {
			out = append(out, a5ExprString(fs, c, src))
		}
		return true
	})
	return out
}

func a5HasCall(calls []string, want string) bool {
	for _, c := range calls {
		if strings.ReplaceAll(c, "\n", " ") == want || strings.Contains(strings.Join(strings.Fields(c), " "), want) {
			return true
		}
	}
	return false
}

// a5AdapterGuard returns the guard's violations for the given sources.
// It checks operations, constants, flags, same-handle operands and the
// stated safe conversions positively; it is not a name allow-list.
func a5AdapterGuard(src map[string]string) []string {
	var bad []string
	fs := token.NewFileSet()
	files := map[string]*ast.File{}
	for name, s := range src {
		f, err := parser.ParseFile(fs, name, s, parser.SkipObjectResolution)
		if err != nil {
			return []string{"parse " + name + ": " + err.Error()}
		}
		files[name] = f
	}
	win, unix, root := files["verify_closure_history_windows.go"], files["verify_closure_history_unix.go"], files["verify_closure_history_root.go"]
	ws, us, rs := src["verify_closure_history_windows.go"], src["verify_closure_history_unix.go"], src["verify_closure_history_root.go"]
	norm := func(s string) string { return strings.Join(strings.Fields(s), " ") }
	need := func(ok bool, what string) {
		if !ok {
			bad = append(bad, what)
		}
	}
	// These raw wrappers are deliberately closed programs. Match the entire
	// parsed body, including error returns and the final returned object;
	// finding a permitted assignment earlier in a function proves nothing
	// about a value overwritten on its way to the caller.
	syntax := func(n ast.Node) string {
		var b bytes.Buffer
		if err := printer.Fprint(&b, token.NewFileSet(), n); err != nil {
			panic(err)
		}
		return b.String()
	}
	// Fix the meaning of the names in the accepted method bodies, including
	// the procedure, its class/flags and the layout written by FileIdInfo.
	decls := func(f *ast.File) []string {
		var out []string
		for _, d := range f.Decls {
			if _, ok := d.(*ast.GenDecl); ok {
				out = append(out, syntax(d))
			}
		}
		return out
	}
	for _, spec := range []struct {
		actual       *ast.File
		declarations string
	}{
		{unix, `import ("fmt"; "os"; "syscall")
			type unixRootMeta struct{}`},
		{win, `import ("fmt"; "os"; "syscall"; "unsafe")
			var (
				a3Kernel32 = syscall.NewLazyDLL("kernel32.dll")
				a3ProcGetFileInfoEx = a3Kernel32.NewProc("GetFileInformationByHandleEx")
			)
			const (
				a3FileIDInfoClass = 0x12
				a3FileAttrDirectory = 0x10
				a3FileAttrReparsePoint = 0x400
				a3FileReadAttributes = 0x80
				a3OpenReparsePointFlag = 0x00200000
				a3BackupSemanticsFlag = 0x02000000
			)
			type a3FileIDInfo struct { VolumeSerialNumber uint64; FileID [16]byte }
			type windowsRootMeta struct{}`},
	} {
		want, err := parser.ParseFile(token.NewFileSet(), "adapter.go", "package workflow\n"+spec.declarations, parser.SkipObjectResolution)
		if err != nil {
			panic(err)
		}
		need(slices.Equal(decls(spec.actual), decls(want)), "adapter imports, bindings and raw type layout")
	}
	for _, spec := range []struct {
		file              *ast.File
		recv, name, block string
	}{
		{unix, "unixRootMeta", "pathLstat", `{
				fi, err := os.Lstat(path)
				return a3RawObject{info: fi}, err
			}`},
		{unix, "unixRootMeta", "rootStat", `{
				fi, err := r.Stat(".")
				return a3RawObject{info: fi}, err
			}`},
		{unix, "unixRootMeta", "classify", `{
				if o.info == nil { return a3RawClass{}, fmt.Errorf("missing Unix metadata") }
				return a3RawClass{mode: o.info.Mode()}, nil
			}`},
		{unix, "unixRootMeta", "fileID", `{
				st, ok := o.info.Sys().(*syscall.Stat_t)
				if !ok { return a3RawID{}, fmt.Errorf("unsupported Unix metadata") }
				var raw a3RawID
				raw.exVol = uint64(st.Dev)
				ino := uint64(st.Ino)
				for i := 0; i < 8; i++ { raw.exID[i] = byte(ino >> (8 * i)) }
				raw.exID[15] = 1
				raw.exOK = true
				return raw, nil
			}`},
		{win, "windowsRootMeta", "fileID", `{
				var raw a3RawID
				if err := a3ProcGetFileInfoEx.Find(); err != nil { return raw, err }
				var info a3FileIDInfo
				r1, _, _ := a3ProcGetFileInfoEx.Call(o.handle, a3FileIDInfoClass, uintptr(unsafe.Pointer(&info)), unsafe.Sizeof(info))
				if r1 == 0 { return raw, fmt.Errorf("GetFileInformationByHandleEx failed") }
				raw.exVol = info.VolumeSerialNumber
				raw.exID = info.FileID
				raw.exOK = true
				return raw, nil
			}`},
		{win, "windowsRootMeta", "pathOpen", `{
				p, err := syscall.UTF16PtrFromString(path)
				if err != nil { return syscall.InvalidHandle, err }
				return syscall.CreateFile(p, a3FileReadAttributes,
					syscall.FILE_SHARE_READ|syscall.FILE_SHARE_WRITE|syscall.FILE_SHARE_DELETE,
					nil, syscall.OPEN_EXISTING, a3BackupSemanticsFlag|a3OpenReparsePointFlag, 0)
			}`},
	} {
		want, err := parser.ParseExpr("func() " + spec.block)
		if err != nil {
			panic(err)
		}
		fd := a5FuncDecl(spec.file, spec.recv, spec.name)
		need(fd != nil && fd.Body != nil && syntax(fd.Body) == syntax(want.(*ast.FuncLit).Body),
			"returned raw provenance: "+spec.recv+"."+spec.name)
	}
	// m6: pathOpen opens with backup semantics and no-follow.
	po := a5FuncDecl(win, "windowsRootMeta", "pathOpen")
	need(po != nil, "windowsRootMeta.pathOpen exists")
	poCalls := a5Calls(fs, po, ws)
	create := ""
	for _, c := range poCalls {
		if strings.HasPrefix(c, "syscall.CreateFile(") {
			create = norm(c)
		}
	}
	need(create != "", "pathOpen calls syscall.CreateFile")
	need(strings.Contains(create, "syscall.OPEN_EXISTING, a3BackupSemanticsFlag|a3OpenReparsePointFlag"), "m6: pathOpen passes OPEN_EXISTING with backup semantics and the no-follow reparse flag")
	need(strings.Contains(create, "a3FileReadAttributes"), "pathOpen requests attribute access only")
	need(strings.Contains(create, "syscall.FILE_SHARE_READ|syscall.FILE_SHARE_WRITE|syscall.FILE_SHARE_DELETE, nil, syscall.OPEN_EXISTING"),
		"pathOpen shares read, write and delete with nil security attributes")
	need(strings.HasSuffix(create, "a3OpenReparsePointFlag, 0)"), "pathOpen passes a zero template handle")
	need(strings.Contains(norm(ws), "a3FileReadAttributes = 0x80"), "constant a3FileReadAttributes = 0x80")
	body := func(f *ast.File, recv, name, source string) string {
		fd := a5FuncDecl(f, recv, name)
		if fd == nil || fd.Body == nil {
			return ""
		}
		return norm(a5ExprString(fs, fd.Body, source))
	}
	// Pin the complete thin ownership wrappers: unknown branches or calls
	// cannot hide behind an otherwise-present required operation.
	for _, spec := range []struct{ recv, name, want string }{
		{"windowsRootMeta", "closeDot", `{ return f.Close() }`},
		{"windowsRootMeta", "closeObject", `{ if o.file != nil { return m.closeDot(o.file) }; return syscall.CloseHandle(syscall.Handle(o.handle)) }`},
		{"windowsRootMeta", "pathLstat", `{ h, err := m.pathOpen(path); return a3RawObject{handle: uintptr(h)}, err }`},
		{"windowsRootMeta", "rootStat", `{ f, err := r.Open("."); if err != nil { return a3RawObject{}, err }; return a3RawObject{file: f, handle: f.Fd()}, nil }`},
		{"windowsRootMeta", "classify", `{ var bhfi syscall.ByHandleFileInformation; if err := syscall.GetFileInformationByHandle(syscall.Handle(o.handle), &bhfi); err != nil { return a3RawClass{}, err }; return a3RawClass{attributes: bhfi.FileAttributes, windows: true}, nil }`},
	} {
		want := norm(strings.ReplaceAll(spec.want, ";", ""))
		got := norm(strings.ReplaceAll(body(win, spec.recv, spec.name, ws), ";", ""))
		need(got == want, "Windows raw wrapper operands/ownership: "+spec.name)
	}
	hr := a5FuncDecl(win, "windowsRootMeta", "fileID")
	hb := ""
	if hr != nil {
		hb = norm(a5ExprString(fs, hr.Body, ws))
	}
	need(strings.Contains(hb, "a3ProcGetFileInfoEx.Call(o.handle, a3FileIDInfoClass, uintptr(unsafe.Pointer(&info)), unsafe.Sizeof(info))"), "fileID calls GetFileInformationByHandleEx(FileIdInfo) on the observed handle")
	need(strings.Contains(hb, "if r1 == 0 {") && strings.Index(hb, "if r1 == 0 {") < strings.Index(hb, "raw.exOK = true"), "a3HandleRaw sets exOK only after a successful call")
	need(strings.Contains(hb, "raw.exID = info.FileID") && strings.Contains(hb, "raw.exVol = info.VolumeSerialNumber"), "a3HandleRaw copies the extended ID")
	need(strings.Contains(hb, "if err := a3ProcGetFileInfoEx.Find(); err != nil { return raw, err }") &&
		strings.Index(hb, ".Find()") < strings.Index(hb, ".Call("), "fileID checks Find before Call")
	// Unix: no-follow path observation and the root's own handle.
	up := a5FuncDecl(unix, "unixRootMeta", "pathLstat")
	need(a5HasCall(a5Calls(fs, up, us), "os.Lstat(path)"), "unix pathObserve uses Lstat (no-follow)")
	uh := a5FuncDecl(unix, "unixRootMeta", "rootStat")
	uhc := a5Calls(fs, uh, us)
	need(a5HasCall(uhc, `r.Stat(".")`) && !a5HasCall(uhc, `r.Open(".")`), "unix handleObserve uses Root.Stat(\".\") on the opened root")
	rawSource := src["verify_closure_history_raw.go"]
	ob := body(files["verify_closure_history_raw.go"], "a3RootAdapter", "observe", rawSource)
	need(strings.Contains(ob, "class.attributes&0x10 != 0 && class.attributes&0x400 == 0") &&
		strings.Contains(ob, "if !dir { return a3RootObs{kind: a3ObsWrongType} }") &&
		strings.Index(ob, "if !dir {") < strings.Index(ob, "m.raw.fileID(obj)"),
		"shared classifier refuses wrong type before the raw ID read")
	need(strings.Contains(ob, "defer func() { if err := m.raw.closeObject(obj); err != nil && obs.kind == a3ObsDir {"),
		"shared observer closes on unwind without erasing an affirmative cause")
	need(strings.Contains(ob, "tuple, ok := a3TupleFromRaw(raw)") &&
		strings.Contains(ob, "if !ok { return a3RootObs{kind: a3ObsLocal} }"),
		"raw ID validation precedes authorization")
	// No path-derived SameFile anywhere.
	for name, s := range src {
		need(!strings.Contains(s, "os.SameFile"), "no os.SameFile in "+name)
	}
	// m7: registration reads precede the last Equal in a3BindContext.
	bc := a5FuncDecl(root, "*verifyRunContext", "a3BindContext")
	bb := ""
	if bc != nil {
		bb = a5ExprString(fs, bc.Body, rs)
	}
	reg, sixA, last := strings.Index(bb, `"registration"`), strings.Index(bb, `"6a"`), strings.Index(bb, `"last-equal"`)
	need(reg > 0 && sixA > reg && last > sixA, "m7/m10: a3BindContext orders registration < 6a < last Equal")
	need(reg > 0 && strings.Count(bb[reg:last+1], "a3ReadFramed(") >= 2, "m7: commondir and gitdir reads sit between registration and the last Equal")
	need(sixA > 0 && strings.Contains(norm(bb[sixA:last+1]), "a3RootCommonRead(st.rootMeta.root, &fform)") && strings.Contains(norm(bb[sixA:last+1]), "fform != st.rootMeta.form") && strings.Contains(norm(bb[sixA:last+1]), "fresh != st.rootCommon"), "m10: step 6a rereads the root-common and compares it with the retained one")
	// m8: entry stage compares exact bytes; listing lookup is exact.
	sp := a5FuncDecl(root, "", "a3SpellingPreflight")
	sb := ""
	if sp != nil {
		sb = norm(a5ExprString(fs, sp.Body, rs))
	}
	need(strings.Contains(sb, "r, err := sp.evalSymlinks(p)") && strings.Contains(sb, "if r != p {"), "m8: entry stage compares the link-stage result byte for byte")
	need(strings.Contains(sb, "if !have[c] {") && !strings.Contains(sb, "EqualFold") && !strings.Contains(sb, "ToLower"), "m8: listing lookup is exact (no folding)")
	// m9: establishment compares uncleaned resolution with the cleaned form.
	rc := a5FuncDecl(root, "", "a3RootCommonRead")
	rb := ""
	if rc != nil {
		rb = norm(a5ExprString(fs, rc.Body, rs))
	}
	need(strings.Contains(rb, "filepath.EvalSymlinks(adminUncleaned)") && strings.Contains(rb, norm("} else if r != admin {\n\t\treturn \"\", \"noncanonical-root\"")), "m9: admin establishment comparison")
	need(strings.Contains(rb, "filepath.EvalSymlinks(j)") && strings.Contains(rb, norm("if r != common {\n\t\t\treturn \"\", \"noncanonical-root\"")), "m9: common establishment comparison")
	// m1–m4 mutation sites exist under their proposed names.
	for _, s := range []struct{ recv, name string }{
		{"", "a3TupleFromRaw"}, {"", "a3CheckOpenedRoot"}, {"*verifyRunContext", "a3CaptureW1"},
		{"*verifyRunContext", "pruneShadowAt"}, {"", "a3EstablishRootCommon"},
	} {
		need(a5FuncDecl(root, s.recv, s.name) != nil, "mutation site "+s.name)
	}
	return bad
}

func a5T137(t *testing.T, _ a5Leaf) {
	src := a5ReadAdapterSources(t)
	if bad := a5AdapterGuard(src); len(bad) != 0 {
		t.Fatalf("unmutated adapters violate the guard:\n%s", strings.Join(bad, "\n"))
	}
}

// a5T137Mutants: each D56 adapter/source mutation turns the guard red.
var a5T137Mutants = []struct {
	name, file, from, to string
}{
	{"m5-wrong-close-owner", "verify_closure_history_windows.go", "return f.Close()", "return syscall.CloseHandle(syscall.Handle(f.Fd()))"},
	{"m6-missing-no-follow", "verify_closure_history_windows.go", "a3BackupSemanticsFlag|a3OpenReparsePointFlag, 0)", "a3BackupSemanticsFlag, 0)"},
	{"m7-registration-after-last-equal", "verify_closure_history_root.go", `a.trace = append(a.trace, "registration")`, `a.trace = append(a.trace, "registration-moved")`},
	{"m8-folded-entry-stage", "verify_closure_history_root.go", "if !have[c] {", "if !have[c] && !have[strings.ToLower(c)] {"},
	{"m9-establishment-skipped", "verify_closure_history_root.go", "} else if r != admin {", "} else if false && r != admin {"},
	{"m10-6a-omitted", "verify_closure_history_root.go", "fresh != st.rootCommon", "fresh != fresh"},
	{"m10-6a-form-omitted", "verify_closure_history_root.go", "fform != st.rootMeta.form", "fform != fform"},
	{"samefile-substitution", "verify_closure_history_unix.go", "fi, err := os.Lstat(path)", "fi, err := os.Lstat(path); _ = os.SameFile"},
	{"unix-follow", "verify_closure_history_unix.go", "fi, err := os.Lstat(path)", "fi, err := os.Stat(path)"},
	{"exok-before-check", "verify_closure_history_windows.go", "raw.exOK = true\n", "raw.exOK = r1 != 0 || true\n"},
	{"share-delete-dropped", "verify_closure_history_windows.go", "syscall.FILE_SHARE_WRITE|syscall.FILE_SHARE_DELETE,", "syscall.FILE_SHARE_WRITE,"},
	{"classify-after-id", "verify_closure_history_raw.go", "if !dir {", "if false {"},
	{"close-error-erases-cause", "verify_closure_history_raw.go", "err := m.raw.closeObject(obj); err != nil && obs.kind == a3ObsDir", "err := m.raw.closeObject(obj); err != nil"},
	{"unix-root-open-dot", "verify_closure_history_unix.go", `fi, err := r.Stat(".")`, `f, _ := r.Open("."); fi, err := f.Stat()`},
	{"windows-volume-truncated", "verify_closure_history_windows.go", "raw.exVol = info.VolumeSerialNumber", "raw.exVol = uint64(uint32(info.VolumeSerialNumber))"},
	{"windows-id-clobbered", "verify_closure_history_windows.go", "raw.exID = info.FileID", "raw.exID = info.FileID\nraw.exID[15] = 0"},
	{"unix-dev-truncated", "verify_closure_history_unix.go", "raw.exVol = uint64(st.Dev)", "raw.exVol = uint64(uint32(st.Dev))"},
	{"unix-result-replaced", "verify_closure_history_unix.go", "fi, err := os.Lstat(path)", "fi, err := os.Lstat(path)\nfi, err = os.Stat(path)"},
}

func a5T137Mutant(i int) func(*testing.T, a5Leaf) {
	return func(t *testing.T, _ a5Leaf) {
		mu := a5T137Mutants[i]
		src := a5ReadAdapterSources(t)
		if !strings.Contains(src[mu.file], mu.from) {
			t.Fatalf("mutation anchor %q missing in %s", mu.from, mu.file)
		}
		src[mu.file] = strings.Replace(src[mu.file], mu.from, mu.to, 1)
		if bad := a5AdapterGuard(src); len(bad) == 0 {
			t.Fatalf("%s left the guard green", mu.name)
		}
	}
}

// ── A5-T142 caller-spelling preflight ────────────────────────────────────

type a5SpellFS struct {
	sep      byte
	link     func(p string) (string, error)
	list     func(dir string) ([]string, error)
	links    int
	listings map[string]int
}

func (f *a5SpellFS) evalSymlinks(p string) (string, error) {
	f.links++
	if f.link != nil {
		return f.link(p)
	}
	return p, nil
}

func (f *a5SpellFS) readDirNames(dir string) ([]string, error) {
	if f.listings == nil {
		f.listings = map[string]int{}
	}
	f.listings[dir]++
	return f.list(dir)
}

func (f *a5SpellFS) separator() byte { return f.sep }

// a5RealSpell decorates the real spelling seam with counters.
func a5RealSpell(over func(*a5SpellFS)) *a5SpellFS {
	f := &a5SpellFS{sep: filepath.Separator, link: filepath.EvalSymlinks,
		list: func(d string) ([]string, error) { return osSpellingFS{}.readDirNames(d) }}
	if over != nil {
		over(f)
	}
	return f
}

// a5AdmitRefusedLocally checks a pre-Equal local admission refusal.
func a5AdmitRefusedLocally(t *testing.T, n *a5Nat, a *a3Alloc, class string) {
	t.Helper()
	ref := n.ctx.a3AdmitAllocation(a)
	want := "context-cwd@" + a.label + ": " + class
	if ref == nil || ref.token != a3TokQueryFailed || ref.detail != want {
		t.Fatalf("admission %+v want query-failed %q", ref, want)
	}
	for _, e := range a.trace {
		if e == "bracket" || e == "first-equal" || e == "query" {
			t.Fatalf("refusal reached the bracket: %v", a.trace)
		}
	}
	if a.lost || n.ctx.a3.latch != nil {
		t.Fatalf("spelling refusal set loss/latch")
	}
	n.ctx.pruneShadowAt(a)
	if a.outcome != "prune-completed" {
		t.Fatalf("receipt %q want prune-completed", a.outcome)
	}
	a5Absent(t, a.path)
	if a5Registered(t, n.f.root, a.path) {
		t.Fatalf("registration not gone")
	}
	// A later independent attempt is not sticky-refused.
	n.ctx.a3.spelling = osSpellingFS{}
	n.slug = "beta"
	b := n.alloc()
	if ref := n.ctx.a3AdmitAllocation(b); ref != nil {
		t.Fatalf("later independent admission refused: %+v", ref)
	}
}

func a5T142a(arm string) func(*testing.T, a5Leaf) {
	return func(t *testing.T, _ a5Leaf) {
		n := newA5Nat(t, false)
		a := n.alloc()
		f := a5RealSpell(func(f *a5SpellFS) {
			if arm == "error" {
				f.link = func(string) (string, error) { return "", errors.New("injected link-stage error") }
			} else {
				f.link = func(p string) (string, error) { return p + "-other", nil }
			}
		})
		n.ctx.a3.spelling = f
		class := "noncanonical-root"
		if arm == "error" {
			class = "identity-unavailable"
		}
		a5AdmitRefusedLocally(t, n, a, class)
		if f.links == 0 {
			t.Fatalf("the link-stage seam was not consulted")
		}
	}
}

// a5T142aPrime: injected listing on every OS.
func a5T142aPrime(arm string) func(*testing.T, a5Leaf) {
	return func(t *testing.T, _ a5Leaf) {
		root := filepath.Join(a5CanonicalDir(t), "Mixed-Cafe\u0301")
		if err := os.Mkdir(root, 0o755); err != nil {
			t.Fatal(err)
		}
		n := newA5NatFromFixture(t, newA5OverlapFixtureAt(t, root), false)
		a := n.alloc()
		target := filepath.Base(n.f.root)
		f := a5RealSpell(func(f *a5SpellFS) {
			f.link = func(p string) (string, error) { return p, nil }
			real := f.list
			f.list = func(d string) ([]string, error) {
				names, err := real(d)
				if d != filepath.Dir(n.f.root) {
					return names, err
				}
				if arm == "listing-error" {
					return nil, errors.New("injected listing error")
				}
				out := []string{}
				for _, x := range names {
					if x == target {
						switch arm {
						case "ascii-case":
							x = a5SwapCase(x)
							if x == target || !strings.EqualFold(x, target) {
								t.Fatal("case fixture must differ only by ASCII case")
							}
						case "nfc-nfd":
							x = strings.ReplaceAll(x, "e\u0301", "\u00e9")
							if x == target || strings.ReplaceAll(x, "\u00e9", "e\u0301") != target {
								t.Fatal("normalization fixture must be the same NFC/NFD name")
							}
						}
					}
					out = append(out, x)
				}
				return out, err
			}
		})
		n.ctx.a3.spelling = f
		class := "noncanonical-root"
		if arm == "listing-error" {
			class = "identity-unavailable"
		}
		a5AdmitRefusedLocally(t, n, a, class)
		if f.listings[filepath.Dir(n.f.root)] != 1 {
			t.Fatalf("the parent listing was consulted %d times", f.listings[filepath.Dir(n.f.root)])
		}
	}
}

func a5SwapCase(s string) string {
	b := []byte(s)
	for i, c := range b {
		switch {
		case c >= 'a' && c <= 'z':
			b[i] = c - 32
			return string(b)
		case c >= 'A' && c <= 'Z':
			b[i] = c + 32
			return string(b)
		}
	}
	return s + "X"
}

// a5T142WindowsShaped runs Windows-shaped inputs through the Windows
// separator model on every OS.
func a5T142WindowsShaped(t *testing.T, _ a5Leaf) {
	listing := map[string][]string{
		`C:\`:          {"Users", "PROGRA~1"},
		`C:\Users`:     {"runner"},
		`C:\Users\run`: {},
	}
	cases := []struct {
		name, path, linked, want string
	}{
		{"canonical", `C:\Users\runner`, `C:\Users\runner`, ""},
		{"lower-drive-at-link", `c:\Users\runner`, `C:\Users\runner`, "noncanonical-root"},
		{"short-name-absent", `C:\Users\RUNNER~1`, `C:\Users\RUNNER~1`, "noncanonical-root"},
		{"unc", `\\server\share\repo`, `\\server\share\repo`, "identity-unavailable"},
		{"verbatim", `\\?\C:\Users\runner`, `\\?\C:\Users\runner`, "identity-unavailable"},
		{"device", `\\.\C:\Users\runner`, `\\.\C:\Users\runner`, "identity-unavailable"},
		{"drive-relative", `C:Users\runner`, `C:Users\runner`, "noncanonical-root"},
		{"rooted-no-drive", `\Users\runner`, `\Users\runner`, "noncanonical-root"},
	}
	for _, c := range cases {
		f := &a5SpellFS{sep: '\\',
			link: func(p string) (string, error) {
				if p == c.path {
					return c.linked, nil
				}
				return p, nil
			},
			list: func(d string) ([]string, error) { return listing[d], nil }}
		if got := a3SpellingPreflight(f, c.path); got != c.want {
			t.Errorf("%s: %q want %q", c.name, got, c.want)
		}
		if f.links == 0 {
			t.Errorf("%s: link stage not consulted", c.name)
		}
	}
	// A parent needing two names is listed once.
	f := &a5SpellFS{sep: '\\', list: func(d string) ([]string, error) {
		return map[string][]string{`C:\`: {"a", "b"}, `C:\a`: {}, `C:\b`: {}}[d], nil
	}}
	if got := a3SpellingPreflight(f, `C:\a`, `C:\b`); got != "" || f.listings[`C:\`] != 1 {
		t.Fatalf("shared parent: %q listed %d times", got, f.listings[`C:\`])
	}
}

// a5VolumeTable is filepath.VolumeName's documented Windows semantics.
var a5VolumeTable = []struct {
	in, vol string
}{
	{`C:\x`, "C:"}, {`c:\x`, "c:"}, {`C:x`, "C:"}, {`\\server\share\x`, `\\server\share`},
	{`\\?\C:\x`, `\\?\C:`}, {`\\.\C:\x`, `\\.\C:`}, {`\x`, ""}, {`x\y`, ""}, {`/x`, ""},
}

func a5T142aDoublePrime(t *testing.T, _ a5Leaf) {
	for _, c := range a5VolumeTable {
		kind := a3VolumeKind(c.in)
		vol := c.vol
		if runtime.GOOS == "windows" {
			vol = filepath.VolumeName(c.in)
		}
		if (kind == "") != (vol == "") {
			t.Errorf("%q: a3VolumeKind %q disagrees with VolumeName %q", c.in, kind, vol)
		}
		if kind == "drive" && !(len(vol) == 2 && vol[1] == ':') {
			t.Errorf("%q: drive kind but VolumeName %q", c.in, vol)
		}
		if kind == "unc" && !strings.HasPrefix(vol, `\\`) {
			t.Errorf("%q: unc kind but VolumeName %q", c.in, vol)
		}
	}
}

// newA5FixtureAt builds the A5 fixture whose repository lives at root.
func newA5FixtureAt(t *testing.T, root string) *a5Fixture {
	t.Helper()
	gitInitVerifyTest(t, root)
	mustGit(t, root, "config", "core.autocrlf", "false")
	mustWriteFile(t, filepath.Join(root, ovPath), ladderBody(nil))
	mustWriteFile(t, filepath.Join(root, "src", "mid.txt"), "mid-seed\n")
	mustGit(t, root, "add", "-A")
	mustGit(t, root, "commit", "-q", "-m", "seed")
	s, err := store.Init(root)
	if err != nil {
		t.Fatal(err)
	}
	mustGit(t, root, "add", "-A")
	mustGit(t, root, "commit", "-q", "-m", "tpatch scaffolding")
	f := &overlapFixture{t: t, s: s, root: root}
	mustWriteFile(t, filepath.Join(root, filepath.FromSlash(a5Provider)), a5Body(""))
	mustWriteFile(t, filepath.Join(root, filepath.FromSlash(a5SDK)), a5Body(""))
	mustWriteFile(t, filepath.Join(root, filepath.FromSlash(a5Client)), a5Body(""))
	mustGit(t, root, "add", "-A")
	mustGit(t, root, "commit", "-q", "-m", "product seed")
	fx := &a5Fixture{overlapFixture: f}
	f.feature("provider")
	fx.pLanding = f.land("provider", a5Provider, a5Body("PROVIDER"), true)
	fx.upgrade()
	fx.client()
	return fx
}

// a5VerifyAt verifies client through a store opened at spelling.
func a5VerifyAt(t *testing.T, spelling string) *VerifyReport {
	t.Helper()
	s, err := store.Open(spelling)
	if err != nil {
		t.Fatal(err)
	}
	r, err := RunVerify(s, "client", VerifyOptions{NoWrite: true})
	if r == nil {
		t.Fatalf("RunVerify: %v", err)
	}
	return r
}

func a5RequireNoncanonical(t *testing.T, r *VerifyReport) {
	t.Helper()
	a5RequireRefused(t, r, "provider", "query-failed")
	v7 := checkByID(t, r, CheckRecipeReplayClean)
	if !strings.Contains(v7.Remediation, "query-failed: context-cwd@shadow:client:1: noncanonical-root") {
		t.Fatalf("V7 remediation:\n%s", v7.Remediation)
	}
	if strings.Contains(v7.Remediation, "context-invalidated") {
		t.Fatalf("spelling refusal became sticky")
	}
}

func a5ShadowLeftovers(t *testing.T, root string) []string {
	t.Helper()
	ents, err := os.ReadDir(filepath.Join(root, ".tpatch", "shadow"))
	if err != nil {
		return nil
	}
	var out []string
	for _, e := range ents {
		out = append(out, e.Name())
	}
	return out
}

// a5T142b: a real symlink alias above a real root.
func a5T142b(t *testing.T, l a5Leaf) {
	base := a5CanonicalDir(t)
	real := filepath.Join(base, "real")
	if err := os.Mkdir(real, 0o755); err != nil {
		t.Fatal(err)
	}
	alias := filepath.Join(base, "alias")
	err := os.Symlink(real, alias)
	a5Capability(t, l, err == nil, "os.Symlink: "+errString(err))
	fx := newA5FixtureAt(t, real)
	_ = fx
	r := a5VerifyAt(t, alias)
	a5RequireNoncanonical(t, r)
	if left := a5ShadowLeftovers(t, real); len(left) != 0 {
		t.Fatalf("shadow leftovers %v", left)
	}
}

// a5T142bVar: macOS /var spelling (physical /private/var). The alias is
// constructed deliberately: the physical root lives under /private/var
// (TMPDIR's physical form when it is there, else /private/var/tmp) and
// verify runs through the /var spelling, whatever TMPDIR's own spelling.
func a5T142bVar(t *testing.T, l a5Leaf) {
	privVar := filepath.FromSlash("/private/var")
	base := a5CanonicalDir(t)
	if !strings.HasPrefix(base, privVar+string(filepath.Separator)) {
		d, err := os.MkdirTemp(filepath.Join(privVar, "tmp"), "a5-t142b-")
		a5Capability(t, l, err == nil, "MkdirTemp under /private/var/tmp: "+errString(err))
		t.Cleanup(func() { _ = os.RemoveAll(d) })
		if base, err = filepath.EvalSymlinks(d); err != nil {
			t.Fatal(err)
		}
	}
	phys := filepath.Join(base, "physical")
	if err := os.Mkdir(phys, 0o755); err != nil {
		t.Fatal(err)
	}
	alias := strings.TrimPrefix(phys, filepath.FromSlash("/private"))
	ev, err := filepath.EvalSymlinks(alias)
	a5Capability(t, l, err == nil && ev == phys && alias != phys, "/var alias "+alias+" resolves to "+ev+" "+errString(err))
	fx := newA5FixtureAt(t, phys)
	_ = fx
	r := a5VerifyAt(t, alias)
	a5RequireNoncanonical(t, r)
	if left := a5ShadowLeftovers(t, phys); len(left) != 0 {
		t.Fatalf("shadow leftovers %v", left)
	}
}

// a5T142c: a real case alias on a case-insensitive volume.
func a5T142c(t *testing.T, l a5Leaf) {
	base := a5CanonicalDir(t)
	phys := filepath.Join(base, "PhysicalRoot")
	if err := os.Mkdir(phys, 0o755); err != nil {
		t.Fatal(err)
	}
	alias := filepath.Join(base, "physicalroot")
	_, serr := os.Stat(alias)
	ev, eerr := filepath.EvalSymlinks(alias)
	a5Capability(t, l, serr == nil && eerr == nil && ev == alias, "case alias: stat "+errString(serr)+", EvalSymlinks "+ev+" "+errString(eerr))
	fx := newA5FixtureAt(t, phys)
	_ = fx
	r := a5VerifyAt(t, alias)
	a5RequireNoncanonical(t, r)
	if left := a5ShadowLeftovers(t, phys); len(left) != 0 {
		t.Fatalf("shadow leftovers %v", left)
	}
	// Nested-nonce owner as in the review probe.
	s, err := store.Open(alias)
	if err != nil {
		t.Fatal(err)
	}
	ctx := newVerifyRunContext(s)
	ctx.overlapNested, ctx.overlapNonce = true, "1234abcdef56"
	if ctx.shadowOwner("alpha") != "alpha.overlap-1234abcdef56" {
		t.Fatalf("owner %q", ctx.shadowOwner("alpha"))
	}
	head := mustGit(t, phys, "rev-parse", "HEAD")
	path, err := ctx.createShadow("alpha", head)
	if err != nil {
		t.Fatal(err)
	}
	a := ctx.a3NewAlloc("alpha", ctx.shadowOwner("alpha"), path)
	ref := ctx.a3AdmitAllocation(a)
	if ref == nil || !strings.HasSuffix(ref.detail, ": noncanonical-root") || ctx.a3.latch != nil || a.lost {
		t.Fatalf("nested case alias admission %+v latch %v", ref, ctx.a3.latch)
	}
	ctx.pruneShadowAt(a)
	if a.outcome != "prune-completed" {
		t.Fatalf("receipt %q", a.outcome)
	}
	if left := a5ShadowLeftovers(t, phys); len(left) != 0 {
		t.Fatalf("nested-nonce leftovers %v", left)
	}
}

func errString(err error) string {
	if err == nil {
		return "ok"
	}
	return err.Error()
}

// a5T142d: canonical positive controls.
func a5T142d(arm string) func(*testing.T, a5Leaf) {
	return func(t *testing.T, _ a5Leaf) {
		base := a5CanonicalDir(t)
		root := filepath.Join(base, "PhysicalRoot")
		if arm == "mixed-case-nfd" {
			root = filepath.Join(base, "MiXed", "e\u0301", "PhysicalRoot")
		}
		if err := os.MkdirAll(root, 0o755); err != nil {
			t.Fatal(err)
		}
		if p, err := filepath.EvalSymlinks(root); err != nil || p != root {
			t.Fatalf("fixture root %q is not canonical (%q %v)", root, p, err)
		}
		fx := newA5FixtureAt(t, root)
		r := fx.verify("client")
		a5RequireExplained(t, r, "provider", 1, "upgrade@"+fx.iLanding)
	}
}

// ── A5-T141 bracket ──────────────────────────────────────────────────────

func a5Admitted(t *testing.T, n *a5Nat) *a3Alloc {
	t.Helper()
	a := n.alloc()
	n.phasesThrough(a, "W3")
	if ref := n.ctx.a3AdmitAllocation(a); ref != nil {
		t.Fatalf("clean admission refused: %+v", ref)
	}
	if len(a.binding) == 0 {
		t.Fatalf("no binding stored")
	}
	a.trace = nil
	return a
}

func a5AdminDir(t *testing.T, a *a3Alloc) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(a.path, ".git"))
	if err != nil {
		t.Fatal(err)
	}
	return filepath.Clean(filepath.FromSlash(strings.TrimSpace(strings.TrimPrefix(string(b), "gitdir:"))))
}

func a5PublishLoss(t *testing.T, n *a5Nat, a *a3Alloc) {
	t.Helper()
	ref := n.ctx.a3BindContext(a, true)
	if ref == nil || ref.token != a3TokContextInvalidated {
		t.Fatalf("publication %+v want context-invalidated", ref)
	}
	if !a.lost || n.ctx.a3.latch == nil {
		t.Fatalf("loss flag %v latch %v", a.lost, n.ctx.a3.latch)
	}
	if a5HasTrace(a.trace, "W") {
		t.Fatalf("a W call at publication")
	}
	n.ctx.pruneShadowAt(a)
	if a.outcome != "not-owned" {
		t.Fatalf("receipt %q want not-owned", a.outcome)
	}
	a5NoDelegate(t, a)
}

// a5HeldDistinct asserts T141(c)'s precondition with the product's own
// identity adapter: A's directory object is still allocated at held (its
// acquisition tuple), so the linked worktree now at A's pathname is a
// distinct object. A coinciding tuple would be AE3's ID-reuse residual.
func a5HeldDistinct(t *testing.T, a *a3Alloc, held string) {
	t.Helper()
	m := defaultRootMeta()
	if o := m.pathObserve(held); o.kind != a3ObsDir || o.tuple != a.tuple {
		t.Fatalf("fixture: A's directory is not held at %s: %+v", held, o)
	}
	if o := m.pathObserve(a.path); o.kind != a3ObsDir || o.tuple == a.tuple {
		t.Fatalf("fixture: the substitute reuses A's identity (AE3 residual), not a distinct allocation: %+v", o)
	}
}

func a5T141(arm string) func(*testing.T, a5Leaf) {
	return func(t *testing.T, _ a5Leaf) {
		n := newA5Nat(t, false)
		switch arm {
		case "clean-admission-main-root":
			a := n.alloc()
			if ref := n.ctx.a3AdmitAllocation(a); ref != nil {
				t.Fatalf("admission %+v", ref)
			}
			got := strings.Join(a.trace, ",")
			if got != "acquire,bracket,first-equal,probes,query,parse,registration,6a,last-equal" {
				t.Fatalf("g: admission trace %q", got)
			}
			before := len(a.trace)
			// Two independent consumers of the same entry.
			for i := 0; i < 2; i++ {
				if ref := n.ctx.a3BindContext(a, true); ref != nil {
					t.Fatalf("consumer %d: %+v", i, ref)
				}
			}
			pub := a.trace[before:]
			if strings.Join(pub, ",") != strings.Repeat("bracket,first-equal,probes,query,parse,registration,6a,last-equal,", 2)[:len(strings.Join(pub, ","))] || len(pub) != 16 {
				t.Fatalf("g: publication traces %v", pub)
			}
			return
		case "a-ordinary-directory":
			a := a5Admitted(t, n)
			if err := os.RemoveAll(a.path); err != nil {
				t.Fatal(err)
			}
			if err := os.Mkdir(a.path, 0o755); err != nil {
				t.Fatal(err)
			}
			a5PublishLoss(t, n, a)
		case "b-gitfile-removed":
			a := a5Admitted(t, n)
			if err := os.Remove(filepath.Join(a.path, ".git")); err != nil {
				t.Fatal(err)
			}
			a5PublishLoss(t, n, a)
			if _, err := os.Lstat(a.path); err != nil {
				t.Fatalf("finalizer removed a flagged directory")
			}
		case "c-other-worktree":
			a := a5Admitted(t, n)
			// Hold A's directory object aside so the substitute cannot
			// reuse its file ID: deleting A first let Linux hand the new
			// worktree A's inode, which is AE3's disclosed ID-reuse
			// residual, not a T141(c) substitute.
			held := filepath.Join(a5CanonicalDir(t), "a-held")
			if err := os.Rename(a.path, held); err != nil {
				t.Fatal(err)
			}
			mustGit(t, n.f.root, "worktree", "prune")
			mustGit(t, n.f.root, "worktree", "add", "--detach", "-q", a.path, n.commit)
			a5HeldDistinct(t, a, held)
			a5PublishLoss(t, n, a)
			if got := strings.Join(a.trace, ","); got != "bracket,first-equal" {
				t.Fatalf("c: the substitute must be refused at the first Equal: %q", got)
			}
		case "d-first-equal-local", "d-last-equal-local":
			a := a5Admitted(t, n)
			k := 1
			if arm == "d-last-equal-local" {
				k = 2
			}
			m := n.inject(&a5ScriptMeta{onPath: func(c int, o a3RootObs) a3RootObs {
				if c == k {
					return a5Local
				}
				return o
			}})
			ref := n.ctx.a3BindContext(a, true)
			if ref == nil || ref.detail != "context-cwd@"+a.label+": identity-unavailable" || a.lost || n.ctx.a3.latch != nil {
				t.Fatalf("local endpoint: %+v lost=%v latch=%v", ref, a.lost, n.ctx.a3.latch)
			}
			m.onPath = nil
			if ref := n.ctx.a3BindContext(a, true); ref != nil {
				t.Fatalf("a later clean consumer was poisoned: %+v", ref)
			}
		case "e-wrong-commondir", "e-prime-restored-after-last-equal", "f-wrong-backlink":
			a := n.alloc()
			admin := a5AdminDir(t, a)
			other := a5CanonicalDir(t)
			gitInitVerifyTest(t, other)
			file, orig := "commondir", ""
			if b, err := os.ReadFile(filepath.Join(admin, "commondir")); err == nil {
				orig = string(b)
			}
			bad := filepath.Join(other, ".git") + "\n"
			if arm == "f-wrong-backlink" {
				file = "gitdir"
				b, _ := os.ReadFile(filepath.Join(admin, "gitdir"))
				orig = string(b)
				bad = filepath.Join(other, ".git") + "\n"
			}
			healthy, _ := tryGit(a.path, gitutil.BindingQueryArgs...)
			if err := os.WriteFile(filepath.Join(admin, file), []byte(bad), 0o644); err != nil {
				t.Fatal(err)
			}
			if got, _ := tryGit(a.path, gitutil.BindingQueryArgs...); got != healthy {
				t.Fatalf("fixture: the binding query bytes changed (%q vs %q)", got, healthy)
			}
			if arm == "e-prime-restored-after-last-equal" {
				n.inject(&a5ScriptMeta{onPath: func(c int, o a3RootObs) a3RootObs {
					if c == 2 {
						os.WriteFile(filepath.Join(admin, file), []byte(orig), 0o644)
					}
					return o
				}})
			}
			ref := n.ctx.a3AdmitAllocation(a)
			if ref == nil || !a.lost || n.ctx.a3.latch == nil || len(a.binding) != 0 {
				t.Fatalf("admission %+v lost=%v latch=%v binding=%q", ref, a.lost, n.ctx.a3.latch, a.binding)
			}
			if got := strings.Join(a.trace, ","); got != "acquire,bracket,first-equal,probes,query,parse,registration" {
				t.Fatalf("g: refusal must stop the trace at registration: %q", got)
			}
			os.WriteFile(filepath.Join(admin, file), []byte(orig), 0o644)
			n.ctx.pruneShadowAt(a)
			if a.outcome != "not-owned" {
				t.Fatalf("receipt %q", a.outcome)
			}
		}
	}
}

// ── A5-T121 optional real-volume control ─────────────────────────────────

func a5T121Symlink(t *testing.T, l a5Leaf) {
	n := newA5Nat(t, false)
	a := n.alloc()
	n.phasesThrough(a, "W1")
	target := filepath.Join(a5CanonicalDir(t), "target")
	if err := os.Mkdir(target, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(target, "KEEP"), []byte("keep\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.RemoveAll(a.path); err != nil {
		t.Fatal(err)
	}
	err := os.Symlink(target, a.path)
	a5Capability(t, l, err == nil, "os.Symlink: "+errString(err))
	ph := n.phase(a, "W2")
	if !ph.latched || a5HasTrace(ph.trace, "open") {
		t.Fatalf("a link at A was followed: %+v", ph)
	}
	n.ctx.pruneShadowAt(a)
	if a.outcome != "not-owned" {
		t.Fatalf("receipt %q", a.outcome)
	}
	if b, err := os.ReadFile(filepath.Join(target, "KEEP")); err != nil || string(b) != "keep\n" {
		t.Fatalf("link target changed: %q %v", b, err)
	}
}

// ── The leaf table ───────────────────────────────────────────────────────

var (
	a5LinkPlatforms = []string{"darwin", "linux"}
	a5CasePlatforms = []string{"darwin"}
)

// a5WindowsTable is the single source of TestA5Windows's leaves and of
// the leaf manifest check.
func a5WindowsTable() []a5Leaf {
	var ls []a5Leaf
	add := func(path string, run a5Case) {
		ls = append(ls, a5Leaf{path: path, run: run})
	}
	opt := func(path string, requiredOn []string, run a5Case) {
		ls = append(ls, a5Leaf{path: path, optional: true, requiredOn: requiredOn, run: run})
	}
	a5ComparatorLeaves(add)
	a6WindowsLeaves(add)
	for _, arm := range []string{"sibling", "self", "clean-consumer"} {
		add("A5-T143/report/"+arm, a5Bind1(a5T143, arm))
	}
	add("A5-T144/injected/c/renderer", a5Bind1(a5T144c, false))
	opt("A5-T144/real-symlink/c/retained-consumer", []string{"darwin", "linux"}, a5Bind1(a5T144c, true))
	// A5-T122 real root loss, native on every OS.
	for _, w := range []string{"W2", "W3"} {
		add("A5-T122/native/"+w+"/removal", a5Bind2(a5T122, w, false))
		add("A5-T122/native/"+w+"/replacement", a5Bind2(a5T122, w, true))
	}
	add("A5-T122/native/late/replacement", a5Fixed(a5T122Late))
	// A5-T123 benign handle-release positives.
	for _, w := range []string{"W1", "W2", "W3"} {
		add("A5-T123/native/"+w+"/own-cleanup", a5Bind1(a5T123Own, w))
		add("A5-T123/native/"+w+"/same-owner-alloc", a5Bind1(a5T123SameOwner, w))
	}
	// A5-T124 phase scope and identity (injected).
	for _, w := range []string{"W1", "W2", "W3"} {
		for _, arm := range []string{"observation-error", "close-error", "panic", "unsupported-control"} {
			add("A5-T124/injected/"+w+"/"+arm, a5Bind2(a5T124, w, arm))
		}
	}
	for _, w := range []string{"W2", "W3"} {
		add("A5-T124/injected/"+w+"/swap-at-open", a5Bind2(a5T124, w, "swap-at-open"))
		add("A5-T124/injected/"+w+"/lazy-path-identity", a5Bind2(a5T124, w, "lazy-path-identity"))
	}
	add("A5-T124/injected/no-handle-retained", a5Fixed(a5T124NoHandleRetained))
	// D56 row groups shared with their ordinary tests.
	a5RowLeaves(add)
	a5NestedLeaves(add)
	a5T96Leaves(add)
	a5T99T100Leaves(add)
	a5T108Leaves(add)
	a5T114Leaves(add)
	a5T131Leaves(add)
	// A5-T107 late member-anchor alias (real Git).
	a5T107Leaves(add)
	// A5-T115 determinism under --all orders and JSON round-trip.
	a5T115Leaves(add)
	// A5-T117 cost.
	a5T117Leaves(add)
	a5T92Leaves(add)
	// A5-T97 wrong physical type (injected).
	a5T97Leaves(add)
	// A5-T98 confinement (injected).
	a5T98Leaves(add)
	// A5-T101 post-skip B11 root loss (injected).
	a5T101Leaves(add)
	// A5-T126–A5-T128 W1.
	for _, arm := range []string{"missing", "non-directory", "link", "differs-from-handle"} {
		add("A5-T126/injected/"+arm, a5Bind1(a5T126, arm))
	}
	add("A5-T126/injected/verify-r29-context-invalidated", a5Fixed(a5T126Verify))
	add("A5-T127/injected/control-order", a5Bind1(a5T127, "control"))
	add("A5-T127/injected/lazy-prestat-swap", a5Bind1(a5T127, "lazy-prestat-swap"))
	for _, arm := range []string{"i-pre-open", "ii-post-open", "iii-recheck", "contrast-different-tuple"} {
		add("A5-T128/injected/"+arm, a5Bind1(a5T128, arm))
	}
	// A5-T129 / A5-T130 cleanup faults.
	for _, arm := range []string{"fault", "nested-fault", "control"} {
		add("A5-T129/injected/"+arm, a5Bind1(a5T129, arm))
	}
	add("A5-T129/injected/same-public-report", a5Fixed(a5T129Report))
	add("A5-T130/injected/prior-prune-fault", a5Fixed(a5T130))
	// A5-T132 raw inputs, A5-T133 raw outcomes.
	add("A5-T132/injected/raw-inputs-and-m1", a5Fixed(a5T132))
	for _, w := range []string{"W1", "W2", "W3"} {
		for _, op := range a5T133Ops() {
			if w != "W1" && strings.HasPrefix(op.name, "recheck-") {
				continue
			}
			add("A5-T133/injected/"+w+"/"+op.name, a5Bind2(a5T133, w, op))
		}
	}
	add("A5-T133/injected/git-query-failure", a5Fixed(a5T133GitQuery))
	// A5-T134 Local versus sticky.
	for _, arm := range []string{"i-open-not-exist", "ii-inaccessible", "ii-not-a-directory", "iii-handle-id"} {
		add("A5-T134/injected/"+arm, a5Bind1(a5T134, arm))
	}
	// A5-T135 W1 recheck.
	for _, arm := range []string{"a-distinct-directory", "b-renamed-away", "c-link", "d-b-through-sampling", "stable"} {
		add("A5-T135/injected/"+arm, a5Bind1(a5T135, arm))
	}
	add("A5-T135/injected/last-w3-id-fault", a5Bind1(a5T135LastFault, "id"))
	add("A5-T135/injected/last-w3-close-fault", a5Bind1(a5T135LastFault, "close"))
	// A5-T136 real stale finalizer, bare and nested owner.
	for _, owner := range []string{"bare", "nested"} {
		for _, arm := range []string{"i-prior-prune", "ii-later-registered", "ii-m4-owner-to-newest", "iii-file", "iv-w-seen", "iv-late"} {
			add("A5-T136/real/"+owner+"/"+arm, a5Bind2(a5T136, owner == "nested", arm))
		}
	}
	// A5-T137 source guard and its mutants.
	add("A5-T137/guard/unmutated", a5Fixed(a5T137))
	for i, mu := range a5T137Mutants {
		add("A5-T137/guard/mutant/"+mu.name, a5Bind1(a5T137Mutant, i))
	}
	// A5-T138 native identity positive.
	add("A5-T138/native/identity-positive", a5Fixed(a5T138))
	// A5-T139 ownership trace.
	for _, lifetime := range []string{"ordinary", "retained"} {
		for _, fault := range []string{"clean", "equal-raw-close", "mismatch-raw-close", "wrong-type-close"} {
			add("A5-T139/raw-cleanup/"+lifetime+"/"+fault, a5Bind2(a5T139RawCleanup, lifetime, fault))
		}
	}
	for _, lifetime := range []string{"error", "panic"} {
		add("A5-T139/raw-cleanup/"+lifetime+"/equal-raw-close", a5Bind2(a5T139RawCleanup, lifetime, "equal-raw-close"))
	}
	for _, arm := range []string{"invalid-original-tuple", "lexical-veto", "flagged-back-to-original", "missing", "mismatched", "wrong-type-reparse", "locally-unreadable", "gate-refused", "independent-b-behind-latch"} {
		add("A5-T139/injected/"+arm, a5Bind1(a5T139, arm))
	}
	// A5-T140 real Git interleaving.
	add("A5-T140/real/bare", a5Bind1(a5T140, false))
	add("A5-T140/real/nested", a5Bind1(a5T140, true))
	// A5-T141 bracket, real registered A.
	add("A5-T141/publication/stable", a5Bind2(a5T141LastClose, false, false))
	add("A5-T141/publication/stable-close-error", a5Bind2(a5T141LastClose, false, true))
	add("A5-T141/publication/changed", a5Bind2(a5T141LastClose, true, false))
	add("A5-T141/publication/changed-close-error", a5Bind2(a5T141LastClose, true, true))
	add("A5-T141/publication/changed-6a-error", a5Fixed(a5T141ChangedAtSixA))
	add("A5-T141/publication/retained-child-report", a5Fixed(a5T141ChangedBindingReport))
	for _, arm := range []string{"clean-admission-main-root", "a-ordinary-directory", "b-gitfile-removed", "c-other-worktree", "e-wrong-commondir", "e-prime-restored-after-last-equal", "f-wrong-backlink"} {
		add("A5-T141/real/"+arm, a5Bind1(a5T141, arm))
	}
	for _, arm := range []string{"d-first-equal-local", "d-last-equal-local"} {
		add("A5-T141/injected/"+arm, a5Bind1(a5T141, arm))
	}
	for _, arm := range a5T141qArms {
		add("A5-T141/injected/"+arm, a5Bind1(a5T141q, arm))
	}
	// A5-T142 caller-spelling preflight.
	add("A5-T142/injected/a/different-spelling", a5Bind1(a5T142a, "different"))
	add("A5-T142/injected/a/error", a5Bind1(a5T142a, "error"))
	for _, arm := range []string{"ascii-case", "nfc-nfd", "listing-error"} {
		add("A5-T142/injected/a-prime/"+arm, a5Bind1(a5T142aPrime, arm))
	}
	add("A5-T142/injected/a-prime/windows-shaped", a5Fixed(a5T142WindowsShaped))
	add("A5-T142/native/a-double-prime/volume-kind", a5Fixed(a5T142aDoublePrime))
	opt("A5-T142/real/b/symlink-alias", a5LinkPlatforms, a5Fixed(a5T142b))
	opt("A5-T142/real/b/var-alias", a5CasePlatforms, a5Fixed(a5T142bVar))
	opt("A5-T142/real/c/case-alias", a5CasePlatforms, a5Fixed(a5T142c))
	add("A5-T142/real/d/physical-root", a5Bind1(a5T142d, "physical-root"))
	add("A5-T142/real/d/mixed-case-nfd", a5Bind1(a5T142d, "mixed-case-nfd"))
	// A5-T144 caller root-common.
	opt("A5-T144/real-symlink/a/between-allocations", a5LinkPlatforms, a5Bind1(a5T144ab, "a-between-allocations"))
	opt("A5-T144/real-symlink/b/unchanged-bytes", a5LinkPlatforms, a5Bind1(a5T144ab, "b-unchanged-bytes"))
	for _, e := range []struct{ name, ending string }{{"lf", "\n"}, {"crlf", "\r\n"}, {"lf-cr-lf", "\n\r\n"}} {
		add("A5-T144/real/d/relative-"+e.name, a5Bind1(a5T144d, e.ending))
	}
	add("A5-T144/real/d/git-written", a5Fixed(a5T144dGitWritten))
	for _, field := range []string{"gitfile", "commondir"} {
		add("A5-T144/injected/e/establishment-"+field, a5Bind1(a5T144eEstablishment, field))
		add("A5-T144/injected/e/6a-"+field, a5Bind1(a5T144eSixA, field))
	}
	add("A5-T144/injected/f/establishes-once", a5Bind1(a5T144f, "establishes-once"))
	add("A5-T144/real/f/prior-root-failure", a5Bind1(a5T144f, "prior-root-failure"))
	add("A5-T144/pure/g/classifier", a5Fixed(a5T144gClassifier))
	add("A5-T144/injected/g/reader", a5Fixed(a5T144gReader))
	add("A5-T144/native/g/production-reader", a5Fixed(a5T144gNative))
	add("A5-T144/real/h/comparison-ii", a5Fixed(a5T144h))
	for _, arm := range []string{"establishment-read-error", "6a-read-error", "establishment-short-read", "6a-short-read",
		"establishment-gitfile-vanished", "6a-gitfile-vanished", "6a-zero-length-malformed"} {
		add("A5-T144/injected/i/"+arm, a5Bind1(a5T144i, arm))
	}
	add("A5-T144/real/i/6a-form-change", a5Bind1(a5T144i, "6a-form-change"))
	for _, arm := range []string{"gitfile-at-limit", "gitfile-over-limit-establishment", "gitfile-over-limit-6a",
		"commondir-empty-establishment", "commondir-terminator-establishment", "commondir-empty-6a", "commondir-terminator-6a"} {
		add("A5-T144/injected/j/"+arm, a5Bind1(a5T144j, arm))
	}
	add("A5-T144/real/j/commondir-absent-main", a5Bind1(a5T144j, "commondir-absent-main"))
	add("A5-T144/injected/k/last-sample", a5Fixed(a5T144k))
	a5T91Leaves(add)
	// A5-T121 optional real-volume controls.
	opt("A5-T121/real/a5-t98-symlink-at-a", nil, a5Fixed(a5T121Symlink))
	add("A5-T114/E6/distinct-W1-W2-expectations", a5Fixed(a5T114DistinctExpectations))
	add("A5-T117/terminal-before-shadow", a5Fixed(a5T117BeforeEvidence))
	add("A5-T73/r29/fail-first", a5Bind2(a5T73Stable, "r29", "fail-first"))
	add("A5-T73/r29/pass-first", a5Bind2(a5T73Stable, "r29", "pass-first"))
	add("A5-T73/r29/nested", a5Bind2(a5T73Stable, "r29", "nested"))
	add("A5-T73/d13/fail-first", a5Bind2(a5T73Stable, "d13", "fail-first"))
	add("A5-T73/d13/pass-first", a5Bind2(a5T73Stable, "d13", "pass-first"))
	add("A5-T73/d13/nested", a5Bind2(a5T73Stable, "d13", "nested"))
	add("A5-T73/d49/fail-first", a5Bind2(a5T73Stable, "d49", "fail-first"))
	add("A5-T73/d49/pass-first", a5Bind2(a5T73Stable, "d49", "pass-first"))
	add("A5-T73/d49/nested", a5Bind2(a5T73Stable, "d49", "nested"))
	add("A5-T134/later/missing/same-run", a5Bind2(a5T134Later, "missing", "same-run"))
	add("A5-T134/later/missing/aggregate", a5Bind2(a5T134Later, "missing", "aggregate"))
	add("A5-T134/later/access/same-run", a5Bind2(a5T134Later, "access", "same-run"))
	add("A5-T134/later/access/aggregate", a5Bind2(a5T134Later, "access", "aggregate"))
	add("A5-T134/later/not-directory/same-run", a5Bind2(a5T134Later, "not-directory", "same-run"))
	add("A5-T134/later/not-directory/aggregate", a5Bind2(a5T134Later, "not-directory", "aggregate"))
	add("A5-T134/later/handle-id/same-run", a5Bind2(a5T134Later, "handle-id", "same-run"))
	add("A5-T134/later/handle-id/aggregate", a5Bind2(a5T134Later, "handle-id", "aggregate"))
	opt("A5-T121/real/case-volume-alias", nil, a5Fixed(a5T121VolumeAlias))
	add("A5-T139/raw-acquisition/not-found", a5Bind2(a5T139RawEndpoint, "acquisition", "not-found"))
	add("A5-T139/raw-acquisition/access", a5Bind2(a5T139RawEndpoint, "acquisition", "access"))
	add("A5-T139/raw-acquisition/sharing", a5Bind2(a5T139RawEndpoint, "acquisition", "sharing"))
	add("A5-T139/raw-acquisition/name-too-long", a5Bind2(a5T139RawEndpoint, "acquisition", "name-too-long"))
	add("A5-T139/raw-acquisition/class-error", a5Bind2(a5T139RawEndpoint, "acquisition", "class-error"))
	add("A5-T139/raw-acquisition/id-error", a5Bind2(a5T139RawEndpoint, "acquisition", "id-error"))
	add("A5-T139/raw-acquisition/zero", a5Bind2(a5T139RawEndpoint, "acquisition", "zero"))
	add("A5-T139/raw-acquisition/all-ff", a5Bind2(a5T139RawEndpoint, "acquisition", "all-ff"))
	add("A5-T139/raw-acquisition/unavailable", a5Bind2(a5T139RawEndpoint, "acquisition", "unavailable"))
	add("A5-T139/raw-acquisition/wrong-type", a5Bind2(a5T139RawEndpoint, "acquisition", "wrong-type"))
	add("A5-T139/raw-acquisition/wrong-type-close", a5Bind2(a5T139RawEndpoint, "acquisition", "wrong-type-close"))
	add("A5-T139/raw-acquisition/equal-raw-close", a5Bind2(a5T139RawEndpoint, "acquisition", "equal-raw-close"))
	add("A5-T139/raw-finalizer/not-found", a5Bind2(a5T139RawEndpoint, "finalizer", "not-found"))
	add("A5-T139/raw-finalizer/access", a5Bind2(a5T139RawEndpoint, "finalizer", "access"))
	add("A5-T139/raw-finalizer/sharing", a5Bind2(a5T139RawEndpoint, "finalizer", "sharing"))
	add("A5-T139/raw-finalizer/name-too-long", a5Bind2(a5T139RawEndpoint, "finalizer", "name-too-long"))
	add("A5-T139/raw-finalizer/class-error", a5Bind2(a5T139RawEndpoint, "finalizer", "class-error"))
	add("A5-T139/raw-finalizer/id-error", a5Bind2(a5T139RawEndpoint, "finalizer", "id-error"))
	add("A5-T139/raw-finalizer/zero", a5Bind2(a5T139RawEndpoint, "finalizer", "zero"))
	add("A5-T139/raw-finalizer/all-ff", a5Bind2(a5T139RawEndpoint, "finalizer", "all-ff"))
	add("A5-T139/raw-finalizer/unavailable", a5Bind2(a5T139RawEndpoint, "finalizer", "unavailable"))
	add("A5-T139/raw-finalizer/wrong-type", a5Bind2(a5T139RawEndpoint, "finalizer", "wrong-type"))
	add("A5-T139/raw-finalizer/wrong-type-close", a5Bind2(a5T139RawEndpoint, "finalizer", "wrong-type-close"))
	add("A5-T139/raw-finalizer/equal-raw-close", a5Bind2(a5T139RawEndpoint, "finalizer", "equal-raw-close"))
	add("A5-T114/E6/ordinary-tree/missing", a5Bind1(a5T114OrdinaryTree, "missing"))
	add("A5-T114/E6/ordinary-tree/exec", a5Bind1(a5T114OrdinaryTree, "exec"))
	add("A5-T114/E6/ordinary-tree/parse", a5Bind1(a5T114OrdinaryTree, "parse"))
	add("A5-T117/full-argv/forward", a5Bind1(a5T117ActualCost, "forward"))
	add("A5-T117/full-argv/dormant", a5Bind1(a5T117ActualCost, "dormant"))
	add("A5-T117/full-argv/triggered", a5Bind1(a5T117ActualCost, "triggered"))
	add("A5-T141/operational/two-consumers-main", a5Bind1(a5T141Consumers, false))
	add("A5-T141/operational/two-consumers-linked", a5Bind1(a5T141Consumers, true))
	add("A5-T141/operational/admission-main", a5Bind1(a5T141Admission, false))
	add("A5-T141/operational/admission-linked", a5Bind1(a5T141Admission, true))
	for _, stage := range []string{"admission", "publication"} {
		for _, fault := range []string{"e", "e-prime", "f"} {
			add("A5-T141/operational/"+stage+"/"+fault, a5Bind2(a5T141Registration, stage, fault))
		}
	}
	opt("A5-T142/real/b-prime/healthy", a5LinkPlatforms, a5Bind1(a5T142Linked, false))
	opt("A5-T142/real/b-prime/foreign", a5LinkPlatforms, a5Bind1(a5T142Linked, true))
	for _, kind := range []string{"symlink", "junction"} {
		for _, position := range []string{"root", "ancestor", "leaf"} {
			opt("A5-T121/real/"+kind+"/"+position+"/initial-W1", nil, a5Bind3(a5T121Links, kind, position, 1))
			opt("A5-T121/real/"+kind+"/"+position+"/replacement-W2", nil, a5Bind3(a5T121Links, kind, position, 2))
			opt("A5-T121/real/"+kind+"/"+position+"/replacement-W3", nil, a5Bind3(a5T121Links, kind, position, 3))
		}
	}
	opt("A5-T144/real-symlink/a/public-d46", a5LinkPlatforms, a5Bind1(a5T144Public, "a"))
	opt("A5-T144/real-symlink/b/public-d46", a5LinkPlatforms, a5Bind1(a5T144Public, "b"))
	add("A5-T144/real/f/constructor-order", a5Fixed(a5T144fOrder))
	add("A5-T97/injected/unsupported-sys-directory-bits", a5Fixed(a5T97UnsupportedSys))
	return ls
}
