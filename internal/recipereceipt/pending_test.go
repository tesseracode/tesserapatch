package recipereceipt

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"sort"
	"strings"
	"testing"
)

const laneRoot = RecipeLaneRoot + "/"

type laneTree struct {
	t    *testing.T
	root string
}

func newLaneTree(t *testing.T) *laneTree {
	t.Helper()
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, ".tpatch", "features"), 0o755); err != nil {
		t.Fatal(err)
	}
	return &laneTree{t: t, root: root}
}

func (l *laneTree) path(rel string) string { return filepath.Join(l.root, filepath.FromSlash(rel)) }

func (l *laneTree) write(rel string) {
	l.t.Helper()
	if err := os.MkdirAll(filepath.Dir(l.path(rel)), 0o755); err != nil {
		l.t.Fatal(err)
	}
	if err := os.WriteFile(l.path(rel), []byte("{}"), 0o600); err != nil {
		l.t.Fatal(err)
	}
}

func (l *laneTree) mkdir(rel string) {
	l.t.Helper()
	if err := os.MkdirAll(l.path(rel), 0o755); err != nil {
		l.t.Fatal(err)
	}
}

func (l *laneTree) symlink(target, rel string) {
	l.t.Helper()
	if err := os.MkdirAll(filepath.Dir(l.path(rel)), 0o755); err != nil {
		l.t.Fatal(err)
	}
	if err := os.Symlink(target, l.path(rel)); err != nil {
		l.t.Skipf("symlinks unavailable: %v", err)
	}
}

// image lists every entry under root with its type, mode and size, so a
// probe that creates, removes or rewrites anything is detected.
func (l *laneTree) image() string {
	l.t.Helper()
	var rows []string
	err := filepath.WalkDir(l.root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		info, err := os.Lstat(p)
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(l.root, p)
		rows = append(rows, fmt.Sprintf("%s %v %d %d", filepath.ToSlash(rel), info.Mode(), info.Size(), info.ModTime().UnixNano()))
		return nil
	})
	if err != nil {
		l.t.Fatal(err)
	}
	sort.Strings(rows)
	return strings.Join(rows, "\n")
}

// requireNativeLanes skips a test of the native lane scan on a host
// whose lane reads take the portable refusal path.
func requireNativeLanes(t *testing.T) {
	t.Helper()
	if !laneHostSupported {
		t.Skip("native lane reads are not qualified on this host; the portable path is tested separately")
	}
}

// withUnsupportedLaneHost runs the rest of the test as if on a host
// without a qualified no-follow directory open.
func withUnsupportedLaneHost(t *testing.T) {
	t.Helper()
	saved := laneHostSupported
	laneHostSupported = false
	t.Cleanup(func() { laneHostSupported = saved })
}

const unsupportedLaneRoot = RecipeLaneRoot + " cannot be inspected safely on this host"

