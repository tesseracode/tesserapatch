package workflow

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/tesseracode/tesserapatch/internal/store"
)

// a5T144Meta records B's real identity samples in one ordered log with
// the real Git argv/cwd and metadata reads. A sample counts as a bracket
// endpoint only when it is taken inside a3BindContext, so the finalizer's
// fresh Equal is recorded separately.
type a5T144Meta struct {
	rootMeta
	t   *testing.T
	rec *a5ComparatorRecorder
	b   *string
}

func (m *a5T144Meta) pathObserve(path string) a3RootObs {
	got := m.rootMeta.pathObserve(path)
	if *m.b != "" && path == *m.b {
		kind := "observe-outside"
		if a5InBindingBracket() {
			kind = "equal"
		}
		if err := a5ComparatorAppend(m.rec.path, a5ComparatorEvent{Kind: kind, Path: path}); err != nil {
			m.t.Fatal(err)
		}
	}
	return got
}

// a5T144Public drives (a)/(b) through the public D46 report: A is
// admitted by a first verify, the transition happens outside every
// bracket and before B exists, and B (with a preserved foreign
// registration in main) is refused at 6a by a second verify in the same
// run context.
func a5T144Public(arm string) a5Callback {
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
		admin := filepath.Join(main, ".git", "worktrees", "caller")
		wl := filepath.Join(main, ".git", "wl")
		if arm == "b" {
			// (b): R's gitfile names main/.git/wl/caller through a plain
			// wl directory before the run context exists.
			if err := os.Mkdir(wl, 0o755); err != nil {
				t.Fatal(err)
			}
			moved := filepath.Join(wl, "caller")
			if err := os.Rename(admin, moved); err != nil {
				t.Fatal(err)
			}
			admin = moved
			mustWriteFile(t, filepath.Join(caller, ".git"), "gitdir: "+moved+"\n")
		}
		if got := mustGit(t, caller, "rev-parse", "--path-format=absolute", "--git-common-dir"); filepath.FromSlash(got) != filepath.Join(main, ".git") {
			t.Fatalf("fixture caller does not discover main: %q", got)
		}
		foreignAdmin := filepath.Join(main, ".git", "worktrees", "foreign")
		mustGit(t, main, "worktree", "add", "--detach", "-q", filepath.Join(a5CanonicalDir(t), "foreign"), head)
		s, err := store.Open(caller)
		if err != nil {
			t.Fatal(err)
		}
		f.root, f.s = caller, s
		rec := a5ComparatorShim(t)
		ctx := a5Shared(t, f)
		if ctx.a3.rootClass != "" || ctx.a3.rootCommon != filepath.Join(main, ".git") {
			t.Fatalf("establishment %q %q", ctx.a3.rootClass, ctx.a3.rootCommon)
		}
		var bPath string
		ctx.a3.meta = &a5T144Meta{rootMeta: ctx.a3.meta, t: t, rec: rec, b: &bPath}
		r1 := a5RunReport(t, ctx, f, slug)
		a5RequireExplained(t, r1, "provider", 1, "upgrade@"+f.iLanding)
		if len(ctx.a3.allocs) != 1 || ctx.a3.latch != nil {
			t.Fatalf("A's run: allocs=%d latch=%v", len(ctx.a3.allocs), ctx.a3.latch)
		}
		a := ctx.a3.allocs[0]
		if len(a.binding) == 0 || a.lost || !a5HasTrace(a.trace, "last-equal") {
			t.Fatalf("A was not admitted: binding=%q lost=%v trace=%v", a.binding, a.lost, a.trace)
		}

		// The transition, outside every bracket and before B exists.
		other, otherAdmin := a5OtherView(t, &a5Linked{main: main, r: caller, a5Nat: &a5Nat{commit: head}})
		gitfileBefore, _ := os.ReadFile(filepath.Join(caller, ".git"))
		commondirBefore, _ := os.ReadFile(filepath.Join(admin, "commondir"))
		switch arm {
		case "a":
			if err := os.Symlink(filepath.Dir(otherAdmin), wl); err != nil {
				t.Fatal(err)
			}
			mustWriteFile(t, filepath.Join(caller, ".git"), "gitdir: "+filepath.Join(wl, "caller")+"\n")
		case "b":
			if err := os.RemoveAll(wl); err != nil {
				t.Fatal(err)
			}
			if err := os.Symlink(filepath.Dir(otherAdmin), wl); err != nil {
				t.Fatal(err)
			}
			g2, _ := os.ReadFile(filepath.Join(caller, ".git"))
			c2, _ := os.ReadFile(filepath.Join(wl, "caller", "commondir"))
			if string(g2) != string(gitfileBefore) || string(c2) != string(commondirBefore) {
				t.Fatalf("caller metadata bytes changed: %q/%q vs %q/%q", g2, c2, gitfileBefore, commondirBefore)
			}
		}
		if got := mustGit(t, caller, "rev-parse", "--path-format=absolute", "--git-common-dir"); filepath.FromSlash(got) != filepath.Join(other, ".git") {
			t.Fatalf("transition did not move the caller to other: %q", got)
		}
		if got := mustGit(t, caller, "rev-parse", "HEAD"); got != head {
			t.Fatal("fixture: caller HEAD changed")
		}

		create := verifyCreateShadowEnv
		t.Cleanup(func() { verifyCreateShadowEnv = create })
		var before a5RegistrationSnapshot
		verifyCreateShadowEnv = func(root, owner, commit string, env []string) (string, error) {
			if target, err := os.Readlink(wl); err != nil || target != filepath.Dir(otherAdmin) {
				t.Fatalf("B created before the transition: %q %v", target, err)
			}
			path, err := create(root, owner, commit, env)
			if err != nil {
				return path, err
			}
			if bPath != "" {
				t.Fatal("fixture unexpectedly allocated B twice")
			}
			// B keeps its ID; its registration is main's foreign entry.
			mustWriteFile(t, filepath.Join(path, ".git"), "gitdir: "+foreignAdmin+"\n")
			mustWriteFile(t, filepath.Join(foreignAdmin, "gitdir"), filepath.Join(path, ".git")+"\n")
			before = a5ReadRegistration(t, foreignAdmin)
			if got := mustGit(t, path, "rev-parse", "--path-format=absolute", "--git-common-dir"); filepath.FromSlash(got) != filepath.Join(main, ".git") {
				t.Fatalf("fixture B does not bind to main: %q", got)
			}
			a5BindingPreconditions(t, path)
			rec.reset(t)
			bPath = path
			return path, nil
		}
		a5Reader(t, func(p string, gitfile bool, real func() a3RawMeta) a3RawMeta {
			if bPath != "" && a5InBindingBracket() {
				if err := a5ComparatorAppend(rec.path, a5ComparatorEvent{Kind: "read", Path: p}); err != nil {
					t.Fatal(err)
				}
			}
			return real()
		})

		r2 := a5RunReport(t, ctx, f, slug)
		if len(ctx.a3.allocs) != 2 || bPath == "" {
			t.Fatalf("B's run: allocs=%d B=%q", len(ctx.a3.allocs), bPath)
		}
		b := ctx.a3.allocs[1]
		if b.path != bPath {
			t.Fatalf("B's path %q, allocated %q", b.path, bPath)
		}
		// One ordered trace of B's real operations: the opening Equal,
		// steps 5 and 6 at B (the binding query, then the foreign
		// registration), then 6a's read of the caller's gitfile, which
		// already names a non-canonical root; nothing after it in the
		// bracket and no closing Equal.
		var ops []string
		for _, e := range rec.read(t) {
			switch {
			case e.Kind == "git" && e.CWD == bPath:
				if i := a5ComparatorProbe(e); i >= 0 {
					ops = append(ops, "git"+string(rune('0'+i)))
				}
			case e.Kind == "equal" || e.Kind == "observe-outside":
				ops = append(ops, e.Kind)
			case e.Kind == "read":
				switch e.Path {
				case filepath.Join(bPath, ".git"):
					ops = append(ops, "read:B/.git")
				case filepath.Join(foreignAdmin, "commondir"):
					ops = append(ops, "read:foreign/commondir")
				case filepath.Join(foreignAdmin, "gitdir"):
					ops = append(ops, "read:foreign/gitdir")
				case filepath.Join(caller, ".git"):
					ops = append(ops, "read:R/.git")
				case filepath.Join(wl, "caller", "commondir"):
					ops = append(ops, "read:R/commondir")
				default:
					ops = append(ops, "read:"+e.Path)
				}
			}
		}
		t.Logf("B's real operations: %v", ops)
		i6a := slices.Index(ops, "read:R/.git")
		bracket := []string{"equal", "git0", "git1", "git2", "git3", "read:foreign/commondir", "read:foreign/gitdir", "read:R/.git"}
		if i6a < 0 || !slices.Equal(ops[slices.Index(ops, "equal"):i6a+1], bracket) ||
			strings.Count(strings.Join(ops, ","), "equal") != 1 || slices.ContainsFunc(ops[i6a+1:], func(o string) bool { return o != "observe-outside" }) {
			t.Fatalf("B's bracket: want Equal, steps 5/6 at B, 6a's caller read, no closing Equal; got %v", ops)
		}
		if i, j := slices.Index(b.trace, "registration"), slices.Index(b.trace, "6a"); i < 0 || j < i || a5HasTrace(b.trace, "last-equal") {
			t.Fatalf("B's bracket trace %v: want registration, then 6a, and no last-equal", b.trace)
		}
		if len(b.binding) != 0 || b.lost {
			t.Fatalf("6a stored a binding or set loss: binding=%q lost=%v", b.binding, b.lost)
		}
		l := ctx.a3.latch
		if l == nil || l.String() != "query-failed/context-cwd@root" || !strings.Contains(l.detail, "(context-cwd, noncanonical-root, root)") {
			t.Fatalf("latch %+v", l)
		}
		a5RequireRefused(t, r2, "provider", a3TokQueryFailed)
		j, h := a5Rendered(t, r2)
		want := "; historical closure (ADR-013 Amendment 5) could not explain it — query-failed: context-cwd@root: noncanonical-root"
		if !strings.HasSuffix(checkByID(t, r2, CheckRecipeReplayClean).Remediation, want) ||
			!checkByID(t, r2, CheckPostApplyPatchReplayClean).Skipped || !checkByID(t, r2, CheckWriteFilePreimageFresh).Skipped ||
			strings.Contains(j+h, "explained-by-") || strings.Contains(j+h, "closure_explanations") ||
			strings.Contains(j+h, "is withdrawn") || r2.OverlapAssessment != nil {
			t.Fatalf("wrong public D46 refusal:\n%s\n%s", j, h)
		}
		if b.outcome != "prune-completed" || !a5HasTrace(b.trace, "delegate") || b.outcomeErr != nil ||
			!slices.Contains(ops[i6a:], "observe-outside") {
			t.Fatalf("B's cleanup: %s %v %v ops=%v", b.outcome, b.outcomeErr, b.trace, ops)
		}
		a5Absent(t, bPath)
		before.unchanged(t, foreignAdmin)
	}
}

