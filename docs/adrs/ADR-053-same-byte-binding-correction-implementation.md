# ADR-053: Same-byte binding correction — assessment and publication implementation

**Status:** Proposed by the C1 implementer (2026-12-14, GH #29, v0.24.0
window). Records OL-D107 decisions 5–9 as implemented in the read-only
slice and the implementer's own choices, for independent review. Revised
by the C1 repair for the OL-D114 review findings 1–10, with supervisor
decisions D1–D3. Extended by C2b for publication and recovery (OL-D110,
OL-D113 and OL-D116), then revised for OL-D118's explicit-clearing
decision. The C1 decisions below are the historical assessment record;
the C2b section supersedes their preview-only, mode and barrier limits.
Extended by C3 (OL-D123) with binding-only correction readers, the
edit/remove coverage and the C2b carryovers P3-6, P3-7 and P3-11.

## Context

GH #29 corrects a recorded recipe binding when the canonical patch bytes
are unchanged (same-byte). OL-D107 split the work: C1 builds the subject
reader, the correction codec, the assessment engine and a read-only
preview command; C2a owns the publisher; C2b owns acceptance, the plan
comparison and the dispatch barrier. OL-D110 later fixed two contracts
that also bind C1 (R1 empty lanes, R5 access times). OL-D114 recorded the
independent review of the first C1 head and three supervisor decisions
(D1 hosts, D2 patch scope, D3 trailer grammar).

