package workflow

// A5-T59: D47's config-selection probe over every config channel.
// Selection keys refuse repository-selection naming keys only (never
// values); probe failures are query-failed; the pin and local core.bare
// controls admit.

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestA5ClosureRowsSelectionConfig(t *testing.T) {
	const secret = "a5-secret-value"
	cfgFile := func(t *testing.T, body string) string {
		p := filepath.Join(a5CanonicalDir(t), "cfg")
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
		return p
	}
	repo := func(t *testing.T) string {
		d := a5CanonicalDir(t)
		gitInitVerifyTest(t, d)
		// Local core.bare=false (written by git init) is the local control.
		if got := mustGit(t, d, "config", "--local", "core.bare"); got != "false" {
			t.Fatalf("precondition: local core.bare = %q", got)
		}
		return d
	}
	count := func(t *testing.T, kv ...string) {
		t.Setenv("GIT_CONFIG_COUNT", itoa(len(kv)/2))
		for i := 0; i+1 < len(kv); i += 2 {
			t.Setenv("GIT_CONFIG_KEY_"+itoa(i/2), kv[i])
			t.Setenv("GIT_CONFIG_VALUE_"+itoa(i/2), kv[i+1])
		}
	}
	refuses := func(t *testing.T, dir string, keys string) {
		t.Helper()
		ref := a3AdmitContext(dir, "root")
		want := "unsupported Git repository selection: " + keys + "; historical closure was not attempted; re-run verify with ordinary repository discovery and without these overrides"
		if ref == nil || ref.token != a3TokRepositorySelection || ref.detail != want {
			t.Fatalf("got %+v, want repository-selection %q", ref, want)
		}
		if strings.Contains(ref.detail, secret) {
			t.Fatalf("raw value disclosed: %s", ref.detail)
		}
	}
	t.Run("A5-T59/pin-and-local-control", func(t *testing.T) {
		d := repo(t)
		count(t, "gc.auto", "0", "gc.autoDetach", "false", "maintenance.auto", "false", "core.fsmonitor", "false")
		if ref := a3AdmitContext(d, "root"); ref != nil {
			t.Fatalf("pin/local control refused: %+v", ref)
		}
	})
	t.Run("A5-T59/count-core-worktree", func(t *testing.T) {
		d := repo(t)
		count(t, "core.worktree", secret)
		refuses(t, d, "core.worktree")
	})
	t.Run("A5-T59/count-core-worktree-empty", func(t *testing.T) {
		d := repo(t)
		count(t, "core.worktree", "")
		refuses(t, d, "core.worktree")
	})
	t.Run("A5-T59/count-core-bare", func(t *testing.T) {
		d := repo(t)
		count(t, "core.bare", "false")
		refuses(t, d, "core.bare")
	})
	t.Run("A5-T59/parameters-core-bare", func(t *testing.T) {
		d := repo(t)
		t.Setenv("GIT_CONFIG_PARAMETERS", "'core.bare'='false'")
		refuses(t, d, "core.bare")
	})
	t.Run("A5-T59/parameters-both-empty", func(t *testing.T) {
		d := repo(t)
		t.Setenv("GIT_CONFIG_PARAMETERS", "'core.worktree'='' 'core.bare'=''")
		refuses(t, d, "core.bare, core.worktree")
	})
	t.Run("A5-T59/global-core-bare", func(t *testing.T) {
		d := repo(t)
		t.Setenv("GIT_CONFIG_GLOBAL", cfgFile(t, "[core]\n\tbare = false\n"))
		refuses(t, d, "core.bare")
	})
	t.Run("A5-T59/system-core-worktree", func(t *testing.T) {
		d := repo(t)
		t.Setenv("GIT_CONFIG_SYSTEM", cfgFile(t, "[core]\n\tworktree = "+secret+"\n"))
		refuses(t, d, "core.worktree")
	})
	t.Run("A5-T59/malformed-parameters", func(t *testing.T) {
		d := repo(t)
		t.Setenv("GIT_CONFIG_PARAMETERS", "bogus")
		ref := a3AdmitContext(d, "root")
		if ref == nil || ref.token != a3TokQueryFailed || ref.detail != "config-names@root" {
			t.Fatalf("malformed config: got %+v, want query-failed", ref)
		}
	})
	t.Run("A5-T59/execution-failure", func(t *testing.T) {
		d := filepath.Join(a5CanonicalDir(t), "missing")
		ref := a3AdmitContext(d, "root")
		if ref == nil || ref.token != a3TokQueryFailed || ref.detail != "config-names@root" {
			t.Fatalf("exec failure: got %+v, want query-failed", ref)
		}
	})
}
