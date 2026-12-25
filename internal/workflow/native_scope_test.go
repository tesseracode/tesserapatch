package workflow

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/tesseracode/tesserapatch/internal/recipereceipt"
	"github.com/tesseracode/tesserapatch/internal/store"
)

func TestNativeScope(t *testing.T) {
	root := setupVerifyFeature(t, "native").Root
	git := func(args ...string) string { return mustGit(t, root, args...) }
	git("commit", "--allow-empty", "-qm", "parent")
	parent := git("rev-parse", "HEAD")
	write := func(path string, data []byte) {
		full := filepath.Join(root, path)
		if err := os.MkdirAll(filepath.Dir(full), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, data, 0644); err != nil {
			t.Fatal(err)
		}
		git("add", "-f", "--", path)
	}
	write("one", []byte("native\n"))
	write("two", []byte("native\n"))
	git("commit", "-qm", "native addition")
	added := git("rev-parse", "HEAD")
	write("two", []byte("changed\n"))
	git("commit", "-qm", "change omitted path")
	changed := git("rev-parse", "HEAD")
	git("read-tree", parent)
	patch := []byte(strings.TrimSpace(git("diff", "--no-color", parent, added, "--", "one", "two")) + "\n")
	g := store.PatchGeneration{Generation: 1, Kind: "record", PatchSHA256: recipereceipt.DigestOf(patch).SHA256, GitPatchID: strings.Repeat("b", 40), GitPatchIDAlgorithm: store.PatchIDAlgorithmStable, CanonicalPatch: "artifacts/post-apply.patch", AuditPatch: "patches/001-record.patch", BaseCommit: parent, Upper: store.GenerationUpper{Kind: "working-tree", Ref: "working-tree"}, Capture: store.GenerationCapture{Mode: "working-tree-all", Pathspecs: []string{}, ClaimIDs: []string{}}, Dependencies: []store.GenerationDependency{}, Refs: &store.GenerationRefs{}}
	g.GenerationID = store.ComputeGenerationID("native", 1, g.PatchSHA256, g.RecipeSHA256, parent, g.Upper, g.Capture)
	source := func(paths []string, body []byte) NativeScopePin {
		g.TouchedPaths = paths
		raw, err := json.Marshal(store.PatchGenerationsManifest{Version: 1, Feature: "native", CurrentGeneration: 1, Generations: []store.PatchGeneration{g}})
		if err != nil {
			t.Fatal(err)
		}
		const dir = ".tpatch/features/native/artifacts/"
		write(dir+"patch-generations.json", raw)
		write(dir+"post-apply.patch", body)
		id := git("commit-tree", git("write-tree"), "-p", parent, "-m", "historical inventory")
		return NativeScopePin{id, "native", g.GenerationID, recipereceipt.DigestOf(raw)}
	}
	paths := []string{"two", "one"}
	pin := source(paths, patch)
	got, err := InspectNativeScope(root, added, added, pin)
	if err != nil || got.Pin != pin || len(got.Continuity.Files) != 2 || got.Continuity.Files[0].Path != "one" {
		t.Fatalf("independent history: %+v %v", got, err)
	}
	t.Run("owner proposal", func(t *testing.T) {
		current := NativeOwnerSelection{Owner: "target-team", Target: added, Introduction: added, Revision: 1, Pin: pin}
		proposal := NativeOwnerProposal{Owner: current.Owner, Revision: 1, Scope: got}
		match, err := CompareNativeOwnerProposal(root, &current, proposal)
		if err != nil || match.Owner != current.Owner || match.Revision != 1 || !slices.Equal(match.Scope.Continuity.Files, got.Continuity.Files) {
			t.Fatalf("match: %+v %v", match, err)
		}
		match.Scope.Continuity.Files[0].OID = ""
		if got.Continuity.Files[0].OID == "" {
			t.Fatal("returned caller-owned rows")
		}
		refuse := func(sel *NativeOwnerSelection, p NativeOwnerProposal, reason string) {
			t.Helper()
			out, err := CompareNativeOwnerProposal(root, sel, p)
			if err == nil || !strings.Contains(err.Error(), reason) || !reflect.DeepEqual(out, NativeOwnerProposal{}) {
				t.Fatalf("%s: %+v %v", reason, out, err)
			}
		}
		refuse(nil, proposal, "no current selection")
		sameTree := current
		sameTree.Pin.Source = git("commit-tree", git("rev-parse", pin.Source+"^{tree}"), "-p", parent, "-m", "same inventory")
		refuse(&sameTree, proposal, "stale proposal")
		side := git("commit-tree", git("rev-parse", parent+"^{tree}"), "-p", parent, "-m", "absent side")
		merged := current
		merged.Target = git("commit-tree", git("rev-parse", added+"^{tree}"), "-p", added, "-p", side, "-m", "retain additions")
		throughMerge := proposal
		throughMerge.Scope.Continuity.Target = merged.Target
		throughMerge.Scope.Continuity.FirstParentSteps = 1
		throughMerge.Scope.Continuity.SideTips = 1
		if out, err := CompareNativeOwnerProposal(root, &merged, throughMerge); err != nil || !reflect.DeepEqual(out, throughMerge) {
			t.Fatalf("merge continuity: %+v %v", out, err)
		}
		const manifest = ".tpatch/features/native/artifacts/patch-generations.json"
		raw := strings.Replace(git("show", pin.Source+":"+manifest), `"current_generation":`, `"current_generation":2,"CURRENT_GENERATION":`, 1)
		write(manifest, []byte(raw))
		ambiguous := current
		ambiguous.Pin.Source = git("commit-tree", git("write-tree"), "-p", parent, "-m", "ambiguous inventory")
		ambiguous.Pin.Manifest = recipereceipt.DigestOf([]byte(raw))
		aliased := proposal
		aliased.Scope.Pin = ambiguous.Pin
		if out, err := CompareNativeOwnerProposal(root, &ambiguous, aliased); err == nil || recipereceipt.CodeOf(err) != recipereceipt.CodeSubjectAmbiguous || !reflect.DeepEqual(out, NativeOwnerProposal{}) {
			t.Fatalf("ambiguous current selection: %+v %v", out, err)
		}
		zero := current
		zero.Revision = 0
		refuse(&zero, proposal, "no current selection")
		for _, owner := range []string{"Bad owner", pin.Feature} {
			sel, p := current, proposal
			sel.Owner, p.Owner = owner, owner
			refuse(&sel, p, "distinct canonical maintainer")
		}
		reopened := current
		reopened.Revision++
		refuse(&reopened, proposal, "stale proposal")
		revised := proposal
		revised.Revision = reopened.Revision
		if out, err := CompareNativeOwnerProposal(root, &reopened, revised); err != nil || !reflect.DeepEqual(out, revised) {
			t.Fatalf("reopened: %+v %v", out, err)
		}
		t.Run("withdrawal and unavailable source", func(t *testing.T) {
			id := pin.Source
			path := filepath.Join(root, ".git", "objects", id[:2], id[2:])
			if err := os.Rename(path, path+".held"); err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() {
				if err := os.Rename(path+".held", path); err != nil {
					t.Fatal(err)
				}
			})
			out, err := CompareNativeOwnerProposal(root, nil, revised)
			if err == nil || !strings.Contains(err.Error(), "no current selection") || !reflect.DeepEqual(out, NativeOwnerProposal{}) {
				t.Fatalf("withdrawn: %+v %v", out, err)
			}
			out, err = CompareNativeOwnerProposal(root, &reopened, revised)
			if recipereceipt.CodeOf(err) != recipereceipt.CodeHistoryUnavailable || !reflect.DeepEqual(out, NativeOwnerProposal{}) {
				t.Fatalf("unavailable source: %+v %v", out, err)
			}
		})
		refuse(nil, revised, "no current selection")
		rotated, replacement := reopened, revised
		rotated.Revision++
		rotated.Owner = "replacement-team"
		replacement.Owner, replacement.Revision = rotated.Owner, rotated.Revision
		refuse(&rotated, revised, "stale proposal")
		if out, err := CompareNativeOwnerProposal(root, &rotated, replacement); err != nil || !reflect.DeepEqual(out, replacement) {
			t.Fatalf("new maintainer after restoration: %+v %v", out, err)
		}
		repinned := current
		repinned.Pin.Manifest.Length++
		refuse(&repinned, proposal, "stale proposal")
		otherIntro := current
		otherIntro.Introduction = parent
		refuse(&otherIntro, proposal, "stale proposal")
		for name, mutate := range map[string]func(*NativeScope){
			"patch":     func(s *NativeScope) { s.Patch.SHA256 = "" },
			"parent":    func(s *NativeScope) { s.Continuity.Parent = added },
			"steps":     func(s *NativeScope) { s.Continuity.FirstParentSteps++ },
			"side tips": func(s *NativeScope) { s.Continuity.SideTips++ },
			"mode":      func(s *NativeScope) { s.Continuity.Files[0].Mode = "100755" },
			"order":     func(s *NativeScope) { slices.Reverse(s.Continuity.Files) },
			"extra":     func(s *NativeScope) { s.Continuity.Files = append(s.Continuity.Files, s.Continuity.Files[0]) },
		} {
			t.Log(name)
			forged := proposal
			forged.Scope.Continuity.Files = slices.Clone(got.Continuity.Files)
			mutate(&forged.Scope)
			refuse(&current, forged, "scope differs")
		}
		moved := current
		moved.Target = changed
		refuse(&moved, proposal, "stale proposal")
		mismatch := proposal
		mismatch.Owner = "another-team"
		refuse(&current, mismatch, "stale proposal")
		refuse(&current, match, "scope differs")
		subset := proposal
		subset.Scope.Continuity.Files = subset.Scope.Continuity.Files[:1]
		refuse(&current, subset, "scope differs")
		movedProposal := proposal
		movedProposal.Scope.Continuity.Target = changed
		refuse(&moved, movedProposal, "missing, unsupported or changed")
	})
	bad := pin
	bad.Manifest.Length++
	stale := pin
	stale.GenerationID = "wrong"
	repin := func(body string) NativeScopePin {
		saved := g
		defer func() { g = saved }()
		g.PatchSHA256 = recipereceipt.DigestOf([]byte(body)).SHA256
		g.GenerationID = store.ComputeGenerationID("native", 1, g.PatchSHA256, g.RecipeSHA256, parent, g.Upper, g.Capture)
		return source(paths, []byte(body))
	}
	const hidden = "--- /dev/null\n+++ b/hidden\n@@ -0,0 +1 @@\n+hidden\n"
	indexStart := strings.Index(string(patch), "..") + 2
	indexEnd := indexStart + strings.IndexByte(string(patch[indexStart:]), '\n')
	nullPost := string(patch[:indexStart]) + strings.Repeat("0", 40) + string(patch[indexEnd:])
	for _, tc := range []struct {
		pin            NativeScopePin
		target, reason string
	}{
		{bad, added, "manifest drift"}, {stale, added, "generation drift"},
		{source(paths, []byte("changed")), added, "patch drift"},
		{source(paths[:1], patch), added, "path count mismatch"},
		{source([]string{"one", "three"}, patch), added, "path mismatch"},
		{pin, changed, "missing, unsupported or changed"},
		{repin(nullPost), added, "complete regular text addition"},
		{repin(strings.Replace(string(patch), "a/one b/one", `"a/one""b/one"`, 1)), added, "complete regular text addition"},
		{repin(strings.Replace(string(patch), "+native\n", "+\n\\ No newline at end of file\n", 1)), added, "complete regular text addition"},
		{repin(hidden + string(patch)), added, "incomplete Git addition"},
		{repin(string(patch) + hidden), added, "complete regular text addition"},
		{repin(strings.Replace(string(patch), "+++ b/one", "+++ b/other", 1)), added, "complete regular text addition"},
	} {
		got, err := InspectNativeScope(root, tc.target, added, tc.pin)
		if err == nil || !strings.Contains(err.Error(), tc.reason) || got.Pin.Source != "" || got.Continuity.Files != nil {
			t.Fatalf("%s: %+v %v", tc.reason, got, err)
		}
	}
}
