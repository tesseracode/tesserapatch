package workflow

// Injected TestA5Windows leaves: the raw-metadata seam decorator and the
// mandatory injected rows (A5-T124, A5-T126–A5-T135, A5-T139).

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/tesseracode/tesserapatch/internal/gitutil"
)

// a5ScriptMeta decorates the real adapter: real observations, with
// per-call injected outcomes (1-based call numbers per operation).
type a5ScriptMeta struct {
	inner                         rootMeta
	pathN, openN, handleN, closeN int
	opens, closes                 int
	deps                          int
	onPath                        func(n int, real a3RootObs) a3RootObs
	onOpen                        func(n int) error
	onHandle                      func(n int, real a3RootObs) a3RootObs
	onDep                         func(rel string)
	onDepClass                    func(rel, real string) string
	onClose                       func(n int) error
}

func (m *a5ScriptMeta) pathObserve(p string) a3RootObs {
	m.pathN++
	o := m.inner.pathObserve(p)
	if m.onPath != nil {
		o = m.onPath(m.pathN, o)
	}
	return o
}

func (m *a5ScriptMeta) openRoot(p string) (*os.Root, error) {
	m.openN++
	if m.onOpen != nil {
		if err := m.onOpen(m.openN); err != nil {
			return nil, err
		}
	}
	r, err := m.inner.openRoot(p)
	if err == nil {
		m.opens++
	}
	return r, err
}

func (m *a5ScriptMeta) handleObserve(r *os.Root) a3RootObs {
	m.handleN++
	o := m.inner.handleObserve(r)
	if m.onHandle != nil {
		o = m.onHandle(m.handleN, o)
	}
	return o
}

func (m *a5ScriptMeta) depLstat(r *os.Root, rel string) string {
	m.deps++
	if m.onDep != nil {
		m.onDep(rel)
	}
	c := m.inner.depLstat(r, rel)
	if m.onDepClass != nil {
		c = m.onDepClass(rel, c)
	}
	return c
}

func (m *a5ScriptMeta) closeRoot(r *os.Root) error {
	m.closeN++
	m.closes++
	err := m.inner.closeRoot(r)
	if m.onClose != nil {
		if e := m.onClose(m.closeN); e != nil {
			return e
		}
	}
	return err
}

func (n *a5Nat) inject(m *a5ScriptMeta) *a5ScriptMeta {
	m.inner = n.ctx.a3.meta
	n.ctx.a3.meta = m
	return m
}

func a5Other(o a3RootObs) a3RootObs {
	t := o.tuple
	t.vol++
	return a3RootObs{kind: a3ObsDir, tuple: t}
}

var (
	a5NotExist  = a3RootObs{kind: a3ObsNotExist}
	a5WrongType = a3RootObs{kind: a3ObsWrongType}
	a5Local     = a3RootObs{kind: a3ObsLocal}
)

func a5HasDep(ph *a3PhaseRecord) bool {
	for _, e := range ph.trace {
		if strings.HasPrefix(e, "dep:") {
			return true
		}
	}
	return false
}

func a5HasTrace(trace []string, ev string) bool {
	for _, e := range trace {
		if e == ev {
			return true
		}
	}
	return false
}

// a5LocalOnly asserts a Local outcome: incomplete, no latch, no loss.
func a5LocalOnly(t *testing.T, n *a5Nat, a *a3Alloc, ph *a3PhaseRecord) {
	t.Helper()
	if ph.complete || ph.latched || !ph.rootLocal || len(ph.obs) != 0 {
		t.Fatalf("want Local incomplete phase, got %+v", ph)
	}
	if n.ctx.a3.latch != nil || a.lost {
		t.Fatalf("Local latched: latch=%v lost=%v", n.ctx.a3.latch, a.lost)
	}
}

func a5Latched(t *testing.T, n *a5Nat, a *a3Alloc, ph *a3PhaseRecord) {
	t.Helper()
	if ph.complete || !ph.latched || len(ph.obs) != 0 {
		t.Fatalf("want latched phase, got %+v", ph)
	}
	a5WantLatch(t, n.ctx, a)
}

func a5ClosedOnce(t *testing.T, m *a5ScriptMeta) {
	t.Helper()
	if m.closes != m.opens {
		t.Fatalf("opens %d closes %d: each successful open closes exactly once", m.opens, m.closes)
	}
}

