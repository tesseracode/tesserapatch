package assets_test

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
	"testing"

	"github.com/tesseracode/tesserapatch/assets"
	"github.com/tesseracode/tesserapatch/internal/workflow"
)

// Required CLI commands that must appear in all skill formats.
var requiredCommands = []string{
	"tpatch init",
	"tpatch add",
	"tpatch status",
	"tpatch analyze",
	"tpatch define",
	"tpatch explore",
	"tpatch implement",
	"tpatch apply",
	"tpatch record",
	"tpatch land",
	"tpatch reconcile",
	"tpatch reconcile --candidate-diff",
	"tpatch reconcile --accept-candidate",
	"tpatch reconcile --reject-candidate",
	"tpatch reconcile --clear-candidate-rejections",
	"tpatch reconcile --resume-candidate-recovery",
	"tpatch reconcile review list",
	"tpatch reconcile audit-retirement",
	"tpatch reconcile confirm-upstreamed",
	"tpatch provider",
	"tpatch config",
	"tpatch cycle",
	"tpatch test",
	"tpatch feature patch refresh",
	"tpatch feature patch fixup",
	"tpatch recipe assess",
	"tpatch recipe adopt",
	"tpatch recipe recover",
	"tpatch feature patch correct-bindings",
	"tpatch feature patch assess-effects",
	"tpatch feature patch compare-decision",
	"tpatch doctor",
	"tpatch next",
	"tpatch prepare",
	"tpatch feature intent-archive list",
	"tpatch feature intent-archive purge",
	"tpatch reject",
	"tpatch reopen",
	"tpatch feature unapply",
	"tpatch session start",
	"tpatch session stop",
	"tpatch session list",
	"tpatch session summarize",
	"tpatch session purge",
	// Cluster H' (v0.15.0, PRD-feature-resource-claims-and-capture-adapters
	// + ADR-033): the typed-resource verbs are a new CLI noun, so every
	// shipped skill surface must name them.
	"tpatch feature resource add",
	"tpatch feature resource list",
	"tpatch feature resource remove",
	"tpatch feature resource clear",
	"tpatch feature resource trust-dolt",
	"tpatch feature resource capture",
	"tpatch feature resource diff",
}

