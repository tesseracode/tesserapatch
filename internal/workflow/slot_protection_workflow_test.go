//go:build darwin || linux

package workflow

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tesseracode/tesserapatch/internal/provider"
	"github.com/tesseracode/tesserapatch/internal/receiptslot"
	"github.com/tesseracode/tesserapatch/internal/recipereceipt"
	"github.com/tesseracode/tesserapatch/internal/store"
)

const (
	wsManualSlot = "artifacts/identity-receipts/manual-recipe-acceptance/current.json"
	wsLegacySlot = "artifacts/identity-receipts/legacy-recipe-adoption/current.json"
	wsSlotBytes  = "{\"externally\":\"corrupted\"}"
	wsTail       = "; ordinary writers never create, modify or replace a receipt slot"
)

// wsOwnerStore initializes a workspace at a symlink-free root holding
// features demo and owner, whose manual and legacy slots hold slotBytes.
func wsOwnerStore(t *testing.T, slotBytes string) (*store.Store, string) {
	t.Helper()
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	s, err := store.Init(root)
	if err != nil {
		t.Fatal(err)
	}
	return s, wsAddOwner(t, s, slotBytes)
}

// wsAddOwner adds features demo and owner to s and returns owner's
// directory. Writers acting for demo, or for no feature, must still
// refuse owner's slots: the guard is workspace-wide.
func wsAddOwner(t *testing.T, s *store.Store, slotBytes string) string {
	t.Helper()
	for _, slug := range []string{"demo", "owner"} {
		if _, err := s.AddFeature(store.AddFeatureInput{Title: slug, Slug: slug, Request: slug}); err != nil {
			t.Fatal(err)
		}
	}
	ownerDir := filepath.Join(s.Root, ".tpatch", "features", "owner")
	writeFile(t, filepath.Join(ownerDir, filepath.FromSlash(wsManualSlot)), []byte(slotBytes))
	writeFile(t, filepath.Join(ownerDir, filepath.FromSlash(wsLegacySlot)), []byte(slotBytes))
	return ownerDir
}

func wsSlot(ownerDir, rel string) string {
	return filepath.Join(ownerDir, filepath.FromSlash(rel))
}

// wsAssertSlot fails unless the slot at rel is still a regular file
// holding want.
func wsAssertSlot(t *testing.T, ownerDir, rel, want string) {
	t.Helper()
	path := wsSlot(ownerDir, rel)
	info, err := os.Lstat(path)
	if err != nil || !info.Mode().IsRegular() {
		t.Fatalf("slot %s: %v %v", rel, info, err)
	}
	if got := string(readFile(t, path)); got != want {
		t.Fatalf("slot %s changed: %q", rel, got)
	}
}

func wsAssertSlots(t *testing.T, ownerDir, want string) {
	t.Helper()
	wsAssertSlot(t, ownerDir, wsManualSlot, want)
	wsAssertSlot(t, ownerDir, wsLegacySlot, want)
}

func wsAssertAbsent(t *testing.T, path string) {
	t.Helper()
	if _, err := os.Lstat(path); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("%s exists or is unreadable: %v", path, err)
	}
}

func wsLink(t *testing.T, oldname, newname string) {
	t.Helper()
	if err := os.Remove(newname); err != nil && !errors.Is(err, fs.ErrNotExist) {
		t.Fatal(err)
	}
	if err := os.Link(oldname, newname); err != nil {
		t.Fatal(err)
	}
}

func wsSymlink(t *testing.T, oldname, newname string) {
	t.Helper()
	if err := os.Symlink(oldname, newname); err != nil {
		t.Fatal(err)
	}
}

func wsAliasMessage(target, kind string) string {
	return "receipt-slot-protected: " + target + " resolves to the " + kind + " receipt slot of feature owner" + wsTail
}

// wsWantAlias fails unless err carries the policy refusal for target
// reaching kind's slot of feature owner, with exactly that message.
func wsWantAlias(t *testing.T, err error, target, kind string) {
	t.Helper()
	p, ok := recipereceipt.AsSlotProtectedError(err)
	if !ok || p.Err != nil || p.Exit() != recipereceipt.ExitPolicy || !p.Alias || p.Feature != "owner" || p.Kind != kind || p.Target != target {
		t.Fatalf("want %s alias refusal for %s, got %#v (%v)", kind, target, p, err)
	}
	if got, want := p.Error(), wsAliasMessage(target, kind); got != want {
		t.Fatalf("message:\n got %q\nwant %q", got, want)
	}
}

