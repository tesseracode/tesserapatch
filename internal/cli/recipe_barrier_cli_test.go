package cli

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"sort"
	"strings"
	"testing"

	"github.com/spf13/cobra"
	"github.com/tesseracode/tesserapatch/internal/recipereceipt"
	"github.com/tesseracode/tesserapatch/internal/store"
	"github.com/tesseracode/tesserapatch/internal/workflow"
)

const rbBarrierTail = "; ordinary commands refuse while a receipt lane is pending or unrecognized; inspect read-only with tpatch recipe recover <slug>, preserve every entry for its kind-specific recovery, and never remove a lane by name"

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
		{"verify", "--closure-walk-limit", "3", "--no-write", "demo"},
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
		{"other", "pending", recipereceipt.CodeRecoveryRequired, ".tpatch/local/identity-receipts/other/recipe-txn holds journal.json, so a recipe transaction may be pending (not decoded)"},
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
				refusal := string(lane.code) + ": " + lane.detail
				if !rbNativeLanes(t) {
					refusal = rbPortableRefusal
				}
				want := "error: " + refusal + rbBarrierTail + "\n"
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
	// On a qualified host the assessments report row 2 themselves; on any
	// other host they refuse before discovery, and the dispatch barrier
	// is not what refuses them on either.
	for _, args := range [][]string{{"recipe", "assess", "demo", "--manual"}, {"recipe", "adopt", "demo"}} {
		t.Run(strings.Join(args, " "), func(t *testing.T) {
			full := append(append([]string{}, args...), "--path", dir)
			stdout, stderr, code := runCmdExit(full...)
			out := stdout + stderr
			if code != recipereceipt.ExitPolicy || strings.Contains(out, rbBarrierTail) {
				t.Fatalf("exit %d\nstdout %q\nstderr %q", code, stdout, stderr)
			}
			if rbAssessHost(t) {
				if !strings.Contains(out, "recovery-required") {
					t.Fatalf("assessment must report row 2 itself:\nstdout %q\nstderr %q", stdout, stderr)
				}
			} else if !strings.Contains(out, "workspace-unsafe") ||
				!strings.Contains(out, "this host's native snapshot is not qualified for assessment") ||
				strings.Contains(out, "recovery-") {
				t.Fatalf("unqualified host must refuse before discovery:\nstdout %q\nstderr %q", stdout, stderr)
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
			_, stderr, code := runCmdExit("status", "--path", d)
			if name == "clean lane" && !rbNativeLanes(t) {
				// An unqualified host cannot read a present lane root.
				if code != recipereceipt.ExitPolicy || stderr != "error: "+rbPortableRefusal+rbBarrierTail+"\n" {
					t.Fatalf("exit %d stderr %q", code, stderr)
				}
				return
			}
			if strings.Contains(stderr, rbBarrierTail) {
				t.Fatalf("barrier fired: %q", stderr)
			}
		})
	}
}

// Every command inherits the root dispatch hook (Cobra runs only the
// nearest persistent pre-run), and the exempt set is exactly the two
// read-only assessments that probe every lane themselves, the read-only
// recovery inspection the barrier points at, and the two global
// Copilot auth commands that never open a workspace.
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
	if want := []string{
		"tpatch provider copilot-login", "tpatch provider copilot-logout",
		"tpatch recipe adopt", "tpatch recipe assess", "tpatch recipe recover",
	}; !reflect.DeepEqual(exempt, want) {
		t.Fatalf("exempt commands %v, want %v", exempt, want)
	}
}

