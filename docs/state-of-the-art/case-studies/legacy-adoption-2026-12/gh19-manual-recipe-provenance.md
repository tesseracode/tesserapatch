# GH #19: manual recipe provenance inventory and proposed acceptance contract

## 1. Status, date, base, pins, build and scope

**Status:** R19 research complete; design proposals only, not an accepted
contract or authorization to implement. **Date:** 2026-12-10.
**Branch:** `ol/r19-research`.
**tpatch source base:** `57068039e4619d270f273f3e6dcdfa77f19cc2aa`.

| Label | Fixed downstream revision |
|---|---|
| I: issue pin | `tesseracode/copilot-api@e2d7ce457f11ba077f508c360adac03a4db0e8ad` |
| N: newer pin | `tesseracode/copilot-api@4e4531910a913af52bda2a693a2ea17a437f8035` |

Built once from the source base, explicitly injecting version `0.23.0`;
`tpatch --version` printed **`tpatch 0.23.0`**. `cmd`, `internal` and `assets`
have no diff from tag `v0.23.0`. Build environment: Go 1.26.5, darwin/arm64;
Git 2.55.0. This is a locally built release-source executable, not a downloaded
release binary or a new release qualification.

The four original missing-anchor cases reproduce. At N their hand-written
sidecars allow V10 to pass, but do not prove historical generation. A larger
inventory finds seven gated recipes at I and eleven at N; N contains two
actual preimage mismatches in a different feature. Those mismatches are
hidden behind an earlier parent failure in ordinary verify.

Only this note is tracked. No production/test/shared-document changes, new
receipt writer, migration, history rewrite, downstream publication, changed
verdict, push, tag or GitHub write. The joint ADR-024 amendment belongs to the
later synthesis step. Planning authority is PRD-legacy-migration-adoption
sections 10-11 and ADR-024's proposed amendment [C15-C16].

## 2. Method and reproducible commands

`$SCRATCH` below means `bin/ol/r19/` in this worktree. Raw logs, issue bodies,
scripts, executable and disposable repositories remain there, untracked.
Commands were run serially against one freshly cloned downstream repository.
`inventory.py`, `synthetic.py` and `check-evidence.py` are retained research
drivers, not shipped commands; their exact hashes are in the evidence table.
Replay requires those companion evidence files. Use a fresh scratch directory
for a rerun rather than overwriting this evidence.

```sh
git fetch origin
git switch -c ol/r19-research 57068039e4619d270f273f3e6dcdfa77f19cc2aa
git rev-parse HEAD
SCRATCH="$PWD/bin/ol/r19"
mkdir -p "$SCRATCH"
gh issue view 19 --repo tesseracode/tesserapatch --comments \
  > "$SCRATCH/issue19.txt"
gh issue view 19 --repo tesseracode/tesserapatch \
  --json number,title,body,comments,url > "$SCRATCH/issue19.json"
git clone --quiet https://github.com/tesseracode/copilot-api.git "$SCRATCH/copilot-api"
git -C "$SCRATCH/copilot-api" fetch origin e2d7ce457f11ba077f508c360adac03a4db0e8ad
GOMAXPROCS=1 go build -p=1 \
  -ldflags '-X github.com/tesseracode/tesserapatch/internal/buildinfo.Version=0.23.0' \
  -o "$SCRATCH/tpatch" ./cmd/tpatch
"$SCRATCH/tpatch" --version
python3 "$SCRATCH/inventory.py"
python3 "$SCRATCH/synthetic.py"
python3 "$SCRATCH/check-evidence.py"
git diff --quiet v0.23.0 57068039e4619d270f273f3e6dcdfa77f19cc2aa -- cmd internal assets
grep -rln 'gh19-manual-recipe-provenance.md' --include='*_test.go' .
```

The initial clone did not contain I in its reachable history. An explicit
fetch of the exact supplied SHA succeeded; neither pin was substituted.
N's history records a prior author-privacy rewrite and a metadata rebind at
`tesseracode/copilot-api@7683d3a49434352f96d16b7bd4e5376cf826664f`.
This explains why corresponding base IDs differ; it is artifact evidence,
not a rewrite performed by this research.

For each fixed `PIN`, the inventory driver executes these operations:

```sh
git -C "$SCRATCH/copilot-api" switch --detach "$PIN"
git -C "$SCRATCH/copilot-api" ls-tree -r --name-only "$PIN" .tpatch/features
git -C "$SCRATCH/copilot-api" show "$PIN:.tpatch/features/$SLUG/status.json"
git -C "$SCRATCH/copilot-api" show "$PIN:.tpatch/features/$SLUG/artifacts/apply-recipe.json"
git -C "$SCRATCH/copilot-api" rev-parse --verify "$BASE^{commit}"
git -C "$SCRATCH/copilot-api" merge-base --is-ancestor "$BASE" "$PIN"
git -C "$SCRATCH/copilot-api" show "$BASE:$OP_PATH"
GIT_NO_LAZY_FETCH=1 GOMAXPROCS=1 "$SCRATCH/tpatch" \
  --path "$SCRATCH/copilot-api" verify --all --json --no-write
git -C "$SCRATCH/copilot-api" log --reverse --diff-filter=A \
  --format=%H "$PIN" -- ".tpatch/features/$SLUG/artifacts/apply-recipe.json"
git -C "$SCRATCH/copilot-api" show -s --format=%aI%n%cI "$FIRST_ADD"
```

`BASE` is the exact `status.apply.base_commit`, not a guessed ancestor.
The driver checks full lowercase 40-hex syntax, commit resolution, resolved
identity equality, ancestry, and `recipe.feature == SLUG`. It hashes the
**raw stdout bytes** of `git show BASE:OP_PATH` using Python
`hashlib.sha256`; no newline stripping, JSON reserialization, Git blob-object
hash substitution, or live-tree comparison. Explicit-empty gates are checked
for path absence separately. All inspected gates are `write-file` gates.
First-add time comparison uses the commit time (`%cI`), not necessarily the
author time (`%aI`).

Before and after each verify invocation, the driver records every `.tpatch/`
file's SHA-256, the real index SHA-256, HEAD, refs and
`git status --porcelain=v1 --untracked-files=all`. Both comparisons are
identical. Verify exits 2 at both pins. All state-writing CLI experiments
are confined to `$SCRATCH/synthetic`; downstream runs use `--no-write`.

