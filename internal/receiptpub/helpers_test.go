package receiptpub

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"sort"
	"testing"

	rr "github.com/tesseracode/tesserapatch/internal/recipereceipt"
)

const (
	testSlug  = "demo-feature"
	testKind  = "binding-correction"
	testLane  = LaneRoot + "/" + testSlug + "/binding-correction"
	testLaneB = LaneRoot + "/" + testSlug + "/binding-correction-b"
	testFinal = ".tpatch/features/" + testSlug + "/artifacts/identity-receipts/" + testKind + "/current.json"
)

var errInjected = errors.New("injected failure")

// buildFinal returns a canonical A3 envelope plus LF and its ID.
func buildFinal(t testing.TB, slug, kind, note string) ([]byte, string) {
	t.Helper()
	env := rr.Obj(
		rr.M("version", rr.Uint(1)),
		rr.M("validation_version", rr.Uint(1)),
		rr.M("kind", rr.Str(kind)),
		rr.M("feature", rr.Str(slug)),
		rr.M("object_format", rr.Str("sha1")),
		rr.M("payload", rr.Obj(rr.M("note", rr.Str(note)))),
	)
	without, err := rr.Canonical(env)
	if err != nil {
		t.Fatal(err)
	}
	id := rr.ReceiptID(without)
	env.Members = append(env.Members, rr.M("receipt_id", rr.Str(id)))
	full, err := rr.Canonical(env)
	if err != nil {
		t.Fatal(err)
	}
	return append(full, '\n'), id
}

func testRequest(t testing.TB, lane, note string) Request {
	t.Helper()
	final, id := buildFinal(t, testSlug, testKind, note)
	return Request{
		Slug:          testSlug,
		Kind:          testKind,
		ReceiptID:     id,
		LaneRel:       lane,
		FinalRel:      testFinal,
		Final:         final,
		FinalMode:     0o644,
		ContextDigest: sha256Hex([]byte("context")),
		Inputs: []Input{
			{Name: "patch", SHA256: sha256Hex([]byte("patch"))},
			{Name: "base", SHA256: sha256Hex([]byte("base"))},
		},
	}
}

type fixture struct {
	t    *testing.T
	dir  string
	root *os.Root
	req  Request
}

// newFixture makes a workspace with .tpatch/features/<slug>.
func newFixture(t *testing.T) *fixture {
	t.Helper()
	t.Cleanup(resetSeams)
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, ".tpatch", "features", testSlug), 0o755); err != nil {
		t.Fatal(err)
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = root.Close() })
	return &fixture{t: t, dir: dir, root: root, req: testRequest(t, testLane, "first")}
}

// native skips unless the temp directory is on a qualified filesystem;
// on Linux and macOS CI it fails instead, so CI never silently skips
// the native publication tests.
func (f *fixture) native() *fixture {
	f.t.Helper()
	requireNative(f.t, f.root)
	return f
}

func requireNative(t *testing.T, root *os.Root) {
	t.Helper()
	if _, err := qualifyRoot("probe", root); err != nil {
		if (runtime.GOOS == "linux" || runtime.GOOS == "darwin") && (os.Getenv("CI") != "" || os.Getenv("GITHUB_ACTIONS") != "") {
			t.Fatalf("CI temp directory is not on a qualified filesystem: %v", err)
		}
		t.Skipf("temp directory is not on a qualified filesystem: %v", err)
	}
}

func (f *fixture) abs(rel string) string { return filepath.Join(f.dir, filepath.FromSlash(rel)) }

func (f *fixture) inspect() State {
	f.t.Helper()
	st, err := Inspect(f.root, f.req.Slot())
	if err != nil {
		f.t.Fatalf("Inspect: %v", err)
	}
	return st
}

func (f *fixture) publish() (Result, error) {
	return Publish(f.root, f.req, okRevalidate)
}

func (f *fixture) mustPublish(want Outcome) {
	f.t.Helper()
	res, err := f.publish()
	if err != nil {
		f.t.Fatalf("Publish: %v", err)
	}
	if res.Outcome != want {
		f.t.Fatalf("Publish outcome %q, want %q", res.Outcome, want)
	}
}

// assertPublished checks the final bytes and mode, no lane directory,
// and an identical zero-write rerun.
func (f *fixture) assertPublished() {
	f.t.Helper()
	data, err := os.ReadFile(f.abs(f.req.FinalRel))
	if err != nil {
		f.t.Fatal(err)
	}
	if string(data) != string(f.req.Final) {
		f.t.Fatal("final bytes differ from the request")
	}
	if info, err := os.Lstat(f.abs(f.req.FinalRel)); err != nil || info.Mode().Perm() != f.req.FinalMode {
		f.t.Fatalf("final mode %v, %v", info.Mode(), err)
	}
	if _, err := os.Lstat(f.abs(f.req.LaneRel)); !errors.Is(err, fs.ErrNotExist) {
		f.t.Fatalf("lane directory remains: %v", err)
	}
	if st := f.inspect(); st.Kind != StatePublished {
		f.t.Fatalf("Inspect %+v, want published", st)
	}
	before := snapshot(f.t, f.dir)
	full, fullOK := fullSnapshot(f.t, f.dir)
	called := false
	res, err := Publish(f.root, f.req, func(Check) error { called = true; return nil })
	if err != nil || res.Outcome != OutcomeNoOp || len(res.Diagnostics) != 0 {
		f.t.Fatalf("identical rerun: %+v, %v", res, err)
	}
	if called {
		f.t.Fatal("no-op called revalidate")
	}
	assertUnchanged(f.t, before, snapshot(f.t, f.dir))
	if fullOK {
		after, _ := fullSnapshot(f.t, f.dir)
		assertFullUnchanged(f.t, full, after)
	}
}

