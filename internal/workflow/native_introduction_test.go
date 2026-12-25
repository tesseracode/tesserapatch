package workflow

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tesseracode/tesserapatch/internal/recipereceipt"
)

func TestNativeIntroduction(t *testing.T) {
	root := setupVerifyFeature(t, "native").Root
	git := func(args ...string) string { return mustGit(t, root, args...) }
	git("commit", "--allow-empty", "-qm", "parent")
	parent := git("rev-parse", "HEAD")
	write := func(body string) string {
		if err := os.WriteFile(filepath.Join(root, "file"), []byte(body), 0644); err != nil {
			t.Fatal(err)
		}
		git("add", "file")
		git("commit", "-qm", "file")
		return git("rev-parse", "HEAD")
	}
	added := write("original\n")
	changed := write("different\n")
	restored := write("original\n")
	git("update-index", "--chmod=+x", "file")
	git("commit", "-qm", "mode")
	mode := git("rev-parse", "HEAD")
	tree := git("rev-parse", added+"^{tree}")
	side := git("commit-tree", tree, "-p", parent, "-m", "independent addition")
	first := git("commit-tree", tree, "-m", "root")
	merge := git("commit-tree", tree, "-p", added, "-p", side, "-m", "merge")
	deleted := git("commit-tree", git("rev-parse", parent+"^{tree}"), "-p", added, "-m", "delete")
	readded := git("commit-tree", tree, "-p", deleted, "-m", "re-add")
	git("read-tree", tree)
	git("update-index", "--force-remove", "file")
	blob := git("rev-parse", added+":file")
	git("update-index", "--add", "--cacheinfo", "100644", blob, "old")
	old := git("commit-tree", git("write-tree"), "-p", parent, "-m", "old name")
	renamed := git("commit-tree", tree, "-p", old, "-m", "rename")
	repo, err := recipereceipt.OpenRepo(root)
	if err != nil {
		t.Fatal(err)
	}
	got, err := InspectNativeIntroduction(repo, restored, added, []string{"file"})
	if err != nil || got.Parent != parent || got.Target != restored || got.Introduction != added ||
		len(got.Files) != 1 || got.Files[0] != (NativeFile{"file", "100644", git("rev-parse", added+":file")}) {
		t.Fatalf("restored endpoint: %+v %v", got, err)
	}
	if again, err := InspectNativeIntroduction(repo, readded, added, []string{"file"}); err != nil || len(again.Files) != 1 || again.Files[0] != got.Files[0] {
		t.Fatalf("re-addition should match endpoints only: %+v %v", again, err)
	}
	for _, pair := range [][2]string{{merge, added}, {merge, side}, {readded, readded}, {renamed, renamed}} {
		match, err := InspectNativeIntroduction(repo, pair[0], pair[1], []string{"file"})
		if err != nil || len(match.Files) != 1 || match.Files[0] != got.Files[0] {
			t.Fatalf("non-unique addition %v: %+v %v", pair, match, err)
		}
	}
	for _, tc := range []struct {
		name, target, intro string
		paths               []string
		reason              string
	}{
		{"mode", mode, added, []string{"file"}, "missing, unsupported or changed"},
		{"changed", changed, added, []string{"file"}, "missing, unsupported or changed"},
		{"not-added", restored, restored, []string{"file"}, "already existed"},
		{"unreachable", parent, added, []string{"file"}, "ancestry not established"},
		{"identical-side", restored, side, []string{"file"}, "ancestry not established"},
		{"root", first, first, []string{"file"}, "expected one parent"},
		{"merge", merge, merge, []string{"file"}, "expected one parent"},
		{"ref", "HEAD", added, []string{"file"}, "not a full"},
		{"abbreviation", restored, added[:12], []string{"file"}, "not a full"},
		{"empty", restored, added, nil, "invalid path count"},
		{"excess", restored, added, make([]string, recipereceipt.MaxOperations+1), "invalid path count"},
		{"duplicate", restored, added, []string{"file", "file"}, "duplicate path"},
		{"partial", restored, added, []string{"file", "missing"}, "missing, unsupported or changed"},
		{"blocked-prefix", restored, added, []string{"file/child"}, "not a directory"},
		{"traversal", restored, added, []string{"../file"}, "not canonical"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := InspectNativeIntroduction(repo, tc.target, tc.intro, tc.paths)
			if err == nil || !strings.Contains(err.Error(), tc.reason) || got.Target != "" || len(got.Files) != 0 {
				t.Fatalf("expected refusal: %+v %v", got, err)
			}
		})
	}
}
