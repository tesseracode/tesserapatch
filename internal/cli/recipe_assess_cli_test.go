//go:build darwin || linux

package cli

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"regexp"
	"sort"
	"strings"
	"syscall"
	"testing"
)

// raFixture is a committed scratch workspace whose feature "demo" has a
// gated write-file recipe over a.txt; dir holds nothing else, so the
// zero-write check covers the repository, its Git storage and the
// workspace.
func raFixture(t *testing.T) (dir, root string) {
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
	sum := sha256.Sum256([]byte("hi\n"))
	write("a.txt", "hi\n")
	write(".tpatch/config.yaml", "features_dependencies: true\n")
	write(".tpatch/features/demo/status.json", `{
  "id": "demo",
  "slug": "demo",
  "title": "Demo",
  "state": "defined",
  "compatibility": "unknown",
  "requested_at": "2020-01-01T00:00:00Z",
  "updated_at": "2020-01-01T00:00:00Z",
  "last_command": "define",
  "apply": {},
  "reconcile": {}
}
`)
	write(".tpatch/features/demo/artifacts/apply-recipe.json",
		`{"feature":"demo","operations":[{"type":"write-file","path":"a.txt","content":"SECRET-BODY\n","preimage_hash":"sha256:`+hex.EncodeToString(sum[:])+`"}]}`)
	raGit(t, root, "init", "-q", "--object-format=sha1")
	raGit(t, root, "add", "-A")
	raGit(t, root, "commit", "-q", "-m", "base")
	return dir, root
}

func raGit(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GIT_CONFIG_GLOBAL="+os.DevNull, "GIT_CONFIG_NOSYSTEM=1",
		"GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@example.com", "GIT_AUTHOR_DATE=2020-01-01T00:00:00Z",
		"GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@example.com", "GIT_COMMITTER_DATE=2020-01-01T00:00:00Z")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

type raEntry struct {
	mode         fs.FileMode
	size, mtime  int64
	ino, nlink   uint64
	sum, symlink string
}