// a5T144Order is (f)'s complete constructor order: real Git argv/cwd,
// real metadata reads, the run-state completion, a Git-free inventory
// pinned by a probe feature that appears after establishment completes
// and is moved aside when the facts command starts, then the first
// allocation and its admission bracket, all in one ordered log.
type a5T144OrderMeta struct {
	rootMeta
	t   *testing.T
	rec *a5ComparatorRecorder
}

func (m *a5T144OrderMeta) pathObserve(path string) a3RootObs {
	got := m.rootMeta.pathObserve(path)
	if a5InBindingBracket() {
		if err := a5ComparatorAppend(m.rec.path, a5ComparatorEvent{Kind: "equal", Path: path}); err != nil {
			m.t.Fatal(err)
		}
	}
	return got
}

func a5T144fOrder(t *testing.T, _ a5Leaf) {
	f, slug := a5OneExplained(t)
	main := f.root
	caller := filepath.Join(a5CanonicalDir(t), "caller")
	mustGit(t, main, "worktree", "add", "--detach", "-q", caller, "HEAD")
	s, err := store.Open(caller)
	if err != nil {
		t.Fatal(err)
	}
	f.root, f.s = caller, s
	const probe = "zz-order-probe"
	f.feature(probe)
	probeDir := filepath.Join(caller, ".tpatch", "features", probe)
	held := filepath.Join(a5CanonicalDir(t), probe)
	if err := os.Rename(probeDir, held); err != nil {
		t.Fatal(err)
	}
	rec := a5ComparatorShim(t)
	facts := []string{"rev-parse", "--path-format=absolute", "--show-object-format", "--is-shallow-repository", "--git-dir"}
	moved := filepath.Join(a5CanonicalDir(t), probe+"-moved")
	t.Setenv("A5_COMPARATOR_MOVE_AT", strings.Join(facts, "\x1f")+"\n"+probeDir+"\n"+moved)
	event := func(kind, path string) {
		if err := a5ComparatorAppend(rec.path, a5ComparatorEvent{Kind: kind, Path: path}); err != nil {
			t.Fatal(err)
		}
	}
	a5Reader(t, func(p string, gitfile bool, real func() a3RawMeta) a3RawMeta {
		kind := "read"
		if a5InBindingBracket() {
			kind = "bracket-read"
		}
		event(kind, p)
		return real()
	})
	saveHook := a3RunStateHook
	t.Cleanup(func() { a3RunStateHook = saveHook })
	a3RunStateHook = func(st *a3RunState) {
		event("run-state", "")
		st.meta = &a5T144OrderMeta{rootMeta: st.meta, t: t, rec: rec}
		if err := os.Rename(held, probeDir); err != nil {
			t.Fatal(err)
		}
	}
	create := verifyCreateShadowEnv
	t.Cleanup(func() { verifyCreateShadowEnv = create })
	verifyCreateShadowEnv = func(root, owner, commit string, env []string) (string, error) {
		event("allocate", "")
		return create(root, owner, commit, env)
	}
	ctx := a5Shared(t, f)
	if ctx.inv == nil || ctx.inv.Entries[probe] == nil {
		t.Fatalf("inventory did not run between establishment and facts: %+v", ctx.inv)
	}
	a5Absent(t, probeDir)
	// Restore the probe so the run's own inventory recheck sees the
	// constructor's snapshot unchanged.
	t.Setenv("A5_COMPARATOR_MOVE_AT", "")
	if err := os.Rename(moved, probeDir); err != nil {
		t.Fatal(err)
	}
	r := a5RunReport(t, ctx, f, slug)
	a5RequireExplained(t, r, "provider", 1, "upgrade@"+f.iLanding)
	if len(ctx.a3.allocs) != 1 {
		t.Fatalf("allocations: %d", len(ctx.a3.allocs))
	}
	a := ctx.a3.allocs[0]
	admin := filepath.Join(main, ".git", "worktrees", "caller")
	name := func(e a5ComparatorEvent) string {
		switch e.Kind {
		case "git":
			cwd := "?"
			switch e.CWD {
			case caller:
				cwd = "R"
			case a.path:
				cwd = "A"
			}
			if i := a5ComparatorProbe(e); i >= 0 {
				return fmt.Sprintf("git@%s:d47-%d", cwd, i)
			}
			return "git@" + cwd + ":" + e.Argv[0]
		case "read", "bracket-read":
			switch e.Path {
			case filepath.Join(caller, ".git"):
				return e.Kind + ":R/.git"
			case filepath.Join(admin, "commondir"):
				return e.Kind + ":R/commondir"
			}
			return e.Kind + ":other"
		case "equal":
			if e.Path == a.path {
				return "equal:A"
			}
			return "equal:other"
		}
		return e.Kind
	}
	var ops []string
	for _, e := range rec.read(t) {
		ops = append(ops, name(e))
	}
	t.Logf("constructor and first allocation: %v", ops)
	// floor; root selectors/config/rewrite; establishment once, outside
	// all brackets; (inventory, pinned before) facts; HEAD; enumeration.
	want := []string{
		"git@R:--version",
		"git@R:d47-0", "git@R:d47-1", "git@R:d47-2",
		"read:R/.git", "read:R/commondir", "run-state",
		"git@R:rev-parse", "git@R:config",
		"git@R:rev-parse", "git@R:log",
	}
	if len(ops) < len(want) || !slices.Equal(ops[:len(want)], want) {
		t.Fatalf("constructor order:\n got %v\nwant prefix %v", ops, want)
	}
	rest := ops[len(want):]
	alloc := slices.Index(rest, "allocate")
	if alloc < 0 || slices.ContainsFunc(rest[:alloc], func(s string) bool { return strings.HasPrefix(s, "read") || strings.HasPrefix(s, "equal") }) {
		t.Fatalf("metadata read or identity sample before the first allocation: %v", rest)
	}
	bracket := rest[alloc+1:]
	if len(bracket) < 6 || bracket[0] != "git@R:worktree" || bracket[1] != "equal:A" ||
		!slices.Equal(bracket[2:6], []string{"git@A:d47-0", "git@A:d47-1", "git@A:d47-2", "git@A:d47-3"}) {
		t.Fatalf("first allocation/admission bracket: %v", bracket)
	}
	if n := slices.Index(ops, "read:R/.git"); n < 0 || slices.Contains(ops[n+1:], "read:R/.git") {
		t.Fatalf("establishment did not read the caller exactly once outside brackets: %v", ops)
	}
}