func TestPendingRecipeLaneBarrier(t *testing.T) {
	badLane, badEntry := "bad\nlane\x1b[0m\u202e", "x\ny"
	if runtime.GOOS == "windows" {
		// Win32 rejects C0 characters in filenames; C1 controls and bidi
		// overrides are representable and still unsafe to display verbatim.
		badLane, badEntry = "bad\u0085lane\u202e", "x\u0085y"
	}
	cases := []struct {
		name   string
		setup  func(*laneTree)
		code   Code
		exit   int
		detail string
	}{
		{name: "no local directory"},
		{name: "no workspace", setup: func(l *laneTree) {
			if err := os.RemoveAll(l.path(".tpatch")); err != nil {
				l.t.Fatal(err)
			}
		}},
		{name: "no lane root", setup: func(l *laneTree) { l.mkdir(".tpatch/local/sessions") }},
		{name: "empty lane root", setup: func(l *laneTree) { l.mkdir(RecipeLaneRoot) }},
		{name: "empty lane", setup: func(l *laneTree) { l.mkdir(laneRoot + "demo") }},
		{name: "empty recipe-txn", setup: func(l *laneTree) { l.mkdir(laneRoot + "demo/recipe-txn") }},
		{name: "pending journal", setup: func(l *laneTree) { l.write(laneRoot + "demo/recipe-txn/journal.json") },
			code: CodeRecoveryRequired, exit: ExitPolicy, detail: laneRoot + "demo/recipe-txn holds journal.json, so a recipe transaction may be pending (not decoded)"},
		{name: "pending journal on another slug", setup: func(l *laneTree) {
			l.mkdir(laneRoot + "demo/recipe-txn")
			l.write(laneRoot + "other/recipe-txn/journal.json")
		}, code: CodeRecoveryRequired, exit: ExitPolicy, detail: laneRoot + "other/recipe-txn holds journal.json, so a recipe transaction may be pending (not decoded)"},
		{name: "journal plus temporary", setup: func(l *laneTree) {
			l.write(laneRoot + "demo/recipe-txn/journal.json")
			l.write(laneRoot + "demo/recipe-txn/journal.json.tmp")
		}, code: CodeRecoveryConflict, exit: ExitPolicy, detail: laneRoot + "demo/recipe-txn holds unrecognized entries"},
		{name: "orphan temporary", setup: func(l *laneTree) { l.write(laneRoot + "demo/recipe-txn/journal.tmp") },
			code: CodeRecoveryConflict, exit: ExitPolicy, detail: laneRoot + "demo/recipe-txn holds unrecognized entries"},
		{name: "directory journal", setup: func(l *laneTree) { l.mkdir(laneRoot + "demo/recipe-txn/journal.json") },
			code: CodeRecoveryConflict, exit: ExitPolicy, detail: laneRoot + "demo/recipe-txn/journal.json is not a regular file"},
		{name: "linked journal", setup: func(l *laneTree) {
			l.write("elsewhere/journal.json")
			l.symlink(l.path("elsewhere/journal.json"), laneRoot+"demo/recipe-txn/journal.json")
		}, code: CodeRecoveryConflict, exit: ExitPolicy, detail: laneRoot + "demo/recipe-txn/journal.json is not a regular file"},
		{name: "unknown lane entry", setup: func(l *laneTree) { l.write(laneRoot + "demo/notes") },
			code: CodeRecoveryConflict, exit: ExitPolicy, detail: laneRoot + "demo/notes is not a recognized lane entry"},
		{name: "non-slug lane", setup: func(l *laneTree) { l.mkdir(laneRoot + "Bad Lane") },
			code: CodeRecoveryConflict, exit: ExitPolicy, detail: fmt.Sprintf("%q is not a feature lane", laneRoot+"Bad Lane")},
		{name: "reserved device lane", setup: func(l *laneTree) { l.mkdir(laneRoot + "con") },
			code: CodeRecoveryConflict, exit: ExitPolicy, detail: laneRoot + "con is not a feature lane"},
		{name: "file lane", setup: func(l *laneTree) { l.write(laneRoot + "demo") },
			code: CodeRecoveryConflict, exit: ExitPolicy, detail: laneRoot + "demo is not a plain lane directory"},
		{name: "file recipe-txn", setup: func(l *laneTree) { l.write(laneRoot + "demo/recipe-txn") },
			code: CodeRecoveryConflict, exit: ExitPolicy, detail: laneRoot + "demo/recipe-txn is not a plain lane directory"},
		{name: "two pending lanes", setup: func(l *laneTree) {
			l.write(laneRoot + "alpha/recipe-txn/journal.json")
			l.write(laneRoot + "beta/recipe-txn/journal.json")
		}, code: CodeRecoveryConflict, exit: ExitPolicy, detail: RecipeLaneRoot + " has more than one lane holding journal.json (alpha, beta)"},
		{name: "ten pending lanes", setup: func(l *laneTree) {
			for i := 10; i >= 1; i-- {
				l.write(fmt.Sprintf("%slane-%02d/recipe-txn/journal.json", laneRoot, i))
			}
		}, code: CodeRecoveryConflict, exit: ExitPolicy, detail: RecipeLaneRoot +
			" has more than one lane holding journal.json (lane-01, lane-02, lane-03, lane-04, lane-05, lane-06, lane-07, lane-08, and 2 more)"},
		{name: "conflict outranks required", setup: func(l *laneTree) {
			l.write(laneRoot + "alpha/recipe-txn/journal.json")
			l.write(laneRoot + "zeta/unknown")
		}, code: CodeRecoveryConflict, exit: ExitPolicy, detail: laneRoot + "zeta/unknown is not a recognized lane entry"},
		{name: "least conflict by detail", setup: func(l *laneTree) {
			l.write(laneRoot + "zeta/unknown")
			l.write(laneRoot + "alpha/recipe-txn/journal.json.tmp")
			l.mkdir(laneRoot + "Bad Lane")
		}, code: CodeRecoveryConflict, exit: ExitPolicy, detail: fmt.Sprintf("%q is not a feature lane", laneRoot+"Bad Lane")},
		{name: "control characters in a lane name", setup: func(l *laneTree) { l.mkdir(laneRoot + badLane) },
			code: CodeRecoveryConflict, exit: ExitPolicy, detail: fmt.Sprintf("%q is not a feature lane", laneRoot+badLane)},
		{name: "control characters in a lane entry", setup: func(l *laneTree) { l.write(laneRoot + "demo/" + badEntry) },
			code: CodeRecoveryConflict, exit: ExitPolicy, detail: fmt.Sprintf("%q is not a recognized lane entry", laneRoot+"demo/"+badEntry)},
		{name: "file lane root", setup: func(l *laneTree) { l.write(RecipeLaneRoot) },
			code: CodeWorkspaceUnsafe, exit: ExitPolicy, detail: RecipeLaneRoot + " is not a plain directory"},
		{name: "file local directory", setup: func(l *laneTree) { l.write(".tpatch/local") },
			code: CodeWorkspaceUnsafe, exit: ExitPolicy, detail: ".tpatch/local is not a plain directory"},
		{name: "linked lane", setup: func(l *laneTree) {
			l.mkdir("elsewhere/recipe-txn")
			l.symlink(l.path("elsewhere"), laneRoot+"demo")
		}, code: CodeRecoveryConflict, exit: ExitPolicy, detail: laneRoot + "demo is not a plain lane directory"},
		{name: "linked recipe-txn", setup: func(l *laneTree) {
			l.write("elsewhere/journal.json")
			l.symlink(l.path("elsewhere"), laneRoot+"demo/recipe-txn")
		}, code: CodeRecoveryConflict, exit: ExitPolicy, detail: laneRoot + "demo/recipe-txn is not a plain lane directory"},
		{name: "linked lane root", setup: func(l *laneTree) {
			l.mkdir("elsewhere")
			l.symlink(l.path("elsewhere"), RecipeLaneRoot)
		}, code: CodeWorkspaceUnsafe, exit: ExitPolicy, detail: RecipeLaneRoot + " is not a plain directory"},
		{name: "linked local directory", setup: func(l *laneTree) {
			l.mkdir("elsewhere")
			l.symlink(l.path("elsewhere"), ".tpatch/local")
		}, code: CodeWorkspaceUnsafe, exit: ExitPolicy, detail: ".tpatch/local is not a plain directory"},
		{name: "linked workspace", setup: func(l *laneTree) {
			if err := os.Rename(l.path(".tpatch"), l.path("actual")); err != nil {
				l.t.Fatal(err)
			}
			l.write("actual/local/identity-receipts/demo/recipe-txn/journal.json")
			l.symlink(l.path("actual"), ".tpatch")
		}, code: CodeWorkspaceUnsafe, exit: ExitPolicy, detail: ".tpatch is not a plain directory"},
		{name: "file workspace", setup: func(l *laneTree) {
			if err := os.RemoveAll(l.path(".tpatch")); err != nil {
				l.t.Fatal(err)
			}
			l.write(".tpatch")
		}, code: CodeWorkspaceUnsafe, exit: ExitPolicy, detail: ".tpatch is not a plain directory"},
	}
	for _, native := range []bool{true, false} {
		mode := "portable"
		if native {
			mode = "native"
		}
		for _, tc := range cases {
			t.Run(mode+"/"+tc.name, func(t *testing.T) {
				if native {
					requireNativeLanes(t)
				} else {
					withUnsupportedLaneHost(t)
				}
				l := newLaneTree(t)
				if tc.setup != nil {
					tc.setup(l)
				}
				code, exit, detail := tc.code, tc.exit, tc.detail
				// The portable path refuses any present lane root unread; only
				// the workspace shape above it is judged the same way.
				if _, err := os.Lstat(l.path(RecipeLaneRoot)); !native && err == nil &&
					!strings.HasPrefix(detail, ".tpatch is") && !strings.HasPrefix(detail, ".tpatch/local is") {
					code, exit, detail = CodeWorkspaceUnsafe, ExitPolicy, unsupportedLaneRoot
				}
				before := l.image()
				err := CheckPendingRecipeLanes(l.root)
				if after := l.image(); after != before {
					t.Fatalf("probe changed the tree:\nbefore:\n%s\nafter:\n%s", before, after)
				}
				if code == "" {
					if err != nil {
						t.Fatalf("want clean, got %v", err)
					}
					return
				}
				b, ok := AsBarrierError(fmt.Errorf("wrapped: %w", err))
				if !ok {
					t.Fatalf("want barrier error %s, got %T %v", code, err, err)
				}
				if b.Refusal.Code != code || b.Refusal.Exit != exit || b.Refusal.Detail != detail {
					t.Fatalf("want %s exit %d %q, got %s exit %d %q (%v)", code, exit, detail, b.Refusal.Code, b.Refusal.Exit, b.Refusal.Detail, err)
				}
				if !strings.HasPrefix(err.Error(), string(code)+": ") {
					t.Fatalf("message %q does not lead with %s", err, code)
				}
				if strings.ContainsAny(err.Error(), "\n\x1b\u0085\u202e") {
					t.Fatalf("message carries a raw control: %q", err)
				}
				if got := CodeOf(err); got != code {
					t.Fatalf("CodeOf = %q", got)
				}
			})
		}
	}
}

