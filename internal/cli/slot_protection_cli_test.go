//go:build darwin || linux

package cli

import (
	"bytes"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/spf13/cobra"
	"github.com/tesseracode/tesserapatch/internal/recipereceipt"
	"github.com/tesseracode/tesserapatch/internal/store"
)

const (
	spManualSlot = "artifacts/identity-receipts/manual-recipe-acceptance/current.json"
	spLegacySlot = "artifacts/identity-receipts/legacy-recipe-adoption/current.json"
	spSlotBytes  = "{\"externally\":\"corrupted\"}"
)

// spEditor installs an $EDITOR that records its argument and clobbers
// the file it is given, so a launch is both observable and destructive.
func spEditor(t *testing.T) (marker string) {
	t.Helper()
	dir := t.TempDir()
	marker = filepath.Join(dir, "launched")
	script := filepath.Join(dir, "editor.sh")
	body := "#!/bin/sh\nprintf '%s\\n' \"$1\" >> '" + marker + "'\nprintf clobbered > \"$1\"\n"
	if err := os.WriteFile(script, []byte(body), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("EDITOR", script)
	return marker
}

func spFeature(root string) string { return filepath.Join(root, ".tpatch", "features", "demo") }

func spWrite(t *testing.T, path, body string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

// TestSlotProtectionEditRefusesBeforeEditor pins R6 for ordinary edit:
// the direct spelling, the artifacts/ fallback, dot/path aliases, links,
// hard links and directories on the slot path all refuse with exit 2
// before $EDITOR starts, leaving every byte (including externally
// corrupted slot bytes) exactly as found.
func TestSlotProtectionEditRefusesBeforeEditor(t *testing.T) {
	for _, tc := range []struct {
		name, artifact string
		setup          func(t *testing.T, fd string)
	}{
		{name: "direct spelling", artifact: spManualSlot},
		{name: "legacy direct spelling", artifact: spLegacySlot},
		{name: "artifacts fallback", artifact: "identity-receipts/manual-recipe-acceptance/current.json"},
		{name: "dot alias", artifact: "artifacts/./identity-receipts/legacy-recipe-adoption/../manual-recipe-acceptance/current.json"},
		{name: "fallback dot alias", artifact: "identity-receipts/manual-recipe-acceptance/./current.json"},
		{name: "case variant", artifact: "artifacts/Identity-Receipts/manual-recipe-acceptance/CURRENT.json", setup: func(t *testing.T, fd string) {
			if _, err := os.Stat(filepath.Join(fd, "artifacts", "Identity-Receipts", "manual-recipe-acceptance", "CURRENT.json")); err != nil {
				t.Skip("case-sensitive host: the variant names no file")
			}
		}},
		{name: "feature-root symlink", artifact: "spec-link.md", setup: func(t *testing.T, fd string) {
			if err := os.Symlink(filepath.FromSlash(spManualSlot), filepath.Join(fd, "spec-link.md")); err != nil {
				t.Fatal(err)
			}
		}},
		{name: "hard link", artifact: "artifacts/hard.md", setup: func(t *testing.T, fd string) {
			if err := os.Link(filepath.Join(fd, filepath.FromSlash(spLegacySlot)), filepath.Join(fd, "artifacts", "hard.md")); err != nil {
				t.Fatal(err)
			}
		}},
		{name: "directory symlink", artifact: "artifacts/alias/current.json", setup: func(t *testing.T, fd string) {
			if err := os.Symlink(filepath.FromSlash("identity-receipts/manual-recipe-acceptance"), filepath.Join(fd, "artifacts", "alias")); err != nil {
				t.Fatal(err)
			}
		}},
		{name: "slot directory", artifact: "artifacts/identity-receipts"},
		{name: "artifacts directory", artifact: "artifacts"},
		{name: "feature directory", artifact: "."},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := rbWorkspace(t, "", "")
			fd := spFeature(root)
			spWrite(t, filepath.Join(fd, filepath.FromSlash(spManualSlot)), spSlotBytes)
			spWrite(t, filepath.Join(fd, filepath.FromSlash(spLegacySlot)), spSlotBytes)
			if tc.setup != nil {
				tc.setup(t, fd)
			}
			marker := spEditor(t)
			before := rbImage(t, root)
			stdout, stderr, code := runCmdExit("edit", "--path", root, "demo", tc.artifact)
			if code != recipereceipt.ExitPolicy {
				t.Fatalf("edit %s exit = %d, want 2\nstdout: %s\nstderr: %s", tc.artifact, code, stdout, stderr)
			}
			if !strings.HasPrefix(stderr, "error: "+recipereceipt.CodeSlotProtected+": ") || stdout != "" {
				t.Fatalf("edit %s stdout=%q stderr=%q, want only the slot refusal", tc.artifact, stdout, stderr)
			}
			if _, err := os.Stat(marker); !errors.Is(err, os.ErrNotExist) {
				t.Fatalf("edit %s launched the editor (%v)", tc.artifact, err)
			}
			if after := rbImage(t, root); after != before {
				t.Fatalf("edit %s changed the workspace:\nbefore:\n%s\nafter:\n%s", tc.artifact, before, after)
			}
		})
	}
}

