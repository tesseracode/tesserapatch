package workflow

import (
	"bytes"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"slices"
	"testing"

	"github.com/tesseracode/tesserapatch/internal/gitutil"
	"github.com/tesseracode/tesserapatch/internal/store"
)

// Keep the external registration oracle independent of the binding reader
// and of the cleanup receipt, including the directory object's identity.
type a5RegistrationSnapshot struct {
	info  fs.FileInfo
	files map[string]string
}

func a5ReadRegistration(t *testing.T, dir string) a5RegistrationSnapshot {
	t.Helper()
	info, err := os.Lstat(dir)
	if err != nil || !info.IsDir() {
		t.Fatalf("registration %s: %v", dir, err)
	}
	s := a5RegistrationSnapshot{info: info, files: map[string]string{}}
	err = filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(dir, p)
		if err != nil {
			return err
		}
		if d.IsDir() {
			s.files[rel] = "dir"
			return nil
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		s.files[rel] = fmt.Sprintf("%s:%s", d.Type(), b)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func (s a5RegistrationSnapshot) unchanged(t *testing.T, dir string) {
	t.Helper()
	got := a5ReadRegistration(t, dir)
	if !os.SameFile(s.info, got.info) || !reflect.DeepEqual(s.files, got.files) {
		t.Fatalf("registration changed: before=%v after=%v", s.files, got.files)
	}
}

// These fixture queries do not call the product's parser/admission helper.
// In particular, never trim the binding stdout or ignore a query exit.
func a5BindingPreconditions(t *testing.T, path string) []byte {
	t.Helper()
	run := func(args []string) []byte {
		cmd := exec.Command("git", args...)
		cmd.Dir = path
		var stderr bytes.Buffer
		cmd.Stderr = &stderr
		b, err := cmd.Output()
		if err != nil {
			t.Fatalf("fixture git %q: %v: %s", args, err, stderr.String())
		}
		return b
	}
	config := run(a5ComparatorD47[0])
	if string(config) != "local\x00core.bare\x00" {
		t.Fatalf("fixture config is not clean: %q", config)
	}
	if b := run(a5ComparatorD47[1]); len(b) != 0 {
		t.Fatalf("fixture replace refs are not clean: %q", b)
	}
	grafts := run(a5ComparatorD47[2])
	if bytes.Count(grafts, []byte{'\n'}) != 1 || !bytes.HasSuffix(grafts, []byte{'\n'}) {
		t.Fatalf("fixture grafts path: %q", grafts)
	}
	a5Absent(t, filepath.FromSlash(string(bytes.TrimSuffix(grafts, []byte{'\n'}))))
	binding := run(a5ComparatorD47[3])
	if bytes.Count(binding, []byte{'\n'}) != 2 || !bytes.HasSuffix(binding, []byte{'\n'}) {
		t.Fatalf("fixture binding: %q", binding)
	}
	return binding
}

// Native identity returns, actual Git cwd/argv, parsed query returns and
// actual metadata reads share one recorder. No product trace-name append
// can stand in for one of these events.
type a5BracketMeta struct {
	rootMeta
	t       *testing.T
	rec     *a5ComparatorRecorder
	a       *a3Alloc
	ctx     *verifyRunContext
	binding []byte
	samples int
	active  bool
	late    func()
}

func (m *a5BracketMeta) pathObserve(path string) a3RootObs {
	got := m.rootMeta.pathObserve(path)
	if path == m.a.path {
		m.samples++
		m.active = true
		if got.kind != a3ObsDir || got.tuple != m.a.tuple || got.closeFailed {
			m.t.Fatalf("bracket endpoint is not a real Equal: %+v", got)
		}
		if !bytes.Equal(m.a.binding, m.binding) {
			m.t.Fatal("binding stored or changed before the closing Equal returned")
		}
		m.event("equal", path, fmt.Sprint(m.samples))
		if m.samples == 2 && m.late != nil {
			m.late()
			m.event("restore-after-last-sample", path, "")
		}
	} else if m.active && m.ctx.a3.latch == nil {
		if m.samples < 2 && len(m.a.trace) > 0 && m.a.trace[len(m.a.trace)-1] == "registration" {
			m.event("backlink-parent", path, fmt.Sprint(got.kind))
		} else {
			m.active = false
		}
	}
	return got
}

func (m *a5BracketMeta) openRoot(path string) (*os.Root, error) {
	if path == m.a.path {
		m.t.Fatal("binding revalidation attempted a W refill")
	}
	return m.rootMeta.openRoot(path)
}

func (m *a5BracketMeta) event(kind, path, class string) {
	m.t.Helper()
	if err := a5ComparatorAppend(m.rec.path, a5ComparatorEvent{Kind: kind, Path: path, Class: class}); err != nil {
		m.t.Fatal(err)
	}
}

func a5ObserveBracket(t *testing.T, ctx *verifyRunContext, a *a3Alloc, rec *a5ComparatorRecorder) *a5BracketMeta {
	t.Helper()
	old := ctx.a3.meta
	m := &a5BracketMeta{rootMeta: old, t: t, rec: rec, a: a, ctx: ctx, binding: slices.Clone(a.binding)}
	ctx.a3.meta = m
	t.Cleanup(func() { ctx.a3.meta = old })
	a5Reader(t, func(path string, gitfile bool, real func() a3RawMeta) a3RawMeta {
		raw := real()
		if m.active && ctx.a3.latch == nil {
			m.event("read", path, string(raw.bytes))
		}
		return raw
	})
	query := a3BindingQuery
	a5QuerySeam(t, func(dir string) (string, string, gitutil.EvidenceGitResult, error) {
		top, admin, res, err := query(dir)
		if dir == a.path {
			if err != nil || !res.Ran || res.ExitCode != 0 || res.Stdout != top+"\n"+admin+"\n" {
				t.Fatalf("real query/parse failed: %+v %v", res, err)
			}
			m.event("parsed", dir, top+"\n"+admin+"\n")
		}
		return top, admin, res, err
	})
	return m
}

func a5BracketOperations(t *testing.T, rec *a5ComparatorRecorder, a *a3Alloc, caller string) []string {
	t.Helper()
	admin := a5AdminDir(t, a)
	callerAdmin := filepath.Join(caller, ".git")
	if fi, err := os.Lstat(callerAdmin); err != nil {
		t.Fatal(err)
	} else if !fi.IsDir() {
		callerAdmin = a5AdminDir(t, &a3Alloc{path: caller})
	}
	var ops []string
	gitN := 0
	for _, e := range rec.read(t) {
		switch {
		case e.Kind == "git" && e.CWD == a.path:
			if gitN >= len(a5ComparatorD47) || !slices.Equal(e.Argv, a5ComparatorD47[gitN]) {
				t.Fatalf("unexpected binding cwd/argv: %s", a5ComparatorTraceString([]a5ComparatorEvent{e}))
			}
			ops = append(ops, fmt.Sprintf("git%d", gitN))
			gitN++
		case e.Kind == "equal" || e.Kind == "parsed" || e.Kind == "restore-after-last-sample":
			if e.Path != a.path {
				t.Fatalf("binding event used wrong path: %+v", e)
			}
			ops = append(ops, e.Kind)
		case e.Kind == "backlink-parent":
			ops = append(ops, e.Kind)
		case e.Kind == "read" && filepath.Dir(e.Path) == admin:
			ops = append(ops, "registration:"+filepath.Base(e.Path))
		case e.Kind == "read" && (e.Path == filepath.Join(caller, ".git") || e.Path == filepath.Join(callerAdmin, "commondir")):
			ops = append(ops, "caller:"+filepath.Base(e.Path))
		case e.Kind == "read":
			t.Fatalf("unexpected metadata read inside the bracket: %+v", e)
		}
	}
	if gitN != 4 {
		t.Fatalf("binding cwd %s ran %d Git commands, want all four", a.path, gitN)
	}
	t.Logf("binding operations: %v", ops)
	return ops
}

func a5T141Registration(stage, fault string) a5Callback {
	return func(t *testing.T, _ a5Leaf) {
		var n *a5Nat
		var a *a3Alloc
		var f *a5Fixture
		if stage == "publication" {
			f = a5InheritedFixture(t, false)
			ctx := a5Shared(t, f)
			child := ctx.sameRunDescendantVerify(f.s, "alpha")
			if !child.passed || child.record == nil || len(child.closure) != 1 ||
				!child.record.w1.complete || !child.record.w2.complete || !child.record.w3.complete {
				t.Fatalf("fixture: no completed cached A3 child: %+v", child)
			}
			a = child.record.alloc
			n = &a5Nat{t: t, f: f.overlapFixture, ctx: ctx}
		} else {
			n = newA5Nat(t, false)
			a = n.alloc()
		}
		admin := a5AdminDir(t, a)
		marker := "retained registration marker\n"
		mustWriteFile(t, filepath.Join(a.path, "MARKER"), marker)
		healthy := a5BindingPreconditions(t, a.path)
		if !a5Registered(t, n.f.root, a.path) {
			t.Fatal("fixture registration absent before corruption")
		}
		oldBinding := slices.Clone(a.binding)
		other := a5CanonicalDir(t)
		gitInitVerifyTest(t, other)
		field := "commondir"
		if fault == "f" {
			field = "gitdir"
		}
		path := filepath.Join(admin, field)
		original, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		mustWriteFile(t, path, filepath.Join(other, ".git")+"\n")
		if got := a5BindingPreconditions(t, a.path); !bytes.Equal(got, healthy) {
			t.Fatalf("fixture changed successful binding stdout: %q != %q", got, healthy)
		}
		before := a5ReadRegistration(t, admin)
		listBefore := mustGit(t, n.f.root, "worktree", "list", "--porcelain")
		rec := a5ComparatorShim(t)
		m := a5ObserveBracket(t, n.ctx, a, rec)
		restored := false
		if fault == "e-prime" {
			m.late = func() {
				mustWriteFile(t, path, string(original))
				restored = true
				t.Log("injected restoration after the closing native Equal sample")
			}
		}
		a.trace = nil
		rec.reset(t)
		if stage == "publication" {
			r := a5RunReport(t, n.ctx, f, "client")
			if n.ctx.a3.latch == nil {
				t.Fatalf("cached-child publication accepted registration; samples=%d restored=%v trace=%v", m.samples, restored, a.trace)
			}
			a5RequireDependentWithdrawal(t, r, n.ctx.a3.latch.detail)
			if child := n.ctx.overlapVerifyMemo["alpha"]; child.passed || child.currentClean || len(child.closure) != 0 {
				t.Fatal("foreign registration left cached disclosure consumable")
			}
		} else {
			ref := n.ctx.a3AdmitAllocation(a)
			if ref == nil || ref.token != a3TokQueryFailed {
				t.Fatalf("admission accepted registration: %+v samples=%d restored=%v trace=%v", ref, m.samples, restored, a.trace)
			}
		}
		want := []string{"equal", "git0", "git1", "git2", "git3", "parsed", "registration:commondir"}
		if fault == "f" {
			want = append(want, "registration:gitdir", "backlink-parent")
		}
		if ops := a5BracketOperations(t, rec, a, n.f.root); !slices.Equal(ops, want) {
			t.Fatalf("refusal operation order %v, want %v", ops, want)
		}
		if m.samples != 1 || restored || !a.lost || n.ctx.a3.latch == nil ||
			n.ctx.a3.latch.String() != "query-failed/context-cwd@"+a.label || !bytes.Equal(a.binding, oldBinding) {
			t.Fatalf("registration refusal: samples=%d restored=%v lost=%v latch=%v binding=%q", m.samples, restored, a.lost, n.ctx.a3.latch, a.binding)
		}
		before.unchanged(t, admin)
		n.ctx.pruneShadowAt(a)
		if a.outcome != "not-owned" {
			t.Fatalf("cleanup %q %v", a.outcome, a.outcomeErr)
		}
		a5NoDelegate(t, a)
		a5RequireMarker(t, a, marker)
		before.unchanged(t, admin)
		if got := mustGit(t, n.f.root, "worktree", "list", "--porcelain"); got != listBefore {
			t.Fatalf("flagged registration listing changed: %q != %q", got, listBefore)
		}
		mustWriteFile(t, path, string(original))
	}
}

func a5T141Admission(linked bool) a5Callback {
	return func(t *testing.T, _ a5Leaf) {
		var n *a5Nat
		if linked {
			n = newA5Linked(t, nil).a5Nat
		} else {
			n = newA5Nat(t, false)
		}
		a := n.alloc()
		healthy := a5BindingPreconditions(t, a.path)
		rec := a5ComparatorShim(t)
		m := a5ObserveBracket(t, n.ctx, a, rec)
		rec.reset(t)
		if ref := n.ctx.a3AdmitAllocation(a); ref != nil {
			t.Fatalf("healthy admission: %+v", ref)
		}
		want := []string{"equal", "git0", "git1", "git2", "git3", "parsed", "registration:commondir", "registration:gitdir"}
		if linked {
			want = append(want, "caller:.git")
		}
		want = append(want, "caller:commondir", "equal")
		if ops := a5BracketOperations(t, rec, a, n.f.root); !slices.Equal(ops, want) ||
			m.samples != 2 || !bytes.Equal(a.binding, healthy) || a.lost || n.ctx.a3.latch != nil {
			t.Fatalf("admission: ops=%v want=%v samples=%d binding=%q", ops, want, m.samples, a.binding)
		}
		t.Log("binding was absent at both endpoint returns and stored after the closing Equal")
	}
}

func a5T141Consumers(linked bool) a5Callback {
	return func(t *testing.T, _ a5Leaf) {
		f := newA5Fixture(t)
		f.feature("client")
		f.land("client", a5Client, a5Body("CLIENT"), true)
		f.feature("peer")
		f.land("peer", "src/peer.txt", a5Body("PEER"), true)
		f.upgrade()
		f.feature("alpha", "client", "peer", "provider")
		f.landFiles("alpha", true, a5Client, a5Body("ALPHA"), "src/peer.txt", a5Body("ALPHA"))
		if linked {
			caller := filepath.Join(a5CanonicalDir(t), "caller")
			mustGit(t, f.root, "worktree", "add", "--detach", "-q", caller, "HEAD")
			s, err := store.Open(caller)
			if err != nil {
				t.Fatal(err)
			}
			f.root, f.s = caller, s
		}
		ctx := a5Shared(t, f)
		child := ctx.sameRunDescendantVerify(f.s, "alpha")
		if !child.passed || child.record == nil || len(child.closure) != 1 ||
			!child.record.w1.complete || !child.record.w2.complete || !child.record.w3.complete {
			t.Fatalf("no completed cached child: %+v", child)
		}
		a := child.record.alloc
		binding := slices.Clone(a.binding)
		w1, w2, w3 := *a.w1, *a.w2, *a.w3
		rec := a5ComparatorShim(t)
		m := a5ObserveBracket(t, ctx, a, rec)
		for _, consumer := range []string{"client", "peer"} {
			rec.reset(t)
			m.samples = 0
			m.active = false
			r := a5RunReport(t, ctx, f, consumer)
			a5CleanInherited(t, r, child)
			want := []string{"equal", "git0", "git1", "git2", "git3", "parsed", "registration:commondir", "registration:gitdir"}
			if linked {
				want = append(want, "caller:.git", "caller:commondir")
			} else {
				want = append(want, "caller:commondir")
			}
			want = append(want, "equal")
			if ops := a5BracketOperations(t, rec, a, f.root); !slices.Equal(ops, want) || m.samples != 2 {
				t.Fatalf("%s's cached-child bracket: %v, want %v; endpoints=%d", consumer, ops, want, m.samples)
			}
			if !reflect.DeepEqual(ctx.overlapVerifyMemo["alpha"], child) || ctx.a3.ordinals["alpha"] != 1 ||
				!bytes.Equal(a.binding, binding) || !reflect.DeepEqual([]a3PhaseRecord{*a.w1, *a.w2, *a.w3}, []a3PhaseRecord{w1, w2, w3}) {
				t.Fatal("consumer changed or refilled cached evidence")
			}
			t.Logf("independent consumer %s revalidated the same retained %s", consumer, a.label)
		}
		if ctx.a3.ordinals["client"] != 1 || ctx.a3.ordinals["peer"] != 1 {
			t.Fatal("the consumers did not execute independently")
		}
	}
}
