# Tessera Patch — Generic Workflow

## Overview

Tessera Patch customizes forked open-source projects using natural-language patches while maintaining upstream compatibility.

## Invocation

`tpatch` is a compiled Go binary on PATH. Invoke it directly — do NOT wrap it:

- ✓ `tpatch <command>`
- ✗ `npx tpatch …` (not a Node package)
- ✗ `npm run tpatch …` (not an npm script)
- ✗ `python -m tpatch …` (not a Python module)

Always run from the repository root (where `.tpatch/` exists). Do not `cd` to speculative paths — use the current working directory.

## Phase Ordering

```
requested    → tpatch analyze    → analyzed
analyzed     → tpatch define     → defined
defined      → tpatch explore    → defined (exploration.md enriched)
defined      → tpatch implement  → implementing (apply-recipe.json ready)
implementing → tpatch apply <slug>                                  → applied
             OR tpatch apply --mode started / edit / --mode done    → applied (advanced)
applied      → tpatch record     → active
active       → tpatch reconcile  → active | upstream_merged | blocked
applied/active/reconciling/reconciling-shadow → tpatch feature unapply → unapplied → tpatch apply → applied
```

Never skip a phase. Never go backwards without `tpatch reconcile`.
Retirement audit: after a feature is confirmed upstreamed, `tpatch reconcile confirm-upstreamed <slug> [--json|--format json]` confirms the upstreamed outcome, runs the retirement audit, and appends cleanup-needed follow-ups; `tpatch reconcile audit-retirement <slug> [--json]` reports stale dependency/base metadata without mutating feature state.


## Before You Run Anything

