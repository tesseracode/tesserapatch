package workflow

import (
	"encoding/json"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/tesseracode/tesserapatch/internal/recipereceipt"
	"github.com/tesseracode/tesserapatch/internal/store"
)

// TestRecipeReceiptSimulatorMatchesExecutor pins GH #19's literal proof
// simulator (internal/recipereceipt) to the released recipe executor:
// for each recipe, executing it over a worktree equal to B must leave
// exactly B plus the simulator's overlay, and an execute failure must be
// the simulator's proof-failed. Gates here are omitted or consistent
// with B; the simulator's stricter literal-gate policy is tested in its
// own package. A path the simulator's domain refuses as unsafe must
// also be one the executor cannot complete.
func TestRecipeReceiptSimulatorMatchesExecutor(t *testing.T) {
	scrubParityGitEnv(t)
	type file struct {
		body string
		mode os.FileMode
	}
	base := map[string]file{
		"a.txt":     {"one one\n", 0o644},
		"dir/b.txt": {"b", 0o644},
		"exec.sh":   {"x", 0o755},
		"crlf.txt":  {"l1\r\nl2\r\n", 0o644},
	}
	wf := func(path, content string, gate ...string) RecipeOperation {
		o := RecipeOperation{Type: "write-file", Path: path, Content: content}
		if len(gate) == 1 {
			o.PreimageHash = ptr(gate[0])
		}
		return o
	}
	app := func(path, content string) RecipeOperation {
		return RecipeOperation{Type: "append-file", Path: path, Content: content}
	}
	rep := func(path, search, replace string) RecipeOperation {
		return RecipeOperation{Type: "replace-in-file", Path: path, Search: search, Replace: replace}
	}
	dir := func(path string) RecipeOperation { return RecipeOperation{Type: "ensure-directory", Path: path} }

	cases := []struct {
		name   string
		ops    []RecipeOperation
		fail   bool
		unsafe bool
	}{
		{name: "write creates parents", ops: []RecipeOperation{wf("x/y/z.txt", "z")}},
		{name: "replace first occurrence", ops: []RecipeOperation{rep("a.txt", "one", "two")}},
		{name: "replacement contains search", ops: []RecipeOperation{rep("a.txt", "one", "one one"), rep("a.txt", "one one one", "3")}},
		{name: "append existing", ops: []RecipeOperation{app("dir/b.txt", "+")}},
		{name: "ensure new and existing", ops: []RecipeOperation{dir("n/m"), dir("dir"), wf("n/m/f", "f")}},
		{name: "exec mode survives", ops: []RecipeOperation{wf("exec.sh", "y"), rep("exec.sh", "y", "z"), app("exec.sh", "!")}},
		{name: "R8 ordered write then replace", ops: []RecipeOperation{wf("nested/new.txt", "one", ""), rep("nested/new.txt", "one", "two")}},
		{name: "new file chain", ops: []RecipeOperation{wf("c.txt", "1"), app("c.txt", "2"), rep("c.txt", "12", "3"), app("c.txt", "")}},
		{name: "empty write", ops: []RecipeOperation{wf("a.txt", "")}},
		{name: "CRLF bytes", ops: []RecipeOperation{rep("crlf.txt", "\r\nl2", "\nl2"), app("crlf.txt", "\r\n")}},
		{name: "gated overwrite", ops: []RecipeOperation{wf("a.txt", "new", hashOf([]byte("one one\n"))), wf("dir/c.txt", "c", "")}},
		{name: "append missing", ops: []RecipeOperation{app("nope.txt", "x")}, fail: true},
		{name: "append missing parent", ops: []RecipeOperation{app("q/r.txt", "x")}, fail: true},
		{name: "replace not found", ops: []RecipeOperation{rep("a.txt", "zzz", "y")}, fail: true},
		{name: "replace missing", ops: []RecipeOperation{rep("q/r.txt", "a", "b")}, fail: true},
		{name: "write onto directory", ops: []RecipeOperation{wf("dir", "x")}, fail: true},
		{name: "write below file", ops: []RecipeOperation{wf("a.txt/x", "x")}, fail: true},
		{name: "ensure over file", ops: []RecipeOperation{dir("a.txt")}, fail: true},
		{name: "R8 without the write", ops: []RecipeOperation{rep("nested/new.txt", "one", "two")}, fail: true},
		{name: "later op fails", ops: []RecipeOperation{wf("ok.txt", "1"), rep("ok.txt", "2", "3")}, fail: true},
		// F7: the component bound matches what the executor can create.
		{name: "255-byte basename", ops: []RecipeOperation{wf("x/"+strings.Repeat("a", recipereceipt.MaxPathComponentBytes), "z")}},
		{name: "256-byte basename", ops: []RecipeOperation{wf("x/"+strings.Repeat("a", recipereceipt.MaxPathComponentBytes+1), "z")}, unsafe: true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			root := t.TempDir()
			for rel, f := range base {
				writeRepoFileMode(t, root, rel, f.body, f.mode)
			}
			head := parityGitCommit(t, root)
			recipe := ApplyRecipe{Feature: "demo", Operations: c.ops}
			raw, err := json.MarshalIndent(recipe, "", "  ")
			if err != nil {
				t.Fatal(err)
			}

			// This test pins simulator/executor parity, not the refusal
			// ladder: it validates the recipe first so that path-unsafe
			// cases need no repository. Production callers follow the
			// documented order, OpenRepo (row 2) before ValidateRecipe.
			validated, err := recipereceipt.ValidateRecipe(raw, "demo", recipereceipt.Prerequisites{}, nil)
			if c.unsafe {
				if recipereceipt.CodeOf(err) != recipereceipt.CodePathUnsafe {
					t.Fatalf("want path-unsafe, got %v", err)
				}
				s, err := store.Init(root)
				if err != nil {
					t.Fatal(err)
				}
				if result := ExecuteRecipe(s, recipe.Feature, recipe); result.Success {
					t.Fatalf("executor completed a path the simulator refuses: %+v", result)
				}
				return
			}
			if err != nil {
				t.Fatalf("released serializer output must validate: %v", err)
			}
			repo, err := recipereceipt.OpenRepo(root)
			if err != nil {
				t.Fatal(err)
			}
			vb, err := repo.ValidateBase(validated, head, head)
			if err != nil {
				t.Fatal(err)
			}
			proof, proofErr := vb.Prove()

			s, err := store.Init(root)
			if err != nil {
				t.Fatal(err)
			}
			result := ExecuteRecipe(s, recipe.Feature, recipe)

			if c.fail {
				if result.Success {
					t.Fatalf("executor succeeded: %+v", result)
				}
				if recipereceipt.CodeOf(proofErr) != recipereceipt.CodeProofFailed {
					t.Fatalf("simulator: want proof-failed, got %v", proofErr)
				}
				return
			}
			if !result.Success {
				t.Fatalf("executor failed: %v", result.Errors)
			}
			if proofErr != nil {
				t.Fatalf("simulator: %v", proofErr)
			}

			want := map[string]string{}
			for rel, f := range base {
				for d := filepath.Dir(filepath.FromSlash(rel)); d != "."; d = filepath.Dir(d) {
					want[filepath.ToSlash(d)] = "dir"
				}
				want[rel] = parityGitMode(f.mode&0o111 != 0) + ":" + f.body
			}
			for _, e := range proof.Final {
				if e.Dir {
					want[e.Path] = "dir"
				} else {
					want[e.Path] = parityGitMode(e.GitMode == "100755") + ":" + string(e.Content)
				}
			}
			got := worktreeImage(t, root)
			if len(got) != len(want) {
				t.Fatalf("worktree\n got %q\nwant %q", got, want)
			}
			for p, v := range want {
				if got[p] != v {
					t.Fatalf("%s: executor %q, simulator %q", p, got[p], v)
				}
			}
		})
	}
}

