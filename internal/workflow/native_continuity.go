package workflow

import (
	"fmt"
	"strings"

	"github.com/tesseracode/tesserapatch/internal/recipereceipt"
)

// NativeContinuity describes committed entries only. Side tips are checked
// for absence, not their histories. This is not attribution or retirement.
type NativeContinuity struct {
	NativeIntroduction
	FirstParentSteps, SideTips int
}

// InspectNativeContinuity requires unchanged entries along the first-parent
// chain from the selected addition, not merely ancestor reachability.
// Even identical side entries refuse; deletions before a side tip can pass.
func InspectNativeContinuity(root, target, introduction string, paths []string) (NativeContinuity, error) {
	repo, err := recipereceipt.OpenRepo(root)
	if err != nil {
		return NativeContinuity{}, err
	}
	return inspectNativeContinuity(repo, target, introduction, paths, 64, recipereceipt.NewBudget())
}

func inspectNativeContinuity(repo *recipereceipt.Repo, target, introduction string, paths []string, remaining int, budget *recipereceipt.Budget) (NativeContinuity, error) {
	var zero NativeContinuity
	work := recipereceipt.MaxOperations
	if len(paths) > work {
		return zero, fmt.Errorf("native continuity: path work exceeded")
	}
	cost := 0
	for _, path := range paths {
		cost += 1 + strings.Count(path, "/")
		if cost > work/3 {
			return zero, fmt.Errorf("native continuity: path work exceeded")
		}
	}
	work -= 3 * cost
	// The bounded parent walk itself must establish reachability.
	start, err := inspectNativeIntroduction(repo, target, introduction, paths, budget, false)
	if err != nil {
		return zero, err
	}
	out := NativeContinuity{NativeIntroduction: start}
	check := func(id string, side bool) error {
		if cost > work {
			return fmt.Errorf("native continuity: path work exceeded")
		}
		work -= cost
		role := "first parent"
		if side {
			role = "side parent"
		}
		reader, err := repo.NewCommittedReader(id, budget)
		if err != nil {
			return fmt.Errorf("native continuity: %s %s: %w", role, id, err)
		}
		for _, f := range start.Files {
			entry, err := reader.Lookup(f.Path, recipereceipt.MaxFileBytes, false)
			if err != nil {
				return fmt.Errorf("native continuity: %s %s path %q: %w", role, id, f.Path, err)
			}
			if side {
				if entry.Kind != recipereceipt.EntryAbsent {
					return fmt.Errorf("native continuity: side parent %s contains %q", id, f.Path)
				}
			} else if entry.Kind != recipereceipt.EntryBlob || entry.Mode != f.Mode || entry.OID != f.OID {
				return fmt.Errorf("native continuity: interrupted at %s for %q", id, f.Path)
			}
		}
		return nil
	}
	for id := start.Target; id != start.Introduction; {
		if remaining <= 0 {
			return zero, fmt.Errorf("native continuity: parent limit exceeded")
		}
		info, err := repo.ReadCommit(id, budget)
		if err != nil {
			return zero, err
		}
		if len(info.Parents) == 0 {
			return zero, fmt.Errorf("native continuity: introduction not on first-parent chain")
		}
		if len(info.Parents) > remaining {
			return zero, fmt.Errorf("native continuity: parent limit exceeded")
		}
		remaining -= len(info.Parents)
		for _, side := range info.Parents[1:] {
			if side == start.Introduction {
				return zero, fmt.Errorf("native continuity: introduction encountered as side parent %s", side)
			}
			if err := check(side, true); err != nil {
				return zero, err
			}
			out.SideTips++
		}
		id = info.Parents[0]
		if id != start.Introduction {
			if err := check(id, false); err != nil {
				return zero, err
			}
		}
		out.FirstParentSteps++
	}
	return out, nil
}
