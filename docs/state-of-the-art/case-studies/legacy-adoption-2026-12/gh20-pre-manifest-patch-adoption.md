# GH #20: adopting pre-manifest patches (research note R20)

## 1. Status, base, pins and scope

- **Status.** Read-only research and design proposal. This is not an
  accepted contract. It does not authorize a migration writer, receipt
  writer, history rewrite, downstream write or changed verify verdict.
  Recommendations are proposals for the operator and reviewers. A later
  synthesis step drafts the joint ADR-024 amendment from the #19, #20 and
  #29 notes.
- **Date.** 2026-12-10.
- **tpatch base.** `57068039e4619d270f273f3e6dcdfa77f19cc2aa`
  (v0.23.0 plus tracking). Every `path:line` below refers to this commit.
- **Build.** `go build -o $SCRATCH/tpatch ./cmd/tpatch` at the base.
  `tpatch --version` prints `tpatch dev` (no release ldflags). The binary's
  SHA-256 is
  `fcbec66b6760411e0719fbc49f1a70e10ce89921916cbe1717913a05c383cdc7`.
  Toolchain: Go 1.26.5 (darwin/arm64) and Git 2.55.0.
- **Downstream pins.**
  - **E**, the issue pin: `tesseracode/copilot-api@e2d7ce457f11ba077f508c360adac03a4db0e8ad`
    (committed 2026-08-17). E is not reachable from `master` after the
    downstream author-privacy history rewrite, so it was fetched by SHA.
  - **N**, the newer pin: `tesseracode/copilot-api@4e4531910a913af52bda2a693a2ea17a437f8035`
    (the `master` head, committed 2026-09-09 local time, which is
    2026-09-10 UTC: "docs: record the author-privacy history rewrite").
  - `merge-base(E, N)` is `0ea08febdd7e3e055b03dd298bf57e669500b5c1`. The
    rewrite's provenance remap is `7683d3a` ("chore: remap tpatch
    provenance onto rewritten commit IDs", 176 files, 33 of them
    `patch-generations.json`). It is an ancestor of N.
