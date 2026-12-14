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

// entry describes rel from a fresh Lstat, so expectations carry the
// host's real modes rather than umask-dependent literals.
func (l *laneTree) entry(rel string) LaneEntry {
	l.t.Helper()
	info, err := os.Lstat(l.path(rel))
	if err != nil {
		l.t.Fatal(err)
	}
	return laneEntry(rel, info)
}

// lstatLaneReader is a path-based LaneReader. Over a quiescent tree it
// must classify exactly as the native scan does.
type lstatLaneReader string

func (root lstatLaneReader) ReadDir(rel string) ([]string, bool, error) {
	p := filepath.Join(string(root), filepath.FromSlash(rel))
	info, err := os.Lstat(p)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return nil, false, nil
	case err != nil:
		return nil, false, err
	case !info.IsDir():
		return nil, false, ErrLaneShape
	}
	entries, err := os.ReadDir(p)
	if err != nil {
		return nil, false, err
	}
	names := make([]string, len(entries))
	for i, e := range entries {
		names[i] = e.Name()
	}
	return names, true, nil
}

func (root lstatLaneReader) Kind(rel string) (fs.FileMode, error) {
	info, err := os.Lstat(filepath.Join(string(root), filepath.FromSlash(rel)))
	if err != nil {
		return 0, err
	}
	return info.Mode().Type(), nil
}

