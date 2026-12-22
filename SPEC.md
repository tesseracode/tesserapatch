# Tessera Patch — Unified Implementation

## SPEC.md

### 1. Purpose

Tessera Patch is a local-first CLI and agent skill framework for customizing upstream open-source projects with natural-language-driven changes while preserving enough structure to reapply, review, and reconcile those changes when upstream evolves.

This is the **unified implementation**, consolidating the best ideas from three independent prototypes (cc/, experimental/, gpt/).

### 2. Architecture

**Language**: Go 1.22+  
**Distribution**: Single binary `tpatch` with embedded assets via `go embed`  
**Dependencies**: Zero external (stdlib only)  
**Agent integration**: Claude skill, VS Code Copilot skill, Copilot prompt companion, Cursor rules, Windsurf rules, generic markdown workflow  
**Provider interface**: OpenAI-compatible HTTP adapter, with heuristic offline fallback

### 3. Core Workflow — The 7-Phase Lifecycle

```
analyse → define → explore → implement → test → record → reconcile
```

Every tracked feature moves through this state machine:

```
requested → analyzed → defined → implementing → applied → active
                                                              ↓
                                                        reconciling → active (new version)
                                                              ↓        or upstream_merged
                                                           blocked      or blocked

applied | active | reconciling | reconciling-shadow
                         ↓ tpatch feature unapply
                     unapplied
                         ↓ tpatch apply
                       applied
```

#### Feature States

| State | Meaning |
|-------|---------|
| `requested` | User submitted feature request |
| `analyzed` | Analysis complete, compatibility assessed |
| `defined` | Acceptance criteria and plan ready |
| `implementing` | Changes being applied |
| `applied` | Changes applied, verification pending or passed |
| `active` | Feature live in fork, being maintained |
| `reconciling` | Upstream updated; re-evaluating patches |
| `blocked` | Failed; needs manual intervention |
| `upstream_merged` | Feature adopted upstream; local patch retired |
| `rejected` | Terminal, pre-implementation decision: this feature should never be implemented. Reachable only from `requested`/`analyzed`/`defined` via `tpatch reject`; left only via `tpatch reopen`. |
| `unapplied` | Tracked post-implementation feature whose canonical patch and audit history remain intact, but whose patch is absent from the current working tree. Reapply with `tpatch apply <slug>`. |

Rejection is deliberately disjoint from the neighbouring terminal
concepts: `upstream_merged` asserts an implementation exists upstream,
`blocked` is temporary (work resumes once the blocker clears), and
`remove` deletes the feature directory outright. `rejected` preserves the
complete feature directory and an append-only audit history.

`tpatch reject` is refused (exit 3) from `implementing`, `applied`,
`active`, `reconciling`, `reconciling-shadow`, `blocked`,
`upstream_merged`, and `unapplied`. Post-implementation retirement is out
of scope; see `docs/adrs/ADR-031-rejected-feature-state-data-model.md` D6.

### 4. CLI Commands

#### Phase 1 (MVP)

