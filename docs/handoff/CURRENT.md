# Current Handoff

## Status

**Cluster state**: IN PROGRESS

Both 89d9141e reviews required revision. CompactTextRecord now checks
the normalized path against the Git and file headers and consumes
the entire supported text body. Unknown lines, conflicting operands
and separated payload refuse without changing shared v1 behavior.
Repinned supplied/committed proofs, recheck, target comparison and
multi-hunk controls passed, along with parser and reader guards and
CLI build. After both 0d33cd4d reviews, compact records now enforce EOF
per side, reject empty marked lines and require a change in each hunk.
Header-only empty additions with matching operands and empty blob IDs
reconstruct successfully. The mixed empty-addition fixture still gets
v1 simulation-mismatch: supplied and committed proofs must return zero,
not promote that reconstruction. Focused controls and CLI build passed.
Compact replay now revalidates each record separately after whole-patch
normalization. Only a temporary copy gets fragment-relative coordinates.
Original spans, ordinals and hashes, duplicate destination refusal and
context mismatch controls passed alongside focused compact, parser and
reader checks and CLI build. Next: check new exact-head CI and underlying
advisory Windows failures. No transfer of earlier CI results.

Compact reconstruction must not discard a preamble. A synthetic
traditional addition before a Git modification previously yielded
one row without error. Require a nonempty normalized inventory
starting at byte zero. This does not change the shared grammar or v1.
The regression failed before the guard and passed afterward alongside
compact, parser and reader controls and CLI build. Repinning the
observation, manifest and evidence for the mixed patch also returned
zero proof with the prefix refusal through ProveCompactNoWrite.
The focused public API control and CLI build passed. Next: independent
review of fragment coverage across evidence acquisition and replay.

CompareCompactTarget in compact_target.go compares each reconstructed
regular postimage against one independent full target commit under the
same source, base and target budget. compact_budget.go now reads the
base through the strict committed reader and charges commit, trees,
and preimages there, then charges reconstructed postimages once.
The separate image retention cap still applies. Only regular additions
and modifications with regular postimages are supported.
Rebuild on selection changes. This does not establish
target metadata freshness, ancestry, a v1 receipt or permission to write.
Focused compact, reader and coverage guards and CLI build passed.
First review: mixed target controls passed for isolated drift, missing
paths, directory, symlink, gitlink and unrelated changes. Second review:
reject status aliases before native decoding. Repinned status, exact
and exhausted shared budgets, wrong-type full OIDs, compact controls,
reader guards and CLI build passed. Exact base byte accounting and
retention controls passed. First strict base review: shared postimage
exhaustion now preserves CodeLimitExceeded and the image error cause.
Exact, one-byte-short and retention-only controls and CLI build passed.
Second strict base review: retain one verified preimage per object ID,
but validate mode and charge logical proof bytes for every path.
Repeated-blob, executable substitution, nested addition, obstruction,
missing modification and distinct-object retention controls passed,
alongside compact and reader guards and CLI build. The independent
full-proof byte ledger matched Git object sizes and fixture bytes at
the exact limit and refused one byte short. It accounts for both source
commit reads; keep parent validation if consolidating those reads.
Historical base controls now reject wrong-type and missing commits,
symlinks, gitlinks and directories. After successful proof, removing
the synthetic base commit returned history-unavailable with zero proof
through both supplied and committed APIs. Compact tests and CLI build
passed. A duplicate base name now has a regression control requiring
the typed tree refusal even for identical blobs. A coalesced regular
file to symlink change must refuse the postimage mode. Compact controls
and CLI build passed. Same-tree source reselection refuses crossed
proofs and stale image coverage; rebuilding both allows comparison.
An oversized target blob refuses with CodeLimitExceeded and no match.
Focused mixed controls and CLI build passed. Hold test-only updates
until active CI completes.

First image review: strict subject and native generation selection
must agree. Repinned mixed-case aliases refuse. Committed mixed rows
verify assignments, classification, modes and image hashes. Focused
compact and guard tests and CLI build passed. Second review: validate
candidate operations before reconstruction without assuming prerequisites.
Repinned malformed forms refuse, and independent image digest computation
matches. Focused compact, guard and CLI checks passed after both fixes.
Next: keep target evidence separate from historical image coverage.

BuildCommittedCompactImages: fresh in-memory candidate operation rows
under the original generation, bound to an independently pinned proof.
Historical reconstructed images only. No v1 change, receipt, writer or
target eligibility. Discard on any selection change and rebuild.
Initial coverage guard identified the moved coverage read; transfer
its registration to committedCompactImages rather than exempting the
file. Focused compact, coverage and reader guards and CLI build passed
after registration. Next: independent review of the row projection.

Both historical recheck reviews returned. Controls cover changed base
and pins, repinned surplus operations and a substituted proof digest
that matches the supplied selection but not the reconstruction.

M1 historical proof reuse: require independently selected source, pins
and proof digest. Reopen history and rebuild the entire result; never
promote the v1 verdict or infer eligibility for a current target.
Focused compact and reader guards and CLI build passed. Next define
fresh revision coverage separately from the historical proof.

Ubuntu at 13f40be4 exposed missing parser inventory, coverage reader
and library boundary registrations. Register the exact parser caller
and read functions under existing guards. No production changes.
The three guards, sensitivity controls and compact tests passed locally.

Neon acquisition follow-up: distinguish failed body admission from a
missing reconstructed image. Pin history and artifact refusal paths.
Seven compact tests and CLI build passed. Committed proof explicitly
rejects mismatched bases, altered status and patch, nonregular evidence,
oversized coverage, shallow and replaced history. Opus follow-up:
carry committed read charges into assessment and cap both image sides.
Focused compact and retention tests and the CLI build passed. The
preflight uses the smaller of the retention ceiling and remaining proof
bytes. Next: recheck the committed-source fixture under shared accounting.

M1 committed-source diagnostic: acquire all six artifacts and marker
state from one full commit ID. Bind that ID into the proof. This is
historical evidence only, not a current workspace or landing check.
Seven focused compact tests and CLI build passed. TestCompactCommitted
checks missing evidence, stale markers, mutable refs and equal-tree
commits. Next: independent review of acquisition and pre-read bounds.

Pre-read control: inspect actual patch paths and base object sizes
before body streaming. Limit reconstruction to the remaining proof
budget without increasing the existing observation retention cap.
Six focused compact tests, three existing image controls and CLI build
passed. Next: immutable snapshot acquisition; no live caller enabled.

Dec 25: charge replay work for assigned groups and preserve the typed
fresh coverage refusal for surplus operations. Exercise malformed indexes
against a positive assignment control. Hosted macOS observer 159839717088
was not acquired due to runner capacity; no CI pass inferred.
Five focused compact tests and CLI build passed. Next: pre-read image
budget before any live consumer. No live or cross-base authority.

Neon and Opus found no diagnostic blocker at c39f8f2d. Live acquisition
still needs pre-read bounds. Exercise limits through the public API.
Public source and replay budget controls passed with the compact suite
and CLI build. Next: malformed assignments and typed surplus diagnostics.

Ubuntu job 159831702606 failed inside TestS6RowPIB155GuardAndSensitivity
with recursive selector resolution, not a provisioning failure. Use a
distinct inverse operation instead of swapping fields on a local copy.
Keep the S6 analyzer and all guard assertions intact.
First local S6 run exceeded its 85-second process budget. Independent
M1 controls cover interleaved paths and repinned generation drift.
All four focused compact tests and CLI build passed. Isolated S6 guard
also timed out at 75s locally; no pass claimed. Check the new Ubuntu
head for recurrence of the stack overflow, not just job status.

Opus follow-up: exercise real content exceeding the v1 recipe limit
without padding or splitting a generation. Preserve the v1 refusal.
TestCompactOversizedContent passed with deterministic proof and unchanged
source. Focused compact tests and CLI build passed. Next: mixed effects,
repinned drift and a separate decision before any live caller.

M1 draft from b2e52b647838a91c80a3a8c1aa254884d7ef593c: review
internal/workflow/compact_revision.go and compact_no_write.go. The
ordered proof checks reconstructed images only. No v1 change, execution,
authority transfer, CLI or writer. Check drift, budget and ordered
replacement controls in compact_revision_test.go before integration.
TestCompactRevision, TestCompactOrderedGroup and CLI build passed
locally. Neon requested revision: guard assignment bounds, distinguish
incomplete v1 coverage and add end-to-end proof and budget controls.
Revision: added assignment guards, explicit V1CoverageStatus, fixed-only
proof refusal and deterministic ordered proof through the public API.
Focused tests and CLI build passed. Next revision bounds historical
inputs, total evidence and ordered replay work before simulation;
candidate and v1 policy remain unchanged.
Source and replay threshold controls in compact_revision_test.go passed
with compact_budget.go and the CLI build. Next: review caller snapshot
acquisition before exposing any live proof consumer.

OL-D305: #59 accepted at 26ad0e42 for landing durability only.
Next: inspect the main Windows advisory log under #17 even if green.
No release clearance.

Attended local Darwin ARM64 validation on clean detached 26ad0e42:
the first harness passed umask 077 to tests, changing fixture modes.
All seven failures passed in isolation with the normal umask 022.
Restarted all commands with private logs and umask 022. Formatting,
vet, build, all 28 shards, four BSD cross-builds and install/version
smoke passed. Serial test time was 5,630.9s excluding pauses. The
S7AR abandon guard peaked at 11,101,061,120 bytes RSS. The separate
hosted macOS observer job already passed. Local results do not
change GitHub check status or replace native Windows evidence.

OL-D304: #59 incorporates #58 at 986c0fd6. Run 51010201991 on
26ad0e42 passed all five validation jobs on attempt 9 (release skipped).
Hosted macOS job 158097123887 passed. Windows advisory timed
out. Native Windows amd64 on 26ad0e42 passed all six focused
durability tests and 11 subcases. Full advisory comparison remains open.

WD-3 6a009e43: all three independent static reviews approved with
notes. Passed 87 focused top-level tests, the full gitutil package,
CLI build, cli/gitutil vet, formatting and Windows amd64 test cross-builds.
Hosted and named native qualification completed separately. The default
advisory step is not verbose and cannot alone prove named passes.

