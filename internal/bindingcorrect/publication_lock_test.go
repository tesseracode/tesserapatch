//go:build (darwin && !ios) || (linux && !android)

package bindingcorrect

import (
	"os"
	"testing"

	"github.com/tesseracode/tesserapatch/internal/recipereceipt"
)

func TestCorrectionRejectsDriftAtLockBoundary(t *testing.T) {
	for _, boundary := range []string{"workspace", "native"} {
		t.Run(boundary, func(t *testing.T) {
			f, _, _ := caseA(t, "sha1")
			preview := f.run(demo)
			wantEligible(t, preview, demo)
			var snapshot map[string]entryState
			rep := mutate(Options{Path: f.root, Slug: demo, ArgCount: 1, AcceptPlan: preview.PlanID}, func(held string) {
				if held != boundary {
					return
				}
				for _, rel := range []string{".tpatch/locks/reconcile/demo.lock", ".tpatch/locks/worktree-mutation.lock"} {
					_, err := os.Lstat(f.path(rel))
					if (held == "workspace" && !os.IsNotExist(err)) || (held == "native" && err != nil) {
						t.Fatalf("unexpected lock state at %s: %s: %v", held, rel, err)
					}
				}
				f.write(".tpatch/config.yaml", "features_dependencies: true\n# drift under hold\n")
				// Exclude only the injected write and locks already created.
				snapshot = treeState(t, f.dir)
			})
			if snapshot == nil {
				t.Fatalf("did not reach %s: %+v", boundary, rep.Blockers)
			}
			assertSameTree(t, snapshot, treeState(t, f.dir))
			wantBlocked(t, rep, string(CodeStalePlan), recipereceipt.ExitPolicy)
		})
	}
}
