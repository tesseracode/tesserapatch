package workflow

// TestA5Windows: ADR-013 Amendment 5 D56 "Native Windows evidence". One
// top-level test, driven by a5WindowsTable; the leaf manifest
// testdata/a5-windows-leaves.txt is checked against the same table by
// TestA5LeafManifestMatchesWindowsGate. The test runs natively on every
// OS; real-Git leaves use the real adapters and real worktrees.

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/tesseracode/tesserapatch/internal/gitutil"
)

// a5Leaf is one emitted leaf of TestA5Windows.
type a5Leaf struct {
	// path is the leaf name below TestA5Windows, '/'-separated.
	path string
	// optional marks a leaf optional on Windows (manifest [optional]):
	// only capability-gated real-link/alias variants and A5-T121.
	optional bool
	// requiredOn lists GOOS values where a failed capability probe of an
	// optional leaf FAILs instead of skipping (test-only policy).
	requiredOn []string
	run        *a5Bound
}

func TestA5Windows(t *testing.T) {
	root, err := a5BuildTree(a5WindowsTable())
	if err != nil {
		t.Fatal(err)
	}
	a5RunTree(t, root)
}

type a5Node struct {
	name     string
	children []*a5Node
	leaf     *a5Leaf
}

// a5BuildTree turns leaf paths into a tree so each parent subtest runs
// exactly once (no #NN duplicate suffixes).
func a5BuildTree(leaves []a5Leaf) (*a5Node, error) {
	root := &a5Node{}
	for i := range leaves {
		l := &leaves[i]
		n := root
		segs := strings.Split(l.path, "/")
		for j, seg := range segs {
			if n.leaf != nil {
				return nil, errors.New("leaf " + l.path + " is below another leaf")
			}
			var next *a5Node
			for _, c := range n.children {
				if c.name == seg {
					next = c
				}
			}
			if next == nil {
				next = &a5Node{name: seg}
				n.children = append(n.children, next)
			}
			n = next
			if j == len(segs)-1 {
				if n.leaf != nil || len(n.children) > 0 {
					return nil, errors.New("duplicate or inner leaf " + l.path)
				}
				n.leaf = l
			}
		}
	}
	return root, nil
}

func a5RunTree(t *testing.T, n *a5Node) {
	for _, c := range n.children {
		c := c
		t.Run(c.name, func(t *testing.T) {
			if c.leaf == nil {
				a5RunTree(t, c)
				return
			}
			l := *c.leaf
			if !l.optional {
				defer func() {
					if t.Skipped() {
						t.Errorf("required leaf %s skipped", l.path)
					}
				}()
			}
			l.run.execute(t, l)
		})
	}
}

// a5Capability is the only skip site of TestA5Windows: an optional leaf
// whose capability probe failed skips with the probe result, unless the
// platform policy requires it on this GOOS, where it FAILs. A required
// leaf never reaches the skip.
func a5Capability(t *testing.T, l a5Leaf, ok bool, probe string) {
	t.Helper()
	switch a5CapabilityDecision(l, ok, runtime.GOOS) {
	case "run":
		return
	case "fail":
		t.Fatalf("leaf %s requires its capability on %s: capability absent: %s", l.path, runtime.GOOS, probe)
	default:
		t.Skipf("optional on %s: capability absent: %s", runtime.GOOS, probe)
	}
}

// a5CapabilityDecision is the pure platform policy: "run" when the
// probe succeeded, "fail" for a required leaf or a GOOS listed in
// requiredOn, otherwise "skip".
func a5CapabilityDecision(l a5Leaf, ok bool, goos string) string {
	if ok {
		return "run"
	}
	if !l.optional {
		return "fail"
	}
	for _, g := range l.requiredOn {
		if g == goos {
			return "fail"
		}
	}
	return "skip"
}

// ── Native fixture ───────────────────────────────────────────────────────