// a5Prior runs the phases before w for real, then installs m.
func a5Prior(t *testing.T, n *a5Nat, a *a3Alloc, w string, m *a5ScriptMeta) *a5ScriptMeta {
	t.Helper()
	switch w {
	case "W2":
		n.phasesThrough(a, "W1")
	case "W3":
		n.phasesThrough(a, "W2")
	}
	return n.inject(m)
}

// ── A5-T124 phase scope and identity ─────────────────────────────────────

func a5T124(w, arm string) func(*testing.T, a5Leaf) {
	return func(t *testing.T, _ a5Leaf) {
		n := newA5Nat(t, false)
		a := n.alloc()
		m := &a5ScriptMeta{}
		switch arm {
		case "observation-error":
			m.onHandle = func(int, a3RootObs) a3RootObs { return a5Local }
		case "close-error":
			m.onClose = func(int) error { return errors.New("injected close failure") }
		case "panic":
			m.onDep = func(string) { panic("injected panic in " + w) }
		case "swap-at-open":
			m.onHandle = func(_ int, o a3RootObs) a3RootObs { return a5Other(o) }
		case "lazy-path-identity":
			m.onPath = func(k int, o a3RootObs) a3RootObs {
				if k == 1 {
					return a5Other(o)
				}
				return o
			}
		case "unsupported-control":
			m.onHandle = func(int, a3RootObs) a3RootObs { return a5Local }
		}
		a5Prior(t, n, a, w, m)
		var ph *a3PhaseRecord
		func() {
			defer func() {
				if r := recover(); r != nil && arm != "panic" {
					panic(r)
				}
			}()
			ph = n.phase(a, w)
		}()
		a5ClosedOnce(t, m)
		switch arm {
		case "observation-error", "unsupported-control":
			a5LocalOnly(t, n, a, ph)
			if a5HasDep(ph) {
				t.Fatalf("dependency read after a failed handle observation: %v", ph.trace)
			}
		case "close-error":
			a5LocalOnly(t, n, a, ph)
			if !a5HasTrace(ph.trace, "close") {
				t.Fatalf("no close in trace %v", ph.trace)
			}
		case "panic":
			if ph != nil {
				t.Fatalf("panic did not propagate")
			}
			if m.opens != 1 || m.closes != 1 {
				t.Fatalf("panic: opens %d closes %d", m.opens, m.closes)
			}
		case "swap-at-open":
			a5Latched(t, n, a, ph)
			if a5HasDep(ph) {
				t.Fatalf("dependency read before the mismatch was detected: %v", ph.trace)
			}
		case "lazy-path-identity":
			a5Latched(t, n, a, ph)
			if a5HasTrace(ph.trace, "open") {
				t.Fatalf("a known replacement was opened: %v", ph.trace)
			}
		}
	}
}

// a5T124NoHandleRetained: no handle type enters a retained record.
func a5T124NoHandleRetained(t *testing.T, _ a5Leaf) {
	bad := map[reflect.Type]bool{
		reflect.TypeOf((*os.Root)(nil)): true,
		reflect.TypeOf((*os.File)(nil)): true,
		reflect.TypeOf(uintptr(0)):      true,
	}
	var walk func(reflect.Type, string, map[reflect.Type]bool)
	walk = func(ty reflect.Type, at string, seen map[reflect.Type]bool) {
		if bad[ty] {
			t.Fatalf("retained record holds a handle at %s (%s)", at, ty)
		}
		if seen[ty] {
			return
		}
		seen[ty] = true
		switch ty.Kind() {
		case reflect.Pointer, reflect.Slice, reflect.Array, reflect.Map:
			walk(ty.Elem(), at+"[]", seen)
		case reflect.Struct:
			for i := 0; i < ty.NumField(); i++ {
				walk(ty.Field(i).Type, at+"."+ty.Field(i).Name, seen)
			}
		case reflect.Interface:
			// An error value is a frozen outcome, never a handle.
			if ty != reflect.TypeOf((*error)(nil)).Elem() {
				t.Fatalf("retained record holds an interface %s at %s", ty, at)
			}
		case reflect.Func, reflect.Chan:
			t.Fatalf("retained record holds a %s at %s", ty.Kind(), at)
		}
	}
	for _, ty := range []reflect.Type{reflect.TypeOf(a3Alloc{}), reflect.TypeOf(a3PhaseRecord{})} {
		walk(ty, ty.Name(), map[reflect.Type]bool{})
	}
}