func TestInspectRecipeLane(t *testing.T) {
	lane := laneRoot + "demo"
	txn := lane + "/recipe-txn"
	cases := []struct {
		name      string
		setup     func(*laneTree)
		state     LaneState
		entries   []string
		feature   string
		admission Code
		findings  int
	}{
		{name: "no local directory", state: LaneClean, feature: "absent"},
		{name: "feature only", setup: func(l *laneTree) { l.mkdir(".tpatch/features/demo") }, state: LaneClean, feature: "present"},
		{name: "empty lane", setup: func(l *laneTree) { l.mkdir(lane) }, state: LaneClean, entries: []string{lane}, feature: "absent"},
		{name: "empty recipe-txn", setup: func(l *laneTree) { l.mkdir(txn) }, state: LaneClean, entries: []string{lane, txn}, feature: "absent"},
		{name: "pending journal", setup: func(l *laneTree) {
			l.mkdir(".tpatch/features/demo")
			l.write(txn + "/journal.json")
		}, state: LanePending, entries: []string{lane, txn, txn + "/journal.json"}, feature: "present",
			admission: CodeRecoveryRequired, findings: 1},
		{name: "orphaned pending journal", setup: func(l *laneTree) { l.write(txn + "/journal.json") },
			state: LanePending, entries: []string{lane, txn, txn + "/journal.json"}, feature: "absent",
			admission: CodeRecoveryRequired, findings: 1},
		{name: "pending on another slug", setup: func(l *laneTree) {
			l.mkdir(".tpatch/features/demo")
			l.write(laneRoot + "other/recipe-txn/journal.json")
		}, state: LaneClean, feature: "present", admission: CodeRecoveryRequired, findings: 1},
		{name: "journal plus temporary", setup: func(l *laneTree) {
			l.write(txn + "/journal.json")
			l.write(txn + "/journal.json.tmp")
		}, state: LaneConflict, entries: []string{lane, txn, txn + "/journal.json", txn + "/journal.json.tmp"}, feature: "absent",
			admission: CodeRecoveryConflict, findings: 1},
		{name: "unknown entries are listed, not descended", setup: func(l *laneTree) {
			l.write(lane + "/notes")
			l.write(lane + "/sub/deep")
			l.write(txn + "/journal.json")
			l.write(txn + "/stage/role")
		}, state: LaneConflict,
			entries: []string{lane, lane + "/notes", txn, txn + "/journal.json", txn + "/stage", lane + "/sub"},
			feature: "absent", admission: CodeRecoveryConflict, findings: 3},
		{name: "file lane", setup: func(l *laneTree) { l.write(lane) }, state: LaneConflict, entries: []string{lane},
			feature: "absent", admission: CodeRecoveryConflict, findings: 1},
		{name: "linked lane is not followed", setup: func(l *laneTree) {
			l.write("elsewhere/recipe-txn/journal.json")
			l.symlink(l.path("elsewhere"), lane)
		}, state: LaneConflict, entries: []string{lane}, feature: "absent", admission: CodeRecoveryConflict, findings: 1},
		{name: "two pending lanes", setup: func(l *laneTree) {
			l.write(txn + "/journal.json")
			l.write(laneRoot + "beta/recipe-txn/journal.json")
		}, state: LanePending, entries: []string{lane, txn, txn + "/journal.json"}, feature: "absent",
			admission: CodeRecoveryConflict, findings: 2},
		{name: "non-canonical lane elsewhere", setup: func(l *laneTree) { l.mkdir(laneRoot + "Bad Lane") },
			state: LaneClean, feature: "absent", admission: CodeRecoveryConflict, findings: 1},
		{name: "feature file", setup: func(l *laneTree) { l.write(".tpatch/features/demo") }, state: LaneClean, feature: "not a plain directory"},
		{name: "linked feature directory", setup: func(l *laneTree) {
			l.mkdir("elsewhere")
			l.symlink(l.path("elsewhere"), ".tpatch/features/demo")
		}, state: LaneClean, feature: "not a plain directory"},
		{name: "unknown entry beside a pending journal", setup: func(l *laneTree) {
			l.write(lane + "/notes")
			l.write(txn + "/journal.json")
		}, state: LaneConflict, entries: []string{lane, lane + "/notes", txn, txn + "/journal.json"}, feature: "absent",
			admission: CodeRecoveryConflict, findings: 2},
		{name: "tree order, not path order", setup: func(l *laneTree) {
			l.write(txn + "/journal.json")
			l.write(lane + "/recipe-txn-x")
		}, state: LaneConflict, entries: []string{lane, txn, txn + "/journal.json", lane + "/recipe-txn-x"}, feature: "absent",
			admission: CodeRecoveryConflict, findings: 2},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			requireNativeLanes(t)
			l := newLaneTree(t)
			if tc.setup != nil {
				tc.setup(l)
			}
			before := l.image()
			in, r := InspectRecipeLane(l.root, "demo")
			if after := l.image(); after != before {
				t.Fatalf("inspection changed the tree:\nbefore:\n%s\nafter:\n%s", before, after)
			}
			if r != nil {
				t.Fatalf("refused: %v", r)
			}
			var want []LaneEntry
			for _, rel := range tc.entries {
				want = append(want, l.entry(rel))
			}
			if in.Slug != "demo" || in.Lane != lane || in.State != tc.state || in.Feature != tc.feature || in.Truncated {
				t.Fatalf("inspection %+v", in)
			}
			if !reflect.DeepEqual(in.Entries, want) {
				t.Fatalf("entries\n%+v\nwant\n%+v", in.Entries, want)
			}
			if len(in.Findings) != tc.findings || in.FindingTotal != tc.findings ||
				!sort.SliceIsSorted(in.Findings, func(i, j int) bool { return findingLess(in.Findings[i], in.Findings[j]) }) {
				t.Fatalf("findings %+v (total %d), want %d sorted by detail", in.Findings, in.FindingTotal, tc.findings)
			}
			if ref, err := ClassifyRecipeLanes(lstatLaneReader(l.root)); err != nil || !reflect.DeepEqual(ref, in.Admission) {
				t.Fatalf("classifier %v (%v), inspection admission %v", ref, err, in.Admission)
			}
			barrier := CheckPendingRecipeLanes(l.root)
			if tc.admission == "" {
				if in.Admission != nil || barrier != nil {
					t.Fatalf("admission %v, barrier %v", in.Admission, barrier)
				}
				return
			}
			b, ok := AsBarrierError(barrier)
			if in.Admission == nil || in.Admission.Code != tc.admission || in.Admission.Exit != ExitPolicy ||
				!ok || !reflect.DeepEqual(b.Refusal, in.Admission) {
				t.Fatalf("admission %+v, barrier %v", in.Admission, barrier)
			}
		})
	}
}

func TestInspectRecipeLaneFileKinds(t *testing.T) {
	requireNativeLanes(t)
	l := newLaneTree(t)
	l.write(laneRoot + "demo/recipe-txn/journal.json")
	l.symlink("journal.json", laneRoot+"demo/recipe-txn/link")
	in, r := InspectRecipeLane(l.root, "demo")
	if r != nil {
		t.Fatal(r)
	}
	kinds := map[string]string{}
	for _, e := range in.Entries {
		kinds[e.Path] = fmt.Sprintf("%s %d", e.Kind, e.Size)
	}
	want := map[string]string{
		laneRoot + "demo":                         "directory 0",
		laneRoot + "demo/recipe-txn":              "directory 0",
		laneRoot + "demo/recipe-txn/journal.json": "file 2",
		laneRoot + "demo/recipe-txn/link":         "symlink 0",
	}
	if !reflect.DeepEqual(kinds, want) || in.State != LaneConflict {
		t.Fatalf("kinds %v state %s", kinds, in.State)
	}
}