// wsWantUnresolved fails unless err carries the I/O refusal for target:
// protection could not be established, so the writer did not open it.
func wsWantUnresolved(t *testing.T, err error, target, reason string) {
	t.Helper()
	p, ok := recipereceipt.AsSlotProtectedError(err)
	if !ok || p.Err == nil || p.Exit() != recipereceipt.ExitIO || p.Target != target {
		t.Fatalf("want unresolved refusal for %s, got %#v (%v)", target, p, err)
	}
	wsWantUnresolvedMessage(t, p.Error(), target, reason)
}

func wsWantUnresolvedMessage(t *testing.T, msg, target, reason string) {
	t.Helper()
	if !strings.HasPrefix(msg, "receipt-slot-protected: cannot establish that "+target+" is not a recipe identity receipt slot: ") ||
		!strings.HasSuffix(msg, reason+"; ordinary writers refuse rather than open it") {
		t.Fatalf("message: %q", msg)
	}
}

const wsDangling = " is a dangling symbolic link"

// TestSlotProtectionRecipeRefusesWholeBeforeFirstOperation pins P1-3
// for direct recipe execution: when any operation's target reaches a
// slot of another feature, dry-run and execute refuse the whole recipe
// naming that operation, before the first operation runs.
func TestSlotProtectionRecipeRefusesWholeBeforeFirstOperation(t *testing.T) {
	for _, opType := range []string{"write-file", "replace-in-file", "append-file"} {
		t.Run(opType, func(t *testing.T) {
			s, ownerDir := wsOwnerStore(t, wsSlotBytes)
			alias := filepath.Join(s.Root, "notes.md")
			wsLink(t, wsSlot(ownerDir, wsManualSlot), alias)
			recipe := ApplyRecipe{Feature: "demo", Operations: []RecipeOperation{
				{Type: "write-file", Path: "first.txt", Content: "first\n"},
				{Type: opType, Path: "notes.md", Content: "appended", Search: "corrupted", Replace: "repaired"},
			}}
			want := "[" + opType + "] notes.md: " + wsAliasMessage("notes.md", receiptslot.ManualKind)
			err := CheckRecipeSlotTargets(s.Root, recipe)
			if err == nil || err.Error() != want {
				t.Fatalf("CheckRecipeSlotTargets: %v", err)
			}
			wsWantAlias(t, err, "notes.md", receiptslot.ManualKind)
			runs := map[string]func(*store.Store, string, ApplyRecipe) RecipeExecResult{
				"dry-run": DryRunRecipe,
				"execute": ExecuteRecipe,
				"operation": func(s *store.Store, slug string, r ApplyRecipe) RecipeExecResult {
					return executeRecipeWithOperation(s, slug, r, func(*store.Store, string, RecipeOperation) error {
						t.Fatal("a refused recipe reached an operation")
						return nil
					})
				},
			}
			for name, run := range runs {
				r := run(s, "demo", recipe)
				if r.Success || r.Operations != 2 || r.Applied != 0 || r.Skipped != 0 || len(r.Errors) != 1 || r.Errors[0] != want || len(r.Messages) != 0 || len(r.Warnings) != 0 {
					t.Fatalf("%s: %+v", name, r)
				}
			}
			wsAssertAbsent(t, filepath.Join(s.Root, "first.txt"))
			wsAssertSlots(t, ownerDir, wsSlotBytes)
			if !wsSameFile(t, alias, wsSlot(ownerDir, wsManualSlot)) {
				t.Fatal("the refused recipe replaced the alias")
			}

			// The same recipe runs once notes.md is an independent file.
			if err := os.Remove(alias); err != nil {
				t.Fatal(err)
			}
			writeFile(t, alias, []byte(wsSlotBytes))
			if r := ExecuteRecipe(s, "demo", recipe); !r.Success || r.Applied != 2 {
				t.Fatalf("control: %+v", r)
			}
			wsAssertSlots(t, ownerDir, wsSlotBytes)
		})
	}
}

