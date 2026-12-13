package store

import (
	"errors"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"testing"

	"github.com/tesseracode/tesserapatch/internal/receiptslot"
	"github.com/tesseracode/tesserapatch/internal/recipereceipt"
)

// TestGenericWritersRefuseReceiptSlots pins R6 for the direct artifact
// writers: no generic save API creates, modifies or replaces a receipt
// slot through its name or an alias, the slot bytes (including
// externally corrupted bytes) are never "repaired", and an independent
// decoy or ordinary artifact still writes.
func TestGenericWritersRefuseReceiptSlots(t *testing.T) {
	const slug = "demo"
	const manual = "identity-receipts/manual-recipe-acceptance/current.json"
	const legacy = "identity-receipts/legacy-recipe-adoption/current.json"
	writers := map[string]func(s *Store, rel string) error{
		"WriteArtifact":       func(s *Store, rel string) error { return s.WriteArtifact(slug, rel, "overwrite") },
		"WriteArtifactAtomic": func(s *Store, rel string) error { return s.WriteArtifactAtomic(slug, rel, "overwrite") },
		"WriteFeatureFile": func(s *Store, rel string) error {
			return s.WriteFeatureFile(slug, filepath.Join("artifacts", rel), "overwrite")
		},
	}
	for name, write := range writers {
		t.Run(name, func(t *testing.T) {
			root, err := filepath.EvalSymlinks(t.TempDir())
			if err != nil {
				t.Fatal(err)
			}
			s, err := Init(root)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := s.AddFeature(AddFeatureInput{Title: "demo", Slug: slug, Request: "demo"}); err != nil {
				t.Fatal(err)
			}
			art := s.featureArtifactsDir(slug)
			slot := filepath.Join(art, filepath.FromSlash(manual))
			if err := os.MkdirAll(filepath.Dir(slot), 0o755); err != nil {
				t.Fatal(err)
			}
			const corrupt = "external corruption, not a receipt"
			if err := os.WriteFile(slot, []byte(corrupt), 0o644); err != nil {
				t.Fatal(err)
			}
			if err := os.Symlink(filepath.FromSlash(manual), filepath.Join(art, "link.md")); err != nil {
				t.Skipf("symlinks unavailable: %v", err)
			}
			if err := os.Link(slot, filepath.Join(art, "hard.md")); err != nil {
				t.Skipf("hard links unavailable: %v", err)
			}
			// A case variant of the kind directory names the slot only where
			// this file system folds case there; elsewhere it is a distinct
			// file the reader never selects, and writing it is ordinary.
			const variant = "identity-receipts/MANUAL-recipe-acceptance/current.json"
			_, statErr := os.Stat(filepath.Join(art, filepath.FromSlash(variant)))
			folds := statErr == nil
			refused := []string{manual, legacy, "link.md", "hard.md"}
			if folds {
				refused = append(refused, variant)
			}
			for _, rel := range refused {
				err := write(s, rel)
				p, ok := recipereceipt.AsSlotProtectedError(err)
				if !ok {
					t.Fatalf("%s(%s) = %v, want a receipt-slot refusal", name, rel, err)
				}
				if p.Exit() != recipereceipt.ExitPolicy || errors.Unwrap(err) != nil {
					t.Fatalf("%s(%s) refusal %+v is not a policy refusal", name, rel, p)
				}
			}
			if !folds {
				if err := write(s, variant); err != nil {
					t.Fatalf("%s(%s) = %v; a case variant on a case-sensitive file system is a distinct file", name, variant, err)
				}
			}
			if got, err := os.ReadFile(slot); err != nil || string(got) != corrupt {
				t.Fatalf("manual slot = %q, %v; the corrupted bytes must stay as found", got, err)
			}
			if _, err := os.Lstat(filepath.Join(art, filepath.FromSlash(legacy))); !errors.Is(err, os.ErrNotExist) {
				t.Fatalf("absent legacy slot was created: %v", err)
			}
			if fi, err := os.Lstat(filepath.Join(art, "link.md")); err != nil || fi.Mode()&os.ModeSymlink == 0 {
				t.Fatalf("slot alias link.md was replaced: %v", err)
			}
			for _, rel := range []string{"spec-notes.md", "identity-receipts/other/current.json"} {
				if err := write(s, rel); err != nil {
					t.Fatalf("%s(%s) = %v, want an ordinary write", name, rel, err)
				}
			}
			decoy := filepath.Join(s.featureDir(slug), filepath.FromSlash(manual))
			if err := s.WriteFeatureFile(slug, filepath.FromSlash(manual), "decoy"); err != nil {
				t.Fatalf("feature-root decoy write = %v, want success", err)
			}
			if got, err := os.ReadFile(decoy); err != nil || string(got) != "decoy" {
				t.Fatalf("decoy = %q, %v", got, err)
			}
		})
	}
}

