# Feature Dependencies

> **Available:** v0.6.0+. Default: **on**. Toggle via
> `features_dependencies: true|false` in `.tpatch/config.yaml`.
> Authoritative spec: [`docs/prds/PRD-feature-dependencies.md`](./prds/PRD-feature-dependencies.md)
> · Locked decisions: [`docs/adrs/ADR-011-feature-dependencies.md`](./adrs/ADR-011-feature-dependencies.md)

Tessera Patch tracks a directed acyclic graph (DAG) of features so that

- features can declare which earlier features they build on,
- the apply / reconcile pipelines respect that order,
- and the operator can see at a glance which work is blocked by which
  upstream parent.

The graph is small, hand-curated, and derived from the same `status.json`
files that drive every other tpatch operation. Nothing is auto-inferred.

When a parent changes, follow the [dependency review checklist](#best-practices-when-a-prerequisite-changes)
before accepting the next child, even if its patch has not changed.

## What a dependency is

A dependency is an edge **child → parent**. It records "this feature
depends on the parent feature already being applied (or being merged
upstream)." Each child enumerates its parents in
`status.json -> depends_on`:

```jsonc
{
  "slug": "extra-button",
  "depends_on": [
    { "slug": "button-component", "kind": "hard" },
    { "slug": "polish-css",       "kind": "soft" }
  ]
}
```

There are two kinds, picked per edge:

| kind   | meaning                                                              | apply gate? | label/order? |
|--------|----------------------------------------------------------------------|-------------|--------------|
| `hard` | Child cannot meaningfully exist until the parent is applied.         | yes         | yes          |
| `soft` | Ordering hint only — useful but not load-bearing.                    | no          | yes          |

The third optional field, `satisfied_by`, only applies once the parent
reaches state `upstream_merged`; it stores the commit SHA that absorbed
the parent so the edge keeps its provenance even if the parent feature
is later removed.

## Declaring dependencies

Edit by hand if you like (it's just JSON), or use the CLI:

```bash
# show
tpatch feature deps extra-button

# add (kind defaults to hard)
tpatch feature deps extra-button add button-component
tpatch feature deps extra-button add polish-css:soft

# upgrade or downgrade kind
tpatch feature deps extra-button add polish-css:hard

# remove
tpatch feature deps extra-button remove polish-css

# in-batch with other amend edits
tpatch amend extra-button "Tighten copy" \
    --depends-on button-component \
    --depends-on polish-css:soft \
    --remove-depends-on legacy-shim

# global health check
tpatch feature deps --validate-all
```

Every write goes through the same validator that loads use. **Edits are
atomic** — a rejected change never leaves the store half-modified.

## Validation rules

The dependency graph rules are:

1. **No self-dependency.** A feature cannot depend on itself.
2. **No dangling refs.** Every parent slug must exist in the store.
3. **No kind conflicts.** The same parent declared twice with different
   kinds is rejected.
4. **No cycles.** Considered against the *global* graph including the
   proposed change. The cycle path is included in the error.
5. **`satisfied_by` requires `upstream_merged`.** Setting `satisfied_by`
   on a parent in any other state is rejected; only an actually-merged
   parent should claim a commit SHA as provenance.
6. **Rejected parents refuse new edges.** A new hard, soft, or supersedes
   edge cannot target a `rejected` parent.

An `unapplied` parent is intentionally different: creating an edge onto it
is allowed because the canonical patch remains available. The edge still
does not satisfy a hard apply gate until the parent is reapplied.

`tpatch status` (with or without `--dag`) re-runs the same validator at
read time and surfaces every violation inline. Run it routinely.

## Apply-time semantics

When `features_dependencies: true`:

- `tpatch apply <child> --mode execute` checks each **hard** parent.
  Parents must be in `applied`, `active`, or `upstream_merged`.
- An `unapplied` hard parent is reported as unsatisfied and contributes
  `waiting-on-parent` status guidance.
- Soft parents are never gates; they only contribute to ordering.
- The check fires before any file mutations. A blocked apply leaves the
  working tree untouched.

The error lists the unsatisfied parents and their states:

```
Error: feature "extra-button" has 1 unsatisfied hard dependency(ies):
  - button-component (state=defined)
Run `tpatch apply <parent>` (or merge upstream) for each blocking parent
before retrying.
```

### `created_by` — recipe-level provenance

Recipe operations may carry a `created_by: "<parent-slug>"` hint:

```jsonc
{
  "type": "replace-in-file",
  "path": "src/extras/button.css",
  "search": "color: blue;",
  "replace": "color: green;",
  "created_by": "button-component"
}
```

For append/replacement operations this is **a live gate**, not just a
comment field, when dependency handling is enabled. At `apply --mode execute`:

- The op's `created_by` parent must appear in the owning feature's
  `status.json` `depends_on`.
  Missing → operation rejected (configuration error in the recipe).
- A missing target with a **hard** `created_by` parent refuses with the
  parent-created-path diagnostic. The command's hard-parent state gate
  remains a separate prerequisite.
- In `apply --mode execute` the rejection is fatal.
- In `apply --dry-run` a missing-hard-parent miss is **downgraded to a
  warning** so you can inspect the planned changes (PRD §4.3).
  Recipe-shape failures (parent absent from `depends_on`, unknown kind)
  remain hard errors in both modes.

### Dependencies do not manufacture recipe coverage

The GH #15 implementation (shipped in v0.17.0) keeps dependency
gates independent from recipe coverage. A `created_by` declaration does not
reconstruct an unobserved preimage or authorize using the parent's postimage
as the child's base. An excluded parent-created target carries
`parent-created-target-unsupported`; do not erase the declaration just to
obtain a complete-looking report.

Complete v1 coverage admits only preimage-bearing `write-file` operations
(including explicit-empty creation gates) **and all ten predicates**.
Append, replacement and ungated writes remain outside that domain; a valid
DAG does not widen it. D16 record-generated origin requires complete
freshly derived canonical-byte equality, not parent identity, path-set
equality or historical labels. Manual/provider recipes remain preserved
unless complete regeneration is explicitly authorized.

All [seven producers](../SPEC.md#seven-governed-producers) publish atomic
`recipe-capture-event.json` (**E**) before atomic `recipe-coverage.json`
(**C**), not a cross-file transaction. E preserves the effective
parent-created-path exclusion input for independent reconstruction; it is
unkeyed consistency evidence, not authentication/history. A later parent
state cannot retroactively improve a captured incomplete proof.
C absence remains legacy even when E exists.

Recipe coverage is necessary, not sufficient, for future replay eligibility; it is not cross-base safety.
A warn/exit0 coverage row is not eligibility and never grants replay permission.
Legacy absent C/old stale markers stay verify-green absent other failures,
but do not satisfy a hard-parent gate or replace landing/attestation.
Doctor D10 stays warning-only/read-only even with `--fix`, and regeneration
advice requires a truthful plan of the actual record command. GH #13 operation
replay candidates (shipped in v0.18.0) are opt-in and default off; coverage
alone grants neither eligibility nor replay authority. Candidate eligibility
also rechecks lifecycle, dependency and supersession constraints; see the
[candidate contract](../SPEC.md#operation-replay-candidates-gh-13-v0180).

ADR-042's ordered no-write proof also retains existing dependency and
`created_by` validation: a failed or unprovable prefix cannot establish a
later exact-postimage witness. Equality is rechecked at use and supplies
no new write authority; this is not a whole-worktree transaction.

### Cross-link: dependencies and `tpatch verify`

Hard dependencies have a second consumer beyond the apply gate:
`tpatch verify <slug>`'s V7/V8 closure-replay checks
(see `docs/prds/PRD-verify-freshness.md` §3.4.3 + §9). When verify
needs to replay a target's recipe and patch in a shadow worktree, it
walks the **hard-parent topological closure** first so the shadow
reflects the same baseline an in-tree apply would produce. Soft
parents do not contribute to the closure (they are ordering hints,
not gating edges — same rule as the apply gate).

Implication for operators: if a hard parent is in a non-replayable
state (`defined`, `analyzed`, etc.), `tpatch verify` on a downstream
child will fail at V7 with `failed_at: "parent-replay"`. The
remediation is to advance the parent to `applied` (`tpatch apply
<parent>`) or to absorb it upstream — exactly the same set of
remediations the apply gate already enumerates. See
`PRD-verify-freshness.md` §5 for the full edge-case table and
`tpatch verify --all` for the topo-ordered aggregate report.

## Reconcile-time semantics

Reconcile traverses the DAG in topological order so a child only
reconciles after every hard parent is resolved. The child's own
`Reconcile.Outcome` is computed exactly as before; what's new is a
**composable label overlay** read from parent state at display time.

Three labels can stack on a single child:

| label                  | when                                                                 |
|------------------------|----------------------------------------------------------------------|
| `waiting-on-parent`    | a hard parent is still pre-applied (requested/analyzed/.../shadow)   |
| `blocked-by-parent`    | a hard parent's outcome is `blocked-*` / `shadow-awaiting` / state=blocked |
| `stale-parent-applied` | an applied hard parent was updated after the child's last reconcile  |

Soft parents never produce labels. The child's own outcome is never
re-classified — labels are an overlay, not a new enum value.

### Compound presentation

When the child's intrinsic outcome is `blocked-requires-human` AND
`blocked-by-parent` is in its labels, `EffectiveOutcome()` reports the
compound string:

```
blocked-by-parent-and-needs-resolution
```

This signals to the operator that the child is broken on its own AND
gated on a broken parent — both must be fixed. The compound string is
**display-only**; programmatic decisions still read `Outcome` and
`Labels` separately.

### Authoritative source

Any code (including external harnesses) that reads reconcile state for
DAG-aware decisions **MUST** read `FeatureStatus.Reconcile.Outcome` via
`store.LoadFeatureStatus`. Never read
`artifacts/reconcile-session.json` — that is an audit log of one
RunReconcile invocation; it does not reflect post-accept truth (ADR-010
D5 + ADR-011 source-truth guard).

## Visualising the DAG

`tpatch status --dag` renders an ASCII tree. Roots come from features
with no in-scope parents; siblings sort alphabetically.

```text
$ tpatch status --dag
DAG (all features)
button-component [applied] reapplied
└─► extra-button [implementing]
└┄► polish-css [defined]
```

- `─►` = hard edge.
- `┄►` = soft edge.

Scope to one feature's transitive parents + children:

```text
$ tpatch status --dag extra-button
DAG (scope: extra-button)
button-component [applied] reapplied
└─► extra-button [implementing]
```

Add `--json` for harness consumption:

```bash
tpatch status --dag --json
```

Cycles are detected up front; on a corrupted graph the renderer emits a
flat list with a `⚠ cycle detected` warning rather than recursing.

## Best practices when a prerequisite changes

**Review dependents as soon as a parent changes, not just when a child
fails to apply.** A patch can replay successfully while its recorded
prerequisite still refers to an earlier generation.

For example, suppose `extra-button` uses `button-component`. A successor
now handles the same clicks and edits some of the same files. Recording
the unchanged `extra-button` patch again can correctly do nothing: the
historical generation still describes the original parent. This explains
why a mismatch can persist. It does not tell you which change introduced
it, whether an earlier failure was resolved, or whether the new component
behaves like the old one.

### Before accepting the next child

```bash
tpatch status --dag
tpatch feature deps extra-button
tpatch feature deps --validate-all
```

1. Use the graph to list direct and indirect dependents of the changed
   parent. Include children with unchanged patches. Inspect each child's
   declared edges and distinguish existing graph errors from new ones.
2. Compare the child's recorded parent generation, patch digest and recipe
   digest with the independently verified parent. Check which files and
   behaviors the child actually needs. Graph validation alone does not
   verify those results.
3. If a successor edits the same files, review what it replaces and what
   the child still needs. Two different versions of one file cannot both
   be the final version. Stop if the required results conflict; do not
   infer compatibility from shared paths or a successful child replay.

### Recover a consistent baseline

Start at the first blocked ancestor. Preserve the original generation
and failed attempt. Reproduce the corrected result and record which
failure it resolves and how you verified that. Repeat in parent-first
order before reassessing the child. Do not edit historical hashes or
clear a failure just because a later patch applied.

For unchanged patch bytes with stale recorded bindings, versions that
support `correct-bindings` offer a read-only preview:

```bash
tpatch feature patch correct-bindings extra-button --json
```

Inspect the evidence, affected dependents and any refusals. A historical
correction does not establish that a successor supplies today's behavior.
If the evidence conflicts, keep the release blocked until you have a
consistent baseline.

Finally, check all generations, prerequisites and required results at
**one candidate commit**. Test both the intended behavior and a specific
side effect that must not occur. For `extra-button`, verify that one
click submits the form once and that a disabled button submits nothing.
If the candidate changes, repeat the checks on the new commit.

## Removing features

Removing a feature with downstream dependents requires explicit consent:

| Command                                       | Behaviour                                               |
|-----------------------------------------------|---------------------------------------------------------|
| `tpatch remove <slug>`                        | Refuses if `<slug>` has any dependent.                  |
| `tpatch remove <slug> --force`                | Same — `--force` does **not** bypass dep integrity.     |
| `tpatch remove <slug> --cascade`              | Confirms at TTY, then removes leaves first.             |
| `tpatch remove <slug> --cascade --force`      | Skips the confirm prompt. Required for non-TTY runs.    |

`--cascade` deletes in **reverse-topological order** (leaves first), so
no point in time exists where a child remains while its parent is gone.

`--force` is a TTY-only override. PRD §3.7 + ADR-011 D7 explicitly
forbid bypassing DAG integrity with it.

## Migration from v0.5.x

Existing v0.5.x repos work unchanged. Until you add a `depends_on`
block to a feature:

- `status.json` round-trips byte-identical (`omitempty`).
- `apply` behaviour matches v0.5.3 exactly.
- `reconcile-session.json` is unchanged.
- No new label keys are written.

To opt out of the v0.6.0 default for one repo:

```yaml
# .tpatch/config.yaml
features_dependencies: false
```

That restores v0.5.3 byte-identity end-to-end. (We don't expect anyone
to need this in production — the gate is a strict no-op when no edges
exist — but it exists for projects that pin tpatch behaviour by SHA.)

## Limits and future work

These are **out of scope** for v0.6.0 (tracked separately):

- **Provider-assisted parent injection** — the M12 resolver does not
  yet feed parent-patch context into the conflict resolver
  (ADR-011 D8 — deferred to v0.7).
- **Auto-inference of `created_by`** — implement-phase heuristics that
  guess provenance from file paths are a separate backlog
  (PRD §4.3.1). Today, the field is operator-set or skill-suggested.
- **Soft-only cascade modes** — there is no "drop only soft dependents"
  mode in v1; cascade treats both kinds identically.

See ADR-011 D7–D9 and PRD-feature-dependencies §10 for the rationale.

## Assess effects at a fixed commit

Use `tpatch feature patch assess-effects --json [--path ROOT]` for external
review, not to change a dependency. Run this standalone preservation example
from a project with a native `demo` generation 1 at the intended commit.
Review the pin and replace the sample obligation with real assertions.
`External: []` means you checked for unregistered consumers and found none.

```sh
pin=$(git rev-parse --verify 'HEAD^{commit}') || exit 1
tpatch feature patch assess-effects --json <<EOF
{"Schema":"tpatch/effect-request/v1","Stage":"plan","Pin":"$pin","Plan":{"Original":{"Slug":"demo","Number":1},"Obligations":[{"Original":{"Name":"display","Required":"show-label","Forbidden":"send-data"},"Candidate":{"Name":"display","Required":"show-label","Forbidden":"send-data"},"Replacement":{"Slug":"","Number":0},"Retirement":null}],"External":[],"Child":"","Successor":""},"Consumed":null,"Variants":null,"Runs":null,"Child":null}
EOF
```

Keep evidence outside the candidate. Send one compact UTF-8 Go
`encoding/json.Marshal` encoding of `bindingcorrect.EffectRequest` (field
order and case as above, all fields present, no extra whitespace or keys).
Limit: 8 MiB plus an optional single LF, then EOF; no CRLF. Redirect a
file or pipe, not a terminal. The pin is a full local commit ID, not a
ref. Reuse the same pin and plan at each stage, never a previous report.

For a captured file exceeding 8 MiB, retry the unchanged request with
`--max-file-mib 9` (integer 8 through 16, default 8). Use the same limit
on every stage and on `compare-decision`. This affects committed blobs,
recipes and replayed file images only. The request still has its 8 MiB
limit and repeated reads still count toward the shared 64 MiB budget.
The flag never changes receipt or verification policy.

To diagnose a standalone `plan` without variants, use
`tpatch feature patch assess-effects --json --max-total-mib 256 < plan.json`.
Supply the flag once (64-10240 MiB), independently of `--max-file-mib`.
Start small and run serially in isolation: the limit bounds charged bytes,
not elapsed time or peak memory. Only discarded history blob bodies may
use extra capacity. All other charges together still have 64 MiB.
The diagnostic JSON (`tpatch/effect-plan-diagnostic/v1`) reports `Pin`,
`MaxTotalBytes`, `MaxFileBytes`, `MaxOtherBytes`, `ChargedBytes`,
`HistoryBlobBytes` (included in the total), `CheckCount`, `Contradicted`
and `Unknown`. Exit 2 means refusal; 0 is diagnostic success only.
Even at 64 this does not issue checks. Omit the flag for ordinary planning;
it is not available for binding, reproduction, checking or decision comparison.

To investigate a missing predecessor, use the **dependent's landing**
from the prerequisite finding, not the candidate pin or the predecessor's
own commit. For example, with `landing` set to that full commit ID:

```sh
tpatch feature patch assess-effects --json --max-total-mib 256 \
  --allow-unverified-supersedes "$landing:successor:legacy" < plan.json
```

Repeat the selector for each specific gap (up to 64). The probe proceeds
past a confirmed absent manifest only for that direct `supersedes` row.
It cannot skip a hard or soft dependency, unreadable object, present but
invalid manifest, contradictory evidence or an ownership requirement.
`UnverifiedSupersedes` lists the landing, owner and recorded claim; a
zero parent generation does not establish that no older evidence exists.
`UnmatchedSelectors` includes requests not reached before another refusal.
Both lists are omitted when empty. The `tpatch/supersession-diagnostic/v1`
report always includes an unknown finding and exits 2. `CheckCount` is
hypothetical, not a runnable plan. No history is imported or approved.

When a limit interrupts landing history verification, `post-landing history`
identifies the walk from the pin back to the landing, `landing commit`
the separate commit read, and `landing transition` the comparison against
its immediate parent. The phase identifies where the limit was reached,
not which operation consumed most of the shared budget.

**Optional landing files.** No project must generate additional files
for assessment. A landing may include any subset of the following regular,
non-executable files under its own `.tpatch/features/<slug>/` directory:

- `analysis.md`, `exploration.md`, `spec.md`, `record.md`;
- under `artifacts/`: `apply-packet.md`, `apply-session.json`,
  `manual-validation.md`, `post-apply-diff.txt`, `recipe-capture-event.json`,
  `recipe-coverage.json`, `recipe-provenance.json`, `recipe-stale.json`;
- a new `patches/NNN-<label>.patch` snapshot identical to the canonical
  patch, with a positive number padded to at least three digits and a
  native label (`apply`, `record`, `reconcile`, `cycle`, `refresh`, `fixup`).

The committed transition retains these changes. Replay does not treat
them as product edits, rely on their contents as proof or override separate
coverage or stale-recipe checks. Unknown excluded paths, other owners,
deletions and mode changes remain refusals. A missing generation manifest
must be investigated at the reported revision; a later copy is not proof
of the original landing. Standalone manifest lookup failures identify
the candidate, landing, prerequisite or later writer and the commit read.
Prerequisites are checked in the dependent's landing tree, not at the
candidate pin. A total-budget refusal is not proof of absence.
If the canonical patch cannot be read, replay remains unavailable.
That alone does not establish a snapshot mismatch.

1. **plan** returns `Original` and `Candidate` commit/tree pairs, E1
   `Structural`, E2 `Scope` and ordered `Checks` (Consumer, Obligation,
   Landing). Sort obligations by original name and external slugs uniquely.
   For replacement, identify the replacement generation, name a distinct
   candidate obligation and supply ordered `Retirement` rows (`Consumer`,
   `NoLongerRequired:true`) covering all consumers. For a prospective hard
   edge substitution (B1), name `Plan.Child` and `Plan.Successor` and set
   `Consumed` to the consumed observable. Only the in-memory graph changes.
   Optional `Variants` lists local, distinct direct child commits of the
   pin; the report derives each Commit, Tree and Delta in order.
2. **reproduce** supplies one `Runs` entry per check in order, from
   independently run tests. Keep `Child:null`. E2 consistency yields
   `Evidence`; only B1 also returns `ChildScope` and `ChildCheck` and
   allows `Variants` here for new child controls.
3. **check** repeats the runs with `Variants:null`. For B1 supply a
   separate `Child` run through the successor using that child scope and
   check, with fresh controls, to obtain `Binding`. Otherwise leave it null.

Run fields in order: `Test`, `Inputs`, `Environment`, `Passing` (each an
artifact), `Controls`. Artifacts contain `Data` (standard padded base64
of nonempty bytes) and `Digest` (`SHA256` lowercase hex, `Length` byte
count). Passing and control result bytes are canonical JSON with `Schema`
`tpatch/effect-observation/v1` and `Record` fields in order: `Scope`,
`Check`, `Test`, `Inputs`, `Environment` (the latter three are digests),
`Commit`, `Tree`, `Delta`, `Setup`, `Required`, `Forbidden`. Passing uses
the indicated target, zero delta (`{"SHA256":"","Length":0}`) and three
`"pass"` values. Landing checks use `Controls:null`. Each candidate check
needs two distinct broken variants in `Controls` (`Commit`, `Result`):
use the variant commit/tree/delta and change only Required to `"fail"`
first, then only Forbidden on the second. Keep test, inputs and environment
fixed. Setup failures and reused trees do not count.

Read one LF-terminated `tpatch/effect-report/v1` on stdout. Exit 0 means
only that stage succeeded. Stop on either `Contradicted` or `Unknown`
(exit 2), including stale observations, missing coverage or unresolved
committed lifecycle evidence. Ordinary workspace barriers can refuse
before a report. Usage and I/O failures exit 1. A new pin requires new
evidence. The CLI never runs evidence or assesses live behavior. An
independent reviewer must reproduce the tests, judge adequacy and approve
the exact E2 and, separately, B1 digests out of band. Consistency is not
approval, verification, a receipt or permission to modify history.

### Compare a binding decision

Obtain the full release commit and the decision's SHA256 and byte count
**independently** of the package, not from HEAD or the incoming files.
Supply each selection once. Use lowercase hex (40 or 64 digits for the
commit, 64 for SHA256) and a positive decimal byte count. With four
canonical files **without trailing newlines**, run from the project or
add `--path ROOT`:

```sh
{ cat effect-review.json && printf '\n' &&
  cat binding-review.json && printf '\n' &&
  cat binding-decision.json && printf '\n' &&
  cat check.json; } |
  tpatch feature patch compare-decision --json --pin "$release_commit" \
    --decision-sha256 "$selected_sha256" --decision-length "$selected_bytes"
```

Redirect exactly four nonempty records in this order, separated by LF,
then EOF (one optional final LF). Each of the first three is at most
64 KiB, in Go `json.Marshal` field order with no extra fields or whitespace:

| Schema value (first field `Schema`) | Following fields in order |
|---|---|
| `tpatch/effect-review/v1` | Candidate, Request, Structural, Scope, Evidence, Reviewer, Verdict |
| `tpatch/binding-review/v1` | Candidate, Request, EffectReview, ChildScope, Binding, Reviewer, Verdict |
| `tpatch/binding-decision/v1` | Candidate, Request, EffectReview, BindingReview, Decider, Verdict |

`Request`, `EffectReview` and `BindingReview` are `{SHA256,Length}` digests
of the respective exact records excluding delimiter LF. The fourth record
is the final canonical `tpatch/effect-request/v1` (up to 8 MiB), not a report:
`Stage:"check"`, `Consumed` and `Child` present, `Variants:null`. Use the
full `Candidate` (`Commit`, `Tree`) and named digest values from that check.
Changing the request requires both reviews again. Matching requires literal
`"approve"` verdicts and three distinct, nonempty visible ASCII IDs
(0x21–0x7e, case sensitive). Never generate verdicts for the reviewers.

Keep all commits including control descendants locally. The command does
not fetch, run evidence or write state. It returns one LF-terminated
`tpatch/decision-comparison/v1` JSON object. Inspect both `Contradicted`
and `Unknown` (null when absent). `Status` is `contradiction` if any
contradiction exists, otherwise `unavailable` if anything is unknown
(both exit 2), otherwise `match` (exit 0). Dispatch barriers can refuse
before a report; usage, framing and I/O errors exit 1.

A match is not approval. Authenticate exact records and independent roles
externally, reproduce the evidence and child substitution separately, and
check current decision history for conflicts, withdrawal and expiry.
