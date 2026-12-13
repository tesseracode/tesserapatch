package cli

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tesseracode/tesserapatch/internal/gitutil"
	"github.com/tesseracode/tesserapatch/internal/receiptslot"
	"github.com/tesseracode/tesserapatch/internal/recipereceipt"
	"github.com/tesseracode/tesserapatch/internal/store"
	"github.com/tesseracode/tesserapatch/internal/workflow"
)

// reconcileRefusalBytes is the persisted reconcile outcome a refused run
// must leave alone: the feature's status and reconcile artifacts plus
// upstream.lock and the conflicted file in the real tree.
func reconcileRefusalBytes(t *testing.T, root, slug string) map[string]string {
	t.Helper()
	out := map[string]string{}
	for name, body := range rgaS4FeatureBytes(t, root, slug) {
		if name == "status.json" || name == "artifacts/reconcile-session.json" ||
			name == "artifacts/reconcile.md" || strings.HasPrefix(name, "reconciliation/") {
			out["feature/"+name] = body
		}
	}
	for _, rel := range []string{".tpatch/upstream.lock", "shared.txt"} {
		body, err := os.ReadFile(filepath.Join(root, rel))
		if os.IsNotExist(err) {
			out[rel] = "absent"
			continue
		}
		if err != nil {
			t.Fatal(err)
		}
		out[rel] = string(body)
	}
	return out
}

