# Changelog

All notable changes to tpatch are recorded here.

**Pending review (WD-3, #17, not released).** `land` and recovery
use writable Windows handles for index and journal flushes. A failed
first journal flush after rename stops the commit and preserves the
retained index. Cleanup checks journal removal before deleting that
index. Both paths recheck staging evidence, lock ownership and the
live index before replacement. Recovery recognizes the actual
published permissions. Lock and flush errors are reported. Before
journal installation, abort leaves unverified scratch for inspection.

**Pending review (OL-D295, not released).** `land --no-record` now
refuses stale patch, recipe and direct prerequisite or supersession
evidence before starting a new landing. Intact staged retries and
legacy captures without generation history remain supported. Retries
restage current files and are stricter than ordinary land. Git conversions
that change checked evidence block commit. A committed mismatch is
reported without rewinding HEAD. This does not verify worktree effects.

**Pending review (OL-D286, not released).** Record, embedded land,
refresh and fixup now check the original dependency list and recorded
parent identities before writing a new capture. Missing history remains
unknown. Invalid hard or supersedes evidence blocks the append; soft
edges retain ordering and provenance. Later parent edits and legacy IDs
that no longer recompute do not block capture.

**Pending review (OL-D278, not released).** Native verification retains
the latest failed check IDs and failure stage without diagnostic text.
Freshness now detects dependency, generation and artifact drift. Older
passes need a new verification before they can display as fresh.

## v0.24.0 — 2026-12-15 — recipe identity checks and same-byte binding corrections

### Recipe assessment and ownership (#19)

- Standalone `assess-effects` plans can diagnose history budget refusals
  with `--max-total-mib`. Diagnostic output cannot replace a normal plan.
- `--allow-unverified-supersedes` probes exact absent predecessor manifests
  in those diagnostics only. It always refuses and grants no ownership.

- Identify the landing history phase that encountered a limit during
  effect assessment without changing proof limits or refusal codes.
- Restore manual recipes with multiple ordered replacements on the same
  file (#47). Coverage stays incomplete; with that coverage, explicit apply
  checks each search for a unique match before writing. Apply refuses
  repeated identical edits and checks for aliases, including case variants
  of paths the recipe would create.

- Read-only landing assessment now recognizes optional native feature
  records without requiring them or treating them as product changes.
  Standalone manifest lookup failures identify the role and commit read.

- Read-only `assess-effects` and `compare-decision` can opt into larger
  files with `--max-file-mib` (8 to 16, default 8). The total stays 64 MiB.

- `tpatch recipe assess <slug> --manual` checks a manual recipe at HEAD.
  `tpatch recipe adopt <slug>` checks only the recorded apply base. Both
  are read-only (`--json` optional). They publish no recipe receipt.
  Eligibility is not replay permission. The existing `implement --manual`
  checkpoint stays on every platform. Typed receipt verification (P4),
  recipe publication and recovery mutation (slice 3), and native Windows
  qualification remain outstanding.
- Recipe consumers (`implement`, `cycle`, recipe-based `apply`,
  `reconcile` and `verify`) refuse missing, ambiguous or foreign recipe
  owners (`owner-mismatch`, exit 2). Reconcile checks the effective batch,
  including planner-added hard parents, before writes. Verify checks the
  participating closure and stores no owner-refused run. An **unrelated**
  recipe missing its `feature` owner can now trigger an
  `inventory-unreadable` advisory: it is excluded from later-touch ordering.
- Pending or unrecognized receipt lanes block ordinary commands workspace-wide.
  `tpatch recipe recover <slug> --inspect` reports names, metadata and
  barrier state; it neither decodes journals nor repairs anything. Ordinary writers
  protect receipt slots and aliases. In `reconcile --resolve`, a resolver
  or pre-write accept barrier/slot refusal stops the run, preserving the
  shadow and earlier results. After resolved files are written, such an
  accept refusal or a coverage publication failure keeps the shadow,
  records a blocked result where possible and lets later features continue.
  The run still returns the error; a refused status write leaves no shadow pointer.

### Read-only effect assessment

- `tpatch verify` explains why a child that passes through its own
  descendant cannot pass the nested E6 check for its parent.
- `tpatch feature patch assess-effects --json` reads a canonical request
  from stdin at a fixed commit. Plan checks, supply external observations
  and check prospective child evidence separately. Either unknowns or
  contradictions refuse the stage. The command does not run tests, change
  bindings or confer approval. See [the example](docs/dependencies.md#assess-effects-at-a-fixed-commit).
- `tpatch feature patch compare-decision --json` compares two reviews, a
  decision and the final binding check against an independently supplied
  commit, decision SHA256 and byte count. A match establishes byte consistency,
  not approval. See [inputs and flags](docs/dependencies.md#compare-a-binding-decision).

### Same-byte binding corrections (#29)

- `tpatch feature patch correct-bindings <slug> [--json]` gives a read-only
  preview of live recipe and dependency bindings for an **unchanged** canonical
  patch. It checks the landing, patch, recipe and parents, distinguishes
  the first inconsistent edge from a child patch failure, and reports
  blockers, affected dependents and the eligible plan ID. Substituting a
  hard prerequisite requires a reviewed statement. The command never
  edits the graph, rewrites history or fixes changed patch bytes.
- `--accept <plan-id>` publishes a per-generation receipt after fresh full
  proof. A prepared journal with no final can resume only with the original
  reviewed plan, identical inputs and fresh proof. An installed journal
  with no final is a conflict. Only `accepted` with `installed` means new
  acceptance. A clean identical rerun is read-only. After `cleanup-incomplete`
  (nonzero), inspect again: `--accept` with `publication.cleanup_plan_id`
  can only finish cleanup. No final is overwritten or rolled back.
- Preserve evidence first; there is no automatic backup. With no final,
  `--discard-prepared <original-plan-id>` can clear only proved-owned
  prepared work, even after input drift. A missing stage requires exact
  reconstruction. Discard grants no eligibility or acceptance. Preserve
  conflicts and unjournaled residue for investigation; never delete a lane
  by name or automate acceptance or discard.
- `status`, `doctor` (D2) and `feature deps <slug>` show **prospective
  diagnostics only**. `proof-not-rechecked` means the bindings match, not
  that proof ran again. Corrections confer no authority and change no
  `verify` verdict, anchor, V10, E4 or exit code.

Recipe and correction assessments require Linux or macOS. Windows cannot
assess or publish.
Correction writes additionally require Linux ext4 or local macOS APFS,
with no fallback. Read-only guarantees exclude kernel atime updates on reads.

### Unchanged safeguards

Recipe coverage is necessary, not sufficient, for future replay eligibility; it is not cross-base safety.
A warn/exit0 coverage row is not eligibility and never grants replay permission.

**Editor failures:** `tpatch edit` returns a non-zero exit when the editor
process fails, even if coverage publication succeeds. It still inspects
bound-artifact changes and attempts coverage publication for changed canonical
recipe/patch bytes before returning the editor error. A non-zero exit does not
imply that saved edits were rolled back. An editor-only failure normally
returns tpatch exit 1, not the editor's exact exit code.

## v0.23.1 — 2026-12-11 — historical-closure options for a human-requested investigation

### Added

- `tpatch verify` has six flags for investigating a historical-closure
  refusal. `--closure-walk-limit`, `--closure-footprint-limit`,
  `--closure-touching-limit` and `--closure-explaining-paths-limit` set
  the bounds for one run. Each takes a plain decimal integer starting at
  1; the ceilings are 65,536, 4,096, 256 and 4,096 respectively, and the
  defaults stay 1,024, 512, 32 and 512. `--closure-start <member>=<commit>`
  starts the walk at a chosen exact landing of that member, given as a
  full lowercase object ID. `--closure-allow-upstream-merged` lets a
  feature retired as `upstream_merged` explain history. There is no
  configuration key or environment variable. A malformed value, a
  repeated limit or boolean, or naming the same start member twice is a
  flag error (exit 1) before verify opens the store or runs Git.
- An option run (any closure flag given, even with its default value)
  **requires `--no-write`** and stores nothing; without it verify exits 2.
  Using `--closure-start` with `--all`, or naming an unknown start
  member, also exits 2.
- Option runs report `tpatch verify --json` schema **1.5** with a
  `closure_options` object holding all six effective values, and the human
  report prints a `closure options: …` line. With `--all` the aggregate is
  schema **1.1** with its own `closure_options`. A refusal for exceeding
  an explicitly set limit names the flag that set it.
- A start that is not one of the member's exact landings refuses with the
  new token `walk-start-ineligible`; a start off the first-parent chain to
  the anchor refuses with `walk-start-not-reached`. The walk still proves
  every first-parent commit from the chosen start to the anchor. Each
  explanation using that start records `default_start_commit`, where the
  default walk would have stopped.
- An `upstream_merged` feature admitted by
  `--closure-allow-upstream-merged` must have a consistent retirement
  record and pass every other check, including the byte-for-byte proof of
  its recorded patch. The report adds one `warn` advisory,
  `explained-by-upstream-merged-landing`, per such explanation. A feature
  removed after retirement (`tpatch reconcile --auto-drop-merged`,
  `tpatch remove` or cascade removal) still cannot explain history.

### Unchanged safeguards

Without closure flags, verify output (schema 1.4, aggregate 1.0), exit
codes and stored verdicts are byte-identical to v0.23.0. No option skips
history or turns a refusal into a pass without the full proof. This is
ADR-013 Amendment 6 (D58–D65), a GH #25 follow-up.

Recipe coverage is necessary, not sufficient, for future replay eligibility; it is not cross-base safety.
A warn/exit0 coverage row is not eligibility and never grants replay permission.

**Editor failures:** `tpatch edit` returns a non-zero exit when the editor
process fails, even if coverage publication succeeds. It still inspects
bound-artifact changes and attempts coverage publication for changed canonical
recipe/patch bytes before returning the editor error. A non-zero exit does not
imply that saved edits were rolled back. An editor-only failure normally
returns tpatch exit 1, not the editor's exact exit code.

## v0.23.0 — 2026-12-08 — historical closure explains parent drift through recorded landings

### Added

- When `tpatch verify` checks a landed feature, the patch of a hard
  parent, or of another hard member of its closure, can be missing at the historical baseline because later landings
  changed the same paths. Verify can now explain that drift if **every
  first-parent commit that changed those paths** since the parent's
  exact landing is itself an exact, recorded landing, its patch
  reproduces that change, and the result matches the baseline. The
  target's own checks must still pass. An unrecorded edit, a merge in
  the range, or incomplete evidence keeps the `parent-landing-drift`
  failure; the remediation explains why. The proof also refuses, among
  other cases, when a dependency path is not ASCII, a Git repository
  variable is inherited, the range contains a rename or mode change,
  the clone is too shallow, or the walk exceeds 1,024 commits. This is
  GH #25 slice A3, not support for arbitrary stacks or merge histories.
- `tpatch verify --json` reports schema **1.4**. When verify relies on
  this proof it includes `closure_explanations` and a warning,
  `explained-by-recorded-landings`, naming the member and the explaining
  landings. The member was **not replayed**, and the explanation does not
  verify the member or the explaining features. If a descendant's own
  verify relied on the proof, its explanation stays on that descendant's
  overlap entry. If the run detects that the supporting repository
  context changed, it withdraws the result rather than reporting a pass.

### Fixed

- Overlap replay now passes literal path bytes to Git for its index
  comparison and included patch application. Previously, a decomposed
  Unicode path on macOS could be confused with its composed twin, or an
  invalid UTF-8 byte in an include could cause a hunk to be skipped.
  This fixes **false passes** (a change to an included path was missed)
  and **false failures** (only the out-of-scope twin changed). On Windows,
  if a path argument cannot reach Git byte-for-byte, verify reports
  that it could not verify the comparison or replay; it does not treat
  a lossy match as equality. This fix applies to overlap replay;
  historical closure still refuses every non-ASCII dependency path.

### Unchanged safeguards

Recipe coverage is necessary, not sufficient, for future replay eligibility; it is not cross-base safety.
A warn/exit0 coverage row is not eligibility and never grants replay permission.

**Editor failures:** `tpatch edit` returns a non-zero exit when the editor
process fails, even if coverage publication succeeds. It still inspects
bound-artifact changes and attempts coverage publication for changed canonical
recipe/patch bytes before returning the editor error. A non-zero exit does not
imply that saved edits were rolled back. An editor-only failure normally
returns tpatch exit 1, not the editor's exact exit code.

## v0.22.0 — 2026-11-13 — remediation says when verifying the parent cannot help

### Changed

- **Landed-mode remediation says when verifying the parent cannot help
  (GH #26, slice N2).** When `tpatch verify` checks a landed feature and
  closure arbitration blocks at `parent-landing-drift` because a hard
  parent's canonical patch is not present at the verification baseline,
  it now asks whether any exact landing of that parent is in the history
  of that baseline, the parent of the target's replay anchor. An exact
  landing is a landing commit whose patch, recipe and base-commit
  trailers all match the parent's recorded snapshot. If none is, the old
  advice to verify the parent first (R14) cannot clear the block, so the
  remediation is the new R14b: it
  names the parent's landing and the target's replay anchor, and
  recommends genuinely unapplying the target, re-applying it on the
  parent's current landing, then recording and landing it again. See
  ADR-013 Amendment 4 D42.
- When verify cannot tell, the remediation is R14b's undetermined form:
  no ancestry query answers "yes", and either a query failed, no exact
  landing of the parent is known, or Git answered "not an ancestor" in a
  shallow clone. It names the reason and recommends restoring the
  repository's history before running `tpatch verify` again (D43). The
  answer does not depend on which landing the evidence reports or on the
  order the landings are found.
- The verdict, exit code and `failed_at` are unchanged. Forward mode keeps
  R14 and asks no ancestry question. The `tpatch verify --json` report
  keeps `schema_version` 1.3.

### Documentation

- 52 citations of `internal/workflow/verify_anchored.go` in ADR-013,
  ADR-036 and four PRDs pointed at lines that had moved; they now point at
  the code they describe. Citations pinned to a past commit, or whose
  historical-versus-current scope is unclear, are unchanged.

### Known limits

- N2 changes advice, not verdicts: a feature blocked at
  `parent-landing-drift` because its hard parent's canonical patch is
  absent at its verification baseline stays blocked; only the
  remediation it receives changes.

GH #25 slices A2, A3, B and C3 are not part of this release; merge
topologies stay red.

### Unchanged safeguards

Recipe coverage is necessary, not sufficient, for future replay eligibility; it is not cross-base safety.
A warn/exit0 coverage row is not eligibility and never grants replay permission.

**Editor failures:** `tpatch edit` returns a non-zero exit when the editor
process fails, even if coverage publication succeeds. It still inspects
bound-artifact changes and attempts coverage publication for changed canonical
recipe/patch bytes before returning the editor error. A non-zero exit does not
imply that saved edits were rolled back. An editor-only failure normally
returns tpatch exit 1, not the editor's exact exit code.

## v0.21.0 — 2026-11-11 — historical anchor prefers the newest exact attestation

### Changed

- **The historical anchor prefers the newest exact attestation (GH #26,
  slice N1).** When several landing commits qualify as a landed feature's
  historical replay anchor, `tpatch verify` now looks first at the
  qualifiers that are exact attestations of the feature: commits whose
  patch, recipe and base-commit trailers all match the recorded snapshot,
  the same test landing evidence already uses. If there is one or more, it
  selects the newest of them; otherwise it keeps the oldest qualifier, as
  before. A feature re-landed with identical trailers on a newer base is
  therefore anchored at the newest of those landings that qualifies, rather
  than the first. A later
  qualifier that is not an exact attestation never displaces one. Closure
  members and V10's member baselines follow the same rule. See ADR-013
  Amendment 4 (D40, D41, D44).
- Candidate collection, qualification and the identity comparison are
  unchanged: non-equivalent qualifiers still fail, and a probe that cannot
  run still aborts anchor resolution. No Git call was added, and the
  `tpatch verify --json` report keeps `schema_version` 1.3.

### Development

- `make wave-close-check`: `[3/8]` passes when `HEAD` is contained in
  `origin/main`, so a later push to `main` no longer fails a gate that is
  validating an already-pushed commit. `HEAD` ahead of or diverged from
  `origin/main`, an undetermined ancestry answer and a failed fetch still
  fail.
- CI: the hosted inner time limits of observer categories AM–AO and AP–AQ
  are doubled, keeping the 4-minute outer margin.
- The S7 CI-partition guard stops at nested Go modules, as `go test ./...`
  does, so a private module kept under an ignored directory no longer fails
  it locally.

### Known limits

- GH #26 stays open. On its t3code reproduction every verdict is
  unchanged: the four blocked roots still exit 2 at
  `parent-landing-drift`, because their closure member's only exact
  attestation is outside their anchors' history. Clearer remediation for
  that case is slice N2 (ADR-013 Amendment 4 D42, D43), not in this
  release.

GH #25 slices A2, A3, B and C3 are not part of this release; merge
topologies stay red.

### Unchanged safeguards

Recipe coverage is necessary, not sufficient, for future replay eligibility; it is not cross-base safety.
A warn/exit0 coverage row is not eligibility and never grants replay permission.

**Editor failures:** `tpatch edit` returns a non-zero exit when the editor
process fails, even if coverage publication succeeds. It still inspects
bound-artifact changes and attempts coverage publication for changed canonical
recipe/patch bytes before returning the editor error. A non-zero exit does not
imply that saved edits were rolled back. An editor-only failure normally
returns tpatch exit 1, not the editor's exact exit code.

## v0.20.0 — 2026-11-06 — single-child explanation passes the current anchor

### Added

- **A recorded child can pass its parent's current anchor (GH #25, slice
  A1).** When a landed feature's anchor-C check blocks only because its one
  direct `hard` child rewrote its lines, `tpatch verify` now passes V8's
  current half with `anchor_results.current: explained-by-descendant`,
  clears `failed_at`, sets `overlap_assessment.verdict_effect` to
  `current-anchor-passed` and adds a `warn` advisory
  `explained-by-descendant` that names the child and says not to re-land or
  reconcile the feature. The run can exit 0 and the persisted record passes.
- The promotion needs all of: a `recorded-descendant-evolution` assessment
  with exactly one descendant that declares a direct `hard` edge; `exact`
  landing evidence for the feature; a passing historical half; the child's
  own same-run current anchor `materialized-clean`; no merge commit between
  the feature's landing commit and `HEAD` (a Git error refuses); no
  inventory or `HEAD` change during the run; and no other failing `block`
  check. Otherwise the run stays red and the V8 remediation says which
  condition failed. See ADR-013 Amendment 3 (D28–D37).
- The `--json` report is `schema_version` 1.3, an additive superset of 1.2.

### Fixed

- `tpatch verify` reads one `HEAD` for the whole run: V4's dependency
  validation, V5's `satisfied_by` reachability and the landing-evidence
  trailer enumeration now use the commit captured when the run starts, so
  a `HEAD` that moves and comes back during a run can no longer mix two
  commits.
- `tpatch verify --all`: when one feature's closure arbitration failed
  fast, its member advisories and baselines were left on the run and
  reported again for the next feature. They are now cleared on both paths.
- `tpatch verify --all`: a feature whose checks passed but whose verify
  record could not be written was counted as passed and the write error
  was dropped. It is now an `error` entry, as single-feature verify's exit
  2 already was.
- Test fixture: the AC-L68/AC-L69 partial-clone tests stop the real
  `git-daemon`; earlier runs left two daemons listening per run.
- Development: `make release-check RELEASE=vX.Y.Z GATED=<sha>` checks a
  release candidate before tagging; the CHANGELOG section and the
  release-guard pin land in gated source.

### Planning only

- ADR-013 Amendment 4 (GH #26, attestation-preferred historical anchor) is
  drafted and PROPOSED; no implementation is authorized. The operator's
  answers for GH #26 and GH #24 are recorded in their PRDs.

GH #25 slices A2 (chains and several descendants), A3, B (consolidation) and
C3 are not part of this release; merge topologies stay red.

### Unchanged safeguards

Recipe coverage is necessary, not sufficient, for future replay eligibility; it is not cross-base safety.
A warn/exit0 coverage row is not eligibility and never grants replay permission.

**Editor failures:** `tpatch edit` returns a non-zero exit when the editor
process fails, even if coverage publication succeeds. It still inspects
bound-artifact changes and attempts coverage publication for changed canonical
recipe/patch bytes before returning the editor error. A non-zero exit does not
imply that saved edits were rolled back. An editor-only failure normally
returns tpatch exit 1, not the editor's exact exit code.

## v0.19.0 — 2026-11-06 — overlap assessment for blocked landed features

### Added

- **Read-only overlap assessment in `tpatch verify` (GH #25, slices C1–C2).**
  When a landed feature's anchor-C check blocks because another landed
  feature changed the same content, `verify --json` adds an explanation-only
  `overlap_assessment`. The report is now `schema_version` 1.2, an additive
  superset of 1.1. The assessment's `class` is `recorded-descendant-evolution`,
  `unexplained-content-loss`, `invalid-or-missing-evidence` or
  `context-only-drift`; an ineligible descendant names its `failed_rule`, and
  a Git step that could not run is named by `failed_step`.
- The assessment never changes the verdict, the exit code, `failed_at`, any
  check's pass/skip state, the advisories or `status.json`. Only the V8
  remediation text changes: for `recorded-descendant-evolution` it names the
  descendants and warns not to re-land or reconcile the feature, and for
  `invalid-or-missing-evidence` it says what to verify, repair or re-run
  first. The human report adds one `~ overlap assessment:` line after the
  advisories.
- It reads only the run's captured artifact bytes and captured `HEAD` commit
  in an isolated index, and is omitted when the feature inventory or `HEAD`
  changes during the run. See ADR-013 Amendment 2 (D20–D27).

### Changed

- Every Git probe `tpatch verify` runs now receives a staged copy of the
  captured patch bytes instead of the artifact file, so a live edit never
  enters a Git probe or a memoized probe result. An edit that is detected
  still marks the snapshot unstable and fails verification, as before.
  Output is unchanged for an artifact that is stable during the run.
- Development: `make wave-close-check` treats an empty
  `WAVE_CLOSE_TEST_LANES` as serial, like `0`; `2` selects lanes, and any
  other value still fails closed.

### Planning only

- Planning PRDs for GH #26 (historical-anchor selection after a genuine
  re-landing) and GH #24 (widening the coverage-complete operation domain).
  Neither authorizes implementation.

GH #25 options A (ordered-stack verify), B (consolidation) and C3
(member-level explanation, folded into GH #26) are not part of this release;
no verdict turns green because of the assessment.

### Unchanged safeguards

Recipe coverage is necessary, not sufficient, for future replay eligibility; it is not cross-base safety.
A warn/exit0 coverage row is not eligibility and never grants replay permission.

**Editor failures:** `tpatch edit` returns a non-zero exit when the editor
process fails, even if coverage publication succeeds. It still inspects
bound-artifact changes and attempts coverage publication for changed canonical
recipe/patch bytes before returning the editor error. A non-zero exit does not
imply that saved edits were rolled back. An editor-only failure normally
returns tpatch exit 1, not the editor's exact exit code.

## v0.18.0 — 2026-11-04 — reviewed operation replay candidates

### Added

- **Opt-in operation replay for reconcile (GH #13).** Set
  `operation_candidate_enabled: true` in `.tpatch/config.yaml` (not
  `tpatch config set`). Default-off behavior is preserved. Complete paired
  recipe coverage and capture evidence are independently reconstructed against
  immutable commits; stored completeness, confidence, labels and hashes do not
  authorize replay or retirement.
- Bounded, deletion-aware insertion alignment and safe regular-file creation,
  with whole-effect validation and no-write idempotency checks. Intentional
  upstream deletions stay deleted. Ambiguous, unsupported or unsafe effects
  withhold the whole candidate and retain the existing fallback. Phase 2
  remains offline and cannot preempt a provider answer or clean phase-4 reapply.
  All-present confirmation requires the new invocation-local CG1-CG7 proof.
- Deterministic isolated candidates with separate immutable audit metadata,
  review diffs and lifecycle state. New reconcile terminal flags:
  `--candidate-diff`, `--accept-candidate`, `--reject-candidate`,
  `--clear-candidate-rejections`, and `--resume-candidate-recovery`, each taking
  one slug. Explicit review/acceptance stays separate from resolver-shadow
  acceptance. Reconcile review distinguishes verdict-bearing phase observations
  from supporting evidence and the final outcome.
- Journaled, rollback-capable acceptance with continuous feature/global locks,
  fresh authority derivation, configured tests and exact bytes/native-mode/absence
  CAS rechecked immediately before live writes. Upstream ancestry, not HEAD
  equality, is required. Recovery is explicit and commit-marker-driven:
  uncommitted transactions restore snapshots; committed ones finish cleanup.
  No live index, refs, reflogs or Git history are rewritten.
- Successful acceptance publishes the complete upstream-to-result residual
  patch, regenerated recipe, provenance, generation and E-then-C pair through
  the existing P3 publisher, rebinding the applied base without restoring absorbed
  effects. Candidate-only identical-patch generations can append when normalized
  base/recipe/capture/upper bindings differ; matching bindings remain no-op.
  Ordinary producers and resolver recipe-preservation behavior are unchanged.
- Public SPEC and all six embedded skills now describe the shipped contract,
  with exact-region PRD/ADR parity guards and frozen adjacent-argument
  downstream soak coverage.

This is not generic history replay, automatic conflict acceptance, coverage
repair, filesystem-wide atomicity or cross-host exclusion. Broader operation
coverage remains GH #24 work. Native Windows candidate support does not resolve
the separate known-red full-suite debt under GH #17. This source release adds
no binary packaging infrastructure.

### Unchanged safeguards

Recipe coverage is necessary, not sufficient, for future replay eligibility; it is not cross-base safety.
A warn/exit0 coverage row is not eligibility and never grants replay permission.

**Editor failures:** `tpatch edit` returns a non-zero exit when the editor
process fails, even if coverage publication succeeds. It still inspects
bound-artifact changes and attempts coverage publication for changed canonical
recipe/patch bytes before returning the editor error. A non-zero exit does not
imply that saved edits were rolled back. An editor-only failure normally
returns tpatch exit 1, not the editor's exact exit code.

## v0.17.0 — 2026-09-20 — recipe generation authority

### Added

- Deterministic recipe coverage and independent capture-event evidence for
  all seven governed producers: record (including embedded land), feature
  patch refresh/fixup checkpoints, reconcile accept/auto-accept, cycle's
  patch step, apply done except canonical reapply, implement/manual
  checkpoint, and canonical recipe/patch edits. The final publication order
  is atomic `recipe-capture-event.json` then atomic `recipe-coverage.json`,
  not a cross-file transaction. Publication failures are surfaced.
- Explicit complete/incomplete status and exact reasons. Complete v1 covers
  only preimage-bearing `write-file` operations, including explicit-empty
  creations, subject to all ten predicates. Unsupported effects withhold
  partial generation. D16 requires freshly derived full canonical-byte
  equality; labels and historical provenance cannot substitute. Differing
  manual/provider recipes remain preserved unless complete regeneration is
  explicitly authorized. P2 formatting-only mismatch does not invent
  semantic rewrite reasons.
- Verify's `recipe_generation_coverage` row and read-only, warning-only
  doctor D10, including under `--fix`. Present malformed/stale bindings block
  verify; valid incomplete, stale-marker and missing-coverage rows warn.
  Legacy cohorts stay verify-green absent other failures. Regeneration
  suggestions require a truthful read-only plan of the actual command.
  Ordinary recipe execution refuses bound missing/undecodable recipes with
  `recipe-generation-incomplete` (exit 2), while decodable incomplete recipes
  retain explicit execution with a warning and existing safety gates.

### Corrected

- **Editor failure exit status:** `tpatch edit` now returns a non-zero exit
  when the editor process fails, even if coverage publication succeeds.
  It still inspects bound-artifact changes and attempts coverage publication
  for changed canonical recipe/patch bytes before returning the editor error.
  A non-zero exit does not imply that saved edits were rolled back.
  An editor-only failure normally returns tpatch exit 1, not the editor's
  exact exit code. Editor-process failures are no longer silently treated
  as command success.

- Exact-postimage no-write success respects the ordered recipe prefix and
  rechecks bytes/containment at use; equality alone supplies no new write
  permission. Existing preimage, path and supersession policy remains.
  This is not a whole-worktree transaction or concurrent-mutation rollback.

Recipe coverage is necessary, not sufficient, for future replay eligibility; it is not cross-base safety.
A warn/exit0 coverage row is not eligibility and never grants replay permission.
Capture-event evidence is unkeyed consistency, not authentication or history;
readers reconstruct the proof, and C absence remains legacy even with E
present. Landing/attestation is independent. GH #13 replay consumption and
GH #24 operation-domain widening remain future, separate work; this does
not add replay anchors or change the recipe schema.

## v0.16.0 — 2026-08-31 — prepare intent bundles and archive retention

### Added

- **Intent-bundle preparation and bounded byte recovery ([GH #16](https://github.com/tesseracode/tesserapatch/issues/16), GH #23).**
  `tpatch prepare` now supports default missing-only generation, strict
  whole-bundle `--manual` adoption, provider-required `--regenerate` with
  explicit `--allow-heuristic`, transaction-evidence
  `--abandon-transaction`, and the unchanged read-only `--check`.
  The local flag surface also adds `--dry-run`, `--timeout`,
  `--timeout-phase`, `--no-retry`, and `--yes`, with exact
  mutual-exclusion/presence rules. `--dry-run` is plan-only; mutating modes are
  Linux/macOS-only after the root-inode denylist and real flock, and use a
  held-root workspace authority. The seven-code exit table retires code 4
  rather than reusing it.

  Regeneration retains eligible prior bytes under the content-addressed
  `artifacts/intent-archive/`. New
  `tpatch feature intent-archive list|purge` commands inspect and bound that
  retention. The archive is byte recovery while retained, not semantic
  certification, authorship/provenance, or general history/undo; deleting
  committed blobs does not rewrite Git history. `land` stages archive files,
  `doctor` reports persistent archive/transaction evidence without probing the
  workspace lock. `FEATURES.md` remains a derived best-effort refresh outside
  the prepare publication set: refresh failure is a prepare advisory, and
  `status.json` stays authoritative.

  Prepare persists no raw retry attempt, transcript, prompt, or source-body
  sink; retry metadata is redacted or hashed. Human progress is routed to
  stderr. Extracting the pure analyze/define/explore generators does not change
  those phase commands or `cycle`. Ordinary mutating prepare modes run the
  Git local-lane privacy gate; Git-established non-worktrees proceed with an
  advisory, while `--abandon-transaction` and archive list/purge are Git-free
  exemptions. `doctor` adds evidence-only D9 with zero writes and never opens
  or flocks the workspace root; no diagnostic claims to identify a lock holder
  or prove the authority free.

  Pending prepare-journal recovery is terminal: it reports recovery and the
  sanitized rerun command, then stops. Pending archive-purge evidence makes
  prepare refuse with the confirmed purge repair; that purge invocation
  finalizes recovery and likewise stops so the operator reruns the selector.

  A `feature intent-archive purge` selector that names nothing is reported as
  `archive-selector-invalid` and never as archive corruption. That public code
  covers exactly two populations: a well-formed lowercase 64-hex `--blob` hash
  the archive index carries no reference to, and a well-formed `--generation`
  id it records no generation for. Both exit 3, in preview and confirmed form
  alike, without writing anything. Selector grammar is unchanged and stays
  outside the refusal catalog: a missing or repeated scope family, and a
  `--blob`/`--generation` value that is not a full lowercase SHA-256, remain
  usage errors that exit 1 before any archive is read, print no report and
  never echo the rejected value. The refusal says which selector matched
  nothing and points at `tpatch feature intent-archive list <slug>` from the
  workspace root; it makes no claim about archive bytes, asks for no
  preservation and prints no removal command, so a feature with no archive is
  no longer told its index is corrupt.

## v0.15.1 — 2026-08-12 — nested-worktree safety and landed verification

### Fixed

- **Nested linked Git worktrees are no longer captured or staged
  ([GH #7](https://github.com/tesseracode/tesserapatch/issues/7))**. Agent
  harnesses routinely provision linked worktrees *inside* the target
  repository (`.claude/worktrees/agent-*`). Git reports such a directory
  to `git ls-files --others` and `git status --porcelain` as an ordinary
  untracked path, so `apply --mode done`, `record`, and `land` all folded
  it into feature artifacts as a `mode 160000` gitlink — pulling unrelated
  agent checkouts into `post-apply.patch`, making recipe autogen try to
  read the directory, and listing the worktree in
  `land --dry-run`'s outside-path/refusal plan.

  A single authority now answers "is this path inside a registered linked
  worktree nested under the target repository?":
  `gitutil.NestedWorktreePrefixes` (discovery via the NUL-delimited
  `git worktree list --porcelain -z` shape) plus
  `gitutil.PathUnderNestedWorktree` (segment-boundary path membership).
  Every untracked-discovery, diff, and staging surface routes through it:

  - untracked discovery for default/manual Path B capture, `--all`,
    `--staged`, `--unstaged`, and the staged/unstaged overlap diagnostics;
  - the capture diffs themselves, via `:(exclude,literal)` pathspecs, so
    residue in the index cannot re-admit the worktree;
  - `land`'s dirty-path classification and staging path set, for both
    `--dry-run` and real `land`, including the broad/default and
    `--allow-extra-paths` routes.

  Naming the worktree explicitly through `record --files` no longer
  admits it, and no longer produces a misleading diagnostic: when a
  scoped capture comes back empty because the requested paths were
  nested worktrees, `record` says exactly that and offers targeted
  recovery, instead of speculating about mode-only or binary changes or
  offering `--from` candidates. A mixed request partitions the excluded
  worktrees from the paths that simply had no diff. Genuinely empty
  non-worktree captures keep their existing diagnostics unchanged.
  Relatedly, a nested worktree no longer counts as working-tree dirt in
  the empty-capture diagnostic's clean/dirty branch, so an unscoped
  `record` in a repository whose only dirt is a nested worktree now
  reaches the correct `--from` guidance.

  Discovery failure is treated as safety-relevant: capture and
  land refuse with an actionable error instead of capturing blind
  (`gitutil.ErrNestedWorktreeDiscovery`).

  Path bytes are preserved exactly end to end. Discovery reads the
  NUL-delimited porcelain shape and takes the value after `worktree `
  verbatim — no whitespace normalization — so a worktree directory
  legitimately named `agent ` or `agent<TAB>` derives a prefix that still
  matches the path Git reports for it elsewhere. `land` reads
  `git status --porcelain -z` for the same reason: the newline shape
  C-quotes any path containing a space, and the previous crude dequote
  corrupted exactly the names the filter has to match. Diffstat
  generation (`post-apply-diff.txt`) carries the same exclude pathspecs
  as the patch, so a pre-existing intent-to-add or staged gitlink for a
  nested worktree cannot leak through the diffstat either.

  **Git 2.36 is a safety floor for this guard.** `git worktree list
  --porcelain -z` is the only shape that delimits worktree paths
  losslessly, and tpatch runs no other. There is no newline-delimited
  fallback: that shape is intrinsically ambiguous — a worktree path
  containing a newline whose continuation happens to look like a valid
  attribute (`locked x`, `bare`, `HEAD <sha>`) parses as a well-formed
  record, so no amount of structural validation can distinguish it, and
  the worktree would silently escape the filter. Every `-z` failure —
  unknown switch, usage error, broken repository, missing git — is
  fail-closed with guidance naming the 2.36 requirement.

  Reconcile's derived-artifact refresh is covered too:
  `gitutil.DiffFromCommitForPaths` filters caller paths before the
  intent-to-add pass and appends the same `:(exclude,literal)` excludes
  to its diff, so a stale gitlink recorded by a pre-fix tpatch cannot
  survive into the refreshed `post-apply.patch`, the numbered
  `NNN-reconcile.patch`, or the generation metadata. When every path a
  caller asked for is a nested worktree the result is an empty diff,
  never a broadened full-tree diff.

  Discovery is transactional with respect to writes: `apply --mode done`
  and `record` complete every discovery-dependent read — canonical patch
  and diffstat — before the first artifact write, so a discovery failure
  leaves the feature directory byte-for-byte unchanged and the state
  unadvanced. Each capture helper now performs exactly one discovery and
  threads the result through, so a single command cannot observe two
  different answers.

  `land` spends exactly two discoveries of its own. The first runs at
  entry, before the metadata snapshot and before the embedded `record`,
  purely as a gate: a broken `git worktree list` refuses before `record`
  can write anything. The second runs immediately before planning and
  staging, and it is the one the plan is built from — the entry answer
  can go stale, because `record` or a concurrent agent harness may
  register a linked worktree in between, and a stale set would turn that
  worktree into an ordinary "extra" that `--allow-extra-paths` would
  stage as a gitlink. The path set, dirty paths, carve-out notes and
  extras are all computed once against the revalidated set, and the
  final path set is defensively re-filtered before `git add`.
  `land --dry-run` discovers once, at plan time, for the same reason.

  When the pre-stage revalidation fails, the boundary is explicit and
  tested: land refuses with `status.json`, the index and HEAD all
  untouched, while the embedded `record`'s artifacts persist — that is
  `record`'s own completed transaction, identical to running
  `tpatch record` followed by a failing `tpatch land`. `land`'s own
  `status.json:notes` write sits below the last refusal (the path set
  names `status.json` explicitly instead of relying on it being
  pre-dirtied), so a malformed-patch, extras or discovery refusal never
  leaves a `landed at ...` note behind.

  Staging itself is isolated, because the last window is *inside* the
  staging step: a worktree can register between the revalidation and
  `git add`. `land` never mutates the operator's index while it works.
  It resolves the effective index (`GIT_INDEX_FILE` verbatim — leading
  and trailing whitespace preserved — otherwise `git rev-parse
  --git-path index`, refusing ambiguous multi-line output), refuses a
  symlinked or otherwise non-regular index up front rather than
  following and later replacing it, snapshots it, and seeds a private
  temporary index with identical bytes. Every `git add`, every
  staged-path audit and the commit itself then run with
  `GIT_INDEX_FILE` pointing at that private file, so hooks inherit it
  and see exactly the audited state.

  The temp index is audited after the main staging pass and again after
  `status.json` is staged, using byte-exact `git diff --cached
  --name-only -z`; anything inside a currently registered nested
  worktree refuses. Publication happens only under Git's own
  `<index>.lock`, taken with `O_EXCL`, and only after the live index is
  re-compared against the start-of-land snapshot. A divergence means a
  concurrent `git add`/`git reset` and land refuses without overwriting
  the operator's work — the earlier blind-restore design could have
  discarded it. On commit success the post-commit temp index is
  published through the held lock; on commit failure the audited
  pre-commit index is published instead, so the intended paths really
  are staged for the `land --no-record` retry, and a publish failure is
  reported alongside the commit failure rather than swallowed. A lock
  tpatch did not create is never removed, and temp files are cleaned on
  every path.

  Publication is durable and the lock is only ever a mutex sentinel.
  Bytes go to a separate `O_EXCL` temp in the live index's own
  (symlink-resolved) directory, are fsynced, chmod'd, renamed onto the
  index, and the parent directory is fsynced — so a reader sees the
  complete old index or the complete new one, never a truncation. Lock
  ownership is tracked independently of the open descriptor, so a
  failure at any step still removes the `<index>.lock` this run created;
  a lock tpatch did not create is never touched.

  Crashes between `git commit` advancing HEAD and the index being
  published are recoverable. The alternate index land stages, audits,
  hooks and commits against IS the durable retained index in the
  journal directory, so a hook's edits are part of the evidence rather
  than lost with an ephemeral copy. Before committing, land writes a
  versioned, owner-only journal beside it under the already-gitignored
  `.tpatch/local/land-journal/`, fsyncing both and their directory. The
  journal records the slug, pre-HEAD, the live index's canonical
  PREIMAGE identity (existence, SHA-256, mode), the retained index's
  identity and tree, and the owned lock's nonce and inode. It stores
  repo-relative references and never source content, secrets or an
  absolute path unless `GIT_INDEX_FILE` genuinely points outside the
  repository. After `git commit` returns — success or failure — the
  retained index is re-audited for nested worktrees, fsynced, re-hashed
  and its post-commit identity and tree durably journalled BEFORE any
  live publication is attempted.

  Every `tpatch land` recovers before touching record, status or the
  index, and does so UNDER the live index lock. A stale lock is removed
  only after its nonce and (where the platform exposes one) its inode
  both match the journal; a foreign lock refuses outright. Under the
  lock, the live index is classified against the journal by content, not
  by path: exact preimage (safe to publish), exact retained postimage
  (a previous recovery already published it — clean up idempotently
  without rewriting), or divergent (an operator `git add`/`git reset`
  since the crash — refuse and preserve the live index, journal and
  retained index). HEAD is the second axis: equal to pre-HEAD means the
  commit never happened and the retained index is the audited
  staged-retry state; advanced is accepted only when it is a direct
  child of pre-HEAD carrying this feature's `Tpatch-Feature` trailer AND
  the retained index's `write-tree` equals HEAD's tree, which is also
  how a crash between HEAD advancing and the journal refresh is resolved
  (the observed identity is then persisted under the lock). Anything
  else refuses with manual-recovery guidance. Recovery is idempotent.

  The journal and retained index are cleared ONLY after a durable
  publish succeeds — they are the sole copy of the staged-retry
  evidence. A publish failure therefore keeps them and reports either
  `commit failed, staged retry recovery pending` or
  `commit succeeded, recovery pending`, the latter never claiming a
  rollback of HEAD.

  A *successful* commit hook that stages a nested worktree is caught
  too. `git diff --cached` compares the index against the NEW HEAD once
  the commit exists, so a contamination the hook committed is invisible
  to it; the post-commit audit therefore lists the retained index
  outright (`git ls-files --cached -z`) and inspects the exact
  hook-mutated index that produced the commit. On contamination land
  publishes nothing and instead compare-and-swaps the branch back to
  pre-HEAD (`git update-ref` with the expected old value and an explicit
  reflog message), restores the `status.json` preimage, and leaves the
  live index untouched — the orphaned commit object is never presented
  as landed. The swap runs only when HEAD is still exactly the landing
  commit (a direct child of pre-HEAD carrying this feature's trailer);
  if anything advanced the branch meanwhile, land refuses with manual
  guidance rather than discarding another process's work. Any failure of
  the rollback, the status restore or the cleanup keeps the journal and
  retained index and reports a precise recovery-pending diagnostic, and
  recovery itself refuses to publish a retained index that contains a
  nested worktree.

  The journal schema is version 3 and carries no caller-controlled
  filesystem path. Earlier versions persisted the lock's absolute and
  relative path; a tampered journal could therefore have aimed the
  stale-lock removal at an arbitrary file. The only lock path is now
  derived at use time from the validated effective index
  (`<index>.lock`), the journal keeping the nonce and inode purely as
  ownership evidence. Journals are decoded strictly — an unknown field
  such as a reintroduced `lock_abs` is refused rather than ignored —
  and every remaining relative path is validated for repository
  containment, regular-file type and the absence of symlinked
  components before it is read or written. A v2 or older journal
  refuses with manual-recovery guidance instead of being interpreted.

  Scope, stated plainly: this serializes INDEX writes against other Git
  processes, because `<index>.lock` is the lock `git add` and
  `git commit` themselves take, and it makes index publication durable
  and crash-recoverable. It does not protect against concurrent ref or
  working-tree mutation (`git checkout`, `git reset --hard`), and land
  makes no such claim.

  Patch-derived write scopes are parsed strictly. `FilesInPatch` splits
  each `diff --git` header on the first ` b/` and silently skips
  anything it cannot split — which is every path Git C-quotes (a space
  plus a control byte, a quote, a backslash, or a newline). An empty
  scope means "everything" to `git diff`, so a stale worktree-only patch
  with a quoted header broadened the reconcile refresh to unrelated
  working-tree dirt. The new `gitutil.FilesInPatchStrict` decodes Git's
  C-quoting (spaces, tabs, newlines, octal escapes, quotes,
  backslashes) and handles renames, copies, mode-only, binary, new and
  deleted entries; a header it cannot resolve returns an error instead
  of an empty scope. Decoding uses a Git-specific C decoder rather than
  `strconv.Unquote`, which accepts `\x41`, `\u0041`, `\U0001F600`,
  `\'` and short octal — escapes Git never emits, so accepting them
  would mean accepting corruption as if it were a path. Both the a-side
  and the b-side operand are parsed and validated before either is
  used, and non-blank input containing zero `diff --git` headers is
  itself refused: that was the same "empty scope means everything" hole
  reached through a truncated artifact or a plain `diff -u` patch. `workflow.RefreshAfterAccept` and `land`'s path-set
  builder use it and refuse on malformed input before any write.
  `FilesInPatch` remains for the two advisory callers — the D10
  migration hint and the `touched` audit field — neither of which drives
  a write, a diff scope or a staging decision.

  Unchanged by design: ordinary directories (including prefix-boundary
  siblings such as `agent-other` next to `agent`, or `agent` next to
  `agent `), intentionally tracked gitlinks and submodules, unregistered
  nested Git repositories, linked worktrees registered *outside* the
  target root, running tpatch *from* a linked worktree, and
  `--allow-extra-paths` semantics for ordinary unrelated dirty paths.

- **`tpatch verify` no longer false-reds (or false-greens) a landed
  feature ([GH #8](https://github.com/tesseracode/tesserapatch/issues/8))**.
  `tpatch land` commits a feature into reachable Git history while
  deliberately leaving `status.apply.base_commit` untouched, but verify
  allocated its V7/V8 shadow from **current HEAD** — so after a landing the
  baseline already contained the feature. Measured at `13a885c`: a
  `write-file` target passed V7 vacuously and failed V8, a
  `replace-in-file` target failed V7 outright, and an `append-file` target
  double-applied into the shadow. The committed-range re-record the issue
  describes could not fix it, because the mismatch was the baseline, not
  the artifacts.

  Verification is now **dual-anchor** for a landed feature
  (ADR-013 Amendment 1, D8–D19):

  - **Anchor H (historical)** — the shadow is rooted at the *replay
    anchor's* single parent tree. Anchor candidates are collected
    exhaustively from one `git log --topo-order --reverse -z`
    enumeration, qualified by a **forward** `git apply --check --cached
    -C1` at `C^`, compared by a normalized zero-context change identity
    when more than one qualifies, and then selected deterministically.
    V7 replays the recipe there, the shadow is reset to the closure
    baseline (the GH #2 / v0.11.3 invariant), and V8's historical half
    runs the forward check.
  - **Anchor C (current)** — an index-isolated assertion at `HEAD`
    through a temporary index seeded by `git read-tree`. It never reads
    the worktree or the real index, so a dirty tree no longer false-reds,
    and a reduced-context `(0/0)` match blocks rather than certifying.

  The landing attestation itself is read from the four-trailer block
  `land` emits, under a conservative grammar: exact-value slug matching,
  strict one-value cardinality on all four keys, a `Tpatch-Base-Commit`
  length **derived** from `git rev-parse --show-object-format` (40 for
  `sha1`, 64 for `sha256`), and a raw-body line that Git does not parse
  as a trailer classified `malformed` rather than "no attestation".
  Ten closed evidence states are reported; only `none` degrades to the
  previous forward-mode behaviour, which is byte-unchanged.

  Closure arbitration is now **non-mutating**: a member's presence is
  decided by the patch ladder at the anchor tree, never by replaying its
  recipe, so a landed `append-file` parent is no longer double-applied
  and a landed `replace-in-file` parent no longer reports `search text
  not found`. A hard parent in `active` is treated exactly like
  `applied` — a deliberate behaviour change that makes four previously
  disagreeing call sites agree.

  **V10 changes for every feature whose recipe carries a
  `preimage_hash`**: the reference tree moves from the live working tree
  (which made the check fail for *every* applied feature) to the
  member's own baseline — the closure baseline for a landed target, that
  member's own replay-anchor parent for a landed parent, and
  `RecipeProvenance.BaseCommit` in forward mode. A recipe that carries a
  real `preimage_hash` without a usable provenance sidecar now fails with
  `recipe-provenance-unavailable` instead of silently reading the
  worktree. Ops without `preimage_hash` stay on the ADR-029 D4 legacy
  path.

  Supporting changes: verify requires **git ≥ 2.36** and carries
  `GIT_NO_LAZY_FETCH=1` on every object and materialization command, so a
  partial clone with a missing object classifies as `history-incomplete`
  locally instead of reaching the network; a shallow graft boundary is
  distinguished from a true root landing by a preflight rather than by
  its parent count; and the whole run reads **one immutable inventory**
  built from `store.ListFeatureEntries()`, which retains unreadable
  features as explicit rows instead of dropping them.

  The `--json` report moves to `schema_version` **1.1**. The change is an
  additive semantic superset: every 1.0 key keeps its name, type and
  position, and `repository`, `baseline`, `landing_evidence`,
  `target_mode` and `advisories` are added alongside. `checks[].mode`
  is present on V7, V8 and V10 in every report. No new check id, no new
  persisted field, no `.tpatch/` migration, and no `freshness_label` in
  the verify report.

- **`tpatch land` refuses to emit an unreadable `Tpatch-Base-Commit`
  trailer.** `land` interpolated `status.apply.base_commit` with no
  validation, so a legacy or corrupt status produced
  `Tpatch-Base-Commit: ` with an empty value — evidence every future
  reader is required to reject. The field is now validated as non-empty,
  object-format-correct, resolvable and (outside shallow/partial clones)
  reachable. With `--no-record` the check runs immediately after crash
  recovery and before any land-owned mutation; in the default embedded
  `record` mode it runs on the reloaded value immediately after `record`
  returns, and the refusal states that `record`'s artifacts are retained.
  Unreachability alone never refuses — it warns. Every pre-existing
  refusal, the successful path and `status.apply.base_commit`'s ownership
  are unchanged.

  Operator-visible details settled during review:

  - Verification is offline and floor-checked **as a whole**, not just in
    the landed contract's own commands. The `satisfied_by` reachability
    check (V5), the dependency-metadata validator (V4) and the shadow
    worktree commands all run through the same gate, so on a git older
    than 2.36 the only command `verify` issues is `git --version`, and no
    verify command can lazy-fetch from a promisor remote.
  - A probe that could not **run** is now reported as `unavailable` or
    `history-incomplete` — never as "the content is absent" or "no
    landing baseline". `git apply --check` exiting 1 is an answer;
    exiting 128 is a failure, and the two are no longer conflated.
  - An artifact that exists but cannot be **read** (permission denied,
    a directory in place of the file, a corrupt `patch-generations.json`)
    now fails with `inventory-unreadable` naming the artifact, instead of
    being reported as an absent artifact. On an unrelated feature it is a
    `warn` advisory naming the artifact, and that feature is excluded
    from ADR-029 later-touch ordering.
  - A landing whose attested base commit is well-formed but not reachable
    from `HEAD` — the rebased or cherry-picked case — now emits the
    `base-commit-unreachable` advisory alongside the existing report
    field. It is warn-severity and never changes the verdict.
  - `tpatch land` rejects a `status.apply.base_commit` carrying any
    leading or trailing whitespace, and emits the validated value
    verbatim. Previously the field was trimmed for validation and the
    original was written into the trailer, which could produce a
    `Tpatch-Base-Commit` line the reader is required to reject.
  - V2 parses the recipe bytes the run **captured**, not the file. A
    concurrent write between the capture and the check can no longer
    produce a report built from two versions of the same artifact; the
    write is still caught by the end-of-run re-statement as
    `snapshot-unstable`.
  - The answer/failure split is applied to **every** apply and diff
    probe, including the historical `post-apply.patch` check and the
    duplicate-attestation identity comparison. A patch that does not
    apply, or a corrupt patch git reports as "no valid patches in
    input", stays a patch-level answer; a missing object or a
    repository-level fatal is reported as `history-incomplete` or
    `unavailable`. `ambiguous` — and its "resolve the history"
    remediation — is now reachable only from identities that were
    successfully computed and differ.
  - An unlanded hard parent whose presence probe cannot be answered is
    terminal. Previously the run fell through to replaying that
    parent's recipe, which turns "we could not tell whether this
    content is present" into "apply it again".
  - The end-of-run re-statement compares artifact **readability** as
    well as presence and bytes, so an artifact that flips between
    absent and unreadable — both of which look like "absent" with no
    bytes — is reported as `snapshot-unstable` naming the exact
    feature and path. A feature that is unreadable for the whole run
    keeps its existing warn and never becomes perpetual instability.
  - Every verify Git command runs under `LC_ALL=C`, not just the
    reduced-context ladder step. Diagnostics are therefore classified
    against fixed text: outside English, a genuinely missing object no
    longer degrades from `history-incomplete` to `unavailable`.
  - The apply-probe answer rule is narrow and exit-code led. Success and
    exit 1 are answers — every ordinary conflict (`already exists in
    index`, `does not exist in index`, `patch does not apply`) exits 1,
    so no text is consulted for them. Exit 128 is an answer only when
    the whole diagnostic is a recognised malformed-patch complaint
    (`No valid patches in input`, `corrupt patch`, `patch fragment
    without header`, `patch with only garbage`, `corrupt binary patch`);
    a missing-object, network, `fatal:`, mixed or unrecognised
    diagnostic is a failure, and every other exit code — including
    signalled and wrapper failures — is a failure regardless of what it
    printed.

## v0.15.0 — 2026-08-11 — typed feature resources and capture adapters

Feature release adding a typed, audited way to record non-Git state a
feature depends on: a deliberately gitignored config template, an
allowlisted logical Git-metadata view, or a Dolt `diff-summary`
snapshot. Resources are audit sidecars and are never canonical patch or
lifecycle truth.

Implements `docs/prds/PRD-feature-resource-claims-and-capture-adapters.md`
and `docs/adrs/ADR-033-resource-capture-boundary.md`.

### New commands

- **`tpatch feature resource add|list|remove|clear|trust-dolt|capture|diff <slug>`**
  under the existing `feature` noun.
- **`tpatch record <slug> --resources`** — stages the resource domain in
  memory, runs the existing Git-side capture unchanged, and publishes
  only after Git succeeds. No tracked resource write is ever attempted
  before Git success; a post-Git failure reports
  `resource-domain-incomplete` (exit 1) with exact retry guidance.

### Data model

- `artifacts/resources.json` — the declaration manifest, written only by
  `add`/`remove`/`clear`/`trust-dolt`. Closed kind set: `ignored-file`,
  `git-metadata`, `adapter-snapshot` (Dolt only).
- `artifacts/resource-captures/` — an unordered, content-addressed set of
  immutable `batches/<batch_id>.json` files plus one atomically-rewritten
  `current.json` pointer, written only by `capture`/`record --resources`.
- `resource_id` = `res_` + 12 hex of SHA-256 over
  `feature\0kind\0selector\0adapter\0capability\0canonical_args`. The
  mutable Dolt trust pin is excluded from identity, so re-pinning after a
  binary upgrade preserves `resource_id`, the pointer entry and history.
- `batch_id` = `rb_` + the **full** SHA-256 of the canonical
  `{feature, results}` body. A capture that reproduces already-published
  content writes zero new batch bytes and only rewrites the pointer.
- No tracked resource artifact contains raw bytes or a wall-clock
  timestamp. Presentation drift on an existing batch file is recognized
  as idempotent; only a genuine semantic mismatch is
  `batch-id-collision`.

### Privacy

- New shared `internal/redact` package. The ten session-redaction
  matchers move there verbatim with **no** change to session behaviour,
  alongside six closed resource-capture classes (private keys,
  connection URLs, email/PII, credential assignments, bearer/key tokens,
  home absolute paths).
- `redact.Scan` takes in-memory bytes and never a path, so "raw bytes
  are never written to disk before scanning" is structural rather than a
  call-site convention. Any match hard-refuses the whole invocation.

### Safety

- Every gated path walks its full ancestor chain, refuses a symlink
  anywhere outright, opens with `O_NOFOLLOW`, and confirms identity via
  `os.SameFile` against the **open descriptor**. `db_path` is re-resolved
  fresh before `cmd.Start()` and again after the child exits; a mismatch
  is a hard refusal, not a diagnostic.
- The Dolt adapter never runs `dolt version`, requires an
  operator-approved `trust.binary_sha256`, and executes a
  `0600`-created, streamed-and-hash-verified, `Fchmod`-`0500` private
  copy under ephemeral scratch instead of the resolved pathname, with a
  fresh minimal environment (`HOME`/`DOLT_ROOT_PATH` only).
- Bounded process finalizer: caller-owned `os.Pipe` pairs, `Setpgid`, a
  non-reaping build-tagged `waitid`/`WNOWAIT` observer, a single cleanup
  owner with deterministic trigger priority, a late-`ECHILD` cutoff
  drain, a 2s `SIGTERM` grace, and 2s reap/drain bounds. `ECHILD` sends
  zero `-pgid` signals and never calls `cmd.Wait()`.

### Locking and platform

- Nonblocking per-slug kernel `flock` on a persistent, never-removed
  `.tpatch/local/resource-scratch/<slug>/.lock`, plus a `statfs`
  allow/deny preflight that fails closed on network/FUSE mounts.
- Build tags are exactly `linux || darwin` and `!linux && !darwin`.
  Every other target refuses `resource-lock-unsupported` without
  touching the filesystem. Stdlib only — no `golang.org/x/sys`.

### Exit codes

Resource verbs carry a binding taxonomy surfaced through
`ExitCodeError`: `1` internal/host or data-integrity, `2` validation,
`3` state/policy refusal. Each named refusal appears in exactly one row.

### Rev-1 correctness fold (rev-0 dual review)

- **Declaration privacy**: `feature resource add` now applies §8.3's
  hard-refusal scan to the selector and every `--arg` value, for every
  kind, **before** the store is opened, before the Dolt TOFU bootstrap
  and before any lock, scratch or manifest write. A refusal creates no
  artifact at all.
- **Output bound**: drain retention is claimed through an atomic CAS, so
  combined stdout+stderr retained bytes never exceed cap+1 no matter how
  much a runaway child writes. Reading continues past the cap so the
  child can still exit; the excess is discarded rather than buffered.
- **Timer lifecycle**: the invocation timeout uses `time.AfterFunc`
  instead of a dedicated receiver goroutine blocked on `timer.C`, which
  leaked on every successful invocation. A deterministic
  `OnTimerStopped` hook reports `Stop()`'s own result.
- **Drain-timeout reachability**: `adapter-drain-timeout` was
  unreachable, because `SetReadDeadline` always unblocks the reads and
  rev-0 measured the join rather than the deadline. The drains now
  record deadline expiry directly, so a genuine escaped-session writer
  produces the refusal the design specifies.
- **Batch integrity**: `LoadBatch` binds the strict fixed-wire shape,
  exactly one JSON value plus EOF, the decoded `batch_id` and the
  recomputed full content address against the requested filename ID.
  Tampering is `batch-file-corrupt`, never `tracked-batch-missing` or
  `batch-id-collision`. The publish-time comparison rejects trailing
  JSON after a valid object while keeping presentation drift idempotent.
- **Capability identity**: the capability is normalized before identity
  derivation and persistence. A Dolt declaration stores and hashes
  `diff-summary` whether or not `--capability` is passed, so the
  documented CLI form reaches golden Vector 2; `git-metadata head`
  converges on one canonical identity for both spellings. A mismatched
  capability still exits 2.

### Rev-2 taxonomy fold (rev-1 dual review)

- **CLI batch taxonomy**: `list` and `diff` preserve the store's own
  `PublicationError` reason and exit code instead of flattening every
  batch-load failure into `tracked-batch-missing`. An absent file stays
  exit 1; a present-but-corrupt or identity-invalid batch surfaces
  `batch-file-corrupt` exit 3, in the per-resource JSON/text state as
  well as at the process boundary. Mixed failures report every distinct
  reason and take the most severe exit code, and a healthy resource is
  never hidden by a sick sibling.
- **Publication authenticity**: `compareSemanticBody` binds the existing
  file to its content-addressed filename before any drift or collision
  comparison, so ordinary tampering is `batch-file-corrupt` rather than
  a claimed SHA-256 collision. `batch-id-collision` is now reserved for
  two authentic bodies genuinely sharing one full digest, reachable in
  tests through a substitutable derivation seam.

## v0.14.0 — 2026-08-10 — transactional feature unapply

Feature release adding a reversible, audited way to remove a tracked
feature's canonical patch from the current working tree without deleting its
metadata or patch history.

### New command and state

- **`tpatch feature unapply <slug> [--dry-run]
  [--allow-soft-dependents] [--actor <string>]`** — strictly reverse-apply
  `artifacts/post-apply.patch` from `applied`, `active`, `reconciling`, or
  `reconciling-shadow`.
- **`unapplied`** — twelfth `FeatureState`; canonical patch remains tracked
  but is absent from the worktree. Reapply with `tpatch apply <slug>`.
- Dry-run reports touched paths, dependents, preflight blockers, reverse
  viability and planned artifacts without mutating worktree, index or
  `.tpatch/`.

### Transaction and audit

- `SaveFeatureStatus` now writes through a same-directory temporary file,
  fsync and atomic rename.
- Strict reverse check, detached-worktree preview and touched-path snapshot
  precede mutation.
- Failed reverse apply, artifact write or status write restores source paths
  (including absence, modes, symlinks and file↔directory transitions) and
  removes partial attempt artifacts.
- Successful attempts write deterministic
  `artifacts/unapply/<ua_12hex>/unapply-session.json` plus `reverse.patch`.
- Canonical patch bytes, numbered patches and patch-generation manifest are
  unchanged by unapply.

### Lifecycle and dependency integration

- `status`/`--json` show unapplied features by default; FEATURES.md renders
  `## Unapplied` before `## Rejected`.
- `next` recommends `tpatch apply`; `land`, `reject`, and
  `confirm-upstreamed` refuse with actionable guidance.
- Aggregate reconcile skips unapplied features; explicit reconcile reports
  patch viability without changing lifecycle state.
- Hard and `supersedes` dependents block unapply; soft dependents require
  `--allow-soft-dependents`.
- Creating an edge onto an unapplied parent remains legal, but an unapplied
  hard parent does not satisfy child apply.

### Replay hardening

- Reapply uses canonical `post-apply.patch` directly, never a potentially
  stale recipe.
- Canonical patch, patch generations, `apply.has_patch`, and the original
  base commit are preserved.
- Reapply validation is warning-aware and scoped to the canonical paths while
  observing staged, unstaged and untracked changes through a temporary index.
- Linked worktrees, redirected indexes, rename/copy patches, spaces, Unicode,
  pathspec-magic filenames, symlinks, executable-mode changes and
  file↔directory transitions are covered.
- Record/cycle/feature-patch/amend guards prevent inverse-patch capture or
  partial metadata mutation while unapplied.

### Fixed

- Hard-dependency gates now treat parents in `active` state as satisfied for
  `apply` and `land`, aligning runtime behavior with the pre-existing
  documented satisfying set (`applied`, `active`, `upstream_merged`).

### Quality

- Accepted PRD-feature-unapply + ADR-032 D1-D8 implemented.
- All 61 ADR matrix rows covered.
- 1022 top-level tests pass; six shipped skill surfaces and parity anchors
  updated.

## v0.13.0 — 2026-08-05 — first-class rejected feature lifecycle state (GH #6)

Feature release adding a first-class `rejected` state to the tpatch feature
lifecycle, with symmetric dependency guards, content-hash evidence, and
unbounded append-only reject/reopen history.

### New commands

- **`tpatch reject <slug> --reason <enum> --note <string> [--evidence <path>...] [--actor <string>]`**
  — mark a feature permanently rejected. Reason is a closed 7-value enum:
  `not-a-bug`, `premise-disproved`, `obsolete`, `out-of-scope`, `unsafe`,
  `duplicate`, `superseded`. At least one `--evidence` path is required and
  content-hashed (SHA-256, lowercase-hex). Refused from post-implementation
  states (`implementing`, `blocked`, `applied`, `active`, `upstream_merged`,
  `reconciling`, `reconciling-shadow`) with exit 3; reject-eligible states
  are `requested`, `analyzed`, `defined`.
- **`tpatch reopen <slug> --note <string> [--evidence <path>...] [--actor <string>]`**
  — transition back to `requested`. Historical evidence hashes are
  re-verified against the current filesystem; divergence never blocks (exit
  0) but is durably recorded. Appends one completed-cycle entry to
  `RejectionHistory` and clears the live `Rejection`.

### Lifecycle changes

- **11th `FeatureState` value**: `rejected` is a terminal-until-reopen state.
- **Rule 7 dependency guard**: `feature deps add <slug> <parent>[:kind]`
  and `amend --depends-on <parent>[:kind]` refuse edges onto rejected
  parents with exit 3. Applies to `hard`/`soft`/`supersedes` edge kinds.
- **Symmetric invariant**: reject also refuses when live dependents exist.
- **`confirm-upstreamed` defense-in-depth**: refuses on rejected source
  state before any audit append.
- **`status`**: rejected features hidden by default; `--include-rejected`
  opts them in. New `rejected_hidden` count field.
- **FEATURES.md**: rejected features rendered in a trailing `## Rejected`
  table, partitioned from the active table.

### Data model

- `RejectionStatus` on `FeatureStatus` — live record cleared on reopen.
- `RejectionHistoryEntry` at top level — one completed cycle
  (`rejected_at`/`rejected_by`/`reason`/`reject_note`/`reject_evidence`
  + `reopened_at`/`reopened_by`/`reopen_note`/`reopen_evidence` +
  `evidence_integrity`/`divergence_detail`/`prior_state`/`related`).
- `EvidenceRef{Path, SHA256}` — content-hash format, path safety enforced
  via `EnsureSafeRepoPath` on symlink-resolved paths.
- Divergent-reason taxonomy: `missing`, `hash-mismatch`, `non-regular`,
  `path-safety-failed`, `unreadable`. Dangling symlinks now emit
  `missing` (rev-3 semantic refinement).

### Actor precedence

`--actor` flag > `TPATCH_ACTOR` env > `git config user.email` >
literal string `"unknown"`.

### Exit-code envelope (reject/reopen scope)

- **0** — success.
- **1** — unexpected internal error.
- **2** — pre-mutation validation failure (missing evidence, path-safety
  violation, invalid reason, missing note).
- **3** — state-machine refusal (wrong state, dependents exist, rejected
  parent).

Evidence validation always precedes state-machine check: exit 2 wins over
exit 3 for combined invalidity.

### `--help` disambiguation

`tpatch reject --help` and `tpatch reconcile --help` carry cross-reference
strings clarifying the intentional non-relationship with the pre-existing
`tpatch reconcile --reject` flag. The flag prunes a shadow worktree
(reversible cleanup); the command marks a feature permanently rejected
(reversible only via `tpatch reopen`).

### Documentation

- `SPEC.md` — new state row + "Feature rejection" command subsection +
  exit-code envelope table + intentional non-relationship note.
- All 6 shipped skill formats — `reject`/`reopen` parity anchors added
  and validated by `assets_test.go`.
- `docs/prds/PRD-rejected-feature-state.md` — accepted.
- `docs/adrs/ADR-031-rejected-feature-state-data-model.md` — accepted.

### Rev-arc process notes

Cluster F' shipped through 4 review revs with same-implementer continuation
across all folds:

- rev-0 → rev-1: internal caught wire-schema BLOCKING (history schema
  divergence). Rewritten to completed-cycle pattern with PRD §6 field names.
- rev-1 → rev-2: internal caught dangling-symlink evidence-fallback edge
  (MEDIUM). Fixed via `os.Lstat` disambiguation.
- rev-2 → rev-3: external caught audit-label taxonomy (LOW). Fixed via
  `DivergentReasonMissing` swap.
- rev-3: both APPROVED. External noted the swap also improves persisted
  reopen `divergent_reason` for dangling-symlink historical evidence
  (INFORMATIONAL non-defect).

All 27 commits carry Rule 18 trailer + `Copilot-Session` trailer.


All notable changes to tpatch are recorded here.

## v0.12.1 — 2026-07-31 — correctness fix pass

### GH #5 — `tpatch record` is now transactional against round-trip validation failure

- Fix (`internal/cli/cobra.go`, recordCmd): the reverse-apply round-trip
  check is now hoisted **above** `s.WriteArtifact(post-apply.patch)` and
  the numbered patch snapshot. Before this fix, a round-trip failure
  without `--lenient` printed an `error:` diagnostic but still (a)
  updated `artifacts/post-apply.patch`, (b) appended a
  `patches/NNN-record.patch` audit snapshot, (c) rewrote `record.md` and
  `status.json`, (d) mutated `patch-generations.json`, (e) regenerated
  `apply-recipe.json`, and (f) exited zero — leaving the operator to
  manually restore. The reporter's exact scenario (uncommitted
  Dockerfile follow-up that a `--from/--to` committed range cannot
  describe) is now refused with a non-zero exit and zero feature-
  directory mutation.
- Behavior surface:
  - **Non-lenient failure**: exit 1, no `Recorded patch for X` line, no
    artifact writes, no metadata mutation. The existing diagnostic
    ("does not round-trip against working tree", "may not represent the
    on-disk changes accurately", "line-ending / binary / post-apply")
    is preserved. New range-mode hint clarifies that `--from/--to`
    captures committed history only and cannot include uncommitted
    working-tree edits — the operator is directed to commit or discard
    the follow-up before re-running.
  - **`--lenient`**: unchanged permissive semantics. Warning still on
    stderr, `Recorded patch for X` still on stdout, artifacts still
    written, exit 0. This escape hatch stays available for
    whitespace-sensitive or line-ending-fragile files.
  - **`--staged`**: unchanged. `ValidateStagedPatch` still runs the
    temp-index `--cached --check` up front; the worktree reverse-apply
    check is suppressed for that capture mode (wrong semantic).
- Regression coverage
  (`internal/cli/record_roundtrip_transactional_test.go`):
  - `TestRecordRoundTripFailure_Transactional` reproduces the reporter's
    exact drift shape (committed feature edit + uncommitted follow-up
    on the same file, `record --from HEAD^ --to HEAD --files Dockerfile
    --regenerate-recipe`) and asserts non-zero exit, absence of
    `Recorded patch for`, presence of the range-mode hint, and
    byte-identical `.tpatch/features/<slug>/` file hashes before vs
    after.
  - `TestRecordRoundTripFailure_LenientPreserved` guards the fix from
    over-tightening the `--lenient` escape hatch.

### GH #3 — multi-slug reconcile: canonical `post-apply.patch` is authoritative by default; opt-in `--cumulative-legacy` for legacy stacks

- Fix (`internal/workflow/reconcile.go`, dispatch region): multi-slug
  reconcile no longer runs `deriveIncrementalPatches` by default. Each
  slug is reconciled against its own `artifacts/post-apply.patch`
  byte-for-byte, matching the single-slug path. Under
  `--cumulative-legacy`, the pre-v0.12.1 derivation branch remains
  available for backward-compat with feature stacks that were recorded
  cumulatively (an earlier slug's canonical patch touches paths later
  claimed by a follow-up slug). ADR-011 D9 DAG reorder and the M17 Wave
  D phase 1.5 canonical-reload carve-out are both skipped under the
  legacy flag (D6/D7 flag propagation); both continue to run in the
  default path.
- `.git/**` boundary hardening (INV-3 / INV-6):
  - **D4 diff-boundary**: `gitutil.DeriveIncrementalPatch` invokes
    `diff -ruN --exclude=.git` and post-filters any residual `.git/**`
    stanza via `stripGitInternalFileStanzas`. A synthesized upstream
    tree containing `.git/logs/HEAD` never leaks into a derived patch.
  - **D5 store-boundary**: `store.WriteArtifact` refuses to persist
    `.patch` bytes whose diff headers reference `.git`, `.git/**`,
    `/.git`, or `/.git/**`. Defense-in-depth against any future
    writer regressing the D4 exclusion.
- **D10 migration diagnostic** (`internal/workflow/reconcile_derivation.go`):
  when the default (non-legacy) run fails phase 1 on slug N and any
  earlier slug in the run touched a subset of N's `touched_paths`,
  the run emits the advisory hint
  `hint: prior features may have been recorded cumulatively; retry
  with --cumulative-legacy (see ADR-030)`. Fail-soft on missing
  `patch-generations.json`.
- CLI (`internal/cli/cobra.go`, `reconcileCmd`): new
  `--cumulative-legacy` flag threads through into `ReconcileOptions`.
- Shipped skill assets (all 6 formats) call out the flag in the
  reconcile-clean-tree bullet; the `assets_test.go` parity guard is
  updated in the same commit as the flag introduction.
- Tests: five new AC/TS entries — AC-1 (reporter's ABC repro:
  canonical byte-identity + no `incremental.patch` written), AC-4
  (legacy flag re-enables derivation, stays `.git`-clean), AC-12
  (phase 1.5 skipped under legacy with a note attached), AC-15
  positive (D10 hint fires on `touched_paths` overlap), AC-15
  negative (D10 hint quiet on disjoint touched_paths). D4 + D5 have
  their own regression files
  (`internal/gitutil/derive_git_exclusion_test.go`,
  `internal/store/write_artifact_git_guard_test.go`).
- Non-invalidation: Wave α (`labels.go`, `validation.go` supersession
  sections, `status_dag.go`), Wave β (`writefile_safety.go` later-touch
  detector), Wave γ (session code) all unchanged. INV-1/INV-2
  (canonical authority, no incremental persisted) verified via AC-1;
  ordering rule (Wave β warnings attached BEFORE INV-1/INV-2 verify)
  preserved by placing the D10 hook AFTER the `laterTouchByOwner`
  attach in the slug loop.
- Related: PRD-multi-slug-reconcile-canonical-safety (Accepted),
  ADR-030-multi-slug-reconcile-derivation-mode (Accepted).

### GH #4 — `tpatch reconcile confirm-upstreamed` gains a human-review path

- `confirm-upstreamed` extended with `--upstream-commit <sha>` (required
  on the review path) and optional `--from-revision <entry-id>`. The
  v0.11 fast path (when `Reconcile.Outcome == ReconcileUpstreamed`) is
  preserved byte-identically — the same JSON, human output, and exit
  code as before. See PRD-confirm-upstreamed-human-review-path §4 D1 and
  §5 state-table.
- Human-review path resolves the latest non-superseded review revision
  matching tuple `(verdict=confirmed, action=confirmed-retired,
  final_state=upstream_merged)`, validates the supplied sha's
  reachability under a two-tier contract (PRD §7.1):
  (1) preferred — resolve `status.Reconcile.UpstreamRef` if set, else
  `git rev-parse @{upstream}`; verify ancestry against the resolved ref;
  (2) fall-back — HEAD-ancestry with a residual-risk warning naming the
  threat model verbatim from the PRD exemplar: *"Local operators can
  insert commits into HEAD's ancestry without upstream ever seeing them
  — audit before relying on this transition."*
- State mutation on the review path is atomic-in-memory then persisted:
  sets `status.State = StateUpstreamMerged`, `Reconcile.Outcome =
  ReconcileUpstreamed`, `ReviewVerdict = confirmed-upstreamed`,
  `Reconcile.UpstreamCommit = <sha>`, and appends a superseding
  transition revision with `SupersedesEntryID = <consumed-entry-ID>`.
  `ValidationRefs` follows the `Kind: "upstream-commit"` precedent from
  `internal/workflow/reconcile.go:1001-1003` and adds a
  `Kind: "source-revision"` back-link to the consumed entry.
- Fast-path entry invariant (PRD §5 rev-1): the fast path MUST refuse
  with a clear error if `status.State != StateUpstreamMerged` on entry —
  guards against a contract regression from a shipped path silently
  bypassing the state check.
- Supersession safety (PRD §7.4 5-row matrix): target `applied`+healthy,
  `applied`+stale `satisfied_by`, `promoted`+not-closed, and `blocked`
  all refuse. Only `upstream_merged` proceeds. Any state not enumerated
  refuses (safe default).
- Tie-break (PRD §4 D4 rev-1): when multiple non-superseded entries
  survive dedup and match the authorising tuple with no `--from-revision`,
  select the last-in-file-order entry (`RevisionLog.Entries[-1]`).
  Implementation reverse-walks the original `entries` slice filtered by
  a survivors set from `latestRevisionEntries` — closes the F2 tie-break
  bug caught at rev-0 dual review where the in-place dedup would silently
  return the wrong entry when two authorising entries had distinct
  `EvidenceAttemptID`s.
- Retirement audit runs on both paths (`AppendRetirementCleanupRevisions`
  at `internal/workflow/retirement_audit.go:147`). Audit predicate
  (`ActionTaken == confirmed-retired` at `retirement_audit.go:71-82`) is
  satisfied by both the consumed and the transition revisions.
- Related: PRD-confirm-upstreamed-human-review-path (Accepted).

#### v0.12.1 rev-1 fold-in

Rev-0 dual-reviews across three tickets (GH #5, PRD-#3, PRD-#4) folded
nine findings at rev-1: GH #5 NB-1 (hint text mislabels `--auto`) +
NB-2 (default working-tree regression gap); PRD-#3 F-INT-3-1 HIGH
(Rule 18 trailer parse failed on Slice 4/5 due to `EOF)` heredoc leak
— fixed via `git rebase -i` reword, preserving tree SHAs byte-
identically) + external N1 (D10 hint skipped on `reconcileFeature` hard-
error return, 3-line fix + regression); PRD-#4 F-1 MEDIUM (fast-path
`ReconcileResult` JSON emitted `upstream_ref`/`upstream_commit` on
populated features, breaking AC-2 byte-identity — reverted to pre-
PRD-#4 shape, review path unaffected) + external F1 (HEAD-fallback
warning wording softer than PRD §7.1 exemplar — rewritten to match
verbatim) + external F2 real correctness bug (tie-break returned wrong
entry due to `latestRevisionEntries` in-place dedup) + F-2 (transition
determinism test was hash-of-self tautology — strengthened to cross-
compare EntryIDs across two isolated fixtures). Deferred non-blocking:
PRD-#3 N2/N3/S1/S2 (dedupe hint, sunset UX, pre-ADR-024 fallback,
hint text opacity); PRD-#4 F-3 (cross-implementer entanglement,
process feedback) + F-4 (crash-recovery idempotency). Rev-1 dual
confirmation: three-way concurrence.

## v0.12.0 — 2026-07-31 — feature supersession (Wave α) + write-file recipe safety (Wave β) + active feature sessions (Wave γ)

### Wave γ — `tpatch session` command group + `.tpatch/local/capture/` buffer + D11 redaction contract

- New `tpatch session {start,stop,list,summarize,purge}` command group
  (`internal/cli/session.go`, PRD-active-feature-session §6 D13/D14).
  Sessions live in the LOCAL private buffer lane at
  `.tpatch/local/capture/<slug>/<cs_id>/` — the D5-locked path INSIDE
  the committed worktree, chosen so session state travels with the
  branch (ADR-027 D1, higher-risk of the three options). Session IDs
  are content-addressed `cs_<12hex>` per PRD §3 D3.2: sha256 over
  canonical-JSON of `{schema_version, repository_identity, feature,
  base_commit, capture_mode, workspace_discriminator}`, with wall-
  clock timestamps, PIDs, adapter IDs, and local sequence numbers
  deliberately EXCLUDED (PRD §3 D3.3). `session start` is idempotent
  (PRD §3 D1.5): starting on a feature that already has one active
  session reuses the existing `cs_<12hex>` and writes no new buffer.
- Six-mandate refusal contract at PRD §4 D6 — the ENTIRE safety
  margin for `.tpatch/local/capture/` living inside the committed
  worktree. Enforced by
  `internal/workflow/session_ignore.go`:
  (1) `tpatch init` installs `.tpatch/local/` in `.gitignore`;
  (2) refusal when `.gitignore` cannot be written, with the exact
  rule and remediation printed verbatim;
  (3) `session start` re-verifies the resolved concrete path at
  write-time;
  (4) refusal when Git is unavailable OR the path is not effectively
  ignored;
  (5) verification uses `git check-ignore -q --no-index` (exit-code
  semantics), NOT textual `.gitignore` line matching — proven by the
  negation-rule regression fixture that defeats the textual path;
  (6) pre-PRD workspace fallback path `.git/tpatch/capture/` is
  named in every refusal message. Sentinel `ErrLocalIgnoreRefusal`
  wraps a typed `*LocalIgnoreRefusal{Reason, Path, Detail}` so
  callers can key off drift class via `errors.Is` + `errors.As`.
  Every refusal path is exercised by a detached-worktree regression
  fixture per Wave β doctor D3 `--fix` refusal template.
- `tpatch init` amendment (`internal/cli/cobra.go` initCmd,
  Rule 19 + ADR-027 D1): after `store.Init`, calls
  `EnsureLocalGitignoreRule` and emits a `gitignore:` line in the
  init output. Refuses with mandate 2 message if `.gitignore`
  cannot be edited. The rule text `.tpatch/local/` is captured in
  the `LocalIgnoreRule` constant and printed verbatim in every
  refusal so operators can add it manually as the last resort.
- D11 redaction contract at the local→committed boundary
  (`internal/cli/session_redaction.go`, PRD §5 D11 + §8.13):
  ten forbidden content classes are checked against every
  observation summary — `secret-like-string` (OpenAI, GitHub PAT,
  AWS, Slack tokens, Bearer headers, `secret=`/`token=`/`api_key=`
  assignments), `absolute-home-path` (`/Users/*`, `/home/*`,
  `/root/*`, `C:\Users\*`), `prompt-text-marker`,
  `tool-call-argument`, `command-output-marker`,
  `stack-trace-marker`, `ide-buffer-marker`, `clipboard-marker`,
  `vector-embedding-payload` (16+ float JSON arrays), and
  `source-snippet-marker` (fenced ```<lang>``` blocks). Matched
  observations are DROPPED from the committed body (raw content
  NEVER crosses the boundary); the finding code is recorded in
  `ContextSummaryRedaction.FindingCodes` for the audit trail.
  Session labels are LOCAL-ONLY per PRD §6 D14 and scrubbed
  unconditionally, with `label` recorded in `ScrubbedFields`. If
  EVERY observation is dropped and no safe body survives, the
  writer REFUSES with `promotion_refusal_reason` set — existing
  committed summaries are left BYTE-IDENTICAL (PRD §8.12).
- Explicit opt-in promotion (PRD §5 D9): `session summarize` and
  the new `record --with-session` flag are the ONLY paths that
  write a committed summary. Auto-promotion on session stop is
  explicitly deferred to `PRD-record-context-summary`. The
  committed summary lives at
  `.tpatch/features/<slug>/artifacts/context/<ctx_id>.json` with a
  `ctx_<12hex>` content-addressed ID (sha256 over
  `{schema_version, feature, session_id, capture_mode,
  summary_hash}`).
- New `record` flags (PRD §6 D15 + §8.7 + §8.8):
  `--with-session` opts in to same-feature session read + redacted
  promotion after the recorded patch is written; `--from-session
  <cs_id>` disambiguates when multiple eligible same-feature
  sessions exist. `--from-session` REQUIRES `--with-session`; the
  mismatch is refused with a PRD §8.8 citation BEFORE any session
  lookup. Ambiguous selection without `--from-session` is refused
  per PRD §8.7.
- Cross-feature isolation (PRD §7 D18): a session for feature A
  cannot be observed by feature B's read paths. Enforced at
  `store.LoadSession(slug, cs_id)`: the manifest's `feature` field
  MUST match the directory `slug`, or `LoadSession` refuses with a
  PRD §7 D18 citation. `session list <slug-B>` returns zero rows
  for a slug-A session; `record slug-B --with-session --from-session
  cs_of_A` refuses at the load boundary. All six shipped skill
  assets (Claude, Copilot, Copilot Prompt, Cursor, Windsurf,
  Generic) document the isolation invariant, the six-mandate
  contract, and the promotion boundary in the SAME commit as the
  CLI wire-up (Rule 15, `assets/assets_test.go` parity guard now
  has 5 new required commands and 2 new required anchors).
- Wave γ scoreboard: 865 top-level tests (827 baseline + 38 new
  Wave γ tests spanning D6 refusal fixtures, lifecycle transitions,
  redaction matcher coverage, promotion boundary invariant, cross-
  feature isolation, and record-flag guards). Non-Wave-γ tests
  unchanged. `TestFeaturePatchRefreshNoByteChangeSkips` updated to
  commit the init-installed `.gitignore` before recording (Wave γ
  init amendment surfaces this hidden test-fixture assumption).

#### Wave γ rev-1 amendments

Rev-0 dual review returned a genuine SPLIT (external BLOCK ×5,
internal BLOCK ×5, one shared) with supervisor BLOCK
adjudication. Rev-1 folds all 10 findings across 7 locked slices
(R1–R7). All commits carry the Rule 18 co-author trailer; each
finding cites its PRD clause verbatim in the commit body; every
finding has an empirical CLI reproduction (Rule 20).

- R1 — F-EXT-γ-1 CRITICAL (D6 later-writer bypass). PRD §4 D6
  mandate 4 verbatim: "Writers must refuse when Git is unavailable
  or the path is not ignored." Rev-0 enforced the mandate at
  `session start` but silently skipped it at `session stop` and
  future Session-state writers. Rev-1 hoists enforcement into
  `Store.SaveSession` via a package-level
  `store.SessionIgnoreVerifier` hook wired by `internal/workflow`.
  Every Session-state writer now routes through the bottleneck.
  New table-driven `TestD6_AllWritersRefuse` enumerates every
  writer surface (session-start, session-stop,
  session-summarize --write, record --with-session); adding a new
  writer later fails the test until it goes through the enforced
  path.

- R2 — F-EXT-γ-2 HIGH (D11 hard failure). PRD §5 D11 verbatim:
  "Redaction failure is a hard failure." Rev-0 emitted a refusal
  payload but returned nil so the process exited 0. Rev-1 adds
  `cli.ErrSessionRedactionRefusal` sentinel (matches Wave β F-M1
  pattern) and wraps it via `fmt.Errorf("%w: %s", …)` when
  `opts.Write && refusalReason != ""`. JSON payload still emitted
  before the error return so downstream parsers see the record.

- R3 — F-EXT-γ-3 HIGH (label redaction). ADR-027 D3 + PRD §7 D16.
  Rev-0 persisted `--label` verbatim in `session.json`; a
  secret-shaped label would cross the local→committed boundary.
  Rev-1 adds `cli.RedactSessionLabelForStore` reusing the D11
  `forbiddenContentClasses` matcher; labels with any finding are
  dropped and a stderr notice enumerates the finding codes.

- R4 — F-EXT-γ-4 HIGH (record --from-session early-validation
  hoist). Rev-0 checked the `--from-session requires
  --with-session` mutex late — after capture, recipe generation,
  and artifact writes had already run. Rev-1 hoists the check to
  the top of `recordCmd.RunE` immediately after
  `openStoreFromCmd`; refusal leaves no partial artifacts.
  Regression: `TestRecordFromSessionRefusalLeavesNoArtifacts`.

- R5 — F-EXT-γ-5 HIGH (refuse reopen of closed/promoted session).
  PRD §3 D4 verbatim: "reopen is out of scope and valid
  transitions do not include `closed → active`." Rev-0 only
  counted ACTIVE sessions at start; content-addressing collision
  with a closed/promoted/purged session was ignored, so the
  writer would resurrect the manifest at a new state. Rev-1
  probes `LoadSession(cs_id)` after the content-addressed ID is
  computed and refuses with a §3 D4-verbatim message when the
  existing state is closed/promoted/purged.

- R6 — F-EXT-γ-6 MEDIUM + F-INT-γ-1 HIGH + F-INT-γ-2/3/4 LOW.
  F-EXT-γ-6: PRD §5 D9 rule 3 verbatim — "`--write` is the
  mutating mode." Collapsed rev-0 `--promote` flag into `--write`;
  every successful committed-summary write now also transitions
  the source session to `promoted`. F-INT-γ-1: `session purge`
  refuses when neither `--all` nor `<slug>` is given (PRD §6 D14
  mutex is "one of", not "either or neither"). F-INT-γ-2: record
  ambiguity message rewrites `--session` to `--from-session` to
  match the actual record-surface flag. F-INT-γ-3:
  `SessionIdentityInputs.RepositoryIdentity` now derives from
  `gitutil.FirstCommit` (root commit) instead of the same value
  as `BaseCommit`. F-INT-γ-4: `tpatch init` reports honest
  `created` / `appended` / `already present` verbs based on
  `workflow.LocalIgnoreStatus`, instead of always printing
  `appended`.

- R7 — paperwork (this changelog subsection, handoff refresh).
  No PRD amendment; F-EXT-γ-6 chose option (a) — collapse into
  `--write` — which requires no §5 D9 rewording.

#### Wave γ rev-1.5 amendment

Rev-1 dual review returned a second SPLIT: internal APPROVED, but
supervisor-external caught a NEW Critical residual on F-EXT-γ-1.
The rev-1 architecture routed D6 through a `Store.SaveSession`
bottleneck via `SessionIgnoreVerifier` — correctly covering every
`SaveSession` call site. But `runSessionSummarize` in
`internal/cli/session_summarize.go` called `SaveContextSummary`
(committed-lane writer) at line 96 BEFORE `SaveSession` at line
108. On D6 refusal, the orphan `ctx_*.json` was already on disk.

Rev-1.5 preflights `workflow.EnsureLocalIgnoreContract` at the
top of `runSessionSummarize` when `opts.Write == true`, ahead of
any `SaveContextSummary` call. Both enforcement points (CLI-layer
preflight + `Store.SaveSession` bottleneck) call the SAME
primitive — no divergence hazard. Regression fixture
`TestSessionSummarize_D6RefusalLeavesNoOrphanCtxArtifact` asserts
non-zero exit + empty committed context directory + source
session state remains `active` (not silently promoted).
`TestD6_AllWritersRefuse` gains a `postAssert` hook and a new
`session-summarize-write-ctx-lane` row that inspects the
committed context dir specifically — so a future unrouted
committed-lane writer would fail the forcing function until it
goes through the preflight or bottleneck. Cites PRD §4 D6
mandate 4 verbatim + PRD §5 D9→D10 promotion atomicity.

Rev-1.5 dual review: three-way concurrence. Internal + external
both independently reverted the preflight in a scratch worktree
to confirm the load-bearing empty-ctx-dir assertion genuinely
depends on the fix; both restored and re-confirmed all-green.

Two-opinion protocol scoreboard for the v0.12.0 cluster: Wave γ
produced TWO real BLOCK-caliber external catches where internal
reviewers APPROVED. The protocol did load-bearing work on this
wave.

- Wave γ rev-1 scoreboard: 876 top-level tests (baseline 865
  + 11 new rev-1 regressions covering the D6 all-writers safety-
  margin proof, D11 sentinel-error assertion, label redaction
  table, record no-partial-artifacts assertion, closed/promoted
  reopen refusal, purge no-args refusal with fs-hash invariance,
  init honest-status table, and updated existing tests that
  referenced the removed `--promote` flag). Wave α and Wave β
  surfaces (`internal/workflow/labels.go`,
  `internal/store/validation.go`, `internal/cli/status_dag.go`,
  `internal/workflow/writefile_safety.go`,
  `internal/workflow/verify.go`) untouched.

### Wave β — `write-file` preimage precondition + later-touch detection + supersession coupling

- Extended the `RecipeOperation` schema with a new optional
  `preimage_hash *string` field on `write-file` operations
  (`internal/workflow/implement.go`). Display form is
  `sha256:<64 lowercase hex>` for existing-file writes, `""` for
  new-file writes (target must not exist at apply time), or omitted
  for legacy pre-v0.12.0 recipes (accepted with a warning per
  ADR-029 D4). The pointer type is load-bearing: PRD §3.3
  distinguishes explicit `""` (new-file gate) from an omitted field
  (legacy path), which a plain `string` cannot represent. All six
  shipped skill assets — Claude, Copilot, Copilot Prompt, Cursor,
  Windsurf, Generic — document the new field in the same commit as
  the schema addition; a new `preimage_hash` parity anchor in
  `assets/assets_test.go` locks the documentation contract at test
  time (anti-drift lesson carried forward from Wave α rev-0
  F-SEXT-2).
- Apply-time preimage precondition (Slice 2, PRD AC-1/2/3/4/5/6/13,
  ADR-029 D1/D2/D3/D4/D8): a new
  `runWriteFilePreimagePrecheck` pass in `internal/workflow/
  writefile_safety.go` runs BEFORE any recipe mutation. Every
  `write-file` op is compared against its `preimage_hash`
  precondition — matching hash proceeds, hash mismatch or missing-
  file or empty-preimage-collision or malformed-hash all refuse with
  ADR-020-style inline remediation. ADR-029 D3 all-or-nothing is
  enforced: any single precondition failure short-circuits the
  entire recipe so no operation is written on drift. Hash input is
  exact file bytes (no normalization, ADR-029 D2). Diagnostics carry
  only paths, hashes, and reason codes — no file bodies (ADR-029
  D8). Legacy recipes lacking the field warn but still apply
  (ADR-029 D4). Two exported sentinels
  `ErrWriteFilePreimageMismatch` and `ErrWriteFileLaterTouch` let
  callers key off drift class via `errors.Is`. The apply CLI
  (`runApplyExecuteChecked` in `internal/cli/cobra.go`) now surfaces
  `result.Warnings` on stderr with a `⚠` prefix so the legacy-recipe
  advisory + Slice 4 supersession-downgrade note are visible.
- Apply-time later-touch detection (Slice 3, PRD AC-8, PRD §4.2,
  ADR-029 D5/D8): the same precheck pass runs a path-level scan
  asking "has a feature recorded LATER than the current feature
  (per RequestedAt ordering) touched this write-file's path?" When
  yes, the op is refused with an actionable message naming the
  culprit slug. Detection reads BOTH `patch-generations.json.
  touched_paths` (preferred deterministic artifact per PRD §4.2)
  AND `apply-recipe.json` op paths (fallback for early-lifecycle
  features without a manifest), unioned. Ties broken by
  alphabetical slug order for deterministic error output (PRD §5
  note 4). Later-touch runs alongside — not gated by — the
  preimage check so operators see BOTH classes of drift in one
  apply attempt. This is a Wave β tightening over ADR-029 D6's
  "warn-only" baseline: at apply time later-touch is refusal-class,
  blocking silent-revert scenarios (GH #1) even when the operator
  regenerated the preimage against a stale base.
- Supersession coupling (Slice 4, PRD AC-10, PRD-feature-supersession §4.5,
  ADR-029 D7): when the current recipe's feature is superseded per
  Wave α's `IsFeatureSuperseded` (healthy OR stale per §4.5.3),
  BOTH preimage-mismatch and later-touch drift severities downgrade
  from hard-reject to warning-with-note. The checks still run and
  the drift is still reported — the difference is severity class
  (Warnings not Errors, so execution proceeds). Warnings are
  suffixed with the superseder slug and cite PRD-write-file-recipe-
  safety / PRD-feature-supersession §4.5 / ADR-029 D7 verbatim so the downgrade
  is auditable. This inherits Wave α R4's runtime flip: even a
  stale-superseder scenario downgrades historical drift (the graph
  reports the stale-superseder problem separately via Wave α's
  derived label). The ACTIVE superseder is not superseded by
  anyone — its own drift remains hard-reject per ADR-029 D7 "The
  active superseder remains subject to normal refusal/failure
  semantics." Path-safety violations are NEVER downgraded (security
  boundary).
- Status flipped `Proposed` → `Accepted` on both
  [`PRD-write-file-recipe-safety`](docs/prds/PRD-write-file-recipe-safety.md)
  and [`ADR-029-write-file-recipe-safety`](docs/adrs/ADR-029-write-file-recipe-safety.md).
- References: PRD-write-file-recipe-safety, ADR-029-write-file-recipe-safety.

#### Wave β rev-1 amendments

Rev-1 folded in 2 BLOCKING + 1 MEDIUM + 2 LOW findings from the rev-0
dual review split (internal reviewer BLOCKED, supervisor-external
reviewer APPROVED-with-info; supervisor adjudicated with verbatim
ADR-029 D6 + PRD §7.2 contract text at commit `e8d351f`, siding with
the internal reading). Contract source of truth for the shipped
surface: ADR-029 D6 verbatim "Record-time later-touch detection is
warning-class in v1. Apply-time preimage mismatch is refusal-class."
+ PRD §7.2 answer to open Q2: "v1 blocks only on preimage mismatch."

- **Slice R1 (F-B1 revert):** apply-time later-touch is now warning-
  class, matching ADR-029 D6 + PRD §7.2. The rev-0 Slice 3 tightening
  that made later-touch refuse execution at apply time is reverted;
  detection stays intact and the operator still sees the drift, but
  execution proceeds. Slice 4 supersession-downgrade routing is
  preserved (superseded features carry the same downgrade suffix as
  the preimage-mismatch path so audit-trail uniformity is uniform
  across both drift classes). Rule 19 rationale: warn→refuse
  tightening is scope beyond the Accepted PRD/ADR contract.
- **Slice R2 (F-B2 AC-7):** record-time later-touch warning wired
  into the record CLI (`internal/cli/cobra.go` recordCmd RunE, after
  `AppendPatchGenerationForFeature`). Emits `⚠ later-touch warning`
  on stderr, sorted deterministically by path with alphabetical-
  first older slug per path (PRD §5 note 4).
- **Slice R3 (F-B2 AC-8):** reconcile-time later-touch warning
  attached to the OLDER (write-file owner) feature's
  `ReconcileResult.Notes` in `RunReconcile`, via a new
  `DetectReconcileLaterTouchWarningsByOwner` helper that shares the
  Slice 3 detection primitives. Warning-class per D6; reconcile does
  not refuse on later-touch (PRD §7.2).
- **Slice R4 (F-B2 AC-9):** new V-check `write_file_preimage_fresh`
  (V10) added to `RunVerify` (`internal/workflow/verify.go`) that
  scans each write-file op's `preimage_hash` against the current
  on-disk file. Effective features: SeverityBlock failure on stale
  preimage. Superseded features (per Wave α's
  `IsFeatureSuperseded`): SeverityWarn downgrade per ADR-029 D7 +
  Slice 4 supersession-controls-severity coupling. The frozen-
  vocabulary check-count grows from 10 to 11 (schema-additive);
  harness consumers may now switch on `CheckWriteFilePreimageFresh`.
- **Slice R5 (F-M1):** `ErrWriteFilePreimageMismatch` and
  `ErrWriteFileLaterTouch` sentinels are now actually returned
  (wrapped via `fmt.Errorf("%w: %s", …)`) at every drift-emitting
  route. `PreimagePrecheckResult` gains `WrappedErrors []error` and
  `WrappedWarnings []error` twin fields so `errors.Is` matches at
  the callsite; the string `Errors`/`Warnings` fields are retained
  for backward compat. The rev-0 sentinel export claim in the CHANGELOG
  above is now true rather than aspirational.
- **Slice R6 (F-L2):** the `§PRD-1-interaction` shorthand cited
  across Go code + tests + CHANGELOG bullets is replaced with the
  literal anchor `PRD-feature-supersession §4.5` (the shipped
  heading is "Reconcile interaction with write-file safety"). The
  runtime warning suffix in `appendDrift` / `appendLaterTouchWarn`
  now reads `... per PRD-feature-supersession §4.5 / ADR-029 D7`.
  A reader searching the code for the anchor now hits a real PRD
  heading.
- **F-L1 note:** the Slice 1 commit body describes the recipe
  extension using a plain `string` type. The shipped code uses
  `*string` (see the schema bullet above; the pointer is load-
  bearing per PRD §3.3). No commit rewrite (Rule 18 immutability);
  the discrepancy is doc-only and recorded here + in the handoff
  session summary for reviewer context.

### Wave α — supersedes edge kind + reconcile suppression + composable labels

- Extended `depends_on[].kind` with a third literal value `supersedes`
  alongside the existing `hard` and `soft` (ADR-011 D1 single storage
  lane preserved). Storage constant `store.DependencyKindSupersedes`,
  validation allow-list, and CLI dep parser (`<parent>:supersedes`
  shorthand) updated. All six shipped skill assets — Claude, Copilot,
  Copilot Prompt, Cursor, Windsurf, Generic — mention the new kind
  under the "Edge kinds" documentation block.
- Preserved ADR-011 D2 cycle detection semantics: `DetectCycles` is
  edge-kind-agnostic by construction, so mixed hard/soft/supersedes
  cycles (X supersedes Y + Y hard-depends X, reciprocal supersession,
  self-supersession) all fail validation with descriptive errors.
- Added four new composable derived labels via the ADR-011 D3 pattern:
  `superseded-by` (target with healthy superseder), `active-superseder`
  (superseder with resolvable target), `stale-superseder` (superseder
  itself unhealthy), `orphan-superseder` (superseder pointing at a
  missing target). Labels attach at render/status time and are stripped
  from persisted `Reconcile.Labels` via the shared `stripDerivedLabels`
  chain, mirroring freshness label persistence.
- Reconcile suppression (ADR-028 D6, PRD §3.3, PRD §4.5.3, AC-5,
  AC-11): `RunReconcile` filters superseded features from the default
  effective replay set when called with no explicit slugs. Supersession
  applies whether the superseder is healthy OR stale (rev-1 runtime
  alignment with PRD §4.5.3 clause 3 + ADR-028 D6/D8). When the caller
  explicitly names a superseded feature, it is reconciled for
  audit/repair and a historical-feature warning note is prepended to
  the `ReconcileResult`. V7 (`runClosureReplay`) skips superseded
  parents from the hard-parent closure so their recipes are not
  replayed in the shadow — historical drift stays warning-class per
  ADR-028 D8, and `stale-superseder` renders as the operator-visible
  signal that the replacement itself needs repair.
- Rev-1 corrections (post-review fold-in):
  - `superseded-by` label renders as the composite
    `superseded-by <slug>` per PRD §4.1 binding label-value contract
    (F-SEXT-1). Both text and `--dag --json` render paths carry the
    healthy superseder's slug alongside the token.
  - Supersession labels render in the PRD-locked severity-first order
    `[stale-superseder] [orphan-superseder] [superseded-by <slug>]
    [active-superseder]` per §4.3:184-188 + ADR-028 D4:63-67
    (F-SEXT-2), replacing the prior alphabetical sort. A new
    `appendLabelPreserveOrder` helper in `internal/cli/status_dag.go`
    keeps the fixed order through the render pipeline while other
    label families retain their alphabetical sort.
  - `ValidateDependencies` + `ValidateAllFeatures` reject multiple
    active superseders on the same target with a new sentinel
    `store.ErrMultipleActiveSuperseders` (F-SEXT-3 / AC-4 / ADR-028
    D5). Write-time (proposed edge) and bulk read-time
    (data-corruption path) both surface the conflict with an
    actionable message naming every conflicting superseder.
  - Stale-supersession runtime aligned with PRD §4.5.3 clause 3:
    `isFeatureSupersededIn` now returns true for stale as well as
    healthy superseders, so both reconcile default-set replay and V7
    hard-parent closure exclude the historical target regardless of
    superseder health (Internal F1 flip). The `stale-superseder`
    label continues to render as the operator-visible warning that
    the replacement needs repair.
- References: PRD-feature-supersession, ADR-028-supersession-edge-model.

## v0.11.3 — 2026-07-29 — verify V8 double-apply fix

- Fixed `tpatch verify` V8 (`post_apply_patch_replay_clean`) failing for
  correct recipe/patch pairs whose canonical `post-apply.patch` encodes
  changes equivalent to the `apply-recipe.json`. V7 previously applied
  the recipe to the shadow tree, leaving V8 to check the same-change
  patch against an already-mutated tree; the fix snapshots the
  closure-replayed baseline after parent replay and resets the shared
  shadow back to that tree before V8, so V7 and V8 each validate against
  the same closure-replayed baseline. Reproduces on v0.11.1 with a
  feature whose recipe and patch describe the same file addition/
  modification (GH #2).

## v0.11.2 — 2026-07-29 — tpatch doctor implementation

### Wave α

- Added `tpatch doctor [--dry-run] [--fix] [--json] [--check <id>]` scaffold
  with dry-run default, explicit fix mode, deterministic JSON reports, check
  filtering, summary counts, and exit codes for clean / drift / partial-failure
  outcomes.
- Implemented Wave α D1 and D2 read-only checks for feature metadata drift and
  missing or malformed `patch-generations.json`, using production store loaders
  and the `tpatch feature patch refresh <slug>` remediation string.
- Implemented D8 hard-invariant handling for invalid workspaces and per-check
  malformed-artifact isolation with path and line reporting where available.
- Added Wave α doctor coverage in workflow/CLI tests and mentioned the new
  command across all six shipped skill/prompt/workflow asset formats.

### Wave β

- Added D3 stale in-tree skill asset detection across the six `tpatch init`
  install paths, with byte-level bundled asset comparison, explicit `--fix`,
  `.orig` backups, idempotent reruns, and refusal for unrecognized user content
  or backup collisions.
- Added D7 recipe schema drift detection for feature `apply-recipe.json` files
  and installed skill recipe examples using the strict `workflow.ApplyRecipe`
  decoder shared with the asset parity guard.
- Made `--check` IDs case-sensitive and covered D3 `--fix` success/refusal exit
  semantics, including exit code 2 for partial fix failure.

### Wave γ

- Added D4 `upstream.lock` diagnostics for malformed fields, unknown fields,
  wrong scalar types, malformed SHAs, legacy branch format, stale local refs,
  and unreachable local commits without remote git state reads.
- Added D4 `--fix` normalization limited to equivalent lock formatting:
  canonical key order, quoting, line endings, and legacy `branch:
  <remote>/<branch>` separation with `.orig` backups and idempotent reruns.
- Added D5 reconcile evidence/revision artifact checks for missing modern
  evidence, pre-ADR-025 warning grace, and malformed JSONL line reporting via
  lenient loaders that preserve valid entries around corrupt lines.

### Wave δ

- Added D6 release drift detection for local git tags missing CHANGELOG entries,
  CHANGELOG release headings missing local tags, GitHub Release presence from a
  local `--release-metadata` snapshot, and explicit unknown GH Release status
  when no snapshot is provided. D6 is read-only and provides inline remediation
  guidance without GitHub API calls or auth prompts.
- Added the doctor-local `--release-metadata <file>` flag and documented it
  across all six shipped skill/prompt/workflow formats.
- **F2 fix** — D6 now gates tag-vs-CHANGELOG drift to tpatch-style release
  contexts (`## vX.Y.Z — ...`) while preserving GH Release `unknown` warnings,
  downgrades missing `CHANGELOG.md` to warning severity, and removes runtime
  remediation references to repo-local docs not installed in user workspaces.
- **Behavior change** — `tpatch reconcile review list` now reports a
  non-newline-terminated final line as a `corrupt_entries` row (exits
  non-zero) instead of silently accepting it (exit zero). Aligns the lenient
  loader with ADR-025 D11 malformed-artifact semantics. The change was
  introduced alongside doctor D5 (`internal/store/reconcile_revision.go` at
  `cffeabd`) but was not documented at Wave γ ship time; documented here for
  release-note completeness.

## v0.11.1 — 2026-07-23 — Stabilization

Post-v0.11.0 stabilization cluster addressing release-quality inconsistencies
flagged by external teams and reviewer agents. Four slices shipped
2026-07-19..2026-07-23; two-opinion review protocol continued (11 consecutive
rev cycles with three-way concurrence at final acceptance).

### Slice 1 — Asset/CLI parity fixes

- Aligned all six shipped skill/prompt/workflow apply-recipe examples with
  the canonical `ApplyRecipe` schema: top-level `feature` plus
  `operations`, with no unsupported `version` field. Extended
  `TestSkillRecipeSchemaMatchesCLI` to decode each example into
  `workflow.ApplyRecipe` with `DisallowUnknownFields` as a durable
  anti-drift guard.
- Removed the unsupported `--target <generation_id>` fixup flag from all
  shipped skill/prompt/workflow guidance; fixup targets are auto-derived
  from the current patch-generation manifest.
- Refreshed `tpatch verify` help/comment text and shipped skill summaries
  so V0-V9 are described as real checks rather than deferred Slice C stubs.
  Aligned `Short` field to `(freshness overlay)` matching shipped skills.

### Slice 2 — Reconcile docs refresh

- Rewrote [`docs/reconcile.md`](docs/reconcile.md) for the v0.11 evidence /
  revision system, covering ADR-025 D1-D13 (evidence + revision JSONL
  schemas with `re_<12hex>` / `rr_<12hex>` content-addressed IDs) and all
  9 WP-003 PRDs (reconcile pipeline pass order, blocked-verdict taxonomy
  precedence, confirmation-gate `[upstreamed-candidate]` display contract,
  `corrupt_entries` JSON envelope, path-restructure thresholds).
- Added human `evidence:` hint line description matching
  `PRD-reconcile-verdict-evidence §4` byte-for-byte.
- Corrected v0.11.0 CHANGELOG evidence-ID prefix (`ra_<12hex>` →
  `re_<12hex>`) to match production code and ADR-025 D3.
- Documented cobra persistent-flag inheritance on the reconcile subcommand
  table so operators know root flags like `--path` are available.

### Slice 3 — Release ops cleanup

- Published GitHub Releases for the five previously missing tags
  ([v0.8.0](https://github.com/tesseracode/tesserapatch/releases/tag/v0.8.0),
  [v0.8.1](https://github.com/tesseracode/tesserapatch/releases/tag/v0.8.1),
  [v0.9.0](https://github.com/tesseracode/tesserapatch/releases/tag/v0.9.0),
  [v0.10.0](https://github.com/tesseracode/tesserapatch/releases/tag/v0.10.0),
  [v0.11.0](https://github.com/tesseracode/tesserapatch/releases/tag/v0.11.0))
  using existing CHANGELOG entries as release notes.
- Added [`RELEASING.md`](RELEASING.md) documenting the three-artifact
  release lock-step (CHANGELOG entry → annotated tag → `gh release create
  --verify-tag --notes-file --latest`) with anti-drift guardrails,
  version-derivation reminder for `internal/buildinfo`, and historical
  release cadence notes.

### Slice 4 — `PRD-tpatch-doctor` paper-only draft

- Drafted [`docs/prds/PRD-tpatch-doctor.md`](docs/prds/PRD-tpatch-doctor.md)
  at `Proposed` status with D1-D8 detection clauses (feature metadata drift,
  `patch-generations.json` presence, in-tree skill assets, lock formats,
  evidence artifacts, release drift, recipe schema, hard invariants) and 29
  acceptance criteria. Safety defaults: `--dry-run` by default, `--fix`
  requires explicit opt-in, mandatory backups, idempotence, per-check
  failure isolation. Future implementation slice will ship the actual
  `tpatch doctor` command.

### ADR-027 — Capture context privacy boundary (Accepted)

- Accepted [`ADR-027`](docs/adrs/ADR-027-capture-context-privacy-boundary.md)
  establishing the strict privacy boundary for future capture-context
  features. D1 two-lane storage (committed redacted summaries + local
  private buffers), D3 mandatory pre-write redaction, D6 content-addressed
  IDs, D7 default-off high-risk capture, D10 local-first with narrow
  provider-assisted carve-out. Unlocks six blocked downstream capture
  PRDs and ADRs.

### Process artifacts (non-shipping)

- 17 dispatch-brief carry-forward rules codified (up from 15 at cluster
  start; rules 11 flag-surface accuracy and 17 totality-claim verification
  added after real user-external catches).
- Storage-substrate state-of-the-art research doc added at
  `docs/state-of-the-art/storage-substrate-and-versioned-data.md`.
- Full per-slice snapshots archived to
  [`docs/handoff/HISTORY.md`](docs/handoff/HISTORY.md).

## v0.11.0 — 2026-07-16 — WP-003 Reconcile Safety and Middle-Pass Foundation

Ships the complete WP-003 cluster: nine PRDs across four waves, all
governed by [ADR-025](docs/adrs/ADR-025-reconcile-evidence-and-revision-schema.md).
Zero schema drift, zero new lifecycle states, zero new user-facing
enforcement flags. Adds one new public CLI subcommand
(`tpatch reconcile confirm-upstreamed <slug>`) and one dev-only tool
(`internal/tools/studyvalidator/`, not in public CLI).

### Reconcile evidence + revision schema (Wave α — ADR-025 D1–D13)

- New append-only `.tpatch/features/<slug>/artifacts/reconcile-evidence.jsonl`
  recording every reconcile pass with content-addressed `attempt_id`
  (`re_<12hex>`), deterministic across re-runs. Zero wall-clock
  timestamps in persisted artifacts.
- New `reconcile-revisions.jsonl` (append-only) for revision-pass entries
  with content-addressed `rr_<12hex>` IDs and deterministic hash-based
  dedup via `ComputeRevisionID` (strips `entry_id` + drops timestamps
  from canonical hash input).
- Strict writers refuse on malformed pre-existing artifact; lenient
  loaders (`LoadReconcileEvidenceLenient`, `LoadReconcileRevisionsLenient`)
  return valid entries + `corrupt_entries` metadata (1-indexed line
  numbers) without aborting on first malformed line.
- Evidence artifact reference (`evidence_artifact`) surfaced in
  `status.json` runtime field and human `evidence:` hint at the reconcile
  render line. Deduplication of evidence hints across passes.

### File novelty classifier (Wave α — PRD 6)

- New `internal/workflow/file_novelty.go` classifier emitting
  `file_novelty` evidence with categories `clean-additive`,
  `overlap-suspect`, `unknown-novelty`. Runs alongside reconcile
  passes; consumed by blocked-taxonomy classifier (PRD 8).

### Upstreamed confirmation gate (Wave β — PRD 2)

- Adds a confirmation gate before issuing the `upstreamed` verdict.
  Reverse-apply + patch-id evidence stays `upstreamed` with
  `review_verdict=confirmed-upstreamed`; unconfirmed
  operation/provider candidates downgrade to `blocked` with
  `review_verdict=rejected-upstreamed`, recorded gate evidence,
  and a revision-pass entry.
- Human reconcile output distinguishes rejected candidates via
  `[upstreamed-candidate]` label; JSON preserves raw
  `outcome=blocked` + `review_verdict=rejected-upstreamed` for
  programmatic consumption.
- `ReviewVerdict` field added to `ReconcileSummary` (ADR-025 D8
  pre-authorized).

### Revision-pass log (Wave β — PRD 3)

- Per-attempt revision log with schema version, deterministic IDs, and
  strict-write / lenient-read semantics as above. `--json` mode on the
  `review list` surface returns a structured `corrupt_entries` array
  and exits non-zero when corruption is present (PRD §5 verbatim).
- New human commands: `tpatch reconcile review add`,
  `tpatch reconcile review list [--json]`.

### Hunk-overlap detector (Wave β — PRD 7)

- Deterministic line-range hunk-overlap pass runs after file-novelty
  on modified/mixed-additive files. Evidence uses existing ADR-025
  fields (`evidence_kind=hunk-overlap`, classification in `reason_code`,
  sanitized hunk IDs in `matched_operations`). Default `nearby-window=3`
  encoded in evidence output.

### Retirement-state audit (Wave γ-1 — PRD 4)

- New `tpatch reconcile audit-retirement <slug> [--json]` — read-only
  audit reporting stale `satisfied_by` / base SHAs, affected child
  features, `dependent-broken` label justification, and revision-pass
  linkage for retirement action. No mutation of status or dependency
  metadata.
- New `tpatch reconcile confirm-upstreamed <slug> [--json]` — the
  PRD-named trigger for auto-audit. Loads feature status, requires
  `confirmed-upstreamed` gate outcome, runs the retirement audit, and
  appends `cleanup-needed` revision-pass entries via existing
  `AppendReconcileRevision` writer. Present in both human and JSON
  reconcile output paths. All 6 skill formats + `SPEC.md` updated
  (parity guard enforced).

### Study validator (Wave γ-1 — PRD 5, dev-only)

- New `internal/tools/studyvalidator/` package (stdlib-only) validates
  reconcile case-study folders (`study.json`, `features.jsonl`,
  `hunks.jsonl`, `patches.jsonl`, `metrics.json`, `summary.md`).
  Enforces per-corrected-verdict linkage: for each
  `false_positive`/`false_negative` row in `features.jsonl`, requires a
  matching revision-pass entry (slug / verdict-id) OR a
  `local-notes.md` slug reference.
- Reports malformed JSON/JSONL with filename + 1-indexed line number.
- Not in the public `tpatch` CLI surface; optional maintainer binary at
  `internal/tools/studyvalidator/cmd/studyvalidate/`.

### Blocked-verdict taxonomy (Wave γ-1 — PRD 8)

- 8-category classifier with deterministic precedence:
  `dependency-blocked > validation-blocked > target-deleted >
  structural-conflict > edit-overlap > shifted-context > clean-additive
  > unknown-blocked`. Multi-category cases surface a primary category
  plus secondary evidence.
- Category is evidence metadata, NOT a persisted enum on
  `ReconcileSummary`. Runtime-only `BlockedCategory` +
  `RecommendedAction` fields on `ReconcileResult` (workflow struct)
  surface in JSON output alongside the unchanged raw `outcome=blocked`.
  Existing status files without category evidence continue to load and
  roundtrip.

### Path-restructure detector (Wave γ-2 — PRD 9)

- New `internal/workflow/path_restructure.go` detector emitting
  `path-restructure` evidence (`evidence_kind=path-restructure`,
  authorized in ADR-025 D4 + D13). Classifies upstream diffs as
  `prefix-move`, `prefix-split`, `target-deleted`, `mixed`, `none`, or
  `unknown` using Git name-status output.
- Threshold defaults per PRD 9 §3: prefix-split (≥3 files moved to ≥2
  distinct new prefixes); prefix-move (≥5 files moved to one new
  prefix). Config-driven via `config.yaml`; defaults documented.
- Candidate prefix output capped at 5 entries, sorted by support count
  descending then path ascending (deterministic total order).
- Integrates with PRD 8 blocked-taxonomy: `prefix-move` /
  `prefix-split` / `mixed` upgrade generic `blocked` to
  `structural-conflict`; `target-deleted` classification upgrades to
  `target-deleted` category. Runs without language parsers or provider
  integration.

### Privacy invariants (ADR-025 D10)

- Zero source bodies, transcripts, prompts, or vector artifacts in
  persisted `reconcile-evidence.jsonl`, `reconcile-revisions.jsonl`, or
  path-restructure evidence. Tests seed secrets into title / slug /
  path metadata across all waves.

### Process artifacts (non-shipping)

- Three-way review protocol (internal + supervisor-external +
  user-external) caught HIGH BLOCKERs in Wave α rev-0, Wave β rev-0,
  and Wave γ-1 rev-0 that single-review passes would have missed.
- 15 dispatch-brief carry-forward rules codified for future clusters
  (see `docs/handoff/CURRENT.md` and `docs/handoff/HISTORY.md`).

## v0.10.0 — 2026-05-23 — Wave β + Wave γ (patch-identity-metadata + patch-amend)

Bundles two slices of the WP-002 capture-and-metadata foundation cluster.
Wave α (file-claims + record-capture-modes) shipped earlier as v0.9.0.

### Patch-generations manifest (Wave β — ADR-024)

- New append-only `.tpatch/features/<slug>/artifacts/patch-generations.json`
  schema (`version: 1`) recording every patch capture per feature as a
  content-addressed `generation_id` of the form `pg_<12hex>` derived from
  patch bytes, base commit, capture mode, and pathspecs. `current_generation`
  is a monotonic integer; `generation_id` is stable across reorders.
- Zero wall-clock timestamps in the manifest — IDs are reproducible across
  machines and times.
- `git_patch_id` recorded via `gitutil.PatchID` with the `stable` algorithm
  for cross-rewrite stability.
- `refs` block is mandatory in v1 (strict-on-unknown plus refs-presence
  enforcement at load time). `PatchGeneration.Refs` is `*GenerationRefs`
  so omitted `refs` keys produce a load-time refusal rather than silent
  defaults.
- Dependency snapshots persisted per generation: each entry records the
  parent slug, kind, and the parent's `generation_id` + `git_patch_id`
  at the moment of capture.
- `record` and reconcile-driven refresh paths append a new generation
  entry. `RefreshAfterAccept` non-fatally warns to stderr (rather than
  failing the operation) when append fails for non-malformed reasons.
- `store.ErrMalformedManifest` sentinel narrows malformed-vs-I/O error
  classification: `LoadPatchGenerations` wraps JSON-decode and schema
  validation failures with `%w` and leaves I/O errors unwrapped. Workflow
  `AllowMalformedManifest` swallow is narrowed to
  `errors.Is(..., ErrMalformedManifest)` so I/O errors escape to the
  warning path.

### Patch amendment (Wave γ — ADR-026)

- New `tpatch feature patch refresh <slug>` — re-runs capture for the
  current feature and appends a generation with
  `kind: amend-refresh`. Exit 0 with no append on no-byte-change.
- New `tpatch feature patch fixup <slug> --reason "..."` — appends a
  generation with `kind: amend-fixup` referencing the previously-current
  generation via `fixup_of_generation` (auto-derived from the manifest;
  no `--target` flag). `--reason` is mandatory and persists on the entry.
- `tpatch record <slug>` (plain) classifies the resulting generation
  hybrid: `record` if no prior generation exists; otherwise
  `amend-refresh` (byte-changed re-record) or no-op (byte-identical).
- `kind ∈ {record, amend-refresh, amend-fixup}` enum landed; Wave β D8
  reservations transition to writable for `amend-refresh` and `amend-fixup`.
- Dependent-staleness gate: when a dependency's parent generation
  drifts from the snapshot captured at the child's last generation,
  `tpatch status` surfaces a `parent-generation-stale` overlay; `tpatch
  apply <slug>` and `tpatch reconcile <slug>` refuse for hard dependents
  and warn for soft dependents.
- The new gate honors the existing `features_dependencies` config
  opt-out — when the flag is `false`, dependency enforcement (both the
  existing ADR-011 gate and the new ADR-026 stale-parent gate) is a
  true no-op. Matches `internal/workflow/recipe.go:34` contract.
- `record --force-amend` remains Git-rewrite orphan-only per D8 —
  it is NOT a refresh shortcut, NOT a fixup shortcut, and continues
  to require unbroken downstream dependents.
- Metadata-only amend (D9) does not append patch generations in v1 —
  manifest identity is patch-byte boundary.
- Verify-freshness invalidation (D6): patch-content amendments
  invalidate cached verify state by hash inputs.

### Notes

- No schema version bump from v1 introduced in Wave β.
- Six skill surfaces updated by the parity guard for both Waves.
- Test count grew from 590 (pre-cluster) to 632 (post-Wave γ rev-2).
- `gofmt`, `go vet`, `go build ./cmd/tpatch`, `go test ./... -race`,
  and `go test ./assets/...` all clean at release.

### Process notes (carry-forward)

- Supervisor kickoff briefs must self-audit against binding ADRs
  before dispatch. Wave γ rev-0 briefly drifted from ADR-026 D4/D7
  on the `fixup --target` surface (fixed in rev-1).
- Briefs that reference policy ADRs (ADR-011, ADR-026) must
  enumerate config-flag opt-out contracts, not just enforcement
  semantics. Wave γ rev-1 missed the `features_dependencies`
  opt-out path for the new stale-parent gate (fixed in rev-2).
- Internal-reviewer checklist must cover explicit flag-off
  counter-scenarios for any new dependency-related enforcement.

## v0.9.0 — 2026-05-14 — Wave alpha (file-claims + capture-modes)

### Record capture modes

- `tpatch record --all` — explicit alias for the historical default
  (working-tree-all). Default `record` behavior is preserved
  byte-identical and pinned by regression test.
- `tpatch record --staged` — captures the diff from `HEAD` to the index
  using a temp index seeded with `GIT_INDEX_FILE` from `HEAD`. Refuses
  on empty index diff. Validation falls back to live-index
  `git apply --cached --check` only when temp-index setup fails (never
  silently downgrades to worktree validation).
- `tpatch record --unstaged` — captures index→worktree changes;
  untracked files are included via `git add --intent-to-add`. Refuses
  on empty unstaged diff.
- `tpatch record --claimed-only` — intersects the capture pathspecs
  with `claims.json` from the alpha-1 manifest. Refuses when the
  feature has no claims; composes with `--all`/`--staged`/`--unstaged`
  and with explicit `--files`. Empty intersection refuses.
- PRD §3.7 mutex matrix enforced pre-capture: explicit modes are
  mutually exclusive with each other, with `--from`/`--to`/`--range`,
  and with `--auto`. Pre-existing flag-pair diagnostics are preserved
  for backward compatibility; new pairs use a uniform "X is mutually
  exclusive with Y" message.
- `--staged` and `--unstaged` refuse on path overlap with the other
  layer (with refusal diagnostics) and emit a single note line for
  unrelated edits in the other layer (does not mutate the patch).
- New `## Capture Provenance` section in `record.md` with six PRD §4
  fields: `capture_mode`, `pathspecs`, `claim_ids` (the actually
  contributing subset when `--claimed-only` narrows with `--files`),
  `base_commit`, `upper_commit`, and `dirty_state` (one-line summary,
  never raw diff). Untracked-file policy varies by mode and is
  reflected in provenance. PRD: `docs/prds/PRD-record-capture-modes.md`.

### Feature claims

- `tpatch feature claim add <slug> <path...>` — declare advisory path
  claims for a feature; writes `.tpatch/features/<slug>/claims.json`
  (atomic `.tmp` + rename). Duplicate adds are idempotent and print
  `already claimed`. Reserved kinds (`glob`, `symbol`, `anchor`) and
  reserved mode `strict` are rejected with clear errors; v1 only writes
  `kind=path`, `mode=advisory`, `source=manual`. Paths under `.tpatch/`,
  installed skill surfaces (`.claude/skills/`, `.github/skills/`,
  `.github/prompts/`, `.cursor/rules/`, `.windsurfrules`), absolute
  paths, and `..`-escapes are all refused at the input boundary.
- `tpatch feature claim list <slug> [--json]` — list claims in a
  deterministic, stable-sorted order (by `claim_id`). `--json` emits
  the full manifest pretty-printed with two-space indent. Empty case
  prints `Claims for <slug>: (none)`.
- `tpatch feature claim remove <slug> <claim-id-or-path...>` — remove
  by full claim_id, by claim_id prefix of ≥ 7 hex chars (ambiguous
  prefixes error), or by exact normalized path value. Missing claims
  are a no-op with a `no such claim:` note (exit 0).
- `tpatch feature claim clear <slug>` — empties the manifest while
  keeping the file (`claims: []`, `version: 1`, `feature: <slug>`).
- Manifest schema: `{ version: 1, feature, claims: [ { claim_id, kind,
  value, mode, source } ] }`. `claim_id` is the first 12 hex chars of
  `SHA-256(feature ⧺ \x00 ⧺ kind ⧺ \x00 ⧺ value ⧺ \x00 ⧺ mode)`; no
  wall-clock timestamps anywhere on disk. PRD:
  `docs/prds/PRD-feature-file-claims.md`.

## v0.8.1 — 2026-05-13 — Wave D detector tails

### Reconcile

- `tpatch reconcile --check-applied-only <slug>` — read-only patch-id sweep; exit 0 on upstream match, 2 on no match. Forces phase 1.5 even when `patch_id_detector_enabled` is false.
- `tpatch reconcile --auto-drop-merged <slug>` — opt-in; on phase-1.5 match, removes the feature from the DAG (ADR-011 cascade) and preserves `Tpatch-CVE` / `Tpatch-Slug` trailers in the removal-commit message.

### Skill assets

- **Skill-doc references are self-contained** — the six shipped skill
  surfaces (Claude, Copilot, Copilot Prompt, Cursor, Windsurf, Generic
  workflow) no longer reference repo-relative `docs/*.md` paths. The
  `docs/land.md` and `docs/reconcile.md` "see further" pointers (and
  the equivalent `docs/adrs/ADR-010-...md` pointer) have been replaced
  with concise inline action snippets covering the land flow's record +
  safe-stage + four-trailer commit composition and the reconcile flow's
  clean-tree preflight + mutating-operation note (re-run `tpatch record`
  after). A new `TestSkillDocReferencesAreSelfContained` parity guard
  with 8 probe sub-tests prevents reintroduction of repo-relative
  `docs/*.md` references (matching bare, `./`, `../`, and `/` prefixed
  forms; URL-prefixed references like `https://`, `http://`, `file://`
  are allowed). PRD: `docs/prds/PRD-skill-doc-strategy.md`. ADR:
  `docs/adrs/ADR-020-skill-doc-references.md`.

## v0.8.0 — 2026-05-14 — M17 boundary-capture cluster

### Wave C

- **`tpatch land <slug>`** — new flagship verb that composes
  `record` (unless `--no-record`) with safe path-set staging and a
  single Git commit carrying the locked four-trailer block:
  `Tpatch-Feature`, `Tpatch-Patch-SHA`, `Tpatch-Recipe-SHA`,
  `Tpatch-Base-Commit`, followed by the repo `Co-authored-by:` trailer.
  The path set is computed deterministically from
  `git apply --numstat post-apply.patch` plus any dirty paths under
  `.tpatch/features/<slug>/`, plus the two named global metadata files
  (`.tpatch/upstream.lock`, `.tpatch/FEATURES.md`) **only when the
  embedded `record` step modified them**; operator-drifted globals are
  carved out (left dirty + stderr note — see Wave C rev-3 entry below).
  Any other dirty path is an "extra" and the
  command refuses unless `--allow-extra-paths` is passed (warn + stage).
  Preflight (PRD §3.2) refuses on conflict markers, `*.orig`/`*.rej`
  leftovers, mid-merge state, or hard-parent mismatch. The new HEAD's
  SHA is intentionally NOT written back to `apply.base_commit`
  (PRD F2 / ADR-019); `Tpatch-Feature` is the sole feature↔commit
  binding. Subject derivation precedence: `--message` >
  `spec.md` H1 > first non-empty `request.md` line > fallback
  `tpatch land: <slug>`. New flags: `--message`, `--no-record`,
  `--auto`, `--from`, `--allow-extra-paths`, `--dry-run` (and
  `--files` / `--allow-collision` forwarded to the embedded `record`
  step via `embedRecord`). The `--dry-run` contract (PRD §3.5) is non-mutating
  and prints the would-be subject, trailers, path set, and extras
  classification computed from existing artifacts. Pre-commit hook
  failures surface `git`'s diagnostics verbatim and the recovery hint
  `re-run with --no-record after fixing the hook`. PRD:
  `docs/prds/PRD-tpatch-land.md`. ADR: `docs/adrs/ADR-019-tpatch-land-trailer-block-schema.md`.
- **Wave C rev-3 — global metadata carve-out (contract revision)** —
  `land`'s "working tree clean" post-condition is qualified to "clean
  with respect to feature scope". The two named global metadata files
  `.tpatch/upstream.lock` and `.tpatch/FEATURES.md` MAY retain
  unrelated operator drift after a successful `land`; in that case
  `land` emits a one-line stderr note per file
  (`note: leaving <path> dirty (operator drift outside feature scope;
  not staged)`) and leaves the file dirty in the working tree. The
  carve-out is bounded to those two files, no flag widens it. PRD
  §3.3 step 3 / §3.6 / §6 ac.6 amended; rationale and rejected
  alternatives in `docs/adrs/ADR-021-tpatch-land-global-metadata-carve-out.md`.
  No behavioral code change vs. rev-2 except the canonical note
  string (now pinned by `TestLand_DoesNotStageUnrelatedDirtyMetadata`).

### Wave D

- **Phase-1.5 deterministic patch-already-upstream detector
  (default-OFF)** — `tpatch reconcile` gained a new fast-path slotted
  between phase 1 (reverse-apply) and phase 2 (operation-level)
  evaluation. When enabled, it computes `git patch-id --stable` for the
  feature's `post-apply.patch` and walks the `(upstream.lock.commit,
  upstream-tip]` range looking for a matching upstream commit. On match,
  the verdict short-circuits to `ReconcileUpstreamed` with
  `Phase="phase-1.5-patch-id-match"`, the matching SHA replaces
  `UpstreamCommit`, and phases 2/3/4 are skipped — including any
  provider semantic call. Conservative by design: phase 1.5 never
  *flips* a non-merged verdict to merged and never overrides phases
  2-4 on no-match; tooling failures are surfaced as a one-line note
  and the reconcile continues. **Gated behind
  `Config.PatchIDDetectorEnabled` (default `false`).** When the flag
  is off (the v0.8.0 default), reconcile behaviour is byte-identical
  to pre-Wave-D: phase 1.5 is silently skipped, `PatchIDMatch` never
  populates, and `reconcile-session.json` round-trips unchanged. New
  flat YAML config keys: `patch_id_detector_enabled: true|false`
  (default false) and `patch_id_scan_limit: <int>` (default 5000,
  PRD §5.2). New types: `store.PatchIDMatch`,
  `store.ReconcileSummary.PatchIDMatch` (`omitempty`). New primitives:
  `gitutil.PatchID`, `gitutil.CommitPatchID`, `gitutil.RevListInRange`.
  Workflow: `internal/workflow/patch_id_detector.go`. PRD acceptance
  criteria not implemented in this wave: the optional CLI surfaces
  `--check-applied-only` (PRD §3.2) and `--auto-drop-merged` (PRD §3.3)
  remain on the backlog — the deterministic primitive ships first so
  the user-facing flag work can build on stable foundations. PRD:
  `docs/prds/PRD-patch-already-upstream-detector.md`.

- **Rev-1 fix: phase-1.5 now reads the canonical `post-apply.patch`
  directly (PRD §5.1)**. The initial Wave D landing reused the legacy
  `patch` variable in `internal/workflow/reconcile.go`, which prefers
  `incremental.patch` for multi-feature derivation (GAP 4). On a
  feature with both artifacts where upstream absorbs only the
  incremental subset, this caused phase-1.5 to false-positive a
  `[upstreamed]` retire path. The detector now loads
  `artifacts/post-apply.patch` separately for the patch-id sweep; if
  the canonical artifact is missing or empty, phase-1.5 fail-soft
  skips with a one-line note and reconcile falls through to phase 2.
  The legacy `patch` variable used by phases 2/3/4 is unchanged.
  Regression coverage: `TestPatchIDDetector_PrefersCanonicalOverIncremental`
  (negative — incremental subset matches upstream but canonical does
  not) and `TestPatchIDDetector_CanonicalMatchesEvenWhenIncrementalDiffers`
  (positive — canonical matches even when an unrelated incremental is
  present). Default-OFF behaviour is unchanged.

### Wave B

- **Record-time canonical patch collision detection** — `tpatch record`
  now scans every existing feature's `artifacts/post-apply.patch`
  before persisting the new canonical patch. Byte-identical
  cross-feature matches are refused by default with a diagnostic that
  lists each colliding slug, hash prefix, byte count, and file count;
  recovery hints are tailored to the capture mode (working-tree, `--from`,
  `--commit-range`, `--auto`) and point at `--files` and either
  `--from` or `--auto` as appropriate. The refusal happens before any
  artifact is written, so the colliding feature directory stays clean.
  Override the refusal with `--allow-collision "<reason>"` — the
  reason is mirrored to stderr and persisted in `record.md` under a
  "Collision Override" section. Same-feature re-records with identical
  bytes are treated as deduplication: the canonical artifact is
  rewritten in place and the numbered `patches/NNN-record.patch`
  audit snapshot is skipped with a one-line note. Same-feature
  re-records with changed bytes continue to append numbered snapshots
  as today. Empty captures skip the scan entirely (PRD §4 step 0).
  Numbered audit snapshots under `patches/` are intentionally not
  scanned — only the canonical `artifacts/post-apply.patch`
  participates (PRD §7). New CLI flag: `--allow-collision <reason>`.
  New primitive: `gitutil.PatchSignature(patch) (sha256Hex, bytes)`,
  reusable by future `tpatch patches --collisions`. PRD:
  `docs/prds/PRD-record-collision-detection.md`.

### Fixed (Wave A1 revision-1)

- **`record --auto` empty-capture false-green** — when a `--files`
  pathspec filtered the auto-inferred range down to zero textual diff,
  the command previously printed "No changes to record in the specified
  range" and exited 0, silently advancing the feature to applied state
  with an empty patch. Now refuses with a diagnostic naming the
  inferred range, ahead-count, the pathspec used, and a recovery hint
  (drop `--files`, widen the pathspec, or supply explicit
  `--from`/`--to`). Explicit `--from`/`--to` empty ranges keep the
  legacy success semantic so harness scripts probing ranges are not
  broken.
- **`record --auto` lock-fallback policy** — a populated-but-bogus
  `.tpatch/upstream.lock` (e.g. `remote: bogus`, `branch: missing`,
  empty commit) previously hard-refused with "populated but no field
  resolves to a commit reachable from HEAD". Per PRD-record-auto-base
  §3.2 step 5, "empty or unusable" lock content must trigger discovery
  of `refs/remotes/upstream/HEAD` / `refs/remotes/origin/HEAD` /
  conventional refs. The fallback predicate now treats unresolvable
  lock fields as unusable, emits a one-line warning
  (`record --auto: upstream.lock unusable (<reason>); falling back to
  discovery`), and only re-raises the populated-but-no-field-resolves
  refusal if discovery itself also fails.

### Added

- **`tpatch record <slug> --auto`** — opt-in baseline inference for the
  committed-range capture mode. Resolves the lower bound from
  `.tpatch/upstream.lock` (direct ancestor wins), falls back to
  `git merge-base` when the lock commit is on a divergent branch, and
  discovers a default upstream candidate (`refs/remotes/upstream/HEAD`,
  then `refs/remotes/origin/HEAD`, then conventional
  `upstream/main` / `origin/master` only when exactly one resolves) when
  the lock is empty. Prints the chosen base, source label, ahead count,
  and the equivalent `--from` command, then captures
  `<base>..HEAD` (capped by `--to` if given). Refuses ambiguous merge-base
  fallbacks (>1 commit), ambiguous multi-candidate discovery, dirty
  trees, and `--auto` + `--from` / `--auto` + `--commit-range`
  combinations. Persists the resolved lower bound in
  `status.apply.base_commit` for all committed-range modes (PRD-record-auto-base).
- **Shared `internal/store/upstream_lock.go` parser** (`LoadUpstreamLock` /
  `ParseUpstreamLock`) — zero-dep YAML-extraction primitive consumed by
  `record --auto` (Wave A1) and, when Wave A2 lands, the reconcile lock
  guard. Mirrors the flat-scalar pattern used by `parseYAMLConfig` for
  `.tpatch/config.yaml`.
- **`gitutil.SymbolicRef`** and **`gitutil.CommitCountInRange`** —
  thin git wrappers used by the auto-base inference.
- **6 skill surfaces** updated: the "before you run anything" preflight
  now recommends `tpatch record <slug> --auto` as the first-choice
  recovery path when feature edits have already been committed; explicit
  `--from <base>` remains documented as the fallback when `--auto`
  refuses (ambiguous merge-base or empty lock).

### Changed

- `record` now persists `status.apply.base_commit` as the resolved
  lower bound for **all** committed-range modes (`--auto`, `--from`,
  `--commit-range`), aligning persisted metadata with the canonical
  `artifacts/post-apply.patch` per `docs/feature-layout.md`. Working-tree
  capture continues to store `HEAD` (PRD §3.3).
- The empty-clean-tree refusal diagnostic now points at `tpatch record
  <slug> --auto` as the preferred recovery path, with `--from <base>`
  as the explicit fallback.
- `record.md` provenance grew **Capture mode**, **Base commit**, **Upper
  bound**, and **Pathspecs** lines (PRD §3.3 example).

### Wave A2 — reconcile upstream-lock validation guard

#### Added

- **`tpatch reconcile` upstream-lock validation guard** (PRD-reconcile-lock-guard).
  Every reconcile invocation now classifies `.tpatch/upstream.lock` into
  one of five states (Valid, Empty, Missing, Stale, Skipped) and applies
  an independent policy from the existing dirty-tree gate:
  - **Valid** → silent.
  - **Empty / Missing** → one-line warning, then proceed (the v0.6 init
    scaffold default is Empty; refusing first-reconcile on every fresh
    repo would be hostile).
  - **Stale** (recorded `commit:` is not an ancestor of
    `<remote>/<branch>` HEAD, or does not resolve at all, or the lock is
    partial) → block-style refusal with `STALE-COMMIT` / `STALE-RESOLVE`
    / `STALE-REF` sub-cause and a three-option recovery hint
    (`git fetch <remote>` / `--allow-stale-lock` override / different
    `--upstream-ref`).
  - **Skipped** (`--upstream-ref` resolves to a different symbolic
    ref-name than the lock keys on, compared via
    `git rev-parse --symbolic-full-name` rather than SHA equality so two
    branches at the same commit still classify as different keys) →
    informational note, proceed.
- **`--allow-stale-lock` flag** on `tpatch reconcile`. Bypasses the new
  lock-guard for one invocation only — no persistent suppression.
  Mirrors `--allow-dirty` in shape but composes independently; neither
  flag implies the other (clean tree + stale lock requires only
  `--allow-stale-lock`; dirty tree + valid lock requires only
  `--allow-dirty`).
- **Legacy lock read-side tolerance**: locks written by the pre-v0.7
  `updateUpstreamLock` (with `branch: upstream/main`) are read as if
  they had been written correctly (`branch: main`) so v0.6 repos do not
  refuse on day one. The next successful reconcile overwrites the file
  in the v0.7 normalized shape, eliminating the legacy case after one
  reconcile cycle per repo.
- **`gitutil.SplitUpstreamRef`** helper plus extension fields
  (`LockState`, `LockDiagnostic`) on `gitutil.ReconcilePreflight`. The
  existing `gitutil.PreflightReconcile(repoRoot)` single-arg signature
  is preserved verbatim; new callers use the sibling
  `gitutil.PreflightReconcileWithOverride(repoRoot, upstreamRefOverride)`
  to thread `--upstream-ref` into the classifier.

#### Fixed

- **`updateUpstreamLock` writer normalization** (PRD-reconcile-lock-guard
  §5.3; bundled with the guard as a precondition for it to function).
  The pre-v0.7 writer at `internal/workflow/reconcile.go:599-604`
  hard-coded `remote: upstream` regardless of the operator's real
  remote and interpolated `branch: %s` with the full upstream ref
  (e.g. `branch: upstream/main`). The lock-guard's ancestry check would
  have reassembled `<lock.remote>/<lock.branch>` as
  `upstream/upstream/main` — a ref that does not resolve — and refused
  every populated lock on day one. The writer now splits the upstream
  ref into the correct `(remote, branch)` pair, populates the
  decorative `url:` from `git remote get-url`, and refuses to clobber
  the lock with malformed input (zero or more-than-one slash) so a
  bad ref leaves the previous lock untouched.

## v0.7.0 — 2026-05-10 — feat-amend-dependent-warning

Continuation of M15 W3 freshness overlay. Adds detection + warning for the
classic failure mode where `git commit --amend` (or `git rebase`) on a commit
referenced by a downstream feature's `satisfied_by` or `base_commit` silently
orphans the dependent feature.

### Added

- **`tpatch status` — `dependent-broken` derived label.** Walks every active
  feature.yaml, collects every `apply.base_commit` and
  `dependencies[].satisfied_by` SHA, and checks reachability via
  `git merge-base --is-ancestor`. Composable with M15 W3 freshness labels per
  ADR-013. JSON output adds `"dependent_broken": true` plus
  `"broken_refs": [{"kind","sha","feature"}]` per affected feature.
- **`tpatch record --force-amend` flag.** When `tpatch record` detects an
  amend shape (current HEAD's parent equals reflog `HEAD@{1}`'s parent), it
  checks whether the amended-away SHA is referenced by any downstream feature
  and aborts by default with a clear error listing the orphaned features.
  `--force-amend` bypasses the gate (with a warning still printed to stderr).
- **6 skill surfaces** updated with a troubleshooting note for the
  `dependent-broken` label. New parity-guard anchor
  `dependent-broken/troubleshoot-line` locks the surfaces to the message.

### Implementation notes

- New `internal/store/dependents.go` houses `CollectDependentSHAs`,
  `IsAmendBreaking`, and `CollectBrokenRefs`; reused by both `status` and
  `record`.
- New `internal/gitutil/RevParse` wraps `git rev-parse --verify --quiet` so
  the record amend gate can probe `HEAD@{1}` without erroring on a missing
  reflog (fresh clone, single-commit history, …).
- 5 new tests cover record-refusal, `--force-amend` bypass, status label
  emission (text + JSON), and the broken-base-commit edge case.

### Fixed (revision-1)

- **`status --dag` and `status --dag --json` now emit `dependent-broken`.** The
  initial v0.7.0 commit wired the new derived label only into the non-DAG
  status renderers; the DAG renderers (`renderNodeLineWithFreshness` and
  `writeDAGJSON`) bypassed it, so users running `tpatch status --dag` or
  consuming `--dag --json` did not see the new label. The DAG renderers now
  receive the broken-refs map collected by `store.CollectBrokenRefs` and
  overlay `LabelDependentBroken` via the existing `appendLabel` helper. The
  DAG JSON node shape gains `dependent_broken` and `broken_refs` fields
  matching the non-DAG `--json` contract.
- **Plain-text `dependent-broken` status line now coalesces per feature.** The
  initial commit emitted one line per broken ref, producing duplicate output
  when a feature referenced the same rewritten SHA via both `apply.base_commit`
  and `satisfied_by`. Now exactly one line per affected feature, listing all
  broken abbrev SHAs (deduped + sorted).

## v0.6.4 — 2026-05-10 — M16 (operator polish, completion)

Final M16 release. Closes Slice 3 of the operator-polish bundle by
unifying `feat-apply-default-execute` and
`feat-skills-apply-auto-default`: the CLI default has been
`--mode auto` (which runs `prepare → execute → done` as a single
verb) since v0.6.0, but the 6 shipped skill surfaces still
documented `apply --mode execute` as the canonical invocation in
their lifecycle diagrams. This release closes that docs/skills gap so
agents reading the skills now see the simpler `tpatch apply <slug>`
form first, with the four-mode ladder preserved as an advanced /
state-machine fallback.

### Changed

- **All 6 skill surfaces now recommend `tpatch apply <slug>` (no
  explicit `--mode`) as the canonical user-facing invocation.** The
  Phase Ordering tables in `assets/skills/claude/tessera-patch/SKILL.md`,
  `assets/skills/copilot/tessera-patch/SKILL.md`,
  `assets/prompts/copilot/tessera-patch-apply.prompt.md`,
  `assets/skills/cursor/tessera-patch.mdc`,
  `assets/skills/windsurf/windsurfrules`, and
  `assets/workflows/tessera-patch-generic.md` were updated so the
  `implementing → applied` row reads `tpatch apply` instead of
  `tpatch apply --mode execute`. The advanced-fallback row
  (`tpatch apply --mode started / edit / --mode done`) is preserved
  and now explicitly tagged `(advanced)`. Path-safety prose
  (`EnsureSafeRepoPath` aborts) and `created_by`-gate prose
  (v0.6.0 hard-parent enforcement) intentionally retain the explicit
  `apply --mode execute` reference because they describe what the
  execute *phase* enforces, not how to invoke apply — `auto` runs the
  same execute phase, so the semantics are unchanged.

### Added

- **Parity-guard anchor `apply-default-auto/simple-invocation`** in
  `assets/assets_test.go`. The literal byte sequence
  `tpatch apply <slug>` is now required to appear in every shipped
  skill surface. This locks the simplified one-verb invocation
  in across all 6 surfaces and prevents future drift back to
  `apply --mode execute` in invocation-recommendation prose. The
  anchor only asserts that the simple form is present; it does not
  forbid the four-mode ladder, which remains documented as the
  advanced state-machine path.

### Fixed

- **Parity-guard anchor for `tpatch apply <slug>` strengthened**
  (revision-1 of v0.6.4, external supervisor finding on `eab2c3c`).
  The original `apply-default-auto/simple-invocation` anchor used
  `strings.Contains` and false-passed on the copilot prompt
  (`assets/prompts/copilot/tessera-patch-apply.prompt.md`) and the
  generic workflow (`assets/workflows/tessera-patch-generic.md`):
  both surfaces lacked a true standalone `tpatch apply <slug>`
  recommendation but did contain `tpatch apply <slug> --mode done`
  inside an advanced-fallback example, which satisfied the substring
  check. The anchor is now a regex
  (`(?m)tpatch apply <slug>(?:\s*$|\s+[^-\s]|`+"`"+`)`) that rejects
  substring matches inside advanced-mode continuations such as
  `tpatch apply <slug> --mode done`. The two affected surfaces had
  their Phase Ordering rows updated to carry the genuine standalone
  form (`implementing → tpatch apply <slug> → applied`), so the
  v0.6.4 prose claim that all 6 surfaces recommend the simple form
  is now true at the docs level *and* enforced at the test level.

### Notes

- No CLI behavior change. `internal/cli/cobra.go` still defaults
  `--mode` to `auto`, the four-mode ladder
  (`prepare`, `started`, `execute`, `done`) remains fully usable,
  and `auto` mode still runs `prepare → execute → done` end-to-end.
  This release is documentation/skills-only.

## v0.6.3 — 2026-05-10 — M16 (operator polish, partial)

Polish release. Slice 2 of the M16 bundle ships now;
`feat-apply-default-execute` (Slice 3) deferred to v0.6.4.

### Fixed

- **`tpatch record` no longer corrupts captured patches whose final
  hunk line ends in trailing whitespace** (Slice 2 —
  `bug-record-roundtrip-false-positive-markdown`). Markdown
  blockquote inserts of the form `> [!CAUTION]` whose body terminated
  in a `> ` continuation line (trailing space) had that space eaten
  by an over-eager `strings.TrimSpace` in `gitutil.CapturePatchScoped`
  / `CapturePatchFromCommitsScoped`. The corrupted patch then
  (correctly) failed `git apply --reverse --check`, surfacing as a
  misleading "patch does not round-trip against working tree" warning
  in `tpatch record`. Worse, the corrupted patch was also persisted
  to `patches/NNN-record.patch`. Capture now only normalizes the
  trailing-newline count and preserves all content bytes, including
  trailing whitespace on the final hunk line.

## v0.6.2 — 2026-05-10 — M15 Wave 3 (verify-freshness rollout complete)

Final M15 release. Adds `tpatch verify` — a freshness-overlay verb
that runs ten ordered structural checks (V0–V9) against a feature's
recipe, intent files, dependency graph, and shadow-replay
reconstruction, then writes a small `Verify` sub-record on
`status.json`. Composes with the existing reconcile-label vocabulary;
the lifecycle state is never mutated by verify.

PRD: [`docs/prds/PRD-verify-freshness.md`](./docs/prds/PRD-verify-freshness.md)
· ADR: [`docs/adrs/ADR-013-verify-freshness-overlay.md`](./docs/adrs/ADR-013-verify-freshness-overlay.md)
· Slice landing plan: [§9 of the PRD](./docs/prds/PRD-verify-freshness.md#9-implementation-slices).

### Added

- **`tpatch verify <slug>`** (Slices A + C) — runs the V0–V9 freshness
  overlay against a single post-apply feature. Writes a minimal
  `Verify` record (`verified_at`, `passed`, `recipe_hash_at_verify`,
  `patch_hash_at_verify`, `parent_snapshot`) to `status.json`. Emits
  a 10-check report on `--json` stdout. `--no-write` runs every check
  but skips persistence. `--quiet` suppresses per-check output. Exit
  codes: `0` passed, `2` for every failure mode (verdict failed,
  refused pre-apply state, V0 abort, missing slug, non-tpatch
  workspace), `1` reserved for generic CLI usage errors.
- **Hard-parent topological closure replay (V7/V8)** — verify
  reconstructs the closure of hard parents in a `gitutil.CreateShadow`
  worktree before replaying the target recipe and `git apply
  --check`-ing the captured patch. Soft parents do NOT contribute to
  the closure (same rule as the apply gate). Single shadow allocation
  per verify run; pruned on exit regardless of verdict (ADR-013 D7).
- **Four derived freshness labels** (Slice B) — `never-verified`,
  `verified-fresh`, `verified-stale`, `verify-failed` are derived at
  read time inside `composeLabelsFromStatus` and surfaced by
  `tpatch status` / `--dag` / `--json`. Pure read-time computation;
  no persisted transitions.
- **`amend` invalidates freshness on recipe touch** (Slice B) — when
  the bytes of `apply-recipe.json` change OR when `recipe_sha256` no
  longer matches `Verify.RecipeHashAtVerify`, `amend` clears the
  `Verify` record so the next read derives `never-verified`. Intent-
  only amends preserve. `amend --state tested` is rejected: there is
  no `tested` lifecycle state under the freshness-overlay model.
- **`tpatch verify --all`** (Slice D) — aggregate runner that walks
  every tracked feature in topological order (`store.TopologicalOrder`
  Kahn primitive; lex tie-break) and dispatches each post-apply
  feature through the unchanged single-feature `RunVerify` entry
  point. Pre-apply features (`requested`, `analyzed`, `defined`,
  `implementing`, `reconciling`, `reconciling-shadow`) are reported
  with a `skipped: pre-apply` row at their topo position; V0 is
  **not** invoked for skipped features and no `Verify` record is
  written. Aggregate footer counts {passed, failed, skipped, error};
  exit `2` if any feature failed or errored (skips alone do not flip
  the gate). `--json` emits
  `{schema_version, features: [...], summary: {...}}`.
- **§4.4 freshness bullet rolled to all 6 skill surfaces** (Slice D)
  — Claude, Copilot, Copilot Prompt, Cursor, Windsurf, and the
  generic workflow now ship the verbatim "Verify before composing."
  paragraph plus a one-line `verify --all` pointer. Anchors enforced
  by the parity guard.
- **`assets/assets_test.go` parity-guard extension** — two new anchor
  substrings (`Verify before composing.` and `tpatch verify --all`)
  must appear in every shipped skill format. Existing anchors
  preserved; the guard fails the moment any of the six surfaces
  drops or paraphrases the bullet.
- **`docs/dependencies.md` cross-link to verify** (Slice D) — short
  paragraph in the "Apply-time semantics" section explaining that
  hard dependencies are also the input to verify's V7/V8 closure
  replay; soft parents are not.

### Changed

- Skill assets gain a new `## Verify (freshness overlay)` section
  immediately after the lifecycle/phase-ordering block. No existing
  CLI-command anchors were dropped.
- `CHANGELOG.md` now documents the v0.6.2 release per Slice D's
  scope; v0.6.1 entry is unchanged.

### Notes

- **Out of scope for v0.6.2** (deliberately): provider calls (verify
  is offline by construction); state transitions (verify never
  mutates `FeatureState`); apply-gate consultation of freshness (the
  gate stays pure-lifecycle, ADR-013 D2); `--shadow` flag (rejected
  by design); `tpatch test` integration as a freshness producer
  (deferred to `feat-tested-state-test-producer`); recipe-op JSON
  schema additions (frozen); `verify --all` interaction with the
  `--shadow` lifecycle (no shared shadow primitive between aggregate
  runs and the per-feature V7/V8 closure replay — each feature
  allocates its own shadow inside `RunVerify` and prunes on exit).
- **Backward compatibility.** A v0.6.1 repo that never runs
  `tpatch verify` round-trips `status.json` byte-for-byte identical;
  the `Verify` field is `omitempty`-marshalled (ADR-013 D4).
- **No new external Go dependencies.** stdlib + `cobra/pflag` only.
- **Source-truth guard preserved.** Verify reads
  `status.Reconcile.Outcome` for V9; never any artifact under
  `artifacts/reconcile-session.json` (ADR-010 D5 / ADR-011 D6).

## v0.6.1 — 2026-04-27 — M15 Stabilization (Wave 1 + Wave 2 + fix-pass)

User-facing stabilization release. Seven backlog items + a four-finding fix-pass against the merged surface. No schema, ADR, or default-behavior changes — `v0.6.0` repos round-trip byte-identical and behave the same except where explicitly noted.

### Added

- **`tpatch define <slug>` accepts `spec` as an alias** (`internal/cli/cobra.go`). Lifecycle commands enumerated in skill assets gain the alias too. Backwards compatible: `define` is unchanged.
- **`tpatch record <slug> --files <pathspec>...`** narrows the captured patch to the supplied pathspecs (`internal/cli/cobra.go`, `internal/gitutil/gitutil.go::CapturePatchScoped`). `--files` is mutually exclusive with `--from`; the empty-pathspec path is byte-identical to the historical full-tree capture. Companion `gitutil.CaptureDiffStatScoped` keeps `post-apply-diff.txt` and `record.md` scoped to the same pathspecs (no metadata leak).
- **`tpatch record <slug>` autogenerates `apply-recipe.json`** from the captured patch (`internal/workflow/recipe.go`). Default produces a fresh recipe alongside the patch; existing recipes are preserved unless the file/op-set has drifted, in which case a `recipe-stale.json` sidecar is emitted with a stderr warning. `--regenerate-recipe` opts into overwriting. `--no-recipe-autogen` disables generation entirely. The recipe-op JSON schema is unchanged: file deletions are not in the schema today, so they are skipped during autogen with a stderr note (a future ADR is required to add a `delete-file` op).
- **Validation: `satisfied_by` reachability + 40-hex contract.** `internal/store/validation.go` now refuses to persist a `satisfied_by` value that is not a 40-character hex SHA *and* not reachable from `HEAD`. Sentinel errors `ErrSatisfiedByMalformed` and `ErrSatisfiedBySHANotReachable` make the failure mode explicit. Closes the M14.1 deliberate limitation (any well-formed hex was accepted) and the M15-W2 review F1 contract drift (validation accepted reachable short SHAs that the apply-time gate would reject later).
- **Cross-platform user-shell selection.** New `internal/workflow.UserShell()` helper picks `sh -c` on Unix and `cmd /C` on Windows. Used by the `test_command` runner, the syntax-check gate, and `tpatch test`. Companion `shellQuoteFor(goos, p)` quotes `{file}` substitutions with the right convention for the chosen shell (single-quote on Unix, double-quote with `""` doubling on Windows). Unix behavior is byte-identical.
- **Skill assets ship valid YAML frontmatter.** `assets/skills/copilot/tessera-patch/SKILL.md` and `assets/skills/claude/tessera-patch/SKILL.md` now begin with a `---`-delimited frontmatter block (`name`, `description`). The Copilot CLI / Claude Code skill loaders that previously rejected the files with "missing or malformed YAML frontmatter" now accept them. Skill body is unchanged; parity guard (`assets/assets_test.go`) holds.

### Changed

- **`tpatch record` now detects post-record drift** between the captured patch and any pre-existing recipe (file-set comparison). Drift triggers a `recipe-stale.json` sidecar plus a stderr warning rather than overwriting silently. Same-files-different-content is intentionally below the floor (file-set drift only); deeper drift detection is deferred to a follow-up.
- **`gitutil.CapturePatchScoped` surfaces git errors when called with explicit pathspecs.** Previously any `git diff` failure was collapsed into an empty patch, then `recordCmd` reported the generic "captured 0 bytes" diagnostic. Empty pathspecs preserves the historical tolerant behavior the unscoped capture path has always relied on.

### Notes

- **Apply-time dependency gate is unchanged.** It still does the cheap 40-hex regex check; reachability lives in validation. The two layers now enforce the same value space (defense-in-depth) and validation refuses to persist anything reachability would later reject.
- **Hookable seam pattern.** Two new package-level vars (`store.isAncestor = gitutil.IsAncestor`, `workflow.userShellFor`) keep unit tests free of real git/shell calls. Convention for future external-command call sites.
- **Recipe-op JSON schema unchanged.** The schema does not include a `delete-file` op; autogen skips deletions and warns. Adding the op type requires an ADR and a parity-guard update. Flagged for a future wave.
- **Source-truth guard (ADR-011 D6) preserved.** No new readers of `artifacts/reconcile-session.json`. `status.Reconcile.Outcome` remains the authoritative machine-readable reconcile result; `artifacts/post-apply.patch` remains the reconcile authority for replay.
- **No new external Go dependencies.** stdlib + `cobra/pflag` only.
- **Backward compatibility.** A v0.6.0 repo with no `--files`, no `spec` alias, no autogen interaction, and a Unix shell behaves byte-identical. Repos that already declared a `satisfied_by` short SHA will fail validation on next status — fix by replacing with the full 40-hex SHA (this was a save-now/fail-later path before; now it fails at edit time, which is the intended contract).
- **Out of scope for v0.6.1** (deferred to Wave 3 / later): `tpatch verify <slug>`, `tested` lifecycle state, code-presence reconcile verdicts, fresh-branch reconcile mode, recipe-op schema extension for deletions.



First user-facing release of the feature-dependency DAG. Features can now declare hard / soft parents; apply, reconcile, status, and remove all observe the graph. Default-on (toggle via `features_dependencies: false`). PRD: `docs/prds/PRD-feature-dependencies.md` · ADR: `docs/adrs/ADR-011-feature-dependencies.md` · User reference: `docs/dependencies.md`.

### Added

- **M14.1 — Schema + validator (`internal/store`)** — `status.json` gains `depends_on: [{slug, kind, satisfied_by?}]` (omitempty round-trip). `Config.FeaturesDependencies` (`features_dependencies: true|false` in `.tpatch/config.yaml`). Pure DAG primitives: `DetectCycles`, `TopologicalOrder`, `Children`. Validator (`ValidateDependencies` / `ValidateAllFeatures`) with five sentinel errors: self-dep, dangling, kind-conflict, cycles, satisfied_by-requires-upstream-merged. Atomic edit semantics (rejected change leaves store untouched).
- **M14.2 — Apply gate + ordering (`internal/workflow`)** — `tpatch apply --mode execute` checks each hard parent before any file mutation; lists unsatisfied parents with their states. Soft parents never gate. Recipe-level `created_by` field on every operation: declares "this op was authored by parent feature X", validated against the recipe's `depends_on`. Cycle-aware traversal everywhere; `RunImplement` and `RunApply` topo-sort dependents.
- **M14.3 — Reconcile labels + compound presentation (`internal/store`, `internal/workflow`)** — Three composable labels overlayed on `Reconcile.Outcome`: `waiting-on-parent`, `blocked-by-parent`, `stale-parent-applied`. `EffectiveOutcome()` reports the compound string `blocked-by-parent-and-needs-resolution` when the child's intrinsic outcome is `blocked-requires-human` AND `blocked-by-parent` is set (display-only — programmatic decisions still read `Outcome` and `Labels` separately). Source-truth guard: all DAG/label code reads `status.Reconcile.Outcome` via `store.LoadFeatureStatus`, NEVER `artifacts/reconcile-session.json` (ADR-010 D5). Adversarial test pins this.
- **M14.4 chunk A — `tpatch status --dag`** — ASCII renderer (hard `─►`, soft `┄►`) with full-graph and scoped-to-slug modes; `--json` flag emits a structured shape for harnesses. Cycle-safe (corrupted graph degrades to flat list with `⚠ cycle detected` warning rather than recursing).
- **M14.4 chunk B — Default flip** — `features_dependencies` now defaults to **true** when the key is absent. `Init()` template writes the explicit `true`. v0.5.3 byte-identity preserved by setting `features_dependencies: false`.
- **M14.4 chunk C — Dependency-management CLI** — New verb tree `tpatch feature deps [<slug> [add|remove] <parent>[:hard|:soft]] | --validate-all`. `tpatch amend <slug> --depends-on <parent>[:kind] / --remove-depends-on <parent>` (deps-only mode skips request.md rewrite). `tpatch remove <slug> --cascade` performs reverse-topo deletion with TTY confirm; `--cascade --force` skips the prompt for non-TTY use. **`--force` alone never bypasses the dep-integrity gate** (PRD §3.7, ADR-011 D7).
- **M14.4 chunk D — Status-time validation** — `tpatch status` (with or without `--dag`) re-runs `ValidateAllFeatures` and surfaces every cycle / dangling / kind-conflict inline.
- **M14.4 chunk E — 6-skill rollout** — All six shipped skill formats (Claude, Copilot, Copilot Prompt, Cursor, Windsurf, Generic workflow) updated atomically with the dependency surface. `created_by` description updated from "inert" (v0.5.x) to live apply-time gate (v0.6.0+) with the dry-run downgrade noted. Parity guard (`assets_test.go`) holds.
- **M14.4 chunk F — User reference** — `docs/dependencies.md` covers edge model, declaration paths, validation rules, apply-time gate, `created_by` op-level gate, reconcile labels, compound verdict, `status --dag` examples, `--cascade` contract, migration, and the explicit out-of-scope list.

### Changed

- `tpatch apply --mode execute` now **fails fast** when an op's `created_by` parent is missing from `depends_on` or when a hard parent is unsatisfied. `tpatch apply --dry-run` downgrades the missing-hard-parent miss to a **warning** so operators can inspect the planned changes; recipe-shape errors (parent absent from `depends_on`, unknown kind) remain hard in both modes (PRD §4.3).
- `Reconcile.Labels` is now persisted on `status.json` (omitempty — empty slices round-trip to `nil`).
- `tpatch status` topology and presentation are unchanged on dependency-free repos; the new label / DAG output only appears when relevant.

### Notes

- **Version**: bumped to `0.6.0` in `internal/cli/cobra.go`.
- **No new external Go dependencies**; stdlib + `cobra/pflag` only.
- **No tag is created in this commit** — supervisor performs the `v0.6.0` tag at closeout.
- **Backward compatibility**: a v0.5.3 repo that does not declare any `depends_on` continues to round-trip byte-identical and behaves exactly as before. Setting `features_dependencies: false` in `.tpatch/config.yaml` restores full v0.5.3 semantics for projects that pin tpatch behaviour by SHA.
- **Out of scope for v0.6.0** (deferred): provider-assisted parent-patch injection in the M12 resolver (ADR-011 D8); auto-inference of `created_by` from file paths (PRD §4.3.1); soft-only cascade modes.

## v0.6.0 — 2026-04-26 — Feature Dependencies (Tranche D)

First user-facing release of the feature-dependency DAG. Features can now declare hard / soft parents; apply, reconcile, status, and remove all observe the graph. Default-on (toggle via `features_dependencies: false`). PRD: `docs/prds/PRD-feature-dependencies.md` · ADR: `docs/adrs/ADR-011-feature-dependencies.md` · User reference: `docs/dependencies.md`.

### Added

- **M14.1 — Schema + validator (`internal/store`)** — `status.json` gains `depends_on: [{slug, kind, satisfied_by?}]` (omitempty round-trip). `Config.FeaturesDependencies` (`features_dependencies: true|false` in `.tpatch/config.yaml`). Pure DAG primitives: `DetectCycles`, `TopologicalOrder`, `Children`. Validator (`ValidateDependencies` / `ValidateAllFeatures`) with five sentinel errors: self-dep, dangling, kind-conflict, cycles, satisfied_by-requires-upstream-merged. Atomic edit semantics (rejected change leaves store untouched).
- **M14.2 — Apply gate + ordering (`internal/workflow`)** — `tpatch apply --mode execute` checks each hard parent before any file mutation; lists unsatisfied parents with their states. Soft parents never gate. Recipe-level `created_by` field on every operation: declares "this op was authored by parent feature X", validated against the recipe's `depends_on`. Cycle-aware traversal everywhere; `RunImplement` and `RunApply` topo-sort dependents.
- **M14.3 — Reconcile labels + compound presentation (`internal/store`, `internal/workflow`)** — Three composable labels overlayed on `Reconcile.Outcome`: `waiting-on-parent`, `blocked-by-parent`, `stale-parent-applied`. `EffectiveOutcome()` reports the compound string `blocked-by-parent-and-needs-resolution` when the child's intrinsic outcome is `blocked-requires-human` AND `blocked-by-parent` is set (display-only — programmatic decisions still read `Outcome` and `Labels` separately). Source-truth guard: all DAG/label code reads `status.Reconcile.Outcome` via `store.LoadFeatureStatus`, NEVER `artifacts/reconcile-session.json` (ADR-010 D5). Adversarial test pins this.
- **M14.4 chunk A — `tpatch status --dag`** — ASCII renderer (hard `─►`, soft `┄►`) with full-graph and scoped-to-slug modes; `--json` flag emits a structured shape for harnesses. Cycle-safe (corrupted graph degrades to flat list with `⚠ cycle detected` warning rather than recursing).
- **M14.4 chunk B — Default flip** — `features_dependencies` now defaults to **true** when the key is absent. `Init()` template writes the explicit `true`. v0.5.3 byte-identity preserved by setting `features_dependencies: false`.
- **M14.4 chunk C — Dependency-management CLI** — New verb tree `tpatch feature deps [<slug> [add|remove] <parent>[:hard|:soft]] | --validate-all`. `tpatch amend <slug> --depends-on <parent>[:kind] / --remove-depends-on <parent>` (deps-only mode skips request.md rewrite). `tpatch remove <slug> --cascade` performs reverse-topo deletion with TTY confirm; `--cascade --force` skips the prompt for non-TTY use. **`--force` alone never bypasses the dep-integrity gate** (PRD §3.7, ADR-011 D7).
- **M14.4 chunk D — Status-time validation** — `tpatch status` (with or without `--dag`) re-runs `ValidateAllFeatures` and surfaces every cycle / dangling / kind-conflict inline.
- **M14.4 chunk E — 6-skill rollout** — All six shipped skill formats (Claude, Copilot, Copilot Prompt, Cursor, Windsurf, Generic workflow) updated atomically with the dependency surface. `created_by` description updated from "inert" (v0.5.x) to live apply-time gate (v0.6.0+) with the dry-run downgrade noted. Parity guard (`assets_test.go`) holds.
- **M14.4 chunk F — User reference** — `docs/dependencies.md` covers edge model, declaration paths, validation rules, apply-time gate, `created_by` op-level gate, reconcile labels, compound verdict, `status --dag` examples, `--cascade` contract, migration, and the explicit out-of-scope list.

### Changed

- `tpatch apply --mode execute` now **fails fast** when an op's `created_by` parent is missing from `depends_on` or when a hard parent is unsatisfied. `tpatch apply --dry-run` downgrades the missing-hard-parent miss to a **warning** so operators can inspect the planned changes; recipe-shape errors (parent absent from `depends_on`, unknown kind) remain hard in both modes (PRD §4.3).
- `Reconcile.Labels` is now persisted on `status.json` (omitempty — empty slices round-trip to `nil`).
- `tpatch status` topology and presentation are unchanged on dependency-free repos; the new label / DAG output only appears when relevant.

### Notes

- **Version**: bumped to `0.6.0` in `internal/cli/cobra.go`.
- **No new external Go dependencies**; stdlib + `cobra/pflag` only.
- **No tag is created in this commit** — supervisor performs the `v0.6.0` tag at closeout.
- **Backward compatibility**: a v0.5.3 repo that does not declare any `depends_on` continues to round-trip byte-identical and behaves exactly as before. Setting `features_dependencies: false` in `.tpatch/config.yaml` restores full v0.5.3 semantics for projects that pin tpatch behaviour by SHA.
- **Out of scope for v0.6.0** (deferred): provider-assisted parent-patch injection in the M12 resolver (ADR-011 D8); auto-inference of `created_by` from file paths (PRD §4.3.1); soft-only cascade modes.


## v0.5.3 — Shadow Accept Accounting Fixes (Tranche C3)

Three follow-up findings from an external reviewer on the v0.5.2 shadow-accept flow. One silent correctness regression (manual `reconcile --accept` broken after shadow-awaiting), one missing end-to-end regression test, one status-metadata inconsistency that would mis-feed M14.3 DAG label composition.

### Fixed

- **c3-separate-resolution-artifact** (silent correctness bug) — Two writers had collided on `artifacts/reconcile-session.json`: the resolver wrote `ResolveResult` with per-file `outcomes[]`, then `saveReconcileArtifacts` overwrote the same path with the high-level `ReconcileResult` (no outcomes). `loadResolvedFiles` — called by manual `reconcile --accept <slug>` and `--shadow-diff` — then failed with "no resolved files recorded". Fix (Option A): split the artifacts. Resolver now writes `artifacts/resolution-session.json` (per-file outcomes, resolver-owned); `reconcile-session.json` remains the reconcile-owned high-level summary (external contract unchanged). `loadResolvedFiles` + `shadow-diff` + the `tryPhase35` notes string all read the new path. Drift audit synchronized 5 skill/prompt/workflow assets + `docs/agent-as-provider.md` + `docs/prds/PRD-provider-conflict-resolver.md`.
- **c3-accept-stamps-reconcile-outcome** (internal consistency / M14.3 blocker) — `workflow.AcceptShadow` marked `State=applied` and cleared the shadow pointer but left `Reconcile.Outcome=shadow-awaiting` stale in `status.json`. M14.3 label composition (ADR-011 D6) reads `Reconcile.Outcome` as the child's intrinsic verdict before overlaying DAG labels — stale outcome would yield wrong labels. Fix: `clearShadowPointerAndStamp` signature extended to `(s, slug, sessionID, phase)`; now sets `Reconcile.Outcome = ReconcileReapplied` and refreshes `Reconcile.AttemptedAt`. Auto-apply path already wrote the same value at the outer `updateFeatureState` — double-write is harmless (idempotent). Manual `--accept` now leaves a truthful terminal outcome.

### Added

- **c3-manual-accept-regression-test** — `TestGoldenReconcile_ManualAcceptFlow` in `internal/workflow/golden_reconcile_test.go`. Drives `RunReconcile(Resolve:true)` to a `shadow-awaiting` verdict, parses `resolution-session.json` inline (mirrors the CLI `loadResolvedFiles` path), calls `workflow.AcceptShadow`, then asserts: merged content on disk, `State=applied`, `Reconcile.Outcome=reapplied`, `ShadowPath` cleared, shadow directory pruned. Counterpart to `TestGoldenReconcile_ResolveApplyTruthful` (v0.5.2) — together they cover both shadow-accept paths end-to-end. Would have caught both artifact-collision and stale-outcome bugs in v0.5.2.

### Notes

- Version bumped to `0.5.3` in `internal/cli/cobra.go`.
- `gofmt -l .` clean · `go build ./cmd/tpatch` ok · `go test ./...` all green · assets parity guard passes.
- All 3 findings shipped as single-purpose commits on `main` (`4636878`, `3ac7465`, `8a4af4b`).
- Backward compatibility: an old `reconcile-session.json` written by v0.5.2's resolver with the pre-split schema is ignored on v0.5.3; re-running `reconcile --resolve` creates the correct `resolution-session.json`. Shadow worktrees are ephemeral — no migration needed.
- Code-review sub-agent verdict: **APPROVED**. Both manual and auto-apply paths converge on `Reconcile.Outcome=reapplied` with no divergence.

## v0.5.2 — Correctness Fix Pass (Tranche C2)

Six confirmed findings from the v0.4.3..v0.5.1 delta review. One silent correctness bug on the v0.5.0 headline feature (`reconcile --resolve --apply`), one index-dirt bug, one stale-guard gap, one contract-drift bug, one feature addition, one doc drift. 8 regression tests added. No new Go dependencies.

### Fixed

- **c2-resolve-apply-truthful** (silent correctness bug) — `reconcile --resolve --apply` could set `ReconcileReapplied` without ever copying the shadow worktree into the real tree. Root cause: `ResolveVerdictAutoAccepted` was mapped directly to `Reapplied` by the caller, while the actual copy logic lived only in the manual `--accept` CLI path. Fix: new shared helper `workflow.AcceptShadow` owns the full accept sequence (forward-apply non-conflicting hunks → copy shadow → real via `ensureSafeRepoPath` → refresh artifacts → mark state → prune shadow). Both the manual `--accept` path and the auto-apply path route through it. On mid-flight failure the shadow is preserved and outcome maps to `ReconcileBlockedRequiresHuman` with instructions (per ADR-010 D4). Regression guards: `TestAcceptShadowCopiesResolvedContentToRealTree`, `TestAcceptShadowErrorsWithoutShadow`, `TestGoldenReconcile_ResolveApplyTruthful`.
- **c2-refresh-index-clean** — `DiffFromCommitForPaths` used `git add -N` (intent-to-add) to surface untracked files in diffs but never cleaned up, leaving intent-to-add entries in the user's real git index after reconcile/refresh. Fix: run the diff against a throwaway index via `GIT_INDEX_FILE` (temp file, deferred unlink, seeded from the real index). Regression guard: `TestRefreshAfterAcceptLeavesIndexClean` (byte-compares `git status --porcelain` before/after + checks `git ls-files --stage` for intent-to-add marker).
- **c2-recipe-hash-provenance** — Recipe stale guard only detected HEAD drift, not content drift. Modifying `apply-recipe.json` bytes without a new commit went unnoticed. Fix: provenance sidecar now records `recipe_sha256` at generation; `apply --mode execute` warns if either HEAD or hash differs from stored. Backward compatible with legacy sidecars (missing hash field) — emits "predates recipe-hash guard" note, does not error. Regression guards: `content-drift-warning` and `legacy-sidecar-skips-hash-check` subtests of `TestApplyExecuteRecipeStaleGuard`.
- **c2-remove-piped-stdin** — `printf 'y\n' \| tpatch remove <slug>` refused with "non-TTY" even though the v0.5.1 contract said piped stdin auto-confirms. Fix: TTY check inverted — non-TTY now auto-yes (matches shipped contract); interactive TTY still prompts `[y/N]`; `--force` always skips. Regression guard: `TestRemovePipedStdinSkipsConfirmation` (uses `os.Pipe()`, not a fake reader).

### Added

- **c2-amend-append-flag** — New `tpatch amend --append <slug>` flag for append semantics; replace stays the default (per supervisor decision). `--append` and `--reset` are mutually exclusive (rejected with clear error). Tests: `TestAmendAppendConcatenates`, `TestAmendAppendAndResetRejected`. Structured section-aware append left for a future enhancement.

### Docs

- **c2-max-conflicts-drift** — 8 doc/skill sites claimed `--max-conflicts` default was 3; runtime (`DefaultMaxConflicts = 10`) was correct. Fixed all 8 (CHANGELOG, `docs/agent-as-provider.md`, and 6 shipped skill/prompt/workflow formats). Parity guard passes.

### Notes

- Version bumped to `0.5.2` in `internal/cli/cobra.go`.
- `gofmt -l .` clean · `go build ./cmd/tpatch` ok · `go test ./...` all green · assets parity guard passes.
- All 6 findings shipped as single-purpose commits on `main` (`36e058d..73cd648`).
- Code-review sub-agent verdict: **APPROVED**. No drift remains between manual and auto accept paths; `ReconcileReapplied` now unreachable without `AcceptShadow` success for shadow-based paths.

## v0.5.1 — UX Polish & Quick Wins (Tranche C1 / M13)

Low-risk, high-daily-use-impact improvements. 8 items; no new Go dependencies; all prior tests remain green.

### New

- **c1-recipe-stale-guard** — `tpatch implement` now writes `.tpatch/features/<slug>/artifacts/recipe-provenance.json` (sidecar, not a field on `apply-recipe.json` — avoids updating all 6 skill formats). `tpatch apply --mode execute` compares the current recipe hash + HEAD against the sidecar and prints a stderr warning if either drifted since implementation.
- **c1-apply-default-execute** — `tpatch apply` default mode flipped from `prepare` to `auto` (chains `prepare → execute → done`). **Breaking UX**: pass `--mode prepare` explicitly to retain v0.5.0 behavior. `applyCmd` refactored into `runApplyPrepare / Started / Execute / Done / Auto` helpers.
- **c1-add-stdin** — `tpatch add` now accepts the feature description from stdin when piped, e.g. `echo "Fix model ID translation" | tpatch add`. Empty stdin is rejected; positional args still work.
- **c1-progress-indicator** — Braille spinner (150ms cadence) shown during every LLM call. Wired at the single `GenerateWithRetry` choke point so it covers `analyze / define / explore / implement` uniformly. TTY-only by default; can be forced on for tests.
- **c1-edit-flag** — New `tpatch edit <slug> [--artifact <name>]` opens feature artifacts (`spec.md`, `exploration.md`, `apply-recipe.json`, etc.) in `$EDITOR`. Default artifact is state-aware.
- **c1-feature-amend** — New `tpatch amend <slug> [<additional notes...>|<stdin>] [--reset]` appends or replaces the feature description. Refuses missing features.
- **c1-feature-removal** — New `tpatch remove <slug> [--force]` deletes `.tpatch/features/<slug>/` and refreshes `FEATURES.md`. Interactive `[y/N]` prompt on TTY; `--force` or piped stdin skips it.
- **c1-record-lenient** — New `--lenient` flag on `tpatch record` skips reverse-apply round-trip validation (for whitespace-sensitive files where the check would false-positive). The default failure message now points users at `--lenient`. See commit for investigation notes — synthetic repros of the reported markdown false-positive all passed cleanly, so we ship the documented escape hatch rather than a speculative root-cause fix.

### Breaking UX

- `tpatch apply` without `--mode` now runs the full prepare→execute→done chain. Users or agents that relied on the previous `prepare`-only default must pass `--mode prepare` explicitly.

### Notes

- Version bumped to `0.5.1` in `internal/cli/cobra.go`.
- No changes to skill assets; parity guard green.
- All 9 tranche items landed as 9 single-purpose commits on `main`.

## v0.5.0 — Provider-Assisted Conflict Resolution (Tranche B2 / M12)

Headline ship of ADR-010: `tpatch reconcile --resolve` now routes 3-way conflicts through the configured provider, one file at a time, inside a **shadow worktree** (`.tpatch/shadow/<slug>-<ts>/`) so the real working tree is untouched until you `--accept`.

### New

- **Phase 3.5 in `reconcile`** — after `PreviewForwardApply` returns `ForwardApply3WayConflicts` and `--resolve` is set, the resolver hands each conflicted file to the provider with `spec.md` + `exploration.md` + base/ours/theirs + the `<<<<<<<`-marked conflict as context. Proposed resolutions land in a shadow git worktree and go through a validation gate: rejected if any `<<<<<<<` / `>>>>>>>` markers remain, or if resolver output fails the JSON schema.
- **New flags on `reconcile`**: `--resolve`, `--apply` (auto-accept when every file is `resolved`; requires `--resolve`), `--max-conflicts N` (abort before provider call if count > N, default 10), `--model <name>` (per-run override), `--accept <slug>` / `--reject <slug>` / `--shadow-diff <slug>` (terminal operations on a pending shadow session — mutually exclusive; slug is the flag value, not a positional arg). `validateReconcileFlags` rejects nonsensical combos before `openStoreFromCmd`.
- **Three new verdicts**: `shadow-awaiting` (all files resolved; feature state `reconciling-shadow`), `blocked-requires-human` (validation failed or no provider configured — ADR-010 D9: no heuristic fallback), `blocked-too-many-conflicts` (count > `--max-conflicts`; provider never called).
- **New feature state `reconciling-shadow`** — surfaced by `tpatch status` with the shadow path so agents acting as provider (Path B) can `ls` the shadow, edit files directly, and `tpatch reconcile --accept <slug>`.
- **`reconcile-session.json`** — `.tpatch/features/<slug>/reconciliation/reconcile-session.json` records per-file status, validation reasons, model used, shadow path, and overall verdict. Source of truth for Path B shadow editing.
- **`--accept` is surgical, not a blind copy** — applies non-conflicting hunks of `post-apply.patch` via `git apply --3way --exclude=<resolved>`, overlays resolved files from the shadow, regenerates `artifacts/post-apply.patch` scoped to the feature's touched files (intent-to-add ensures new files appear), and snapshots the resolution delta as `patches/NNN-reconcile.patch`. `apply-recipe.json` is deliberately NOT auto-regenerated (lossy from a raw diff) — re-run `tpatch implement` or `tpatch record` if the recipe matters to you. Without this fix the accept flow would leave the tree half-reconciled (non-conflicted hunks never applied).
- **Skill updates (all 6 formats)** — Claude, Copilot, Copilot Prompt, Cursor, Windsurf, Generic workflow, plus `docs/agent-as-provider.md`. New "Reconcile Phase 3.5" section in every format documents the flags, verdicts, `reconcile-session.json` schema, shadow worktree concept, and the authoritative accept-flow algorithm. Claude SKILL extends the feature-state diagram with the `reconciling-shadow` branch. Parity guard green.
- **Golden scenarios** — `internal/workflow/golden_reconcile_test.go` exercises `RunReconcile` end-to-end across the five ADR-010 acceptance scenarios: clean-reapply, shadow-awaiting, validation-failed, too-many-conflicts, and no-provider. Fixtures capture real `git diff --cached HEAD` output so `git apply --3way` can find its base blobs. A single `go test -run GoldenReconcile` now serves as the ADR-010 acceptance suite.

### Design notes

- **No heuristic fallback (ADR-010 D9)** — if `--resolve` is set and no provider is configured, the verdict is `blocked-requires-human` immediately. The CLI never silently degrades to a rule-based merger.
- **Back-compat** — `ReconcileOptions` zero-value preserves v0.4.x behavior (no phase 3.5, no shadow). All new `ReconcileSummary` fields are `omitempty`. Nothing changes for callers that don't opt in via `--resolve`.
- **`promoteIfMarkers` v0.4.4 guard preserved** on strict and 3-way-clean paths; phase 3.5 only runs in the 3-way-conflicts branch, so the defensive conflict-marker scan is never bypassed.

### Also in v0.5.0

- **bug-features-md-stale-state** — `FEATURES.md` was only regenerated inside `AddFeature`, so every subsequent state transition (`analyze`, `define`, `explore`, `implement`, `apply`, `record`, `reconcile`) updated `status.json` but left the human-readable index stuck on the original state. Most visible on Path B flows (`add → apply --mode started → --mode done → record`): the table kept showing `requested` even after the feature was fully `applied`. Fix: `SaveFeatureStatus` now calls `RefreshFeaturesIndex` after every write, so the index is always a projection of the live feature statuses. Errors refreshing the index are swallowed (status.json remains the source of truth; next write retries). New `TestSaveFeatureStatusRefreshesIndex` locks this in.

### Follow-ups registered

- `feat-resolver-heuristic-fallback` — opt-in `--heuristic` (basic `git merge -Xours/theirs` + `git rebase` attempts) for future consideration; blocked until the provider path has a track record.
- `feat-parallel-feature-workflows` — fan out multiple features across shadow worktrees for parallel agent workers.
- `feat-feature-standalonify` — rebase a feature that used to depend on another into a standalone feature.

## v0.4.4 — Honest Recipes (pre-B2 ground truth)

Two HIGH-severity bugs surfaced by the v0.4.3 live stress test on tesseracode/t3code (~20h, 9 features, 1 upstream sync). Tight patch release: no new features, fix the ground truth so Tranche B2 (provider-assisted conflict resolution) can land on a reconcile that doesn't lie.

### Fixes

- **bug-skill-recipe-schema-mismatch** — the v0.4.3 skills documented `apply-recipe.json` with wrong field names (`op` instead of `type`, `contents` instead of `content`), an invented `occurrences` field, and an unimplemented `delete-file` op. Every Path B user hit `ERROR: unknown operation type ""` on the first `apply --mode execute`. Corrected in all 6 formats (Claude, Copilot skill/prompt, Cursor, Windsurf, Generic) and in `docs/agent-as-provider.md`. Documented the supported `append-file` op (previously omitted). Added `TestSkillRecipeSchemaMatchesCLI` — a new parity-guard pass that extracts every ```json block from every skill, unmarshals the `operations` array into the authoritative `workflow.RecipeOperation` struct with `DisallowUnknownFields`, and verifies the op type against the CLI's switch. Prevents future drift: any field the skill documents that the CLI rejects (or vice versa) fails the build.
- **bug-reconcile-reapplied-with-conflict-markers** — the reconcile phase-4 preview had a degraded fallback: if `git worktree add` failed (bare repo, permissions, full disk), it silently dropped to `git apply --3way --check` and returned verdict `3WayClean` — the exact behaviour v0.4.2's A4 was supposed to eliminate. Fixed: the degraded path now returns `Blocked` with a clear "cannot verify 3-way merge cleanliness — refusing to guess" stderr. Added a belt-and-braces defensive pass: `ScanConflictMarkers` walks the live working tree after every Reapplied verdict and promotes to `Blocked` if any `<<<<<<< / >>>>>>>` markers are found, naming the offending files. New regression test `TestReconcilePromotesOnLiveMarkers` plants markers in an unrelated file and asserts promotion.

### Context

Both bugs were blockers for Tranche B2 (provider-assisted conflict resolution, ADR-010):
- B2 hinges on agents writing correct `apply-recipe.json` — Bug 1 made every agent-authored recipe fail.
- B2's entry point is the `3WayConflicts` verdict — Bug 2 meant reconcile could silently return `Reapplied` instead, never triggering the resolver.

No behavioural changes beyond the fixes. `--manual`, Path A/B, the v0.4.3 skills' structural additions all carry forward unchanged.

## v0.4.3 — Stand-In Agent, Part 1 (Tranche B1)

First slice of Tranche B. Surfaces the "agent-as-provider" pattern that emerged from v0.4.2 stress testing as a first-class workflow, and lets the agent advance feature state without calling the configured provider.

### New

- **`--manual` / `--skip-llm` flag on `analyze`, `define`, `explore`, `implement`** — when the agent has authored the phase's artifact by hand (Path B), pass `--manual` to advance state without invoking the provider. The flag validates that the expected artifact exists at the canonical path (and, for `implement`, is valid JSON) and refuses otherwise, pointing at the exact file. `--skip-llm` is an alias.
- **Skill rewrite (all 6 formats)** — Claude, Copilot skill, Copilot prompt, Cursor, Windsurf, Generic now teach Path A (CLI) and Path B (agent-authored) as equal peers. New sections in every format: "You Are the Provider" (when and why to take over), `apply-recipe.json` operation schema (literal search semantics, `EnsureSafeRepoPath`), "Patch vs recipe — mental model", and the 3WayConflicts playbook (`git checkout stash@{0}^3 -- .tpatch/`, never pop the stash). Parity guard extended from 10 → 16 anchor phrases.
- **`docs/agent-as-provider.md`** — long-form companion covering Path B end-to-end with worked recipe examples and a sample 3WayConflicts resolution.

### Design

- **ADR-010 `provider-conflict-resolver`** — locks the shape of the headline v0.5.0 feature (B8): phase 3.5 in reconcile, shadow worktree, per-file provider call with spec + exploration as intent, validation gate, report + `--apply`/`--accept`/`--reject` flags.
- **PRD `agent-as-provider-skills`** — full scope for this tranche (Path A/B contract, artifact map, flag spec, skill requirements, deferred items).

## v0.4.2 — Truthful Errors (Tranche A)

Ten fixes + three new docs surfaced by the v0.4.1 live stress test. Theme: when something goes wrong, say so loudly instead of silently advancing state.

### Fixes

- **A1 bug-implement-silent-fallback** — the implement phase no longer swallows LLM failures. Fallback to heuristic mode now emits a stderr warning naming the retry count, the underlying error, the raw-response artefact path, and the `max_tokens_implement` knob to try next. New `max_tokens_implement` config (default 16384, up from 8192 hard-coded).
- **A2 bug-cycle-state-mismatch** — `RunImplement` writes `state=implementing` instead of `state=defined`. Each `tpatch cycle` phase now asserts the state advanced post-Run* via `featureStateRank`.
- **A3 bug-record-validation-false-positive** — record now validates via `git apply --reverse --check` (proves round-trip against the tree the patch was captured from). The old forward `--check` produced guaranteed false positives because the patch is, by definition, already applied.
- **A4 bug-reconcile-phase4-false-positive** — phase 4 now runs `--3way` inside an isolated `git worktree` and classifies via a 4-state verdict: `Strict | 3WayClean | 3WayConflicts | Blocked`. Conflict markers promote to `ReconcileBlocked` instead of silently succeeding.
- **A5 bug-skill-invocation-clarity** — all 6 skill formats (Claude, Copilot skill/prompt, Cursor, Windsurf, Generic) carry three canonical top-of-file blocks: Invocation (no npx), Phase Ordering (state machine), Before You Run Anything (preflight). Parity guard enforces anchor phrases so the wording cannot drift.
- **A6 bug-provider-set-global** — `tpatch provider set` defaults to the **global** config (`$XDG_CONFIG_HOME/tpatch/config.yaml`); `--repo` overrides per-repo. Matches the user-level nature of provider config and stops failing outside a `.tpatch/` tree.
- **A7 bug-extract-json-robustness** — one `ExtractJSONObject` helper replaces four ad-hoc extractors. Brace-balanced, string-aware, handles trailing prose, nested objects, arrays, escaped quotes, bare fences. Subsumes `stripJSONFences`.
- **A8 doc-record-timing** — `tpatch record` on a clean tree without `--from` now refuses with exit 1, a "captured 0 bytes" diagnostic, and up to 10 candidate base commits from `git log`. Dirty-but-empty-diff case gets a distinct hint.

### New documentation

- **A8 docs/record.md** — two supported orderings (working tree / `--from`), the anti-pattern, decision table, refusal example.
- **A9 docs/feature-layout.md** — file-by-file reference with the big "canonical vs audit trail" callout: `artifacts/post-apply.patch` is always the replay target; `patches/NNN-*.patch` is append-only audit history with full-diff snapshots, not incremental deltas. `tpatch record` now prints a cleanup hint when `patches/` exceeds six files.
- **A10 docs/reconcile.md** — two supported workflow patterns, the anti-pattern, troubleshooting block, full preflight contract.

### A10 reconcile preflight

- `tpatch reconcile` refuses dirty trees, lingering conflict markers, and `*.orig`/`*.rej` leftovers. Error message names every violating file and prescribes the remediation (abort merge, reset, stash, or `--allow-dirty` override).
- `tpatch reconcile --preflight` — CI-friendly gate: runs the checks and exits, no reconcile phases.
- `tpatch reconcile --allow-dirty` — escape hatch with a warning banner; verdicts may be wrong.
- On successful reconcile, tips you off if `.tpatch/` is untracked in git.

### Deferred to v0.5.x / v0.6.0 (logged in session tracker)

Ideas captured during Tranche A for future milestones: `feat-init-skill-drift`, `feat-soft-recipe-mode`, `feat-noncontiguous-feature-commits`, `feat-max-tokens-uncapped`, `feat-record-auto-base`, `feat-patches-subcommand`, `feat-record-dedup-patches`, `feat-ci-cd-integration`, `feat-autoresearch-iterate-until-green`, `feat-delivery-modes`.

---

## v0.4.1 and earlier

See commit history — changelog adopted at v0.4.2.
