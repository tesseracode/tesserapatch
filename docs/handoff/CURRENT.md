# Current Handoff

## Status

**Cluster state**: IDLE

**ON ACCEPTED at `2fd0eea`; no new release.** GH #13 replay guidance and
GH #28/#29 synthetic triage are done, GH #18–20 dispositions are proposed;
the full guarded serial gate passed on the old validation Mac under ordinary
load, and exact-candidate hosted CI passed. v0.22.0 remains current. No next
implementation task is authorized.

## Active Task

- **Task ID**: ON complete; IDLE
- **Milestone**: Post-v0.22 documentation, triage and old-Mac validation
- **Description**: Corrected stale GH #13 replay wording with guards;
  posted synthetic GH #28/#29 findings; proposed GH #18–20 dispositions;
  validated the frozen candidate with the full serial gate.
- **Status**: Complete; tracking-only consolidation after gated acceptance
- **Window**: 2026-11-28T08:28:13Z, new-work cutoff 23:28:13Z, tail
  2026-11-29T03:28:13Z
- **WAVE_BASE**: `1f5e44bb18987a511fec12d618e6386974cc399a`
- **Gated commit**: `2fd0eea440f9f14c3dac188eae1bf37fb1f967fb`

## Session Summary

- `8c28535` and `1e25da1` describe the shipped opt-in GH #13 replay
  candidates in the current guides, with guard coverage; independently
  APPROVED and pushed in `57a977c`; CI 46128309611 passed.
- GH #28/#29 synthetic findings (pinned to `57a977c`) are posted; both
  issues stay open. GH #18–20 dispositions remain proposals.
- The private serial runner went through rejected, blocked (ON-D13) and
  reopened (ON-D14) states, then rev2 NEEDS REVISION, rev3 APPROVED WITH
  NOTES. Gate02 (rev3) failed on two runner defects: a 45-minute
  per-command bound below the 2,916 s shard 1, and an injected workload
  `LC_ALL=C`. Supervisor-built rev4 fixed both and was independently
  APPROVED WITH NOTES (ON-D20).
- Gate03 (rev4, TAG 2137) PASSED: 39/39 commands, 36 uncached test
  commands, 8/8 mechanical checks, 10,188.8 s, completed
  2026-11-29T00:32:15Z, with normal pressure, no swap growth and no
  external Go. Candidate CI 46134651619 passed.
- The accepted handoff was archived byte-for-byte at 2026-11-29T00:34:21Z
  in HISTORY; its 9,189-byte body SHA-256 is
  `7b39bb23797076bd0657026ed1e58212b045b42bf7418e7b66d4d6b647860948`.
  The previous 1,434,392-byte HISTORY prefix is unchanged.

## Current State

Nothing is running. The validation Mac's gate process exited with no
survivors; its checkouts and harnesses remain under the private validation
base. Repository defaults (lane mode, partition, admission policy) are
unchanged; the ON resource envelope was a window-specific trial.

## Files Changed

Consolidation: CURRENT, HISTORY, LOG and ROADMAP only. Private evidence:
`bin/on-20261128/` (ignored), including `gate03-evidence/`, runner
deliveries `runner/rev{2,3,4}/` and `archive-receipt.txt`.

## Test Results

Gate03 PASS at `2fd0eea` (see LOG "Acceptance — ON `2fd0eea`"). Candidate
CI 46134651619 and tracking-head CI 46192623809 passed.

## Next Steps

1. Await operator direction; no task is authorized.
2. Optional follow-ups for operator choice:
   - Private runner LOWs: skip ps `E` rows in `policy.py` (ON-D18); make
     the fixture niceness assertion tolerate an exited grandchild (ON-D20).
   - Repository hermeticity: `internal/gitutil`
     `TestUnrelatedCallersKeepTheirEnvironment` fails when the ambient
     environment already sets `LC_ALL=C` (CI and gates do not).
   - GH #28/#29 remain open; GH #18–20 proposals await decisions.
   - Lane retry and machine cleanup remain operator-owned.

## Blockers

None.

## Context for Next Agent

- Full ON handoff and decisions are archived in HISTORY; reviews, the
  gate02 failure and acceptance are in supervisor LOG.
- Private evidence: `bin/on-20261128/` (ignored). Never reuse gate TAGs
  2030 or 2137.
- Validation uses the inherited pinned-host-key SSH route; keep connection
  details private.
- Stage explicit file paths; every commit includes the Copilot trailer.
- A new wave needs a fresh fetched WAVE_BASE and explicit scope.
