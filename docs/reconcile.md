# Reconcile Workflow

`tpatch reconcile` maintains a feature's applied state as the upstream tree changes: it re-evaluates the recorded patch, records the machine verdict, appends evidence to explain that verdict, and writes revision entries when a confirmation or review pass changes how humans should interpret the result (ADR-025 D1-D13; PRD-reconcile-verdict-evidence §1, §3, §6; PRD-reconcile-revision-pass-log §1, §3, §6).

## Pipeline overview

Reconcile has two layers: the classical verdict engine decides a raw outcome, then the v0.11 evidence/revision pipeline records why that outcome is trustworthy, suspicious, or blocked (ADR-025 D4, D13; PRD-reconcile-verdict-evidence §3.1, §6).

```text
raw verdict engine
  reverse-apply / patch-id / operation-level / provider-semantic / forward-apply
        |
        v
evidence + review pipeline
  verdict evidence
  -> file-novelty
  -> hunk-overlap
  -> path-restructure
  -> blocked taxonomy
  -> upstreamed confirmation gate
  -> revision-pass writer
```

| Order | Pass | What it records |
|---:|---|---|
| 1 | Reverse-apply detection | Phase-1 evidence that the recorded patch is already present; phase-1.5 patch-id evidence is the high-confidence upstream match path (ADR-025 D4-D5, D9; PRD-reconcile-verdict-evidence §3.1, §6). |
| 2 | File-novelty classifier | `file-novelty` evidence for whether patch paths are all new, mixed additive, existing-file modifications, delete/rename cases, or unknown (ADR-025 D4, D13; PRD-reconcile-file-novelty-classifier §3, §6). |
| 3 | Hunk-overlap detector | `hunk-overlap` evidence for line-range overlap on modified paths, including `nearby-window=3` (ADR-025 D4, D13; PRD-reconcile-hunk-overlap-detector §3-§4, §6). |
| 4 | Path-restructure detector | `path-restructure` evidence for prefix moves, splits, deletions, mixed cases, none, or unknown (ADR-025 D4, D13; PRD-reconcile-path-restructure-detector §3, §6). |
| 5 | Blocked-verdict taxonomy | A deterministic blocked category and recommended action derived from dependency labels plus file, hunk, and path evidence (ADR-025 D13; PRD-reconcile-blocked-verdict-taxonomy §3-§4, §6). |
| 6 | Confirmation gate | Converts raw `upstreamed` candidates into `confirmed-upstreamed` or `rejected-upstreamed` review verdicts before retirement (ADR-025 D8-D9; PRD-upstreamed-confirmation-gate §3-§6). |
| 7 | Revision-pass writer | Appends review/correction entries that link back to evidence attempts and explain confirmation, rejection, cleanup, or later human action (ADR-025 D6-D7; PRD-reconcile-revision-pass-log §3-§6). |

## Recipe coverage is not a new reconcile replay path

The GH #15 implementation (shipped in v0.17.0) adds producer and
reader authority; it is not the GH #13 operation replay candidate stage.
Recipe coverage is necessary, not sufficient, for future replay eligibility; it is not cross-base safety.
A warn/exit0 coverage row is not eligibility and never grants replay permission.
Existing verdict, confirmation, patch application and landing/attestation
rules remain independent; no persisted replay anchor or automatic new
recipe replay path is added.

