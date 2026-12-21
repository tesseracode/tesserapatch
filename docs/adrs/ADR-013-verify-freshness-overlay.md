# ADR-013 — Verify Freshness Overlay

**Status**: Accepted (M15 Wave 3 design — Git-like freshness redesign; PRD: `docs/prds/PRD-verify-freshness.md`) · **Amendment 1 rev-7 (final) ACCEPTED 2026-08-12 (v0.15.1 Wave B / GH #8 — landed-evidence semantics; D8–D19 below)** · **Amendment 2 ACCEPTED 2026-11-06 (GH #25 C1–C2 — read-only overlap assessment; D20–D27 below)** · **Amendment 3 ACCEPTED 2026-11-06 (GH #25 A1 — the current anchor explained by one recorded child; D28–D35 below; shipped in v0.20.0)** · **Amendment 4 ACCEPTED 2026-11-07 (rev-4; GH #26 attestation-preferred anchor selection and the R14 split; D40–D45 below; design review rev-4 APPROVED; slice N1 (D40, D41, D44) implemented 2026-11-11 and approved on code review; its D44 measurement found differences rev-4's pins did not name, so rev-5 (2026-11-11, D44 only) answers them, design review rev-5 APPROVED; N1 shipped in v0.21.0; slice N2 (D42, D43) scheduled and implemented 2026-11-11, approved on code review, shipped in v0.22.0)** · **Amendment 5 ACCEPTED 2026-11-30 at rev-17 (GH #25 A3 — a landed hard parent's postimage explained by recorded linear landings at the historical anchor; D46–D57 below; edge-less explaining landings accepted by the operator 2026-11-29; rev-5 2026-11-30 addresses R4-1–R4-7 under U16-4–U16-8; rev-6 2026-11-30 addresses R5-1–R5-2 under U16-11–U16-12; rev-7 2026-11-30 addresses R6-1–R6-9 under U16-14–U16-18 (admission evidence model AE1–AE9); rev-8 2026-11-30 addresses R7-1–R7-3 under U16-19–U16-22; rev-9 2026-11-30 addresses R8-1–R8-4 under U16-23–U16-26; rev-10 2026-11-30 addresses R9-1–R9-5 under U16-27–U16-31; rev-11 2026-11-30 addresses R10-1–R10-8 under U16-33–U16-39; rev-12 2026-11-30 addresses R11-1–R11-5 under U16-41–U16-45; rev-13 2026-11-30 addresses R12-1–R12-2 under U16-47–U16-49; rev-14 2026-11-30 addresses R13-1–R13-4 under U16-51–U16-54; rev-15 2026-11-30 addresses R14-1, R14-2 and Q2 under U16-56–U16-59; rev-16 2026-11-30 addresses R15-1–R15-7 under U16-61–U16-65; rev-17 2026-11-30 addresses R16-1–R16-4 under U16-67–U16-69; independent design review rev-17 APPROVED WITH NOTES (two LOW notes, R17-1 and R17-2, applied at acceptance under U16-71); implementation started under U16-10; rev-18 2026-12-07 records implementation adjudications U16-97 (A5-T118 release comparator host Git), U16-98 (D49 platform argv encoding) and U16-99 (A5-T141(c) distinct allocation); rev-19 2026-12-07 addresses R18-1–R18-5 under U16-103; independent contract review of rev-19 APPROVED WITH NOTES (three LOW notes, R19-1–R19-3); rev-20 2026-12-07 applies them and the raw seam's `closeObject` rename under U16-107; the operator ratified U16-98 on 2026-12-08 under U16-117, so rev-18 to rev-20 are ACCEPTED; rev-21 2026-12-08 records that acceptance and, under U16-118, lets the GH #17 allowed-failure inventory skip only the duplicate `TestA5Windows`; rev-21 is ACCEPTED under U16-121 after independent review of `59c7a1e8` (APPROVED WITH NOTES))** · **Amendment 6 ACCEPTED 2026-12-10 at rev-1 with supervisor review clarifications (independent review APPROVED WITH NOTES, OL-D13; operator answers Q1 P-b, Q2 recommended ceilings, Q3 refuse, OL-D14); GH #25 A3 options for v0.23.1 — adjustable bounds, a chosen walk start, opt-in `upstream_merged` explaining features; D58–D65 below)** · **Amendment 7 ACCEPTED 2026-12-12 at rev-4 (GH #19 — manual recipe acceptance and historical adoption at a validated base; A7.1–A7.7 below; four independent reviews closed findings 1–13, OL-D52–OL-D58; operator approved Q1–Q3 as proposed, OL-D59; not implemented)**
**Date**: 2026-04-27 (original) · 2026-08-12 (Amendment 1) · 2026-11-06 (Amendment 2) · 2026-11-06 (Amendment 3) · 2026-11-06 (Amendment 4 draft) · 2026-11-07 (Amendment 4 rev-2 to rev-4, accepted) · 2026-11-11 (Amendment 4 rev-5, D44 only) · 2026-11-29 (Amendment 5 draft) · 2026-11-29 (Amendment 5 rev-2 and rev-3) · 2026-11-30 (Amendment 5 rev-4 through rev-17) · 2026-12-07 (Amendment 5 rev-18, implementation adjudications U16-97–U16-99; PROPOSED) · 2026-12-07 (Amendment 5 rev-19, R18-1–R18-5 under U16-103; PROPOSED) · 2026-12-07 (Amendment 5 rev-20, R19-1–R19-3 and the `closeObject` seam rename under U16-107; PROPOSED) · 2026-12-08 (rev-18 to rev-20 ACCEPTED under U16-117) · 2026-12-08 (Amendment 5 rev-21, GH #17 inventory duplicate skip under U16-118; ACCEPTED under U16-121) · 2026-12-10 (Amendment 6 draft, rev-1, PROPOSED) · 2026-12-10 (Amendment 6 review clarifications, OL-D13; ACCEPTED, OL-D14) · 2026-12-12 (Amendment 7 rev-1 to rev-4, PROPOSED; ACCEPTED at rev-4, OL-D59)
**Deciders**: Core (M15 Wave 3 design — second revision after re-review); Amendment 1 — v0.15.1 Wave B planning writer
**Supersedes**: ADR-012 (in full — every D1–D7 either replaced, retained, or dropped; see the supersession map below). The first-revision design (commit `8c3d72e`) extended `FeatureState` with a `tested` value; that approach is abandoned. The re-review of `8c3d72e` (findings F1, F2, F3, F4) is the trigger.
**Related**: ADR-010 (M12 resolver), ADR-011 (feature DAG), ADR-019 (`tpatch land` trailer-block schema — Amendment 1's evidence substrate), ADR-016 (`record` auto-base resolution — owner of `apply.base_commit`), ADR-028 (supersession edge model), ADR-032 (feature-unapply state boundary), `docs/prds/PRD-verify-freshness.md` (successor PRD), `docs/prds/PRD-tpatch-land.md` (Amendment 1 co-amended), `docs/prds/PRD-verify-and-tested-state.md` (superseded predecessor PRD), `docs/dependencies.md`, CHANGELOG v0.6.1, CHANGELOG v0.11.3 (GH #2 fix this amendment must not regress)

## OL-D278/279 clarification to D1, D4 and D5 (proposed, pending review)

The latest record may add optional `failed_check_ids` and `failed_at`
from the final native verdict, not the check array, remediation or history.
On success bind `dependency_digest` to the D17 capture, not a second
disk read. The v1 digest uses JSON keyed by member slug, sorted edge
tuples and artifact fingerprints (see SPEC, Latest native verification
evidence). Do not hash whole statuses: timestamps and verification writes
would invalidate unrelated evidence during `verify --all`. Hash the full
generation manifest rather than trusting its declared digest or inferring
a generation from unchanged patch bytes. This trades some extra stale
labels and closure reads for detecting same-state changes.

Freeze edges as sorted triples of slug, kind and satisfied-by, independent
of future store fields. Bind each member's apply base and native effective
incoming superseder (including stale candidates): otherwise removing a
V10 downgrade could leave an old pass fresh. Compare target and indirect
ancestor state exactly, retaining direct-parent D5 state-or-better.
Apply D5 only on live reads. Capture binds even a pre-apply parent;
unchanged pre-apply remains stale until it advances under D5.
Use native exact directory enumeration and raw owner admission on live
reads. Scan statuses for incoming edges, but fetch only closure artifacts.
Repeated labels can still cost quadratic work on a chain. Defer caching
until measurement; no cross-read cache may substitute for live evidence.

State-only evidence cannot prove even that an edge was not removed.
Keep legacy records readable but derive stale for every unbound pass;
never invent a binding on read. This extends earlier fixed-field decisions
only for the persistence overlay and a detailed human notice, not the
JSON report or verification policy. `binding_unavailable` distinguishes
a new unbound pass from legacy absence without adding a check, advisory,
gate or write authority. HEAD and coverage sidecars remain outside v1.

## Context

v0.6.1 closed M15 Wave 1 + Wave 2 with no new lifecycle states and no new read-only verbs. Wave 3 picks up two backlog items:

- `tpatch verify <slug>` — cheap, machine-checkable health command.
- A persistent answer to "verify last passed against the current world."

The first-revision design (approved on `8c3d72e`) modelled the second item as a new `tested` value on the `FeatureState` enum. An external re-review surfaced two structural problems:

- **F1**: V7/V8 shadow replay ignored the target's hard-parent closure, so verify was structurally meaningless for any non-leaf feature whose parent was locally `applied`.
- **F4**: The design conflated lifecycle (sticky, write-by-explicit-verb) with verification freshness (drift-sensitive). It routed a "parent-state hook" through `LoadFeatureStatus`, a read path, which would have meant a read command silently mutates `.tpatch/`.

The supervisor's binding adjudication: redesign with **Git-like semantics**. Lifecycle is the lifecycle (commits — sticky). Freshness is `git status` for the verify check (derived, read-time). This ADR locks the seven decisions of the rewrite. Operational details (exact JSON shapes, flag set, slice boundaries) live in the PRD; this ADR governs the load-bearing invariants.

ADR-011 (feature DAG) and ADR-010 (provider-assisted resolver) remain **binding context**: this ADR does not amend either, and it explicitly preserves ADR-011 D6 (`Reconcile.Outcome` source-truth guard) and ADR-010 D5 (artifact ownership split).

## Supersession map (relative to ADR-012)

This ADR supersedes ADR-012 in full. The mapping of each prior decision:

| Old decision | Disposition | New decision (this ADR) | Why |
|---|---|---|---|
| **D1** — `tested` as a `FeatureState` enum value (linear forward from `applied`) | **REPLACED** | D1 — verify produces a `Verify` sub-record on `FeatureStatus`; `FeatureState` enum is unchanged | Lifecycle and freshness are separate concerns. Encoding "verify last passed" as a sticky lifecycle state forced read paths to mutate state when parents drifted. The freshness overlay is derived at read time and only the explicit `verify` write verb persists anything. |
| **D2** — `tested` satisfies the hard-dep gate (equivalent to `applied`) | **DROPPED** (question is moot) | D2 — apply gate is pure-lifecycle; satisfaction set remains `{applied, upstream_merged}`; freshness is ignored by the gate | There is no `tested` lifecycle state to satisfy. Freshness is an operator/harness signal, not a gate input. Folding it into the gate would re-introduce the demote-on-read pathology from a different angle. |
| **D3** — producer set: only `verify` writes `tested`; `test` does not; `amend` does not | **REPLACED** (mostly retained) | D3 — `verify` writes the `Verify` sub-record; `amend` invalidates by clearing it; `test` does not write | Same producer-purity intent, but the artefact produced is a freshness record, not a lifecycle transition. `amend` must clear, not preserve, because amend touches recipe/patch hashes. |
| **D4** — `omitempty` round-trip for byte-identical v0.6.1 status.json | **RETAINED** | D4 — the new `Verify` sub-record carries `omitempty` on every nested field; v0.6.1 repos round-trip byte-identical until verify runs once | Backwards-compat invariant unchanged. |
| **D5** — forward/backward state-transition table (`applied → tested`, `tested → applied`, etc.) | **DROPPED** (no transitions to table) | D5 — derived label transitions only: `never-verified` / `verified-fresh` / `verified-stale` / `verify-failed`, recomputed at read time in `ComposeLabels` | No persisted transitions exist under the freshness model. Demotion is replaced by derived staleness; the derivation function is the new D5. |
| **D6** — source-truth alignment: `tested` lives in `status.json`, never inferred from `artifacts/reconcile-session.json` | **RETAINED** | D6 — the `Verify` sub-record lives in `status.json`; never inferred from artifacts | Reuses ADR-011 D6 verbatim. ADR-010 D5 source-truth guard binding. |
| **D7** — verify is read-only on the working tree; uses shadow workspace for apply-simulation | **RETAINED + EXTENDED** | D7 — verify is read-only on the working tree; shadow simulation now includes hard-parent topological closure replay before applying the target's recipe (F1 fix) | Without the closure replay, V7/V8 false-fail any non-leaf feature whose parent is locally `applied`. The closure is a verify-only construct; no other code path replays parent recipes into shadows. |

## Findings the redesign addresses

- **F1** (CRITICAL): V7/V8 shadow replay now includes the hard-parent topological closure. Spelled out in this ADR's D7 + the successor PRD §3.4.3.
- **F4** (CRITICAL): Lifecycle and freshness fully separated. The "parent-state hook" of the prior design is replaced by pure read-time label derivation in `ComposeLabels`. No read path mutates `.tpatch/`.
- **F2** (HIGH, CURRENT.md drift): the old idle CURRENT.md invented a `Tested *TestedRecord` field. Resolved: the new field is `Verify` (a freshness sub-record), explicitly locked in this ADR's D1.
- **F3** (MEDIUM, Slice A drift): the old idle CURRENT.md pulled `--all`, `--shadow`, and skill-anchor regen into Slice A. The successor PRD's slicing reaffirms Slice A as just the cobra shell + V0–V2 + freshness writer skeleton.

---

## Decision

### D1. Verify produces a freshness overlay; lifecycle stays untouched

`tpatch verify <slug>` writes a new sub-record on `FeatureStatus`:

```go
type FeatureStatus struct {
    // … existing fields unchanged …
    Verify *VerifyRecord `json:"verify,omitempty"`
}

type VerifyRecord struct {
    VerifiedAt          time.Time
    Passed              bool
    CheckResults        []VerifyCheckResult
    RecipeHashAtVerify  string
    PatchHashAtVerify   string
    ParentSnapshot      map[string]FeatureState
}
```

The `FeatureState` enum (`internal/store/types.go:9–19`) is **unchanged**. There is no `StateTested`, no new lifecycle value, no new state-write site outside the existing `apply` / `amend` / `reconcile` paths.

**Why A (chosen) — freshness overlay + lifecycle untouched.**

- Mirrors the Git mental model: lifecycle states are commits, freshness is `git status`. Operators already know this distinction.
- Reads stay reads. The label-recomputation loop that derives `verified-fresh` vs `verified-stale` runs in `composeLabelsFromStatus` (`internal/workflow/labels.go:143`) — a pure function over `(child, parents[])` — and writes nothing. F4 is structurally precluded.
- Backwards compat is automatic at the schema level: `Verify *VerifyRecord` with `omitempty` round-trips byte-identical for v0.6.1 fixtures (no `tested` field populated → field omitted).
- Drift detection is free: `recipe_hash_at_verify` + `patch_hash_at_verify` + `parent_snapshot` are exactly the inputs the verify run leaned on. If any drift, the next `ComposeLabels` call derives `verified-stale` without touching disk.

**Why B (rejected) — `StateTested` as a `FeatureState` enum value.**

- This was the first-revision design. Rejected on F4 grounds: conflates two orthogonal axes (lifecycle progress vs verification freshness). Forces every gate consumer to reason about a state whose semantics include "and the world hasn't moved since I last asserted this," which is not a property of any other lifecycle state.
- Demote-on-read problem: keeping a `tested` state correct under upstream drift requires either (a) writes from a read path (rejected by F4) or (b) every reader treating `tested` as "maybe-tested" (which makes the state useless).
- Apply gate becomes ambiguous: does `tested` satisfy hard deps? Either answer creates surprise. Direction A (yes) means a child applied at T1 against `tested` parent finds the parent demoted to `applied` at T2 with no operator action. Direction B (no) makes a strictly stronger state count as weaker, which is UX-hostile. Both directions were extensively argued in the first revision; F4 dissolves the question by removing the state.

**Why C (rejected) — `Verify` as a top-level file under `.tpatch/<slug>/verify/`.**

- Adds a new artifact lifecycle for no benefit. The freshness record is small (sub-1KB typical), tightly bound to `FeatureStatus` (read together by `LoadFeatureStatus`), and never the source of truth for a derived decision other than label composition. A separate file would mean two reads, two writes, two consistency invariants.
- ADR-010 D5 + ADR-011 D6 explicitly establish `status.json` as the canonical source for derived decisions. Adding a sibling artifact for verify-specific data fights that invariant.

**Decision: A (freshness overlay).**

### D2. Apply gate stays pure-lifecycle

At the pre-amendment baseline, `workflow.CheckDependencyGate` accepted hard
parents in `{applied, upstream_merged}`. The freshness overlay does not extend
the satisfaction set or become a gate input. Wave C's separately disclosed
`active`-totality change now admits `active` at
`internal/workflow/dependency_gate.go:97-98`.

**Why A (chosen) — gate ignores freshness.**

- Lifecycle gates govern persistence; freshness governs harness composition. This is the Git-like answer: `git checkout` doesn't ask `git status` whether the working tree is clean before allowing the checkout (with `--force`); the user composes the two checks at the harness level.
- Avoids the demote-on-read problem from a different angle: if the gate consulted freshness, a child applied at T1 against a `verified-fresh` parent could find its parent's freshness flipped to `verified-stale` at T2 with no operator action. The retroactive change to gate satisfaction would be invisible to `apply` callers — the same kind of hidden state the F4 redesign exists to preclude.
- Implementation is zero lines: the gate is unchanged, the original "extend `case StateApplied:` with `case StateTested:`" diff from the first revision is dropped entirely.
- The harness composition pattern `tpatch verify parent && tpatch apply child` keeps working at the harness level: the harness reads `verified-fresh` from `tpatch status --json` and decides whether to re-run verify before composing. The CLI does not enforce.

**Why B (rejected) — gate accepts `applied + verified-fresh` as a stronger form.**

- Re-creates the F4 problem. Freshness is read-time-derived; a parent's `verified-fresh` label can flip to `verified-stale` between T1 (child apply) and T2 (the operator re-checks), and neither side has any way to detect the transition without re-running both verify and apply.
- The "stronger" framing is misleading: `verified-fresh` is **dynamically** stronger than `applied` (more checks have passed) but **structurally** the same (same lifecycle position). Gate semantics should be structural, not dynamic.

**Decision: A (gate ignores freshness).**

The first-revision framing — "does `tested` satisfy hard deps?" — is now obsolete. There is no `tested` state to satisfy. The PRD §3.4.6 documents the collapse explicitly so future readers understand the shift.

### D3. `verify` is the unique writer of the freshness record; `amend` invalidates it

Producer set:

- `tpatch verify <slug>` writes the full `Verify` record (`VerifiedAt`, `Passed`, `CheckResults`, hashes, `ParentSnapshot`).
- `tpatch amend <slug>` (recipe-touching) **invalidates** the existing record by setting `Verify.Passed = false` and bumping no other field. Rationale: an amend that rewrites `apply-recipe.json` or `artifacts/post-apply.patch` causes `recipe_hash_at_verify` / `patch_hash_at_verify` to drift, so the next `ComposeLabels` would derive `verified-stale` regardless. We clear `Passed` proactively to make the invalidation visible at write time (operator inspecting `status.json` immediately after amend sees `passed: false`).
- `tpatch amend <slug>` (intent-only — `request.md` / `spec.md` only) leaves `Verify` untouched.
- `tpatch test`, `tpatch apply`, `tpatch reconcile` do **not** write or invalidate `Verify`. (Reconcile's recipe/patch rewrites cause hash drift naturally; the next `ComposeLabels` derives `verified-stale` without an explicit clear.)

**Why verify-only.**

- The freshness record is a machine-checkable claim. `tpatch test` runs a user-configurable `Config.TestCommand` whose contract on side effects is loose; conflating "user's tests passed" with "tpatch's invariants hold" produces false greens.
- A manual flip (`amend --notes "I promise this is verified"`) is rejected for the same reason. Harnesses cannot trust hand-written claims.
- Implicit `verify` after every `apply` inflates apply latency for a benefit the harness can opt into via `apply && verify`.

**Future-work expansion**: if a real harness need surfaces for `tpatch test` to also be a producer (e.g., "verify + tests-green = double-fresh"), revisit in `feat-tested-state-test-producer`. Out of Wave 3.

**Cost**: one new verb to learn, one extra hook on the `amend` write path.

### D4. Backwards-compatibility contract — byte-identical round-trip for v0.6.1 repos

A v0.6.1 repo that never runs `verify` must round-trip every `status.json` byte-identically through v0.6.2 read/write paths. Locked by:

- The `FeatureStatus` schema gains exactly one field: `Verify *VerifyRecord` with `json:"verify,omitempty"`. A `nil` pointer is omitted from JSON output entirely; the v0.6.1 byte-stream is unchanged.
- `FeatureState` enum is unchanged (this ADR explicitly does not extend it). `ReconcileSummary` and `Config` are unchanged.
- The `ReconcileLabel` vocabulary gains four values (`never-verified`, `verified-fresh`, `verified-stale`, `verify-failed`), but labels are **derived at read time** and never persisted to `status.json`. A v0.6.1 round-trip never emits any of the new label strings.

Enforced by a regression fixture: `TestUpgradeFromV0_6_1_NoVerify_BehavesIdentically` — load v0.6.1 fixture, run every v0.6.1 command except `verify`, diff `.tpatch/` against v0.6.1 expected output, fail on any byte difference.

**Cost**: any future change that touches `FeatureStatus` field set must include this regression fixture in its acceptance criteria.

### D5. Derived freshness labels — read-time computation, no persisted transitions

Four labels are added to `ReconcileLabel`. They are **derived** every time `ComposeLabels` (`internal/workflow/labels.go:89`) runs, from the freshness record + the current DAG snapshot. **No persisted state transitions.** The lifecycle never moves as a result of label derivation.

**Derivation function** (input: `FeatureStatus` for the child + `LoadFeatureStatus` for each hard parent; output: exactly one of the four labels):

```
if child.Verify == nil:
    return "never-verified"
if child.Verify.Passed == false:
    return "verify-failed"
// child.Verify.Passed == true; check freshness
if child.Verify.RecipeHashAtVerify != sha256(read(child/apply-recipe.json)):
    return "verified-stale"
if child.Verify.PatchHashAtVerify != sha256(read(child/artifacts/post-apply.patch)):
    return "verified-stale"
for (parent_slug, snapshot_state) in child.Verify.ParentSnapshot:
    parent_now := LoadFeatureStatus(parent_slug).State
    if not satisfies_state_or_better(parent_now, snapshot_state):
        return "verified-stale"
return "verified-fresh"
```

**`satisfies_state_or_better`** rules:

- `applied` snapshot is satisfied by current `applied` or `upstream_merged` (both satisfy the apply gate; the structural guarantee verify leaned on is preserved).
- `upstream_merged` snapshot is satisfied only by current `upstream_merged` (terminal-by-design; transition out is a manual-edit anomaly).
- Pre-apply snapshots (`requested` / `analyzed` / `defined` / `implementing`) are satisfied by current `applied` or `upstream_merged` (the parent has only become more healthy).
- `blocked` / `reconciling` / `reconciling-shadow` snapshots are satisfied only by themselves; any transition invalidates freshness.

**Transitions** (all derived, all read-time, none persisted):

| From label | To label | Trigger |
|------------|----------|---------|
| `never-verified` | `verified-fresh` | `tpatch verify` PASS |
| `never-verified` | `verify-failed` | `tpatch verify` FAIL |
| `verified-fresh` | `verified-stale` | recipe hash drift, patch hash drift, or parent state drift |
| `verified-fresh` | `verify-failed` | next `tpatch verify` FAIL |
| `verified-fresh` | `verified-fresh` | `tpatch verify` PASS again (record overwritten) |
| `verified-stale` | `verified-fresh` | `tpatch verify` PASS (with current world recorded) |
| `verified-stale` | `verify-failed` | `tpatch verify` FAIL |
| `verify-failed` | `verified-fresh` | `tpatch verify` PASS (with current world recorded) |
| `verify-failed` | `verify-failed` | `tpatch verify` FAIL again (record overwritten) |

Note that none of these "transitions" are observed at the `status.json` level except by the `tpatch verify` rewrites; the `verified-fresh ↔ verified-stale` flip in particular happens purely at read time.

The four labels compose orthogonally with M14.3 labels (`waiting-on-parent`, `blocked-by-parent`, `stale-parent-applied`). A child can carry any subset; rendering is `[m143-label, freshness-label]` in `tpatch status --dag`.

**Why this approach over a persisted state machine.**

- The first-revision state machine had to handle the "world moved" case via the parent-state hook, which (under any sound interpretation) required writes from a read path. The freshness overlay sidesteps this entirely.
- Read-time derivation is bounded by O(hard-parents) per `ComposeLabels` call — same cost as the existing M14.3 derivation. No new hot path.

### D6. Source-truth alignment with ADR-011 D6 / ADR-010 D5

The `Verify` sub-record lives in `status.json`; **never inferred from any other artifact**. Reusing ADR-011 D6 wording verbatim:

> Authoritative source for derived reconcile decisions: read `status.Reconcile.Outcome` via `store.LoadFeatureStatus` — never read `artifacts/reconcile-session.json` for DAG decisions. The session artifact is an audit record of one RunReconcile invocation; status.json is the source of current truth post-accept (see ADR-010 D5).

Applied to verify:

- `tpatch verify` reads `status.Reconcile.Outcome` (in V9 of the check list) — **never** `artifacts/reconcile-session.json` or `artifacts/resolution-session.json`.
- The freshness derivation reads `parent.State` via `store.LoadFeatureStatus` — never any reconcile artifact.
- The freshness record is written only to `status.json`. There is no `verify-session.json`, no new file in `artifacts/`, no new entry in `patches/`. Pass/fail per check is in the `--json` report on stdout; the persisted record is the `Verify` sub-record alone.

Enforced by an adversarial test: the verify implementation must not import or read `artifacts/reconcile-session.json` or `artifacts/resolution-session.json` at any code path; any reference in `internal/workflow/verify.go` is a test failure.

### D7. Verify is read-only on the working tree; closure-replay is the only side effect, in the shadow

Verify mutates **only** `status.json` (the `Verify` sub-record). Apply-simulation runs inside an existing `gitutil.CreateShadow` worktree (`internal/gitutil/shadow.go:56`) rooted at the upstream baseline; the shadow is pruned via `defer PruneShadow(...)` before verify exits, regardless of pass/fail.

**Closure-replay is the F1-mandated structural correction.** Before applying the target's recipe in the shadow, verify replays the target's hard-parent topological closure into the shadow, in order. Without this, V7/V8 are structurally meaningless for any non-leaf feature whose parents are locally `applied`: the shadow's baseline is the upstream tip, which does not contain the parent's changes; the target's recipe will fail to apply (op targets reference parent-created files; the patch references parent-modified hunks).

**Algorithm summary** (full spec in PRD §3.4.3):

1. Compute the hard-parent closure (only `DependencyKindHard` edges, transitively).
2. Order via `store.TopologicalOrder` (`internal/store/dag.go:107`) over the hard-only sub-DAG.
3. Skip parents in `upstream_merged` (their changes are already on the baseline).
4. Replay parents in `applied` — load each parent's `apply-recipe.json` and execute its ops in the shadow.
5. **Fail-fast** on first parent in any other state, or on first replay failure: verify aborts the V7/V8 phase, writes `Verify.Passed = false`, and emits `failed_at: "parent-replay"` with the failing parent slug in the JSON output.
6. Apply the target's recipe (V7); then, **per GH #2 / v0.11.3**, reset the shadow to the recorded closure-replayed baseline tree (`resetShadowToTree`, `internal/workflow/verify.go:952-960`) before `git apply --check`ing the target's `post-apply.patch` (V8), so recipe and patch are validated **independently against the same baseline** rather than double-applied. *(Amended: the original D7 text said "against the same shadow" — that predates the GH #2 reset and is superseded.)*
7. Prune.

**Per-slug shadow lock.** Verify and reconcile both write to `.tpatch/shadow/<slug>-<timestamp>/`. To prevent two concurrent writers, `verify` refuses when the lifecycle state is `reconciling` / `reconciling-shadow`. Per-slug only: verify on slug A while reconcile runs on slug B is allowed.

**Why closure replay is verify-only.** No other code path replays parent closures into shadows. `apply` works against the live tree (parents already applied locally). `reconcile` works against the upstream baseline + the target's own recipe (parents are out of band, by design — see ADR-010 D2). The closure-replay primitive lives in `internal/workflow/verify.go` only. If a future feature needs the same primitive, an ADR amendment factors it out.

**Cost.** O(closure size) shadow operations per verify. Bounded by DAG depth × per-recipe replay cost; comparable to a phase-2 reconcile op-replay pass per parent. Well within the cheap-budget for typical 1–3-deep DAGs.

> **Amended 2026-08-12 by Amendment 1 rev-7 (GH #8).** D7's machinery is
> retained in full — one shadow, topological replay, first-failure fail-fast,
> deferred prune, and the GH #2 reset between the recipe and the patch check.
> Amendment 1 refines three things.
>
> (a) The shadow's **root commit** becomes anchor-dependent: it stays `HEAD`
> for a feature with no landing evidence and becomes the **replay-anchor**
> commit's single parent tree in landed mode, where that anchor is chosen by
> collecting **every** qualifying candidate and comparing normalized change
> identities before selection (D9/D14/D18).
> `gitutil.CreateShadow` already accepts an arbitrary commit-ish, so this is a
> parameter change, not a new mechanism.
>
> (b) Step 3 of the algorithm above generalises to "skip members whose content
> is already present on the anchor", decided by the **non-mutating patch
> ladder** of D12/D13 — never by recipe replay and never by whole-file byte
> equality. `upstream_merged` is one case, a landed member is another, and an
> unattributed already-present member is a third. Each landed member resolves
> **its own** anchor (D14/D15), so a parent is never judged against a tree that
> already contains its own postimage.
>
> (c) A second, read-only **current-HEAD** assertion is added for landed
> features and folded into V8 (D11/D12). It allocates **no shadow** and reads
> **neither the working tree nor the real index**: it seeds a temporary index
> from the tree under test (`GIT_INDEX_FILE` + `git read-tree`) and runs
> `git apply --check --reverse --cached`, removing the temp index on every
> exit path. D7's read-only guarantee is therefore strengthened, not
> weakened — measured in A1.1 E23/E24.


## Consequences

**Positive**

- `FeatureState` enum stays single-axis-lifecycle. Every gate consumer reads `state` and gets a structurally meaningful answer.
- Read paths stay reads. F4-class problems are structurally precluded by routing freshness derivation through `composeLabelsFromStatus`.
- Closure replay makes V7/V8 structurally meaningful for non-leaf features. Verify is a useful tool across the entire DAG, not just leaves.
- Apply gate is zero-diff vs v0.6.1 — no behavioural change for existing users.
- D6 source-truth guard preserves ADR-011 D6 / ADR-010 D5 invariants.
- `omitempty` on the new `Verify` field gives byte-identical round-trip until first verify.

**Negative / accepted trade-offs**

- The `FeatureStatus` schema gains a field. Downstream JSON consumers that hard-code v0.6.1 schema-shape need to handle the omitempty case once first verify runs in any feature. CHANGELOG callout.
- Closure replay cost on deep DAGs scales with depth × per-recipe cost. Mitigated by harness pattern (verify parents first; rely on `verified-fresh` labels).
- Two simultaneous label systems (M14.3 + freshness) for `ComposeLabels` consumers to handle. Mitigated by orthogonal composition rules (PRD §3.5).
- Operator confusion: "I ran verify but the lifecycle state didn't change." Mitigated by skill bullet + CHANGELOG copy explaining the freshness-vs-lifecycle distinction.

**Neutral**

- `tpatch test` integration deferred (D3 future-work expansion).
- `tpatch verify --all` deferred to Slice D.
- `--fresh-branch` explicitly out of scope (PRD §0.3).
- Recipe-op JSON schema unchanged. Verify tolerates deletions in shadow replay the same way recipe autogen does.

## Alternatives considered

1. **`StateTested` as a `FeatureState` enum value** — rejected per D1. Conflates lifecycle with freshness; routes mutation through read paths to remain correct under drift.
2. **`Verify` as a top-level file under `.tpatch/<slug>/verify/`** — rejected per D1. Adds artifact lifecycle for no benefit; fights ADR-010 D5 / ADR-011 D6.
3. **Apply gate accepts `applied + verified-fresh` as a stronger form** — rejected per D2. Re-creates the demote-on-read problem at the gate level.
4. **Manual flip via `amend --state tested`** — rejected per D3. No `tested` state exists; the freshness record is machine-checkable only.
5. **Implicit `verify` after every `apply`** — rejected per D3. Inflates apply latency for a benefit the harness can opt into.
6. **`tpatch test` as a producer of the freshness record** — deferred to `feat-tested-state-test-producer`. Conflates user-test-suite-pass with tpatch-invariants-hold.
7. **A new `verify-session.json` artifact** — rejected per D6/D7. Verify writes only `status.json`.
8. **V9 (`reconcile_outcome_consistent`) as block severity** — left as PRD Q1; default warn.
9. **`--shadow` flag on verify** — rejected. V7/V8 already gate shadow allocation on recipe/patch presence.
10. **`--fresh-branch` flag on verify** — out of scope.
11. **Closure replay as a shared helper** — rejected. No other code path needs it; keeping it inside `internal/workflow/verify.go` avoids over-factoring.
12. **Skip-and-continue on parent-replay failure** — rejected per PRD §3.4.3. Skipping makes the V7 result meaningless (target's recipe applied against partial baseline).

## References

- `docs/prds/PRD-verify-freshness.md` — operational detail (second revision)
- `docs/adrs/ADR-011-feature-dependencies.md` — feature DAG contract; this ADR preserves D3 (composable labels), D6 (source-truth guard), D9 (config gate)
- `docs/adrs/ADR-010-provider-conflict-resolver.md` — shadow worktree contract (D2), artifact ownership split (D5)
- `docs/dependencies.md` — user-facing dep reference; will gain a one-paragraph cross-link to verify in Slice D
- CHANGELOG v0.6.1 → "Out of scope for v0.6.1" — names verify and tested as the two deferred items this PRD addresses
- `internal/store/types.go:91` — `FeatureStatus` struct (D1 field-add site)
- `internal/store/types.go:50–60` — `ReconcileLabel` vocabulary (D5 extension site)
- `internal/store/store.go:232` — `LoadFeatureStatus` (D6 source-truth read site; D5 derivation input)
- `internal/store/store.go:210-236` — `ListFeatures`, the silent-skip helper
  D17 rejects (skip at `:226`)
- `internal/store/store.go:238-245` — `FeatureEntry` (D17)
- `internal/store/store.go:274-348` — `ListFeatureEntries`, slug-sorted at
  `:343-345`, workspace-corruption error at `:295-306` (D17)
- `internal/store/dag.go:107` — `TopologicalOrder` (D7 closure-replay ordering)
- `internal/store/validation.go:38–44, 101–108` — `satisfiedBySHA` regex + `gitutil.IsAncestor` reachability (V5 reuse)
- `internal/workflow/dependency_gate.go:42` — `CheckDependencyGate` entry
  (D2 anchor; freshness remains absent from the gate)
- `internal/workflow/labels.go:89` — `ComposeLabels` (D5 derivation site)
- `internal/workflow/labels.go:143` — `composeLabelsFromStatus` (D5 pure-function host; freshness derivation lives here)
- `internal/workflow/created_by_gate.go:57` — `checkCreatedByGate` (V3 reuse)
- `internal/gitutil/shadow.go:56` — `CreateShadow` (D7 reuse)
- `internal/gitutil/gitutil.go:828` — `IsAncestor` (V5 reuse; anchor re-validated 2026-08-12 during Amendment 1 — the pre-amendment `:680` citation had drifted)

---
# Amendment 1 (2026-08-12, **rev-7 — final**) — Landed-evidence semantics — v0.15.1 Wave B / GH #8

**Status of this amendment**: proposed **rev-7 (final)**, AWAITING REVIEW. The decision set is **D8–D19** and is closed — no decision is added after D19. Binding on the
Wave C implementation once accepted. Adds D8–D19. **No prior decision D1–D7 is
reversed**; D7 is *extended* (anchor-dependent shadow root, plus an
index-isolated worktree-free assertion that allocates no shadow).

**Issue**: <https://github.com/tesseracode/tesserapatch/issues/8>
**Co-amended**: `docs/prds/PRD-verify-freshness.md` §3.6 / §4.3.6–4.3.9 / §7.1;
`docs/prds/PRD-tpatch-land.md` §3.8 / §6.2.

**Revision history.**

- **rev-0** — omitted V10; judged a landed feature only at `HEAD` with
  byte-exact post-state predicates.
- **rev-1** — restored the eleven-check schema and dual anchors, but ran the
  current assertion against the **working tree**, left the `-C0` hardening
  optional, let an unavailable historical anchor degrade to skip-and-pass,
  reused byte equality and a circular reference to replay in parent
  arbitration, and derived later-touch from byte differences.
- **rev-2** — closed those eight, but left nine residuals: stop-at-first anchor
  selection, parent V10 evaluated at a baseline that may already contain the
  parent's postimage, a snapshot that omitted later-feature metadata,
  overlapping empty/absent patch states, `land` able to emit an invalid
  `Tpatch-Base-Commit`, shallow history misclassified as root topology, anchor
  qualification borrowing the *reverse* ladder, raw duplicate comparison
  rejecting healthy cherry-picks, and Q15 ignoring the shipped recipe
  provenance.
- **rev-3** — closed those nine, but wrote an invalid parent-tree revision
  (`C^{tree}^`), built the inventory on `ListFeatures` (which silently drops
  unreadable features), promised "mutating nothing" for a land refusal that
  cannot keep it, qualified anchors at default context (which can dead-end its
  own remediation), left hunk positions in the duplicate identity (rejecting
  healthy cherry-picks), and allowed lazy promisor fetches during an
  offline-by-construction command.
- **rev-7 (this revision)** — one-line guard fix: §7.1.2 **G5** gains a narrow
  exemption (`derived|--show-object-format|would reject|rejects|fails this row`)
  so the pattern stops flagging the correct affirmative anti-hardcode sentences
  in land rule 18 and AC-LD5 / AC-LD19, while an affirmative "is 40 lowercase
  hex" claim still trips it; **G3**'s class widens to `rev-[0-6]`. No decision,
  row count or citation changed.
- **rev-6 (superseded)** — totality sweep: V10 restored to the main §3.1 check
  table with the GH #2 shadow-reset semantics, the amendment's exact
  (non-neutral) `land` scope stated in all five places, absence-is-never-a-
  mismatch propagated into the producer rules, and the mechanical **AC-L135 /
  §7.1.2** documentation guard added.
- **rev-5 (superseded)** — final contract cleanup: the effective Git floor
  becomes **2.36** (D17) because `GIT_NO_LAZY_FETCH` is mandatory; artifact
  presence short-circuits **before** classification so `exact`/`stale` are
  reachable only from `present-nonempty` and the unreachable
  `exact + absent/empty` arbitration rows are removed (D10/D13); Mode A's
  no-mutation promise is scoped around the mandatory `recoverLand` step (D19);
  the real-filtered-remote partial-clone behaviour is marked a **Wave C
  acceptance gate** rather than a claimed fact (D16); and all authoritative
  prose, labels and acceptance rows are swept for parity.
- **rev-4** — corrected all eight rev-3 findings: `C^` syntax (D14/E43),
  `ListFeatureEntries` inventory (D17), `land` validation split by invocation
  mode (D19), `-C1` forward qualification (D14/E44), hunk-position
  normalization (D18/E45–E46), `GIT_NO_LAZY_FETCH=1` on every object command
  (D11/D16/E47), preflight-before-parent-count ordering (D16), and reconciled
  acceptance rows.

- **rev-3 (superseded)** — closed all nine rev-2 residuals. Anchor candidates are
  **collected exhaustively and qualified by forward apply** (D14); duplicate
  comparison uses a **normalized zero-context change identity** (D18); each
  landed member gets its **own** V10 baseline and unlanded members use
  **`RecipeProvenance.BaseCommit`**, resolving Q15 (D15); the snapshot is a
  **full repository metadata inventory** (D17); patch presence is a **closed
  three-state precedence** (D10); `land` **refuses** an invalid base commit
  (D19); shallow and partial histories get **their own states** (D16); and the
  base-commit hex length is **derived from the repository object format**
  (D10).

## A1.0 Context — what GH #8 actually is

`tpatch land` (v0.8.0, ADR-019) commits the feature into reachable Git history
while intentionally leaving `status.apply.base_commit` unchanged
(`docs/prds/PRD-tpatch-land.md` §3.6; `internal/cli/land.go:394`). `verify`
allocates its V7/V8 shadow from **current HEAD**
(`internal/workflow/verify_anchored.go:439-464`), so after `land` the baseline
already contains the feature.

Measured with the real CLI at `13a885c`; every run reported `checks=11` — the
shipped set is **V0–V10** (`internal/workflow/verify.go:49-70`), V10 appended
last (`internal/workflow/verify.go:313`):

| Target recipe op kind | pre-land V7/V8 | post-land V7 | post-land V8 |
|---|---|---|---|
| `write-file`      | PASS / PASS | **PASS — false green** (`internal/workflow/verify.go:1003-1007`) | **FAIL — false red** |
| `replace-in-file` | PASS / PASS | **FAIL — false red** (`internal/workflow/verify.go:1008-1018`) | SKIP |
| `append-file`     | PASS / PASS | **PASS — false green, shadow double-appended** (`internal/workflow/verify.go:1019-1025`) | **FAIL — false red** |

The defect is not V8-only, and the same double-apply hazard applies to a landed
hard parent (`internal/workflow/verify_anchored.go:621-756`).

## A1.1 Empirical basis (read-only probes, git 2.55.0 / macOS, scratch removed)

E1–E33 were measured for rev-0…rev-2 and still hold; rev-3 added E34–E42 and rev-4 added E43–E47. The index is **E1–E47**, contiguous, and is closed for this amendment.

| # | Observation | Consequence |
|---|---|---|
| E1 | `git apply --check --reverse` succeeds at any tree containing equivalent content, including one produced by an unrelated actor. | Reverse-apply is a materialization signal only, never ownership proof. (D10) |
| E2 | `git log --grep '^Tpatch-Feature: <slug>$'` matches a commit whose prose body quotes that line; `%(trailers:…)` returns empty for it. | `--grep` is a prefilter; see E31. (D10) |
| E3 | Git parses trailers only from the last paragraph; a `--amend` appending prose empties `%(trailers:…)` while raw `%B` keeps the line. | Trailer loss is `malformed`, and only the raw message can classify it. (D10) |
| E4 | `--grep '^Tpatch-Feature: my-slug$'` does not match `my-slug-extended`. | Exact-value slug matching. (D10) |
| E5 | `cherry-pick`/`rebase` copy the trailer block verbatim; SHA and parent change; `Tpatch-Base-Commit` may become unreachable. | Evidence keys on trailer values, never the landing SHA or parent identity. (D10/D14) |
| E6 | A single commit can carry several `Tpatch-Feature` values. | Cardinality must be decided. (D10) |
| E7 | `git revert` of a landing does not copy trailers; the landing stays reachable with the content gone. | Reachability ≠ materialization. (D12) |
| E8 | One `git log -z --format=…` yields SHA, `%P`, raw `%B` and all four parsed trailers. | One enumeration per run. (D17) |
| E9 | A landing merged from a side branch is reachable only through the non-first parent. | Full-graph reachability, never `--first-parent`. (D10) |
| E10 | `RecipeFromPatch` emits `{type,path,content}` — **no `preimage_hash`** (`internal/workflow/recipe_autogen.go:114-118`). | Autogenerated recipes take the ADR-029 D4 legacy path. (D15) |
| E11 | With a genuine `preimage_hash`, V10 fails for an `applied`, un-landed feature: `expected preimage sha256:5fb14…, observed sha256:fa6dd8…`. | V10's live-tree reference is wrong for any applied feature. (D15 — now resolved by provenance, E42.) |
| E12 | Same for `preimage_hash: ""` (new-file): after apply the file exists ⇒ `new-file collision`. | Both preimage shapes break post-apply. (D15) |
| E13 | `checkWriteFilePreimage` reads from `repoRoot` — the live working tree (`internal/workflow/writefile_safety.go:108-112`). | V10 must be re-anchored. (D15) |
| E14 | Exhaustive enumeration, alphabet `{a,b,X}`: the rev-0 `replace-in-file` round-trip predicate gave **204 false reds and 15 933 false greens** across 56 784 decided cases. | The rev-0 predicate is unsound in both directions. |
| E15 | The existential-inverse predicate over **every** occurrence of `R` gave **0 false reds and 0 false greens** over the same 52 416 decided cases, with 4 368 undecidable (`R == ""` or `S == ""`). | Sound on the enumerated domain; retained for diagnostics. (D18 note) |
| E16 | Go: `strings.Replace("abc","","Z",1) == "Zabc"`; `strings.Contains(x,"") == true`. | `search == ""` degenerate; `replace == ""` cannot attest. |
| E17 | Duplicate trailers are observable but ambiguous: two `Tpatch-Patch-SHA` lines yield `aaaa,bbbb`. | Strict cardinality is mandatory. (D10) |
| E18 | Git trailer keys are **case-insensitive**: `tpatch-feature:` is returned by `%(trailers:key=Tpatch-Feature,valueonly)`. | The reader inherits it; the contract states it. (D10) |
| E19 | `readRecipeSHA` returns `none` on a read error **and** on `strings.TrimSpace(...) == ""` (`internal/cli/land.go:1034-1043`). | `none` covers absent **and** whitespace-only recipes. (D10) |
| E20 | Pre-land the real CLI reported `checks=11` on every run, `write_file_preimage_fresh` last. | Eleven checks. (D8) |
| E21 | A landed hard parent + an unlanded applied child passes today only because the parent's `write-file` replay is an idempotent no-op. | Parent arbitration must not rely on op-kind luck. (D13) |
| E22 | Forward apply fails at HEAD while reverse succeeds; forward succeeds at `status.apply.base_commit`. | GH #8 is baseline anchoring. (A1.0) |
| E23 | **A dirty worktree produces a false red**: with the feature reverted in the worktree only, `git apply --check --reverse` FAILS while `GIT_INDEX_FILE=<tmp> git read-tree HEAD` + `--cached` succeeds. | Anchor C must never read the worktree. (D11) |
| E24 | A temp index under `$(git rev-parse --git-dir)` leaves the real index and worktree byte-identical and is invisible to `git status`; one inside the working tree appears as an untracked entry. | Placement and cleanup rules. (D11) |
| E25 | `GIT_INDEX_FILE=<tmp> git read-tree <arbitrary-tree>` + `git apply --cached` probes any tree with zero worktree or real-index mutation. | Tree probing without a checkout. (D14) |
| E26 | Hardened ladder over trees (`C3`/`C0`/`(0/0)`-count): pristine `OK/OK/0`; landing parent `FAIL/FAIL/0`; 10 lines prepended `OK/OK/0`; unrelated edit far away `OK/OK/0`; edit **2 lines** away `FAIL/OK/0`; edit **1 line** away `FAIL/OK/1`; partial revert of hunk 1, of hunk 2, of hunk 3, of hunks 1+3 all `FAIL/FAIL/0`; full revert `FAIL/FAIL/0`; degenerate whole-file hunk + header/footer `FAIL/OK/0`; **revert-in-place + identical text pasted at EOF `FAIL/OK/1`**; patched file deleted `FAIL/FAIL/0`. | The `(0/0)` count is the discriminator. (D12) |
| E27 | **Retraction.** rev-1's "fails at every level" generalisation is withdrawn; only the E26 triples are claimed. | No generalised language. (D12) |
| E28 | Randomized 220-tree corpus, hardened rule: **0 false greens over 69 postimage-absent trees**, **26 false reds over 151 present trees**, each carrying exactly one `(0/0)`. | Hardening sound by measurement; cost quantified. (D12) |
| E29 | The **unhardened** rule leaked **2 false greens over the same 69 absent trees**. | Q14 cannot be optional. (D12) |
| E30 | After a re-record + re-land, the newest landing's parent tree **already materializes** the canonical patch while the earlier landing's parent does not. | Attestation ≠ replay anchor. (D14) |
| E31 | A prose quotation and an amend-destroyed trailer block both yield an empty parsed value with the raw line still present; nothing separates them. | Both are `malformed`; the prose false red is accepted. (D10) |
| E32 | `git log --topo-order --reverse -z --format='%H%x1f%P%x1f…%x1f%B'` emits oldest-first records with parent count, all four trailers and the raw body in one invocation; `rev-list` cannot emit `%B`. | One `git log`, no `rev-list`. (D17) |
| E33 | A root landing has **0** parents and `git read-tree <root>^` fails with `fatal: Not a valid object name`; a merge landing has **2** and its trailer parses normally. | Topology classification. (D16) |
| **E34** | **Forward vs reverse at a candidate parent.** At `L^` (clean pre-landing tree): `git apply --check --cached` **OK**, `--reverse --cached` **FAIL**. At `L` itself: forward **FAIL**, reverse **OK**. | Qualification asks *"does the patch apply here"* — the **forward** question. The reverse ladder answers the inverted question and is the wrong instrument for anchor selection. (D14) |
| **E35** | **Correction to a rev-3 draft claim.** A candidate parent carrying unrelated drift within the patch's context window does **not** forward-qualify (`forward FAIL`). Forward apply is context-sensitive like any `git apply`. | The contract claims only that forward apply is the *right question*, never that it is immune to context. Such a candidate is honestly disqualified. (D14) |
| **E36** | **Normalization is necessary and sufficient.** Same logical change on two branches with different preimage blobs: raw `-U3` hashes **differ**; `-U0` alone still **differs** (index lines); `-U0` with `^index ` lines removed is **EQUAL**. Observed index lines: `index 58b8997..c3badef 100644` vs `index ed24a75..1b142d1 100644`. | `--unified=0` **and** stripping `^index ` are both required. (D18) |
| **E37** | `-U0 --binary --no-renames` with `^index ` stripped **preserves** `old mode`/`new mode` (4 lines), `GIT binary patch` (1), and the `new file mode` / `deleted file mode` rename split (2). | Normalization does not erase mode, binary or rename semantics. (D18) |
| **E38** | **Shallow boundary is indistinguishable from a root by `%P` alone.** In a `--depth 2` clone the boundary commit reports `parents_in_%P = 0`, exactly like a real root, and `git log` marks it `(grafted)`. The discriminators are `git rev-parse --is-shallow-repository == true` and the boundary SHA appearing in `.git/shallow`; a full repository has no `.git/shallow` file. | rev-2's "0 parents ⇒ root ⇒ `unsupported-topology`" **misclassifies** shallow history with the wrong remediation. (D16) |
| **E39** | `git read-tree <boundary>^` in a shallow clone fails with `fatal: Not a valid object name`, the same error text as a true root. | The error alone cannot classify; the preflight must. (D16) |
| **E40** | **Partial (blobless) clone**: `--is-shallow-repository` is `false`, `remote.origin.promisor` is `true`, `remote.origin.partialclonefilter` is `blob:none`, commits and trees are local and `read-tree HEAD` succeeds; blobs are fetched lazily, so content operations may require the network. | Partial clones are usable but can fail offline; that failure is `history-incomplete`, not `unsupported-topology`. (D16) |
| **E41** | **Object format determines hex length.** `git rev-parse --show-object-format` returns `sha1` with 40-hex commit ids, and a repository created with `--object-format=sha256` returns `sha256` with **64**-hex ids. | The `Tpatch-Base-Commit` length rule must be **derived**, not hardcoded to 40. (D10/D19) |
| **E43** | **`C^{tree}^` is invalid.** `git rev-parse <C>^{tree}^` returns `error: object <tree> is a tree, not a commit`, and `git read-tree <C>^{tree}^` fails with `fatal: Not a valid object name`. The valid forms are `C^`, `C^^{tree}`, `C~1` and `C~1^{tree}`, all of which `read-tree` accepts. | rev-3's parent-tree syntax was wrong; D14 uses `C^`. |
| **E44** | **Forward qualification ladder at a candidate parent tree** (`C3`/`C1`/`C0`): pristine pre-landing parent `OK/OK/OK`; unrelated edit **4 lines** from the hunk `OK/OK/OK`; unrelated edit **2 lines** away `FAIL/**OK**/OK`; unrelated edit **1 line** away `FAIL/FAIL/OK`; 10 lines prepended (pure offset) `OK/OK/OK`; unrelated edit far away `OK/OK/OK`; **tree that already has the feature `FAIL/FAIL/FAIL`**; feature line changed to something else `FAIL/FAIL/FAIL`; feature line deleted `FAIL/FAIL/FAIL`. | `-C1` is the level that keeps healthy parents while still rejecting every already-materialized or modified tree. Default context dead-ends the operator's own remediation; `-C0` is over-permissive. (D14) |
| **E45** | **rev-3's duplicate identity rejects a healthy shifted cherry-pick.** The same payload applied after 5 unrelated lines were prepended yields hunk headers `@@ -10 +10 @@ l9` vs `@@ -15 +15 @@ l9`, so `-U0` minus `index` hashes **differ**. Rewriting every hunk header to a bare `@@` token makes them **equal**. | Hunk positions must be normalized. (D18) |
| **E46** | **The trade is bounded.** Normalizing hunk positions makes two changes with **identical `-`/`+` bodies at different positions** compare equal — measured with a file containing duplicate lines (`-DUP` / `+DUP CHANGED` at line 2 vs line 4 normalize identically). When the removed or added text differs at all, the bodies differ and the identities stay distinct; distinct payload, mode-only change and different path all remain distinct. | The collision requires duplicate line content at the changed lines; documented, not hidden. (D18) |
| **E47** | **Lazy fetch breaks offline verification, and `GIT_NO_LAZY_FETCH=1` fixes it.** With a promisor remote configured and its object physically absent, `git cat-file -p <blob>` **attempts the network** and fails with `fatal: '<url>' does not appear to be a git repository` / `Could not read from remote repository.`; the same command under `GIT_NO_LAZY_FETCH=1` fails immediately and locally with `fatal: Not a valid object name <sha>`. The variable is accepted by git 2.55.0 and does not disturb the normal path. | Every object and materialization command must carry `GIT_NO_LAZY_FETCH=1`; a missing promisor object then classifies as `history-incomplete` without any network. (D16) |
| **E42** | **`RecipeProvenance` already exists and is hash-bound.** `internal/workflow/implement.go:30-34` defines `{base_commit, generated_at, recipe_sha256}`; `implement` writes `artifacts/recipe-provenance.json` at `:220-238` with `BaseCommit = gitutil.HeadCommit(...)` at generation time and `RecipeSHA256 = sha256(recipe bytes as re-read from disk)`. `warnRecipeStale` (`internal/cli/cobra.go:1285-1315`) already consumes both. `RecipeFromPatch` — the autogen path that omits `preimage_hash` (E10) — has **no** provenance writer, so the two travel together: a recipe carrying `preimage_hash` was written by `implement`, which also wrote the provenance. | Forward-mode V10 **does** have an anchor. Q15's "no anchor exists" rationale was wrong and is withdrawn. (D15) |

---

## Decision (Amendment 1 rev-7 — final, D8–D19)

### D8. The check set is eleven checks, V0–V10; no identifier changes

`internal/workflow/verify.go:49-70` defines eleven check IDs; V10 is
`write_file_preimage_fresh`, appended last
(`internal/workflow/verify.go:313`). Every report shape,
golden example and acceptance row describes **eleven** rows in that order. No
check is added or removed: the current-materialization assertion folds into
**V8**, whose subject is the artifact the landing trailer attests.

### D9. Baseline model: dual-anchor landed verification

- **Anchor H (historical)** — a shadow rooted at the **replay anchor's** single
  parent tree (D14). Closure arbitration (D13) runs, then the existing
  machinery: V7 replays the recipe (`internal/workflow/verify.go:988-995`), the
  shadow is reset to `closureBaselineTree`, V8 runs `git apply --check` forward
  (`internal/workflow/verify_anchored.go:526`,
  `internal/workflow/verify_anchored.go:596-604`,
  `internal/workflow/verify_anchored.go:605-637`), V10 evaluates preimages
  (D15).
- **Anchor C (current)** — an **index-isolated** assertion at `HEAD` (D11)
  running the hardened ladder (D12). No shadow, no worktree read, no
  real-index read.

**V7's independent obligation.** V7 at anchor H proves the recipe still
forward-applies to the tree it was authored against, with its closure
reconstructed. That is different from "the canonical patch's postimage is
present at HEAD" (anchor C) and from "the patch applies at the landing
baseline" (V8's historical half). V7 never aliases V8.

**GH #2 invariant, binding in every mode.** The recipe and the patch are
validated independently against the same baseline tree with a shadow reset
between them (`internal/workflow/verify_anchored.go:526`,
`internal/workflow/verify_anchored.go:596-604`). Normative: *any
check that may mutate the shadow MUST reset it to `closureBaselineTree` before
the next check runs; V7's result is never an input to V8's tree.* Anchor C
mutates nothing.

**Non-landed features are untouched**: evidence `none` ⇒ shadow at `HEAD`,
V7/V8 byte-for-byte as today (V10 changes per D15).

### D10. Evidence reader: one enumeration, raw and parsed, conservative grammar, closed presence states

**Enumeration.** Exactly one
`git log --topo-order --reverse -z --format='%H%x1f%P%x1f<four trailers>%x1f%B'`
invocation per verify run over commits reachable from the resolved `HEAD`,
**cached and reused for every feature** of a `verify --all` run (E32). Records
arrive **oldest-first**. `rev-list` is **not** used — it cannot emit `%B`.
Never `--first-parent` (E9).

**Conservative raw precedence.** Any commit whose **raw** message contains a
line exactly `Tpatch-Feature: <slug>` (after trimming trailing ASCII
space/tab) but whose **parsed terminal trailer block** does not yield that
slug is **`malformed`** — never `none`. E31 measured that a prose quotation
and an amend-destroyed block are indistinguishable; the prose false red is
accepted deliberately rather than risk reading a destroyed attestation as "no
attestation".

**Grammar (normative).**

| Element | Rule |
|---|---|
| Key case | Git matches trailer keys **case-insensitively** (E18). Inherited; stated, not denied. |
| `Tpatch-Feature` cardinality | **Exactly one value.** Two or more (E6) ⇒ `malformed`: sibling SHA trailers cannot be attributed to a slug. |
| `Tpatch-Patch-SHA` / `Tpatch-Recipe-SHA` / `Tpatch-Base-Commit` | **Exactly one each.** Zero or ≥2 ⇒ `malformed` (E17). No "take the first". |
| Slug match | Exact equality after trimming leading/trailing ASCII space and tab (E4). |
| `Tpatch-Patch-SHA` format | 64 lowercase hex (SHA-256 of the artifact bytes; independent of the repository object format). |
| `Tpatch-Recipe-SHA` format | 64 lowercase hex **or** the literal `none`. |
| `Tpatch-Base-Commit` format | **`N` lowercase hex, where `N` is derived from `git rev-parse --show-object-format`**: 40 for `sha1`, 64 for `sha256` (E41). Hardcoding 40 would reject every valid landing in a SHA-256 repository. If the object format cannot be read, the reader reports `unavailable` rather than guessing. |
| Reader failure | Git error, unparsable output, or a git below the D17 floor ⇒ **`unavailable`**, a block failure, distinct from `none` and `malformed`. |

Lowercase strictness follows the ADR-029 D1 precedent enforced by
`isLowercaseHex` (`internal/workflow/writefile_safety.go:176`).

**Artifact presence — three closed, mutually exclusive states, evaluated
*first*, before any digest comparison and therefore before any `exact` /
`stale` classification. `exact` and `stale` are reachable only from
`present-nonempty`; `absent` and `present-empty` short-circuit to
`landed-artifacts-absent` (terminal).**

| State | Definition | Effect on a landing candidate |
|---|---|---|
| **absent** | the artifact file does not exist in the snapshot | **Terminal `landed-artifacts-absent`.** The candidate cannot be an `exact` **or** `stale` attestation, because no digest exists to compare. **No digest comparison is attempted**, no mismatch is reported, and no downstream arbitration row for this member is reachable. |
| **present-empty** | the file exists and is zero bytes (for the recipe: zero bytes **or** whitespace-only) | For the **patch**: **terminal `landed-artifacts-absent`**, same short-circuit as `absent` — `land` refuses when the embedded `record` would capture nothing, so a landed empty patch is corruption or a hand edit, and it can be neither `exact` nor `stale`. For the **recipe**: the expected trailer value is the literal `none`, mirroring `readRecipeSHA` (E19); the recipe's shape never rescues an absent-or-empty patch. |
| **present-nonempty** | the file exists with ≥1 byte (recipe: ≥1 non-whitespace byte) | the only state in which a digest comparison happens, and the only state in which the **patch** can support `exact` authority. |

The recipe's four shapes are named separately and do not overlap: **absent**,
**present-empty** (zero-byte or whitespace-only ⇒ expected trailer `none`),
**present-nonempty-zero-op** (parses, `operations` is empty ⇒ V7 has nothing
to replay and cannot attest), and **present-nonempty-with-ops**. **Recipe
shape is evaluated only within a `present-nonempty` patch state** — the two
short-circuiting patch states terminate the member before the recipe is
consulted for classification.

**Reachable outcome table — 3 patch states × 4 recipe shapes, mutually
exclusive and total.**

| patch \ recipe | absent | present-empty | present-nonempty-zero-op | present-nonempty-with-ops |
|---|---|---|---|---|
| **absent** | `landed-artifacts-absent` | `landed-artifacts-absent` | `landed-artifacts-absent` | `landed-artifacts-absent` |
| **present-empty** | `landed-artifacts-absent` | `landed-artifacts-absent` | `landed-artifacts-absent` | `landed-artifacts-absent` |
| **present-nonempty** | digest compared; recipe trailer must be `none`; patch ladder is sole authority; V7/V10 skip | digest compared; recipe trailer must be `none`; patch ladder is sole authority; V7/V10 skip | digest compared; V7 records `0 op(s)` and cannot attest; patch ladder is sole authority | digest compared; V7 replays; patch ladder and V7 both apply |

Every cell is reachable and no cell matches two rules. The eight
`landed-artifacts-absent` cells are the corruption/hand-edit region `land`
cannot produce.

**Evidence states — closed set of ten, total:** `none`, `exact`,
`duplicate-equivalent`, `stale`, `ambiguous`, `malformed`,
`unsupported-topology`, **`shallow-history`**, **`history-incomplete`**,
`unavailable`. Only `none` degrades to forward mode; the other eight
non-`exact` states are terminal.

### D11. Anchor C is index-isolated

1. Create a temporary index under `$(git rev-parse --git-dir)` (E24) — or,
   equivalently, under the already-gitignored `.tpatch/local/` root
   (`internal/cli/land_journal.go:31`, `:60`;
   `internal/gitutil/ignore.go:50-51`). **Never** inside the tracked working
   tree.
2. `GIT_NO_LAZY_FETCH=1 GIT_INDEX_FILE=<tmp> git read-tree <commit-or-tree>` —
   `HEAD` for anchor C, `C^` for a candidate-parent probe (D14). Never
   `C^{tree}^` (E43).
3. `GIT_NO_LAZY_FETCH=1 GIT_INDEX_FILE=<tmp> git apply --check [--reverse] --cached [-C1|-C0 --verbose] <patch>`.
4. Remove the temp index on **every** exit path, in a deferred cleanup.

**`GIT_NO_LAZY_FETCH=1` is mandatory on every object and materialization
command** — `read-tree`, `apply`, `diff`, `cat-file`, `merge-base` and the
enumeration itself. Measured (E47): without it, a missing promisor object makes
git **attempt the network**; with it, the same object fails immediately and
locally, which is what lets D16 classify `history-incomplete` deterministically.
Verify is offline by construction (§1.3), so a silent network fetch is a
contract violation, not merely slow.

**Read-only guarantees (E24).** Real index byte-identical, worktree
byte-identical, `git status --porcelain` unchanged, temp index never an
untracked entry. Results are **memoised per `(tree, patch, direction, context)`**
for the run.

### D12. The hardened ladder — `(0/0)` blocks

| Step | Command (all against the temp index) | Outcome |
|---|---|---|
| 1 | `git apply --check --reverse --cached <patch>` | pass ⇒ **materialized, clean** |
| 2 | on failure: `LC_ALL=C git apply --check --reverse --cached -C0 --verbose <patch>` | pass **and zero** `Context reduced to (0/0)` ⇒ **materialized, context drift**: block check passes, `warn` `context-drift` advisory |
| 3 | step 2 passes **but reports ≥1** `(0/0)`, **or** step 2 fails | **BLOCK** — `landed-content-absent` |

`LC_ALL=C` is mandatory. Measured: hardened **0 false greens / 69 absent**
(E28) against the unhardened rule's **2 / 69** (E29), at a cost of **26 false
reds / 151 present**, each carrying remediation R2. A stronger hunk-local
corroboration was considered and **not adopted** — none could be *proved* on
the measured corpus.

**Advisory vocabulary.** The closed set shared with the PRD is
`context-drift`, `later-touch`, `unattributed-materialized`,
`base-commit-unreachable`, **`provenance-unreachable`**; all `warn`, none
flips `passed`.

**No generalised claims (E27).** Only the E26 per-scenario triples are
asserted, including four distinct partial-revert shapes and the full revert.

### D13. Parent arbitration is non-mutating and patch-ladder-only

**The presence test for any closure member is the D12 hardened ladder applied
to that member's canonical `post-apply.patch` against the anchor tree, probed
through the D11 temp index.** It is non-mutating, it is **not** recipe replay
(replay is what arbitration decides about), and it is **not** whole-file byte
equality. Recipe operation predicates are **diagnostics only**: they localise
which op and path a failure concerns and feed the D15 write-file signals, and
they never certify presence.

| Member condition | Action |
|---|---|
| `upstream_merged` | **skip** (unchanged, `internal/workflow/verify_anchored.go:700-701`) |
| superseded by an active superseder | **skip** (unchanged, `internal/workflow/verify_anchored.go:432-434`) |
| evidence `exact`/`duplicate-equivalent`, patch **present-nonempty**, ladder ⇒ clean or context-drift | **skip** |
| evidence `exact`/`duplicate-equivalent`, patch present-nonempty, ladder ⇒ block | **fail-fast** `parent-landing-drift` |
| patch **absent** or **present-empty**, whatever the recipe shape | **fail-fast** `landed-artifacts-absent` — reached **before** any digest comparison and therefore **before** any `exact`/`stale` classification (D10). A slug-bearing candidate on such a member never becomes an attestation. |
| evidence `none`, patch present-nonempty, ladder ⇒ clean or context-drift | **skip** with a mandatory `warn` `unattributed-materialized` advisory. Verify claims **no ownership**. |
| evidence `none`, patch present-nonempty, ladder ⇒ block | **replay** (unchanged, `internal/workflow/verify_anchored.go:768-800`) |
| evidence `none`, patch absent or present-empty | **replay** |
| evidence `stale` / `ambiguous` / `malformed` / `unsupported-topology` / `shallow-history` / `history-incomplete` / `unavailable` | **fail-fast** `parent-evidence-integrity` |
| `unapplied` (ADR-032) | **fail-fast** `parent-unapplied` |
| `rejected` (ADR-031) | **fail-fast** `parent-rejected` |
| any other state | **fail-fast** (unchanged `default:`) |

A landed member additionally contributes its **V10** result per D15.

**Revert timing.** "Reverted" means the member's canonical patch fails the D12
ladder **at the anchor tree being built**. A revert landed *after* the anchor
commit is invisible at anchor H and is caught at anchor C; a revert predating
the anchor makes the content absent from the anchor and is caught there. Both
anchors are evaluated independently and both are reported.

**`active` is total.** It is treated **identically to `applied`** everywhere
in the closure. Before Wave C, the switch handled only `upstream_merged` and
`applied`, so an `active` hard parent reached `default:` and failed fast.
Wave C widened the switch (`internal/workflow/verify_anchored.go:653-666`) to
match `CheckDependencyGate`
(`internal/workflow/dependency_gate.go:97-98`),
`postApplyVerifyStates` admits `active` (`internal/workflow/verify.go:125-135`)
and `isPostApplyState` (`internal/workflow/verify_all.go:90-94`). The widening
was the smallest change that made all four sites agree and is a **deliberate
behaviour change for non-landed features**.

### D14. Anchor candidates are **collected exhaustively** and qualified by **forward** apply

rev-2 said "take the first qualifying candidate" while also requiring
non-equivalent qualifiers to be ambiguous — a contradiction, because
stop-at-first can never observe a second qualifier. rev-3 replaces the
procedure.

**Attestation candidate** — determines `landing_evidence.state`. Well-formed,
single-`Tpatch-Feature`, exact-slug, patch **present-nonempty**, and its three
recorded values match the snapshot (D10). This is the **authority**.

**Replay-anchor candidates — collect, qualify, compare, select.**

1. **Collect.** From the single enumeration, take **every** commit that
   (a) is reachable from `HEAD`, (b) carries exactly one `Tpatch-Feature`
   value equal to the slug with a parseable terminal trailer block, and
   (c) has **exactly one** parent in `%P`. Their own recorded hashes **may be
   stale** — they are not authorities (D14 integrity boundary below).
2. **Qualify by forward apply at `-C1`.** For each collected candidate `C`,
   seed a temp index from **`C^`** — the commit's single parent — and run the
   forward check:

   ```
   GIT_NO_LAZY_FETCH=1 GIT_INDEX_FILE=<tmp> git read-tree C^
   GIT_NO_LAZY_FETCH=1 GIT_INDEX_FILE=<tmp> git apply --check --cached -C1 <canonical patch>
   ```

   `C` **qualifies** iff that forward check succeeds.

   **Syntax is normative (E43).** The revision string is **`C^`**, or
   **`C^^{tree}`** when a tree object is explicitly wanted. `C^{tree}^` is
   **invalid** — measured: `error: object <tree> is a tree, not a commit`,
   and `git read-tree C^{tree}^` fails outright. rev-3 wrote that form; it is
   corrected here and nowhere else in these documents uses it.

   **Context level is `-C1`, measured (E44).** At a pristine pre-landing
   parent all of `-C3`/`-C1`/`-C0` pass. A parent carrying an unrelated edit
   **2 lines** from the hunk fails at default context but **passes at `-C1`**;
   a tree that already contains the feature, one where the feature line was
   changed to something else, and one where it was deleted **all fail at
   `-C1`**. Default context therefore rejects healthy parents — including the
   parent an operator's own re-record-and-re-land remediation produces — while
   `-C1` keeps them and still rejects every already-materialized or otherwise
   modified tree. **`-C0` is rejected**: it discards context entirely, which is
   the same over-permissive setting D12 already refuses for the reverse
   direction.

   **Accepted bound (E44).** A parent carrying an unrelated edit **1 line**
   from the hunk does not qualify even at `-C1`. That is the measured false-red
   boundary, and it is accepted for the same reason D12's `(0/0)` block is:
   the remaining choice is `-C0`, which is not safe.

   Qualification asks *"does the current canonical patch apply here"* — the
   question a replay baseline must answer. The reverse ladder answers the
   inverted question and is the wrong instrument (E34).
3. **Compare.** If **more than one** candidate qualifies, compute the D18
   **normalized change identity** of each and compare. If all identities are
   equal, the candidates are equivalent. If any differ, the anchor is
   **ambiguous** ⇒ terminal (below). No candidate is selected before every
   qualifier has been collected and compared.
4. **Select.** Among equal-identity qualifiers, take the **first in the
   enumeration's native `--topo-order --reverse` (oldest-first) order**; final
   tie-break, the lexicographically smallest full commit id.
   **Amended by Amendment 4 D40**: when any qualifier is an exact attestation
   (D10's trailer test), select only among those and take the **newest**;
   oldest-first applies only when no qualifier is an exact attestation.

**No broadening**: the collection is confined to exact-slug trailer commits.
It never falls back to "any commit that introduced these paths".

**Integrity boundary — what a stale candidate may and may not do.** A
qualifying candidate whose own `Tpatch-Patch-SHA` / `Tpatch-Recipe-SHA` /
`Tpatch-Base-Commit` no longer match the snapshot supplies **only** a tree to
root the shadow at. It never contributes to `landing_evidence.state`, never
relaxes the attestation requirement, and is never reported as the attestation
commit. The report carries both identities separately
(`landing_evidence.attestation_commit` and
`baseline.historical_anchor.replay_anchor_commit`).

**Unavailability is TERMINAL.** If the collection is empty, or no candidate
qualifies, or the qualifiers are non-equivalent, the run fails with
`failed_at: "historical-anchor-unavailable"`. V7, V8's historical half and V10
report `passed: false` with `mode` present — **failed-because-unanchored**,
not skipped — and the run **never** passes on anchor C alone.

**Re-land remediation regains anchor H.** After `tpatch record` +
`tpatch land`, the newest landing becomes the attestation authority and the
earlier landing remains a qualifying replay anchor (E30), so anchor H is
regained and the run passes. If the operator's history admits no qualifier,
the run fails with R11 rather than degrading. Both branches are pinned.

### D15. V10: per-member baselines, and Q15 resolved via `RecipeProvenance`

rev-2 evaluated V10 at the **target's** anchor-H closure baseline. For a
landed **parent** that baseline may already contain the parent's own
postimage — the parent landed earlier in history — so its `preimage_hash`
would be compared against a tree that already has the write applied. rev-3
gives every member its **own** baseline.

**Per-member V10 baseline selection.**

| Member condition | V10 reference tree |
|---|---|
| the **target**, landed | the target's anchor-H **closure baseline** (the shadow after arbitration, before the target's recipe replays) |
| a **landed** closure member | **that member's own** replay-anchor parent tree, resolved by running D14 steps 1–4 for that member's slug. Never the target's anchor. |
| an **unlanded** member (evidence `none`), or the target in forward mode | **`RecipeProvenance.BaseCommit`** for that member (below) |
| any member whose recipe carries no `preimage_hash` on a given op | ADR-029 D4 legacy path for that op: pass, no re-warn (`internal/workflow/verify_anchored.go:969-972`) |

**Q15 is RESOLVED, and rev-2's "no anchor exists" rationale is withdrawn.**
E42 measured that the shipped `RecipeProvenance`
(`internal/workflow/implement.go:30-34`) records `base_commit` — the `HEAD`
the recipe was generated against — together with `recipe_sha256`, and that
`implement` writes it (`:220-238`) on the same path that emits
`preimage_hash`, while the autogen path that omits `preimage_hash` writes no
provenance. The two therefore travel together.

**Exact use of provenance as the forward-mode V10 anchor.** For each
`write-file` op that carries a non-nil `preimage_hash`, the reference tree is
`RecipeProvenance.BaseCommit` **iff all four hold**:

1. **present** — `artifacts/recipe-provenance.json` exists in the snapshot and
   decodes;
2. **well-formed** — `base_commit` is `N` lowercase hex for the repository's
   object format (D10);
3. **reachable** — `gitutil.IsAncestor(root, base_commit, "HEAD")`
   (`internal/gitutil/gitutil.go:828`) is true, or the commit is `HEAD`
   itself. Unreachable ⇒ a `warn` `provenance-unreachable` advisory **and**
   the failure below, because an unreachable baseline cannot be read;
4. **snapshot-consistent** — `recipe_sha256`, when present, equals the sha256
   of the snapshot's `apply-recipe.json` bytes. When the field is absent
   (pre-v0.5.2 sidecars, which `warnRecipeStale` already tolerates,
   `internal/cli/cobra.go:1310-1313`) the binding is weaker; the contract
   accepts it and records `provenance_hash_bound: false` in the report so the
   operator can see the difference.

If a `write-file` op carries a real `preimage_hash` but provenance fails any
of 1–3, verify **FAILS** with `failed_at: "recipe-provenance-unavailable"`.
It **never** falls back to reading the live working tree, which is the
measured E11/E12 false block. Ops without `preimage_hash` remain on the
ADR-029 D4 legacy path regardless of provenance.

**V10 outcomes, per member.**

| Case | Outcome |
|---|---|
| `preimage_hash` absent | legacy pass, no re-warn (ADR-029 D4) |
| present and matching at the member's V10 reference tree | **PASS**, `mode` naming the anchor kind |
| present and **not** matching | **FAIL**, block severity; downgraded to `warn` when superseded (ADR-029 D7, `internal/workflow/verify_anchored.go:918-922`, `internal/workflow/verify_anchored.go:1011-1015`) |
| `preimage_hash` malformed per ADR-029 D1 | **FAIL**, block — the preimage contract itself is invalid |
| provenance required but absent / ill-formed / unreachable | **FAIL** `recipe-provenance-unavailable` |
| V2 skipped or failed | **skip**, unchanged reason (`internal/workflow/verify_anchored.go:913-915`) |
| the member's own anchor unavailable | **FAIL** `historical-anchor-unavailable` for that member |

**Current-half later-touch — from metadata, never bytes.** The signal is the
shipped detector: `RequestedAt` ordering
(`internal/workflow/writefile_safety.go:409-442`), touched-path union of
`patch-generations.json.touched_paths`
(`internal/store/patch_generations.go:52`) and recipe op paths
(`internal/workflow/writefile_safety.go:449-481`), the `path → first later
slug` index (`:380-388`) and the per-op predicate `checkLaterTouch`
(`:489-498`); `DetectRecordLaterTouchWarnings` (`:571`) is the exported
record-time entry point. A hit raises a **`warn` `later-touch` advisory** and
**never blocks** — ADR-029 D6 is warning-class while D5 makes stale preimages
fail — with one stated exception: a malformed `preimage_hash`, or a mismatch
at the member's reference tree, blocks on its own terms.

**Aggregation into the target verdict.** A member's **block-class** V10
outcome contributes to `parent-landing-drift` for that member and is named in
the fail-fast reason. A member's **warn-class** outcome is aggregated into the
run's `advisories`, attributed to the member's slug, and affects no verdict.
The target's own V10 row carries the target's block-class result and reports
its own `mode`.

### D16. Topology, shallow history and partial clones

**Preflight, once per run, strictly BEFORE any parent-count or topology
classification** — the ordering is normative, because E38 shows a shallow
boundary and a true root are indistinguishable by `%P` alone:

- `git rev-parse --is-shallow-repository` — `true` ⇒ the repository is
  shallow;
- `remote.<name>.promisor` / `remote.<name>.partialclonefilter` — set ⇒ the
  repository is a partial clone (E40).

**Classification.**

| Situation | State | Remediation |
|---|---|---|
| candidate has ≥2 parents | `unsupported-topology` | re-land on a linear commit (R9) |
| candidate has 0 parents **and** the repository is **not** shallow | `unsupported-topology` (a genuine root landing) | R9 |
| candidate has 0 parents **and** the repository **is** shallow, or the candidate SHA appears in `.git/shallow` | **`shallow-history`** | `git fetch --unshallow` (R21) |
| any object needed for enumeration, `read-tree`, `diff` or `apply` is missing locally — detected deterministically because every such command runs under `GIT_NO_LAZY_FETCH=1` (E47) | **`history-incomplete`** | `git fetch --refetch` / restore network access, then re-run (R22) |

**Scope of what is proven, without overclaim.** E47 proves the *mechanism*:
with a promisor remote configured and its object physically removed, the
default run attempts the network while the same run under
`GIT_NO_LAZY_FETCH=1` fails locally and immediately. It does **not** prove the
end-to-end partial-clone path — a `file://` `--filter=blob:none` clone on git
2.55.0 did **not** withhold blobs, so no genuinely missing promisor object
could be produced that way. Constructing one requires a **non-local
transport** (HTTP, SSH or `git daemon`) with `uploadpack.allowFilter=true`, or
a deterministic promisor fixture built by setting `extensions.partialclone`
plus a dead promisor URL and deleting the object. `history-incomplete` is
therefore a **specified behaviour with a proven mechanism and an unproven
end-to-end path**, and its validation is a **Wave C acceptance gate**
(AC-L68 / AC-L69): if the implementation environment cannot reproduce a real
filtered remote, Wave C **cannot claim completion** and must report a blocker
rather than mark those rows passed.

E38 is the reason this matters: in a `--depth 2` clone the boundary commit
reports `parents_in_%P = 0` **exactly like a real root**, and E39 shows
`read-tree <boundary>^` fails with the *same error text* as a true root.
Without the preflight the two are indistinguishable and the operator is told
to re-land when the actual fix is to deepen the clone.

Reachability remains full-graph (E9); merge commits are candidates only if
they themselves carry the trailer, and they are never anchors (E33). A
**CI shallow checkout** is the common case and gets R21, not R9.

### D17. Full metadata inventory snapshot, and honest invocation accounting

rev-2 snapshotted the target and its closure only. The shipped
`loadLaterFeatureTouches` reads **every** feature in the repository — it calls
`s.ListFeatures()` at `internal/workflow/writefile_safety.go:409-442` — so a
closure-only snapshot cannot make ADR-029 ordering deterministic. The
inventory therefore covers the whole repository; **and it is built from
`ListFeatureEntries`, not the `ListFeatures` the shipped detector happens to
use**, because that helper silently drops unreadable features (below).

**The inventory is built from `ListFeatureEntries`, not `ListFeatures`.**
`ListFeatures` (`internal/store/store.go:210-236`) **silently skips** any
feature whose `status.json` fails to load — `continue // skip features without
valid status.json` at `:226`. A snapshot built on it cannot represent an
unreadable feature at all, which is the same false-green class this amendment
exists to close. `ListFeatureEntries`
(`internal/store/store.go:274-348`) exists precisely for this: it returns a
`FeatureEntry{Slug, Status *FeatureStatus, Err error}`
(`internal/store/store.go:238-245`) per feature, sorted by slug
(`internal/store/store.go:344-346`), surfacing stat failures and decode
failures as error rows rather than dropping them.

**The inventory.** At the start of a run, verify captures **once**:

- every `FeatureEntry` from `store.ListFeatureEntries()`, **in the returned
  slug-sorted order**, which is the deterministic enumeration order for the
  whole run;
- for every entry with `Err == nil`: the decoded `FeatureStatus` including
  `RequestedAt`, the **presence state** (D10 three-state) and **raw bytes** of
  `artifacts/apply-recipe.json`, `artifacts/post-apply.patch` and
  `artifacts/recipe-provenance.json`, and the decoded
  `patch-generations.json` `touched_paths` union
  (`internal/store/patch_generations.go:52`);
- for every entry with `Err != nil`: the slug and the error, retained as an
  explicit **`unreadable`** row — never omitted;
- the repository preflight facts of D16 and the object format of D10.

Every later stage — evidence classification, V7, V8, V10, ADR-029 later-touch
ordering, the persisted `VerifyRecord` and the derived labels — consumes
**copies** from this one inventory and never re-reads disk.

**Read-error policy, chosen explicitly and with no silent skip.**

| Unreadable entry is… | Effect |
|---|---|
| the **target**, or any **closure member** | **block** — `failed_at: "inventory-unreadable"`, naming the slug and the underlying error. The run cannot reason about a member it cannot read. |
| any **other** feature | a **`warn` `inventory-unreadable` advisory** naming the slug, **and** the entry is **excluded from ADR-029 later-touch ordering**. This exactly matches the shipped detector, which already skips features whose `RequestedAt` is empty (`internal/workflow/writefile_safety.go:409-442`) — but the exclusion is now *reported* rather than invisible. |

`ListFeatureEntries` itself returns an error when `features/` is missing while
`.tpatch/` exists (`internal/store/store.go:294-302`); verify surfaces that as
a block rather than an empty inventory.

**Instability detection.** Before the report is finalised, every inventory
entry is re-stated — `ListFeatureEntries()` is re-run and each captured
artifact re-read — and compared. A slug appearing, disappearing, or changing
its `Err`-vs-`Status` disposition all count as changes. A feature **added**, **removed** or **changed** during
the run ⇒ **FAIL** `failed_at: "snapshot-unstable"` naming the slug and path.
This covers the concurrent-`tpatch add`/`remove` case a target-only snapshot
missed.

**Cost.** One `ListFeatureEntries` call plus O(features) artifact reads, once.
For a repository with `F` features and a closure of size `K`, that is `F`
status decodes and up to `3F` artifact reads, against `K` before — bounded,
sequential, and reused by `verify --all` for every feature in the run. No git
process is spawned by the inventory itself.

**Honest invocation budget.** rev-2's table omitted tree materialization and
per-member anchor resolution. The complete accounting:

| Purpose | Invocations |
|---|---|
| Repository preflight (`--is-shallow-repository`, `--show-object-format`, promisor config) | **3 per run**, cached. Runs **before** any topology classification (D16). |
| Inventory build (`store.ListFeatureEntries` + artifact reads) | **1 `ListFeatureEntries` per run**; `F` status decodes and up to `3F` artifact reads, cached across `verify --all`. No git invocation. |
| Evidence enumeration (`git log --topo-order --reverse -z --format=…`) | **1 per run**, cached across `verify --all`. **No `rev-list`.** |
| Shadow allocation at anchor H | 1 `CreateShadow` per **anchored member** whose recipe must replay — already allocated today for the target; only its commit-ish changes |
| Tree materialization for a candidate parent | 1 `git read-tree C^` **per distinct parent commit** (the parent id is already in the cached `%P`, so no extra `rev-parse` is needed; `C^^{tree}` is the explicit-tree form when one is wanted) |
| Anchor qualification | 1 forward `git apply --check --cached` **per collected candidate**, memoised per `(tree, patch)` |
| Normalized identity (D18) | 1 `git diff --unified=0 …` **per qualifying candidate, only when ≥2 qualify** |
| Anchor-C ladder | 1 `apply --check --reverse --cached`, plus 1 `-C0 --verbose` on failure, **per `(tree, patch)`**, memoised |
| Per-member anchor resolution (D15) | the collect/qualify/compare loop above, **per landed closure member**, sharing the one enumeration and the tree/apply memo |
| `base_commit_reachable` and provenance reachability | 1 `git merge-base --is-ancestor` per checked commit, memoised |

New code is one generic reader in `internal/gitutil/` (candidate
`trailers.go`) returning raw **and** parsed records, plus a temp-index helper;
**policy** stays in `internal/workflow/verify.go` per D7. Everything else
reuses shipped primitives. **No new store field, no new artifact, no schema
migration, no new dependency, no new check ID.**

**Git floor is 2.36, checked before anything else.** The landed contract's
**effective** floor is set by its strictest mandatory capability:

| Capability | Introduced | Used by |
|---|---|---|
| `%(trailers:key=…,valueonly)` | 2.22 | D10 enumeration |
| `…,separator=` | 2.25 | D10 enumeration |
| `git rev-parse --show-object-format` | 2.29 | D10 / D19 derived commit-id length |
| **`GIT_NO_LAZY_FETCH`** | **2.36** | **D11 / D16 offline discipline — mandatory on every object command** |

The sub-capability rows are recorded as **historical component facts only**.
Because `GIT_NO_LAZY_FETCH` is *mandatory* (D11), a git that lacks it cannot
run this contract offline at all, so **the overall preflight requires ≥ 2.36**
and it runs **before any evidence, object, `log`, `read-tree`, `apply` or
`diff` command**. Below the floor the run reports evidence `unavailable` with
R10 and issues **no** object or log command and **no** network call — only the
`git --version` probe itself. Verified on git 2.55.0; the below-floor gate is
proven with a `PATH` shim that reports `git version 2.30.2`, after which the
only subcommand recorded is `--version`.

### D18. Normalized change identity

rev-2 compared raw `git diff --unified=3` bytes, which rejects healthy
cherry-pick and merge-back histories. E36 measured that the same logical change
on two branches with different preimage blobs produces **different** raw `-U3`
bytes, **different** `-U0` bytes, and **identical** bytes once `^index ` lines
are removed from the `-U0` form.

**The normalized identity of a candidate `C` over path set `P` is:**

```
GIT_NO_LAZY_FETCH=1 git diff --no-color --no-ext-diff --no-textconv \
    --binary --no-renames --unified=0 C^ C -- <P...>
```

post-processed by **exactly two** rules, then hashed with SHA-256:

1. **drop** every line beginning `index `;
2. **rewrite** every hunk header — any line matching
   `^@@ -<range> \+<range> @@.*$` — to the bare token `@@`, discarding both
   line ranges **and** the optional function-context suffix.

Nothing else is altered: the hunk **bodies** (`-`/`+`/` ` lines) keep their
content and order, and `diff --git`, `old mode` / `new mode`,
`new file mode` / `deleted file mode`, `--- ` / `+++ ` and
`GIT binary patch` all survive verbatim.

- `P` is the **canonical patch's declared path set** from
  `gitutil.FilesInPatchStrict` (`internal/gitutil/patch_paths_strict.go:253`),
  sorted byte-wise. **If `P` is empty, candidates are not comparable ⇒
  `ambiguous`.** The path set is never broadened to "all paths".
- `--unified=0` removes context lines, the second source of divergence between
  equivalent changes on different branches.
- `^index ` encodes blob ids of the surrounding file version rather than the
  change itself; E36 measured the divergence
  (`index 58b8997..c3badef 100644` vs `index ed24a75..1b142d1 100644`).
- **Hunk ranges and the function suffix are position metadata, not payload.**
  E45 measured that rev-3's rule rejects a healthy cherry-pick applied after
  five unrelated lines were prepended, purely because the headers read
  `@@ -10 +10 @@ l9` versus `@@ -15 +15 @@ l9`. Rewriting both to `@@` makes
  the identities equal. The function suffix is normalized in the same rule
  because it is derived from surrounding content and varies for the same
  reason.
- **Mode, binary and rename semantics are preserved** — E37 measured that the
  normalized form still carries `old mode`/`new mode`, `GIT binary patch`, and
  the `new file mode` / `deleted file mode` pair `--no-renames` produces for a
  rename. E46 re-measured this after adding the header rewrite: a mode-only
  change normalizes to `diff --git` + `old mode` + `new mode` with no `@@` at
  all, and stays distinct from any payload change.
- **The trade, stated precisely (E46).** Discarding positions means two changes
  whose `-`/`+` **bodies are byte-identical** compare equal even when they sit
  at different line numbers. Measured: in a file containing duplicate lines,
  changing the first `DUP` and changing the second `DUP` both normalize to
  `@@ / -DUP / +DUP CHANGED`. The collision therefore requires **duplicate line
  content at the changed lines**; whenever the removed or added text differs at
  all, the bodies differ and the identities stay distinct — measured for a
  distinct payload, a mode-only change and a different path, all of which
  remained distinct. This trade is accepted because the alternative (rev-3's
  position-sensitive rule) rejects healthy cherry-picks, and because a
  collision here yields `duplicate-equivalent` between two commits that
  genuinely introduce the same text, which is the intended equivalence class.

**Applicability.** The identity is used for (a) duplicate-equivalence of
**attestation** candidates and (b) equivalence of **qualifying replay-anchor**
candidates (D14 step 3). Candidates with 0 or ≥2 parents have no `<C>^` and
are never compared — they are already excluded by D14 step 1(c) and D16.
Cherry-picked and merged-back landings compare **equal** under this identity
and are therefore `duplicate-equivalent` rather than `ambiguous`.

### D19. `land` producer contract: validate the base commit **by invocation mode**

`land` reads `status.Apply.BaseCommit` and interpolates it into the trailer
block with **no validation** (`internal/cli/land.go:394`, `:397-400`). On a
legacy or corrupt status the emitted trailer can be `Tpatch-Base-Commit: `
with an empty value, which the D10 grammar classifies as `malformed` at every
future read. A producer must not create evidence the reader is required to
reject.

**rev-3 promised "refuses before the commit, mutating nothing". That promise
is unkeepable in the embedded-`record` mode** and is withdrawn. `land` runs
`record` as its first step; `record` writes `post-apply.patch`, may regenerate
`apply-recipe.json`, and may write a numbered audit snapshot — all **before**
`land` has any post-record value to inspect. Any refusal after that point
leaves those artifacts on disk. The contract is therefore split by invocation
mode and states the boundary honestly.

**Validity predicate** (shared by both modes). `status.Apply.BaseCommit` is
valid iff it is:

1. **non-empty**;
2. **well-formed** — `N` lowercase hex where `N` derives from
   `git rev-parse --show-object-format` (E41: 40 for `sha1`, 64 for
   `sha256`); the length is derived, never hardcoded;
3. **resolvable** — `GIT_NO_LAZY_FETCH=1 git rev-parse --verify <base>^{commit}`
   succeeds;
4. **reachable from `HEAD`** — `gitutil.IsAncestor`
   (`internal/gitutil/gitutil.go:828`), **unless** the repository is shallow or
   a partial clone (D16), in which case unreachability is a one-line `warn` and
   the landing proceeds, because the object may simply be outside local
   history.

**Mode A — `--no-record` (`internal/cli/land.go:66`, `:98`).** `land` does not
run `record`, so `Apply.BaseCommit` is whatever is already on disk.

**Ordering, stated against the shipped sequence.** `runLand`
(`internal/cli/land.go:76`) already performs, in order: store open and
`LoadFeatureStatus` (`:85`), the `unapplied` refusal (`:89`), the dry-run
branch (`:93`), `landPreflight` (`:110`), `CheckDependencyGate` (`:116`), then
**`recoverLand`** (`:127`, defined at `internal/cli/land_journal.go:437-445`).
Base-Commit validation is inserted **immediately after `recoverLand` returns**
and **before** the pre-record gate, the metadata snapshot and every
`land`-owned mutation.

**`recoverLand` stays first, and it is the one documented exception.** GH #7
made crash recovery mandatory before anything else mutates record, status or
the index, and recovery is not read-only: with a pending journal it may
publish a retained index, compare-and-swap the branch back to the pre-land
commit, and restore the `status.json` preimage. That work belongs to a
**prior, interrupted transaction**, not to this invocation.

The guarantee is therefore stated in two cases:

| Case at command entry | Guarantee on an invalid `BaseCommit` |
|---|---|
| **no pending journal** — `recoverLand` is a no-op | `land` refuses with **R23** having made **no mutation whatsoever**: no commit, no index change, no `status.json` write, no artifact. |
| **pending journal** — `recoverLand` completes or refuses the prior transaction | `recoverLand` **may have mutated** the index, the branch ref and/or `status.json` **while finishing that earlier land**. `land` then refuses with **R23** having made **no NEW mutation for this invocation**. The refusal names the completed recovery so the operator is not surprised. |

**Absolute command-entry immutability is not promised**, because the shipped
recovery-first ordering forbids it and that ordering is correct.

**Mode B — embedded `record` (the default).** The field is `record`'s output,
so it cannot be validated before `record` runs.

- **`record` owns the producer invariant.** `record` must guarantee that it
  writes a valid `Apply.BaseCommit` — non-empty, object-format-correct,
  resolvable and reachable — **before its own first mutation**. `record`
  already resolves the base up front, including the `--auto` path
  (`PRD-record-auto-base` §3.3), so this is a precondition it is positioned to
  enforce; it is stated here as an obligation on `record`, not a new
  computation in `land`.
- **`land` re-validates immediately after `record` returns**, on the reloaded
  status, **before** any `land`-owned mutation — before the `landed at` note
  (`internal/cli/land.go:357`), before staging, before the commit.
- **If validation fails at that point**, `land` refuses with R23. **`record`'s
  artifacts persist**, because `record` completed as an **independent, already
  finished transaction**. The refusal message says so explicitly, and the
  acceptance rows say so too — no row may claim "mutating nothing" for this
  mode. `land` itself has still mutated nothing: no commit, no index change,
  no `landed at` note.

**Why the split rather than pre-validating in Mode B.** Pre-validating the
*old* value would be meaningless: `record` is expected to replace it, so a
stale-but-invalid value would refuse a landing that would have succeeded, and
a stale-but-valid value would not protect against `record` producing an
invalid one. Validating the *actual produced value* is the only check with
content.

**Unchanged.** `status.apply.base_commit` is still **never written by `land`**
— ADR-019 and PRD `land` §3.6 stand; this is a precondition, not a writeback,
and the field remains owned by `record` / auto-base resolution (ADR-016).
Every pre-existing `land` refusal, its ordering, its message and the entire
**successful** path are byte-unchanged.

**Object-format assumption, stated honestly.** tpatch declares no
hash-algorithm assumption elsewhere. Both the producer here and the reader in
D10 derive the accepted length from `git rev-parse --show-object-format` and
fail closed if it cannot be read.

---

## Amendment 1 rev-7 — the `replace-in-file` predicate (diagnostic use only)

Under D13 this predicate does not decide presence; it localises diagnostics.
For content `c`, search `S`, replacement `R`:

- `S == ""` ⇒ **unsupported** (E16: `strings.Replace(x,"",R,1)` inserts at the
  start).
- `R == ""` ⇒ **undecidable** — every `c` admits the preimage `S+c`; the
  judgement defers to patch authority.
- otherwise ⇒ true iff there exists an index `i` at which `R` occurs in `c`
  such that `pre := c[:i] + S + c[i+len(R):]` satisfies
  `strings.Replace(pre, S, R, 1) == c`. Every occurrence of `R` is tried.

| Predicate | decided | undecidable | false reds | false greens |
|---|---|---|---|---|
| rev-0 round trip | 56 784 | 0 | **204** | **15 933** |
| rev-1…rev-3 existential inverse | 52 416 | 4 368 | **0** | **0** |

`write-file` ⇒ bytes equal `op.Content`; `append-file` ⇒ content ends with
`op.Content`, and an **empty** `op.Content` is **undecidable**;
`ensure-directory` ⇒ the path exists and is a directory; unknown type ⇒
unsupported (`internal/workflow/verify.go:1030`). None of these certifies.

## Amendment 1 rev-7 — alternatives considered and rejected

1. **HEAD-only post-state predicates (rev-0)** — false-reds every landed
   `write-file` feature after any later edit; V7 aliases V8.
2. **Replay at `status.apply.base_commit`** — operator-mutable, possibly
   unreachable, unrelated to the attestation.
3. **Anchor C against the working tree (rev-1)** — E23.
4. **Anchor C against the real index** — same coupling class.
5. **Byte-exact tree comparison as the materialization test** — later edits are
   routine and harmless.
6. **Default-context reverse-check as the sole test** — 60 false reds / 184.
7. **`-C0` with `(0/0)` ignored (rev-1)** — E29: 2 false greens / 69.
8. **A stronger hunk-local corroboration instead of blocking on `(0/0)`** —
   not adopted: unprovable on the measured corpus.
9. **Recipe replay as the parent presence test (rev-1)** — circular.
10. **Whole-file byte equality as the parent presence test** — the rev-0
    defect.
11. **Skip-and-pass when anchor H is unavailable (rev-1)** — an unverifiable
    historical half is an unverified feature.
12. **Using the attestation candidate as the replay anchor (rev-1)** — E30.
    Narrowed by Amendment 4 D40: an exact attestation that passes the same
    `-C1` forward qualification is preferred; an unqualified attestation is
    still never used.
13. **Stop-at-first anchor selection (rev-2)** — contradicts the ambiguity
    rule it was paired with; D14 collects every qualifier first.
14. **Qualifying anchor candidates with the reverse ladder (rev-2)** — E34:
    the reverse check answers the inverted question and fails at exactly the
    tree a baseline needs to be.
15. **Broadening the anchor search to non-trailer commits** — invents
    attribution.
16. **Raw `--unified=3` duplicate comparison (rev-2)** — E36: rejects healthy
    cherry-pick and merge-back histories.
17. **Keeping `-U0` hunk ranges and the function suffix (rev-3)** — rejected on
    E45: it rejects a healthy cherry-pick applied at a different offset. Both
    are position metadata and are normalized to a bare `@@`; the resulting
    trade is measured and bounded in E46.
18. **Comparing `git patch-id` instead of normalized bytes** — `patch-id`
    ignores mode and binary changes that E37 shows the normalized form
    preserves, and ADR-018 exists because identical patch ids occur across
    features.
19. **Evaluating parent V10 at the target's anchor (rev-2)** — that tree may
    already contain the parent's postimage.
20. **Later-touch from current byte differences (rev-1)** — fires on the
    operator's own edits.
21. **Blocking on later-touch** — contradicts ADR-029 D6.
22. **Reading the live working tree when provenance is unavailable** — E11/E12:
    the measured false block. `recipe-provenance-unavailable` instead.
23. **Declaring Q15 unfixable "because no anchor exists" (rev-2)** — E42
    disproves it; `RecipeProvenance.BaseCommit` is the anchor.
24. **Adding a new provenance artifact for forward-mode V10** — unnecessary;
    the sidecar already exists and is hash-bound.
25. **Trusting provenance without the `recipe_sha256` binding** — accepted only
    for pre-v0.5.2 sidecars that omit the field, and reported as
    `provenance_hash_bound: false` rather than silently.
26. **A closure-only snapshot (rev-2)** — `loadLaterFeatureTouches` reads every
    feature, so ADR-029 ordering would be non-deterministic.
27. **Treating a shallow boundary as a root (rev-2)** — E38: identical `%P`
    and identical `read-tree` error text; the remediation would be wrong.
28. **Hardcoding a 40-hex commit-id rule** — E41: a SHA-256 repository uses 64.
29. **Letting `land` emit an unvalidated `Tpatch-Base-Commit`** — produces
    evidence the reader must reject; D19 refuses before the commit.
30. **Having `land` repair `status.apply.base_commit` itself** — that would
    make `land` a writer of a field ADR-016 owns; it refuses and points at
    `record` instead.
31. **Classifying a prose-quoted trailer line as `none`** — E31.
32. **`rev-list` for enumeration** — cannot emit `%B`.
33. **`--first-parent` reachability scoping** — misses merged side branches.
34. **Approximating a merge landing's anchor as `^1`** — E33.
35. **Reader errors degrading to `none`** — converts an unknown into a claim.
36. **A twelfth check for current materialization** — breaks the frozen
    vocabulary.
37. **A new `verified-landed` freshness label** — the four D5 labels stay
    mutually exclusive.
38. **Emitting `freshness_label` in the verify JSON report** — the shipped
    `VerifyReport` (`internal/workflow/verify.go:137-182`) has no such field.
39. **Leaving the `active`-parent inconsistency unresolved** — D13 decides it.
40. **Ownership-only evidence** — a swapped `post-apply.patch` whose content
    happens to be present would get a green verdict.
41. **An escape flag (`--assume-landed`)** — D3 already refuses hand-written
    claims.
42. **`C^{tree}^` as the parent-tree revision (rev-3)** — invalid syntax,
    measured (E43).
43. **Default-context (`-C3`) forward qualification (rev-3)** — E44: rejects a
    parent carrying an unrelated edit two lines from the hunk, which can
    dead-end the operator's own re-record-and-re-land remediation.
44. **`-C0` forward qualification** — over-permissive; it discards context
    entirely, the same setting D12 refuses in the reverse direction.
45. **`ListFeatures()` for the inventory (rev-3)** — silently skips unreadable
    features (`internal/store/store.go:226`), so an unreadable feature cannot
    be represented at all. `ListFeatureEntries` exists for exactly this.
46. **Allowing lazy promisor fetches during verification** — E47: git attempts
    the network and fails with a remote error instead of a classifiable local
    one, contradicting §1.3's offline-by-construction rule.
47. **Promising "mutating nothing" for the embedded-`record` land refusal
    (rev-3)** — `record` completes as an independent transaction before `land`
    can inspect its output, so the promise is unkeepable. D19 splits the
    contract by invocation mode instead.

## Amendment 1 rev-7 — consequences

**Positive**

- Anchor selection is exhaustive and self-consistent; the rev-2 stop-at-first
  contradiction is gone.
- Qualification asks the forward question, which is the one a baseline must
  answer.
- Healthy cherry-pick and merge-back histories are accepted (E36) without
  weakening mode/binary/rename semantics (E37).
- Every landed member is judged against its own baseline, so a parent's V10 is
  never compared against a tree that already contains its postimage.
- **Q15 is resolved**: forward-mode V10 gains a real, hash-bound anchor.
- Shallow and partial clones get correct classification and correct
  remediation instead of a wrong "re-land" instruction.
- `land` can no longer create evidence the reader must reject.
- The snapshot covers everything ADR-029 ordering reads.

**Negative / accepted trade-offs**

- The inventory is O(features) rather than O(closure); bounded and cached, but
  larger.
- Anchor collection costs one forward `apply --check` per candidate rather than
  stopping early; memoised per tree.
- `recipe-provenance-unavailable` is a new terminal failure for recipes that
  carry `preimage_hash` without a usable sidecar.
- The `(0/0)` block still costs 26 false reds per 151 present trees.
- `historical-anchor-unavailable` remains terminal.
- `active` closure widening changes verdicts for non-landed features.
- `land` gains a refusal path on legacy/corrupt status.

**Neutral**

- No lifecycle change, no new `FeatureState`, no new label, no new check ID,
  no new artifact, no store schema change, and `land`'s **successful** path is
  byte-unchanged.

## Amendment 1 rev-7 — references (verify-family anchors revalidated 2026-08-13 at `15560af`)

**Contract documents**

- `docs/prds/PRD-verify-freshness.md` §3.6, §4.3.6–4.3.9, §7.1
- `docs/prds/PRD-tpatch-land.md` §3.8, §6.2
- `docs/adrs/ADR-019-tpatch-land-trailer-block-schema.md`
- `docs/adrs/ADR-016-record-auto-base-resolution.md` — owner of
  `status.apply.base_commit`; D19 refuses rather than writes
- `docs/adrs/ADR-018-record-collision-detection-signature.md`
- `docs/adrs/ADR-029-write-file-recipe-safety.md` D1/D2/D4/D5/D6/D7/D8
- `docs/adrs/ADR-028-supersession-edge-model.md` D6
- `docs/adrs/ADR-031-rejected-feature-state-data-model.md`,
  `docs/adrs/ADR-032-feature-unapply-state-boundary.md`
- CHANGELOG v0.11.3 — the GH #2 fix D9 must not regress
- `docs/reconcile.md`

**Source anchors**

- `internal/workflow/verify.go:49-70` — eleven frozen check IDs (D8)
- `internal/workflow/verify.go:81` — `verifySchemaVersion`
- `internal/workflow/verify.go:125-135` — `postApplyVerifyStates` (D13)
- `internal/workflow/verify.go:137-182` — `VerifyReport` (no `freshness_label`)
- `internal/workflow/verify.go:313` — V10 appended last
- `internal/workflow/verify.go:323-324` — recipe/patch digests
- `internal/workflow/verify.go:347-357` — `--no-write` persistence gate
- `internal/workflow/verify.go:566-571` — `sha256Hex`
- `internal/workflow/verify_anchored.go:791-792` — V10 skip when V2 skipped (D15)
- `internal/workflow/verify_anchored.go:796-800`,
  `internal/workflow/verify_anchored.go:889-893` — supersession severity downgrade
- `internal/workflow/verify_anchored.go:847-850` — ADR-029 D4 legacy path (D15)
- `internal/workflow/verify_anchored.go:342-590` — `runAnchoredClosure`
- `internal/workflow/verify_anchored.go:389-391` — supersession exclusion (D13)
- `internal/workflow/verify_anchored.go:404` — `TopologicalOrder` call
- `internal/workflow/verify_anchored.go:439-464` — `HeadCommit` / `CreateShadow`
- `internal/workflow/verify_anchored.go:464` — deferred `PruneShadow`
- `internal/workflow/verify_anchored.go:621-756` — the closure replay loop
- `internal/workflow/verify_anchored.go:653-666` — the state switch `active` joins
- `internal/workflow/verify_anchored.go:476`,
  `internal/workflow/verify_anchored.go:547-553` — GH #2 snapshot + reset
- `internal/workflow/verify_anchored.go:556-580` — `git apply --check` (anchor H)
- `internal/workflow/verify_anchored.go:576` — the `run tpatch reconcile` string
- `internal/workflow/verify.go:988-995` — 1-based op index convention
- `internal/workflow/verify.go:997-1031` — `replayOpInShadow` op kinds
- `internal/workflow/verify_all.go:90-94` — `isPostApplyState` admits `active`
- `internal/workflow/writefile_safety.go:108-112` — V10 reads the live tree
- `internal/workflow/writefile_safety.go:176` — `isLowercaseHex`
- `internal/workflow/writefile_safety.go:380-388` — `laterTouchIndex` (D15)
- `internal/workflow/writefile_safety.go:409-442` — `loadLaterFeatureTouches`,
  `RequestedAt` ordering, `ListFeatures()` over the whole repo (D15/D17)
- `internal/workflow/writefile_safety.go:449-481` — `collectFeatureTouchedPaths`
- `internal/workflow/writefile_safety.go:489-498` — `checkLaterTouch`
- `internal/workflow/writefile_safety.go:571` — `DetectRecordLaterTouchWarnings`
- `internal/workflow/recipe_autogen.go:114-118` — autogen omits `preimage_hash`
- `internal/workflow/implement.go:30-34` — `RecipeProvenance` struct (D15/Q15)
- `internal/workflow/implement.go:220-238` — provenance writer (D15/Q15)
- `internal/workflow/implement.go:99` — `PreimageHash *string` pointer
  semantics
- `internal/cli/cobra.go:1285-1315` — `warnRecipeStale`, the shipped
  provenance consumer incl. the nil-`recipe_sha256` tolerance (D15)
- `internal/workflow/dependency_gate.go:97-98` — the gate accepts `active`
- `internal/store/patch_generations.go:52` — `TouchedPaths` (D15/D17)
- `internal/cli/land.go:66`, `:98` — the `--no-record` flag (D19)
- `internal/cli/land.go:392`, `:394`, `:397-400` — trailer production, the
  unvalidated `BaseCommit` read D19 fixes
- `internal/cli/land.go:1034-1043` — `readRecipeSHA`, whitespace → `none`
- `internal/cli/land_journal.go:31`, `:60` — gitignored `.tpatch/local/`
- `internal/gitutil/ignore.go:50-51` — `.tpatch/local/` ignore handling
- `internal/store/types.go:290-296` — `VerifyRecord` (unchanged)
- `internal/store/types.go:347` — `ApplySummary.BaseCommit`
- `internal/store/dag.go:107` — `TopologicalOrder`
- `internal/gitutil/gitutil.go:14` — `HeadCommit`
- `internal/gitutil/gitutil.go:828` — `IsAncestor` (D15/D19 reachability)
- `internal/gitutil/shadow.go:56` — `CreateShadow` accepts any commit-ish
- `internal/gitutil/patch_paths_strict.go:253` — `FilesInPatchStrict` (D18)
- `internal/workflow/verify_closure_replay_test.go:275` —
  `TestRunVerify_EquivalentRecipeAndPatchBothPass`, the GH #2 regression

---

# Amendment 2 (2026-11-06) — Read-only overlap assessment — GH #25 slices C1–C2

**Status of this amendment**: ACCEPTED for implementation by the operator's
GH #25 answers (2026-11-06, PRD
`docs/prds/PRD-overlap-verification-consolidation.md` §8 Q1–Q12). Adds
**D20–D27**. **No prior decision is reversed.** D12 (the `(0/0)` block), D13
(arbitration), D14 (anchor collection), D17 (one inventory, one
enumeration) and the persisted record (D3, `internal/store/types.go`
`VerifyRecord`) are unchanged. The D12 advisory vocabulary stays closed:
the assessment is a separate report field, not an advisory.

**Issue**: <https://github.com/tesseracode/tesserapatch/issues/25>
**Numbering**: the PRD's draft slice plan called Option A's semantic
amendment "Amendment 2". The operator ordered C before A (Q1), so C takes
Amendment 2 and A1's widening of anchor C, when it is drafted, becomes
Amendment 3.

## A2.0 Context

A parent feature creates a file; a hard-dependent child later rewrites it.
Both land with `exact` evidence. `tpatch verify <parent>` then fails at
`landed-content-absent`, because anchor C (D11/D12) correctly finds the
parent's postimage missing at `HEAD`. Verify cannot say why, and its R1
remediation tells the operator to re-record and re-land the parent, which is
wrong for this case. Amendment 2 adds an explanation that is computed in the
same run and never changes the verdict.

## Decision (Amendment 2, D20–D27)

**Design review.** Rev-1 of this amendment (2026-11-06) was judged UNSOUND by
an independent design review: a HEAD round-trip proved only that the
descendants' hunks are invertible, not that nothing else touched the paths;
the composition reread artifact files instead of the captured bytes; the
nested verify followed the live `HEAD`, pruned the descendant's existing
shadow worktrees and mutated shared evidence; E4 skipped non-overlapping
intermediates; and R26 could name a descendant for a Git failure. Rev-2,
below, closes each of those.

### D20. `overlap_assessment` is an explanation-only report field

`tpatch verify --json` gains an optional top-level object
`overlap_assessment` (omitted when no assessment ran). The report
`schema_version` moves `1.1` → `1.2` (additive). The object has:

| Field | Meaning |
|---|---|
| `class` | One of the four D22 classes. |
| `verdict_effect` | Always the constant `"none"`, so a reader cannot mistake the field for authority. |
| `detail` | A deterministic one-line explanation. |
| `failed_step` | Present only when a procedure step decided the class: `target-paths`, `candidates`, `eligibility`, `order`, `baseline`, `replay` or `compare`. |
| `descendants` | The candidates considered: `slug`, `attestation_commit` (when known), `evidence` (its landing-evidence state), and `failed_rule` + `detail` when that candidate is ineligible. |

The assessment **never** changes `verdict`, `exit_code`, `failed_at`,
`parent_slug`, any check's `passed`/`skipped`/`severity`/`anchor_results`,
the advisories, or the persisted `VerifyRecord`. It is **never written to
`status.json`** and no other command (apply, land, reconcile, status,
amend) reads it. The only check-row text it may change is the V8
remediation (D26). `verify --all` reports it inside each entry's embedded
report; aggregate counts and the aggregate exit code are unchanged (Q12).

### D21. Trigger: only a blocked anchor-C ladder on a landed target

The assessment runs only inside `foldAnchorC`
(`internal/workflow/verify_anchored.go`), after the target's own anchor-C
ladder has run, and never inside a nested E6 verify:

- `ladder.Blocked` → the full D22 procedure;
- `ladder.ContextDrift` → `class: context-only-drift` with no candidates
  (the existing R3 advisory is unchanged);
- every other outcome — materialized clean, a probe that could not run, a
  terminal evidence state, absent artifacts, an unavailable historical
  anchor, a static block failure, forward mode — emits **no** field.

The field is dropped (omitted) when the run's inventory re-statement
reports instability (D17) or when `HEAD` no longer resolves to the run's
captured commit after the assessment, so an assessment is never reported
against a state the run did not hold. Dropping a blocked ladder's
assessment restores the R1/R2 remediation it replaced (D26). A
`context-only-drift` assessment replaced no remediation, so dropping it
leaves V8's remediation as the run computed it — for example a
historical-anchor failure's text (code review rev-1 F4).

### D22. The closed class vocabulary and the procedure

Four classes: `recorded-descendant-evolution`, `context-only-drift`,
`unexplained-content-loss`, `invalid-or-missing-evidence`. For a blocked
ladder the class is decided by these steps, in order; the first step that
decides wins. `H` is the run's captured `HEAD` commit (D17) and `T` is the
target's attestation commit.

1. **Target paths** (`target-paths`). The target's canonical-patch paths
   are read with the strict parser
   (`gitutil.PathsAffectedByPatchStrict`) from the run's captured
   inventory bytes. A parse failure or an empty set →
   `unexplained-content-loss`. This call and step 2's are direct consumers
   of the GH #15 strict authority, registered by name in its parser
   call-site inventory (`TestRGAS0PatchParserCallsiteInventory`); they
   parse nothing themselves.
2. **Candidates** (`candidates`). A candidate is a feature, other than the
   target, that reaches the target through a chain of `hard` `depends_on`
   edges in the run inventory (Q4) **and** whose canonical patch touches at
   least one target path (E2/E3). A descendant whose patch is absent or
   empty changed nothing and is not a candidate; one whose patch cannot be
   read or parsed is a candidate that fails E2. No candidate →
   `unexplained-content-loss`. Edge-less features, soft edges, `supersedes`
   edges and later-touch advisories never make a candidate.
3. **Eligibility** (`eligibility`). Every candidate must pass, in this
   order:
   - **E1** — landing evidence `exact` with artifacts present.
     `duplicate-equivalent` does not qualify (Q11).
   - **E2** — its canonical patch parses (paths were needed in step 2).
   - **E4** — every hard edge on every chain from the candidate to the
     target is bound (Q3). For each chain member `X` (the candidate and
     every intermediate, overlapping or not): `X`'s captured
     `patch-generations.json` parses and validates, has at least one
     generation, its latest generation's `patch_sha256` equals the SHA-256
     of `X`'s captured canonical patch, and for each hard parent `Y` of `X`
     on such a chain the latest generation records a `hard` dependency
     whose `parent_patch_sha256` equals the SHA-256 of `Y`'s captured
     canonical patch. A missing manifest is a legacy feature and fails E4
     with that reason.
   - **E5** — its attestation commit differs from `T`, descends from `T`,
     and is an ancestor of `H`. If Git cannot answer either ancestry query,
     the step could not run: the class is `invalid-or-missing-evidence`
     with `failed_step: eligibility`, no descendant carries
     `failed_rule: E5`, and R26's execution form applies (D26; code review
     rev-1 F3).
   - **E6** — its own verify, run in the same run context under D23, has
     verdict `passed`. A persisted or earlier result is never used.
   Any ineligible candidate → `invalid-or-missing-evidence`, with every
   candidate listed in slug order and each failure named.
4. **Order** (`order`). The candidates are sorted by ancestry of their
   attestation commits. If any pair is not ordered by ancestry (parallel
   landings joined by a merge, or two candidates sharing one commit) →
   `unexplained-content-loss`; merge topologies are refused in v1 (Q2).
5. **Baseline** (`baseline`). A temp index (D11) is seeded from `T`, and
   the target's captured patch must pass the plain full-context reverse
   check there: the recorded postimage was present at its own landing. If
   it is not → `unexplained-content-loss` (no descendant can explain a
   postimage that never landed, so R1/R2 stay the answer).
6. **Replay** (`replay`). In landing order, each candidate's captured
   patch is applied forward to that index with full context, limited to
   the target paths (`git apply --cached --include=<literal path>`).
7. **Compare** (`compare`). The index must equal `H` on every target
   path. This binds provenance: `H`'s bytes on the target's paths are
   exactly `T`'s bytes evolved by the recorded descendants and nothing
   else, so a non-tpatch edit, a partial revert, or a landing commit that
   carried more than its patch on those paths is never explained.

   A step that answers "does not apply" or "differs" →
   `unexplained-content-loss` naming the step and, where relevant, the
   candidate. A Git command that could not run (an execution failure, a
   missing object) → `invalid-or-missing-evidence` naming the step.
8. Otherwise → `recorded-descendant-evolution`, with the descendants in
   landing order.

No step accepts `-C0`, `(0/0)` or any reduced-context match. No permutation
search is attempted. A candidate patch that renames a target path out of
the target set is not followed, so the compare step fails closed
(`unexplained-content-loss`).

### D23. Same-run nested verify is hermetic and read-only

E6 calls the ordinary single-feature pipeline with `NoWrite`. The nested
call:

- shares the run's immutable captures (D17) — inventory, enumeration,
  preflight and the probe memo tables — so the run's instability
  re-statement covers it;
- resolves every `HEAD` reference to `H`, the run's captured commit, rather
  than the live `HEAD`;
- works on a private deep copy of the landing-evidence memo, discarded
  afterwards, so no evidence state it writes can change how a later
  `verify --all` entry is classified;
- allocates its shadow worktrees under a run-owned name
  (`<slug>.overlap-<run nonce>`), so it never lists, reuses or prunes a
  shadow that belongs to the descendant or to another run;
- runs with the assessment disabled, so it cannot recurse;
- saves, clears and restores the run context's pending arbitration state
  around the call, so neither run sees the other's advisories or member
  baselines;
- is memoized per slug for the rest of the run.

### D24. Git surface

The procedure uses two new methods on the isolated temp index, both
through the offline evidence runner (`GIT_NO_LAZY_FETCH=1`, `LC_ALL=C`):
`git apply --cached --whitespace=nowarn [--include=<path>]... <patch>` and
`git diff-index --cached --quiet --ignore-submodules=none <rev> -- <paths>`,
plus the existing `read-tree` and `apply --check --cached --reverse`.
Gitlinks always compare: a `submodule.<name>.ignore` setting in
`.git/config` or `.gitmodules` cannot hide a changed submodule commit
(code review rev-1 F1). Every patch the
procedure applies or checks is the run's **captured** inventory bytes,
written to a run-owned temporary file in the D11 directory — never the
artifact file — so bytes that change mid-run cannot enter the assessment.
Every commit it names is `T`, `H` or a captured attestation commit, never
the symbolic `HEAD`. The temp index and the temporary patch files are
removed on every exit path. The working tree, the real index and
`.tpatch/` are never written (AC-6).

The same rule holds for the ordinary pipeline's own probes (code review
rev-1 F2): the anchor-C ladder at `HEAD`, the closure members' ladders,
D14 forward qualification and the historical V8 shadow apply check all
stage the run's captured bytes instead of passing the artifact path to
Git, and their memo keys include the bytes' SHA-256. A nested E6 verify
shares those memos with the run, so an artifact rewritten mid-run can
enter no probe and no memo entry that the nested verify or a later
`verify --all` entry reuses. Output is unchanged whenever the artifacts do
not change during the run.

On a platform whose command line cannot carry a path operand's bytes
unchanged (Windows: an operand that is not valid UTF-8), the included
apply and the compare refuse without running Git; the assessment is
`invalid-or-missing-evidence` and nothing is promoted (D49, "Platform
argv encoding").

### D25. Determinism

Same repository state → byte-identical `overlap_assessment` (AC-5).
Candidates are sorted by slug, then by landing order on success; `detail`
strings contain slugs, commit SHAs, rule names and repository-relative
paths only — never raw Git stderr, temp-file paths, the run nonce or
wall-clock time.

### D26. Remediation branches on the class (C2, Q8)

For a blocked ladder the V8 remediation that R1/R2 would carry is chosen by
class:

- `recorded-descendant-evolution` → **R25**: names the descendants and their
  attestation commits, states that verify still requires the feature's own
  postimage at `HEAD`, and says not to re-land or reconcile the feature to
  restore it.
- `invalid-or-missing-evidence` with an ineligible descendant → **R26**:
  names the first ineligible descendant and its rule, and says to verify or
  repair it first.
- `invalid-or-missing-evidence` from a step that could not run → **R26**'s
  execution form: names the step, states that no descendant was judged, and
  says to fix the repository or tool failure and re-run verify before
  deciding whether to re-land.
- `unexplained-content-loss` → R1/R2, unchanged.

The human report prints one line after the advisories,
`  ~ overlap assessment: <class> (explanation only; verdict unchanged)`,
followed by one line per descendant.

### D27. What this amendment does not do

It does not implement Option A (no verdict ever turns green), Option B
(consolidation), member-level explanation (C3, folded into GH #26, Q9), or
the warn-class downgrade for superseded originals (Q6). It adds no trailer
key, no evidence writer and no persisted field (PRD §9.3 M1–M5). It does not
change how the ordinary (non-nested) pipeline resolves `HEAD` or allocates
shadows. Its only change to the ordinary pipeline is D24's captured-bytes
staging, which changes no output for an artifact that is stable during the
run.

## Amendment 2 — consequences

- A blocked landed parent whose content was rewritten by a recorded,
  verified, generation-bound hard descendant now says so, and stops telling
  the operator to re-land it.
- A blocked run pays for one nested verify per candidate plus one temp-index
  replay. Unblocked runs pay nothing.
- Readers may still treat a class as authority. `verdict_effect: "none"`,
  the unchanged exit code and the R25 text exist to prevent that.
- A concurrent writer that moves `HEAD` and restores it within one run can
  still make the target's own ladder and the assessment observe different
  trees; the post-assessment `HEAD` check catches every movement that is not
  restored. Ordinary verify has the same exposure today.

# Amendment 3 (2026-11-06, ACCEPTED) — The current anchor explained by one recorded child — GH #25 A1

**Status of this amendment**: ACCEPTED (2026-11-06; independent design
review round 1 UNSOUND, round 2 APPROVED). The operator authorized slice A1 for
the 2026-11-06T16:37:59Z window, on the GH #25 answers (PRD
`docs/prds/PRD-overlap-verification-consolidation.md` §8: Q2 ancestry only,
merges refused; Q3 a generation snapshot is required; Q4 hard edges only;
Q5 ladder step 1 only; Q11 `duplicate-equivalent` may not explain; Q12).
Binding since design review round 2. Adds
**D28–D37**; D38–D39 stay unused. Revision 2 answers design review round 1
(UNSOUND, F1–F4): D36 pins every `HEAD`-dependent read to the captured
commit (F1), P10 refuses merge topologies (F2), P9 requires the child's
own current anchor to be full-context clean (F3), and D37 drains the
closure arbitration's pending state on its fail-fast path (F4).

**Issue**: <https://github.com/tesseracode/tesserapatch/issues/25>

**Changes to prior decisions.** Anchor C's meaning widens (D28). D20's
constant `verdict_effect` gains a second value, D12's closed advisory set
gains one code, and D26's R25 gains a reason clause (D32). D27's "no
verdict ever turns green" is narrowed to everything outside D30.
D36 replaces the run's remaining live-`HEAD` reads with the captured
commit, and D37 fixes how D13's arbitration hands over its pending state.
Unchanged: D12's `(0/0)` rule, D13, D14, D17, D21's trigger and drop rules,
D22's procedure, D23, D24, D25, ADR-019, and the shape of the persisted
`VerifyRecord`.

## A3.0 Context

After Amendment 2, the PRD §2.1 minimal case — a parent lands, its hard
child rewrites one of the parent's lines and lands — reports
`recorded-descendant-evolution`, but verify still exits 2 at
`landed-content-absent` (AC-1). AC-2 asks that the parent pass in exactly
that case, with the historical half still passing on its own and a
mandatory advisory naming the child. A1 is the minimal slice: one direct
hard child, ordered by ancestry. Chains (A2), member-level explanation
(A3, folded into GH #26) and consolidation (B) stay out.

## Decision (Amendment 3, D28–D35)

### D28. Anchor C: present at `HEAD`, or explained by one recorded child

The V8 current half passes when the target's postimage is present at
`HEAD` (D11/D12, unchanged), **or** when D30's conditions hold. In the
second case the half reports the new anchor result
`explained-by-descendant`, never `materialized-clean`, so a reader can
always tell which claim was made.

### D29. The proof is D22's forward composition, not the PRD's reverse sketch

The PRD §6.1 sketch reverse-applies the descendants from `HEAD` and then
checks the target. A1 uses Amendment 2's D22 procedure unchanged instead,
because it proves more: step 5 shows the target's postimage was present at
its own landing commit `T` (the PRD's step 5), and step 7 shows `HEAD`'s
bytes on every target path equal `T`'s bytes evolved by the recorded
descendants' captured patches and nothing else (the PRD's step 6). A
reverse round-trip from `HEAD` proves only that the hunks invert there; it
cannot see an unrecorded edit outside them, which is why Amendment 2 rev-1
was rejected. A1 adds no Git surface.

### D30. Promotion conditions

The V8 current half is promoted only when **all** of these hold. When any
fails, the run is exactly what Amendment 2 reports.

- **P1. Class.** `overlap_assessment.class` is
  `recorded-descendant-evolution`: D22 steps 1–8 succeeded, with E1, E2,
  E4, E5 and E6 for every candidate.
- **P2. Not dropped.** The assessment survived D21's two drop rules: the
  inventory re-statement found no instability, and `HEAD` still resolves
  to the run's captured commit. Promotion therefore runs after both checks
  (D33), never inside `foldAnchorC`.
- **P3. Not nested.** A nested E6 verify never assesses (D21/D23), so it
  can never promote: the explaining child must pass its own verify
  natively, as the PRD requires for A1. This holds by construction: a
  child whose own anchor C is red because its own child rewrote it
  cannot be built end to end, since that grandchild's closure
  arbitration already fails on the rewritten child. A unit guard runs the
  nested verify of a promotable target directly and requires it to stay
  blocked with no assessment.
- **P4. One descendant.** The assessment lists exactly one descendant.
  Several overlapping descendants, ordered or not, stay explanation-only
  (A2).
- **P5. A direct child.** That descendant has a `hard` `depends_on` edge
  naming the target in the run inventory. A descendant that reaches the
  target only through intermediates stays explanation-only (A2), even
  though E4 bound every edge.
- **P6. Exact target.** The target's own landing evidence is `exact`. A
  `duplicate-equivalent` target is not promoted, mirroring Q11 for
  descendants.
- **P7. Historical half passed.** V8's `anchor_results.historical` is
  `passed` — not `skipped`, not `failed`.
- **P8. Nothing else failed.** Anchor C's block is the run's only failure:
  `failed_at` is `landed-content-absent` and was set by the anchor-C fold,
  and no other non-skipped `block` or `block-abort` check failed. If the
  run is red for another reason it stays red, and `failed_at` keeps
  pointing at the first failure.
- **P9. The child is clean with full context.** The child's own nested
  verify (E6) reported `anchor_results.current: materialized-clean`.
  E6 accepts a child whose ladder passed only with reduced context (a
  `context-drift` advisory); that child's own hunks are present but its
  surroundings changed after it landed, so its paths are not proven to be
  exactly what it recorded. Such a child can still explain the target's
  block (Amendment 2), but it cannot pass the target's check.
- **P10. No merge in `T..H`.** `git rev-list --merges --max-count=1
  T..H` at the captured `H` lists nothing. GH #25 Q2 refuses merge
  topologies in v1: a child that reaches `H` through a merge's second
  parent, and an unrelated merge anywhere in `T..H`, both refuse. A Git
  error refuses (fail-closed). This is the only Git query promotion adds;
  it reads the captured commit, never the live `HEAD`.

"Linear ancestry" (PRD slice plan) is E5 for the single descendant (its
attestation commit differs from `T`, descends from `T` and is an ancestor
of `H`) together with P10. Revision 1 allowed merges elsewhere in `T..H`
on the strength of step 7's byte compare; design review round 1 (F2)
rejected that, because Q2 refuses merge topologies outright and the
byte compare does not show which side of a merge an edit came from.

### D31. What promotion changes

- **V8.** `passed: true`, `skipped: false`, `anchor_results.current:
  explained-by-descendant`, `anchor_results.historical` unchanged
  (`passed`), and no remediation (a passing check carries none).
- **`failed_at`.** Cleared, together with `parent_slug` (P8 guarantees
  that anchor C set it).
- **Advisory.** One `warn` advisory, code `explained-by-descendant`,
  `slug` the target, appended after every other advisory. Its message
  (R27) names the child, the child's attestation commit and the target's
  landing commit, and says not to re-land or reconcile the target and to
  change those paths through the child.
- **`overlap_assessment.verdict_effect`.** `current-anchor-passed`
  instead of `none`. The rest of the object is unchanged.
- **Verdict.** Recomputed from the checks as always, so a promoted run
  exits 0 and its persisted `VerifyRecord` has `passed: true`.

### D32. Vocabulary, schema and text

- The report `schema_version` moves `1.2` → `1.3`. The change is
  additive: one new `anchor_results.current` value, one new
  `verdict_effect` value and one new advisory code. Consumers that refuse
  unknown majors are unaffected.
- D12's closed advisory set gains `explained-by-descendant`, still
  `warn`, still unable to flip `passed` on its own. It exists only next to
  a promoted V8.
- **R25** (a `recorded-descendant-evolution` assessment that is not
  promoted) now states why the explanation cannot pass the check: several
  descendants (P4), a descendant that is not a direct child (P5), the
  target's evidence (P6), the historical half (P7), the child's own
  context drift (P9), a merge in `T..H` or a merge query that could not
  answer (P10), or another failure in the run (P8). It keeps naming the
  descendants and keeps "do NOT re-land or reconcile".
- The human line reads `(explains the current anchor; V8 passes)` for a
  promoted assessment and stays `(explanation only; verdict unchanged)`
  otherwise.

### D33. Where promotion runs

`RunVerify` promotes after the instability re-statement and the
`HEAD`-still-captured check, and before the verdict is computed. The fold
records whether P4–P7 held and whether it set `failed_at`; the promotion
step checks P1, P2 and P8 on the finished report. `verify --all` runs the
same pipeline per entry, so a promoted entry is the same report on its own
and under `--all` (D37 keeps an earlier entry's arbitration state out of
a later one). The fold checks P1, P4–P7 and P9 in that order, then P10,
and records the first reason that fails; R25 states it. Amendment 2's boundary stays: only verify reads the
assessment (`TestOverlapAssessmentHasNoConsumers`); other commands see
only the verdict and the persisted record.

### D34. Persisted record and other readers

The persisted `VerifyRecord` keeps its shape. A promoted target records
`passed: true`, so its freshness label becomes `verified-fresh`. That label
already ignores later `HEAD` changes until verify runs again; a change to
the child (for example a re-record without a re-land, N6) turns the target
red on the next verify (E4), not before. `verify --all` counts a promoted
entry as passed (Q12 kept C's counts unchanged; A1 changes the verdict on
purpose). PRD §9.3 M1–M5 hold: no trailer key, no evidence writer, no
`status.json` field, and the record never claims a historical-anchor pass
that was not computed in the same run (M3).

### D35. What this amendment does not do

No chains or multiple descendants (A2). No member-level or Fusion
explanation (A3; GH #26 Amendment 4). No consolidation (B). No change to
D22's classes or steps, to E1–E6, or to the advisory severity. Revision 1
also excluded any change to how the ordinary pipeline resolves `HEAD`;
D36 withdraws that exclusion.

### D36. The whole run reads the captured `HEAD`

Design review round 1 (F1) found that D21's drop check compares only the
start and the end of the run: `HEAD` can move to another commit and back
(A→B→A) in between. Before A1 a run that read B in one check stayed red
or produced only an explanation; with promotion it could turn green on a
mixture of two commits. So every `HEAD`-dependent read of the ordinary
pipeline now uses the commit captured when the run context is built:

- V4's ancestry adapter answers the validator's `HEAD` with the captured
  commit.
- V5's `satisfied_by` reachability and the blocked-ladder diagnostics
  already use `headRev()`, which now returns the captured commit whenever
  one was captured, and `HEAD` only when the capture failed (an empty or
  broken repository keeps the shipped handling).
- The landing-evidence trailer enumeration lists commits reachable from
  the captured commit (`EnumerateCommitTrailersAt`), so a commit added
  while the run starts is never evidence for it.

D21's end-of-run check stays: it still drops an assessment when `HEAD`
did not come back. With D36, a run that observed A→B→A has read only A.

### D37. Arbitration state is drained on both paths

D13's closure arbitration collects member advisories and member baselines
on the run context. Its fail-fast path returned before they were cleared,
so under `verify --all` the next entry inherited the previous entry's
member advisories (F4; the arbitration fail-fast leak from the backlog).
The dynamic phase now takes and clears both immediately after the
arbitration returns, whichever path it took. This is a pre-existing
defect, fixed here because promotion makes cross-entry state
verdict-relevant.

## Amendment 3 — tests (PRD §9, mutation-sensitive)

| # | Case | Expected | Mutation it catches |
|---|---|---|---|
| A3-T1 (AC-2) | Minimal case | Parent exits 0; V8 current `explained-by-descendant`, historical `passed`; `failed_at` empty; one `explained-by-descendant` advisory naming the child and its commit; `verdict_effect: current-anchor-passed`; the persisted record passes | No promotion; promotion without the advisory; `failed_at` kept |
| A3-T2 (AC-3) | Child verify | Unchanged, exit 0, no assessment | — |
| A3-T3 (AC-5/AC-6) | Same state twice | Byte-identical JSON; no write to the tree, index, `.tpatch/` or worktrees | — |
| A3-T4 (P4) | Two direct children, ordered: the first edits the parent's path outside its hunks, the second rewrites a parent line (each passes its own verify) | `recorded-descendant-evolution`, exit 2, R25 names the P4 reason | Promotion without the single-descendant check |
| A3-T5 (P5) | Grandchild through a non-overlapping intermediate | `recorded-descendant-evolution`, exit 2, R25 names the P5 reason | Promotion without the direct-edge check |
| A3-T6 (P3) | The nested verify of the minimal case's promotable parent, run directly | Blocked, no assessment, no promotion | Assessment or promotion inside a nested verify |
| A3-T7 (P2) | `HEAD` moves during the run; inventory changes during the run | Assessment dropped, exit 2, R1/R2 or R20 | Promotion before the drop checks |
| A3-T8 (P1/P4–P9) | The promotion conditions and the promotion step on synthetic inputs: each condition broken alone | No promotion, and the condition's own reason | Each condition removed |
| A3-T8b (P8) | Minimal case plus a malformed `recipe-coverage.json` (V11 fails at `block`) | Exit 2, R25 names the P8 reason | Promotion without checking the rest of the run |
| A3-T9 (N-matrix) | N1, N2, N5, N6, N7, N9, N12, N19, parallel landings, E5 execution failure | Unchanged: exit 2, Amendment 2's class | Promotion ignoring the class |
| A3-T10 | `verify --all` on the minimal case | Both pass; each entry equals its single run | Nested or cross-entry state leaking into promotion |
| A3-T11 (P9) | The child drifted in context on its own second path; it passes its own verify with `context-drift` | Parent exit 2, R25 names the P9 reason | Promotion without P9 |
| A3-T12 (P10) | The child reaches `HEAD` as a merge's second parent; separately, an unrelated merge after the child | Exit 2, R25 names the P10 merge reason | Promotion without P10 |
| A3-T13 (P10) | The merge query fails (Git shim) | Exit 2, R25 names the P10 query reason | Treating a failed query as merge-free |
| A3-T14 (D36) | `HEAD` moved after the run context was captured; a dependency satisfied only at the moved commit | V4 and V5 fail at the captured commit (controls at the moved commit pass) | V4 or V5 reading the live `HEAD` |
| A3-T15 (D36) | `HEAD` moves right after `rev-parse HEAD` (Git shim) | The trailer enumeration never lists the moved commit | Enumerating the live `HEAD` |
| A3-T16 (D37) | `verify --all` where one entry's arbitration records a member advisory and then fails fast; the next entry verifies right after | Every entry equals its single run | Draining the pending state only on the success path |
| A3-T17 (D34) | Minimal case with persistence | `status.json` records `passed: true` | Persisting before the promotion |

## Amendment 3 — consequences

- The GH #25 minimal case passes, with an advisory that tells the operator
  why and what not to do.
- A composition bug is now a false green, not a misleading explanation.
  P1–P8, the N-matrix and the mutants exist to prevent that; the scope is
  the smallest case D22 already proves byte-exactly.
- A child that deletes or wholly rewrites the target's file is an
  explained evolution: the target passes because `HEAD` is exactly what
  the recorded child made of it.
- A target now depends on its child's evidence: changing the child without
  re-landing it turns the target red. This is the coupling the PRD
  accepted (§6.1 risks).
- Any merge after the target's landing keeps it red until A2 or a later
  slice decides merge topologies (P10). This is deliberately conservative.
- A run reads one commit throughout (D36). A `HEAD` that moves and does
  not come back still drops the assessment (D21); one that comes back is
  harmless because no check read the intermediate commit.

---

# Amendment 4 (2026-11-06, ACCEPTED 2026-11-07) — Attestation-preferred anchor selection and the R14 split — GH #26

**Status of this amendment**: ACCEPTED 2026-11-07 at rev-4, after the
design review the operator requested on 2026-11-07 APPROVED it
(`docs/supervisor/LOG.md`); the operator scheduled slice N1 for the next
window. N1 was implemented on 2026-11-11 (`internal/workflow/verify_landed.go`,
tests in `internal/workflow/verify_anchor_selection_test.go`) and its code
review approved it. Its D44 measurement found differences that rev-4's
pins did not name; revision 5 answers them, and its design review
APPROVED it on 2026-11-11. N1 shipped in v0.21.0. The operator
scheduled N2 on 2026-11-11 and it was implemented that day
(`internal/workflow/verify_anchored.go`, remediation strings in
`internal/workflow/verify_landed.go`, tests in
`internal/workflow/verify_r14b_test.go`); its code review approved it and
it shipped in v0.22.0. The text below keeps the conditions it was proposed under. The operator's answers to
`docs/prds/PRD-historical-anchor-relanding.md` §9 (2026-11-06) approve its
semantics: option A (Q1), the newest qualifying exact attestation (Q2),
R14b with `failed_at` unchanged (Q3), A3 out of scope (Q5) and this
numbering (Q6). It becomes binding only after an independent design review
approves it and the operator schedules the slices: N1 implements D40, D41
and D44; N2 implements D42 and D43. Option D (the Fusion member-level
explanation, C3) follows N1–N2 (Q4) and needs its own amendment text and
design review; nothing here decides it.

**Revision 2 (2026-11-07)** answers design review rev-1 (NEEDS REVISION,
`docs/supervisor/LOG.md`): a shallow repository's "no" is undetermined
(F1, D43, T16); Amendment 3's promotion inputs follow D40 and are measured
(F2, D44, D45, T14); selection and ancestry aggregation are pinned by tests
that separate the wrong implementations (F3, D40, D42, T11, T12, T15);
forward-mode targets keep R14 (F4, D42, T13); code citations refreshed
(F5). T11–T16 are added here, not in the PRD.

**Revision 3 (2026-11-07)** answers design review rev-2 (NEEDS REVISION;
rev-1 F1, F4 and F5 closed): D43 is stated over the aggregate, so one yes
proves ancestry even when another query failed (rev-2 F1); D44 pins each
allowed difference with both rules' expected results, including T5's
red-to-red change of `failed_at` (rev-2 F2); T14 specifies its commit graph
and bindings, and its control passes E1, E4 and E5 so that only E6 can keep
it red (rev-2 F3).

**Revision 4 (2026-11-07)** answers design review rev-3 (NEEDS REVISION;
rev-2 F1 and F3 closed, no new false green): the oldest-first pins now
follow the code, where an arbitration failure skips only V8's historical
half while the current anchor and the overlap assessment still run (rev-3
F1); T14's E6 mutation is detected by the control's class and failing
rule, not its exit code, because P9 keeps it red either way (rev-3 F2).

**Revision 5 (2026-11-11)** answers N1's D44 measurement
(`docs/handoff/CURRENT.md`, SW-D9) and changes only D44. Every pinned
fixture matched its pin's verdict, `failed_at`, V7/V8 results and overlap
class, and no run changed its verdict without a moved anchor. The
measurement still blocked under rev-4, for three reasons that rev-5 now
names: (a) six runs of four unpinned fixtures differ exactly as T7 does:
AC-L29, AC-L36 and the two rev-2 duplicate-attestation tests. All four are
built by `RelandIdentical`, so every qualifier is an exact attestation of
one identity. (b) T7's own run also differs in two fields that rev-4's
"nothing else differs" did not name: the historical anchor's `commit` and
the target's own V10 member baseline. Both record the same selection as
the replay anchor. (c) T14 main also runs the child C's own verify. Its
change was implied, since E6 reads that verify, but not pinned. Rev-5 also
states how a difference in a run whose anchors did not move is told apart
from a harness artifact: by an A/A control. D40, the rest of the pass
criterion and every other pin are unchanged.

**Issue**: <https://github.com/tesseracode/tesserapatch/issues/26>
**Numbering**: Amendment 3 is reserved for GH #25 A1 (the anchor-C
widening, OV-D4) and is drafted after this text. So that neither draft is
renumbered, Amendment 3 takes **D28–D39** and this amendment takes
**D40–D45**; numbers Amendment 3 does not use stay unused. Measurements
are labelled **A4-E1…A4-E6**, so they cannot collide with Amendment 1's
closed E1–E47 index.

**Changes to prior decisions.** D14 step 4's selection rule changes for one
case: an exact attestation that qualifies (D40). Rejected alternative 12 is
narrowed, not reversed (D41). D13's R14 is split on ancestry (D42–D43).
Every other decision — D10 presence, D12, D14 steps 1–3, D15, D17, D18,
Amendment 2 — is unchanged.

## A4.0 Context

A child feature lands. Its hard parent later changes and lands again. The
child is genuinely unapplied, re-applied on the parent's new landing and
landed again with identical patch and recipe bytes. `tpatch verify <child>`
still exits 2 with `failed_at: parent-landing-drift` and R14 ("verify the
parent first"), which cannot help (GH #26; PRD §2.1, reproduced on
v0.18.0).

Both of the child's landings forward-qualify at `-C1` and have equal D18
identities, so D14 step 4 picks the **oldest**, the landing made before the
parent changed. D13 then probes the parent's **current** patch at that old
tree, where it is absent, and the member ladder blocks (PRD §2.2). Oldest-
first exists for E30: after a re-land on top of an existing landing, the
newest landing's parent already contains the patch and cannot be a replay
baseline. In GH #26 the newest landing's parent does qualify.

## A4.1 Empirical basis (scratch repository, git 2.55.0, macOS; removed afterwards)

Plain Git, reproducing D14's probes: the forward check is
`GIT_INDEX_FILE=<tmp> git read-tree C^` then
`git apply --check --cached -C1`; the member ladder's first rung is the
full-context `--reverse` check.

| ID | Observation | Consequence |
|---|---|---|
| A4-E1 | The child landed at `L1`; the parent changed and re-landed; the child was genuinely unapplied, re-applied and re-landed at `L2` with identical patch bytes. The child's patch forward-qualifies at `-C1` at both `L1^` and `L2^`, and the two landings' D18 normalized identities are equal. | Both are equal-identity qualifiers; today's step 4 picks `L1`. (D40) |
| A4-E2 | The parent's current canonical patch fails the full-context reverse check at `L1^` and passes it at `L2^`. | At the oldest-first anchor the member ladder blocks (R14); at the attestation it does not. (D40) |
| A4-E3 | E30 restated: after a further landing on top while the child stays applied, the child's patch does not forward-qualify at that landing's parent. | Such an attestation is not a qualifier, so D40 never selects it. (D41) |
| A4-E4 | The parent's re-landing commit is not an ancestor of `L1^` (`git merge-base --is-ancestor` exit 1) and is an ancestor of `L2^` (exit 0). | Ancestry separates "the parent's current landing is not in the history of the child's baseline" from the R14 case. Non-ancestry does not prove the baseline is older: on a divergent branch the two commits are incomparable. (D42) |
| A4-E5 | A descendant rewrites the parent's line and a later child lands on top. The parent's current patch blocks at the child's anchor, and the parent's landing **is** an ancestor of that anchor. | The R14 (Fusion) case; R14 stays. (D42) |
| A4-E6 | `git merge-base --is-ancestor` naming an object the repository lacks exits 128 (`fatal: Not a valid commit name …`), neither 0 nor 1. | An ancestry query can fail to answer; that must not read as "not an ancestor". (D43) |

## Decision (Amendment 4, D40–D45)

### D40. D14 step 4 prefers a qualifying exact attestation

D14 step 4 becomes:

> 4. **Select.** Let *A* be the qualifiers from step 3 that are **exact
>    attestation commits** of the feature: commits whose patch, recipe and
>    base-commit trailers all match the snapshot, the test D10 already
>    applies for `landing_evidence` (one commit for `exact`, each duplicate
>    for `duplicate-equivalent`;
>    `internal/workflow/verify_landed.go:885-891`, `:900-948`). If *A* is
>    non-empty, select its **newest** member: the last in the enumeration's
>    `--topo-order --reverse` order. Otherwise take the first qualifier in
>    that order, as before. Final tie-break unchanged.

- **Steps 1–3 are unchanged** (`internal/workflow/verify_landed.go:1259-1318`).
  Every candidate is collected and qualified, and identities are compared
  across all qualifiers, before any selection. Non-equivalent qualifiers
  stay terminal even when an attestation qualifies (PRD T6).
  Non-equivalent exact attestations are `ambiguous` evidence and terminal
  before anchor selection runs (PRD T6b).
- **A probe that cannot run** still aborts resolution
  (`internal/workflow/verify_landed.go:1282-1287`); it is never read as
  "does not qualify", so it can never fall back to oldest-first silently
  (PRD T8).
- **Only exact attestations are preferred.** When *A* is non-empty the
  selection is among *A* only: a later qualifier that is not an exact
  attestation (for example a landing whose recipe trailer predates the
  snapshot but whose change is equivalent) never displaces an earlier
  exact attestation (T11).
- **Merge landings** are never collected (step 1(c)), so a merge-landing
  attestation is never preferred.
- **No new Git call.** *A* is computed from the run's single snapshot and
  enumeration (D17).
- **Members follow the same rule.** Anchor resolution is shared and
  memoised per slug, so each landed closure member's anchor, and V10's
  member baselines (D15), use D40 too.
- **Reporting is unchanged.** `landing_evidence.attestation_commit` keeps
  its D10 meaning (for `duplicate-equivalent`, the first exact match), and
  `baseline.historical_anchor.replay_anchor_commit` names the selected
  landing. For `exact` with a qualifying attestation they are equal. No
  field is added and the report schema does not change.
- **Why the newest exact attestation (Q2).** ADR-019 tells trailer
  consumers to pick the most recent of a re-landed slug's commits
  (`ADR-019-tpatch-land-trailer-block-schema.md:64-69`). Every member of
  *A* carries the recorded base trailer and passed the same forward check,
  so the newest is the latest landing that still accepts the recorded
  patch.

### D41. Rejected alternative 12 is narrowed, not reversed

Alternative 12 rejected using the attestation as the replay anchor
**unconditionally**, because its parent may already contain the patch
(E30). D40 uses an attestation only after it passes the same `-C1` forward
qualification as every other candidate. When it does not (E30, A4-E3),
selection is oldest-first exactly as before. Alternative 12 carries a
pointer to D40 since acceptance (2026-11-07).

### D42. R14 splits on ancestry (R14b)

In closure arbitration (D13), when a landed hard member's ladder blocks at
the target's anchor tree
(`internal/workflow/verify_anchored.go:740-742`), verify asks, through the
existing offline ancestry gateway
(`internal/workflow/verify_gitgate.go:73`), whether **any** of the member's
exact attestation commits (one for `exact`, each duplicate for
`duplicate-equivalent`) equals the target's anchor commit or is an
ancestor of it. The anchor is the replay landing's parent: the tree the
target was applied on.

- **None is** → **R14b**. It names the target's replay anchor commit and
  the member's reported attestation commit, states that no exact landing
  of the member is in the history of the target's replay baseline (the
  target was applied before that landing, or on a branch that never
  contained it) and that verifying the member will not help, and
  recommends genuinely unapplying the target,
  re-applying it on the member's current landing, and recording and landing
  it again. Under D40 that new landing's parent qualifies and becomes the
  anchor (A4-E1, A4-E2).
- **At least one is** → R14, unchanged: the member's content landed in the
  anchor's history and is absent there (the Fusion case, A4-E5).
- **Landed targets only.** The split applies only when the target is
  verified in landed mode, where the anchor tree is its historical replay
  anchor (`internal/workflow/verify_anchored.go:481-495`). A target verified
  in forward mode (evidence `none`) arbitrates at the captured `HEAD`, has
  no replay anchor to name, and keeps R14 unchanged with no ancestry query
  (T13).
- **Aggregation.** Every exact attestation of the member is queried, not
  only the reported `attestation_commit` (T12). The outcome depends only on
  the set of answers, never on their order: any **yes** → R14; otherwise
  any undetermined answer (D43) → R14b's undetermined form; otherwise
  (every answer a determined **no**) → R14b. A yes may stop the remaining
  queries because it decides the outcome whatever they answer; an
  undetermined answer may not (T15).

`failed_at` stays `parent-landing-drift`. Verdict, exit code, checks,
advisories and the persisted record are unchanged; only the remediation
text changes.

### D43. An ancestry query that cannot answer makes no ancestry claim

A query Git cannot answer (A4-E6: an exit status other than 0 or 1,
including a missing object under `GIT_NO_LAZY_FETCH=1`) supplies **no
answer**: it is read as neither yes nor no. D42's predicate is existential
(*some* exact landing of the member is in the anchor's history), so a yes
from another query proves it whatever the failed query would have said,
and R14 stands (T15). When no query answered yes and at least one could not
answer, verify emits **R14b's undetermined form**: it names the member and
the target's replay anchor, states that verify could not determine whether
any exact landing of the member is in the anchor's history and therefore
judged neither case, and says to restore the repository's history (for
example `git fetch --refetch`, or unshallow) and run verify again. R14
needs at least one yes and R14b's ancestry claim needs every query to have
answered a determined no; neither is ever inferred from a query that did
not answer. `failed_at` stays `parent-landing-drift` (Q3). This mirrors
Amendment 2's R26 execution form (D26): a query that could not run is never
reported as an answer.

**Shallow repositories.** In a shallow repository (the run's preflight
`git rev-parse --is-shallow-repository`, `internal/gitutil/trailers.go:153`),
a **no** (exit 1) is undetermined too, and is aggregated as one (D42):
traversal stops at the graft boundary, so Git can answer no for a landing that the full history places
in the anchor's history. A **yes** stays decisive, because the path Git
found exists. The repository-level flag is used, not a per-commit boundary
test, because the cut can lie anywhere between the two commits (T16).

### D44. Measure before release (N1)

D40 changes the replay tree of a run whose qualifying exact attestation is
not the oldest qualifier, for the target and for every landed closure
member and nested child that shares anchor resolution (D45). Equal identity
means both trees accept the same change, so such a run can newly fail only
if the newer tree breaks the target's recipe replay (V7, V8's historical
half) or a member's ladder or V10 baseline, and can newly pass or be
promoted only through those same inputs. Before N1 is released:

1. every verify fixture in the repository runs under both selection rules.
   For each run the measurement records the verdict, `failed_at`, the
   remediation, `anchor_results` (historical and current),
   `baseline.historical_anchor.replay_anchor_commit` of the target and
   each landed member, Amendment 3's promotion
   (`explained-by-descendant`) and the nested E6 verdicts;
2. GH #26's t3code `5ce5d79` reproduction is re-run read-only on the N1
   build and the four roots' results are recorded.

**Pass criterion.** A difference between the two rules is allowed only when
(a) a selected replay anchor (the target's, a member's or a nested
child's) moved from the oldest qualifier to a newer exact attestation, and
(b) the fixture is pinned below and each rule's result equals its pin. A
run whose anchors did not move must be identical under both rules. Every
other difference blocks N1, in either direction: a green that turns red; a
red that turns green, or a new promotion, without a moved anchor; or a
changed verdict, anchor result, `failed_at` or remediation that no pin
names. A blocking difference is resolved by revising this amendment and
repeating its design review, not by the N1 code review alone.

**Harness artifacts (rev-5).** Running both rules on one fixture needs a
shadow run beside the real one, and the shadow can change what the real
run sees. It consumes a fault that a test injects only once. It never
writes, while the real run persists. In `verify --all` it can also observe
the real run's writes. A difference in a run whose anchors did not move
counts as such an artifact, not as a rule difference, only when an A/A
control reproduces it. The A/A control is the same harness with D40 on both
sides; it must record a difference for the same test, feature, mode and call
number, with each side's report equal to the measured run's, field for
field, apart from commit IDs and temporary paths, which change with every
fixture build. Any other such difference blocks. A test that fails only under the harness must fail the
same way in the A/A control.

| Fixture | Oldest-first (today) | D40 |
|---|---|---|
| T1 | Exit 2, `parent-landing-drift`, R14. Arbitration fails before the historical half replays (`internal/workflow/verify_anchored.go:513-519`, `:669-674`): V7 failed, V8's historical half `skipped`. The current anchor is still evaluated (`:276-280`): `materialized-clean`. | Exit 0. V7 passed; V8 historical `passed`, current `materialized-clean`; replay anchor = the attestation. |
| T5 | Exit 2, `parent-landing-drift`, R14. V7 failed; V8 failed with historical `skipped`, current `absent`; the overlap assessment runs (`:311-328`) and finds no recorded descendant (`unexplained-content-loss`). | Exit 2, `landed-content-absent`. V7 passed; V8 failed with historical `passed`, current `absent`; the same assessment. |
| T7 | Exit 0; replay anchor = the older exact attestation. | Exit 0; replay anchor = the newer. The historical anchor's `commit` and the target's own V10 member baseline record the same selection and move with it (rev-5). Nothing else differs. |
| T7-class (rev-5) | AC-L29 (two identical re-landings, so three qualifiers), AC-L36 (one identical re-landing, verified three times) and the precondition run of `newDuplicateAttestationFixture` (`TestRev2_DuplicateAttestationGenericDiffFailureIsUnavailable`, `TestRev2_DuplicateAttestationMissingObjectIsHistoryIncomplete`). `RelandIdentical` re-lands the same change with the same trailer block, so every qualifier is an exact attestation of one identity. As T7, at the oldest. | As T7, at the newest. |
| T14 main | Exit 2, `parent-landing-drift`: the target's arbitration fails at T1, where P2's patch is absent. V7 failed; V8 failed with historical `skipped`, current `absent`. The assessment runs: C passes E1, E2, E4 and E5 and fails E6 (its nested verify also selects C1 and fails), so the class is `invalid-or-missing-evidence`. No promotion. | Exit 0, promoted: V8 historical `passed`, current `explained-by-descendant`; `failed_at` empty. |
| T14 main, C's own verify (rev-5) | Exit 2, `parent-landing-drift`: C's anchor is C1, where P2's patch is absent. V7 failed; V8 historical `skipped`, current `materialized-clean`. This is the verify E6 reads. | Exit 0; replay anchor = C2. V7 passed; V8 historical `passed`, current `materialized-clean`. |
| T14 control | As T14 main. | Exit 2, `landed-content-absent`. V8 failed with historical `passed`, current `absent`; class `invalid-or-missing-evidence`, with E6 the child's only failing rule. |

T11 needs no pin: its exact attestation is also its oldest qualifier, so
both rules select it and its runs must be identical.

### D45. What this amendment does not do

- No option B (generation-bound landing observation), no option D (C3
  member-level explanation, after N1–N2 under its own amendment) and no A3
  (member-level authority, out of scope).
- No new trailer, generation kind, persisted field or report field; no
  report schema change.
- No change to `landing_evidence` semantics, `-C1` qualification, the
  identity compare, anchor C, D10 presence or V10's rule.
- **Amendment 3's conditions are unchanged, but two of their inputs follow
  D40.** P7 reads V8's historical half, which replays at the D40-selected
  anchor, and E6/P9 read the explaining child's own nested verify, whose
  anchor and member ladders use D40 too. A run that is red today can
  therefore be promoted to `explained-by-descendant` after N1 when the
  target or the explaining child is a genuine GH #26 re-landing. That is
  intended — each input equals what a single verify of that feature
  reports — and D44 measures it; T14 pins it with a negative control.

## Amendment 4 — tests (PRD §7, mutation-sensitive)

Each fixture must fail under the named mutation. T1–T4 also run under
`verify --all`, and each embedded report must equal its single run.

| # | Fixture | Expected | Mutation that must fail it | Decision |
|---|---|---|---|---|
| T1 | GH #26: child genuinely unapplied, re-applied and re-landed with identical bytes after the parent re-landed. | Pass; replay anchor = attestation. | Oldest-first restored. | D40 |
| T2 | E30: a further landing on top of an existing landing. | Pass; replay anchor = the earlier landing. | Attestation used without qualification. | D41 |
| T3 | Parent re-landed; child not re-landed. | Exit 2, `parent-landing-drift`, R14b naming both commits. | Ancestry query dropped (R14 always). | D42 |
| T4 | Member ladder blocks and the member's attestation is an ancestor of the anchor. | R14 unchanged. | R14b always. | D42 |
| T5 | T1 plus a later unrecorded edit at `HEAD` on the child's path. | Exit 2 at the current anchor. | Anchor C skipped when anchor H passes. | D45 |
| T6 | A qualifying exact attestation plus a stale-trailer landing that forward-qualifies with a non-equivalent identity. | Terminal `historical-anchor-unavailable`. | Identity compare skipped when the attestation qualifies. | D40 |
| T6b | Two exact attestations with non-equivalent identities. | `failed_at: landing-evidence`, R7; D40 never runs. | D40 runs before evidence classification. | D40 |
| T7 | `duplicate-equivalent`, no hard parent: two exact attestations, both qualifying. | Replay anchor = the newer. | Oldest among *A*. | D40 |
| T8 | The forward check cannot run on the attestation candidate. | Reader-failure state, as today. | The error read as "does not qualify". | D40 |
| T10 | Divergent branch: the target was applied and landed on a branch that never contained the member's current landing, then merged (the member landing reachable only through a merge's non-first parent, `internal/gitutil/trailers.go:286-289`). | R14b; its text claims only that no exact member landing is in the baseline's history, never that the baseline is older. | R14b text restored to "predates". | D42 |
| T9 | T3 with D42's ancestry query failing (simulated Git failure). | R14b's undetermined form; `failed_at` unchanged. | The failure read as "not an ancestor" (R14b's claim) or as "ancestor" (R14). | D43 |
| T11 | An `exact` attestation qualifies; a later single-parent landing of the slug with a stale recipe trailer forward-qualifies with an equal identity. | Replay anchor = the exact attestation. | The newest qualifier selected whenever *A* is non-empty. | D40 |
| T12 | `duplicate-equivalent` member: the reported `attestation_commit` is not in the target anchor's history; the other exact attestation is. | R14 unchanged. | Only `attestation_commit` queried (R14b). | D42 |
| T13 | Forward-mode target (evidence `none`) whose landed hard parent's patch is reverted at `HEAD`. | R14 unchanged; no ancestry query runs. | The split applied in forward mode (R14b naming a replay anchor). | D42 |
| T14 | Amendment 3 combined. Hard chain P → T → C (T is the target; C, its one recorded child, has T as hard parent; T has P). The patch bytes of T and C never change. P lands (P1); T lands (T1); C lands (C1), rewriting lines T added. C and T are then unapplied, P re-lands with a changed patch that touches only its own lines (P2), T is re-applied and re-lands (T2), and C is re-applied and re-lands (C2). Each re-application records a new base, so T2 and C2 are the only exact attestations. C's latest generation binds T's unchanged patch, so E4 holds without any re-record refreshing it; the fixture writes both manifests explicitly. Control: identical, except that C is re-applied by a commit with no `Tpatch-Feature` trailer and C2 lands on top of it, so (as in A4-E3) C2's parent already contains C's patch, C2 does not qualify and C's anchor falls back to C1, where P2's patch is absent. Both cases first assert E1 (C `exact`), E4, E5 (C2 descends from T2 and is an ancestor of `H`), the target's clean historical half (P7), and that C's own verify reports its current anchor `materialized-clean`. | Main: under D40 the child's nested verify passes and the target is promoted (`explained-by-descendant`). Control: the target stays red; class `invalid-or-missing-evidence`, with E6 the child's only failing rule. | Nested E6 anchor selected oldest-first (the main case stays red), or E6 dropped from eligibility (the control's class becomes `recorded-descendant-evolution`; P9 still keeps it red, because a failed nested verify never reports its current anchor clean, `internal/workflow/verify_overlap.go:601-614`, so the control asserts the class and failing rule, not the exit code). | D40, D45 |
| T15 | Member with two exact attestations whose ancestry queries answer {failure, yes} and {failure, no}, each in both enumeration orders. | {failure, yes} → R14; {failure, no} → R14b's undetermined form; identical in both orders. | The first answer decides, or querying stops at the first failure. | D42, D43 |
| T16 | Shallow clone: the member's exact landing and the target's anchor are both present, with their parents, above the graft boundary, but the history joining them is cut (the landing is reachable from `HEAD` by a shorter path), so `--is-ancestor` exits 1. Control: the same history unshallowed. | Shallow: R14b's undetermined form. Control: R14. | A shallow **no** read as determined (R14b's claim). | D43 |

## Amendment 4 — consequences

- A genuinely re-landed child (GH #26) verifies against the base it was
  landed on.
- A child that really is older than its parent's current landing gets a
  remediation that names both commits and an action that works.
- Some passing runs replay at a newer tree; D44 measures them before
  release.
- A shallow repository gets R14b's undetermined form instead of an
  ancestry claim it cannot support.
- Cost: D40 adds no Git call; D42 adds at most one ancestry query per exact
  attestation of a member (stopping at the first yes), and only when the
  target is in landed mode and that member's ladder has already blocked.

---

# Amendment 5 (2026-11-29; ACCEPTED 2026-11-30 at rev-17) — Historical closure: a landed hard parent's postimage explained by recorded linear landings — GH #25 A3

**Status of this amendment**: PROPOSED 2026-11-29; **ACCEPTED 2026-11-30 at rev-17** (`262949c`; fresh independent review APPROVED WITH NOTES, report `bin/a3-contract-rev17-review-20261130/review-result.txt`, SHA-256 `202f87e6…3857`; LOW notes R17-1 and R17-2 applied at acceptance under U16-71, with no rule, row, token or test change). Rev-18 (2026-12-07) records implementation adjudications U16-97 (A5-T118 release comparator host Git), U16-98 (D49 platform argv encoding) and U16-99 (A5-T141(c) distinct allocation). Rev-19 (2026-12-07) addresses that review's R18-1–R18-5 under U16-103. A fresh contract review of rev-19 returned APPROVED WITH NOTES (report `bin/a3-contract-rev19-review/report.md`, SHA-256 `8e246c44…0f0b`; three LOW notes). Rev-20 (2026-12-07) applies those notes, R19-1–R19-3, and the raw seam's `closeObject` rename under U16-107, with no rule, row, token or test obligation change. The operator ratified U16-98 on 2026-12-08 (U16-117), the only stated condition on rev-18 to rev-20, which are ACCEPTED from that date. Rev-21 (2026-12-08) records that acceptance and, under U16-118, narrows D56's GH #17 clause to one exact duplicate skip; rev-21 is ACCEPTED under U16-121 after independent review of `59c7a1e8` (APPROVED WITH NOTES, report `bin/a3-u16-118-review/report.md`, SHA-256 `3972a6e4…6f81`). This accepts the inventory policy, not A3 for release.
The independent design review approved rev-17, and the operator's
2026-11-30 unattended-window authorization schedules the slice for
implementation (no release gate in that window, U16-55).
- On 2026-11-29 the operator authorized drafting slice A3
  (`docs/prds/PRD-overlap-verification-consolidation.md` §6.1) as this
  amendment, and accepted explaining landings with or without a hard edge
  to the member, provided exact evidence and the ordered byte-and-mode
  proof hold (D50). PRD §9.2 N12 ("red in v1, pending Q4") therefore does
  not apply to A3.
- Rev-1 was committed as `1a8bbef`. An independent contract review the
  same day returned NEEDS REVISION with findings F1–F9 and an R28
  addition. Rev-2 resolves each one; A5.2 maps them.
- Rev-2 (`16a8df1`) received NEEDS REVISION on delta review N1–N6.
  Rev-3 addresses those findings, including the operator's selector
  refusal decision and the supervisor's shared-helper Unicode correction.
- Rev-3 (`12a3123`) received NEEDS REVISION on R3-1–R3-4. Rev-4
  implements operator confirmation 11 as an ASCII-only A3 dependency
  boundary; keeps shared D18/V10 unchanged; specifies lossless E-series
  includes, per-context admission and sticky A3 invalidation. The
  supervisor ruled out a release in this window; this remains a contract.
- Rev-4 (`bfc5a84`) received NEEDS REVISION. Rev-5 answers R4-1–R4-7
  under U16-4–U16-8 (A5.2). U16-9 is rescinded: U16-10 requires
  fresh independent review and recorded, pinned approval of the contract
  **before** implementation. Neither this draft nor an isolated checkout
  authorizes implementation.
- Rev-5 (`e6b70c2`) received NEEDS REVISION on R5-1 (canonical ASCII
  case and Unicode aliases of existing tree entries) and R5-2 (one cite
  range). Rev-6 implements the supervisor's binding decisions U16-11
  (an A3-only alias admission step, R29 `path-alias-hazard`) and U16-12
  (A5.2, D48 "Alias admission"). The U16-10 order still holds: fresh
  review and pinned approval before implementation.
- The operator then confirmed the remaining choices, recorded in
  `docs/handoff/CURRENT.md` ("Amendment 5 operator confirmations"):
  - fixed bounds for v0.23.0 (D47–D50);
  - schema 1.4 with `closure_explanations` and a mandatory warning, and
    no migration or backfill (D52);
  - a linear first-parent walk with one batched `diff-tree`, and no
    bisection (D47, D49);
  - shallow clones are attempted when the needed commits are present
    (D47);
  - a `HEAD` move withdraws the explanation (D54);
  - an explaining feature must be applied or active, landed exactly once
    and on its current generation (D50);
  - A1/E6 may accept a descendant whose own verify passed only through
    A3, provided the parent's overlap result discloses it (review F3,
    D55).

Rev-7 (`975da48`) received NEEDS REVISION on R7-1–R7-3. Rev-8
implements U16-19–U16-22: phase-scoped observation handles, exact
first-provisional-member failure output, and explicit dormant/forward
capture costs. The R7 map in A5.2 closes the R6-9 test-partition gap
and R6-5's lifetime gap in the proposal, not by runtime evidence.

Rev-8 (`9f09ac5`) received NEEDS REVISION on R8-1–R8-4. Rev-9
implements U16-23–U16-26: a resolved no-follow W1 identity observation
before `os.OpenRoot` with distinct equal/changed/unavailable outcomes
(closing R6-5's remaining W1 gap), a private cleanup-owner outcome that
keeps released public behavior for verify's own final prune, and two
test-oracle splits. All earlier closed proof rules remain unchanged.
Fresh independent review and pinned approval still precede
implementation (U16-10).

Rev-9 (`5b8e256`) received NEEDS REVISION on R9-1–R9-5. Rev-10
implements U16-27–U16-31 (U16-32 is the supervisor's process decision):
- Equal is authorized only by a distinguishing `FileIdInfo` (Windows) or
  `Stat_t` (Unix) ID read from the same no-follow object.
- One AE3 root outcome table governs root failures: only affirmative
  loss or change latches D54, and every other failure refuses locally.
- A delayed finalizer targets the captured pathname rather than the newest owner match (ownership and receipt corrected in rev-11).
- W1's post-open pathname recheck is restored, priced at most ten
  identity observations per allocation.
- The deterministic seam sits below raw metadata acquisition, with an
  adapter source guard and named mutations.

Rev-10 (`9479633`) received NEEDS REVISION. Rev-11 distinguishes the
allocation tuple used for cleanup and Git-context binding from the
three physical evidence phases. It keeps rev-10's distinguishing ID and
W1 recheck, and makes no atomic deletion or publication guarantee.
The R10 map records U16-33–U16-39; U16-40 requires a new pin and fresh review.

Rev-11 (`2bcc767`) received NEEDS REVISION on R11-1–R11-5; R10-1, R10-2
and R10-4–R10-8 were closed and keep their resolutions. Rev-12
implements U16-41–U16-45 (U16-46 is the supervisor's process decision):
one ordered bracket that encloses the registration reads, a local
refusal for a noncanonical caller spelling, whole-assessment withdrawal
on a multi-descendant publishing Local, T118's explicit 1.3 → 1.4
schema lift, and acquisition counted outside W. Counts stay at 25 R29
tokens and 10 sub-reasons.

Rev-12 (`5b6bbea`) received NEEDS REVISION on R12-1 and R12-2; R11-1
and R11-3–R11-5 were closed and keep their resolutions, and U16-49
accepted rev-12's three deviations. Rev-13 implements U16-47 and U16-48
(U16-50 is the supervisor's process decision): a refusal-only
directory-entry stage after `EvalSymlinks`, so case and
Unicode-normalization aliases refuse locally as U16-42 promised, and
m7's oracle corrected to T141(e′) plus (g). Counts stay at 25 R29
tokens and 10 sub-reasons.

Rev-13 (`9fc4b9f`) received NEEDS REVISION on R13-1–R13-4; R12-1 and
R12-2 were closed and keep their resolutions, and its m8 and UNC/device
deviations were accepted. Rev-14 implements U16-51–U16-54 (U16-55 is
the supervisor's process decision): an uncleaned `EvalSymlinks` check
when `<root-common>` is established, so a non-Git symlink cancelled by
`..` refuses locally instead of steering steps 5 and 6 to the wrong
repository; m9 and T142(b′); wording fixes; the mount/firmlink and NFD
disclosures; a host-independent Windows volume classifier; and one
listing per distinct parent. Counts stay at 25 R29 tokens and 10
sub-reasons.

Rev-14 (`f486d0f`) received NEEDS REVISION on R14-1 (HIGH) and R14-2
(LOW). R13-2–R13-4 were closed and keep their resolutions; R13-1 holds
for the static layout; deviations D-2 (the `.git`-directory layout) and
D-3 (T142(b′) cleanup) were accepted and D-1 (a frozen positive result)
was rejected. Rev-15 implements U16-56–U16-59 (U16-60 is the
supervisor's process decision): a positive root-common result is never
reused as proof; every binding bracket re-proves it in a refusal-only
freshness step 6a, whose refusal after a positive establishment latches
D54 as root instability; Git-compatible trailing CR/LF removal; m10
and A5-T144; D56 listed m1–m10 in order; and T142(b′)'s foreign
postcondition. Counts stay at 25 R29 tokens and 10 sub-reasons.

Rev-15 (`f31f96f`) closed the stale-positive mechanism, mutation ordering
and CR/LF framing. Rev-16 fixes the m9 oracle, distinguishes a frozen
establishment refusal from a later run-level failure, and specifies the
renderer, reader bounds, raw Windows operand rules and sampling limits
for that distinction. See the rev-16 closure map (U16-61–U16-66).

Rev-16 (`ff6e9b3`) closed R15-1–R15-7. Rev-17 implements U16-67–U16-69
(U16-70 is the supervisor's dispatch decision): m10's oracle is its
first bracket divergence only; the real stable-ID T144(c) arm again
asserts B's dispatched cleanup and absent directory; the step-6a cost is
priced in caller metadata file reads and resolutions; and a Consequences
sentence is limited to the step-6 registration read. No rule, row
number, R29 token or sub-reason changes. See the rev-17 closure map.

Acceptance (2026-11-30, U16-71): the fresh independent review of rev-17
at `262949c` returned APPROVED WITH NOTES with two LOW notes and no MED or
HIGH finding. At acceptance, R17-1 corrected the rev-17 map's cleanup
locator (`f31f96f:6259`, D47 “Captured-path finalizer” and “Cleanup-owner
outcome”), and R17-2 qualified the one-time constructor cost as *up to*
two caller metadata file reads. Neither changes admission, cleanup,
mutation sensitivity, a row, an R29 token or a sub-reason.
Implementation may start under U16-10.

Implementation adjudication (U16-97; proposed in rev-18 on 2026-12-07,
reviewed at rev-19, **accepted** with rev-18–20 on 2026-12-08 under U16-117):
wiring re-check `750e1102` (P2) found that A5-T118 can pass only on a host
running the Git that recorded the frozen v0.22.0 goldens, because both
releases report the running Git's raw `git --version` output in
`repository.git_version`. The operator adopted a narrow exception: in the
expected bytes alone, that one value comes from an independent host probe
made before any shim. The rule is D56 “Release comparator host Git”, used
by the A5-T118 row; see the implementation adjudication map. The rejected
alternative was a live same-Git v0.22.0 comparison. No production code,
schema, release golden or artifact manifest changes, and no D, R or
A5-T number is added.

Implementation adjudications (U16-98 and U16-99; proposed with U16-97 in
rev-18 on 2026-12-07, **accepted** with rev-18–20 on 2026-12-08 under
U16-117). U16-98: the hosted Windows run of the R3
candidate showed that Windows argv re-encoding turns a path byte that is
not valid UTF-8 into U+FFFD, so A5-T65 applied the wrong include and
A5-T66 compared equal after skipping the raw hunk. D49 “Platform argv
encoding” makes the three shared helpers refuse such operands without
running Git; the refusal is unanswered, so nothing can pass or be
promoted. POSIX behavior is unchanged. The operator ratified the
product choice on 2026-12-08 (U16-117, recorded in rev-21). U16-99: on hosted Ubuntu, A5-T141(c)'s
substitute reused A's inode at the same path, which is AE3's disclosed
ID-reuse residual rather than a product defect. The (c) fixture now keeps
A's directory object allocated elsewhere and asserts the substitute's
identity differs. No D, R or A5-T number is added by either.

A1 (Amendment 3), E1–E6 (Amendment 2), D40–D43 (Amendment 4), member V10
and the target's V7/V8 keep their conditions. D55 adds disclosure and
withdrawal; D49 corrects the shared E-series path filters. At rev-1 no
production code had changed. Before rev-1, the supervisor reported
that the baseline A1, Amendment 4 and overlap tests passed uncached in
30.094 s at `f0bd7ba`; the drafting agent did not run them. Cites are to
`f0bd7ba592ac1fcfb120c73b7c56204197c14b77` unless a passage names other
coordinates. Implementation after that pin changed cited production
files: `internal/gitutil/trailers.go` (`3b9ad9cc`, `7413f7e9`),
`internal/workflow/verify_overlap.go` and `verify_landed.go`
(`3b9ad9cc`), `verify_anchored.go` (`3b9ad9cc`, `e8a038d4`), and
`verify.go`, `verify_all.go` and `verify_gitgate.go` (`3b9ad9cc`). Their
pinned cites still read at `f0bd7ba`.

**Issue**: [GH #25](https://github.com/tesseracode/tesserapatch/issues/25).

**Numbering**: decisions D46–D57 (D38–D39 stay unused); remediations
R28–R30 (the highest existing is R27, `verify_overlap.go:715`);
measurements A5-E1–A5-E22; tests A5-T1–A5-T141.

**Cite convention (rev-2, review F5).** Every cite names its file. A bare
file name is in `internal/workflow/`, except `trailers.go`,
`patch_effects.go` and `hardened_env.go`, which are in `internal/gitutil/`;
other directories are given. Every
`verify_anchored.go` cite in this amendment has a ledger row pinned to
`f0bd7ba` in `internal/workflow/verify_anchored_cites_test.go`.

## A5.0 Context

Target T has landed and hard-depends, directly or transitively, on member
M, which landed at L. Recorded landings of other features later changed
M's paths. T landed after them, so L is in the history of T's historical
anchor A (D14/D40, the parent of T's replay anchor). `arbitrateClosure`
runs M's canonical patch through the D12 ladder at A
(`internal/workflow/verify_anchored.go:730`). M's postimage is gone, so the
ladder blocks, and D13's row "exact/duplicate-equivalent, present-nonempty,
ladder ⇒ block" fails fast with `parent-landing-drift`
(`internal/workflow/verify_anchored.go:740-743`) before T's recipe
replays. D42 has confirmed that L is in A's history, so the remediation is
R14, "verify M first", but M's own verify passes and the operator has no
action to take. V7 fails, V8's historical half is skipped and the run
exits 2.

The current-anchor assessment then cascades. If T's hard child D changed
T's path, T's assessment names D under E6, because D's own same-run verify
fails at the same transitive `parent-landing-drift`.

Both effects reproduced on released v0.22.0: a synthetic fixture built
only with `record --files` and `land --no-record`
(`bin/gh25-20261129/`), and the public downstream case
(`bin/gh25-downstream-20261129/`, `tesseracode/t3code` at `2e458960`).

A3 replaces that fail-fast with a bounded proof, for this one D13 row only.
The proof is that every commit between L and A that changed M's paths is
the exact landing of a recorded feature, and that this feature's recorded
patch reproduces the commit's bytes and modes, in order. If the proof
holds, M is skipped exactly as if the ladder had been clean, and a
mandatory warning is emitted. If it fails, the run fails exactly as today,
with the reason appended.

## A5.1 Empirical basis

**What was run.** A read-only prototype,
`bin/gh25-a3-20261129/measure.py` (git-ignored), wrote its output to
`results.json`. It ran under git 2.55.0 on macOS, and timings are the
median of three runs. It reads repositories through plumbing and a private
temporary index; it is not tpatch code, and its timings include Python
process overhead and both proof forms.

**Fixtures.**
- Synthetic: `bin/gh25-20261129/run-01`, with P = `provider`,
  I = `upgrade`, F = `client`, D = `split`.
- Downstream: `bin/gh25-downstream-20261129/src`.

**What was only read.** The verdicts tpatch would give after A3 (D57,
A5-T10) were inferred by reading the code. They were not run.

| # | Observation | Consequence |
|---|---|---|
| A5-E1 | Synthetic F at its own landing. The anchor is `6a7c908`, I's landing and F's parent; 7 commits are enumerated. `provider`'s footprint is 1 path, and its ladder blocks at the anchor. It has one exact attestation, `8f48c5d`, which is L. The walk covers 3 commits and finds one touching commit, `6a7c908` (`upgrade`). That commit has a single `Tpatch-Feature` value and is `upgrade`'s exact attestation; `upgrade` is `applied`, and its latest generation binds its patch. The footprint change is `M 100644→100644`. `upgrade`'s whole recorded patch, applied to the commit's first parent, reproduces the commit on the footprint and on `upgrade`'s own 2 paths. `provider`'s patch reverse-applies cleanly (step 1) at L. Cost: 21 Git processes, 0.13 s. | The reported case is explainable under D46–D51. |
| A5-E2 | Synthetic D at the tip (anchor `7df8ef6`, F's landing). Member `client` is clean. For `provider`, the walk covers 4 commits with 1 touching commit, the same `upgrade` landing, which is explained. Cost: 25 processes, 0.15 s. | D's own verify, and therefore F's E6 at the tip, depends only on the same explanation (D55). |
| A5-E3 | Disjoint control (anchor `96703f7`): `provider`'s ladder is clean. 5 processes, 0.03 s. | No A3 member proof (D46); rev-3's pre-capture admission is separate. |
| A5-E4 | Unrecorded edit (anchor `ee33d81`). The walk covers 4 commits and finds 2 touching commits: `4174ebd` (`upgrade`) is explained, but `ee33d81` changes `provider`'s path and has no `Tpatch-Feature` trailer. | Refused with `unexplained-commit` (D50). |
| A5-E5 | Downstream Fusion, `copilot-fusion-model-selection`, anchor `a31da72b`. 12,663 commits are enumerated in 0.147 s. **Two** members block, not one. `copilot-cli-provider`: footprint 28 paths, L `000eba5b`, walk 13 commits, 2 touching commits, `ee46bfa3` (`copilot-sdk-runtime-upgrade`, 9 footprint paths) and `28236c81` (`copilot-idle-agent-completion`, 2 paths). `copilot-runtime-packaging-replay`: footprint 31 paths, L `060fdd0f`, walk 10 commits, 2 touching commits, `ee46bfa3` (7 paths) and `1679f8dc` (`linux-runtime-libatomic-prerequisite`, 2 paths). `copilot-sdk-runtime-upgrade` is clean. Every explanation holds and every start is clean. The whole prototype took 87 processes and 4.54 s. | The fail-fast hid the second blocked member. A3 must examine every blocked member (D46). |
| A5-E6 | Downstream client, `copilot-fusion-client-presentation`, anchor `0edb3805`. Four members block. `copilot-cli-provider`: walk 16, 5 touching commits (`ee46bfa3`, `28236c81`, `464f7cfd`, `8e593258`, and `0edb3805`, the anchor itself). `copilot-fusion-model-selection`: footprint 32 paths, L `464f7cfd`, walk 2, 2 touching commits. `copilot-runtime-packaging-replay`: walk 13, 2 touching commits. `copilot-sdk-runtime-upgrade`: L `ee46bfa3`, walk 11, 4 touching commits. `copilot-auto-default-routing` and `copilot-routing-late-telemetry` are clean. All 13 explanations hold and every start is clean. 193 processes, 5.43 s. | The anchor commit can itself be a touching commit, so the range includes A (D47). |
| A5-E7 | Every measured proof shares the same properties: both synthetic commits, and all 17 downstream (member, commit) pairs over 6 distinct commits. Each commit carries exactly one `Tpatch-Feature` value and is X's exact attestation. X is `applied`, and its latest generation binds its patch. Every footprint change is `M` with mode 100644 kept. Both proof forms reproduced the commit: the footprint-only `--include` apply, and the whole patch compared on footprint ∪ X's paths. In each case `Tpatch-Base-Commit` equals the first parent, which A3 does not require. Three downstream member patches add files; none renames, copies or carries binary content. | D48 allows add, modify and delete. D49 allows only same-mode `M` in range. |
| A5-E8 | Hard edges, read from each X's `.tpatch/features/<slug>/status.json`. All 4 of Fusion's explanations have a direct hard edge from X to the member. In the client, 6 of 13 have no direct edge, and `copilot-idle-agent-completion` has no hard-edge path at all to `copilot-sdk-runtime-upgrade`, whose footprint it changes at `28236c81`. | The operator's edge-less decision (D50) is load-bearing for the client: a hard-edge-path rule would refuse it. |
| A5-E9 | Cost per member. One `diff-tree --stdin` over the walk takes 0.008–0.017 s, against 0.58–1.19 s for per-commit `read-tree` plus `diff-index`. The start ladder takes 0.05–0.09 s. On the 12,663-commit repository, one proof (`read-tree`, `apply`, `diff-index`) costs about 0.07–0.18 s per touching commit. One `diff-tree` over 1,024 first-parent commits with the 28-path footprint took 0.04–0.07 s and found 137 footprint changes. The first-parent chain from the downstream HEAD has 12,589 commits and 6 merges, none in any measured range. | Sets the bounds in D47–D49. |
| A5-E10 | Two checks in a throwaway repository. First, `git apply --cached --include=<path the patch does not name>` exits 0 and changes nothing. Second, `git diff-tree --stdin -r --raw -z` prints a NUL-terminated commit header only for commits that change the pathspec, and reports a mode-only change as `M` with differing modes. | D50 applies the whole patch, not `--include`. D49 must check modes, not only status. |
| A5-E11 | Rewritten history, in throwaway repositories (git 2.55.0, measured by the drafting agent). (a) After `git replace --graft A L`, `git log` shows L as A's parent and `git for-each-ref refs/replace/` lists the ref; with `GIT_REPLACE_REF_BASE=refs/other/` or `-c core.useReplaceRefs=false` the real parent shows again. (b) After a blob replacement, `git cat-file -p` prints the replacement unless `core.useReplaceRefs=false` or `GIT_NO_REPLACE_OBJECTS=1` is set. (c) With `GIT_GRAFT_FILE` set, `git log` honors the graft, `git rev-parse --git-path info/grafts` prints that file's path, and `git rev-parse --is-shallow-repository` stays `false`. (d) With `GIT_SHALLOW_FILE` pointing at another file, `git log` hides the listed commits' parents and `--is-shallow-repository` prints `true`, while `git rev-parse --git-path shallow` still prints `.git/shallow`. The contract reviewer reproduced, and the drafting agent did not re-run, rev-1's end-to-end false pass: under a replace graft the walk saw R = [A], the hardened `diff-tree` printed nothing, T_M was empty and M was skipped. | A3 runs every Git command in one environment and refuses any replaced or grafted history (D47). Shallow-boundary detection does not rely on `<git-dir>/shallow` alone (D47). |
| A5-E12 | `git diff-tree --stdin` behavior (git 2.55.0, measured). (a) A stdin line `C P` compares C with P, and the output header is still `C` followed by NUL. (b) A commit with no change on the pathspec prints no header. (c) `--no-renames --no-abbrev` override `diff.renames` and `core.abbrev` set in config. (d) A mode-only change prints `:100644 100755 … M`. (e) When footprint path `a/b` becomes a directory containing `a/b/c`, the literal pathspec `a/b` prints `D a/b` and then `A a/b/c`. (f) `git diff-tree --pathspec-from-file=…` is a usage error (exit 129). | D49 feeds explicit parents, parses child paths of a footprint path, and passes paths on the command line. |
| A5-E13 | Rev-3 drafting-agent Git-level reproduction (macOS, Git 2.55.0), `bin/gh25-a3-20261129/rev3-probes.py` and `.log`. Trees made with `mktree -z` contain byte-exact NFD `cafe\xcc\x81.txt`. In B→L→C→A, M changes ASCII and NFD paths at L, X changes only ASCII at C, and A makes an unrecorded NFD-only edit. With precomposition enabled D49 omits A and an independent NFD-only `diff-index` reports equal (0); with explicit `-c core.precomposeUnicode=false` D49 includes A and compare reports different (1). The ladder is clean at L and blocked at A in both configurations. | D49's Unicode correction is required; the metadata-qualified A3 outcome is inferred, not a native CLI result. |
| A5-E14 | Same throwaway probe: NFD `--include=` silently skips its hunk with precomposition enabled (exit 0); with the flag it applies the NFD hunk. For NFD patch/NFC stored entry and the reverse, whole-patch apply fails (1) in both configurations. Included NFD patch/NFC index silently skips before the fix and fails (1) with it. `cat-file blob <SHA>:<NFD>`, `show <SHA>:<NFD>`, `ls-tree ... -- <NFD>` and `diff ... -- <NFD>` also precompose argv on this Git; the flag restores the byte-exact lookup/filter. Patch-body paths are not precomposed. | Shared `ApplyCached` and `DiffCachedQuiet` correction; mixed forms are not interchangeable. Other verify path-argv sites are listed in D49, not silently claimed fixed. |
| A5-E15 | Same probe: D47's config query emits NUL pairs `local`, `core.bare` in an ordinary repo; the four test pin gc/maintenance keys leave that unchanged. Injected `core.worktree` via `GIT_CONFIG_COUNT` and `core.bare` via `GIT_CONFIG_PARAMETERS` add the corresponding `command`-scope key. Supervisor logs `bin/a3-supervisor-20261129/nfd-existing-helpers.log` and `nfd-config-precedence.log` were read, not rerun: the Unicode flag also overrides both injection mechanisms. | D47 can reject selection keys without reading or disclosing values and without rejecting the test pin. |
| A5-E16 | Rev-4 drafting-agent plumbing probe, macOS Git 2.55.0: `bin/gh25-a3-20261129/rev4-probes.py` / `rev4-probes-final.log` (1.438 s wall including config cases). A patch changes ASCII `a` and raw `x<ff>`, with a separate U+FFFD lookalike. The lossy include exits 0 but leaves `x<ff>` unchanged and falsely matches a HEAD undoing that hunk; the byte-exact include applies it and the compare refuses (1). The exact replay matches the recorded tree and ignores an outside lookalike edit (0). The review's actual Go parser/encoder failure was read in `path-bytes.log`, not rerun or implemented. The first drafting probe also exposed macOS worktree checkout refusing `x<ff>` with "Illegal byte sequence"; the successful rerun uses ASCII-only trees for the config worktree. | Byte-preserving `WildmatchLiteral`, not Unicode flags alone, is required. Invalid-byte replay tests use plumbing/private indexes, not filesystem filenames. |
| A5-E17 | Same probe: absolute `GIT_CONFIG_GLOBAL` with stable `includeIf gitdir:**/worktrees/**` contributes `global/core.worktree` only in the shadow; a gc/identity-only include is admissible in both contexts. Relative GLOBAL and SYSTEM file names, with gc-only content at root and `core.bare` in the shadow's corresponding file, likewise expose the forbidden key only at the shadow cwd. No include value is needed in the name-only query. | Every used Git context needs admission/revalidation; do not blanket-refuse includes or generic config injection. Both recorded `mktemp` roots were individually removed by EXIT traps. |
| A5-E18 | Rev-5, executed (`rev5-probe.log`): strict/legacy recipe decoders preserved `src/./new.go` and `src//new.go`; execution's lexical join and containment check selected `src/new.go`. In a tree containing that file, real `BlobAtTree` found it by the canonical spelling and returned absent for both aliases. A JSON NUL was admitted by the decoders but the blob command errored. The strict patch parser rejected dot/empty segments and accepted `:src/new.go`. | A raw recipe spelling can hide a V10 new-file collision. This measures the operands and lookup, not a native A3 verdict or a recipe write. |
| A5-E19 | Rev-5 Git 2.55.0 tree-only probe (`rev5-glob.log`): `f*.txt`, `f?.txt`, `[slug].tsx` and `f\*.txt` each selected the literal entry **and** a distinct matching entry. Under D18's two normalization rules, unequal literal preimages remained unequal when widened; changing only the outside entry made otherwise equivalent changes unequal. | Controls for the D48 superset argument, not a proof by sampling or a change to the shared identity reader. |
| A5-E20 | Rev-6, executed on this case-insensitive Mac (`rev6-alias-probe.log`; a runtime `os.Lstat` probe reported case-insensitive, `core.ignorecase=true`). **Test-side transcription, not product A3:** the D48 alias predicates were transcribed into a throwaway test over `git mktree` trees and a materialized Git checkout, with the real `BlobAtTree`, V10 preimage and recipe-replay helpers. `src/New.go` and `SRC/new.go` beside `src/new.go` refused (`case-fold-sibling`) while the real V10 path accepted them; `src/new.go` was admitted and then failed real V10 (new-file collision); `src/fresh.go` was admitted and `Lstat` reported not-exist. `ﬁle.go` and `ne\u200cw.go` refused `unicode-sibling`; `café.md` beside `readme.md` was admitted. Every platform spelling refused; `com10`, `console.go`, `auxiliary.go`, `a~b`, `x~`, `.gitignore`, `a*b`, `a?b`, `a[b]` and `a]b` were admitted. Replaying `src/Util.go` then `src/util.go` left one on-disk entry holding the second write, and the collision check refused it (also member↔target and within one recipe). With the sibling rules removed, the witness alone refused both aliases (`execution-present`) and admitted `src/fresh.go`. A second root sharing the `src` subtree added one listing read. | The alias false absence is real on this host; the transcribed rules close it without changing shared helpers. Product behavior is unimplemented; native A3 outcomes in A5-T78–A5-T95 are contract requirements. |
| A5-E21 | Rev-6, executed in a fresh throwaway copy of the reviewer's fixture (`rev6-w1-capture-probe.log`). **Test-side transcription, not product A3:** unchanged `createShadow` materialized a real linked worktree at the target's historical anchor. Before arbitration, the transcribed capture recorded `generated` and `generated/fresh.go` as not-exist, with zero tree-listing reads. Real `arbitrateClosure` then replayed an earlier evidence-`none` member, creating that file, before failing on a later landed member's blocked ladder. Interpreting the saved capture against the base tree admitted; moving capture after arbitration refused `execution-present` at `"generated"`. Captured permission failure refused `execution-inconclusive` when consumed, and a real tree-absent `"SRC/parent.txt"` alias refused `execution-present` on this runtime-probed case-insensitive filesystem. With capture disabled, enabled, or returning the injected error, the ordinary arbitration results were deeply equal and the replayed bytes identical. | Executed evidence for Deviation 1: a delayed W1 loses the pre-replay state, whereas eager read-only capture preserves it without altering this ordinary helper result. Full report/exit/Git-process-count parity remains A5-T95's implementation requirement; no native A3 run is claimed. |
| A5-E22 | Rev-7, executed on this case-insensitive Mac (`rev7-composed-probe.log`, exit 0). **Test-side transcription, not product A3:** AE2's composed forms on 20 sibling cases with three sensitivity variants (including the combined suffix/prefix mutation), and AE3's confined two-way `os.Root` classification (present, absent, absent-by-ancestor, symlink type, tree-present but disk-absent, case aliases present on disk, root escape refused, root identity stable). | Supports AE2, Deviation 3, the Deviation 2 overlap and the AE3 classes; no W1–W3 placement, record, gate, Windows or native verify is executed. |

## A5.2 Review resolution map

| Finding | Resolution | Decisions | Tests |
|---|---|---|---|
| F1 (HIGH) mixed Git environments | Every A3 Git command uses the evidence environment that produced `ctx.commits` and D42's answer. A once-per-run rewrite gate refuses `replaced-history` when replace refs, a replace-ref base, or grafts are present. `diff-tree --stdin` receives `C P` lines with P from the run's commit index. An empty touching set refuses `footprint-unchanged`. | D47, D49, D54 | A5-T44, A5-T45–A5-T48 |
| F2 (MED) memo key and shared evidence memo | The closure memo is keyed on (T, M, A). X's evidence comes from a private, deep-copied value memo, never from the mutable `ctx.evidenceMemo`. Every in-place mutation site is listed. | D50, D51 | A5-T12, A5-T13 |
| F3 (MED, operator decision) A3 inside E6 | A descendant that passed only through A3 still satisfies E6, and the parent discloses its explanations in `overlap_assessment.descendants[i].closure_explanations` and in R27. A descendant that A3 refuses fails E6 as before. | D55 | A5-T3, A5-T49 |
| F4 (MED) schema golden chain | A new `a3ExpectedVerifySchemaGolden` step, its own sensitivity test, and restructured A1 and OV golden tests. | D56 | A5-T50 |
| F5 (LOW) unguarded cites | Every cite names its file; `verify_anchored.go` cites have rows pinned to `f0bd7ba`. | — | ledger |
| F6 (LOW) dropped explanations | The `terminalEvidencePhase` return at `verify_anchored.go:622` is listed. | D52 | — |
| F7 (LOW) "exactly one" wording | "exactly one fully matching single-parent commit". | D50 | A5-T37 |
| F8 (LOW) parse and argument limits | A footprint path that becomes a directory refuses `unsupported-footprint-change`. Paths go on the command line; an exec failure, including an over-long argument list, is `query-failed`. | D49 | A5-T29, A5-T44 |
| F9 (LOW) missed doc | `docs/prds/PRD-legacy-migration-adoption.md:549` is in D56's doc list. | D56 | — |
| R28 addition | A recorded feature that modifies M's lines back, undoing M on the footprint, explains M's drift. This is stated, and tested as a positive. | D50, D52 | A5-T14 |
| Shallow (operator) | The proof is attempted in a shallow clone. A walked commit with hidden parents refuses `shallow-boundary`, a missing object refuses `object-missing`, and the report discloses the shallow repository. | D47, D52 | A5-T11, A5-T31 |

Rev-3 deltas (the earlier rows describe rev-2; these refine them):

| Finding | Resolution | Decisions | Tests |
|---|---|---|---|
| N1 (HIGH) Unicode argv | Explicit byte-preserving config on the two shared temp-index helpers and new touch query; mixed-form analysis, E-series correction, exact command inventory and deferred sites. | D49, D56 | A5-T55–A5-T57 |
| N2 (MED, operator) selectors | `repository-selection` refuses inherited selector names, including empty values, and selection-changing config keys; no environment scrubbing or #30 repair. | D47, D53 | A5-T58, A5-T59 |
| N3 (MED) inherited explanations | Pre-capture admission; transitive closure-evidence provenance; publishing-parent re-probe; withdrawal on positive or failed probe, with truthful R30 and explicit race limits. | D47, D54, D55 | A5-T60 |
| N4 (LOW) matrix gaps | Correct range-length bounds and defensive fixtures; append coverage without renumbering T1–T50. | test matrix | A5-T33, A5-T44, A5-T51–A5-T54 |
| N5 (LOW) memo promises | Isolate X and new closure results only; M's inherited mutable trigger is unchanged; copy nested landing slices. | D50, D51 | A5-T12, A5-T13 |
| N6 (LOW) uniqueness | One matching single-parent attestation in the local enumeration reachable from captured HEAD, not all branches or unavailable history. | D47, D50, D52 | A5-T61 |

Rev-2's ledger change was 35 new `f0bd7ba` rows plus one count change:
38 pinned rows / 75 occurrences, not 39 new rows.
Rev-3 added one row and one occurrence-count change (39 / 77).
Rev-4 adds five rows (44 / 82); no ledger parser or source-code change.
Rev-5 adds the fail-fast cite (45 / 83).
Rev-6 narrows that cite's range in place (U16-12) and adds seven
pinned rows for the alias step's code anchors (52 / 91).

Rev-4 deltas (R3-1–R3-4 supersede any broader rev-3 safety claim):

| Finding | Resolution | Decisions | Tests |
|---|---|---|---|
| R3-1 (HIGH, operator) | ASCII dependency preflight before accepting any legacy lookup into an A3-assisted verdict; `non-ascii-path` refuses raw decoded high bytes, including outside-F V10/identity dependencies. No shared D18/V10 correction. | D46, D48, D50, D55 | A5-T62–A5-T64 |
| R3-2 (HIGH) | `WildmatchLiteral` copies bytes, escaping only the four metacharacters; parser-to-helper and invalid-byte replay regressions. CHANGELOG describes false-pass and false-failure corrections. | D49, D56 | A5-T65, A5-T66 |
| R3-3 (MED) | Admission in root and every used shadow/linked context; per-allocation caching and publishing-time revalidation, including conditional and relative config sources. | D47, D54 | A5-T67 |
| R3-4 (HIGH) | Sticky context-wide A3-only invalidation, checked before cached or fresh proof use; later triggers refuse `context-invalidated`, pending dependents withdraw with R30. | D51, D54, D55 | A5-T68 |

Rev-5 deltas (these refine rev-4; no earlier acceptance rule is widened):

| Finding | Resolution | Decisions | Tests |
|---|---|---|---|
| R4-1 (HIGH; U16-4, U16-7) | Refuse leading pathspec magic and non-canonical tree operands across the existing dependency envelope. Preserve `non-ascii-path` and allow glob bytes: literal-first D18 selection can widen, not drop the literal change. No legacy lookup repair. | D48–D50, D55 | A5-T69–A5-T72, A5-T75 |
| R4-2 (MED; U16-5) | Only observed instability latches. An ordinary arbitration discard clears local evidence and keeps the original failure, including in `--all` and nested E6. | D52–D55 | A5-T68, A5-T73 |
| R4-3 (LOW; U16-6) | Relative GLOBAL/SYSTEM config-file selectors refuse before the first A3 Git command; absolute paths retain per-context probes. | D47 | A5-T67, A5-T74 |
| R4-4 (LOW) | Close the diagnostic source-kind, first-cause and probe vocabularies; specify precedence and ordering. | D48, D53–D54 | A5-T68, A5-T72, A5-T77 |
| R4-5 (LOW) | Quote bytes unambiguously, including DEL; refuse decoded recipe NUL instead of relying on an exec error. | D48, D53 | A5-T71, A5-T72 |
| R4-6 (LOW; U16-8) | Account for retained full checkouts; same-owner cross-process prune makes a missing context inconclusive. Keep owner names unchanged. | D47, D54 | A5-T77 |
| R4-7 (LOW) | Document inherited pathspec-mode conflicts and compatible NOGLOB; no extra selector refusal. | D47–D49 | A5-T76 |

Rev-6 deltas (binding supervisor decisions; nothing earlier is widened):

| Finding | Resolution | Decisions | Tests |
|---|---|---|---|
| R5-1 (HIGH; U16-11) | An A3-only alias admission step with one new R29 token, `path-alias-hazard` (25 tokens): lexical platform-spelling and dependency-collision checks; host-independent case-fold, Unicode-skeleton and non-directory checks in every relied-on tree; and a real-filesystem `Lstat` execution witness at the shadow base and the closure baseline. It is an admission result, not instability. Shared D18, V10, `BlobAtTree`, recipe replay and #30 stay unchanged. "Why complete" no longer equates Git's exact-case agreement with execution identity. Two recorded deviations: eager witness capture and a tightened skeleton suffix. | D48 (Alias admission), D49, D53, D55 | A5-T64, A5-T71, A5-T75 (re-specified), A5-T78–A5-T95 |
| R5-2 (LOW; U16-12) | D54's fail-fast cite narrows from lines 674–692 to 674–683 of `verify_anchored.go`; the ledger row changes in place and keeps its pin. | D54 | ledger |

Rev-7 deltas (U16-14–U16-18; AE1–AE9 in D48 are normative and supersede
the named rev-6 paragraphs; nothing earlier is widened):

| Finding | Resolution | Decisions | Tests |
|---|---|---|---|
| R6-1 (HIGH; U16-14) | Two-way physical evidence for every relied-on prefix in each materialized phase: present entries need the fitting physical type, absent ones confined absence; sparse or partial materialization refuses `execution-missing`. Tree-only proxies stay tree-only. No sparse, index, replay or V10 change. | D48 (AE1, AE3), D53 | A5-T96, A5-T97, A5-T99, A5-T118 |
| R6-2 (HIGH; U16-15) | A private execution record per execution in an A3-capable context, captured Git-free in every allocation whether or not D46 triggers, saved/restored across nesting, attached to the nested memo pass, immutable; the consumer gate requires both actual executions' records, fresh or cached, including wider envelopes. Missing data refuses only the dependent claim. | D48 (AE4, AE7), D55 | A5-T80, A5-T102–A5-T105, A5-T116, A5-T118 |
| R6-3 (HIGH; U16-16) | Provisional arbitration is not permission; AE6's branch table publishes only after every applicable gate. Snapshot, reset and terminal errors discard and keep the ordinary failure; G2/G3/root-loss take the plain drift shape at the first provisional member. | D48 (AE5, AE6), D52 | A5-T106, A5-T107, A5-T110, A5-T111 |
| R6-4 (MED; U16-16) | W3 after a nil reset, before V8; no-patch skips V8, while a patch with no recipe/zero ops uses W2 without reset. The shared reset and single-force cleanup are unchanged. | D48 (AE1, AE5, AE6) | A5-T108, A5-T109, A5-T110 |
| R6-5 (MED; U16-14) | Capture is confined: lexical admission first, root-to-leaf, no link or reparse traversal, ancestor-derived absence only under exact directories; root loss latches `context-cwd`; nothing is refilled after replay. Lifetime gap closed in rev-8 by R7-3/U16-19 (phase-scoped handles); rev-8's W1 identity order was still open (R8-1) and is closed in rev-9 by U16-23: a resolved pre-open identity at W1. | D47, D48 (AE3, AE4), D54 | A5-T98–A5-T101, A5-T122–A5-T124, A5-T126–A5-T128 |
| R6-6 (MED; U16-17) | Composed checks over every visible form (full entry, separator prefix, non-ASCII-run prefix), ASCII fold and skeleton on each, (a) over all entries before (b), bytewise-smallest entry. The suffix tightening is kept; the non-ASCII-run prefix is Deviation 3. | D48 (AE2) | A5-T112, A5-T113 |
| R6-7 (MED) | One outcome table (AE8): ten closed sub-reasons under 25 tokens; actual listing failures at G1/G2/consumer reads stay `object-missing`/`query-failed`; G3 is physical-only and missing G2 expectations refuse `evidence-unavailable`, without a listing. Consumer-veto detail is distinct from a genuine child failure's `nestedFailureSuffix`; policy or stamp mismatch is a cache miss; first failing op type; patch-only tuples. D49/D50 later discovery runs the full lexical stage. | D48 (AE5, AE8), D49, D50, D53, D55 | A5-T80, A5-T108, A5-T114, A5-T115, A5-T116 |
| R6-8 (LOW) | AE9 separates Git reads from bytes, comparisons, sorting, memory and dormant capture; "99" scoped to the proof; A5-T95 comparator over reports, exits and Git counts with capture on/off/faulted in standalone, nested and both `--all` orders. | D48 (AE9), Consequences | A5-T95, A5-T117 |
| R6-9 (LOW; U16-17) | D56 specifies a future blocking per-leaf manifest step in the existing Windows job (PASS once, no SKIP, count equal), CI guards updated without weakening, probe-gated rows separate. Sole member-anchor, sole late anchor, unequal-bytes exact spelling and the listed temporal and consumer controls are added. Remaining Windows partition gap closed in rev-8 by R7-3/U16-19: mandatory injected cases and real handle-release/directory-replacement controls, optional real links only. | D56 | A5-T78, A5-T81, A5-T94, A5-T107, A5-T119, A5-T121–A5-T124 |

Rev-7 adds one ledger row, `{citeADR013, "566-578", 1, "", "f0bd7ba"}`
(AE6 B5's V7 early return); its other new cites reuse pinned ranges,
with occurrence counts raised for 496, 526, 526-537, 548, 597 and 622.

Rev-8 closure map (U16-19–U16-22; narrow corrections only, still
PROPOSED). The rev-8 review closed R7-1, R7-2 and R6-9; R7-3's
lifetime defect closed, but R6-5 stayed open at W1 (R8-1) until rev-9.
Native implementation evidence is not claimed.

| Finding | Decision and resolution | ADR anchors (at rev-8 pin `9f09ac5`) | Tests |
|---|---|---|---|
| R7-1 (LOW) | U16-20: freeze the first provisional member's released `fail()` value, before its own advisory appends, no baselines; B4/B8/B11 add only R29. B2 includes M's own V10 block. | D48 AE6 (lines 3704–3736); D52 (4404–4417) | A5-T101, A5-T107, A5-T108, A5-T125 |
| R7-2 (LOW) | U16-21: any floor-eligible run is A3-capable; dormant/forward lexical work and capture are explicit, but D46 never consumes a forward allocation. | D47 admission (2634–2647); D48 AE1 (3474–3502), AE9 (3805–3838); D56 | A5-T40, A5-T95, A5-T117 |
| R7-3 (MED) | U16-19: three lifetimes, phase-local handles, immutable handle-backed W1 identity, pre-open and post-open checks, close-before-prune; bounded Windows contention disclosed, required injected/native versus optional real-link tests separated. | D47 (2787–2843); D48 D1 (3394–3428), AE3/AE4 (3533–3662), AE9 (3826–3833); D56 (4906–4986) | A5-T98, A5-T101, A5-T102, A5-T119, A5-T121–A5-T124 |

Rev-9 closure map (U16-23–U16-26; narrow corrections only, still
PROPOSED). Anchors are line ranges at `5b8e256`. Feasibility is
reasoned from Go 1.26.5 source; nothing was executed on Windows.

| Finding | Decision and resolution | ADR anchors (at rev-9 pin `5b8e256`) | Tests |
|---|---|---|---|
| R8-1 (HIGH) | U16-23: every root check is one resolved no-follow identity observation (Unix `Lstat` `Stat_t`; Windows metadata handle + `GetFileInformationByHandle`, closed before return); W1 observes before `os.OpenRoot` and retains only the equal handle tuple; tuples compared without `os.SameFile`; equal / observed change or loss (D54) / identity unavailable (local `evidence-unavailable`); nine identity observations per allocation priced. *Rev-10 supersedes the Windows identity source (R9-1: `FileIdInfo`, legacy fields classify only) and the count (R9-4: at most ten, with W1's pre-read recheck); see the rev-10 map.* | AE3 Root identity (3587–3655); AE3 Root loss (3702–3713); D47 Windows contention (2864–2888); AE9 (3905–3945); D56 code surface (5013–5048) | A5-T124, A5-T126, A5-T127, A5-T128 |
| R8-2 (MED) | U16-24: private cleanup-owner outcome for verify's own final prune (never `removed` on error, no retry, primary error/panic preserved); released single/nested/`--all` report, persistence, error and exit unchanged; prior prune in `CreateShadowEnv` keeps its V7 failure path; close faults are distinct. | D47 cleanup-owner outcome (2831–2851); AE3 Handle lifetime (3656–3668); D56 code surface and seams (5013–5048, 5039–5048) | A5-T123, A5-T124, A5-T129, A5-T130 |
| R8-3 (LOW) | U16-25: T101 is the post-skip B11 leaf with the advisory snapshot; the W1 pre-skip refusal (no saved `fail()`, no read, AE6 B1 + R29) is A5-T126. | AE6 (unchanged rule); test matrix | A5-T101, A5-T126 |
| R8-4 (LOW) | U16-25: T95 faults only dependency-prefix `Root.Lstat` with successful root checks/close and asserts equality only for ordinary non-consuming runs; triggered sensitivity is A5-T131. | Test matrix; D56 manifest (5066–5086) | A5-T95, A5-T131 |

Rev-10 closure map (U16-27–U16-31; narrow corrections only, still
PROPOSED). Anchors are line ranges at `9479633`; see rev-11 for the
cleanup, binding, mutation and comparator corrections. Rev-9 closed R8-1's
lazy W1 comparison. Rev-10 completes identity admission: rev-9's Windows
tuple was the legacy 64-bit index, which R9-1 found non-distinguishing.
Feasibility is reasoned from Go 1.26.5 source; nothing was executed on
Windows. A compile-only `GOOS=windows` probe of the binding (amd64 and arm64, `go vet` clean) built but was never run; it is test-side scratch, not native A3 evidence.

| Finding | Decision and resolution | ADR anchors (at rev-10 pin `9479633`) | Tests |
|---|---|---|---|
| R9-1 (HIGH) | U16-27: Equal only from a supported, distinguishing ID from the same no-follow object. Windows uses `GetFileInformationByHandleEx(FileIdInfo=0x12)` through `syscall.NewLazyDLL("kernel32.dll")`, with a 24-byte `FILE_ID_INFO` and `Find` before `Call`. Failure, unsupported class, or an all-zero (and conservatively all-0xFF) ID is local. Legacy fields classify only. The path handle is closed once with `CloseHandle`; the dot `*os.File` is closed once with `Close` and never `CloseHandle`d. Unix keeps `Stat_t`. Comparison is within one allocation; ID reuse is a disclosed residual. AE9 repriced. | AE3 Root identity (3701–3787); AE9 (4129–4152); D47 Windows contention (2975–3002); D56 seams (5277–5317) | A5-T132, A5-T137, A5-T138 |
| R9-2 (MED) | U16-28: one AE3 root outcome table. Only affirmative not-found, classified wrong type or reparse, or valid-tuple mismatch latches. Every other failure is local, and its phase's reads are discarded. Independent D47 failure stays D54. No retries. AE3 Root loss, AE8, D47 contention and D54 refer to it. | AE3 root outcome table (3812–3849); AE3 Root loss (3896–3909); AE8 (4063–4064); D47 Windows contention (2975–3002); D54 (4850–4859) | A5-T99, A5-T100, A5-T133, A5-T134 |
| R9-3 (HIGH) | U16-29: froze owner and exact path, barred owner-to-newest lookup and retained the gated offline path pruner. **Partial at this pin:** rev-11 replaces the path/type-only ownership check, receipt and ambiguous off-comparator label (R10-1/2/5). | D47 captured-path finalizer, cleanup-owner outcome and recreation residual (2861–2962); D56 code surface and seams (5250–5276) | A5-T95, A5-T123, A5-T129, A5-T136 |
| R9-4 (MED) | U16-30: W1's post-open, pre-read no-follow pathname recheck is restored. W bound 4+3+3; full success executes 10 (not a converse; rev-11 R10-7). | AE3 Order (3788–3811); AE9 (4129–4152) | A5-T127, A5-T128, A5-T135 |
| R9-5 (LOW) | U16-31: raw inputs and an all-OS parser guard were specified. **Partial at this pin:** rev-11 assigns each mutation to the layer that executes or inspects it (R10-4). | D56 raw-metadata seam and adapter source guard (5277–5317) | A5-T137 (with A5-T127, A5-T132, A5-T135, A5-T136) |

Rev-11 closure map (U16-33–U16-39; written at `2bcc767`, anchors are
section names). Review `b492105a`
(`bin/a3-contract-rev10-review-20261130/review-result.txt`) observed on
macOS that the released prior prune can remove A before A's delegate
returns nil, and that Git in an ordinary subdirectory can report clean
answers from the enclosing repository. Those are primitive observations,
not runs of A3, T140 or T141. Known-replacement deletion was inferred,
not executed. No new native Windows result is claimed.

| Finding | Decision and resolution | Normative anchor | Tests |
|---|---|---|---|
| R10-1 HIGH | U16-33: acquire the allocation tuple before admission; track loss per allocation; require fresh Equal before delegating, never remove a known substitute. | D47 “Allocation ownership”, “Captured-path finalizer” | A5-T122, A5-T136, A5-T139 |
| R10-2 MED | U16-34: record completion, not the identity of the remover; check external state separately. | D47 “Cleanup-owner outcome” | A5-T123, A5-T129, A5-T136, A5-T140 |
| R10-3 HIGH | U16-35: bind and bracket Git discovery at admission and each actual publisher, even on a nested cache hit. | D47 “Linked-worktree binding”; D54 finalize step 2; AE9 | A5-T67, A5-T77, A5-T141 |
| R10-4 MED | U16-36: distinguish real shared-code oracles from positive operand checks on native adapters; m1–m6. | D56 “Raw-metadata seam” and “Mutation oracles” | A5-T127, A5-T132, A5-T135–A5-T138 |
| R10-5 MED | U16-37: identical D47 work in the three T95 arms; only T118 compares fully disabled A3 to release. | D47 “Where each finalizer applies”; AE9; Consequences | A5-T95, A5-T117, A5-T118, A5-T131 |
| R10-6 MED | U16-38: phase role and fixed `root identity` detail; no path or new sub-reason. | AE1, AE8 “Root-local detail”; D53 | A5-T100, A5-T114, A5-T133 |
| R10-7 LOW | U16-39: acquisition, comparison, Continue and first cause distinguished; success count is not a converse. Source and native leaves have separate oracles. | AE3, AE4, AE9, D56 manifest and fixture partition | A5-T119, A5-T124, A5-T132–A5-T138 |
| R10-8 LOW | U16-39: label historical line ranges with their actual pins. | A5.2 rev-9 and rev-10 maps | Pin-to-text comparison (no runtime row) |

Rev-12 closure map for review `0d4db7ad` of rev-11 (U16-41–U16-45;
PROPOSED). Report `bin/a3-contract-rev11-review-20261130/review-result.txt`
(SHA-256 `d1419016…8a96`). The **finding** coordinates are the
reviewer's line ranges at `2bcc767`; resolution anchors are section
names in this revision. R10-1, R10-2 and R10-4–R10-8 were closed at
`2bcc767` and keep their resolutions; R10-3 closes with R11-1–R11-3. The
reviewer executed the static registration and alias fixtures on macOS
with real Git; nothing in rev-12 is executed A3 behavior, and no native
Linux or Windows result is claimed.

| Finding (lines at `2bcc767`) | Decision and resolution | Normative anchor | Tests |
|---|---|---|---|
| R11-1 HIGH (2896–2909, 2911–2943, 2945–2956, 4322–4333, 5127–5135, 5874) | U16-41: one success order at admission and every publication; registration reads (`commondir`, backlink, their resolutions) sit between the Equal endpoints; only pure comparisons follow the last Equal. Same price; stability inside the bracket stays an assumption. | D47 “Bracket order”; AE9 “Outside W”; D54 step 2; D56 m7 | A5-T141 (e), (e′), (f), (g) |
| R11-2 MED (2873–2885, 2903–2913, 2924–2949, 3014–3029, 3100–3106, 5874) | U16-42: an independent caller-spelling preflight before the first Equal; noncanonical → local `noncanonical-root`, no loss flag, cleanup by its own Equal (`prune-completed`). Never authorizes or repairs. A3 unavailable under a noncanonical root. | D47 “Caller-spelling preflight” and binding table; D53 local D47 detail; Consequences | A5-T142 |
| R11-3 MED (4191–4206, 4243–4246, 5084–5110, 5130–5148, 5227–5246, 5257–5287, 5874) | U16-43: name the first failing context, withdraw the whole assessment through the released eligibility constructor, clear promotion state; report-wide fallback; one disclosure rule. | D54 step 2 “publishing bracket Local”; D55 item 2 exception | A5-T143 |
| R11-4 LOW (4870–4872, 5366–5385, 5851) | U16-44: assert 1.3 and 1.4, lift only the version with D56's rule, blank the clock, compare the rest, the human report and exit. | A5-T118 | A5-T118 |
| R11-5 LOW (2863–2873, 2945–2949, 3841–3848, 4991–4997, 5479–5496, 5831, 5853, 5872) | U16-45: acquisition counted outside W; its local failure uses the D47 local diagnostic; T98's counter is W-only. | D47 “Allocation ownership”; D53; AE9 | A5-T98 |

Rev-13 closure map for review `1a10d55f` of rev-12 (U16-47–U16-49;
PROPOSED). Report `bin/a3-contract-rev12-review-20261130/review-result.txt`
(SHA-256 `32eca946…6d98`). The **finding** coordinates are the
reviewer's line ranges at `5b6bbea`; resolution anchors are section
names in this revision. R11-1 and R11-3–R11-5 were closed at `5b6bbea`
and keep their resolutions; R11-2 closes with R12-1. U16-49 accepted
rev-12's deviations unchanged. The reviewer executed the case-alias
primitive on macOS with real Git; nothing in rev-13 is executed A3
behavior, and no native Linux or Windows result is claimed.

| Finding (lines at `5b6bbea`) | Decision and resolution | Normative anchor | Tests |
|---|---|---|---|
| R12-1 MED (2952–2969, 2987–3022, 3091–3106, 6014, 6185–6193) | U16-47: after the link stage (`EvalSymlinks`), a refusal-only entry stage requires each component's bytes to equal a stored name read from its parent directory (stdlib read); a miss is `noncanonical-root`, a read error `identity-unavailable`, both local with no loss flag, so cleanup proceeds on its own fresh Equal (`prune-completed`). Also applied to the constructed `<root-common>`. Priced outside W before the first Equal; spelling classification only, not identity. Never repairs, folds or follows a candidate. | D47 “Trusted root-common” and “Caller-spelling preflight”; AE9 “Outside W”; D56 m8 and partition; Consequences | A5-T142 (a′), (c), (d) |
| R12-2 LOW (5666; contrast 6009, 6013) | U16-48: m7's oracle is T141(e′) plus (g); static (e) and (f) stay independent controls. | D56 m7 row; A5-T137 | A5-T141 (e′), (g) |

Rev-14 closure map for review `f5e69d70` of rev-13 (U16-51–U16-54;
PROPOSED). Report `bin/a3-contract-rev13-review-20261130/review-result.txt`
(SHA-256 `dbc544bb…ef62`). The **finding** coordinates are the
reviewer's line ranges at `9fc4b9f`; resolution anchors are section
names in this revision. R12-1 and R12-2 were closed at `9fc4b9f` and
keep their resolutions. The reviewer executed the lexical root-common,
uncleaned `EvalSymlinks` and firmlink primitives on macOS with real Git;
nothing in rev-14 is executed A3 behavior, and no native Linux or
Windows result is claimed.

| Finding (lines at `9fc4b9f`) | Decision and resolution | Normative anchor | Tests |
|---|---|---|---|
| R13-1 HIGH (2962–2976, 2980–2984, 3005–3007, 3057–3068, 3090–3092) | U16-51: keep the caller-spelled, cleaned `<root-common>`; when establishing it, also `EvalSymlinks` the uncleaned admin-directory and admin-plus-`commondir` strings and require byte equality with the cleaned counterparts. A difference is `noncanonical-root`, an error `identity-unavailable`; local, no loss flag, before the first Equal; cleanup on its own fresh Equal. A passing establishment shows equality with Git's physical common directory only at that instant; rev-15 (U16-56, U16-59) re-proves it inside every bracket (step 6a). | D47 “Trusted root-common”; AE9 “Outside W”; D56 m9 and partition | A5-T142 (b′) healthy and foreign |
| R13-2 LOW (6090, 5777–5778, 4) | U16-52: T137's inventory lists m8 and m9; the manifest names injected (a), (a′) and real canonical controls (d); the Date line covers rev-4 through rev-14. | A5-T137; D56 manifest; Date | Pin-to-text comparison (no runtime row) |
| R13-3 LOW (3036–3039, 6280–6294) | U16-53: the stages do not detect every volume, mount or firmlink alias; step 5 then latches conservatively (leftover, never a pass), as T88/T121 record. T142(d)'s NFD positive is asserted at the CI Git version, not the 2.36 floor. | D47 “Caller-spelling preflight”; D56 partition; Consequences | A5-T88, A5-T121, A5-T142 (d) |
| R13-4 LOW (6095, 2995–2997, 3005–3007, 4477–4483) | U16-54: (a) host-independent `a3VolumeKind` classifier, unit-tested on every OS, agreement with `filepath.VolumeName` on native Windows, listings behind an injected seam; (b) one open and one continued `Readdirnames` stream per distinct parent, searched for every needed name, priced as one listing per parent. | D47 “Caller-spelling preflight”; AE9 “Outside W”; D56 partition | A5-T142 (a′), (a″) |

Rev-15 closure map for review `e90c62ed` of rev-14 (U16-56–U16-59;
PROPOSED). Report `bin/a3-contract-rev14-review-20261130/review-result.txt`
(SHA-256 `563fa446…1f97`). The **finding** coordinates are the
reviewer's line ranges at `f486d0f`; resolution anchors are section
names in this revision. R13-2–R13-4 were closed at `f486d0f` and keep
their resolutions. The reviewer executed both between-allocation
transitions and the released `pruneShadowPath` with real Git on macOS
(`rev14_repair_test.go:201-260, 347-404`; `repair-probes-final.log`);
nothing in rev-15 is executed A3 behavior, and no native Linux or
Windows result is claimed.

| Finding (lines at `f486d0f`) | Decision and resolution | Normative anchor | Tests |
|---|---|---|---|
| R14-1 HIGH (2988–3028, esp. 3019–3025; 3031–3035; 3060–3062; 3116–3141; 3160–3179; 5259–5268; 5371–5380; 4552–4555; 5815; 6170; 6175; 2704; 6375–6386) | U16-56/U16-57: keep the run-start establishment check (an initial failure is a local `noncanonical-root`, an error `identity-unavailable`; a frozen refusal stays conservative); never reuse a positive result as proof. Step 6a in every binding bracket (admission and each publishing consumer) re-reads the caller's gitfile and `commondir`, re-forms the uncleaned strings, runs `EvalSymlinks`, and requires each result to equal its freshly cleaned counterpart and the freshly cleaned common directory to equal the immutable retained `<root-common>`, byte for byte; no rebinding or respelling; no read after step 7. After a positive establishment, a step-6a refusal or error is root instability: D54 latches `query-failed/context-cwd@root`, dependent publishers withdraw the whole assessment/promotion (scope only) and render D54/R30, not U16-43 Local, no allocation loss flag is set by that alone, and each cleanup runs on its own fresh Equal. Price per bracket: at most two small reads and two `EvalSymlinks`, replacing the once-per-run price. Residual: transient changes between samples and changes after the last 6a (U16-65). | D47 “Trusted root-common”, “Bracket order” step 6a and disposition table; D54; AE9 “Outside W”; D56 m10; Consequences | A5-T144 (a)–(c); A5-T142 (b′) |
| R14-2 LOW (5814–5816, 6170) | U16-59: D56 lists m1–m10 in order, matching T137. | D56 mutation table; A5-T137 | Pin-to-text comparison (no runtime row) |
| Q2 (report §6; D47 framing 2990–2999) | U16-58: remove every trailing CR and LF from the gitfile and `commondir` bytes as Git does before forming the uncleaned strings (Git v2.36.0 `setup.c:793-866` `read_gitfile_gently`, `setup.c:301-328` `get_common_dir_noenv`); relative and CRLF controls. | D47 “Trusted root-common” (framing) | A5-T144 (d), (e) |
| D-3 (6175) | U16-59: T142(b′)'s foreign postcondition says `main`'s foreign entry stays in place and is not removed by A3; the generic “registration gone” wording does not apply to it. | A5-T142 | A5-T142 (b′) |

Rev-16 closure map for independent review `9279f09b` of `f31f96f`
(NEEDS REVISION; `bin/a3-contract-rev15b-review-20261130/review-result.txt`,
SHA-256 `5a799b2a…61d9`). Coordinates below are at that pin. The macOS
review measured reader/bracket primitives, not product rendering or a
production mutation run. This revision remains PROPOSED.

| Finding (lines at `f31f96f`) | Decision and resolution | Normative anchor | Tests |
|---|---|---|---|
| R15-1 (3184–3208, 3222, 5890, 6252, 6257) | U16-61: m9 alone reaches the foreign bracket; intact 6a latches before store. The healthy arm loses ownership earlier at step 5. | D56 m9; m10 unchanged | A5-T137, A5-T142(b′) |
| R15-2 (2734, 3222, 5338–5342, 5388–5400, 5458–5516, 6259) | U16-62: a dependent publisher removes the whole assessment and promotion, invalidates dependent cached passes and renders D54/R30, not the Local rebuild. Admission without a pending dependency keeps the detecting R29. | D47 disposition table; D54 finalize | A5-T144(a)–(c), renderer and memo assertions |
| R15-3 (3027–3041, 3059–3065, 3220–3222, 5295–5308, 5338–5342, 6259) | U16-63: a prior root admission failure wins. Reader-detected malformed bytes are local per allocation at establishment, sticky at root at 6a; distinguish I/O errors. | D47 trusted reader; D54 | A5-T144(e), (f), (i), (j) |
| R15-4 (3023–3053, 3113–3124, 3184–3195, 5966–5971, 6259) | U16-64: check bounds on raw input and classify both framed operands before prefixing; distinguish Windows relative, ambiguous, drive-absolute and unsupported volumes from POSIX paths. | D47 framing and raw operands; D56 platform partition | A5-T144(d), (e), (g), (j) |
| R15-5 (2818–2829, 2940–2951, 3020–3023, 3060–3073, 4618–4628) | U16-63: establish once in the eligible root constructor immediately after successful root admission and before capture, not at first allocation. | D47 admission; AE9 cost | A5-T144(f) ordered trace |
| R15-6 (3190–3195, 5891, 6259) | U16-65: isolate comparison (ii) with two canonical common directories; test read error, changed form and framing bounds separately. No new mutation number. | D47 step 6a; D56 | A5-T144(h)–(j) |
| R15-7 (3068–3073, 3196–3208, 3224–3236, 5546–5553, 6463–6467) | U16-65: 6a samples caller metadata; step 7 does not. A change after the sample may escape this bracket without restoration. | D47 bracket; D54 concurrency limitation; Consequences | A5-T144(k) |

Rev-17 closure map for the independent review of `ff6e9b3`
(NEEDS REVISION; `bin/a3-contract-rev16-review-20261130/review-result.txt`,
SHA-256 `8d8f7f13…16f9`). Coordinates below are at that pin. All R15
findings were closed. This revision remains PROPOSED.

| Finding (lines at `ff6e9b3`) | Decision and resolution | Normative anchor | Tests |
|---|---|---|---|
| R16-1 MED (5933, 5943–5944; 6310; 6317, 6323–6346) | U16-67: m10's oracle is its first bracket divergence only. In (a)/(b) the mutated admission passes 6a to the closing Equal and stores B's binding; in (c) the retained publishing bracket passes 6a to its step-8 byte comparison; neither stops with root instability. "Publish (R25/R27 appear)" is removed. Public outcomes stay in (c)'s mandatory unmutated renderer test. D31/D32, m9 and 6a unchanged; T137's wording did not repeat the phrase and is unchanged. | D56 m10 | A5-T144(a)–(c) bracket trace |
| R16-2 MED (`f31f96f:6259`; 6339–6348, 6362–6366) | U16-68: in the real stable-ID (c) arm, at context close after cache invalidation, assert B's own fresh Equal, dispatch on the captured path, private receipt `prune-completed`, and separately that B's directory is absent. No claim that every registration was pruned; the foreign-entry exception in (a)/(b) stays; the injected renderer-only arm has no physical cleanup test. | D47 “Captured-path finalizer” and “Cleanup-owner outcome” | A5-T144(c) |
| R16-3 LOW (3053–3063, 3256–3258, 4660–4671, 6638–6641) | U16-69: per reached bracket, at most two caller metadata file reads (bytes proportional to their lengths) and two uncleaned resolutions, plus the constructor's one-time reads. `commondir` is not capped and no refusal class is added. | D47 bracket price; AE9; Consequences | Disclosure only |
| R16-4 LOW (6605–6608) | U16-69: the rev-12 sentence now says a foreign `commondir` or backlink **present at the step-6 registration read** latches. | Consequences (rev-12 bullet) | Disclosure only |

Implementation adjudication map (2026-12-07, U16-97) for wiring re-check
`750e1102` of `befcc00` (NEEDS REVISION; `bin/a3-wiring-r4-review/report.md`,
SHA-256 `0533f6da…a4d5`). Coordinates below are at `7cb8389`. The operator
adopted the exception on 2026-12-07; this text remains PROPOSED until a
fresh contract review accepts it.

| Finding (lines at `7cb8389`) | Decision and resolution | Normative anchor | Tests |
|---|---|---|---|
| P2 (2707, 6328; `internal/workflow/verify_landed.go:1695`) | U16-97: one expected-only transformation in addition to U16-44's two. In the expected JSON only, the release golden's single `repository.git_version` (`"git version 2.55.0"`) becomes the exact trimmed `--version` output of a host probe, made before any shim, of the Git the shim then delegates to. Candidate bytes beyond the clock, every other member, the human report and the exit are untouched. Rejected: a live same-Git v0.22.0 comparison. | D56 “Release comparator host Git” | A5-T118; controls GV01–GV14 |

Implementation adjudication map (2026-12-07, U16-98 and U16-99) for the
R3 candidate's hosted CI investigation (`bin/a3-r4-investigate/ci/report.md`,
SHA-256 `fdccbb87…ac66`) and the A5-T141(c) reading
(`bin/a3-r4-investigate/t141c/report.md`, SHA-256 `c7e92c73…786c`).
Coordinates are at `7cb8389`.

| Finding | Decision and resolution | Normative anchor | Tests |
|---|---|---|---|
| Hosted Windows A5-T65/A5-T66 (`internal/gitutil/trailers.go:540-621`; `internal/workflow/verify_overlap.go:579`, `:590`) | U16-98: an operand that the platform's argv cannot carry unchanged is refused before Git runs; the result is unanswered, E-series maps it to `invalid-or-missing-evidence` and A3 to `query-failed`. Rejected: per-byte `?` wildcards with Go-side verification and a Go patch filter, both of which change D24. Operator ratification pending. | D49 “Platform argv encoding”; D24 | A5-T57, A5-T64, A5-T65, A5-T66 (host and injected re-encoding arms) |
| Hosted Ubuntu A5-T141(c) `publication <nil>` (row 6351) | U16-99: the substitute is a distinct allocation by fixture construction; a substitute that reuses A's ID and reproduces the binding bytes and registration is AE3's disclosed residual. No stronger identity is added. | AE3 “Identity lifetime”; A5-T141 | A5-T141(c) |

Rev-19 closure map (2026-12-07, U16-103) for independent contract review
`43002d94` of rev-18 `929d5422` (NEEDS REVISION, 0 P1, 0 P2, 1 MED,
4 LOW; `bin/a3-contract-rev18-review/report.md`, SHA-256 `cf375d38…5ac`).
Coordinates below are at `929d5422`. No rule, token or test changes;
R18-3 and R18-5 reword the A5-T75 and A5-T66 expectation cells to match
D49 and the existing tests, with no change to what any test asserts
(wording corrected in rev-20, R19-3). This revision remains PROPOSED.

| Finding (lines at `929d5422`) | Decision and resolution | Normative anchor | Tests |
|---|---|---|---|
| R18-1 MED (about 25 `trailers.go` cites, 2488–2495, 6906, 7037) | U16-103: the reviewer's option (a). Every pre-existing `internal/gitutil/trailers.go` cite returns to its `f0bd7ba` number, including the rev-3 and rev-4 audit records and the "code read at `f0bd7ba`" record. The Amendment 5 status paragraph no longer says production code is unchanged; it names the later commits per cited file, and the references section says rev-18 passages that name another commit use that commit's coordinates. The new map row's span is `540-621` at `7cb8389`; D49's `verify_overlap.go` and D56's `verify_landed.go` cites are labelled `7cb8389`. | Amendment 5 status; references | Disclosure only |
| R18-2 LOW (4885) | U16-103: D49 no longer lists `apply exited -1` for A3; A3's whole-patch apply carries no include, so the argv guard cannot refuse it. | D49 “Platform argv encoding” | Disclosure only |
| R18-3 LOW (6454) | U16-103: the A5-T75 skip cites A5-T94's probe-gated real-filesystem allowance within the A5-T93 glob family; the unrecorded A5-T69 precedent is dropped. | A5-T75 | Disclosure only |
| R18-4 LOW (2461–2462) | U16-103: the U16-97 paragraph now says acceptance or release, not code, waits for the fresh contract review. | Amendment 5 status | Disclosure only |
| R18-5 LOW (6437) | U16-103: the A5-T66 lossy negative's exit-0 skipped hunk and false equal are required only where argv is byte-transparent, matching the test and D49. | A5-T66 | Disclosure only |

Rev-20 map (2026-12-07, U16-107) for independent contract review
`ec266100` of rev-19 `c4e191ac` (APPROVED WITH NOTES, 0 P1, 0 P2, 0 MED,
3 LOW; `bin/a3-contract-rev19-review/report.md`, SHA-256 `8e246c44…0f0b`).
Coordinates below are at `c4e191ac`. The notes are applied editorially,
as R17-1 and R17-2 were under U16-71. No rule, row, token or test
obligation changes. This revision remains PROPOSED until the operator
ratifies U16-98.

| Finding (lines at `c4e191ac`) | Decision and resolution | Normative anchor | Tests |
|---|---|---|---|
| R19-1 LOW (2496–2500) | U16-107: the Amendment 5 status also names `verify.go`, `verify_all.go` and `verify_gitgate.go` (`3b9ad9cc`) among the cited production files changed after the pin. | Amendment 5 status | Disclosure only |
| R19-2 LOW (6934–6938) | U16-107: the references section says rev-19, not rev-18, restored the `f0bd7ba` pin for every pre-existing cite, and that several, not all, cited production files changed later. | References | Disclosure only |
| R19-3 LOW (2850–2851) | U16-107: the rev-19 map names the A5-T66 and A5-T75 expectation-cell rewording instead of saying that no row expectation changed. | Rev-19 closure map | Disclosure only |
| Raw seam method name (6121) | U16-107: `02444d89` renamed the raw seam's `close` method to `closeObject`, because the S7 PIB-445 source guard's name-based call graph resolved the builtin `close(ch)` to it (U16-104). The seam list follows the code; the raw call, its errors and the trace label `close` are unchanged. | D56 “Raw-metadata seam” | A5-T135, A5-T137 (unchanged) |

Rev-21 map (2026-12-08, U16-117 and U16-118). Operator decisions, not
review findings. Coordinates are at `6c76e1c0`. No product rule, row,
token or A5-T obligation changes.

| Decision | Resolution | Normative anchor | Tests |
|---|---|---|---|
| U16-117: the operator ratified U16-98 after the false-equal risk was explained | Rev-18 to rev-20 are ACCEPTED from 2026-12-08; the status lines, D49 and D56 “Release comparator host Git” say so. | Amendment 5 status; D49 “Platform argv encoding” | Unchanged (A5-T57, A5-T64–A5-T66, A5-T118) |
| U16-118: #17 option A (`bin/a3-r4-ci/windiag/`; runs `47777079958` and `47807334210` timed out in `internal/workflow` at 40 minutes) | The allowed-failure inventory (`.github/workflows/ci.yml`, step “Test (Windows full suite — allowed to fail, owned by GH #17)”) runs `go test ./... -count=1 -timeout 40m -skip '^TestA5Windows$'`. The blocking A3 step is unchanged and still runs that test. The step keeps `continue-on-error: true`; GH #17 stays open. ADR-051's 2026-11-03 statements about this step are dated records and are not amended. | D56 “Native Windows evidence” | `TestS7CIFullSuiteTimeoutGuard`: `windows-inventory-skip-{removed,widened,unanchored}`, `windows-inventory-extra-skip`, `windows-inventory-run-narrowed`. `TestA3WindowsCIStepGuard` and its `Mutations` companion independently check the exact inventory skip and its owner, including `inventory-{skip-removed,selects-a5,skip-overridden,reads-manifest,renamed}`, widened/mistyped skips, duplicate package owners and duplicate Windows invocations. |

## Decision (Amendment 5, D46–D57)

### D46. Trigger: one D13 row, landed mode, ancestry yes

A3 runs inside `arbitrateClosure` (`verify_anchored.go:667`) for a member
M ≠ T exactly when all of the following hold. They are listed in the order
the code already evaluates them:

1. M's state is `applied` or `active` (`verify_anchored.go:699-712`).
2. M's evidence is not terminal and its artifacts are not absent
   (`verify_anchored.go:716-723`). It is `Landed()`, meaning `exact` or
   `duplicate-equivalent` (`verify_anchored.go:726`), and its patch is
   present and non-empty (`verify_anchored.go:725-729`).
3. `runLadder(A, patch)` reports neither `MissingObject` nor `Err`
   (`verify_anchored.go:730-739`) and reports `Blocked`
   (`verify_anchored.go:740`).
4. T is in landed mode: `replayAnchor != ""`
   (`verify_anchored.go:513-516`).
5. D42's aggregate over M's exact attestations is `ancestryInHistory`
   (`verify_anchored.go:834-859`, `verify_anchored.go:872-883`).

That is exactly where landed-mode R14 is returned today.
`memberLandingDriftRemediation` (`verify_anchored.go:867-889`) is
refactored to return its ancestry outcome and its attestation set along
with its text; none of its decisions changes.

D48's report-path preflight is computed before classification can feed
an A3-assisted verdict. A failed preflight does not rescue or reclassify
M: at this existing trigger it refuses the skip with R29; earlier
terminal/ancestry/reader outcomes retain their released behavior.

Every other path is unchanged:
- forward mode: R14, with no ancestry query (D42);
- `ancestryNotInHistory`: R14b;
- `ancestryUndetermined`, including a shallow "no": R14b-undetermined;
- `MissingObject`: R22; `Err`: R10; terminal evidence: R15; absent
  artifacts: R19;
- context drift: skip with its advisory;
- a member V10 block (`verify_anchored.go:751-755`);
- evidence `none` (`verify_anchored.go:768-800`).

Every blocked member that meets the trigger runs A3. The closure loop
continues past a member only if its proof succeeds, so the first refusal
fails fast on that member, as today.

**Scope is the historical anchor in landed mode only.**
- Both reproductions and the downstream case are in landed mode.
- A is a fixed commit chosen by D14/D40, so its first-parent history
  cannot move.
- In forward mode the shadow root is the live `HEAD`
  (`verify_anchored.go:481-495`), there is no landing of T to bound the
  walk, and D42 gives no ancestry answer to build on. Forward mode is a
  non-goal (D57).

### D47. One Git environment, the rewrite gate, and the walk

**One environment (F1, N2).** Every Git command A3 runs uses the
verify evidence environment: the admission probes below,
the touch query (D49), the start ladder (D51), and each proof's
`read-tree`, `apply` and compare (D50).
- That environment is `evidenceCmd`/`runEvidenceGit`
  (`trailers.go:67-86`). It inherits the process environment and adds
  `GIT_NO_LAZY_FETCH=1` and `LC_ALL=C`. Commands run behind
  `ctx.gitGate()` (`verify_gitgate.go:55-63`).
- It is the environment that produced everything A3 builds on:
  - the run's single enumeration `ctx.commits`
    (`EnumerateCommitTrailersAt`, `trailers.go:301`) and every evidence
    classification;
  - D42's ancestry answer (`isAncestorChecked`, `verify_gitgate.go:74`,
    through `IsAncestorOffline`, `trailers.go:865`);
  - the D12 ladder (`verify_landed.go:1124`) and the D11 temporary index
    (`verify_gitgate.go:147`).
- D49 adds command-local byte-preserving argv configuration, not a
  different environment. A3 never uses the hardened environment
  (`hardened_env.go:18-29`).
  Rev-1 ran `diff-tree` there while everything else honored replace refs,
  and the reviewer showed that a replace graft then hides an unrecorded
  edit (A5-E11).

**Admission before capture (N2/N3).** In `newVerifyRunContext`
(`verify_landed.go:637-670`), capture the inherited environment once.
After the Git version/floor check, but before inventory, facts, HEAD or
commit enumeration, run the following admission checks in order:
selector presence, configuration selection, rewrite gate. **Immediately
after all three ordinary root admission checks pass**, establish the
immutable root-common here in the eligible root constructor, before
inventory, facts, HEAD capture and enumeration, outside any shadow
bracket. If root admission has already failed, do not call the
establishment reader; retain that admission's first cause and continue
ordinary verify. Share the saved refusal with nested and `--all` runs.
Do not abort ordinary verification: consult it only at D46's existing trigger,
before any A3 walk, index allocation or replay. A saved refusal keeps
`parent-landing-drift` with R29. Below the floor no probe is spawned.
This is before mode selection: forward as well as landed floor-eligible
runs are A3-capable (AE1); D46 still never consumes forward allocations.
This removes the lazy gate's pre-enumeration gap without changing D42 or
rescuing terminal members. Clean/no-A3 runs now pay the admission cost,
but do not report its refusal.

**Inherited selectors (operator confirmation 10).** If any of these
names is present (using `os.LookupEnv` platform semantics), even empty, refuse
`repository-selection` without issuing an A3 Git command. Inspect the
captured process environment, not `TempIndex.Env()`'s private
`GIT_INDEX_FILE` (`trailers.go:427-428`). List matching names in bytewise
order; never values.

| Names | Reason for inclusion |
|---|---|
| `GIT_DIR`, `GIT_WORK_TREE`, `GIT_COMMON_DIR` | Override repository, worktree or shared-store discovery; relative values resolve differently in root and shadow. |
| `GIT_INDEX_FILE` | Redirects the caller/shadow index; only tpatch's per-command private index is allowed. |
| `GIT_OBJECT_DIRECTORY`, `GIT_ALTERNATE_OBJECT_DIRECTORIES` | Redirect object reads/writes; relative availability differs by cwd. Absolute values are also conservatively refused. |
| `GIT_NAMESPACE` | Selects a refs namespace, even though not every local plumbing command honors it. |
| `GIT_CEILING_DIRECTORIES`, `GIT_DISCOVERY_ACROSS_FILESYSTEM` | Change where repository discovery stops. |
| `GIT_PREFIX`, `GIT_IMPLICIT_WORK_TREE`, `GIT_SUPER_PREFIX` | Git setup/prefix controls; neither their caller intent nor their root/shadow interpretation is part of A3. |
| `GIT_CONFIG` | Redirects the config-query command's input, so its answer need not describe what the proof commands load. |

These 13 names include the selection subset of
`hardened_env.go:32-55` and `internal/gitutil/ignore.go:194-215`, but
**refuse**, never scrub. Empty-but-set is refused because meanings differ
by variable and command; an empty selector is not proven equivalent to
ordinary discovery.

**Configuration selection.** In the same pre-capture inherited-name
check, also collect `GIT_CONFIG_GLOBAL` and `GIT_CONFIG_SYSTEM` **if set
and their raw value is not absolute** (`filepath.IsAbs`, no cleaning,
expansion or lookup). An empty-but-set value is not absolute. Refuse
`repository-selection` before any A3 Git command: print the sorted
offending **names only**, never values. Even a currently harmless or
nonexistent relative file can select different config after recipe
replay in a shadow; a final probe cannot undo intervening effects.
Unset or absolute values pass this form check, not the effective-name
checks below. Ordinary verify is unchanged; this does not repair #30.
`GIT_CONFIG_COUNT`, `GIT_CONFIG_KEY_*`, `GIT_CONFIG_VALUE_*`,
`GIT_CONFIG_PARAMETERS` and `GIT_CONFIG_NOSYSTEM` are not refusal
triggers by themselves; the four gc/maintenance keys in
`internal/testutil/gitpin.go:21-30` must pass.
Before the rewrite queries, use one evidence command:

```
git config --null --show-scope --name-only --get-regexp '^core\.(worktree|bare)$'
```

Parse NUL-delimited (scope, key) pairs (A5-E15). Refuse
`repository-selection` for `core.worktree` in **any** scope, or
`core.bare` in command, global or system scope, regardless of value or
later overrides. Local/worktree-scope `core.bare` remains normal trusted
repository configuration. Thus both injection mechanisms cannot redirect
selection behind the admission check; repository configs explicitly
relocating a worktree are conservatively unsupported too. Print key
names, not values or source-file paths. Exit 1 with empty output means no
matching key; other failure, unknown scope/key, or malformed pairs is
`query-failed`. No shell parsing of injected config is needed.

`GIT_REPLACE_REF_BASE` and `GIT_GRAFT_FILE` are handled by
`replaced-history`, not this selector token. `GIT_SHALLOW_FILE` is
allowed subject to the shallow walk rules. `GIT_NO_REPLACE_OBJECTS` and
`core.useReplaceRefs` do not waive the rewrite gate. Ordinary
`objects/info/alternates` and linked-worktree gitfiles are trusted
repository data, not inherited selectors; the admission does not reject
them merely for existing.

Enabling inherited `GIT_ICASE_PATHSPECS` or `GIT_GLOB_PATHSPECS` conflicts
with D49's `GIT_LITERAL_PATHSPECS` (exit 128 → `query-failed`);
`GIT_NOGLOB_PATHSPECS` is compatible and D48 excludes its remaining
leading-`:` magic, while ICASE widening in legacy D18 is a superset
(fail-closed for equality), so there is no new selector refusal.

**The rewrite gate.** One environment is not enough on its own.
Replace refs can substitute commits, trees and blobs, and grafts rewrite
parents (A5-E11). A view that is consistent under replacement can
therefore still differ from the content-addressed history that the
trailers attest. A3 turns a failure into a skip, so it proves nothing
about a rewritten view.

After selector/config admission, the pre-capture probe
refuses `replaced-history` when any of these holds:
1. `GIT_REPLACE_REF_BASE` or `GIT_GRAFT_FILE` is present in the process
   environment, with any value, including empty;
2. `git for-each-ref --count=1 --format=%(refname) refs/replace/` prints a
   ref;
3. the path printed by
   `git rev-parse --path-format=absolute --git-path info/grafts` exists
   (`os.Lstat`; `ENOENT` means absent).

A non-zero exit, unparsable output, or an `Lstat` error other than
`ENOENT` is `query-failed`. The rewrite probe costs two Git processes;
including configuration admission, at most three for those checks per
context. A shadow has one additional binding query below; the caller's
root, even when itself a linked worktree, has no shadow binding query.

Why refuse rather than switch replacement off:
- Switching it off for A3 alone (`GIT_NO_REPLACE_OBJECTS=1` or
  `core.useReplaceRefs=false`) recreates rev-1's mixed view, because
  `ctx.commits` and D42 were computed with replacement on.
- Switching it off for all of verify would change every existing report,
  which is outside A3.
- A repository whose replace refs are disabled by `core.useReplaceRefs`
  or `GIT_NO_REPLACE_OBJECTS` is still refused. This over-refusal is
  deliberate: the probe does not model which setting each command honors.
- D42 and the existing ladder already honor replacement. That is
  pre-existing and unchanged. A3 builds on them only after this probe has
  passed, under the stable-history assumption below.
- Like the rest of verify, A3 trusts the object database itself,
  including alternates and commit-graph files. Shallow state is handled
  by the walk below.

**Every used Git context (R3-3).** The root probe cannot describe config
visible only in a linked worktree. Run the same effective-name query
and rewrite queries in the root and **each actual shadow/linked cwd**
whose answers an A3-assisted report relies on:
- Root admission remains before capture. Immediately after each shadow
  allocation, before its first verify Git command or recipe replay,
  collect admission in that exact cwd, unless root admission or the
  sticky latch already forbids all A3 (then issue no further A3 probes).
  The temporary root index is not
  a different config context: its sole extra selector is tpatch's private
  `GIT_INDEX_FILE`. Ordinary caller linked worktrees are the root context.
- Cache initial admission by `(absolute cwd, allocation identity)`, not
  by common git-dir, slug or config-file name. A reused pathname after
  recreation is a new allocation. Give contexts deterministic run-local
  labels (`root`, `shadow:<slug>:<allocation ordinal>`); output those,
  never temp paths, include paths, conditions or values.
- A forbidden effective key is `repository-selection`; failed or
  inconclusive query is `query-failed`, with context label and query
  name only. The existing direct-name/rewrite reasons retain precedence.
  At D46, no skip or cached proof may be authorized until all contexts
  already used by that report have clean initial admission. A new
  context used later must be admitted before contributing to the verdict.
- `include`/`includeIf` and generic COUNT/PARAMETERS remain allowed.
  Even with an **absolute** GLOBAL/SYSTEM file, a conditional include
  can select `core.worktree` only in the shadow: query every actual cwd;
  conditional identity/gc includes pass. A relative file selector is
  already refused above, regardless of its contents (A5-E17).
- The parent unions its own context IDs with the IDs of every consumed
  nested pass, including cache hits. D54 revalidates **all** of them,
  unmemoized, before publication. A per-context failure cannot be hidden
  by a clean root result. Distinguish Git-view failure from a local
  identity-read error as follows.

**Allocation ownership (rev-11, U16-33).** For *every* successful production
`createShadow`, the very next operation is to sample the returned pathname
without following its final component (AE3's Unix `Stat_t` or Windows
`FileIdInfo` adapter). Freeze owner, exact absolute path and this result in
one ownership record. This is **first acquisition**, not an equality test;
an unknown tuple stays unknown. Acquisition is counted **outside W**
(AE9; U16-45). A local acquisition failure, once A3 needs that
allocation, renders D53's local D47 diagnostic with class
`identity-unavailable`, exactly as a bracket-endpoint failure does. It runs even on lexical veto, dormant and
forward paths, an earlier admission refusal/latch, and early unwind. It
is **separate from W1**: do not count it in W's 4+3+3, reuse it as a
bracket endpoint or defer it until a dependency is read. W1, if reached,
samples afresh. A missing valid allocation tuple cannot be reconstructed
at W1, publication or cleanup. Ownership assumes that the path initially
observed is the one just returned by the trusted allocator; these are not
an atomic operation.

Each allocation has its own initially clear, monotone `lost` flag, not a
copy of the shared D54 latch. Record affirmative loss/change on acquisition,
at either D47 bracket, at **any** W check, or on the finalizer's own
observation. Acquisition/bracket/W loss invalidates A3 under D54; the
own final prune only records its private result and cannot rewrite public
output. A local metadata failure does not set `lost`. Neither another
allocation's loss nor a generic Git-query failure proves this one lost.
The mutable ownership record is shared by allocation ID; immutable AE4
record copies cannot reset this flag.

**Linked-worktree binding (rev-11, U16-35; ordered in rev-12, U16-41/U16-42).**
Do not run A3 Git probes on a missing/invalid original tuple or
known-lost allocation. The **binding query** is exactly this argv
(separate arguments, no shell) in the captured cwd:

```
git rev-parse --path-format=absolute --show-toplevel --absolute-git-dir
```

Use the gated offline path (`verify_gitgate.go:200-205`,
`gitutil/trailers.go:68-80,86-92,910-914`); the
[Git 2.36 manual](https://github.com/git/git/blob/v2.36.0/Documentation/git-rev-parse.txt)
specifies both absolute path outputs. On the success path require exactly
two nonempty absolute path records terminated by LF, top-level then
per-worktree Git directory. No `TrimSpace`, splitting on spaces, case
folding, or guessed cwd. Refuse ambiguous framing, embedded NUL or CR.
Compare native absolute path spellings componentwise (convert Git's `/`
to the host separator only; never resolve an alias). Keep the **original
stdout bytes, including both terminators**, privately and immutably.

*Trusted root-common.* Establish `<root-common>` from the admitted
caller root at the constructor point above. Read the root's `.git`
directory or gitfile, then the admin directory's `commondir`; use the
admin directory itself **only if `commondir` is absent**. Never use a
candidate's answer. Require the retained path to name a valid directory.

*Reader bounds and framing (U16-58/U16-64; identical at establishment
and 6a).* Git v2.36.0 [`read_gitfile_gently`, `setup.c:793-849`](https://github.com/git/git/blob/v2.36.0/setup.c#L793-L849)
requires a regular gitfile, at most `1 << 20` bytes **including**
terminators, an exact-length read and the literal 8-byte prefix `gitdir: `.
Reject oversize before trimming; a short/failed read is I/O failure.
[`get_common_dir_noenv`, `setup.c:301-323`](https://github.com/git/git/blob/v2.36.0/setup.c#L301-L323)
requires a positive byte count for a present `commondir`; a successful
zero-byte read is malformed, not the absent-file fallback. Remove **all**
trailing CR and LF bytes from both values and nothing else. Refuse an
empty framed operand (including a terminator-only `commondir`) and an
interior NUL, CR or LF; never truncate or trim other whitespace.

*Classify raw operands before prefixing (U16-64).* For **each** framed
gitdir target and `commondir` value, use the same pure, platform-selected
byte classifier at establishment and 6a, before any prefix, `Join`,
`Clean`, filesystem resolution or `IsAbs`-based fallback. Git's Windows
predicate treats either leading separator or a DOS drive prefix as
absolute ([v2.36.0 `cache.h:1269-1272`](https://github.com/git/git/blob/v2.36.0/cache.h#L1269-L1272),
[`compat/win32/path-utils.h:4-13`](https://github.com/git/git/blob/v2.36.0/compat/win32/path-utils.h#L4-L13),
[`path-utils.c:3-25`](https://github.com/git/git/blob/v2.36.0/compat/win32/path-utils.c#L3-L25));
the host's `filepath.IsAbs` alone is not this classifier.

| Raw operand | Base choice (no lexical cleanup yet) |
|---|---|
| POSIX | Leading `/`: absolute, no prefix. Otherwise ordinary relative; `\` and `:` are not a separator or drive introducer. |
| Windows ordinary relative, no volume or leading separator | Prefix the containing directory (gitfile) or uncleaned admin directory (`commondir`) and one host separator. Use the same bases for POSIX relative operands. |
| Windows fully qualified admitted drive, e.g. `C:\x` or `C:/x` | Absolute, no prefix; no case repair or exemption from later spelling checks. |
| Windows drive-relative (`C:`, `C:x`), a single leading separator (`\x`, `/x`), or a Git DOS drive prefix outside the admitted drive grammar | Refuse `noncanonical-root`; do not ask for a drive cwd, invent a volume or prefix the containing directory. |
| Windows UNC or device volume | Classify before the single-separator rule; preserve the existing `identity-unavailable` refusal without following it. |

The retained path is the absolute, lexically cleaned path built from the trusted caller
spelling and those metadata bytes; no resolved spelling is substituted.
Each allocation's caller-spelling preflight checks it (rev-13, U16-47).
*Uncleaned resolution check (rev-14, U16-51).* When establishing it,
also run `filepath.EvalSymlinks` on the **uncleaned** strings, with no
`Join`, `Abs` or `Clean` first: (i) the admin directory as reached —
the gitfile's gitdir target as written (when relative, prefixed by the
gitfile's containing directory and the host separator), or `<root>`
plus the host separator plus `.git` when `.git` is a directory; and
(ii), when `commondir` is present, string (i) plus the host separator
plus `commondir` as read (`commondir` alone when absolute). Each result
must equal its cleaned retained counterpart (the cleaned admin
directory; `<root-common>`) byte for byte. `walkSymlinks` expands a link
before applying a following `..` (`path/filepath/symlink.go:16-149`),
as the kernel does when Git opens `<admin>/<commondir>`, while `Clean`
drops the linked component first; review `f5e69d70` measured
`main/.git/wl/<name>/../..` resolving to `other/.git` but cleaning to
`main/.git`. Malformed metadata, a refused ambiguous operand or a
resolution result different from the cleaned spelling is `noncanonical-root`;
I/O or resolution errors are `identity-unavailable`. Freeze the class,
not a root-labelled sticky cause. Each allocation's preflight consumes it
locally as `query-failed: context-cwd@shadow:<slug>:<ordinal>: <class>`,
before its first Equal; even later allocations use their **own** label
and the frozen class, with no D54 latch or allocation loss. Cleanup
requires its own fresh Equal. A **positive** result is never reused as
proof (rev-15, U16-56): it only lets an allocation proceed to its bracket, and every
binding bracket re-proves it against current metadata in step 6a
(below). Resolved strings are compared and discarded, never retained,
passed to Git or substituted. A successful sample confirms that the
caller resolves to the retained common directory **at that sample**;
step 7 observes the allocation, not the caller's metadata. Subject to
stability during those reads, steps 5 and 6 therefore compare against
that directory, not a lexical neighbour. Aliases neither stage detects still end at
step 5 as conservative loss. This reads private Git
metadata of the trusted root, not dependency paths or a candidate's
registration; it adds no Git process.

*Caller-spelling preflight (U16-42; entry stage rev-13, U16-47).* Once
per allocation, at admission, after acquisition and before the first
Equal, decide **independently of any candidate answer** whether the
trusted caller spelling of the captured allocation path, and the
retained `<root-common>` path, are canonical. Two refusal-only stages
run in order on each path:

1. **Link stage.** Go's `filepath.EvalSymlinks` of that spelling
   (`path/filepath/symlink.go:16-104`; on Windows also `evalSymlinks` →
   `toNorm`/`normBase`/`normVolumeName`,
   `path/filepath/symlink_windows.go:15-41,61-118`, which normalize
   long-name case through `FindFirstFile` and upper-case the drive
   letter) must return byte-identical native spelling.
2. **Entry stage (rev-13).** From the volume root down, each
   component's bytes must equal, exactly and without case folding or
   Unicode normalization, one name returned by a stdlib read of its
   parent directory: each distinct parent is opened once with `os.Open`
   and one continued `Readdirnames` stream (`os/dir.go:55-81`) is
   searched for every name needed from it by either path, then closed
   when all are found or at EOF (rev-14, U16-54(b); on
   Windows the stored long `FileName` of each entry,
   `os/dir_windows.go:166-174`). Unix `walkSymlinks` appends the input
   component bytes and only `Lstat`s them
   (`path/filepath/symlink.go:75-94`), so on a case- or
   normalization-insensitive volume the link stage returns an alias
   byte for byte (review `1a10d55f`, R12-1, measured on macOS); the
   entry stage sees the stored name instead.

Listings are shared within one preflight: in the standard layout
`<root-common>` is `<root>/.git`, so the single listing of `<root>` is
searched for both `.tpatch` and `.git`, and no extra listing is opened. Coverage: macOS case and
Unicode-normalization aliases (the listing returns the stored bytes);
Linux case-folding directories and symlinked ancestors; on Windows,
case (stored `FileName`), 8.3 short names (the listing returns the long
name, so a short component misses; the link stage also expands it) and
drive letters (not a component; the link stage upper-cases them, so a
lower-case letter fails there). A volume that is not a drive letter
(UNC `\\server\share`, `\\?\` or `\\.\` forms) has no parent listing, so
the preflight refuses it without reading. The volume kind comes from a
host-independent pure classifier, `a3VolumeKind`, over the spelling's
bytes (ASCII drive letter `X:`; UNC with either separator; `\\?\`;
`\\.\`; none for a Unix `/` root). It is unit-tested on every OS, and a
native Windows leaf asserts that it agrees with `filepath.VolumeName`
on the same inputs. The link and listing operations sit behind an
injected seam with a selectable separator model, so T142(a′)'s
Windows-shaped case and 8.3 sub-cases run on every OS without passing
vacuously (rev-14, U16-54(a)).

The result can **only refuse**: it never authorizes Equal or a binding,
never replaces the captured spelling, is never passed to Git or stored,
and never repairs, case-folds or follows a candidate. A link-stage
difference or an entry-stage miss makes the binding **inconclusive**
(`noncanonical-root`); an error from `EvalSymlinks`, a parent open or a
directory read (including permission), or a non-drive-letter Windows
volume, is likewise inconclusive (`identity-unavailable`). Either
refuses this allocation's admission locally before the first Equal, any
shadow probe or the binding query, and sets no `lost` from that fact
alone; the finalizer decides cleanup on its own fresh Equal. The
reads are spelling classification, not identity: they read entry names
only, compare one component, retain nothing and authorize nothing, so
none needs to sit inside a bracket. The allocation's identity stays with
acquisition and Equal, and the binding with the bracketed query and
registration reads. A rename between the preflight and the bracket (for
example a case-only rename of an ancestor) either breaks Equal or
changes Git's reported bytes at step 5, which is loss: conservative,
never a pass. Listing an ancestor such as the root reads entry names,
not dependency content, and the names are never evidence. A3 is
therefore unavailable under a caller root spelled through a symlink,
junction, short name, non-canonical case, Unicode-normalization or
other alias, on a non-drive-letter Windows volume, or below an ancestor
the process cannot list (Consequences). The stages do **not** detect
every volume, mount or firmlink alias (review `f5e69d70` measured a
macOS `/System/Volumes/Data/...` spelling passing both; Linux bind
mounts are untested): when Git then reports a different top-level
spelling, step 5 latches loss conservatively (a leftover, never a
pass), as A5-T88 and A5-T121 record (rev-14, U16-53). Native positive fixtures use
canonical roots, not an alias of the system temporary directory.
Windows and Linux behavior here is reasoned from Go 1.26.5 source, not
executed.

*Bracket order (U16-41).* At initial shadow admission **and** at each
publishing revalidation, per consumer, per retained context (including
every depended-on cached child), the success path is exactly:

1. *Trusted inputs already established:* `<root-common>` and, at
   admission, this allocation's passed spelling preflight. Publication
   requires the binding committed at admission and repeats neither;
   step 6a is a freshness check, not a re-establishment.
2. *First Equal:* a fresh no-follow observation of the captured path,
   Equal to the allocation tuple; close its handle.
3. *Applicable D47 probes* in their D47 order: the shadow's existing
   config/replace/grafts admission probes at admission; the
   effective-name/replace/grafts probes at publication.
4. *Binding query*, once.
5. *Parse* the frozen stdout: framing, top-level = captured path, admin
   dir lexically `<root-common>/worktrees/<one nonempty name>` (not `.`
   or `..`). A malformed or foreign admin path is refused here, before
   anything at it is opened.
6. *Registration reads:* read that admin dir's `commondir` and `gitdir`
   files and perform **every** filesystem resolution they need. Relative
   metadata paths resolve against the admin dir. `commondir` must
   resolve to the directory `<root-common>`; the `gitdir` backlink must
   identify precisely the captured path's `.git` file (not a matching
   basename). Reject ambiguous metadata; never search for a different
   registration.

   6a. *Root-common freshness (rev-15, U16-56), refusal-only:* re-read
   the trusted caller root's `.git` entry — a gitfile's bytes, or a
   directory taken as the admin directory as at establishment; any
   other type, or a change between the two forms, refuses — and that
   admin directory's `commondir` bytes when present. Apply the same
   pre-strip reader bounds, framing and raw operand classification
   as at establishment (U16-58/U16-64), before prefixing either value;
   form the **uncleaned** admin and admin-plus-`commondir`
   strings afresh and run `filepath.EvalSymlinks` on each. Require (i)
   each result to equal its freshly cleaned counterpart and (ii) the
   freshly cleaned common directory to equal the immutable retained
   `<root-common>`, both byte for byte. Never rebind, re-establish or
   replace the retained spelling, and never pass a resolved string to
   Git. The positive establishment result is not consulted.
7. *Last Equal:* a fresh no-follow observation Equal to the allocation
   tuple; close its handle.
8. *Commit:* at admission store the original stdout bytes as the
   binding; at publication require them byte-equal to the saved binding
   and allow this consumer to publish.

The closing observation follows the **complete binding operation**
(steps 3–6a), not merely the Git process. No registration, root
metadata or other filesystem read happens after step 7; only pure
comparisons of values frozen in steps 4–6a may finish in step 8. Neither endpoint is shared
with acquisition, W1, the finalizer or another bracket. A refusal at
any step short-circuits every later step, including the last Equal, and
the first observed cause is kept. Never cache a bracket, substitute
clean root answers or rerun a W phase. The caller root still runs only
its original probes. No step reads dependency data or fills a record.
Rev-11's admission bracket around the query alone is widened to enclose
the admission probes and the registration reads, at the same price: two
observations and one Git process (AE9); rev-15's step 6a adds, per
reached bracket, at most two caller metadata file reads (the gitfile and
`commondir`; bytes proportional to their lengths, including bytes later
stripped) and two uncleaned `EvalSymlinks` resolutions, no Git process
(priced rev-17, U16-69); establishment's reads happen once, in the root
constructor. Only the gitfile has a fixed ceiling; Git reads `commondir`
to EOF ([`setup.c:307-309`](https://github.com/git/git/blob/v2.36.0/setup.c#L307-L309)),
and A3 adds no cap and no refusal class. Trust Git's registration
metadata to the same extent as D47 trusts other linked-worktree metadata.

| Binding observation (at admission or publication) | Disposition |
|---|---|
| Path not-exist, wrong type/reparse, two valid IDs differ, differing binding bytes, or an affirmative foreign/non-linked/unregistered Git context: a foreign admin path in step 5, or in step 6 a `commondir` resolving to a different valid directory or a backlink naming a different `.git` | Set **this allocation's** `lost` and D54 (`query-failed/context-cwd@<label>`). No publication, promotion or rebinding. |
| Inconclusive local result with no earlier affirmative change: the spelling preflight (`noncanonical-root` or `identity-unavailable`), or a local identity error at acquisition or at either bracket endpoint (`identity-unavailable`, including an unsupported ID or close error) | Local refusal for the dependent admission or consumer; D53's local D47 diagnostic. No loss flag, D54 latch or R30. No retry/refill. A different consumer's independent publishing bracket is not poisoned; a missing initial tuple/binding remains unusable. |
| Binding query fails to run, exits nonzero, produces malformed output, or a step-6 registration read cannot be completed conclusively | D47 Git-view failure: latch D54 `query-failed/context-cwd@<label>`, no publication. Inconclusive alone is not affirmative allocation loss; a successful query whose bytes differ from an already saved binding is affirmative change even if the new output is malformed. Earlier independent D47 failures keep their original first cause. |
| Step 6a refuses after a positive establishment: comparison (i) or (ii) fails; `.git` form changes; reader bounds, framing or raw operand classification refuse; or a read/resolution fails | **Root instability**: latch `query-failed/context-cwd@root` with the reader's class. No new binding, rebinding or A3 publication; no further A3 admission or publication this run. At admission with no pending dependent result, keep the specific detecting R29 `query-failed`. At dependent publication, render D54/R30 `snapshot-unstable`, never the Local rebuild. U16-43 supplies **only the scope**: remove the whole assessment and promotion. No allocation `lost` from this fact alone; cleanup requires its own fresh Equal. An earlier affirmative step-5/6 failure keeps first cause and does not reach 6a. |

These are samples around **separate** commands and reads. Stability of
the directory, its `.git` link and its registration *during* steps 3–6a
is an accepted, disclosed assumption: replacement and restoration
entirely inside the bracket, reproducing the binding bytes, registration
files and endpoint IDs, can go undetected. Candidate registration is
sampled at step 6, caller metadata at 6a, allocation identity at step 7.
A caller change first made **after the last 6a sample** in a bracket
is not sampled there, even if it is never restored. A continuing change
of the root-common is detected at the next **reached** 6a, if any.
There is no lock, monitoring, fourth evidence phase, post-Equal read or
post-publication check (U16-65).

**Context lifetime.** Move verify's shadow cleanup from the inner
arbitration return (`verify_anchored.go:507`) to report-finalization
ownership, so admission can be rechecked in the actual context. Hold
every shadow until that report finalizes; release ordinary-only ones
then, except for successful nested results. Retain the contexts supporting
a successful A3-dependent report **or any cached nested pass** until
the shared `verifyRunContext` is closed
(single verify return or `--all` completion), and re-probe them for each
consumer with A3 evidence. Even an ordinary child pass may later support
an A3-dependent parent, so retain its context IDs/cleanup ownership too. Keep the
existing owner naming; retain each
allocation's cleanup handle rather than recomputing it from mutable
nested mode. Every owner executes one cleanup decision on return/error
or withdrawal, or at context close if retained; this does not guarantee
deletion.
Three lifetimes are distinct (U16-19): this allocation retention/cleanup
ownership, AE4's immutable records retained for consumers, and AE3's
observation handles. The cleanup handle is an ownership record, **not**
an open directory descriptor. Observation handles are opened separately
for W1/W2/W3 and closed within that phase on success, error or panic,
before replay, snapshot, reset, consumer reads or any prune. No directory
handle survives inter-phase, nested or cache retention. Every owner
cleanup path (early V7, snapshot/reset/terminal errors, withdrawal,
nested unwind and context close) runs only after phase-local close.
No stronger `git clean`, changed `CreateShadowEnv`, owner/nonce policy,
retry or recreation is authorized.
**Captured-path finalizer (rev-11, U16-33/U16-34).** A retained
finalizer may delegate **only on positive ownership evidence at the
last check**. Released `ctx.pruneShadow(slug)`
(`verify_gitgate.go:169-174`) recomputes the owner and calls
`PruneShadowEnv`, which reaches `ResolveShadow` and picks the **newest**
same-owner shadow (`gitutil/shadow.go:115-126`, `:138-147`). A retained,
delayed finalizer could therefore delete a newer allocation B of the
same owner. The rev-9 review (R9-3) demonstrated this.
- *Capture.* When `ctx.createShadow` returns, the allocation's ownership
  record freezes its first identity result and these two values:
  - the owner, which is `ctx.shadowOwner(slug)` evaluated once at
    allocation (`verify_gitgate.go:182-195`) and includes the nested
    `<slug>.overlap-<nonce>` form;
  - the **exact absolute path** that `createShadow` returned
    (`verify_gitgate.go:159-164`).

  Neither value is recomputed later.
- *Gateway.* A new private `ctx.pruneShadowAt(alloc)` in
  `verify_gitgate.go` runs the pure `ctx.gitGate()` check, which spawns
  no Git (`verify_gitgate.go:55-63`). On a gate error it records
  `gate-refused` and runs nothing. Only on the final Equal below may it
  call an **additive exported** path-targeted gitutil helper with `ctx.offlineEnv()`. The
  gateway owns the ownership decision; the helper requires the same
  lexical owner/path shape before dispatch to the unchanged pruner, not
  a second filesystem observation, selection or ownership receipt.
- *One cleanup decision, in this order:*
  1. Check that `path` is absolute, that its parent is
     `<abs repoRoot>/.tpatch/shadow`, and that its base is
     `<owner>-<ts>` where `ts` parses with `shadowTimestampLayout`. A
     violation records `not-owned` and removes nothing.
  2. If **this allocation's** `lost` is already set, record `not-owned`
     without reopening the path (even if it now looks equal); if no
     valid allocation tuple exists, record `identity-unavailable`.
     Neither branch delegates. Another allocation's D54 latch is not a
     cleanup veto, and neither is a local D47 refusal of this
     allocation (including `noncanonical-root`, U16-42): such an
     allocation proceeds to steps 3–4, so a healthy alias-spelled
     allocation ends `prune-completed`.
  3. Immediately before delegating, make one fresh no-follow path
     observation with the same AE3 adapter. Not-exist sets `lost` and
     returns `absent`. A wrong type, reparse point or different valid ID
     sets `lost` and returns `not-owned`; any local error, including close failure,
     returns `identity-unavailable`. No removal in any of these cases.
     Close the observation handle **before** dispatch; a pre-existing
     affirmative loss is not overwritten by an unwind close error.
  4. Only a **valid Equal**, fully closed, dispatches once to the
     unchanged `pruneShadowPath` on the frozen path
     (`gitutil/shadow.go:309-333`). Nil records `prune-completed`;
     an error records `failed` with the error. No postcheck can identify
     who removed an absent directory.
- *Unchanged.* No finalizer whose lifetime A3 extends calls
  `ResolveShadow` or `PruneShadowEnv` (no owner-to-newest lookup). These
  stay byte-unchanged: `CreateShadowEnv` (including its prior same-owner
  prune, `gitutil/shadow.go:72-74`), `PruneShadowEnv`, `ResolveShadow`,
  `pruneShadowPath`, owner naming and nonce policy. The one-attempt
  rule, error and panic handling, and public compatibility below are
  also unchanged.
- *Where each finalizer applies.*
  - Every floor-eligible run with an allocation runs D47 admission, so
    it is A3-capable (AE1). In production, therefore, the captured-path
    finalizer is verify's **final prune for every allocation**,
    including ordinary runs, nested E6 allocations and `--all` entries.
  - The released `defer func() { _ = ctx.pruneShadow(slug) }()` at
    verify_anchored.go:507 remains only on a test cleanup/lifetime arm:
    A5-T95 *capture off, D47 on*, or A5-T118 *fully A3 off*. Neither
    extends the released cleanup lifetime.
  - Non-verify callers of `PruneShadow` (`internal/cli/cobra.go:3471`,
    `internal/workflow/accept.go:133`) are untouched.
- *Git-count parity on ordinary runs.* Released: one `ReadDir` plus
  `pruneShadowPath`'s two Git commands (`worktree remove --force`,
  `worktree prune`). With a stable owned allocation the new finalizer
  makes its fresh identity observation and runs the same two; if that
  path is observed absent it delegates nothing. T95 compares full
  ordinary counts with identical D47 work; it is not release-count parity.

**Cleanup-owner outcome (rev-11, U16-34).**
- Each allocation's finalizer records a **private** cleanup-owner outcome
  on its ownership record: `absent`, `not-owned`, `identity-unavailable`,
  `gate-refused`, `failed`, or `prune-completed`. These are the only
  receipts; no transient `attempted` state is needed. Nil means the
  delegate finished without error, **not** “this call removed A”:
  Git's remove status is discarded and `RemoveAll` can succeed on an
  already absent path. Assert external disk/registration state separately.
- Verify's **own final prune** keeps released public behavior, as
  verify_anchored.go:507 discards it today. It changes no single,
  nested-E6 or aggregate `--all` report, persisted record, Go error or
  CLI exit.
- It does not mask or replace a primary error or panic: the prune runs
  in the deferred cleanup after phase close, and a panic still
  propagates. It is not retried.
- A failed final prune never counts as a successful removal in any A3
  bookkeeping, and a context whose retained allocation then vanishes
  still revalidates as inconclusive.
- A **prior** same-owner prune inside `CreateShadowEnv`
  (`gitutil/shadow.go:72-74`) keeps its released failure path: the
  allocation error becomes the existing V7 "cannot allocate shadow
  worktree" block (verify_anchored.go:496).
- Publicly propagating a final-prune error would be a compatibility
  change and is **not** proposed.
- A phase-close failure (AE3) is a separate outcome and never stands in
  for either prune fault.

**Same-path recreation residual (disclosed).** A captured path is
`<owner>-<ts>` with
`shadowTimestampLayout = "2006-01-02T15-04-05.000000Z"`
(`gitutil/shadow.go:41`). `CreateShadowEnv` computes `ts` after its
prior prune (`gitutil/shadow.go:72-74`, `:85-87`) and refuses an existing
path (`gitutil/shadow.go:91-93`). A later allocation can therefore
reuse A's exact path only with the same owner and a wall clock that
repeats A's microsecond, for example after a backward clock step or
across processes or hosts with skewed clocks sharing the checkout. A's
finalizer targets that spelling; a different observed tuple now vetoes
dispatch. File-ID reuse can defeat the distinction. Even without clock
repetition or ID reuse, **check-then-delete is not atomic**: a directory
or file substituted after the last Equal and before/during the unchanged
path-based pruner can still be removed. Closing before dispatch is
required, not exclusion. No portable atomic remove-if-same is claimed.
The window is in `.tpatch/shadow/`; no change of pruner, naming or nonce.

**Cost of refusal.** If the allocation still exists and cleanup is
vetoed, its checkout and registration can remain. Expect such leftovers
on identity-unsupported volumes, local metadata errors or substitution.
A later unchanged same-owner prior prune reaps bare-slug leftovers;
nested `<slug>.overlap-<nonce>` leftovers persist across runs until
manually removed. A veto by **this finalizer** is not protection against
a subsequent released prior prune. No retry, repair or added Git clean.
Do not substitute a query in a different cwd for a pruned context; a
missing retained context is inconclusive revalidation, not clean.
Retaining a shadow retains a full worktree checkout and its index; peak
disk use grows with the sum of live checkout sizes (objects are shared).
`CreateShadowEnv` prunes prior same-owner shadows before allocating
(`internal/gitutil/shadow.go:72`). A concurrent tpatch process verifying
the same slug can therefore remove a retained top-level shadow. Preserve
the released bare-slug and nested E6 owner naming; do not introduce new
nonce-qualified owners in v0.23.0. If the retained allocation vanishes,
do not recreate it or probe from root: revalidation is inconclusive,
and D54 latches even if captured HEAD is unchanged (A5-T77).

**Windows contention (reasoned, not executed).** Go 1.26.5's
`os/root_windows.go:86-95` opens a root through `syscall.Open`;
`syscall/syscall_windows.go:395` selects read/write sharing without
delete sharing. Even one bounded observation phase can therefore briefly
obstruct another process's same-owner prune, possibly after partial
removal of contents. Phase scope removes the inter-phase reservation,
not this concurrent interval. Released verify already runs Git
subprocesses with this allocation as cwd: `runShadowGit` and
`shadowApplyCheck` (`verify_gitgate.go:196-223`) reach
`RunOfflineGitIn`/`RunOfflineGitInResult` (`trailers.go:910-914`,
`trailers.go:940-945`), whose `evidenceCmd` sets `cmd.Dir`
(`trailers.go:76-82`). This establishes existing bounded subprocess
intervals in the allocation, **not** identical Windows sharing behavior,
duration or contention rates. No native Windows comparison was executed.
Capture adds a bounded potential prune-obstruction interval even on
ordinary paths; full concurrent ordinary-path parity is not promised.
In W capture alone (AE9), per allocation on Windows, at most seven short path
metadata handles (W1: pre-open, pre-read recheck and phase end; W2 and
W3: pre-open and phase end) and three `Root.Open(".")` dot files. Each
closes before its observation returns. Path handles request
`FILE_READ_ATTRIBUTES` with delete sharing, where stdlib's own stat
handle requests none (`os/stat_windows.go:75`). Whether such a handle
still delays a concurrent removal is not established here; it is
disclosed as part of the same bounded interval. Conversely, a concurrent
holder can make one of these opens fail. Rev-11's acquisition, D47
brackets and final check add separate short metadata-handle intervals
(AE9), never cross-phase handles. For W checks the outcome follows AE3's
root outcome table: an affirmative not-found latches, and a sharing,
access or other inconclusive error is local `evidence-unavailable`.
Neither is success, and neither is retried.
T95 covers isolated/no-concurrent-prune report/exit/Git-count parity;
T122/T123 require real between-phase and cleanup positives.

**Guarantee and limit.** `CreateShadowEnv` has a separate command builder
(`internal/gitutil/shadow.go:66-108`); later shadow commands use
`evidenceCmd` with shadow cwd (`verify_gitgate.go:196-223`). This is
refusal-only admission, not a #30 repair or repository rebinding. It
does not promise no side effects from released paths before D46 or from
worktree allocation before that context can be queried. No helper is
scrubbed and no worktree-reading command receives the Unicode flag.
Valid object stores/linked-worktree metadata remain trusted; config must
be stable between probes. Unlike rev-3, the late config check is not
root-only. It still cannot exclude an unobserved transient rewrite or
metadata/config replacement after the last probe (D54).

D54 re-probes when any direct or inherited explanation will be consumed.
It detects persistent changes visible at that probe, not every possible
concurrent rewrite.

**Other preconditions.** If `ctx.commitsErr` or `ctx.factsErr` is set,
refuse `query-failed`. Rev-1's `shallow-repository` token is removed.

**Inputs.**
- **E** is M's set of exact attestations, computed as D42 computes it:
  `mev.wellFormed` filtered by `expectedAttestationTrailers(entry).exact`
  (`verify_anchored.go:872-878`). Every member of E is a single-parent
  commit (`verify_landed.go:855`).
- **The commit index** maps SHA to record over `ctx.commits`, built once
  per run. `ctx.commits` is the run's single enumeration of every commit
  reachable from the captured `HEAD`.

**The walk.** Start with c = A and an empty list W, and repeat:
1. If c ∈ E, then L = c. Stop.
2. If c is not in the index, refuse `not-first-parent`.
3. If c is in `ctx.facts.ShallowBoundary` (`trailers.go:150-157`), refuse
   `shallow-boundary`.
4. If c has no parent, refuse `shallow-boundary` when `ctx.facts.Shallow`
   is true, and `not-first-parent` otherwise (c is a root).
5. If c has two or more parents, refuse `merge-in-range`.
6. Let p be c's first parent, read from the index. Append (c, p) to W. If
   |W| > **1024**, refuse `walk-bound`.
7. Set c to p and repeat.

The range R is W reversed: oldest first, ending at A inclusive, with L
excluded. Each entry carries its parent P from the index. D49 and D50 use
that P and never ask Git for a parent again.

**L is the newest exact attestation of M on A's first-parent chain.**
- An older attestation lies beyond L and is never examined. Such an
  attestation exists when M landed again with identical bytes
  (`duplicate-equivalent`).
- Walking past L would meet L as a commit that attests M itself
  (`self-landing`, D50). The newest attestation is therefore the only
  choice that can succeed, and it agrees with D40's preference for the
  newest qualifying attestation.
- An attestation that answered D42's yes only through a merge's second
  parent is not on the chain. The walk meets the merge first and refuses.
- If L = A, R is empty, and D51's start check refuses
  (`start-not-clean`), because the ladder has already blocked at A.

**Shallow clones (operator, 2026-11-29).** A3 attempts the proof in a
shallow repository when every commit it needs is present.
- L is never a boundary. E holds only single-parent commits, and a
  zero-parent attestation in a shallow clone classifies as the terminal
  `shallow-history` (`verify_landed.go:835-842`), so such a member never
  reaches D46. L's tree is all the start check needs.
- Steps 3 and 4 refuse any walked commit whose parents are hidden. Step 4
  also catches a boundary missing from `ShallowBoundary`:
  `ReadRepoFacts` (`trailers.go:163`) reads that set from
  `<git-dir>/shallow`, while `GIT_SHALLOW_FILE` can point elsewhere
  (A5-E11). Either way, `ctx.commits` reports such a commit with no
  parents.
- In a consistent repository, a hidden parent on A's first-parent chain
  above L makes L unreachable along that chain, so D42 can say yes only
  through a merge, which step 5 meets first. `shallow-boundary` is
  therefore defensive. A5-T31 tests it on a synthetic index, and shows
  with an integration fixture that A3 is not entered.
- A missing object later on is `object-missing` (D49–D51).
- D42's shallow "no" stays R14b-undetermined
  (`verify_anchored.go:849-852`, `verify_anchored.go:879`), and A3 is not
  entered.
- Grafts are not shallow state: `--is-shallow-repository` stays false
  under grafts (A5-E11). The rewrite gate covers them.
- The report discloses the shallow repository. `repository.shallow`
  already appears in every report (`verify_landed.go:156-163`,
  `verify_landed.go:1675-1684`), and R28 gains a suffix (D52).
- "Exactly once" for X means one matching single-parent attestation in
  the **local enumeration reachable from captured HEAD**, not all
  branches or unavailable history (`verify_landed.go:777-899`). A deeper
  clone may reveal another matching landing and refuse X. The proof is
  range-local; shallow acceptance is not a global uniqueness claim.

There is no wall-clock or byte budget. The counts are deterministic, and
the walk runs in memory.

### D48. The footprint

**Dependency path boundary (operator confirmation 11; U16-4/U16-7).**
Test each decoded path **without cleaning it**, in this order:

1. Any byte above `0x7f` → `non-ascii-path`, regardless of UTF-8 validity.
2. Otherwise → `non-canonical-path` if the path contains NUL, starts
   with `:`, `/` or `./`, ends in `/`, or has an empty, `.` or `..`
   slash-delimited segment. The empty string has one empty segment.
   Only a colon in **first-byte** position is special here; any other
   colon refuses `path-alias-hazard` under the alias step below.

Both predicates cover the **same paths at the same gates**. Do not ban
glob bytes `*`, `?`, `[` or `]` as such. Since rev-6, `\` refuses
under the alias step's platform-spelling rule; U16-11 narrows U16-7
by `\` only. This is not a repository-wide
ban or a relaxation of any existing parser; unrelated tree names are
not scanned. Shared D18 and V10 stay unchanged. The set checked is:

1. **Report envelope.** T and its effective hard-parent closure, with
   the same supersession filtering as `runAnchoredClosure`
   (`verify_anchored.go:419-453`). When overlap assessment is enabled
   for this report, also include every potential E2 candidate of T and
   that candidate's effective hard-parent closure.
   Derive candidates by the existing hard-descendant graph and bytewise
   patch-path intersection (`verify_overlap.go:125-174`,
   `verify_overlap.go:278-320`), *before* evidence/anchor decisions; do
   not omit a candidate because a lossy E1 result might later exclude it.
   Include unreadable/unparseable candidates conservatively, as E2 does.
   Nested E6 does not assess again, so this needs no recursive descendant
   verification. Cache path admission by `(T, overlap-enabled)` so a
   nested result cannot waive the larger standalone envelope.
2. **Every envelope feature's paths.** Union both strict parser views
   (`FilesInPatchStrict`, the D18 input, and `PathsAffectedByPatchStrict`,
   including old/new rename/copy paths), plus **every parsed recipe
   operation's `Path`**, not just paths shared with M or operations that
   eventually execute. This deliberate over-refusal covers all target
   and member V10 operands, recipe replay and anchor-selection identity
   inputs. Missing/unparseable inputs do not yield a successful
   preflight: retain the ordinary earlier error if it preempts D46;
   otherwise refuse `query-failed` naming only the slug/artifact/parser.
   Plainly absent optional patch/recipe artifacts add no paths and retain
   their existing presence semantics.
3. **M's F and X's entire patch.** Recheck M's decoded footprint at D48;
   check every path in each discovered X's canonical patch before X's
   admission is used, including paths outside F. X's recipe is only a
   digest input; its op paths are not read/replayed/V10-checked by A3,
   unless X independently belongs to the report envelope. X's own
   parents/evidence from a nested verify are not consulted (D50).
4. **Raw touch paths.** After strict D49 output parsing, check every
   returned path in F and every `f + "/"` child path, before change
   classification or authorization. These are already raw NUL-delimited
   bytes, not C-quoted argv. An inadmissible child still refuses, not
   an ignored extra record.

**Domain and order.** Patch checks run on the parsers' repo-relative
byte strings **after Git C-unquoting/prefix stripping**
(`internal/gitutil/patch_paths_strict.go:64-120`), before Unicode/rune
conversion or path normalization. `"\377"` is byte ff, not four ASCII
characters; NFC and NFD both refuse. Recipe paths are their decoded
JSON strings, checked bytewise before `filepath.Join`, without interpreting
them as Git quotes. Patch paths cannot contain NUL (the strict parser
rejects it); JSON `\u0000` produces a real NUL in a recipe operand and
is explicitly tested here, not left to an exec failure.
Filesystem locations of the checkout, staged artifacts and temporary
indexes are not repository entry names and are not this predicate's
domain.

Build and cache the report-envelope check from the immutable inventory
before `classifyEvidence(T)` (`verify.go:292`), including before any
cached classification/anchor answer is accepted for an A3 decision.
Ordinary verify may still run its legacy readers, but a failed preflight
is a veto on any A3-assisted use of their answers. At D46 check it before
consulting `closureMemo`, before accepting M's duplicate-equivalent
state into the proof and before M's post-proof V10/skip
(`verify_anchored.go:749-755`). Terminal M stays terminal. X and raw
touch paths are checked as soon as discovered, before their decisions.
Successful nested passes carry their path admission; the consuming
parent must pass its own envelope check before using their A3 evidence
for E6/promotion. This also covers a parent with no own D46 skip (D55).

**Why complete.** Three lossy channels separate a dependency spelling
from what A3 relies on: D18's non-literal pathspecs, V10's
non-normalizing `<tree>:<path>` walk, and filesystem execution, which
can resolve a Git-absent spelling to an existing entry (R5-1). The two
lexical predicates close the first two; the alias admission step below
closes the third. D18 uses canonical patch paths both in evidence
classification and in anchor resolution (`verify_landed.go:1072-1093`,
`verify_landed.go:1321-1339`); V10 uses recipe op paths, including empty
preimage/new-file lookups (`verify_anchored.go:1058-1079`,
`verify_anchored.go:1090-1110`). Those inputs for T, closure members and
potential E6 candidates are in the envelope, regardless of earlier memo
contents. X contributes its whole patch only; raw touch paths close the
remaining tree-query surface. An inadmissible path **outside M's F**
can thus veto A3 (e.g. T's own recipe or a disjoint path of X). Unrelated
vendored paths, diagnostic-only reads and X's unused recipe do not.

- **D18 uses non-literal pathspecs.** ASCII avoids Unicode precomposition,
  but `:cfg` and `:(literal)f` can select *other* names, dropping the
  literal change from both identities. Refuse the leading `:`, not just
  long-form magic. For remaining canonical operands, Git's tree walk
  tests the literal name before glob matching; a glob or ICASE can add
  entries, not omit the literal entry. With `--no-renames`, D18 retains
  the file headers and normalizes each file's change separately
  (`trailers.go:790-822`): projecting equal widened change streams back
  to the named paths must give equal literal changes. Widening can make
  equivalent landings **unequal** (refusal), never make distinct literal
  changes equal. This is equality in D18's existing normalized sense,
  not byte-for-byte equality of whole commits. A5-E19 exercises both
  directions for four glob spellings.
- **V10 uses a literal, non-normalizing `<tree>:<path>` walk, not a
  pathspec.** `src/./new.go` and `src//new.go` can read as absent where
  the cleaned execution target exists; leading `./` is cwd-relative.
  Recipe decoders do not reject those spellings (`implement.go:111-135`,
  `recipe.go:162-172`, `verify_landed.go:326-335`); execution joins the
  path (`recipe.go:247-250`), and `internal/safety/safety.go:12-27`
  tests containment, not the original spelling (executed, A5-E18).
  Unlike those aliases, an admitted canonical Git path names the same
  sequence of **Git tree entries** without cleaning, cwd-relative syntax
  or Unicode rewriting; glob bytes are literal at this lookup. No new
  identity or blob lookup is authorized.
- **Git agreement is not execution identity (rev-6, R5-1).** Rev-5
  treated agreement among Git's exact-case readers as agreement with
  recipe execution. That is false on case-insensitive or normalizing
  filesystems: with `src/new.go` in the tree, `BlobAtTree` reports
  `src/New.go` and `SRC/new.go` absent
  (`internal/gitutil/trailers.go:835-849`), the empty-preimage check
  accepts them, and shadow replay's `os.WriteFile` after a lexical
  `EnsureSafeRepoPath` (`verify.go:1032-1059`) overwrites the existing
  file. The rev-5 review measured a released native false pass, and
  A5-E20 reproduced the shadow overwrite. Canonical spelling alone
  therefore does not admit a path; the alias step must also pass.

**Refusal and tie-break.** At D46 either path token keeps
`parent-landing-drift`, parent M, with no A3 explanation/warning. In each
D51 proof stage take the first bad `(slug, source-kind, raw path)` in
bytewise order, **then** apply the per-path predicate precedence above
(do not prioritize high bytes across different paths). The closed
source kinds, in sort order, are `footprint` (M's F), `patch` (union of
both parsers for an envelope feature), `recipe-op` (that feature's
decoded op path), `touch` (D49 raw path including a child, slug M), and
`x-patch` (D50, slug X). Deduplicate identical tuples. D49 touch records
and D50 landings retain commit order first, then bytewise path within
that commit. The path detail is:

- `non-ascii-path`: `A3 requires ASCII dependency paths: <slug> <source-kind> <quoted-path>`
- `non-canonical-path`: `A3 requires canonical repository-relative dependency paths: <slug> <source-kind> <quoted-path>`

For `touch`, append ` at <full commit SHA>`. Always enclose the path in
double quotes. Copy bytes `0x20`–`0x7e` verbatim except `"` → `\"` and
`\` → `\\`. Write **every** other byte (`0x00`–`0x1f`, `0x7f`–`0xff`)
as a backslash and exactly three octal digits (`\ooo`): no letter
escapes such as `\t` or `\n`, raw high/control bytes, or rune substitution. JSON
escapes the resulting ASCII text once more. Neither token is instability.

**Alias admission (U16-11; rev-6).** A path that passes both lexical
predicates must also pass this A3-only step, with R29 token
`path-alias-hazard`. It closes the execution channel above. It runs
after the lexical predicates and **before** any A3 skip, explanation,
closure-memo or proof-memo write, E6 promotion or disclosure. Shared
D18, V10, `BlobAtTree`, `replayRecipeOpsInShadow`/`replayOpInShadow`
and #30 stay unchanged, and so does released verify whenever A3 does not
trigger (confirmation 11). The step never repairs or re-answers a
lookup; it only refuses. **Rev-7:** the admission evidence model
(AE1–AE9, after the deviations below) is normative for phases, physical
evidence, records, gates, publication, consumers, diagnostics and cost;
the rev-6 paragraphs that follow are kept for their predicates and
point to it.

*Path sets.* The **lexical set** is every D48 tuple, of all five source
kinds. The **execution set** is the `footprint`, `patch` and `recipe-op`
tuples of T, of every effective closure member and, when overlap is
enabled, of each potential E2 candidate's publishing envelope. Recipe
operations of every type count: `write-file`, `replace-in-file`,
`append-file` and `ensure-directory`. These are the paths whose D18,
V10 or preimage answer, or shadow replay, A3 relies on. `touch` and
`x-patch` tuples are lexical-only. A3 compares them only in historical
walk trees and D49's temporary index, tree to tree, never through a
filesystem, and D50 compares X's tree bytes with the real commit.

*Relied-on trees.* These are the trees that are materialized into, or
stand in for, an execution context that A3 relies on:

| Role | Tree | Code | Paths checked |
|---|---|---|---|
| `shadow-base` | the checked-out shadow commit, H in landed mode | `ctx.createShadow(slug, shadowRoot)` (`verify_anchored.go:496`), a `git worktree add --detach` (`internal/gitutil/shadow.go:98`); members replay into it (`verify_anchored.go:797`) | the whole execution set |
| `member-anchor:<slug>` | each closure member's anchor tree in `memberBaselines` | the member preimage read `ctx.preimageAtTree(anchor.Anchor, …)` (`verify_anchored.go:1063`) | that member's execution-set tuples |
| `closure-baseline` | the snapshot after arbitration | `snapshotShadowTree` (`verify_anchored.go:526`, `verify.go:989`), the target V10 reference (`verify_anchored.go:548`), target replay (`verify_anchored.go:566`) and the V8 reset (`verify_anchored.go:597`) | the whole execution set |

A member's anchor tree answers only that member's V10/preimage
questions, so only its tuples are paired with it. The shadow base and
the closure baseline carry every replay, so they get the whole set.
**Excluded**, with reasons:

- historical walk trees, D49's temporary index and D50's commit trees:
  tree-to-tree comparisons with no filesystem;
- D18's commit-pair diffs: tree-to-tree. Their widening is covered by
  the superset argument above, and the same paths are still checked in
  the execution trees;
- diagnostic-only reads (`verify_diagnostics.go:130-143`): no verdict
  relies on them;
- forward-mode trees: A3 runs only in landed mode (D46);
- the live worktree: A3 neither reads nor writes it, and ordinary live
  checks are unchanged;
- the post-reset V8 state is **not** excluded (rev-7, R6-4): it is the
  `closure-baseline` tree, physically re-observed at W3 after a
  successful reset (AE1, AE5 G3). The rev-6 claim that the reset makes
  the disk equal the baseline was false: a nested repository survives
  the single-force `clean -fdx`.

*Folding.* `fold(x)` maps ASCII `A`–`Z` to `a`–`z`, leaves every other
byte unchanged, then removes trailing `.` and space (`0x20`) bytes. A
component is one slash-delimited segment; the lexical predicates
already guarantee none is empty, `.` or `..`.

*Lexical checks.* These are host-independent and run in every context.
(c) and (e) are the alias step's lexical stage.

- **(c) `platform-spelling`.** Refuse a component that:
  - contains `\` or `:`;
  - ends in `.` or a space;
  - contains `~` followed by an ASCII digit;
  - has a DOS device base name. The base name is the bytes before the
    first `.`, with trailing spaces removed, compared case-insensitively
    with `CON`, `PRN`, `AUX`, `NUL`, `COM0`–`COM9`, `LPT0`–`LPT9`,
    `CONIN$` or `CONOUT$`;
  - folds to `.git`.

  `*`, `?`, `[` and `]` stay admissible. Superscript digits cannot
  occur, because `non-ascii-path` has already refused high bytes.
- **(e) `dependency-collision`.** Over the deduplicated byte strings of
  the lexical set, refuse any two byte-distinct paths that have
  byte-equal components up to depth *k* and, at depth *k*, components
  that differ in bytes but fold equal. This catches files that an earlier
  replay creates in the shared shadow and that are therefore absent from
  every tree: one member against another, a member against the target,
  and two operations inside one recipe. Paths discovered later (X,
  touch) are checked against every known path when discovered, before
  their decisions, as D48 already requires.

*Tree checks.* These are host-independent. For every (relied-on tree,
paired execution-set tuple), walk the components from root to leaf.
For each component `c`, read the **non-recursive** listing of its parent
directory in that tree (the root listing for the first component):

- **(a) `case-fold-sibling`** and **(b) `unicode-sibling`** are defined
  over every visible form of an entry by AE2 (rev-7, R6-6), which
  replaces the rev-6 text kept here for history. Rev-6 (a) refused if an
  entry `e` differed from `c` in bytes but `fold(e) == fold(c)`, and also
  compared the ASCII-folded part of `e` before the first `\` or `:`.
  Rev-6 (b) built a skeleton of the whole entry: ASCII bytes are
  lowercased and kept literally, and each maximal run of non-ASCII bytes
  becomes a wildcard that matches any byte string, including the empty
  one. It refused if a prefix of the skeleton matches `fold(c)` exactly
  and the rest of the skeleton contains only wildcards, `.` and spaces.
  The two rules did not compose: `\u212Aey:notes` beside `key` was
  admitted. AE2 applies both rules to the full entry and to each
  separator or non-ASCII-run prefix. The skeleton still over-approximates
  simple, full and Turkic case folding, NFC/NFD/NFKC, HFS+ ignorables
  and NTFS upcase. `ﬁle.go` beside `file.go` and `ne\u200Cw.go` beside
  `new.go` refuse; `café.md` beside `readme.md` is admitted.
- **(d) `non-directory-component`.** Refuse if a non-final component is
  present and is not a tree (`040000`), if the final component is a
  symlink (`120000`) or gitlink (`160000`), or if the final entry's type
  does not fit the operation:

  | Tuple | A present final entry must be |
  |---|---|
  | `recipe-op` `write-file`, `replace-in-file`, `append-file` | a regular blob, `100644` or `100755` |
  | `recipe-op` `ensure-directory` | a tree, `040000` |
  | `footprint`, `patch` | a regular blob, `100644` or `100755` |

  When tuple deduplication combines recipe operations at one path, retain
  every distinct operation type and enforce every applicable type-fit
  requirement; do not select one operation to represent the others.
  An absent final entry fits every type.

If `c` has no byte-equal entry, the walk stops after (a) and (b) for
`c`. That component and every longer prefix are **tree-absent** in this
tree, and AE3 requires physical absence for them. A present component
or final entry requires physical presence of the fitting type (AE3).

*Listing reads.* Use one `git ls-tree -z <tree-oid>` per distinct tree
object ID, with no `-r` and no pathspec operand, so pathspec magic and
ICASE/GLOB environment modes cannot apply. Run it under D47's evidence
environment, including `GIT_NO_LAZY_FETCH=1`. `cat-file --batch` on the
tree object is an equivalent read under the same rules. Parse records
strictly as `<mode> SP <type> SP <oid> TAB <name> NUL`. Subtree IDs come
from the parent's listing, so only the ancestor listings of relied-on
paths are read. Cache listings by object ID for the run; tree objects
are immutable.

An unavailable listing **reuses existing tokens** instead of adding a
sub-reason: a missing tree object refuses `object-missing` ("run git
fetch --refetch"), and an exec or parse failure refuses `query-failed`
naming `ls-tree` and its exit code. Both describe whether evidence is
available, not an alias. Both already have the right remediation, and
neither latches.

*Execution witness.* This step rests on the real filesystem, never on
GOOS or `core.ignorecase`. **Rev-7 (R6-1, R6-4, R6-5):** the witness is
two-way and has three phases. AE3 defines the confined observation and
AE1/AE5 the phases: **W1** at `shadow-base` after `createShadow` and
before arbitration, **W2** at `closure-baseline` after a successful
snapshot and before the target V10, and **W3** at `closure-baseline`
after a successful reset and before V8. Every relied-on prefix is
checked, present ones for type and absent ones for absence. The rev-6
text below is superseded and kept for history.

Rev-6 text: for every execution-set path, take the path and each strict
prefix that the context's tree reports tree-absent. `os.Lstat` of its
joined location must fail with an error matching `errors.Is(err,
fs.ErrNotExist)`. An existing entry refuses `execution-present`. Any
other error refuses `execution-inconclusive`. Rev-6 claimed the V8 reset
needed no separate witness because `clean -fdx` removes untracked
entries. The rev-6 review disproved this: the shared reset returned nil
while an injected nested-checkout residue survived (single `-f` skips
nested repositories). It also showed that a one-way check passes a
sparse shadow that omits a tree-present preimage. Both are R6-1/R6-4,
resolved by AE3 and G3.

*Gates.*

- **G1**, at M's first D46 trigger and before the memo lookup or skip.
  Run the lexical stage over the lexical set known so far. Run the tree
  checks in `shadow-base` and in each `member-anchor` tree recorded so
  far, including M's. Then evaluate W1.
- **G2**, after `snapshotShadowTree` and before the target V10 answer is
  accepted. Run the tree checks in each `member-anchor` tree not yet
  checked and in `closure-baseline`. Then run W2.
- **G3** (rev-7), after a successful reset and before V8: W3 against
  G2's retained tree expectations, with no tree listing (AE5).

A refusal at G1 keeps D46's plain shape: `parent-landing-drift` for M,
with no explanation. Every later branch, including G2, G3, the
snapshot and reset errors and root loss, follows AE6's branch table; the
token follows AE8 (actual listing failures at G1/G2/consumer reads stay
`object-missing` or `query-failed`; G3 does not read listings, R6-7).
A G2 or G3 refusal is an ordinary fail-fast
discard (D53, R4-2): pending explanations are dropped, and the report
keeps the plain `parent-landing-drift` shape for the first explained
member, with AE8's R29 token.

*Diagnostics.* Rev-7 closes ten sub-reasons (AE8): `platform-spelling`,
`dependency-collision`, `case-fold-sibling`, `unicode-sibling`,
`non-directory-component`, `execution-present`, `execution-missing`,
`execution-type`, `execution-inconclusive` and `evidence-unavailable`.
The physical ones use AE8's evidence-class detail. The alias-class detail
is:

`A3 requires alias-free dependency paths: <sub-reason>: <slug> <source-kind> <quoted-path> in <context-role>[ <tree-oid>]<conflict>`

- `<context-role>` is `lexical`, `shadow-base`,
  `member-anchor:<slug>` or `closure-baseline`.
- `<tree-oid>` is the full tree object ID; `lexical` has none.
- `<conflict>` depends on the sub-reason:
  - `case-fold-sibling` and `unicode-sibling` add `; conflicts with
    entry <quoted-name>`, naming the bytewise-smallest offending entry;
  - `dependency-collision` adds `; conflicts with <slug> <source-kind>
    <quoted-path>`, naming the bytewise-larger tuple;
  - `non-directory-component` adds `; component <quoted-prefix> has
    mode <mode>`, or `does not fit <op-type>`;
  - `execution-present` and `execution-inconclusive` used this detail in
    rev-6; rev-7 moves every physical sub-reason to AE8's
    evidence-class detail, which never prints OS error text or an
    absolute path.

Every path, entry and prefix is quoted with D48's C-style rules above
(R4-5).

*Precedence.*

1. **Within one path**, `non-ascii-path` comes before
   `non-canonical-path`, which comes before `path-alias-hazard`.
2. **Across paths**, the stages run in a fixed order, and the first
   failure wins:
   1. The lexical stage: tuples in D48's bytewise `(slug, source-kind,
      raw path)` order, applying the three per-path tests in the order
      above. Only then does (e) run, reporting the pair whose smaller
      tuple sorts first, then whose larger tuple does.
   2. Tree checks, by context: `shadow-base`, then `member-anchor:<slug>`
      by bytewise slug, then `closure-baseline`. Within a context,
      tuples go in D48 order and components from root to leaf. For each
      component, the checks run as AE2's (a) over all entries and
      forms, then (b), then (d). A listing failure reports at the first
      listing read in this order.
   3. The physical phases W1, W2, W3 (AE8), with tuples in D48 order and
      prefixes shortest first.

*Semantics.* A refusal is an **admission result**, not observed
instability. It sets no latch, produces no `context-invalidated` and no
R30, and does not depend on `--all` entry order. The outcome remains
today's `parent-landing-drift`, plus the R29 reason.

*Caches and consumers.*

- A cached closure or proof result that depends on alias admission
  records three inputs, and a lookup with any different input recomputes:
  - the policy version, `alias-v2` from rev-7 (an `alias-v1` or missing
    stamp is a cache miss, AE8);
  - the digest of the sorted lexical-set and execution-set tuples,
    including each recipe tuple's sorted distinct operation types;
  - the tree object ID of each role.
- Lexical and tree results are host-independent and may be reused.
- **Physical results are never reused across allocations or phases.**
  Every consumer that executes a context observes in its own allocation
  (AE3–AE5).
- **E6 consumption, both directions** (rev-7, R6-2): AE7 replaces the
  rev-6 inherited-only rule. Rev-6 required D's recorded W1 and W2 only
  for inherited-only E6 and let an A3 parent consume an ordinary child's
  pass, or an ordinary parent consume an A3 child's pass, without the
  other execution's evidence. AE4 records every execution's phases, and
  AE7 requires the records of **both** actual executions, fresh or
  cached.

*Cost.* AE9 (rev-7, R6-8) is normative; it separates Git reads from
listing bytes, comparisons, sorting, memory and dormant physical
capture. The rev-6 summary follows. The read count is linear in relied-on
path components multiplied by relied-on trees, deduplicated by tree
object ID.

- There is at most one listing read per distinct ancestor tree object.
  The number of root-tree roles per execution context is at most 2 plus
  the effective closure size; ancestor subtree objects are additional,
  deduplicated by OID.
- There is one component check per (tree, tuple, component).
- There is one `Lstat` per tree-absent prefix per witness point.
- (e) is a sort over the lexical set.

Against confirmation 1's bounds, the walk bound (1,024 commits) adds
**no** execution-tree reads. M's at most 512 footprint paths belong to
the execution set; each of at most 32 explaining landings adds at most
512 X paths to the lexical set, with no execution-tree reads unless X
also belongs to the report envelope. If that envelope has K distinct
path prefixes and C effective closure members, the listing-read count
is at most `(C + 2) * (K + 1)` before OID deduplication, and each
physical phase uses at most K `Root.Lstat` calls (rev-7: every
prefix, present or absent). Inventory feature count and
path depth remain input sizes, not new operator bounds. Listings include
sibling names required by (a)/(b), but never descend into unrelated
sibling directories; their width, not K, sets the bytes read (AE9).

The inventory-only preflight before `classifyEvidence` keeps only the
lexical stage. Tree checks and the witness form the separate, bounded
step at G1, G2 and G3.

*Support boundary (Q2).* Every context is admitted under the same
host-independent rules, and none is presumed case-sensitive. Windows is
supported through these rules, not by a GOOS refusal. Equivalences
beyond this model are outside the guarantee. Physical observation still
catches a tree-absent path that is present on disk and a tree-present
path that is missing or of the wrong type. Over-refusals only
withhold A3's explanation (Consequences).

**Deviations from U16-11.** Each is recorded with evidence; none
relaxes a check.

1. **Eager W1 capture (feasibility; rev-7 confines it, U16-14).**
   Arbitration replays earlier
   evidence-`none` members (`verify_anchored.go:797`) before it reaches
   M's blocked row, and D46 is known only at that row. W1 must see the
   disk before the first replay. Rev-7 replaces rev-6's capture domain
   and read method with AE3 and AE4: capture runs only in A3-capable
   contexts, only over the lexically admitted execution set, through a
   separately opened, identity-checked `os.Root` per phase (rev-8),
   root to leaf, never through a link or reparse
   point, recording every prefix (present and absent) with a type class,
   and never refilled after replay. Rev-6's unconfined `os.Lstat` of
   joined paths (which could read `..` or through a symlinked ancestor)
   and its "discarded unless A3 triggers" rule are withdrawn: records
   are kept for E6 consumers (AE4, AE7). G1 interprets the W1 record
   against the `shadow-base` listings.
   - The capture is read-only and adds no Git process.
   - In isolated runs without concurrent pruning, it must not change
     ordinary report bytes, exit codes or Git counts (A5-T95). Read-only
     and Git-free do not imply concurrent filesystem parity: D47
     discloses the bounded Windows same-owner-prune obstruction during
     a phase. No handle is retained between phases (U16-19).
   - **Executed evidence: A5-E21**, `rev6-w1-capture-probe.log`. In the
     reviewer's throwaway fixture copy, real `createShadow` and
     `arbitrateClosure` replayed an evidence-`none` member before the
     later landed member blocked. The test-side capture recorded
     `"generated"` and `"generated/fresh.go"` absent before replay
     (zero tree-listing reads); G1's transcribed interpretation admitted
     those saved observations. A late-capture mutation instead refused
     `execution-present` after that legitimate creation. Captured
     permission error and real case-alias presence both refused when
     consumed. Capture disabled/enabled/error produced deeply equal
     ordinary arbitration results and identical replayed bytes.
     This executes the ordering and capture semantics with unchanged
     product helpers, **not native A3**. Full report, exit-code and Git
     process-count parity is still the future A5-T95 assertion.
2. **Skeleton suffix (tightening).** U16-11's "remove trailing `.` and
   space" step, applied to the skeleton before matching, would miss an
   interleaving such as `new.go.\u200B`. (b)
   therefore accepts any suffix made only of wildcards, `.` and spaces
   after `fold(c)` is matched. A5-E20 shows the tightened refusal.
   The executed original-versus-tightened comparison in
   `rev6-probe-recheck.log` confirms original=false/tightened=true for
   this spelling; the reverse-order control `new.go\u200B.` already
   matches the original rule and stays refused. `café.md` beside
   `readme.md` stays admitted under both rules. Rev-7 keeps this
   tightening (U16-17) and applies it to every visible form (AE2).
   Under AE2's order, `new.go.\u200B` and `new.go\u200B.` now report
   (a) through their non-ASCII-run prefix forms. A5-E22 also shows that
   Deviation 3's prefix forms imply this tightening: with them, the
   U16-11 strip alone still refuses `ne\u200Cw.go.\u200B` beside
   `new.go`, and only removing both flips it to admitted. The tightening
   is kept as specified (it only refuses more); its mutation control is
   the combined one in A5-T84.
3. **Prefix split at a non-ASCII run (rev-7 tightening).** U16-17 names
   the full entry and the separator prefix. A non-ASCII run can itself
   normalize to a separator on some volumes (for example U+FF1A
   FULLWIDTH COLON, or a best-fit ANSI mapping to `\`), so a raw-byte
   split on `\` and `:` alone would admit `key\uFF1Anotes` beside `key`.
   AE2 therefore also takes the prefix ending before the first byte of a
   non-ASCII run. It only refuses more: `readme` beside `readme–old.md`
   is a disclosed over-refusal. Executed evidence: A5-E22
   (`rev7-composed-probe.log`), a test-side transcription, not product
   A3: without the non-ASCII-run prefix, `key\uFF1Anotes` beside `key`
   is admitted; with it, refused (a).

U16-11's sub-reason names are kept. The listing-unavailable choice
reuses `object-missing` and `query-failed` (above) and adds no
sub-reason. Rev-7 adds three physical sub-reasons under the same token
(AE8).

**Admission evidence model (rev-7, corrected by rev-8 U16-19–U16-21;
normative).** AE1–AE9
below are the single normative statement of what A3 may rely on, when,
and with what result. Where earlier rev-6 prose in this decision or in
D52–D55 is shorter or conflicts, AE1–AE9 win; those paragraphs now point
here. Nothing in AE1–AE9 changes shared D18, V10, `BlobAtTree`,
`replayRecipeOpsInShadow`/`replayOpInShadow`, `snapshotShadowTree`,
`resetShadowToTree` (including its single-force `clean -fdx`), sparse
mode, the caller's index, #30, or any ordinary verdict.

*AE1. Terms.*
- An **execution** is one run of `runVerifyWithContext` for one slug:
  a standalone report, one `--all` entry, or one nested E6 run
  (`runNestedVerify`, `verify_overlap.go:623-639`).
- An **allocation** is one `ctx.createShadow` result inside an execution
  (`verify_anchored.go:496`), named by D47's context label
  `shadow:<slug>:<ordinal>`. Its **root** is the returned directory.
- A **phase** is one of three physical observation points of an
  allocation: **W1** after D47's immediate ownership acquisition and
  initial admission, still before `arbitrateClosure` and any replay;
  **W2** immediately after `snapshotShadowTree`
  returns a tree and before the target's `evaluateV10`
  (`verify_anchored.go:526`, `verify_anchored.go:548`); **W3** immediately after
  `resetShadowToTree` returns nil and before `shadowApplyCheck`
  (`verify_anchored.go:597`). No other phase exists, and a phase is
  never sampled later to fill a gap.
- The **phase tree** is the tree the phase's disk must match: W1 the
  shadow commit's tree; W2 and W3 the closure-baseline tree.
- An **A3-capable context** is a run context whose D47 pre-capture
  admission ran (any floor-eligible run; forward allocations are
  captured but never consumed by D46). Records exist only there.
- An **A3-dependent claim** is any published A3 explanation (own,
  D52), any disclosure of a nested explanation (D55), any A1 promotion
  in a report that publishes either, and any reuse of a cached A3
  result. Everything else is ordinary and unchanged.
- **Tree-only proxies** stay tree-only: `member-anchor:<slug>` trees,
  the current-anchor ladder's temporary index
  (`verify_landed.go:1134-1153`), D49's temporary index, D50's commit
  trees and D18 diffs. No physical observation is made or implied for
  them.

*AE2. Composed sibling checks (replaces the (a)/(b) wording above;
R6-6).* For a relied-on component `c` (ASCII, lexically admitted) and
each entry `e` of its parent listing, the **visible forms** of `e` are:
the full entry `e`, and every proper prefix of `e` that ends immediately
before a `\` byte, a `:` byte, or the first byte of a non-ASCII run.
A form that is empty is ignored.
- (a) `case-fold-sibling` refuses if some ASCII-only form `v` has
  `fold(v) == fold(c)` and `e != c` in bytes.
- (b) `unicode-sibling` refuses if some form `v` containing a byte above
  `0x7f` has a skeleton (as above, with Deviation 2's suffix rule) that
  matches `fold(c)`.
- Each form is folded or skeletonized independently; the separator split
  is taken on raw entry bytes, **before** any fold or skeleton, and a
  non-ASCII run is treated as possibly normalizing to a separator.
- **Order.** For one component, evaluate (a) over **all** entries and
  forms first; if any match, report (a) naming the bytewise-smallest
  matching entry. Otherwise evaluate (b) over all entries and forms,
  naming the bytewise-smallest. Otherwise evaluate (d). The listing's
  order never decides.
- Examples: `\u212Aey:notes` and `\u212Aey\child` beside `key` refuse
  (b) through a separator-prefix form; `Key:notes` refuses (a) through a
  separator-prefix form; `KEY\u00A0x` and `key\uFF1Anotes` refuse (a)
  through a non-ASCII-run prefix form (Deviation 3); `keyring`,
  `key-notes.md` and `café.md` beside `key`/`readme.md` are admitted.
  Precedence controls beside `foo`: entries `FO\u200BO` (sorts first,
  matches only (b)) and `Foo` report (a) naming `Foo`; the reviewer's
  pair `FOO\u200B` and `Foo` reports (a) naming `FOO\u200B`, the
  bytewise-smallest (a) match (its prefix form `FOO`).

*AE3. Confined two-way physical observation (R6-1, R6-5).*
- **Domain.** Only tuples of the executing report's execution set that
  passed the whole lexical stage (non-ASCII, non-canonical, (c), (e)) are
  observed. If any tuple of that envelope fails the lexical stage, no
  W dependency observation is made for that execution (`lexical-veto`);
  D47 still acquires the allocation's ownership tuple; every
  A3 claim that depends on it is already vetoed. No inadmissible path is
  ever joined to a filesystem location.
- **Root identity (rev-10, R9-1/R9-2/R9-4 under U16-27, U16-28 and
  U16-30; supersedes rev-9's identity source, outcome rules and W1
  order).** Every root check is a private, error-returning **identity
  observation**. From one no-follow object it yields the root's type,
  its non-link/non-reparse status and a **distinguishing** identity
  tuple, or an explicit error. It never returns a lazily resolved path
  identity. Identities are compared as tuples, never with `os.SameFile`
  (which also returns false when loading an ID fails:
  `os/types_windows.go:353-362`) and never through a lazy `FileInfo`.
  **Equal is authorized only by a supported, distinguishing ID read from
  the same no-follow object** that supplied the type. Sources are
  stdlib-only (Go 1.26.5, no `x/sys`). Feasibility is reasoned from
  source; nothing was executed on Windows.
  - *Path observation, Unix (unchanged):* one `os.Lstat(rootPath)`.
    Mode, `Dev` and `Ino` come from the same `lstat(2)` result in
    `Sys().(*syscall.Stat_t)` (`os/stat_unix.go:41-50`). A different
    `Sys()` type is identity-unavailable.
  - *Path observation, Windows:* `os.Lstat` is insufficient, because a
    plain directory's `FileInfo` defers its volume and index to a later
    path reopen (`os/stat_windows.go:34-49`;
    `os/types_windows.go:287-336`). Open one short **metadata handle**
    with `syscall.CreateFile(path, FILE_READ_ATTRIBUTES,
    FILE_SHARE_READ|FILE_SHARE_WRITE|FILE_SHARE_DELETE, nil,
    OPEN_EXISTING, FILE_FLAG_BACKUP_SEMANTICS|
    FILE_FLAG_OPEN_REPARSE_POINT, 0)`. These are the no-follow flags
    stdlib uses at `os/stat_windows.go:74-75` and
    `os/types_windows.go:319-321`. `FILE_READ_ATTRIBUTES` is a private
    constant `0x80`, because package `syscall` exports none. The adapter
    requests it rather than stdlib's zero access, because the
    implementation must not rely on a zero-access handle answering the
    `FileIdInfo` class. This choice is reasoned, not executed. On that
    handle:
    1. Legacy `syscall.GetFileInformationByHandle` may classify type
       (`FILE_ATTRIBUTE_DIRECTORY`) and reparse status
       (`FILE_ATTRIBUTE_REPARSE_POINT`) only. Its
       `VolumeSerialNumber`/`FileIndexHigh`/`FileIndexLow` never enter a
       tuple and never authorize Equal. The 64-bit index is not unique
       on every file system (rev-9 review R9-1).
    2. The identity is one `GetFileInformationByHandleEx(h, FileIdInfo,
       &info, 24)` call. It is bound with `kernel32 :=
       syscall.NewLazyDLL("kernel32.dll")` (repository precedent
       `internal/candidatelock/lock_windows.go:38`) and
       `proc := kernel32.NewProc("GetFileInformationByHandleEx")`.
       - The adapter calls `proc.Find()` first and treats an error as
         identity-unavailable; no `Call` on failed `Find`. `Call` enters
         `mustFind`, safe after successful lookup because the procedure
         is then cached (`syscall/dll_windows.go:332`, `:356-361`, `:373-377`).
       - The class constant is `FileIdInfo = 0x12`. It is a private
         constant mirroring the non-importable
         `internal/syscall/windows/symlink_windows.go:33`.
       - The buffer is
         `type fileIDInfo struct { VolumeSerialNumber uint64; FileID [16]byte }`,
         24 bytes with no padding (FILE_ID_INFO: a 64-bit volume serial
         and a 128-bit file ID).
       - A zero `r1` is a call failure. So are an unsupported class, an
         all-zero `FileID`, and conservatively an all-0xFF `FileID`.
         Each is identity-unavailable.
       - The tuple is `(VolumeSerialNumber, FileID)`.
    3. `syscall.CloseHandle(h)` exactly once (deferred, also on panic),
       before the observation returns.

    Capability is never inferred from `GOOS`, OS version or volume
    type. Only a successful, nonzero `FileIdInfo` read on this object
    establishes it.
  - *Handle observation, after open:*
    - Unix: `Root.Stat(".")`, which stats relative to the root
      descriptor, using the same `Stat_t` fields.
    - Windows: `f, err := root.Open(".")`, which is root-relative
      (`os/root.go:102`; `os/root_windows.go:132-144`). Then
      `h := syscall.Handle(f.Fd())` while `f` stays reachable, followed by
      the same legacy classify and `FileIdInfo` calls on `h`, then
      `f.Close()` exactly once. A file-owned handle is **never** passed
      to `CloseHandle`. The repository precedent for this pattern is
      `internal/candidate/acceptance_identity_windows.go:12-26` (its `os.SameFile` use is not adopted). That
      `Fd` disassociates the handle from the I/O completion port
      (`os/file.go:715-722`) is harmless for a handle that is only
      queried and closed.
    - No auxiliary metadata handle or dot file outlives its observation.
  - *Identity lifetime.* Tuples are compared only across samples taken
    within one allocation (D47's allocation tuple, W1's equal retained
    handle tuple and later samples). They are never reused across allocations,
    runs or processes. A file system may reuse a file ID after deletion,
    so a root that is changed away and then back to a new directory with
    a reused ID between two samples can compare Equal. That is a
    disclosed residual, not a proof. No handle spans phases, and the
    samples are observations at instants, not a filesystem transaction.

  **Order (rev-10, U16-30; restores rev-8's W1 post-open pathname
  comparison).**
  - *W1:* (1) fresh path observation, a valid plain-directory tuple
    Equal to D47's separately acquired allocation tuple; (2) `os.OpenRoot`; (3) handle observation, equal
    to (1); (4) a fresh no-follow **pathname recheck** (a second path
    observation), equal to (3), **before any dependency read**; (5)
    dependency reads; (6) a phase-end path observation, equal to the
    retained tuple; (7) close.
  - *W2 and W3:* (1) path observation, equal to W1's retained tuple;
    (2) `os.OpenRoot`; (3) handle observation, equal to W1's retained
    tuple; (4) dependency reads; (5) phase-end path observation, equal
    to the retained tuple; (6) close.
  - W1 retains **only** the handle-observed tuple, after it has equalled
    its own pre-open tuple. It is never first resolved after `OpenRoot`.
    A root whose path observation is not an Equal plain directory is
    never opened, and a known replacement, link or reparse entry is
    never opened.
  - W observations: **at most ten; full success executes ten**
    (4 + 3 + 3). The converse is false: the last ID query or close can
    fail after all ten have been attempted. D47 costs are separate.
    Observations do not detect a change that is
    undone between two samples. No fourth phase and no Git call is
    added.

  **Root outcome table (rev-10, U16-28; the single normative rule).**
  This table classifies W observations, distinguishing a valid sample from
  a successful comparison. D47 uses the same no-follow primitives for
  separate ownership and Git-binding decisions. **Only affirmative W
  loss or change latches D54.**

  | Operation | Result | Outcome |
  |---|---|---|
  | First acquisition (D47, outside W) | valid plain-directory tuple, no prior ID | **Acquired**, not Equal; freeze or record failure by D47 |
  | W path or handle observed | supported plain non-link/non-reparse dir, valid tuple | compare the two valid tuples required at this step; **Continue** only if Equal |
  | `OpenRoot`, other required operation or close | succeeds, all preceding checks passed | **Continue** to the next ordered step; complete the phase only after its final check and close |
  | Path observation (pre-open, W1 recheck, phase end): Unix `Lstat`, Windows `CreateFile` | `errors.Is(err, fs.ErrNotExist)` | **Latch** (loss) |
  | Path observation | any other error (access, sharing violation, name too long, other inconclusive errors) | **Local** |
  | Classification (Unix mode bits; Windows legacy information call) | the query fails | **Local** |
  | Classification | classified non-directory, symlink, junction or other reparse point | **Latch** (change); never opened, never read through |
  | Identity read (Unix `Stat_t`; Windows `FileIdInfo`) | unsupported `Sys()`, `Find` or call failure, unsupported class, all-zero or all-0xFF ID | **Local** |
  | Identity comparison | two valid tuples differ (W1 path vs allocation, W1 handle vs path, recheck vs handle, or subsequent sample vs W1 handle) | **Latch** (change) |
  | `os.OpenRoot` after an Equal pre-open tuple | `errors.Is(err, fs.ErrNotExist)` | **Latch** (loss) |
  | `os.OpenRoot` after an Equal pre-open tuple | any other error, including Go's unexported `"not a directory"` (`os/root_unix.go:46`; `os/root_windows.go:109`), access and sharing errors | **Local** |
  | Handle observation (`Root.Stat(".")`; `Root.Open(".")` with information calls) | open, stat, classification-query or ID failure | **Local** |
  | Handle observation | classified wrong type or reparse point; valid tuple differs | **Latch** |
  | Dependency `Root.Lstat` | the traversal classes below | never a root outcome |
  | `Close` of a metadata handle, dot file or `os.Root` | error without an earlier cause | **Local**: phase incomplete; an unwind close never overwrites an earlier Latch or first cause (AE6) |
  | Independent D47 admission or revalidation | Git-view failure (not a local bracket-ID error) | D54, per D47 |

  - **Latch** is **Root loss** below: D54's latch with the existing
    cause `query-failed/context-cwd@shadow:<slug>:<ordinal>`; also set
    **this allocation's** loss flag for cleanup. It is
    never absence and never rebinding.
  - **Local** means that phase's dependent A3 claims refuse
    `evidence-unavailable` (AE8). There is no latch and no R30, and a
    later independent A3 attempt (a later trigger in the same run, or a
    later `--all` entry) is unaffected.
  - Either non-continue outcome stops the phase. The phase closes only
    what it has open. **Any dependency reads the phase already made are
    discarded**: nothing is published or consumed, and an earlier phase
    is never filled from a later one.
  - Nothing is retried.
  - Every dependency observation is
    `Root.Lstat(filepath.FromSlash(prefix))`; `os.Root` confines
    resolution. Unsupported classification of a dependency prefix on a
    stable root remains local `evidence-unavailable` and never
    authorizes a read through it.
- **Handle lifetime.** W1, W2 and W3 each own a separate, synchronous
  observation scope. Register close immediately after a successful open;
  close all its observation handles at phase end and on every error or
  panic, before returning to replay, snapshot, reset, a consumer or any
  allocation-owner prune. No goroutine or record may retain a handle.
  Immutable identity/observations survive close, not the `os.Root` or
  any other directory handle. A lone failed close leaves that phase incomplete
  (`evidence-unavailable`, no local latch); it neither supersedes an
  observed latch nor is silently treated as
  successful release or permission to publish. Do not retry or
  recreate; an ensuing cleanup failure is recorded in D47's private
  cleanup-owner outcome, never as success. Panic unwind closes before the
  nested record pointer restores and before owner cleanup. No later
  phase refills an earlier phase.
- **Traversal.** Observe prefixes root to leaf. Observe a prefix only if
  every strict prefix was observed, in the same phase, as an exact
  non-link/non-reparse directory, so no known symlink, junction, reparse
  point or irregular entry is traversed. Each observation
  has exactly one class: `dir`; `file` (`Mode().IsRegular()`);
  `other-type` (anything else, recording the Go type bits only);
  `absent` (`errors.Is(err, fs.ErrNotExist)`); `inconclusive` (any other
  error, including `ENOTDIR`, `ENAMETOOLONG` and `EACCES`).
- **Supported classification.** Go type bits are necessary but not a
  blanket proof that a native entry is non-reparse. The observer must
  positively establish the non-link/non-reparse property from supported
  native metadata before returning `dir` or `file`, including at the
  root. A known reparse entry is `other-type`; metadata that cannot
  establish the required distinction is an unsupported observation
  (`evidence-unavailable`), with no descent. Do not silently classify
  an unrecognized Windows reparse form as a plain directory.
- **Ancestor-derived absence.** If a prefix `q` is `absent` and every
  strict prefix of `q` is `dir` in the same phase with all required
  root checks and closes passing, each longer prefix of `q` is recorded `absent-by-ancestor(q)`
  without a read. Under any other ancestor class, longer prefixes are
  recorded `not-observed(q)`.
- **Two-way interpretation.** Against the phase tree (listings as
  above): a tree entry `040000` requires `dir`; a regular blob requires
  `file` (the executable bit is not compared); a tree-absent prefix
  requires `absent` or `absent-by-ancestor`. Symlink and gitlink tree
  entries never reach this step, because (d) refuses them. Mismatch
  classes: tree-absent but `dir`/`file`/`other-type` →
  `execution-present`; tree-present but absent → `execution-missing`;
  tree-present with the wrong class → `execution-type`; `inconclusive`
  → `execution-inconclusive`; a required prefix with no observation, a
  `not-observed` class, an observation from another allocation or phase,
  or an unsupported observation (for example a root outcome table
  **Local** result) → `evidence-unavailable`.
- **Root loss.** A root outcome table **Latch** (rev-10, U16-28) is
  **observed instability** of that D47 context. It covers an affirmative
  not-found, a classified wrong type or reparse point, and a mismatch
  between valid tuples. It sets D54's latch with the existing cause
  `query-failed/context-cwd@shadow:<slug>:<ordinal>`. It is never
  absence, and all `ENOENT` results inside a lost root are discarded.
  Every other root-check failure is the table's **Local** outcome:
  `evidence-unavailable` for that phase's dependent claims, with no
  latch and no R30. This includes access, sharing, unsupported-class,
  inconclusive and non-portable `OpenRoot` errors, handle-ID failures,
  and phase-end ID failures. Rev-7's "an actual root `Lstat` error takes
  the instability path" and rev-9's equivalent are withdrawn; the table
  replaces them. An available, identity-stable root with unsupported
  native classification of a dependency prefix is also local.
- **Guarantee.** For each relied-on path and strict prefix, in that
  allocation and phase, the name resolved component by component from
  the identified root without following links was absent, or was an
  entry of the physical type the phase tree requires. It does **not**
  prove that file bytes equal the blob (checkout filters, EOL conversion,
  external writers), that a present name's on-disk spelling is byte-equal
  to the tree entry, or anything about writers to the private allocation
  between observations. A sparse-checkout setting is never consulted:
  a materialized relied-on subtree admits, a missing one refuses.

*AE4. Execution records (R6-2, R6-5).* Each execution in an A3-capable
context owns one private **execution record**, never serialized:
- the execution label (`self` for the report being finalized,
  `child:<slug>` when consumed by E6), policy `alias-v2`, the sorted
  execution-set tuples with each recipe tuple's distinct operation types,
  and the lexical result;
- per allocation: context label, root identity, shadow commit,
  closure-baseline tree OID (after a successful snapshot), the member
  anchor tree OIDs actually used (`memberBaselines`), whether reset ran,
  the terminal branch (AE6), and a phase record for each phase that
  executed: the required prefix coverage, one observation per covered
  prefix, and **all** required root-check and close outcomes, not merely
  the two endpoints;
- validated tree expectations computed by a gate, if any (AE5). These
  immutable tree facts are separate from physical phase observations;
  dormant ordinary executions need not have computed them;
- D54's provenance (depended-on context IDs), as today.

Lifecycle:
- **Capture is unconditional and Git-free** in every allocation of an
  A3-capable context, whether or not D46 ever triggers: W1, then W2 if
  the snapshot succeeds, then W3 if the reset succeeds. Capture adds no
  Git process. “Unconditional” means independent of the trigger, not
  permission to open a known-lost allocation, refill an unavailable
  allocation tuple or read a dependency under lexical veto. Tree listings are read **lazily**, only when a gate or a
  dependent consumer interprets the record.
- `runNestedVerify` saves and clears the current-record pointer with the
  other pending fields and restores it on every return, including a
  panic. The nested record is deep-copied into the `overlapNestedVerify`
  memo entry in the pass branch (`verify_overlap.go:609-614`) and is
  immutable afterwards; failure branches attach none.
- A memo hit returns the record of the execution that actually produced
  the cached pass, which is valid evidence of that execution. A record
  is never reconstructed from a later disk read, another allocation with
  an equal tree OID, a slug, a stored Boolean or a policy stamp.
- In `--all`, each entry has its own record; only the nested memo is
  shared across entries.
- Finalize interprets the finalizing execution's own record, with no
  observation handle open. Context close drops immutable records and
  invokes D47's allocation cleanup; handles already closed in their
  individual phases. Nested and cached records retain W1's resolved
  handle-backed identity and phase outcomes, never handles.

*AE5. Gates.* Each gate interprets recorded data; none re-observes the
filesystem. This table is the exhaustive authority for tree-read sites;
AE8's error classes apply only where that operation actually runs.

| Gate | When and required evidence | May read an uncached tree listing? |
|---|---|---|
| G1 | first D46 trigger, before memo lookup or provisional skip: lexical stage; `shadow-base` and member-anchor trees recorded so far; W1 against the shadow commit's tree | yes, for those roles |
| G2 | successful snapshot, before target V10: remaining member-anchor trees, `closure-baseline`, then W2 | yes, for those roles |
| G3 | successful reset, before V8 `apply --check`: W3 against the **retained, validated closure-baseline expectations from G2** | **no**; neither `ls-tree` nor an equivalent tree reader |
| Consumer (E6, AE7) | `self` and the consumed execution record, over each actual role/tree/phase and required coverage | yes, lazily from the recorded OIDs; never a new physical observation |

G2 retains the immutable expected presence/type of every required
closure-baseline prefix, including tree-derived absence. Bind this
complete expectation map to the execution/allocation, policy, tree OID
and tuple/operation-type digest. G3 checks that binding and coverage
before interpreting W3. Missing, partial or mismatched expectations
refuse `path-alias-hazard` / `evidence-unavailable` at
`closure-baseline@W3` (first uncovered tuple/prefix in D48 order),
not `object-missing` or `query-failed`. G3 never reconstructs that map
by reading trees or another allocation; losing local evidence is not
observed D54 instability.

An ordinary contributor need not have run G1/G2/G3: its W1–W3 records
are captured at the actual phase boundaries under AE4. The **consumer**
may derive the tree expectations for the first time from those recorded
OIDs and interpret the saved phases. A failure of that lazy listing
belongs to the consumer gate, not to the past G3. Reuse an existing
validated OID listing without another read; do not manufacture a listing
error on a cache hit.

No-reset branches are separate: with no `post-apply.patch`, V8 is
skipped and needs no W3, even if target replay wrote after W2. With a
patch but no recipe or zero operations, target replay wrote nothing,
so W2 is V8's witness. In either case G3 is not applicable.
A refusal at any gate is an admission result, never instability, except
for AE3's root loss. Immutable proof content (the D51 walk, X list and
compare results keyed by (T, M, A)) may be cached; admission is never
cached as permission. Host-independent tree-check results may be reused
only with equal policy, tuple digest and tree OIDs.

*AE6. Publication and branches (R6-3, R6-4).* Arbitration may skip M
**provisionally** after G1. Pending explanations are published only if
every gate applicable to the executed phases passed. Local outcomes
B1–B10 follow the actual control flow; independently observed D54
instability (including B11) takes precedence, not an ordinary local
failure converted into instability:

| # | Branch | Own pending explanations | Report shape | Latch |
|---|---|---|---|---|
| B1 | G1 refusal | none created | D13 fail-fast at M + R29 (D53) | no |
| B2 | any later arbitration fail-fast, including M's own member V10 block (`verify_anchored.go:751-755`) | discarded | the actual failing member's ordinary failure, as rev-5 | no |
| B3 | snapshot error (`verify_anchored.go:526-537`) | discarded | the existing V7 "cannot snapshot closure-replayed baseline" failure, V8/V10 skipped; no R29, R28, field, disclosure or promotion | no |
| B4 | G2 refusal, including a late member-anchor tree | discarded | D13 fail-fast shape at the **first** provisionally skipped member + R29 | no |
| B5 | G2 passes and the target's V7 replay fails, which returns before V8 and any reset (`verify_anchored.go:566-578`; V10 may also have failed). A V10 failure alone continues to B6–B10 | published | the existing target failure plus the field and R28 | no |
| B6 | no reset branch after G2: no patch, or a patch with no recipe/zero ops **and V8 answered** | published | existing outcome: V8 skipped without a patch; otherwise W2 is V8's witness (AE5); an unanswered V8 goes to B9 instead | no |
| B7 | reset error | discarded | the existing V8 "cannot reset shadow" failure; no R29 | no |
| B8 | G3 refusal after a successful reset | discarded | D13 fail-fast shape at the first provisionally skipped member + R29; target results computed after arbitration are dropped | no |
| B9 | `terminalEvidencePhase` (`verify_anchored.go:622`) | discarded | existing | no |
| B10 | G3 passed and V8 answered (pass or fail) | published | existing outcome plus the field and R28 | no |
| B11 | root loss in any phase | discarded | D13 fail-fast shape at the first provisionally skipped member + R29 `context-invalidated` | **yes** (D54) |

B3, B7 and B9 preserve the ordinary failure exactly and never set the
latch (U16-16). For B4, B8 and B11, freeze exactly the `fail()` value
released arbitration would return at the **first** provisionally skipped
member: deep-copy `pendingAdvisories` at that skip, before M's own
appends (`verify_anchored.go:756`) or later members' appends; include
**no member baselines**, even those accumulated earlier. Preserve that
member's R14 remediation and skipped V8/V10, adding only R29. Do not
build this failure from drained later state or any target results.
If instability is observed before any provisional skip, the existing
D46 refusal path applies; no snapshot is invented. A
refusal never produces R30 unless D54 independently observed
instability. No branch strengthens cleanup or changes a Git command.

*AE7. Consumers (R6-2).* For each consumption, every listed record must
pass the consumer gate; otherwise only the dependent claim is refused:

| Consumer | Records required | On failure |
|---|---|---|
| Own publication (D52) | `self`: every executed phase of every allocation | AE6 shape |
| E6 in a report that publishes an own explanation (parent A3, ordinary or A3 child) | `self` (complete before overlap assessment) and `child:<D>` for every allocation and executed phase of D's actual execution, over D's envelope | candidate fails E6 with the consumer-veto detail (AE8); the parent's own explanation stands; D's standalone report and memo are unchanged |
| Inherited-only E6 (parent without own explanation, A3 child) | `self` over the parent's **whole** report envelope (including every potential candidate's and sibling's paths) for every executed phase, and `child:<D>` | same consumer veto; no disclosure or promotion |
| Cached nested result (memo hit, either `--all` order) | the record attached to that memo entry, plus the current `self` | same veto; a missing record is `evidence-unavailable` |
| Cached closure/proof memo | proof content only; permission is re-derived by the current gates | — |

Neither an ordinary child nor an ordinary parent changes its standalone
verdict. An ordinary child is consumed into an A3-dependent claim only
after its record passes; an A3 child is never consumed without the
parent's own record passing. A sticky latch still makes A3-dependent
consumption unavailable (`context-invalidated`).

*AE8. Outcomes and diagnostics (R6-7).* One table; "own" means the
report's own A3, "E6" a consumer veto in the parent's candidate entry.

| Detection | Site | Token | Detail | Cache action | Latch/R30 |
|---|---|---|---|---|---|
| high byte / non-canonical spelling | preflight, G1, E6 | `non-ascii-path` / `non-canonical-path` | D48 lexical detail | none | no |
| (c), (e) | G1, E6 | `path-alias-hazard` | alias class, `lexical` role | none | no |
| (a), (b), (d) | G1/G2/E6 per role | `path-alias-hazard` | alias class, role and tree OID | tree result reusable on equal inputs | no |
| listing object missing | actual uncached listing read at G1/G2/consumer; never G3 | `object-missing` | tree OID and role (`ls-tree`) | no successful result cached | no |
| listing exec/parse failure | actual uncached listing read at G1/G2/consumer; never G3 | `query-failed` | `ls-tree` and exit code or parse | no successful result cached | no |
| execution-present/-missing/-type/-inconclusive | G1/G2/G3/E6 | `path-alias-hazard` | evidence class, role@phase | never reused | no |
| missing/partial/foreign/unsupported observation, or missing/mismatched retained G2 expectations at G3 | any applicable gate (AE5) | `path-alias-hazard` | `evidence-unavailable`, role@phase | no permission reused; no late physical sampling or G3 tree read | no |
| root loss: AE3 root outcome table **Latch** (affirmative not-found, classified wrong type or reparse, valid-tuple mismatch) | any root-identity operation (AE3 table) | `context-invalidated` (later uses) | D54 first cause `query-failed/context-cwd@<label>` | record invalid | **yes**; R30 only if D54 withdraws published evidence |
| root check AE3 table **Local** (access/sharing/inconclusive path error, unsupported or failed classification or ID read, non-portable `OpenRoot` error, handle-ID failure, phase-end ID failure, lone close error) | that W phase | `path-alias-hazard` | `evidence-unavailable`, fixed root-local detail below; discard the phase's reads | none; a later independent A3 attempt is unaffected | no |
| snapshot / reset / terminal apply error | B3/B7/B9 | none | existing remediation | pending dropped | no |
| child's own report failed (incl. its own A3 refusal) | E6 | none in parent | today's `nestedFailureSuffix` only | memo as today | no |
| child passed, record fails consumer gate | E6 | the record's token | consumer-veto detail | memo unchanged | no |
| policy differs or stamp missing | memo lookup | none | — | **cache miss**: recompute tree checks from recorded OIDs; physical gaps → `evidence-unavailable` | no |

- The alias class detail is rev-6's: `A3 requires alias-free dependency
  paths: <sub-reason>: …`. The evidence class detail is `A3 requires
  physical evidence for dependency paths: <sub-reason>: <slug>
  <source-kind> <quoted-path> in <role>@<W1|W2|W3>; prefix
  <quoted-prefix>[; tree <type>][; found <class>]`. No OS error text,
  absolute path or root path is printed.
- **Root-local detail (U16-38).** For a W root failure, the entire inner
  detail is `A3 requires physical evidence for dependency paths: evidence-unavailable: root identity in <role>@<phase>`.
  The only substitutions are `shadow-base@W1`, `closure-baseline@W2`,
  `closure-baseline@W3`, matching AE1's phase trees. No tuple, slug,
  source-kind, prefix, tree OID, actual pathname, OS error or trailing
  punctuation. `root identity` is fixed text, not a role or sub-reason.
  At E6 insert the execution label and one ASCII space immediately before
  `A3 requires` in the existing consumer wrapper below; `self` is checked
  before `child:<slug>`. Inside a phase, a root-local result invalidates all
  prefix reads, so there is no “first failing prefix” to print.
- The consumer-veto detail is `its own same-run verify passed, but
  historical closure (ADR-013 Amendment 5) cannot rely on it — <token>:
  <detail>`, where the inner detail is prefixed with `self` or
  `child:<slug>`.
- Closed sub-reasons, in check order: `platform-spelling`,
  `dependency-collision`, `case-fold-sibling`, `unicode-sibling`,
  `non-directory-component`, `execution-present`, `execution-missing`,
  `execution-type`, `execution-inconclusive`, `evidence-unavailable`.
  The token count stays **25**: the three new sub-reasons describe
  physical admission of a dependency path, which `path-alias-hazard`
  already names, and are distinguished by the evidence-class sentence,
  not by calling them aliases.
- **Order.** Per path, `non-ascii-path` > `non-canonical-path` >
  `path-alias-hazard`. Across paths: gate order G1, G2, G3, consumer;
  within a gate: lexical; tree checks by role (`shadow-base`,
  `member-anchor:<slug>` by slug, `closure-baseline`), tuples in D48
  order, components root to leaf, (a) then (b) then (d) per AE2; then
  physical phases W1, W2, W3, tuples in D48 order, prefixes shortest
  first. A consumer checks `self` before `child:<slug>`. Listing failures
  report at the first read in this order.
- **Several operation types** at one path: (d)'s type fit and
  `execution-type` report the first failing type in bytewise order
  (`append-file`, `ensure-directory`, `replace-in-file`, `write-file`).
  A `footprint` or `patch` tuple has no op type; its detail says
  `does not fit <source-kind>`.

*AE9. Cost (R6-8).* Per allocation, with K the distinct prefixes of the
lexically admitted execution set and C the effective closure size:
- **Lexical stage:** the D48 envelope and lexical predicates run Git-free
  once per `(T, overlap-enabled)` in every A3-capable execution, including
  dormant and forward runs.
- **Git reads:** zero during capture and at G3. At G1/G2/consumer reads,
  at most one `ls-tree`
  per distinct ancestor tree object, at most `(C + 2) * (K + 1)` before
  OID deduplication. A run with no D46 trigger and no dependent consumer
  reads none.
- **Listing bytes and comparisons:** proportional to the width of each
  read ancestor directory, not to K (4-record versus 256-record
  listings measured 284 versus 18,176 bytes in the rev-6 review).
  Each component compares against every entry, and each entry has at most
  `1 + (number of separator or non-ASCII boundaries)` forms. A dynamic
  programming skeleton matcher costs `O(|v| * |c|)` per visible form
  `v` and dependency component `c`, in addition to form construction
  and ASCII comparisons; neither component length nor directory width
  is bounded by the OID-read count.
- **Sorting:** `O(N log N)` tuple comparisons for N lexical tuples
  ((e) and order), plus the bytes examined by those comparisons.
- **Physical:** at most K `Root.Lstat` calls per executed phase, so at
  most 3K per allocation; these run on **every** allocation of an
  A3-capable context, including dormant and forward runs. Additionally,
  at most **three root opens and closes per allocation** (one per
  executed phase), each with the identity observations counted below.
  These fixed per-phase costs are separate from the 3K prefix reads.
  Rev-10 (R9-4/U16-30, R9-1/U16-27): **at most ten** logical identity
  observations in W capture per allocation: at most four at W1 (pre-open path,
  post-open handle, pre-read pathname recheck, phase-end path) and at
  most three at each of W2 and W3 (pre-open path, post-open handle,
  phase-end path). Counts are "at most" for each phase reached and
  full success executes 10 (4 + 3 + 3); an error in the last operation
  need not reduce the count.
  - On Unix this is at most seven `lstat` and three `fstatat`
    (`Root.Stat(".")`), plus at most three `os.OpenRoot` opens.
  - On Windows each path observation is one short metadata-handle
    `CreateFile`, one legacy `GetFileInformationByHandle` (classification
    only), one `GetFileInformationByHandleEx(FileIdInfo)` and one
    `CloseHandle`. Each handle observation is one `Root.Open(".")`, the
    same two information calls on its handle, and one `File.Close`.
  - So W capture on Windows makes at most seven short metadata handles
    and three dot files, at most ten legacy and ten `FileIdInfo`
    information calls, and at most ten closes, besides `os.OpenRoot`'s
    own `GetFileInformationByHandle` (`os/root_windows.go:100-109`). The
    shared `LazyProc` caches a **successful** `Find`; `Call` still
    enters `mustFind`. Failed lookup means no `Call`; a later independent
    observation can do a fresh `Find`, not a retry of the failed phase.
  - None of these handles outlives its observation. Each is a short
    additional window in which a concurrent same-owner prune can meet an
    open handle (D47).
  - No Git process, phase or retry is added. Rev-9's statement that "W1's
    former extra post-open path check is subsumed" is withdrawn.
- **Outside W (U16-33/U16-35/U16-41/U16-45):** acquisition is counted
  here, never in W's 4+3+3: one no-follow pathname acquisition per
  production allocation, whether W runs or not, and at most one
  finalizer pre-delegate pathname observation. At each reached shadow
  admission, one caller-spelling preflight (link stage, `EvalSymlinks`:
  one `Lstat` per path component plus one `Readlink` per link met; on
  Windows also one `FindFirstFile` per component; entry stage, rev-13/rev-14:
  one listing per distinct parent directory of the allocation path and
  `<root-common>` — one `os.Open`, one continued `Readdirnames` stream
  searched for every name needed there, close when all are found or at
  EOF — that is k listings for an allocation k components below the
  volume root and none extra for `<root-common>` in the standard
  layout; a miss reads its parent to EOF; all before the first Equal,
  none inside a bracket, no Git process). At run start, establishing
  `<root-common>` adds, once, up to two caller metadata file reads (the
  gitfile and `commondir`; a directory-form `.git` without `commondir`
  reads neither file's contents)
  and rev-14's one or two uncleaned `EvalSymlinks`
  calls (one `Lstat` per component plus one `Readlink` per link met; on
  Windows also one `FindFirstFile` per component), no Git process. Then **one Git process + two path
  observations**, plus step 6a's at most two caller metadata file reads
  (the gitfile and `commondir`; bytes proportional to their lengths, with
  no fixed `commondir` ceiling) and two uncleaned `EvalSymlinks`
  resolutions, no Git process (rev-15, U16-57; priced rev-17, U16-69); the same increment per retained
  context **per publishing consumer**, even on cache hits. The one
  establishment cost belongs to the eligible root constructor after
  clean ordinary root admission and before inventory/facts/HEAD/enumeration,
  even on the no-shadow path. No lazy establishment at the first shadow;
  no reuse of a positive result at 6a.
  Each bracket that reaches step 6 reads the candidate's `commondir` and
  `gitdir` files once each plus the resolutions they need (at most one
  directory-identity check of the resolved `commondir` and one of the
  backlink target), all before the last Equal. Rev-11 already priced
  these reads; rev-12 moves them inside the bracket without adding any.
  Early refusals short-circuit. Each extra path observation costs the path
  adapter operations/close above (more short Windows handle intervals).
  Count these separately from 4+3+3, the prefix reads and the existing
  config/replace/grafts probes. No dependency capture, late refill or W4.
- **Memory:** listings retained per run by OID (total bytes read) and at
  most 3K observations plus K retained G2 prefix expectations per
  allocation, with operand/role bindings, kept until context close.
- The `99` processes estimate in Consequences covers only the D47–D51
  proof. No new operator limit is added, and no native runtime is
  promised.

**Member patch shape (unchanged).**
The footprint F is `PathsAffectedByPatchStrict` of M's captured patch
(`patch_effects.go:361`), sorted bytewise.

A3 refuses with `unsupported-member-patch` when:
- `NormalizePatchEffects` (`patch_effects.go:183`) fails;
- any effect is a rename or copy;
- any effect's `ContentKind` is `binary`; or
- F is empty.

It refuses with `footprint-bound` when |F| > **512**.

Add, modify and delete effects are allowed; three downstream member
patches add files (A5-E7). Mode bits need no member-side rule, because
D49 refuses any change to them in range. Since rev-6, a footprint path
that is a symlink or gitlink in a relied-on tree, or that has a
non-directory component there, refuses `path-alias-hazard`
(`non-directory-component`). Rev-5's statement that an unchanged entry
is harmless no longer applies.

### D49. Touch detection by tree entries

**The query.** One Git process per member runs

```
git -c core.precomposeUnicode=false diff-tree --stdin -r --raw -z --no-renames --no-abbrev --ignore-submodules=none -- <F…>
```

- It runs in D47's evidence environment, plus `GIT_LITERAL_PATHSPECS=1`
  (`LiteralPathspecsEnv`, `trailers.go:574`).
- Stdin carries one line per entry of R, oldest first: `C P`, where P is
  the parent D47 read from the commit index. Git then compares C's tree
  with P's tree, and still prints `C` as the header (A5-E12a).
- The paths of F go on the command line after `--`, in bytewise order.
  `diff-tree` has no pathspec-from-file option (A5-E12f). An exec
  failure, including an argument list over the system limit, is
  `query-failed` naming `diff-tree`. At 512 paths that needs paths
  averaging about 2 KiB against macOS's 1 MiB `ARG_MAX`; this is inferred,
  not measured, and fails closed.
- A new gitutil helper, `runEvidenceGitStdin`, runs it. It is a sibling
  of `runEvidenceGit` (`trailers.go:86`) built on the same `evidenceCmd`
  (`trailers.go:76`), with stdin.

**Byte-exact argv (N1, shared-helper correction).** Git on macOS can
precompose NFD argv to NFC even with literal pathspecs. These are distinct
tree/index names. The flag must be an explicit `git -c` **before** the
subcommand, not just a repo config write or environment default; it also
overrides the injected config mechanisms (A5-E13–A5-E15). Keep the
evidence environment and existing literal/wildmatch escaping.

**Lossless include encoding (R3-2).** Change shared `WildmatchLiteral`
(`trailers.go:561-573`) to iterate **bytes**, not runes. For each input
byte, prepend `\` iff it is one of `\`, `*`, `?`, `[`; append the
original byte unchanged in every case. Do not decode/re-encode UTF-8,
replace invalid sequences, normalize, or reject a legal raw byte path.
`ApplyCached` must receive that exact escaped byte string. The strict
parser already accepts octal-quoted invalid UTF-8
(`internal/gitutil/patch_paths_strict.go:78-120`); the old rune loop
turned `x<ff>` into `x<U+FFFD>` and silently excluded its hunk (A5-E16).
The byte loop preserves existing metacharacter escaping and all valid
UTF-8 behavior. A3's ASCII restriction does **not** apply to released
E-series replay: its full legal path domain needs this correction.

| Commands receiving the flag | Scope |
|---|---|
| New `diff-tree --stdin ... -- <F>` helper | A3 touch detection, every footprint path. |
| Shared `TempIndex.DiffCachedQuiet`: `diff-index --cached --quiet ... -- <paths>` (`trailers.go:594-616`) | A3's F ∪ P_X compare and released E-series target-path compare. |
| Shared `TempIndex.ApplyCached`: `apply --cached --whitespace=nowarn [--include=...] <patch>` (`trailers.go:536-553`) | A3's whole-patch apply and E-series's included apply; flag stays present when includes are empty. |

That is the complete new A3 proof/E-series replay path-filter command set.
`ReadTree` receives an OID, not a repository path; the ladder's
`ApplyCheck` receives a staged patch-file path, not an include/pathspec or
`rev:path`. Patch-body names are already byte-exact (A5-E14); these
commands are unchanged. There is no new `show`/`cat-file` path lookup in
the proof. D50 prefilters X's matching-attestation cardinality before
classification. Legacy D18/V10 for M/T can be load-bearing; D48 refuses
unsupported spellings rather than changing those readers.

**Platform argv encoding (Windows; U16-98, ratified by the operator
2026-12-08 under U16-117).** The byte loop is necessary but not sufficient: the command
line must also carry the bytes. On POSIX, `os/exec` passes argv bytes
unchanged. On Windows it builds a UTF-16 command line, replacing every
invalid UTF-8 sequence with U+FFFD, and Git for Windows reads that
U+FFFD. An `--include=` or pathspec naming raw byte ff then selects its
U+FFFD lookalike or nothing, and the replay can compare equal although
the raw hunk was skipped or the raw path changed (hosted Windows run of
the R3 candidate: A5-T65 and A5-T66). No byte-transparent channel serves
these commands at the 2.36 floor, nor on 2.55: `diff-index`, `diff-tree`
and `diff` reject `--pathspec-from-file`, `apply` has no include file,
and neither `:(literal)` nor wildmatch has a byte escape. The three
shared helpers therefore fail closed. `ApplyCached` (each include),
`DiffCachedQuiet` (each pathspec) and `DiffTreeTouches` (each footprint
path) check `gitutil.ArgvCarries` before running Git. The predicate is
false for an operand containing NUL, which no platform can pass, and,
where the platform re-encodes argv, for an operand that is not valid
UTF-8 (surrogate encodings included). The package decides the platform
once from `runtime.GOOS`; tests inject it through
`SetArgvReencodesForTest`. A refused call runs no Git and returns exit
-1 with a fixed text that matches no missing-object, network or
malformed-patch classifier, so it is an **unanswered** execution
failure: never `Equal`, never "no touch". Callers keep their existing
handling. E-series `replayOverlap` yields `invalid-or-missing-evidence`
at `replay` for the apply (`internal/workflow/verify_overlap.go:579-583`)
or at `compare` for the diff (`internal/workflow/verify_overlap.go:590-593`;
both at `7cb8389`),
so there is no explanation and no D30/D31 promotion, and V8 keeps its
failure with R26 execution remediation. A3 maps the refusal to
`query-failed` (`diff-index exited -1`, `diff-tree exited -1`; A3's
whole-patch apply carries no include, so the guard cannot refuse it),
although D48's ASCII admission already keeps such paths out of its
proof. POSIX behavior is unchanged byte for byte, and valid UTF-8
operands, including U+FFFD itself and NFD, still run on every platform.
The cost is availability, not soundness: on Windows an overlap whose
target paths include a name that is not valid UTF-8 is never explained.
The released replay had this exposure before A3 (the rune encoder lost
the byte on every platform); this paragraph closes it on Windows as
well. It does not change D18, V10, `BlobAtTree`, shadow replay, sparse
mode or the caller's index.

**E-series effect.** The only existing production callers of the two
shared helpers are `replayOverlap` (`verify_overlap.go:557-580`). An
unrecorded NFD difference previously hidden by `diff-index` now yields
`OverlapUnexplainedContentLoss` at compare. An included NFD hunk no longer
silently disappears; if its preimage is missing/mismatched, replay fails.
This corrects false explanations without weakening E1–E6 or promotion.
The correction is **bidirectional**: false passes become failures when
an unrecorded real path change is finally compared; false failures become
passes when only an **outside NFC twin** changed and is no longer
mistakenly compared. The invalid-byte encoder must be fixed with the
flags, not later: rev-3 flags plus the old encoder can hide a skipped
hunk and manufacture a new false replay match (R3-2). CHANGELOG must
describe both correction directions, without claiming native A3/E6
passes from plumbing-only measurements.

**Mixed-normalization analysis.** Never normalize patch, F or tree names
in Go. Rev-4 A3 refuses all non-ASCII dependency paths before proof; the
following byte-level obligations still apply to the shared E-series:
- A required M/target postimage entry in one form but an L entry only in
  the other fails the full-context start/baseline check. Git's patch-body
  lookup does not equate the forms. A recorded deletion instead requires
  absence of its exact path; a lookalike is a different entry.
- X's modify patch name in one form and P's entry only in the other fails
  A3's whole apply and, if included, the E-series apply (A5-E14).
- In E-series, a differently named descendant hunk is not an overlap
  under the bytewise E2 intersection (`verify_overlap.go:135-174`) and is
  not included. With another overlapping ASCII hunk it can still be a
  candidate, but skipping the differently named hunk cannot explain a
  change to the target's exact path: the byte-exact final compare catches
  that change, including its deletion. A3's ASCII-only version likewise
  compares both F and X's paths and refuses additions/deletions/types on F.
- An add at the other spelling is a different file, not a replacement
  for the required entry. If both spellings exist, each is independently
  checked; neither can satisfy an obligation on the other. Thus a
  mixed-form *mismatch* cannot become a pass. Changes wholly outside the
  target footprint remain outside the E-series claim, as before.

**Other verify path-argv sites: backlog, not fixed here.**
`NormalizedChangeIdentity` uses `git diff ... -- <paths>`
(`trailers.go:790-800`, via `verify_landed.go:1088`);
`BlobAtTree` uses `cat-file blob <tree>:<path>` (`trailers.go:835-837`,
via `verify_anchored.go:1087` and `verify_diagnostics.go:130-143`).
A5-E14 confirms both argv shapes precompose on this Mac. D18 also uses
**non-literal pathspecs**: leading `:` can omit the real change when
classifying M or selecting its anchor. Member/target V10 is a veto and
its **non-normalizing `<tree>:<path>`** lookup can miss the existing
file named by execution's cleaned recipe path. D48 excludes both lossy
forms on the entire dependency envelope; remaining glob matches can
only widen D18, and are literal for V10. A third channel is execution
identity: an exact-case Git absence can name an existing file on a
case-insensitive or normalizing filesystem (R5-1). D48's alias step
refuses those spellings and does not change either reader. Keep both
shared readers; do not recompute a literal identity, case-folded or
cleaned blob lookup inside A3.
On Windows the argv re-encoding above also reaches these readers. V10
names come from the JSON recipe, which is valid UTF-8, so they are
carried unchanged. D18 takes its paths from `FilesInPatchStrict`, which
admits names that are not valid UTF-8; outside A3's D48 envelope, two
attestations that differ only on such a path could compare as
duplicate-equivalent on Windows. This predates A5 and is not fixed here;
it is backlog with the readers above (a guard there would make the
identity unavailable rather than equal).
Shadow worktree add/remove paths, staged patch-file operands,
and snapshot/reset/cleanup (`verify.go:989-1008`) address the filesystem,
not tree-entry filters. They remain unchanged; especially do **not** add
the flag to worktree-reading `git add -A -f`.

`ApplyCheckResult.Args` for **ApplyCached** now begins
`["-c", "core.precomposeUnicode=false", "apply", ...]`. No production
consumer reads it, and the current helper tests
(`internal/gitutil/overlap_tempindex_test.go`) do not assert its argv.
`ApplyCheck`'s Args stay unchanged. Update command-spy matching for the
listed helpers; add the cross-platform structural guard and macOS
behavioral coverage in A5-T55–A5-T57. No extra process is added by the
flag or byte loop. CHANGELOG must name both directions of the released
E-series correction as a fix.
The E-series regression is deliberately replay-helper-level: byte-exact
trees avoid filesystem normalization and the deferred producer/diagnostic
paths, isolating the corrected commands without claiming a native verify
reproduction.

**Strict parse.** The whole output is parsed before anything is
classified. It is a sequence of commit headers, each a SHA followed by
NUL. Each header is followed by one or more raw records of the form
`:<old mode> <new mode> <old object> <new object> <status>` NUL `<path>`
NUL.
- Every header is a full-length object name that names an entry of R.
  Headers appear in strictly increasing R order, none twice, and each has
  at least one record.
- Object names are full length (`--no-abbrev`), modes are six octal
  digits, and the status is one of Git's raw status letters.
- Every path is either in F or begins with `f + "/"` for some f in F. The
  second form is a child of a footprint path that became a directory
  (A5-E12e). Any other path is `query-failed`, because Git returned
  something the pathspec excludes.
- A non-zero exit, or any other malformed output, is `query-failed`. The
  one exception is a missing local object (`IsMissingObjectError`,
  `trailers.go:642`), which is `object-missing`.

After parsing and before classifying changes, apply the ordered D48
lexical stage (rev-7, R6-7: the two per-path predicates **and** the
alias step's lexical checks (c) platform spelling and (e) dependency
collision) to every in-footprint/child path; (e) runs against the
accumulated lexical set, including every member's, X's and earlier
touch paths. Refuse with the selected
token, quoted path and commit. Do not silently drop it just because F
itself passed admission. Touch paths are lexical-only (no tree or
physical check, D48 path sets).

**Allowed change.** Records are classified in R order, and within one
commit in bytewise path order, so `diff.orderFile` cannot change which
record a refusal names. The only allowed record is status `M`, on a path
in F, with the old mode equal to the new mode and that mode 100644 or
100755. Any other record refuses with `unsupported-footprint-change`,
naming the commit, path, status and modes. That covers:
- `A`, `D` and `T`, and any mode change;
- a 120000 symlink entry and a 160000 gitlink entry;
- a child path of a footprint path; the detail then says "footprint path
  f became a directory at C" (review F8).

**The touching set.** T_M is the commits of R that have a header, in R
order. A commit of R with no header has, on every footprint path, the same
entry as its parent P: the same mode and object, or absent in both. Git's
tree comparison proves this; it is never inferred from a missing trailer.

**Empty touching set (review F1).** If T_M is empty, refuse
`footprint-unchanged`, naming L and A. By then D51's start check has
passed at L, the ladder has blocked at A, and every footprint entry is
identical at L and at A. The block therefore lies outside F. One shape is
a file/directory conflict: M deleted `a/b`, and a later commit added a
file `a`. That shape is inferred from the ladder's apply semantics, not
measured; A5-T48 uses a ladder shim if Git does not block in it. An empty
set can also mean that the view is inconsistent. A3 refuses rather than
explain a block it cannot locate; rev-1 would have skipped M.

**Bound.** After classification, |T_M| > **32** refuses with
`landings-bound`.

Changes outside F are not examined, and A3 claims nothing about them
(D55).

### D50. An explained commit

T_M is processed oldest first, and the first failure refuses. For each
commit C, P is C's first parent as recorded in R (D47). It is never
re-read from Git.

1. **Cardinality.** Count C's parsed `Tpatch-Feature` values
   (`CommitRecord.TrailerValues`, `internal/gitutil/trailers.go:263-272`).
   Separately count its raw lines with that key, using a new helper,
   `RawBodyTrailerKeyCount`. It applies `RawBodyHasTrailerLine`'s
   case-insensitive key match (`internal/gitutil/trailers.go:375-391`) to
   any value.
   - No parsed value and no raw line: `unexplained-commit`, "carries no
     Tpatch-Feature trailer".
   - Either count above one: `multiple-attestations`.
   - Any other pair except one and one: `explaining-evidence`.
   - Otherwise X is the single value.
2. **Self.** If X = M or X = T, refuse with `self-landing`.
3. **Evidence.** X must be in the run's immutable inventory with a
   readable status. Before using its evidence, strictly parse its full
   canonical patch and enforce the ordered D48 lexical stage (all
   paths, not just F; rev-7: the two per-path predicates plus (c) and
   (e) against the accumulated cross-member set, including cached X and
   touch paths). A parse failure remains `explaining-patch`; absent artifacts
   retain `explaining-evidence`. X's evidence is read through a new accessor,
   `ctx.closureEvidence(X)`, and never through `ctx.classifyEvidence(X)`
   (review F2):
   - It keeps a private value memo, filled from
     `ctx.classifyEvidenceUncached(X)` (`verify_landed.go:753`),
     independent of the mutable evidence memo, but not free of Git/memo
     effects (notably ancestry). It returns a deep copy, including
     evidence booleans, advisories, commit records and each record's
     parent/trailer slices. New closure result copies also copy every
     nested landing slice.
   - `ctx.evidenceMemo` (`verify_landed.go:603`, `verify_landed.go:744-751`)
     cannot be used, because it hands out pointers that verify mutates in
     place (D51). An earlier `--all` entry for X, or a nested verify, could
     otherwise turn X's `exact` into `history-incomplete`, `unavailable`
     or a fail state for the rest of the run.

   Before calling the classifier, count well-formed single-parent
   records in the captured enumeration whose sole feature is X and
   whose trailers match `expectedAttestationTrailers(entry).exact`.
   If the count is not one, refuse `explaining-evidence` with the count,
   without running classification's D18 identity branch
   (`verify_landed.go:903-940`). This is an exact-only admission
   prefilter, not a substitute for classification's malformed/raw-line
   checks. It also avoids using the deferred Unicode identity filter
   in an A3 command (D49).

   The classified result must be state `exact`, with
   `AttestationCommit = C` and artifacts present. Otherwise refuse with
   `explaining-evidence`, naming
   X's state and, where it has one, its attestation commit.

   **What `exact` already guarantees** (`verify_landed.go:777-899`,
   D10/D18), across the run's single enumeration:
   - No commit carries an X line that Git does not parse as a trailer, or
     a duplicated or ill-formed `Tpatch-*` value.
   - Exactly one fully matching single-parent commit exists **among
     commits reachable from captured HEAD in this run's local
     enumeration** (F7/N6, `internal/gitutil/trailers.go:301-323`):
     the only well-formed single-parent commit that carries X as its sole
     `Tpatch-Feature` value with valid trailer grammar and all three of:
     - Patch-SHA = sha256 of X's captured canonical patch;
     - Recipe-SHA = X's expected recipe digest;
     - Base-Commit = X's recorded apply base
       (`verify_landed.go:1006-1027`).

     Other well-formed commits for X whose digests do not match may still
     exist, and they do not stop X from being `exact`
     (`verify_landed.go:874-899`). A C of that kind carries X's trailer,
     but X's attestation commit is elsewhere, so the
     `AttestationCommit = C` check refuses it (A5-T19).
   - X's patch is present and non-empty.

   It does **not** guarantee that C's tree contains X's patch. Trailers
   are message text and can be copied or typed. Step 6 proves the bytes.

   This step refuses:
   - forged or mismatched digests;
   - a stale X, whose artifacts changed after it landed;
   - an X re-recorded but not re-landed;
   - two matching visible X attestations, refused by the prefilter even
     when their landings are equivalent, so that X explains at most one
     commit;
   - malformed X lines anywhere;
   - an unknown slug;
   - absent artifacts;
   - a C that carries X's old trailer block while X's exact landing is
     elsewhere.
4. **State (operator, 2026-11-29).** X's state must be `applied` or
   `active`, read from the same immutable inventory. Otherwise refuse with
   `explaining-state`, naming the state.
   - `rejected` (ADR-031) and `unapplied` (ADR-032) refuse. The feature
     has been withdrawn, and its recorded patch is no longer a claim the
     repository stands behind, even though its landing commit still
     exists.
   - `upstream_merged` and every in-progress state refuse. Accepting an
     `upstream_merged` X is an opt-in v0.23.1 follow-up (D57).
   - The E1–E6 overlap rules have no state check. A3 is stricter because
     it turns a failure into a skip.
5. **Generation (operator, 2026-11-29).**
   `overlapMemberBinding(ctx, X, nil)` (`verify_overlap.go:373-426`) must
   return "". Otherwise refuse with `explaining-generation`, carrying the
   function's detail. That function requires that X's ledger reads,
   decodes strictly and validates, and that its latest generation's
   `PatchSHA256` equals the sha256 of X's captured patch. So a stale
   generation, a legacy X with no ledger, or an unreadable ledger is
   refused. Edges are not checked (`parents = nil`).

   Steps 3 and 5 together mean X has one matching visible single-parent
   attestation, at C, with its current generation's bytes. This is not
   uniqueness over other branches or unavailable shallow history (D47).
6. **Byte-and-mode proof.** Let P_X be `PathsAffectedByPatchStrict` of X's
   patch. If it fails to parse, or |P_X| > **512**, refuse with
   `explaining-patch`. Then, in a fresh D11 temporary index
   (`ctx.newTempIndex`, `verify_gitgate.go:147`):
   1. `ReadTree(P)` (`internal/gitutil/trailers.go:448`), with P from R.
   2. Stage X's captured bytes (`stageCapturedPatch`,
      `verify_gitgate.go:232`).
   3. `ApplyCached(patch, no include)`
      (`internal/gitutil/trailers.go:540`): forward, the whole patch,
      Git's default full context, `--whitespace=nowarn`. Never `-C`,
      never the ladder's step 2, never `(0/0)`.
   4. `DiffCachedQuiet(C, sorted F ∪ P_X)`
      (`internal/gitutil/trailers.go:594`), with literal pathspecs and
      gitlinks compared. Git compares mode, blob and presence on each
      path.

   All Git commands run in D47's evidence environment; apply and compare
   also carry D49's explicit Unicode flag. Staging writes captured bytes.

   Outcomes:
   - The apply gives an answered failure (`ApplyProbeAnswered`,
     `internal/gitutil/trailers.go:748`): `unexplained-commit`, "X's
     recorded patch does not apply to P".
   - The compare answers "not equal": `unexplained-commit`, "C differs
     from P plus X's recorded patch on M's or X's paths". The detail names
     the first footprint path that C changes.
   - A missing object in the read-tree, apply or compare:
     `object-missing`.
   - Any other failure, including failing to create the temporary index:
     `query-failed`.

   Applying the whole patch proves that C is X's landing on every path X
   names. The footprint compare proves that C made no other change to M's
   paths. Together they catch an unrecorded edit squashed into X's
   landing. `--include` is not used, because an include that names no hunk
   applies nothing and exits 0 (A5-E10). Both proof forms reproduced every
   measured commit (A5-E7).

**Edge-less X (operator decision, 2026-11-29).** X needs no hard edge, and
no hard-edge path, to M. A fully proven recorded edit qualifies with or
without one; the proof above is mandatory for each. On the downstream
case (A5-E8), all of Fusion's explanations have direct edges. The client
would be refused at `copilot-idle-agent-completion` →
`copilot-sdk-runtime-upgrade` under a hard-edge-path rule, and at 6 of 13
explanations under a direct-edge rule.

**Undoing M counts as explaining it (R28 addition, review).** It follows
from the edge-less decision that a recorded X may modify M's lines on F
back towards, or exactly to, their state before M. If step 6 proves it,
that commit explains M's drift like any other. A3's claim is only that
every change to M's footprint after L is recorded and proven, not that M's
content survives at A. So a recorded revert-by-modification passes, and
R28's text says this explicitly. A recorded deletion of an F path still
refuses at D49 (`unsupported-footprint-change`). A5-T14 is the positive
case.

**X's own verification is not run.** There is no nested verify of X,
neither an E6 analogue nor a bounded one:
- What A3 needs from X is that C's change to M's paths is X's recorded
  bytes, and step 6 proves that against the actual trees. X's own verify
  judges X's historical and current anchors, which say nothing about M.
  Downstream, `copilot-sdk-runtime-upgrade` explains the provider's drift
  and is itself a blocked member at the client's anchor (A5-E6).
- Requiring it would couple T's historical verdict to X's current-anchor
  state, and would recurse, because X's verify can itself trigger A3 for
  X's parents.
- It would cost up to 32 nested verifies per member.

Amendment 3's E6 needs the descendant's verify because its claim is about
the current anchor's content as the child's work. A3's claim is one
historical transition per commit, proven by bytes. Because X has one
matching attestation in the captured local enumeration, X explains at
most one commit in R.

### D51. Start, end, order and memoization

**Start.** `ctx.runLadder(L, M's patch)` (`verify_landed.go:1124`), in
D47's environment, must return `CurrentMaterializedClean`: step 1, a plain
reverse check with full context.
- `ContextDrift` or `Blocked`: `start-not-clean`.
- `MissingObject`: `object-missing`.
- `Err`: `query-failed`.

The ladder is already memoized by (treeish, patch digest)
(`verify_landed.go:1124-1132`), so the start costs at most one
`read-tree` and two apply checks.

**End.** There is no separate end check. D50 step 6 proves that each
touching commit's entries on F equal its parent P's entries with X's patch
applied, and D49 proves that every other commit in R leaves F unchanged.
Both comparisons are against the real commit trees, with P taken from R.
By induction, A's entries on F are M's postimage entries at L with the
explaining patches applied oldest first. There is nothing to compose
separately.

Recipe operation predicates stay diagnostics only (D13). A3 uses no recipe
preimage cross-check; X's recipe enters only through its Recipe-SHA
trailer (D50 step 3).

**Order per member.** The order is deterministic, and the first refusal
wins:
1. D54's sticky veto, saved per-context admission (D47) and report-path
   preflight (D48), then enumeration preconditions; the observation that
   first trips the latch keeps its immediate refusal token (D54);
2. the footprint (D48);
3. the walk (D47);
4. the start (D51);
5. the touch query and its strict parse, the change classes, then
   `footprint-unchanged` and `landings-bound` (D49);
6. for each touching commit, oldest first, D50 steps 1–6.

**Memoization (review F2).**
- The result, refusals included, is memoized in a new `closureMemo` keyed
  on **(T, M, A)**. The key includes T because `self-landing` (D50 step 2)
  depends on T. Values are immutable: a stored result is never modified,
  and callers receive deep copies, including each entry's landing slice.
- Nested and `--all` runs share the memo. Memoized proof content is not
  permission to skip: at **every hit or fresh attempt**, check the sticky
  veto, report path envelope and all consuming context admissions before
  use. Repeat the veto immediately before the D46 skip. Publishing
  revalidation is never cached (D54). A context created after a prior
  proof must pass its own query, even for the same (T,M,A). Cache only
  the tuple's proof content there, not a reporter's path/selection
  admission, latch, or a later member's fail-fast: these are guards on
  using the tuple, not outcomes transferable to another caller.
- X's evidence comes from `ctx.closureEvidence` (D50 step 3), a private
  memo that nothing mutates. M's own evidence (`mev`,
  `verify_anchored.go:714`) is read exactly as today, so A3 inherits the
  existing behavior there unchanged.

**The shared evidence memo is mutated in place today.** These are
pre-existing behaviors, recorded here so the implementation does not rely
on them:
- `ctx.classifyEvidence` returns the memo's pointer
  (`verify_landed.go:744-751`).
- The landed phase receives that pointer for the target
  (`verify.go:292`) and overwrites it with a terminal state on a
  missing object, a probe error or an anchor fail state
  (`verify_anchored.go:222-224`, `verify_anchored.go:230-232`,
  `verify_anchored.go:238-240`), and on a historical apply check that
  could not run (`verify_anchored.go:614-621`).
- `verify --all` runs every entry on one context
  (`verify_all.go:125`, `verify_all.go:185`), so an earlier entry's
  mutation is visible to later entries.
- Nested verifies work on a clone (`verify_overlap.go:644-661`), and their
  mutations are discarded (`verify_overlap.go:623-639`).

Only **X's admission and the new closure result** are isolated from those
writes. M still comes from the mutable `classifyEvidence` memo: an earlier
`--all` target can make M terminal before D46, so A3 is then not entered.
Do not broaden the trigger to rescue it. A5-T12 asserts equality of the
new closure result for unchanged eligible M, not universal equality of
every whole `--all` report with a single run.

### D52. Success

**M takes the D13 clean path.** `evaluateMemberV10` runs and M's baseline
is recorded (`verify_anchored.go:749-763`), then `continue`
(`verify_anchored.go:765`). M is skipped and never replayed; its V10 is
unchanged.

**The explanation is held separately until the run ends.**
- The record {member M, `member_landing_commit` L, `commits_walked` |R|,
  `landings` [(X, C)… oldest first]} is appended to a new
  `ctx.pendingClosureExplanations`, never to `pendingAdvisories`, so
  `fail()` (`verify_anchored.go:674-683`) never carries it.
- The caller drains it with the rest of the pending state
  (`verify_anchored.go:518-521`), before `if arb != nil`
  (`verify_anchored.go:522-523`). A later fail-fast in the same
  arbitration therefore discards it locally, as D37 requires; an
  ordinary block does not invalidate the shared capture (D54).
- The main path may hold it **provisionally** in `out`
  (`verify_anchored.go:539`). Every later return applies AE6's
  publication/discard rule, not an unconditional carry:
  `verify_anchored.go:578`,
  `verify_anchored.go:594`, `verify_anchored.go:602`,
  `verify_anchored.go:635` and `verify_anchored.go:638`. In particular,
  the reset-error return discards (B7); answered target failures may
  carry only after all applicable gates pass (B5/B6/B10).
  The snapshot-error return (`verify_anchored.go:526-537`) discards
  pending explanations and keeps the existing V7 failure (B3).
- These additional discard paths remain from review F6; a failing
  verdict is not itself permission to carry an explanation:
  - `return *arb` (`verify_anchored.go:522-523`) is a failed arbitration;
  - `terminalEvidencePhase` (`verify_anchored.go:622`) is the historical
    apply check that could not run.
- `runNestedVerify` (`verify_overlap.go:623-639`) saves, clears and
  restores the new pending field the way it handles the other pending
  fields, and (rev-7) the current execution-record pointer (AE4).

**Finalize** (`verify.go:340-355`): only pending explanations admitted
by AE6 reach this step; D54 then decides whether they survive. If they
do, the report gets `closure_explanations` and one `warn`
advisory per entry, `explained-by-recorded-landings` (slug M, path ""),
with R28 text. The advisories are appended after the existing ones, in
closure order.

**D13's block row becomes two rows:**

| Member condition | Action |
|---|---|
| evidence `exact`/`duplicate-equivalent`, patch present-nonempty, ladder ⇒ block, T in landed mode, D42 in history, and D47–D51 explain every change since L with G1 passed | **provisionally skip**; publish the explanation and mandatory `warn` `explained-by-recorded-landings` only on AE6's publishing branches after all applicable gates and D54 finalize pass |
| the same, otherwise | **fail-fast** `parent-landing-drift` (R14, R14b or R14b-undetermined; R14 + R29 when A3 refused) |

**JSON.** `schema_version` moves `1.3` → `1.4`, additively (D32
precedent). The operator confirmed this with no migration and no backfill.
The new field is top-level, `omitempty`, after `overlap_assessment`:

```json
"closure_explanations": [
  {
    "member": "provider",
    "member_landing_commit": "<full SHA of L>",
    "commits_walked": 3,
    "landings": [ { "slug": "upgrade", "commit": "<full SHA of C>" } ]
  }
]
```

- Entries are in closure order; landings are oldest first.
- A is not repeated, because `baseline.historical_anchor` already carries
  it.
- The human output needs no change: advisories already print as
  `! [warn] <code> — <message>` (`verify.go:443-444`).

**R28:** "hard parent %s's canonical patch is not present at the
verification baseline %s, but every commit since its landing %s that
changed its paths is the exact landing of a recorded feature whose
recorded patch reproduces that commit's bytes and modes, in order: %s
(exact in the local history reachable from the captured HEAD); %s
was not replayed — this explains the drift, including any recorded change
that undid it, and is not a verify of %s or of those features%s". The list
is `slug@<full SHA>` entries, oldest first.
- The final `%s` is empty, unless `repository.shallow` is true. Then it is
  "; this repository is a shallow clone, and every commit from %s to %s
  was present locally" (L, A).
- `repository.shallow` itself is the existing field
  (`verify_landed.go:156-163`).

**The target still has to pass on its own.** T's V7 (recipe replay at A
over the closure baseline), V8's historical half and V10 still run and
must pass; A3 changes nothing else about them. If they fail, the run fails
as usual. The field and the advisory are still reported only in AE6's
publishing branches (rev-7, R6-3/R6-4): after G2 and, when a reset ran,
G3 passed (B5, B6, B10). On the snapshot, reset or terminal apply error
(B3, B7, B9) they are discarded and the ordinary failure is kept; on a
G2/G3 refusal or root loss (B4, B8, B11) the report takes the plain
`parent-landing-drift` shape at the first provisionally skipped member.
Exactly AE6's saved `fail()` value is used: advisories snapshotted
before that member's own appends, no member baselines, plus R29; the
drained later advisory list is not substituted.
"Arbitration did succeed" is no longer sufficient: provisional
arbitration and an immutable proof are not permission to publish.

**M3 holds.** `VerifyRecord` (`verify.go:360-366`) is unchanged: it
stores T's verdict, hashes and `ParentSnapshot` only. Nothing persisted
records a member pass, the explanation or an acknowledgement, and the next
verify recomputes the explanation. T's persisted record may pass and
describes T only, which is the same position as a D13 clean skip.

### D53. Refusal

**The failure keeps its current shape.**
- `failed_at` stays `parent-landing-drift`, and `parent_slug` is M. The
  `failed_at` vocabulary is unchanged at 13 values
  (`verify_landed.go:70-97`).
- V7's remediation is R14 followed by R29, "; historical closure
  (ADR-013 Amendment 5) could not explain it — <token>: <detail>".
- There is no A3 advisory and no new field. An ordinary arbitration
  fail-fast discards every earlier pending explanation **of this report**,
  not those of its caller or another entry. This is not a D54 withdrawal.

**R29 tokens.** The vocabulary is closed, at **25 tokens**. Rev-2 removes
`shallow-repository` and adds `replaced-history`, `shallow-boundary` and
`footprint-unchanged`; rev-3 adds `repository-selection`; rev-4 adds
`non-ascii-path` and `context-invalidated`; rev-5 adds `non-canonical-path`;
rev-6 adds `path-alias-hazard`.

| Token | Decision | Detail names |
|---|---|---|
| `query-failed` | D47–D51 | the Git subcommand and its exit code, or the probe or parse that failed; context label for context probes |
| `repository-selection` | D47 | "unsupported Git repository selection: <sorted variable/key names>; historical closure was not attempted; re-run verify with ordinary repository discovery and without these overrides". Never values, injected config strings, or source paths. |
| `non-ascii-path` | D48 | slug/source-kind and byte-exact ASCII C-quoted path, in the deterministic form specified there; never raw path bytes |
| `non-canonical-path` | D48 | same source, ordering and quoting; a canonical repository-relative dependency path is required (includes decoded recipe NUL) |
| `path-alias-hazard` | D48 | A dependency path's identity was not established in an execution context (AE8). Alias class: alias sub-reason, slug/source-kind, quoted path, role, tree OID and conflict. Evidence class: physical sub-reason, slug/source-kind, quoted path, role@phase, prefix, tree type and observed class; for a root-local failure use only AE8's fixed `root identity in <role>@<phase>` detail after `evidence-unavailable:`. Never OS error text, absolute or root paths |
| `context-invalidated` | D54 | "historical closure disabled for the rest of this verify run after <first cause>; start a new tpatch verify run". Cause is a reason/query name and context label, never raw config/error output |
| `replaced-history` | D47 | the mechanism found (`refs/replace/`, `GIT_REPLACE_REF_BASE`, `GIT_GRAFT_FILE` or the grafts file), then "historical closure cannot prove anything about replaced or grafted history; re-run verify in a clone without replace refs or grafts" |
| `object-missing` | D48–D51 | the commit being read, or the tree object ID and context role for an unavailable D48 listing; "run git fetch --refetch" |
| `not-first-parent` | D47 | the root commit reached, or the commit not enumerated |
| `shallow-boundary` | D47 | the commit whose parents are hidden; "run git fetch --deepen=<n> or git fetch --unshallow and re-run verify" |
| `merge-in-range` | D47 | the merge commit and its parent count |
| `walk-bound` | D47 | A, M and the limit 1024 |
| `unsupported-member-patch` | D48 | the path and the effect (rename, copy, binary), or "cannot be parsed", or "names no path" |
| `footprint-bound` | D48 | the path count and the limit 512 |
| `start-not-clean` | D51 | L and the ladder result |
| `unsupported-footprint-change` | D49 | the commit, path, status and modes, or "footprint path <f> became a directory at <commit>" |
| `footprint-unchanged` | D49 | L and A: "no commit from L to A changed M's paths, so the block is outside them" |
| `landings-bound` | D49 | the touching-commit count and the limit 32 |
| `unexplained-commit` | D50 | the commit, the first footprint path it changes and, when X exists, X |
| `multiple-attestations` | D50 | the commit |
| `self-landing` | D50 | the commit and the slug |
| `explaining-evidence` | D50 | the commit, X and X's evidence state and attestation commit, or the prefilter's matching-attestation count |
| `explaining-state` | D50 | the commit, X and X's state |
| `explaining-generation` | D50 | the commit, X and the binding detail |
| `explaining-patch` | D50 | the commit, X, and "cannot be parsed" or the path count and the limit 512 |

**Detail vocabulary.** `<source-kind>` is one of D48's five ordered
names. `path-alias-hazard` adds D48's ten ordered sub-reasons (AE8;
seven in rev-6 plus `execution-missing`, `execution-type` and
`evidence-unavailable`), the four context roles (`lexical`, `shadow-base`,
`member-anchor:<slug>`, `closure-baseline`), the phases `W1`, `W2` and
`W3`, and the consumer prefixes `self` and `child:<slug>`; an
unavailable listing uses `object-missing` or `query-failed` with
subcommand `ls-tree` only at an actual G1, G2 or E6 consumer read, not a
cause pair. G3 reads no tree: missing retained G2 expectations are local
`evidence-unavailable` at `closure-baseline@W3` (AE5).
Root loss is D54's existing `query-failed/context-cwd` cause. For R29/R30, `<first cause>` is `<reason>/<probe>@<context>`,
using the following exhaustive reason → probe pairs:

- `repository-selection` → `selector-env`, `config-names`
- `replaced-history` → `rewrite-env`, `replace-refs`, `grafts-stat`
- `query-failed` → `context-cwd`, `config-names`, `replace-refs`, `grafts-path`, `grafts-stat`
- `head-unconfirmed` → `captured-head`
- `inventory-unstable` → `inventory`

`<context>` is `root` or D47's `shadow:<slug>:<allocation ordinal>`
(`root` for HEAD/inventory). `context-cwd` includes the D47 binding query
and a vanished or foreign retained context. A **local D47 result**
(D47's inconclusive binding row: initial acquisition, either bracket
endpoint, or the caller-spelling preflight; U16-42/U16-45) is a
`query-failed` refusal whose entire detail is exactly
`context-cwd@<label>: <class>`, with `<class>` one of
`identity-unavailable` or `noncanonical-root`. The V7 suffix therefore
reads `; historical closure (ADR-013 Amendment 5) could not explain it —
query-failed: context-cwd@shadow:<slug>:<allocation ordinal>: noncanonical-root`
for the spelling case. At E6 the consumer-veto wrapper prefixes `self`
or `child:<slug>` and one ASCII space (AE8). It is **not** a sticky
first cause, not a cause pair, and not a W-phase diagnostic. The two
classes are error-class detail words under the `query-failed` row, not
R29 tokens or `path-alias-hazard` sub-reasons; both counts are
unchanged. `grafts-path` resolves the path, `grafts-stat` checks its
existence. Keep the **first observed** cause; D47 probe order, D54
finalize order and stable context-label order break ties. These names
are detail components, not additional R29 refusal tokens.

Allowed details are slugs, full SHAs and tree object IDs, D48-quoted
paths, entry names and prefixes, source kinds, recipe operation types,
alias sub-reasons and context roles, modes, counts, limits, the state/mechanism/selector/key names above,
context labels, the enumerated cause reason/probe names, and, for
`query-failed`, the failed subcommand/parser/probe and exit code or
error class. No raw stderr or config value. R29 never suggests writing
trailers or metadata by hand, or deleting replace refs (M1/M2).

### D54. Invalidation during the run

A3 uses the captured HEAD/enumeration and inventory, objects named by
full SHA, and D47's pre-capture admission. Objects remain live reads, not
an isolated historical snapshot.

**Sticky A3-only invalidation (R3-4; U16-5).** Set the shared latch
**only on observation** of a positive repository-selection/rewrite
probe, inconclusive D47 Git-view admission/revalidation (including a vanished
retained cwd), unconfirmed captured HEAD, or inventory instability.
Withdrawal *because of* such an observation sets/retains the same
first cause (D53); withdrawal is not an independent trigger. A
`query-failed` in the proof itself (e.g. D49 `diff-tree`) is not an
admission/revalidation failure. Latch on the observation even when the
report observing it has no A3 evidence; ordinary verify is not rewritten
by the latch alone. Rev-15 (U16-57): a step-6a root-common freshness
refusal or error after a positive establishment (D47) is such an
inconclusive Git-view revalidation, root instability, and latches
`query-failed/context-cwd@root`. The establishment reader's own initial
failure stays frozen and local per allocation (U16-63); a preceding
ordinary root admission refusal skips that reader and keeps its first
cause. The same malformed input or I/O error seen by 6a instead is a
root-labelled sticky observation, not an allocation Local.

**Rev-7 (R6-3, R6-5; AE3, AE6).** A lost or replaced allocation root,
detected at a W1/W2/W3 phase boundary by AE3's identity check, is the
same vanished-retained-cwd observation and latches
`query-failed/context-cwd@shadow:<slug>:<ordinal>` (AE6 B11). Nothing
else in AE1–AE9 latches: a snapshot, reset or terminal apply error
(B3, B7, B9), a G1, G2 or G3 refusal (B1, B4, B8), `evidence-unavailable`,
a lexical veto and a consumer veto are local results that discard or
refuse without latching or R30.
Rev-10 (R9-2/U16-28): "lost or replaced" means exactly a **Latch** row
of AE3's root outcome table (an affirmative not-found from a path
observation or from `os.OpenRoot` after an Equal pre-open tuple, a
classified wrong type or reparse point, or a mismatch between valid
tuples). Every **Local** row (access, sharing, unsupported-class and
other inconclusive errors, non-portable `OpenRoot` errors, handle-ID and
phase-end ID failures, close errors) is local `evidence-unavailable`
and never latches. An independently failed D47 admission or
revalidation keeps its D54 latch as already authorized. Nothing is
retried. Specifically, D47's binding table distinguishes a failed Git
query/foreign binding (sticky) from a local identity-bracket failure
(no publication for that consumer, no D54/R30). Neither result is a
failed dependency-prefix read. Final-prune ownership outcomes are private.

**Local discard is not withdrawal.** If the member loop's `fail()`
(`verify_anchored.go:674-683`) returns an ordinary D13 block or R29
proof negative after M1 was explained, clear this arbitration's pending
explanations, R28s and private provenance. The failed report no longer
depends on M1's skipped replay. Keep the first failing member's released
shape (e.g. `parent-landing-drift`, R14 plus R29 if A3 was attempted,
V8/V10 skipped); **never** use R30/`snapshot-unstable` or set the latch
for this discard. Do not erase the calling phase's pending evidence or
invalidate other entries' caches. On a stable capture this result and
subsequent A3 eligibility do not depend on `--all` entry order; D51's
pre-existing mutable-M trigger is not broadened. A nested explain-then-
fail returns an ordinary failed E6 candidate, not an instability event.

The latch is never cleared, saved/restored with nested mode, or repaired
by a later clean probe. **Every cached and fresh proof path, every D46
skip, and every E6/promotion cache consumer** checks it. Clearing
`closureMemo` alone is not sufficient: the enumeration, ladder cache
and other captured readers may already reflect the suspect view.
Keep the single capture; do not rebuild context/evidence to regain A3
within this process/`--all` run. Ordinary verification that needs no A3
remains unchanged.

For an actual admission observation the detecting D46 report keeps the
specific R29 `repository-selection`, `replaced-history` or `query-failed`
if there is no dependent result to withdraw. A publisher that still
depends on accepted own/inherited evidence when instability is observed
withdraws with R30 (R20 for inventory instability). An ordinary D53
fail-fast is not this case. **Subsequent** D46 attempts, cache hit or miss,
return R29 `context-invalidated`, `parent-landing-drift`, exit 2, no
disclosure or R28. Distinguish two pre-capture refusals from that
sticky observation: a refusal by ordinary root admission preserves its
original admission token; a refusal by the establishment reader after
clean admission preserves its class and renders it locally under each
allocation's label. Neither can be repaired by a later clean probe.
Reports already returned are not rewritten; pending dependents and
later reports cannot use their A3 evidence.

**Transitive provenance (N3).** "Has closure evidence" includes the
report's own explanations, every descendant disclosure under D55, and
every cached nested pass consumed by its assessment/promotion that
depended on A3. Record that dependency when the nested result is consumed,
not by inspecting only the final top-level JSON field. Carry private,
deep-copied `closureEvidenceMembers` (sorted distinct member slugs) through
`dynamicPhase`, `VerifyReport` (unexported, not JSON), and
`overlapNestedVerify`. Seed it from own explanations and union it from
consumed nested passes, including their transitive provenance. Preserve
it until finalize if the report will publish or use any dependent result,
including a promotion retained after an assessment is replaced. Do not
deduce independence merely from a missing JSON field. Conversely, an
ordinary failed arbitration discards its pending proof **and** provenance
before finalize; it supplies no dependent result to that phase. No new
persisted field. In the same structures carry a deep-copied set of D47
context IDs; seed it with every context used by the report, and union
it from **all** consumed nested/cache passes, whether or not the child
used A3. Those context IDs are recorded independently of
`closureEvidenceMembers`. A cached pass is evidence to revalidate,
not a waiver. Admission caches never cache publishing revalidation.

To carry it out of `assessBlockedOverlap`, also add the private member
list to `VerifyOverlapAssessment`: accumulate while consuming E6 results
and attach it to every return after E6. `foldAnchorC` unions it into the
phase immediately after assessment, and also when it consumes a cached
pass for promotion. This is internal plumbing, not a new JSON field.

At **each publishing report's** finalize (`verify.go:345-355`):

1. **Inventory instability** (`verify.go:346-349`, D17). If any feature
   was added, removed or changed during the run
   (`inventoryInstability`, `verify_landed.go:479-545`, which compares
   status, artifacts and `patch-generations.json`), `markSnapshotUnstable`
   (`verify_landed.go:1750-1768`) rewrites V7, V8 and V10 with R20 and
   sets `snapshot-unstable`. That includes:
   - an X's or M's artifact;
   - an X's status changing, for example to `rejected` or `unapplied`;
   - a new generation recorded for X.

   Latch `inventory-unstable` even if there were no pending explanations.
   Drop all own/inherited disclosures and use the same promotion/text
   cleanup and dependent-cache invalidation as step 2, with R20 instead
   of R30: no field, advisory or stale R27 suffix.
2. **History/selection revalidation.** Otherwise, if an assessment or any
   closure evidence exists, call `ctx.headStillCaptured()`
   (`verify_gitgate.go:122-131`). If closure evidence exists, also
   re-run D47's config/rewrite admission probes in **every depended-on
   context**, unmemoized and in stable context-label order. For each
   retained allocation run those probes, the binding query and its
   registration reads inside D47's ordered bracket (steps 2–8), per consumer,
   even if the only dependency is a child's previously cached pass.
   The inherited selector names remain the captured set; tpatch must not
   change process-wide selection/config environment during a run.
   - Without closure evidence, preserve today's HEAD/assessment behavior;
     if an existing check observes unconfirmed HEAD, latch for later A3
     use. A prior local discard alone causes no probe, R30 or latch.
   - On a publishing bracket **Local** alone (D47's inconclusive row;
     U16-43), this consumer publishes **no** A3-dependent claim. The
     short-circuit stops at the first failing context in this list's
     stable context-label order (the D54 union order); that context is
     the one named below. Never R30, a memo/cache mutation, a second
     verify, a synthesized skipped member, or a rewrite of a previously
     returned report; a different consumer runs its own bracket.
     Independently observed instability still takes precedence.
     - *Report with own A3 evidence:* return AE6's first provisional
       skip's frozen D13 failure plus the local D53 R29 (carried privately
       until finalize), whichever context failed. That snapshot's V8 is
       the released skipped form, so no assessment is published.
     - *Otherwise, an A3-assisted E6 assessment* (one or more candidates,
       any of them A3 or ordinary) is **withdrawn as a whole** and rebuilt
       from frozen inputs by the released eligibility constructor
       (`verify_overlap.go:216-221`): class `invalid-or-missing-evidence`,
       step `eligibility`; candidate rows in their frozen order with
       their frozen `failed_rule`/`detail`, **no** `closure_explanations`
       on any row; no R25, no R27 or its suffix, no R28. Clear the
       private promotion state (pending promotion, `explainedAdvisory`,
       and the assessment's `closureEvidenceMembers` and context IDs) and
       rebuild V8's remediation by the released builder from the rebuilt
       assessment.
       - *Named candidate:* if the failing context is `child:<slug>` and
         `<slug>` is a candidate of this assessment, that row gets
         `failed_rule` `E6` and the AE8 consumer-veto detail
         `its own same-run verify passed, but historical closure (ADR-013 Amendment 5) cannot rely on it — query-failed: child:<slug> context-cwd@<label>: <class>`;
         the assessment detail is the released
         `descendant <slug> cannot be used as an explanation (E6: <that row detail>)`.
       - *Report-wide fallback:* if no single candidate can be named
         truthfully (the failing context is `self`, or a transitive
         `child:<slug>` that is not a candidate of this assessment), no
         row gains a failed rule and the assessment detail is exactly
         `historical closure (ADR-013 Amendment 5) cannot rely on this run's evidence for descendants <s1>, <s2> — query-failed: <prefix> context-cwd@<label>: <class>`,
         where the slugs are the candidates in frozen order joined by
         `, ` and `<prefix>` is `self` or `child:<slug>`.
     - **Disclosure rule (stated once).** This branch publishes no A3
       disclosure for the withdrawn assessment, on any row, although
       some candidates' own verifies passed through A3. D55's rule that
       failure returns carry `closure_explanations` applies only to
       assessments that are not withdrawn here; this branch is its sole
       exception. The candidates' standalone reports and memo entries
       are unchanged.
   - **Only with still-dependent closure evidence**, an already-set
     instability latch, unconfirmed HEAD, positive admission finding
     **or failed D47 Git-view probe** (including a publishing 6a
     refusal) withdraws
     all dependent evidence and sets/retains the sticky latch:
     clear the assessment (including every descendant disclosure), pending
     promotion, `explainedAdvisory`/R27 suffix, own explanations and their
     R28 warnings. Mark A3-dependent cached nested passes failed with
     `currentClean = false` and no disclosure. Also veto all cached
     `closureMemo` successes and all fresh A3 attempts for the rest of
     this run; a later top-level D does not bypass this by avoiding its
     E6 cache entry. Retaining cache data is permitted only behind this
     unconditional latch check.
   - **On that withdrawal only**, rewrite V7/V8/V10 as failed, not skipped, with R30 and
     `failed_at = snapshot-unstable`, also for an inherited-only
     dependency. For 6a this instability renderer wins: U16-43 specifies
     withdrawal of the whole assessment and promotion, **not** its Local
     renderer or unchanged-memo rule. With no pending dependent result at
     admission, the detecting D46 result instead keeps its specific R29
     as described above. No A3 disclosure or stale R27 text survives.
3. **Otherwise** attach own explanations (D52), retain the disclosed
   nested ones, then run Amendment 3's promotion and verdict as today.

**R30:** "verify aborted: %s; historical closure evidence supporting %s
(members: %s) is withdrawn; re-run tpatch verify %s with no concurrent
commits or history/selection changes". Use the first applicable detail:
- "captured HEAD <SHA> could not be confirmed" (the existing boolean
  gateway does not distinguish movement from a failed read);
- "unsupported repository selection observed (<names>, <context label>)"
  or "replace refs or grafts appeared (<mechanism>)" for a positive
  probe; a newly allocated context need not have changed;
- "historical closure revalidation probe failed (<probe>, <exit code or
  parse/filesystem error class>, <context label>)" for a failed probe;
- "historical closure context already invalidated (<first cause>)" when
  this publisher inherits an earlier **instability** observation, even if its
  own later probes are clean. Do not claim that
  refs appeared when they could not be inspected; never print raw
  selector values or injected configuration. Sorted provenance supplies
  the member names; the supporting target is the publishing report's slug.

**Why withdraw rather than keep (operator-confirmed 2026-11-29).** A3
turns a failure into a skip on the strength of other features' evidence,
classified against the captured `HEAD` and an admitted view. A moved
`HEAD` can add a second attestation of X, or change what is reachable, and
a new replace ref can change what every later reader sees. The report
would then describe a repository the run did not hold. This mirrors
Amendment 3, where promotion is unavailable after a `HEAD` move
(D21/D33, A3-T7).

**Remaining concurrency limitation.** Two probes are not a lock:
appearance-and-removal between them, or a change after the last probe,
can escape detection. Captured HEAD protects commit selection, not
replacement of commits, trees or blobs under the same OID strings.
HEAD A→B→A alone need not affect pinned reads; a transient object rewrite
can. D47's first probe now precedes capture, removing the specific lazy
probe gap, but a stable repository/config/object view is still a
precondition. No broader isolation or fsck is claimed.
In particular, the closing Equal does not resample caller metadata.
A continuing change after 6a is detected at the next reached 6a, if any.

The rule applies separately to nested verifies and every publishing
`--all` entry. A child withdrawn before return fails E6 normally; if a
change occurs after that child's successful finalize, the parent's own
transitive check withdraws the dependent result even with unchanged HEAD
and no top-level A3 explanation (A5-T60). Subsequent top-level D and different
targets sharing the capture cannot recover A3 after the observed event
(A5-T68). This is not a requirement to detect changes no probe observed.

### D55. Interactions and determinism

**Overlap and A1 promotion: additive disclosure (operator decision F3,
2026-11-29).** E1–E6 and Amendment 3's promotion (P1–P10) keep every
condition they have. A3 changes a nested verify only through that run's
own arbitration. A descendant whose own same-run verify passed only
because A3 explained one of its blocked members still satisfies E6, and
may then be the single explaining child that A1 promotes. The parent's
report must disclose this:
1. `overlapNestedVerify` (`verify_overlap.go:86-93`) gains a field
   `closure`. In the pass branch of `sameRunDescendantVerify`
   (`verify_overlap.go:609-614`), it is set to a deep copy of the nested
   report's `ClosureExplanations` and D54 provenance, including nested
   landing slices. The failure branches
   (`verify_overlap.go:603-608`) leave it empty. The value is memoized
   with the rest of the struct, per descendant slug.
2. `VerifyOverlapDescendant` (`verify_overlap.go:77-83`) gains
   `ClosureExplanations []VerifyClosureExplanation` with the tag
   `json:"closure_explanations,omitempty"`, after `detail`. In the E6
   loop (`verify_overlap.go:208-215`), a candidate whose nested verify
   passed has it set by deep copy from `nested.closure`, and latches
   `nested.closureEvidenceMembers` and context IDs in the consuming phase. Every
   `candidateOutputs` use
   then reports it: on failure, ordering, replay and success (the sole
   exception is D54's publishing-Local withdrawal, which strips it)
   (`verify_overlap.go:220`, `verify_overlap.go:229`,
   `verify_overlap.go:236`, `verify_overlap.go:247`). The JSON path is
   `overlap_assessment.descendants[i].closure_explanations`, under schema
   1.4.
3. When R27 is built (`verify_anchored.go:336-337`) for a descendant that
   carries explanations, R27 gains a suffix: "; %s's own same-run verify
   passed only because historical closure (ADR-013 Amendment 5)
   explained the drift of its hard parent(s) %s — see
   overlap_assessment.descendants[0].closure_explanations". The first `%s`
   is the child, and the list is its members in closure order. The R25
   and R26 remediations are unchanged; the field carries the disclosure
   there.

The disclosure is additive only:
- It weakens no other E6 condition, and no E1–E5, P1–P10, R25 or R26
  rule.
- Nested explanations are never merged into the parent's top-level
  `closure_explanations` or advisories, which describe only the parent's
  own arbitration.
- A descendant that A3 refuses fails E6 exactly as before, with today's
  `nestedFailureSuffix` detail (`verify_overlap.go:671-681`) and no
  `closure_explanations` field.
- Publication is conditional on D54's transitive revalidation. No
  descendant-only or cached dependency bypasses the parent's probe.
- Before accepting an A3-dependent nested pass, repeat **both** D48
  predicates over the consuming parent's envelope (a matching saved
  preflight suffices) **and** D48's alias step. **Rev-7 (R6-2,
  U16-15): AE7 is normative and supersedes the rest of this bullet.**
  Every E6-consumed nested pass in a report that publishes an own or
  inherited A3 explanation (A3 parent with an ordinary or A3 child,
  ordinary parent with an A3 child) requires the private execution
  records (AE4) of **both** actual executions, fresh or cached, to pass
  the consumer gate over each executed phase and the relevant envelope,
  including wider publisher and sibling envelopes. A saved Boolean, an
  equal OID or slug, or a later disk read never stands in for a missing
  phase. Rev-6 text, kept for history: its lexical stage, and
  its tree checks over D's publishing envelope in the tree object IDs
  D's admission recorded. D's recorded W1/W2 witness results from this
  run must be passes; the parent re-runs the witness only in a context
  it executes. Check D54's latch as well as the child's admission.
  A failed parent path admission makes that candidate fail E6 with the
  selected token (`non-ascii-path`, `non-canonical-path` or
  `path-alias-hazard`) and its quoted dependency, without disclosure
  or promotion, using AE8's consumer-veto detail (rev-7: a genuine
  child failure keeps today's `nestedFailureSuffix` detail only, and
  never carries the child's R29 text); do not convert the child's stored pass into an
  unqualified parent pass. A sticky context similarly makes cached E6
  A3-dependent passes unavailable (`context-invalidated`). Only observed
  instability withdraws a parent's still-dependent evidence at finalize;
  a child's ordinary fail-fast does not. It may prevent promotion via
  E6, but the parent's own valid A3 skip/disclosure stands. The child's
  standalone report, verdict and memo entry are never changed by a
  consumer veto.

Synthetic F at the composed tip: F's E6 candidate D now passes its own
same-run verify because D's arbitration explains `provider` (A5-E2). D's
entry discloses that, and A1 can promote with R27's suffix (A5-T3).

**Amendment 4.** D40 and D41 selection, and D42–D43 (R14, R14b and the
undetermined form), are unchanged. A3 runs only after D42 answers yes.

**Freshness.** X is not a closure member, so `ParentSnapshot` does not
record it. A later change to X's artifacts therefore does not mark T's
record stale until the next verify recomputes the explanation; this is
the same position as E6's descendant (D34). R28 states that the
explanation is not a verify of X.

**Determinism.**
- A3 reads no clock and uses no randomness.
- Every list is sorted, or in commit or closure order.
- For the same repository state, the JSON is byte-identical apart from the
  existing `verified_at` timestamp. Tests blank it, as
  `verify_anchor_selection_test.go:84` does (A5-T8).

**Changes outside the footprint** are not claimed as historical closure.
D48 nevertheless checks outside-F dependency names for both per-path
predicates and (rev-7) the alias step's lexical checks (c) and (e); the
tree and physical checks apply only to the execution set (D48 path sets).
T's own V7 replay and V8 at A judge every path T touches. X's other paths
enter step 6's compare to attribute C to X.

### D56. Implementation surface and parity

**Code (one slice):**
- `internal/workflow/verify_anchored.go`:
  - the trigger after `verify_anchored.go:740`;
  - `memberLandingDriftRemediation` returns its outcome and attestation
    set;
  - the drain, and `dynamicPhase.closureExplanations` initialized at
    `verify_anchored.go:539`;
  - R27's suffix at `verify_anchored.go:336-337`.
- New `internal/workflow/verify_closure_history.go`: the D47–D51 proof,
  selector/config/rewrite admission, the commit index, `closureMemo`
  keyed on (T, M, A), and `ctx.closureEvidence` with its exact-count
  prefilter; D48's inventory-only path-envelope admission.
- `internal/workflow/verify_landed.go`:
  - the constant `AdvisoryExplainedByRecordedLandings`, plus its
    closed-set comment at `verify_landed.go:98-113`;
  - R28–R30;
  - the `verifyRunContext` fields `pendingClosureExplanations`,
    `closureMemo`, the closure evidence memo, the gate result and the
    commit index; the sticky latch, per-allocation admission/context
    retention and close-time cleanup (allocation ownership, not directory
    handles); pre-capture admission for both modes after the floor check in
    `verify_landed.go:637-670`.
- `internal/workflow/verify.go`:
  - `verifySchemaVersion` becomes "1.4" (`verify.go:82`);
  - `VerifyClosureExplanation` and `VerifyClosureLanding`;
  - the `ClosureExplanations` field after `OverlapAssessment`
    (`verify.go:176`);
  - D54's transitive provenance and finalize, with the re-probe
    (`verify.go:346-355`), cached/fresh-proof invalidation and promotion
    cleanup; D48 preflight before classification; close the shared
    context at the single/aggregate entrypoint on every return.
- `internal/workflow/verify_overlap.go`:
  - `overlapNestedVerify.closure` and `closureEvidenceMembers`, with deep
    copies in the pass branch and at each consumption;
  - `VerifyOverlapDescendant.ClosureExplanations`, set in the E6 loop;
  - private assessment provenance on all post-E6 returns, carried into
    `foldAnchorC`'s phase before promotion;
  - save and restore of the new pending field in `runNestedVerify`,
    **never** the shared sticky latch; keep context IDs for all passes.
- `internal/gitutil/trailers.go`:
  - the shared `ApplyCached` and `DiffCachedQuiet` command-local Unicode
    flags (D49), affecting A3 and released overlap replay;
  - bytewise `WildmatchLiteral`, preserving invalid bytes (D49);
  - `runEvidenceGitStdin` and the `diff-tree --stdin` helper with its
    strict parser and Unicode flag;
  - name-only config/rewrite probes, never a different environment;
  - `RawBodyTrailerKeyCount`.

**Schema golden chain (review F4)** (`internal/cli/verify_overlap_golden_test.go`):
- Add `a3GoldenSchemaNew` (`"schema_version": "1.4"`) and
  `a3ExpectedVerifySchemaGolden`. It rewrites exactly the A1 output's
  `"1.3"` to `"1.4"`, and refuses any input that is not A1's output.
- `verifySchemaGoldenChain` (`internal/cli/verify_overlap_golden_test.go:50-58`)
  becomes ov → a1 → a3. Its six call sites do not change:
  - `internal/cli/prepare_pib_golden_test.go:1524`;
  - `internal/cli/recipe_authority_s4_golden_test.go:226`;
  - `internal/cli/recipe_authority_s5_golden_test.go:325`, `:532` and
    `:536`;
  - `internal/cli/recipe_authority_s2_golden_test.go:193`.

  The existing compatibility fixture has no A3 explanation and carries
  no `closure_explanations` key (`omitempty`), so its only golden delta
  is the version string. A3-success fixtures do carry the key.
- New `TestA3VerifyGoldenSchemaDeltaAndSensitivities`, which must fail
  under each of these mutations:
  - the bump is missing (the chain stops at a1);
  - the version is wrong ("1.5");
  - a `"closure_explanations": null` key is emitted;
  - the step is applied twice (already-applied input);
  - an input that skipped A1, still at "1.2", is accepted;
  - a non-verify fixture changes.
- Restructure `TestA1VerifyGoldenSchemaDeltaAndSensitivities`
  (`internal/cli/verify_overlap_golden_test.go:78-106`):
  - its final comparison (`internal/cli/verify_overlap_golden_test.go:84-87`)
    compares a3(a1(w2)) with the golden, because a1's own output is no
    longer the committed fixture;
  - its "wrong-version" mutation
    (`internal/cli/verify_overlap_golden_test.go:91`) rewrites "1.3" to
    "1.4", which becomes the correct value, and would leave the final
    report unchanged. It must instead rewrite the final "1.4" to "1.5";
  - "missing-bump" stays w2, and the already-applied and non-verify
    checks (`internal/cli/verify_overlap_golden_test.go:99-105`) keep
    testing the a1 adapter alone.
- `TestOVVerifyGoldenSchemaDeltaAndSensitivities`
  (`internal/cli/verify_overlap_golden_test.go:108-154`) composes through
  a3 in its final comparison
  (`internal/cli/verify_overlap_golden_test.go:129-132`), and its
  "assessment-key" mutation inserts after `a3GoldenSchemaNew` instead of
  `a1GoldenSchemaNew`
  (`internal/cli/verify_overlap_golden_test.go:136`).

**Release comparator host Git (U16-97; proposed 2026-12-07, ACCEPTED 2026-12-08 with rev-18 to rev-20 under U16-117).** A5-T118's
frozen v0.22.0 goldens (`internal/workflow/testdata/a5-comparator/`) were
recorded with Git 2.55.0. Both releases set `repository.git_version` to the
running Git's trimmed `git --version` output
(`internal/workflow/verify_landed.go:164`, `:654`, `:1695` at `7cb8389`;
`internal/gitutil/trailers.go:125-142`). This rule is the only exception to
U16-44's two transformations, and it applies to A5-T118 alone:

- **What changes.** Only the expected JSON, and in it only the string value
  of the single `repository.git_version` member. Its whole recorded value,
  `"git version 2.55.0"`, is replaced by the probe value, encoded by
  `encoding/json` as the product's encoder encodes a string. The
  replacement follows the schema lift and the clock blank.
- **Probe.** Before the recording shim is installed and before the
  candidate runs, with `A5_COMPARATOR_REAL_GIT` empty or unset, the test
  resolves `git` once on the unmodified `PATH` (`exec.LookPath`, then
  `filepath.Abs`). It executes that absolute path with the single argument
  `--version`. The value is that command's stdout with leading and trailing
  white space removed (`strings.TrimSpace`), which is how `ReadGitVersion`
  produces `Raw`. A start failure, non-zero exit or empty value fails the
  leaf. After the shim is installed, the leaf fails unless the shim's
  delegate (`A5_COMPARATOR_REAL_GIT`) is byte-equal to the probed path, so
  the probe and the candidate run Git from the same path.
- **Shape.** Keys are counted after JSON decoding, at any depth, so compact,
  escaped and duplicate spellings count. The golden must hold exactly one
  `git_version` member, at `repository`, valued exactly
  `"git version 2.55.0"`, and the textual replacement must match exactly
  once. After replacement the expected JSON holds exactly that one member,
  valued exactly the probe value. The candidate's JSON must likewise hold
  exactly one, at `repository`, equal to the probe value. The full JSON
  byte comparison stays authoritative.
- **Forbidden.**
  - editing the candidate's bytes beyond the existing clock blank;
  - touching any other member, the human report or the exit;
  - using a parsed, truncated, normalized or placeholder version;
  - taking the value from a probe made through or after the shim, from
    product code (`gitutil.ReadGitVersion`, `evidenceCmd`), or from the
    candidate's report;
  - letting a probe failure pass the leaf;
  - changing a release golden or `reference.json`.
- **Controls.** Each control below, applied alone, must turn
  `A5-T118/release/t96-sparse` red. Corpus-shape controls (GV03, GV06,
  GV07, GV12–GV14) re-seal that golden's `reference.json` SHA-256, so the
  integrity check does not mask them. Run them with a Git whose raw
  version is not `"git version 2.55.0"`; GV05 depends on that.
  GV01–GV07 are review `750e1102`'s V01–V07.
  - GV01: the product field is tagged `json:"-"`;
  - GV02: the product value is `ctx.version.Raw` plus a suffix;
  - GV03: the golden gets a duplicate canonical member;
  - GV04: the recording shim answers `--version` with another version;
  - GV05: the expected-side replacement is removed;
  - GV06: the golden member is renamed;
  - GV07: the golden gets a compact duplicate member (`"git_version":"…",`);
  - GV08: the probe is moved after the shim;
  - GV09: `PATH` changes between the probe and the shim, so `git` resolves
    to another path (another Git, or the same Git through another path);
  - GV10: the `git` first on `PATH` fails `--version`, or prints nothing;
  - GV11: `gitutil.ReadGitVersion`'s `Raw` gets a suffix;
  - GV12: the golden gets an escaped-spelling duplicate key
    (`"git\u005fversion"`);
  - GV13: the golden's recorded value is changed;
  - GV14: the golden member is moved out of `repository`.
- **Residual.** The probe runs with the test's environment and working
  directory, not the product's `evidenceEnv` and repository root;
  `git --version` prints a compiled-in string that depends on neither. Path equality is not byte
  identity, so a binary replaced at that path during the leaf goes
  undetected.

**Other tests:**
- new `internal/workflow/verify_closure_history_test.go` (A5-T*), plus
  gitutil tests for admission and byte-exact argv; structural guards run
  everywhere, Unicode behavior/sensitivity on macOS (A5-T55–A5-T57);
  all-platform byte/parser and invalid-byte plumbing coverage, both
  path predicates, context admission/lifetime, and local discard vs.
  invalidation (A5-T62–A5-T77);
- the schema pins at `internal/cli/verify_landed_cli_test.go:186-187`,
  `internal/workflow/verify_landed_grouph_test.go:291-299` and
  `internal/workflow/verify_test.go:485-486`;
- `TestACL114_ClosedVocabularies`
  (`internal/workflow/verify_landed_grouph_test.go:333-349`): its advisory
  map gains an eighth code. The `failed_at` count stays 13 and the
  evidence-state count stays 10.

**Docs:**
- `SPEC.md:362-365` (the 1.4 sentence), `SPEC.md:402` and `SPEC.md:647`,
  which name schema 1.3;
- a new A3 paragraph after `SPEC.md:416`, including D55's disclosure;
- `docs/prds/PRD-legacy-migration-adoption.md:549`, "current verify
  schema 1.3" (review F9);
- CHANGELOG at release, explicitly listing the released E-series
  Unicode path-filter **and lossless include-encoding** corrections as
  fixes to false passes **and false failures**, not just a new A3 feature.

**Execution and cleanup surface.** Private to verify except the additive
path-targeted gitutil gateway delegate, in the same slice:
- `verify_landed.go`: the execution-record type and the current-record
  pointer on `verifyRunContext` (AE4), dropped at context close.
- `verify_anchored.go`: run W1 before arbitration after allocation and
  initial admission, using the exact path returned by
  `ctx.createShadow` (`verify_anchored.go:496`); W2 after the snapshot
  (`verify_anchored.go:526`) and before target V10
  (`verify_anchored.go:548`); W3 after the nil reset
  (`verify_anchored.go:597`); AE6's branch handling, including the
  snapshot-error discard at `verify_anchored.go:526-537`. W2/W3 each
  reopen only after AE3's path/type/identity check, then check the
  handle against W1's saved handle-backed identity. Rev-9: W1 too makes
  a resolved pre-open path observation before `os.OpenRoot` and retains
  the equal handle tuple (AE3); a private platform file implements the
  identity observation (Unix `Stat_t`, Windows metadata handle). Rev-10:
  W1 adds the pre-read pathname recheck, and the Windows identity is
  `FileIdInfo` (AE3). Rev-11 acquires D47 ownership first, separately
  from W1, and carries the loss flag and immutable Git binding by
  allocation ID through each consuming finalize. The deferred own final prune is D47's captured-path
  finalizer (`ctx.pruneShadowAt` with the additive exported
  path-targeted gitutil helper that reuses the unchanged
  `pruneShadowPath`), recording the private cleanup-owner outcome
  instead of `_ =`, with released public results. Each phase closes
  its handles on success/error/panic before any next operation; owner
  cleanup is ordered after close on every early return and nested unwind.
  AE6's first-skip failure snapshot is separate from pending output.
  The shared
  `snapshotShadowTree`, `resetShadowToTree` and `CreateShadowEnv` are
  unchanged.
- `verify_overlap.go`: save/restore of the record pointer in
  `runNestedVerify` (`verify_overlap.go:623-639`), the deep copy into the
  memo's pass branch (`verify_overlap.go:609-614`), and the consumer gate
  before E6 consumption and in `foldAnchorC`'s promotion.
- A new private observer interface (production: phase-scoped `os.Root`)
  so tests can inject classes, errors, root replacement and read/close
  ordering. Records never own a live directory handle. T123 must use
  the real implementation, not this injected seam. Rev-9: the observer
  supplies raw identity inputs per W phase (the real comparator
  determines equal, changed, lost or unavailable), and a private cleanup-owner seam
  (production, rev-10: the captured-path gateway `ctx.pruneShadowAt`,
  never `ctx.pruneShadow`) injects a final-prune error; the
  prior-prune fault is injected at the `ctx.createShadow` gateway as the
  `shadow: prune prior: …` error `CreateShadowEnv` returns
  (`gitutil/shadow.go:72-74`), never by changing `CreateShadowEnv`.
- **Raw-metadata seam (rev-11, U16-36).** A private `rootMeta` supplies
  raw syscall/stdlib results to shared code, not precomputed Equal,
  Local or Latch verdicts. The fake replaces the raw wrappers; it
  cannot observe instructions inside a wrapper it replaces. Methods:
  - `pathOpen`/`pathLstat`;
  - `classify` (Unix mode bits; Windows legacy information call);
  - `fileID` (Unix `Stat_t`; Windows `FileIdInfo`);
  - `openRoot`;
  - `rootDotOpen`/`rootStat`;
  - `closeObject` (rev-20: renamed from `close` in `02444d89`; the raw
    call, its errors and the trace label `close` are unchanged).

  The production adapters (one Unix file, one Windows file) are thin
  wrappers that make exactly the authorized calls and return raw results
  and errors. Tuple construction, comparison, ordering and the AE3 root
  outcome table live **above** the seam in shared code that runs
  unchanged under test. Tests inject raw results (errors, zero or
  0xFF IDs, equal legacy fields with different `FileIdInfo`) and record
  the raw call trace.
- **Positive adapter guard.** On every OS parse the real Unix and Windows
  adapter files with `go/parser`, regardless of active build tags. Resolve
  imports, receivers, local constants/aliases and argument provenance;
  verify the required operations **and operands on the success and error
  paths**, not a list of names somewhere in a file. Fail closed on an
  unknown call, branch that bypasses a check, replacement source or
  unaccounted handle. Unix requires `os.Lstat(path)` and `Root.Stat(".")`,
  mode/`Sys().(*syscall.Stat_t)` from the same observation, full Dev/Ino.
  Windows requires the AE3 `CreateFile` operands (including `0x80`,
  share R|W|D, nil security, `OPEN_EXISTING`, both flags and zero template);
  legacy attributes classify only; `Find` success before `Call`, same
  handle, class `0x12`, pointer to the 24-byte buffer, size 24, BOOL result
  (not last-error) and the full volume64/ID128 in the returned raw data.
  Require nonzero/non-all-FF validation before the shared tuple builder
  can authorize equality (follow the raw result into that named builder).
  Check `os.OpenRoot`, root-relative `Open(".")`, provenance of its
  `*os.File`/`Fd`, matching single `File.Close` versus `CloseHandle` on
  a separately owned path handle, and `Root.Close`. Reject path-derived
  `os.SameFile`, lazy `FileInfo` comparison, alternative stat calls,
  legacy index fallback or a file-owned `Fd` passed to `CloseHandle`.
  Allow only the specified stdlib/Win32 binding, its named wrappers and
  necessary scaffolding: `syscall.UTF16PtrFromString(path)` with error
  checked; `syscall.Handle(f.Fd())`, `unsafe.Pointer(&info)`, `uintptr`
  on ABI arguments, and `unsafe.Sizeof(info)` for the pinned size.
  Distinguish such **type conversions** from function calls by resolving
  the identifier/type; do not allow arbitrary calls disguised as conversions.
  Ordinary field selections, mode/`Sys` access, comparisons, checked type
  assertions and array literals for the sentinels are not metadata sources.
- **Mutation oracles (proposed production function names, also T137).**

  | Mutation | Exact function / side | Required red leaf and why |
  |---|---|---|
  | m1: form a Windows tuple from legacy volume/index instead of the Ex result | `a3TupleFromRaw`, shared, above `rootMeta` | T132 supplies equal legacy but distinct Ex IDs; real builder must return different tuples. |
  | m2: substitute a lazy, post-open path re-observation for the saved pre-open operand | `a3CheckOpenedRoot`, shared comparison, above seam | T127 swaps A→B at open. Extra path read and/or acceptance of B makes its real comparison trace red. A literal `os.SameFile` in an adapter is separately forbidden by the guard. |
  | m3: omit W1's pre-read recheck | `a3CaptureW1`, shared ordering, above seam | T135's first dependency read would precede the required comparison. |
  | m4: resolve owner-to-newest instead of dispatching the frozen path | `(*verifyRunContext).pruneShadowAt`, shared gateway, above gitutil delegate | Real T136(ii) selects B rather than A. |
  | m5: close a dot file with `CloseHandle(f.Fd())` (with handle conversion) | `windowsRootMeta.closeDot`, **inside real Windows adapter**, below seam | T137 positive close-owner/operand guard. No fake close trace is evidence of this instruction. |
  | m6: omit `FILE_FLAG_OPEN_REPARSE_POINT` | `windowsRootMeta.pathOpen`, **inside real Windows adapter**, below seam | T137 positive `CreateFile` flag/operand guard fails, even on a host without links. |
  | m7 (rev-12, U16-41): perform a step-6 registration read (`commondir` or `gitdir`) after the last Equal | `a3BindContext`, shared bracket ordering, above seam | T141(g)'s real operation trace has a registration read after the closing observation, and T141(e′)'s foreign `commondir` restored after the last Equal is accepted (rev-13, U16-48). Static T141(e) and (f) remain independent controls. |
  | m8 (rev-13, U16-47): skip the entry stage, or compare names after case folding or Unicode normalization | `a3SpellingPreflight`, shared preflight, above seam | T142(a′)'s injected case and normalization inputs admit, and T142(c)'s real case alias reaches step 5 and latches (receipt `not-owned`). |
  | m9 (U16-51/U16-61): skip only the uncleaned comparison at establishment | `a3EstablishRootCommon`, shared preflight, above seam | T142(b′) foreign reaches the first Equal instead of refusing locally before the bracket. Steps 5/6 accept the candidate; **intact 6a** refuses and latches root instability, no binding stored or published. The expected zero bracket observations and clear latch are red. Healthy b′ instead reaches step 5 first: affirmative loss, `not-owned`. Do not mutate 6a with m9. |
  | m10 (rev-15, U16-57; oracle U16-67): omit step 6a's root-common freshness check, or replace it by the positive establishment result | `a3BindContext`, shared bracket ordering, above seam | A5-T144, first bracket divergence only, after a genuine positive establishment: in (a) the between-allocation transition and (b) its same-bytes variant, B's admission bracket proceeds past 6a to the closing Equal and stores B's binding against `main`'s foreign registration; in (c) the retained publishing bracket proceeds past 6a to its step-8 byte comparison. Each is red because the expected trace stops at 6a with root instability. No public R25/R27/R28 symptom is part of m10's oracle; (c)'s public outcome is asserted by its mandatory renderer test on the unmutated path. Do not mutate establishment with m10. |

  T136 and T138 additionally run the real wrappers positively on each
  native OS. The parser cannot stand in for any behavioral leaf.

**Native Windows evidence (R6-9/R7-3, U16-17/U16-19; future CI step, not edited
now).** The implementing change adds one **blocking** step to the
existing `windows-latest` matrix job of `.github/workflows/ci.yml`,
beside and modeled on the GH #16 native step: no new job, service,
runner or allowed-failure entry. The GH #17 allowed-failure full suite
changes only by an exact `-skip '^TestA5Windows$'` (rev-21, U16-118).
That top-level test already runs in this blocking step; on hosted
Windows its second run kept the inventory from finishing within its
40-minute package timeout. The skip excludes no other test, the
command is otherwise unchanged, and the step stays allowed to fail.
- It runs one anchored selector, `go test -count=1 -v -run
  '^TestA5Windows' ./internal/workflow`, where `TestA5Windows` is a
  single top-level test whose subtests are the deterministic A3 leaves
  listed in a checked-in manifest
  (`internal/workflow/testdata/a5-windows-leaves.txt`).
- The step fails unless every manifest leaf prints `--- PASS:` exactly
  once, no manifest leaf prints `--- SKIP:` or `--- FAIL:`, the leaf
  count equals the manifest count, and the package exits 0. A source
  scan, the absence of `t.Skip` calls or a pass of the allowed-failure
  suite is not evidence.
- The manifest lists, at least: lexical rows (A5-T85, A5-T93 globs),
  sibling rows (A5-T78 helper variants, A5-T84, A5-T112, A5-T113), (d)
  rows (A5-T86), collision rows (A5-T83 without its probe-gated real
  replay), injected-observer and real-Git rows (A5-T87, A5-T96–A5-T111,
  partitioned below),
  diagnostics, determinism and caches (A5-T89, A5-T91, A5-T114–A5-T116),
  cost (A5-T90, A5-T117), clean controls (A5-T81, A5-T82, A5-T95's
  comparator, A5-T118), phase lifecycle (A5-T122–A5-T124), B2's own
  member failure (A5-T125), rev-9's W1 identity, cleanup-owner and
  comparator leaves (A5-T126–A5-T131), rev-10's identity-capability,
  outcome-table, recheck, stale-finalizer, adapter-guard and native
  identity leaves (A5-T132–A5-T138), rev-11 ownership decisions (A5-T139),
  real prior-prune interleaving (A5-T140), and all admission and
  cached-consumer binding variants (A5-T141), rev-12–rev-14
  caller-spelling leaves (A5-T142: injected (a), (a′) and real
  canonical controls (d); real (b′)) and publishing-Local report goldens
  (A5-T143), rev-15 root-common freshness and framing leaves
  (A5-T144), plus mutation rows
  (A5-T92, A5-T120).
- **Mandatory on every OS:** injected root-loss, directory replacement,
  initial non-link/non-reparse admission and confinement leaves in
  A5-T98/A5-T101/A5-T124, and the injected W1 identity, prune-fault and
  triggered-comparator leaves A5-T126–A5-T131. Rev-10: the injected
  A5-T132–A5-T135 leaves and the A5-T137 source guard are also
  mandatory. Real sparse/Git/no-link controls remain
  mandatory. A5-T122's **real between-phase ordinary-directory removal
  and replacement**, and A5-T123's **real handle-release positives**
  (own cleanup, then separately same-owner allocation after a finished
  phase), are also required native leaves, including on Windows.
  Rev-10 adds two required real leaves on every OS, including native
  Windows: A5-T136's stale-finalizer control (real Git, real
  same-owner allocations) and A5-T138's native identity positive (real
  adapters, Equal across W1–W3 on the CI volume). A failing call there
  FAILs and never SKIPs. Rev-11 extends the required native T122/T136
  through cleanup; T140 is also real Git/native. T139's injected outcomes
  and T141's real registered-context/discovery and injected local/query
  error controls are mandatory on each OS, including `windows-latest`.
  They need no symlink/junction privilege or case-insensitivity probe
  and cannot skip or substitute an injected observer. Rev-12: T141's
  (e)–(g) registration and read-order cases, T142's injected spelling
  case and T143's goldens are mandatory on each OS. T142's real alias
  case is required where the platform provides one without privilege
  (macOS `/var` → `/private/var`; a test-created directory symlink above
  the root on Linux) and is optional on Windows. Rev-13: T142(a′) and
  (d) are mandatory on each OS. T142(c)'s real case alias is required
  in the hosted macOS step (default case-insensitive APFS), optional on
  Windows, and on Linux runs only where a case-folding directory exists,
  otherwise it skips with a recorded reason. Rev-14: T142(b′), both
  variants with real Git and a test-created directory symlink inside
  the caller's metadata, is required on macOS and Linux and optional on
  Windows (symlink privilege). `a3VolumeKind`'s unit test and T142(a′)
  are mandatory on every OS; T142(a″), its agreement with
  `filepath.VolumeName`, is a required native Windows leaf. T142(d)'s
  NFD positive is asserted at the CI Git version, not at the 2.36 floor.
  Rev-15: A5-T144(a)–(c), with real Git and a test-created directory
  symlink in the caller's metadata, are required on macOS and Linux and
  optional on Windows (symlink privilege); T144(d) and (e) are mandatory
  on every OS; (d)'s Git-written relative gitfile
  (`worktree.useRelativePaths`) runs only where the CI Git supports it,
  and its hand-written relative gitfile is the floor-compatible control.
  Rev-16: T144(e)'s parser negatives and (f)–(k) are mandatory on every
  OS through the specified real or injected paths. The additional native
  Windows operand check in (g) needs no symlink privilege. The (c)
  renderer assertion also runs on every OS with the 6a observation
  injected through the reader, independent of the real symlink variant.
- **Optional physical evidence only:** A5-T88's volume-alias evidence,
  and the real symlink/junction variants of A5-T97/A5-T98/A5-T101,
  are assigned to A5-T121. Probe the actual filesystem/creation
  capability and log the result; they may skip only in the separate
  optional manifest section. No optional leaf counts as a required
  PASS, and no removal/replacement or handle-release positive may be
  moved into this section.
- The same change updates the CI parsers without weakening them:
  AVP-175's exact-package pin for the GH #16 step, the S7 timeout and
  platform guards (`internal/cli/prepare_s7_ci_timeout_guard_test.go`,
  `internal/cli/prepare_s7_platform_guard_test.go`), the S8 selector
  guard (`internal/cli/operation_candidate_s8_test.go`) and the
  wave-close shard partition. Each must still fail on the mutations it
  fails today, and a new guard must fail if the A5 step is removed, made
  non-blocking, loses its manifest check, skips a required leaf, or
  replaces a required native T122/T123/T136/T138/T140 or real T141 leaf with an
  injected/optional one.
- Ubuntu and macOS run the same `TestA5Windows` leaves in their
  existing blocking package shards; the name records the Windows gate,
  not a GOOS restriction. Release requires this step to have passed on
  the exact release candidate. Fixture and plumbing runs on this Mac are
  not Windows evidence.

**Skill assets: none.** `assets/` contains no verify advisory or
`failed_at` vocabulary. A search for `parent-landing-drift`,
`unattributed-materialized` and `explained-by-descendant` found no match,
so `assets/assets_test.go` is unaffected.

### D57. Non-goals and follow-ups

**Non-goals:**
- No new trailer key, no new writer of the four attestation trailers, and
  no artifact, ledger entry, sidecar or acknowledgement written by verify
  (M1, M2, M5).
- No permutation search, and no bisection: R is the actual first-parent
  order, one batched `diff-tree` finds the touching commits, and one
  commit is checked against one X.
- No backfill of trailers, generations or edges, and no schema migration.
- No A2 (chains at the current anchor), no forward-mode A3, no nested
  verify of X, and no duplicate-equivalent X.
- No proof over replaced or grafted history, and no partial view that
  switches replacement off for A3 alone (D47).
- No A3 proof under inherited repository selectors; no #30 shadow-index
  repair, environment scrubbing, or general verify Unicode overhaul.
  The shared-helper correction in D49 is the bounded exception, with
  deferred path-argv sites explicitly listed there.
- No A3-assisted verdict with a non-ASCII or non-canonical dependency path (D48), and no
  shared D18 identity or V10 byte-exact lookup change.
- No member patch that renames, copies or carries binary content, no
  `A`/`D`/`T`/mode/symlink/gitlink change or file-to-directory change in
  range, no merge in range, and no recipe cross-check.
- No walk past a shallow boundary. A shallow clone is otherwise attempted
  (D47).
- No claim that A3 makes the downstream stack verify (A5-T10).
- Rev-7: no change to sparse mode, the caller's index, shared replay,
  `snapshotShadowTree`, `resetShadowToTree` or its cleanup, and no
  stronger cleanup of nested repositories; W3 only refuses A3's claim.
  No physical observation of tree-only proxies, no byte, filter, EOL or
  on-disk-spelling proof, no GOOS- or `core.ignorecase`-based branch,
  and no CI edit in this revision (D56 specifies the future step).

**v0.23.1 follow-ups.** These are future work, named so that v0.23.0 does
not design them:
- user-adjustable bounds; v0.23.0 fixes 1024, 512, 32 and 512;
- an opt-in `upstream_merged` explaining feature, with the same exact
  evidence and full proof, reported distinctly.

## Amendment 5 — tests (PRD §9, mutation-sensitive)

**How fixtures are built.** Fixtures are built in Go through the normal
producers (`record`, `land`), as the existing landed tests are. Trailers
and metadata are never written by hand, with these exceptions, whose
point is a forged or edited input:
- A5-T15, A5-T16, A5-T20, A5-T36 and A5-T37 forge or edit an input;
- A5-T45–A5-T47 use `git replace` and grafts directly;
- A5-T44 and the A5-T31 unit tests use a Git shim or a synthetic commit
  index.
- A5-T51–A5-T54 explicitly isolate otherwise preempted defensive paths;
  A5-T55–A5-T57 build byte-exact trees with `mktree -z`, not filesystem
  filename round-trips. A5-T58–A5-T60 use isolated environments/shims.
- A5-T78–A5-T95 build alias trees with `mktree -z` and adversarial
  recipe/patch metadata, as the rev-5 review's fixtures do. Real
  filesystem assertions are gated by a runtime case-sensitivity probe
  (create a file, `Lstat` another spelling) whose result is logged, and
  never by GOOS. Every deterministic refusal (lexical, tree, injected
  filesystem witness) must pass without skip on the ubuntu, macos and
  windows CI jobs; on windows through D56's future blocking per-leaf
  manifest step (rev-7, R6-9).
- Test rows specify their own fixture. Deterministic identity faults
  feed raw metadata to real shared logic; T129/T130 fault the final/prior
  prune separately. T137 is a source/operand guard, not an injected
  observation. T122/T123/T136/T138/T140 use real directories, Git and
  native handles where specified; T141 separates real Git discovery from
  injected error leaves. Real sparse and nested-repository controls also
  remain mandatory. Only the volume-alias and real link/junction variants
  in T121 are optional; D56's manifest owns the exact partition.

The limits are package constants, and each bound test exercises the limit
and one past it. A5-T1–A5-T9 and A5-T14 also run under `verify --all`;
compare closure results for unchanged eligible M (A5-T12), not every
pre-existing report field.

**Positives.**

| # | Fixture | Expected | Mutation that must fail it | Decision |
|---|---|---|---|---|
| A5-T1 | A5-E1: synthetic F at its own landing | Exit 0. V7 and V8 historical pass. One `explained-by-recorded-landings` advisory naming `provider`, L and `upgrade@C`. `closure_explanations` = [{provider, L, 3, [{upgrade, C}]}]. The persisted record passes and carries no member data. | A3 disabled (exit 2 `parent-landing-drift`); advisory omitted; field omitted; M replayed rather than skipped | D46, D52 |
| A5-T2 | A5-E2: D at the tip | Exit 0, one explanation, `commits_walked` 4 | Walk stops at the first touching commit | D47 |
| A5-T3 | Synthetic F at the composed tip D (review F3) | Exit 0. V8 current `explained-by-descendant` naming D, with R27's A3 suffix. `overlap_assessment.descendants[0].closure_explanations` equals D's own single-run `closure_explanations`. F's top-level `closure_explanations` and advisories hold only F's own arbitration. | A3 disabled inside nested runs; nested pending state not restored; disclosure omitted from the descendant entry or from R27; nested explanations merged into F's top level | D52, D55 |
| A5-T4 | The last explaining landing is A itself (the A5-E6 shape) | Pass | R excludes A | D47 |
| A5-T5 | Two ordered landings X1 then X2 rewrite the same footprint line | Pass; landings listed X1 then X2 | X2 proven against L's tree instead of its parent P; landings listed newest first | D50, D51 |
| A5-T6 | X has no hard-edge path to M (the A5-E8 shape) | Pass | A hard-edge requirement added | D50 |
| A5-T7 | A5-E3: disjoint control | Exit 0. No advisory, no field, no `diff-tree`. Only once-per-context pre-capture admission, no publication re-probe without closure evidence. | Walk/replay on a clean ladder; repeated initial admission | D46, D47 |
| A5-T8 | The same state verified twice | Byte-identical JSON with `verified_at` blanked; no write to the tree, index, `.tpatch/`, refs or worktrees | Map-order iteration; a timestamp in any A3 field | D55 |
| A5-T9 | Two blocked members, both explained (the A5-E5 shape) | Two entries in closure order; two advisories | Stopping after the first explained member | D46, D52 |
| A5-T10 | Downstream pin (manual acceptance, outside `go test`): the built binary runs `verify --no-write --json` on `bin/gh25-downstream-20261129/src` for both targets | No `parent-landing-drift`. Fusion: provider [sdk-upgrade@`ee46bfa3`, idle@`28236c81`] and packaging-replay [sdk-upgrade@`ee46bfa3`, libatomic@`1679f8dc`]. Client: the four members of A5-E6. The exit code is **not** asserted: v0.22.0 never reached T's own checks, and the client already reports `unexplained-content-loss` at its current anchor, which A3 does not change. Record the verbatim reports, confirm that upgrading the binary alone removes the historical `parent-landing-drift` with no repository change, and confirm `src/` is unchanged. | — | D52, D57 |
| A5-T11 | Shallow clone (`git clone --depth` over `file://`) whose boundary is below L, with L to A present | Exit 0 as A5-T1, `repository.shallow` true, R28 carries the shallow suffix | Refusing every shallow repository (rev-1); suffix omitted | D47, D52 |
| A5-T12 | `--all` order/X-evidence isolation (F2/N5): compare the new closure results on T1/T3/T9/T14 with unchanged eligible M, with X before/after T. Unit tests seed X's mutable memo with a terminal state; separately seed M's. Mutate a returned nested landing slice. | X mutation does not change the closure result; a later fresh copy is intact. M terminal still preempts A3 exactly as released (no walk or R29); no universal whole-report equality promise. | X read from mutable memo; shallow copy of landings; terminal M rescued by A3 | D50, D51 |
| A5-T13 | Memo key (review F2), as a unit test: the same (M, A) is proved for a target T = X and for a target T′ ≠ X on one context, in both orders | T = X gives `self-landing`, T′ is explained, and each result equals a fresh context's result | `closureMemo` keyed on (M, A); a cached result mutated by a caller | D51 |
| A5-T14 | A recorded X modifies M's footprint line back to its pre-M content (an undo by modification, not a deletion) | Pass; R28 names X | X required to preserve M's content; undo treated as a delete | D50 |

**Negatives.** Each expects exit 2, `failed_at` `parent-landing-drift`
with parent M, R14 + R29 with the named token, no
`explained-by-recorded-landings` advisory and no `closure_explanations`,
unless the row says otherwise.

| # | Fixture | Expected | Mutation that must fail it | Decision |
|---|---|---|---|---|
| A5-T15 | Forged trailer: C names `upgrade` with a wrong Patch-SHA | `explaining-evidence` | Trusting the trailer value without classification | D50.3 |
| A5-T16 | C carries `upgrade`'s correct trailers (its only landing) but changes the footprint line differently | `unexplained-commit` | Step 6 skipped (trusting `exact`) | D50.6 |
| A5-T17 | X's `post-apply.patch` removed after landing | `explaining-evidence` | Absent artifacts not checked | D50.3 |
| A5-T18 | X's patch re-recorded with different bytes, not re-landed (stale) | `explaining-evidence` | Accepting `stale` | D50.3 |
| A5-T19 | X re-recorded and re-landed later at C′ ≠ C; C keeps the old trailer block (non-matching digests, review F7) | `explaining-evidence`, naming attestation C′ | Accepting `AttestationCommit ≠ C` | D50.3 |
| A5-T20 | X's latest generation does not bind its current patch; separately, a legacy X with no ledger; separately, an unreadable ledger | `explaining-generation` | Step 5 removed | D50.5 |
| A5-T21 | X `rejected`; X `unapplied`; X `upstream_merged`; X in an in-progress state | `explaining-state`, naming the state | State check removed; `upstream_merged` accepted | D50.4 |
| A5-T22 | X has two visible matching attestations with identical bytes | `explaining-evidence` at the matching-count prefilter, no D18 identity `git diff` issued | `Landed()` used instead of exact-only admission; prefilter bypassed and identity path-argv used | D50.3 |
| A5-T23 | A recorded X makes the ladder block; separately, an unrecorded edit U1 of another footprint line, then an unrecorded revert U2 (net no change) | `unexplained-commit` at U1 | An end-state-only proof; skipping commits whose net effect cancels | D49, D50 |
| A5-T24 | Unrecorded mode-only change (100644→100755) on a footprint path | `unsupported-footprint-change` | Checking status only | D49 |
| A5-T25 | X's landing commit also edits a footprint line that X's patch does not contain | `unexplained-commit` at that commit | A compare restricted to X's paths; footprint-only `--include` | D50.6 |
| A5-T26 | X's exact landing lies before L, and an untrailed copy of its change lies in R | `unexplained-commit` at the copy | Searching attestations anywhere instead of walking | D47, D50 |
| A5-T27 | A cherry-pick without trailers of X's landing in R, while X's real landing is on another branch | `unexplained-commit` | Matching by patch identity rather than trailer | D50 |
| A5-T28 | X's patch applies to P only with reduced context (`(0/0)` or `-C`) | `unexplained-commit` | Ladder step 2 or `-C0` used in step 6 | D50.6 |
| A5-T29 | A recorded X renames a footprint path; separately, one deletes it; separately, one replaces footprint file `a/b` with a directory containing `a/b/c` (review F8) | `unsupported-footprint-change`; the third detail says "became a directory" | `--find-renames`; allowing `D`; child paths read as `query-failed` or ignored | D49 |
| A5-T30 | A merge commit in R; separately, L reachable only through a merge's second parent | `merge-in-range` | Following all parents; skipping merges | D47 |
| A5-T31 | Shallow boundary. Unit tests on a synthetic commit index: a walked commit in `ShallowBoundary`; a zero-parent walked commit with `Shallow` true; the same with `Shallow` false. Integration: a clone whose depth cuts between L and A. | `shallow-boundary`, `shallow-boundary`, `not-first-parent`. In the integration fixture, today's result is unchanged and A3 is not entered (no `diff-tree`, no R29). | Boundary check removed; a zero-parent commit read as a root in a shallow clone | D47 |
| A5-T32 | Partial clone missing a blob of P (step 6), and separately a blob of L (start) | `object-missing` | Missing object read as unexplained or clean | D50, D51 |
| A5-T33 | R has 1,025 commits; control has 1,024, with L excluded and A included. Each has exactly one proven touching X landing after L; all remaining commits are non-touching. | `walk-bound` at 1,025; control passes with `commits_walked = 1024`, one explanation/warning | Bound off by one or counting only non-touching commits | D47 |
| A5-T34 | Member patch with 513 paths; control with 512 | `footprint-bound`; the control passes | As above | D48 |
| A5-T35 | 33 touching commits, all explainable; control with 32 | `landings-bound`; the control passes | As above | D49 |
| A5-T36 | C has two `Tpatch-Feature` values; separately, one parsed value plus a second raw unparsed line | `multiple-attestations` | Counting parsed values only | D50.1 |
| A5-T37 | A commit in R carries M's slug with non-matching digests (review F7); separately, an earlier landing of T | `self-landing` | Step 2 removed (the token changes) | D50.2 |
| A5-T38 | M's patch does not reverse-apply cleanly at L (context drift at its own landing); separately, L = A | `start-not-clean` | Start check skipped, or ladder step 2 accepted | D51 |
| A5-T39 | M's patch renames a file; separately, it carries a binary stanza | `unsupported-member-patch` | Member patch not checked | D48 |
| A5-T40 | Ancestry query fails (Git shim); M's landing not in A's history; T in forward mode | R14b-undetermined, R14b and R14 respectively, no R29/walk/`diff-tree`; pre-capture admission and Git-free lexical/phase capture run in any floor-eligible execution, including forward. D46 never consumes the forward allocation. | A3 entered outside the trigger; gating capture on landed mode | D46–D48 |
| A5-T41 | `HEAD` moves after arbitration (Git shim: the test binary copied to `git`/`git.exe` first on `PATH`, shared with released `TestOverlapDroppedWhenHeadMoves`; no shell, so it runs on Windows) | V7/V8/V10 failed with R30 ("captured HEAD ... could not be confirmed"), `failed_at` `snapshot-unstable`, no advisory or field | Attaching before the `HEAD` check | D54 |
| A5-T42 | During the run, X's status changes to `rejected`; separately, X's `patch-generations.json` changes | R20, `snapshot-unstable`, no field | Explanation kept | D54 |
| A5-T43 | The first member is explained, the second refused; also `--all` with that entry followed by a clean entry | No advisory and no field in the failing entry; the clean entry carries no foreign explanation | Explanations held in `pendingAdvisories`; not drained on fail-fast | D52, D37 |
| A5-T44 | `diff-tree` shim: malformed output, an abbreviated object name, an out-of-order or repeated header, a header with no record, a path outside F, exit 128, an exec failure (including an over-long argument list); unit tests for `RawBodyTrailerKeyCount` and for the walk (root reached; commit missing from the index) | `query-failed` / `not-first-parent`; a missing-object stderr gives `object-missing` | Unparsable output read as empty gives the wrong refusal (`footprint-unchanged`), not success; parent re-read instead of R | D47, D49 |
| A5-T45 | The reviewer's repro (review F1): an unrecorded edit U on M's path between L and the explaining landing, hidden by `git replace --graft <X's landing> L` | `replaced-history`, naming `refs/replace/`; no `diff-tree` spawned | Rewrite gate removed (rev-1 skipped M); the hardened environment used for `diff-tree` | D47 |
| A5-T46 | A replace ref for a blob, and one for a tree, of a commit in R; separately, a replace ref present while `core.useReplaceRefs=false` is configured | `replaced-history` in every case | Probing commits only; trusting the configuration switch | D47 |
| A5-T47 | `GIT_REPLACE_REF_BASE` set to an empty namespace; a `GIT_GRAFT_FILE`; an `info/grafts` file; separately, a replace ref created after arbitration (Git shim) | `replaced-history` for the first three. For the last, R30 ("replace refs or grafts appeared"), `snapshot-unstable`, and no field | Environment variables not probed; no finalize re-probe | D47, D54 |
| A5-T48 | The ladder blocks at A, the start is clean at L, and no commit in R changes F: M deletes `a/b` and a later recorded commit adds a file `a` (a ladder shim if Git does not block in that shape) | `footprint-unchanged`, naming L and A | An empty touching set read as explained (rev-1) | D49 |
| A5-T49 | F at the composed tip where D's own A3 refuses (D's X has an unrecorded extra footprint change), as an F3 negative | F's E6 names D with today's `nestedFailureSuffix` detail; no `closure_explanations` on any descendant entry; no promotion | Disclosure-accept extended to refused descendants; the field set from a failed nested run | D55 |

**Infrastructure.**

| # | Fixture | Expected | Mutation that must fail it | Decision |
|---|---|---|---|---|
| A5-T50 | Schema golden chain (review F4): `TestA3VerifyGoldenSchemaDeltaAndSensitivities`, the restructured A1 and OV tests, the schema pins and `TestACL114` | The chain ends at "1.4"; every listed sensitivity fails as D56 lists; the advisory map has 8 codes | Each D56 mutation | D56 |

**Rev-3 additions.** A token-only helper assertion means a unit-level
refusal; when exercised through the report path it means exit 2,
`parent-landing-drift`, that R29 token and no A3 advisory/field, unless
the row specifies another outcome. Do not demand an unreachable native
exit when an earlier released check preempts the defensive branch.

| # | Fixture | Expected | Mutation that must fail it | Decision |
|---|---|---|---|---|
| A5-T51 | X patch parser failure; X footprint 513 paths vs 512, one touching F and the rest disjoint. Parsing failure is a direct patch-admission unit fixture (moved before evidence in rev-4); bound control uses current-generation exact X. | `explaining-patch` for parse/513; 512 fully composes and passes | Parser/bound removed; off-by-one | D50 |
| A5-T52 | D50 cardinality helper: zero parsed `Tpatch-Feature` values, exactly one raw matching-key line. Unit-only raw/trailer boundary, not a request to bypass a prior malformed-member check. | `explaining-evidence` before any X proof | Accepting parsed=0/raw=1 as untrailed or qualified | D50 |
| A5-T53 | Footprint helper: empty F; normalization parse failure; a copy effect. Unit-only where D46 or strict parsing would otherwise preempt it. | `unsupported-member-patch` for each; no index work | Empty accepted; normalization/copy check removed | D48 |
| A5-T54 | Raw records adding an F path, changing its type, changing a symlink target (120000→120000), changing a gitlink (160000→160000). Valid strict output fixtures; type/add controls may need a direct touch-classifier fixture. | `unsupported-footprint-change`, commit/path/modes retained | Accepting all `M`, ignoring gitlinks, or permitting A/T | D49 |
| A5-T55 | A5-E13: byte-exact NFD tree; a proven recorded landing C really changes an ASCII path **in F**, then A makes an unrecorded NFD-only F edit. Exact applied/current-generation X. Plumbing-built trees; separately invoke the inner walk/query helper without D48 admission to exercise Unicode filtering. | Public A3 refuses `non-ascii-path` (rev-4). The helper-only variant refuses `unexplained-commit` at A, not C; on macOS, removing the query flag hides A and falsely explains because C keeps the touching set nonempty. Do not claim the helper bypass is a supported A3 path | Missing query flag must fail inner-helper sensitivity, not be masked by ASCII or empty-touch admission; NFC normalization | D48, D49 |
| A5-T56 | Independent `DiffCachedQuiet` NFD-only mismatch; `ApplyCached --include=NFD` applies the actual NFD hunk. Two-way NFD/NFC mixed stored/patch paths; both-spelling control. Cross-platform argv-spy/structural guard covers exactly the three D49 command builders, flag before subcommand, include and no-include forms, and excludes ApplyCheck/worktree-reading commands. | Correct mismatch/applied bytes; mixed modify preimages fail, never cross-match. Behavioral flag-removal sensitivity is required on `runtime.GOOS == "darwin"` (including CI's macos-latest jobs); elsewhere explicitly skip that macOS-only sensitivity, not the structural guard or byte-exact correctness controls | Removing/misplacing any flag; applying it globally to shadow `add`; losing path-byte preservation | D49 |
| A5-T57 | E-series helper-level replay sequence at `replayOverlap`'s boundary (not a claimed native end-to-end verify): byte-exact target landing, recorded ASCII child, unrecorded NFD-only HEAD change; also included-NFD hunk, mixed-name and outside-NFC-twin edit controls. Both config injection mechanisms try `core.precomposeUnicode=true`. | Compare/replay refuses the mismatch (`unexplained-content-loss`, no promotion); valid NFD replay and outside-twin control match. Covers the old false failure becoming a pass as well as false passes becoming failures. MacOS behavior and everywhere structural guard as T56; never treat NFC as NFD. NFD operands are valid UTF-8, so the injected re-encoding arm (D49, "Platform argv encoding") keeps every T57 expectation | Shared helper flag omitted; A3-only flag placement leaving E-series exposed | D49, D55 |
| A5-T58 | Table-driven inherited admission for all 13 names, nonempty and empty; absolute/relative GIT_DIR and GIT_COMMON_DIR variants. Admission-unit tests cover settings that prevent even released Git capture. Public refusal fixtures with valid absolute GIT_DIR and caller GIT_INDEX_FILE use landed-only earlier members, so D46 is reached before any old replay. Snapshot caller index bytes and nanosecond mtime before/after. Private temp-index env is a positive control. | `repository-selection`, sorted names only, no A3 Git/walk/replay. Public fixtures exit 2 `parent-landing-drift`, no A3 advisory/field, real index bytes/mtime unchanged. Earlier released failure remains possible for unusable selectors; #30 is not repaired | Reading per-command rather than inherited index env; ignoring empty values; scrub instead of refusal; leaking values | D47 |
| A5-T59 | Only the test pin's four gc/maintenance keys; command-scope core.worktree/core.bare through COUNT and PARAMETERS, including empty values; global/system selection keys; local core.bare control. Malformed config/probe output and execution failure. | Pin/local control explains (exit 0/warning); selection keys give `repository-selection` with key names only; probe failures `query-failed`. D46-unmet control retains existing result | Blanket config-injection refusal; missed config channel; raw value disclosure; failed query read as clean | D47 |
| A5-T60 | Parent has no own explanation; child passed via A3. After child finalize (also a cached-pass variant), create replacement before parent finalize; separately make final probe fail. Include own-only controls, selector/config revalidation, and pre-capture replacement that is removed later. Unit/shim-controlled ordering. | Parent exit 2 `snapshot-unstable`, R30 positive or truthful failure form; no assessment, descendant disclosure, R27 suffix, promotion or A3 warning. Dependent cached pass invalidated. Pre-capture positive remains refused at D46 despite later removal | Probe only own field; trust child/cached finalize; leave stale phase promotion/text; assert refs appeared on error; initial probe after enumeration | D47, D54, D55 |
| A5-T61 | Paired shallow/deeper local fixture: all of M's L..A available; X has one matching visible landing in shallow history, a second matching landing below that boundary revealed by deepening | Shallow proof passes with warning/disclosure; deeper proof refuses `explaining-evidence` at X's matching-count prefilter (no warning). This is local evidence semantics, not range corruption | Global uniqueness claim; blanket shallow refusal; admitting two matching X attestations | D47, D50 |

**Rev-4 additions.** New implementation requirements, not tests run by
this design revision. Parser/latch tests run everywhere; Git precomposition
mutation sensitivity is Darwin-only as T56. ASCII fixtures retain the
existing success/error ordering.

| # | Fixture | Expected | Mutation that must fail it | Decision |
|---|---|---|---|---|
| A5-T62 | Reviewer's two-attestation NFD M: distinct raw preimages, lossy legacy identities duplicate-equivalent on macOS, newest L start clean, real recorded touching X. Control uses ASCII paths and truly equivalent landings; separately T's own identity path is non-ASCII outside F. | D46 refuses `non-ascii-path`, parent M, exit 2, no explanation/warning; no dependence on the false D18 equality. ASCII equivalent control explains. All-platform path admission; macOS fixture proves the old D18 false equality remains unchanged but cannot authorize A3 | Check only X/F, or check after skip; a shared D18 correction substituted for refusal | D46, D48 |
| A5-T63 | NFD recipe new-file V10 collision (empty preimage), including non-ASCII op path outside M's ASCII F; member and target cases, plus parent with no own A3 whose candidate passed via A3. Make the ordinary non-colliding ASCII control fully valid. | Own D46 refuses `non-ascii-path`; inherited-only parent fails E6 with that detail, no promotion/disclosure. No lossy "absent" V10 answer supports A3. ASCII V10 collision still vetoes; valid ASCII control explains. MacOS demonstrates legacy lookup loss; all-platform admission tests | Only checking patch paths/F; forgetting target/member recipes or the publishing parent's envelope | D48, D55 |
| A5-T64 | Raw byte ff in M patch, X's disjoint patch path, and potential candidate recipe/patch path; mktree -z and octal patch quotes, not filesystem checkout. Raw-query unit fixture has ASCII F becoming a directory with a non-ASCII child, staged with `update-index -z --index-info` on stdin (never a raw byte in argv, which Windows re-encodes). Controls: canonical ASCII metacharacter/quoted/control-byte names **without leading `:`**, and unrelated non-ASCII tree entries (rev-6: entries in no relied-on ancestor listing, or whose skeleton does not match). | Each dependency refuses `non-ascii-path`, deterministic ASCII C-quoted bytes (`\377` in text, escaped again in JSON; never U+FFFD/raw byte); raw child likewise refuses before type handling. Canonical controls retain prior behavior, unrelated names don't refuse. Rev-6: a backslash control now refuses `path-alias-hazard` (`platform-spelling`); the `*`, `?`, `[` and `]` controls are still admitted. Parser-only fixtures labeled where native checks preempt | Rune conversion before admission; missing outside-F X/candidate path; blanket whole-tree refusal; raw byte leakage | D48–D50 |
| A5-T65 | All-platform actual `PathsAffectedByPatchStrict` → shared `WildmatchLiteral` → ApplyCached include-argument test: octal ff, valid U+FFFD lookalike, multibyte UTF-8, and each of backslash/star/question/open-bracket (plus ordinary close-bracket). | Byte-for-byte preservation except the four required escapes; invalid byte and lookalike remain distinct. Existing escaping tests and T56 remain. Test the real parser/helper, not a local replacement implementation. Where argv is byte-transparent (host probe: `git rev-parse --sq-quote` echoes the operand), the raw include applies the raw path and not its lookalike. Where argv re-encodes (D49, "Platform argv encoding": the Windows host, and an injected arm on every OS), `ApplyCached` and `DiffCachedQuiet` refuse the raw operand unanswered (exit -1, fixed text, Git not run, index unchanged) and the valid U+FFFD include still applies its own hunk. The host arm follows the probe, never GOOS | Reintroducing rune iteration/WriteRune; normalizing; losing or adding metacharacter escapes; passing a re-encoded operand to Git | D49 |
| A5-T66 | All-platform plumbing/private-index E-series replay with raw ff path and U+FFFD twin (A5-E16): recorded child changes ASCII and raw path; HEAD undoes only raw hunk. Control matches child; second control changes only outside lookalike. Generate entries with mktree -z, never worktree checkout. | Real shared helper applies raw hunk; undone case compare differs/refuses (`unexplained-content-loss` at replay boundary), child and outside-twin controls match. Where argv is byte-transparent, the deliberately lossy encoder must exhibit exit-0 skipped hunk and false equal in the negative; no native verify success claimed. Where argv re-encodes (D49, "Platform argv encoding": the Windows host, and an injected arm on every OS), every arm naming the raw path, the lossy negative included, is unanswered by the argv refusal and never `Equal`; host arms follow the argv probe, never GOOS | Flags-only correction with rune encoder; trusting exit 0 without exact replay compare; a raw-path arm comparing equal on a re-encoding platform | D49 |
| A5-T67 | Stable absolute GLOBAL conditional include `gitdir:**/worktrees/**` selects core.worktree only in shadow; relative GLOBAL/SYSTEM variants move to T74's earlier refusal. Controls are conditional gc/identity only, the four gc/maintenance injection keys and harmless includes. Context-key shim reuses a pathname with a new allocation and injects query failure; add an ordinary cached child pass supporting an A3 parent, and a shadow-only change after child finalize. | Shadow positive `repository-selection`, failure `query-failed`, no D46 skip; controls explain. Independent per-context queries, never common-dir/root cache reuse. Retained actual contexts re-probed at parent finalize; changed/failed context gives truthful R30 and sticky veto. No raw include paths/conditions/values; cleanup of every retained context on all exits | Root-only query; blanket include/config refusal; caching by pathname alone; pruning before revalidation; dropping ordinary child's context IDs | D47, D54 |
| A5-T68 | Same --all context: nested D earns A3, then withdraws on observed replacement; remove replacement, run top-level D with clean later probe. Also a different target sharing the capture (fresh proof vs cached success). Repeat with selection/probe error and a parent pending inherited-only evidence; ordinary no-A3 control. | D's initial withdrawal R30; subsequent D46 attempts exit 2 `parent-landing-drift`, R29 `context-invalidated`, no fresh/cached A3 authorization. Pending publisher R30 "context already invalidated", no R27/disclosure/promotion. Ordinary control unchanged; exactly one capture; latch survives nested save/restore and clean probes | Only evicting E6 cache/tuple; resetting latch after clean probe; recapturing; missing fresh-proof or other-target path | D51, D54, D55 |

**Rev-5 additions.** Report-path negatives below assume the existing D46
trigger is reached; assert parent M, exit 2, no A3 field/warning. Where
an earlier released check preempts a fixture, exercise the named helper
separately rather than changing ordinary verify to reach D46.

| # | Fixture | Expected | Mutation that must fail it | Decision |
|---|---|---|---|---|
| A5-T69 | T62's two M attestations change **different preimages** to the same postimage on literally `:cfg`, then on `:(literal)f`. Newest L reverses cleanly, A blocks after one recorded touching X. Control: plain `cfg`, two truly equivalent landings, same valid X. | Legacy D18 can return equal empty identities for the first two; D46 refuses `non-canonical-path` without accepting that equality. `cfg` control explains, R28. | Checking only non-ASCII or long-form magic; changing D18 instead of refusing; refusing all double attestations | D46, D48 |
| A5-T70 | Member and target `write-file` with empty preimage, content different from existing `src/new.go`; use raw `src/./new.go` and `src//new.go`, with the op outside M's otherwise valid ASCII F. Parent-only variant: no own skip, valid A3-dependent nested pass for D, bad op in a **sibling** E2 candidate's recipe (outside D's nested envelope). | Refuse `non-canonical-path` (inherited-only: D's E6 detail, no promotion/disclosure); never accept V10's raw-path absence. Canonical `src/new.go` still triggers the real V10 collision; non-colliding canonical control explains. | Checking only patches or M; cleaning the operand first; skipping the parent preflight | D48, D55 |
| A5-T71 | Decoded recipe paths `/a`, `./a`, `a/`, `a/../b`, `.`, `..`, `""` and `a\u0000b`; also `a:b`, no longer a passing control (rev-6). Add a parser-only octal NUL patch path. | Recipe spellings refuse `non-canonical-path` without exec, NUL shown as `\000`; `a:b` is not leading magic, so it never refuses `non-canonical-path`, and since rev-6 refuses `path-alias-hazard` (`platform-spelling`). Patch NUL fails strict parse, never a parsed path. Unit-only when an earlier validity check preempts a native report. | Trimming/cleaning; splitting with empty segments discarded; prohibiting any colon; relying on exec to reject NUL | D48 |
| A5-T72 | Permute envelope/recipe order. One path begins `:` **and** contains byte ff; another is ASCII `:a` at an earlier tuple. Repeat with only the dual-failure path. Assert kind/tie order with the same slug in `patch` and `recipe-op`. Byte-quote vectors include space, `"`, `\`, tab, newline, DEL and ff. | First sorted bad tuple wins (`non-canonical-path` for earlier `:a`); dual-failure alone gives `non-ascii-path`. Same details across permutations: `patch` sorts first, `\"`, `\\`, `\011`, `\012`, `\177`, `\377` exactly before JSON escaping, no letter escapes. | Sorting by error/token first; rune/config quoting; unordered source kinds; normalizing before checking | D48, D53 |
| A5-T73 | Stable capture: verify T1 (explains M1 then M2 fails) and independently explainable T2 alone and in both `--all` orders. Repeat M2 with an ordinary R29 proof negative, a D13 block outside D46, and D49 proof-query failure. Nested variant: F holds its own valid A3 skip while E6's D explains M1 then fails ordinarily on M2. | T1/D keep M2's original failure and skip shape, no M1 field/R28. T2 explains in either order. F retains its own M1 explanation/R28; D fails E6, so no promotion or child disclosure. No `context-invalidated`, `snapshot-unstable` or R30; compare per-slug results ignoring timestamps with unchanged D46 inputs. | Latching on drain/any `query-failed`; retaining discarded provenance at finalize; clearing the parent's evidence or swallowing D's E6 failure | D52–D55 |
| A5-T74 | T67 variant: inherit relative GLOBAL, SYSTEM, both, and each set empty. Include a clean-at-allocation relative file name that T's recipe would populate later. Control: absolute files with only gc/identity config, plus T67's absolute shadow-only forbidden key. | `repository-selection` at inherited preflight, sorted names only, no A3 config query/skip/replay. Absolute harmless controls explain; absolute shadow-only key still refuses in shadow. No literal value in R29 and no change to ordinary verify. | Validating only at finalize, resolving relative to root, checking only currently existing files or refusing absolute files | D47 |
| A5-T75 | D18 with literal `f*.txt` and an additional matching `foo.txt` (also question/bracket controls, A5-E19). Rev-6 re-specifies the backslash control (`f\*.txt`) as a refusal: `path-alias-hazard` (`platform-spelling`) before any D18 use. Prove both paths selected. Compare (a) distinct literal preimages with the same recorded end, (b) identical literal changes with different extra changes, (c) truly equal changes including extras. | Real non-literal D18 stays **unequal** in (a); (b) is equal in the literal reference but unequal when widened, an allowed refusal; (c) remains eligible. V10 reads the literal glob-named blob, not its twin. Literal reference in test only. The fixture checks the glob-named file out, so each leaf first probes whether the filesystem can create that name; where it cannot (NTFS rejects `*`), the leaf skips with the probe result through `a5Capability` (A5-T94's probe-gated real-filesystem allowance; the A5-T93 glob family), never GOOS-gated; Darwin and Linux still require it. | Dropping the literal entry, letting extra entries mask different literal changes, or refusing glob bytes outright | D48 |
| A5-T76 | Canonical footprint, otherwise explainable, inherited ICASE or GLOB enabled; separately NOGLOB and a leading-`:` control under NOGLOB. | D49's conflicting literal-mode query exits 128 → `query-failed`, not selector refusal or a latch. Compatible NOGLOB control explains; colon still refuses `non-canonical-path`. Unit query boundary if a released earlier check preempts. | Treating conflicting-mode error as empty/success, NOGLOB as incompatible, or ICASE as repository selection | D47–D49 |
| A5-T77 | Simulate same-owner prune after nested finalize by making exactly its retained cwd unavailable before a dependent parent's finalize. Follow with another D46 attempt, including a clean root probe. Separately inject failed config revalidation, then a later positive rewrite. | First parent withdraws with R30 for failed revalidation in the original context; later R29 `context-invalidated` retains `query-failed/context-cwd@<shadow label>`. Second case retains `query-failed/config-names@<label>`, never the later cause or any filesystem path. | Recreating the shadow, re-probing from root, replacing the first cause or leaking the cwd; failing to latch on inconclusive revalidation | D47, D53–D54 |
| A5-T78 | Member alias. `src/new.go` exists at H and at M's anchor; M's footprint is disjoint so dependency-collision does not preempt. M's recipe has `write-file src/New.go` with an empty preimage; separately, `write-file SRC/new.go` (directory component); separately, M's patch names the alias with no conflicting recipe path. Otherwise valid A3 explanation of M. Tree-helper variants build sibling entries `stream.go:payload` and `dir\child` with `mktree -z`, beside dependencies `stream.go` and `dir`. | `parent-landing-drift` for M, R29 `path-alias-hazard`/`case-fold-sibling`, context `shadow-base` (G1), conflict entry `"new.go"` or `"src"`. The helper variants refuse on the entry prefix before `:` or `\` on all hosts without materializing those sibling spellings. No skip or explanation, no latch. Rev-7 (R6-9) adds a **sole member-anchor** variant: H's tree and the closure baseline are clean (the alias sibling is absent there), and only M's anchor tree holds `src/New.go` beside `src/new.go`; it refuses at `member-anchor:<M>` with H-clean asserted, so the row no longer passes through H alone. | Removing (a) or its prefix rule; checking only the final component; pairing the member with only its anchor tree; dropping the member-anchor role | D48 |
| A5-T79 | Target alias: the rev-5 review's concrete scenario. M is explainable; T's recipe declares `write-file src/New.go` with an empty preimage, while T's patch modifies `src/new.go`. | G1 refuses with `parent-landing-drift` and R29 `path-alias-hazard`; T's checks are not reached. The lexical stage reports first: `dependency-collision`, T's recipe path against T's patch path. In a variant where T's patch does not name `src/new.go`, the refusal is `case-fold-sibling` at `shadow-base`. A variant where M has no D46 trigger keeps released verify's result unchanged (pinned as a residual, not as correct). | Accepting the V10 false absence; checking only member paths | D48, D52 |
| A5-T80 | Inherited-only E6 alias. D passes only via A3 in a fixture whose publishing envelope contains `src/New.go` beside `src/new.go`; a variant has D's recorded W1 result `execution-present`; a cached-pass variant has no `alias-v1` record. Rev-7 re-specifies the variants (R6-7): (i) D's own report fails (its own A3 refused); (ii) D's own report passes, but D's execution record has a W1 `execution-present` observation for a path in the parent's consumed envelope; (iii) a cached pass whose memo entry carries a valid record under an old policy stamp; (iv) a cached pass whose memo entry has no record. | (i) The parent's E6 candidate fails with today's `nestedFailureSuffix` detail only (` at <failed_at>`), never the child's R29 text; no disclosure or promotion. (ii) The candidate fails with AE8's consumer-veto detail naming `child:<D>` and `execution-present`; (iii) is a cache miss that recomputes the tree checks from the recorded OIDs and, with a clean record, passes (A5-T116); (iv) refuses `evidence-unavailable` via the consumer-veto detail. The parent's own valid A3 skip still stands, and D's standalone report is unchanged. | Waiving the envelope for inherited-only E6; trusting a stored pass without re-running tree checks; expecting the child's R29 in `nestedFailureSuffix`; failing a recomputable cache miss | D48, D55 |
| A5-T81 | Exact-spelling control: `write-file src/new.go` with an empty preimage where `src/new.go` exists. Rev-7 (R6-9): the existing `src/new.go` holds bytes **different** from the recipe's content, so V10's failure cannot be confused with an equal-content no-op; an equal-content variant is kept. | The alias step admits both (tree and physical: present, regular file, as required). Released V10 fails with a new-file collision for unequal content, and passes its existing idempotent equal-content control. No R29 token is involved; physical presence does not answer the byte comparison. | Refusing the exact spelling in the alias step; skipping or changing V10; letting physical presence stand in for V10 | D48 |
| A5-T82 | Truly absent control: `write-file src/fresh.go`. | Admitted at G1 and G2, and at G3 when the reset runs (rev-7). The confined observation reports absent at W1, W2 and, after a reset, W3, and A3 explains M. | Refusing absent paths; reading the witness from GOOS | D48, D52 |
| A5-T83 | Replay-created collisions: member against member (`src/Util.go` and `src/util.go`), member against target (`lib/a.go` and `LIB/b.go`), and within one recipe (`docs/Guide.md` and `docs/guide.md`). Control: byte-equal duplicate paths. On a host found case-insensitive by probing, really replay the first pair. | Each refuses `dependency-collision`, reporting the bytewise-smaller tuple first; the control is admitted. The real replay leaves one entry (A5-E20). | Removing (e); comparing only within one slug | D48 |
| A5-T84 | Non-ASCII siblings, built with `mktree -z`: `ﬁle.go` beside dependency `file.go`, `ne\u200Cw.go` beside `new.go`, `new.go.\u200B` and `new.go\u200B.` beside `new.go`, `ne\u200Cw.go.\u200B` beside `new.go`, `日本.md` beside `readme.md`; control `café.md` beside `readme.md`. | `ﬁle.go`, `ne\u200Cw.go`, `ne\u200Cw.go.\u200B` and `日本.md` refuse `unicode-sibling` (`日本.md` is a disclosed over-refusal). Rev-7: `new.go.\u200B` and `new.go\u200B.` refuse `case-fold-sibling` through their non-ASCII-run prefix forms `new.go.` and `new.go` (AE2 order, Deviation 3). The control is admitted. | Removing (b); removing the non-ASCII-run prefix forms **and** applying the U16-11 suffix strip (`ne\u200Cw.go.\u200B` turns admitted; either alone does not, A5-E22) | D48 |
| A5-T85 | Every platform spelling: `a\b`, `a:b`, `a.`, `a `, `x~1`, `PROGRA~1/y`, all 26 device bases (`CON`, `PRN`, `AUX`, `NUL`, `COM0`–`COM9`, `LPT0`–`LPT9`, `CONIN$`, `CONOUT$`) both bare and lowercased as `src/<base> .go`, plus `con.txt`, `Aux.go`, `.git`, `.GIT/config`, `.Git` and `src/aux.go`. Controls: `com10`, `console.go`, `auxiliary.go`, `a~b`, `x~` and `.gitignore`. | Each refuses `platform-spelling` in the `lexical` role with no Git process; the controls are admitted. | Removing any one class or device base; matching device names without the `.` base split | D48 |
| A5-T86 | Component types: `plain.txt/x` (blob as a directory), final symlink `link`, final gitlink `gitsub`, a symlink or gitlink as a non-final component, tree `dir` for each file operation type, blob `plain.txt` for `ensure-directory`, and a symlinked footprint path. Repeat with `ensure-directory` and `write-file` sharing one path, in both operation orders. Control: `ensure-directory dir`. | Each refuses `non-directory-component`, naming the component and mode or op type; the control is admitted. Tuple deduplication retains both operation-type requirements and cannot hide either mismatch. | Removing (d) or any one type-fit row; dropping an operation type at a duplicate path | D48 |
| A5-T87 | Injected filesystem, on every platform: `Lstat` reports exists, not-exist, `EACCES`, `ENOTDIR` or another error, at W1 and at W2 (an injected entry created between snapshot and target replay). A recorder checks that W1's capture precedes the first member replay. An `ensure-directory`-only member creates an empty directory. | exists → `execution-present`; any other error → `execution-inconclusive` with AE8's evidence-class detail and no OS text; not-exist → admitted. The capture is ordered before replay. The empty directory refuses at W2 (a disclosed over-refusal). Rev-7: observations go through the injected `Root` observer (AE3); tree-present prefixes are covered by A5-T96/A5-T97. | Treating every error as absent; capturing after replay; skipping W2 | D48 |
| A5-T88 | Real filesystem witness. Detect case-insensitivity at runtime by probing and log the result. With (a) and (b) disabled by mutation, run W1 on `src/New.go` and `SRC/new.go`. | On a host found case-insensitive: `execution-present` (prefix `"SRC"` for the second). On a case-sensitive host: the witness admits and the tree checks still refuse. The probe result is logged; there is no GOOS branch. | Using GOOS or `core.ignorecase`; a witness that consults Git | D48 |
| A5-T89 | Precedence and diagnostics: `:aux\xff`, `:aux` and `aux`; two bad paths in different contexts; a lexical failure plus a tree failure; JSON round-trip; `--all` in both orders; an explain-then-alias failure at G2. | `non-ascii-path` > `non-canonical-path` > `path-alias-hazard`; across paths, the D48 stage order. The detail format, C-quoting and context roles are byte-exact. G2 discards pending explanations in the plain shape, with no latch, `context-invalidated` or R30, and results do not depend on entry order. | Reordering stages; latching on an alias refusal; leaking OS text | D48, D53, D54 |
| A5-T90 | Listing reads, through a counting Git shim: two roots that share the `src` subtree object, an unrelated sibling directory, a missing tree object, and an `ls-tree` that exits non-zero or emits a malformed record. | One `ls-tree -z <oid>` per distinct ancestor tree object (the shared subtree is read once), never `-r`, never a pathspec operand, and the unrelated directory is never read. The missing object refuses `object-missing`; the exit or parse failure refuses `query-failed` naming `ls-tree`. | Recursive listing; re-reading an object ID; adding a pathspec | D48, D53 |
| A5-T91 | Cache consumers: a cached closure or proof result is reused with a changed policy version, a changed path-set digest (including a changed recipe operation type at the same path) or a changed tree object ID; a second allocation has an injected present entry. | Every changed input recomputes. The physical observation is made again in the new allocation and refuses `execution-present`; host-independent results are reused only with equal inputs. Rev-7: the policy is `alias-v2`; an `alias-v1` or missing stamp is a cache miss (A5-T116). | Reusing physical results across allocations or phases; omitting the policy version or operation types from the key | D48, D51 |
| A5-T92 | Mutation sensitivity: remove one check at a time: (a)'s separator-prefix rule, (a), (b), each (c) class, (d)'s three rules, (e), W1, W2, the per-path precedence, and the E6 re-check. For Deviation 2, now redundant with Deviation 3's prefix forms, use T84's explicitly combined mutation rather than claiming either removal alone changes the outcome. | Each listed mutation turns at least one of A5-T78–A5-T91 red, as named in that row. The combined suffix/prefix mutation has its own executed model control (A5-E22). Rev-7 mutations are in A5-T120. | A check with no failing test; claiming a redundant single-rule removal changes admission | D48 |
| A5-T93 | Glob controls: `a*b`, `a?b`, `a[b]` and `a]b` as recipe and patch paths, plus the rev-5 D18 widening controls (A5-T75). | Admitted by the lexical stage and the tree checks on every platform (injected witness). On a host where probing shows such names cannot be created, the real witness may report `execution-inconclusive`, which is logged and fails closed. | Refusing glob bytes; branching on GOOS | D48 |
| A5-T94 | CI determinism guard. | The deterministic refusal tests above contain no GOOS branch, and skip only in the probe-gated real-filesystem helpers. A source guard fails on any other `t.Skip` or `runtime.GOOS` in them. All three CI platforms run them. Rev-7 (R6-9): the source guard is supplementary, not evidence. Windows evidence is D56's future blocking step: every required manifest leaf prints `--- PASS:` exactly once, none prints `--- SKIP:` or `--- FAIL:`, and the leaf count equals the manifest (A5-T119). | Skipping a deterministic refusal on one platform; counting a source scan or an allowed-failure run as Windows evidence | D48, D56 |
| A5-T95 | **Capture comparator, not fully A3 off** (U16-37). Same ordinary non-consuming fixture and D47 execution in all three arms, including root probes, allocation acquisition, shadow admission probes, two Equal checks and the binding query. Only switches: capture **on** / **off** / **faulted**, and the test cleanup/lifetime arm (on/faulted: captured-path finalizer; off: released defer at verify_anchored.go:507). Fault only dependency-prefix `Root.Lstat` with a non-ENOENT error; all identity checks/open/close succeed. Standalone, nested E6 (both memo orders), `--all` both orders; forward, clean landed, ordinary early fail-fast. Pin clock/blank `verified_at`, no concurrent prune. T131 separately tests triggered sensitivity. | For each fixture compare byte-identical JSON **and** human reports, exits and actual **full** shim Git counts across all arms. Assert the same reached D47 argv/cwd sequence and counts, including the binding query, no post-hoc deduction; both stable finalizers issue the same two Git commands. Assert actual forward lexical and on/faulted capture; no case consumes it. | Turning off D47 with capture; counting cleanup only; discounting binding queries; faulting a root/close; requiring equality on a consuming run | D47, D48 |
| A5-T96 | Sparse shadow (R6-1), as in the rev-6 review's fixture: the repository's sparse-checkout configuration omits `src/`, so `createShadow` materializes no tree-present M preimage. Control: the same fixture fully materialized. | Sparse: G1 refuses `path-alias-hazard`/`execution-missing` at `shadow-base@W1`, prefix `"src"`; B1 shape; no latch. Fully materialized: admitted and explained. Sparse mode, the caller's index and V10 are unchanged; with A3 not triggered, released output is identical. | One-way (absence-only) witness; consulting sparse config; materializing missing files | D48 |
| A5-T97 | Wrong physical type, injected on every platform: tree blob observed as `dir`, as a symlink, as an irregular/reparse class; tree directory observed as `file`; a junction class injected. Also inject metadata whose reparse status cannot be established despite directory-like Go mode bits. Real no-link variants are mandatory; real symlink/junction variants belong only to optional T121. | Known mismatches refuse `execution-type` with the tree type and observed class; unsupported classification refuses `evidence-unavailable`. No read below either prefix. | Accepting any present entry for a blob; following the link; treating Go directory bits alone as non-reparse proof | D48 |
| A5-T98 | Confinement (R6-5/R7-3): mandatory recording-observer variants on every OS make `src` a link/reparse entry pointing outside, and inject initial root non-link/non-reparse admission failures. Lexically bad paths: `a/../b`, `:x`, `a\b`. The real symlink/junction version is optional T121, not a required leaf. | The observer sees only root-relative, lexically admitted prefixes, never `..`, an absolute path or a name below `src`; `src` refuses `execution-type`. A known linked/reparse root is never opened; unsupported stable-root classification refuses locally. A lexically vetoed envelope records `lexical-veto` with **zero W-observer** calls; the counter is W-only (U16-45). The shared raw metadata adapter still sees the allocation's acquisition (outside W) and any reached D47 bracket/finalizer observations, counted separately. No `os.Lstat` of a joined path occurs. | Unconfined `os.Lstat`; traversing a link; observing before lexical admission; substituting an optional real-link case for injected admission | D48 |
| A5-T99 | Ancestor-derived absence: `gen/` absent at W1 with `gen/fresh.go` relied on; variant with `gen` inconclusive; variants with the phase-end path observation failing as an AE3 **Latch** (not found) and as an AE3 **Local** result (rev-10: an ID-read failure). | One read for `gen`, `gen/fresh.go` recorded `absent-by-ancestor` and admitted. Inconclusive `gen` refuses `execution-inconclusive` at `"gen"`; the child is `not-observed`. Failed phase-end root check: never absence. The phase's reads (including the `gen` read already made) are discarded and nothing is published; the Latch variant latches D54 (A5-T101), the Local variant is `evidence-unavailable` with no latch. | Deriving absence under a non-directory or unverified root; reading the child anyway | D48 |
| A5-T100 | Missing W2, missing W1 prefix, foreign allocation/phase record; separately `OpenRoot` at W1 fails after good precheck with access or nonportable `"not a directory"` (not-found is T134). | Gaps use the original tuple/prefix detail; the W1 root failure's exact inner bytes are `A3 requires physical evidence for dependency paths: evidence-unavailable: root identity in shadow-base@W1`. All local: no latch or R30. | Treating a gap as absence; naming a fabricated prefix at a root failure; reusing a foreign map | D48, D54 |
| A5-T101 | Root loss **after the first provisional skip** (post-skip B11; rev-9 R8-3/U16-25 split: the pre-skip initial-root refusal is A5-T126): mandatory injected cases on every OS remove the allocation between W1 and W2 (or W2 and W3), replace its identity at the same path, or substitute a link/reparse entry, after G1 provisionally skipped the first member. Record opens and dependency reads. Include a warning before the first provisional skip and distinguishable warnings appended by M and later members. Real ordinary-directory cases are mandatory T122; real symlink/junction cases are optional T121. | D54 latch with first cause `query-failed/context-cwd@shadow:<slug>:<n>`; B11 shape; later triggers refuse `context-invalidated`; no `ENOENT` under the lost root is absence. Known replacements/links are not opened or read. Compare the B11 advisory list byte-for-byte with the same fixture under A3-off: only the first-skip saved advisories, no M/later additions, no member baselines, released `fail()` value plus R29 (AE6). | Interpreting root loss as absence or local unavailability; skipping identity; opening a known replacement/link; using drained advisories or baselines; exercising only a pre-skip root fault | D48, D54 |
| A5-T102 | Nested save/restore (R6-2, R6-5): a parent execution's allocation is live while a nested E6 run allocates its own shadow; a nested panic variant. | The parent's current-record pointer is restored on return and after the panic; the child's record is attached only to its memo pass entry; no observation crosses records. Parent allocation retention holds no observation handle during nesting; any child's phase handle closes before pointer restore and owner cleanup on panic (T124). | Not restoring the pointer; sharing a record; retaining an observation handle across nesting | D48, D55 |
| A5-T103 | E6, A3 parent + ordinary child (fresh): the child's own execution passes, and its record has the **sole** fault (W1 `execution-present` in the child's own envelope). Clean positive: the same with a clean child record. | Fault: the candidate fails E6 with the consumer-veto detail naming `child:<D>`; the parent's own explanation stands; running D standalone still passes. Positive: E6 passes, R27 promotion allowed. | Consuming an ordinary child's pass without its record; changing D's standalone verdict | D55 |
| A5-T104 | E6, ordinary parent + A3 child (fresh): the parent's **own** record has the sole fault, after its own replay and reset (a W3 residue under a path of the child's envelope consumed in `foldAnchorC`). Clean positive. | Fault: no inherited disclosure or promotion, consumer-veto detail naming `self` and `closure-baseline@W3`; the parent's ordinary standalone verdict is otherwise unchanged. Positive: disclosure and promotion as A5-T3. | Checking only the child's record; using a later disk read | D55 |
| A5-T105 | Cached and wider envelopes: A5-T103/A5-T104 with the nested memo hit, in both `--all` entry orders; a fault only on a sibling or publishing-envelope path outside the candidate's own paths; a memo entry with no attached record. | The cached record of the actual execution decides, identically in both orders; the sibling-only fault vetoes the inherited claim; a missing record refuses `evidence-unavailable`. | Revalidating with an equal OID, slug or Boolean; ignoring sibling envelopes | D55 |
| A5-T106 | Snapshot error (R6-3), after one and after two provisional explanations. | Byte-identical to released verify's V7 "cannot snapshot closure-replayed baseline" failure: V8/V10 skipped, no R29, R28, field, disclosure or promotion, no latch. | Publishing or carrying pending explanations on the snapshot-error return | D52 |
| A5-T107 | Sole late member-anchor hazard (R6-9): G1 passes; a later effective member's anchor tree, checked only at G2, holds the alias sibling. Include distinct warnings before the first provisional skip, from M, and from later members. | B4: `parent-landing-drift` at the **first** provisionally skipped member, R29 naming `member-anchor:<late>`; no explanation. Advisory list equals the same fixture under A3-off byte-for-byte, with no M/later additions and no member baselines: exactly the saved `fail()` value plus R29. | Publishing because G1 passed; reporting at the late member; substituting drained advisories/baselines | D48, D52 |
| A5-T108 | W3 (R6-4): after the target replay, inject a nested repository (a directory with its own `.git`) under a tree-absent relied-on path, so the real `resetShadowToTree` returns nil and the residue survives. Control: ordinary reset without residue. Count tree-reader calls after G2. Include distinct warnings before the first provisional skip, from M, and from later members. | Residue: G3 refuses `execution-present` at `closure-baseline@W3`; B8 shape; target results dropped; no latch; shared reset unchanged. Advisory list equals the same fixture under A3-off byte-for-byte, no M/later additions or member baselines: saved `fail()` plus R29. Control: B10 publish. Both use G2's retained expectations with zero tree-reader calls at G3. | Omitting W3; strengthening cleanup; trusting nil reset; re-reading the tree at G3; using drained advisories/baselines | D48, D52 |
| A5-T109 | No-reset branches: no `post-apply.patch` with a successful target recipe that writes; separately, a patch with the recipe absent or zero operations. | No W3 is made and B6 publishes after G2. Without a patch, replay's write is observed but V8 is skipped; no claim that the post-replay disk is W2's state. In the patch-present cases the recorder shows no target write after W2, which remains V8's witness. | Requiring W3 where no reset ran; publishing without W2; treating the no-patch branch as write-free | D52 |
| A5-T110 | Reset error and terminal apply error, injected. Cover terminal apply both after G3 and on the patch-present/no-recipe no-reset path. | B7: released V8 "cannot reset shadow" failure, byte-identical, no R29; B9: released `terminalEvidencePhase` result in both reset and no-reset cases, never B6 publication. Pending explanations discarded; no latch. | Converting an ordinary error to drift or R30; publishing a no-reset terminal error | D52, D54 |
| A5-T111 | Target failure before and after complete admission: (i) G2 refuses and the target's V10 would fail; (ii) G2 passes and target V10 fails, but replay/reset succeed, G3 passes and V8 answers; (iii) G2 passes and target replay fails, before reset. | (i) B4 shape (drift at the first provisional member + R29); (ii) B10 and (iii) B5: the released target failure plus the field and R28. V10 failure alone never bypasses later applicable gates; its reset/terminal-error variants follow T110 and discard. | Publishing in (i); dropping the disclosure after complete admission; treating V10 failure alone as a B5 early return | D52 |
| A5-T112 | Composed forms (R6-6), `mktree -z`: beside `key`, entries `\u212Aey:notes`, `\u212Aey\child`, `Key:notes`, `KEY\u00A0x`, `key\uFF1Anotes`; controls `keyring`, `key-notes.md`, `café.md` beside `readme.md`; over-refusal `readme–old.md` beside `readme`; an unrelated non-ASCII entry in a member-anchor (proxy) tree. | Refusals as AE2 states ((b) for the Kelvin forms, (a) for the others); controls admitted; the over-refusal refuses (a); the proxy-tree control admits. | Applying (a) and (b) only to the whole entry; splitting after folding | D48 |
| A5-T113 | Precedence (R6-7): beside `foo`, `FO\u200BO` with `Foo`; the reviewer's `FOO\u200B` with `Foo`; each in both listing orders. | (a) naming `Foo`; (a) naming `FOO\u200B`; independent of listing order. | Reporting (b) first; using listing order | D48 |
| A5-T114 | Diagnostics table (AE8), byte-exact: missing listing object and listing parse/exec failure at G1, G2 and E6, each at the first read of a required **uncached** OID. G2 uses a distinct closure-baseline or late-anchor OID; E6 uses an ordinary contributor's as-yet-unread recorded tree. At G3, fail on any tree-reader invocation: first use a complete G2 expectation map, then remove/partially cover/misbind it. Cover each evidence sub-reason, consumer veto, genuine child failure, `ensure-directory` + `write-file` at one path observed as `file`, and a patch-only tuple observed as `dir`. Add simultaneous self/child W2 root-local results, then child `d` alone. | Listing failures keep `object-missing`/`query-failed` naming `ls-tree` at G1/G2/E6. G3: zero reads; complete expectations admit, otherwise local `evidence-unavailable` at `closure-baseline@W3`, no synthetic listing failure. Consumer root golden: `its own same-run verify passed, but historical closure (ADR-013 Amendment 5) cannot rely on it — path-alias-hazard: self A3 requires physical evidence for dependency paths: evidence-unavailable: root identity in closure-baseline@W2`; child-only golden replaces exactly `self ` with `child:d `. No local latch/R30. A genuine child failure shows only `nestedFailureSuffix`; `execution-type` names `ensure-directory` first; a patch tuple says `does not fit patch`. | Requiring a G3 listing; accepting missing expectations; failing a cache hit; printing a prefix or new role for root loss of evidence; leaking child R29 into the suffix | D48, D53, D55 |
| A5-T115 | Determinism: A5-T113/A5-T114 under `--all` in both orders and in JSON round-trip. | Identical details and order. | Order-dependent reporting | D48 |
| A5-T116 | Policy recompute vs missing data: a memo entry under `alias-v1` (or no stamp) with a complete physical record; the same with no physical record. | First: cache miss, tree checks recomputed from recorded OIDs, admitted (clean positive). Second: `evidence-unavailable`. | Failing a recomputable miss; passing without physical data | D48, D51 |
| A5-T117 | Cost: 4- and 256-entry directories; dormant landed, forward and triggered runs. Count Git argv, bytes, observer calls and returns. | Listings ≤ distinct ancestor OIDs, bytes scale with width; K–3K prefix calls on clean reached fixtures, ≤3 opens/closes and 4+3+3 W identity observations. One Git-free lexical derivation per `(T, overlap-enabled)`. **Capture alone** adds zero Git processes. Count D47 acquisition, each binding query and both endpoints at admission and per publishing consumer, plus final precheck, on separate counters. | Mixing binding calls into W costs; omitting dormant work; recursive reads; Git during capture | D47, D48 |
| A5-T118 | **Fully A3-off release comparator**, not T95-off. Run each ordinary standalone fixture T96–T111 and the faulty child standalone, same repo state, A3 entirely disabled and original cleanup/lifetime. Compare to v0.22.0; separately itemize the ordinary A3-on vs fully-off command trace. | Release report/exit parity under D56's existing ordinary-golden rule (U16-44): assert the release JSON carries `"schema_version": "1.3"` and the candidate's real serializer `"1.4"`; lift only the release version with `a3ExpectedVerifySchemaGolden` and blank `verified_at` in both; in the expected JSON only, replace the single recorded `repository.git_version` with the pre-shim host probe under D56 “Release comparator host Git” (U16-97); then require the remaining JSON byte-equal, the human report byte-equal and the exit codes equal. No test-only serializer, dropped field or production change. Off has zero D47 admission, binding or publishing re-probes, no W capture/listings/proof and no new finalizer. Clean ordinary on adds 3 root config/replace/grafts calls once per run and 3 such calls **plus 1 binding query** per admitted shadow (count short-circuits as actually reached); no publishing probes without dependent evidence. Ownership/lexical/W work adds zero Git, stable cleanup uses the same two commands. If comparing a consuming trace, itemize the extra proof/listings, publishing root 3 and each retained shadow 3+1 separately, not as ordinary parity. No equal full-count claim across on vs fully off. | Using T95-off as fully off; omitting admission work or accounting for it by hiding commands; comparing without asserting both versions, lifting anything but the version, or a test-only serializer; any `git_version` handling outside D56 “Release comparator host Git” (a candidate-side edit, another member, a parsed or placeholder version, a probe made through or after the shim, through product code or from the candidate, a probe failure that passes, a missing or duplicate member); a U16-97 control GV01–GV14 that stays green | D47, D52, D55, D56 |
| A5-T119 | Windows gate guard (future, D56): `ci.yml` parser and leaf partition. | Fails if missing/non-blocking/outside the existing Windows job, missing manifest/PASS-exactly-once/no-SKIP/count/package-exit checks or any required leaf; fails if any real T122/T123/T136/T138/T140 or real T141 leaf is replaced by injected/optional evidence. AVP-175 and S7/S8 guards keep their mutation failures. | Weakening a CI guard; silently substituting injected evidence for a native positive | D56 |
| A5-T120 | Rev-7 mutations, one at a time: absence-only observation; no W3; no root identity check; following links; reading a dependency prefix before lexical admission (not the D47 allocation tuple); publishing on snapshot or reset error; one-direction consumer gate; Boolean/OID stand-in; no non-ASCII-run prefix (Deviation 3); listing-order precedence. | Each turns a named row of A5-T96–A5-T117 red. | A rev-7 check with no failing test | D48 |
| A5-T121 | Probe-gated real-volume controls (optional, D56): real case-insensitive volume alias, real junction/symlink variants of T97/T98/T101, including a linked root and replacement by a link between phases. | Logged capability probe; when available, refusal matches the injected row; when unavailable, a logged skip never counted as a required leaf. Plain directory removal/replacement and handle-release controls T122/T123 are not probe-gated. | Counting a skip as evidence; GOOS branching; putting mandatory native positives in the optional section | D48, D56 |
| A5-T122 | Real root loss on every OS, including native Windows: remove or replace A after W1/snapshot just before W2; separately after W2/reset just before W3. Pre-create a distinct ordinary directory containing a marker and rename it into place, with a different valid ID; no forced close, injected observer, link privilege or skip. Run through finalization. Also install the same marked replacement **after the last W**, before own cleanup with no intervening publisher. | Between-phase change succeeds; next W latches `query-failed/context-cwd`, never opens the replacement as a W root or reads dependencies; B11 restores AE6's saved failure. Cleanup of already flagged A: `not-owned`, no delegate. Late replacement: fresh pre-delegate comparison sets A's loss flag, `not-owned`, no delegate. In both replacement timings independently verify the directory **and marker bytes survive finalization**. | Retaining a handle, rebinding a phase, pruning a known or newly discovered replacement, skipping the native leaf | D47, D48, D56 |
| A5-T123 | Benign native handle-release positives on every OS: real capture and real Git cleanup, separate fixtures after each reached W1/W2/W3. (i) Own cleanup after finished phase. (ii) Retain record, then unchanged same-owner `CreateShadowEnv`. No forced close, injected observer, retry or nonce change. | (i) Receipt `prune-completed`. Independently check A's path is gone and its registration absent. (ii) New B registered, B's `--show-toplevel` identifies B, `status` succeeds, A gone. Never infer the remover from a nil return. Both are required native Windows leaves; no retained handle. | Retaining handles until prune; accepting merely a nil return; replacing a native positive | D47, D48, D56 |
| A5-T124 | Phase scope and identity (mandatory injected on all OSes): trace W1/W2/W3 open/stat/read/close versus replay, snapshot, reset, consumer, prune and nested pointer restore. Inject observation error, close error and panic in each phase; cover early V7, snapshot/reset/terminal errors and nested unwind. At W2/W3, swap root identity between pre-open check and open; make a path-only identity lazily resolve to the replacement (W1's own ordering, mismatch and unavailable-ID leaves are A5-T126–A5-T128). Stable unsupported classification is the control. | Close is attempted once for each successful open, before every later operation/owner cleanup even on error/panic. No handle enters retained/nested/cache records. W1 retains resolved handle-backed identity; later mismatched opened handle latches before dependency reads. Known pre-open replacement/link is never opened. Unsupported classification or failed close is local `evidence-unavailable` (AE3 root outcome table **Local**; full table coverage is A5-T133), incomplete phase, never success or a local latch. A close fault is not a prune fault: prune faults are A5-T129/A5-T130 and are never simulated by a close failure. | Deferring close to prune; path-only W1 identity; omitting pre/post-open checks; no close on panic; treating close error as completed evidence | D47, D48, D56 |
| A5-T125 | B2 own-member V10 failure: G1 provisionally explains M, then M's unchanged member V10 blocks; separately a later member's V10 blocks. | Pending explanations discarded. Return the actual failing member's ordinary `fail()` result, not B4/B8/B11's saved first-skip value; no field, R28, R29 or local latch. | Restricting B2 to another member; publishing before member V10; using rollback snapshot for B2 | D48, D52 |
| A5-T126 | W1 initial-root refusal, **before any provisional skip** (rev-9 R8-3/U16-25, split from A5-T101): mandatory injected on every OS, the W1 pre-open path observation reports the allocation missing, a non-directory, a link/reparse entry, or a plain directory whose tuple differs from the post-open handle tuple; a warning precedes M's trigger. | No dependency read; a known link/reparse/non-directory root is never opened. Observed loss/change latches D54 (`query-failed/context-cwd@shadow:<slug>:<n>`). At M's trigger G1 refuses through the existing D46 refusal path: AE6 B1, the released `fail()` at M plus R29 `context-invalidated` (AE8), with no provisional skip, no saved snapshot and no invented advisory list. | Inventing a first-skip snapshot; reading dependencies after a failed W1 root check; treating W1 loss as absence | D48, D54 |
| A5-T127 | W1 identity ordering and mismatch (rev-9 R8-1/U16-23), mandatory injected on every OS and distinct from W2/W3's A5-T124: trace path observation, `os.OpenRoot`, handle observation, the rev-10 pre-read pathname recheck, dependency reads and phase-end observation at W1 (recheck-specific variants are A5-T135). Variant: the pre-open observation resolves plain directory A, then the pathname denotes a distinct plain directory B at open (a *lazy-prestat swap*: a stub that would resolve A's identity only on later comparison must not be accepted). Control: A stable throughout. | Order is exactly path observation → open → handle observation → pathname recheck → reads → phase-end observation → close (rev-10, U16-30); the pre-open tuple is resolved before open and never fetched after it; no `os.SameFile` call on a path-derived value. Swap: the tuples differ before any dependency read, D54 latches, nothing is read, W1 retains no identity. Control: W1 retains exactly the handle tuple equal to the pre-open tuple. | Resolving W1's first identity after open; comparing with `os.SameFile`; retaining B's identity as W1's; a dependency read before the comparison | D48, D54 |
| A5-T128 | W1 unavailable identity (rev-9 R8-1/U16-23), mandatory injected on every OS: the type read succeeds (plain non-reparse directory) but the identity cannot be obtained, separately (i) pre-open (unsupported `Sys()` type; on Windows a `FileIdInfo` `Find`/call failure or an all-zero ID, rev-10) and (ii) post-open (`Root.Stat(".")`/`Root.Open(".")` or its information call fails) and (iii) at the rev-10 pre-read pathname recheck. Contrast: an injected *different* valid tuple. | (i)/(ii)/(iii) local `evidence-unavailable` for every A3 claim that depends on this allocation, no dependency read, no D54 latch, no R30, and the ordinary verify is unchanged; (ii) closes the opened root and any auxiliary handle before returning. Contrast latches (A5-T127). Every auxiliary metadata handle closes before its observation returns. | Treating unavailable identity as equal or as instability; treating a differing tuple as unavailable; leaking an auxiliary handle | D47, D48 |
| A5-T129 | Would-pass single, nested E6, `--all` both orders; independently primary error and panic. After successful close and fresh Equal, fault the path delegate **before** its side effects; control runs the real successful delegate. | Fault receipt `failed` with injected error, exactly one call; separately check A still exists and is registered in this fixture. Control receipt `prune-completed`; check A absent independently. Same JSON/human reports, persistence, Go errors, CLI exits, E6 and aggregate behavior in both arms. Primary error/panic preserved; no retry or phase-close fault. A subsequently missing retained cwd cannot publish. | Propagating final-prune error, treating a receipt as external state, masking a primary failure | D47, D56 |
| A5-T130 | Prior-prune fault (rev-9 R8-2/U16-24), mandatory injected on every OS: the `ctx.createShadow` gateway returns `CreateShadowEnv`'s `shadow: prune prior: …` error (`gitutil/shadow.go:72-74`) for a verify with an earlier same-owner allocation. | The released failure path is unchanged: V7 "cannot allocate shadow worktree" block, V8/V10 skipped, exit as released; no W phase opens, no cleanup-owner outcome is created for an allocation that does not exist. Distinct from A5-T129 and from any close fault. | Converting it into a private-only outcome; opening a root; changing `CreateShadowEnv` | D47, D56 |
| A5-T131 | Triggered capture sensitivity (rev-9 R8-4/U16-25, separated from A5-T95): an earlier evidence-`none` member creates a base-tree-absent path before a later member's D46 trigger, as measured at helper level in A5-E21; variants with the late-capture mutation and with dependency-prefix `Root.Lstat` faulted (root checks/close successful). | Saved W1 absence admits the earlier legitimate creation; the late-capture mutation refuses `execution-present`; the faulted prefix refuses `execution-inconclusive` at the consuming gate. No byte-equality with an unfaulted run is asserted. | Capturing after earlier replay; asserting T95 equality for a consuming run; mapping a prefix fault to root loss | D48 |
| A5-T132 | Mandatory raw inputs on every OS at **reachable** W comparisons: (a) equal legacy volume/index, different valid Ex tuples; (b) equal legacy fields with failed `Find`/call, unsupported class, zero or all-FF ID; (c) equal valid Ex tuples and unequal legacy fields; (d) Unix Dev/Ino equal and different. First acquisition separately produces a valid tuple or error, not a comparison. | Real shared builder: (a) mismatch latches; (b) Local, never Equal; (c) Equal; (d) only the full Unix tuple compares. Trace single close of each acquired resource at the seam boundary; actual Windows close instructions are checked by T137 and exercised positively by T138. m1 makes (a) red. | Trusting legacy fields/GOOS, ignoring sentinels, or making a fake assert the real adapter's instructions | D48, D54, D56 |
| A5-T133 | Mandatory injected raw outcomes for **each reachable operation** of AE3's table at W1/W2/W3. W1 alone has a pre-read pathname recheck. Cover Continue, initial acquisition separately, path not-found/access/sharing/name-too-long, classification/ID failure, wrong type/link/junction/reparse, two valid IDs mismatching, `OpenRoot` not-found vs access/nonportable error, handle open/stat/ID/type/mismatch, phase-end path/type/ID and close. Combine observed mismatch with unwind close failure; independently fail a D47 Git query. | Latch retains first `query-failed/context-cwd@shadow:<slug>:<n>` even if close fails. Local (including lone close failure) has no latch/R30. Compare exact inner bytes `A3 requires physical evidence for dependency paths: evidence-unavailable: root identity in shadow-base@W1`; at W2 and W3 replace exactly `shadow-base@W1` with `closure-baseline@W2` and `closure-baseline@W3`, respectively. Discard earlier reads of a failed phase; no refill or retry. A failed D47 Git query latches independently. | Latching an access/ID error, overwriting first cause, inventing paths or W2/W3 pre-read rechecks, publishing partial reads | D48, D54 |
| A5-T134 | Local versus sticky (rev-10 R9-2/U16-28), injected at the raw-metadata seam on every OS, three separate fixtures: (i) genuine `fs.ErrNotExist` from `os.OpenRoot` after an Equal pre-open tuple; (ii) an inaccessible, `"not a directory"` or unsupported open; (iii) a post-open handle ID failure. Each is followed by a **later independent A3 attempt** in the same process: a later D46 trigger in the same run, and separately a later `--all` entry. | (i) Latches D54; the later attempt refuses `context-invalidated` (R29) and never regains A3. (ii) and (iii) are local `evidence-unavailable` for that allocation only; the later independent attempt, with its own successful allocation, admits and publishes normally (no R29 `context-invalidated`, no R30). | Making a local failure sticky; letting a latched run regain A3; conflating (i) with (ii) | D48, D54 |
| A5-T135 | W1 after Equal handle: pathname (a) distinct directory, (b) renamed away, (c) link/junction; (d) install B **before** the recheck, keep B in place **through its sampling**, restore A afterwards. Controls: stable, and separately only the last W3 ID query or close fails. | (a)–(d) recheck observes change and latches before any read; restoring A cannot clear it. Stable W1 order: fresh path → `OpenRoot` → handle → pathname recheck → reads → end → close. W bound 4+3+3, full success executes 10; last-ID/close fault can also attempt 10 but cannot complete W3. Ownership and binding costs excluded. | Dropping/reordering recheck; making an undetectable swap a required detection; equating count with success | D48, D54, D56 |
| A5-T136 | Real stale finalizer on each OS, bare owner and separately nested nonce owner: (i) B's prior prune removes A **before** A's unflagged precheck; (ii) A and distinct later B both registered (test-side later-timestamp worktree add); (iii) file at A's spelling; (iv) distinct pre-created ordinary directory with marker at A: once seen by W, separately introduced after last W with no intervening publisher. Run A's finalizer. | Receipts respectively `absent` (zero Git), `prune-completed`, `not-owned`, and `not-owned` in both (iv) arms. Separately check (i)/(ii) A gone; B present and registered, its own `--show-toplevel` matches B and `status` succeeds. In (iii)/(iv) replacement file/directory and marker contents as applicable survive; no delegate. W-seen case uses flag, late case fresh unequal tuple. m4 selects B in (ii). | Resolving owner-to-newest; deleting a marked replacement; attributing removal from nil; substituting a fake | D47, D56 |
| A5-T137 | On every OS run D56's positive operand/data-flow source guard on real adapter files irrespective of build tags. Mutation inventory, in D56 order: m1 `a3TupleFromRaw` legacy tuple; m2 `a3CheckOpenedRoot` late path operand; m3 `a3CaptureW1` missing recheck; m4 `(*verifyRunContext).pruneShadowAt` owner-to-newest; m5 `windowsRootMeta.closeDot` wrong close owner; m6 `windowsRootMeta.pathOpen` missing no-follow flag; m7 `a3BindContext` registration read after the bracket (rev-12); m8 `a3SpellingPreflight` entry stage skipped or folded (rev-13); m9 `a3EstablishRootCommon` establishment comparison alone skipped; 6a intact (U16-61); m10 `a3BindContext` step-6a root-common freshness omitted or replaced by the positive establishment result (rev-15). | Shared m1 → T132, m2 → T127, m3 → T135, m4 → real T136(ii), m7 → T141(e′)+(g), m8 → T142(a′)/(c), m9 → T142(b′) foreign, m10 → T144(a)–(c) (behavioral, not this guard). Adapter-only m5/m6 → T137 itself on all OSes. Unmutated guard verifies required operations, constants, flags, same-handle operands, ID validity and ownership, accepts only the stated safe encoding/ABI conversions and distinguishes them from calls. Native T136/T138 remain positives, not substitutes for the guard. | A name-only allow-list; demanding fake traces of bypassed wrappers; inspecting source twice instead of running shared behavior | D56 |
| A5-T138 | Required native identity positive on each CI volume, including Windows: real adapters, clean landed fixture with successful reset actually reaching W3. | Valid distinguishing source on all samples (Windows non-sentinel `FileIdInfo`; Unix `Stat_t`). Allocation tuple acquired; all required comparisons Equal; 10 W observations separately from D47 costs; fixture publishes. Unsupported volume or failed call **FAILs**, never SKIPs. | Inferring Equal from GOOS/legacy fields; skipping or substituting injection | D48, D56 |
| A5-T139 | Ownership trace on every OS: dormant/forward, vetoed before W, early V7 and nested unwind. Acquire once immediately after every successful create. Exercise invalid original tuple (later valid ID is not a refill), lexical veto of cleanup pathname, wrong type/reparse, previously flagged A now back to its original ID, missing, mismatched and locally unreadable pre-delegate ID/close; independent B behind A's run latch. | No W event substitutes for acquisition. Lexical/known loss veto before fresh observation; fresh absence → `absent`, mismatch/type/reparse → `not-owned`, missing original/failed observation → `identity-unavailable`, gate error → `gate-refused`. None delegates. B can delegate once on its own clean flag and valid Equal with handle already closed. Public behavior and first cause unchanged. | Using the run latch for ownership; late ID fill; delegating while a handle is open, or after uncertainty | D47, D56 |
| A5-T140 | Deterministic **real Git** interleaving on all OSes, bare and nested owner: one test barrier after A's final Equal **and close**, before path delegate. Invoke normal same-owner `CreateShadowEnv` for later B; observe A already gone **before** resuming A's unchanged delegate. No sleeps, retries or fake return. | One nil delegate, receipt `prune-completed`, never a removal attribution. Independently A is absent, B is registered, its top-level equals B and `status` succeeds. Contrast T136(i): already absent at precheck → `absent` with no delegate. | Attributing deletion to A's finalizer; conflating absence before and after the check | D47, D56 |
| A5-T141 | Bind initial admission and per-consumer publication, with real registered A and a completed-phase cached child. Two independent consumers of the same cache entry; count actual cwd/argv and both endpoint samples each time. After child's last W, before parent finalize, keep the pathname present: (a) substitute ordinary directory under main repo, (b) keep A's directory and ID but remove its `.git` file, (c) substitute another live linked worktree that is a distinct allocation: the fixture keeps A's directory object allocated elsewhere (for example renamed aside), so the substitute cannot reuse A's ID, and asserts with the AE3 adapter before publication that the held object still carries A's tuple and the substitute's differs; a substitute that reuses A's ID and reproduces the binding bytes and registration is AE3's disclosed ID-reuse residual (Identity lifetime), not a (c) expectation. Independent fixture queries show clean config/replace/grafts despite wrong discovery; no production query after known ID mismatch. (d) Inject local ID failure separately at each bracket endpoint. Also cover nonzero query exit, malformed/changed stdout, wrong `commondir` or backlink, and clean admission with main and linked caller roots. Rev-12 (U16-41), each at admission and at a cached-child publication: (e) static wrong `commondir` naming another valid repository's common dir, in place before the first Equal; (f) static wrong `gitdir` backlink; in both, a fixture-side assertion shows the binding query's stdout byte-identical to the healthy bytes and clean config/replace/grafts answers; (e′) as (e) but restored by an injected hook after the last Equal. (g) Record one ordered trace of real operations (Equal endpoints, probes, query, parse, each `commondir`/`gitdir` read and resolution, commit) for admission and publication. | Store initial binding only after both Equals and registration checks. (a)–(c) set this allocation's loss flag and D54, no disclosure, promotion, rebind or W refill; (b) catches wrong Git bytes despite Equal IDs, finalizer vetoes on flag. Later independent attempt sees sticky cause. (d) local-only: no publication/latch/R30/cache poisoning. Bad initial bracket leaves no binding; on a **publishing** Local a different consumer with clean bracket succeeds. Own-only publishing Local restores frozen first skip; inherited-only vetoes E6. Failed query latches, affirmative changed bytes/foreign registration flag A too. Assert no W call at publication; +1 Git/+2 observations per successful admission/revalidation in addition to original probes. (e), (e′) and (f) set this allocation's loss flag and D54 via step 6, never through the bytes; no binding stored, no publication, finalizer `not-owned`. (g) trace order is exactly D47's steps 2–8; every registration read precedes the closing Equal and nothing but pure comparison follows it; a refusal stops the trace. | Trusting enclosing discovery, directory alone, or a stale binding; accepting foreign registration; caching brackets; poisoning independent consumers; m7 (registration read after the last Equal) turns (g) and (e′) red | D47, D54, D56 |
| A5-T142 | Caller-spelling preflight (U16-42, U16-47, U16-51, U16-54, U16-59). (a) Injected on every OS: the link-stage seam returns a different spelling for a healthy, canonical, real linked allocation; separately it returns an error. (a′) Injected raw case on every OS (rev-13; seam rev-14): the link stage returns the input unchanged and the injected listing seam returns, for one ancestor, a stored name differing only in ASCII case; separately only in Unicode normalization (NFC vs NFD); separately a listing error; plus Windows-shaped inputs run through `a3VolumeKind` and the Windows separator model on every OS (lower-case drive letter at the link stage, an 8.3 component absent from the listing, UNC, `\\?\` and `\\.\` volumes), each asserting that the seam was consulted (no vacuous pass); a parent needing two names is opened and closed once. (a″) Native Windows only: `a3VolumeKind` agrees with `filepath.VolumeName` on the same inputs. (b) Real symlink alias where the platform provides one: a caller root under macOS `/var` (physical `/private/var`), or on Linux a test-created directory symlink above a real root; optional on Windows. (b′) Real linked-worktree caller (rev-14), reviewer layout `rev13_common_review_test.go:12-61`: caller root R is a worktree of `other`; R's gitfile reads `gitdir: <d>/main/.git/wl/<name>`, with test-created symlink `<d>/main/.git/wl` → `<d>/other/.git/worktrees` and `commondir` `../..`; Git works in R. Healthy variant: the shadow is created from R and registered under `other`. Foreign variant: before admission the shadow keeps its directory ID and its `.git` is repointed to a registration of `main` (`main/.git/worktrees/foreign`, `commondir` `../..`, backlink to the shadow's `.git`). (c) Real case alias on a case-insensitive volume (macOS default APFS; D56 partition): repository created as `PhysicalRoot`, caller root spelled `physicalroot`, nested-nonce owner `alpha.overlap-1234abcdef56` as in review probe `rev12_review_test.go:12-43`; the leaf first asserts that `EvalSymlinks` returns the alias byte for byte. (d) Canonical positive controls: the same fixture spelled `PhysicalRoot`, and a canonical root containing a mixed-case and an NFD-named stored component; the NFD positive is asserted at the CI Git version, not at the 2.36 floor. Positive fixtures elsewhere keep canonical roots. | (a)–(c) and (b′): admission refuses locally before the first Equal, any shadow probe or the binding query (zero binding Git processes, zero bracket observations): V7 is the released failure plus `; historical closure (ADR-013 Amendment 5) could not explain it — query-failed: context-cwd@shadow:<slug>:1: noncanonical-root` (error, listing-error and UNC variants: `identity-unavailable`). `lost` clear, no D54 latch, no R30; a later independent A3 attempt is not sticky-refused. The finalizer runs its own fresh Equal: private receipt `prune-completed`; external postconditions asserted separately (directory absent, registration gone; in (c) no nested-nonce leftover). In (b′) both variants refuse at the run-start uncleaned root-common establishment check with `noncanonical-root`: no binding is stored or published, and the allocation yields no R25, R27 or R28. Cleanup follows the existing finalizer and D53 rules: `lost` is clear and the fresh Equal holds (the directory ID is unchanged in both variants), the unchanged path delegate returns nil, receipt `prune-completed`; external postconditions asserted separately (allocation directory absent; in the foreign variant `main`'s foreign entry `main/.git/worktrees/foreign` stays in place, its directory identity and every file name and byte unchanged, and is not removed by A3 — the generic “registration gone” postcondition does not apply to it). (d) passes both stages and admits; the binding proceeds. A real foreign `commondir` (T141(e)) under a canonical root still sets loss. | Treating the spelling as loss (receipt `not-owned`, leftover); dropping the entry stage or comparing folded or normalized names (m8: (a′) and (c) red); skipping the uncleaned root-common comparison (m9 alone: foreign (b′) reaches the first Equal and intact 6a latches `query-failed/context-cwd@root`, without storing or publishing a binding; red for reaching the bracket and setting the latch instead of a pre-Equal Local with zero observations. Healthy (b′) independently loses at step 5, receipt `not-owned`); authorizing, repairing, case-folding or following a candidate; storing or passing the resolved spelling; running the preflight after the first Equal; reusing it at publication | D47, D53, D56 |
| A5-T143 | Publishing-Local report goldens (U16-43), JSON and human, real renderer: (a) ordinary parent, inherited A3 child D (cached pass with disclosure) plus ordinary sibling S; S's publishing bracket returns an injected local ID failure at its last Equal, while D's passes. (b) The same with the parent P's own retained context (`self`, `shadow:P:1`) failing its bracket and D's and S's passing. (c) A subsequent clean consumer in the same `--all` run consuming the same cached D and S entries. | (a) `S` is the first failing context in D54 order: assessment `invalid-or-missing-evidence`/`eligibility`, S's row `failed_rule` `E6` with detail `its own same-run verify passed, but historical closure (ADR-013 Amendment 5) cannot rely on it — query-failed: child:S context-cwd@shadow:S:1: identity-unavailable`; D's row has no `closure_explanations` and no failed rule; no R25/R27/R28/R30; V8 remediation from the released builder; `schema_version` 1.4. (b) Report-wide detail `historical closure (ADR-013 Amendment 5) cannot rely on this run's evidence for descendants D, S — query-failed: self context-cwd@shadow:P:1: identity-unavailable`; no row gains a failed rule, none carries `closure_explanations`. (c) Brackets pass; publishes D's disclosure and R25/R27 as released + D55. In all three: memo/cache entries unchanged byte-for-byte, no second verify of D or S, no latch. | Keeping R25 or a stale disclosure; failing D for S's context; naming a non-candidate; R30, cache mutation or rerun; a contradictory D55 disclosure | D54, D55, AE8 |
| A5-T144 | Caller root-common: transitions (a)–(c), relative/CRLF and reader controls (d)–(e), constructor order (f), raw operands (g), independent comparison (ii) (h), I/O/form and reader bounds (i)–(j), last sample (k). Fixtures and assertions below are part of this row. | A class frozen before capture renders locally per allocation; 6a after positive establishment latches at root. Assert the detecting admission's R29, the dependent publisher's D54/R30 renderer and memo state, then later `context-invalidated`; no rebinding or allocation loss from 6a alone. | m10 → (a)–(c) at its first bracket divergence (past 6a to the closing Equal and store, or to the step-8 byte comparison); a byte cache misses (b); omitting only comparison (ii) misses (h); lazy establishment, prefixing an ambiguous operand, or substituting the U16-43 Local renderer each fails its own leaf. | D47, D53, D54, D56 |

**T144 fixtures and oracles** (one test row; real Git except at the
named seams). Each negative arm starts a fresh run unless a later
consumer of that *same* run is specified.

- **(a) Between allocations; (b) unchanged bytes.** Keep the two
  reviewed fixtures (`rev14_repair_test.go:201-260, 347-404`).
  Establish a linked caller R under `main`, admit A, then apply the
  persistent transition outside every bracket. In (a) change R's gitfile
  target to `main/.git/wl/<name>` where `wl` links to `other/.git/worktrees`
  and `commondir` is `../..`. In (b) replace the initially plain `wl`
  directory with that link and assert both caller metadata files still
  have their original bytes. Git now uses `other`, while HEAD and the
  lexical `main/.git` are unchanged. B keeps its allocation ID and has
  a `main/.git/worktrees/foreign` registration with a matching backlink.
  Assert steps 5 and 6 pass,
  comparison (i) at 6a refuses `noncanonical-root`, and the bracket
  operation trace shows neither step 7 nor store (m10's divergence). At the detecting D46 trigger with no pending
  dependent result, expect exit 2, `failed_at = parent-landing-drift`,
  V7's R29 `query-failed: context-cwd@root: noncanonical-root`, V8/V10
  skipped, no R30 or assessment. First cause `query-failed/context-cwd@root`
  stays latched. No binding for B, no R25/R27/R28. In these stable-ID
  arms cleanup has its own fresh Equal and `prune-completed`; separately
  assert B's directory is absent and `main`'s foreign entry remains.
- **(c) Retained publishing consumer and renderer.** Admit B with a
  healthy `main` registration, cache the child's A3-dependent pass, then
  change R as in (a) before an inherited-only parent publishes using
  that child. Keep inventory and HEAD stable; earlier probes pass. The
  retained bracket refuses at 6a; its operation trace shows neither the
  step-7 Equal nor the step-8 byte comparison (m10's divergence). The old binding is not updated, no
  new result is accepted, and B's `lost` stays clear. Render the
  **detecting parent** using production JSON and human renderers:
  exit 2, `failed_at = snapshot-unstable`; V7/V8/V10 each failed,
  not skipped, reason cleared, R30 with detail
  `historical closure revalidation probe failed (context-cwd, noncanonical-root, root)`
  and D54's target/member list. No `overlap_assessment` field (not a
  rebuilt eligibility assessment), closure disclosures, promotion,
  R25, R27 suffix or R28. Assert the human remediation matches that
  R30, not the Local consumer-veto wording. Inspect private state too:
  A3-dependent cached passes are failed, `currentClean = false`, no
  disclosure; cached `closureMemo` successes cannot be consumed or
  refilled. Do not rewrite an already returned child's report. On the
  next D46 attempt in the same process, even with clean probes, exercise
  both a cache hit and a fresh path: exit 2, `parent-landing-drift`,
  R29 `context-invalidated` naming `query-failed/context-cwd@root`, no
  A3 admission/publication. No second verify or partial promotion.
  At context close, after the cache invalidation, B's cleanup takes its
  own fresh Equal, dispatches on B's captured path and records the
  private receipt `prune-completed`; separately assert B's directory is
  absent. Do not assert that every registration was pruned; the
  foreign-entry exception of (a)/(b) is unchanged.
  Repeat the renderer/memo assertions on every OS by injecting the
  caller-reader mismatch at 6a, not a prebuilt report or latch; that
  injected renderer-only arm has no physical cleanup assertion. T143's
  unchanged-memo Local renderer is the contrasting control.
- **(d) Relative; (e) framing.** Use a relative gitfile (hand-written
  on every Git version; also Git-written with `worktree.useRelativePaths`
  where supported) and relative `commondir`. With LF, CRLF and LF-CR-LF
  endings on both files, require establishment, admission and publication
  to succeed. Negative on **every OS**: after genuine clean root admission
  supply an interior CR, LF or NUL through the injected reader, to each
  field separately. No CR-bearing filename or failed root Git command
  is needed. At establishment expect frozen `noncanonical-root`, not a
  root cause: at two allocations assert the local D53 detail
  `context-cwd@shadow:<slug>:<ordinal>: noncanonical-root` with each
  allocation's own label, no bracket, loss or latch. In a separate
  healthy run inject the same bytes only at 6a: first cause
  `query-failed/context-cwd@root`, class `noncanonical-root`, no loss.
- **(f) Constructor trace.** Record production operation entry and
  completion. Assert floor → root selectors/config/rewrite success →
  establishment (once, outside all brackets) → inventory → facts →
  HEAD capture → enumeration → first allocation/admission bracket.
  The eligible no-allocation arm still establishes. A prior ordinary
  root admission failure instead records zero establishment reads,
  continues ordinary verify unchanged, and keeps its specific first
  admission cause at D46 (not a frozen reader error or later 6a).
- **(g) Raw operand classification.** Run the pure classifier with
  both platform policies on every OS; exercise both fields through the
  reader at establishment and 6a. On Windows-policy inputs `C:x`,
  `C:`, `\x` and `/x` refuse `noncanonical-root` **before** any prefix
  or target resolution. UNC/device operands retain `identity-unavailable`.
  Assert the selected base and uncleaned bytes for ordinary relative
  and fully qualified admitted drive operands; test both separator
  spellings. On POSIX, `/x` has no prefix, `C:x` and `\x` are relative.
  A native Windows leaf uses an ordinary drive-rooted temp fixture and
  the production Windows reader/dispatch: verify relative and fully
  qualified targets select the correct base in each field and the
  ambiguous inputs refuse without any target read. No symlink, mapped
  drive, UNC access, privilege or optional skip. The same refusal
  class is local on establishment and sticky at `root` on 6a.
- **(h) Comparison (ii) alone.** Establish with a canonical `main`
  caller. After allocating B but before its admission bracket, switch
  only the caller to a second canonical, symlink-free linked worktree
  view at the same path with the same HEAD and different common
  directory. B and its genuine `main` registration stay unchanged.
  Assert steps 5/6 pass, **both** uncleaned resolutions equal their fresh
  cleans, and only the fresh-clean-common versus retained-common
  comparison refuses. Expect `query-failed/context-cwd@root`,
  `noncanonical-root`; the retained path is still `main/.git`, no new
  binding, publication or loss. Skipping comparison (ii) alone would
  store B's binding; this control needs no new mutation number.
- **(i) Read error and changed form.** Use the reader seam on a healthy
  root. A read/short-read error at establishment freezes the
  `identity-unavailable` Local; check two differently labelled
  allocations, no latch or loss. In independent runs after successful
  establishment, inject a caller read error, or switch the observed
  `.git` form from gitfile to directory with the *same* common path.
  The former yields `identity-unavailable`, the latter
  `noncanonical-root`: both latch `query-failed/context-cwd@root` at
  6a without storing a binding, publishing, or setting `lost`.
- **(j) Reader bounds before trimming.** At the seam pad a valid gitfile
  with LF bytes to precisely `1 << 20` bytes (passes); one more LF
  refuses even though the framed target would be unchanged. A missing
  `commondir` in the canonical main-directory layout uses its admin
  directory. A present zero-byte or terminator-only file does not.
  Exercise negatives at establishment and, independently, after positive
  establishment at 6a; expect local versus root-sticky `noncanonical-root`
  respectively, never an absent-file fallback or `lost`.
- **(k) Last sample.** In an otherwise clean trace, change only the
  caller view immediately after a successful 6a, before step 7, and
  leave it changed. That bracket takes its closing allocation Equal;
  assert no subsequent caller read in it. The next consumer that reaches
  6a detects the continuing change. Without such a sample no detection
  is promised; the test does not require polling or a post-Equal read.

## Amendment 5 — consequences

- **Synthetic reproductions.** By reading and measurement, the synthetic
  F at its own landing, D at the tip and F at the composed tip should pass
  (A5-T1–A5-T3), each with a mandatory warning. F at the composed tip
  also discloses D's explanation in its overlap result (D55). The
  disjoint control is unchanged, and the unrecorded edit stays red with a
  specific commit.
- **Downstream.** A3 alone is not claimed to make the downstream stack
  verify. It removes the `parent-landing-drift` fail-fast, which hid a
  second blocked member in Fusion (A5-E5), and exposes T's own checks,
  which v0.22.0 never reached. Upgrading the binary is the only change
  the repository needs for that. A5-T10 records what actually happens.
- **Refused cases** gain an R29 reason naming the commit and path. Exit
  codes and `failed_at` are unchanged.
- **Cost.**
  - At most three pre-capture processes per floor-eligible run (one
    config-name query and two rewrite queries); a selector-name refusal
    spawns none. This replaces the lazy rev-2 gate.
  - At most **four** admission processes per newly allocated shadow:
    config/replace/grafts plus the binding query. At publication, at most
    three for the caller-root context and four **per retained context
    per publishing consumer**, even for a cached child. The two fresh
    Equal endpoints of each binding bracket are not W reads; neither
    is the allocation tuple, the caller-spelling preflight or the
    finalizer precheck (AE9). Rev-12 encloses the admission probes and
    registration reads in the bracket without adding a process. HEAD revalidation is
    shared with overlap's existing check. Until context close, budget
    for the **sum of retained worktree checkouts and indexes**, not just
    context IDs. Same-owner cross-process prune can force a conservative
    withdrawal even without a history change (D47).
    No added whole-repository tree scan; D48 scans captured artifact
    paths for its conservative report envelope.
  - A blocked member costs at most 1 (`diff-tree`) + 2 (start ladder) +
    3 × 32 = 99 Git processes.
  - Unicode flags and byte escaping add no process. These are incremental successful-proof
    estimates, not a cap on inherited evidence classification.
  - From the measured components, the estimate is about 1 s for Fusion and
    1.5–2.5 s for the client **before** rev-4 per-context revalidation
    and path preflight; those costs are unmeasured. No revised native
    runtime claim is made.
  - The rev-6 alias step adds, per D46 attempt, at most one `ls-tree`
    per distinct ancestor tree object of the execution set, and one
    `Lstat` per tree-absent prefix at each witness point. Its lexical
    stage adds no process. Native cost is unmeasured; the A5-E20
    transcription ran in 0.27 s, including fixture setup.
  - **Rev-7 (R6-8, AE9).** The `99` figure counts Git processes of the
    D47–D51 proof only. Process counts are not total work: listing bytes
    scale with the width of each read ancestor directory (measured 284
    versus 18,176 bytes for 4 versus 256 records), sibling matching
    with entries × visible forms × skeleton length, sorting with
    `N log N`, and memory with retained listings plus at most 3K
    observations per allocation. Physical capture is **dormant cost**:
    at most K `Root.Lstat` calls per phase (3K per allocation) on every
    allocation of an A3-capable run, including runs that never trigger,
    and zero Git processes. No native timing is claimed.
- **What stays red.** Absences that are not fully proven stay red:
  - any unrecorded footprint change, including one squashed into a
    recorded landing;
  - `A`/`D`/`T`/mode changes, and a footprint path that becomes a
    directory;
  - merges, and a walk past a shallow boundary;
  - replaced or grafted history, even when replacement is switched off by
    configuration;
  - non-ASCII or non-canonical A3 dependency paths, and paths with an
    alias hazard (`path-alias-hazard`), a relative GLOBAL
    or SYSTEM config selector, unsupported selection in any used context,
    and A3 attempts after observed instability (not after a local discard);
  - duplicate-equivalent, stale, rejected, unapplied, `upstream_merged`
    and in-progress explaining features;
  - walks past the bounds.

  The remedy for those is outside A3: record the change through the
  normal producers, fetch the missing history, or verify in a clone
  without replace refs. Never hand-write trailers (M1/M2).
- **What changes in the ADR.** D13's block row (D52), and the additive
  disclosure in Amendment 2's E6 candidate output and Amendment 3's R27
  (D55). D12, D14, D40–D43, every E1–E6 condition and P1–P10 are
  unchanged as conditions. D49 also corrects the shared E-series Unicode
  filters and include encoding in both correction directions; D54
  extends publication revalidation transitively and latches observed
  instability for A3 only.
- **Freshness gap.** A later edit to X's artifacts leaves T's persisted
  record untouched until the next verify (D55). This is stated in R28.
- **Alias over-refusals (rev-6).** The alias step deliberately refuses
  some paths that would be safe on a given host. These only withhold
  A3's explanation; the outcome is today's `parent-landing-drift`:
  - a non-ASCII sibling whose skeleton matches, such as `日本.md` beside
    a dependency `readme.md`;
  - device and short-name spellings such as `aux.go`, `con.txt` and
    `x~1`, on every host;
  - any `\`, any non-leading `:`, and trailing `.` or space;
  - case-only renames and case-variant paths across features, through
    `dependency-collision`;
  - symlink, gitlink and type-mismatched dependency paths;
  - an empty directory created by `ensure-directory`, which is absent
    from the snapshot tree but present on disk at W2;
  - glob names on a host that cannot create them, through
    `execution-inconclusive`.
- **Physical-evidence over-refusals (rev-7).** Also only withholding
  the explanation:
  - a sparse or partially materialized shadow that omits a relied-on
    tree-present path (`execution-missing`), even when V10 would not
    read it;
  - a nested repository or other residue the shared reset leaves under a
    relied-on path (`execution-present` at W3);
  - a relied-on name observed through a symlink, junction or other
    reparse point (`execution-type`);
  - any non-ASCII entry whose prefix before its first non-ASCII run
    folds equal to a dependency component, such as `readme–old.md`
    beside `readme` (Deviation 3);
  - a missing, partial or unsupported observation
    (`evidence-unavailable`), and an E6 candidate whose own or
    consuming execution lacks a complete record (consumer veto).
- **Physical-evidence limits (rev-7).** AE3 proves presence and physical
  type, or absence, of each relied-on name in the identified allocation
  at W1, W2 and W3. It does **not** prove that file bytes equal the
  blob (checkout filters, EOL conversion), that a present name's on-disk
  spelling equals the tree entry, or anything about writers to the
  private allocation between phases. Ordinary clean rows make the same
  assumption. No native Windows evidence exists yet; D56's future
  blocking step is required before release.
- **Phase-scoped handles (rev-8).** Allocation/record retention does not
  retain observation handles. D47 discloses a reasoned Windows
  same-owner-prune obstruction during each bounded observation phase,
  even on ordinary paths; existing Git subprocess cwd intervals are
  source-verified, not evidence of identical sharing or contention.
  No concurrent ordinary-path parity or native Windows execution is
  claimed here. T122/T123 require real between-phase replacement and
  cleanup/allocation positives in the future blocking step.
- **Resolved identity and private cleanup outcome (rev-9).** Each W
  phase makes three short identity observations (rev-10: four at W1;
  on Windows, metadata handles closed before return), adding fixed per-allocation work but no
  Git process. Mismatch latches, unavailable identity refuses locally, and
  neither is detected between observations. A failed own final prune is
  recorded privately and never reported as removal; public verify output,
  persistence and exits stay as released. The Windows API feasibility is
  reasoned from Go 1.26.5 source, not executed.
- **Distinguishing identity, one outcome table and captured-path cleanup
  (rev-10).**
  - Equal now needs a `FileIdInfo` (Windows) or `Stat_t` (Unix) ID from
    the same no-follow object. Legacy 64-bit indexes never authorize
    Equal.
  - W1 regains its pre-read pathname recheck; W capture alone makes at
    most ten identity observations (full success executes 10). On
    Windows, that means up to seven short metadata handles and three dot
    files, each closed before its observation returns.
  - Only affirmative root loss or change latches; access, sharing,
    unsupported and ID failures refuse locally, and a later independent
    A3 attempt is unaffected.
  - Verify targets the frozen pathname rather than whichever same-owner
    shadow is newest. That fixes selection of a different path, not
    ownership of its present occupant; rev-11 adds the latter check.
  - ID reuse after deletion is disclosed, not proved absent.
  - All Windows behavior is reasoned from Go 1.26.5 source, not
    executed. The A5-T136 and A5-T138 native leaves are required in the
    future blocking step.
- **Ownership, binding and refusal (rev-11).** A delayed finalizer with
  known loss or no positive ownership evidence leaves the path alone;
  bare-slug leftovers can be reaped by the next released prior prune,
  nested-nonce leftovers can persist until manual removal. A nil
  delegate returns only `prune-completed`. Last-check-to-delete substitution,
  same-microsecond recreation/ID reuse and replace-and-restore inside a
  Git binding bracket remain possible. A local bracket fault withholds
  publication for this consumer; a foreign Git context invalidates the
  run's A3 evidence. None is a new public final-prune error. T95 measures
  equal full counts **with D47 on**; T118 separately accounts for the
  extra admission calls versus release. No native A3 run is claimed.
- **Bracket, spelling and late Local (rev-12).** Registration reads now
  decide inside the Equal bracket, so a foreign `commondir` or backlink
  present at the step-6 registration read latches (a difference first
  present after step 6 is not sampled by that bracket); a replace-and-restore
  wholly inside the bracket remains the accepted residual. A3 is
  unavailable when the caller root is spelled through a symlink,
  junction, short name, non-canonical case or other alias (for example
  macOS `/var`): admission refuses locally with `noncanonical-root`,
  without loss, and cleanup proceeds on its own Equal; operators should
  run verify from the canonical root. A publishing Local withdraws a
  multi-descendant assessment as a whole rather than keeping part of an
  A3 explanation, so an ordinary sibling's transient metadata fault can
  cost the whole promotion in that report; a later clean consumer is
  unaffected. T118 now compares release and candidate only after an
  explicit 1.3 → 1.4 lift. None of this is executed A3 behavior.
- **Spelling by directory entry (rev-13).** The preflight now also
  refuses case and Unicode-normalization aliases that `EvalSymlinks`
  returns unchanged on Unix (measured on macOS by review `1a10d55f`), so
  such a root gets the local `noncanonical-root` refusal and a
  fresh-Equal cleanup instead of a latch and a leftover. It costs one
  directory listing per ancestor per allocation, proportional to
  directory size (the shadow directory grows with retained
  allocations). A3 is also unavailable below an ancestor the process
  cannot list (for example a traverse-only directory) and on a UNC or
  device Windows volume (`identity-unavailable`). A case- or
  normalization-only rename of an ancestor after the preflight is not
  rechecked: Git then reports different bytes and the allocation
  latches as loss, which is conservative (a leftover, never a pass).
  Windows and Linux behavior is reasoned from Go 1.26.5 source, not
  executed.
- **Root-common and alias limits (rev-14–rev-16).** A caller whose trusted Git
  metadata reaches its common directory through a non-Git symlink
  cancelled by `..` now refuses locally (`noncanonical-root`) instead of
  binding against a lexical neighbour repository; establishing
  `<root-common>` costs up to two caller metadata file reads, once in the
  eligible constructor, and one or two
  extra `EvalSymlinks` once at run start, after successful ordinary root
  admission, before capture. Each reached 6a rechecks it (at most two
  caller metadata file reads, bytes proportional to their lengths, and
  two uncleaned resolutions; `commondir` has no fixed ceiling, though
  normal repository metadata is typically small); an
  observed change to the common directory latches root instability.
  Change-and-restore between samples may escape detection. A change after
  the last 6a in a bracket is not sampled there, even without restoration;
  only a later reached 6a, if any, can detect the continuing change by
  this check. There is no monitoring, lock or post-Equal read.
  Listings are one per distinct parent. The stages still do not detect
  every volume, mount or firmlink alias (for example macOS
  `/System/Volumes/Data`; Linux bind mounts untested): when Git reports
  a different top-level spelling, step 5 latches conservatively (a
  leftover, never a pass), as A5-T88/A5-T121 record. T142(d)'s NFD
  positive is asserted at the CI Git version only, not at the 2.36
  floor.
- **Residual outside A3.** Released verify without an A3 trigger keeps
  the alias false pass the rev-5 review measured: V10's exact-case
  absence plus shadow replay. Confirmation 11 and U16-11 keep shared
  D18, V10, `BlobAtTree`, recipe replay and #30 unchanged. A3 never
  relies on that answer; fixing it for ordinary verify is a separate
  follow-up, not part of this slice.

## Amendment 5 — operator questions

None are open. Every choice the rev-1 draft bound to a recommended answer
was confirmed or decided by the operator on 2026-11-29 (status block),
edge-less X was accepted the same day (D50), and confirmation 11 on
2026-11-30 requires refusal without shared D18/V10 repair. The
supervisor answered the rev-4 review questions under U16-4–U16-8, and
decided the rev-5 review's R5-1 and Q1–Q3 under U16-11 (alias admission,
`path-alias-hazard`) and U16-12 (the cite range). Rev-6 resolves the
remaining design choices itself and records them in D48: reusing
`object-missing`/`query-failed` for an unavailable listing, the
pairing of trees and paths, gates G1–G2, and two deviations.
Rev-7 applies the supervisor's binding answers U16-14–U16-18 to the
rev-6 review's R6-1–R6-9 and Q1–Q5 and resolves the remaining drafting
choices itself (AE1–AE9): the private execution record, confined
`os.Root` observation, W3, the AE6 branch table, the both-direction
consumer gate, ten sub-reasons under 25 tokens, the non-ASCII-run prefix
(Deviation 3) and D56's future Windows step. The operator was asleep;
each choice is the more conservative option and is open to the next
review. One phase-boundary choice is explicit: G3 consumes G2's complete
tree expectations and W3's actual observations without a new tree read;
lost expectations refuse locally. Lazy tree reads for an ordinary
contributor belong to E6, not to a reconstructed past G3. This preserves
the OID-read bound and never substitutes tree availability for physical
evidence; T108/T114 distinguish these cases.
The v0.23.1 follow-ups in D57 are future work, not open questions.

## Amendment 5 — references

Source cites are at `f0bd7ba592ac1fcfb120c73b7c56204197c14b77`;
rev-3 cites were revalidated at `ba472d0`, rev-4 cites at `97ce228` /
`12a3123`, rev-5 cites against the unchanged source at `bfc5a84` /
`61877ba`, and rev-6 cites against the unchanged source at `dca4a8d`.
Every Amendment 5
`verify_anchored.go` cite has a ledger row
pinned to `f0bd7ba` (`internal/workflow/verify_anchored_cites_test.go`).
From rev-19, every pre-existing cite keeps that pin (rev-19 restored the
`trailers.go` cites that rev-18 had remapped), although several cited
production files changed later (see the Amendment 5 status). Only
passages that name another commit (the implementation adjudication maps,
D49 “Platform argv encoding” and D56 “Release comparator host Git”) use
that commit's coordinates.

- `internal/workflow/verify_anchored.go`:
  - target evidence overwrites `verify_anchored.go:222-224`,
    `verify_anchored.go:230-232`, `verify_anchored.go:238-240`;
  - shadow root `verify_anchored.go:481-495`;
  - promotion block and R27 `verify_anchored.go:336-337`;
  - `replayAnchor` `verify_anchored.go:513-516`;
  - drain `verify_anchored.go:518-521`, fail-fast return
    `verify_anchored.go:522-523`, snapshot error
    `verify_anchored.go:526-537`, main phase `verify_anchored.go:539`;
  - later returns `verify_anchored.go:578`, `verify_anchored.go:594`,
    `verify_anchored.go:602`, `verify_anchored.go:635`,
    `verify_anchored.go:638`;
  - historical apply check that could not run
    `verify_anchored.go:614-621`, `terminalEvidencePhase` return
    `verify_anchored.go:622`;
  - `arbitrateClosure` `verify_anchored.go:667`, `fail()`
    `verify_anchored.go:674-683`, state switch
    `verify_anchored.go:699-712`, M's evidence `verify_anchored.go:714`,
    `verify_anchored.go:716-723`, `verify_anchored.go:725-729`,
    `verify_anchored.go:726`;
  - ladder `verify_anchored.go:730-739`, **block**
    `verify_anchored.go:740`;
  - member V10 and baseline `verify_anchored.go:749-763`, `continue`
    `verify_anchored.go:765`, evidence none `verify_anchored.go:768-800`;
  - `memberLandingInAnchorHistory` `verify_anchored.go:834-859`;
  - `memberLandingDriftRemediation` `verify_anchored.go:867-889`, its
    exact filter and query `verify_anchored.go:872-883`.
- `internal/workflow/verify_landed.go`:
  - `failed_at` constants and vocabulary `verify_landed.go:70-97`;
  - advisory codes `verify_landed.go:98-113`;
  - `VerifyRepositoryInfo` `verify_landed.go:156-163`;
  - `inventoryInstability` `verify_landed.go:479-545`;
  - `evidenceMemo` `verify_landed.go:603`;
  - `classifyEvidence` `verify_landed.go:744-751`, uncached
    `verify_landed.go:753`, shallow history `verify_landed.go:835-842`,
    `wellFormed` `verify_landed.go:855`, digests and exact
    `verify_landed.go:874-899`;
  - `expectedAttestationTrailers` `verify_landed.go:1006-1027`;
  - `runLadder` `verify_landed.go:1124-1132`;
  - `repositoryInfo` `verify_landed.go:1675-1684`;
  - `markSnapshotUnstable` `verify_landed.go:1750-1768`.
- `internal/workflow/verify.go`:
  - schema `verify.go:82`;
  - `OverlapAssessment` field `verify.go:176`;
  - target evidence `verify.go:292`;
  - finalize `verify.go:340-366`;
  - `dropOverlapAssessment` `verify.go:391`;
  - human advisories `verify.go:443-444`.
- `internal/workflow/verify_overlap.go`:
  - `VerifyOverlapDescendant` `verify_overlap.go:77-83`;
  - `overlapNestedVerify` `verify_overlap.go:86-93`;
  - E6 loop `verify_overlap.go:208-215`; `candidateOutputs` uses
    `verify_overlap.go:220`, `verify_overlap.go:229`,
    `verify_overlap.go:236`, `verify_overlap.go:247`;
  - `overlapMemberBinding` `verify_overlap.go:373-426`;
  - `sameRunDescendantVerify` branches `verify_overlap.go:603-614`;
  - `runNestedVerify` `verify_overlap.go:623-639`;
  - `cloneEvidenceMemo` `verify_overlap.go:644-661`;
  - `nestedFailureSuffix` `verify_overlap.go:671-681`;
  - R27 `verify_overlap.go:715`.
- `internal/workflow/verify_all.go`: one context `verify_all.go:125`, loop
  `verify_all.go:185`.
- `internal/workflow/verify_gitgate.go`:
  - `gitGate` `verify_gitgate.go:55-63`;
  - `isAncestorChecked` `verify_gitgate.go:74`;
  - `headStillCaptured` `verify_gitgate.go:122-131`;
  - `newTempIndex` `verify_gitgate.go:147`;
  - `stageCapturedPatch` `verify_gitgate.go:232`.
- `internal/gitutil/trailers.go`:
  - `evidenceEnv`, `evidenceCmd` and `runEvidenceGit`
    `internal/gitutil/trailers.go:67-86`;
  - `RepoFacts` `internal/gitutil/trailers.go:150-157`, `ReadRepoFacts`
    `internal/gitutil/trailers.go:163`;
  - `CommitRecord` `internal/gitutil/trailers.go:263-272`;
  - `EnumerateCommitTrailersAt` `internal/gitutil/trailers.go:301`;
  - `RawBodyHasTrailerLine` `internal/gitutil/trailers.go:375-391`;
  - `ReadTree` `internal/gitutil/trailers.go:448`, `ApplyCached`
    `internal/gitutil/trailers.go:540`, `LiteralPathspecsEnv`
    `internal/gitutil/trailers.go:574`, `DiffCachedQuiet`
    `internal/gitutil/trailers.go:594`;
  - `IsMissingObjectError` `internal/gitutil/trailers.go:642`,
    `ApplyProbeAnswered` `internal/gitutil/trailers.go:748`;
  - `IsAncestorOffline` `internal/gitutil/trailers.go:865`.
- `internal/gitutil/patch_effects.go`: `NormalizePatchEffects`
  `internal/gitutil/patch_effects.go:183`, `PathsAffectedByPatchStrict`
  `internal/gitutil/patch_effects.go:361`.
- `internal/gitutil/hardened_env.go:18-29` (not used by verify or A3).
- Rev-3 path/environment audit: `internal/gitutil/hardened_env.go:32-55`,
  `internal/gitutil/ignore.go:194-215`, `internal/testutil/gitpin.go:21-30`,
  `internal/gitutil/shadow.go:66-108`; `verify_landed.go:637-670`,
  `verify_landed.go:903-940`, `verify_landed.go:1088`;
  `internal/gitutil/trailers.go:790-800`,
  `internal/gitutil/trailers.go:835-837`; `verify_anchored.go:1087`,
  `verify_diagnostics.go:130-143`, `verify_overlap.go:135-174`,
  `verify_overlap.go:557-580`, `verify.go:989-1008`.
- Tests:
  - `internal/workflow/verify_landed_grouph_test.go:291-299` (schema
    pin), `internal/workflow/verify_landed_grouph_test.go:333-349`
    (`TestACL114`);
  - `internal/cli/verify_landed_cli_test.go:186-187`;
  - `internal/cli/verify_overlap_golden_test.go:36-58`, `:78-106`,
    `:108-154`;
  - `internal/workflow/verify_test.go:485-486`;
  - `internal/workflow/verify_anchor_selection_test.go:84`.
- Docs: `SPEC.md:362-365`, `SPEC.md:402-416`, `SPEC.md:647`;
  `docs/prds/PRD-legacy-migration-adoption.md:549`;
  `docs/prds/PRD-overlap-verification-consolidation.md` §2.6, §6.1, §9.2
  N12 and §9.3 M1–M5.
- Review and decisions: the rev-1 contract review,
  `bin/a3-contract-review-20261129/REVIEW-NOTES.md` (private), and
  `docs/handoff/CURRENT.md`, "Amendment 5 operator confirmations".
- Rev-2 delta review: `bin/a3-contract-delta-review-20261129/review-result.txt`
  (SHA-256 `d74c3fb441f181bfc853d63abd5406c6b93cfc9088f8ac27451444b60efb110b`);
  LOG 2026-11-29T21:35Z / 21:40Z and CURRENT confirmation 10.
- Rev-3 measurements: `bin/gh25-a3-20261129/rev3-probes.py`,
  `rev3-probes.log` (A5-E13–A5-E15); the recorded `mktemp` directory was
  removed by an exact-path EXIT trap. Git-level simulations only, no A3
  implementation or native E-series end-to-end run.
- Rev-3 delta review: `bin/a3-contract-rev3-review-20261129/review-result.txt`
  (SHA-256 `547b79a0fd82eba09a6069fa2442ec49f7016a46a3b2b69583ff3df952a3e196`),
  `probe-final.log`, `path_bytes_review_test.go` and `path-bytes.log`;
  LOG 2026-11-29T22:17Z / 2026-11-30T07:25Z, CURRENT confirmation 11.
- Rev-4 byte-path audit: `internal/gitutil/trailers.go:561-573`,
  `internal/gitutil/patch_paths_strict.go:64-120` (pinned to `f0bd7ba`
  like the other source cites; the anchored cite ledger deliberately
  covers `verify_anchored.go`, not every source filename).
- Rev-4 measurements: `bin/gh25-a3-20261129/rev4-probes.py`,
  `rev4-probes-final.log` (A5-E16–A5-E17); first partial attempt
  `rev4-probes.log`, exact removed roots in `rev4-temp-path.txt`.
  Executed Git plumbing/config probes, not a corrected Go helper or
  native A3 implementation. New T62–T68 rows are requirements only.
- Rev-4 delta review: `bin/a3-contract-rev4-review-20261130/review-result.txt`
  (SHA-256 `baf131535a9a786ee5ec4f463727fbfdb26d2eb96300e623ae1e307b11d01b9f`).
  `contract_probe_test.go`, `contract-probe-extended-final.log`,
  `env-probe.log` and `dot-probe.log` contain the reviewer's executed
  D18, parser, config and Git plumbing evidence; read, not rerun here.
  Supervisor LOG 2026-11-30T08:09Z (U16-4–U16-8) and 08:17Z (U16-10).
- Rev-5 measurements A5-E18–A5-E19:
  `bin/gh25-a3-20261129/rev5-probe.log` (real recipe/lookup helpers)
  and `rev5-glob.log` (Git tree diffs with D18's normalization rules).
  Both recorded throwaway roots were removed and their absence checked.
  Strict patch grammar: `internal/gitutil/patch_effects.go:818-840`.
  Recipe coverage also rejects empty/NUL and joins lexically
  (`recipe_coverage.go:301-315`); that separate check is not a
  canonical-path guarantee for verify. The A3 verdict, latch, prune and
  E6 outcomes in T69–T77 are contract predictions, not native test runs.
- Rev-5 review: `bin/a3-contract-rev5-review-20261130/review-result.txt`
  (SHA-256 `0a2959235495ab5b0d10d9b8dd749ca518a220f534e3787d0aad2fd02d472cd6`),
  R5-1 and Q1–Q3. Its fixtures
  `fixture-e6b70c2/internal/workflow/reassessment_case_alias_test.go`
  and `reassessment_landed_alias_test.go` were reused in a throwaway
  copy, not rerun natively. Supervisor LOG 2026-11-30T08:51Z (review)
  and 09:05Z (U16-11 and U16-12).
- Rev-6 measurement A5-E20: `bin/gh25-a3-20261129/rev6-alias-probe.log`,
  with the probe source retained as `rev6-alias-probe-source.go.txt`
  and the throwaway root recorded in `rev6-probe-dir.txt`; that root
  was removed and its absence checked. This is a **test-side
  transcription, not product A3**. Code read at `f0bd7ba`:
  `internal/gitutil/trailers.go:835-849`, `verify.go:989-1008`,
  `verify.go:1032-1083`, `internal/gitutil/shadow.go:72-106`.
- Rev-6 measurement A5-E21:
  `bin/gh25-a3-20261129/rev6-w1-capture-probe.log`, with source retained
  as `rev6-w1-probe-source.go.txt` and the throwaway root recorded in
  `rev6-w1-probe-dir.log`; removal and absence are recorded in
  `rev6-w1-cleanup.log`. This is a **test-side transcription, not product
  A3**, using unchanged allocation, classification, arbitration and
  replay helpers in a copy of the rev-5 review fixture. The executed
  late-capture mutation and ordinary-helper equality support Deviation 1;
  they do not establish native A3 or full A5-T95 parity.
  `rev6-probe-recheck.log` reruns A5-E20 and A5-E21 and compares the
  original and tightened skeleton rules for Deviation 2. It also checks
  every one of the 26 DOS device bases both bare and with a lowercased,
  space-before-extension spelling (52 refusals). All three probe tests
  passed; no product helper was edited.
- Rev-7 measurement A5-E22: `bin/gh25-a3-20261129/rev7-composed-probe.log`
  (exit 0, 0 failures), source retained as
  `rev7-composed-probe-source.go.txt`, throwaway removal in
  `rev7-probe-cleanup.log`. **Test-side transcription, not product A3**,
  Go 1.26.5 on darwin/arm64, no product helper used or edited. It
  executes AE2 on 20 sibling cases (all A5-T112 spellings, A5-T84's
  spellings, both precedence controls, `src/New.go`/`SRC/new.go`,
  `fresh.go`, glob names) and three mutations (whole-entry only;
  Deviation 3 removed; Deviations 2 and 3 removed), each flipping one
  refusal to admitted. It executes AE3's two-way classification with
  `os.Root` on one temporary directory: present file, observed absence,
  ancestor-derived absence, symlink (`execution-type`), tree-present but
  disk-absent (`execution-missing`), and, after a runtime probe found the
  volume case-insensitive, `src/New.go` and `SRC/new.go` as
  `execution-present`; `../outside` is refused by the root and root
  identity is stable. It does not execute W1–W3 placement, records,
  gates, the consumer gate, Windows, or any native verify.
- Evidence, private and git-ignored:
  - `bin/gh25-20261129/RESULTS.md` and `run-01/`;
  - `bin/gh25-downstream-20261129/scoped-result.json` and `src/`;
  - `bin/gh25-a3-20261129/measure.py` and `results.json`.

---

# Amendment 6 (2026-12-10; ACCEPTED 2026-12-10 at rev-1 with review clarifications) — Historical-closure options: adjustable bounds, a chosen walk start and opt-in `upstream_merged` explaining features — GH #25 A3 follow-ups for v0.23.1

**Status of this amendment**: rev-1, PROPOSED 2026-12-10; **ACCEPTED
2026-12-10** with the OL-D13 review clarifications (OL-D14). The operator
chose every recommendation: Q1 P-b (store nothing; option runs require
`--no-write`), Q2 ceilings 65536 / 4096 / 256 / 4096, and Q3 refuse
`--closure-start` with `--all`. No answer changes the design. This
accepts the v0.23.1 implementation contract, not a release. Rev-1 was
drafted as a contract for independent contract review. It contains no code and
changes no released verdict. Amendment 5 (D46–D57) stays in force
word for word; this amendment only adds opt-in options around it. Every
source cite is at `57068039e4619d270f273f3e6dcdfa77f19cc2aa`. That
commit is the v0.23.0 tag commit `78c421179f8dc440c0a3c18beb340c55019c1396`
plus one docs-only commit; only `docs/handoff/CURRENT.md`,
`docs/supervisor/LOG.md` and `docs/ROADMAP.md` differ, so every code
cite holds for the released v0.23.0 source as well.

**Review update (OL-D13).** The independent contract review of rev-1
returned APPROVED WITH NOTES (0 HIGH, 2 MED, 8 LOW). Supervisor
clarifications address A6R1-1 through A6R1-10 in place; the
"Amendment 6 — review disposition" section lists where. They change
no default behavior and have not had a second independent review.
Operator decisions Q1–Q3 followed (OL-D14, see the status above).

## A6.0 Context

Amendment 5 shipped in v0.23.0. When a landed feature T blocks because a
hard parent M's canonical patch is not present at the verification
baseline A, verify walks A's first-parent chain back to M's newest exact
landing L. It proves that every commit in between that changed M's
footprint F is the exact landing of a recorded feature X whose patch
reproduces that commit's bytes and modes (D47–D51). If any step is
unproven, the result is the released `parent-landing-drift` failure plus
an R29 reason token (D53).

Three choices in that proof are fixed in v0.23.0:
- **Four bounds**, constants at
  `internal/workflow/verify_closure_history.go:65-71`: walk 1024 (D47),
  footprint 512 (D48), touching commits 32 (D49), explaining-patch
  paths 512 (D50).
- **The walk start** is the newest exact attestation of M met on A's
  first-parent chain (D47; `internal/workflow/verify_closure_history.go:723-767`).
- **The explaining feature X must be `applied` or `active`** (D50 step
  4; `internal/workflow/verify_closure_history.go:989-993`).

The operator scoped this follow-up when confirming Amendment 5
(`docs/handoff/CURRENT.md` at the base, "Amendment 5 operator
confirmations (2026-11-29T10:30Z)", items 1, 2, 7 and 8):
1. "**Bounds:** accept 1024 walk / 512 footprint / 32 touching / 512 X
   paths as v0.23.0's fixed values. Follow-up: user-adjustable bounds."
2. "**Walk start (follow-up):** the user may choose which of M's
   recorded exact landings starts the walk; every later commit must
   still be proven. No trusted or skipped history."
7. "Follow-up: opt-in flag admitting `upstream_merged` X, still with
   exact evidence and the full byte proof, reported distinctly."
8. Ship core A3 as v0.23.0, then contract, review and implement the
   follow-ups for v0.23.1.

D57 ("v0.23.1 follow-ups") names the bounds and `upstream_merged` X. The
walk start comes from confirmation item 2.

**Approved scope (not reopened here):**
- adjustable bounds, with defaults unchanged;
- a user-chosen walk start among M's exact landings, still proving
  every later commit;
- an opt-in `upstream_merged` X, off by default, with the same evidence
  and byte proof as an applied X, reported distinctly;
- every chosen option appears in the report, human and JSON;
- never a trusted or skipped-history mode. A1/E1–E6 and every Amendment 5
  refusal stay unchanged: ASCII and canonical paths, repository
  selectors (#30 stays out), replaced history, the shallow boundary,
  HEAD-move withdrawal, merges, renames, binary content, and mode or
  type changes.

**Non-goals.**
- No persistent configuration key and no environment variable (D58).
- No change to any default output (D58, A6-T1).
- No new trailer, writer, ledger, sidecar or migration.
- No proof of M's own re-landing. A newer landing of M that changes F
  stays `self-landing`.
- No duplicate-equivalent X, no edge-less shortcut, and no use of
  `satisfied_by` or `reconcile.upstream_commit` as evidence.
- No change to D42's trigger, D40's landing evidence, A1/E6 promotion
  rules, or the persisted verify record.

## A6.1 Empirical basis

`$T` is a `tpatch` built at the base with `go build -o $T ./cmd/tpatch`
(SHA-256 `137a7c8603366d74fbf1d18b6549329914342aacf9c2ad8521f93a1d18b02e2b`).
Environment: git 2.55.0, go1.26.5 darwin/arm64, `ARG_MAX` 1048576.
Synthetic repositories under `$SCRATCH` were built by the scratch tool
`bin/ol/a6/probe/main.go` (SHA-256
`cf4ae35b4664ce7048e3267504848c0af3265e66b3ad85ae684656d5628e752d`)
with `$T` and `git` only. Features: `provider` is M, `upgrade` is X
(hard child of `provider`, changes `product/provider.txt` and
`product/sdk.txt`), `client` is T. Unless noted, the command is
`$T verify client --json --no-write --path "$(pwd -P)"`; a
non-canonical `/var` spelling refuses `query-failed` (noncanonical root),
so every probe passes the physical path. Times are single wall-clock
runs on a shared laptop and are indicative only. Evidence files are in
the git-ignored `bin/ol/a6/` and are cited by name and SHA-256.

| ID | Scenario | Measured outcome | Evidence (SHA-256) |
|---|---|---|---|
| A6-E1 | GH #25 shape: `provider` lands; `upgrade` lands and changes both files; `client` lands | exit 0, `passed`, schema 1.4; one explanation {member `provider`, `commits_walked` 1, landings [`upgrade`]}; one `explained-by-recorded-landings` advisory | `p1-verify.json` `9d255402952832f4af43d75e2ad9d1e849c2e6ad85fbfe50fef6ea1ad9f48444`; `p1-setup.json` `62eea0a8831cc9f12c3c78c3c7cacc3ad66a9d99aee337f2f4dcb0407684fa8b` |
| A6-E2 | Walk bound: 1023 untouching commits between the landings (walk 1024) | exit 0, `commits_walked` 1024, 0.76 s | `p2-1023-verify.json` `9e1270afaad64ac2b1f298fb540db2d7f3714489188466bdc5e1b56587ba6c94` |
| A6-E3 | Walk bound: 1024 untouching commits (walk would be 1025) | exit 2, `parent-landing-drift`, R29 `walk-bound: more than 1024 commits from <A> back to a landing of provider`, 0.31 s | `p2-1024-verify.json` `083674117747b23719fbc4c845d93715ba61e75bc1978ee2af18e629be08c063` |
| A6-E4 | 65,535 empty commits added by `git fast-import`, then verify | exit 2 `walk-bound`, 1.02 s: the in-memory walk is cheap | `p2f-verify.json` `466dd31ef889c521f29740a7b9351cc3179df07e933ca90c850e560d91e5107e` |
| A6-E5 | One `git diff-tree --stdin -r --raw -z --no-renames --no-abbrev --ignore-submodules=none -- product/provider.txt` over the 65,536 (C, P) pairs of A6-E4 | 4.03 s, 1 record: D49's batched query scales to a 64× walk | `p2f-difftree.txt` `8fac4f4dd0e4bc5a89de0a9a575a5190ca59b72301d428b7b80a4d5ca219419f` |
| A6-E6 | Touching bound: k = 1, 32, 33 touching landings of distinct X | k=1 pass 0.60 s; k=32 pass with 32 landings, 1.89 s; k=33 exit 2 `landings-bound: 33 touching commits exceed the limit 32`, 0.43 s (refused before X proofs). About 42 ms per proven touching commit | `p4-1-verify.json` `21afb838cf21f7678bd7ff1426988777a55554c433e8b3500e1616917a9310a4`; `p4-32-verify.json` `2f8a8f2b7b8dbf0ad745791ec191c8bd9ec0c1459af7021c345140c21dc0925b`; `p4-33-verify.json` `78df59e2e0f673482e99626864f505cd722e6b6aca8fe5e0f44b55fe2f98e157` |
| A6-E7 | Older start needed: M's content lands untrailered; empty trailer-only landing L1 of M; `upgrade` lands (U); empty trailer-only landing L2 of M; `client` lands, so A = L2 | exit 2, R29 `start-not-clean: <L2>: absent` (the walk stops at L2 = A and R is empty); `verify provider` alone reports duplicate-equivalent evidence with 2 candidates | `p-start-verify.json` `dcb9d8b85e8e6a29de3c5237c412aadb631564a9a4031e073044d7a78e4f36a2`; `p3-provider.json` `2f5be73854ca6f789e2c6fd1b9faf4857cffd3b110cd3cbe2653bda5f4147a67`; `p-start-setup.json` `4d55dedc6adab2aad0c8ac203190ff1a82bb2ccedb4476f96f5ff47c248e2192` |
| A6-E8 | A6-E7 without L2 (a measured proxy for the proof that starts at L1) | exit 0, `member_landing_commit` L1, `commits_walked` 1, landings [`upgrade`@U] | `p3b-verify.json` `3e7a9927406eb599a89271834f3b3765cdeab6467bae5b2c265e8d1305f40203`; `p3b-setup.json` `7d2187da34885490ecca3a7f343e7e68adfaedc1b68221e5d56f4802e6627a0f` |
| A6-E9 | `upstream_merged` X: in a disposable copy, the probe edited `upgrade`'s `status.json` to state `upstream_merged`, reconcile outcome `upstreamed`, review verdict `confirmed-upstreamed` (the real `tpatch reconcile confirm-upstreamed` was **not** run) | exit 2, R29 `explaining-state: <U>, upgrade: state upstream_merged`; `verify upgrade` alone passes with exact landing evidence | `p-um-verify.json` `596f1779065ddf5d89439d3c5a1f80ca81080707524e159586c55ac144043e3f`; `p5-upgrade.json` `5d5b581a176ca89b771175f5a74276ce6ca390ee5d22a68c20994fa3f886d693`; `p-um-setup.json` `cf2d1b3aefa84eaba8fea5787c965a115bf3465c492e68ec7fd5aaffd1cdacb5` |
| A6-E10 | The same copy with the state set back to `applied` | exit 0, `commits_walked` 2: the state gate is the only refusal | `p5b-verify.json` `2a53d181c0ae4645b6d4a6f62b268ce218be4b834e637cbee05fc8c2092751c1` |
| A6-E11 | A6-E1 with persistence (no `--no-write`) in a disposable copy | only `client/status.json` changed; the verify record keys are `parent_snapshot`, `passed`, `patch_hash_at_verify`, `recipe_hash_at_verify`, `verified_at`; zero closure fields | `p6-record.txt` `67a34f57ccba37a996bd53e74660e3a648da5ff5bed23e985d973bbdeb7fa0c5`; `p6-persist.out` `ad7b0785dd4581d9be0bbf841fe03f77cb98b78ed83b6be972302170c7674645` |
| A6-E12 | CLI shapes: unknown flag; `--all client`; no slug; `--json=maybe` | exit 1 "unknown flag"; exit 2; exit 2; exit 1 "invalid argument" | `e-unknown.err` `0af1a53193561708b6768e0f931ad7707160fe3a9a9aed75831c2154efd1ce07`; `e-allslug.err` `684c3291716338eae1f918e921eda44ebb80067fac7573c9fe77715027879263`; `e-noslug.err` `f5eb1d9d87ad15ec724d65f1d38fc2574964b861d3e980c227b97495b233b521`; `e-badbool.err` `b55dd9d94bc06f30fcb2eb8d4c1d715ba02de336d4623b1a556ef82bf824ee98` |
| A6-E13 | pflag's stock `Int`, `StringSlice` and `StringArray` values (scratch program `bin/ol/a6/pflagprobe/main.go`, `e84014adb5cebc731104aa116db1603afc60348050c158d1c8ec2d6b1eeb9eef`) | `Int` accepts `010` (8), `0x10` (16), `1_024` (1024), `+5` and `-1`, and rejects Arabic-Indic digits and `" 7"`; `StringSlice` splits on commas, `StringArray` does not | `pflag-probe.txt` `ca67449eec56dc1653f7f7f3dac32924b9e8e9b444b0fb47cfb301613e3872e4` |
| A6-E14 | `$T doctor --check D1 --json --dry-run` on a disposable copy whose `client/status.json` verify record gained one extra key `closure_options`; control on an unmodified copy | modified: exit 1, finding `D1 feature-metadata-unsupported-field` (error) for `client`; control: exit 0, no findings | `fwd-doctor.json` `03f04f0eeb5b39049328c7ee80600ab4b8c403ec6c85d15aa78c6696e05af3c6`; `fwd0-doctor.json` `282760a10336007b7557f68822014c996adc02a46d1b5e91ed5ed26b1b1e1fb8` |

**What the probes establish.**
- The walk itself is cheap even at 64× the default (A6-E4). The Git
  cost of a larger walk is the single batched `diff-tree` (A6-E5). The
  cost that grows fastest is per touching commit (A6-E6, about 42 ms
  each, three Git processes per X; Amendment 5 consequences).
- An older start can help (A6-E7, A6-E8): a newer exact landing of M
  that does not change F (here an empty, trailer-only commit) ends the
  default walk too early. D47's statement that the newest attestation
  "is therefore the only choice that can succeed" holds only when every
  newer attestation changes F. Amendment 5's text is not edited; D61
  records the correction.
- For an `upstream_merged` X whose artifacts are intact, the state gate
  is the only refusal (A6-E9, A6-E10).
- The persisted verify record carries no historical-closure information
  even for a default A3 pass (A6-E11). A v0.23.0 `doctor` treats an
  unknown verify-record key as an error (A6-E14), because D1 decodes
  with `DisallowUnknownFields` (`internal/workflow/doctor_d1.go:72-74`).
- pflag's stock integer and slice values are too lax for a strict ASCII
  grammar (A6-E13).

**Not verified (no probe was run):**
- the real `tpatch reconcile confirm-upstreamed` and `tpatch reconcile`
  upstreamed paths. A6-E9 edits `status.json` to the fields those paths
  write (`internal/cli/cobra.go:3153-3160`,
  `internal/workflow/reconcile.go:1380-1382`); read from code, neither
  rewrites the canonical patch or `patch-generations.json`. A6-T25 must
  use the real commands;
- an over-long argument list under a raised footprint or
  explaining-paths limit. F8 (Amendment 5) maps any exec failure to
  `query-failed`; A6-T45 covers it with a shim;
- the pinned downstream (`tesseracode/copilot-api`). The options do not
  change any default result, so the v0.23.0 downstream evidence is
  unaffected; no downstream run was made for this draft.

## A6.2 Self-review against Amendment 5's review classes

| Class (A5.2) | Amendment 6 answer | Where | Tests |
|---|---|---|---|
| F1 mixed Git environments | No new Git command and no new environment. The walk-start precheck reads only the in-memory commit index. | D61 | A6-T17, A6-T18 |
| F2/N5 memo key | `a3ProofKey` gains an options digest; no A3 result outlives its run context. | D60 | A6-T36 |
| F3/N3 nested and inherited explanations | Options are run-wide on the context, so nested proofs use them. Nested `default_start_commit` and landing `state` travel inside `descendants[].closure_explanations`; R27 gains an `upstream_merged` clause; nested advisories are never merged. | D58, D61, D62 | A6-T23, A6-T34, A6-T37 |
| F4 schema goldens | Default goldens and the A5 chain are unchanged (schema 1.4). Option runs use 1.5 with new goldens, and a release comparator pins default output to v0.23.0 bytes with no lift. | D58, D65 | A6-T1, A6-T49 |
| F5 unguarded cites | No `verify_anchored.go` line cite is added; functions there are named, not line-cited. | references | ledger |
| F6 dropped explanations | The new advisory is appended in the same publish loop as R28, so every early return that drops R28 drops it too. | D62 | A6-T41 |
| F7 "exactly one" wording | X uniqueness (exactly one fully matching single-parent attestation) is unchanged for `upstream_merged` X. | D62 | A6-T30 |
| F8 argument limits | Hard ceilings, and `query-failed` for any exec failure including an over-long argument list. | D59 | A6-T45 |
| F9 missed docs | D65 lists every doc, skill, golden, pin and schema sentence, including `docs/prds/PRD-legacy-migration-adoption.md:549`. | D65 | A6-T48 |
| Shallow (operator) | The precheck never reports `walk-start-not-reached` in a shallow repository; it falls through to the walk's own `shallow-boundary`. | D61 | A6-T20 |
| N1 Unicode argv | Every option value has a strict ASCII grammar checked in `Set`; non-ASCII digits or names exit 1. | D59, D61 | A6-T10, A6-T12 |
| N2 selectors | Unchanged; no option bypasses `repository-selection`. | D64 | A6-T47 |
| N6 uniqueness | Unchanged for every X; a start never changes X's prefilter. | D61, D62 | A6-T30 |
| R3-x, R4-x, R5-1 (non-ASCII, non-canonical, alias) | Unchanged; start checks act after footprint and lexical admission, and the footprint limit only changes how many paths reach the unchanged lexical checks. | D61, D64 | A6-T47 |
| R3-4, R4-2, D54 (HEAD movement, invalidation) | Unchanged; withdrawal removes both advisories and every explanation; `closure_options` stays because it describes the invocation. | D64 | A6-T41 |
| R6-x to R9-x (execution, roots, cleanup) | Untouched: options change no allocation, observation, gate or cleanup. | D64 | A6-T47 |

## Decision (Amendment 6)

### D58. Surface: six `tpatch verify` flags, no configuration key

**Flags.** Only `tpatch verify` gains flags. Each uses a custom
`pflag.Value` so the grammar is enforced in `Set` (D59, D61), before
`RunE`, before the store opens and before any Git process:

| Flag | Value | Default (unchanged) |
|---|---|---|
| `--closure-walk-limit` | integer 1–65536 | 1024 |
| `--closure-footprint-limit` | integer 1–4096 | 512 |
| `--closure-touching-limit` | integer 1–256 | 32 |
| `--closure-explaining-paths-limit` | integer 1–4096 | 512 |
| `--closure-start` | `<member>=<commit>`; repeatable, once per member | none |
| `--closure-allow-upstream-merged` | strict boolean: bare, `=true` or `=false` | off |

- A limit flag may appear at most once; a second occurrence is an error
  from `Set` (exit 1). `--closure-start` may repeat for different
  members; naming a member twice is an error from `Set` (exit 1).
  `--closure-allow-upstream-merged` may also appear at most once, in
  any form; a second occurrence is an error from `Set` (exit 1), not
  last-wins.
- `--closure-allow-upstream-merged` accepts the bare form (`true`),
  `=true` and `=false`, and nothing else (no `1`, `t`, `TRUE`). Like
  every pflag boolean, a space-separated `false` is a positional
  argument, not a value; the help text says to use `=false`.
- **"Given"** means pflag reports the flag as changed, including an
  explicit default value (`--closure-walk-limit=1024`) and
  `--closure-allow-upstream-merged=false`. A run with at least one given
  closure flag is an **option run**.

**No configuration key and no environment variable.** A persistent key
would make a non-default verdict depend on a file that the report does
not carry, and an environment variable would be one more inherited
selector (N2's failure class). Flags make every option visible on the
command line and, through `closure_options`, in the report.

**Default runs are byte-identical to v0.23.0.** A run with no given
closure flag emits exactly the v0.23.0 bytes: schema `1.4`, no
`closure_options` key, no new fields, the released human lines and the
released R29 texts. A6-T1 and the A6-T49 release comparator pin this.

**Report disclosure (option runs).**
- Every `VerifyReport` built in an option run, including the pre-apply
  refused report (`internal/workflow/verify.go:287-292`), has
  `schema_version` **"1.5"** and a top-level `closure_options` object
  placed after `closure_explanations`:

  ```json
  "closure_options": {
    "walk_limit": 1024,
    "footprint_limit": 512,
    "touching_limit": 32,
    "explaining_paths_limit": 512,
    "allow_upstream_merged": false,
    "walk_starts": [{"member": "provider", "commit": "<oid>"}]
  }
  ```

  All six keys are always present. Values are the **effective** values,
  given or default. `walk_starts` is always an array (empty when none),
  sorted bytewise by member.
- Schema 1.5 is additive over 1.4: a 1.4 reader that ignores unknown
  keys keeps working. The other new fields (D61, D62) are `omitempty`
  and appear only when their option produced them.
- Human output adds one line, immediately after the `verify <slug> —
  <verdict>` line in `WriteHumanReport`
  (`internal/workflow/verify.go:475-476`):

  ```text
  closure options: walk-limit=1024 footprint-limit=512 touching-limit=32 explaining-paths-limit=512 upstream-merged=off starts=none
  ```

  `upstream-merged` is `on` or `off`; `starts` is `none` or
  `<member>@<commit>` pairs joined by commas in member order. Member
  slugs contain neither `@` nor `,` (D61), so the line is unambiguous.
- `--quiet` without `--json` prints the verdict line and then this line.
  `--json` without `--quiet` writes the human report, including the
  line, to stderr as today; `--json --quiet` writes only the JSON, which
  carries `closure_options`.

**`--all`.**
- Limits and `--closure-allow-upstream-merged` apply to every feature in
  the run. `--closure-start` with `--all` is refused (exit 2, D61 and
  Q3).
- In an option run, the aggregate's `schema_version` becomes **"1.1"**
  (from `"1.0"`, `internal/workflow/verify_all.go:34`) and it gains a
  `closure_options` object after `summary`. This is needed because
  skipped and error rows carry no per-feature report
  (`internal/workflow/verify_all.go:50-56`). Each per-feature report
  also carries schema 1.5 and `closure_options`.
- Human aggregate output prints the line once after the `verify --all
  (N feature(s))` header (`internal/workflow/verify_all.go:303`), and
  each embedded per-feature report prints it after its verdict line.
  `--quiet` without `--json` prints the summary footer and then the
  line (`internal/cli/verify.go:182-183`).
- A default `--all` run keeps aggregate schema `1.0` and its bytes.

**`--path`, `--json`, `--no-write`.** `--path` keeps its meaning and its
caller-spelling preflight. `--json` is unchanged apart from the fields
above. Every option run requires `--no-write` (D63).

**Plumbing.** `VerifyOptions` (`internal/workflow/verify.go:84-87`)
gains `Closure ClosureOptions`. `RunVerify` and `RunVerifyAll` copy it
into the run context immediately after `newVerifyRunContext` returns and
before any feature is verified. The pipeline reads options only from
the context, never from `opts`, because nested runs pass
`VerifyOptions{NoWrite: true}` (`internal/workflow/verify_overlap.go:646-665`)
and must still see the invocation's options. No option is read while the
context is built.

**Rejected alternatives.**
- A `.tpatch/config` key or environment variable: invisible inputs to a
  verdict (above).
- A single `--closure-limits=walk=…,…` flag: a second mini-language,
  and comma splitting is exactly the `StringSlice` behavior A6-E13 shows
  must be avoided.
- Always emitting schema 1.5 with `closure_options`: breaks default
  byte identity (the brief requires it and A6-T1 tests it).
- Reporting only given values: the reader would have to know the
  defaults to interpret a refusal. Effective values are
  self-describing.

### D59. Bounds: grammar, ceilings, refusal text

**Grammar.** A limit value must match the ASCII pattern
`^[1-9][0-9]*$`, have at most as many digits as its ceiling, and lie in
1..ceiling. Anything else, including `0`, `-1`, `+5`, `010`, `0x10`,
`1_024`, `1e3`, leading or trailing spaces, an empty value, fullwidth or
Arabic-Indic digits, and values past the ceiling, is an error returned
by `Set`. pflag reports it as `invalid argument "<v>" for
"--closure-…-limit" flag: must be a decimal integer from 1 to <ceiling>`
and the command exits **1** (generic CLI error class,
`internal/cli/verify.go:36-41`; A6-E12 shows the existing `--json=maybe`
path). This happens during flag parsing, before `RunE`, before the store
opens and before any Git process. With several bad flags, the first in
argv order is reported.

**Ceilings (Q2).** These are hard resource-safety caps, not tuning
advice:

| Limit | Default | Ceiling | Basis |
|---|---|---|---|
| walk | 1024 | 65536 (64×) | A6-E4: the walk is in memory; A6-E5: one `diff-tree` over 65,536 pairs took 4.03 s |
| footprint | 512 | 4096 (8×) | footprint paths are pathspecs on the touch query's command line (D49); 8× keeps typical paths well below `ARG_MAX` |
| touching | 32 | 256 (8×) | three Git processes per touching commit; about 42 ms each (A6-E6), so about 11 s at the ceiling; at most 3 + 3 × 256 = 771 processes per blocked member |
| explaining paths | 512 | 4096 (8×) | same argv reasoning per X |

Lowering a bound is allowed. It can turn a default pass into a refusal;
that is the user's explicit, disclosed choice in a `--no-write` run.

**Argument length.** Neither ceiling guarantees that a path list fits a
platform's argument limit (macOS `ARG_MAX` is 1 MiB; Windows command
lines are shorter). As in Amendment 5 F8, any exec failure, including an
over-long argument list, refuses `query-failed`; it is never a pass and
never reported as a bound. This is inferred from code, not measured
(A6.1); A6-T45 tests it with a shim.

**Effective values everywhere.** The four constants become fields of
the run's options (`internal/workflow/verify_closure_history.go:65-71`
keep the defaults as named constants). Each check uses the effective
value: the walk at `internal/workflow/verify_closure_history.go:755-756`,
the footprint at `internal/workflow/verify_closure_history.go:791-792`,
the touching count at
`internal/workflow/verify_closure_history.go:878-880`, and X's paths at
`internal/workflow/verify_closure_history.go:997-999`.

**Refusal text.** The four bound refusals (`walk-bound`,
`footprint-bound`, `landings-bound` and `explaining-patch`) already
print the limit. When
the matching flag was given, the detail gains the suffix
` (limit set by --closure-walk-limit)` (or the footprint, touching or
explaining-paths flag). When it was not given, including in an option
run that set a different flag, the detail is the released text. For
example: `walk-bound: more than 2048 commits from <A> back to a landing
of provider (limit set by --closure-walk-limit)`.

**Rejected alternatives.**
- No ceiling: one flag could request a multi-minute, multi-thousand
  process run.
- Stock `pflag.Int`: A6-E13 shows octal, hex, underscores and signs.
- Exit 2 for a bad value: exit 2 is the verify-result class; a malformed
  flag is exit 1 by the existing contract.

### D60. Memo key

`a3ProofKey` (`internal/workflow/verify_closure_history.go:131-139`)
gains one field, `options`, a canonical string of every option that can
change a proof of M: the four effective limits, the upstream-merged
flag, and the requested start for M (empty when none). For example:
`w=1024;f=512;t=32;x=512;u=0;s=`. `a3Prove`
(`internal/workflow/verify_closure_history.go:1053-1062`) builds it with
the other fields.

Options are fixed for the life of a run context, so in production the
extra field never separates two lookups. It exists so that no future
path that changes an option inside a context can reuse a proof computed
under different options, and A6-T36 mutation-tests it.

The other memos are option-independent:
- the evidence memo and `closureEvidence`;
- the ladder memo, keyed by the start commit, which the key already
  separates;
- envelope, listings, the commit index and the overlap verify memo,
  which are per-context and computed under one option set.

The closure memo itself is created per run context in `newA3RunState`
(`internal/workflow/verify_closure_history.go:235-238`) and dies with it.

### D61. Walk start

**Syntax.** `--closure-start <member>=<commit>`, checked in `Set`
(exit 1 on any violation):
- exactly one `=`;
- `<member>` is a valid slug: non-empty and a fixed point of
  `store.Slugify` (`internal/store/slug.go:14-50`), so only
  `[a-z0-9]` runs joined by single hyphens, at most 60 bytes. This is the
  precedent at `internal/cli/feature_unapply.go:129`;
- `<commit>` is a full object ID: exactly 40 or 64 characters from
  `0-9a-f`, the shape of `isFullOID`
  (`internal/gitutil/closure_history.go:115-126`). No abbreviation,
  uppercase, ref name, `HEAD~1`, or any revision expression; verify
  never calls `rev-parse` for it;
- the member is not already named by an earlier `--closure-start`.

**Order of combination checks in `RunE`** (each exit 2, no Git):
1. the existing slug-shape rules (`internal/cli/verify.go:76-85`);
2. `--closure-start` with `--all` → `verify --closure-start cannot be
   combined with --all`;
3. any given closure flag without `--no-write` → D63's message;
4. store open (`internal/cli/verify.go:87`; existing exit 2);
5. each start member must exist (`store.FeatureExists`, a stat only,
   `internal/store/claims.go:90-92`) → `verify aborted:
   --closure-start names unknown feature <member>`.

**Scope.** A start is keyed by member slug. It applies to every
historical-closure proof whose blocked member is that slug, whatever the
target, including proofs inside a nested same-run verify of a
descendant (D55). A start for a member that is never proven in the run
has no effect beyond its disclosure in `closure_options`.

**Proof order** inside `a3ProveUncached`
(`internal/workflow/verify_closure_history.go:1064-1107`), after the
footprint and lexical checks and before the walk:
1. **Eligibility.** Let E be M's exact attestations, computed as D47
   defines it (the `attestations` argument of `a3Trigger`,
   `internal/workflow/verify_closure_history.go:1114`). If S ∉ E, refuse
   **`walk-start-ineligible`**: `<S> is not an exact landing of <M>
   reachable from the captured HEAD`. This needs no Git.
2. **Reachability precheck.** Follow first parents from A through the
   in-memory commit index (`a3CommitIndex`,
   `internal/workflow/verify_closure_history.go:713`), with no bound and
   no Git. The chain is finite and acyclic.
   - If it meets S, continue.
   - If it reaches a commit with no parents and the repository is not
     shallow, refuse **`walk-start-not-reached`**: `the requested landing
     <S> of <M> is not on the first-parent chain from <A>`. This covers an
     S that is reachable from HEAD only through a merge's second parent,
     or that is newer than A.
   - If it reaches a commit missing from the index, a shallow boundary,
     or a root in a shallow repository, do not refuse here; the walk
     below then refuses with its own released token.
   - "Shallow" in this precheck is `ctx.facts.Shallow ||
     ctx.factsErr != nil`, the predicate publish uses
     (`internal/workflow/verify_closure_history_exec.go:198`). When
     shallowness is unknown the precheck falls through, so it never
     reports `walk-start-not-reached` on unknown facts.
3. **The walk** is D47's walk except that it stops only at S. Every
   other member of E met before S is an ordinary commit of R:
   - if it changes F, it is a touching commit naming M, and D50 refuses
     `self-landing` (`internal/workflow/verify_closure_history.go:944-946`);
   - if it does not change F, it is not touching and needs no
     explanation.
   Merges, shallow boundaries and missing records refuse as released.
   The walk bound refuses with `more than <N> commits from <A> back to
   the requested landing <S> of <M>` (plus D59's suffix when given).
4. The start ladder runs at S (D51); `start-not-clean` is unchanged.

**Why this proves every later commit.** The walk still visits every
first-parent commit from S to A. Each one is either non-touching
(proven by the batched `diff-tree`), or touching and explained by an X
with the full byte proof, or refused. Nothing is skipped or trusted. The
start only chooses which of M's own recorded exact landings is the
proof's origin, and the origin must itself pass the start ladder.

**Correction of D47's framing (recorded here; Amendment 5 is not
edited).** D47 says walking past the newest landing L "would meet L as a
commit that attests M itself (`self-landing`)" and that the newest
attestation "is therefore the only choice that can succeed". That holds
only when L changes F. A6-E7 shows an exact landing of M that changes no
path of F (an empty trailer-only commit). Walking past it meets a
non-touching commit, so an older start can succeed. The default is
unchanged.

**Disclosure.**
- `closure_options.walk_starts` lists every requested start.
- Each explanation for a member with a requested start gains
  `default_start_commit` (`omitempty`): the first member of E met on the
  walk from A, which is where the default walk would have stopped. It
  equals `member_landing_commit` when the requested start is the
  default start. `member_landing_commit` is S and `commits_walked` counts the
  commits from S (exclusive) to A (inclusive), as released.
- The R28 advisory message gains a suffix only when a start was
  requested for that member: `; the walk started at the requested
  landing <S> (--closure-start), not at the default start <D>, and
  examined <N> commits`, or, when S = D, `; the walk started at the
  requested landing <S> (--closure-start), which is also the default
  start, and examined <N> commits`. <D> is `default_start_commit`, which
  need not be M's newest landing.

**Inference for A6-E7 (not measured; the option does not exist yet).**
With `--closure-start provider=<L1>` the walk from A = L2 visits L2
(non-touching) and U (touching, explained by `upgrade`) and stops at L1.
The ladder at L1 is clean (A6-E8). Expected: `passed`,
`member_landing_commit` L1, `default_start_commit` L2,
`commits_walked` 2, landings [`upgrade`@U]. A6-T15 must reproduce it.

**Unchanged.** D42's trigger, D40's choice of M's own landing evidence,
X uniqueness (N6), and the `failed_at` value (`parent-landing-drift`).

**R29 vocabulary.** Two tokens are appended at the end of D53's table
and of `a3R29Tokens`
(`internal/workflow/verify_closure_history.go:54-63`), taking it from 25
to **27**: `walk-start-ineligible`, `walk-start-not-reached`. The R29
suffix text (`internal/workflow/verify_closure_history.go:96-99`) is
unchanged. The comment at
`internal/workflow/verify_closure_history.go:24` changes to "27".

**Rejected alternatives.**
- Accepting refs or abbreviations: needs `rev-parse`, adds a Git
  process before admission and an ambiguity class.
- A positional start (`--closure-start-index 2`): opaque, and the index
  shifts as history grows.
- Silently ignoring an ineligible or unreached start, or falling back to
  the default: the user asked for a specific origin; refusal is
  truthful.
- Skipping newer landings of M: that is skipped history.
- A "used" marker per start: `default_start_commit` on an explanation
  already shows use; refusals name S in their detail.

### D62. Opt-in `upstream_merged` explaining feature

**What an `upstream_merged` X has.** Read from code at the base:
- `tpatch reconcile confirm-upstreamed` sets reconcile outcome
  `upstreamed`, review verdict `confirmed-upstreamed`, the upstream
  commit, and state `upstream_merged`, and saves `status.json`
  (`internal/cli/cobra.go:3153-3160`). `tpatch reconcile` sets the state
  from outcome `upstreamed` (`internal/workflow/reconcile.go:1380-1382`).
- Neither command removes or rewrites the canonical patch or
  `patch-generations.json`. X's own exact landing commit, if it had one,
  stays in history. A6-E9 and A6-E10 show that such an X passes every
  D50 step except the state gate.

**What it may lack, and the result.** Each gap refuses with a released
token; nothing new is trusted.
- **No trailered landing of its own.** If upstream adopted the change in
  an untrailered commit, that commit refuses `unexplained-commit`.
- **Adoption through a merge.** Refuses `merge-in-range`.
- **A cherry-picked adoption that copied X's trailer block.** That makes
  two matching attestations; the prefilter
  (`internal/workflow/verify_closure_history.go:969-984`) refuses
  `explaining-evidence`.
- **Removed or changed artifacts after retirement.** A missing patch
  refuses `explaining-evidence`; a stale generation refuses
  `explaining-generation`.
- **Feature removed after retirement.** `tpatch reconcile
  --auto-drop-merged` (`internal/cli/reconcile_auto_drop.go:41-69`),
  `tpatch remove` (`internal/cli/c1.go:559`) and cascade removal
  (`internal/cli/feature_deps.go:389`,
  `internal/cli/feature_deps.go:444`) delete the whole feature
  directory (`internal/store/store.go:683-692`). Auto-drop exists for
  upstreamed features, so this is a common state. X is then not in the
  run inventory and refuses `explaining-evidence` (`<C> names <X>,
  which is not a readable recorded feature`,
  `internal/workflow/verify_closure_history.go:947-949`). The flag
  cannot revive a removed feature.
- `reconcile.upstream_commit` and `satisfied_by` are **never** evidence.
  They name upstream commits without any byte proof, and
  `satisfied_by` lives on a dependent, not on X
  (`internal/store/validation.go:227-234`).

**Rule.** With `--closure-allow-upstream-merged`, D50 step 4
(`internal/workflow/verify_closure_history.go:989-993`) admits state
`upstream_merged` **only if** the retirement record is consistent, as
the retirement audit defines it
(`internal/workflow/retirement_audit.go:38`): reconcile outcome
`upstreamed`, and review verdict empty or `confirmed-upstreamed`. The
check reads the run inventory's captured status (D17), never the disk
and never the audit command. An `upstream_merged` X whose record fails
this check refuses `explaining-state` with the detail `<C>, <X>: state
upstream_merged without confirmed retirement`. Without the flag the
released detail `<C>, <X>: state upstream_merged` is unchanged. Every
other state (`rejected`, `unapplied`, `blocked`, and any pre-apply or
in-progress state) still refuses as released. Steps 1–3, 5 and 6 run
unchanged and in the same order: cardinality, self, exact evidence at
C with its exact-only prefilter, generation binding through
`overlapMemberBinding` (`internal/workflow/verify_overlap.go:389-443`,
which has no state check), and the temp-index byte proof with its
path limit.

**Distinct report.**
- `VerifyClosureLanding` (`internal/workflow/verify.go:201-204`) gains
  `state` (`omitempty`), set to `"upstream_merged"` only for such X.
  It is never set for applied or active X, so released shapes are
  unchanged.
- New warn advisory **`explained-by-upstream-merged-landing`**, one per
  published explanation that uses at least one such X. It goes in
  `a3Publish`'s loop immediately after that explanation's R28
  (`internal/workflow/verify_closure_history_exec.go:197-205`), with slug
  M and message: `hard parent <M>'s historical-closure explanation uses
  the exact landing(s) <X>@<C>[, …] of feature(s) in state
  upstream_merged (allowed by --closure-allow-upstream-merged); their
  recorded patches reproduced those commits' bytes and modes, but they
  are retired as upstream-merged and were not verified or replayed`.
  The advisory vocabulary grows from 8 to **9**
  (`internal/workflow/verify_landed.go:98-117`).
- **Nested.** A descendant explanation discloses `state` inside
  `overlap_assessment.descendants[i].closure_explanations[].landings[]`.
  `a3DisclosureSuffix` (`internal/workflow/verify_overlap.go:907-918`)
  appends `; at least one of those explanations used a landing of a
  feature in state upstream_merged (--closure-allow-upstream-merged)`
  only when a nested landing has that state, so the human R27 text
  discloses it. Nested advisories are never merged into the parent.

**Supersession and E6.** D50 does not consult supersession for any X;
the byte proof is the gate, and that stays true. A1/E6 descendant
selection is unchanged. An `upstream_merged` M is still skipped by
`arbitrateClosure` (in `verify_anchored.go`), so A3 never runs for it.
An `upstream_merged` target may still be verified, as released. X equal
to T or M is still `self-landing`.

**Rejected alternatives.**
- Admitting `upstream_merged` without the retirement-consistency check:
  a hand-edited state would explain history.
- Using `upstream_commit` or `satisfied_by` to explain an untrailered
  adoption: no byte proof, so trusted history.
- Folding the disclosure into R28's text only: JSON consumers would
  have to parse prose; a field plus a code is machine-readable.

### D63. Persistence: option runs never write (P-b; Q1)

Any given closure flag without `--no-write` exits **2** before the store
opens and before Git, with `verify --closure-* options require
--no-write: a verdict computed with non-default historical-closure
options is not persisted (ADR-013 Amendment 6 D63)`. `RunVerify` and
`RunVerifyAll` repeat the guard for library callers: if `opts.Closure`
has a given option and `opts.NoWrite` is false, they return an error and
no report before `newVerifyRunContext`. Persistence
(`internal/workflow/verify.go:426`) is therefore never reached in an
option run.

**Why nothing is stored.**
- The persisted record has no closure information even for a default A3
  pass (A6-E11); `store.VerifyRecord`
  (`internal/store/types.go:290-296`) holds `passed`, hashes,
  `parent_snapshot` and `verified_at`. Freshness labels and `c1` read
  `passed`. A non-default pass stored there would be indistinguishable
  from a default pass to every reader.
- Adding a field is not free: the record is mirrored in
  `internal/intent/status_schema.go:65` and
  `internal/intent/status_schema.go:133` (AST parity test), and a
  v0.23.0 `doctor` reports an error on an unknown verify-record key
  (A6-E14). A record written by v0.23.1 would break `doctor` for anyone
  who reads the same workspace with v0.23.0.
- The options are investigation tools; the report already discloses
  them fully.

`VerifyRecord`, labels, `c1`, `doctor` and `status` are unchanged.

**Alternatives (Q1).**
- **P-a:** persist `verify.closure_options` (the same six keys) with the
  record, update both status-schema mirrors and D1, and make labels show
  a non-default pass distinctly. Larger, and downgrade-unsafe per
  A6-E14.
- **P-c, rejected:** treat any closure flag as an implicit `--no-write`.
  A flag that silently changes persistence is surprising, and scripts
  could not tell from the exit code that nothing was recorded.

### D64. Interactions (unchanged behavior, stated)

- **D54 HEAD movement and invalidation.** Unchanged. Withdrawal clears
  every explanation; R28 and the new advisory are never published,
  because both are appended only after the publish gates
  (`internal/workflow/verify_closure_history_exec.go:148-195`).
  `closure_options` and schema 1.5 remain, because they describe the
  invocation, not the proof.
- **D55 determinism.** Two option runs with the same arguments and
  history produce the same report apart from `verified_at`.
  `walk_starts` order does not depend on argv order.
- **A1/E1–E6.** Unchanged. Options reach E6 only through the nested
  proofs they already affect (D61, D62), and those are disclosed.
- **Every Amendment 5 refusal and admission step** (selectors, non-ASCII
  and non-canonical paths, alias hazards, replaced history, shallow
  boundary, merges, renames, binary, mode or type changes, execution
  roots and cleanup) runs before or independently of the options and is
  unchanged. No option widens a refusal into a pass except through the
  same full proof.
- **D42's trigger and D40's landing evidence.** Unchanged.
- **`doctor`, `status` and labels.** Unchanged (D63).

### D65. Implementation surface and parity

**Code.**
- `internal/cli/verify.go`: six custom `pflag.Value` types with strict
  grammars; flag registration next to
  `internal/cli/verify.go:149-152`; the combination checks of D61
  between the slug-shape rules and the store open; the start-member
  check after it; the human line in the two quiet branches
  (`internal/cli/verify.go:122`, `internal/cli/verify.go:182-183`); the
  doc comment's exit contract and the command's `Long` text.
- `internal/workflow/verify.go`: `ClosureOptions` on `VerifyOptions`;
  `VerifyClosureOptions` JSON type; `ClosureOptions` field after
  `ClosureExplanations` (`internal/workflow/verify.go:183`);
  `DefaultStartCommit` on `VerifyClosureExplanation`
  (`internal/workflow/verify.go:193-198`); `State` on
  `VerifyClosureLanding`; a schema constant `"1.5"` used at
  `internal/workflow/verify.go:240-245` and
  `internal/workflow/verify.go:287-292` only in option runs; the D63
  library guard and option copy in `RunVerify`
  (`internal/workflow/verify.go:212-219`); the human line in
  `WriteHumanReport`; the `verifySchemaVersion` doc comment
  (`internal/workflow/verify.go:80-81`) changes to say that default
  runs emit 1.4 and option runs emit the additive superset 1.5.
- `internal/workflow/verify_all.go`: the same guard and copy in
  `RunVerifyAll`; aggregate `closure_options` and schema `"1.1"`; the
  header line in `WriteHumanAggregate`.
- `internal/workflow/verify_closure_history.go`: effective limits; two
  tokens and the count comment; `a3ProofKey.options`; the eligibility
  check, precheck and start-aware walk; the detail suffixes; the state
  gate; `default_start_commit` and landing `state`; the R28 start
  suffix.
- `internal/workflow/verify_closure_history_exec.go`: the new advisory
  in `a3Publish`.
- `internal/workflow/verify_landed.go`: the advisory constant and the
  vocabulary comment.
- `internal/workflow/verify_overlap.go`: the `a3DisclosureSuffix`
  clause.
- The run context gains one options field, set by `RunVerify` and
  `RunVerifyAll` and never by nested runs.

**Existing tests that change.**
- `TestACL114_ClosedVocabularies`
  (`internal/workflow/verify_landed_grouph_test.go:333-350`): nine
  advisory codes.
- The default schema pins
  (`internal/cli/verify_landed_cli_test.go:186`,
  `internal/workflow/verify_landed_grouph_test.go:300`,
  `internal/workflow/verify_test.go:486`) stay `"1.4"`; new pins assert
  `"1.5"` for option runs.
- The A5 golden chain `verifySchemaGoldenChain`
  (`internal/cli/verify_overlap_golden_test.go:67-78`) gets **no** new
  step, because default output is unchanged. New A6 goldens cover option
  runs.

**Release comparator.** `testdata/a6-comparator/`, modeled on the A5
comparator (`internal/workflow/verify_closure_history_comparator_golden_test.go:26`),
pins default JSON, human and exit bytes of the current build to
v0.23.0 (`78c421179f8dc440c0a3c18beb340c55019c1396`) for the A5
comparator fixtures plus the A6-E1, A6-E3, A6-E6 (k = 33) and A6-E9
shapes, with **no lift step**.

**Docs.**
- `SPEC.md:362-368`: add the 1.5 sentence (option runs only;
  `closure_options`, `default_start_commit`, landing `state`, the new
  advisory).
- `SPEC.md:421-461`: a new "Historical-closure options (v0.23.1,
  schema 1.5)" paragraph after the A3 paragraph, covering the flags,
  grammars, ceilings, exit codes, `--no-write` requirement, both new
  tokens and the upstream-merged rule, including that a removed
  feature cannot explain history.
- `SPEC.md:693`: append "1.5 for option runs since v0.23.1".
- `docs/prds/PRD-legacy-migration-adoption.md:549`: "current verify
  schema 1.4 (1.5 only with historical-closure options)".
- Skills, all six surfaces (`assets/skills/claude/tessera-patch/SKILL.md`,
  `assets/skills/copilot/tessera-patch/SKILL.md`,
  `assets/skills/cursor/tessera-patch.mdc`,
  `assets/skills/windsurf/windsurfrules`,
  `assets/workflows/tessera-patch-generic.md`,
  `assets/prompts/copilot/tessera-patch-apply.prompt.md`): append to the
  "Verify before composing." bullet the sentence "Historical-closure
  options (`--closure-*`) are for a human-requested investigation: they
  require `--no-write`, appear in the report, and never skip history."
  Add the parity anchor `{"verify-freshness/closure-options",
  "Historical-closure options (`--closure-*`)"}` next to
  `assets/assets_test.go:100-101`.
- `CHANGELOG.md`: a v0.23.1 section naming the six flags, schema 1.5
  (option runs only), aggregate 1.1, the two tokens, the advisory, and
  the `--no-write` requirement.
- Release pins in the gated commit, never the tag commit (AGENTS.md
  Wave-Close Checklist): `rgaCurrentChangelogRelease`
  (`assets/recipe_authority_parity_test.go:16`) becomes `"0.23.1"`, and
  the heading and boundary pins at
  `assets/recipe_authority_parity_test.go:886-887` move to the v0.23.1
  heading and the v0.23.0 boundary.

**CI.**
- **Linux, macOS, serial and lanes.** New tests are named `TestA6…`,
  so they fall in the existing non-S6/S7/AVP shard 1 of
  `scripts/wave-close-test-shards.sh`; no partition change.
- **Windows (supervisor choice, A6R1-2).** The Windows job's only
  blocking A3 step runs `^TestA5Windows` against
  `internal/workflow/testdata/a5-windows-leaves.txt`
  (`.github/workflows/ci.yml:282-299`); other Windows tests do not
  block. The Windows-relevant A6 tests are therefore also registered
  as `TestA5Windows/A6-…` leaves through the `a5Leaf` table
  (`internal/workflow/verify_closure_history_gate_test.go:22`), and
  the manifest is regenerated and checked by
  `TestA5LeafManifestMatchesWindowsGate`
  (`internal/workflow/verify_closure_history_manifest_test.go:3`). At
  minimum: A6-T4 to A6-T8, A6-T15, A6-T25, A6-T41 and A6-T45, all
  `[required]`. The CI step and its guards keep their command text.
  A leaf that cannot run natively on Windows is reported to the
  supervisor, not silently made `[optional]`. Rejected: a new
  blocking `^TestA6Windows` step (more CI and guard surface for the
  same coverage) and non-blocking Windows coverage (A6 changes the A3
  paths that A5 deliberately gated on Windows).
- **Runtime.** Fixtures reuse `git fast-import` (A6-E4) and the A6.1
  sizes: 1025 commits, 513 paths, 33 landings. No test builds a
  ceiling-sized history; A6-T9 only parses ceilings. Shard 1 keeps
  its 40-minute per-process budget, and the Windows A3 step keeps its
  40-minute timeout; implementation reports both measured durations
  with its exact-head CI evidence.

## Amendment 6 — tests (mutation-sensitive)

Each test names the mutation it must catch. Fixtures are the A6.1
shapes unless stated. "No Git" is asserted with the existing Git
invocation counter or a counting shim on `PATH`.

- **A6-T1 Default identity.** With no closure flag, single and `--all`
  JSON, human and quiet outputs on the A5 comparator fixtures and
  A6-E1/A6-E3/A6-E6/A6-E9 are byte-identical to v0.23.0 (schema 1.4,
  aggregate 1.0, no `closure_options`, released R29 texts). *Mutation:*
  emit `closure_options` or 1.5 unconditionally; add a suffix to
  default details.
- **A6-T2 Explicit defaults are an option run.** Every flag given with
  its default value yields schema 1.5, `closure_options` with defaults,
  the human line, and otherwise the default bytes. *Mutation:* compare
  values to defaults instead of "changed".
- **A6-T3 `=false` alone.** `--closure-allow-upstream-merged=false`
  gives `upstream-merged=off`, schema 1.5. *Mutation:* stock bool
  semantics that ignore an explicit false.
- **A6-T4 Walk limit raised.** The A6-E3 fixture passes with
  `--closure-walk-limit=1025` (`commits_walked` 1025) and refuses with
  `=1024` plus the "(limit set by --closure-walk-limit)" suffix.
  *Mutation:* `>=` instead of `>`; suffix on ungiven flags.
- **A6-T5 Walk limit lowered.** A6-E10's two-commit walk refuses with
  `--closure-walk-limit=1`. *Mutation:* clamp to the default.
- **A6-T6 Footprint limit.** A three-path M refuses at `=2` with the
  suffix and passes at `=3`; a 513-path M refuses by default and passes
  at `=513`. *Mutation:* the constant is still used.
- **A6-T7 Touching limit.** The k = 33 fixture passes at `=33` and
  refuses at `=32` with the suffix. An option run that sets only the
  walk limit refuses the same fixture `landings-bound` with the
  released text and no suffix. *Mutation:* the constant is still used;
  suffix on an ungiven bound.
- **A6-T8 Explaining-paths limit.** A 513-path X refuses by default and
  passes at `=513`; a three-path X refuses `explaining-patch` at `=2`
  with the "(limit set by --closure-explaining-paths-limit)" suffix.
  *Mutation:* the constant is still used.
- **A6-T9 Ceilings.** Each limit flag accepts its ceiling exactly; the
  ceiling plus one exits 1 with the D59 message, with no store open and
  no Git (run in a non-tpatch directory with a counting shim).
  *Mutation:* off-by-one ceiling; check moved into `RunE`.
- **A6-T10 Limit grammar.** `0`, `-1`, `+5`, `010`, `0x10`, `1_024`,
  `1e3`, `" 7"`, `"7 "`, empty, fullwidth `１`, Arabic-Indic `٧`, and a
  25-digit value each exit 1 before `RunE` with no Git. *Mutation:*
  stock `pflag.Int` or `strconv.Atoi` without the pattern.
- **A6-T11 Repetition.** A limit flag twice exits 1; `--closure-start`
  naming one member twice exits 1; two different members succeed;
  `--closure-allow-upstream-merged --closure-allow-upstream-merged=false`
  exits 1.
  *Mutation:* last-wins.
- **A6-T12 Start grammar.** Exit 1 for: no `=`, two `=`, empty member,
  empty commit, `Provider`, `a--b`, `-a`, a 61-byte slug, a non-ASCII
  slug, uppercase hex, 7- and 39-character prefixes, 41 characters,
  `HEAD`, `main`, `v0.23.0`, `HEAD~1`. No Git. *Mutation:* `rev-parse`
  or a prefix match.
- **A6-T13 Combination order.** Exit 2 with exact messages and no Git,
  in this order: slug-shape errors first; then `--closure-start` with
  `--all`; then each of the six flags without `--no-write`. *Mutation:*
  reorder; open the store first.
- **A6-T14 Unknown start member.** Exit 2 after the store opens, with
  no Git. *Mutation:* skip the check.
- **A6-T15 Start positive.** On A6-E7 with
  `--closure-start provider=<L1>`: `passed`, `member_landing_commit` L1,
  `default_start_commit` L2, `commits_walked` 2, landings
  [`upgrade`@U], R28 with the start suffix, human line
  `starts=provider@<L1>`. Without the flag, A6-E7's `start-not-clean`.
  *Mutation:* stop at the first member of E.
- **A6-T16 Start equals default.** On A6-E1 with the default start:
  same explanation as default plus `default_start_commit` equal to
  `member_landing_commit`, and R28's "which is also the default start"
  form. *Mutation:* omit the field when equal.
- **A6-T17 `walk-start-ineligible`.** S is (a) an unknown full ID,
  (b) another feature's landing, (c) a landing of M whose trailers are
  not exact, (d) M's untrailered content commit. Each refuses before
  any `diff-tree` process. *Mutation:* fall back to the default start.
- **A6-T18 `walk-start-not-reached`.** S ∈ E only through a merge's
  second parent, and S newer than A: each refuses with the token.
  *Mutation:* report `walk-bound` or the root-reached `not-first-parent`.
- **A6-T19 Newer touching landing of M.** A newer exact landing of M
  that changes F lies between S and A: `self-landing`. *Mutation:* skip
  members of E inside R.
- **A6-T20 Shallow.** S lies beyond a shallow boundary: the precheck
  falls through and the walk refuses `shallow-boundary`, never
  `walk-start-not-reached`. *Mutation:* treat a shallow root as a true
  root.
- **A6-T21 Start beyond the bound.** `walk-bound` with "back to the
  requested landing S of M". *Mutation:* default wording.
- **A6-T22 Merge between A and S.** `merge-in-range`. *Mutation:* the
  precheck's first-parent hop leaks into the walk.
- **A6-T23 Nested start.** A descendant's nested verify proves M with
  the start; `descendants[0].closure_explanations[0].default_start_commit`
  is set, and the parent's own `closure_explanations` and advisories are
  unchanged. *Mutation:* start read from `opts`, or merged upward.
- **A6-T24 Unused start.** A start for a member that is never proven
  changes nothing except `closure_options`. *Mutation:* refuse unused
  starts.
- **A6-T25 Upstream-merged positive (real commands).** Build A6-E9 with
  the real `tpatch reconcile` upstreamed path and, separately,
  `tpatch reconcile confirm-upstreamed`. With the flag: `passed`,
  landing `state: "upstream_merged"`, the new advisory directly after
  R28, both in human output. A hand-built consistent legacy record
  (outcome `upstreamed`, empty verdict) also passes. *Mutation:*
  advisory missing or misplaced; `state` set on applied X; requiring a
  non-empty verdict.
- **A6-T26 Flag off.** Default and `=false`: released
  `explaining-state` detail. *Mutation:* default on.
- **A6-T27 Retirement inconsistent.** State `upstream_merged` with
  outcome not `upstreamed`, or verdict `false-positive`: refuses with
  "without confirmed retirement" even with the flag. *Mutation:* state
  check only; reading the disk instead of the inventory.
- **A6-T28 Other states.** `rejected`, `unapplied`, `blocked` and a
  pre-apply state still refuse with the flag. *Mutation:* admit any
  non-applied state.
- **A6-T29 Untrailered adoption.** `unexplained-commit` with the flag.
- **A6-T30 Cherry-picked adoption with copied trailers.**
  `explaining-evidence` ("2 matching attestations"). *Mutation:* skip
  the prefilter for `upstream_merged` X.
- **A6-T31 Upstream pointers are not evidence.** `upstream_commit` on X
  and `satisfied_by` on a dependent both name the touching commit; X has
  no landing there; still `unexplained-commit`. *Mutation:* consult
  either field.
- **A6-T32 Retired artifacts.** With the flag on: (a) patch removed →
  `explaining-evidence`; (b) generation made stale →
  `explaining-generation`; (c) X dropped by the real `tpatch reconcile
  --auto-drop-merged` → `explaining-evidence` with "not a readable
  recorded feature". *Mutation:* fall back to `upstream_commit` or
  skip X when its feature is gone.
- **A6-T33 Adoption through a merge.** `merge-in-range`.
- **A6-T34 Nested upstream-merged.** The descendant's landing carries
  `state`, R27 gains the upstream-merged clause, and the parent gets no
  new advisory. *Mutation:* merge nested advisories.
- **A6-T35 Unchanged roles.** An `upstream_merged` M is skipped as
  released; an `upstream_merged` T verifies as released; X equal to T
  stays `self-landing`, with the flag on.
- **A6-T36 Memo key (white-box).** In one context, proofs that differ
  in any one of the six key components never share a memo entry; equal
  components do. *Mutation:* drop any component.
- **A6-T37 Options on the context.** A nested proof that needs a raised
  walk limit passes only when the run sets it, although
  `runNestedVerify` still passes `VerifyOptions{NoWrite: true}`.
  *Mutation:* read options from `opts`.
- **A6-T38 `--all`.** Option run: each entry report is 1.5 with
  `closure_options`; the aggregate is 1.1 with `closure_options` even
  when every row is skipped or error; the human header line and quiet
  footer line appear; limits apply to every feature. *Mutation:*
  aggregate field missing on all-skipped runs.
- **A6-T39 Human placement.** The line follows the verdict line in
  normal, quiet and `--json` (stderr) modes; `--json --quiet` emits no
  human text. *Mutation:* line in the wrong stream or position.
- **A6-T40 No persistence.** An option run with `--no-write` leaves
  every `status.json` byte-identical and creates no temp file; the
  library guard returns an error with zero Git processes.
  *Mutation:* guard after `newVerifyRunContext`.
- **A6-T41 HEAD-move withdrawal.** During an option run that would
  publish an upstream-merged explanation: R30, `snapshot-unstable`, no
  explanation, neither advisory, `closure_options` retained.
  *Mutation:* new advisory appended outside the gated loop.
- **A6-T42 Refused report.** A pre-apply target in an option run gets a
  1.5 refused report with `closure_options`. *Mutation:* version only on
  the main path.
- **A6-T43 R29 vocabulary.** 27 tokens, the two new ones last, suffix
  text unchanged. *Mutation:* insertion in the middle.
- **A6-T44 Advisory vocabulary.** `TestACL114_ClosedVocabularies` has
  nine codes.
- **A6-T45 Argument overflow.** A shim makes the touch query fail to
  start (over-long argument list) under a raised footprint limit:
  `query-failed`, never a pass or `footprint-bound`.
- **A6-T46 Determinism.** Two runs with starts given in different argv
  order produce identical reports apart from `verified_at`.
- **A6-T47 Refusals unaffected.** With every option set to permissive
  values: `repository-selection`, `non-ascii-path`,
  `non-canonical-path`, `path-alias-hazard`, `replaced-history`,
  `shallow-boundary` and an execution-root refusal are unchanged.
  *Mutation:* options checked before admission.
- **A6-T48 Docs and parity.** The skill anchor is present in all six
  surfaces; SPEC names schema 1.5 and both tokens; the release pin names
  v0.23.1.
- **A6-T49 Release comparator.** Default outputs equal the v0.23.0
  goldens with no lift (D65).

## Amendment 6 — consequences

- A user can investigate a real repository past each fixed bound, from
  an older recorded landing of M, or through retired upstream-merged
  features, without any default changing and without any verdict being
  stored.
- Worst-case cost per blocked member grows with the ceilings: one
  `diff-tree` over up to 65,536 pairs (about 4 s, A6-E5) plus up to 771
  Git processes at the touching ceiling (about 11 s at A6-E6's rate).
  Several blocked members multiply this. The defaults' cost is
  unchanged.
- Schema 1.5 and aggregate 1.1 appear only in option runs, so tools
  that pinned `"1.4"` keep working for every default run. A consumer
  that wants options must accept 1.5.
- Two R29 tokens, one advisory code and three report fields are added;
  all are closed and listed here.
- An option run can be stricter than the default (lower bounds). That
  is intended and disclosed.
- On Windows, whose command lines are limited to 32,767 characters, a
  raised footprint or explaining-paths limit may in practice be
  bounded by the command-line limit and refuse `query-failed` (D59).
  That is fail-closed; A6-T45 is a blocking Windows leaf.
- Persisting non-default verdicts (Q1, P-a) remains possible later, but
  it needs a schema change and a `doctor` change that are
  downgrade-unsafe (A6-E14).

## Amendment 6 — autonomous choices

Each was decided by the drafter as routine within the approved scope
and is open to review:
1. "Given" is pflag's changed state, and `closure_options` reports
   effective values (D58).
2. Value errors exit 1 from `Set`; combination errors exit 2 in `RunE`
   (D59, D61).
3. Limit, start (per member) and boolean closure flags may not repeat
   (D58).
4. `--closure-allow-upstream-merged` is a strict boolean (D58).
5. The start member grammar is a `Slugify` fixed point, and the commit
   must be a full lowercase object ID (D61).
6. The start applies to every proof of that member in the invocation,
   nested ones included (D61).
7. The reachability precheck exists to name the real cause
   (`walk-start-not-reached`) and falls through in shallow cases (D61).
8. Start checks run after footprint and lexical admission, so every
   Amendment 5 path refusal keeps precedence (D61).
9. No "used" marker; `default_start_commit` shows use (D61).
10. An `upstream_merged` X must have a consistent retirement record
    (D62).
11. The aggregate gets its own `closure_options` (D58).
12. A newer landing of M that changes F stays `self-landing`; proving
    M's own re-landing is out of scope (D61).
13. The R28 message gains a start suffix only when a start was
    requested for that member (D61).
14. Windows coverage: Windows-relevant A6 tests are blocking leaves
    under `TestA5Windows` (D65). Chosen by the supervisor in review
    (A6R1-2), not by the drafter.

## Amendment 6 — operator questions

**Answered 2026-12-10 (OL-D14):** Q1 P-b, Q2 the recommended ceilings,
Q3 refuse. The text below is kept as asked.

- **Q1 — Persistence.** Recommended: **P-b**, option runs require
  `--no-write` and nothing is stored (D63). Alternative: P-a, persist
  `verify.closure_options` with schema, `doctor` and label changes,
  which v0.23.0 `doctor` rejects (A6-E14).
- **Q2 — Ceilings.** Recommended: walk 65536, footprint 4096, touching
  256, explaining paths 4096 (D59). Alternatives: smaller caps (for
  example 8192 / 1024 / 128 / 1024), or no caps (rejected for resource
  safety).
- **Q3 — `--closure-start` with `--all`.** Recommended: refuse (exit 2),
  because a start is a per-investigation choice and `--all` also
  verifies M itself, where a start for M has no meaning. Alternative:
  allow it run-wide, keyed by member as in single-feature runs.

## Amendment 6 — review disposition (OL-D13)

| Finding | Where addressed |
|---|---|
| A6R1-1 MED, feature removal | D62 "What it may lack" names auto-drop, `remove` and cascade removal; A6-T32 (c); D65 SPEC clause. |
| A6R1-2 MED, Windows blocking coverage | D65 CI (A6 leaves under `TestA5Windows`); consequences; autonomous choice 14. |
| A6R1-3 LOW, "newest landing" | D61 disclosure and R28 suffix say "default start"; A6-T16. |
| A6R1-4 LOW, R3-x row | A6.2 row reworded. |
| A6R1-5 LOW, D50 steps gloss | D62 rule lists cardinality and self, the prefilter inside step 3, the path limit inside step 6. |
| A6R1-6 LOW, boolean repetition | D58 (at most once), A6-T11, autonomous choice 3. |
| A6R1-7 LOW, schema comment and cite | D65 updates the `verifySchemaVersion` comment; D61 and the appendix cite `:24`. |
| A6R1-8 LOW, precheck shallow predicate | D61 step 2. |
| A6R1-9 LOW, test gaps | A6-T7, A6-T8, A6-T25. |
| A6R1-10 LOW, fixture runtime | D65 CI runtime note. |

## Amendment 6 — references

Source cites are at `57068039e4619d270f273f3e6dcdfa77f19cc2aa`.
- Operator scope: `docs/handoff/CURRENT.md` at the base, "Amendment 5
  operator confirmations (2026-11-29T10:30Z)", items 1, 2, 7 and 8; this
  ADR's D57 "v0.23.1 follow-ups"; `docs/ROADMAP.md` row "Next: #25 A3
  options".
- Amendment 5 sections used: D47 (walk, E, the "only choice" text),
  D50 (step 4), D51 (start ladder), D53 (R29), D54 (withdrawal), D55
  (determinism and nested disclosure), D56 (implementation surface and
  goldens), D57 (follow-ups), A5.2 (review classes).
- Evidence (private, git-ignored): `bin/ol/a6/` files named in A6.1 with
  their SHA-256; scratch repositories under `$SCRATCH`.

## Amendment 6 — claims-audit appendix

| Claim | Cite at `57068039` |
|---|---|
| R29 vocabulary has 25 tokens in table order | `internal/workflow/verify_closure_history.go:24`, `internal/workflow/verify_closure_history.go:54-63` |
| Bounds are constants 1024, 512, 32, 512 | `internal/workflow/verify_closure_history.go:65-71` |
| R29 suffix text | `internal/workflow/verify_closure_history.go:96-99` |
| R28 message | `internal/workflow/verify_closure_history.go:101-113` |
| Memo key is (target, member, anchor, policy, envDigest) | `internal/workflow/verify_closure_history.go:131-139` |
| Closure memo is per run state | `internal/workflow/verify_closure_history.go:235-238` |
| Commit index accessor | `internal/workflow/verify_closure_history.go:713` |
| Walk stops at the first member of E; root, shallow, merge and bound refusals | `internal/workflow/verify_closure_history.go:723-767` |
| Footprint bound | `internal/workflow/verify_closure_history.go:791-792` |
| Touching bound | `internal/workflow/verify_closure_history.go:878-880` |
| Self-landing | `internal/workflow/verify_closure_history.go:944-946` |
| X prefilter, evidence, state gate, binding, path limit | `internal/workflow/verify_closure_history.go:969-999` |
| Proof memo and proof order | `internal/workflow/verify_closure_history.go:1053-1107` |
| Trigger receives E as `attestations` | `internal/workflow/verify_closure_history.go:1114-1163` |
| Publish gates precede the R28 loop | `internal/workflow/verify_closure_history_exec.go:140-206` |
| Withdrawal clears explanations | `internal/workflow/verify_closure_history_exec.go:241-257` |
| Report schema constant and options | `internal/workflow/verify.go:82`, `internal/workflow/verify.go:84-87` |
| Report fields and closure types | `internal/workflow/verify.go:138-204` |
| `RunVerify` builds a fresh context | `internal/workflow/verify.go:212-219` |
| Refused report uses the schema constant | `internal/workflow/verify.go:287-292` |
| Persistence only without `--no-write` | `internal/workflow/verify.go:426` |
| Human verdict line and advisories | `internal/workflow/verify.go:475-508` |
| Aggregate schema 1.0, entry shape, header and footer | `internal/workflow/verify_all.go:34`, `internal/workflow/verify_all.go:50-73`, `internal/workflow/verify_all.go:299-327` |
| Nested verify passes only `NoWrite` | `internal/workflow/verify_overlap.go:646-665` |
| Generation binding has no state check | `internal/workflow/verify_overlap.go:389-443` |
| R27 historical-closure suffix | `internal/workflow/verify_overlap.go:907-918` |
| Advisory vocabulary of eight | `internal/workflow/verify_landed.go:98-117`, `internal/workflow/verify_landed_grouph_test.go:333-350` |
| A3 run state built after the Git floor | `internal/workflow/verify_landed.go:657-661` |
| CLI exit contract, flag reads, shape rules, store open, quiet lines, flags | `internal/cli/verify.go:36-41`, `internal/cli/verify.go:71-87`, `internal/cli/verify.go:122`, `internal/cli/verify.go:149-152`, `internal/cli/verify.go:182-183` |
| confirm-upstreamed writes only status fields | `internal/cli/cobra.go:3153-3160` |
| Reconcile sets `upstream_merged` | `internal/workflow/reconcile.go:1380-1382` |
| Retirement predicate | `internal/workflow/retirement_audit.go:38` |
| `satisfied_by` requires an upstream-merged parent | `internal/store/validation.go:227-234` |
| D1 rejects unknown fields | `internal/workflow/doctor_d1.go:72-74` |
| Verify record shape and mirrors | `internal/store/types.go:290-296`, `internal/intent/status_schema.go:65`, `internal/intent/status_schema.go:133` |
| Slug grammar and precedent | `internal/store/slug.go:14-50`, `internal/cli/feature_unapply.go:129` |
| Full object ID shape | `internal/gitutil/closure_history.go:115-126` |
| Feature existence is a stat | `internal/store/claims.go:90-92` |
| Default schema pins | `internal/cli/verify_landed_cli_test.go:186`, `internal/workflow/verify_landed_grouph_test.go:300`, `internal/workflow/verify_test.go:486` |
| Golden chain | `internal/cli/verify_overlap_golden_test.go:67-78` |
| A5 comparator release pin | `internal/workflow/verify_closure_history_comparator_golden_test.go:26` |
| Memo key test | `internal/workflow/verify_closure_history_memo_test.go:54-55` |
| Skill parity anchors and release pins | `assets/assets_test.go:100-101`, `assets/recipe_authority_parity_test.go:16`, `assets/recipe_authority_parity_test.go:886-887` |
| SPEC schema sentence, A3 paragraph, schema history | `SPEC.md:362-368`, `SPEC.md:421-461`, `SPEC.md:693` |
| Legacy PRD schema sentence | `docs/prds/PRD-legacy-migration-adoption.md:549` |
| Removal commands delete the feature directory | `internal/cli/reconcile_auto_drop.go:41-69`, `internal/cli/c1.go:559`, `internal/cli/feature_deps.go:389`, `internal/cli/feature_deps.go:444`, `internal/store/store.go:683-692` |
| A missing X refuses `explaining-evidence` | `internal/workflow/verify_closure_history.go:947-949` |
| Publish's shallow predicate | `internal/workflow/verify_closure_history_exec.go:198` |
| Schema version doc comment | `internal/workflow/verify.go:80-81` |
| Windows blocking A3 step, leaf table and manifest check | `.github/workflows/ci.yml:282-299`, `internal/workflow/verify_closure_history_gate_test.go:22`, `internal/workflow/verify_closure_history_manifest_test.go:3` |

## Amendment 6 — CI partition note (OL-D32, 2026-12-11)

Appended after acceptance. It changes no decision above except the one
partition sentence named here, and no test, threshold or timeout.

- **Measured reason.** On the old validation Mac (ADR-052 serial gate),
  shard 1's `internal/workflow` test process took 2,325 s at v0.23.0.
  Hosted macOS CI measured that package at 1,547 s at v0.23.0 and at
  1,766-1,945 s with the A6 tests, so the old Mac projects to about
  2,650-2,920 s, over the 2,400 s that `-timeout 40m` allows one test
  binary. A local serial run of the package (`GOMAXPROCS=1`, `-p=1`)
  attributed 805 s of its 1,506 s (53%) to `^TestA5.*$`, including
  564 s for `TestA5Windows`.
- **New shard.** The Linux and macOS CI `Test` step, the serial
  wave-close script and the lane runner add one shard,
  `go test ./... -count=1 -timeout 40m -run '^TestA5.*$'` (with `-p=1`
  in the scripts), and shard 1's skip becomes
  `'^Test(S6[A-Z].*|S7[A-Z].*|AVP.*|A5.*)$'`. The shard selects 47
  `internal/workflow` and 12 `internal/gitutil` tests. It is shard 14 of
  the serial script, and the lane runner keeps it in lane A right after
  shard 1.
- **Unchanged.** Every top-level test still runs in one blocking shard,
  the same set as before, and every process keeps its 40-minute timeout.
  The Windows A3 step keeps its command text and its lines
  (`.github/workflows/ci.yml:282-299`).
- **Superseded.** D65's **CI** sentence "no partition change" is
  superseded for the serial, lanes and CI partition only: new `TestA6…`
  tests still fall in shard 1, but the A5 tests now run in shard 14.
  The rest of D65 stands.

### OL-D152 — Split the residual shard after the rev17 CLI timeout (2026-12-16)

Rev17 command 04 exhausted the 40-minute `internal/cli` package budget.
Keep that timeout and uncached execution. In the serial script and blocking
non-Windows CI, shard 1 now skips `^Test(S6[A-Z].*|S7[A-Z].*|AVP.*|A5.*|[B-HJ-R].*)$`.
Shards 2-14 remain unchanged. New `./...` shards 15-17 select
`^Test[B-H].*$`, `^Test[J-Q].*$` and `^TestR.*$`. Their disjoint union is
exactly the added exclusion; `TestI` stays with the store scratch barrier.
Old shards 15-37 become 18-40 without changing their commands. All four
splits follow shard 1 in lane A. Observer isolation and both Windows steps
are unchanged. The profiler includes all 17 broad commands in its 43-stage
plan. This supersedes the partition counts above, not the closure contract.

## Proposed Amendment 7 — Accepting a manual recipe at a validated base (GH #19)

**Status: ACCEPTED 2026-12-12 at rev-4 (OL-D59); not implemented.** The
operator approved A7.7 Q1–Q3 as proposed after the rev-4 closure review
(OL-D58). The revision history follows.
Rev-2 (2026-12-12, OL-D52) addresses the first independent review's
five HIGH and three MEDIUM findings. Rev-1 at `5819d20b` was **NEEDS
REVISION**. Rev-3 (OL-D54) addresses the review of rev-2 at `15f6e05d`,
which closed those eight and found two HIGH and one MEDIUM gap: committed
receipt slots, the final cleanup-sync boundary and the landed static
short-circuit V10 row. Rev-4 (OL-D56) addresses two findings at `83e2296c`:
agreement before typed verify selection, and unchanged transaction outputs.
Rev-4 is the accepted text.
Baseline: v0.23.1 (`f15d1618`), planning tree `17f26324`. This would
amend D15's **forward** anchor sources, R24, and the implement-only Path B
checkpoint. It does not replace Amendments 1–6. See [#19](https://github.com/tesseracode/tesserapatch/issues/19),
the [legacy PRD §§6, 10, 11.1](../prds/PRD-legacy-migration-adoption.md),
[R19 §§3–7](../state-of-the-art/case-studies/legacy-adoption-2026-12/gh19-manual-recipe-provenance.md),
[ADR-024 A2/A3/A10](ADR-024-patch-generation-manifest-boundary.md) and
[ADR-036 D6/D10/D15/P6](ADR-036-recipe-coverage-authority.md). OL-D25
accepted the family and reserved **names**, not the following decisions.
The [artifact-validation PRD §12.4](../prds/PRD-artifact-validation-and-provenance.md)
requires an announced migration contract, not just reuse of a stricter decoder.

### A7.1 Claim and command boundary

“The exact recipe owned by S was validated at B” is the entire new V10
authority. “Generated at B”, “generated at time T”, “the patch is explained”,
and “safe to apply to today's tree” do **not** follow.

| Route | Released behavior | Proposed result |
|---|---|---|
| Current generation | `workflow.RunImplement` selects provider/heuristic, writes reserialized recipe or defensive raw response, attempts `RecipeProvenance{BaseCommit,GeneratedAt,RecipeSHA256}` when HEAD is available, marks state and finalizes P6. ADR-036's `convergeRecipeProvenance` requires a fresh complete derivation reproducing exact bytes for origin repair. | Keep these generation mechanisms, sidecar schema, and P6 common success/error finalizer; neither is an adoption command. Reject a **decodable foreign owner** before inference, recipe/provenance write or state mark; a rejected write owes no P6. Do not turn the existing raw-undecodable producer event into manual acceptance. A sidecar seen later, including a hand-written one, is an **origin-unverified assertion**, not authentication of its writer. |
| New manual checkpoint | `implementCmd` routes `--manual` and `--skip-llm` before provider probing. `Store.AdvanceStateManuallyWithCheckpoint` uses `os.Stat`, nonempty bytes and `json.Valid`; `manualCheckpointHook` freezes those bytes; `runManualPhase` advances state, then calls `PublishCoverage`. No generation sidecar. | Both spellings mean “accept these externally authored bytes **now**”. Use captured HEAD as B; strict validation below, even for an ungated recipe. On first success write a `manual-recipe-acceptance`, normal `implementing` status/index and owed P6 E/C. No provider, timestamp of generation, patch/recipe edit or old sidecar write. No assertion that we witnessed authorship. Route CLI **and** store/library entry points: no exported presence-only implement back door; a store helper unable to orchestrate the workflow must refuse/direct the caller, not silently use the old transition. |
| Historical adoption | There is no released recipe adoption command. `prepare --manual` adopts *intent documents*; reconcile's upstream adoption retires a patch. Neither binds recipe preimages. | `tpatch recipe adopt <slug>` is a read-only assessment. `tpatch recipe adopt <slug> --publish <plan-id>` explicitly accepts that reviewed historical candidate. Only a `legacy-recipe-adoption`; never change lifecycle, index, recipe, patch, old sidecar, manifest, E or C. No gate at all ⇒ `anchor-not-needed`, no historical receipt. |

Use the existing project `--path`; no positional paths, alternate base flag,
`--force`, `--all` publication or inference from first-add time. Proposed
`tpatch recipe assess <slug> --manual` previews the manual checkpoint; plain
`implement <slug> --manual` authorizes its own single captured plan, **not**
adoption of an old recorded feature at today's HEAD. Classify fresh versus
recorded work using **both committed and live evidence** under A7.2 before
selecting B. Fresh manual acceptance permits only `requested`, `analyzed`,
`defined`, or `implementing` with no recorded apply base/patch generation;
a patch alone need not imply a generation. Recorded work cannot become
fresh by locally deleting its base, manifest or sidecar, or changing state.
Do not reopen terminal/rejected/unapplied features. Historical assessment may inspect
any lifecycle; it needs the recorded proof, not a lifecycle promotion.
Terminal reruns use A7.5, not a new checkpoint. `--json` on the two assessment
commands, publish and recovery returns the same machine decisions as human text.

Already advanced `analyzed`/`defined` features retain their state. There is
no retrospective “invalid lifecycle” sweep, new bundle-completeness gate,
or change to `analyze|define|explore --manual` (including their alias, empty
Markdown and followed-link cases), `prepare`, or how `next` chooses phases.

**Proposed replacement of the released applied repair instruction.**
ADR-036 D17.3, `SPEC.md`'s incomplete-coverage guidance and
`RecipeExecutePreflight` currently recommend authoring a recipe then
`implement --manual`, including an explicit `applied` → `implementing`
transition. A7 would remove that transition for recorded work; historical
adoption is **not** its replacement for P6 publication. This is a separate
operator choice in Q2, not an incidental tightening. Until cutover the
released instruction remains binding.

At cutover, change both D17.3 state-selected blocks and every copy of the
instruction: fresh work may use the strict checkpoint; recorded work must
not be sent to it. For an applied feature retain “effects are materialized;
no reapply is needed” and the verify/status actions. If its recipe is missing,
there is nothing to adopt; if undecodable, preserve it for inspection. Neither
condition has an in-place P6 repair command in this slice. An operator may
author a complete recipe deliberately and then run the **read-only**
`recipe adopt` assessment against the recorded B; successful publication
validates those current bytes at B but leaves lifecycle and incomplete E/C
unchanged. Do not call this repair of missing bytes or coverage. If proof or
bindings refuse, report “no supported in-place acceptance; preserve the
evidence for a separately reviewed re-authoring workflow”, not a checkpoint,
receipt deletion, status edit or a provider rerun that promises to fix it.
Non-applied recorded features retain D17.3's explicitly reviewed external
canonical-patch procedure where applicable; adoption does not materialize
effects. A dedicated recorded re-authoring/P6 repair route is deferred and
must be designed separately if the operator rejects this loss of capability.

### A7.2 One capture, owner first, literal proof

1. Validate argv slug with `intent.CanonicalSlug`, without trimming,
   slugifying or interpolating unvalidated input. Discover the workspace,
   pin its actual root and Git worktree/private/common directory identities;
   verify Git's worktree root is this store root. Detect pending transactions
   before ordinary consumption. Read the canonical recipe as **raw bytes**.
   Strictly tokenize one UTF-8 object through EOF: no duplicate decoded keys,
   unknown or case-folded keys, null typed values, invalid scalar strings,
   trailing JSON or ambiguous fields. For *new acceptance* require `feature`
   string and nonempty `operations` array. Use the `ApplyRecipe` /
   `DecodeApplyRecipeStrict` enum, but that function's nonempty feature
   and single `Decode` are insufficient. Compare `recipe.feature == slug`
   byte-for-byte, also bind the status slug to its directory. No provenance
   selection, `created_by` lookup, later-touch/supersession calculation,
   preimage test, write, or severity downgrade before owner validation.
2. Validate every operation in order. Exact keys are `type`, `path`,
   `content`, `search`, `replace`, `created_by`, `preimage_hash` as
   applicable: `write-file` / `append-file` need string `content` (empty
   is representable); `replace-in-file` needs nonempty `search` and string
   `replace` (may delete); `ensure-directory` needs no content. Allow the
   released serializer's empty unused content/search/replace strings; reject
   nonempty irrelevant fields. Nonempty `created_by` only on append/replace,
   canonical declared parent under the captured graph rules below. A gate
   key is legal only on `write-file`: omission ≠ `""` ≠
   `sha256:<64 lowercase hex>`; JSON null is not omission. Keep exact op
   order and raw recipe hash including whitespace/LF. No repair, reformat,
   gate insertion/deletion or normalized-text comparison.
3. Use one stable input inventory for both proof and plan: raw status, config
   and applicable DAG/parent evidence, old provenance, both receipt slots
   (live **and** at H), manifest, patch, E/C, captured HEAD H, object
   format, Git/history controls
   and every input to the manual status/index renderer. Record absence
   separately from empty, unreadable and malformed. Preserve a matching
   sidecar verbatim (pre-hash omission allowed); when present for new
   acceptance require one unambiguous old-schema object, valid full base and
   parseable RFC3339 generation-time *assertion*, optional exact raw hash.
   A different asserted base/hash blocks coexistence; never treat an invalid
   sidecar or receipt as missing. Existing malformed manifest blocks a
   #19 writer, not a change to native D7. Validate existing E/C as absent
   pair or independently decodable, cross-bound event/coverage; do not
   mistake a truthful incomplete/previous producer observation for corruption.
   Historical adoption preserves prior evidence; missing E/C is not created.
   For manual plans also snapshot `artifacts/recipe-stale.json` as a **read
   role**: presence plus exact raw length/hash/mode/native identity if present.
   It is not a sixth output. Require the same safe regular-leaf checks and
   bounded read as other artifacts; empty regular marker is still present,
   no JSON interpretation is needed for the P6 presence bit. A link,
   nonregular, unsafe or unreadable marker is a refusal/error, never absence.
   Freeze its presence into E's `stale_marker_present` and derive C using the
   same frozen observation. Recheck its full identity at all manual publish
   boundaries, resume and private post-state validation. Historical adoption
   does not consult or alter it; it is not a lifetime V10/receipt binding.

   **Committed slots bind live slots.** Read both recipe slots in S's
   committed namespace at H with step 5's literal reads as well as live.
   An unreadable, unsupported or non-regular committed slot refuses at that
   read as `history-unavailable` or `proof-unsupported`, never absence; a
   committed regular blob of mode other than `100644` is `binding-malformed`.
   If a slot exists at H, its live counterpart must be a safe regular
   non-executable leaf with identical bytes before assessment/publication
   treats that slot as absent, takes the terminal branch or authorizes
   a write. Local deletion, substitution or an executable bit is
   `binding-conflict` (2): not a no-slot subject and not a request to
   reissue. A slot present live but absent at H (published, not yet
   committed) is the ordinary uncommitted case; its live bytes take the
   terminal branch. A deletion already committed at H, and deletion of a
   never-committed live receipt, are not detected: A7 searches no older
   commits (Q1). Verify inventories **live presence** first. Only when
   evaluating a typed forward candidate must it compare **both** slots
   against the verify run's captured H by the same rule, before selecting
   either kind. This catches a substituted receipt even if its own proof
   would pass. It adds no slot-history lookup to no-live-slot, landed,
   ungated or skipped paths. Deletion leaving neither live slot returns
   verify to released no-slot D15 behavior, never to a typed anchor.
4. **Route classification precedes choosing B on both commands.** Read
   S's committed namespace at H with literal tree/blob reads, independently
   of live status: status owner/state and all `/apply` fields, manifest
   presence and generation identities, provenance presence/base assertion,
   and unapply state/evidence. Capture raw committed blobs as well as live
   identities in the plan; missing local evidence does not erase a committed
   observation. Malformed or unavailable evidence cannot certify “fresh”.
   Both manual spellings and `recipe assess --manual` use this classification;
   historical assessment uses the same inventory, never a weaker lookup.

   Fresh admission requires a live permitted pre-apply state and either:
   (a) the entire feature namespace is genuinely absent at H, with no live
   apply/generation/unapply evidence; or (b) committed and live status both
   have permitted pre-apply states and neither has an apply base, generation,
   or unapply evidence. In (b), harmless pre-apply progression such as
   `requested` → `defined` is allowed, but locally removed or changed
   base/generation/provenance evidence is not. A partial committed namespace
   with missing status is not case (a). Validate any extant provenance under
   step 3 and its B assertion under the rules below. An extant receipt,
   live or at H, takes A7.5's terminal branch after step 3's committed/live
   agreement, not fresh admission. A pending unapply baseline
   (including a drifted live state that conceals it) is never fresh: consult
   committed and live apply/unapply evidence and the baseline guard's
   captured inputs before accepting a state-only classification. Unresolved
   status/base/generation disagreement is `base-source-conflict` (2);
   consistently recorded or pending-unapply work is `checkpoint-ineligible`
   (2) on manual, never a request to use H. Freeze and recheck all these
   observations under authority; a changed route is a stale plan.

   For admitted fresh manual work B is the captured full H.
   Historical: sole source is S's
   `status.json` `/apply/base_commit`, a unique string, **also** read at
   H from the immutable tracked status blob for that same owner. Both values
   must agree: editing local status to a different reachable commit cannot
   select a new baseline. A missing committed assertion is assessment-only,
   not an invitation to manufacture/commit one. Require B full lowercase
   OID (40 for sha1, 64 for sha256), locally a **commit itself**, not a tag
   peeled to a commit, and ancestor of or equal to H. No revisions, short
   IDs (even unique), alternative generation, searched parent, first-add,
   head substitution, patch-only or operator-asserted base. Distinguish a
   negative ancestry answer from missing objects/incomplete history. Refuse
   shallow/partial, grafted or replaced history for this proof. A matching
   committed statement is corroboration of a recording, not its authenticity:
   a consistently forged record at a reachable byte-equivalent base cannot
   be distinguished locally. Report exactly the source and B reviewed.
5. Traverse B's trees by literal components with strict NUL-delimited tree
   entries (`gitutil.LsTree`, `ParseLsTree` or bounded equivalents), then
   read by **blob OID** (`cat-file blob`, no filters). Missing entry after
   a successful complete directory lookup ⇒ absent; missing object, failed
   command, truncated tree, unreadable ancestor or non-tree ancestor ≠
   absence. Extant files must be mode 100644/100755 regular blobs. Directory
   requirements are trees; no symlink or gitlink traversal. No `git show`
   with a user rev/path expression, pathspec expansion, checkout conversion,
   textconv, external driver, smudge, CRLF normalization, index or live-file
   fallback. Pin repo and OIDs; use `gitutil.HardenedNoLazyGitEnv`, no
   replacement, optional locks or lazy fetch; deny ambiguous Git environment,
   hooks, network, and writes to repository Git storage. If isolation cannot
   be established, no proof. Do not solve the general #30 issue here.
6. First compare **all gates against the initial B**, not intermediate op
   results: nonempty requires present regular blob and SHA-256 of exact raw
   bytes equal to the gate; empty requires actual absence, including when
   the existing blob equals the proposed content. Omitted gate makes no
   assertion. `preimageAtTreeWithReader`'s ordinary V10 already-postimage
   shortcut is explicitly **not** this proof. Record every op (one-based)
   and its proof scope; first failure blocks even for a superseded feature.
7. Then simulate the complete ordered recipe in a private byte/mode tree
   initialized from B (lazy literal blob lookup plus private overlay suffices).
   No product checkout or execution of repo programs. Use **execution**
   semantics, not the released dry-run's missing-parent rejection: a
   `write-file` creates missing parent directories as 0755 in the overlay,
   but cannot traverse a file, link or gitlink. Respect file vs directory,
   file creation by `write-file`/`ensure-directory`,
   existing regular file for append/replace, exact first-match replacement
   (`replaceRecipeText`), and prefix effects on repeated identical paths.
   Check *before each op* that a declared parent is S's actual declared
   dependency and its target available where required; bind effective DAG
   setting and consulted outgoing edge projections, not a live `Store` in
   the shadow. Do not resolve a missing prerequisite by applying a parent,
   guessing `satisfied_by`, using a dry-run warning or substituting a
   superseder. Unsupported dependency evidence/precondition ⇒ no acceptance.
   This is operation compatibility at B, not V7 closure, V8 patch replay,
   current execution safety, an observation of capture, or proof of intent.

**Path domain for new proofs.** Product paths are canonical slash-separated
repo-relative names. First slice admits printable ASCII segments only, no
empty, `.`, `..`, control, backslash, colon/drive, UNC, Windows reserved
basename (also before extensions), trailing space/dot, Windows forbidden
characters, administrative `.git`/`.tpatch` components or aliases. Reject
case-fold/short-name collisions, prefix file/directory conflicts and any
ambiguous resolution in affected directories; do not clean a spelling into
eligibility. Same literal path used by two ops is not two spellings. Test
POSIX and Windows names on **both**. A refusal here says unsupported proof,
not “unsafe to run” for all existing recipes. For host artifacts use held
directory-relative opens, not `filepath.Join` plus `os.Stat` or the lexical
`safety.EnsureSafeRepoPath`. Require real directories for every ancestor,
regular non-link leaves, no reparse point, alias or multiply-linked writable
leaf. On Unix use no-follow directory opens and no-follow/nonblocking leaf
opens, verify descriptor type/identity, compare entry to held handle before
and after use. Validate missing names at their held parent. Reject swapped
root, ancestor, volume/device, hard-link or case alias; `os.Root` alone follows
some in-root links. Use equivalent handle checks or refuse on Windows.
This is a logical pathname/identity guarantee on qualified local storage,
not physical confinement against a hostile kernel, mount or same-user editor.

### A7.3 Wire contract and lifetime

Use ADR-024 A2/A3 **v1**, not a `RecipeProvenance` variant. Derive exactly
two possible feature-relative slots:
`artifacts/identity-receipts/manual-recipe-acceptance/current.json` and
`artifacts/identity-receipts/legacy-recipe-adoption/current.json`.
No pointer file. At most **one of the two** per slug in this first slice;
different kind, base or bytes are not a renewal. No overwrite, stale-slot
deletion instruction, generation chain or arbitration by mtime. A legitimate
later edit can leave a stale immutable receipt; publish/forward selection
then refuses rather than obscuring history. Broader re-acceptance needs a
separately reviewed supersession design. This cost is an operator decision.

Both recipe slots are protected from ordinary `edit` and non-publication
writers even when no journal is pending. Check the safely resolved target
and its aliases, not merely the artifact token, **before** launching an
editor or performing any write. Cover the `artifacts/` fallback, direct
slot spelling, dot/path aliases and links/hard links to a slot; an unsafe
resolution refuses rather than opens. A same-named independent decoy is
not the slot. A7 does not turn receipt editing into a P7 event or allow
generic artifact-save APIs to bypass protection. Against a slot recorded
at captured H, assessment/publication detects local deletion or substitution;
verify checks agreement before **using** typed evidence, not when no live
slot remains. Before its first commit there is no committed copy to compare
against. This is not protection against external edits. Explicit whole-feature
removal remains possible under its existing policy after checking the
complete removal set and all pending work; it is not an in-place receipt
repair/renewal command. Follow ADR-024's slot-protection distinction.

Exactly `version:1`, `validation_version:1`, `kind`, `feature`,
`object_format` (`sha1|sha256`), `payload`, `receipt_id`. Follow A3's
strict decoder and canonical encoding **byte for byte**: compact UTF-8,
sorted keys, integer numbers, Go default string escapes, ordered proof
arrays, no lossy Unicode conversion, duplicate keys or extensions.
`ir_` + full lowercase SHA-256 over three concatenated byte strings:
`tpatch.identity-receipt/v1`, one NUL, canonical envelope omitting
`receipt_id` (no LF). The file is the canonical
*complete* envelope plus one LF. Recompute and compare slot/kind/slug, ID
and bytes; same ID/different bytes is conflict. Neither `pg_` nor signature.
The following defines the **recipe-kind** payload, not extensions to either
patch payload. Exactly six members; notation `D(x)` = `{"state":"derived",
"value":x}`, `V(x)` = analogous `validated`, `U` = `{"state":"unknown"}`
with no value. Each named leaf fact below has that wrapper; fixed grouping
objects and ordered arrays are containers. Identifiers inside a wrapped
value describe that one fact, not additional untagged historical claims.

| Member | Required shape and meaning for both kinds |
|---|---|
| `subject` | `{recipe:D(identity)}` of S's exact `artifacts/apply-recipe.json`. An identity value is `{present:true,sha256:<64 lower hex>,length:<bytes>,mode:<integer permission bits>}` or `{present:false}` only. Recipe always present. |
| `patch` | `{at_authorship:U}`. Neither the digest of today's patch nor an invented absence. Actual patch is a plan/P6 input, not a continuing recipe anchor. |
| `base` | `{source:D(enum),assertion:D(string),source_sha256:D(hex),commit:V(oid)}`. Enum `checkpoint-head` or `status-apply-base` is determined by kind; assertion is the observed full candidate and equals commit. Source digest = SHA-256 of A3 canonical JSON array `[source,feature,assertion]` (no LF). Role implies HEAD or the exact status field above; no free path. The historical **raw** status identities (worktree and committed blob) are separately retained in the reviewed plan/journal, not compared to future whole status. |
| `bindings` | `{prior_provenance:V(identity),prerequisites:V(hex)}`. Prior absence is proved; if present retain exact digest/length/mode and require same asserted base and optional raw hash. `prerequisites` hashes canonical `[effective_dag,rows]` with rows unique, sorted `[parent_slug,kind]` for **only declared `created_by` names actually consulted**. No declarations ⇒ `[false,[]]`; with declarations validate all even if DAG is disabled; the setting is not permission to invent a parent. No grant to any hard edge. |
| `proof` | `{method:D("literal-base-and-ordered-ops/v1"),operations:[…]}`. One row per recipe op in order: `{index:D(i),gate:V(result),execution:V("compatible")}`. Result is `{"kind":"sha256-match","sha256":hex,"blob":oid,"git_mode":"100644" or "100755"}`, `{"kind":"absent"}`, `{"kind":"ungated"}` or `{"kind":"not-write-file"}`. Only the first two are preimage proofs. Re-derive path and expected value from the exact subject at i. No content or path listing duplicated in receipt. No partial success row can be published. |
| `unknowns` | `{original_generation_time:U,original_author:U,original_generation_base:U,capture_event:U}`. Even the new checkpoint knows its **validation** base, not when/who authored those external bytes. No `generated_at`, host, wall clock, Git first-add date, reverse-edge inventory or dependent identities. |

**A valid receipt now** requires a safe stable read, no pending barrier,
A7.2 step 3's two-slot agreement at captured H, canonical self-binding,
exact current subject/prior-sidecar identities,
correct source/kind, reachable B, fresh literal gates, ordered simulation
and prerequisite projection at B. Rebuild the proposed payload from those
inputs and compare its full canonical bytes, including every proof row;
an internally consistent hash over a false result is not validation.
For adoption also recheck the *field*
at worktree and current captured committed status, not the old status
digest. For manual, use its immutable B: do **not** require current HEAD
to equal the checkpoint HEAD or a later `status.apply.base_commit` to equal
B. An unrelated commit/verify/state change is not a new receipt; a changed
source field, recipe mode/bytes, asserted sidecar, relevant edge or lost
base can invalidate use. Keep the receipt as evidence. Full assessment,
publication, selection for V10 and “already accepted” require full proof;
a binding-only status/doctor annotation is **not** “valid”. The persisted
receipt does not bind later P6 outputs, `VerifyRecord`, index, lifecycle,
whole config/status, current H or full graph. Those mutable values belong
in a publication plan, not lifetime identity.

### A7.4 Reviewed plan and bounded publication

Assessment returns `schema_version:1`, `action`, `feature`, `origin`,
`result` (`eligible|already-accepted|not-needed|blocked`), `base_source`,
candidate B, H, recipe identity, ordered proof scope, prior binding, final
write roles, proposed receipt ID, `publication_supported`, blocker code and
remediation; unavailable fields omitted, never faked. Print paths/indexes
and hashes, not bodies. `plan-id` is `rp_<64 lowercase hex>.<full ir_ ID>`.
The first digest is
SHA-256 over `tpatch.recipe-plan/v1` + NUL + canonical plan without plan ID;
the second component identifies the exact intended terminal receipt.
Only an eligible or already-accepted subject has a publish token. Bind action,
feature, proposed ID, B/H/format, all read-role identities incl. presence
and directory membership, status/index inputs, Git controls, old bindings,
and prereq evidence/proof. Sort unordered role rows by role then slug;
retain op order. Include neither clock nor machine paths. The local plan,
unlike the portable receipt, includes stable native identity tuples for
workspace, Git roots, artifact parents and extant source files so a
same-byte replacement or a token copied to another workspace does not
authorize mutation. Keep the corresponding handles pinned through commit
where used for writes. Publish re-assesses, checks the exact reviewed ID
and rechecks under authority. Membership checks cover proof roles, not
the lock/staging entries the plan itself creates. Index-renderer inputs
are manual-only; no unrelated feature's lifecycle is a historical binding.
Never read a caller-supplied plan file or run paths/commands from a receipt.

**Authority and exclusion.** Borrow the *identity checks*, not just the lock
filenames, from `candidate` and `intentlock`. For mutation/recovery on
qualified Unix filesystems hold workspace directory authority on the discovered
repo root (`intentlock.Acquire`, as in prepare), then the ADR-051 feature
hold `.tpatch/locks/reconcile/<slug>.lock`, then `.tpatch/locks/worktree-mutation.lock`,
nonblocking, released in reverse. Borrow exact held descriptors through
final verification and sync. `candidatelock.TryAcquire` can create parent
directories; before any creation bind each existing parent to the held repo
root and create missing components relative to verified directory handles.
Provide a rooted acquire/borrow adapter for the **same lock inodes and
protocol**, not a second private lock nor an unchecked `MkdirAll`. Revalidate
path-to-descriptor and directory identity at every install and on exit.
No unlinking lock files to “unlock”. Interlock prepare/intent journals and
reconcile/land pending work; their recovery belongs to their own command.

Admit one #19 transaction per workspace. For the qualified writer build
all workspace commands which can observe or mutate the participating
state/index must share the workspace exclusion from **before** pending
inspection to last read/write (a compatible shared directory hold for
ordinary operations, exclusive for #19/prepare; reuse outer hold in nested
calls, no shared-to-exclusive upgrades). Check at CLI dispatch **and** at
library transaction/consumer boundaries. Includes manual and generated
implement, prepare, status/list/next, verify single/all/nested, apply/preview,
doctor/fix, record/land/cycle/edit/amend, dependency/status saves and
reconcile/candidate writers. Refuse ordinary commands on *any* pending
#19 lane, even on a different slug because `FEATURES.md` is shared.
Exempt only store-independent help/version and read-only recovery inspection;
no reader cleans up. An entry-only “journal absent” test before later
unlocked writes is not exclusion. A complete call-site/lock-order audit
and contention tests are a writer ship gate. No global locking change on
unqualified systems that disables unrelated commands. Require operator
quiescence of other versions, Git operations, editors, sync clients and
other hosts from review through commit/recovery. Cooperating same-host
locks do not fence these; identity rechecks detect observed drift but
cannot promise to detect transient ABA by a noncooperator.

**Closed registry.** Historical publication has one final target (receipt).
Manual has **five**, not four: receipt, S's `status.json`, `.tpatch/FEATURES.md`,
`artifacts/recipe-capture-event.json` (E), `artifacts/recipe-coverage.json`
(C). `MarkFeatureState` sets `state`, `last_command`, `updated_at`, `notes`;
`SaveFeatureStatus` also tries `RefreshFeaturesIndex` and ignores its error.
Do **not** call either as an unjournaled side effect. Stage the equivalent
status from the frozen old status (preserve every other field incl. verify,
refuse unknown/lossy schema), with `implementing`, `implement`, one frozen
update stamp and note `Manual recipe accepted at <B> (<receipt_id>)`.
This note describes only the latest transition; it is not the receipt.
Render the same index from the
complete frozen list with that status substituted. No re-clock/re-render on
resume. Prior status/index mode retained, new regular outputs 0644, no
special mode bits. Derive E/C from `ObserveImplementCheckpoint` /
`ObserveCoveragePublication` semantics and `PublishCoverage`'s shared
builder/encoder/source validator, refactored to stage instead of writing
twice. Frozen raw recipe and current patch presence/bytes, `implement`,
`no-capture`, empty selectors, unavailable reference, **incomplete** coverage
even without patch; frozen stale-marker presence also feeds E/C. Never
re-read it in the staged builder or clear it to manufacture complete coverage.
Never substitute B for the P6 reference. No verify
write or generation/recipe/provenance/patch write in either transaction.

Under ignored `.tpatch/local/identity-receipts/<slug>/recipe-txn/` permit
one strict `journal.json` and one fixed journal-update temporary; no
arbitrary filenames. Verify the concrete local path is effectively ignored,
not tracked, and not an alias of a final path. Keep final slots trackable;
no `.gitignore` edit. Proposal limits: 4096 ops, 8 MiB each recipe, patch,
status, index, stale-marker read, E or C input/output/blob/constructed file, 1 MiB final
receipt/old sidecar, 4096 inventory roles and 64 MiB total proof/capture
bytes; refuse cap+1, including produced images. Journal ≤128 MiB encoded
(check cap before allocation/install), holds whole exact old/new payloads
base64, existence/length/mode/SHA, role table, receipt/plan ID, random
transaction nonce, workspace/parent identities, phase, output ownership
and directory-creation registry. Recompute plan/receipt IDs and validate
the role-specific old/new pre- and postconditions when decoding; bind each
journal revision (including phase/progress) by full SHA-256 over its
canonical body excluding the checksum. These detect inconsistency, not a
signature by a trusted administrator. Old receipt **absent**. No secret config
or product content in journal: inputs other than final roles are identities;
the only staged bodies are the allowed output/preimage roles. Mode 0600
local controls, 0700 private staging. Reserve at most one same-volume install
temporary per final role in its actual parent, nonce/role-derived, and a
single journal update temporary; no arbitrary commands/paths, recursive
delete, wildcard cleanup or symlink-following restore. Validate all encoded
bytes/schema, old/new hashes, expected slot and limits, detached staged
output for changed roles, mode and filesystem class/free-operation support
before first final mutation. Bound directory enumeration/trees/reads by cap+1; no wall-time
guarantee. Qualify held-parent `renameat2(RENAME_NOREPLACE)` on Linux /
`renameatx_np(RENAME_EXCL)` on Darwin (or reviewed same-semantics
equivalents); unsupported is a refusal, not check-then-rename. Use these
no-replace installs for initially absent leaves, atomic
replacement only for recognized prior regular files, sync files **and**
affected directories (including parent of a newly created directory).

**Classify every final role in `prepared`.** From the frozen old role and
planned postimage record `create` (absent), `replace` (existing, changed)
or `unchanged` (existing safe regular file with exactly the planned bytes
and mode). Check the classification on decode. The receipt is always
`create`. Bind every unchanged role to its original parent and native file
identity as well as mode, length and digest. It stays in the complete
output set, but has no staging file, rename, install acknowledgement or
restore step. Never adopt a different inode just because its bytes match.

**State machine.** Use a synchronized journal, not a claim that five
renames are atomic. Under continuous holds:

1. Prepare and validate the self-contained journal outside final slots.
   Atomic no-replace install/sync of `prepared` is the pending barrier;
   no final may yet have changed. Bootstrap local dirs exclusively as needed;
   residue before a valid journal is inspectable, not authority to delete.
   Predeclare all allowed missing final directories/temps; record their
   actual inode identities by durable journal update before relying on them.
   If killed between creation and ownership acknowledgement, preserve the
   ambiguous residue for manual inspection. Never assume a name proves ownership.
2. Materialize/sync staged files for `create`/`replace` roles only. Durably
   record their identities before moving them. Recheck every non-output input, H,
   original output preimages/expected absences and parent bindings before
   first install and at each boundary, treating already-installed roles as
   expected **new**, not stale original inputs. Install **receipt first
   no-replace**, then manual status, index, E, C (coverage last); absent
   roles no-replace. The installed prefix counts only roles to be written;
   verify all `unchanged` originals before the first install and at every
   boundary. Each intermediate combination is pending, **not acceptance**.
   Sync and reopen/revalidate every final and its containing directory.
3. Run a **transaction-private post-state validator**, not A7.3's public
   “valid receipt now” entrypoint. Its capability is the exact held authority
   plus the validated `prepared` journal, nonce and complete plan token;
   it is not a boolean “ignore pending” switch exposed to ordinary callers.
   Confirm the sole lane and exact recognized installed set, compare all
   five outputs (one for historical adoption) to their planned bytes/modes
   and bound parents. For `create`/`replace` require the recorded staged
   inode at the final name; for `unchanged` require the original inode there.
   Recheck all frozen non-output inputs/H/route and descriptor bindings.
   Rebuild the receipt proof/payload at B using expected post-state inputs,
   validate status/index and derive P6 E/C from the original frozen observation
   including the stale marker. This validator can attest only “this
   transaction's installed post-state matches its plan”; it cannot authorize
   V10, public no-op success or ordinary consumption while the lane exists.
   After it succeeds, atomically replace/sync the journal with `committed`.
   Only this transition across the verified set
   licenses terminal cleanup, never receipt presence alone. Remove only
   owned temporaries, syncing their parents, and journal last, syncing its
   parent. Keep the lane directory if empty: absence of the journal **and**
   no unknown residue is normal. After cleanup, full proof still required
   for use. Commit sync/cleanup failure ⇒ nonzero durability/cleanup
   uncertain, not success or automatic rollback. No acceptance or coverage
   success text on any failed run.

Public commands remain excluded while either `prepared` or `committed`
exists, and throughout cleanup. **Reader admission and writer
acknowledgement are separate facts.** A reader decides admission only from
what it observes under its own fresh hold: a lane with no journal, no owned
temporary and no unknown residue admits ordinary consumption, which still
requires A7.3's full public revalidation. That observation attests neither
that a previous writer's cleanup sync succeeded nor that any transaction
committed. The writer reports success only after the journal unlink **and**
its parent directory sync both succeed; a sync failure after unlink is
`durability-uncertain` (1). A writer killed between those two steps has
reported nothing; its terminal set (committed finals or restored old set)
was already durable, so the next reader may be admitted by the empty lane.
If the unlink did not persist and a `committed` or `rolled-back` journal
survives or reappears, the barrier reasserts while it exists and recovery
permits cleanup only: never rollback, reinstall or a second commit.
The internal validator may share pure proof helpers with A7.3, but cannot
disable the public barrier. Failure before durable commit remains precommit
recovery; failure after durable commit is cleanup-only, never rollback.

`tpatch recipe recover <slug> [--inspect | --resume <plan-id> |
--rollback <plan-id>]` (default inspect). No auto-resume, no assertion a
crash can always be repaired without operator intervention.

In every recovery phase with a valid journal, check unchanged roles
against their recorded originals, including on resume, at each rollback
boundary, before marking either terminal phase and during terminal
cleanup. A missing, changed or same-byte foreign file is a conflict:
preserve it and the journal. Never stage, restore, remove or mark an
unchanged role as transaction-owned. “All finals installed” below means
all changed roles installed **and** all unchanged originals revalidated.

| Observation under the same holds | Only permitted action |
|---|---|
| No lane/journal and no residue | Inspect `clean`. This is reader admission under the inspecting hold, not proof that a prior cleanup sync was acknowledged or that a transaction committed. Repeat resume: `already-accepted` only if the token's receipt ID and full terminal proof match; else `no-transaction` (2). Repeat rollback: report only `nothing-pending` (0, no writes) if that slot is absent; refuse `already-committed` (2) if present. Absence of control files is not proof of a historical rollback. |
| Intact `prepared`, recognized original/staged/installed identities only | Inspect planned vs installed roles. Explicit resume reconfirms publication, requires identical reviewed inputs/H and the exact installed prefix plus remaining preimages; install only the suffix. Never infer which transaction touched a foreign identical file by hash alone. If a once-acknowledged install disappeared, conflict, not resurrection. |
| `prepared`, all finals installed and synced, not yet committed | Under the same journal/nonce/token and held authority, run the private post-state validator. On success durably commit then clean up; never reinstall outputs, call public receipt validation to evade pending, or report an already-accepted public receipt. Changed proof inputs require refusal or explicit rollback, not commit. |
| Precommit synchronous failure, or explicit rollback | Journal a `rolling-back` phase **before** reversing. Restore exact old bytes/modes or prior absence in reverse install order, only over owned new inodes/bytes (or recognize verified old role); acknowledge each rollback staging identity before install. No new proof needed to undo known owned writes; never overwrite a later edit. Verify/sync whole old set; durable `rolled-back`, cleanup only. If rollback cannot finish, leave pending and name cause. |
| Crash during a rename/journal update/rollback | Atomic journal update has old or new complete generation; record per-role write-ahead intent and installed acknowledgements. Before acknowledgement, a final whose inode/hash/mode equal the durably recorded staged inode and whose prior role/parent match the write-ahead intent is an installed but unacknowledged role: sync/revalidate and durably acknowledge, never rewrite it. If the old final is still recognized and the staged inode remains in its slot, perform that one planned install. A foreign same-byte file is neither case. Only a whole recognized prefix (reverse prefix in rollback using saved restore identities) proceeds. `rolling-back` cannot roll forward. No valid phase/ownership ⇒ conflict. |
| `committed` / `rolled-back` with cleanup remaining | Revalidate terminal bytes/identities/phase; finish owned cleanup only, even if stage already removed. Never replay a missing committed receipt or regenerate status/E/C; do not undo acknowledged commit. No stale preview H equality for postcommit cleanup; unexpected terminal edits ⇒ preserve, inspect. A kill after the final journal unlink but before its parent sync is indistinguishable from acknowledged cleanup to the next process: it reports `clean` (first row), never success on the dead writer's behalf; a journal that reappears because the unlink did not persist returns to this row. Never announce durability not acknowledged. |
| Malformed/multiple journals, ambiguous bootstrap, foreign file/dir, mixed unrecognized role or stale inputs on resume | Stop, preserve all evidence; print slug, phase, roles, expected/observed identities and operator recovery direction. Never pick “latest”, chmod an unknown file or erase a foreign edit. |

### A7.5 Terminal selection, reporting and refusal order

**Idempotence precedes starting a new plan.** Probe pending state, apply
A7.2 step 3's committed/live slot agreement, then fully validate an
existing slot at its **recorded** B. Historical `adopt` returns
`already-accepted` with same ID and zero writes for the same valid binding.
While pending, `--publish` still refuses; explicit resume checks the whole
original token. After cleanup a repeat `--publish` compares the token's
**receipt ID** to the fully revalidated terminal receipt; it need not and
cannot attest the old preview hash once the journal is gone. A different ID
refuses; no terminal match ever authorizes a *new* write. Manual re-entry
additionally requires the expected `implementing` status with command
`implement` and its B/ID checkpoint note, and a matching current
source-validated `implement` P6 E/C over
the current recipe/patch and safely observed stale-marker presence, plus a
consistent derived index. A changed marker invalidating those P6 bytes is
`checkpoint-inconsistent`, not authority to rewrite them. Marker body/mode
or inode changes after cleanup alone do not invalidate a presence-only P6
fact. Otherwise report
`checkpoint-advanced` (legitimate later lifecycle/producer) or
`checkpoint-inconsistent` (missing/corrupt outputs); no state rewind, P6
rewrite, or false no-op success. This is a terminal check for *the command*,
not a requirement that every future V10 reader see the old P6/state.
Detect these paths **before write-producing lock setup**; a stable read
hold/recheck must suffice. No repo/Git-storage writes on assessment or
terminal no-op (including locks, mtime refresh, index, refs, objects);
private proof scratch outside those roots only, clean it and surface errors.

**Who may select.** Validate owner on *consumption*, even without a receipt:
`LoadRecipeBytes` currently unmarshals without comparing its slug;
`DryRunRecipe`/`ExecuteRecipe` feed `recipe.Feature` into prechecks. Require
requested owner at loader and trusted execution boundary (pass actual slug,
not a value copied out of the recipe), before `warnRecipeStale`, later-touch,
severity or any write. Apply the same rule to verify's `checkRecipeParses`,
closure member load/replay and nested invocations, including a materialized
member when its recipe is consumed for evidence. Parsed foreign/missing/
ambiguous owner ⇒ hard integrity error, **never** downgrade; do not persist
an owner-refused run. Don't silently tighten every unrelated old op decoder
to A7 acceptance syntax. Valid same-owner no-gate recipes still take the
legacy path; no receipt/sidecar required. Truly absent recipe and landed
empty-operation handling remain distinct from a foreign recipe.

For recipe-consuming `apply`, owner refusal is a distinct typed integrity
error propagated by **default auto before `runApplyPrepare`** (and before
packet/status/index/product writes). Merely returning a loader/preflight
error is insufficient: released `runApplyAuto` discards `preflightErr`
when no coverage refusal text exists. Check the requested CLI slug and
status directory/owner independently, not `status.Slug` or `recipe.Feature`
as the source of truth. Explicit execute, dry-run and direct workflow
callers enforce the same rule; revalidate the captured owner at consumption.
Preserve other released absent-coverage behavior rather than propagating
every unrelated preflight error indiscriminately. Canonical-patch reapply
that does not consume a recipe is a distinct path and acquires no new
recipe-owner prerequisite. Mode-only packet preparation is not recipe
execution; auto cannot hide its intended consumption behind that phase.

| Selector in the captured verify run | Decision |
|---|---|
| Pending/unsafe/inconsistent inventory | No consumption of partial outputs; recovery or inventory diagnostic. Terminal landing evidence, artifacts-absent, lifecycle/V2/parent skips remain their own outcomes. A skip is not a V10 pass. |
| Landed target/member, normal landed path | Use D15 anchor-H closure tree before target replay / that landed member's own replay-anchor parent, never receipt B. A receipt is not historical landing evidence, an A3/A6 closure input, or an E/C reference. No new V10 evaluation of an unlanded parent merely because it was replayed during arbitration. |
| Landed target, static block failure upstream (recipe present, V2 passed) | Retain the released static short-circuit. `runDynamicPhase` calls `evaluateV10(in, nil, "", nil)` before any closure tree exists, so V10 resolves only the old sidecar through `resolveProvenance` (R24 when absent), the report-level `failed_at` follows that phase value, and `withMode` labels the row `historical-anchor`. A7 neither selects nor refuses a typed receipt here, emits no `recipe_anchor` and keeps the released R24 text verbatim, without adoption advice: once the static failure is fixed the normal landed row uses the closure tree, not B. This released inconsistency with the normal landed row is deliberately unchanged by #19; changing it needs separate review. An unlanded static short-circuit uses the forward rows below, like the normal forward path. |
| No gated write, no new evidence needed | No anchor lookup for that op; don't convert historical absence of sidecar into failure. Invalid/pending receipt evidence is reportable as such, never usable to attest a pass. |
| Forward gated subject, neither live recipe slot present | D15's released `resolveProvenance`: full reachable base, raw hash if present; missing hash is explicitly weak (`provenance_hash_bound:false`). Do not reinterpret/retro-validate `generated_at`, require equal apply/generation bases, or regenerate eight historical backfills. Existing ordinary V10 byte comparisons, including equal-postimage, unchanged. |
| Forward gated subject, one live recipe slot | Before selecting, compare both slots to captured H (A7.2 step 3); disagreement, malformed or unavailable committed evidence produces a blocking typed refusal with its reason, never a fallback to the sidecar. A live-only first receipt is eligible if neither slot exists at H. Select typed B only after the remaining A7.3 **full recheck**. Matching prior sidecar may coexist but is never a second vote. Distinguish `manual-acceptance-anchor` vs `legacy-adoption-anchor`; disclose member, B, full receipt ID and `provenance_hash_bound:true`. Ordinary later-touch remains a separate warning; legitimate same-owner supersession affects ordinary drift as before. |
| Malformed/wrong-subject/stale/unreachable/unsupported receipt in a recipe slot; competing slots; contradiction with sidecar | Block typed selection, no fallback to a convenient passing anchor/working tree, and no supersession downgrade of a binding failure. Patch kinds in a recipe slot are wrong kinds, patch kinds in their own slots are not candidates. No changes to v1 generations, `satisfied_by`, dependency snapshots, #20/#29 readers/writers, `doctor` D2 drift/exit, or #18. |

Implementation anchors in `internal/workflow/verify_anchored.go`:
`runDynamicPhase`, `runAnchoredClosure`, `arbitrateClosure`,
`loadParentRecipeFromInventory`, `evaluateV10`, `needsProvenance`,
`evaluateMemberV10`, `preimageAtTreeWithReader`, `withMode`. In particular,
`evaluateV10` already looks up supersession for **in.slug**, not the foreign
recipe owner; `withMode` can overwrite an evaluated row's mode. Test the
*serialized final row*, static and normal paths. Do not move proof ahead of
an existing evidence terminal just to produce a nicer result.

**Report/old binaries.** Preserve default per-feature 1.4 / aggregate 1.0,
A6 option 1.5 / aggregate 1.1 and A6's explicit `--no-write` rule on runs
not reporting receipt selection. For a report actually selecting or refusing
a typed forward anchor use per-feature **1.6**, a superset: add a
`recipe_anchor` object `{member,kind,receipt_id,base_commit,result,reason}`
(omit unvalidated kind/ID/B; `result=selected|refused`; reason code only on
refusal), retain existing fields incl. `closure_options` iff given.
Aggregate **1.2** iff a nested row needs 1.6; other embedded rows keep their
own versions. Same provenance in human and quiet output; no change to A6
limits, nested proof/publish/withdrawal gates or unrelated exits. Drop
withdrawn claims on unstable snapshot/HEAD. `status`/`doctor` may show
binding-only/unknown/pending alongside existing diagnostics, not a new
green label or `--fix`. Keep `VerifyRecord`, both schema mirrors and stored
freshness unchanged: recommend `verify --no-write` for receipt-bearing
subjects. In a write-capable run preflight the complete participating target/
closure set, or `--all` inventory, **before any row persists**: if a recipe
slot is present there, refuse exit 2 with “typed recipe evidence requires
`verify --no-write`”. No implicit no-write, no old-reader-visible green bit
from an unrepresentable source. No claim that this clears a previous record.

This is intentionally a **live-slot presence rule, not a typed-selection rule**.
The participation preflight inventories every target and closure member,
including landed/ungated members and those whose V10 may later be skipped;
`--all` inventories every selected feature and its closure before the first
persist. No body/proof decode is needed to detect a slot; unsafe inspection
or pending work refuses first under its own diagnostic, never “absent”.
This conservative policy sacrifices persistence even where D15 would not
need the receipt. Q3 approved that cost (OL-D59).

| Run, assuming safe inventory and no pending work | Required output and persistence |
|---|---|
| Write-capable single run, any recipe slot on target or participating member, including an ungated or landed one | Exit 2, the no-write diagnostic on stderr, **no verify report on stdout** (also under `--json`), no schema emitted and zero stored rows. Do not silently retry no-write. A receipt-free target can be affected by a landed member's slot. |
| Write-capable `--all`, one selected ungated or landed feature has a slot | Same early exit 2/no report/zero stored rows for the **entire** aggregate, not success for earlier rows. One new ungated checkpoint can therefore stop aggregate persistence. |
| Explicit `--no-write`, typed forward selection or refusal | Emit 1.6 per-feature / 1.2 aggregate as above, zero stored rows; normal verify exit 0 or 2 according to checks. A typed binding refusal is blocking. |
| Explicit `--no-write`, only landed/ungated/skipped receipts, no typed forward selection/refusal | Keep default 1.4/1.0, or A6 option 1.5/1.1, usual outcomes/exits and zero stored rows; no `recipe_anchor` claim for an unused receipt. Includes the landed static short-circuit row above. |
| No slots in the participation set | Preserve released D15/R24, report versions, exits and write policy, including ungated compatibility and weak old sidecars. |
| Any A6 flag without `--no-write`, slots or none | Preserve A6's existing invocation refusal (exit 2, no report, zero writes) before these receipt rules. With `--no-write`, use the applicable rows above. |

R24 on a missing forward anchor is **not** a measured mismatching preimage.
Keep `failed_at: recipe-provenance-unavailable`, name member/op/path,
condition, and “verify will not read the live working tree”. For an
otherwise eligible recorded candidate name `tpatch recipe adopt <slug>`
then `--publish <reviewed-plan-id>` and `verify <slug> --no-write`. Without
a full assessment say “assess”, not “will pass”. Missing/unreachable base:
restore the recorded local history or genuinely re-author; malformed or
contradictory binding: inspect/preserve, do not overwrite; literal mismatch:
report B, op, expected/observed digest or absence, reconcile/re-author after
review, no base search. New uncheckpointed bytes: `implement <slug> --manual`
on a supported writer. Leave released R24 verbatim where only genuine new
generation is applicable. Never prescribe copying a timestamp, hand-writing
a sidecar, deleting a gate, or a provider rerun *as adoption*.

**Closed refusal ladder for A7 assessment/publication.** First matching row
wins (within a row test listed conditions in order; fixed role order recipe,
status, provenance, manual slot, legacy slot, manifest, patch, E, C, index,
manual stale-marker role, remaining roles in byte order; lowest op index
first). Read only what the
next decision needs. Broken input is not absence. `ExitCodeError`-typed
policy refusals exit **2**, success **0**, Cobra usage/flag errors and
unexpected host/system/I/O errors **1** (retain actual cause, no body dump).
Recognized missing Git evidence is policy, not successful absence.
Publication and inspect report the phase even on I/O error. Existing
non-A7 commands retain their own exit conventions except explicit owner,
pending and write-preflight refusals; do not infer dry-run safety from exit.

| Priority | Stable reason codes (test in order) | Action |
|---|---|---|
| 1 | `usage`, `slug-invalid` (usage 1; unsafe slug 2) | Exactly one canonical slug/mode, token matching `^rp_[0-9a-f]{64}\.ir_[0-9a-f]{64}$` when required. Reject before store/Git. |
| 2 | `workspace-unsafe`, `busy`, `recovery-conflict`, `recovery-required`, `feature-absent` | Verify root binding; if a workspace hold is required and busy, stop before interpreting namespace. Inspect named transaction. Missing feature is not a missing recipe. Actual unreadable path: I/O 1, never proceed. |
| 3a | `recipe-absent`, `limit-exceeded`, `recipe-invalid` | A missing recipe has no bytes to decode. Check size while reading; reject empty, invalid syntax or invalid shape. Overflow of any later bounded read refuses at that read. |
| 3b | `owner-mismatch` | Only a decoded recipe has an owner to compare. Require equality with the requested slug before binding lookup. |
| 4 | `operation-invalid`, `path-unsafe`, `gate-malformed`, `prerequisite-invalid` | Validate forms, aliases and declarations; report op/field. No severity lookup. |
| 5 | `binding-malformed`, `binding-conflict`, `base-source-conflict`, `checkpoint-ineligible`, `anchor-not-needed` | Distinguish bad old evidence, competing slots/subject, a committed slot whose live file is missing or differs, committed/live route disagreement, consistently ineligible new checkpoint and ungated historical input. Last is read-only `not-needed` (0) on assess, refusal (2) to publish. Existing same-kind slot takes terminal branch, never reissues. A committed slot that cannot be read refuses at that read with its row-6/7 code, like a bounded-read overflow, never absence. |
| 6 | `base-missing`, `base-ambiguous`, `base-invalid`, `base-source-conflict`, `history-unavailable`, `base-not-commit`, `base-unreachable` | Abbreviation/competing assertions are ambiguous, bad spelling invalid, missing local objects/incomplete ancestry unavailable. Compare source/old base before gate proof. |
| 7 | `gate-disagrees`, `proof-unsupported`, `proof-failed` | Literal comparison then ordered execution. Distinguish missing/wrong bytes from unanswerable lookup. Unsupported object/path encountered during lookup ⇒ unsupported, not mismatch. |
| 8 | `checkpoint-advanced`, `checkpoint-inconsistent`, `publication-unsupported`, `stale-plan` | Terminal valid/no-op or refusal first. Supported reader may assess regardless of writer support. On publish require qualified FS/holds then same approved inventory, H and ID; contention ⇒ busy. |
| 9 | `install-conflict`, `publication-io`, `recovery-conflict`, `durability-uncertain` | Never return clean success. Recognized ownership conflict 2; write/sync/rollback/cleanup I/O or uncertain durability 1 with all causes. Old set restored or transaction explicitly pending/uncertain per A7.4. |

Recovery has its own total order: grammar/slug → safe root and authority
(inspect is read-only) → sole lane and strict ownership/phase/ID → allowed
transition in A7.4 → input/role recheck → install/restore → sync/cleanup.
Other commands must not interpret a malformed journal as permission to run.

### A7.6 Slices and acceptance evidence required before shipping

1. Accept this amendment and the implement-only PRD compatibility delta
   **first**. Build immutable reader/plan, pure strict codec, proof and
   read-only assessment before enabling any writer. Qualify assessment,
   no-write verification and refusal on Windows as well as macOS/Linux.
2. Implement the shared selector, owner guards, dispatch barriers,
   recovery inspection and versioned reporting. Then qualify receipt-only
   publication and manual five-role publication/recovery separately. Keep
   writers unavailable until their corresponding recovery, readers and
   runbook ship together. No guidance naming an unavailable writer as a fix.
3. ADR-024 A10 Q6 qualifies **no** platform by itself. Target local
   Linux ext4 and local Darwin APFS first; require native no-replace,
   descriptor identity, same-filesystem staging, file/directory sync,
   crash injection and compatible holds. Do not infer this from an allowlist,
   `os.Rename`, or a Windows `candidatelock.LockFileEx` implementation.
   Windows/other unqualified FS: assess/read on supported rooted primitives;
   new publication/recovery mutation explicitly refuses, never falls back
   to an unjournaled state write. This would remove shipped Windows manual
   checkpoint functionality if released there as-is. **Recommend staging
   assessment first and deferring the default manual cutover release** until
   native Windows qualification or an explicit announced operator decision
   accepting that temporary regression. Windows qualification requires
   handle-bound reparse/alias checks, no-replace and replace/flush semantics,
   compatible workspace/feature/global authority, permission-mode mapping
   and native crash/rollback tests, not cross-compilation. Do not deprecate
   other Windows workflow paths.
   Specifically, an assessment-only release leaves the old manual checkpoint
   available on **all** platforms for receipt-free, nonpending work and
   advertises no manual acceptance or historical publication. Existing recipe
   slots/pending lanes still cannot be modified through that old path.
   The later default-cutover build has no presence-only fallback anywhere:
   qualified volumes run the strict writer, unqualified ones return
   `publication-unsupported` (2) before state/P6 writes. This includes
   unqualified Linux/Darwin volumes, not just Windows. Default cutover waits
   for native Windows writer qualification unless the operator separately
   authorizes and announces a temporary Windows regression; any supported
   filesystem exclusions must also be explicitly documented at that decision.
   Before cutover replace D17.3 guidance as specified in A7.1 and pin its
   release comparators. Assessment-only delivery does not complete #19.
4. Pin the minimum reader/writer to the actual first release implementing
   these slices, not v0.23.1. During publication/recovery exclude **all**
   older CLIs and external tools, including readers that might persist
   freshness or stage partial files. Never commit/copy a pending workspace
   without its ignored journal. Afterward old binaries ignore receipt-only
   anchors (may still fail V10, or pass on an old sidecar); they cannot be
   used to verify this claim or maintain receipt-aware state. No synthetic
   legacy sidecar or promise of mixed-version operational compatibility.

**Acceptance matrix** (future tests, not results from this drafting phase).
For all negative publication rows assert exact before/after bytes, modes and
presence incl. status/index/E/C, or explicitly unusable recoverable pending
evidence; also assert exit, reason, no provider and no product/Git writes.

| #19 requirement | Positive and mutation-sensitive negative controls |
|---|---|
| Contract prerequisite; implementation 1–2 | Pin review/acceptance before production. Run both manual flag spellings; `{}`, empty/invalid UTF-8, duplicate/escaped duplicate, case aliases, unknown/trailing keys, null, empty ops, invalid enum, path/gate or `created_by`, missing/directory/link recipe all refuse before transition. Preserve zero-byte define, whitespace analyze, linked explore and `prepare --check` behavior. |
| Implementation 2, 6; foreign supersession acceptance | Requested `target`, recipe `foreign`, `successor -> foreign:supersedes`, no target superseder; exercise **healthy and stale** successors, missing sidecar, also a hash-bound passing sidecar. Instrument owner check before severity/provenance. Both writers, **default apply-auto with no C**, explicit execute, dry-run, direct callers and verify member/target refuse, no warning-only drift/skip-to-success; assert packet/status/index/product bytes, presence and modes unchanged as well as actual preview text and exit. Include a mismatching status slug and canonical-patch-only reapply control. Control: correct owner with its own superseder retains intended ordinary drift policy. R19 observed the foreign downgrade in apply preview, **not** target V10. |
| Implementation 3, 5, 7–8; truthful B | Capture H/new vs status B/legacy; no timestamps in receipt. Reject missing base, short/ambiguous, uppercase/ref/tag/tree/blob, unavailable object, nonancestor, changed source, edited local base even with matching blobs, contradictory sidecar, live-match/base-mismatch. Negative/unknown ancestry distinct. Identical compatible committed assertion is not authenticated history. Include SHA-1/SHA-256, CRLF/raw blobs, missing ancestor vs incomplete tree, equal postimage with wrong nonempty gate or empty collision, mixed/omitted gates and unsupported ordered op/parent. |
| Implementation 4; failure atomicity | Fault/kill before/after every temp, journal, directory creation, file sync, no-replace/rename, phase ack, cleanup and restore; inject stale H/config/status/edge/recipe/mode/new feature/index row, E-only/C-only, unexpected same-byte foreign inode, replaced lock parent/root, malformed/orphan/multiple lanes. Contend prepare/candidate/second manual, block verify `--all`/apply/doctor and status writers during every partial prefix. Exact resume/rollback including original absence; a foreign edit survives. No committed result on durability uncertainty. |
| Implementation 3–5; terminal validity | From pre-apply run manual → valid receipt, `implementing`, truthful incomplete P6; verify in an independently post-apply fixture → **evaluated** typed V10 pass. Historical adoption changes exactly receipt plus local transaction infrastructure, no P6. Rerun after journal cleanup: no locks created or file rewrites, same ID. Linear HEAD advance, unrelated status/verify clock, new child leave lifetime proof valid; actual base-field/sidecar/recipe/edge change, truncation, dual slots, wrong ID/kind, missing P6 at manual terminal never return no-op success. |
| Implementation 5, 9; four downstream acceptance fixtures | Use **offline disposable fixture copies**, from separately authorized retained evidence; no command against downstream. At `tesseracode/copilot-api@e2d7ce457f11ba077f508c360adac03a4db0e8ad` use R19 §3.2 A `document-and-verify-the-native-copilot-responses-state` (2 nonempty/0 empty), B `expose-a-stable-non-secret-copilot-api-translation-contract` (6/2), C `extract-the-claude-code-interactive-setup-out-of-runserver` (1/1), E `refresh-the-cached-copilot-model-catalog-on-a-timer-instead` (2/2). Pin each original recipe hash against that commit's blob and **its own full I-column base** from R19; independent oracle 11 matches/5 absences, no sidecars. Each must reproduce R24 before publication, then preview/publish privately and reach an **evaluated, non-skipped typed V10 pass at its own B**, with byte-identical recipe, unknown time and unchanged independent failures. A newly introduced V2/parent/lifecycle skip fails this row. Missing fixture custody or failed isolated proof is a reported gap, not four claimed successes; synthetic fixtures alone do not close this row. |
| Newer controls; remediation/reader compatibility | At separate N pin `4e4531910a913af52bda2a693a2ea17a437f8035`, first-add sidecars remain origin-unverified, matching ones coexist without edits; K's two actual mismatches refuse even when parent failure hides V10. Absent sidecar ≠ measured mismatch; discriminate R24 adoption vs bad binding/history. No receipt + weak hashless/generated sidecar: D15 unchanged. No-gate old recipe absent sidecar: no anchor requirement. Malformed landing, missing intent, V7/V8, coverage warning, apply live safety still independent. Landed/parent/skipped and A6 option/nested cases never silently consume a receipt. |
| Public format, old binaries and supported platforms | Cross-platform A3 canonical byte/ID vectors incl. escaping, unpaired surrogate, wrong LF/mode, null/unknown fact; wrong patch kind rejected. Released default/option and aggregate JSON/text/exit comparators apart from enumerated deltas, no schema/status mirror change, no partial persisted `--all` record. Native Linux/macOS qualification and Windows reader/refusal/qualification gates above. Simulate an older CLI ignoring receipt/journal: document exclusion, do not claim prevention. |

**Required rev-2 regression controls (OL-D52).**

| Finding | Required discriminating control |
|---|---|
| R1: route selection | Same subject through manual, its alias, manual assessment and historical adoption: committed `applied` at B, no manifest/sidecar, live `defined` with base removed, gate fails at B but matches H. All refuse the conflicting route; none may mint H provenance. Also delete a committed manifest/provenance locally, conceal a pending-unapply state, remove committed status locally, and test an actually new namespace absent at H versus partial tracked namespace. Positive pre-apply `requested` → `defined` progression remains eligible with no recording evidence. |
| R2: lost repair path | Pin D17.3's old and proposed messages for applied/non-applied recorded work with missing, undecodable and newly re-authored recipe. Missing/bad bytes never imply an adoptable recipe. Valid re-authored bytes may get historical assessment at B, but publication must not change state/index/E/C or claim coverage repair. Fresh work still reaches its checkpoint. Test unsupported writer guidance and the stated “no supported in-place acceptance” disposition. |
| R3: transaction-private validation | Kill after all finals sync but before commit, and after each install rename before acknowledgement. Resume must recognize saved staged identity and reach the private complete-set check; a same-byte foreign inode refuses. Kill after durable commit and during each cleanup step: cleanup only, no reinstall or rollback. Public verify/no-op stays blocked in every pending prefix; the private entrypoint rejects a wrong/missing nonce, token, journal or hold. |
| R4: stale marker | Present (including empty) and absent marker yield their respective exact P6 E/C bytes. Inject marker add/remove/replace/change **after the manual command's own capture** (before first install, between installs and during precommit resume): refuse as a stale plan or roll back only owned outputs. A separate `recipe assess --manual` preview does not bind a later plain `implement --manual`, which recaptures; drift between the two is not a stale-plan case. Unsafe/unreadable marker refuses with no fallback. Terminal no-op rechecks the current P6 presence fact. Later marker changes do not invalidate typed V10 lifetime proof. Historical adoption never reads the marker. |
| R6: slot protection | Ordinary edit via direct path, artifacts fallback and aliases cannot launch an editor or mutate either receipt; direct artifact writer refuses too. Include an independent same-name decoy and whole-feature removal with and without pending work. External corruption is detected, never “repaired” by overwriting. |
| R7: persistence | Exercise every A7.5 report/persistence row, including one ungated slot stopping all of `verify --all`, a landed receipt-bearing member of a receipt-free target, skip/early-terminal members, and A6 with/without `--no-write`. Assert exact schema or **no report**, exit, diagnostic and zero persisted rows, not just lack of receipt selection. No-slot golden D15/R24 behavior remains unchanged. |
| R8: ordered proof | With `nested/` absent in B, op 1 empty-gated writes `nested/new.txt` with `one`, op 2 replaces `one` with `two`: literal gates and ordered execution pass, creating the parent in the overlay. Delete op 1 and replacement fails; add a later write whose nonempty gate matches only `two` and literal initial-B proof fails. No dry-run warning may stand for execution success. All four pinned adoption fixtures must satisfy the non-skipped V10 row above. |

**Required rev-3 regression controls (OL-D54).**

| Finding | Required discriminating control |
|---|---|
| R9: committed slot agreement | Commit a historical receipt at H, delete only its working-tree file, change the recipe's proposed content while keeping its literal preimage, then assess and publish: `binding-conflict` (2), no install. Repeat for both slot kinds through the manual spellings, manual assessment and historical adoption. Also substitute different valid receipt bytes, add an executable bit, commit a `100755` slot and make the committed slot unreadable or unsupported (refusal, never absence). Positive: a published, not yet committed receipt takes the terminal branch on its live bytes. A deletion committed at H is consistent committed evidence, recorded as Q1's limit. Verify with a locally deleted committed receipt returns to released no-slot behavior and never selects a typed anchor. |
| R10: cleanup-sync boundary | Kill after the final journal unlink and **before** its parent directory sync; the writer must not have reported success. The next process under a fresh hold sees an empty lane: `clean`, admission with full A7.3 revalidation and no success claimed for the dead writer. Crash-consistency variant where the unlink did not persist (restore the pre-unlink directory image): the surviving `committed` journal blocks public readers and permits cleanup only, no rollback or reinstall. Inject a sync failure after a successful unlink: the writer exits 1 `durability-uncertain`. Same for a `rolled-back` journal. |
| R11: landed static short-circuit | Exactly landed target with a valid gated recipe and missing `spec.md` (V1 fails, V2 passes): no sidecar and no receipt, a weak hashless sidecar, a hash-bound sidecar, and a valid receipt of each kind. Under `--no-write` assert the full serialized V10 row (`passed`, `skipped`, `severity`, `mode`, remediation), report `failed_at` and schema version equal to v0.23.1 golden comparators, with no `recipe_anchor` and no adoption advice. A write-capable run with a slot still refuses by A7.5's presence rule. An unlanded static short-circuit with a valid slot follows the forward rows. |

**Required rev-4 regression controls (OL-D56).**

| Finding | Required discriminating control |
|---|---|
| R12: verify agreement | At captured H record R1; leave a different, otherwise fully valid R2 and its matching recipe live for the same owner and B. On an evaluated forward gated target, `verify --no-write` must emit a blocking `recipe_anchor.result=refused`, reason `binding-conflict`, exit 2, no selected ID/B or sidecar fallback, zero persisted rows. Exercise each kind, and H's other slot missing live with a live-only candidate in the opposite slot. Controls: R1 unchanged, or valid first publication with neither slot at H, can select; removing the sole live slot without adding another follows no-slot D15 and emits no typed claim. A missing Git object on the typed path is not a missing entry. Preserve R7/R11 early exits, no-use paths and schema versions. |
| R13: unchanged output identity | Plan a fresh checkpoint from `implementing` with an already-correct active `FEATURES.md` row. Assert all five postimages validate, the index is journaled `unchanged`, and its original parent, inode, bytes and mode survive commit, precommit resume and explicit rollback without staging or renaming that role. Repeat with a missing index (create) and a stale index (replace). In separate runs atomically replace an unchanged index with a foreign same-byte, same-mode file before commit, on resume, before rollback and before terminal cleanup: refuse with the applicable conflict, preserve the foreign file and pending journal, no false commit/rollback or cleanup success. |

**Operator guidance is a tested deliverable.** Before cutover update
`SPEC.md`, CLI help, `CHANGELOG.md` (including the release parity pin),
`docs/agent-as-provider.md`, `docs/path-b-operator-guide.md`,
`docs/feature-layout.md`, verify/remediation and FAQ guidance, embedded
template and **all six** installed skill/prompt/workflow surfaces identified
by `assets.TestRecipeAuthorityPublicParity`. Teach “new manual” vs “recorded
candidate” with the exact two-command historical route, gate omission vs
empty, no backdated sidecar, five-role recovery, minimum binary and platform
limits. Run examples with installed assets in private fixture workspaces;
test docs, help, JSON/text/exits and specific wrong instructions. Extend
`TestSkillParityGuard`, recipe-schema examples, RGA public parity, S4
producer-inventory/common-finalizer and S6/A6 pinned doc-delta guards
with reviewed before/after projections, **not** by regenerating historical
oracles. Preserve `TestVerifyAnchoredCiteLedger`, A6 option/default golden
pairs, S0 legacy/R24 controls and AVP unaffected manual rows; pin deliberate
changes such as the strict implement fixture and new eligible R24 branch.
Also update ADR-036 D17.3 and its exact message/parity fixtures at cutover:
this amendment proposes that compatibility change, but does not silently
edit the previously accepted guidance while still PROPOSED.
Parent owns dispatch of focused tests, independent review and integration;
no host or downstream validation is implied by this proposal.

### A7.7 Decisions requested

1. **Approve the two v1 recipe payloads, one immutable binding per slug,
   and the narrow proof?** Recommend yes: checkpoint at captured H or
   adoption only at the independently read committed/live status assertion,
   with committed/live route classification before B selection, literal
   gates plus ordered operation proof. Reject facts-only receipts,
   alternate bases, invented `generated_at` and automatic replacement. Cost:
   uncommitted-only evidence and future competing/stale bindings need human
   review or a later version, not an override. Committed/live agreement
   cannot authenticate a consistently forged history. Assessment/publication
   checks both slots at H even when neither exists live. Verify checks both
   before selecting typed evidence, not when no live slot exists. A deletion
   committed at H, or of a never-committed receipt, is not detected and no
   older commits are searched. A live-only first receipt has no committed
   copy to authenticate it; it must still pass full proof.
2. **Approve the manual publication, repair and platform cutover boundary?**
   Recommend the five-role journal with explicit recovery, full workspace
   exclusion and stated bounds; ship read-only assessment first, qualify
   each native writer and defer general manual cutover rather than silently
   dropping Windows or retaining an unsafe alternate writer. This proposal
   **removes D17.3's applied/recorded `implement --manual` repair route at
   cutover**; historical acceptance preserves incomplete E/C and is not a
   replacement P6 repair. If that capability must be preserved, revise the
   design before acceptance to add a separately proven re-authoring route.
   Assessment-only builds retain the legacy checkpoint for receipt-free,
   nonpending work on all platforms; cutover builds refuse new publication
   on every unqualified filesystem, including Linux/Darwin ones. Windows
   cutover waits for qualification unless separately authorized otherwise.
   Older binaries cannot enforce the workspace barrier; operator exclusion
   is required. An empty lane admits readers under their own hold without
   attesting the previous writer's cleanup sync; only that writer's own
   success report acknowledges durability. An already-correct output stays
   on its original inode, bound and rechecked even during recovery; a
   same-byte replacement can block recovery. Qualification and native
   failure tests remain unproved.
3. **Approve conservative slot-presence-based read-only verify and its
   report delta?** Recommend the explicit A7.5 matrix: **any slot** in the
   participation set forbids a write-capable run, even on an ungated/landed
   subject or a landed member of a receipt-free target. One such subject
   stops all `--all` persistence (exit 2, no report, zero stored rows);
   rerun explicitly `--no-write`. This is broader than “typed selection
   cannot persist”. The alternative is a new all-or-none staged persistence
   design based on actual typed dependence, not accepted by this draft.
   With no live slots, released behavior and persistence remain available,
   even after local deletion of the only committed receipt; this produces
   no typed claim. With a forward candidate, refusal on committed/live
   disagreement is reported as 1.6/1.2 in no-write runs, like typed
   selection. A landed target whose static checks fail
   keeps its released V10 row and never consumes a receipt. None of these
   answers authorizes #20/#29 migration, downstream writes or a release.

**Operator answers (2026-12-12, OL-D59).** Q1, Q2 and Q3 approved as
recommended. Q2's approval includes removing D17.3's recorded/applied
`implement --manual` repair route at cutover, read-only assessment first,
and deferring the default manual cutover until native Windows writer
qualification; no temporary Windows regression is authorized. These
answers authorize #19 implementation in A7.6's slice order only. They do
not authorize #20/#29 migration, downstream writes, a release or tag.

## Proposed Amendment 8 — reviewed current effects and prospective bindings (OL-D189)

**Proposed, not active.** These are separate, opt-in assessments of a
fixed candidate, not new V8 passes. Historical replay answers whether
the recorded result was produced. A1 can explain a single direct child.
Neither a matching path, reverse application, a `supersedes` declaration
nor an ADR-053 receipt establishes a consumer's current behavior.

### E1. Independent structural record

Derive the record from a full direct commit pin and its tree, not from
the submitted explanation. Use one committed reader, one shared 64 MiB
budget and existing per-input limits throughout. Disable replacements;
refuse shallow, incomplete or ambiguous history. Bound the walk to 256
commits after the earliest relevant landing and 16 participating features
including the old parent. Refuse overflow, never truncate. Require exact
unique native landings, matching generation, base, patch and recipe
identities and successful historical replay for every participant.
Preserve blocked attempts, pending lanes and lifecycle failures as
independent blockers. Unknown is not agreement.

Walk every parent transition to the pin, refusing merges. For every
original operation record the exact path, mode and blob or absence on
both sides. Compare actual tree changes, not just endpoint differences.
Every subsequent touch must belong to an independently identified later
landing, reproduce its entire recorded change and match the preceding
state. Require an already bound hard descendant or an explicit successor
relation independently evidenced at that landing. Neither a later edit
of status nor the proposed binding is historical authorization. Reject
unexplained touches even if restored, path escapes, ambiguous ownership
and unsupported transformations. Recheck all affected paths at the pin.
If there is no later touch, require the unchanged result, not an
attestation. Structural agreement alone is never behavioral agreement.

Retain all preceding participating writers of each path from the
original operation onward, including deletions. Cover every displaced
generation, including the last writer. C depending only on A cannot
displace B after B changed A's result. Require a direct supersedes
edge or a hard-only chain to each owner. At each hop require the
owner's landing-time declaration and matching generation row naming
the exact earlier target generation and artifact hashes. Recurse at
that target's own landing. Count later writers and intermediate
witnesses toward the limits, one slot per distinct (slug, generation).
Extend the walk back to the earliest witness. Refuse unbound hops.

### E2. Review evidence and trust boundary

Keep evidence external to the candidate to avoid a self-referential pin.
Bind a versioned, deterministic review payload to E1, the specific
observable obligation, affected consumers, test definitions, environment,
input identities and result artifact digests. Recompute each digest from
bounded supplied bytes. Do not execute commands from evidence. Reject
missing, repeated, extra, stale or conflicting rows and noncanonical
encodings. Distinguish observed results from the reviewer's judgement.

- **Preserved:** the same obligation passes on the original landing and
  candidate. Exercise both the required outcome and a named forbidden
  side effect. A separate broken variant of the candidate must fail the
  same check for the expected assertion, not a setup error.
- **Superseded:** identify the retired obligation and replacement, show
  the original behavior at its landing, and require explicit retirement
  review and the same candidate checks and broken control for every
  affected consumer. Derive registered consumers from both dependency
  graphs, including transitive users; review unregistered users explicitly.
  Never retire an obligation still required by a consumer.

For both claims, start at the original and all replacement producers.
Include those roots and the union of their reverse hard and soft
closures computed separately before and after substitution (use the
unchanged graph alone for a standalone claim). Supersedes identifies
replacements, not consumption. Require explicit review of unregistered
consumers even if none exist. Derive expected candidate rows from this
set plus reviewed external consumers and the independently fixed
obligations, never from result rows. For each consumer and obligation,
including B1's child, require distinct controls for each required and
forbidden assertion. Bind each variant's exact delta from the pin and
resulting tree. Keep test, inputs and environment identical and require
the designated assertion failure, not just a nonzero exit.

The tool cannot infer test adequacy or reviewer independence from JSON.
An independent reviewer must reproduce the checks and approve the exact
payload digest out of band. A caller-supplied digest comparison checks
identity, not authentication. Without an independently trusted approval
mechanism report at most evidence consistency, never authorization.
Do not consume a repository-provided approval as a trust root.

### B1. Prospective claim, never historical repair

Bind the child, old parent and successor generation tuples, consumed
obligation, E1 and E2 identities and both graphs to the same pin.
Require exactly one recorded direct hard child-to-old row and a declared
successor of old. Replace only that edge in memory. Validate complete
committed inventory and native graph rules before and after, including
write-subject conflicts. Compare every original row to its historical
evidence and independently prove all retained prerequisite chains against
their effective generations. Require a separate positive, forbidden-effect
and broken-control demonstration through the child using the successor.
An effect review cannot double as approval of the substitution.

Even without overlap require the hard row at the child's landing and
the supersedes row at the successor's landing, each bound to the same
old generation. Key original rows by owner slug, generation, kind and
target slug; compare the full historical target tuple, recursively
proving old's parents as recorded, not against today's generations.
Independently check retained current chains even for shared ancestors.
Never use the proposed edge in historical evidence. Hash a distinct
versioned binding payload containing the commit and tree, both complete
canonical graphs, original and proposed tuples, E1 and E2 digests,
consumed obligation and separate child results and controls. Require
independent review of this binding digest. For all stages report known
contradictions separately from unknowns; either prevents consistency.

The original row, verification and failed attempts remain intact. A
failed attempt requires its own parent-first resolution linked to that
attempt. A changed pin invalidates both assessments. No writer, implicit
dependency traversal change, receipt publication, limit exception or
release authority follows from this proposal.

### B2. Rechecking one release decision (#39, OL-D212; proposed only)

Can this maintained successor supply **this child's one hard prerequisite
for this obligation at this commit**? B1 can support a human yes, not
establish continued maintenance or change what the child landed against.
Trailers and generation rows record history; `supersedes` declares intent.
ADR-053 corrects same-byte bindings, not observed behavior or consent to
retire an obligation. Committing approval into the candidate changes the
pin. D211 reproduced `assess-effects` consistency on synthetic evidence,
not approval. Its v1 exchange already suffices for manual review; what
is missing is a repeatable comparison to **which decision was reviewed**.

**External first.** Keep the evidence and decision outside Git if desired.
Propose only a read-only comparator: take an independently selected full
release commit, expected decision digest, decision bytes, two review
records and the exact final request. Reuse `exchangeWithBudget` once,
not a supplied report or successive CLI invocations. Require the ordinary
barriers and a B1 `check` (`Consumed` and `Child` present, `Variants:null`).
Recompute the candidate commit and tree, E1, E2 and B1 from local objects.
Compare the selected commit to both request and result, never default
to HEAD. Return match, contradiction or unavailable, **never approved**.

Proposed byte contract (fields in order, closed Go `json.Marshal` structs,
no LF, exact round trip; reject duplicate, missing, extra or unknown
versions). `D` is `{SHA256,Length}` over exact bytes, lowercase hex and
unsigned byte count. `Q` is canonical `tpatch/effect-request/v1` after
removing only the optional transport LF. Use full v1 report values, not
prefixes, pretty JSON or a stdout hash. Each row starts with `Schema`
equal to `tpatch/<name>/v1`:

| Name | Remaining fields in order |
|---|---|
| `effect-review` | Candidate, D(Q), Structural, Scope, Evidence, Reviewer, Verdict |
| `binding-review` | Candidate, D(Q), D(effect-review), ChildScope, Binding, Reviewer, Verdict |
| `binding-decision` | Candidate, D(Q), D(effect-review), D(binding-review), Decider, Verdict |

Here `D(x)` denotes a field named for its input (`Request`, `EffectReview`,
`BindingReview` respectively). Candidate is `{Commit,Tree}`. Principals
are nonempty strings of visible ASCII bytes (0x21–0x7e). `Decider` is
the separate release owner. Compare all three IDs pairwise by exact
bytes, without normalization or case folding. Equal IDs in **any** pair
contradict the contract, even with recomputed digests. Different IDs
do not establish independence. Require literal `"approve"` in
each supplied record to match. No generated verdicts. B1's `Binding`
already commits both graphs, generation tuples, consumed obligation,
E1/E2 and the distinct child proof (`effect_binding.go`); Q fixes even
the submitted artifact bytes. Review the final package in order. Any Q
change requires both reviews again. A separate release owner reviews
the assembled decision and conveys D(binding-decision) independently.

Require distinct accountable E2 and B1 reviewers independent of the
submitter and observer. Reproduce E2 coverage, retirement and controls,
then separately exercise the child through the maintained successor and
review the substitution. Authenticate each exact record and role via
an independently administered channel; compare principals, not aliases.
Neither matching strings, Git identity, local refs nor a digest supplied
with the package proves that. Consult the current external decision
history for conflicts, withdrawal and expiry at every use. An offline
copy cannot establish completeness or non-revocation. Without that check
stop at byte consistency; never pick the newest or first convenient copy.

Transfer Q, records, detached authentication material, reproducible test
inputs/environment and complete Git history including **all control
commits** (descendants not reachable from the pin). Recheck in a second
repository; humans run inspected tests separately, never the comparator.
No fetch, evidence execution or workspace writes. Bound each new record
to 64 KiB before decoding; keep the 8 MiB request and existing artifact,
4096-check, 16-witness and 256-transition limits. Charge records, receipt
reads, request and replay to one 64 MiB budget per operation, including
rechecks; no reset per phase or fallback after exhaustion.

**Comparison order and stops (OL-D213).** Collect `Contradicted` and
`Unknown` separately. Any contradiction wins over unavailable; retain
both lists. Otherwise any unknown means unavailable. Only a complete
comparison with neither finding returns match.

1. Inspect the independent pin and decision digest, then effect review,
   binding review, decision and Q in that order. Missing (zero bytes),
   unreadable or over-limit inputs are unknown; never parse truncated
   bytes. Present, bounded but malformed selections or records, including
   noncanonical encoding and unsupported schemas, contradict. Charge
   each record before decoding. On aggregate exhaustion add unknown and
   stop immediately, retaining earlier findings.
2. Check every available role, verdict, repeated candidate, selected
   pin and digest link, comparing both hash and length against available
   complete bytes. Mismatches contradict. Do not infer mismatches from
   missing data. Even if a record fails, replay a bounded available Q
   once, subject to ordinary barriers and remaining budget. Let the
   exchange charge Q once. Invalid v1 request encoding or wrong B1 stage
   or shape contradicts; other exchange errors without a report are
   unknown. No replay if Q is unavailable or a barrier prevents it.
3. Preserve both replay finding lists. Never compare partial report
   fields. If neither list has findings, require the v1 check report,
   full candidate, Structural, Scope, Evidence, ChildScope and Binding;
   missing or unusable output is unknown. Compare complete output to
   the independent pin and every available record; differences contradict.
   Thus a wrong selected digest plus missing control yields contradiction
   **and** the replay's unknown, not a match or a lost diagnostic.

**Alternative, not selected: create-only local Git receipt.** A shared
worktree lookup helps rediscovery, not trust or portability. Preview
read-only after comparison: show exact decision blob bytes, Git blob OID
and `refs/tpatch/bindings/v1/<pin>/<child>/<old>` from validated slugs.
One slot per original edge deliberately collides across rival successors
or obligations. Plan ID = D of the same canonical encoding with Schema
`tpatch/binding-publication/v1`, then Ref, BlobOID, Decision (decision
digest). Accept only that explicit ID after fresh comparison and plan
equality under repository-wide exclusion. Write and verify the blob,
then atomically create the direct ref expecting absence, never dereference,
replace or delete. Require qualified hook isolation and durability before
offering writes. Check read-only by exact slot, object type, OID and bytes
plus full external recheck. The blob retains neither Q nor control objects;
normal clone need not transfer the ref. No implicit import or repair.

| Acceptance tests | Required outcome |
|---|---|
| Identical complete package, both refusal lists empty, all named digests populated and equal, repeated in another clone | Same match; no mutation, authority or freshness claim |
| Recompute the package with equal E2/B1, E2/decider or B1/decider IDs | Contradiction in each case, even if the selected digest agrees |
| A required review is missing and all other checks pass | Unavailable |
| A supplied review is malformed | Contradiction |
| The selected decision digest differs and replay is unavailable | Contradiction; retain the replay finding in `Unknown` |
| Plan, reproduce, standalone check, swapped reviews, reused control, wrong child, changed bytes or new commit even with equal tree | Refuse; never reuse partial report fields |
| Either diagnostic list populated, pending lane, failed attempt, missing history/control, malformed input, I/O or cap exceeded | No match; retain known contradictions separately from unknowns; no publication |
| Self-asserted or unauthenticated match, missing current policy evidence, conflicting or revoked approval | No reliance even on exact bytes; unresolved conflicts block, not last-writer-wins |
| Ref option: absent on check, stale plan, symbolic ref, wrong object or competing different creator | Refuse; no overwrite. Only absent plus valid accept may create; identical existing plus full recheck is a no-op |
| Crash, lost acknowledgement or failed durability/readback | Report indeterminate; inspect exact slot afresh. Identical plus recheck establishes presence only; confirmed absence allows fresh preview/retry; otherwise stop. Never roll back or infer success from an orphan blob |

Reserve reviewer eligibility, maintenance criteria, trust roots, revocation
and conflict resolution, retention, storage and any release consumption
for explicit policy decisions. No change to verify, historical provenance,
dependency traversal, failed-attempt resolution or release gates.
