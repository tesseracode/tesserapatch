package workflow

import (
	"fmt"
	"slices"

	"github.com/tesseracode/tesserapatch/internal/recipereceipt"
)

// NativeIntroduction records a reachable addition and endpoint equality,
// not continuous ownership, a last writer, or authority to retire a patch.
type NativeIntroduction struct {
	Target, Introduction, Parent string
	Files                        []NativeFile
}

type NativeFile struct {
	Path, Mode, OID string
}

// InspectNativeIntroduction requires a single-parent addition. Files are
// sorted by exact Git path. Deletion and re-addition can match the endpoints.
// Each distinct matching blob must be locally readable within the budget.
func InspectNativeIntroduction(repo *recipereceipt.Repo, target, introduction string, paths []string) (NativeIntroduction, error) {
	return inspectNativeIntroduction(repo, target, introduction, paths, recipereceipt.NewBudget(), true)
}

func inspectNativeIntroduction(repo *recipereceipt.Repo, target, introduction string, paths []string, budget *recipereceipt.Budget, checkReachability bool) (NativeIntroduction, error) {
	var zero NativeIntroduction
	if len(paths) == 0 || len(paths) > recipereceipt.MaxOperations {
		return zero, fmt.Errorf("native introduction: invalid path count")
	}
	if err := repo.CheckHistory(); err != nil {
		return zero, err
	}
	info, err := repo.ReadCommit(introduction, budget)
	if err != nil {
		return zero, err
	}
	if len(info.Parents) != 1 {
		return zero, fmt.Errorf("native introduction: expected one parent")
	}
	end, err := repo.ReadCommit(target, budget)
	if err != nil {
		return zero, err
	}
	if checkReachability {
		reachable, err := repo.IsAncestor(info.OID, end.OID)
		if err != nil {
			return zero, err
		}
		if !reachable {
			return zero, fmt.Errorf("native introduction: ancestry not established")
		}
	}
	out := NativeIntroduction{Target: end.OID, Introduction: info.OID, Parent: info.Parents[0]}
	before, err := repo.NewCommittedReader(out.Parent, budget)
	if err != nil {
		return zero, err
	}
	added, err := repo.NewCommittedReader(out.Introduction, budget)
	if err != nil {
		return zero, err
	}
	current, err := repo.NewCommittedReader(out.Target, budget)
	if err != nil {
		return zero, err
	}
	ordered := slices.Clone(paths)
	slices.Sort(ordered)
	verified := make(map[string]bool)
	for i, path := range ordered {
		if i > 0 && path == ordered[i-1] {
			return zero, fmt.Errorf("native introduction: duplicate path %q", path)
		}
		old, err := before.Lookup(path, recipereceipt.MaxFileBytes, false)
		if err != nil {
			return zero, err
		}
		if old.Kind != recipereceipt.EntryAbsent {
			return zero, fmt.Errorf("native introduction: %q already existed", path)
		}
		a, err := added.Lookup(path, recipereceipt.MaxFileBytes, false)
		if err != nil {
			return zero, err
		}
		b, err := current.Lookup(path, recipereceipt.MaxFileBytes, false)
		if err != nil {
			return zero, err
		}
		if a.Kind != recipereceipt.EntryBlob || a.Mode != recipereceipt.CommittedModeRegular || b.Kind != a.Kind || b.Mode != a.Mode || b.OID != a.OID {
			return zero, fmt.Errorf("native introduction: missing, unsupported or changed %q", path)
		}
		if !verified[a.OID] {
			if _, err := added.Lookup(path, recipereceipt.MaxFileBytes, true); err != nil {
				return zero, err
			}
			verified[a.OID] = true
		}
		out.Files = append(out.Files, NativeFile{path, a.Mode, a.OID})
	}
	return out, nil
}
