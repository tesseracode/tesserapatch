// Package receiptpub implements the candidate kind-generic identity-receipt
// publisher for ADR-024 A6/A7/A9. It checks A3 envelopes, not kind-specific
// payload semantics. The open A6 questions (R1, R2, R5) are decided in
// "Decisions (OL-D110)" below. Acceptance and C2b integration still require
// independent review and the platform qualification described there.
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
// The Recheck must bind State.Final (ReceiptID, SHA256, Mode) to the reviewed
// plan. Cleanup does not confer acceptance, restore eligibility or renew a
// receipt. Consumers call ValidateFinal before using a final.
//
// Inspect performs no application writes and provides no atomic snapshot
// guarantee. Before write-producing locks on an identical clean rerun, C2b
// must perform its full stable A5 recheck in private scratch outside protected
// workspace/Git storage, without lazy fetch. OutcomeNoOp is equality only,
// not proof or a durability acknowledgement. Inspect, Qualify, ValidateFinal and the
// no-op write nothing in the OL-D110 sense below.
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
// recovered; arbitrary suffixes and partial images cannot. An empty lane
// without a journal is neither evidence nor pending work: it is never removed
// by name (only a transaction that pinned that lane identity removes it) and
// is reported as DiagnosticEmptyLane so C2b and #19's lane scanner can treat
// it as non-blocking.
//
// # Protocol and retry barriers
//
// Qualify checks existing ancestors read-only before a caller creates lock
// files. Mutations independently qualify again under the caller's holds.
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
// siblings are checked by bounded enumeration (at most 65,536 entries per
// directory; a larger directory refuses).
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
// Outside the allowlist, Publish, Resume and both Cleanup paths refuse
// before writing or syncing. ValidateFinal also refuses where link counts
// are unavailable (non-Unix platforms).
//
// # Decisions (OL-D110)
//
// These decide R1, R2 and R5 within the accepted A6 contract; none adds a
// syscall, cgo, golang.org/x/sys, a durable record or a caller obligation.
//
//   - R2, install binding (accepted within A6 scope). Root.Link re-resolves
//     source and destination paths rather than the pinned leaf handles.
//     Cooperating holds exclude cooperating writers only; a noncooperating
//     write in the last check-to-link window is detected, not prevented. A
//     post-link mismatch never acknowledges, never advances the journal to
//     installed and never rolls back: it returns a conflict and preserves
//     the final, stage and prepared journal as evidence, and every later
//     operation refuses. Consumers (C2b rerun, C3 readers) must call
//     ValidateFinal under their holds before use and use only its returned
//     bytes. ValidateFinal checks a published or owned post-final slot:
//     one link, or only the proved journal-backed stage/final pair,
//     a valid mode equal to Expect.Mode, and a canonical A3 envelope for the
//     slot's kind and feature whose receipt_id equals its recomputed
//     identity over content, kind, subject and bindings, and equals
//     Expect.ReceiptID when set. A consumer holding an expected ID must pass
//     it; a self-consistent foreign receipt otherwise validates.
//   - R1, journal-free tail (closed by sync-only Cleanup). Publish reports a
//     sync failure after journal removal or lane removal as
//     CodeCleanupIncomplete, never success. Explicit Cleanup on a
//     journal-free published slot whose final passes ValidateFinal's checks
//     and the caller's recheck fsyncs the existing pinned directories (both
//     chains, including the lane's parent and the final's directory) and the
//     workspace root, and returns CleanupSyncOnly. It creates, removes,
//     renames and chmods nothing, acknowledges no other transaction, and may
//     be repeated. A missing final without a journal, or an invalid final,
//     refuses before the recheck. An empty lane is left in place and
//     reported as DiagnosticEmptyLane. The identical rerun (OutcomeNoOp)
//     stays read-only; it also reports, and does not refuse, an empty lane.
//   - R5, zero writes. Inspect, ValidateFinal and OutcomeNoOp perform no
//     write: no content, mode, owner, link-count, directory-entry, mtime,
//     ctime or birth-time change, and no create, remove, rename, chmod,
//     lock, stage or journal. Kernel access-time updates caused by reads on
//     mounts that record atime are not tpatch writes and are excluded.
//     Timestamps are never restored, no special open flags are used and no
//     host setting is changed.
//
// The same cooperative-hold limitation applies to journal compare/rename
// and compare/unlink: these are not universal filesystem CAS operations.
// No final is rolled back, unlinked, chmodded, truncated or overwrite-renamed.
// Failure seams are unexported, nil in production and guarded against
// production assignments, address-taking and unrooted path mutations.
package receiptpub