// ── A5-T126 W1 initial-root refusal ──────────────────────────────────────

func a5T126(arm string) func(*testing.T, a5Leaf) {
	return func(t *testing.T, _ a5Leaf) {
		n := newA5Nat(t, false)
		a := n.alloc()
		m := &a5ScriptMeta{}
		switch arm {
		case "missing":
			m.onPath = func(k int, o a3RootObs) a3RootObs { return a5NotExist }
		case "non-directory", "link":
			m.onPath = func(k int, o a3RootObs) a3RootObs { return a5WrongType }
		case "differs-from-handle":
			m.onHandle = func(_ int, o a3RootObs) a3RootObs { return a5Other(o) }
		}
		n.inject(m)
		ph := n.phase(a, "W1")
		a5Latched(t, n, a, ph)
		if a5HasDep(ph) || m.deps != 0 {
			t.Fatalf("dependency read after a failed W1 root check: %v", ph.trace)
		}
		if arm != "differs-from-handle" && m.openN != 0 {
			t.Fatalf("a known link/non-directory/missing root was opened")
		}
		if a.w1OK {
			t.Fatalf("W1 retained an identity")
		}
		a5ClosedOnce(t, m)
	}
}

// a5T126Verify: the W1 loss reaches M's trigger through the D46 refusal
// path: released fail() at M plus R29 context-invalidated.
func a5T126Verify(t *testing.T, _ a5Leaf) {
	old := a3NewRootMeta
	t.Cleanup(func() { a3NewRootMeta = old })
	var m *a5ScriptMeta
	a3NewRootMeta = func() rootMeta {
		m = &a5ScriptMeta{inner: old()}
		// Acquisition and the two admission endpoints precede W1.
		m.onPath = func(k int, o a3RootObs) a3RootObs {
			if k == 4 {
				return a5NotExist
			}
			return o
		}
		return m
	}
	fx := newA5Fixture(t)
	fx.upgrade()
	fx.client()
	r := fx.verify("client")
	a5RequireRefused(t, r, "provider", "context-invalidated")
	if m == nil || m.deps != 0 {
		t.Fatalf("dependency read after W1 loss")
	}
}

// ── A5-T127 W1 identity ordering and mismatch ────────────────────────────

func a5T127(arm string) func(*testing.T, a5Leaf) {
	return func(t *testing.T, _ a5Leaf) {
		n := newA5Nat(t, false)
		a := n.alloc()
		m := &a5ScriptMeta{}
		var preOpen a3RootObs
		m.onPath = func(k int, o a3RootObs) a3RootObs {
			if arm == "lazy-prestat-swap" && m.openN > 0 {
				return a5Other(o) // both pathname and opened handle now denote B
			}
			if k == 1 {
				preOpen = o
			}
			return o
		}
		if arm == "lazy-prestat-swap" {
			m.onHandle = func(_ int, o a3RootObs) a3RootObs { return a5Other(o) }
		}
		n.inject(m)
		ph := n.phase(a, "W1")
		if arm == "lazy-prestat-swap" {
			if m.pathN != 1 || m.handleN != 1 || m.deps != 0 || m.closes != 1 {
				t.Fatalf("real observer calls on A→B: path=%d handle=%d deps=%d closes=%d", m.pathN, m.handleN, m.deps, m.closes)
			}
			a5Latched(t, n, a, ph)
			if got := strings.Join(ph.trace, ","); got != "path,open,handle,close" {
				t.Fatalf("swap trace %q", got)
			}
			if a.w1OK {
				t.Fatalf("W1 retained B's identity")
			}
			return
		}
		want := []string{"path", "open", "handle", "recheck"}
		for _, p := range a5NatPrefixes {
			want = append(want, "dep:"+p)
		}
		want = append(want, "end", "close")
		if got := strings.Join(ph.trace, ","); got != strings.Join(want, ",") || !ph.complete {
			t.Fatalf("W1 order %q want %q", got, strings.Join(want, ","))
		}
		if !a.w1OK || a.w1Retained != preOpen.tuple || a.w1Retained != a.tuple {
			t.Fatalf("W1 retained %+v want the handle tuple equal to the pre-open tuple %+v", a.w1Retained, preOpen.tuple)
		}
	}
}