Synthetic setup is fully recorded in `synthetic.py` and
`synthetic-commands.json`: a fresh Git repository with `data.txt` containing
`initial\n`; `tpatch init`; `tpatch add --slug` for `target`, `foreign`,
`successor`, `syntax-only`; small intent files; a `write-file data.txt`
recipe producing `replacement\n`. It runs:

```sh
"$SCRATCH/tpatch" --path "$SCRATCH/synthetic" implement target --manual
"$SCRATCH/tpatch" --path "$SCRATCH/synthetic" verify target --json --no-write
"$SCRATCH/tpatch" --path "$SCRATCH/synthetic" implement syntax-only --manual
"$SCRATCH/tpatch" --path "$SCRATCH/synthetic" doctor --check D7 --json
"$SCRATCH/tpatch" --path "$SCRATCH/synthetic" apply target --dry-run
"$SCRATCH/tpatch" --path "$SCRATCH/synthetic" feature deps successor add foreign:supersedes
"$SCRATCH/tpatch" --path "$SCRATCH/synthetic" apply target --dry-run
```

The driver explicitly promotes the fixture's lifecycle to `applied` before
verify, because `implement --manual` only reaches `implementing`. This is
fixture construction, **not** a claim that manual implement applies code.
For the cross-owner experiment it changes only the recipe's owner to
`foreign` and its gate to `sha256:` plus 64 zeroes. It also constructs existing
untyped sidecar fixtures to exercise the reader; it implements no adoption
format. Neither dry-run changes `data.txt`.

### Evidence ledger

All names below are relative to `bin/ol/r19/`. `SHA256SUMS` lists individual
hashes for the raw stdout/stderr, before/after inventories, issues #1/#20/#29,
command trace and other top-level evidence files. Raw verifier logs and
downstream bodies are deliberately not copied into this note.

| Evidence | SHA-256 |
|---|---|
| `SHA256SUMS` | `9cc450faba8b25ceb5fceccac66aee71d86033a6b849de33a18cd1879b1bf357` |
| `tpatch` | `e08fd0e3fab167875836c3d4a0478f32753099e3703833afa29a5c0074abebad` |
| `inventory.py` | `276ea414133cc4d56349d4efe4887d00c8402b9a5463c4d34a5a76c7397707fc` |
| `synthetic.py` | `05e6df3b3978c5fa5d383d680e9bf5341a5f39883fcca1dbe821cd76b313dab3` |
| `check-evidence.py` | `f1a6d6461e464256127a754109b3c8e0c2599c353ff84cf27958a6a1fe66813f` |
| `issue19.json` | `db1325c862593e1574bf400ff53716cb76e5352ffcdc065896cde2d41b0239c9` |
| `issue-inventory.json` | `ca75548f55c050e631a4c58b6c6257b97006cebbc7f0393ddefa75eb3154ed99` |
| `newer-inventory.json` | `768fded3d138574451241cf2269116573312193098c53da5391e467466f72583` |
| `issue-verify.json` | `89b6ff9b8f8cc44574b712d0583a08cb635571c826a2c5380d72cd2791c09d9a` |
| `newer-verify.json` | `b9818b36732aa068d3bfc3ce21546d5e20f69399b4e2f526d44b0aadf5068f39` |
| `synthetic-results.json` | `8d363c64b25b6d2ea95c1f39068c9fe13846c6bf9d84610b39294aacc284a3f9` |
| `check-results.txt` | `a7a69d0465e77c5118d843520394fbe8e980980c9f76659879489707d2469058` |
| `sidecar-commit.txt` | `8a67ad0ed2b751608df6facc17f835ae8163354de74daee1afb5336337855963` |
| `newer-retrospective.md` | `9fa1b56da9a8d8b40256c6555c0b800402735516f40d378484740860d76f7293` |

## 3. Inventory and reproduction results

### 3.1 Complete population accounting

These are measured counts, not a migration success forecast. Failure-check
counts overlap; do not sum them into distinct failing features.

| Measurement | I | N |
|---|---:|---:|
| Tracked features / recipes present | 56 / 53 | 60 / 57 |
| Provenance sidecars present / absent among recipes | 5 / 48 | 13 / 44 |
| Recipes with non-nil preimage gates | 7 | 11 |
| Nonempty gates: exact candidate-base matches / total | 16 / 16 | 28 / 30 |
| Explicit-empty gates: absent at candidate / total | 8 / 8 | 11 / 11 |
| Verify passed / failed / lifecycle-skipped / error | 0 / 53 / 3 / 0 | 1 / 56 / 3 / 0 |
| V10 evaluated pass / fail / check-skipped | 43 / 6 / 4 | 47 / 2 / 8 |
| V10 missing-provenance / malformed-landing failures | 4 / 2 | 0 / 2 |
| V7 / V8 / intent failures | 16 / 38 / 1 | 20 / 38 / 1 |
| Coverage warning rows | 53 | 57 |

All 53/57 recipes declare the owning slug correctly. All seven/eleven gated
recipes have an exact, present, unambiguous commit ID reachable from the
respective pin. These are **candidate-base facts**, not proof of original
authorship or of current integrity.

The three recipe-absent, lifecycle-skipped features at both pins are
`claude-developer-instruction-preservation`, `claude-thinking-reasoning-text`
and `reasoning-roundtrip`.

### 3.2 Every preimage-bearing recipe

Aliases here are only table shorthand. Paths are
`.tpatch/features/<slug>/artifacts/` at I or N.
`M` means missing sidecar; `H` means the historically hand-written sidecar
described in section 3.3. `PR` and `PE` mean V10 **skipped** after
`parent-replay` and `parent-evidence-integrity`, respectively. Those rows
carry `passed:true, skipped:true` and are not evaluated passes [C07].
`P` is an evaluated V10 pass; `U` is
`recipe-provenance-unavailable`, block severity.

