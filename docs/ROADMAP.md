# Tessera Patch — Unified Implementation Roadmap

## Legend

| Symbol | Meaning |
|--------|---------|
| ⬜ | Not started |
| 🔨 | In progress |
| ✅ | Complete |
| 🚫 | Blocked |

---

## Current Backlog — Post-v0.18.0 (2026-11-04)

**2026-11-29 operator priorities (after ON)**

**✅ OL-D305 — #59 ACCEPTED (986c0fd6..26ad0e42):** Windows landing
durability and recovery guards. Full advisory comparison remains under #17.

**✅ OL-D303 — #58 ACCEPTED (6322ac15..b60037a4):** Native Git
fixtures and read-only snapshot controls. Full Windows parity remains open.

**✅ OL-D301 — #57 ACCEPTED (c35a87d8..0db188d5):** Check no-record
landing evidence and staged artifacts. Windows durability remains open.

**✅ OL-D293 — #56 ACCEPTED (8cd35652..e9386d51):** Validate generation
dependency snapshots before capture and again at publication.

**✅ OL-D284 — #55 ACCEPTED (bf982739..87963fc0):** Retain latest
verification failure codes and check dependency evidence for freshness.

**✅ OL-D277 — #53 ACCEPTED (cfcbdf0e..2ae18048):** Diagnostic-only missing supersession
manifest probes against main after #52. No new ownership rules.

**✅ OL-D275 — #52 ACCEPTED (579bcb2f..429f1051):** Bounded standalone
history diagnostics. The normal evidence budget is unchanged.

**✅ OL-D255 — #51 ACCEPTED (4b1d6b19..b895d6ef):** Identify the
landing history phase of a limit refusal. No change to proof limits.

**✅ OL-D241 — #50 ACCEPTED (f2087621..734017e3):** Manifest lookup
failures identify the role and actual revision. Aggregate proof limits
and evidence requirements remain unchanged.

**✅ OL-D236 — #49 ACCEPTED (9af06cf3..898ef0a3):** Restore ordered
same-file replacements with incomplete coverage and duplicate safeguards.
The optional compact generator in #47 remains deferred.

**✅ OL-D230 — #48 ACCEPTED (a9760da1..2f6d3e19):** Landing replay
recognizes optional native companions without granting evidence authority.
Aggregate budget and missing manifest attribution remain open.

**✅ OL-D226 — #46 ACCEPTED (b6ab3050..1a2dbeb1):** Read-only replay
allows 8–16 MiB per file, including manifest decoding. Aggregate budget
and publication rules unchanged. Downstream qualification remains blocked.

**✅ OL-D223 — #45 ACCEPTED (d8491e68..e3896acc):** Matrix b6a7bbb7 reviewed at
3bc4751c. Joint qualification 3865bf10 reviewed at da2a273d.
Nested E6 guidance restored the D26 action after review dcbb5469.
Hosted qualification complete; promotion unchanged.

**✅ OL-D218 — #44 ACCEPTED (cfb506dc..0efbcd87):** Comparator
3c39fcca approved at c812ff13; CLI 49c62deb approved at 63688cf9.
Hosted qualification complete. Synthetic B1
qualification passed at 1eabf700. Design 4b6f5bc8 reviewed at 932e9c83
for read-only implementation only. Authentication remains external.

**🔨 OL-D188 — v0.24.0:** Pair historical #29 with independently
reviewed current-effect evidence and prospective #39 binding. Start
with read-only graph checks (approved at a6834f8a). Paired traversal
approved at 828020a0. Directory continuity accepted at ac2a1baa.
Replacement-chain coverage approved at 423e6720. Prospective lifecycle
checks approved at 6c60ff72. Read-only CLI reviewed at 8d3bba46;
**✅ #43 ACCEPTED (OL-D210), d28af91a..92aa975e:** deterministic
lifecycle ordering and hosted qualification complete. Downstream
baseline, prospective authorization and release remain blocked.

**✅ Dependency best practices (OL-D186):** #42 `ab011d3f..c05f3ba0`
accepted. See the [prerequisite review checklist](dependencies.md#best-practices-when-a-prerequisite-changes).

**✅ Historical #29 integration accepted (OL-D182):** `91a89bb2..de6fab08`
approved by `5093a15d`; six historical cases and hosted CI passed.
#39 remains mandatory and blocked on a new baseline.

**✅ Partition accepted (2026-12-16, OL-D164):** `895bad68..e7aaa4d1`
passed hosted qualification after review `b00a9cbd`. Release remains
blocked on #29 and fresh serial qualification after the rev17 timeout.

**✅ Candidate accepted (2026-12-15, OL-D139): v0.24.0 — #29 same-byte
binding correction.** `722f6973..b1c67f43` passed hosted qualification.
OL-D140: R5 confirmed. OL-D145: main CI passed. Rev16 stopped before
tests. OL-D147: rev17 approved for one guarded ADR-052 validation
within the extended window, then release-check on success.
The operator moved #29 ahead of the rest of #19
because it blocks another team. Slices: C1 read-only assessment, C2a
kind-generic A6 publisher, C2b publication/recovery, C3 binding-only
readers; release with the #19 slices already on `main`. #19 P4/slice 3
and #20 follow in the next release. The read-only #25 rerun was
completed under OL-D109. `WAVE_BASE` `722f6973`.
**OL-D108:** C2a `2c962ae7` needs revision (R1–R7: retry durability,
checked-object continuity, evidence ownership, timestamps and platform/
alias qualification). Not integrated; bounded repair and a fresh review
precede C2b. C1 and #25 remain independent. No candidate CI or long gate
is dispatched for this rejected head.
**OL-D109:** #25 rerun reviewed; default v0.23.1 flags now explain the
original `t3code` parent drift, features still exit 2 at the current
anchor; comment posted, #25 open. Main's owner-less `inventory-unreadable`
advisories are slice 2a's intended rule (release-note item).
**OL-D110:** C2a repair `372933bd`; R1/R2/R5 decided on the operator's
behalf (R5 atime clarification flagged for confirmation); follow-up and
fresh closure review next.
**OL-D111:** follow-up `f53d786c` implements OL-D110; exact-head closure
review dispatched.
**OL-D112:** C1 assessment `e28f0c16` pushed, independent review dispatched.
Disclosed proof omissions are not accepted; empty-lane barrier repair
remains C2b scope. Integration waits for accepted C1 and C2a.
**OL-D113:** C2a approved with notes at `f53d786c`; supervisor fixed the
four notes at `a58bbb4b` (C2b review re-checks them). Empty-lane no-op
ratified. C2b waits for C1's review.
**OL-D114:** C1 `e28f0c16` needs revision (writes on two refusal paths,
substitution without B's closure or Rule 6, eight high findings).
Assessment hosts follow `recipeassess` (amends OL-D107 decision 7);
`.tpatch/` patch paths refuse; fixed trailer grammar. Repair dispatched.
**OL-D115:** C1 repair `527dce22` pushed; independent closure review
dispatched.
**OL-D116:** C1 closure review found two CI-red guards and a digest
order defect; supervisor fixed them at `d9d999ad`; C1 accepted. C2b base
`d90f3f88` (C1 + C2a); C2b dispatched with barrier decision C2b-1.
**OL-D117:** C2b `7daf9366` implemented and pushed, not accepted;
independent review next, including its autonomous choices and the
carried-forward C1/C2a supervisor fixes. C3 waits.
**OL-D118:** C2b `7daf9366` needs revision. C1/C2a rechecks closed;
AVP-141 and two test gaps fixed at `7420b53d`. Repair explicit
changed-input discard for proved-owned prepared work, then re-review on
the committed tree. No change to resume authority; C3 remains on hold.
**OL-D119:** C2b explicit clearing repair `7ddd48bb` pushed. Independent
closure review covers `7daf9366..7ddd48bb` (F1–F4); C3 awaits acceptance.
**OL-D120:** closure review closed F1–F4 but found a second proof
allowance on missing-stage discard and unbound final removal. Supervisor
repair `098acdfb` awaits independent closure review; C3 waits.
**OL-D121:** R2 and N1 closed. R1 remains open for different subject
bytes observed at the same path; share one capture during reconstruction.
**OL-D122:** Single-capture repair `2cc027c2` pushed for independent
R1 closure review. C3 remains on hold.
**OL-D123:** C2b accepted at `2cc027c2` (review `d91a3d47`, R1 closed).
C3 dispatched on `v024/c3-readers` with decisions C3-1..C3-7.
**OL-D124:** C3 `5305fecd` pushed; independent review dispatched.
**OL-D125:** C3 needs revision. Repair the seven snapshot, binding and
dependency-output findings, then obtain independent closure before
candidate integration.
**OL-D126:** Repair `6f510e73` pushed; independent F1–F7 closure pending.
**OL-D127:** Six findings closed. F3 still misses a truncated object
body and restoration of a commit confirmed missing during ancestry.
**OL-D128:** `b1d3fb17` passes both sets of reviewer probes. Independent
F3a/F3b closure pending.
**OL-D129:** F3a closed. Repair two F3b regressions at the 4,096-object
limit; retain valid siblings and the typed limit diagnostic.
**OL-D130:** `78eff79c` passes both real-Git observation-limit cases.
Independent C3 acceptance pending.
**✅ OL-D131:** C3 `2cc027c2..78eff79c` accepted by `cc681d24`, closing
R1/R2. All #29 implementation slices are accepted. Assemble and review
the v0.24.0 candidate; hosted CI and release gates remain open.
**OL-D132–133:** Candidate guidance `67f32e3e` plus its historical CLI
digest projection await independent review on `v024/guide-projection`.
Release integration base `1536e25e`; no main landing or tag.
**OL-D134: ✅ Guidance accepted with notes** (`1536e25e..be7af017`).
Clarify the recipe parent help before hosted candidate validation.
**OL-D135: ✅ Product accepted for CI.** Help note closed; hosted
qualification, main landing, serial gate and release-check pending.

**In progress (2026-12-12, OL-D51): #19 manual recipe provenance.**
The legacy PRD records ADR-024 acceptance. Draft and review the separate
ADR-013 recipe amendment first; implement only after acceptance. Proposed
Amendment 7 was ACCEPTED at rev-4 (OL-D59); implementation proceeds in
its slice order, read-only assessment first. The host snapshot prerequisite
is reviewed (`2cfb33c5`, OL-D65); the codec/proof library is integrated
through `4bf8ccfb` (OL-D71), with the AVP-134 CI repair `cfbba1fd`
(OL-D74). **✅ Slice 1b accepted** at `0d103b56` (OL-D75): the immutable
plan and read-only assessment CLI are on `main`, not in a release.
**✅ Slice 2a accepted** at `b796d1b7` (OL-D86): enforce recipe ownership
before consumption and provide an internal read-only lifetime selector.
**✅ Slice 2b P0–P3 accepted** at `e85a4e29` (OL-D106), not in a release.
Range `a3bda795..e85a4e29` (fast-forwarded via draft PR #37) adds
bounded gate decoding (R2), pending barriers at dispatch and every
library boundary, workspace-wide slot protection (R6) and read-only
recovery inspection. Closure review confirms eleven of review
`8d830752`'s thirteen findings closed; direct repair `f4153408` adds
accept's missing receipt-slot preflight and corrects recover's bounded
observation wording; `76afc9a2` registers that preflight in the parser
call-site guard. All five blocking jobs passed at `2af990c7`; the ten
Windows failures addressed by `64243538` did not recur. The #17
nonblocking suite still timed out in workflow. Focused review `b86db5d6`
returned NEEDS REVISION at `2af990c7` (OL-D96): accept missed records
outside the strict grammar, and reconcile folded typed refusals into
blocked results. `a85d0b9e`, `a3ef3b53` and `0f5e48f2` repair both
(OL-D97); run `49165583073` and a fresh closure review target exactly
`a69e681d` (OL-D98). Review closes F1/F2's intended routes but finds a
post-write publication-error regression (OL-D99). `df532b45` repairs that
classification and adds workflow/CLI recovery regressions (OL-D100).
R1 closed; `21813ce9` repaired the subsequent partial-accept refusal
(R2), which passed independent closure with one SPEC wording note,
since applied. All five blocking jobs then passed at the unchanged PR
tip `e85a4e29` (run `49176834250`). The nonblocking Windows suite
showed no new failure names since `2af990c7`; its 40-minute workflow
timeout still limits coverage. The operator authorized the fast-forward.
P4 (typed selection, participation
preflight and reporting/persistence) remains unimplemented. Nothing from
2b is integrated. No receipt writer or Windows cutover is enabled.
#20/#29 and #18 retain their order.

**✅ v0.23.1 SHIPPED (2026-12-12, OL-D50):** #25 A6 historical-closure
options for a human-requested investigation (ADR-013 Amendment 6):
adjustable closure bounds, a chosen recorded walk start and opt-in
`upstream_merged` explaining features, in `--no-write` runs only. Gated
`8122c472`, tag commit `f15d1618`, Release published by tag CI
`48904308150`. #25 stays open for the reporter's rerun.

**✅ v0.23.0 SHIPPED (2026-12-10, U16-146):** #25 slice A3 (historical
closure explained by recorded landings) and the overlap-replay path-byte
fix. Gated `66e05ee3`, tag commit `78c42117`, Release published by tag CI
`48620839008`. #25 stays open for the v0.23.1 options.

**Runner update (2026-12-10, U16-138 to U16-145):** Attempt 4 is
authorized without a restart, with capture before 10:47Z, admission
before 11:00Z and a 16:00Z hard stop. Rev14 preparation hit two fixture
failures, caused by a frozen whole-host process-table mock; only test 14
was corrected. Seal 1 (06:46Z) was rejected by independent review (P1:
the spent-attempt check did not enforce zero retries). Seal 2 adds only
that predicate and its tests. It was sealed at 07:24Z after all five
fresh fixture entries passed once without retries. The independent
review approved seal 2 with notes at 07:38Z (no P1/P2). **Attempt 4
PASSED** on `66e05ee3` (07:44–11:02Z): 39/39 commands, mechanical gate
PASS, 0 retries, zero swap-outs. Failed evidence and seal 1 are
preserved. The operator approved release-check, the v0.23.0 tag and
publication (U16-144). Release-check passed and `v0.23.0` is tagged on
`78c42117`; tag CI is publishing (U16-145).

**2026-11-30 unattended authorization:** 07:40:52.483Z to
23:40:52.483Z. Continue implementation/review rounds and validation toward
release; record autonomous decisions instead of waiting for the operator.
All existing approval and release gates remain. At the deadline pause
and preserve unfinished work without discard or rollback. The older
schedule-based release deferral is superseded; CURRENT confirmation 12
and LOG record the window and conservative validation cutoffs.

**Runner readiness:** window-only rev8 passed fresh independent review,
APPROVED WITH NOTES with LOW notes only (08:05Z; independent 116/116
fixtures plus 6/6 supplemental checks). New-window remote readiness passed
on its first attempt (LOG 08:25Z): 116/116 fixtures and both guarded
smokes. No product candidate or full gate yet.

**A3 implementation gate (08:17Z correction):** U16-9's premature
worktree implementation was stopped and its checkout preserved. Rev-5
(`e6b70c2`) returned NEEDS REVISION (R5-1 HIGH case aliases, LOG 08:51Z);
rev-6 (`4c3c9b3`, 25 R29 tokens, T1–T95) also returned **NEEDS
REVISION** (LOG 09:54Z): sparse shadow preimages, unchecked nested E6
passes and publication before snapshot admission are HIGH. Rev-7
(`975da48`, T1–T121) closed the rev-6 HIGH findings but returned
**NEEDS REVISION** (LOG 10:55Z): R7-3 MED, a Windows root handle held
across allocation retention. Contract rev-8 (`9f09ac5`, T1–T125,
phase-scoped handles under U16-19–U16-22) fixed between-phase cleanup
but returned **NEEDS REVISION**: unresolved first-phase directory
identity (HIGH), final-prune compatibility (MED) and two test
clarifications. Rev-9 (`5b8e256`, T1–T131) returned NEEDS REVISION
(LOG 11:42Z). Rev-10 (`9479633`, T1–T138) returned NEEDS REVISION
(LOG 12:15Z): cleanup ownership and publication-time context binding.
U16-33–U16-40 directed rev-11 (`2bcc767`, T1–T141), which returned
NEEDS REVISION (LOG 12:47Z): registration reads can decide outside the
identity bracket. U16-41–U16-46 directed rev-12 (`5b6bbea`, T1–T143),
which returned NEEDS REVISION (LOG 13:10Z): the spelling preflight
misses case aliases. U16-47–U16-50 directed rev-13 (`9fc4b9f`), which
returned NEEDS REVISION (LOG 13:29Z): a lexical root-common can bind a
foreign registration. U16-51–U16-55 directed rev-14 (`f486d0f`), which
returned NEEDS REVISION (LOG 13:51Z): a frozen positive root-common
check survives a between-allocation metadata change. U16-56–U16-60
direct a bounded rev-15, pinned at `f31f96f`, which returned NEEDS
REVISION (LOG 14:15Z; five MED). Rev-16, pinned at `ff6e9b3` under
U16-61–U16-66, returned NEEDS REVISION (LOG 14:32Z; two MED test-contract
fixes). Rev-17, pinned at `262949c` under U16-67–U16-70, returned
APPROVED WITH NOTES (LOW only, LOG 14:44Z); Amendment 5 is accepted at
rev-17 (U16-71). The first product handback is incomplete: nested
verification still rejects the composed-tip control and mandatory Windows
cases are absent. Revision is in progress (U16-74/U16-75). Independent
review additionally found ordinary admission/panic-cleanup,
proof/cache and native-evidence guard defects (U16-76, LOG 18:46Z).
Product R2 restores the composed-tip control while refusing the unrecorded
edit, but independent review returned NEEDS REVISION (two P1 cleanup and
binding-precedence defects, two P1 guard gaps, one P2 E6 order defect;
U16-80). Frozen R3's five fixes passed independent review on macOS with
two test follow-ups: binding provenance and E6 expectation separation
(U16-91). T95/forward was a comparator-oracle error, now 7/7 (U16-81);
that fix and the CI-selector guard follow-up passed independent review
with LOW notes (U16-84/85). Hosted CI exposed two Linux blockers: a
replacement worktree can go undetected (T141(c)), and the config-read
budget fails (ACL63). Draft do-not-merge PR #31 (now closed, branch kept)
collected native evidence for the test-only corrections `befcc00` and
wiring-r5 `395edbd4`. Wiring-r5 needs revision (U16-89/90/93/95).
Bounded test-only wiring-r6 `7cb83894` adds the three missing behavioral
assertions; six affected authentic leaves passed and fresh independent
review/full-package validation is pending (U16-96).
G1–G10 and the pre-evidence-envelope ordering assertion remain open.
Hosted CI also showed the S6 source analyzer overflowing its stack on R3's
tracked production files, failing `internal/cli` on macOS, Linux and
Windows; this explains the S7 failures (U16-94). A local probe traced the
crash to `runAnchoredClosure`'s new deferred closure (U16-95). Five new R3
tests fail in the Windows full suite (U16-95). T118 awaits an operator
decision on `git_version` (U16-93). A3's blocking Windows step passed
natively. Neither R3 nor the integration is an accepted A3 candidate.
The 13:45Z
checkpoint passed without approval, so no v0.23.0 gate runs this window;
the goal is an unreleased, reviewed, CI-green candidate (U16-73).

| Priority | Deliverable | Boundary |
|---|---|---|
| First: #25 — ✅ A3 SHIPPED v0.23.0 | Refusal reproduced on released v0.22.0, with native downstream and synthetic controls. ADR-013 Amendment 5 rev-2 (`16a8df1`) answered review 1 (F1–F9), but the delta review needs revision: N1 HIGH macOS Unicode path arguments, N2 MED inherited Git repository selectors, N3 MED invalidation of inherited explanations, N4–N6 LOW. Rev-3 (`12a3123`) also needs revision: R3-1 lossy older path lookups, R3-2 byte loss in `WildmatchLiteral` (released replay), R3-4 reuse of a withdrawn proof (HIGH), and R3-3 shadow-only config (MED). Rev-4 (`bfc5a84`: A3 refuses on non-ASCII paths and when repository-selection variables are set, per the operator; #30 tracks the existing defect) also needs revision: R4-1 HIGH all-ASCII pathspec-magic and non-canonical paths still reach lossy lookups; R4-2 MED ordinary fail-fast sets the sticky latch. Rev-5 (`e6b70c2`, under U16-4–U16-8: 24 R29 tokens, T1–T77) also needs revision: R5-1 HIGH canonical ASCII case aliases read as absent, turning V10's new-file veto into a false pass. Rev-6 follows U16-11 (A3-only `path-alias-hazard` refusal from host-independent tree and spelling checks plus a filesystem absence witness) and U16-12; contract still PROPOSED. The shared-helper path fixes also correct released overlap replay. Conditional v0.23.0 is again in scope under the new 16-hour authorization. Operator confirmations are in CURRENT. Runner rev7 passed independent review with notes and old-Mac readiness; the new window's runner rev8 passed independent review with LOW notes and fresh remote readiness (116/116 fixtures and both smokes, LOG 08:25Z). Full gate blocked pending a reviewed product candidate, passing exact-head CI and fresh guarded admission. **Update (U16-129):** The gated SHA `66e05ee3` is on main, and exact-head CI 48134491638 passed. On the Mac, runner defects voided attempt 1. In attempt 2, ADR-052's swap-out guard stopped the gate during S7AQ after 8 of 39 commands had passed, with no test failure. There is no gate pass, release-check or tag; any further attempt needs operator approval. **Update (U16-133):** The operator authorized attempt 3. Rev12 passed independent review with notes, but expired undeployed: the sealed LAN route was unavailable, and the operator's answer arrived after the 22:32Z capture cutoff. Nothing ran on the Mac. Another attempt needs a new window, a reviewed rev13 and a route decision. **Update (U16-136):** Rev13 ran attempt 3 once over NetBird. Commands 01–08 passed. ADR-052's swap-out guard then stopped S7AQ after a single 312 MiB burst, with `cli.test` at 4.0 GiB and no test failure. Rev11 stopped the same way with Photos idle, so host compressor state, not Photos, is the working hypothesis. There is no gate pass, release-check or tag. Attempt 4 needs host remediation (a restart is recommended), a new window and a reviewed rev14. **Update (U16-143 to U16-146):** Rev14 seal 2 passed independent review; attempt 4 PASSED (39/39, 0 retries); release-check passed; tag `v0.23.0` on `78c42117`; Release published by tag CI `48620839008`. **SHIPPED.** | Fix-cluster WAVE_BASE `f91e7e5`; conditional v0.23.0 for core A3. Proven recorded landings may explain changes with or without hard edges. A1/E1–E6 remain unchanged; no release before reviewed contract, implementation, controls and gates. |
| ✅ OL — #25 A3 options SHIPPED v0.23.1 | ADR-013 Amendment 6 (D58–D65) ACCEPTED (OL-D14); implementation returned and verified (OL-D26). Independent review APPROVED WITH NOTES, 5 LOW (OL-D27/28). Both candidate heads passed CI; evidence archived and #34 closed unmerged (OL-D29/30). **Source approved and landed for CI only** (OL-D31): the reviewed tree through `6ad175a7` was integrated through `b11d2a53`, with v0.23.1 notes and pins in the landing commit. The options let an operator adjust bounds, choose a recorded walk start or admit an `upstream_merged` explaining feature; every later commit is still proven. The slow A5 tests now have their own 40-minute shard at `8122c472` (OL-D38). | Exact-head CI `48737115629` passed. Seals 3 and 4 rejected; seal 5 independently APPROVED WITH NOTES, P1-1 closed (OL-D48). **Old-Mac serial gate PASSED 40/40 on `8122c472`** (OL-D49). Release-check passed; tag `v0.23.1` on `f15d1618`; Release published by tag CI `48904308150` (OL-D50). **SHIPPED.** |
| Next: #19, then #20 + #29; #18 later (OL research ✅) | Read-only legacy inventory and ADR drafting in [PRD §10](prds/PRD-legacy-migration-adoption.md#10-operator-questions). OL-D1 runs the three research tracks in parallel; one synthesis then drafts the joint ADR-024 amendment. R19 ([note](state-of-the-art/case-studies/legacy-adoption-2026-12/gh19-manual-recipe-provenance.md), OL-D5), R20 ([note](state-of-the-art/case-studies/legacy-adoption-2026-12/gh20-pre-manifest-patch-adoption.md), OL-D7) and R29 ([note](state-of-the-art/case-studies/legacy-adoption-2026-12/gh29-same-byte-binding-correction.md), OL-D6) are integrated. The joint ADR-024 proposal ([A1-A11](adrs/ADR-024-patch-generation-manifest-boundary.md#proposed-amendment-legacy-adoption-and-same-byte-binding-correction-20--29)) received APPROVED WITH NOTES (OL-D11: 0 HIGH, 4 MED, 6 LOW); the operator answered all eight A10 questions (OL-D16). Rev-2 is integrated as PROPOSED at `dbc76a2a` (OL-D18), removing dependents from correction identity. The second review returned NEEDS REVISION (OL-D20); rev-3 is integrated as PROPOSED at `aa7253e9` (OL-D22), keeping adoption duplicates a current Q3 admission check, limiting writer refusals and separating post-final cleanup. The focused re-review returned APPROVED WITH NOTES; its R3-1 fixture rows are applied (OL-D24), and the operator ACCEPTED the amendment (OL-D25). Implementation still follows #19 (A10 Q1). #18 follows. | No migration writer, history rewrite, downstream write or implicit verification pass. Not a dependency of #25. #19-first implementation order remains unless explicitly changed. |
| Backlog: #30 | Bind the repository, common directory, object store and each shadow's private index explicitly so `verify` replay never writes the caller's index when `GIT_DIR` and similar variables are exported. Found by the A3 contract delta review at the Git-command level; not yet reproduced through the CLI. | Pre-existing in v0.22.0; workaround in #30. Not in v0.23.0 or v0.23.1 scope (operator, 2026-11-29); A3 refuses under those variables, so it adds no exposure. |
| Backlog: #28 | Represent an upstream condition on a requested feature, have `next` respect it, and list requests for explicit review after reconciliation. | Routine case: a maintained provider needs a parity check after an upstream release. No hard edge, automatic approval or replay. Use the manual procedure below until implemented. |

**#28 today:** `tpatch add --slug parity-native-resume "<request text>"`.
In the request text put `DEFERRED`, the upstream release and immutable
reference, the related slug **as prose**, and what gap to check. Leave the
feature `requested`; keep it on a manual post-reconcile checklist rather
than feeding it to `tpatch next`, which still says `analyze`. After the
specified release, use `tpatch status --json` and read the request. Start
assessment with `tpatch analyze <slug>`, defer again with `tpatch edit
<slug>`, or document that it is already covered with `tpatch reject <slug>
--reason obsolete --note "..." --evidence <repo-path>`. Registration is
not approval. See the [worked example on #28](https://github.com/tesseracode/tesserapatch/issues/28#issuecomment-7237844827).

**ON, 2026-11-28: ✅ ACCEPTED.** Gated commit `2fd0eea` (source range
`1f5e44b..2fd0eea`): GH #13 replay guidance corrected with guards
(`57a977c`), GH #28/#29 synthetic triage posted (both open), GH #18–20
dispositions proposed. The full guarded serial gate passed on the old
validation Mac under ordinary load (gate03, rev4 runner: 39/39 commands,
8/8 checks, 10,189 s) after gate02 failed on two runner defects; exact-head
CI 46134651619 passed. No release, default-policy change or lane retry.

**MW window, 2026-11-15: ✅ ACCEPTED.** Source range
`f61e2b6..efc3660`: nine GH #15 shipped labels and the FAQ SPEC link are
corrected, with public parity and the coupled normalized document-hash
projection updated without changing historical AP/S6/S9 oracles.
Initial source, guard revision `e48b026`, and the
[legacy-migration proposal](prds/PRD-legacy-migration-adoption.md) each
received independent APPROVED verdicts. Exact candidate `efc3660` passed
the full guarded serial gate (39/39 commands, 36 uncached test commands,
8/8 mechanical checks, 11,004.1 s) and CI 43703465056 (all five test jobs).
The PRD remains PROPOSED pending ten operator decisions, not authorization
for migration code. No release, lane retry, machine cleanup or other
issue implementation. WAVE_BASE `f61e2b68b8b23e43cb1fdfdf24cda95f87588c04`;
window began 2026-11-15T09:41:12Z, gate completed 13:22:27Z before the
21:41:12Z ceiling. Trailing consolidation is tracking-only.

**FW follow-up, 2026-11-14: ✅ ACCEPTED.** Operator-approved S6 merge
with unchanged family coverage and updated serial/CI/lane parity;
TW-Q1 private drafts renamed to `.go.txt`; TW-Q2 existing release bodies
and existing CI release job use canonical tagged CHANGELOG notes; GH #26
closure and private crash-report deletion. No additional CI jobs or paid
service. `WAVE_BASE=c294b686e970feb9848041124a41f33a7d75db72`.
Housekeeping is complete: both renames preserve bytes, the report is
deleted, GH #26 is closed, and all four release bodies match their tagged
CHANGELOGs. CI/S6 implementation passed review, full gate and hosted CI;
cleanup and full lane gates on the validation machine remain deferred.
FW rev-1 found a CI timeout-guard conflict with the helper's opaque
`sh file` invocation. Rev-2 invokes the executable helper directly and
adds the regression fixture, without changing that guard's fail-closed
behavior. Rev-2 `a1bce30` static review **APPROVED** and admitted targeted
checks, formatting, vet and build **PASS**. The tracking-only candidate
is **published at `d8c46ce`: serial gate PASS (39/39 commands, 8/8 checks,
11,050.8 s); hosted CI 43555426725 PASS (all five test jobs).**
Accepted source range **`c294b68..d8c46ce`**; trailing consolidation is
tracking-only. S6 took 465.07 s with sampled tree peak 3.19 GB; no crash
or memory-pressure stop. No new release requested.
Terminal handoff archived under **2026-11-14T07:26:22Z**; CURRENT is IDLE.
GH #26's detailed historical row below is retained as evidence; its
terminal state is **CLOSED/completed at 2026-11-14T03:46:59Z**.

**Live inventory** (refreshed 2026-11-06T03:24Z): 11 open GitHub issues,
16 closed issues, zero open PRs. GH #9 is CLOSED/completed as of
**2026-11-04T20:47:37Z**.
GH #13 is CLOSED/completed as of **2026-11-04T15:15:52Z**; v0.18.0 is
published. The operator-authorized account retry resolved the external
closure blocker without new roles/scopes or agent authentication changes.
GH #15 recipe authority, GH #11/#16/#23 prepare/check/intent-bundle work and
GH #13 operation replay are shipped, not pending backlog.
**v0.19.0** (GH #25 C1–C2 overlap assessment, the wave-close serial switch)
was published on 2026-11-06T14:37:14Z; GH #25 stays open for A1, B and C3.
**Update 2026-11-06T16:37:59Z**: the operator authorized a 10-hour window
(deadline 2026-11-07T02:37:59Z, WAVE_BASE `fddf4bd`): ✅ W0 fixture
daemon leak + `make release-check`; ✅ D (GH #26/#24 answers, ADR-013
Amendment 4 draft, PROPOSED); ✅ W1 GH #25 A1 (W2's arbitration fail-fast
leak folded in); all accepted at `7b690b2` (CI 42278212760, serial
validation-machine gate PASS). ✅ **v0.20.0** published
2026-11-07T00:32:31Z (tag `495ca59`, tag CI 42311466816 green).
Decisions are recorded as NW-D* in `docs/handoff/CURRENT.md` and its
HISTORY archive.

**Update 2026-11-07T02:30Z**: after reviewing the window's decisions, the
operator dispatched a housekeeping wave (HK, WAVE_BASE `7a8f00b`, operator
present): ✅ ADR-013 Amendment 4 design review (GH #26; rev-4 APPROVED,
Amendment 4 ACCEPTED 2026-11-07; N1 next window); ✅ ADR-013 status line
fix; ✅ `wave-close-check [3/8]` ancestor check; ✅ hosted observer
limits (NW-D25); HK1 at `9aaf136` (code review APPROVED, CI 42336508316
green). ✅ **HK accepted** at close commit `41f2538` (CI 42341338991 green;
serial validation-machine gate PASS, 42/42, wave-close-check 8/8). No
release authorized; the changes ship with the next release (v0.21.0).

**Update 2026-11-12T20:31:32Z**: the operator authorized a 12-hour
unattended window (TW, deadline 2026-11-13T08:31:32Z, WAVE_BASE
`dd4c082`, TW-D1). Wave 1: ✅ **v0.22.0** — GH #26 N2 plus a refresh of
the 52 displaced `verify_anchored.go` doc cites (SW-D25; ✅ `f66523a`,
review APPROVED); released (gated `3239556`, serial validation-machine
gate PASS 42/42 at 2026-11-13T00:35:46Z, CI 43304207390 green after a
re-run of a job GitHub never assigned a runner, TW-D13; tag `v0.22.0` on
the tracking commit that logs the PASS). ✅ SW-Q1: the 72
private third-party copies deleted (TW-D2; TW-Q1 open). Wave 2 (reviewed
and validated; CI on its first close commit `c92d371` failed one frozen
source pin, PIB-391, fixed in `420c485`, review APPROVED, TW-D29; ✅
**ACCEPTED**: serial validation-machine gate 3 PASS 42/42 at the close
commit `d71a067`, CI 43349254199 green, TW-D35): ✅ cite guard
(`verify_anchored.go` cite ledger, review APPROVED rev-2, 9/9 mutants
killed); ✅ GH #17 prerequisites (SW-D15; review APPROVED; remaining casts
inventoried, TW-D25); ✅ ROCS8 build-once fixture (SW-D14; review APPROVED
WITH NOTES; about 245 s saved per gate, TW-D27); ✅ TW-D6 post-tag status lines; ✅ S6
shard-merge measurement (measure only: about 570 s per gate saved, but
peak RSS 3.10 GB against at most 1.84 GB per shard; not adopted, TW-Q3,
TW-D36). Window closed 2026-11-13 (IDLE); no extension (TW-D33). Operator answers:
delete the private `bin/` third-party copies (SW-Q1); GH #25 B not now.

**Update 2026-11-11T00:41:56Z**: the operator authorized a 16-hour
unattended window (SW, deadline 2026-11-11T16:41:56Z, extended to
2026-11-12T02:41:56Z by the operator (SW-D12), WAVE_BASE
`c5bc3f8`): ✅ GH #26 N1 (Amendment 4 D40/D41/D44); ✅ test-time
profiling (measure only, SW-D14); ✅ validation-run queue (private runner, SW-D7);
✅ `bin/` snapshots and local whole-tree checks (SW-D11, review APPROVED WITH NOTES, answered; SW-Q1
open); ✅ **v0.21.0** released (gated `f7beb47`, serial validation-machine
gate PASS 42/42 at 2026-11-11T20:45:53Z, CI green; tag `v0.21.0` at
`fc6e80f`, the tracking commit that logs the PASS; a GitHub Actions outage
stranded the tag CI, so the GitHub Release was published by hand under
RELEASING.md, SW-D23, SW-D24). Follow-ups if time allows: ✅ GH #26 N2 (code
review APPROVED rev-3, docs review APPROVED, runtime validation passed with
all 12 mutations caught; SW-D16, SW-D17, SW-D22; close commit `a37e512`,
CI 43105851377 green, serial validation-machine gate PASS 42/42,
wave-close-check 8/8; unreleased), ✅ GH #18–#20
read-only rebaseline (SW-D13), ⬜ low-risk profiling fixes (deferred, SW-D18),
✅ GH #25 B design (private, reviewed; SW-D19, SW-D20), GH #17
inventory (✅ read-only, SW-D15), ✅ stale `verify_anchored.go` doc-cite
inventory (private; patch next window, SW-D25). ✅ **SW closed** at
2026-11-12T00:48:26Z (IDLE); the handoff is archived in
`docs/handoff/HISTORY.md` with the SW-D* decisions, as are the HK-D*
decisions. N1 progress: code
`6bb6d13` APPROVED on review; D44 item 1 measured — it blocks under
Amendment 4 rev-4 and passes under rev-5 (D44 only, SW-D9); design review
rev-5 APPROVED. D44 item 2 (t3code, SW-D10): N1 moves `attention-notifications`
to the genuine new base; every verdict is unchanged, and the remaining block
is D42's R14b case for N2.

This dated snapshot supersedes the September 22 post-v0.17 queue below.
It is **analysis and prioritization, not implementation authorization**.
**Update 2026-11-04T16:16:08Z**: the operator authorized a 12-hour GH #9
window (deadline 2026-11-05T04:16:08Z, WAVE_BASE `064bc38`). GH #9 is ✅
shipped (`b8a5f37`) and closed. The optional read-only GH #25/#26 v0.18
reproduction ran during GH #9's validation wait (GH9-D13), and both issues
still reproduce. **Update 2026-11-05T08:43Z**: the operator-approved
gate-time reduction window (WAVE_BASE `7e0d63f`) shipped lane mode opt-in
(`6b3a4ac`; row below). Nothing else in this snapshot is dispatched; the
next window needs a fresh operator assignment. **Update 2026-11-05T18:27Z**:
the operator adopted lane mode for accepted wave closes (GT-D27) and
authorized a 6-hour window (deadline 2026-11-06T00:27:19Z, WAVE_BASE
`4382c33`) for the lane default plus F-V18-1, with a GH #25 PRD draft
(row below). That window shipped (`c03da36`, `7f5f97c`; lane gate PASS in
6,152.8 s) and GH #27 is closed. **Update 2026-11-06T03:24:42Z**: the
operator answered the GH #25 PRD's twelve open questions and authorized a
14-hour window (deadline 2026-11-06T17:24:42Z, WAVE_BASE `2335cca`): W1
empty → serial for the wave-close switch, W2 GH #25 C1–C2, planning docs
for GH #26/#24 plus stale-docs cleanup, and a minor release if W2 ships
(rows below). W1 was accepted at `e41c474`, and W2 and the D track at
`2e44569` (CI green; old-Mac gate serial PASS in 10,816.3 s); v0.19.0
shipped (https://github.com/tesseracode/tesserapatch/releases/tag/v0.19.0). Nothing else is dispatched.

### Open GitHub issues

**#17 candidate update, 2026-12-08 (U16-118/122).** A3 candidate runs
`47777079958` and `47807334210` hit the inventory's 40-minute package
timeout. On candidate `4951f823`, the inventory skips only the duplicate
`TestA5Windows`; the blocking native step still runs it. In
[run 48047612135](https://github.com/tesseracode/tesserapatch/actions/runs/48047612135)
the inventory finished in 24m06s with 299 failing top-level tests, all
also failing on main `ce3d00ad`. A3 and this inventory change landed on
main at `66e05ee3` for the v0.23.0 gate (U16-124/125), not as a tagged
release. The November counts below are historical; #17 remains open.

| Issue | What remains | Readiness / required next step |
|---|---|---|
| GH #9 ✅ | The wave-close untracked-source sentinel could miss source inside nested Git repositories while recursive formatting still saw it. | **CLOSED/completed 2026-11-04T20:47:37Z** (12-hour window from 16:16:08Z; record in `docs/handoff/HISTORY.md`). Shipped in `b8a5f37` (dispatch `aa98763`; range `064bc38..b8a5f37`, tracking through the closeout commit) as `scripts/wave-close-untracked-sentinel.sh` (`[2/8]`): files inside untracked nested repositories are classified with the parent's ignore and allowlist rules, `.git` is never traversed, and Git failures fail closed; 20 fixtures plus 18 mutation guards. Independent review APPROVED (one MEDIUM finding fixed forward); native CI 41873614423 passed (Windows full suite audited against GH #17, no new failures); fresh guarded old-Mac full gate PASS (42/42 commands, 13,093 s). |
| GH #17 | Make the full Windows repository suite pass, including path, permissions, symlink/junction and shell/process assumptions. | Separate, broad portability effort. Preserve all blocking native checks; remove the full-suite exception only after genuine success. Latest accepted audits retain 224 known legacy top-level failures, not the issue body's older inventory. **Inventory 2026-11-11 (SW-D15, read-only):** CI 42981546617 (`536f1a8`) reports 236 top-level failures in 8 packages, but that count is truncated and not comparable: `internal/cli` panics in `TestAVPPathsAndSlugSafety/AVP-192` (unchecked type assertion, `internal/cli/prepare_avp2_test.go:391`), which aborts the rest of the cli binary, and `internal/workflow` hits the step's 20-minute timeout, contradicting the CI comment that no package times out. Two prerequisite fixes for a complete inventory: a checked assertion in AVP-192, and a longer timeout for the allowed-failure step (its argv is pinned by `prepare_s7_ci_timeout_guard_test.go` and `intent/avp_guards_test.go`, which must move with it). **Prerequisites landed in TW wave 2 (`6953fef`, `dc76fa2`). Complete inventory 2026-11-13 (TW-D34, read-only):** at `d71a067` (CI 43349254199) the Windows full-suite step finishes in 20m21s under its new 40-minute timeout, with no panic and no timeout: 299 top-level failures in 8 packages (cli 177, workflow 44, gitutil 35, rescap 22, store 16, candidate 2, provider 2, intentpub 1). Against `3239556` (235, cli aborted at 112), 65 failures are newly visible and one earlier `internal/gitutil` failure now passes. Not scheduled. |
| GH #25 | Define truthful current-anchor verification/consolidation when independently landed features touch the same file and the child changes the parent's exact postimage. | **Still reproduces on v0.18.0** (2026-11-04, read-only; GH9-D13). Minimal case: parent exit 0 before the child lands; after the child lands, the parent exits 2 at `landed-content-absent` (`post_apply_patch_replay_clean`) although both features record complete coverage. The Fusion fixture still blocks on `parent-landing-drift`. Historical landing evidence alone does not establish current-tree equality, and a metadata-only consolidation is not a new source landing. Separate from GH #18 and #22. Planning draft: `docs/prds/PRD-overlap-verification-consolidation.md` (Draft, 2026-11-05; recommends a read-only assessment first, then ordered-stack verify for the single-child case behind an ADR-013 amendment, with consolidation as a runbook). **2026-11-06:** the operator answered all twelve open questions (recorded in `docs/handoff/CURRENT.md`) and authorized slices C1–C2. ✅ **C1–C2 ACCEPTED** (window W2, `2335cca..2e44569`; release v0.19.0): design rev-2 after an UNSOUND rev-1; code review rev-1 NEEDS REVISION (F1–F4), rev-2 **APPROVED** (23/23 mutants killed); committed `f9b477f`, pushed with the D track at `2e44569` (OV-D15); CI 42175737134 green; old-Mac gate serial PASS in 10,816.3 s after two lane resource stops (OV-D17). The issue stays open: B and C3 are not authorized. ✅ **A1 (ADR-013 Amendment 3) authorized 2026-11-06T16:37:59Z** (10-hour window W1). Design round 1 UNSOUND (F1 `HEAD` A→B→A, F2 merges, F3 child context drift, F4 arbitration leak); rev-2 adds D36 (captured `HEAD` throughout), D37, P9 and P10; 16 manual mutants killed; design round 2 **APPROVED** (Amendment 3 ACCEPTED); code review round 1 NEEDS REVISION (F1 HIGH `verify --all` counted a pass whose record write failed, F2 MEDIUM Windows shim rows; fixed in `e142bfd`, 3/3 mutants killed), round 2 **APPROVED**; committed `2354df9`, `e142bfd`; local validation passed; close commit `7b690b2` (v0.20.0 release candidate) pushed; CI 42278212760 green on all five jobs; validation-machine gate (serial, `WAVE_BASE=fddf4bd`) **PASS** (42/42, 10,868.0 s). **ACCEPTED**; release v0.20.0. |
| GH #26 | Correct obsolete hard-parent historical-anchor selection after a genuine re-landing, even when patch/recipe bytes are unchanged. | **Still reproduces on v0.18.0** (2026-11-04, read-only; GH9-D13). At t3code `5ce5d79`, four roots fail at `parent-landing-drift`; `attention-notifications` still selects historical base `75bfc26`. The v0.1.4 port case gives the same result as v0.16.0 for all 11 roots. Next: define generation-bound anchor selection or actionable truthful refusal/migration; no fake patch changes, forged generations or history rewriting. Distinct from GH #25. **2026-11-06:** GH #25's Fusion member-level explanation (A3/C3) is folded into this work (operator, GH #25 Q9). Planning PRD `docs/prds/PRD-historical-anchor-relanding.md` (Draft, independent review APPROVED rev-3, 2026-11-06). **2026-11-06T16:37:59Z:** the operator answered §9 Q1–Q6 (all as recommended; recorded in `docs/handoff/CURRENT.md`). **2026-11-06:** ADR-013 Amendment 4 drafted (PROPOSED; D40–D45, tests T1–T10); design review round 1 NEEDS REVISION (R14b "predates" wording, divergent branches), fixed; round 2 APPROVED. **2026-11-07 (HK):** the further design review the operator requested found four rounds of gaps (shallow repositories, Amendment 3 interaction, aggregation of ancestry answers, forward mode, and release pins), answered in rev-2 to rev-4; rev-4 APPROVED and Amendment 4 is **ACCEPTED** (tests T1–T16, D44 pinned pass criterion). **2026-11-11 (SW):** ✅ N1 (D40, D41, D44) shipped in **v0.21.0**; D44 passed under Amendment 4 rev-5 (SW-D9). At t3code `5ce5d79`, `attention-notifications` now replays at the genuine new base `19785c6`; all four failing roots still exit 2 at `parent-landing-drift`, because the member's only exact attestation is outside their anchors' history (D42's R14b case, SW-D10). ✅ N2 (D42, D43): code `de17a87`, `79ea861`, `4bc690b` (static review APPROVED rev-3) and docs `881b383` (review APPROVED); runtime validation on the validation machine passed (20 targeted tests, N2-M1..M12 caught, `internal/workflow` `ok`; SW-D22 corrects one mutation's expected-failure list). Approved: close commit `a37e512`, CI green, serial validation-machine gate PASS (42/42). **Released in v0.22.0 (2026-11-13).** |
| F-V18-1 (GH #27) | The authoritative recipe example in `docs/agent-as-provider.md:80` has a top-level `"version": 1`, which no `ApplyRecipe` has ever had. Since v0.17.0 such a recipe is `recipe-undecodable` and `apply --mode execute` refuses it. | Found during the GH #25 reproduction (GH9-D15). Filed as GH #27, fixed in `c03da36` and closed: the field is removed and the assets recipe-schema guard now strict-decodes the doc example, with sensitivity fixtures. |
| GH #18 | Verify/migrate legacy cumulative-recorded stacks without treating successful replay at an old candidate base as proof of current stack integrity. | Read-only classification on v0.18, followed by an accepted ordered-stack/migration contract. Historical v0.15.1 cases contain multiple V7/V8 failure classes, not one blanket bypass. **Rebaselined 2026-11-11 on the v0.21.0 candidate (read-only, SW-D13):** at `copilot-api@e2d7ce4` the counts are unchanged (53 failed: V8 38, V7 16, V10 6, intent 1), with the same 29/9 own-base V8 split and the same 10/2/2/2 V7 classes; at downstream HEAD four newer features inherit the malformed-parent class (V7 20). Scope stands. |
| GH #19 | Persist/adopt provenance for manual preimage-bearing recipes, preserving exact owner bindings and truthful unknown historical generation times. | Rebaseline current producers and downstream examples, then accept the required PRD/ADR. No fabricated provenance, live-tree fallback or non-atomic publication. **Rebaselined 2026-11-11 (SW-D13):** the four Path B V10 failures reproduce at `e2d7ce4`; `implement --manual` now publishes ADR-036 coverage but still no provenance (ADR-036 D6/D16 leave adoption here). The downstream later hand-wrote provenance sidecars whose `generated_at` is taken from the commit that first added each recipe; verify accepts them and cannot tell them apart, so the contract must also classify such existing sidecars. |
| GH #20 | Adopt legacy canonical patches that lack generation manifests, including unchanged-byte refresh cases. | Rebaseline, then explicitly decide typed adoption/unknown provenance. ADR-024's historical-v1-backfill prohibition cannot be bypassed; candidate-base reachability is not replay proof. **Rebaselined 2026-11-11 (SW-D13):** 24 D2 findings at both `e2d7ce4` and downstream HEAD; the recommended `feature patch refresh` is still a no-op that creates no manifest; candidate bases still split 6 apply / 18 fail. Scope stands. |
| GH #21 | Mechanically migrate recognized old recipe schema shapes and every affected hash binding, or refuse safely. | Accept/revise the doctor contract first. Preserve strict source-shape checks, backups/recovery and idempotence; bound provenance/generation/verify/landing evidence makes this more than a JSON rename. |
| GH #22 | Acknowledge reviewed later-touch overlaps with evidence bound to the relevant features, paths, generations and order. | Contract planning after rebaselining. Acknowledgement must expire when its bindings change and must not bypass preimages, authorize stale overwrite or turn failed verification green. |
| GH #24 | Broaden which operation shapes can earn complete recipe coverage beyond the current conservative preimage-bearing write-file domain. | Explicitly non-blocking, planning-only ADR/PRD work. Define total cross-base classifications and proof/compatibility before any schema or consumer expansion; preserved replace/append execution is not complete coverage. Planning PRD `docs/prds/PRD-coverage-operation-domain.md` (Draft, independent review APPROVED rev-2, 2026-11-06). **2026-11-06T16:37:59Z:** the operator answered §9 Q1–Q6 (all as recommended): option G opt-in gates, built only when a concrete user needs complete replace/append coverage; the answers are recorded in the PRD (2026-11-06, reviewed with GH #26's Amendment 4 draft). No implementation authorized. |
| GH #12 | Compact absorbed features using full/intent/stub/drop retention tiers without losing absorption or dependency provenance. | Evidence-gated research. Resolve live dependents and destructive acceptance; local landing is not proof of upstream absorption. GH #14 may supply transformations, but retention policy remains GH #12's responsibility. |
| GH #14 | Verify reorder/reparent transformations through patch commutation rather than editing dependency metadata and assuming equivalence. | Evidence-gated planning: compare both orders from the same immutable base, require normalized tree equality/tests and transactional evidence updates. The broader commutation/search track still needs another real upstream-transition study. |

GH #18-22 and #25-26 contain historical-version reports; they are not freshly
reproduced v0.18 regressions. Neither the strict cutover nor the later releases
prove that every legacy migration case is solved. Keep reproduction, contract
acceptance and implementation as separate decisions.

### Named documentation-only tracks

| Track | What it is | Current gate |
|---|---|---|
| [WP-004 dependency suggestions](whitepapers/WP-004-auto-feature-dependencies.md) | Suggest hard/soft/no dependency with evidence and confidence; the narrow first candidate is read-only `feature deps suggest`, not automatic DAG mutation. | Approved paper research and the previously preferred later planning seed. Revalidate citations and explicitly open/accept a PRD before code. |
| [Recurring patches](prds/PRD-recurring-patches.md) | One stable feature slug across repeated generations, with declared expected churn/reasons. | Paper design approved; needs accepted `ADR-recurring-patch-metadata-boundary` and current producer/event alignment. No scheduler, silent application or recurrence metadata as replay authority. |
| [Hotfix](prds/PRD-tpatch-hotfix.md) | An urgent-patch fast path through intent preparation, with optional CVE metadata and later promotion/backfilled intent. | Draft/unrouted; refresh the old baseline. Existing apply/record/dependency safety remains intact. |
| Upstream Git / patch-management strategies | Queued `research-upstream-git-strategies` brief below: durable Git history versus feature/generation history versus materialized source, LTS/major lines, backports and patch-store layouts. | Research first; no selected architecture, history rewrite or implementation. Recheck whitepaper numbering at dispatch. The multi-major workflow is a scenario, not an established standard named "Lib Flow." |
| [WP-006 Git substrate/non-Git behavior](whitepapers/WP-006-tpatch-substrate-and-non-git-mode.md) | Honest Git-init/preflight and explicit metadata-only capability boundaries. | Exploring; rebaseline current non-Git `prepare` behavior. No hidden native VCS or substrate-plugin implementation grant. |
| [WP-007 decision tickets](whitepapers/WP-007-decision-tickets-and-ticket-tracking.md) | A small external/hybrid Markdown decision-map experiment linked to features and planning documents. | Exploring; the current recommendation is not to add a tpatch feature type. No CLI/schema work without evidence of a concrete tpatch-owned gap. |

### Validation-infrastructure follow-ups

| Item | What it is | Current gate |
|---|---|---|
| Old-Mac full-gate time reduction ✅ | Experiment to bring the guarded old-Mac `make wave-close-check` from the measured **3h38m1s** to **at most half (≈1h49m)** with identical coverage: same 42 top-level commands / 39 uncached test shards, same blocking-CI partition and `-count=1` semantics, and no memory or CPU starvation (normal pressure, no new swap-outs, load bounded). Candidate levers to measure, not assumed: bounded shard concurrency where memory allows, compile-cache reuse that keeps tests uncached, shard rebalancing and toolchain/IO overheads. | **✅ SHIPPED opt-in 2026-11-05** (12 h window from 2026-11-04T22:51:49Z, WAVE_BASE `7e0d63f`; record in `docs/handoff/HISTORY.md`). Shipped in `6b3a4ac` (range `7e0d63f..6b3a4ac`, tracking through the closeout commit) as `scripts/wave-close-test-lanes.sh` and the `WAVE_CLOSE_TEST_LANES=2` Makefile switch: two lanes running the identical 42 commands / 39 test shards, a shard-01 barrier and a serial tail for the three hosted-observer shards; serial remained the default when this row shipped (lane mode became the default in the next row). Measured on the old Mac in scratch trials: **5,958 s and 5,970 s** against 13,093 s serial (about 54% faster, under the ≈6,540 s target), normal pressure, no new swap-outs. Independent review APPROVED after 1 HIGH and 9 MEDIUM code findings and 2 MEDIUM doc findings were fixed; native CI 41963870311 passed; fresh guarded old-Mac **serial** gate PASS at `6b3a4ac` (42/42 commands, 14,327 s, slowed by an external OneDrive resync). Evidence-only old-Mac **lane** gate PASS at `6df4ced`: the full `make wave-close-check` in **6,330 s** end to end (42/42, exact parity, no new swap-outs). The operator then adopted lane mode for accepted wave closes, with one 60 s admission per gate (GT-D27; next row). |
| Lane-mode wave-close default + F-V18-1 ✅ | Operator-approved (GT-D27): `make wave-close-check` runs check 8 in lane mode by default (`WAVE_CLOSE_TEST_LANES=0` = serial), with one 60 s pressure admission per gate and a calm-retry-then-serial fallback. Same window: fix F-V18-1 (the `docs/agent-as-provider.md` recipe example carries a top-level `version` the strict decoder rejects) with a strict-decode guard, and draft the GH #25 planning PRD. | ✅ SHIPPED 2026-11-05 (`b41a073`..`7f5f97c`, WAVE_BASE `4382c33`): lane default + guards and the F-V18-1 fix in `c03da36`, GH #25 PRD Draft in `7f5f97c`. CI 42096817879 green; first accepted lane-mode wave close PASS at `7f5f97c` (6,152.8 s, 42/42). GH #27 closed. Archive: HISTORY `2026-11-05T21:31:47Z`. |
| Wave-close empty value = serial ✅ | Operator revision of LW-D2 (2026-11-06): an empty `WAVE_CLOSE_TEST_LANES` selects serial, like `0`; `2` selects lanes; any other value, including whitespace-only from the environment, still fails closed. The switch is exported and read as data (OV-D3). | ✅ **ACCEPTED** (`2335cca..e41c474`). Review APPROVED (rev-2); committed `3303cc2` and pushed. Lane gate #1 at `3303cc2` FAILED [5/8] on the non-terminal `Cluster state` token (protocol, OV-D10); CI 42163688451 green; W1 close commit `e41c474` pushed; its CI 42170715937 green; lane re-gate at `e41c474` **PASS** (07:32Z) (window W1, WAVE_BASE `2335cca`). |
| Arbitration fail-fast leaves pending advisories ✅ (folded into W1) | Found while designing GH #25 W2's nested verify (2026-11-06): when closure arbitration fails fast (`arbitrateClosure`'s `fail`, `internal/workflow/verify_anchored.go`), `verifyRunContext.pendingAdvisories` and `pendingMemberBaselines` are copied into the result but not cleared, so in a `verify --all` run a later feature's arbitration starts with the earlier feature's leftovers. W2's nested verify saves and restores this state, so the assessment is not affected. | Scheduled 2026-11-06 (10-hour window W2). **Reproduced and folded into W1** (NW-D17): A1 design review round 1 raised it as F4 because promotion makes cross-entry state verdict-relevant. Fixed as ADR-013 Amendment 3 D37 (drain on both paths); `TestA1VerifyAllArbitrationFailFastDoesNotLeak` fails without the fix. Code review APPROVED with W1 (round 2); **ACCEPTED** with W1 at `7b690b2` (validation-machine gate PASS); release v0.20.0. |
| Partial-clone fixture daemon leak ✅ | AC-L68/AC-L69's fixture (`startGitDaemon`, `internal/workflow/verify_landed_partialclone_test.go`) starts `git daemon`, which runs the real `git-daemon` as a child; `stop()` killed only the wrapper, so every full test run orphaned two listening daemons on 127.0.0.1 (27 found on the validation machine on 2026-11-06, OV-D17). | 10-hour window W0: start the real daemon directly and add a guard that fails on the old launch. Independent review APPROVED (round 3; rounds 1–2 findings were in `release-check`, not the fixture); local validation passed; committed `583f7dc`, pushed with `6eb98a0`; CI 42268412048 green. Its validation-machine gate failed on a push during the run, not on code (NW-D23/NW-D24); W1's gate at `7b690b2` covers it: **PASS**, no fixture daemon left afterwards. **ACCEPTED**; release v0.20.0. |
| Release-candidate rule + `make release-check` ✅ | OV-D18: release history is mixed — the CHANGELOG section was in the tag commit for v0.14.0, v0.16.0 and v0.19.0, and in gated source for v0.15.0, v0.17.0 and v0.18.0. Operator-approved rule: the CHANGELOG section and release-guard pins land in gated source; the tag commit differs from the gated commit only in tracking files. | 10-hour window W0: `make release-check` enforces the rule before tagging; AGENTS.md Wave-Close Checklist gains a release item. Review round 1 NEEDS REVISION (F1 `GIT_LITERAL_PATHSPECS` bypass, F2 directory replacing a tracking file; both fixed), round 2 APPROVED WITH NOTES (LOW mutant parse, fixed with an `sh -n` guard), round 3 **APPROVED**; local validation passed; committed `583f7dc`, pushed with `6eb98a0`; CI 42268412048 green. Its validation-machine gate failed on a push during the run, not on code (NW-D23/NW-D24); W1's gate at `7b690b2` covers it: **PASS**, no fixture daemon left afterwards. **ACCEPTED**; release v0.20.0. |
| Private snapshots break local whole-tree checks ✅ (gofmt: TW-Q1) | Found in W0 local validation (2026-11-06, NW-D12): old source snapshots under the ignored `bin/` directory make `gofmt -l .`, `go vet ./...` and `TestS7CIFullSuiteTimeoutGuard`'s filesystem walk fail on the dev machine. CI and the validation machine use clean checkouts and are unaffected. | Not scheduled. Options: store snapshots with a non-`.go` suffix or outside the repository, or have the S7 owner walk skip Git-ignored paths. Until then local runs scope those three commands to repository files. **Done (SW-D11, TW-D2):** a private `bin/go.mod` stub plus a module-boundary rule in the S7 walk keep `go vet ./...`, `go test ./...` and the walk out of `bin/`; the 72 third-party copies were deleted (SW-Q1). Two private draft test files still fail to parse under `gofmt -l .`; TW-Q1 asks what to do with them. |
| Observer child-budget headroom ✅ | The hosted observer tests (`s7ObservedHostedBudgets`, `internal/cli/prepare_s7_registration_test.go`) give their child `go test` a fixed wall-clock budget. On the old Mac in serial mode, AM-AO's child uses about 88% of its 4 m budget, AQ about 83% of 8 m and AP about 65% of 8 m. Gate-time E2 run 1 showed that a ×1.13 slowdown is enough to fail AM-AO (GT-D18). | Not scheduled. A latent flake risk even in serial mode on slower hosts. Any fix changes test budgets or child-build cost and needs its own review; the lane runner keeps these shards in a serial tail instead. **2026-11-07 (NW-D25): it now fails on hosted CI.** Main CI 42311467064 (`495ca59`) failed AQ on macOS at 513.5 s against the 480 s inner budget, in the PIB-487 mutation row, while the tag run on the same commit passed AQ in 309.7 s; recent hosted macOS AQ package times ranged from 59 s to 409 s. Needs a scheduling decision. **2026-11-07: scheduled (HK, operator).** AM–AO, AP and AQ get double inner limits (HK-D3); the time profiling is a separate row below. **Landed in HK1 `9aaf136`** (code review APPROVED; CI 42336508316 green, both observer jobs). |
| Validation-run queue ✅ (private) | A validation-machine gate validates one commit for about 3 hours. Pushing to `main` during a run broke its serial fallback (NW-D24), and runs for different versions cannot be lined up. Operator (2026-11-07): add a mechanism to queue validation runs for different versions even when `origin/main` advances. HK makes the tracked `[3/8]` check and the private runner accept a pushed `HEAD` that `origin/main` has moved past (HK-D2); a queue is the next step. | Not scheduled. Design questions: where the queue lives (the private runner on the validation host or a tracked script), one run at a time with a FIFO of commit SHAs, per-run isolated checkouts and evidence, and how a queued run reports to the handoff. **Done (SW-D7):** a private, untracked queue on the validation machine: first in, first out, one worker, expired entries recorded and not run, verdict taken from the gate's own verdict line; 15 self-tests pass and seven mutations are caught. It never changes the reviewed runner. |
| Test-time profiling ✅ (measured; ROCS8 fix ✅, others ⬜) | Operator (2026-11-07): time the tests that take longest and find out whether the cost comes from too many tests running, unoptimized tests, or computation the tests genuinely need. Starting points: the hosted observer categories (AR core ~527 s, AQ ~449 s, AP ~371 s, AM–AO ~274 s serial on the validation machine), mutation-sensitivity rows that compile mutated packages (for example PIB-487), and the slowest `internal/workflow` and `internal/cli` shards. | Not scheduled. Measure first (per-test wall time from `go test -json`, child-build counts, package compile time), then propose. Plan only; no budget or test changes without a reviewed wave. **Measured 2026-11-11 (SW-D14):** the largest single saving is the `internal/workflow` ROCS8 family, where about 60 subtests each rebuild the same reconcile fixture (~600 s per gate); a build-once-and-copy template is the first proposal. Second, the S6 shards may each rebuild the per-process `s6ContractBaseline` (188 s); a shard merge is an unmeasured hypothesis and would change the CI partition, so it needs a decision. The S7 type-check shards and PIB-221's cold cross-builds are cost the tests genuinely need under the parity environment. About 1,050 s of 04-go wall time is not CPU time and is not yet explained. No change made; each fix needs its own reviewed wave. **ROCS8 template landed in TW wave 2 (`7ac05c0`):** measured on the validation machine, the ROCS8 family takes 731 s with fresh builds and 460 s with the template, about 245 s saved per gate after its two new guard tests (TW-D16, TW-D27); the rest of each acceptance row is acceptance work (TW-D18). **S6 shard merge measured after TW gate 3 (TW-D36):** the four S6 commands take 1,050 s and one merged command 474-481 s with identical passing results, because each shard repeats a once-per-process setup of about 195 s; the merged command's peak RSS is 3.10 GB against at most 1.84 GB per shard, and the shards were split on 2026-10-29 to bound memory. Not adopted; the operator decides (TW-Q3). |
| Validation machine: serial gates ⬜ | Lane mode stopped or was skipped on the validation machine in every recent window because its swap use stays above the lane limit even when idle (OV-D17, NW-D9/NW-D10). Operator (2026-11-07): keep serial for now; the operator will report when the machine is cleaned up. 2026-11-16: operator-approved disk cleanup freed about 40 GiB of regenerable caches and clean checkouts, keeping all evidence (LOG); it does not change the swap condition. | Gates there run `WAVE_CLOSE_TEST_LANES=0` until the operator reports the cleanup; then retry lane mode once. |
| GH #15 post-release label drift ✅ | TW-D24 reported stale planned/unreleased wording. MW reinspection found SPEC already correct; nine guide labels and the FAQ anchor needed correction. | **ACCEPTED in MW at `efc3660`**: corrected in `cb35556`, with public parity and sensitivity coverage. CI exposed the coupled feature-layout hash projection; `e48b026` adds its exact reviewed delta, retaining all historical AP/S6/S9 hashes. Independent reviews, targeted tests, full serial gate and exact-head CI passed. Historical Unreleased parser fixtures remain unchanged. |
| GH #13 post-release wording debt ⬜ | MW-D4: README/template and adjacent user-guide summaries still describe the operation-replay consumer as future separate-release work, although it shipped opt-in in v0.18.0. | Not authorized in MW. Correct the current summaries in a separate reviewed documentation change, preserving the distinction between coverage and independent replay authority and checking coupled parity/hash guards. |

**TW-Q3 attended follow-up, 2026-11-13 (measurement only):** the requested
higher-memory trial completed and its raw evidence was verified. Merged S6
passed alone and beside one other test command; neither trial crashed,
triggered a resource stop, or needed more than the required quiet minute
before/after execution. This is not a full lane gate and does not adopt
the merge. Keep the existing partition and serial-gate policy pending
operator authorization, review and full-gate validation; validation-machine
cleanup remains carried over. Detailed results are in CURRENT and LOG;
raw evidence stays private.

### Deferred families and unscoped ideas

- **Merge-topology ordering and reordering for overlap explanation**
  (operator request, 2026-11-06, GH #25 Q2). GH #25's v1 orders explaining
  descendants by attestation-commit ancestry only and refuses merge
  topologies. Follow-up research: when parallel landings joined by a merge
  can still be totally ordered on the overlapping paths, and how a verified
  reorder interacts with that ordering. The reorder half builds on
  [GH #14](https://github.com/tesseracode/tesserapatch/issues/14)'s
  commutation-verified reorder/reparent research; merge-commit landings are
  `unsupported-topology` (R9) today. Not scheduled.
- **Structural fingerprints, commutation graphs, search plans, planner audit
  artifacts and vector retrieval** remain research directions in
  [the research roadmap](state-of-the-art/research-roadmap.md), not separate
  ready implementation tickets. The structural/search family requires another
  real upstream-transition study; it overlaps GH #14 rather than adding an
  already-approved parallel feature.
- **Persisted anchors/richer operation identity** remain a separate future
  contract choice. [ADR-036 D8](adrs/ADR-036-recipe-coverage-authority.md)
  deliberately persists no contextual anchors; GH #13's ephemeral candidate
  anchors do not remove that boundary. Broader completeness in GH #24 must not
  be mistaken for automatic authorization of a persisted-anchor schema.
- **Capture/context extensions** include session-stop auto-promotion,
  agent/IDE/Git hooks, dependency/version snapshots and separate metadata
  storage. Foundational capture/privacy/session/generation work has shipped;
  rebaseline each older proposal rather than reimplementing it. Auto-promotion
  on session stop remains explicitly deferred to `PRD-record-context-summary`.
- **Older M14/M18+ ideas** include parent-drift auto-rebase, parent-patch resolver
  context, per-dependency version ranges, stacked-PR delivery, cost/token
  budgets, multi-repo orchestration, a web dashboard and parallel feature
  workflows. These are unscoped ideas, not implementation commitments.

**Documentation reconciliation**: `docs/CLUSTERS.md` retains a September 22
snapshot; the operation-replay PRD header still says implementation is
undispatched; the research roadmap and older future bullets include foundations
that have since shipped. PRD design status is not implementation status, as
`docs/prds/README.md` explains. Preserve reviewed historical/design surfaces;
use this snapshot, release evidence and current tracking for the live queue.
Old recipe-modernization bullets are partly superseded by GH #15, not a second
unimplemented copy of generation authority. No research file or frozen planning
surface was rewritten during this analysis. ✅ The `docs/CLUSTERS.md` and
operation-replay PRD header cleanup shipped in the window D track
(`2e44569`, 2026-11-06).

### GH #9 window recommendation — dispatched 2026-11-04 as a 12-hour window

Recommend **8 hours dedicated to GH #9** for one complete implementation,
independent review and fresh acceptance cycle:

| Budget | Work |
|---|---|
| 1.5 hours | Reproduction, bounded fix, focused regression/sensitivity fixtures and independent review |
| 4 hours | Fresh complete guarded old-Mac gate; native source CI may overlap |
| 1.25 hours | Closeout/tracking push and exact-tip native CI |
| 1.25 hours | Resource admission delays and limited revision/coordination buffer |

The last complete gate took **3h38m1s**. Recent required native jobs took
**55.6-74.0 minutes** across the source/main/tag/final-tracking runs.
A late failure requiring a full gate restart adds approximately another
3h38m; **10-12 hours** is the more conservative choice if that restart
headroom is wanted. These are measured planning estimates, not a completion
promise; never shorten checks or silently extend the window.

On explicit authorization, fetch/record a fresh `origin/main` WAVE_BASE,
confirm latest-main CI and retain the accepted guarded resource/serial
validation protocol. Do not reuse the S9 base or restart its ended timer.
Keep GH #17, migration/coverage expansion and upstream-Git research outside
the GH #9 slice. Suggested subsequent triage is a bounded v0.18 reproduction
pass for GH #25/#26, with GH #17 as a separately scoped portability effort;
the remaining contract/research tracks keep their own gates.

---

## M0 — Bootstrap ✅

**Goal**: Go module, CLI skeleton, build pipeline.

See `docs/milestones/M0-bootstrap.md` for task list.

## M1 — Core Store & Init ✅

**Goal**: `.tpatch/` data model, `init`, `feature add`, `status`, `config`.

See `docs/milestones/M1-core-store.md` for task list.

## M2 — Provider & Analysis ✅

**Goal**: Provider abstraction, `provider check`, `analyze`, `define`, `explore` with heuristic fallback.

See `docs/milestones/M2-provider-analysis.md` for task list.

## M3 — Apply & Record ✅

**Goal**: Deterministic apply recipe, `implement`, `apply`, `record`, patch capture (tracked + untracked).

See `docs/milestones/M3-apply-record.md` for task list.

## M4 — Reconciliation ✅

**Goal**: 4-phase reconciliation (`reconcile`), `upstream.lock`, provider-assisted semantic detection.

See `docs/milestones/M4-reconciliation.md` for task list.

## M5 — Skill System ✅

**Goal**: 6 harness formats embedded, CLI-driven installation, parity guard test.

See `docs/milestones/M5-skill-system.md` for task list.

## M6 — Bug Bash Validation ✅

**Goal**: Pass the reconciliation bug bash end-to-end against tesseracode/copilot-api.

**Result**: Full pass. Feature A → upstream_merged (Phase 3), Feature B → reapplied (Phase 4 with 3-way merge). All 26 tests pass, typecheck clean. See `../tests/tpatch/BUG-BASH-REPORT.md`.

See `docs/milestones/M6-bug-bash.md` for task list.

---

## Future Milestones (Post-MVP)

## M7 — Provider Investigation & Integration ✅

**Goal**: Evaluate Ollama, OpenRouter, and Anthropic as provider options. Implement the best candidate.

**Result**: Anthropic Messages API adapter added alongside the existing OpenAI-compatible provider. Ollama and OpenRouter confirmed to work with the existing provider. Auto-detection extended. See `docs/adrs/ADR-002-provider-strategy.md`.

See `docs/milestones/M7-provider-investigation.md` for task list.

## M8 — LLM Output Validation & Retry ✅

**Goal**: Structured validation of LLM responses, retry with corrective feedback, quality metrics.

**Result**: `GenerateWithRetry` helper with per-phase validators (JSON for analyze/implement, non-empty for define/explore). Raw responses logged to `artifacts/raw-<phase>-response-N.txt`. Config key `max_retries` + `--no-retry` CLI flag.

See `docs/milestones/M8-llm-validation.md` for task list.

## M9 — Interactive Mode & Harness Integration ✅

**Goal**: `tpatch cycle --interactive` for human-driven flow + `tpatch next` protocol for harness-backed (Claude Code, Copilot CLI, OpenCode) integration.

**Result**: `cycle`, `test`, `next` commands shipped. `tpatch next --format harness-json` emits structured tasks (phase, instructions, context_files, on_complete). `tpatch test <slug>` runs the configured `test_command` and records validation status. All 6 skill formats updated, parity guard extended. Harness integration guides for codex (`docs/harnesses/codex.md`) and Copilot CLI (`docs/harnesses/copilot.md`) written.

See `docs/milestones/M9-interactive-harness.md` for task list.

## Refinement (2026-04-17) — SDK evaluation + presets + tracking cadence ✅

**Goal**: Evaluate OpenRouter/OpenAI/Anthropic Go SDKs and codex/copilot-cli harnesses; adopt the simplest integration with proven parity; strengthen tracking cadence.

**Result**: No third-party provider SDKs adopted (stdlib suffices for our narrow `Check`+`Generate` surface). Added `tpatch provider set --preset` for one-line vendor switching. Wrote harness integration guides for codex and Copilot CLI. Rewrote AGENTS.md context-preservation rules with a per-trigger cadence cheatsheet. See `docs/adrs/ADR-003-sdk-evaluation.md`.

## Distribution (2026-04-17) — `go install` + CI workflow + v0.3.0 release ✅

**Goal**: Make `go install github.com/tesseracode/tesserapatch/cmd/tpatch@latest` work and add a free CI workflow.

**Result**: Renamed the module path to match the repo (`github.com/tesseracode/tesserapatch`). Added `.github/workflows/ci.yml` (matrix ubuntu+macOS, `go-version-file: go.mod`, gofmt/vet/build/test/install smoke). Tagged `v0.3.0` locally; ready to push.

## Planning (2026-04-17) — Native Copilot auth research + PRD ✅

**Goal**: Plan a "native" Copilot auth provider. Confirm whether the existing `copilot-api` proxy is officially supported and whether `github/copilot-cli` is open source.

**Result**: Confirmed `copilot-api` is reverse-engineered and explicitly unsupported by GitHub; confirmed `github/copilot-cli` is closed-source (only README/install/changelog/LICENSE published). Wrote `docs/prds/PRD-native-copilot-auth.md` with a two-phase recommendation (M10 managed proxy, M11 opt-in native PAT provider). Shelling out to the `copilot` CLI is explicitly rejected — it burns premium requests and re-runs its own agent loop. M11 is soft-blocked on a ToS question (can tpatch send editor headers against `api.githubcopilot.com`?).

## M10 — Managed Copilot Proxy UX ✅ (delivered 2026-04-17, pending review)

**Goal**: One-command access to GitHub Copilot via the `ericc-ch/copilot-api` proxy, without tpatch taking on process-supervision responsibilities. **See ADR-004 for the locked-in decisions.**

**Scope**: Global config file at `~/.config/tpatch/config.yaml` (XDG-honouring; macOS defaults to `~/Library/Application Support/tpatch/config.yaml`), reachability probe (`GET /v1/models`, 2s timeout), warn-but-continue on `init`/`provider set`, hard-fail on workflow commands (`analyze|define|explore|implement|cycle`), first-run AUP warning persisted once per user, no log piping, Windows deferred.

**Delivered**:
- `internal/store/global.go` + `types.go::CopilotAUPAckAt`
- `internal/provider/probe.go` (`Reachable`, `IsLocalEndpoint`, `IsCopilotProxyEndpoint`)
- `internal/cli/copilot.go` + `cobra.go::loadAndProbeProvider`
- CI release automation in `.github/workflows/ci.yml` (tag-triggered GitHub Release via `softprops/action-gh-release@v2`, free)
- Tests in `internal/store/global_test.go` (6) and `internal/provider/probe_test.go` (5)
- `docs/harnesses/copilot.md` refresh

**Opt-out**: `TPATCH_NO_PROBE=1` for offline/CI steps.

## M11 — Native Copilot Provider (opt-in) ✅ (delivered, pending review)

**Goal**: First-party Go provider speaking directly to `api.githubcopilot.com` — port of the copilot-api/litellm pattern (session-token exchange via `copilot_internal/v2/token`). Removes the Node/Bun dependency. **See ADR-005 for the locked-in decisions.**

**Blueprint**: ericc-ch/copilot-api's `src/lib/api-config.ts` + `src/services/github/` — client ID `Iv1.b507a08c87ecfe98`, VS Code Copilot Chat editor headers, session-token refresh on ~25-min cadence. ~350–400 LOC of Go.

**Gate**: Requires `provider.copilot_native_optin: true` in global config + acceptance of AUP warning. Editor-header policy ships as-is; will switch to an official compatibility endpoint once GitHub documents one.

**Delivered**:
- `internal/provider/copilot_{auth,login,headers,native}.go` — device-code flow, session-token exchange, on-disk auth store (0600, atomic write, symlink-reject), editor headers matching copilot-api 0.26.7, 401-retry-once semantics.
- CLI: `tpatch provider copilot-login`, `copilot-logout`, `--preset copilot-native`, opt-in gate enforced in `provider set` + `config set`.
- `docs/faq.md` (macOS config-path note, auth-file locations).
- Harness doc updated with "Native path (experimental)" section.

**Opt-in**: `tpatch config set provider.copilot_native_optin true` → `tpatch provider copilot-login` → `tpatch provider set --preset copilot-native`.

## M12 — Provider-Assisted Conflict Resolver ✅ (Tranche B2, v0.5.0)

**Goal**: Phase 3.5 of reconcile — when 3-way merge fails, provider resolves each conflicted file in a shadow `git worktree`. Validation gates output; accept/reject is atomic.

**Scope doc**: `docs/milestones/M12-provider-conflict-resolver.md` (PRD: `docs/prds/PRD-provider-conflict-resolver.md`, ADR: `docs/adrs/ADR-010-provider-conflict-resolver.md`)

**Ships**: shadow worktree plumbing, per-file sequential resolver, Go-in-tree + configurable syntax validation, `reconciling-shadow` state, 6-skill update, ≥5 golden scenarios.

**Out of scope** (v0.5.x follow-ups): parallel calls, chunked context for huge files, opt-in heuristic fallback, auto spec-drift refresh.

## M13 — UX Polish & Quick Wins (Tranche C1, v0.5.1) ✅

## M13.5 — Correctness Fix Pass (Tranche C2, v0.5.2) ✅

Six confirmed findings from the v0.4.3..v0.5.1 delta review, shipped as a focused correctness-only release before starting M14.

- c2-resolve-apply-truthful — silent correctness bug on `reconcile --resolve --apply` (shadow → real tree copy was never happening for auto-apply). Fix: shared `workflow.AcceptShadow` helper used by both manual and auto paths.
- c2-refresh-index-clean — `DiffFromCommitForPaths` no longer leaks intent-to-add entries (uses `GIT_INDEX_FILE` temp index).
- c2-recipe-hash-provenance — stale guard now detects recipe content drift (sha256), not only HEAD drift. Legacy sidecars still accepted.
- c2-remove-piped-stdin — piped stdin auto-confirms remove, matching shipped v0.5.1 contract.
- c2-amend-append-flag — new `amend --append`; replace stays default; mutex with `--reset`.
- c2-max-conflicts-drift — 8 doc sites corrected to match runtime default of 10.

8 regression tests added. Code-review verdict: APPROVED. See `docs/supervisor/LOG.md`.

## M13.6 — Shadow Accept Accounting Fixes (Tranche C3, v0.5.3) ✅

Three external-reviewer findings on the v0.5.2 shadow-accept flow, shipped as a focused correctness release before M14.1.

- c3-separate-resolution-artifact — dual-writer schema collision on `reconcile-session.json` split into `resolution-session.json` (resolver-owned) + `reconcile-session.json` (reconcile summary). Manual `reconcile --accept` works again post-shadow-awaiting.
- c3-accept-stamps-reconcile-outcome — `AcceptShadow` now stamps `Reconcile.Outcome=reapplied`. Unblocks ADR-011 D6 label composition.
- c3-manual-accept-regression-test — `TestGoldenReconcile_ManualAcceptFlow` end-to-end guard.

Code-review verdict: APPROVED. See `docs/supervisor/LOG.md`.

**Goal**: Low-risk, high-daily-use-impact improvements. 8 items: apply default mode, stdin add, progress spinner, editor integration, feature amend/remove, recipe stale guard, record lenient mode.

**Scope**: Inline — no separate milestone file for polish tranches.

## M14 — Feature Dependencies / DAG (Tranche D, v0.6.0) ✅

**Goal**: Stacked / dependent features with hard vs soft semantics, topological reconcile, composable derived labels (`waiting-on-parent` + `blocked-by-parent`), cascade-remove, and amend-invalidation tracking.

**PRD**: `docs/prds/PRD-feature-dependencies.md` (commit `fa4bbb6`) — APPROVED WITH NOTES after 3 review cycles.

**ADR**: `docs/adrs/ADR-011-feature-dependencies.md` — **REQUIRED before M14.1 coding starts**. Locks 8 architectural decisions (storage in status.json, DFS cycle detection, Kahn traversal, labels-not-states, created_by hard-only, upstream_merged satisfies deps, cascade on remove, no parent-patch injection to M12 resolver in v0.6).

**Gated by**: `features.dependencies: true` config flag (default false) until M14.4 lands. Single atomic v0.6.0 flip — no half-shipped intermediate releases.

**Scope (4 sub-milestones, ~1350 LOC total)**:
- **M14.1** — data model + validation (~300 LOC). Dependency struct, cycle DFS, 5 validation rules. ✅ APPROVED (commits `02f1ba9`, `d166281`, `7dd5941`).
- **M14.2** — apply gate + `created_by` recipe op + 6-skill parity-guard rollout (~250 LOC). Coordinated atomic change to recipe schema + all 6 skill formats + `docs/agent-as-provider.md`. ✅ APPROVED (commits `24baf92`, `9a5f2f3`, `4dfe0f1`, `cdd5484`). **Note**: the apply-time `created_by` integrity gate was not wired in M14.2 — closed in the M14 correctness pass below.
- **M14.3** — reconcile topological traversal + composable labels + compound verdict (~500 LOC). Kahn planner, label composition matrix, `blocked-by-parent-and-needs-resolution` compound verdict, M12 interaction. ✅ APPROVED (commits `7c9aee4`, `bccf5e2`, `b9efd07`, `a232a7b`, `4e39384`).
- **M14 correctness pass** — three external-reviewer findings before the M14.4 cutover. F1 (HIGH, was cutover-blocking): wire `created_by` apply-time gate via new `ErrPathCreatedByParent` sentinel, closing the M14.2 gap. F2: clear stale-parent-applied label after a clean reconcile (label/AttemptedAt consistency). F3: suppress parent-derived labels when child outcome is `ReconcileUpstreamed`. ✅ APPROVED (commits `cbe2873`, `071c5ed`, `cc95cbb`, `1e0d064`).
- **C5 fix-pass** — re-review caught two real gaps in the correctness pass. F1 (HIGH): F3 only fired on already-persisted upstreamed status, not the in-flight reconcile-time persistence path; fixed by short-circuiting label composition in `saveReconcileArtifacts` on `result.Outcome ∈ childRetiredOutcomes`. F2 (MEDIUM): PRD §4.3 contract drift — dry-run was erroring on hard-parent `created_by` misses; now downgrades to a warning while apply still errors. ✅ APPROVED (commits `c84c7a6`, `dd72c2c`, `ea94fb7`).
- **M14.4** — user-facing cutover (~1100 LOC across 7 chunks A–G). Chunk A: `tpatch status --dag` (ASCII + `--json`, scoped + full, cycle-safe). Chunk B: `features_dependencies` default flipped to true. Chunk C: `tpatch feature deps` verb tree + `amend --depends-on/--remove-depends-on` + `remove --cascade` (with the `--force ≠ bypass` rule per PRD §3.7 / ADR-011 D7). Chunk D: status-time `ValidateAllFeatures` warnings inline. Chunk E: 6-skill rollout with `created_by` reframed as live apply-time gate. Chunk F: `docs/dependencies.md` user reference. Chunk G: v0.6.0 release (version bump, CHANGELOG, ROADMAP). Tag is supervisor's closeout action. ✅ implementation complete (commits `d1aca5f`, `ca23b35`, `5d5f594`, `97a994f`, `e0a7d47`, plus this release commit).

**Out of scope** (v0.6.x follow-ups): auto-rebase on parent drift (`feat-feature-autorebase`), parent-patch context for resolver (`feat-resolver-dag-context`), per-dep version ranges (`feat-patch-compatibility`), stacked-PR delivery (`feat-delivery-modes`).

## M15 Wave 3 — Verify freshness overlay (v0.6.2) ✅

Successor to the superseded `feat-feature-tested-state` design (ADR-012).
Replaced the tested-as-state model with a Git-like freshness overlay per
ADR-013 / PRD-verify-freshness.md after external review surfaced
lifecycle/freshness conflation. Lifecycle and verification stay separate.

- **Slice A** — `tpatch verify <slug>` cobra shell + V0-V2 real + V3-V9
  stubs + minimal `Verify` sub-record + minimal EXPERIMENTAL skill
  stubs. ✅ APPROVED WITH NOTES (commits `8e2aabe`-`bce2252`,
  ~2026-04-27).
- **Slice B** — `ReconcileLabel` extension + `composeLabelsFromStatus`
  freshness derivation + `tpatch status` / `--dag` / `--json`
  rendering + `tpatch amend` invalidation + truth-table tests.
  ✅ APPROVED (commits `a07acc7` original + `53a4d9a` revision-1
  fixing amend invalidation dead-branch reproduced live by external
  supervisor, ~2026-04-28).
- **Slice C** — V3-V9 real implementations including hard-parent
  topological closure replay (V7/V8). ✅ APPROVED (commits `32f50c8`
  original + `5892ae0` revision-1 fixing V8-must-run-on-closure-replayed-baseline-when-recipe-absent-but-patch-present
  + `23af23e` revision-2 fixing V8-precondition-is-file-presence-not-non-empty-content,
  ~2026-04-29).
- **Slice D** — `tpatch verify --all` + 6-skill rollout + parity-guard
  anchors + `docs/dependencies.md` cross-link + CHANGELOG v0.6.2.
  ✅ APPROVED (commits `19271f7` original + `67730de` revision-1
  surfacing-malformed-status-as-error-row + `e7f8661` revision-2
  ENOENT-vs-stat-error-split + `d390322` revision-3
  workspace-corruption-on-missing-features-dir + `fa93536` revision-4
  defensive-3-way-branch-on-tpatch-stat, ~2026-05-10).

## M16 — Operator polish bundle (v0.6.3 / v0.6.4) ✅

Three small, user-facing fixes. Originally planned as a single
release; split after Slice 2 landed and the user opted to ship
the data-bug fix immediately rather than wait for Slice 3.

- **Slice 1** — `chore-gitignore-tpatch-binary`: add `/tpatch` to
  `.gitignore` to ignore bare build output at the repo root. ✅
  Already in place from a prior cycle (`.gitignore:34: /tpatch`,
  rooted, anchored, `cmd/tpatch/` shadowing avoided per 2026-04-17
  incident comment). `git check-ignore -v tpatch` confirms ignore.
  No commit needed.
- **Slice 2** — `bug-record-roundtrip-false-positive-markdown`:
  fix the A3 ValidatePatchReverse false-positive. Turned out to be
  a real data bug: `gitutil.CapturePatchScoped` /
  `CapturePatchFromCommitsScoped` used `strings.TrimSpace(patch) +
  "\n"` to normalize the tail, eating semantically-significant
  trailing whitespace on the final hunk line (e.g. `+> ` markdown
  blockquote continuations). Replaced with `normalizePatchTail`
  helper that preserves content bytes. Shipped as v0.6.3. ✅
  APPROVED (commit `eba35bf` + sub-agent verdict `84cdac1`,
  external supervisor pass 2026-05-10).
- **Slice 3** — `feat-apply-default-execute` +
  `feat-skills-apply-auto-default` (unified): on inspection the
  CLI default at `internal/cli/cobra.go:586` is already `auto`
  (runs prepare→execute→done), so the simple invocation
  `tpatch apply <slug>` already does the right thing. Real work
  was doc/skill alignment: 6 skill surfaces updated so the
  recommended user-facing invocation is `tpatch apply <slug>`,
  with the four-mode ladder kept as advanced/state-machine
  fallback. New parity-guard regex anchor
  `apply-default-auto/simple-invocation` locks the contract.
  Shipped as v0.6.4. ✅ APPROVED (commit `eab2c3c` + sub-agent
  verdict `4556387`; external NEEDS REVISION on parity-anchor
  false-pass risk → revision `38d13fc` strengthened both weak
  surfaces and tightened anchor to a regex; external pass
  2026-05-10).

## M17 — boundary-capture cluster (v0.8.0) ✅ (shipped 2026-05-12 as v0.8.0; tag at `29a6732`, M17 cluster ship-stack tip at `34815e8`)

Multi-agent paper-design cluster accepted in `docs/supervisor/LOG.md` →
"Review — v0.7 Cluster PRDs (land + auto-base + collision + lock-guard) —
**2026-05-10**". Sliced into Wave A / Wave B / Wave C / Wave D mirroring
the sequencing recorded in that entry. All four waves shipped as v0.8.0
(see per-Wave ship commits below); the cluster archive lives in
`docs/handoff/HISTORY.md`.

**Shipped as v0.8.0** (supervisor decision 2026-05-10; tagged 2026-05-12).
v0.7.0 was reserved for `feat-amend-dependent-warning` — the M15 W3
freshness continuation — which landed first to keep the freshness work
contiguous. The cluster name "v0.7 cluster" is preserved in the LOG
entry's title for historical fidelity, but the implementation milestone
is v0.8.0.

- **Wave A — independent, parallel** ✅ (shipped 2026-05-11, released as part of v0.8.0)
  - **Slice A1 — `impl-record-auto-base`** ✅
    - PRD: [`docs/prds/PRD-record-auto-base.md`](prds/PRD-record-auto-base.md)
    - ADR placeholder: [ADR-016](adrs/ADR-016-record-auto-base-resolution.md)
    - Ship commits: `1d6179c` (v0) + `4484e04` (rev-1: zero-diff refusal + lock-fallback discovery)
    - Wrote shared `internal/store/upstream_lock.go` parser.
    - Follow-up captured: `m17-wave-a1-followup-ambig-discovery-diag` (Low — ambiguous discovery candidate list not surfaced when post-unusable-lock discovery fails; PRD §3.4/§3.5).
  - **Slice A2 — `impl-reconcile-lock-guard` + writer-normalization fix** ✅
    - PRD: [`docs/prds/PRD-reconcile-lock-guard.md`](prds/PRD-reconcile-lock-guard.md)
    - ADR placeholder: [ADR-017](adrs/ADR-017-reconcile-lock-guard-and-writer-normalization.md)
    - Ship commit: `8fc2e4e`
    - Bundled the HIGH-severity writer-normalization fix at `internal/workflow/reconcile.go:596-613` (`updateUpstreamLock()`) per `PRD-reconcile-lock-guard §5.3`.
    - Second parser at `internal/gitutil/lock_guard.go` due to verified `store → gitutil` import cycle (parsers line-for-line equivalent on shared keys; no drift risk). Follow-up cleanup PRD captured in CURRENT.md.
- **Wave B — depends on Wave A (auto-base)** ✅ (shipped 2026-05-11, externally approved 2026-05-12)
  - **Slice B — `impl-record-collision-detection`** ✅
    - PRD: [`docs/prds/PRD-record-collision-detection.md`](prds/PRD-record-collision-detection.md)
    - ADR: [ADR-018](adrs/ADR-018-record-collision-detection-signature.md)
    - Ship commit: `b0a434a`
    - Cross-feature canonical-patch collision detection in `tpatch
      record`; refusal exit 1 with `--allow-collision "<reason>"`
      escape hatch persisted into `record.md`. PRD §8 acceptance map:
      11/11 tests in `internal/cli/record_collision_test.go`.
- **Wave C — depends on Wave A + Wave B** ✅ (shipped 2026-05-11..14, externally approved 2026-05-12)
  - **Slice C — `impl-tpatch-land`** ✅
    - PRD: [`docs/prds/PRD-tpatch-land.md`](prds/PRD-tpatch-land.md)
    - ADRs: [ADR-019](adrs/ADR-019-tpatch-land-trailer-block-schema.md) (Accepted) + [ADR-021](adrs/ADR-021-tpatch-land-global-metadata-carve-out.md) (Accepted, rev-3)
    - Ship stack: `fb5e6ff` (core) + `73a81ed` (skill assets + parity
      guard) + `266dfb4` (ADR + CHANGELOG + handoff) + `32ad3a5`
      (rev-1: ADR ref typo + hard-parent test + `docs/land.md`) +
      `c6f4402` (rev-2: scope global metadata staging + clean tree
      on `--no-record`) + `876c584` (rev-3: PRD carve-out + ADR-021)
      + `19a335e` (rev-4: dry-run carve-out alignment + stale
      wording cleanup).
    - 5-revision history: contract sharpened from rev-0 through
      rev-4; final external supervisor verdict APPROVED end-to-end
      on rev-4.
    - New `tpatch land <slug>` flagship verb composing record →
      safe path-set staging → one Git commit, with the locked
      four-trailer block (`Tpatch-Feature`, `Tpatch-Patch-SHA`,
      `Tpatch-Recipe-SHA`, `Tpatch-Base-Commit`) + repo
      `Co-authored-by:` trailer. Documented in `docs/land.md`.
- **Wave D — independent reconcile fast-path (default-OFF)** ✅ (shipped 2026-05-11, externally approved 2026-05-12)
  - **Slice D — `impl-patch-already-upstream-detector`** ✅
    - PRD: [`docs/prds/PRD-patch-already-upstream-detector.md`](prds/PRD-patch-already-upstream-detector.md)
    - ADR: still not opened (PRD §6 keeps the feature behind
      `Config.PatchIDDetectorEnabled` default-`false` until the
      v0.8.x line decides to flip it on; ADR can be authored when
      the flag flips).
    - Ship stack: `c07e4e2` (v0) + `1d4a89f` (rev-1: phase-1.5
      reads canonical `post-apply.patch` per PRD §5.1).
    - Phase-1.5 deterministic patch-already-upstream detector
      slotted between phase 1 (reverse-apply) and phase 2
      (operation-level) in `internal/workflow/reconcile.go`,
      gated by `Config.PatchIDDetectorEnabled` (default `false`).
    - **Deferred to v0.8.1+** (called out in CHANGELOG):
      PRD §3.2 `--check-applied-only` CLI verb/flag, PRD §3.3
      `--auto-drop-merged` CLI flag, PRD §3.3 hotfix-kind
      auto-drop default gating.

## v0.7.0 — `feat-amend-dependent-warning` ✅

Continuation of the M15 W3 freshness overlay work. Shipped before M17 to
keep the freshness UX contiguous. Adds an amend-detection guard to
`record` that refuses (exit 1) when capturing a feature would orphan a
dependent's `base_commit` or `satisfied_by` SHA via a force-pushed amend,
plus a `--force-amend` escape hatch. Surfaces a `dependent-broken` label
on the affected features in `status`, `status --json`, `status --dag`,
and `status --dag --json`, with a single coalesced diagnostic line per
affected feature listing deduped abbrev SHAs and a recovery hint. New
`internal/store/dependents.go` exports `CollectDependentSHAs`,
`IsAmendBreaking`, `CollectBrokenRefs`. Reachability uses
`gitutil.IsAncestor`; amend signal derived from `HEAD@{1}^ == HEAD^`
when reflog available. Six skill surfaces updated by parity guard.

Ship commits: `8306367` (impl), `6e78eac` (rev-1), `a5e7de0` (sub-agent
verdict), tracking commit + tag `v0.7.0`. External supervisor required
one revision (DAG renderers were missing the overlay; plain-text emitted
one line per ref instead of per feature) — both addressed in `6e78eac`.

## WP-003 — Reconcile Safety and Middle-Pass Foundation ✅

Nine-PRD cluster shipping the reconcile evidence/revision schema (ADR-025)
plus middle-pass detectors, classifiers, audits, and dev-only study
validation. Governed end-to-end by ADR-025. Zero new lifecycle states.
Zero schema drift across four waves. All approved via three-way review
(internal + supervisor-external + user-external).

- **Wave α — reconcile-verdict-evidence + file-novelty** ✅ (approved 2026-05-26)
  - PRDs: [PRD-reconcile-verdict-evidence](prds/PRD-reconcile-verdict-evidence.md), [PRD-reconcile-file-novelty-classifier](prds/PRD-reconcile-file-novelty-classifier.md)
  - ADR: [ADR-025](adrs/ADR-025-reconcile-evidence-and-revision-schema.md)
  - Adds append-only `reconcile-evidence.jsonl`, `file_novelty` classifier
    (`clean-additive` / `overlap-suspect` / `unknown-novelty`), evidence
    artifact reference in status JSON + human evidence hints.

- **Wave β — confirmation-gate + revision-pass-log + hunk-overlap** ✅ (approved 2026-06-28)
  - PRDs: [PRD-upstreamed-confirmation-gate](prds/PRD-upstreamed-confirmation-gate.md), [PRD-reconcile-revision-pass-log](prds/PRD-reconcile-revision-pass-log.md), [PRD-reconcile-hunk-overlap-detector](prds/PRD-reconcile-hunk-overlap-detector.md)
  - Adds confirmation gate before `upstreamed` verdict (evidence-derived
    downgrade to `blocked` with `review_verdict=rejected-upstreamed` and
    human display `[upstreamed-candidate]`); append-only
    `reconcile-revisions.jsonl` with lenient loader + `corrupt_entries`
    JSON envelope; deterministic hunk-overlap pass after file-novelty
    with default `nearby-window=3`.

- **Wave γ-1 — retirement-audit + study-validation + blocked-taxonomy** ✅ (approved 2026-07-10)
  - PRDs: [PRD-reconcile-retirement-state-audit](prds/PRD-reconcile-retirement-state-audit.md), [PRD-reconcile-study-validation](prds/PRD-reconcile-study-validation.md), [PRD-reconcile-blocked-verdict-taxonomy](prds/PRD-reconcile-blocked-verdict-taxonomy.md)
  - Read-only `tpatch reconcile audit-retirement <slug>` + new PRD-named
    `tpatch reconcile confirm-upstreamed <slug>` trigger for auto-audit
    (Path A per γ-1 rev-1 F1). Dev-only case-study validator at
    `internal/tools/studyvalidator/` (not in public CLI, stdlib-only,
    per-corrected-verdict linkage enforcement). 8-category blocked
    taxonomy with deterministic precedence (`dependency-blocked >
    validation-blocked > target-deleted > structural-conflict >
    edit-overlap > shifted-context > clean-additive > unknown-blocked`).

- **Wave γ-2 — path-restructure-detector** ✅ (approved 2026-07-16)
  - PRD: [PRD-reconcile-path-restructure-detector](prds/PRD-reconcile-path-restructure-detector.md)
  - Detector emits `path-restructure` evidence
    (`prefix-move`/`prefix-split`/`target-deleted`/`mixed`/`none`/`unknown`)
    consumed by PRD 8 blocked-taxonomy to upgrade generic `blocked` to
    `structural-conflict` or `target-deleted`. Thresholds config-driven
    (prefix-split ≥3 files ≥2 prefixes; prefix-move ≥5 files).
    Candidate prefixes capped at 5, sorted support-desc + path-asc.
    No provider integration.

**Process artifacts**: 15 carry-forward dispatch rules codified.
Two-opinion external review protocol (supervisor + user-parallel)
caught HIGH BLOCKERs in α rev-0, β rev-0, γ-1 rev-0; confirmed fixes
in β rev-1, γ-1 rev-1, γ-2 rev-0. Full per-wave snapshots archived
to [`docs/handoff/HISTORY.md`](handoff/HISTORY.md).

## v0.11.1 — Stabilization cluster ✅

Post-v0.11.0 stabilization slice addressing release-quality
inconsistencies flagged by external teams + reviewer agents. Four
slices shipped 2026-07-19..2026-07-23. Two-opinion review protocol
continued: 11 consecutive rev cycles with three-way concurrence at
final acceptance; user-external uniquely blocked in 5 of 11.

- **Slice 1 — Asset/CLI parity fixes** ✅ (three-way APPROVED 2026-07-19)
  - Ship stack: `359cd6a`, `fbd8244`, `67ee41a`, `dd2d12b`.
  - Fixed skills recipe schema drift (missing `feature` field / phantom
    `version: 1`), removed nonexistent `feature patch fixup --target`
    flag from all 6 skill formats, and updated `verify --help` text
    for post-Slice-C reality.
  - Anti-drift bonus: `TestSkillRecipeSchemaMatchesCLI` extended to
    decode skill recipe examples into `workflow.ApplyRecipe` directly
    with `DisallowUnknownFields`.

- **Slice 2 — Reconcile docs refresh** ✅ (three-way APPROVED 2026-07-23
  after rev-1 fix of user-external F1 blocker)
  - Ship stack: rev-0 `8a2c632`, `ac00905`; rev-1 `3c8fec5`.
  - Rewrote `docs/reconcile.md` for the v0.11 evidence system covering
    ADR-025 D1-D13 and all 9 WP-003 PRDs. User-external caught F1
    (flag-surface overclaim contradicting cobra persistent-flag
    inheritance); rev-1 added an explicit inheritance note plus the
    human `evidence:` hint description and a CHANGELOG prefix fix.
  - New carry-forward rule 11 (flag-surface accuracy) binding.

- **Slice 3 — Release ops cleanup** ✅ (supervisor-direct 2026-07-23)
  - Ship commit: `19b9969`.
  - Published GH Releases for the 5 missing tags: v0.8.0, v0.8.1,
    v0.9.0, v0.10.0, v0.11.0 (marked `Latest`). Notes extracted from
    CHANGELOG.md via `awk … | sed '$d'`.
  - Added [`RELEASING.md`](../RELEASING.md) documenting the 3-artifact
    release lock-step (CHANGELOG → tag → `gh release create --verify-tag
    --notes-file --latest`) with anti-drift guardrails and a
    doctor-command candidate for pre-tag CI verification.

- **Slice 4 — `PRD-tpatch-doctor` paper-only draft** ✅ (three-way APPROVED
  2026-07-23 post-amend)
  - Ship stack: `e1ed73e` + `4523cb8` (F1/F2 amend).
  - Drafted [`docs/prds/PRD-tpatch-doctor.md`](prds/PRD-tpatch-doctor.md)
    with D1-D8 detection clauses (metadata drift, `patch-generations.json`
    presence, in-tree skill assets, lock formats, evidence artifacts,
    release drift, recipe schema, and hard invariants) and 29 acceptance
    criteria. Status: `Proposed`. Future implementation slice will ship
    the actual `tpatch doctor` command.
  - New carry-forward rule 17 (totality-claim verification) binding.

**Cluster process artifacts** (non-shipping):
- 17 dispatch-brief carry-forward rules codified (up from 15+1 at
  cluster start; rules 11 and 17 added).
- Full per-slice snapshots archived to
  [`docs/handoff/HISTORY.md`](handoff/HISTORY.md).

## v0.11.2 — `tpatch doctor` implementation cluster ✅

Ships the `tpatch doctor` command implementing PRD-tpatch-doctor D1-D8
in a 4-wave cluster (α/β/γ/δ). Read-only detection by default; opt-in
`--fix` with mandatory backups + idempotence + refuse-on-collision;
deterministic `--json` output; exit codes 0/1/2 per PRD §6.24.
Full-cluster acceptance sweep 29/29 §6 MET at cluster close 2026-07-29.

- **Wave α — Scaffold + D1 + D2 + D8** ✅ (three-way APPROVED WITH NOTES
  2026-07-27, F-EXT-1 malformed-trailer caught by supervisor-external)
  - Ships: doctor CLI shell (`--dry-run` default, `--fix` opt-in,
    `--json`, `--check <id>`); D1 feature metadata drift; D2
    `patch-generations.json` presence/schema; D8 hard-invariant +
    malformed-artifact handling. §6.1-§6.7 + §6.20-§6.29.

- **Wave β — D3 + D7** ✅ (three-way APPROVED zero findings 2026-07-28)
  - Ships: D3 stale in-tree skill assets via byte comparison across
    the six `installSkills` paths, marker-check + refuse-on-
    unrecognized-user-content + refuse-on-backup-collision; D7 recipe
    schema drift via shared `DecodeApplyRecipeStrict` decoder helper
    (rule 16 anti-drift consolidation with `TestSkillRecipeSchemaMatchesCLI`).
    §6.8, §6.9, §6.18, §6.19. First wave with mutating fixers.

- **Wave γ — D4 + D5** ✅ (three-way APPROVED WITH NOTES 2026-07-28;
  F1 folded to Wave δ)
  - Ships: D4 lock format detection + safe format-only normalization
    (refuses commit-advance + branch-guess; no remote fetches); D5
    missing `reconcile-evidence.jsonl` detection + malformed JSONL
    reporting on evidence + revisions. §6.10-§6.13.

- **Wave δ — D6 + F1 fold-in + F2 close + F3 pre-ship** ✅
  (three-way APPROVED 2026-07-29)
  - Ships: D6 CHANGELOG/tag/GH-Release drift detection with local
    `--release-metadata <file>` input (no GH API calls, no auth
    prompts) — auto-gated to tpatch-authored release context via
    `isTpatchStyleReleaseContext` + semver tag filter, remediations
    self-contained per ADR-020 inline-minimal principle. §6.14-§6.17.
  - Also: F1 fold-in from Wave γ (documented behavior change to
    shipped `tpatch reconcile review list` per ADR-025 D11); F2
    close (upstream-workspace false-positive drift + ADR-020-class
    docs-reference defect); F3 pre-ship (semver guard on
    `release-gh-release-unknown` warning loop).

**Cluster process artifacts** (non-shipping):
- 20 dispatch-brief carry-forward rules codified (up from 17 at
  cluster start; rules 18 structural trailer verification, 19
  loader-caller-tracing, and 20 empirical user-workspace
  reproduction added).
- Two-opinion protocol scoreboard: 15 consecutive rev cycles at
  three-way concurrence at final acceptance; user-external uniquely
  blocked or caught real production-behavior findings in 7 of 15
  rev cycles at rev-0; supervisor-external uniquely caught F-EXT-1
  in Wave α.
- Full per-wave snapshots archived to
  [`docs/handoff/HISTORY.md`](handoff/HISTORY.md).

## v0.11.3 — verify V8 double-apply fix ✅

Stabilization slot fixing [GH #2](https://github.com/tesseracode/tesserapatch/issues/2):
`tpatch verify` V7 (`recipe_replay_clean`) applied the target feature's
`apply-recipe.json` into the shadow tree, then V8
(`post_apply_patch_replay_clean`) checked the equivalent canonical
`post-apply.patch` against that already-modified tree. For correct
recipe/patch pairs whose two artifacts encoded the same change, V8
was double-applying and failing.

- Ship stack: `801db13` (fix) → `0a42641` (regression test) → `be374a1`
  (CHANGELOG + handoff) → `311e25e` (internal review) → `b1b197b`
  (supervisor-external) → `84a2f88` (release commit).
- Tag: `v0.11.3` on `origin/v0.11.3`. GH Release marked `Latest` at
  https://github.com/tesseracode/tesserapatch/releases/tag/v0.11.3.
- Fix (Option A): snapshot the closure-replayed baseline after parent
  replay via `git add -A -f` + `git write-tree`, run V7, then — only
  when a recipe was applied — reset the shadow back to that tree with
  `git read-tree --reset -u` + `git clean -fdx` before V8. V7 and V8
  now validate independently against the same baseline.
- Three-way review APPROVED with zero adversarial findings across all
  three passes (16 consecutive rev cycles at three-way concurrence).
  User-external demonstrated a stronger Rule 20 application: detached
  worktree at pre-fix commit + test-copy + FAIL verification — pattern
  documented as an optional rigor extension.
- Reporter: t3code `session-search` migration on v0.11.1. GH Issue #2
  closed with fix reference.
- No ADR-013 amendment needed. Three new unexported helpers
  (`snapshotShadowTree`, `resetShadowToTree`, `runShadowGit`) added
  in `internal/workflow/verify.go`. Rule 19 trace clean — no exported
  API surface change.

## Cluster G planning — 2026-08-05 — v0.14.0 candidate: `tpatch feature unapply` (PRD + ADR pair) ✅ SHIPPED

Planning-phase cluster for v0.14.0 `tpatch feature unapply` (PRD-feature-unapply target). Data-model extension (new `StateUnapplied` state) with lifecycle-command scope; planning phase separated from implementation phase mirroring Cluster F. Docs-only. Dual review at rev-0/1/2/3. **4 review revs, 8 review turns (4 int + 4 ext), 5 implementer commits + 4 supervisor tracking commits**.

**Deliverables** (both flipped Proposed → Accepted at consolidation `e1a5898`):
- `docs/prds/PRD-feature-unapply.md` — refreshed 587 → ~950 lines; moved from `.wave-close-allowlist` untracked to tracked.
- `docs/adrs/ADR-032-feature-unapply-state-boundary.md` — new ~1100 lines. D1-D8 with 61-row test matrix.

**Key locked decisions**:
- **D7 composition (Alt A)**: `unapplied` and `rejected` are parallel independent states, mutually exclusive. Resolves ADR-031 D6's **data-model composition sub-question**; retirement-command sub-question remains explicitly deferred to future `tpatch retire` (`tpatch remove` is the destructive current workaround).
- **D6 atomicity**: 8-step transactional protocol. status.json write via `os.CreateTemp` + `os.Rename` (POSIX-atomic). **Cluster G' pre-req: upgrade `SaveFeatureStatus` (`store.go:368`) to atomic-rename before v1 unapply lands.**
- **Impl Note 4 guard placement**: first statement of `applyConfirmUpstreamedTransition` (caller, `cobra.go:2626`). NOT `saveConfirmUpstreamedStatus` (callee, `cobra.go:2699`). Verbatim byte-match to `cobra.go:2627-2634` source comment.
- **D3 wire schema**: `unapply-session.json` byte-identical PRD §7.1 vs ADR D3.
- **D8 command shape**: noun-scoped `tpatch feature unapply`, parallels ADR-031 D10 with inverse decision (Cluster F' shipped bare verbs `reject`/`reopen`).
- **§5.1 dependency invariant**: best-effort gate + DAG warning (matches D2), NOT absolute closure.
- **§3.5 exit envelope**: full 0/1/2/3 coverage per case class.
- **§15 acceptance**: 39 items, 1:1 mirror in matrix.

**Rev arc scoreboard**:
| Rev | Verdicts (int / ext) | Key finding class |
|-----|----------------------|-------------------|
| rev-0 (`ea1d01a`) | BLOCKED 8H+2M / NEEDS REVISION 10 | Composition oversell, wire-schema divergence, 7/13 fabricated citations, exit envelope missing, matrix count mismatch, symmetric-invariant contradiction |
| rev-1 (`7ff55ee`) | BLOCKED 3H+1L / NEEDS REVISION 2M | **9/10 rev-0 external findings closed byte-for-byte, 16/16 anchors verified — citation-fabrication vector fully neutralized.** Impl Note 4 caller/callee inverted; matrix false completeness; status.json atomicity gap |
| rev-2 (`6771544`) | BLOCKED 1H+1M / APPROVED WITH NOTES 1L+1I | AC-35 row 43 semantic contradiction with PRD §3.5:271; AC-10c missing |
| rev-3 (`e1a5898`) | **APPROVED clean / APPROVED clean** | Convergent-close arc terminates. Zero residuals. State partition exhaustive (12 states × once each). |

**Range**: `99a1e06..e1a5898`. WAVE_BASE: `2c8a207`. Side Research md5 preserved: `b385fe622db9926f48861105239f113e`.

**Implementation**: shipped in Cluster G' below. The final implementation
follows this corrected scope exactly and is tagged v0.14.0.

> Where this summary and the accepted papers disagree, `ADR-032` + `PRD-feature-unapply` govern. This line previously named `UnappliedStatus` and a Rule-7-parallel `ErrUnappliedParent` — neither exists in either paper; corrected 2026-08-10.

## Cluster G' implementation — 2026-08-10 — v0.14.0 `tpatch feature unapply` ✅ SHIPPED

Implementation phase for the Accepted Cluster G paper package. **Six review
revisions, 21 pre-consolidation wave commits, three-way APPROVED at rev-5.**
WAVE_BASE `9e77617`; implementation tip `6941d41`; release tag `v0.14.0`
points at the consolidation commit.

**Delivered**:
- `StateUnapplied` as the twelfth real lifecycle state.
- Atomic `SaveFeatureStatus` (`CreateTemp` + fsync + same-directory rename).
- `tpatch feature unapply <slug>` with dry-run, dependency/worktree
  preflight, strict reverse check, detached preview, path snapshot/restore,
  D3 fixed audit envelope and D6 rollback.
- Direct canonical-patch reapply via `tpatch apply`, preserving patch,
  generation and base metadata.
- Full status/JSON/FEATURES/next/apply/reconcile/land/record/amend/reject/
  reopen/confirm-upstreamed/dependency integration.
- Corrected D2 split: dependency edge creation onto unapplied parents remains
  allowed; unapplied hard parents do not satisfy apply.
- SPEC + dependency docs + six shipped skill surfaces + parity anchors.
- All 61 ADR matrix rows; 1022 top-level tests PASS / 0 FAIL.

**Review arc**:

| Rev | Verdict | Fold |
|-----|---------|------|
| rev-0 | internal NEEDS REVISION; external no usable verdict | literal pathspecs + complete asset source set |
| rev-1 | internal NEEDS REVISION | canonical direct reapply, gate ordering, file↔directory rollback, amend preflight |
| rev-2 | internal APPROVED; external NEEDS REVISION | mode-only warning strictness + canonical-path-scoped dirty comparison |
| rev-3 | internal NEEDS REVISION | complete staged/unstaged/untracked HEAD projection |
| rev-4 | internal NEEDS REVISION | linked-worktree effective-index resolution |
| rev-5 | **internal APPROVED / external APPROVED** | terminal clean close |

**Safety patterns closed before ship**: inverse canonical capture through
record/cycle/feature-patch/apply; partial reapply residue; rename/copy side
omission; spaces/Unicode/pathspec magic; symlink and traversal; file↔directory
transitions; mode-only false success; unrelated and staged owned-path dirt;
linked-worktree index layouts.

**Post-release close-claim review**: APPROVED WITH NOTES. Headline claims and
release invariants confirmed. Disclosure/test-name/SPEC prose notes folded on
`main` without moving the v0.14.0 tag.

## v0.15.1 correctness batch — GH #7 + GH #8 ✅ SHIPPED

**Dispatch**: 2026-08-12.
**WAVE_BASE**: `5d15fcf`.
**Mode**: sequential; one implementer per wave.
**Release**: v0.15.1.
**Pre-consolidation range**: `5d15fcf..99adbc9` (73 commits across three
independently gated waves).

Validated against current `main`:

- **GH #7**: nested registered linked worktrees are captured as mode-160000
  gitlinks by manual apply/default record, and remain in scoped land's
  outside-path plan.
- **GH #8**: after land, verify's V7/V8 shadow starts at HEAD where the
  feature is already materialized; V8 forward-check therefore fails even
  after a correct committed-range re-record. This is distinct from GH #2's
  V7→V8 same-shadow double-apply defect.

Sequential plan:

1. **Wave A — GH #7**: shared nested-worktree discovery/exclusion for
   apply/record capture and land dirty-path planning.
2. **Wave B — GH #8 contract**: amend verify/land semantics for landed
   already-materialized overlays; record the architecture decision.
3. **Wave C — GH #8 implementation**: implement the accepted contract while
   preserving GH #2's regression.

Released as annotated tag v0.15.1 after all three waves passed dual review.

**Wave A rev-0** (`469e9dd`): original reproducer APPROVED; internal NEEDS
REVISION. Rev-1 covers exact trailing-space/tab path bytes, strict legacy
porcelain dequoting/fail-closed behavior, diffstat pathspec exclusion and
CLI-level discovery-failure regression.

**Wave A rev-1** (`3c583e6`, diagnostic fold `04ac7f2`): original reproducer
APPROVED; internal NEEDS REVISION. Rev-2 removes the fundamentally ambiguous
legacy fallback, filters reconcile refresh, and makes apply/record discovery
transactional before the first artifact write.

**Wave A rev-2** (`bc85956`): original reproducer APPROVED; internal NEEDS
REVISION. Rev-3 caches land discovery before embedded record and introduces
strict quoted diff-header parsing so stale newline-worktree patches cannot
broaden refresh to the full tree.

**Wave A rev-3** (`38c237b`): original reproducer APPROVED; internal NEEDS
REVISION. Rev-4 hardens strict parsing against headerless/Go-only/a-side
malformation and revalidates linked worktrees immediately before land staging.

**Wave A rev-4** (`bf58acc`): original reproducer APPROVED; internal NEEDS
REVISION. Rev-5 adds an exact index snapshot/stage/audit/rollback transaction
so a worktree registered after planning cannot enter the commit.

**Wave A rev-5** (`972c859`): original reproducer APPROVED; internal NEEDS
REVISION. Rev-6 replaces live-index rollback with isolated temporary-index
staging and guarded publication, preserving concurrent operator state.

**Wave A rev-6** (`0b557ef`): original reproducer APPROVED; internal NEEDS
REVISION. Rev-7 adds durable index publication and crash recovery while
retaining owned-lock cleanup across every failure.

**Wave A rev-7** (`32602d5`): original reproducer APPROVED; internal NEEDS
REVISION. Rev-8 locks and compares recovery state, retains evidence on failed
publish, and commits directly from the durable retained index.

**Wave A rev-8** (`9314bbc`): external APPROVED WITH NOTES; internal NEEDS
REVISION. Rev-9 rolls back successful hook-contaminated commits, derives lock
paths solely from the effective index, and restores Windows test portability.

**Wave A rev-9** (`24e92e0`): internal APPROVED WITH NOTES, external
APPROVED. GH #7 accepted; original reproduction and all adversarial path,
capture, land, index-transaction and crash-recovery scenarios closed. Wave A
terminal range: `5d15fcf..54580d5`.

**Wave A close**: ACCEPTED at `ad39e4a`; GH #7 closed; 8/8 gate PASS.

**Wave B — GH #8 contract** ✅ ACCEPTED. Dispatch 2026-08-12,
WAVE_BASE `ad39e4a`. Amend verify/land planning to define how V7/V8 treat a
feature and hard parents whose patches are already materialized in reachable
land commits. Implementation remains Wave C.

**Wave B rev-0** (`d9cc323`): dual NEEDS REVISION. Rev-1 adds landed V10,
strict evidence grammar/cardinality/topology, patch-authoritative
materialization with non-vacuous recipe diagnostics, total parent states,
immutable snapshots and a rebuilt schema/matrix.

**Wave B rev-1** (`f4cabe4`): dual NEEDS REVISION. Rev-2 isolates Anchor C
from worktree dirt, hardens C0, separates landing attestation from replay
anchor selection, makes parent arbitration patch-based, and rebuilds
V10/evidence/schema/matrix parity.

**Wave B rev-2** (`fdc309f`): internal NEEDS REVISION, external APPROVED WITH
NOTES. Rev-3 makes anchor selection exhaustive/forward-applicability-based,
adds per-parent V10 baselines and full metadata snapshots, validates land
Base-Commit, handles shallow history, and normalizes duplicate landings.

**Wave B rev-3** (`f2cd7ae`): internal NEEDS REVISION, external APPROVED WITH
NOTES. Rev-4 fixes parent-tree syntax, uses error-preserving full inventory,
defines producer Base-Commit timing, uses `-C1` anchor qualification,
normalizes hunk positions, and makes partial-clone checks offline.

**Wave B rev-4** (`96cfe2a`): internal NEEDS REVISION, external APPROVED WITH
NOTES. Rev-5 sets the effective Git floor to 2.36, removes unreachable
artifact-state rows, clarifies recovery-before-validation, and completes
11-check cross-document parity.

**Wave B rev-5** (`b6d4f89`): external APPROVED, internal NEEDS REVISION on
stale authoritative prose only. Rev-6 performs the final totality sweep.

**Wave B rev-6** (`c893d66`): substantive contract confirmed; external found
one G5 whitelist self-test defect. Rev-7 is a one-line guard correction.

**Wave B rev-7** (`8412161`): internal APPROVED, external APPROVED. Amendment
1 D8–D19 accepted with 161 executable rows. Terminal planning range:
`ad39e4a..8412161`.

**Wave B close**: ACCEPTED at `b768602`; 8/8 gate PASS.

**Wave C — GH #8 implementation** ✅ ACCEPTED. Dispatch 2026-08-12,
WAVE_BASE `b768602`. Implement ADR-013 Amendment 1 rev-7 and the accepted
161-row verify/land contract. One sequential implementer; no v0.15.1 tag
until dual review and release close.

**Wave C rev-0** (`a4c1f51`..`82f1a0a`): external APPROVED, internal NEEDS
REVISION. Rev-1 closes offline Git bypasses, enforces a single immutable
inventory, propagates history/artifact read errors, emits the reachability
advisory, and rejects whitespace BaseCommit metadata.

**Wave C rev-1** (`24374a9`..`dfeb129`): dual NEEDS REVISION. Rev-2 removes
the remaining recipe live-read, classifies attestation and shadow probe
failures instead of reporting drift/ambiguity, prevents replay after an
unanswerable parent-presence probe, and detects artifact-readability changes.

**Wave C rev-2** (`61ccae1`..`aeef3a4`): external APPROVED WITH NOTES,
internal NEEDS REVISION. Rev-3 replaces the broad locale-dependent apply
diagnostic matcher with an LC_ALL=C, exit-128-only anchored grammar that
cannot convert wrapper, fatal or signalled failures into patch answers.

**Wave C rev-3** (`2348fea`..`8fc7e33`): internal APPROVED, external
APPROVED. The deterministic locale and narrowed apply grammar held under
real-Git and adversarial black-box probes.

**Wave C close**: ACCEPTED at `99adbc9`; 161/161 rows, original GH #8,
real filtered-remote AC-L68/L69, full/race/vet/build and four cross-builds
green. Tagged v0.15.1 at release consolidation; final Wave C gate uses
WAVE_BASE `b768602`.

**Batch close**: GH #7 and GH #8 shipped in v0.15.1. No successor is
dispatched; record a fresh `origin/main` WAVE_BASE before the next wave.

**Post-release review fold** ✅ COMPLETE (2026-08-13; `15560af..64010bf`;
v0.15.1 tag fixed): refreshed the full verify-family contract anchor set,
added a non-vacuous source-bounds guard, and replaced the 161-row acceptance
ledger's raw-text scan with exact Go-package/runnable-test/literal-subtest AST
resolution plus false-positive sensitivity fixtures. Three internal review
passes closed follow-up package/signature/subtest and stale-prose findings.
The nested-repository blind spot in the wave-close source sentinel is
explicitly deferred as [GH #9](https://github.com/tesseracode/tesserapatch/issues/9).

**WP-005 council fold rev-1** ✅ ACCEPTED (2026-08-13; range
`76ed78b..2018fd7`): Turn 3 closed every rev-0 finding; Turn 4 folded LOW
attribution and `--manual` acceptance-boundary notes. Internal APPROVED,
external APPROVED WITH NOTES. Prior turns remain immutable. Next:
artifact-validation/provenance PRD, with prepare-intent-bundle blocked behind
it. No implementation is authorized.

**Artifact-validation/provenance PRD rev-5 + ADR-034 rev-2** ✅ ACCEPTED
(2026-08-13, WAVE_BASE `0aa0d95`, contract tip `cd15165`, close tracking
`cb771ce`,
[GH #10](https://github.com/tesseracode/tesserapatch/issues/10)): dual
APPROVED after five PRD revisions. Accepted contract: 208 AVP rows, 95
repository + 24 stdlib claims, rooted-inspection ADR D1–D18. No implementation
has begun. Gate 8/8 passes; GH #10 is closed. The prepare-intent-bundle PRD is
now unblocked for planning.

**GitHub CI stabilization** ✅ COMPLETE (2026-08-13; `efd96c8`,
`35e8080`): Ubuntu shell shims now emit the unit separator with POSIX octal
`\037`, and test Git subprocesses disable detached auto-maintenance as well as
legacy auto-GC. Actions run
[31733541355](https://github.com/tesseracode/tesserapatch/actions/runs/31733541355)
passes on Ubuntu and macOS. Production code and v0.15.1 tag unchanged.

**Prepare intent-bundle PRD rev-14 + ADR-035 rev-14** ✅ ACCEPTED
(2026-08-14, WAVE_BASE `d060ff4`, writer `409710c`, final writer tip `8f1cc8a`,
errata/close tip `0dd36e6`,
[GH #11](https://github.com/tesseracode/tesserapatch/issues/11)): 234 PIB
rows and 142 claims define Path A missing-only generation, Path B adoption,
archived regeneration, undo recovery and honest T0/T1/T2 publication limits.
Proposed ADR-035 selects the immutable intent archive. Three-way review found
stale-lock ownership, rollback CAS, rooted-write, archive privacy/retention,
provider fallback and compatibility gaps. Rev-1 at `91dea32` adds
`os.Root.Rename`, ADR-027 D3 redaction/removal, 394 PIB rows and ADR D1–D21.
Rev-1 review accepted a bounded follow-up for lock-path unlink safety,
manual-write rooting/CAS, tombstone rehydration, purge index CAS, exact
platform/Git/root guarantees, and doctor residue consistency. Rev-2 landed at
`faf055e` with 409 PIB rows, 165 claims, ADR D1–D21 and CP0–CP13. Rev-2 review
then rejected raw-response retention and the cache-located authority and found
purge/rehydration truth gaps. Rev-3 at `efcddc6` replaces the cache with a
Linux/Darwin workspace-root directory lock, removes raw transcript retention,
and folds the bounded archive/privacy corrections into 432 PIB rows. Rev-3
review retained that architecture but found descriptor-lifetime, purge
recovery, root-rename, dry-run/Git-gate and filesystem-policy contradictions.
Rev-4 landed at `c5f7fd8` with 448 PIB rows. Review retained the architecture
but found unreachable abandon/dangling repair, a path-based journal writer,
dry-run/partial-purge gaps and stale guard/slice wiring. Rev-5 landed at
`eec458c` with 482 PIB rows and 175 claims. Acceptance review found final
recovery/zero-write, pending-journal purge, abandon-gate and flag/retry
ordering contradictions. Rev-6 landed at `7af5092` with 505 PIB rows and 176
claims. Acceptance review found final archive-divergence/abandon-gate and
conditional purge-retry drift. Rev-7 landed at `751d817` with 520 PIB rows.
Acceptance review found a final archive-state classification contradiction
plus preview/ledger drift. Rev-8 landed at `837f28a` with 530 PIB rows.
Acceptance review found a final global-hash residue split plus editorial parity
drift. Rev-9 landed at `ebd1be8` with 536 PIB rows. Acceptance review found a
final global pending-hash invariant and bounded X11 scope/guard drift; rev-10
landed at `a9ad7c0` with 545 PIB rows. Acceptance review found final global
claim/X11 recovery-exception and type-total removal gaps. Rev-11 landed at
`f06c2fd` with 551 PIB rows. Acceptance review found a final inter-class repair
deadlock plus command/state-map parity gaps. Rev-12 landed at `f6bab00` with
560 PIB rows. Acceptance review found a final corrupt-class ordering
contradiction plus stale matrix/broad-route drift. Rev-13 landed at `8f1cc8a`
with 567 PIB rows. Joint acceptance review returned no product finding —
internal **APPROVED WITH ERRATA**, external **NEEDS ERRATA** — against a
record-accuracy set: a rev-13 ledger claim listing `PIB-524` among its amended
matrix rows when the diff touched only that ID's semantic fixture, an
unqualified “corrected throughout” wording claim, two corrupt-object sentences
broad enough to read as classifying **owned** hashes, and a stale “twelfth”
`outcome` ordinal. Rev-14 is the errata-only fold of that set, landed at
`0dd36e6`: still 567 PIB rows, 176 claims and ADR D1–D21, with no product
decision, exit code, state machine or count changed. **Rev-14 joint review
returned dual APPROVED with no findings**, so the PRD and ADR-035 are both
**Accepted 2026-08-14**. Accepted contract: `PIB-001`…`PIB-567`, claims
`C1`…`C176`, ADR decisions D1–D21. Close range `d060ff4..0dd36e6`; no release
tag — this wave shipped documents only. GH #11 is closed. **No implementation
is authorized**: every mutating slice remains blocked on the accepted
`prepare --check` contract being implemented and landed (PRD §17.1/§19(3)),
which is the next dispatch.

**Adjacent-hunk semantic replay + feature absorption/reorder research rev-3** ✅ ACCEPTED
(2026-08-15):
[GH #13](https://github.com/tesseracode/tesserapatch/issues/13) tracks ADR-010
phase-2 fidelity and safe candidate replay before provider resolution;
[GH #15](https://github.com/tesseracode/tesserapatch/issues/15) tracks the
anchored/preimage-complete recipe-generation prerequisite;
[GH #12](https://github.com/tesseracode/tesserapatch/issues/12) tracks
post-upstream/local-baseline retention and compaction tiers; and
[GH #14](https://github.com/tesseracode/tesserapatch/issues/14) tracks
commutation-verified reparent/reorder. The synthetic Go CLI case study
reproduces, under default Git behavior, adjacent additions versus intentional
deletions conflicting under both merge and rebase, while an anchor-based
operation produces a clean candidate. Rev-0 review corrected swapped issue
IDs, unsafe replay assumptions, ADR-010
fidelity, local-versus-upstream absorption, existing unapply/refresh
composition, and load-bearing session-only evidence. Research only; no
command/state/schema implementation authorized. Rev-1 re-review added the
correct delete-first expected tree, SPEC §7 fidelity, all-or-nothing candidate
coverage, GH #15 recipe-generation/preimage prerequisite, tracked applicable-
operation silence, and issue boundary links. `implement-prepare-check` remains
next after this review closes. Rev-2 was approved with notes; rev-3 makes the
Git fixture hermetic and prevents legacy phase-2 conflict short-circuit from
suppressing stronger downstream evidence.
Both rev-3 reviewers approved the research. Issues #12–#15 remain open as
planning backlog; no implementation or architecture decision is authorized.
`implement-prepare-check` is restored as the next task.

**Implement read-only `tpatch prepare --check` rev-4** ✅ ACCEPTED
(2026-08-17; WAVE_BASE `9a8c1d0`;
[GH #16](https://github.com/tesseracode/tesserapatch/issues/16)): implement the
accepted artifact-validation/provenance PRD rev-5 + ADR-034 rev-2, including
the 208-row AVP matrix, rooted bounded reads, nine structural states, full
three-Markdown readiness, constant unknown provenance, exact output/exit
contracts and native Windows coverage. This is the hard prerequisite for every
mutating prepare slice. Rev-0 implementation landed at `0440337`; joint review
returned NEEDS REVISION on status-schema fidelity, the unsupported-platform
open-flags contract, AVP/guard evidence, native Windows tests and pre-change
routing goldens. Rev-1 is dispatched.
Rev-1 implementation landed across `2cbccf6`, `755b31e`, and `b98fac9`.
Internal review approved; external review requires a CI-scoped rev-2: keep
GH #16's native Windows surface blocking, move the unrelated full suite behind
temporary `continue-on-error` owned by
[GH #17](https://github.com/tesseracode/tesserapatch/issues/17), preserve
tagged releases, and tighten narrow guard holes.
Rev-2 landed across `36f23b3`, `69dfe7c`, and `40ae5c2`; CI run
[32093250847](https://github.com/tesseracode/tesserapatch/actions/runs/32093250847)
is green on Ubuntu, macOS and Windows. Joint review is pending.
Rev-2 product behavior is approved; rev-3 closes a nondeterministic pre-existing
land-test failure, job-level/condition/package/release guard vacuity, the last
untracked source scan, and stale Windows inventory wording.
Rev-3 landed at `54ab8b4` with CI result fold `a4748a9`; run
[32097102290](https://github.com/tesseracode/tesserapatch/actions/runs/32097102290)
is green on Ubuntu, macOS and Windows. Final review is pending.
Rev-3 external review approved; internal review found one expression-valued
`continue-on-error` hole. Rev-4 is a CI-guard-only fold.
Rev-4 landed at `9b8efc5` with CI result fold `cacaaf8`; run
[32101270327](https://github.com/tesseracode/tesserapatch/actions/runs/32101270327)
is green on Ubuntu, macOS and Windows.
**Accepted 2026-08-17.** Rev-4 internal review **APPROVED**; rev-4 external
review **APPROVED** with two LOW nonblocking notes on the AVP-175 YAML subset
parser (flow-mapping step form, and the decoy-leaf floor's first-match
selection) — no product finding in either verdict. Implementation range
`9a8c1d0..cacaaf8`: writer `0440337`, coverage/ledger `2cbccf6`, Windows
CI fixes `755b31e`, `36f23b3`, `54ab8b4`, `9b8efc5`, final tip `cacaaf8`.
Evidence: **208** acceptance rows (224 references, zero duplicates), **43**
registered guards each with an executed sensitivity fixture, and **12**
pre-change routing goldens recorded from the `WAVE_BASE` binary. Native
Windows `TestAVPNativeWindows` executes and passes on `windows-latest`. The
unrelated pre-existing full-suite Windows failures remain **visible** behind a
`continue-on-error` step owned by
[GH #17](https://github.com/tesseracode/tesserapatch/issues/17) — a
non-blocking backlog item, not a regression of this wave; AVP-175 fails if that
demotion is ever relocated or made non-literal. **No release tag**: this
prerequisite ships with the later mutating-prepare release. GH #16 is closed.
PRD-artifact-validation-and-provenance rev-6 errata and ADR-034 rev-3 errata
(both Accepted retained) record the three build-tagged `openFlags()` halves.
The §19(3) prerequisite for `PRD-prepare-intent-bundle` rev-14 + ADR-035 rev-14
is now **satisfied**; `implement-prepare-intent-bundle` is the next dispatch.

**copilot-api cumulative verification/migration feedback** ✅ TRIAGED / REVIEWED
(2026-08-18; evidence commit `e6901a2`, range `7206dab..e6901a2`): exact
`tpatch v0.15.1` reproduction at downstream commit `e2d7ce4` confirms 0 pass /
53 fail / 3 skip while typecheck, lint, 352 tests and build pass. A read-only
own-base probe recovers 29 of 38 V8 failures but leaves nine, so isolated
own-base success cannot become a blanket verifier pass. The four recent V10
failures are
`recipe-provenance-unavailable` on Path B recipes, not measured stale hashes;
all 11 non-empty preimages match their recorded bases. [GH #18](https://github.com/tesseracode/tesserapatch/issues/18)
tracks cumulative verify/migration semantics,
[GH #19](https://github.com/tesseracode/tesserapatch/issues/19) manual recipe
provenance,
[GH #20](https://github.com/tesseracode/tesserapatch/issues/20) honest legacy
generation adoption with candidate-base validation,
[GH #21](https://github.com/tesseracode/tesserapatch/issues/21) guarded doctor
schema migrations, and
[GH #22](https://github.com/tesseracode/tesserapatch/issues/22) later-touch
acknowledgement without replay bypass. Research/backlog only; the accepted
`implement-prepare-intent-bundle` queue head is unchanged.

**Mutating prepare intent bundle implementation** ✅ SHIPPED — `v0.16.0`
(released 2026-08-31; [GH #23](https://github.com/tesseracode/tesserapatch/issues/23);
WAVE_BASE `3b579fc`): implement the accepted
`PRD-prepare-intent-bundle` rev-15 + ADR-035 rev-15 contract. Pre-change
goldens land first; strict order is S1b directory authority → S1 transaction
core → S3 archive → S4 CLI → S4b retention, with S2 generator extraction
joined before S4, then S5 doctor, S6 public parity and sequential S7
cross-cutting hardening. The acceptance ledger is 567 contiguous PIB rows
partitioned 15/75/42/24/142/17/48/31/173 across S1b/S1/S3/S2/S4/S4b/S5/S6/S7.
Golden review found one impossible rev-14 premise: GH #16 never committed the
standalone check-output paths PIB-391 required to pre-exist in its closed
range. Rev-15 preserves the anti-no-op guarantee by VCS-binding record mode to
GH #16 frozen implementation content `cacaaf8` (production-identical to formal
acceptance `7206dab`) and committing those fixtures before any
mutating production edit. No behavior, ADR decision, matrix row/count or
public surface changes. Review round 0: internal NEEDS REVISION, external
APPROVED WITH NOTES. Round 1 aligned normative ADR-035 D14, the mandatory
revision ledger, current prerequisite truth, permanent re-audit disclosure and
an ordering sensitivity. Joint re-review returned internal APPROVED and
external APPROVED WITH NOTES; the sole terminology note was folded. Rev-15 is
accepted, with no product/decision/count change. No tag before joint
implementation acceptance.

Pre-change golden phase ✅ COMPLETE at `f9208c7` + maintenance-race pin
`977b9d5`: 51 VCS-bound fixtures cover accepted `prepare --check`, all twelve
`next` states, phase Path A/B, never-prepared lifecycle commands, doctor D1–D8
and feature resources. CI
[32178723042](https://github.com/tesseracode/tesserapatch/actions/runs/32178723042)
is green on all three platforms; GH #23's native Windows resource refusal ran
in its own blocking step. S1b is active.

S1b ✅ COMPLETE at `1f35605` (held-root directory authority, exact filesystem
denial, live-path identity, explicit release; rescap unchanged), CI
[32185709105](https://github.com/tesseracode/tesserapatch/actions/runs/32185709105)
green. S1 ✅ COMPLETE at `f0ae54b` (strict journal, rooted durable transaction,
semantic CAS, rollback and terminal recovery), CI
[32202082897](https://github.com/tesseracode/tesserapatch/actions/runs/32202082897)
green. S3 ✅ COMPLETE at `4c3dbfe` (strict deterministic archive schema,
global hash ownership, append planning, rehydration and purge state machine);
CI run
[32220278819](https://github.com/tesseracode/tesserapatch/actions/runs/32220278819)
passed every platform test job. S2 ✅ COMPLETE at `16d614a` (pure generators,
bounded control metadata and in-memory retry with legacy wrapper parity); CI
run
[32229096085](https://github.com/tesseracode/tesserapatch/actions/runs/32229096085)
is green on Ubuntu, macOS and Windows. S4 mutating CLI is in revised review
after closing its first review's transaction-order, authority-snapshot,
abandon-rollback, deadline-classification and report-shape findings. Focused
re-review caught and closed one exit-6 staging-error demotion, then returned
APPROVED. S4 is pushed at `5853ba7`; blocking CI run 32280073787 failed only
the stale pre-S4 AVP-134/AVP-141 tracked-source allowlists after
`prepare_publish.go` became tracked. Their exact S4 importer/root-open
population correction landed at `49301eb`; product behavior is unchanged.
Follow-up CI
[32281269945](https://github.com/tesseracode/tesserapatch/actions/runs/32281269945)
is green on all three platforms. S4 ✅ COMPLETE; S4b retention commands are
active. S4b rev-0 is implemented but returned NEEDS REVISION on pending-preview
precedence, corrupt-object remediation, terminal recovery error handling,
partial repair-class reporting, index-divergence shape, retry headings and
direct safety spies. Rev-1 closes those seven findings; re-review remains
NEEDS REVISION on selector sanitization before terminal recovery, total
dangling-class retries, unindexed corrupt-object list truth, JSON stage shape,
duplicate divergence retry rendering and disconnected journal spies. Rev-2
closes those six; re-review remains NEEDS REVISION on shell-safe destructive
path rendering and restoring workspace/platform/authority precedence ahead of
selector normalization. Rev-3 closes both; final re-review found one
control-character path injection/line-forgery residual in corrupt-object
reporting. Rev-4 closes that final finding with a bounded managed-path
predicate and real control-filename regressions; focused re-review APPROVED.
Tracked-state full validation then found only AVP-134's stale exact importer
set; its sensitivity-preserving S4b correction now passes the full uncached
and CLI race gates. S4b ✅ COMPLETE at `e3099d5`; CI
[32291924127](https://github.com/tesseracode/tesserapatch/actions/runs/32291924127)
is green on Ubuntu, macOS and Windows. S5 doctor D9 rev-0 is implemented but
returned NEEDS REVISION on no-follow workspace reads, non-destructive read
failure handling, one-class/one-route aggregation and the 48-row ledger's
runnable/semantic resolution. Rev-1 folds all four with confined reads,
exact-D9 loader bypass, aggregate findings and a PRD-bound AST ledger;
re-review remains NEEDS REVISION on pending ownership beside unrelated read
failure, three non-covering ledger mappings, resolver false positives, docs
sensitivity and native Windows PIB-222 execution. Rev-2 closes those five;
production D9 is clean, while re-review remains NEEDS REVISION on
scope-aware AST binding, complete PIB-316…322 runtime observables and exact
PIB-143/145 authoritative-surface guards. Rev-3 folds all three and adds the
AVP PRD rev-7 no-decision-change forbidden-source erratum already mandated by
ADR-035/PIB-143. Re-review remains NEEDS REVISION on table reassignment
handling, normative-section binding for PIB-145 and complete
PIB-316/318/320…322 observables. Rev-4 closes those; re-review remains NEEDS
REVISION on alias/range-body table mutation and copied historical heading
blocks in normative-section resolution. Rev-5 closes those; two parser edges
remain for direct range-variable mutation and CommonMark fence/ATX indentation
strictness. Rev-6 closes both; focused re-review APPROVED. Full validation,
then found only a stale AVP-134 D9 importer set and non-hermetic PIB-146
provider config; both corrections now pass the full uncached and CLI/workflow
race gates. S5 ✅ COMPLETE at `f7ccd61`; CI
[32304087548](https://github.com/tesseracode/tesserapatch/actions/runs/32304087548)
is green on Ubuntu, macOS and Windows. S6 rev-0 public parity is implemented
but returned NEEDS REVISION on systemic acceptance-row misattribution,
non-biting totality/sensitivity guards, three public behavior misstatements
and incomplete Unreleased deltas. Its rebuild is blocked on confirmed
production prerequisites: missing §18.1 named seams, missing rename-time
leaf/directory revalidation for PIB-148…151, and undocumented public
`archive-selector-invalid`. One sequential hardening revision is active before
S6 resumes. Prerequisite rev-0 review remains NEEDS REVISION on FEATURES index
expected identity, exact status/control seam roles, purge failure-seam branch
ownership and committed-error after-index observation. Rev-1 folds all four;
re-review remains NEEDS REVISION on descriptor/name temp cleanup coherence,
fail-closed write roles and between-hashes mutation ownership. Rev-2 closes
those three; re-review remains NEEDS REVISION on post-seam same-inode temp
content verification and descriptor cleanup coverage for every supported Linux
architecture. Rev-3 closes those; re-review remains NEEDS REVISION on
pre/post-read mtime/ctime validation and mips64 kernel-stat layout handling.
The coarse-timestamp finding is withdrawn under accepted T1 verification;
two MEDIUM mappings remain for committed raw-preimage and archive-blob
post-publication divergence currently downgraded to exit 5. Rev-5 preserves
both plus manual-status exit 6; focused review APPROVED. Isolated full
validation passes across full/race/vet and all supported build targets. Commit
`b37ba4c` and blocking CI
[32316113750](https://github.com/tesseracode/tesserapatch/actions/runs/32316113750)
are green on Ubuntu, macOS and Windows. The prerequisite is complete; S6 rev-1
ledger/docs rebuild closes row attribution and prose findings, but re-review
remains NEEDS REVISION on eleven AST/runtime/totality/catalog/sensitivity/
golden guard blind spots. Rev-2 folds those with production-derived catalogs,
exact runtime mappings and complete sensitivity fixtures; re-review remains
NEEDS REVISION on descriptor-relative sink inventory, production vocabulary
order, actual refusal fixture evidence and atomic-visibility negation.
Rev-3 closes the surface cases but remains NEEDS REVISION on type-aware sink
dataflow, clause-level atomic polarity, actual vocabulary ordering/constant
resolution, below-classifier catalog states, human rendering and complete
public-emission propagation. The rebuilt guards now pass for all other
rows/catalog entries; one micro-prerequisite remains for raw denied-filesystem
classifier injection without fabricating the final public error. Its guarded
internal entry point passes isolated full/race/vet and supported/unsupported
cross-build gates; `971da91` and CI
[32328091360](https://github.com/tesseracode/tesserapatch/actions/runs/32328091360)
are green on all three platforms. S6 resumes its final catalog fixture/review.
S6 rev-4 closes runtime catalog reachability but remains NEEDS REVISION on
concessive-clause polarity, complete wire vocabulary fields, interprocedural
public-emission tracing and receiver/flags/syscall-aware sink taint.
Rev-5 closes those but remains NEEDS REVISION on whole-function sink
exemptions, program-point/method-value flow, additional concessive forms,
tuple-result guarded fields and callable emitter aliases.
Rev-6 closes those but remains NEEDS REVISION on reassigned delegate
parameters, function-valued fields/parameters, comma-in-claim polarity,
straight-line flag kills and nested tuple forwarding.
Rev-7 closes those but remains NEEDS REVISION on closure/loop/fallthrough
state, arbitrary helper return/callable/method-expression flow, callable
factories, named bare tuple returns and quoted prohibition context.
Rev-8 closes those but remains NEEDS REVISION on defer/branch semantics,
fail-closed convergence, aliased method receivers, fenced prohibition context
and analyzer runtime caching.
Rev-9 closes those at ~375s but remains NEEDS REVISION on named defers,
goroutine concurrency, range/select bindings and goto label routing.
Rev-10 closes those but remains NEEDS REVISION on compound deferred-argument
freezing, goroutine pointee alias taint and named/pointer range domains.
Rev-11 closes those but remains NEEDS REVISION on left-to-right deferred
argument side effects, interface-converted pointer aliases and precise
free-variable write/escape analysis for goroutines.
Rev-12 closes those but remains NEEDS REVISION on nested goroutine helper
mutation, shared map/slice backing aliases and deferred short-circuit effects.
Rev-13 closes those but remains NEEDS REVISION on reslice/channel backing
identity, guaranteed append reallocation and recursively nested short-circuit
evaluation.
Rev-14 closes those but remains NEEDS REVISION on method/callback effect-cache
purity, append over-allocation capacity and deterministic channel FIFO
consumption.
Rev-15 closes those but remains NEEDS REVISION on ordinary local helper
mutation effects and consumed channel values reappearing after concurrency.
Rev-16 closes those but remains NEEDS REVISION on transitive callback/helper
writes to package globals without guarded arguments.
Rev-17 closes that but remains NEEDS REVISION on global pointer/container
aliases, package-init effects and imported global selectors.
Rev-18 closes those but remains NEEDS REVISION on dependency-ordered frozen
global initializers, synchronous opaque callback effects and real init order.
Rev-19 closes those but remains NEEDS REVISION on write/escape initializer
dependencies and identity-aware `sync.Once` done-state semantics.
Rev-20 closes those but remains NEEDS REVISION on Once receiver evaluation,
pointer aliases, aggregate copies and recovered panic control flow.
Rev-21 closes those but remains NEEDS REVISION on path-sensitive recovery,
Once aggregate channel/defer copies, builtin identity and deferred Once.Do.
Rev-22 closes those but remains NEEDS REVISION on direct-recover privilege
inside Once callbacks, used-Once copy destinations and range/map-key copies.
Rev-23 closes those but remains NEEDS REVISION on append copies, zero/partial
copy intervals, key-only ranges and generic union constraints.
Rev-24 closes those but remains NEEDS REVISION on independent destination
identities for copy, zero/in-place append precision and compatible generic
collection union structure.
Rev-25 closes those but remains NEEDS REVISION on pointer-element backing
copies, retained self-append snapshots, generic type arguments and constraint
intersections.
Rev-26 closes those but remains NEEDS REVISION on large pointer-copy modeling,
selector/index self-append snapshots and inferred generic function results.
Rev-27 closes those but remains NEEDS REVISION on generic receiver
substitution, partial explicit inference, variadic parameters and method-only
constraint intersections.
Rev-28 closes those but remains NEEDS REVISION on untyped inference, dependent
constraints, exact-vs-approximate terms and method signatures; custom generic
inference will be replaced with go/types authority.
Rev-29 replaces it with go/types and leaves one MEDIUM mixed-error allowlist
bug in partial type checking.
Rev-30 closes that and leaves one MEDIUM type-graph cache key omission for the
exact partial-error registry.
Rev-31 closes the final cache finding; focused re-review APPROVED. Full
tracked-state validation, commit and blocking CI remain.
The first tracked-state gate then exposed provider-config leakage, duplicate
catalog runtime exceeding the 10-minute package timeout, and an older S5
resolver nil dereference. Integration is closed: TestS6 ~101s, full CLI ~281s,
provider fixtures hermetic and baseline catalogs cached once. Final gate and
all race/vet/cross-build checks pass. S6 ✅ COMPLETE at `65e876a`; CI
[32447914694](https://github.com/tesseracode/tesserapatch/actions/runs/32447914694)
is green on Ubuntu, macOS and Windows. S7 final sequential hardening is active.
S7 rev-0 maps all rows arithmetically but returned NEEDS REVISION systemically:
synthetic G toggles, unrelated ledger wrappers, incomplete CLI/archive/process
scenarios, non-blocking Windows coverage and hard-coded PIB-567 revision
surrogates.
S7 rev-1 completes 14/15 AM rows exactly. PIB-402 exposes stale early
rehydration wording contradicted by later single-owner pending-purge rules and
current production; a no-decision PRD/ADR rev-16 erratum over §9.3 and
PIB-402/403/425 is active before AM closes and AN–AX continue.
S7 rev-2 completes AM–AO: 54/173 rows and 13 G sensitivities. The rev-16
erratum and shared-blob remediation correction are under block review; AP–AX
119 rows remain. Block review returned NEEDS REVISION on aggregate ledger
resolution, five proxy guards, raw-sink observability, real rev-16 diff
derivation, BSD/filesystem CLI truth and executable shared-blob commands.
S7 rev-3 folds those findings and awaits re-review; its reported AN20/AO19
split must be reconciled with the PRD's AN23/AO16 arithmetic before AP starts.
Rev-3 review remains NEEDS REVISION on dead/aggregate ledger assertions,
unbounded rev-16 diffs, incomplete raw-sink observability, three missing BSD
cross-compile lanes and incomplete §7.13 runtime Git scrubbing. The category
split was a report error; PRD and manifest remain correctly AM15/AN23/AO16.
S7 rev-4 closes those findings but review remains NEEDS REVISION on unreachable
parent subtest registrations, temp-file/file-method response sinks outside
cwd, and an unauthorized `GIT_NAMESPACE` scrub beyond §7.13's closed list.
S7 rev-5 review remains NEEDS REVISION on parent-registration dominance and
independent leaves, alias/method-expression create-write-unlink temp sinks, AO
empty-target acceptance/missing PIB-446 sensitivity, and oversized indexed
Git-variable suffixes escaping the exact §7.13 scrub.
S7 rev-6 review remains NEEDS REVISION on static registration false-passes
(infinite-loop/short-circuit/terminator aliases) and intraprocedural raw-sink
provenance across helper/value/interface boundaries.
S7 rev-7 review remains NEEDS REVISION on forgeable test2json registration
events, incomplete descendant timeout cleanup, and omitted `init`/imported-
interface raw-sink reachability.
S7 rev-8 review remains NEEDS REVISION on parent-forgeable shared marker
metadata and legacy/generic sink APIs bypassing the expanded typed graph.
S7 rev-9 marker objection was withdrawn after threat-model adjudication; the
remaining blocker is fail-open non-module-aware type loading that loses
`provider.Provider` interface dispatch. Rev-10 is active.
S7 AM–AO rev-10 is APPROVED: 54/173 exact rows (AM15/AN23/AO16;
I16/C20/G13/U4/S1), checkpointed by `cf324c0` + `fdf86cb`. AP is active;
AQ–AX follow sequentially.
Post-checkpoint CI 32476007227 exposed an invalid Linux-only condition and the
macOS default timeout; correction `9456a52` is green on all three platforms in
32476989232. AP is active.
AP rev-0 is NOT APPROVED: abandon CP9/CP4, dangling regeneration, partial
purge/retry, total exit-3, D9 holder, Git/privacy, descriptor authority,
reference truth and blocking Windows surfaces require exact rev-1 coverage.
AP rev-1 review remains NEEDS REVISION on complete feature-subtree snapshots,
sole-route surface closure, multi-generation regeneration, completion hashes,
all output populations, descriptor dataflow, exact deny-table closure and
semantic origin-claim detection.
AP rev-2 review remains NEEDS REVISION on whole-declaration dangling scans,
the PIB-468 pending divergence window, complete/dataflow-aware output
populations, GOOS-correct exact `Fstatfs` identity, Darwin constant closure and
grammatically bound extraction-claim allowances.
AP rev-3 review remains NEEDS REVISION on closed command acceptance, real
evidence-driven divergence, exact holder/rescap clause allowlists, fail-closed
path/key analysis, target-GOOS `Fstatfs` identity and total classifier shape.
AP rev-4 review remains NEEDS REVISION on concatenated holder clauses,
value-proven field safety, every controlled schema producer, exact builtin fd
conversion/outer-classifier passthrough and the full rescap lock-clause domain.
AP rev-5 review remains NEEDS REVISION on helper-body value proof, every
string-key controlled map, exact `Fstatfs` destination flow and exclusion of
pre-classifier denial returns.
AP rev-6 review remains NEEDS REVISION on both-operand relative proofs,
map-bearing selector assignments, exact GOOS stat transformation and canonical
non-nil error guards.
AP rev-7 review remains NEEDS REVISION on named-enum value proof,
argument/parameter map mutation edges, exact `Fstatfs` error assignment and
canonical syscall-bound error provenance.
AP rev-8 review remains NEEDS REVISION on enum-selector assignment provenance,
standalone unresolved map mutators and indirect/aliased error lvalue writes.
AP rev-9 review remains NEEDS REVISION on map index/range alias propagation
and one-to-one immediate guards for every canonical syscall error definition.
AP rev-10 review remains NEEDS REVISION on sole-write provenance for the
sampled `stat` object between `Fstatfs` and classification.
AP rev-11 review remains NEEDS REVISION on assignment-form range targets that
can overwrite the sampled `stat`.
AP rev-12 is APPROVED: 34 exact rows (PIB-449…482, I9/C12/G9/U2/S2).
S7 cumulative coverage is 88/173; AP is checkpointed at `bf9424f`; AQ awaits
green blocking CI.
Post-checkpoint CI 32520986445 reopened AP: the native Windows dry-run target
is PIB-463 planned/no-mutation, not PIB-461 unsupported refusal, and the
120-second observer inner budget is too short on hosted runners. AQ is blocked.
The bounded mapping/budget correction is APPROVED; AP arithmetic remains
34 rows and AQ now waits only on corrected blocking CI.
Correction `3fd778b` is green on all three platforms in CI 32523687156,
including native PIB-463. AP is durably closed at 88/173 cumulative rows; AQ
(`PIB-483…505`, I13/C3/G7) is active.
AQ rev-0 review remains NEEDS REVISION on exact post-recovery retry state,
multi-hash pending effects, sole recovery returns, undo-CAS preservation,
typed privacy flow, indirect Cobra mutexes, package-wide syscalls and
sentence/cell-bound step semantics.
AQ rev-1 review remains NEEDS REVISION on no-op retry acceptance, aliased
post-recovery gates, all writer sinks, every GOOS source and clause-level step
semantics within table cells.
AQ rev-2 review remains NEEDS REVISION on observed mode-specific retry gates,
recursive local-helper traversal, builtin output sinks, aliased syscalls/Fd and
step-predicate polarity.
AQ rev-3 review remains NEEDS REVISION on production assignments to the
recovery hook and unresolved local-interface dispatch in output renderers.
AQ rev-4 review remains NEEDS REVISION on receiver-flow resolution for
interface implementations outside the fixed loaded-package subset.
AQ rev-5 is APPROVED: 23 exact rows (`PIB-483…505`, I13/C3/G7). Cumulative S7
coverage is 111/173; AR awaits the AQ checkpoint and green CI.
Staged-source validation reopened the checkpoint: AQ's accepted production
change shifted AP's exact `runPreparePublish` inventory hash, and PIB-485
regenerate/CP3 needs deterministic provider success on the unchanged tree.
The correction is APPROVED and AQ is checkpointed at `dc789f6`; cumulative S7
remains 111/173 and AR waits on green blocking CI.
CI 32539554233 is green on Ubuntu/Windows; macOS exhausted the blocking
20-minute package deadline while the AQ observer was progressing. AR remains
blocked on a guarded cumulative-S7 timeout correction.
The exact 40-minute non-Windows / 20-minute Windows timeout correction is
APPROVED; AR waits only on corrected blocking CI.
CI 32540987009 proved the budget but failed PIB-391 because frozen
`avp_guards_test.go` changed. Restore it byte-identical and relocate timeout
guards to S7-owned tests before AR.
Frozen source is restored; review found one S7 parser bypass for
flag-before-`./...` full-suite argv. AR remains blocked on that correction.
Argv parsing is fixed; review found one remaining `bash`/`sh -c` nested-suite
bypass. AR remains blocked on recursive/fail-closed shell handling.
Nested payloads are covered; review found one dynamic shell-executable bypass
(`"$BASH" -c ...`). AR remains blocked on fail-closed executable handling.
Dynamic executables now fail closed and the complete frozen-source timeout
correction is APPROVED; AR waits on the final CI rerun.
CI 32543144792 passed Ubuntu/Windows; macOS exceeded only AQ's 4m inner
observer cap at ~4m10s. AR remains blocked on a bounded AQ-only 8m/12m budget.
AQ/AP tuple checks exist, but review found they are disconnected from actual
call sites. AR remains blocked on a single-source category budget binding.
Category-keyed call sites now derive from the validated AP/AQ budget table and
the correction is APPROVED; AR waits on the final CI rerun.
Correction `e6cabb0` is green on all three platforms in CI 32544950471. AQ is
durably closed at 111/173 cumulative rows; AR (`PIB-506…520`,
I6/C4/G4/S1) is active.
AR is APPROVED at 15 exact rows (`PIB-506…520`, I6/C4/G4/S1), bringing
cumulative S7 coverage to 126/173. The reviewed implementation/test block is
checkpointed at `db17262`; AS remains blocked pending the tracking checkpoint,
push and green blocking CI.
Post-checkpoint CI 33024637427 reopened AR: macOS exposed a type-model
projection-cache collision in PIB-511/518 and then hit the 40-minute package
timeout; Ubuntu exited 143 after about 15 minutes. Rev-33 corrects the cache
key before hosted-budget reassessment. AS remains blocked.
Rev-33's projection-aware cache and rev-34's guarded five-command non-Windows
partition are approved and checkpointed at `5658d5e`. Local non-AR, legacy AR,
current AR, core AR, AP observer and fresh AR observer validation are green;
AS waits on corrected blocking CI.
Corrected CI 33036710574 passed Ubuntu/Windows; macOS completed non-AR but its
combined legacy AR process was killed before 40m. Rev-36 splits AR into
smaller fresh processes without changing coverage or timeout policy.
Rev-36's exact eleven-command union is approved and checkpointed at `9cd43b9`;
all nine new non-observer shards pass locally. AS waits on blocking CI.
CI 33040928741 passed Ubuntu/Windows and every macOS non-observer shard; only
AR's 8m inner observer budget expired at 489.674s. Rev-37 raises AR inner to
10m with outer/cleanup/package limits unchanged.
Rev-37 is approved and checkpointed at `16e3495`; its fresh local observer
passes under the stronger 419s cutoff. AS waits on blocking CI.
CI 33046534111 passed every non-observer shard, but macOS exhausted AR's 10m
inner budget at 611.861s. Rev-39 uses a robust AR-only 20m/16m/1m tuple under
the unchanged 40m package limit.
Rev-39 is approved and checkpointed at `0c5f55f`; its fresh local observer
passes under the stronger 419s cutoff. AS waits on blocking CI.
CI 33054901334 failed before AR on macOS when AM–AO's legacy 90s inner
observer timeout expired at 122.36s. Rev-41 category-binds AM–AO at 8m/4m/1m
and moves AM–AO/AP/AQ observers into fresh CI processes.
AP's fresh 234.54s test left only 5.46s under 4m, so rev-43 assigns AP the
proven 12m/8m/1m envelope. Final AM–AO/AP/AQ observers pass and the complete
observer isolation is checkpointed at `27473aa`. AS waits on blocking CI.
CI 33060962809 passed every platform/shard except the last macOS AR observer,
which began after nearly two hours and expired at 974.454s. Rev-45 moves that
fresh process immediately after AQ without changing coverage or budgets.
Rev-45 is approved and checkpointed at `021697c`; AS waits on blocking CI.
CI 33069822776 showed ordering was not causal: early macOS AR still expired at
971.863s. Rev-46 sets the final AR-only hosted envelope to 35m/30m/2m under
the fixed 40m process limit.
Rev-46 is approved and checkpointed at `efe7fc2`; the fresh local AR observer
passes under the stronger 419s cutoff. AS waits on blocking CI.
After shared-runner AR reached 1816.512s, rev-48 moves all observers to a
dedicated full-history Ubuntu/macOS job, AR first, with release depending on
both test jobs. The approved checkpoint is `47c4488`; AS waits on CI.
CI 33080934964 measured fresh-runner macOS AR at 1818.238s and exposed
AVP-175's stale release-needs mutation. Rev-49 uses final 39m/37m/1m under
40m and updates the exact two-job release sensitivity. Independent review
approved and the final local AR observer passed in 271.24s package under the
stronger 419-second local cutoff. Code is checkpointed at `263d6a8`; blocking
CI 33085315805 passed Windows and Ubuntu observers but macOS PIB-518 exhausted
37m at 2237.53s. Rev-50 is a bounded PIB-518 optimization plus the authorized
PIB-391 dual baseline/current AVP source-hash pin. Local PIB-518 fell 48.6% to
64.60s, the fresh trilogy totals 199.248s and the full AR observer passes in
213.12s package. Independent review approved and code is checkpointed at
`871d3ab`. CI 33091499900 is green on all five blocking platform/observer
jobs. AR is durably closed at 126/173 cumulative rows; AS (`PIB-521…530`,
I7/G3) rev-0 is NEEDS REVISION on aggregate ledger targets, wrong fixture
slug, proxy G sensitivities and incomplete generation/journal/output coverage.
Rev-1 remained NEEDS REVISION on a duplicate linker seam and incomplete
decode/call-graph/authority proof. Rev-2 fixes those, wires the 10-row observer
and removes a real duplicate-heading single-class preview defect; local
validation and independent review are APPROVED. Checkpoint and blocking CI
remain before AT. Implementation is checkpointed at `9438848`. CI 33102941110
passed AS and every main platform; only the monolithic macOS AR observer
re-exhausted its shared 37m after PIB-518 completed and PIB-519 began. A
three-process AR observer partition is APPROVED after local 12/1/2 target
passes and removal/masking guard review; it is checkpointed at `9d15cb6` and
CI 33108548581 is green across all five blocking jobs. AS is durably closed at
136/173 cumulative rows; AT (`PIB-531…536`, I4/C1/G1) is active from
`a55a0ab`. AT rev-0 is NEEDS REVISION on compile failure, proxy/no-op
assertions, disconnected spies and missing CI semantic guards; rev-1 is active.
AT rev-1 closes those findings with exact committed-state/syscall observation,
one shared G validator, complete observer/CI wiring and bounded production-
source corrections. Local validation and final review are APPROVED;
implementation is checkpointed at `496016a`.
CI 33117127691 is green across all five blocking jobs. AT is durably closed at
142/173 cumulative rows; AU (`PIB-537…545`, I6/C2/G1) is active from
`c14f790`.
AU rev-5 and paired PRD/ADR rev-17 no-decision errata are APPROVED: nine exact
rows, all prior review findings closed, local suite/observer/vet/build green.
Checkpoint and blocking CI remain before AV.
Corrected CI 33153117728 is green across all five blocking jobs. AU is durably
closed at 151/173 cumulative rows. AV rev-2 and paired rev-18 no-decision
erratum are accepted at `b6b1709`; CI 33166330402 is green across all five
blocking jobs. S7 is 157/173 and AW (`PIB-552…560`) is active.
AW rev-2 is accepted at `31192a0`; CI 33177631054 is green across all five
blocking jobs. S7 is 166/173 and AX (`PIB-561…567`) is active.
AX rev-2 and paired rev-19 are checkpointed at `0ecdcb1..5e444d6`; exact
target, committed-ledger, observer, vet/build and full non-observer gates pass.
Blocking CI remains before the 173/173 aggregate close.
CI 33198502426 is green across all five blocking jobs. AX is durably accepted
at `51382fc`; S7 is **173/173**. Aggregate 567-row ledger/sensitivity closure
and final joint review remain before release preparation.
Aggregate rev-4 is APPROVED at 567/567 rows and 123/123 G sensitivities with
zero blocked escapes. Final full/race/cross-build validation and whole-wave
review remain before the pre-release approval boundary.
Aggregate acceptance is checkpointed at `7d4981a`; full uncached, split race,
vet/build and cross-platform compile gates pass. Blocking CI and whole-wave
review remain.
CI 33230665925 is green across all five blocking jobs at `6eb51c0`.
S7 is closed at **173/173** rows and the aggregate ledger at **567/567** rows
with **123/123** G sensitivities. The whole-wave production review is
**APPROVED** after the `1c5ad8b` correction. Final CI 33236724647 is green
across all five blocking jobs at `30dbdba`. Terminal implementation range:
`3b579fc..30dbdba`; close metadata follows. Release authorization has not been
granted — nothing is tagged or released.
Post-close external review is APPROVED WITH NOTES. One LOW diagnostic
correction is active before release: surface the store's
`archive-selector-invalid` code instead of rewriting it as archive corruption,
and align unknown blob/generation selectors. The two carried intentpub
sensitivity notes are already closed by dedicated regression tests.
Rev-20 is accepted on 2026-08-30 after three correction reviews: public
`archive-selector-invalid` is scoped to well-formed unknown IDs, malformed
values remain exit-1 usage errors, selector reports carry no lower-precedence
archive observations, and the 54-code catalog plus PIB-431/PIB-465 are aligned.
Final validation/CI/close remain.
Focused final-byte tests pass; the pre-isolation full non-observer suite is
green. Local heavy race/cross-build retry remains gated at 69% free memory, so
blocking CI owns final committed-byte validation without relaxing the 80%
resource threshold.
CI 33364393230 is green across all five blocking jobs at `07f35a3`. Rev-20's
resource gate recovered to 84–85%; targeted CLI/store/intentpub race and
Linux/Windows cross-compile checks pass. Terminal 8/8 close is authorized.
`make wave-close-check WAVE_BASE=3b579fc...` passes 8/8 at `decb7b8`;
terminal implementation range including rev-20 is `3b579fc..decb7b8`.
Release authorization was granted; `v0.16.0` carries the accepted
implementation, aggregate ledger and rev-20 diagnostic correction.
The first serial mechanical close passed checks 1–7; check 8 hit Go's
10-minute default in unsharded `internal/cli`. Exact blocking-CI sharding is
now reused through a pinned POSIX script and parity guard; implementation
acceptance is unchanged. `make wave-close-check WAVE_BASE=3b579fc...` passes
8/8 at `2df3346`.

## Research backlog — upstream Git and patch-management strategies — 2026-10-29

**ID**: `research-upstream-git-strategies`.
**Status**: **Queued research brief — deferred; operator selected S1 next**.
**Origin**: operator proposal before GH #13 S1.
**Baseline inspected**: `6ab392996467662572b155574a0509a6269cae8f`.
**Scope**: paper-only comparison and eventual operator guidance, not a new
branch policy, replay algorithm, storage backend or Git-replacement decision.
**Sequencing decision (2026-10-29)**: keep the investigation in the backlog
and proceed to a separately scoped S1 assignment. No full deliverable or
research implementation is currently dispatched.
No implementation cluster is queued by this entry.

### Problem and desired outcome

Long-lived downstream projects need to keep adding features against a specific
upstream base while also preparing later upstream upgrades. Rebase/replay can
change commit identities and branch ancestry; a moving `main` may cease to
explain which base, patch revisions and conflict resolutions produced a
particular downstream release. The operator reports this as a recurring
workflow problem. This intake has not reproduced a new tpatch data-loss bug.

Investigate an opinionated Git-first default, or a small named suite of
strategies when upstream release/branch structures genuinely require different
answers. Guidance must explain which history is durable, which worktrees or
branches are disposable, and how a colleague reconstructs and reviews the
same patched release after the upstream base changes.

Separate three questions: **Git commit/ref history**, **tpatch feature/patch
generation history**, and **the materialized downstream source tree**.
Changing one is not proof that either of the others is safely preserved.

### Current contract grounding — not assumptions

| Observation | Verified anchor / boundary |
|---|---|
| A feature's current canonical diff is `artifacts/post-apply.patch`; numbered `patches/` files are historical full snapshots, not a sequence to blindly replay. | `docs/feature-layout.md:3-5,23-40,123-132`. The same document's later incremental-patch prose is historical; current routing must be checked against `internal/workflow/reconcile.go:329-352`, which gates incremental input on `CumulativeLegacy`. |
| Stable slug and changing patch identity are separate; generation history is a per-feature manifest, not automatically a branch/release catalog. | `docs/adrs/ADR-015-prior-art-identity-mapping.md:99-115`; `docs/adrs/ADR-024-patch-generation-manifest-boundary.md:48-88`. Check existing primitives before inventing another identity object. |
| Accept refresh can replace patch/evidence artifacts; it is not synonymous with rebasing Git history. | `internal/workflow/refresh.go:48-77`; `docs/reconcile.md:44-57`. The proposed #13 consumer explicitly forbids commit/amend/rebase/reset/ref moves: `docs/adrs/ADR-037-reconcile-operation-replay-candidate-authority.md:2797-2804`. |
| `land` is the explicit bridge to an ordinary Git commit with feature/patch/recipe/base trailers. | `docs/land.md:1-5`. Research must distinguish upstream integration done by operators from tpatch's own artifact changes and landing. |
| The inspected API couples workspace metadata and the target tree to one `Store.Root`. | `internal/store/store.go:18-39,134-143,779-790`; `internal/cli/cobra.go:74,3900-3910`; `internal/workflow/reconcile.go:208,459,511`. `--path` selects a workspace, not a separately configurable patch-store root. |
| Tracked and untracked `.tpatch/` have different clone/backup properties. | `docs/feature-layout.md:110-119`. Private `.tpatch/local/` recovery state and retained intent archives must not be mistaken for a distributable canonical patch store. |
| Nested linked-worktree exclusion is a capture-safety feature, not multi-repository orchestration. | `docs/record.md:25-27`. An ordinary submodule/gitlink is distinct from a registered nested linked worktree; pointing tpatch into a target worktree does not establish meta-repo-wide atomic tracking. |
| Separate metadata branches/notes/object stores are not already an approved capture backend. | `docs/adrs/ADR-027-capture-context-privacy-boundary.md:104-117,339-342`; any extension must respect its capture-context scope and privacy boundary. |
| Replacing Git is exploratory, not an accepted near-term milestone. | `docs/whitepapers/WP-006-tpatch-substrate-and-non-git-mode.md:24-62`; `docs/adrs/ADR-015-prior-art-identity-mapping.md:196-202` rejects requiring every tpatch patch to be a Git commit. Borrow workflow ideas without silently adopting another tool's storage model. |

### Deployment and upstream matrix to investigate

These axes must be crossed, not collapsed into a single branch naming recipe.

| Layout | Intake assessment | Questions for the full investigation |
|---|---|---|
| `.tpatch/` committed with patched source in the same repo/fork | Existing workspace layout. | How do feature metadata, base pins and published source branches evolve together? Does merging metadata resurrect a retired feature or obscure the current patch generation? |
| `.tpatch/` local/untracked or intentionally ignored in the target repo | Current files can be local; persistence differs from tracked artifacts. | What survives clone, branch switch, clean, restore and handoff? What explicit export/backup is needed rather than assumed? |
| A meta-repo orchestrating several separate target clones/worktrees | Treat orchestration as a workflow to verify, not proof of a separate central-store feature. | Per-target `.tpatch` and `--path`, target identity, pinned revisions, independent failure recovery and aggregate release manifests. |
| A parent repo tracking vendored trees or submodule revisions | Distinct Git topologies; current gitlink/capture handling is not a complete orchestration contract. | Which Git root owns a patch, where are relative paths resolved, and does an upstream update change content or only a gitlink? |
| One central `.tpatch/` outside multiple targets, separate metadata branch or external patch repository | Capability/design question; not established as a supported independent-store backend in this intake. | Root selection, reconstruction, reachability, concurrent writers, portability, publication order and privacy. Separate wrappers/conventions from CLI/backend changes. |
| Non-Git / tpatch-native version control | WP-006 long-term exploration only. | What would replace object storage, refs, ancestry, transport, collaboration and recovery? Exclude this implementation from the Git-first guidance deliverable. |

Upstream patterns: immutable release tags/pinned commits; a rolling main/trunk;
multiple supported stable/LTS branches; rewritten/moved/deleted upstream refs;
source drops/tarballs; and meta-repos with independently versioned components.
Distinguish continuing features on base A, porting to base B, and supporting A
and B concurrently. A per-feature current generation is not automatically a
multi-base support matrix.

### Selected prior art — source-checked orientation, not a completed survey

Sources below were consulted on 2026-10-29. They establish mechanisms worth
comparing, not empirical reliability rankings or automatic tpatch compatibility.
No third-party tool was installed or executed during intake.

| Family / source | Mechanism and question to carry forward |
|---|---|
| [Quilt](https://savannah.nongnu.org/projects/quilt/) | Applied/unapplied/refreshed patch series as files. Study versioning the patch set independently of an extracted or materialized source tree, including source/base identification and refresh history. |
| [StGit](https://stacked-git.github.io/) / [rebase](https://stacked-git.github.io/man/stg-rebase/) | Commits managed as a stack; rebase pops patches, moves the base and pushes them again. Study stack identity and recovery, while explicitly respecting tpatch's different patch-as-artifact model. |
| [TopGit README at the consulted revision](https://github.com/mackyle/topgit/blob/b7cd1459d3df770b31f8bc6f6e9681d9b45fee38/README.md) | A patch is the difference between its topic and base branches; `.topdeps` describes dependencies. Compare this paired-branch graph with rebased linear queues, including the complexity of publishing base refs and propagating changes. |
| [git-buildpackage `gbp pq`](https://honk.sigxcpu.org/projects/git-buildpackage/manual-html/gbp.patches.html) | Durable `debian/patches` on the packaging branch, imported into a disposable patch-queue branch and exported back. The manual explicitly distinguishes lost queue-branch history from retained packaging history. This closely matches the question of stable intent/history versus regenerated code branches. |
| [Git workflows](https://git-scm.com/docs/gitworkflows) | Topic/integration/maintenance branches and throw-away integration; rebasing an already merged topic conflicts with shared-history expectations. Compare oldest-supported-branch fixes, forward ports and explicit upstream integration points. |
| [git-flow](https://nvie.com/posts/a-successful-git-branching-model/) / [GitHub flow](https://docs.github.com/en/get-started/using-github/github-flow) | Release-oriented branches versus lightweight branch/PR integration. Git-flow's author cautions against treating it as universal and distinguishes versioned multi-release software from continuous delivery. Neither is, by itself, a downstream patch-identity system. |
| [GitLab long-lived release branches](https://docs.gitlab.com/user/project/repository/branches/strategies/#long-lived-release-branches) / [GitVersion support branches](https://gitversion.net/docs/learn/branching-strategies/gitflow/examples#support-branches) | Current and legacy package versions can require separate maintained lines and explicit hotfix/security-release policies. GitVersion documents `support/<major>.x` and minor-line alternatives; its version-increment rules are tool-specific, not universal Git behavior. |
| [Jujutsu operation log](https://docs.jj-vcs.dev/latest/operation-log/) / [Git range-diff](https://git-scm.com/docs/git-range-diff) | Operation snapshots/recovery versus review of two patch-series revisions. Compare what is retained, transported and reconstructible; range-diff's similarity matching is review assistance, not proof of feature identity or safe replay. |

Full-survey candidates still to verify: Mercurial MQ/evolve, git-debrebase,
git rerere and reflog retention, Yocto/OpenEmbedded patch layers, Buildroot
external patch directories, GitLab flow and relevant meta-repo tooling.
Do not convert these names into findings before consulting primary sources.
The initial GitLab-flow URL was inaccessible; the operator subsequently supplied
the branch-strategies page above, which was read successfully. This supports
the specific long-lived-release mechanism, not every claim about "GitLab flow."

**Operator clarification (2026-10-29)**: the important remembered property is
long-lived library/SDK compatibility lines such as `1.x`, `2.x` and `3.x`,
with independent patch/security releases and selective fixes across versions.
Treat these as illustrative names, not a confirmed public standard called
"Lib Flow." Its exact original name/source remains unverified, but that no
longer blocks identifying the research scenario. The supplied conversation's
other source claims are leads only until independently checked.

Explicitly include a fork that stays on upstream major A while adding local
features, still ships hotfixes for A after opening a major-B line, and forward-
ports/backports only applicable changes. Define compatibility/support windows,
which line gets a fix first, tags identifying each published version, and how
base commit plus tpatch feature generations bind each release. Never assume a
merge of a newer line into an older one is safe or that every fix applies to
all supported versions.

### Candidate strategies to compare — none selected

| Candidate | Intended use / main tradeoff to test |
|---|---|
| Stable published downstream history plus explicit upstream merges | Shared fork/main must retain ancestry. Measure conflict-review cost, patch extraction ambiguity and handling of features absorbed upstream. |
| Versioned patch/intent history plus disposable integration branches per pinned base | Continuing feature authoring while regenerating patched source. Establish the authoritative store, reproducible outputs and a rule against downstream work depending on disposable commits. |
| Topic/dependency branches with explicit base refs | Independent features with dependencies and multiple maintenance lines. Evaluate graph/ref proliferation, integration order and collaborator recovery. |
| Separate maintained downstream lines per upstream release/base | Long-lived A and B support, backports and security fixes. Specify which feature generation is valid on which base, without pretending the current schema already encodes this catalog. |
| Meta-repo release manifest plus per-target patch workspaces | Several upstream components with independent lifecycles. Evaluate per-target identities and two-repository publication/recovery rather than promising cross-repo atomicity. |

For each candidate, state the roles of upstream-tracking refs, patch-authoring
history, published downstream branches and disposable worktrees. Do not assume
the name `main` has the same role in every project. Compare merge, rebase,
cherry-pick and replay explicitly; pin the upstream commit and relevant patch/
generation identifiers, and distinguish names from immutable object identity.

### Proposed full deliverable and graduation gate

If selected, produce an exploratory paper with an append-only turn log under
the existing whitepaper protocol (tentative next ID WP-008; recheck availability
at dispatch), with detailed prior-art notes under `docs/state-of-the-art/`.
It should contain:

1. A current-support matrix with code/test anchors; identify wrappers and
   manual conventions separately from native tpatch capabilities.
2. A source/version-pinned comparison of the strategy families above:
   durable history, rewrite scope, clone/transport, rollback, dependency handling,
   operational complexity and limits. Explain whether a default is defensible
   or a small strategy catalog is necessary, with selection criteria.
3. Synthetic case studies in disposable repositories: add features while A
   stays pinned, upgrade A to B, maintain both, retire an absorbed patch, handle
   changed dependencies/upstream branch names, and recover an interrupted
   publication. Include same-repo/fork, local metadata and meta-repo layouts.
4. Reconstruct an earlier published downstream result after an upgrade and
   from a fresh clone. Identify every required Git ref, object, patch generation
   and external input; reflog/private cache availability alone is insufficient.
   Preserve branch/patch lineage and explain any non-fast-forward publication.
5. A proposed operator playbook/default plus exceptions, with safe diagrams,
   branch-role examples and recovery paths. Do not change shared history,
   refs, remotes or user repositories as part of the research.
6. Separate conclusions into **docs-only guidance**, **CLI/metadata capability
   gaps needing PRDs**, and **architecture changes needing an ADR**. Keep
   Git-replacement work in WP-006's separate long-term lane.

Before proposing another data-model object, test existing slug, patch hash,
base commit, generation manifest, land trailers, upstream.lock, evidence and
ordinary Git refs against these needs. In particular, investigate whether old
base objects remain reachable after ref rewrites or clone/GC; a stored hash is
not a retention guarantee. Cover privacy of central metadata, dependency drift,
operator concurrency and published-versus-private rewrite policy.

**Evidence limit**: this intake contains a bounded orientation and an
investigation plan, not benchmark results, a validated branching playbook,
an agreed architecture or a new implementation cluster.

### Sequencing decision

The operator selected **backlog only, S1 next** after intake. Retain the
alternative below for future prioritization; do not silently promote the brief.

- **Full deliverable first**: authorize paper research and review now, then
  explicitly triage any resulting guidance/PRDs into a proposed future cluster.
  No implementation is implied; S1 waits only by the chosen schedule.
- **Backlog only**: preserve this brief, then separately assign #13 S1 under
  the accepted contract. Revisit the research when upstream-maintenance guidance
  is prioritized or a concrete finding demonstrates a dependency.

No technical dependency of S1 on this investigation is established by intake.
#13's no-history-rewrite and accepted storage/identity boundaries remain binding.
Earlier Copilot CLI intake precedent, the requested pause and the subsequent
backlog-only selection are recorded in the supervisor log. CURRENT must not
lose this backlog item when S1 starts.

## Recipe authority and semantic replay — GH #15 → GH #13 ✅ IMPLEMENTATION SHIPPED

### GH #13 — ✅ v0.18.0 SHIPPED / ISSUE CLOSED — 2026-11-04

**Validated S9 range**:
`faeedd38a7b1056945864b1964bc55632eae7416..5133c950161efd6d4ba2ace1f51fb78f8d54832e`.
Rev-1 is independently approved; expanded dependency regressions pass.
Exact-tip native CI41801886005 passes all five required jobs, and the fresh
old-Mac gate passed42/42 commands and39/39 uncached test commands at12:25Z
in3h38m1s with exact parity, clean source, normal pressure and no new swap-outs.
All1,346 owned identities reconciled (one fixture daemon safely terminated).
The nineteen reviewed source files and protected tags remain unchanged.

S9's terminal implementation handoff is archived at release consolidation.
Annotated **v0.18.0** and main were atomically pushed at12:35Z to
tracking-only consolidation `a14de672141dd243729805d6442a0577bea1383b`.
Main CI41830644336 passed and was independently audited at13:50Z.
Tag/release CI41830644313 passed all five required jobs plus release.
Both tagged Unix installs print exactly `tpatch v0.18.0`; its Windows lane
also passes the qualified native/baseline audit (full-suite debt stays GH #17).
The existing workflow published source release433986008 at13:50:13Z,
non-draft/non-prerelease; parent verified publication, versions and protected
tags at13:54:47Z.

**External closure resolved**: the operator changed the active CLI account
and authorized one retry. At **2026-11-04T15:15:52Z**, the effective identity
was verified, `closeIssue` succeeded and read-back confirmed CLOSED/completed.
No new scopes/roles, agent authentication changes or comment retry were needed.
The earlier managed-account denials remain historical evidence, not an active
blocker. Source, accepted release and protected tags are unchanged.

**GH #9 deferred, not started**: GH #13's closure prerequisite is now satisfied,
but a new complete-cycle window is still required. The earlier overnight
budget was shorter than the observed3h38m1s fresh gate alone; no partial cycle,
shortened checks or silent extension. The operator has requested a window
proposal and backlog analysis, not implementation.
The release-closeout handoff was archived exactly at14:02:20Z with the
external blocker intact, preserving every prior HISTORY byte. Final tracking
contains no source changes; its normal main CI evidence belongs to that
published tracking commit's Actions run, not another self-referential commit.
Historical dispatch/revision evidence follows.

The operator authorized a ten-hour window from **2026-11-04T06:20:23Z** through
**2026-11-04T16:20:23Z**, including S9, directly coupled GH #13 closeout and
publication of v0.18.0 after independent review, fresh complete guarded
validation and required native CI. Baseline S8 closure
`faeedd38a7b1056945864b1964bc55632eae7416` is clean and pushed; its CI
41774958353 passes and its terminal handoff is already archived exactly.
S9 WAVE_BASE=`faeedd38a7b1056945864b1964bc55632eae7416`.

Scope: all three SPEC phase-2 rows; ADR-036 P3 and ADR-025 evidence notes;
confirmation authority-class notes; nine-region parity; all shipped skill
formats; frozen-fixture and both adjacent-argument soaks. Preserve accepted
runtime semantics, frozen evidence, existing CI/resource guards and unrelated
research. One source writer, independent review, parent-owned guarded Go.
No S9 source/validation result exists at dispatch.

Dispatch `ce1d962` is pushed and one explicitly selected OpenAI implementer
is active. The fresh full-history old-Mac targeted harness is prepared with
unchanged pinned guard bytes; its nine fake-backend routing controls pass.
No Go result is claimed yet. Release follows the existing tag-triggered CI
job and v0.17.0's source-only publication convention, without new packaging.

Initial 16-file implementation returned and is preserved, still unvalidated.
Two bounded amendments precede review: advance the current-release parity
selection to v0.18.0 without relaxing its authority/disclosure checks, and
correct malformed candidate action instructions in the pending-resolver error.
The latter changes guidance only and requires execution of the printed
commands through the real CLI. No new architecture or unrelated issue scope.
Both amendments returned in the revised **18-file frozen handback at 07:17Z**.
Parent verified the exact edit scope, the sole one-line production guidance
delta and unchanged HISTORY / historical release bytes. Six Go files await
guarded formatting, independent review and runtime validation; no pass implied.
Guarded formatting subsequently passed both commands; 18 local/remote source
hashes reconcile, normal pressure and zero swap-outs/leftovers. Independent
review and focused runtime checks now use the same frozen formatted bytes.
Independent OpenAI reviewer `739406f9-1709-4f8e-a899-c48d8568eb03` is active;
the parent-only focused batch started at 07:29Z and its guarded runner
readiness was verified. No runtime verdict or acceptance has returned yet.
The reviewer subsequently returned **rev-0 APPROVED (source only)** with no
significant finding and all frozen/provenance boundaries retained. Parent
focused validation is still active; fresh full-gate and native CI remain pending.

**07:51Z focused close**: all six guarded formatting/test/vet/build commands
passed with exact command parity and all 18 reviewed source hashes intact.
Verified 160 top-level PASS records and 20 exact required markers; normal
pressure, zero new swap-outs and no owned leftovers or blocked marker.
S9's source checkpoint is APPROVED for publication and fresh full-gate/native
validation, not yet accepted or released. Origin remains frozen during that
acceptance run; no GH #9 dispatch on partial evidence.

Reviewed checkpoint **c18f02545ec11ac7e8653ab8e8814ce9e0758a68** is pushed.
At 07:53Z its fresh clean full-history gate preparation passed all nine routing
controls, pinned hashes, 18 source hashes and exact 42/39 command parity, with
fresh cache/evidence paths. Complete acceptance and exact-tip native CI
**41795299460** are dispatched, not yet passed. Keep origin frozen until the
run completes; tracking-only progress can remain local.
The gate started at 07:54Z and runner/make/guarded-stage readiness was verified
at 07:55Z. The native observer confirms all five required jobs in progress at
the exact checkpoint; neither lane has a completed result yet.

**Rev-0 not accepted; rev-1 active**: Ubuntu CI 41795299460 failed
`TestRGAS6DanglingDocDeltaAndSensitivity` at 08:00Z because the AP body guard
still selects pre-S9 skill hashes. This is coupled S9 work, not GH #17 debt.
The incomplete old-Mac gate was identity-safely stopped at 08:03Z; all 97
owned identities ended and evidence is preserved. Authorize a separate pinned
S9 prose projection, minimal AP-validator hook and CurrentSHA256 amendment,
retaining historical AP/S6 oracles and fail-closed sensitivity. Re-review,
expand focused coverage to the RGA/AP dependency, then run fresh complete
acceptance. No tag/release/issue closure or GH #9 advancement on rev-0.
macOS reproduced the same RGA/AP body-hash failure, and the Ubuntu AP observer
reported PIB-459 RUN=1/PASS=0. Expanded focused validation must exercise that
workflow and observer, not only the new S9 selector.
At **08:14Z** rev-1 returned and was frozen: three-file amendment, 19 total
source files, historical S6/provenance/HISTORY and all other reviewed bytes
unchanged. AP has no historical provenance-registry entry, so none was
invented; the registry remains unchanged. Guarded formatting, independent
review and expanded RGA/AP/provenance/observer validation are next.
At 08:19Z both guarded formatter commands passed, with 19 local/remote final
hashes matching, normal pressure and zero swap-outs/leftovers. Independent
re-review and expanded S0/S9/RGA/AP/provenance/observer checks are dispatched
against that frozen snapshot; no revised runtime or acceptance result yet.
Independent rev-1 review subsequently returned **APPROVED (source only)**,
verifying all 19 hashes, the fail-closed projection/hook/scope and AP's absence
from the independently derived historical provenance set. Expanded guarded
validation started at 08:20Z; runner/runtime readiness was verified at 08:23Z.
No revised full-gate/native acceptance or release is implied.
Rev-0 native CI is finally failed: both Unix main/observer pairs report the
same RGA/AP dependency. Windows blocking lanes passed with 26 exact S8
markers/52 passes/no skips, while the separate legacy full suite retains
224 known failures and its known panic under GH #17. This qualified evidence
does not replace a new complete native run for rev-1.
**08:42Z rev-1 focused close**: all six guarded commands pass, including the
original RGA S6/AP/PIB-459 failure and actual AP observer. Verified 45 top-level
PASS records, 18 required exact markers and 29 new projection leaves, with
19 reviewed hashes unchanged, normal pressure, no swap-outs and no owned
leftovers. Rev-1 is APPROVED for a new published checkpoint/fresh complete
acceptance run; no source or partial-pass reuse from rev-0 is implied.
Corrected reviewed checkpoint **5133c950161efd6d4ba2ace1f51fb78f8d54832e**
is pushed. At 08:46Z a separate fresh full-gate preparation passed all19
hashes, nine controls, pinned harness and exact42/39 inventory with empty
cache/evidence paths. Complete acceptance and exact-tip native CI
**41801886005** are dispatched, not passed; origin is frozen until they end.
Gate start 08:47Z; runner/make/guarded-stage readiness verified at08:48Z.
The native observer confirms all five required jobs active at the same SHA.
**09:57Z native acceptance**: CI **41801886005** passed all five required
jobs at exact5133c95, including the repaired AP dependency and both observer
lanes. Blocking steps/toolchain evidence verified; Windows proves26 exact
markers/52 native passes/no skips, with224 unchanged legacy failures/panic
still under GH #17. The fresh complete old-Mac gate remains active; no
tag/release/issue closure before its final evidence passes.

**Conditional next issue**: the operator approved GH #9, the nested-repository
wave-close sentinel bug, only after GH #13 closure and passing CI, with enough
time for a separate implementation/review/full-gate cycle. The last full gate
alone took 3h37m26s. Defer rather than shorten checks or overrun the deadline.
Unrelated migration, coverage, upstream-Git research and GH #17 remain excluded.

### GH #13 — ✅ S8 ACCEPTED — acceptance and recovery — 2026-11-04

Validated range:
`d65150ce02668d095a0f4dffce9571ba3fd7096b..ffb032307bc3d6b0fd8744da04e8f1c78884f3d9`.
Final independent rev-7 source verdict APPROVED. Native CI 41744068167 passes
all five required jobs; Windows S8 proves 26 required markers, 52 passes and
zero skips. The complete fresh gate passed at 04:29:38Z: 42/42 commands,
39/39 uncached test commands, exact parity, normal pressure and zero swap-outs.
All 1,316 sampled owned identities ended; 174 mirrored evidence files verify.
ADR-051 Accepted; terminal handoff archived byte-for-byte with prior HISTORY
preserved. Only tracking/acceptance evidence changes after the validated source.
No release/tag, S9 or #9 work; **GH #13 remains open for S9**.

The separate Windows full suite remains known-red under #17 (223 failures,
none added, known panic). The earlier AQ timeout's cause remains unproven;
subsequent native/full-gate passes did not change its budget or partition.

#### Dispatch and validation chronology

Operator authorized twelve hours from 2026-11-03T16:55:00Z through
2026-11-04T04:55:00Z. S7 closure `d65150c` is pushed and its terminal handoff
was verified byte-exact in HISTORY. Fresh S8
WAVE_BASE=`d65150ce02668d095a0f4dffce9571ba3fd7096b`.
Implement the fourteen-step journaled transaction, two-pass per-path CAS,
shared residual E/C publication and explicit marker-driven recovery. One
implementer, independent review, unchanged guarded serial validation and
fresh full gate/native CI before acceptance. S9/release not dispatched; never #9.
Dispatch tracking `6880b1f` is pushed. One implementer is active; old-Mac
targeted-validation source and unchanged guards are prepared. S7 Windows
baseline is now compared: 224 failures, none new versus validated S6; #17 open.
Initial S8 code/guards/ADR-051 are drafted and frozen for guarded formatting
and focused tests. Independent review is pending; same-byte generation/base
compatibility and native Windows directory durability remain open questions.
Guarded formatting is clean. Rev-0 is frozen for independent review and
serial focused workflow/CLI/candidate/lock checks; S8 is not accepted.
Rev-0 NEEDS REVISION: cleanup replacement ownership, early CLI journal refusal,
reachable same-byte generation/base conflict and constant-expression guard
coverage. Focused workflow tests also detected index/ref/reflog mutation; the
serial batch stopped before CLI/candidate checks. No full gate yet.
Operator approved the narrow candidate-only generation amendment: through the
shared appender, changed base/recipe/capture/upper bindings may append despite
identical patch bytes; history and all other producers remain unchanged.
ADR-051 plus a bounded ADR-024 D9 note will record it. Revision is in progress.
Rev-1 is frozen for guarded checks and same-reviewer re-review. Cleanup identity,
CLI ordering, constant-expression scanning and normal-producer generation
coverage are revised; the Git assertion now targets raw live repository state,
pending validation of the implementer's detached-worktree-log diagnosis.
Rev-1 guarded formatting and routing controls pass; affected tests/vet/build
were stopped by the first workflow command's malformed restore-SHA fixture
(`TestROCS8LiveGitIdentityDetectsIndexRefsAndReflogChanges`). No resource stop;
remaining commands unrun. Source stays frozen for the same-reviewer verdict.
The reviewer confirmed the four original findings resolved and the new live-Git
oracle valid, but superseded initial source approval with NEEDS REVISION for
the malformed restore-SHA fixture. Rev-2 is bounded to that local fixture fix;
runtime/native/full-gate results and final re-review remain required.
Rev-2's single-line fixture repair is hash/delta verified; guarded formatting
and routing controls pass. Fresh affected checks and final source re-review
are running. No acceptance yet.
Final rev-2 source verdict is APPROVED; the local fixture repair closes the
remaining finding without weakening the Git-state oracle. Runtime/native
Windows/full-gate validation still blocks acceptance.
Rev-2 affected workflow validation stopped after 811.890s in the existing
S7 pure-generator privacy guard: its source type-checker includes mutually
exclusive S8 platform files. Rev-3 is bounded to the affected test-only
platform selection and mutation controls, without weakening privacy or
provenance checks. No resource stop; follow-on commands remain unrun.
Rev-3 is frozen: `build.Context.MatchFile` selection and negative controls
in the existing workflow privacy analyzer, with one dependent S8 scope
admission. Production/goldens/provenance unchanged; guarded checks and
independent re-approval remain pending.
The 33-file manifest confirms only the two authorized test deltas versus
rev-2. Guarded formatting/routing controls pass; targeted analyzer checks,
the affected batch and same-reviewer re-review are running.
Final rev-3 source verdict is APPROVED: error propagation, active privacy-sink
controls and historical scope sets are preserved. Runtime/native/full-gate
validation remains pending.
Rev-3 analyzer regressions and full workflow pass. Existing CLI test
`TestReconcileAutoDropMerged_Match` then fails because `.tpatch/locks/`
appears untracked before the clean-tree gate. Rev-4 is bounded to the early
journal-preflight side effect and focused controls, not dirty-gate relaxation
or lock deletion. Candidate/lock/vet/build remain unrun; no resource stop.
Rev-4 is frozen: remove the early probe's lock-creating `TryAcquire`, retain
held-lock rechecks, and cover exact filesystem preservation plus unsafe,
present and post-probe-created journals. Focused workflow probe checks,
the affected CLI selector, remaining package checks and fresh full gate
will validate the revision; independent re-approval is still required.
Rev-4's exact four-file delta is verified; guarded formatting/routing controls
pass. The affected batch and independent re-review are running, with no
change to the final gate's full partition.
Final rev-4 source verdict is APPROVED: no probe writes/locks, unsafe or
present journals refused, CLI ordering and held-lock rechecks retained.
Runtime/native/full-gate results still gate acceptance.
Rev-4 guarded batch PASSED all seven commands: formatting, changed-probe
workflow, affected CLI, full candidate/lock, vet and build. Normal pressure,
zero new swap-outs, frozen source unchanged. Publish the reviewed checkpoint
for exact-tip native CI and the fresh complete gate; S8/ADR-051 not accepted yet.
Reviewed checkpoint `cba4423` is pushed and frozen. Native CI 41718498683 is
running; Windows formatting/vet/build pass, runtime not yet verified.
Fresh full-history source/harness and empty gate caches/evidence are ready.
Tracking-only progress commits stay local while the tested origin tip is
frozen, then push with closure before another wave. No S8 acceptance yet.
Native CI 41718498683 FAILED: Linux/macOS downstream soak detects a reconcile
lock file later refused by land; Windows actual failures are 226 versus the
224 baseline (two new S8 fixture assumptions), despite the green job;
macOS AQ observer times out while Linux observers pass. Rev-5 is scoped to
the lock-path/native controls and bounded AQ diagnosis. Full gate not started.
Same-source Linux AQ passed 66.209s. A guarded isolated old-Mac AQ diagnostic
is running without source/budget changes; rev-5 Go work waits for it, with
no acceptance or flakiness inference from a different host.
The unchanged AQ diagnostic passes on the guarded old Mac in 458.20s,
normal pressure and zero swap-outs; native timeout cause still unproven.
Rev-5 is frozen with the legacy resolver lock fix and meaningful Windows
fixture/identity controls, awaiting guarded checks and independent re-review.
The 34-file snapshot has exactly seven authorized deltas. Guarded formatting
and routing controls pass; targeted soak/regressions, Windows cross-compilation
and independent re-review/runtime-coverage audit are dispatched. Cross-
compilation cannot replace native Windows execution.
Rev-5 source is independently APPROVED, including the Windows identity and
no-blanket-skip audit. Runtime then fails in the new legacy-resolver fixture:
missing `artifacts/post-apply.patch`. Workflow controls pass; the serial batch
stops before Windows compilation/vet/build. A bounded fixture correction and
re-review are required. Native verbose coverage evidence is still unresolved.
The operator approved a dedicated blocking S8 Windows step with verbose
results, required PASS markers and regression guards; existing partitions/
timeouts remain unchanged. The real-record legacy fixture correction has
returned; the same implementer completes the authorized evidence lane before
combined rev-6 freeze, guarded checks and independent re-review.
Combined rev-6 is frozen: the 35-file manifest has only three new deltas,
and existing CI lines are retained. The native lane requires 26 exact PASS
markers with visible SKIPs. Guarded validation and re-review are next.
Rev-6 guarded formatting/routing controls pass without changing source bytes.
The fresh regression/soak/CI-guard batch and independent re-review are dispatched;
native Windows runtime and complete-gate acceptance remain pending.
Final rev-6 source verdict is APPROVED: real legacy fixture, native blocking
lane, exact PASS/SKIP handling and mutation controls verified; existing CI
contracts unchanged. Runtime/native/full-gate results still block acceptance.
Rev-6 guarded checks PASS all seven commands, including the actual soak,
repaired fixture, new native-evidence guards, existing CI parity/timeouts,
Windows compilation, vet/build. Normal pressure, zero swap-outs, frozen
source unchanged. Publish the reviewed fix-forward checkpoint; inspect native
Windows evidence before the fresh full gate. Remaining GitHub jobs may finish
concurrently on separate hosts, but all native/full-gate evidence must pass.
Reviewed fix-forward `b133367` is pushed; native CI 41738713514 is running.
Fresh full-history source/harness, 35 reviewed hashes and nine routing
controls are verified, with empty evidence/caches. Full gate not started.
Origin stays frozen while native evidence is audited and the fresh gate runs.
Native b133367 Linux stops in AVP-141: the module-wide os.OpenRoot inventory
expects five sites but sees six; its extra-call control sees seven versus six.
Rev-7 is limited to the audited S8 inventory dependency and sensitivity repair.
Other native jobs remain running; both prepared full gates are still unrun.
Rev-7 is frozen in one test file: audited S8 root owner, exact six/seven
inventory/control counts and same-count replacement controls. Production/
scanner/provenance unchanged. macOS confirms the same AVP failure; guarded
AVP validation and independent re-review are next.
The 36-file manifest verifies the one-file delta. Guarded formatting/routing
controls pass; full CLI AVP checks, vet/build and independent re-review are
dispatched. Windows evidence collection continues; no full gate yet.
Final rev-7 source verdict is APPROVED: closed exact inventory, extra-call
and same-count replacement rejection controls, unchanged scanner/provenance.
Guarded runtime and native/full-gate evidence still block acceptance.
Rev-7 guarded checks PASS all five commands, including full CLI AVP, vet/build;
48 owned identities ended, pressure normal, swap-outs zero, source unchanged.
Native b133367 Windows proves all 26 required markers, 52 S8 passes and zero
S8 skips; its 224-failure baseline and known panic are unchanged. Linux observers
pass. Keep the correction local until macOS observer/AQ evidence finishes,
then require fresh exact-tip CI and a complete fresh gate before acceptance.
macOS observer job 126274474424 subsequently PASSED at 23:59:01Z, including
unchanged AQ; its earlier timeout cause remains unproven. The reviewed
correction is committed at `15f071e`. Publish it with queued tracking for
fresh exact-tip native CI and a new complete gate; both older preparations
remain unrun. Source approval is not S8 acceptance; the deadline is unchanged.
Reviewed checkpoint `ffb0323` is pushed; exact-tip native CI 41744068167 runs.
Its new full-history source/gate preparation verifies 36 reviewed hashes,
five unchanged harness/script hashes and nine routing controls, with no
evidence/caches/runner identity. Full gate remains unrun pending native
Windows audit. Freeze origin; tracking-only progress commits stay local.
Fresh Windows S8 proof passes: all 26 exact markers, 52 top-level passes,
zero skips. Baseline has 223 failures, none added; one previously intermittent
failure is absent, not a claim that the known-red suite passed. Both native
observer jobs pass. Launch the unchanged complete gate while main GitHub jobs
continue separately; preserve the 04:55Z deadline and every resource guard.
The full-gate launch was blocked before SSH connection: old-Mac hostname
resolution fails and NetBird reports disconnected control connections.
No remote command/Go run started. Native CI continues; request operator
approval/manual VPN restoration before retrying the pristine preparation.
The operator chose manual reconnection. Observe restored access read-only,
then verify the pristine preparation and enough remaining window before
launching; do not change network settings or shorten the full gate.
Manual restoration was detected at 00:50:08Z; host-key-checked access, clean
ffb0323 source and absent runner/evidence/cache were verified at 00:51Z.
Resume the unchanged fresh gate; the failed DNS attempt ran no Go. Native
CI and the 04:55Z deadline remain unchanged.
The first complete S8 gate started at **00:52:11Z** at ffb0323. Pristine state,
36 source hashes and five harness/script hashes were reverified; independent
runner/live-admission readiness passed at 00:52:53Z. The single guarded gate
and remaining native jobs are running; no acceptance or duplicate launch.
Exact-tip native CI **41744068167 PASSED** all five required jobs; Linux/
macOS main Test steps pass. The known-red Windows full suite remains owned
by #17 (223 failures, none added), distinct from passed blocking S8 proof.
At 01:21:57Z the full gate has 3/42 commands passed and stage 04 running,
normal pressure/verified runner. Await its complete result and reconciliation.

### GH #13 — ✅ S7 ACCEPTED — CLI — 2026-11-03

Complete gate PASSED at 2026-11-03T13:01:09Z at `8b84b33` (42/42 commands,
39/39 tests, exact parity, zero swap-outs); native CI 41612473590 all five jobs
success. ADR-050 accepted. S8 not yet dispatched; never #9.

Dispatched after S6 closure fe4b141 was pushed (clean HEAD=origin/main). S7
WAVE_BASE=`fe4b141ac32f384ce4a2229a8b980f1a2c97efa5`. Operator extended the
window by 3h to 2026-11-03T13:28:21Z. S8/S9 not started; never #9.

### GH #13 — ✅ S6 ACCEPTED — phase wiring and evidence — 2026-11-03

Dispatched only after S5 closure62698be was pushed and clean HEAD=origin/main
verified. S6 WAVE_BASE=`62698be412fb7e9a3e723d2589d6091b8eae3e5f`.
Implement the accepted phase2/phase4 arm table, private authority/staged
verdict carriers, CG1-CG7 confirmation, state-preserving candidate persistence,
shared summary carry-forward, verdict/supporting rendering and exact guards.
No S7 flags, S8 transactions, S9 assets/release or unrelated backlog.
Window ends2026-10-31T10:08:53Z; complete review/full gates before acceptance.
First bounded unit preserves pending pointers through the sole ordinary
summary replacement, retaining shipped State/Notes rules. Core phase/proof/
evidence wiring remains pending; no S6 acceptance or S7 dispatch.
Summary unit now passes combined S0/S5/S6/label checks. Core phase/proof/evidence/
held-finalization and CLI rendering draft is ready for initial formatting and
targeted checks; source guards and independent review still pending.
Initial core workflow/candidate checks pass. A CLI test flag typo is corrected;
the added authority-source guards and adversarial cases are entering combined
validation. No S6 acceptance or later-stage dispatch.
Independent core review NEEDS REVISION on late recovery propagation, checked
candidate persistence, retained phase2 findings on stronger outcomes, analyzer
call-boundary handling and latest-invocation review rendering. ADR-049 direction
is acceptable; fix forward and re-review before full gates.
Source revision2930204 is independently APPROVED; all five findings and the
test syntax blocker are closed. Runtime/basic/full local/native validation
still gates S6 acceptance; no S7 dispatch.
Final basic checks atd3c3f40 PASS: CLI2.248s; full affected packages168.02s;
vet6.84s/build0.55s, normal pressure/no swap-outs. Publish the frozen reviewed
checkpoint for all39 local shards and exact-tip native CI. S6 still unaccepted.
Native CI41177819192 at7a913f6 PASS on all five jobs. Windows has no new
top-level failures versus accepted S5 (223 versus224 legacy failures); #17
remains open. Local full gate is past halfway and still running; acceptance waits.
Local full gate is now RESOURCE-BLOCKED at command36 on OS warning pressure:
35/42 commands and32/39 tests passed, all469 owned identities exited, no swap-outs.
Source/native approvals stand but S6 is not accepted. Request an authorized
full retry/extension or pause; no threshold waiver or S7 dispatch.
Operator selected an eight-hour extension and full old-Mac rerun: deadline
2026-10-31T18:08:53Z. Remote probe confirms normal pressure/load1.79 and exact
privateGo1.26.5. Fresh source/caches and unchanged full39-shard guards required;
no local Go overlap, partial reuse or scope expansion.
Native retry CI41187564992 atff306d6 PASS on all five jobs; Windows residuals
are all known. Full old-Mac gate continues (command9/42 at10:10 UTC), with no
partial reuse or guard changes. S6 acceptance remains pending.
The old-Mac full retry also stops on resources: command12/AQ,2227 new swap-out
pages,11/42 commands8/39 tests passed. Pressure stayed normal;747 owned identities
exited. Source/native approvals stand but S6 remains unaccepted. Request a
conservative runtime-memory-budget pilot or pause rather than blind retries.
Operator approved GOMEMLIMIT=3GiB pilot with all existing guards unchanged, then
a fresh full retry only after success. A separate explicit eight-hour extension
sets the deadline to2026-11-01T02:08:53Z. S6 remains unaccepted.
The3GiB AQ pilot PASSES (524.68s command,3.89GiB sampled owned peak, normal
pressure/zero swap-outs;73 owned identities gone). The authorized fresh full
old-Mac rerun will use that budget with all original safeguards and no reused
results. S6 acceptance still requires the complete gate.
Native CI41228600239 atb9d42f4 PASS; actual Windows residuals remain known.
The fresh3GiB old-Mac gate is still running (command11/42 at19:24 UTC).
No source changes, partial-result reuse or S6 acceptance yet.
That fresh 3GiB old-Mac gate is RESOURCE-STOPPED at command 28/42 (`internal/cli`
`^TestS7ARAbandonGateTableGuard$`): 27/42 commands and 24/39 tests passed with no
assertion failure; a 132,210-page swap-out burst coincided with an unrelated
Chrome launch while owned RSS stayed ~3GiB. Pressure stayed normal, 940 owned
identities exited, source/tag unchanged. The window expired 2026-11-01T02:08:53Z
and the stop was found after a session crash on 2026-11-02. S6 remains NOT
ACCEPTED; no S7 dispatch. An operator decision is required before any retry.
Operator then selected one fresh full old-Mac retry on an idle machine, all guards
unchanged, window 2026-11-02T22:28:21Z to 2026-11-03T10:28:21Z. The frozen
checkpoint is tracking-only; a further resource stop is preserved and asked, not retried.
That retry was launched 2026-11-03T00:32:56Z at pushed checkpoint ee96551 (native CI
passed there) after the operator approved quitting the resident Chrome; it is
RUNNING, not a result, and S6 remains NOT ACCEPTED.
**Result: that retry PASSED** at 2026-11-03T03:55:34Z (42/42 commands, 39/39 tests,
exact parity, zero swap-outs, all owned identities exited). S6 is ✅ ACCEPTED at
validated `ee96551`; ADR-049 accepted. S7 is not yet dispatched.
### GH #13 — ✅ S5 ACCEPTED — artifacts, identity and lifecycle — 2026-10-31

**Validated range**: `f9d5501f45e00365789eb24c53620a76513d52d5..c42fc65a376b136976d85f3352ca336a6d249a5b`.
Independent source/test/mirror approvals complete; ADR-048 Accepted.
Full gate passes8/8 checks,42/42 commands,39/39 uncached test shards and exact
CI parity. Runtime6,760.47s; peak owned RSS7.31GiB, normal pressure, no new
swap-outs,535 observed identities reconciled/zero survivors. Native CI41159960598
passes all five jobs; Windows'224 allowed failures match accepted S4 baselines
and do not close #17. Frozen source/asset/research/release surfaces unchanged.
Archive/push terminal S5 tracking before recording S6's fresh wave base.
**Durable close**: `62698be412fb7e9a3e723d2589d6091b8eae3e5f`, pushed;
terminal handoff archived verbatim and clean main equality verified.

The following preserves the S5 execution chronology.

New four-hour authorization: 2026-10-30 22:08:53 UTC through
2026-10-31 02:08:53 UTC. Finish S5 findings/finalization, review/full gates,
archive/push and clean main before S6. Continue within #13 only while
authorized; stop after #13 or at the deadline, and never start #9 in this run.
Unrelated migrations/coverage widening stay out of scope.
Operator subsequently approved eight additional hours: the effective deadline
is 2026-10-31 10:08:53 UTC / 03:08 PDT. Scope still ends with #13, before #9.
Fix-forward draft replaces caller-asserted preparation with the private S2
mint path and a continuous-lock finalizer, plus pending inventory/retry-safe
cleanup. Focused negative regressions are added; validation/review remain pending.
Focused S5/S2/root/authority regressions now pass. Complete fix-forward code
is frozen at `69b2f05` for retained independent review and full affected/vet/build;
no acceptance or push yet.
Independent review closes F4/F6/composition, but retains F3 for staged
unmodeled changes hidden by index-relative diff validation. Correct that
structural proof before full/native publication.
Final fix `7aac220` compares immutable materialized tree objects to bound
upstream, independent of candidate index staging/flags. Real tampering and
positive staging regressions pass; final independent review and broader checks
precede complete local/native gates.
F3 re-review confirms index independence but requires restoring applicable
conversion/filter refusal before materialization; ordinary Git clean filters
must not hide actual worktree changes. Other findings remain closed.
Conversion correction `0a378c6` reuses shared policy against the same seeded
private index before git add. Real old-code filter hiding/execution reproduced;
targeted checks and retained re-review are in progress. No gate waiver.
Conversion safety is independently closed; F3 still requires POSIX mode
fidelity when core.fileMode=false. Add explicit private mode observation and
the chmod regression before claiming complete structural proof.
Mode/symlink correction `b46129e` has actual chmod red-before and focused
green-after evidence, with private sparse/case shortcuts disabled. Final
independent review/basic checks precede the full gate; no acceptance yet.
Review requires one shared inspection/materialization policy: case-sensitive
add must not activate a filter hidden by case-insensitive check-attr. Unify the
private command options and add the ordered-rule/no-execution regression.
Shared-policy WIP `efe351f` is in retained review. Formatting was blocked by
continuous load above5; a fresh unchanged admission retry is active. The
operator-approved extension runs through 10:08:53 UTC, still #13 only.
Retained source review APPROVES `efe351f`, closing F3 and all remaining
authority/finalization findings. Runtime/basic and full local/native gates
still gate acceptance and clean-main closure.
Two consecutive 600s quiet-window attempts were blocked before formatting/
tests, with normal memory pressure but load1 continuously above5. Source
approval stands; runtime/full gates remain pending until admission is possible.
Admission has recovered under unchanged limits. Formatting passes and the
old ordered-filter bypass is reproduced; corrected broad validation is next.
Corrected full affected/vet/build now pass (171.84s/4.85s/0.52s), normal
pressure/no swap-outs. Publish the approved checkpoint for complete local/
native gates; S5 acceptance and S6 dispatch remain blocked until completion.
Native checkpoint `5fd2829` exposes a Windows-only test fixture compilation
failure; local full gate stopped for a coverage-preserving test fix.
User-authorized old-Mac offload is being checked with the same pinned
toolchain/resource/shard requirements, not substituted with weaker validation.
Remote pinned-toolchain fixture formatting, Windows test cross-compilation
and native candidate pilot now pass. Native Linux/macOS also expose the
dependent store-function inventory and whole-file schema guard; the AP observer
reports PIB-477 unsuccessful. Register only the exact S5 additions with negative
controls, preserving prior schema pins. Full replacement validation is pending.
Test-only correction is frozen for retained review and remote targeted checks:
exact three-helper inventory and exact summary normalization retain both old
schema digests; negative controls exercise each authorized addition.
Retained independent review APPROVES test-only checkpoint `2737264`; admitted
remote guard/scope checks and complete replacement gates remain pending.
Remote targeted correction now PASS: CLI14.751s/workflow6.876s, no formatter
delta. Publish the approved correction for complete39-shard old-Mac validation
and fresh exact-tip native CI; prior failed run is complete. S5 still unaccepted.
CI41156126648 at9637e2c passes both observers, but all native test platforms
expose the missing OperationCandidateSummary mirror in internal/intent.
Stop the obsolete remote gate and align only that existing schema mirror with
focused runtime/parity sensitivity checks; re-review precedes replacement gates.
Mirror correction `fca0b87` has real red-before evidence: old production accepts
all three malformed candidate shapes. Retained review and admitted full intent/
scope checks are in progress; no validation threshold or source pin is loosened.
Retained independent review APPROVES `fca0b87`; runtime/full gates still pending.
Remote mirror formatting/full intent (125.693s)/scope (7.484s) now PASS.
The local32GiB host has recovered to normal pressure/load4.25; prefer its
faster CPU for the fresh full gate subject to unchanged60s admission, keeping
the old Mac idle as fallback. No overlapping Go or validation waiver.
Fail-fast CI at84d524a detects the reviewed mirror-test change in PIB-391's
current-source freeze. Register its exact approved current hash via the existing
CurrentSHA256 field, retaining historical hash/history/freeze and all guard logic.
Local gate stopped before tests;32 sampled owned identities are gone.
Exact amendment676b9ba passes full PIB golden/provenance/history and intent
status/scope controls (26.792s/0.166s/0.207s). Historical source hash verified
unchanged; only the approved current-source amendment is pinned. Fresh full/
native gates next, with no S5 acceptance or S6 dispatch yet.
Native CI41159960598 atc42fc65 PASS on all five jobs. Actual Windows full-suite
output still has224 legacy top-level failures, all observed in accepted S4
runs41072987684/41058918380; no new top-level failure against those baselines,
and #17 remains open. Local full39-shard gate is still running; acceptance waits.

**Reviewed production checkpoint**: `efe351fa3386383d1d1daf48c8add447c204b273`.
**Validated main** is `c42fc65`, accepted after complete review/local/native
validation. All findings and dependent mirror/provenance corrections are closed.
ADR-048 Accepted. S6 dispatch waits only for durable S5 closure.

**S5 overnight chronology**:

**WAVE_BASE**: `f9d5501f45e00365789eb24c53620a76513d52d5`, restored S4 close.
Accepted S5 only: immutable pre-execution identity, strict metadata artifacts,
omitempty status pointer and locked callable lifecycle/preflight/rejection
primitives. No S6 phase/merge wiring, CLI or acceptance transaction.
All independent/local/native gates remain required; any work unfinished at
the 18:00 UTC autonomous deadline stays explicitly unaccepted.
New bounded implementer `bde5671e` owns code/focused checks, with a coherent
checkpoint requested by 16:00 UTC. Parent owns tracking; nine harness routing
controls pass. No S5 code validation or acceptance yet.
Draft `1e1dae6` now passes focused and full affected candidate/store/workflow
tests (124.51s). Fresh independent review and full gates remain required.
Fresh reviewer `7712b628` and parent-only remaining basic checks are active
against the frozen draft. No publication or S5 acceptance yet.
Review NEEDS REVISION: rooted I/O/reopen ownership, genuine execution/reuse
authority, recovery/coexistence composition, failure consistency, source-state
and strict identity/schema checks. Locked publication/pre-execution identity
composition is also missing. S5 remains local/unaccepted despite basic passes.
Same implementer owns bounded corrections with a 17:00 UTC checkpoint;
no competing local Go and no shortened review/full gates.
Restored-S4 closing-tip CI `41072987684` is green on all five jobs; S5's
own authority/lifecycle findings still block publication and acceptance.
Revision `108ed61` claims the findings fixed and adds real preparation/
publication/reuse paths; focused tests pass. Independent finding closure,
broader checks and full local/native gates remain pending.
Re-review still NEEDS REVISION: four findings close, but mutation capability,
namespace alias, cross-candidate reuse/preparation authority, failed-transition
consistency and finalization composition remain. Wrong-commit reopening and
overbroad worktree recovery scanning add blockers. Keep S5 unpublished.
Final bounded pass targets F1/F2/F10/F11 only, checkpoint due17:15 UTC.
Cross-candidate authority, interrupted transitions and composed finalization
remain explicitly open for later work; no acceptance or gate waiver.
Final bounded checkpoint `cd4192f` claims targeted fixes; focused/full
candidate-workflow tests pass. Final subset review and clean-clone basic
checks precede an explicit unaccepted handoff, not full-gate publication.
Final subset review closes F1/F10/F11; F2 still permits suffix-only registration
ownership. Parent addresses only that residual; authority/finalization findings
remain open and S5 stays unpublished.
Residual F2 correction `a0a747a` has real suffix-impostor red-before and
all-candidate green-after evidence. Final narrow review remains; no S5 approval.

### GH #13 — ✅ S4 conformance repair ACCEPTED; S4 acceptance restored — 2026-10-30

**Validated repair**: `c4f2f1e492a7197dc7d1d6ee8e3fd45a19d48ff8`.
**Range**: `78e501c5ef0985a79fca177a888d97eb956de4e6..c4f2f1e`.
Independent review explicitly approves typed helper boundaries and short
global windows at `5d52d39`; ADR-047 accepted. Fresh 8/8 gate, 42/42 commands,
39/39 tests and native CI `41058918380` all pass, including Windows CLW.
Runtime 5,922.25s; peak owned RSS 7.26 GiB, normal pressure/no swap-outs,
zero owned survivors. S5 eligible after restored closure is pushed.

**Repair chronology (prior acceptance/reopening preserved)**:

S4 acceptance is reopened after prerequisite inspection found Execute's bare
repoRoot forwarding and an execution-spanning required global lock handle,
contrary to PRD 6.9/6.13. Prior review/full gates passed but missed these
invariants; preserve their archive, do not call S5 ready.
Repair WAVE_BASE `78e501c5ef0985a79fca177a888d97eb956de4e6`.
Restore typed execution, feature-borrow lifetime and short global holds,
strengthen discriminating guards, then repeat independent/full/native gates.
The same bounded implementer owns correction/focused checks; parent holds
S5 and prepares a fresh unchanged gate harness (nine routing controls pass).
Draft `aa92ee1` fixes public signatures/global windows, but parent catches
three residual bare-root helpers. Finish typed propagation and helper-wide
negative guards before independent review.
Complete repair `5d52d39` propagates typed capabilities through every
execution helper; helper-wide guard is red on `aa92ee1` and green after.
Independent review and fresh full gates remain required.
Independent review now APPROVES `5d52d39` and ADR-047's direction, explicitly
checking typed helpers, feature borrowing, global windows and contention.
Formatting/affected checks pass; fresh full-local/native acceptance still gates S5.
Vet/build also pass; at 12:33 UTC publication waits for prior exact closing
CI `41051527581` rather than cancelling it. Fresh full gates are queued.
Prior CI has passed; published repair checkpoint `c4f2f1e` now runs a fresh
complete local gate and native CI `41058918380`. S4 acceptance is not yet restored.
Repair native CI now passes all five jobs and Windows CLW; 21/39 local tests
passed at 13:54 UTC. Await local completion before restoring acceptance.

### GH #13 — S4 prior acceptance (reopened above) — 2026-10-30

**Accepted checkpoint**: `ed7efb28c0016615b09363b627a22385448b8869`.
**Validated range**: `5d22acfc389d6cb264b994f87c00da31886f1171..ed7efb2`.
Independent review approves `1bc18c9` and all three corrections; ADR-046 is
accepted. Gate: 8/8 checks, 42/42 commands, 39/39 tests, exact parity.
Native CI `41039157086`: five jobs and actual Windows CLW pass.
Runtime 5,980.91s; peak owned RSS 7.38 GiB, normal pressure/no new swap-outs,
zero owned survivors. No S5 artifacts, phase wiring, acceptance or release.

**Completed S4 chronology**:

**WAVE_BASE**: `5d22acfc389d6cb264b994f87c00da31886f1171`, S3 durable close.
Accepted PRD S4 only: two-kind writer, all-or-nothing worktree execution,
structural/path/mode/marker checks, full-effect production reclassification
with stable tree/diff and total absorption accounting. Preserve the four-set
generation-scope guard and lock composition. No S5+ or release yet.
Independent review, admitted local 39-shard gate and native CI remain required
within the operator's 2026-10-30 18:00 UTC autonomy deadline.
Implementation is assigned to one bounded agent; parent owns tracking and
validation infrastructure only. Copied full-gate routing controls pass 9/9;
no S4 code validation or acceptance yet.
Draft `a9e3182` now passes admitted formatting and focused S4/S3/S0/source
checks. Independent review of code/proposed ADR-046 and full validation remain
pending; the draft does not constitute stage acceptance.
Fresh independent reviewer `c7fa235b` and parent-only serial basic validation
are active against the frozen draft; no second local Go workload.
Independent review returns NEEDS REVISION: second-pass non-present effects
must route to candidate-not-idempotent with detail, not the earlier
postcondition-failed branch. Narrow correction and re-review required.
Initial full affected/vet/build checks pass but do not close the semantic
finding. The same implementer owns correction plus admitted focused checks.
Bounded follow-up review also requires one-file-at-a-time expected-content
validation rather than retaining all modeled bodies. Candidate snapshot
binding is acceptable; ADR-046 remains Proposed until both fixes pass.
Predecessor closing-tip CI `41028948776` is now green on all five required
jobs. S4 remains local and unaccepted pending correction/re-review.
Corrections are frozen at `17f76d1`; actual Execute regression is red-before/
green-after, one-path lifetime and guard fixtures pass. Independent re-review
and corrected broader/full/native checks remain required.
Re-review APPROVES `17f76d1`, closing both findings; corrected affected
packages pass. Parent clarifies ROC-140 first-pass postcondition refusal
reachability before publication; full/native gates remain pending.
Supervisor confirms a phase gap: first-pass payload postconditions need an
independent production check before second-pass classification. Correct it
with actual corrupted-boundary and unrelated-content regressions; no new
alignment behavior or S5 scope.
ON-006 correction `1bc18c9` now passes real red-before/green-after payload,
unrelated-byte and shifted-offset fixtures. Final re-review/basic checks
precede full local/native validation.
Final re-review APPROVES `1bc18c9`, including ON-006; no open findings.
Final candidate/format/vet checks pass; full local/native gates remain required.
Final build passes too. Publish the reviewed S4 checkpoint for complete
39-shard/native validation; S5 remains undispatched.
Published `ed7efb28c0016615b09363b627a22385448b8869` now runs the full
local gate and native CI `41039157086`, with reviewed code unchanged.
Native CI passes all five jobs and actual Windows CLW cases; 20/39 local
test commands have passed at 11:07 UTC. S4 acceptance remains pending.

### GH #13 — ✅ S3 exact derivation and alignment ACCEPTED — 2026-10-30

**Accepted checkpoint**: `083d20fb4daad0f3bada71122ac09f890feda710`.
**Validated range**: `4702b10735681ca63145b67561f33d4612450e69..083d20f`.
Independent review approves `87bb62a` and ADR-045; the per-boundary scaling
finding is closed. Full local gate: 8/8 checks, 42/42 commands, 39/39 tests,
exact parity. Native CI `41016539598`: all five jobs and Windows CLW pass.
Runtime 6,957.40s; peak owned RSS 7.16 GiB, normal pressure, no new swap-outs,
zero owned survivors. No candidate executor, persisted schema or phase wiring.

**Completed S3 chronology**:

**WAVE_BASE**: `4702b10735681ca63145b67561f33d4612450e69`.
The operator authorizes autonomous sequential advancement for approximately
twelve hours, through 2026-10-30 18:00 UTC, with the same independent review,
39-shard/native and resource gates. Decisions are recorded in
`docs/supervisor/OVERNIGHT-2026-10-29.md`; ADR-045 proposes the ephemeral
snapshot/planner boundary without changing the accepted algorithm.

S3 only: strict insertion runs, exact records/base boundaries/postimage proof,
ordered A1-A8, literal L1-L3, all-optimal F/G unanimity, immutable-snapshot
three-state classification and both motivating fixtures. No S4+ until this
stage closes durably. S2 closing-tip CI `41010587650` passes all five jobs.
Initial review identified excessive per-boundary grid rescans; `87bb62a`
uses one optimal-pair pass and existing matrix boundary columns, without a
new limit. Exhaustive oracle, L3-ceiling dense-boundary fixture and negative
controls pass; independent re-review APPROVES code and ADR-045, closing the
scaling finding. Corrected formatting/affected/vet/build and nine routing
controls pass. Publish a code-approved checkpoint for full/native validation;
the canonical APPROVED field denotes review approval, not S3 acceptance.
Published checkpoint `083d20fb4daad0f3bada71122ac09f890feda710` is running
the complete local gate and native CI `41016539598`; reviewed code is unchanged.
Native CI now passes all five required jobs and Windows CLW-001..005;
20/39 local test commands have passed at 07:56 UTC. Full-gate acceptance is pending.

### GH #13 — ✅ S2 eligibility ACCEPTED — 2026-10-29

**Accepted checkpoint**: `8d3b9ef196b597695595076e4a55f086836b8b04`.
**Validated range**: `bd95a237cbf5b5894f21c19c27bb1d628808db8f..8d3b9ef`.
Production and narrow inventory/schema corrections are independently approved.
Native CI `41000838573` passes all five required jobs and actual Windows CLW
rows. The full local gate passes 8/8 checks, 42/42 top-level commands and
39/39 uncached tests, with exact parity.

S2 provides default-off repository eligibility, the applied/blocked preflight,
ordered paired C/E E1-E15 recomputation, strict decoder reuse, canonical E
identity, bounded offline reference reconstruction and upstream-object checks.
No reconcile/CLI wiring, candidate execution or later schema/lifecycle work.
Full run: about 101 minutes, 6.89 GiB peak owned RSS, normal pressure and zero
new swap-outs. Owned cleanup is complete; v0.17.0 remains unchanged.
Complete chronology is archived in `docs/handoff/HISTORY.md`. S3 is not assigned.

**Completed S2 chronology**:

**WAVE_BASE**: `bd95a237cbf5b5894f21c19c27bb1d628808db8f`.
The operator assigns accepted PRD section 8 S2 after S1 closure. Clean HEAD
equals origin/main, no stashes, one main worktree. S1 closing-tip CI
`40987744660` is still running; defer new pushes until it finishes.

Scope: permitted-state preflight, paired C/E E1-E15 fixed first-match
recomputation, existing strict decoders, offline tree reconstruction and
`operation_candidate_enabled` default false. Preserve S0/S1 behavior and
the accepted 39-shard resource protocol. No S3+, candidate execution,
phase wiring, release or deferred research dispatch.
The S2 draft uses existing strict decoders and pure coverage helpers in a
closed ordered evaluator, adds typed-root offline reconstruction, and preserves
existing producer environments and gate-off config bytes. Focused admitted
validation is next; no S2 result or approval is claimed.
Initial `d5f921e` focused controls pass. Follow-up `2c462a3` additionally
refuses missing affected upstream objects/tag IDs and scrubs case-insensitive
Git routing keys; all three regressions fail on the prior draft. Freeze the
correction for broader validation and independent review, not acceptance.
Independent review of `2c462a3` is APPROVED with no significant issues.
Broader local checks and full 39-command/native validation still gate S2 acceptance.
The affected-package command exposes three dependent source-inventory updates:
the reference helper file, relocated normalizer owner and readonly consumer
registration. Correct those exact test registrations with negative controls;
production code stays unchanged and no pure-core exemption is granted.
Independent narrow review approves the test-only correction at `b189770`.
The original production approval stands; full local/native validation remains.
Corrected full affected-package tests, vet and build now pass without resource
stops or new swap-outs. Prepare exact-checkpoint native CI and the complete
39-command local gate; S2 is not accepted yet.
Reviewed validation checkpoint `1b2f706` is published. Native CI `40997153846`
and the full admitted local gate are running at that exact SHA, with S2
WAVE_BASE `bd95a23`. Only the first five mechanical checks are confirmed;
no S2 acceptance or S3 dispatch.
The full CI attempt fails on PIB-477's pre-S2 Config schema pin; AP observers
fail on the same target. Stop the local attempt, preserve its partial evidence,
and register only the approved default-off boolean field with exact-delta
negative controls. Production code remains unchanged; no S2 acceptance.
The exact schema correction at `a5af08e` passes its sensitivity controls and
independent narrow review. PIB-477/AP-observer execution and fresh complete
local/native validation remain required.
PIB-477 and its AP observer now pass after fresh admission (6.76s/134.46s),
with normal pressure and zero new swap-outs. Prepare a new reviewed checkpoint
and complete local/native retry; prior interrupted shards do not count.
Reviewed retry checkpoint `8d3b9ef` is published. Native CI `41000838573` and
the fresh full local 39-shard gate are running; first five mechanical checks
pass. S2 remains unaccepted until both complete.
Native retry `41000838573` now passes all five required jobs and actual
Windows CLW rows. Its watcher encountered a transport error after the run;
the completed success is verified independently. Local gate: 21/39 tests
passed and still active; S2 is not closed yet.

### GH #13 — ✅ S1 typed roots, locks and Git primitives ACCEPTED — 2026-10-29

**Accepted checkpoint**: `24be224e46cb0569de3488bf466467e9c252fd8b`.
**Validated range**: `5120dc9395769fe8148b61836e546729b66cb4dc..24be224`.
S1 and its test-only memory maintenance are complete: independent reviews
approved the code, all six pilots pass, native CI `40975085201` passes all
five required jobs, and the full local gate passes 8/8 checks with all 39
test commands (42 top-level commands). Actual Windows CLW rows pass.

The adopted partition preserves all coverage with fresh serial processes.
The full gate completes in about 105 minutes at 6.99 GiB peak sampled owned
RSS, versus the previous 10.37 GiB full-run peak. Pressure stays normal,
no new swap-outs occur, and no owned processes survive cleanup. The smaller
pilots are not a whole-suite memory ceiling. Safeguards and v0.17.0 remain
unchanged. Full chronology is archived in `docs/handoff/HISTORY.md`.
S2 and upstream Git-strategy research remain undispatched.

**Completed validation-maintenance chronology**: the operator authorizes finer serial
sharding and measurement from clean `56311c4` (tracking-tip CI `40927388746`
passes). Split the broad S6/S7/AVP families without losing non-CLI tests,
separate AR revisions 16-18, and bound flat purge-fixture memo lifetimes.
Keep all assertions, golden bytes, native blocking rows and pressure policy.
Update CI/local/profiler coverage guards together; no S1 acceptance or S2.
Draft `31fd46e` passes profiler and selected S0/CLI parity/lifecycle controls.
Independent review and admitted per-process memory pilots are next; the
39-command partition is not yet a full-gate success or published acceptance.
Independent static review of `31fd46e` is APPROVED; the six freshly admitted
memory pilots and eventual complete/native validation remain outstanding.
First pilot passes: purge guard sampled RSS 9.08→1.55 GiB (~83% lower),
with command time 78.62→186.00s across the recorded runs. Observer measurement
then stops on new system swap-outs at 1.52 GiB sampled owned RSS; the remaining
four pilots do not start. No owned survivors remain. Retain the guards and
wait for stable headroom; the 39-shard proposal is not yet fully validated.
The operator requests resumption after freeing resources. The five remaining
pilots restart behind fresh continuous 60-second admission, serial and
fail-fast, at unchanged reviewed `31fd46e`; no acceptance is implied.
All six pilots now pass: purge/observer peak 1.55/1.74 GiB, AR16/17/18
0.47/1.10/1.11 GiB, new catch-all 1.43 GiB (sampled combined RSS).
Executions remain at normal pressure with zero new swap-outs; owned cleanup
is verified. Prepare full 39-command/native validation of the unchanged
reviewed proposal. Extracted families still need full execution; S1 is not accepted.
Validation checkpoint `24be224` is published; native CI `40975085201` and
the full 39-shard admitted local gate are running. The gate's first five
mechanical checks pass. No full result or S1 acceptance is claimed yet.
Native CI `40975085201` at `24be224` passes all five required jobs and the
actual Windows CLW rows. The local gate has passed 18/39 test commands,
including all fifteen extracted families, and remains active; S1 is not closed.

**WAVE_BASE**: `5120dc9395769fe8148b61836e546729b66cb4dc`.
**Original S1 scope and completed implementation chronology**:
The operator selected S1 after deferring the new Git-strategy investigation
to the research backlog. Intake and decision records are pushed; S0 stays
accepted and its golden/runtime contracts remain frozen.

Implement accepted PRD §8 S1 only: the two typed-root constructors, offline
Git/tree primitives, isolated candidate worktrees and portable nonblocking
locks with filesystem refusal and required native-platform tests. Transition
the S0 stage guard explicitly and narrowly; no candidate eligibility, alignment,
schemas, phase/CLI wiring, public-contract or dependency changes. No S2 dispatch.
One bounded implementation context is active (`roc-s1-implementation`, explicitly
requested OpenAI `gpt-5.3-codex`); implementation and validation results are not
yet claimed. Tracking/review coordination remains with the parent.
The first implementation returns focused checks/build/cross-compilation passes,
but parent review requires revisions to held-root/cleanup identity, Git
environment isolation, lock path/runtime tests, capture/source guards and
uncommitted candidate-tree hashing. S1 remains in progress, not accepted.
The revised implementation now passes focused tests/vet/build/cross-compilation;
independent review and existing S0/CI integration checks are next. Native Windows
runtime and complete local/native gates remain unverified.
Independent review of `f5df785` returns NEEDS REVISION: create/prune lock
ownership conflicts with outer transaction holds, prune cleanup is incomplete,
tree-hash environment hardening differs, and source guards miss alternate
entrypoints. Resolve an explicit lock-capability/API clarification before
another implementation revision; S1 is not accepted or pushed.
The operator authorizes a narrow amendment:
[ADR-044](adrs/ADR-044-candidate-caller-held-lock-capabilities.md)
adds explicit borrowed feature/global lock handles to create/prune while the
caller preserves the transaction hold. Independent proposal review is APPROVED;
ADR-044 is accepted and its narrow PRD/ADR clauses are updated, preserving all
nine parity blocks and matrix row identities. Implementation of the amendment
and remaining review corrections is next; no broader design is reopened.
After implementation-agent network failure, the parent recovered surviving
edits directly. Local checkpoint `9198c0a` passes clean-checkout focused S0/S1
and CI integration. A final shared-state fix must ensure copied lock handles
cannot release a borrowed descriptor; frozen code review, affected-package/
native/full validation remain outstanding. No S1 publication or acceptance.
The copy-lifetime regression fails on the old code and the fix is frozen at
`f6bae35`. Formatting and all four affected primitive/workflow packages pass.
Independent review and remaining validation are active; S1 stays in flight.
Review of `f6bae35` closes lifetime/cleanup/guard findings but retains one
medium inherited `GIT_CONFIG_PARAMETERS` gap. Local CLI/race/vet/build/Windows
cross-compilation pass; parent corrects the missing scrub before code approval.
Correction `3054b84` passes formatting, candidate/gitutil and S0/CLI integration.
Both expanded subprocess guards fail against the pre-fix helper. Independent
closure of that one residual finding is pending.
Residual review at `3054b84` is APPROVED, with all prior code findings already
closed. Updated vet/build pass. Publish for native CI and run the full admitted
local gate; S1 remains in flight until both validation paths finish.
Validation checkpoint `ddc59b7` is published. Native CI `40917207659` and the
isolated full local gate are running; only mechanical checks 1-5 have been
confirmed so far. Do not infer S1 acceptance or dispatch S2.
The local gate passes checks 1-7 but is resource-blocked during the first test
shard by warning OS memory pressure (zero new swap-outs, zero owned survivors,
no reported assertion failure). All five required native Windows CLW rows
pass; the rest of CI continues. More runtime headroom and a complete local
retry are required; retain guards and failed-run evidence.
Native CI `40917207659` at `ddc59b7` is now SUCCESS: all five required jobs
pass with no failed steps. Only the resource-blocked full local gate remains
before S1 acceptance. No S2 dispatch or guard relaxation.

### GH #13 — ✅ S0 frozen baseline ACCEPTED — 2026-10-22

**WAVE_BASE**: `bbb7a4310b2ebea095890a284997fbbb42535bc7`.
**Validated range**: `bbb7a43..bdfe3b1`; measured/reviewed maintenance fix `4e56e85`.
**Terminal accepted range**:
`bbb7a4310b2ebea095890a284997fbbb42535bc7..d7460945159b66dca2ed9fa43720965029cf3317`.
This closing tracking record identifies archival acceptance; no next slice
is dispatched.
Independent OpenAI review approves S0 and the explicit twelve-line test-only
cache exception, with all findings closed. The complete local gate passes
8/8 without warnings, including all 22 test commands; native CI `39728657049`
passes all five required jobs at exact checkpoint `bdfe3b1`.

The six-loop fix preserves all 85 assertions and exact golden/production bytes.
Its isolated group peaks at 1.34 GiB; inside the full run it peaks at about
1.32 GiB and takes 317.64s. The whole suite still peaks near 10.37 GiB in a
different command. The RAM/recomputation tradeoff, previous failed attempts
and complete evidence are retained in HISTORY/LOG. All local samples remain
normal-pressure with no new swap-outs; owned cleanup is complete.
No production replay feature, release/tag or S1 dispatch.

<details>
<summary>Historical S0 dispatch, resource stops and authorized fix — superseded by acceptance above</summary>

The operator authorizes S0 against accepted ADR-037/ADR-043/PRD rev-7.
Latest closing-tip native CI `38170635445` is green and the baseline is clean.
Freeze current phase/session/evidence/confirmation/summary/CLI/legacy behavior,
plus both adjacent-argument candidate expectations, with mutation-sensitive
guards. No production edit, candidate runtime surface or S1 dispatch precedes
S0 acceptance.
Thirteen runtime goldens, existing CLI/summary behavior and both candidate
expectation fixtures now pass ordinary comparison and sensitivity checks,
including two fresh repetitions. Production code remains untouched; review,
affected packages and full validation remain before S0 acceptance.
Frozen checkpoint `7d7febd` is submitted for bounded OpenAI review while the
implementation agent runs broader admitted validation. S1 remains undispatched.
Review returns NEEDS REVISION on capture-scope precision and phase-2 input
cohort assertions. Workflow/store packages, vet and build pass; correct the
two test-only findings before final validation/acceptance.
Both corrections pass the two-repeat S0 suite without changing any golden
or production bytes; follow-up review at `cb96eb5` is APPROVED with no notes.
Updated vet/build pass. Full mechanical/native validation remain before S0
acceptance; S1 is not dispatched.
The full gate at `e8a154b` passes checks 1-7 and 4/22 test commands, then stops
on warning OS pressure during AR rev-21/23/24. No assertion failure or swapping
is reported; owned cleanup is verified. More runtime headroom is needed before
a complete local retry. Native `38189486586` now passes all five required jobs.
The operator authorizes verified idle Docker shutdown and a fresh full local
retry at unchanged `e8a154b`; safeguards and prior evidence remain intact.
Docker is stopped, but the fresh retry again stops at warning pressure in
AR rev-21/23/24 after checks 1-7 and 4/22 test commands pass. No assertion
failure or swapping; owned cleanup is verified. Native CI remains green.
Identical full retries are paused pending a bounded heavy-shard investigation
or further host-resource reduction. S0 is not accepted; S1 remains undispatched.
The operator now approves read-only investigation and one isolated monitored
probe if needed. Six roots/85 fixtures retain unscoped analyzer memos; the same
group was already about 9.59-10.20 GiB in prior passing runs, with unchanged
analyzer/cache source. No implementation or canonical-shard change is authorized.
The one isolated probe now also stops on warning pressure after five roots/
83 of 85 leaf fixtures pass, with peak RSS about 10.08 GiB and zero swap.
This excludes preceding full-suite execution as a necessary trigger and is
consistent with cross-fixture cache retention; no per-cache heap attribution
is claimed. A separately authorized bounded test-only memo-lifetime fix is
recommended before further full retries. S0 stays blocked, S1 undispatched.
**2026-10-21 authorized maintenance**: from clean/native-green `89e481c`,
reuse the existing four-fixture memo scope in exactly the six rev-21/23/24
roots/callbacks, preserving all 85 assertions, immutable/import state and
canonical grouping/timeouts. S0's exception validates exactly those twelve
insertions, not arbitrary edits to the old test file. Focused measurements,
independent review and full gates remain required; no production or S1 work.
The twelve scope registrations and exact-delta exception are implemented;
every other analyzer-test byte remains pinned. Formatting and focused S0/
existing cache controls pass. Exact-group measurement and independent review
are next; no memory improvement or full acceptance is claimed yet.
Independent follow-up review of `89e481c..4e56e85` is APPROVED with no
findings. The exact-group measurement remains active before full validation.
The exact-group measurement now passes all six roots/85 leaves at `4e56e85`,
with 1.34 GiB sampled peak RSS (old interrupted probe: 10.08 GiB), normal
pressure and no new swap-outs. Historical occupied swap remains unchanged.
Package time is 317.009s; this is a memory/recomputation tradeoff. Vet/build
pass; full S0 mechanical/native validation is next.
The complete gate is now running at pushed `bdfe3b1` with checks 1-6 passed,
fresh caches, capture disabled and unchanged safeguards. Exact-checkpoint
native CI is `39728657049`; full acceptance still awaits both results.

#13's local validation policy is explicitly recorded in CURRENT: sixty seconds
of normal pressure/no new swap-outs/load<=5, external Go allowed, own work
serial, runtime pressure/swap/telemetry stops. No percentage cutoff or global
Go veto; no extra-swap allowance. The policy applies to the current 32 GiB Mac,
not an unproven older-host workload or a change to hosted-CI commands.

</details>

### Before GH #13 — ✅ Linux canonical-reapply correction ACCEPTED — 2026-10-11

**WAVE_BASE**: `c4923185ba6fe01b4558b138e41f30fab0015762`.
**Validated range**: `c492318..608714b`; production correction `25cbf74`.
**Terminal accepted range**:
`c4923185ba6fe01b4558b138e41f30fab0015762..d55183c5b2d2d5755a84f609dc33615796c4e806`.
This closing tracking record identifies the archival acceptance checkpoint;
no next task is dispatched.
The full local gate passes 8/8 with all 22 test commands, and exact-checkpoint
native CI `38164854684` passes all five required jobs. The original failure
and deterministic guards reproduce before the fix and pass 1000 repetitions
afterward. Direct bounded review has no findings; no separate-agent review
is claimed. Closing edits are tracking/report-only.

The private diff copy now preserves the effective index timestamp, retaining
Git's same-stat content checks without touching the real index or weakening
canonical materialization. CHANGELOG and all validators/partition/timeouts
remain unchanged. Evidence and failed attempts are retained in the
`linux-reapply-index-timestamp.json` case study and HISTORY. No permanent
admission-policy adoption, #13 dispatch or release/tag.

<details>
<summary>Historical reproduction and retry record — superseded by acceptance above</summary>

The operator authorizes a bounded reproduction and correction of
`TestRGAS5CLIUsesCapturedRecipeAndBypassesCanonicalReapply`, which fails the
Ubuntu job in native run `38118826831` with no source diff against the
committed unapplied baseline. The prior `12617b1` acceptance remains historical;
the later tracking-only tip failed despite unchanged production/test source.
Establish root cause, preserve assertions and restore Linux validation before
#13. A Git-only reproducer now confirms a copied-index timestamp mechanism;
native Linux/Go now reproduces both deterministic guards and the original CLI
failure on unchanged production code. Correction `25cbf74` preserves the copied
index's original timestamp and passes formatting, 1000 repetitions of the new
guards/original CLI test, full gitutil/workflow, selected CLI consumers, vet
and build on Linux. Direct bounded review has no findings. Full mechanical
and native CI results remain before acceptance.
The full gate at `d49e808` passes checks 1-7 then stops on the introduced
Unreleased heading, which existing assets parity rejects beside v0.17.0.
The first command's CLI/gitutil/workflow packages pass, but 0/22 test commands
complete successfully. Restore the changelog without changing the validator,
check assets, then retry full validation. The changelog is now byte-identical
to the wave base and all assets tests pass (2.458s). Native `38162560118`
is complete with the same changelog-only failures; both observer jobs pass.
Publish the corrected checkpoint and run a full fresh gate/native retry,
preserving the first attempt and unchanged production/tests.
The corrected retry passes 8/8 at pushed `608714b`, with all 22 test commands,
normal pressure/zero swap and complete safety-window replay. Native CI
`38164854684` has four required jobs passed; its final macOS test job remains
active. Terminal acceptance/publication awaits that result.
The operator approves isolated Docker
startup and a pressure-based exception for this fix only. No further broad
memory optimization, permanent admission-policy adoption or #13 implementation
is included in this task.

</details>

### Before GH #13 — ✅ maintenance ACCEPTED — 2026-10-11

**WAVE_BASE**: `d3454edb72c37bacae9159481cc2e6cd69559459`.
**Independently reviewed range**: `d3454ed..501175b`; OpenAI `gpt-5.4`, no findings.
**Validated range**: `d3454ed..12617b1`; all eight local gate checks and all five
required native CI jobs pass at the exact checkpoint. The complete calibration
handoff and terminal acceptance are archived in HISTORY. Closing changes are
tracking/report-only, with no reviewed-source or protected-contract drift.
**Terminal accepted range**:
`d3454edb72c37bacae9159481cc2e6cd69559459..4910022784c11944528f50238df60c8b2d9cba09`.
This final tracking follow-through records the archival acceptance checkpoint
and completes the closing publication; no next implementation task is dispatched.

The real capture fixture is deterministic, and four-fixture analyzer memo scopes
reduce measured rev-19/rev-20 RSS by 83-84% while increasing recomputation
(observed runtime 2.4-2.5x; allocation volume 2.8-2.9x). Existing assertion
coverage, CI shard partition/timeouts and immutable baseline/import data remain.
Native CI `38114748869` is green at exact checkpoint `12617b1`.
The final gate uses the approved current-Mac normal-pressure/no-new-swap/load<=5
minute with external Go allowed and own work serial. The gate passes 8/8 at
pushed `12617b1`, including all 22 unchanged test commands, with normal pressure,
zero swapping and about 9.80 GiB peak sampled owned RSS across 66 minutes.
All 25 top-level admission/runtime windows are replayed; no owned processes
remain. Final report: `maintenance-final-gate.json` in the resource case study.
No full old-Mac pass, permanent default change, new release/tag or GH #13
implementation is claimed or dispatched.

<details>
<summary>Historical calibration record — superseded by the live closure above</summary>

The operator requests an **instrumented baseline only**, before selecting any
relaxed threshold. Frozen source is `d3454ed`; the prior wave stays accepted.
The old 80%-free/load1 <=5/no-Go/60-second rule was not derived from recorded
runtime peaks. Prior evidence covers admission and test outcomes, not continuous
memory/pressure/process profiles. No threshold is changed by this investigation.

Read-only older-host inspection found 16 GiB/four physical cores, an older
checkout with untracked research, and a different Go version. Isolate the
baseline and match the toolchain before measuring; preserve that checkout.
Record stage-level execution data and distinguish an admission block from a test
failure. GH #13 runtime work remains paused pending this separate investigation.
The operator approved isolated source/toolchain setup; exact `d3454ed` plus
checksum-verified Go 1.26.5 is ready. Eight non-Go profiler controls and both
host telemetry smokes pass. The unchanged-threshold baseline exhausted its
600-second admission budget before formatting: 288 samples, 76-80% admission
metric, load1 2.60-17.39, normal OS pressure, zero swap and zero Go tools.
All conditions never overlapped at 80%; a hypothetical 75% rule would yield
189 seconds of admission on that trace. This is not a relaxed run or measured
test headroom. Raw evidence is retained on both hosts and a durable aggregate is
in `docs/state-of-the-art/case-studies/validation-resources-2026-10/older-mac-admission.json`.
The operator subsequently authorized a bounded 75% pilot plus process-level
CPU/memory attribution. Cap the workload at 30 minutes, retain other admission
conditions, and exercise formatting/vet/build plus existing AR rev-11..15 and AP
observer shards. Keep process inventories local; no background service changes,
full-suite claim, permanent threshold adoption or GH #13 implementation.
The extended profiler's fifteen non-Go controls pass, including bounded
cross-process-group cleanup and interval CPU attribution. A private pre-pilot
snapshot is retained on both hosts; the five-stage 75% pilot is now dispatched
against unchanged `d3454ed`/Go 1.26.5 with a 30-minute budget.
**Result**: four stages passed; the AP observer timed out, so the pilot failed.
Across 510 samples pressure stayed normal and swap stayed zero; maximum sampled
owned RSS sum was about 1.72 GiB with up to six owned Go tools. Admission at
78-79% and execution at 77-79% do not validate the exact 75% boundary.
The timeout's cause remains unresolved. Aggregate evidence is in
`older-mac-75-pilot.json` beside the first report; process inventories stay local.
No automatic retry, permanent policy adoption, timeout changes or GH #13 work.
**Authorized follow-up**: the operator requests the recommended unchanged AP-only
repeat under quieter conditions, bounded to 30 minutes with the same 75%
experimental admission. Preserve nested stdout diagnostics, source/assertions
and original test budgets; copy prior caches and explicitly record that difference.
Native CI `37884132310` is green; the earlier failed pilot remains recorded.
Eighteen non-Go profiler controls pass; AP-only replay is dispatched with copied
prior caches and a private byte-preserving nested-output tee. Source, selectors
and timeouts remain unchanged. No follow-up success is claimed until it finishes.
The quieter AP follow-up reproduced the same timeout with normal pressure and
zero swap. Its PATH-only diagnostic tee was bypassed by Go's GOROOT/bin prepend;
this limitation is recorded explicitly. Nineteen non-Go controls now cover a
corrected `-exec` transport bootstrap and fail-closed capture verification.
Finish the diagnostic objective with a 900-second corrected attempt; combined
admission/execution budgets stay below the originally bounded 30 minutes.
No assertion/timeout change or permanent threshold decision.
**Diagnosis obtained**: corrected nested capture exposes PIB-461's unstable-
artifact race fixture failing before the timeout. PIB-464 later invokes the same
fixture via shared baseline initialization; the timeout stack is in real archive
redaction while its writer runs. Normal pressure/zero swap persist at 76%.
The blocker is now a concrete fixture-reliability task, not a reason to raise
timeouts or disable redaction. Both diagnostic attempts together used about
20.7 minutes, within the original 30-minute workload allowance. Evidence:
`older-mac-ap-diagnosis.json` beside prior aggregates. No further runs scheduled;
a bounded correction preserving boundary assertions must be assigned separately.
**Correction assigned (2026-10-09)**: the operator authorizes deterministic
capture-boundary mutation, real refusal/no-write assertions and mutation-sensitive
controls, followed by AP with unchanged budgets. Use the existing inert internal
hook pattern; no fabricated refusal, redaction change or permanent 75% policy.
The first targeted run caught double injection across preflight/authoritative
reads. The fixture now arms only after real authority acquisition for mutating
prepare, while dry-run uses its first capture; exact-one-mutation assertions stay.
Corrected `ba15a05` passes local formatting, focused CLI tests including compiled
negative controls, vet and build under fresh 80% admission. Dispatch the full
local partition and, separately, older-Mac AP at experimental 75% with unchanged
test budgets. Both results remain pending; no permanent policy change.
**Older-Mac AP PASS** at `ba15a05`: 296.176s nested CLI, all captured rows pass,
including PIB-461/464/469. Existing timeout/assertion contracts are unchanged.
Normal pressure/zero swap persisted at 77%; source-equivalent `c360dc9` full
local partition remains running. Record `older-mac-fixture-ap-pass.json`;
this is not full-wave acceptance or permanent admission-policy approval.
Full local shard 1 subsequently failed AQ's unresolved-call guard for the new
hook. Extend its existing nil-in-production proof, not just its allowlist, with
assignment/escape/initializer/signature rejection controls; then rerun. This
larger workload peaked near 8.37 GiB sampled RSS on the current 32 GiB Mac,
so the AP-only figure is not a full-suite resource estimate.
AQ guard correction `6984043` is implemented, but its targeted rerun was blocked
before formatting by 600 seconds at 77-78% admission metric (load within limit,
no Go tools). Do not claim validation or relax the original local 80% policy
without operator authorization. No automatic retry; full acceptance remains open.
**Current-Mac focused experiment authorized**: the operator approved a bounded
75% run of fixture/AP/AQ controls, formatting, vet and build on the 32 GiB Mac.
All other admission conditions and test timeouts stay unchanged; no full-suite
or permanent policy change. Preflight now reports 86%, so results must distinguish
code validation from evidence that lower-threshold admission was necessary.
Prior native run `37892216801` is complete; latest-source validation is pending.
**Focused PASS at `611522c`**: latest fixture/AP/AQ guards and real negative
controls, formatting, vet and build pass. Measurements stayed at 84-87% with
normal pressure/zero swap; peak sampled owned RSS sum was about 2.93 GiB.
This validates the correction but not below-80% admission. Publish the current
commits for native CI; full local partition remains outstanding and is not
automatically dispatched by this bounded experiment.
**Fixed-source native CI PASS**: run `37955807665` at `d91c204` completes
SUCCESS. The operator requested a below-80% focused comparison; current-Mac
preflight is now 79%, so the identical bounded workload is dispatched with
preserved prior evidence. No full local suite or permanent policy change.
**Repeat PASS at `299841d`**: test command 107.32s, normal pressure/zero swap,
peak sampled RSS sum about 2.92 GiB. Actual test admission rose to 80-81%, while
execution reached 79%; only later vet/build windows needed the lower admission
predicate within their recorded windows. No exact-75% or full-suite conclusion.
The complete local partition and independent acceptance review remain pending.
**Full monitored partition authorized**: run all twenty-two unchanged commands
on the current Mac under original 80%/load<=5/no-Go/60-second admission, stopping
at the first failure or 600-second admission timeout. Preflight is 78%, so no
test may start until it qualifies. Preserve measurements at
`current-mac-full-partition-20261009`; no full-suite 75% policy is assumed.
**Result**: first broad command PASS (including corrected AQ checks), then
second-command admission times out at 63-71%. No test fails, but only 1/22
commands execute. Normal pressure/zero swap persist; current-host peak sampled
owned RSS sum is about 9.22 GiB. Even 75% would reject the recorded next-command
window. Stop pending an explicit resource/admission decision; preserve all data.
**Two-host policy experiment authorized**: one complete run on each Mac under
normal-pressure/no-new-swap-out admission, preserving load/no-Go/60-second and
serial safeguards. Percentage becomes diagnostic only for these runs; warning/
critical pressure or new swapping stops the owned workload. Match source and
Go 1.26.5 with fresh isolated caches. Default policy, tests and timeouts stay
unchanged; no automatic retries or GH #13 work.
Thirty non-Go controls now verify the opt-in pressure policy, including failure
on missing telemetry, runtime warnings/swap-outs and monitoring gaps, with
owned-process-only cleanup. Prepare identical frozen checkouts and fresh caches
for the two authorized full runs; no passing workload result is claimed yet.
Both hosts pass controls and real non-Go monitoring smokes on matched source
`2cba068`/Go 1.26.5. The two full pressure-policy partitions are dispatched
independently, each with fresh caches and unchanged commands. Current-host
competing Go work must clear admission; no process is terminated to make room.
Results remain pending.
**Older-host result**: safety stop on new swap-outs during command 1, with about
6.69 GiB sampled owned RSS and 683.25 MiB swap used; pressure color stayed normal.
Cleanup and mirrored evidence are verified. This is 0/22 completed commands,
not an assertion failure or full pass. No automatic retry. Current 32 GiB run
continues independently; last inspection found four commands passed. Preserve
`pressure-older-full-resource-stop.json` and await the other result.
**Two-host comparison complete**: current host passed 10/22 commands with normal
pressure/zero swapping, then command-11 admission timed out due to other Go
activity (longest quiet interval 49.930s). Peak sampled owned RSS reached about
11.06 GiB in AR rev-19/20. Older host stopped on swapping in command 1.
The memory percentage is not the current-host blocker. Both runs are terminal;
preserve `pressure-two-host-comparison.json`. Full local acceptance still needs
a separately coordinated validation window and review; no automatic retries,
quiet-minute relaxation or permanent policy adoption.
**External-Go trial authorized**: allow other Go sessions for one current-Mac
pressure-policy partition, while preserving the 60-second pressure/swap/load
window, runtime safeguards, serial own workload, isolated source/caches and
unchanged test timeouts. Implement an explicit flag and negative controls;
strict defaults stay intact and no older-Mac retry is included.
Thirty-five non-Go controls pass, including opt-in-only concurrency and unchanged
prelaunch/runtime safety. Prepare the fresh isolated current-host experiment;
no Go/test source, shard selector or package timeout was changed.
The single concurrency-aware current-Mac run is dispatched on frozen `4e6de31`,
Go 1.26.5 and fresh caches. Other Go activity is observed rather than vetoed;
normal pressure, no new swap-outs and load<=5 still need a full minute.
A real prelaunch probe refused load1 5.42; no safeguard was relaxed to proceed.
**Full partition PASS at `4e6de31`**: all twenty-two original commands pass with
external Go allowed and pressure/swap/load safeguards unchanged. The roughly
62-minute run has normal pressure/zero swapping throughout 1875 samples, peak
sampled owned RSS about 11.17 GiB, and real concurrent Go activity (up to nine
external tools). Evidence: `pressure-concurrent-full-pass.json`. No automatic
new run or permanent policy change. Independent review, final wave closure and
latest hosted macOS completion remain; the older full-run swap stop stays recorded.
**CI green and bounded old-host probe authorized**: `38013960284` completes
SUCCESS on `075eccf`. The operator permits the first broad command on the older
Mac with normal pressure, <=2 GiB additional occupied swap and a 60-minute cap.
Default strict policy/test budgets stay unchanged. Record a fresh isolated
experiment; no full older-host partition or permanent swap allowance is implied.
Forty non-Go controls pass for the bounded swap probe, including fixed baseline
and exact-cap behavior, unchanged pressure/gap stops and owned-only cleanup.
Prepare a fresh older-host checkout/cache; no test workload has run in this probe yet.
The single older-Mac probe is dispatched on `f80f7e2`/Go 1.26.5 after controls
and real telemetry smoke pass. Fixed prelaunch swap baseline + 2 GiB, normal
pressure required, 60-minute total cap; only existing command 1 is scheduled.
No result or full-suite completion is implied.
**Bounded old-host outcome**: resource stop after about 30.4 minutes of execution
when swap growth exceeded 2 GiB; occupied swap reached about 2.33 GiB. Normal
pressure persisted, but page counters recorded roughly 6.27 GiB out / 4.26 GiB in.
Zero broad commands completed; no assertion failure/timeout was reported.
Peak sampled owned RSS was about 8.33 GiB. Cleanup and mirrored evidence are
verified in `older-mac-bounded-swap-stop.json`. No automatic cap increase/retry;
consider a separate peak-memory or finer-process-partition investigation.
**Investigation requested/completed statically**: test-only source/type-model
caches retain distinct mutation graphs through process-global and secondary
references. Combined rev-19/20 is a low-risk split candidate, but the standalone
purge-progress guard remains large, so top-level splitting alone is insufficient.
Preserve cache-correctness and exact CI/shard parity. Record
`test-memory-investigation.json`; next is a bounded combined/split heap-profile
comparison on the current Mac, pending operator approval. No cache/shard/code
or assertion changes were made by the investigation.
The operator has now approved the three-run current-Mac heap/split comparison,
capped at thirty minutes including analysis, with unchanged assertions/test
timeouts and pressure/swap/load safeguards. Verify equal combined-versus-split
run/pass coverage; keep raw profiles private and the older Mac idle.
The comparison is dispatched on frozen `6ff988e`/Go 1.26.5 with a private
coverage-checked runner. Three test processes plus six heap analyses share the
thirty-minute budget; no cache or canonical partition implementation changes.
**Measurement interrupted**: combined tests emitted all expected passes, but
warning-level pressure stopped final profile/output work. The heap profile is
empty, no package completion was reported and neither split test ran. Peak
sampled owned RSS was about 9.17 GiB with zero swap. Retain
`memory-split-profile-resource-stop.json`; no memory-reduction claim is possible
yet. Prefer a separately approved smaller-process-first probe, not an automatic
repeat of the heavy group or a weakened warning-pressure stop.
The operator now authorizes two separate rev-19/rev-20 processes with heap
profiles, preserving frozen `6ff988e` and a thirty-minute combined budget.
Validate complete split case coverage against prior emitted assertions, not
an invented completed combined profile. No older-Mac or cache/shard changes.
Split-only driver controls and prior raw coverage inventory are verified.
The two separate profiles plus four analyses are dispatched at unchanged
`6ff988e`; eighty assertion paths must match exactly. Preserve the failed
combined profile and use new private `memory-separate-profile-20261010` output.
**Separate profiling PASS**: rev-19/rev-20 preserve all eighty test paths and
complete with 8.07/7.29 GiB sampled RSS peaks, 3.03/2.78 GiB post-GC retained
heap and 52.82/49.15 GiB cumulative allocations. Binding-state construction/
cloning accounts for about 61% of allocation volume. All samples show normal
pressure/zero swap. Record `memory-separate-profile-pass.json`; choose a bounded
test-only optimization next, without weakening assertions or declaring old-Mac
full-suite viability. No canonical partition or cache implementation changed.
**Bounded optimization assigned**: scope transient analyzer memo lifetime to
independent serial rev-19/rev-20 fixtures, preserving immutable baseline/import
state and all cache-correctness assertions. Add inventory/lifecycle/identity
controls, then repeat the same profiles. No production, GC, test timeout or
canonical grouping changes; improvement must be measured before acceptance.
The implementation consists of a test-only coordinated transient-cache cleanup
helper and two fixture-scope call sites. Focused lifecycle/inventory/identity
controls and unchanged cache/legacy/baseline guards are dispatched before
repeating the same heap profiles. No benefit or correctness pass is assumed yet.
First cleanup variant passes correctness/vet/build but incurs large rebuild
overhead (~431s/~408s for rev-19/rev-20). Refine to four completed fixtures per
bounded cache batch, with explicit final cleanup and unchanged tests/keys.
Validate batch boundaries before profiling; retain the initial tradeoff record.
Four-fixture variant `d26466e` passes the focused correctness suite, vet and
build; its observed rev-19/rev-20 times are ~152s/~143s rather than ~431s/~408s
for clearing after every fixture. Dispatch the identical separate heap profiles
on a frozen new checkout to measure the final memory/runtime tradeoff. No
production, GC tuning, canonical shard or assertion changes.
**Measured optimization PASS**: four-fixture memo lifetime reduces rev-19/
rev-20 sampled RSS from 8.07/7.29 GiB to 1.35/1.16 GiB with identical eighty
test paths. Post-GC live heap falls to about 10 MiB, but observed runtime is
2.4-2.5x and allocation volume 2.8-2.9x baseline. Record
`cache-scope-profile-comparison.json`; this is a RAM/recomputation tradeoff,
not a speed claim. Full regression CI/review remain before broader acceptance.
**Closure authorized**: freeze the maintenance range at `501175b`, obtain
independent OpenAI-model review, then run the final wave gate under the validated
pressure profile and archive/push tracking. Source-equivalent CI `38084490647`
is green. No further old-Mac tuning, release/tag or #13 implementation is included.

</details>

### Post-v0.17 research intake and GH #13 planning — ✅ ACCEPTED — 2026-10-08

**WAVE_BASE**: `6e8096e03849617a240fa586b109e60f44fad69f`.
**Validated/pushed range**:
`6e8096e03849617a240fa586b109e60f44fad69f..bd13671cf3ba00ee19e7dd95717ace347e310eff`.
The final mechanical gate passes **8/8**, no warnings, including its own full
fresh 22-invocation partition. All thirteen research files are tracked, the
allowlist is clear, and accepted ADR-043/ADR-037/PRD rev-7 is independently
reviewed. Exact-checkpoint [native CI 37871315522](https://github.com/tesseracode/tesserapatch/actions/runs/37871315522)
completed SUCCESS with all five required jobs successful and release skipped.
Owned helpers/logs are removed; the archive is committed at `bf3094c` and this
terminal record completes the documentation-only closing push. See HISTORY.

The dated closure supersedes older resource-blocked statements in this history
and the frozen ADR index. No #13 runtime implementation, WP-004 graduation or
new release is dispatched. Next: a separately assigned #13 implementation slice,
starting with frozen regression evidence; WP-004 remains a later planning track.

Earlier execution record (historical; not current blockers):

**October 8 admission/retry**: the operator's five-minute watch qualified after
about 136 seconds, with 88% free memory, load1 below 5 and no active Go tools
for the full minute. Source `ec0e5ee` is clean and native CI `36747949103`
is green. The entire local gate now restarts with fresh per-command admission;
no source/test/accepted-plan change or partial-result reuse.

**September 30 native result**: run `36741650041` completes SUCCESS at exact
gate-retry checkpoint `c358632`, all five required jobs passing. The local
second-shard admission timeout remains the only mechanical-close blocker;
no automatic retry or runtime implementation is running.

**September 30 gate result**: `c358632` passes checks 1-7 and the first test
invocation. The second shard's admission times out after 600 seconds of active
Go/test processes; timeout samples show ~83% free memory and load within limits.
No test assertion fails, but 1/22 invocations is not a complete partition.
Native run `36741650041` is preserved until completion before the tracking push.

**September 30 retry**: operator freed more resources. Clean/native-green
`c860cbc` starts at 84% free, load1 5.43 and no Go tools. The complete gate
waits for the unchanged full per-command resource window; no partial results
or memory-only snapshots count as admission. No source/contract change.

**September 29 resource check**: the ten-minute operator-requested probe stayed
at 78-79% free memory with acceptable load and no Go tools. Exit 75 before any
Go validation command. Native `36405089424` is green at unchanged `009ee45`;
local closure still awaits a qualifying resource window, without policy changes.

**September 28 native result**: run `36394494062` completes SUCCESS at the
exact gate-retry checkpoint `be9fa03`, all five required jobs passing. The
local build-admission timeout remains the mechanical-close blocker; no further
local retry is running and no implementation is dispatched.

**September 28 gate result**: `be9fa03` passes checks 1-6 and vet, then its
build resource gate times out after 600 seconds before `go build` executes.
The saved reason confirms admission failure, not a compiler error; no shard
runs. Preserve native run `36394494062` before blocked-state tracking push.
The wave remains mechanically incomplete; no automatic local retry.

**September 28 retry**: operator authorizes another complete local gate.
Source at `f372176` is clean and native CI `36308230046` is green. Initial
80%-free/load1 3.43/no-Go snapshot meets thresholds, but each invocation still
requires a fresh full minute. No implementation, contract or resource-policy change.

**September 27 resource check**: the operator-requested 600-second admission
probe stayed at 77-78% free memory; load was within limits and no Go tools
were active. Exit 75 before any Go/formatting/final-gate command. Native CI
`35892843594` is green at unchanged `4968b05`; local mechanical closure is
still pending resources. No implementation or accepted planning change.

**Native confirmation (2026-09-23)**: run `35883032058` completes SUCCESS at
exact local gate-retry checkpoint `082f5f8`, all five required jobs passing.
Only the local full gate remains incomplete; its first-shard admission timeout
is confirmed, and no further automatic retry is running. Keep the operator
resource-retry requirement; accepted planning is not a runtime assignment.

**Latest gate result (2026-09-23)**: retry at `082f5f8` passes checks 1-7.
Check 8 never starts its first shard: the saved failure record confirms a
600-second resource-admission timeout amid other Go processes and load1 above 5.
No test assertion fails. Preserve failure markers for an operator resource
retry; the accepted planning remains unchanged and implementation undispatched.

**September 23 validation update**: corrected-source native run `35872519378`
passes all five required jobs at `fb615c1`, and isolated local build/targeted
guards pass. A complete local final-gate retry follows on tracking-only changes;
prior incomplete attempts are not credited as success. #13 implementation
remains a separate assignment.
**Current state**: research intake is complete/archived; ADR-043 and
ADR-037/companion PRD rev-7 are accepted planning after independent `gpt-5.4`
review of `0b0852b`. All semantic findings are closed. The matrix is
306 rows (I62/C90/G77/U68/S9), nine paired regions, fifteen gate slots with
eighteen distinct eligibility codes, and fourteen transaction steps.

Only combined-wave mechanical closure remains resource-blocked: the first
600-second admission attempt ended at 57-60% free, with periods of load1 >5
and other active Go processes, before any formatting/Go validation command.
No runtime or test source changed, and no runtime validation is claimed.
Complete the unchanged final gate when resources qualify, then request a
separate #13 implementation assignment. WP-004 remains a separate later
planning track, not automatically graduated.

September 23: intake/dispatch native run `35816716435` completes SUCCESS at
`2c1514c`, all five required jobs passing. Accepted planning at `cd9279f` and
its archives are now being pushed; the intake run is not substituted for new
planning-source CI or the still-resource-blocked local mechanical gate.
Final-planning run `35823080400` fails the ADR-035 historical-readiness token
and ADR-041 §7 frozen-section guards. Correct only metadata placement/history
labels, preserving existing guard logic and the accepted #13 contract; new
hosted confirmation and local mechanical closure remain required.
The document-only correction is authored: dated historical readiness plus
current shipped status, and the follow-up backlink outside frozen ADR sections.
All six original section digests and the full index mutation anchor verify
unchanged. New native CI is required; no Go result or runtime change is claimed.
Run `35825150850` resolves ADR-041 and the readiness-token check but exposes
the ADR index's whole-block current-hash pin. A minimal test-only snapshot/
sensitivity update is recommended; operator scope approval is requested before
editing tests. The accepted #13 plan and runtime remain unchanged.
Operator selected `test-only-update`: advance only the current index pin and
add same-validator negative controls, preserving historical hashes and all
other assertions. No runtime feature or planning-contract change is authorized.
The bounded test-only correction now passes the original index guard, new
same-validator mutations and frozen ADR-041 checks (CLI 0.770s/workflow 0.225s)
under fresh 81%-free resource windows. Direct diff review confirms no test logic
or old base pin was weakened. Final mechanical/native checks follow.
The gate at `fb615c1` passed checks 1-6 and vet, then stopped during the build
invocation; its redirected first diagnostics do not establish timeout versus
compiler failure. The sentinel blocked later Go commands. A fresh-gated
standalone diagnosis will retain the exact failure kind; wave closure is pending.
The standalone build now PASSES under a fresh 82%-free gate on unchanged source.
The initial suppressed cause remains unconfirmed. Preserve current native CI
before the tracking-only push and full mechanical retry; no partial gate pass.

Earlier task progression (historical):

Operator authorizes documentation-only intake of thirteen historical research
files and backlog reconciliation, followed by ADR-041 §7's GH #13 planning
amendment. WP-004 is the preferred subsequent planning track, not an automatic
implementation assignment. All delegated calls explicitly select an OpenAI
model; no Anthropic/Claude agents or unverified optional-agent defaults.

Historical September 22 queue: reconcile GH #15 as shipped under its accepted v0.17 scope;
GH #13's release prerequisite is satisfied but its capture-event planning
amendment is still required. GH #9/#17 are reliability work; GH #18-22 should
be re-baselined on v0.17 before fixes; GH #24 is non-blocking completeness-domain
planning; GH #12/#14 remain evidence-gated research. Refresh CLUSTERS/indexes
so historical shipped work is not incorrectly presented as active blockers.
No runtime or release scope is added by this intake.

| Backlog item | Post-v0.17 disposition (2026-09-22) |
|---|---|
| GH #15 | Closed completed with release evidence and explicit ADR-036 D8 anchor deferral; no false claim of persisted anchors. |
| GH #13 | Open; ADR-041 §7 amendment accepted as ADR-043/ADR-037/PRD rev-7. Mechanical documentation-wave close and a separate implementation assignment remain; replay implementation not dispatched. |
| GH #9 / #17 | Open reliability work: nested-repository gate visibility / full Windows suite. |
| GH #18 / #19 / #20 | Open migration/provenance research; reproduce cumulative verification, manual provenance and legacy generation cases on v0.17 before proposing fixes. |
| GH #21 / #22 | Open contract planning: explicit schema migrations / acknowledged overlap without safety bypass. Re-baseline historical reports first. |
| GH #24 | Non-blocking broader complete-operation-domain planning; not folded into the GH #13 amendment. |
| GH #12 / #14 | Evidence-gated retention / verified reorder-reparent research; no implementation authorized. |
| WP-004 | Preferred subsequent planning proposal: narrow read-only dependency suggestions; intake is not PRD graduation. |
| Recurring patches, WP-006, WP-007, hotfix | Preserve paper-design/exploration/draft statuses and explicit gates; no automatic implementation queue. |

The GH #13 issue's old description remains historical; the September 22 update
records v0.17's actual prerequisite and remaining amendment. This table was the
queue at that date and is superseded by the November 4 post-v0.18 snapshot
near the top of this file; chronological dispatch paragraphs below remain history.
Research intake is delivered and awaiting independent review. The operator chose
canonical capture-event digest inclusion in GH #13 candidate identity for the
subsequent planning amendment; this is not runtime implementation authorization.
Intake checks pass for 141 local link targets, JSON aggregates and explicit
duration uncertainty. The thirteen files will be tracked; all corresponding
exemptions and stale already-tracked WP-005 entries are retired. Independent
documentation review is next; the intake does not implement any proposal.
The intake task is now complete at `0ca98db` with concise live-handoff correction
`2a4d2f4`. Independent review reported only handoff issues, now coordinator-
verified as resolved. All thirteen files are tracked and the completed task is
archived before the separately tracked GH #13 planning phase; the combined
documentation/planning wave remains in progress.
**GH #13 planning amendment now in progress** after intake push `c8344df`:
ADR-043 records canonical capture-event digest identity; ADR-037/PRD are revised
together for evidence gates, binding, publication/recovery, parity and acceptance
cases. No replay source code or broader operation domain is authorized.
Proposed rev-7/ADR-043 are delivered. Structural checks confirm nine byte-equal
regions, 301 contiguous acceptance rows (I61/C87/G76/U68/S9), fifteen ordered
gate rows/proof-array cardinality, and unchanged historical revision rows.
Independent semantic review is pending; proposed content is not yet accepted.
Independent `gpt-5.4` review requires revision for missing capture-selector
pair comparison, schema-versus-recomputation authority and E4/E5 summary drift.
Coordinator adds the interrupted-pair recovery wording correction. Rev-7
remains Proposed; implementation is not dispatched.
Corrections are delivered with explicit capture-selector pairing, a separate
canonical identity recomputation guard and honest interrupted E/C recovery.
Structural checks pass at 306 rows (I62/C90/G77/U68/S9), nine paired regions,
fifteen gate slots and fourteen transaction steps; independent re-review is
pending. No runtime/source implementation.
Re-review identified two residuals: the hash-only refusal-catalog definition
and an over-broad C-absent crash refusal. Coordinator corrected both without
changing gate/row counts. Local mechanical admission timed out at 57-60% free
before any Go command; structural documentation checks are not a full gate pass.

**Dispatch**: 2026-09-01.
**WAVE_BASE**: `897cff9822173fc9b62f56466feb4e60fc0f5a27` (`v0.16.0`).
**Order**: accept GH #15's producer contract, then plan GH #13 against that
exact representation; implementation remains sequential.

GH #15 owns strict patch-effect parsing, capture-correct preimage authority,
record-generated provenance, deterministic hash-bound recipe coverage,
explicit ineligibility, recovery and migration behavior. GH #13 independently
recomputes those bindings, evaluates against one named tree, creates an
all-or-nothing shadow candidate, preserves later provider/phase-4 evidence, and
uses guarded explicit acceptance.

Planned releases are separate because GH #15 activates record/apply/verify
behavior with a wider migration surface: `v0.17.0` for recipe authority after
soak, then `v0.18.0` for semantic replay.

Planning rev-0 is NEEDS REVISION. Rev-1 must preserve ADR-029 supersession,
make provenance reruns convergent, close the coverage wire schema, mark
unsupported executable/append/parent-created effects, use HEAD truth for the
constructable unstaged mode, pin verify severity/accounting, explicitly record
anchor deferral, and retire all lenient patch-path consumers.
Planning rev-1 closes its input findings but remains NEEDS REVISION on seven
new points: complete producer ownership, generated-recipe proof, legacy
missing/stale severity, strict parser inventory, and an orthogonal effect wire
schema. Rev-2 is active.
Planning rev-2 closes origin proof, missing/stale migration, consumer
ineligibility, and the orthogonal-axis direction, but remains NEEDS REVISION.
Rev-3 must add `implement`/manual mutation ownership, define coverage-level
reasons and exact digest inputs, preserve unapply's both-side path scope, and
pin apply behavior when generation intentionally publishes no partial recipe.
Planning rev-3 closes those structural findings but remains NEEDS REVISION on
truthful absent/malformed/unobserved encodings, deterministic disposition,
same-byte checkpoint semantics and reachable execute-mode remediation. Rev-4
is active.
Planning rev-4 closes those items but remains NEEDS REVISION on unknown-kind
encoding, zero-effect patches, P6's actual return path, total execute
classification and bidirectional presence recomputation. Rev-5 is active.
Planning rev-5 closes those findings but remains NEEDS REVISION on three
bounded contradictions: half-observed content classification, unreadable
recipe routing and owner-mismatch severity. Rev-6 is active.
Planning rev-6 closes those findings but remains NEEDS REVISION on the single
`operation-missing` trigger, which must exclude effects already known to be
unsupported, unsafe or unobservable. Rev-7 is active.
Planning rev-7 is **APPROVED** with zero residual blockers. GH #15's producer
contract is Accepted at PRD/ADR rev-7 with a 360-row matrix (I 77, C 83,
G 81, U 117, S 2), seven governed producers and the canonical coverage schema.
The next sequential task is GH #13 consumer planning against this exact
representation; GH #15 implementation remains the v0.17.0 release prerequisite
before any GH #13 implementation.
GH #13 planning rev-0 is now dispatched from WAVE_BASE `e76e0f7`. It must
define an independently recomputed, named-tree, all-or-nothing semantic replay
candidate without weakening the existing provider and forward-apply phases.
Rev-0 is authored as PRD-reconcile-operation-replay-candidate plus ADR-037 and
is NEEDS REVISION. It carries 34 decisions and a 212-row matrix, but rev-1
must correct confirmation-gate authority, exact boundary mapping, phase-4
precedence, acceptance CAS, portable locks, candidate identity/lifecycle and
evidence semantics.
Rev-1 implements those corrections and is under independent review with 40
decision blocks and a 253-row matrix. Review approves the alignment proof but
returns NEEDS REVISION on gate reachability, evidence cardinality, acceptance
state/base updates, the confirmation-proof carrier and candidate-lock scope.
Rev-2 is active.
Rev-2 implements those corrections and is under independent review with 41
decision blocks and a 280-row matrix. Review returns NEEDS REVISION on the
CG5-CG7 evidence carrier, same-phase evidence cardinality and candidate-pointer
carry-forward. Rev-3 is active.
Rev-3 implements those corrections and is under independent review with a
289-row matrix. Review returns NEEDS REVISION on the proof-route call-site
inventory: ten shipped calls exist, not nine. Rev-4 is active.
Rev-4 corrects the ten-site inventory and is under independent review with a
291-row matrix. Review returns NEEDS REVISION on candidate-ready evidence
substitution plus two stale range/wording references. Rev-5 is active.
Rev-5 implements those corrections and is under independent review with a
293-row matrix. Primary review approved it; a follow-up note fold found one
source-truth residue about `phase35` pointer identity. Rev-6 is active.
Rev-6 corrects that residue and is under final independent review; the matrix
remains 293 rows.
Rev-6 is **APPROVED** with zero residual blockers. GH #13's PRD/ADR are
Accepted with 41 decision blocks, nine byte-identical parity regions and a
293-row matrix (I 59, C 85, G 74, U 66, S 9). The planning sequence is
complete; GH #15 implementation for v0.17.0 is next.
Post-planning external review is APPROVED WITH NOTES. The sole LOW citation
note is closed by engaging ADR-024 D1 in ADR-036 D3 and removing unused
ADR-010/ADR-025 dependency declarations; no decision or matrix row changed.
GH #15 implementation is now 🚧 at S0 frozen evidence from WAVE_BASE
`4ea7b0b`. Production changes wait for S0 review.
S0 tests/fixtures are implemented with no production change. Static review's
one P6 guard defect is corrected; Go validation is blocked after a 600-second
wait ended at 60% free memory without the mandatory 60-second >=80% window.
External static review is APPROVED WITH NOTES; its gofmt LOW is closed.
Tests/fixtures are checkpointed locally at `f019b4e` and remain unpushed until
the targeted suites pass.
S0 is ✅ APPROVED: all 43 targeted tests pass in the three owning packages,
the serial CLI build passes, and final review reports zero blockers. Push is
the remaining durability step before S1 dispatch.
S0 is pushed at `77b3e9b`; S1 is now 🚧 IN PROGRESS from that baseline.
S2-S6 remain sequentially blocked.
S1 rev-0 is NEEDS REVISION on observation byte identity/timing, P2/P3/P6/P7
wiring, enum/digest strictness, duplicate destinations and post-write parse
risk. Revision 1 is active.
S1 rev-1 closes those findings; review found one compile blocker in the
duplicate-destination lookup scope. It is corrected and rev-2 validation is
active.
S1 is ✅ APPROVED. The strict normalized grammar, PI-3–PI-7 migrations,
PI-12 projection, immutable P1–P7 observations and editor error propagation
pass targeted/owning suites, vet/build and the exact 22-shard full suite.
S2 is ✅ ACCEPTED (2026-09-08). Validated/pushed range:
`0c41be97f3340eb7ef0694e2ad9f62a4ac3fbb15..cc0f7eb3d70d2d7becc63114d1cf98688d3cff17`;
the following terminal tracking commit changes documentation only.
Pure observation-based derivation, exact preimages, canonical encoding,
unsupported-effect classification, D16 origin proof and D6 convergent
provenance are implemented. ADR-038 bounds image retention to 32 MiB while
preserving S1 batching and immutable ownership.
Independent review is APPROVED with no residual finding. All seven validation
stages pass, including the exact 22-shard suite and the mechanical gate's
own fresh 22-shard run. The explicit-WAVE_BASE gate reports **8/8 PASS**,
no warnings; every top-level Go invocation used a fresh resource window.
Historical goldens, assets, consumer execution/verify code and all 13
allowlisted research files remain unchanged. The execution/revision history
is preserved in CURRENT, HISTORY and LOG. No release/tag is shipped here;
S4-S6 are undispatched and GH #13 implementation remains blocked on v0.17.0.
S3 is ✅ ACCEPTED (2026-09-08). Validated/pushed range:
`27ee8bc45664f16a083b1a831e7ca04a7cb1c527..657a3db84cc4d1dd749657d16496caa2d65f8184`;
the following terminal tracking commit changes documentation only.
The exact strict coverage schema/codec/hashes, reason/observation invariants,
pure assignment/simulation/reclassification, all-ten-predicate completeness
and document/domain guards are implemented. Operator-approved ADR-039 limits
complete v1 coverage to preimage-bearing write-file operations; preserved
legacy/replacement/append recipes retain their bytes and execution behavior.
Broader support is a separate non-blocking planning task,
[GH #24](https://github.com/tesseracode/tesserapatch/issues/24).
Both independent reviews and all seven validation stages pass. The complete
22-shard retry and the final mechanical gate's own fresh 22-shard run pass;
the explicit-WAVE_BASE gate reports **8/8 PASS**, no warnings. Every top-level
Go command used the required fresh resource window. No publication API,
producer/consumer wiring, public assets, dependency or release/tag change was
made. Historical goldens, the allowlist and all 13 research files are
unchanged. S4-S6 remain undispatched; GH #13 still waits for shipped v0.17.0.
External S3 review is APPROVED with no findings; terminal CI 34291811355
passed all required jobs. S4 carryover is N1's guard rename, N2's retargeting
with all 11 sensitivity mutations retained, and N3's exclusion of GH #24.
The reviewer-owned `bba1803` documentation commit is preserved and will be
published with the review receipt before recording the fresh S4 base.
Reviewer housekeeping and the external-review receipt are pushed unchanged
through `2b441c5`.

**S4 ✅ ACCEPTED — 2026-09-09** (dispatched 2026-09-08).
**WAVE_BASE**: `2b441c5aa374eeb7c7f651e87c9759b573332a2b`.
**Gate-validated/pushed range**:
`2b441c5aa374eeb7c7f651e87c9759b573332a2b..e2c3cc3b5afaa0a2dfe6c28af7888eb1440d03ba`.

One shared typed publisher covers all seven governed producers with exact
event/no-event rules, immutable captured inputs, pre-write snapshots,
publication-last atomic coverage and common stderr status. P3 manual/auto
publication failures propagate without inventing persisted result fields.
P2 category-(c) checkpoints change coverage only. Operator-approved ADR-040
keeps P2 writing-event reasons semantically truthful without changing D3,
D16, the wire schema or ADR-039's conservative domain.

All independent findings are closed. N1's guard is renamed; N2 retains all
11 original mutations, including AST-evasion and different-file controls,
plus incoming writer/function-value/import/shadow mapping sensitivities.
N3/GH #24 remains planning-only and outside implementation scope.
Historical goldens stay frozen; separately derived exact S4 deltas cover
the six producer fixtures and cycle P6 diagnostic. Store-method and source
provenance guards retain their negative controls.

All seven validation stages pass. The standalone exact 22-shard retry
(main CLI 623.856s, workflow 92.118s) and the final gate's own fresh complete
22-shard run pass. The explicit-base wave-close gate reports **8/8 PASS**,
no warnings; every top-level Go invocation used a fresh qualifying resource
window. Terminal tracking is documentation-only and the completion archive
is in HISTORY. All 13 research files, allowlist, S3 pure core and public
assets remain unchanged. S5/S6, domain widening and release/tag work remain
undispatched; GH #13 still waits for shipped GH #15/v0.17.0.

**v0.17.0 ✅ SHIPPED — 2026-09-21**.
**Publication WAVE_BASE**: `fee5845855128761d7ede09b99c97f7abe229aac`.
**Release commit**: `d1d6c3fff6cdbab4b5bb9f6f7054b2ce9b8667e8`.
**Tag object**: `e7c748ada40988fe72f47b638cb37d07e24f0ac3`.
[GitHub Release](https://github.com/tesseracode/tesserapatch/releases/tag/v0.17.0)
published non-draft/non-prerelease at `2026-09-21T06:26:50Z`. Tag run
`35564108468` passes all five native jobs, both Ubuntu/macOS tag-version checks
and the release job; local gate **8/8** and main CI passed the exact same commit.
Release notes exactly match the immutable tagged changelog extraction. Archive
is in HISTORY; owned publication helpers/outputs are removed and closing work is
tracking-only. GH #15 is shipped; GH #13 still
requires the ADR-041 planning follow-up and a separate implementation assignment.
GH #24 remains independent planning.

Earlier publication record:

Operator explicitly authorizes publishing. Finalize release metadata, validate
without changing runtime/authority, then push an annotated tag and confirm the
existing tag-triggered CI/GitHub Release. No GH #13 or GH #24 implementation.
Thirteen research files and all historical authority remain untouched.
Release date/candidate labels and the matching guard fixture literal are
finalized; direct scope review finds no runtime or test-logic change. Targeted
metadata/version validation precedes the annotated local tag and final gates.
Final metadata/current+historical parity/version smoke PASS. The local annotated
tag will pin the approved commit; main is pushed without automatic tag-following
for final local/native validation. Remote tag push and release remain pending.
The exact tag target `d1d6c3f` now passes local **8/8**. Main hosted run
`35558943145` awaits macOS with four successful jobs; the annotated tag remains
local and immutable until native completion. GitHub publication is still pending.
September 21: main run `35558943145` completes SUCCESS on all five required
jobs at `d1d6c3f`. With the exact local 8/8 gate also green, the existing
annotated tag is dispatched to origin under operator authorization. The
tag-triggered release job must still finish before the status becomes SHIPPED.
The annotated tag is now on origin with verified tag/peeled commit identity;
no rewrite occurred. Tag CI and GitHub Release completion remain pending.
The first watcher lost its API connection (unexpected EOF); fresh query confirms
the tag workflow is still running, not failed. Four jobs and Ubuntu's version
check pass; macOS remains pending. Reattach without rewriting/rerunning the tag.

**v0.17.0 ✅ PRE-TAG PREPARATION ACCEPTED — 2026-09-20**.
**WAVE_BASE**: `c2733e6997714ac20ab9cc1abe5f4c6207285ca1`.
**Validated/pushed range**:
`c2733e6997714ac20ab9cc1abe5f4c6207285ca1..103d22a1051008be1d98a69ecdb3a067093daf9b`.
Final gate **8/8 PASS**, no warnings; independent review, native corrected-source
CI, separate full shards and exact tag-free version smoke pass. Preparation is
archived in HISTORY; closing changes are tracking-only. Gate-head native run
`35530925430` passed all five required jobs at exact checkpoint `103d22a`;
owned helpers/logs/smoke binary are removed. No tag/publication is authorized;
v0.17.0 remains an unpublished candidate.

Earlier gate-preparation record:

Corrected-source hosted run `35527229013` passes all five required jobs;
the complete local script passes 22/22 invocations with fresh gates.
Targeted/compatibility/vet/build/version smoke and independent review pass.
Final explicit-base gate remains; this is not release/tag authorization.

Earlier preparation record:

Operator authorized pre-tag work only: dated candidate notes, retained current
changelog contract/disclosure guards and review/validation of a tag candidate.
No tag or release may be published without separate explicit authorization.
S6 remains accepted. The accidental 84-line LOG deletion is restored with no
reviewer additions lost; research/runtime/oracle/CI commands remain untouched.
Initial 60% free memory is below Go admission; no new validation result claimed.
Candidate notes/labels and exact-v0.17.0 changelog parity are authored, retaining
all old controls and adding current-version disclosure/overclaim/boundary
mutations. No runtime/installed-skill/historical-oracle change. Review and
resource-gated execution are pending; the candidate is not yet tag-ready.
Static review requires fixes for linked duplicate current headings and
newer-version false historical boundaries. Local admission timed out after
600 seconds at 57-61% free, before any Go command; runtime validation remains
blocked and no candidate readiness or tag is claimed.
Both boundary fixes and concrete negative/older-format positive controls are
authored. Numeric historical ordering preserves existing older undated notes;
re-review remains pending and the resource timeout is not a test result.
The corrected preparation checkpoint is being pushed with local validation
blocked (latest memory 62%) and re-review pending. No tag/publication or
completed version smoke is claimed; the release-preparation gate remains owed.
Independent re-review now reports no significant issues through `d0c6339`.
Candidate notes/parity are statically approved; resource-gated execution,
version smoke and full local/native gates still precede tag readiness.
September 20 resource retry starts at 87% free/load1 1.60/no Go tools. Hosted
CI exposes the old prepare changelog guard crediting v0.17.0 after v0.16.0's
heading is removed. Reproduce and fix that test-only ownership fallback while
preserving the old contract/fixtures; candidate remains untagged/unapproved.
The hosted failure is reproduced locally under fresh gates. A test-only fix
now pins the prepare contract to its v0.16.0 owner, with duplicate/borrowed/
missing-owner controls and the old lifecycle fixtures retained. Focused
validation/review follow; no production or historical-note change.
Corrected ownership/lifecycle/current-authority/soak targets now PASS at
`2cd24f0`. Broader compatibility, vet/build/version smoke and independent review
are next; full local/native readiness and explicit tag authorization remain.
Broader assets/CLI compatibility, vet/build and exact-output version smoke now
PASS; independent correction review reports no remaining issue. Full shards
and the explicit-base final gate begin next. No tag/publication is authorized.

**S6 ✅ ACCEPTED — PUBLIC PARITY AND SOAK — 2026-09-17**.
**WAVE_BASE**: `c7b0b8cb67d38a90e454d402796ba4b2168d2629`.
**Validated/pushed range**:
`c7b0b8cb67d38a90e454d402796ba4b2168d2629..c5052eaad2215677dbdc032be717fda2cdced9aa`.
The final gate reports **8/8 PASS**, no warnings, with its own full fresh
partition; the standalone pass separately completed 22/22 invocations on the
editor-disclosure-corrected source. Native CI and independent review pass.
S6 is archived in HISTORY. Gate-head native run `35199057725` completed green
at the exact validated `c5052ea`, without cancellation; owned helpers/logs are
removed and terminal changes are tracking-only. No v0.17.0 release/tag,
GH #13 implementation or GH #24 widening is authorized by acceptance.

Earlier S6 execution record:

Current corrected source has completed hosted CI at `5af487f` and independent
review. The September 17 standalone retry passes 22/22 invocations and 38
package-result rows under fresh 87-88%-free gates. No source changed during
validation. The explicit-base final gate remains before S6 acceptance; release/
tagging is not authorized. Earlier execution history follows.

September 16 external review requires a bounded editor-failure exit disclosure
and parity correction. The operator authorized Unreleased/SPEC/skills/template,
mutation-sensitive checks and the explicit S6 hash projection update; runtime
behavior and the historical oracle stay unchanged. Prior green results do not
substitute for validation/re-review of this revision.
The editor-exit disclosure, missing/contrary-claim guards, actual CLI
publication-success/failure-exit case and current skill-hash delta are now
authored. Targeted execution and re-review remain pending; runtime is unchanged.
The correction's targeted disclosure/mutation/editor-boundary/AP checks now
PASS at `a694324` with fresh resource gates. Full asset validation, vet/build
and independent correction review remain before the remaining S6 full stages.
The correction is now independently APPROVED and passes targeted/full-asset
tests plus vet/build. Production Go and the historical oracle remain unchanged.
Remaining full S6 validation/native CI must cover the revised disclosure source;
the bounded correction is not final S6 acceptance or a release.
September 17: current editor-disclosure checkpoint `5af487f` has completed
green hosted run `35081258144`. The operator authorizes a full standalone/
final-gate retry from a clean tracked tree; resources initially show 87%
free/load1 5.00/no Go, with the unchanged full per-command gate still required.
Operator-dispatched scope is PRD S6 and RGA-359/360: public SPEC/operator/layout
docs, all six embedded skill surfaces, seven-producer and authority-overclaim
parity, and cumulative downstream soak with generated, unsupported and both
pre-v0.17 legacy cohorts. Preserve ADR-039/040/041/042 and D16; no GH #13 replay,
GH #24 widening, schema changes or release/tag authorization. Baseline CI
`34956682822` is completed green. The unrelated CLUSTERS edit and all thirteen
research files remain untouched; CURRENT records ownership and validation.
Coordinator cumulative-soak assertions are authored, including real P1-P7
commands, legacy/unsupported cohorts and failure-sensitive read/ledger controls.
Public docs and assets remain in progress; no S6 Go result is claimed.
The twelve public documents are now delivered, with source-correct state-selected
canonical reapply wording and current authority disclaimers. Assets/parity still
await delivery; runtime validation and independent review remain pending.
All seven installed documents and the shared semantic parity guard are now
delivered alongside the coordinator soak. Combined targeted validation starts
next; no S6 Go success or review approval is claimed yet.
First gated run: the cumulative CLI soak passes; asset parity stops on one
Copilot wording mismatch (`recheck`/`rechecked`). A one-sentence alignment and
focused retry precede broader validation; no runtime contract change.
The focused retry now PASSES formatting and all RGA S0-S6/new parity targets
across six packages. Full owning-package validation and independent review
start next; source/runtime contracts and historical fixtures remain unchanged.
Independent review reports two medium guard false-accepts (coordinated
predicates and ambiguous current-changelog headings). Corrections and exact
negative fixtures are required after the in-flight owning-package run; no
runtime or public-prose defect was reported.
The owning run passes assets but stops on the existing SPEC atomic-phrase
guard, frozen public-doc digest drift and the unsharded CLI timeout. Preserve
old guards/fixtures through precise wording and an explicit S6 digest delta;
use existing CI sharding for complete CLI coverage, without timeout inflation.
SPEC wording and the explicit seven-body S6 digest projection are authored
with old-oracle/current-body negative controls. The original AP oracle and
frozen fixtures remain unchanged; asset false-accept reproductions are next.
Both false-accept fixture families are delivered without validator changes.
A focused old-validator red run will establish the review cases before fixes.
The red run now reproduces both findings with the expected false-accept
assertions, not a syntax/resource failure. Validator correction is authorized;
all existing/new controls and the historical-only exclusion boundary remain.
The subject-aware and strict current/history fixes are now delivered, with
additional contrast/subject-switch/fence/preamble fixtures. Combined new and
legacy targeted validation and independent re-review are next.
Legacy compatibility targets/AP observer now PASS. An over-anchored selector
omitted the RGA/authority-prefix tests; their no-test results are not credited,
and the corrected prefix run is required before combined validation is claimed.
The corrected prefix run now executes and PASSES all six packages, including
both red-to-green fixes, original controls, soak and AP delta sensitivities.
Re-review and full owning coverage through the unchanged CI partition are next;
vet/build and the later standalone/final-gate passes remain required.
Independent revision review is now APPROVED through `3e89743`, with both
reported guard findings closed. Full sharded owning validation remains active;
no release or final acceptance is claimed yet.
On September 16, all owning shards (22/22), vet and build PASS under 24 fresh
resource windows, completing stages 1-5. The separate standalone script and
final gate remain; hosted macOS and the held CLUSTERS disposition are pending.
The operator has now resolved CLUSTERS with an explicit `commit-as-is`;
its pre-existing one-line removal is isolated at `592557f`, with file contents
preserved. Standalone/final-gate and hosted completion remain outstanding.
Standalone stage 6 is now resource-blocked: first 4/22 invocations pass, but
invocation 5 never starts after a 600-second 77-80%-free wait. No test failed.
The earlier complete owning run is not substituted for this incomplete pass.
Stage 6 restart, hosted macOS completion and final gate remain; no acceptance.
Hosted run `35065721289` now completes SUCCESS at reviewed `3e89743`, all five
required jobs passing, without cancellation. Only the local standalone/final
gate stages remain resource-blocked; hosted success alone is not S6 acceptance.

**S5 ✅ APPLICABILITY CORRECTION ACCEPTED — 2026-09-15**.
**Correction WAVE_BASE**: `ca07e2fd6ea4128db14a29589169edf47bade8c1`.
**Validated/pushed range**:
`ca07e2fd6ea4128db14a29589169edf47bade8c1..0e4861ec79df18c7720ff0398e4d2f4b6067b110`.
All seven local stages pass; the final gate reports **8/8 PASS**, no warnings,
including its own complete fresh 22-invocation partition. Independent review
and completed hosted runs `34748008741`/`34943456714` pass. Final hosted run
`34950823322` also completes SUCCESS on the exact `0e4861e` gate checkpoint,
without cancellation. The correction is archived in HISTORY; terminal changes
are tracking-only and owned validation helpers/logs are removed. No S6/release/tag
work is dispatched and all thirteen research files remain untouched.

Earlier correction execution record:

Reviewer playbook/withdrawal commits are preserved and pushed. Production
capture applicability and realistic hosted-config regression coverage are
authorized; completed green hosted CI is required, not just local success.
The three-file gitutil implementation and focused regression fixtures are
authored/formatted. Metadata-only enumeration precedes effective attribute
checks and all diff operations; old positive families and CI configuration
are unchanged. Checkpoint `0e667a6` awaits static review; the first local gate
timed out before any Go command (600s; no continuous >=80%-free minute).
Static review required revision for indexed/no-index attribute fallback,
conversion-capable submodule discovery and implicit default diff drivers.
All three corrections and focused positive/negative fixtures are authored;
rev-1 review closes two findings but identifies an oversized-readable-file
variant of indexed fallback. Rev-2's exact-boundary refusal, bounded stream
and sparse-file regression are authored. Independent static review through
`f7c5250` reports no remaining issues. Hosted run `34748008741` completed green
at `0190e61` across Ubuntu/macOS/Windows and both observer jobs. The operator's
September 15 resource retry starts at 83% free/load1 2.24/no Go tools, with a
fresh qualifying minute still required for each command. All local stages and
the correction-base final gate remain required before acceptance.
September 15 local stages 1-5 PASS: formatting, RGA/control/simulated-host
targets, full affected packages, vet and build (83-84%-free gates).
The exact 22-invocation full shard script now PASSES at `ffc26d0`, with fresh
84%-free per-command gates. The explicit-base final gate remains before
acceptance; newer hosted run `34943456714` also completed SUCCESS, without
cancellation, at `ffc26d0`. The final gate is now dispatched on a tracking-only
successor. Reviewed implementation range:
`ca07e2fd6ea4128db14a29589169edf47bade8c1..f7c525010569da5970107fa7b325244e281b8e57`.
Source/tests and original positive families remain unchanged.
The earlier local close and investigation below remain historical evidence.

**WAVE_BASE**: `537ffd9bff153efe37afa3bc6d66f4e00fc55d35`.
**Gate-validated/pushed range**:
`537ffd9bff153efe37afa3bc6d66f4e00fc55d35..89ae7c9cefb2161cf56e1e54cb2684b946a4cd33`.

Post-close audit confirms blocking Ubuntu/macOS Test failures at `6ed7bdd`,
also present at `89ae7c9`; pre-S5 `537ffd9` is green. Six S5 families reach
the readonly-capture guard introduced in `95be8dd`, which rejects inherited
filter/conversion Git configuration provisioned on hosted images. Local
configuration did not exercise that case. This is not GH #17's allowed
Windows failure class. See CURRENT/LOG for run links and attribution.
No code/workflow correction was made by the audit. Hosted CI must be fixed
and confirmed before S6; the local validation evidence below remains valid
only for the environment where it ran.

The independent review's correction is confirmed on 2026-09-13: this is
production over-refusal on filter installation rather than applicability.
Fixture isolation alone would mask it and is not the remedy. Fix effective
attribute checks over the concrete capture set, retain simulated hosted LFS
defaults as positive coverage and active-filter refusal/no-execution cases,
then require green hosted CI. Named textconv definitions are per-path too;
their treatment must not rely on the claim that registration is global use.

S5 completes exact-postimage no-write classification/accounting, immutable
read-time coverage bindings and offline content reconstruction, the six-rung
verify check, seven-case execute preflight and warning-only read-only doctor
D10. Explicit execution remains distinct from replay authority; V10 and
legacy no-coverage behavior remain independently enforced. Shared actual
record planning gates every offered regeneration command.

Operator-selected, independently reviewed ADR-041 adds deterministic
capture-event evidence, E-before-C publication on all seven producers and
42 supplemental cases. It carries captured parent exclusions and defines
honest limited proof for unavailable/omitted payloads without invented
observations. ADR-042 preserves initial write permission while proving
ordered no-op witnesses, bounded memory and safe aliases. ADR-039/040,
D16 origin proof, the canonical C schema and ten-predicate blocks remain.

Every implementation, policy and compatibility finding is independently
closed. All eleven original phase mutations and new parser/pair/writer/
readonly/order/environment controls remain effective. Historical fixtures,
S2/S4 projection bodies and hash histories are unchanged; separate exact
expected deltas retain the old V8 failure and the distinction between
landing re-attestation and real producer coverage repair.

All seven validation stages pass. The standalone exact 22-invocation script
passes (main CLI 570.270s, workflow 103.105s), and the explicit-base final gate
passes **8/8**, no warnings, with its own complete fresh partition at
`89ae7c9`. Every top-level Go invocation had a fresh qualifying resource
window; sampling interruptions reset the observed minute. Earlier partial/
resource-blocked runs are historical, not substitutes for the two full passes.

The completion archive is in HISTORY; terminal tracking changes documentation
only after the passing gate. Four owned temporary validation helpers are
removed. Protected S3 core, public assets/SPEC/CHANGELOG, dependencies,
historical fixtures, allowlist, reviewer playbook and all 13 research files
remain unchanged. S6 additionally waits for the hosted-CI regression fix,
then needs a separate assignment and fresh wave base.
No release/tag or GH #24 widening is included. GH #13 still requires shipped
GH #15/v0.17.0 and its separate ADR-041 section-7 planning follow-up.

Post-S1 external review is APPROVED WITH NOTES. Its LOW is corrected by
registering `extractUpstreamContext` as PI-13, migrating it to strict
all-paths parsing and widening the inventory to `+++`/`---` readers. Focused
inventory and full workflow validation pass; correction review is APPROVED.

## Cluster H′ implementation — v0.15.0 typed feature resources + capture adapters ✅ SHIPPED

**Dispatch**: 2026-08-11.
**WAVE_BASE**: `46c984b`.
**Release**: v0.15.0.
**Implementation range**: `46c984b..e0771bf` (12 pre-consolidation
commits).
**Authorities**:
`PRD-feature-resource-claims-and-capture-adapters` +
`ADR-033-resource-capture-boundary` (both Accepted).

One sequential implementer owns the complete shared surface. Rev-0 scope:

- deterministic `resources.json`, immutable capture batches and atomic
  `current.json`;
- ignored-file, logical Git-metadata and Dolt `diff-summary` capture;
- ADR-027 redaction extraction and bounded in-memory scanning;
- Linux/macOS `flock`, filesystem/path gates and trusted private-copy process
  execution;
- `feature resource add|list|remove|clear|trust-dolt|capture|diff`;
- `record --resources`, docs, version notes and acceptance-matrix tests.

Review requires the full 120-clause / 189-row contract, dual independent
verdicts, unchanged guarded WIP and an 8/8 release close. No tag before final
acceptance.

**Rev-0** (`bff5ef5`, `c66845a`): dual **NEEDS REVISION**. Rev-1 is
dispatched for declaration redaction, true bounded output memory, timer
cleanup, strict batch integrity, capability canonicalization, and
mutation-resistant coverage of safety-critical matrix rows.

**Rev-1** (`d82a367`): original findings closed; internal NEEDS REVISION,
external APPROVED WITH NOTES. Rev-2 is dispatched for end-to-end batch
corruption taxonomy and direct noexec/copy-fault/CLI drain/SameFile ledger
coverage.

**Rev-2** (`86f93b7`): internal APPROVED WITH NOTES, external APPROVED.
All production findings closed. Pre-close fold adds Setpgid ledger
attribution and a native double-`WNOWAIT` non-reaping test before v0.15.0
consolidation.

**Close-note confirmation** (`e0771bf`): internal APPROVED, external
APPROVED; production diff empty. Full/race/cross validation clean, 120/120
acceptance clauses and 189/189 matrix rows auditable. Tagged v0.15.0 at
release consolidation.

**Post-release claim review**: APPROVED WITH NOTES. Golden IDs, published
batch identity, privacy, determinism, idempotency, path safety, redaction
refactor parity and 8/8 close were independently reproduced. The sole LOW
finding—duplicated primary reason text in aggregated batch failures—was
folded on `main` without moving the v0.15.0 tag.

**Next**: no successor dispatched; choose from the post-v0.15.0 backlog.

## Cluster H planning — typed feature resources + capture adapters ✅ ACCEPTED

**Registered**: 2026-08-10.
**Accepted**: 2026-08-11.
**WAVE_BASE**: `f04dec7`.
**Reviewed implementation contract**: `f04dec7..650b44f` (32 commits).
**Deliverables**:
`PRD-feature-resource-claims-and-capture-adapters` +
`ADR-033-resource-capture-boundary`.

The accepted v1 boundary adds a separate typed `resources.json` domain for
explicit ignored-file resources, allowlisted logical Git metadata, and a
Dolt `diff-summary` adapter. Resource captures are deterministic structural
sidecar artifacts; they never become canonical patch, lifecycle, reconcile,
land, or verify authority. Raw resource bodies are never persisted, raw
`.git/**` remains forbidden, and Git remains the only replay substrate.

**Accepted command family**:

```text
tpatch feature resource add|list|remove|clear|capture|diff|trust-dolt
tpatch record <slug> --resources
```

**Final contract**: 120 acceptance clauses, 189-row ADR matrix, four
resource-ID vectors, one full batch-ID vector, one directory combined-hash
vector, and six byte-identical PRD/ADR JSON wire blocks. Linux and macOS are
the supported lock/adapter platforms; unsupported hosts fail closed.

**Review close**: rev-13 internal APPROVED WITH NOTES and external APPROVED.
The internal note is an implementation clarification only: after the signal
phase, `cmd.Wait()` may reap before the non-reaping observer reports, so a
post-reap observer `ECHILD` is an expected secondary completion and must not
alter the already-final classification.

**Post-close claim review**: APPROVED WITH NOTES; tracking dates and one
off-by-one citation anchor were corrected before Cluster H′ dispatch.

**Next**: Cluster H′ implementation from these Accepted papers. Record a new
`WAVE_BASE` from `origin/main` immediately before dispatch. No release tag was
created for this planning-only cluster.

## Cluster F planning — 2026-08-05 — v0.13.0 GH #6 first-class rejected feature state (PRD + ADR pair) ✅ SHIPPED

Planning-phase cluster for v0.13.0 GH #6. Data-model extension (not just CLI addition), so planning phase separated from implementation phase. Docs-only. Dual review at rev-0/1/2/3; internal-only confirmation at rev-4. **4 review revs, 8 review turns, 10 commits**.

**Deliverables**:
- `docs/prds/PRD-rejected-feature-state.md` (~1000 lines).
- `docs/adrs/ADR-031-rejected-feature-state-data-model.md` (~1050 lines).

**Two-opinion protocol scoreboard**:
- rev-0 dual: internal BLOCKED (8 findings — architectural traversal caught append-only-audit + confirm-upstreamed-escape-hatch design flaws), external APPROVED WITH NOTES (2 doc-accuracy). Supervisor: NEEDS REVISION.
- rev-1 dual: internal BLOCKED (5), external NEEDS REVISION (3 — empirical convergence with internal on F-INT-1 `post-apply.patch` overwrite + rules-count 5→6). Convergent architectural finding → supervisor reversed rev-0 adjudication, adopted content-hash mechanism.
- rev-2 dual: external APPROVED WITH NOTES (2 LOW "not required for ship", explicit clearance), internal BLOCKED (3 — split-adjudicated: sided with external on F-INT-R2-1 LOW convention, folded 2 completeness gaps).
- rev-3 dual: external APPROVED WITH NOTES (1 LOW cosmetic, reaffirmed clearance), internal NEEDS REVISION (1 MEDIUM — test 26 note-only reopen wording).
- rev-4 internal-only confirmation: APPROVED (test 26/26b locked orthogonal integrity paths; ADR test-count fixed).

**Finding-count convergence**: internal 8→5→3→1→0; external 2→3→2→1→carry.

**Key architectural decisions locked-in**: content-hash evidence (`{path, sha256}` lowercase-hex); post-implementation reject OUT OF SCOPE (deferred to future `PRD-feature-unapply`); exit-code envelope 0/1/2/3 (principle: 2 = pre-mutation validation, 3 = state-machine refusal); CLI shape with mandatory `--note` + optional `--evidence` + explicit `--actor`; actor precedence `--actor` > `TPATCH_ACTOR` > `git config user.email` > `"unknown"`; symmetric dependency invariant (both reject-blocks-if-dependents AND edge-creation-blocks-if-parent-rejected); reopen unbounded append-only with historical-evidence verification on every reopen.

**Range**: `8574ff3..377d103` (planning baseline). Amended `c6aaeb2` (rev-5 verb-collision fold, 2026-08-05, external-only APPROVED WITH NOTES).

**Rev-5 amendment (2026-08-05, docs-only, `c6aaeb2`)**: post-Cluster-F external review flagged `tpatch reject` verb-collision with pre-existing `tpatch reconcile --reject <slug>` flag (`cobra.go:2093`). Alternative 3 disposition: kept bare verbs, added ADR-031 D10 (naming disposition, 3 alternatives with rationale) + PRD §4.1 (intentional non-relationship, 4-point rationale, 5 mitigations) + PRD test 27 (`--help` cross-reference golden-string assertion). External rev-5 confirmation: APPROVED WITH NOTES, 1 LOW F2 residual (§4.1 point 2 imprecise precondition wording for `runReconcileReject`; reviewer explicitly deferred to Cluster F' pickup; non-overlap conclusion unaffected). Decision-point count D1-D10.

**Next**: Cluster F' implementation cluster from planning baseline `c6aaeb2` (includes rev-5 amendment). Touches state enum, status fields, validation (Rule 7), CLI (reject/reopen/status filtering + confirm-upstreamed guard), assets, SPEC.md, 27 tests. Does NOT touch `internal/workflow/reconcile.go` (orthogonal per ADR D6). Cluster F rev-5 F2 residual (§4.1 point 2 wording fix) picked up during Cluster F'.

## v0.13.0 — 2026-08-05 — first-class rejected feature lifecycle state (GH #6) ✅ SHIPPED

Feature release implementing planning baseline from Cluster F. **Cluster F' — 4 review revs (rev-0 → rev-3), 27 commits, range `c6aaeb2..70764a3`.**

**Deliverables** (implementation):
- `internal/store/`: `StateRejected` (11th `FeatureState`); `RejectionStatus` + `RejectionHistoryEntry` + `EvidenceRef` + `DivergenceDetail`; closed 7-value `RejectionReason` enum; `ResolveActor` 4-tier precedence; Rule 7 (`ErrRejectedParent` — rejects edges onto rejected parents); `RefreshFeaturesIndex` renders trailing `## Rejected` table.
- `internal/cli/`: `tpatch reject <slug> --reason --note [--evidence...] [--actor]`, `tpatch reopen <slug> --note [--evidence...] [--actor]` with historical-evidence verification; `status --include-rejected` opt-in filter + rejection-aware DTO; `next` rejection-aware output; `apply`/`reconcile`/`confirm-upstreamed` refuse on rejected; `amend --depends-on`/`feature deps add` refuse rejected-parent edges (exit 3).
- `SPEC.md` + all 6 shipped skill formats + `assets_test.go` parity anchors.
- Tests: PRD §9 27-item matrix (rejection_test.go, reject_test.go); +10 rev-1 regressions; +1 rev-2 dangling-symlink guard. **971 top-level PASS / 0 FAIL** at ship.

**Two-opinion protocol scoreboard**:
| Rev | Internal | External | Adjudication |
|---|---|---|---|
| rev-0 | BLOCKED — 6 findings (1 BLOCKING wire-schema, 3 HIGH, 1 MEDIUM, 1 LOW) | APPROVED WITH NOTES — 3 (1 MEDIUM convergent, 2 LOW) | NEEDS REVISION → rev-1 (internal-strict precedent invoked) |
| rev-1 | APPROVED WITH NOTES — 1 MEDIUM dangling-symlink | APPROVED — 0 findings | NEEDS REVISION → rev-2 |
| rev-2 | APPROVED — clean | APPROVED WITH NOTES — 1 LOW audit-label | NEEDS REVISION → rev-3 (0-residual discipline) |
| rev-3 | APPROVED — clean | APPROVED WITH NOTES — 1 INFORMATIONAL only | **SHIPPED** |

**Finding-count convergence**: internal 6→1→0→0; external 3→0→1→0 (INFO). Every rev closed strictly more than it opened.

**Cross-reviewer catch coverage**: internal caught the wire-schema BLOCKING (`FeatureStatus.RejectionHistory` schema divergence — action discriminator vs completed-cycle pattern, generic `actor` field vs PRD §6 `rejected_by`/`reopened_by`) that external's example-reading missed. External caught the exit-3 golden-string alignment (F-EXT-1), the Oxford comma (F-EXT-2), the audit-label taxonomy (F-EXT-Rev2-1), and the shared-helper reach note (F-EXT-Rev3-1) that internal's specification-focused reads did not surface. Two-opinion protocol continued to pull disjoint findings.

**Key implementation decisions preserved**:
- History schema (rev-1 F-INT-1 fold): `RejectionHistoryEntry` = completed cycle (reject half + reopen half), appended on reopen only. Live `Rejection` set by reject, cleared by reopen. `PriorState` retained as legitimate audit field (not the reopen target).
- Validation ordering (rev-1 F-INT-3 fold): evidence (path resolve + safety + hash) precedes state-machine check → exit 2 wins over exit 3 for combined invalidity.
- Exit 3 mapping (rev-1 F-INT-4/F-EXT-1 fold): `mapDependencyValidationError` at `feature_deps.go` + `amend --depends-on` boundary; PRD §8 golden string byte-for-byte.
- Dangling-symlink guard (rev-2 F-INT-Rev1-1): `os.Lstat` disambiguation on `EvalSymlinks` ENOENT; `DivergentReasonMissing` (rev-3 F-EXT-Rev2-1 refinement).

**Range**: `c6aaeb2..70764a3` (27 commits: 10 rev-0 impl + 8 rev-1 fold + 2 rev-2 fold + 1 rev-3 fold + 6 tracking).

**Rule 18 trailer**: verified on all 27 commits. Side Research md5 preserved: `b385fe622db9926f48861105239f113e`. `make wave-close-check WAVE_BASE=c6aaeb2`: 8/8 PASS at consolidation.

**Tag**: `v0.13.0` at `70764a3` (consolidation commit).

**Backlog for future clusters** (registered 2026-08-05 external user report):
- `prd-verify-post-commit-mode` MEDIUM — V8 `post_apply_patch_replay_clean` misleading remediation on already-committed features.
- `prd-no-upstream-mode` MEDIUM — local-only tpatch mode (sibling PRD).

## Cluster E-prime — 2026-08-05 — post-Cluster-E hygiene follow-up (Obs 1 doc + Obs 2 ALLOWLIST) ✅ SHIPPED

Tiny process-hygiene follow-up cluster closing two LOW observations from external's post-Cluster-E review. Single implementer, external-only rev-0 confirmation (proportionate protocol for cross-wave doc/config refinement on already-shipped mechanism).

- **Obs 1 LOW** (`4ac4743`) — `internal/testutil/gitpin.go` doc comment clarifies that `PinGitAutoGCOff` unconditionally sets `GIT_CONFIG_COUNT=1`, silently discarding any pre-existing `GIT_CONFIG_KEY_N/VALUE_N` env entries. Forward-compat guidance included. Mechanism unchanged.
- **Obs 2 LOW** (`aa34f3c`) — `.wave-close-allowlist` at repo root, 16 initial-seed entries covering current WIP whitepapers/PRDs/case studies. Makefile `[2/8]` gate step subtracts allowlisted entries from WARN list; prints `OK (N entries allowlisted)` when residual empty, `WARN: M untracked files not in allowlist` otherwise. AGENTS.md Wave-Close Checklist synced.

**Deferrals** (backlog, no fold): **E'-N1 LOW** — allowlist stale-entry bitrot is silent. Reviewer explicitly framed as "not required for this rev to ship". Two mitigation options recorded (active sub-check OR AGENTS.md pruning discipline). Fold when allowlist grows beyond initial 16-entry seed.

**Range**: `2281309..aa34f3c` (3 commits).

**Precedent extensions**: (a) external-only rev-0 confirmation validated for **cross-wave** hygiene-scope clusters (prior precedent was intra-wave only); (b) reviewer's "not required to ship" self-classification is now a recognized supervisor deferral signal, preventing the Cluster D "3-iteration on same clause" pattern from being re-invoked by LOW-severity docs on already-shipped mechanisms.

**Structural upshot**: `[2/8]` sentinel is no longer background noise; combined with Cluster E's `[8/8] go test` + cross-package `gc.auto=0` pin, wave-close gate signal is now genuinely actionable — every WARN or FAIL means something. Sets clean floor for Cluster F.

## Cluster E — 2026-08-04 — process housekeeping (F1 gate go test + F2 gc.auto pin) ✅ SHIPPED

Process housekeeping wave before Cluster F (v0.13.0 GH #6) generates high-throughput feature-close cycles. Two findings from external's post-Cluster-D review + 1 rev-1 fold. Single implementer, sequential. **1 review rev + rev-1 fold**.

- **F1 MEDIUM** (`6496d27`) — `Makefile` `wave-close-check` gains `[8/8] go test -count=1 ./...`; renumbered `[N/7]` → `[N/8]`; AGENTS.md Wave-Close Checklist synced. Fixes the "gate PASSes with red suite" blind spot empirically demonstrated at Cluster D HEAD `1bc2a25`.
- **F2 LOW** (`d8c8bb4`) — `gc.auto=0` env pin in `internal/cli/TestMain` via `GIT_CONFIG_COUNT/KEY_0/VALUE_0`. Root cause: unpinned `git commit` forks `git maintenance --auto --detach` background writer that races `t.TempDir()` teardown on `.git/{info,objects}` under `-p 8 -parallel 8` load. Verified via `GIT_TRACE2_EVENT=1`.
- **E-EXT-1 MEDIUM rev-1 fold** (`c1d86e9` + `b294d8c`) — extracted `internal/testutil.PinGitAutoGCOff()` shared helper; `TestMain` added to `internal/gitutil`, `internal/workflow`, `internal/store` (F1's `[8/8]` gates on these packages, so per-package pins are required — each `go test` runs a separate process). `internal/cli` refactored to use the helper. Same canonical-helper pattern as Cluster D rev-1 R1.

**Two-opinion protocol**: rev-0 dual (internal APPROVED, external APPROVED WITH NOTES 1 MEDIUM); rev-1 external-only confirmation (APPROVED WITH NOTES, 2 non-functional commit-message accuracy notes only). Range `1bc2a25..b294d8c` (6 commits: 2 rev-0 impl + 2 rev-1 impl + 2 tracking).

**Structural upshot**: The wave-close gate is now correctness-aware — dogfoods the full suite on every close. Combined with the cross-package `gc.auto=0` pin, gate signal is finally reliable: green means the suite is green.

**Precedent extensions**: (a) small process housekeeping wave dispatched **before** feature cluster is now a recognized cluster shape (Cluster C precursor to v0.12.1; Cluster E precursor to Cluster F). (b) Shared testutil helper pattern for cross-package test-infra fixes (extends Cluster D rev-1 R1 canonical-helper pattern to test infrastructure).

## Cluster D — 2026-08-03 — correctness housekeeping (8 items) ✅ SHIPPED

Correctness-and-docs cluster clearing the v0.12.1 backlog + two external-review folds. Single implementer, sequential per Cluster C rule 5 same-file-overlap discipline. Four review revs.

- **PRD-#3 N2 D10 fallback**: when `patch-generations.json` is absent (pre-ADR-024 features), derive touched_paths from `post-apply.patch` via canonical `gitutil.FilesInPatch` (aligns with manifest generator; rev-1 fix eliminated bespoke-parser divergence class on rename headers).
- **PRD-#3 N3**: dedupe multi-slug D10 migration hint via `migrationHintFired` gate — prints exactly once per run.
- **PRD-#3 S1**: legacy-mode stderr note when patch-id detector is silenced by `--cumulative-legacy`.
- **PRD-#4 F-4**: crash-recovery idempotency guard for `applyConfirmUpstreamedTransition` (append-then-save asymmetry). External Rule 20 verified: reverting the fix produces 3-chain regression; fix produces clean 2-revision repair.
- **GH #5 fast-path follow-up**: docs corrected across three revisions (rev-0 doc addition → rev-1 "present-empty not omitted" → rev-3 verbatim wording on retirement audit emitted by both `reconcile` and `reconcile confirm-upstreamed` payloads, both paths, absent via `omitempty`, not in `status --json`).
- **Wave γ LOW-γr15-N1**: `session summarize --json --write` D6 refusal now emits JSON error envelope to stdout with exit 1; plaintext path preserved for non-`--json`.
- **F1 fold** (post-Cluster-C external): `make wave-close-check` untracked-source glob extended to `docs/whitepapers/*.md` and `docs/state-of-the-art/**`. Surfaced 12 WIP files at close for operator disposition.
- **F2 fold** (post-Cluster-C external): navigational pointer added at `docs/supervisor/LOG.md` cite of rewritten SHAs `2934521`/`6facb68` to the mapping subsection so fresh-clone readers can resolve dangling references.

**Deferrals** (documented, no fold): D-INT-2 (`--from-revision <original>` post-crash "superseded" — PRD-#4 lines 180/259 document flag as CI/test override not recovery path); F-EXT-2 (concurrent invocation of same slug — not supported CLI scenario).

**Commit range**: `4868f68..42f85d7` (13 commits).

**Review protocol**: four revs — rev-0 (dual, split verdict, sided with internal), rev-1 (dual, internal caught first Rule 17 recurrence), rev-2 (external-only, caught second Rule 17 recurrence), rev-3 (external-only, verbatim prescriptive wording broke the pattern, APPROVED).

**Pattern documented**: three consecutive iterations each introduced a fresh Rule 17 residual on the same fast-path help clause. Broken at rev-3 by supervisor-prescribed **verbatim wording** rather than allowing implementer tweaks — precedent for "when a clause misfires ≥ 2 times, ship prescriptive text". Cluster C rev-3 shell fix + v0.12.1 F-INT-3-1 trailer template were the earlier precedents.

**Two-opinion protocol scoreboard**: Internal-only catches: D-INT-1 rename semantics divergence (real correctness gap), D-INT-3-R1 rev-1 audit-via-status false claim. External-only catches: Rule 20 verification of Item 4 idempotency, D-EXT-1 rev-2 "typically review path" false claim. Convergence: rev-0 "OMITS/ABSENT" totality on fast-path JSON. Protocol pulled its weight on both sides.

**Test count**: 907 → 916 (+9 regression tests). Full suite green. Wave-Close Checklist gate PASS at close commit.

## Cluster C — 2026-08-02 — process housekeeping (AGENTS.md + Makefile) ✅ SHIPPED

Docs-and-tooling-only cluster codifying two Cluster A follow-ups and the v0.12.1 parallel-implementer entanglement postmortem:

- **AGENTS.md Parallel-Implementer Discipline addendum**: five rules (glob-shaped stagers forbidden; cluster lead declares shared-surface set; reviewers scope by function name; post-hoc entanglement fixed via `git rebase -i`; **same-file overlap = hard trigger for sequential execution**, not parallel).
- **AGENTS.md Cluster State canonical field**: `**Cluster state**: <TOKEN>` in `docs/handoff/CURRENT.md` with terminal allowlist (SHIPPED / APPROVED / ACCEPTED / IDLE) and mid-cycle denylist. Enables mechanical parseability of the wave-close state.
- **AGENTS.md WAVE_BASE selection recipe**: `git fetch origin && git rev-parse origin/main` before dispatch, record SHA in dispatch brief and CURRENT.md.
- **Makefile `make wave-close-check`**: seven-check mechanical gate (working tree clean, untracked-source WARN, HEAD pushed with fatal fetch-fail, per-commit trailer walk across `WAVE_BASE..HEAD` with invalid-range/empty-range detection, canonical Cluster state field with exactly-one enforcement, gofmt, vet+build). Prints manual-items reminder banner.

Also shipped inline outside cluster (2026-08-02): **CI hygiene fix at `4619b55`** — `gitInitTestRepo` pinned to `-b main`, restoring CI green on `main` after five weeks of failing runs.

**Commit range**: `bb31872..870182d` (5 commits + CI-hygiene commit `4619b55`).

**Review protocol**: four revs — rev-0 (dispatch), rev-1 (external found 3 HIGH + 2 MEDIUM empirical false-passes), rev-2 (external found 1 HIGH duplicate-field parser bug), rev-3 (external found 1 BLOCKING grep-c shell bug), rev-4 (external APPROVED WITH NOTES + wave-close authorized). Internal APPROVED at rev-1 and rev-2; rev-3 and rev-4 were external-only cycles because each addressed a single external-caught empirical bug not benefiting from architectural re-review. Two-opinion protocol scoreboard: **external-only catches on every rev**, validating the adversarial pass earning rent even on a "small" docs/tooling cluster.

## v0.12.1 — 2026-07-31 — correctness fix pass (GH #3 + #4 + #5) ✅ SHIPPED

Post-v0.12.0 bug-fix cluster bundling three independent correctness findings:

- **GH #5 — `tpatch record` transactional round-trip validation.** Pre-fix, a round-trip failure printed a warning but exited 0 and mutated feature metadata. Fixed by hoisting `gitutil.ValidatePatchReverse` above the first `s.WriteArtifact`; on failure without `--lenient`, exit non-zero with a range-mode hint and no mutation. `--lenient` semantics unchanged. Regression: `TestRecordRoundTripFailure_Transactional` + `TestRecordRoundTripFailure_LenientPreserved` + `TestRecordRoundTripFailure_DefaultWorkingTree_Transactional` (rev-1 fold added the default-WT coverage).

- **GH #3 — multi-slug reconcile canonical safety.** Pre-fix, `reconcile A B C` derived incremental patches by subtracting previous cumulative canonicals, which cross-contaminated later features when canonicals were independent (scoped/claims/`tpatch land` era). Fixed per [`PRD-multi-slug-reconcile-canonical-safety`](prds/PRD-multi-slug-reconcile-canonical-safety.md) + [`ADR-030-multi-slug-reconcile-derivation-mode`](adrs/ADR-030-multi-slug-reconcile-derivation-mode.md): default OFF cumulative derivation (each slug uses its canonical `post-apply.patch` as-is); `--cumulative-legacy` opt-in re-enables the legacy path with `--exclude=.git` + residual-stanza filter + store-boundary refusal. `.git/**` never enters a feature patch (D4 diff-boundary + D5 store-boundary, defense-in-depth). D6/D7 flag propagation: DAG reorder (ADR-011 D9) and phase 1.5 canonical-reload (M17 Wave D) both skipped under `--cumulative-legacy`. D10 migration diagnostic emits an actionable hint when the default path hits phase-1 failure with prior-slug `touched_paths` intersection (rev-1 extended to the `reconcileFeature` err-return branch).

- **GH #4 — `tpatch reconcile confirm-upstreamed` gains a human-review path** per [`PRD-confirm-upstreamed-human-review-path`](prds/PRD-confirm-upstreamed-human-review-path.md). See CHANGELOG for the full contract; two-tier reachability (preferred `Reconcile.UpstreamRef` / `@{upstream}`, HEAD-ancestry fall-back with residual-risk warning), 5-row supersession safety matrix, superseding transition revision, retirement audit invocation preserved.

**Cluster arc**: rev-0 dispatch → three parallel implementers → six-reviewer dual pass (2 per PRD/ticket) → seven rev-1 findings folded (1 HIGH paperwork, 1 MEDIUM byte-identity, 1 near-blocking wording, 1 real tie-break correctness bug, 3 LOW hardening) → rev-1 dual confirmation three-way APPROVED.

**Two-opinion protocol scoreboard**: 30/32 across this cluster. Rev-0 external reviewers caught 4 findings internal missed (PRD-#4 F1 warning wording, PRD-#4 F2 tie-break bug, PRD-#3 external N1 D10 gap, GH #5 NB-1 hint mislabel). Internal caught PRD-#3 F-INT-3-1 HIGH trailer parse failure that external didn't. Protocol pulled its weight.

**Cross-implementer entanglement postmortem**: parallel implementers on shared `internal/cli/cobra.go` produced commit `d930963` (labeled PRD-#3 Slice 1+2) that also captured PRD-#4's `reconcileConfirmUpstreamedCmd` changes via a `git commit -a` sweep. Reviewers were briefed to scope by function/helper name, not commit boundary. Deferred to Cluster A's follow-up: parallel implementers should stage via `git add <path>` per-PRD and never `git commit -a` when a worktree hosts multiple concurrent implementers.

- **GH #3 — Wave A — canonical safety** ✅ ACCEPTED (three-way APPROVED rev-1 2026-07-31). Range: `d930963` (Slice 1+2 — cross-contaminated with PRD-#4) → `2bb3532` (Slice 3 `.git/**` guards) → `ba3b3b3` (Slice 4 D10, rewritten from `2934521` for trailer fix) → `84485c9` (Slice 5 status flips, rewritten from `6facb68`) → `9ea680a` (rev-1 N1).
- **GH #4 — Wave B — confirm-upstreamed human review** ✅ ACCEPTED (three-way APPROVED rev-1 2026-07-31). Range: `d930963` production + `52f0f70` tests → `061acea` (rev-1 F-1 + F1 + F2 + F-2).
- **GH #5 — Wave C — record transactional** ✅ ACCEPTED (three-way APPROVED rev-1 2026-07-31). Range: `cebc6b6` → `adb6ba3` (rev-1 NB-1 + NB-2).
- Test count 907 top-level PASS (v0.12.0 baseline 877 + 30 across cluster).

## v0.12.0 — 2026-07-31 — feature supersession + write-file safety + active-feature-session ✅ SHIPPED

Post-planning implementation cluster for GH #1 + ADR-027 F3, executed
as three sequential waves through v0.12.0. Wave γ produced two real
BLOCK-caliber external catches where internal reviewers APPROVED
(rev-0 D6 writer-scope, rev-1 SaveContextSummary ordering) — the
two-opinion protocol did load-bearing work on this cluster.

- **Wave α — schema + labels + reconcile suppression** ✅ (three-way
  APPROVED rev-1 2026-07-29; rev-0 required rev-1 for 4 findings —
  F-SEXT-1 HIGH missing `<slug>` on `superseded-by`, F-SEXT-2 HIGH
  alphabetical vs PRD-locked severity order, F-SEXT-3 MEDIUM multi-
  active-superseder not rejected, Internal F1 MEDIUM stale docs↔runtime
  contradiction)
  - Added `store.DependencyKindSupersedes = "supersedes"` as a third
    valid `depends_on[].kind` literal alongside `hard` and `soft`
    (ADR-011 D1 preserved). Validation, CLI parser, and all six
    shipped skill assets updated in the same commit (Slice 1 anti-drift).
  - Confirmed ADR-011 D2 `DetectCycles` is edge-kind-agnostic by
    construction; added regression tests covering mixed
    hard/soft/supersedes cycles, self-supersession, and reciprocal
    supersession (Slice 2).
  - Added four composable derived labels via ADR-011 D3 pattern:
    `superseded-by <slug>`, `active-superseder`, `stale-superseder`,
    `orphan-superseder`. Labels render in PRD §4.3 severity order in
    `tpatch status` DAG output (text + JSON) and are stripped from
    persisted `Reconcile.Labels` via the shared `stripDerivedLabels`
    helper (Slices 3 + R1 + R2).
  - Reconcile suppression (Slice 4 + R4): `RunReconcile` filters
    superseded-by-healthy-or-stale features from the default effective
    replay set (stale runtime flip per PRD §4.5.3); explicit slug
    reconcile emits a historical-feature warning note. V7
    (`runClosureReplay`) skips superseded hard parents from the closure.
    Orphan supersession does NOT mask the historical target.
  - Multi-active-superseder rejection (Slice R3): `store.ErrMultipleActiveSuperseders`
    fires from `ValidateDependencies` + `ValidateAllFeatures` with
    actionable ADR-020-style messages naming all peer slugs. Real
    production callers at `feature_deps.go` (add/remove), `cobra.go`
    (bulk surface), `verify.go` (V4).
  - Status flipped `Proposed` → `Accepted` on both
    [`PRD-feature-supersession`](prds/PRD-feature-supersession.md) and
    [`ADR-028-supersession-edge-model`](adrs/ADR-028-supersession-edge-model.md).
  - Range: dispatch `7081c62` → rev-0 `48399f4..480f90a` → rev-1 brief
    `d21b4b4` → rev-1 `5e6515d..e5e0091` → rev-1 dual review `763b926`.
    Final code HEAD: `e5e0091`. Test count 129 (baseline 99 at v0.11.3).

- **Wave β — `write-file` recipe safety** ✅ ACCEPTED (three-way concurrent
  APPROVED rev-1 2026-07-30; rev-0 dual review split — internal BLOCKED
  on F-B1/F-B2 vs supervisor-external APPROVED-with-INFO; supervisor
  adjudicated with verbatim ADR-029 D6 + PRD §7.2 text and sided with
  internal reading; rev-1 folded 2 BLOCKING + 1 MEDIUM + 2 LOW plus the
  user-external Wave β verdict 3 additional doc corrections at
  consolidation — F1 MEDIUM `tpatch verify` help stale V0-V9 claim,
  F2 LOW stale "remaining nine" comments, F-INT-β-r1-1 LOW ROADMAP:615
  Slice 3 description)
  - `preimage_hash` + later-touch per
    [`PRD-write-file-recipe-safety`](prds/PRD-write-file-recipe-safety.md)
    and [`ADR-029`](adrs/ADR-029-write-file-recipe-safety.md).
  - Slice 1 — schema field `PreimageHash *string` on `RecipeOperation`
    + `preimage_hash` documented across all 6 shipped skill surfaces +
    new parity anchor in `assets/assets_test.go` (schema + docs in one
    commit; anti-drift lesson from Wave α rev-0 F-SEXT-2).
  - Slice 2 — apply-time preimage precondition precheck with ADR-029
    D3 all-or-nothing semantics; sentinel errors
    `ErrWriteFilePreimageMismatch` + `ErrWriteFileLaterTouch`;
    ADR-029 D1/D2 canonical `sha256:<64 lowercase hex>` byte hash;
    ADR-029 D4 legacy nil-preimage warn-and-proceed; ADR-029 D8
    no-source-body diagnostics; apply CLI surfaces warnings on
    stderr with `⚠` prefix.
  - Slice 3 — path-level later-touch detection using PRD §4.2's
    preferred deterministic artifact (`patch-generations.json.
    touched_paths`) with recipe-op-path fallback; **apply-time
    warn-class per ADR-029 D6 and PRD §7.2** (rev-1 R1 reverted the
    rev-0 refusal-class tightening after supervisor adjudication);
    deterministic slug ordering (PRD §5 note 4).
  - Slice 4 — supersession coupling per PRD-feature-supersession §4.5 /
    ADR-029 D7: superseded features downgrade drift severity from
    Error to Warning-with-note while STILL reporting drift; inherits
    Wave α R4 runtime flip (stale-superseder still downgrades);
    active superseder itself remains hard-reject; path-safety never
    downgraded.
  - Slice 5 — CHANGELOG amendment, PRD-write-file-recipe-safety
    Proposed→Accepted, ADR-029 Proposed→Accepted, ADR README
    status column update.

- **Wave γ — active-feature-session** ✅ ACCEPTED (three-way concurrent APPROVED rev-1.5 2026-07-31; rev-0 dual review split — external BLOCK ×5 Critical+HIGH+MEDIUM vs internal APPROVED-WITH-NOTES ×1 HIGH+3 LOW, zero overlap, supervisor sided external; rev-1 folded all 10 findings; rev-1 dual review split again with external Critical residual F-EXT-γ-1 on SaveContextSummary ordering; rev-1.5 preflighted `EnsureLocalIgnoreContract` at top of `runSessionSummarize` when `opts.Write == true`; user-external parallel verdict APPROVED with F1 LOW unpushed backlog)
  - `tpatch session {start,stop,list,summarize,purge}` command group
    + `.tpatch/local/capture/` local buffer lane per
    [`PRD-active-feature-session`](prds/PRD-active-feature-session.md)
    and [`ADR-027`](adrs/ADR-027-capture-context-privacy-boundary.md).
  - Slice 1 — storage lane + six-mandate refusal contract (PRD §4 D6)
    with detached-worktree fixtures + `git check-ignore` effective
    verification (mandate 5) + `LocalIgnoreRefusal` typed error.
    `tpatch init` amendment adds `.tpatch/local/` to `.gitignore`
    (mandate 1) or refuses with mandate 2 message.
  - Slice 2 — session cobra group + lifecycle (D1/D2/D4/D13/D14) +
    idempotent start (D1.5) + single-active invariant + deterministic
    `session list --json` (D14 + §8.15) + all 6 shipped skill assets
    updated in the same commit (Rule 15 parity guard).
  - Slice 3 — D11 redaction contract (§5 D11 + §8.13): ten forbidden
    content classes, boundary invariant proof (raw bodies never cross
    local→committed), refusal on all-scrubbed (§8.12: prior committed
    summary byte-identical).
  - Slice 4 — record `--with-session` + `--from-session` opt-in
    promotion (§6 D15 + §8.7 + §8.8) + cross-feature isolation
    boundary via `store.LoadSession` slug/manifest agreement check
    (§7 D18).
  - Slice 5 — CHANGELOG amendment,
    `PRD-active-feature-session.md` `Proposed`→`Accepted`, ROADMAP
    status flip to Rev-0 landed.
  - Range: dispatch `561e6de` → rev-0 `7c77723..d842697` → rev-1 brief
    `0cb5382` → rev-1 `3936e99..441428f` → rev-1 internal LOG `8eced6c`
    → rev-1 adjudication `c8b1b0c` → rev-1.5 `274fbb6` → rev-1.5 dual
    LOG `87648a6`. Test count 877 top-level PASS (rev-1.5, +12 net
    over rev-0's 865; +2 net over rev-1's 875).

## v0.12.0 planning artifacts — paper-only PRD/ADR pair landed ✅

Post-v0.11.3 parallel dispatch of three PRDs + two ADRs closing GH
issues #1 and #2's follow-up planning gaps. All at `Proposed` status
awaiting implementation cluster kickoff.

- **Stream A — `PRD-active-feature-session`** ✅ (three-way APPROVED
  2026-07-29, zero adversarial findings)
  - Draft at [`docs/prds/PRD-active-feature-session.md`](prds/PRD-active-feature-session.md).
  - Locks ADR-027 F3 (D1 local-buffer path softness) to Option A
    `.tpatch/local/capture/` with six-mandate ignore-before-write
    refusal contract in §D6 — user-external verified as "correct and
    unusually rigorous reading of the ADR precondition."
  - Defines session lifecycle, storage lane, promotion boundary with
    D3 redaction gate, and a new `tpatch session {start,stop,list,
    summarize,purge}` command group (explicitly declared NEW).
  - 500 lines, 5 clusters as D1-D19, 25 acceptance criteria.
  - Blocks: PRD-agent-event-log, PRD-record-context-summary,
    PRD-ide-capture-hooks, PRD-git-hook-capture-guards,
    ADR-capture-metadata-branch.

- **Stream B — Issue #1 PRD-pair + ADR-pair** ✅ (three-way APPROVED
  2026-07-29, zero adversarial findings)
  - PRD 1: [`PRD-feature-supersession`](prds/PRD-feature-supersession.md)
    (259 lines, 5 clusters, 12 acceptance criteria) — extends ADR-011
    dependency graph with `depends_on[].kind: "supersedes"` third edge
    kind. Preserves ADR-011 D1 storage, D2 cycle detection algorithm,
    D3 composable label pattern, D4 hard/soft semantics.
  - PRD 2: [`PRD-write-file-recipe-safety`](prds/PRD-write-file-recipe-safety.md)
    (233 lines, 4 clusters, 13 acceptance criteria) — adds
    `preimage_hash: <sha256>` field to `write-file` operations
    (v1 mandatory) + later-touch detection (v1 mandatory). Safeguards
    1/4/5 from GH #1 deferred to v1+.
  - ADR-028: [`supersession-edge-model`](adrs/ADR-028-supersession-edge-model.md)
    (D1-D8 lock).
  - ADR-029: [`write-file-recipe-safety`](adrs/ADR-029-write-file-recipe-safety.md)
    (D1-D8 lock; raw `sha256:<hex>` deliberately distinguished from
    record-identity `pg_/re_/rr_<12hex>`).
  - Cross-PRD bidirectional references close the main coherence risk
    of splitting one GH issue into two PRDs.

**Cluster process artifacts** (non-shipping):
- Parallel dispatch of paper-only PRDs across disjoint files worked
  cleanly — no collisions in `docs/handoff/CURRENT.md`, no reorder in
  `docs/adrs/README.md`, no gate regressions. 1,584 insertions, zero
  production code.
- 20 dispatch-brief carry-forward rules still binding.
- 17 consecutive rev cycles at three-way concurrence at final
  acceptance.
- Full per-stream snapshots archived to
  [`docs/handoff/HISTORY.md`](handoff/HISTORY.md).

## M18+ — Future

- Cost tracking and token budgeting
- Multi-repo orchestration
- Web dashboard
- Recipe modernization (`feat-recipe-schema-expansion`, `feat-record-autogen-recipe`)
- Parallel feature workflows
