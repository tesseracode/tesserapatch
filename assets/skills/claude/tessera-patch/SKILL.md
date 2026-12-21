---
name: tessera-patch
description: Customize open-source projects through natural-language patches while maintaining upstream compatibility.
---

# Tessera Patch — Claude Code Skill

## What This Is

Tessera Patch is a framework for customizing open-source projects through natural-language-driven patching. This skill teaches you the methodology.

## You Are the Provider

The tpatch CLI has two paths for every LLM-driven phase:

- **Path A — CLI-driven.** Run `tpatch <phase> <slug>`; the configured provider generates the artifact; tpatch advances feature state.
- **Path B — Agent-authored.** Author the artifact yourself under `.tpatch/features/<slug>/` following the schemas in this skill; run `tpatch <phase> <slug> --manual` to advance feature state without calling the provider.

**You are the provider** whenever any of these are true:

- No provider is configured (`tpatch provider check` fails).
- The provider returned an empty, truncated, or obviously insufficient response (e.g. a 1-operation `ensure-directory` recipe, missing spec sections, a `write-file` with empty `contents`).
- You have more context about the codebase than the provider does (larger context window, loaded files, recent edits).

Path B is **normal**, not exceptional. Prefer it over re-running Path A with different prompts when you already know what the artifact should contain. Do not wait for a better recipe.

When in doubt, `tpatch status <slug>` tells you what phase you are in. `tpatch next <slug>` tells you what command to run next. Then pick Path A or Path B.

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
implementing → tpatch apply                                         → applied
             OR tpatch apply --mode started / edit / --mode done    → applied (advanced)
