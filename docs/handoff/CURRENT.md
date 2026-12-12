# Current Handoff

## Status

**Cluster state**: APPROVED

**2026-12-12T00:20Z, OL-D49: old-Mac gate PASSED; tagging v0.23.1.**
The single seal-5 gate attempt passed all 40 commands serially on
`8122c472` (00:12:57Z), with pressure level 1 throughout and no swap
growth or swapouts. This tracking-only commit is the tag commit. Run
release-check against GATED `8122c472`; only on PASS create and push the
annotated `v0.23.1` tag. Tag CI then publishes the GitHub Release from
the CHANGELOG after its test jobs pass.

**2026-12-11T20:30Z, OL-D48: seal 5 approved; old-Mac gate starting.**
The independent review approved seal 5 with notes: P1-1 is closed and no
P1 or P2 is open. The supervisor verified the report checksum and the
seven approved pins. Deploy and run the gate from `runner-work/seal5/`
only. **Nothing is pushed to `main` from `install --execute` until the
attached gate returns.** If the session is lost mid-gate, treat the
result as unknown: do not rerun; read the host evidence under the
remote run directory and `runner-work/seal5/hosted-rev15/`.

**2026-12-11T20:13Z, OL-D47: seal 5 is ready for independent review.**
The supervisor verified the seven handback hashes. Only the private
runner changed; the tested source is still `8122c472`. P1-1 is not
closed until the independent reviewer says so and supplies approved
pins. No old-Mac action or release has taken place for this seal.

**2026-12-11T19:50Z, OL-D46: seal 4 rejected; seal 5 authorized.**
The independent review found that seal 4 accepts a parentless commit
with a late `parent` header as a descendant of GATED, so a bad `main`
tip could spend the gate claim. One seal 5 is authorized in
`runner-work/seal5/` with a fix limited to commit parsing, new negative
fixtures and a handoff wording correction. It needs one quiet validation
and a fresh independent review. From `install --execute` until the
attached gate returns, nothing may be pushed to `main`. No host action
has happened.

**2026-12-11T19:33Z, OL-D45: seal 4 is awaiting independent P1 closure.**
The preparer's new delivery is only in `runner-work/seal4/`; the
original paths remain rejected seal 3 and must not be deployed. The
supervisor rechecked all six handback hashes. The preparer reports one
passing sealed validation of 121/28/10/38/121 tests and a dry install
without contact. The independent review was launched at 19:32:56Z
(`runner-review-rev15-seal4/`); it is not an approval yet.
The source candidate `8122c472` remains approved and its exact-head CI
passed. The cluster is not finished: no install, app quit, preflight,
old-Mac gate, release-check or tag has run for this candidate.

**2026-12-11T19:07Z, OL-D44: rev15 seal 3 rejected; no deployment.**
The candidate remains `8122c472`; the runner review found that a later
`main` tip with non-tracking changes could spend the gate attempt. One
private revision is authorized to check the live tip at deploy and host
admission. It needs a new seal, quiet validation and independent P1
closure. No old-Mac gate has started.

**2026-12-11T18:15Z, OL-D41: new window until 2026-12-12T16:07Z.**
Exact-head CI `48737115629` on `8122c472` passed and is archived. rev15
seal 3 is in progress: the deploy-fixture fix plus new bounds (admission
by 2026-12-12T11:15Z), one quiet validation, then independent review,
deployment and one serial old-Mac gate. No release-check or tag yet.

**2026-12-11T08:01Z, OL-D40: no old-Mac gate in that window.** The final
validation failed in deploy-fixture setup; the stop held until the
window ended.

**2026-12-11T07:30Z, OL-D37: split approved with notes; landing.** The
review reproduced the partition (3,009 tests once each, 59 moved). The
supervisor adds the reviewer's LOW guard fix (A5 shard pinned right
after shard 1) as the GATED candidate and accepts the MED residual CLI
margin for this window (projected 1,846–1,994 s vs 2,400 s timeout).

**2026-12-11T07:24Z, OL-D36: unattended window until 16:23Z.** The
supervisor proceeds without the operator and records each decision in
LOG: review, landing and main CI of the split; rev15 phase 2 and its
review; one serial old-Mac gate if admitted by 12:30Z; evidence archive.
Release-check, tag and publication wait for the operator.