## Historical C1 decisions as implemented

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
  never equality. C1 reported `slot.mode` without comparing it; C2b now
  requires expected mode 0644 independently of the receipt bytes.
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
  | `tpatch.binding-correction-blob-set/v1` | canonical multiset of `[path, status, old_mode, old_oid, new_mode, new_oid]`, duplicates preserved |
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
| Proof and capture bytes per assessment session | 64 MiB (`MaxTotalProofBytes`), one shared `Budget` across all features and replacement members | `limit-exceeded` |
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
is checked against `MaxFileBytes` and charged to the session's 64 MiB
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
is inside any registered worktree (main or linked) or the private or common Git directory (compared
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

## Empty lanes (OL-D110 R1, aligned by C2b)

An empty, unjournaled `binding-correction` lane is neither evidence nor
pending work.

- **Subject's own lane.** The engine reports it as a non-blocking
  `lane_diagnostics` entry with code `empty-lane`, the same string C2a
  uses. A lane that holds any entry is pending for ordinary commands;
  `correct-bindings` strictly decodes only its own subject's lane.
- **Parent's lane.** An empty lane does not count as correction evidence.
- Nothing removes an empty lane by name.
- C2b checks lanes separately from plan hashing; their infrastructure
  does not invalidate its own plan.

## Historical C1 barrier finding (closed by C2b)

At C1, `ClassifyRecipeLanes` (`internal/recipereceipt/pending.go`) reported any
non-`recipe-txn` entry under `<slug>/` as `recovery-conflict`. The
dispatch barrier therefore refused every gated command, this one
included, while any `binding-correction` lane exists, even an empty
one. The engine ran the same classifier, so a direct assessment beside
an empty lane was blocked by `recovery-conflict` while carrying the
`empty-lane` diagnostic. C2b fixed that R1 contradiction in both readers;
`TestEmptyBindingCorrectionLane` now pins the non-blocking diagnostic.
The command is still not barrier-exempt:
`TestRecipeBarrierCLIDispatchCoversTree` asserts the exempt set exactly,
and the SPEC's list of commands the barrier does not gate is unchanged.

## C2b implementation decisions (OL-D107, OL-D110, OL-D113, OL-D116, OL-D118)

The following supersede the historical C1 preview-only limits above.

1. **Explicit modes and report version.** Preview stays read-only.
   `--accept <plan-id>` publishes, resumes or cleans; `--discard-prepared
   <plan-id>` clears only an exactly reviewed owned prepared request.
   The modes are mutually exclusive. Schema version 2 adds `publication`
   (state, outcome, detail, optional `cleanup_plan_id`) and
   `admission_diagnostics`; `publication_supported` now reports the
   inspected slot's filesystem qualification rather than a constant.
   No receipt changes verify authority, E4, V10, anchors or exit codes.
2. **Continuous holds.** `bindingcorrect.mutate` first performs the
   stable full assessment with private scratch for acceptance/cleanup,
   or the separate old-evidence review below for discard. Wrong/stale/blocked
   plans and unsupported filesystems refuse before file-lock setup.
   A clean identical rerun returns here, with no lock or sync.
   Mutations acquire `intentlock`'s workspace-root directory authority,
   then the native `.tpatch/locks/reconcile/<slug>.lock` and
   `.tpatch/locks/worktree-mutation.lock`, feature before global.
   The same review is repeated after workspace authority and again under
   all native holds. All are retained through publication, cleanup or
   discard; root identity is checked before mutation and in callbacks. Publisher
   callbacks rerun the full assessment and compare the exact request,
   including context and inputs. Lock release errors are nonzero.
   Native lock files persist after release; they are not transaction
   evidence and are not deleted as part of recovery.
3. **Plan context versus output state.** Plan schema version 2, under
   the existing `tpatch.binding-correction-plan/v1` domain, excludes
   `.tpatch/locks`, all of `.tpatch/local` and the subject's
   receipt-directory tree from the hashed workspace bindings and parent
   memberships. These are separately inspected, not input authority.
   This is necessary: hashing their original absence would make the
   first lock or durable prepared journal invalidate its own plan.
   Every observed snapshot identity is still rechecked within each
   assessment. Every recipe lane and other slug's nonempty correction
   lane blocks. Input file bytes, modes, identities, graph/config,
   Git controls, HEAD and dependent inventory remain bound. Exact
   receipt bytes for acceptance/cleanup are reconstructed from the proof,
   never accepted from a caller or the plan text. Discard alone may use
   strictly validated old stage bytes as described below.
   The strict current subject derives the
   slug and per-generation slot.
4. **Mode and readers.** Expected final mode is **0644**, matching
   native artifact writes. A 0600 or 0444 final is not equality, even
   with identical bytes. Every consumed final goes through
   `receiptpub.ValidateFinal` with expected ID and mode, and only its
   returned bytes feed correction decoding/comparison. The full
   kind-specific proof then recomputes the receipt. Post-final cleanup's
   recheck compares `State.Final`'s ID, SHA-256, length and mode to the
   exact proved image.
5. **Resume and cleanup.** Prepared+absent requires the original
   context digest, exact request, complete inventory and fresh full
   proof; changed inputs refuse. Installed+absent is a conflict, never
   resurrected. A matching final+owned journal is cleanup, with either
   phase and with or without the stage. Dependent inventory failures
   and subject admission state are diagnostics, not cleanup vetoes;
   changed P-owned bindings/proof still refuse. The old context is
   retained as journal evidence until cleanup removes it.
6. **Journal-free retry versus zero-write rerun.** The ordinary
   `--accept` of the current assessment plan is a zero-write no-op on
   an identical clean final. Explicit `--accept` of
   `publication.cleanup_plan_id` instead requests cleanup only,
   including the journal-free sync-only tail. It cannot create a
   final. This second reviewed plan resolves the otherwise ambiguous
   spelling without a new flag or durable record. Its context digest
   is SHA-256 of `tpatch.binding-correction-cleanup/v1`, NUL, receipt
   ID, NUL, final raw SHA-256, NUL, `0644`; it uses the usual
   `bc_<hex>.<ir_ID>` spelling. The full proof must pass on every use.
   `accepted` is reserved for an `installed` outcome from this call;
   `NoOp`, `Cleanup`, `SyncOnly` and an identical competing install
   are not acceptance. Failures after visibility remain nonzero,
   without rollback. Retry advice first checks `ConflictOf`; a nested
   conflict means preserve evidence and inspect, not rerun cleanup.
7. **Explicit clearing, not admission (OL-D118; rejects choice 3).**
   Requiring fresh passing eligibility for discard stranded changed-recipe
   prepared transactions. The original reviewed plan and independently
   proved ownership instead authorize **discard only**. They never
   authorize resume with changed proof or admission inputs.
   `bindingcorrect.assessDiscard` strictly loads the subject status and
   selected generation, derives the slot/lane, then uses
   `receiptpub.ReadPreparedCorrection` for a bounded rooted read of
   owned evidence. It requires a complete prepared journal and absent
   final, original context and receipt ID, verified stage bytes/mode/link
   count and pinned directories. The stage must decode as a canonical
   correction for the exact slug, generation and selected entry, including
   recorded/recomputed generation IDs and object format. ID and derivable
   digests are recomputed; the canonical correction's inputs digest must
   equal the journal's exact `bindings` tuple. Neither raw journal paths
   nor copying journal inputs can provide this independent proof.

   This read-only review runs before write-producing locks, after workspace
   authority, under all compatible native holds and immediately before
   removal. Cross-review observations bind the subject, journal/temp
   identities and directory pins, catching even same-byte replacement.
   `DiscardPreparedCorrection` compares the reviewed observation with
   the scan used for removal, in addition to validating the independently
   constructed old `Request` and rechecking pins and final absence.
   The generic exact-request validator is unchanged, as are
   resume/cleanup proof, filesystem qualification, scratch and mutual
   barriers. Changed recipe/patch/graph/dependents/HEAD admission can block
   acceptance without blocking a proved old discard. A changed subject
   entry/generation cannot select the old slot.

   If the stage is absent, the old full-proof route must reconstruct the
   exact original receipt and journal-bound request. Reconstruction reuses
   the ownership review's capture, including cached status and manifest
   bytes, and charges the image to that same proof budget. Matching paths
   across separate snapshots would not establish identical observations.
   Each successive lock review starts a fresh capture. If reconstruction
   fails (for example, stage loss plus recipe drift), preserve the journal/current
   inputs for manual investigation; do not invent bytes or use a slot-only
   discard. The same rule governs interrupted discard. Once journal
   removal leaves an empty lane, no further removal by name is authorized.
   Wrong plan/subject/kind/generation, tampered or partial evidence, unsafe
   links, wrong modes, installed+absent and any final refuse. Replacements
   or an appearing final preserve remaining evidence, not silently retry.

   Operators preserve evidence before deliberate discard; the CLI creates
   no backup. `discarded-prepared` carries no acceptance/eligibility claim,
   writes no final, changes no live inputs/history and never resumes.
   Subsequent assessment must still confront the underlying proof problem.
   A stage/temp without a complete matching journal may be an interrupted
   operation, but ownership is unproved: repeated preview, `--accept` and
   discard cannot clear it. Help, `recipe recover` and ordinary barrier
   advice direct preservation and manual investigation, not force/unlock
   flags or blind recursive deletion.
8. **Barrier and slot protection.** Both bound and native lane readers
   recognize `binding-correction` alongside `recipe-txn`. Nonempty
   correction lanes are pending; empty unjournaled lanes are
   non-blocking `empty-lane` diagnostics. Unknown names/shapes remain
   conflicts. `correct-bindings` is not barrier-exempt: only the named
   subject's own correction lane is passed through to strict
   inspection. A subject that cannot be strictly selected cannot
   derive or act on a slot. The workspace-wide `receiptslot` leaf
   guards per-generation correction slots through all existing writer
   callers, including direct paths, missing paths, directory aliases,
   symbolic links and hard links. Recipe `Kinds()` retains its
   recipe-only API; the protection registry includes correction.
9. **Scratch and session budget.** Before any scratch is created,
   bounded read-only `git worktree list --porcelain -z` supplies all
   worktrees, including the main worktree from a linked invocation.
   `TMPDIR` inside any listed worktree or private/common Git directory
   refuses by ancestor identity for both main-to-linked and linked-to-main
   invocation. A scratch parent that merely contains the repository is
   allowed: scratch is created as a separate fresh child. A missing
   registered worktree fails closed. All feature and replacement
   proofs share one 64 MiB `Budget`; distinct captured workspace
   bytes are charged too, cached reads are not recharged. Existing
   recipe/proof charges remain conservative (a recipe capture and its
   validation both count). Over-budget is `limit-exceeded`, never
   disguised as an unproved parent.

### C2a library design folded into this record

`receiptpub` takes no locks; its caller holds all cooperating authorities.
It validates A3 envelopes; the correction codec owns payload semantics.
The final is bounded at 1 MiB and the self-contained canonical journal at
2 MiB, including worst-case prepared-to-installed growth before mutation.
The journal binds slot, feature/kind/receipt ID, exact final hash/length/
mode, reviewed context and inputs, original absence and stage/lane/final
directory identities. Partial journals/temps and prejournal residue do
not confer ownership. Exact complete phase-update temps are recoverable.

Existing ancestors are qualified, missing chains created and synchronized,
then an exclusive stage is written, chmodded and synchronized. Initial
journal publication uses exclusive temp creation and a no-replace link;
phase advancement verifies the old image before in-lane rename. Final
installation is `os.Root.Link`, never overwrite-rename. Files remain pinned
across revalidation, sync, phase advancement and evidence removal.
Stage removal is synchronized before journal removal, including when the
stage was already absent. Journal and lane removal have their own barriers.
No visible phase or absence alone proves durability.

Supported publication is only Linux ext4 and local Darwin APFS, on one
device. Android, iOS and other hosts/filesystems refuse, with no fallback.
Linux mountinfo is bounded and every matching device entry must say ext4.
Native Darwin failure injection is exercised here; candidate hosted Linux
qualification and power-loss claims are not inferred from cross-vet.
No new dependency, syscall primitive or durable sidecar is introduced.

`Root.Link` and compare/rename/unlink re-resolve paths: cooperating holds
serialize cooperating writers, not hostile/noncooperating edits. A
post-link mismatch never acknowledges, advances to installed or rolls back;
it preserves conflict evidence. Every reader validates before use. Exact
spellings and case-folded siblings are checked with a 65,536-entry bound.
Only a proved stage/final pair accounts for two links; unrelated aliases
refuse. An identical competitor's temporary pair is not assumed owned.

OL-D110's journal-free tail uses explicit sync-only cleanup of existing
pinned directories, not a new journal. An empty lane is not evidence and
is never removed by name. No-op and read paths change no content, mode,
owner, link, entry, mtime, ctime or birth time, and take no write-producing
lock. Kernel atime is excluded, **pending operator confirmation**; no
timestamps are restored and no host settings are changed.

### C2b-proved receiptpub integration fixes

- `TestCorrectionConsumerValidatesJournalBackedFinal` failed at linked,
  installed-directory-synced and stage-removed boundaries because
  `ValidateFinal` rejected every journal-backed final. A6 permits use
  after full read-time validation. It now also accepts strictly
  inspected `StatePostFinal`, with its proved link accounting, exact
  expected ID/mode and final continuity check. It still refuses every
  unowned/conflicting state and returns detached validated bytes.
- `TestCorrectBindingsUnsupportedPublicationZeroWrite` failed because
  qualification could only occur inside mutation, after caller-created
  native locks. New read-only `receiptpub.Qualify(root, slot)` checks
  both existing ancestor chains before lock setup. Mutation still
  independently qualifies its held directories. No publication or
  filesystem policy is relaxed.
- `TestCorrectBindingsDiscardChangedProof` failed on `7420b53d` after a
  `prepared-dir-synced` crash followed by recipe drift: the old command
  required a passing new proof even to discard. The correction-only
  `ReadPreparedCorrection` helper now exposes detached, bounded, strictly
  owned stage bytes and identity observations so the caller can prove the
  old request independently. Tests cover the shared prepared journal/temp
  link, missing stage, tampered canonical inputs, wrong subject, read
  limits, repeated read-only inspection, lock-boundary drift and replacement
  or a final appearing before removal. No generic publisher mutation or
  exact-request validation was changed.

## C3 binding-only readers (OL-D123)

C3 implements ADR-024 A5's reader contract for `status`, `doctor` and
`feature deps` with supervisor decisions C3-1..C3-7. The exported entry is
`bindingcorrect.ReadCorrections(ReadOptions) Readout`
(`internal/bindingcorrect/reader.go`, model in `reader_view.go`). The
CLI helpers are in `internal/cli/correction_readers.go`. C3 makes no
`receiptpub` or `store` change.

### Decisions as implemented

- **C3-1, informational only.** Text readers add a separate block;
  status detail can follow it. `status --json` and `status --dag --json`
  add an omitempty per-feature `binding_correction`. `doctor --json`
  appends a top-level `binding_corrections` array after the report's
  existing members, keeping the prefix bytes. No check, severity,
  fixability, exit code, lifecycle or freshness value reads a receipt.
  `TestCorrectionReadersFailuresAreInformational` and
  `TestCorrectionReadersDoctorFixLeavesReceipts` pin this.
- **C3-2, barrier.** The readers keep their dispatch barrier. There is
  no reader exemption.
- **C3-3, zero writes and one snapshot.** There is no lock, scratch or
  proof. Subject, parent, slot and dependent observations go into one
  capture, rechecked once at the end. Any drift returns the whole read
  as `unstable` (`stale-plan`) for every candidate, with nothing reported
  from the read (`TestReaderDriftIsUnstable`). The snapshot includes
  negative slot observations. Recheck absence or the same empty directory
  even if there were no candidates; newly occupied features join the
  `unstable` result (`TestReaderNegativeSlotDrift`).
- **C3-4, binding-only.** `assess.bindingOnly` short-circuits evidence
  before history replay and proof. The judge order is: role, then
  receipt-internal agreement (`invalid`/`binding-malformed`), then
  P-owned bindings (`stale` with the binding name), then object
  availability (`unavailable`), then landing topology (`invalid`, or
  `unavailable`/`landing-absent`). Cited parent receipts are judged
  transitively with the same policy and memoised per
  `(slug, generation, cited ID)`. A cycle is `invalid`. A passing receipt
  is `proof-not-rechecked`, never `valid`.
- **C3-5, finals.** `reader.validate` is the only path to a final:
  `receiptpub.Inspect`, then `ValidateFinal` with mode 0644 and the
  cited ID, then an identity continuity check, then
  `recipereceipt.DecodeCorrectionAt(slug, generation, bytes)`.
- **C3-6, roles.** The selected generation's slot is `active` when the
  recorded manifest bytes still match. Every other slot is `audit-only`.
- **C3-7, invariance and budget.** Candidates are the feature directory
  names with a non-empty slot directory, found by a bounded existence
  probe per feature. A stable negative probe and recheck need no subject
  load or Git discovery. With no candidates the readers emit nothing.
  `crAdditive` proves each reader's output is the no-slot output plus
  only the annotation, with the same stderr and exit code. Existing
  golden tests are unchanged. One 64 MiB budget covers the invocation.
  Reserve each regular final's size by rooted metadata before `Inspect`
  reads any bytes, including on envelope, link, mode or ID refusal. Check
  the reservation against the inspected identity; the metadata never
  authorizes content. A refusal to reserve consumes no remaining bytes.
  Exceeding a bound, even on an audit slot, makes the affected feature
  `unavailable` with `limit-exceeded` without hiding the other projections
  (`TestReaderBudgetIsPerFeature`, `TestReaderMalformedFinalBudget`,
  `TestReaderReservesBeforeFinalInspection`,
  `TestReaderAuditLimitPreservesActiveDiagnosis`).

### OL-D125 reader repair

- The ordinary lane classifier runs over the bounded workspace snapshot,
  with no subject exemption. Pending evidence after clean dispatch or
  changed membership (including empty and absent lanes) invalidates the
  read. Static dispatch refusals are unchanged.
- Rooted final metadata (device/inode, mode, size, modification and change
  times) is bound before reservation. An oversized or unaffordable final
  gets only a metadata recheck; metadata never supplies bytes for decode.
- The selected entry must agree with the receipt's canonical patch path
  and digest. A raw file change alone stays `stale`. Ordinary parent rows
  check status ownership, base source when recorded and base/upper
  availability, not unrelated lifecycle changes.
- Each proposed `satisfied_by` must be a local commit reachable from the
  captured HEAD, including in cited receipts. Check both landing trees and
  follow only the manifest's literal `touched_paths` on each side. An
  absent name can represent an addition or deletion; a listed local
  object must resolve with its declared type. Gitlinks name external
  commits. No patch parsing, index, replay or recursive tree enumeration.
  Object bodies are hash-verified against the shared budget. Cap distinct
  object observations and ancestry pairs at 4096 each, and paths at 4096
  per entry and 4096 bytes each. The separate HEAD capture and recheck
  do not consume feature observation slots. Exceeding the observation
  cap while confirming ancestry is a feature-local `limit-exceeded`,
  not a history I/O error. At completion compare local unpeeled Git
  headers (including missing answers confirmed after ancestry failures)
  and repeat successful ancestry queries. A header alone can survive a
  truncated object. Reserve space for one additional hash-checked read
  per distinct admitted object at first charge, within the same 64 MiB.
  Recheck both loss and restoration of body readability; a stable failure
  stays unavailable. Never schedule a body recheck on a header-only or
  over-budget observation.
- `feature deps` uses the same recorded landing and proof-scope formatter
  as status. `TestCorrectionReadersProofNotRechecked` compares its text
  with the recorded JSON fields.

### Implementer choices, for review

- **Labels.** `audit-only` is the feature status when no slot belongs to
  the selected generation. A cited final that is absent is
  `stale`/`receipt`.
- **Landing.** A landing not reachable from HEAD is
  `unavailable`/`landing-absent`. A wrong parent, parent tree or base
  ancestry is `invalid`.
- **Manifest.** A mode-only change is `stale`/`manifest`. A byte change
  is `audit-only`.
- **Slot directory.** An empty slot directory means no correction. A
  non-slot name in it is an audit-only `invalid` entry. Non-canonical
  feature directory names are skipped.
- **Doctor.** Doctor annotates only when D2 ran. It enumerates feature
  directory names, so a feature whose status is unreadable is still
  covered.
- **Hosts.** Non-Linux/macOS hosts report `unavailable`/`workspace-unsafe`
  (OL-D114).
- **`remove`.**
  - It keeps its dependency gate. With the DAG enabled, a referenced
    parent is removable only with `--cascade`.
  - With the DAG disabled, removal leaves the child's receipt bytes and
    ID unchanged, and the child reads `stale` (`parent:<slug>`).
  - `store.RemoveFeature` uses `os.RemoveAll`, so removing an owner
    deletes its finals.
  - The workspace barrier runs before mutation and again after the
    prompt. It is a superset of the removal set.

### Carryovers

- **P3-6.** `LaneFinding` and `BarrierError` carry a typed `LaneKind`
  (`recipe-txn`, `binding-correction` or unknown). The kind is set where
  the walker classifies an entry, or where an I/O failure occurs.
  `laneReducer.refusalKind` names the reported finding's kind, or unknown
  when more than one lane is pending. `BarrierError.Error` switches on the
  kind only. Behaviour changes from the text heuristic: a feature named
  `binding-correction`, an unrecognized `binding-correction.*` entry, and
  multi-pending conflicts now get the generic advice.
  `TestBarrierAdviceIsTyped` fails with the heuristic restored.
- **P3-7.** `receiptslot.eachSlot` stops after `SlotScanLimit` (65,536)
  entries per slot directory. Beyond that it returns `ScanLimitError`,
  which surfaces as an unresolved protection refusal (exit 1).
  `TestCorrectionSlotScanBound` tests at the bound and at bound+1, with
  the tree unchanged. Removing the bound or making it off by one fails the
  test.
- **P3-11.** `TestCorrectionFinding`,
  `TestClassifyCorrectionLanesSubjectAdmission` and
  `TestCheckCorrectionLanesSubjectAdmission` exercise
  `ClassifyCorrectionLanes` subject admission and `correctionFinding`
  without the CLI. They fail under the review's M1 (subject skip
  disabled, in both `pending.go` and `lane_scan.go`) and M2 (a
  non-empty lane classified as an empty one) mutations.

