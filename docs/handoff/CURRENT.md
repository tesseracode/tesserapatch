# Current Handoff

## Status

**Cluster state**: IN PROGRESS

ON: serial old-Mac validation under ordinary load and post-release
documentation. **Gate02 (rev3) FAILED on two runner defects, not candidate
evidence; rev4 repair independently APPROVED WITH NOTES (ON-D20); full serial
gate gate03 (TAG 2137) running on the validation Mac; ON is not ACCEPTED.** The GH #13
guidance (`1e25da1`, pushed in `57a977c`) retains independent source approval.
Frozen gate candidate `2fd0eea` is unchanged; its exact-head CI passed, and
the full old-Mac serial gate is still required. This later tracking state
does not replace the frozen candidate.

## Active Task

- **Task ID / status**: ON, source approved; candidate CI green; gate02
  (rev3) failed on runner defects; rev4 approved; gate03 running (ON-D20).
  Dispatch 2026-11-28T08:28:13Z.
- **WAVE_BASE**: `1f5e44bb18987a511fec12d618e6386974cc399a` (clean, fetched).
- **Handoff / cutoff for new work**: 2026-11-28T23:28:13Z. An already
  admitted validation may finish by 2026-11-29T03:28:13Z; no new run in the tail.

## Session Summary

Operator authorized starting the November 24 plan now, replacing its quiet
admission requirement with an instrumented serial trial under ordinary load.
No lane retry. No release. No changes to downstream products or manifests.

## Current State

Scope: GH #13 current replay wording, GH #28 request convention/gaps, GH #29
stale binding assessment, and an inventory-first GH #18–20 disposition.
Measure natural contention; never manufacture memory pressure to hit a limit.
GH #13 wording shipped at `57a977c`. Synthetic GH #28/#29 examples ran on the
coordinator (ON-D9) and confirm ON-D4/D5: GH #28 is manual only; GH #29 has no
same-byte repair and doctor D2/D10 do not report either binding gap. Results:
`bin/on-20261128/triage/findings.md`. No downstream access or historical
reproduction claimed. GH #28/#29 comments (synthetic, pinned to `57a977c`)
are posted; both issues stay open. The candidate clone is pre-staged.
Independent review rejected runner delivery `bc4d3066`; its launch wrapper
is disabled (ON-D12). No full gate started.
The feasibility follow-up found no demonstrated compatible descendant
ownership boundary within the authorized host constraints. Delivery
`7a0bb95f` is refusal-only, not a repaired runner; H2/M1 were deferred there.
Runner iteration stopped (ON-D13), with evidence under
`bin/on-20261128/runner/on-d12-blocked/`. At 18:29Z the operator approved
reopening under ON-D14: honest best-effort descendant handling matching the
MW/FW precedent, plus H2/M1 fixes; a new delivery needs independent review.
Rev2 delivered at 19:23Z (`94465ff8`, `runner/rev2/`); the implementer reports
H1/H2/M1 repairs and successful fixtures/smokes. ON-D15 dispatches a fresh
independent review of the exact delivery, including the disclosed post-run
resource-sampling gap. Neither delivery nor disclosure is gate approval.
At 19:35Z the independent review returned NEEDS REVISION: resource/deadline
enforcement ends before grace; unknown cwd can conceal an owned orphan;
relay scan failure can remain a successful stage. H2/M1 are confirmed fixed.
ON-D16 authorizes a separate rev3 repair, regressions, fixtures/smokes and a
new independent review. Rev2 is preserved and may not run the full gate.
Rev3 delivered at 20:00Z (`55e8c0f7`, `runner/rev3/`): implementer reports
F1–F3 fixed, 97/97 fixtures on each host with zero skips, and normal plus
real escaped-writer smokes passing at `2fd0eea`. ON-D17 dispatched a fresh
independent review at 20:02Z; at 20:22Z it returned APPROVED WITH NOTES
(F1–F3 fixed, H2/M1 preserved, one LOW fail-closed mid-exit race deferred).
ON-D18 launched gate02 via `bin/on-20261128/gate02-launch.sh` (SHA-256
`ce0d9dce…`) at 20:23:50Z: fresh clone `on-20261128-2030-gate02-src` at
`2fd0eea` (clean, origin URL and ancestry checked), fresh ambient baseline
`ambient-gate02-2030`, then prepare and the unchanged serial gate. Host-side
logs: `$ON/gate02-2030-{wrapper,driver}.log`, `gate02-2030-metrics.json`,
evidence in the harness; coordinator log
`bin/on-20261128/gate02-2030-local.log`.
Gate02 FAILED (exit 1) at 21:15:25Z in [8/8] shard 1 after [1/8]–[7/8]
passed. Both causes are runner defects (LOG "Gate — ON gate02"): the 45-min
per-command bound is below the measured 2,916 s shard 1, and the injected
workload `LC_ALL=C` fails `internal/gitutil`
`TestUnrelatedCallersKeepTheirEnvironment` (FW/MW did not inject it).
Resources stayed healthy. ON-D19: supervisor-built rev4 (`runner/rev4/`)
raises the bound to 75 min and drops the injected `LC_ALL`/
`GIT_TERMINAL_PROMPT`; fixtures on both hosts and a fresh independent review
precede one new-TAG launch before 23:28:13Z.
Rev4 delivered at 21:28Z (`b450446c`): 99/99 fixtures on both hosts, zero
skips (one disclosed fixture race on the first coordinator run). A fresh
independent review was dispatched at 21:30Z; it returned APPROVED WITH NOTES
at 21:37Z. ON-D20 launched gate03 (TAG 2137, `gate03-launch.sh` `6f657c43…`)
at 21:37:21Z; source checks passed. Host-side logs
`$ON/gate03-2137-{wrapper,driver}.log`, `gate03-2137-metrics.json`;
coordinator log `bin/on-20261128/gate03-2137-local.log`.

