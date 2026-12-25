package gitutil

import (
	"regexp"
	"strings"
)

var compactIndex = regexp.MustCompile(`^index [0-9a-f]{4,64}\.\.[0-9a-f]{4,64}( 100644)?$`)
var compactRange = regexp.MustCompile(`^@@ -[0-9]+(,[0-9]+)? \+[0-9]+(,[0-9]+)? @@( .*)?$`)

// CompactTextRecord corroborates a normalized effect, never supplies a path.
// Ordinary replay checks positions and content; here no lines may be skipped.
func CompactTextRecord(fragment string, effect PatchEffect) bool {
	if effect.BinaryStanza || !strings.HasSuffix(fragment, "\n") {
		return false
	}
	lines := splitPatchLines(fragment)
	i := 1
	add := effect.ChangeKind == ChangeKindAdd
	if add {
		if len(lines) < 2 || lines[1].text != "new file mode 100644" {
			return false
		}
		i++
	} else if effect.ChangeKind != ChangeKindModify {
		return false
	}
	if i < len(lines) && compactIndex.MatchString(lines[i].text) {
		i++
	}
	if len(lines)-i < 3 || !strings.HasPrefix(lines[i+1].text, "+++ ") {
		return false
	}
	field := strings.TrimSuffix(lines[i+1].text[4:], "\t")
	if strings.ContainsRune(field, '\t') || !(strings.HasPrefix(field, "b/") || strings.HasPrefix(field, `"b/`)) {
		return false
	}
	dest, err := decodeDiffOperandField(field)
	old := strings.Replace(field, "b/", "a/", 1)
	if err != nil || dest != "b/"+effect.Path || lines[0].text != "diff --git "+old+" "+field {
		return false
	}
	if add {
		old = "/dev/null"
	}
	if strings.TrimSuffix(lines[i].text, "\t") != "--- "+old {
		return false
	}
	i += 2
	for i < len(lines) {
		header := lines[i].text
		if !compactRange.MatchString(header) {
			return false
		}
		_, removed, _, added, ok := parseUnifiedHunkRange(header)
		if !ok || (removed == 0 && added == 0) {
			return false
		}
		i++
		for removed > 0 || added > 0 {
			if i >= len(lines) || lines[i].text == "" {
				return false
			}
			switch lines[i].text[0] {
			case ' ':
				removed--
				added--
			case '-':
				removed--
			case '+':
				added--
			default:
				return false
			}
			if removed < 0 || added < 0 {
				return false
			}
			i++
			if i < len(lines) && lines[i].text == `\ No newline at end of file` {
				i++
			}
		}
	}
	return true
}