// Copilot login and logout touch only the global config and auth file,
// so a workspace the barrier refuses (a pending or unrecognized lane, or
// a .tpatch/local that is not a directory) neither blocks them nor
// changes under them, while their workspace-reading sibling stays gated.
func TestRecipeBarrierCLIGlobalAuthExempt(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	auth := filepath.Join(t.TempDir(), "copilot-auth.json")
	t.Setenv("TPATCH_COPILOT_AUTH_FILE", auth)
	localFile := rbWorkspace(t, "demo", "")
	local := filepath.Join(localFile, ".tpatch", "local")
	if err := os.RemoveAll(local); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(local, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	for name, dir := range map[string]string{
		"pending":       rbWorkspace(t, "other", "pending"),
		"unrecognized":  rbWorkspace(t, "other", "unrecognized"),
		"local not dir": localFile,
	} {
		t.Run(name, func(t *testing.T) {
			before := rbImage(t, dir)
			_, stderr, code := runCmdExit("provider", "check", "--path", dir)
			if code == 0 || !strings.HasSuffix(stderr, rbBarrierTail+"\n") {
				t.Fatalf("control: provider check exit %d stderr %q", code, stderr)
			}
			if err := os.WriteFile(auth, []byte("{}"), 0o600); err != nil {
				t.Fatal(err)
			}
			stdout, stderr, code := runCmdExit("provider", "copilot-logout", "--path", dir)
			if code != 0 || stdout != "Copilot auth removed.\n" || stderr != "" {
				t.Fatalf("logout exit %d stdout %q stderr %q", code, stdout, stderr)
			}
			if _, err := os.Lstat(auth); !os.IsNotExist(err) {
				t.Fatalf("logout left the auth file: %v", err)
			}
			stdout, stderr, code = runCmdExit("provider", "copilot-login", "--path", dir)
			if code != 1 || stdout != copilotNativeOptInPrompt() || stderr != "error: copilot-native opt-in required\n" {
				t.Fatalf("login exit %d stdout %q stderr %q", code, stdout, stderr)
			}
			if after := rbImage(t, dir); after != before {
				t.Fatalf("auth commands changed the workspace:\nbefore:\n%s\nafter:\n%s", before, after)
			}
		})
	}
}

// A --path below the workspace root is gated by the root it discovers,
// the same walk openStoreFromCmd performs.
func TestRecipeBarrierCLIDiscoversRoot(t *testing.T) {
	dir := rbWorkspace(t, "other", "pending")
	sub := filepath.Join(dir, ".tpatch", "features", "demo")
	_, stderr, code := runCmdExit("status", "demo", "--path", sub)
	prefix := "error: recovery-required: "
	if !rbNativeLanes(t) {
		prefix = "error: " + rbPortableRefusal
	}
	if code != recipereceipt.ExitPolicy || !strings.HasPrefix(stderr, prefix) || !strings.HasSuffix(stderr, rbBarrierTail+"\n") {
		t.Fatalf("exit %d stderr %q", code, stderr)
	}
}

// A verify invocation that could not read the workspace refuses under
// its released diagnostic ahead of the barrier, on any host, with no
// output, no Git and no change (Amendment 6 D61/D63); the barrier gates
// the otherwise valid calls (TestRecipeBarrierCLIDispatch).
func TestRecipeBarrierCLIVerifyInvocationFirst(t *testing.T) {
	start := "--closure-start=demo=" + a6OID40
	dirs := map[string]string{}
	for _, kind := range []string{"pending", "unrecognized"} {
		dirs[kind] = rbWorkspace(t, "other", kind)
	}
	count := a6GitCounter(t)
	for _, kind := range []string{"pending", "unrecognized"} {
		dir := dirs[kind]
		for _, tc := range []struct {
			msg  string
			args []string
		}{
			{"verify --all takes no slug argument", []string{"--all", start, "demo"}},
			{"verify requires exactly one slug (or pass --all)", []string{start}},
			{"verify requires exactly one slug (or pass --all)", []string{"demo", "other"}},
			{workflow.ClosureStartWithAllMessage, []string{"--all", "--no-write", start}},
			{workflow.ClosureNoWriteMessage, []string{"--closure-walk-limit", "3", "demo"}},
			{workflow.ClosureNoWriteMessage, []string{start, "demo"}},
			{workflow.ClosureNoWriteMessage, []string{"--all", "--closure-allow-upstream-merged=false"}},
		} {
			t.Run(kind+"/"+strings.Join(tc.args, " "), func(t *testing.T) {
				before := rbImage(t, dir)
				a6Exit2(t, count, tc.msg, append([]string{"verify", "--path", dir}, tc.args...)...)
				if after := rbImage(t, dir); after != before {
					t.Fatalf("refused invocation changed the workspace:\nbefore:\n%s\nafter:\n%s", before, after)
				}
			})
		}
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

// Discovery moves up only on proven absence. A nearer candidate that
// cannot be examined is I/O with its cause (exit 1) for dispatch, init
// and recover alike: never "no workspace", never the outer workspace,
// and never an editor target chosen past it.
func TestRecipeBarrierCLIDiscoveryIOError(t *testing.T) {
	if runtime.GOOS == "windows" || os.Geteuid() == 0 {
		t.Skip("needs POSIX permissions and a non-root user")
	}
	dir := rbWorkspace(t, "", "")
	sealed := filepath.Join(dir, "sealed")
	inner := filepath.Join(sealed, "inner")
	if err := os.MkdirAll(inner, 0o755); err != nil {
		t.Fatal(err)
	}
	before := rbImage(t, dir)
	if err := os.Chmod(sealed, 0); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chmod(sealed, 0o755) })
	cause := "workspace-unsafe: project path: lstat " + filepath.Join(inner, ".tpatch") + ": permission denied"
	for _, tc := range []struct {
		args   []string
		stderr string
	}{
		{[]string{"status", "--path", inner}, "error: " + cause + rbBarrierTail + "\n"},
		{[]string{"edit", "demo", "request.md", "--path", inner}, "error: " + cause + rbBarrierTail + "\n"},
		{[]string{"init", inner}, "error: " + cause + rbBarrierTail + "\n"},
		{[]string{"recipe", "recover", "demo", "--path", inner}, "error: recipe recover: " + cause + "\n"},
	} {
		t.Run(strings.Join(tc.args[:2], " "), func(t *testing.T) {
			stdout, stderr, code := runCmdExit(tc.args...)
			if code != recipereceipt.ExitIO || stdout != "" || stderr != tc.stderr {
				t.Fatalf("exit %d\nstdout %q\nstderr %q\nwant   %q", code, stdout, stderr, tc.stderr)
			}
		})
	}
	if err := os.Chmod(sealed, 0o755); err != nil {
		t.Fatal(err)
	}
	if after := rbImage(t, dir); after != before {
		t.Fatalf("refusal changed the workspace:\nbefore:\n%s\nafter:\n%s", before, after)
	}
}
