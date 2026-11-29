# ADR-052: Guarded serial admission on the old validation Mac

**Status:** Accepted by operator, 2026-11-29; host-specific and reversible.

The old quiet-window rule can keep tests queued while unrelated work is
healthy. ON gate03 ran the unchanged serial partition in 2 h 50 min under
the following policy. Free memory actually stayed at 75–78% and external
Go at zero: the run supports using the policy, not a claim that a full
gate has succeeded at its limits.

- Run one validation workload, at +10 niceness, with lanes explicitly off.
  Keep the toolchain, test partition, timeouts and all eight checks. For a
  full gate, use a fresh, clean checkout of the exact candidate.
- Capture about five minutes of ambient telemetry with no validation work.
  Verify the pinned capture on the same host and boot, at most 15 minutes
  old at admission. Fix the external-Go ceiling at the rounded-up median
  count plus three; do not reset it as other work comes and goes.
- Admit each command only on fresh telemetry: normal OS pressure, reported
  available memory **at least 20%**, at least 8 GiB disk free, no competing
  validation job, and external Go at or below the ceiling. Bound admission
  to 120 seconds. Load, pre-existing swap usage and the lack of a quiet
  minute do not themselves block. The 20% floor is a launch check, not an
  instruction to kill a healthy running command.
- Monitor through cleanup. Stop on critical pressure, warning pressure for
  10 seconds, external Go above the ceiling for 15 seconds, disk below
  8 GiB, occupied swap growth over 512 MiB, total swap-outs over 1 GiB, or
  more than 128 MiB swapped out in a rolling 30 seconds. Preserve stale
  heartbeat (3.5 s), sample-gap (5 s), telemetry, deadline and ownership
  guards. No late PASS, silent retry, or signalling unrelated processes.
  Disclose observed survivors; unresolved ownership or failed cleanup
  needs inspection. Cleanup is best-effort, not universal containment.

This adopts the policy, not the expired ON launcher. Each window needs
explicit start/stop times, an independently reviewed runner with those
bounds, verified inputs and fresh evidence. No unattended gate under a
scratch clock or unreviewed delivery. This decision changes neither hosted
CI nor other hosts, authorizes no cleanup or lane experiment, and may be
revisited after the operator's maintenance or a resource stop.