WD-3 (#17), base 1546d8b4: internal/gitutil/index_snapshot.go and
index_sync.go bind scratch cleanup to the original directory and
successful Git writes. internal/cli/land.go and land_journal.go
guard first installation and abort; retry advice is inspection-first.
Added parent swap, same-byte replacement, ordinary abort and legacy
mode controls in land_durability_test.go. docs/land.md explains why
ambiguous legacy modes refuse. Path checks and unlink are not atomic;
uncertain scratch is reported and left for inspection before retry.

WD-2 3e52e641: independent review found an unchecked scratch unlink
on abort before journal installation. Preserve any replacement file,
report uncertain ownership and prove HEAD unchanged during parent
replacement. Gemini approved with notes; check legacy absent-preimage
mode handling without relaxing divergence refusal. Opus approved with
notes. WD-3 assigned: protect scratch ownership across abort, add
integrated controls and align inspection-first retry guidance.

WD-2 (#17), base e72d35b9: ready for three fresh static reviews.
gitutil index_snapshot/index_sync and CLI land/land_journal now check
lock, retained evidence and live preimage after the final hook, share
installed mode selection, and retry failed owned unlink on Close.
Added controls in index_publish, index_sync_windows, land_journal
and land_durability tests. Updated SPEC, CHANGELOG and docs/land.md.
Only gofmt and diff checks; no tests or builds. Native named passes
remain outstanding. Path checks are not atomic; parent replacement
may leave a reported original temp. A second interruption can require
manual lock resolution. No journal schema or CI policy change.

WD-1 d11242e5: independent review requires revision. Guard both live
renames after the last hook, reject missing staged evidence, derive
published permissions consistently and give inspection-first advice.
Add controls for parent replacement, a second recovery interruption
and a real post-rename failure/retry. Preserve foreign state; document
the non-atomic pathname checks. Gemini requires identity-safe temp
cleanup on parent replacement and retry of failed owned-lock removal.
Cover absent journal directory and installed-write error typing; check
alias documentation and AdoptLock compatibility. WD-2 assigned: include
Opus's normal retained-sync failure and specific junction rejection
controls, first-journal recovery advice and docs/land.md. Acceptance
requires native named PASS evidence for TestIndexWindowsNativeBarriers
and TestLandWindowsNativeRecovery, not an advisory job conclusion.

WD-1 (#17, assigned 2026-12-21): Windows landing durability and
recovery, WAVE_BASE=6322ac1547fa20de30b726af6b61028d29ca6173.

Implementation: internal/gitutil/index_snapshot.go and index_sync*.go
bind flush identities using ADR-051. internal/cli/land.go and
land_journal.go distinguish installed journals, order cleanup, sync
retained refreshes and report lock errors. Journal version unchanged.
Added index_sync and land_durability regressions including native
Windows cases; land_journal_test.go records actual fixture permissions.
SPEC.md and CHANGELOG.md document guarantees and limits.

Validation limited to gofmt and diff checks. No tests or builds run.
Next: revise and repeat all three static reviews before execution.
Review lock replacement, uncertain rename and cleanup paths. Windows
handle access, filesystem support and cross-platform behavior remain
unverified; no release qualification or universal power-loss guarantee.

OL-D303: #58 accepted at b60037a4 against 6322ac15. Next: reconcile
landing durability separately; #17 remains open.

WP-1 (2026-12-21, branch only): #17 Windows verification and Git
attribute fixtures. WAVE_BASE c35a87d824f39f1e3486055169d12401ddd43ea8.
Replaced shell wrappers in verify_landed_fixture, grouph, overlap and
rev1–3 fold tests with windows_git_fixture_test.go (native test binary
on every OS). capture_attributes_test.go now queries current metadata
directly. Three static reviews approved 72590355 with notes. Offline
gitutil passed; workflow compile blocked by recipe_authority_s5_doctor_test.go
rewriting the old shell script. WP-2: approved expansion replaces that
instrumentation with direct GIT_OPTIONAL_LOCKS recording and checks
ACL13 containment by component in verify_landed_groupabc_test.go.
All three static rechecks approved d5395abd with notes. Offline serial
macOS qualification passed 82 top-level tests (42 names from the Windows
failure inventory), including all three bad-environment controls. Windows
amd64 test binaries cross-compiled; CLI build and formatting passed.
OL-D302: reconciled tracking with #57 at 6322ac15. The earlier Windows
advisory suite timed out in workflow after 40 minutes. The replacement
run 50861648851 passed five validation jobs, release skipped. Windows
finished without a timeout or new failure names; 270 top-level failures
remain under #17. Main run 50861288754 passed before integration.

OL-D301: #57 accepted c35a87d8..0db188d5. Earlier pending notes below
are superseded. Windows landing and recovery still fail at directory
sync while seeding the alternate index, as on the base. Address this
separately without suppressing errors. No full release qualification.

OL-D300: Ubuntu job 156882429096 failed PIB-214. Register only the
new no-record status writer and pin its exact callees. Local S5,
P11, barrier and A6 controls and CLI build passed. Hosted qualification
on the corrected head supersedes retrying the old macOS jobs.

OL-D298: #57 Ubuntu rejected the P11 guide insertion at 2c2e919b.
Add an exact guide projection and missing, duplicate, moved and
changed paragraph controls. No production changes. Offline guide
projections, sensitivity, P11 and asset tests and CLI build passed.
Hosted requalification pending.

OL-D296: isolated no-record note writes from FEATURES.md refresh,
registered the store barrier and extended conversion refusal controls.
Preserve compound post-commit diagnostics; document tree-only audit.
Opus flagged outdated retry instructions. Updated docs/land.md and
annotated the original PRD. Neon approved with notes. All three static
rechecks returned. The first focused run exposed an empty default
capture after hook rejection left all source edits staged. Explain
reviewed, path-specific unstaging before recapture. OL-D297: the retry
reproduced the original patch after unstaging only the intended source
paths. Offline serial landing, recovery, generation, barrier, store and
asset controls passed, as did formatting and CLI build. Hosted checks
pending. No full release gate.

OL-D295 implementation from 332c90af: carry bounded input bytes through
the final index audit, independently check the committed tree, and keep
publication/recovery separate from reporting an evidence mismatch.
The reader now retains raw child history and validates selected rows;
the CLI checks unfiltered blob IDs and defers post-commit audit errors
through index publication. No journal change, history repair, source
replay or evidence-triggered HEAD rewrite. The audit covers the checked
child files, not an atomic parent graph. A crash before reporting a hook
mismatch does not add evidence authority to journal recovery.

Changed internal/cli/{land,land_evidence,land_evidence_test}.go,
internal/workflow/{patch_generations,land_evidence,recipe_barrier_test}.go,
SPEC, CHANGELOG, ADR-024 D5 and six asset surfaces plus assets_test.go.
Controls cover filters, exact committed blobs, absent recipe with native
history, hook alteration, failed ordinary land after same-patch recipe
creation, disabled-DAG edge edits/parent advancement, malformed tuples
and prior journal recovery followed by stale refusal.

Static only: gofmt and diff checks; no tests/build/vet/CI or push.
Three rechecks required. After review: CLI
`^Test(P11Land|Land|ACLD|ACL3_|Rev1Land|P03GenerationSnapshot)`,
workflow `^Test(RecipeBarrierLibrary|P0[348]GenerationSnapshot)` and
assets `^TestSkill`. Review status serialization parity, Git entry
handling, post-commit diagnostics and conditional retry guidance.

OL-D294 independent review: staged artifact conversion and malformed
raw parent tuples block qualification at 05dc3764. Opus also found
same-patch producer changes can invalidate the recommended retry.
Document conditional retry and distinguish recapture from historical
repair. Neon approved with notes on raw nulls and fixture coverage.

OL-D295: bind checked evidence to the final alternate index, audit
successful commits for hook changes and preserve recovery. Reject
malformed selected dependency tuples. Explain conditional retries
after same-patch producer changes and test actual producer sequences.
No journal schema change. Three static rechecks before qualification.

OL-D294: WAVE_BASE c35a87d824f39f1e3486055169d12401ddd43ea8.
P11: check recorded evidence before `land --no-record` publishes.
Preserve valid staged retries, journal recovery and base diagnostics.
Distinguish legacy absence from malformed or contradictory evidence;
never infer a dependency or rewrite history. Add synthetic positive
and negative CLI controls. Three static reviews before runtime tests.

Implemented in internal/cli/land.go and internal/workflow/land_evidence.go
with recipe_barrier{,_guard}_test.go registrations. Reuse #56 bounded
reads and strict selection; preserve D19 as sole base authority and
reload status after pending recovery. Check raw canonical bytes, direct
hard/supersedes declarations and their recorded parent tuples before
new staging. No worktree replay, graph transaction, receipt authority,
soft freshness gate or history repair. The per-file 8 MiB limit now
includes the no-record patch and recipe. Separate reads are not atomic.

CLI land_no_record_test.go covers hook failure and retry, raw index,
HEAD and feature bytes, malformed and absent history, drift, provenance,
legacy IDs and soft ordering. land_landing_evidence_test.go retains
AC-LD4's none trailer on legacy inputs. verify_landed_cli_test.go now
expects AC-L3 to refuse edited patch bytes without republishing coverage,
then succeed after real capture. Updated SPEC, CHANGELOG, ADR-024 D5
and six shipped guidance formats.

Static only: gofmt and git diff --check. No runtime, build, vet, CI or
push. Next: three independent static reviews, then supervisor qualification.
Selectors: CLI `^Test(P11Land|Land|ACLD|ACL3_|Rev1Land|P03GenerationSnapshot)`,
workflow `^TestRecipeBarrierLibrary`, assets `^TestSkill`.

OL-D293: #56 accepted 8cd35652..e9386d51. Five validation jobs passed
in 50800946846. Earlier pending notes below are superseded. Next: check
recorded evidence before no-record landing while preserving valid retries.
No guarded release run or change in historical authority.

OL-D292: confirmed the three OpenFile findings. Added recipe barrier
checks and runtime consumer coverage for the generation loaders and
preflight. No change to the guard algorithm or file flags. D291 land
declaration controls passed. Offline serial recipe barrier inventory,
sensitivity and runtime cases, P03/P04/P08, S8, land, amendment,
dependency and reconcile controls passed. CLI build and formatting
passed. Awaiting hosted qualification on #56.

OL-D291: share declaration checks before any embedded land parent
lookup. Added controls for conflicting parent kinds, invalid slugs,
self-edges and an unknown kind after a missing hard parent. Opus approved
9a89c7e3 with notes. Neon predicts a conservative OpenFile write finding
in the barrier guard. All three D290 reviews returned; verify locally.

OL-D290: Ubuntu job 156757168634 rejected four unclassified workflow
boundaries at b6168cbb. Register the two generation loaders, dependency
preflight and embedded gate as non-Git readers. Consolidated review
pending before retesting; no change to production or barrier rules.

OL-D287: bound embedded land's initial status read and reuse it at the
dependency gate. Preserve dry-run and no-record behavior. Add oversized
child controls for typed refusal and unchanged HEAD and feature bytes.
OL-D288: resolve repository-root aliases only, preserve strict descendant
reads and cap encoded manifests before ordinary or staged publication.
Added root-alias and over-limit publication controls.
OL-D289: keep directory creation confined to the registered S8 method.
Validate original edge declarations before embedded land checks parent
state. Add reversed duplicate-key coverage. Three rechecks complete on
3e2f058a. First focused run passed S8 and workflow controls. CLI alias
fixture incorrectly assumed record publication accepted symlink roots.
Retain the existing record refusal and test generation reads separately.
Offline serial rerun passed P03/P04/P08, S8 source guards and acceptance,
dependency gates, land dry-run/no-record, amendment and reconcile controls
across CLI, store and workflow. CLI build passed. Hosted checks pending.

OL-D286: all three static reviews requested revision at 965e47d4.
Validate recorded tuples before producer writes; preserve legacy IDs
and allow later live drift. Bound exact-name, no-follow reads before
decode. Add CLI, typed refusal, path and edge controls. Recheck with
all three reviewers before tests or CI.

Trace: land invokes recordCmd; record and feature patch both overwrite
canonical bytes before the shared publication appender. Check raw edges
after append classification but before that first write, then re-read at
append. Share the held-root traversal without changing candidate writes.
Implemented the bounded generation readers, classification-aware command
preflight and append-time recheck. Removed live artifact comparisons and
ID recomputation. Commands supply their own warning stream.

OL-D286 revision from 0f655f62: internal/cli/{cobra,feature_patch}.go,
internal/workflow/{patch_generations,operation_candidate_transaction,refresh}.go,
generation_snapshot_test.go in both packages, SPEC, ADR-024 D5 and
CHANGELOG. P03/P04/P08 cover original edges, CLI refusal before feature
writes, typed limits, exact spelling, valid-target links, null digests,
legacy identity, drift, soft provenance and staged refusal. Static only:
gofmt and diff checks; no tests, build, CI or push. Three independent
rechecks required before qualification. Focused selector for both packages:
`^TestP(03|04|08)GenerationSnapshot`. Review held-directory traversal,
8 MiB per-file bounds and command reporting. Reads are not an atomic
graph snapshot. No rollback of intervening writes, no new resource,
landing, correction, approval or downstream policy. Earlier OL-D285
notes below are historical.

OL-D285 first review: require original child edge validation before
record or amendment rewrites status. Add CLI duplicate-key fixtures
and typed error controls distinguishing limits from malformed evidence.
Keep same-byte behavior. Opus also flagged legacy ID compatibility,
ordinary parent drift and late refusals. Separate historical snapshot
integrity from live freshness; check original inputs before writes.
Neon also requires exact-path and bounded read controls.

OL-D285: WAVE_BASE 8cd3565294bc9ba501332c346c381d303634acd7.
Prevent malformed or unreadable parent evidence from silently becoming
a generation-zero snapshot. Distinguish genuine legacy absence from
contradiction and preserve ordering-only semantics. P03/P04/P08
regressions. Three independent static reviews before testing or CI.

Trace: ADR-024 D5/D7, ADR-026 D5 and ADR-028 distinguish historical
identity, stale-parent policy and replacement. Guard the shared appender
after no-op classification, before normal save or candidate staging.
Implemented in internal/workflow/patch_generations.go. Existing callers
already propagate refusal or warn (refresh); no writer changes.
Added internal/workflow/generation_snapshot_test.go and updated SPEC,
CHANGELOG and ADR-024 D5. Review the absent-manifest and optional recipe
boundaries, strict subject reader limits, soft warning and unchanged
ordinary/staged history on refusal. Direct live reads are not atomic;
earlier writer side effects are not rolled back. No transitive validation,
receipt authority or downstream policy changes. Static inspection, gofmt
and diff checks only. After three independent reviews, focused selector:
`./internal/workflow -run '^TestP(03|04|08)GenerationSnapshot$'`.

OL-D284: #55 accepted bf982739..87963fc0. Five validation jobs passed
in 50772112588. Earlier pending notes below are superseded. Next:
prevent silent loss of parent evidence during generation capture.
No full guarded run; a fresh reviewed runner is still required.

OL-D283: Ubuntu job 156658520817 failed PIB-391 because the new
TestP12VerifyEvidenceTypes was in a frozen test source. Relocate it
unchanged to internal/intent/verify_evidence_test.go; keep the pin.
Verified frozen bytes against main and test body against a0190a95.
Offline serial P12, schema parity, routing goldens and provenance passed.
Hosted requalification pending.

OL-D282: Ubuntu job 156652546537 failed PIB-477. Validate the four
optional VerifyRecord additions before both historical projections
in prepare_s7_ap_guards_test.go. Preserve both digest pins and add
negative controls for current and prior fields. No runtime changes.
Offline serial PIB-477, S2, S5 and verification schema controls passed.
Hosted requalification pending.

OL-D281: focused CLI, intent and store passed. AC-L119 compared a landed
pass to a forward failure. Replay forward from the preimage and require
both bound passes before comparing keys. CLI build passed. Single local
chain sweep (8/32/128): 5.9/65/934 ms, 219 MB allocated at 128.
Focused serial rerun passed across assets, CLI, intent, store and
workflow, including AC-L118 through AC-L120 and P12/P16. Hosted checks
pending. Follow up with per-invocation reuse for large status listings.

OL-D280: moved D5 comparison to live label reads. Added four pre-apply
snapshot transitions and clarified SPEC and ADR-013. Three reviews
complete on eb6a7d2a; focused qualification of 0ab82bcb underway.

OL-D279 revision on 4b20cf31: workflow/labels_freshness.go now admits
exact native entries and reads only closure artifacts. verify_evidence.go
and verify.go bind captured state, base, edge triples and effective
supersession. labels.go treats binding_unavailable as stale; store and
intent mirror the marker. SPEC and ADR-013 describe the distinction.
P12/P16 fixtures cover owner conflicts, symlink entries, missing members,
base, state, satisfied_by, supersession, reverify, no-write, replacement,
check IDs and unavailable-pass projection. Updated freshness truth table,
gate, CLI patch, intent and store controls. Review the CLI preimage switch
and D5 behavior. BenchmarkP16FreshnessChain measures all-label walks at
8/32/128 nodes; no timings yet. Status scans can still be quadratic.
HEAD, sidecars and atomic live reads deferred. Static inspection, gofmt
and diff checks only. Three independent rechecks required before any
tests, benchmark, build or CI. No push or adoption.

OL-D279: revise 5b4ece32 per all three reviews. Separate live reads,
align membership and owner checks, bind verdict-relevant state and base,
cover incoming supersession and explicitly expose unavailable binding.
Keep native verdicts unchanged. Three static rechecks before tests.

OL-D278 first review: fix owner and directory admission on live reads,
including duplicate or case-folded slug keys and symlink directories.
Require genuine bound missing-parent controls, strict status decoding
and persistence regressions. Opus recommends binding the CLI refresh
and gate fixtures, freezing the v1 edge tuple, covering check IDs and
benchmarking closure cost. Neon requested revision at 5b4ece32.

OL-D278: verification prevention, WAVE_BASE bf9827397dce0617435503a52e2ad82922dc6ef8.
Retain bounded failure categories and prevent stale evidence from
appearing fresh. Include regression fixtures. Independent review plus
Opus 5.5 and Gemini Neon before tests or CI. No release or adoption.

First P0 implementation: store/types.go and intent/status_schema.go mirror
optional codes and digest. workflow/verify.go, verify_evidence.go and
labels.go project final failures or bind passes to captured hard-closure
evidence. verify_evidence_test.go adds TestP12 and TestP16; bound fixtures
in labels_freshness_truthtable_test.go retain D5 controls. SPEC, ADR-013
and CHANGELOG updated. Static inspection and gofmt only; tests, builds,
CI and push held. Review old passes becoming stale, manifest byte
sensitivity and repeated closure reads. Not a HEAD or sidecar attestation.

OL-D277: #53 accepted cfcbdf0e..2ae18048. Run 50725767123 passed five
jobs. D274 rejects empty selectors. The probe
always refuses and grants no authority. #39's current preview is internal;
its legacy CLI does not invoke the reviewed preview. Keep #39 in draft.

OL-D275: #52 accepted, 579bcb2f..429f1051. D267 isolated diagnostics
from evidence. Focused budget, history, CLI and projection checks and
build passed. Run 50680139383 passed five jobs. Earlier pending notes
below are historical. Qualify #53 separately; #39 remains blocked.

OL-D274: reject explicitly empty diagnostic selectors before exchange.
Reproduced exit 0 with and without the total flag. The CLI now checks
flag presence separately from decoded values. Both cases exit 1 with
empty stdout. Focused serial CLI and supersession tests and build passed.
Hosted CI targets main only; the stacked draft needs qualification when
retargeted. Stage two awaits downstream evidence. BASELINE BLOCKED.

OL-D273: diagnose exact absent supersession manifests in standalone plans.
No inferred relation, executable output, approval, slot or durable record.
Stage two depends on downstream findings and independent review.
effect_supersession.go scopes the diagnostic by landing and edge.
effect_landing.go, effect_lineage.go and effect_witness.go preserve
declarations but withhold unverified relations. effect_exchange.go stops
before scope creation. CLI, SPEC, dependencies, CHANGELOG and six guide
projections updated. Serial absence, ownership, exchange, CLI, S7
projection, asset and build checks passed. BASELINE BLOCKED.

OL-D272: #52 at 429f1051 passed five jobs in run 50680139383; release
skipped. This draft stacks on that head, not on the preview branch.

OL-D268: Ubuntu job 156334771988 failed the A6 guide projection. The
only six guide changes were the same two diagnostic lines. Refresh
v0.24 section and normalized guide pins, preserving the A6 comparisons.
All dangling projection sensitivity tests and assets passed locally.
Push with OL-D267 when the remaining jobs on bd7b2702 finish.

OL-D267: enforce the diagnostic boundary at internal exchange and
decision comparison entry points, including explicit 64 MiB diagnostics.
gitread.go exposes DiagnosticOnly; effect_exchange.go and effect_decision.go
reject before reading input. Focused serial isolation, history, exchange,
comparison and CLI tests and build passed. Queued behind the active run.

OL-D266: standalone plan diagnostic only. Keep ordinary evidence budgets
unchanged; allow extra work only for discarded history blob bodies.
gitread.go and effect_history.go retain the separate ordinary cap and
verify each transient body. effect_exchange.go and the assess-effects
CLI emit counts and findings, not a normal plan. SPEC, dependencies,
CHANGELOG and six shipped guides updated. Focused serial budget, history,
exchange, CLI, asset parity and build checks passed. Eight distinct 8 MiB
revisions refuse at 64 and yield two diagnostic checks at 65. The 10240
boundary is accounting coverage, not a host capacity claim. Independent
review and hosted qualification pending. BASELINE BLOCKED.

OL-D255: #51 accepted at b895d6ef after independent production review
and hosted run 50626179699. #50 passed main run 50593449670. Verify
#51 on main and reconcile draft #39. BASELINE BLOCKED on receipt
evidence, aggregate budget and downstream qualification. Diagnostics
do not recover missing historical evidence or raise resource limits.
Overnight engineering window extended through Dec 20 07:47 Pacific.

**OL-D226 — 2026-12-19 UTC.** #46 accepted, b6ab3050..1a2dbeb1.
Run 50472141684 passed. Supervisor verified the manifest correction.
BASELINE BLOCKED: investigate excluded landing metadata, aggregate
budget refusals and missing manifests separately. Keep #39 draft.
No guarded validation or release authorized. Earlier entries are historical.

OL-D225 revision: hosted jobs passed on 367be657. Independent review
found a second 8 MiB gate in manifest validation. Replay now passes
the committed reader to generation validation; receipt readers retain
their old ceiling. Focused generation, subject, budget and CLI checks
and build passed, including a 9 MiB manifest at the exact configured
limit. Revised hosted suite and review pending.
The downstream pilot cleared the size refusal at 9 MiB but not landing
metadata checks. The aggregate budget and missing manifests remain separate.

OL-D225 (2026-12-19 UTC), WAVE_BASE b6ab305001d16642eaa0c28b2885faeec05cef4d.
Bound the opt-in file allowance on read-only effect assessment and decision
replay. Preserve request, aggregate and writer limits. Baseline blocked.
Review internal/{cli,bindingcorrect,recipereceipt}, SPEC, dependencies,
changelog and six guides. Focused replay, CLI, budget, asset parity, diff
and build checks passed. Synthetic oversized recipe only; hosted suite,
independent review and actual pinned rerun outstanding. No release gate.
Ubuntu at 9699ec8d caught stale guide pins. Verified the two added lines
in all six guides and refreshed the section and normalized body digests
in internal/cli/recipe_identity_doc_delta_test.go. Projection, mutation
and public workflow checks and CLI build passed locally; hosted rerun pending.

**OL-D223 — 2026-12-19 UTC.** #45 accepted, d8491e68..e3896acc.
Hosted run 50431695498 passed. The D26 correction preserves the
descendant-first action and parent retry. Earlier handoffs below are
historical. Downstream qualification, historical confirmation and a
fresh authorized release run remain outstanding. No verdict change.

**OL-D221 — 2026-12-19 UTC.** Clarify nested E6 remediation and
distinguish it from the two-clean-writer refusal. No verdict change.
Review `internal/workflow/verify_overlap.go`, `verify_overlap_a1_test.go`,
SPEC and CHANGELOG against da2a273d. The paired test failed on the old
guidance only. Focused A1, overlap, ACL135, projection and parity cases
passed after the change; formatting, diff checks and CLI build passed.
Check other E6 reasons and the single-child rule. No full gate.

**OL-D220 qualification — PASS, synthetic CLI comparison only.** Tested
d33d3b03 on `ol/v024-effect-coverage`. Both runs blocked alpha. Only the
hard chain produced standalone E2 evidence. No change to verify or code.

```sh
GOPROXY=off GOSUMDB=off GOMAXPROCS=1 nice -n 10 go build -p=1 -o "$tmp/tpatch" ./cmd/tpatch
# From each fixture root with that binary on PATH:
pin=$(git rev-parse HEAD)
tpatch verify --all --no-write --json
tpatch feature patch assess-effects --json < "$request"
```

Build exited 0. In each linear Git repo seed `toy.txt` with `OFF`, run
`tpatch init`, `tpatch add "Toy $s" --slug "$s"` for alpha, beta, gamma,
then `tpatch feature deps beta add alpha:hard` and
`tpatch feature deps gamma add "$parent:hard"` before capture. Commit graph.
For each writer in order, author the three intent files and canonical
write-file recipe (sha256: preimage, empty search/replace, two-space
indent and LF), `tpatch prepare "$s" --manual`, `tpatch implement "$s" --manual`,
commit preparation, rewrite the line to `OK $s`, `tpatch record "$s" --files toy.txt`
(all six complete). Land only source, status.json, artifacts/patch-generations.json
and artifacts/post-apply.patch with D211's four trailers and credit in one
final block. Commit audit files separately. Initial fixture error: landing
patches/001-record.patch instead gave plan exit 2, unexpected excluded
path and absent canonical blob in both graphs. Rebuilt both as above.

**Verify** (all features together, exit 2 each): exact landings, historical
passed, gamma `materialized-clean`. Alpha current `absent`, failed_at
`landed-content-absent`, overlap `invalid-or-missing-evidence`, verdict_effect
`none` in both. First explanation failure was E6 on beta's own current
failure, not a two-child count refusal. Alpha retained E6 even where
beta's final result passed.

**Standalone**: pipe canonical v1 per docs/dependencies.md:411–466 with
Pin equal to that full HEAD, alpha@1, preserved display (show-label,
send-data), External [], no child, successor or consumed observable.

- Chain (parent beta), `74a9209017ec805f51ee2d882e8cf7741fb35da1`:
  verify 2 passed/1 failed; beta `explained-by-descendant` via gamma,
  `current-anchor-passed`. Plan exit 0, Structural `ae70d4c18341`,
  Scope `9b6c5f4c9393`. Replan with six unique direct-child variant
  commits and trees (no HEAD move): exit 0, same scope. Python read
  `git show COMMIT:toy.txt` as data, requiring first token OK and
  forbidding SEND. Alpha landing `3a8c6f214836` without controls, then
  candidate alpha, beta, gamma passed. Per consumer, `WRONG SLUG` failed
  required only and `OK SEND SLUG` forbidden only. All ten setups passed.
  With ordered Runs, Variants and Child null, reproduce and check twice
  exited 0, Contradicted/Unknown null, Evidence `ba6ee5e8efe8` (1071 bytes).
  Both check stdout SHA256s `b5115993581ef2ed103a787715f14bf812c9575c647b463e7d543f81986e1693`.
- Siblings (parent alpha), `73ff14c2e68dd9fafcdbcc431b2e2392eda87c28`:
  verify 1 passed/2 failed; beta current absent, `unexplained-content-loss`.
  Plan exit 2, Contradicted `"{gamma 1} displaced unbound owner {beta 1} at toy.txt"`,
  Unknown and Checks null, empty Structural/Scope. Shared parent gives no
  authority over beta. Stopped before observations, not an E2 failure.

Compared paths, modes and file SHA256 including `.git` around each call.
First verify added only empty `.git/tpatch-verify` and `.tpatch/shadow`;
no file changes. Repeat chain verify and all assessments changed nothing.
No submitted evidence executed. One shared token predicate by consumer
does not establish real caller coverage, continuous preservation or owner
approval. No suite, gate, downstream or remote work. Temporary fixtures
removed; only this handoff changed. Next: independent review.

**OL-D220 — 2026-12-19 UTC.** WAVE_BASE d8491e68958180c8c6b2e4ab3d9721cdf3203b5d.
Qualify the multiwriter case using a synthetic production CLI fixture.
Compare verify --no-write and standalone assess-effects on the same
pin. Record any prerequisite that blocks planning before observations.
No verdict changes or downstream actions.

**OL-D219 findings — dc21e939, ol/v024-effect-coverage.** Handoff only.
V8 tests patch presence at captured HEAD; GH #25 A1 can explain a
failed current check. Neither establishes that an observable survived.
The fixed-pin commands do not change verify. Anchors below are under
`internal/workflow` (V8/A1) and `internal/bindingcorrect` (E/B).

| Synthetic case | Current anchor / A1 | Independent fixed-pin assessment |
|---|---|---|
| One recorded rewrite | Exact parent, historical pass, retained composition, one direct hard child clean in the same run, no intervening merge or other block: top-level `explained-by-descendant` (`verify_overlap.go:808`, SPEC:1059–1074). | E1 replays recorded generations and checks path states, modes and endpoints, not meaning. A bound rewrite could remove the behavior. |
| Two writers, different lines of one file | Even explained composition stays blocked (`verify_overlap_a1_test.go:36`). | E1 can prove alpha → beta → gamma, but siblings bound only to alpha lack authority over each other. Each writer needs a hard or supersedes witness to **every** earlier owner; soft, unrelated or retrofitted edges do not suffice (`effect_lineage.go:167–218`, `effect_lineage_test.go:92,130`). |
| Disjoint effects | A different path can break a caller without disturbing reverse apply (`verify_landed.go:1182`). | E1 does not infer semantic coupling from untouched paths. Conversely, independent hunks on one tracked path are not independent owners. Use consumer tests; no hunk-level exemption. |
| Unrecorded loss, then restoration | Unexplained loss blocks when replay fails; restoring parent bytes can pass without assessment (`verify_overlap_test.go:278–318`). | An unexplained committed touch still contradicts E1 after restore or delete/recreate. Recorded evolution plus passing endpoint tests cannot establish uninterrupted behavior between endpoints. |
| Other blockers / failed attempts | Bad recipe coverage or even an unrelated merge prevents promotion (`verify_overlap_a1_test.go:71,126`); neither diagnoses behavior loss. | Committed failed verify/reconcile or unresolved shadow can independently stop assessment (`effect_binding.go:146–225`). Restoring status need not clear history (`effect_exchange_test.go:177`). No live or exhaustive external attempt log. |
| Incomplete evidence / changed pin | A clean anchor supplies no missing tests. | Missing/duplicate runs, setup failure or wrong controls cannot establish E2. Replan and rerun on pin change; even same-tree repinning contradicts the selected B2 package (`effect_behavior_test.go:126`, `effect_exchange_test.go:117`, `effect_decision_test.go:100`). |

**Smallest workflow** (`docs/dependencies.md:426–466`): for preservation,
use standalone `feature patch assess-effects --json` at one commit:
`plan` → independently run original landing and candidate checks →
`reproduce` → `check`. Cover each obligation for producers, transitive
hard/soft consumers and declared externals; each candidate needs distinct
required-broken and forbidden-broken controls with setup passing. Replacement
also needs direct supersession and per-consumer retirement evidence
(`effect_behavior.go:97,162,304`). Owners must identify omitted callers,
test adequacy and failed attempts; retain failures separately. Synthetic
observation consistency is not independent execution or approval.

Only for prospective child hard-edge substitution, include both graphs,
direct child→old and successor→old supersedes records, then a separate
child run through the successor with fresh controls (`effect_binding.go:41–141`).
B2 `feature patch compare-decision` replays that final B1 request against
both reviews and the decision with independently selected pin, SHA256 and
length (`effect_decision.go:62,109`). Contradiction outranks unavailable;
match authenticates nothing and installs no edge. Neither command bypasses
unsupported history, missing baseline or independent replacement approval.

**Reproduction** (passed: workflow 2.582s, bindingcorrect 92.032s).
Other anchors are source inspection, not a joint CLI or downstream run.
Next: independent review; no full gate or publication.

```sh
GOPROXY=off GOSUMDB=off GOMAXPROCS=1 nice -n 10 go test -p=1 -count=1 ./internal/workflow ./internal/bindingcorrect -run '^Test(A4T5LaterEditFailsAtTheCurrentAnchor|A1(TwoDirectChildrenAreRefused|PromotionPersistsPassed|AnotherBlockFailureKeepsTheBlock|UnrelatedMergeIsRefused)|Effect(Lineage(Expansion|Refusals|Transitions)|Behavior(Consumers|Evidence)|Exchange(Stages|StandaloneLifecycle)|BindingEvidence|Decision))$'
```

**OL-D219 — 2026-12-19 UTC.** WAVE_BASE d8491e68958180c8c6b2e4ab3d9721cdf3203b5d.
Assess coverage of later edits by current verification and the separate
read-only evidence commands. Identify representational gaps and missing
owner evidence separately. No change to verdicts or release authority.

**OL-D218 — 2026-12-19 UTC.** #44 accepted, cfb506dc..0efbcd87.
Run 50254019839 passed after a same-head retry. Earlier handoffs below
are historical. Next: confirm #29 with the reporter, obtain the #39
baseline and independent replacement decision, and compare the complete
package at its selected commit. No automatic substitution or release.
Guarded validation requires a fresh reviewed runner and authorization.

**OL-D215 implementation — 2026-12-18 UTC.** Review against d423f017 on
ol/v024-binding-qualification. The feature_patch.go registration and
feature_patch_compare_decision.go frontend enforce independent selections
and bounded four-record framing before one CompareEffectDecision call.
The comparator owns Q's optional LF. No evidence execution or writes.
Updated SPEC, v0.24 CHANGELOG, docs/dependencies.md and six shipped guides.
Verified identical insertion and byte-for-byte recovery of all six base
guides before changing only v0.24 pins in recipe_identity_doc_delta_test.go.
Added sensitivity and assets/assets_test.go parity coverage.

Offline serial uncached requested selector passed (assets 0.908s, CLI
14.407s, gitutil 0.924s) after replacing a disallowed skill docs link
with inline guidance. gofmt, diff checks and CLI build passed. Binary
smoke: help, nested-path redacted contradiction (2), extra LF (1).
feature_patch_compare_decision_test.go covers framing, flags, dispatch,
nonmutation, redaction, short writes and all status/exit mappings.
Match and unavailable tested at output layer, not with a full binary
B1 package. Next: independent review. No full gate, remote or downstream
qualification; authentication and decision currency remain external.

**OL-D215 — 2026-12-18 UTC.** WAVE_BASE cfb506dc6efdba590decb14cdcaf3a970699c226.
Integrate feature patch compare-decision with CompareEffectDecision
approved at c812ff13. Four LF-separated inputs: effect review, binding
review, decision, final request. Select pin, SHA256 and length separately.
Update SPEC, v0.24 changelog, dependency guide, shipped guidance and
parity guards. No authentication, execution, writer, verifier or gate.
Downstream approval and baseline still outstanding.

**OL-D210 — 2026-12-18 UTC.** #43 read-only assessment accepted at
92aa975e after five hosted jobs passed. Prior pending notes below are
historical. Next: qualify prospective binding via the public binary.
Downstream baseline and replacement approval remain outstanding.
Keep #29 and #39 mandatory. No release gate or publication authorized.

**OL-D209 — 2026-12-17 UTC.** #43 Ubuntu failed the parser call-site
inventory at 87754e32. Reproduced locally; register the single E1 replay
call in recipe_authority_s0_pi12_test.go. Offline serial parser and source
inventories, landing replay, PIB-214 and guide projections passed, as did
formatting and CLI build. Hosted qualification pending.

**OL-D206 — 2026-12-17 UTC.** Hosted qualification pending on
ol/v024-effect-review, WAVE_BASE d28af91a82626ccfa7157be51d5fd11a08a304e5.
Review 8d3bba46 accepted standalone guards and approved assess-effects
with a diagnostic-order note. Sort lifecycle checks by slug and generation.
This slice reports consistency only. Keep #39 draft and release blocked.

**OL-D204/205 combined review — 2026-12-17 UTC.** Review the committed
lifecycle checks together with the read-only assess-effects frontend
on 8b785ceb plus this change. CLI registration, implementation, tests
and matching-recipe fixture are under internal/cli/feature_patch*.
SPEC.md, CHANGELOG.md v0.24, docs/dependencies.md, all six shipped
instructions and assets/assets_test.go now cover the exchange.

Offline GOMAXPROCS=1 nice -n 10 go test -p=1 -count=1 ./... -run
'^Test(AssessEffects|EffectExchange|CorrectBindingsCLI|CorrectBindingsMutualBarrier|Skill|RecipeAuthorityPublicParity|RecipeAuthorityCurrentChangelogScope)'
passed (assets 0.465s, bindingcorrect 22.969s including
TestEffectExchangeStandaloneLifecycle, CLI 5.761s). CLI build and
binary smoke passed for help, unknown evidence (2) and redacted invalid
input (1); synthetic Git plan success (0) exercised through Cobra.
Formatting and diff checks clean. No blockers. Check framing and both
refusal lists; evidence consistency grants no authority. No full gate,
downstream work, remote action or publication.

**OL-D205 validation — 2026-12-17 UTC.** The focused CLI tests passed
(1.783s), including the docs/dependencies.md example, nested path,
zero-write snapshots, bounded stdin, output failures and dispatch refusal.
Checking SPEC, changelog, six assets and combined lifecycle coverage.

**OL-D205 implementation — 2026-12-17 UTC.** Registered the read-only
frontend in feature_patch.go and feature_patch_assess_effects.go. The
existing correction fixture now also supports a matching recipe. Testing
the documented plan through Cobra against that synthetic Git landing.

**OL-D205 — 2026-12-17 UTC.** Integrate `feature patch assess-effects`
with bounded canonical JSON on stdin, explicit pin in the request,
read-only ExchangeEffect and machine-readable reports. Preserve normal
dispatch barriers. Distinguish usage/I/O errors, policy refusal and
successful stages. Document a working example and update asset parity.
Review with D204. No approval, mutation, release or downstream action.

**OL-D204 — 2026-12-17 UTC.** Standalone and prospective plans now
share committed lifecycle checks in effect_binding.go. Corrected both
effect_exchange.go and effect_behavior.go. New standalone exchange
regressions reproduced skipped checks before correction and now refuse
pending and shadow pointers at landing, pin and restored histories in
all stages. Focused offline serial tests at +10 passed (39.175s), CLI
build, formatting and diff checks passed.

**OL-D203 implementation — 2026-12-17 UTC.** Ready for review on
1062815c plus this change. ExchangeEffect(root, raw) takes canonical
json.Marshal(EffectRequest) bytes at a full local pin. Plan derives
the E1 identity, E2 scope, ordered checks, original and candidate
targets and optional direct-child deltas. Reproduce requires external
E2 observations before releasing B1's distinct child scope. Check
recomputes everything including lifecycle and control uniqueness.
No prior report is accepted. The entire request must fit 8 MiB;
wire bytes, artifact reads and committed replay share 64 MiB.
Either diagnostic list blocks consistency. No execution or authority.

effect_exchange_test.go and effect_exchange_codec_test.go cover both
paths, malformed input, stale observations, restored lifecycle residue
and a one-byte-short final budget. Offline GOMAXPROCS=1, nice +10,
go test -p=1 -count=1 ./... -run
'^Test(EffectExchange|EffectBinding|EffectBehavior|EffectIdentity|EffectLineageLimits|EffectLineageTransitions|PinnedInventory|PinnedGeneration|EffectHistory)'
passed (bindingcorrect 177.542s, recipereceipt 10.544s), as did CLI
build to /dev/null, gofmt and diff checks. No blockers. Review stage
separation and canonical encoding; adequacy and approval stay external.

**OL-D203 validation — 2026-12-17 UTC.** Added effect_exchange.go
and effect_exchange_codec.go; split B1 planning and child checking in
effect_binding.go and shared variant validation with effect_behavior.go.
Initial synthetic Git exchange tests passed (29.648s). Added standalone
artifact comparisons and negative variant cases for the combined run.
The first combined run caught a changed incomplete-coverage diagnostic
in TestEffectBindingHistory/old-history. Restored the original B1
coverage refusal before checking observations.

**OL-D203 — 2026-12-17 UTC.** Implement bounded read-only evidence
exchange for standalone E2 and prospective B1. Return the derived
scope and checks before results, derive control identities from local
commits and expose separate child scope after E2. Recompute evidence
from the same fixed pin for each stage. No CLI or authority yet.

**OL-D202 — 2026-12-17 UTC.** Corrected 423e6720's lifecycle gap in
effect_binding.go. Eight pending, shadow, stale and malformed cases at
the pin and after status restoration reached coverage before correction;
all now refuse at the exact status commit. Focused offline serial binding
selectors passed at +10 (75.524s), CLI build, formatting and diff checks
passed. Include effect_binding_test.go in combined review.

**OL-D201 implementation — 2026-12-17 UTC.** Ready for combined
OL-D200/D201 review on `7b9414a6` plus this change. B1 derives all
retained roots and OLD from the pinned inventory, proves the original
rows via E1 before assessing E2, and requires a distinct through-successor
child scope and fresh control trees. The versioned digest binds both graph
identities, tuples, pin/tree, consumed obligation and all three proofs.
The shared reader enforces 8/64 MiB, 16 generations and 256 transitions.
No authorization, writer, CLI, verifier, publication or downstream change.

Offline `GOMAXPROCS=1`, nice +10, `go test -p=1 -count=1 ./... -run
'^Test(EffectBinding|EffectBehaviorReplacementChain|EffectBehavior|EffectIdentity|EffectLineageLimits|EffectLineageTransitions|PinnedInventory|PinnedGeneration|EffectHistory)'`
passed (bindingcorrect 128.179s, recipereceipt 10.647s), as did the CLI
build to `/dev/null`, changed-file gofmt and diff checks. No blockers.
Review historical-only vs retained ancestry, no-overlap declarations,
proposed-only displacement refusal and E2/B1 separation. Lane checks
conservatively refuse committed residue or intervening lane changes;
they cannot attest to a live workspace. Failed attempts are not resolved
here. Independent reproduction, adequacy and digest approval remain external.

**OL-D201 validation — 2026-12-17 UTC.** Added `effect_binding.go`
and `effect_binding_test.go` with shared scoped checks in
`effect_behavior.go` and `effect_behavior_test.go`. The initial Git
fixture for historical-only ancestry also displaced a product path;
E1 correctly refused it. Isolated manifest advancement for the rerun.

**OL-D201 — 2026-12-17 UTC.** Implement B1 on one pinned reader and
budget. Bind both graphs, exact historical and proposed tuples, E1/E2
and separate consumer evidence. No authorization or publication.

**OL-D200 — 2026-12-17 UTC.** Fixed omitted replacement chains in
effect_behavior.go. The new real Git regression in effect_behavior_test.go
reproduced three-row acceptance before correction. Six rows now pass;
omitted witnesses, consumers and retirement reviews refuse. Focused
offline serial selectors passed at +10 (27.817s), CLI build, formatting
and diff checks passed. Review together with B1.

**OL-D199 implementation — 2026-12-17 UTC.** On `01a7aa7a`,
`internal/bindingcorrect/effect_behavior.go`, `effect_identity.go` and
their tests add read-only E2 consistency. `pinned_inventory.go` retains
both edge sets; E2 reads graphs without the B1 generation assessment.
`internal/recipereceipt/effect_landing.go` exposes the pinned tree and
shared input charge. Versioned identities bind E1 including directories,
graphs, reviewed users, obligations, original landing and candidate runs.
Each candidate check requires two distinct local direct-child trees
with recomputed deltas and canonical result bytes. Maximum 4096 checks;
8 MiB per input and 64 MiB shared. No execution of evidence, approval,
behavioral verdict, binding authority, publication, CLI or verifier change.

The initial supersession fixture exposed an unintended child-manifest
requirement; separated graph reading from generation assessment and
reran offline at nice +10, `GOMAXPROCS=1`: `go test -p=1 -count=1
./... -run '^Test(EffectBehavior|EffectIdentity|EffectLineageDirectory|PinnedInventory|PinnedGeneration|EffectHistory)'`
passed (bindingcorrect 20.260s, recipereceipt 10.632s), as did CLI build
to `/dev/null`, changed-file gofmt and diff checks. No downstream or gate.
No blockers. Review with OL-D198. Independent reproduction, test adequacy
and completeness of the external-user inventory remain reviewer duties.

**OL-D199 — 2026-12-17 UTC.** Implement ADR-013 proposed Amendment 8
E2. Derive complete consumer coverage independently of result rows,
require matched controls for each assertion and produce deterministic
evidence identity. No behavioral approval or dependency rewrite.

**OL-D198 — 2026-12-17 UTC.** Fixed 7ba28c80's directory omission in
effect_landing.go and effect_lineage.go. Multi-root directory loss,
restoration and replacement by file reproduced before correction.
All three now refuse; child edits preserve the directory owner.
Focused lineage selectors across ./... passed offline at +10 (24.740s),
CLI build, formatting and diff check passed. Review with E2.

**OL-D197 implementation — 2026-12-17 UTC.** Added `effect_lineage.go`
and real Git controls in `effect_lineage_test.go` in `internal/bindingcorrect`.
`effect_witness.go` extends one memoized scan; `internal/recipereceipt/effect_landing.go`
opens a shared-budget view at the actual touch. From fixed roots on
`0cad9bd3`, each discovered writer must replay its complete landing and
cover every earlier path owner by direct supersession or hard-only
reachability. Restart from the earliest witness after expansion. Only
return the graph and ledger after checking all pinned modes, blob OIDs
and absences. Unknowns and contradictions both withhold results.

Offline serial `GOMAXPROCS=1`, nice +10: `go test -p=1 -count=1 ./...
-run '^Test(EffectLineage|EffectWitness|EffectLanding|EffectHistory|NativeEffectBlock|PinnedInventory|PinnedGeneration|CorrectionAttribution)'`
passed (bindingcorrect 151.058s, recipereceipt 10.917s), including D196,
16/17 generations, 256/257 transitions and one-byte budget exhaustion.
CLI build to `/dev/null`, changed-file gofmt and diff checks passed.
No downstream or gate. Next: independent review. No blockers. Recipes
cannot express deletion; unexplained deletion/recreation refuses even
when restored. Absence is tested separately. Structural evidence only;
no behavioral verdict, binding authority, publication, CLI or writer.

**OL-D197 — 2026-12-17 UTC.** Derive later writers from actual touches,
verify their complete historical evidence and displaced owners, and
check terminal path states at the pin. Refuse unrelated edit/restore
and incomplete evidence. No behavior, binding or publication authority.

**OL-D196 — 2026-12-17 UTC.** Corrected 57cd8861's malformed parent
discovery finding in effect_landing.go. Three separator cases in
effect_witness_test.go returned usable hard relations before correction;
all now refuse. Focused witness, native block and historical selectors
passed offline across ./... at +10, CLI build and formatting passed.

**OL-D195 implementation — 2026-12-17 UTC.** Added `effect_witness.go`
and shared landing scans and historical targets in `effect_landing.go`
under `internal/bindingcorrect` on `f7fa85b6`. `effect_landing_test.go`
uses the shared scan API. `effect_witness_test.go` covers repaired or
missing evidence, conflicting diamonds, cycles, independent generations,
ordering, relation kinds, exact limits and budget exhaustion in real Git.
Only completed graphs expose historical relations. Each target must
match the selected entry digest and rows from its owner's landing.
The earliest replay bounds the union of linear suffixes to one pin.

Passed offline at nice +10, `GOMAXPROCS=1`: `go test -p=1 -count=1
./... -run '^Test(EffectWitness|EffectLanding|EffectHistory|PinnedInventory|PinnedGeneration|CorrectionAttribution)'`
(bindingcorrect 84.434s, recipereceipt 10.809s), CLI build to `/dev/null`,
changed-file gofmt and diff checks. No full gate or downstream run.
Next: independent review with OL-D194. No blockers. No later-touch
authorization, current verdict, eligibility or publication.

**OL-D195 — 2026-12-17 UTC.** Implement bounded recursive historical
witnesses. Resolve each row from its owner's landing, independently
prove the target earlier in the same history, preserve historical parent
versions and reject conflicting diamonds. No proposed edge as evidence.
Review together with OL-D194 before relying on any results.

**OL-D194 — 2026-12-17 UTC.** In effect_landing.go and its tests,
folded and nonterminal malformed competitors are refusal-only evidence.
Four false positives reproduced before correction. D192 selectors passed
offline at +10, as did CLI build, formatting and diff checks.

**OL-D193 — 2026-12-17 UTC.** Corrected both findings in 8289721d.
The two effect_landing.go files now require one raw feature and the
terminal producer block, and check supplied upper commits via ReadCommit
on the shared budget. effect_landing_test.go reproduced four false
positives and a misclassified competitor before correction. All five
now refuse as expected. Same-block producer credit and genuine commit
controls pass. Repeated D192 offline selectors across ./... at +10,
CLI build, formatting and diff checks passed. No new authority.

**OL-D192 implementation — 2026-12-17 UTC.** On `3e6c2e37`, added `effect_landing.go` in
`internal/bindingcorrect` and `internal/recipereceipt` for original
landing selection, paired history, row checks and isolated replay.
Synthetic controls in `internal/bindingcorrect/effect_landing_test.go`.
`replayEffectParticipant` takes a pinned reader and fixed identity.
Only the owner's status, manifest, canonical patch and recipe are
metadata exceptions. The landing view shares the pin's budget and tree
cache. The complete isolated patch index and recipe file overlay must
match the observed product delta. Later metadata cannot supply evidence
or rewrite landing declarations. Missing inputs and contradictions
remain separate; only a completed replay returns `Historical`.

Offline `GOPROXY=off GOSUMDB=off GOMAXPROCS=1 nice -n 10 go test -p=1
-count=1 ./... -run '^Test(EffectLanding|EffectHistory|PinnedInventory|PinnedGeneration|CorrectionAttribution)'`
passed (bindingcorrect 13.610s, recipereceipt 10.857s). Same environment
and niceness, `go build -p=1 -o /dev/null ./cmd/tpatch` passed.
Formatting and diff checks clean. SHA-1 modification and SHA-256 creation,
candidate drift, duplicate and non-native trailers, forged/missing rows,
unrelated paths, mode, patch, recipe, later-only data, mixed findings
and budget exhaustion covered. No full gate or downstream run.

Next: independent review. No blockers. This is one participant only:
no recursive witness proof, later-touch authorization, lifecycle or
current-effect decision. Unsupported transformations (including
deletions not expressible by the recipe executor) do not establish replay.

**OL-D192 — 2026-12-17 UTC.** Implement read-only E1 participant
attribution and replay on top of 828020a0. Require a unique exact
native landing, original single parent, landing-tree declarations,
generation rows and verified patch/recipe bytes. Match the complete
product delta, not just overlapping paths. Reuse the shared budget.
Preserve unknowns and contradictions. No writer, behavioral verdict,
prospective authority or change to the historical correction path.

**OL-D191 implementation — 2026-12-17 UTC.** On `2d583f10`, changed
`internal/recipereceipt/effect_history.go` and `effect_history_test.go`.
Compare adjacent original trees by literal name, charge each expansion
before copying and sorting even on cache hits, and verify changed blob
sides including mode flips. Keep every commit and sort output by full
path. Equal subtrees and unchanged blobs are skipped, not proven
available. Independently required paths still need separate reads.
Shared 8/64 MiB and 256 transition limits unchanged; no partial results.

Passed offline at nice +10, `GOMAXPROCS=1`: `go test -p=1 -count=1
./... -run '^Test(EffectHistory|CommittedReader|ReadCommit|Budget|HeadCommitAndGitDirs|PinnedGenerations|PinnedInventory|ValidateDependencies)'`,
CLI build to `/dev/null`, changed-file gofmt and diff checks. Controls
cover SHA-1/SHA-256, exact cap and repeated one-byte-short usage/detail,
256 empty steps over 6,000 files, oversized unchanged versus changed
blobs, missing subtrees, cached aliases, case renames, file/directory
swaps and malformed trees. Independent review pending. No full suite,
gate, remote, downstream, authority or writer changes. #39 remains blocked.

**OL-D191 — 2026-12-17 UTC.** Replace full snapshots in EffectHistory
with deterministic paired tree traversal. Skip identical subtrees and
unchanged blobs, not intervening commits. Bound work including cached
tree re-expansion. Preserve changed-object checks and limits. Prove
repeatable exhaustion, unrelated oversized blob isolation and 256 empty
transitions on a nontrivial tree. No change to evidence authority.

**OL-D190 implementation — 2026-12-17 UTC.** Added the read-only
`CommittedReader.EffectHistory` in `internal/recipereceipt/effect_history.go`
and synthetic `effect_history_test.go` on `a5462279`. Walk original
commit headers from the captured pin to the exact landing, then return
chronological transitions with both tree IDs and sorted literal file
deltas. Keep empty commits, mode changes, deletes/recreates and restores.
No partial evidence on failure. Full snapshots check even unchanged
entries and verify each distinct blob once per walk. Unsupported or
oversized unrelated files can therefore block collection. Expanded
paths and records consume the same reader budget; 8/64 MiB unchanged.

Passed offline with GOMAXPROCS=1 and nice +10: `go test -p=1 -count=1
./... -run '^Test(EffectHistory|CommittedReader|ReadCommit|Budget|HeadCommitAndGitDirs)'`,
CLI build to `/dev/null`, changed-file gofmt and diff checks. Controls
include SHA-1/SHA-256, 256/257 transitions, exact/shared cap and one
byte short, missing objects, merges, shallow/replaced history, malformed
headers and truncated Git replies. No full suite, gate, remote or
downstream work. Independent review pending. This does not identify
participants, replay landings, authorize displacement, issue a verdict
or change CLI, verification or publication. #39 remains blocked.

**OL-D190 — 2026-12-17 UTC.** OL-D188 approved as observations only.
Revised ADR-013 proposal addresses displaced owners, historical versus
prospective identities and per-assertion consumer controls. Pending
re-review. Implement bounded read-only Git transition collection now:
direct immutable endpoints, every intervening touch including restores,
fail closed on incomplete history, merges and exhausted shared budget.
No positive assessment, verifier changes or publication.

**OL-D189 — 2026-12-17 UTC.** Review ADR-013 proposed Amendment 8
separately from OL-D188. Challenge history, proof identity, behavior
coverage, trust boundary and the ban on self-authorization. No product
authority change. Implementation starts with read-only evidence only.

**OL-D188 implementation — 2026-12-17 UTC.** On `79f78aa0`, ported
`internal/bindingcorrect/pinned_inventory.go`, `pinned_generations.go`
and both test files from `52db8608`, plus only the native Rule 5 syntax
predicate extraction in `internal/store/validation.go`. Existing reader
and fixtures sufficed. D181's ten duplicate cases require one ambiguity,
no agreement for that target under that owner, and intact sibling agreement.
Observations only: no writer, eligibility, CLI, history, lifecycle, #41
or 8/64 MiB limit changes. Syntactic validity does not establish ancestry.

Focused offline `go test -p=1 -count=1` across `./...` at nice +10,
`GOMAXPROCS=1`, passed (pinned inventory/generations, committed reader,
dependency validation, budget, subject limits and historical audit).
CLI build to `/dev/null`, changed-file gofmt and diff checks passed.
No full suite, gate, remote or downstream access. Independent review
pending; #39 baseline remains blocked.

**OL-D188 — 2026-12-17 UTC.** WAVE_BASE d28af91a82626ccfa7157be51d5fd11a08a304e5.
Port only the read-only prospective inventory and generation checks,
including the duplicate-target correction, onto current main. No draft
writer, new limit, verdict or lifecycle exception. Record focused serial
results here for independent review. Next: review the effect and binding
contract before adding authority. Baseline blocked. Implementation ends
2026-12-18 01:00 UTC; guarded validation remains deferred.

**OL-D186 — 2026-12-17 UTC.** #42 documentation accepted at `c05f3ba0`
against WAVE_BASE `ab011d3f04ce24480acdca3a018221e9a62cdf89`.
Keep #39 mandatory. Baseline blocked; defer guarded validation to
a fresh window with a reviewed delivery. No release or tag.

**OL-D182 — 2026-12-17 UTC.** #41 accepted at `de6fab08` after
hosted retry. Keep #29 open for reporter confirmation. #39 is mandatory
and blocked on a new downstream baseline. Publish sanitized guidance.
Window extended through 17:00 UTC Dec 17; prior cutoffs below are
superseded. No live runner approved, no release or tag.

**OL-D178 — 2026-12-16 UTC.** Offline layout approved with notes.
Synthetic replay corrected separately. #39 disposition and #41 hosted
qualification remain open. No deployment. Require reviewed final
delivery and capture strictly before 13:39:13 Pacific or defer.

**OL-D174 — 2026-12-16 UTC.** New 12-hour window ends 2026-12-17
06:10:13 UTC. #41 retry `153670017727` queued on `de6fab08`; both
Windows advisory differences predate the change. Keep tracking local
pending disposition. Prepare 43-command runner offline, no launch.

**OL-D172 — 2026-12-16 UTC.** Isolated #29 implementation `89b8ae3e`
approved by `5093a15d`. All six historical cases passed. Next: hosted
qualification against WAVE_BASE `91a89bb29d58cdd33ab4e3dfe5611c366113c3dc`
including Windows advisory comparison. Do not close #29. The prospective
#39 goal and fresh guarded serial qualification remain outstanding.

**2026-12-16 UTC, OL-D164: #40 accepted for main.** Hosted CI passed
on `e7aaa4d1`; Windows advisory differences were previously observed.
Check push CI separately. #29 remains required. Requalify the final
source with a reviewed, newly authorized serial gate before release.

**2026-12-16 UTC, OL-D154: rev17 closed FAILED, cleanup complete.**
Qualification of #40 `e7aaa4d1` is pending. Inspect hosted results
including Windows inventory and both package and command timings.
No retry under the spent authorization. #39 still needs revision.

**2026-12-16 UTC, OL-D153: partition approved for hosted CI only.**
Qualify the reviewed split on a separate draft branch. Keep main frozen
through rev17 return and cleanup verification. No rerun or release
authorized. #39 remains separate and needs revision.

**2026-12-16 UTC, OL-D152: local shard repair awaiting review.** WAVE_BASE
`895bad688dd1f8e7302b93c843faaa0de71378ed`. Split only shard 1 into
residual, B-H, J-Q and R across all packages, preserving 40m, uncached
execution and the scratch barrier. Updated serial and lane scripts,
CI, lane/timeout/Windows guards, profiler and tests, AGENTS and ADR-013.
Local darwin/arm64 discovery assigned 3,478 top-level `Test` entries
exactly once across 40 shards. Focused Go guards passed (206.896s),
as did 40 profiler tests, shell syntax, changed-file gofmt and CLI build.
No full suite, remote execution, push or gate retry. Hosted coverage and
old-Mac timing remain unverified; release remains blocked.

**2026-12-16 UTC, OL-D151: release blocked.** Rev17 command 04
reported a 40-minute CLI package timeout. Await final receipt and verify
cleanup. No retry authorized. Assess first-shard partitioning offline
without dropping coverage or raising timeouts. #39 proposal would refuse
the actual pin (two blocked ancestors and an oversized recipe); no
receipt policy accepted. Keep main frozen.

**2026-12-16 UTC, OL-D150: #39 needs revision.** Before implementation,
review a proposed contract for pin-wide prerequisite evidence, independently
derived producer lineage, graph and resource policy, exact direct receipt
identity, committed-but-drifted outcomes and cross-clone CLI qualification.
Keep both real historical #29 cases separate from prospective substitution.
Do not publish or unfreeze main. Rev17 remains attached to its original owner.

**2026-12-16 UTC, OL-D149: #39 under independent review.** Existing
candidate accepted, not released. Preserve the attached rev17 gate and
verify its receipts and cleanup before unfreezing main. The 16:57 UTC
hard stop applies only to rev17. Require downstream #29 evidence and
fresh qualification for any expanded release. No tag on partial proof.

**2026-12-16 UTC, OL-D148: rev17 running the serial tests.**
Main CI passed. Both invocations are spent. Do not relaunch.
Keep main frozen through attached return and disposition.

**2026-12-16 UTC, OL-D142: runner approved; guarded validation phase.**
Keep main frozen at `895bad68`. One attempt only on `b1c67f43`.

**2026-12-16 UTC, OL-D141: rev16 awaiting independent review.** The
product remains accepted. No deployment or serial gate attempt yet.

**2026-12-16 UTC, OL-D140: release validation in progress.** Operator
confirmed the kernel atime exception and extended the window through
08:43 UTC. Exact candidate `b1c67f43` is contained in `895bad68`.

**2026-12-15, OL-D139: v0.24.0 candidate accepted for main, not
released.** PR #38 at `b1c67f43` passed hosted qualification. The
Windows hold is closed. This consolidation changes tracking only.

**2026-12-15, OL-D138: Windows fixture repair ready for CI.** Require
fresh blocking checks and inspect the nonblocking raw log before landing.

**2026-12-15, OL-D137: product accepted, landing held.** Blocking CI
passed at `3540c8ba`, but six new tests failed in Windows inventory.
Repair the platform assertions and requalify before landing.

**2026-12-15, OL-D136: PR #38 needs fresh CI.** Ubuntu rejected the
test's unconditional macOS expectation at `2112c3e7`, not the product.
The regression now checks historical proof and the applicable host limit.

**2026-12-15, OL-D135: v0.24.0 product accepted for hosted CI, not
released.** Guidance and parent help complete. Qualify the exact
candidate on a draft PR; do not use the GitHub merge button.

**2026-12-15, OL-D134: guidance accepted with notes.** Review
`0aa87de1` approved `1536e25e..be7af017`. The release checkout now
includes both commits. Scope the parent help to recipe transactions.

**2026-12-15, OL-D133: v0.24.0 guidance and CLI guard ready for review.**
All five historical guard failures are resolved locally. Review both
commits from `1536e25e` through `v024/guide-projection` before integration.

**2026-12-15, OL-D132 follow-up: restoring the guide digest checks.**
Supervisor reproduced the five failures on `67f32e3e`. Keep A6's
sentence-only check and all historical digests intact.

**2026-12-15, OL-D132: v0.24.0 release surfaces await review.**
`v024/release-surfaces` starts at verified `origin/release/v0.24.0`
`1536e25e`. Notes, SPEC, six installed guides and asset guards updated.
Integration blocked by five CLI document tests pinning the previous
guide bodies (see Blockers). No production changes or release decision.

**2026-12-15, OL-D131: C3 ACCEPTED; assembling v0.24.0.** Independent
review `cc681d24` approved `78eff79c` and closed R1/R2. All #29 slices
are accepted. Candidate release notes, pin, skills and review are next.
No change to `main`, release qualification or tag yet.

**2026-12-15, OL-D130: C3 boundary repair ready for review.**
`78eff79c` passes both independent 4,096-object fixtures. The remaining
decision is C3-7 at capacity. No candidate has been integrated.

**2026-12-15, OL-D129: C3 observation-limit repair.** F3a is closed;
F3b restoration passes, but at capacity an unchanged HEAD can invalidate
the whole read and ancestry can hide a limit refusal. Fix R1/R2 at
`b1d3fb17` and exercise both real-Git boundary cases.

**2026-12-15, OL-D128: C3 F3a/F3b repair awaits independent closure.**
`v024/c3-objects` at `b1d3fb17` passes both reviewers' cases. This
does not yet qualify C3 for integration.

**2026-12-15, OL-D127: F3 needs revision.** Review `8bfde29d` closed
the other six findings. Repair body loss and confirmed missing ancestry
restoration from `6f510e73` before C3 acceptance.

**2026-12-15, OL-D126: C3 repair awaits independent review.** The
F1–F7 repair is pushed at `6f510e73` on `v024/c3-repair`. The original
probes pass locally. C3 is not accepted.

**2026-12-15, OL-D125: C3 needs revision.** Independent review
`42c84277` found three HIGH and four MEDIUM diagnostic failures at
`5305fecd`. Repair F1–F7 on `v024/c3-repair`, then obtain independent
closure. No release candidate until C3 is accepted.

**2026-12-14, OL-D124: C3 `5305fecd` awaits independent review.**
Binding-only readers, edit/remove coverage and the C2b carryovers are
pushed on `v024/c3-readers`. C3 is not accepted.

**2026-12-14, OL-D123: C2b accepted at `2cc027c2`; C3 dispatched.**
Review `d91a3d47` approved the single-capture repair; every C2b finding
is closed. C3 (binding-only readers, edit/remove coverage, C2b
carryovers) runs on `v024/c3-readers` under decisions C3-1..C3-7.

**2026-12-14, OL-D122: C2b `2cc027c2` awaits independent R1 review.**
Reconstruction shares the discard capture. C3 waits for acceptance.

**2026-12-14, OL-D121: C2b reconstruction repair in progress.** Review
of `098acdfb` closed R2 and N1. R1 remains open when two captures read
different status bytes at the same path. Use one capture per review.

**2026-12-14, OL-D120: C2b closure needs revision; supervisor repair
`098acdfb` awaits review.** The closure review closed F1, F3 and F4 and
the F2 repro but found that missing-stage discard used a second proof
allowance (R1) and that final removal did not bind the reviewed prepared
transaction (R2). The supervisor fixed both and N1. C2b is not accepted;
C3 waits.

**2026-12-14, OL-D119: C2b repair `7ddd48bb` ready for closure review.**
The repair separates deliberate discard of proved-owned prepared evidence
from publication after input drift. Independent review covers all four
OL-D118 findings. C2b is not accepted; C3 waits.

**2026-12-14, OL-D118: C2b needs revision; recovery repair is next.**
The supervisor fixed AVP-141 and the lock-boundary and command-barrier
test gaps at `7420b53d`. An operator with the original plan must be able
to discard a proved-owned prepared transaction after recipe drift, without
ever allowing stale resume. Unproved prejournal residue stays untouched.
C1/C2a fix rechecks are closed; C3 and release gates still wait for C2b.

**2026-12-14, OL-D117: C2b implemented; independent review next.**
`v024/c2b-accept` is pushed at `7daf9366`, not accepted or integrated.
Review covers publication/recovery, the three autonomous choices
(cleanup plan ID, transaction hash exclusions, context-only discard),
receiptpub changes and the carried-forward C1/C2a supervisor fixes.
C3 waits; R5 operator confirmation remains open.

**2026-12-14, OL-D116: C1 accepted with supervisor fixes; C2b dispatched.**
Closure review `bd62e678` of `527dce22` found two CI-red guard failures
(Rev16 ADR-index pin; parser call-site inventory) and a non-canonical
blob-set digest order. The supervisor fixed them and the minor notes at
`d9d999ad` (shard-1 CLI, SPEC and command-tree families, full packages
pass). C2b base `d90f3f88` merges C1 and C2a; C2b is dispatched with
barrier decision C2b-1. Its review also re-checks `527dce22..d9d999ad`.

**2026-12-14, OL-D115: C1 repair `527dce22` under closure review.** The
implementer reports all OL-D114 findings fixed and the previous 63-probe
harness passing. Fresh independent closure review `bd62e678` is running
with new adversarial probes and twelve autonomous choices to adjudicate.

**2026-12-14, OL-D114: C1 needs revision; repair dispatched.** Review
`07c5cc3e` of `e28f0c16` found the preview writing into the repository on
two refusal paths (in-repo `TMPDIR`; `core.splitIndex`) and eligible
substitution plans without B's current closure or Rule 6, plus eight
high-priority proof, inventory, diagnostic and host findings. Decisions:
assessment hosts follow `recipeassess` (Linux/macOS; amends OL-D107 7),
`.tpatch/` patch paths refuse, fixed trailer grammar. Repair is with the
C1 implementer; a fresh closure review follows; C2b waits.

**2026-12-14, OL-D113: C2a accepted with notes; notes fixed.**
Closure review `373dc305` approved `f53d786c` with four nonblocking notes,
fixed by the supervisor at `a58bbb4b` (wrapped-conflict visibility via
`ConflictOf`, stronger drift tests, exact 65,536-entry scan bound,
comment move). The empty-lane identical-Publish no-op is ratified.
C2b builds on `a58bbb4b`, and its review must cover `f53d786c..a58bbb4b`.
C2b still waits for C1's review.

**2026-12-14, OL-D112: C1 `e28f0c16` under independent review.**
The read-only assessment, codec, CLI and ADR-053 are pushed, not accepted
or integrated. Review must adjudicate disclosed proof omissions, including
Superseder Rule 6, and the private Git object-store change. The empty-lane
dispatch-barrier repair belongs to C2b; C2b still waits for both reviews.

**2026-12-14, OL-D111: C2a follow-up `f53d786c` under closure review.**
OL-D110 is implemented (`ValidateFinal`, sync-only `Cleanup`, full-attribute
no-op test excluding atime). A fresh independent exact-head closure review
is running. C1 has since completed implementation (OL-D112).

**2026-12-14, OL-D110: C2a repair decisions.** Repair `372933bd`
closes R3/R4/R6/R7 and the codec notes in code. The supervisor decided
the three open contracts on the operator's behalf: R2 is within A6's
"detectable, not prevented" scope; R1's journal-free tail closes with a
sync-only explicit cleanup and an empty-lane diagnostic; R5 reads A6's
timestamp clause as "no tpatch write", excluding kernel atime on reads
(**operator to confirm**). A bounded follow-up then a fresh exact-head
review follow.

**2026-12-14, OL-D109: #25 rerun reviewed and reported.** On the
public `t3code` pin and rc1, v0.23.1's default flags now explain the
original parent drift; the features still exit 2 at the current anchor,
and the opt-in options change nothing. `t3code` `main` refuses at
`merge-in-range`. The reviewed comment is posted on #25 (kept open).
Main's two new `inventory-unreadable` advisories are slice 2a's intended
missing-owner rule, not a regression; the v0.24.0 CHANGELOG must note it.

**2026-12-14, OL-D108: C2a publisher NEEDS REVISION; integration held.**
The first independent review of `v024/c2a-publisher` at `2c962ae7`
found R1–R4 (P1: retry durability, checked-object continuity, journal
replacement and residue ownership) and R5–R7 (P2: atime, platform/mount
qualification and aliases). The package's native/race suites passed,
but four independent sync-order assertions and one atime assertion
failed on APFS. Return the package for a bounded repair, then a fresh
exact-head review. No C2b integration or long gate yet; C1 and #25
remain independent. LOG OL-D108 records all findings, caller
obligations and the rule not to weaken the timestamp/ownership
contracts silently. No code from C2a is accepted or integrated.

**2026-12-14, OL-D107: v0.24.0 unattended window dispatched.** Scope:
the #19 slices already on `main` plus #29 same-byte binding correction
(C1 assessment, C2a publisher, C2b publication, C3 readers), the
operator's priority because it blocks another team. #19 P4/slice 3 and
#20 wait for the next release. The twelve decisions taken on the
operator's behalf are in LOG OL-D107. A read-only #25 rerun on public
`t3code` runs in parallel. `WAVE_BASE` `722f6973`; window tracking on
branch `ol/v024-window`. No tag until C1–C3, CI, the old-Mac gate and
`make release-check` all pass.

**2026-12-13, OL-D106: slice 2b P0–P3 accepted for `main`.** The
operator authorized a fast-forward from `a3bda795` through candidate
`e85a4e29` and this tracking record. PR #37 was the CI vehicle; no
separate merge commit is created. No tag or release. P4, slice 3 and
native Windows qualification remain open, so #19 stays open.

**2026-12-13, OL-D105: slice 2b P0–P3 approved for an operator merge decision; not integrated.**
Draft PR #37 remains at `e85a4e29`: all five blocking jobs passed in
run `49176834250`, including the previously timed-out macOS AQ group.
The raw Windows comparison is complete (see Test Results). The next
decision is whether to fast-forward `main` from `a3bda795` to that exact
candidate. This separate tracking branch is not the merge target.

**2026-12-13, OL-D104: S7 macOS AQ timeout adjudicated as runner variance; fresh CI required.**
Run `49170693414` on `ca346b18` failed only `S7 observers (macos-latest)`:
the AQ child spent its 960 s budget inside PIB-487 with no assertion
failure. PIB-487's inputs are unchanged since green `2af990c7`; locally
it takes 51.6 s (base) vs 52.0 s (head), and Ubuntu AQ is 82.9 s vs
82.3 s. This tracking push starts a fresh complete run on code identical
to `ca346b18`; a second macOS AQ timeout is treated as real. Evidence:
`bin/gh19-slice2b-ci-ca346b18/`.

**2026-12-13, OL-D103: R2 closure APPROVED WITH NOTES; exact-head CI pending.**
Reviewer `1e3350e6` closes R2 at `b52032f0`. Its LOW SPEC wording note
is applied (refusals accept *returns* after writing resolved files;
pre-publication refresh refusals stay warnings). Remaining gate: hosted
CI on the new head, with the Windows raw log compared to `main`; then
return to the operator for merge authorization. No tag or release.

**2026-12-13, OL-D102: partial-accept refusal repair ready for exact-head gates.**
`21813ce9` returns typed refusals met after accept's first write under
`ErrAcceptAfterWrite`, keeping the blocked result, later features,
`upstream.lock` and exit 2. Red-then-green unit/workflow/CLI cases and
the reviewer's unchanged probe pass; R1 behaviour is unchanged. Push,
keep PR #37 watched and obtain one bounded independent closure.
Evidence: `bin/gh19-slice2b-partial-accept-repair/`.

**2026-12-13, OL-D101: R1 closed; partial-result regression under repair.**
Reviewer `79fe614b` closes R1 at `8a90ae00` but finds R2 (MEDIUM): the
new `acceptRes == nil` condition lets a partial accept failure with a
typed status-write slot refusal fall through to a blocked result with
exit 0 (exit 2 at `a69e681d`). The supervisor is repairing directly:
typed refusals after accept writes keep blocked classification and a
recovery attempt, under a post-write envelope that preserves the typed
exit. Evidence: `bin/gh19-slice2b-publication-closure/dbc46d09/`.

**2026-12-13, OL-D100: publication-error repair ready for exact-head gates.**
`df532b45` restores the existing recovery behavior for post-write
publication errors carrying typed refusals. The actual workflow and CLI
regressions cover both coverage artifact aliases; CLI `--reject` now
finds the preserved shadow. Pre-write refusal behavior is retained.
The narrow error-reference guard and SPEC wording are updated. Push
the repair, keep PR #37 watched, and obtain a bounded independent R1
closure verdict. Prior approval is not inferred from local passes.

**2026-12-13, OL-D99: F1/F2 closure requires a publication-error repair.**
Reviewer `6ee90ad0` closes the two targeted findings at `a69e681d`,
but its R1 identifies a new MEDIUM regression: a typed refusal nested
inside a post-write coverage publication error loses blocked recovery
state. The supervisor is repairing the error classification directly
with real workflow and CLI regressions. No approval or integration is
claimed; `49165583073` is still running. Review evidence:
`bin/gh19-slice2b-f1f2-closure/`.

**2026-12-13, OL-D98: exact-head closure review and hosted CI in progress.**
Draft PR #37 is pushed at `a69e681db6b556a28797252447fe705fc26eac63`;
run `49165583073` is still running. One fresh independent reviewer is
assigned the F1/F2 repair delta `2af990c7..a69e681d`, including the
documented subdirectory-store limitation. The repair evidence checksums
were verified, not treated as an independent verdict. This handoff is
local on `gh19/slice2b-f1f2-review-handoff` so neither the reviewed
candidate nor its CI head moves. Keep PR #37 watched while these gates
finish. Return for operator authorization only after adjudicating the
review and the exact-head CI, including the raw Windows comparison.

**2026-12-13, OL-D97: F1/F2 repaired; hosted CI and closure review next.**
Focused review `b86db5d6` (OL-D96) found two P2 gaps at `2af990c7`.
`a85d0b9e` makes accept check every record `git apply` itself reads
(forward and reverse `--numstat`) and refuse records the strict grammar
misses. `a3ef3b53` makes a slot or barrier refusal from the resolver or
accept stop `reconcile --resolve` with its own exit code, persisting
nothing for that feature and skipping later features and
`upstream.lock`. `0f5e48f2` updates SPEC. Red before green, 27 killed
mutants and targeted guards pass; evidence in
`bin/gh19-slice2b-p2-repair/`. Push to draft PR #37, then a fresh
focused closure review. No integration is authorized.

**2026-12-13, OL-D95: candidate CI complete; no integration authorized.**
Draft PR #37 is unchanged at `2af990c7`. Run `49107221428` passed the
blocking Linux, macOS and Windows jobs and both S7 observers; release was
skipped. The ten OL-D94 Windows failures did not recur. The nonblocking
#17 suite did not pass or finish all workflow tests. See Test Results.
No independent reviewer has yet approved the repaired head.

**2026-12-13, OL-D94: blocking CI passed; Windows test corrections pending hosted confirmation.**
`11911bed` passed all five blocking jobs in run `49096543558`. The
nonblocking Windows comparison with `main` (`a3bda795`, run `49030551995`)
found ten new failing slice 2b leaf cases. Test-only `64243538` corrects
their portability assumptions; no product behavior or gate changed.
The Windows workflow package also reached its 40-minute timeout, so
absence of a later baseline failure is not a pass. Inspect the next
run before requesting main authorization.

**2026-12-13, OL-D93: candidate CI registry fix; CI rerun next.**
Hosted run `49095471975` on `f37808c1` failed only `internal/gitutil`
`TestRGAS0PatchParserCallsiteInventory`, because the accept preflight's
deliberate `PathsAffectedByPatchStrict` call in `AcceptShadow` was not
registered. Every other bulk-shard package passed; `set -e` skipped the
AVP, S6, S7 and A5 shards. `76afc9a2` registers that one site (11 to 12)
with its rationale and changes no other expectation. The `gitutil`
package, gofmt and vet pass locally. Evidence:
`bin/gh19-slice2b-ci-fix/`. Push to draft PR #37 and keep its watch; the
skipped shards still need a complete hosted run.

**2026-12-13, OL-D92: narrow accept repair complete; candidate CI next.**
`f4153408` addresses N1/N2 from closure review `a9b50720`: accept now
strictly enumerates patch paths (including rename sources) and preflights
them together with copy-back targets before any Git write. Parse and
slot refusals preserve the worktree, index, feature state and shadow.
SPEC includes that path and corrects recover's observation-only,
256-finding contract. All new regressions, retained review probes, five
behavioral mutants, focused compatibility tests, guards, assets,
three-OS vet and the Windows cross-build pass. Evidence:
`bin/gh19-slice2b-accept-repair/`. The independent verdict on `e2d22a76`
is not relabeled as approval; this narrow delta was verified directly.
Push to draft PR #37 and retain its watch for hosted CI. Main integration
still requires operator review and authorization; P4 remains deferred.

**2026-12-13, OL-D91: closure review requires a narrow repair.**
Review `a9b50720` of `e2d22a76` closed eleven original findings,
but P1-3 and LOW-1 remain partly open: accept's initial forward apply
can write receipt slots, and SPEC overstates recover's observation as
admission and its bounded findings as an exhaustive list. The supervisor
is repairing those directly with preflight of patch and copy-back
targets, no-write regressions and corrected SPEC wording. The review
reproduced all 32 discriminator results and found no regression or
weakened test. Evidence: `bin/gh19-slice2b-closure-review/` (checksums
verified). PR #37 is a draft CI vehicle at `e2d22a76`; hosted run
`49090784050` is still in progress. Nothing is integrated, and P4 stays
deferred. The OL-D90 closure claims below are superseded by this review.

**2026-12-13, OL-D90: slice 2b repair returned for closure review.**
Local branch `gh19/slice2b-candidate` carries the reviewed P0–P3
unchanged, then four repairs:

- `6deea623`: native lane scan, recover and D63 order; P1-4, P1-5,
  P2-1 to P2-5 and both LOWs.
- `4b3559ed`: workspace-wide slot protection; P1-2 and P1-3.
- `703a052f`: library-boundary barrier; P1-1.
- `0a931746`: bounded gate resource use; P2-6.

On `0a931746` all 32 runs of the review's discriminators gave their
expected result. Evidence is in local `bin/gh19-slice2b-repair/`, with
`README.md` and verified `SHA256SUMS`. One existing assertion changed:
verify `--all` on a linked `.tpatch` now gets the barrier refusal, still
exit 2. Next come hosted CI on a draft `[DO NOT MERGE]` PR and a fresh
closure review. Nothing is integrated, and P4 stays deferred.

**2026-12-12, OL-D89: slice 2b P0–P3 needs revision; supervisor repair.**
Independent review of `a3bda795..ae436452` found 5 P1, 6 P2 and 2 LOW
issues (local `bin/gh19-slice2b-review/report.md`): direct library
consumers and fixed-name or recipe-target writers bypass the barrier or
slot protection; slot identity is feature-local; the lane scan follows
linked ancestors, is unbounded and can block on a FIFO; inspection can
contradict itself; and verify's invocation diagnostics are masked. P0's
decoder is kept. The supervisor repairs directly on a candidate branch,
then requests closure review and hosted CI. P4 stays deferred.

**2026-12-12, OL-D88: slice 2b P0–P3 returned for review.** Product range
`a3bda795..ae436452` contains P0 `32598822`, P1 `8ae24d4b`, P2
`b2dd3327` and P3 `ae436452`. Handoff-only `984ed68e` is not product.
P4 remains unimplemented under the authorized stopping rule. Independent
review is requested before acceptance; no product is integrated or
pushed. The implementer's unbounded barrier scan and acknowledged FIFO
swap risk, along with refusal order and slot-alias coverage, need review;
they are not accepted exceptions. Main CI `49030551995` on `a3bda795`
has completed successfully. No slice 2b hosted CI exists yet.

**2026-12-12, OL-D87: slice 2b dispatched.** The operator authorized
slice 2b. One implementer works in an isolated worktree on branch
`gh19-slice2b` from `a3bda795`, with no push, PR or release. Order: P0 R2
bounded gate decoding (own commit, differential and allocation evidence),
then P1 pending barriers, P2 slot protection (R6), P3 read-only `recipe
recover` inspection, P4 A7.5 participation preflight with typed selection
(R7/R11/R12). It may stop at a fully tested phase boundary after P0.
Writers, journals, recovery mutation, R13 and cutover stay in slice 3.
Independent review follows before any integration.

**2026-12-12, OL-D86: slice 2a accepted at `b796d1b7`.** Independent
review and candidate CI are complete. All five test/observer jobs in
PR #36 run `49018744248` passed; release was skipped. The operator
authorized a fast-forward to `main` with this tracking record, not a
tag, release or slice 2b dispatch. R2 remains the first 2b prerequisite.

**2026-12-12, OL-D85: slice 2a closure approved with notes; CI pending.**
The independent re-review of `30e7e605..bc252b41` closed R1, confirmed
the OL-D83 fixture correction and found no P1/P2 issues. Its two LOW
notes are addressed in tests and SPEC only; the reviewed production
code is unchanged. PR #36 remains a draft CI vehicle. Integration still
requires green hosted CI on the follow-up head. R2 remains mandatory
before the internal lifetime selector can be wired into slice 2b.

**2026-12-12, OL-D84: DAG-expanded reconcile admission repaired.** Closure
review `8dde7a7f` (`bin/gh19-slice2a-closure-review/report.md`) returned
NEEDS REVISION. It closed P1-1, P1-2, P2-2, LOW-1, LOW-3 and the
supervisor repairs, but R1 kept P2-1 open: owner admission ran before
`PlanReconcile` added transitive hard parents (including superseded
parents), so foreign recipes on added parents were consumed and written,
and the CLI's dirty-tree exit masked the refusal. Direct repair
`bc252b41e3ee4d1fe960ba9478dfdb106c9c1005` admits the final planned set.
Each planned slug passes the stored owner check, and any feature folder
whose decoded `status.slug` claims a batch member under another folder
name refuses. The SPEC reconcile paragraph names both rules. Evidence
(`bin/gh19-expanded-admission/`): the old code fails exactly the six new
workflow refusal scenarios and four CLI cases (explicit/default ×
clean/dirty, exit 2, zero provider requests, unchanged tree), while the
controls pass. A member-check mutant and an alias-check mutant are
caught, the targeted workflow/CLI reconcile, DAG and owner selectors
pass, and the four OL-D83 CI failures pass. Assets, ROC S0, S7 AP and
prepare S5 SPEC readers pass, along with native/Linux/Windows vet, the
CLI build and diff checks. R2 (LOW, unbounded `ApplyRecipe` operations
allocation in `recipeassess` lifetime gate detection) is deferred as a
mandatory prerequisite before any 2b production wiring. It must not
restore the old scanner or impose strict grammar on legacy recipes. A
fresh closure check over `30e7e605..bc252b41` is required before
integration.

**2026-12-12, OL-D83: ownerless reconcile fixture repaired.** Candidate CI
`49013328522` on `fa914721` failed four `internal/workflow` tests
(`TestROCS6GateOnLegacyFallsThroughWithoutAuthority`,
`TestROCS0LegacyGateOnExpectationHasLaterPhaseOracle`,
`TestROCS0RuntimeGoldens/phase2-legacy-rejected`,
`TestUpstreamedConfirmationGateBlocksUnconfirmedOperationMatch`). All use
`buildOperationUpstreamedCandidateFixture`, whose recipe omitted
`feature`; the SPEC contract correctly refuses a missing owner. The
fixture now names its own slug, matching the OL-D78 and OL-D81 fixture
repairs. No product, golden or guard changed; the golden pins no recipe
bytes. Local Go was deferred because the closure reviewer held the mutex;
hosted CI on the new head is the validation. The closure review target
(`e66df3e0..30e7e605`) needs a follow-up check covering this test-only
delta before integration.

**2026-12-12, OL-D82: repaired slice 2a submitted for closure.** Product
repair `30e7e605747c5fac74dd96215c85353f21e3994d` is committed. The four
original frozen-guard failures, raw-arm guard, ROC scope guard and owner
regressions pass again on committed bytes
(`bin/gh19-strong-repair-committed.log`). A fresh independent closure
review is requested for `e66df3e0..30e7e605`, including all supervisor
repairs. PR #36 remains a draft CI vehicle, not permission to merge.

**2026-12-12, OL-D81: direct slice 2a repair ready for closure review.**
The supervisor stopped the duplicate revision task before it made edits
and repaired both no-write defects on the candidate checkout. Whole-tree
refusal tests include Git metadata and retry diagnostics; compatibility
controls and all 15 targeted mutants pass. The earlier P1 guard repairs
are retained. Nothing is integrated: fresh closure review and full
candidate CI remain required. Main CI `49000051432` on `e66df3e0` is green.

**2026-12-12, OL-D80: slice 2a needs revision.** The independent review
found 2 P1 (both already repaired in OL-D77/OL-D78), 2 P2 and 2 LOW.
Reconcile consumes a foreign recipe and persists state (P2-1), and
generated implement writes a raw response before refusing a foreign owner
(P2-2). A revision implementer is working from candidate `1e933b22`;
closure review follows. `origin/main` remains `e66df3e0`.

**2026-12-12, OL-D79: slice 2a apply help kept inside AVP-010.** The
repaired candidate passed CI's first shard, then failed AVP-010 because
slice 2a added an owner paragraph to `apply --help`. The paragraph is
removed (SPEC keeps the contract); cutover must restore it through a
reviewed AVP-010 projection. Later CI shards and closure review remain
pending. `origin/main` remains `e66df3e0`.

**2026-12-12, OL-D78: slice 2a candidate CI regressions repaired.**
Candidate run `49004558547` exposed five failures from slice 2a in
unchanged guards and fixtures. In `3d6d98d7`, the execution body returns
to `runApplyExecuteChecked`, the S5 state fault moves after the owner
preflight (with a new preflight control), and the V2 fixture names its
owner. Targeted tests pass; full hosted CI and closure review of the
supervisor repairs remain pending. `origin/main` remains `e66df3e0`.

**2026-12-12, OL-D77: slice 2a guard regression repaired, candidate only.**
The committed product fails PIB-214's closed store-method inventory,
despite the implementer's earlier passing report. The supervisor has
added the exact two-method reader registration and sensitivity checks.
The targeted validation now passes; independent review and hosted
candidate CI remain pending. The candidate branch
is `gh19/slice2a-candidate` in the tracking worktree. `origin/main`
remains at `e66df3e0`; no acceptance, release or cutover is claimed.

**2026-12-12, OL-D76: slice 2a in independent review.** Product commit
`b55ec97a` on `gh19-slice2a-owner-lifetime` (worktree
`~/.t3-fork-preview/worktrees/tpatch/t3-8cd83c35`) checks the requested
recipe owner before side effects on every identified consumption path and
adds an internal read-only lifetime selector with no public caller. Its
handoff commit `003fec2b` is excluded. A fresh review is dispatched;
nothing is integrated.

**2026-12-12, OL-D75: slice 1b accepted at `0d103b56`; slice 2a is next.**
Both recipe assessment commands are on `main`, read-only and unreleased.
All four review notes are addressed. The old CI failure is closed:
baseline `48989410792` and candidate `48992510051` passed the blocking
jobs. The Windows refusal ran natively; Windows snapshots and writers
are not qualified. Slice 2 does not enable publication.

**2026-12-12, OL-D73/D74: slice 1b approved with notes; main CI repaired.**
The independent review approved `52d195f7` with four LOW notes (L1
static no-write guard, L2 transitive S5 pin, L3 SPEC/help rows, L4
unsupported-host test). Main CI had failed since `3d4e5c11` because
`internal/recipereceipt` imported `internal/intent` (AVP-134);
`cfbba1fd` replaces the import with a parity-tested copy of the slug
grammar. Slice 1b integrates after hosted CI passes on every shard.

**2026-12-12, OL-D72: slice 1b in independent review.** Six commits
through `52d195f7` on `gh19-slice1b` (worktree
`~/.t3-fork-preview/worktrees/tpatch/t3-e1b38836`) add the read-only
manual and historical-adoption assessments. Its handoff edit is excluded
from integration; guard-test edits need sensitivity review. Nothing is
integrated.

**2026-12-12, OL-D71: slice 1a integrated; slice 1b is active.** The
independent review approved `c0583761` with two LOW reason-code notes;
N1–N5 and F1 are closed. The reviewed chain landed at `3eb96b74`, and
`4bf8ccfb` corrects both notes with regression tests. No released code
path calls the library. Slice 1b adds the immutable plan and read-only
assessments, not a writer.

**2026-12-12, OL-D70: slice 1a rev-3 in closure review.** Rev-3
`c0583761` on `gh19-slice1a-rev3` (worktree
`~/.t3-fork-preview/worktrees/tpatch/t3-023dcd9f`) fixes N1-N5:
tilde short names, schema-directed parse bounds, stderr overflow,
ladder rows 2/6 and the 1b path-length doc obligation. A fresh closure
review is dispatched; nothing is integrated.

**2026-12-12, OL-D69: slice 1a closure review needs revision.** Closure
review of `bac24f67..ec707242` closed F2-F12 and the LOW items and
confirmed the OL-D68 config policy, but found a P1 regression (NTFS short
names containing `~` in BASE or EXT are admitted, so the proof can claim
false absence), a P2 parse-time heap amplification (about 854 MiB peak for
an 8 MiB recipe) and three LOW items. Report: local
`bin/gh19-slice1a-closure-review/report.md`. Rev-3 is being implemented on
top of `ec707242`; nothing is integrated.

**2026-12-12, OL-D68: slice 1a revision in closure review.** Revision
commits `b97996a1`, `149f7628` and supervisor commit `ec707242` on
`gh19-slice1a-rev2` (worktree `~/.t3-fork-preview/worktrees/tpatch/t3-3ba8a1af`)
address F1-F12. Operator decision: injected Git configuration is stripped
like released tpatch, not refused; only repository, object-store and
history redirects refuse. A fresh closure review is dispatched; nothing
is integrated.

**2026-12-12, OL-D67: slice 1a needs revision.** Review of `bac24f67`
found seven P1 and five P2 defects (false B-side absence through Unicode
aliases, unverified or ambiguous Git tree evidence, slot comparison and
historical receipt validity, inherited Git environment, unrepresentable
names, late caps, ladder ordering and exit classes, Windows test
coverage). Report: local `bin/gh19-slice1a-review/report.md`. A revision
is being implemented on top of `bac24f67`; nothing is integrated.

**2026-12-12, OL-D66: slice 1a returned; review dispatched.** The
codec/proof library is commit `bac24f67` on `gh19-slice1a` (worktree
`~/.t3-fork-preview/worktrees/tpatch/t3-c399076e`), unintegrated. A fresh
independent review adjudicates its 13 recorded ambiguity resolutions
before it is merged onto `main` and before slice 1b assessment wiring.

**2026-12-12, OL-D65: host snapshot prerequisite approved.** Independent
closure review approved `2cfb33c5`, closing both native-open findings.
This is an unused library, not assessment, publication or full #19 delivery.
Slice 1a is still active in its existing worktree. Its returned commit must
be independently reviewed before assessment integration.

**2026-12-12, OL-D64: native-open revision ready for closure review.**
The snapshot now retains plain directory descriptors and uses native
held-parent `openat` with no-follow/nonblocking flags, not `os.Root` opens.
The two review counterexamples have explicit controls: a FIFO installed
after directory acquisition must not block, and a leaf symlink must refuse
before the post-open hook or a content read. Targeted tests, vet, build and
cross-compilation pass again. No caller or writer has been enabled.

**2026-12-12, OL-D63: host snapshot review needs revision.** Go's rooted
wrappers do not preserve the exact no-follow/nonblocking semantics assumed
by the candidate. A directory replaced with a FIFO can block reacquisition;
a final symlink can be followed before later checks refuse. Replacing the
wrappers with native held-parent opens; no assessment/writer uses this code.

**2026-12-12, OL-D62: host snapshot prerequisite ready for review.**
`internal/recipeinventory` now captures bounded regular-file bytes and
absence, holds directory identities, and rechecks file identities, modes,
contents and membership before returning reportable bindings. It creates
no files and grants no mutation authority. Linux/Darwin adapters are present;
other platforms explicitly refuse. macOS package tests, vet and CLI build
pass; Linux/Windows compilation is not native qualification. No CLI is
wired. Slice 1a remains independent and in progress.

**2026-12-12, OL-D61: implementation resumed, not complete.** Slice 1a
remains active in its existing isolated worktree. The supervisor is adding
the independent read-only, bounded host-artifact snapshot prerequisite in
`internal/recipeinventory`; it does not depend on the pending codec and
does not enable a command or writer. Existing rooted readers do not meet
all of A7's no-follow, parent-identity and hard-link requirements.
Review of both prerequisites must precede assessment wiring. The accepted
Windows cutover restriction and the four downstream fixture requirements
remain gates, not completed evidence.

**2026-12-12, OL-D60: #19 slice 1a dispatched.** Slice 1 is split: 1a is
a leaf library (strict recipe decoder, v1 receipt codec, `rp_` token
helpers, literal-plus-ordered proof at B, executor parity test) with no
CLI or behavior change; 1b adds the inventory, committed/live
classification, plan and read-only assessment commands. 1a is in an
isolated worktree on `gh19-slice1a` from `91b4fe9a`; code review follows.

**2026-12-12, OL-D59: Amendment 7 ACCEPTED at rev-4.** The operator
approved Q1-Q3 as recommended, including removal of the recorded/applied
manual repair route at cutover and deferring the default manual cutover
until Windows writer qualification. Implementation proceeds in A7.6 slice
order; slice 1 (strict codec, immutable reader, proof, read-only
assessment) is next. No release, downstream write or #20/#29 work.

**2026-12-12, OL-D58: Amendment 7 rev-4 ready for operator vote.** The
closure review closed findings 12 and 13; all thirteen are closed. A7.7
Q1-Q3 await the operator's answers. Contract review only, no runtime proof.

**2026-12-12, OL-D57: Amendment 7 rev-4 ready for closure review.** The
proposal now compares both receipt slots to the captured commit before
typed verify selection and preserves each unchanged output's original file
identity throughout publication and recovery. No production changes.

**2026-12-12, OL-D56: Amendment 7 rev-3 needs revision.** The review
closed findings 9–11 and the R4 note; findings 1–8 remain closed. Before
an operator vote, specify how typed verify detects a substituted receipt
and how the journal validates an unchanged output without replacing it.

**2026-12-12, OL-D55: Amendment 7 rev-3 ready for fresh review.** Rev-3
answers OL-D54's three findings: a receipt committed at H must match its
live file before any route treats the slot as absent; an empty lane admits
readers without attesting the previous writer's cleanup sync; and a landed
target with failing static checks keeps its released V10 row without
consuming a receipt. No policy accepted; no production behavior changed.

**2026-12-12T06:09Z, OL-D54: Amendment 7 rev-2 needs revision.** The
fresh review closed all eight OL-D52 findings and found two HIGH and one
MEDIUM gap (numbered 9-11 in LOG). A7.7 was not yet ready for a vote.

**2026-12-12, OL-D53: Amendment 7 rev-2 ready for fresh review.** The
eight findings have proposed remedies and discriminating fixture rows.
The draft explicitly puts loss of the recorded manual repair route and
slot-presence-based verify persistence refusal in the operator questions.
Neither policy is accepted; no production behavior changed.

**2026-12-12T05:59Z, OL-D52: Amendment 7 needs revision.** Independent
review found five HIGH and three MEDIUM contract gaps. The supervisor is
revising the draft before a fresh review; no acceptance vote or production
implementation yet. The numbered findings are recorded in LOG.

**2026-12-12, OL-D51: post-release #19 dispatch.** The operator requested
the legacy PRD status correction and #19. The PRD now records OL-D25.
Draft and independently review the ADR-013 amendment for #19 before
production changes. Neither v0.23.1 nor ADR-024 accepted the recipe
payloads, new manual checkpoint, or V10 reader policy.

**2026-12-12T01:54Z, v0.23.1 SHIPPED; OL archived (OL-D50).** The GitHub Release
[v0.23.1](https://github.com/tesseracode/tesserapatch/releases/tag/v0.23.1)
was published by tag CI `48904308150` at 2026-12-12T01:49:49Z; its body matches the
CHANGELOG section. Gated `8122c472`, tag commit `f15d1618`. The terminal
OL handoff is archived byte-for-byte in `docs/handoff/HISTORY.md` under
**2026-12-12T01:54Z - GH #25 A6 historical-closure options — SHIPPED v0.23.1**, including the Amendment 6 (OL-D14) and ADR-024 A10
(OL-D16) operator answers. #25 stays open for the reporter's rerun. The
legacy-adoption research is complete (ADR-024 amendment ACCEPTED,
OL-D25); its implementation needs a new dispatch.

## Active Task

- **Task ID**: v0.24.0 — GH #29 same-byte binding correction (plus #19 slices on `main`)
- **Milestone**: Post-v0.23.1
- **Description**: Implement the accepted ADR-024 A1–A11 correction
  contract in slices C1 (read-only assessment), C2a (kind-generic A6
  publisher), C2b (publication and recovery) and C3 (binding-only
  readers), review each, then release v0.24.0 (OL-D107).
  WAVE_BASE `722f69737daa01425c796bf403843a31584bd7f0`.
- **Status**: In Progress (OL-D147); guarded validation. Guidance `be7af017`, C1 `d9d999ad`, C2a `a58bbb4b`, C2b `2cc027c2` and C3 `78eff79c` accepted. #25 rerun reviewed and commented (OL-D109). #19 P4 and slice 3 deferred; #19 remains open.
- **Assigned**: 2026-12-14

## Session Summary

OL-D147: follow `bin/v024/runner-review-rev17/report.txt` from the
original `bin/v024/runner-work-rev17/` only, with no retries.

OL-D146: rev17 samples time after reading each timestamp and rechecks
slot identity before judging a hold. Review offline before any host use.

OL-D142: rev16 approved for one attached attempt after installation
and preflight. Existing SSH only. Keep local tracking off main.

OL-D141: independent review must resolve the rev15 process-start
uncertainty and confirm all ADR-052 controls for this delivery.

OL-D140: R5 approved. Prepare a new runner with the bounds in LOG.
Independent review before any deployment. No main pushes during the run.

OL-D139: the native Windows rerun closed the six new test failures.
Land the reviewed product with tracking only. No release claim.

OL-D138: compare actual slot metadata, use fresh filesystem stats and
pin unsupported alternate-path refusals without changing the product.

OL-D135: the recipe parent help distinguishes read-only recipe
assessment from correction publication and recovery. No behavior change.

OL-D134: accepted and archived the guidance and parity fix. Parent
help still describes the old build-wide restriction on publication.

OL-D133 preserves A6 and all earlier digests, adds the exact v0.24
guide section and six whole-guide hashes, and tests the inverse change.

OL-D132: candidate notes, release pin and mutation cases updated. SPEC
distinguishes recipe and correction transactions. All guides add the
same assessment, inspection, prospective authority and recovery guidance.
The parent `recipe --help` still describes no lane mutation without
scoping that claim to recipe work. Follow the specific `recipe recover`
and `feature patch correct-bindings` help for correction recovery.

OL-D131 closes C3 and starts release integration on a separate branch.

OL-D130 separates the HEAD check from per-feature observation capacity
and preserves typed limits during ancestry confirmation.

OL-D129 closes F3a and narrows F3b to two observation-limit defects.

OL-D128 rechecks body readability as well as headers, and records
missing objects observed through ancestry diagnostics.

OL-D127 returns F3a and F3b for a focused supervisor repair.

OL-D126 moves the C3 repair to review. Object bodies are hash-checked
on first read; rechecks compare headers and repeat ancestry queries.

OL-D125 returns C3 for snapshot and binding repairs: pending lanes,
`satisfied_by` ancestry, Git objects, manifest/patch consistency, ordinary
parent source and owner, final identity and early refusals, and recorded
landing and scope in dependency output. See LOG for the individual cases.

OL-D124 moves C3 (`5305fecd`) to independent review against C3-1..C3-7.

OL-D123 accepts C2b at `2cc027c2` (review `d91a3d47`, R1 closed) and
dispatches C3 with supervisor decisions C3-1..C3-7 (informational,
barrier-gated, zero-write, binding-only readers).

OL-D121/122 replace inferred overlap with a single capture for ownership
and reconstruction. R2 and N1 are closed; only R1 needs a verdict.

OL-D120 records the C2b closure verdict (NEEDS REVISION at `7ddd48bb`)
and the supervisor repair `098acdfb`: one session proof allowance with
typed `limit-exceeded`, and discard bound to the reviewed prepared
observation. A fresh closure review decides C2b.

OL-D119 moves the C2b repair to independent review. Only the original
plan may authorize clearing proved-owned evidence after input drift;
the repair makes no change to publication authority.

OL-D118 records the C2b review and the decision to retain ADR-024 A6
explicit clearing. The supervisor fixed F1/F3/F4; F2 goes back to the
implementer, then a fresh exact-head review.

OL-D117 records C2b completion, implementer evidence and autonomous
choices, and moves to independent exact-head review before C3.

OL-D116 records C1's closure verdict (NEEDS REVISION at `527dce22`), the
supervisor's bounded fixes at `d9d999ad`, C1 acceptance, the twelve
adjudications, barrier decision C2b-1, the C2b base merge `d90f3f88`
and the C2b dispatch.

OL-D115 records C1 repair `527dce22` and dispatches its independent
closure review.

OL-D114 records C1's NEEDS REVISION verdict (two blocking findings, eight
high, one medium), decides assessment hosts, `.tpatch/` patch scope and
trailer grammar, and returns the repair to the C1 implementer.

OL-D113 records the C2a closure verdict (APPROVED WITH NOTES at
`f53d786c`), ratifies the empty-lane identical-Publish no-op, records
the supervisor's F1–F4 fixes at `a58bbb4b` and the C2b obligations.

OL-D112 records C1's implementation and dispatches independent exact-head
review, with its disclosed proof gaps explicitly unaccepted. OL-D111
dispatched the C2a closure review at `f53d786c`; main CI `49233578041`
passed all five blocking jobs on `722f6973`.

OL-D110 records the C2a repair at `372933bd` and decides R1 (sync-only
explicit cleanup), R2 (within A6 scope, full validation by consumers)
and R5 (atime excluded as a kernel read effect; operator to confirm).

OL-D109 reviews the read-only #25 rerun, posts the hedged comment and
classifies main's new `inventory-unreadable` advisories as the slice 2a
missing-owner rule (diagnostic only; a v0.24.0 release-note item).

OL-D108 records C2a's independent NEEDS REVISION verdict at `2c962ae7`
and returns R1–R7 to the implementer. No C2a source is integrated.
Repair scope stays inside `internal/receiptpub/`; future C2b work must
carry the review's explicit ownership, full-recheck and lane-barrier
obligations. Literal atime and install-primitive qualification failures
must be reported as blockers, not hidden by weaker assertions.

OL-D105 completes the CI and raw Windows comparison after the R2 closure
and SPEC clarification. No product or test changes were needed.

OL-D99 records the independent NEEDS REVISION verdict at `a69e681d`.
OL-D100 repairs the sole new MEDIUM directly. The reviewer closed F1 and
the targeted F2 routes; that does not approve the subsequent R1 repair.

OL-D98 verifies the pushed head, clean candidate and the OL-D97 evidence
manifest. CI and a fresh focused review can proceed independently.
The earlier NEEDS REVISION verdict is unchanged until the reviewer
decides whether these repairs close both findings.

OL-D95 verifies the OL-D94 corrections against the hosted Windows log.
The PR head is unchanged; the local handoff on `gh19/slice2b-ci-handoff`
is not part of the CI evidence.

OL-D94 compares the actual Windows full-suite logs rather than job
conclusions. Two new fixtures failed during setup and eight positive
controls failed after the slot protection assertions had passed. The
remaining candidate-only leaves are two Git attribute cases already
seen before 2a. Results are incomplete past the workflow package timeout.

OL-D91 records the independent closure verdict on `e2d22a76`: eleven
original findings closed, P1-3 and LOW-1 partly open. OL-D92 repairs the
two residual findings in `f4153408` with accept's missing
forward-apply/copy-target preflight, no-write regressions and recover's
SPEC wording. The retained review probes pass on the fix. The original
review's 32 evidence reruns matched; it found no regression or weakened
test. Hosted CI on the new candidate is next, not main integration.

OL-D90's four repairs on `gh19/slice2b-candidate` remain in place:

- Barrier and recover now share one bounded native lane scanner.
- Receipt-slot protection spans the workspace; OL-D91 adds the missed
  subprocess writer in accept's forward apply.
- Every exported store and workflow writer, listing and phase entry checks
  the barrier first.
- Lifetime gate classification has flat costs for the reviewed shapes.

The supervisor reran the review's own probes and mutants (32/32 as
expected), with a Windows simulation and whole-package runs outside
`cli`/`workflow`. Six returned decisions are settled in the LOG entry;
none needs an operator choice.

Slice 2b returned at a coherent pre-P4 boundary. The supervisor verified
the commit inventory, clean implementation checkout and handoff-only
delta, read the four evidence summaries, and requested a fresh review.
The implementation remains in the isolated `gh19-slice2b` worktree;
this candidate checkout now carries its product and the supervisor repairs.

Slice 2a now has independent closure approval (`bc252b41`). The
supervisor addressed the review findings as follows:

- Reconcile checks the input directories before planning, then checks the
  full planned set, including added hard parents and directories that
  claim a member's slug, before any batch member's writes. CLI admission precedes Git
  preflight and provider probing. Default expansion uses directory names,
  not `status.Slug`; no-work errors alone are deferred to preserve the
  existing dirty-tree diagnostic. Read-only `--preflight` and
  `--check-applied-only` do not acquire a recipe-owner prerequisite.
- Generated implement admits each decoded response before validation,
  retries or raw logging. All raw retry diagnostics are buffered until
  admission completes and discarded on an owner refusal. Same-owner and
  undecodable/fallback runs retain their numbered diagnostics.
- Lifetime gate classification uses the legacy `ApplyRecipe` decoder,
  preserving duplicate/case-variant operation keys and slice reuse.
  Added consumer mode/bytes/owner and permanent-refusal-latch tests.
- Added direct status refusal, provider-contact, whole-batch, malformed
  and stale coverage precedence controls. Whole-tree refusal comparisons
  cover bytes, modes, identity, membership and modification times, including
  `.git`. Read-only reconcile comparators cover `.tpatch` artifacts only.
- Kept all existing source guards intact. The decoder helper lives outside
  `RunImplement` so its frozen raw-producer branch remains the AST oracle;
  the existing reconcile evidence fixture now names its legitimate owner.

The legacy PRD status correction is complete. Accepted ADR-013 Amendment 7
defines the two recipe receipts, immutable-base proof, read-only assessment,
five-output manual transaction and receipt-aware V10 behavior. Its Q1–Q3
policy choices were approved (OL-D59); implementation is not complete.
The following records the earlier contract reviews. Review of `5819d20b` needed revision
(OL-D52); rev-2 addresses its eight findings. Committed/live classification
precedes base selection; the journal has a private complete-set validator;
P6 binds the stale-marker read; auto-apply propagates owner refusal before
prepare; immutable slots are protected; persistence/repair costs are
explicit; all four issue-pin fixtures must reach evaluated V10 passes.
The review of rev-2 closed those eight and found three more (OL-D54);
rev-3 binds committed receipt slots to live ones, separates reader
admission from the writer's cleanup-sync acknowledgement, and keeps the
released landed static short-circuit V10 row (OL-D55).
Rev-3 review closed those findings; rev-4 specifies the two remaining
cases and their positive/negative controls, R12 and R13 (OL-D56/57).

v0.23.1 shipped (OL-D50). Archive receipt: HISTORY prefix 1,560,501
bytes, SHA-256 `31a5ef44d568011208fc81181e31bee2b572da1ab337f7422d1caf9061ba4432`, unchanged; appended block 33,769
bytes, SHA-256 `447b5461ac7bd1c60820042cc043460acf38e370243eca07f88a1da574b6204e`; HISTORY after 1,594,270 bytes, SHA-256
`29864718c6942b8ba50b14bbf0b710776ccf6a5dc1fea2562e25def1cf149275`.

## Current State

OL-D148: attached session `rev17-gate` started 05:24:43 UTC. Inspect
`bin/v024/runner-work-rev17/hosted-rev17/` and `bin/v024/supervisor-rev17/`
on return. Require final results and cleanup before release-check.

OL-D144: attached gate ended 01:26:12 UTC. Receipts under
`bin/v024/runner-work/hosted-rev16/` and `bin/v024/supervisor-rev16/`.
Use `bin/v024/runner-work-rev17/` for the new local delivery.

OL-D142: no outstanding runner findings. Approval is not admission.

OL-D141: offline dry plan only. Existing SSH for approved validation
only; no T3 pairing. Main observer rerun pending.

OL-D140: validation Mac reachable by existing transport. Main macOS
observer not assigned a runner; retry on unchanged SHA when possible.

OL-D139: hosted source `b1c67f4394d46a884eeb26f36c0339b912090811`
is the intended serial gate input. Check containment on `origin/main`
and the separate main push run. No current-window gate has run.

OL-D135: candidate on `release/v0.24.0`. Base CI `49233578041`
passed; compare Windows inventory against job `151463001996`.

OL-D134: `release/v0.24.0` fast-forwarded locally to `be7af017`.

OL-D133: local release guidance and historical guards pass. The release
branch remains at `1536e25e` pending independent review.

OL-D132: release-facing delta only, on the separate candidate baseline.
The historical A6 option schema references still name v0.23.1.

OL-D131: the accepted product head is `78eff79c`. `origin/main` still
names the release window base `722f6973`. Prior status follows.

`main` contains slice 2b P0–P3 (`a3bda795..e85a4e29`) plus this
tracking record: bounded gate decoding, pending-transaction barriers,
receipt-slot protection (including accept's record preflight and typed
post-write refusals) and read-only `recipe recover`. It enables no
receipt writer and adds no `--json` schema. PR #37 was the CI vehicle;
the commits are integrated by fast-forward.

`main` carries v0.23.1 plus the accepted contract, host snapshot reader,
recipe/receipt codec, literal proof and the two read-only assessments.
`recipe adopt` assesses against the recorded base; it does not install a
receipt. No new release, receipt writer or typed verifier.
Slice 2a adds requested-owner checks and the internal read-only lifetime
selector. Draft PR #36 served only as the CI vehicle; the accepted commit
is included by fast-forward, not by a separate PR merge commit. The
primary checkout's unrelated WIP was not changed.
Docker Desktop and OneDrive remain quit on the old Mac after the OL-D42
hygiene; restarting them is the operator's call.

## Files Changed

OL-D146: private runner and evidence in `bin/v024/runner-work-rev17/`.
Only tracking changed in the release-state checkout.

OL-D142: tracking only; review evidence in `bin/v024/runner-review-rev16`.

OL-D141: private runner and evidence under `bin/v024/runner-work/`;
tracked changes limited to CURRENT and LOG.

OL-D140: tracking only, private runner evidence outside tracked sources.

OL-D139: CURRENT, HISTORY, ROADMAP and supervisor LOG only.

OL-D138: `internal/receiptslot/correction_test.go` and
`internal/recipereceipt/{correction_git,correction_trailers}_test.go`,
plus tracking.

OL-D136: `internal/bindingcorrect/repair_test.go` and tracking only.

OL-D135: `internal/cli/recipe_assess.go`, `recipe_assess_cli_test.go`
and `recipe_recover_cli_test.go`, plus the four tracking documents.

OL-D133: CLI tests `prepare_s7_ap_dangling_test.go`,
`recipe_identity_doc_delta_test.go`, `verify_closure_options_doc_delta_test.go`
and tracking only.

OL-D132: CHANGELOG, SPEC, all six embedded guides (Claude, Copilot,
Copilot prompt, Cursor, Windsurf and generic), `assets/assets_test.go`,
`assets/recipe_authority_parity_test.go`,
`assets/verify_closure_options_parity_test.go` and this handoff.

OL-D130: recipereceipt `gitread.go`, `gitread_commit.go`,
`gitread_test.go` and ADR-053.

OL-D128: recipereceipt Git reads and correction observations, protocol
and bindingcorrect regression tests, SPEC and ADR-053.

OL-D126: `5305fecd..6f510e73` changes bindingcorrect readers and host
metadata helpers, recipereceipt Git observations, bindingcorrect and CLI
tests, SPEC and ADR-053.

OL-D125 changes tracking only (LOG, CURRENT and ROADMAP).

OL-D124: C3 `2cc027c2..5305fecd` changes 18 files: bindingcorrect reader
(new `reader.go`, `reader_view.go`, tests; `bindingOnly` in assess and
evidence), CLI status/doctor/DAG/deps and `correction_readers*.go`,
recipereceipt pending/lane scan and tests, receiptslot, SPEC, ADR-053.

OL-D123 updates LOG, CURRENT and ROADMAP only.

OL-D122: `2cc027c2` changes bindingcorrect assessment, discard, report,
and continuity tests, SPEC and ADR-053. Tracking remains on `ol/v024-window`.

OL-D120 updates LOG, CURRENT and ROADMAP. `098acdfb` changes
bindingcorrect (assess, discard, graph, publication, report and tests)
and receiptpub (recover, correction_prepared and its test).

OL-D119 updates LOG, CURRENT and ROADMAP. C2b `7420b53d..7ddd48bb`
changes 19 files across bindingcorrect, receiptpub, recipereceipt, CLI,
SPEC and ADR-053, including the new prepared-correction reader.

OL-D118 updates LOG, CURRENT and ROADMAP. On `v024/c2b-accept`,
`7420b53d` changes SPEC, bindingcorrect assessment/publication and its
lock-boundary test, the capture comment, and the CLI barrier/AVP tests.

OL-D117 changes CURRENT, LOG and ROADMAP. C2b `7daf9366` changes 34 files
across bindingcorrect, cli, recipereceipt, receiptpub, receiptslot, SPEC
and ADR-053; no release assets or tracking docs changed in that branch.

OL-D116 changes CURRENT, LOG and ROADMAP. Supervisor commit `d9d999ad` on
`v024/c1-assess` changes 16 files: `internal/bindingcorrect` (evidence and
build tags), `internal/cli` (Rev16 pin, build tags, a doc duplicate),
`internal/gitutil/recipe_authority_s0_pi12_test.go`,
`internal/recipereceipt/correction_git{,_test}.go`, SPEC and ADR-053.
Merge `d90f3f88` on `v024/c2b-base` adds no edits.

OL-D115 changes CURRENT, LOG and ROADMAP only. Unintegrated C1 repair
`a705a7c0`/`527dce22` changes 28 files on `v024/c1-assess`.

OL-D114 changes CURRENT, LOG and ROADMAP only. The repair brief is
session-local (`files/v024-c1-repair-brief.md`); its decisions are in LOG.

OL-D113 changes CURRENT, LOG and ROADMAP in this tracking checkout. The
notes fix `a58bbb4b` on `v024/c2a-publisher` changes
`internal/receiptpub/{errors,publish,fsys,request,doc,repair_test}.go`
and adds `closure_notes_test.go`.

OL-D112 changes CURRENT, LOG and ROADMAP only in this tracking checkout.
Unintegrated C1 changes are on `v024/c1-assess`: `internal/bindingcorrect/`,
subject/correction files in `internal/recipereceipt/`, the feature-patch
CLI registration and new command/tests, SPEC, ADR-053 and the ADR index.

OL-D109 changes CURRENT, LOG and ROADMAP only. The #25 comment text is
the untracked `bin/v024/gh25-comment.md` in the primary checkout.

OL-D108 changes CURRENT, LOG and ROADMAP only in this tracking
checkout. C2a's unaccepted candidate has 24 new files under
`internal/receiptpub/` on `v024/c2a-publisher` at `2c962ae7`;
the repair stays on that branch. The reviewer left no tracked edits.

OL-D100 changes `SPEC.md`, the existing workflow accept/reconcile source,
workflow/CLI admission-refusal tests and the publication source guard.
OL-D99/100 tracking changes CURRENT, LOG and ROADMAP. Evidence is local
under `bin/gh19-slice2b-publication-repair/`.

OL-D98 changes only CURRENT, LOG and ROADMAP. No repair source, prior
evidence, CI configuration or remote ref changes in this transition.

OL-D95 changes only CURRENT, LOG and ROADMAP. Raw evidence is retained
under `bin/gh19-slice2b-ci-close/2af990c7/`.

OL-D94: `internal/recipereceipt/pending_test.go` and
`internal/store/slot_protection_test.go`, plus CURRENT, LOG and ROADMAP.

OL-D93's `76afc9a2` changes only
`internal/gitutil/recipe_authority_s0_pi12_test.go`, registering the
accept preflight call site; its tracking commit changes CURRENT, LOG and
ROADMAP.

OL-D91/92 record the review and repair in CURRENT, LOG and ROADMAP.
Product repair `f4153408` changes only `internal/workflow/accept.go`,
new `internal/workflow/accept_slot_test.go` and `SPEC.md`.

OL-D90 changes 86 files in the four repairs (`c321e159..0a931746`):
`SPEC.md`, `internal/{candidate,cli,gitutil,recipeassess,recipeinventory,recipereceipt,store,workflow}/`
and the new `internal/receiptslot/`. Over `a3bda795..0a931746` the
docs (outside tracking), Makefile, CI, scripts, assets, intent, cmd and
module files are unchanged. Existing-test changes:

- One assertion changed, in
  `internal/cli/verify_all_test.go` `TestVerifyAll_TpatchDirUnstattable_ExitsTwo`.
- Signature-only updates in candidate `execute_test.go`, store
  `features_index_render_test.go`, `manual_test.go` and `unapply_test.go`,
  workflow `recipe_owner_test.go` and the frozen
  `TestRGAS0EditResolvedPathPrecedence`.

The OL-D90 tracking commit changes only this file, `docs/supervisor/LOG.md`
and `docs/ROADMAP.md`.

OL-D88 changes only `docs/handoff/CURRENT.md`, `docs/supervisor/LOG.md`
and `docs/ROADMAP.md` in this tracking checkout. The separate P0–P3
candidate changes 35 files across `SPEC.md`, `internal/recipeassess/`,
`internal/recipereceipt/`, `internal/store/`, `internal/workflow/` and
`internal/cli/`; its exact inventory is `git diff --name-only
a3bda795 ae436452`. Review must not mistake that candidate for main.

After OL-D81, the remaining changes were the owner field in the workflow
reconcile evidence fixture (OL-D83), final-set admission in
`internal/workflow/reconcile.go` and its workflow/CLI regressions (OL-D84),
and four more cases in `internal/workflow/reconcile_owner_test.go` plus
clarified DAG scope in `SPEC.md` (OL-D85).

OL-D81: `SPEC.md`, `internal/workflow/{implement,recipe_owner,reconcile,retry}.go`,
`internal/workflow/{recipe_owner,reconcile_owner}_test.go` (the latter new),
`internal/cli/{cobra.go,recipe_owner_test.go,reconcile_evidence_cli_test.go}`,
`internal/recipeassess/{lifetime.go,lifetime_test.go}` and the two
handoff/log tracking files. No new store method, public verification
schema, CLI flag, help/golden delta, dependency or publication path.

`docs/prds/PRD-legacy-migration-adoption.md`,
`docs/adrs/ADR-013-verify-freshness-overlay.md`,
`docs/handoff/CURRENT.md`, `docs/supervisor/LOG.md` and `docs/ROADMAP.md`.
The host prerequisite adds `internal/recipeinventory` (snapshot,
native-open adapters and tests).
Slice 1a adds `internal/recipereceipt` and simulator/executor parity.
Slice 1b adds `internal/recipeassess`, the CLI commands, pinned committed
reads and pure store/workflow staging helpers; see SPEC's “Recipe
identity assessment” section. No writer is wired to the new plan.

## Test Results

OL-D148: install and preflight passed. After fresh admission, checks
1–7 passed. At 05:33 UTC command 04 was running, with assets passing.
The full gate has not returned.

OL-D147: independent 330/330 offline executions, five red/green cases,
68 timing decisions and four terminal guards passed. No host verdict yet.

OL-D146: five race cases failed on rev16 and passed on rev17. All 330
offline executions passed. Local suite-01 recorded +3 pageouts and
+23,811 swapouts after quiet admission, not validation-host telemetry.
The dry plan did not execute. The replacement attempt remains unused.

OL-D144: rev16 install, preflight and checks 1–7 passed. Gate failed
before the first test backend spawned. Cleanup reported no unresolved
processes. Require regression coverage for concurrent stage publication.

OL-D142: independent offline validation 324/324, no skips or retries.
Approval and material manifests verified. No gate result yet.

OL-D141: 324 offline executions passed. Dry install did not execute
or read live main. All 46 material hashes verified.

OL-D140: both no-op lane cases, journal tail and CLI scratch controls
passed at the exact candidate. Main Windows: no new failures.

OL-D139: `49638374360` passed all five blocking jobs. Windows
receiptslot and recipereceipt both passed; the nonblocking suite still
has eight failing packages, with no unexplained new names.

OL-D138: nine native focused tests passed. Darwin and Windows vet,
build, formatting and diff checks clean. Windows execution pending.

OL-D136: Ubuntu job `152801245538` failed the host-path expectation.
Both focused path test groups passed locally after repair; Darwin and
Linux vet, native build and formatting passed. Await replacement CI.

OL-D135: both new assertions failed on the old text. After repair, 36
focused CLI passes, native vet, build, help and formatting clean.

OL-D134: independent Darwin arm64 review, 92 top-level passes without
failure or skip. Native build, vet, formatting and diff checks clean.

OL-D133: five failures before repair, then all seven historical and
new projection tests green. 14 CLI and 26 assets passes overall, no
failures or skips; build, vet, formatting and release extraction passed.

OL-D132 (Darwin): full assets (26 top-level), targeted workflow (11),
CLI (44, including release script fixtures), four intent document guard
rows, gofmt, affected-package vet, native build and diff check passed.
Rechecked changelog and release-note tests after final edits. Canonical
`scripts/release-notes.sh v0.24.0` extracted exactly the new section;
preamble and all earlier sections are byte-identical. Separate CLI
dangling-doc run: 6/6 passed on baseline, 1/6 after guide edits. Logs,
extracted notes, help and normalized hashes: `bin/v024/release-surfaces/`.

OL-D131: 18 independent passes, no failures or skips; real SHA-256
boundary fixture verified drift and feature-local limits. Darwin only.

OL-D130: both protocol regressions red then green. 119 passes on
`78eff79c`, including both reviewers' real-Git limit cases, no failures
or skips. Native vet and CLI build passed.

OL-D129: reviewer `924e7bd8` reports 34 passes and two failing
capacity cases (R1/R2).

OL-D128: 167 passing top-level executions on `b1d3fb17`, no failures or
skips, including all 19 original and closure reviewer cases. See LOG.

OL-D127: independent review ran 82 passing tests and four failing
scratch cases for the two remaining object-availability gaps.

OL-D126 (implementer): seven regression groups red before repair; 244
passing executions including the original nine reviewer cases on the
repair, no failures or skips. Four vets and build passed. Darwin arm64
runtime only.

OL-D125: 430 independent passes and one platform skip recovered; 21
additional passes and seven failed probes. All eight mutations caught;
85 compatibility comparisons matched and 17 positive controls passed.

OL-D124 (implementer, clean `5305fecd`): 2,027 top-level passes, no
failures, three expected skips; vet/build on four platforms clean; C3-7
BASE vs HEAD comparison identical over 14 commands. Not yet reviewed.

OL-D123 (independent review `d91a3d47`, clean `2cc027c2`): 429 passes,
no failures or skips; native vet, build, gofmt and diff checks clean.
Darwin arm64 only.

OL-D122: status and manifest swap cases failed before repair, then
refused before locks with the journal retained. On clean `2cc027c2`,
808 targeted passes including repeats, no skips or failures. See LOG.

OL-D120 (supervisor, clean `098acdfb`): the same 22 serial invocations
as OL-D119 exit 0; 8,937 passing test/subtest executions including
repeats, three expected skips. Four repair mutations go red. Independent
closure review remains outstanding.

OL-D119 (implementer evidence): all 22 invocations at `7ddd48bb`
succeeded, including AVP-141 and the tracked-source guards. 8,917 passing
test/subtest executions including repeats, three skips. See LOG for the
evidence location; independent review remains outstanding.

OL-D118 supersedes OL-D117's tracked-source guard evidence. The reviewer
reproduced AVP-141 on clean `7daf9366`; the supervisor reproduced it too.
The new tests fail as expected for all three removed/narrowed-check
mutations (M6, M6b, M12) and pass with the checks intact. Review details,
skips, limitations and the clean-commit evidence requirement are in LOG.

OL-D117 (implementer evidence, not independent): 8,771 passing
test/subtest executions including repeats, three skips, no final failures.
Full requested packages, CLI shard, guard families and receiptpub race
completed; formatting, diff check, four-platform vet and build passed.
See LOG for skip identities and evidence paths. No native Linux or
power-loss qualification.

OL-D116 (supervisor, `d9d999ad`, Go lock, `-p=1 -count=1`): `fam-cli`
family 766 pass; shard-1-equivalent CLI 3,069 pass, 1 pre-existing skip;
SPEC-reading guards 333; targeted guards 69; `./internal/gitutil` full ok;
recipereceipt 719, bindingcorrect 121, receiptslot 65, recipeassess 506,
assets 660; docs guards; gofmt, diff check, vets (native, Linux, Windows,
FreeBSD) and build pass. Merge `d90f3f88`: vet, build and
`./internal/receiptpub` pass. OL-D116 (closure review `bd62e678`,
`527dce22`): previous harness 63/63; two CI-red guards; 18 golden checks
match.

OL-D115 (C1 implementer, `527dce22`, not independent): previous review
harness 63 pass, 0 fail; packages, targeted CLI and SPEC-reading guards,
formatting, vets (native, Linux, Windows, FreeBSD) and builds pass.

OL-D114 tracking: `git diff --check` and the four documentation guards pass.
OL-D114 (independent C1 review, `e28f0c16`): 1,510 existing tests pass;
63 independent probes, 34 pass and 29 fail (blocking). Darwin build, vet
and formatting pass. No CI, Linux or Windows run.

OL-D113 tracking: `git diff --check` and the four targeted documentation
guards passed (this also clears OL-D112's deferred guard run).
OL-D113 (supervisor, `a58bbb4b`): native and race each 318 pass, 0 fail,
1 intentional skip; gofmt, diff check, native/Linux/Windows vet and CLI
build pass; four reverted mutations each failed the new tests.
Closure review (`f53d786c`): 304/0/1 native and race; codec probes
10/0/0 before and after reverting two detected mutations.

OL-D112 tracking: `git diff --check` passed; targeted documentation
guards deferred (Go lock busy, exit 75, no tests executed).

OL-D112 (C1 implementer, `e28f0c16`): 58 bindingcorrect, 693 recipereceipt,
258 targeted CLI, 1159 SPEC-reading CLI, 75 workflow guards and 660 assets
tests passed, no skips/failures. Formatting, native vet/build, Linux vet
and Windows build passed. Independent review remains required.
OL-D111 (C2a implementer, `f53d786c`): native and race each 304 pass,
1 expected skip. Main CI `49233578041` passed all five blocking jobs.

OL-D110 (implementer, `372933bd`): native and race 271 pass, 0 fail,
1 platform skip; vets, build and Android/iOS selection pass. Two
exact-source contract probes failed pending OL-D110 decisions.

OL-D109: no product tests. The supervisor compared all paired
v0.23.1/main JSON reports (identical apart from the two owner
advisories) and reproduced both owner-less targets read-only (exit 2 on
both binaries). Tracking-only validation: `git diff --check` and the
documentation guards (see the commit).

OL-D108 (independent C2a review at `2c962ae7`): native and race
package runs each reported 202 passes, zero failures and one intentional
platform skip. Formatting, CLI build and Darwin/Linux/Windows vet
passed. Independent retry probes failed four sync-order assertions and
one APFS atime assertion. These negative probes block acceptance.
No native Linux, power-loss, hosted candidate CI or full-gate evidence
is claimed. Reviewer evidence: `bin/v024/c2a-review/report.txt` in the
review checkout.

OL-D108 tracking-only validation: `git diff --check` and the targeted
ACL135, A6T48, ROCON and RecipeAuthorityPublicParity documentation guards
passed through the shared Go lock. No product tests were rerun by the
supervisor during this dispatch.

OL-D105: all five blocking jobs passed at `e85a4e29`; macOS S7 AQ
passed in 61.682 s. The #17 nonblocking Windows suite exited 1 with
615 distinct failing names across the same eight packages as on `main`
(636 names). The two candidate-only names are the historical Git attribute
cases; none is new since `2af990c7`. The workflow package timed out at
40 minutes; 23 unobserved baseline names do not establish fixes.
Evidence: `bin/gh19-slice2b-ci-close/e85a4e29/`.

OL-D100: new unit/workflow/CLI publication cases reproduce the regression
on old production code, then pass. The 91-test focused run retains
pre-write, publication, accept, golden, barrier and documentation coverage
with no skips. Final portable JSON assertions and ROCS0 guards pass.
Native/Linux/Windows vet, native build and Windows test cross-builds pass;
no new native Windows runtime proof or full local suite is claimed.

OL-D97 (local, `0f5e48f2`): new gitutil, accept, reconcile workflow and
CLI route tests fail on `2af990c7` and pass on the repair; 27 mutants
killed. Targeted and wider reconcile/resolver families, parser
inventory, S7 central-executor, barrier, doc (ACL135, A6T48, ROCON) and
asset guards, gofmt, `git diff --check`, native/Linux/Windows vet and
build pass. Whole packages, S6/S7 suites and make gates were not run
locally; hosted CI is pending.

OL-D95: `internal/recipereceipt` passed on Windows; `internal/store`
completed with only known failures. No recurrence of the ten corrected
leaf failures. The same eight packages failed as on `main`; the only two
extra names also failed before slice 2a. The workflow package again
timed out at 40 minutes, so eleven absent baseline failures are not
counted as fixes.

OL-D94: all five blocking jobs passed on `11911bed` (release skipped).
For `64243538`, focused native receipt/store tests, native and Windows
vet, Windows test cross-compilation, native build and gofmt pass. A
cross-build does not execute the Windows cases. See
`bin/gh19-slice2b-ci-close/` for exact inventories and local test output.

OL-D93: hosted run `49095471975` (ubuntu, `f37808c1`) failed only
`TestRGAS0PatchParserCallsiteInventory`; its later shards did not run.
After `76afc9a2`, `go test ./internal/gitutil -count=1`, gofmt and vet
pass locally under the shared lock (`bin/gh19-slice2b-ci-fix/`).

OL-D91 narrow-repair evidence is in `bin/gh19-slice2b-accept-repair/`.
Before the product fix, 25 of the 28 new leaf cases failed and three
controls passed. After it, the focused run passes all 42 top-level tests,
including all 28 new leaf cases; the review's three N1 probe tests (four
leaf cases), source guards and the assets package also pass. Five targeted mutants
(omit patch targets, omit copy targets, omit rename sources, move
preflight late, swallow parse errors) are killed behaviorally by the
new shipped tests. Native build, darwin/Linux/Windows vet, Windows
workflow-test cross-build and gofmt pass, serially under the shared
lock. No whole CLI/workflow package or make gate was run locally.

OL-D90, on `0a931746`, ran serially under the shared lock. Evidence is in
local `bin/gh19-slice2b-repair/`.

- **Discriminator driver:** all 32 runs gave their expected result
  (`verify/results.json`); the tree was clean before and after.
  - Probes: 11 top-level tests, 31 subtests.
  - Public CLI, decoder parity and guards; host-flag-only red.
  - Windows simulation: 75 tests, 62 pass and 13 skip as intended.
  - Write sinks and open deadline.
  - Legacy-allocation red and eight killed review mutants. `m-drop`
    survives by design, because P1-1 gates `RemoveFeature`.
  - Phase selectors: 68 top-level tests, 657 subtests.
  - Frozen CLI, PIB, AVP and workflow controls.
  - gofmt, darwin/Linux/Windows vet, build and the Windows cross-build.
- **Report size:** 4,113 and 16,384 residue names give 328,304 and
  328,305-byte reports, against 698,493 and 1,876,509 B on `c321e159`.
- **Repair evidence:**
  - `p1-1/`: 12/12 guard mutants killed; 150 consumer cases red before
    the repair.
  - `r2/`: the first guard pass failed, then the rerun passed after a
    product fix.
  - `p0/`: 18/21 resource mutants killed and 3 equivalent.
- **Whole-package runs (`packages/`):** all pass.
  - `./assets` and `./internal/{intent,receiptslot,recipereceipt,recipeinventory,recipeassess,gitutil,candidate,store}`,
    with the shard-1 skip, in 135 s.
  - Their 44 AVP/S6/S7/A5 tests that compile on darwin.
- **Not run locally:** whole `cli`/`workflow` packages, the gate and
  native Windows. Slice 2b has no hosted CI yet.

Main CI `49030551995` completed successfully on `a3bda795`, confirmed
after the P0–P3 return. Slice 2b has no hosted CI yet. Its implementer
reports targeted tests, native/Linux/Windows vet, build and formatting
passing, with 16/28/26/38 mutants killed across P0/P1/P2/P3 and
red-before-green evidence. Summaries and raw logs are under
`bin/gh19-slice2b/p{0,1,2,3}/` in the primary checkout. Those claims
await independent review; no full local suite or platform qualification
is implied.

The exact final candidate `b796d1b7` passed all required hosted jobs
(run `49018744248`). As on baseline `e66df3e0`, the Windows job's
nonblocking full suite exited 1; there were no candidate-only failing
test/subtest names. Raw comparison: `bin/gh19-slice2a-ci-close/` in the
primary checkout. This does not qualify Windows writers.

Closure evidence: `bin/gh19-slice2a-closure-rereview/report.md` in the
primary checkout. The reviewer reproduced the four OL-D83 fixture failures
and confirmed their fix. Of 16 mutations, nine were caught by existing
tests and four more by review probes. The remaining three were judged
equivalent or unreachable in normal operation. OL-D85 promotes those four
probe cases to permanent tests: each passes normally and fails with its
corresponding mutation (K05, K13, K14, K15). Targeted workflow/CLI tests,
asset parity, formatting and CLI build passed (`bin/gh19-slice2a-review-notes/`).

OL-D81 validation used the primary checkout's `bin/.go-test-lock` for
every Go invocation, `GOFLAGS= GOENV=off GOMAXPROCS=1 GOTOOLCHAIN=local
GOPROXY=off`, `nice -n 10`, serial `-p=1`, and uncached tests. Evidence
paths below are relative to the primary checkout, not the candidate:

- Before production edits, `bin/gh19-strong-repair-red.log` reproduced
  foreign generated-response writes (including an earlier invalid retry)
  and foreign reconcile batch persistence.
- Owner/lifetime controls pass before and after mutation testing.
  `bin/gh19-strong-repair-mutants/{results.json,*.log}` records commands
  and source hashes. All 15 runtime mutants fail assertions, not builds:
  M02/M04/M10/M14, L03/L04/L05/L07, reconcile batch and CLI admission,
  generated admission, early diagnostic writes, owner fallback/retry,
  and the original lifetime gate decoder.
- `bin/gh19-strong-repair-final.log`: targeted workflow, CLI, gitutil,
  store, recipeassess, assets and intent tests all pass (25.885, 40.998,
  3.421, 0.346, 10.774, 0.372 and 5.217 seconds respectively). Exact command:

  ```sh
  go test -p=1 -count=1 -timeout 1200s ./internal/workflow ./internal/cli ./internal/gitutil ./internal/store ./internal/recipeassess ./assets ./internal/intent -run '^Test(RecipeOwner.*|Lifetime.*|Retry.*|Pure.*|GenerateWithRetry.*|Generator.*|LegacyInMemoryRetry.*|RunImplement.*|Reconcile.*|RunReconcile.*|RecipeAssess.*|JSONObject.*|RGAS[0-5].*|PrepareS5.*|AVP.*|RecipeReceiptSimulatorMatchesExecutor|RecipeAuthorityPublicParity|ROCS0ScopeGuardSensitivity|ACL135.*|A6T48.*|S7PIB419ProviderSuccessFailureRetryHaveNoRawSink|S7PIB420PureGeneratorRetryConstructionGuardAndWrongInput)$'
  ```

- Native `go vet -p=1` for recipereceipt, recipeassess, store, workflow
  and cli, the same Linux/amd64 and Windows/amd64 cross-vet, CLI build,
  changed-file gofmt and `git diff --check` pass. The protected
  ADR/ROADMAP/HISTORY/CHANGELOG/CI/Makefile/allowlist/intent/assets/scripts/
  module files have no diff from `e66df3e0`.
- Development failures were fixed without weakened assertions: the
  inline admission decoder confused the existing raw-arm AST guard;
  no-work admission preempted dirty-tree diagnostics; the evidence
  fixture lacked an owner; an initial test insertion had a misplaced
  brace. The final commands above were run after all corrections.
- Main run `49000051432` finished successfully on `e66df3e0`. No local
  full suite or wave gate, external provider/downstream work, native
  Linux/Windows qualification or writer/concurrency qualification was
  performed. CLI provider tests use only a loopback mock.

Slice 1b: the local targeted package, CLI, guard, parity and build
checks passed. All six previously surviving non-equivalent mutations
are now detected. Hosted candidate PR #35 (`48992510051`) passed every
required job, including Linux/macOS test shards and the native Windows
blocking steps. The nonblocking Windows full suite exited 1 (#17);
`internal/recipeassess` passed there, exercising refusal only.

Slice 1a: integrated package tests, simulator/executor parity, package vet
(macOS plus Linux/Windows cross-vet), CLI build and formatting pass. Neither
the short-name enumeration nor cross-vet substitutes for native NTFS tests.
Hosted CI failed on `3d4e5c11` and `cb7bcffd` at AVP-134 (OL-D74); the
repair `cfbba1fd` passes `./internal/intent`, `./internal/recipereceipt`
and five slug-drift mutants locally. Its hosted run `48989410792` passed
all five jobs, including the previously unreached shards.

Host snapshot prerequisite: `go test -p=1 -count=1
./internal/recipeinventory`, package vet, and `go build ./cmd/tpatch` pass
under the shared Go lock. The same package compiles for Linux/amd64 and
Windows/amd64; Windows currently exercises an explicit unsupported-reader
path, not a qualified reader. `gofmt` and `git diff --check` pass. The
fault controls distinguish a replaced open inode even when its pathname
is restored, refuse a link installed between inspection and open **at**
the native open, and reject directory-to-FIFO replacement without blocking.
These were rerun after replacing the stdlib rooted wrappers (OL-D63/64).
No full suite, native Linux/Windows run or writer qualification is claimed.

For the PRD and proposed amendment, A6-T48 public parity, the
anchored-citation ledger, contract anchors and the ACL135 documentation
guards pass under the shared Go lock, rerun for rev-4. The first 8,337
ADR lines (accepted material) remain byte-identical. No runtime proof or
downstream fixture qualification is claimed. The initial ACL135 G6 hit caught
wording that put an absent recipe and an owner mismatch in one row;
the draft now separates the two stages. No test or guard was weakened.

For the previous tracking-only close, the OL-D49 gate (`make
wave-close-check`, 40/40) on `8122c472` and tag CI `48904308150` are the
v0.23.1 evidence.

## Next Steps

0. **v0.24.0 window (OL-D107/147).** Main observer passed. Use
   independently approved rev17 for one guarded serial gate at +10 with
   `WAVE_CLOSE_TEST_LANES=0`. Require PASS before `make release-check`.
   The notes include OL-D109's recipe-owner rule and `inventory-unreadable`
   advisory. Items 3–4 wait for the next release. #25 follow-ups
   (`merge-in-range` on empty-diff merges; single-direct-child
   explanation) are unscheduled.
1. **2a is complete (OL-D86).** Keep the selector internal and retain the
   owner-before-consumption guarantees when adding new consumers.
2. **2b P0–P3 is complete (OL-D106).** Verify hosted CI on the pushed
   `main` commit. Release timing is a separate operator decision.
3. **2b P4 — still unimplemented.** Wire A7.5 participation preflight
   and typed selection together, retaining snapshot rechecks. Pin
   R7/R11/R12, 1.6/1.2 reports, released no-use shapes, A6 precedence,
   no partial persistence and exact old `VerifyRecord`/schema mirrors.
4. Keep slice 3 (writers, journals, recovery mutation and R13) separate.
   Native platform qualification, offline downstream fixtures and cutover
   remain outstanding. #20/#29 and #18 retain their order.

## Blockers

OL-D147: rev17 approved. Require fresh host admission and actual PASS.
Dec 16 UTC: open 04:51, capture before 12:14,
admit before 12:27; tail 16:42, hard stop 16:57. Authorization expires
17:00 UTC (09:00 Pacific). No tag or release comments.
If the original staged receipt is
missing and its exact bytes cannot be reconstructed, preserve the journal
for manual investigation. Stale resume must still refuse.
Zero-write means no tpatch write; kernel atime on reads is excluded
(OL-D110 R5, operator confirmed at OL-D140). Native Linux and macOS
failure injection passed; no physical power-loss qualification.

The #19 recipe contract is accepted (OL-D59). Writers stay disabled until
their recovery, readers and runbook ship together.
The v0.24.0 window (OL-D107) authorizes the #29 receipt writer on
Linux/macOS only after C2a/C2b review; no downstream writes.

## Context for Next Agent

- The archived OL handoff holds the Amendment 6 and ADR-024 operator
  answers and the rev15 runner history.
- Old-Mac gate evidence for `8122c472` is local and untracked in
  `bin/v023-gate/host-evidence-rev15-seal5-gate/` (manifest SHA-256
  `758be665…0330`).
- Stage explicit file paths; every commit includes the Copilot trailer.
- CI's test job runs its shards under `set -e`: one failing shard hides
  every later one. Check the run after every push to `main`, and run
  `TestAVPSourceScans` (`./internal/intent`) whenever a package gains an
  `internal/intent` import (OL-D74).
