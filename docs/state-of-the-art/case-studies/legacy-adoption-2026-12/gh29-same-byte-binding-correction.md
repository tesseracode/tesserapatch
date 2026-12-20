# GH #29: same-byte binding correction

## Proposal for review: recovering when the two bases disagree

**Status: draft implementation for review.** Historical `correct-bindings` retains its refusal.
The separate `feature patch pinned-binding CHILD OLD SUCCESSOR` command attests a *single
prospective hard edge* at a full release commit, not a new historical generation for OLD.
It is for the case where a maintained successor has its own reachable, provable landing.

The draft shares one 64 MiB proof budget across the entire structural
closure. The separate decision comparison is not part of the stored
receipt. A structural plan ID does not identify an approved decision.
Every hard dependency must be direct. A recorded `satisfied_patch_id`
rules out direct satisfaction even when `satisfied_by` is empty.

```sh
# In a disposable, self-contained full-history checkout at $pin:
tpatch feature patch pinned-binding "$child" "$old" "$successor" --pin "$pin" --statement "$why"
# Review proof.Nodes, SharedPaths, the old bases, and the rationale; copy the plan ID.
tpatch feature patch pinned-binding "$child" "$old" "$successor" --pin "$pin" --statement "$why" --accept "$id"
tpatch feature patch pinned-binding "$child" "$old" "$successor" --pin "$pin" --statement "$why" --check
```

**Evidence for review:** identify the contract the child consumes; cite the successor and
child code, and preferably an exact-pin behavioral test or signed release review in the
statement. The statement is a human claim, not a signature or a test result. Tpatch
independently checks the pin's committed status and manifests, original hard row, declared
supersession, every current hard ancestor's generation, landing order, forward/reverse patch
checks and recipe gates/postimages. It requires the child patch to reverse-apply at the pin
and at least one path shared by the successor and child with matching blobs and modes on
both sides of the handoff. Inspect the reported paths: byte continuity alone does not
establish behavioral substitutability or that the entire successor is unchanged at HEAD.
Unsupported graphs/recipes refuse. A prior generic blocked reconcile for a transitive
applied ancestor is retained in the report only if its target strictly precedes that
ancestor's independently proved baseline. It is not marked resolved.

**Persistence:** immutable input objects, a 16 MiB committed-recipe limit (other recipe
readers retain 8 MiB), and at most 16 proved features. Acceptance writes a Git blob,
then verifies HEAD and creates `refs/tpatch/pinned-bindings/<pin>/<child>` in one ref
transaction. An interrupted writer may leave an unreachable blob, not a partial
receipt. Identical reruns do not rewrite the ref. A conflicting slot refuses. The reader
reproves the same inputs and compares the stored bytes; it does not trust a copied
report. The custom ref is local unless explicitly transferred. No automatic release
policy, general parent substitution, historical V10/E4 repair, or signature is implied.

### Read-only evidence contract (internal draft, no CLI)

The private `reviewedPinnedPreview` implementation accepts decoded
inputs. CLI framing and dispatch remain proposed, not shipped.

The first production step would answer **which exact decision matches
this substitution?** It must not answer whether anyone authorized it.
Neither the structural receipt nor a successful comparison alone suffices.

**Inputs.** Require child, old parent, successor, rationale and exactly one
explicit pin, decision SHA-256 and positive byte length. Reuse the selection
validation and `readDecisionInputs` of `compare-decision`. Reject repeated
selections, caller proofs and any slot flags (including `--accept=` and
`--check=false`) before repository access. Never infer selection from input.
Read three canonical review/decision records (1–65536 bytes each, each
followed by LF), then a canonical request (1 byte–8 MiB, optional single
terminal LF, EOF). Keep the original bytes for the comparator. For the
join and digest only, take a view excluding that one LF. Reject double LF,
standalone requests, `plan`, `reproduce`, variants and missing child results.

**Capture.** Resolve the repository once and use that root throughout.
Extract the builder before the entire slot-dependent tail of `pinned.go`.
Never call `PinnedSlot`, even with publication disabled. Independently
enforce the existing 1–`MaxReceiptFileBytes` bound on the canonical
structural image. Preserve legacy bytes, IDs, verdicts, limits, acceptance
and recheck behavior. No writes to repository, refs, index, worktree or
metadata; ADR-053 isolated scratch is permitted and must be cleaned up.

Count all child nodes and all hard rows targeting the original within
that child **before** filtering by generation. Require exactly one of
each. Reject either indirect marker (`satisfied_by`, `satisfied_patch_id`)
and indirect declarations. Match generation, patch and recipe digests
against the freshly captured original entry. Join pin, child, original
slug and generation, and successor to the decoded request. The proposed
substitution cannot supply missing historical ownership.

**Accounting and replay.** For this first version accept only the default
8 MiB file ceiling. Reject elevated overrides; do not pass an elevated
effect budget into capture. This restriction is local to the new preview,
not standalone assessment or comparison. Preserve the separate pinned
recipe exception. Allocate one `rr.NewBudget()` per operation; require
that same non-nil instance through capture and `CompareEffectDecisionWithBudget`.
No reset, fallback or retry. The comparator charges the three records and
exchange charges the canonical request; do not charge them again for the
join. Successful consumption must equal the sum of independently measured
capture and replay charges within 64 MiB.

**Outcome.** Use a separate `tpatch/reviewed-pinned-preview-result/v1`
with overall `Status`, diagnostic `Reason`, optional `Comparison` (present
iff run, both finding lists intact) and optional `Identity` (match only).
Usage, framing and input I/O errors exit 1 before comparison, without a
result. A framed but invalid request or wrong stage is a preflight refusal;
the comparator adjudicates canonical review records and their links.

| Condition | Overall status | Comparison | Exit |
|---|---|---|---|
| Invalid request, structural or historical join refusal | `refused` | absent | 2 |
| Capture lacks evidence or exhausts its allowance | `unavailable` | absent | 2 |
| Replay finds contradictions, even alongside unknowns | `contradiction` | retained | 2 |
| Replay unavailable without contradiction | `unavailable` | retained | 2 |
| Replay matches but endpoint verification fails | `freshness-refused` | match retained | 2 |
| All stages succeed | `match` | match retained | 0 |

Preserve typed causes during extraction; failure to complete a stage is
not evidence of contradiction. After a match, reopen the same resolved
root and use **the new handle** for both `CheckHistory()` and `HeadCommit()`.
Require the selected pin again. This checks endpoints, not continuous HEAD
stability or atomicity. No unsuccessful path returns an identity.

**Identity.** `effectBytes` adds the version; the exact envelope schema
is `tpatch/reviewed-pinned-preview/v1`. Use this field order:

```go
rr.DigestOf(effectBytes("reviewed-pinned-preview", struct {
    Preview  pinnedProof
    Request  rr.Digest
    Decision rr.Digest
}{freshProof, canonicalRequestDigest, selectedDecision}))
```

Freeze the v1 nested proof encoding, including rationale, field order,
ordered slices and nil versus empty representation. Exclude repository
location, slot state, clocks, diagnostics and usage counters. The selected
decision links both reviews; replay checks candidate tree, structural,
scope, evidence, child scope and binding claims. This identity is neither
a legacy plan ID nor an alternative input to `--accept`.

