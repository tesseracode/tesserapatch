//go:build (linux && !android) || (darwin && !ios)

package cli

import (
	"crypto/sha256"
	"fmt"
	"reflect"
	"strings"
	"testing"
)

const (
	v024GuideHeading = "## Recipe identity and same-byte corrections\n"
	v024NextHeading  = "## Recipe generation and coverage authority\n"
	v024SectionSHA   = "d5ebf255059e4583c2705b341e71fa6ded9d862e7943881f1a8005314f0fbe00"
)

var v024ReviewedSkillDigests = map[string]string{
	"assets/prompts/copilot/tessera-patch-apply.prompt.md": "f53324708c238b04f1cc64ea4a0546f6584b0f1925a292ce0e53daf18631c5df",
	"assets/skills/claude/tessera-patch/SKILL.md":          "9edd87c28fb8f6691a79e30912fb753e7be7a8d34580c859984c9c5bd9e1885c",
	"assets/skills/copilot/tessera-patch/SKILL.md":         "890d76bf7389db6584b65fab933a40ed8e5ccf62fbcd30d5d01749a68492beec",
	"assets/skills/cursor/tessera-patch.mdc":               "0c25fcbb84fb18fd18579edc57b93919751e2067efc1aaab1e0824229acb5298",
	"assets/skills/windsurf/windsurfrules":                 "84e662b6ae8eea8cdefbb65fb7ad536802ce36ccf4159dba7139eb88beb6e654",
	"assets/workflows/tessera-patch-generic.md":            "52c82cc3848c36c96a2ce1a4f51c9916e46da29fc3cf8f353e715fdec224cf84",
}

func v024RemoveGuideSection(body string) (string, error) {
	body = strings.ReplaceAll(body, "\r\n", "\n")
	start := strings.Index(body, v024GuideHeading)
	end := strings.Index(body, v024NextHeading)
	if start < 0 || end <= start || strings.Count(body, v024GuideHeading) != 1 ||
		strings.Count(body, v024NextHeading) != 1 {
		return "", fmt.Errorf("missing, duplicate or misplaced v0.24 guide section")
	}
	if fmt.Sprintf("%x", sha256.Sum256([]byte(body[start:end]))) != v024SectionSHA {
		return "", fmt.Errorf("unexpected v0.24 guide section")
	}
	return body[:start] + body[end:], nil
}

// Only the pinned insertion may differ from A6. All other prose and
// every non-guide digest remain subject to the original AP comparison.
func v024ExpectedDanglingSurfaces(previous, surfaces map[string]string) (map[string]string, error) {
	expected := s7APCloneStringMap(previous)
	for path, digest := range a6ReviewedSkillDigests {
		body := surfaces[path]
		before, err := v024RemoveGuideSection(body)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", path, err)
		}
		if previous[path] != digest || s7APNormalizedContentHash(before) != digest {
			return nil, fmt.Errorf("%s differs from the A6 guide outside the v0.24 section", path)
		}
		expected[path] = v024ReviewedSkillDigests[path]
	}
	return expected, nil
}

func TestRecipeIdentityDanglingDocProjectionAndSensitivity(t *testing.T) {
	surfaces := s7APDanglingOwnedSurfaces(t)
	before, err := a6ExpectedDanglingSurfaces(a6ONDanglingSurfaces(t))
	if err != nil {
		t.Fatal(err)
	}
	original := s7APCloneStringMap(before)
	after, err := v024ExpectedDanglingSurfaces(before, surfaces)
	if err != nil || !reflect.DeepEqual(before, original) || len(after) != len(before) {
		t.Fatalf("projection changed the A6 inventory or failed: %v", err)
	}
	if got, err := v024ExpectedDanglingSurfaces(after, surfaces); err == nil || got != nil {
		t.Fatal("accepted an already projected inventory")
	}
	changed := 0
	for path, digest := range before {
		if after[path] != digest {
			changed++
		}
	}
	if changed != 6 {
		t.Fatalf("changed %d digests, want six guides", changed)
	}
	for path := range a6ReviewedSkillDigests {
		body := strings.ReplaceAll(surfaces[path], "\r\n", "\n")
		old, err := v024RemoveGuideSection(body)
		if err != nil {
			t.Fatal(err)
		}
		start, end := strings.Index(body, v024GuideHeading), strings.Index(body, v024NextHeading)
		section := body[start:end]
		for name, wrong := range map[string]string{
			"missing":   old,
			"duplicate": section + body,
			"moved":     section + old,
			"inside":    strings.Replace(body, "Never automate", "Automate", 1),
			"approval":  strings.Replace(body, "Consistency is not approval", "Consistency is approval", 1),
			"selection": strings.Replace(body, "independent `--pin`", "packaged `--pin`", 1),
			"decision":  strings.Replace(body, "A match is not approval", "A match is approval", 1),
			"outside":   body + "\nUnreviewed text.\n",
		} {
			t.Run(name+"/"+path, func(t *testing.T) {
				mutated := s7APCloneStringMap(surfaces)
				mutated[path] = wrong
				if err := validateS7APDanglingOwnedSurfaces(mutated); err == nil ||
					!strings.Contains(err.Error(), "prose surface content drift") {
					t.Fatalf("expected AP prose refusal: %v", err)
				}
			})
		}
	}
}
