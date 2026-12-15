package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tesseracode/tesserapatch/internal/recipereceipt"
)

const rrDirections = "direction: preserve every entry before deliberate recovery; inspection and repeated preview do not clear evidence\n" +
	"binding-correction: inspect with tpatch feature patch correct-bindings <slug>; --accept requires fresh full proof; --discard-prepared with the original reviewed plan clears only proved-owned prepared evidence with no final, not acceptance or eligibility\n" +
	"unproved residue: a stage or temp without a complete matching journal may be interrupted work; preserve it for manual investigation, never remove a lane by name\n" +
	"recipe-txn: this build has no recipe transaction recovery mutation\n"

func rrMode(t *testing.T, root, rel string) string {
	t.Helper()
	info, err := os.Lstat(filepath.Join(root, filepath.FromSlash(rel)))
	if err != nil {
		t.Fatal(err)
	}
	return info.Mode().String()
}

// recover inspects a pending lane while the barrier refuses every
// ordinary command, prints the exact deterministic report, exits with
// the barrier's typed exit and changes nothing.
func TestRecipeRecoverInspectsPendingLane(t *testing.T) {
	dir := rbWorkspace(t, "demo", "pending")
	lane := recipereceipt.RecipeLaneRoot + "/demo"
	want := "recipe recover demo: inspect (read-only; nothing was changed)\n" +
		"lane: " + lane + "\n" +
		"lane state: pending\n" +
		"journal phase: not decoded (this build reads lane membership only; phase, owner and roles are unknown)\n" +
		"feature directory: present\n" +
		"entries:\n" +
		"  " + lane + " directory mode " + rrMode(t, dir, lane) + "\n" +
		"  " + lane + "/recipe-txn directory mode " + rrMode(t, dir, lane+"/recipe-txn") + "\n" +
		"  " + lane + "/recipe-txn/journal.json file mode " + rrMode(t, dir, lane+"/recipe-txn/journal.json") + " size 2\n" +
		"workspace lanes:\n" +
		"  recovery-required: " + lane + "/recipe-txn holds journal.json, so a recipe transaction may be pending (not decoded)\n" +
		"workspace barrier: ordinary commands refuse (recovery-required)\n" +
		rrDirections
	for _, args := range [][]string{
		{"recipe", "recover", "demo", "--path", dir},
		{"recipe", "recover", "demo", "--inspect", "--path", dir},
		{"recipe", "recover", "demo", "--path", filepath.Join(dir, ".tpatch", "features")},
	} {
		t.Run(strings.Join(args[2:4], " "), func(t *testing.T) {
			before := rbImage(t, dir)
			stdout, stderr, code := runCmdExit(args...)
			wantOut, wantErr := want, "error: recipe recover: lane pending; ordinary commands refuse (recovery-required)\n"
			if !rbNativeLanes(t) {
				wantOut, wantErr = "", "error: recipe recover: "+rbPortableRefusal+"\n"
			}
			if code != recipereceipt.ExitPolicy || stdout != wantOut || stderr != wantErr {
				t.Fatalf("exit %d\nstdout:\n%s\nwant:\n%s\nstderr %q", code, stdout, wantOut, stderr)
			}
			if after := rbImage(t, dir); after != before {
				t.Fatalf("inspection changed the workspace:\nbefore:\n%s\nafter:\n%s", before, after)
			}
		})
	}
	if _, stderr, code := runCmdExit("status", "--path", dir); code != recipereceipt.ExitPolicy || !strings.HasSuffix(stderr, rbBarrierTail+"\n") {
		t.Fatalf("barrier no longer refuses status: exit %d %q", code, stderr)
	}
}

