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
	// FinalInstalled is set when the final slot holds the requested
	// bytes and mode. With CodeUncertainDurability the final file is
	// visible but its synchronization was not acknowledged; with
	// CodeCleanupIncomplete it is durable and only bounded cleanup
	// remains. Neither case is ever rolled back.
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

func refusef(code Code, format string, args ...any) *Error {
	return &Error{Code: code, Detail: fmt.Sprintf(format, args...)}
}

func ioError(err error, format string, args ...any) *Error {
	return &Error{Code: CodeIO, Detail: fmt.Sprintf(format, args...), Err: err}
}