- **Scope.** GH #20 only: features with a canonical
  `artifacts/post-apply.patch` and no `artifacts/patch-generations.json`.
  The recipe receipt (#19) and same-byte binding correction (#29) are
  touched only where they meet this case (§6).
- **Planning authority.** `docs/prds/PRD-legacy-migration-adoption.md`
  §7, §7.1, §8, the §10 operator disposition (2026-11-29) and §11, plus
  the proposed ADR-024 amendment at
  `docs/adrs/ADR-024-patch-generation-manifest-boundary.md:357-389`.

**Headline.** Both pins have the same 24 candidates, and the 6/18 split
reproduces at both. The 18 failures are not later edits or whitespace
problems:

- **17 of 18:** `status.apply.base_commit` is the patch's **post-image**
  (upper) commit. The patch reverse-applies there. The production
  committed-range capture from a lower bound to that commit reproduces
  the canonical bytes exactly, at both pins.
- **1 of 18:** the same, plus corrupt canonical bytes. The trailing blank
  context line is missing, which matches the pre-v0.6.3 `TrimSpace`
  capture bug.
- **Likely origin (inference from dates):** the 18 are range records
  written before v0.8.0 started persisting the range's lower bound.

The D2 remediation (`feature patch refresh`) is a no-op on a clean tree.
On a dirty tree it is **destructive**: it replaced a historical patch
with an unrelated diff and cleared the D2 finding.

## 2. Method

All commands ran from the worktree root, with `$SCRATCH` = `bin/ol/r20`
(gitignored). Downstream checkouts were made from one fresh scratch
clone.

**Every `.tpatch/`-writing command ran only in disposable
`git worktree add` copies** (`$SCRATCH/dispo-e2d7ce4` and
`$SCRATCH/dispo2-e2d7ce4`) of that scratch clone. Nothing was pushed.
The pin worktrees stayed clean (`git status --porcelain` empty at the
end).

```sh
# tool
go build -o $SCRATCH/tpatch ./cmd/tpatch && $SCRATCH/tpatch --version
# downstream (read-only)
git clone https://github.com/tesseracode/copilot-api $SCRATCH/copilot-api-src
git -C $SCRATCH/copilot-api-src fetch origin e2d7ce457f11ba077f508c360adac03a4db0e8ad
git -C $SCRATCH/copilot-api-src worktree add --detach $SCRATCH/wt-e2d7ce4 e2d7ce457f11ba077f508c360adac03a4db0e8ad
git -C $SCRATCH/copilot-api-src worktree add --detach $SCRATCH/wt-4e45319 4e4531910a913af52bda2a693a2ea17a437f8035
# master-only resolvability (offline, no E objects)
git clone --single-branch --no-local $SCRATCH/copilot-api-src $SCRATCH/master-only
```

### Probes (scratch scripts, cited by SHA-256 in §2.1)

- **Candidate set** (`inv1.py`, `inv2.py`): a feature directory that has
  `artifacts/post-apply.patch` or `status.apply.has_patch=true`, and no
  `artifacts/patch-generations.json`. This mirrors D2's predicate
  (`internal/workflow/doctor_d2.go:14-33`).
- **Base checks** (`inv2.py`): the JSON type, the regex
  `^[0-9a-f]{40}$`, `git cat-file -t <base>`, and
  `git merge-base --is-ancestor <base> HEAD`.
- **Isolated-index apply** (`inv2.py`, `inv3.py`):
  `GIT_INDEX_FILE=<absolute temp index> git read-tree <base>`, then
  `git apply --cached --check [-R] [--ignore-whitespace] - < post-apply.patch`.
  The same check is repeated per file segment and against HEAD.
- **Patch facts** (`pfacts`): a scratch Go tool importing the production
  `gitutil.PatchID`, `FilesInPatchStrict`, `PathsAffectedByPatchStrict`
  and `NormalizePatchEffects`.
- **Cause analysis** (`inv3.py`):
  - reverse apply at the base;
  - the nearest first-parent ancestor of the base where forward apply
    passes;
  - commits whose own diff has the same `git patch-id --stable`;
  - `git diff <ancestor> <base> -- <paths>` patch-id equality;
  - per-file comparison of blob, pre-image and post-image.
- **Narrative hints** (`inv4.py`, `recmd-stat.py`): regex extraction from
  `record.md` of "captured as a committed diff from `X` to `HEAD`",
  `**Capture mode**`, `**Base commit**`, `**Files changed**`,
  `**Patch size**` and the Change Summary diffstat.
- **Range byte reproduction** (`rangebytes`, `rangebytes-drive.py`): a
  scratch Go tool that calls the production
  `gitutil.CapturePatchFromCommitsScoped(repo, lower, base, nil)`, the
  function `record --from/--to` uses
  (`internal/cli/cobra.go:1624-1625`). It compares the result's SHA-256
  with the canonical patch's.
  - The lower bound is the `record.md` hint when it is explicit, and the
    base's first parent (`<base>^`) when the hint is `HEAD~1`.
  - The 2-byte mismatch was confirmed by saving the plain `git diff` with
    the same excludes to `ems-range-eb9b3e9-to-base.patch`.
- **v1 ID recompute** (`genid.py`): reimplements `ComputeGenerationID`
  (`internal/store/patch_generations.go:254-276`) over every existing
  manifest.
- **Doctor:** `$SCRATCH/tpatch doctor --path $SCRATCH/wt-<pin> --check D2 --json`.
  `git status --porcelain` in both pin worktrees was empty after every
  run (re-checked when this note was written).
- **Refresh** (disposable `dispo-e2d7ce4`, health-endpoint):
  - `tpatch feature patch refresh health-endpoint` on a clean tree;
  - then append one line to `README.md` and rerun.
- **Range re-record** (disposable `dispo2-e2d7ce4`,
  reasoning-block-preservation):
  - `tpatch record reasoning-block-preservation --from 1bda6bcbaf4fae69c565acc6350959dd9091c216 --to 6237ec52c1f41feafa080e68fb37b78190b6c04f`;
  - then the same command with `--lenient`.

### 2.1 Evidence index (all under `$SCRATCH`, not tracked)

| File | SHA-256 |
|---|---|
| `inv2-e2d7ce4.json` / `inv2-4e45319.json` | `b700035c7acd8883d007a9ff1c41afb2d7980a41504953c6a425919d4bce054a` / `93287db256a74eab42847ce5131247491e10a9023489e3b78113471c600e3088` |
| `inv3-e2d7ce4.json` / `inv3-4e45319.json` | `54374b8b074a324b475d007f818de1238456caf06a1831fc1b52987cca71275f` / `fe867a08299718cb7cd3e3e2548062967a3663227f69dba2890bec75e989d941` |
| `inv4-e2d7ce4.json` / `inv4-4e45319.json` | `90d12233add6eb53f44c92305a2752dd3404fd9d2b92185028368f9588135318` / `7ec141b1ea893604e1662bdc81a5b3118dc9cbaf02110b17e92f26176cd22158` |
| `rangebytes-e2d7ce4.json` / `rangebytes-4e45319.json` | `1d42e18125c3ee7b3e8a308b3e8e9d23bef1d8da1745b6ba436fe671b0bde04e` / `bb28819d7e7930451f87a8fae458e3436c444be4bf8015b6cba1bb17a4aa83ec` |
| `recmd-e2d7ce4.json` = `recmd-4e45319.json` | `a14960b8acabfe4a7460bfb5b68e932aac925107f7accc1e7d42e231c374d524` |
| `genid-e2d7ce4.json` / `genid-4e45319.json` / `genid-dispo2.json` | `e0ebd3b8d7ffdbc75d19645657eb272926b7165119516c74f07f1846f7c42730` / `f015ed217b0c37a7ef979cff4694e397c6399aed396302d2601498e11c166417` / `4d14a4ee641daf5e0642d8d715283289719f1581bf8c8acac302e1749e34c810` |
| `doctor-d2-e2d7ce4.json` = `doctor-d2-4e45319.json` | `5ff2c524e435a4a5b762cca6646740042f0dff686ccefaa5fab1803cf54e0efa` |
| `refresh-clean.err` (stdout empty) | `bf3820b1350e46a31c1e58e7f5ec012a51befa4d1057b2331c2db054849b89e3` |
| `refresh-dirty.out` / `refresh-dirty.err` | `9828bb5d36d710a4a63a663aeefda6b16f16fe9a7f6833cba2babd06f596075d` / `0a5f33e6e67ee33a4e7514e847dbed46de79d99116672f8f3f76e64221ff27da` |
| `doctor-d2-dispo-after-dirty-refresh.json` | `821fbbcb659259d719bbf39f6e9918cbefd74f07e3c28dff65b6de242f0a5777` |
| dirty-refresh outputs in `dispo-e2d7ce4`: health-endpoint `post-apply.patch` / `patch-generations.json` | `187722b3f437fbd9bd1e54e0eaf88b2b2a3834707c32bf8c9945dde8e3d580c8` / `d4be4135b9aa6be767d38eb37a751b836b77a20eeebf3319c2a31692ceea4c6d` |
| `record-rbp.err` (no-lenient refusal; stdout empty) | `53eb9048b7b3865be8d4df115d48e8e2dba7c3a3f413fa4fe447cda82d15bf69` |
| `record-rbp-lenient.out` / `record-rbp-lenient.err` | `857e744b4dbd8948897204b35a00ddeb364437a50990c022734dd83224a1afee` / `76af3e6e69818bc2ce93ef864e7be69a4bae50ef269abfd0bb9b089ad5565028` |
| `dispo2-e2d7ce4` reasoning-block-preservation `patch-generations.json` (lenient re-record) | `c070d4782c7613cd144deeb7980ee80f745ad14941c8a72e5cbdb97dbc6ce08a` |
| `doctor-d2-dispo2-after-lenient-record.json` | `2a7e6626552633a1d7407fb4c08a765108d8030e98b97c5f8990bf42fae6bf2e` |
| `ems-range-eb9b3e9-to-base.patch` | `5a308b0d3c0320c65e8c8dc17a5bbf8072094d4a0840658b032a25a76c500d95` |
| Scripts: `inv1.py` / `inv2.py` / `inv3.py` / `inv4.py` / `genid.py` | `3e180a2e570a2e588c5e6195bfe85deface16e7099da840c3d42eb671b061d38` / `7f1575a50676fcd18fdaf5c43707b5e36aa5f5aa0ea25c0e84eeec049915d46e` / `78fe066bfb1e9eb4e5f276ae29483e1464962d619ed520a8f579d87caf34de46` / `10d92419fc16251c02107c783291d25cb2edfadcdad785a58a04b058771176c9` / `8f668ae4eb98af95dea0a1db925c63d195a2ac6b48078fdc99fb9f0f990830f8` |
| Scripts: `recmd-stat.py` / `rangebytes-drive.py` / `rangebytes/main.go` / `pfacts/main.go` | `eaacb0df078fd97f5c12413c9a2b58f582bef54edcc7d278547fb0584c3ae9ae` / `9653bd82a75fcb85ae6bdd604487976badb1c0e5f8a3a56f6b6323a36efb0e11` / `d78c4b9523b1f76b47419c532d0e240e59b3958c590730acaa9fc8042b506fdd` / `f1d973fa3faae1efdc0c57468ff3b7b940928fe273078982512eb863fb0783ca` |
| `depcheck.py` / `depcheck.out` (dependency edges, both pins) | `c3c2791fc233d80eca8f4d1bbbfa2ae447add220948877c85e5af31084d829cc` / `f4369447a68fcaf32963cc5d7f83c67d56bb547f7e0ec49e174ba493e4674cfa` |
| `mandiff.py` / `mandiff.out` (E vs N v1 field changes) | `cad1d43b2ce818460d686bd1c0e2359adba65570807449d8d8b03f46300c9dc7` / `3f30dcb5abd678b5a58f5c3dfd23843d0ecc590f1041528ba7b91ea827a10b01` |

## 3. Inventory and reproduction results

### 3.1 Pin summary (measured)

| Measure | E (`e2d7ce4`) | N (`4e45319`) |
|---|---|---|
| Features / with a v1 manifest / with a canonical patch | 56 / 29 / 53 | 60 / 33 / 57 |
| D2 candidates (patch, no manifest) | **24** (all `state: applied`) | **24** (same slugs, all `applied`) |
| `status.apply.base_commit`: JSON string, 40-hex, `commit` object, ancestor of HEAD | 24 / 24 / 24 / 24 | 24 / 24 / 24 / 24 (also in the master-only clone) |
| Forward apply at the base (strict / `--ignore-whitespace`) | 6 pass, 18 fail / same | 6 pass, 18 fail / same |
| Reverse apply at the base, among the 18 failures | 17 pass, 1 fail | 17 pass, 1 fail |
| Forward / reverse apply at HEAD | 0 / 0 of 24 | 0 / 0 of 24 |
| Distinct SHA-256 (= distinct patch-ids) | 18 | 18 (same bytes at both pins, 24/24) |
| Base value, E vs N | — | differs for 24/24 (remapped by `7683d3a`) |
| `doctor --check D2 --json` | exit 1; 24 × `patch-generations-missing`, severity `drift`, `fixable:false`, remediation `run tpatch feature patch refresh <slug>` | byte-identical JSON |
| v1 `generation_id` recompute (all manifests) | 47/47 match; all bases ancestors | **0/52 match**; see §6.2 |

Forward apply against HEAD fails for all 24 at both pins. A check run
against the current tree therefore cannot validate any candidate.

### 3.2 Per-slug table (measured; classes are defined in §3.3)

Column notes:
- **Dup:** G1, G2 and G3 are groups of features with byte-identical
  canonical patches.
- **Fwd / Rev @base:** isolated-index apply at that pin's status base.
- **Same patch-id as base commit:** whether the base commit's own diff,
  a later commit's diff, or no single commit's diff has the canonical
  patch-id.
- **record.md lower bound:** the narrative hint at E.
- **Range bytes:** `CapturePatchFromCommitsScoped(lower, status base)`
  compared byte-for-byte with the canonical patch.

| # | Slug | sha256 (12) | Bytes | Files | Dup | Base @E / @N | Fwd @base (E/N) | Rev @base (E/N) | Same patch-id as | record.md lower bound | Range bytes = canonical (E/N) | Class |
|---|---|---|---|---|---|---|---|---|---|---|---|---|
| 1 | anthropic-beta-1m-detection | `17e16d557996` | 40771 | 11 | G1 | `3ddab1d` / `4afb99d` | fail/fail | pass/pass | no single commit | `497b222` | yes / yes | B |
| 2 | chat-completions-native-reroute | `0b983aaf6f03` | 11130 | 2 | — | `4b3ec69` / `8929aea` | pass/pass | fail/fail | later commit | `4b3ec69` | — | A |
| 3 | effort-model-suffix | `208e07e13b33` | 15662 | 3 | — | `df4378e` / `c381558` | fail/fail | fail/fail | no single commit | `eb9b3e9` | no (+2 B) / no (+2 B) | D |
| 4 | graceful-shutdown-fix | `353df575c18b` | 775 | 1 | — | `9eb1df9` / `e666451` | pass/pass | fail/fail | later commit | `HEAD~1` | — | A |
| 5 | health-endpoint | `0925b7da7612` | 14793 | 8 | G2 | `ac4fefd` / `3c9f830` | fail/fail | pass/pass | base commit | `6437629` | yes / yes | B |
| 6 | hide-internal-models | `0925b7da7612` | 14793 | 8 | G2 | `ac4fefd` / `3c9f830` | fail/fail | pass/pass | base commit | `6437629` | yes / yes | B |
| 7 | internal-suffix-resolution | `17e16d557996` | 40771 | 11 | G1 | `3ddab1d` / `4afb99d` | fail/fail | pass/pass | no single commit | `497b222` | yes / yes | B |
| 8 | log-model-display-name | `0925b7da7612` | 14793 | 8 | G2 | `ac4fefd` / `3c9f830` | fail/fail | pass/pass | base commit | `6437629` | yes / yes | B |
| 9 | messages-tool-result-validation | `ee0064030582` | 12233 | 5 | — | `2104afc` / `e164931` | fail/fail | pass/pass | base commit | `HEAD~1` | yes / yes | C |
| 10 | model-vendor-filter | `0925b7da7612` | 14793 | 8 | G2 | `ac4fefd` / `3c9f830` | fail/fail | pass/pass | base commit | `6437629` | yes / yes | B |
| 11 | native-payload-sanitization | `78084d3de868` | 15454 | 6 | G3 | `497b222` / `add7742` | pass/pass | fail/fail | no single commit | — | — | A |
| 12 | per-generation-thinking | `d5f06915c162` | 15914 | 4 | — | `ad9eef7` / `b53dec2` | fail/fail | pass/pass | no single commit | `497b222` | yes / yes | B |
| 13 | reasoning-block-preservation | `41014a3fc1c8` | 4907 | 3 | — | `6237ec5` / `2b54267` | fail/fail | pass/pass | base commit | `1bda6bc` | yes / yes | B |
| 14 | responses-replay-id-validation | `a640dc2a0f87` | 5687 | 3 | — | `6f39192` / `87cbb64` | pass/pass | fail/fail | no single commit | — | — | A |
| 15 | responses-stream-abort-propagation | `31b7be1dbc14` | 20347 | 6 | — | `73cbb0b` / `452d8b7` | fail/fail | pass/pass | base commit | `HEAD~1` | yes / yes | C |
| 16 | responses-stream-arg-divergence-guard | `0b712bd7308a` | 6262 | 2 | — | `0713ed4` / `a8b9e63` | fail/fail | pass/pass | base commit | `HEAD~1` | yes / yes | C |
| 17 | responses-stream-error-events | `fe70bb5479ec` | 11826 | 4 | — | `037b03e` / `1c5d2ac` | fail/fail | pass/pass | base commit | `HEAD~1` | yes / yes | C |
| 18 | responses-stream-stable-ids-and-created | `f5c96a29ff43` | 6209 | 2 | — | `63731b3` / `d9483d7` | fail/fail | pass/pass | base commit | `HEAD~1` | yes / yes | C |
| 19 | responses-via-messages | `358eedcb7fa9` | 8853 | 5 | — | `eb9b3e9` / `e37ba2f` | fail/fail | pass/pass | no single commit | `b51a47d` | yes / yes | B |
| 20 | srvx-signal-fix | `2145ab058e19` | 2285 | 2 | — | `601559f` / `04c3302` | fail/fail | pass/pass | base commit | `HEAD~1` | yes / yes | C |
| 21 | startup-model-count | `0925b7da7612` | 14793 | 8 | G2 | `ac4fefd` / `3c9f830` | fail/fail | pass/pass | base commit | `6437629` | yes / yes | B |
| 22 | three-tier-routing | `1c4668e28771` | 34328 | 15 | — | `ac4fefd` / `3c9f830` | fail/fail | pass/pass | no single commit | `8a8627b` | yes / yes | B |
| 23 | three-tier-routing-tests | `78084d3de868` | 15454 | 6 | G3 | `497b222` / `add7742` | pass/pass | fail/fail | no single commit | — | — | A |
| 24 | tool-streaming-id-preservation | `8615531c38dd` | 21056 | 3 | — | `a2f0316` / `3706bbc` | pass/pass | fail/fail | no single commit | — | — | A |

**Duplicate groups.**
- G1, 40,771 B: rows 1 and 7.
- G2, 14,793 B: rows 5, 6, 8, 10 and 21. Their shared base `ac4fefd` is
  "feat: implement 5 cosmetic features from tpatch stress test".
- G3, 15,454 B: rows 11 and 23, both in the forward-compatible six.

At N, the abbreviated `record.md` hints were not remapped:
- `497b222`, `4b3ec69`, `eb9b3e9`, `1bda6bc`, `b51a47d` and `8a8627b`
  resolve in the full scratch clone but are **not ancestors of N**, and
  they are **absent from a master-only clone**.
- Only full 40-hex hints were remapped; for G2, `643762…` became
  `abdefd7…`.
- Range reproduction at N still matches because the rewrite preserved
  trees. That is an inference from byte equality across the two
  histories.

### 3.3 Cause classes

Brief taxonomy, for the 18 failures (measured):

| Cause | Count | Evidence |
|---|---|---|
| Later edit | 0 | For every file of every failure, the blob at the base equals the patch's post-image (`index …..<new>`), not a later state. |
| Cumulative dependency | 0 | For all 18, `diff(lower, base)` restricted to the patch's own paths has the canonical patch-id. No other feature's bytes are needed. |
| Path missing | 0 | The per-file errors are `create-target-exists` (new file already present) and `preimage-earlier-than-base`. No missing path. |
| Whitespace/EOL | 0 | `--ignore-whitespace` changes no result at either pin. |
| **Other: the recorded base is the post-image** | **17** | Reverse apply passes at the base. Range capture from the lower bound to the base is byte-identical to the canonical patch. |
| **Other: post-image base plus corrupt canonical bytes** | **1** | effort-model-suffix (see class D). |

Classes used in §3.2 (identical at E and N):

- **A, the pre-image base (6):**
  - Forward apply passes at the status base.
  - chat-completions-native-reroute and graceful-shutdown-fix are
    committed-range records written 2026-05-15, where `record.md` names
    the range.
  - The other four have no range phrase. One says "working tree"; three
    give no capture mode.
- **B, post-image base with an explicit `record.md` lower bound (11):**
  - The lower bound is an ancestor at E and the patch forward-applies
    there.
  - Range bytes are identical at both pins.
  - For 6 of the 11, the hint is stale at N (see §3.2).
- **C, post-image base with a `HEAD~1` hint (6):**
  - The base commit is the landing commit (its own diff has the
    canonical patch-id).
  - `<base>^` forward-applies, and range bytes from `<base>^` are
    identical at both pins.
  - The `HEAD~1` text cannot be resolved without knowing the historical
    HEAD.
- **D, post-image base plus corrupt bytes (1), effort-model-suffix:**
  - `git apply --stat` fails with "corrupt patch at line 488": the final
    hunk is one context line short. Both forward and reverse apply fail.
  - The production range capture `eb9b3e9..df4378e` is 15,664 B. It
    equals the canonical bytes plus `" \n"` exactly (2 bytes).
  - `pfacts` still returned a patch-id and strict paths for the corrupt
    bytes, so those parsers do not detect this corruption.
  - The stored `status.json` already records `verify.passed: false`
    (read from the artifact; verify was not run).

**Root cause (inference from dates plus the changelog; the CLI version
used historically is not recorded).**

- **The post-image bases.** `record.md` "Recorded" times for all 18
  failures fall between 2026-04-27 and 2026-05-01, and every one is a
  committed-range capture. The two range records that pass were written
  on 2026-05-15. v0.8.0 (2026-05-14) changed `record` to persist "the
  resolved lower bound for all committed-range modes" instead of HEAD
  (`CHANGELOG.md:2236`, `:2411-2415`); current code is
  `internal/cli/cobra.go:1963-1980`. Working-tree capture still stores
  HEAD, which is the pre-image when edits are uncommitted. That explains
  the four non-range passes.
- **effort-model-suffix.** It was recorded 2026-04-29, before v0.6.3
  (2026-05-10) fixed "an over-eager `strings.TrimSpace`" that ate the
  final hunk's trailing whitespace (`CHANGELOG.md:2605`, `:2612-2624`;
  current `normalizePatchTail` is at `internal/gitutil/gitutil.go:585-590`).