// a5Nat is a canonical-root repository with a real run context.
type a5Nat struct {
	t      *testing.T
	f      *overlapFixture
	ctx    *verifyRunContext
	commit string
	slug   string
}

var a5NatPrefixes = []string{"product", "product/provider.txt"}

func newA5Nat(t *testing.T, nested bool) *a5Nat {
	t.Helper()
	return newA5NatFromFixture(t, newA5OverlapFixture(t), nested)
}

func newA5NatFromFixture(t *testing.T, f *overlapFixture, nested bool) *a5Nat {
	t.Helper()
	mustWriteFile(t, filepath.Join(f.root, filepath.FromSlash(a5Provider)), a5Body(""))
	mustGit(t, f.root, "add", "-A")
	mustGit(t, f.root, "commit", "-q", "-m", "product seed")
	ctx := newVerifyRunContext(f.s)
	if ctx.a3 == nil || ctx.a3.rootRefusal != nil || ctx.a3.rootClass != "" || ctx.a3.rootCommon == "" {
		t.Fatalf("precondition: clean A3 root establishment, got %+v", ctx.a3)
	}
	ctx.overlapNested = nested
	return &a5Nat{t: t, f: f, ctx: ctx, commit: mustGit(t, f.root, "rev-parse", "HEAD"), slug: "alpha"}
}

func (n *a5Nat) owner() string { return n.ctx.shadowOwner(n.slug) }

// alloc creates a real shadow through the gateway and records first
// acquisition immediately after it.
func (n *a5Nat) alloc() *a3Alloc {
	n.t.Helper()
	path, err := n.ctx.createShadow(n.slug, n.commit)
	if err != nil {
		n.t.Fatalf("createShadow: %v", err)
	}
	a := n.ctx.a3NewAlloc(n.slug, n.owner(), path)
	a.baseCommit = n.commit
	if !a.tupleOK || a.lost {
		n.t.Fatalf("first acquisition: tupleOK=%v lost=%v", a.tupleOK, a.lost)
	}
	return a
}

// phase runs one real W phase over the fixture's prefixes.
func (n *a5Nat) phase(a *a3Alloc, name string) *a3PhaseRecord {
	switch name {
	case "W1":
		return n.ctx.a3CaptureW1(a, a5NatPrefixes)
	case "W2":
		a.w2 = n.ctx.a3CaptureW23(a, "W2", a5NatPrefixes)
		return a.w2
	default:
		a.w3 = n.ctx.a3CaptureW23(a, "W3", a5NatPrefixes)
		return a.w3
	}
}

// phasesThrough runs W1..last and requires each to complete.
func (n *a5Nat) phasesThrough(a *a3Alloc, last string) {
	n.t.Helper()
	for _, w := range []string{"W1", "W2", "W3"} {
		ph := n.phase(a, w)
		if !ph.complete || ph.latched || ph.rootLocal {
			n.t.Fatalf("%s did not complete: %+v", w, ph)
		}
		if w == last {
			return
		}
	}
}

// markedDir pre-creates a distinct ordinary directory with a marker.
func (n *a5Nat) markedDir(a *a3Alloc) (dir, marker string) {
	n.t.Helper()
	dir = filepath.Join(filepath.Dir(a.path), "a5-marked-replacement")
	if err := os.Mkdir(dir, 0o755); err != nil {
		n.t.Fatal(err)
	}
	marker = "a5 marker bytes\n"
	if err := os.WriteFile(filepath.Join(dir, "MARKER"), []byte(marker), 0o644); err != nil {
		n.t.Fatal(err)
	}
	return dir, marker
}

// replaceA removes A (all handles are closed) and renames the marked
// directory into place.
func (n *a5Nat) replaceA(a *a3Alloc) string {
	n.t.Helper()
	dir, marker := n.markedDir(a)
	if err := os.RemoveAll(a.path); err != nil {
		n.t.Fatalf("remove A: %v", err)
	}
	if err := os.Rename(dir, a.path); err != nil {
		n.t.Fatalf("rename replacement into A: %v", err)
	}
	return marker
}