// Required anchor strings that must appear VERBATIM in every skill
// format. These are the Invocation / Phase Ordering / Preflight
// contract from bug-skill-invocation-clarity — agents were inventing
// `npx tpatch` and speculative cwds because the skills never said
// otherwise. Changing the wording here is a breaking change to the
// skill-CLI contract; expect to update all 6 asset files together.
var requiredAnchors = []struct {
	label  string
	anchor string
}{
	{"invocation/go-binary", "compiled Go binary on PATH"},
	{"invocation/no-npx", "✗ `npx tpatch"},
	{"invocation/no-cd", "Do not `cd` to speculative paths"},
	{"phase-ordering/table", "requested    → tpatch analyze    → analyzed"},
	{"phase-ordering/never-skip", "Never skip a phase"},
	{"preflight/status", "`tpatch status <slug>`"},
	{"preflight/next", "`tpatch next <slug>`"},
	{"preflight/no-guess", "Do not guess the next phase"},
	{"preflight/record-timing", "tpatch record <slug> BEFORE git commit"},
	{"preflight/reconcile-clean-tree", "tpatch reconcile only on a CLEAN working tree"},
	{"provider-fallback/you-are-the-provider", "You are the provider"},
	{"recipe-schema/ops-table", "apply-recipe.json schema"},
	{"recipe-schema/literal-search", "literal string match, not a regex"},
	{"conflict-playbook/checkout-stash", "git checkout stash@{0}^3 -- .tpatch/"},
	{"conflict-playbook/never-pop", "Never pop the stash"},
	{"patch-vs-recipe/intent-vs-snapshot", "patch captures intent"},
	// Slice D (M15-W3, PRD-verify-freshness §4.4): every shipped skill
	// surface must carry the freshness-overlay bullet so harness agents
	// know `tpatch verify <slug>` exists, what it writes, and that it
	// is NOT the project test runner. Anchor on the verbatim opening
	// phrase so the parity guard fires the moment the bullet is removed
	// or paraphrased.
	{"verify-freshness/bullet", "Verify before composing."},
	{"verify-freshness/all-mode", "tpatch verify --all"},
	{"verify-freshness/closure-options", "Historical-closure options (`--closure-*`)"},
	{"recipe-identity/manual", "`tpatch recipe assess <slug> --manual` checks HEAD"},
	{"recipe-identity/historical", "`tpatch recipe adopt <slug>` checks only the recorded apply base"},
	{"recipe-identity/read-only", "are read-only, not acceptance or replay permission"},
	{"recipe-identity/inspection", "`tpatch recipe recover <slug> --inspect` only lists names and shapes"},
	{"recipe-identity/preserve", "Never delete a lane by name."},
	{"correction/preview", "`tpatch feature patch correct-bindings <slug> --json`"},
	{"effects/command", "`tpatch feature patch assess-effects --json`"},
	{"effects/diagnostic", "`--max-total-mib` (64-10240)"},
	{"effects/supersession-probe", "`--allow-unverified-supersedes LANDING:OWNER:PREDECESSOR`"},
	{"effects/stages", "`plan`, `reproduce`, then `check`"},
	{"effects/refusal", "Stop on `Contradicted` or `Unknown`"},
	{"effects/authority", "Consistency is not approval"},
	{"decision/command", "`tpatch feature patch compare-decision --json`"},
	{"decision/selection", "independent `--pin`, `--decision-sha256` and `--decision-length`"},
	{"decision/authority", "Stop unless `Status` is `match`. A match is not approval."},
	{"correction/readers", "prospective diagnostics only: `proof-not-rechecked`"},
	{"correction/authority", "Corrections grant no authority and change no\n  verify verdict, anchor or exit code."},
	{"correction/human-review", "Never automate `--accept` or `--discard-prepared`."},
	{"correction/publication", "Correction writes require Linux ext4 or local macOS APFS."},
	{"correction/resume", "original plan, identical inputs and fresh full proof"},
	{"correction/cleanup", "`publication.cleanup_plan_id` can only\n  finish cleanup, never install a missing final."},
	{"correction/discard", "`--discard-prepared <original-plan-id>` clears only proved-owned prepared\n  evidence with no final."},
	{"prepare-check/read-only", "`tpatch prepare <slug> --check` is read-only"},
	{"prepare-check/exit-2", "`tpatch prepare <slug> --check` exits 2 when the intent bundle is incomplete. That is a report result, not a workflow or system failure: the command wrote nothing, changed nothing, and the per-artifact rows say exactly what is missing. Author the missing files and re-run, or continue without it — this check is optional."},
	{"prepare/preservation-default", "Default `tpatch prepare <slug>` preserves existing intent artifact bytes and creates only a dependency-coherent missing suffix."},
	{"prepare/placement", "`tpatch prepare` is optional and stays outside lifecycle phase ordering and preflight."},
	{"prepare/regenerate-provider", "`--regenerate` requires a configured successful provider unless explicit `--allow-heuristic` is passed."},
	{"prepare/archive-limit", "The intent archive is byte-recovery while retained; it is not authorship or provenance, and it is not a general history or undo facility."},
	// feat-amend-dependent-warning (v0.7.0): every shipped skill
	// surface must mention the new `dependent-broken` derived label
	// so harness agents know what to do when `tpatch status` flags a
	// downstream feature whose base SHA was rewritten away by an
	// upstream amend or rebase. Substring match on the label name is
	// sufficient — the string is unique to this troubleshooting
	// bullet across all six surfaces.
	{"dependent-broken/troubleshoot-line", "dependent-broken"},
	{"patch-amend/refresh", "tpatch feature patch refresh <slug>"},
	{"patch-amend/fixup", "tpatch feature patch fixup <slug>"},
	{"patch-amend/stale-label", "parent-generation-stale"},
	{"land/conditional-retry", "`tpatch land <slug> --no-record` restages current files and is stricter than plain land, even with the DAG disabled"},
	{"land/history", "same-byte capture does not repair history"},
	{"land/staged-recovery", "preserve index-only edits and ensure intended source changes are unstaged or untracked"},
	// Wave β (v0.12.0, PRD-write-file-recipe-safety §3.1 + ADR-029 D1):
	// every shipped skill surface must mention the new `preimage_hash`
	// field on `write-file` operations so harness agents learn the
	// precondition contract at the same time the CLI enforces it.
	// Substring match on the field name is sufficient — the string is
	// unique to this schema addition across all six surfaces. Anti-drift
	// lesson from Wave α rev-0 F-SEXT-2: the schema change and the
	// parity anchor MUST land in the same commit.
	// Wave γ (v0.12.0, PRD-active-feature-session §4 D6 + ADR-027 D1):
	// every shipped skill surface must mention the local-buffer
	// storage lane `.tpatch/local/capture/` and the .gitignore rule
	// `.tpatch/local/` so harness agents learn (a) sessions are
	// FEATURE-scoped local buffers, (b) the buffer path MUST be
	// gitignored before writes, and (c) `tpatch init` installs the
	// rule. Substring match on each anchor is sufficient — both
	// strings are unique to Wave γ across all six surfaces.
	{"session-local-capture/root", ".tpatch/local/capture/"},
	{"session-local-capture/gitignore-rule", ".tpatch/local/"},
	// PRD-multi-slug-reconcile-canonical-safety (v0.12.1, ADR-030):
	// every shipped skill surface must mention `--cumulative-legacy`
	// so harness agents learn (a) multi-slug reconcile uses each
	// feature's canonical post-apply.patch by default, and (b) the
	// pre-v0.12.1 cumulative-derivation branch is behind an explicit
	// opt-in flag. Anti-drift lesson from Wave α rev-0 F-SEXT-2:
	// schema/flag change and parity anchor land in the same commit.
	{"multi-slug-reconcile/legacy-flag", "--cumulative-legacy"},
	// Cluster F' (v0.13.0, GH #6, PRD-rejected-feature-state §7 +
	// ADR-031 D10): every shipped skill surface must (a) teach the
	// terminal `rejected` state and its reject/reopen verbs, and (b)
	// carry the disambiguation from the pre-existing, unrelated
	// `tpatch reconcile --reject <slug>` shadow-worktree flag. The
	// name collision is the single highest-risk agent-confusion
	// surface in this feature, so the disambiguation sentence is
	// parity-locked rather than left to prose drift.
	{"rejected-state/terminal", "`rejected` is a terminal pre-implementation state"},
	{"rejected-state/include-flag", "--include-rejected"},
	{"rejected-state/disambiguation", "not the same as `tpatch reconcile --reject`"},
	// Cluster G' (v0.14.0, PRD-feature-unapply / ADR-032): every
	// shipped skill must teach the reversible working-tree operation,
	// its soft-dependent override, and the corrected distinction
	// between legal edge creation and hard-gate satisfaction.
	{"unapplied-state/preservation", "`unapplied` keeps the canonical patch"},
	{"unapplied-state/soft-override", "--allow-soft-dependents"},
	{"unapplied-state/edge-semantics", "Dependency edges onto an `unapplied` parent remain allowed"},
	{"unapplied-state/source-set", "applied/active/reconciling/reconciling-shadow → tpatch feature unapply"},
	// Cluster H' (v0.15.0, PRD-feature-resource-claims-and-capture-adapters
	// §3/§4/§7.2/§11 + ADR-033 D1/D5/D9): every shipped skill surface
	// must teach (a) that resources are audit sidecars rather than
	// canonical truth, (b) the immutable content-addressed publication
	// tree, (c) the mandatory Dolt trust flag and its re-pin verb,
	// (d) record's two-domain gating, (e) the binding exit taxonomy,
	// and (f) the Linux/macOS-only platform contract. Each anchor is a
	// verbatim phrase unique to this feature across all six surfaces,
	// so paraphrase drift fires the guard.
	{"feature-resource/audit-sidecar", "Resources are audit sidecars, never canonical patch or lifecycle truth"},
	{"feature-resource/batches-tree", "artifacts/resource-captures/"},
	{"feature-resource/no-raw-bytes", "never contains raw bytes or a timestamp"},
	{"feature-resource/trust-flag", "--trust-current-dolt"},
	{"feature-resource/record-gating", "publishes them only after the Git-side capture succeeds"},
	{"feature-resource/exit-taxonomy", "1 internal, 2 validation, 3 state/policy refusal"},
	{"feature-resource/platform", "supported on Linux and macOS only"},
}

