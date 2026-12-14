package recipereceipt

import (
	"path/filepath"
	"strings"
)

// Worktree discovery is read-only and bounded. Fail closed for a missing
// registered worktree rather than guessing that its path is safe scratch.
func (r *Repo) correctionWorktreeRoots() ([]string, error) {
	res, err := r.run(CodeWorkspaceUnsafe, nil, MaxFileBytes, "worktree", "list", "--porcelain", "-z")
	if err != nil {
		return nil, err
	}
	if res.exit != 0 {
		return nil, r.historyFailure("worktree list", res)
	}
	var roots []string
	for _, field := range strings.Split(string(res.out), "\x00") {
		if root, ok := strings.CutPrefix(field, "worktree "); ok {
			if !filepath.IsAbs(root) {
				return nil, refuse(CodeWorkspaceUnsafe, "worktree list returned a non-absolute path")
			}
			roots = append(roots, root)
			if len(roots) > 4096 {
				return nil, refuse(CodeLimitExceeded, "more than 4096 worktrees")
			}
		}
	}
	if len(roots) == 0 {
		return nil, refuse(CodeWorkspaceUnsafe, "worktree list returned no worktrees")
	}
	return roots, nil
}
