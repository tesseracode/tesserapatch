package workflow

// A5-T61: paired shallow/deeper local fixture. All of M's L..A is
// available in both; X (upgrade) has one matching visible landing in
// shallow history and a second matching attestation below the shallow
// boundary that only the deeper repository reveals. The shallow proof
// passes with the shallow disclosure; the deeper proof refuses
// `explaining-evidence` at X's matching-count prefilter. This is local
// evidence semantics: no global uniqueness claim, no blanket shallow
// refusal.
//
// The matching-count prefilter compares Tpatch-Base-Commit textually,
// so every feature here records the product-seed commit S as its base.
// S is never rewritten, which lets the copy of X's block sit below L.

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tesseracode/tesserapatch/internal/gitutil"
	"github.com/tesseracode/tesserapatch/internal/store"
)

// a5LandAtBase is overlapFixture.landFiles with an explicit recorded base.
func a5LandAtBase(f *overlapFixture, slug, base string, pathBodies ...string) string {
	f.t.Helper()
	var paths []string
	var ops []RecipeOperation
	for i := 0; i+1 < len(pathBodies); i += 2 {
		mustWriteFile(f.t, filepath.Join(f.root, pathBodies[i]), pathBodies[i+1])
		paths = append(paths, pathBodies[i])
		ops = append(ops, RecipeOperation{Type: "write-file", Path: pathBodies[i], Content: pathBodies[i+1]})
	}
	var specs []string
	for _, p := range paths {
		specs = append(specs, ":(literal)"+p)
	}
	patch, err := gitutil.CapturePatchScoped(f.root, specs)
	if err != nil || strings.TrimSpace(patch) == "" {
		f.t.Fatalf("capture %s: %v", slug, err)
	}
	if err := f.s.WriteArtifact(slug, "post-apply.patch", patch); err != nil {
		f.t.Fatal(err)
	}
	if err := f.s.WriteArtifact(slug, "apply-recipe.json", mustJSON(f.t, ApplyRecipe{Feature: slug, Operations: ops})); err != nil {
		f.t.Fatal(err)
	}
	st, err := f.s.LoadFeatureStatus(slug)
	if err != nil {
		f.t.Fatal(err)
	}
	st.Apply.BaseCommit = base
	st.Apply.HasPatch = true
	if err := f.s.SaveFeatureStatus(st); err != nil {
		f.t.Fatal(err)
	}
	if _, err := AppendPatchGenerationForFeature(f.s, slug, PatchGenerationInput{
		Kind: store.PatchGenerationKindRecord, Patch: patch, AuditPatch: "artifacts/post-apply.patch",
		BaseCommit: base, Reason: "overlap fixture",
		Upper:   store.GenerationUpper{Kind: "working-tree", Ref: "working-tree"},
		Capture: store.GenerationCapture{Mode: "working-tree-all", Pathspecs: []string{}, ClaimIDs: []string{}},
	}); err != nil {
		f.t.Fatalf("generation %s: %v", slug, err)
	}
	block := trailerBlockFor(f.t, f.s, f.root, slug)
	mustGit(f.t, f.root, "add", "-A")
	mustGit(f.t, f.root, "commit", "-q", "-m", "feat: land "+slug, "-m", block)
	return gitHeadOf(f.t, f.root)
}

// a5CommitTree creates a commit with the given tree, parent and message.
func a5CommitTree(t *testing.T, root, tree, parent, msg string) string {
	t.Helper()
	mf := filepath.Join(t.TempDir(), "msg")
	if err := os.WriteFile(mf, []byte(msg), 0o644); err != nil {
		t.Fatal(err)
	}
	return mustGit(t, root, "commit-tree", tree, "-p", parent, "-F", mf)
}

type a5T61Repo struct {
	root, pLanding, iLanding string
}

