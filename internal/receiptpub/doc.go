// Package receiptpub publishes exactly one immutable identity-receipt
// final file per slot with bounded local pending recovery (ADR-024 A6,
// A7, A9 B rows; LOG OL-D107 decisions 4, 7 and 8). It is kind-generic:
// it checks only the A3 envelope shape and identity, never a payload.
//
// # Required holds
//
// The package acquires no lock. For the whole of every mutating call
// (Publish, Resume, Cleanup, DiscardPrepared) the caller must hold the
// intentlock workspace authority plus the feature and worktree locks for
// the slot's feature, and must run its Revalidate or Recheck callback
// under those holds. Same-lane concurrency is outside the contract:
// callers serialize a lane with those holds. Inspect is read-only and
// needs no hold; callers detect the identical no-op with Inspect from a
// stable read snapshot before any write-producing lock setup (A6).
//
// # Registry and layout
//
// A slot is a final file
// .tpatch/features/<slug>/artifacts/identity-receipts/<kind>/<leaf>.json
// and an owned lane .tpatch/local/identity-receipts/<slug>/<lane-name>
// (never the #19 "recipe-txn" lane). The lane holds at most journal.json,
// journal.tmp and stage-<64 hex of the receipt ID>. Final receipts are at
// most 1 MiB and journals at most 2 MiB; a request whose worst-case
// journal would exceed the cap refuses before any write.
//
// The journal is canonical JSON plus one LF (recipereceipt encoder and
// strict parser), version 1, phase "prepared" or "installed", and binds
// kind, feature, receipt ID, lane and final paths (validated), final
// SHA-256, length and mode, original final absence, the preview context
// digest, input digests, the stage name and inode, and the lane and
// final directory device/inode identities. It holds no other path or
// command field.
//
// # Protocol
//
// Publish: validate; Inspect; qualify the deepest existing ancestors;
// create missing directories (each fsynced with its parent); qualify the
// lane and final directories (same device, Linux ext4 or macOS APFS);
// create the stage O_EXCL, chmod, write, fsync; write the prepared
// journal (O_EXCL temp, fsync, rename in the lane, fsync lane); call
// Revalidate(CheckBeforeInstall); re-prove .tpatch, both directory chains
// and the stage; link the stage to the final with the destination-must-
// be-absent os.Root.Link; recheck the final's bytes, mode and inode;
// call Revalidate(CheckAfterInstall); fsync the final and its directory;
// advance the journal to installed the same atomic way; remove the stage,
// fsync the lane, remove the journal, fsync the lane; remove the empty
// lane directory and fsync its parent. On EEXIST the existing final is
// compared: identical bytes and mode finish as OutcomeIdenticalExisting;
// anything else is a conflict that leaves this publication's lane as
// evidence. Nothing ever overwrites, chmods or unlinks a final file.
//
// # Crash table (ADR-024 A6) mapping
//
//   - Before a durable journal: StateResidue (owned stage and/or temp,
//     proved by derived name, one link, bounds and prefix compatibility
//     with this slot's bytes). DiscardPrepared clears it.
//   - prepared journal, final absent: StatePending. Only Resume (an
//     explicit publication after reconfirmation, with the identical
//     request) or DiscardPrepared proceeds.
//   - installed journal, final absent: StateConflict
//     (installed-final-missing); never resurrected.
//   - Final installed but sync failed: CodeUncertainDurability with
//     FinalInstalled; never rolled back. Cleanup re-syncs.
//   - Final matching the journal (either phase, stage present or
//     already removed): StatePostFinal; Cleanup after the caller's
//     full recheck. A failure after the installed journal is
//     CodeCleanupIncomplete with FinalInstalled.
//   - Final present, no lane entries: StatePublished (identical request:
//     OutcomeNoOp with zero writes; different: conflict).
//   - Foreign or different final, malformed, partial or unowned journal,
//     foreign stage or temp, replaced or symlinked directories:
//     StateConflict with a Reason; nothing is touched.
//
// # Platform qualification
//
// Mutating calls require Linux ext4 (statfs magic 0xEF53 and every
// matching /proc/self/mountinfo entry naming ext4) or macOS APFS (statfs
// type "apfs" with MNT_LOCAL), with the lane and final directories on
// one device. Everything else refuses with CodeUnsupportedFilesystem or
// CodeCrossDevice and no fallback. Inspect runs everywhere; where the
// platform exposes no device/inode identity (Windows), any lane entry
// classifies as an identity-unavailable conflict and modes are not
// compared.
//
// # Implementation choices and limits
//
//   - os.Root.Link re-resolves both paths inside .tpatch; the residual
//     race is bounded by re-proving .tpatch, both chains and the stage
//     immediately before the link and requiring the final's inode to be
//     the stage's afterwards. Paths are always walked without following
//     symbolic links.
//   - A competing publisher that loses a link race on a different final
//     keeps its prepared journal and stage beside the winner's final;
//     Inspect reports final-differs and the residue needs manual
//     clearing (DiscardPrepared refuses while a final is present).
//   - Cleanup removes the empty lane directory, so no idle lane outlives
//     a publication; #19's lane scan otherwise flags any non-recipe-txn
//     entry under <slug>/. An empty lane left by an interrupted cleanup
//     is removed by Cleanup (final present) or DiscardPrepared (final
//     absent).
//   - Revalidate runs twice (before the link and after the installed
//     recheck); a failure after the link leaves the final and its
//     prepared journal as evidence (A6 conflict row).
//   - Failure-injection seams live in injection.go and are nil in
//     production; a source guard keeps production code from assigning
//     them or calling unrooted os path operations.
package receiptpub
