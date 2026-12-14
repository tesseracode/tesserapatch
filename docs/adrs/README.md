# Architecture Decision Records

*ADRs are created when a non-obvious technical decision needs to be documented. They are numbered sequentially.*

## Index

- [ADR-001: Add spf13/cobra as CLI Framework Dependency](ADR-001-cobra-dependency.md) — Accepted
- [ADR-002: Provider Strategy](ADR-002-provider-strategy.md) — Accepted
- [ADR-003: SDK Evaluation](ADR-003-sdk-evaluation.md) — Accepted
- [ADR-004: M10 Copilot Proxy UX](ADR-004-m10-copilot-proxy-ux.md) — Accepted
- [ADR-005: M11 Native Copilot Provider](ADR-005-m11-native-copilot-provider.md) — Accepted
- [ADR-010: Provider-Assisted Conflict Resolver](ADR-010-provider-conflict-resolver.md) — Accepted
- [ADR-011: Feature Dependency DAG](ADR-011-feature-dependencies.md) — Accepted
- [ADR-012: Feature Tested State](ADR-012-feature-tested-state.md) — Superseded by ADR-013
- [ADR-013: Verify Freshness Overlay](ADR-013-verify-freshness-overlay.md) — Accepted
- [ADR-014: Smart Endpoint Routing for the copilot-api Proxy](ADR-014-smart-endpoint-routing.md) — Accepted
- [ADR-015: Prior-Art Mapping for Identity Duality, Operation Log, and Stack Primitives](ADR-015-prior-art-identity-mapping.md) — Accepted (research framework)
- [ADR-027: Capture Context Privacy Boundary](ADR-027-capture-context-privacy-boundary.md) — Accepted
- [ADR-028: Supersession Edge Model](ADR-028-supersession-edge-model.md) — Accepted
- [ADR-029: Write-file Recipe Safety](ADR-029-write-file-recipe-safety.md) — Accepted
- [ADR-034: Rooted Filesystem Inspection Boundary](ADR-034-rooted-filesystem-inspection-boundary.md) — Accepted (2026-08-13), errata rev-3 (2026-08-17, three `openFlags()` build halves, no decision change); companion to accepted [PRD-artifact-validation-and-provenance](../prds/PRD-artifact-validation-and-provenance.md) rev-5 (errata rev-6)
- [ADR-035: Intent Bundle Publication and History](ADR-035-intent-bundle-publication-and-history.md) — **Historical readiness snapshot (2026-08-30; not current release status):** Accepted (2026-08-14), no-decision errata through rev-19 accepted jointly on 2026-08-29, and rev-20's bounded selector diagnostic amendment accepted on 2026-08-30; companion to accepted [PRD-prepare-intent-bundle](../prds/PRD-prepare-intent-bundle.md) rev-20. Decisions D1–D21. The mutating implementation (PRD §17.2 slices S1–S7, GH #23) and its acceptance are complete; release authorization is pending. **Current disposition (2026-09-23): shipped in v0.16.0; the historical pending-authorization statement is resolved.**
- [ADR-036: Recipe Generation and Coverage Authority](ADR-036-recipe-coverage-authority.md) — Accepted rev-7 (2026-09-01, after rev-0 through rev-6 NEEDS REVISION and rev-7 APPROVED); companion to accepted [PRD-recipe-generation-authority](../prds/PRD-recipe-generation-authority.md) rev-7, GH #15, and prerequisite for GH #13. Decisions D1–D17; amends [ADR-029](ADR-029-write-file-recipe-safety.md) D3 for exact-postimage recognition while preserving D7 supersession severity.
- [ADR-037: Reconcile Operation-Replay Candidate Authority](ADR-037-reconcile-operation-replay-candidate-authority.md) — Accepted rev-7 (2026-09-22 independent planning review) with [ADR-043](ADR-043-operation-candidate-capture-evidence.md) and the [companion PRD](../prds/PRD-reconcile-operation-replay-candidate.md). GH #15's v0.17.0 release and ADR-041 §7 planning prerequisites are satisfied. GH #13 implementation remains a separate assignment; target v0.18.0 is unchanged. Mechanical documentation-wave closure is pending resource-gated checks.
- [ADR-038: Bounded In-Memory Observation Image Retention](ADR-038-observation-image-retention.md) — Accepted (2026-09-07, GH #15 S2 independent review). A shared 32 MiB image budget, streaming Git bodies, and isolated recorder ownership retain exact preimages without unbounded body storage.
- [ADR-039: Conservative v1 Coverage-Complete Operation Domain](ADR-039-coverage-complete-operation-domain.md) — Accepted operator policy (2026-09-08, GH #15 S3). Complete coverage admits only preimage-bearing write-file operations; broader-domain planning is deferred to GH #24. No wire-schema or execution change.
- [ADR-040: P2 Publication Reasons Preserve Semantic Truth](ADR-040-p2-publication-reason-semantics.md) — Accepted operator policy (2026-09-09, GH #15 S4). D3's semantic rewrite-reason conditions remain authoritative for P2; non-D16 formatting mismatch does not fabricate reasons or origin. ADR-039 and the wire schema are unchanged.
- [ADR-041: Independent Capture-Event Consistency Evidence](ADR-041-independent-capture-event-evidence.md) — Accepted rev-1 (2026-09-09, GH #15 S5 independent contract review), implemented and shipped in v0.17.0. Deterministic companion evidence precedes final coverage publication; read-time pairing preserves capture authority across same-patch events. Includes bounded incomplete proofs, captured parent exclusions and 42 supplemental cases. The separate GH #13 follow-up in §7 is accepted as ADR-043/ADR-037/PRD rev-7; no replay implementation is dispatched.
- [ADR-042: Ordered Recipe No-op Proof](ADR-042-ordered-recipe-noop-proof.md) — Accepted (2026-09-09, GH #15 S5 independent rev-1 clarification/correction review), implemented and shipped in v0.17.0. Initial-tree write permission is separate from ordered no-write witnesses; bounded prefix materialization does not cap streaming exact equality. Alias containment, gate-input dependencies and existing refusal/supersession semantics remain enforced.
- [ADR-043: Operation-candidate Capture-evidence Identity Binding](ADR-043-operation-candidate-capture-evidence.md) — Accepted (2026-09-22 independent planning review), operator-selected canonical capture-event digest in candidate identity. Companion amendment to ADR-037/PRD rev-7 addressing ADR-041 §7; no runtime implementation authority.

- [ADR-052: Guarded serial admission on the old validation Mac](ADR-052-old-mac-serial-admission.md) — Accepted (2026-11-29), a reversible host-specific serial validation policy, not a product decision or authorization for lane mode.
- [ADR-053: Same-byte binding correction — read-only assessment implementation](ADR-053-same-byte-binding-correction-implementation.md) — Proposed (2026-12-14, GH #29 C1), records OL-D107 decisions 5–9 as implemented in the read-only `feature patch correct-bindings` preview, the report schema, codes and plan ID, the zero-write fix, the OL-D110 access-time exclusion and empty-lane diagnostic, and a barrier finding for C2b; revised for the OL-D114 review (Linux/macOS host gate D1, `.tpatch/` patch scope D2, fixed trailer grammar D3, substitution closure and Rule 6, resource caps). No publisher.

## Locked-In Decisions (from review process)

These decisions were made during the three-team review and are pre-approved. They do not need individual ADRs unless they are revisited:

1. ~~Go with zero external dependencies~~ → Amended by ADR-001: minimal deps (cobra/pflag only)
2. 4-phase reconciliation architecture
3. Deterministic apply recipe format
4. Path traversal protection
5. Secret-by-reference pattern
6. 6 skill formats with parity guard
7. Heuristic offline fallback
8. Untracked file capture in patches
9. `upstream.lock` + `steering/` directory
10. YAML for config, JSON for structured artifacts, Markdown for human docs
