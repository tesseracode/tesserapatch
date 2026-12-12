package recipereceipt

import (
	"crypto/sha256"
	"encoding/hex"
	"strings"
)

const planDigestDomain = "tpatch.recipe-plan/v1"

// PlanToken is a parsed `rp_<64 hex>.ir_<64 hex>` plan ID (A7.4).
type PlanToken struct {
	PlanDigest string // bare lowercase hex
	ReceiptID  string // full "ir_..." ID
}

// String formats the token.
func (t PlanToken) String() string { return "rp_" + t.PlanDigest + "." + t.ReceiptID }

// ParsePlanToken accepts exactly ^rp_[0-9a-f]{64}\.ir_[0-9a-f]{64}$.
// Anything else is a row-1 usage error (exit 1).
func ParsePlanToken(s string) (PlanToken, error) {
	plan, receipt, ok := strings.Cut(s, ".")
	if !ok || !strings.HasPrefix(plan, "rp_") || !strings.HasPrefix(receipt, "ir_") ||
		!isLowerHex(plan[3:], 64) || !isLowerHex(receipt[3:], 64) {
		return PlanToken{}, &Refusal{Code: CodeUsage, Exit: ExitIO, Detail: "plan token must match ^rp_[0-9a-f]{64}\\.ir_[0-9a-f]{64}$"}
	}
	return PlanToken{PlanDigest: plan[3:], ReceiptID: receipt}, nil
}

// PlanDigest returns the lowercase hex SHA-256 over the plan domain,
// one NUL and the canonical plan (which must not contain its own ID).
// The plan's contents are defined by the caller (slice 1b).
func PlanDigest(plan Value) (string, error) {
	b, err := Canonical(plan)
	if err != nil {
		return "", err
	}
	h := sha256.New()
	h.Write([]byte(planDigestDomain))
	h.Write([]byte{0})
	h.Write(b)
	return hex.EncodeToString(h.Sum(nil)), nil
}

// NewPlanToken binds a canonical plan to the exact intended receipt ID.
func NewPlanToken(plan Value, receiptID string) (PlanToken, error) {
	if !strings.HasPrefix(receiptID, "ir_") || !isLowerHex(receiptID[3:], 64) {
		return PlanToken{}, refuse(CodeBindingMalformed, "receipt ID %q is malformed", receiptID)
	}
	digest, err := PlanDigest(plan)
	if err != nil {
		return PlanToken{}, err
	}
	return PlanToken{PlanDigest: digest, ReceiptID: receiptID}, nil
}
