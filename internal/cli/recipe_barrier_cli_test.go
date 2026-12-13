package cli

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"

	"github.com/spf13/cobra"
	"github.com/tesseracode/tesserapatch/internal/recipereceipt"
	"github.com/tesseracode/tesserapatch/internal/store"
)

const rbBarrierTail = "; ordinary commands refuse while a recipe transaction lane is pending or unrecognized, and no command cleans it up; inspect it read-only with tpatch recipe recover <slug>"

// rbWorkspace is a tpatch workspace with feature demo and, when lane is
// non-empty, a #19 lane for laneSlug: "pending" holds a journal and
// "unrecognized" an unknown transaction entry.
func rbWorkspace(t *testing.T, laneSlug, lane string) string {
	t.Helper()
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	gitInitTestRepo(t, dir)
	s, err := store.Init(dir)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.AddFeature(store.AddFeatureInput{Title: "demo", Slug: "demo", Request: "demo"}); err != nil {
		t.Fatal(err)
	}
	if lane == "" {
		return dir
	}
	txn := filepath.Join(dir, filepath.FromSlash(recipereceipt.RecipeLaneRoot), laneSlug, "recipe-txn")
	if err := os.MkdirAll(txn, 0o755); err != nil {
		t.Fatal(err)
	}
	name := map[string]string{"pending": "journal.json", "unrecognized": "journal.json.tmp"}[lane]
	if err := os.WriteFile(filepath.Join(txn, name), []byte("{}"), 0o600); err != nil {
		t.Fatal(err)
	}
	return dir
}

func rbImage(t *testing.T, root string) string {
	t.Helper()
	var rows []string
	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		info, err := os.Lstat(p)
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(root, p)
		row := fmt.Sprintf("%s %v", filepath.ToSlash(rel), info.Mode())
		if info.Mode().IsRegular() {
			data, err := os.ReadFile(p)
			if err != nil {
				return err
			}
			row += fmt.Sprintf(" %q", data)
		}
		rows = append(rows, row)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	sort.Strings(rows)
	return strings.Join(rows, "\n")
}

// CLI dispatch refuses every ordinary command, on every slug, with the
// typed exit and no side effect while any #19 lane is pending or
// unrecognized (ADR-013 A7.3).
func TestRecipeBarrierCLIDispatch(t *testing.T) {
	t.Setenv("EDITOR", "false")
	t.Setenv("VISUAL", "false")
	commands := [][]string{
		{"status"},
		{"status", "demo"},
		{"verify", "demo"},
		{"verify", "--no-write", "demo"},
		{"verify", "--all"},
		{"verify", "--closure-walk-limit", "3", "demo"},
		{"apply", "demo"},
		{"implement", "demo"},
		{"doctor"},
		{"reconcile", "demo"},
		{"edit", "demo", "spec"},
		{"amend", "demo", "more"},
		{"record", "demo"},
		{"remove", "demo", "--force"},
		{"add", "another feature"},
		{"config", "set", "max_retries", "3"},
		{"session", "list"},
		{"land", "demo"},
		{"prepare", "demo"},
		{"feature", "deps", "demo"},
		{"next", "demo"},
		{"init"},
	}
	for _, lane := range []struct {
		slug, kind string
		code       recipereceipt.Code
		detail     string
	}{
		{"other", "pending", recipereceipt.CodeRecoveryRequired, ".tpatch/local/identity-receipts/other/recipe-txn holds a pending recipe transaction"},
		{"demo", "unrecognized", recipereceipt.CodeRecoveryConflict, ".tpatch/local/identity-receipts/demo/recipe-txn holds unrecognized entries"},
	} {
		dir := rbWorkspace(t, lane.slug, lane.kind)
		for _, args := range commands {
			t.Run(lane.kind+"/"+strings.Join(args, " "), func(t *testing.T) {
				full := append(append([]string{}, args...), "--path", dir)
				if args[0] == "init" {
					full = []string{"init", dir}
				}
				before := rbImage(t, dir)
				stdout, stderr, code := runCmdExit(full...)
				want := "error: " + string(lane.code) + ": " + lane.detail + rbBarrierTail + "\n"
				if code != recipereceipt.ExitPolicy || stdout != "" || stderr != want {
					t.Fatalf("exit %d\nstdout %q\nstderr %q\nwant stderr %q", code, stdout, stderr, want)
				}
				if after := rbImage(t, dir); after != before {
					t.Fatalf("refused command changed the workspace:\nbefore:\n%s\nafter:\n%s", before, after)
				}
			})
		}
	}
}

