package store

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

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
			for _, rel := range []string{manual, legacy, "link.md", "hard.md", "identity-receipts/MANUAL-recipe-acceptance/current.json"} {
				err := write(s, rel)
				p, ok := recipereceipt.AsSlotProtectedError(err)
				if !ok {
					t.Fatalf("%s(%s) = %v, want a receipt-slot refusal", name, rel, err)
				}
				if p.Exit() != recipereceipt.ExitPolicy || errors.Unwrap(err) != nil {
					t.Fatalf("%s(%s) refusal %+v is not a policy refusal", name, rel, p)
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
