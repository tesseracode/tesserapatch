package workflow

// A5-T67 (partial; ADR-013 Amendment 5 D47/D54): a stable absolute
// GLOBAL conditional include `gitdir:**/worktrees/**` that selects
// core.worktree only in the linked shadow worktree. The root context is
// clean; the shadow's own admission refuses `repository-selection`, never
// a D46 skip, and no raw include path, condition or value is disclosed.
// A shadow-only malformed include breaks released shadow allocation
// first; an injected shadow-only config query failure refuses
// `query-failed`.
// Controls: a conditional include carrying only gc/identity keys, and an
// unconditional harmless include, still explain (the four gc/maintenance
// injection keys are always present through testutil's gitpin).
//
// Not covered here: the context-key shim (pathname reuse with a new
// allocation), the ordinary cached child pass supporting an A3 parent and
// the shadow-only change after child finalize; they need nested A3.

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestA5T67ShadowOnlyConditionalInclude(t *testing.T) {
	write := func(t *testing.T, name, body string) string {
		t.Helper()
		p := filepath.Join(a5CanonicalDir(t), name)
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
		return filepath.ToSlash(p)
	}
	global := func(t *testing.T, include string) {
		t.Helper()
		t.Setenv("GIT_CONFIG_GLOBAL", filepath.FromSlash(write(t, "global.cfg",
			"[includeIf \"gitdir:**/worktrees/**\"]\n\tpath = "+include+"\n")))
	}
	noLeak := func(t *testing.T, r *VerifyReport, secrets ...string) {
		t.Helper()
		blob, _ := json.Marshal(r)
		for _, s := range append(secrets, "gitdir:", "includeIf") {
			if strings.Contains(string(blob), s) {
				t.Fatalf("report discloses %q:\n%s", s, blob)
			}
		}
	}

	t.Run("A5-T67/shadow-core-worktree-refuses-repository-selection", func(t *testing.T) {
		fx, slug := a5OneExplained(t)
		elsewhere := write(t, "unused-marker", "")
		scratch := filepath.ToSlash(filepath.Join(filepath.Dir(filepath.FromSlash(elsewhere)), "t67-elsewhere"))
		if err := os.MkdirAll(filepath.FromSlash(scratch), 0o755); err != nil {
			t.Fatal(err)
		}
		inc := write(t, "t67-inc.cfg", "[core]\n\tworktree = "+scratch+"\n")
		global(t, inc)
		// The root context does not match the condition.
		if ref := a3AdmitContext(fx.root, "root"); ref != nil {
			t.Fatalf("root context refused: %+v", ref)
		}
		r := fx.verify(slug)
		if r.ExitCode == 0 || len(r.ClosureExplanations) != 0 {
			t.Fatalf("shadow-only core.worktree passed: exit=%d closure=%+v", r.ExitCode, r.ClosureExplanations)
		}
		a5RequireRefused(t, r, "provider", a3TokRepositorySelection)
		v7 := checkByID(t, r, CheckRecipeReplayClean).Remediation
		if !strings.Contains(v7, "core.worktree") {
			t.Fatalf("refusal does not name core.worktree: %s", v7)
		}
		noLeak(t, r, inc, scratch)
	})
	t.Run("A5-T67/shadow-malformed-include-fails-released-allocation", func(t *testing.T) {
		// A malformed shadow-only include already breaks `git worktree
		// add`: released verify's allocation failure stands (its text is
		// released behavior) and A3 adds nothing.
		fx, slug := a5OneExplained(t)
		global(t, write(t, "t67-bad.cfg", "[core\n"))
		if ref := a3AdmitContext(fx.root, "root"); ref != nil {
			t.Fatalf("root context refused: %+v", ref)
		}
		r := fx.verify(slug)
		if r.ExitCode == 0 || len(r.ClosureExplanations) != 0 {
			t.Fatalf("a broken shadow passed: exit=%d closure=%+v", r.ExitCode, r.ClosureExplanations)
		}
		blob, _ := json.Marshal(r)
		for _, bad := range []string{AdvisoryExplainedByRecordedLandings, "Amendment 5", "historical closure"} {
			if strings.Contains(string(blob), bad) {
				t.Fatalf("A3 text on a released allocation failure (%q):\n%s", bad, blob)
			}
		}
		if !strings.Contains(string(blob), "cannot allocate shadow worktree") {
			t.Fatalf("not the released allocation failure:\n%s", blob)
		}
	})
	t.Run("A5-T67/shadow-only-config-query-failure-query-failed", func(t *testing.T) {
		// Injected: the config-names query fails only in the shadow's
		// context (root clean); never a D46 skip or an explanation.
		fx, slug := a5OneExplained(t)
		skipWithoutPOSIXGitShim(t)
		realGit := mustLookGit(t)
		dir := t.TempDir()
		script := "#!/bin/sh\ncase \"$(pwd -P)\" in */.tpatch/shadow/*) case \"$*\" in *--show-scope*) echo injected >&2; exit 2;; esac;; esac\nexec " + realGit + " \"$@\"\n"
		if err := os.WriteFile(filepath.Join(dir, "git"), []byte(script), 0o755); err != nil {
			t.Fatal(err)
		}
		t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
		if ref := a3AdmitContext(fx.root, "root"); ref != nil {
			t.Fatalf("root context refused: %+v", ref)
		}
		r := fx.verify(slug)
		if r.ExitCode == 0 || len(r.ClosureExplanations) != 0 {
			t.Fatalf("a failed shadow query passed: exit=%d closure=%+v", r.ExitCode, r.ClosureExplanations)
		}
		a5RequireRefused(t, r, "provider", a3TokQueryFailed)
		if v7 := checkByID(t, r, CheckRecipeReplayClean).Remediation; strings.Contains(v7, "@root") {
			t.Fatalf("the shadow failure was attributed to the root context: %s", v7)
		}
	})
	t.Run("A5-T67/conditional-gc-identity-control-explains", func(t *testing.T) {
		fx, slug := a5OneExplained(t)
		global(t, write(t, "t67-gc.cfg", "[gc]\n\tauto = 0\n[user]\n\tname = T67\n\temail = t67@example.invalid\n"))
		a5RequireExplained(t, fx.verify(slug), "provider", 1, "upgrade@"+fx.iLanding)
	})
	t.Run("A5-T67/unconditional-harmless-include-control-explains", func(t *testing.T) {
		fx, slug := a5OneExplained(t)
		inc := write(t, "t67-harmless.cfg", "[gc]\n\tauto = 0\n")
		t.Setenv("GIT_CONFIG_GLOBAL", filepath.FromSlash(write(t, "global.cfg", "[include]\n\tpath = "+inc+"\n")))
		a5RequireExplained(t, fx.verify(slug), "provider", 1, "upgrade@"+fx.iLanding)
	})
}