func (n *a5Nat) removeA(a *a3Alloc) {
	n.t.Helper()
	if err := os.RemoveAll(a.path); err != nil {
		n.t.Fatalf("remove A: %v", err)
	}
}

func a5RequireMarker(t *testing.T, a *a3Alloc, marker string) {
	t.Helper()
	fi, err := os.Lstat(a.path)
	if err != nil || !fi.IsDir() {
		t.Fatalf("replacement directory did not survive finalization: %v", err)
	}
	got, err := os.ReadFile(filepath.Join(a.path, "MARKER"))
	if err != nil || string(got) != marker {
		t.Fatalf("marker bytes did not survive: %q %v", got, err)
	}
}

func a5Absent(t *testing.T, path string) {
	t.Helper()
	if _, err := os.Lstat(path); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("%s still exists (err=%v)", path, err)
	}
}

// a5Registered reports whether path is a registered worktree of root.
func a5Registered(t *testing.T, root, path string) bool {
	t.Helper()
	out := mustGit(t, root, "worktree", "list", "--porcelain")
	for _, line := range strings.Split(out, "\n") {
		line = strings.TrimRight(line, "\r")
		if p, ok := strings.CutPrefix(line, "worktree "); ok && filepath.Clean(filepath.FromSlash(p)) == path {
			return true
		}
	}
	return false
}

// a5RequireLiveWorktree checks B independently: registered, its own
// top-level is B and status succeeds.
func a5RequireLiveWorktree(t *testing.T, root, b string) {
	t.Helper()
	if !a5Registered(t, root, b) {
		t.Fatalf("B %s is not registered", b)
	}
	if top := mustGit(t, b, "rev-parse", "--show-toplevel"); filepath.Clean(filepath.FromSlash(top)) != b {
		t.Fatalf("B's top-level %q != %q", top, b)
	}
	mustGit(t, b, "status", "--porcelain")
}

func a5NoDelegate(t *testing.T, a *a3Alloc) {
	t.Helper()
	for _, e := range a.trace {
		if e == "delegate" {
			t.Fatalf("the path delegate ran: trace %v", a.trace)
		}
	}
}

func a5WantLatch(t *testing.T, ctx *verifyRunContext, a *a3Alloc) {
	t.Helper()
	if ctx.a3.latch == nil {
		t.Fatalf("no D54 latch")
	}
	if got, want := ctx.a3.latch.String(), "query-failed/context-cwd@"+a.label; got != want {
		t.Fatalf("latch %q want %q", got, want)
	}
	if !a.lost {
		t.Fatalf("allocation loss flag not set")
	}
}

// a5WithDelegate swaps the path delegate for the leaf.
func a5WithDelegate(t *testing.T, fn func(root, owner, path string, env []string) error) {
	t.Helper()
	old := a3PathDelegate
	a3PathDelegate = fn
	t.Cleanup(func() { a3PathDelegate = old })
}

// a5WithoutGit makes any Git spawn during fn fail (zero-Git witness that
// works on every OS).
func a5WithoutGit(fn func()) {
	old, had := os.LookupEnv("PATH")
	os.Setenv("PATH", "")
	defer func() {
		if had {
			os.Setenv("PATH", old)
		} else {
			os.Unsetenv("PATH")
		}
	}()
	fn()
}

// ── A5-T122 / A5-T123 native leaves ──────────────────────────────────────

