package workflow

// A5-T76: inherited pathspec modes. ICASE/GLOB conflict with D49's
// literal-mode query (exit 128) and refuse query-failed — never
// repository selection, never a latch, never read as empty. NOGLOB is
// compatible and explains.

import (
	"strings"
	"testing"
)

func TestA5ClosureRowsPathspecModes(t *testing.T) {
	for _, env := range []string{"GIT_ICASE_PATHSPECS", "GIT_GLOB_PATHSPECS"} {
		env := env
		t.Run("A5-T76/"+strings.ToLower(env)+"-query-failed", func(t *testing.T) {
			fx, slug := a5OneExplained(t)
			oldHook := a3RunStateHook
			defer func() { a3RunStateHook = oldHook }()
			var st *a3RunState
			a3RunStateHook = func(s *a3RunState) { st = s }
			t.Setenv(env, "1")
			r := fx.verify(slug)
			a5RequireRefused(t, r, "provider", "query-failed")
			v7 := checkByID(t, r, CheckRecipeReplayClean)
			if !strings.Contains(v7.Remediation, "128") {
				t.Fatalf("query-failed does not carry Git's exit 128:\n%s", v7.Remediation)
			}
			if strings.Contains(v7.Remediation, "repository-selection") {
				t.Fatalf("pathspec mode read as repository selection:\n%s", v7.Remediation)
			}
			if st == nil || st.latch != nil {
				t.Fatalf("a conflicting-mode query latched or never ran: %+v", st)
			}
		})
	}
	t.Run("A5-T76/noglob-explains", func(t *testing.T) {
		fx, slug := a5OneExplained(t)
		t.Setenv("GIT_NOGLOB_PATHSPECS", "1")
		a5RequireExplained(t, fx.verify(slug), "provider", 1, "upgrade@"+fx.iLanding)
	})
	t.Run("A5-T76/noglob-colon-still-non-canonical", func(t *testing.T) {
		t.Setenv("GIT_NOGLOB_PATHSPECS", "1")
		ref := a3LexicalCheck([]a3PathTuple{{slug: "m", kind: "patch", path: ":cfg"}})
		if ref == nil || ref.token != a3TokNonCanonicalPath {
			t.Fatalf("leading ':' under NOGLOB: %+v, want non-canonical-path", ref)
		}
	})
}