// requiredRegexAnchors holds parity anchors that need richer matching
// than a literal substring check. Each anchor must match at least once
// in every shipped skill surface.
var requiredRegexAnchors = []struct {
	label string
	re    *regexp.Regexp
}{
	// Slice 3 (M16, v0.6.4) — revision-1 (external supervisor finding
	// on eab2c3c, 2026-05-10). Every shipped skill surface must
	// recommend the simplified one-verb invocation `tpatch apply
	// <slug>` (no explicit --mode flag). The CLI default has been
	// `--mode auto` since v0.6.0; this anchor locks the docs/skills
	// alignment so future drift back to `apply --mode execute` in
	// invocation-recommendation prose is caught at test time.
	//
	// The regex requires `tpatch apply <slug>` to be followed by one
	// of:
	//   - end-of-line (with optional trailing whitespace)
	//   - whitespace + a non-`-` non-whitespace character (e.g. `→`,
	//     `#`, `.`, a word — anything that is NOT the start of a
	//     CLI-flag continuation like ` --mode done`)
	//   - a backtick (closing inline-code wrapper such as
	//     `` `tpatch apply <slug>` ``)
	// This explicitly REJECTS substring false-passes such as
	// `tpatch apply <slug> --mode done` (the advanced-fallback
	// example), which previously satisfied a strings.Contains check
	// on the copilot prompt and generic workflow surfaces even though
	// neither carried a true standalone recommendation.
	//
	// The four-mode ladder (prepare/started/execute/done) remains
	// documented as an advanced fallback — this anchor only asserts
	// that the simple form is present, not that the ladder is gone.
	{
		label: "apply-default-auto/simple-invocation",
		re:    regexp.MustCompile("(?m)tpatch apply <slug>(?:\\s*$|\\s+[^-\\s]|`)"),
	},
}

