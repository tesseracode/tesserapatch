# Current Handoff

## Status

**Cluster state**: IN PROGRESS

ON: serial old-Mac validation under ordinary load and post-release
documentation. **Mac gate reopened (ON-D14): runner repair pending
independent review; ON is not ACCEPTED.** The GH #13
guidance (`1e25da1`, pushed in `57a977c`) retains independent source approval.
Frozen gate candidate `2fd0eea` is unchanged; the full old-Mac serial gate and
its exact-head CI are still required. This later tracking state does not
replace the frozen candidate.

## Active Task

- **Task ID / status**: ON, source approved; candidate CI green; runner
  repair under ON-D14 in progress.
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
`7a0bb95f` is refusal-only, not a repaired runner; H2/M1 remain deferred.
Runner iteration stopped (ON-D13), with evidence under
`bin/on-20261128/runner/on-d12-blocked/`. At 18:29Z the operator approved
reopening under ON-D14: honest best-effort descendant handling matching the
MW/FW precedent, plus H2/M1 fixes; a new delivery needs independent review.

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

## Next Steps

1. Repair the private runner under ON-D14 (honest best-effort ownership,
   owned-root attribution, bounded post-run grace, H2/M1 fixes with tests);
   then obtain a fresh independent review. Any change of validation target
   still needs explicit approval.
2. Candidate CI 46134651619 passed; tracking pushes are allowed (ON-D10).
3. Only after approval, prepare a new launcher pinned to the approved digest
   and run it over the pinned SSH route (fresh ambient baseline, prepare,
   one unchanged full serial gate),
   launched well before the 23:28:13Z cutoff. Report min free memory, peak
   external Go and swap separately from fixtures. If the coordinator stops
   mid-gate, inspect the host-side logs, metrics and terminal evidence before
   drawing a conclusion. A short SSH-drop probe was not a full-gate test.
   Do not relaunch an existing TAG.
4. GH #28/#29 synthetic findings are posted; both stay open. GH #18–20
   dispositions remain proposals.
5. After gate and CI pass: LOG acceptance, HISTORY, ROADMAP and CURRENT IDLE.

## Blockers

ON-D13's all-descendant prerequisite is superseded by ON-D14; the gate waits
only on the repaired runner's independent approval. A descendant that leaves
the owned root and drops every link is an accepted, disclosed residual. The
coordinator's battery is a separate continuity risk (ON-D11). No full gate
is running.

## Context for Next Agent

Use the established pinned SSH connection. No host configuration changes,
terminating unrelated processes, or loosening test assertions/partition.
The experimental resource envelope does not change repository defaults.