### Residuals

- `tpatch status` and `tpatch doctor` still enumerate `.tpatch/features`
  without a bound. P3-7 bounds only the slot directory scan.
- A reader cannot tell an unreachable landing from one that was pruned.
  Both are `unavailable`.
- The doctor JSON splice depends on the report's encoder ending with
  `\n}\n`. If that shape changes, the splice fails closed with an error
  rather than emitting malformed JSON. `crAdditive` pins the shape.

## Risks and limits

- Every direct parent, of every dependency kind, must be proved.
- A disabled DAG with declared dependencies refuses.
- The recomputed generation ID uses the fields recorded in the entry.
- The landing patch identity is defined by this implementation.
- The engine has test-only `testHookReceipt` and `testHookBeforeRecheck`
  seams.
- C2b aligns the R1 empty-lane rule across the barrier; no empty lane is
  removed by name.
- Repair choices made by the implementer, for review: any removed row
  triggers the replacement closure; an `upstream_merged` closure member
  whose patch no longer reverse-applies at HEAD blocks; the captured-input recheck uses the bound
  config bytes plus a reopened history answer rather than isolating the
  proof from configuration; host-path failures are a separate
  host-compatibility finding while the historical proof still runs; the
  Linux `statx` call uses per-architecture syscall numbers, and an
  unlisted architecture reports birth time as unknown.