func raTree(t *testing.T, dir string) map[string]raEntry {
	t.Helper()
	out := map[string]raEntry{}
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		info, err := os.Lstat(p)
		if err != nil {
			return err
		}
		st := info.Sys().(*syscall.Stat_t)
		e := raEntry{mode: info.Mode(), size: info.Size(), mtime: info.ModTime().UnixNano(), ino: uint64(st.Ino), nlink: uint64(st.Nlink)}
		if info.Mode().IsRegular() {
			b, err := os.ReadFile(p)
			if err != nil {
				return err
			}
			s := sha256.Sum256(b)
			e.sum = hex.EncodeToString(s[:])
		} else if info.Mode()&fs.ModeSymlink != 0 {
			e.symlink, _ = os.Readlink(p)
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

func raSameTree(t *testing.T, before, after map[string]raEntry) {
	t.Helper()
	var diffs []string
	for p, b := range before {
		if a, ok := after[p]; !ok || a != b {
			diffs = append(diffs, p)
		}
	}
	for p := range after {
		if _, ok := before[p]; !ok {
			diffs = append(diffs, "created "+p)
		}
	}
	sort.Strings(diffs)
	if len(diffs) > 0 {
		t.Fatalf("recipe assessment wrote under the fixture: %v", diffs)
	}
}

// raRun runs the real command tree with the zero-write check around it.
func raRun(t *testing.T, dir string, args ...string) (stdout, stderr string, code int) {
	t.Helper()
	before := raTree(t, dir)
	stdout, stderr, code = runCmdExit(args...)
	raSameTree(t, before, raTree(t, dir))
	return stdout, stderr, code
}

func raJSON(t *testing.T, out string) map[string]any {
	t.Helper()
	var m map[string]any
	if err := json.Unmarshal([]byte(out), &m); err != nil {
		t.Fatalf("stdout is not one JSON object: %v\n%s", err, out)
	}
	return m
}

func raBlocker(t *testing.T, m map[string]any) string {
	t.Helper()
	b, _ := m["blocker"].(map[string]any)
	code, _ := b["code"].(string)
	return code
}

var raPlanID = regexp.MustCompile(`^rp_[0-9a-f]{64}\.ir_[0-9a-f]{64}$`)

func TestRecipeAssessCLIManualEligible(t *testing.T) {
	dir, root := raFixture(t)
	out, stderr, code := raRun(t, dir, "recipe", "assess", "demo", "--manual", "--json", "--path", root)
	if code != 0 || stderr != "" {
		t.Fatalf("exit %d stderr %q\n%s", code, stderr, out)
	}
	m := raJSON(t, out)
	if m["schema_version"] != float64(1) || m["action"] != "assess" || m["origin"] != "manual-recipe-acceptance" ||
		m["result"] != "eligible" || m["publication_supported"] != false || m["base_source"] != "checkpoint-head" {
		t.Fatalf("report: %v", m)
	}
	plan, _ := m["plan_id"].(string)
	if !raPlanID.MatchString(plan) || !strings.HasSuffix(plan, "."+m["receipt_id"].(string)) {
		t.Fatalf("plan id %q receipt id %v", plan, m["receipt_id"])
	}
	if strings.Contains(out, "SECRET-BODY") || strings.Contains(out, root) {
		t.Fatalf("report carries a body or machine path:\n%s", out)
	}

	// Human output: same decision, no body, explicit non-publication.
	human, _, code := raRun(t, dir, "recipe", "assess", "demo", "--manual", "--path", root)
	if code != 0 || !strings.Contains(human, "recipe assess demo: eligible") || !strings.Contains(human, "publication supported: false") ||
		!strings.Contains(human, "plan id: "+plan) || strings.Contains(human, "SECRET-BODY") {
		t.Fatalf("human report (exit %d):\n%s", code, human)
	}
	if !strings.Contains(human, "not evidence that the recipe was generated there or is safe to apply now") {
		t.Fatalf("human report implies generation or apply safety:\n%s", human)
	}
}

func TestRecipeAssessCLINestedPathPlan(t *testing.T) {
	for _, action := range []string{"assess", "adopt"} {
		t.Run(action, func(t *testing.T) {
			dir, root := raFixture(t)
			if action == "adopt" {
				out, stderr, code := raRun(t, dir, "recipe", "assess", "demo", "--manual", "--json", "--path", root)
				if code != 0 {
					t.Fatalf("base assessment: exit %d, stderr %q", code, stderr)
				}
				base := raJSON(t, out)["head_commit"]
				statusPath := filepath.Join(root, ".tpatch/features/demo/status.json")
				body, err := os.ReadFile(statusPath)
				if err != nil {
					t.Fatal(err)
				}
				status := raJSON(t, string(body))
				status["state"], status["last_command"] = "applied", "apply"
				status["apply"] = map[string]any{"base_commit": base}
				body, err = json.Marshal(status)
				if err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(statusPath, body, 0o644); err != nil {
					t.Fatal(err)
				}
				raGit(t, root, "add", ".tpatch/features/demo/status.json")
				raGit(t, root, "commit", "-q", "-m", "record base")
			}
			nested := filepath.Join(root, "sub", "dir")
			if err := os.MkdirAll(nested, 0o755); err != nil {
				t.Fatal(err)
			}
			args := []string{"recipe", action, "demo", "--path", nested}
			if action == "assess" {
				args = append(args, "--manual")
			}
			run := func() map[string]any {
				t.Helper()
				out, stderr, code := raRun(t, dir, append(args, "--json")...)
				if code != 0 || stderr != "" {
					t.Fatalf("assessment: exit %d, stderr %q\n%s", code, stderr, out)
				}
				m := raJSON(t, out)
				plan, _ := m["plan_id"].(string)
				if m["schema_version"] != float64(1) || m["result"] != "eligible" ||
					m["publication_supported"] != false || !raPlanID.MatchString(plan) {
					t.Fatalf("report: %v", m)
				}
				if strings.Contains(out, root) || strings.Contains(out, "SECRET-BODY") {
					t.Fatal("report exposes a machine path or body")
				}
				return m
			}
			first := run()
			if again := run(); !reflect.DeepEqual(first, again) {
				t.Fatal("nested --path is not reproducible")
			}
			if err := os.WriteFile(filepath.Join(nested, "new.txt"), nil, 0o644); err != nil {
				t.Fatal(err)
			}
			second := run()
			plan := second["plan_id"].(string)
			if first["plan_id"] == plan {
				t.Fatal("nested directory membership did not change the plan token")
			}
			second["plan_id"] = first["plan_id"]
			if !reflect.DeepEqual(first, second) {
				t.Fatal("discovery changed fields other than the plan ID")
			}
			human, stderr, code := raRun(t, dir, args...)
			if code != 0 || stderr != "" || !strings.Contains(human, "plan id: "+plan) {
				t.Fatalf("human decision disagrees: exit %d\n%s\n%s", code, human, stderr)
			}
		})
	}
}

func TestRecipeAssessCLIExitClasses(t *testing.T) {
	dir, root := raFixture(t)
	for _, tc := range []struct {
		name string
		args []string
		exit int
		code string // JSON blocker code; "" means no JSON report (Cobra usage)
	}{
		{"adopt without a recorded base", []string{"recipe", "adopt", "demo", "--json"}, 2, "base-missing"},
		{"assess without --manual", []string{"recipe", "assess", "demo", "--json"}, 1, "usage"},
		{"assess without a slug", []string{"recipe", "assess", "--manual", "--json"}, 1, "usage"},
		{"assess with two slugs", []string{"recipe", "assess", "demo", "other", "--manual", "--json"}, 1, "usage"},
		{"non-canonical slug", []string{"recipe", "assess", "Demo", "--manual", "--json"}, 2, "slug-invalid"},
		{"absent feature", []string{"recipe", "adopt", "other", "--json"}, 2, "feature-absent"},
		{"adopt has no --manual", []string{"recipe", "adopt", "demo", "--manual"}, 1, ""},
		{"no --publish on assess", []string{"recipe", "assess", "demo", "--manual", "--publish"}, 1, ""},
		{"no --publish on adopt", []string{"recipe", "adopt", "demo", "--publish"}, 1, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			out, stderr, code := raRun(t, dir, append(tc.args, "--path", root)...)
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
			if m["result"] != "blocked" || raBlocker(t, m) != tc.code || m["remediation"] == "" || m["plan_id"] != nil {
				t.Fatalf("report: %v", m)
			}
			if !strings.Contains(stderr, "("+tc.code+")") {
				t.Fatalf("stderr %q does not name %s", stderr, tc.code)
			}
		})
	}
}

// OL-D68: an environment-injected Git config is stripped (this package's
// TestMain pins GIT_CONFIG_COUNT), while a repository redirect refuses.
func TestRecipeAssessCLIGitEnvironment(t *testing.T) {
	if os.Getenv("GIT_CONFIG_COUNT") == "" {
		t.Fatal("TestMain no longer injects Git configuration")
	}
	dir, root := raFixture(t)
	if _, _, code := raRun(t, dir, "recipe", "assess", "demo", "--manual", "--json", "--path", root); code != 0 {
		t.Fatalf("injected config refused: exit %d", code)
	}
	t.Setenv("GIT_DIR", filepath.Join(root, ".git"))
	out, _, code := raRun(t, dir, "recipe", "assess", "demo", "--manual", "--json", "--path", root)
	if code != 2 || raBlocker(t, raJSON(t, out)) != "workspace-unsafe" {
		t.Fatalf("GIT_DIR redirect: exit %d\n%s", code, out)
	}
}

func TestRecipeAssessCLIHelp(t *testing.T) {
	out, _, code := runCmdExit("recipe", "--help")
	if code != 0 || !strings.Contains(out, "assess") || !strings.Contains(out, "adopt") || !strings.Contains(out, "publication_supported is always false") ||
		!strings.Contains(out, "Hosts other than macOS and Linux") ||
		!strings.Contains(out, "No recipe identity receipts are published") ||
		strings.Contains(out, "This build has no qualified publisher") {
		t.Fatalf("recipe help (exit %d):\n%s", code, out)
	}
	for _, sub := range []string{"assess", "adopt"} {
		out, _, code := runCmdExit("recipe", sub, "--help")
		if code != 0 || strings.Contains(out, "--publish") || !strings.Contains(out, "--json") {
			t.Fatalf("recipe %s help (exit %d):\n%s", sub, code, out)
		}
		if sub == "assess" != strings.Contains(out, "--manual") {
			t.Fatalf("recipe %s help --manual surface:\n%s", sub, out)
		}
		if sub == "assess" != strings.Contains(out, "post-apply.patch with effects is refused (proof-unsupported") {
			t.Fatalf("recipe %s help effects refusal:\n%s", sub, out)
		}
	}
	root, _, _ := runCmdExit("--help")
	if !strings.Contains(root, "recipe") {
		t.Fatalf("root help does not list recipe:\n%s", root)
	}
}
