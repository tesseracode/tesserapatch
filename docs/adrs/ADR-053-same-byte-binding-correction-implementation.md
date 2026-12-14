# ADR-053: Same-byte binding correction — read-only assessment implementation

**Status:** Proposed by the C1 implementer (2026-12-14, GH #29, v0.24.0
window). Records OL-D107 decisions 5–9 as implemented in the read-only
slice and the implementer's own choices, for independent review. Revised
by the C1 repair for the OL-D114 review findings 1–10, with supervisor
decisions D1–D3. No publisher, acceptance or recovery path exists in
this slice.

## Context

GH #29 corrects a recorded recipe binding when the canonical patch bytes
are unchanged (same-byte). OL-D107 split the work: C1 builds the subject
reader, the correction codec, the assessment engine and a read-only
preview command; C2a owns the publisher; C2b owns acceptance, the plan
comparison and the dispatch barrier. OL-D110 later fixed two contracts
that also bind C1 (R1 empty lanes, R5 access times). OL-D114 recorded the
independent review of the first C1 head and three supervisor decisions
(D1 hosts, D2 patch scope, D3 trailer grammar).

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
3. **Hosts (OL-D114 D1, amending OL-D107 §7).** Assessment follows the
   shipped `recipeassess` host gate: Linux and macOS (not Android or iOS)
   assess. Every other host refuses with `workspace-unsafe` (exit 2)
   before reading the workspace, naming the unqualified native snapshot
   (`recipeinventory`, the qualification GH #19 waits on). OL-D107's
   "assessment runs everywhere" was loose. OL-D110's "Windows remains
   assessment-only" means Windows never publishes; it is not a Windows
   assessment guarantee.
4. **Lane (§8).** The prospective lane is
   `.tpatch/local/identity-receipts/<slug>/binding-correction/`. The final
   slot is `artifacts/identity-receipts/same-byte-binding-correction/<generation>.json`
   under the feature. An eligible report's `write_set` names exactly these
   two paths.
5. **ADR (§9).** This file.
6. **Patch scope (OL-D114 D2).** Native capture always excludes
   `.tpatch/` (`internal/gitutil/gitutil.go`), so a canonical patch that
   changes any `.tpatch/` path is not a native feature patch:
   `patch-scope-unsupported`. The first path component is compared with
   `.tpatch` case-insensitively (OL-D116), so `.TPATCH/f` is refused on
   every host: on a case-insensitive filesystem it names the store. A
   path under another natively excluded pathspec (`.claude/skills`,
   `.github/skills`, `.github/prompts`, `.cursor/rules`,
   `.windsurfrules`; each matches the path and every path below it,
   case-sensitively) is listed in `patch.scope_notes`, not refused. These
   follow native tracked capture's pathspecs. Native untracked capture
   compares raw prefixes instead, so an untracked `.windsurfrulesX` is
   excluded natively but gets no scope note here; the note is diagnostic
   only. This is not A4's blanket coverage rule, and C1 does not check
   D10 recipe coverage.
7. **Trailer grammar (OL-D114 D3).** Landing proof reads the fixed
   producer grammar (`recipereceipt.ParseLandingTrailers`): the terminal
   paragraph of the message, never the title paragraph; a line is an
   occurrence of key K when it is exactly `K:` or starts with `K: `; keys
   match exactly. As Git does, CRLF line endings are normalized and
   trailing spaces, tabs and carriage returns are trimmed from values. A
   NUL byte in a message ends the `%B` record, so a value after it is
   truncated; producers never write NUL, and a truncated record fails the
   grammar or the cardinality check later. Repository `trailer.*` configuration plays no part
   (`git log --format=%H%x1f%P%x1f%B --encoding=UTF-8`, no
   `%(trailers)`). Empty occurrences count towards cardinality. Any other
   spelling of a landing key (another case, another separator, space
   before the colon, no space after it) and a continuation line are
   recorded as occurrences that fail the grammar, so the commit is
   `landing-trailer-malformed` rather than ignored. Unreachable, missing,
   ambiguous and stale stay distinct (`landing-absent`,
   `landing-ambiguous`, `landing-trailer-stale`). **Recipe assessment is
   unchanged:** only `internal/bindingcorrect` calls `TrailerCommits`, and
   every `internal/recipeassess` test passes with no changed result.

## Implementer choices

- **Layout.** `internal/recipereceipt` gains the strict subject reader
  (`subject.go`), the correction codec and its domain-separated digests
  (`correction.go`, `correction_digests.go`) and Git helpers
  (`correction_git.go`). The engine is the new package
  `internal/bindingcorrect` (substitution closure and Rule 6 in
  `replacement.go`, host gate in `host_*.go`). The command is
  `internal/cli/feature_patch_correct_bindings.go`. Existing recipe
  behaviour is unchanged: the recipe decoder, the recipe slot contract
  and `Final`'s meaning for recipe consumers are untouched.
- **Report.** Schema `tpatch.binding-correction-assessment`, version 1,
  modelled on `tpatch recipe assess`. Results are `eligible`,
  `already-published`, `not-needed` (exit 0) and `blocked` (exit 2); usage
  and I/O failures exit 1. Every independently established blocker is
  reported with `code`, `field`, `detail` and `remediation`. Codes reuse
  the recipereceipt vocabulary and add the feature, manifest, patch,
  landing, parent, graph, statement and dependents codes in
  `internal/bindingcorrect/report.go`. The repair added
  `old-binding-invalid`, `patch-scope-unsupported`,
  `base-source-mismatch`, `landing-base-not-ancestor`,
  `replacement-unproved` and `supersession-conflict`. Reports carry
  identities (SHA-256, length, mode), never file bodies.
- **Plan ID.** `bc_<64 hex>.<receipt id>`: a SHA-256 under the domain
  `tpatch.binding-correction-plan/v1` over HEAD, every bound workspace
  identity and membership (status, config, manifests, patches, recipes,
  statements, slot, lanes, dependents), the discovery levels, the Git
  directory identities, the dependents inventory and the proposed receipt
  ID. It has no clock and no machine path, so identical state gives an
  identical ID and any bound change gives a different one.
- **`not-needed`** requires the full proof: the recorded recipe digest and
  dependency rows must already equal the proposal.
- **Subject refusal precedence (finding 10).** Ambiguity classification
  runs before the last-value native decode, so duplicate selectors are
  `subject-ambiguous`, never masked as `manifest-malformed`. Ordinary
  malformed or unknown-schema input and native semantic failures keep
  their own codes.

## Proof (findings 2, 6, 9)

- **Every direct proposed parent, of every kind, is independently
  proved**: its own landing, patch and recipe, with no recipe drift. A
  state outside the native vocabulary is `graph-invalid`, for a direct
  parent and for any parent edge in the captured graph.
- **Historical baseline.** The recorded `base_commit` must be an
  ancestor of the landing parent (`landing-base-not-ancestor`
  otherwise): a historical baseline of the landing, not ancestry of
  today's HEAD, and not necessarily equal to the landing parent. It is
  cross-checked against the producer's source, `status.apply.base_commit`
  (`internal/workflow/verify_landed.go`); a disagreement is
  `base-source-mismatch`. The report shows both (`base.base_commit`,
  `base.apply_base_commit`) and lists the values that stay historical
  assertions only in `base.historical_only` (`upper.kind`, `upper.ref`,
  `upper.commit` ancestry). Every object used as proof is resolved.
- **Recipe members.** The postimage check covers every operation's
  expected result at the landing, including an `ensure-directory` that
  was a no-op at the preimage (the directory must still be a tree at the
  landing). `Final` keeps its meaning for existing recipe consumers; the
  extra check lives in `bindingcorrect`.
- **Landing parent tree.** The receipt binds and the report shows the
  landing parent's tree OID (`landing.parent_tree`), not only the parent
  commit.
- **Host compatibility (finding 9).** The recipe host-path preflight (as
  in `recipeassess`: `len(root)+1+len(path)+1` against the host path
  limit, 4096 on Linux, 1024 on macOS) runs after the portable historical
  proof. A failure is a separate `path-unsafe` finding about host
  compatibility; the historical tree proof is still reported on its own.
- **Diagnostics (finding 8).** Unknown edges are reported in
  `diagnostic.unknown`, separately from the first established
  inconsistent edge, with a partial-order `caveat` when unknown edges
  precede it. A soft-only old row never satisfies a search for a hard
  row. Own patch and recipe results are reported independently
  (`patch_proof`, `recipe_proof`); unknown is not proved absence, so an
  unreadable recipe does not produce `landing-trailer-stale`. Manifest
  patch-ID comparison, a failed apply and an unexecuted postimage are
  distinct; "not evaluated" is reserved for genuinely dependent checks.
  The human formatter prints unknown capture facts, old and proposed
  satisfaction, the dependent snapshot comparison and historical
  generations, and lists every independent blocker.

## Substitution closure and Rule 6 (finding 2)

When the live edges remove any recorded row, every added hard parent
(each effective replacement B) and its hard prerequisite closure at the
captured HEAD must hold as current authority: a tracked feature with a
loadable status in the native state vocabulary, not rejected, its own
evidence proved with no recipe drift, and its canonical patch still
present in HEAD's tree (it applies in reverse there). A failure is
`replacement-unproved`. An `upstream_merged` member whose patch no
longer reverse-applies at HEAD is blocked too (fail closed). This is a
known divergence (OL-D116): native anchored verification skips
`upstream_merged` hard parents (`internal/workflow/verify_anchored.go`),
so the assessment is stricter than native. The refusal authorizes
nothing; relaxing it to native parity needs a supervisor decision. The
replaced historical parent stays history and is never promoted to
current authority. An ordinary subject that removes nothing has no
closure; its historical hard ancestry stays a diagnostic. The closure
is capped at `MaxCorrectionParents` features (`limit-exceeded`).

Native Superseder Rule 6 (`internal/store/validation.go`, ADR-028 D5)
is applied to the captured graph: a live `supersedes` target of the
subject that already has another healthy superseder is
`supersession-conflict`, and a closure member superseded by a healthy
feature is `replacement-unproved`. A feature directory whose status
cannot be loaded makes Rule 6 unestablishable, which also blocks.

## Inventory, slot and receipt (findings 3, 4, 7)

- **Inventory honesty.** Graph fields and historical rows are read with
  unambiguous, bounded decoding: duplicate decoded keys and shadowing
  arrays refuse. Evidence is enumerated even when a status is missing;
  otherwise the inventory is `dependents-unavailable`, never `complete`.
  A dependent snapshot is classified by generation, patch hash and
  recipe hash together, and historical references are reported apart
  from the current row (`historical_generations`). Every independent
  damaged-feature finding is kept. Reverse edges are not part of
  receipt identity.
- **Slot classification (Q5).** Slot shape, canonical bytes, location,
  owner and generation are classified on every path, including no-delta
  and other-blocker paths. An installed final that is byte-identical to
  the proposal is `already-published` even when the dependent inventory
  is unavailable; the inventory's reasons are then listed in
  `dependents.findings`. The same unavailable inventory still blocks a
  new publication (`eligible`). An identical ID on different bytes is
  never equality. `slot.mode` reports the installed final's mode; the
  receipt binds no mode, so it is reported, not compared.
- **Receipt truth.** Old values are represented faithfully: a negative
  old parent generation or an old kind outside the native vocabulary is
  `old-binding-invalid`, never wrapped or silently extended. Set-valued
  arrays are ordered by ascending canonical element bytes, audited one
  by one apart from ordered proof operations; the decoder matches
  parents by slug and requires each set to be canonical and unique. On
  slot reads, `depends_on_sha256` and `inputs_sha256` are recomputed and
  every derivable field is validated (old kind, unique canonical slugs,
  full-OID `satisfied_by`, unique statements); a well-shaped or
  self-hashed envelope alone is never valid proof. The golden vectors
  were regenerated (nothing is published yet).
- **Digest domains (OL-D116).** Every binding digest is SHA-256 over
  the domain string and the canonical encoding of one value
  (`DigestCanonical`). Set-valued arrays are in ascending canonical
  element-byte order, never raw field order; duplicates are kept so a
  refused graph still has a distinct digest.

  | Domain | Value |
  |---|---|
  | `tpatch.binding-correction-blob-set/v1` | set of `[path, status, old_mode, old_oid, new_mode, new_oid]` |
  | `tpatch.binding-correction-depends-on/v1` | set of `{slug, kind, satisfied_by}`, P's live outgoing edges |
  | `tpatch.binding-correction-effects/v1` | set of `[change, content, object, path, old_path, old_mode, new_mode]` |
  | `tpatch.binding-correction-inputs/v1` | P's reviewed inputs; `parents` and `prerequisite_statements` are sets, `old_dependencies` keeps the manifest's order |
  | `tpatch.binding-correction-plan/v1` | the reviewed local plan (see Plan ID) |

  The blob-set order is frozen by `TestBlobSetDigestCanonicalOrder`:
  for "a" and "a b" the raw-path and canonical orders differ.

## Captured inputs (finding 5)

The capture binds the common `config` and the private `config.worktree`
bytes (absence included) and the history answer the proof consumed
(object format and history-trust result from `OpenRepo`, which reads
`remote.*.promisor`, `extensions.*` and the other controls that change
history availability). Before reporting, the recheck compares the bytes
and reopens the repository to compare the answer; any change is
`stale-plan`.

## Resource bounds

| Resource | Cap | Over the cap |
|---|---|---|
| Captured file | 8 MiB (`MaxFileBytes`) | `limit-exceeded` |
| Proof and capture bytes per feature | 64 MiB (`MaxTotalProofBytes`), one `Budget` | `limit-exceeded` |
| Native snapshot | 4096 entries, 64 MiB (`recipeinventory`) | `limit-exceeded` |
| Proposed parents, old rows, statements | 256 each (`MaxCorrectionParents`) | `limit-exceeded` |
| Replacement closure | 256 features | `limit-exceeded` |
| Statement file | 64 KiB | `statement-invalid` |
| Correction string field | 4096 bytes | refused by the codec |
| Plan roles | 4096 | `limit-exceeded` |
| Trailer log | 16 MiB (`MaxTrailerLogBytes`) | `limit-exceeded` |
| Slot read | 1 MiB (`MaxReceiptFileBytes`) | `limit-exceeded` |
| Status nesting | 64 levels | refused as malformed |

Parent blobs for the postimage are deduplicated by OID and imported by
one `git cat-file --batch` process per check. Each blob's declared size
is checked against `MaxFileBytes` and charged to the feature's 64 MiB
budget before it is read, and its content address is verified. A cap
reached is always `limit-exceeded`, distinct from `history-unavailable`
or I/O failure.

## Zero writes (A6) and the access-time exclusion (OL-D110 R5)

Git's object writer refreshes the timestamp of an object that already
exists in any store it can reach, alternates included. A landing check
that ran `apply --cached` against the repository therefore changed the
mtime of existing objects without changing a byte. `CheckLandingPatch`
now runs `apply --cached --check` with the repository as a read-only
alternate. It computes the postimage in an isolated private object store
outside the repository: chunked `ls-tree`, then the parent blobs read by
one content-verified `cat-file --batch` and written as loose objects by
tpatch itself, `update-index --index-info`, and `apply --cached`. It
compares `ls-files -s` per path.

**Scratch isolation (finding 1).** The scratch parent is `os.TempDir()`
resolved physically. Before anything is created, it is refused when it
is inside the worktree or the private or common Git directory (compared
by file identity at every ancestor); a resolution failure fails closed.
The command checks this right after workspace discovery, before HEAD or
any feature evidence is read, so a refusal path cannot write either. Every scratch Git command runs
with a private `GIT_DIR`, index, object directory and `TMPDIR`, a
private bare configuration, and pinned `core.splitIndex=false`,
`core.untrackedCache=false`, `core.hooksPath=/dev/null`, `gc.auto=0`,
`maintenance.auto=false`, `index.threads=1` and `index.skipHash=false`,
so no local configuration can make Git write shared-index files, hooks
or maintenance output into the real repository. Object-format binding
and content-address checks are kept. A scratch removal failure is
returned, never ignored. No write is ever repaired by restoring
timestamps.

Tests snapshot every entry under the fixture, `.git` included: content,
mode, owner, symlink target, entry set, mtime, ctime and birth time.
Each must be unchanged after an assessment. Birth time comes from
`Birthtimespec` on macOS and from a native `statx` with `STATX_BTIME`
on Linux; where the kernel, file system or architecture cannot supply
it, the entry's birth time is explicitly unknown (never zero) and the
test logs how many entries lacked it. The CLI zero-write helper checks
the same attribute set. The finding-1 regressions run both through the
command tree and through a built `tpatch` binary as its own process
(`TestCorrectBindingsCLIScratchZeroWrite`): a scratch parent inside the
worktree or inside `.git`, and `core.splitIndex=true` on the eligible
path and on a refusal path.

**Access time is excluded by name (OL-D110 R5), pending operator
confirmation.** Kernel atime updates caused by reads, including reads
by Git subprocesses, are not tpatch writes. On this APFS host, an
ordinary read updates atime: a scratch control file shows it, and one
assessment changes the atime of 12 entries (`.git/index` and objects).
The probe records this separately from the application-write evidence
and never restores timestamps.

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

- Every direct parent, of every dependency kind, must be proved.
- A disabled DAG with declared dependencies refuses.
- The recomputed generation ID uses the fields recorded in the entry.
- The landing patch identity is defined by this implementation.
- The engine has test-only `testHookReceipt` and `testHookBeforeRecheck`
  seams.
- The R1 empty-lane alignment was made by the implementer from OL-D110,
  without a separate brief. Nothing in C1 deletes an empty lane; C2b
  coordinates the barrier.
- Repair choices made by the implementer, for review: any removed row
  triggers the replacement closure; an `upstream_merged` closure member
  whose patch no longer reverse-applies at HEAD blocks; `slot.mode` is
  reported but not compared; the captured-input recheck uses the bound
  config bytes plus a reopened history answer rather than isolating the
  proof from configuration; host-path failures are a separate
  host-compatibility finding while the historical proof still runs; the
  Linux `statx` call uses per-architecture syscall numbers, and an
  unlisted architecture reports birth time as unknown.
