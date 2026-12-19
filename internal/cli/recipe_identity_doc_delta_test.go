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
	v024SectionSHA   = "18a774be907d6d7e06193df7e3a817a45f4639f9bc3e6e66cfeb3e46ffc135cb"
)

var v024ReviewedSkillDigests = map[string]string{
	"assets/prompts/copilot/tessera-patch-apply.prompt.md": "f56edc9d0818db9e23e95ddeba66bd23ed4606102730b9304bbec10ab6f82c42",
	"assets/skills/claude/tessera-patch/SKILL.md":          "a43833a26bb8e59177df6a6fb8c4fc6f4b313a4345b54f033e2d2c08e469db03",
	"assets/skills/copilot/tessera-patch/SKILL.md":         "5f5a79e8de3870e5c22aa37825039b8ec73da674ac30fe0c4b8e6cfa3efcb8ed",
	"assets/skills/cursor/tessera-patch.mdc":               "cf9abb84efec88d8bf58c26c10b152b898334491c8df75913f8e3b993767c80e",
	"assets/skills/windsurf/windsurfrules":                 "8fae3538ec709c5fea86497ced116879e11414d7c09cd3304b6920749cfffb81",
	"assets/workflows/tessera-patch-generic.md":            "c848b2029983f8ef569f2097a99f8c91aa8f1a9b6151035f9c3abcd5a3618e46",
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
