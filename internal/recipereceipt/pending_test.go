package recipereceipt

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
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

func TestPendingRecipeLaneBarrier(t *testing.T) {
	cases := []struct {
		name   string
		setup  func(*laneTree)
		code   Code
		exit   int
		detail string
	}{
		{name: "no local directory"},
		{name: "no lane root", setup: func(l *laneTree) { l.mkdir(".tpatch/local/sessions") }},
		{name: "empty lane root", setup: func(l *laneTree) { l.mkdir(RecipeLaneRoot) }},
		{name: "empty lane", setup: func(l *laneTree) { l.mkdir(laneRoot + "demo") }},
		{name: "empty recipe-txn", setup: func(l *laneTree) { l.mkdir(laneRoot + "demo/recipe-txn") }},
		{name: "pending journal", setup: func(l *laneTree) { l.write(laneRoot + "demo/recipe-txn/journal.json") },
			code: CodeRecoveryRequired, exit: ExitPolicy, detail: laneRoot + "demo/recipe-txn holds a pending recipe transaction"},
		{name: "pending journal on another slug", setup: func(l *laneTree) {
			l.mkdir(laneRoot + "demo/recipe-txn")
			l.write(laneRoot + "other/recipe-txn/journal.json")
		}, code: CodeRecoveryRequired, exit: ExitPolicy, detail: laneRoot + "other/recipe-txn holds a pending recipe transaction"},
		{name: "journal plus temporary", setup: func(l *laneTree) {
			l.write(laneRoot + "demo/recipe-txn/journal.json")
			l.write(laneRoot + "demo/recipe-txn/journal.json.tmp")
		}, code: CodeRecoveryConflict, exit: ExitPolicy, detail: laneRoot + "demo/recipe-txn holds unrecognized entries"},
		{name: "orphan temporary", setup: func(l *laneTree) { l.write(laneRoot + "demo/recipe-txn/journal.tmp") },
			code: CodeRecoveryConflict, exit: ExitPolicy, detail: laneRoot + "demo/recipe-txn holds unrecognized entries"},
		{name: "unknown lane entry", setup: func(l *laneTree) { l.write(laneRoot + "demo/notes") },
			code: CodeRecoveryConflict, exit: ExitPolicy, detail: laneRoot + "demo/notes is not a recognized lane entry"},
		{name: "non-slug lane", setup: func(l *laneTree) { l.mkdir(laneRoot + "Bad Lane") },
			code: CodeRecoveryConflict, exit: ExitPolicy, detail: laneRoot + "Bad Lane is not a feature lane"},
		{name: "reserved device lane", setup: func(l *laneTree) { l.mkdir(laneRoot + "con") },
			code: CodeRecoveryConflict, exit: ExitPolicy, detail: laneRoot + "con is not a feature lane"},
		{name: "file lane", setup: func(l *laneTree) { l.write(laneRoot + "demo") },
			code: CodeRecoveryConflict, exit: ExitPolicy, detail: laneRoot + "demo is not a plain lane directory"},
		{name: "file recipe-txn", setup: func(l *laneTree) { l.write(laneRoot + "demo/recipe-txn") },
			code: CodeRecoveryConflict, exit: ExitPolicy, detail: laneRoot + "demo/recipe-txn is not a plain lane directory"},
		{name: "two pending lanes", setup: func(l *laneTree) {
			l.write(laneRoot + "alpha/recipe-txn/journal.json")
			l.write(laneRoot + "beta/recipe-txn/journal.json")
		}, code: CodeRecoveryConflict, exit: ExitPolicy, detail: RecipeLaneRoot + " holds more than one pending recipe transaction (alpha, beta)"},
		{name: "conflict outranks required", setup: func(l *laneTree) {
			l.write(laneRoot + "alpha/recipe-txn/journal.json")
			l.write(laneRoot + "zeta/unknown")
		}, code: CodeRecoveryConflict, exit: ExitPolicy, detail: laneRoot + "zeta/unknown is not a recognized lane entry"},
		{name: "file lane root", setup: func(l *laneTree) { l.write(RecipeLaneRoot) },
			code: CodeWorkspaceUnsafe, exit: ExitPolicy, detail: RecipeLaneRoot + " is not a plain directory"},
		{name: "file local directory", setup: func(l *laneTree) { l.write(".tpatch/local") },
			code: CodeWorkspaceUnsafe, exit: ExitPolicy, detail: ".tpatch/local is not a plain directory"},
		{name: "linked lane", setup: func(l *laneTree) {
			l.mkdir("elsewhere/recipe-txn")
			l.symlink(l.path("elsewhere"), laneRoot+"demo")
		}, code: CodeRecoveryConflict, exit: ExitPolicy, detail: laneRoot + "demo is not a plain lane directory"},
		{name: "linked lane root", setup: func(l *laneTree) {
			l.mkdir("elsewhere")
			l.symlink(l.path("elsewhere"), RecipeLaneRoot)
		}, code: CodeWorkspaceUnsafe, exit: ExitPolicy, detail: RecipeLaneRoot + " is not a plain directory"},
		{name: "linked local directory", setup: func(l *laneTree) {
			l.mkdir("elsewhere")
			l.symlink(l.path("elsewhere"), ".tpatch/local")
		}, code: CodeWorkspaceUnsafe, exit: ExitPolicy, detail: ".tpatch/local is not a plain directory"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			l := newLaneTree(t)
			if tc.setup != nil {
				tc.setup(l)
			}
			before := l.image()
			err := CheckPendingRecipeLanes(l.root)
			if after := l.image(); after != before {
				t.Fatalf("probe changed the tree:\nbefore:\n%s\nafter:\n%s", before, after)
			}
			if tc.code == "" {
				if err != nil {
					t.Fatalf("want clean, got %v", err)
				}
				return
			}
			b, ok := AsBarrierError(fmt.Errorf("wrapped: %w", err))
			if !ok {
				t.Fatalf("want barrier error %s, got %T %v", tc.code, err, err)
			}
			if b.Refusal.Code != tc.code || b.Refusal.Exit != tc.exit {
				t.Fatalf("want %s exit %d, got %s exit %d (%v)", tc.code, tc.exit, b.Refusal.Code, b.Refusal.Exit, err)
			}
			if tc.detail != "" && b.Refusal.Detail != tc.detail {
				t.Fatalf("detail %q, want %q", b.Refusal.Detail, tc.detail)
			}
			if !strings.HasPrefix(err.Error(), string(tc.code)+": ") {
				t.Fatalf("message %q does not lead with %s", err, tc.code)
			}
			if code := CodeOf(err); code != tc.code {
				t.Fatalf("CodeOf = %q", code)
			}
		})
	}
}