## Accepted amendment OL-D163: attribution suffix and corrected parents

**Design approved in OL-D163 and accepted in OL-D165.** Applies only to
`correct-bindings` and full rechecks of its evidence. It does not relax
ordinary record, verification, adoption, replacement closure or
historical capture rules. No new receipt kind or
authority for binding-only readers.

### Why these two changes belong together

At `07508376dc32` a separate attribution paragraph follows the Auto
landing metadata. The terminal-only rule prevents accepting prose as
evidence and avoids dependence on Git's configurable trailer parser.
OL-D161 showed that recognizing this precise suffix allows the parent
to pass independent replay. Telemetry still could not cite that correction:
the previous writer rejected recipe drift even with a final parent receipt.
ADR-024 A5 requires a full recheck, not trust in a prior success.

### One additional message form

Keep the native parser unchanged. At correction candidate enumeration
only, classify a second form. Git log `%B` is a discovery hint, never
the byte authority for this extension. For each potential extension,
confirm the reachable full OID, commit type and parents, then read the
complete raw commit object by OID using bounded length framing. Charge
its declared size before reading against the shared proof budget and
existing object cap. Require exact length, verified object identity and
the first header/message LF-LF delimiter. No recoding, NUL splitting,
or truncation. Fail closed on unavailable, malformed or inconsistent
framing. Do not drop a malformed candidate from the ambiguity check.