**2026-12-11T07:11Z, OL-D32: split implemented; independent review
in progress.** `43945285` is local, not the landed GATED commit. The
implementer reports the same 3,009 top-level tests selected once before
and after the split; 47 workflow and 12 gitutil tests move to shard 14.
The new partition has 37 test commands, 40 commands total. Both workflow
processes project below the 1,600 s planning target on the old Mac. The
unchanged CLI process projects to 1,846–1,994 s, below the 2,400 s
timeout but above target. The reviewer is checking coverage and that
remaining timing margin before landing. The old-Mac gate has not started.

**2026-12-11T06:15Z, OL-D32: Mac gate authorized; partition split
first.** The operator authorized the guarded serial old-Mac gate at
06:04Z. Shard 1 is projected to exceed Go's 40-minute limit in
`internal/workflow` on that host (≈2,650–2,920 s against 2,400 s).

The operator chose to move the slow workflow tests into a new shard
with the same timeout. Coverage stays the same, and the split commit
becomes the v0.23.1 GATED commit. The sequence:
1. implement the split (`ol/gate-split` from `7b6cf602`);
2. independent review;
3. land the split, with main CI;
4. rev15 runner with its review;
5. gate, once.

Release-check, tag and publication are not yet authorized.

**2026-12-11, OL-D31: A6 source approved for `main` and exact-head CI
only.** The operator authorized landing the reviewed changes and v0.23.1
release pins. This commit is the source to validate. No Mac gate,
release-check, tag or publication has been authorized.

**2026-12-10T20:09Z, OL dispatched: A3 options toward v0.23.1, with parallel
read-only research for #19, #20 and #29 (OL-D1 to OL-D4).**
v0.23.0 shipped and its handoff is archived in `docs/handoff/HISTORY.md`
("2026-12-10T20:26Z - GH #25 A3 historical closure — SHIPPED v0.23.0"). The operator approved two parallel streams. Stream A
drafts ADR-013 Amendment 6 (A3 options) for independent contract review;
implementation and any v0.23.1 release follow only after acceptance. Stream B
runs three read-only research tracks in parallel, one note each; a single later
synthesis drafts the joint ADR-024 amendment for #20/#29 with #19 cross-links.
No migration writer, receipt writer, downstream write or changed verify verdict
is authorized. WAVE_BASE is `57068039e4619d270f273f3e6dcdfa77f19cc2aa`.

## Active Task

- **Task ID:** OL — #25 A3 options (v0.23.1) and legacy research (#19, #20, #29)
- **Milestone:** Post-v0.23.0 (target v0.23.1)
- **Description:**
  - **Stream A (release):** ADR-013 Amendment 6, decisions from D58: adjustable
    A3 bounds, a user-chosen starting landing of M (every later commit still
    proven) and an opt-in `upstream_merged` explaining feature, each disclosed
    in the report. Then independent contract review, implementation, code
    review, exact-head CI, a reviewed Mac runner, the guarded serial gate and
    operator-approved release-check/tag, exactly as for v0.23.0.
  - **Stream B (research):** R19 (manual recipe provenance), R20 (pre-manifest
    patch adoption) and R29 (same-byte binding correction), each a read-only
    note in `docs/state-of-the-art/case-studies/legacy-adoption-2026-12/`.
    Then one synthesis of the proposed joint ADR-024 amendment and its
    independent review. #18 stays after these.
- **Assigned:** 2026-12-10. WAVE_BASE `57068039e4619d270f273f3e6dcdfa77f19cc2aa`.
- **Status:** Research and proposed contracts integrated. ADR-024 review
  returned APPROVED WITH NOTES; the operator answered A10 (OL-D16) and
  rev-2 is integrated as PROPOSED (OL-D18); the second review returned
  NEEDS REVISION (OL-D20); rev-3 is integrated as PROPOSED (OL-D22); the
  focused re-review returned APPROVED WITH NOTES and its R3-1 fixture rows
  are applied (OL-D24); the operator ACCEPTED the amendment (OL-D25).
  The Amendment 6 review also returned
  APPROVED WITH NOTES (OL-D13); with the operator's Q1-Q3 answers,
  Amendment 6 is ACCEPTED (OL-D14). Implementation dispatched (OL-D15),
  returned COMPLETE and verified (OL-D26); independent code review
  APPROVED WITH NOTES (0 HIGH, 0 MED, 5 LOW; OL-D28). Candidate `635bd239`
  passed CI, as did the two review fixes at `6ad175a7`. Both CI runs are
  archived; #34 is closed unmerged (OL-D30). A6 is approved for `main`
  and CI on the landing commit (OL-D31).

### File partition (OL-D2)

