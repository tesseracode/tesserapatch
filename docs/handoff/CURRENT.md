# Current Handoff

## Status

**Cluster state**: IN PROGRESS

#25 overnight fix window authorized 2026-11-29T09:20Z: review an ADR-013
Amendment 5 (slice A3) contract first, then implement. Release v0.23.0
only if contract and code review, exact-head CI, the serial gate and
`make release-check` all pass. No candidate, tag or Mac gate yet. ON
acceptance applies to `2fd0eea` only; prior handoff is in HISTORY.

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
- **Status:** Contract drafting (delegated) and private old-Mac runner
  rev6 window update (delegated) in parallel; non-overlapping files.

## Session Summary

- #25 takes release priority. The reported parent's landing precedes the
  dependent's historical base. The question is whether *intervening recorded
  transformations* explain the missing parent postimage, not whether an
  older or newer landing should be chosen. See the overlap PRD §2.6.
- The operator adopted ON's guarded **serial** policy on the old Mac.
  ADR-052 and AGENTS describe admission, continuous stops and scope.
- #28 remains open: the manual procedure and typed-condition backlog item
  are in ROADMAP. #29's proposed separate receipt is in ADR-024; #18–20
  inventory and ADR drafting are authorized, not migration writers.

## Current State

Read-only Git tree inventory started for `tesseracode/copilot-api`.
At `e2d7ce457f11ba077f508c360adac03a4db0e8ad`, 24 of 53 features with a
canonical patch lacked a generation manifest. At
`4e4531910a913af52bda2a693a2ea17a437f8035`, 24 of 57 did.
These are artifact-presence counts only, not a verify result, compatibility
assessment, or proof of historical authorship. No downstream writes.

## Files Changed

AGENTS, ADR-052 and ADR index; ADR-024 proposal; legacy migration PRD §10;
overlap PRD §2.6; ROADMAP, CURRENT, HISTORY and supervisor LOG.

## Test Results

Pre-investigation head `2c239e8` passed hosted CI 46225847513. Product code
and shipped verify semantics have not changed. The accepted ON gate is not
evidence for a future release candidate.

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

1. Synthetic result and controls are captured. Obtain immutable
   downstream inputs for the **new** 34-commit case before calling that
   specific incident independently reproduced.
2. Before widening verify, review a narrowly bounded ADR-013 A3 contract,
   negative controls and resource limits. A documentation-only release must
   not be presented as fixing the native verdict.
3. Before release, include CHANGELOG and release pin in gated source,
   get independent review, exact-head CI and the unchanged full serial
   gate, then run `make release-check RELEASE=<version> GATED=<sha>`.
   Gate time alone was about three hours in recent runs.
4. Separately: continue #19 inventory and compatibility/recovery design,
   then #20 + #29 joint receipt design, then #18 conversion assessment.

## Blockers

No blocker to investigation. A native release needs a reviewed contract,
evidence and gates. A new old-Mac run requires a current, independently
reviewed runner/window; expired ON dates and unreviewed rev5 do not qualify.

## Context for Next Agent

Keep the #25 downstream report, independent synthetic reproduction and
native acceptance distinct. Use only disposable evidence workspaces and
never rewrite downstream metadata. Do not retry lanes, signal external
processes, or clean the validation Mac under this assignment.