Inspect the entire original message for NUL, stray CR and record
separators (0x1e and 0x1f); reject any. Normalize CRLF to LF and
remove at most one final LF, rejecting another. Require a nonblank
first line and nonblank lines in every paragraph (spaces and tabs
alone do not count). Separate adjacent paragraphs by exactly one
zero-length line, including immediately before metadata. Require a
title paragraph, zero or more body paragraphs, then exactly these
last two paragraphs:

```text
Tpatch-Feature: <slug>
Tpatch-Patch-SHA: <patch>
Tpatch-Recipe-SHA: <recipe>
Tpatch-Base-Commit: <base>

Co-authored-by: <name> <<address>>
```

Here angle-bracketed variables are placeholders; the address alone is
surrounded by literal `<` and `>`. Require the existing canonical slug,
two lowercase 64-hex digests and the full lowercase commit OID for the
repository format. All separators and key case are literal. Name is
nonempty printable ASCII excluding angle brackets, with no leading or
trailing spaces. Address is one or more ASCII letters, digits or `._+-`,
one `@`, then dot-separated nonempty ASCII alphanumeric or hyphen labels
starting and ending alphanumerically. Attribution conveys no identity
authority. No folding, padding, extra fields or blank lines within this
suffix. Reject the extension if the preceding text contains `Tpatch-`
or `Co-authored-by` anywhere, ASCII case-insensitively.

