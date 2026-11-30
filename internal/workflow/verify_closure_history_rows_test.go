package workflow

// ADR-013 Amendment 5 end-to-end refusal and control rows over the
// synthetic GH #25 shape (A5-E1). Each subtest name carries its row id;
// each negative asserts the row's specific R29 token (no false pass).

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/tesseracode/tesserapatch/internal/store"
)

// a5Amend rewrites HEAD's message (the trailer block is the last
// paragraph) and returns the new HEAD.
func a5Amend(t *testing.T, root, subject, block string) string {
	t.Helper()
	mustGit(t, root, "commit", "-q", "--amend", "-m", subject, "-m", block)
	return gitHeadOf(t, root)
}

func a5HeadMessageBlock(t *testing.T, root string) string {
	t.Helper()
	msg := mustGit(t, root, "log", "-1", "--format=%B")
	parts := strings.Split(strings.TrimSpace(msg), "\n\n")
	return parts[len(parts)-1]
}

// a5RequireRefusedNaming is a5RequireRefused plus a detail substring.
func a5RequireRefusedNaming(t *testing.T, r *VerifyReport, member, token, naming string) {
	t.Helper()
	a5RequireRefused(t, r, member, token)
	v7 := checkByID(t, r, CheckRecipeReplayClean)
	if naming != "" && !strings.Contains(v7.Remediation, naming) {
		t.Fatalf("V7 remediation does not name %q:\n%s", naming, v7.Remediation)
	}
}

func a5ShortSHA(c string) string {
	if len(c) > 12 {
		return c[:12]
	}
	return c
}

