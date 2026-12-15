//go:build (!linux || android) && (!darwin || ios)

package bindingcorrect

import "io/fs"

func sameChangeTime(a, b fs.FileInfo) bool { return false }

// Windows and every other host are unsupported (OL-D114 decision D1,
// following the shipped recipeassess host gate): their native snapshot
// is not qualified, so assessment refuses before any read.
var hostSupported = false

const hostPathMax = 0

func isShapeRefusal(error) bool { return false }