// TestSlotProtectionRecipeSlotCheckFollowsPrecheck pins where the slot
// check sits in the executor: after the read-only preimage precheck,
// whose own refusals keep their diagnostics, and before the first
// operation. A matching preimage does not admit a write through a slot
// alias, and an operation the precheck does not inspect still refuses
// on a dangling link, named relative to the workspace.
func TestSlotProtectionRecipeSlotCheckFollowsPrecheck(t *testing.T) {
	s, ownerDir := wsOwnerStore(t, wsSlotBytes)
	wsLink(t, wsSlot(ownerDir, wsManualSlot), filepath.Join(s.Root, "notes.md"))
	wsSymlink(t, "missing.md", filepath.Join(s.Root, "dangle.md"))
	hash := recipeContentSHA256(wsSlotBytes)
	first := RecipeOperation{Type: "write-file", Path: "first.txt", Content: "first\n", PreimageHash: ptr("")}
	cases := []struct {
		name string
		op   RecipeOperation
		want string
	}{
		{"matching preimage through a slot alias",
			RecipeOperation{Type: "write-file", Path: "notes.md", Content: "replaced", PreimageHash: &hash},
			"[write-file] notes.md: " + wsAliasMessage("notes.md", receiptslot.ManualKind)},
		{"append through a dangling link",
			RecipeOperation{Type: "append-file", Path: "dangle.md", Content: "!"},
			"[append-file] dangle.md: receipt-slot-protected: cannot establish that dangle.md is not a recipe identity receipt slot: dangle.md" +
				wsDangling + "; ordinary writers refuse rather than open it"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			recipe := ApplyRecipe{Feature: "demo", Operations: []RecipeOperation{first, tc.op}}
			if pre := runWriteFilePreimagePrecheck(s, recipe); len(pre.Errors) != 0 || len(pre.Warnings) != 0 {
				t.Fatalf("the precheck does not admit the recipe: %+v", pre)
			}
			runs := map[string]func(*store.Store, string, ApplyRecipe) RecipeExecResult{"dry-run": DryRunRecipe, "execute": ExecuteRecipe}
			for name, run := range runs {
				r := run(s, "demo", recipe)
				if r.Success || r.Applied != 0 || len(r.Errors) != 1 || r.Errors[0] != tc.want || len(r.Messages) != 0 || len(r.Warnings) != 0 {
					t.Fatalf("%s: %+v", name, r)
				}
			}
			wsAssertAbsent(t, filepath.Join(s.Root, "first.txt"))
			wsAssertAbsent(t, filepath.Join(s.Root, "missing.md"))
			wsAssertSlots(t, ownerDir, wsSlotBytes)
		})
	}
}

func wsSameFile(t *testing.T, a, b string) bool {
	t.Helper()
	ai, err := os.Stat(a)
	if err != nil {
		t.Fatal(err)
	}
	bi, err := os.Stat(b)
	if err != nil {
		t.Fatal(err)
	}
	return os.SameFile(ai, bi)
}