| Owner | Files |
|---|---|
| A6 contract drafter | `docs/adrs/ADR-013-verify-freshness-overlay.md` (Amendment 6 and its status line); at most one status sentence in `docs/prds/PRD-overlap-verification-consolidation.md` |
| R19 | `docs/state-of-the-art/case-studies/legacy-adoption-2026-12/gh19-manual-recipe-provenance.md` |
| R20 | `docs/state-of-the-art/case-studies/legacy-adoption-2026-12/gh20-pre-manifest-patch-adoption.md` |
| R29 | `docs/state-of-the-art/case-studies/legacy-adoption-2026-12/gh29-same-byte-binding-correction.md` |
| Supervisor | `docs/handoff/*`, `docs/supervisor/LOG.md`, `docs/ROADMAP.md`, `docs/state-of-the-art/case-studies/README.md`, `CHANGELOG.md`; later ADR-024 and `PRD-legacy-migration-adoption.md` (synthesis) |

### A3 options — carried-forward operator decisions

From Amendment 5 operator confirmations (2026-11-29T10:30Z, archived in
HISTORY): (1) bounds 1024 walk / 512 footprint / 32 touching / 512 X paths were
fixed for v0.23.0; follow-up: user-adjustable bounds. (2) The user may choose
which of M's recorded exact landings starts the walk; every later commit must
still be proven; no trusted or skipped history. (7) Follow-up: an opt-in flag
admitting `upstream_merged` X, still with exact evidence and the full byte
proof, reported distinctly. (8) Contract, review and implementation first;
release v0.23.1 only if everything passes, including any CI fixes from
v0.23.0. Every other Amendment 5 refusal, A1/E1–E6, and the #30 exclusion are
unchanged.

### Research boundaries (OL-D1, OL-D3)

PRD-legacy-migration-adoption §10 (2026-11-29) still governs: read-only
inventory and drafting only; attestation never passes V10; separate typed
receipts; no v1 backfill or inferred provenance; validated acceptance only.
OL-D1 changes only the research order: #19, #20 and #29 run in parallel, and
the joint ADR-024 synthesis follows all three. Downstream pins:
`tesseracode/copilot-api@e2d7ce457f11ba077f508c360adac03a4db0e8ad` (issue pin)
and `@4e4531910a913af52bda2a693a2ea17a437f8035` (`master`, 2026-09-10), cloned
fresh into scratch, never written. #29's downstream is unavailable; it uses
synthetic repositories and published issue facts only.

## Session Summary

- OL dispatched at 2026-12-10T20:09Z under OL-D1 to OL-D4 (LOG commit
  `43fd266f`). The supervisor dispatched before the v0.23.0 close because
  the delegates need only the v0.23.0 sources and the close touches none
  of their files.
- v0.23.0 published by tag CI `48620839008` at 2026-12-10T20:23:40Z; the
  A3 handoff is archived and the cluster was SHIPPED (U16-146).
- R19 integrated as research input (OL-D5): the note was cherry-picked
  unchanged as `92ed8e4a`, then indexed and cite-classified in `7ac3e0dd`.
- R29 integrated as research input (OL-D6): the note was cherry-picked
  unchanged, indexed, and its four `verify_anchored.go` cites classified
  as historical.
- R20 integrated as research input (OL-D7): the note was cherry-picked
  unchanged and indexed; it cites no `verify_anchored.go` ranges.
- Joint ADR-024 amendment synthesis dispatched (OL-D8) on base
  `24151da9`; it drafts the proposed amendment and a dated PRD research
  update and does not touch ADR-013.
- Synthesis integrated as PROPOSED (OL-D9): the delegate commit was
  cherry-picked unchanged as `bb62f156` (ADR-024 A1-A11 and PRD §11.1).
  One independent review is dispatched; operator decisions on A10 follow.
- ADR-013 Amendment 6 rev-1 integrated as PROPOSED (OL-D10): the A6
  delegate commit was cherry-picked unchanged as `ab026fa6` (D58-D65,
  A6-T1 to A6-T49, operator questions Q1-Q3). One fresh independent
  contract review is dispatched; operator decisions on Q1-Q3 follow it.
- Joint ADR-024 review returned APPROVED WITH NOTES (OL-D11): 0 HIGH,
  4 MED, 6 LOW. Report and decoder probe preserved in supervisor storage;
  report SHA-256 `402226233d263a3a00b67e3914c40560d74c3ef84b5fadc1711194186f45555e`.
  Bounded documentation clarifications completed for all ten findings;
  documentation guards passed, eight A10 operator decisions pending.
  No amendment acceptance or product changes.
