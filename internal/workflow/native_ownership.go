package workflow

import (
	"fmt"
	"slices"

	"github.com/tesseracode/tesserapatch/internal/recipereceipt"
)

// NativeOwnerSelection is supplied independently of the proposal. Revision
// identifies an external review round, not a new patch generation.
type NativeOwnerSelection struct {
	Owner, Target, Introduction string
	Revision                    uint64
	Pin                         NativeScopePin
}

// NativeOwnerProposal names one prospective maintainer for the entire scope.
type NativeOwnerProposal struct {
	Owner    string
	Revision uint64
	Scope    NativeScope
}

// CompareNativeOwnerProposal checks consistency only. The caller must obtain
// the current selection independently on every use; nil means withdrawn or
// unavailable. This cannot authenticate a maintainer or grant ownership.
func CompareNativeOwnerProposal(root string, current *NativeOwnerSelection, proposed NativeOwnerProposal) (NativeOwnerProposal, error) {
	var zero NativeOwnerProposal
	if current == nil || current.Revision == 0 {
		return zero, fmt.Errorf("native owner: no current selection")
	}
	if _, err := recipereceipt.CanonicalSlug(current.Owner); err != nil || current.Owner == current.Pin.Feature {
		return zero, fmt.Errorf("native owner: expected a distinct canonical maintainer")
	}
	scope := proposed.Scope
	if proposed.Owner != current.Owner || proposed.Revision != current.Revision || scope.Pin != current.Pin ||
		scope.Continuity.Target != current.Target || scope.Continuity.Introduction != current.Introduction {
		return zero, fmt.Errorf("native owner: stale proposal")
	}
	fresh, err := InspectNativeScope(root, current.Target, current.Introduction, current.Pin)
	if err != nil {
		return zero, err
	}
	a, b := scope.Continuity, fresh.Continuity
	if scope.Patch != fresh.Patch || a.Parent != b.Parent || a.FirstParentSteps != b.FirstParentSteps ||
		a.SideTips != b.SideTips || !slices.Equal(a.Files, b.Files) {
		return zero, fmt.Errorf("native owner: scope differs from reconstruction")
	}
	return NativeOwnerProposal{Owner: current.Owner, Revision: current.Revision, Scope: fresh}, nil
}