func TestRecipeRecoverStates(t *testing.T) {
	cases := []struct {
		name, laneSlug, lane string
		code                 int
		lines                []string
		stderr               string
	}{
		{name: "clean workspace", code: 0, lines: []string{
			"lane state: clean\n", "journal phase: none (no journal name observed)\n", "entries:\n  (none)\n", "workspace lanes:\n  (none)\n",
			"workspace barrier: no pending or unrecognized lane name observed (an observation, not an admission)\n"}},
		// The requested lane is clean while another lane makes the
		// workspace refuse: the report keeps the two apart.
		{name: "pending on another slug", laneSlug: "other", lane: "pending", code: 2, lines: []string{
			"lane state: clean\n", "journal phase: none (no journal name observed)\n", "entries:\n  (none)\n",
			"  recovery-required: .tpatch/local/identity-receipts/other/recipe-txn holds journal.json, so a recipe transaction may be pending (not decoded)\n",
			"workspace barrier: ordinary commands refuse (recovery-required)\n"},
			stderr: "error: recipe recover: lane clean; ordinary commands refuse (recovery-required)\n"},
		{name: "unrecognized entry", laneSlug: "demo", lane: "unrecognized", code: 2, lines: []string{
			"lane state: conflict\n", "journal phase: not decoded (this build reads lane membership only; phase, owner and roles are unknown)\n",
			"/recipe-txn/journal.json.tmp file mode ",
			"  recovery-conflict: .tpatch/local/identity-receipts/demo/recipe-txn holds unrecognized entries\n",
			"workspace barrier: ordinary commands refuse (recovery-conflict)\n"},
			stderr: "error: recipe recover: lane conflict; ordinary commands refuse (recovery-conflict)\n"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := rbWorkspace(t, tc.laneSlug, tc.lane)
			before := rbImage(t, dir)
			stdout, stderr, code := runCmdExit("recipe", "recover", "demo", "--path", dir)
			if tc.lane != "" && !rbNativeLanes(t) {
				// An unqualified host refuses a present lane root unread.
				if code != recipereceipt.ExitPolicy || stdout != "" || stderr != "error: recipe recover: "+rbPortableRefusal+"\n" {
					t.Fatalf("exit %d stdout %q stderr %q", code, stdout, stderr)
				}
				if after := rbImage(t, dir); after != before {
					t.Fatal("inspection changed the workspace")
				}
				return
			}
			if code != tc.code || stderr != tc.stderr {
				t.Fatalf("exit %d stderr %q\n%s", code, stderr, stdout)
			}
			for _, line := range tc.lines {
				if !strings.Contains(stdout, line) {
					t.Fatalf("report lacks %q:\n%s", line, stdout)
				}
			}
			if strings.Contains(stdout, "direction:") != (tc.code != 0) {
				t.Fatalf("direction line:\n%s", stdout)
			}
			if after := rbImage(t, dir); after != before {
				t.Fatal("inspection changed the workspace")
			}
		})
	}
}

// Grammar and slug refuse before any read; no resume or rollback mode
// exists in this build.
func TestRecipeRecoverRefusals(t *testing.T) {
	dir := rbWorkspace(t, "demo", "pending")
	outside, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	unsafe := rbWorkspace(t, "", "")
	if err := os.RemoveAll(filepath.Join(unsafe, ".tpatch", "local")); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(unsafe, ".tpatch", "local"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		name   string
		args   []string
		code   int
		stderr string
	}{
		{"no slug", []string{"recipe", "recover", "--path", dir}, 1, "error: recipe recover: usage: expected exactly one feature slug\n"},
		{"two slugs", []string{"recipe", "recover", "demo", "other", "--path", dir}, 1, "error: recipe recover: usage: expected exactly one feature slug\n"},
		{"non-canonical slug", []string{"recipe", "recover", "Demo", "--path", dir}, 2, "error: recipe recover: slug-invalid: the feature argument is not a canonical slug\n"},
		{"slug before workspace", []string{"recipe", "recover", "../demo", "--path", outside}, 2, "error: recipe recover: slug-invalid: the feature argument is not a canonical slug\n"},
		{"no workspace", []string{"recipe", "recover", "demo", "--path", outside}, 2, "error: recipe recover: workspace-unsafe: no .tpatch workspace at or above the project path\n"},
		{"no resume", []string{"recipe", "recover", "demo", "--resume", "p", "--path", dir}, 1, "error: unknown flag: --resume\n"},
		{"no rollback", []string{"recipe", "recover", "demo", "--rollback", "p", "--path", dir}, 1, "error: unknown flag: --rollback\n"},
		{"unsafe workspace", []string{"recipe", "recover", "demo", "--path", unsafe}, 2, "error: recipe recover: workspace-unsafe: .tpatch/local is not a plain directory\n"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			before := rbImage(t, dir)
			stdout, stderr, code := runCmdExit(tc.args...)
			if code != tc.code || stdout != "" || stderr != tc.stderr {
				t.Fatalf("exit %d stdout %q stderr %q", code, stdout, stderr)
			}
			if after := rbImage(t, dir); after != before {
				t.Fatal("refusal changed the workspace")
			}
		})
	}
}

