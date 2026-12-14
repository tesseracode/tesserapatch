package receiptpub

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"sort"
	"strings"
	"testing"
)

// attrs is every kernel attribute the A6 zero-write guarantee covers on
// this platform. Access time is excluded by OL-D110: an atime update
// caused by a read on a mount that records atime is not a tpatch write,
// and tpatch neither restores timestamps nor opens with special flags.
type attrs struct {
	Uid, Gid        uint32
	Dev, Ino, Nlink uint64
	MTime, CTime    int64
	Birth           int64
	HasBirth        bool
}

type fullEntry struct {
	Mode    fs.FileMode
	Size    int64
	Sum     string
	Link    string
	Entries string
	attrs
}

// fullSnapshot records every path below dir, including dir itself:
// bytes, mode, size, symlink target, directory entry list, uid/gid,
// device, inode, link count, mtime, ctime and (Darwin) birth time. It
// reports false where the platform does not expose these attributes.
func fullSnapshot(t *testing.T, dir string) (map[string]fullEntry, bool) {
	t.Helper()
	out := map[string]fullEntry{}
	supported := true
	err := filepath.WalkDir(dir, func(p string, _ fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		info, err := os.Lstat(p)
		if err != nil {
			return err
		}
		a, ok := statAttrs(info)
		if !ok {
			supported = false
			return filepath.SkipAll
		}
		e := fullEntry{Mode: info.Mode(), Size: info.Size(), attrs: a}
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
		case info.IsDir():
			list, err := os.ReadDir(p)
			if err != nil {
				return err
			}
			var names []string
			for _, d := range list {
				names = append(names, d.Name())
			}
			sort.Strings(names)
			e.Entries = strings.Join(names, "\x00")
		}
		rel, err := filepath.Rel(dir, p)
		if err != nil {
			return err
		}
		out[filepath.ToSlash(rel)] = e
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return out, supported
}

func assertFullUnchanged(t *testing.T, before, after map[string]fullEntry) {
	t.Helper()
	var diffs []string
	for k, b := range before {
		a, ok := after[k]
		if !ok {
			diffs = append(diffs, "removed "+k)
			continue
		}
		bv, av := reflect.ValueOf(b), reflect.ValueOf(a)
		for _, v := range []struct{ b, a reflect.Value }{{bv, av}, {bv.FieldByName("attrs"), av.FieldByName("attrs")}} {
			for i := 0; i < v.b.NumField(); i++ {
				name := v.b.Type().Field(i).Name
				if name == "attrs" {
					continue
				}
				if !reflect.DeepEqual(v.b.Field(i).Interface(), v.a.Field(i).Interface()) {
					diffs = append(diffs, fmt.Sprintf("%s %s %v -> %v", k, name, v.b.Field(i).Interface(), v.a.Field(i).Interface()))
				}
			}
		}
	}
	for k := range after {
		if _, ok := before[k]; !ok {
			diffs = append(diffs, "added "+k)
		}
	}
	if len(diffs) > 0 {
		sort.Strings(diffs)
		t.Fatalf("tpatch wrote to the workspace: %v", diffs)
	}
}

// mustFullSnapshot skips where the platform lacks the attributes.
func mustFullSnapshot(t *testing.T, dir string) map[string]fullEntry {
	t.Helper()
	snap, ok := fullSnapshot(t, dir)
	if !ok {
		t.Skip("platform does not expose owner, inode, ctime and mtime attributes")
	}
	return snap
}

// opTrace records every seam event: syncs, boundaries, renames, links.
func opTrace() *[]string {
	tr := reviewTrace()
	renameFault = func(name string) error { *tr = append(*tr, "rename:"+name); return nil }
	linkFault = func() error { *tr = append(*tr, "link"); return nil }
	return tr
}

func onlySyncs(t *testing.T, events []string) {
	t.Helper()
	for _, e := range events {
		if !strings.HasPrefix(e, "sync:") {
			t.Errorf("sync-only cleanup crossed a mutation step: %v", events)
			return
		}
	}
}

func diagCodes(diags []Diagnostic) []DiagnosticCode {
	var out []DiagnosticCode
	for _, d := range diags {
		out = append(out, d.Code)
	}
	return out
}

// R5 (OL-D110): the identical rerun performs no write. Every path it can
// read or stat keeps its bytes, mode, uid/gid, device/inode, link count,
// size, mtime, ctime, (Darwin) birth time and directory entry list.
// Access time is excluded: kernel atime updates on mounts that record
// atime are not tpatch writes, and no timestamp is ever restored.
func TestReceiptPubNoOpWritesNothing(t *testing.T) {
	for _, lane := range []bool{false, true} {
		t.Run(map[bool]string{false: "no-lane", true: "empty-lane"}[lane], func(t *testing.T) {
			f := newFixture(t).native()
			f.mustPublish(OutcomeInstalled)
			var want []DiagnosticCode
			if lane {
				if err := os.Mkdir(f.abs(testLane), 0o700); err != nil {
					t.Fatal(err)
				}
				want = []DiagnosticCode{DiagnosticEmptyLane}
			}
			before := mustFullSnapshot(t, f.dir)
			tr := opTrace()
			res, err := Publish(f.root, f.req, func(Check) error {
				t.Error("the no-op called revalidate")
				return nil
			})
			if err != nil || res.Outcome != OutcomeNoOp {
				t.Fatalf("identical rerun: %+v, %v", res, err)
			}
			if got := diagCodes(res.Diagnostics); !slices.Equal(got, want) {
				t.Fatalf("diagnostics %+v, want %v", res.Diagnostics, want)
			}
			if len(*tr) != 0 {
				t.Fatalf("the no-op crossed sync or mutation steps: %v", *tr)
			}
			after, _ := fullSnapshot(t, f.dir)
			assertFullUnchanged(t, before, after)
		})
	}
}

// R1 (OL-D110): publication reports a journal-free tail sync failure as
// CodeCleanupIncomplete; explicit Cleanup then only fsyncs the existing
// pinned chain, and a second Cleanup is sync-only again.
func TestReceiptPubJournalFreeTail(t *testing.T) {
	f := newFixture(t).native()
	fsyncFault = failAt(syncLaneParent)
	_, err := f.publish()
	if e := wantCode(t, err, CodeCleanupIncomplete); !e.FinalInstalled {
		t.Fatalf("error %+v", e)
	}
	resetSeams()
	for run := 1; run <= 2; run++ {
		before := mustFullSnapshot(t, f.dir)
		tr := opTrace()
		res, err := Cleanup(f.root, f.req.Slot(), planRecheck(f))
		if err != nil || res.Outcome != CleanupSyncOnly || len(res.Diagnostics) != 0 {
			t.Fatalf("run %d: %+v, %v; want sync-only", run, res, err)
		}
		events := append(append([]string{}, *tr...), "ack")
		reviewOrder(t, events, syncLaneParent, "ack")
		reviewOrder(t, events, syncFinalDir, "ack")
		onlySyncs(t, *tr)
		after, _ := fullSnapshot(t, f.dir)
		assertFullUnchanged(t, before, after)
		resetSeams()
	}
	f.assertPublished()
}

// An empty, unjournaled lane beside a valid final is neither evidence
// nor pending work: sync-only Cleanup reports it and leaves it in place;
// only a transaction that pinned that lane identity may remove it.
func TestReceiptPubSyncOnlyEmptyLane(t *testing.T) {
	f := newFixture(t).native()
	f.mustPublish(OutcomeInstalled)
	if err := os.Mkdir(f.abs(testLane), 0o700); err != nil {
		t.Fatal(err)
	}
	st := f.inspect()
	if st.Kind != StatePublished || !st.LanePresent || len(st.Diagnostics) != 1 ||
		st.Diagnostics[0] != (Diagnostic{Code: DiagnosticEmptyLane, Path: testLane, Detail: st.Diagnostics[0].Detail}) {
		t.Fatalf("state %+v", st)
	}
	for run := 1; run <= 2; run++ {
		before := mustFullSnapshot(t, f.dir)
		tr := opTrace()
		res, err := Cleanup(f.root, f.req.Slot(), planRecheck(f))
		if err != nil || res.Outcome != CleanupSyncOnly || !slices.Equal(diagCodes(res.Diagnostics), []DiagnosticCode{DiagnosticEmptyLane}) {
			t.Fatalf("run %d: %+v, %v", run, res, err)
		}
		events := append(append([]string{}, *tr...), "ack")
		reviewOrder(t, events, syncJournalRemoval, "ack")
		reviewOrder(t, events, syncLaneParent, "ack")
		onlySyncs(t, *tr)
		after, _ := fullSnapshot(t, f.dir)
		assertFullUnchanged(t, before, after)
		resetSeams()
	}
	before := snapshot(t, f.dir)
	if e := wantCode(t, DiscardPrepared(f.root, f.req), CodeConflict); e.Reason != ReasonUnownedLane {
		t.Fatalf("discard %+v", e)
	}
	res, err := f.publish()
	if err != nil || res.Outcome != OutcomeNoOp || !slices.Equal(diagCodes(res.Diagnostics), []DiagnosticCode{DiagnosticEmptyLane}) {
		t.Fatalf("identical rerun beside an empty lane: %+v, %v", res, err)
	}
	assertUnchanged(t, before, snapshot(t, f.dir))
}

// A journal-free final that fails validation is refused before the
// recheck runs: nothing is synced or changed.
func TestReceiptPubSyncOnlyRefusesInvalidFinal(t *testing.T) {
	other := testRequest(t, testLane, "other")
	for _, c := range []struct {
		name   string
		setup  func(*testing.T, *fixture)
		code   Code
		reason Reason
	}{
		{"receipt-id-mismatch", func(t *testing.T, f *fixture) {
			writeFile(t, f.abs(testFinal), bytes.Replace(other.Final, []byte(other.ReceiptID), []byte(f.req.ReceiptID), 1), 0o644)
		}, CodeEnvelopeInvalid, ""},
		{"other-kind", func(t *testing.T, f *fixture) {
			data, _ := buildFinal(t, testSlug, "other-kind", "x")
			writeFile(t, f.abs(testFinal), data, 0o644)
		}, CodeEnvelopeInvalid, ""},
		{"other-feature", func(t *testing.T, f *fixture) {
			data, _ := buildFinal(t, "other-feature", testKind, "x")
			writeFile(t, f.abs(testFinal), data, 0o644)
		}, CodeEnvelopeInvalid, ""},
		{"not-canonical", func(t *testing.T, f *fixture) {
			writeFile(t, f.abs(testFinal), append(bytes.TrimSuffix(f.req.Final, []byte("\n")), ' ', '\n'), 0o644)
		}, CodeEnvelopeInvalid, ""},
		{"setuid-mode", func(t *testing.T, f *fixture) {
			writeFile(t, f.abs(testFinal), f.req.Final, 0o644)
			if err := os.Chmod(f.abs(testFinal), 0o644|fs.ModeSetuid); err != nil {
				t.Skipf("cannot set setuid: %v", err)
			}
			if info, err := os.Lstat(f.abs(testFinal)); err != nil || info.Mode()&fs.ModeSetuid == 0 {
				t.Skip("setuid bit not retained")
			}
		}, CodeConflict, ReasonFinalDiffers},
		{"aliased", func(t *testing.T, f *fixture) {
			f.mustPublish(OutcomeInstalled)
			if err := os.Link(f.abs(testFinal), f.abs(".tpatch/alias")); err != nil {
				t.Fatal(err)
			}
		}, CodeConflict, ReasonAliases},
	} {
		t.Run(c.name, func(t *testing.T) {
			f := newFixture(t).native()
			c.setup(t, f)
			before := mustFullSnapshot(t, f.dir)
			tr := opTrace()
			_, err := Cleanup(f.root, f.req.Slot(), func(State) error {
				t.Error("recheck ran for an invalid final")
				return nil
			})
			if e := wantCode(t, err, c.code); e.Reason != c.reason {
				t.Fatalf("error %+v", e)
			}
			if len(*tr) != 0 {
				t.Fatalf("refusal synced or mutated: %v", *tr)
			}
			_, err = ValidateFinal(f.root, f.req.Slot(), Expect{Mode: f.req.FinalMode})
			wantCode(t, err, c.code)
			after, _ := fullSnapshot(t, f.dir)
			assertFullUnchanged(t, before, after)
		})
	}
}

func TestReceiptPubSyncOnlyRecheckAndFailures(t *testing.T) {
	t.Run("recheck-refuses", func(t *testing.T) {
		f := newFixture(t).native()
		f.mustPublish(OutcomeInstalled)
		before := mustFullSnapshot(t, f.dir)
		tr := opTrace()
		wantCode(t, cleanupErr(f.root, f.req.Slot(), func(State) error { return errInjected }), CodeRecheckFailed)
		if len(*tr) != 0 {
			t.Fatalf("refused recheck synced: %v", *tr)
		}
		after, _ := fullSnapshot(t, f.dir)
		assertFullUnchanged(t, before, after)
	})
	t.Run("recheck-sees-identity", func(t *testing.T) {
		f := newFixture(t).native()
		f.mustPublish(OutcomeInstalled)
		var seen State
		res, err := Cleanup(f.root, f.req.Slot(), func(st State) error { seen = st; return nil })
		if err != nil || res.Outcome != CleanupSyncOnly {
			t.Fatalf("%+v, %v", res, err)
		}
		want := FinalIdentity{SHA256: sha256Hex(f.req.Final), Length: uint64(len(f.req.Final)), Mode: f.req.FinalMode, ReceiptID: f.req.ReceiptID}
		if seen.Kind != StatePublished || seen.Final == nil || *seen.Final != want {
			t.Fatalf("recheck saw %+v", seen)
		}
	})
	t.Run("recheck-drift", func(t *testing.T) {
		f := newFixture(t).native()
		f.mustPublish(OutcomeInstalled)
		var after map[string]entry
		_, err := Cleanup(f.root, f.req.Slot(), func(State) error {
			replaceFile(t, f.abs(testFinal), f.req.Final, f.req.FinalMode)
			after = snapshot(t, f.dir)
			return nil
		})
		wantCode(t, err, CodeConflict)
		assertUnchanged(t, after, snapshot(t, f.dir))
	})
	for _, label := range []string{syncJournalRemoval, syncLaneParent, syncFinalDir, syncNewDir, syncNewDirParent} {
		t.Run("fsync-"+label, func(t *testing.T) {
			f := newFixture(t).native()
			f.mustPublish(OutcomeInstalled)
			if err := os.Mkdir(f.abs(testLane), 0o700); err != nil {
				t.Fatal(err)
			}
			before := snapshot(t, f.dir)
			fsyncFault = failAt(label)
			if e := wantCode(t, cleanupErr(f.root, f.req.Slot(), planRecheck(f)), CodeCleanupIncomplete); !e.FinalInstalled {
				t.Fatalf("error %+v", e)
			}
			resetSeams()
			assertUnchanged(t, before, snapshot(t, f.dir))
			f.mustSyncOnly(DiagnosticEmptyLane)
		})
	}
	t.Run("final-absent", func(t *testing.T) {
		f := newFixture(t).native()
		tr := opTrace()
		wantCode(t, cleanupErr(f.root, f.req.Slot(), okRecheck), CodeNotApplicable)
		if err := os.MkdirAll(f.abs(testLane), 0o700); err != nil {
			t.Fatal(err)
		}
		if e := wantCode(t, cleanupErr(f.root, f.req.Slot(), okRecheck), CodeConflict); e.Reason != ReasonUnownedLane {
			t.Fatalf("error %+v", e)
		}
		if len(*tr) != 0 {
			t.Fatalf("refusal synced: %v", *tr)
		}
	})
}

// R2 (OL-D110): ValidateFinal is the consumer entry point. It is
// read-only and also accepts a proved-owned journal-backed final (A6).
func TestReceiptPubValidateFinal(t *testing.T) {
	t.Run("published", func(t *testing.T) {
		f := newFixture(t).native()
		f.mustPublish(OutcomeInstalled)
		before := mustFullSnapshot(t, f.dir)
		for _, id := range []string{f.req.ReceiptID, ""} {
			v, err := ValidateFinal(f.root, f.req.Slot(), Expect{ReceiptID: id, Mode: f.req.FinalMode})
			if err != nil {
				t.Fatal(err)
			}
			want := FinalIdentity{SHA256: sha256Hex(f.req.Final), Length: uint64(len(f.req.Final)), Mode: f.req.FinalMode, ReceiptID: f.req.ReceiptID}
			if v.ReceiptID != f.req.ReceiptID || !bytes.Equal(v.Final, f.req.Final) || v.Identity != want || len(v.Diagnostics) != 0 {
				t.Fatalf("validated %+v", v)
			}
		}
		for _, c := range []struct {
			name   string
			want   Expect
			code   Code
			reason Reason
		}{
			{"other-id", Expect{ReceiptID: testRequest(t, testLane, "other").ReceiptID, Mode: f.req.FinalMode}, CodeConflict, ReasonFinalDiffers},
			{"other-mode", Expect{Mode: 0o600}, CodeConflict, ReasonFinalDiffers},
			{"no-mode", Expect{}, CodeUsage, ""},
			{"invalid-mode", Expect{Mode: 0o644 | fs.ModeSetuid}, CodeUsage, ""},
		} {
			_, err := ValidateFinal(f.root, f.req.Slot(), c.want)
			if e := wantCode(t, err, c.code); e.Reason != c.reason {
				t.Fatalf("%s: %+v", c.name, e)
			}
		}
		_, err := ValidateFinal(f.root, Slot{Slug: "Bad Slug"}, Expect{Mode: f.req.FinalMode})
		wantCode(t, err, CodeUsage)
		after, _ := fullSnapshot(t, f.dir)
		assertFullUnchanged(t, before, after)
	})
	t.Run("empty-lane", func(t *testing.T) {
		f := newFixture(t).native()
		f.mustPublish(OutcomeInstalled)
		if err := os.Mkdir(f.abs(testLane), 0o700); err != nil {
			t.Fatal(err)
		}
		v, err := ValidateFinal(f.root, f.req.Slot(), Expect{ReceiptID: f.req.ReceiptID, Mode: f.req.FinalMode})
		if err != nil || !slices.Equal(diagCodes(v.Diagnostics), []DiagnosticCode{DiagnosticEmptyLane}) {
			t.Fatalf("%+v, %v", v, err)
		}
	})
	for _, c := range []struct {
		name  string
		setup func(*testing.T, *fixture)
		code  Code
	}{
		{"absent", func(*testing.T, *fixture) {}, CodeNotApplicable},
		{"pending", func(t *testing.T, f *fixture) { pending(t, f) }, CodePending},
		{"post-final", func(t *testing.T, f *fixture) {
			boundaryHook = failAt(boundaryLinked)
			_, err := f.publish()
			wantCode(t, err, CodeUncertainDurability)
			resetSeams()
		}, ""},
		{"foreign-entry", func(t *testing.T, f *fixture) {
			f.mustPublish(OutcomeInstalled)
			writeFile(t, f.abs(testLane+"/notes.txt"), nil, 0o600)
		}, CodeConflict},
	} {
		t.Run(c.name, func(t *testing.T) {
			f := newFixture(t).native()
			c.setup(t, f)
			before := snapshot(t, f.dir)
			_, err := ValidateFinal(f.root, f.req.Slot(), Expect{ReceiptID: f.req.ReceiptID, Mode: f.req.FinalMode})
			if c.code == "" {
				if err != nil {
					t.Fatal(err)
				}
			} else {
				wantCode(t, err, c.code)
			}
			assertUnchanged(t, before, snapshot(t, f.dir))
		})
	}
}

// mutating names the sync-only and validation paths must never call.
var mutating = []string{
	"Chmod", "Chown", "Chtimes", "Create", "CreateTemp", "Lchown", "Link", "Mkdir", "MkdirAll",
	"OpenFile", "Remove", "RemoveAll", "Rename", "Symlink", "Truncate", "Write", "WriteFile", "WriteString",
	"advance", "boundary", "cleanup", "ensure", "install", "link", "mkdirChain", "prepare", "removeDir",
	"removeLane", "removeOwned", "restorePrepared", "syncFile", "syncFinal", "syncReachability",
	"writeJournal", "writeStage",
}

// forbiddenCalls lists the denied names body calls.
func forbiddenCalls(body ast.Node, deny []string) []string {
	var out []string
	ast.Inspect(body, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		name := ""
		switch fun := call.Fun.(type) {
		case *ast.Ident:
			name = fun.Name
		case *ast.SelectorExpr:
			name = fun.Sel.Name
		}
		if slices.Contains(deny, name) {
			out = append(out, name)
		}
		return true
	})
	return out
}