applied      → tpatch record     → active
active       → tpatch reconcile  → active | upstream_merged | blocked
applied/active/reconciling/reconciling-shadow → tpatch feature unapply → unapplied → tpatch apply → applied
```

Never skip a phase. Never go backwards without `tpatch reconcile`.
Retirement audit: after a feature is confirmed upstreamed, `tpatch reconcile confirm-upstreamed <slug> [--json|--format json]` confirms the upstreamed outcome, runs the retirement audit, and appends cleanup-needed follow-ups; `tpatch reconcile audit-retirement <slug> [--json]` reports stale dependency/base metadata without mutating feature state.


## Verify (freshness overlay)

**Verify before composing.** When you finish `tpatch apply` and want a cheap, machine-checkable signal that the feature is structurally healthy, run `tpatch verify <slug>`. Verify writes a freshness record on the feature; downstream readers see a `verified-fresh` label until the recipe, patch, or any hard parent's state drifts, at which point the label flips to `verified-stale`. The lifecycle state is never changed by verify — `applied` stays `applied`. Verify is read-only on the working tree. It does **not** run the project's test suite; for that, use `tpatch test`. Historical-closure options (`--closure-*`) are for a human-requested investigation: they require `--no-write`, appear in the report, and never skip history.

Run `tpatch verify --all` to walk every tracked feature in topological order; pre-apply features are reported with a `skipped: pre-apply` row at their topo position. Non-zero exit if any feature failed.

If `tpatch status` reports `dependent-broken`, a downstream feature's base SHA is no longer reachable — re-record affected features on the new base or run `tpatch reconcile`.

If you need to correct an already-recorded feature patch, use `tpatch feature patch refresh <slug> [--reason "..."]` for the same logical patch or `tpatch feature patch fixup <slug> --reason "..."` for an explicit fixup generation (the target generation is auto-derived from the manifest). Plain `tpatch record <slug>` remains compatible; later byte-changing records are tracked as refreshes. If `tpatch status` reports `parent-generation-stale`, refresh or reconcile downstream features against the parent's current generation.

Run `tpatch doctor [--dry-run] [--fix] [--json] [--check <id>] [--release-metadata <file>]` to diagnose tpatch metadata drift before reconcile or cleanup; Doctor reports feature metadata, patch-generations manifests, installed skill assets, lock/evidence artifacts, release drift (D6 via local --release-metadata snapshots), recipe schemas, and workspace invariants.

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

## Phases — Path A and Path B

Each phase below has the same shape: purpose, artifact, Path A command, Path B author-and-advance, quality checklist.

### Phase: analyze

- **Purpose**: Compatibility + impact analysis. Is this feature already upstream? Is it compatible with the project?
- **Artifact**: `.tpatch/features/<slug>/analysis.md` (plus `artifacts/analysis.json`)
- **Path A**: `tpatch analyze <slug>`
- **Path B**: Write `analysis.md` yourself (summary, compatibility notes, risks). Then `tpatch analyze <slug> --manual` to advance state to `analyzed`.
- **Checklist**:
  - [ ] States clearly whether the feature is already present upstream.
  - [ ] Flags obvious compatibility blockers (language version, framework, license).
  - [ ] One-paragraph summary usable by the reviewer.

### Phase: define

- **Purpose**: Acceptance criteria and an implementation plan.
- **Artifact**: `.tpatch/features/<slug>/spec.md`
- **Path A**: `tpatch define <slug>`
- **Path B**: Write `spec.md` yourself (problem statement, acceptance criteria as a numbered list, out-of-scope notes, phased plan). Then `tpatch define <slug> --manual`.
- **Checklist**:
  - [ ] At least one acceptance criterion is a command that can be run.
  - [ ] Out-of-scope is explicit to prevent scope creep.
  - [ ] Plan references files/modules, not invented paths.

### Phase: explore

- **Purpose**: Ground the implementation in real files and symbols.
- **Artifact**: `.tpatch/features/<slug>/exploration.md`
- **Path A**: `tpatch explore <slug>`
- **Path B**: Read the codebase with your tools. Write `exploration.md` yourself: relevant files (real paths, not hallucinated), key symbols, insertion points, test locations. Then `tpatch explore <slug> --manual`.
- **Checklist**:
  - [ ] Every file path referenced exists in the working tree.
  - [ ] Identifies the smallest changeset that satisfies the spec.
  - [ ] Cites tests that must pass (or must be added).

### Phase: implement

- **Purpose**: Produce a deterministic apply recipe.
- **Artifact**: `.tpatch/features/<slug>/artifacts/apply-recipe.json`
- **Path A**: `tpatch implement <slug>`
- **Path B**: Author the recipe yourself against the schema below. Then `tpatch implement <slug> --manual` (the flag validates the JSON before advancing state; malformed JSON is refused).
- **Checklist**:
  - [ ] Every `write-file.path` and `replace-in-file.path` exists in the plan OR is created by a prior op.
  - [ ] `replace-in-file.search` is unique enough to match exactly once.
  - [ ] No `path` escapes the repo root (`../`, absolute path, symlink target outside repo).

### Phase: reconcile

- **Purpose**: Re-evaluate feature against new upstream.
- **Artifact**: `.tpatch/features/<slug>/reconciliation/<commit-range>.md`
- **Path A**: `tpatch reconcile [slug...] --upstream-ref <ref>`
- **Path B**: See the 3WayConflicts playbook below — when the CLI returns `3WayConflicts` or `Blocked`, you resolve by hand. (`reconcile --manual` is reserved; the agent-driven reconcile path uses `apply` + `record` against the new upstream.)
- **Checklist**:
  - [ ] Working tree is clean before running reconcile.
  - [ ] Upstream commit the reconcile ran against is recorded in `upstream.lock`.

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

Under `.tpatch/features/<slug>/artifacts/`, `recipe-coverage.json` (C) binds the
exact readable patch/recipe bytes, reference and effects. `recipe-capture-event.json`
(E) is independently constructed from the immutable observation and final bound
inputs, including a raw-byte hash of C. Governed events publish E atomically,
then C atomically last. This is single-file atomicity, not a transaction:
an interrupted same-byte event can leave the previous coherent pair; differing
mixed pairs are detectable. Rerun a real producer, never fabricate reader backfill.
Independent unkeyed consistency is not authenticated authorship or historical
proof; coordinated consistent edits or rollback of the whole local set are not detected.
Readers independently reconstruct content and trees; neither persisted file
is proof by itself.

| Producer | Identity | Commands / governed event |
|---|---|---|
| P1 | `record` | `tpatch record <slug>` (including `--auto`, `--from`/`--to`, `--staged`, `--unstaged`); `tpatch land <slug>` embeds P1, not a new producer. |
| P2 | `feature-patch-amend` | `tpatch feature patch refresh <slug>` / `tpatch feature patch fixup <slug> --reason "..."`; a non-empty same-patch checkpoint publishes only E + C, without patch/recipe/provenance/generation/marker/state writes. Empty capture is not an event. |
| P3 | `reconcile-accept` | Resolver `tpatch reconcile --accept <slug>` (also auto-accept via `--resolve --apply`) refreshes the patch, preserves the recipe and republishes the pair. Operation `tpatch reconcile --accept-candidate <slug>` regenerates the complete residual recipe and publishes E then C under journaled acceptance. |
| P4 | `cycle` | `tpatch cycle <slug>` patch-capture step; its earlier implement step is P6. A skipped/declined/empty patch step owes no P4 event. |
| P5 | `apply-done` | `tpatch apply <slug> --mode done` and auto apply's done step publish on a patch write; state-selected canonical-patch reapply is separate and is not a P5 write event. |
| P6 | `implement` | `tpatch implement <slug>` provider/heuristic recipe writes and successful `tpatch implement <slug> --manual` checkpoints; `no-capture`, including raw undecodable provider output as incomplete. |
| P7 | `artifact-edit` | `tpatch edit <slug> artifacts/apply-recipe.json` / `tpatch edit <slug> artifacts/post-apply.patch`; only changed bytes at the resolved canonical path count, even if the editor then errors. A root decoy, other artifact or unchanged edit is not an event. |

**Editor failures:** `tpatch edit` returns a non-zero exit when the editor
process fails, even if coverage publication succeeds. It still inspects
bound-artifact changes and attempts coverage publication for changed canonical
recipe/patch bytes before returning the editor error. A non-zero exit does not
imply that saved edits were rolled back. An editor-only failure normally returns
tpatch exit 1, not the editor's exact exit code.

Every governed event finalizes the pair, including incomplete and same-byte
events. Publication failure is nonzero and suppresses success-shaped completion.
External filesystem edits are not producer events; bound-byte drift is detected on read.

**D16 origin/regeneration:** freshly derive the entire canonical recipe and
compare all raw bytes, not file sets, parsed operations, formatting-equivalent
JSON, labels or old provenance. Exact equality permits convergent provenance
repair without rewriting matching recipe bytes. Otherwise preserve manual/provider
recipe and provenance bytes; record/P2 can mark `recipe-stale.json`.
P1/P2 create a missing recipe only from a complete derivation.
`record --no-recipe-autogen` suppresses automatic creation, not explicit regeneration.
Explicit `tpatch record <slug> --regenerate-recipe` replaces an existing recipe
only with a complete derivation; unsupported effects withhold a partial recipe
or preserve the existing one, even with regeneration requested.
P2's `producer-patch-rewrite` and `recipe-not-regenerated` reasons occur together
only when a rewritten patch is no longer exactly covered, simulated and
reclassified by the preserved recipe. Formatting-only D16 mismatch does not
raise that pair; the stale marker still makes coverage incomplete (ADR-040).

**Complete coverage (ADR-039):** only `write-file` with present, non-null
`preimage_hash` is admissible; explicit `""` gates creation. `append-file`,
`replace-in-file` (even exact replacement) and ungated writes cannot satisfy
v1 completeness (`operation-not-reclassifiable` for assigned effects).
The worked mixed-operation recipe below remains executable under its existing
gates; it is not a complete-coverage example. All ten predicates are required:

1. Present canonical patch, fully strict-parsed, with at least one effect.
2. Durable `reference.kind: commit`.
3. Readable, decodable recipe owned by the coverage feature.
4. Every normalized patch effect appears exactly once, with no extra effects.
5. Every operation is assigned to an effect, with no surplus operations.
6. Repository-safe effect/operation paths; no two operations claim the same path.
7. Every effect is `represented`; all effect and record reason arrays are empty.
8. Required sides are observed, with exact modes/hashes on present sides (including observed absence where required).
9. Full immutable-preimage simulation reproduces exact postimage bytes, existence and supported modes, without unmodeled changes.
10. Reclassification of the simulated result is already-present for every operation and writes no byte.

`cross_base_status` is `unsupported` for incomplete coverage,
`consumer-derivation-required` for complete existing-file writes, or
`reference-tree-only` for complete exclusively empty-gated creations.
GH #13 independently derives candidates under the opt-in below; no replay
anchors are persisted. Broader operation coverage remains GH #24 work.

**Read outcomes:** verify's `recipe_generation_coverage` checks malformed C,
then owner/raw-byte/reference/E binding failures (block/exit 2), then valid
incomplete coverage, a current stale marker, and genuinely absent C
(warn/exit0), otherwise passes. Missing/invalid E beside C uses
`recipe-coverage-capture-evidence-invalid`. Legacy no-C features, including an
old `recipe-stale.json` or orphan E, remain warn/verify-green absent other
failures. Other verify and execution gates remain independent.
Recipe execution (also auto apply's pre-prepare preflight) refuses binding
failures first. Valid incomplete coverage with no readable/decodable recipe
refuses before mutation with `recipe-generation-incomplete` (exit 2);
it never synthesizes a partial recipe or silently applies the canonical patch.
An existing decodable recipe under incomplete coverage retains execution
with a non-authority warning and all other gates. Legacy missing/invalid
recipe errors retain their existing behavior.

**Ordered no-write behavior (ADR-042):** initial preimage authorization and
exact-postimage equality are separate. Equality grants only a no-write
exemption, proved at each operation's ordered position and rechecked before
skipping; it never grants a fallback write. Invalidated postimage-only witnesses
refuse before any operation; originally authorized writes retain ordinary
execution. Successful skips count in both `Applied` and `Skipped`, with
`[write-file] <path>: already present (exact postimage), no write`.
Dry-run uses ordered previews without writes. Missing/unreadable targets,
malformed gates, path containment, `created_by`, later-touch warnings and
supersession severity remain independent; explicit superseded drift may still
warn/write under the existing audit-not-safety policy. The 8 MiB projection
bound is not a limit on streaming exact equality or large-file no-ops.

**Remediation:** `tpatch doctor --check D10` is read-only, warning-only and
`Fixable:false`, even with `--fix`. A regeneration recommendation requires dry
feasibility of the actual named record command, complete derivation and pair
publication; otherwise `recipe-generation-no-truthful-regeneration` requires
manual review. For a withheld recipe, review the canonical patch and run
`git apply --check` before any deliberate `git apply`, or author a full recipe
and checkpoint with `tpatch implement <slug> --manual` (moves to `implementing`,
including from `applied`). Already-applied effects need no reapplication.
The state-selected canonical-patch `tpatch apply <slug>` path stays separate;
coverage does not select that path.

## apply-recipe.json schema

The `implement` phase produces a deterministic recipe that the `apply` phase consumes. When authoring manually, follow this schema exactly.

```json
{
  "feature": "<slug>",
  "operations": [
    { "type": "ensure-directory", "path": "src/feature/" },
    { "type": "write-file",
      "path": "src/feature/new.ts",
      "preimage_hash": "",
      "content": "export function greet(name: string) {\n  return `hello ${name}`;\n}\n"
    },
    { "type": "replace-in-file",
      "path": "src/index.ts",
      "search": "export * from \"./legacy\";\n",
      "replace": "export * from \"./legacy\";\nexport * from \"./feature/new\";\n"
    },
    { "type": "append-file",
      "path": "src/changelog.md",
      "content": "\n- added feature/new\n"
    }
  ]
}
```

### Operations

- **`ensure-directory`** `{ path }` — create the directory if missing. No-op if present.
- **`write-file`** `{ path, content, preimage_hash }` — write the full file. `preimage_hash` is `sha256:<64 lowercase hex>` over expected initial bytes, `""` for creation, or omitted for legacy warning/ordinary-write behavior. An ordered, exact-postimage proof can avoid writing without granting new write permission; other preimage/path/dependency gates and supersession severity remain independent, as described above.
- **`replace-in-file`** `{ path, search, replace }` — replace the first occurrence of `search` with `replace`. Errors if `search` is not found.
- **`append-file`** `{ path, content }` — append to an existing file. Errors if the file does not exist.

### Semantics

- `replace-in-file.search` is a **literal string match, not a regex**. Escape nothing; paste the exact text you want to replace including surrounding lines for uniqueness.
- `replace-in-file` replaces exactly one occurrence per operation. To replace multiple copies, emit multiple `replace-in-file` ops — each will target the next occurrence since prior ops rewrote the file.
- Include several surrounding lines in `search` when the same string appears more than once in the file, so the match is unique.
- All `path` values are repo-relative. tpatch enforces path safety via `EnsureSafeRepoPath`; any `../`, absolute path, or symlink target outside the repo aborts `apply --mode execute`.
- Operations are executed in the order they appear. Later ops may depend on earlier ops (e.g. `ensure-directory` before `write-file`).
- There is no `delete-file` or `rename-file` op in the current schema. To delete a file, use Path B: `apply --mode started`, `git rm <path>`, `apply --mode done`, `record`. Richer ops are tracked in `feat-recipe-schema-expansion`.

### Optional fields

- **`created_by`** — optional string on any operation. Value is the parent feature slug whose patch originally created this file. From v0.6.0 this is a **live apply-time gate**: `tpatch apply --mode execute` rejects an op whose `created_by` parent is missing from the recipe's `depends_on` (hard-parent miss is fatal in execute, warning in `--dry-run`). Omit when the feature has no DAG provenance to declare.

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

### Flags

- `--resolve` — enable phase 3.5 (off by default; no heuristic fallback — ADR-010 D9).
- `--apply` — auto-accept when every file is `resolved`. Requires `--resolve`.
- `--max-conflicts N` — abort before calling the provider if conflicts > N (default 10).
- `--model <name>` — override the resolver model for this run.
- `--accept <slug>` / `--reject <slug>` / `--shadow-diff <slug>` — terminal operations on a pending shadow session. Mutually exclusive; take `<slug>` as the flag value, not a positional arg.

### Verdicts beyond v0.4.x

| verdict | meaning |
|---|---|
| `shadow-awaiting` | All conflicted files resolved; shadow ready for `--accept`. Feature state: `reconciling-shadow`. |
| `blocked-requires-human` | At least one file failed validation (still has `<<<<<<<` markers, corrupted output, or no provider configured). |
| `blocked-too-many-conflicts` | Conflict count exceeded `--max-conflicts`; the provider was never called. |

### resolution-session.json

Each resolver run writes `.tpatch/features/<slug>/artifacts/resolution-session.json` (renamed from `reconcile-session.json` in v0.5.3 — that path is now the high-level reconcile summary). Shape:

```json
{
  "slug": "<slug>",
  "timestamp": "2026-04-22T12:00:00Z",
  "upstream_commit": "<sha>",
  "shadow_path": ".tpatch/shadow/<slug>-<ts>/",
  "files": [
    { "path": "src/a.ts", "status": "resolved", "model": "gpt-4o-mini", "validation": "ok" },
    { "path": "src/b.ts", "status": "failed",   "model": "gpt-4o-mini", "validation": "markers" }
  ],
  "verdict": "shadow-awaiting"
}
```

Agents acting as the provider (Path B) can read this file, edit the shadow files directly, then run `tpatch reconcile --accept <slug>` to commit the resolution.

### Accept flow (what `--accept` actually does)

1. Apply non-conflicting hunks of `post-apply.patch` to the real tree via 3-way merge (excluding the resolved files).
2. Copy the resolved files from the shadow worktree over the real tree.
3. Regenerate `artifacts/post-apply.patch` as `git diff <upstreamCommit> -- <touched files>`.
4. Snapshot the resolution delta as `patches/NNN-reconcile.patch` (audit trail).
5. Mark state `applied`; prune the shadow worktree.

`apply-recipe.json` is preserved, not auto-regenerated. P3 republishes E + C against the refreshed patch. Review the recipe and the coverage diagnostics; use the feasible regeneration/manual recovery described above rather than assuming plain `record` replaces a preserved recipe.

## If reconcile returns 3WayConflicts

When `tpatch reconcile` cannot forward-apply cleanly, it returns verdict `3WayConflicts` and stashes the pre-reconcile tree. In v0.5.0 the fastest path is `tpatch reconcile --resolve` (see Phase 3.5 above). The manual playbook below remains the fallback when you prefer to resolve by hand or when phase 3.5 returns `blocked-requires-human`.

1. **Never pop the stash.** The stash holds your pre-reconcile tree. Popping it destroys upstream's state.
2. Restore only the tpatch metadata so you can see the feature's intent:
   ```
   git checkout stash@{0}^3 -- .tpatch/
   ```
   This pulls `.tpatch/` from the third parent of the reconcile stash (the index that contains your feature artifacts) without touching any other file.
3. Read intent and diff:
   - `.tpatch/features/<slug>/spec.md` — what the feature must achieve.
   - `.tpatch/features/<slug>/artifacts/post-apply.patch` — the current canonical diff.
4. Read the new upstream version of each conflicted file.
5. Hand-author a resolution that preserves **both** intents: the feature's intent from `spec.md` AND the upstream change.
6. Forward-apply: edit the files directly in the working tree; tpatch does not need to drive this.
7. Once the tree is clean and the feature works, run:
   ```
   tpatch apply <slug>                          # auto runs prepare→execute→done; or use --mode started / --mode done if you authored ad-hoc
   tpatch record <slug>
   ```
8. The `post-apply.patch` is rewritten; the recipe is regenerated on the next `implement`.

## Patch vs recipe — mental model

Two files describe your feature. They play different roles:

- `artifacts/post-apply.patch` — a git diff. This is the **authoritative description of what changed**. The patch captures intent.
- `artifacts/apply-recipe.json` — a deterministic script that produces the patch *against a specific upstream snapshot*.

When they disagree — e.g. the recipe's `replace-in-file` can no longer find its anchor because upstream edited the line — **trust the patch**. The recipe is one way to apply the change; the patch is what you want applied. During reconcile and manual conflict resolution, read the patch to understand intent; then use the coverage diagnostics and feasible regeneration/manual recovery above.

## CLI Commands

| Command | Purpose |
|---------|---------|
| `tpatch init` | Initialize `.tpatch/` workspace and install skill formats |
| `tpatch add <description>` | Create a tracked feature request |
| `tpatch status` | Show feature status dashboard |
| `tpatch analyze <slug>` | Run analysis phase on a feature (add `--manual` for Path B) |
| `tpatch define <slug>` | Generate acceptance criteria and plan (add `--manual` for Path B) |
| `tpatch explore <slug>` | Read codebase, find minimal changeset (add `--manual` for Path B) |
| `tpatch implement <slug>` | Generate deterministic apply recipe (add `--manual` for Path B) |
| `tpatch apply <slug>` | Execute apply recipe or record an interactive session |
| `tpatch record <slug>` | Capture patches (tracked + untracked files) |
| `tpatch land <slug>` | Project a feature into Git history (one commit + Tpatch-Feature trailer block) |
| `tpatch reconcile [slug...]` | Reconcile features against upstream |
| `tpatch provider check` | Validate LLM provider endpoint |
| `tpatch config show\|set` | Manage configuration |
| `tpatch cycle <slug>` | Run analyze→define→explore→implement→apply→record in sequence. Add `--interactive` to pause between phases |
| `tpatch test <slug>` | Run the configured `test_command` and record the pass/fail outcome |
| `tpatch verify <slug>` | Run integrity/freshness checks, including `recipe_generation_coverage`, against the feature and dependencies |
| `tpatch doctor [--dry-run] [--fix] [--json] [--check <id>] [--release-metadata <file>]` | Diagnose metadata drift, including D6 release snapshots and read-only D10 recipe coverage |
| `tpatch next <slug>` | Emit the next logical action. `--format harness-json` for structured JSON |
| `tpatch session start <slug>` | Start an active session for a feature (writes to `.tpatch/local/capture/<slug>/<cs_id>/`) |
| `tpatch session stop <slug>` | Close an active session (no committed writes) |
| `tpatch session list [<slug>]` | List local sessions (add `--json` for deterministic output) |
| `tpatch session summarize <slug>` | Preview/write a redacted committed summary (`--write` publishes and transitions source session to `promoted` per PRD §5 D9 rule 3) |
| `tpatch session purge [<slug>]` | Delete local session buffers (dry-run by default; `--yes` to confirm) |

## .tpatch/ Structure

```
.tpatch/
├── config.yaml          # Provider settings (secret-by-reference)
├── FEATURES.md          # Master feature index
├── upstream.lock        # Upstream commit tracking
├── steering/            # Local + upstream patching guidance
└── features/<slug>/     # Per-feature artifacts
    ├── status.json      # Machine-readable state
    ├── request.md       # Natural-language request
    ├── analysis.md      # Compatibility and impact analysis
    ├── spec.md          # Acceptance criteria + plan
    ├── exploration.md   # Codebase exploration log
    ├── record.md        # Implementation summary
    ├── reconciliation/  # Per-version reconciliation logs
    ├── patches/         # Append-only audit trail (NNN-<label>.patch)
    └── artifacts/
        ├── post-apply.patch     # Canonical diff (intent)
        └── apply-recipe.json    # Deterministic script (snapshot-specific)
