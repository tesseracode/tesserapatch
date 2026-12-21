//go:build (linux && !android) || (darwin && !ios)

package cli

import (
	"fmt"
	"reflect"
	"strings"
	"testing"
)

// a6ClosureOptionsSkillSentence is the sentence ADR-013 Amendment 6 D65
// appends to the "Verify before composing." bullet of every skill surface.
const a6ClosureOptionsSkillSentence = " Historical-closure options (`--closure-*`) are for a human-requested investigation: they require `--no-write`, appear in the report, and never skip history."

// a6ReviewedSkillDigests are the AP-normalized digests of the six skill
// surfaces after D65 appended a6ClosureOptionsSkillSentence. No dangling
// prose changes.
var a6ReviewedSkillDigests = map[string]string{
	"assets/prompts/copilot/tessera-patch-apply.prompt.md": "456a8a16fc2ecd8d459269393de32a41bca5feac079d6a5c270135622d3b9583",
	"assets/skills/claude/tessera-patch/SKILL.md":          "c7201015eea9c47b7de9635329c70c45086e83f5da7b2ac1e0b1a90a235f88a6",
	"assets/skills/copilot/tessera-patch/SKILL.md":         "d4dd33b8510dd7e169cdd94f4137374002463a0cbd12e1f4a3d2d269ffb25940",
	"assets/skills/cursor/tessera-patch.mdc":               "0233df0bd28b6d351632b17703fb45cba84616c536dee4b728c021564c5af096",
	"assets/skills/windsurf/windsurfrules":                 "4585981eba855bab7aa1ce787c4901e7c155ee8e8b8a78b4e2fe75026bcc0722",
	"assets/workflows/tessera-patch-generic.md":            "b8dfa8d3f1b38488731e2df31108ed8c78e59c4390f34070c33dfd5dec6b7ec8",
}

// Preserve AP/S6/S9/MW/ON history; A6 (ADR-013 Amendment 6 D65) changes
// only the six skill surfaces' "Verify before composing." bullet.
func a6ExpectedDanglingSurfaces(previous map[string]string) (map[string]string, error) {
	expected, err := rgaS6ExpectedDanglingSurfaces(s7APAcceptedDanglingSurfaces)
	if err != nil {
		return nil, err
	}
	expected, err = rocS9ExpectedDanglingSurfaces(expected)
	if err != nil {
		return nil, err
	}
	expected, err = rgaMWExpectedDanglingSurfaces(expected)
	if err != nil {
		return nil, err
	}
	expected, err = rgaONExpectedDanglingSurfaces(expected)
	if err != nil {
		return nil, err
	}
	if !reflect.DeepEqual(previous, expected) {
		return nil, fmt.Errorf("A6 dangling-doc projection refuses ON inventory or body drift")
	}
	for path, digest := range a6ReviewedSkillDigests {
		if _, ok := expected[path]; !ok {
			return nil, fmt.Errorf("A6 dangling-doc projection names unowned surface %s", path)
		}
		expected[path] = digest
	}
	return expected, nil
}

func a6ONDanglingSurfaces(t *testing.T) map[string]string {
	t.Helper()
	before, err := rgaS6ExpectedDanglingSurfaces(s7APAcceptedDanglingSurfaces)
	if err != nil {
		t.Fatal(err)
	}
	for _, step := range []func(map[string]string) (map[string]string, error){
		rocS9ExpectedDanglingSurfaces, rgaMWExpectedDanglingSurfaces, rgaONExpectedDanglingSurfaces,
	} {
		if before, err = step(before); err != nil {
			t.Fatal(err)
		}
	}
	return before
}

func TestA6T48DanglingDocProjectionAndSensitivity(t *testing.T) {
	before := a6ONDanglingSurfaces(t)
	original := s7APCloneStringMap(before)
	want := s7APCloneStringMap(before)
	for path, digest := range a6ReviewedSkillDigests {
		want[path] = digest
	}
	after, err := a6ExpectedDanglingSurfaces(before)
	if err != nil || !reflect.DeepEqual(after, want) {
		t.Fatalf("A6 projection differs from the six reviewed skill bodies: got=%v want=%v err=%v", after, want, err)
	}
	if !reflect.DeepEqual(before, original) {
		t.Fatal("A6 projection mutated its historical input")
	}
	changed := 0
	for path, digest := range before {
		if after[path] != digest {
			changed++
		}
	}
	if changed != 6 || len(after) != len(before) {
		t.Fatalf("A6 projection changed=%d paths=%d, want 6/%d", changed, len(after), len(before))
	}
	reject := func(t *testing.T, wrong map[string]string) {
		t.Helper()
		snapshot := s7APCloneStringMap(wrong)
		if got, err := a6ExpectedDanglingSurfaces(wrong); err == nil || got != nil {
			t.Fatalf("A6 projection accepted invalid input: got=%v err=%v", got, err)
		}
		if wrong != nil && !reflect.DeepEqual(wrong, snapshot) {
			t.Fatal("rejected A6 projection mutated its input")
		}
	}
	extra := s7APCloneStringMap(before)
	extra["docs/unowned.md"] = strings.Repeat("a", 64)
	for name, wrong := range map[string]map[string]string{
		"nil": nil, "empty": {}, "extra-path": extra, "already-projected": after,
	} {
		t.Run(name, func(t *testing.T) { reject(t, wrong) })
	}
	for path := range before {
		t.Run("missing/"+path, func(t *testing.T) {
			wrong := s7APCloneStringMap(before)
			delete(wrong, path)
			reject(t, wrong)
		})
		t.Run("drifted/"+path, func(t *testing.T) {
			wrong := s7APCloneStringMap(before)
			wrong[path] = strings.Repeat("a", 64)
			reject(t, wrong)
		})
	}
	surfaces := s7APDanglingOwnedSurfaces(t)
	if err := validateS7APDanglingOwnedSurfaces(surfaces); err != nil {
		t.Fatalf("A6 current bodies failed the AP validator: %v", err)
	}
	// Undo only the later release insertions before checking the A6-to-ON
	// delta. The negative control still edits the current guide in place.
	for path := range a6ReviewedSkillDigests {
		t.Run("A6-T48/sentence-only/"+path, func(t *testing.T) {
			body, ok := surfaces[path]
			if !ok {
				t.Fatalf("%s is not an AP-owned surface", path)
			}
			if n := strings.Count(body, a6ClosureOptionsSkillSentence); n != 1 {
				t.Fatalf("%s carries the D65 sentence %d times, want 1", path, n)
			}
			releaseBody, err := p11RemoveRetryGuide(path, body)
			if err != nil {
				t.Fatal(err)
			}
			a6Body, err := v024RemoveGuideSection(releaseBody)
			if err != nil {
				t.Fatal(err)
			}
			stripped := strings.Replace(a6Body, a6ClosureOptionsSkillSentence, "", 1)
			if got := s7APNormalizedContentHash(stripped); got != before[path] {
				t.Fatalf("%s without the D65 sentence hashes %s, want the ON digest %s", path, got, before[path])
			}
			stale := s7APCloneStringMap(surfaces)
			stale[path] = strings.Replace(body, a6ClosureOptionsSkillSentence, "", 1)
			if err := validateS7APDanglingOwnedSurfaces(stale); err == nil ||
				!strings.Contains(err.Error(), "prose surface content drift") {
				t.Fatalf("AP validator accepted %s without the D65 sentence: %v", path, err)
			}
		})
	}
}
