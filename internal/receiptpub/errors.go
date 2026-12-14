package receiptpub

import (
	"errors"
	"fmt"
)

// Code is a stable refusal or failure code.
type Code string

// Codes returned in *Error. Policy refusals exit 2; usage errors, I/O
// failures, link failures, uncertain durability and incomplete cleanup
// exit 1.
const (
	CodeUsage                 Code = "usage"
	CodeLimitExceeded         Code = "limit-exceeded"
	CodeEnvelopeInvalid       Code = "envelope-invalid"
	CodeFeatureMissing        Code = "feature-missing"
	CodeUnsupportedFilesystem Code = "unsupported-filesystem"
	CodeCrossDevice           Code = "cross-device"
	CodeConflict              Code = "conflict"
	CodePending               Code = "pending"
	CodeResidue               Code = "residue"
	CodeCleanupRequired       Code = "cleanup-required"
	CodeNotApplicable         Code = "not-applicable"
	CodeJournalMismatch       Code = "journal-mismatch"
	CodeRevalidationFailed    Code = "revalidation-failed"
	CodeRecheckFailed         Code = "recheck-failed"
	CodeLinkFailed            Code = "link-failed"
	CodeUncertainDurability   Code = "uncertain-durability"
	CodeCleanupIncomplete     Code = "cleanup-incomplete"
	CodeIO                    Code = "io"
)

// Exit classes.
const (
	ExitIO     = 1
	ExitPolicy = 2
)

// Error is the typed error every exported operation returns.
type Error struct {
	Code Code
	// Reason refines CodeConflict.
	Reason Reason
	Detail string
	Err    error
	// FinalInstalled records that a final was observed, not that its live
	// name or bytes remain stable after an error. Uncertain durability is
	// never acknowledged. CleanupIncomplete is finished by rerunning
	// Cleanup: journal-backed while the journal remains, sync-only once it
	// is gone (OL-D110). Neither case is rolled back. When either wraps a
	// conflict (see ConflictOf), the evidence is preserved and refused by
	// every later operation; rerunning does not resolve it.
	FinalInstalled bool
}

func (e *Error) Error() string {
	msg := "receiptpub: " + string(e.Code)
	if e.Reason != "" {
		msg += " (" + string(e.Reason) + ")"
	}
	if e.Detail != "" {
		msg += ": " + e.Detail
	}
	if e.Err != nil {
		msg += ": " + e.Err.Error()
	}
	return msg
}

func (e *Error) Unwrap() error { return e.Err }

// Exit returns the process exit class for the error.
func (e *Error) Exit() int {
	switch e.Code {
	case CodeUsage, CodeIO, CodeUncertainDurability, CodeCleanupIncomplete, CodeLinkFailed:
		return ExitIO
	}
	return ExitPolicy
}

// CodeOf returns err's code, or "" when err is not an *Error.
func CodeOf(err error) Code {
	var e *Error
	if errors.As(err, &e) {
		return e.Code
	}
	return ""
}

// ReasonOf returns err's conflict reason, or "".
func ReasonOf(err error) Reason {
	var e *Error
	if errors.As(err, &e) {
		return e.Reason
	}
	return ""
}

// ConflictOf reports whether err or any error it wraps is a CodeConflict
// and returns that conflict's reason. Drift found after the final becomes
// visible is returned under CodeUncertainDurability or CodeCleanupIncomplete
// with the conflict wrapped; CodeOf and ReasonOf report only the outer
// error. Callers must check ConflictOf (or re-Inspect) before advising a
// rerun: a wrapped conflict is preserved evidence, not retryable work.
func ConflictOf(err error) (Reason, bool) {
	for err != nil {
		switch e := err.(type) {
		case *Error:
			if e.Code == CodeConflict {
				return e.Reason, true
			}
		case *pathError:
			return e.reason, true
		}
		err = errors.Unwrap(err)
	}
	return "", false
}

func refusef(code Code, format string, args ...any) *Error {
	return &Error{Code: code, Detail: fmt.Sprintf(format, args...)}
}

func ioError(err error, format string, args ...any) *Error {
	return &Error{Code: CodeIO, Detail: fmt.Sprintf(format, args...), Err: err}
}