// Skill format files that must mention all CLI commands.
var skillFiles = []struct {
	name string
	path string
}{
	{"Claude", "skills/claude/tessera-patch/SKILL.md"},
	{"Copilot", "skills/copilot/tessera-patch/SKILL.md"},
	{"Copilot Prompt", "prompts/copilot/tessera-patch-apply.prompt.md"},
	{"Cursor", "skills/cursor/tessera-patch.mdc"},
	{"Windsurf", "skills/windsurf/windsurfrules"},
	{"Generic", "workflows/tessera-patch-generic.md"},
}

func TestSkillParityGuard(t *testing.T) {
	for _, sf := range skillFiles {
		t.Run(sf.name, func(t *testing.T) {
			data, err := assets.Skills.ReadFile(sf.path)
			if err != nil {
				t.Fatalf("cannot read %s: %v", sf.path, err)
			}
			content := string(data)

			for _, cmd := range requiredCommands {
				if !containsExactCommand(content, cmd) {
					t.Errorf("%s (%s) missing CLI command: %q", sf.name, sf.path, cmd)
				}
			}
			for _, a := range requiredAnchors {
				if !strings.Contains(content, a.anchor) {
					t.Errorf("%s (%s) missing required anchor [%s]: %q",
						sf.name, sf.path, a.label, a.anchor)
				}
			}

			for _, a := range requiredRegexAnchors {
				if !a.re.MatchString(content) {
					t.Errorf("%s (%s) missing required regex anchor [%s]: %q",
						sf.name, sf.path, a.label, a.re.String())
				}
			}

			if err := validateOperationCandidateSkill(content); err != nil {
				t.Errorf("%s (%s) operation-candidate contract: %v", sf.name, sf.path, err)
			}
		})
	}
}

func containsExactCommand(content, command string) bool {
	pattern := `(?:^|[^A-Za-z0-9_-])` + regexp.QuoteMeta(command) + `(?:$|[\s` + "`" + `])`
	return regexp.MustCompile(pattern).MatchString(content)
}

func TestSkillRequiredCommandBoundarySensitivity(t *testing.T) {
	for _, command := range []string{
		"tpatch prepare",
		"tpatch feature intent-archive list",
		"tpatch feature intent-archive purge",
		"tpatch recipe assess",
		"tpatch recipe adopt",
		"tpatch recipe recover",
		"tpatch feature patch correct-bindings",
		"tpatch feature patch assess-effects",
		"tpatch feature patch compare-decision",
	} {
		t.Run(command, func(t *testing.T) {
			if containsExactCommand("run "+command+"-suffix", command) {
				t.Fatalf("suffix falsely satisfied exact command %q", command)
			}
			if containsExactCommand("run tpatch feature intent-archive --mode list", command) {
				t.Fatalf("--mode form falsely satisfied exact command %q", command)
			}
			if !containsExactCommand("run `"+command+" <slug>` now", command) {
				t.Fatalf("valid invocation did not satisfy exact command %q", command)
			}
		})
	}
}

