package workflow

// A5-T131 triggered capture sensitivity: an earlier evidence-none member
// creates a base-tree-absent path in the shadow before the later
// member's D46 trigger. W1 was saved before any replay, so its absence
// admits the legitimate creation; a faulted dependency-prefix read
// refuses execution-inconclusive at the consuming gate (G1).

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tesseracode/tesserapatch/internal/gitutil"
)

const a5T131Path = "gen/early.go"

// a5T131Fixture: early (evidence none: artifacts recorded, content never
// committed) and provider (landed, explained by upgrade) are client's
// hard parents; early sorts before provider.
func a5T131Fixture(t *testing.T) *a5Fixture {
	fx := newA5Fixture(t)
	fx.upgrade()
	fx.feature("early")
	full := filepath.Join(fx.root, filepath.FromSlash(a5T131Path))
	mustWriteFile(t, full, "early\n")
	patch, err := gitutil.CapturePatchScoped(fx.root, []string{a5T131Path})
	if err != nil || strings.TrimSpace(patch) == "" {
		t.Fatalf("capture early: %v", err)
	}
	if err := fx.s.WriteArtifact("early", "post-apply.patch", patch); err != nil {
		t.Fatal(err)
	}
	if err := fx.s.WriteArtifact("early", "apply-recipe.json", mustJSON(t, ApplyRecipe{Feature: "early", Operations: []RecipeOperation{
		{Type: "write-file", Path: a5T131Path, Content: "early\n"},
	}})); err != nil {
		t.Fatal(err)
	}
	st, err := fx.s.LoadFeatureStatus("early")
	if err != nil {
		t.Fatal(err)
	}
	st.Apply.BaseCommit = gitHeadOf(t, fx.root)
	st.Apply.HasPatch = true
	if err := fx.s.SaveFeatureStatus(st); err != nil {
		t.Fatal(err)
	}
	if err := os.RemoveAll(filepath.Join(fx.root, "gen")); err != nil {
		t.Fatal(err)
	}
	mustGit(t, fx.root, "add", "-A")
	mustGit(t, fx.root, "commit", "-q", "-m", "record early (not landed)")
	fx.feature("client", "early", "provider")
	fx.fLanding = fx.land("client", a5Client, a5Body("CLIENT"), true)
	return fx
}

func a5T131(arm string) func(*testing.T, a5Leaf) {
	return func(t *testing.T, _ a5Leaf) {
		oldMeta, oldHook := a3NewRootMeta, a3RunStateHook
		defer func() { a3NewRootMeta, a3RunStateHook = oldMeta, oldHook }()
		var st *a3RunState
		a3RunStateHook = func(s *a3RunState) { st = s }
		var m *a5ScriptMeta
		var reads []string
		a3NewRootMeta = func() rootMeta {
			m = &a5ScriptMeta{inner: oldMeta()}
			// The adapter sees native separators; compare in slash form.
			m.onDep = func(rel string) { reads = append(reads, filepath.ToSlash(rel)) }
			if arm == "faulted-prefix" {
				m.onDepClass = func(rel, c string) string {
					if filepath.ToSlash(rel) == "gen" {
						return "inconclusive"
					}
					return c
				}
			}
			return m
		}
		fx := a5T131Fixture(t)
		r := fx.verify("client")
		if st == nil || m == nil {
			t.Fatal("A3 not reached")
		}
		if m.opens != m.closes {
			t.Fatalf("opens %d closes %d", m.opens, m.closes)
		}
		if st.latch != nil {
			t.Fatalf("latched: %v", st.latch)
		}
		// W1 (before any replay) reads the prefix gen, never the child
		// that early's replay later creates.
		w1 := reads
		if len(w1) > 4 {
			w1 = w1[:4]
		}
		if strings.Join(w1, ",") != "product,product/client.txt,gen,product/provider.txt" {
			t.Fatalf("W1 dependency reads %v", reads)
		}
		switch arm {
		case "legitimate-creation":
			// Walked: upgrade's landing and the early record commit.
			a5RequireExplained(t, r, "provider", 2, "upgrade@"+fx.iLanding)
			if r.Baseline == nil {
				t.Fatal("no baseline")
			}
		case "faulted-prefix":
			tp := a3PathTuple{slug: "early", kind: "patch", path: a5T131Path}
			want := `execution-inconclusive: ` + a3LexDetail(tp) + ` in shadow-base@W1; prefix "gen"; found inconclusive`
			a5RequireRefusedNaming(t, r, "provider", a3TokPathAliasHazard, want)
		}
	}
}

// a5T131Helper is A5-E21's helper-level measurement: an earlier replay
// creates gen/fresh.go in the real shadow. Saved W1 (captured before the
// replay) admits; the late-capture mutation (W1 after the replay)
// refuses execution-present.
func a5T131Helper(late bool) func(*testing.T, a5Leaf) {
	return func(t *testing.T, _ a5Leaf) {
		n := newA5Nat(t, false)
		a := n.alloc()
		replay := func() {
			mustWriteFile(t, filepath.Join(a.path, "gen", "fresh.go"), "fresh\n")
		}
		var ph *a3PhaseRecord
		if late {
			replay()
			ph = n.ctx.a3CaptureW1(a, a5T99Prefixes)
		} else {
			ph = n.ctx.a3CaptureW1(a, a5T99Prefixes)
			replay()
		}
		ref := a3Interpret(ph, a5T99Exp, []a3PathTuple{a5T99Tuple}, "shadow-base")
		if !late {
			a5WantAdmit(t, ref)
			return
		}
		want := `A3 requires physical evidence for dependency paths: execution-present: ` + a3LexDetail(a5T99Tuple) + ` in shadow-base@W1; prefix "gen"; found dir`
		if ref == nil || ref.token != a3TokPathAliasHazard || ref.detail != want {
			t.Fatalf("late capture: got %+v, want %q", ref, want)
		}
	}
}

func a5T131Leaves(add a5Register) {
	add("A5-T131/legitimate-creation", a5Bind1(a5T131, "legitimate-creation"))
	add("A5-T131/helper/saved-w1-admits", a5Bind1(a5T131Helper, false))
	add("A5-T131/helper/late-capture-mutation", a5Bind1(a5T131Helper, true))
	add("A5-T131/injected/faulted-prefix", a5Bind1(a5T131, "faulted-prefix"))
}