// TestSlotProtectionEditDecoyAndOrdinary: an independent same-name decoy
// at the feature root resolves first and is an ordinary artifact; the
// editor opens it and the real slot is untouched. Ordinary artifacts
// beside a slot still open.
func TestSlotProtectionEditDecoyAndOrdinary(t *testing.T) {
	root := rbWorkspace(t, "", "")
	fd := spFeature(root)
	slot := filepath.Join(fd, filepath.FromSlash(spManualSlot))
	spWrite(t, slot, spSlotBytes)
	decoy := filepath.Join(fd, "identity-receipts", "manual-recipe-acceptance", "current.json")
	spWrite(t, decoy, "decoy")
	marker := spEditor(t)
	for _, artifact := range []string{"identity-receipts/manual-recipe-acceptance/current.json", "request.md"} {
		if _, stderr, code := runCmdExit("edit", "--path", root, "demo", artifact); code != 0 {
			t.Fatalf("edit %s exit = %d: %s", artifact, code, stderr)
		}
	}
	launched, err := os.ReadFile(marker)
	if err != nil {
		t.Fatal(err)
	}
	want := decoy + "\n" + filepath.Join(fd, "request.md") + "\n"
	if string(launched) != want {
		t.Fatalf("editor launches = %q, want %q", launched, want)
	}
	if got, _ := os.ReadFile(decoy); string(got) != "clobbered" {
		t.Fatalf("decoy = %q, want the editor's bytes", got)
	}
	if got, _ := os.ReadFile(slot); string(got) != spSlotBytes {
		t.Fatalf("slot = %q, want the original bytes", got)
	}
}

// TestSlotProtectionEditUnresolvedRefuses: when a slot's state cannot
// be read, an edit whose target could still be that slot refuses with
// exit 1 rather than opening. A hard link is such a target: only an
// identity comparison with every slot tells it apart. A single-link
// artifact whose name is not current.json is provably no slot, so the
// unreadable slot does not veto editing it.
func TestSlotProtectionEditUnresolvedRefuses(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root bypasses directory permissions")
	}
	root := rbWorkspace(t, "", "")
	fd := spFeature(root)
	spWrite(t, filepath.Join(fd, filepath.FromSlash(spManualSlot)), spSlotBytes)
	spWrite(t, filepath.Join(fd, "artifacts", "notes.md"), "notes")
	if err := os.Link(filepath.Join(fd, "artifacts", "notes.md"), filepath.Join(fd, "artifacts", "hard.md")); err != nil {
		t.Fatal(err)
	}
	receipts := filepath.Join(fd, "artifacts", "identity-receipts")
	if err := os.Chmod(receipts, 0); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(receipts, 0o755) })
	marker := spEditor(t)
	_, stderr, code := runCmdExit("edit", "--path", root, "demo", "artifacts/hard.md")
	want := "error: " + recipereceipt.CodeSlotProtected + ": cannot establish that .tpatch/features/demo/artifacts/hard.md is not a recipe identity receipt slot: "
	if code != recipereceipt.ExitIO || !strings.HasPrefix(stderr, want) {
		t.Fatalf("edit exit = %d stderr = %q, want the unresolved refusal %q with exit 1", code, stderr, want)
	}
	if _, err := os.Stat(marker); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("edit launched the editor (%v)", err)
	}
	if got, _ := os.ReadFile(filepath.Join(fd, "artifacts", "notes.md")); string(got) != "notes" {
		t.Fatalf("hard-linked artifact = %q, want its bytes unchanged", got)
	}
	if _, stderr, code := runCmdExit("edit", "--path", root, "demo", "request.md"); code != 0 {
		t.Fatalf("single-link edit exit = %d stderr = %q, want the editor to open", code, stderr)
	}
	if launched, err := os.ReadFile(marker); err != nil || string(launched) != filepath.Join(fd, "request.md")+"\n" {
		t.Fatalf("editor launches = %q (%v), want request.md", launched, err)
	}
}