// docsRefCandidateRe matches, in a single pass, EITHER a fully
// qualified URL token (consumed harmlessly so it cannot be
// reinterpreted as a docs reference) OR a candidate repo-relative
// `docs/...md` reference, including the variants `./docs/...md`,
// `../docs/...md`, and `/docs/...md`. Go's regexp has no
// lookbehind, so a single-pattern "preceded by `://`" exclusion
// isn't expressible; instead we list the URL alternative first
// and only treat the second branch (capture group 1) as a
// failure. The PRD §10 question 4 leaves URL policy open; for v1
// the guard forbids only bare repo-relative paths.
var docsRefCandidateRe = regexp.MustCompile(`[a-z][a-z0-9+.-]*://\S+|(?:^|[^A-Za-z0-9_])((?:\.{0,2}/)?docs/[A-Za-z0-9_./-]+\.md)\b`)

// findRepoRelativeDocsRefs returns every bare repo-relative
// `docs/...md` reference (including `./`, `../`, `/` prefixed
// variants) in `content`. URL-embedded paths are skipped because
// the URL alternative of `docsRefCandidateRe` consumes them
// without producing a capture in group 1.
func findRepoRelativeDocsRefs(content string) []string {
	var out []string
	for _, m := range docsRefCandidateRe.FindAllStringSubmatch(content, -1) {
		if len(m) > 1 && m[1] != "" {
			out = append(out, m[1])
		}
	}
	return out
}

// TestSkillDocReferencesAreSelfContained enforces ADR-020 / PRD
// `feat-skill-doc-references-user-visible`: shipped skill surfaces
// must not point end users at development-repo docs (e.g.
// `docs/land.md`, `docs/reconcile.md`) that are not installed by
// `tpatch init`. Any command-critical guidance must be inlined as
// a concise snippet in each surface so installed skills work
// offline. URL-prefixed references (`https://.../docs/foo.md`) are
// allowed for now (PRD §10 q4 left open); only bare repo-relative
// paths (and their `./`, `../`, `/` prefixed siblings) fail.
func TestSkillDocReferencesAreSelfContained(t *testing.T) {
	// Probe table — synthetic strings exercising every variant we
	// expect the guard to (dis)allow. Kept inside the test so a
	// future change to the regex must continue to satisfy them.
	probes := []struct {
		name      string
		content   string
		wantFails []string // expected captured docs paths
	}{
		{name: "bare", content: "See docs/land.md", wantFails: []string{"docs/land.md"}},
		{name: "dot-slash", content: "See ./docs/land.md", wantFails: []string{"./docs/land.md"}},
		{name: "dot-dot-slash", content: "See ../docs/land.md", wantFails: []string{"../docs/land.md"}},
		{name: "leading-slash", content: "See /docs/land.md", wantFails: []string{"/docs/land.md"}},
		{name: "parens", content: "(docs/land.md)", wantFails: []string{"docs/land.md"}},
		{name: "https-url", content: "See https://example.com/docs/land.md", wantFails: nil},
		{name: "http-url", content: "See http://example.com/docs/land.md", wantFails: nil},
		{name: "file-url", content: "See file:///home/user/docs/land.md", wantFails: nil},
	}
	for _, p := range probes {
		t.Run("probe/"+p.name, func(t *testing.T) {
			got := findRepoRelativeDocsRefs(p.content)
			if !reflect.DeepEqual(got, p.wantFails) {
				t.Fatalf("probe %q: got %#v, want %#v", p.name, got, p.wantFails)
			}
		})
	}

	for _, sf := range skillFiles {
		t.Run(sf.name, func(t *testing.T) {
			data, err := assets.Skills.ReadFile(sf.path)
			if err != nil {
				t.Fatalf("cannot read %s: %v", sf.path, err)
			}
			for _, ref := range findRepoRelativeDocsRefs(string(data)) {
				t.Errorf("%s (%s) contains forbidden repo-relative docs reference: %q — inline the guidance instead (ADR-020 / PRD-skill-doc-strategy)",
					sf.name, sf.path, ref)
			}
		})
	}
}

func TestAllSkillFilesExist(t *testing.T) {
	for _, sf := range skillFiles {
		t.Run(sf.name, func(t *testing.T) {
			_, err := assets.Skills.ReadFile(sf.path)
			if err != nil {
				t.Fatalf("skill file %s (%s) not found: %v", sf.name, sf.path, err)
			}
		})
	}
}