### 3.4 Facts derivable from the patch alone

Measured with the production parsers for 24/24:

| Fact | Result | Soundness |
|---|---|---|
| SHA-256 and byte length | 24/24 | Always sound; this is the binding key. |
| `git patch-id --stable` (ADR-024 D6) | 24/24, including the corrupt D patch | Sound as an identity only after a git-apply parse check, because it accepts corrupt bytes. |
| Strict touched / affected paths and effects | 24/24. Touched equals affected for all 24. 134 effects: 98 modify and 36 add, all mode `100644`. No rename, delete, binary or mode change. | Sound only when the effects parse **and** `git apply --stat` parses. Patch paths never reconstruct operator pathspecs (PRD §7). |

Unavailable from the patch, and recorded nowhere in typed form:
- `capture.mode`, `capture.pathspecs`, `capture.claim_ids`
- `upper` and the recipe hash at capture
- the dependency snapshot
- capture time and author

`record.md` is narrative, not typed evidence:
- Its Change Summary diffstat never matches the patch's path set
  (0/24). It typically lists `.tpatch/` bookkeeping files.
- Its `Files changed` and `Patch size` match the current bytes (24/24).
- Its range text is stale at N for 6 hints.

Git can independently recover a lower/upper pair only by the
range-reproduction proof in §3.2. That is derived candidate evidence,
not historical capture provenance.