// An actual unreadable or search-only path is I/O (exit 1) with its
// cause, never "absent" and never permission to run: listing a lane
// directory needs read permission, and the read fails closed.
func TestDisplayPath(t *testing.T) {
	for _, tc := range []struct{ in, want string }{
		{laneRoot + "demo/recipe-txn", laneRoot + "demo/recipe-txn"},
		{"café/ü", "café/ü"},
		{"a b", `"a b"`},
		{"x\ny", `"x\ny"`},
		{"x\x1b[31my", `"x\x1b[31my"`},
		{"x\u0085y", `"x\u0085y"`},
		{"tab\there", `"tab\there"`},
		{`say "hi"`, `"say \"hi\""`},
		{`back\slash`, `"back\\slash"`},
		{`"quoted"`, `"\"quoted\""`},
		{"bidi\u202eexe", `"bidi\u202eexe"`},
		{"nb\u00a0sp", `"nb\u00a0sp"`},
		{"bad\xffbyte", `"bad\xffbyte"`},
		{"", ""},
	} {
		if got := DisplayPath(tc.in); got != tc.want {
			t.Errorf("DisplayPath(%q) = %s, want %s", tc.in, got, tc.want)
		}
	}
}

func TestPendingRecipeLaneBarrierUnreadable(t *testing.T) {
	requireNativeLanes(t)
	if runtime.GOOS == "windows" || os.Geteuid() == 0 {
		t.Skip("needs POSIX permission enforcement")
	}
	for _, tc := range []struct {
		rel  string
		mode fs.FileMode
	}{
		{".tpatch", 0}, {".tpatch", 0o111}, {".tpatch/local", 0}, {".tpatch/local", 0o111},
		{RecipeLaneRoot, 0}, {RecipeLaneRoot, 0o111}, {laneRoot + "demo", 0}, {laneRoot + "demo/recipe-txn", 0},
	} {
		t.Run(fmt.Sprintf("%s %o", tc.rel, tc.mode), func(t *testing.T) {
			l := newLaneTree(t)
			l.mkdir(laneRoot + "demo/recipe-txn")
			if err := os.Chmod(l.path(tc.rel), tc.mode); err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { _ = os.Chmod(l.path(tc.rel), 0o755) })
			err := CheckPendingRecipeLanes(l.root)
			b, ok := AsBarrierError(err)
			if !ok || b.Refusal.Code != CodeWorkspaceUnsafe || b.Refusal.Exit != ExitIO || b.Refusal.Err == nil {
				t.Fatalf("want workspace-unsafe I/O with cause, got %T %v", err, err)
			}
			if !errors.Is(err, fs.ErrPermission) {
				t.Fatalf("cause not retained: %v", err)
			}
			if b.Refusal.Detail != tc.rel {
				t.Fatalf("detail %q, want %q", b.Refusal.Detail, tc.rel)
			}
		})
	}
}

