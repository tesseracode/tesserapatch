//go:build (darwin && !ios) || (linux && !android)

package cli

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"syscall"
	"testing"

	"github.com/tesseracode/tesserapatch/internal/store"
)

func cbSHA(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:])
}

func cbGitOut(t *testing.T, dir string, stdin []byte, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GIT_CONFIG_GLOBAL="+os.DevNull, "GIT_CONFIG_NOSYSTEM=1")
	if stdin != nil {
		cmd.Stdin = strings.NewReader(string(stdin))
	}
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("git %v: %v", args, err)
	}
	return string(out)
}

// cbFixture lands feature "demo" whose recorded generation names an
// older recipe digest than the live recipe the landing trailers bind:
// research case A, eligible for a same-byte binding correction.
func cbFixture(t *testing.T) (dir, root string) {
	t.Helper()
	return cbLanding(t, false)
}

func cbLanding(t *testing.T, matchingRecipe bool) (dir, root string) {
	return cbLandingSized(t, matchingRecipe, 0, 0)
}

func cbLandingSized(t *testing.T, matchingRecipe bool, size, manifestSize int) (dir, root string) {
	t.Helper()
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	root = filepath.Join(dir, "repo")
	write := func(rel, data string) {
		p := filepath.Join(root, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(data), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Mkdir(root, 0o755); err != nil {
		t.Fatal(err)
	}
	raGit(t, root, "init", "-q", "--object-format=sha1")
	write("README", "base\n")
	write(".tpatch/config.yaml", "features_dependencies: true\n")
	raGit(t, root, "add", "-A")
	raGit(t, root, "commit", "-q", "-m", "base")
	base := strings.TrimSpace(cbGitOut(t, root, nil, "rev-parse", "HEAD"))

	const src = "src/demo.txt"
	write(src, "SECRET-BODY\n")
	raGit(t, root, "add", "--", src)
	patch := cbGitOut(t, root, nil, "diff", "--cached", "--binary", "--full-index", "--no-ext-diff", "--no-textconv")
	patchID := strings.Fields(cbGitOut(t, root, []byte(patch), "patch-id", "--stable"))[0]
	recipe := `{"feature":"demo","operations":[{"type":"write-file","path":"src/demo.txt","content":"SECRET-BODY\n"}]}`
	if size > len(recipe) {
		recipe += strings.Repeat(" ", size-len(recipe))
	}
	write(".tpatch/features/demo/artifacts/apply-recipe.json", recipe)
	write(".tpatch/features/demo/artifacts/post-apply.patch", patch)

	recorded := cbSHA(`{"feature":"demo","operations":[]}`)
	if matchingRecipe {
		recorded = cbSHA(recipe)
	}
	upper := store.GenerationUpper{Kind: "working-tree"}
	capture := store.GenerationCapture{Mode: "pathspec", Pathspecs: []string{src}, ClaimIDs: []string{}}
	gen := store.PatchGeneration{
		Generation: 1, GenerationID: store.ComputeGenerationID("demo", 1, cbSHA(patch), recorded, base, upper, capture),
		Kind: "record", PatchSHA256: cbSHA(patch), GitPatchID: patchID, GitPatchIDAlgorithm: store.PatchIDAlgorithmStable,
		RecipeSHA256: recorded, CanonicalPatch: "artifacts/post-apply.patch", BaseCommit: base, Upper: upper, Capture: capture,
		TouchedPaths: []string{src}, Dependencies: []store.GenerationDependency{}, Refs: &store.GenerationRefs{},
	}
	manifest, err := json.MarshalIndent(store.PatchGenerationsManifest{Version: store.PatchGenerationsManifestVersion,
		Feature: "demo", CurrentGeneration: 1, Generations: []store.PatchGeneration{gen}}, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if manifestSize > len(manifest)+1 {
		manifest = append(manifest, strings.Repeat(" ", manifestSize-len(manifest)-1)...)
	}
	write(".tpatch/features/demo/artifacts/patch-generations.json", string(manifest)+"\n")
	status, err := json.MarshalIndent(store.FeatureStatus{ID: "demo", Slug: "demo", Title: "demo", State: store.StateApplied,
		Compatibility: store.CompatibilityUnknown, RequestedAt: "2020-01-01T00:00:00Z", UpdatedAt: "2020-01-01T00:00:00Z",
		LastCommand: "apply"}, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	write(".tpatch/features/demo/status.json", string(status)+"\n")
	raGit(t, root, "add", "-A")
	raGit(t, root, "commit", "-q", "-m", "land demo\n\nTpatch-Feature: demo\nTpatch-Patch-SHA: "+cbSHA(patch)+
		"\nTpatch-Recipe-SHA: "+cbSHA(recipe)+"\nTpatch-Base-Commit: "+base+"\n")
	return dir, root
}

// cbBirth is an entry's birth time, or explicitly unknown where the
// host or filesystem does not report one; never a zero stand-in.
type cbBirth struct {
	ns    int64
	known bool
}

// cbEntry is the bindingcorrect package's zero-write attribute set:
// type and permission bits, size, owner, mtime, ctime, birth time,
// inode, link count, bytes and link target. Access time is absent
// (OL-D110 R5).
type cbEntry struct {
	mode         fs.FileMode
	size         int64
	uid, gid     uint32
	mtime, ctime int64
	birth        cbBirth
	ino, nlink   uint64
	sum, symlink string
}

func cbTree(t *testing.T, dir string) map[string]cbEntry {
	t.Helper()
	out := map[string]cbEntry{}
	err := filepath.WalkDir(dir, func(p string, _ fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		info, err := os.Lstat(p)
		if err != nil {
			return err
		}
		st := info.Sys().(*syscall.Stat_t)
		ctime, birth := cbStatTimes(p, st)
		e := cbEntry{mode: info.Mode(), size: info.Size(), uid: st.Uid, gid: st.Gid, mtime: info.ModTime().UnixNano(),
			ctime: ctime, birth: birth, ino: uint64(st.Ino), nlink: uint64(st.Nlink)}
		switch {
		case info.Mode().IsRegular() && info.Mode().Perm()&0o400 != 0:
			b, err := os.ReadFile(p)
			if err != nil {
				return err
			}
			e.sum = cbSHA(string(b))
		case info.Mode()&fs.ModeSymlink != 0:
			if e.symlink, err = os.Readlink(p); err != nil {
				return err
			}
		}
		rel, _ := filepath.Rel(dir, p)
		out[rel] = e
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// cbRun runs the real command tree with the full zero-write check
// around it.
func cbRun(t *testing.T, dir string, args ...string) (stdout, stderr string, code int) {
	t.Helper()
	return cbZeroWrite(t, dir, func() (string, string, int) { return runCmdExit(args...) })
}

// cbRunBinary runs a built tpatch binary as its own process with the
// extra environment, under the same zero-write check as cbRun.
func cbRunBinary(t *testing.T, dir, binary string, env []string, args ...string) (stdout, stderr string, code int) {
	t.Helper()
	return cbZeroWrite(t, dir, func() (string, string, int) {
		cmd := exec.Command(binary, args...)
		cmd.Env = append(os.Environ(), env...)
		var out, errb strings.Builder
		cmd.Stdout, cmd.Stderr = &out, &errb
		err := cmd.Run()
		var exitErr *exec.ExitError
		switch {
		case err == nil:
			return out.String(), errb.String(), 0
		case errors.As(err, &exitErr):
			return out.String(), errb.String(), exitErr.ExitCode()
		}
		t.Fatalf("run %s: %v", binary, err)
		return "", "", -1
	})
}

func cbZeroWrite(t *testing.T, dir string, run func() (string, string, int)) (stdout, stderr string, code int) {
	t.Helper()
	before := cbTree(t, dir)
	stdout, stderr, code = run()
	after := cbTree(t, dir)
	var diffs []string
	for p, b := range before {
		if a, ok := after[p]; !ok {
			diffs = append(diffs, "removed "+p)
		} else if a != b {
			diffs = append(diffs, fmt.Sprintf("changed %s: %+v -> %+v", p, b, a))
		}
	}
	for p := range after {
		if _, ok := before[p]; !ok {
			diffs = append(diffs, "created "+p)
		}
	}
	sort.Strings(diffs)
	if len(diffs) > 0 {
		t.Fatalf("correct-bindings wrote under the fixture:\n%s", strings.Join(diffs, "\n"))
	}
	return stdout, stderr, code
}

var cbPlanID = regexp.MustCompile(`^bc_[0-9a-f]{64}\.ir_[0-9a-f]{64}$`)

func TestCorrectBindingsCLIEligible(t *testing.T) {
	dir, root := cbFixture(t)
	out, stderr, code := cbRun(t, dir, "feature", "patch", "correct-bindings", "demo", "--json", "--path", root)
	if code != 0 || stderr != "" {
		t.Fatalf("exit %d stderr %q\n%s", code, stderr, out)
	}
	m := raJSON(t, out)
	plan, _ := m["plan_id"].(string)
	receipt, _ := m["receipt_id"].(string)
	if m["result"] != "eligible" || m["schema_version"] != float64(2) ||
		!cbPlanID.MatchString(plan) || !strings.HasSuffix(plan, "."+receipt) {
		t.Fatalf("report: %v", m)
	}
	if strings.Contains(out, "SECRET-BODY") {
		t.Fatal("JSON report carries file content")
	}
	again, _, _ := cbRun(t, dir, "feature", "patch", "correct-bindings", "demo", "--json", "--path", root)
	if raJSON(t, again)["plan_id"] != plan {
		t.Fatal("plan ID is not deterministic")
	}

	human, stderr, code := cbRun(t, dir, "feature", "patch", "correct-bindings", "demo", "--path", root)
	if code != 0 || stderr != "" || !strings.Contains(human, "correct-bindings demo: eligible") ||
		!strings.Contains(human, plan) || strings.Contains(human, "SECRET-BODY") {
		t.Fatalf("human (exit %d, stderr %q):\n%s", code, stderr, human)
	}
}

func TestCorrectBindingsCLIExitClasses(t *testing.T) {
	dir, root := cbFixture(t)
	for _, tc := range []struct {
		name string
		args []string
		exit int
		code string // first JSON blocker; "" means no JSON report (Cobra usage)
	}{
		{"without a slug", []string{"--json"}, 1, "usage"},
		{"with two slugs", []string{"demo", "other", "--json"}, 1, "usage"},
		{"non-canonical slug", []string{"Demo", "--json"}, 2, "slug-invalid"},
		{"absent feature", []string{"other", "--json"}, 2, "feature-absent"},
		{"no --accept", []string{"demo", "--accept"}, 1, ""},
		{"no --discard-prepared", []string{"demo", "--discard-prepared"}, 1, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			args := append([]string{"feature", "patch", "correct-bindings"}, tc.args...)
			out, stderr, code := cbRun(t, dir, append(args, "--path", root)...)
			if code != tc.exit {
				t.Fatalf("exit %d, want %d\nstdout %s\nstderr %s", code, tc.exit, out, stderr)
			}
			if tc.code == "" {
				if strings.Contains(out, "schema_version") {
					t.Fatalf("flag error emitted a report:\n%s", out)
				}
				return
			}
			m := raJSON(t, out)
			blockers, _ := m["blockers"].([]any)
			var first map[string]any
			if len(blockers) > 0 {
				first, _ = blockers[0].(map[string]any)
			}
			if m["result"] != "blocked" || first["code"] != tc.code || first["remediation"] == "" || m["plan_id"] != nil {
				t.Fatalf("report: %v", m)
			}
			if !strings.Contains(stderr, "("+tc.code+")") {
				t.Fatalf("stderr %q does not name %s", stderr, tc.code)
			}
		})
	}
}

func TestCorrectBindingsCLIHelp(t *testing.T) {
	out, _, code := runCmdExit("feature", "patch", "--help")
	if code != 0 || !strings.Contains(out, "correct-bindings") {
		t.Fatalf("feature patch help (exit %d):\n%s", code, out)
	}
	out, _, code = runCmdExit("feature", "patch", "correct-bindings", "--help")
	if code != 0 || !strings.Contains(out, "--json") || !strings.Contains(out, "--accept") ||
		!strings.Contains(out, "--discard-prepared") || !strings.Contains(out, "Linux ext4 or macOS APFS") ||
		!strings.Contains(out, "Preserve evidence before deliberate discard") || !strings.Contains(out, "does not create a backup") ||
		!strings.Contains(out, "original reviewed plan (both context") || !strings.Contains(out, "ownership is unproved") ||
		!strings.Contains(out, "manual investigation") || !strings.Contains(out, "never accepts a receipt") ||
		!strings.Contains(out, "Hosts other than macOS and Linux") || !strings.Contains(out, "prerequisite-statements/<parent>.md") {
		t.Fatalf("correct-bindings help (exit %d):\n%s", code, out)
	}
}

// TestCorrectBindingsCLIScratchZeroWrite pins OL-D114 finding 1 at the
// command tree and at the binary boundary: a scratch parent inside the
// worktree or the Git directory is refused before anything is created,
// and core.splitIndex cannot make the private index spill shared-index
// files into the repository, on the eligible path or on a refusal.
func TestCorrectBindingsCLIScratchZeroWrite(t *testing.T) {
	binary := filepath.Join(t.TempDir(), "tpatch")
	build := exec.Command("go", "build", "-o", binary, "./cmd/tpatch")
	build.Dir = avpRepoRoot(t)
	build.Env = append(os.Environ(), "CGO_ENABLED=0")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build tpatch: %v\n%s", err, out)
	}
	for _, tc := range []struct {
		name   string
		setup  func(t *testing.T, root string) (scratch string)
		exit   int
		result string
	}{
		{"scratch inside the worktree", func(t *testing.T, root string) string {
			p := filepath.Join(root, "tmp")
			if err := os.Mkdir(p, 0o755); err != nil {
				t.Fatal(err)
			}
			return p
		}, 2, "blocked"},
		{"scratch inside the Git directory", func(t *testing.T, root string) string {
			p := filepath.Join(root, ".git", "scratch")
			if err := os.Mkdir(p, 0o755); err != nil {
				t.Fatal(err)
			}
			return p
		}, 2, "blocked"},
		{"split index, eligible", func(t *testing.T, root string) string {
			raGit(t, root, "config", "core.splitIndex", "true")
			return t.TempDir()
		}, 0, "eligible"},
		{"split index, refusal", func(t *testing.T, root string) string {
			raGit(t, root, "config", "core.splitIndex", "true")
			p := filepath.Join(root, ".tpatch", "local", "intent-prepare", "demo", "journal.json")
			if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(p, []byte("{}"), 0o644); err != nil {
				t.Fatal(err)
			}
			return t.TempDir()
		}, 2, "blocked"},
	} {
		for _, boundary := range []string{"command", "binary"} {
			t.Run(tc.name+"/"+boundary, func(t *testing.T) {
				dir, root := cbFixture(t)
				scratch := tc.setup(t, root)
				args := []string{"feature", "patch", "correct-bindings", "demo", "--json", "--path", root}
				var out, stderr string
				var code int
				if boundary == "binary" {
					out, stderr, code = cbRunBinary(t, dir, binary, []string{"TMPDIR=" + scratch}, args...)
				} else {
					t.Setenv("TMPDIR", scratch)
					out, stderr, code = cbRun(t, dir, args...)
				}
				if code != tc.exit || raJSON(t, out)["result"] != tc.result {
					t.Fatalf("exit %d, want %d %s\nstdout %s\nstderr %s", code, tc.exit, tc.result, out, stderr)
				}
				left, err := os.ReadDir(scratch)
				if err != nil || len(left) != 0 {
					t.Fatalf("scratch parent not left empty: %v %v", left, err)
				}
			})
		}
	}
}