### 3.5 Doctor D2 and the refresh dead end (reproduced)

- **Clean tree (disposable copy).**
  - `tpatch feature patch refresh health-endpoint` exits 0. Stdout is
    empty; stderr is `no patch byte change; refresh skipped`.
  - Patch and status hashes are unchanged, no manifest is created and
    `git status` stays clean.
  - The message is printed because the live working-tree capture was
    empty (`internal/cli/feature_patch.go:89-96`). No comparison with
    the canonical bytes happens.
- **Dirty tree (same copy, one appended `README.md` line).**
  - The same command exits 0 with "Amended patch for health-endpoint
    (amend-refresh, 1102 bytes, 1 files)", a recipe-drift warning and
    "recipe coverage: incomplete".
  - It replaced the 14,793-byte historical patch with a README diff
    (`187722b3…`).
  - It created `patch-generations.json` with generation 1
    (`pg_8cc91f5f4ef5`, `amend-refresh`), `base_commit` set to the old
    post-image `ac4fefd…`, capture `working-tree-all` and
    `touched_paths: ["README.md"]`. It also wrote
    `patches/002-refresh.patch` and three recipe sidecars
    (`recipe-capture-event.json`, `recipe-coverage.json`,
    `recipe-stale.json`), and modified `status.json` (from
    `git status --porcelain` in the copy).
  - D2 then reported **23** findings: the feature passed D2 with the
    wrong bytes.
  - Refresh sets `base_commit` only when it is empty
    (`internal/cli/feature_patch.go:155-159`), and always stamps capture
    `working-tree-all` (`:190-193`).

