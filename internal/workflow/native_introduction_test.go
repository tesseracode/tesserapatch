package workflow

import (
	"os"
	"path/filepath"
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
	repo, err := recipereceipt.OpenRepo(root)
	if err != nil {
		t.Fatal(err)
	}
	got, err := InspectNativeIntroduction(repo, restored, added, []string{"file"})
	if err != nil || got.Parent != parent || got.Target != restored || got.Introduction != added ||
		len(got.Files) != 1 || got.Files[0] != (NativeFile{"file", "100644", git("rev-parse", added+":file")}) {
		t.Fatalf("restored endpoint: %+v %v", got, err)
	}
	for _, tc := range []struct {
		name, target, intro string
		paths               []string
	}{
		{"mode", mode, added, []string{"file"}},
		{"changed", changed, added, []string{"file"}},
		{"not-added", restored, restored, []string{"file"}},
		{"unreachable", parent, added, []string{"file"}},
		{"duplicate", restored, added, []string{"file", "file"}},
		{"partial", restored, added, []string{"file", "missing"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := InspectNativeIntroduction(repo, tc.target, tc.intro, tc.paths)
			if err == nil || got.Target != "" || len(got.Files) != 0 {
				t.Fatalf("expected refusal: %+v %v", got, err)
			}
		})
	}
}
