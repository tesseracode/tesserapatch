// Package receiptpub implements the candidate kind-generic identity-receipt
// publisher for ADR-024 A6/A7/A9. It checks A3 envelopes, not kind-specific
// payload semantics. This candidate is NOT qualified for acceptance or C2b
// integration: the unresolved contracts below require explicit review.
//
// # Required holds and caller authority
//
// Callers derive Slug, Kind, ReceiptID, LaneRel, FinalRel, context and input
// digests from the reviewed plan. Paths are structurally validated, not
// authorized by this package. Every mutating call continuously requires the
// compatible intentlock workspace authority and feature/worktree locks,
// including callbacks. These holds must serialize cooperating changes to
// the slot, its lane, and both directory chains. This package takes no locks.
// Same-lane concurrency is not supported.
//
// Publish and absent-final Resume require fresh approval, identical reviewed
// inputs/inventory, and the caller's fresh P-owned proofs. Resume is explicit
// publication after reconfirmation, never an Inspect side effect.
// DiscardPrepared takes a full Request, NOT a Slot: every request-derived
// journal field must match the explicitly reviewed discard plan. Cleanup
// takes a Slot and a fresh full A5 Recheck of P-owned bindings/proof; unrelated
// dependents/HEAD/status/admission diagnostics are not cleanup vetoes.
// Cleanup does not confer acceptance, restore eligibility or renew a receipt.
//
// Inspect performs no application writes and provides no atomic snapshot
// guarantee. Before write-producing locks on an identical clean rerun, C2b
// must perform its full stable A5 recheck in private scratch outside protected
// workspace/Git storage, without lazy fetch. OutcomeNoOp is equality only,
// not proof or a durability acknowledgement. The timestamp blocker below
// applies to Inspect and equality reads as well.
//
// # Layout and evidence
//
// Finals are .tpatch/features/<slug>/artifacts/identity-receipts/<kind>/<leaf>.json.
// Lanes are .tpatch/local/identity-receipts/<slug>/<lane> (not recipe-txn).
// A lane holds journal.json, journal.tmp and stage-<receipt-ID hex>.
// Finals are bounded at 1 MiB; journals at 2 MiB. Every encoded journal write
// is bounded, including prepared-to-installed growth during recovery, before
// mutation. The strict canonical version-1 journal binds the slot, receipt
// identity, exact final bytes/mode, context/inputs, original final absence,
// stage inode, and lane/final-directory device/inode identities. Available
// stage and final envelopes must agree with the journal's receipt ID.
//
// A complete matching journal is necessary for recovery ownership.
// Names, prefixes, exact receipt bytes alone, partial journal images and
// empty directories do not establish provenance. Prejournal residue and
// partial temps refuse unchanged, even if produced by an interrupted call.
// An exact complete phase-update temp beside its matching journal can be
// recovered; arbitrary suffixes and partial images cannot. Empty lanes on
// recovery entry are preserved, not removed to satisfy #19's lane scanner.
// C2b must coordinate both lane barriers and report this unresolved state.
//
// # Protocol and retry barriers
//
// Publish qualifies existing ancestors, creates missing directories, then
// syncs both complete chains and their parents, including the workspace
// parent of .tpatch. Existing entries are not evidence of a durable mkdir.
// It creates the stage exclusively, sets its mode, writes and syncs it.
// Initial journal installation exclusively creates/writes/syncs a temp,
// uses a no-replace hard link to journal.json, removes the proved temp link,
// and syncs the lane. A crash between link and temp removal is recognized
// only as the exact same-inode two-link prepared journal/temp pair.
// Phase advancement verifies the retained old image and temp before an
// in-lane rename; it never renames onto a final.
//
// Revalidate runs before install and after the first installed-file check.
// Files remain pinned across callbacks; fresh bytes, mode, link accounting,
// live names and directory identities are checked again before/after sync,
// phase advancement, evidence removal and acknowledgement. Sync uses the
// checked file handle, not a freshly reopened substitute. Ownership checks
// before removal include contents and mode, not just a reusable inode.
//
// Resume re-syncs its stage, prepared journal and lane before linking.
// Cleanup re-syncs a visible installed journal and lane before stage removal.
// Both Cleanup and DiscardPrepared sync stage absence before journal removal,
// even if the stage was already absent on entry. A visible phase/absence
// never proves that the preceding operation was synced.
//
// The final install is destination-must-be-absent os.Root.Link. EEXIST is
// accepted only for exact bytes/mode and an unaliased final. Only this
// transaction's proved stage/final pair accounts for two links. An identical
// competitor's unknown temporary pair conservatively refuses; after it
// finishes, journal-backed Cleanup can re-evaluate the losing lane. Every
// unrelated link refuses. Actual directory/file spellings and case-folded
// siblings are checked by bounded enumeration (65,536 entries per directory).
// C2b must also enforce its generation-slot/alias policy across the registry.
//
// # Platform candidates and unresolved qualification
//
// The filesystem allowlist is Linux ext4 and local macOS APFS on the same
// device. Android and iOS explicitly use the rejecting implementation.
// Linux mountinfo is read cap+1 (8 MiB), must be complete and well formed,
// and uses kernel ASCII separators; all matching device records must be
// ext4. This allowlist is a necessary condition, NOT completed qualification.
// Cross-vet and Go's race detector are not native Linux or power-loss tests.
//
// Remaining blockers, not changes to the accepted A6 contract:
//
//   - Timestamp stability (R5): actual reads on the tested APFS mount change
//     atime. Darwin exposes MNT_NOATIME but no per-open O_NOATIME; F_NOCACHE
//     concerns caching, not timestamps. A separately reviewed no-atime mount
//     capability across every protected directory/file could be evaluated.
//     Linux O_NOATIME alone would not cover directory enumeration and other
//     protected reads. No mount settings or timestamps are changed/restored,
//     and the literal timestamp probe remains failing. There is no qualified
//     zero-write/timestamp guarantee on the current host.
//   - Journal-free tail (R1): after journal removal, an empty lane cannot
//     prove ownership; after lane removal but before parent sync, no entry
//     records the remaining barrier. Cleanup refuses those states instead of
//     deleting unproved evidence. A fresh equality read cannot distinguish
//     this interrupted tail from a completed transaction. C2b must not turn
//     such equality into acknowledged recovery. A reviewed durable completion
//     record outside the removable lane, or an explicit caller-persisted
//     recovery obligation with a sync-only recovery API, is needed. Neither
//     protocol extension is silently introduced here.
//   - Proven install binding (R2): Root.Link re-resolves source/destination
//     paths, not the two pinned leaf handles. Compatible holds exclude
//     cooperating changes; noncooperating edits may become visible in the
//     last check-to-link window. Postchecks detect observed drift and refuse
//     acknowledgement but do NOT prevent exposure or roll back the final.
//     A stronger primitive would need explicit review (for example a native
//     descriptor-relative link, with platform-specific source binding and
//     qualification), or an explicit approval of the cooperative-hold scope.
//     No syscall/CGO fallback or dependency is introduced.
//
// The same cooperative-hold limitation applies to journal compare/rename
// and compare/unlink: these are not universal filesystem CAS operations.
// No final is rolled back, unlinked, chmodded, truncated or overwrite-renamed.
// Failure seams are unexported, nil in production and guarded against
// production assignments, address-taking and unrooted path mutations.
package receiptpub
