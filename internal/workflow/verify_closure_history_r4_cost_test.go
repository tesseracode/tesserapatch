package workflow

import (
	"os"
	"slices"
	"strconv"
	"testing"

	"github.com/tesseracode/tesserapatch/internal/store"
)

// Put native metadata returns and real Git argv/cwd in the same log.
// Compare the entire ordered identity/binding budget, not a grand total
// that could trade a missed W observation for an extra D47 endpoint.
func a5T117ActualCost(mode string) a5Callback {
	return func(t *testing.T, _ a5Leaf) {
		var s *store.Store
		var slug string
		switch mode {
		case "forward":
			s, slug = a5ComparatorForward(t)
		case "triggered":
			fx, target := a5OneExplained(t)
			s, slug = fx.s, target
		case "dormant":
			fx, target := a5Control(t)
			s, slug = fx.s, target
		default:
			t.Fatal(mode)
		}
		rec := a5ComparatorShim(t)
		save := a3RunStateHook
		defer func() { a3RunStateHook = save }()
		var st *a3RunState
		a3RunStateHook = func(state *a3RunState) {
			st = state
			st.meta = &a5ComparatorMeta{rootMeta: st.meta, t: t, recorder: rec, phases: map[string]int{}, open: map[*os.Root]string{}}
		}
		r, err := RunVerify(s, slug, VerifyOptions{NoWrite: true})
		if err != nil || r.ExitCode != 0 || (r.TargetMode == TargetModeForward) != (mode == "forward") ||
			(len(r.ClosureExplanations) == 1) != (mode == "triggered") || len(st.allocs) != 1 {
			t.Fatalf("unexpected %s fixture: report=%+v error=%v", mode, r, err)
		}
		a := st.allocs[0]
		events := rec.read(t)
		t.Logf("actual Git argv/cwd: %s", a5ComparatorTraceString(a5ComparatorGit(events, s.Root)))
		var ops []string
		prefixCalls, phases := 0, 0
		for _, e := range events {
			switch {
			case e.Kind == "git" && e.CWD == a.path && a5ComparatorProbe(e) >= 0:
				ops = append(ops, "git"+strconv.Itoa(a5ComparatorProbe(e)))
			case e.Kind == "prefix" && e.CWD == a.path:
				prefixCalls++
			case e.Kind != "git" && e.Path == a.path:
				ops = append(ops, e.Kind)
				if e.Kind == "open" {
					phases++
				}
			}
		}
		bracket := []string{"path", "git0", "git1", "git2", "git3", "path"}
		want := append([]string{"path"}, bracket...) // acquisition, admission
		want = append(want, "path", "open", "handle", "path", "path", "close")
		// W2 follows a real snapshot, W3 a real reset. Forward without a
		// patch does not pay for a reset it never ran.
		wantPhases := 1
		for _, e := range events {
			if e.Kind == "git" && e.CWD == a.path &&
				(slices.Equal(e.Argv, []string{"write-tree"}) || len(e.Argv) >= 3 && slices.Equal(e.Argv[:3], []string{"read-tree", "--reset", "-u"})) {
				want = append(want, "path", "open", "handle", "path", "close")
				wantPhases++
			}
		}
		if mode == "triggered" {
			want = append(want, bracket...)
		}
		want = append(want, "path") // fresh finalizer precheck
		if !slices.Equal(ops, want) || phases != wantPhases || phases > 3 {
			t.Fatalf("%s actual D47/W operations:\n%v\nwant %v", mode, ops, want)
		}
		k := len(a3Prefixes(st.envelopeCache[slug+"\x00true"].execution))
		if k == 0 || prefixCalls < k || prefixCalls > 3*k {
			t.Fatalf("%s: K=%d raw prefix calls=%d", mode, k, prefixCalls)
		}
		t.Logf("%s K=%d prefix calls=%d; identity/query order=%v", mode, k, prefixCalls, ops)
		a5T117CheckArgv(t, mode, events, s.Root)
	}
}