// TestSlotProtectionRecipeEnsureDirectoryOnSlotPath pins the single
// tolerated case: ensure-directory leaves an existing directory on a
// slot's path unchanged, so it runs. A write through that directory, a
// write naming the directory itself, an ensure-directory naming the
// slot file and one that would create a slot as a directory all refuse
// the whole recipe.
func TestSlotProtectionRecipeEnsureDirectoryOnSlotPath(t *testing.T) {
	s, ownerDir := wsOwnerStore(t, wsSlotBytes)
	wsSymlink(t, filepath.Join(ownerDir, "artifacts", "identity-receipts"), filepath.Join(s.Root, "receipts"))
	first := RecipeOperation{Type: "write-file", Path: "first.txt", Content: "first\n"}
	ensure := RecipeOperation{Type: "ensure-directory", Path: "receipts"}

	run := func(op RecipeOperation) RecipeExecResult {
		return ExecuteRecipe(s, "demo", ApplyRecipe{Feature: "demo", Operations: []RecipeOperation{first, ensure, op}})
	}
	dirMessage := "receipt-slot-protected: receipts is a directory on the path of the manual-recipe-acceptance receipt slot of feature owner" + wsTail
	for _, tc := range []struct {
		name string
		op   RecipeOperation
		want string
	}{
		{"write through the alias", RecipeOperation{Type: "write-file", Path: "receipts/manual-recipe-acceptance/current.json", Content: "{}"},
			wsAliasMessage("receipts/manual-recipe-acceptance/current.json", receiptslot.ManualKind)},
		{"write naming the directory", RecipeOperation{Type: "write-file", Path: "receipts", Content: "{}"}, dirMessage},
		{"ensure-directory naming the slot", RecipeOperation{Type: "ensure-directory", Path: "receipts/manual-recipe-acceptance/current.json"},
			wsAliasMessage("receipts/manual-recipe-acceptance/current.json", receiptslot.ManualKind)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := run(tc.op)
			want := "[" + tc.op.Type + "] " + tc.op.Path + ": " + tc.want
			if r.Success || r.Applied != 0 || len(r.Errors) != 1 || r.Errors[0] != want {
				t.Fatalf("%+v\nwant %q", r, want)
			}
			wsAssertAbsent(t, filepath.Join(s.Root, "first.txt"))
			wsAssertSlots(t, ownerDir, wsSlotBytes)
		})
	}

	// Creating the missing legacy slot as a directory is creating it.
	legacy := wsSlot(ownerDir, wsLegacySlot)
	if err := os.Remove(legacy); err != nil {
		t.Fatal(err)
	}
	op := RecipeOperation{Type: "ensure-directory", Path: "receipts/legacy-recipe-adoption/current.json"}
	want := "[ensure-directory] receipts/legacy-recipe-adoption/current.json: " + wsAliasMessage(op.Path, receiptslot.LegacyKind)
	if r := run(op); r.Success || r.Applied != 0 || len(r.Errors) != 1 || r.Errors[0] != want {
		t.Fatalf("would-create: %+v", r)
	}
	wsAssertAbsent(t, legacy)
	wsAssertAbsent(t, filepath.Join(s.Root, "first.txt"))

	// Control: ensure-directory on the existing directories runs and
	// changes nothing.
	r := ExecuteRecipe(s, "demo", ApplyRecipe{Feature: "demo", Operations: []RecipeOperation{
		ensure, {Type: "ensure-directory", Path: "receipts/manual-recipe-acceptance"}, {Type: "ensure-directory", Path: "receipts/legacy-recipe-adoption"},
	}})
	if !r.Success || r.Applied != 3 {
		t.Fatalf("control: %+v", r)
	}
	wsAssertSlot(t, ownerDir, wsManualSlot, wsSlotBytes)
	wsAssertAbsent(t, legacy)
}

// TestSlotProtectionShadowReplayRefusesWhole pins the verify replay:
// a shadow worktree lives inside the workspace, so a link in it can
// reach a live slot. The whole replay refuses before its first
// operation, naming the refused operation's 1-based index.
func TestSlotProtectionShadowReplayRefusesWhole(t *testing.T) {
	s, ownerDir := wsOwnerStore(t, wsSlotBytes)
	shadow := filepath.Join(s.Root, ".tpatch", "shadow", "demo-1")
	writeFile(t, filepath.Join(shadow, "a.txt"), []byte("a\n"))
	alias := filepath.Join(shadow, "notes.md")
	wsLink(t, wsSlot(ownerDir, wsManualSlot), alias)
	recipe := ApplyRecipe{Feature: "demo", Operations: []RecipeOperation{
		{Type: "write-file", Path: "a.txt", Content: "changed\n"},
		{Type: "append-file", Path: "notes.md", Content: "appended"},
	}}
	i, err := replayRecipeOpsInShadow(s.Root, shadow, "demo", recipe)
	target := ".tpatch/shadow/demo-1/notes.md"
	if want := "[append-file notes.md] " + wsAliasMessage(target, receiptslot.ManualKind); i != 2 || err == nil || err.Error() != want {
		t.Fatalf("replay: %d %v", i, err)
	}
	wsWantAlias(t, err, target, receiptslot.ManualKind)
	if got := string(readFile(t, filepath.Join(shadow, "a.txt"))); got != "a\n" {
		t.Fatalf("refused replay ran its first operation: %q", got)
	}
	wsAssertSlots(t, ownerDir, wsSlotBytes)

	if err := os.Remove(alias); err != nil {
		t.Fatal(err)
	}
	writeFile(t, alias, []byte("independent\n"))
	if i, err := replayRecipeOpsInShadow(s.Root, shadow, "demo", recipe); i != 0 || err != nil {
		t.Fatalf("control: %d %v", i, err)
	}
	if got := string(readFile(t, alias)); got != "independent\nappended" {
		t.Fatalf("control append: %q", got)
	}
	wsAssertSlots(t, ownerDir, wsSlotBytes)
}

