# Current Handoff

## Status

**Cluster state**: APPROVED

ON: serial old-Mac validation under ordinary load and post-release
documentation. APPROVED denotes independent source review approval of the
GH #13 guidance (`1e25da1`, pushed in `57a977c`), not approval of the private
runner. The gate candidate is `2fd0eea`; the full old-Mac serial gate and its
exact-head CI are still required before ON is ACCEPTED.

## Active Task

- **Task ID / status**: ON, candidate approved for validation; gate pending.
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

## Next Steps

1. Repair ownership/cleanup, post-reap signalling and backend admission in
   private tooling. If reliable ownership cannot be established within host
   constraints, report blocked. Otherwise obtain a fresh independent review.
2. Read this candidate's exact-head CI before any further push; keep later
   tracking entries local until it completes (ON-D10).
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

Runner approval blocks the Mac gate (ON-D12). The coordinator's battery is
a separate continuity risk (ON-D11), not a change to Mac admission.

## Context for Next Agent

Use the established pinned SSH connection. No host configuration changes,
terminating unrelated processes, or loosening test assertions/partition.
The experimental resource envelope does not change repository defaults.