```

## Feature States

```
requested → analyzed → defined → implementing → applied → active
                                                     ↓
                                               reconciling → active / upstream_merged / blocked
                                                     ↓ (with --resolve)
                                               reconciling-shadow → (accept) applied / (reject) active / blocked-requires-human
```

## Local session buffers (v0.12.0)

`tpatch session` manages **feature-scoped local capture buffers** for
work-in-progress context. These buffers live in `.tpatch/local/capture/<slug>/<cs_id>/`
(PRD-active-feature-session §4 D5, ADR-027 D1). The `.tpatch/local/` path is
LOCAL private state — not a committed artifact — and `tpatch init` appends
`.tpatch/local/` to `.gitignore` so buffers never accidentally land in a commit.

Six-mandate refusal contract (PRD §4 D6):

1. `tpatch init` installs the `.tpatch/local/` `.gitignore` rule.
2. If `.gitignore` cannot be edited, init refuses and prints the exact rule.
3. `tpatch session start` verifies the concrete path is effectively ignored before the first write.
4. Refuse when Git is unavailable OR the path is not ignored.
5. Verification uses `git check-ignore` (effective), NOT textual `.gitignore` matching.
6. Pre-PRD workspaces: writers prompt/refuse until (1)-(5) hold; fallback path is `.git/tpatch/capture/`.

Promotion of a redacted summary to the committed lane at
`.tpatch/features/<slug>/artifacts/context/<ctx_id>.json` is EXPLICIT and
OPT-IN (`tpatch session summarize --write`, or
`tpatch record <slug> --with-session`). Raw session bodies NEVER cross the
local→committed boundary — only redacted summaries do (PRD §5 D11).
Sessions are FEATURE-scoped: a session for feature A cannot observe feature
B's buffer (PRD §7 D18).

## Safety

- Path traversal protection on all file writes (`EnsureSafeRepoPath`)
- Secret-by-reference: config stores env var name, not the token
- Patches exclude `.tpatch/`, skill directories, and framework files
- Deterministic apply recipes can be reviewed before execution
- `reconcile` refuses dirty trees, conflict markers, and `*.orig|*.rej` leftovers

## Editable Sections

<!-- Add project-specific instructions below -->

### Project-Specific Notes

*(Add notes about the upstream project's build system, test commands, and patching quirks here)*

### Custom Acceptance Criteria

*(Add standard acceptance criteria that should apply to all features in this fork)*

### Optional intent preparation and recovery

`tpatch prepare` is optional and stays outside lifecycle phase ordering and preflight.

Default `tpatch prepare <slug>` preserves existing intent artifact bytes and creates only a dependency-coherent missing suffix. It prefers the configured provider and falls back to disclosed heuristic output when the provider is absent or fails.

`tpatch prepare <slug> --manual` adopts a complete hand-authored three-document bundle without calling a provider or changing artifact bytes. `tpatch prepare <slug> --regenerate` replaces the complete bundle and archives eligible prior bytes. `--regenerate` requires a configured successful provider unless explicit `--allow-heuristic` is passed.

`tpatch prepare <slug> --dry-run` computes a plan without provider calls, Git processes, locking, or writes. `tpatch prepare <slug> --abandon-transaction` previews moving interrupted local transaction evidence aside; add `--yes` to act. It does not undo or repair canonical files.

`tpatch prepare <slug> --check` is read-only and optionally reports the structural state of the three intent Markdown artifacts plus the optional `artifacts/analysis.json` sidecar. It never advances state.

`tpatch prepare <slug> --check` exits 2 when the intent bundle is incomplete. That is a report result, not a workflow or system failure: the command wrote nothing, changed nothing, and the per-artifact rows say exactly what is missing. Author the missing files and re-run, or continue without it — this check is optional.

Use `tpatch feature intent-archive list <slug>` to inspect retained prior bytes and repair state. Bound retention with `tpatch feature intent-archive purge <slug> --blob <hash> --yes`, `--generation <id> --yes`, `--orphans --yes`, or `--all --yes`; omit `--yes` for a preview.

The intent archive is byte-recovery while retained; it is not authorship or provenance, and it is not a general history or undo facility. It does not certify semantic quality or make current artifacts canonical. Deleting a committed blob from the current tree does not rewrite Git history.