### 3.6 Native range re-record (disposable copy, one slug)

`tpatch record reasoning-block-preservation --from 1bda6bc… --to 6237ec5…`:
- **Without `--lenient`:** exit 1 with "record refuses: patch does not
  round-trip against working tree", and no write. The default check
  reverse-applies against the current working tree
  (`internal/cli/cobra.go:1806-1827`, `internal/gitutil/gitutil.go:640`),
  and later features have changed those files.
- **With `--lenient`:** exit 0.
  - The canonical patch SHA-256 is unchanged (`41014a3f…`); the output
    says "no content change … skipping numbered audit snapshot".
  - It created a native generation 1: `pg_432582ad0847`, kind `record`,
    capture `committed-range`, `base_commit` `1bda6bc…`, `upper` the old
    status base `6237ec5…`.
  - It rewrote `status.apply.base_commit` to the lower bound.
  - It rewrote `record.md`: the historical "Recorded" time and narrative
    are replaced, and the old status base survives as `upper`.
  - It wrote three recipe sidecars (`recipe-stale.json`, coverage
    `incomplete`) and printed three later-touch warnings.
  - Afterwards, all 48 IDs in the copy recompute (48/48) and D2 reports
    23 findings.

Only this slug was run end-to-end. §3.2 shows byte-identical range
reproduction for 16 more, measured read-only.

### 3.7 Dependency and supersession context (measured)

- Candidates are **parents** in 12 dependency edges at E (5 hard) and
  14 at N (7 hard). No candidate is a dependency child, and no feature
  has supersession.
- All 7 soft edges at each pin snapshot the candidate parent in the
  child's latest generation as `parent_generation: 0` with an empty
  SHA. This is the legacy-parent shape
  (`internal/workflow/patch_generations.go:245-272`).
- The 7 hard edges at N come from 6 children:
  - 5 have a manifest whose single generation carries
    `dependencies: []`, with no parent snapshot at all (4 children at
    E);
  - `reasoning-roundtrip` has no manifest.
- Evidence: `depcheck.out`.

## 4. Issue claims checked

| # | Claim (issue body; there are no comments) | Verdict | Evidence |
|---|---|---|---|
| 1 | `copilot-api@e2d7ce4` has 24 pre-manifest features with a canonical patch and no manifest. | **Confirmed**, also at N (same 24 slugs). | §3.1 |
| 2 | D2 reports each as non-fixable and recommends `feature patch refresh <slug>`. | **Confirmed**, at both pins (exit 1, byte-identical JSON). | §3.1, `internal/workflow/doctor_d2.go:12`, `:24-33` |
| 3 | Refresh returns `no patch byte change; refresh skipped` and cannot create the manifest. | **Confirmed** on a clean tree. **Refined:** the message reflects an empty live capture, not a byte comparison. | §3.5, `internal/cli/feature_patch.go:89-96` |
| 4 | Re-recording against the current tree risks changing intact historical patches. | **Confirmed and strengthened.** The D2-recommended refresh on a dirty tree replaced the patch and cleared D2. **Changed in part:** a committed-range re-record reproduces identical bytes (17 read-only, 1 end-to-end), but only with `--lenient`. | §3.5, §3.6 |
| 5 | The downstream report was too broad: all 24 have a non-empty, reachable base. | **Confirmed** at both pins: 40-hex, commit, ancestor. At N the bases also resolve in a master-only clone. | §3.1 |
| 6 | Only 6 of 24 apply cleanly to the candidate; 18 do not. | **Confirmed** at both pins, with and without `--ignore-whitespace`. **Cause changed:** 17 are post-image bases and 1 is also corrupt; none is a later edit or a whitespace issue. | §3.2, §3.3 |
| 7 | Historical `capture.mode` and `capture.pathspecs` are unavailable. | **Confirmed** for typed state. **Nuance:** `record.md` narrates a committed-range capture for 20, "working tree" for 1 and nothing for 3. That text is untyped, partly stale at N and its diffstat is wrong 24/24. No pathspecs are recorded anywhere. | §3.3, §3.4 |
| 8 | Copying the candidate or inventing capture fields would make inconsistent evidence look authoritative. | **Confirmed concretely.** Copying 18/24 bases would give generations whose "base" is the post-image, contradicting `docs/feature-layout.md:124`. | §3.2 |
| 9 | ADR-024 D4 forbids historical backfill in v1. | **Confirmed.** | `docs/adrs/ADR-024-patch-generation-manifest-boundary.md:129-155` |
| P1 | Acceptance: a dry run reports all 24 bases and reproduces 6/18. | **Reproduced by this procedure**; no dry-run command exists. | §2, §3 |
| P2 | Acceptance: existing v1 generation IDs are not weakened. | **Not verified for #20.** No #20 path touches v1. At N, though, 52/52 IDs are already non-recomputable because of the downstream remap. This is #29 territory (§6.2). | `genid-4e45319.json` |

## 5. Contract inputs: the adoption half of the receipt

These are proposals. Each lists options and a recommendation (**Rec**).

### 5.1 Classification of a candidate

The four classes asked for in the issue map onto the PRD's field states
(PRD §7: derived, candidate, validated, inconsistent, unknown, blocking).

| Class | Meaning | Fixture count (E and N) |
|---|---|---|
| `recorded-unbound` | A status base exists but has not been probed. This is the state of every candidate before assessment; never persisted. | 24 before assessment |
| `validated` | Every eligibility check in §5.3 passes, including full forward apply at the status base in an isolated index. | 6. **4** if cross-feature duplicates block (Q2). |
| `inconsistent` | The evidence exists but contradicts the base semantics. Named blockers: `base-is-postimage` (17), `patch-unparseable` (1, plus post-image), `duplicate-canonical-bytes`, `base-not-ancestor`, `base-not-full-oid`. | 18 (+2 if Q2 blocks the G3 pair) |
| `unavailable` | No usable base: empty, missing object, non-commit, or a shallow/partial history boundary. | 0 in this fixture |

**What a validated adoption may authorize** (PRD §10 item 7: validated
acceptance only):
- a distinct, non-fixable `legacy-adopted` D2 advisory in place of
  `patch-generations-missing`;
- a verify/status annotation such as "legacy identity validated at
  `<base>`; capture unknown";
- exact-input idempotence for re-assessment.

**What it never authorizes:**
- V10 / R24 passage. Attestation and adoption never pass V10
  (`docs/adrs/ADR-013-verify-freshness-overlay.md:780`,
  `docs/prds/PRD-verify-freshness.md:1059`).