**Implementation gates.** Require independently constructed golden bytes,
length and digest, identical across checkouts, reruns and optional LF;
changed rationale or valid selection must change identity. Cover direct
and transitive ownership, duplicate children and conflicting rows, both
indirect markers, crossed selections, relinked stale evidence, unavailable
objects, endpoint drift, exact capacity and one-byte exhaustion in each
phase. Verify legacy round trips, structural image and file boundaries,
scratch cleanup, unchanged repository images on refusal and success, and
identical outcomes with absent, matching, conflicting or unreadable slots.
Any future acceptance or recheck would require fresh proof and comparison
plus separate authorization. No receipt migration or writer is proposed.

### Historical finding and rationale

`correct-bindings` includes the tree comparison in the existing mismatch blocker, including
when reported through a child. It reports counts and up to eight changed paths within the
patch and recipe targets, with before/after modes. No plan is authorized by this comparison.
A downstream retest of `895bad68` found a case outside the accepted
[ADR-053](../../../adrs/ADR-053-same-byte-binding-correction-implementation.md) contract.
The child's patch and recipe passed their own proofs. Its hard parent did not: the
generation's base `G` differed from the producer base `P` identified by the status and
landing evidence, and `G` was not an ancestor of the pinned head. Both commit objects
existed locally. Their trees differed on 18 paths, including product code. Fetching more
history is not a remedy for a demonstrated difference between two commits.

**Decision requested:** keep `correct-bindings` blocked here. Retain the read-only assessment
of the **parent**, not an option to accept the child's refusal. Distinguish three outcomes:

| Evidence at the pinned head | Disposition |
|---|---|
| An object or unique exact landing is missing, or history cannot be trusted | Report precisely what is missing. Restore genuine history and reassess; no plan. |
| Both bases exist and have identical full trees but different commit IDs | Report tree equivalence, not ancestry or capture provenance. No automatic substitution. |
| Both bases exist and trees differ | Report the changed paths and modes within the patch/recipe footprint and the count outside it. Unknown or unbounded reads mean unknown scope, not an empty intersection. No same-byte plan. |

Use the existing inventory, local-history checks and proof limits. Record full commit and
tree IDs, the pinned head and generation, the unique landing and its parent, raw patch
and recipe digests, and exact parent-generation bindings. Compare from immutable Git
objects, not the current worktree. Run patch and recipe independently against the actual
landing predecessor and compare their resulting product bytes, paths and modes to the
landing. Report what passed separately from what remains unproved. A successful replay,
even on both bases, cannot tell us which commit originally produced the generation.

**Recovery when the historical claim cannot be proved:** retain the old generation and
its failed verdict. Propose a *new prospective baseline* for the maintained parent only.
It must name a reachable commit and its actual prerequisite generations; reproduce its
declared effects there from independently reviewed patch and recipe evidence. If that
requires adapting the product, use an ordinary, reviewed new landing. If no product
change is needed, do not manufacture one: a new non-historical baseline receipt would
require separate ADR approval before a writer or reader can use it. It would attest only
to the new baseline, never to `G == P` or to the original capture. If neither route has
sufficient evidence, stop. A maintainer release exception is not a proof artifact.

For any future receipt, bind the reviewed plan to all inputs above and list affected
children for review, not automatic rebinding. Re-prove under the publication lock;
changed inputs refuse. Preserve the old manifests, trailers, recipes and patches;
publish once without overwrite. Each affected child needs its own assessment on the new
baseline. Historical `verify`, including E4, must return the same verdict before and
after publication. No existing release pin is qualified by this design.

**Acceptance fixtures for the implementers:** cover a missing object versus a present
side-branch commit; equal trees with different ancestry; different trees with changes
outside the footprint versus a mode-only change inside it; and a clean child whose
parent proof fails. Check that the assessment writes nothing and offers no acceptance
plan in all five cases. Before approving a writer, also require a genuine new baseline
with complete proofs, refusal on changed inputs or conflicting evidence, an identical
second run with zero writes, and unchanged historical verification and dependent records.

## 1. Status, date, base, build and scope

**Status:** Research complete; contract inputs proposed, not accepted.
**Date:** 2026-12-10. **Track:** OL R29.
**Base:** `57068039e4619d270f273f3e6dcdfa77f19cc2aa`.

The single source build reports **`tpatch dev`**, not `tpatch v0.23.0`:
the requested plain `go build` does not inject release version metadata.
The production-source comparison against tag `v0.23.0` was empty for
`cmd`, `internal`, `assets`, `go.mod` and `go.sum`. This is a pinned
v0.23.0-source experiment, not a downloaded release-binary experiment.
Build environment: Go 1.26.5, darwin/arm64; fixture Git: 2.55.0.
Binary SHA-256:
`0eb93df5d2677ba6fec13316c09cca9cd042fe1e1987438b877dc2b4a0d0f1de`.

Six synthetic repositories reproduce the four requested mechanisms plus
an edited-hash control and the empty-dependency-snapshot case. No downstream
repository was available. Downstream byte counts, hashes, landings and
operator actions are issue-reported facts, **not independently verified**.
Nothing here authorizes a receipt writer, migration, history rewrite,
changed verify verdict or downstream write. ADR-024 and the legacy
migration PRD are unchanged.

**Result:** ordinary same-byte recording does not refresh generation
recipe/dependency bindings. A descendant can inherit a stale hash without
independently proving it. An explicit live A-to-B parent replacement does
not change the child's historical snapshot. Verify can pass despite those
gaps; it can also fail on separate provenance/landing checks. A different
canonical byte stream can append generation 2 without repairing the
same-byte problem. These results agree with the current policy [C01-C08].

## 2. Method and evidence

### Commands and controls

All scratch below is relative to this worktree. The retained executable
fixture script is the complete setup, command ordering and input-writing
recipe; its command transcript records exact arguments, exits, stdout and
stderr. Commands shown with `$SCRATCH` do not identify a machine.

```sh
SCRATCH="$PWD/bin/ol/r29"
git fetch origin
git switch -c ol/r29-research 57068039e4619d270f273f3e6dcdfa77f19cc2aa
git rev-parse HEAD
gh issue view 29 --comments > "$SCRATCH/issue29.txt"
gh issue view 29 --json number,title,body,comments > "$SCRATCH/issue29.json"
GOMAXPROCS=1 nice -n 10 go build -p=1 -o "$SCRATCH/tpatch" ./cmd/tpatch
"$SCRATCH/tpatch" --version
git diff --quiet v0.23.0 57068039e4619d270f273f3e6dcdfa77f19cc2aa \
  -- cmd internal assets go.mod go.sum
go version -m "$SCRATCH/tpatch"
nice -n 10 python3 "$SCRATCH/reproduce.py" run05
python3 "$SCRATCH/summarize.py" run05
python3 "$SCRATCH/validate.py" run05
```

