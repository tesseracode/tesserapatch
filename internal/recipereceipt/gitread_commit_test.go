package recipereceipt

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// committedFixture builds a literal commit whose root tree is:
//
//	a/b.txt        100644 "hello"
//	a/x.sh         100755 "#!x"
//	link           120000 -> "a"
//	sub            160000 <some commit>
//	file.txt       100644 "f"
//	empty/         tree with one file (non-empty trees only)
func committedFixture(t *testing.T, format string) (dir, commit string, ents map[string]string) {
	t.Helper()
	dir = newRepo(t, format)
	inner := fileEnt(t, dir, "keep", "k")
	sub := literalBase(t, dir, inner)
	b := fileEnt(t, dir, "b.txt", "hello")
	x := rawEnt{"100755", "x.sh", blobT(t, dir, "#!x")}
	a := dirEnt(t, dir, "a", b, x)
	file := fileEnt(t, dir, "file.txt", "f")
	link := rawEnt{"120000", "link", blobT(t, dir, "a")}
	gl := rawEnt{"160000", "sub", sub}
	commit = literalBase(t, dir, a, file, link, gl)
	gitT(t, dir, "update-ref", "HEAD", commit)
	return dir, commit, map[string]string{"a": a.oid, "a/b.txt": b.oid, "a/x.sh": x.oid, "file.txt": file.oid}
}

func TestCommittedReaderLookup(t *testing.T) {
	for _, format := range []string{"sha1", "sha256"} {
		t.Run(format, func(t *testing.T) {
			dir, commit, ents := committedFixture(t, format)
			repo := openT(t, dir)
			head, err := repo.HeadCommit()
			if err != nil || head != commit {
				t.Fatalf("HeadCommit = %q, %v; want %s", head, err, commit)
			}
			budget := NewBudget()
			cr, err := repo.NewCommittedReader(commit, budget)
			if err != nil {
				t.Fatal(err)
			}
			got, err := cr.Lookup("a/b.txt", 16, true)
			if err != nil || got.Kind != EntryBlob || got.Mode != CommittedModeRegular || got.OID != ents["a/b.txt"] || string(got.Data) != "hello" {
				t.Fatalf("a/b.txt = %+v, %v", got, err)
			}
			got, err = cr.Lookup("a/x.sh", 16, false)
			if err != nil || got.Kind != EntryBlob || got.Mode != CommittedModeExecutable || got.Data != nil {
				t.Fatalf("a/x.sh = %+v, %v", got, err)
			}
			got, err = cr.Lookup("a", 0, true)
			if err != nil || got.Kind != EntryTree || got.OID != ents["a"] || strings.Join(got.Names, ",") != "b.txt,x.sh" {
				t.Fatalf("a = %+v, %v", got, err)
			}
			for _, absent := range []string{"missing", "a/missing", "a/missing/deeper"} {
				got, err = cr.Lookup(absent, 16, true)
				if err != nil || got.Kind != EntryAbsent {
					t.Fatalf("%s = %+v, %v; want absent", absent, got, err)
				}
			}
			// The budget charged the commit, the root tree, tree a and
			// one blob exactly once each; repeated lookups reuse trees.
			used := budget.Used()
			if _, err := cr.Lookup("a/b.txt", 16, false); err != nil || budget.Used() != used {
				t.Fatalf("repeat lookup charged %d -> %d (%v)", used, budget.Used(), err)
			}
		})
	}
}