// TestSlotProtectionResolverRefusesSlotAliases pins the conflict
// resolver's two writers: a resolved file whose shadow path reaches a
// slot, or would create one, is a provider-error outcome with nothing
// written, and the resolution report refuses an alias.
func TestSlotProtectionResolverRefusesSlotAliases(t *testing.T) {
	s, ownerDir := wsOwnerStore(t, wsSlotBytes)
	shadow := filepath.Join(s.Root, ".tpatch", "shadow", "demo-1")
	if err := os.MkdirAll(shadow, 0o755); err != nil {
		t.Fatal(err)
	}
	manual := wsSlot(ownerDir, wsManualSlot)
	wsLink(t, manual, filepath.Join(shadow, "notes.md"))
	wsSymlink(t, filepath.Join(ownerDir, "artifacts", "identity-receipts"), filepath.Join(shadow, "receipts"))
	legacyDir := filepath.Dir(wsSlot(ownerDir, wsLegacySlot))
	if err := os.RemoveAll(legacyDir); err != nil {
		t.Fatal(err)
	}

	prov := &scriptedProvider{responses: []string{"resolved\n", "resolved\n", "resolved\n"}}
	opts := ResolveOptions{MaxFileBytes: 1 << 20}
	in := ConflictInput{Base: []byte("base\n"), Ours: []byte("ours\n"), Theirs: []byte("theirs\n")}
	for _, tc := range []struct{ path, kind string }{
		{"notes.md", receiptslot.ManualKind},
		{"receipts/legacy-recipe-adoption/current.json", receiptslot.LegacyKind},
	} {
		in.Path = tc.path
		out := resolveOne(context.Background(), prov, provider.Config{}, in, s.Root, shadow, "", "", opts)
		want := "unsafe shadow path: " + wsAliasMessage(".tpatch/shadow/demo-1/"+tc.path, tc.kind)
		if out.Status != FileStatusProviderError || out.Error != want || out.Bytes != 0 || out.Validation != nil {
			t.Fatalf("%s: %+v\nwant %q", tc.path, out, want)
		}
	}
	wsAssertSlot(t, ownerDir, wsManualSlot, wsSlotBytes)
	wsAssertAbsent(t, legacyDir)

	report := filepath.Join(shadow, "resolution-report.md")
	wsLink(t, manual, report)
	err := writeResolutionReport(s.Root, shadow, &ResolveResult{SessionID: "session", Verdict: "blocked"})
	wsWantAlias(t, err, ".tpatch/shadow/demo-1/resolution-report.md", receiptslot.ManualKind)
	wsAssertSlot(t, ownerDir, wsManualSlot, wsSlotBytes)

	// Controls: an independent file in the same shadow resolves, and the
	// report writes once it no longer aliases the slot.
	in.Path = "independent.md"
	if out := resolveOne(context.Background(), prov, provider.Config{}, in, s.Root, shadow, "", "", opts); out.Status == FileStatusProviderError {
		t.Fatalf("control resolve: %+v", out)
	}
	if got := string(readFile(t, filepath.Join(shadow, "independent.md"))); got != "resolved\n" {
		t.Fatalf("control resolve wrote %q", got)
	}
	if err := os.Remove(report); err != nil {
		t.Fatal(err)
	}
	if err := writeResolutionReport(s.Root, shadow, &ResolveResult{SessionID: "session", Verdict: "blocked"}); err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(string(readFile(t, report)), "# Resolution Report\n") {
		t.Fatal("control report not written")
	}
	wsAssertSlot(t, ownerDir, wsManualSlot, wsSlotBytes)
}