## Files Changed

Dispatch: CURRENT, HISTORY, ROADMAP and supervisor LOG. Docs and guards:
`8c28535`, `1e25da1` (15 files: README, template README, nine guides, three
guard tests and one chain call). Private run evidence: `bin/on-20261128/`.

## Test Results

`1e25da1` corrections are independently APPROVED and pushed as `57a977c`;
exact-source CI 46128309611 passed all five test jobs (ON-D8). Runner repair:
69/69 fixtures on both hosts and smoke-04 PASS on the validation host in the
implementer's run. Independent review: 63 passed, six skipped for pressure;
separate checks identified two HIGH findings and one MEDIUM. Synthetic demos
v1/v2 and the regenerate probe PASS on a clean
`57a977c` binary. Full old-Mac gate not yet run.
Refusal-only follow-up: six tests passed, zero skipped; supervisor rerun also
passed (0.316 s), with all eight artifact hashes matching. This is not evidence
of working containment or a runnable gate. Candidate CI 46134651619 passed at
exact head `2fd0eea` (all five test jobs).
Rev2 implementer results: 90/90 fixtures on each host, zero skips;
smoke-09 2/2 PASS and smoke-10 real escaped-writer test PASS (64 s), observed
via cwd and exited within grace without signals. Intermediate smoke-08
returned `needs-inspection`; evidence is preserved, not counted as a pass.
Independent rev2 rerun: 90/90 fixtures, zero skips (126.254 s); delivery,
public/candidate and evidence pins match. Three extra fault probes reproduce
the blocking defects above; passing the fixture suite is not approval.
Gate02 (rev3, TAG 2030): [1/8]–[7/8] PASS; [8/8] stopped by the runner at
45 min in shard 1 — FAILED, not candidate evidence. Free memory 76–78%,
external Go 0/0/0, no swap growth, 1,369 samples, largest gap 2.28 s.

## Next Steps

1. Await gate03's terminal result (exit 0 passed, 1 failed, 3
   needs-inspection). Never relaunch TAG 2030 or 2137 or retry a stop.
   Deferred LOWs, after the gate only: skip ps `E` rows in `policy.py`
   (ON-D18); fix the fixture niceness assertion `test-runner.py:2063` (ON-D20).
2. Candidate CI 46134651619 passed; tracking pushes are allowed (ON-D10).
3. Gate02 is that launch (ON-D18). Report min free memory, peak
   external Go and swap separately from fixtures. If the coordinator stops
   mid-gate, inspect the host-side logs, metrics and terminal evidence before
   drawing a conclusion. A short SSH-drop probe was not a full-gate test.
   Do not relaunch an existing TAG.
4. GH #28/#29 synthetic findings are posted; both stay open. GH #18–20
   dispositions remain proposals.
5. After gate and CI pass: LOG acceptance, HISTORY, ROADMAP and CURRENT IDLE.

## Blockers

ON-D13's all-descendant prerequisite is superseded by ON-D14. Three concrete
rev2 defects were repaired in rev3 and independently approved (ON-D18).
A descendant that leaves
the owned root and drops every link is an accepted, disclosed residual. The
coordinator is on AC power with `caffeinate -i` around the SSH client;
host-side logging covers a coordinator loss (ON-D11). Gate02 failed on
runner defects; rev4 was approved and gate03 is running.

## Context for Next Agent

Use the established pinned SSH connection. No host configuration changes,
terminating unrelated processes, or loosening test assertions/partition.
The experimental resource envelope does not change repository defaults.