Classify every candidate once, before applying the existing malformed
and ambiguity rules to the union. Never retry after a failed proof,
prefer one form over the other, or suppress another malformed candidate.
Keep the commit OID as evidence; neither rewrite history nor manufacture
an extra landing. Use the same correction-only recognition on recheck.

### Child authority is derived, never copied

1. Keep direct-parent native proof mandatory. Only when the selected
   parent's recorded recipe differs from the live one may a child
   correction use a final correction for that exact slug and generation.
   No implicit correction, receipt search, missing generation, alternate
   generation, changed patch or adoption is eligible.
   In this first scope the cited correction may change only the recipe
   digest: both old and live digests must be present, valid and
   different. Absent-to-present is not eligible. No graph-context or
   substitution change is allowed on a cited subject.

   For each cited subject independently compare its historical
   dependency multiset with its proved effective outgoing multiset.
   Compare `(slug, kind, satisfied_by, satisfied_patch_id,
   parent_generation, parent_patch_sha256, parent_recipe_sha256)` for
   all kinds, preserving multiplicity and existing duplicate refusals.
   Project missing optional values to their native zero values. Use
   the proved effective recipe, not a stale ancestor manifest digest.
   Receipt IDs, landing details and file identities are proof inputs,
   not row fields. Any row difference disqualifies the cited subject.
   This restriction does not apply to the root correction itself.

   Example: root A may update its row for B. If B cites C, B must
   already record C's effective digest and all other effective fields.
   If B recorded C-old and proposes C-new, refuse B as a citation
   even when its edge names match. In a diamond A→B→C and A→D→C
   (B and D each cite C), both intermediates must independently pass
   that equality; sharing C's completed proof cannot excuse either.
