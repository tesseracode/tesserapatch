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
	v024SectionSHA   = "748b40678a01c4a45d13ca53ff8afa97a71694ed232aed1f3d816eccbb59c5f7"
)

var v024ReviewedSkillDigests = map[string]string{
	"assets/prompts/copilot/tessera-patch-apply.prompt.md": "76f3ec9e1ee574dd21fc882cff2ef55cbad5841529d24ba5a68280c47a22d0cf",
	"assets/skills/claude/tessera-patch/SKILL.md":          "ecf50a0e7011c07c00da269aec3baf8f9ab6dfab39aa43a3a56646fe6ed62baa",
	"assets/skills/copilot/tessera-patch/SKILL.md":         "7fa1ba246c08af6b9240954aa1b4adfcac99b7ea8ef872d9d262a204957a750f",
	"assets/skills/cursor/tessera-patch.mdc":               "a1ecbd137ff3544550778458a74fe9bfef9f18564f4dc3bd7451943e27e09edc",
	"assets/skills/windsurf/windsurfrules":                 "90d95321c427c098d816ff5785f90bc2e6ba5256769236a5c5cdbd3dfe79ec6a",
	"assets/workflows/tessera-patch-generic.md":            "4e97acd9a79666cb321d861da0dae8942e81e9cf7bc29563b41d538631490aa3",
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