The checkout commands ran before scratch creation; `mkdir -p bin/ol/r29`
preceded the issue reads/build. For reproduction, use a fresh output name
instead of `run05`: the script refuses to overwrite an existing directory.
Reuse the existing binary; only one build was performed. The script and
its inputs are included in the evidence bundle below.

Each repository is initialized locally, with system/global Git config
disabled and synthetic commit identity. No remote is configured. Setup
uses `tpatch init`, `tpatch add --slug <slug> "Synthetic <slug>"`, explicit
nonempty `spec.md` and `exploration.md`, and explicit-path Git staging.
No provider is configured. Product files are ordinary mode-0644 text.
Git author/committer dates are fixed; tpatch's actual metadata timestamps
are not fabricated or normalized. Thus Git/manifest IDs can differ on a
rerun; the invariant assertions, not cross-run timestamp equality, decide
success.

The substantive commands are:

| Case | Exact operation sequence after fixture setup |
|---|---|
| A | `tpatch record parent --files parent.txt`; reserialize the recipe with `json.dumps(json.loads(bytes), separators=(",", ":")) + "\n"`; twice run `tpatch record parent --files parent.txt`, `tpatch feature patch refresh parent`, `tpatch feature patch fixup parent --reason "synthetic binding probe"`. Product edit stays uncommitted, making refresh/fixup capture the same **nonempty** patch. |
| B | Record `parent`; either reserialize its recipe or deliberately replace generation 1's `recipe_sha256` with 64 `a` characters, leaving its ID untouched. Land it with `tpatch land parent --no-record --message "Synthetic parent landing"`. Twice run `tpatch record parent --from <base> --to <landing> --files parent.txt`. Commit only the resulting administrative checkpoint. Add `child`, run `tpatch feature deps child add parent:hard`, record/land its disjoint product edit. Then twice repeat the parent's committed-range record with `--regenerate-recipe`. |
| C | Record three distinct A revisions with `tpatch record a --files api.txt --regenerate-recipe`, then land A. Add B and `tpatch feature deps b add a:supersedes`; record five distinct B revisions with the analogous command, then land B. Add C with `a:hard`; record/land `child.txt`. Run `tpatch feature deps c add b:hard`, then `tpatch feature deps c remove a`. Twice run `tpatch record c --from <pre-C> --to <C-landing> --files child.txt`. |
| D | Record/land six files using `--files p1.txt,p2.txt,p3.txt,p4.txt,p5.txt,p6.txt`. Reserialize the recipe. Change fixture-local `git config core.abbrev 7` to `git config core.abbrev 12`. Twice record the exact original committed range and the same six paths. This intentionally changes raw diff index lines without changing product bytes. It does **not** claim this was the downstream cause. |
| E | Record/land independent parent and child. Add `parent:hard` to the already-recorded child, then twice re-record its exact committed range scoped to `child.txt`. |

Every final-run landing additionally ran:

```sh
git show HEAD:<product-path>
git apply --reverse --check --cached .tpatch/features/<slug>/artifacts/post-apply.patch
```

The script asserts each committed product equals its working-tree bytes.
At each observation it copies complete feature metadata, including
generation manifests and their dependency snapshots, and runs:

```sh
tpatch verify <slug> --json --no-write
tpatch doctor --check D2 --check D10 --json
tpatch doctor --check D2 --check D10
tpatch feature deps <slug>
tpatch status --json
tpatch status --dag --json
```

Final run: **365 commands, 26 observation stages, 43 verify reports,
10 checked landings, 85 invariant assertions passed**. Assertions cover
actual patch/manifest hashes, generation numbers/IDs, file modes, exact
parent snapshots, reader results, and absence of empty record captures.
Every instrumented command preserved product bytes and modes. The initial
product writes and deliberate fixture metadata edits are setup, not repairs.
No Go tests, package suites or gates ran.

Earlier evidence remains intact: `run01` stopped because
`config set features_dependencies true` is not a supported config key;
the final script leaves the initialized default intact. `run02`/`run03`
had parent landings that omitted same-length product edits, making their
parent committed ranges empty. The exact cause was not established; those
B/E conclusions are discarded. `run03` showed no command changed product
bytes. The corrected fixtures use distinct-length parent edits and assert
the landing tree explicitly. `run04` then correctly refused a child land
with dirty parent administrative files. `run05` separates that checkpoint
into an explicit-path local commit. No failed evidence was deleted.

### Evidence inventory

Paths below are relative to `bin/ol/r29/`. Raw reports and Git objects
remain untracked. The file inventory supplies individual SHA-256, length
and mode for every final-run file; the bundle includes scripts, inventory,
issue snapshots, build metadata and the six complete synthetic repositories.
`git diff --check` passed. A search for the new filename in Go test sources
found no targeted documentation/guard test to run.

| Evidence | SHA-256 |
|---|---|
| `reproduce.py` | `0853545e715718d6725eba5773be9da761e37aa15b64ed49c66a859b5452f753` |
| `run05-evidence.tar.gz` | `69ea9f8e1648e77dc82407ab56d63c3253f987744037421f89962ae923976578` |
| `preliminary-evidence.tar.gz` (`run01`-`run04`, initial issue text) | `972a69359bcbff17989322e19a1f5bbbca00319284d032fa9e4364cd841a950a` |
| `run05-files.json` | `83e30a50a5ad2ea4c51ecfcd7e41de1bb9396bbb37a4905e03556fe337c247e4` |
| `run05/commands.jsonl` | `3cc295d6d7349551ac53a0083657ac18bb0185ac1122b124c4568b74ce82833a` |
| `run05/summary.json` | `88df93bcc350e6cc550d199f17cc563967c7879d4133a7a38abc59213047dcf3` |
| `run05/validation.json` | `88e1f09764e1387f02699901b71405f1f7cc4f1adcca09de6ab6d004ad187ad4` |
| `issue29.json` (body and three comments) | `a9f836fd62dcb2e0e355d25f7ef8eeb2bbe958b916c4e8cabb690d2eaf0d7165` |

## 3. Reproduction results

All results in this section are **measured**, unless explicitly qualified.
Hash prefixes here identify full values in `run05/summary.json` and the
hash-indexed raw artifacts. Doctor's warning-only findings still exit 0;
its per-check `status: clean` must not be mistaken for no warnings.

### A: recipe bytes change, canonical bytes do not

Evidence prefix: `run05/a-recipe-bytes-*`.
Canonical: 128 bytes, SHA-256
`e13324327d1ab13fcdb376976e29ec1a6f070e43c281d5c6c02e4fd557a27702`.
Manifest SHA-256 stayed
`71b9c18ec889607686d1126a9f1f312eae695b2b23d2c09a1824f21ef408e836`,
mode 0644, generation 1, ID `pg_c9519e96b7fb`, dependencies `[]`.

| Observation | Recipe binding | Verify | Doctor D2 / D10 |
|---|---|---|---|
| Original | Manifest and file `d34b8e50936f...` | Passed, exit 0 | No findings |
| Same JSON, compact bytes | Manifest remains `d34b...`; file `573016a5c159...` | Exit 2: V10 `recipe-provenance-unavailable`; coverage also blocks for raw-recipe change | D2 no finding; D10 `recipe-coverage-recipe-changed` |
| Record, refresh, fixup; both rounds | Same stale binding, no generation append | V7/V8 pass; V10 still fails because provenance binds the old recipe bytes; coverage becomes warning-only | D2 no finding; D10 `recipe-coverage-incomplete`, `recipe-stale-marker-present` |