// A lane that vanishes or is replaced between its listing and its open
// is I/O: the barrier never classifies an object it did not list.
func TestPendingRecipeLaneBarrierChangedLane(t *testing.T) {
	requireNativeLanes(t)
	for _, replace := range []bool{false, true} {
		t.Run(fmt.Sprintf("replace=%v", replace), func(t *testing.T) {
			l := newLaneTree(t)
			l.mkdir(laneRoot + "demo/recipe-txn")
			lane := l.path(laneRoot + "demo")
			fired := false
			beforeLaneOpen = func(path string) {
				if path != lane || fired {
					return
				}
				fired = true
				if err := os.Rename(lane, l.path("moved")); err != nil {
					t.Fatal(err)
				}
				if replace {
					l.mkdir(laneRoot + "demo")
				}
			}
			t.Cleanup(func() { beforeLaneOpen = func(string) {} })
			err := CheckPendingRecipeLanes(l.root)
			b, ok := AsBarrierError(err)
			if !fired || !ok || b.Refusal.Code != CodeWorkspaceUnsafe || b.Refusal.Exit != ExitIO ||
				b.Refusal.Detail != laneRoot+"demo" || !errors.Is(err, errLaneChanged) {
				t.Fatalf("got %v", err)
			}
		})
	}
}

