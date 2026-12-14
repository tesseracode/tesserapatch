//go:build (!linux || android) && (!darwin || ios)

package bindingcorrect

// Windows and every other host are unsupported (OL-D107 decision 7);
// assessment refuses before any read.
var hostSupported = false

func isShapeRefusal(error) bool { return false }
