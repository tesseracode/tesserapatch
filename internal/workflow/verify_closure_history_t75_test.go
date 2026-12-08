package workflow

// A5-T75: shared D18 keeps its non-literal pathspecs. M (provider) has
// two exact attestations over the literal glob-named path `f*.txt`; a
// twin `foo.txt` matches that pathspec. A3 never widens or narrows the
// shared identity: it only consumes the released duplicate-equivalence
// answer. The literal reference (`:(literal)`) is computed in the test
// only. A backslash spelling `f\*.txt` refuses `path-alias-hazard`
// (`platform-spelling`) before A3 relies on anything D18 computed.
// The fixture checks the glob-named file out, so each leaf first probes
// whether the filesystem can name it (A5-T93): optional only where it
// cannot (Windows), never by GOOS (A5-T94), as A5-T69 does.

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tesseracode/tesserapatch/internal/gitutil"
)

const (
	a5T75Glob = "f*.txt"
	a5T75Twin = "foo.txt"
)

type a5T75Case struct {
	// secondPre is f*.txt's preimage before the second attestation.
	secondPre string
	// firstTwin / secondTwin are foo.txt's bodies written by each
	// attestation commit ("" leaves foo.txt untouched).
	firstTwin, secondTwin string
	// twinPre is foo.txt's body restored between the attestations.
	twinPre string
}

type a5T75Repo struct {
	root, l1, l2, iLanding string
}

// newA5T75Repo builds S (glob=X0, twin=a), provider's first attestation
// L1, an unrecorded restore, provider's second attestation L2 with the
// identical trailer block, then upgrade (P -> U on the glob path) and
// client.
func newA5T75Repo(t *testing.T, glob string, c a5T75Case) a5T75Repo {
	t.Helper()
	return newA5T75RepoWith(t, glob, c, nil)
}

// newA5T75RepoWith runs preconfig on the fresh repository before any
// product file is written (A5-T62 stores NFD tree entries this way).
func newA5T75RepoWith(t *testing.T, glob string, c a5T75Case, preconfig func(root string)) a5T75Repo {
	t.Helper()
	f := newA5OverlapFixture(t)
	if preconfig != nil {
		preconfig(f.root)
	}
	mustWriteFile(t, filepath.Join(f.root, glob), a5Body("X0"))
	mustWriteFile(t, filepath.Join(f.root, a5T75Twin), a5Body("twin-a"))
	mustWriteFile(t, filepath.Join(f.root, a5Client), a5Body(""))
	mustGit(t, f.root, "add", "-A")
	mustGit(t, f.root, "commit", "-q", "-m", "product seed")
	s := gitHeadOf(t, f.root)

	f.feature("provider")
	mustWriteFile(t, filepath.Join(f.root, glob), a5Body("PROVIDER"))
	patch, err := gitutil.CapturePatchScoped(f.root, []string{":(literal)" + glob})
	if err != nil {
		t.Fatalf("capture: %v", err)
	}
	if paths, perr := gitutil.FilesInPatchStrict(patch); perr != nil || len(paths) != 1 || paths[0] != glob {
		t.Fatalf("fixture: provider patch paths %v (%v), want only %q", paths, perr, glob)
	}
	if err := f.s.WriteArtifact("provider", "post-apply.patch", patch); err != nil {
		t.Fatal(err)
	}
	if err := f.s.WriteArtifact("provider", "apply-recipe.json", mustJSON(t, ApplyRecipe{Feature: "provider", Operations: []RecipeOperation{{Type: "write-file", Path: glob, Content: a5Body("PROVIDER")}}})); err != nil {
		t.Fatal(err)
	}
	st, err := f.s.LoadFeatureStatus("provider")
	if err != nil {
		t.Fatal(err)
	}
	st.Apply.BaseCommit = s
	st.Apply.HasPatch = true
	if err := f.s.SaveFeatureStatus(st); err != nil {
		t.Fatal(err)
	}
	block := trailerBlockFor(t, f.s, f.root, "provider")
	if c.firstTwin != "" {
		mustWriteFile(t, filepath.Join(f.root, a5T75Twin), c.firstTwin)
	}
	mustGit(t, f.root, "add", "-A")
	mustGit(t, f.root, "commit", "-q", "-m", "feat: land provider", "-m", block)
	l1 := gitHeadOf(t, f.root)

	mustWriteFile(t, filepath.Join(f.root, glob), c.secondPre)
	mustWriteFile(t, filepath.Join(f.root, a5T75Twin), c.twinPre)
	mustGit(t, f.root, "add", "-A")
	mustGit(t, f.root, "commit", "-q", "-m", "unrecorded restore before the re-landing")

	mustWriteFile(t, filepath.Join(f.root, glob), a5Body("PROVIDER"))
	if c.secondTwin != "" {
		mustWriteFile(t, filepath.Join(f.root, a5T75Twin), c.secondTwin)
	}
	mustGit(t, f.root, "add", "-A")
	mustGit(t, f.root, "commit", "-q", "-m", "feat: land provider", "-m", block)
	l2 := gitHeadOf(t, f.root)

	f.feature("upgrade", "provider")
	i := a5LandAtBase(f, "upgrade", s, glob, a5Body("UPGRADE"))
	f.feature("client", "provider")
	a5LandAtBase(f, "client", s, a5Client, a5Body("CLIENT"))
	return a5T75Repo{root: f.root, l1: l1, l2: l2, iLanding: i}
}

