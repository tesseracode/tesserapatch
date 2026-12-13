package recipereceipt

import "github.com/tesseracode/tesserapatch/internal/receiptslot"

// CodeSlotProtected is the refusal code for an ordinary write or edit
// whose target is, resolves to, or would create a recipe identity
// receipt slot (ADR-013 A7.3, ADR-024 slot protection).
const CodeSlotProtected = receiptslot.Code

// SlotProtectedError refuses a write or edit that could create, modify
// or replace a recipe receipt slot of any feature. Err is set when
// protection could not be established, so the caller refuses rather
// than opens (exit ExitIO); otherwise it exits ExitPolicy.
type SlotProtectedError = receiptslot.ProtectedError

// AsSlotProtectedError finds a slot refusal anywhere in err's chain.
func AsSlotProtectedError(err error) (*SlotProtectedError, bool) {
	return receiptslot.AsProtectedError(err)
}

// CheckSlotWrite refuses when writing, creating, replacing or editing
// target could create, modify or replace a recipe receipt slot of any
// feature in the workspace rooted at root. See receiptslot.CheckWrite
// for what is compared and what cannot be seen.
func CheckSlotWrite(root, target string) error {
	return receiptslot.CheckWrite(root, target)
}