func writeRepoFileMode(t *testing.T, root, rel, body string, mode os.FileMode) {
	t.Helper()
	p := filepath.Join(root, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(body), mode); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(p, mode); err != nil {
		t.Fatal(err)
	}
}

// parityGitMode is the mode Git records for a file the executor left behind.
// Windows has no exec bit, so there the executor's view and B's can only
// be compared on content.
func parityGitMode(execBit bool) string {
	if execBit && runtime.GOOS != "windows" {
		return "100755"
	}
	return "100644"
}

// scrubParityGitEnv unsets every GIT_* variable for the test's duration
// (restored at cleanup), keeping the comparison hermetic: a harness may
// export repository selectors that recipereceipt.OpenRepo refuses
// (A7.2 step 5) or configuration injection that it strips (OL-D68).
func scrubParityGitEnv(t *testing.T) {
	t.Helper()
	for _, e := range os.Environ() {
		name, value, _ := strings.Cut(e, "=")
		if strings.HasPrefix(strings.ToUpper(name), "GIT_") {
			t.Setenv(name, value)
			if err := os.Unsetenv(name); err != nil {
				t.Fatal(err)
			}
		}
	}
}

// parityGitEnv is the fixture writer's environment: no inherited GIT_*
// selector, plus TestMain's auto-maintenance pins.
func parityGitEnv() []string {
	var env []string
	for _, e := range os.Environ() {
		if !strings.HasPrefix(strings.ToUpper(e), "GIT_") {
			env = append(env, e)
		}
	}
	return append(env, "GIT_CONFIG_GLOBAL="+os.DevNull, "GIT_CONFIG_NOSYSTEM=1",
		"GIT_CONFIG_COUNT=2", "GIT_CONFIG_KEY_0=gc.auto", "GIT_CONFIG_VALUE_0=0",
		"GIT_CONFIG_KEY_1=maintenance.auto", "GIT_CONFIG_VALUE_1=false",
		"GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@example.com", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@example.com")
}

func parityGitCommit(t *testing.T, root string) string {
	t.Helper()
	run := func(args ...string) string {
		cmd := exec.Command("git", args...)
		cmd.Dir = root
		cmd.Env = parityGitEnv()
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
		return strings.TrimSpace(string(out))
	}
	run("init", "-q")
	run("add", "-A")
	run("update-index", "--chmod=+x", "--", "exec.sh")
	run("commit", "-q", "-m", "base")
	return run("rev-parse", "HEAD")
}

// worktreeImage maps every path outside .git and .tpatch to "dir" or
// "<git mode>:<bytes>".
func worktreeImage(t *testing.T, root string) map[string]string {
	t.Helper()
	out := map[string]string{}
	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(root, p)
		rel = filepath.ToSlash(rel)
		if rel == "." {
			return nil
		}
		if rel == ".git" || rel == ".tpatch" {
			return filepath.SkipDir
		}
		if d.IsDir() {
			out[rel] = "dir"
			return nil
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		if !info.Mode().IsRegular() {
			t.Fatalf("%s is not a regular file", rel)
		}
		data, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		out[rel] = parityGitMode(info.Mode()&0o111 != 0) + ":" + string(data)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}