- OL-D12: the operator has not selected A10 Q5. They want a concrete
  maintenance/reconcile story and escape analysis: unrecoverable active
  reconciliation blocks are unacceptable, harmless stale audit history is
  acceptable. Supervisor analysis distinguishes dependent-only inventory
  changes from invalidated parent proof; receipt-dependent correction can
  dead-end, but a universal reconcile block has not been established.
- OL-D16: the operator answered all eight A10 questions, each with the
  recommendation. For Q5 they chose to separate the proof from the
  dependents inventory: dependents are computed at read time, so adding
  a child never stales a parent correction. That changes the proposal;
  a bounded ADR-024-only revision and a fresh review precede acceptance.
- OL-D17: ADR-024 rev-2 dispatched (isolated worktree, `ol/adr024-rev2`
  from `0202c51e`, no pushes; proposed-amendment section only).
- OL-D18: rev-2 returned as `700ff20d`, integrated unchanged as
  `dbc76a2a`; protected text, headings and file hash independently checked.
  A fresh review must resolve the Q4 diagnostic-surface interpretation
  and the unapproved extension of Q5 to adoption duplicate-byte inventory.
  Still PROPOSED, not accepted.
- OL-D19: fresh independent contract review running at `6e9c7a10`,
  task suffix `766fda69-d355-4667-94f4-84d37fdc47b0`; read-only, no Go
  jobs or tracked edits. It covers first-review closure and both OL-D18
  interpretations before any acceptance decision.
- OL-D20: the second review returned NEEDS REVISION (1 HIGH, 2 MED,
  1 LOW; report SHA-256 `e392a4d6…7513`, preserved in supervisor storage).
  HIGH: after publication, a duplicate or unreadable duplicate inventory
  could still yield a successful adoption, bypassing Q3. Duplicate
  inventory stays out of identity but must remain a current admission
  check. MED: scope the writer-refusal wording to receipt-authority
  consumers; separate pre-publication resume from post-final cleanup.
  LOW: C13 wording. Extending Q5 to adoption duplicates is rejected.
  Reading Q4's surfaces as examples is accepted for display only. No new
  operator decision is needed.
- OL-D21: rev-3 dispatched (isolated worktree, `ol/adr024-rev3` from
  `454fd387`, task suffix `dab97b6c`, no pushes; proposed section only).
- OL-D22: rev-3 returned as `48523fa9`, integrated unchanged as
  `aa7253e9` (file SHA-256 `6b08ea8e…cf28`); protected text, headings,
  source pin and new C13 anchors independently checked. Duplicate bytes
  are a fresh Q3 admission check again (four-part reader result);
  writer refusals limited to three; prepared resume separated from
  post-final cleanup. Still PROPOSED.
- OL-D23: focused independent re-review of rev-3 dispatched (read-only,
  detached at `a4d3c933`, task suffix `6142c475`).
- OL-D24: re-review APPROVED WITH NOTES (0 HIGH, 1 MED, 0 LOW; report
  `1ef84d66…9628`). R3-1 (missing `unavailable`-inventory adoption
  recovery fixtures) applied verbatim as two A9 rows.