2. Under one captured HEAD, inventory and configuration, inspect each
   exact slot and transaction lane using the existing safe readers.
   Require an active canonical final (0644), full recomputed `ir_` ID,
   and no pending or conflicting work. An empty lane is not evidence.
   Missing evidence still requires parent correction. Unavailable,
   stale, invalid, unstable, audit-only or ambiguous evidence blocks
   with the parent slug and specific cause. Never authorize from
   `proof-not-rechecked`.
3. Independently reconstruct the parent's correction from its original
   generation and current inputs, not from receipt assertions. Recompute
   ownership, manifest and entry IDs, source fields, graph and all direct
   parents, unique landing and ancestry, forward/reverse patch proof,
   stable ID, recipe gates and all postimages. Apply existing closure,
   Rule 6 and statement checks. Require exact canonical final bytes and
   ID from that reconstruction. Do not short-circuit on an existing
   final. Dependent-only changes refresh impact and plan, not receipt
   identity. No parent publication, cleanup or nested CLI invocation.
4. Apply the same rule transitively. Detect an active-path cycle before
   memoizing completed proofs by `(slug, generation, full receipt ID)`
   within this snapshot only. Reject inconsistent repeated identities.
   Charge all members to one existing 64 MiB assessment allowance and
   count distinct participants against the existing closure bound.
   No per-node budget resets or new input limits.