// TestSkillRecipeSchemaMatchesCLI extracts each ```json ... ``` block
// from every skill file, looks for a top-level `"operations"` array,
// and unmarshals it into the authoritative workflow.ApplyRecipe schema.
// Any field the skill documents that the CLI does not accept (e.g.
// `version`, `op` instead of `type`, `contents` instead of `content`,
// `occurrences` — bug-skill-recipe-schema-mismatch, v0.4.3) fails here.
// Prevents the skill docs from drifting out of sync with the code
// agents actually run.
func TestSkillRecipeSchemaMatchesCLI(t *testing.T) {
	for _, sf := range skillFiles {
		t.Run(sf.name, func(t *testing.T) {
			data, err := assets.Skills.ReadFile(sf.path)
			if err != nil {
				t.Fatalf("cannot read %s: %v", sf.path, err)
			}
			for _, problem := range recipeSchemaExampleProblems(sf.path, string(data)) {
				t.Error(problem)
			}
		})
	}
}

// recipeSchemaDocs are the user docs outside the embedded skills that show
// an apply-recipe.json example. GH #27 (F-V18-1): the authoritative example
// in docs/agent-as-provider.md carried a top-level `version` that the strict
// decoder rejects, because no guard read it.
var recipeSchemaDocs = []string{"docs/agent-as-provider.md"}

func TestDocRecipeSchemaMatchesCLI(t *testing.T) {
	for _, path := range recipeSchemaDocs {
		t.Run(path, func(t *testing.T) {
			data, err := os.ReadFile(filepath.Join("..", filepath.FromSlash(path)))
			if err != nil {
				t.Fatal(err)
			}
			for _, problem := range recipeSchemaExampleProblems(path, string(data)) {
				t.Error(problem)
			}
		})
	}
}

// TestRecipeSchemaExampleGuardSensitivity proves the recipe-example guard
// fails when the docs example is broken the way GH #27 found it, or loses
// its example altogether.
func TestRecipeSchemaExampleGuardSensitivity(t *testing.T) {
	const path = "docs/agent-as-provider.md"
	data, err := os.ReadFile(filepath.Join("..", filepath.FromSlash(path)))
	if err != nil {
		t.Fatal(err)
	}
	doc := string(data)
	if problems := recipeSchemaExampleProblems(path, doc); len(problems) != 0 {
		t.Fatalf("unmutated %s must pass: %v", path, problems)
	}
	const recipeStart = "```json\n{\n  \"feature\": "
	if strings.Count(doc, recipeStart) != 1 {
		t.Fatalf("%s: want exactly one recipe example starting %q", path, recipeStart)
	}
	for _, fixture := range []struct{ name, from, to string }{
		{name: "version-field-restored", from: recipeStart, to: "```json\n{\n  \"version\": 1,\n  \"feature\": "},
		{name: "feature-dropped", from: "  \"feature\": \"<slug>\",\n", to: ""},
		{name: "operation-type-renamed", from: "{ \"type\": \"ensure-directory\"", to: "{ \"op\": \"ensure-directory\""},
		{name: "example-removed", from: "\"operations\": [", to: "\"steps\": ["},
	} {
		t.Run(fixture.name, func(t *testing.T) {
			if strings.Count(doc, fixture.from) != 1 {
				t.Fatalf("fixture anchor %q must occur exactly once", fixture.from)
			}
			mutated := strings.Replace(doc, fixture.from, fixture.to, 1)
			if len(recipeSchemaExampleProblems(path, mutated)) == 0 {
				t.Fatal("recipe-example guard accepted a broken example")
			}
		})
	}
}

// recipeSchemaExampleProblems decodes every ```json block that has an
// "operations" key with the CLI's strict decoder. A file without such a
// block is a problem too: each guarded file must show a worked example.
func recipeSchemaExampleProblems(path, content string) []string {
	codeBlock := regexp.MustCompile("(?s)```json\\s*\\n(.*?)\\n```")
	var problems []string
	checked := 0
	for _, m := range codeBlock.FindAllStringSubmatch(content, -1) {
		block := m[1]
		if !strings.Contains(block, "\"operations\"") {
			continue
		}
		recipe, err := workflow.DecodeApplyRecipeStrict([]byte(block))
		if err != nil {
			problems = append(problems, fmt.Sprintf("%s: recipe JSON block does not match workflow.ApplyRecipe schema: %v\nBlock:\n%s",
				path, err, block))
			continue
		}
		if strings.TrimSpace(recipe.Feature) == "" {
			problems = append(problems, fmt.Sprintf("%s: recipe JSON block missing top-level `feature` field", path))
		}
		checked++
	}
	if checked == 0 {
		problems = append(problems, fmt.Sprintf("%s: no recipe JSON block found — every guarded file must include at least one worked apply-recipe.json example", path))
	}
	return problems
}
