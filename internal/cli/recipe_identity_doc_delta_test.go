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
	v024SectionSHA   = "254816d53b74b568e3464832aef6d65d62b6cd16126ce58ff8309085df4fba0d"
)

var v024ReviewedSkillDigests = map[string]string{
	"assets/prompts/copilot/tessera-patch-apply.prompt.md": "066b2ff808985c4a67e31df0f97963199b49728414753c20b71ef91c40c58c04",
	"assets/skills/claude/tessera-patch/SKILL.md":          "b3378a23382eddd9e9b109ea2797565454fb90a19847d0f4f45c6b68f714bc35",
	"assets/skills/copilot/tessera-patch/SKILL.md":         "1b3d2ef93f1e83e7f18928310728a6281c65419363cca980e4489b6b33fd515e",
	"assets/skills/cursor/tessera-patch.mdc":               "02ad327f2f2c33cb231ab4e519e7023218b068dba553e2e4cc74badf1c2fea10",
	"assets/skills/windsurf/windsurfrules":                 "f2858bfd8a80dcb0dd75d7da3fe83d64a6593c9b758a5682960a49fbdd24e8e4",
	"assets/workflows/tessera-patch-generic.md":            "851da37408efa315ca1b40ac254bd704a2746887b944e6ec068f7c508947e1a7",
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
