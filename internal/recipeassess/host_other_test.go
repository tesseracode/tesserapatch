//go:build (!linux || android) && (!darwin || ios)

package recipeassess

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/tesseracode/tesserapatch/internal/recipereceipt"
)

func dirNames(t *testing.T, dir string) []string {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	names := make([]string, 0, len(entries))
	for _, e := range entries {
		names = append(names, e.Name())
	}
	return names
}

// TestUnqualifiedHostRefuses pins the shipped refusal on a host whose
// native snapshot is not qualified: both actions refuse workspace-unsafe
// (exit 2) at the host gate, before reading the workspace.
func TestUnqualifiedHostRefuses(t *testing.T) {
	if hostSupported {
		t.Fatal("hostSupported is true on a host whose native snapshot is not qualified")
	}
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "a.txt"), []byte("hi\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	before := dirNames(t, dir)
	for _, action := range []Action{ActionAssess, ActionAdopt} {
		for _, path := range []string{dir, filepath.Join(dir, "missing")} {
			rep := Run(Options{Path: path, Slug: "demo", Action: action, ArgCount: 1, Manual: action == ActionAssess})
			if rep.Result != ResultBlocked || rep.Blocker == nil || rep.Blocker.Code != string(recipereceipt.CodeWorkspaceUnsafe) ||
				rep.Exit != recipereceipt.ExitPolicy || rep.Blocker.Detail != "this host's native snapshot is not qualified for assessment" ||
				rep.HeadCommit != "" || rep.PlanID != "" || rep.ReceiptID != "" || rep.PublicationSupported {
				t.Fatalf("%s at %s: %+v", action, path, rep)
			}
		}
	}
	if after := dirNames(t, dir); !reflect.DeepEqual(before, after) {
		t.Fatalf("assessment changed the directory: %v -> %v", before, after)
	}
}