| ID | Slug | I sidecar / V10 | N sidecar / V10 | Nonempty matches I; N | Empty gates I; N |
|---|---|---|---|---|---|
| A | `document-and-verify-the-native-copilot-responses-state` | M / U | H / P | 2/2; 2/2 | 0; 0 |
| B | `expose-a-stable-non-secret-copilot-api-translation-contract` | M / U | H / P | 6/6; 6/6 | 2; 2 |
| C | `extract-the-claude-code-interactive-setup-out-of-runserver` | M / U | H / P | 1/1; 1/1 | 1; 1 |
| D | `recover-function-call-arguments-deltas-that-arrive-before` | M / PR | H / PR | 1/1; 1/1 | 1; 1 |
| E | `refresh-the-cached-copilot-model-catalog-on-a-timer-instead` | M / U | H / P | 2/2; 2/2 | 2; 2 |
| F | `stop-injecting-max-tokens-when-the-client-already-supplied` | M / PE | M / PE | 2/2; 2/2 | 1; 1 |
| G | `warn-when-temperature-or-top-p-is-dropped-on-the-responses` | M / PR | H / PR | 2/2; 2/2 | 1; 1 |
| H | `derive-model-identifiers-instead-of-enumerating-them-so-a` | not present | M / PE | n/a; 4/4 | n/a; 0 |
| J | `exit-after-a-one-shot-subcommand-instead-of-hanging-under` | not present | M / PE | n/a; 2/2 | n/a; 2 |
| K | `refuse-ambiguous-derived-pricing-model-ids-instead-of` | not present | M / PE | n/a; **0/2** | n/a; 0 |
| L | `tolerate-catalog-entries-that-omit-capabilities-limits-the` | not present | M / PE | n/a; 6/6 | n/a; 1 |

Every listed empty gate passes the independent absence probe. The seven
recipes shared between pins are byte-identical across I and N.
A/B/C/E are exactly the issue's four candidates: **11 nonempty matches**
and five explicit-empty gates. They have no measured gate mismatch.

| ID | I candidate `status.apply.base_commit` | N candidate `status.apply.base_commit` |
|---|---|---|
| A | `cd4eeffc792620826d7563dce0bb85325e70d72f` | `07243229b2cb894039c83f17458e4c3feed8b276` |
| B | `c9e35aa50e3b8c0ea4a4748326ad956d1c3dda2f` | `e80c56a77f619ce0c77b940af0baec40532b0ec9` |
| C | `a04009fd75627cfa1a0a8d28b351763943e19334` | `0101fcc757ea8d46826e430a63c831e395bfe06c` |
| D | `422b7bfe8228cf2b81cc6faa9165dc1cc45944fa` | `5fb88bbac9223a288b60049eee12b06846303555` |
| E | `ad3717c3839fa294ca2b5f215a35a57d5d95633a` | `4654991c72bacf4cd886df674118f90dc8925428` |
| F | `8552825973e6238c0f0b4d95cef4e26e48c487bb` | `bf8da791fdb041f04ed7ebfe83d6fbf29f5830ef` |
| G | `5bf7700bf079a98088b9811cb1e8e8f87060a384` | `de820aceaeea1609b9f33b199953d5e03b35456d` |
| H | n/a | `a9d7b4fc2799874d396bfa553b1d17fe74a6e4f4` |
| J | n/a | `e4addaed4401f763da64a7f409571ba052b77436` |
| K | n/a | `a4afb6dc0772222ff88eec576bc366854080b24a` |
| L | n/a | `7e45bf0b1a04c0b40a1a8a6974fc51b3ecf980a6` |

K is **not eligible** under the proposed gate proof:

| Path at K's N candidate base | Expected SHA-256, without `sha256:` prefix | Observed raw-byte SHA-256 |
|---|---|---|
| `src/lib/copilot-pricing.ts` | `63d5a5687e483d4ddc11cadd4d75fe534068ecebac3b43353f7b18e33cb023f5` | `c464769ee533cd2473e69d76033dff8f5512ec9885a07e3afbdc4b2c3e88cd15` |
| `tests/copilot-pricing.test.ts` | `02f3df1f48a23b334e7e19a4b8fe9874c252a4ccf9af008a554b10d4c52dee18` | `0625f6d2e224bcecd72c4d837006c62116203a2876bd431966829d500ab6372a` |

Both blobs exist, `git show` exits 0, and neither equals the recipe's
postimage either. The cause of the wrong candidate/gates is **not verified**;
no alternate-base search or proposed repair is inferred from these hashes.
V10 never reaches these comparisons in the measured all-feature run.

### 3.3 Hand-written and older sidecars

At N, eight sidecars were added by
`tesseracode/copilot-api@7e45bf0b1a04c0b40a1a8a6974fc51b3ecf980a6`.
The commit message and `.tpatch/RETROSPECTIVE.md:501-508` explicitly describe
backfill and first-add-time selection. Each `generated_at` equals the
committer time of the first recipe addition reachable from N:

| Slug / alias | First recipe-add commit at N | Stored `generated_at` | N V10 |
|---|---|---|---|
| `api-context-effort-migration` | `12ffe6993bb31b853e2df74d263c23840a7b4122` | `2026-06-16T19:43:02Z` | malformed landing, block |
| `api-migration-test-coverage` | `e7f0701915f4132cfb407feb7873d18332b5c879` | `2026-06-16T20:00:59Z` | malformed landing, block |
| A | `d0c0472bd595dd87faf56dabf7eab7acbb3cb3c4` | `2026-08-13T20:06:56-07:00` | pass |
| B | `07243229b2cb894039c83f17458e4c3feed8b276` | `2026-08-13T20:06:24-07:00` | pass |
| C | `c02f63b723414394c0f8467f6fff7b69ef6773fb` | `2026-08-17T15:46:18-07:00` | pass |
| D | `6aac6dbac3885da65a015b2bc065e198d6a0bec3` | `2026-08-17T16:49:13-07:00` | skipped |
| E | `44dba0e0cd1630411eadd45fb096f082e3a22b88` | `2026-08-17T02:00:11-07:00` | pass |
| G | `877eff260300deb4f5d9d6b0f3260d2f149909f2` | `2026-08-17T21:23:24-07:00` | skipped |

All eight bind the actual recipe SHA-256 and the corresponding status
candidate at N. These measurements confirm SW-D13's narrower historical
description; the commit times prove repository presence, not generation.
The two `api-*` recipes have no preimage gates, yet malformed landing
evidence still fails V10 at both pins. A sidecar cannot repair that terminal.

