package workflow

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tesseracode/tesserapatch/internal/recipereceipt"
)

func TestNativeIntroductionAvailability(t *testing.T) {
	root := setupVerifyFeature(t, "native").Root
	git := func(args ...string) string { return mustGit(t, root, args...) }
	git("commit", "--allow-empty", "-qm", "parent")
	const size = recipereceipt.MaxFileBytes - 1
	if err := os.WriteFile(filepath.Join(root, "payload"), bytes.Repeat([]byte{'x'}, size), 0644); err != nil {
		t.Fatal(err)
	}
	oid := git("hash-object", "-w", "--no-filters", "payload")
	var paths []string
	for i := 0; i <= recipereceipt.MaxTotalProofBytes/size; i++ {
		path := fmt.Sprintf("alias-%d", i)
		git("update-index", "--add", "--cacheinfo", "100644", oid, path)
		paths = append(paths, path)
	}
	added := git("commit-tree", git("write-tree"), "-p", "HEAD", "-m", "shared blob")
	repo, err := recipereceipt.OpenRepo(root)
	if err != nil {
		t.Fatal(err)
	}
	if got, err := InspectNativeIntroduction(repo, added, added, paths); err != nil || len(got.Files) != len(paths) {
		t.Fatalf("shared body charged repeatedly: %+v %v", got, err)
	}
	// Name a blob without storing it. The commit and tree still exist.
	if err := os.WriteFile(filepath.Join(root, "payload"), []byte("not stored in this repository"), 0644); err != nil {
		t.Fatal(err)
	}
	missing := git("hash-object", "--no-filters", "payload")
	git("update-index", "--add", "--cacheinfo", "100644", missing, "unavailable")
	broken := git("commit-tree", git("write-tree", "--missing-ok"), "-p", "HEAD", "-m", "missing body")
	got, err := InspectNativeIntroduction(repo, broken, broken, []string{paths[0], "unavailable"})
	if err == nil || !strings.Contains(err.Error(), "missing locally") || len(got.Files) != 0 || got.Target != "" {
		t.Fatalf("missing body: %+v %v", got, err)
	}
}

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
	t.Run("continuity", func(t *testing.T) {
		empty := git("rev-parse", parent+"^{tree}")
		left := git("commit-tree", empty, "-p", parent, "-m", "left")
		right := git("commit-tree", empty, "-p", parent, "-m", "right")
		clean := git("commit-tree", tree, "-p", added, "-p", left, "-p", right, "-m", "clean")
		end := git("commit-tree", tree, "-p", clean, "-m", "final")
		paths := []string{"file"}
		got, err := InspectNativeContinuity(root, end, added, paths)
		if err != nil || got.FirstParentSteps != 2 || got.SideTips != 2 || got.Introduction != added || got.Target != end || len(got.Files) != 1 {
			t.Fatalf("clean: %+v %v", got, err)
		}
		repo, err := recipereceipt.OpenRepo(root)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := inspectNativeContinuity(repo, end, added, paths, 4, recipereceipt.NewBudget()); err != nil {
			t.Fatal(err)
		}
		if got, err := inspectNativeContinuity(repo, end, added, paths, 3, recipereceipt.NewBudget()); err == nil || !strings.Contains(err.Error(), "parent limit") || got.Target != "" {
			t.Fatalf("limit: %+v %v", got, err)
		}
		gap := git("commit-tree", empty, "-p", added, "-m", "gap")
		if got, err := InspectNativeContinuity(root, added, added, paths); err != nil || got.Target != added || got.FirstParentSteps != 0 || got.SideTips != 0 {
			t.Fatalf("same commit: %+v %v", got, err)
		}
		used := recipereceipt.NewBudget()
		if _, err := inspectNativeIntroduction(repo, end, added, paths, used, false); err != nil {
			t.Fatal(err)
		}
		tight := recipereceipt.NewBudget()
		if err := tight.Charge(recipereceipt.MaxTotalProofBytes - used.Used()); err != nil {
			t.Fatal(err)
		}
		if got, err := inspectNativeContinuity(repo, end, added, paths, 64, tight); err == nil || recipereceipt.CodeOf(err) != recipereceipt.CodeLimitExceeded || got.Target != "" {
			t.Fatalf("shared budget: %+v %v", got, err)
		}
		if got, err := InspectNativeContinuity(root, end, added, []string{strings.Repeat("a/", recipereceipt.MaxOperations) + "file"}); err == nil || !strings.Contains(err.Error(), "path work") || got.Target != "" {
			t.Fatalf("path work: %+v %v", got, err)
		}
		for _, tip := range []string{gap, parent} {
			id := git("commit-tree", tree, "-p", end, "-p", tip, "-m", "absent tip")
			if got, err := InspectNativeContinuity(root, id, added, paths); err != nil || got.SideTips != 3 || got.FirstParentSteps != 3 {
				t.Fatalf("absent tip: %+v %v", got, err)
			}
		}
		git("read-tree", empty)
		git("update-index", "--add", "--cacheinfo", "120000", git("rev-parse", added+":file"), "file")
		link := git("commit-tree", git("write-tree"), "-p", parent, "-m", "side link")
		linked := git("commit-tree", tree, "-p", added, "-p", link, "-m", "link merge")
		if got, err := InspectNativeContinuity(root, linked, added, paths); err == nil || recipereceipt.CodeOf(err) != recipereceipt.CodeProofUnsupported || !strings.Contains(err.Error(), "side parent "+link) || got.Target != "" {
			t.Fatalf("unsupported side: %+v %v", got, err)
		}
		linear := added
		for i := 0; i < 64; i++ {
			linear = git("commit-tree", tree, "-p", linear, "-m", "linear")
		}
		if got, err := InspectNativeContinuity(root, linear, added, paths); err != nil || got.FirstParentSteps != 64 || got.SideTips != 0 {
			t.Fatalf("64 edges: %+v %v", got, err)
		}
		for _, tc := range []struct{ id, reason string }{
			{git("commit-tree", tree, "-p", left, "-p", added, "-m", "second parent"), "introduction encountered as side parent"},
			{git("commit-tree", tree, "-p", linear, "-m", "65"), "parent limit"},
			{git("commit-tree", tree, "-p", end, "-p", clean, "-m", "retained side"), "side parent"},
			{restored, "interrupted"},
			{git("commit-tree", tree, "-p", gap, "-m", "back"), "interrupted"},
			{git("commit-tree", tree, "-p", mode, "-m", "mode back"), "interrupted"},
			{merge, "side parent"},
			{git("commit-tree", tree, "-p", added, "-p", left, "-p", changed, "-m", "late conflict"), "side parent"},
			{first, "not on first-parent chain"},
		} {
			got, err := InspectNativeContinuity(root, tc.id, added, paths)
			if err == nil || !strings.Contains(err.Error(), tc.reason) || got.Target != "" || got.Files != nil || got.FirstParentSteps != 0 || got.SideTips != 0 {
				t.Fatalf("%s: %+v %v", tc.reason, got, err)
			}
		}
		intermediate := git("commit-tree", tree, "-p", added, "-m", "missing intermediate")
		tip := git("commit-tree", tree, "-p", intermediate, "-m", "intact endpoint")
		if err := os.Remove(filepath.Join(root, ".git", "objects", intermediate[:2], intermediate[2:])); err != nil {
			t.Fatal(err)
		}
		if got, err := InspectNativeContinuity(root, tip, added, paths); err == nil || recipereceipt.CodeOf(err) != recipereceipt.CodeHistoryUnavailable || got.Target != "" {
			t.Fatalf("missing intermediate: %+v %v", got, err)
		}
	})
	deleted := git("commit-tree", git("rev-parse", parent+"^{tree}"), "-p", added, "-m", "delete")
	readded := git("commit-tree", tree, "-p", deleted, "-m", "re-add")
	git("read-tree", tree)
	git("update-index", "--force-remove", "file")
	blob := git("rev-parse", added+":file")
	git("update-index", "--add", "--cacheinfo", "100644", blob, "old")
	old := git("commit-tree", git("write-tree"), "-p", parent, "-m", "old name")
	renamed := git("commit-tree", tree, "-p", old, "-m", "rename")
	git("update-index", "--add", "--cacheinfo", "100644", blob, "dir/second")
	git("update-index", "--add", "--cacheinfo", "100755", blob, "executable")
	git("update-index", "--add", "--cacheinfo", "120000", blob, "link")
	git("update-index", "--add", "--cacheinfo", "160000", parent, "module")
	mixed := git("commit-tree", git("write-tree"), "-p", parent, "-m", "mixed entries")
	multi := git("commit-tree", git("write-tree"), "-p", mixed, "-m", "both paths")
	if got, err := InspectNativeContinuity(root, multi, mixed, []string{"old", "dir/second"}); err != nil || len(got.Files) != 2 || got.Files[0].Path != "dir/second" {
		t.Fatalf("nested: %+v %v", got, err)
	}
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
		{"executable", mixed, mixed, []string{"executable"}, "missing, unsupported or changed"},
		{"directory", mixed, mixed, []string{"dir"}, "missing, unsupported or changed"},
		{"symlink", mixed, mixed, []string{"link"}, "is a symlink"},
		{"gitlink", mixed, mixed, []string{"module"}, "is a gitlink"},
		{"blob-target", blob, added, []string{"file"}, "commit"},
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
	paths := []string{"old", "dir/second"}
	pair, err := InspectNativeIntroduction(repo, mixed, mixed, paths)
	if err != nil || len(pair.Files) != 2 || paths[0] != "old" ||
		pair.Files[0] != (NativeFile{"dir/second", "100644", blob}) ||
		pair.Files[1] != (NativeFile{"old", "100644", blob}) {
		t.Fatalf("shared blob, sorted paths: %+v %v", pair, err)
	}
	for _, tc := range []struct{ marker, reason string }{
		{"shallow", "shallow"}, {"info/grafts", "grafted"},
	} {
		t.Run(tc.marker, func(t *testing.T) {
			marker := filepath.Join(root, ".git", tc.marker)
			if err := os.MkdirAll(filepath.Dir(marker), 0755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(marker, []byte(parent+"\n"), 0644); err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() {
				if err := os.Remove(marker); err != nil {
					t.Error(err)
				}
			})
			reopened, err := recipereceipt.OpenRepo(root)
			if err != nil {
				t.Fatal(err)
			}
			got, err := InspectNativeIntroduction(reopened, restored, added, []string{"file"})
			if err == nil || !strings.Contains(err.Error(), tc.reason) || got.Target != "" || len(got.Files) != 0 {
				t.Fatalf("history refusal: %+v %v", got, err)
			}
		})
	}
}
