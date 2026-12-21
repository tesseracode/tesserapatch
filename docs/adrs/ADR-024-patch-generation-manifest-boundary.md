# ADR-024 — Patch generation manifest boundary

**Status**: Accepted · **Amendment (legacy adoption and same-byte binding correction, #20 / #29) ACCEPTED 2026-12-11 (OL-D25)**
**Date**: 2026-05-16 (original) · 2026-12-11 (amendment accepted)

> **Note**: this ADR-024 covers the WP-002 cluster's patch-generation manifest
> boundary (`PRD-feature-patch-identity-metadata`). It is distinct from
> `ADR-025-reconcile-evidence-and-revision-schema`, which covers the WP-003
> reconcile-cluster's evidence/revision schema. The two ADRs are unrelated
> but adjacent in number for historical reasons (see broker's 2026-05-16
> supervisor LOG renumbering decision).

**Source PRD**: [PRD-feature-patch-identity-metadata.md](../prds/PRD-feature-patch-identity-metadata.md) §"Implementation Gate" (lines 41-51), §3, §4, §5, §6, §7, §9
**Related ADRs**: ADR-011 (feature dependency DAG — dependency-snapshot field set inherits from this), ADR-013 (verify freshness overlay — parent-snapshot precedent), ADR-018 (record collision detection — same-bytes-skip semantics), ADR-019 (`tpatch land` trailer schema — patch SHA / recipe SHA relationship to commit trailers)

## Context

`PRD-feature-patch-identity-metadata` (slice 3 of 4 in the
capture-and-metadata foundation cluster) proposes an append-only per-
feature manifest at
`.tpatch/features/<slug>/artifacts/patch-generations.json` so future
identity, dependency, and structural-middle-pass work has a stable
generation-scoped object to reference. PRD §"Implementation Gate"
conditions implementation on a binding ADR that accepts (or revises) six
decisions; §9 leaves two further open questions.

Blast radius is wide. The manifest sits next to `status.json`
(`internal/store/types.go:234` `ApplySummary`) and `claims.json`
(`internal/store/claims.go:290`); its boundary against both must be
explicit. It borrows identity primitives already produced ad-hoc by
`verify` (`internal/store/types.go:191` `VerifyRecord`) and the
the phase-1.5 detector (`PRD-patch-already-upstream-detector` /
`internal/workflow/patch_id_detector.go` + `internal/gitutil/patch_id.go`). The dependency-snapshot field set extends
the ADR-011 `Dependency` struct (`internal/store/types.go:221`) with
parent-version fields that today are not persisted anywhere. And
`tpatch land` trailers (ADR-019) already commit-bind patch/recipe SHAs,
so the manifest must coexist with — not contradict — those trailers.

This ADR is the Wave beta gate. It does not change code, schema, asset
text, or CLI behavior; it locks the shape of the artifact the v0.10.0
Wave beta implementer will produce. All six PRD §"Implementation Gate"
decisions are accepted as written. Both §9 open questions are resolved.
Three additional boundary questions (`kind` enum closure, `refs` block,
schema versioning) are settled to remove ambiguity before code dispatch.

## Decisions

### D1 — Append-only generation manifest as a separate file

Generations live in `artifacts/patch-generations.json`, a per-feature
file outside `status.json`, as a stable JSON object with `version`,
`feature`, `current_generation`, and `generations[]` sorted by
`generation`.

**Decision drivers**.

- **`status.json` is on the hot read path** — `ApplySummary` and
  `Verify *VerifyRecord` (`internal/store/types.go:174,234`) load on
  every command; folding unbounded history into the same document
  inflates every read and forces every existing fixture to be
  regenerated.
- **Separate-file precedent exists** — `claims.json` (alpha-1)
  demonstrated that a co-located feature artifact with its own version
  field, atomic write, and schema validation is a low-cost extension
  of the store (`internal/store/claims.go:290`).

**Alternatives considered**. (a) Embed `generations[]` inside
`status.json` — rejected: bloats every read path and couples lifecycle
truth to audit history. (b) Spread per-generation files under
`artifacts/generations/NNN.json` — rejected: trades one atomic write
for N with no compensating benefit.

**Consequence**. One new path under `.tpatch/features/<slug>/artifacts/`.
`status.json` byte-identity is preserved for repositories that have not
yet recorded a post-PRD generation. Pruning and rotation are deferred.

### D2 — Monotonic `generation` plus content-addressed `generation_id`

Each entry carries both identifiers. `generation` is a 1-based monotonic
integer scoped to the feature (the ordering primitive). `generation_id`
is `"pg_" + first 12 hex chars of SHA-256(canonical JSON of: feature
slug | generation | patch_sha256 | recipe_sha256 | base_commit |
upper.commit | upper.kind | upper.ref | capture.mode |
sorted(capture.pathspecs) | sorted(capture.claim_ids))` — the
equivalence/audit primitive.

**Decision drivers**.

- **Ordering and equivalence are different operations** — equivalence
  must survive prune/rotate; ordering must not collide across
  concurrent records.
- **PRD §4.1 lines 225-229 mandate duality** — same-payload re-capture
  must classify as no-op; same-ID different-payload must refuse rather
  than silently append.

**Alternatives considered**. (a) Monotonic integer only — rejected:
equivalence degrades to field-by-field comparison, the brittle scan
PRD §1 calls out as the current gap. (b) Content-addressed only —
rejected: sorting by hash is meaningless; "previous generation"
becomes O(N).

**Consequence**. Implementers ship a canonical JSON serializer stable
under field-order/platform variation; the same helper backs the
strict-schema reader (D9). Future ADRs that add manifest fields must
state whether each new field enters the `generation_id` hash input.

### D3 — No wall-clock timestamps in the manifest

The manifest contains no `recorded_at`-style fields. Ordering is solely
by `generation`; time-bearing provenance uses Git object identity
(`base_commit`, `upper.commit`).

**Decision drivers**.

- **Determinism is load-bearing** — timestamped artifacts
  (`VerifyRecord.VerifiedAt`, `ApplySummary.*At`) are cordoned from
  byte-identity tests today; generation history is meant to be diffed
  across CI runs.
- **PRD §3 line 204 is explicit** — "no wall-clock timestamps in v1".

**Alternatives considered**. (a) `recorded_at` as `omitempty` for
debugging — rejected: makes the write path non-deterministic. (b)
Logical sequence counter within reconcile session — rejected:
`generation` already serves that role.

**Consequence**. Fixtures use straight byte comparison; `time.Now()`
must not appear in the manifest write path.

### D4 — No historical backfill from `patches/NNN-*.patch` in v1

The first post-PRD `record` creates `generation: 1` from live state.
tpatch does not scan `patches/NNN-*.patch` to reconstruct prior
generations; existing numbered snapshots remain audit-only per
`docs/feature-layout.md`.

**Decision drivers**.

- **Numbered patches lack the metadata for a faithful entry** —
  capture mode, claim IDs, upper-bound `kind`/`ref`/`commit`,
  dependency parent SHAs, and the recipe hash *at that record time*
  are not recoverable from a raw diff. Backfilling with blanks pollutes
  the D2 equivalence primitive.
- **PRD §6 lines 327-330 documents this stance**, conditioning any
  future migration on an audit-guarantee contract that does not yet
  exist.

**Alternatives considered**. (a) Best-effort backfill with empty fields
— rejected: blurs the trustworthy/untrustworthy boundary the manifest
exists to create. (b) Backfill `patch_sha256` and `git_patch_id` only —
rejected: partial schemas force readers to carry per-field "is this
complete?" logic forever.

**Consequence**. Existing repositories see `current_generation: 1`
after their first post-upgrade record. This links to D7's resolution
of PRD §9's first open question.

### D5 — Dependency snapshots pin parent generation and hashes

Each generation's `dependencies[]` entry uses the PRD §4.3 field set:
`slug`, `kind`, `satisfied_by`, optional `satisfied_patch_id`,
`parent_generation`, `parent_patch_sha256`, and `parent_recipe_sha256`
when a parent recipe exists. The live `status.depends_on` (ADR-011 /
`internal/store/types.go:221`) remains the source of truth for the
*current* edge; the snapshot is the *historical* parent version the
child was captured against.

**Decision drivers**.

- **ADR-011 does not version parents** — the `Dependency` struct only
  carries `Slug`, `Kind`, `SatisfiedBy`; a child has no way to express
  "I was captured against parent generation 2, not 3", the gap PRD §1
  lines 105-110 calls out.
- **Snapshot vs. reference is the standard pattern** — `VerifyRecord`
  does the same for the parent's *state literal* (ADR-013); generations
  extend that to parent *identity*.

**Alternatives considered**. (a) Snapshot only `parent_generation` —
rejected: meaningful only relative to a manifest that may be pruned,
malformed, or absent. (b) Extend `Dependency` itself — rejected:
pollutes a live-state struct with historical fields and forces every
existing `status.json` fixture to be regenerated.

**Consequence**. Parent state is frozen at child-record time;
subsequent parent re-records do not retroactively rewrite the
snapshot. Missing parents record empty hashes and zero
`parent_generation`; strict readers must tolerate those documented
zero values.

**Landing consumer (OL-D294).** `land --no-record` reuses an existing
capture, unlike a producer appending a generation. Before a new landing,
compare the selected child's patch and recipe to canonical bytes and
its hard and supersedes rows to the current direct declarations. Compare
pinned parent tuples to recorded parent history only. Do not substitute
live parent bytes, recompute IDs, traverse the graph, promote soft edges
or grant satisfaction from provenance. Missing child history and zero
parent identities remain unknown. A missing pinned parent, malformed
present history or conflicting inputs refuse rather than rewrite history.
ADR-013 D19 still owns the base trailer; replay and coverage are separate.

**Retry boundary (OL-D295).** Reuse is deliberately stricter than
ordinary capture, including with the DAG disabled. Check required raw
row fields before accepting zero parent identities; neither nulls nor
partial tuples stand for missing evidence. Keep the checked child bytes
and absence markers through staging. Compare unfiltered Git object IDs
for those artifacts and intended status in the final alternate index and
again in the commit. A hook can change the latter: report the advanced
HEAD and complete normal publication/recovery without an evidence-driven
rollback or new journal fields. A retry restages current files. Inspect
both staged and current changes before choosing plain land: recipe
creation, edge edits and parent advances can leave an unchanged patch
generation, and same-byte recording is not historical repair.

**Producer clarification (OL-D286).** A genuinely absent manifest is
unknown history, not permission to backfill from a patch or receipt.
A present empty history has no selectable parent. For a new append, use
native validation and strict current-entry selection on the same bytes.
Validate D2 ID spelling, not recomputation (A7), and the selected patch
and nonempty recipe digests as 64 lowercase hex digits. Omitted or empty
recipe is unknown; null is not a digest. Do not compare these historical
assertions to live parent files. This is not a freshness or landing proof.

Record (also embedded in land), refresh and fixup preflight the original
child status and parents on the append branch before the first feature
write. Recheck at append, including candidate staging. Read each evidence
file through held directories with exact names, no link traversal below
the resolved repository root and an 8 MiB per-file cap. Root aliases
remain supported for generation reads. Apply the same limit to the
final encoded manifest before saving or staging. Preserve limit and I/O
causes separately from malformed history. These reads do not lock the
graph or roll back changes made before a late refusal.

Refuse missing or ambiguous child edge input and refuse unusable parent
evidence before staging or saving any generation. The exception is an
explicit `soft` hint (ADR-011): warn via the calling producer's reporting
stream when provided, never directly from staging, and preserve its kind and provenance
with zero identity rather than turning ordering into a gate. Never infer
`hard` satisfaction or effective supersession from a snapshot. D7's
reconcile warning policy remains unchanged. Same-byte skips do not
preflight parent manifests. Before its dependency gate, `land` with
embedded record validates the original child owner and declarations
even when the DAG is disabled or the patch bytes are unchanged.

### D6 — `git patch-id --stable` as the sole persisted patch-id algorithm

The only value ever written to `git_patch_id` in v1 is the output of
`git patch-id --stable`. The marker `git_patch_id_algorithm:
"git-patch-id-stable"` is a required literal; no other value parses
in v1.

**Decision drivers**.

- **The phase-1.5 detector already commits to `--stable`**
  (`PRD-patch-already-upstream-detector`; implementation in
  `internal/workflow/patch_id_detector.go` and
  `internal/gitutil/patch_id.go` invokes `git patch-id --stable`
  directly). A manifest value that could be either mode would silently
  disagree with the detector cache (PRD §5.4).
- **The algorithm marker future-proofs the schema** — a future
  structural-fingerprint ID adds a *new* field; the marker keeps v1
  stable distinguishable from later variants without re-parsing.

**Alternatives considered**. (a) Persist patch-id without the marker —
rejected: the marker is one string per generation. (b) Define a
tpatch-custom patch-id — rejected: duplicates Git tooling and
disagrees with the detector implementation
(`internal/gitutil/patch_id.go`) without compensating gain.

**Consequence**. Implementers reuse the existing `git patch-id --stable`
helper (or centralize one; PRD §7) and reject any manifest whose marker
differs from the v1 literal (see D9).

### D7 — Malformed manifest: `record` refuses, status warns, reconcile distrusts identity fields

Resolves PRD §9's second open question.

- **`record`**: refuses to write a new generation if the existing
  manifest is unparseable, fails schema validation (D9), or has
  internal inconsistencies (`current_generation` not matching the max
  in `generations[]`; duplicate `generation` integers; duplicate
  `generation_id` with differing payload). Non-zero exit with a
  diagnostic pointing at the manifest path. No `--force` repair flag
  ships in v1.
- **Read-only `status`, `list`, `verify`**: warn and continue. The
  manifest is treated as "unknown generation history", not corruption.
- **`reconcile`**: does not trust identity fields from a malformed
  manifest, but reconcile itself proceeds, recomputing from live bytes
  as today.

**Decision drivers**.

- **Asymmetric blast radius** — `record` is the only writer; refusing
  there is the chokepoint that prevents cascading corruption.
  Read-only commands have no write side-effect to protect.
- **PRD §6 lines 333-337 sketches this asymmetry directly**.

**Alternatives considered**. (a) Warn-everywhere — rejected: a `record`
that proceeds against a malformed manifest writes a generation whose
`current_generation` bookkeeping is already broken. (b) Refuse-everywhere
— rejected: blocks `tpatch status` and `tpatch verify` on a manifest
they do not own and cannot repair.

**Consequence**. A single `ValidateManifest` helper returns
`(parsed, nil)` or `(zero, err)`; writers refuse on err, readers warn.
A future ADR may introduce `--force` or a `tpatch patches repair`
surface when operator experience surfaces malformation.

### D8 — `kind` enum closure for v1: only `record` and `reconcile` are writable

The PRD §4.1 enum has six values. v1 ships two writers: `record` (per
PRD §5.1, §5.2) and `reconcile` (per PRD §5.3). The other four
(`amend-refresh`, `amend-fixup`, `import`, `manual-metadata`) are
**reserved-but-unused-in-v1**: readers accept them as valid, no v1
code path emits them.

**Decision drivers**.

- **`amend-*` is gated on `PRD-feature-patch-amend`** (slice 4) and
  its companion ADR; emitting those kinds in v1 would pre-bind that
  future decision.
- **`import` and `manual-metadata` have no producing command today** —
  reserving them is cheap and prevents v2 from breaking v1 readers.

**Alternatives considered**. (a) Ship only `record`; defer `reconcile`
writes — rejected: reconcile is the dominant source of canonical-patch
byte changes on long-lived features (see ADR-017). (b) Ship all six
kinds — rejected: pre-binds `amend-*` and `import` semantics to
whatever Wave beta guesses ahead of their own ADRs.

**Consequence**. Wave beta tests cover `record` and `reconcile`
writers only. Future ADRs add their own writers and supersede this
enum closure by reference.

### D9 — Strict schema validation; `refs` reserved but empty; manifest tracks patch-byte changes only

`version: 1` at the top level. v1 readers validate strictly: unknown
top-level fields, unknown per-generation fields, and unknown values for
closed enums (`kind`, `upper.kind`, `git_patch_id_algorithm`) cause a
parse error and trip D7. The `refs` block exists on every generation
with exactly the four keys `anchors`, `fingerprints`, `relations`,
`vector_manifest`; all four are empty strings in v1 (each future
PRD per PRD §4.4 lands populated values under a `version: 2`
versioned-extension ADR). The manifest tracks **canonical patch byte
changes only** — recipe-only revisions (PRD §5.2) and same-bytes
duplicate records (PRD §5.1, inheriting ADR-018 /
`PRD-record-collision-detection` §3.2) do not append; a separate
metadata-revision history is a future PRD's concern.

**Narrow operator-approved exception (2026-11-03):** GH #13 S8 operation-candidate
acceptance may append through the existing shared appender when identical patch
bytes have different required base, recipe, normalized capture (including
selectors), or upper bindings. An identical complete tuple remains a no-op;
other producers retain their existing skip semantics. Earlier entries remain
byte-for-byte unchanged. See [ADR-051](ADR-051-operation-candidate-acceptance-recovery.md)
for the candidate-only staging boundary and review status.

**Decision drivers**.

- **Strict reads are the cheap path to forward compatibility** —
  PRD §7 line 345 asks for this explicitly; v1 picks refusal.
- **Reserved-but-empty `refs` slots prevent shape churn** — every
  generation already carries the four ref keys, so middle-pass
  producers fill in values rather than mutating the schema shape (and
  the D2 hash input).
- **`version: 1` is the safety net** — v2 with new fields increments
  this integer; v1 refusal on mismatch catches premature cross-version
  mixing.

**Alternatives considered**. (a) Permissive reads — rejected: ignored
fields become silent drift in the D2 equivalence primitive. (b) Omit
`refs` until populated — rejected: forces every future ref-owning PRD
to mutate the schema shape.

**Consequence**. The manifest is written using the **same atomic
`.tmp` + `rename` + fsync pattern as `claims.json`**
(`internal/store/claims.go:290`); no new I/O abstraction is needed.
Strict reads can use Go's `json.Decoder` with `DisallowUnknownFields`
plus explicit enum checks.

## Consequences

Aggregating D1-D9, the Wave beta implementer can rely on:

- one new path under `.tpatch/features/<slug>/artifacts/` written via
  the `claims.json`-style atomic pattern (D1, D9);
- two identifiers per generation, with `generation_id` derived from a
  fixed field set (D2) and `git_patch_id` always
  `git patch-id --stable` (D6);
- no time-source plumbing (D3) and no migration scanner over
  `patches/` (D4);
- a dependency-snapshot shape (D5) that extends — not replaces — the
  ADR-011 `Dependency` struct;
- two writable `kind` values plus four reserved-but-unused (D8);
- strict-schema reads (D9) with the D7 writer-refuses /
  reader-warns / reconcile-distrusts split.

Permanently ruled out without a follow-up ADR: embedding generation
history inside `status.json`; wall-clock timestamps; historical
backfill from `patches/NNN-*.patch`; persisted non-`--stable` patch-id
values; permissive reads in v1; `--force` overrides on malformed-
manifest refusal; recipe-only or same-bytes generation appends.

Deferred to Wave gamma or beyond: `amend-refresh` / `amend-fixup`
writers (`PRD-feature-patch-amend` and companion ADR); `import` and
`manual-metadata` writers; populated
`refs.{anchors,fingerprints,relations,vector_manifest}` (four future
PRDs per PRD §4.4); prune/rotation; recipe-only metadata-revision
history (PRD §5.2); a repair surface for malformed manifests.

## Proposed amendment: legacy adoption and same-byte binding correction (#20 / #29)

**Status**: **Accepted 2026-12-11** by the operator (OL-D25,
`docs/supervisor/LOG.md`) as rev-3 plus the R3-1 fixture rows; the heading
keeps "Proposed" for link stability. Drafted 2026-12-10 from OL research
R19/R20/R29; the first independent review returned APPROVED WITH NOTES
(OL-D11), with supervisor clarifications for R1-1 through R1-10. Rev-2
(2026-12-11) applied the operator's A10 decisions recorded as OL-D16
(`docs/supervisor/LOG.md`), chiefly removing the dependents inventory from
correction identity (Q5). The second independent review returned NEEDS
REVISION (OL-D20, `docs/supervisor/LOG.md`); rev-3, revised 2026-12-11,
resolves its R2-1 to R2-4 with the OL-D16 decisions unchanged. The focused
re-review returned APPROVED WITH NOTES (OL-D24); its one fixture note (R3-1)
is applied in A9. Acceptance makes this section the contract; it authorizes
no writer or reader implementation, which follows #19 (A10 Q1) and needs its
own reviewed implementation.

### A1. Evidence, case split and preserved boundaries

This section proposes a separate identity receipt, not a change to accepted
D1-D9 above. References abbreviated below:
[R19](../state-of-the-art/case-studies/legacy-adoption-2026-12/gh19-manual-recipe-provenance.md),
[R20](../state-of-the-art/case-studies/legacy-adoption-2026-12/gh20-pre-manifest-patch-adoption.md),
[R29](../state-of-the-art/case-studies/legacy-adoption-2026-12/gh29-same-byte-binding-correction.md).
Their measurements were made by the research delegates, **not rerun by this
drafter**. A11 pins inspected current behavior to the synthesis base.

| Case | Mutually exclusive prerequisite | Proposed meaning |
|---|---|---|
| Adoption (#20) | Canonical patch exists; manifest is genuinely absent, not empty, unreadable or malformed | These exact bytes were validated at the recorded candidate base; capture history remains unknown. |
| Correction (#29) | Strictly readable manifest with a selected **current** generation; canonical raw bytes still equal that entry's patch digest | A separately proved prospective recipe/dependency binding; the original entry remains the historical assertion, even when wrong. |

D4 remains binding: no v1 backfill, invented generation 1, new `pg_` IDs,
reserved import writer or edited entries. D7 still governs malformed native
manifests. Ordinary same-byte record/refresh/fixup still append nothing;
that generation no-op is not a promise of zero coverage/status writes [C1-C3].
Different raw patch bytes are a new-capture problem, not correction.
Neither receipt passes V10/R24, changes V7/V8, supplies historical E4/A3
bindings, completes E/C, satisfies a dependency, sets freshness/lifecycle,
or authorizes cross-base replay. ADR-013 D15 and ADR-028 remain unchanged.
No downstream migration, Git rewrite, authenticated origin claim, automatic
repair, recipe rewrite or new verify mode is proposed.

### A2. One family, two payloads, no interchangeable authority

Choose the strict `identity-receipts` family below, relative to each feature:

| Kind (sole discriminator) | Final slot under `artifacts/identity-receipts/` |
|---|---|
| `legacy-patch-adoption` | `legacy-patch-adoption/current.json` |
| `same-byte-binding-correction` | `same-byte-binding-correction/<generation>.json` (positive decimal, no leading zero) |

Slots are derived from validated kind/subject, never accepted as input paths.
One final file is the entire acceptance; there is no mutable current-pointer
file. Reserve `manual-recipe-acceptance` and `legacy-recipe-adoption` **by name
only**: v1 readers/writers of this amendment reject those payloads as
unsupported. Their semantics, V10/D15 baseline, literal gate proof and manual
tightening belong to a **later ADR-013 amendment drafted after A6 lands**.
No recipe slot or transaction is specified here.
Reserving names does not authorize implementation ahead of #19: the
#19-before-#20/#29 implementation order stays (A10 Q1). Later #19 payloads
must fit the accepted v1 envelope or explicitly bump its version.

This combines R19 §5.1's shared envelope with R29 §5's explicit same-byte
scope and subject-generation slot. Reject R20 §5.2's single
`artifacts/patch-adoption.json` plus `case` switch: the path misnames a
correction and obscures per-generation conflicts. Reject R29's separate
`artifacts/binding-corrections/` family and R19's broader
`generation-binding-correction` spelling: duplicate envelope rules and
implied base/history-repair scope. Reject a v2 manifest or a `pg_` alias:
neither receipt represents a capture. These are proposed names, not aliases
for already shipped formats.

### A3. Identity and field truth

Envelope fields are exactly `version: 1`, `validation_version: 1`, `kind`,
`feature`, `object_format`, `payload`, `receipt_id`. Strict decoding rejects
duplicate/unknown/missing keys, unknown versions/enums, trailing JSON,
invalid UTF-8, wrong owner, null-for-typed values and ambiguous subjects.
Use `ir_` plus **64 lowercase hex**:
`SHA256("tpatch.identity-receipt/v1\0" || canonical envelope without receipt_id)`.
This is distinct from 12-hex `pg_`; neither an abbreviation nor a signature.
Canonical encoding uses object keys sorted by UTF-8 byte order, compact
UTF-8 JSON and integer numbers only. Pin Go `encoding/json`'s default string
escaping, including HTML escaping: `"` and `\` are escaped; backspace,
form feed, LF, CR and tab use `\b`, `\f`, `\n`, `\r`, `\t`; other controls
U+0000-U+001F use lowercase `\u00xx`; `<`, `>` and `&` use `\u003c`,
`\u003e`, `\u0026`; U+2028/U+2029 use `\u2028`/`\u2029`. Other scalars
remain UTF-8, with no Unicode normalization or slash escaping. Reject invalid
UTF-8 and unpaired escaped surrogates before any lossy decoding or hashing.
Set arrays are unique and sorted by canonical element bytes; proof/operation
order is preserved. The final file must equal the canonical full envelope
(including `receipt_id`) plus exactly one LF; other encodings are invalid.
Hashing omits `receipt_id` and the LF as specified above.
An identical ID with different canonical payload is a conflict, not a no-op.
Cross-platform byte vectors are an implementation acceptance prerequisite.

Every fact is `{state, value}` with state `derived` or `validated`, or
`{state: "unknown"}` with **no value**. Envelope identifiers are derived.
An old asserted value is a derived observation of an assertion, not a
validated historical fact. Assessments additionally use `candidate`,
`inconsistent`, `unavailable` and `blocking`; those are not accepted receipts.
Absent artifact and unreadable artifact are distinct; only proved absence
can be a validated absence value. An artifact identity contains presence,
raw SHA-256, byte length and permission mode; an absent identity has no hash,
length or mode. Empty-present bytes are never absence.

The identity tuple is the complete envelope above, with exactly these six
payload members (including state tags); no advisory extension bag. The
subject feature is called P below:

| Payload member | Adoption | Correction |
|---|---|---|
| `subject` | Validated manifest absence | Raw manifest SHA-256/length/mode; raw selected-entry SHA-256/length; generation number, original ID, recomputed ID and match/mismatch result |
| `patch` | Derived raw SHA-256/length/mode, stable patch-id with literal `git-patch-id-stable`, normalized-effects digest | Same, independently recomputed; equality with subject entry required |
| `base` | Source enum `status-apply-base`, exact full OID; candidate source observed, commit type/ancestry/forward compatibility validated | Original base/upper assertions retained via manifest binding; full landing and parent-tree OIDs in `proof`; no proposed base/upper edits |
| `bindings` | No recipe or parent authority; recipe-at-capture and dependencies unknown | Old recipe assertion and complete old dependency rows; proposed raw recipe identity or proved absence; complete proposed parent rows; digest of P's own outgoing live `status.depends_on` rows; reviewed-binding-input digest over P's own inputs; reviewed prerequisite-statement digest for substitutions |
| `proof` | Literal `isolated-index-forward-apply/v1`; strict-parse and forward-apply results | `same-byte-binding/v1`; landing/trailer tuple, immutable blob-set digest, per-member baseline OIDs, ordered named checks/results and parent evidence references |
| `unknowns` | Capture mode, pathspecs, claim IDs, upper, recipe-at-capture, parent snapshot, capture time, author | Any unproved original capture selectors/time/author; never infer these from corrected values |

Rev-2 removed rev-1's `dependents` member (A10 Q5); a payload carrying it
has an unknown key and is invalid. Its former content moved as follows:

| Former `dependents` content | Rev-2 location |
|---|---|
| Adoption: unknown historical dependency snapshot | Already carried by `bindings` (dependencies unknown) and `unknowns` (parent snapshot); no replacement field |
| Adoption: cross-feature duplicate-byte inventory | Reviewed local plan, and a fresh A10 Q3 current-admission check for the receipt's lifetime (A4/A5); never persistent bytes |
| Correction: reviewed-binding-input digest | `bindings`, restricted to P's own inputs; any reverse-edge half is dropped |
| Correction: live/historical reverse-edge inventory, transitive dependents, classifications, old/proposed dependent deltas | Reviewed local plan (A4) and recomputed read-time diagnostics (A5) only |

No reverse-edge or dependents inventory, transitive-dependents list,
classification or digest of any of them is part of either receipt's
identity tuple or persistent bytes. Edges live on the child and dependents
are derived by scanning, not persisted [C13], so P's identity no longer
depends on its dependents. A parent's correction referenced by a child's
correction (full `ir_` ID) is part of the **child's** own bindings, never
the parent's.

For correction, the subject reader is deliberately stricter than the native
v1 loader [C1]: tokenize the entire manifest, reject duplicate decoded keys
at every depth (including escaped spellings of the same key), and require
EOF after JSON whitespace following its single top-level value. Duplicate
keys, trailing non-whitespace input or an ambiguous selected entry produce
the correction-specific `subject-ambiguous` refusal, not an invented D7
diagnostic. Native D7/D9/D2 behavior is unchanged. For the unique selected
entry, raw span means the bytes from its opening `{` through its matching
`}`, including internal whitespace but excluding separators and surrounding
whitespace, not reserialized values. Each proposed parent row binds
slug/kind/`satisfied_by`/optional `satisfied_patch_id`, generation/ID, raw
manifest/entry identities, actual patch and recipe identities (including
presence, length and mode), and independently checked landing/proof; optional
parent receipt references use full `ir_` IDs. Old rows retain all soft and
supersedes entries too. Required parent proof cannot be `unknown`.

Exclude timestamps, CLI version, host/account data, local paths and persisted
touched-path lists from both identity and receipt. Artifact roles are closed
enums; paths/effects are rederived from bound bytes, with semantic path/mode
identity committed through the effects/blob-set digests. Unknown pathspecs
are never `[]`. Full raw status/config bytes, captured assessment HEAD and
the dependents and duplicate-byte inventories belong to the reviewed local
plan, not persistent identity: unrelated status updates, HEAD advancement,
dependent changes or a later duplicate must not mint another receipt or
stale an existing one; a duplicate instead fails current adoption admission
(A5). Persistent binding-input digests cover only the artifact identities,
source fields and outgoing edges listed in P's payload (its parent rows
included), never reverse edges, dependents or that transient context.
Keep assessment HEAD separate from historical proof anchors. R19 §5.1 and
R20 §5.2 motivate this split; no hash authenticates a consistently forged story.

### A4. Eligibility and preview

For both cases, preview is read-only and shows old/proposed values, proof
scope, unknowns, blockers, affected dependents and exact prospective write
set before approval. Capture existence/bytes/modes, full status/config/graph
and HEAD under rooted/no-follow reads; recheck under compatible mutation
authority immediately before publication. Refuse unreadable/symlinked or
nonregular artifacts, aliases/escapes, unsafe patch/recipe paths, pending
prepare/candidate/receipt work, unsupported proofs and unapply-baseline/state
gates. No provider, network/lazy fetch or live working-tree capture.
Dirty unrelated product files cannot supply or change evidence.

**Adoption (R20 §5.3):** manifest absence; nonempty canonical patch; strict
effects/path parse **and `git apply --stat` parse**; a defined stable patch-id;
exact `status.apply.base_commit`, full lowercase OID in the repository's
`sha1`/`sha256` format, local commit object and ancestor of captured HEAD.
That field is the only candidate source (A10 Q2); narrative and alternative
range evidence are assessment-only. No abbreviations, revision expressions,
narrative hints, automatic base
search or explicit alternate-base override. Distinguish missing objects,
non-ancestry and unanswerable shallow/partial history. Seed an isolated index
with `git read-tree <base>` and require full
`git apply --cached --check -` on the canonical bytes, without whitespace
relaxation; never touch the real index. Refuse another feature with identical
canonical SHA-256, with no override (A10 Q3); incomplete duplicate inventory
refuses too. The report names both features and the shared hash; recovery
is to remove or re-record one of them, then reassess. This is current
admission, not receipt identity: it is rechecked fresh at every
publication, absent-final resume, identical rerun, assessment and
receipt-dependent decision for the receipt's lifetime (A5); an inventory
change between preview and publication is a stale-plan refusal. Failure
yields an
assessment, not a partial receipt. Thus R20's six compatible candidates are
**four eligible candidates plus two duplicate-byte refusals**, not six
pre-approved adoptions.
Assessments list every independently established blocker; dependent checks
whose prerequisites failed are marked not evaluated, never passed. Population
counts use the primary blocker order: patch parse, base validity, forward
compatibility, duplicate bytes. Nine of R20's candidates have duplicate bytes:
seven also fail compatibility, two are otherwise compatible. The 4/2/17/1
partition below counts each candidate once, not every blocker.

**Correction (R29 §5):** present strictly decoded manifest, unambiguous current
entry and unchanged raw canonical patch; exact subject/recipe bytes and
modes, with recipe schema and requested-owner equality checked first.
Allowed deltas are recipe digest and complete prospective dependency bindings
only. Bind and independently validate a unique usable landing: full reachable
commit, full object-format base/upper OIDs wherever recorded, trailer agreement
with actual raw patch/recipe/base, forward/reverse
patch checks at the appropriate parent/landing trees and recipe/preimage
checks at each appropriate historical baseline. Missing/ambiguous evidence,
unsupported proof or matching trailers with failed execution refuses.
Store check scope; do not describe a postimage shortcut as literal preimage
equality. This is correction proof, not a new D15 baseline contract.

Independently read every proposed parent's artifacts, immutable blobs and
landing; a child's copied snapshot proves nothing. A parent recipe/manifest
disagreement needs an already-final, valid independent correction receipt,
plus fresh raw/landing checks, or refuses. Resolve referenced receipts
acyclically and bottom-up; no pending/conflicting parent can authorize a
child. A-to-B replacement additionally requires a reviewed prerequisite
statement **and** B's proof and current closure validation. `supersedes` alone
is insufficient; live `status.depends_on` must already match the proposal,
with no cycles, missing parents or kind conflicts. Historical A's later
current-content failure remains visible.

Inventory **all features' live reverse edges and every generation's historical
references**, then their transitive dependents, including removed/live-only
edges, into the **reviewed local plan**, never the receipt (A3). Preview
shows each classification; an unreadable or incomplete inventory blocks
publication rather than disappearing, and a new/removed/changed dependent
between preview and publication is a stale-plan refusal. After
publication, inventory changes never make the receipt stale or invalid nor
block post-final cleanup (A6); readers recompute dependents as a separate
diagnostic (A5).
Original generation IDs remain opaque assertions: expose recomputation
disagreement, never reidentify an entry. A recipe-field mismatch such as
R29's synthetic edited-hash control is not automatically eligible; only
independent proof and the allowed delta qualify it. Base/upper remapping
and the known R20 rewrite population are excluded by A7.

### A5. Reader precedence and compatibility

Every receipt-aware read recomputes strict decode, canonical encoding/ID,
subject, raw bindings/modes, source fields, object availability/ancestry and,
for correction, P's own outgoing edges. A recorded proof result is never
itself current validation. Readers keep four result parts separate:

| Result part | Adoption | Correction | Effect |
|---|---|---|---|
| Receipt status | P's own bindings and proof | P's own bindings, parent rows and proof | Only P-owned changes make it `stale`/`invalid`; bytes and ID never change |
| Accepted-at-base audit | Recorded proof scope and base | Recorded proof scope and landing | Immutable history; never current validation or eligibility |
| Current admission (A10 Q3) | Fresh duplicate-byte check: `admissible`; `blocked` naming both features and the hash; `unavailable` (unreadable/incomplete inventory); `unstable` | None | Never stales the receipt; anything but `admissible` denies current adoption eligibility, without override |
| Dependents impact (A10 Q5) | None | Fresh reverse-edge and transitive inventory; `unavailable` when unreadable | Diagnostic only after publication; never stales or gates |

An overall current adoption result of `valid`, a successful identical
acceptance rerun, a publication or absent-final resume, and any decision
using an adoption receipt as authority require a `valid` full recheck
**and** `admissible` admission; otherwise they report or refuse with the
named blocker beside P's separately reported own-proof result. Removing or
re-recording the competing feature, then reassessing, restores eligibility
with the same receipt and ID; no replacement or CAS. The A10 Q5 exemption
covers correction dependents only. Readers use this explicit proof policy:

| Reader group | Proof policy |
|---|---|
| Explicit receipt assessment, publication, identical acceptance rerun and absent-final `prepared` resume | Re-execute adoption forward-apply or all correction landing/patch/recipe/parent proofs in private scratch; only a complete successful recheck may report own-proof `valid`; an overall adoption `valid` or success also needs fresh `admissible` admission. |
| Post-final cleanup of the exact installed final (A6) | Same full recheck of P-owned bindings/proof; admission and dependents are reported but cannot block owned cleanup, and cleanup never reports restored eligibility. |
| Verify annotations, doctor D2/D10, status/list and dependency display | Binding checks only; if they pass, report `proof-not-rechecked`, naming the recorded proof scope/base, not `valid` or a newly validated-at-base result. Adoption displays also name the current admission blocker or `unavailable` and never imply eligibility. Do not allocate a proof index or replay tree. |
| Receipt-authority consumers (a decision that uses a receipt as authority, e.g. a child correction citing its parent's correction) | Full proof recheck (adoption: plus admission); lack of support refuses that decision rather than using recorded success. Pending-barrier and invalid-input refusals need no execution proof. |
| Native readers and writers with no receipt authority, including ADR-051 candidate acceptance and ordinary capture | Preserve their existing algorithms and eligibility; any receipt annotation follows the binding-only policy, never a success shortcut, and is no prerequisite (refusal scope below). |

These policies apply transitively to referenced parent receipts. A failed
binding check reports its actual `invalid`/`stale`/unavailable cause, not
`proof-not-rechecked`. Ordinary verify still runs its own existing proofs;
the binding-only policy concerns the separate receipt annotation only.
Capture receipts, local pending state and (adoption) the duplicate-byte
inventory in one immutable read snapshot; changes during the read produce
`unstable`, never a fresh receipt or admission result.
Unknown/invalid/conflicting/pending evidence is reported with its cause,
never silently treated as absent or replaced by a convenient native source.
Native D7 behavior remains independent. No receipt means existing behavior.

| Reader | Adoption precedence | Correction precedence |
|---|---|---|
| Verify V7/V8/V10, D15/R24 | Annotation only; no anchor, verdict/severity or remediation bypass | Original artifacts/live graph and normal anchors only; old/prospective values separately annotated; no receipt-supplied pass |
| E4, A3 explaining gate, anchored closure | Still legacy generation history; receipt cannot satisfy a hard-edge/own-generation gate | Original historical rows only; prospective B is never proof of old C-to-B capture; live supersession/closure policy unchanged [C6-C7] |
| Verify report/freshness | Separate receipt assessment, not an integrity label | Do not call a prior `VerifyRecord` a correction validation; proposed annotations require report-schema review, not a silent 1.4 shape change. No new freshness input or pass persistence here [C10] |
| Doctor D2 | Keep `patch-generations-missing` drift, `Fixable:false` and doctor exit 1 (A10 Q8); add only a separate adoption annotation with `proof-not-rechecked` when bindings match, or the named failure, plus the current admission result. No downgrade | Raw manifest validation plus separate original/prospective binding diagnostics; no masking D7 with a receipt [C4] |
| Doctor D10 | Existing coverage assessment stays independent | Same; receipt cannot repair C/E or make an infeasible regeneration plan truthful [C4] |
| `doctor --fix` | No selection/adoption/recapture/manifest repair | No correction, graph edit or journal recovery |
| Status/list, text/JSON/DAG | Show recorded acceptance-at-base, unknown capture, `proof-not-rechecked` and the current admission result separately; never imply eligibility | Show original/prospective/receipt status separately, never a new lifecycle or freshness pass |
| Dependency show | Remains legacy parent, no synthesized `parent_generation` | Display live, historical and prospective views with full receipt ID; dependents are recomputed and listed separately, never read from or rewritten into a receipt |
| ADR-026 D5 overlay; apply/reconcile hard/soft gate | Legacy-parent unknown behavior unchanged | Keep the accepted **raw** generation/patch comparison and its hard/soft policy. Add distinct correction diagnostics, not suppression of `parent-generation-stale`; broader recipe/live-edge comparison is deferred [C5] |
| Refresh/fixup/amend/record | Receipt is not a prior generation for fixup; a real first capture may start native history | Preserve original IDs and ordinary same-byte skip; no implicit rebinding. Refuse capture that needs corrected parent authority until a source-reference contract exists |
| Generation loader and snapshots | Never convert receipt into v1; native manifest takes generation precedence | Separate resolver, never merge projected fields into raw loader objects; future snapshots cannot silently copy effective values [C1-C2] |
| Reconcile, later-touch and touched-path readers | Original patch/recipe/manifest sources, not receipt paths | Same; no generation/coverage/replay grant or historical-path replacement [C8] |
| ADR-051 candidate acceptance/recovery | No eligibility shortcut and no A10 Q3 uniqueness gate; its own candidate tuple/proofs decide; a real append supersedes adoption | Freeze receipts and pending state in the read snapshot; only pending receipt work for the slug blocks acceptance; a stale/invalid correction is diagnosed, never consumed or required. No generic correction through candidate staging; a real append deactivates the projection [C9] |
| `land` embedded record | Same as record, not adoption | Same as record, no implicit rebinding |
| `edit` | Receipt slots are not editable artifacts; refuse before invoking an editor | Same; receipt changes require their own accepted publication contract |
| `remove` / `--cascade` | Check the complete removal set before mutation; refuse pending receipt work for any removed slug rather than orphan its journal | Same; removing a referenced parent makes child corrections stale, not repaired or cascaded into rewritten receipts; removing a dependent changes only the parent's dependents diagnostic |
| `next`, `unapply`, `reopen`, `reject` | No receipt authority or new eligibility/lifecycle grant | Same; ordinary state and dependency rules remain in force |

A new native generation leaves adoption as `superseded` audit (never deletes
it); a changed correction subject manifest or selected generation makes its
projection audit-only. A changed P-owned recipe, patch, source field,
outgoing edge, parent binding (including a referenced parent correction) or
proof input produces `stale`; dependents or duplicate-byte inventory changes
never do (a duplicate fails adoption admission instead). Malformed payload
produces `invalid`. A malformed native manifest
never activates adoption. Even inactive receipts are decoded and diagnosed,
not silently discarded. HEAD advancement alone does not change identity;
recompute reachability and current checks, not a new historical acceptance.
Receipt diagnostic failures cannot turn existing verify failures into passes;
until separate report/exit decisions, keep them distinct from V0-V10 results.

**Writer refusal scope.** The amendment adds only three writer refusals:
(1) the pending barrier: pending receipt work or an unresolved A6 conflict
(journal or stage present) for a slug the operation writes or uses as
authority; (2) receipt-slot protection: `edit` and every non-publication
writer refuse to edit or replace a receipt slot (A6 no-replace);
(3) authority refusal: a decision using a receipt as authority (adoption
eligibility, a parent correction cited by a child correction, corrected
parent identity) refuses unless it fully rechecks `valid` (adoption: and
`admissible`), and capture needing corrected parent authority refuses
until a companion source-reference contract exists. A receipt is
*relevant* or *active* to an operation only when that operation needs it
as authority. Unrelated native proof/append paths, including ADR-051
candidate-only append, gain no receipt-validity or uniqueness prerequisite:
they diagnose a retained stale/invalid/conflicting receipt without
consuming, repairing or discarding it, and a coherent native append
supersedes either kind without carrying its authority forward. Any broader
correction-based candidate/writer refusal is deferred to its companion
contract (A10 Q4), not implied by this table.

Older binaries ignore these files and cannot enforce the pending barrier.
Require an explicit minimum receipt-aware release and operational exclusion
of old writers during publication/recovery; no fake compatibility sidecar.
This draft allocates no CLI spelling, release version or verify schema.

### A6. Publication, crash boundary and idempotence

Choose **one self-contained no-replace final file plus bounded local pending
recovery**, for both cases. R20 §5.5's overwrite-rename is insufficient for
competing identities; R29 §5 supplies the stronger conflict requirement.
Borrow ADR-051's closed registry, rooted checks, continuous feature-then-global
holds and explicit recovery discipline, **not** its seven-artifact write set,
candidate marker or permission to replace existing receipts.

Proposed registry: the derived final slot and, under ignored
`.tpatch/local/identity-receipts/<slug>/`, one owned journal and one staged
receipt. Maximum encoded final receipt 1 MiB, self-contained journal 2 MiB;
overflow refuses before final mutation. Journal binds kind/subject/ID, final
bytes/mode, preview context/HEAD and input identities, original final absence
and owned staging/directory identities; no arbitrary path/command fields.
Its phase is `prepared` or `installed`. The initial durable journal is
`prepared`; after checking the installed bytes and inputs and completing
final-file/directory sync, durably advance it to `installed` before cleanup.
Journal updates must themselves be atomic and synchronized under the same
holds; a malformed or partial journal never licenses cleanup or publication.
No status, patch, recipe, manifest, E/C, graph, real index, refs or products
are publication targets. No cross-feature transaction or cascading writes.

Revalidate approval under compatible holds, durably stage and journal, then
install the complete final file with an atomic **destination-must-be-absent**
primitive on the same supported filesystem. Recheck installed bytes and
inputs; synchronize final file and containing directory before success.
The complete final file is the visibility/acceptance point; sync acknowledgement
is a separate durability requirement. A final file with only a matching
journal left is usable **only after full read-time validation**; cleanup
remains explicit. No claim of atomic multi-file visibility or cross-host
exclusion; noncooperating edits remain detectable input drift, not prevented.
Cleanup removes only the owned staged file first, syncs its directory, then
removes the journal and syncs its directory. A missing owned stage with an
intact matching journal is resumable cleanup, not lost ownership proof.

| Crash/failure boundary | Reader and recovery rule |
|---|---|
| Before durable journal/final | No acceptance. Report owned staging residue; explicit rerun may discard only proved-owned prepublication residue and reassess. |
| `prepared` journal present, final absent | Pending, no acceptance. Cannot distinguish a preinstall crash from install followed by external removal before phase acknowledgement. Resume is a publication: require explicit operator reconfirmation of publication intent, identical reviewed context/inputs, a complete dependents inventory and (adoption) fresh `admissible` admission; changed input refuses. Never silently resurrect a receipt. |
| `installed` journal present, final absent | Conflict: final was acknowledged and is now missing. Preserve evidence; no republish/resurrection through resume. |
| Final installed, sync failed or not acknowledged | Return nonzero/uncertain durability, never rollback a possibly committed receipt. Recovery revalidates exact final and completes sync; no claim that power loss preserved it. |
| Durable final, matching journal remains | Post-final cleanup (below): the final receipt is authoritative only within its limited scope; resume does bounded cleanup, not another acceptance. |
| Cleanup stopped after staged-file removal, journal remains | Post-final cleanup: revalidate final and journal; finish synchronization and journal cleanup only. Never require re-publication just because staging is absent. |
| Foreign/different final, malformed/unowned journal, directory replacement; any reviewed-input change before the final, or a P-owned input change after it | Conflict/manual intervention; no overwrite, chmod, implicit rollback or cleanup of foreign evidence. |

**Prepublication resume versus post-final cleanup.** Absent-final
`prepared` resume is a publication (table above). Post-final cleanup
applies only when the slot holds the journal's exact final bytes/mode, the
journal and directories are proved owned, the stage is owned or already
removed, and a fresh full recheck of P-owned bindings/proof passes (either
journal phase). Then a changed or unavailable dependents
inventory, an adoption admission blocker and HEAD/status context unrelated
to P-owned inputs are diagnostics: they cannot prevent owned cleanup or
require republication. The journal's old context stays journal evidence
until cleanup removes it, never a receipt binding. Adoption cleanup reports
its admission result and never claims restored eligibility; safe cleanup
never depends on deleting or reissuing the receipt. Changed final bytes,
unowned or replaced directories/stage, malformed or partial journals, a
missing acknowledged final and true P-owned proof invalidation still refuse
as above. Nothing here grants abandon, rewrite or stale-receipt renewal.

Ordinary readers never recover. A normal rerun encountering pending work
names explicit recovery; unlike ADR-036 D10, it does not repair other files
as a side effect. Changed-input absent-final pending work requires operator
preservation and explicit clearing of proved-owned prepublication evidence
before a new assessment; this slice supplies no automatic abandon or
rollback. After successful cleanup, an identical second invocation is
read-only with the same ID: success only after a `valid` full recheck and,
for adoption, `admissible` admission (A5), otherwise a refusal naming the
blocker. Either way it makes **zero writes to the repository work tree
(including `.tpatch/`) or Git storage (including
private/common Git directories, the real index, objects, refs and logs)**,
including timestamps, modes, locks, staging and journals. Detect this before any
write-producing lock setup, using a stable read snapshot. Recovery cleanup
is explicitly not that no-op case. Private temporary proof indexes/trees
outside those roots are permitted for the full-recheck readers in A5; bind
Git explicitly to that scratch, prohibit lazy fetch and clean it up on exit.
Report cleanup failure, never claim zero filesystem activity. This scoped
meaning also applies to A4's read-only preview. Binding-only readers such as
doctor retain their no-proof-index behavior.

**Platform claim:** none is qualified for this new no-replace protocol by
this ADR. Existing store replacement uses `os.Rename`; ADR-051 has reviewed
sync/ownership primitives, but does not establish this new slot protocol
[C11]. Decided (A10 Q6): Linux/macOS supported local filesystems qualify
first, and only after native failure-injection review of no-replace,
file/directory sync and compatible holds; that qualification is required
before any publication. Windows and any unqualified filesystem remain
assessment-only. Unsupported no-replace/sync/lock semantics refuse, with no
fallback to overwrite-rename, and no unreviewed durability or old-writer
exclusion is claimed.
Candidate no-replace primitives include stdlib `os.Link` followed by removal
of the owned staged link on supporting local filesystems, or platform
exclusive-rename operations. Neither is qualified here. `os.Rename` alone
is not sufficient; platform syscall wrappers or `golang.org/x/sys` would
need explicit review against the locked minimal-dependency policy, not an
implicit new dependency.

### A7. Replacement, subsequent corrections and rewritten history

Decided (A10 Q5): one immutable adoption receipt per feature slot and one
correction per subject generation in the first slice. Same full payload is
a no-op; any competing payload refuses, even if the old receipt is stale.
No latest-timestamp rule, delete-and-retry workflow or implicit replacement.

**Dependents (A10 Q5; resolves R1-2):** proof is separated from the
dependents inventory (A3). Adding a dependent, or re-recording or removing
a child, never stales or invalidates P's correction, with or without a
matching leftover journal (A6 post-final cleanup); preview and read-time
diagnostics show dependents separately. This exemption covers correction
dependents only: adoption duplicate bytes stay a fresh A10 Q3 admission
check (A5). Rationale (OL-D12): dependent-only
graph growth needs a fresh impact assessment, not invalidation of unchanged
proof; otherwise a parent correction that A4 requires for a child correction
becomes an active-evidence dead end with no in-tool renewal. What still
stales a correction is P's own inputs: canonical patch, recipe bytes/mode,
source fields, outgoing live edges or proposed parent rows, a referenced
parent's artifacts or correction, the reviewed prerequisite statement, or
a proof input; a changed subject manifest or selected generation makes it
audit-only (A5). Such staleness has no renewal in this first slice:
ordinary same-byte record cannot renew it and manual deletion is not a
supported escape. This intentionally limited proposal is not an ongoing
rebinding service.

A later adoption replacement must be an explicit compare-and-swap **naming
the old full ID** (R20 Q3) that retains old evidence and proves atomic
CAS/recovery rather than reusing overwrite-rename; it is not authorized
here. No successive correction chains (R29 Q2): combine all desired
correction fields into one reviewed receipt.

R20 §6.2 measured at
`tesseracode/copilot-api@4e4531910a913af52bda2a693a2ea17a437f8035`:
45 `base_commit` and 2 `upper` changes among 47 shared generations, unchanged
IDs, **0/52 IDs recomputing** across the newer manifests; two bases are
abbreviated/revision expressions. These are **out of scope**, assigned
(A10 Q5) to a separate **history-rewrite binding audit and explicit
revalidation** follow-up, never an implicit remap or ordinary same-byte
recipe/parent correction. Old full-OID
objects may be absent or unreachable; structural v1 loading does not prove
ID recomputation or base syntax [C1]. Preserve bytes/IDs and report this
population; do not invent a remap writer, silently expand old bases or
choose a tree-equivalent new commit. Adoption at a rewritten valid status
base still certifies compatibility there, never original provenance.

### A8. Non-adoptable #20 populations and remediation follow-up

R20 §§3.3, 5.6 measured **17 post-image status bases** plus **one corrupt
patch** at both downstream pins. Decided (A10 Q7; Q2 routes the 17 here): a
separate **committed-range recapture without live-tree round-trip**
follow-up, including re-record without `--lenient`: operator-selected lower
bound, immutable range proof against `--to`, retention of historical
`record.md`, explicit coverage/provenance side-effect policy coordinated with
#19. Until accepted, report the range read-only and leave these unsupported
for adoption. The corrupt `effort-model-suffix` additionally requires an
explicit, operator-reviewed byte-changing repair, never adoption; never
append the missing bytes silently.
Only one native `--lenient` re-record was exercised end-to-end in
R20 §3.6; 17 range byte reproductions are not 17 migration runs.

R20 §3.5's disposable-copy experiment measured the D2 hazard: clean refresh
does nothing; dirty refresh replaced the historical patch with an unrelated
README diff and removed that D2 finding. Source confirms live capture and
base-only-if-empty behavior [C3-C4]. Decided (A10 Q7): a separate
coordinated D2 remediation follow-up whose advice says "generation history
unknown; assess canonical bytes and recorded base; refresh captures current
changes and is not adoption".
No unconditional refresh or `--lenient` advice; name an adoption
command only after it ships, retain `Fixable:false`, and distinguish empty
live capture from same-byte comparison. A future guarded/previewed recapture
must be an explicit operator action, never `doctor --fix`.

### A9. Consolidated refusal/result fixtures

**Proposed, not executed.** A = adoption, C = correction, B = both.
This deduplicates R20 §5.7's 28 rows and R29 §5's refusal/result table;
the source column identifies original setups, including the split identity/
decoder row. Every refusal asserts unchanged final inputs or explicit
unusable pending evidence, not merely an exit message.

| Case / source | Setup | Expected result | Reason |
|---|---|---|---|
| A / R20 F1; C / R29 absent | Manifest present for A; absent for C | Wrong-case refusal | Disjoint subjects |
| B / R20 F2; R29 malformed | Malformed/unknown-field manifest | Refuse; retain whatever native D7 diagnostics apply | Not absence or repair input |
| C / R29 malformed; R1-1 | Duplicate keys at any depth (also escaped aliases), trailing non-whitespace input or ambiguous selected entry | `subject-ambiguous`; native D7/D9/D2 unchanged; no receipt | Correction reader is stricter than native decoding |
| A / R20 F3 | Missing/empty canonical despite `has_patch` | `patch-absent`/`patch-empty` | No bytes |
| B / R20 F4 | Truncated hunk accepted by patch-id | `patch-unparseable` | Git-apply parse also required |
| A / R20 F5-F8 | Empty, abbreviated, expression, tree/blob base | Distinct base refusal; never expand | Full commit identity |
| B / R20 F9-F10; R29 objects | Unreachable/missing/shallow/partial proof objects | Distinct unavailable/ancestry diagnostic | No network or alternate-base guess |
| A / R20 F11-F12 | Post-image base; or neither direction applies | Inconsistent, no receipt | Compatibility not proved |
| A / R20 F13 | Cross-feature identical bytes, including G3 | Duplicate-byte refusal naming both features and the shared hash; recovery: remove or re-record one, then reassess; lifetime cases in the R2-1 rows | No ownership inference/override (A10 Q3) |
| B / R20 F14; R29 positive | Fully eligible plan, then identical rerun/HEAD advance | One final receipt, then A6-scoped zero repository/Git-storage writes after full proof recheck (adoption: and fresh `admissible` admission); private scratch cleaned | Identity is not a clock/HEAD |
| B / R20 F15; R29 competing | Different receipt in same slot, even stale/later time | Conflict, preserve evidence | No replacement in first slice |
| B / R20 F16; R29 preview | Patch, recipe, manifest formatting/entry/mode, status/config/HEAD changes after preview | Stale-plan refusal | Exact reviewed context |
| B / R20 F17 | Unrelated dirty product file | Same assessment/receipt as clean | No live capture |
| B / R20 F18 | `doctor --fix` on eligible candidates | No receipt/manifest/patch writes | Explicit acceptance only |
| A / R20 F19 | Clean-tree refresh on candidate | No receipt or invented manifest | Ordinary no-op preserved |
| B / R20 F20; R29 later generation | Bound artifact/source changes after publication; real native append | Stale projection or superseded audit, not reused authority | Read-time binding |
| B / R20 F21; R29 independent failure | Valid receipt plus V7/V8/V10/R24, E4/A3, current-content or E/C failure | Original warning/failure remains | No verification grant |
| B / R20 F22; R29 decoder | Unknown kind/version/field, duplicate keys, trailing JSON, wrong slug | Invalid, no fallback/overwrite | Closed schema |
| B / R29 identity | Same ID, different canonical payload | Conflict | Hash is not permission to ignore bytes |
| B / R20 F23 | Disallowed state/unapply baseline pending | Existing state refusal | Gate parity |
| B / R20 F24; R29 path | Symlink/escape/alias/nonregular/unreadable artifact | Explicit path/read refusal | Rooted no-follow |
| A / R20 F25 | SHA-256 repository with 64-hex vs 40-hex base | Accept syntax only for 64; still run proofs | Object-format aware |
| B / R20 F26; R29 prepublish | Crash before final, with/without durable journal | No acceptance; owned residue or explicit resume | A6, not automatic completion |
| B / R29 postpublish | Crash after durable final with matching journal | Validate final; explicit cleanup only | Single commit point |
| B / R1-7 | Crash after removing owned stage, before removing journal; crash during journal phase update | Recover only proved-owned state in A6 order; partial/invalid journal refuses | Cleanup retains ownership evidence |
| B / R1-7 | Final externally removed with `installed` journal; absent final with `prepared` journal | Installed: conflict, never resurrect; prepared: explicit intent reconfirmation before any resume | Preinstall and postinstall/prephase crash cannot be distinguished |
| B / R29 recovery | Corrupt journal/foreign lock/other pending transaction/unsupported primitive or sync failure | Refuse or explicit uncertain durability; preserve evidence | No overlap or false success |
| A / R20 F27 | Genuine first native capture after adoption | Native gen 1, unedited superseded receipt | Not backfill |
| A / R20 F28 | R20's 24 issue-pin candidates | Primary counts: 4 eligible, 2 duplicate refusals, 17 post-image, 1 corrupt; nine duplicate annotations overall; assessment-only | A4 primary-blocker order, not exclusive blocker sets |
| C / R29 positive | Reviewed A-to-B, B gen 5 proved, C patch unchanged | Prospective view; C gen 1/A gen 3 untouched | No fake product diff |
| C / R29 different bytes | Same patch-id/products, different canonical raw digest | Refuse | Semantic equality insufficient |
| C / R29 recipe | Wrong recipe owner, missing required recipe or changed raw recipe | Refuse before severity lookup | Exact ownership/bytes |
| C / R29 landing | No/multiple landing, stale or malformed trailers | Assessment blocker | No invented landing |
| C / R29 failed proof | Trailer hashes match but historical patch/recipe proof fails | Refuse | Assertion is not compatibility |
| C / R29 copied parent | Parent known only from child's copied hash | Refuse | Independent proof absent |
| C / R29 parent mismatch | Parent recipe disagrees with manifest, no valid correction | Refuse child | No stale-hash laundering |
| C / R29 parent receipt | Pending/conflicting/changed/cyclic parent receipts | Refuse activation/publication | Final independent chain only |
| C / R29 substitution | Supersedes without prerequisite review; or reviewed B with failed proof | Refuse each independently | Attestation is insufficient |
| C / R29 graph | Proposed/live graph differ, cycle, missing parent, kind conflict | Refuse | Receipt cannot edit graph |
| C / R29 inventory | Between preview and publication: new/removed/changed dependent or historical reference; or unreadable/incomplete inventory | Stale-plan refusal; unreadable/incomplete inventory blocks publication | Complete reviewed plan (A4) |
| C / A10 Q5 new dependent | Valid published correction for P; a new child then gains a live edge to P | P's receipt bytes/ID unchanged; full-recheck assessment still `valid`; dependents diagnostic lists the child separately | Dependents are outside identity (A3/A7) |
| C / A10 Q5 child re-record | Same, then an existing child re-records (native append) or is removed | P's receipt bytes/ID unchanged and still `valid` after full recheck; dependents diagnostic shows the change; identical P rerun is the A6 no-op with the same ID | Only P's own inputs stale P |
| C / A10 Q5 unreadable inventory | Same, then a child's status/manifest is unreadable at read time | Dependents diagnostic `unavailable`; P's receipt status from its own bindings | Diagnostic beside, not inside, receipt status |
| A / R2-1 later duplicate | Completed adoption of P, own inputs unchanged; feature Q later acquires identical canonical bytes | P's receipt bytes/ID unchanged, not stale. Full assessment: own proof `valid`, admission `blocked` naming P, Q and the hash, overall not `valid`. Binding-only display: `proof-not-rechecked` plus the blocker. Identical rerun: zero-write refusal naming it. Receipt-dependent writer decision refuses | A10 Q3 is current admission, not identity (A5) |
| A / R2-1 unreadable inventory | Same, but another feature's canonical patch/status is unreadable or the inventory incomplete | Admission `unavailable`; otherwise as the previous row, own proof reported separately | Incomplete inventory refuses (A4) |
| A / R2-1 races | Duplicate appears during the captured read; or between preview and publication | During the read: `unstable`, no fresh `valid` or admission; before publication: stale-plan refusal naming the duplicate, no final | One snapshot; publication rechecks A10 Q3 |
| A / R2-1 recovery | Duplicate present at absent-final `prepared` resume; or at post-final cleanup (stage present or removed); then Q is removed or re-recorded and P reassessed | Resume refuses, no final. Cleanup completes and reports `blocked`, never restored eligibility. After reassessment: same receipt/ID, `admissible`, overall `valid`; no replacement/CAS | Cleanup is not acceptance (A6) |
| A / R2-1 unavailable prepared resume | P has an owned `prepared` journal and no final; another feature's canonical patch/status is unreadable or the duplicate inventory is incomplete | Admission `unavailable`; resume refuses and creates no final. Restoring readability does not waive the exact reviewed-context/input and explicit intent-reconfirmation checks; changed inputs follow A6's preservation and explicit-clearing route before a new assessment | Prepared resume is publication, so Q3 admission is required |
| A / R2-1 unavailable cleanup | P's exact adoption final and matching owned journal remain, with stage present or already removed; another feature's canonical patch/status is unreadable or the duplicate inventory is incomplete; P-owned proof still passes | Own proof `valid`, admission `unavailable`; owned cleanup completes without republication or any claim of restored eligibility. After inventory readability/completeness is restored and reassessment establishes no duplicate, overall `valid` uses the unchanged receipt bytes/ID; no replacement/CAS | Post-final cleanup is not acceptance, even when admission cannot be determined |
| A / R2-1 native control | Native record/refresh/candidate append for P or Q, using no adoption authority, while the duplicate exists | Existing native behavior, no new uniqueness refusal; a native append for P supersedes adoption | A10 Q3 binds adoption only |
| C / R2-2 authority vs native | P's correction retained but `stale`/`invalid` (e.g. P's recipe changed): (a) a child correction citing it, or capture needing corrected parent authority; (b) control: an independently eligible ADR-051 candidate-only append or ordinary record that does not need the receipt | (a) refuses with the named receipt cause; (b) proceeds on its own proofs, receipt diagnosed only, append makes P's projection audit-only. Pending receipt work for the slug still blocks both | Only authority consumers refuse (A5 scope) |
| C / R2-3 journal tail | P's exact correction final installed, matching journal left with stage present or already removed; then a new/re-recorded/removed child, transitive growth, unreadable dependent inventory or unrelated HEAD/status change | Fresh P-owned proof `valid`; dependents diagnostic shows the change or `unavailable`; owned cleanup completes without republication; same receipt bytes/ID | Post-final dependents are diagnostic (A6) |
| B / R2-3 controls | Same tail with changed final bytes/mode, unowned/replaced stage or directory, malformed journal, missing acknowledged final or a P-owned input change | Conflict/manual intervention; evidence preserved; no cleanup, rewrite or renewal | A6 refusals retained |
| B / R29 reader race | Receipt/pending state changes during verify/status inventory | Explicit unstable receipt result, no fresh validation | One read snapshot |
| C / R29 historical misuse | Prospective B offered as historical C-to-B edge | Retain historical explanation refusal | Historical/prospective split |
| B / synthesis | Proposed replacement after rewrite; base/upper remap or non-full v1 base | Refuse, route A7 follow-up | No remap/CAS writer yet |
| C / R29 Q3 | New capture needs corrected parent identity without source-reference support | Refuse that capture | Never serialize untraceable effective hashes |
| B / synthesis | Input/receipt/journal exceeds bounds; competing no-replace publishers | Refuse overflow; one winner, loser no overwrite | Bounded publication |
| B / R1-3 | Same receipt read by explicit assessment vs status/doctor/verify annotations | Full proof required for `valid`; binding-only success is `proof-not-rechecked`, allocates no proof index | Stored proof results are not fresh validation |
| A / R1-4 | Missing manifest plus receipt with matching bindings, no other doctor findings | Retain D2 drift and exit 1 (A10 Q8); separate adoption annotation only | Adoption does not silently green CI |
| B / R1-5 | Edit a receipt; remove/cascade a slug with pending receipt work; remove a referenced parent | Edit and pending removal refuse before mutation; completed parent removal leaves child stale | No side-door overwrite or orphaned journal |
| B / R1-6 | Canonical byte vectors with HTML/control characters, non-ASCII keys, invalid UTF-8, lone surrogates and alternate whitespace/escapes | Identical canonical hashes across platforms; reject invalid or noncanonical final bytes | Exact A3 encoding, not implementation-dependent JSON |

### A10. Consolidated operator questions and autonomous choices

The operator decided each question on 2026-12-10, recorded as OL-D16
(`docs/supervisor/LOG.md`). The operator accepted the amendment with these
decisions on 2026-12-11 (OL-D25), after the focused re-review (OL-D24).

1. **Family, names and sequencing** (R19 Q1; R20 §5.2; R29 §5): one receipt
   family or several, and which issue ships first? Decided 2026-12-10
   (OL-D16): shared A2 envelope, two disjoint payloads, reserve only the
   #19 names; keep the #19-before-#20/#29 implementation order; later
   payloads fit v1 or bump the version. Rejected: separate families, or
   #20/#29 implementation first.
2. **Adoption candidate source** (R20 Q1): which base may adoption name?
   Decided 2026-12-10 (OL-D16): `status.apply.base_commit` only; narrative
   and alternative ranges are assessment-only; the 17 wrong-base
   (post-image) features go to the A8 recapture follow-up. Rejected: a
   narrative, searched or operator-supplied alternate base.
3. **Duplicate bytes** (R20 Q2): may two features share identical canonical
   bytes? Decided 2026-12-10 (OL-D16): refuse, with no override; the report
   names both features and the hash; recovery is to remove or re-record one
   of them; four candidates remain eligible. Rejected: an ownership
   override or inference.
4. **Correction authority and consumers** (R29 Q1/Q3): what may a
   correction drive? Decided 2026-12-10 (OL-D16): prospective diagnostics
   only (doctor, capture/record previews); no verify or historical
   authority; raw D5 preserved; broader consumers deferred to companion
   contracts. Rejected: verify/historical authority or a D5 overlay now.
5. **Dependents, replacement and history** (R20 Q3, §6.2; R29 Q2; R1-2):
   does the dependents inventory bind a correction, and how are receipts
   replaced? Decided 2026-12-10 (OL-D16): separate proof from the
   dependents inventory; receipt identity covers only P's own bytes and
   history; dependents are checked fresh at read time and shown in
   preview/diagnostics; adding or re-recording a child never stales P's
   correction (A3-A5, A7). Immutable first slice: same payload no-op,
   competing payload refuses; a later adoption CAS must name the old full
   ID and retain evidence; no correction chains; separate history-rewrite
   audit, never implicit remap. Rejected: inventory in identity with
   permanent staleness (rev-1), or stale-correction CAS now.
6. **Publication floor** (R19 Q3; R20 §5.5; R29 §5): what may publish, and
   where? Decided 2026-12-10 (OL-D16): A6's bounded journal plus no-replace
   final slot; Linux/macOS local-filesystem qualification first;
   unsupported semantics refuse with no fallback; no unreviewed durability
   or old-writer claims; minimal dependencies. Rejected: overwrite-rename
   fallback or an unqualified platform floor.
7. **Non-adoptable population** (R20 Q4): what happens to the 17 post-image
   and one corrupt feature? Decided 2026-12-10 (OL-D16): A8's separate
   follow-ups (range recapture, including re-record without `--lenient`,
   and D2 remediation); the corrupt patch needs an explicit
   operator-reviewed repair, never adoption. Rejected: adopting or silently
   repairing them.
8. **Doctor D2 verdict** (R1-4): does adoption change D2? Decided 2026-12-10
   (OL-D16): keep the missing-manifest `drift` and doctor exit 1; add a
   separate adoption annotation only; no downgrade. Rejected: a warning
   replacing the drift (exit 1 to 0), which would need its own validity
   policy and PRD-tpatch-doctor/test updates.

**For the later ADR-013 amendment:** R19 Q2 recommends literal gate proof
(including empty-gate absence), not V10's postimage shortcut. R19 §§5.1-5.4
also require D15/R24/report compatibility, announced manual-only tightening,
old-sidecar conflicts and state/receipt/E/C transaction qualification. Their
semantics are deliberately not accepted or specified by this patch amendment.

**Autonomous choices:** current-generation-only correction; `ir_` full hashes;
fixed family slots; 1/2 MiB final/journal bounds; shared bounded recovery;
no new CLI spellings; no added numeric anchored-verifier citations. Rev-2
adds: delete the `dependents` member rather than keep a fixed placeholder;
scope P's live-edge digest to outgoing edges. Rev-2 also treated adoption's
duplicate-byte inventory like correction dependents; OL-D20 rejected that
extension (a review disposition, not an operator decision) because it
bypassed Q3. Rev-3 keeps that inventory outside receipt identity but
restores it as a fresh Q3 admission check (A4/A5), and adds: the four-part
reader result; reading Q4's doctor/preview list as display examples only
(OL-D20); the three-refusal writer scope, deferring broader
correction-based refusals to companion contracts (Q4); and the
prepublication-resume/post-final-cleanup split (A6). The diagnostic-only
projection and no initial replacement are now Q4/Q5 decisions. All are
proposals. No product/downstream command was run for synthesis, rev-2 or
rev-3; only a fresh read-only clone and source/document inspection
supplemented the notes.

### A11. Claims audit (synthesis base)

All current-behavior anchors in this amendment refer to
`24151da99d55a5092271e8dfc461704c247cd580`. Source comparison with the notes'
`57068039` base across `cmd/`, `internal/`, `assets/`, `go.mod` and `go.sum`
changes only the citation-ledger test; production is identical. Rev-2
reconfirmed that `cmd/`, `internal/`, `assets/`, `go.mod`, `go.sum`,
`SPEC.md` and `docs/feature-layout.md` are unchanged from the synthesis base
to the rev-2 base `0202c51e`, so C1-C13 keep that pin; rev-3 reconfirmed
the same at its base `454fd387` (empty diff). Existing ADR
text outside this amendment retains its original historical anchors.
Proposed requirements above are not measurements.

| ID | Inspected current behavior / accepted boundary | Anchor at synthesis base |
|---|---|---|
| C1 | V1 loader rejects unknown fields but its single Decode accepts duplicate keys/trailing input; empty absence; no base syntax or ID recomputation check; dependency rows excluded from `pg_` inputs | `internal/store/patch_generations.go:90-189`, `internal/store/patch_generations.go:254-276` |
| C2 | Ordinary skip precedes recipe/parent capture; parents copied from latest generation, not rehashed files | `internal/workflow/patch_generations.go:88-110`, `internal/workflow/patch_generations.go:233-271` |
| C3 | Refresh live capture, empty skip, P2 same-byte coverage checkpoint, patch replacement and base-only-if-empty | `internal/cli/feature_patch.go:77-159`, `internal/cli/feature_patch.go:190-193` |
| C4 | D2 missing/malformed findings and refresh advice; drift produces doctor exit 1; D10 coverage/plan diagnostics, no binding repair | `internal/workflow/doctor_d2.go:12-57`, `internal/workflow/doctor.go:210-217`, `internal/workflow/doctor_d10.go:10-38` |
| C5 | D5 compares raw stored parent generation/patch, ignoring legacy; live dependency display/add/remove | `internal/workflow/parent_generation_stale.go:24-61`, `internal/cli/feature_deps.go:135-193`, `internal/cli/feature_deps.go:212-275`; `docs/adrs/ADR-026-patch-amendment-policy.md:105-124` |
| C6 | E4 checks original own/hard-parent patch bindings; A3 uses that gate for explaining features | `internal/workflow/verify_overlap.go:386-442`, `internal/workflow/verify_closure_history.go:994-996` |
| C7 | Per-member D15, no live fallback, R24 regeneration; supersession preserves history and hard/soft semantics | `docs/adrs/ADR-013-verify-freshness-overlay.md:780-858`, `internal/workflow/verify_landed.go:1657-1659`; `docs/adrs/ADR-028-supersession-edge-model.md:48-94` |
| C8 | Original touched-path union/fallback, not receipt authority | `internal/workflow/writefile_safety.go:509-537`, `internal/workflow/reconcile_derivation.go:89-131`; `docs/feature-layout.md:122-151` |
| C9 | Candidate-only normalized binding exception and original preservation | `internal/workflow/patch_generations.go:190-229`, `docs/adrs/ADR-051-operation-candidate-acceptance-recovery.md:100-164` |
| C10 | Captured generation inventory/instability; verify hash/state persistence and freshness; report 1.4 | `internal/workflow/verify_landed.go:412-459`, `internal/workflow/verify_landed.go:482-545`, `internal/workflow/verify.go:370-430`, `internal/workflow/verify.go:698-719`, `internal/workflow/labels.go:647-677`; `SPEC.md:362-368` |
| C11 | Store uses overwrite-rename, file sync; S8 has separate journal/marker and native sync contract | `internal/store/store.go:874-918`; `docs/adrs/ADR-051-operation-candidate-acceptance-recovery.md:166-263`, `docs/adrs/ADR-051-operation-candidate-acceptance-recovery.md:323-345` |
| C12 | Coverage recomputes bindings; ordinary publication is per file, recovery by rerun, not receipt protocol | `docs/adrs/ADR-036-recipe-coverage-authority.md:1674-1804`; `docs/feature-layout.md:153-183` |
| C13 | Edges flow child to parent in the child's `status.depends_on` and generation `dependencies` rows; dependents are derived by scanning, not persisted; `deps add` updates the child's status, never the parent's status or manifest, and that save also refreshes the derived `.tpatch/FEATURES.md` index | `internal/store/types.go:219-234`, `internal/store/patch_generations.go:69-77`, `internal/cli/feature_deps.go:171-190`, `internal/cli/feature_deps.go:212-237`, `internal/store/store.go:363-376`, `internal/store/store.go:706-770`, `internal/store/store.go:782-784` |

Evidence classification: R19 §§3.1-3.4 are measured downstream inventories/
artifact reads, §3.5 synthetic; R20 §§3.1-3.7 and §6.2 are measured downstream/
disposable-copy experiments, its pre-v0.8.0/pre-v0.6.3 origin explanation is
**inference from dates**, not a known historical invocation. R29 §§2-3 are
synthetic experiments; its downstream repository remains **not verified**.
R19 §2, R20 §2 and R29 §2 retain exact commands and evidence hashes. This
draft imports those results, not their execution or a migration success claim.

## Open questions deferred

- **Versioned-extension policy for v2**. v1 refuses unknown fields
  (D9); v2 needs an explicit "accept unknown under prefix X" or
  "additive-only" policy. Owned by whichever PRD first needs to
  extend — most likely `PRD-structural-patch-fingerprints` or
  `PRD-structural-anchor-manifest`.
- **Whether a separate metadata-revision history is warranted**. If
  operators turn out to revise recipes frequently without changing
  patch bytes, a future PRD owns that; explicitly out of scope here.
- **Audit guarantees for any future `patches/`-backfill migration**.
  D4 closes v1's door; reopening is owned by a future migration PRD
  that defines best-effort fields and reader guards.

## References

- [PRD-feature-patch-identity-metadata.md](../prds/PRD-feature-patch-identity-metadata.md) §"Implementation Gate", §3, §4, §5, §6, §7, §9
- [PRD-record-collision-detection.md](../prds/PRD-record-collision-detection.md) §3.2 (same-bytes-skip semantics inherited by PRD §5.1)
- [PRD-record-capture-modes.md](../prds/PRD-record-capture-modes.md) (capture-mode field source for the D2 hash input)
- ADR-011 (`Dependency` struct extended by D5)
- ADR-013 (`VerifyRecord` parent-snapshot pattern extended by D5)
- ADR-018 (refuse-with-override pattern referenced by D7)
- ADR-019 (`tpatch land` four-trailer schema coexisting with D6)
- [PRD-patch-already-upstream-detector.md](../prds/PRD-patch-already-upstream-detector.md) (locked `git patch-id --stable` as the project-wide patch-id algorithm; cited by D6)
- `internal/workflow/patch_id_detector.go` (phase-1.5 detector using `git patch-id --stable`; D6 manifest value must match this implementation)
- `internal/gitutil/patch_id.go` (`git patch-id --stable` helper invocation; D6 reuse target)
- `internal/store/types.go:174,191` (`Verify *VerifyRecord` / `VerifyRecord`; hash and parent-snapshot precedents for D2/D5/D6)
- `internal/store/types.go:221` (`Dependency` struct extended by D5)
- `internal/store/types.go:234` (`ApplySummary`; D1 boundary against `status.json`)
- `internal/store/claims.go:290` (`SaveClaims` atomic write pattern reused by D1/D9)
- `docs/feature-layout.md` (`patches/NNN` audit-trail boundary cited by D4)