1. `tpatch status <slug>` — see current state and last command.
2. `tpatch next <slug>` — get the exact next command (add `--format harness-json` for structured output).
3. Only then proceed. Do not guess the next phase from file presence.
4. Run tpatch record <slug> BEFORE git commit. If you already committed, prefer tpatch record <slug> --auto (infers base from .tpatch/upstream.lock + merge-base); fall back to tpatch record <slug> --from <base> when --auto refuses (ambiguous merge-base or empty lock). A clean working tree without --auto/--from is refused. Or run `tpatch land <slug>` to compose record + safe-stage (limits the index to the feature's apply path set plus `.tpatch/features/<slug>/`) + one Git commit carrying the locked four-trailer block (`Tpatch-Feature`, `Tpatch-Patch-SHA`, `Tpatch-Recipe-SHA`, `Tpatch-Base-Commit`) plus the repo `Co-authored-by:` trailer. Use `--dry-run` to preview without mutating; use `--allow-extra-paths` to opt into staging dirty paths outside the feature scope.
   After failure, inspect staged and current changes. `tpatch land <slug> --no-record` restages current files and is stricter than plain land, even with the DAG disabled. It checks patch, recipe and direct hard and supersedes edges against available history, not worktree effects. Recipe creation, edge edits or parent advances can block a retry. Before plain `tpatch land <slug>`, preserve index-only edits and ensure intended source changes are unstaged or untracked; same-byte capture does not repair history.
5. Run tpatch reconcile only on a CLEAN working tree at the target upstream state. Commit or stash first; reconcile refuses dirty trees, conflict markers, mid-merge state, and `*.orig` / `*.rej` leftovers. Reconcile is a mutating operation (it can replay patches and update `.tpatch/` artifacts), so re-run `tpatch record` afterwards to capture any changes. Multi-slug `tpatch reconcile a b c` uses each feature's canonical `post-apply.patch` as authoritative; pass `--cumulative-legacy` only when the stack was recorded cumulatively (each canonical patch is a superset of the previous — see ADR-030).
6. Use `tpatch reject <slug> --reason <code> --note "..." --evidence <path>` when a feature should never be implemented. `rejected` is a terminal pre-implementation state: it is reachable only from `requested`, `analyzed` or `defined`, it preserves the feature directory plus an append-only audit trail, and each `--evidence` file is content-hashed at rejection time. `--reason` is a closed enum (`not-a-bug`, `premise-disproved`, `obsolete`, `out-of-scope`, `unsafe`, `duplicate`, `superseded`). Rejected features are hidden from `tpatch status` unless you pass `--include-rejected`, and `tpatch next` only ever tells you to reopen them. Run `tpatch reopen <slug> --note "..."` to return a rejected feature to `requested`; every recorded evidence file is re-hashed on reopen and divergence is recorded, never blocking. This is not the same as `tpatch reconcile --reject`, which only prunes a shadow worktree.
7. Use `tpatch feature unapply <slug>` to remove a recorded feature patch from a clean working tree without deleting its metadata. `unapplied` keeps the canonical patch and audit history, remains visible in default status output, and `tpatch next` recommends `tpatch apply <slug>` to materialize it again. Hard and `supersedes` dependents always refuse unapply; soft dependents require `--allow-soft-dependents`. Dependency edges onto an `unapplied` parent remain allowed, but that parent does not satisfy a child's hard apply gate until reapplied.
8. Use the typed-resource verbs to record non-Git state a feature depends on: `tpatch feature resource add <slug> --kind <ignored-file|git-metadata|adapter-snapshot> --selector <sel>`, `tpatch feature resource list <slug>`, `tpatch feature resource remove <slug> <id>`, `tpatch feature resource clear <slug>`, `tpatch feature resource trust-dolt <slug> <id> --binary-sha256 <64hex>`, `tpatch feature resource capture <slug>` and `tpatch feature resource diff <slug>`. Resources are audit sidecars, never canonical patch or lifecycle truth. `capture` publishes an immutable content-addressed batch under `artifacts/resource-captures/` and atomically rewrites `current.json`; a tracked resource artifact never contains raw bytes or a timestamp. Declaring an `adapter=dolt` resource requires `--trust-current-dolt`, and re-pinning after a Dolt upgrade uses `tpatch feature resource trust-dolt` rather than remove+add. `tpatch record <slug> --resources` stages resources in memory and publishes them only after the Git-side capture succeeds. Resource verbs use a binding exit taxonomy: 1 internal, 2 validation, 3 state/policy refusal. Resource capture is supported on Linux and macOS only.

## 7-Phase Lifecycle

1. **Analyse** (`tpatch analyze <slug>`) — Assess compatibility and impact
2. **Define** (`tpatch define <slug>`) — Generate acceptance criteria and plan
3. **Explore** (`tpatch explore <slug>`) — Identify affected files and minimal changeset
4. **Implement** (`tpatch implement <slug>`) — Generate apply recipe, make changes
5. **Test** — Run project tests, verify acceptance criteria
6. **Record** (`tpatch record <slug>`) — Capture patches (tracked + untracked)
7. **Reconcile** (`tpatch reconcile`) — Re-evaluate when upstream updates

## Verify (freshness overlay)

**Verify before composing.** When you finish `tpatch apply` and want a cheap, machine-checkable signal that the feature is structurally healthy, run `tpatch verify <slug>`. Verify writes a freshness record on the feature; downstream readers see a `verified-fresh` label until the recipe, patch, or any hard parent's state drifts, at which point the label flips to `verified-stale`. The lifecycle state is never changed by verify — `applied` stays `applied`. Verify is read-only on the working tree. It does **not** run the project's test suite; for that, use `tpatch test`. Historical-closure options (`--closure-*`) are for a human-requested investigation: they require `--no-write`, appear in the report, and never skip history.

Run `tpatch verify --all` to walk every tracked feature in topological order; pre-apply features are reported with a `skipped: pre-apply` row at their topo position. Non-zero exit if any feature failed.

If `tpatch status` reports `dependent-broken`, a downstream feature's base SHA is no longer reachable — re-record affected features on the new base or run `tpatch reconcile`.

If you need to correct an already-recorded feature patch, use `tpatch feature patch refresh <slug> [--reason "..."]` for the same logical patch or `tpatch feature patch fixup <slug> --reason "..."` for an explicit fixup generation (the target generation is auto-derived from the manifest). Plain `tpatch record <slug>` remains compatible; later byte-changing records are tracked as refreshes. If `tpatch status` reports `parent-generation-stale`, refresh or reconcile downstream features against the parent's current generation.

Run `tpatch doctor [--dry-run] [--fix] [--json] [--check <id>] [--release-metadata <file>]` to diagnose tpatch metadata drift before reconcile or cleanup; Doctor reports feature metadata, patch-generations manifests, installed skill assets, lock/evidence artifacts, release drift (D6 via local --release-metadata snapshots), recipe schemas, and workspace invariants.

## Quick Start

```bash
tpatch init --path /path/to/fork
tpatch add "Your feature description"
tpatch analyze <slug>
tpatch define <slug>
tpatch explore <slug>
# Make changes...
tpatch apply <slug> --mode done
tpatch record <slug>
tpatch status
```

## CLI Commands

- `tpatch init` — Initialize workspace
- `tpatch add` — Create feature request
- `tpatch status` — Feature dashboard
- `tpatch analyze` — Run analysis
- `tpatch define` — Generate spec
- `tpatch explore` — Explore codebase
- `tpatch implement` — Generate recipe
- `tpatch apply` — Execute/record session
- `tpatch record` — Capture patches
- `tpatch land` — Project a feature into Git history (one commit + Tpatch-Feature trailer block)
- `tpatch reconcile` — Reconcile with upstream
- `tpatch provider check` — Validate provider
- `tpatch config show|set` — Manage config
- `tpatch cycle <slug>` — Full lifecycle in one command (add `--interactive` for prompts)
- `tpatch test <slug>` — Run the configured `test_command` and record the result
- `tpatch verify <slug>` — Run integrity/freshness checks, including `recipe_generation_coverage`, against the feature and dependencies
- `tpatch doctor [--dry-run] [--fix] [--json] [--check <id>] [--release-metadata <file>]` — Diagnose metadata drift, including D6 release snapshots and read-only D10 recipe coverage
- `tpatch next <slug>` — Emit the next action (use `--format harness-json` for structured output)
- `tpatch session start <slug>` — Start a feature-scoped local session under `.tpatch/local/capture/<slug>/<cs_id>/`
- `tpatch session stop <slug>` — Close an active session (state `active` → `closed`; no committed writes)
- `tpatch session list [<slug>]` — List local sessions (`--json` for deterministic output)
- `tpatch session summarize <slug>` — Preview/write a redacted committed summary (`--write` to publish; also transitions source session to `promoted` per PRD §5 D9 rule 3)
- `tpatch session purge [<slug>]` — Delete local session buffers (dry-run default; `--yes` to confirm)

## Local session buffers (v0.12.0)

`tpatch session` manages feature-scoped local capture buffers.
`.tpatch/local/capture/` is LOCAL private state — never committed.
`tpatch init` appends `.tpatch/local/` to `.gitignore` per
PRD-active-feature-session §4 D6 mandate 1 + ADR-027 D1.
Six-mandate refusal contract at PRD §4 D6:

1. `tpatch init` installs the `.tpatch/local/` `.gitignore` rule.
2. If `.gitignore` cannot be edited, init refuses and prints the rule.
3. `session start` verifies the concrete path is effectively ignored before writes.
4. Refuse when Git is unavailable OR the path is not ignored.
5. Verification uses `git check-ignore` (effective), NOT textual `.gitignore` matching.
6. Pre-PRD workspaces: writers prompt/refuse until (1)-(5) hold; fallback path is `.git/tpatch/capture/`.

Promotion (local raw session → committed redacted summary at
`.tpatch/features/<slug>/artifacts/context/<ctx_id>.json`) is EXPLICIT
and OPT-IN per PRD §5 D9. Raw session bodies NEVER cross the
local→committed boundary; only redacted summaries do (PRD §5 D11).
Sessions are feature-scoped; a session for feature A cannot observe
feature B's buffer (PRD §7 D18).

## Reconciliation

When upstream releases a new version, run `tpatch reconcile`. The 4-phase decision tree determines each feature's fate:

1. **Reverse-apply** — Is the patch already in upstream? → UPSTREAMED
2. **Operation-level** — Opt-in immutable effect proof: all-present confirms only with CG1-CG7; conflict/mix continue to later phases
3. **Provider-assisted** — LLM semantic check → structural differences
4. **Forward-apply** — Clean → REAPPLIED; conflict → validated opt-in candidate for explicit acceptance, otherwise BLOCKED

## You Are the Provider

Every LLM phase has two paths:

- **Path A — CLI-driven**: `tpatch <phase> <slug>` — configured provider generates the artifact.
- **Path B — Agent-authored**: author the artifact yourself under `.tpatch/features/<slug>/`, then `tpatch <phase> <slug> --manual` to advance feature state without calling the provider.

You are the provider when no provider is configured, the provider returns empty/truncated/insufficient output (common with implement — 1-op stubs, ensure-directory-only, truncated JSON), or you have more context than it does. Path B is normal, not exceptional — do not wait for a better recipe.

Phase → artifact → state contract (the `--manual` flag validates this):

| phase | artifact | advances state to |
|---|---|---|
| analyze | `analysis.md` | `analyzed` |
| define | `spec.md` | `defined` |
| explore | `exploration.md` | `defined` |
| implement | `artifacts/apply-recipe.json` (JSON-validated) | `implementing` |

## Recipe identity and same-byte corrections

- On Linux or macOS, `tpatch recipe assess <slug> --manual` checks HEAD;
  `tpatch recipe adopt <slug>` checks only the recorded apply base. Both
  are read-only, not acceptance or replay permission. Keep the existing
  `tpatch implement <slug> --manual` checkpoint. Stop on `owner-mismatch`;
  check the recipe `feature` and status `slug` against the directory.
- Pending or unknown lanes block ordinary commands workspace-wide.
  `tpatch recipe recover <slug> --inspect` only lists names and shapes;
  it never decodes journals or repairs anything. Preserve every entry
  before recovery. There is no automatic backup. Never delete a lane by name.
- For read-only effect review, pipe one canonical `tpatch/effect-request/v1`
  to `tpatch feature patch assess-effects --json` (8 MiB plus optional LF).
  For larger replay files, use the same `--max-file-mib` (8-16, default 8)
  on all stages and compare-decision. The total remains 64 MiB.
  Standalone plan only, without variants: `--max-total-mib` (64-10240)
  allows extra discarded history reads for diagnostics, not usable checks.
  Only with that flag, `--allow-unverified-supersedes LANDING:OWNER:PREDECESSOR`
  probes an absent manifest at the owner's landing; always refuses, no waiver.
  Keep the full commit Pin fixed across `plan`, `reproduce`, then `check`.
  Supply external observations and distinct required and forbidden controls,
  including separate child evidence for substitution. Never execute evidence.
  Stop on `Contradicted` or `Unknown`. Consistency is not approval; reproduce
  and review evidence and binding digests independently.
- For read-only comparison, use `tpatch feature patch compare-decision --json`
  with independent `--pin`, `--decision-sha256` and `--decision-length` values.
  Pipe canonical effect review, binding review, decision (64 KiB each) and
  final B1 `check` request (8 MiB), separated by LF with one optional final LF.
  Stop unless `Status` is `match`. A match is not approval. Authenticate roles
  and check current decision history separately. Exclude LF from all digests.
- For unchanged patch bytes, use the read-only Linux/macOS preview:
  `tpatch feature patch correct-bindings <slug> --json`. Review the first
  inconsistent edge, blockers, live recipe, proposed parents and affected
  dependents. A hard-parent substitution needs a reviewed statement at
  `.tpatch/features/<slug>/artifacts/prerequisite-statements/<parent>.md`.
  The command never edits the graph.
  `tpatch status`, `tpatch doctor` (D2) and `tpatch feature deps <slug>`
  show prospective diagnostics only: `proof-not-rechecked` means bindings
  match, not fresh proof. Corrections grant no authority and change no
  verify verdict, anchor or exit code.
- Never automate `--accept` or `--discard-prepared`. Stop for human review
  of the exact plan. Correction writes require Linux ext4 or local macOS APFS.
  `--accept <plan-id>` publishes or resumes prepared work only with the
  original plan, identical inputs and fresh full proof. After `cleanup-incomplete`,
  inspect again: `--accept` with `publication.cleanup_plan_id` can only
  finish cleanup, never install a missing final.
  `--discard-prepared <original-plan-id>` clears only proved-owned prepared
  evidence with no final. Discard grants no acceptance or eligibility.
  Preserve conflicts and unjournaled residue for manual investigation.

## Recipe generation and coverage authority

Recipe coverage is necessary, not sufficient, for future replay eligibility; it is not cross-base safety.
A warn/exit0 coverage row is not eligibility and never grants replay permission.
The canonical `post-apply.patch` remains feature intent; neither coverage nor a producer label authorizes replay.

Under `.tpatch/features/<slug>/artifacts/`, `recipe-coverage.json` (C) binds exact
readable patch/recipe bytes, reference and effects. `recipe-capture-event.json`
(E) is independently built from immutable observation/final bound inputs and
contains C's raw-byte hash. E is published atomically before C atomically last.
Single-file atomicity is not a transaction: interruption can preserve an old
coherent pair on a same-byte event; differing mixed pairs are detectable.
Independent unkeyed consistency is not authenticated authorship or historical
proof; coordinated consistent edits or whole-set rollback are not detected.
Only a real producer repairs the pair, never a reader inventing evidence.
Readers independently reconstruct content and trees; neither persisted file
is proof by itself.

| Producer | Identity | Commands / governed event |
|---|---|---|
| P1 | `record` | `tpatch record <slug>` including `--auto`, `--from`/`--to`, `--staged`, `--unstaged`; `tpatch land <slug>` embeds P1, not a new producer. |
| P2 | `feature-patch-amend` | `tpatch feature patch refresh <slug>` / `tpatch feature patch fixup <slug> --reason "..."`; non-empty same-patch checkpoint writes only E + C, not patch/recipe/provenance/generation/marker/state. Empty capture is no event. |
| P3 | `reconcile-accept` | Resolver `tpatch reconcile --accept <slug>` (also `--resolve --apply` auto-accept) refreshes patch, preserves recipe and republishes the pair. Operation `tpatch reconcile --accept-candidate <slug>` regenerates the complete residual recipe and publishes E then C under journaled acceptance. |
| P4 | `cycle` | `tpatch cycle <slug>` patch-capture step; earlier implement is P6. Skipped/declined/empty patch steps owe no P4 event. |
| P5 | `apply-done` | `tpatch apply <slug> --mode done` / auto apply's done step on patch write; state-selected canonical-patch reapply is separate, not a P5 write event. |
| P6 | `implement` | `tpatch implement <slug>` provider/heuristic writes and successful `tpatch implement <slug> --manual` checkpoints; `no-capture`, including raw undecodable provider output as incomplete. |
| P7 | `artifact-edit` | `tpatch edit <slug> artifacts/apply-recipe.json` / `tpatch edit <slug> artifacts/post-apply.patch`; changed bytes at the resolved canonical path, even before editor error. Root decoys, other artifacts and unchanged edits are no event. |

**Editor failures:** `tpatch edit` returns a non-zero exit when the editor
process fails, even if coverage publication succeeds. It still inspects
bound-artifact changes and attempts coverage publication for changed canonical
recipe/patch bytes before returning the editor error. A non-zero exit does not
imply that saved edits were rolled back. An editor-only failure normally returns
tpatch exit 1, not the editor's exact exit code.

Every governed event finalizes the pair, including incomplete/same-byte events.
Publication failure is nonzero and suppresses success-shaped completion.
External edits publish nothing; bound-byte drift is detected on read.

**D16:** derive the entire canonical recipe freshly; compare all raw bytes,
not file sets, parsed operations, formatting-equivalent JSON, labels or prior
provenance. Equality permits convergent provenance repair without rewriting
matching recipe bytes. Otherwise preserve manual/provider recipe and provenance
bytes; record/P2 may mark `recipe-stale.json`. Explicit
`tpatch record <slug> --regenerate-recipe` replaces only with a complete
derivation; unsupported effects withhold a partial recipe or preserve an
existing one, even when regeneration is requested.
P1/P2 create a missing recipe only from a complete derivation.
`record --no-recipe-autogen` suppresses automatic creation, not explicit regeneration.
P2's paired `producer-patch-rewrite` / `recipe-not-regenerated` reasons require
a rewritten patch no longer exactly covered, simulated and reclassified by
the preserved recipe. Formatting-only D16 mismatch does not raise the pair;
the stale marker still makes coverage incomplete (ADR-040).

**ADR-039 completeness:** only `write-file` with present, non-null
`preimage_hash` is admissible; explicit `""` gates creation. `append-file`,
`replace-in-file` (even exact replacement) and ungated writes cannot satisfy
v1 completeness (`operation-not-reclassifiable` for assigned effects).
The mixed-operation example below remains executable under existing gates,
not a complete-coverage example. All ten predicates must hold:

1. Present canonical patch, fully strict-parsed, with at least one effect.
2. Durable `reference.kind: commit`.
3. Readable, decodable recipe owned by the coverage feature.
4. Every normalized patch effect exactly once; no extra effects.
5. Every operation assigned to an effect; no surplus operations.
6. Repository-safe effect/operation paths; no two operations claim one path.
7. Every effect `represented`; all effect/record reason arrays empty.
8. Required sides observed with exact modes/hashes on present sides, including observed absence where required.
9. Full immutable-preimage simulation reproduces exact postimage bytes, existence and supported modes without unmodeled changes.
10. Simulated-result reclassification is already-present for every operation and writes no byte.

`cross_base_status`: incomplete → `unsupported`; complete existing-file writes
→ `consumer-derivation-required`; complete exclusively empty-gated creations
→ `reference-tree-only`. GH #13 independently derives candidates under the opt-in
below; no replay anchors are persisted. Broader operation coverage stays GH #24 work.

**Readers:** verify's `recipe_generation_coverage` orders malformed C, then
owner/raw-byte/reference/E binding failures (block/exit 2), then valid incomplete
coverage, current stale marker and genuinely absent C (warn/exit0), otherwise
passes. Missing/invalid E beside C uses `recipe-coverage-capture-evidence-invalid`.
Legacy no-C, including old `recipe-stale.json` or orphan E, remains
warn/verify-green absent other failures. Recipe execution and auto apply's
pre-prepare preflight refuse binding failures first. Valid incomplete coverage
with no readable/decodable recipe refuses before mutation:
`recipe-generation-incomplete`, exit 2; no partial synthesis or silent patch
fallback. Decodable incomplete recipes retain execution with a non-authority
warning and all other gates. Legacy missing/invalid-recipe errors retain
existing behavior.

**ADR-042 ordered no-write:** initial preimage authorization and exact-postimage
equality are separate. Equality grants only a no-write exemption, proved at each
operation's sequential position and rechecked before skipping; it cannot grant
fallback write permission. Invalidated postimage-only witnesses refuse before
any operation; originally authorized writes retain ordinary execution.
Skips increment `Applied` and `Skipped` with
`[write-file] <path>: already present (exact postimage), no write`. Dry-run uses ordered
previews without writes. Missing/unreadable targets, malformed gates, containment,
`created_by`, later-touch warnings and supersession severity remain independent;
explicit superseded drift may warn/write under existing audit-not-safety policy.
The 8 MiB projection bound does not limit streaming equality or large-file no-ops.

**Recovery:** `tpatch doctor --check D10` is read-only, warning-only and
`Fixable:false` even with `--fix`. Regeneration guidance requires dry feasibility
of the actual named record command, complete derivation and pair publication;
otherwise `recipe-generation-no-truthful-regeneration` calls for manual review.
Review a withheld recipe's patch and run `git apply --check` before deliberate
`git apply`, or author a full recipe and `tpatch implement <slug> --manual`
(moves to `implementing`, including from `applied`). Already-applied effects
need no reapplication. The state-selected canonical-patch `tpatch apply <slug>`
path stays separate; coverage does not select that path.

## apply-recipe.json schema

```json
{
  "feature": "<slug>",
  "operations": [
    { "type": "ensure-directory", "path": "src/feature/" },
    { "type": "write-file", "path": "src/a.ts",
      "preimage_hash": "",
      "content": "export const x = 1;\n" },
    { "type": "replace-in-file", "path": "src/b.ts",
      "search": "export * from \"./legacy\";\n",
      "replace": "export * from \"./legacy\";\nexport * from \"./feature/a\";\n" },
    { "type": "append-file", "path": "src/changelog.md",
      "content": "\n- added feature/a\n" }
  ]
}
```

Semantics:

- Ops: `ensure-directory`, `write-file { path, content }`, `replace-in-file { path, search, replace }`, `append-file { path, content }`. No `delete-file` / `rename-file` yet — use Path B + `git rm` for deletes.
- **`write-file` safety** — `preimage_hash` is `sha256:<64 lowercase hex>` over expected initial bytes, `""` for creation, or omitted for legacy warning/ordinary-write behavior. Ordered exact-postimage proof can skip writing, never grant new write permission; other gates and supersession severity remain independent (see above).
- Optional `created_by` (string, parent feature slug) on any op — from v0.6.0 a **live apply-time gate**: `apply --mode execute` rejects ops whose `created_by` parent is missing from `depends_on` (hard-parent miss fails in execute, warns in `--dry-run`). Omit unless the recipe declares feature-DAG provenance.
- `replace-in-file.search` is a **literal string match, not a regex**. Paste the exact text, include surrounding lines for uniqueness.
- `replace-in-file` replaces exactly one occurrence per op. Emit multiple ops to replace several copies.
- All `path` values are repo-relative. `../`, absolute paths, or symlinks outside the repo abort `apply --mode execute` (`EnsureSafeRepoPath`).
- Operations execute in order; later ops may depend on earlier ops.

## Patch vs recipe — mental model

- `artifacts/post-apply.patch` — authoritative git diff. **The patch captures intent.**
- `artifacts/apply-recipe.json` — deterministic script targeting a specific upstream snapshot.

When they disagree (e.g. the recipe's `replace-in-file` can no longer find its anchor because upstream edited the line), trust the patch. Use the coverage diagnostics and feasible regeneration/manual recovery above.

## If reconcile returns 3WayConflicts

1. **Never pop the stash.** It holds your pre-reconcile tree.
2. Restore only the tpatch metadata so you can see the feature's intent:
   `git checkout stash@{0}^3 -- .tpatch/`
3. Read `.tpatch/features/<slug>/spec.md` (intent), `.tpatch/features/<slug>/artifacts/post-apply.patch` (diff), and the new upstream version of each conflicted file.
4. Hand-author a resolution that preserves **both** intents.
5. `tpatch apply <slug> --mode done && tpatch record <slug>`.

## Feature dependencies (v0.6.0+)

Tessera Patch tracks a dependency DAG between features. Declare parents in `status.json` `depends_on`, or via the CLI:

- `tpatch feature deps <slug>` — print depends_on + dependents.
- `tpatch feature deps <slug> add <parent>[:hard|:soft]` — add an edge (defaults to hard).
- `tpatch feature deps <slug> remove <parent>` — remove an edge (atomic).
- `tpatch amend <slug> --depends-on <parent>[:hard|:soft]` — same, in batch with other edits.
- `tpatch amend <slug> --remove-depends-on <parent>` — same, in batch.
- `tpatch feature deps --validate-all` — global validation (cycles, dangling, kind conflict).
- `tpatch status --dag` (add `--json` for harnesses) — render the DAG tree. Add a slug to scope to one feature's parents + children.

Edge kinds:

- **hard** (default) — `tpatch apply <child>` is blocked until every hard parent reaches state `applied` or `upstream_merged`.
- **soft** — ordering hint only; never gates apply.
- **supersedes** — the newer feature declares `{slug: <older>, kind: "supersedes"}` to replace the older historical feature. The historical feature is preserved but excluded from default replay/reconcile/next when the superseder is active and healthy (ADR-028 D6).

Composable reconcile labels overlay on `Reconcile.Outcome`:

- `waiting-on-parent` — at least one hard parent has not yet been applied.
- `blocked-by-parent` — at least one hard parent is in a terminal-failure verdict.
- `stale-parent-applied` — a hard parent was updated after the child's last reconcile.
- Compound: when the child's own outcome is `blocked-requires-human` AND `blocked-by-parent` is set, `EffectiveOutcome` reports `blocked-by-parent-and-needs-resolution` (display-only — programmatic decisions still read `Outcome` and `Labels` separately).

Recipe operations may set `created_by: "<parent-slug>"` to declare DAG provenance. From v0.6.0 this is a **live apply-time gate**: `tpatch apply --mode execute` rejects an operation whose `created_by` parent is missing from `depends_on` (hard fail in execute, downgraded to a warning in `--dry-run` per PRD §4.3).

Removing a feature with downstream dependents requires `--cascade`:

- `tpatch remove <slug>` — refuses if any dependent exists.
- `tpatch remove <slug> --cascade` — TTY confirms, then removes leaves first (reverse-topological order).
- `tpatch remove <slug> --cascade --force` — required for non-TTY use.
- **`--force` alone never bypasses the dep-integrity gate** — it only suppresses the TTY confirm prompt (PRD §3.7, ADR-011 D7).

Toggle the whole feature with `features_dependencies: true|false` in `.tpatch/config.yaml` (default `true` from v0.6.0).

## Operation replay candidates (v0.18.0)

`operation_candidate_enabled` is default off. Opt in with
`operation_candidate_enabled: true` in `.tpatch/config.yaml`; omission or
`false` disables derivation. This key is not supported by `tpatch config set`.
Use `tpatch reconcile <slug> --upstream-ref <ref>` after the normal clean-tree
preflight. Only single-slug `applied`/`blocked` features qualify, with complete
paired capture/coverage, independently rederived immutable inputs and safe
unambiguous insertions/creations. An unsupported effect withholds the whole
candidate; upstream deletions stay deleted.

With the opt-in enabled, phase 2 is not a shortcut around later phases:

```text
→ All already-present → UPSTREAMED only with CG1-CG7; otherwise confirmation gate → BLOCKED
→ Any conflict → nonterminal phase-2 BLOCKED classification; continue phases 3 and 4
→ Mix (present/applicable, at least one applicable) → nonterminal; candidate only after a phase-4 conflict
```

CG1-CG7 require a fresh invocation-local proof, independent E1-E15/effect
recomputation and the exact qualifying upstream evidence entry.
Stored labels, confidence and hashes are not replay or confirmation authority.
Provider fallback remains available; `--resolve` suppresses candidate publication.
A clean phase-4 reapply wins; live conflict markers still block.
Candidate-ready means `still_needed`, not accepted or retired; State/Notes stay
unchanged. Equal inputs reuse the same validated candidate. Generation performs
structural and idempotency checks, not configured project tests.

| Action | Exact command |
|---|---|
| Review diff | `tpatch reconcile --candidate-diff <slug>` |
| Explicitly accept | `tpatch reconcile --accept-candidate <slug>` |
| Reject and prune | `tpatch reconcile --reject-candidate <slug>` |
| Clear rejected IDs | `tpatch reconcile --clear-candidate-rejections <slug>` |
| Explicit recovery | `tpatch reconcile --resume-candidate-recovery <slug>` |

Review the diff and intent before explicit acceptance; there is no candidate
auto-accept. Each flag takes the slug as its value, with no positional slug.
Only `--path` and `--format human|json` may accompany it; `--help` remains help.
Other reconcile flags are mutually exclusive with these actions.
Resolver `--accept`, `--reject`, `--shadow-diff` are not candidate aliases;
accept or reject a pending candidate before using the resolver.
`tpatch reconcile review list <slug>` separates phase-local verdict-bearing
evidence from supporting diagnostics and the returned outcome.

Acceptance rederives/rematerializes under feature-then-global locks and runs
configured `test_command` tests in the candidate before rechecking bindings.
It requires upstream ancestry, not HEAD equality, plus exact path bytes/native
modes/absence CAS, repeated immediately before the first live write. It publishes
the residual patch, regenerated recipe, provenance, generation and complete E/C
(E before C, C last), then records the upstream base and `applied` state.
No live index, refs or reflogs are rewritten; no commit, rebase or history rewrite.
It neither applies the textual patch to live files nor copies a resolver shadow.

Acceptance is journaled and rollback-capable, not filesystem-wide atomic or
cross-host exclusion. `recovery-required` blocks ordinary actions until explicit
recovery: no commit marker restores snapshots/absences and prior Apply/State to
pending; a committed marker permits cleanup only. A late CAS refusal preserves
the foreign edit and journal. Never delete recovery evidence to bypass the gate.
Terminal exits: 0 completed; 2 validation/CAS/binding/test refusal; 3
state/lock/recovery refusal or completed rollback; 1 internal/failed rollback.

## Reconcile Phase 3.5 — Provider-assisted conflict resolution (v0.5.0)

On 3-way conflict, `tpatch reconcile --resolve` asks the provider to merge each conflicted file inside a **shadow worktree** (`.tpatch/shadow/<slug>-<ts>/`). The real working tree is never touched until you accept.

Flags:
- `--resolve` — enable phase 3.5 (off by default; no heuristic fallback — ADR-010 D9).
- `--apply` — auto-accept when every file is `resolved`. Requires `--resolve`.
- `--max-conflicts N` — abort before calling the provider if conflicts > N (default 10).
- `--model <name>` — override resolver model.
- `--accept <slug>` / `--reject <slug>` / `--shadow-diff <slug>` — terminal ops on a pending shadow session (mutually exclusive; slug is the flag value, not a positional arg).

Verdicts: `shadow-awaiting` (all files resolved; feature state `reconciling-shadow`), `blocked-requires-human` (validation failed or no provider), `blocked-too-many-conflicts` (count > `--max-conflicts`).

Each resolver run writes `.tpatch/features/<slug>/artifacts/resolution-session.json` — per-file status, validation reasons, shadow path. Agents acting as the provider (Path B) can edit the shadow files and then run `tpatch reconcile --accept <slug>`.

On `--accept`, tpatch applies non-conflicting hunks of `post-apply.patch` via 3-way merge (excluding resolved files), copies resolved files from shadow → real tree, refreshes `post-apply.patch`, snapshots the delta as `patches/NNN-reconcile.patch`, and marks the feature `applied`. P3 preserves `apply-recipe.json` and republishes E + C. Use the coverage diagnostics and feasible regeneration/manual recovery above; plain `record` need not replace a preserved recipe.

## Optional intent preparation and recovery

`tpatch prepare` is optional and stays outside lifecycle phase ordering and preflight.

Default `tpatch prepare <slug>` preserves existing intent artifact bytes and creates only a dependency-coherent missing suffix. It prefers the configured provider and falls back to disclosed heuristic output when the provider is absent or fails.

`tpatch prepare <slug> --manual` adopts a complete hand-authored three-document bundle without calling a provider or changing artifact bytes. `tpatch prepare <slug> --regenerate` replaces the complete bundle and archives eligible prior bytes. `--regenerate` requires a configured successful provider unless explicit `--allow-heuristic` is passed.

`tpatch prepare <slug> --dry-run` computes a plan without provider calls, Git processes, locking, or writes. `tpatch prepare <slug> --abandon-transaction` previews moving interrupted local transaction evidence aside; add `--yes` to act. It does not undo or repair canonical files.

`tpatch prepare <slug> --check` is read-only and optionally reports the structural state of the three intent Markdown artifacts plus the optional `artifacts/analysis.json` sidecar. It never advances state.

`tpatch prepare <slug> --check` exits 2 when the intent bundle is incomplete. That is a report result, not a workflow or system failure: the command wrote nothing, changed nothing, and the per-artifact rows say exactly what is missing. Author the missing files and re-run, or continue without it — this check is optional.

Use `tpatch feature intent-archive list <slug>` to inspect retained prior bytes and repair state. Bound retention with `tpatch feature intent-archive purge <slug> --blob <hash> --yes`, `--generation <id> --yes`, `--orphans --yes`, or `--all --yes`; omit `--yes` for a preview.

The intent archive is byte-recovery while retained; it is not authorship or provenance, and it is not a general history or undo facility. It does not certify semantic quality or make current artifacts canonical. Deleting a committed blob from the current tree does not rewrite Git history.
