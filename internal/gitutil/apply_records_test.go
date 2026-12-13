package gitutil

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestApplyRecordPathsNamesEveryRecordGitReads(t *testing.T) {
	traditional := "--- a/hidden.txt\n+++ b/hidden.txt\n@@ -1 +1 @@\n-before\n+after\n"
	added := "diff --git a/added.txt b/added.txt\nnew file mode 100644\n--- /dev/null\n+++ b/added.txt\n@@ -0,0 +1 @@\n+added\n"
	renamed := "diff --git a/old.txt b/new.txt\nsimilarity index 100%\nrename from old.txt\nrename to new.txt\n"
	cases := []struct {
		name  string
		patch string
		want  []string
	}{
		{"git-records", added + renamed, []string{"added.txt", "new.txt", "old.txt"}},
		{"trailing-traditional", added + traditional, []string{"added.txt", "hidden.txt"}},
		{"preamble-traditional", traditional + added, []string{"added.txt", "hidden.txt"}},
		{"deletion", "diff --git a/old.txt b/old.txt\ndeleted file mode 100644\n--- a/old.txt\n+++ /dev/null\n@@ -1 +0,0 @@\n-old\n", []string{"old.txt"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := initRepo(t)
			head := applyRecordsSnapshot(t, dir)
			got, err := ApplyRecordPaths(dir, tc.patch)
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("ApplyRecordPaths = %q, want %q", got, tc.want)
			}
			if after := applyRecordsSnapshot(t, dir); after != head {
				t.Fatal("parse-only enumeration changed the worktree or index")
			}
		})
	}
}

// A repository may make whitespace errors fatal. The reverse run sees a
// removed line as added, so without a fixed whitespace action it alone
// would fail on a patch that forward apply accepts.
func TestApplyRecordPathsIgnoresWhitespaceConfig(t *testing.T) {
	dir := initRepo(t)
	gitMust(t, dir, "config", "apply.whitespace", "error")
	patch := "diff --git a/seed.txt b/seed.txt\n--- a/seed.txt\n+++ b/seed.txt\n@@ -1 +1 @@\n-seed \n+seed\n"
	got, err := ApplyRecordPaths(dir, patch)
	if err != nil || !reflect.DeepEqual(got, []string{"seed.txt"}) {
		t.Fatalf("ApplyRecordPaths = %q, %v", got, err)
	}
}

func TestApplyRecordPathsRefusesInputWithoutRecords(t *testing.T) {
	dir := initRepo(t)
	for _, patch := range []string{"\n", "not a patch\n"} {
		if got, err := ApplyRecordPaths(dir, patch); err == nil {
			t.Fatalf("ApplyRecordPaths(%q) = %q, want error", patch, got)
		}
	}
}

func TestParseApplyNumstatZ(t *testing.T) {
	got, err := parseApplyNumstatZ([]byte("1\t0\ta\tb\nc.txt\x00-\t-\tbin.dat\x0012\t3\tplain\x00"))
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"a\tb\nc.txt", "bin.dat", "plain"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("names = %q, want %q", got, want)
	}
	for _, bad := range []string{
		"",
		"1\t0\tname",
		"1\t0\x00",
		"1\t0\t\x00",
		"x\t0\tname\x00",
		"1\t\tname\x00",
		"-\t0\tname\x00",
		"1\t0\tname\x00\x00",
	} {
		if got, err := parseApplyNumstatZ([]byte(bad)); err == nil {
			t.Errorf("parseApplyNumstatZ(%q) = %q, want error", bad, got)
		}
	}
}

func applyRecordsSnapshot(t *testing.T, dir string) string {
	t.Helper()
	var b strings.Builder
	err := filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() {
			return err
		}
		body, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		b.WriteString(path + "\x00" + string(body) + "\x00")
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return b.String()
}