5. Keep the child's historical rows unchanged. In its proposed binding
   use the independently proved effective recipe digest and cite the
   full parent receipt ID in the existing parent evidence. Preserve
   generation and patch identity. Show old/new values, cited IDs and
   affected dependents in preview. Bind parent finals in the plan;
   keep transaction lanes as separate stability barriers, not plan
   inputs. No citation for a native undrifted
   parent. Old receipts and native-only plan vectors remain unchanged.
6. Include every consulted final and lane in stability and publication
   checks. Repeat full assessment under the existing feature-then-global
   lock order after workspace admission, without acquiring nested parent locks. Before installing,
   recheck captured identities, bytes, modes, HEAD, graph, configuration,
   lanes and reviewed plan. Drift prevents publication. Recovery and
   repeat acceptance require the same proof; no stale plan authorizes
   a write. Preserve P-owned post-final cleanup and the existing
   distinction between owned-stage discard and missing-stage reconstruction.

### Acceptance evidence required before shipping

Exercise LF/CRLF and native parity; a raw valid suffix followed by
NUL and hidden prose, stray CR, extra final LF, blank title,
missing/extra boundary lines, title/body decoys, duplicate,
empty, reordered, malformed or folded keys, extra attribution/prose,
mixed-form ambiguity and repository trailer configuration. Prove a
parent-first chain and a shared ancestor, with negative controls for
wrong ID, stale generation, changed recipe, changed outgoing edge,
invalid replay despite matching bindings, pending lanes, cycles,
budget exhaustion and drift between preview and installation.
Rehearse Auto then telemetry at `cf9ef8999b` and `df3383e475` on
independent disposable copies. Record Auto's historical versus
effective Fusion row on each; a known receipt ID is not an exemption.
Compare original manifests, product
bytes/modes, cited IDs, affected dependents, repeat no-op and reader
results. Preserve scanner's existing receipt vector. None of this
establishes authority for the separate inbox replacement case.