// ── A5-T128 W1 unavailable identity ──────────────────────────────────────

func a5T128(arm string) func(*testing.T, a5Leaf) {
	return func(t *testing.T, _ a5Leaf) {
		n := newA5Nat(t, false)
		a := n.alloc()
		m := &a5ScriptMeta{}
		switch arm {
		case "i-pre-open":
			m.onPath = func(k int, o a3RootObs) a3RootObs {
				if k == 1 {
					return a5Local
				}
				return o
			}
		case "ii-post-open":
			m.onHandle = func(int, a3RootObs) a3RootObs { return a5Local }
		case "iii-recheck":
			m.onPath = func(k int, o a3RootObs) a3RootObs {
				if k == 2 {
					return a5Local
				}
				return o
			}
		case "contrast-different-tuple":
			m.onHandle = func(_ int, o a3RootObs) a3RootObs { return a5Other(o) }
		}
		n.inject(m)
		ph := n.phase(a, "W1")
		a5ClosedOnce(t, m)
		if a5HasDep(ph) || m.deps != 0 {
			t.Fatalf("dependency read: %v", ph.trace)
		}
		if arm == "contrast-different-tuple" {
			a5Latched(t, n, a, ph)
			return
		}
		a5LocalOnly(t, n, a, ph)
		ref := a3Interpret(ph, nil, nil, "shadow-base")
		if ref == nil || ref.token != a3TokPathAliasHazard || ref.detail != "A3 requires physical evidence for dependency paths: evidence-unavailable: root identity in shadow-base@W1" {
			t.Fatalf("interpretation %+v", ref)
		}
	}
}

// ── A5-T132 raw inputs ───────────────────────────────────────────────────

func a5T132(t *testing.T, _ a5Leaf) {
	id := func(b byte) [16]byte {
		var x [16]byte
		x[0], x[15] = b, 1
		return x
	}
	var ones [16]byte
	for i := range ones {
		ones[i] = 0xff
	}
	obs := func(raw a3RawID) a3RootObs {
		tu, ok := a3TupleFromRaw(raw)
		if !ok {
			return a5Local
		}
		return a3RootObs{kind: a3ObsDir, tuple: tu}
	}
	base := a3RawID{legacyVol: 7, legacyIndex: 9, exVol: 3, exID: id(1), exOK: true}
	saved, ok := a3TupleFromRaw(base)
	if !ok {
		t.Fatal("valid tuple rejected")
	}
	cases := []struct {
		name string
		raw  a3RawID
		want a3ObsKind
	}{
		{"a-equal-legacy-different-ex", a3RawID{legacyVol: 7, legacyIndex: 9, exVol: 3, exID: id(2), exOK: true}, a3ObsWrongType},
		{"b-failed-find", a3RawID{legacyVol: 7, legacyIndex: 9}, a3ObsLocal},
		{"b-zero-id", a3RawID{legacyVol: 7, legacyIndex: 9, exVol: 3, exOK: true}, a3ObsLocal},
		{"b-all-ff-id", a3RawID{legacyVol: 7, legacyIndex: 9, exVol: 3, exID: ones, exOK: true}, a3ObsLocal},
		{"c-equal-ex-unequal-legacy", a3RawID{legacyVol: 8, legacyIndex: 10, exVol: 3, exID: id(1), exOK: true}, a3ObsDir},
		{"d-unix-equal", a3RawID{exVol: 3, exID: id(1), exOK: true}, a3ObsDir},
		{"d-unix-different-dev", a3RawID{exVol: 4, exID: id(1), exOK: true}, a3ObsWrongType},
		{"d-unix-different-ino", a3RawID{exVol: 3, exID: id(3), exOK: true}, a3ObsWrongType},
	}
	for _, c := range cases {
		if got := a3CheckOpenedRoot(saved, obs(c.raw)); got != c.want {
			t.Errorf("%s: got %v want %v", c.name, got, c.want)
		}
	}
	var inputs []a3RawID
	var wants []a3ObsKind
	for _, c := range cases {
		inputs = append(inputs, c.raw)
		wants = append(wants, c.want)
	}
	a5T132Raw(t, inputs, wants, base)
	// m1 (a3TupleFromRaw built from the legacy fields) makes (a) Equal.
	m1 := func(raw a3RawID) (a3Tuple, bool) {
		var x [16]byte
		for i := 0; i < 8; i++ {
			x[i] = byte(raw.legacyIndex >> (8 * i))
		}
		return a3Tuple{vol: uint64(raw.legacyVol), id: x}, raw.legacyVol != 0
	}
	ms, _ := m1(base)
	ma, _ := m1(cases[0].raw)
	if a3CheckOpenedRoot(ms, a3RootObs{kind: a3ObsDir, tuple: ma}) != a3ObsDir {
		t.Fatalf("m1 oracle: the legacy-tuple mutation must make (a) compare Equal (red)")
	}
}

