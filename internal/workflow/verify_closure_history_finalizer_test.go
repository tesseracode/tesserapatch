package workflow

import (
	"errors"
	"os"
	"testing"

	"github.com/tesseracode/tesserapatch/internal/store"
)

// Only the fresh path observation made by the finalizer is faulted.
type a5CleanupRaw struct {
	*a5RawScript
	state    *a3RunState
	attempts int
}

func (m *a5CleanupRaw) pathLstat(p string) (a3RawObject, error) {
	for _, a := range m.state.allocs {
		if a.path == p && a.finalized {
			m.atPath = m.pathN + 1
			m.attempts++
			break
		}
	}
	return m.a5RawScript.pathLstat(p)
}

func a5T139RawCleanup(lifetime, fault string) func(*testing.T, a5Leaf) {
	return func(t *testing.T, _ a5Leaf) {
		retained := lifetime == "retained"
		f := a5T117Fixture(t, 0, retained)
		ctx := a5Shared(t, f)
		m := &a5CleanupRaw{
			a5RawScript: &a5RawScript{rootRawMeta: ctx.a3.meta.(a3RootAdapter).raw, fault: fault},
			state:       ctx.a3,
		}
		ctx.a3.meta = a3RootAdapter{raw: m}
		orig := a3PathDelegate
		defer func() { a3PathDelegate = orig }()
		delegated := 0
		a3PathDelegate = func(root, owner, path string, env []string) error {
			delegated++
			return orig(root, owner, path, env)
		}

		primary := errors.New("primary persistence failure")
		opts := VerifyOptions{NoWrite: true}
		if lifetime == "error" || lifetime == "panic" {
			opts.NoWrite = false
			old := writeVerifyRecordFrom
			defer func() { writeVerifyRecordFrom = old }()
			writeVerifyRecordFrom = func(*store.Store, store.FeatureStatus, store.VerifyRecord) (store.FeatureStatus, error) {
				if lifetime == "panic" {
					panic(primary)
				}
				return store.FeatureStatus{}, primary
			}
		}
		var r *VerifyReport
		var err error
		var caught any
		func() {
			defer func() { caught = recover() }()
			r, err = runVerifyWithContext(f.s, "client", opts, ctx)
		}()
		if lifetime == "panic" {
			if caught != primary {
				t.Fatalf("primary panic replaced: %v", caught)
			}
		} else if caught != nil {
			panic(caught)
		} else if lifetime == "error" {
			if !errors.Is(err, primary) {
				t.Fatalf("primary error replaced: %v", err)
			}
		} else if err != nil || r == nil || r.ExitCode != 0 {
			t.Fatalf("positive verify: report=%+v err=%v", r, err)
		}
		if len(ctx.a3.allocs) != 1 {
			t.Fatalf("allocation count=%d", len(ctx.a3.allocs))
		}
		a := ctx.a3.allocs[0]
		if a.retained != retained || a.finalized == retained {
			t.Fatalf("wrong lifetime before run close: retained=%v finalized=%v", a.retained, a.finalized)
		}
		if retained && (len(r.ClosureExplanations) == 0 || m.attempts != 0 || delegated != 0) {
			t.Fatal("expected a retained explanatory pass, not early cleanup")
		}
		ctx.closeA3()
		ctx.closeA3() // repeated cleanup must neither observe nor delegate
		want, calls, lost := "identity-unavailable", 0, false
		switch fault {
		case "clean":
			want, calls = "prune-completed", 1
		case "mismatch-raw-close", "wrong-type-close":
			want, lost = "not-owned", true
		}
		if m.attempts != 1 || !a.finalized || a.outcome != want || delegated != calls || a.lost != lost {
			t.Fatalf("cleanup: attempts=%d outcome=%q lost=%v delegate=%d; want 1/%s/%v/%d", m.attempts, a.outcome, a.lost, delegated, want, lost, calls)
		}
		fi, statErr := os.Lstat(a.path)
		registered := a5Registered(t, f.root, a.path)
		if calls == 1 {
			if !os.IsNotExist(statErr) || registered {
				t.Fatalf("after prune: lstat=%v registered=%v", statErr, registered)
			}
		} else if statErr != nil || !fi.IsDir() || !registered {
			t.Fatalf("preserved allocation: lstat=%v registered=%v", statErr, registered)
		}
	}
}
