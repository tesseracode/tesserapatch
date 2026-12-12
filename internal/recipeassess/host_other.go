//go:build (!linux || android) && (!darwin || ios)

package recipeassess

// Windows and every other host are unsupported until their native
// snapshot is separately qualified; assessment refuses before any read.
var hostSupported = false

const hostPathMax = 0

func isShapeRefusal(error) bool { return false }
