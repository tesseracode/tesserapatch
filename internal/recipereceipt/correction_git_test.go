package recipereceipt

import (
	"crypto/sha256"
	"encoding/hex"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"
	"time"
)

// repoImage hashes every file, link and directory under dir, the work
// tree and .git together, so a helper that writes anything is caught.
func repoImage(t *testing.T, dir string) string {
	t.Helper()
	var rows []string
	err := filepath.WalkDir(dir, func(p string, _ fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(dir, p)
		// Read current metadata, not Windows' cached directory listing.
		info, err := os.Lstat(p)
		if err != nil {
			return err
		}
		// mtime catches Git refreshing an existing object's timestamp,
		// a write that leaves every byte unchanged.
		row := rel + " " + info.Mode().String() + " " + info.ModTime().Format(time.RFC3339Nano)
		switch {
		case info.Mode().IsRegular():
			data, err := os.ReadFile(p)
			if err != nil {
				return err
			}
			sum := sha256.Sum256(data)
			row += " " + hex.EncodeToString(sum[:])
		case info.Mode()&fs.ModeSymlink != 0:
			target, err := os.Readlink(p)
			if err != nil {
				return err
			}
			row += " -> " + target
		}
		rows = append(rows, row)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	sort.Strings(rows)
	return strings.Join(rows, "\n")
}

type landingFixture struct {
	dir, base, landing, later string
	patch                     []byte
	paths                     []string
}

func newLandingFixture(t *testing.T, format string) landingFixture {
	t.Helper()
	dir := newRepo(t, format)
	writeT(t, dir, "a.txt", "one\ntwo\nthree\n", 0o644)
	writeT(t, dir, "keep.txt", "keep\n", 0o644)
	base := commitT(t, dir, "base")
	writeT(t, dir, "a.txt", "one\nTWO\nthree\n", 0o644)
	writeT(t, dir, "dir/new.txt", "new\n", 0o644)
	writeT(t, dir, "tool.sh", "#!/bin/sh\n", 0o755)
	landing := commitT(t, dir, "landing")
	writeT(t, dir, "a.txt", "one\nTWO\nTHREE\n", 0o644)
	writeT(t, dir, "keep.txt", "changed\n", 0o644)
	later := commitT(t, dir, "later")
	patch := gitT(t, dir, "diff", "--full-index", "--binary", "--no-ext-diff", "--no-textconv", base, landing) + "\n"
	return landingFixture{
		dir: dir, base: base, landing: landing, later: later,
		patch: []byte(patch),
		paths: []string{"a.txt", "dir/new.txt", "tool.sh"},
	}
}

func treeOf(t *testing.T, dir, commit string) string {
	t.Helper()
	return gitT(t, dir, "rev-parse", commit+"^{tree}")
}

func formats() []string { return []string{"sha1", "sha256"} }

func TestReadCommit(t *testing.T) {
	for _, format := range formats() {
		t.Run(format, func(t *testing.T) {
			f := newLandingFixture(t, format)
			repo := openT(t, f.dir)
			info, err := repo.ReadCommit(f.landing, NewBudget())
			if err != nil {
				t.Fatal(err)
			}
			want := CommitInfo{OID: f.landing, Tree: treeOf(t, f.dir, f.landing), Parents: []string{f.base}}
			if !reflect.DeepEqual(info, want) {
				t.Fatalf("got %+v, want %+v", info, want)
			}
			root, err := repo.ReadCommit(f.base, NewBudget())
			if err != nil || len(root.Parents) != 0 {
				t.Fatalf("root commit %+v %v", root, err)
			}
			gitT(t, f.dir, "checkout", "-q", "-b", "side", f.base)
			writeT(t, f.dir, "side.txt", "side\n", 0o644)
			side := commitT(t, f.dir, "side")
			gitT(t, f.dir, "merge", "-q", "--no-ff", "--no-edit", f.later)
			merge := gitT(t, f.dir, "rev-parse", "HEAD")
			m, err := repo.ReadCommit(merge, NewBudget())
			if err != nil || !reflect.DeepEqual(m.Parents, []string{side, f.later}) {
				t.Fatalf("merge %+v %v", m, err)
			}

			wantCode(t, second2(repo.ReadCommit(f.landing[:7], NewBudget())), CodeBaseInvalid)
			wantCode(t, second2(repo.ReadCommit(strings.ToUpper(f.landing), NewBudget())), CodeBaseInvalid)
			wantCode(t, second2(repo.ReadCommit(info.Tree, NewBudget())), CodeHistoryUnavailable)
			missing := strings.Repeat("e", len(f.landing))
			if _, err := repo.ReadCommit(missing, NewBudget()); err == nil {
				t.Fatal("missing commit read")
			}
		})
	}
}

func second2(_ CommitInfo, err error) error { return err }

func TestIsAncestor(t *testing.T) {
	f := newLandingFixture(t, "sha1")
	repo := openT(t, f.dir)
	for _, tc := range []struct {
		a, d string
		want bool
	}{
		{f.base, f.landing, true},
		{f.base, f.later, true},
		{f.landing, f.landing, true},
		{f.later, f.base, false},
	} {
		got, err := repo.IsAncestor(tc.a, tc.d)
		if err != nil || got != tc.want {
			t.Fatalf("IsAncestor(%s, %s) = %v %v, want %v", tc.a, tc.d, got, err, tc.want)
		}
	}
	if _, err := repo.IsAncestor(strings.Repeat("e", 40), f.later); err == nil {
		t.Fatal("unknown commit answered")
	}
}

func TestPatchIDStable(t *testing.T) {
	for _, format := range formats() {
		t.Run(format, func(t *testing.T) {
			f := newLandingFixture(t, format)
			repo := openT(t, f.dir)
			got, err := repo.PatchIDStable(f.patch)
			if err != nil {
				t.Fatal(err)
			}
			want := strings.Fields(gitIn(t, f.dir, f.patch, "patch-id", "--stable"))[0]
			if got != want || len(got) != len(f.landing) {
				t.Fatalf("patch-id %s, want %s", got, want)
			}
			// Context-only whitespace and hunk offsets do not change a
			// stable patch ID; content does.
			other := []byte(strings.Replace(string(f.patch), "+TWO", "+Two", 1))
			if id, err := repo.PatchIDStable(other); err != nil || id == got {
				t.Fatalf("changed patch id %s %v", id, err)
			}
			wantCode(t, second3(repo.PatchIDStable([]byte("not a patch\n"))), CodePatchUnparseable)
			wantCode(t, second3(repo.PatchIDStable(nil)), CodePatchUnparseable)
		})
	}
}

func second3(_ string, err error) error { return err }

func TestBlobSet(t *testing.T) {
	f := newLandingFixture(t, "sha1")
	repo := openT(t, f.dir)
	set, err := repo.BlobSet(f.base, f.landing, append([]string{"keep.txt", "absent"}, f.paths...))
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, c := range set {
		got = append(got, c.Path+" "+c.Status+" "+c.OldMode+" "+c.NewMode)
		if len(c.NewOID) != 40 || len(c.OldOID) != 40 {
			t.Fatalf("abbreviated OIDs %+v", c)
		}
	}
	want := []string{"a.txt M 100644 100644", "dir/new.txt A 000000 100644", "tool.sh A 000000 100755"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("blob set %q", got)
	}
	if set[0].NewOID != gitT(t, f.dir, "rev-parse", f.landing+":a.txt") || set[0].OldOID != gitT(t, f.dir, "rev-parse", f.base+":a.txt") {
		t.Fatalf("a.txt OIDs %+v", set[0])
	}
	d1, err := BlobSetDigest(set)
	if err != nil {
		t.Fatal(err)
	}
	if again, _ := BlobSetDigest(set); again != d1 || len(d1) != 64 {
		t.Fatalf("digest %s %s", d1, again)
	}
	other, err := repo.BlobSet(f.base, f.later, f.paths)
	if err != nil {
		t.Fatal(err)
	}
	if d2, _ := BlobSetDigest(other); d2 == d1 {
		t.Fatal("different blob sets share a digest")
	}
	if empty, err := repo.BlobSet(f.landing, f.landing, f.paths); err != nil || len(empty) != 0 {
		t.Fatalf("self diff %+v %v", empty, err)
	}
}

// TestBlobSetDigestCanonicalOrder freezes the blob-set digest (OL-D116):
// rows are ordered by ascending canonical element bytes (A3 set order),
// not by raw path, so paths whose raw and canonical orders differ ("a"
// sorts before "a b" by path, after it by encoded row) hash identically
// in either input order and to these frozen values.
func TestBlobSetDigestCanonicalOrder(t *testing.T) {
	row := func(p string) BlobChange {
		return BlobChange{Path: p, Status: "A", OldMode: "000000", OldOID: strings.Repeat("0", 40), NewMode: "100644", NewOID: strings.Repeat("1", 40)}
	}
	for _, v := range []struct{ a, b, want string }{
		{"a", "a b", "843f66fa0aaf7e85dbf7863cd15a19f5e430b9f260fdf4b5901829d0c196cee0"},
		{"a.b", "a&b", "17828f8ba3e45dc61e5b903ea00228f292f24b2ca14ea90b2bca27bd1e55b727"},
		{"x", "x!", "f08a2ad622db13831004a8dde72240b3d5b5a1fab489b67568e3731335548fea"},
		{"src/a", `src/a"q`, "695d1a431a9fad6b5b19cef1e81b305912e1d66141d88281bd3d1f1a6c50ea0c"},
	} {
		for _, set := range [][]BlobChange{{row(v.a), row(v.b)}, {row(v.b), row(v.a)}} {
			got, err := BlobSetDigest(set)
			if err != nil {
				t.Fatal(err)
			}
			if got != v.want {
				t.Errorf("%q,%q: digest %s, want %s", set[0].Path, set[1].Path, got, v.want)
			}
		}
	}
}

func scratchTempDir(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("TMPDIR", dir)
	t.Setenv("TMP", dir)
	t.Setenv("TEMP", dir)
	return dir
}

func wantAlternateRefusal(t *testing.T, err error) {
	t.Helper()
	r := wantCode(t, err, CodeWorkspaceUnsafe)
	if r.Exit != ExitPolicy || !strings.HasPrefix(r.Detail, "object directory path ") || !strings.HasSuffix(r.Detail, " cannot be named as an alternate") {
		t.Fatalf("want object alternate refusal, got %+v", r)
	}
}

// Exercise the same refusal as a drive-letter path on Unix hosts too.
func TestCorrectionAlternateSeparator(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "repo;other")
	if err := os.Mkdir(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	gitT(t, dir, "init", "-q")
	repo := openT(t, dir)
	scratch := scratchTempDir(t)
	before := repoImage(t, dir)
	got, err := repo.CheckLandingPatch(nil, nil, "", "", NewBudget())
	wantAlternateRefusal(t, err)
	present, detail, err := repo.PatchPresentAt(nil, "")
	wantAlternateRefusal(t, err)
	if got != (LandingPatchCheck{}) || present || detail != "" {
		t.Fatalf("unexpected proof: %+v, %v %q", got, present, detail)
	}
	if repoImage(t, dir) != before {
		t.Fatal("alternate refusal changed repository")
	}
	if left, err := os.ReadDir(scratch); err != nil || len(left) != 0 {
		t.Fatalf("refused scratch: %v, %v", left, err)
	}
}

func TestCheckLandingPatch(t *testing.T) {
	for _, format := range formats() {
		t.Run(format, func(t *testing.T) {
			f := newLandingFixture(t, format)
			repo := openT(t, f.dir)
			scratchParent := scratchTempDir(t)
			before := repoImage(t, f.dir)

			baseTree, landingTree, laterTree := treeOf(t, f.dir, f.base), treeOf(t, f.dir, f.landing), treeOf(t, f.dir, f.later)
			// A drive colon cannot be used in the scratch alternate list.
			drive := strings.HasSuffix(filepath.VolumeName(f.dir), ":")
			cases := []struct {
				name                        string
				parent, landing             string
				forward, reverse, postimage bool
			}{
				{"exact landing", baseTree, landingTree, true, true, true},
				{"landing drifted on a patch path", baseTree, laterTree, true, false, false},
				{"parent already patched", landingTree, landingTree, false, true, false},
			}
			for _, tc := range cases {
				got, err := repo.CheckLandingPatch(f.patch, f.paths, tc.parent, tc.landing, NewBudget())
				if drive {
					wantAlternateRefusal(t, err)
					if got != (LandingPatchCheck{}) {
						t.Fatalf("%s: refused proof returned %+v", tc.name, got)
					}
					continue
				}
				if err != nil {
					t.Fatalf("%s: %v", tc.name, err)
				}
				if got.Forward != tc.forward || got.Reverse != tc.reverse || got.Postimage != tc.postimage {
					t.Fatalf("%s: %+v", tc.name, got)
				}
				if (got.Detail == "") != (tc.forward && tc.reverse && tc.postimage) {
					t.Fatalf("%s: detail %q", tc.name, got.Detail)
				}
			}

			if after := repoImage(t, f.dir); after != before {
				t.Fatal("CheckLandingPatch wrote to the repository")
			}
			if drive {
				if left, err := os.ReadDir(scratchParent); err != nil || len(left) != 0 {
					t.Fatalf("refused scratch: %v, %v", left, err)
				}
				return
			}

			// A landing equal on the patch paths but different elsewhere
			// still proves the postimage: only patch paths are compared.
			gitT(t, f.dir, "checkout", "-q", "-b", "elsewhere", f.landing)
			writeT(t, f.dir, "keep.txt", "unrelated\n", 0o644)
			elsewhere := commitT(t, f.dir, "elsewhere")
			before = repoImage(t, f.dir)
			got, err := repo.CheckLandingPatch(f.patch, f.paths, baseTree, treeOf(t, f.dir, elsewhere), NewBudget())
			if err != nil || !got.Forward || !got.Reverse || !got.Postimage {
				t.Fatalf("unrelated drift: %+v %v", got, err)
			}

			if _, err := repo.CheckLandingPatch([]byte("garbage\n"), f.paths, baseTree, landingTree, NewBudget()); err != nil {
				t.Fatalf("unparseable patch should report, not fail: %v", err)
			}
			if _, err := repo.CheckLandingPatch(f.patch, f.paths, strings.Repeat("e", len(baseTree)), landingTree, NewBudget()); err == nil {
				t.Fatal("missing parent tree accepted")
			}

			if after := repoImage(t, f.dir); after != before {
				t.Fatal("CheckLandingPatch wrote to the repository")
			}
			if left, err := os.ReadDir(scratchParent); err != nil || len(left) != 0 {
				t.Fatalf("scratch not removed: %v, %v", left, err)
			}
		})
	}
}

func TestCheckLandingPatchRefusesScratchInsideRepo(t *testing.T) {
	f := newLandingFixture(t, "sha1")
	repo := openT(t, f.dir)
	inside := filepath.Join(f.dir, "tmp-inside")
	if err := os.Mkdir(inside, 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("TMPDIR", inside)
	_, err := repo.CheckLandingPatch(f.patch, f.paths, treeOf(t, f.dir, f.base), treeOf(t, f.dir, f.landing), NewBudget())
	wantCode(t, err, CodeWorkspaceUnsafe)
	if left, _ := os.ReadDir(inside); len(left) != 0 {
		t.Fatalf("refused scratch left %v", left)
	}
}
