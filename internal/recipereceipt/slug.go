package recipereceipt

import (
	"errors"
	"strings"
)

var errNotCanonicalSlug = errors.New("not a canonical tpatch slug")

// CanonicalSlug accepts exactly the closed tpatch feature-slug grammar of
// intent.CanonicalSlug, which A7.2 step 1 and A7.5 row 1 name, without
// rewriting the input.
//
// The package keeps its own copy because AVP-134 limits which files may
// import internal/intent. TestCanonicalSlugMatchesIntent pins the two
// grammars together, so a change to either one fails the tests.
func CanonicalSlug(raw string) (string, error) {
	if len(raw) == 0 || len(raw) > 60 || reservedDeviceSlug(raw) {
		return "", errNotCanonicalSlug
	}
	segmentStart := true
	for _, b := range []byte(raw) {
		if b == '-' {
			if segmentStart {
				return "", errNotCanonicalSlug
			}
			segmentStart = true
			continue
		}
		if !(b >= 'a' && b <= 'z' || b >= '0' && b <= '9') {
			return "", errNotCanonicalSlug
		}
		segmentStart = false
	}
	if segmentStart {
		return "", errNotCanonicalSlug
	}
	return raw, nil
}

func reservedDeviceSlug(slug string) bool {
	switch strings.ToUpper(slug) {
	case "CON", "PRN", "AUX", "NUL",
		"COM1", "COM2", "COM3", "COM4", "COM5", "COM6", "COM7", "COM8", "COM9",
		"LPT1", "LPT2", "LPT3", "LPT4", "LPT5", "LPT6", "LPT7", "LPT8", "LPT9":
		return true
	default:
		return false
	}
}
