package recipereceipt

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"reflect"
	"runtime"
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
			findings, err := ClassifyRecipeLanes(portableLaneReader(l.root))
			if err != nil || len(findings) != tc.findings || !reflect.DeepEqual(in.Findings, findings) {
				t.Fatalf("findings %+v, want %d matching %+v (%v)", in.Findings, tc.findings, findings, err)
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

// Every directory listing is bounded: a lane with more entries than the
// cap is reported as truncated rather than listed whole.
func TestInspectRecipeLaneBounded(t *testing.T) {
	l := newLaneTree(t)
	l.write(laneRoot + "demo/recipe-txn/journal.json")
	for i := 1; i < LaneEntryCap; i++ {
		if err := os.WriteFile(l.path(fmt.Sprintf("%sdemo/recipe-txn/e%05d", laneRoot, i)), nil, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	var limits []int
	readLaneDir = func(f *os.File, n int) ([]os.DirEntry, error) {
		limits = append(limits, n)
		return f.ReadDir(n)
	}
	t.Cleanup(func() { readLaneDir = (*os.File).ReadDir })
	for _, extra := range []bool{false, true} {
		if extra {
			l.write(laneRoot + "demo/recipe-txn/e00000")
		}
		limits = nil
		in, r := InspectRecipeLane(l.root, "demo")
		if r != nil {
			t.Fatal(r)
		}
		if in.Truncated != extra || len(in.Entries) != 2+LaneEntryCap || in.State != LaneConflict {
			t.Fatalf("extra %v: truncated %v, %d entries, state %s", extra, in.Truncated, len(in.Entries), in.State)
		}
		if len(limits) != 2 || limits[0] != LaneEntryCap+1 || limits[1] != LaneEntryCap+1 {
			t.Fatalf("directory reads were not bounded: %v", limits)
		}
		for i := 3; i < len(in.Entries); i++ {
			if in.Entries[i-1].Path >= in.Entries[i].Path {
				t.Fatalf("names not sorted: %s before %s", in.Entries[i-1].Path, in.Entries[i].Path)
			}
		}
	}
}

// A directory replaced between its Lstat and its open is refused as I/O
// rather than listed under the original's description.
func TestInspectRecipeLaneReplacedDuringInspection(t *testing.T) {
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
		r.Detail != laneRoot+"demo" || r.Err == nil || !strings.Contains(r.Err.Error(), "changed during inspection") {
		t.Fatalf("got %+v %v", in, r)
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
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			l := newLaneTree(t)
			tc.setup(l)
			before := l.image()
			in, r := InspectRecipeLane(l.root, "demo")
			if after := l.image(); after != before {
				t.Fatal("refused inspection changed the tree")
			}
			if in != nil || r == nil || r.Code != CodeWorkspaceUnsafe || r.Exit != tc.exit || r.Detail != tc.detail {
				t.Fatalf("got %+v %v", in, r)
			}
		})
	}
}

// An actual unreadable path is I/O (exit 1) with its cause.
func TestInspectRecipeLaneUnreadable(t *testing.T) {
	if runtime.GOOS == "windows" || os.Geteuid() == 0 {
		t.Skip("needs POSIX permission enforcement")
	}
	for _, rel := range []string{RecipeLaneRoot, laneRoot + "demo", laneRoot + "demo/recipe-txn", ".tpatch/features"} {
		t.Run(rel, func(t *testing.T) {
			l := newLaneTree(t)
			l.write(laneRoot + "demo/recipe-txn/journal.json")
			l.mkdir(".tpatch/features/demo")
			if err := os.Chmod(l.path(rel), 0); err != nil {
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
	if !strings.HasSuffix(msg, "; inspect it read-only with tpatch recipe recover <slug>") {
		t.Fatalf("message %q", msg)
	}
	for _, word := range []string{"--resume", "--rollback", "resume it", "roll it back"} {
		if strings.Contains(msg, word) {
			t.Fatalf("message %q names %s", msg, word)
		}
	}
}
