package workflow

import (
	"bytes"
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/tesseracode/tesserapatch/internal/gitutil"
)

func a5BindingFixture(t *testing.T, a *a3Alloc, change bool) {
	t.Helper()
	if change {
		admin := a5AdminDir(t, a)
		next := admin + "-renamed"
		if err := os.Rename(admin, next); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(a.path, ".git"), []byte("gitdir: "+filepath.ToSlash(next)+"\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	_, _, res, err := gitutil.BindingQuery(a.path)
	if err != nil || !res.Ran || res.ExitCode != 0 || bytes.Equal([]byte(res.Stdout), a.binding) == change {
		t.Fatalf("real binding query precondition changed=%v: saved=%q query=%+v err=%v", change, a.binding, res, err)
	}
}

func a5T141LastClose(change, failClose bool) func(*testing.T, a5Leaf) {
	return func(t *testing.T, _ a5Leaf) {
		n := newA5Nat(t, false)
		a := a5Admitted(t, n)
		a5BindingFixture(t, a, change)
		m := a5InstallRaw(n)
		if failClose {
			m.atPath, m.fault = 2, "equal-raw-close"
		}
		before := slices.Clone(a.binding)
		ref := n.ctx.a3BindContext(a, true)
		if m.pathN != 2 || !bytes.Equal(a.binding, before) || a.trace[len(a.trace)-1] != "last-equal" {
			t.Fatalf("endpoints=%d binding=%q trace=%v", m.pathN, a.binding, a.trace)
		}
		switch {
		case change:
			if ref == nil || ref.token != a3TokContextInvalidated || !a.lost || n.ctx.a3.latch == nil || n.ctx.a3.latch.String() != "query-failed/context-cwd@"+a.label {
				t.Fatalf("changed binding: ref=%+v lost=%v latch=%+v", ref, a.lost, n.ctx.a3.latch)
			}
		case failClose:
			if ref == nil || ref.token != a3TokQueryFailed || ref.detail != "context-cwd@"+a.label+": identity-unavailable" || a.lost || n.ctx.a3.latch != nil {
				t.Fatalf("unchanged binding and failed close must be Local: %+v", ref)
			}
		default:
			if ref != nil || a.lost || n.ctx.a3.latch != nil {
				t.Fatalf("clean bracket refused: %+v", ref)
			}
		}
		n.ctx.pruneShadowAt(a)
		if change {
			if a.outcome != "not-owned" || m.pathN != 2 || !a5Registered(t, n.f.root, a.path) {
				t.Fatalf("lost allocation was not preserved: receipt=%s reads=%d", a.outcome, m.pathN)
			}
		} else if a.outcome != "prune-completed" || m.pathN != 3 {
			t.Fatalf("independent cleanup: receipt=%s reads=%d", a.outcome, m.pathN)
		}
	}
}

func a5T141ChangedAtSixA(t *testing.T, _ a5Leaf) {
	n := newA5Nat(t, false)
	a := a5Admitted(t, n)
	a5BindingFixture(t, a, true)
	rootFile := filepath.Join(n.ctx.a3.rootCommon, "commondir")
	hits := 0
	a5Reader(t, func(p string, gitfile bool, read func() a3RawMeta) a3RawMeta {
		if p == rootFile {
			hits++
			return a3RawMeta{err: fs.ErrPermission}
		}
		return read()
	})
	m := a5InstallRaw(n)
	ref := n.ctx.a3BindContext(a, true)
	if hits != 1 || ref == nil || ref.detail != "context-cwd@root: identity-unavailable" ||
		n.ctx.a3.latch == nil || n.ctx.a3.latch.String() != "query-failed/context-cwd@root" ||
		!a.lost || m.pathN != 1 || a.trace[len(a.trace)-1] != "6a" {
		t.Fatalf("changed binding and root instability: ref=%+v latch=%+v lost=%v reads=%d/%d trace=%v",
			ref, n.ctx.a3.latch, a.lost, hits, m.pathN, a.trace)
	}
	n.ctx.pruneShadowAt(a)
	if a.outcome != "not-owned" || m.pathN != 1 || !a5Registered(t, n.f.root, a.path) {
		t.Fatalf("changed allocation was not preserved: %s", a.outcome)
	}
}

type a5PublicationRawClose struct {
	rootRawMeta
	alloc *a3Alloc
	path  string
	hits  int
}

func (m *a5PublicationRawClose) pathLstat(path string) (a3RawObject, error) {
	m.path = path
	return m.rootRawMeta.pathLstat(path)
}

func (m *a5PublicationRawClose) closeObject(o a3RawObject) error {
	err := m.rootRawMeta.closeObject(o)
	a := m.alloc
	if m.path == a.path && a.trace[len(a.trace)-1] == "6a" && m.hits == 0 {
		m.hits++
		return fs.ErrPermission
	}
	return err
}

func a5T141ChangedBindingReport(t *testing.T, _ a5Leaf) {
	f := a5InheritedFixture(t, false)
	ctx := a5Shared(t, f)
	child := ctx.sameRunDescendantVerify(f.s, "alpha")
	if !child.passed || child.record == nil || len(child.closure) != 1 || !child.record.alloc.retained {
		t.Fatal("expected one real retained A3 child")
	}
	a := child.record.alloc
	m := &a5PublicationRawClose{rootRawMeta: ctx.a3.meta.(a3RootAdapter).raw, alloc: a}
	ctx.a3.meta = a3RootAdapter{raw: m}
	orig := a3AdmitContextHook
	defer func() { a3AdmitContextHook = orig }()
	changed := false
	a3AdmitContextHook = func(dir, label string) *a3Refusal {
		ref := orig(dir, label)
		if ref == nil && label == "root" && !changed {
			changed = true
			a5BindingFixture(t, a, true)
		}
		return ref
	}
	r := a5RunReport(t, ctx, f, "client")
	j, h := a5Rendered(t, r)
	t.Logf("changed retained binding, close faults=%d\nJSON: %s\nHUMAN: %s", m.hits, j, h)
	var wire map[string]json.RawMessage
	if err := json.Unmarshal([]byte(j), &wire); err != nil {
		t.Fatal(err)
	}
	memo, ok := ctx.overlapVerifyMemo["alpha"]
	if !changed || m.hits != 1 || !a.lost || ctx.a3.latch == nil || ctx.a3.latch.String() != "query-failed/context-cwd@"+a.label ||
		!ok || memo.passed || memo.currentClean || memo.record != nil || len(memo.closure) != 0 || memo.detail != "its own same-run verify failed at "+FailedAtSnapshotUnstable {
		t.Fatalf("lost=%v latch=%+v close hits=%d cached pass=%v detail=%q\n%s", a.lost, ctx.a3.latch, m.hits, memo.passed, memo.detail, h)
	}
	want := remediationR30("historical closure revalidation probe failed (context-cwd, query-failed, "+a.label+")", "client", []string{"provider"})
	if r.ExitCode != 2 || r.FailedAt != FailedAtSnapshotUnstable || r.OverlapAssessment != nil ||
		string(wire["failed_at"]) != `"snapshot-unstable"` || wire["overlap_assessment"] != nil || wire["closure_explanations"] != nil ||
		strings.Contains(j+h, "explained-by-") || strings.Contains(j+h, "cannot rely on") || !strings.Contains(h, want) {
		t.Fatalf("expected whole R30 withdrawal, not Local eligibility\n%s\n%s", j, h)
	}
	for _, id := range []string{CheckRecipeReplayClean, CheckPostApplyPatchReplayClean, CheckWriteFilePreimageFresh} {
		c := checkByID(t, r, id)
		if c.Skipped || c.Passed || c.Remediation != want {
			t.Fatalf("%s not withdrawn: %+v", id, c)
		}
	}
	ctx.closeA3()
	if a.outcome != "not-owned" || !a5Registered(t, f.root, a.path) {
		t.Fatalf("retained changed registration was not preserved: %s", a.outcome)
	}
}