// An actual unreadable lane path is I/O (exit 1) with its cause, never
// "absent" and never permission to run.
func TestPendingRecipeLaneBarrierUnreadable(t *testing.T) {
	if runtime.GOOS == "windows" || os.Geteuid() == 0 {
		t.Skip("needs POSIX permission enforcement")
	}
	for _, rel := range []string{RecipeLaneRoot, laneRoot + "demo", laneRoot + "demo/recipe-txn"} {
		t.Run(rel, func(t *testing.T) {
			l := newLaneTree(t)
			l.mkdir(laneRoot + "demo/recipe-txn")
			if err := os.Chmod(l.path(rel), 0); err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { _ = os.Chmod(l.path(rel), 0o755) })
			err := CheckPendingRecipeLanes(l.root)
			b, ok := AsBarrierError(err)
			if !ok || b.Refusal.Code != CodeWorkspaceUnsafe || b.Refusal.Exit != ExitIO || b.Refusal.Err == nil {
				t.Fatalf("want workspace-unsafe I/O with cause, got %T %v", err, err)
			}
			if !errors.Is(err, fs.ErrPermission) {
				t.Fatalf("cause not retained: %v", err)
			}
			if b.Refusal.Detail != rel {
				t.Fatalf("detail %q, want %q", b.Refusal.Detail, rel)
			}
		})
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
	if r := LaneRefusal([]LaneFinding{req("a"), req("b"), req("c")}); r == nil || r.Code != CodeRecoveryConflict || !strings.Contains(r.Detail, "(a, b, c)") {
		t.Fatalf("multiple lanes must conflict: %+v", r)
	}
}