- Any V7/V8 or other pass/fail change.
- A `parent_generation` or dependency snapshot
  (`internal/workflow/patch_generations.go:245-272`).
- The ADR-026 D5 stale-parent overlay.
- The hard-edge binding in `overlapMemberBinding` (E4 and the A3
  explaining gate), which keeps reporting legacy
  (`internal/workflow/verify_overlap.go:390-399`, `:372`;
  `internal/workflow/verify_closure_history.go:994`).
- A fixup/amend prior generation.
- A touched-path source for later-touch or reconcile. Those readers
  already fall back to the patch or recipe
  (`internal/workflow/writefile_safety.go:509-537`,
  `internal/workflow/reconcile_derivation.go:89-131`).
- Coverage, event or replay eligibility.
- Any v1 entry, `pg_` ID or reserved `import` / `manual-metadata` kind
  (`internal/store/patch_generations.go:165-170`, `:286`).

### 5.2 Receipt identity and what it binds

- **Options.**
  - (a) Key by slug only.
  - (b) Key by (slug, raw patch SHA-256), with a content-addressed id.
  - (c) Bind HEAD too.
- **Rec: (b).** Binding HEAD (c) would invalidate the receipt on every
  commit, and PRD §8 already requires a re-check when HEAD changes
  instead.
- **File.** One file per feature, `artifacts/patch-adoption.json` (the
  PRD §7 name). Versioned (`version: 1`) and strictly decoded (unknown
  fields rejected, like `internal/store/patch_generations.go:101`). It
  carries a `case: "adoption"` discriminator so #29's correction can
  share the envelope.
- **`receipt_id`.** `pa_` + the full 64-hex SHA-256 over the
  NUL-separated identity tuple. The prefix and length are deliberately
  different from 12-hex `pg_`
  (`internal/store/patch_generations.go:254-276`). The tuple is:
  - schema version and case;
  - slug;
  - patch SHA-256 and byte length;
  - patch-id and algorithm `stable`;
  - SHA-256 of the normalized effect list;
  - base full OID and object format (`sha1`/`sha256`);
  - base source `status.apply.base_commit`;
  - probe id (e.g. `isolated-index-forward-apply/v1`).
- **Excluded from identity and from the file:** timestamps (ADR-024 D3
  precedent, `:107`), CLI version, host and paths. That keeps reruns
  byte-identical across CLI upgrades. CLI version belongs in the
  assessment report (PRD §8), not the receipt.
- **Per-field state.** Each fact carries its state (`derived` /
  `validated`). The unavailable fields are listed explicitly with state
  `unknown`: capture mode, pathspecs, claim ids, upper, recipe at
  capture, dependencies, time and author. Unknown pathspecs are never an
  empty list (PRD §7).
- **Touched paths are not stored.** Readers recompute them from the
  bytes, which avoids an authority-looking list (ADR-036 D9,
  `docs/adrs/ADR-036-recipe-coverage-authority.md:1674`).
- **The receipt does not modify** `status.json`, the patch, `record.md`
  or any v1 manifest.

### 5.3 Eligibility

Every check passes, under the feature lock, with a recheck before
publication:

1. No `patch-generations.json` at all. If one is present, the case
   belongs to #29 or native writers and is refused here. A malformed one
   blocks and stays visible (ADR-024 D7, `:218-252`).
2. The feature state passes the same gates refresh and record use
   (e.g. `refuseIfUnappliedBaselinePending`,
   `internal/cli/feature_unapply.go:437`).
3. The canonical patch is present, non-empty and a regular file under
   the feature directory, with a safe relative path and no symlink.
4. The patch parses both through the strict effects grammar **and**
   `git apply --stat`. That catches class D, which patch-id and the strict
   parsers accept.
5. The base:
   - is exactly `status.apply.base_commit`;
   - is a full-length lowercase OID in the repository's object format,
     so abbreviations, `HEAD~1` and `x^` are refused;
   - is a `commit` object present locally, not behind a shallow or
     partial boundary;
   - is an ancestor of HEAD.
6. The full patch forward-applies in an isolated index seeded from the
   base, strictly, with no whitespace relaxation.
7. No other feature's canonical patch has the same SHA-256, unless the
   operator decides otherwise (Q2).
8. No existing receipt with a different identity. The same identity is
   a no-op.

The live working tree is never captured or consulted, so the result
must not depend on dirty state.

### 5.4 Reader precedence

| Reader | Valid v1 manifest | No manifest, valid receipt | No manifest, stale or invalid receipt | No manifest, no receipt |
|---|---|---|---|---|
| verify | Native, unchanged. The receipt is ignored. | Annotation only. V7/V8/V10/R24 and E4/A3 unchanged. | Annotation naming the stale reason; no fallback. | Unchanged |
| doctor D2 | Unchanged. A leftover receipt gives `legacy-adoption-superseded` (info). | New `legacy-adopted` advisory, `fixable:false`, no refresh remediation | `legacy-adoption-stale` / `-invalid` naming the reason | `patch-generations-missing` with an **assessment** remediation, never refresh; names the blocker when known |
| `doctor --fix` | No adoption, no candidate selection, no recapture (PRD §7.1) | Same | Same | Same |
| status / list | Unchanged | Shows "legacy-adopted" | Warns, like the manifest warning (`internal/cli/cobra.go:590-596`) | Unchanged |
| dependencies / stale-parent | Unchanged | Unchanged: legacy parent, gen 0 (`internal/workflow/parent_generation_stale.go:24-26`) | Unchanged | Unchanged |
| refresh / fixup / amend / record | Native | Not a prior generation. The first genuine capture starts native gen 1 (`internal/workflow/patch_generations.go:53`), and the receipt becomes superseded without being edited. | Same | Same |
| generation / reconcile readers | Native | Never converted into v1 entries | Same | Same |

"Valid" is recomputed at every read (ADR-036 D9):
- strict decode and a known version;
- the slug matches;
- the stored patch SHA-256 equals the current bytes;
- the base is still a commit and an ancestor of HEAD;
- the `receipt_id` recomputes.

Any failure is reported with its reason; readers never silently choose
another evidence source (PRD §8).

### 5.5 Publication and partial-publication recovery

- **Options.**
  - (a) Single-file atomic publish.
  - (b) A bounded journal (PRD §10 item 8).
- **Rec: (a) for the #20 half**, because adoption writes exactly one new
  file. The flow:
  1. Take a feature-scoped lock (precedent:
     `internal/workflow/operation_candidate_lifecycle.go:240`).
  2. Recheck every input under the lock: the patch SHA-256,
     `status.apply.base_commit`, manifest absence, receipt absence or
     identity, HEAD ancestry and the probe.
  3. Write a temp file in the same directory and rename it into place
     (`internal/store/store.go:874-900` pattern, temp
     `.<name>.tmp-*`).
- **Crash cases.**
  - Crash before rename: an orphan temp file that readers ignore,
    doctor reports and the next run removes.
  - Crash after rename: a complete receipt; the rerun is a no-op.
  - In both cases the rerun is the recovery (ADR-036 D10, `:1743`).
