package workflow

// Injected A5-T99 (ancestor-derived absence) and A5-T100 (gaps and W1
// OpenRoot failures) leaves for TestA5Windows.

import (
	"errors"
	"io/fs"
	"os"
	"strings"
	"testing"
)

var (
	a5T99Prefixes = []string{"gen", "gen/fresh.go"}
	a5T99Tuple    = a3PathTuple{slug: "m", kind: "recipe-op", path: "gen/fresh.go", ops: []string{"write-file"}}
	a5T99Exp      = map[string]a3TreeExpect{"gen": {class: "absent"}, "gen/fresh.go": {class: "absent"}}
)

// a5T99 runs W1 over gen/fresh.go with gen absent in the real shadow.
func a5T99(arm string) func(*testing.T, a5Leaf) {
	return func(t *testing.T, _ a5Leaf) {
		n := newA5Nat(t, false)
		a := n.alloc()
		var reads []string
		m := n.inject(&a5ScriptMeta{})
		m.onDep = func(rel string) { reads = append(reads, rel) }
		switch arm {
		case "inconclusive":
			m.onDepClass = func(rel, c string) string {
				if rel == "gen" {
					return "inconclusive"
				}
				return c
			}
		case "phase-end-latch", "phase-end-local":
			// W1 path calls: (1) path, (2) recheck, (3) phase end.
			m.onPath = func(k int, o a3RootObs) a3RootObs {
				if k != 3 {
					return o
				}
				if arm == "phase-end-latch" {
					return a5NotExist
				}
				return a5Local
			}
		}
		ph := n.ctx.a3CaptureW1(a, a5T99Prefixes)
		a5ClosedOnce(t, m)
		if len(reads) != 1 || reads[0] != "gen" {
			t.Fatalf("want exactly one read for gen, got %v", reads)
		}
		ref := a3Interpret(ph, a5T99Exp, []a3PathTuple{a5T99Tuple}, "shadow-base")
		switch arm {
		case "absent-by-ancestor":
			if ph.obs["gen"] != "absent" || ph.obs["gen/fresh.go"] != "absent-by-ancestor(gen)" {
				t.Fatalf("observations %v", ph.obs)
			}
			a5WantAdmit(t, ref)
		case "inconclusive":
			if !strings.HasPrefix(ph.obs["gen/fresh.go"], "not-observed") {
				t.Fatalf("child below an inconclusive prefix: %q", ph.obs["gen/fresh.go"])
			}
			want := `A3 requires physical evidence for dependency paths: execution-inconclusive: ` + a3LexDetail(a5T99Tuple) + ` in shadow-base@W1; prefix "gen"; found inconclusive`
			if ref == nil || ref.token != a3TokPathAliasHazard || ref.detail != want {
				t.Fatalf("got %+v, want %q", ref, want)
			}
		case "phase-end-latch":
			a5Latched(t, n, a, ph)
			if ref == nil || !strings.Contains(ref.detail, "evidence-unavailable: root identity in shadow-base@W1") {
				t.Fatalf("a failed phase end derived absence: %+v", ref)
			}
		case "phase-end-local":
			a5LocalOnly(t, n, a, ph)
			want := "A3 requires physical evidence for dependency paths: evidence-unavailable: root identity in shadow-base@W1"
			if ref == nil || ref.detail != want {
				t.Fatalf("got %+v, want %q", ref, want)
			}
		}
	}
}