func a5T122(next string, replace bool) func(*testing.T, a5Leaf) {
	return func(t *testing.T, _ a5Leaf) {
		n := newA5Nat(t, false)
		a := n.alloc()
		if next == "W2" {
			n.phasesThrough(a, "W1")
		} else {
			n.phasesThrough(a, "W2")
		}
		marker := ""
		if replace {
			marker = n.replaceA(a)
		} else {
			n.removeA(a)
		}
		ph := n.phase(a, next)
		if !ph.latched || ph.complete || len(ph.obs) != 0 {
			t.Fatalf("%s after root change: %+v", next, ph)
		}
		if strings.Join(ph.trace, ",") != "path" {
			t.Fatalf("%s opened or read after the change: trace %v", next, ph.trace)
		}
		a5WantLatch(t, n.ctx, a)
		n.ctx.pruneShadowAt(a)
		if a.outcome != "not-owned" {
			t.Fatalf("receipt %q want not-owned", a.outcome)
		}
		a5NoDelegate(t, a)
		if replace {
			a5RequireMarker(t, a, marker)
		} else {
			a5Absent(t, a.path)
		}
	}
}

func a5T122Late(t *testing.T, _ a5Leaf) {
	n := newA5Nat(t, false)
	a := n.alloc()
	n.phasesThrough(a, "W3")
	marker := n.replaceA(a)
	n.ctx.pruneShadowAt(a)
	if a.outcome != "not-owned" || !a.lost {
		t.Fatalf("late replacement: receipt %q lost=%v", a.outcome, a.lost)
	}
	a5NoDelegate(t, a)
	a5RequireMarker(t, a, marker)
}

func a5T123Own(w string) func(*testing.T, a5Leaf) {
	return func(t *testing.T, _ a5Leaf) {
		n := newA5Nat(t, false)
		a := n.alloc()
		n.phasesThrough(a, w)
		n.ctx.pruneShadowAt(a)
		if a.outcome != "prune-completed" {
			t.Fatalf("receipt %q (%v) want prune-completed", a.outcome, a.outcomeErr)
		}
		a5Absent(t, a.path)
		if a5Registered(t, n.f.root, a.path) {
			t.Fatalf("A is still registered")
		}
	}
}

func a5T123SameOwner(w string) func(*testing.T, a5Leaf) {
	return func(t *testing.T, _ a5Leaf) {
		n := newA5Nat(t, false)
		a := n.alloc()
		n.phasesThrough(a, w)
		b, err := gitutil.CreateShadowEnv(n.f.root, a.owner, n.commit, n.ctx.offlineEnv())
		if err != nil {
			t.Fatalf("same-owner CreateShadowEnv after %s: %v", w, err)
		}
		if b == a.path {
			t.Fatalf("B reuses A's path")
		}
		a5RequireLiveWorktree(t, n.f.root, b)
		a5Absent(t, a.path)
		if a.finalized {
			t.Fatalf("the retained record was finalized")
		}
	}
}

// ── A5-T136 real stale finalizer ─────────────────────────────────────────

