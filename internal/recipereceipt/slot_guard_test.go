package recipereceipt

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/tesseracode/tesserapatch/internal/receiptslot"
)

// TestSlotGuardDelegates pins the recipereceipt names of the slot guard
// to the workspace-wide guard in receiptslot, which owns the resolution
// table (receiptslot_test.go): one code, one error type, the same exit
// classes, and the slot layout SlotPath derives for each recipe kind.
func TestSlotGuardDelegates(t *testing.T) {
	if CodeSlotProtected != "receipt-slot-protected" {
		t.Fatalf("CodeSlotProtected = %q", CodeSlotProtected)
	}
	kinds := []ReceiptKind{KindManualRecipeAcceptance, KindLegacyRecipeAdoption}
	var names []string
	for _, kind := range kinds {
		rel, err := SlotPath(kind)
		if err != nil {
			t.Fatal(err)
		}
		if rel != receiptslot.FeatureRelPath(string(kind)) {
			t.Fatalf("SlotPath(%s) = %q, receiptslot protects %q", kind, rel, receiptslot.FeatureRelPath(string(kind)))
		}
		names = append(names, string(kind))
	}
	if !slices.Equal(names, receiptslot.Kinds()) {
		t.Fatalf("recipe kinds %v, receiptslot protects %v", names, receiptslot.Kinds())
	}

	base, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	slot := filepath.Join(base, ".tpatch", "features", "demo", filepath.FromSlash(receiptslot.FeatureRelPath(receiptslot.LegacyKind)))
	if err := os.MkdirAll(filepath.Dir(slot), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(slot, []byte("{}"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := CheckSlotWrite(base, filepath.Join(base, "README.md")); err != nil {
		t.Fatalf("CheckSlotWrite(ordinary file) = %v", err)
	}

	err = fmt.Errorf("edit: %w", CheckSlotWrite(base, slot))
	p, ok := AsSlotProtectedError(err)
	if !ok {
		t.Fatalf("AsSlotProtectedError(%v) found no refusal", err)
	}
	var direct *receiptslot.ProtectedError
	if !errors.As(err, &direct) || direct != p {
		t.Fatal("SlotProtectedError is not receiptslot.ProtectedError")
	}
	if p.Kind != string(KindLegacyRecipeAdoption) || p.Feature != "demo" || p.Alias || p.Dir || p.Exit() != ExitPolicy {
		t.Fatalf("refusal = %+v (exit %d), want the named legacy slot of demo, exit %d", p, p.Exit(), ExitPolicy)
	}
	if !strings.HasPrefix(p.Error(), CodeSlotProtected+": .tpatch/features/demo/") {
		t.Fatalf("refusal text = %q", p.Error())
	}
	if unresolved := (&SlotProtectedError{Target: "x", Err: errors.New("boom")}); unresolved.Exit() != ExitIO {
		t.Fatalf("unresolved refusal exits %d, want %d", unresolved.Exit(), ExitIO)
	}
	if _, ok := AsSlotProtectedError(errors.New("other")); ok {
		t.Fatal("AsSlotProtectedError matched an unrelated error")
	}
	if DisplayPath("a b") != receiptslot.DisplayPath("a b") {
		t.Fatal("DisplayPath does not delegate")
	}
}