- **When a journal is needed.** A journal is required only if a later
  design also writes `status.json`, D2 caches or #29's correction in the
  same operation. #29 should state whether its correction stays
  single-file.

### 5.6 Disposition of the 18 (not adoption)

PRD §7 calls for repair, re-record or non-support, not copied bases.

**Classes B and C (17): genuine native range re-record.**
- `record --from <lower> --to <status base>` reproduces identical bytes
  (§3.2, §3.6). It creates a truthful v1 gen 1 whose `upper` keeps the
  old base, a "genuine future capture" (PRD §7.1).
- Today this needs `--lenient`, writes recipe sidecars and rewrites
  `record.md`. See Q4.
- The lower bound comes from narrative (B) or a parent walk (C). The
  operator chooses it and the assessment report shows its proof.

**Class D (1): repair.**
- A re-record yields different bytes (+2 B), a visible patch change
  that the operator must accept.
- It is never adoptable.

### 5.7 Refusal and result fixtures

| # | Setup | Expected | Why |
|---|---|---|---|
| F1 | Valid v1 manifest present | Refuse `manifest-present` (route to native or #29) | Adoption and correction are mutually exclusive |
| F2 | Malformed manifest (unknown field) | Refuse `manifest-malformed`; D2 keeps reporting it | ADR-024 D7 |
| F3 | `post-apply.patch` absent, `has_patch:true` | Refuse `patch-absent` | No bytes to bind |
| F4 | Patch with the final context line removed (effort-model-suffix shape) | Refuse `patch-unparseable`, even though patch-id succeeds | Class D, measured |
| F5 | Empty base | Refuse `base-empty` | Unavailable |
| F6 | Abbreviated base (`20461a2` shape) | Refuse `base-not-full-oid`; never expanded | Measured in N manifests; the v1 validator accepts it |
| F7 | Revision-expression base (`2ce3ad8^`, `HEAD~1`) | Refuse `base-not-full-oid` | Same |
| F8 | Base names a tree or blob | Refuse `base-not-commit` | Object-type check |
| F9 | Base not an ancestor (E base checked out at N) | Refuse `base-not-ancestor` | History rewrite |
| F10 | Base object missing (master-only clone, E base) | Refuse `base-missing` (distinct from F9) | Measured: E objects are absent on master |
| F11 | Post-image base (the health-endpoint shape) | `inconsistent`, `base-is-postimage`; no write; report the range proof read-only | 17 of 18 |
| F12 | Forward and reverse both fail at the base | `inconsistent`, `base-incompatible`; no write | Generic |
| F13 | Two features with identical bytes (G3) | Refuse `duplicate-canonical-bytes` unless Q2 decides otherwise | Mirrors record's collision refusal (`internal/cli/cobra.go:1765-1773`) |
| F14 | Rerun with identical inputs, including after HEAD advances | No-op; file bytes unchanged | Exact-input idempotence |
| F15 | Existing receipt with a different identity | Refuse `receipt-conflict` | No silent overwrite (Q3) |
| F16 | Patch or status base changed between probe and rename (injected) | Refuse `input-changed`; no file | Lock-held recheck |
| F17 | Unrelated dirty file, then adopt | Same result and bytes as clean | No live capture (§3.5 hazard) |
| F18 | `doctor --fix` on candidates | No receipt, no manifest, no patch change | PRD §7.1 |
| F19 | `feature patch refresh` on a clean candidate | No receipt or manifest created; message unchanged or improved | §3.5 |
| F20 | Patch bytes edited after adoption | Receipt `stale` (SHA mismatch) at read; D2 `legacy-adoption-stale` | Read-time recompute |
| F21 | Verify on a validated-adopted feature with hard edges | E4/A3 and V10/R24 results identical to no receipt; annotation only | Never authority |
| F22 | Receipt with an unknown field, unknown version or wrong slug | Reader `invalid`; adoption refuses to overwrite | Strict decode |
| F23 | Feature in a disallowed state (unapply baseline pending) | Refuse with the existing state error | Writer gate parity |
| F24 | Patch path is a symlink or escapes the feature directory | Refuse `unsafe-path` | Path safety |
| F25 | SHA-256 object-format repository | A 64-hex base is accepted; a 40-hex base is refused | Object-format aware |
| F26 | Crash injected before rename | No receipt; orphan temp reported; the rerun succeeds | §5.5 |
| F27 | Later native record on an adopted feature | Native gen 1; receipt superseded and unedited; D2 info | Native wins |
| F28 | Mixed fixture: the 24 at E | Exactly 6 (or 4) validated, 17 `base-is-postimage`, 1 `patch-unparseable`; no write for the 18 | Acceptance of the dry run |

## 6. Interactions

### 6.1 #19 (recipe receipt)

- Adoption binds only patch identity. The V10 anchor and R24 belong to
  #19's recipe receipt alone.
- The re-record path (§3.6) writes `recipe-stale.json`,
  `recipe-capture-event.json` and `recipe-coverage.json` for slugs whose
  recipe history #19 is assessing. Sequence any re-record disposition
  after #19 settles those slugs, or record the stale outcome explicitly.

### 6.2 #29 (same-byte binding correction)

- **Mutually exclusive preconditions:** adoption needs no manifest;
  correction needs one. Both use one envelope with a `case`
  discriminator.
- **N evidence for #29 (measured):**
  - Of the 47 generations common to both pins, N changed `base_commit`
    in 45 and `upper` in 2. It changed no `generation_id`, so 0/52
    recompute at N (`mandiff.out`, `genid-4e45319.json`).
  - Two v1 bases are not full OIDs at both pins (`20461a2` and
    `2ce3ad8^`). At N they are not ancestors, and they are absent from
    the master-only clone.
  - v1 validation checks neither base syntax nor ID recomputation
    (`internal/store/patch_generations.go:111`), so these pass load.
- **Lesson for the adoption receipt:** a rewrite must make the receipt
  stale (F9/F10), never silently remap it. Its base is validated and
  revalidated at read time.

### 6.3 ADR-024 D4 / D7 and the proposed amendment

- D4 (`:129-155`) stays in force: no v1 backfill, no partial hash-only
  entry and no `pg_` IDs.
- D7 (`:218-252`): a malformed manifest blocks adoption.
- The receipt is the separate typed namespace that the amendment
  (`:357-389`) asks for.
- The deferred "audit guarantees for any future backfill" (`:391`)
  remain unaddressed by design, because adoption is not a backfill.

### 6.4 ADR-013 D15 / R24

Unchanged. Adoption is not a `RecipeProvenance`, and V10 still fails
`recipe-provenance-unavailable` where it does today.

### 6.5 ADR-036

- D9 (`:1674`): readers recompute every binding.
- D10 (`:1743`): publish last; the rerun is the recovery.
- Adoption creates no coverage authority, and the D2 observation rules
  (`:455`) are not involved.

### 6.6 ADR-026 D5 (`:105`)

The stale-parent overlay keeps ignoring legacy parents. Adoption does
not make a candidate a versioned parent.

### 6.7 #1 / ADR-028 supersession (`docs/adrs/ADR-028-supersession-edge-model.md:105`)

- No candidate takes part in supersession at either pin.
- Adoption must not supply supersession identity; it stays per-feature.

## 7. Open questions for the operator

1. **Q1: candidate source.**
   - The options: `status.apply.base_commit` only, or also `record.md`
     hints or operator-supplied bases.
   - **Rec:** the status base only for persistent adoption. Hints and
     the range proof appear read-only in the report and feed the
     re-record disposition (§5.6). This keeps narrative text from
     becoming validated authority.
2. **Q2: cross-feature byte duplicates.** Nine candidates are involved,
   two of them in the validated six (G3).
   - The options: refuse, or allow with a recorded reason.
   - **Rec:** refuse by default, mirroring `record`'s collision refusal.
     Decide separately whether an acknowledged override may be stored in
     the receipt.
3. **Q3: replacing a receipt** after a history rewrite or patch change.
   - **Rec:** no remap verb. Require an explicit replace that names the
     old `receipt_id` (compare-and-swap) and re-runs the full
     eligibility check. Never infer remaps from another tool's output.
4. **Q4: disposition of the 17 reproducible post-image slugs and the
   corrupt one.**
   - The options:
     - (a) Document `record --from/--to --lenient` as an operator action
       now.
     - (b) A separate follow-up that validates committed-range
       round-trip against `--to` instead of the working tree, keeps the
       historical `record.md` text, and avoids recipe side effects.
     - (c) Non-support.
   - **Rec:** (b), as its own issue. Until then, non-support with a
     read-only report naming the reproducible range. effort-model-suffix
     needs an explicit byte-changing repair decision.

## Autonomous choices

- Reachability means `git merge-base --is-ancestor`. Both pins share one
  scratch clone, so E's objects stay present; a separate master-only
  clone tested what is missing.
- Detached pin worktrees were used for reads. Separate disposable
  `git worktree add` copies were used for every `.tpatch/` write.
- Patch facts and range bytes were computed by scratch Go tools that
  import the production parsers and capture function, not by
  reimplementations.
- The temp index path was absolute, so `git read-tree` never wrote an
  index inside a downstream worktree.
- `record.md` was parsed by regex and treated as narrative only.
- The `" \n"` repair of effort-model-suffix was used only as a scratch
  diagnostic.
- The "Same patch-id as" column checks single commits; multi-commit
  ranges are covered by the range-byte column.

## 8. Claims-audit appendix (base `57068039e4619d270f273f3e6dcdfa77f19cc2aa`)

| Claim | Anchor |
|---|---|
| D2's missing-manifest predicate and remediation text; fixable false | `internal/workflow/doctor_d2.go:12`, `:14-33` |
| D2 malformed/unreadable findings | `internal/workflow/doctor_d2.go:38-56` |
| Refresh: state gate, manifest load, live capture, empty → "no patch byte change; refresh skipped" | `internal/cli/feature_patch.go:74`, `:77`, `:89-96` |
| Refresh sets base only if empty; capture `working-tree-all` | `internal/cli/feature_patch.go:155-159`, `:190-193` |
| State-gate helper | `internal/cli/feature_unapply.go:437` |
| Missing manifest loads as empty with nil error; strict decode | `internal/store/patch_generations.go:88-108`, `:101` |
| Validator does not check base syntax or recompute IDs | `internal/store/patch_generations.go:111` |
| Kind enum includes reserved `import` / `manual-metadata`; not writable | `internal/store/patch_generations.go:165-170`, `:286` |
| `ComputeGenerationID` inputs | `internal/store/patch_generations.go:254-276`, `:295` |
| A missing manifest loads empty, so the first native append is gen 1 | `internal/workflow/patch_generations.go:53`; `internal/store/patch_generations.go:288-293` |
| Touched paths are strict-parsed from patch bytes at append | `internal/workflow/patch_generations.go:124`, `internal/workflow/patch_effect_adapters.go:52` |
| Legacy parent snapshot (gen 0, empty SHA) | `internal/workflow/patch_generations.go:245-272` |
| Stale-parent ignores legacy parents | `internal/workflow/parent_generation_stale.go:20-30` |
| Hard-edge binding reports a legacy feature; used by E4 and A3 | `internal/workflow/verify_overlap.go:372`, `:390-399`; `internal/workflow/verify_closure_history.go:994` |
| Later-touch path union (manifest plus recipe) | `internal/workflow/writefile_safety.go:509-537` |
| Reconcile touched-path fallback to the canonical patch | `internal/workflow/reconcile_derivation.go:89-131` |
| Status/list warn on a malformed manifest | `internal/cli/cobra.go:590-596` |
| Record: cross-feature collision refusal and override | `internal/cli/cobra.go:1765-1773` |
| Record range capture call | `internal/cli/cobra.go:1624-1625` |
| Record round-trip validation against the working tree; `--lenient` | `internal/cli/cobra.go:1806-1827`; `internal/gitutil/gitutil.go:640` |
| Range record persists the resolved lower bound | `internal/cli/cobra.go:1963-1980` |
| Apply / implement set base to HEAD | `internal/cli/cobra.go:1094-1098`; `internal/cli/phase2.go:193-194` |
| Range capture function and excludes | `internal/gitutil/gitutil.go:539-560` |
| Tail normalization (post-v0.6.3) | `internal/gitutil/gitutil.go:565-590` |
| Stable patch-id | `internal/gitutil/patch_id.go:18-24` |
| Strict effects / paths | `internal/gitutil/patch_effects.go:183`, `:328`, `:361` |
| Atomic temp-and-rename write | `internal/store/store.go:874-900` |
| Feature-scoped lock precedent | `internal/workflow/operation_candidate_lifecycle.go:240` |
| Canonical patch is the full diff against `status.apply.base_commit` | `docs/feature-layout.md:124` |
| v0.8.0 lower-bound change; v0.6.3 `TrimSpace` fix | `CHANGELOG.md:2236`, `:2411-2415`; `CHANGELOG.md:2605`, `:2612-2624` |
| ADR-024 D3, D4, D6, D7, amendment, deferred backfill audit | `docs/adrs/ADR-024-patch-generation-manifest-boundary.md:107`, `:129-155`, `:189`, `:218-252`, `:357-389`, `:391` |
| ADR-013 D15 (V10) | `docs/adrs/ADR-013-verify-freshness-overlay.md:780` |
| R24 `recipe-provenance-unavailable` | `docs/prds/PRD-verify-freshness.md:1059` |
| ADR-036 D2, D9, D10 | `docs/adrs/ADR-036-recipe-coverage-authority.md:455`, `:1674`, `:1743` |
| ADR-026 D5 | `docs/adrs/ADR-026-patch-amendment-policy.md:105` |
| ADR-028 (supersession; GH #1 reference) | `docs/adrs/ADR-028-supersession-edge-model.md:1-3`, `:105` |
| PRD §2.4, §7, §7.1, §8, §10, §11 | `docs/prds/PRD-legacy-migration-adoption.md:147`, `:424-464`, `:466-481`, `:483-516`, `:597-652`, `:654-678` |
