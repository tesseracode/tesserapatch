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
	v024SectionSHA   = "1c0f466eedc0a008166a52a331e9af8710a5c0964f5190b89587de0e4f76fff2"
)

var v024ReviewedSkillDigests = map[string]string{
	"assets/prompts/copilot/tessera-patch-apply.prompt.md": "15dcb4aa7daeb1c3ccd6aa927a8775401ed35592f82a44615d808b0871684e6e",
	"assets/skills/claude/tessera-patch/SKILL.md":          "76bda789a3bc88f95a1ca00bbb669f00d19d7da7b0d082fc2abbc6746424c095",
	"assets/skills/copilot/tessera-patch/SKILL.md":         "c48114fb14333b7817dc07bf0a56583e9537168429f39c30d8a395a5abd5626a",
	"assets/skills/cursor/tessera-patch.mdc":               "750afff16582820be33505bd051ee1702cf00ea7d5722af9ae73f234f420e82d",
	"assets/skills/windsurf/windsurfrules":                 "c6defb0235b95c19b9ee698f31517f79d36e8fbdd359d3ddebf0c41594dfef3d",
	"assets/workflows/tessera-patch-generic.md":            "a72ebba38bc79600042f1573aec214ba04fe50ef1ecc37d29034d69cd9af1c0b",
}

var p11ReviewedSkillDigests = map[string]string{
	"assets/prompts/copilot/tessera-patch-apply.prompt.md": "249fd61d367353c3444fa0ed16f99a7e9a69f20f6bc58bc34ba4c7b9d7381109",
	"assets/skills/claude/tessera-patch/SKILL.md":          "cc5fd09cba155f0f57627193ef7614421c6f1af875de04cf19fd9f8dacae1848",
	"assets/skills/copilot/tessera-patch/SKILL.md":         "daf824342f4e1bdf16bde1e310e1607c816aca9d67305acf4cfe33ec657c5a3a",
	"assets/skills/cursor/tessera-patch.mdc":               "bcbe4f4c139288e27d9bbf275d6b96ab0a6365042fed6c53143da906f14d69b4",
	"assets/skills/windsurf/windsurfrules":                 "3aa57c6d7aba45178d249a8633fd821f591c8f8b22952a423ff3a8bae0872692",
	"assets/workflows/tessera-patch-generic.md":            "e450c8c4f9d2e0de7eab23ccf7a49b7baba24aa05cc8754fbff1dd7d2df1959e",
}

func p11RemoveRetryGuide(path, body string) (string, error) {
	const prefix = "\n   After failure, inspect staged and current changes."
	const lineSHA = "95c4516e7a97fd25c515635de6529f773c2560a84323c9135bc45375f5c4f3c7"
	body = strings.ReplaceAll(body, "\r\n", "\n")
	start := strings.Index(body, prefix) + 1
	end := strings.Index(body, "\n5. Run tpatch reconcile ") + 1
	if start == 0 || end <= start || strings.Count(body, prefix) != 1 ||
		fmt.Sprintf("%x", sha256.Sum256([]byte(body[start:end]))) != lineSHA {
		return "", fmt.Errorf("%s: missing, changed or misplaced P11 retry guidance", path)
	}
	before := body[:start] + body[end:]
	if s7APNormalizedContentHash(before) != v024ReviewedSkillDigests[path] {
		return "", fmt.Errorf("%s differs from the v0.24 guide outside the P11 insertion", path)
	}
	return before, nil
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

// Only the two pinned insertions may differ from A6. All other prose and
// every non-guide digest remain subject to the original AP comparison.
func v024ExpectedDanglingSurfaces(previous, surfaces map[string]string) (map[string]string, error) {
	expected := s7APCloneStringMap(previous)
	for path, digest := range a6ReviewedSkillDigests {
		body, err := p11RemoveRetryGuide(path, surfaces[path])
		if err != nil {
			return nil, err
		}
		before, err := v024RemoveGuideSection(body)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", path, err)
		}
		if previous[path] != digest || s7APNormalizedContentHash(before) != digest {
			return nil, fmt.Errorf("%s differs from the A6 guide outside the v0.24 section", path)
		}
		expected[path] = p11ReviewedSkillDigests[path]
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
		previous, err := p11RemoveRetryGuide(path, body)
		if err != nil {
			t.Fatal(err)
		}
		retry := body[strings.Index(body, "   After failure, inspect staged") : strings.Index(body, "\n5. Run tpatch reconcile ")+1]
		for name, wrong := range map[string]string{
			"retry-missing":   previous,
			"retry-duplicate": body + retry,
			"retry-moved":     previous + retry,
			"retry-altered":   strings.Replace(body, "same-byte capture does not repair history", "same-byte capture repairs history", 1),
			"missing":         old,
			"duplicate":       section + body,
			"moved":           section + old,
			"inside":          strings.Replace(body, "Never automate", "Automate", 1),
			"approval":        strings.Replace(body, "Consistency is not approval", "Consistency is approval", 1),
			"selection":       strings.Replace(body, "independent `--pin`", "packaged `--pin`", 1),
			"decision":        strings.Replace(body, "A match is not approval", "A match is approval", 1),
			"outside":         body + "\nUnreviewed text.\n",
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