// Every directory read is a bounded chunk, and a lane is read whole: an
// unrecognized entry far past the first chunk still refuses.
func TestPendingRecipeLaneBarrierReadsWholeLanes(t *testing.T) {
	requireNativeLanes(t)
	l := newLaneTree(t)
	l.mkdir(laneRoot + "demo/recipe-txn")
	for i := 0; i < 3*laneChunk; i++ {
		l.mkdir(fmt.Sprintf("%slane-%04d/recipe-txn", laneRoot, i))
	}
	l.write(laneRoot + "zz-last/stray")
	var limits []int
	laneReaddir = func(f *os.File, n int) ([]fs.FileInfo, error) {
		limits = append(limits, n)
		return f.Readdir(n)
	}
	t.Cleanup(func() { laneReaddir = (*os.File).Readdir })
	err := CheckPendingRecipeLanes(l.root)
	b, ok := AsBarrierError(err)
	if !ok || b.Refusal.Detail != laneRoot+"zz-last/stray is not a recognized lane entry" {
		t.Fatalf("got %v", err)
	}
	for _, n := range limits {
		if n < 1 || n > laneChunk {
			t.Fatalf("unbounded directory read: %d", n)
		}
	}
}

func TestLaneRefusalReduction(t *testing.T) {
	req := func(slug string) LaneFinding {
		return LaneFinding{Code: CodeRecoveryRequired, Slug: slug, Detail: slug + " pending"}
	}
	conflict := LaneFinding{Code: CodeRecoveryConflict, Detail: "junk"}
	if r := LaneRefusal(nil); r != nil {
		t.Fatalf("no findings refused: %v", r)
	}
	if r := LaneRefusal([]LaneFinding{req("a")}); r == nil || r.Code != CodeRecoveryRequired || r.Detail != "a pending" || r.Exit != ExitPolicy {
		t.Fatalf("single pending lane: %+v", r)
	}
	if r := LaneRefusal([]LaneFinding{req("a"), conflict}); r == nil || r.Code != CodeRecoveryConflict || r.Detail != "junk" {
		t.Fatalf("conflict must outrank required: %+v", r)
	}
	if r := LaneRefusal([]LaneFinding{req("c"), req("a"), req("b")}); r == nil || r.Code != CodeRecoveryConflict || !strings.Contains(r.Detail, "(a, b, c)") {
		t.Fatalf("multiple lanes must conflict: %+v", r)
	}
	other := LaneFinding{Code: CodeRecoveryConflict, Detail: "alpha"}
	for _, order := range [][]LaneFinding{{conflict, other, req("a")}, {req("a"), other, conflict}} {
		if r := LaneRefusal(order); r == nil || r.Detail != "alpha" {
			t.Fatalf("the least conflict must win in any order: %+v", r)
		}
	}
	var many []LaneFinding
	for i := 20; i >= 1; i-- {
		many = append(many, req(fmt.Sprintf("s%02d", i)))
	}
	if r := LaneRefusal(many); r == nil || !strings.HasSuffix(r.Detail, "(s01, s02, s03, s04, s05, s06, s07, s08, and 12 more)") {
		t.Fatalf("pending list must be bounded: %+v", r)
	}
}