// newA5T61Repo builds S, then (optionally) X's duplicate attestation D0
// and an empty spacer S2 below L, then L (provider), I (upgrade) and F
// (client), all with recorded base S.
func newA5T61Repo(t *testing.T, withDuplicate bool) a5T61Repo {
	t.Helper()
	f := newA5OverlapFixture(t)
	for _, p := range []string{a5Provider, a5SDK, a5Client} {
		mustWriteFile(t, filepath.Join(f.root, p), a5Body(""))
	}
	mustGit(t, f.root, "add", "-A")
	mustGit(t, f.root, "commit", "-q", "-m", "product seed")
	s := gitHeadOf(t, f.root)
	f.feature("provider")
	a5LandAtBase(f, "provider", s, a5Provider, a5Body("PROVIDER"))
	f.feature("upgrade", "provider")
	a5LandAtBase(f, "upgrade", s, a5Provider, a5Body("UPGRADE"), a5SDK, a5Body("SDK-UPGRADE"))
	upgradeBlock := a5HeadMessageBlock(t, f.root)
	f.feature("client", "provider")
	a5LandAtBase(f, "client", s, a5Client, a5Body("CLIENT"))

	// Rebuild S..HEAD with identical trees and messages, inserting D0 and
	// S2 directly above S when requested.
	var olds []string
	for _, l := range strings.Split(mustGit(t, f.root, "rev-list", "--reverse", "--first-parent", s+"..HEAD"), "\n") {
		if l = strings.TrimSpace(l); l != "" {
			olds = append(olds, l)
		}
	}
	if len(olds) != 3 {
		t.Fatalf("fixture: want 3 landings above S, got %v", olds)
	}
	sTree := mustGit(t, f.root, "rev-parse", s+"^{tree}")
	prev := s
	if withDuplicate {
		prev = a5CommitTree(t, f.root, sTree, prev, "chore: copied upgrade attestation\n\n"+upgradeBlock+"\n")
		prev = a5CommitTree(t, f.root, sTree, prev, "chore: spacer\n")
	}
	var news []string
	for _, c := range olds {
		msg := mustGit(t, f.root, "log", "-1", "--format=%B", c)
		prev = a5CommitTree(t, f.root, mustGit(t, f.root, "rev-parse", c+"^{tree}"), prev, msg+"\n")
		news = append(news, prev)
	}
	branch := mustGit(t, f.root, "symbolic-ref", "HEAD")
	mustGit(t, f.root, "update-ref", branch, prev)
	if st := mustGit(t, f.root, "status", "--porcelain"); st != "" {
		t.Fatalf("fixture: rebuilt tip tree differs from the worktree:\n%s", st)
	}
	return a5T61Repo{root: f.root, pLanding: news[0], iLanding: news[1]}
}

func a5T61Verify(t *testing.T, root string) *VerifyReport {
	t.Helper()
	s, err := store.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	r, err := RunVerify(s, "client", VerifyOptions{NoWrite: true})
	if r == nil {
		t.Fatalf("nil report: %v", err)
	}
	return r
}

func a5T61Shallow(t *testing.T, repo a5T61Repo) string {
	t.Helper()
	// Boundary at L^ (the spacer): L..A and L's parent visible, D0 below.
	depth := a5RevCount(t, repo.root, repo.pLanding+"^..HEAD") + 1
	clone := filepath.Join(a5CanonicalDir(t), "shallow")
	mustGit(t, repo.root, "clone", "-q", "--no-local", "--depth", itoa(depth), "file://"+filepath.ToSlash(repo.root), clone)
	if mustGit(t, clone, "rev-parse", "--is-shallow-repository") != "true" {
		t.Fatalf("fixture: clone is not shallow")
	}
	return clone
}

func a5T61RequireShallowPass(t *testing.T, r *VerifyReport, iLanding string) {
	t.Helper()
	a5RequireExplained(t, r, "provider", 1, "upgrade@"+iLanding)
	if r.Repository == nil || !r.Repository.Shallow {
		t.Fatalf("repository.shallow not true: %+v", r.Repository)
	}
	a, _ := advisoryByCode(r, AdvisoryExplainedByRecordedLandings)
	if !strings.Contains(a.Message, "this repository is a shallow clone") {
		t.Fatalf("R28 lacks the shallow disclosure: %s", a.Message)
	}
}

func TestA5T61ShallowDeeperPairedFixture(t *testing.T) {
	t.Run("A5-T61/control-deep-without-duplicate-explains", func(t *testing.T) {
		repo := newA5T61Repo(t, false)
		a5RequireExplained(t, a5T61Verify(t, repo.root), "provider", 1, "upgrade@"+repo.iLanding)
	})
	t.Run("A5-T61/shallow-one-visible-landing-explains", func(t *testing.T) {
		repo := newA5T61Repo(t, true)
		clone := a5T61Shallow(t, repo)
		if strings.Contains(mustGit(t, clone, "log", "--format=%s", "HEAD"), "copied upgrade attestation") {
			t.Fatalf("fixture: the duplicate attestation is visible in the shallow clone")
		}
		a5T61RequireShallowPass(t, a5T61Verify(t, clone), repo.iLanding)
	})
	t.Run("A5-T61/deeper-reveals-second-landing-refuses", func(t *testing.T) {
		repo := newA5T61Repo(t, true)
		r := a5T61Verify(t, repo.root)
		a5RequireRefusedNaming(t, r, "provider", a3TokExplainingEvidence, "2 matching attestations")
		if r.Repository != nil && r.Repository.Shallow {
			t.Fatalf("deep repository reported shallow")
		}
	})
	t.Run("A5-T61/deepened-clone-refuses", func(t *testing.T) {
		repo := newA5T61Repo(t, true)
		clone := a5T61Shallow(t, repo)
		a5T61RequireShallowPass(t, a5T61Verify(t, clone), repo.iLanding)
		mustGit(t, clone, "fetch", "-q", "--unshallow")
		r := a5T61Verify(t, clone)
		a5RequireRefusedNaming(t, r, "provider", a3TokExplainingEvidence, "2 matching attestations")
	})
}
