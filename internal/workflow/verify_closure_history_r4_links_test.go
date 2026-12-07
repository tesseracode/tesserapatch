package workflow

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func a5MakeAlias(kind, path, target string) error {
	switch kind {
	case "symlink":
		return os.Symlink(target, path)
	case "junction":
		cmd, err := exec.LookPath("cmd.exe")
		if err != nil {
			return err
		}
		out, err := exec.Command(cmd, "/d", "/c", "mklink", "/J", path, target).CombinedOutput()
		if err != nil {
			return fmt.Errorf("mklink /J: %w: %s", err, out)
		}
		return nil
	default:
		return fmt.Errorf("unknown alias kind %q", kind)
	}
}

type a5PhaseAlias struct {
	rootMeta
	phase, closes, opens  int
	deps, opensAt, depsAt int
	installed             bool
	install               func(string)
	seen                  []string
}

func (m *a5PhaseAlias) pathObserve(path string) a3RootObs {
	if !m.installed && m.closes == m.phase-1 &&
		(a5InCall(".(*verifyRunContext).a3CaptureW1") || a5InCall(".(*verifyRunContext).a3CaptureW23")) {
		m.install(path)
		m.installed, m.opensAt, m.depsAt = true, m.opens, m.deps
	}
	return m.rootMeta.pathObserve(path)
}

func (m *a5PhaseAlias) openRoot(path string) (*os.Root, error) {
	m.opens++
	return m.rootMeta.openRoot(path)
}

func (m *a5PhaseAlias) depLstat(r *os.Root, rel string) string {
	m.deps++
	if m.installed {
		m.seen = append(m.seen, filepath.ToSlash(rel))
	}
	return m.rootMeta.depLstat(r, rel)
}

func (m *a5PhaseAlias) closeRoot(r *os.Root) error {
	err := m.rootMeta.closeRoot(r)
	m.closes++
	return err
}

func a5T121Links(kind, position string, phase int) a5Callback {
	return func(t *testing.T, lf a5Leaf) {
		probe, target := filepath.Join(a5CanonicalDir(t), "probe"), a5CanonicalDir(t)
		err := a5MakeAlias(kind, probe, target)
		if err == nil {
			got, e1 := os.Stat(probe)
			want, e2 := os.Stat(target)
			if e1 != nil || e2 != nil || !os.SameFile(got, want) {
				err = fmt.Errorf("alias did not reach target: %v, %v", e1, e2)
			}
		}
		t.Logf("capability probe: %s directory alias: %v", kind, err)
		a5Capability(t, lf, err == nil, kind+" directory alias: "+errString(err))
		f, slug := a5OneExplained(t)
		ctx := a5Shared(t, f)
		held := filepath.Join(a5CanonicalDir(t), "held")
		var alias, marker, admin string
		var markerBefore []byte
		var registration a5RegistrationSnapshot
		m := &a5PhaseAlias{rootMeta: ctx.a3.meta, phase: phase}
		m.install = func(root string) {
			a := ctx.a3.allocs[0]
			if root != a.path || !a.tupleOK {
				t.Fatal("phase did not sample the captured allocation")
			}
			alias = root
			switch position {
			case "ancestor":
				alias = filepath.Join(root, "product")
			case "leaf":
				alias = filepath.Join(root, filepath.FromSlash(a5Provider))
			case "root":
			default:
				t.Fatal(position)
			}
			admin = a5AdminDir(t, a)
			registration = a5ReadRegistration(t, admin)
			if err := os.Rename(alias, held); err != nil {
				t.Fatal(err)
			}
			target := held
			if position == "leaf" {
				if kind == "junction" {
					target = a5CanonicalDir(t)
					marker = filepath.Join(target, "KEEP")
					mustWriteFile(t, marker, "outside alias target\n")
				} else {
					marker = held
				}
			} else {
				marker = filepath.Join(held, "KEEP")
				mustWriteFile(t, marker, "outside alias target\n")
			}
			if err := a5MakeAlias(kind, alias, target); err != nil {
				t.Fatalf("capability succeeded, fixture alias failed: %v", err)
			}
			markerBefore, err = os.ReadFile(marker)
			if err != nil {
				t.Fatal(err)
			}
			if position == "root" {
				// Following this link would see exactly A's old tuple,
				// not a convenient identity-mismatch refusal.
				if got := defaultRootMeta().pathObserve(held); got.kind != a3ObsDir || got.tuple != a.tuple {
					t.Fatalf("held root no longer carries A's identity: %+v", got)
				}
			}
			t.Logf("installed real %s at %s before W%d's initial observation", kind, position, phase)
		}
		ctx.a3.meta = m
		r := a5RunReport(t, ctx, f, slug)
		if !m.installed || len(ctx.a3.allocs) != 1 {
			t.Fatal("requested phase did not run")
		}
		a := ctx.a3.allocs[0]
		ph := a.w1
		if phase == 2 {
			ph = a.w2
		} else if phase == 3 {
			ph = a.w3
		}
		if ph == nil {
			t.Fatal("missing phase evidence")
		}
		if position == "root" {
			a5RequireRefused(t, r, "provider", a3TokContextInvalidated)
			if !ph.latched || !a.lost || ctx.a3.latch == nil || m.opens != m.opensAt || m.deps != m.depsAt ||
				a.outcome != "not-owned" {
				t.Fatalf("linked root followed: phase=%+v opens=%d/%d deps=%d/%d receipt=%s",
					ph, m.opens, m.opensAt, m.deps, m.depsAt, a.outcome)
			}
			a5NoDelegate(t, a)
			if _, err := os.Lstat(alias); err != nil {
				t.Fatalf("flagged alias removed: %v", err)
			}
			registration.unchanged(t, admin)
		} else {
			a5RequireRefused(t, r, "provider", a3TokPathAliasHazard)
			path := a5Provider
			if position == "ancestor" {
				path = "product"
			}
			v7 := checkByID(t, r, CheckRecipeReplayClean)
			if ph.obs[path] != "other-type" || !strings.Contains(v7.Remediation, "execution-type") ||
				!strings.Contains(v7.Remediation, `"`+path+`"`) || a.lost || ctx.a3.latch != nil {
				t.Fatalf("real dependency alias: phase=%+v V7=%+v lost=%v latch=%v", ph, v7, a.lost, ctx.a3.latch)
			}
			for _, got := range m.seen {
				if strings.HasPrefix(got, path+"/") {
					t.Fatalf("read %q below a real link/junction", got)
				}
			}
			if a.outcome != "prune-completed" {
				t.Fatalf("ordinary root cleanup: %s %v", a.outcome, a.outcomeErr)
			}
			a5Absent(t, a.path)
		}
		got, err := os.ReadFile(marker)
		if err != nil || !bytes.Equal(got, markerBefore) {
			t.Fatalf("alias target was touched by cleanup: %q, want %q (%v)", got, markerBefore, err)
		}
	}
}