// Help, version, completion and the read-only recipe assessments are
// not gated by dispatch; neither is a directory with no workspace or
// with only a clean lane.
func TestRecipeBarrierCLIExempt(t *testing.T) {
	dir := rbWorkspace(t, "demo", "pending")
	for _, args := range [][]string{
		{"--help"},
		{"--version"},
		{"help", "status"},
		{"status", "--help"},
		{"completion", "bash"},
		{cobra.ShellCompRequestCmd, "sta"},
		{cobra.ShellCompNoDescRequestCmd, "sta"},
	} {
		t.Run(strings.Join(args, " "), func(t *testing.T) {
			full := append(append([]string{}, args...), "--path", dir)
			if args[0] == "--version" || args[0] == "--help" {
				full = args
			}
			_, stderr, code := runCmdExit(full...)
			if code != 0 || strings.Contains(stderr, "recovery-") {
				t.Fatalf("exit %d stderr %q", code, stderr)
			}
		})
	}
	for _, args := range [][]string{{"recipe", "assess", "demo", "--manual"}, {"recipe", "adopt", "demo"}} {
		t.Run(strings.Join(args, " "), func(t *testing.T) {
			full := append(append([]string{}, args...), "--path", dir)
			stdout, stderr, code := runCmdExit(full...)
			if code != recipereceipt.ExitPolicy || strings.Contains(stdout+stderr, rbBarrierTail) ||
				!strings.Contains(stdout+stderr, "recovery-required") {
				t.Fatalf("assessment must report row 2 itself: exit %d\nstdout %q\nstderr %q", code, stdout, stderr)
			}
		})
	}
	for name, d := range map[string]string{
		"no workspace": func() string {
			d, err := filepath.EvalSymlinks(t.TempDir())
			if err != nil {
				t.Fatal(err)
			}
			return d
		}(),
		"clean lane": func() string {
			d := rbWorkspace(t, "demo", "")
			if err := os.MkdirAll(filepath.Join(d, filepath.FromSlash(recipereceipt.RecipeLaneRoot), "demo", "recipe-txn"), 0o755); err != nil {
				t.Fatal(err)
			}
			return d
		}(),
	} {
		t.Run(name, func(t *testing.T) {
			_, stderr, _ := runCmdExit("status", "--path", d)
			if strings.Contains(stderr, rbBarrierTail) {
				t.Fatalf("barrier fired: %q", stderr)
			}
		})
	}
}

// Every command inherits the root dispatch hook (Cobra runs only the
// nearest persistent pre-run), and the exempt set is exactly the two
// read-only assessments that probe every lane themselves plus the
// read-only recovery inspection the barrier points at.
func TestRecipeBarrierCLIDispatchCoversTree(t *testing.T) {
	root := buildRootCmd()
	if root.PersistentPreRunE == nil || root.PersistentPreRun != nil ||
		reflect.ValueOf(root.PersistentPreRunE).Pointer() != reflect.ValueOf(recipeDispatchBarrier).Pointer() {
		t.Fatal("root does not dispatch through recipeDispatchBarrier")
	}
	if cobra.EnableTraverseRunHooks {
		t.Fatal("traverse run hooks changes which persistent pre-run applies")
	}
	var exempt []string
	var walk func(c *cobra.Command)
	walk = func(c *cobra.Command) {
		if c != root && (c.PersistentPreRun != nil || c.PersistentPreRunE != nil) {
			t.Errorf("%s shadows the dispatch barrier with its own persistent pre-run", c.CommandPath())
		}
		if _, ok := c.Annotations[barrierExemptAnnotation]; ok {
			exempt = append(exempt, c.CommandPath())
		}
		for _, sub := range c.Commands() {
			walk(sub)
		}
	}
	walk(root)
	sort.Strings(exempt)
	if want := []string{"tpatch recipe adopt", "tpatch recipe assess", "tpatch recipe recover"}; !reflect.DeepEqual(exempt, want) {
		t.Fatalf("exempt commands %v, want %v", exempt, want)
	}
}

// A --path below the workspace root is gated by the root it discovers,
// the same walk openStoreFromCmd performs.
func TestRecipeBarrierCLIDiscoversRoot(t *testing.T) {
	dir := rbWorkspace(t, "other", "pending")
	sub := filepath.Join(dir, ".tpatch", "features", "demo")
	_, stderr, code := runCmdExit("status", "demo", "--path", sub)
	if code != recipereceipt.ExitPolicy || !strings.HasPrefix(stderr, "error: recovery-required: ") || !strings.HasSuffix(stderr, rbBarrierTail+"\n") {
		t.Fatalf("exit %d stderr %q", code, stderr)
	}
}

func TestRecipeBarrierExitMapping(t *testing.T) {
	for _, exit := range []int{recipereceipt.ExitIO, recipereceipt.ExitPolicy} {
		err := fmt.Errorf("wrapped: %w", &recipereceipt.BarrierError{Refusal: &recipereceipt.Refusal{Code: recipereceipt.CodeWorkspaceUnsafe, Exit: exit}})
		if got := exitCodeFor(err); got != exit {
			t.Fatalf("exit %d mapped to %d", exit, got)
		}
	}
}