// TestFixedWritersRefuseReceiptSlotAliases is the shipped form of the
// review's fixed-writer admission probe (P1-2, P1-3), without a seam:
// every store writer with a fixed destination refuses before its first
// side effect when that destination, or the fixed temporary name it
// opens with O_TRUNC, is a hard or symbolic link to a receipt slot. The
// decision is the same whether the slot belongs to the caller's feature
// or to another one. The whole workspace is left byte-for-byte as found,
// and the same call reaches the ordinary write once the alias is gone.
func TestFixedWritersRefuseReceiptSlotAliases(t *testing.T) {
	const caller, other = "demo", "owner"
	const sessionID, summaryID = "cs_abcdef012345", "ctx_abcdef012345"
	saveStatus := func(t *testing.T, s *Store) func() error {
		st, err := s.LoadFeatureStatus(caller)
		if err != nil {
			t.Fatal(err)
		}
		return func() error { return s.SaveFeatureStatus(st) }
	}
	claims := func(_ *testing.T, s *Store) func() error {
		return func() error {
			return SaveClaims(s, ClaimsManifest{Version: ClaimsManifestVersion, Feature: caller})
		}
	}
	generations := func(t *testing.T, s *Store) func() error {
		m := PatchGenerationsManifest{Version: 1, Feature: caller, Generations: []PatchGeneration{}}
		if changed, err := AppendPatchGeneration(&m, sampleGeneration(caller, 1)); err != nil || !changed {
			t.Fatalf("AppendPatchGeneration changed=%v err=%v", changed, err)
		}
		return func() error { return SavePatchGenerations(s, m) }
	}
	evidence := func(_ *testing.T, s *Store) func() error {
		return func() error { return AppendReconcileEvidence(s, caller, sampleEvidence(caller)) }
	}
	revision := func(_ *testing.T, s *Store) func() error {
		return func() error { return AppendReconcileRevision(s, caller, sampleRevision(caller)) }
	}
	const batchID = "slot-control"
	pointer := func(_ *testing.T, s *Store) func() error {
		return func() error { return s.writeCurrentPointer(caller, CurrentPointer{CurrentBatchID: batchID}) }
	}
	writers := []struct {
		name    string
		target  func(s *Store) string
		prepare func(t *testing.T, s *Store) func() error
	}{
		{"RefreshFeaturesIndex", func(s *Store) string { return s.featuresIndexPath() },
			func(_ *testing.T, s *Store) func() error { return s.RefreshFeaturesIndex }},
		{"SaveConfig", func(s *Store) string { return s.configPath() },
			func(t *testing.T, s *Store) func() error {
				cfg, err := s.LoadConfig()
				if err != nil {
					t.Fatal(err)
				}
				return func() error { return s.SaveConfig(cfg) }
			}},
		{"SaveFeatureStatus", func(s *Store) string { return s.featureStatusPath(caller) }, saveStatus},
		// The index is checked before status.json is written, so a slot
		// alias at FEATURES.md leaves the status untouched too.
		{"SaveFeatureStatus/index", func(s *Store) string { return s.featuresIndexPath() }, saveStatus},
		{"SaveApplySession", func(s *Store) string { return filepath.Join(s.featureArtifactsDir(caller), "apply-session.json") },
			func(_ *testing.T, s *Store) func() error {
				return func() error { return s.SaveApplySession(caller, ApplySession{}) }
			}},
		{"SaveClaims", func(s *Store) string { return s.ClaimsPath(caller) }, claims},
		{"SaveClaims/tmp", func(s *Store) string { return s.ClaimsPath(caller) + ".tmp" }, claims},
		{"SavePatchGenerations", func(s *Store) string { return s.PatchGenerationsPath(caller) }, generations},
		{"SavePatchGenerations/tmp", func(s *Store) string { return s.PatchGenerationsPath(caller) + ".tmp" }, generations},
		{"AppendReconcileEvidence", func(s *Store) string { return s.ReconcileEvidencePath(caller) }, evidence},
		{"AppendReconcileEvidence/tmp", func(s *Store) string { return s.ReconcileEvidencePath(caller) + ".tmp" }, evidence},
		{"AppendReconcileRevision", func(s *Store) string { return s.ReconcileRevisionsPath(caller) }, revision},
		{"AppendReconcileRevision/tmp", func(s *Store) string { return s.ReconcileRevisionsPath(caller) + ".tmp" }, revision},
		{"SaveResources", func(s *Store) string { return s.ResourcesPath(caller) },
			func(_ *testing.T, s *Store) func() error {
				return func() error {
					return SaveResources(s, ResourcesManifest{Version: ResourcesManifestVersion, Feature: caller})
				}
			}},
		{"writeCurrentPointer", func(s *Store) string { return s.ResourceCurrentPath(caller) }, pointer},
		{"writeCurrentPointer/tmp", func(s *Store) string { return s.ResourceCurrentTempPath(caller) }, pointer},
		{"SaveSession", func(s *Store) string { return s.SessionManifestPath(caller, sessionID) },
			func(t *testing.T, s *Store) func() error {
				previous := sessionIgnoreVerifier
				sessionIgnoreVerifier = func(string, string) error { return nil }
				t.Cleanup(func() { sessionIgnoreVerifier = previous })
				return func() error {
					return s.SaveSession(Session{
						SchemaVersion: SessionSchemaVersion, ID: sessionID, Feature: caller,
						State: SessionActive, CaptureMode: SessionCaptureSummary,
						BaseCommit: "0123456789abcdef0123456789abcdef01234567",
					})
				}
			}},
		{"SaveContextSummary", func(s *Store) string { return s.FeatureContextSummaryPath(caller, summaryID) },
			func(_ *testing.T, s *Store) func() error {
				return func() error { return s.SaveContextSummary(ContextSummary{ID: summaryID, Feature: caller}) }
			}},
	}
	owners := []struct{ feature, kind string }{
		{other, receiptslot.ManualKind},
		{caller, receiptslot.LegacyKind},
	}
	for _, w := range writers {
		for _, owner := range owners {
			for _, link := range []string{"hard", "symbolic"} {
				t.Run(w.name+"/"+owner.feature+"/"+link, func(t *testing.T) {
					root, err := filepath.EvalSymlinks(t.TempDir())
					if err != nil {
						t.Fatal(err)
					}
					s, err := Init(root)
					if err != nil {
						t.Fatal(err)
					}
					for _, slug := range []string{caller, other} {
						if _, err := s.AddFeature(AddFeatureInput{Title: slug, Slug: slug, Request: slug}); err != nil {
							t.Fatal(err)
						}
					}
					slot := filepath.Join(s.featureDir(owner.feature), filepath.FromSlash(receiptslot.FeatureRelPath(owner.kind)))
					if err := os.MkdirAll(filepath.Dir(slot), 0o755); err != nil {
						t.Fatal(err)
					}
					const receipt = "receipt bytes the writer must not touch"
					if err := os.WriteFile(slot, []byte(receipt), 0o644); err != nil {
						t.Fatal(err)
					}
					call := w.prepare(t, s)
					target := w.target(s)
					if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
						t.Fatal(err)
					}
					if err := os.Remove(target); err != nil && !errors.Is(err, os.ErrNotExist) {
						t.Fatal(err)
					}
					if link == "hard" {
						err = os.Link(slot, target)
					} else {
						err = os.Symlink(slot, target)
					}
					if err != nil {
						t.Skipf("%s links unavailable: %v", link, err)
					}
					before := workspaceImage(t, root)

					err = call()
					p, ok := receiptslot.AsProtectedError(err)
					if !ok {
						t.Fatalf("%s through a %s link = %v, want a receipt-slot refusal", w.name, link, err)
					}
					rel, relErr := filepath.Rel(root, target)
					if relErr != nil {
						t.Fatal(relErr)
					}
					if p.Exit() != 2 || p.Err != nil || !p.Alias || p.Dir || p.Kind != owner.kind ||
						p.Feature != owner.feature || p.Target != filepath.ToSlash(rel) {
						t.Fatalf("%s refusal = %+v, want an alias policy refusal of %s for the %s slot of %s",
							w.name, p, filepath.ToSlash(rel), owner.kind, owner.feature)
					}
					if after := workspaceImage(t, root); !maps.Equal(before, after) {
						t.Fatalf("%s changed the workspace before refusing:\nbefore %v\nafter  %v", w.name, before, after)
					}

					if err := os.Remove(target); err != nil {
						t.Fatal(err)
					}
					err = call()
					if w.name == "writeCurrentPointer" || w.name == "writeCurrentPointer/tmp" {
						checkOrdinaryPointerWrite(t, s, caller, batchID, err)
					} else if err != nil {
						t.Fatalf("%s without the alias = %v, want success", w.name, err)
					}
					if got, err := os.ReadFile(slot); err != nil || string(got) != receipt {
						t.Fatalf("slot = %q, %v after the ordinary write", got, err)
					}
				})
			}
		}
	}
}