func a5T75Identity(t *testing.T, root, commit, spec string) string {
	t.Helper()
	id, err := gitutil.NormalizedChangeIdentity(root, commit, []string{spec})
	if err != nil {
		t.Fatalf("identity %s %s: %v", commit, spec, err)
	}
	return id
}

func a5T75RequireNotExplained(t *testing.T, r *VerifyReport) {
	t.Helper()
	// Released D18 answers "not duplicate-equivalent" (ambiguous evidence),
	// so the parent fails its released evidence check before D46 fires.
	if r.ExitCode != 2 || r.FailedAt != FailedAtParentEvidence || r.ParentSlug != "provider" || len(r.ClosureExplanations) != 0 {
		t.Fatalf("want a refusal without closure explanations, got exit=%d failed_at=%q closure=%+v", r.ExitCode, r.FailedAt, r.ClosureExplanations)
	}
	if _, ok := advisoryByCode(r, AdvisoryExplainedByRecordedLandings); ok {
		t.Fatalf("a refused run carries %s", AdvisoryExplainedByRecordedLandings)
	}
	t.Logf("refused: exit=%d failed_at=%s parent=%s", r.ExitCode, r.FailedAt, r.ParentSlug)
}

// a5T75RequireName gates one A5-T75 leaf on the filesystem's ability to
// name the fixture's checked-out glob path (A5-T93 probe).
func a5T75RequireName(t *testing.T, leaf, name string) {
	t.Helper()
	werr := os.WriteFile(filepath.Join(t.TempDir(), name), nil, 0o644)
	probe := "create a file named " + name
	if werr != nil {
		probe += ": " + werr.Error()
	}
	a5Capability(t, a5Leaf{path: "A5-T75/" + leaf, optional: true, requiredOn: []string{"darwin", "linux"}}, werr == nil, probe)
}