// ── A5-T133 injected raw outcomes per reachable operation ───────────────

type a5Op struct {
	name string
	// latch: true latches D54, false is Local.
	latch bool
}

func a5PathCall(w, op string) int {
	switch op {
	case "pre-open":
		return 1
	case "recheck":
		return 2
	}
	if w == "W1" {
		return 3
	}
	return 2
}

func a5T133Ops() []a5Op {
	var ops []a5Op
	for _, op := range []string{"pre-open", "recheck", "end"} {
		ops = append(ops,
			a5Op{op + "-not-found", true},
			a5Op{op + "-wrong-type", true},
			a5Op{op + "-mismatch", true},
			a5Op{op + "-access-or-id-failure", false},
		)
	}
	ops = append(ops,
		a5Op{"open-not-found", true},
		a5Op{"open-access-error", false},
		a5Op{"open-not-a-directory", false},
		a5Op{"handle-id-failure", false},
		a5Op{"handle-wrong-type", true},
		a5Op{"handle-mismatch", true},
		a5Op{"close-failure", false},
		a5Op{"mismatch-with-unwind-close-failure", true},
	)
	return ops
}

func a5T133(w string, op a5Op) func(*testing.T, a5Leaf) {
	return func(t *testing.T, _ a5Leaf) {
		variants := []string{""}
		if strings.HasSuffix(op.name, "access-or-id-failure") {
			variants = []string{"access", "sharing", "name-too-long", "class-error", "id-error", "zero", "all-ff", "unavailable", "equal-raw-close"}
		} else if op.name == "handle-id-failure" {
			variants = []string{"class-error", "id-error", "zero", "all-ff", "unavailable", "stat-not-found", "stat-access", "panic", "equal-raw-close"}
		} else if strings.HasSuffix(op.name, "wrong-type") {
			variants = []string{"wrong-type", "regular", "wrong-type-close"}
		} else if strings.HasSuffix(op.name, "-mismatch") {
			variants = []string{"mismatch", "mismatch-raw-close"}
		}
		for _, variant := range variants {
			a5T133RawCase(t, w, op, variant)
		}
	}
}

func a5T133RawCase(t *testing.T, w string, op a5Op, variant string) {
	t.Helper()
	n := newA5Nat(t, false)
	a := n.alloc()
	m := a5RawPrior(t, n, a, w)
	m.setFault(w, op.name)
	if variant != "" {
		m.fault = variant
	}
	var ph *a3PhaseRecord
	var panicked any
	func() {
		defer func() { panicked = recover() }()
		ph = n.phase(a, w)
	}()
	m.assertClosed(t)
	if variant == "panic" {
		if panicked != "raw ID panic" || m.reads != 0 {
			t.Fatalf("raw panic/cleanup: panic=%v reads=%d trace=%v", panicked, m.reads, m.trace)
		}
		return
	}
	if panicked != nil {
		panic(panicked)
	}
	if strings.Contains(op.name, "wrong-type") {
		for _, ev := range m.trace {
			if ev == m.current+":id" {
				t.Fatalf("ID read after wrong type: %v", m.trace)
			}
		}
	}
	if op.latch {
		a5Latched(t, n, a, ph)
		first := n.ctx.a3.latch.String()
		// A second observed loss never overwrites the first cause.
		n.ctx.a3RootLoss(&a3Alloc{label: "shadow:other:9"})
		if n.ctx.a3.latch.String() != first {
			t.Fatalf("first cause overwritten: %s", n.ctx.a3.latch)
		}
		return
	}
	a5LocalOnly(t, n, a, ph)
	role := "closure-baseline"
	if w == "W1" {
		role = "shadow-base"
	}
	want := "A3 requires physical evidence for dependency paths: evidence-unavailable: root identity in " + role + "@" + w
	if ref := a3Interpret(ph, nil, nil, role); ref == nil || ref.detail != want {
		t.Fatalf("inner bytes %+v want %q", ref, want)
	}
}

