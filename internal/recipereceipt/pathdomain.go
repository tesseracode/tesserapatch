package recipereceipt

import "strings"

// Representable-target bounds (F7). Every supported filesystem limits a
// component to 255 bytes; this ASCII-only domain makes bytes equal
// characters, so 255 is exact, not an estimate. The repo-relative bound
// is a conservative product limit, not a host one. A bound that depends
// on the host's absolute checkout root (PATH_MAX, MAX_PATH) needs the
// captured root and belongs to slice 1b's host capture: it must check
// len(root)+1+len(path) before compatible.
const (
	MaxPathComponentBytes = 255
	MaxRelativePathBytes  = 1024
)

var windowsReservedStems = map[string]bool{
	"CON": true, "PRN": true, "AUX": true, "NUL": true, "CONIN$": true, "CONOUT$": true,
}

// componentProblem returns why seg is outside the first-slice component
// domain (A7.2 "Path domain for new proofs"), or "". The domain is
// printable ASCII with no Windows-forbidden character, no empty, "." or
// ".." name, no trailing space or dot and no Windows reserved basename
// (also before an extension). Names in it are not changed by Unicode
// folding, normalization, ignorable code points or NTFS stripping.
func componentProblem(seg string) string {
	if seg == "" || seg == "." || seg == ".." {
		return "empty, . or .. segment"
	}
	for i := 0; i < len(seg); i++ {
		c := seg[i]
		if c < 0x20 || c > 0x7e {
			return "only printable ASCII is admitted"
		}
		if strings.IndexByte(`/\:<>"|?*`, c) >= 0 {
			return "character " + quoteByte(c) + " is not admitted"
		}
	}
	if strings.HasSuffix(seg, " ") || strings.HasSuffix(seg, ".") {
		return "segment ends in space or dot"
	}
	stem, _, _ := strings.Cut(seg, ".")
	stem = strings.ToUpper(strings.TrimRight(stem, " "))
	if windowsReservedStems[stem] || (len(stem) == 4 && (strings.HasPrefix(stem, "COM") || strings.HasPrefix(stem, "LPT")) && stem[3] >= '0' && stem[3] <= '9') {
		return "Windows reserved name"
	}
	return ""
}

func quoteByte(c byte) string { return "'" + string(rune(c)) + "'" }

func asciiLower(s string) string {
	for i := 0; i < len(s); i++ {
		if c := s[i]; c >= 'A' && c <= 'Z' {
			b := []byte(s)
			for j := i; j < len(b); j++ {
				if b[j] >= 'A' && b[j] <= 'Z' {
					b[j] += 'a' - 'A'
				}
			}
			return string(b)
		}
	}
	return s
}

// shortChar reports an 8.3-legal character other than '.', ' ' and '~'.
func shortChar(c byte) bool {
	switch {
	case c >= 'A' && c <= 'Z', c >= 'a' && c <= 'z', c >= '0' && c <= '9':
		return true
	}
	return strings.IndexByte("!#$%&'()-@^_`{}", c) >= 0
}

// shortNameParts recognizes a plausible NTFS 8.3 short name, case
// insensitively: BASE "~" DIGITS ["." EXT] with BASE 1–6 short
// characters, DIGITS 1–6 decimal digits, BASE~DIGITS at most 8
// characters and EXT 1–3 short characters, nothing else. So
// "PROGRA~1", "GIT~1" and "ABCDEF~1.TXT" are short names, while
// "release~1-notes.txt", "abc~1-notes.txt" and "a~b" are not.
func shortNameParts(name string) (base, ext string, ok bool) {
	tilde := strings.IndexByte(name, '~')
	if tilde < 1 || tilde > 6 {
		return "", "", false
	}
	for i := 0; i < tilde; i++ {
		if !shortChar(name[i]) {
			return "", "", false
		}
	}
	i := tilde + 1
	for i < len(name) && name[i] >= '0' && name[i] <= '9' {
		i++
	}
	if digits := i - tilde - 1; digits < 1 || digits > 6 || i > 8 {
		return "", "", false
	}
	if i < len(name) {
		ext = name[i:]
		if ext[0] != '.' || len(ext) < 2 || len(ext) > 4 {
			return "", "", false
		}
		ext = ext[1:]
		for j := 0; j < len(ext); j++ {
			if !shortChar(ext[j]) {
				return "", "", false
			}
		}
	}
	return strings.ToUpper(name[:tilde]), strings.ToUpper(ext), true
}

func isUpperHex(s string) bool {
	for i := 0; i < len(s); i++ {
		if c := s[i]; !(c >= '0' && c <= '9' || c >= 'A' && c <= 'F') {
			return false
		}
	}
	return true
}

// shortNameKeys returns the compatibility keys of a plausible short
// name: its normal (base) key and, when BASE ends in four hex digits
// after one or two characters, its hashed key (NTFS's collision form,
// for example "TE021F~1.TXT").
func shortNameKeys(name string) []string {
	base, ext, ok := shortNameParts(name)
	if !ok {
		return nil
	}
	keys := []string{"N" + base + "\x00" + ext}
	if n := len(base); n >= 5 && isUpperHex(base[n-4:]) {
		keys = append(keys, "H"+base[:n-4]+"\x00"+ext)
	}
	return keys
}

// map83 maps one long-name character to its 8.3 spelling.
func map83(c byte) byte {
	if c >= 'a' && c <= 'z' {
		return c - ('a' - 'A')
	}
	if shortChar(c) {
		return c
	}
	return '_'
}

// aliasKeys returns every key a short name compatible with long could
// carry. Conservatively, a short name is compatible when its BASE is a
// 1–6 character prefix (or, in hashed form, its 1–2 character prefix)
// of long's characters with dots and spaces removed, mapped to 8.3, and
// its EXT is empty or a 1–3 character prefix of any dot-separated
// segment of long. A superset of the names Windows generates is safe:
// it only refuses more.
func aliasKeys(long string) []string {
	var stem []byte
	for i := 0; i < len(long); i++ {
		if c := long[i]; c != '.' && c != ' ' {
			stem = append(stem, map83(c))
		}
	}
	exts := []string{""}
	for i := 0; i < len(long); i++ {
		if long[i] != '.' {
			continue
		}
		var seg []byte
		for j := i + 1; j < len(long) && long[j] != '.' && len(seg) < 3; j++ {
			if long[j] != ' ' {
				seg = append(seg, map83(long[j]))
			}
		}
		for k := 1; k <= len(seg); k++ {
			exts = append(exts, string(seg[:k]))
		}
	}
	var keys []string
	for k := 1; k <= 6 && k <= len(stem); k++ {
		for _, e := range exts {
			keys = append(keys, "N"+string(stem[:k])+"\x00"+e)
			if k <= 2 {
				keys = append(keys, "H"+string(stem[:k])+"\x00"+e)
			}
		}
	}
	return keys
}
