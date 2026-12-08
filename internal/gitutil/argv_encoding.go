package gitutil

import (
	"runtime"
	"strings"
	"unicode/utf8"
)

// Platform argv encoding (ADR-013 Amendment 5 D49, "Platform argv
// encoding"). On Windows, os/exec builds a UTF-16 command line, so an
// argument that is not valid UTF-8 reaches git with each invalid byte
// replaced by U+FFFD: an include pattern or pathspec could then select a
// lookalike path, or nothing, and a replay compare could report a false
// "equal". No byte-transparent channel exists for `apply --include` or
// `diff-index -- <paths>` at the Git floor, so the evidence helpers that
// put repository paths on the command line refuse such operands and
// return an unanswered result without running git. A NUL byte cannot be
// passed on any platform. Elsewhere argv is byte-transparent and every
// other operand is passed unchanged.

// argvReencodes is true where process arguments are re-encoded (UTF-16)
// on their way to the child. Tests substitute it through
// SetArgvReencodesForTest.
var argvReencodes = runtime.GOOS == "windows"

// SetArgvReencodesForTest makes the helpers behave as on a platform whose
// process arguments are (true) or are not (false) re-encoded, and
// returns a function restoring the previous setting. Production never
// calls it.
func SetArgvReencodesForTest(on bool) (restore func()) {
	prev := argvReencodes
	argvReencodes = on
	return func() { argvReencodes = prev }
}

// ArgvCarries reports whether arg reaches a child process byte-for-byte
// on this platform: it contains no NUL byte and, where arguments are
// re-encoded, it is valid UTF-8.
func ArgvCarries(arg string) bool {
	if strings.IndexByte(arg, 0) >= 0 {
		return false
	}
	return !argvReencodes || utf8.ValidString(arg)
}

// argvUnsafeRefusal is the stderr of a helper that refused a path operand
// ArgvCarries rejects. It is a fixed text: it names no path and matches
// neither IsMissingObjectError nor IsNetworkFetchError, so callers keep
// treating the result as an execution failure, never as an answer.
const argvUnsafeRefusal = "tpatch: a path operand is not valid UTF-8 or contains NUL and cannot pass unchanged through this platform's command line; git was not run"

// argvRefuses reports whether any of paths fails ArgvCarries.
func argvRefuses(paths []string) bool {
	for _, p := range paths {
		if !ArgvCarries(p) {
			return true
		}
	}
	return false
}