| Command | Purpose |
|---------|---------|
| `tpatch init [--path]` | Create `.tpatch/` workspace + install all skill formats |
| `tpatch add <description> [--path]` | Create a feature request with stable slug |
| `tpatch status [--feature] [--json] [--verbose] [--path]` | Feature status dashboard |
| `tpatch analyze <slug> [--path] [--timeout]` | Run analysis phase |
| `tpatch define <slug> [--path]` | Generate acceptance criteria + implementation plan |
| `tpatch explore <slug> [--path]` | Read codebase, find minimal changeset |
| `tpatch implement <slug> [--path]` | Generate deterministic apply recipe |
| `tpatch recipe assess <slug> --manual [--json] [--path]` | Read-only assessment of a manual recipe acceptance at HEAD; writes nothing (GH #19) |
| `tpatch recipe adopt <slug> [--json] [--path]` | Read-only assessment of historical recipe adoption at the recorded apply base; writes nothing (GH #19) |
| `tpatch recipe recover <slug> [--inspect] [--path]` | Read-only inspection of a feature's recipe and correction transaction lanes; changes nothing (GH #19, #29) |
| `tpatch feature patch correct-bindings <slug> [--json] [--accept <plan-id>\|--discard-prepared <original-plan-id>] [--path]` | Preview a same-byte correction by default; explicitly publish, resume, clean up or discard owned prepared work (GH #29) |
| `tpatch feature patch assess-effects --json [--path ROOT]` | Assess external evidence against a fixed commit, read-only |
| `tpatch feature patch compare-decision --json --pin COMMIT --decision-sha256 HEX --decision-length BYTES [--path ROOT]` | Compare a separately selected prospective binding decision, read-only |
| `tpatch apply <slug> [--mode auto\|prepare\|started\|execute\|done] [--dry-run] [--path]` | Execute recipe or record session |
| `tpatch prepare <slug> [mode and report flags] [--path]` | Complete, adopt, regenerate, inspect, or abandon an intent-bundle transaction; unrelated to `apply --mode prepare` |
| `tpatch feature intent-archive list <slug> [--json] [--quiet] [--path]` | Inspect retained prior intent bytes and archive repair state |
| `tpatch feature intent-archive purge <slug> <selector> [--yes] [--json] [--quiet] [--path]` | Preview or perform bounded archive retention cleanup |
| `tpatch record <slug> [--path]` | Capture patches (tracked + untracked files) |
| `tpatch reconcile [--upstream-ref] [slug...] [--path]` | Reconcile features against upstream |
| `tpatch reconcile --candidate-diff <slug> [--format human\|json] [--path]` | Review a pending operation candidate without accepting it |
| `tpatch reconcile --accept-candidate <slug> [--format human\|json] [--path]` | Explicitly validate and accept an operation candidate |
| `tpatch reconcile --reject-candidate <slug> [--format human\|json] [--path]` | Reject the candidate identity and prune its worktree |
| `tpatch reconcile --clear-candidate-rejections <slug> [--format human\|json] [--path]` | Clear this feature's rejected candidate IDs |
| `tpatch reconcile --resume-candidate-recovery <slug> [--format human\|json] [--path]` | Explicitly recover an interrupted candidate acceptance |
| `tpatch reconcile audit-retirement <slug> [--json] [--path]` | Read-only audit of retired feature dependency metadata |
| `tpatch reconcile confirm-upstreamed <slug> [--json\|--format json] [--path]` | Confirm an upstreamed reconcile outcome and auto-run retirement cleanup audit |
| `tpatch provider check [--path]` | Validate provider endpoint |
| `tpatch config show\|set [--path]` | Manage configuration |

#### Prepare intent bundle (GH #16 and GH #23)

`prepare` is optional methodology, not a lifecycle phase or precondition. It has
five modes:

```text
tpatch prepare <slug> --check       [--json] [--quiet] [--path <dir>]
tpatch prepare <slug>               [--json] [--quiet] [--path <dir>] [--timeout <d>] [--timeout-phase <d>] [--no-retry] [--dry-run] [--allow-heuristic]
tpatch prepare <slug> --manual      [--json] [--quiet] [--path <dir>] [--dry-run]
tpatch prepare <slug> --regenerate  [--json] [--quiet] [--path <dir>] [--timeout <d>] [--timeout-phase <d>] [--no-retry] [--dry-run] [--allow-heuristic]
tpatch prepare <slug> --abandon-transaction [--json] [--quiet] [--path <dir>] [--yes]
```

- **generate** (no mode flag) creates only a dependency-coherent missing suffix
  of `analysis.md → spec.md → exploration.md`; existing artifact bytes and a
  present analysis sidecar are preserved. A configured provider is preferred,
  with disclosed heuristic fallback when it is absent or fails.
- **manual** adopts a complete hand-authored three-document bundle. It calls no
  provider and writes no artifact bytes; its structural gate is intentionally
  stricter than the presence-only per-phase `--manual` gates.
- **regenerate** replaces the complete bundle and archives safely readable prior
  bytes. It requires a configured successful provider unless
  `--allow-heuristic` is explicitly passed.
- **abandon** previews or, with `--yes`, moves interrupted local transaction
  evidence aside. It changes no canonical feature file and performs no repair.
- **check** is the unchanged read-only inspector. It reports structural presence
  for the three Markdown artifacts plus optional `artifacts/analysis.json`,
  never advances state, writes nothing, and keeps `provenance: unknown`.

Exactly twelve local flags are registered: `--check`, `--manual`,
`--regenerate`, `--abandon-transaction`, `--allow-heuristic`, `--dry-run`,
`--yes`, `--json`, `--quiet`, `--timeout`, `--timeout-phase`, and `--no-retry`;
`--path` is inherited. The four mode flags are mutually exclusive by flag
presence, so even `--check --abandon-transaction=false` is a parse error.
Explicit `--abandon-transaction=false` alone selects generate. Timeout,
timeout-phase, and no-retry are legal only for generate/regenerate;
allow-heuristic is legal only there (and is a disclosed no-op in generate);
dry-run is legal only for generate/manual/regenerate. `--yes` is valid only
with a true abandon request; every other prepare use exits 1 with
`prepare: --yes is only valid with --abandon-transaction`.

`--dry-run` performs bounded inspection and plan checks only. It makes no
provider call, runs no Git process, takes no workspace authority, and writes
nothing. Its report says `execution_preflight: "not_evaluated"` because the
real mutation can still refuse on platform, filesystem, Git, lock, generation,
redaction, recovery, or publication grounds.

Mutating prepare is supported only on Linux and macOS, on a non-denied local
workspace-root filesystem after a real root-directory flock succeeds. The
authority is per workspace, not per feature, and is host-local; it provides no
cross-machine exclusion. Rooted writes prevent escape from the held workspace,
but do not promise that every in-root alias or final syscall race is detectable.
`--check` retains its separate read-only platform contract. Reports contain
repo-relative identifiers and recovery commands, not absolute paths, provider
transcripts, artifact content, secret values, timestamps, durations, hostnames,
PIDs, or symlink targets. Human mode sends progress to stderr; `--json` emits
one JSON document; `--quiet` emits only the summary form.

The publication set is the planned canonical intent artifacts, archive index,
and `status.json`, with status last. Readers can observe an in-progress prefix;
the command claims final verification and bounded crash recovery, not
instantaneous multi-file visibility. Root `FEATURES.md` is a derived,
best-effort refresh outside the publication set and can temporarily lag
`status.json`. Journal recovery is terminal: the command reports `recovered`
and the sanitized rerun instead of continuing. Divergent journal/publication
evidence exits 6 and names abandon or a repo-relative manual route; archive
purge divergence names its separate archive repair. Confirmed purge also treats
pending-purge recovery as terminal: it finalizes the pending state, reports
`recovered`, and stops without processing the requested selector. The operator
then reruns the reported selector command.

| Code | Meaning |
|------|---------|
| `0` | Success: published, adopted, no-op, admissible dry-run/preview, terminal recovery, purge completion, or check-ready. |
| `1` | Parse/usage error or unexpected internal failure; parse failures emit no report and write nothing. |
| `2` | Bundle not ready or coherent, or staged structural validation failed; no mutation. |
| `3` | Cannot act because of input, state, policy, platform/authority, archive integrity, contention, or pending recovery; no mutation. |
| `4` | Retired and unpopulated. `prepare` never exits 4. |
| `5` | Publication aborted and rolled back, or an archive purge partially advanced with deterministic retry evidence. |
| `6` | Manual intervention required; evidence is preserved and the applicable terminal recovery route is reported. |

The optional check keeps its accepted byte contract: exit 0 is ready, exit 2 is
not ready, and exit 3 is indeterminate. Exit 2 is a report result, not a
workflow or system failure.

Archive retention is managed separately:

```text
tpatch feature intent-archive list  <slug> [--json] [--quiet] [--path <dir>]
tpatch feature intent-archive purge <slug> (--blob <hash>... | --generation <id>... | --orphans | --all) [--yes] [--json] [--quiet] [--path <dir>]
```

`list` is read-only. `purge` requires exactly one selector, previews without
`--yes`, and only the confirmed form takes the workspace authority. Neither
verb runs Git. A missing or repeated scope family, and a `--blob` or
`--generation` value that is not a full lowercase SHA-256, are usage errors:
each exits 1 before any archive is read, prints no report, carries no refusal
code and never echoes the rejected value. A well-formed `--blob` hash the
archive indexes no reference to, or a well-formed `--generation` id it records
no generation for, is refused as `archive-selector-invalid` at exit 3, never as
archive corruption; that refusal names which selector matched nothing and
routes to `intent-archive list` from the workspace root, while
`archive-index-*` codes stay reserved for the archive's own strict decode and
storage observation. Neither path writes anything. Retained blobs provide exact
byte recovery only while present; the archive is not canonical lifecycle truth,
semantic certification, authorship/provenance, or a
general history/undo facility. Purging publishes tombstones and can remove
working-tree bytes, but deleting committed blobs does
not rewrite Git history.

#### Feature rejection (v0.13.0, GH #6)

| Command | Purpose |
|---------|---------|
| `tpatch status [--include-rejected] ...` | Rejected features are excluded from the default listing; `--include-rejected` opts them back in. The `--feature <slug>` detail view always renders the full rejection record. |
| `tpatch reject <slug> --reason <code> --note <string> --evidence <path>... [--actor <string>] [--related <ref>] [--json]` | Mark a feature permanently rejected (terminal, pre-implementation). `--reason` is a closed enum: `not-a-bug`, `premise-disproved`, `obsolete`, `out-of-scope`, `unsafe`, `duplicate`, `superseded`. `--note` is required and non-empty; at least one `--evidence` path is required and is content-hashed (SHA-256, lowercase hex) at write time. |
| `tpatch reopen <slug> --note <string> [--evidence <path>...] [--actor <string>] [--json]` | Reopen a rejected feature (`rejected → requested`). Append-only: the prior rejection record is never deleted. `--note` is required; `--evidence` is optional. Every historical evidence reference is re-verified against its recorded hash on every reopen; divergence is recorded, never blocking. |

#### Feature unapply (v0.14.0)

| Command | Purpose |
|---------|---------|
| `tpatch feature unapply <slug> [--dry-run] [--allow-soft-dependents] [--actor <string>] [--mode patch]` | Strictly reverse-apply a feature's canonical `artifacts/post-apply.patch` from a clean working tree while preserving the feature directory, canonical patch, patch generations, and audit history. |

Successful unapply writes
`artifacts/unapply/<attempt-id>/{unapply-session.json,reverse.patch}`,
clears the Verify freshness record, and records `state: "unapplied"`.
`unapply-session.json` is a fixed version-1 audit envelope; it is not a
`FeatureStatus` sub-record. V1 is patch mode only.

Hard and `supersedes` dependents refuse unapply. Soft dependents refuse by
default and require `--allow-soft-dependents`. Dependency edge creation
onto an unapplied parent remains legal, but `unapplied` does not satisfy a
hard dependency apply gate. Aggregate reconcile skips unapplied features;
explicit reconcile reports forward-apply viability without changing their
lifecycle state.

The command runs strict reverse-check and temporary-worktree preview before
mutation, snapshots every touched path, and restores source files plus removes
partial audit artifacts if reverse apply, artifact writes, or the atomic
status update fail. `--dry-run` reports every blocker and planned artifact
without mutation.

`tpatch reject <slug>` and `tpatch reconcile --reject <slug>` are
**intentionally unrelated surfaces** and are not to be confused. The
former is a top-level command performing a terminal lifecycle transition
on the *feature*; the latter is a flag on `reconcile` that prunes a
*shadow worktree* (a transient, reversible action on a resource). Their
state preconditions never overlap: `tpatch reject` is refused from every
state in which a shadow worktree can exist. See
`docs/prds/PRD-rejected-feature-state.md` §4.1 and
`docs/adrs/ADR-031-rejected-feature-state-data-model.md` D10.

`tpatch reconcile confirm-upstreamed` refuses (exit 3) on `rejected` and
`unapplied` source features, guarded before any reconcile-revision append.

##### Exit-code envelope

Exit codes are **per-command contracts**, not a single global enum
across all `tpatch` subcommands (`tpatch verify` has its own, unrelated
exit-2 meaning). For `reject`, `reopen`, the dependency-editing commands'
rejected-parent guard, and `reconcile confirm-upstreamed`'s rejected-source
guard, the codes are:

| Code | Meaning | Example triggers |
|------|---------|------------------|
| `0` | Success | The command completed and wrote `status.json`. Includes a reopen that recorded non-blocking evidence divergence. |
| `1` | Unexpected internal error | Filesystem I/O failure, store load failure unrelated to the slug itself. |
| `2` | Validation error (pre-mutation input validation) | Invalid `--reason`, missing/empty `--note`, missing `--evidence`, an evidence path that is absolute, `..`-escaping, missing, non-regular, symlink-escaping or unreadable. |
| `3` | State-transition error (post-validation state-machine refusal) | Rejecting from a non-eligible source state; rejecting a feature with live dependents; rejecting an already-rejected feature; reopening a non-rejected feature; creating a `hard`/`soft`/`supersedes` edge onto a rejected parent; `reconcile confirm-upstreamed` / `apply` / `reconcile` on a rejected feature. |

#### Typed feature resources (v0.15.0)

| Command | Purpose |
|---------|---------|
| `tpatch feature resource add <slug> --kind <kind> --selector <sel> [--adapter <a>] [--capability <c>] [--arg k=v ...] [--trust-current-dolt] [--json]` | Declare one typed resource. Kinds are a closed set: `ignored-file`, `git-metadata`, `adapter-snapshot`. |
| `tpatch feature resource list <slug> [--json]` | List declared resources and each one's current capture state. Never acquires the per-slug lock. |
| `tpatch feature resource remove <slug> <resource-id-or-prefix> [--json]` | Remove one declaration. Never touches `current.json` or any batch file. |
| `tpatch feature resource clear <slug> [--json]` | Remove all declarations; the file is kept with `resources: []`. |
| `tpatch feature resource trust-dolt <slug> <resource-id-or-prefix> --binary-sha256 <64hex> [--json]` | Re-pin an already-declared Dolt resource's trusted binary digest without changing its `resource_id`, `current.json` entry or capture history. |
| `tpatch feature resource capture <slug> [--resource <id>] [--dry-run] [--json]` | The only verb that executes an adapter, reads ignored-file content or writes tracked capture state. |
| `tpatch feature resource diff <slug> [--resource <id>] [--json]` | Recompute each resource's structural result and compare it against the last tracked batch. Read-only; never executes an adapter. |
| `tpatch record <slug> [existing flags] --resources [--json]` | Stage resources in memory, run the existing Git-side capture unchanged, and publish the resource domain only if Git succeeded. |

Resources are **audit sidecars**, never canonical patch or lifecycle
truth. Two tracked artifacts exist per feature:

- `artifacts/resources.json` — the declaration manifest, written only by
  `add`/`remove`/`clear`/`trust-dolt`. Each entry carries
  `resource_id`, `kind`, `selector`, `adapter`, `capability`, a sorted
  `args` array, a mutable `trust` pin, and `added_by_tool_version`.
- `artifacts/resource-captures/` — an unordered, content-addressed set of
  immutable `batches/<batch_id>.json` files plus one atomically-rewritten
  `current.json` pointer, written only by
  `capture`/`record --resources`.

`resource_id` is `res_` plus the first 12 hex characters of SHA-256 over
`feature\0kind\0selector\0adapter\0capability\0canonical_args`; the
trust pin is deliberately excluded, so a Dolt upgrade re-pinned via
`trust-dolt` preserves identity and history. `batch_id` is `rb_` plus the
**full** SHA-256 of the canonical `{feature, results}` body. An
invocation that reproduces already-published content writes zero new
batch bytes and only rewrites the pointer.

No tracked resource artifact ever contains raw file bytes, raw adapter
stdout, or a wall-clock timestamp. Ignored-file content and adapter
output are read into bounded in-process buffers, scanned by
`internal/redact` against six closed content classes, hashed, and
discarded; any match hard-refuses the whole invocation. Every path a
resource touches passes an ancestor-symlink walk plus an `O_NOFOLLOW`
open and an `os.SameFile` descriptor-identity check.

The Dolt adapter is the only external adapter in v1. It never runs
`dolt version`, requires an operator-approved `trust.binary_sha256` pin,
executes a hash-verified private copy under ephemeral scratch rather
than the resolved pathname, and runs with a fresh minimal environment
(`HOME`/`DOLT_ROOT_PATH` only) inside an isolated scratch home.

Every mutating verb runs the `.tpatch/local/` ignore + untracked gate,
then takes a nonblocking per-slug `flock`. Resource capture is supported
on **Linux and macOS only**; every other target refuses
`resource-lock-unsupported` without touching the filesystem.

##### Exit-code envelope

| Code | Meaning | Example named refusals |
|------|---------|------------------------|
| `0` | Success, including `diff` reporting "no capture yet" | — |
| `1` | Internal/host fault or data-integrity condition | `tracked-batch-missing`, `adapter-copy-failed`, `adapter-process-observer-failed`, `adapter-group-signal-failed`, `adapter-reap-timeout`, `adapter-output-read-failed`, `no-resources-declared`, `resource-domain-incomplete` |
| `2` | Validation error | `dolt-argument-refused`, `dolt-trust-flag-required`, `adapter-missing-at-add`, `dolt-contract-unsupported`, `resource-not-dolt-adapter` |
| `3` | State/policy refusal | `not-ignored`, `tracked-and-ignored`, `symlink-component-refused`, `path-outside-repo`, `path-replaced-during-open`, `redaction-refused`, `resource-limit-exceeded`, `adapter-missing`, `adapter-binary-untrusted`, `dolt-trust-required`, `adapter-copy-noexec`, `db-path-identity-changed`, `dolt-query-error`, `dolt-json-parse-error`, `capture-in-progress`, `resource-lock-unsupported`, `resource-lock-filesystem-unsupported`, `batch-id-collision`, `batch-file-corrupt`, `resources-file-corrupt`, `resource-id-collision`, `index-entry-missing`, `adapter-drain-timeout` |

See `docs/prds/PRD-feature-resource-claims-and-capture-adapters.md` and
`docs/adrs/ADR-033-resource-capture-boundary.md`.

#### Generation dependency capture (ADR-024 D5)

When a new generation is due, `record` (including `land`'s embedded
record) and `feature patch refresh`/`fixup` check the original child
status and direct parent manifests before writing feature artifacts or
normalizing status. The shared appender checks again before saving or
staging a generation. Ordinary same-byte skips do not preflight parent
manifests. When `land` embeds `record`, it validates the child owner and
the complete dependency list before checking whether the DAG is enabled
or looking up any hard parent. Even if the patch bytes are unchanged,
it rejects ambiguous declarations, invalid or repeated parent slugs,
self-edges and unknown kinds. Dry-run remains a preview. A real
`land --no-record` validates the same declarations before publication.

The generation status and history loaders and dependency preflight
refuse pending or unrecognized recipe transaction lanes before reading
evidence. Generation evidence reads resolve a repository-root alias, use exact
directory-entry spelling below it, reject descendant links and limit
each status or manifest file to 8 MiB before decoding. Ordinary generation
saves and candidate staging reject encoded manifests over that limit,
including the final newline. This does not relax `record`'s independent
publication-path refusal for symlinked roots. A genuinely absent parent
manifest leaves generation zero and both hashes empty. A present v1
manifest must select one current generation with a well-formed ID and
patch SHA-256. The recipe
digest may be omitted or empty, not null. Copy recorded values; neither
later artifact drift nor a historical ID that no longer recomputes is
an error here (ADR-024 A7).

Unreadable, malformed or contradictory evidence prevents the append for
`hard` and `supersedes` edges. A `soft` edge remains ordering only:
retain its kind and `satisfied_by` with unknown identity and warn through
the producer's reporting stream when supplied, not from staging. No row
grants satisfaction or replacement authority. Same-byte skips and existing
caller error handling are unchanged. Refusal does not roll back earlier
patch writes or make separate live reads atomic.

#### Reusing recorded evidence for `land --no-record` (OL-D295)

After any prior journal recovery and ADR-013 D19 base validation, before
new staging, notes or commit, read the canonical patch and optional recipe
with the same exact-name, no-follow, 8 MiB per-file generation reader.
The patch must be recorded and nonblank. If child history exists, strictly
select its current generation and compare the raw patch and recipe hashes.
A new recipe without a recorded digest, a disappeared recorded recipe or
different bytes refuse. Use the checked patch for planning and the checked
bytes for trailers, retaining the `none` spelling for absent or blank recipes.

Compare direct hard and supersedes declarations by slug, kind and
`satisfied_by` in both directions, independent of order. Check each
recorded nonzero parent tuple against the selected parent generation,
patch and recipe hashes, not live parent artifacts. An absent child
manifest leaves no historical comparison; a zero/empty parent tuple
asserts no identity. Neither licenses malformed present history or
loss of a pinned parent. Soft ordering is not a prerequisite.

An omitted `dependencies` list means no rows; explicit `null` refuses.
Validate the selected rows before interpreting zeroes. Require `slug`,
`kind`, `satisfied_by`, `parent_generation` and `parent_patch_sha256`.
`satisfied_patch_id` and `parent_recipe_sha256` may be omitted. Reject
null fields and partial identities. Only generation zero with both
digests empty denotes an unknown parent.

The no-record landing note updates only `status.json`, leaving unrelated
edits in `FEATURES.md` intact. After the last `git add`, compare the
alternate index to the checked child patch, recipe, manifest and
intended post-note status, byte for byte.
Require literal paths, stage-zero regular files with unfiltered blob IDs
and no entry for absent inputs. Git conversions that change these bytes
refuse before commit. Audit the resulting commit independently: a hook
can change it after staging. On mismatch report that HEAD advanced,
finish normal index publication or report pending recovery, and do not
report a landing or rewind HEAD for evidence drift. This audit checks
tree entries, not commit-message trailer edits by hooks.

The check neither creates a generation nor updates coverage, infers
satisfaction, or verifies worktree effects. Separate reads are not an
atomic snapshot. `--no-record` is stricter than plain land even with
the DAG disabled. It restages current files, not just a retained index.
After failure inspect staged and current changes. Same-patch recipe
creation, edge edits and parent advances can invalidate a retry. Use
plain `tpatch land <slug>` when appropriate. Default capture needs the
intended source changes unstaged or untracked. A same-byte capture
does not repair historical bindings.

#### Landing durability and interrupted publication

Before journal installation, abort removes scratch only when the
original directory, file identity, permissions and bytes still match
the recorded scratch state and no journal is present. An unverified
file left for inspection is not protected against a subsequent landing.

Before `git commit`, land syncs the retained index and installs the
version 3 journal. A successful rename is not a confirmed directory
flush. If the first journal rename succeeds but its barrier fails,
land stops before commit and keeps both files for recovery. After a
publication error, inspect HEAD and the live index: the rename may
already have taken effect. Recovery still requires the existing
HEAD, index, lock and nested-worktree checks. It syncs retained bytes
after `write-tree` before recording a new identity, and flushes the
live directory even for an already published index. Cleanup confirms
journal removal before removing the retained index, then flushes
again. A cleanup failure can leave an unreferenced retained file.

Staged publication requires a regular retained file. Both publishers
recheck its contents, the exact live preimage and lock ownership just
before rename. These checks are not atomic with rename or unlink.
Postimages use the retained bytes with the nonzero live preimage mode,
otherwise the retained mode, otherwise `0644`. A new recovery lock is
not authorized by the prior journal if recovery itself is interrupted.
Inspect ownership manually rather than removing a foreign lock.

Index and journal publication and lock removal use checked parent
directory barriers. POSIX uses `Sync`; Windows uses `FlushFileBuffers`
on writable, identity-checked handles, rejecting reparse points at
the opened object. Retained files are opened without creation or
truncation. Access denial, unsupported flushes and close failures
are errors. These checks neither serialize unrelated path changes
nor guarantee power-loss behavior across filesystems, controllers,
network shares or Git's own writes.

#### Latest native verification evidence (OL-D278)

Each persisted native run replaces `status.json`'s `verify` record. A
failure retains `failed_check_ids` (at most twelve unique blocking,
non-skipped failures in native check order) and, when set, the closed
`failed_at` code. Neither field stores diagnostic text or paths. A pass
clears both. This is not a history; no-write runs and aborts before
persistence do not replace the record.

A bound pass adds `dependency_digest` (`v1:` plus SHA-256 hex). For the
target and hard-parent closure it covers sorted `[slug, kind, satisfied_by]`
tuples, `apply.base_commit`, the effective incoming superseder selected
by native verification, recipe and patch presence and bytes, and raw
`patch-generations.json` presence and bytes. Only hard edges are followed.
Direct parent states still use state-or-better against `parent_snapshot`;
the target and other ancestors require the same state. Membership requires
an exact feature directory entry (not a symlink) and native status and
recipe owner checks. Re-verifying a parent alone does not cause drift.
Capture records a pre-apply parent even though the live label stays stale
until that parent reaches applied, active or upstream-merged state.

A native pass that cannot bind its capture retains `passed: true` with
`binding_unavailable: true` instead of a digest in `status.json`. The
detailed human report notes this separately, including when rendered
on stderr alongside JSON. Missing or
unreadable members, contradictory owners, drift or an unbound pass
(including legacy leaves without the marker) yield `verified-stale`.
Run native `verify` to refresh. Old failures remain `verify-failed`, with
no inferred reasons. Reading never backfills evidence.

Manifest formatting alone can invalidate freshness. This comparison does
not attest HEAD, working files, other sidecars or an atomic filesystem
snapshot. It neither reruns checks nor changes verdicts, report schema,
exit codes or lifecycle gates.

#### Landed-feature verification (v0.15.1, GH #8)

`tpatch verify` reads the four-trailer block `tpatch land` emits and
switches to a **dual-anchor** model when a feature is landed:

- **Anchor H (historical)** — the closure-replay shadow is rooted at the
  *replay anchor's* single parent tree, not at `HEAD`. Candidates are
  collected from one `git log --topo-order --reverse -z` enumeration,
  qualified by a forward `git apply --check --cached -C1` at `C^`,
  compared by a normalized zero-context change identity when more than
  one qualifies, then selected deterministically: the newest qualifier
  that is an exact attestation, otherwise the oldest qualifier (ADR-013
  Amendment 4 D40). V7 replays the recipe
  there; the shadow is reset to the closure baseline before V8's forward
  check.
- **Anchor C (current)** — an index-isolated assertion at `HEAD` through
  a temporary index seeded by `git read-tree`. It reads neither the
  working tree nor the real index. A match that survives only with all
  context discarded blocks rather than certifying.

Ten closed landing-evidence states are reported (`none`, `exact`,
`duplicate-equivalent`, `stale`, `ambiguous`, `malformed`,
`unsupported-topology`, `shallow-history`, `history-incomplete`,
`unavailable`); only `none` keeps the previous forward-mode behaviour.
`Tpatch-Base-Commit` length is derived from
`git rev-parse --show-object-format`, and `tpatch land` refuses to emit a
base commit that is empty, ill-formed or unresolvable.

Verify requires **git ≥ 2.36** and carries `GIT_NO_LAZY_FETCH=1` on every
object and materialization command, so it never reaches the network.
The `--json` report is `schema_version` **1.4** — an additive superset of
1.0. Version 1.1 added `repository`, `baseline`, `landing_evidence`,
`target_mode`, `advisories` and `checks[].mode`; 1.2 adds the optional
`overlap_assessment`; 1.3 adds the `explained-by-descendant` values below;
1.4 adds the optional `closure_explanations` (top level and on
`overlap_assessment.descendants[]`) and the `explained-by-recorded-landings`
advisory of historical closure below. Version 1.5 is emitted only by option
runs (historical-closure options below): it adds the top-level
`closure_options`, an explanation's optional `default_start_commit`, a
landing's optional `state` and the `explained-by-upstream-merged-landing`
advisory. A run without closure options still emits 1.4.
Every `HEAD`-dependent read of a run (V4, V5, the trailer enumeration and
anchor C) uses the commit captured when the run starts.

See `docs/prds/PRD-verify-freshness.md` §3.6,
`docs/prds/PRD-tpatch-land.md` §3.8 and `docs/adrs/ADR-013-verify-freshness-overlay.md`
Amendment 1 (D8–D19).

#### Recipe identity assessment (GH #19)

```text
tpatch recipe assess <slug> --manual [--json] [--path <dir>]
tpatch recipe adopt <slug>           [--json] [--path <dir>]
tpatch recipe recover <slug>         [--inspect] [--path <dir>]
```

The assess and adopt commands are read-only previews of the recipe acceptance receipts in
ADR-013 Amendment 7. They write nothing: no receipt, status, index,
derived artifact, lock, Git object or Git metadata.

- **assess** (`--manual` is required) assesses a manual recipe acceptance
  at the current HEAD.
- **adopt** assesses historical adoption at the apply base recorded in the
  feature's committed status. It searches no other base and never falls
  back to HEAD.

Each run decides from one captured snapshot of the workspace and of HEAD,
and refuses with `stale-plan` if HEAD or that snapshot changes before it
finishes. It reports a result (`eligible`, `already-accepted`,
`not-needed` or `blocked`), the validated base, the ordered proof scope,
the proposed receipt ID and a plan ID; `--json` emits the schema-v1
report on stdout. Validating against a base is not evidence that the
recipe was generated there or that applying it now is safe. This build
has no recipe acceptance or adoption receipt writer, so `publication_supported`
is always `false` for these two commands. Same-byte binding corrections
have a separate publication contract below.

The manual assessment refuses with `proof-unsupported` (exit 2) when the
feature's current `post-apply.patch` has effects: their working-tree
postimages are outside the frozen inventory. Hosts other than macOS and
Linux refuse with `workspace-unsafe` (exit 2) before reading anything.
Exit 0 means `eligible`, `already-accepted` or `not-needed`; exit 1 is a
usage or I/O error; exit 2 is a policy refusal.

**Pending recipe transactions.** Under `.tpatch/local/identity-receipts/<slug>/`,
`recipe-txn/` holds recipe work and `binding-correction/` holds correction
work. A `recipe-txn/` containing only a regular `journal.json` or a
nonempty `binding-correction/` is pending (`recovery-required`). Empty
directories of either kind do not block. Unrecognized names or shapes,
other contents of `recipe-txn/`, or multiple pending lanes mean
`recovery-conflict`. Either refusal stops ordinary commands workspace-wide
with exit 2 before they read or write feature state.
Cobra's flag and argument checks, including `verify`'s invocation
rules (slug shape, `--start` with `--all`, closure options without
`--no-write`), run first, so an invocation that could not read the
workspace keeps its released diagnostic (ADR-013 Amendment 6 D63).

The same barrier guards every library boundary a direct caller reaches
without the CLI (ADR-013 A7.4): each exported store and workflow function
that writes, removes or lists features, or runs a phase, refuses with the
same typed refusal before it reads feature state or changes anything.
That covers the store's status, index, config, artifact, patch, session,
evidence and resource-batch writers and feature listing, `init` on an
existing workspace (before "already initialized"), the `.gitignore` rule
writer, and analyze, define, explore, implement, recipe dry-run and
execution, verify, reconcile, conflict resolution, candidate actions,
accept and refresh, coverage publication and doctor. Recipe dry-run and
execution report the refusal as their first error entry, and the
temporary-artifact sweep as its first diagnostic. Read-only getters are
not gated; a reader that lists features receives the refusal from the
listing and handles it as it handles any listing error. Library `verify`
and `doctor` report their own invocation errors (verify's slug and
closure options; doctor's conflicting modes and unknown checks) first.
`remove`, cascade removal and reconcile auto-drop recheck the barrier
immediately before deleting a feature. A source-level guard test pins
which exported functions are gated, delegate to a gated function or only
read.

On macOS and Linux each directory below the workspace is opened relative
to its parent without following links and each lane is listed whole. A
`.tpatch`, `.tpatch/local` or lane root that is not a plain directory
(including a symbolic link) refuses with `workspace-unsafe` (exit 2); an
unreadable path, or a workspace whose discovery fails for any reason other
than absence, is an I/O refusal (exit 1). Other hosts refuse with
`workspace-unsafe` (exit 2) whenever the lane root exists, without
reading it. Help, version, completion, `copilot login` and `copilot
logout` (global state only), `recipe assess`, `recipe adopt` and `recipe
recover` are not gated: assessment reports the same state as its own
blocker. The barrier only reads lane membership and takes no lock; it is
a probe, not exclusion. This build has no `recipe-txn` writer or recovery
mutation. Correction publication and recovery use the narrowly scoped
`correct-bindings` admission below, not a general barrier bypass. Only
that command inspects its own correction lane strictly, including in preview.

`recipe recover` (`--inspect` is the default and only mode) reports the
lane's state (`clean`, `pending` or `conflict`), each entry in the lane
and its `recipe-txn` and `binding-correction` directories by no-follow
type, mode and size (listings are capped at 4096 entries per directory),
whether the feature directory
exists, and what the workspace barrier observed: the first 256 pending
or unrecognized lane findings, with a count of the rest. A clean report
is an observation, not admission; it grants no command authority. It
opens no journal, so the journal phase is reported as not decoded, and
it changes nothing and takes no lock. It refuses a usage error with
exit 1 and a non-canonical slug with `slug-invalid` (exit 2) before
reading anything, then a missing or unsafe workspace with
`workspace-unsafe` (exit 2; an unreadable path is exit 1).
It exits 0 when no pending or unrecognized lane name was observed and
2 when any lane is pending or unrecognized, with
`recipe recover: <state> (<code>)` on stderr.
Any nonempty `binding-correction` directory is pending at this
name-and-shape layer, not a validated transaction. The report directs
operators to preserve every entry before deliberate recovery and use
`correct-bindings` for strict correction inspection. A stage or temp
without a complete matching journal may be interrupted work, but
ownership is unproved; inspection and repeated preview cannot clear it.
Preserve such evidence for manual investigation, never remove a lane
by name. Inspection grants neither acceptance nor discard authority.

**Receipt slot protection.** A recipe receipt slot is
`artifacts/identity-receipts/manual-recipe-acceptance/current.json` or
`artifacts/identity-receipts/legacy-recipe-adoption/current.json` under a
feature directory. No ordinary writer creates, modifies or replaces any
slot in the workspace, whichever feature owns it. That covers `edit`
(direct path, artifacts fallback or any alias), the store's artifact,
status, index, config, patch, session and evidence writers, `init`'s
skill install and `.gitignore` rule, the land journal, recipe execution
in `implement`, `apply` and `cycle`, verify's shadow replay, reconcile's
conflict resolver and candidate writers, `doctor --fix` (D3 and D4),
accept's forward apply and shadow copy-back, and unapply's snapshot and
restore. Before its first change (for `edit`, before an editor starts) a
writer refuses, with `receipt-slot-protected` (exit 2), a target that is a slot; that reaches
one, or would create one together with missing parents, through a
symbolic link, a hard link, a directory alias or, on a case-insensitive
filesystem, a case variant; or that is a directory on a slot's path. A
target whose relation to the slots cannot be established, such as a
dangling symbolic link, refuses with exit 1. So does a check that would
have to enumerate a feature's correction slot directory holding more than
65,536 entries (a typed scan-limit refusal; the check stops rather than
reading on). On a case-sensitive
filesystem a case variant is a distinct file that no reader selects, and
is not refused. A writer with several targets (a recipe, skill install,
accept's forward apply and shadow copy-back, unapply restore) checks them
all first, so a refusal changes nothing. Accept enumerates both sides
of the original patch with the strict effect grammar and checks those
paths together with every copy-back target before applying any hunk.
It also asks `git apply --numstat`, forward and with `--reverse`, for
both sides of every record Git itself reads from the same bytes, checks
those names too, and refuses (exit 1) any path absent from the strict
grammar's path set, such as a new path in a traditional `---`/`+++`
record mixed into the stream. An unreadable patch, including one Git
cannot read, refuses before any write; a preflight slot refusal preserves
the worktree, index, feature state and shadow. In `reconcile --resolve`,
with or without `--apply`, a slot or barrier refusal from the resolver,
or raised before accept's first write, stops the run with that refusal's
exit code: the feature gets no reconcile result, `reconcile.md` report
or status change, no later feature is reconciled, `upstream.lock` is not
updated and the shadow is preserved. Features reconciled earlier in the
run keep what they persisted, but the run reports only the refusal. Resolver session/report
artifacts already written before accept's refusal remain available.
Post-write coverage publication failures retain their existing behavior,
even when their cause is a slot or barrier refusal: a blocked reconcile
result and recovery shadow pointer are persisted when those writes are
admitted, later features continue, and the run returns the publication
error rather than success. If accept returns a slot or barrier refusal
after writing resolved files, such as a refused feature-status update,
reconcile handles it the same way and keeps the refusal's exit code; a
refused derived-artifact refresh before coverage publication remains a
warning. When the status target itself refuses, no shadow pointer is
recorded and the preserved shadow needs manual cleanup. The recipe executor still
reports its own read-only preimage and path-safety refusals before this
check; `apply` and `cycle`
check the slots before recording progress, so there a slot refusal comes
first. `doctor --fix` reports such a target as an unfixable
`receipt-slot-protected` finding, verify's V7 (or parent replay) fails,
reconcile's resolver leaves the file unresolved, and reconcile skips
updating `upstream.lock` with a warning. Removing a feature removes its
slots and is not a write. This is an admission check immediately before
the first change, not protection against a concurrent process or an
external edit. Corrupt slot bytes are reported by assessment and are
never repaired by overwrite.

**Recipe consumption owner check.** `implement` (including `--manual` and
`--skip-llm`), `cycle`, recipe-consuming `apply` (including default auto and dry-run),
`reconcile` and `verify` require a decoded recipe's unambiguous `feature` to match the
requested feature directory exactly. A status owner cannot substitute for
that directory identity: a mismatching or ambiguous `status.json.slug`
also refuses. A foreign, missing or ambiguous owner is an
`owner-mismatch` integrity refusal (exit 2), not a supersession warning or
permission to generate a replacement. Default auto refuses before packet
preparation even without coverage; cycle checks before its first phase.
Verify checks participating closure recipes as well as the target, including
nested consumption, and persists no owner-refused run; aggregate owner
preflight precedes any stored row. A missing `feature` owner in an
unrelated recipe can instead produce an `inventory-unreadable` advisory:
verify excludes that feature from later-touch ordering.
Reconcile admits the entire effective batch before dirty-tree preflight,
provider probing, candidate preparation or lifecycle writes. When DAG
planning runs (dependency DAG enabled and `--cumulative-legacy` off), the
batch includes every hard parent the planner adds, even one the default
sweep dropped as superseded. In that mode, reconcile also refuses if a
different directory's `status.json` names a batch member as its `slug`. A foreign
owner in any participating feature refuses the whole invocation. Its
read-only `--preflight` and canonical-patch-only `--check-applied-only` paths
do not acquire a recipe-owner prerequisite.

These refusals emit a diagnostic on stderr, without a success/preview
report on stdout or packet/status/index/E/C/product writes. Same-owner
legacy operation decoding, no-gate recipes, genuinely absent recipes and
canonical-patch-only reapply retain their existing behavior. Generated
implement retains its defensive raw-undecodable producer event; a decoded
wrong owner is refused before inference or a recipe write, without retries
or heuristic fallback. Raw responses from earlier retry attempts remain
in memory and are discarded on owner refusal; admitted runs retain their
diagnostics. The existing
manual checkpoint is not replaced by receipt publication. Public verify
still uses its released anchor sources and report/storage schemas; this
change does not enable typed recipe receipt verification or recipe
receipt publication.

#### Fixed-commit effect assessment

`tpatch feature patch assess-effects --json [--path ROOT]` uses ordinary
project discovery and dispatch barriers. Supply one canonical Go
`json.Marshal(EffectRequest)` object (`tpatch/effect-request/v1`) on
non-interactive stdin, at most 8 MiB plus one optional LF then EOF.
Both `assess-effects` and `compare-decision` accept one `--max-file-mib N`
(decimal integer 8 through 16, default 8) for replay blobs, recipes and
produced files only. The request and shared budget limits do not change.
Require explicit full local commit `Pin` and `Stage` on every request.
The request, artifact reads and replay share a 64 MiB budget.
Only a standalone plan without variants may opt into `--max-total-mib N`
(once, decimal 64-10240). This selects `tpatch/effect-plan-diagnostic/v1`
instead of a normal report, even at 64. All charges count toward N;
everything except verified and discarded history blob bodies must also
fit in 64 MiB. Emit the pin, limits and charges in bytes, check count and
findings, never executable checks or evidence identities.

Only with that diagnostic, `--allow-unverified-supersedes LANDING:OWNER:PREDECESSOR`
selects `tpatch/supersession-diagnostic/v1`. Each selector (1-64 unique,
at most 512 bytes each) uses a full lowercase landing commit OID in the
pin's object format and distinct canonical slugs. Only a direct matching
supersedes row whose manifest path is proven absent at that landing may
be left unresolved. Retain the declaration for replay but never count the
row as a historical relation, displacement or replacement witness. Report
the recorded claims and unmatched selectors. Always refuse (exit 2 for
a completed probe), even when the hypothetical check count is positive.
Usage and I/O failures remain exit 1. No persistent exception is created.
Limit refusals during landing history verification identify the phase:
post-landing history, landing commit, or landing transition.

Landing replay separates optional native companion files from product
changes (see `docs/dependencies.md`). They stay in the committed
transition and confer no authority. They cannot replace a generation
manifest, canonical patch, recipe or status, or clear a stale warning.
Standalone generation manifest lookup failures include the lookup role
and full commit ID of the tree read. They remain unavailable evidence.

`plan` derives structural identity, targets, ordered checks, scope and
optional control deltas. `reproduce` checks external observations
(`tpatch/effect-observation/v1`), including separate required and forbidden
broken controls, and derives a distinct prospective child scope where
applicable. `check` recomputes the evidence and requires separate child
results and controls for substitution. Stale evidence cannot carry over.
See [wire example and stage rules](docs/dependencies.md#assess-effects-at-a-fixed-commit).

Emit one compact `tpatch/effect-report/v1` plus LF. Exit 2 if either
`Contradicted` or `Unknown` is nonempty, 1 for usage or I/O errors,
0 only for stage success. No execution of evidence, writes, acceptance,
discard, receipts, live-state claims or verifier changes. Consistency
does not establish adequacy or approval; independently reproduce and
review the evidence and any separate binding digest out of band.

#### Comparing a prospective binding decision

`tpatch feature patch compare-decision --json` requires exactly one independent
`--pin` (40 or 64 lowercase hex digits), `--decision-sha256` (64 lowercase
hex digits) and `--decision-length` (positive decimal uint64). Ordinary
discovery (`--path ROOT`) and dispatch barriers apply. On noninteractive
stdin supply canonical effect review, binding review, decision (each
1–65536 bytes), then the exact B1 `check` request (1 byte to 8 MiB).
Separate records with LF; allow one optional terminal LF then EOF.
No delimiter enters a digest. Compare once under the shared 64 MiB budget.

Emit compact LF-terminated JSON with `Schema` `tpatch/decision-comparison/v1`,
`Status`, `Contradicted` and `Unknown` in order. Retain both findings:
`contradiction` takes precedence over `unavailable` (exit 2); only `match`
exits 0. Usage, framing and I/O errors exit 1. No execution of evidence,
mutation, authentication or approval. See [record layouts](docs/dependencies.md#compare-a-binding-decision).

#### Same-byte binding correction (GH #29)

Corrections are prospective diagnostics only. They do not change verify
verdicts, anchors, V10, E4, exit codes or the authority of recorded evidence.

`tpatch feature patch correct-bindings <slug> [--json]` assesses, read-only,
whether the feature's current patch generation is eligible for a same-byte
binding correction receipt (ADR-024; implementation in ADR-053). The
canonical patch bytes must be unchanged, but the recipe digest, the
prerequisite rows or the graph context recorded by the generation no longer
match the live evidence. The command captures one stable inventory of the
workspace, the feature's evidence and its hard-prerequisite closure at
HEAD. It proves:

- the exact landing commit, by its trailers;
- the canonical patch against that landing (forward, reverse and stable
  patch-id), and the landing parent's tree, which the receipt binds;
- that the recorded base commit is an ancestor of the landing parent (a
  historical baseline, not ancestry of today's HEAD) and agrees with
  `status.apply.base_commit`, the producer's source; values that stay
  historical assertions only are listed in `base.historical_only`;
- the live recipe's gates and the expected result of every operation at
  the landing, including an `ensure-directory` that was a no-op;
- every direct proposed parent, of every dependency kind, independently,
  with its own landing, patch and recipe.

Landing trailers are read with the fixed grammar `tpatch land` produces,
whatever the repository's `trailer.*` configuration: the message's
terminal paragraph (never the title paragraph), the exact keys, and
`Key: value` or an empty `Key:`. Empty occurrences count. Any other
spelling of a landing key, or a continuation line, makes the commit
`landing-trailer-malformed`.

Only ordinary `correct-bindings` assessments and their full rechecks
also accept a penultimate paragraph of exactly `Tpatch-Feature`,
`Tpatch-Patch-SHA`, `Tpatch-Recipe-SHA`, `Tpatch-Base-Commit`, in that
order with literal `: `, canonical slug, two lowercase 64-hex digests
and full lowercase base OID. It must follow a title and optional body
and precede one final `Co-authored-by: Name <address>` line. The name
is printable ASCII without angle brackets or outer spaces; the local
part uses ASCII alphanumerics or `._+-`, then one `@` and dot-separated
alphanumeric labels with internal hyphens allowed. Neither `Tpatch-`
nor `Co-authored-by` may appear anywhere earlier (ASCII case ignored).
Use LF or CRLF, exactly one empty line between paragraphs, no whitespace-only
lines and at most one final newline. NUL, stray CR and bytes 0x1e/0x1f
anywhere in the original message disqualify this form.

Git log only discovers candidates. Verify the complete bounded commit
object against its reachable OID and parents under the shared proof
budget. Malformed evidence blocks before uniqueness across both forms;
attribution neither identifies an authority nor relaxes replay.
The entire replacement closure remains native-only.

For ordinary corrections, a direct parent whose generation records a
different recipe needs its own published correction first. An empty lane
is not evidence (`parent-correction-required`). Only the exact current
generation's canonical 0644 final can qualify. Both recipe digests must
be present and valid. Pending, conflicting, audit-only or irreproducible
evidence blocks with the parent and cause (`parent-receipt-unavailable`).
An undrifted parent receives no citation.

Reconstruct each cited correction from the original generation, current
graph and independent landing, patch and recipe proofs, recursively,
never from a reader verdict. Require exact bytes and full `ir_` ID.
For **each cited subject**, every historical outgoing row must equal
its proved effective row as a multiset across all kinds: slug, kind,
`satisfied_by`, `satisfied_patch_id`, generation, patch and effective
recipe digest, with absent optional values projected to native zeros.
This permits recipe-only corrections, not changed edges or substitutions.
The root may update its proposed rows; history stays unchanged. Human
output and `proposed_bindings.parents[].receipt` show the full cited ID.

One snapshot shares the proof budget and closure bound, rejects active
cycles and reuses completed proofs only for identical slug, generation
and receipt ID. Parent finals are reviewed plan inputs; transaction lanes
remain separate stability checks. Acceptance and prepared resume repeat
the proof under the root's existing locks and before installation, with
no nested parent locks, publication or cleanup.

A canonical patch that changes any `.tpatch/` path (its first component
compared case-insensitively) is not a native feature patch and is refused
with `patch-scope-unsupported`. Paths under
the other natively excluded skill-asset prefixes are listed in
`patch.scope_notes` and do not block.

When a hard prerequisite is substituted, each added parent needs a reviewed
statement at `artifacts/prerequisite-statements/<parent>.md` in the child's
feature directory: a regular, nonempty, UTF-8 file of at most 64 KiB.
When any recorded row is removed, every added hard parent and its hard
prerequisite closure at HEAD must hold as current authority: tracked, in
the native state vocabulary, not rejected, independently proved with no
recipe drift, and with its canonical patch still present at HEAD
(`replacement-unproved` otherwise, including an `upstream_merged`
member whose patch no longer reverse-applies). The replaced parent stays
history. Native Superseder Rule 6 applies to the captured graph
(`supersession-conflict`). Any feature state outside the native
vocabulary is `graph-invalid`.

The report has schema `tpatch.binding-correction-assessment`, version 2. It
gives:

- the preview result: `eligible`, `already-published`, `not-needed` or `blocked`
- the old and proposed bindings
- the landing and the ordered proof scope
- the facts no correction can assert
- every independently established blocker, with a code and remediation
- a first-inconsistent-edge diagnostic, with the edges whose state is
  unknown listed separately and a caveat when they come first
- the affected dependents, each classified by generation, patch and
  recipe together, with historical references apart from the current row
- the state of the final slot,
  `artifacts/identity-receipts/same-byte-binding-correction/<generation>.json`,
  classified on every path, with the installed mode
- the proposed receipt ID, for `eligible` and `already-published`
- a plan ID for `eligible` and `already-published`; for `eligible`, the prospective write set
  (that slot and the lane
  `.tpatch/local/identity-receipts/<slug>/binding-correction/`)

An installed final byte-identical to the proposal with mode **0644** is `already-published`
even when the dependents inventory is unavailable; the inventory's
reasons are then listed in `dependents.findings`. An unavailable
inventory still blocks `eligible`. Reaching a resource cap (8 MiB per
file, one session-wide 64 MiB proof/capture budget across all features
and the replacement closure, 256 parents, rows, statements
or closure members; ADR-053 lists every cap) refuses with
`limit-exceeded`, distinct from unavailable history.

Reports carry identities (SHA-256, length, mode), never file bodies. The
plan ID binds HEAD and the reviewed input identities and memberships, with
no clock or machine path. The hash omits `.tpatch/locks`, `.tpatch/local`
and the subject's `artifacts/identity-receipts` directory, including their
descendants. The lock, pending-lane and final-slot checks run separately,
so publication does not invalidate its own plan.
Identical reviewed state gives an identical ID. `publication_supported`
reports whether the inspected slot qualifies for Linux ext4 or local Darwin
APFS publication; other filesystems refuse writes with no fallback.

Exactly one mode is allowed: preview (default), `--accept <plan-id>` or
`--discard-prepared <plan-id>`. The report's slot and publication state
describe the pre-operation assessment; `publication.outcome` describes
this invocation's action. Accept repeats the full stable proof in
private scratch before any write-producing lock, then reassesses under
continuous compatible workspace authority and native feature/worktree
locks. Native lock files persist after release; they are infrastructure,
not pending transaction evidence. A wrong or stale plan, incomplete
dependents inventory or blocked proof refuses. Only an `accepted` result with `publication.outcome` equal
to `installed` reports this invocation's new acceptance. The final slot
is derived from the strictly selected subject generation, never a flag
or a pathname in a plan. No historical artifacts, graph, status, index,
refs or products are publication targets.

A complete owned `prepared` journal with an absent final resumes only
with the identical reviewed request and fresh full proof. Changed inputs
refuse; an `installed` journal with an absent final is a conflict, never
resurrected.

**Explicit clearing is not admission.** After preserving evidence,
`--discard-prepared <original-plan-id>` removes only proved-owned prepared
evidence while the final is absent, even when today's recipe, proof or
admission inputs have changed. The CLI creates no backup. Both the
original plan's context digest and receipt ID must match. The strict
current slug, selected manifest entry and generation derive the lane
and slot; raw journal paths never select them. A bounded rooted reader
verifies the complete prepared journal, original final absence and owned
stage bytes, mode, link count and directory identities. The correction
must decode for that exact subject and generation; receipt ID and
derivable digests are recomputed, and its canonical input digest is
independently compared with the journal's exact input tuple. Copying the
journal's inputs is not proof.

Discard repeats this ownership review before write-producing locks,
under continuous compatible workspace/native holds and immediately before
removal, then supplies the exact old request and reviewed evidence to
`DiscardPreparedCorrection`. The removal scan must match that observation.
Filesystem qualification, scratch isolation and mutual barriers still
apply. Replaced evidence or an appearing final stops removal and preserves
remaining evidence. A successful `discarded-prepared` result establishes
no acceptance or current eligibility: it writes no final, changes no live
input or history, and never resumes. Ordinary commands can cease being
blocked by that lane; a subsequent assessment still reports the underlying
recipe/proof problem.

If the stage is already absent, discard is supported only when the
existing full-proof assessment can independently reconstruct the exact
original receipt and journal-bound request. Reconstruction uses the same
workspace snapshot and 64 MiB allowance as the ownership review, including
the reconstructed receipt bytes. Stage loss plus recipe drift,
for example, leaves no such proof: preserve the journal and current inputs
for manual investigation. No bytes are invented and there is no slot-only
discard. An interrupted discard has the same rule on retry; an empty
unjournaled lane left after journal removal is not owned evidence and is
never removed by name. Prejournal or partial residue, a wrong plan,
subject or generation, tampered journal or stage, unsafe links, wrong
mode, installed+absent and any present final refuse. A stage or temp
without a complete journal can be an interrupted operation, not
necessarily foreign data, but its ownership remains unproved. Preserve
it for manual investigation; neither repeated preview nor `--accept` nor
`--discard-prepared` clears it. There is no force/unlock path or automatic
backup, repair or recursive deletion.

A matching final and journal permit explicit post-final cleanup after a
fresh full P-owned proof binding the final's ID, SHA-256 and mode.
Unrelated HEAD/status context and dependent inventory diagnostics cannot
veto this cleanup. `cleaned` (outcome `evidence-removed` or `sync-only`)
and `already-published` (outcome `no-op` or `identical-existing`) never
report acceptance. A clean identical rerun with its current plan is
read-only, before any write-producing lock, including timestamps and
modes except kernel atime. Mode 0600 is not an identical no-op.

An interrupted cleanup is nonzero `cleanup-incomplete`, not success.
After inspection, `publication.cleanup_plan_id` is the separately
reviewed **cleanup-only** plan: `--accept` of that ID can finish owned
cleanup, or synchronize only the existing directory chains when the
journal is gone. It cannot publish a missing final. This distinguishes
an explicit sync-only retry from the ordinary zero-write rerun without
adding another durable record. Conflicts, including nested conflicts
after visibility, preserve evidence and require inspection, not retry
advice. No final is overwritten, chmodded or rolled back.

Exit codes: 0 for `eligible`, `already-published`, `not-needed`, `accepted`,
`cleaned` or `discarded-prepared`; 1 for usage, I/O, link failure,
uncertain durability or incomplete cleanup; 2 for any other
blocked report. A non-zero exit prints
`correct-bindings: <result> (<code>[ and N more])` on stderr. A
non-canonical slug refuses with `slug-invalid` (exit 2) before the
assessment reads anything.
Assessment follows the `tpatch recipe assess` host gate (OL-D114): it
runs on Linux and macOS. Every other host, Android and iOS included,
refuses with `workspace-unsafe` (exit 2) before reading the workspace,
because its native snapshot is not qualified. A recipe operation whose
path exceeds the host path limit is a separate `path-unsafe` finding
about host compatibility; the historical proof is still reported.

The subject's `binding-correction` lane:

- **Holds any entry:** pending receipt work for every ordinary gated
  command. This command strictly inspects its own lane with `receiptpub`.
- **Empty and unjournaled:** neither evidence nor pending work. It is
  reported as a non-blocking `lane_diagnostics` entry with code
  `empty-lane`, and nothing removes it.

The command remains under the recipe dispatch barrier, not exempt.
Its only admission is the named slug's own `binding-correction` lane,
handed to strict inspection. Every pending `recipe-txn` and every other slug's
nonempty correction lane still blocks it. Both recipe and correction
readers recognize the other lane kind. Unknown lane entries remain
`recovery-conflict`; an empty correction lane is non-blocking for all
commands and surfaces `empty-lane`. No command deletes a lane by name.
The barrier's recovery advice follows the kind of lane entry its refusal
concerns, including an I/O failure while reading it: correction advice for
a `binding-correction` lane, and the generic `tpatch recipe recover` advice
for a `recipe-txn` lane, an unrecognized entry, more than one pending lane
or a failure not tied to one kind. The refusal text never selects it, so a
feature named `binding-correction` gets the generic advice for its
`recipe-txn`.
Every non-publication writer, including `edit`, protects all per-generation
correction slots, including symbolic, hard-link and directory aliases.

Preview and clean identical reruns write nothing to the work tree,
`.tpatch/`, the index or Git storage, refusals included. Existing objects' timestamps
are not refreshed: the postimage is computed in a private object store
outside the repository, removed afterwards. A temporary directory inside
any worktree of this repository (main or linked), or any private/common
Git directory, refuses with `workspace-unsafe` before
anything is created, and the private Git commands pin the configuration
(split index, hooks, maintenance) that could otherwise write into the
repository. The repository configuration and history answer the proof
used are rechecked before reporting (`stale-plan` on change). Kernel
access-time updates caused by reads, including Git's, are not writes and
are excluded from this promise.

##### Binding-only correction readers (C3)

`tpatch status` (text, `--json`, `--dag`, `--dag --json`), `tpatch doctor`
(when D2 runs) and `tpatch feature deps <slug>` annotate a feature that
holds a correction slot directory
(`artifacts/identity-receipts/same-byte-binding-correction/`) with one or
more entries. The annotation is **informational only**. It changes no
existing verdict, check result, severity, fixability, lifecycle state,
freshness label, ordering or exit code. `doctor --fix` never touches a
receipt, lane, journal or dependency edge, and verify is unchanged.
For a missing or empty directory the reader performs only a bounded
existence check and recheck. If it stays missing or empty, text, JSON and
DAG output is byte-identical to the output without correction support. The
readers stay under the recipe dispatch barrier, so pending lane work
still refuses them.

A read writes nothing. It takes no write-producing lock, creates no
scratch and reruns no proof. It captures the subjects, cited parents,
slots, workspace-wide recipe and correction lane membership, local Git
object observations and dependents in one snapshot and rechecks it at the end; a
change during the read makes every annotated feature `unstable`
(`stale-plan`), including a feature whose first slot appeared during the
read. No projections from that read are reported. One 64 MiB budget and
C1's per-file caps cover the invocation, including finals that fail
validation. The first read of each Git object body also reserves its
final availability recheck from that same budget. If any slot exceeds
a limit, that feature is `unavailable`
with `limit-exceeded`; other diagnostics still print. Hosts other than
Linux and macOS report `unavailable` with
`workspace-unsafe`. A final's physical identity and metadata are rechecked
even when its size or the remaining budget precludes reading its bytes.
Every decoded final comes from `receiptpub.ValidateFinal`
(mode 0644 and, for a cited parent receipt, the cited ID) and decoded
for its slot's slug and generation.

The slot for the subject's selected generation is the **active**
projection. Every other generation's slot, and a slot whose recorded
manifest bytes no longer match, is **audit-only**: decoded and diagnosed,
never applied or skipped. A slot name that is not `<generation>.json`
is an audit-only `invalid` entry. The active projection is judged in
this order, and the first failure is reported:

1. Receipt-internal agreement with the unchanged manifest entry
   (`entry`, `object_format`, `generation_id`, the recomputed generation
   ID, canonical patch path and digest, `base_commit`, `upper`, the old
   recipe digest and dependency rows):
   `invalid` with `binding-malformed`.
2. P-owned bindings: the manifest's mode, the patch and recipe bytes,
   `status.apply.base_commit`, the outgoing `depends_on` edges, each
   prerequisite statement, and each recorded parent's manifest,
   generation, generation ID, entry, patch, recipe, status owner and
   recorded base source: `stale`, naming
   the binding (`manifest`, `patch`, `recipe`, `depends_on`,
   `statement:<parent>`, `parent:<slug>`). A cited parent correction
   receipt is read by the same policy, transitively. A parent receipt
   that is not `proof-not-rechecked` makes the child `stale`
   (`parent-receipt:<slug>`), or `unavailable`/`unstable` when the
   parent is. A cited final that is absent is `stale` (`receipt`), and a
   citation cycle is `invalid`.
3. Object availability and ancestry: each recorded landing must exist,
   have its single recorded parent and be reachable from HEAD
   (`unavailable`, `landing-absent`, if unreachable). Each proposed
   `satisfied_by` must name a local commit reachable from HEAD. Both
   landing trees and the local objects along the selected entry's
   `touched_paths` must be available on the applicable sides. Initial
   absence is `unavailable`; observed loss is `unstable`. The landing parent's tree
   and the base's ancestry of the landing parent must match the receipt
   (`invalid`).

When every check passes, the status is `proof-not-rechecked`. It names
the recorded landing and proof scope, which are never rerun, and it is
never `valid` and never implies eligibility. A slot that is not a cleanly
published final is `conflict` with its `receiptpub` code; a bad envelope
is `invalid`. Pending work still blocks ordinary dispatch. Absent a
feature-level failure, the feature's status is the active projection's
status, or `audit-only` when no slot belongs to the selected generation.

Annotations are separate from the existing output. In text mode, status
detail can follow the correction block.

- **`status`**: a `Binding corrections (bindings rechecked; recorded
  proof not rechecked):` block, then one line per feature, its raw
  manifest result when that is not `loaded`, the active projection
  (receipt ID, recorded landing and proof scope, original and prospective
  bindings, parent receipts) and each audit-only slot. `--json` and
  `--dag --json` add a `binding_correction` member to that feature's
  object.
- **`doctor`**: a `D2 binding corrections (informational; no finding,
  severity or exit code):` block; `--json` appends one top-level
  `binding_corrections` array after the report's members. D2, D7 and D10
  stay independent and unmasked.
- **`feature deps <slug>`**: after the unchanged live view, a `Binding
  correction:` section. It shows the recorded landing and proof scope,
  each slot's historical (original) rows
  and prospective parents with full receipt IDs, then the recomputed
  dependents as a separate diagnostic. Dependents are never read from or
  written into a receipt.

Each JSON feature object has `feature`, `status`, optional `code` and
`detail`, `manifest` (`path`, `result`: `loaded`, `absent`, `malformed`
or `unavailable`, optional `code`, `detail` and `selected_generation`),
`active` and `audit_only` (projections) and, for `feature deps` only,
`dependents`. A projection has `generation`, `path`, `role` (`active` or
`audit-only`), `status`, optional `code`, `reason`, `binding` and
`detail`, and, once decoded, `receipt_id`, `original`, `prospective`,
`recorded`, `parent_receipts` and `notes`.

Graph and lifecycle writers stay writers. `feature deps add|remove` on a
corrected subject succeeds, and the next read reports the receipt
`stale` (`depends_on`). `edit` refuses every generation's correction slot
and its aliases before an editor starts. `remove` and `remove --cascade`
check the whole workspace for pending receipt work before any change and
again after the confirmation prompt. Removing a feature deletes its
feature directory, including its correction finals; nothing is moved or
kept. While dependency gating is on, a parent with dependents can only be
removed with `--cascade`, which removes the dependents too. Removing a
referenced parent otherwise leaves the child's receipt bytes and ID
unchanged, and the child reads `stale` (`parent:<slug>`). Removing a
dependent changes only the parent's recomputed dependents.

#### Overlap assessment (GH #25, schema 1.2–1.3)

When a landed feature's anchor-C check blocks, verify adds an
`overlap_assessment` to the report. Outside the single-child promotion
below it is explanation-only: it never changes the verdict, the exit
code, `failed_at`, any check's pass/skip state, the advisories or
`status.json`, and the only text it may change is the V8 remediation. Its
`class` is one of:

- `recorded-descendant-evolution` — a hard descendant with exact landing
  evidence, bound generations, a later landing commit and a passing
  same-run verify, replayed on this feature's paths from its landing
  commit in landing order, reproduces `HEAD` on those paths. The V8
  remediation warns not to re-land or reconcile the feature.
- `unexplained-content-loss` — no such chain reproduces `HEAD`, including
  any unrecorded edit, parallel landings and renames out of the paths.
- `invalid-or-missing-evidence` — a descendant that touches the paths
  cannot be used as evidence, and `descendants[].failed_rule` names the
  failed eligibility rule; or Git could not run a step, and `failed_step`
  names it while no descendant carries a `failed_rule`.
- `context-only-drift` — the ladder matched with drifted context; no
  descendant was considered.

The assessment reads only the run's captured artifact bytes and captured
`HEAD` commit, in an isolated index. Every Git probe verify runs, inside or
outside the assessment, is given a staged copy of the captured patch bytes,
never the artifact file. The assessment is omitted when the inventory or
`HEAD` changes during the run. See ADR-013 Amendment 2 (D20–D27).

**Single-child promotion (GH #25 A1, schema 1.3; 1.4 since GH #25 A3).** A
`recorded-descendant-evolution` assessment passes V8's current half when
all of these hold: exactly one descendant, which declares a direct `hard`
edge on the feature; the feature's own landing evidence is `exact`; V8's
historical half passed; the descendant's own same-run verify reported its
current anchor `materialized-clean`; no merge commit lies between the
feature's landing commit and the captured `HEAD` (a Git error refuses);
the assessment was not dropped; and no other `block` check failed. Then
V8 passes with `anchor_results.current: explained-by-descendant`,
`failed_at` is cleared, `overlap_assessment.verdict_effect` becomes
`current-anchor-passed`, and a `warn` advisory `explained-by-descendant`
names the child and says not to re-land or reconcile the feature. The run
can exit 0 and the persisted record passes. Otherwise the run stays red
and the V8 remediation states which condition failed. See ADR-013
Amendment 3 (D28–D37).

E6 checks the descendant separately, without promoting its own overlap
explanation. If beta passes only because gamma explains its changes,
beta cannot in turn explain alpha's current anchor. Inspect the recorded
rewrites before attempting a repair. This differs from the count rule:
even if both descendants are clean, two recorded writers cannot promote
alpha, even when only one is its direct hard child.

**Historical closure (GH #25 A3, schema 1.4).** When a landed feature's
hard parent M (or another hard member of its closure) blocks because M's
canonical patch is not present at the verification baseline, verify asks
whether recorded history explains it: every first-parent commit after M's
landing commit that changed M's footprint must be the exact landing of a
recorded feature whose recorded patch reproduces that commit's bytes and
modes, in order, and the result must reproduce the baseline on M's paths.
When it does, M takes the ordinary clean path, the report gains
`closure_explanations[]` ({`member`, `member_landing_commit`,
`commits_walked`, `landings[]` of {`slug`, `commit`}, oldest first}) and
a `warn` advisory `explained-by-recorded-landings` per member, which
states that the explanation is not a verify of M or of the explaining
features. The explanation is published only after the run's V7/V8
outcome is answered and every admission gate passed; any doubt refuses.
A refusal keeps the released `parent-landing-drift` failure and appends
an R29 suffix "historical closure (ADR-013 Amendment 5) could not explain
it — `<token>`: `<detail>`" naming one token from a closed vocabulary (for
example `unexplained-commit`, `merge-in-range`, `walk-bound`,
`repository-selection`, `non-ascii-path`, `non-canonical-path`,
`path-alias-hazard`). Historical closure refuses when any inherited
repository-selection variable is set (an empty value counts), when a
dependency path is not ASCII, when the repository or its shadow
worktree cannot be bound to the run's own repository, and on any path
alias hazard (case-fold, Unicode or platform spelling siblings,
dependency collisions, non-directory components), on every platform. If
the run observes that the repository context changed while it ran
(replace refs or grafts appeared, a selection variable appeared, a
worktree was replaced), every claim that depended on historical closure
is withdrawn: V7, V8 and V10 fail with R30 and `failed_at`
`snapshot-unstable`, and later features in the same run refuse with
`context-invalidated`. A nested same-run verify of a descendant may also
be explained this way; when A1 then promotes that descendant, its
`overlap_assessment.descendants[i].closure_explanations` discloses the
nested explanation and the R27 remediation gains the suffix "; `<child>`'s
own same-run verify passed only because historical closure (ADR-013
Amendment 5) explained the drift of its hard parent(s) `<members>` — see
overlap_assessment.descendants[0].closure_explanations". Nested
explanations are never merged into the parent's own
`closure_explanations` or advisories. When historical closure is not
triggered, verify output is unchanged apart from the shared Git path
helpers, which now compare paths byte for byte (correcting Unicode path
filtering in the overlap assessment). See ADR-013 Amendment 5 (D46–D57).

**Historical-closure options (v0.23.1, schema 1.5).** Six `tpatch verify`
flags let a human-requested investigation widen or redirect historical
closure; there is no configuration key and no environment variable.
`--closure-walk-limit`, `--closure-footprint-limit`,
`--closure-touching-limit` and `--closure-explaining-paths-limit` take a
plain decimal integer from 1 to their ceilings 65536, 4096, 256 and 4096
(defaults unchanged: 1024, 512, 32 and 512); a sign, leading zero, base
prefix, separator, exponent, space or non-ASCII digit is rejected.
`--closure-start <member>=<commit>` names a member slug and a full 40- or
64-character lowercase hex object ID (no abbreviation, ref or revision
expression) and may repeat once per member.
`--closure-allow-upstream-merged` accepts only the bare form, `=true` or
`=false`. A limit or the boolean given twice, a member named twice, or a
malformed value is a flag error (exit 1) before the store opens or Git
runs. A run with any given closure flag, including an explicit default
value, is an option run. An option run requires `--no-write` and stores
nothing: without it verify exits 2 with "verify --closure-* options
require --no-write: …". `--closure-start` with `--all` exits 2, and a
start naming an unknown feature exits 2. Option-run reports carry
`schema_version` 1.5 and a `closure_options` object with all six effective
values (`walk_starts` sorted by member), and the human report prints a
`closure options: …` line after the verdict line. With `--all` the
aggregate becomes schema 1.1 with its own `closure_options`. A bound
refusal under a given limit appends "(limit set by --closure-…-limit)" to
its detail. A requested start must be one of the member's exact landings
(otherwise R29 token `walk-start-ineligible`) and must lie on the
first-parent chain from the anchor (otherwise `walk-start-not-reached`);
the walk still proves every first-parent commit from the start to the
anchor, the explanation gains `default_start_commit`, and R28 states where
the walk started. With `--closure-allow-upstream-merged`, an explaining
feature in state `upstream_merged` is admitted only when its retirement
record is consistent (reconcile outcome `upstreamed`, review verdict
empty or `confirmed-upstreamed`) and every other explaining-feature check
passes, including the byte-for-byte proof of its recorded patch; its
landing carries `state: upstream_merged` and the report adds one `warn`
advisory `explained-by-upstream-merged-landing` per such explanation. A
feature removed after retirement (`tpatch reconcile --auto-drop-merged`,
`tpatch remove` or cascade removal) is no longer a recorded feature and
still refuses `explaining-evidence`, and `reconcile.upstream_commit` and
`satisfied_by` are never evidence. No option skips history or turns a
refusal into a pass without the full proof. See ADR-013 Amendment 6
(D58–D65).

#### Phase 2 (Post-MVP)

| Command | Purpose |
|---------|---------|
| `tpatch upstream check [--path]` | Check for new upstream versions |
| `tpatch cycle <slug> [--path]` | Run full lifecycle in one command |
| `tpatch test <slug> [--path]` | Run project tests, verify criteria |
| `tpatch replay <slug> [--path]` | Replay patch on fresh clone for verification |

### 5. `.tpatch/` Data Model

```
.tpatch/
├── config.yaml
├── FEATURES.md
├── upstream.lock
├── steering/
│   ├── local.md
│   └── upstream.md
├── workflows/
│   └── tessera-patch-generic.md
└── features/
    └── <slug>/
        ├── status.json
        ├── request.md
        ├── analysis.md
        ├── spec.md
        ├── exploration.md
        ├── record.md
        ├── reconciliation/
        │   └── <commit-range>.md
        └── artifacts/
            ├── apply-recipe.json
            ├── recipe-provenance.json
            ├── recipe-stale.json
            ├── recipe-capture-event.json
            ├── recipe-coverage.json
            ├── apply-session.json
            ├── analysis.json
            ├── pre-apply.patch
            ├── post-apply.patch
            ├── reconcile.patch
            ├── reconcile-session.json
            ├── reconcile.md
            ├── manual-validation.md
            ├── resources.json
            └── resource-captures/
                ├── batches/
                │   └── <batch_id>.json
                └── current.json
```

Ephemeral, gitignored control state for resource capture lives outside
the tracked tree, under `.tpatch/local/resource-scratch/<slug>/`: a
persistent zero-length `.lock` file plus one `es_<12hex>/` directory per
in-flight invocation. Nothing captured is ever written there.

Operation candidates use a separate namespace:
`.tpatch/reconcile-candidates/<slug>/<candidate_id>/`. Immutable `candidate.json`
binds the source feature state, immutable commits, input digests, complete effect
map and structural result; `candidate.patch` is the upstream-to-candidate review
diff. Mutable `state.json` records `pending`, `stale`, `rejected` or `accepted`,
separately from the feature lifecycle. `worktree/` is disposable; the audit
metadata and diff survive pruning. `status.json:reconcile.operation_candidate`
points to the pending candidate and survives unrelated reconciles.
`rejected.jsonl` lives at `.tpatch/reconcile-candidates/<slug>/`.
During acceptance the candidate directory also holds `staged/`, `snapshots/`
and `accept-journal.json`; their presence is recovery evidence, not permission
to bypass validation. No artifact persists executable offsets or replay anchors.

#### Recipe generation authority (GH #15; v0.17.0)

`artifacts/post-apply.patch` remains the canonical feature diff.
`apply-recipe.json` is an executable plan, not a replacement for that diff.
Recipe coverage is necessary, not sufficient, for future replay eligibility; it is not cross-base safety.
A warn/exit0 coverage row is not eligibility and never grants replay permission.
GH #13's opt-in operation-replay consumer is specified in §7. It independently
reconstructs eligibility and replay authority; GH #15 coverage alone grants
neither, and neither feature persists replay anchors.
Landing trailers, verification attestation and dependency gates remain
independent. No recipe-schema or landing-trailer change is introduced.

The contract is ADR-036 rev-7 **as amended by ADR-039, ADR-040, ADR-041
and ADR-042**, not the superseded planning wording in isolation.

##### Seven governed producers

Every successful bound write, successful manual recipe checkpoint, or
explicitly contracted same-patch checkpoint owes fresh publication. An
invocation alone is not an event.

| ID | Command/event | Stored `producer` | `capture.mode` and behavior |
|---|---|---|---|
| P1 | `record`; the embedded record step of `land` | `record` | Selected record mode: `working-tree-all`, `staged-index`, `unstaged-worktree`, `committed-range`, `auto-committed-range`, or `explicit-committed-range`. Derives a recipe when authorized and fully representable. `land` adds no producer or second publication; `land --no-record` skips P1. |
| P2 | `feature patch refresh <slug>`; `feature patch fixup <slug> --reason <reason>` | `feature-patch-amend` | `working-tree-all`. Patch writes use non-regenerating autogen. A non-empty capture matching the latest generation still republishes evidence/coverage, without patch, recipe, provenance, generation or state writes. |
| P3 | Resolver: `reconcile --accept <slug>` or `reconcile --resolve --apply <slug>`; operation candidate: `reconcile --accept-candidate <slug>` | `reconcile-accept` | `reconcile`. Resolver acceptance preserves the recipe and republishes even for identical/empty refreshed patch bytes. Operation-candidate acceptance regenerates the complete residual recipe, stages its generation and publishes E then C inside the journaled transaction (§7). |
| P4 | `cycle`'s non-empty patch-capture step | `cycle` | `working-tree-all`. No recipe regeneration here. The earlier implement step is P6; `--skip-execute` or declining subsequent prompts leaves that P6 publication, not an unfulfilled P4 event. |
| P5 | `apply --mode done`'s non-empty patch write | `apply-done` | `working-tree-all`. Preserves the recipe. The state-selected canonical-patch reapply branch writes no bound artifact and owes no P5 publication. |
| P6 | `implement` provider/heuristic recipe writes; `implement --manual` checkpoint | `implement` | `no-capture`, empty selectors, unavailable reference. Publishes incomplete coverage, including when no canonical patch exists. A successful raw undecodable response write also binds its exact bytes and reports `recipe-undecodable`. |
| P7 | `edit <slug> artifacts/apply-recipe.json` or `edit <slug> artifacts/post-apply.patch` when the editor changes bytes | `artifact-edit` | `no-capture`. A durable prior reference is carried only after reconstruction and validation against the frozen prior evidence and unchanged patch; otherwise publication is explicitly incomplete. |

P2 empty capture is **not** its same-patch checkpoint. P4/P5 empty capture,
failed bound writes, failed manual validation, non-bound edits and unchanged
editor results are not events. P7 uses the resolved canonical artifact path:
a same-named feature-root decoy is not bound. A saved change still owes
publication if the editor returns an error. An editor that returns before a
later save cannot cover that save; out-of-band changes are detected at the
next binding read instead.

**Editor failures:** `tpatch edit` returns a non-zero exit when the editor
process fails, even if coverage publication succeeds. It still inspects
bound-artifact changes and attempts coverage publication for changed canonical
recipe/patch bytes before returning the editor error. A non-zero exit does not
imply that saved edits were rolled back. An editor-only failure normally returns
tpatch exit 1, not the editor's exact exit code.

##### Publication and evidence

All seven producers use one shared publication API. The bound-artifact
publication order is recipe (if authorized), provenance (if justified),
generation (if owed), **E → C**. P6 finalizes after its state-mark attempt;
outer orchestration, such as accept's later state update, remains outside
those per-file write guarantees:

- **E**, `artifacts/recipe-capture-event.json`, is independently constructed
  from the immutable observation, exact final patch/recipe inputs, event
  facts and effective parent-created-path exclusions. It binds the exact raw
  C bytes through `coverage_sha256`.
- **C**, `artifacts/recipe-coverage.json`, binds the requested feature,
  readable patch/recipe presence and raw-byte SHA-256s, strict recipe
  decodability, reference and capture descriptors, ordered effects,
  operation assignments, status and exact reasons.

E is atomically replaced **before** the final atomic replacement of C.
Atomicity is per file, **not a cross-file transaction**. Earlier writes may
remain after failure; publication errors propagate as non-zero command
failures, never ordinary success. A retry must re-observe the inputs.
Identical events need not append a patch generation.

E is unkeyed consistency evidence, not authentication, authorship or history.
It is neither a journal nor an append-only event sequence. Coordinated
consistent edits or rollback of the whole local set are not authenticated
or detected as historical rollback. Readers independently load E, C and
bound bytes, reconstruct locally available trees/content and recompute the
proof; labels, stored hashes and JSON decoding alone are not proof.
Originally unobserved sides cannot acquire authority from a later worktree
read. Neither artifact stores source bodies, secrets, timestamps or a
persisted cross-base replay anchor.

**Genuine C absence is uniformly legacy, even if E exists** (including an
orphaned E after interruption). E does not promote missing coverage into
authority or a new legacy failure. With C present, absent, unreadable,
malformed or unpaired E is a binding failure.

##### Complete coverage, origin and reasons

C has `schema_version: 1`, `coverage_status: complete|incomplete`, and
`cross_base_status` as follows:

| Coverage | `cross_base_status` |
|---|---|
| Incomplete | `unsupported` |
| Complete, at least one existing-file write | `consumer-derivation-required` |
| Complete, exclusively explicit-empty-gated creations | `reference-tree-only` |

Under ADR-039, the complete-operation domain is **only `write-file` with a
present, non-null `preimage_hash`**, including `""` as an explicit creation
gate. This is necessary, not sufficient. All ten ADR-036 predicates apply:

1. Readable canonical patch, completely parsed, with at least one effect.
2. Durable `reference.kind: commit`.
3. Readable, strictly decodable recipe owned by the coverage feature.
4. Every normalized patch effect represented exactly once, with no extras.
5. Every recipe operation assigned, with no surplus operations.
6. Repository-safe effect/operation paths; no two operations claim one path.
7. Every effect `represented`, with empty effect and record reason arrays.
8. Required sides observed, with exact modes and hashes for present sides.
9. Full simulation reproduces the observed bytes, existence and supported
   modes, with no unmodeled path or mode changes.
10. Reclassification of that result makes every operation already-present
    without writing a byte.

Append, replacement (even exact-postimage replacement), and ungated writes
are not complete v1 operations: assigned effects carry
`operation-not-reclassifiable`. Multiple `replace-in-file` operations on
one canonical path retain their ordered indexes in incomplete coverage.
Coverage publication and explicit apply reject a repeated combination
of path, search and replacement, even when other edits intervene.
For recipes with two or more replacements, apply preflight resolves all
operation targets and refuses different spellings of a replacement target
(including symbolic and hard links), even without published coverage.
If both targets are absent, case-fold-equivalent resolved paths are
refused before creation. Existing files with distinct identities remain
eligible even when their names differ only by case.
For these groups `apply --mode execute` with bound incomplete coverage
requires one match at each step before writing. This checks the searches,
not a whole-file preimage hash. Duplicate writes, mixed operations on one
target and normalized aliases remain outside this exception. GH #24 owns
any future widening of complete coverage.
Generation with unsupported effects withholds the entire new recipe rather
than emitting a partial one; an existing manual/provider recipe is preserved.
Supported derivation covers regular text additions/modifications, not
deletion, rename, copy, binary, executable, symlink, gitlink or mode-only
effects, unsafe paths, missing observations or excluded parent-created targets.

**D16 is total equality with freshly derived canonical recipe bytes.**
File-set equality, semantic equivalence, a producer label or historical
provenance cannot establish it. Even formatting/key-order differences fail
the comparison. Without explicit successful complete regeneration, differing
manual/provider bytes and their provenance are preserved. With D16 proof,
record can create/repair `recipe-provenance.json` using this run's actual
base and time, including a byte-no-op rerun; already-valid provenance is
preserved. No historical origin is reconstructed.

Successful publication prints `recipe coverage: complete` or
`recipe coverage: incomplete (<sorted, deduplicated reasons>)` on stderr.
The stored record-level `reasons` and per-effect `reason_codes` are exact:

| Scope | Reason codes |
|---|---|
| Canonical patch | `canonical-patch-missing`, `canonical-patch-empty`, `canonical-patch-unparseable` |
| Recipe/reference and event | `recipe-undecodable`, `recipe-owner-mismatch`, `reference-not-durable`, `recipe-stale-marker-present`, `manual-bound-artifact-edit`, `producer-patch-rewrite`, `recipe-not-regenerated` |
| Assignment/simulation, record-level | `operation-surplus`, `simulation-mismatch` |
| Effect capability | `effect-delete-unsupported`, `effect-rename-unsupported`, `effect-copy-unsupported`, `effect-binary-unsupported`, `effect-executable-unsupported`, `effect-mode-only-unsupported`, `effect-symlink-unsupported`, `effect-gitlink-unsupported` |
| Effect safety/availability/assignment | `path-unsafe`, `preimage-unavailable`, `postimage-unavailable`, `parent-created-target-unsupported`, `operation-not-reclassifiable`, `operation-missing` |

`operation-missing` is owed only for an otherwise representable effect,
never for an intentionally excluded effect. Effect dispositions are
`represented`, `mismatch` (the singleton `operation-missing`), `ambiguous`
(unavailable observations), or `unsupported`; availability takes precedence
over capability exclusions. `contextual_hint` is advisory, never permission.

ADR-040 keeps explanation separate from origin: the paired
`producer-patch-rewrite` / `recipe-not-regenerated` reasons apply only when
a patch rewrite leaves a preserved, non-regenerated recipe unable to cover,
simulate and reclassify the patch exactly. A P2 formatting-only D16 mismatch
still preserves the recipe and stale marker, yielding incomplete coverage
with `recipe-stale-marker-present`, **not invented rewrite reasons**.
P2's coverage-only checkpoint adds no rewrite reasons.

##### Verify and doctor

Verify adds `recipe_generation_coverage` without changing the report schema (1.1 at the time; 1.2 since GH #25, 1.3 since GH #25 A1, 1.4 since GH #25 A3, 1.5 for option runs since v0.23.1).
The first matching D13 rung wins:

| Rung | Condition | Row / report implication |
|---|---|---|
| 1 | C unreadable, malformed or unknown-schema/field | Failed `block`: `recipe-coverage-malformed`; verify exit 2. |
| 2 | Owner, readable-presence, raw hash, E pairing or reconstructed reference/proof mismatch | Failed `block`; verify exit 2. Codes: `recipe-coverage-owner-mismatch`, `recipe-coverage-patch-changed`, `recipe-coverage-recipe-changed`, `recipe-coverage-capture-evidence-invalid`, `recipe-coverage-reference-stale`. |
| 3 | Valid, bound incomplete C | Failed `warn`: `recipe-coverage-incomplete`, all sorted reasons and affected paths. |
| 4 | Valid complete C, current `recipe-stale.json` present | Failed `warn`: `recipe-coverage-stale-marker`. |
| 5 | C genuinely absent, regardless of E or old stale marker | Failed `warn`: `recipe-coverage-missing`. |
| 6 | Valid complete C, no current stale marker | Passed `block` row; no failure contribution. |

Warning rows leave verify passed/exit 0 **only absent other failures**.
Missing-coverage legacy features, including pre-v0.17 stale-marker cohorts,
remain verify-green under that condition. Coverage-envelope owner mismatch
is a binding failure; recipe-owner mismatch is instead a stored incomplete
reason reported through rung 3. Surface diagnostic codes are not schema
reasons and must not be inserted into C.

`tpatch doctor --check D10` is read-only, warning-only and never fixes
artifacts, **even with `--fix`**. Missing C is reported there only when both
patch and recipe are readable; malformed/stale/incomplete C is diagnosed.
A regeneration command is offered only after a read-only plan of the
actual default `tpatch record <slug> --regenerate-recipe` establishes a
complete, D16-proven publication and passes its capture, state, collision,
generation, round-trip and publication-path gates. The plan does not guess
a committed range or offer bypass flags. Otherwise the diagnostic is
`recipe-generation-no-truthful-regeneration`, names blockers and calls for
manual patch/capture/state review. A suggestion is not execution or a
guarantee against subsequent filesystem changes.

##### Explicit apply and ordered no-write success

On the ordinary recipe path, D17 is evaluated before recipe execution:

| Order | Condition | Result |
|---|---|---|
| 1 | Malformed C or any binding failure, including invalid E | Named coverage refusal, exit 2, before mutation. |
| 2 | Valid incomplete C binds no readable recipe | `recipe-generation-incomplete`, exit 2; actual read cause retained. |
| 3 | Valid incomplete C binds readable undecodable bytes | Same named refusal, exit 2, including `recipe-undecodable`. |
| 4 | Valid incomplete C binds a decodable recipe | Warn with reasons, then use existing execution gates; no replay permission is inferred. |
| 5 | C absent and recipe absent/unreadable | Existing recipe-load error, exit 1. |
| 6 | C absent and recipe readable | Existing legacy load/execution behavior, including existing parse errors. |
| 7 | Valid complete C | Existing execution gates and stale-provenance warnings remain. |

For orders 2/3, an already-`applied` feature is directed to `verify` and
`status`, not another apply. Other states are directed to review the
canonical patch, then explicitly run `git apply --check <patch>` before
`git apply <patch>` if appropriate. Authoring a complete recipe and running
`tpatch implement <slug> --manual` is an alternative, but that checkpoint
moves the feature to `implementing`, including from `applied`.

**Canonical-patch reapply is separate.** State `unapplied` or a pending
unapplied baseline selects the existing patch branch of execute/done before
coverage recipe preflight. It uses the canonical patch and its existing
safety/materialization checks, not C as a grant. There is no `--reapply`
flag and no `--mode reapply`. Do not change lifecycle state merely to evade
a recipe refusal. `--dry-run` previews recipe operations; it is not a
coverage or future cross-base eligibility check.

ADR-042 preserves initial preimage authorization and operation order.
Exact current postimage may justify **no write**, not fresh write authority:
the relevant ordered prefix must preserve/restore the witness at that
operation's position, and exact bytes and containment are rechecked just
before skipping. Originally authorized writes may execute if the skip
ceases to apply; a postimage-only candidate cannot gain that permission.
Predictable witness invalidation refuses before any operation runs.
Missing expected targets, malformed gates, unreadability and path safety
remain refusals; legacy omitted gates retain their warning and ordinary
writes. Existing supersession severity is audit policy, not a safety proof.
A proved skip reports `[write-file] <path>: already present (exact postimage), no write`
and increments both `Applied` and `Skipped`. This bounded ordered proof
is **not a whole-worktree transaction** or a rollback promise for concurrent
changes or unexpected I/O failures.

### 6. Provider Interface

```go
type Provider interface {
    Check(ctx context.Context, cfg ProviderConfig) (*Health, error)
    Generate(ctx context.Context, cfg ProviderConfig, req GenerateRequest) (string, error)
}
```

**Config** (in `.tpatch/config.yaml`):
```yaml
provider:
  type: openai-compatible
  base_url: http://localhost:4141
  model: gpt-4o
  auth_env: GITHUB_TOKEN    # env var name, NOT the secret
```

**Heuristic fallback**: When no provider is available, generate template-based artifacts. Mark in `status.json` that heuristic mode was used.

**Auto-detection**: On first run, probe copilot-api at localhost:4141.

### 7. Reconciliation — 4-Phase Decision Tree

```
Phase 1: Reverse-Apply Check (fast, free)
    → If patch already present in upstream → UPSTREAMED

Phase 2: Operation-Level Evaluation (deterministic, no LLM)
    → Opt-in: independently validate E1-E15 and classify canonical effects at resolved upstream
    → All already-present → UPSTREAMED only with CG1-CG7; otherwise confirmation gate → BLOCKED
    → Any conflict → nonterminal phase-2 BLOCKED classification; continue phases 3 and 4
    → Mix (present/applicable, at least one applicable) → nonterminal; candidate only after a phase-4 conflict

Phase 3: Provider-Assisted Semantic Check (when Phase 1-2 inconclusive)
    → Send acceptance criteria + upstream diff to LLM
    → upstreamed / still_needed / unclear

Phase 4: Forward-Apply Attempt (safety net)
    → Try git apply on new upstream
    → Clean → REAPPLIED
    → Conflicts → validated operation candidate (STILL-NEEDED), otherwise BLOCKED
```

#### Operation replay candidates (GH #13; v0.18.0)

**Default off.** Set `operation_candidate_enabled: true` directly in
`.tpatch/config.yaml` to opt in; omission or `false` disables derivation.
`tpatch config set` does not expose this key. Gate-off reconciliation retains
the legacy evaluator and confirmation behavior, including demotion of an
unproven operation match. Existing phase-1 and optional phase-1.5 fast paths
still run first.

The opt-in evaluator reads one resolved upstream commit, not live worktree
content. E1-E15 independently validate the strict complete coverage/capture-event
pair, current raw patch/recipe bindings, reconstructed reference/effects, recipe
witnesses, lifecycle/dependency/supersession constraints, single-slug mode and
absence of a resolver shadow. Only `applied` and `blocked` source states qualify.
Multi-slug and `--cumulative-legacy` invocations retain their existing fallback.
Replay derives bounded, unambiguous text insertions and safe regular-file
creations; an unsafe, conflicting, unsupported or ambiguous effect withholds
the whole candidate, never a partial one. Upstream deletions stay deleted.

CG1-CG7 add one confirming authority class beside patch-id and high-confidence
reverse-apply: a typed, invocation-local proof must bind freshly recomputed
E1-E15, every effect present at the immutable upstream, and zero candidate
operations/applicable/conflicting effects. It must agree with the exact single
new phase-2 verdict-bearing entry: `match_origin: upstream`,
`pre_reconcile_presence: present`, and exactly `[upstreamCommit]` in
`upstream_commit_refs`, with the same commit in the proof and entry.
Stored labels, confidence, hashes or replayed evidence cannot mint this proof.
Failure of these confirmation conditions never retires the feature.

Phase 2 holds an applicable derivation in memory; it does not persist a
candidate or suppress phase 3. Provider fallback remains available. A provider
answer or clean phase-4 reapply wins; live conflict markers still block.
Only a phase-4 textual-conflict/exhausted-blocked arm can finalize the fully
validated candidate. `--resolve` suppresses candidate publication and keeps
the resolver path. A pending candidate must first be accepted or rejected before
resolver actions can run. Candidate-ready returns `still_needed` with phase
`phase-2-operation-candidate`, preserving feature State and Notes.

Candidate generation runs structural, full-effect and no-write idempotency
checks, not `test_command`. The immutable ID binds canonical capture-event
identity, raw C/patch/recipe hashes, commits, source state and complete derivation.
Equal inputs reuse the same validated candidate; hashes are integrity bindings,
not authority. `tpatch reconcile review list <slug>` distinguishes verdict-bearing
phase-local observations from supporting diagnostics and the returned outcome.
A candidate-ready invocation records phase-2 `still_needed` and phase-4
`blocked`; those are not contradictory overall verdicts.

#### Review, explicit acceptance and recovery

```text
tpatch reconcile --candidate-diff <slug>
tpatch reconcile --accept-candidate <slug>
tpatch reconcile --reject-candidate <slug>
tpatch reconcile --clear-candidate-rejections <slug>
tpatch reconcile --resume-candidate-recovery <slug>
```

Each terminal takes exactly one slug as its flag value, not as a positional
argument. Only `--path` and `--format human|json` may accompany it; `--help`
still prints help. Other reconcile flags, including another terminal,
`--resolve`, `--apply`, `--allow-dirty` and `--upstream-ref`, are exclusive by
explicit flag presence. There is no candidate auto-accept flag. Resolver
`--accept`, `--reject` and `--shadow-diff` remain separate, not aliases.
Review the candidate diff and intent before explicit acceptance.

Acceptance holds the feature lock then the global worktree-mutation lock
continuously. It rederives authority from immutable objects, rematerializes and
validates the whole candidate, runs configured `test_command` tests there, and
rechecks all bindings afterward. With no test command, acceptance records
structural validation only; configured passing tests record `structural+tests`.
The upstream must be an ancestor of live HEAD, not necessarily equal to it.
Exact bytes, native mode and absence on candidate paths supply compare-and-swap
(CAS) authority at steps 6 and 10; unrelated dirty paths need not be discarded.

The fourteen-step transaction stages the residual patch, regenerated recipe,
provenance, generation and E/C pair before any live write. Snapshots cover every
candidate path and seven feature files: patch, recipe, provenance,
`patch-generations.json`, `recipe-capture-event.json`, `recipe-coverage.json`
and `status.json`, including explicit absence and prior Apply/State.
After a durable journal, step 10 rechecks CAS immediately before writing;
step 11 publishes inputs then E then C last through the shared publisher.
Step 12 agrees the applied base, complete coverage reference and latest generation
on the accepted upstream, marks the feature `applied`, and records acceptance.
The commit marker precedes pruning and pointer cleanup. Absorbed upstream effects
are excluded from the residual. Candidate-only identical-patch generations may
append when normalized base/recipe/capture/upper bindings differ; identical
bindings remain no-op and ordinary producers are unchanged.

This is journaled, rollback-capable, explicitly recoverable acceptance, not
filesystem-wide atomicity or exclusion of external/cross-host writers.
A leading step-10 CAS refusal leaves the foreign edit and unmarked journal
intact, before any live write. Ordinary reconcile and candidate actions refuse
an outstanding journal with `recovery-required`; only
`--resume-candidate-recovery` recovers it. No marker means restore all snapshots,
including absences and prior Apply/State, to pending; a committed marker means
cleanup only, never rollback. Failed rollback retains the journal.
Generation, rejection and acceptance do not rewrite live Git index, refs or
reflogs, commit/rebase history, apply textual patches to the live tree, or copy a
resolver shadow into it.

| Candidate terminal exit | Meaning |
|---|---|
| 0 | Action completed; candidate-ready reconcile itself also exits 0 without accepting. |
| 2 | Usage/arity/format refusal, absent candidate, divergent HEAD, failed CAS/occupied creation, changed bindings or failed configured tests. |
| 3 | State/coexistence/lock/platform/filesystem refusal, recovery required, coverage publication failure or completed acceptance rollback. |
| 1 | Unexpected/internal failure or failed rollback; retained recovery evidence must be inspected. |

### 8. Skill System

**6 harness formats** embedded in the binary, installed by `tpatch init`:

| Harness | Install Location |
|---------|-----------------|
| Claude Code | `.claude/skills/tessera-patch/SKILL.md` |
| GitHub Copilot | `.github/skills/tessera-patch/SKILL.md` |
| Copilot Prompt | `.github/prompts/tessera-patch-apply.prompt.md` |
| Cursor | `.cursor/rules/tessera-patch.mdc` |
| Windsurf | `.windsurfrules` |
| Generic | `.tpatch/workflows/tessera-patch-generic.md` |

**Parity guard**: `assets_test.go` ensures all formats mention current CLI commands.

### 9. Safety

1. `ensureSafeRepoPath()` before any file write outside `.tpatch/`
2. Deterministic apply recipe — generate, review, then execute
3. Secret-by-reference — store env var name, not secret
4. Patch artifact filtering — exclude `.tpatch/`, `.claude/skills/`, `.github/skills/`, `.github/prompts/`, `.cursor/rules/`, plus any registered linked Git worktree nested beneath the repository root (GH #7). Nested-worktree discovery uses `git worktree list --porcelain -z` exclusively and **requires Git 2.36+**; there is no fallback to the ambiguous newline-delimited shape, and any discovery failure refuses the capture.
5. Untracked file capture in patches

### 10. Sources

This spec consolidates decisions from:
- `review/RECOMMENDATIONS.md` §2 (technical decisions)
- `review/RECONCILIATION-REVIEW.md` §7.1 (4-phase reconciliation)
- `gpt/SPEC.md` (CLI contract, data model, provider interface)
- `cc/SPEC.md` (lifecycle phases, steering files, upstream tracking)
- `experimental/SPEC.md` (apply recipe format, safety constraints)

### 11. Success Criteria

The unified implementation passes the reconciliation bug bash:
1. Clone copilot-api at pinned commit, apply two features, simulate upstream update
2. Feature A (model translation fix) correctly identified as UPSTREAMED
3. Feature B (models CLI subcommand) correctly re-applied as STILL-NEEDED
4. Target repo tests pass after reconciliation
5. All 6 skill formats pass the parity regression test