// Pre-write refusals preserve the outcome; post-write publication
// failures persist blocked recovery; a refused status write after accept
// keeps its result internal. All reach the CLI with exit 2.
func TestReconcileAutoApplyAdmissionRefusalReachesCLI(t *testing.T) {
	for _, scenario := range []string{"accept-slot-alias", "resolver-barrier", "publication-capture-alias", "publication-coverage-alias", "partial-state-alias"} {
		for _, format := range []string{"human", "json"} {
			t.Run(scenario+"/"+format, func(t *testing.T) {
				slug := "admission-refusal"
				root := rgaS4CLIFixture(t, slug, false)
				for _, change := range []struct{ body, message string }{
					{"a\nb\nc\n", "shared base"},
					{"a\nB-local\nc\n", "feature applied"},
					{"a\nB-upstream\nc\n", "upstream diverged"},
				} {
					modesWriteFile(t, root, "shared.txt", change.body)
					gitRun(t, root, "add", "shared.txt")
					if change.message == "feature applied" {
						patch := gitOut(t, root, "diff", "--cached", "HEAD") + "\n"
						s, err := store.Open(root)
						if err != nil {
							t.Fatal(err)
						}
						if err := s.WriteArtifact(slug, "post-apply.patch", patch); err != nil {
							t.Fatal(err)
						}
					}
					gitRun(t, root, "commit", "-qm", change.message)
				}
				// A remote-tracking upstream makes an unrefused run write
				// upstream.lock, so the test can see that this one does not.
				gitRun(t, root, "update-ref", "refs/remotes/origin/main", "HEAD")
				s, err := store.Open(root)
				if err != nil {
					t.Fatal(err)
				}
				t.Cleanup(func() { _ = gitutil.PruneAllShadows(root, slug) })
				if err := s.MarkFeatureState(slug, store.StateApplied, "apply", "fixture"); err != nil {
					t.Fatal(err)
				}
				cfg, err := s.LoadConfig()
				if err != nil {
					t.Fatal(err)
				}
				cfg.Provider.Type = "openai-compatible"
				cfg.Provider.BaseURL = "https://admission-refusal.invalid"
				cfg.Provider.Model = "refusal"
				cfg.Provider.AuthEnv = "TPATCH_ADMISSION_REFUSAL_AUTH"
				cfg.TestCommand = ""
				if err := s.SaveConfig(cfg); err != nil {
					t.Fatal(err)
				}
				t.Setenv("TPATCH_ADMISSION_REFUSAL_AUTH", "fixture")
				if scenario == "accept-slot-alias" {
					slot := filepath.Join(featureDirPath(s, slug), filepath.FromSlash(receiptslot.FeatureRelPath(receiptslot.ManualKind)))
					if err := os.MkdirAll(filepath.Dir(slot), 0o755); err != nil {
						t.Fatal(err)
					}
					if err := os.Link(filepath.Join(root, "shared.txt"), slot); err != nil {
						t.Skipf("hard links unavailable: %v", err)
					}
				}
				var statusBefore []byte
				if scenario == "partial-state-alias" {
					statusPath := filepath.Join(featureDirPath(s, slug), "status.json")
					if statusBefore, err = os.ReadFile(statusPath); err != nil {
						t.Fatal(err)
					}
					slot := filepath.Join(featureDirPath(s, slug), filepath.FromSlash(receiptslot.FeatureRelPath(receiptslot.ManualKind)))
					if err := os.MkdirAll(filepath.Dir(slot), 0o755); err != nil {
						t.Fatal(err)
					}
					if err := os.Link(statusPath, slot); err != nil {
						t.Skipf("hard links unavailable: %v", err)
					}
				}
				publication := strings.HasPrefix(scenario, "publication-")
				var publicationSlot string
				if publication {
					publicationSlot = filepath.Join(featureDirPath(s, slug), filepath.FromSlash(receiptslot.FeatureRelPath(receiptslot.ManualKind)))
					if err := os.MkdirAll(filepath.Dir(publicationSlot), 0o755); err != nil {
						t.Fatal(err)
					}
					if err := os.WriteFile(publicationSlot, []byte("receipt\n"), 0o644); err != nil {
						t.Fatal(err)
					}
					artifact := "recipe-coverage.json"
					if scenario == "publication-capture-alias" {
						artifact = "recipe-capture-event.json"
					}
					if err := os.Link(publicationSlot, filepath.Join(featureDirPath(s, slug), "artifacts", artifact)); err != nil {
						t.Skipf("hard links unavailable: %v", err)
					}
				}
				resolveCalls := 0
				oldTransport := http.DefaultTransport
				http.DefaultTransport = rgaS4OfflineTransport(func(req *http.Request) (*http.Response, error) {
					if req.URL.Host != "admission-refusal.invalid" || req.URL.Path != "/v1/chat/completions" || req.Method != http.MethodPost {
						return nil, fmt.Errorf("unexpected offline fixture request: %s %s", req.Method, req.URL)
					}
					defer req.Body.Close()
					var input struct {
						Messages []struct {
							Content string `json:"content"`
						} `json:"messages"`
					}
					if err := json.NewDecoder(req.Body).Decode(&input); err != nil {
						return nil, err
					}
					content := `{"verdict":"unclear"}`
					for _, message := range input.Messages {
						if strings.Contains(message.Content, "# File: shared.txt") {
							content = "a\nB-merged\nc\n"
							resolveCalls++
							if scenario == "resolver-barrier" {
								txn := filepath.Join(root, filepath.FromSlash(recipereceipt.RecipeLaneRoot), slug, "recipe-txn")
								if err := os.MkdirAll(txn, 0o755); err != nil {
									return nil, err
								}
								if err := os.WriteFile(filepath.Join(txn, "journal.json"), []byte("{}"), 0o600); err != nil {
									return nil, err
								}
							}
						}
					}
					body, err := json.Marshal(map[string]any{
						"choices": []any{map[string]any{"message": map[string]string{"content": content}}},
					})
					if err != nil {
						return nil, err
					}
					return &http.Response{StatusCode: http.StatusOK, Header: http.Header{"Content-Type": {"application/json"}},
						Body: io.NopCloser(bytes.NewReader(body)), Request: req}, nil
				})
				t.Cleanup(func() { http.DefaultTransport = oldTransport })
				before := reconcileRefusalBytes(t, root, slug)
				var stdout, stderr bytes.Buffer
				cmd := buildRootCmd()
				cmd.SetOut(&stdout)
				cmd.SetErr(&stderr)
				cmd.SetArgs([]string{"reconcile", slug, "--path", root, "--upstream-ref", "origin/main", "--resolve", "--apply", "--allow-dirty", "--format", format})
				err = cmd.Execute()
				if resolveCalls != 1 {
					t.Fatalf("fixture did not reach the resolver once: calls=%d err=%v", resolveCalls, err)
				}
				switch scenario {
				case "accept-slot-alias", "publication-capture-alias", "publication-coverage-alias", "partial-state-alias":
					if refusal, ok := recipereceipt.AsSlotProtectedError(err); !ok || !refusal.Alias || refusal.Feature != slug {
						t.Fatalf("want typed slot alias refusal, got %v", err)
					}
				case "resolver-barrier":
					if _, ok := recipereceipt.AsBarrierError(err); !ok {
						t.Fatalf("want typed barrier refusal, got %v", err)
					}
				}
				if code := exitCodeFor(err); code != 2 {
					t.Fatalf("refusal exit code = %d, want 2 (err=%v)", code, err)
				}
				if strings.Contains(stdout.String(), "Reconciled") || strings.Contains(stdout.String(), `"outcome"`) {
					t.Fatalf("%s route reported a reconcile result: %q", format, stdout.String())
				}
				if scenario == "partial-state-alias" {
					if !errors.Is(err, workflow.ErrAcceptAfterWrite) || errors.Is(err, workflow.ErrCoveragePublication) {
						t.Fatalf("lost post-write accept classification: %v", err)
					}
					if got, err := os.ReadFile(filepath.Join(root, "shared.txt")); err != nil || string(got) != "a\nB-merged\nc" {
						t.Fatalf("fixture did not accept files before the status write: %q %v", got, err)
					}
					patch, patchErr := s.ReadFeatureFile(slug, "artifacts/post-apply.patch")
					if patchErr != nil || !strings.Contains(patch, "+B-merged") {
						t.Fatalf("fixture did not refresh canonical patch: %q %v", patch, patchErr)
					}
					// The protected status target refuses every write.
					got, err := os.ReadFile(filepath.Join(featureDirPath(s, slug), "status.json"))
					if err != nil || !bytes.Equal(got, statusBefore) {
						t.Fatalf("protected status target changed: %q %v", got, err)
					}
					return
				}
				if publication {
					if !errors.Is(err, workflow.ErrCoveragePublication) {
						t.Fatalf("lost publication classification: %v", err)
					}
					state, stateErr := s.LoadFeatureStatus(slug)
					if stateErr != nil || state.State != store.StateBlocked || state.Reconcile.ShadowPath == "" {
						t.Fatalf("post-write failure lost blocked recovery state: %+v %v", state, stateErr)
					}
					patch, patchErr := s.ReadFeatureFile(slug, "artifacts/post-apply.patch")
					if patchErr != nil || !strings.Contains(patch, "+B-merged") {
						t.Fatalf("fixture did not refresh canonical patch: %q %v", patch, patchErr)
					}
					shadow := state.Reconcile.ShadowPath
					if _, err := os.Stat(shadow); err != nil {
						t.Fatalf("missing recovery shadow: %v", err)
					}
					reject := buildRootCmd()
					reject.SetOut(&stdout)
					reject.SetErr(&stderr)
					reject.SetArgs([]string{"reconcile", "--path", root, "--reject", slug})
					if err := reject.Execute(); err != nil {
						t.Fatalf("recorded recovery cannot reject the shadow: %v", err)
					}
					state, stateErr = s.LoadFeatureStatus(slug)
					if stateErr != nil || state.Reconcile.ShadowPath != "" {
						t.Fatalf("reject did not clear shadow pointer: %+v %v", state, stateErr)
					}
					if _, err := os.Stat(shadow); !os.IsNotExist(err) {
						t.Fatalf("reject did not prune shadow: %v", err)
					}
					if got, err := os.ReadFile(filepath.Join(root, "shared.txt")); err != nil || string(got) != "a\nB-merged\nc" {
						t.Fatalf("accepted files were lost: %q %v", got, err)
					}
					if got, err := os.ReadFile(publicationSlot); err != nil || string(got) != "receipt\n" {
						t.Fatalf("publication changed receipt: %q %v", got, err)
					}
					return
				}
				after := reconcileRefusalBytes(t, root, slug)
				for key, value := range before {
					if after[key] != value {
						t.Errorf("refused run changed %s", key)
					}
				}
				for key := range after {
					if _, ok := before[key]; !ok {
						t.Errorf("refused run wrote %s", key)
					}
				}
				state, stateErr := s.LoadFeatureStatus(slug)
				if stateErr != nil || state.State != store.StateApplied {
					t.Fatalf("refused run moved feature state: %+v %v", state, stateErr)
				}
			})
		}
	}
}