// The bounded collector keeps the k least items in ascending order and
// never holds more than k.
func TestLaneSmallest(t *testing.T) {
	for _, n := range []int{0, 1, 7, 8, 9, 1000} {
		s := smallest[int]{k: 8, less: func(a, b int) bool { return a < b }}
		var all []int
		for i := 0; i < n; i++ {
			v := (i*7919 + 13) % 1009
			all = append(all, v)
			s.offer(v)
			if len(s.h) > s.k {
				t.Fatalf("n=%d: holds %d items", n, len(s.h))
			}
		}
		sort.Ints(all)
		if len(all) > 8 {
			all = all[:8]
		}
		if got := s.sorted(); !reflect.DeepEqual(got, all) && !(len(got) == 0 && len(all) == 0) {
			t.Fatalf("n=%d: kept %v, want %v", n, got, all)
		}
		if s.over != (n > 8) {
			t.Fatalf("n=%d: over=%v", n, s.over)
		}
	}
}

// fakeLaneReader is a bound view for ClassifyRecipeLanes.
type fakeLaneReader struct {
	dirs  map[string][]string
	shape map[string]bool
	kinds map[string]fs.FileMode
	errs  map[string]error
	calls []string
}

func (f *fakeLaneReader) ReadDir(rel string) ([]string, bool, error) {
	f.calls = append(f.calls, "dir "+rel)
	if err := f.errs[rel]; err != nil {
		return nil, false, err
	}
	if f.shape[rel] {
		return nil, false, ErrLaneShape
	}
	names, ok := f.dirs[rel]
	return names, ok, nil
}

func (f *fakeLaneReader) Kind(rel string) (fs.FileMode, error) {
	f.calls = append(f.calls, "kind "+rel)
	if err := f.errs["kind "+rel]; err != nil {
		return 0, err
	}
	return f.kinds[rel], nil
}