func TestA5T75D18LiteralGlobPath(t *testing.T) {
	x0 := a5Body("X0")
	t.Run("A5-T75/both-paths-selected-by-shared-d18", func(t *testing.T) {
		a5T75RequireName(t, "both-paths-selected-by-shared-d18", a5T75Glob)
		repo := newA5T75Repo(t, a5T75Glob, a5T75Case{secondPre: x0, firstTwin: a5Body("twin-b"), secondTwin: a5Body("twin-c"), twinPre: a5Body("twin-a")})
		// The shared (non-literal) D18 pathspec widens to the twin; the
		// literal reference does not.
		if a5T75Identity(t, repo.root, repo.l1, a5T75Glob) == a5T75Identity(t, repo.root, repo.l1, ":(literal)"+a5T75Glob) {
			t.Fatalf("shared D18 did not select %s alongside %s", a5T75Twin, a5T75Glob)
		}
		if a5T75Identity(t, repo.root, repo.l1, ":(literal)"+a5T75Glob) == a5T75Identity(t, repo.root, repo.l1, ":(literal)"+a5T75Twin) {
			t.Fatalf("fixture: literal references coincide")
		}
	})
	t.Run("A5-T75/a-distinct-literal-preimages-stay-unequal", func(t *testing.T) {
		a5T75RequireName(t, "a-distinct-literal-preimages-stay-unequal", a5T75Glob)
		repo := newA5T75Repo(t, a5T75Glob, a5T75Case{secondPre: a5Body("X1"), twinPre: a5Body("twin-a")})
		if a5T75Identity(t, repo.root, repo.l1, a5T75Glob) == a5T75Identity(t, repo.root, repo.l2, a5T75Glob) {
			t.Fatalf("D18 equal for distinct literal preimages")
		}
		a5T75RequireNotExplained(t, a5T61Verify(t, repo.root))
	})
	t.Run("A5-T75/b-extra-entries-differ-widened-unequal", func(t *testing.T) {
		a5T75RequireName(t, "b-extra-entries-differ-widened-unequal", a5T75Glob)
		repo := newA5T75Repo(t, a5T75Glob, a5T75Case{secondPre: x0, firstTwin: a5Body("twin-b"), secondTwin: a5Body("twin-c"), twinPre: a5Body("twin-a")})
		lit := ":(literal)" + a5T75Glob
		if a5T75Identity(t, repo.root, repo.l1, lit) != a5T75Identity(t, repo.root, repo.l2, lit) {
			t.Fatalf("fixture: the literal reference must be equal in (b)")
		}
		if a5T75Identity(t, repo.root, repo.l1, a5T75Glob) == a5T75Identity(t, repo.root, repo.l2, a5T75Glob) {
			t.Fatalf("widened D18 equal although the extra changes differ")
		}
		a5T75RequireNotExplained(t, a5T61Verify(t, repo.root))
	})
	t.Run("A5-T75/c-truly-equal-including-extras-eligible", func(t *testing.T) {
		a5T75RequireName(t, "c-truly-equal-including-extras-eligible", a5T75Glob)
		repo := newA5T75Repo(t, a5T75Glob, a5T75Case{secondPre: x0, firstTwin: a5Body("twin-b"), secondTwin: a5Body("twin-b"), twinPre: a5Body("twin-a")})
		if a5T75Identity(t, repo.root, repo.l1, a5T75Glob) != a5T75Identity(t, repo.root, repo.l2, a5T75Glob) {
			t.Fatalf("fixture: D18 must be equal in (c)")
		}
		r := a5T61Verify(t, repo.root)
		a5RequireExplained(t, r, "provider", 1, "upgrade@"+repo.iLanding)
	})
	t.Run("A5-T75/v10-reads-literal-glob-blob-not-twin", func(t *testing.T) {
		a5T75RequireName(t, "v10-reads-literal-glob-blob-not-twin", a5T75Glob)
		repo := newA5T75Repo(t, a5T75Glob, a5T75Case{secondPre: x0, twinPre: a5Body("twin-a")})
		tree := mustGit(t, repo.root, "rev-parse", repo.l2+"^{tree}")
		body, ok, _, err := gitutil.BlobAtTree(repo.root, tree, a5T75Glob)
		if err != nil || !ok || string(body) != a5Body("PROVIDER") {
			t.Fatalf("V10 BlobAtTree(%s) = %q ok=%v err=%v", a5T75Glob, body, ok, err)
		}
	})
	t.Run("A5-T75/backslash-spelling-refuses-platform-spelling", func(t *testing.T) {
		a5T75RequireName(t, "backslash-spelling-refuses-platform-spelling", `f\*.txt`)
		repo := newA5T75Repo(t, `f\*.txt`, a5T75Case{secondPre: x0, twinPre: a5Body("twin-a")})
		r := a5T61Verify(t, repo.root)
		a5RequireRefused(t, r, "provider", a3TokPathAliasHazard)
		if v7 := checkByID(t, r, CheckRecipeReplayClean); !strings.Contains(v7.Remediation, "platform-spelling") {
			t.Fatalf("V7 remediation lacks platform-spelling:\n%s", v7.Remediation)
		}
	})
}