// TestEditResolutionErrorsAreNotAbsence: edit moves to a lower-priority
// target only on proven absence. An unreadable higher-priority candidate,
// an unreadable or malformed status, or an unexaminable feature directory
// is an error with its cause, and no editor starts; a missing status
// still defaults to request.md.
func TestEditResolutionErrorsAreNotAbsence(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root bypasses directory permissions")
	}
	for _, tc := range []struct {
		name   string
		args   []string
		setup  func(t *testing.T, fd string) (restore string)
		stderr func(fd string) string
	}{
		{name: "unreadable higher-priority candidate", args: []string{"notes/x.md"},
			setup: func(t *testing.T, fd string) string {
				spWrite(t, filepath.Join(fd, "artifacts", "notes", "x.md"), "fallback")
				if err := os.MkdirAll(filepath.Join(fd, "notes"), 0o755); err != nil {
					t.Fatal(err)
				}
				return filepath.Join(fd, "notes")
			},
			stderr: func(fd string) string {
				return "error: cannot resolve artifact \"notes/x.md\" for feature demo: stat " +
					filepath.Join(fd, "notes", "x.md") + ": permission denied\n"
			}},
		{name: "unreadable status",
			setup: func(t *testing.T, fd string) string { return filepath.Join(fd, "status.json") },
			stderr: func(fd string) string {
				return "error: cannot choose a default artifact for feature demo (name the artifact to edit): open " +
					filepath.Join(fd, "status.json") + ": permission denied\n"
			}},
		{name: "malformed status",
			setup: func(t *testing.T, fd string) string {
				spWrite(t, filepath.Join(fd, "status.json"), "not json")
				return ""
			},
			stderr: func(string) string {
				return "error: cannot choose a default artifact for feature demo (name the artifact to edit): invalid character 'o' in literal null (expecting 'u')\n"
			}},
		{name: "unexaminable feature directory", args: []string{"request.md"},
			setup: func(t *testing.T, fd string) string { return filepath.Dir(fd) },
			stderr: func(fd string) string {
				return "error: cannot examine feature demo: stat " + fd + ": permission denied\n"
			}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := rbWorkspace(t, "", "")
			fd := spFeature(root)
			restore := tc.setup(t, fd)
			before := rbImage(t, root)
			var perm os.FileMode
			if restore != "" {
				info, err := os.Lstat(restore)
				if err != nil {
					t.Fatal(err)
				}
				perm = info.Mode().Perm()
				if err := os.Chmod(restore, 0); err != nil {
					t.Fatal(err)
				}
				t.Cleanup(func() { _ = os.Chmod(restore, perm) })
			}
			marker := spEditor(t)
			stdout, stderr, code := runCmdExit(append([]string{"edit", "--path", root, "demo"}, tc.args...)...)
			if code != recipereceipt.ExitIO || stdout != "" || stderr != tc.stderr(fd) {
				t.Fatalf("exit %d\nstdout %q\nstderr %q\nwant   %q", code, stdout, stderr, tc.stderr(fd))
			}
			if _, err := os.Stat(marker); !errors.Is(err, os.ErrNotExist) {
				t.Fatalf("edit launched the editor (%v)", err)
			}
			if restore != "" {
				if err := os.Chmod(restore, perm); err != nil {
					t.Fatal(err)
				}
			}
			if after := rbImage(t, root); after != before {
				t.Fatalf("edit changed the workspace:\nbefore:\n%s\nafter:\n%s", before, after)
			}
		})
	}
	t.Run("missing status defaults to request.md", func(t *testing.T) {
		root := rbWorkspace(t, "", "")
		fd := spFeature(root)
		if err := os.Remove(filepath.Join(fd, "status.json")); err != nil {
			t.Fatal(err)
		}
		marker := spEditor(t)
		if _, stderr, code := runCmdExit("edit", "--path", root, "demo"); code != 0 {
			t.Fatalf("edit exit %d: %s", code, stderr)
		}
		if launched, err := os.ReadFile(marker); err != nil || string(launched) != filepath.Join(fd, "request.md")+"\n" {
			t.Fatalf("editor launches = %q (%v), want request.md", launched, err)
		}
	})
}

