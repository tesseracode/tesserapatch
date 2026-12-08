package workflow

// A5-T62 / A5-T69 full-fixture arms. M (provider) carries two exact
// attestations that change DIFFERENT preimages to the same postimage;
// the newest L is clean and one recorded X (upgrade) touches the path
// after L, so A3 would otherwise explain. Legacy D18 may return equal
// (lossy) identities for the two attestations: an NFD path under
// core.precomposeUnicode=true on macOS (T62), and the pathspec-magic
// spellings `:cfg` / `:(literal)f`, which select other paths (T69). D46
// refuses `non-ascii-path` / `non-canonical-path` without accepting that
// equality. Where D18 is not lossy (T62 off macOS), the released
// `parent-evidence-integrity` failure stands; neither path explains.
// Branches follow runtime probes, never GOOS (A5-T94): the lossy
// identity answer itself, and whether the filesystem can name a file
// with the row's spelling (optional only where it cannot; Windows).
// Controls: ASCII/plain paths with truly equivalent landings explain.
//
// Shared D18 is unchanged: the tests only observe its answer.

import (
	"os"
	"path/filepath"
	"testing"
)

func a5T6xRequireAdmissionRefusal(t *testing.T, r *VerifyReport, token string) {
	t.Helper()
	a5RequireRefused(t, r, "provider", token)
}

func TestA5T62T69LossyD18FullFixture(t *testing.T) {
	x0, x1 := a5Body("X0"), a5Body("X1")
	distinct := a5T75Case{secondPre: x1, twinPre: a5Body("twin-a")}
	equal := a5T75Case{secondPre: x0, twinPre: a5Body("twin-a")}

	t.Run("A5-T62/nfd-two-attestations-refuses-non-ascii-path", func(t *testing.T) {
		nfd := "d/cafe\u0301.txt"
		repo := newA5T75RepoWith(t, nfd, distinct, func(root string) {
			// NFD tree entries, as a history imported from Linux has.
			mustGit(t, root, "config", "core.precomposeUnicode", "false")
		})
		mustGit(t, repo.root, "config", "core.precomposeUnicode", "true")
		lossy := a5T75Identity(t, repo.root, repo.l1, nfd) == a5T75Identity(t, repo.root, repo.l2, nfd)
		r := a5T61Verify(t, repo.root)
		if lossy {
			// The false equality admits M to D46, which refuses.
			a5T6xRequireAdmissionRefusal(t, r, a3TokNonASCIIPath)
			return
		}
		t.Logf("probe: D18 is byte-exact here (no precomposition), so the released evidence check refuses first")
		if r.ExitCode != 2 || r.FailedAt != FailedAtParentEvidence || len(r.ClosureExplanations) != 0 {
			t.Fatalf("want released parent-evidence-integrity, got exit=%d failed_at=%q closure=%+v", r.ExitCode, r.FailedAt, r.ClosureExplanations)
		}
	})
	t.Run("A5-T62/ascii-equivalent-control-explains", func(t *testing.T) {
		repo := newA5T75Repo(t, "cfg/cafe.txt", equal)
		a5RequireExplained(t, a5T61Verify(t, repo.root), "provider", 1, "upgrade@"+repo.iLanding)
	})
	t.Run("A5-T62/target-identity-path-non-ascii-outside-F", func(t *testing.T) {
		fx := newA5Fixture(t)
		fx.upgrade()
		fx.feature("client", "provider")
		fx.landFiles("client", true, a5Client, a5Body("CLIENT"), "t/\u00e9-outside-F.txt", "outside\n")
		a5T6xRequireAdmissionRefusal(t, fx.verify("client"), a3TokNonASCIIPath)
	})
	for _, spec := range []struct{ leaf, path string }{
		{"colon-cfg", ":cfg"},
		{"literal-magic-f", ":(literal)f"},
	} {
		t.Run("A5-T69/"+spec.leaf+"-refuses-non-canonical-path", func(t *testing.T) {
			werr := os.WriteFile(filepath.Join(t.TempDir(), spec.path), nil, 0o644)
			probe := "create a file named " + spec.path
			if werr != nil {
				probe += ": " + werr.Error()
			}
			a5Capability(t, a5Leaf{path: "A5-T69/" + spec.leaf, optional: true, requiredOn: []string{"darwin", "linux"}}, werr == nil, probe)
			repo := newA5T75Repo(t, spec.path, distinct)
			// Legacy D18 reads the spelling as pathspec magic and selects
			// another path: equal (empty) identities for distinct changes.
			if a5T75Identity(t, repo.root, repo.l1, spec.path) != a5T75Identity(t, repo.root, repo.l2, spec.path) {
				t.Fatalf("fixture: legacy D18 did not return equal identities for %q", spec.path)
			}
			a5T6xRequireAdmissionRefusal(t, a5T61Verify(t, repo.root), a3TokNonCanonicalPath)
		})
	}
	t.Run("A5-T69/plain-cfg-control-explains", func(t *testing.T) {
		repo := newA5T75Repo(t, "cfg", equal)
		r := a5T61Verify(t, repo.root)
		a5RequireExplained(t, r, "provider", 1, "upgrade@"+repo.iLanding)
	})
}