The generation skip is real, **not a total filesystem no-op**. Record
wrote/changed `recipe-stale.json`, coverage/event artifacts, `record.md`
and status. Refresh/fixup republished the contracted P2 coverage checkpoint.
Their unchanged generation is not a repair [C01-C04].

### B: descendants copy a stale parent hash

Evidence prefixes: `run05/b-reserialized-*`, `run05/b-tampered-*`.
Parent canonical: 136 bytes, SHA-256
`24a1a27727221fe29ff2f3c28bcc0d103e7eda314a50976875fc1bdd9fb4fbb6`.
Child canonical: 131 bytes,
`012af78e82dab426f9eb0317ec93e8992332d9b898687ccebfcb536205085e7f`.

| Variant at child capture | Parent generation / raw recipe | Child's parent snapshot | Verify parent / child | D2 / D10 |
|---|---|---|---|---|
| Recipe reserialized before landing | Gen 1 `103386f888e8...` / file `d17f6b20ee58...` | Gen 1, correct patch digest, **old** `103386f888e8...` recipe digest | Both pass, exit 0; parent has coverage warning | D2 no finding; D10 incomplete/stale-marker warning |
| Generation hash deliberately edited | Gen 1 `aaaa...` / file `103386f888e8...` | Gen 1, correct patch digest, **`aaaa...`** recipe digest | Both pass, exit 0, all checks pass | Neither reports a finding |
| Reserialized parent after explicit regeneration, twice | File returns to `103386...`; unchanged gen 1 now coincidentally matches | Child snapshot unchanged | Parent fails `landing-evidence`; child fails `parent-evidence-integrity` | Both checks have no findings |
| Edited-hash parent after explicit regeneration, twice | Gen 1 still `aaaa...`; actual recipe remains `103386...` | Child snapshot unchanged | Both still pass | Neither reports a finding |

The landing trailer in the reserialized variant binds the compact recipe.
Regenerating the old encoding therefore makes that landing evidence stale:
matching the generation is not sufficient, and repairing one comparison
can break another. Both variants preserve parent and child manifests through
the regeneration probes. D2 accepts the edited-hash manifest without
recomputing its generation ID or checking artifact hash equality [C05].
The child snapshot is a copied assertion, not a second observation [C06].

### C: A generation 3 replaced prospectively by B generation 5

Evidence prefix: `run05/c-parent-replacement-*`. A and B were generated
through three/five real synthetic records, not by editing generation
numbers. B declares `a:supersedes` and changes the same product path;
C changes a disjoint path and initially declares `a:hard`.

| Observation | Live C dependency | C generation snapshot | Readers |
|---|---|---|---|
| Before edit | A hard | A gen 3 | C and B verify pass; A fails current-content V8 after B's overwrite |
| `add b:hard`, `remove a` | B hard only | Still A gen 3 | `deps c` shows B, not A; C verify passes; D2/D10 have no findings |
| Exact committed-range record, twice | B hard only | Still A gen 3; C stays gen 1 | Same results; neither status form marks `parent-generation-stale` |

C's canonical stays **135 bytes**, SHA-256
`067e121dd369c9693352956c5d1e4f703967d46e1e423111a8e8668bcc650f8f`.
C's entire manifest stays SHA-256
`65010152d015245ea4af29136de67c34bfe53bc50c3a3dcc1f4a994d8ac6c3a0`,
ID `pg_43da1b5037b2`, mode 0644. All three manifests and product images
are unchanged by the edge edits/re-records.

| Parent identity | Patch SHA-256 | Recipe SHA-256 |
|---|---|---|
| Historical A gen 3, `pg_27e3a8377bae` | `b874c257a36deadd42dc8e9572c65bee7061b354053ee5e34f5b3e39d974b4cf` | `79d60fdabc9f5048c894420b6443a3d43d398a306bc7bd112ba29261c961bb11` |
| Proposed B gen 5, `pg_b66c06e1a7fa` | `0faca8b1f683bc3048340ecfa4ff9504000c047106bfc68712c73d91cbf2cd29` | `1dbf3dc07a182bd40e1d615276924157f236ce93267386ed357fa092bad1ffec` |

This proves the requested metadata behavior, **not** that the real B
satisfies the real C's semantic prerequisite. The fixture's declaration
and successful replay are not a substitute for that review. A's historical
landing reverse-check passed before B existed; its later current-content
failure must not be erased by a correction.

### D: different canonical bytes are a new generation, not a repair

Evidence prefix: `run05/d-different-canonical-*`.

| Observation | Canonical / generation | Coverage and verify |
|---|---|---|
| Original six-path landing | 672 bytes, `da80aac23390...`, gen 1 | Verify passes; D2/D10 no findings; reverse-check at landing passes |
| Same range/products, longer Git index abbreviations, preserved compact recipe | 732 bytes, `c6a7d09f3470...`, gen 2 (`amend-refresh`) | D10 incomplete/stale-marker warning; record reports no truthful automatic regeneration; verify exit 2, stale landing evidence |
| Identical second re-record | Same 732 bytes, same gen-2 manifest | Same diagnostics; no gen 3 |

Full new canonical SHA-256:
`c6a7d09f3470794a97f01b07f5cd37afe5f377c261bd77789cdadc2068bf18dc`.
All six product byte hashes/modes remain equal. The new generation records
the current compact recipe digest, but coverage remains incomplete and the
old trailer does not bind the new raw patch/recipe. The original generation's
canonical pointer can also change during an ordinary append [C05]; this
operation does not satisfy a preserve-original-manifest correction contract.

### E: hard edge added after child generation 1

Evidence prefix: `run05/e-new-hard-edge-*`.

| Observation | Live declaration / historical snapshot | Readers |
|---|---|---|
| Original | No edge / `[]` | Parent and child verify pass |
| Add parent hard; exact re-record twice | Parent hard / still `[]`, same gen-1 manifest | Both verify pass; D2/D10 no findings; `deps` shows the live parent; no parent-generation-stale label |

### Reader interpretation across the cases

`verify --no-write` intentionally leaves status freshness `never-verified`.
The observed absence of a generation-stale label is separate from that
freshness label. The generation overlay iterates **stored** dependency
rows and compares parent generation/patch, not recipe hashes or equality
with the live edge list [C07]. Thus it misses A/B's recipe-only mismatch,
C's removed-A/added-B mismatch, and E's absent historical row.

V4/V6 and closure traversal consume live declarations. V10 uses its own
member baseline/provenance rules; ordinary verify is not a universal
generation-recipe consistency check [C08-C11]. However, it is incorrect
to say verify never consumes generation bindings: the overlap explanation's
E4 check validates a chain member's own patch and hard-parent patch snapshot.
It can refuse a missing/mismatched historical binding when that explanation
is needed [C12]. That conditional refusal was source-inspected, not exercised
as a separate overlap fixture here.