// TestSlotProtectionCorruptionDetectedNotRepaired: externally corrupted
// slot bytes are reported by assessment (binding-malformed), the
// ordinary edit path refuses to open them, and a second assessment sees
// the identical corruption: nothing "repaired" the slot by overwriting.
func TestSlotProtectionCorruptionDetectedNotRepaired(t *testing.T) {
	dir, root := raFixture(t)
	slot := filepath.Join(root, ".tpatch", "features", "demo", filepath.FromSlash(spManualSlot))
	spWrite(t, slot, "garbage")
	assess := func() {
		t.Helper()
		out, stderr, code := raRun(t, dir, "recipe", "assess", "demo", "--manual", "--json", "--path", root)
		if code != recipereceipt.ExitPolicy || raBlocker(t, raJSON(t, out)) != string(recipereceipt.CodeBindingMalformed) {
			t.Fatalf("assess exit %d stderr %q\n%s", code, stderr, out)
		}
	}
	assess()
	marker := spEditor(t)
	if _, stderr, code := runCmdExit("edit", "--path", root, "demo", "identity-receipts/manual-recipe-acceptance/current.json"); code != recipereceipt.ExitPolicy ||
		!strings.Contains(stderr, recipereceipt.CodeSlotProtected) {
		t.Fatalf("edit exit %d stderr %q, want the slot refusal", code, stderr)
	}
	if _, err := os.Stat(marker); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("edit launched the editor (%v)", err)
	}
	if got, _ := os.ReadFile(slot); string(got) != "garbage" {
		t.Fatalf("slot = %q, want the corrupted bytes as found", got)
	}
	assess()
}

// spLaneOnRead creates a pending #19 lane the moment the confirmation
// prompt reads its answer: dispatch has already passed, so only the
// pre-mutation recheck can see it.
type spLaneOnRead struct {
	t    *testing.T
	root string
	done bool
}

func (r *spLaneOnRead) Read(p []byte) (int, error) {
	if r.done {
		return 0, io.EOF
	}
	r.done = true
	txn := filepath.Join(r.root, filepath.FromSlash(recipereceipt.RecipeLaneRoot), "other", "recipe-txn")
	if err := os.MkdirAll(txn, 0o755); err != nil {
		r.t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(txn, "journal.json"), []byte("{}"), 0o600); err != nil {
		r.t.Fatal(err)
	}
	return copy(p, "y\n"), nil
}

func spRunWithInput(in io.Reader, args ...string) (stdout, stderr string, code int) {
	var outBuf, errBuf bytes.Buffer
	root := buildRootCmd()
	root.SetIn(in)
	root.SetOut(&outBuf)
	root.SetErr(&errBuf)
	root.SetArgs(args)
	err := root.Execute()
	return outBuf.String(), errBuf.String(), exitCodeFor(err)
}

// spDependent adds feature child depending on demo, so --cascade has a
// two-member removal set.
func spDependent(t *testing.T, root string) {
	t.Helper()
	s, err := store.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.AddFeature(store.AddFeatureInput{Title: "child", Slug: "child", Request: "child"}); err != nil {
		t.Fatal(err)
	}
	st, err := s.LoadFeatureStatus("child")
	if err != nil {
		t.Fatal(err)
	}
	st.DependsOn = []store.Dependency{{Slug: "demo", Kind: store.DependencyKindHard}}
	if err := s.SaveFeatureStatus(st); err != nil {
		t.Fatal(err)
	}
}

