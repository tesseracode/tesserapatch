# Current Handoff

## Status

**Cluster state**: APPROVED

**2026-12-10T18:53Z, v0.23.0 tagged; tag CI publishing (U16-145).**
Release-check passed 9/9 on tracking-only `78c42117`; the annotated
`v0.23.0` tag (`827836f2`) points there and is pushed. Tag CI run
`48620839008` publishes the GitHub Release after its test jobs pass.
Confirm the Release body matches the CHANGELOG, then flip the cluster
state to SHIPPED. U16-144's time is corrected to 18:48Z.

**2026-12-10T18:48Z, v0.23.0 release approved by the operator (U16-144).**
Release-check runs on this tracking-only tag commit against gated
`66e05ee3`. Only on PASS is the annotated `v0.23.0` tag created and
pushed; tag CI then publishes the GitHub Release from the CHANGELOG
after its test jobs pass.

**2026-12-10T16:10Z, attempt 4 PASSED; v0.23.0 Mac gate green (U16-143).**
Rev14 seal 2 ran once on `66e05ee3`: admission 07:44:29Z, completion
11:02:25Z. Status passed, gate exit 0, 0 retries, 39/39 commands,
mechanical gate PASS. S7AQ (command 09) passed in 465 s. Telemetry
shows zero swap-outs and zero swap growth, pressure level 1 only.
The local SSH session dropped at 08:56Z; the result was read from host
evidence afterwards, with no retry. Evidence is
`gate-attempt-4/host-evidence.tar` (`240699e9…`). Release-check, the
`v0.23.0` tag and publication await operator approval; none was run.

**2026-12-10T07:42Z, rev14 seal 2 approved; deploying attempt 4 (U16-142).**
The independent review returned APPROVED WITH NOTES with no open P1 or
P2 (`runner-review-rev14-seal2/report.md`, `48b56c8a…`). P1-1 is closed
and all five fixture entries passed once without retries. The supervisor
deploys the approved seal-2 pins once: dry install, install, preflight
and one attached gate, capture before 10:47Z and admission before
11:00Z, hard stop 16:00Z. No pushes during the gate, no retry; if the
link drops, inspect host evidence read-only. No release-check, tag or
publication.

**2026-12-10T07:29Z, rev14 seal 2 complete; independent review running (U16-141).**
The bounded retry-predicate repair is sealed (delivery `5e620041…`,
launcher `4eeb8215…`, deploy `ff9017ac…`). All five fresh fixture entries
passed once without retries: 121, 25, 10, 18 and 121 tests, including
64 refusal subcases across both records and all four entry paths.
Dry install exited 0; nothing is deployed. Rejected seal 1 and earlier
evidence are preserved. A fresh reviewer started at 07:25:50Z and must
approve these exact pins before deployment. Its synchronous tool request
timed out, but the child is running; do not launch a duplicate.
Capture remains before 10:47Z; no release-check,
tag or publication.

**2026-12-10T07:10Z, rev14 seal 1 rejected; retry-predicate repair (U16-140).**
The independent review returned NEEDS REVISION with one P1. The shared
finished-state check accepts spent rev11 and rev13 records whose
`automatic_retries` field is missing or nonzero. The real host records
hold integer `0` (verified read-only at 07:09Z). Rev14 is being resealed
in place, with a strict present-integer-zero predicate, refusal fixtures
and fresh validation, and seal 1 is preserved. A new independent review
is required. Nothing has been deployed. Capture remains before 10:47Z;
no release-check, tag or publication.

**2026-12-10T06:50Z, rev14 sealed; independent review in progress (U16-139).**
Rev14's full-suite fixture failed twice at test 14. The fixture froze
the whole process table, defeating production's fresh liveness recheck.
The exact cause of the two historical missing-path observations remains
unknown. A correction restricted to this fixture was approved at 06:29Z.
Rev14 was sealed at 06:46Z after all five fixture entries passed on
their first attempt under fresh evidence paths (delivery `ad229d74…`,
launcher `3ba652bb…`, deploy `38703f3c…`). Production policy is
unchanged, and the failed evidence is preserved. An independent review
is due by 08:15Z; deployment needs its approval. Capture remains before
10:47Z; no release-check, tag or publication.

**2026-12-10T06:06Z, attempt 4 authorized; rev14 in preparation (U16-138).**
The operator authorized attempt 4 to start now. A restart over SSH was
not possible (`sudo` needs a password), so the Mac keeps its boot. The
window runs to a hard stop at 16:00Z, with capture before 10:47Z and
admission before 11:00Z. Rev14 is rev13 rebound to new paths and bounds.
It needs an independent review and then deploys once. No release-check,
tag or publication.

**2026-12-10T02:55Z, host remediation without restart (U16-137).** At
the operator's request, the supervisor quit Docker Desktop and OneDrive
over SSH. Their leftover user processes received SIGTERM after identity
checks. The Mac was not restarted. Idle free memory rose from 4,305 to
5,370 MiB, and the compressor footprint fell from 1,365 to 986 MiB
(ON gate03 passed at 959 MiB). Attempt 4 still needs a window and a
reviewed rev14. No release-check, tag or publication.

**2026-12-10T02:45Z, attempt 3 stopped by the swap-out guard in S7AQ; no retry (U16-136).**
Rev13 ran once on `66e05ee3`. Commands 01–08 passed. At 02:41:02Z,
5 min 53 s into S7AQ (command 09), ADR-052 stopped the run after a single
312 MiB swap-out burst. No test failed, and there were 0 retries. Rev11
stopped the same way, so Photos was not the decisive factor (this
corrects U16-129). The working hypothesis is that compressor state has
accumulated on the 62-day boot. The evidence tar has sha256
`ac53775b…8970`. There is no gate pass. Another attempt needs host
remediation, a new window and a fresh reviewed runner. No release-check,
tag or publication.

**2026-12-10T01:03Z, rev13 approved; gate attempt 3 deploying (U16-135).**
Independent review approved rev13 (delivery `99c54166…19d1`) with notes
and no blockers. It is deploying once, unattended over NetBird, on
`66e05ee3`, with capture before 05:17Z and admission before 05:30Z.
Do not push to main until the gate ends. No release-check, tag or
publication.

**2026-12-10T00:30Z, unattended attempt-3 window via NetBird; rev13 in preparation (U16-134).**
The window runs from 00:30Z to a hard stop at 10:30Z. Rev13 uses the
NetBird route, captures before 05:17Z and is admitted before 05:30Z. M1
is accepted and Photos is paused. It needs an independent review, and no
in-window operator answer is needed. No release-check, tag or
publication.

**2026-12-10T00:25Z, rev12 approved but expired undeployed; no attempt 3 (U16-133).**
The independent review approved rev12 with notes, and the supervisor
accepted its MED note M1 (a recycled process-group false refusal). The
operator's laptop left the home LAN, so the sealed route could not
resolve. The operator chose to return and signal, but the answer arrived
at 00:23Z, after the 22:32Z capture cutoff. Nothing ran on the Mac. There
is still no gate pass for `66e05ee3`, and any further attempt needs a new
window, a rebound rev13 and a route decision. No release-check, tag or
publication.

**2026-12-09T18:12Z, rev12 sealed; independent review in progress (U16-132).**
Rev12 was sealed at 18:07Z: delivery `636747ec…6363`, launcher
`7afd8be1…3f61`. All its fixtures passed once. One authorized deviation
replaces the exact origin/main match with a tracking-only ancestry check
against `ca1d457f`. The review report is due by 20:15Z. Nothing is
deployed yet; no release-check, tag or publication.

**2026-12-09T17:52Z, attempt 3 window authorized; rev12 in preparation (U16-131).**
The new window runs from 17:45Z to a hard stop at 2026-12-10T03:45Z.
Rev12 must be sealed and independently reviewed, with capture before
22:32Z and admission before 22:45Z. Photos analysis must be paused
first. One attempt only; no release-check, tag or publication.

**2026-12-09T17:40Z, attempt 3 chosen; awaiting a new window (U16-130).**
The operator approved a third attempt under a fresh, reviewed rev12, with
Photos analysis paused. The approval arrived after the 15:43Z hard stop.
Nothing has started. A new window with explicit start and stop times is
needed. No release-check, tag or publication.

**2026-12-09T08:10Z, attempt 2 stopped by a resource guard; no gate pass (U16-129).**
At 08:03:14Z, ADR-052's guard stopped the gate because more than
128 MiB was swapped out in 30 seconds. Shard `^TestS7AQ.*$` was running
and Apple's Photos analysis was active. By then the eight commands
before it had passed with no test failures, including shard 1 and the
umask-sensitive packages. Neither the product nor the runner failed.
The one authorized attempt is spent. A further attempt, or any change
to the ADR-052 policy, needs an operator decision. No release-check,
tag or publication.

**2026-12-09T06:23Z, rev11 approved; deploying the one attempt (U16-128).**
Independent review approved the exact rev11 seal with five LOW notes and
no blockers (159 of 159 fixtures). The host passed a read-only check at
06:22Z. Do not push to main while the gate runs. If the session drops,
read `RUN/attempt-result.json` on the host; never rerun.

**2026-12-09T06:10Z, sealed rev11 runner in independent review (U16-127).**
All five local fixture runs passed. The release gate on `66e05ee3` has
not restarted. If review approves this exact delivery, start capture
before 10:00Z and admit the one authorized attempt before 10:13Z.

**2026-12-09T05:55Z, runner defects stopped attempt 1; one more attempt authorized (U16-126).**
Attempt 1 produced no verdict on `66e05ee3`, for two reasons. The runner
let umask 077 reach the tests, and it mistook an NTP clock correction
for a reboot. Both defects are reproduced and fixed in rev10. Rev11
re-bounds rev10 to the operator's extended window (hard stop
2026-12-09T15:43Z) and reaches the Mac over the LAN while NetBird is
down. Exact-head CI passed. Rev11 awaits independent review. No tag or
publication.