// guardedFuncs maps each OL-D110 read/sync-only function to its extra
// denials: sync-only Cleanup may only fsync directories, and the
// validation entry point may not even sync.
var guardedFuncs = map[string][]string{
	"cleanupSyncOnly":   nil,
	"ValidateFinal":     {"syncDir"},
	"validatePublished": {"syncDir"},
	"selfReceiptID":     {"syncDir"},
}

func guardFile(t *testing.T, name string, src any) map[string][]string {
	t.Helper()
	file, err := parser.ParseFile(token.NewFileSet(), name, src, parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}
	out := map[string][]string{}
	for _, decl := range file.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok {
			continue
		}
		extra, ok := guardedFuncs[fn.Name.Name]
		if !ok {
			continue
		}
		out[fn.Name.Name] = forbiddenCalls(fn.Body, append(slices.Clone(mutating), extra...))
	}
	return out
}

// The OL-D110 paths are guarded statically as well as by trace and
// full-attribute snapshot.
func TestReceiptPubSyncOnlyGuard(t *testing.T) {
	got := guardFile(t, "validate.go", nil)
	for name := range guardedFuncs {
		calls, ok := got[name]
		if !ok {
			t.Errorf("validate.go lacks %s; the guard must follow it", name)
		}
		if len(calls) > 0 {
			t.Errorf("%s calls %v", name, calls)
		}
	}
}

// Guard self-test: a mutation or a sync in a guarded body is reported.
func TestReceiptPubSyncOnlyGuardDetects(t *testing.T) {
	src := `package receiptpub
func cleanupSyncOnly() { t.lane.Remove("x"); removeLane() }
func ValidateFinal() { syncDir(nil, "") }
`
	got := guardFile(t, "synthetic.go", src)
	if !slices.Equal(got["cleanupSyncOnly"], []string{"Remove", "removeLane"}) || !slices.Equal(got["ValidateFinal"], []string{"syncDir"}) {
		t.Fatalf("guard missed calls: %v", got)
	}
}