func TestClassifyRecipeLanesReader(t *testing.T) {
	lane := laneRoot + "demo"
	boom := errors.New("boom")
	view := func() *fakeLaneReader {
		return &fakeLaneReader{
			dirs: map[string][]string{
				RecipeLaneRoot:       {"demo"},
				lane:                 {"recipe-txn"},
				lane + "/recipe-txn": {"journal.json"},
			},
			shape: map[string]bool{}, kinds: map[string]fs.FileMode{}, errs: map[string]error{},
		}
	}
	r := view()
	if ref, err := ClassifyRecipeLanes(r); err != nil || ref == nil || ref.Code != CodeRecoveryRequired {
		t.Fatalf("regular journal: %v %v", ref, err)
	}
	r = view()
	r.kinds[lane+"/recipe-txn/journal.json"] = fs.ModeNamedPipe
	if ref, err := ClassifyRecipeLanes(r); err != nil || ref == nil || ref.Code != CodeRecoveryConflict ||
		ref.Detail != lane+"/recipe-txn/journal.json is not a regular file" {
		t.Fatalf("FIFO journal: %v %v", ref, err)
	}
	r = view()
	r.dirs[lane+"/recipe-txn"] = []string{"journal.json", "x"}
	if ref, err := ClassifyRecipeLanes(r); err != nil || ref == nil || ref.Detail != lane+"/recipe-txn holds unrecognized entries" {
		t.Fatalf("two members: %v %v", ref, err)
	}
	for _, c := range r.calls {
		if strings.HasPrefix(c, "kind ") {
			t.Fatalf("Kind read for a non-journal membership: %v", r.calls)
		}
	}
	r = view()
	r.shape[lane] = true
	if ref, err := ClassifyRecipeLanes(r); err != nil || ref == nil || ref.Detail != lane+" is not a plain lane directory" {
		t.Fatalf("shape: %v %v", ref, err)
	}
	for _, at := range []string{RecipeLaneRoot, lane, lane + "/recipe-txn", "kind " + lane + "/recipe-txn/journal.json"} {
		r = view()
		r.errs[at] = boom
		if ref, err := ClassifyRecipeLanes(r); ref != nil || !errors.Is(err, boom) {
			t.Fatalf("error at %s: %v %v", at, ref, err)
		}
	}
	for _, gone := range []string{lane, lane + "/recipe-txn"} {
		r = view()
		delete(r.dirs, gone)
		ref, err := ClassifyRecipeLanes(r)
		got, ok := AsRefusal(err)
		if ref != nil || !ok || got.Code != CodeWorkspaceUnsafe || got.Exit != ExitIO || got.Detail != gone || !errors.Is(err, errLaneChanged) {
			t.Fatalf("listed %s read as absent must be I/O: %v %v", gone, ref, err)
		}
	}
	r = view()
	r.shape[lane+"/recipe-txn"] = true
	if ref, err := ClassifyRecipeLanes(r); err != nil || ref == nil || ref.Detail != lane+"/recipe-txn is not a plain lane directory" {
		t.Fatalf("recipe-txn shape: %v %v", ref, err)
	}
	// Planted names reach a detail only as DisplayPath renders them.
	for _, tc := range []struct {
		edit func(*fakeLaneReader)
		want string
	}{
		{func(f *fakeLaneReader) { f.dirs[RecipeLaneRoot] = []string{"demo", "x\ny"} },
			fmt.Sprintf("%q is not a feature lane", laneRoot+"x\ny")},
		{func(f *fakeLaneReader) { f.dirs[lane] = []string{"recipe-txn", "a\x1bb"} },
			fmt.Sprintf("%q is not a recognized lane entry", lane+"/a\x1bb")},
	} {
		r = view()
		tc.edit(r)
		if ref, err := ClassifyRecipeLanes(r); err != nil || ref == nil || ref.Detail != tc.want {
			t.Fatalf("planted name: %v %v, want %q", ref, err, tc.want)
		}
	}
}