- OL-D25: operator ACCEPTED the ADR-024 amendment as written. ADR header
  and section status record it; no implementation is authorized yet
  (#19 first, A10 Q1).
- OL-D26: A6 implementation returned COMPLETE (`ol/a6-impl`, 12 commits
  `da500800`…`e2790737`). Scope inside D65, no forbidden path; implementer
  validation all exit 0 (`./internal/workflow` 853.9 s, `TestA5Windows`
  306.4 s with all 532 required leaves passing once); default output equal
  to v0.23.0 in 25/25 native forms. Cherry-picked onto `448a5c39` as
  `ol/a6-candidate` = `635bd239` (byte-identical product tree); draft #34
  (DO NOT MERGE) runs exact-head CI, run 48690429505. LOG heading times for
  OL-D23 to OL-D25 corrected to their commit times.
- OL-D27: independent read-only code review dispatched (task suffix
  `2f684162`, detached at `635bd239`).
- OL-D28: code review APPROVED WITH NOTES, 0 HIGH / 0 MED / 5 LOW (report
  `3db95414…a75f`), conditional on run 48690429505 finishing green.
  A6C-3 (Git counter positive control) and A6C-5 (`A6-T40/no-persistence`
  as a required Windows leaf) are fixed in test-only commit `6ad175a7`,
  pushed after that run finishes. A6C-1 (record exact-head durations),
  A6C-2 (handback Q/A 18 correction) and A6C-4 (CHANGELOG wording) are
  handled by the supervisor.
- OL-D29: candidate run 48690429505 passed and its evidence is archived.
  Draft #34 is still CI-only; the test-only fixes are pushed at `6ad175a7`
  and their run 48704666803 is in progress.
- OL-D30: run 48704666803 passed at `6ad175a7`; the evidence and D65
  durations are archived. Closed #34 unmerged; candidate branch retained.
- OL-D31: operator authorized the main landing and CI only; integrated
  the 13 candidate commits and added the v0.23.1 notes, release pins and
  A6-T48 pin assertion in the landing commit.
- Amendment 6 review returned APPROVED WITH NOTES (OL-D13): 0 HIGH,
  2 MED, 8 LOW; report SHA-256
  `424de10d057f8dc52b27831f7226368080e642522ee9a1fbbc25ff78436a3c9c`,
  preserved in supervisor storage. No false-pass or skipped-history path.
  Supervisor clarifications for all ten findings: D62 now covers feature
  removal after retirement (auto-drop, `remove`, cascade; fail-closed
  `explaining-evidence`, A6-T32 (c)); D65 makes Windows-relevant A6 tests
  blocking `TestA5Windows/A6-…` leaves (supervisor choice); plus wording,
  boolean repetition, shallow predicate, schema comment and test gaps.
  Nothing accepted; Q1-Q3 go to the operator next.
- OL-D14: the operator chose every Amendment 6 recommendation (Q1 store
  nothing, `--no-write` required; Q2 ceilings 65536/4096/256/4096; Q3
  refuse `--closure-start` with `--all`). Amendment 6 is ACCEPTED as the
  v0.23.1 implementation contract; not a release decision.
- OL-D15: implementation dispatched to one product implementer (isolated
  worktree, `ol/a6-impl` from `1c741a0f`, no pushes). CHANGELOG and
  release pins stay with the supervisor for the final gated commit.

## Current State

- `main` carries v0.23.0 plus tracking, the ACCEPTED ADR-024 A1-A11
  amendment (OL-D25), the ACCEPTED ADR-013 Amendment 6 (OL-D14), and its
  implementation (OL-D31). `ol/a6-candidate` still points at `6ad175a7`.
  The published CLI remains v0.23.0.
- Delegates (T3 tasks, isolated worktrees, never push; each reports
  `RESULT: <branch> <sha>`):

  | Track | Branch | State |
  |---|---|---|
  | A6 contract (ADR-013 Amendment 6 rev-1) | `ol/a6-contract` | integrated as PROPOSED (`348ff61f` → `ab026fa6`, OL-D10) |
  | R19 manual recipe provenance | `ol/r19-research` | integrated (`43be4c92` → `92ed8e4a`, OL-D5) |
  | R20 pre-manifest patch adoption | `ol/r20-research` | integrated (`8412723c`, OL-D7) |
  | R29 same-byte binding correction | `ol/r29-research` | integrated (`5b48ef60`, OL-D6) |
  | Joint ADR-024 amendment synthesis | `ol/adr024-synthesis` | integrated as PROPOSED (`58aee5cb` → `bb62f156`, OL-D9) |
  | Independent ADR-024 amendment review | read-only, detached | APPROVED WITH NOTES; clarified (OL-D11); operator answered A10 Q1-Q8 (OL-D16) |
  | ADR-024 rev-2 (apply OL-D16 answers) | `ol/adr024-rev2` | integrated as PROPOSED (`700ff20d` → `dbc76a2a`, OL-D18) |
  | Independent ADR-024 rev-2 review | read-only, detached at `6e9c7a10` | NEEDS REVISION, 1 HIGH / 2 MED / 1 LOW (OL-D20) |
  | ADR-024 rev-3 (fix R2-1 to R2-4) | `ol/adr024-rev3` | integrated as PROPOSED (`48523fa9` → `aa7253e9`, OL-D22) |
  | Focused ADR-024 rev-3 re-review | detached `a4d3c933` | APPROVED WITH NOTES; R3-1 applied (OL-D24) |
  | Independent Amendment 6 contract review | read-only, detached | APPROVED WITH NOTES; clarified (OL-D13); ACCEPTED with operator Q1-Q3 (OL-D14) |
  | Amendment 6 implementation | `ol/a6-impl` | COMPLETE `e2790737`; verified, candidate `635bd239` (OL-D26) |
  | Independent A6 code review | read-only, detached at `635bd239` | APPROVED WITH NOTES, 5 LOW (OL-D28); A6C-3/A6C-5 fixed in `6ad175a7` |

- R19 raw evidence (drivers, verifier output, scratch clone, build) is
  kept outside the repository in supervisor storage; its `SHA256SUMS`
  verified with zero failures. R29 raw evidence is kept the same way; the
  note's eight ledger hashes and the binary hash match. R20 raw evidence
  is kept the same way; 15 hashes from its evidence index match.
- The proposed amendment reconciles the notes: one `identity-receipts`
  family with `legacy-patch-adoption/current.json` and
  `same-byte-binding-correction/<generation>.json`, full-hash `ir_` IDs,
  #19 recipe payload names reserved only; one no-replace final file plus
  a bounded recovery journal, no platform qualified yet; immutable first
  receipts; the rewritten-history population goes to a named follow-up.
  Synthesis raw evidence (11 MB) is kept in supervisor storage; its
  `SHA256SUMS` verifies.
- The ADR-024 rev-2 proposal now specifies correction-only strict
  decoding, binding-only reader annotations (`proof-not-rechecked`),
  private scratch vs repository-write scope, and crash/encoding details.
  Q5 removes dependents from correction identity; Q8 keeps D2 drift/exit 1;
  Q1 preserves #19-first implementation. The operator decisions are recorded,
  but the amendment remains unaccepted. Rev-3 (OL-D22) resolves the
  second review (OL-D20): duplicate inventory is a current adoption
  admission check (Q3), writer refusals are limited to three, and
  post-final cleanup is separated from prepared resume. The focused
  re-review approved with one fixture note, applied (OL-D24), and the
  operator accepted the amendment (OL-D25).
- Accepted Amendment 6 specifies six `--closure-*` flags on `tpatch verify`
  only (no config key or environment variable), strict parsers, option runs
  that require `--no-write` and report schema 1.5 / aggregate 1.1, default
  output byte-identical to v0.23.0, two R29 tokens, two refusal reasons and
  one advisory. Operator decisions (OL-D14): Q1 store nothing; Q2 ceilings
  walk 65536, footprint 4096, touching 256, explaining paths 4096;
  Q3 refuse `--closure-start` with `--all`.
  A6 raw evidence (26 MB) is kept in supervisor
  storage; all 27 cited hashes verify.

## Files Changed

- `43fd266f`: `docs/supervisor/LOG.md` (OL-D1 to OL-D4).
- `92ed8e4a`: R19 note (delegate commit, unchanged bytes).
- `7ac3e0dd`: case-study index row and import note, LOG OL-D5, five
  historical rows in `internal/workflow/verify_anchored_cites_test.go`.
- R29 integration: the note (delegate bytes unchanged), case-study index
  row, LOG OL-D6, two historical ledger rows, this file and ROADMAP.
- R20 integration: the note (delegate bytes unchanged), case-study index
  row, LOG OL-D7, this file and ROADMAP.
- Dispatch record: this file and `docs/ROADMAP.md`.
- `bb62f156`: ADR-024 proposed amendment (A1-A11) and PRD status line
  and §11.1 (synthesis delegate bytes unchanged).
- Synthesis integration: LOG OL-D9, this file and ROADMAP.
- `ab026fa6`: ADR-013 Amendment 6 rev-1 and the PRD status sentence
  (A6 delegate bytes unchanged).
- A6 integration: LOG OL-D10, this file and ROADMAP.
- ADR-024 review clarifications (OL-D11): ADR-024, PRD §11.1 review update,
  this file, LOG and ROADMAP. No production/test changes.
- Amendment 6 review clarifications (OL-D13): ADR-013 (status/date lines
  and Amendment 6 only), the PRD-overlap status sentence, this file, LOG
  and ROADMAP. No production/test changes.
- Amendment 6 acceptance (OL-D14): ADR-013 status/date lines, heading,
  status paragraph and operator-questions note; the PRD-overlap status
  sentence; LOG, this file and ROADMAP.
- ADR-024 A10 answers (OL-D16): the ADR-024 proposed-amendment Status
  paragraph; LOG, this file and ROADMAP.
- ADR-024 rev-2 dispatch (OL-D17): LOG, this file and ROADMAP.
- ADR-024 rev-2 integration (OL-D18): ADR-024 (`dbc76a2a`, delegate bytes
  unchanged); LOG, this file and ROADMAP.
- ADR-024 rev-2 review dispatch (OL-D19): LOG and this file.
- ADR-024 rev-2 review verdict (OL-D20): LOG, this file and ROADMAP.
- ADR-024 rev-3 dispatch (OL-D21): LOG and this file.
- ADR-024 rev-3 integration (OL-D22): ADR-024 (`aa7253e9`, delegate bytes
  unchanged); LOG, this file and ROADMAP.
- ADR-024 rev-3 re-review dispatch (OL-D23): LOG and this file.
- ADR-024 re-review verdict and R3-1 fix (OL-D24): ADR-024 (status line,
  two A9 rows), LOG, this file and ROADMAP.
- ADR-024 amendment acceptance (OL-D25): ADR-024 (header status/date,
  section status, A10 preamble), LOG, this file and ROADMAP.
- A6 verification and code review dispatch (OL-D26, OL-D27): LOG (new
  entry; OL-D23 to OL-D25 heading times), this file and ROADMAP. Product
  files were then on `ol/a6-candidate` only.
- OL-D31: candidate product tree integrated unchanged through `b11d2a53`;
  landing adds `CHANGELOG.md`, the release-pin tests in `assets/` and
  the three tracking files.

## Test Results

- OL-D49: the old-Mac guarded serial gate (rev15 seal 5, niceness +10)
  **passed** 40/40 commands on `8122c472`,
  20:37:20Z to 00:12:56Z. Pressure level 1 throughout; swap growth 0;
  swapouts 0; owned RSS peak 5.27 GB. Evidence in
  `host-evidence-rev15-seal5-gate/`.
- OL-D48: the independent seal-5 review reran the five fixture entries
  once each (121/29/10/42/121) and approved seal 5 with P1-1 closed.
- OL-D47: seal 5 passed its five local fixture entries on one pass
  (121/29/10/42/121); dry install exited zero without host contact.
  Neither result is the old-Mac serial gate.
- OL-D46: the independent seal-4 review passed all five fixture entries
  once (318/318) but reproduced P1-1 with a real, fsck-clean late-header
  commit. Seal 4 is rejected.
- OL-D45: seal-4 handoff and artifact hashes match the preparer's
  completion. Its five fixture entries passed once (121/28/10/38/121);
  independent closure and the real host gate are still pending.
- OL-D40: final quiet validation passed runner (121), delivery (28)
  and wrapper (10). Four of 27 deploy tests failed in shared setup
  because it treated a module docstring as executable code. The fifth
  suite and dry install did not run; nothing was deployed.
- OL-D34: main CI run `48719986703` on `7b6cf602` **passed**. Windows A3
  ran 533/533 required leaves once each, including 69 A6. #17 has the
  same 300 failures. On macOS, workflow took 1,527.5 s and cli 804.1 s.
- OL-D33/34: the rev15 local runner fixtures failed both passes. The
  first had 15 errors from nested niceness +20. The second, at +9, had
  one E2E subtest fail while the split's workflow tests ran concurrently.
  Phase 2 reruns everything once, in a quiet window. No old-Mac gate has
  started.
- Baseline at WAVE_BASE: `go test ./internal/workflow -run
  'TestACL135|TestVerifyAnchoredCiteLedger|TestAcceptanceLedger|TestRGAS0'
  -count=1` passed.
- After the R19 integration: the same set plus `TestROCS*` passed
  (221.8 s); gofmt clean. Without the new ledger rows,
  `TestVerifyAnchoredCiteLedger` failed on five unclassified cites.
- After the R29 integration: the full set passed (214.3 s); gofmt clean.
  Without the new rows the ledger test failed on two ranges cited twice.
- After the R20 integration: the full set passed (204.4 s) with no new
  ledger rows.
- After the synthesis integration (`bb62f156`): the full set passed
  (203.2 s) with no new ledger rows; `git diff --check` clean.
- After the A6 integration (`ab026fa6`): the full set passed (206.0 s)
  with no new ledger rows; `git diff --check` clean. The A6 delegate had
  run an older selection without `TestRGAS0`/`TestROCS`.
- After ADR-024 review clarifications (OL-D11): the full five-pattern set
  passed (204.252 s, `GOMAXPROCS=1`, `-p=1`, +10 niceness); protected ADR
  and historical PRD text unchanged, A10 questions sequential, no new
  numeric anchored cites or local-path/token patterns; whitespace clean.
- After Amendment 6 review clarifications (OL-D13): the full five-pattern
  set passed (225.2 s, same settings); ADR lines 1-2 and 5-7167 unchanged;
  new cites checked at `57068039`; whitespace clean.
- After Amendment 6 acceptance (OL-D14): the full five-pattern set passed
  (121.4 s, same settings); whitespace clean.
- After recording the ADR-024 A10 answers (OL-D16): the full five-pattern
  set passed (126.0 s, same settings); whitespace clean.
- ADR-024 rev-2 (OL-D18): delegate reports the full five-pattern set passed
  (135 s); supervisor independently verified scope, protected text, headings,
  full file hash, unchanged source pin and whitespace.
  The deferred supervisor rerun is cleared by OL-D22 below.
- ADR-024 rev-3 (OL-D22): delegate reports the five-pattern set passed
  (127 s). Supervisor rerun on the integrated tracking tree passed the full
  five-pattern set (127.461 s, `GOMAXPROCS=1`, `-p=1`, +10 niceness; no new
  swap-outs while A6 tests ran); whitespace clean.
- ADR-024 R3-1 fix (OL-D24): the full five-pattern set passed (128.653 s,
  same settings; no new swap-outs); protected prefix/suffix and headings
  unchanged; whitespace clean.
- ADR-024 acceptance (OL-D25): the full five-pattern set passed (128.516 s,
  same settings); D1-D9, headings and suffix unchanged; whitespace clean.
- A6 candidate `635bd239` (OL-D26): implementer validation all exit 0
  (see LOG); supervisor reran gofmt, `go vet` (native and windows) and both
  builds on the candidate, all clean. Hosted run 48690429505 passed
  (OL-D29). All 532 required native Windows leaves passed exactly once;
  the A3 step took 1,061 s. The separate #17 inventory failed; its new
  CLI schema test stopped at the same `land` fixture error as v0.23.0,
  before `verify` ran. Shard and full-step timings are in LOG.
- A6 review fixes `6ad175a7` (OL-D28): gofmt and vet clean; `^TestA6CLI`
  passed; manifest and binding guards passed; full `TestA5Windows` 300.3 s,
  533 required leaves each passed once, leaf set equals the manifest;
  both negative controls red.
- Hosted run 48704666803 on `6ad175a7` (OL-D30): all five jobs passed;
  the blocking Windows A3 step took 1,231 s and all 533 required leaves
  passed exactly once, including `A6-T40/no-persistence`. The separate
  #17 inventory had no new top-level failures relative to the first run.
- Landing (OL-D31): the A6-T48 pin check failed on 0.23.0 as intended.
  With the 0.23.1 pin, `./assets/...`, gofmt, vet, CLI build and release
  notes extraction passed. The two candidate runs do not substitute for
  the separate main CI run.
- v0.23.0 evidence is archived.

## Next Steps

1. Amendment 6 review APPROVED WITH NOTES and clarified (OL-D13).
2. Amendment 6 ACCEPTED with the operator's Q1-Q3 answers (OL-D14).
3. Implementation verified (OL-D26); code review APPROVED WITH NOTES
   (OL-D28). Both CI runs and D65 durations are archived; #34 is closed
   unmerged (OL-D29/30). Landing authorized and integrated (OL-D31).
   The split's exact-head `push` run `48737115629` on `8122c472` passed
   and is archived (OL-D41). That evidence does not substitute for the
   pending old-Mac gate.
4. ADR-024 rev-2 integrated as PROPOSED (OL-D18); the second review
   returned NEEDS REVISION (OL-D20); rev-3 integrated as PROPOSED
   (OL-D22); focused re-review APPROVED WITH NOTES, R3-1 applied
   (OL-D24); ACCEPTED by the operator (OL-D25). The legacy PRD status
   can be updated after the release boundary; changing it on the gated
   release line would require a new gated source.
   A later ADR-013 amendment for #19 recipe
   payloads follows A6; no #20/#29 implementation-order change is implied.
   #18 remains later.
5. The old-Mac gate PASSED (OL-D49). Run release-check on this tag
   commit; only on its PASS create and push the annotated `v0.23.1` tag,
   verify the published Release, then mark the cluster SHIPPED, archive
   the handoff and comment on #25.

## Blockers

None. The gate passed (OL-D49) and the push freeze has ended. The gate
claim for this window is spent; there is no retry.

## Context for Next Agent

- Delegates never push; the supervisor integrates by explicit path with the
  co-author trailer. Never touch the primary checkout's uncommitted R3/A5
  work-in-progress.
- Research and drafting run on the supervisor laptop with targeted doc guards
  only; no full suites there while a Mac gate runs.
- Old Mac: ADR-052 serial admission; the working route is recorded in
  LOG U16-143.
- Hosted macOS runners can be cancelled for capacity; rerun only that job.