func a5T133GitQuery(t *testing.T, _ a5Leaf) {
	n := newA5Nat(t, false)
	a := n.alloc()
	var ref *a3Refusal
	// The D47 probes are out of scope here: only the binding query fails.
	saved := a3AdmitContextHook
	a3AdmitContextHook = func(string, string) *a3Refusal { return nil }
	defer func() { a3AdmitContextHook = saved }()
	a5WithoutGit(func() { ref = n.ctx.a3BindContext(a, false) })
	if !a5HasTrace(a.trace, "query") || a5HasTrace(a.trace, "parse") {
		t.Fatalf("trace %v: refusal must come from the binding query", a.trace)
	}
	if ref == nil || n.ctx.a3.latch == nil {
		t.Fatalf("a failed D47 Git query must latch: ref=%v latch=%v", ref, n.ctx.a3.latch)
	}
	if got := n.ctx.a3.latch.String(); got != "query-failed/context-cwd@"+a.label {
		t.Fatalf("latch %q", got)
	}
}

// ── A5-T134 Local versus sticky ─────────────────────────────────────────

func a5T134(arm string) func(*testing.T, a5Leaf) {
	return func(t *testing.T, _ a5Leaf) {
		n := newA5Nat(t, false)
		a := n.alloc()
		m := a5InstallRaw(n)
		switch arm {
		case "i-open-not-exist":
			m.openErr = &fs.PathError{Op: "openat", Path: a.path, Err: fs.ErrNotExist}
		case "ii-inaccessible":
			m.openErr = &fs.PathError{Op: "openat", Path: a.path, Err: fs.ErrPermission}
		case "ii-not-a-directory":
			m.openErr = &fs.PathError{Op: "openat", Path: a.path, Err: a5ErrNotADirectory()}
		case "iii-handle-id":
			m.atHandle, m.fault = true, "id-error"
		}
		ph := n.phase(a, "W1")
		m.assertClosed(t)
		// A later independent attempt in the same process.
		m.openErr, m.fault = nil, ""
		n.slug = "beta"
		b := n.alloc()
		ph2 := n.phase(b, "W1")
		bref := n.ctx.a3AdmitAllocation(b)
		if arm == "i-open-not-exist" {
			a5Latched(t, n, a, ph)
			if ref := n.ctx.a3.latchRefusal(); ref == nil || ref.token != a3TokContextInvalidated {
				t.Fatalf("later attempt not sticky-refused: %+v", ref)
			}
			return
		}
		a5LocalOnly(t, n, a, ph)
		if !ph2.complete || bref != nil || n.ctx.a3.latch != nil {
			t.Fatalf("later independent attempt did not admit: W1 %+v admission %+v latch %v", ph2, bref, n.ctx.a3.latch)
		}
	}
}

// ── A5-T135 W1 pathname recheck ──────────────────────────────────────────