func TestA5ClosureRows(t *testing.T) {
	t.Run("A5-T7/disjoint-control", func(t *testing.T) {
		fx := newA5Fixture(t)
		fx.client()
		r := fx.verify("client")
		if r.ExitCode != 0 || r.FailedAt != "" || len(r.ClosureExplanations) != 0 {
			t.Fatalf("disjoint control: exit=%d failed_at=%q expl=%+v", r.ExitCode, r.FailedAt, r.ClosureExplanations)
		}
		if _, ok := advisoryByCode(r, AdvisoryExplainedByRecordedLandings); ok {
			t.Fatalf("disjoint control carries the A3 advisory")
		}
		blob, _ := json.Marshal(r)
		if strings.Contains(string(blob), "closure_explanations") {
			t.Fatalf("disjoint control emits closure_explanations: %s", blob)
		}
	})

	t.Run("A5-T8/same-state-twice", func(t *testing.T) {
		fx := newA5Fixture(t)
		fx.upgrade()
		fx.client()
		state := func() string {
			return mustGit(t, fx.root, "status", "--porcelain", "--ignored") + "\n" +
				mustGit(t, fx.root, "for-each-ref") + "\n" + mustGit(t, fx.root, "worktree", "list", "--porcelain")
		}
		before := state()
		snap := func(r *VerifyReport) string {
			c := *r
			c.VerifiedAt = ""
			b, err := json.Marshal(&c)
			if err != nil {
				t.Fatal(err)
			}
			return string(b)
		}
		a, b := snap(fx.verify("client")), snap(fx.verify("client"))
		if a != b {
			t.Fatalf("second verify differs:\n%s\n%s", a, b)
		}
		if after := state(); after != before {
			t.Fatalf("verify wrote to the tree, refs or worktrees:\n%s\n---\n%s", before, after)
		}
	})

	t.Run("A5-T14/undo-by-modification", func(t *testing.T) {
		fx := newA5Fixture(t)
		fx.feature("upgrade", "provider")
		c := fx.land("upgrade", a5Provider, a5Body(""), true)
		fx.client()
		a5RequireExplained(t, fx.verify("client"), "provider", 1, "upgrade@"+c)
	})

	t.Run("A5-T15/forged-patch-sha", func(t *testing.T) {
		fx := newA5Fixture(t)
		c := fx.upgrade()
		block := a5HeadMessageBlock(t, fx.root)
		patch, _ := os.ReadFile(artifactPath(fx.root, "upgrade", "post-apply.patch"))
		forged := strings.Replace(block, sha256Hex(patch), strings.Repeat("0", 64), 1)
		if forged == block {
			t.Fatalf("fixture: Patch-SHA not found in %q", block)
		}
		_ = c
		a5Amend(t, fx.root, "feat: land upgrade", forged)
		fx.client()
		a5RequireRefused(t, fx.verify("client"), "provider", a3TokExplainingEvidence)
	})

	t.Run("A5-T16/correct-trailers-different-change", func(t *testing.T) {
		fx := newA5Fixture(t)
		fx.upgrade()
		mustWriteFile(t, filepath.Join(fx.root, a5Provider), a5Body("NOT-THE-RECORDED-CHANGE"))
		mustGit(t, fx.root, "add", "-A")
		mustGit(t, fx.root, "commit", "-q", "--amend", "--no-edit")
		c := gitHeadOf(t, fx.root)
		fx.client()
		a5RequireRefusedNaming(t, fx.verify("client"), "provider", a3TokUnexplainedCommit, a5ShortSHA(c))
	})

	t.Run("A5-T17/patch-removed", func(t *testing.T) {
		fx := newA5Fixture(t)
		fx.upgrade()
		fx.client()
		if err := os.Remove(artifactPath(fx.root, "upgrade", "post-apply.patch")); err != nil {
			t.Fatal(err)
		}
		a5RequireRefused(t, fx.verify("client"), "provider", a3TokExplainingEvidence)
	})

	t.Run("A5-T18/patch-rerecorded-stale", func(t *testing.T) {
		fx := newA5Fixture(t)
		fx.upgrade()
		fx.client()
		p := artifactPath(fx.root, "upgrade", "post-apply.patch")
		b, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		nb := strings.Replace(string(b), "UPGRADE", "UPGRADX", 1)
		if nb == string(b) {
			t.Fatalf("fixture: patch lacks UPGRADE")
		}
		if err := os.WriteFile(p, []byte(nb), 0o644); err != nil {
			t.Fatal(err)
		}
		a5RequireRefused(t, fx.verify("client"), "provider", a3TokExplainingEvidence)
	})

	t.Run("A5-T20/legacy-no-ledger", func(t *testing.T) {
		fx := newA5Fixture(t)
		fx.feature("upgrade", "provider")
		fx.landFiles("upgrade", false, a5Provider, a5Body("UPGRADE"))
		fx.client()
		a5RequireRefused(t, fx.verify("client"), "provider", a3TokExplainingGeneration)
	})

	t.Run("A5-T20/unreadable-ledger", func(t *testing.T) {
		fx := newA5Fixture(t)
		fx.upgrade()
		fx.client()
		p := filepath.Join(fx.root, ".tpatch", "features", "upgrade", "artifacts", "patch-generations.json")
		if _, err := os.Stat(p); err != nil {
			p = filepath.Join(fx.root, ".tpatch", "features", "upgrade", "patch-generations.json")
		}
		if _, err := os.Stat(p); err != nil {
			t.Fatalf("fixture: ledger not found: %v", err)
		}
		if err := os.WriteFile(p, []byte("{not json"), 0o644); err != nil {
			t.Fatal(err)
		}
		a5RequireRefused(t, fx.verify("client"), "provider", a3TokExplainingGeneration)
	})

	for _, st := range []store.FeatureState{store.StateRejected, store.StateUnapplied, store.StateUpstreamMerged, store.StateImplementing} {
		st := st
		t.Run("A5-T21/state-"+string(st), func(t *testing.T) {
			fx := newA5Fixture(t)
			fx.upgrade()
			fx.client()
			if err := fx.s.MarkFeatureState("upgrade", st, "test", ""); err != nil {
				t.Fatal(err)
			}
			a5RequireRefusedNaming(t, fx.verify("client"), "provider", a3TokExplainingState, string(st))
		})
	}

	t.Run("A5-T23/unrecorded-edit-then-revert", func(t *testing.T) {
		fx := newA5Fixture(t)
		fx.upgrade()
		body := a5Body("UPGRADE")
		u1 := fx.edit(a5Provider, strings.Replace(body, "line-a", "line-U1", 1))
		fx.edit(a5Provider, body)
		fx.client()
		a5RequireRefusedNaming(t, fx.verify("client"), "provider", a3TokUnexplainedCommit, a5ShortSHA(u1))
	})

	t.Run("A5-T24/mode-only", func(t *testing.T) {
		fx := newA5Fixture(t)
		fx.upgrade()
		mustGit(t, fx.root, "update-index", "--chmod=+x", a5Provider)
		mustGit(t, fx.root, "commit", "-q", "-m", "mode only")
		fx.client()
		a5RequireRefused(t, fx.verify("client"), "provider", a3TokUnsupportedFootprintChange)
	})

	t.Run("A5-T25/landing-edits-extra-line", func(t *testing.T) {
		fx := newA5Fixture(t)
		fx.upgrade()
		extra := strings.Replace(a5Body("UPGRADE"), "line-l", "line-EXTRA", 1)
		mustWriteFile(t, filepath.Join(fx.root, a5Provider), extra)
		mustGit(t, fx.root, "add", "-A")
		mustGit(t, fx.root, "commit", "-q", "--amend", "--no-edit")
		c := gitHeadOf(t, fx.root)
		fx.client()
		a5RequireRefusedNaming(t, fx.verify("client"), "provider", a3TokUnexplainedCommit, a5ShortSHA(c))
	})

	t.Run("A5-T27/untrailed-cherry-pick", func(t *testing.T) {
		fx := newA5Fixture(t)
		mainBranch := mustGit(t, fx.root, "rev-parse", "--abbrev-ref", "HEAD")
		mustGit(t, fx.root, "checkout", "-q", "-b", "side")
		fx.upgrade()
		mustGit(t, fx.root, "checkout", "-q", mainBranch)
		mustGit(t, fx.root, "cherry-pick", "side")
		pick := a5Amend(t, fx.root, "copy of the upgrade change", "no trailers here")
		fx.client()
		a5RequireRefusedNaming(t, fx.verify("client"), "provider", a3TokUnexplainedCommit, a5ShortSHA(pick))
	})

	t.Run("A5-T30/merge-in-range", func(t *testing.T) {
		fx := newA5Fixture(t)
		mainBranch := mustGit(t, fx.root, "rev-parse", "--abbrev-ref", "HEAD")
		mustGit(t, fx.root, "checkout", "-q", "-b", "side")
		fx.edit("src/side.txt", "side\n")
		mustGit(t, fx.root, "checkout", "-q", mainBranch)
		mustGit(t, fx.root, "merge", "-q", "--no-ff", "-m", "merge side", "side")
		fx.upgrade()
		fx.client()
		a5RequireRefused(t, fx.verify("client"), "provider", a3TokMergeInRange)
	})

	t.Run("A5-T36/two-feature-values", func(t *testing.T) {
		fx := newA5Fixture(t)
		fx.upgrade()
		block := a5HeadMessageBlock(t, fx.root)
		a5Amend(t, fx.root, "feat: land upgrade", block+"\nTpatch-Feature: stranger")
		fx.client()
		a5RequireRefused(t, fx.verify("client"), "provider", a3TokMultipleAttestations)
	})

	t.Run("A5-T36/parsed-plus-raw-line", func(t *testing.T) {
		fx := newA5Fixture(t)
		fx.upgrade()
		block := a5HeadMessageBlock(t, fx.root)
		mustGit(t, fx.root, "commit", "-q", "--amend", "-m", "feat: land upgrade", "-m", "Tpatch-Feature: stranger\nnot a trailer paragraph", "-m", block)
		fx.client()
		a5RequireRefused(t, fx.verify("client"), "provider", a3TokMultipleAttestations)
	})

	t.Run("A5-T45/replace-graft-hides-edit", func(t *testing.T) {
		fx := newA5Fixture(t)
		u := fx.edit(a5Provider, a5Body("UNRECORDED"))
		_ = u
		c := fx.upgrade()
		fx.client()
		mustGit(t, fx.root, "replace", "--graft", c, fx.pLanding)
		a5RequireRefusedNaming(t, fx.verify("client"), "provider", a3TokReplacedHistory, "refs/replace/")
	})

	t.Run("A5-T46/replace-blob", func(t *testing.T) {
		fx := newA5Fixture(t)
		fx.upgrade()
		fx.client()
		blob := strings.TrimSpace(mustGit(t, fx.root, "rev-parse", fx.iLanding+":"+a5SDK))
		rf := filepath.Join(t.TempDir(), "replacement")
		mustWriteFile(t, rf, "replacement\n")
		other := strings.TrimSpace(mustGit(t, fx.root, "hash-object", "-w", rf))
		mustGit(t, fx.root, "replace", blob, other)
		a5RequireRefused(t, fx.verify("client"), "provider", a3TokReplacedHistory)
	})

	t.Run("A5-T46/replace-tree", func(t *testing.T) {
		fx := newA5Fixture(t)
		fx.upgrade()
		fx.client()
		// The replacement keeps provider.txt (drift stays, A3 runs) and
		// alters only sdk.txt.
		tree := mustGit(t, fx.root, "rev-parse", fx.iLanding+"^{tree}")
		idx := filepath.Join(t.TempDir(), "index")
		git := func(args ...string) string {
			cmd := exec.Command("git", args...)
			cmd.Dir = fx.root
			cmd.Env = append(os.Environ(), "GIT_INDEX_FILE="+idx)
			out, err := cmd.CombinedOutput()
			if err != nil {
				t.Fatalf("git %v: %v\n%s", args, err, out)
			}
			return strings.TrimSpace(string(out))
		}
		git("read-tree", fx.iLanding)
		rf := filepath.Join(t.TempDir(), "sdk")
		mustWriteFile(t, rf, "replaced sdk\n")
		blob := mustGit(t, fx.root, "hash-object", "-w", rf)
		git("update-index", "--cacheinfo", "100644,"+blob+","+a5SDK)
		other := git("write-tree")
		mustGit(t, fx.root, "replace", tree, other)
		if r := fx.verify("client"); r.ExitCode == 0 {
			t.Fatalf("tree replacement passed: %+v", r.ClosureExplanations)
		}
		a5RequireRefused(t, fx.verify("client"), "provider", a3TokReplacedHistory)
	})

	t.Run("A5-T46/replace-ref-with-use-replace-refs-false", func(t *testing.T) {
		fx := newA5Fixture(t)
		fx.upgrade()
		fx.client()
		mustGit(t, fx.root, "replace", "--graft", fx.iLanding, fx.pLanding+"^")
		mustGit(t, fx.root, "config", "core.useReplaceRefs", "false")
		a5RequireRefused(t, fx.verify("client"), "provider", a3TokReplacedHistory)
	})

	t.Run("A5-T47/info-grafts", func(t *testing.T) {
		fx := newA5Fixture(t)
		fx.upgrade()
		fx.client()
		g := filepath.Join(fx.root, ".git", "info", "grafts")
		if err := os.MkdirAll(filepath.Dir(g), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(g, []byte(fx.iLanding+" "+fx.pLanding+"\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		a5RequireRefused(t, fx.verify("client"), "provider", a3TokReplacedHistory)
	})

	for _, env := range []string{"GIT_REPLACE_REF_BASE", "GIT_GRAFT_FILE"} {
		env := env
		t.Run("A5-T47/env-"+env, func(t *testing.T) {
			fx := newA5Fixture(t)
			fx.upgrade()
			fx.client()
			v := "refs/empty-namespace/"
			if env == "GIT_GRAFT_FILE" {
				v = filepath.Join(t.TempDir(), "grafts")
				if err := os.WriteFile(v, []byte(fx.iLanding+" "+fx.pLanding+"\n"), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			t.Setenv(env, v)
			a5RequireRefused(t, fx.verify("client"), "provider", a3TokReplacedHistory)
		})
	}

	t.Run("A5-T58/selector-admission-unit", func(t *testing.T) {
		if len(a3SelectorEnv) != 13 {
			t.Fatalf("selector set has %d names, want 13", len(a3SelectorEnv))
		}
		for _, name := range a3SelectorEnv {
			for _, val := range []string{"x", ""} {
				ref, _ := a3AdmitSelectorEnv(func(k string) (string, bool) {
					if k == name {
						return val, true
					}
					return "", false
				})
				if ref == nil || ref.token != a3TokRepositorySelection || !strings.Contains(ref.detail, name) {
					t.Fatalf("%s=%q: %+v", name, val, ref)
				}
			}
		}
		ref, _ := a3AdmitSelectorEnv(func(k string) (string, bool) {
			switch k {
			case "GIT_WORK_TREE", "GIT_DIR":
				return "", true
			}
			return "", false
		})
		if ref == nil || !strings.Contains(ref.detail, "GIT_DIR GIT_WORK_TREE") && !strings.Contains(ref.detail, "GIT_DIR, GIT_WORK_TREE") {
			t.Fatalf("names must be sorted: %+v", ref)
		}
		if ref, _ := a3AdmitSelectorEnv(func(string) (string, bool) { return "", false }); ref != nil {
			t.Fatalf("no selector set must admit: %+v", ref)
		}
	})

	t.Run("A5-T58/public-git-dir-set", func(t *testing.T) {
		fx := newA5Fixture(t)
		fx.upgrade()
		fx.client()
		idx := filepath.Join(fx.root, ".git", "index")
		before, err := os.ReadFile(idx)
		if err != nil {
			t.Fatal(err)
		}
		fiBefore, _ := os.Stat(idx)
		t.Setenv("GIT_DIR", filepath.Join(fx.root, ".git"))
		r := fx.verify("client")
		if r.ExitCode == 0 || len(r.ClosureExplanations) != 0 {
			t.Fatalf("a selector-bearing run passed via A3: exit=%d expl=%+v", r.ExitCode, r.ClosureExplanations)
		}
		if _, ok := advisoryByCode(r, AdvisoryExplainedByRecordedLandings); ok {
			t.Fatalf("selector-bearing run carries the A3 advisory")
		}
		a5RequireRefusedNaming(t, r, "provider", a3TokRepositorySelection, "GIT_DIR")
		after, _ := os.ReadFile(idx)
		fiAfter, _ := os.Stat(idx)
		if string(after) != string(before) || !fiAfter.ModTime().Equal(fiBefore.ModTime()) {
			t.Fatalf("the real index changed")
		}
	})
}

// a5Lines is a5Body with several lines replaced (index → text).
func a5Lines(repl map[int]string) string {
	lines := strings.Split(strings.TrimSuffix(a5Body(""), "\n"), "\n")
	for i, v := range repl {
		lines[i] = v
	}
	return strings.Join(lines, "\n") + "\n"
}

// a5Seeded is newA5Fixture before P lands (callers order P themselves).
func a5Seeded(t *testing.T) *a5Fixture {
	t.Helper()
	f := newA5OverlapFixture(t)
	mustWriteFile(t, filepath.Join(f.root, a5Provider), a5Body(""))
	mustWriteFile(t, filepath.Join(f.root, a5SDK), a5Body(""))
	mustWriteFile(t, filepath.Join(f.root, a5Client), a5Body(""))
	mustGit(t, f.root, "add", "-A")
	mustGit(t, f.root, "commit", "-q", "-m", "product seed")
	return &a5Fixture{overlapFixture: f}
}

// a5EmptyCommits appends n tree-preserving commits on the current branch
// through one fast-import process.
func a5EmptyCommits(t *testing.T, root string, n int) {
	t.Helper()
	branch := mustGit(t, root, "symbolic-ref", "HEAD")
	head := gitHeadOf(t, root)
	var b strings.Builder
	for i := 0; i < n; i++ {
		b.WriteString("commit " + branch + "\ncommitter Fixture <f@example.invalid> 1700000000 +0000\ndata 6\nempty\n")
		if i == 0 {
			b.WriteString("from " + head + "\n")
		}
		b.WriteString("\n")
	}
	cmd := exec.Command("git", "fast-import", "--quiet")
	cmd.Dir = root
	cmd.Stdin = strings.NewReader(b.String())
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("fast-import: %v\n%s", err, out)
	}
}

func a5RevCount(t *testing.T, root, rng string) int {
	t.Helper()
	n := 0
	for _, l := range strings.Split(mustGit(t, root, "rev-list", "--first-parent", rng), "\n") {
		if strings.TrimSpace(l) != "" {
			n++
		}
	}
	return n
}

func TestA5ClosureRowsShapes(t *testing.T) {
	t.Run("A5-T2/descendant-at-tip-walks-whole-range", func(t *testing.T) {
		fx := newA5Fixture(t)
		c := fx.upgrade()
		fx.edit("src/other.txt", "other\n")
		fx.client()
		fx.feature("split", "client")
		fx.land("split", a5Client, a5Body("SPLIT"), true)
		walked := a5RevCount(t, fx.root, fx.pLanding+".."+fx.fLanding)
		if walked != 3 {
			t.Fatalf("fixture: R has %d commits", walked)
		}
		a5RequireExplained(t, fx.verify("split"), "provider", walked, "upgrade@"+c)
	})

	t.Run("A5-T4/last-explaining-landing-is-anchor", func(t *testing.T) {
		fx := newA5Fixture(t)
		fx.edit("src/other.txt", "other\n")
		c := fx.upgrade()
		fx.client()
		if mustGit(t, fx.root, "rev-parse", fx.fLanding+"^") != c {
			t.Fatalf("fixture: A is not X's landing")
		}
		a5RequireExplained(t, fx.verify("client"), "provider", 2, "upgrade@"+c)
	})

	t.Run("A5-T5/two-ordered-landings-same-line", func(t *testing.T) {
		fx := newA5Fixture(t)
		fx.feature("upgrade", "provider")
		c1 := fx.land("upgrade", a5Provider, a5Body("UPGRADE-1"), true)
		fx.feature("upgrade2", "provider")
		c2 := fx.land("upgrade2", a5Provider, a5Body("UPGRADE-2"), true)
		fx.client()
		a5RequireExplained(t, fx.verify("client"), "provider", 2, "upgrade@"+c1, "upgrade2@"+c2)
	})

	t.Run("A5-T6/no-hard-edge-path", func(t *testing.T) {
		fx := newA5Fixture(t)
		fx.feature("upgrade")
		c := fx.land("upgrade", a5Provider, a5Body("UPGRADE"), true)
		fx.client()
		a5RequireExplained(t, fx.verify("client"), "provider", 1, "upgrade@"+c)
	})

	twoMembers := func(t *testing.T) *a5Fixture {
		fx := newA5Fixture(t)
		fx.feature("sdkp")
		fx.land("sdkp", a5SDK, a5Body("SDKP"), true)
		fx.upgrade()
		return fx
	}

	t.Run("A5-T9/two-blocked-members-explained", func(t *testing.T) {
		fx := twoMembers(t)
		fx.feature("client", "provider", "sdkp")
		fx.fLanding = fx.land("client", a5Client, a5Body("CLIENT"), true)
		r := fx.verify("client")
		if r.ExitCode != 0 || len(r.ClosureExplanations) != 2 {
			t.Fatalf("exit=%d failed_at=%q expl=%+v", r.ExitCode, r.FailedAt, r.ClosureExplanations)
		}
		if r.ClosureExplanations[0].Member != "provider" || r.ClosureExplanations[1].Member != "sdkp" {
			t.Fatalf("closure order: %+v", r.ClosureExplanations)
		}
		var adv []string
		for _, a := range r.Advisories {
			if a.Code == AdvisoryExplainedByRecordedLandings {
				adv = append(adv, a.Slug)
			}
		}
		if strings.Join(adv, ",") != "provider,sdkp" {
			t.Fatalf("advisories %v", adv)
		}
	})

	t.Run("A5-T43/first-explained-second-refused", func(t *testing.T) {
		fx := twoMembers(t)
		fx.edit(a5SDK, a5Lines(map[int]string{5: "SDK-UPGRADE", 9: "UNRECORDED"}))
		fx.feature("client", "provider", "sdkp")
		fx.fLanding = fx.land("client", a5Client, a5Body("CLIENT"), true)
		r := fx.verify("client")
		a5RequireRefused(t, r, "sdkp", a3TokUnexplainedCommit)
		blob, _ := json.Marshal(r)
		if strings.Contains(string(blob), "closure_explanations") || strings.Contains(string(blob), AdvisoryExplainedByRecordedLandings) {
			t.Fatalf("failing entry carries an explanation: %s", blob)
		}
	})

	t.Run("A5-T11/shallow-clone-boundary-below-L", func(t *testing.T) {
		fx := newA5Fixture(t)
		c := fx.upgrade()
		fx.client()
		depth := a5RevCount(t, fx.root, fx.pLanding+"^.."+fx.fLanding) + 1
		clone := filepath.Join(a5CanonicalDir(t), "shallow")
		mustGit(t, fx.root, "clone", "-q", "--no-local", "--depth", itoa(depth), "file://"+filepath.ToSlash(fx.root), clone)
		if mustGit(t, clone, "rev-parse", "--is-shallow-repository") != "true" {
			t.Fatalf("fixture: clone is not shallow")
		}
		s, err := store.Open(clone)
		if err != nil {
			t.Fatal(err)
		}
		r, _ := RunVerify(s, "client", VerifyOptions{NoWrite: true})
		if r == nil {
			t.Fatal("nil report")
		}
		a5RequireExplained(t, r, "provider", 1, "upgrade@"+c)
		if r.Repository == nil || !r.Repository.Shallow {
			t.Fatalf("repository.shallow not true: %+v", r.Repository)
		}
		a, _ := advisoryByCode(r, AdvisoryExplainedByRecordedLandings)
		if !strings.Contains(a.Message, "this repository is a shallow clone") {
			t.Fatalf("R28 lacks the shallow suffix: %s", a.Message)
		}
	})

	t.Run("A5-T19/re-landed-later-old-block", func(t *testing.T) {
		fx := newA5Fixture(t)
		fx.upgrade()
		fx.client()
		c2 := fx.landFiles("upgrade", true, a5SDK, a5Body("SDK-UPGRADE-2"))
		a5RequireRefusedNaming(t, fx.verify("client"), "provider", a3TokExplainingEvidence, a5ShortSHA(c2))
	})

	t.Run("A5-T22/two-identical-attestations", func(t *testing.T) {
		fx := newA5Fixture(t)
		fx.upgrade()
		block := a5HeadMessageBlock(t, fx.root)
		mustGit(t, fx.root, "commit", "-q", "--allow-empty", "-m", "feat: land upgrade", "-m", block)
		fx.client()
		a5RequireRefused(t, fx.verify("client"), "provider", a3TokExplainingEvidence)
	})

	t.Run("A5-T26/exact-landing-before-L-copy-in-R", func(t *testing.T) {
		fx := a5Seeded(t)
		fx.feature("upgrade")
		fx.land("upgrade", a5Provider, a5Lines(map[int]string{6: "X-G"}), true)
		fx.edit(a5Provider, a5Body(""))
		fx.feature("provider")
		fx.pLanding = fx.land("provider", a5Provider, a5Body("PROVIDER"), true)
		copyC := fx.edit(a5Provider, a5Lines(map[int]string{5: "PROVIDER", 6: "X-G"}))
		fx.client()
		a5RequireRefusedNaming(t, fx.verify("client"), "provider", a3TokUnexplainedCommit, a5ShortSHA(copyC))
	})

	t.Run("A5-T29/rename", func(t *testing.T) {
		fx := newA5Fixture(t)
		fx.upgrade()
		block := a5HeadMessageBlock(t, fx.root)
		mustGit(t, fx.root, "mv", a5Provider, "product/provider-renamed.txt")
		mustGit(t, fx.root, "commit", "-q", "-m", "feat: land upgrade", "-m", block)
		fx.client()
		a5RequireRefused(t, fx.verify("client"), "provider", a3TokUnsupportedFootprintChange)
	})

	t.Run("A5-T29/delete", func(t *testing.T) {
		fx := newA5Fixture(t)
		fx.upgrade()
		block := a5HeadMessageBlock(t, fx.root)
		mustGit(t, fx.root, "rm", "-q", a5Provider)
		mustGit(t, fx.root, "commit", "-q", "-m", "feat: land upgrade", "-m", block)
		fx.client()
		a5RequireRefused(t, fx.verify("client"), "provider", a3TokUnsupportedFootprintChange)
	})

	t.Run("A5-T29/became-directory", func(t *testing.T) {
		fx := newA5Fixture(t)
		fx.upgrade()
		block := a5HeadMessageBlock(t, fx.root)
		mustGit(t, fx.root, "rm", "-q", a5Provider)
		mustWriteFile(t, filepath.Join(fx.root, a5Provider, "c"), "child\n")
		mustGit(t, fx.root, "add", "-A")
		mustGit(t, fx.root, "commit", "-q", "-m", "feat: land upgrade", "-m", block)
		// Keep G1's shadow-base well-typed; the historical child path,
		// not an unrelated current directory/file conflict, exercises D49.
		mustGit(t, fx.root, "rm", "-qr", a5Provider)
		fx.edit(a5Provider, a5Body("RESTORED-TO-FILE"))
		fx.client()
		a5RequireRefusedNaming(t, fx.verify("client"), "provider", a3TokUnsupportedFootprintChange, "became a directory")
	})

	for _, tc := range []struct {
		n    int
		pass bool
	}{{1023, true}, {1024, false}} {
		tc := tc
		t.Run("A5-T33/walk-"+itoa(tc.n+1), func(t *testing.T) {
			fx := newA5Fixture(t)
			c := fx.upgrade()
			a5EmptyCommits(t, fx.root, tc.n)
			fx.client()
			if got := a5RevCount(t, fx.root, fx.pLanding+".."+fx.fLanding+"^"); got != tc.n+1 {
				t.Fatalf("fixture: R has %d commits", got)
			}
			r := fx.verify("client")
			if tc.pass {
				a5RequireExplained(t, r, "provider", 1024, "upgrade@"+c)
			} else {
				a5RequireRefused(t, r, "provider", a3TokWalkBound)
			}
		})
	}

	for _, tc := range []struct {
		n    int
		pass bool
	}{{512, true}, {513, false}} {
		tc := tc
		t.Run("A5-T34/footprint-"+itoa(tc.n), func(t *testing.T) {
			fx := a5Seeded(t)
			fx.feature("provider")
			pairs := []string{a5Provider, a5Body("PROVIDER")}
			for i := 1; i < tc.n; i++ {
				pairs = append(pairs, "product/m/f"+itoa(i)+".txt", "m\n")
			}
			fx.pLanding = fx.landFiles("provider", true, pairs...)
			c := fx.upgrade()
			fx.client()
			r := fx.verify("client")
			if tc.pass {
				a5RequireExplained(t, r, "provider", 1, "upgrade@"+c)
			} else {
				a5RequireRefused(t, r, "provider", a3TokFootprintBound)
			}
		})
	}

	for _, tc := range []struct {
		n    int
		pass bool
	}{{32, true}, {33, false}} {
		tc := tc
		t.Run("A5-T35/landings-"+itoa(tc.n), func(t *testing.T) {
			fx := newA5Fixture(t)
			var want []string
			for i := 0; i < tc.n; i++ {
				slug := "up" + itoa(i)
				fx.feature(slug)
				want = append(want, slug+"@"+fx.land(slug, a5Provider, a5Body("UP-"+itoa(i)), true))
			}
			fx.client()
			r := fx.verify("client")
			if tc.pass {
				a5RequireExplained(t, r, "provider", tc.n, want...)
			} else {
				a5RequireRefused(t, r, "provider", a3TokLandingsBound)
			}
		})
	}

	t.Run("A5-T37/member-slug-non-matching-digests", func(t *testing.T) {
		fx := newA5Fixture(t)
		pBlock := strings.TrimSpace(mustGit(t, fx.root, "log", "-1", "--format=%(trailers:only)", fx.pLanding))
		re := strings.Split(pBlock, "\n")
		for i, l := range re {
			if strings.HasPrefix(l, "Tpatch-Patch-SHA: ") {
				re[i] = "Tpatch-Patch-SHA: " + strings.Repeat("1", 64)
			}
		}
		mustWriteFile(t, filepath.Join(fx.root, a5Provider), a5Body("SELF"))
		mustGit(t, fx.root, "add", "-A")
		mustGit(t, fx.root, "commit", "-q", "-m", "provider again", "-m", strings.Join(re, "\n"))
		fx.client()
		a5RequireRefused(t, fx.verify("client"), "provider", a3TokSelfLanding)
	})

	t.Run("A5-T37/earlier-landing-of-target", func(t *testing.T) {
		fx := newA5Fixture(t)
		fx.upgrade()
		block := a5HeadMessageBlock(t, fx.root)
		block = strings.Replace(block, "Tpatch-Feature: upgrade", "Tpatch-Feature: client", 1)
		bl := strings.Split(block, "\n")
		for i, l := range bl {
			if strings.HasPrefix(l, "Tpatch-Patch-SHA: ") {
				bl[i] = "Tpatch-Patch-SHA: " + strings.Repeat("2", 64)
			}
		}
		block = strings.Join(bl, "\n")
		mustWriteFile(t, filepath.Join(fx.root, a5Provider), a5Body("EARLY-CLIENT"))
		mustGit(t, fx.root, "add", "-A")
		mustGit(t, fx.root, "commit", "-q", "-m", "early client", "-m", block)
		fx.client()
		r := fx.verify("client")
		if r.ExitCode == 0 {
			t.Fatalf("an earlier landing of T passed: %+v", r.ClosureExplanations)
		}
		if r.FailedAt == FailedAtParentLandingDrift {
			a5RequireRefused(t, r, "provider", a3TokSelfLanding)
		} else {
			b, _ := json.Marshal(r.Checks)
			t.Logf("released landing evidence refuses first: failed_at=%s %s", r.FailedAt, b)
		}
	})

	t.Run("A5-T38/start-not-clean-at-L", func(t *testing.T) {
		fx := newA5Fixture(t)
		mustWriteFile(t, filepath.Join(fx.root, a5Provider), a5Lines(map[int]string{5: "PROVIDER", 4: "DRIFTED-CONTEXT"}))
		mustGit(t, fx.root, "add", "-A")
		mustGit(t, fx.root, "commit", "-q", "--amend", "--no-edit")
		fx.pLanding = gitHeadOf(t, fx.root)
		fx.feature("upgrade", "provider")
		fx.iLanding = fx.land("upgrade", a5Provider, a5Lines(map[int]string{5: "UPGRADE", 4: "DRIFTED-CONTEXT"}), true)
		fx.client()
		a5RequireRefused(t, fx.verify("client"), "provider", a3TokStartNotClean)
	})

	t.Run("A5-T38/L-equals-A", func(t *testing.T) {
		fx := newA5Fixture(t)
		mustWriteFile(t, filepath.Join(fx.root, a5Provider), a5Lines(map[int]string{5: "PROVIDER", 4: "DRIFTED-CONTEXT"}))
		mustGit(t, fx.root, "add", "-A")
		mustGit(t, fx.root, "commit", "-q", "--amend", "--no-edit")
		fx.client()
		a5RequireRefused(t, fx.verify("client"), "provider", a3TokStartNotClean)
	})

	t.Run("A5-T39/A5-T53/member-patch-admission-unit", func(t *testing.T) {
		rename := "diff --git a/x.txt b/y.txt\nsimilarity index 100%\nrename from x.txt\nrename to y.txt\n"
		binary := "diff --git a/b.bin b/b.bin\nindex 1111111..2222222 100644\nGIT binary patch\nliteral 1\nIcmZ?l000930RR91\n\nliteral 1\nIcmZ?l000930RR91\n\n"
		copyP := "diff --git a/x.txt b/z.txt\nsimilarity index 100%\ncopy from x.txt\ncopy to z.txt\n"
		for _, c := range []struct{ name, p string }{{"rename", rename}, {"binary", binary}, {"A5-T53-copy", copyP}, {"A5-T53-empty", ""}, {"A5-T53-garbage", "diff --git a/x\n@@ nonsense\n"}} {
			c := c
			t.Run(c.name, func(t *testing.T) {
				_, ref := a3Footprint([]byte(c.p))
				if ref == nil || ref.token != a3TokUnsupportedMemberPatch {
					t.Fatalf("%+v", ref)
				}
			})
		}
		ok := "diff --git a/x.txt b/x.txt\nindex 1111111..2222222 100644\n--- a/x.txt\n+++ b/x.txt\n@@ -1 +1 @@\n-a\n+b\n"
		if f, ref := a3Footprint([]byte(ok)); ref != nil || len(f) != 1 || f[0] != "x.txt" {
			t.Fatalf("control: %v %+v", f, ref)
		}
	})
}

func itoa(i int) string { return strconv.Itoa(i) }

// TestA5ClosureRowsAttribution drives D50's per-commit attribution
// (a3ExplainCommit) directly where released checks preempt the public
// shape (A5-T37 target arm: two Tpatch-Feature: T commits make the
// released baseline unavailable; A5-T52: unit-only by the row's text).
func TestA5ClosureRowsAttribution(t *testing.T) {
	fx := newA5Fixture(t)
	fx.upgrade()
	mk := func(body, msg string) (string, string) {
		parent := gitHeadOf(t, fx.root)
		mustWriteFile(t, filepath.Join(fx.root, a5Provider), body)
		mustGit(t, fx.root, "add", "-A")
		mf := filepath.Join(t.TempDir(), "msg")
		mustWriteFile(t, mf, msg)
		mustGit(t, fx.root, "commit", "-q", "-F", mf)
		return gitHeadOf(t, fx.root), parent
	}
	digest := "Tpatch-Patch-SHA: " + strings.Repeat("3", 64) + "\nTpatch-Recipe-SHA: none\nTpatch-Base-Commit: " + fx.pLanding + "\n"
	cT, pT := mk(a5Body("T-ARM"), "early client\n\nTpatch-Feature: client\n"+digest)
	cRaw, pRaw := mk(a5Body("RAW-ONLY"), "raw only\n\nTpatch-Feature: upgrade\nnot a trailer paragraph line\n")
	cTwo, pTwo := mk(a5Body("PARSED-PLUS-RAW"), "two\n\nTpatch-Feature: upgrade\nprose\n\nTpatch-Feature: upgrade\n"+digest)
	s, err := store.Open(fx.root)
	if err != nil {
		t.Fatal(err)
	}
	ctx := newVerifyRunContext(s)
	for _, tc := range []struct {
		name, c, p, tok string
	}{
		{"A5-T37/target-arm", cT, pT, a3TokSelfLanding},
		{"A5-T52/parsed-0-raw-1", cRaw, pRaw, a3TokExplainingEvidence},
		{"A5-T36/parsed-1-raw-2", cTwo, pTwo, a3TokMultipleAttestations},
	} {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			var lex []a3PathTuple
			_, ref := a3ExplainCommit(ctx, "client", "provider", tc.c, tc.p, []string{a5Provider}, a5Provider, &lex)
			if ref == nil || ref.token != tc.tok {
				t.Fatalf("%+v, want %s", ref, tc.tok)
			}
		})
	}
}

// TestA5ClosureRowsLexical covers D48's ordered lexical stage directly
// (the public spellings reach it through G1; these pin token, order and
// byte-exact detail).
func TestA5ClosureRowsLexical(t *testing.T) { a5GroupLexical(t, a5RunAll(t)) }

func a5GroupLexical(t *testing.T, a5Sub a5Runner) {
	op := func(slug, kind, p string) a3PathTuple { return a3PathTuple{slug: slug, kind: kind, path: p} }
	want := func(t *testing.T, ref *a3Refusal, tok, detail string) {
		t.Helper()
		if ref == nil || ref.token != tok || !strings.Contains(ref.detail, detail) {
			t.Fatalf("got %+v, want %s containing %q", ref, tok, detail)
		}
	}
	a5Sub("A5-T71/recipe-spellings", func(t *testing.T) {
		for _, p := range []string{"/a", "./a", "a/", "a/../b", ".", "..", "", "a\x00b", "a//b", "src/./new.go"} {
			ref := a3LexicalCheck([]a3PathTuple{op("m", "recipe-op", p)})
			want(t, ref, a3TokNonCanonicalPath, a3Quote(p))
		}
		want(t, a3LexicalCheck([]a3PathTuple{op("m", "recipe-op", "a\x00b")}), a3TokNonCanonicalPath, `"a\000b"`)
		ref := a3LexicalCheck([]a3PathTuple{op("m", "recipe-op", "a:b")})
		want(t, ref, a3TokPathAliasHazard, "platform-spelling")
	})
	a5Sub("A5-T72/first-sorted-bad-tuple-wins", func(t *testing.T) {
		dual := op("m", "recipe-op", ":\xffx")
		early := op("m", "patch", ":a")
		for _, order := range [][]a3PathTuple{{dual, early}, {early, dual}} {
			want(t, a3LexicalCheck(order), a3TokNonCanonicalPath, `m patch ":a"`)
		}
		want(t, a3LexicalCheck([]a3PathTuple{dual}), a3TokNonASCIIPath, `":\377x"`)
		for in, out := range map[string]string{"a b": `"a b"`, `a"b`: `"a\"b"`, `a\b`: `"a\\b"`, "a\tb": `"a\011b"`, "a\nb": `"a\012b"`, "a\x7fb": `"a\177b"`, "a\xffb": `"a\377b"`} {
			if got := a3Quote(in); got != out {
				t.Fatalf("a3Quote(%q) = %s, want %s", in, got, out)
			}
		}
	})
	a5Sub("A5-T83/dependency-collision", func(t *testing.T) {
		for _, pair := range [][2]a3PathTuple{
			{op("m", "recipe-op", "src/Util.go"), op("n", "recipe-op", "src/util.go")},
			{op("m", "recipe-op", "lib/a.go"), op("t", "recipe-op", "LIB/b.go")},
			{op("m", "recipe-op", "docs/Guide.md"), op("m", "recipe-op", "docs/guide.md")},
		} {
			lo, hi := pair[0], pair[1]
			if a3TupleLess(hi, lo) {
				lo, hi = hi, lo
			}
			ref := a3LexicalCheck([]a3PathTuple{pair[1], pair[0]})
			want(t, ref, a3TokPathAliasHazard, "dependency-collision: "+a3LexDetail(lo)+" in lexical; conflicts with "+hi.slug+" "+hi.kind+" "+a3Quote(hi.path))
		}
		if ref := a3LexicalCheck([]a3PathTuple{op("m", "patch", "src/a.go"), op("n", "recipe-op", "src/a.go")}); ref != nil {
			t.Fatalf("byte-equal duplicates refused: %+v", ref)
		}
	})
	a5Sub("A5-T85/platform-spellings", func(t *testing.T) {
		bad := []string{`a\b`, "a:b", "a.", "a ", "x~1", "PROGRA~1/y", "con.txt", "Aux.go", ".git", ".GIT/config", ".Git", "src/aux.go"}
		for _, d := range []string{"CON", "PRN", "AUX", "NUL", "CONIN$", "CONOUT$"} {
			bad = append(bad, d, "src/"+strings.ToLower(d)+" .go")
		}
		for i := 0; i <= 9; i++ {
			for _, p := range []string{"COM", "LPT"} {
				bad = append(bad, p+itoa(i), "src/"+strings.ToLower(p)+itoa(i)+" .go")
			}
		}
		if len(bad) != 12+2*26 {
			t.Fatalf("vector count %d", len(bad))
		}
		for _, p := range bad {
			want(t, a3LexicalCheck([]a3PathTuple{op("m", "recipe-op", p)}), a3TokPathAliasHazard, "platform-spelling: m recipe-op "+a3Quote(p))
		}
		for _, p := range []string{"com10", "console.go", "auxiliary.go", "a~b", "x~", ".gitignore"} {
			if ref := a3LexicalCheck([]a3PathTuple{op("m", "recipe-op", p)}); ref != nil {
				t.Fatalf("control %q refused: %+v", p, ref)
			}
		}
	})
	a5Sub("A5-T89/token-precedence", func(t *testing.T) {
		want(t, a3LexicalCheck([]a3PathTuple{op("m", "recipe-op", ":aux\xff")}), a3TokNonASCIIPath, `":aux\377"`)
		want(t, a3LexicalCheck([]a3PathTuple{op("m", "recipe-op", ":aux")}), a3TokNonCanonicalPath, `":aux"`)
		want(t, a3LexicalCheck([]a3PathTuple{op("m", "recipe-op", "aux")}), a3TokPathAliasHazard, "platform-spelling")
		// Across paths the D48 tuple order decides, not token severity.
		want(t, a3LexicalCheck([]a3PathTuple{op("b", "footprint", "\xff"), op("a", "recipe-op", "aux")}), a3TokPathAliasHazard, "a recipe-op")
	})
}
