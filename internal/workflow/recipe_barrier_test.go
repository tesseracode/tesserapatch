package workflow

import (
	"context"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/tesseracode/tesserapatch/internal/provider"
	"github.com/tesseracode/tesserapatch/internal/recipereceipt"
	"github.com/tesseracode/tesserapatch/internal/store"
)

// recipeBarrierStore is a workspace whose #19 lane for laneSlug is set
// up by lane: "" leaves no lane at all, "clean" an empty recipe-txn,
// "pending" a journal and "unrecognized" an unknown entry.
func recipeBarrierStore(t *testing.T, laneSlug, lane string) *store.Store {
	t.Helper()
	s, err := store.Init(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.AddFeature(store.AddFeatureInput{Title: "demo", Slug: "demo", Request: "demo"}); err != nil {
		t.Fatal(err)
	}
	txn := filepath.Join(s.Root, filepath.FromSlash(recipereceipt.RecipeLaneRoot), laneSlug, "recipe-txn")
	if lane == "" {
		return s
	}
	if err := os.MkdirAll(txn, 0o755); err != nil {
		t.Fatal(err)
	}
	switch lane {
	case "pending":
		err = os.WriteFile(filepath.Join(txn, "journal.json"), []byte("{}"), 0o600)
	case "unrecognized":
		err = os.WriteFile(filepath.Join(txn, "journal.json.tmp"), nil, 0o600)
	}
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func recipeBarrierImage(t *testing.T, root string) string {
	t.Helper()
	var rows []string
	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		info, err := os.Lstat(p)
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(root, p)
		row := fmt.Sprintf("%s %v", filepath.ToSlash(rel), info.Mode())
		if !info.IsDir() {
			data, err := os.ReadFile(p)
			if err != nil {
				return err
			}
			row += " " + string(data)
		}
		rows = append(rows, row)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	sort.Strings(rows)
	return strings.Join(rows, "\n")
}

// Every exported consumer that a direct caller can reach without CLI
// dispatch refuses a pending or unrecognized #19 lane, on any slug,
// before any other rule and before any side effect (ADR-013 A7.3).
func TestRecipeBarrierLibraryConsumers(t *testing.T) {
	recipe := ApplyRecipe{Feature: "demo", Operations: []RecipeOperation{{Type: "write-file", Path: "barrier.txt", Content: "x\n"}}}
	consumers := []struct {
		name string
		run  func(*store.Store) error
	}{
		{"RunImplement", func(s *store.Store) error {
			return RunImplement(context.Background(), s, "demo", nil, provider.Config{})
		}},
		{"DryRunRecipe", func(s *store.Store) error { return recipeResultError(DryRunRecipe(s, "demo", recipe)) }},
		{"ExecuteRecipe", func(s *store.Store) error { return recipeResultError(ExecuteRecipe(s, "demo", recipe)) }},
		{"RunVerify", func(s *store.Store) error {
			_, err := RunVerify(s, "demo", VerifyOptions{})
			return err
		}},
		{"RunVerify A6 without no-write", func(s *store.Store) error {
			_, err := RunVerify(s, "demo", VerifyOptions{Closure: ClosureOptions{WalkLimit: 3}})
			return err
		}},
		{"RunVerifyAll", func(s *store.Store) error {
			_, err := RunVerifyAll(s, VerifyOptions{NoWrite: true})
			return err
		}},
		{"RunReconcile", func(s *store.Store) error {
			_, err := RunReconcile(context.Background(), s, []string{"demo"}, "HEAD", nil, provider.Config{}, ReconcileOptions{})
			return err
		}},
		{"RunDoctor", func(s *store.Store) error {
			_, err := RunDoctor(s, DoctorOptions{DryRun: true})
			return err
		}},
	}
	for _, c := range consumers {
		for _, tc := range []struct {
			slug, lane string
			code       recipereceipt.Code
		}{
			{"demo", "pending", recipereceipt.CodeRecoveryRequired},
			{"other", "pending", recipereceipt.CodeRecoveryRequired},
			{"demo", "unrecognized", recipereceipt.CodeRecoveryConflict},
		} {
			t.Run(c.name+"/"+tc.slug+"-"+tc.lane, func(t *testing.T) {
				s := recipeBarrierStore(t, tc.slug, tc.lane)
				before := recipeBarrierImage(t, s.Root)
				err := c.run(s)
				if !strings.HasPrefix(fmt.Sprint(err), string(tc.code)+": ") {
					t.Fatalf("want %s refusal first, got %v", tc.code, err)
				}
				if after := recipeBarrierImage(t, s.Root); after != before {
					t.Fatalf("refused consumer changed the workspace:\nbefore:\n%s\nafter:\n%s", before, after)
				}
			})
		}
	}
	// A clean or absent lane is not a barrier.
	for _, lane := range []string{"", "clean"} {
		s := recipeBarrierStore(t, "demo", lane)
		if err := DryRunRecipe(s, "demo", recipe).Errors; len(err) != 0 && strings.Contains(err[0], "recovery-") {
			t.Fatalf("lane %q refused: %v", lane, err)
		}
		if _, err := RunDoctor(s, DoctorOptions{DryRun: true}); err != nil {
			t.Fatalf("lane %q: doctor %v", lane, err)
		}
	}
}

// The typed refusal survives the error-returning consumers unchanged,
// so a CLI caller can map its exit.
func TestRecipeBarrierLibraryTyped(t *testing.T) {
	s := recipeBarrierStore(t, "demo", "pending")
	_, err := RunVerify(s, "demo", VerifyOptions{})
	b, ok := recipereceipt.AsBarrierError(err)
	if !ok || b.Refusal.Code != recipereceipt.CodeRecoveryRequired || b.Refusal.Exit != recipereceipt.ExitPolicy {
		t.Fatalf("want typed barrier, got %T %v", err, err)
	}
	if checkRecipeBarrier(nil) != nil {
		t.Fatal("nil store refused")
	}
}

func recipeResultError(r RecipeExecResult) error {
	if len(r.Errors) == 0 {
		return nil
	}
	return fmt.Errorf("%s", r.Errors[0])
}