Accept refresh, including resolver auto-accept, is P3 in the
[seven-producer inventory](../SPEC.md#seven-governed-producers):
`producer: reconcile-accept`, `capture.mode: reconcile`. It observes the
accepted upstream reference and resulting patch before rewriting
`post-apply.patch`, preserving `apply-recipe.json`. Even an identical or
empty patch write owes publication; no generation append is required for
that obligation.

The final artifact publication is atomic `recipe-capture-event.json` (**E**)
then atomic `recipe-coverage.json` (**C**), not a cross-file or whole-worktree
transaction. Earlier changes can remain on failure, which returns non-zero.
E is unkeyed consistency evidence, not authentication/history. Readers
independently reconstruct and revalidate the proof; absent C is still legacy
even with E present.

Publication reports complete or incomplete with exact sorted reasons. A
preserved recipe unable to explain the refreshed patch raises the paired
`producer-patch-rewrite` / `recipe-not-regenerated` reasons. Resolver
acceptance does not regenerate recipes or gain completeness from its producer label.
Complete v1 requires preimage-bearing `write-file` operations (including
explicit-empty creation) and all ten predicates, not replacement, append
or ungated writes. D16 generated origin is a separate full canonical-byte
comparison, never historical origin.

Use `verify` and read-only doctor D10 to inspect after acceptance. Missing
legacy coverage/old stale markers stay verify-green absent other failures;
that does not certify a replay. D10 remains warning-only and non-fixing
even with `--fix`. Follow regeneration guidance only when its actual
record plan passes; otherwise review the canonical patch, capture and
state manually rather than treating a new upstream base as a regeneration
instruction.

## Operation replay candidates (GH #13; v0.18.0)

GH #13 operation replay candidates (shipped in v0.18.0) are opt-in and default
off; coverage alone grants neither eligibility nor replay authority. Opt in by
setting `operation_candidate_enabled: true` directly in `.tpatch/config.yaml`;
`tpatch config set` does not expose it. With the gate off, reconcile keeps the
legacy evaluator and confirmation behavior.

With the gate on, phase 2 independently rederives E1-E15 from the complete
coverage/capture-event pair and one immutable upstream commit. Stored labels,
confidence and hashes are not authority, and no replay anchors are persisted.
Only a single-slug invocation for an `applied` or
`blocked` feature qualifies. An unsafe, conflicting, unsupported or ambiguous
effect withholds the whole candidate, never a partial one.

Phase 2 holds an applicable derivation in memory without suppressing phases 3
and 4. For a phase-2 operation match with every effect already present
upstream, the feature retires only with the CG1-CG7 confirming proof; failed
confirmation never retires it. Independent patch-id and reverse-apply
confirmation routes remain available. A phase-3 `upstreamed` decision takes
precedence, subject to confirmation; other provider answers fall through to
phase 4. A clean phase-4 reapply also wins. On a three-way conflict, `--resolve`
takes the resolver path; it does not universally suppress publication.
Both `phase-4-forward-apply-conflicts` and `phase-4-blocked` can finalize a
candidate, returning `still_needed` with phase `phase-2-operation-candidate`.
Nothing is auto-accepted. Accept or reject a pending candidate before
resolver actions.

| Action | Command |
|---|---|
| Review the diff | `tpatch reconcile --candidate-diff <slug>` |
| Explicitly accept | `tpatch reconcile --accept-candidate <slug>` |
| Reject and prune | `tpatch reconcile --reject-candidate <slug>` |
| Clear rejected IDs | `tpatch reconcile --clear-candidate-rejections <slug>` |
| Explicit recovery | `tpatch reconcile --resume-candidate-recovery <slug>` |

Each command takes exactly one slug as its flag value. Only `--path` and
`--format human|json` may accompany an executing action; `--help` still
prints help. Resolver `--accept`, `--reject`
and `--shadow-diff` remain separate, not aliases.

Candidate acceptance is P3 (`reconcile-accept`) in the
[seven-producer inventory](../SPEC.md#seven-governed-producers). It rederives
the candidate, runs any configured `test_command`, then publishes the residual
patch, the regenerated recipe and E then C under journaled, rollback-capable
acceptance. It does not rewrite the live Git index, refs, reflogs or commit
history. If an interruption leaves an acceptance journal, reconcile reports
`recovery-required` until explicit recovery succeeds with
`tpatch reconcile --resume-candidate-recovery <slug>`. An interruption
before the journal exists can be retried with ordinary acceptance. See the
[candidate contract](../SPEC.md#operation-replay-candidates-gh-13-v0180).

## Evidence and revision artifacts

### `reconcile-evidence.jsonl`

Evidence attempts live at `.tpatch/features/<slug>/artifacts/reconcile-evidence.jsonl`; the file is append-only JSONL, one newline-terminated object per attempt, with per-line `schema_version: 1` and strict v1 fields/enums (ADR-025 D1-D2, D4). Each evidence entry uses content-addressed `attempt_id` values shaped as `re_<12hex>`; the hash excludes `attempt_id` itself and includes the normalized identity fields and sorted arrays (ADR-025 D3). Evidence entries are audit detail; `status.json` remains current state, and status JSON can expose an `evidence_artifact` reference when valid evidence exists (PRD-reconcile-verdict-evidence §4-§6; ADR-025 D1).

Synthetic evidence entry (not copied from any repository):

```json
{
  "schema_version": 1,
  "feature_slug": "demo-feature",
  "attempt_id": "re_e6a802d2a675",
  "upstream_ref": "upstream/main",
  "upstream_commit": "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
  "base_commit": "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb",
  "raw_reconcile_verdict": "blocked",
  "phase": "phase-3.5",
  "evidence_kind": "hunk-overlap",
  "confidence": "medium",
  "matched_paths": ["src/example.go"],
  "matched_operations": [
    "nearby-window=3",
    "src/example.go:hunk_4d2a9c:context-only:nearby=1"
  ],
  "match_origin": "unknown",
  "upstream_commit_refs": [],
  "pre_reconcile_presence": "present",
  "requires_confirmation": false,
  "reason_code": "context-only"
}
```

### `reconcile-revisions.jsonl`

Revision corrections live at `.tpatch/features/<slug>/artifacts/reconcile-revisions.jsonl`; the file is append-only JSONL, one newline-terminated object per correction, with `entry_id`, `feature_slug`, `evidence_attempt_id`, raw verdict, review verdict, final feature state, action, reason code, validation refs, optional supersedure, and optional `refs` (ADR-025 D6, D12; PRD-reconcile-revision-pass-log §3, §6). Revision entries use content-addressed `rr_<12hex>` IDs and closed v1 enums for `review_verdict` and `action_taken` (ADR-025 D6-D7).

Synthetic revision entry (not copied from any repository):

```json
{
  "schema_version": 1,
  "entry_id": "rr_fe613be10f5b",
  "feature_slug": "demo-feature",
  "evidence_attempt_id": "re_e6a802d2a675",
  "raw_reconcile_verdict": "blocked",
  "review_verdict": "false-negative",
  "final_feature_state": "applied",
  "action_taken": "reapplied-and-recorded",
  "reason_code": "false-negative-blocked",
  "validation_refs": [
    {
      "kind": "test-command",
      "value": "go test ./...",
      "result": "pass"
    }
  ]
}
```

### Strict writers, lenient readers, and privacy

Writers refuse to append when pre-existing JSONL is malformed; read-only status/list surfaces keep loading `status.json` current truth and report artifact problems rather than silently repairing or truncating audit files (ADR-025 D11; PRD-reconcile-verdict-evidence §5-§6; PRD-reconcile-revision-pass-log §5-§6). `tpatch reconcile review list <slug> --json` emits a JSON envelope with `revisions` plus `corrupt_entries`; if corrupt lines exist, valid entries remain in the payload and the command exits non-zero (PRD-reconcile-revision-pass-log §5-§6). Neither JSONL artifact may persist source bodies, provider transcripts, prompt text, vectors, or embeddings; v1 is limited to paths, hashes, operation IDs, enum codes, verdicts, refs/commits, counts, validation references, and cross-artifact IDs (ADR-025 D10; PRD-reconcile-verdict-evidence §2, §6; PRD-reconcile-revision-pass-log §2, §6).

## Verdict, label, and category surfaces

- Human reconcile output renders an unconfirmed raw `upstreamed` as `[upstreamed-candidate]`; JSON keeps the programmatic truth as `outcome: "blocked"` with `review_verdict: "rejected-upstreamed"` so automation can reconstruct the gate decision without inventing a new outcome (ADR-025 D8; PRD-upstreamed-confirmation-gate §3-§6).
- When a reconcile pass emits evidence, default human output gains a short evidence hint in this format (PRD-reconcile-verdict-evidence §4):

  ```text
  session-search: upstreamed-candidate (low confidence)
    evidence: phase-2 recipe-operation-match
    review: confirmation required before retirement
  ```

- Reachable patch-id evidence can auto-confirm an upstreamed verdict; low-confidence operation/provider candidates require confirmation and can be rejected by the gate (ADR-025 D9; PRD-upstreamed-confirmation-gate §5-§6).
- Blocked taxonomy has deterministic precedence: `dependency-blocked > validation-blocked > target-deleted > structural-conflict > edit-overlap > shifted-context > clean-additive > unknown-blocked` (PRD-reconcile-blocked-verdict-taxonomy §3, §6). The category is evidence/runtime metadata and display JSON (`blocked_category`, `recommended_action`), not a new persisted lifecycle state or `ReconcileOutcome` enum (ADR-025 D8, D13; PRD-reconcile-blocked-verdict-taxonomy §4-§6).
- File novelty persists PRD 6 evidence classifications as `reason_code` values `all-new-files`, `mixed-additive`, `modifies-existing-files`, `deletes-or-renames`, or `unknown`; the blocked taxonomy may map all-new or mixed-additive evidence into the user-facing `clean-additive` blocked category (ADR-025 D4, D13; PRD-reconcile-file-novelty-classifier §3-§6; PRD-reconcile-blocked-verdict-taxonomy §3).
- Hunk overlap persists `reason_code` values `none`, `context-only`, `edit-overlap`, `target-deleted`, `path-moved`, or `unknown`; the default nearby window is three lines and is included in evidence as `nearby-window=3` (ADR-025 D4, D13; PRD-reconcile-hunk-overlap-detector §3-§6).
- Path restructure persists `reason_code` values `prefix-move`, `prefix-split`, `target-deleted`, `mixed`, `none`, or `unknown`; default thresholds are config-driven with `prefix-split` at at least 3 moved files to at least 2 prefixes, and `prefix-move` at at least 5 moved files to one prefix (ADR-025 D4, D13; PRD-reconcile-path-restructure-detector §3-§6).

## v0.11 reconcile subcommands

The subcommand-specific flags for these v0.11 commands are shown below (PRD-upstreamed-confirmation-gate §3-§6; PRD-reconcile-revision-pass-log §4-§6; PRD-reconcile-retirement-state-audit §3, §6). The root persistent flag `--path <dir>` (target repository path) is also supported on these subcommands via cobra's persistent-flag inheritance; see `tpatch --help`.

| Command | Flags | Behavior |
|---|---|---|
| `tpatch reconcile audit-retirement <slug>` | `--json` | Read-only audit of retired-feature dependency/status metadata; reports stale `satisfied_by` or base SHAs, affected child features, and cleanup-needed findings without mutating dependency or status metadata (PRD-reconcile-retirement-state-audit §3-§6). |
| `tpatch reconcile confirm-upstreamed <slug>` | `--json`, `--format human\|json` | PRD-named trigger for the confirmation/retirement path: requires the feature's latest reconcile state to be `upstreamed` or `review_verdict=confirmed-upstreamed`, runs the retirement audit, and may append `cleanup-needed` revision entries (ADR-025 D8-D9; PRD-upstreamed-confirmation-gate §3-§6; PRD-reconcile-retirement-state-audit §3, §6). |
| `tpatch reconcile review add <slug>` | Required: `--verdict`, `--action`, `--reason-code`. Optional: `--raw-verdict`, `--final-state`, `--evidence`. | Appends one revision-pass entry; it records review metadata only and does not perform a repair (ADR-025 D6-D7; PRD-reconcile-revision-pass-log §3-§6). |
| `tpatch reconcile review list <slug>` | `--json`, `--all` | Lists latest revision entries by default; `--all` includes superseded entries. JSON output is `{ "revisions": [...], "corrupt_entries": [...] }` and exits non-zero when corrupt entries are present (ADR-025 D6-D7, D11; PRD-reconcile-revision-pass-log §4-§6). |

`review add` accepts review verdicts `confirmed`, `false-positive`, `false-negative`, `inconclusive`, and `deferred`; it accepts actions `none`, `confirmed-retired`, `reapplied`, `reapplied-and-recorded`, `implemented`, `deferred`, `skipped`, and `cleanup-needed` (ADR-025 D7; PRD-reconcile-revision-pass-log §3, §6).

**Consumer note — fast-path JSON returns less than `status.json` (GH #5 follow-up):** when `confirm-upstreamed <slug>` takes the v0.11 "fast path" (feature already `upstreamed`/`confirmed-upstreamed` on entry), its `--json`/`--format json` payload emits `upstream_commit` and `upstream_ref` as **empty strings** — the populated values already recorded in `status.json` from a prior confirmation are NOT propagated through the fast-path JSON, to preserve byte-identical output across releases (PRD-confirm-upstreamed-human-review-path §AC-2). Only the human-review path's JSON payload carries the real `upstream_commit`/`upstream_ref` values (plus `source_revision_entry_id`/`transition_revision_entry_id`). Consumers that need the full record regardless of which path fired should read `tpatch status --json <slug>` instead of depending on `confirm-upstreamed`'s fast-path JSON shape.

## Dev-only study validator

`internal/tools/studyvalidator/` is a stdlib-only maintainer helper for validating reconcile case-study folders; it is not part of the public `tpatch` binary or `SPEC.md` CLI surface (PRD-reconcile-study-validation §3, §6). The validator checks JSON/JSONL parse errors with filename and line number, cross-file study/metric consistency, raw-vs-reviewed-vs-final-state counts, and per-corrected-verdict linkage to revision entries or `local-notes.md` references (PRD-reconcile-study-validation §4-§6).

## Operational reminders

- Run reconcile from a clean target upstream tree; dirty files, merge markers, and `.orig`/`.rej` leftovers can make patch application verdicts unreliable. Use `tpatch reconcile --preflight` for the read-only clean-tree check, and reserve `--allow-dirty` for deliberate overrides.
- `.tpatch/` should be tracked if feature state needs to travel with a branch; evidence and revision JSONL files live under each feature's `artifacts/` directory (ADR-025 D1, D6; PRD-reconcile-verdict-evidence §3; PRD-reconcile-revision-pass-log §3).

## Cross-references

- [ADR-025 — Reconcile evidence and revision schema](./adrs/ADR-025-reconcile-evidence-and-revision-schema.md)
- [PRD-reconcile-verdict-evidence](./prds/PRD-reconcile-verdict-evidence.md)
- [PRD-upstreamed-confirmation-gate](./prds/PRD-upstreamed-confirmation-gate.md)
- [PRD-reconcile-revision-pass-log](./prds/PRD-reconcile-revision-pass-log.md)
- [PRD-reconcile-retirement-state-audit](./prds/PRD-reconcile-retirement-state-audit.md)
- [PRD-reconcile-study-validation](./prds/PRD-reconcile-study-validation.md)
- [PRD-reconcile-file-novelty-classifier](./prds/PRD-reconcile-file-novelty-classifier.md)
- [PRD-reconcile-hunk-overlap-detector](./prds/PRD-reconcile-hunk-overlap-detector.md)
- [PRD-reconcile-blocked-verdict-taxonomy](./prds/PRD-reconcile-blocked-verdict-taxonomy.md)
- [PRD-reconcile-path-restructure-detector](./prds/PRD-reconcile-path-restructure-detector.md)
- [Feature Layout](./feature-layout.md)
- [SPEC](../SPEC.md)