**2026-12-08T19:05Z, gated SHA landed; Mac runner in review (U16-125).**
`66e05ee3` is the exact gate target on main. Its [hosted CI](https://github.com/tesseracode/tesserapatch/actions/runs/48134491638)
is running. The Mac gate has not started: its sealed rev9 runner needs
independent approval, deployment, preflight and fresh ambient capture.

**2026-12-08T18:50Z, A3 source approved and landed for the gate (U16-124).**
Independent review approved `40963614` for landing with three LOW
release-note notes, fixed in `c7056150`. This commit is the gated
source. The guarded serial gate is pending; no tag or publication.

**2026-12-08T18:38Z, v0.23.0 landing and gate authorized (U16-123).**
Integrate A3 `4951f823` with `78f6b159` in a clean checkout, leaving
the primary checkout's WIP untouched. Include the v0.23.0 CHANGELOG and
its release pin before the gate. This is a new bounded window, not a
renewal of the #17 evidence run. No tag or publication is authorized.

**2026-12-08T12:44Z, #17 evidence complete (U16-122).** On `4951f823`
the advisory Windows inventory finished in 24m06s. All 299 failing
top-level tests, and all 636 failure names including subtests, also
failed on the exact main base. The blocking A3 step passed every required
leaf. [Draft #31 closed without merge](https://github.com/tesseracode/tesserapatch/pull/31#issuecomment-7517327046);
the branch is retained. A3 has not landed and no release was made.

**2026-12-08T11:12Z, #17 policy reviewed; hosted evidence next (U16-121).**
Rev-21 was approved with nine LOW notes. Candidate `4951f823` incorporates
the follow-ups without changing the reviewed workflow or the product.
The remaining question is whether the advisory inventory completes within
its 40-minute package timeout on this head and shows only known failures.

**2026-12-08T10:48Z, #17 change committed and under review (U16-120).** Candidate
`59c7a1e8` (local, on `6c76e1c0`) adds the exact inventory skip, its
guards and ADR-013 rev-21. Targeted CLI, AVP and workflow guards, native
and Windows vet, and build passed under the lock (logs in
`bin/a3-r3-integration/r4-logs/u16-118/`). A fresh reviewer is checking
it; hosted evidence follows on a draft PR.

**2026-12-08T10:37Z, operator ratified U16-98; #17 option A approved;
extension to 17:31:52Z (U16-117–U16-119).** The operator accepted the
Windows argv refusal (refuse rather than risk false equality). Rev-18–20
can therefore be accepted on the candidate. Option A adds an exact
`-skip '^TestA5Windows$'` to the allowed-failure #17 inventory only.
Next: rev-21 on the candidate, then a fresh review and hosted evidence.
No release, landing on main, release gate or tag is authorized.

**2026-12-07T12:43Z, R4 candidate evidence complete; awaiting operator
ratification (U16-116).** [Final CI](https://github.com/tesseracode/tesserapatch/actions/runs/47807334210)
passed all five test jobs on `6c76e1c0`; release skipped. The Windows A3
gate passed all 464 required cases and 28 optional ones. Its test took
1244.89 s, beyond the former 20-minute limit. The separate #17 inventory
still timed out. [Draft #31 closed without merging](https://github.com/tesseracode/tesserapatch/pull/31#issuecomment-7482382824);
`a3/r3-integration-ci` retains the candidate. No release gate, tag or release.

**2026-12-07T11:10Z, candidate `1a3a7caa` green; review follow-ups in CI
(U16-113–115).** All five test jobs passed, including all 34 new Windows
leaves; release skipped. R4-h and the A3 step timeout each received
APPROVED WITH NOTES. Draft #31 now tests `6c76e1c0` (run `47807334210`),
which includes the 40-minute timeout and test-only hardening. No product
or GH #17 inventory change since the green head. No merge or release.

**2026-12-07T10:01Z, diagnostic #33 complete (U16-112).** The targeted
Windows tests passed except for six documented A5-T75 capability skips.
Skipping only the duplicate `TestA5Windows` let the GH #17 inventory
finish in 34:20; it still exited 1. Recommend that change outside R4,
subject to ratification. On candidate #31 the separate blocking A3 step
passed in 16:45 under its original limit; the full run is still pending.

**2026-12-07T09:40Z, A3 Windows step timeout (U16-111).** At `02444d89`
the blocking A3 Windows step used 1090 s of its 20-minute timeout, and
R4-h's leaves project to about 1200 s. `950d5347` (local, on `1a3a7caa`)
raises it to 40 minutes with the guard updated; every `ci.yml` guard
passes and fresh reviewer `4681c660` is due 10:15Z. Run `47790949606`'s
A3 step reports about 10:03Z.

**2026-12-07T09:33Z, `02444d89` green on every hosted job; candidate in CI
(U16-109–U16-110).** Run `47777079958` passed every job: Ubuntu and
macOS `test` (258 `ok` each), S7 observers 12/12 on both, and every
Windows blocking step, including the A3 native leaves. The non-blocking
GH #17 Windows inventory no longer completes: `internal/workflow` hits
its 40-minute timeout, partly because it reruns `TestA5Windows` (1090 s),
so A5-T75 never ran there. Throwaway draft PR #33 (run `47789321899`)
measures the inventory without that rerun; changing the GH #17 step needs
an ADR amendment and the operator's ratification. Candidate `1a3a7caa` is
on PR #31 (run `47790949606`), the first hosted run of the R4-h leaves.

**2026-12-07T09:15Z, reviews approved; R4-h integrated; ADR rev-20
(U16-106–U16-108).** The R4 code review (`a06e9368`) of
`7cb83894..02444d89` returned APPROVED WITH NOTES with no findings
(36/36 external mutations killed, all 460 leaves pass, product boundary
unchanged). The rev-19 contract review (`ec266100`) returned APPROVED
WITH NOTES with three LOW notes; rev-20 `1a3a7caa` applies them and
renames the seam-list method to `closeObject` (doc guards 11/11). R4-h's
five test commits are integrated as `5f08a249` (local three-platform vet,
registry guards, `TestA5Windows` 676 pass, 0 fail, 9 skip); fresh delta
reviewer `7911e37f` is due 11:45Z. Candidate `1a3a7caa` (`a3/r4-cand`)
goes to hosted CI once run `47777079958`'s macOS `test` job finishes.
Rev-18 to rev-20 stay PROPOSED until the operator ratifies U16-98.

**2026-12-07T08:04Z, R4 `02444d89` green on every shard so far (U16-105).**
Hosted `929d5422` passed every shard on Ubuntu and macOS except PIB-445,
and every Windows blocking step, including the A3 native leaves. Locally
on `02444d89`, the shards hidden behind PIB-445 pass (S7 observers
AM-AX; `test` shards 13–24). Code reviewer `a06e9368` is reviewing
`7cb83894..02444d89` (due 11:00Z). Rev-19 contract reviewer `ec266100`
is due 10:00Z; R4-h `b32cfa4c` is due 11:30Z. Hosted run `47777079958`
tests `02444d89` on draft PR #31.

**2026-12-07T07:40Z, PIB-445 fixed by rename (U16-104).** Hosted CI for
`929d5422` (run `47770742092`): on Ubuntu, the S6 shard, PIB-431, T141(c),
ACL63 and S7 shards A–AX now pass. Both Ubuntu jobs failed only on the
S7 PIB-445 D9 source guard. Its name-based call graph followed the
builtin `close(ch)` in `spinner.go` to R3's `windowsRootMeta.close`
(`syscall.CloseHandle`). `02444d89` renames the raw-seam method to
`closeObject`; the guard is unchanged and passes locally, with vet on
three platforms, build and all `TestA5Windows` leaves. The local S7
observer shards are running.

**2026-12-07T07:19Z, R4 candidate `929d5422` on draft PR #31 (U16-102).**
`a3/r4` (integration checkout, 16 commits over `7cb83894`) holds:
- T141(c), ACL63 and the S6 restructure;
- an RGAS5 fix for my own `9b8cc93f` regression;
- R4-g's 10 test commits;
- the T118 probe test;
- Windows argv fail-closed (product, pending operator ratification) with its test fixes;
- ADR rev-18 (PROPOSED).

Local format, three-platform vet, build, gitutil, guards and all
`TestA5Windows` leaves pass. Hosted CI, rev-18 contract review
(`43002d94`) and R4-h G4/partials implementer (`b32cfa4c`, due 11:30Z)
are running.

**2026-12-07T06:42Z, R4 implementation under way (U16-100).** The operator
ratified U16-85–U16-96 at 06:39Z. ACL63 is a test-only budget fix (exactly
3 config reads). T141(c) is a test-only fixture fix (U16-99). S6, T118 and
Windows-argv investigations are still running.

**2026-12-07T06:12Z, R4 window open until 16:00:00Z (U16-97).** The
operator chose: T118 → narrow expected-only `git_version` ADR exception
(host probe before any shim, V01–V07 retained); T141(c) → ADR reading
first; S6 → minimize, then restructure R3, else bound the analyzer without
weakening S6. ACL63 is an operator question (pre-A3 config budget ≤1; R3
test ≤2; Linux observed 3), not a decision. U16-85–U16-96 await
ratification. Investigators run first; one Go test process at a time
(`bin/.go-test-lock`). Release only if every gate passes; pause by 15:45Z.

**Previous window (2026-11-30), superseded status follows.**

**23:16Z, bounded wiring-r6 continuation: A3 is not accepted.** The resumed
request supersedes U16-95's deferral for the three comparator assertions
only (U16-96). Implement them on the isolated r5 integration checkout and
obtain a fresh independent delta review, including the affected package
if time permits. The 23:40:52Z stop and no-gate/no-release boundary remain.
R4 has four product
blockers:
- T141(c) and ACL63 on Linux (U16-90);
- an S6 analyzer stack overflow that crashes `internal/cli` on macOS,
  Linux and Windows and explains the S7 failures (U16-94). The local probe
  traced the crash to `runAnchoredClosure`'s new deferred closure; why the
  closure causes it is not proven (U16-95);
- five new R3 tests that fail in the Windows full suite (U16-95).

A3's blocking native Windows step passed at `befcc00`. Test-only wiring-r5
(`395edbd4`, pushed to the evidence branch; hosted run `46534304333` not
yet harvested) returned NEEDS REVISION with three P1 coverage gaps, so
wiring-r6 at local `7cb83894` (not pushed) passed independent review
`94457711` (APPROVED, test delta only; LOG 23:38Z).
G1–G10, integration N1, NEW-1/NEW-2 and the T118
`git_version` contract question (U16-93, needs operator ratification)
remain open. PR #31 is closed without merging. No product changes have
landed on `main`. No gate, tag or release this window (U16-55/U16-73).

#25 overnight fix window authorized 2026-11-29T09:20Z: review an ADR-013
Amendment 5 (slice A3) contract first, then implement. Release v0.23.0
only if contract and code review, exact-head CI, the serial gate and
`make release-check` all pass. No candidate, tag or Mac gate yet. ON
acceptance applies to `2fd0eea` only; prior handoff is in HISTORY.
**New unattended authorization:** 2026-11-30T07:40:52.483Z through
2026-11-30T23:40:52.483Z (16 hours from the operator's message).
This supersedes the old schedule-based release deferral. Continue design,
implementation, review and release validation within the new window,
without waiting for operator decisions; record each question and decision
for review on return. Release remains conditional on every gate. Pause by
23:40:52Z and preserve unfinished changes and evidence: no discard or
rollback without the operator's later permission.

## Active Task

- **Task ID:** #25 A3 — historical closure explained by recorded landings
- **Milestone:** Post-v0.22.0 (target v0.23.0)
- **Description:** Earlier: reproduce the refusal, document an interim
  procedure, record operator decisions (done). Now: reviewed contract,
  implementation, negative matrix, pinned downstream rerun and a gated
  release. Fix stays inside D13 arbitration; E6, V8 current and #26
  selection unchanged.
- **Assigned:** 2026-11-29. Investigation WAVE_BASE
  `2c239e83e3322ae23da63bdc23230f1db17f08d5`; fix-cluster WAVE_BASE
  `f91e7e5bcc4898603b4598e3ad27591d95d124f4`.
- **Status:** ADR-013 Amendment 5 (D46–D57) rev-2 PROPOSED at `16a8df1`
  answered review 1 (F1–F9), but the fresh delta review returned NEEDS
  REVISION (LOG 2026-11-29T21:35Z): N1 HIGH macOS Unicode path
  arguments, N2 MED inherited Git repository selectors, N3 MED
  invalidation of inherited explanations, N4–N6 LOW. Rev-3 from the
  original designer (LOG 2026-11-29T22:10Z) answers N1–N6. It adds the
  `repository-selection` token (21 tokens) and T51–T61. Its fresh delta
  review returned NEEDS REVISION (LOG 2026-11-29T22:17Z): R3-1 HIGH
  lossy D18/V10 path lookups, R3-2 HIGH `WildmatchLiteral` byte loss in
  the E-series replay, R3-3 MED shadow-only config selection, R3-4 HIGH
  reuse of a withdrawn proof under `--all`. Rev-4 (LOG
  2026-11-30T07:35Z) answers R3-1–R3-4, adding `non-ascii-path` and
  `context-invalidated` (23 tokens) and T62–T68. Its fresh delta review
  returned NEEDS REVISION (LOG 2026-11-30T08:09Z): R4-1 HIGH all-ASCII
  pathspec-magic and non-canonical paths still reach lossy D18/V10
  lookups; R4-2 MED ordinary fail-fast sets the sticky latch; R4-3–R4-7
  LOW. Rev-5 from the original designer is delivered (LOG 08:28Z),
  addressing R4-1–R4-7 under U16-4–U16-8. It adds
  `non-canonical-path` (24 R29 tokens) and T69–T77, with ordinary
  fail-fast discards local rather than sticky. It is pinned and pushed
  at `e6b70c2`. Its fresh independent review returned NEEDS REVISION
  (LOG 08:51Z): R5-1 HIGH canonical ASCII case aliases still read as
  absent and turn V10's new-file veto into a false pass (executed on this
  Mac, including a released native RunVerify control); R5-2 LOW cite
  precision. U16-11 and U16-12 decide the fix (LOG 09:05Z): an A3-only
  `path-alias-hazard` refusal (25 tokens), using host-independent tree
  and spelling checks plus a real-filesystem absence witness. Rev-6 is
  delivered (LOG 09:34Z), with T78–T95 and 25 R29 tokens. U16-13 permits
  its two declared deviations (eager W1 capture and tightened skeleton
  suffix matching) to proceed to fresh independent review, not to
  implementation. Fresh reviewer `34a3162a` returned **NEEDS REVISION**
  at `4c3c9b3` (LOG 09:54Z). R6-1–3 HIGH: sparse materialization can
  miss a preimage, nested E6 can consume an unchecked pass, and a
  snapshot failure can publish provisional evidence. Rev-7 is pinned
  at `975da48`. Fresh independent reviewer `ddba3808` returned **NEEDS
  REVISION** (LOG 10:55Z): R6-1–R6-3 HIGH are closed, but R7-3 MED
  remains — a Windows root handle retained across D47 retention blocks
  cleanup, same-owner pruning and T101's replacement controls. R7-1
  and R7-2 are LOW. U16-19–U16-22 (LOG 11:00Z) direct contract rev-8:
  phase-scoped handles, released advisory shape for B4/B8/B11 and
  wording fixes. Rev-8 (`9f09ac5`, T1–T125) returned **NEEDS REVISION**
  from `efcca628` (LOG 11:16Z). Between-phase handle retention is fixed;
  W1's unresolved pre-open directory identity (HIGH) and the public
  boundary for final-prune errors (MED) block implementation. U16-23–U16-26
  direct a bounded rev-9 correction, including two test clarifications.
  Rev-9 (`5b8e256`, T1–T131) returned **NEEDS REVISION** from
  `b5bd3a8e` (LOG 11:42Z). The lazy W1 comparison and the public
  final-prune boundary are fixed. Blocking: non-unique Windows legacy
  file IDs can authorize equality (HIGH), and a retained finalizer can
  prune a newer same-owner allocation (HIGH). U16-27–U16-32 direct a
  bounded rev-10, with a 13:45Z approval checkpoint for any gate.
  The original designer delivered rev-10, pinned at `9479633`
  (A5-T1–A5-T138). Reviewer `b492105a` returned **NEEDS REVISION**
  (LOG 12:15Z). The Windows ID source and W1 recheck are sound. Blocking:
  cleanup can remove a known replacement at A's path (HIGH), and final
  D47 revalidation can accept answers from another worktree at that path
  (HIGH). U16-33–U16-40 direct a bounded rev-11; the original designer
  (`7b622a0e`, LOG 12:17Z) delivered it, pinned at `2bcc767`
  (A5-T1–A5-T141). Fresh reviewer `0d4db7ad` returned **NEEDS
  REVISION** (LOG 12:47Z): cleanup and receipts are fixed, but the
  registration reads can decide outside the identity bracket (HIGH).
  U16-41–U16-46 directed a bounded rev-12 to the same designer
  (`02af2e9a`, LOG 12:48Z). It is pinned at `5b6bbea` (A5-T1–A5-T143).
  Fresh reviewer `1a10d55f` returned **NEEDS REVISION** (LOG 13:10Z):
  the registration bracket is fixed, but the spelling preflight misses
  case aliases (MED). U16-47–U16-50 direct a bounded rev-13 to the same
  designer (`51eec98b`, LOG 13:10Z). Rev-13 is pinned at `9fc4b9f`.
  Fresh reviewer `f5e69d70` returned **NEEDS REVISION** (LOG 13:29Z):
  the lexically cleaned root-common can differ from Git's physical
  common directory, letting a foreign registration bind (HIGH).
  U16-51–U16-55 directed a bounded rev-14 to the same designer
  (`f062d81d`, LOG 13:31Z). Rev-14 is pinned at `f486d0f`. Fresh
  reviewer `e90c62ed` returned **NEEDS REVISION** (LOG 13:51Z): a frozen
  positive root-common check lets a foreign registration bind after a
  between-allocation metadata change (HIGH). U16-56–U16-60 direct a
  bounded rev-15 to the same designer (`d05f7229`, LOG 13:52Z). Rev-15
  is pinned at `f31f96f`. Reviewer `03c9e7fd` failed with a provider
  error and no verdict; fresh reviewer `9279f09b` returned **NEEDS
  REVISION** (LOG 14:15Z): five MED findings (m9 oracle, two publishing
  outcomes, two owners for malformed establishment, Windows raw-operand
  forms, lazy establishment anchor) and two LOW. U16-61–U16-66 direct a
  bounded rev-16. The designer delivered (`8f1105a5`); rev-16 is pinned
  at `ff6e9b3`; fresh reviewer `4876b444` returned **NEEDS REVISION** (LOG
  14:32Z): R15 closed; two MED test-contract fixes (m10 oracle, T144(c)
  cleanup postconditions) and two LOW. U16-67–U16-70 direct a bounded
  rev-17, delivered by `2c20d5fb` and pinned at `262949c`. Fresh reviewer
  `1e3a547c` returned **APPROVED WITH NOTES** (LOW only, LOG 14:44Z);
  U16-71 applied both notes and **accepted Amendment 5 at rev-17**.
  The CI implementer (`17debc13`) delivered at 15:15Z. The patch passes
  `git apply --check` but is held unapplied until a complete product
  delivery (first handback incomplete at 18:32Z). Native Windows results and
  independent code review are pending (U16-72, LOG 15:16Z). U16-73 keeps
  release content out of this candidate. The shared checkout carries
  unstaged product edits; commit tracking only by explicit path.
  **No v0.23.0 gate this window** (the 13:45Z approval checkpoint passed);
  contract and candidate work
  continue toward an unreleased, CI-green candidate.
  Implementation is authorized (U16-10, U16-71).
  A premature isolated implementation dispatch (`7448bc67`) was stopped
  at 08:16:52Z; U16-9 is rescinded (LOG 08:17Z). Its worktree and any
  changes remain preserved. Reconcile them only after a fresh independent
  contract approval; do not start a replacement implementation meanwhile.
  Read-only inspection found that worktree clean at `61877ba`, without
  additional commits.
  Runner rev7 passed independent review with notes and old-Mac readiness:
  116/116 fixtures, fresh baseline and both smokes passed (LOG
  2026-11-29T21:09Z). This validates the runner, not a product candidate.
  Window-only rev8 (LOG 2026-11-30T07:55Z) passed fresh independent
  review, APPROVED WITH NOTES with two LOW notes (LOG 08:05Z). Fresh
  old-Mac remote readiness passed on its first attempt (LOG 08:25Z):
  116/116 fixtures, a fresh 61-sample baseline and both guarded smokes,
  using `bfc5a84` as a smoke reference only. No full gate is authorized
  until the product prerequisites pass.

## Operator Decision — A3 explaining features

On 2026-11-29 the operator selected **allow fully proven recorded edits,
with or without a hard edge**. Every touching landing must still have
exact evidence and an ordered byte/mode proof. This only sets the A3
historical-closure candidate boundary; A1/E1–E6 current-anchor rules are
unchanged.

**Amendment 5 operator confirmations (2026-11-29T10:30Z).**
1. **Bounds:** accept 1024 walk / 512 footprint / 32 touching / 512 X
   paths as v0.23.0's fixed values. Follow-up: user-adjustable bounds.
2. **Walk start (follow-up):** the user may choose which of M's recorded
   exact landings starts the walk; every later commit must still be
   proven. No trusted or skipped history.
3. **Report:** schema 1.4 with `closure_explanations` plus the mandatory
   warning. No migration or backfill command: confirm on the pinned case
   that upgrading alone clears the historical `parent-landing-drift`.
   1.3 readers keep working (additive field).
4. **Walk algorithm:** linear first-parent walk with one batched
   `diff-tree`; no bisection (it cannot prove every touching commit).
5. **Shallow clones — changes the draft:** attempt the proof when the
   needed commits are present. Proposed soundness condition for the
   revision: refuse (`shallow-boundary`) if any walked commit after L is a
   shallow boundary commit; L's own tree suffices; D42's shallow "no"
   stays R14b-undetermined; the report discloses the shallow repository.
6. **HEAD moves:** withdraw the explanation, R30 and `snapshot-unstable`.
7. **Explaining X:** applied/active, exactly once landed, current
   generation for v0.23.0. Follow-up: opt-in flag admitting
   `upstream_merged` X, still with exact evidence and the full byte proof,
   reported distinctly.
8. **Release plan:** ship core A3 as v0.23.0. While its candidate is in
   CI, contract, review and implement the three follow-ups in the same
   window; if everything passes, release v0.23.1 including any CI fixes.
9. **A3 and E6 (2026-11-29T20:15Z, review F3):** A1/E6 promotion may
   accept a descendant whose own verify passed only through an A3
   explanation, but the parent's overlap result must disclose the
   descendant's explanations. Other E6 conditions are unchanged; a
   descendant that A3 refuses still fails E6 as before.
10. **Git repository selectors (2026-11-29T21:40Z, delta review N2):**
    A3 refuses with a new reason whenever a repository-selection
    variable (`GIT_DIR`, `GIT_COMMON_DIR`, `GIT_INDEX_FILE` and similar)
    is set, so the result stays today's `parent-landing-drift`. The
    existing shadow-index defect is filed as #30 and is outside v0.23.0
    and v0.23.1.
11. **Non-ASCII paths (2026-11-30T07:20Z, delta review R3-1):** A3
    refuses whenever a path it depends on contains a non-ASCII byte, so
    those features keep today's `parent-landing-drift`. Shared D18
    identity and V10 lookups are not made byte-exact. The pinned
    downstream footprint is ASCII-only.
12. **Unattended continuation (2026-11-30T07:40:52.483Z):** authorize
    16 hours of continued implementation/review rounds and release
    validation, through 23:40:52.483Z. Decide questions autonomously and
    record question, answer and rationale instead of waiting. Earlier
    product choices and all release/resource gates still apply. Pause at
    the deadline, preserving all work; no discard or rollback.

### Autonomous decisions for operator review

- **U16-1 — validation bounds:** use a separately reviewed immutable
  window-only runner revision: start 07:40:53Z, admission cutoff
  19:25:52Z, workload hard tail 23:25:52Z on 2026-11-30, reserving
  15 minutes for shutdown, evidence and handoff before the overall pause.
  Preserve the four-hour tail and ADR-052 guards. Question, alternatives
  and rationale are recorded in LOG's 07:40:52Z authorization entry.
- **U16-2 — runner preservation:** retain historical detection names,
  require fresh review/readiness rather than inherit old approvals,
  preserve recurrence evidence without weakening assertions, and keep
  digest manifests acyclic. Questions, answers and rationale are in LOG's
  07:55Z delivery entry.
- **U16-3 — readiness reference:** rev8 readiness uses `bfc5a84` for the
  fixture clone and both smokes (smoke reference only, not a candidate),
  matching rev8's reviewed local evidence. See LOG 08:06Z.
- **U16-4 — ASCII lossy paths (R4-1):** refuse rather than repair; keep
  `non-ascii-path` and add `non-canonical-path` (24 tokens) for a leading
  `:`, `/` or `./`, a trailing `/`, and empty, `.` or `..` segments.
- **U16-5 — latch (R4-2):** only observed instability latches; ordinary
  fail-fast discards stay local with D53's shape.
- **U16-6 — relative config (R4-3):** A3 refuses relative
  `GIT_CONFIG_GLOBAL`/`GIT_CONFIG_SYSTEM` as `repository-selection`.
- **U16-7 — glob bytes:** admissible, with a documented superset argument
  and a fail-closed control.
- **U16-8 — retained shadows (R4-6):** disclose cost and the
  cross-process prune race; no nonce-qualified owners in v0.23.0.
  Questions, answers and rationale for U16-4–U16-8: LOG 08:09Z.
- **U16-9 — RESCINDED:** early implementation was dispatched at
  08:15:39Z (previously mistimed as 08:20Z) and interrupted at 08:16:52Z.
  Worktree isolation did not satisfy contract-before-implementation.
  Preserve the branch, checkout and changes; the earlier decision is not
  authority to continue.
- **U16-10 — restore the contract gate:** no implementation or replacement
  implementer before fresh independent APPROVED / LOW-only-notes contract
  review. Then pin the approved revision and reconcile any preserved work
  before continuing. Questions and rationale: LOG 08:17Z.
- **U16-11 — path aliases (R5-1, Q1/Q2):** A3 refuses with
  `path-alias-hazard` when, in any tree materialized into or standing in
  for an execution context, a relied-on path has an ancestor sibling with
  the same ASCII fold or a matching non-ASCII skeleton, or a non-directory
  or link component. It also refuses platform spellings: `\`, `:`, a
  trailing dot or space, `~` plus a digit, DOS device names or a `.git`
  fold. Byte-distinct relied-on paths with the same fold collide, and the
  real-filesystem witness must find every tree-absent path and prefix
  absent before replay. No context is admitted on GOOS or
  `core.ignorecase`. U16-7 narrows only for `\`. Shared D18, V10 and
  replay are unchanged.
- **U16-12 — cite precision (R5-2, Q3):** tighten `674-692` to
  `674-683` and adjust its ledger row; keep the historical pin.
  Questions, alternatives and rationale for U16-11–U16-12: LOG 09:05Z.
- **U16-13 — rev-6 deviations:** permit read-only W1 capture before
  arbitration (consumed only if A3 triggers) and the tighter skeleton
  suffix rule to proceed to independent review. This is not contract
  approval. Full ordinary-report/exit/Git-process-count parity remains
  required by T95; helper-level evidence is not a substitute. Question,
  alternatives and rationale: LOG 09:34Z.
- **U16-14–U16-18 — rev-7 direction (LOG 09:54Z):** require positive
  presence/type as well as absence in confined physical observations;
  bind evidence to each contributing allocation and phase in both
  directions of E6; withhold publication until admission completes and
  witness the post-reset state; compose the platform checks, account
  for actual costs and require blocking Windows leaf evidence. Revise
  all nine findings and obtain fresh independent approval before code.
  The LOG records each question, decision and rationale.
- **U16-19–U16-22 — contract rev-8 direction (LOG 11:00Z):** open and
  close the observation root separately in each phase (W1/W2/W3), keep
  only immutable records and a handle-backed W1 identity, and close
  every handle before replay, reset, consumers or prune (R7-3). Make
  injected root-loss/replacement leaves mandatory everywhere, real
  links optional, and native Windows removal/replacement plus a
  handle-release control mandatory. B4/B8/B11 return the released
  `fail()` value at the first provisional skip (R7-1); fix the
  A3-capable wording and dormant lexical cost (R7-2). Same designer,
  then a fresh independent review. "Contract rev-8" is not runner rev8.
- **U16-23–U16-26 — contract rev-9 direction (LOG 11:16Z):** resolve
  the initial no-follow identity before opening; distinguish a proven
  change from missing identity evidence. Keep final-prune failure
  observable to its cleanup owner, not a new public verify failure.
  Split pre-/post-skip T101 and limit T95 fault injection to dependency
  reads. Original designer revises; fresh independent review before code.
- **U16-27–U16-32 — contract rev-10 direction (LOG 11:42Z):** Equal
  needs a supported, distinguishing ID (Windows `FileIdInfo` via
  a stdlib lazy-DLL binding, else local refusal). Only affirmative
  loss or change latches D54. A retained finalizer removes only its
  captured path, never a newer same-owner allocation. Restore W1's
  pre-read pathname check (at most ten observations). Make T127
  adapter-sensitive. Approval after 13:45Z means no gate this window.
- **U16-33–U16-40 — contract rev-11 direction (LOG 12:15Z):** Cleanup
  removes only with positive ownership evidence: valid allocation tuple,
  no observed loss, and a fresh Equal check right before the unchanged
  pruner. Otherwise it removes nothing. The leftover cost and the
  check-then-delete residual are disclosed. No receipt claims removal
  (`prune-completed`). Publication-time D47 checks are bound by identity
  brackets and Git's own top-level and git-dir report (one A3-only
  `rev-parse`). Mutations are assigned to the guard or behavioral leaves
  by layer. T95 keeps D47 identical across arms. Local root failures use
  the existing D53 roles. New rows start at T139. The 13:45Z checkpoint
  stands.
- **U16-41–U16-46 — contract rev-12 direction (LOG 12:47Z):** All
  registration reads (`commondir`, backlink) happen inside the
  Equal-to-Equal bracket, in one fixed order. A noncanonical trusted
  caller spelling is an inconclusive local refusal without a loss flag,
  and A3 is disclosed as unavailable under such roots. A publishing-time
  Local names the failing context through the existing consumer-veto
  rendering and withdraws the whole A3-assisted assessment (no R25, R27
  or R30), with a report-wide fallback. T118 states the 1.3 → 1.4 lift.
  T98's counter is W-only, and acquisition Local uses the D47 local
  diagnostic. New rows start at T142. Draft by 13:05Z, hard limit
  13:12Z; the 13:45Z checkpoint stands.
- **U16-47–U16-50 — contract rev-13 direction (LOG 13:10Z):** The
  spelling preflight also requires an exact byte match of every path
  component among its parent directory's entries, which catches case
  and Unicode-normalization aliases. A miss is `noncanonical-root`, a
  read error is `identity-unavailable`; both are local with no loss
  flag. m7's oracle is T141(e′) plus (g). All three rev-12 deviations
  are accepted. Draft by 13:20Z, hard limit 13:24Z; the 13:45Z
  checkpoint stands.
- **U16-51–U16-55 — contract rev-14 direction (LOG 13:29Z):** Keep
  the caller-spelled root-common, but also run `EvalSymlinks` on the
  uncleaned gitfile target and target-plus-`commondir` strings; each
  must equal its cleaned counterpart byte for byte, else a local
  `noncanonical-root` (errors: `identity-unavailable`). Add m9 and
  T142(b′) healthy and foreign variants. Fold R13-2–R13-4 in place
  (inventory wording, alias and NFD-floor disclosures, host-independent
  Windows volume classifier, one listing per distinct parent). Draft by
  13:42Z, hard limit 13:48Z. No v0.23.0 gate this window.
- **U16-56–U16-60 — contract rev-15 direction (LOG 13:51Z):** Never
  reuse a positive root-common result. Inside every binding bracket
  (admission and each publishing consumer), after step 6 and before the
  last Equal, re-read the caller's gitfile and `commondir`, re-run the
  uncleaned `EvalSymlinks` check, and require the fresh common directory
  to equal the retained root-common. Treat any failure after a positive
  establishment as root instability: D54 run latch, unpublished
  assessments withdrawn, no allocation loss flag, cleanup on its own
  fresh Equal. Add m10 and T144 (between-allocation, same-bytes and
  retained-consumer cases), Git-compatible CR/LF framing, and the
  D56/T137 order fix. Draft by 14:08Z, hard limit 14:15Z.
- **U16-61–U16-66 — contract rev-16 direction (LOG 14:15Z):** m9's
  symptom becomes its real first divergence (6a refuses; latch). A
  publishing 6a refusal renders D54 instability (R30, snapshot-unstable);
  U16-43 supplies only the withdrawal scope. Establishment is pinned in
  the root constructor before capture; its malformed/mismatch result is
  local and frozen, while the same condition at 6a is root-sticky. Raw
  gitdir/`commondir` operands are classified before prefixing, refusing
  Windows drive-relative and rooted-without-volume forms, and Git v2.36.0
  reader bounds are inherited. T144 gains a comparison-(ii) leaf,
  read-error, form-change and reader-bound controls; residual wording is
  limited to the sampled interval. Draft by 14:32Z, hard limit 14:40Z.
- **U16-67–U16-70 — contract rev-17 direction (LOG 14:32Z):** m10's
  oracle is its first bracket divergence only (drop "R25/R27 appear");
  restore T144(c)'s fresh Equal, captured-path dispatch,
  `prune-completed` receipt and independent absence check; price cost as
  file reads with bytes proportional to length; reword the candidate
  guarantee to "present at the step-6 registration read".
- **U16-71–U16-73 — acceptance and implementation (LOG 14:44Z):** accept
  Amendment 5 at rev-17 with R17-1 (cleanup locator) and R17-2 ("up to
  two" constructor reads) applied editorially; dispatch parallel product
  and CI implementers on disjoint files (product target 19:45Z, hard
  20:15Z; CI target 16:45Z, hard 17:15Z); no CHANGELOG release section or
  release pin in this candidate (draft kept in the CI implementer's
  private `bin/` directory).
- **U16-74–U16-75 — first product handback (LOG 18:34Z):** preserve the
  64-file partial product patch at `bin/a3-impl-rev17-first-handback/`;
  do not integrate it as a candidate. Product revision and isolated T95
  and T118 comparators are due by 20:15Z; independent review of the
  frozen partial delivery is due by 19:15Z.
- **U16-76 — independent gap review (LOG 18:46Z):** NEEDS REVISION on
  the frozen first handback. Prioritize ordinary acquisition/admission,
  all reached capture phases and panic-safe finalization; then proof
  evidence/cache bindings, raw identity outcomes and independent native
  case guards. Do not treat later edits as reviewed by this report.
  Evidence: `bin/a3-first-handback-review/`. Deadlines unchanged.
- **U16-77 — comparator handback (LOG 19:31Z):** hold
  `bin/a3-comparator-r2/delivery-20261130T1930Z/comparator.patch`
  (`0ae15562…4226`) for integration. Count it only after product hooks
  and real lifetime fixes pass all 43 required leaves without the private
  overlay.
- **U16-78–U16-79 — R2 handback (LOG 20:19Z):** withhold the candidate;
  preserve `bin/a3-product-r2-frozen/product.patch` (`fb398d08…c2fd`).
  Reviewer `66be97c2` checks R2 separately from supervisor diagnostic
  integration in `bin/a3-r2-integration/`. Keep the initial 42/43 result;
  do not change the forward-mode oracle without explaining the discrepancy.
- **U16-80 — R2 review NEEDS REVISION (LOG 20:43Z):** R2 stays withheld.
  Bounded R3 to the product thread: F1, F2 (mandatory), F5, then F3/F4;
  port the reviewer's assertions; hard handback 22:10Z to
  `bin/a3-product-r3/`. G1–G10 residual work stays open.
- **U16-81 — T95/forward (LOG 20:43Z):** comparator-oracle error. Product
  `overlap = !overlapNested` before evidence classification matches ADR
  3622–3633; keep it. `bin/a3-r2-integration/wiring-r2.patch` carries the
  corrected oracle (A5-T95 7/7 on macOS).
- **U16-82–U16-83 — CI-selector guard (LOG 20:47Z):** fail-closed rewrite
  of `a3CountTopLevelSelections` in the integration clone
  (`ci-guard-followup.patch`, 12 new mutants). Fresh reviewer `bd79ad91`
  checks it and `wiring-r2.patch` (hard 21:50Z). Neither is pushed.
- **U16-84 — integration review APPROVED WITH NOTES (LOG 20:58Z):**
  `bd79ad91` confirmed the oracle fix (mutation-sensitive), T95/T118
  43/43 and the guard (75/75, 12 mutants rejected). Both patches are
  accepted for integration. N3/N4 are LOW (S7 covers them). N1 (no test
  proves the envelope is built before evidence classification) is a
  T95/T117 test gap to close after R3.
- **U16-85 — `a3NewRunState` seam (LOG 20:58Z):** accepted as a
  behaviour-neutral production variable owned by the product candidate;
  the final code review must confirm no non-test assignment. Fallback if
  T118 is read strictly: a test-only constructor, no production edit.
- **U16-86 — R3 frozen and under review (LOG 21:20Z):** R3 claims F1–F5
  fixed (367 macOS leaves, full gitutil+workflow PASS). Frozen at base
  `1e10818`: `bin/a3-product-r3-frozen/product.patch` (`3700dfc3…5749`,
  78 paths). Fresh reviewer `73f63828`, hard 22:25Z. G1–G10 still open.
- **U16-87 — integration CI evidence (LOG 21:34Z):** R3 integration
  (comparator re-registered via typed bindings, `wiring-r3.patch`
  `e4a39bdb…`) is green on macOS, including the CI A3 step's own script
  (410 leaves, 403 required). Hosted CI runs on draft do-not-merge PR #31
  (branch `a3/r3-integration-ci`, commit `3b9ad9c`, run `46518164516`)
  for native Windows/Linux evidence. Not a candidate; close #31 after.
- **U16-88 — wiring-r3 review (LOG 21:35Z):** fresh reviewer `6801bf8a`
  checks the typed-binding comparator registration; hard 22:25Z.
- **U16-89 — wiring-r3 NEEDS REVISION (LOG 21:44Z):** dispatch-only
  mutants M10–M12 stay green (the T95 wrapper can run the ordinary
  comparator; the release wrapper can run one case under every name;
  `--all` order is inferred from the fixture slug). Supervisor fixes the
  receiving comparators as `wiring-r4`; a fresh delegate re-checks.
  Run `46518164516` finishes before any PR-branch push.
- **U16-90 — hosted CI findings; wiring-r4 pushed (LOG 22:05Z):** run
  `46518164516` failed all 28 T118 release leaves on `git_version` only
  (2.55.0 goldens, 2.56.1 runners) and, on Windows, the injected
  not-a-directory leaves of T87/T100/T133/T134 (Go's Windows `ENOTDIR` is
  `ERROR_PATH_NOT_FOUND`, i.e. not-found). Both are test-oracle defects,
  fixed test-only in `befcc00` (delta `4edb2016…`) with the U16-89
  identity/mode/order checks; fresh reviewer `750e1102` re-checks by
  23:10Z; run `46523201881`. **Linux-only R3 product blockers for R4:**
  `A5-T141/real/c-other-worktree` (inode reuse defeats `a3BindContext`
  replacement detection) and `TestACL63_InvocationBudget` (root+shadow D47
  queries, 3 > 2). U16-89's wait-before-push is superseded (all A3 jobs
  had finished).
- **U16-91 — frozen product R3 APPROVED WITH NOTES (LOG 22:09Z):**
  all five original R2 findings closed on macOS. Require NEW-1 (P2,
  binding guard can trust the wrong callback) before candidate acceptance;
  carry NEW-2 (LOW, unpinned separation of E6 expectations) into R4.
  Neither result clears the Linux blockers or approves PR #31.
- **U16-92 — S7 Ubuntu remains unresolved (LOG 22:12Z):** failed PR
  job `142199336168` reports 13 missing markers and PIB-431 RUN=1,
  PASS=0. Main's matching S7 job `142205233815` at `5e7c6c6e` passed
  despite the enclosing run's later cancellation. This does not establish
  an unrelated failure or clear the PR. Await the existing candidate run;
  if it recurs, capture nested JSON and exit diagnostics on Linux before
  assigning a cause or changing budgets.
- **U16-93 — wiring-r5; T118 byte-parity escalated (LOG 22:50Z):**
  re-check `750e1102` returned NEEDS REVISION (two P1 comparator false
  passes, P2 T118 `git_version`, two LOWs). Local `395edbd4` (test-only)
  rejects equal `--all` indices and checks each single run's observed
  mode, `failed_at` and exit; it also replaces `befcc00`'s GOOS-branched
  not-a-directory helper, which T94's source guard rejected on hosted
  Ubuntu, with one platform-neutral error. The whole `internal/workflow`
  package passed on macOS (1,031 s). P2 is a contract gap: escalate a
  narrow expected-only `git_version` exception (or a live same-Git
  comparison) for operator ratification; do not self-ratify. Reviewer
  `8266b3c8` re-checks r5. Before any PR push, run each affected whole
  package.
- **U16-94 — S6 analyzer overflow (LOG 22:50Z):** `internal/cli` failed
  in both PR runs (omitted by U16-90/92) with a >1 GB stack overflow in
  the S6 analyzer while it modeled tracked production sources; R3's nine
  new `internal/workflow` files are tracked in the integration but
  untracked in the shared checkout, and no R3 round ran `internal/cli`.
  S7's PIB-431 uses the same path; its RUN=1/PASS=0 signature on Ubuntu
  and macOS fits a crashed child. R4 blocker on every platform running
  `internal/cli`; no skip or budget change. A3's blocking native Windows
  step passed at `befcc00`.
- **U16-95 — wiring-r5 disposition, Windows evidence, probe (LOG
  23:11Z):** reviewer `8266b3c8` returned NEEDS REVISION on `395edbd4`.
  N05/N07 are closed and the portable error injection is sound. Three P1
  coverage gaps remain: the clean current anchor, cold/warm memo order,
  and the parent's use of E6. Wiring-r6 (the reviewer's assertions plus a
  fresh review) is deferred to the next window. r5 is pushed to the
  evidence branch; hosted run `46534304333` is unharvested. Windows job
  `142217469054`: the blocking A3 step passed (two optional T142 skips).
  The full suite hit the same S6 overflow and, against main's baseline,
  added five new R3 test failures (A5-T64/T65/T66/T41/T75) plus one
  unclassified RGAS5 failure. The local S6 probe traced the crash to
  `runAnchoredClosure`'s new deferred save/restore closure; the cause is
  a hypothesis, not proven. PR #31 is closed without merging.
- **U16-96 — bounded wiring-r6 continuation (LOG 23:16Z):** the resumed
  request supersedes the comparator deferral only. Local `7cb83894`
  adds 19 lines in the integration comparator: require the clean current
  V8 anchor; check the child's cache presence/pass before the parent,
  independently of warm-up dispatch; require the parent's actual E6
  promotion by the expected child. Existing assertions are retained.
  Six affected authentic leaves passed in both comparator families
  (18.478 s); the patch is sealed in `bin/a3-r3-integration/wiring-r6/`.
  Fresh review/full-package validation remains required before any push.
  Reviewer `94457711` is dispatched on the exact r6 commit, due by
  23:38:30Z; report under `bin/a3-wiring-r6-review/`. The parent runs no
  concurrent Go workload.
  No production changes, gate, release or PR reopening; stop by 23:40:52Z.
- **U16-97 — operator answers; R4 window (LOG 2026-12-07T06:12Z):**
  operator decided T118 (narrow ADR exception), T141(c) (ADR reading
  first) and S6 (minimize, restructure R3, else bound analyzer); asked why
  ACL63 needs a third config read (pre-A3 ≤1). New window 06:10Z–16:00Z.
  Isolated investigators first, then R4 from `7cb83894` with fresh reviews.
- **U16-98 — CI/Windows classification (LOG 06:24Z):** r5 hosted run
  `46534304333` adds nothing new (S6 overflow is a real mutual recursion;
  S7 follows from it; T141(c)/ACL63 Ubuntu). Windows T64/T75/T41 are
  test-fixture defects; RGAS5 is pre-existing on main. T65/T66: Windows
  argv turns 0xFF into U+FFFD, so the released overlap replay can compare
  a lookalike path (pre-existing since v0.22.0). Recommend fail-closed
  with ADR text and contract review; operator ratification pending.
- **U16-99 — T141(c) (LOG 06:28Z):** ADR reading supports a fixture
  guarantee: Linux reused A's deleted inode, which is AE3's disclosed
  ID-reuse residual, not a (c) substitute. R4 takes the test-only patch
  (hold A renamed aside; assert distinct tuple; refuse at first Equal)
  plus a one-sentence T141 clarification, batched into ADR rev-18.
- **U16-100 — ratification; ACL63; R4 starts (LOG 06:42Z):** operator
  ratified U16-85–U16-96 and approved code work. ACL63 is budget-only:
  promisor + root D47 + one per admitted shadow = exactly 3 (macOS hid the
  third via the `/var` alias refusal). R4 branch `a3/r4` from `7cb83894`;
  one isolated implementer owns NEW-1/NEW-2/N1/G1–G10 test gaps.
- **U16-101 — S6 restructure adopted (LOG 06:48Z):** R3's named result
  exposed a pre-existing S6 analyzer selector cycle. `runAnchoredClosure`
  now returns unnamed and attaches `ex` via `withExec`/`publish` on every
  post-allocation return (`e8a038d4` on `a3/r4`). Analyzer guard is a
  later follow-up; R4 code review covers the restructure.
- **U16-102 — R4 integration; Windows argv and T118 adopted on the
  candidate (LOG 07:19Z):**
  - RGAS5's failure was my `9b8cc93f` (CWD after GIT_INDEX_FILE), not
    pre-existing; fixed in test (`199713c7`).
  - R4-g applied (10 test commits; DONE NEW-1/NEW-2/N1/G1/G7; partial
    G2/G3/G5/G6/G10; G4 open).
  - T118 probe test applied (`e4af1e97`).
  - Windows argv fail-closed product (`7413f7e9`) and tests (`12bbb9ab`)
    applied on the candidate only; operator ratification is still needed
    before any release.
  - ADR rev-18 (`929d5422`) batches U16-97/98/99, PROPOSED.
  - PR #31 reopened as a draft for hosted CI.
- **U16-103 — rev-18 review NEEDS REVISION; rev-19 drafted (LOG 07:32Z):**
  - Reviewer `43002d94`: 0 P1/P2, 1 MED, 4 LOW.
  - R18-1 (MED): rev-18 shifted `trailers.go` cites for `7413f7e9` only,
    so they matched no pin and rewrote historical read records.
  - Rev-19 `c4e191ac` takes option (a): restore every `f0bd7ba` cite,
    qualify the pin statements, label new cites at `7cb8389`.
  - It also closes the four LOW wording points (R18-2–R18-5).
  - Doc guards 11/11 pass. Fresh rev-19 reviewer `ec266100` is due 10:00Z.
  - Rev-19 is pushed only locally (`a3/r4`), so the hosted run for
    `929d5422` is not cancelled.
- **U16-104 — PIB-445 fixed by renaming the raw-seam method (LOG 07:40Z):**
  - Hosted `929d5422` on Ubuntu: main, AVP, S6 and S7 A–AX shards pass.
    Both Ubuntu jobs fail only `TestS7PIB445DoctorD9SourceGuardAndWrongInput`.
  - Cause: the guard resolves calls by name. `spinner.go`'s builtin
    `close(ch)` reached R3's `windowsRootMeta.close`, which calls the
    forbidden `syscall.CloseHandle`. The S6 crash had hidden it.
  - Fix `02444d89`: rename the seam method `close` to `closeObject`
    (3 product files, 3 test files). The guard is untouched. Trace strings
    and the A5-T135 label keep the data value `"close"`.
  - Local checks pass: PIB-445, three-platform vet, build, the lifetime
    and manifest guards, and all `TestA5Windows` leaves (198 s).
  - The ADR-013 seam list (~6121) still says `close`. The list is
    descriptive (it also names `pathOpen`/`rootDotOpen`), so the rename
    goes into the next ADR revision and the R4 code review.
- **U16-105 — local shards green; R4 code review dispatched (LOG 08:04Z):**
  - Local on `02444d89`: S7 observers AM-AX and `test` shards 13–24 pass.
  - Hosted `929d5422`: Ubuntu and macOS shards 1–12 pass; every Windows
    blocking step passes, including the A3 native leaves.
  - Fresh code reviewer `a06e9368` reviews `7cb83894..02444d89`
    (report `bin/a3-r4-code-review/report.md`, due 11:00Z). R4-h gets a
    separate delta review.
  - `02444d89` pushed to `a3/r3-integration-ci` at 08:04Z (hosted run
    `47777079958`); it cancels only the non-blocking Windows full suite
    of `929d5422`, which reruns on the new head.
- **U16-106 — R4-h integrated; delta review dispatched (LOG 09:15Z):**
  - R4-h `b32cfa4c` seal verifies (163/163; report SHA-256
    `7af83d7b…c8a8`). `git am -3` onto `02444d89` was clean:
    `5499f769` G4, `ce17ea30` G6/m9, `e25cbd93` G5/m10, `1058d0bd` G10,
    `5f08a249` G3 (11 files, +1554/−0, all `internal/workflow` tests and
    testdata).
  - 34 new manifest leaves (12 required, 22 optional), none removed;
    total 494. Disclosed gaps: the Windows-only reparse flag on a real
    reparse point (G3); the G10 command lists were transcribed from a
    real run.
  - Local on `5f08a249`: vet on three platforms, the registry and
    lifetime guards, and `TestA5Windows` 676 pass, 0 fail, 9 skip (the
    T121 junction leaves, gated by a `cmd.exe` probe).
  - Fresh delta reviewer `7911e37f` reviews `02444d89..5f08a249` (ref
    `a3/r4-next`; report `bin/a3-r4-h-review/report.md`, target 11:45Z,
    hard 12:15Z).
- **U16-107 — rev-19 approved with notes; rev-20 (LOG 09:15Z):**
  - Reviewer `ec266100`: 0 P1/P2/MED, 3 LOW (report SHA-256
    `8e246c44…0f0b`). R18-1–R18-5 are closed.
  - Rev-20 `1a3a7caa` applies R19-1 (pin paragraph also names
    `verify.go`, `verify_all.go`, `verify_gitgate.go`), R19-2 (references
    credit rev-19 with the pin) and R19-3 (rev-19 map names the A5-T66 and
    A5-T75 expectation-cell rewording) editorially, as U16-71 applied
    R17-1/R17-2. It also renames the seam-list method to `closeObject`
    (U16-104). No rule, row, token or test obligation changes; doc guards
    11/11.
  - Rev-18 to rev-20 stay PROPOSED until the operator ratifies U16-98.
    The supervisor does not self-ratify that product choice.
- **U16-108 — R4 code review approved (LOG 09:15Z):**
  - Reviewer `a06e9368` of `7cb83894..02444d89`: APPROVED WITH NOTES,
    0 P1/P2/LOW (report SHA-256 `0a4cdb16…ee4c`; seal 107/107).
  - It found no new false-pass path. The S6 restructure preserves
    behavior (19-case old/new differential), Windows argv refusal fails
    closed, the rename is mechanical, and nothing outside tests reassigns
    `a3NewRunState`.
  - Remaining before an accepted R4 candidate: the R4-h delta review,
    exact-head hosted CI on the final head (first Linux and Windows runs
    of the R4-h leaves), and operator ratification of U16-98.
  - Refs in the main repo: `a3/r4` = `02444d89` (code-reviewed),
    `a3/r4-next` = `5f08a249` (R4-h review subject), `a3/r4-cand` =
    `1a3a7caa` (candidate).
- **U16-109 — hosted evidence on `02444d89`; Windows diagnostic (LOG
  09:24Z):**
  - Run `47777079958`: `test (ubuntu)` passes (258 `ok`, no failure),
    both S7 observer jobs 12/12, and every Windows blocking step. The A3
    native step verified the manifest in 18 min (two optional skips:
    `A5-T142/real/b/var-alias`, `A5-T142/real/c/case-alias`). Logs:
    `bin/a3-r4-ci/02444d89/`.
  - GH #17 full suite (non-blocking): no failure outside main
    `b99e9772`'s inventory (267 failing top-level tests against 300).
    `internal/gitutil` completed, and the R3 failures A5-T65
    (`TestA5ClosureGitutil_A5T65_ApplyCachedRawByteInclude`) and A5-T66
    (`TestA5ClosureGitutil_A5T66_A5T57_ReplayBoundary`) no longer fail.
  - `internal/workflow` hit the step's 40-minute timeout inside
    `TestA5ClosureRowsShapes` (r5 took 2321 s, main 1234 s), so 330 of
    the 993 top-level tests compiled on Windows never started. A5-T64
    (`TestA5ClosureRowsRawBytePaths`) and A5-T41
    (`TestA5ReviewOrdinaryHeadUnconfirmed`) ran first and no longer fail;
    A5-T75 (`TestA5T75D18LiteralGlobPath`) never ran, so item (i) lacks
    Windows evidence for it.
  - A3's test growth also breaks the step's documented intent that the
    inventory "run to completion". ADR-013 says the A3 step leaves the
    GH #17 full suite untouched, so any fix to that step needs an
    amendment and the operator's ratification; R4 does not change it.
  - Throwaway draft PR #33 (branch `a3/r4-windiag` = `1a3a7caa` plus
    `3fdeaf28`, which replaces `ci.yml` with one `windows-latest` job;
    run `47789321899`) runs the five item (i) tests and the argv tests
    with `-v`, then times the inventory with `-skip '^TestA5Windows$'`.
    Never merged; closed with an evidence comment.
- **U16-110 — `02444d89` green; candidate CI; junction cleanup residual
  (LOG 09:33Z):**
  - `02444d89`'s macOS `test` job passed (258 `ok`, no failure; Test
    step 08:06–09:29Z), so run `47777079958` passed every job. Log:
    `bin/a3-r4-ci/02444d89/macos-test.log`.
  - Candidate `1a3a7caa` pushed to `a3/r3-integration-ci` as a
    fast-forward (PR #31, run `47790949606`). This is the first hosted
    run of the R4-h leaves, including the nine A5-T121 junction leaves
    that Darwin skipped for lack of `cmd.exe`.
  - The `ancestor` and `leaf` junction leaves require cleanup to leave
    the junction's target untouched. Cleanup is `pruneShadowPath`
    (`git worktree remove --force`, then `os.RemoveAll`, then
    `git worktree prune`). Go 1.26's `RemoveAll` does not follow
    junctions, but Git for Windows' `git worktree remove` traversed them
    until 2.54.0 (git-for-windows/git#6151, April 2026); the hosted
    runner has 2.56.1.windows.1. At the 2.36 floor, the released prune
    can therefore empty the target of a junction found inside a shadow.
    This predates A3 and is outside R4's boundary (no `PruneShadowEnv`
    change), so it is recorded as a follow-up, not fixed here.
  - Both optional Windows skips on `02444d89` match ADR-013's A5-T142
    row: (b) `var-alias` is optional on Windows, and (c) `case-alias`
    needs `EvalSymlinks` to return the alias spelling byte for byte,
    which the probe did not get on the runner.
- **U16-111 — A3 native Windows step timeout raised to 40 minutes (LOG
  09:40Z):**
  - The step's `go test` took 1090 s at `02444d89`, against its
    20-minute timeout. R4-h adds 34 manifest leaves, mostly
    real-repository ones; locally `TestA5Windows` grew from about 181 s
    to about 200 s, which projects to about 1200 s on the hosted runner.
  - `950d5347` (integration checkout, on `1a3a7caa`; not pushed) raises
    the step's timeout to 40 minutes, as for the full-suite lines, and
    updates `a5_windows_ci_guard_test.go`'s three pins plus a new
    `timeout-restored-to-20m` control. Selector, verifier, environment and
    blocking status are unchanged. ADR-013 D56 states the command without
    a timeout, so no amendment is needed; GH #17's step is untouched.
  - Local: `TestA3WindowsCIStepGuard` and `…Mutations` pass (74
    subtests) and every other `ci.yml` guard passes (`internal/cli`,
    `internal/intent`, `TestROCS0`). Logs:
    `bin/a3-r3-integration/r4-logs/{timeout-guard,ci-guards}-950d5347.log`.
  - Fresh reviewer `4681c660` (brief
    `bin/a3-r4-timeout-review/brief.md`, due 10:15Z). It ships with the
    R4-h review's fixes as the next candidate, or alone if run
    `47790949606`'s A3 step times out.
- **U16-112 — Windows diagnostic result and GH #17 proposal (LOG 10:01Z):**
  - Draft #33, head `3fdeaf28`, run `47789321899`: T41, T64,
    `TestOverlapDroppedWhenHeadMoves`, T65, T66/T57 and argv tests passed.
    All six T75 leaves skipped on the actual filename capability probes.
  - With `-skip '^TestA5Windows$'`, the allowed-failure inventory
    completed in 34:20 (workflow package 32:34 of 40:00), exit 1.
    Of 307 failing top-level tests, 299 also failed on main `b99e9772`;
    the other eight flagged the diagnostic-only CI replacement. Two
    additional RGAS5 subtest failures match earlier main `12a31235`.
    Raw logs and failure-set diffs: `bin/a3-r4-ci/windiag/`.
  - Recommend A: skip that exact duplicate in the inventory only, retain
    the blocking A3 gate. B raises the timeout; C accepts truncation.
    Defer any workflow/ADR/guard change to operator ratification.
  - #31's blocking A3 step passed in 16:45 wall time (09:42:03–09:58:48Z);
    both S7 jobs passed. Await the Windows job log for manifest counts
    and per-leaf results. Keep the current run; no emergency timeout push.
- **U16-113 — hosted evidence on `1a3a7caa` (LOG 11:10Z):** Run
  `47790949606`: five test jobs passed, release skipped. Windows verified
  494 leaves: all 464 required passed; 28 optional passed and two T142
  aliases skipped. All 34 additions ran, including the nine junctions and
  both linked callers. The separate non-blocking inventory timed out in
  `internal/workflow` after 40 minutes; U16-112 remains the proposal.
- **U16-114 — R4-h review disposition:** APPROVED WITH NOTES (six LOW).
  In `6c76e1c0`, both T142(b′) leaves drive a second independent report
  in the same run and require literal allocation labels; the G10 oracle
  rejects ambiguous symbols and patch bytes; the shim clears its move
  hook on setup. Native execution closes L6 for this runner. L4 remains
  a distinct untested Windows reparse-classifier branch, not a skipped
  junction fixture. No production changes.
- **U16-115 — A3 timeout review and final evidence head:** APPROVED WITH
  NOTES (three LOW). Retain `950d5347`'s 40-minute timeout; the last two
  observed A3 test durations were 1090.00 s and 1002.73 s. `6c76e1c0`
  executes the restored-20m negative control and cites the historic run.
  Targeted workflow and CI/registry guards, formatting, native vet and
  CLI build passed. Draft #31 fast-forwarded; exact-head validation is
  run `47807334210`. No ratification inferred from either review.
- **U16-116 — final CI and evidence handback (LOG 12:43Z):** Run
  `47807334210` tested PR merge `a7bde8b6` for head `6c76e1c0`.
  Ubuntu/macOS: 258 successful package results and 12 S7 observer
  invocations each. Windows: 492 manifest cases passed, only the two
  optional T142 aliases skipped, and all 34 additions ran. Checksummed
  logs: `bin/a3-r4-ci/6c76e1c0/`. The separate #17 inventory exited 1
  after its 40-minute package timeout; none of its 267 printed top-level
  failures was new by package/test name against main `b99e9772`.
  Drafts #31 and #33 are closed, both branches retained. This completes
  the evidence window, not A3 acceptance or release.
- **U16-117 — operator ratifies U16-98 (2026-12-08, before 10:37Z):** after a
  plain explanation, the operator chose to refuse a Windows Git operand
  that would not reach Git byte-for-byte (invalid UTF-8 on Windows, NUL on
  every platform). The verify result is "could not verify", never equal.
  This removes the only stated condition on rev-18–20; their acceptance is
  recorded in rev-21 on the candidate.
- **U16-118 — #17 inventory option A (operator, 2026-12-08T10:31Z):** in
  the allowed-failure Windows inventory step only, add an exact
  `-skip '^TestA5Windows$'`. The blocking A3 step already runs that test,
  so the inventory loses only a duplicate run. Change its guards, its
  comment and ADR-013 D56 together (rev-21); add a negative control for a
  missing or wider skip. The step stays `continue-on-error`; #17 remains open.
- **U16-119 — extension (operator, 2026-12-08T10:31:52Z):** seven hours,
  to 17:31:52Z. Scope: U16-117/118, rev-21, review and hosted evidence on
  a draft PR. Landing on main, the release gate, tagging and release still
  need explicit operator approval.
- **U16-120 — #17 candidate commit (supervisor):** `59c7a1e8` changes
  the inventory command, pins it in `s7CIWindowsFullSuiteCommand` with
  five negative controls, and lets the A3 selector-step count exempt only
  that exact pinned step while it selects `TestA5Windows` zero times (new
  `a3CountSelectorSteps`, five controls). The first guard run caught the
  A3 single-mention rule; the exemption fixed it. ADR-051's 2026-11-03
  statements stay as dated records. Fresh review dispatched; no push yet.
- **U16-121 — accept rev-21 inventory policy; collect hosted evidence.**
  Independent review of `59c7a1e8`: APPROVED WITH NOTES; report
  `bin/a3-u16-118-review/report.md`. `4951f823` adds an independent exact
  skip check, duplicate run/owner controls and ADR status corrections.
  The native A3 step remains blocking; #17 remains open. This decision
  does not accept the product, authorize a merge or start a release gate.
- **U16-122 — hosted inventory confirmed; evidence window closed.**
  [Candidate run](https://github.com/tesseracode/tesserapatch/actions/runs/48047612135)
  tested `4951f823` merged into `ce3d00ad` for CI. The #17 command
  exited 1 but finished without a timeout or panic. Compared with the
  [same-base run](https://github.com/tesseracode/tesserapatch/actions/runs/48047596104),
  no new failure name appeared. Logs, set differences and the verified
  manifest results are in `bin/a3-r4-ci/4951f823/`.
- **U16-124 — source accepted for landing (supervisor):** review
  `bin/v023-gate/source-review/report.md` (sha256 `5640f9ee…4864`),
  APPROVED WITH NOTES, three LOW fixed in `c7056150`. Release-note,
  parity and doctor CHANGELOG tests pass. Landed on main for the gate.
- **U16-123 — operator, 2026-12-08T18:38Z:** approved landing the
  reviewed A3 candidate with v0.23.0 metadata and running one ADR-052
  serial gate on the old Mac. Window ends **2026-12-09T01:38Z**.
  Fix-cluster `WAVE_BASE=f91e7e5bcc4898603b4598e3ad27591d95d124f4`.
  Require a freshly reviewed window-specific runner, exact landed source
  and fresh ambient capture. No automatic retry, tag or publication.
- **U16-125 — runner submitted for independent review:** see
  `bin/v023-gate/runner-work/HANDOFF.txt`. Pinned to `66e05ee3`,
  fix-cluster base `f91e7e5`, 39 commands. Start capture before
  21:25Z and admit before 21:38Z; hard stop 2026-12-09T01:38Z.
- **U16-126 — attempt 1 voided by runner defects; one more authorized:**
  the rev9 review approved with notes (55/55). Attempt 1 stopped at
  20:08:14Z on a falsely detected boot change. 41 file-mode test
  failures came from the launcher's umask 077, reproduced locally on
  `66e05ee3`. The operator authorized one more attempt at 05:43Z and
  extended the window to **2026-12-09T15:43Z**. Rev11 is rev10's fixes
  with new cutoffs, fresh paths, a rev10-path refusal and a LAN SSH
  route; it awaits independent review. Evidence is in
  `bin/v023-gate/gate-attempt-1/`.
- **U16-127 — sealed rev11 in independent review:** deployment awaits
  the review of delivery `b5a69aef…adaa83`. See the supervisor log
  for the full digest. Attempt 2 is unspent.
- **U16-128 — rev11 approved; attempt 2 deploying:** approved with
  five LOW notes (`bin/v023-gate/runner-review-rev11/report.md`). Install,
  preflight and gate run once each over the LAN route. No push during the
  gate.
- **U16-129 — attempt 2 stopped by the swap-out guard:** admitted
  06:28:15Z. Eight of 39 commands passed with no failures. Command 04
  took 4,323 s of its 4,500 s limit, and `internal/workflow` 2,335 s of
  its 2,400 s timeout. During S7AQ, with the shard at 4.28 GB and
  external Photos analysis running, swap-outs rose about 251 MiB in one
  sample. The guard stopped the run at 08:03:14Z, and cleanup was
  complete. The cause is the host, not the product or the runner. No
  retry. Evidence is in `bin/v023-gate/gate-attempt-2/`.
- **U16-130 — attempt 3 chosen after the window closed:** the operator
  chose a fresh, reviewed rev12 with Photos analysis paused. The answer
  arrived at 17:37Z, after the 15:43Z hard stop. A new window is needed;
  nothing has started.
- **U16-131 — attempt 3 window authorized:** the window runs from
  2026-12-09T17:45Z to a hard stop at 2026-12-10T03:45Z. Rev12 has
  capture before 22:32Z, admission before 22:45Z and a tail at 03:30Z.
  It changes only its paths, bounds and spent-rev11 handling, plus the
  N1 generator fix. It needs an independent review before deployment.
- **U16-132 — rev12 sealed, under review:** the seal (delivery
  `636747ec…6363`, launcher `7afd8be1…3f61`, deploy `48e51242…8602`)
  passed every fixture suite once. It contains one authorized
  deviation: `66e05ee3` must be an ancestor of cached origin/main
  `ca1d457f`, with differences limited to tracking files, instead of
  equal to it. An independent review is due by 20:15Z.
- **U16-133 — rev12 expired undeployed:** the review approved rev12 with
  notes. The supervisor accepted M1 (MED): a new group leader that
  draws process ID 65406 would be falsely refused, at about 2–3% in the
  run. A host probe at 19:03Z was clean. The laptop had left the LAN, so
  the sealed route could not resolve, and the operator's answer arrived
  at 00:23Z, after the 22:32Z capture cutoff. Nothing ran on the Mac.
- **U16-134 — unattended window via NetBird:** the window runs from
  2026-12-10T00:30Z to a hard stop at 10:30Z. Rev13 is rev12 rebound
  to fresh paths and new bounds (capture before 05:17Z, admission
  before 05:30Z, tail 10:15Z). It uses the NetBird destination and
  refuses any rev12 host path. M1 is accepted and Photos is paused. It
  needs an independent review.
- **U16-135 — rev13 approved, deploying:** the independent review
  approved rev13 with notes and no P1 or P2 finding; all five fixture
  entries passed on the first run. It accepted M1 and a new availability
  MED, under which a slow `lsof` call can spend the attempt as
  `needs-inspection` but cannot produce a false PASS. Deploy runs once:
  install, preflight, gate.
- **U16-136 — attempt 3 stopped in S7AQ:** install and preflight exited
  0, and the gate ran from 01:01Z. Commands 01–08 passed;
  `internal/workflow` took 2,348.7 s of its 2,400 s package timeout. At
  02:41:02Z, ADR-052's guard stopped S7AQ after a single 312 MiB
  swap-out burst. At that point `cli.test` used 4.0 GiB, free memory was
  15–30 MiB, and the compressor occupied 1.75 GiB holding 5.4 GiB.
  Rev11 shows the same pattern, with Photos idle, which corrects U16-129.
  ON gate03 passed S7AQ on the same boot with the compressor at
  959 MiB. Evidence: `gate-attempt-3/host-evidence.tar` (`ac53775b…`).
  Rev13 is spent, and there is no retry.
- **U16-137 — host remediation without restart:** at the operator's
  request, Docker Desktop and OneDrive were quit over SSH, and their
  leftover user processes received SIGTERM after identity checks. Root
  helpers, the T3 Code server and Spotlight were left running. Idle free
  memory rose from 4,305 to 5,370 MiB; the compressor fell from 1,365 to
  986 MiB. The boot UUID is unchanged.
- **U16-138 — attempt 4 authorized:** the window runs from 06:06Z to a
  hard stop at 16:00Z (capture before 10:47Z, admission before 11:00Z,
  tail 15:45Z). There was no restart, because `sudo` needs a password.
  Rev14 is rev13 rebound to fresh paths and bounds. It refuses rev13
  host paths, verifies the attempt-3 evidence and updates its cached
  ref. It needs an independent review.
- **U16-139 — fixture correction, not a seal:** two retained suite failures
  exposed a frozen whole-host process-table mock in test 14. Production's
  fresh liveness recheck is unchanged; the historical PIDs' missing-path
  cause remains unproven. Scope the test to its two children with fresh
  real snapshots, preserve both failures and diagnostics, and validate
  all five fixture entries under fresh evidence paths. Only one
  telemetry-timeout rerun is allowed. No seal after any other failure.
  Independent review and the existing window bounds remain mandatory.
  Sealed at 06:46Z: every entry passed on its first attempt (121, 23,
  10, 17, 121), and the draft-to-seal diff is test 14 plus pins. Rev13's
  root 80604 joins the census, and its paths are accepted only as spent.
  The independent review was dispatched at 06:49Z.
- **U16-140 — seal 1 rejected (P1-1):** `check_prior_work` never
  validates `automatic_retries`. Repair it in place as seal 2: require a
  present integer zero, with no coercion; add refusal coverage across the
  shared function, the installer and both preflights; preserve seal 1 in
  `evidence-rev14/rejected-seal-1/`; revalidate under `validation-3/`;
  and obtain a new independent review. N1 (MED, recycled prior group
  IDs) is accepted under the M1 class.
- **U16-141 — seal 2 complete; review required:** the exact-integer-zero
  predicate and 64 refusal subcases are validated; all five entries passed
  once without retries. Delivery `5e620041…`, launcher `4eeb8215…`,
  validation `7f867de1…`, deploy `ff9017ac…`. Seal 1 and earlier evidence
  remain preserved. A fresh independent verdict is required before
  deployment under the unchanged window. Review started at 07:25:50Z;
  results belong in `runner-review-rev14-seal2/`.

**Supervisor direction (N1, corrected 2026-11-30):** the byte-preserving
Unicode fix goes in the shared Git helpers, including `WildmatchLiteral`
(R3-2), so it also corrects the released overlap replay. A byte-exact
replay can turn a false failure into a pass as well as a false pass into
a failure (for example, when only an outside NFC twin changed). The
CHANGELOG must describe both directions.

## Session Summary

- 2026-12-08 side research: [hashline, ast-grep and patch location](../state-of-the-art/ast-grep-patch-location.md).
  Indexed in the research roadmap for the next upstream-transition study; no change to the active A3 task.

- A3 contract rev-7 (`975da48`) closed all three rev-6 HIGH findings
  but returned NEEDS REVISION on R7-3 MED, Windows root-handle lifetime
  (LOG 10:55Z). Contract rev-8, revised by the original designer under
  U16-19–U16-22, passed supervisor delivery checks and is pinned at
  `9f09ac5`; fresh reviewer `efcca628` returned NEEDS REVISION (LOG
  11:16Z, R8-1 HIGH, R8-2 MED, R8-3/R8-4 LOW). Required checks passed;
  no native Windows result or product failure was observed.
  T96–T125 remain requirements, not implemented product tests. No code
  has resumed.
- #25 takes release priority. The reported parent's landing precedes the
  dependent's historical base. The question is whether *intervening recorded
  transformations* explain the missing parent postimage, not whether an
  older or newer landing should be chosen. See the overlap PRD §2.6.
- The operator adopted ON's guarded **serial** policy on the old Mac.
  ADR-052 and AGENTS describe admission, continuous stops and scope.
- #28 remains open: the manual procedure and typed-condition backlog item
  are in ROADMAP. #29's proposed separate receipt is in ADR-024; #18–20
  inventory and ADR drafting are authorized, not migration writers.
- Rev6 delivery `0b9bc208` and evidence manifest `3a5760d6` are private in
  `bin/on-20261128/runner/rev6/`. Its original window ends new admission at
  2026-11-30T12:00:00Z and has a hard tail at 16:00:00Z. The delivery
  restores the prepare-compatible manifest schema and pins its launcher
  separately to avoid a digest cycle. Both carried-forward rev5 LOW fixes
  passed independent review. R1 nevertheless blocks rev6.
- Private rev7 passed independent review: stable base lock plus both
  deployed legacy locks held together; cwd OR executable prior-run
  exclusion including non-Go survivors; no cleanup authority conferred.
  Exact manifests and preserved failed attempts are in LOG 2026-11-29T20:26Z.
  Remote readiness passed on the smoke reference only. Its pinned window
  is unchanged; the newly authorized window needs a separate reviewed
  delivery. Resource policy remains unchanged.
- Private rev8 is sealed under `bin/on-20261128/runner/rev8/`. The claimed
  runtime change is only the three dates; manifests and local evidence
  are pinned in LOG 2026-11-30T07:55Z. Independent review approved it
  with LOW notes only (LOG 08:05Z): rev7's unexplained missing child note
  remains open, and future seals must list the root rev1 manifest. Fresh
  remote readiness passed (LOG 08:25Z). No candidate or WAVE_BASE is
  approved.
- Amendment 5 rev-5 is delivered for independent review (LOG 08:28Z).
  It tightens dependency-path refusal without repairing shared D18/V10,
  separates ordinary proof failure from observed instability, and closes
  the config/diagnostic/retained-context requirements raised in rev-4.
  T69–T77 are contract requirements, not implemented product tests.
  The stopped implementation checkout remains untouched. Its review found
  R5-1 HIGH (LOG 08:51Z); rev-6 follows U16-11/U16-12.
- Amendment 5 draft: trigger only D13's landed-member block row with D42
  ancestry yes; first-parent walk A→L (≤1024, no merges or hidden
  parents in the walked range after L);
  footprint ≤512 paths, no renames/copies/binary; one `diff-tree` per
  member allowing only same-mode regular-file `M`; ≤32 touching commits,
  each needing exactly one `Tpatch-Feature` X (≠M,T) with `exact`
  evidence at that commit, applied/active state, a latest generation
  binding its patch, and a whole-patch byte/mode reproduction on M's and
  X's paths. Success skips M like a clean ladder with mandatory advisory
  and schema 1.4 `closure_explanations`; refusal stays
  `parent-landing-drift` plus R29 reason. E1–E6, A1, D40–D43 unchanged.
  Prototype measurement: synthetic and all 17 downstream explanations
  hold; downstream Fusion has two blocked members, client four. Draft
  does not claim the downstream stack turns green.

## Current State

Read-only Git tree inventory started for `tesseracode/copilot-api`.
At `e2d7ce457f11ba077f508c360adac03a4db0e8ad`, 24 of 53 features with a
canonical patch lacked a generation manifest. At
`4e4531910a913af52bda2a693a2ea17a437f8035`, 24 of 57 did.
These are artifact-presence counts only, not a verify result, compatibility
assessment, or proof of historical authorship. No downstream writes.

## Files Changed

U16-96: integration-only
`internal/workflow/verify_closure_history_comparator_test.go` at `7cb83894`
(+19 lines); supervisor tracking in CURRENT and LOG. Shared product WIP
and the frozen R3 subject are untouched.

AGENTS, ADR-052 and ADR index; ADR-024 proposal; legacy migration PRD §10;
overlap PRD §2.6; ROADMAP, CURRENT, HISTORY and supervisor LOG.
Current baseline repair: `docs/adrs/README.md` and the exact Index-region
pin in `internal/cli/prepare_s7_rev16_test.go`.
A3 contract draft: `docs/adrs/ADR-013-verify-freshness-overlay.md`
(Amendment 5, PROPOSED), `docs/prds/PRD-overlap-verification-consolidation.md`
(status sentence), and the `f0bd7ba` historical cite ledger in
`internal/workflow/verify_anchored_cites_test.go`. On rev-2, citation,
acceptance ledger, docs-totality and overlap guards passed uncached (14.048 s).

## Test Results

U16-122: five hosted test jobs passed; release skipped. The native Windows
manifest had 464/464 required passes and 28/30 optional passes. Only the
T142 `var-alias` and `case-alias` leaves skipped. The advisory inventory's
slowest package, `internal/workflow`, completed in 1407.510s (40m limit).

U16-96: all six affected authentic T95/T118 comparator leaves passed
uncached on macOS at `7cb83894` (18.478 s), without skips. Formatting and
`git diff --check` passed. Independent mutation re-check and the whole
affected package are pending; no broad suite success is claimed.

U16-95: Windows job `142217469054` (`befcc00`). The blocking
`^TestA5Windows` step passed, with no failures and two optional T142
skips. The allowed-to-fail full suite had 271 failing top-level tests;
main's baseline `141512743476` had 299. Of these:
- 264 fail in both runs;
- 35 fail only on main, because the PR's S6 crash stopped those tests
  from running;
- 7 fail only on the PR: T94, which r5 fixes; A5-T64, T65, T66, T41 and
  T75; and RGAS5.

The local S6 probe at `395edbd4` reproduced the overflow in 112 s under a
64 MB stack cap. The r5 reviewer passed the T94 guard, 43 comparator
leaves, 64 converted leaves, the Darwin `internal/workflow` package, and
Windows/Linux vet. Hosted run `46534304333` at r5 is pending.

Wiring-r5 `395edbd4` (U16-93, macOS): the whole `internal/workflow`
package passed (1,031 s); 43/43 comparator leaves, the manifest and T94
guards, and the converted T87/T100/T133/T134 leaves passed; vet passed for
darwin, linux and windows. Hosted `46523201881` at `befcc00`: A3's blocking
Windows step passed; Ubuntu failed the T94 source guard (fixed in r5),
T141(c), ACL63 and `internal/cli` (S6 overflow, U16-94); S7 failed on
Ubuntu and macOS; the macOS test job was cancelled without a log.

Frozen R3 review (U16-91, macOS): 808 passes in the broad selection;
367 product leaves matched their bindings. Separately, `befcc00`'s local
CI A3 script verified 410 leaves (403 required) on macOS, exit 0. See
`bin/a3-r3-integration/wiring-r4/SHA256SUMS-ci-step`; this is not native
Windows evidence.

Pre-investigation head `2c239e8` passed hosted CI 46225847513. Product code
and shipped verify semantics have not changed. The accepted ON gate is not
evidence for a future release candidate.

CI 46247014004 at `f0bd7ba` failed two S7 document guards on macOS/Linux:
the earlier ADR-052 index link was placed in the frozen Locked-In section,
outside the permitted Index region. Corrected by moving the link into Index
and updating only its exact current-region hash; all bytes outside Index
match the historical baseline. Both implicated tests and their negative
sensitivities passed uncached (0.597 s); formatting and the CLI build passed.
This is a documentation integration defect, not evidence that the new runner
failed or that A3 is implemented. Full candidate CI/gate remain required.

Integrated contract commit `1a8bbef` passed hosted CI 46251399864,
including the ADR-index repair. Tracking CI 46304287145 at `491de52`,
46304509435 at `2a24817` and 46305309385 at `84e9d39` were cancelled.
Subsequent tracking runs at `7cbc95f`, `b8acaba` and `3b4b17c` were
also cancelled. Rev-2 CI 46309363431 at `16a8df1` and readiness CI
46310637230 at `164f202` were cancelled by later pushes. Tracking CI
46314649183 at `ba472d0` was cancelled by the rev-3 push. Rev-3 commit
`12a3123` passed hosted CI 46315888789. None of these is candidate CI.

Rev-3 contract guards (supervisor): the doc guard command passed
(13.986 s); `gofmt -l` and `git diff --check` were clean.
Rev-4 contract guards (supervisor): the same command passed
(24.510 s package / 26.06 s wall), with clean formatting and diff checks.
These guard checks do not execute the proposed A3 behavior.
Rev-5 designer evidence: the same uncached guard command passed
(24.131 s package / 26.055 s wall); formatting and diff checks were clean.
The recipe probe confirmed both decoders admit dot/empty path segments
that `BlobAtTree` reads as absent; the four-spelling glob probe exercised
the widening argument. These are helper-level probes, not native A3
behavior or independent contract approval.
Rev-6 designer evidence: the same uncached guards passed (24.573 s
package / 25.48 s wall); formatting and diff checks were clean. Three
test-side probes exercised alias admission, real V10 controls, eager W1
capture ordering, platform spellings and the tightened skeleton suffix.
The supervisor verified the evidence hashes (LOG 09:34Z). Native A3
and full T95 parity remain implementation requirements; fresh independent
contract review subsequently returned NEEDS REVISION. The supervisor's
uncached rerun passed (24.513 s package), with clean ledger formatting
and diff checks. Independent guards passed (27.87 s wall) and diff
check passed (0.03 s); they do not establish A3 correctness.
The supervisor's tracking-update guard rerun passed (24.891 s package).
Rev-7 final designer guards passed (26.16 s wall); the supervisor reran
them uncached (24.399 s package). Formatting and diff checks were clean.
The composed-path/physical-observation probe was test-side only. Full
native T95 parity, Windows leaf execution and runtime cost remain open.

Pre-change regression baseline: `GOMAXPROCS=1 go test -p=1 -count=1
./internal/workflow -run '^(TestA1|TestA4|TestOverlap)' -timeout 10m`
passed (30.094 s). No tests, product code or verification assertions were
changed for this check.

Rev6 implementer evidence (not independent approval): local runs 02/03
passed 101/101 with zero skips (187.3/187.0 s); the old Mac passed 101/101
(209.6 s). Preserve local run 01 as failed/incomplete evidence: 88 passed,
12 skipped and one attribution error under pressure. At `f0bd7ba` both
real smokes passed (28.6/61.7 s); the escaped writer exited during monitored
grace and no signals were sent. Independent fixtures also passed 101/101
(zero skips/errors, 185.826 s), and all pins matched. Nevertheless the
review is NEEDS REVISION: R1 HIGH demonstrates admission alongside
positively identifiable prior-root survivors (non-Go and executable-only
Go cases), with independent locks across deliveries. A new pinned repair
and fresh independent review are required; rev6 is not gate-ready.

Rev7 implementer evidence only: final local suite passed 116/116, zero
skips/errors (245.849 s). Attempt 01 passed 113/114 before a diagnostics
repair; attempt 02 passed 115/116 with a missing detached-outsider child
note, whose cause remains unresolved. All original 101 cases reportedly
retained. Real scratch probes refused five prior-root cases and admitted
the disjoint-Go control; zero kill/killpg calls, six natural exits.
Cross-delivery locking and prepare digest controls passed. Separately,
the independent reviewer passed 116/116 (246.762 s, no skips/errors) and
four lifecycle probes. All pins matched; zero signal calls on instrumented
refusals. Attempt 02 remains an unexplained LOW note, not a closed cause.
Old-Mac rev7 readiness passed on the first actual fixture/smoke attempt:
116/116 fixtures in 265.5 s wall with no skips/errors; clean post-fixture
census; 61 ambient samples in 300.2 s; normal and escaped-writer smokes
passed. The escaped writer exited within grace without a signal. Final
same-user census was clear within its attribution limits. All 106 local
evidence hashes verified. `f0bd7ba` was a smoke reference only.

Rev8 implementer evidence only: 116/116 fake-suite cases passed in
305.015 s and 6/6 supplemental checks in 0.420 s; zero failures, errors,
skips or retries. The supervisor verified delivery, validation, template
and handback hashes. Independent rev8 review reproduced 116/116 in
300.389 s and 6/6 supplemental control groups, verified both cutoffs and
23 manifest artifacts (LOG 08:05Z). Old-Mac rev8 readiness then passed
every stage on its first attempt (LOG 08:25Z): 116/116 fixtures in
261.944 s with no skips/errors; 61 ambient samples over 300.209 s, external
Go median 0 and ceiling 3; normal (2/2) and escaped-writer (1/1) smokes at
+10 niceness with lanes off. The escaped writer exited naturally within
grace; zero signals, no survivors, all 58 collected hashes and three lock
identities verified. The template was never filled or run; no full gate.

On public downstream pin `2e458960` the installed Go module v0.22.0
refused Fusion and its split client with exit 2, `parent-landing-drift`.
Fusion also reported seven E6 failures. A 14-commit scoped proof at its
actual historical base matched byte/mode entries and recipe contents on
all 28 provider paths. See overlap PRD §2.6. Raw JSON and the independent
proof script are private in `bin/gh25-downstream-20261129/`.

A synthetic history built with released v0.22.0 commands reproduced
the refusal (exit 2) and the E6 cascade to an overlapping child. Its
disjoint control passed (exit 0), and an unrecorded edit to the parent's
path still failed (exit 2). An independent scoped proof matched all four
first-parent commits and refused that edit; it is not a native pass. The
offline reproducer and proof are private in `bin/gh25-20261129/`.

## Next Steps

**Now (U16-141):** Seal 2 is complete and fixture-validated. Await the
running independent review of the exact seal-2 pins. Deploy only
after APPROVED or APPROVED WITH NOTES with no P1. Never deploy seal 1.
Then run the dry install, `install --execute`, `preflight --execute` and
`gate --execute` once each on `66e05ee3`, with capture before 10:47Z and
admission before 11:00Z. Never redeploy rev9–rev13. No release-check,
tag or publication.

**Earlier (U16-137):** Docker Desktop and OneDrive have been quit, and the
Mac was not restarted. Attempt 4 needs an explicit window and a fresh
rev14: rev13 rebound to new paths and bounds, refusing rev13 host paths
and with the cached ref updated. Rev14 must be independently reviewed,
then deployed once.

**Earlier (U16-136):** Operator decision. Attempt 3 stopped in S7AQ, as
attempt 2 did. Before any attempt 4:
- choose a host remediation. The recommended option is to restart the
  Mac to clear the 62-day compressor state, and to quit resident apps
  (Docker Desktop, OneDrive, the stray `node` process) before the
  window. With FileVault, the restart must unlock the disk, either at
  the console or with `fdesetup authrestart`. A restart changes the
  boot UUID, which a fresh runner must re-pin; that also retires M1;
- authorize a new window with explicit times;
- prepare a fresh runner (rev14), get it independently reviewed, and
  deploy it once.

Changing ADR-052's thresholds or S7AQ's memory use needs its own ADR or
product change, and a product change would also need a new gated SHA.
No release-check, tag or publication.

**Earlier (U16-135):** The rev13 gate runs once on `66e05ee3`. Monitor it
read-only, without pushing to main. When it ends, archive the host
evidence and record the outcome. If it passed, offer release-check and
tagging for operator approval. If it failed or stopped, classify the
cause and do not retry.

**Earlier (U16-134):** Seal rev13 and get it independently reviewed. Then,
unattended, run the dry install, `install --execute`,
`preflight --execute` and `gate --execute` once each on `66e05ee3` over
NetBird. Capture must start before 05:17Z and admission must come before
05:30Z. Never redeploy rev11 or rev12. No release-check, tag or
publication.

**Earlier (U16-133):** Operator decision. Rev12 cannot be deployed: it is
approved but its capture cutoff has passed. For another attempt:
- authorize a new window, with explicit start and stop times, that does
  not depend on a synchronous answer inside it;
- choose the route: LAN, or NetBird, which is connected again;
- optionally authorize the M1 fix (exclude recycled group leaders),
  which is a policy change.

Then prepare and independently review a rebound rev13 and run it once on
`66e05ee3`. Never redeploy rev11 or rev12. No release-check, tag or
publication.

**Earlier (U16-132):** Wait for the independent rev12 review. If it approves,
record the decision and confirm that Photos analysis is paused. Then, from
`runner-work`, run the dry install, `install --execute`,
`preflight --execute` and `gate --execute` once each on `66e05ee3`.
Capture must start before 22:32Z and admission must come before 22:45Z.
Never rerun rev11. No release-check, tag or publication.

**Earlier (U16-131):** Seal rev12, get an independent review, confirm Photos
analysis is paused, then install, preflight and run once on `66e05ee3`.
Capture must start before 22:32Z and admission must come before 22:45Z.
Never rerun rev11. No release-check, tag or publication.

**Earlier (U16-130):** Get a new window with explicit start and stop times
from the operator for attempt 3. In that window:
- prepare and independently review rev12: fresh paths and bounds, with
  completed rev9 and rev11 runs treated as prior attempts;
- confirm that Photos analysis is paused;
- run once on `66e05ee3`.

Never rerun rev11. No release-check, tag or publication.

**Earlier (U16-129):** Operator decision. The one authorized attempt is spent,
and there is still no Mac gate pass for `66e05ee3`. Options:
- **(a)** Authorize one more attempt within the 15:43Z window. It needs
  a fresh, independently reviewed rev12 seal with new paths and bounds.
  Ideally, pause or finish Photos analysis on the Mac first.
- **(b)** Revisit ADR-052 or the partition first.
- **(c)** Use another host or approach.

Either way, decide how to handle the near-limits in command 04 and
`internal/workflow` before relying on this partition on the old Mac.
Never rerun rev11. No release-check, tag or publication.

**Earlier (U16-126):** Get an independent review of rev11. If it is approved,
install it, preflight it and run it once on `66e05ee3` before the 10:13Z
admission cutoff. Never rerun a refusal or stop, and never reuse rev9
or rev10 paths. Record the result with the attempt-1 evidence. No tag
or publication.

**Earlier (U16-125):** Await the runner review. If approved, install the
reviewed bytes, preflight the Mac, and run once on `66e05ee3`. Preserve
the exact-head CI and Mac evidence separately; neither is a release.

**Earlier (U16-123):** Review the clean integration and release metadata;
land the accepted source, then attempt the guarded serial gate. Keep
the same Git SHA throughout the run. Record any refusal or stop, as
well as a pass. Do not tag or publish.

**Earlier (U16-122):** The approved evidence work is complete. Retain
`origin/a3/r3-integration-ci` at `4951f823`; await separate operator
authorization before landing A3 or beginning the release gate. No further
extension is needed for #17 inventory evidence.

**Earlier (U16-117–U16-119, 2026-12-08T10:37Z):** U16-98 is ratified and
#17 option A is approved. On the candidate, after `6c76e1c0`: write rev-21
(accept rev-18–20; narrow D56's "#17 untouched" clause to the exact
duplicate skip), change the #17 step and its guards, validate under the
lock, get a fresh review, then collect hosted evidence on a draft PR.
Stop at 17:31:52Z. The release path needs a separate operator approval.

**Earlier (U16-116, 2026-12-07T12:43Z):** No R4 CI or PR work remains.
The operator decision register since the last ratification is U16-97–116.
The material product decision is U16-98: on Windows, refuse a path that
cannot reach Git byte-for-byte rather than risk reporting false equality.
Rev-18–20 remain proposed pending ratification. Separately, decide the #17
inventory policy (A recommended: skip the duplicate top-level test there
only, U16-112). Neither CI nor this handback authorizes a v0.23.0 gate or
release. Item 5 below is covered by R4
(U16-99–U16-108). Open follow-ups outside R4: an S6 analyzer
selector-cycle guard; the D18 Windows residual; the pre-existing Windows
ACL63 `git log ×0`; intermittent RGAS5 oversized on main; G3's Windows
reparse-flag gap; G10's command lists, transcribed from a real run; and
`pruneShadowPath` traversing junctions with Git for Windows before 2.54
(U16-110).

1. Synthetic result and controls are captured. Obtain immutable
   downstream inputs for the **new** 34-commit case before calling that
   specific incident independently reproduced.
2. Rev-15 (`f31f96f`) returned NEEDS REVISION (`9279f09b`, LOG 14:15Z;
   report `bin/a3-contract-rev15b-review-20261130/review-result.txt`).
   Rev-16 (`ff6e9b3`) returned NEEDS REVISION (`4876b444`, LOG 14:32Z;
   report `bin/a3-contract-rev16-review-20261130/review-result.txt`).
   Rev-17 (`262949c`) returned APPROVED WITH NOTES (`1e3a547c`, LOG
   14:44Z; report `bin/a3-contract-rev17-review-20261130/review-result.txt`);
   Amendment 5 is accepted (U16-71). Frozen R3 review is complete (U16-91);
   wiring-r3 needed revision (U16-89), and so did the wiring-r4 re-check
   `750e1102` (U16-93) and wiring-r5 `8266b3c8` (U16-95; three P1
   coverage gaps). Wiring-r6 `7cb83894` implements the bounded assertions;
   record reviewer `94457711` before accepting that delta (U16-96).
   PR #31 was evidence-only and is
   closed without merging; branch `a3/r3-integration-ci` keeps
   `395edbd4`. Harvest hosted run `46534304333` before reusing the branch.
   A3's blocking Windows step passed natively at `befcc00` (U16-95).
   Resolve G1–G10 and integration N1 before
   claiming full A3 acceptance; passing the registered manifest alone does
   not close missing D56 cases. Preserve the frozen R3 and integration
   commits while their reviews run. No v0.23.0 gate this window. Rev-14 report:
   `bin/a3-contract-rev14-review-20261130/review-result.txt`. Rev-13 report:
   `bin/a3-contract-rev13-review-20261130/review-result.txt`. Rev-12 report:
   `bin/a3-contract-rev12-review-20261130/review-result.txt`.
   Rev-11 report:
   `bin/a3-contract-rev11-review-20261130/review-result.txt`. Rev-10 report:
   `bin/a3-contract-rev10-review-20261130/review-result.txt`.
   Rev-8 report: `bin/a3-contract-rev8-review-20261130/review-result.txt`.
   Implement A3 only after APPROVED, or APPROVED WITH NOTES
   with only LOW notes, recorded and pinned. Rev7 readiness is complete for its original bounds;
   preserve that delivery. Sealed window-only rev8 passed independent
   review and old-Mac readiness (LOG 08:25Z). Never launch a full gate
   on the smoke pin.
   A documentation-only release must not be presented as fixing the native
   verdict.
3. Before release, include CHANGELOG and release pin in gated source,
   get independent review, exact-head CI and the unchanged full serial
   gate, then run `make release-check RELEASE=<version> GATED=<sha>`.
   Gate time alone was about three hours in recent runs.
4. Separately: continue #19 inventory and compatibility/recovery design,
   then #20 + #29 joint receipt design, then #18 conversion assessment.
5. **R4 product scope (U16-90), next window:** (a) T141(c) on Linux —
   the fixture removes, prunes and re-adds a worktree at the same path, so
   the inode, admin name and binding-query bytes all repeat. Decide by ADR
   reading whether "another live linked worktree" requires a stronger
   per-allocation identity in `a3BindContext`
   (`verify_closure_history_root.go`) or a fixture guarantee of a distinct
   object, then amend the ADR if needed. (b) ACL63 — the D47 query runs
   for root and shadow on Linux (3 config reads); set a
   platform-independent budget with a stated reason. (c) G1–G10 and N1.
   (d) Windows: a genuine not-a-directory open reads as
   `ERROR_PATH_NOT_FOUND` (sticky D54, stricter); check this interpretation
   against native evidence before adding an ADR note. (e) U16-91: guard
   the binding source and TSV keys (NEW-1); test W1 against differing
   shadow-base and closure-baseline expectations (NEW-2). (f) U16-94:
   the S6 analyzer overflows on R3's tracked production files on all three
   platforms. The probe (U16-95, `bin/a3-r3-integration/s6-probe/`) traced
   the crash to `runAnchoredClosure`'s new deferred closure
   (`ctx.a3Exec = savedExec`; `result.a3exec = ex`). Minimize the
   construct, then restructure it or bound the analyzer without weakening
   S6 (separate review). Run `internal/cli`'s S6/PIB tests from a
   committed checkout every round.
   (g) U16-93: the T118 `git_version` exception needs the operator's
   decision before T118 can pass in hosted CI. (h) U16-95: wiring-r6 adds
   the r5 reviewer's three assertions (report
   `bin/a3-wiring-r5-review/report.md`), with a fresh review. (i) U16-95:
   five new R3 tests fail in the Windows full suite (A5-T64, T65, T66,
   T41, T75). Route each through the A5 capability model, or fix the
   product; classify T64, T65 and T66 before calling any of them test-only.
   Start from integration `7cb83894` once its separate review clears;
   its parent `395edbd4` is the preserved pushed baseline (R3 + comparator + CI guard +
   wiring-r5), not from the shared checkout alone.
6. Continue authorized rounds without asking the sleeping operator;
   append autonomous decisions to LOG and the register above. At
   2026-11-30T23:40:52Z pause, preserve every change and evidence file,
   record exact remaining blockers, and wait for the operator's return.

## Blockers

**Current (U16-141):** There is no Mac gate pass. Rev14 seal 1 remains
rejected. Seal 2 has passed fresh validation but still needs a new
independent approval in time for capture before 10:47Z. Tagging is not
authorized.

**Earlier (U16-137):** There is no Mac gate pass. The host has been
remediated without a restart; attempt 4 needs a window and a reviewed
rev14. Tagging is not authorized.

**Earlier (U16-136):** There is no Mac gate pass. Attempts 2 and 3 both
stopped on host memory in S7AQ. Another attempt needs host remediation,
a new window and a reviewed rev14. Tagging is not authorized.

**Earlier (U16-135):** The gate is running; there is no Mac gate pass
yet. Tagging is not authorized.

**Earlier (U16-134):** Rev13 must be sealed and independently reviewed in
time for capture before 05:17Z. There is still no Mac gate pass. Tagging
is not authorized.

**Earlier (U16-133):** There is no Mac gate pass. Rev12 expired
undeployed because the route was unavailable and the operator's answer
arrived after the capture cutoff. Another attempt needs a new window, a
reviewed rev13 and a route decision. Tagging is not authorized.

**Earlier (U16-132):** Rev12 is sealed but cannot be deployed until the
independent review approves it, in time for capture before 22:32Z. There
is still no Mac gate pass. Tagging is not authorized.

**Earlier (U16-131):** Rev12 must be sealed and independently reviewed
in time for capture before 22:32Z. There is still no Mac gate pass.
Tagging is not authorized.

**Earlier (U16-130):** Attempt 3 is approved in principle but needs a new
window, because the 15:43Z window had expired before the answer
arrived. There is still no Mac gate pass. Tagging is not authorized.

**Earlier (U16-129):** There is no Mac gate pass. Attempt 2 was stopped
by the ADR-052 swap-out guard, the authorized attempts are spent, and a
further one needs operator approval. The NetBird control plane is still
down; the local NetBird login expires at 09:39Z. Tagging is not
authorized.

**Earlier (U16-126):** There is no valid Mac gate result yet. Attempt 1
stopped on runner defects. Rev11 needs review and must be admitted
before 10:13Z. The NetBird control plane is down, so rev11 uses the
LAN route. Tagging is not authorized.

**Earlier (U16-125):** A3 is on main. No Mac gate result yet; runner
review and host admission are pending. Tagging is not authorized.

**Earlier (U16-123):** The product landing and gate are authorized.
The gate still requires reviewed source and runner, a clean clone of
the landed SHA, and successful host admission. Publication is out of scope.

**Earlier (U16-122):** No #17 inventory evidence remains outstanding.
The legacy Windows failures are still owned by #17. The A3 product
landing and release gate have not been authorized.

**Earlier (U16-116):** R4's blocking CI is green. Product ratification and
the later release gates are still outstanding. The #17 inventory decision
is separate; its allowed-failure job step is not a development gate for R4.

**Earlier revision history (superseded for R4):**

Rev-10 (`9479633`) returned NEEDS REVISION: cleanup ownership and
publication-time context binding block approval. Rev-11 (`2bcc767`)
returned NEEDS REVISION: registration reads outside the identity
bracket (HIGH). Rev-12 (`5b6bbea`) returned NEEDS REVISION: the
spelling preflight misses case aliases (MED). Rev-13 (`9fc4b9f`) returned
NEEDS REVISION: a lexical root-common can bind a foreign registration
(HIGH). Rev-14 (`f486d0f`) returned NEEDS REVISION: a frozen positive
root-common check permits foreign binding after a metadata change (HIGH);
rev-15 (`f31f96f`) returned NEEDS REVISION (five MED, LOG 14:15Z).
Rev-16 (`ff6e9b3`) returned NEEDS REVISION (two MED test-contract fixes, LOG 14:32Z); rev-17 (`262949c`) was APPROVED WITH NOTES (LOW only, LOG 14:44Z) and
Amendment 5 is accepted. R2 returned NEEDS REVISION (R2-F1–F5, U16-80,
LOG 20:43Z). Frozen product R3 passed review with notes for those fixes on
macOS (U16-91); NEW-1 and NEW-2 are open. This is not candidate approval.
T95/forward was an oracle error (U16-81), now corrected and reviewed.
G1–G10 remain open as itemized in `bin/a3-product-r3/handback.txt`, including
G3's remaining raw acquisition/finalizer cases. Integration review N1
(envelope ordering) also remains open. PR #31 is collecting native
platform evidence for `befcc00`, not exact-head candidate acceptance.
The wiring review returned NEEDS REVISION (U16-89); the supervisor fix
(`befcc00`, also fixing the git_version and Windows errno oracles) is
under re-check. Native CI found two Linux-only R3 product gaps, T141(c)
and ACL63, which block R3 regardless of its review (U16-90).
S7's missing markers and incomplete PIB-431 execution fit the S6 analyzer
overflow that fails `internal/cli` on macOS, Linux and Windows (U16-94,
superseding U16-92's open cause). The overflow reproduced locally, and the
probe traced it to `runAnchoredClosure` (U16-95). Five new R3 tests fail in
the Windows full suite (U16-95). Wiring-r6 addresses the three r5 coverage
gaps but still awaits independent review and full-package validation
(U16-96). T118
cannot pass in hosted CI until the operator decides the `git_version`
question (U16-93). See U16-84–U16-96. No
v0.23.0 gate this window (U16-55).
The new 16-hour authorization supersedes the old
schedule blocker, but does not approve any product candidate or runner.
Full gate blocked pending a reviewed product candidate with passing
exact-head CI and fresh guarded admission. Independent review closed
rev6 R1 on rev7. The earlier attempt-02 fixture failure did not recur,
but its cause remains unknown; preserve evidence and stop on recurrence.
The operator extended the work window explicitly (confirmation 12).
Resource limits are unchanged; rev8's new bounds passed independent review
and fresh remote readiness (LOG 08:25Z). Each gate still needs its own
fresh guarded admission.

## Context for Next Agent

Keep the #25 downstream report, independent synthetic reproduction and
native acceptance distinct. Use only disposable evidence workspaces and
never rewrite downstream metadata. Do not retry lanes, signal external
processes, or clean the validation Mac under this assignment.

The interrupted implementation branch `t3/a3-verify-closure-history` is
preserved at
`/Users/jdbencardinop/.t3-fork-preview/worktrees/tpatch/t3-40935a89`.
It was clean at `61877ba` when inspected after cancellation. Do not
delete or reset it. After contract approval, inspect its state again
and reconcile it to the approved revision before resuming implementation;
do not use the rescinded U16-9 brief as dispatch authority.