## 4. Issue claims checked

Labels apply to the specified evidence, not to inaccessible downstream
history. Requests are contract inputs rather than historical assertions.

| Issue statement | Disposition | Evidence / qualification |
|---|---|---|
| Body: two extant downstream gen-1 manifests, unlike #20's missing manifests | **Not verified** downstream; **confirmed** synthetic shape | B/E have present generation 1. No downstream access. |
| Body: actual recipe matches original landing trailer but not manifest; child inherits stale hash | **Confirmed** mechanism; **not verified** downstream bytes | B, including the edited-hash control and exact synthetic landing. |
| Body: canonical matches its recorded hash and reverse-applies at original landing | **Confirmed** synthetic; **not verified** downstream | Ten explicit cached reverse-checks; no downstream Git objects. |
| Body: live hard edge with empty generation dependencies; exact scoped record leaves it unchanged | **Confirmed** mechanism | E, twice, nonempty captures and unchanged manifest hash. |
| Body: v0.19 observation and v0.22 classifier | **Not verified** on those binaries; **confirmed** at this base | Only one v0.23.0-source binary was built; [C01-C02]. |
| Body: #26 concerns anchors, ADR-051 is a restricted candidate path, no ordinary repair when unavailable | **Confirmed** current boundary by source/contract, not candidate execution | [C02, C09, C16]. No correction command implemented by this research. |
| 2026-11-24: telemetry reverse-check works at its original landing, not necessarily composed tip | **Not verified** downstream | D checks a synthetic original landing; C separately demonstrates later content drift. |
| 2026-11-24: six-path re-record changes canonical bytes, opens gen 2, leaves incomplete coverage | **Confirmed** mechanism; **not verified** downstream cause/counts | D deliberately changes Git abbreviation and preserves a reserialized recipe. |
| 2026-11-24: scanner is the direct same-byte case; no experiment adopted | **Not verified** downstream/operator action | A/E demonstrate the class; this task adopted nothing downstream. |
| 2026-11-28: synthetic-only evidence at `57a977c`, unavailable downstream | **Confirmed** as the comment's stated limit; old run **not verified** | Issue snapshot; current run is independently pinned. |
| 2026-11-28: early skip precedes raw recipe hashing and dependency capture | **Confirmed** | [C01-C02, C06]; A/B/C/E. |
| 2026-11-28: child copies latest generation hashes, not recipe bytes | **Confirmed** | Both B variants; [C06]. |
| 2026-11-28: edited hash is doctor-clean; reserialization warns; added edge stays `[]` and doctor-clean | **Confirmed** categories | B/A/E. Exact older digest prefixes are **not verified**, since fixtures differ. |
| 2026-11-28: two records preserve manifests, canonical and products/modes | **Confirmed** for same-byte probes | Final-run assertions; do not generalize to D's intentionally changed bytes. |
| 2026-11-28: regeneration rewrites only the recipe file, never the manifest | **Changed/qualified** | Manifest preservation confirmed in B. Literally "only recipe file" is **refuted**: event/coverage, stale-marker and administrative bytes also change. |
| 2026-11-28: regeneration can coincidentally reproduce the original encoding; second runs no-op | **Confirmed** for recipe/generation outcome; **refuted** as whole-directory no-op | B-reserialized regains the original recipe hash but breaks trailer agreement. Its second regeneration changes capture-event bytes, not the manifest. |
| 2026-11-28: verify was not exercised because intent files were missing | **Changed** evidence coverage | This run supplies intent files and records 43 verify reports, including passes with binding gaps and distinct failures. |
| 2026-11-28 conclusion: D2/D10 do not diagnose either binding gap; a reviewed separate contract is needed | **Confirmed**, with coverage distinction | D10 diagnoses coverage, not generation binding; [C03, C05, C13-C14]. |
| 2026-12-08: A gen 3, B gen 5, C gen 1; explicit edge replacement plus identical record leaves A snapshot | **Confirmed** synthetic acceptance shape | C; no fabricated generation numbers. |
| 2026-12-08: real 20-path, 32,123-byte patch and published SHA; only admin changes; no adoption | **Not verified** downstream | Synthetic C is one path/135 bytes. Published hash is not treated as independently reproduced evidence. |
| Requested preserve-original, preview-dependents, refuse-ambiguity, second-run-no-op and no automatic supersession rewrite | **Not verified** as a repair API; proposed below | No such receipt writer was run or implemented. Existing no-op behavior alone cannot demonstrate receipt idempotence. |

## 5. Contract inputs for a prospective correction receipt

Everything in this section is a **proposal for synthesis/operator review**.
It must not be read as an amendment already accepted by ADR-024.

### Options and recommendation

| Prerequisite | Options | Recommendation |
|---|---|---|
| Representation | Edit gen 1; append a fake same-byte generation; separate typed receipt | Separate `same-byte-binding-correction` receipt. Preserve all existing manifests, recipes, patches, product bytes/modes, IDs and trailers. |
| Identity | `pg_` alias; timestamp/order identity; full content digest | Distinct domain-separated SHA-256 of a versioned canonical payload, excluding its own ID. Do not reuse the truncated generation ID as the receipt identity. |
| Eligibility | Attestation only; current hash equality only; independently validated acceptance | Require raw-byte/landing/parent proof plus reviewed prerequisite substitution. Missing or ambiguous evidence produces an assessment with blockers, never an accepted-looking partial receipt. |
| Binding view | Replace historical truth everywhere; historical plus prospective view | Keep original historical snapshot and a separately named effective-current binding. No claim that C was originally captured against B. |
| Conflicts | Latest file/time wins; correction chains; one accepted receipt per generation | Initially one receipt per subject generation, combining all proposed field changes. Same identity is idempotent; a different receipt conflicts. Defer correction-chain semantics. |
| Publication | Write manifest/status/E/C and try rollback; one self-contained receipt | One atomic, no-replace final receipt, with bounded local pending recovery. No status, E/C, provenance or graph writes as part of correction. |

### Required payload and review

Proposed storage is a per-feature
`artifacts/binding-corrections/<generation>.json`; the path is a slot,
not identity. Its strict schema contains:

- Schema/type/version and correction intent: recipe-binding correction,
  dependency-binding correction, prospective parent replacement, or an
  explicit combination.
- Subject slug, original manifest raw SHA-256 and mode, selected generation
  number and original ID, raw selected-entry digest, raw canonical patch
  digest/length/mode. Bind the whole manifest, not merely `pg_...`:
  current generation IDs omit dependency snapshots [C05].
- Old asserted recipe digest and exact old dependency snapshot, alongside
  proposed raw recipe digest/mode and the complete proposed parent snapshot.
  Each parent includes slug/kind/`satisfied_by`, generation number/ID,
  manifest digest, independently recomputed raw patch/recipe digests,
  explicit recipe absence where applicable, and evidence-source references.
  Preserve all soft/supersedes rows too; no inferred rows or zero-as-proof.
- Independently checked landing commit and parent tree, repository object
  format, trailer values, raw Git blob bindings, selected verification
  baselines and named checks/results. Bind current assessment HEAD separately
  from historical landing. Hash-only echoes from a child are not evidence.
