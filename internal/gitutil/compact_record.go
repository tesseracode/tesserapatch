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
		if add && i == len(lines) {
			const emptySHA1 = "e69de29bb2d1d6434b8b29ae775ad8c2e48c5391"
			const emptySHA256 = "473a0f4c3be8a93681a267e3b1e9a7dcda1185436fe141f7749120a303721813"
			pre, post, _ := strings.Cut(lines[2].text[len("index "):], "..")
			operands, ok := strings.CutPrefix(lines[0].text, "diff --git ")
			if !ok || len(pre) != len(post) || strings.Trim(pre, "0") != "" ||
				!(strings.HasPrefix(emptySHA1, post) || strings.HasPrefix(emptySHA256, post)) {
				return false
			}
			a, b, valid, err := parseDiffGitOperands(operands)
			return err == nil && valid && a.Prefix == "a/" && b.Prefix == "b/" &&
				a.Path == effect.Path && b.Path == effect.Path
		}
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
	var oldEOF, newEOF bool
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
		changed := false
		for removed > 0 || added > 0 {
			if i >= len(lines) || lines[i].text == "" {
				return false
			}
			line := lines[i].text
			prefix := line[0]
			if (oldEOF && prefix != '+') || (newEOF && prefix != '-') {
				return false
			}
			switch prefix {
			case ' ':
				removed--
				added--
			case '-':
				changed = true
				removed--
			case '+':
				changed = true
				added--
			default:
				return false
			}
			if removed < 0 || added < 0 {
				return false
			}
			i++
			if i < len(lines) && lines[i].text == `\ No newline at end of file` {
				if len(line) == 1 {
					return false
				}
				oldEOF = oldEOF || prefix != '+'
				newEOF = newEOF || prefix != '-'
				i++
			}
		}
		if !changed {
			return false
		}
	}
	return true
}