The five older sidecars present at both pins belong to `health-endpoint`,
`hide-internal-models`, `log-model-display-name`, `model-vendor-filter` and
`startup-model-count`. Their recipes have no gates and V10 passes at both
pins. Their raw recipe hashes match; their sidecar bases differ from their
status candidates. No claim is made that this difference is corruption:
generation and apply bases need not coincide. Their original writer identity
is **not verified**; neither schema shape nor valid hashes authenticate it.

Current readers cannot distinguish hand-written from tool-written sidecars.
The schema has no source discriminator; forward V10 checks the base and
optional raw recipe hash, not generation time or writer identity [C04-C05].
The synthetic invalid-time sidecar also passes V10. This is a consistency
model, not authenticated authorship. Four evaluated passes do not establish
that all eight backfills repaired whole-feature verification.

### 3.4 Remaining missing sidecars, without overstating Path B attribution

At I, the missing-sidecar set is the seven A-G recipes, the two `api-*`
recipes above, and the following 39 ungated recipes. At N it is F/H/J/K/L
plus the same 39. The downstream retrospective attributes the gap to Path B;
absence alone does not establish which command authored each recipe.

| Missing at both pins, no gates | V10 at both pins |
|---|---|
| `anthropic-beta-1m-detection` | pass |
| `anthropic-error-envelope` | pass |
| `catalog-aware-effort-normalization` | skipped: parent evidence |
| `chat-completions-native-reroute` | pass |
| `claude-chat-completions-passthrough` | pass |
| `context-boundary-cost-validation` | pass |
| `copilot-pricing-cache` | pass |
| `copilot-pricing-node-runtime` | pass |
| `copilot-usage-preservation` | pass |
| `docker-builder-ignore-scripts` | pass |
| `effort-model-suffix` | pass |
| `embeddings-openai-compatibility` | pass |
| `error-differentiation` | pass |
| `graceful-shutdown-fix` | pass |
| `internal-suffix-resolution` | pass |
| `messages-handler-coverage` | pass |
| `messages-tool-result-validation` | pass |
| `native-payload-sanitization` | pass |
| `native-responses-route` | pass |
| `per-generation-thinking` | pass |
| `proxy-operational-hardening` | pass |
| `reasoning-block-preservation` | pass |
| `response-refusal-preservation` | pass |
| `responses-instruction-role-preservation` | pass |
| `responses-replay-id-validation` | pass |
| `responses-stream-abort-propagation` | pass |
| `responses-stream-arg-divergence-guard` | pass |
| `responses-stream-error-events` | pass |
| `responses-stream-stable-ids-and-created` | pass |
| `responses-via-messages` | pass |
| `srvx-signal-fix` | pass |
| `sse-pump-consolidation` | pass |
| `stabilize-copilot-api` | pass |
| `stream-failure-visibility` | pass |
| `streaming-response-discriminated-union` | pass |
| `three-tier-routing-tests` | pass |
| `three-tier-routing` | pass |
| `token-refresh-resilience` | pass |
| `tool-streaming-id-preservation` | pass |

### 3.5 Synthetic results on this build

| Experiment | Measured result |
|---|---|
| Valid owner and matching raw preimage, `implement target --manual` | Exit 0; `implementing`; recipe unchanged; no provenance; E and C exist, coverage incomplete. |
| Same fixture promoted to `applied`, verify `--no-write` | Exit 2; V10 block, `recipe-provenance-unavailable`. |
| Recipe `{}`, manual implement | Exit 0; `implementing`; incomplete coverage names `recipe-undecodable`. |
| Strict-schema cross-owner recipe, manual implement | Exit 0; `implementing`; no provenance; incomplete coverage names `recipe-owner-mismatch`. |
| Doctor D7 on cross-owner and `{}` controls | Only `{}` produces a finding. D7 calls `DecodeApplyRecipeStrict`; cross-owner input passes that decoder [C03]. |
| Cross-owner all-zero preimage, no superseder | Apply dry-run reports one error, recipe would fail. |
| Same bytes, add `successor -> foreign:supersedes` | Dry-run reports one downgraded warning and operations would succeed; requested `target` has no superseder. |
| Same cross-owner drift with a hash-bound sidecar | V10 remains **block**, because it uses requested slug `target`, not foreign recipe owner. |
| Correct owner/hash/base, `generated_at: "not-a-generation-time"` | V10 passes, hash-bound. Whole verify still fails on deliberately stale C after the fixture's recipe edit; no whole-feature pass is claimed. |

Both dry-run commands exit 0 even when the preview says the recipe would
fail; the CLI returns nil after printing that result [C08]. The experiment
asserts the error/warning text and unchanged product file, not exit code as
a proxy for execution safety. Actual write execution was not needed or run.
This narrows the ownership claim: execution prechecks consume
`recipe.Feature`; target V10 now consumes `in.slug` [C06,C08-C09].
The synthetic successor remains `requested`, exercising the stale-superseder
arm; source inspection establishes that healthy superseders also downgrade.

## 4. Issue claims checked

The captured #19 issue has **zero comments**. Future requirements in its
"Implementation scope" and "Acceptance" are proposals, not present-tense
claims. Every substantive factual claim in its body is classified below.