func TestCommittedReaderRefusesNonAbsence(t *testing.T) {
	dir, commit, ents := committedFixture(t, "sha1")
	repo := openT(t, dir)
	cr, err := repo.NewCommittedReader(commit, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range []string{"link", "link/b.txt", "sub", "sub/keep", "file.txt/child"} {
		_, err := cr.Lookup(p, 16, true)
		wantExit(t, err, CodeProofUnsupported, ExitPolicy)
	}
	_, err = cr.Lookup("a/b.txt", 4, true)
	wantExit(t, err, CodeLimitExceeded, ExitPolicy)
	if got, err := cr.Lookup("a/b.txt", 5, true); err != nil || string(got.Data) != "hello" {
		t.Fatalf("cap-equal read = %+v, %v", got, err)
	}
	for _, bad := range []string{"", "a//b.txt", "./a", "a/../file.txt"} {
		_, err := cr.Lookup(bad, 16, true)
		wantExit(t, err, CodeUsage, ExitIO)
	}

	// A missing blob or tree object is never absence.
	removeObject(t, dir, ents["file.txt"])
	_, err = cr.Lookup("file.txt", 16, true)
	wantExit(t, err, CodeHistoryUnavailable, ExitPolicy)
	if got, err := cr.Lookup("file.txt", 16, false); err != nil || got.Kind != EntryBlob {
		t.Fatalf("unread entry of a missing blob = %+v, %v", got, err)
	}
	cr2, err := openT(t, dir).NewCommittedReader(commit, nil)
	if err != nil {
		t.Fatal(err)
	}
	removeObject(t, dir, ents["a"])
	_, err = cr2.Lookup("a/b.txt", 16, true)
	wantExit(t, err, CodeHistoryUnavailable, ExitPolicy)
}

func TestCommittedReaderBudgetSharedAtCapPlusOne(t *testing.T) {
	dir, commit, _ := committedFixture(t, "sha1")
	repo := openT(t, dir)
	budget := NewBudget()
	if err := budget.Charge(MaxTotalProofBytes - 2); err != nil {
		t.Fatal(err)
	}
	_, err := repo.NewCommittedReader(commit, budget)
	wantExit(t, err, CodeLimitExceeded, ExitPolicy)
}

func TestHeadCommitAndGitDirs(t *testing.T) {
	dir := newRepo(t, "sha1")
	repo := openT(t, dir)
	_, err := repo.HeadCommit()
	wantExit(t, err, CodeHistoryUnavailable, ExitPolicy)
	private, common, err := repo.GitDirs()
	if err != nil || !strings.HasSuffix(private, "/.git") || private != common {
		t.Fatalf("GitDirs = %q %q %v", private, common, err)
	}

	// HEAD naming a non-commit is history-unavailable.
	tree := treeT(t, dir, fileEnt(t, dir, "f", "x"))
	tag := gitIn(t, dir, []byte("object "+tree+"\ntype tree\ntag t\ntagger t <t@example.com> 0 +0000\n\nm\n"), "hash-object", "-t", "tag", "-w", "--stdin")
	gitT(t, dir, "symbolic-ref", "HEAD", "refs/heads/main")
	// Git refuses to point a branch at a non-commit; write the loose ref.
	if err := os.MkdirAll(filepath.Join(dir, ".git", "refs", "heads"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, ".git", "refs", "heads", "main"), []byte(tag+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	_, err = openT(t, dir).HeadCommit()
	wantExit(t, err, CodeHistoryUnavailable, ExitPolicy)

	c := commitTreeT(t, dir, tree)
	gitT(t, dir, "update-ref", "-d", "refs/heads/main")
	gitT(t, dir, "update-ref", "refs/heads/main", c)
	if head, err := openT(t, dir).HeadCommit(); err != nil || head != c {
		t.Fatalf("HeadCommit = %q, %v", head, err)
	}
	_, err = openT(t, dir).NewCommittedReader(tree, nil)
	wantExit(t, err, CodeHistoryUnavailable, ExitPolicy)
	_, err = openT(t, dir).NewCommittedReader("HEAD", nil)
	wantExit(t, err, CodeHistoryUnavailable, ExitIO)
}

func TestCheckBaseSpellingExported(t *testing.T) {
	dir := newRepo(t, "sha1")
	repo := openT(t, dir)
	wantCode(t, repo.CheckBaseSpelling(""), CodeBaseMissing)
	wantCode(t, repo.CheckBaseSpelling(strings.Repeat("A", 40)), CodeBaseInvalid)
	if err := repo.CheckBaseSpelling(strings.Repeat("a", 40)); err != nil {
		t.Fatal(err)
	}
}