func TestRecipeRecoverReportRendering(t *testing.T) {
	in := &recipereceipt.LaneInspection{
		Slug: "demo", Lane: "L", State: recipereceipt.LaneConflict, Feature: "absent", Truncated: true,
		Entries: []recipereceipt.LaneEntry{
			{Path: "L", Kind: "directory", Mode: os.ModeDir | 0o755},
			{Path: "L/link", Kind: "symlink", Mode: os.ModeSymlink | 0o777},
			{Path: "L/pipe", Kind: "other", Mode: os.ModeNamedPipe | 0o600},
			{Path: "L/f", Kind: "file", Mode: 0o600, Size: 7},
			{Path: "L/x\n  L/forged directory mode drwxr-xr-x", Kind: "file", Mode: 0o600, Size: 1},
		},
		Findings:     []recipereceipt.LaneFinding{{Code: recipereceipt.CodeRecoveryConflict, Slug: "demo", Detail: "d"}},
		FindingTotal: 3,
		Admission:    &recipereceipt.Refusal{Code: recipereceipt.CodeRecoveryConflict, Exit: 2},
	}
	var b strings.Builder
	if err := writeLaneInspection(&b, in); err != nil {
		t.Fatal(err)
	}
	want := "recipe recover demo: inspect (read-only; nothing was changed)\n" +
		"lane: L\nlane state: conflict\n" +
		"journal phase: not decoded (this build reads lane membership only; phase, owner and roles are unknown)\n" +
		"feature directory: absent\nentries:\n" +
		"  L directory mode drwxr-xr-x\n" +
		"  L/link symlink mode Lrwxrwxrwx\n" +
		"  L/pipe other mode prw-------\n" +
		"  L/f file mode -rw------- size 7\n" +
		"  \"L/x\\n  L/forged directory mode drwxr-xr-x\" file mode -rw------- size 1\n" +
		"  (listing stopped at 4096 entries in a directory)\n" +
		"workspace lanes:\n  recovery-conflict: d\n  (2 more findings not listed)\n" +
		"workspace barrier: ordinary commands refuse (recovery-conflict)\n" +
		rrDirections
	if b.String() != want {
		t.Fatalf("report:\n%s\nwant:\n%s", b.String(), want)
	}
}

func TestRecipeRecoverHelp(t *testing.T) {
	out, _, code := runCmdExit("recipe", "recover", "--help")
	if code != 0 || !strings.Contains(out, "--inspect") || !strings.Contains(out, "recover <slug> [--inspect]") ||
		!strings.Contains(out, "Nothing is resumed, rolled back, repaired or") ||
		!strings.Contains(out, "Preliminary, read-only namespace inspection") ||
		!strings.Contains(out, "phase, owner and roles are not decoded") ||
		!strings.Contains(out, "binding-correction holds any entry") ||
		!strings.Contains(out, "--discard-prepared with the original reviewed") ||
		!strings.Contains(out, "ownership is unproved") ||
		!strings.Contains(out, "manual investigation") ||
		!strings.Contains(out, "not an admission") {
		t.Fatalf("recover help (exit %d):\n%s", code, out)
	}
	group, _, _ := runCmdExit("recipe", "--help")
	for _, help := range []string{out, group} {
		for _, word := range []string{"--resume", "--rollback", "--json"} {
			if strings.Contains(help, word) && !(word == "--json" && help == group) {
				t.Fatalf("help names %s:\n%s", word, help)
			}
		}
	}
	if !strings.Contains(group, "recipe recover <slug>           inspect the feature's transaction lane") ||
		!strings.Contains(group, "recover only inspects it and changes\nnothing") ||
		!strings.Contains(group, "No command resumes, rolls back or removes a recipe-txn lane") ||
		!strings.Contains(group, "tpatch feature patch correct-bindings --help") ||
		strings.Contains(group, "No command in this build resumes, rolls back or removes a lane") ||
		!strings.Contains(group, "Assess and adopt each capture") || strings.Contains(group, "Each command captures") {
		t.Fatalf("recipe help:\n%s", group)
	}
}