// Every directory read is a bounded chunk, and a lane with more entries
// than the cap reports its lexically first LaneEntryCap names, marked
// truncated, from the whole listing rather than a prefix of it.
func TestInspectRecipeLaneBounded(t *testing.T) {
	requireNativeLanes(t)
	l := newLaneTree(t)
	l.write(laneRoot + "demo/recipe-txn/journal.json")
	for i := 1; i < LaneEntryCap; i++ {
		if err := os.WriteFile(l.path(fmt.Sprintf("%sdemo/recipe-txn/e%05d", laneRoot, i)), nil, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	var limits []int
	laneReaddir = func(f *os.File, n int) ([]fs.FileInfo, error) {
		limits = append(limits, n)
		return f.Readdir(n)
	}
	t.Cleanup(func() { laneReaddir = (*os.File).Readdir })
	for _, extra := range []bool{false, true} {
		if extra {
			l.write(laneRoot + "demo/recipe-txn/e00000")
		}
		limits = nil
		in, r := InspectRecipeLane(l.root, "demo")
		if r != nil {
			t.Fatal(r)
		}
		if in.Truncated != extra || len(in.Entries) != 2+LaneEntryCap || in.State != LaneConflict || in.FindingTotal != 1 {
			t.Fatalf("extra %v: truncated %v, %d entries, state %s, %d findings", extra, in.Truncated, len(in.Entries), in.State, in.FindingTotal)
		}
		if len(limits) == 0 {
			t.Fatal("no directory reads observed")
		}
		for _, n := range limits {
			if n < 1 || n > laneChunk {
				t.Fatalf("directory read not bounded: %v", limits)
			}
		}
		for i := 3; i < len(in.Entries); i++ {
			if in.Entries[i-1].Path >= in.Entries[i].Path {
				t.Fatalf("names not sorted: %s before %s", in.Entries[i-1].Path, in.Entries[i].Path)
			}
		}
		last := in.Entries[len(in.Entries)-1].Path
		if want := laneRoot + "demo/recipe-txn/journal.json"; extra == (last == want) {
			t.Fatalf("extra %v: last entry %s", extra, last)
		}
	}
}

// A directory replaced between its listing and its open is refused as
// I/O naming that directory rather than listed under the original's
// description.
func TestInspectRecipeLaneReplacedDuringInspection(t *testing.T) {
	requireNativeLanes(t)
	l := newLaneTree(t)
	l.write(laneRoot + "demo/recipe-txn/journal.json")
	txn := l.path(laneRoot + "demo/recipe-txn")
	swapped := false
	beforeLaneOpen = func(path string) {
		if path == txn && !swapped {
			swapped = true
			if err := os.Rename(txn, l.path("moved")); err != nil {
				t.Fatal(err)
			}
			l.mkdir(laneRoot + "demo/recipe-txn")
		}
	}
	t.Cleanup(func() { beforeLaneOpen = func(string) {} })
	in, r := InspectRecipeLane(l.root, "demo")
	if !swapped || in != nil || r == nil || r.Code != CodeWorkspaceUnsafe || r.Exit != ExitIO ||
		r.Detail != laneRoot+"demo/recipe-txn" || !errors.Is(r, errLaneChanged) {
		t.Fatalf("got %+v %v", in, r)
	}
}

// Inspection reports only what two complete reads agree on: a lane that
// changes between them is I/O naming the lane, while a change both reads
// observe is reported as found.
func TestInspectRecipeLaneObservationCoherence(t *testing.T) {
	requireNativeLanes(t)
	for _, tc := range []struct {
		name   string
		at     string // the open whose hook makes the change
		change func(l *laneTree, call int)
		state  LaneState
		detail string
	}{
		{name: "changed between reads", at: laneRoot + "demo", change: func(l *laneTree, call int) {
			if call == 2 {
				l.write(laneRoot + "demo/recipe-txn/journal.json.tmp")
			}
		}, detail: laneRoot + "demo"},
		{name: "same change seen by both reads", at: laneRoot + "demo", change: func(l *laneTree, call int) {
			l.write(laneRoot + "demo/recipe-txn/journal.json")
		}, state: LanePending},
		{name: "another lane changed between reads", at: RecipeLaneRoot, change: func(l *laneTree, call int) {
			if call == 2 {
				l.write(laneRoot + "other/recipe-txn/journal.json")
			}
		}, detail: RecipeLaneRoot},
		{name: "feature changed between reads", at: ".tpatch/features/demo", change: func(l *laneTree, call int) {
			if call == 2 {
				l.mkdir(".tpatch/features/demo")
			}
		}, detail: ".tpatch/features/demo"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			l := newLaneTree(t)
			l.write(laneRoot + "demo/recipe-txn/journal.json")
			at := l.path(tc.at)
			calls := 0
			beforeLaneOpen = func(path string) {
				if path == at {
					calls++
					tc.change(l, calls)
				}
			}
			t.Cleanup(func() { beforeLaneOpen = func(string) {} })
			in, r := InspectRecipeLane(l.root, "demo")
			if calls != 2 {
				t.Fatalf("%s opened %d times", tc.at, calls)
			}
			if tc.detail != "" {
				if in != nil || r == nil || r.Code != CodeWorkspaceUnsafe || r.Exit != ExitIO || r.Detail != tc.detail || !errors.Is(r, errLaneChanged) {
					t.Fatalf("got %+v %v", in, r)
				}
				return
			}
			if r != nil || in.State != tc.state || in.Admission == nil || in.Admission.Code != CodeRecoveryRequired {
				t.Fatalf("got %+v %v", in, r)
			}
		})
	}
}

// Findings are bounded and ordered by detail, with the total counted
// and the admission computed from every finding.
func TestInspectRecipeLaneFindingBound(t *testing.T) {
	requireNativeLanes(t)
	l := newLaneTree(t)
	extra := 5
	for i := 0; i < LaneFindingCap+extra; i++ {
		l.write(fmt.Sprintf("%sdemo/stray-%04d", laneRoot, i))
	}
	l.write(laneRoot + "aaa/recipe-txn/journal.json")
	in, r := InspectRecipeLane(l.root, "demo")
	if r != nil {
		t.Fatal(r)
	}
	if len(in.Findings) != LaneFindingCap || in.FindingTotal != LaneFindingCap+extra+1 {
		t.Fatalf("%d findings of %d", len(in.Findings), in.FindingTotal)
	}
	if in.Findings[0].Detail != laneRoot+"aaa/recipe-txn holds journal.json, so a recipe transaction may be pending (not decoded)" ||
		in.Findings[LaneFindingCap-1].Detail != fmt.Sprintf("%sdemo/stray-%04d is not a recognized lane entry", laneRoot, LaneFindingCap-2) {
		t.Fatalf("first %q last %q", in.Findings[0].Detail, in.Findings[LaneFindingCap-1].Detail)
	}
	if in.Admission == nil || in.Admission.Detail != laneRoot+"demo/stray-0000 is not a recognized lane entry" {
		t.Fatalf("admission %v", in.Admission)
	}
}

// On a host without a qualified no-follow open, inspection proves the
// workspace path by Lstat and refuses any present lane root unread.
func TestInspectRecipeLaneUnsupportedHost(t *testing.T) {
	withUnsupportedLaneHost(t)
	l := newLaneTree(t)
	l.mkdir(".tpatch/features/demo")
	in, r := InspectRecipeLane(l.root, "demo")
	if r != nil || in.State != LaneClean || in.Feature != "present" || in.Entries != nil || in.Admission != nil {
		t.Fatalf("no lane root: %+v %v", in, r)
	}
	l.mkdir(".tpatch/local/sessions")
	if in, r = InspectRecipeLane(l.root, "demo"); r != nil || in.State != LaneClean {
		t.Fatalf("no lane root under local: %+v %v", in, r)
	}
	l.mkdir(RecipeLaneRoot)
	in, r = InspectRecipeLane(l.root, "demo")
	if in != nil || r == nil || r.Code != CodeWorkspaceUnsafe || r.Exit != ExitPolicy || r.Detail != unsupportedLaneRoot {
		t.Fatalf("present lane root: %+v %v", in, r)
	}
	if err := CheckPendingRecipeLanes(l.root); err == nil || !strings.Contains(err.Error(), unsupportedLaneRoot) {
		t.Fatalf("barrier: %v", err)
	}
}

// Grammar/slug precede any read; then the root shape; lane contents
// never refuse inspection.
func TestInspectRecipeLaneRefusals(t *testing.T) {
	missing := t.TempDir() + "/missing"
	for _, slug := range []string{"Demo", "", "a/b", "con", "../demo"} {
		if _, r := InspectRecipeLane(missing, slug); r == nil || r.Code != CodeSlugInvalid || r.Exit != ExitPolicy {
			t.Fatalf("slug %q: %v", slug, r)
		}
	}
	cases := []struct {
		name   string
		setup  func(*laneTree)
		exit   int
		detail string
	}{
		{name: "missing workspace", setup: func(l *laneTree) {
			if err := os.RemoveAll(l.path(".tpatch")); err != nil {
				l.t.Fatal(err)
			}
		}, exit: ExitIO, detail: ".tpatch"},
		{name: "file workspace", setup: func(l *laneTree) {
			if err := os.RemoveAll(l.path(".tpatch")); err != nil {
				l.t.Fatal(err)
			}
			l.write(".tpatch")
		}, exit: ExitPolicy, detail: ".tpatch is not a plain directory"},
		{name: "linked workspace", setup: func(l *laneTree) {
			if err := os.Rename(l.path(".tpatch"), l.path("real")); err != nil {
				l.t.Fatal(err)
			}
			l.symlink(l.path("real"), ".tpatch")
		}, exit: ExitPolicy, detail: ".tpatch is not a plain directory"},
		{name: "linked local directory", setup: func(l *laneTree) {
			l.mkdir("elsewhere")
			l.symlink(l.path("elsewhere"), ".tpatch/local")
		}, exit: ExitPolicy, detail: ".tpatch/local is not a plain directory"},
		{name: "file lane root", setup: func(l *laneTree) { l.write(RecipeLaneRoot) },
			exit: ExitPolicy, detail: RecipeLaneRoot + " is not a plain directory"},
	}
	for _, native := range []bool{true, false} {
		for _, tc := range cases {
			t.Run(fmt.Sprintf("native=%v/%s", native, tc.name), func(t *testing.T) {
				if native {
					requireNativeLanes(t)
				} else {
					withUnsupportedLaneHost(t)
				}
				l := newLaneTree(t)
				tc.setup(l)
				detail := tc.detail
				if !native && detail == RecipeLaneRoot+" is not a plain directory" {
					detail = unsupportedLaneRoot
				}
				before := l.image()
				in, r := InspectRecipeLane(l.root, "demo")
				if after := l.image(); after != before {
					t.Fatal("refused inspection changed the tree")
				}
				if in != nil || r == nil || r.Code != CodeWorkspaceUnsafe || r.Exit != tc.exit || r.Detail != detail {
					t.Fatalf("got %+v %v", in, r)
				}
			})
		}
	}
}

// An actual unreadable path is I/O (exit 1) with its cause.
func TestInspectRecipeLaneUnreadable(t *testing.T) {
	requireNativeLanes(t)
	if runtime.GOOS == "windows" || os.Geteuid() == 0 {
		t.Skip("needs POSIX permission enforcement")
	}
	for _, tc := range []struct {
		rel  string
		mode fs.FileMode
	}{
		{".tpatch", 0}, {".tpatch", 0o111}, {".tpatch/local", 0o111}, {RecipeLaneRoot, 0}, {RecipeLaneRoot, 0o111},
		{laneRoot + "demo", 0}, {laneRoot + "demo/recipe-txn", 0}, {".tpatch/features", 0}, {".tpatch/features/demo", 0o111},
	} {
		rel := tc.rel
		t.Run(fmt.Sprintf("%s %o", rel, tc.mode), func(t *testing.T) {
			l := newLaneTree(t)
			l.write(laneRoot + "demo/recipe-txn/journal.json")
			l.mkdir(".tpatch/features/demo")
			if err := os.Chmod(l.path(rel), tc.mode); err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { _ = os.Chmod(l.path(rel), 0o755) })
			in, r := InspectRecipeLane(l.root, "demo")
			if in != nil || r == nil || r.Code != CodeWorkspaceUnsafe || r.Exit != ExitIO || !errors.Is(r, fs.ErrPermission) {
				t.Fatalf("want workspace-unsafe I/O with cause, got %+v %v", in, r)
			}
			want := rel
			if rel == ".tpatch/features" {
				want += "/demo"
			}
			if r.Detail != want {
				t.Fatalf("detail %q, want %q", r.Detail, want)
			}
		})
	}
}

// The barrier message points operators at the read-only inspection and
// names no writer as a fix.
func TestBarrierErrorPointsAtInspection(t *testing.T) {
	msg := (&BarrierError{Refusal: &Refusal{Code: CodeRecoveryRequired, Exit: ExitPolicy}}).Error()
	want := "recovery-required; ordinary commands refuse while a receipt lane is pending or unrecognized; inspect read-only with tpatch recipe recover <slug>, preserve every entry for its kind-specific recovery, and never remove a lane by name"
	if msg != want {
		t.Fatalf("message %q", msg)
	}
	for _, word := range []string{"--resume", "--rollback", "resume it", "roll it back", "no command cleans it up"} {
		if strings.Contains(msg, word) {
			t.Fatalf("message %q names %s", msg, word)
		}
	}
}
