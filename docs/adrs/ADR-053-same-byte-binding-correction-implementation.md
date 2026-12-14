# ADR-053: Same-byte binding correction — read-only assessment implementation

**Status:** Proposed by the C1 implementer (2026-12-14, GH #29, v0.24.0
window). Records OL-D107 decisions 5–9 as implemented in the read-only
slice and the implementer's own choices, for independent review. No
publisher, acceptance or recovery path exists in this slice.

## Context

GH #29 corrects a recorded recipe binding when the canonical patch bytes
are unchanged (same-byte). OL-D107 split the work: C1 builds the subject
reader, the correction codec, the assessment engine and a read-only
preview command; C2a owns the publisher; C2b owns acceptance, the plan
comparison and the dispatch barrier. OL-D110 later fixed two contracts
that also bind C1 (R1 empty lanes, R5 access times).

## Decisions as implemented

1. **Preview only (OL-D107 §5).** `tpatch feature patch correct-bindings
   <slug> [--json]` registers no `--accept` or `--discard-prepared`. The
   report's `publication_supported` is always `false` and the plan ID is
   printed, never persisted.
2. **Statement file (§6).** When a prerequisite is substituted, each
   added parent needs `artifacts/prerequisite-statements/<parent>.md` in
   the child's feature directory: a regular, nonempty, valid UTF-8 file
   of at most 64 KiB. An absent file is `statement-missing`. An empty,
   oversized or non-UTF-8 file is `statement-invalid`. A non-regular
   entry is refused by the bounded reader.
3. **Hosts (§7).** Linux and Darwin only. Elsewhere the command refuses
   with `workspace-unsafe` before reading the store.
4. **Lane (§8).** The prospective lane is
   `.tpatch/local/identity-receipts/<slug>/binding-correction/`. The final
   slot is `artifacts/identity-receipts/same-byte-binding-correction/<generation>.json`
   under the feature. An eligible report's `write_set` names exactly these
   two paths.
5. **ADR (§9).** This file.

## Implementer choices

- **Layout.** `internal/recipereceipt` gains the strict subject reader
  (`subject.go`), the correction codec and its domain-separated digests
  (`correction.go`, `correction_digests.go`) and Git helpers
  (`correction_git.go`). The engine is the new package
  `internal/bindingcorrect`. The command is
  `internal/cli/feature_patch_correct_bindings.go`. Existing recipe
  behaviour is unchanged.
- **Report.** Schema `tpatch.binding-correction-assessment`, version 1,
  modelled on `tpatch recipe assess`. Results are `eligible`,
  `already-published`, `not-needed` (exit 0) and `blocked` (exit 2); usage
  and I/O failures exit 1. Every independently established blocker is
  reported with `code`, `field`, `detail` and `remediation`. Codes reuse
  the recipereceipt vocabulary and add the feature, manifest, patch,
  landing, parent, graph, statement and dependents codes in
  `internal/bindingcorrect/report.go`. Reports carry identities (SHA-256,
  length, mode), never file bodies.
- **Plan ID.** `bc_<64 hex>.<receipt id>`: a SHA-256 under the domain
  `tpatch.binding-correction-plan/v1` over HEAD, every bound workspace
  identity and membership (status, config, manifests, patches, recipes,
  statements, slot, lanes, dependents), the discovery levels, the Git
  directory identities, the dependents inventory and the proposed receipt
  ID. It has no clock and no machine path, so identical state gives an
  identical ID and any bound change gives a different one.
- **`not-needed`** requires the full proof: the recorded recipe digest and
  dependency rows must already equal the proposal.

## Zero writes (A6) and the access-time exclusion (OL-D110 R5)

Git's object writer refreshes the timestamp of an object that already
exists in any store it can reach, alternates included. A landing check
that ran `apply --cached` against the repository therefore changed the
mtime of existing objects without changing a byte. `CheckLandingPatch`
now runs `apply --cached --check` with the repository as a read-only
alternate. It computes the postimage in an isolated private object store
outside the repository: chunked `ls-tree`, then `cat-file` imported with
`hash-object -w` and an OID check, `update-index --index-info`, and
`apply --cached`. It compares `ls-files -s` per path. That scratch is
removed afterwards.

Tests snapshot every entry under the fixture, `.git` included: content,
mode, owner, symlink target, entry set, mtime, ctime and (on Darwin)
birth time. Each must be unchanged after an assessment. **Access time is
excluded by name (OL-D110 R5).** Kernel atime updates caused by reads,
including reads by Git subprocesses, are not tpatch writes. On this
APFS host, an ordinary read updates atime: a scratch control file shows
it, and one assessment changes the atime of 12 entries (`.git/index` and
objects). The probe records this and never restores timestamps. Linux
birth time is not checked, because `syscall` has no field for it.

## Empty lanes (OL-D110 R1)

An empty, unjournaled `binding-correction` lane is neither evidence nor
pending work.

- **Subject's own lane.** The engine reports it as a non-blocking
  `lane_diagnostics` entry with code `empty-lane`, the same string C2a
  uses. A lane that holds any entry is `recovery-required`, because this
  build does not decode pending correction evidence.
- **Parent's lane.** An empty lane does not count as correction evidence.
- Nothing removes an empty lane by name.
- The plan ID binds lane membership, so creating or removing an empty
  lane changes it.

## Barrier finding for C2b

`ClassifyRecipeLanes` (`internal/recipereceipt/pending.go`) reports any
non-`recipe-txn` entry under `<slug>/` as `recovery-conflict`. The
dispatch barrier therefore refuses every gated command, this one
included, while any `binding-correction` lane exists, even an empty
one. The engine runs the same classifier, so a direct assessment beside
an empty lane is blocked by `recovery-conflict` and also carries the
`empty-lane` diagnostic. `TestEmptyBindingCorrectionLane` pins this.
That contradicts R1, and C2b owns the fix. C1 does not change the
classifier. The command is not barrier-exempt:
`TestRecipeBarrierCLIDispatchCoversTree` asserts the exempt set exactly,
and the SPEC's list of commands the barrier does not gate is unchanged.

## Risks and limits

- Inventory and per-feature budgets bound the assessment. The host
  path-length check is not performed.
- Every parent, of every dependency kind, must be proved.
- `TrailerCommits` honours the repository's `trailer.*` configuration.
- Other features' statuses are decoded leniently.
- A disabled DAG with declared dependencies refuses.
- Superseder Rule 6 is not checked.
- The recomputed generation ID uses the fields recorded in the entry.
- The landing patch identity is defined by this implementation.
- The postimage check starts a number of Git processes that grows with the
  number of named blobs.
- The engine has a test-only `testHookReceipt` seam.
- The R1 empty-lane alignment was made by the implementer from OL-D110,
  without a separate brief.