func a5T135(arm string) func(*testing.T, a5Leaf) {
	return func(t *testing.T, _ a5Leaf) {
		n := newA5Nat(t, false)
		a := n.alloc()
		m := a5InstallRaw(n)
		m.atPath = 2
		switch arm {
		case "a-distinct-directory", "d-b-through-sampling":
			m.fault = "mismatch"
		case "b-renamed-away":
			m.fault = "not-found"
		case "c-link":
			m.fault = "wrong-type"
		}
		ph := n.phase(a, "W1")
		m.assertClosed(t)
		if arm == "stable" {
			if !ph.complete || a5WObservations(ph) != 4 {
				t.Fatalf("stable W1 %+v", ph)
			}
			n.phasesThrough(a, "W3")
			total := 0
			for _, p := range []*a3PhaseRecord{a.w1, a.w2, a.w3} {
				total += a5WObservations(p)
			}
			if total != 10 {
				t.Fatalf("full success executed %d observations, want 10", total)
			}
			return
		}
		if strings.HasPrefix(arm, "last-") {
			return
		}
		a5Latched(t, n, a, ph)
		if got := strings.Join(ph.trace, ","); got != "path,open,handle,recheck,close" {
			t.Fatalf("recheck change: trace %q (no read may follow)", got)
		}
		if arm == "d-b-through-sampling" {
			// A restored afterwards cannot clear the latch.
			m.fault = ""
			n.ctx.a3CaptureW1(a, a5NatPrefixes)
			if n.ctx.a3.latch == nil || !a.lost {
				t.Fatalf("restoring A cleared the latch")
			}
		}
	}
}

// a5T135LastFault: only W3's last ID query or close fails; 10 attempted,
// W3 incomplete.
func a5T135LastFault(kind string) func(*testing.T, a5Leaf) {
	return func(t *testing.T, _ a5Leaf) {
		n := newA5Nat(t, false)
		a := n.alloc()
		m := a5RawPrior(t, n, a, "W3")
		if kind == "id" {
			m.atPath, m.fault = 2, "id-error"
		} else {
			m.closeErr = errors.New("raw root close failed")
		}
		ph := n.phase(a, "W3")
		m.assertClosed(t)
		total := a5WObservations(a.w1) + a5WObservations(a.w2) + a5WObservations(ph)
		if total != 10 || ph.complete {
			t.Fatalf("attempted %d (want 10), W3 complete=%v", total, ph.complete)
		}
		a5LocalOnly(t, n, a, ph)
	}
}

// ── A5-T139 ownership trace ──────────────────────────────────────────────

func a5T139(arm string) func(*testing.T, a5Leaf) {
	return func(t *testing.T, _ a5Leaf) {
		n := newA5Nat(t, false)
		if arm == "invalid-original-tuple" {
			m := n.inject(&a5ScriptMeta{onPath: func(c int, o a3RootObs) a3RootObs {
				if c == 1 {
					return a5Local
				}
				return o
			}})
			path, err := n.ctx.createShadow(n.slug, n.commit)
			if err != nil {
				t.Fatal(err)
			}
			a := n.ctx.a3NewAlloc(n.slug, n.owner(), path)
			if a.tupleOK || !a.acquisitionLocal {
				t.Fatalf("acquisition %+v", a)
			}
			ph := n.phase(a, "W1")
			if ph.complete || a.tupleOK {
				t.Fatalf("a later valid ID refilled the original tuple")
			}
			before := m.pathN
			n.ctx.pruneShadowAt(a)
			if a.outcome != "identity-unavailable" || m.pathN != before {
				t.Fatalf("receipt %q fresh observations %d", a.outcome, m.pathN-before)
			}
			a5NoDelegate(t, a)
			return
		}
		a := n.alloc()
		m := n.inject(&a5ScriptMeta{})
		want := ""
		freshAllowed := true
		switch arm {
		case "lexical-veto":
			a.path = n.f.root + string(os.PathSeparator) + "not-a-shadow"
			want, freshAllowed = "not-owned", false
		case "flagged-back-to-original":
			a.lost = true
			want, freshAllowed = "not-owned", false
		case "missing":
			m.onPath = func(int, a3RootObs) a3RootObs { return a5NotExist }
			want = "absent"
		case "mismatched":
			m.onPath = func(_ int, o a3RootObs) a3RootObs { return a5Other(o) }
			want = "not-owned"
		case "wrong-type-reparse":
			m.onPath = func(int, a3RootObs) a3RootObs { return a5WrongType }
			want = "not-owned"
		case "locally-unreadable":
			m.onPath = func(int, a3RootObs) a3RootObs { return a5Local }
			want = "identity-unavailable"
		case "gate-refused":
			n.ctx.versionErr = errors.New("injected git --version failure")
			want, freshAllowed = "gate-refused", false
		case "independent-b-behind-latch":
			// A latches; B (own clean flag, valid Equal) delegates once.
			n.ctx.a3RootLoss(a)
			n.ctx.pruneShadowAt(a)
			if a.outcome != "not-owned" {
				t.Fatalf("A receipt %q", a.outcome)
			}
			a5NoDelegate(t, a)
			n.slug = "beta"
			b := n.alloc()
			n.phasesThrough(b, "W3")
			n.ctx.pruneShadowAt(b)
			calls := 0
			for _, e := range b.trace {
				if e == "delegate" {
					calls++
				}
			}
			if b.outcome != "prune-completed" || calls != 1 {
				t.Fatalf("B receipt %q delegate calls %d", b.outcome, calls)
			}
			return
		}
		before := m.pathN
		n.ctx.pruneShadowAt(a)
		if a.outcome != want {
			t.Fatalf("receipt %q want %q", a.outcome, want)
		}
		if !freshAllowed && m.pathN != before {
			t.Fatalf("a vetoed cleanup made a fresh observation")
		}
		a5NoDelegate(t, a)
	}
}