// TestSlotProtectionRemove pins whole-feature removal: without pending
// work it removes the feature with its slots under the existing policy;
// pending work that appears while the confirmation prompt waits refuses
// before any member of the removal set is touched.
func TestSlotProtectionRemove(t *testing.T) {
	for _, tc := range []struct {
		name      string
		args      []string
		dependent bool
		gone      []string
	}{
		{name: "remove", args: []string{"remove", "demo"}, gone: []string{"demo"}},
		{name: "cascade single", args: []string{"remove", "--cascade", "demo"}, gone: []string{"demo"}},
		{name: "cascade set", args: []string{"remove", "--cascade", "demo"}, dependent: true, gone: []string{"child", "demo"}},
	} {
		t.Run(tc.name+"/no pending work", func(t *testing.T) {
			root := rbWorkspace(t, "", "")
			if tc.dependent {
				spDependent(t, root)
			}
			spWrite(t, filepath.Join(spFeature(root), filepath.FromSlash(spManualSlot)), spSlotBytes)
			args := append(append([]string{}, tc.args...), "--path", root)
			if _, stderr, code := spRunWithInput(strings.NewReader("y\n"), args...); code != 0 {
				t.Fatalf("%v exit = %d: %s", tc.args, code, stderr)
			}
			for _, slug := range tc.gone {
				if _, err := os.Lstat(filepath.Join(root, ".tpatch", "features", slug)); !errors.Is(err, os.ErrNotExist) {
					t.Fatalf("feature %s survived removal: %v", slug, err)
				}
			}
		})
		t.Run(tc.name+"/pending work during prompt", func(t *testing.T) {
			root := rbWorkspace(t, "", "")
			if tc.dependent {
				spDependent(t, root)
			}
			spWrite(t, filepath.Join(spFeature(root), filepath.FromSlash(spManualSlot)), spSlotBytes)
			in := &spLaneOnRead{t: t, root: root}
			args := append(append([]string{}, tc.args...), "--path", root)
			_, stderr, code := spRunWithInput(in, args...)
			if !in.done {
				t.Fatalf("%v never prompted; the recheck was not exercised", tc.args)
			}
			if code != recipereceipt.ExitPolicy {
				t.Fatalf("%v exit = %d, want the pending-work refusal (2): %s", tc.args, code, stderr)
			}
			for _, slug := range tc.gone {
				if _, err := os.Stat(filepath.Join(root, ".tpatch", "features", slug, "status.json")); err != nil {
					t.Fatalf("feature %s was touched despite pending work: %v", slug, err)
				}
			}
			if got, _ := os.ReadFile(filepath.Join(spFeature(root), filepath.FromSlash(spManualSlot))); string(got) != spSlotBytes {
				t.Fatalf("slot = %q after refused removal", got)
			}
		})
	}
}

// TestSlotProtectionAutoDropRechecksPending: reconcile's auto-drop runs
// long after dispatch, so it rechecks pending work before each removal
// and returns the typed refusal without removing anything.
func TestSlotProtectionAutoDropRechecksPending(t *testing.T) {
	root := rbWorkspace(t, "other", "pending")
	s, err := store.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	cmd := &cobra.Command{}
	var out bytes.Buffer
	cmd.SetOut(&out)
	cmd.SetErr(&out)
	err = reconcileAutoDropMerged(cmd, s, []resultDropTarget{{
		Slug: "demo", Phase: "phase-1.5-patch-id-match", Outcome: store.ReconcileUpstreamed, UpstreamCommit: "0123456789abcdef",
	}})
	if b, ok := recipereceipt.AsBarrierError(err); !ok || b.Refusal.Exit != recipereceipt.ExitPolicy {
		t.Fatalf("auto-drop = %v, want the pending-work barrier", err)
	}
	if _, err := os.Stat(filepath.Join(spFeature(root), "status.json")); err != nil {
		t.Fatalf("auto-drop removed demo despite pending work: %v", err)
	}
}