func okRevalidate(Check) error { return nil }

func okRecheck(State) error { return nil }

// cleanupErr runs Cleanup where only its error matters.
func cleanupErr(root *os.Root, slot Slot, recheck Recheck) error {
	_, err := Cleanup(root, slot, recheck)
	return err
}

// planRecheck is a caller recheck bound to f's reviewed plan: the final
// must carry the plan's receipt ID, digest and mode.
func planRecheck(f *fixture) Recheck {
	return func(st State) error {
		if st.Final == nil || st.Final.ReceiptID != f.req.ReceiptID || st.Final.SHA256 != sha256Hex(f.req.Final) || st.Final.Mode != f.req.FinalMode {
			return errInjected
		}
		return nil
	}
}

// mustSyncOnly requires a sync-only Cleanup with exactly the given
// diagnostics, and an unchanged workspace.
func (f *fixture) mustSyncOnly(diags ...DiagnosticCode) {
	f.t.Helper()
	before := snapshot(f.t, f.dir)
	res, err := Cleanup(f.root, f.req.Slot(), planRecheck(f))
	if err != nil || res.Outcome != CleanupSyncOnly {
		f.t.Fatalf("Cleanup: %+v, %v; want sync-only", res, err)
	}
	var got []DiagnosticCode
	for _, d := range res.Diagnostics {
		got = append(got, d.Code)
	}
	if !reflect.DeepEqual(got, diags) {
		f.t.Fatalf("diagnostics %+v, want %v", res.Diagnostics, diags)
	}
	assertUnchanged(f.t, before, snapshot(f.t, f.dir))
}

func resetSeams() {
	boundaryHook, linkFault, fsyncFault, renameFault, statfsFault = nil, nil, nil, nil, nil
}

func failAt(want string) func(string) error {
	return func(got string) error {
		if got == want {
			return errInjected
		}
		return nil
	}
}

type entry struct {
	Mode  fs.FileMode
	MTime int64
	Size  int64
	Sum   string
	Link  string
	Ino   uint64
	Nlink uint64
}

// snapshot records every path below dir (including dir) with mode,
// mtime, size, content digest, symlink target and inode.
func snapshot(t *testing.T, dir string) map[string]entry {
	t.Helper()
	out := map[string]entry{}
	err := filepath.WalkDir(dir, func(p string, _ fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		info, err := os.Lstat(p)
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(dir, p)
		if err != nil {
			return err
		}
		e := entry{Mode: info.Mode(), MTime: info.ModTime().UnixNano(), Size: info.Size()}
		if id, ok := idOf(info); ok {
			e.Ino, e.Nlink = id.Ino, id.Nlink
		}
		switch {
		case info.Mode()&fs.ModeSymlink != 0:
			if e.Link, err = os.Readlink(p); err != nil {
				return err
			}
		case info.Mode().IsRegular():
			data, err := os.ReadFile(p)
			if err != nil {
				return err
			}
			e.Sum = sha256Hex(data)
		}
		out[filepath.ToSlash(rel)] = e
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func assertUnchanged(t *testing.T, before, after map[string]entry) {
	t.Helper()
	if reflect.DeepEqual(before, after) {
		return
	}
	var diffs []string
	for k, b := range before {
		if a, ok := after[k]; !ok {
			diffs = append(diffs, "removed "+k)
		} else if a != b {
			diffs = append(diffs, "changed "+k)
		}
	}
	for k := range after {
		if _, ok := before[k]; !ok {
			diffs = append(diffs, "added "+k)
		}
	}
	sort.Strings(diffs)
	t.Fatalf("workspace changed: %v", diffs)
}

func wantCode(t *testing.T, err error, code Code) *Error {
	t.Helper()
	var e *Error
	if !errors.As(err, &e) {
		t.Fatalf("error %v (%T), want code %q", err, err, code)
	}
	if e.Code != code {
		t.Fatalf("code %q (%v), want %q", e.Code, err, code)
	}
	return e
}

func wantState(t *testing.T, st State, kind StateKind, reason Reason) {
	t.Helper()
	if st.Kind != kind || st.Reason != reason {
		t.Fatalf("state %q/%q (%s), want %q/%q", st.Kind, st.Reason, st.Detail, kind, reason)
	}
}

func writeFile(t *testing.T, path string, data []byte, mode fs.FileMode) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, data, mode); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(path, mode); err != nil {
		t.Fatal(err)
	}
}