// a5T100Gap: a missing phase record or prefix keeps the original tuple
// and prefix detail; nothing is treated as absence.
func a5T100Gap(arm string) func(*testing.T, a5Leaf) {
	return func(t *testing.T, _ a5Leaf) {
		tp := a3PathTuple{slug: "m", kind: "recipe-op", path: "src/new.go", ops: []string{"write-file"}}
		exp := map[string]a3TreeExpect{"src": {class: "dir"}, "src/new.go": {class: "absent"}}
		var ref *a3Refusal
		var want string
		switch arm {
		case "missing-w2":
			ref = a3InterpretPhase(nil, "W2", exp, []a3PathTuple{tp}, "closure-baseline")
			want = `A3 requires physical evidence for dependency paths: evidence-unavailable: ` + a3LexDetail(tp) + ` in closure-baseline@W2; prefix "src"; tree dir`
		case "missing-w1-prefix":
			ph := &a3PhaseRecord{name: "W1", complete: true, obs: map[string]string{"src": "dir"}}
			ref = a3InterpretPhase(ph, "W1", exp, []a3PathTuple{tp}, "shadow-base")
			want = `A3 requires physical evidence for dependency paths: evidence-unavailable: ` + a3LexDetail(tp) + ` in shadow-base@W1; prefix "src/new.go"`
		case "foreign-record":
			// A record of another phase (or allocation) is never used in
			// place of the gate's own: the own gap is reported.
			foreign := &a3PhaseRecord{name: "W1", complete: true, obs: map[string]string{"src": "dir", "src/new.go": "absent"}}
			ref = a3InterpretPhase(foreign, "W2", exp, []a3PathTuple{tp}, "closure-baseline")
			want = `A3 requires physical evidence for dependency paths: evidence-unavailable: ` + a3LexDetail(tp) + ` in closure-baseline@W2; prefix "src"; tree dir`
		}
		if ref == nil || ref.token != a3TokPathAliasHazard || ref.detail != want {
			t.Fatalf("got %+v\nwant %q", ref, want)
		}
	}
}

// a5T100Open: W1 OpenRoot fails after a good precheck with an access
// error or a nonportable "not a directory": local root-identity
// refusal, no latch or R30.
func a5T100Open(arm string) func(*testing.T, a5Leaf) {
	return func(t *testing.T, _ a5Leaf) {
		r, m, st, rels := a5T98Run(t, a5OneExplained, func(m *a5ScriptMeta) {
			m.onOpen = func(k int) error {
				if k != 1 {
					return nil
				}
				if arm == "access" {
					return &os.PathError{Op: "openat", Path: "shadow", Err: fs.ErrPermission}
				}
				return &os.PathError{Op: "openat", Path: "shadow", Err: a5ErrNotADirectory()}
			}
		})
		if errors.Is(&os.PathError{Err: a5ErrNotADirectory()}, fs.ErrNotExist) {
			t.Fatal("precondition: the not-a-directory error must not read as not-found")
		}
		if m.opens != 0 || m.deps != 0 || len(rels) != 0 {
			t.Fatalf("read after a failed OpenRoot: opens %d deps %d", m.opens, m.deps)
		}
		a5RequireRefused(t, r, "provider", "path-alias-hazard")
		v7 := checkByID(t, r, CheckRecipeReplayClean)
		const want = "path-alias-hazard: A3 requires physical evidence for dependency paths: evidence-unavailable: root identity in shadow-base@W1"
		if !strings.Contains(v7.Remediation, want) {
			t.Fatalf("not the exact root-local bytes: %s", v7.Remediation)
		}
		if st.latch != nil || strings.Contains(v7.Remediation, "context-invalidated") {
			t.Fatalf("a Local OpenRoot failure latched: %v", st.latch)
		}
	}
}

func a5T99T100Leaves(add a5Register) {
	add("A5-T99/injected/absent-by-ancestor", a5Bind1(a5T99, "absent-by-ancestor"))
	add("A5-T99/injected/inconclusive-ancestor", a5Bind1(a5T99, "inconclusive"))
	add("A5-T99/injected/phase-end-latch", a5Bind1(a5T99, "phase-end-latch"))
	add("A5-T99/injected/phase-end-local", a5Bind1(a5T99, "phase-end-local"))
	add("A5-T100/missing-w2", a5Bind1(a5T100Gap, "missing-w2"))
	add("A5-T100/missing-w1-prefix", a5Bind1(a5T100Gap, "missing-w1-prefix"))
	add("A5-T100/foreign-record", a5Bind1(a5T100Gap, "foreign-record"))
	add("A5-T100/injected/w1-open-access", a5Bind1(a5T100Open, "access"))
	add("A5-T100/injected/w1-open-not-a-directory", a5Bind1(a5T100Open, "enotdir"))
}