| Claim | Finding | Evidence / qualification |
|---|---|---|
| Shipped Path B guidance says author recipe and checkpoint manually, including preimages | **Confirmed** | Skill lines in C01. |
| Manual gate accepts file presence/JSON rather than the full current recipe contract | **Confirmed** | `{}` and foreign owner accepted; C02-C03. It also rejects directories, empty input and syntax errors; "only" should not omit those basic checks. |
| Manual implement advances without provenance; generated implement writes it | **Confirmed** | Synthetic result; C02,C04. **Changed detail:** current manual path also publishes P6 E/C, but incomplete C is not provenance or owner refusal. |
| Four issue-pin recipes lack sidecars and their 11 nonempty hashes match recorded bases | **Confirmed** | A/B/C/E, I raw-object inventory and verify. |
| These four failures are missing anchors, not measured hash mismatches | **Confirmed** at I; **Changed** at N | All four V10 checks pass at N with hand-written sidecars; whole verify passes only A. |
| Later-touch is separately warning-class, not the cause of those blocks | **Confirmed** policy; **Changed** emission qualification | N emits five `later-touch` advisories across A/B/C/E; I emits none in those V10 rows because unusable provenance prevents the loop from reaching advisory creation [C06]. Do not claim I emitted a V10 later-touch warning. |
| Strict decoding does not prove requested-slug ownership | **Confirmed** | D7 negative control and decoder signature/body, C03. |
| Foreign supersession can change severity | **Confirmed**, narrowed | Apply dry-run changes error to warning. Target V10 remains block; C06,C08-C09. |
| Accepted artifact-validation contract defers manual tightening | **Confirmed** | C14; this note accepts no replacement contract. |
| Sidecar describes generation; historical adoption cannot infer generation time | **Confirmed** schema and historical limit | C04-C05, eight first-add times. Actual generation times remain **not verified**. |
| All four can receive truthful unchanged-byte adoption | **Not verified** as an implemented operation | Owner/base/gates support candidacy; isolated adoption validation, transaction, compatibility amendment and reader implementation do not exist in this research. Independent V7/V8 failures remain. |
| Forged/mismatched bases must be refused | **Confirmed** as a requirement, not current adoption behavior | Mismatches can be refused; a self-consistent forged historical story or content-equivalent wrong base cannot be authenticated by these unkeyed hashes. Section 5 narrows the receipt's promise. |
| Recipes without gates retain legacy behavior | **Confirmed** current rule | Ungated inventory and C06. New manual schema/owner gates are an explicit future compatibility change, not retroactive invalidation. |
| Planning acceptance, owner-before-write, atomic publication and adoption-aware remediation already exist | **Not verified / not claimed by issue** | These are unimplemented acceptance criteria; R24 still recommends regeneration [C13]. No successful new receipt publication or failure-injection test is claimed. |
| #15 owns future generation/coverage, #19 owns manual adoption | **Changed** temporal wording, **Confirmed** boundary | ADR-036's generation/coverage is now shipped; D6/D16 explicitly leave preserved manual recipes to #19 [C11]. |

## 5. Contract inputs: options and recommendation

Everything in this section is **proposed** for the operator/reviewer and
joint synthesis. It adds validated evidence rather than weakening a check.

### 5.1 Six prerequisites and receipt identity

| Prerequisite | Options | Recommendation |
|---|---|---|
| 1. Origin vocabulary | One generic "generated" label; or separate current generation, manual acceptance and historical adoption | Separate `generated-now`, `manual-accepted`, `adopted-legacy`. An existing untyped sidecar is `origin-unverified`; known backfill is an operator-attested historical claim, not authenticated generation. |
| 2. Representation | Extend/version `recipe-provenance.json`; or separate typed receipt | Separate provisional `artifacts/recipe-adoption.json`, independently versioned. Preserve old sidecar bytes and all v1 generations; old readers must not accidentally interpret adoption as generation. |
| 3. Unknown time | Fake/empty `generated_at`; first-add time; or explicit unknown | Typed `original_generation_time: {state: "unknown"}`. First-add commit is evidence of presence only. No wall clock in deterministic identity. A Git publication commit records publication, not generation. |
| 4. Compatibility | Retroactively require new receipts; keep loose manual gate forever; or announced implement-only tightening | No retrospective global invalidation. Preserve old untyped-reader behavior when no receipt is present. Tighten new manual invocations only after a command/input/exit/no-follow/migration amendment and announcement. Existing ungated recipes need no V10 adoption anchor. |
| 5. Validation and atomicity | Best-effort sidecar after state write; or preflight plus bounded journal | Fully validate first, then journal state/receipt/E/C as described below. Publish no acceptance-shaped partial facts. Historical adoption alone is lifecycle-neutral and does not manufacture a P6 event. |
| 6. Refusal matrix | Let verify discover inconsistent publication later; or explicit negative fixtures | Refuse before mutation for owner, baseline, gates and binding conflicts; use the matrix below, including crash/recovery and legacy controls. |