- Reviewed prerequisite statement for A-to-B replacement, distinguished from
  mechanical replay evidence. Require B's independently checked snapshot;
  an operator assertion or `supersedes` label alone cannot establish it.
- Sorted affected-dependent inventory and old/proposed deltas, with a digest
  of the reviewed input set. Include **both live reverse edges and every
  historical generation snapshot that references the changed identity**,
  then affected transitive dependents. `feature deps` alone is insufficient:
  it derives only live dependents [C08]. Classify rather than rewrite them.

Preview is read-only and shows the above values before any publication.
The reviewed proposal binds exact source bytes, modes, graph inputs and
dependent inventory. Under repository mutation exclusion, recapture them
before final publication; any addition/removal/change refuses rather than
silently regenerating a new preview. No receipt asserts an unknown original
timestamp, capture selector, author, or missing landing.

Independence here means independently recomputed from captured artifacts
and immutable Git objects, not independently authenticated authorship.
Local consistent forgery remains outside an unkeyed receipt's guarantees.
An original generation ID is preserved as an opaque historical identifier;
any recomputation discrepancy is exposed, never "fixed" or used as proof.
A structurally unreadable/ambiguous manifest is ineligible, not #20-style
absence. B-tampered demonstrates a diagnostic gap, not unconditional
eligibility for every edited manifest.

### Eligibility and reader precedence

Acceptance requires the current canonical raw digest to equal the selected
original generation's digest, exact recipe ownership/decoding, a unique
usable landing, independent recipe/preimage and patch checks at their
appropriate historical baselines, and exact validated parent evidence.
For prospective substitution, additionally validate the reviewed current
prerequisite/closure. Historical A may legitimately fail a current-content
check after supersession; do not invent a current pass for it.

An eligible parent correction may be referenced by full receipt ID, but its
raw artifacts and landing must still be independently checked. Publishing
the child while that parent receipt is pending, invalid or conflicting
refuses. This avoids laundering a copied stale hash through a second receipt.

Reader order should be explicit:

1. Capture original artifacts and receipt/pending state once. Absence of a
   receipt retains existing behavior. Malformed, conflicting, pending or
   stale correction evidence is reported; never silently select a different
   receipt or treat it as absent.
2. Validate original evidence, then the receipt's exact subject/recipe/
   parent bindings. A later generation or changed canonical recipe/patch
   deactivates this current projection; keep the receipt as historical audit,
   not as authority for the new bytes. A new HEAD alone requires new current
   verification, not invented history.
3. Present original and prospective values separately. The live
   `status.depends_on` graph remains authoritative; require it to match the
   proposed graph, rather than allowing a receipt to rewrite graph semantics.
4. Verify still runs its normal checks. A receipt is neither a V10 baseline,
   coverage completion, freshness pass nor replay permission. In particular,
   a prospective B edge cannot be substituted into a historical E4 proof
   that C was captured against A. If that historical explanation lacks its
   required edge, retain the refusal; any new explanation mode needs its own
   accepted contract.

Recommendation: binding-aware verify reports name original/effective values
and receipt ID, while retaining independent failures. Receipt publication
must not set `VerifyRecord.Passed`. Receipt-aware freshness needs a separately
approved verify-input digest/reference so an old pass cannot survive a
different receipt merely because recipe/patch bytes stayed constant.
Old CLIs ignore this separate artifact; document minimum reader support
and refuse to describe old-reader passes as correction validation.

### Reader-site inventory at the base

These are the complete direct generation-reader sites found in production
source, plus live-edge, verifier and presentation consumers that require
coordinated treatment. "Consult" does not mean "override": the table
specifies where the original-only behavior must remain.

| Site at base | Proposed receipt-aware responsibility |
|---|---|
| `internal/store/patch_generations.go:90`, `:112`, `:320` | Preserve strict **raw** manifest loader/validator/latest selection; add a separate typed binding resolver. Never silently merge corrected fields into v1 objects consumed by writers. |
| `internal/workflow/patch_generations.go:245-271` | Future parent capture must validate effective evidence rather than blindly copy a stale generation. A capture needing corrected parent identity must retain its receipt-source reference under an approved companion contract, or refuse; do not silently write an untraceable v1 snapshot. Ordinary same-byte skip at `:88-110` remains. |
| `internal/workflow/parent_generation_stale.go:27-61` | Compare resolved effective parent bindings, including recipe and live-edge-set differences, while retaining the raw historical comparison for audit. |
| `internal/cli/cobra.go:1314-1344` (callers `:899`, `:1246`, `:1306`) | Apply/reconcile stale-parent gate consumes that resolution and explicit invalid/pending errors; cannot mistake a receipt for satisfied lifecycle state. |
| `internal/workflow/verify_landed.go:267-280`, `:412-438`, `:482-545` | Add receipts/pending markers to immutable inventory, read-error propagation and instability checks. No live receipt reread halfway through proof. |
| `internal/workflow/verify_overlap.go:390-442` | Resolve only evidence appropriate to E4's claim. Preserve historical rows for historical dependency explanation; a prospective replacement does not manufacture a recorded old edge. |
| `internal/workflow/verify.go:303-343`, `:374-423`, `:698-719` | Expose binding diagnostics and bind receipt-aware verification inputs. Preserve live V4/V6 semantics and distinguish state snapshots from identity snapshots. |
| `internal/workflow/verify_anchored.go:439-465`, `:1005`; `internal/workflow/verify_landed.go:1471-1497`, `:1657-1659` | Preserve live hard-closure/supersession selection, D15 per-member baselines and R24. Correction does not become recipe provenance or satisfy V10. |
| `internal/workflow/doctor_d2.go:14-57` | Report raw manifest validity separately from stale/validated/conflicting correction bindings; no destructive "refresh" suggestion for same-byte correction. |
| `internal/workflow/doctor_d10.go:10-38`; `internal/workflow/recipe_coverage_diagnostics.go:47`; `internal/workflow/record_plan.go:333-378` | Share captured correction diagnostics and prevent misleading regeneration guidance; coverage/evidence assessment remains independent, never receipt-completed. |
| `internal/cli/feature_deps.go:135-193`, `:212-275` | Display live, historical and effective snapshots separately; preview affected historical as well as live dependents. Existing add/remove edits still validate/persist only live graph and invalidate a mismatching projection. |
| `internal/workflow/dependency_gate.go:53-124` | Retain lifecycle gate from live status; a corrected identity cannot supply missing/applied state. Surface resolver failures through the coordinated identity gate. |
| `internal/cli/cobra.go:365-383`, `:428-431`, `:590-596`; `internal/cli/status_dag.go:363-400`, `:485-525` | Surface consistent correction diagnostics in text, ordinary JSON, scoped DAG and DAG JSON; continue warning for malformed raw manifests. |
| `internal/workflow/labels.go:647-677` | Receipt-aware freshness invalidates prior verification inputs without rewriting old verify records; generation-binding overlay remains separately named. |
| `internal/workflow/verify_landed.go:445-459`; `internal/workflow/writefile_safety.go:514-538`; `internal/workflow/reconcile_derivation.go:89-100` | Touched-path readers keep original patch/recipe path authority. Corrections contain no new touched paths; receipt validation must not replace their historical union or fallback semantics. |
| `internal/cli/feature_patch.go:77-104`, `:203-214`; `internal/cli/cobra.go:1761-1763`; `internal/workflow/record_plan.go:359-378` | Writer preflights see invalid/pending corrections, but preserve raw malformed-manifest refusal, original fixup IDs and same-byte classification. |
| `internal/workflow/operation_candidate_publication.go:99-119`, `:139-183`; `internal/workflow/operation_candidate_transaction.go:58`; `internal/workflow/patch_generations.go:190-195` | Keep ADR-051 candidate tuple/staging/recovery independent. Freeze/refuse incompatible correction state; never route generic correction through candidate acceptance. |