func checkOrdinaryPointerWrite(t *testing.T, s *Store, slug, batchID string, writeErr error) {
	t.Helper()
	var wantErr error
	if runtime.GOOS == "windows" {
		// The rename precedes the directory sync. Require the exact result
		// of syncing that directory independently, not just any I/O error.
		dir := s.ResourceCapturesDir(slug)
		wantErr = SyncDir(dir)
		var pe *fs.PathError
		if wantErr != nil && (!errors.As(wantErr, &pe) || pe.Op != "sync" || pe.Path != dir || !errors.Is(pe.Err, fs.ErrPermission)) {
			t.Fatalf("unexpected directory sync result: %v", wantErr)
		}
	}
	if !reflect.DeepEqual(writeErr, wantErr) {
		t.Fatalf("writeCurrentPointer without the alias = %v, want %v", writeErr, wantErr)
	}
	got, err := s.LoadCurrentPointer(slug)
	if err != nil || got.CurrentBatchID != batchID || got.Resources == nil || len(got.Resources) != 0 {
		t.Fatalf("ordinary pointer not published as written: %+v, %v", got, err)
	}
	if _, err := os.Lstat(s.ResourceCurrentTempPath(slug)); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("ordinary pointer temp remains after rename: %v", err)
	}
}

// workspaceImage records every entry under root with its mode and its
// link target or bytes, so any write, replacement, creation or removal
// shows up as a difference.
func workspaceImage(t *testing.T, root string) map[string]string {
	t.Helper()
	image := map[string]string{}
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		info, err := os.Lstat(path)
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		entry := info.Mode().String()
		switch {
		case info.Mode()&os.ModeSymlink != 0:
			dest, err := os.Readlink(path)
			if err != nil {
				return err
			}
			entry += " -> " + dest
		case info.Mode().IsRegular():
			data, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			entry += " " + string(data)
		}
		image[filepath.ToSlash(rel)] = entry
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return image
}
