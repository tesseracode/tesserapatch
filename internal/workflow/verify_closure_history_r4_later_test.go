package workflow

import (
	"io/fs"
	"os"
	"slices"
	"strings"
	"testing"
)

// A faulted caller-side path read does not remove or mutate the real
// directory. Thus on every veto both the path and registration must survive.
func a5T139RawEndpoint(stage, fault string) a5Callback {
	return func(t *testing.T, _ a5Leaf) {
		n := newA5Nat(t, false)
		m := a5InstallRaw(n)
		path, err := n.ctx.createShadow(n.slug, n.commit)
		if err != nil {
			t.Fatal(err)
		}
		m.atPath, m.fault = 1, fault
		if stage == "finalizer" {
			m.atPath = 2
		}
		a := n.ctx.a3NewAlloc(n.slug, n.owner(), path)
		lost := fault == "not-found" || fault == "wrong-type" || fault == "wrong-type-close"
		if stage == "acquisition" {
			if a.tupleOK || a.lost != lost || a.acquisitionLocal == lost || (n.ctx.a3.latch != nil) != lost {
				t.Fatalf("wrong acquisition: valid=%v local=%v lost=%v cause=%v", a.tupleOK, a.acquisitionLocal, a.lost, n.ctx.a3.latch)
			}
			m.fault = ""
			if ph := n.phase(a, "W1"); ph.complete || a.tupleOK || m.pathN != 1 {
				t.Fatal("invalid acquisition refilled at W1")
			}
		} else if !a.tupleOK || a.lost {
			t.Fatal("finalizer control did not acquire real directory")
		}
		n.ctx.pruneShadowAt(a)
		want, reads := "identity-unavailable", m.atPath
		switch {
		case stage == "finalizer" && fault == "not-found":
			want = "absent"
		case lost || fault == "mismatch":
			want = "not-owned"
		}
		if a.outcome != want || m.pathN != reads || (stage == "finalizer" && n.ctx.a3.latch != nil) {
			t.Fatalf("outcome=%q path-reads=%d cause=%v want %s/%d", a.outcome, m.pathN, n.ctx.a3.latch, want, reads)
		}
		m.assertClosed(t)
		a5NoDelegate(t, a)
		if fi, err := os.Stat(path); err != nil || !fi.IsDir() || !a5Registered(t, n.f.root, path) {
			t.Fatalf("veto did not preserve directory and registration: stat=%v", err)
		}
	}
}

// Fault only the first target's W1. Other --all entries (including
// earlier allocations) must run the unchanged raw adapter.
type a5LaterRaw struct {
	rootRawMeta
	state               *a3RunState
	arm                 string
	fired, nextHandleID bool
}

func (m *a5LaterRaw) openRoot(path string) (*os.Root, error) {
	for _, a := range m.state.allocs {
		if m.fired || a.slug != "first" || a.path != path {
			continue
		}
		m.fired = true
		var err error
		switch m.arm {
		case "missing":
			err = fs.ErrNotExist
		case "access":
			err = fs.ErrPermission
		case "not-directory":
			err = a5ErrNotADirectory()
		case "handle-id":
			m.nextHandleID = true
		}
		if err != nil {
			return nil, &fs.PathError{Op: "open", Path: path, Err: err}
		}
	}
	return m.rootRawMeta.openRoot(path)
}

func (m *a5LaterRaw) fileID(o a3RawObject) (a3RawID, error) {
	if m.nextHandleID {
		m.nextHandleID = false
		return a3RawID{}, fs.ErrPermission
	}
	return m.rootRawMeta.fileID(o)
}

func a5T134Later(arm, mode string) a5Callback {
	return func(t *testing.T, _ a5Leaf) {
		f := newA5Fixture(t)
		f.upgrade()
		f.feature("first", "provider")
		f.land("first", a5Client, a5Body("FIRST"), true)
		f.feature("second", "provider")
		f.land("second", "product/second.txt", a5Body("SECOND"), true)

		saved := a3RunStateHook
		defer func() { a3RunStateHook = saved }()
		var m *a5LaterRaw
		a3RunStateHook = func(st *a3RunState) {
			m = &a5LaterRaw{rootRawMeta: st.meta.(a3RootAdapter).raw, arm: arm, state: st}
			st.meta = a3RootAdapter{raw: m}
		}
		var first, later *VerifyReport
		if mode == "same-run" {
			ctx := a5Shared(t, f)
			first = a5RunReport(t, ctx, f, "first")
			later = a5RunReport(t, ctx, f, "second")
		} else {
			r, err := RunVerifyAll(f.s, VerifyOptions{NoWrite: true})
			if err != nil {
				t.Fatal(err)
			}
			var order []string
			for _, e := range r.Features {
				switch e.Slug {
				case "first":
					first = e.Report
				case "second":
					later = e.Report
				default:
					continue
				}
				order = append(order, e.Slug)
			}
			if !slices.Equal(order, []string{"first", "second"}) {
				t.Fatalf("aggregate order: %v", order)
			}
		}
		if m == nil || !m.fired || m.nextHandleID || first == nil || later == nil {
			t.Fatal("missing raw fault or actual first/later report")
		}
		if arm == "missing" {
			cause := "query-failed/context-cwd@shadow:first:1"
			a5RequireRefused(t, later, "provider", a3TokContextInvalidated)
			if m.state.latch == nil || m.state.latch.String() != cause ||
				!strings.Contains(checkByID(t, later, CheckRecipeReplayClean).Remediation, cause) {
				t.Fatalf("later D46 lost original cause: %+v", m.state.latch)
			}
		} else {
			a5RequireRefused(t, first, "provider", a3TokPathAliasHazard)
			if !strings.HasSuffix(checkByID(t, first, CheckRecipeReplayClean).Remediation, "evidence-unavailable: root identity in shadow-base@W1") || m.state.latch != nil {
				t.Fatalf("first local raw fault not preserved: %+v", first)
			}
			a5RequireExplained(t, later, "provider", 2, "upgrade@"+f.iLanding)
		}
	}
}