// TestSlotProtectionDoctorD3FixRefusesSlotAliases pins doctor D3 --fix:
// neither the drifted asset it would replace nor the backup it would
// create may reach a slot. A dangling backup link would make the backup
// write create the slot it names, so it refuses as unresolved.
func TestSlotProtectionDoctorD3FixRefusesSlotAliases(t *testing.T) {
	var asset doctorSkillAsset
	for _, a := range doctorSkillAssets("") {
		if a.Dst == ".windsurfrules" {
			asset = a
		}
	}
	if asset.Src == "" {
		t.Fatal("windsurf asset not found")
	}
	drifted := "# tessera-patch local drift\n" + string(mustSkillBytes(t, asset.Src))
	s, ownerDir := wsOwnerStore(t, drifted)
	dst := filepath.Join(s.Root, asset.Dst)
	backup := BackupPathForOverwrite(dst)
	fix := func() DoctorReport {
		t.Helper()
		report, err := RunDoctor(s, DoctorOptions{Checks: []string{"D3"}, Fix: true})
		if err != nil {
			t.Fatal(err)
		}
		return report
	}

	wsLink(t, wsSlot(ownerDir, wsManualSlot), dst)
	report := fix()
	f := assertFinding(t, report, "D3", recipereceipt.CodeSlotProtected, "")
	if f.Severity != "error" || f.Path != ".windsurfrules" || f.Fixable || f.Message != wsAliasMessage(".windsurfrules", receiptslot.ManualKind) || report.Summary.Fixed != 0 {
		t.Fatalf("destination alias: %#v %#v", f, report.Summary)
	}
	wsAssertSlots(t, ownerDir, drifted)
	wsAssertAbsent(t, backup)

	// An independent drifted asset whose backup is a dangling link to
	// the missing legacy slot.
	if err := os.Remove(dst); err != nil {
		t.Fatal(err)
	}
	writeFile(t, dst, []byte(drifted))
	legacy := wsSlot(ownerDir, wsLegacySlot)
	if err := os.Remove(legacy); err != nil {
		t.Fatal(err)
	}
	wsSymlink(t, legacy, backup)
	report = fix()
	f = assertFinding(t, report, "D3", recipereceipt.CodeSlotProtected, "")
	if f.Severity != "error" || f.Path != ".windsurfrules" || f.Fixable {
		t.Fatalf("dangling backup: %#v", f)
	}
	wsWantUnresolvedMessage(t, f.Message, ".windsurfrules.orig", wsDangling)
	if report.Summary.Fixed != 0 || string(readFile(t, dst)) != drifted {
		t.Fatalf("dangling backup: %#v", report.Summary)
	}
	wsAssertAbsent(t, legacy)

	// Control: without the link the fix backs up and replaces.
	if err := os.Remove(backup); err != nil {
		t.Fatal(err)
	}
	report = fix()
	assertFinding(t, report, "D3", "stale-skill-asset-fixed", "")
	if got := string(readFile(t, backup)); got != drifted {
		t.Fatalf("control backup: %q", got)
	}
	wsAssertSlot(t, ownerDir, wsManualSlot, drifted)
	wsAssertAbsent(t, legacy)
}

// TestSlotProtectionDoctorD4FixRefusesLockAlias pins doctor D4 --fix:
// an upstream.lock that is a second link to a slot is not normalized,
// and no backup is written.
func TestSlotProtectionDoctorD4FixRefusesLockAlias(t *testing.T) {
	_, s, sha := initDoctorD4GitRepo(t)
	legacyLock := "branch: \"origin/main\"\ncommit: \"" + sha + "\"\nremote: \"origin\"\nurl: \"\"\n"
	ownerDir := wsAddOwner(t, s, legacyLock)
	lock := s.UpstreamLockPath()
	wsLink(t, wsSlot(ownerDir, wsManualSlot), lock)
	report, err := RunDoctor(s, DoctorOptions{Checks: []string{"D4"}, Fix: true})
	if err != nil {
		t.Fatal(err)
	}
	f := assertFinding(t, report, "D4", recipereceipt.CodeSlotProtected, "")
	if f.Severity != "error" || f.Path != ".tpatch/upstream.lock" || f.Fixable || f.Message != wsAliasMessage(".tpatch/upstream.lock", receiptslot.ManualKind) || report.Summary.Fixed != 0 {
		t.Fatalf("lock alias: %#v %#v", f, report.Summary)
	}
	wsAssertSlots(t, ownerDir, legacyLock)
	wsAssertAbsent(t, BackupPathForOverwrite(lock))

	if err := os.Remove(lock); err != nil {
		t.Fatal(err)
	}
	writeDoctorD4Lock(t, s, legacyLock)
	report, err = RunDoctor(s, DoctorOptions{Checks: []string{"D4"}, Fix: true})
	if err != nil {
		t.Fatal(err)
	}
	if report.Summary.Fixed != 1 || report.Summary.Errors != 0 {
		t.Fatalf("control: %#v %#v", report.Summary, report.Findings)
	}
	wsAssertSlots(t, ownerDir, legacyLock)
}