Propose one **typed receipt family**, with shared strict envelope, canonical
identity and recovery protocol but **different payload contracts**:
`manual-recipe-acceptance` and `legacy-recipe-adoption` (#19),
`legacy-patch-adoption` (#20), `generation-binding-correction` (#29).
This is not one interchangeable "trusted legacy" certificate. Paths and enum
spellings remain provisional for synthesis.

For #19, bind schema/validation version, kind, requested slug, object format,
exact raw recipe digest, full validated base ID, source-candidate field/path
and raw source digest, prior provenance presence/digest, and the ordered
per-operation gate results. Include explicit unknown historical facts and
the proof scope of ungated operations. Bind the assessment's captured
HEAD/config/graph/artifact set in its reviewed plan; it is context, not a
new replay anchor or dependency snapshot fabricated for the past.
Keep the raw source digest as retained assessment evidence, distinct from
the candidate field's live binding. A successful manual transaction changes
status itself, and later verify updates its freshness fields: neither should
self-invalidate the receipt by comparing the whole live status file to its
pre-publication digest. Recheck full bytes while committing the plan; readers
compare the relevant bound candidate field and immutable recipe/base identity,
not unrelated lifecycle/verification fields.

Recommend `receipt_id = sha256(domain-separator || canonical acceptance
payload)` with full SHA-256, no time or machine identity. Validate the ID on
read; distinguish an absent input from a present empty one. Reject duplicate
JSON keys, trailing values, unknown fields/versions and enum values in new
schemas. One active binding per kind/slug/raw-recipe/base tuple; competing
bindings require explicit future supersession, never last-file-wins.
An identical receipt and unchanged bound inputs is no-write success. If only
HEAD advances, an existing receipt remains a historical validation fact
subject to base reachability; current verification must run again, not mint
a new acceptance time. Source-field changes require reassessment.

This identity is consistency evidence, not a signature. A candidate selected
from status or a generation is not made historically authentic merely by
reachability and matching file bytes. Record "validated at B", not
"originally generated at B". If authentic historical origin is required,
additional independently trusted evidence is necessary; no available local
receipt can promise to detect a fully consistent forgery.

### 5.2 Eligibility and ordered validation

Recommend this refusal order (stable codes/text finalized by the amendment):

1. Detect pending recovery; admit supported platform and rooted/no-follow
   workspace paths. Refuse symlinks, nonregular artifacts and path aliasing
   rather than accidentally inheriting `os.Stat` following behavior.
2. Capture requested feature, raw recipe, relevant status/config/graph,
   old provenance, receipts, manifests and E/C with presence and identity.
   Strict-decode the recipe and require **exact owner equality before
   provenance selection, supersession severity or state mutation**.
3. Validate all operations, gate grammar, parent-origin declarations and safe
   paths. Reject malformed existing bindings; do not treat unreadable or
   malformed evidence as absence. Old valid weak-hash sidecars may be
   source evidence but new receipts always bind exact recipe bytes.
4. Require an explicit recorded candidate for legacy adoption, or captured
   HEAD for a new manual acceptance. Resolve to one full commit ID of the
   actual object format; require local object availability and ancestry.
   Reject ambiguous short IDs, noncommit objects, missing/unreachable
   objects and candidate/source disagreement; never search for a convenient
   passing ancestor. Keep unavailable distinct from incompatible.
5. Compare **every nonempty gate** with raw immutable base bytes, and every
   empty gate with absence. Do not use current V10's equal-postimage shortcut
   to claim a hash matched when it did not [C06]. This stronger adoption
   proof does not change ordinary V10 semantics. Mixed ungated operations
   remain explicitly outside preimage proof; no gate is deleted to pass.
6. Require isolated, supported recipe validation at the candidate, including
   relevant dependency/precondition checks. A failed or unsupported proof
   remains a read-only report, not a facts-only acceptance. A gate match
   alone does not prove recipe intent, patch coverage, closure replay or
   current integrity. A/B/C/E are candidates, not automatically accepted.
7. Acquire repository-standard compatible mutation authority, recheck all
   captured inputs and HEAD under it, and refuse a stale plan. Stage and
   validate the complete outputs before publication. No provider or network
   fallback, no implicit dependency edits.

Newly invoked manual checkpoints should enforce schema/owner/path rules even
without gates. Existing ungated consumers keep legacy behavior. Historical
adoption should be a separate explicit reviewed action, not opportunistic
repair during verify, doctor, record or apply.

### 5.3 Reader precedence and compatibility

| Surface | Proposed precedence and limits |
|---|---|
| Verify | Check pending/invalid new receipt evidence explicitly; never silently ignore a conflicting receipt to choose a passing sidecar. Landed-member anchor selection remains ADR-013, not an adoption override. In forward mode a valid typed receipt can supply a precisely named `manual-acceptance-anchor` or `legacy-adoption-anchor` only after all its proofs/bindings pass. Matching old sidecar claims can coexist; conflicting base/hash claims refuse adoption and are exposed by new readers. Without a receipt retain current D15 rules, including weak legacy hash binding. All other checks and severity rules remain independent. |
| Doctor | Report absent provenance separately from a validated typed acceptance, stale/conflicting receipt and unknown origin. Never claim a missing generation exists because #19 supplied an anchor. Preserve D2's malformed-manifest diagnostic and non-fixability pending #20; recommend assessment/adoption only when that command actually ships. No automatic `--fix` acceptance. |
| Dependencies | A #19 receipt supplies neither `satisfied_by` nor a parent generation. It cannot satisfy a hard edge, rewrite a snapshot or substitute a superseder. #20/#29 effective bindings, if later accepted, must cite their own typed receipt IDs and retain original identities. |
| Status/list | Display origin class, raw binding, candidate/validated/unknown facts and pending recovery separately from lifecycle and freshness. A receipt must not set `VerifyRecord.Passed`, `tested`, or a green integrity label. Preserve ADR-024 D7 warn-and-continue treatment of old malformed manifests. |
| Apply/reconcile/amend | Adoption is not permission to overwrite, an operation-candidate grant or an amendment to ordinary same-byte no-op. Use the same new evidence decoder for diagnostics, retain live execution safety and independent replay proofs. Do not broaden ADR-051 candidate eligibility. |
| Old binaries | Ignore the separate artifact and may still fail V10. Declare a minimum adoption-aware CLI after acceptance; never emit a fake legacy sidecar to manufacture compatibility. Do not promise that old tools recognize a pending new journal. |

The implementing amendment must explicitly version/report the new modes:
current per-feature JSON is 1.4 [C17]. The all-feature envelope is separately
1.0 in these measurements. Adding an assessment vocabulary is not permission
to silently alter either schema or reinterpret prior successful checks.

### 5.4 Partial-publication recovery (PRD section 10 item 8)

Recommend a bounded per-operation journal, borrowing established repository
locking/staging patterns without treating multiple renames as one atomic
transaction. The plan declares a closed write set (four final artifacts for
manual acceptance, one for historical adoption) plus journal/staging, and
byte/count bounds; the byte caps must be fixed in the implementation ADR.
oversize input refuses before any final-path mutation. Snapshots contain
exact prior bytes, modes and **existence**, including prior absence.
The journal binds input/output hashes, mutation authority and a deterministic
transaction identity; no arbitrary paths or commands are replayed from it.

For new manual acceptance the write set includes state, receipt and owed
P6 E/C. P6 remains `no-capture` and incomplete: a validated base is not a
fictional capture event. For lifecycle-neutral historical adoption, write
only the receipt/recovery records; preserve recipe, patch, status, old
provenance and valid existing E/C. Do not create E/C claiming a producer
event that did not occur. Malformed old E/C is a blocker, not repair input.

Persist recoverable staging before publication; E precedes C. The receipt
must not be usable before the committed boundary. During publication every
adoption-aware reader/writer notices pending state and refuses to consume
partial bindings. Hold mutation authority through the committed boundary,
recheck unchanged inputs and installed output identities before success,
and do not accept a last-moment mismatch. On synchronous failure, restore all
old bytes/modes or leave a clearly pending recovery state, return nonzero and
name the cause.
On crash, explicit inspect/resume/rollback verifies authority and each
old/staged/published digest. Resume completes only the identical plan;
rollback restores only recognized transaction-owned outputs. Unexpected
operator/concurrent edits stop recovery rather than being overwritten.
Recovery itself must be idempotent and interruption-tested.

Old binaries do not honor this journal; require operational exclusion of
them during the bounded publication/recovery window. Do not claim a lock
used only by new tools prevents a legacy tool or editor from writing.
If the transaction guarantee cannot be delivered on a platform, defer manual
acceptance there rather than falling back to best-effort publication.

### 5.5 Required refusal fixtures (proposed, not run as an acceptance suite)

Propose typed validation/policy refusals as exit 2 with stable diagnostics;
host/I/O failures remain nonzero with the actual cause. Final exit taxonomy
needs the command amendment. Every negative fixture asserts unchanged final
inputs or an explicit unusable pending transaction, never just stderr.

| Fixture setup | Expected refusal/result | Why |
|---|---|---|
| Missing/empty/non-JSON recipe; `{}`; unknown fields; duplicate keys; trailing JSON | Refuse before state/receipt/E/C writes | Syntax is not a full contract; new strict decoder must consume one object. |
| Requested A, recipe owner B; B has healthy or stale superseder C | Owner mismatch before severity lookup | Prevent the measured foreign-owner downgrade, irrespective of B's status. |
| Empty owner, unsafe path, artifact/ancestor symlink, nonregular file, path alias | Explicit schema/path refusal | Ownership is not a substitute for containment; no-follow is an announced behavior change. |
| Missing base; ambiguous abbreviation; tree/blob ID; absent local object; unreachable commit | Distinct base diagnostic, no fallback/network | Availability and reachability are required but separate. |
| Source says B, reviewed plan says C; source raw bytes change | Candidate conflict/stale-plan refusal | No unbound alternate-base promotion. |
| Present path's hash differs; include K's two exact N mismatches | Preimage disagreement, op/path/digests only | Reachable recorded base does not imply compatibility. |
| Nonempty hash differs but blob equals proposed postimage | Refuse adoption's exact preimage proof | Current V10 idempotence must not become fictional measured equality. |
| Empty creation gate with existing file, including equal postimage | Refuse adoption; retain current verify behavior | Prove absence rather than infer an original creation from no-op semantics. |
| Matching live tree, mismatching/missing base blob | Refuse | Never use live files to fill baseline evidence. |
| Correct gates but unsupported operation proof / failed isolated recipe validation | Assessment-only blocker | No partially validated acceptance. |
| Existing malformed provenance/receipt/E/C; malformed v1 manifest | Writer refuses without overwrite; readers retain their defined old/new artifact policies | Do not erase evidence or bypass ADR-024 D7. |
| Valid sidecar and receipt disagree on raw hash/base; two competing active receipts | Conflict, not newest-wins | No cherry-picking the anchor that passes. |
| Matching old sidecar with missing hash or first-add `generated_at` | May independently validate a new exact receipt; original time remains unknown | Compatibility is not authentication. |
| Recipe/status/config/graph/HEAD/parent/evidence change before commit | Stale-plan refusal | Bind one inventory, not mixed observations. |
| Inject failure at each staging, journal, state, receipt, E, C, fsync and rename boundary | No success; full restoration or visible pending recovery | Per-file atomic writes are not multi-file atomicity. |
| Kill at each publication/recovery boundary; rerun with changed outputs | Block normal consumption; exact resume/rollback or explicit recovery conflict | Never silently accept a half-publication or clobber foreign edits. |
| Exact identical accepted plan repeated | No new receipt/state/E/C/time write | Idempotence is byte-level, not a success message. |
| No-gate legacy recipe without receipt | Existing V10 behavior; no new baseline requirement | Preserve deliberate legacy compatibility. |
| Malformed landing, V7 parent failure, V8 drift, missing intent, bad coverage plus valid receipt | Original independent failure remains | No adoption-shaped blanket green. |
| #20 receipt presented as recipe anchor, or #29 child repeats stale parent hash | Refuse type substitution / insufficient independent evidence | Shared envelope is not shared authority. |
| Superseder exists but no explicitly reviewed parent substitution | Preserve original dependency snapshot | #1 labels do not authorize #29 prospective rebinding. |
| Different reachable base with identical gated blobs and an internally consistent attestation | At most "validated at that selected base", never authenticated origin | Honesty control: local hashes cannot detect a perfectly consistent invented history. |

## 6. Interactions and boundaries

**#20 and #29.** #19 binds recipe bytes and a validated preimage baseline.
#20 concerns absent generation history for existing patch bytes. #29 concerns
extant generation recipe/parent bindings, including the 2026-12-08 comment's
prospective parent substitution without a product-byte change. Share strict
identity/conflict/recovery machinery, not eligibility. A #19 receipt cannot
backfill capture selectors, create `pg_` identities or fix a child's stale
parent snapshot. #29 requires original generation/manifest identity, old and
proposed values, independently validated landing/recipe/parent evidence and
an affected-dependent inventory. A child repeating a parent's stale digest
is not independent corroboration. Those populations are owned by R20/R29;
their downstream reproductions were not rerun here.

**ADR-013 D15/R24.** Amend only the explicit forward provenance-source list
and report/remediation contract after acceptance. Preserve landed target and
member anchoring, no-live-tree fallback, supersession's intended severity
and V7/V8 independence. R24 currently says rerun implement; proposed text
should distinguish missing, malformed, contradictory and unavailable
evidence, naming the accepted adoption action only once one exists [C05-C07,C13].

**ADR-024 D4/D7.** No historical v1 reconstruction, no partial hash-only
generation and no edit of original IDs. Writers still refuse malformed
manifests; old read-only diagnostics retain their warning semantics. A
separate receipt is a proposed amendment, not an exception already granted
by the draft [C15].

**ADR-036 (and its amendments).** D6/D16 permit provenance repair when a
complete fresh total derivation exactly reproduces the raw recipe now;
semantic equality, formatting near-match and first-add time are insufficient.
That is a real current derivation, unlike acceptance of preserved manual
bytes. D8 gives adoption no persisted contextual replay anchor. P6 remains
an incomplete no-capture producer. Coverage and independent E/C remain
separate from provenance, landing integrity and execution safety [C10-C12,C17].

**#1 supersession.** Its closed implementation supplies supersedes edges and
drift-severity coupling; it does not prove ownership or permit automatic
replacement of every downstream hard-parent snapshot. The synthetic trap
shows why the owner gate must precede that coupling. No change to supersession
policy is proposed, and path safety must never be downgraded [C08-C09].

## 7. Open questions and autonomous choices

These are remaining synthesis decisions, not requests to change behavior in
this research:

1. **Receipt-family packaging:** shared envelope with typed payloads, or three
   independent formats? Recommend the shared envelope and disjoint per-kind
   proof/consumer rules in section 5; do not create one generic trust bit.
2. **Adoption proof strength versus V10 no-op shortcuts:** accept equal
   postimage despite a mismatching preimage, or require the literal gate?
   Recommend literal nonempty-hash equality and empty-gate absence for
   adoption, as the approved planning recommendation requires. Keep existing
   V10 no-op behavior unchanged.
3. **Publication support floor:** which platforms and compatible mutation
   authority can support the journal and exclusion of old writers?
   Recommend a bounded, explicitly supported first slice; unsupported
   platforms remain assessment-only until the guarantee is reviewed.

**Autonomous choices:** used one fresh clone and one serial build; fetched I
explicitly when absent rather than choosing a rewritten equivalent; inspected
all recipes rather than only the original four; used status candidates and
raw Git blobs, not live files; exercised D7 as a real strict-decoder caller
rather than adding a Go test/helper; used dry-run to demonstrate severity
without executing writes; recorded fixture lifecycle promotion explicitly;
did not edit supervisor-owned tracking documents. All source/contract changes
remain deferred.

**Validation:** build succeeded; both no-write inventories completed with
expected exit 2 and identical before/after snapshots; the retained Python
assertions pass. The exact filename guard search returned no matches (exit
1), so no targeted Go doc guard exists under that lookup and no Go tests,
package suites or host gate were run. No downstream health/build claims
were revalidated. Full adoption eligibility, isolated candidate-base recipe
execution, crash recovery and original writer identity remain **not verified**.

## 8. Claims-audit appendix

All repository line anchors below refer to
`57068039e4619d270f273f3e6dcdfa77f19cc2aa`. They substantiate current-behavior
and accepted-contract claims, **not** the proposed implementation.
Measured downstream claims are tied instead to I/N and the exact artifact
paths/tables and hashed raw evidence above.

| ID | Current behavior / boundary | Base source anchor |
|---|---|---|
| C01 | Path B checkpoint guidance and preimage schema | `assets/skills/claude/tessera-patch/SKILL.md:123`, `:251-286` |
| C02 | Manual JSON/presence gate, hook then state; CLI publishes coverage after advance | `internal/store/manual.go:27-32`, `:84-127`; `internal/cli/cobra.go:3634-3648`, `:3652-3681` |
| C03 | Strict decoder needs nonempty owner, not requested-slug equality; doctor D7 calls it | `internal/workflow/implement.go:108-134`; `internal/workflow/doctor_d7.go:20-53` |
| C04 | Untyped provenance schema; generated implement writes base/time/hash | `internal/workflow/implement.go:20-36`, `:244-260` |
| C05 | V10 provenance checks base shape/reachability and optional recipe digest, not writer/time | `internal/workflow/verify_landed.go:1460-1497`; `docs/adrs/ADR-013-verify-freshness-overlay.md:788-841` |
| C06 | V10 requested-owner severity, provenance selection, nil gates, no live fallback, later-touch warning; raw tree checks with exact-postimage shortcut | `internal/workflow/verify_anchored.go:1005-1115`, `:1185-1226` |
| C07 | Parent fail-fast explicitly skips V10; malformed landing fails it | `internal/workflow/verify_anchored.go:161-188`, `:707-714`, `:732-739` |
| C08 | Apply preview runs safety and prints errors but returns nil; prechecks consume recipe owner | `internal/cli/cobra.go:804-829`; `internal/workflow/recipe.go:47-60`; `internal/workflow/writefile_safety.go:298-350` |
| C09 | Superseded preimage drift is downgraded, never path safety; healthy/stale peers | `internal/workflow/writefile_safety.go:317-330`, `:390-410`; `internal/workflow/labels.go:433-472` |
| C10 | P6 is no-capture/incomplete; coverage records owner mismatch instead of enforcing manual owner gate | `internal/workflow/implement.go:275-298`; `internal/workflow/recipe_coverage.go:48-62`; `SPEC.md:550-567` |
| C11 | Generation provenance requires complete current derivation, not a historical/manual label | `docs/adrs/ADR-036-recipe-coverage-authority.md:1509-1550`, `:2527-2586` |
| C12 | Coverage grants no cross-base authority or persisted contextual anchors | `SPEC.md:536-546`; `docs/adrs/ADR-036-recipe-coverage-authority.md:1628-1650` |
| C13 | R24 recommends regeneration; apply's old provenance warning also cannot identify writer | `internal/workflow/verify_landed.go:1657-1659`; `internal/cli/cobra.go:1346-1390` |
| C14 | Deliberate manual compatibility freeze; later tightening requires explicit matrix/exits/migration/no-follow/announcement | `docs/prds/PRD-artifact-validation-and-provenance.md:3020-3041`, `:3078-3095` |
| C15 | No historical v1 backfill, D7 asymmetry, proposed receipt amendment not accepted | `docs/adrs/ADR-024-patch-generation-manifest-boundary.md:129-155`, `:218-250`, `:357-380` |
| C16 | Inventory, separate typed receipts and bounded recovery approved for planning only | `docs/prds/PRD-legacy-migration-adoption.md:597-652`, `:654-675` |
| C17 | Current verify schema/landing rules; coverage is independent | `SPEC.md:334-368`, `:536-567`, `:691-698` |
| C18 | D2 missing-manifest non-fixable remediation and malformed-manifest reporting | `internal/workflow/doctor_d2.go:12-58` |
| C19 | CLI no-write option and all-feature aggregation do not change lifecycle | `internal/cli/verify.go:49-64`, `:79-102`, `:149-160` |
| C20 | Verify's recipe parse also does not compare the owner with requested slug | `internal/workflow/verify.go:558-606` |

Historical comparison source:
`docs/state-of-the-art/case-studies/copilot-api-cumulative-verify-2026-08/summary.md`,
sections 2 and 4. Its original 0/53/3 and four/11 measurements are freshly
reproduced here; its health checks and migration conclusions are not silently
promoted to new measurements.
