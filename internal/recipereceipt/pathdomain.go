package recipereceipt

import "strings"

// Representable-target bounds (F7). Every supported filesystem limits a
// component to 255 bytes; this ASCII-only domain makes bytes equal
// characters, so 255 is exact, not an estimate. MaxRelativePathBytes is
// a conservative product limit on the repository-relative path, not a
// host limit, and on its own it does not make a path representable: on
// macOS PATH_MAX is 1024 bytes including the NUL, so a 1024-byte
// relative path fits under no root. A bound that depends on the host's
// absolute checkout root (PATH_MAX, Windows MAX_PATH) needs the captured
// root and belongs to slice 1b's host capture. Slice 1b MUST check
// len(root)+1+len(path) against the host limit for every target before
// it reports any target compatible; ValidatedBase and Prove do not.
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

// asciiEqualFold reports whether a and b are equal under ASCII case
// folding, without allocating.
func asciiEqualFold(a, b string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := 0; i < len(a); i++ {
		x, y := a[i], b[i]
		if x >= 'A' && x <= 'Z' {
			x += 'a' - 'A'
		}
		if y >= 'A' && y <= 'Z' {
			y += 'a' - 'A'
		}
		if x != y {
			return false
		}
	}
	return true
}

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

// shortChar reports a character Windows keeps in a generated 8.3 BASE
// or EXT: ASCII letters, digits and !#$%&'()-@^_`{}~. Windows' generator
// (RtlGenerate8dot3Name) also keeps '~' (N1); it drops '.' and ' ' and
// maps "*+,/:;<=>?[\]| to '_'.
func shortChar(c byte) bool {
	switch {
	case c >= 'A' && c <= 'Z', c >= 'a' && c <= 'z', c >= '0' && c <= '9':
		return true
	}
	return strings.IndexByte("!#$%&'()-@^_`{}~", c) >= 0
}

// shortNameParts recognizes a plausible NTFS 8.3 short name, case
// insensitively: BASE "~" DIGITS ["." EXT] with nothing else. The
// generated "~DIGITS" tail is the LAST '~' of the part before the dot,
// followed by 1–6 decimal digits that run to the dot or the end; BASE
// is the 0–6 short characters before it (which may themselves contain
// '~'), BASE~DIGITS is at most 8 characters and EXT is 1–3 short
// characters. So "PROGRA~1", "~ABCDE~1", "A~1BCD~1", "ABCDEF~1.T~T"
// and "~$DOCU~1.DOC" are short names, while "release~1-notes.txt",
// "abc~1-notes.txt", "a~b" and "a~1.txt.bak" are not.
//
// BASE may be empty (N1): Windows drops '.' and ' ' from the part
// before the last dot, so "..abc" or " .abc" generates "~1.ABC" (or the
// hashed "1A2B~1.ABC"). Conservatively "~1", "~1.ABC" and "~12.C" are
// therefore short names too.
func shortNameParts(name string) (base, ext string, ok bool) {
	pre := name
	if dot := strings.IndexByte(name, '.'); dot >= 0 {
		pre, ext = name[:dot], name[dot+1:]
		if len(ext) < 1 || len(ext) > 3 {
			return "", "", false
		}
		for j := 0; j < len(ext); j++ {
			if !shortChar(ext[j]) {
				return "", "", false
			}
		}
	}
	tilde := strings.LastIndexByte(pre, '~')
	if tilde < 0 || len(pre) > 8 || tilde > 6 {
		return "", "", false
	}
	if digits := len(pre) - tilde - 1; digits < 1 || digits > 6 {
		return "", "", false
	}
	for i := tilde + 1; i < len(pre); i++ {
		if pre[i] < '0' || pre[i] > '9' {
			return "", "", false
		}
	}
	for i := 0; i < tilde; i++ {
		if !shortChar(pre[i]) {
			return "", "", false
		}
	}
	return strings.ToUpper(pre[:tilde]), strings.ToUpper(ext), true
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
// after zero to two characters, its hashed key (NTFS's collision form,
// for example "TE021F~1.TXT", or "021F~1.TXT" for an empty BASE).
func shortNameKeys(name string) []string {
	base, ext, ok := shortNameParts(name)
	if !ok {
		return nil
	}
	keys := []string{"N" + base + "\x00" + ext}
	if n := len(base); n >= 4 && isUpperHex(base[n-4:]) {
		keys = append(keys, "H"+base[:n-4]+"\x00"+ext)
	}
	return keys
}

// map83 maps one long-name character to its 8.3 spelling: letters are
// upcased, short characters (including '~') are kept, anything else is
// '_'. Callers drop '.' and ' ' first.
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
// segment of long. When everything before long's last dot is dots and
// spaces (so Windows generates an empty BASE, as for "..abc"), the
// empty prefix is compatible too, in both forms. A superset of the
// names Windows generates is safe: it only refuses more.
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
	first := 1
	if dot := strings.LastIndexByte(long, '.'); dot > 0 && strings.Trim(long[:dot], ". ") == "" {
		first = 0
	}
	var keys []string
	for k := first; k <= 6 && k <= len(stem); k++ {
		for _, e := range exts {
			keys = append(keys, "N"+string(stem[:k])+"\x00"+e)
			if k <= 2 {
				keys = append(keys, "H"+string(stem[:k])+"\x00"+e)
			}
		}
	}
	return keys
}
