package assets_test

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tesseracode/tesserapatch/assets"
	"github.com/tesseracode/tesserapatch/internal/workflow"
)

// a6SkillSentence is the sentence ADR-013 Amendment 6 D65 appends to the
// "Verify before composing." bullet of all six skill surfaces.
const a6SkillSentence = "Historical-closure options (`--closure-*`) are for a human-requested investigation: they require `--no-write`, appear in the report, and never skip history."

const (
	a6SpecA3Lead      = "**Historical closure (GH #25 A3, schema 1.4).**"
	a6SpecOptionsLead = "**Historical-closure options (v0.23.1, schema 1.5).**"
	a6SpecNextHeading = "#### Phase 2 (Post-MVP)"
)

// a6CheckSkill requires the D65 sentence exactly once, inside the
// "Verify before composing." bullet.
func a6CheckSkill(content string) error {
	if n := strings.Count(content, a6SkillSentence); n != 1 {
		return fmt.Errorf("D65 sentence appears %d times, want 1", n)
	}
	for _, line := range strings.Split(content, "\n") {
		if strings.Contains(line, a6SkillSentence) {
			if !strings.HasPrefix(line, "**Verify before composing.**") {
				return fmt.Errorf("D65 sentence is outside the \"Verify before composing.\" bullet")
			}
			return nil
		}
	}
	return fmt.Errorf("D65 sentence not found on a line")
}

// a6CheckSpec requires SPEC to name schema 1.5 for option runs, the six
// flags, both new R29 tokens, the advisory and the --no-write rule, in a
// paragraph placed after the A3 paragraph (D65 Docs).
func a6CheckSpec(spec string) error {
	a3 := strings.Index(spec, a6SpecA3Lead)
	opt := strings.Index(spec, a6SpecOptionsLead)
	next := strings.Index(spec, a6SpecNextHeading)
	if a3 < 0 || opt < 0 || next < 0 || strings.Count(spec, a6SpecOptionsLead) != 1 {
		return fmt.Errorf("SPEC lacks exactly one %q paragraph (A3 at %d, options at %d, next heading at %d)", a6SpecOptionsLead, a3, opt, next)
	}
	if !(a3 < opt && opt < next) {
		return fmt.Errorf("the options paragraph is not between the A3 paragraph and %q", a6SpecNextHeading)
	}
	para := spec[opt:next]
	for _, want := range []string{
		"--" + workflow.ClosureWalkLimitFlag,
		"--" + workflow.ClosureFootprintLimitFlag,
		"--" + workflow.ClosureTouchingLimitFlag,
		"--" + workflow.ClosureExplainingPathsLimitFlag,
		"--" + workflow.ClosureStartFlag,
		"--" + workflow.ClosureAllowUpstreamMergedFlag,
		"`walk-start-ineligible`",
		"`walk-start-not-reached`",
		"`explained-by-upstream-merged-landing`",
		"`schema_version` 1.5",
		"schema 1.1",
		"`--no-write`",
		"65536, 4096, 256 and 4096",
		"(exit 1)",
		"`--closure-start` with `--all` exits 2",
		"`tpatch reconcile --auto-drop-merged`",
		"refuses `explaining-evidence`",
	} {
		if !strings.Contains(para, want) {
			return fmt.Errorf("the options paragraph does not name %q", want)
		}
	}
	for _, want := range []string{
		"Version 1.5 is emitted only by option\nruns",
		"1.4 since GH #25 A3, 1.5 for option runs since v0.23.1).",
	} {
		if !strings.Contains(spec, want) {
			return fmt.Errorf("SPEC does not carry %q", want)
		}
	}
	return nil
}

func a6ReadRepoDoc(t *testing.T, rel string) string {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("..", filepath.FromSlash(rel)))
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

// TestA6T48DocsAndParity covers A6-T48 except the release pin, which the
// supervisor sets in the gated release commit (AGENTS.md Wave-Close
// Checklist) and which assets/recipe_authority_parity_test.go guards.
func TestA6T48DocsAndParity(t *testing.T) {
	t.Run("A6-T48/parity-anchor", func(t *testing.T) {
		found := 0
		for _, a := range requiredAnchors {
			if a.label == "verify-freshness/closure-options" {
				found++
				if a.anchor != "Historical-closure options (`--closure-*`)" {
					t.Fatalf("closure-options anchor = %q", a.anchor)
				}
			}
		}
		if found != 1 {
			t.Fatalf("closure-options parity anchor registered %d times, want 1", found)
		}
	})
	if len(skillFiles) != 6 {
		t.Fatalf("skill surfaces = %d, want 6", len(skillFiles))
	}
	for _, sf := range skillFiles {
		sf := sf
		t.Run("A6-T48/skill/"+sf.name, func(t *testing.T) {
			data, err := assets.Skills.ReadFile(sf.path)
			if err != nil {
				t.Fatal(err)
			}
			if err := a6CheckSkill(string(data)); err != nil {
				t.Fatalf("%s: %v", sf.path, err)
			}
			// Mutation: the sentence dropped or moved out of the bullet.
			if a6CheckSkill(strings.Replace(string(data), a6SkillSentence, "", 1)) == nil {
				t.Fatal("check accepted a surface without the D65 sentence")
			}
			if a6CheckSkill(strings.Replace(string(data), " "+a6SkillSentence, "", 1)+"\n"+a6SkillSentence+"\n") == nil {
				t.Fatal("check accepted the D65 sentence outside the bullet")
			}
		})
	}
	spec := a6ReadRepoDoc(t, "SPEC.md")
	t.Run("A6-T48/spec", func(t *testing.T) {
		if err := a6CheckSpec(spec); err != nil {
			t.Fatal(err)
		}
		for _, mut := range []struct{ name, from, to string }{
			{"no-ineligible-token", "`walk-start-ineligible`", "`walk-start`"},
			{"no-not-reached-token", "`walk-start-not-reached`", "`walk-start`"},
			{"no-schema-1.5", "`schema_version` 1.5", "`schema_version` 1.4"},
			{"no-paragraph", a6SpecOptionsLead, "**Options.**"},
			{"no-693-append", ", 1.5 for option runs since v0.23.1).", ")."},
		} {
			if a6CheckSpec(strings.Replace(spec, mut.from, mut.to, 1)) == nil {
				t.Fatalf("mutation %s passed the SPEC check", mut.name)
			}
		}
	})
	t.Run("A6-T48/prd-legacy-migration-adoption", func(t *testing.T) {
		prd := a6ReadRepoDoc(t, "docs/prds/PRD-legacy-migration-adoption.md")
		if !strings.Contains(prd, "current verify schema 1.4 (1.5 only with historical-closure options)") {
			t.Fatal("PRD-legacy-migration-adoption does not carry the D65 schema wording")
		}
	})
}
