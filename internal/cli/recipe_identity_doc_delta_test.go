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
	v024SectionSHA   = "906c22e039082b3a6159d3f73450eb1ab260f6cf3b7e69c38dc400c68915a594"
)

var v024ReviewedSkillDigests = map[string]string{
	"assets/prompts/copilot/tessera-patch-apply.prompt.md": "f504282e3a3f47512d7c0009c3375f49ddc11a87bd373fa30f5b027d667b4870",
	"assets/skills/claude/tessera-patch/SKILL.md":          "e19655194115654bfabad6c865a2975a5072f4cacebe5990b3233913468b0732",
	"assets/skills/copilot/tessera-patch/SKILL.md":         "0f477477f5d51c51d586a8266ad207313f089968cedf00b3ba746b1fc1bd91e7",
	"assets/skills/cursor/tessera-patch.mdc":               "063ffb41a015a6669bb361f0c2c121dcd88031ac625343ab3381ed5262c02832",
	"assets/skills/windsurf/windsurfrules":                 "d85cc1ce143ce7b4c226e51c0e3da81e1aef0a2409098ba9bba696265468a0e2",
	"assets/workflows/tessera-patch-generic.md":            "6cb6d379557ef3f801dd7cd213e09b5ee80541bbe0e94bcec14ba2898a8fabc2",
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