// TestSlotProtectionLocalGitignoreRule pins both .gitignore writers: an
// existing .gitignore that is a second link to a slot is not appended
// to, and a dangling .gitignore link, which the create branch reads as
// absent, is not written through.
func TestSlotProtectionLocalGitignoreRule(t *testing.T) {
	t.Run("append", func(t *testing.T) {
		s, ownerDir := wsOwnerStore(t, wsSlotBytes)
		gitignore := filepath.Join(s.Root, ".gitignore")
		wsLink(t, wsSlot(ownerDir, wsManualSlot), gitignore)
		status, err := EnsureLocalGitignoreRuleStatus(s.Root)
		if status != LocalIgnoreAlreadyPresent {
			t.Fatalf("status = %v", status)
		}
		wsWantAlias(t, err, ".gitignore", receiptslot.ManualKind)
		wsAssertSlots(t, ownerDir, wsSlotBytes)

		if err := os.Remove(gitignore); err != nil {
			t.Fatal(err)
		}
		writeFile(t, gitignore, []byte(wsSlotBytes))
		if status, err := EnsureLocalGitignoreRuleStatus(s.Root); status != LocalIgnoreAppended || err != nil {
			t.Fatalf("control: %v %v", status, err)
		}
		wsAssertSlots(t, ownerDir, wsSlotBytes)
	})
	t.Run("create", func(t *testing.T) {
		s, ownerDir := wsOwnerStore(t, wsSlotBytes)
		gitignore := filepath.Join(s.Root, ".gitignore")
		if err := os.Remove(gitignore); err != nil && !errors.Is(err, fs.ErrNotExist) {
			t.Fatal(err)
		}
		legacy := wsSlot(ownerDir, wsLegacySlot)
		if err := os.Remove(legacy); err != nil {
			t.Fatal(err)
		}
		wsSymlink(t, legacy, gitignore)
		status, err := EnsureLocalGitignoreRuleStatus(s.Root)
		if status != LocalIgnoreAlreadyPresent {
			t.Fatalf("status = %v", status)
		}
		wsWantUnresolved(t, err, ".gitignore", wsDangling)
		wsAssertAbsent(t, legacy)

		if err := os.Remove(gitignore); err != nil {
			t.Fatal(err)
		}
		if status, err := EnsureLocalGitignoreRuleStatus(s.Root); status != LocalIgnoreCreated || err != nil {
			t.Fatalf("control: %v %v", status, err)
		}
		wsAssertSlot(t, ownerDir, wsManualSlot, wsSlotBytes)
		wsAssertAbsent(t, legacy)
	})
}

// TestSlotProtectionReconcileUpstreamLockSkipsAlias pins the reconcile
// lock update, which has no error return: it warns and leaves a lock
// that is a second link to a slot unchanged.
func TestSlotProtectionReconcileUpstreamLockSkipsAlias(t *testing.T) {
	_, s, sha := initDoctorD4GitRepo(t)
	ownerDir := wsAddOwner(t, s, wsSlotBytes)
	lock := s.UpstreamLockPath()
	wsLink(t, wsSlot(ownerDir, wsManualSlot), lock)
	update := func() string {
		t.Helper()
		out, _ := rgaS4CaptureCoverageStderr(t, func() error {
			updateUpstreamLock(s, "origin/main", sha)
			return nil
		})
		return out
	}
	if got, want := update(), "warning: tpatch reconcile could not update upstream.lock: "+wsAliasMessage(".tpatch/upstream.lock", receiptslot.ManualKind)+"\n"; got != want {
		t.Fatalf("stderr:\n got %q\nwant %q", got, want)
	}
	wsAssertSlots(t, ownerDir, wsSlotBytes)

	if err := os.Remove(lock); err != nil {
		t.Fatal(err)
	}
	if got := update(); got != "" {
		t.Fatalf("control stderr: %q", got)
	}
	if !strings.Contains(string(readFile(t, lock)), "commit: \""+sha+"\"") {
		t.Fatal("control lock not written")
	}
	wsAssertSlots(t, ownerDir, wsSlotBytes)
}