Supersession labels (`internal/workflow/labels.go:425-470`, `:596`) continue
to describe the live graph; they are not new binding authority.
Landing trailers stay raw artifact bindings, not corrected-generation
aliases. No additional direct generation reader was found in `cmd/`.
These are implementation coordination requirements, not code changes here.

### Partial-publication recovery and idempotence

Recommend a single self-contained final file, not a manifest/status/receipt
multi-file update. Hold mutation exclusion while validating a staged
payload and a bounded local pending journal. Publish with atomic
**no-replace** semantics and durable file/directory synchronization; ordinary
overwrite-rename is insufficient to resolve competing receipts.

Before final publication, readers see pending/unaccepted state and cannot
use staged evidence. After final publication, the validated final file is
the commit point. A matching leftover journal permits cleanup only after
revalidation; it does not imply an incomplete accepted receipt. Missing
final plus unchanged reviewed inputs allows explicit resume; changed inputs
require a new assessment, never automatic completion. Conflicting final
bytes or an unowned/unreadable journal refuse and preserve evidence.
Do not promise cross-platform durability until the implementation protocol
and failure injection are reviewed.

Second identical application compares the complete deterministic receipt
and bound inputs: return the same ID, no new timestamps/files, no rewrites
or chmod. Existing generation 1, its numbered patch, canonical patch,
recipe, provenance, status, coverage/event artifacts, Git index and products
remain byte/mode identical. Only initial receipt publication and bounded
local recovery bookkeeping are authorized by a future writer contract.
Corrections of multiple features are separate transactions: every child
requires already-final parent evidence, with no cascade of silent writes.

### Required refusal/result fixtures (proposed, not executed)

| Fixture setup | Expected refusal/result | Why |
|---|---|---|
| Valid A-to-B plan, exact raw patch, reviewed B gen 5 evidence, unchanged inputs | One prospective receipt; C gen 1 and A gen 3 remain untouched; second run has zero writes | Positive acceptance control without fake product diff |
| Manifest absent | Refuse #29 path; classify for #20 assessment | Missing history is not an extant binding correction |
| Manifest malformed, duplicate/unknown fields, ambiguous generation/ID | Refuse; preserve bytes | D7, no best-effort reconstruction |
| Correct Git patch-id/product semantics but different raw canonical digest, as D | Refuse same-byte correction | Semantic equality is not raw-byte identity |
| Original manifest/entry/mode changes after preview, including harmless formatting | Stale-input refusal | Approval covers exact bytes/modes |
| Recipe changed after preview; wrong owner; missing required recipe; unreadable/symlinked artifact | Refuse; no live-tree/default fallback | Exact ownership and rooted no-follow input policy |
| No landing, multiple candidate landings, stale/malformed trailers, unreachable/missing objects | Refuse accepted receipt; retain assessment blockers | Cannot infer independently verified landing |
| Landing trailer hashes match but patch fails its historical reverse/replay or recipe preimage check | Refuse | Trailer agreement is not executable compatibility |
| Parent generation/hash known only from child's copied snapshot | Refuse independent-proof requirement | Direct B regression fixture |
| Parent recipe disagrees with manifest and has no validated independent correction source | Refuse child acceptance | Do not propagate stale provenance |
| Parent has pending/conflicting/changed receipt | Refuse child activation/publication | No partial-publication authority laundering |
| B supersedes A but operator has not reviewed B as C's prerequisite | Refuse prospective replacement | Supersession is not prerequisite equivalence |
| B's declared prerequisite passes review but B's raw patch/recipe/landing proof fails | Refuse | Attestation alone cannot replace integrity |
| Live graph differs from reviewed proposed graph; cycle, missing parent, kind conflict | Refuse | Receipt cannot repair graph validity implicitly |
| New dependent, removed dependent or changed historical snapshot after preview | Stale-inventory refusal | All affected dependents must be reviewed |
| Different receipt for same subject generation, even with a later timestamp | Conflict refusal, preserve both evidence sources | No latest-wins authority |
| Same ID but different payload; unknown receipt type/version; duplicate keys | Refuse | Strict identity and decoder contract |
| Crash before final publish | No accepted receipt; explicit resume only with identical inputs | No authority-shaped partial success |
| Crash after durable final publish, matching pending journal remains | Validated final receipt authoritative; bounded cleanup only | One commit point, no duplicate acceptance |
| Corrupt journal, foreign lock, pending prepare/candidate mutation, unsafe path or unsupported publication primitive | Refuse rather than overlap/bypass | Recovery and path authority remain bounded |
| Receipt added/removed/changed during verify or status inventory | Explicit unstable/error result, no fresh acceptance | Immutable reader snapshot |
| Valid receipt but stale E/C, missing provenance, changed current HEAD content or failing V7/V8/V10 | Keep independent warning/failure | Correction is not replay/coverage/verdict authority |
| Prospective B row offered to prove old historical C-to-B capture | Refuse that historical explanation | Preserve historical/prospective distinction |
| Later genuine generation changes the manifest | Old receipt stays audit-only; no automatic carry-forward | Full subject binding prevents accidental reuse |

## 6. Interactions and boundaries

**#19 first.** Recipe adoption is distinct from generation binding.
A's hash-only problem coexists with V10 provenance failure, while landed
B can pass with incomplete coverage. A #29 receipt must not fabricate
`generated_at`, repair E/C by copying claims, or become a D15 provenance
anchor. R24 currently directs genuine recipe/provenance regeneration
[C09-C10]; a later #19 amendment owns an adopted-baseline alternative.

**#20 together with #29.** Share strict receipt parsing, raw input identity,
preview, conflict and recovery concepts, but use disjoint typed subjects:
absence/adoption versus extant-generation correction. ADR-024 D4 still
forbids v1 historical backfill; D7 still protects malformed manifests
[C15]. Neither an adopted legacy identity nor a correction invents missing
capture selectors, generation events or parent snapshots.

**ADR-036.** D16 requires complete derived-byte equality for generated-now
origin; semantic JSON equality is insufficient. D8 separates coverage
from cross-base replay authority [C17]. Current P1/P2 publication also
explains why generation no-op is not whole-directory no-op [C04].
A receipt neither regenerates recipe origin nor publishes E/C.