// ── A5-T129 / A5-T130 ────────────────────────────────────────────────────

func a5T129(arm string) func(*testing.T, a5Leaf) {
	return func(t *testing.T, _ a5Leaf) {
		n := newA5Nat(t, arm == "nested-fault")
		a := n.alloc()
		n.phasesThrough(a, "W3")
		calls := 0
		fault := errors.New("injected path-delegate fault")
		if arm != "control" {
			a5WithDelegate(t, func(string, string, string, []string) error { calls++; return fault })
		}
		n.ctx.pruneShadowAt(a)
		if arm == "control" {
			if a.outcome != "prune-completed" {
				t.Fatalf("control receipt %q", a.outcome)
			}
			a5Absent(t, a.path)
			return
		}
		if a.outcome != "failed" || !errors.Is(a.outcomeErr, fault) || calls != 1 {
			t.Fatalf("receipt %q err %v calls %d", a.outcome, a.outcomeErr, calls)
		}
		if _, err := os.Lstat(a.path); err != nil || !a5Registered(t, n.f.root, a.path) {
			t.Fatalf("A must still exist and be registered: %v", err)
		}
		n.ctx.pruneShadowAt(a)
		if calls != 1 {
			t.Fatalf("finalizer retried")
		}
	}
}

// a5T129Report: the same public report with the fault and without.
func a5T129Report(t *testing.T, _ a5Leaf) {
	run := func(fault bool) string {
		if fault {
			a5WithDelegate(t, func(string, string, string, []string) error { return errors.New("injected") })
		} else {
			a5WithDelegate(t, gitutil.PruneShadowPathEnv)
		}
		fx := newA5Fixture(t)
		fx.upgrade()
		fx.client()
		r := fx.verify("client")
		a5RequireExplained(t, r, "provider", 1, "upgrade@"+fx.iLanding)
		return fmt.Sprintf("%d|%s|%d|%d|%d", r.ExitCode, r.FailedAt, len(r.Checks), len(r.Advisories), len(r.ClosureExplanations))
	}
	if a, b := run(true), run(false); a != b {
		t.Fatalf("fault changed the public report: %s vs %s", a, b)
	}
}

func a5T130(t *testing.T, _ a5Leaf) {
	states, _ := a5CaptureRun(t)
	fx := newA5Fixture(t)
	fx.upgrade()
	fx.client()
	old := verifyCreateShadowEnv
	t.Cleanup(func() { verifyCreateShadowEnv = old })
	verifyCreateShadowEnv = func(string, string, string, []string) (string, error) {
		return "", errors.New("shadow: prune prior: injected")
	}
	r := fx.verify("client")
	v7 := checkByID(t, r, CheckRecipeReplayClean)
	if v7.Passed || !strings.Contains(v7.Remediation, "cannot allocate shadow worktree") {
		t.Fatalf("V7 %+v", v7)
	}
	if c := checkByID(t, r, CheckPostApplyPatchReplayClean); !c.Skipped {
		t.Fatalf("V8 not skipped: %+v", c)
	}
	for _, st := range *states {
		if len(st.allocs) != 0 {
			t.Fatalf("an allocation record exists for a failed create")
		}
	}
	if len(r.ClosureExplanations) != 0 {
		t.Fatalf("explanations after an allocation failure")
	}
}
