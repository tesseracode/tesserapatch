package workflow

import (
	"bytes"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/tesseracode/tesserapatch/internal/gitutil"
	"github.com/tesseracode/tesserapatch/internal/store"
)

func a5InBindingBracket() bool {
	return a5InCall(".(*verifyRunContext).a3BindContext")
}

func a5InCall(suffix string) bool {
	var pcs [32]uintptr
	n := runtime.Callers(2, pcs[:])
	frames := runtime.CallersFrames(pcs[:n])
	for {
		frame, more := frames.Next()
		if strings.HasSuffix(frame.Function, suffix) {
			return true
		}
		if !more {
			return false
		}
	}
}

type a5BracketCounter struct {
	rootMeta
	samples int
}

func (m *a5BracketCounter) pathObserve(path string) a3RootObs {
	got := m.rootMeta.pathObserve(path)
	if a5InBindingBracket() {
		m.samples++
	}
	return got
}

func a5T142Linked(foreign bool) a5Callback {
	return func(t *testing.T, lf a5Leaf) {
		probe := filepath.Join(a5CanonicalDir(t), "probe")
		err := os.Symlink(a5CanonicalDir(t), probe)
		t.Logf("capability probe: directory symlink: %v", err)
		a5Capability(t, lf, err == nil, "directory symlink: "+errString(err))
		f, slug := a5OneExplained(t)
		main := f.root
		caller := filepath.Join(a5CanonicalDir(t), "caller")
		mustGit(t, main, "worktree", "add", "--detach", "-q", caller, "HEAD")
		head := mustGit(t, main, "rev-parse", "HEAD")
		l := &a5Linked{main: main, r: caller, a5Nat: &a5Nat{commit: head}}
		other, otherAdmin := a5OtherView(t, l)
		wl := filepath.Join(main, ".git", "wl")
		if err := os.Symlink(filepath.Dir(otherAdmin), wl); err != nil {
			t.Fatal(err)
		}
		mustWriteFile(t, filepath.Join(caller, ".git"), "gitdir: "+filepath.Join(wl, "caller")+"\n")
		if got := mustGit(t, caller, "rev-parse", "--path-format=absolute", "--git-common-dir"); filepath.FromSlash(got) != filepath.Join(other, ".git") {
			t.Fatalf("fixture caller does not discover other: %q", got)
		}
		mustGit(t, caller, "status", "--porcelain")
		foreignAdmin := filepath.Join(main, ".git", "worktrees", "foreign")
		if foreign {
			tmp := filepath.Join(a5CanonicalDir(t), "foreign")
			mustGit(t, main, "worktree", "add", "--detach", "-q", tmp, head)
		}
		s, err := store.Open(caller)
		if err != nil {
			t.Fatal(err)
		}
		f.root, f.s = caller, s
		ctx := a5Shared(t, f)
		m := &a5BracketCounter{rootMeta: ctx.a3.meta}
		ctx.a3.meta = m
		probes, queries := 0, 0
		admit := a3AdmitContextHook
		a3AdmitContextHook = func(dir, label string) *a3Refusal {
			if label != "root" {
				probes++
			}
			return admit(dir, label)
		}
		t.Cleanup(func() { a3AdmitContextHook = admit })
		query := a3BindingQuery
		a5QuerySeam(t, func(dir string) (string, string, gitutil.EvidenceGitResult, error) {
			queries++
			return query(dir)
		})
		create := verifyCreateShadowEnv
		t.Cleanup(func() { verifyCreateShadowEnv = create })
		var before a5RegistrationSnapshot
		var allocated string
		verifyCreateShadowEnv = func(root, owner, commit string, env []string) (string, error) {
			path, err := create(root, owner, commit, env)
			if err != nil {
				return path, err
			}
			if allocated != "" {
				t.Fatal("fixture unexpectedly allocated twice")
			}
			allocated = path
			id := defaultRootMeta().pathObserve(path)
			if id.kind != a3ObsDir || id.closeFailed {
				t.Fatalf("fixture acquisition unavailable: %+v", id)
			}
			if foreign {
				mustWriteFile(t, filepath.Join(path, ".git"), "gitdir: "+foreignAdmin+"\n")
				mustWriteFile(t, filepath.Join(foreignAdmin, "gitdir"), filepath.Join(path, ".git")+"\n")
				before = a5ReadRegistration(t, foreignAdmin)
			}
			if got := defaultRootMeta().pathObserve(path); got != id {
				t.Fatalf("fixture changed allocation identity: %+v != %+v", got, id)
			}
			a5BindingPreconditions(t, path)
			return path, nil
		}
		r := a5RunReport(t, ctx, f, slug)
		if len(ctx.a3.allocs) != 1 {
			t.Fatalf("allocation count: %d", len(ctx.a3.allocs))
		}
		a := ctx.a3.allocs[0]
		// Check the first observable divergence before report rendering:
		// m9 must actually reach the bracket, not merely trip a class pin.
		if m.samples != 0 || probes != 0 || queries != 0 || ctx.a3.latch != nil || a.lost {
			t.Fatalf("establishment-only refusal crossed bracket: samples=%d probes=%d queries=%d lost=%v latch=%v trace=%v receipt=%s",
				m.samples, probes, queries, a.lost, ctx.a3.latch, a.trace, a.outcome)
		}
		if ctx.a3.rootClass != "noncanonical-root" || len(a.binding) != 0 || a.path != allocated {
			t.Fatalf("establishment class=%q binding=%q path=%q", ctx.a3.rootClass, a.binding, a.path)
		}
		a5RequireRefused(t, r, "provider", a3TokQueryFailed)
		j, h := a5Rendered(t, r)
		const local = "; historical closure (ADR-013 Amendment 5) could not explain it — query-failed: context-cwd@shadow:client:"
		want := local + "1: noncanonical-root"
		if !strings.HasSuffix(checkByID(t, r, CheckRecipeReplayClean).Remediation, want) ||
			strings.Contains(j+h, "explained-by-") || strings.Contains(j+h, "closure_explanations") ||
			strings.Contains(j+h, "is withdrawn") || r.OverlapAssessment != nil {
			t.Fatalf("wrong public preflight refusal:\n%s\n%s", j, h)
		}
		if a.outcome != "prune-completed" || !a5HasTrace(a.trace, "delegate") || a.outcomeErr != nil {
			t.Fatalf("cleanup: %s %v %v", a.outcome, a.outcomeErr, a.trace)
		}
		a5Absent(t, allocated)
		if foreign {
			before.unchanged(t, foreignAdmin)
		} else if a5Registered(t, other, allocated) {
			t.Fatal("healthy registration survived cleanup")
		}
		if got := mustGit(t, caller, "rev-parse", "HEAD"); !bytes.Equal([]byte(got), []byte(head)) {
			t.Fatal("caller HEAD changed")
		}
		// The caller is still noncanonical. A new allocation in the same
		// run must report its own local refusal, not the first one's latch.
		verifyCreateShadowEnv = create
		later := a5RunReport(t, ctx, f, slug)
		a5RequireRefused(t, later, "provider", a3TokQueryFailed)
		if got := checkByID(t, later, CheckRecipeReplayClean).Remediation; !strings.HasSuffix(got, local+"2: noncanonical-root") {
			t.Fatalf("later V7 did not report its own refusal: %s", got)
		}
		if len(ctx.a3.allocs) != 2 || ctx.a3.latch != nil || m.samples != 0 || probes != 0 || queries != 0 {
			t.Fatalf("later admission: allocs=%d latch=%v samples=%d probes=%d queries=%d",
				len(ctx.a3.allocs), ctx.a3.latch, m.samples, probes, queries)
		}
	}
}