**ADR-013 and #26.** D15 member-specific historical/provenance baselines,
R24, independent current-content checks and conditional historical
dependency proof remain intact [C09-C12]. Better historical anchor
selection is not metadata repair; a corrected current binding must not
retroactively turn a prospective prerequisite into old capture evidence.

**#1 supersession.** The shipped supersedes relationship models replacement
and excludes superseded hard parents from closure replay; it does not
rewrite all children's live declarations or generation snapshots
[C08, C11, C18]. C demonstrates both: its verify passes before the edge
edit with superseded A skipped, and after the explicit edit with B selected.
That pass is not proof that C's historical snapshot now names B.

**ADR-051.** Its restricted candidate acceptance exception may append
same-byte generations when the candidate binding tuple changes [C02, C16].
It is not a general binding-repair route, and this research neither created
nor accepted a candidate.

## 7. Open operator questions and autonomous choices

1. **How much authority should the first receipt grant?** Recommend
   prospective current-binding identity and diagnostics only, never a new
   V10 anchor or historical dependency assertion. Any verify-promotion
   proposal belongs in the joint ADR with explicit historical/current rules.
2. **Allow multiple successive corrections of one generation?** Recommend
   one accepted receipt initially; competing values refuse. A chained,
   revocable correction protocol needs separate review rather than
   last-writer-wins behavior.
3. **May future record capture corrected parent identity?** Recommend only
   with an explicit receipt-source reference and independently rechecked
   parent bytes/landing. Until that companion producer contract exists,
   refuse such authority-dependent capture instead of copying stale or
   provenance-free effective hashes.

Autonomous choices:

- Used six synthetic repositories and intent files so verify actually runs.
- Kept all raw data under `bin/ol/r29/`; did not modify shared tracking.
- Used one serial, reduced-parallelism source build and no Go test suites.
- Added the edited-hash and empty-edge controls to cover every triage class.
- Used a local Git abbreviation change as a controlled different-byte
  counterexample; did not attribute that cause to the downstream case.
- Retained failed runs, tightened landing assertions, and reported the
  observed setup limitations rather than counting them as reproductions.
- Proposed no command spelling or accepted schema; left joint amendment
  drafting and behavior decisions to the supervisor/operator.

## 8. Claims-audit appendix

All anchors refer to **`57068039e4619d270f273f3e6dcdfa77f19cc2aa`**.
Source statements below are inspected facts, not additional runtime
reproductions. Section 3's measurements are tied to the hashed evidence;
Section 5's future behavior is intentionally not described as current.
The reader-site inventory above is also part of this audit.

| ID | Current-behavior claim | Base source |
|---|---|---|
| C01 | Plain record/refresh/fixup classify identical latest patch hash as no append. | `internal/store/patch_generation_kinds.go:44-63` |
| C02 | Shared appender skips before recipe hashing/dependency capture; candidate-only exception compares a normalized binding tuple. | `internal/workflow/patch_generations.go:88-110`, `:143`, `:190-195` |
| C03 | Refresh/fixup use working-tree capture; empty refresh skips, empty fixup refuses; nonempty same-generation checkpoint publishes coverage. | `internal/cli/feature_patch.go:77-140` |
| C04 | Record can preserve recipe bytes, write stale marker and publish artifacts despite generation skip; P1/P2 obligations are explicit. | `internal/workflow/recipe_autogen.go:86-180`; `internal/cli/cobra.go:1871-1884`, `:2012-2047`; `SPEC.md:557-570` |
| C05 | Raw loader validates schema/enums/contiguity, not live artifact digest equality or recomputed ID. ID input excludes dependencies; ordinary append clears prior canonical pointers. | `internal/store/patch_generations.go:90-189`, `:256-277`, `:280-324` |
| C06 | Recipe SHA is raw file SHA-256; child parent snapshot copies latest generation number/patch/recipe values. | `internal/workflow/patch_generations.go:233-271` |
| C07 | Generation-stale overlay walks existing child snapshot rows, compares parent generation and patch only, and ignores unknown parent history. | `internal/workflow/parent_generation_stale.go:27-61` |
| C08 | Dependency show/reverse edges/add/remove use live `status.depends_on`; V4/V6 and state gate also use live declarations. | `internal/cli/feature_deps.go:135-193`, `:212-275`; `internal/workflow/verify.go:303-318`, `:831-846`, `:927-946`; `internal/workflow/dependency_gate.go:53-124` |
| C09 | D15 assigns per-member baselines; provenance resolver checks presence/base/reachability/optional raw recipe hash, not generation receipt. | `docs/adrs/ADR-013-verify-freshness-overlay.md:780-858`; `internal/workflow/verify_landed.go:1471-1497`; `internal/workflow/verify_anchored.go:1005` |
| C10 | R24 refuses live-tree fallback and recommends recipe/provenance regeneration. | `internal/workflow/verify_landed.go:1657-1659` |
| C11 | Anchored hard closure is built from captured live dependencies and skips superseded members. | `internal/workflow/verify_anchored.go:439-465` |
| C12 | Conditional overlap member binding strictly parses generation manifest and checks own/current canonical plus hard-parent raw patch bindings. | `internal/workflow/verify_overlap.go:386-442` |
| C13 | D2 diagnoses missing/unreadable/malformed manifests; it performs no independent binding comparison. | `internal/workflow/doctor_d2.go:14-57` |
| C14 | D10 assesses coverage and derives remediation from a read-only default-record plan, not a binding-repair writer. | `internal/workflow/doctor_d10.go:10-38`; `internal/workflow/record_plan.go:331-378` |
| C15 | D4 prohibits historical v1 backfill; D5 separates current edge from historical snapshot; D7 defines reader/writer malformation policy; proposed amendment is not accepted. | `docs/adrs/ADR-024-patch-generation-manifest-boundary.md:129-183`, `:209-237`, `:357-380` |
| C16 | ADR-051 exception is restricted to candidate staging and complete base/patch/recipe/capture/upper consistency. | `docs/adrs/ADR-024-patch-generation-manifest-boundary.md:293-300`; `internal/workflow/operation_candidate_publication.go:85-150` |
| C17 | Exact complete derived bytes, not semantic near-match, authorize generated-now provenance; coverage is not cross-base safety. | `docs/adrs/ADR-036-recipe-coverage-authority.md:2527-2586`, `:1628-1672` |
| C18 | Supersession detection/labels derive from status edges; there is no dependent snapshot rewrite in those readers. | `internal/workflow/labels.go:425-470`, `:574-626`; `internal/cli/status_dag.go:485-525` |
| C19 | Verify hashes captured raw artifacts, snapshots parent states, computes verdict from checks, and persists only without no-write; freshness compares artifacts and recorded parent states. | `internal/workflow/verify.go:370-430`, `:698-719`; `internal/workflow/labels.go:647-677` |
| C20 | Verify captures generations once and checks instability; touched paths are an original manifest/recipe union. | `internal/workflow/verify_landed.go:412-459`, `:482-545` |
| C21 | Research/adoption sequencing and separate receipts are planning authority only; no downstream writes or implicit verify passes authorized. | `docs/prds/PRD-legacy-migration-adoption.md:601-665` |
