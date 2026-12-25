package gitutil

import (
	"fmt"
	"regexp"
	"strings"
)

var nativeAdditionIndex = regexp.MustCompile(`^index 0{4,64}\.\.[0-9a-f]{4,64}$`)
var nativeAdditionHunk = regexp.MustCompile(`^@@ -0,0 \+1(,[1-9][0-9]*)? @@$`)

const nativeMaxLines = 128 << 10
const nativeMaxRecords = 4096

// NativeAdditionPaths narrows the normalized grammar to complete, nonempty
// regular text additions. No preamble or unconsumed tail is evidence.
func NativeAdditionPaths(patch string) ([]string, error) {
	// Bound the shared parser's line table even for newline-heavy input.
	if !strings.HasSuffix(patch, "\n") || strings.ContainsRune(patch, 0) {
		return nil, fmt.Errorf("native scope: incomplete Git addition inventory")
	}
	if strings.Count(patch, "\n") > nativeMaxLines {
		return nil, fmt.Errorf("native scope: patch line limit exceeded")
	}
	records := 0
	for line := range strings.Lines(patch) {
		if strings.HasPrefix(line, "diff --git ") {
			records++
			if records > nativeMaxRecords {
				return nil, fmt.Errorf("native scope: patch record limit exceeded")
			}
		}
	}
	effects, err := NormalizePatchEffects(patch)
	if err != nil {
		return nil, err
	}
	if len(effects) == 0 || effects[0].FragmentStart != 0 || len(effects) != records {
		return nil, fmt.Errorf("native scope: incomplete Git addition inventory")
	}
	paths := make([]string, len(effects))
	for i, e := range effects {
		if e.ChangeKind != ChangeKindAdd || e.OldPath != "" || e.BinaryStanza || !nativeTextAddition(patch[e.FragmentStart:e.FragmentEnd], e.Path) {
			return nil, fmt.Errorf("native scope: expected complete regular text addition for %q", e.Path)
		}
		paths[i] = e.Path
	}
	return paths, nil
}

func nativeTextAddition(fragment, path string) bool {
	lines := splitPatchLines(fragment)
	if len(lines) < 7 || lines[1].text != "new file mode 100644" || !nativeAdditionIndex.MatchString(lines[2].text) ||
		lines[3].text != "--- /dev/null" || !strings.HasPrefix(lines[4].text, "+++ ") {
		return false
	}
	field := strings.TrimSuffix(lines[4].text[4:], "\t")
	_, post, _ := strings.Cut(lines[2].text, "..")
	if (len(post) == 40 || len(post) == 64) && strings.Trim(post, "0") == "" {
		return false
	}
	// Git spells both sides of a new file identically except for the prefix.
	if !(strings.HasPrefix(field, "b/") || strings.HasPrefix(field, `"b/`)) ||
		lines[0].text != "diff --git "+strings.Replace(field, "b/", "a/", 1)+" "+field {
		return false
	}
	if strings.ContainsRune(lines[0].text, '\t') || strings.ContainsRune(field, '\t') {
		return false
	}
	dest, err := decodeDiffOperandField(field)
	if err != nil || dest != "b/"+path {
		return false
	}
	if !nativeAdditionHunk.MatchString(lines[5].text) {
		return false
	}
	old, removed, start, count, ok := parseUnifiedHunkRange(lines[5].text)
	if !ok || old != 0 || removed != 0 || start != 1 || count <= 0 {
		return false
	}
	body := lines[6:]
	if body[len(body)-1].text == `\ No newline at end of file` {
		body = body[:len(body)-1]
		if len(body) > 0 && body[len(body)-1].text == "+" {
			return false
		}
	}
	if len(body) != count {
		return false
	}
	for _, line := range body {
		if !strings.HasPrefix(line.text, "+") {
			return false
		}
	}
	return true
}
