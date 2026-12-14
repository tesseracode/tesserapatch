//go:build (darwin && !ios) || (linux && !android)

package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func cbPreviewPlan(t *testing.T, dir, root string) string {
	t.Helper()
	out, stderr, code := cbRun(t, dir, "feature", "patch", "correct-bindings", "demo", "--json", "--path", root)
	if code != 0 {
		t.Fatalf("preview: %d %s\n%s", code, stderr, out)
	}
	plan, _ := raJSON(t, out)["plan_id"].(string)
	if !cbPlanID.MatchString(plan) {
		t.Fatalf("no plan: %s", out)
	}
	return plan
}

func TestCorrectBindingsAcceptRoundTrip(t *testing.T) {
	dir, root := cbFixture(t)
	plan := cbPreviewPlan(t, dir, root)
	args := []string{"feature", "patch", "correct-bindings", "demo", "--json", "--path", root, "--accept", plan}
	out, stderr, code := runCmdExit(args...)
	if code != 0 || raJSON(t, out)["result"] != "accepted" {
		t.Fatalf("accept: %d %s\n%s", code, stderr, out)
	}
	final := filepath.Join(root, ".tpatch/features/demo/artifacts/identity-receipts/same-byte-binding-correction/1.json")
	info, err := os.Stat(final)
	if err != nil || info.Mode().Perm() != 0o644 {
		t.Fatalf("final: %v %v", info, err)
	}
	if _, err := os.Stat(filepath.Join(root, ".tpatch/local/identity-receipts/demo/binding-correction")); !os.IsNotExist(err) {
		t.Fatalf("lane not cleaned: %v", err)
	}
	out, stderr, code = cbRun(t, dir, args...)
	if code != 0 || raJSON(t, out)["result"] != "already-published" || !strings.Contains(out, `"no-op"`) {
		t.Fatalf("rerun: %d %s\n%s", code, stderr, out)
	}
	if err := os.Chmod(final, 0o600); err != nil {
		t.Fatal(err)
	}
	out, stderr, code = cbRun(t, dir, args...)
	if code != 2 {
		t.Fatalf("wrong mode: %d %s\n%s", code, stderr, out)
	}
}

func TestCorrectBindingsAcceptRefusals(t *testing.T) {
	for _, which := range []string{"wrong plan", "stale input", "blocked", "discard absent", "both modes"} {
		t.Run(which, func(t *testing.T) {
			dir, root := cbFixture(t)
			plan := cbPreviewPlan(t, dir, root)
			mode := "--accept"
			switch which {
			case "wrong plan":
				plan = "bc_" + strings.Repeat("0", 64) + plan[67:]
			case "stale input":
				p := filepath.Join(root, ".tpatch/config.yaml")
				if err := os.WriteFile(p, []byte("features_dependencies: true\n# drift\n"), 0o644); err != nil {
					t.Fatal(err)
				}
			case "blocked":
				if err := os.WriteFile(filepath.Join(root, ".tpatch/features/demo/artifacts/post-apply.patch"), []byte("bad"), 0o644); err != nil {
					t.Fatal(err)
				}
			case "discard absent":
				mode = "--discard-prepared"
			}
			args := []string{"feature", "patch", "correct-bindings", "demo", "--json", "--path", root, mode, plan}
			if which == "both modes" {
				args = append(args, "--discard-prepared", plan)
			}
			out, stderr, code := cbRun(t, dir, args...)
			want := 2
			if which == "both modes" {
				want = 1
			}
			if code != want {
				t.Fatalf("refusal: %d want %d %s\n%s", code, want, stderr, out)
			}
		})
	}
}

func TestCorrectBindingsEmptyLaneAdmission(t *testing.T) {
	dir, root := cbFixture(t)
	lane := filepath.Join(root, ".tpatch/local/identity-receipts/demo/binding-correction")
	if err := os.MkdirAll(lane, 0o755); err != nil {
		t.Fatal(err)
	}
	out, stderr, code := cbRun(t, dir, "feature", "patch", "correct-bindings", "demo", "--json", "--path", root)
	if code != 0 || !strings.Contains(out, "empty-lane") {
		t.Fatalf("empty lane: %d %s\n%s", code, stderr, out)
	}
}

func TestCorrectBindingsScratchOtherWorktrees(t *testing.T) {
	for _, reverse := range []bool{false, true} {
		t.Run(map[bool]string{false: "main-to-linked", true: "linked-to-main"}[reverse], func(t *testing.T) {
			dir, root := cbFixture(t)
			linked := filepath.Join(dir, "linked")
			raGit(t, root, "worktree", "add", "--detach", linked, "HEAD")
			target, scratch := root, linked
			if reverse {
				target, scratch = linked, root
			}
			plan := cbPreviewPlan(t, dir, root)
			t.Setenv("TMPDIR", scratch)
			for _, mode := range [][]string{nil, {"--accept", plan}} {
				args := append([]string{"feature", "patch", "correct-bindings", "demo", "--json", "--path", target}, mode...)
				out, stderr, code := cbRun(t, dir, args...)
				if code != 2 || !strings.Contains(out, "workspace-unsafe") {
					t.Fatalf("scratch %v: %d %s\n%s", mode, code, stderr, out)
				}
			}
		})
	}
}