func a5T136(nested bool, arm string) func(*testing.T, a5Leaf) {
	return func(t *testing.T, _ a5Leaf) {
		n := newA5Nat(t, nested)
		a := n.alloc()
		switch arm {
		case "i-prior-prune":
			b, err := n.ctx.createShadow(n.slug, n.commit)
			if err != nil {
				t.Fatal(err)
			}
			a5Absent(t, a.path)
			a5WithoutGit(func() { n.ctx.pruneShadowAt(a) })
			if a.outcome != "absent" {
				t.Fatalf("receipt %q want absent", a.outcome)
			}
			a5NoDelegate(t, a)
			a5RequireLiveWorktree(t, n.f.root, b)
		case "ii-later-registered", "ii-m4-owner-to-newest":
			b := a5LaterWorktree(t, n, a)
			if arm == "ii-m4-owner-to-newest" {
				a5WithDelegate(t, func(root, owner, _ string, env []string) error {
					return gitutil.PruneShadowEnv(root, owner, env)
				})
			}
			n.ctx.pruneShadowAt(a)
			err := a5T136IIPost(t, n, a, b)
			if arm == "ii-m4-owner-to-newest" {
				if err == nil {
					t.Fatalf("m4 (owner-to-newest) left the (ii) postconditions green")
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
		case "iii-file":
			n.removeA(a)
			body := []byte("a5 file at A's spelling\n")
			if err := os.WriteFile(a.path, body, 0o644); err != nil {
				t.Fatal(err)
			}
			n.ctx.pruneShadowAt(a)
			if a.outcome != "not-owned" {
				t.Fatalf("receipt %q want not-owned", a.outcome)
			}
			a5NoDelegate(t, a)
			if got, err := os.ReadFile(a.path); err != nil || string(got) != string(body) {
				t.Fatalf("file at A did not survive: %q %v", got, err)
			}
		case "iv-w-seen":
			n.phasesThrough(a, "W1")
			marker := n.replaceA(a)
			if ph := n.phase(a, "W2"); !ph.latched {
				t.Fatalf("W2 did not see the replacement: %+v", ph)
			}
			n.ctx.pruneShadowAt(a)
			if a.outcome != "not-owned" {
				t.Fatalf("receipt %q want not-owned", a.outcome)
			}
			a5NoDelegate(t, a)
			a5RequireMarker(t, a, marker)
		case "iv-late":
			n.phasesThrough(a, "W3")
			marker := n.replaceA(a)
			if a.lost {
				t.Fatalf("precondition: A flagged before the late replacement")
			}
			n.ctx.pruneShadowAt(a)
			if a.outcome != "not-owned" || !a.lost {
				t.Fatalf("receipt %q lost=%v want not-owned via fresh unequal tuple", a.outcome, a.lost)
			}
			a5NoDelegate(t, a)
			a5RequireMarker(t, a, marker)
		}
	}
}

// a5LaterWorktree adds a distinct later-timestamp registered worktree B
// of the same owner, test-side.
func a5LaterWorktree(t *testing.T, n *a5Nat, a *a3Alloc) string {
	t.Helper()
	b := filepath.Join(filepath.Dir(a.path), a.owner+"-9999-12-31T23-59-59.999999Z")
	mustGit(t, n.f.root, "worktree", "add", "--detach", "-q", b, n.commit)
	return b
}

func a5T136IIPost(t *testing.T, n *a5Nat, a *a3Alloc, b string) error {
	t.Helper()
	if a.outcome != "prune-completed" {
		return errors.New("receipt " + a.outcome + " want prune-completed")
	}
	if _, err := os.Lstat(a.path); !errors.Is(err, fs.ErrNotExist) {
		return errors.New("A still exists")
	}
	if a5Registered(t, n.f.root, a.path) {
		return errors.New("A still registered")
	}
	if _, err := os.Lstat(b); err != nil {
		return errors.New("B was removed")
	}
	if !a5Registered(t, n.f.root, b) {
		return errors.New("B is not registered")
	}
	if top, err := tryGit(b, "rev-parse", "--show-toplevel"); err != nil || filepath.Clean(filepath.FromSlash(top)) != b {
		return errors.New("B's top-level is not B")
	}
	if _, err := tryGit(b, "status", "--porcelain"); err != nil {
		return errors.New("B status failed")
	}
	return nil
}

// ── A5-T140 real Git interleaving ────────────────────────────────────────

func a5T140(nested bool) func(*testing.T, a5Leaf) {
	return func(t *testing.T, _ a5Leaf) {
		n := newA5Nat(t, nested)
		a := n.alloc()
		n.phasesThrough(a, "W3")
		var b string
		calls := 0
		a5WithDelegate(t, func(root, owner, path string, env []string) error {
			calls++
			// Barrier: after A's final Equal and close, before the
			// unchanged delegate.
			var err error
			b, err = gitutil.CreateShadowEnv(root, owner, n.commit, env)
			if err != nil {
				t.Fatalf("same-owner CreateShadowEnv at the barrier: %v", err)
			}
			a5Absent(t, path)
			return gitutil.PruneShadowPathEnv(root, owner, path, env)
		})
		n.ctx.pruneShadowAt(a)
		if calls != 1 || a.outcome != "prune-completed" || a.outcomeErr != nil {
			t.Fatalf("calls=%d receipt %q err %v", calls, a.outcome, a.outcomeErr)
		}
		a5Absent(t, a.path)
		a5RequireLiveWorktree(t, n.f.root, b)
	}
}

// ── A5-T138 native identity positive ─────────────────────────────────────

// a5CountingMeta decorates the real adapter, counting observations.
type a5CountingMeta struct {
	inner          rootMeta
	path, handle   int
	opens, closes  int
	pathErrOnCall  int // 1-based pathObserve call to force Local (0: none)
	handleOverride func(a3RootObs) a3RootObs
}

func (m *a5CountingMeta) pathObserve(p string) a3RootObs {
	m.path++
	if m.pathErrOnCall != 0 && m.path == m.pathErrOnCall {
		return a3RootObs{kind: a3ObsLocal}
	}
	return m.inner.pathObserve(p)
}
func (m *a5CountingMeta) openRoot(p string) (*os.Root, error) { m.opens++; return m.inner.openRoot(p) }
func (m *a5CountingMeta) handleObserve(r *os.Root) a3RootObs {
	m.handle++
	o := m.inner.handleObserve(r)
	if m.handleOverride != nil {
		return m.handleOverride(o)
	}
	return o
}
func (m *a5CountingMeta) depLstat(r *os.Root, rel string) string { return m.inner.depLstat(r, rel) }
func (m *a5CountingMeta) closeRoot(r *os.Root) error             { m.closes++; return m.inner.closeRoot(r) }

// a5CaptureRun installs a counting real adapter and captures run states.
func a5CaptureRun(t *testing.T) (*[]*a3RunState, *[]*a5CountingMeta) {
	t.Helper()
	var states []*a3RunState
	var metas []*a5CountingMeta
	oldMeta, oldHook := a3NewRootMeta, a3RunStateHook
	a3NewRootMeta = func() rootMeta {
		m := &a5CountingMeta{inner: defaultRootMeta()}
		metas = append(metas, m)
		return m
	}
	a3RunStateHook = func(st *a3RunState) { states = append(states, st) }
	t.Cleanup(func() { a3NewRootMeta, a3RunStateHook = oldMeta, oldHook })
	return &states, &metas
}

func a5WObservations(ph *a3PhaseRecord) int {
	n := 0
	for _, e := range ph.trace {
		switch e {
		case "path", "handle", "recheck", "end":
			n++
		}
	}
	return n
}

func a5T138(t *testing.T, _ a5Leaf) {
	states, _ := a5CaptureRun(t)
	fx := newA5Fixture(t)
	fx.upgrade()
	fx.client()
	r := fx.verify("client")
	a5RequireExplained(t, r, "provider", 1, "upgrade@"+fx.iLanding)
	var a *a3Alloc
	for _, st := range *states {
		for _, x := range st.allocs {
			if strings.HasPrefix(x.label, "shadow:client:") {
				a = x
			}
		}
	}
	if a == nil || !a.tupleOK {
		t.Fatalf("no acquired allocation tuple for client")
	}
	total := 0
	for _, ph := range []*a3PhaseRecord{a.w1, a.w2, a.w3} {
		if ph == nil || !ph.complete || ph.latched || ph.rootLocal {
			t.Fatalf("W phase did not reach completion: %+v", ph)
		}
		total += a5WObservations(ph)
	}
	if total != 10 {
		t.Fatalf("W observations = %d want 10 (W1 %v W2 %v W3 %v)", total, a.w1.trace, a.w2.trace, a.w3.trace)
	}
	if a.outcome != "prune-completed" {
		t.Fatalf("cleanup receipt %q", a.outcome)
	}
}
