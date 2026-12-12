// Package recipereceipt implements the library half of ADR-013
// Amendment 7 (GH #19): the strict apply-recipe decoder, the recipe-kind
// identity receipt v1 codec (ADR-024 A2/A3 envelope), plan-token helpers
// and the literal gate proof plus ordered execution simulation at a
// validated base commit.
//
// The package is a leaf: it must not import internal/workflow,
// internal/cli or any store writer, so that workflow can import it.
// Nothing here writes to the repository or the store.
package recipereceipt

import (
	"errors"
	"fmt"
)

// Code is a stable A7.5 reason code.
type Code string

// Stable A7.5 reason codes used by this package (ADR-013 A7.5 ladder).
const (
	CodeUsage               Code = "usage"
	CodeSlugInvalid         Code = "slug-invalid"
	CodeWorkspaceUnsafe     Code = "workspace-unsafe"
	CodeRecipeAbsent        Code = "recipe-absent"
	CodeLimitExceeded       Code = "limit-exceeded"
	CodeRecipeInvalid       Code = "recipe-invalid"
	CodeOwnerMismatch       Code = "owner-mismatch"
	CodeOperationInvalid    Code = "operation-invalid"
	CodePathUnsafe          Code = "path-unsafe"
	CodeGateMalformed       Code = "gate-malformed"
	CodePrerequisiteInvalid Code = "prerequisite-invalid"
	CodeBindingMalformed    Code = "binding-malformed"
	CodeBindingConflict     Code = "binding-conflict"
	CodeBaseMissing         Code = "base-missing"
	CodeBaseAmbiguous       Code = "base-ambiguous"
	CodeBaseInvalid         Code = "base-invalid"
	CodeBaseSourceConflict  Code = "base-source-conflict"
	CodeHistoryUnavailable  Code = "history-unavailable"
	CodeBaseNotCommit       Code = "base-not-commit"
	CodeBaseUnreachable     Code = "base-unreachable"
	CodeGateDisagrees       Code = "gate-disagrees"
	CodeProofUnsupported    Code = "proof-unsupported"
	CodeProofFailed         Code = "proof-failed"
)

// Exit classes from A7.5: policy refusals exit 2; usage errors and
// unexpected host/system/I/O failures exit 1 with the cause retained.
const (
	ExitIO     = 1
	ExitPolicy = 2
)

// Refusal is a typed A7 refusal. Op is the one-based recipe operation
// index (0 when the refusal is not about one operation).
type Refusal struct {
	Code   Code
	Exit   int
	Op     int
	Field  string
	Detail string
	Err    error
}

func (r *Refusal) Error() string {
	msg := string(r.Code)
	if r.Op > 0 {
		msg += fmt.Sprintf(" (op %d", r.Op)
		if r.Field != "" {
			msg += " field " + r.Field
		}
		msg += ")"
	} else if r.Field != "" {
		msg += " (field " + r.Field + ")"
	}
	if r.Detail != "" {
		msg += ": " + r.Detail
	}
	if r.Err != nil {
		msg += ": " + r.Err.Error()
	}
	return msg
}

func (r *Refusal) Unwrap() error { return r.Err }

// AsRefusal extracts a *Refusal from err.
func AsRefusal(err error) (*Refusal, bool) {
	var r *Refusal
	if errors.As(err, &r) {
		return r, true
	}
	return nil, false
}

// CodeOf returns err's reason code, or "" when err is not a Refusal.
func CodeOf(err error) Code {
	if r, ok := AsRefusal(err); ok {
		return r.Code
	}
	return ""
}

func refuse(code Code, format string, args ...any) *Refusal {
	return &Refusal{Code: code, Exit: ExitPolicy, Detail: fmt.Sprintf(format, args...)}
}

func refuseOp(code Code, op int, field, format string, args ...any) *Refusal {
	return &Refusal{Code: code, Exit: ExitPolicy, Op: op, Field: field, Detail: fmt.Sprintf(format, args...)}
}

func ioFailure(code Code, err error, format string, args ...any) *Refusal {
	return &Refusal{Code: code, Exit: ExitIO, Detail: fmt.Sprintf(format, args...), Err: err}
}
