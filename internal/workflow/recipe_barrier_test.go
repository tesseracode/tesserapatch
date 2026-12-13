package workflow

import (
	"context"
	"fmt"
	"go/build/constraint"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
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

// Each listed exported consumer, reached by a direct caller without CLI
// dispatch, refuses a pending or unrecognized #19 lane on any slug
// before any rule that reads the workspace and before any side effect
// (ADR-013 A7.3). Invocation rules that read no workspace state keep
// their released diagnostics first (TestRecipeBarrierLibraryInvocationFirst).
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
		{"RunVerify A6 option run", func(s *store.Store) error {
			_, err := RunVerify(s, "demo", VerifyOptions{NoWrite: true, Closure: ClosureOptions{WalkLimit: 3}})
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
				code := tc.code
				if !recipeBarrierNativeLanes(t) {
					code = recipereceipt.CodeWorkspaceUnsafe
				}
				if !strings.HasPrefix(fmt.Sprint(err), string(code)+": ") {
					t.Fatalf("want %s refusal first, got %v", code, err)
				}
				if after := recipeBarrierImage(t, s.Root); after != before {
					t.Fatalf("refused consumer changed the workspace:\nbefore:\n%s\nafter:\n%s", before, after)
				}
			})
		}
	}
	// A clean or absent lane is not a barrier, except that an unqualified
	// host refuses any present lane root unread.
	for _, lane := range []string{"", "clean"} {
		s := recipeBarrierStore(t, "demo", lane)
		if lane == "clean" && !recipeBarrierNativeLanes(t) {
			_, err := RunDoctor(s, DoctorOptions{DryRun: true})
			if b, ok := recipereceipt.AsBarrierError(err); !ok || b.Refusal.Error() != recipeBarrierPortable {
				t.Fatalf("lane %q: doctor %v", lane, err)
			}
			continue
		}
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
	code := recipereceipt.CodeRecoveryRequired
	if !recipeBarrierNativeLanes(t) {
		code = recipereceipt.CodeWorkspaceUnsafe
	}
	b, ok := recipereceipt.AsBarrierError(err)
	if !ok || b.Refusal.Code != code || b.Refusal.Exit != recipereceipt.ExitPolicy {
		t.Fatalf("want typed barrier, got %T %v", err, err)
	}
	if checkRecipeBarrier(nil) != nil {
		t.Fatal("nil store refused")
	}
}

// recipeBarrierPortable is the refusal on a host whose lane reads are
// not qualified: a present lane root refuses without being read.
const recipeBarrierPortable = "workspace-unsafe: " + recipereceipt.RecipeLaneRoot + " cannot be inspected safely on this host"

// recipeBarrierNativeLanes reports whether the running host satisfies
// the //go:build line of the source that qualifies native lane reads,
// so these tests assert recipereceipt's own platform contract.
func recipeBarrierNativeLanes(t *testing.T) bool {
	t.Helper()
	const file = "../recipereceipt/lane_open_unix.go"
	src, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	line, _, _ := strings.Cut(string(src), "\n")
	line = strings.TrimRight(line, "\r")
	if !constraint.IsGoBuild(line) {
		t.Fatalf("%s: first line %q is not a //go:build line", file, line)
	}
	expr, err := constraint.Parse(line)
	if err != nil {
		t.Fatal(err)
	}
	goos := runtime.GOOS
	return expr.Eval(func(tag string) bool {
		return tag == goos || tag == runtime.GOARCH ||
			tag == "linux" && goos == "android" || tag == "darwin" && goos == "ios"
	})
}

func recipeResultError(r RecipeExecResult) error {
	if len(r.Errors) == 0 {
		return nil
	}
	return fmt.Errorf("%s", r.Errors[0])
}

// A verify invocation that could not read the workspace keeps its
// released diagnostic ahead of the barrier on a pending or unrecognized
// lane, returns no report and changes nothing (Amendment 6 D63; the
// A7.3 barrier gates otherwise valid calls, pinned above).
func TestRecipeBarrierLibraryInvocationFirst(t *testing.T) {
	start := []ClosureWalkStart{{Member: "demo", Commit: strings.Repeat("a", 40)}}
	cases := []struct {
		name string
		run  func(*store.Store) (any, error)
		want string
	}{
		{"RunVerify empty slug", func(s *store.Store) (any, error) {
			return RunVerify(s, " ", VerifyOptions{})
		}, "verify requires a feature slug"},
		{"RunVerify option without no-write", func(s *store.Store) (any, error) {
			return RunVerify(s, "demo", VerifyOptions{Closure: ClosureOptions{WalkLimit: 3}})
		}, ClosureNoWriteMessage},
		{"RunVerify start without no-write", func(s *store.Store) (any, error) {
			return RunVerify(s, "demo", VerifyOptions{Closure: ClosureOptions{WalkStarts: start}})
		}, ClosureNoWriteMessage},
		{"RunVerifyAll option without no-write", func(s *store.Store) (any, error) {
			return RunVerifyAll(s, VerifyOptions{Closure: ClosureOptions{TouchingLimit: 3}})
		}, ClosureNoWriteMessage},
		{"RunVerifyAll start", func(s *store.Store) (any, error) {
			return RunVerifyAll(s, VerifyOptions{NoWrite: true, Closure: ClosureOptions{WalkStarts: start}})
		}, ClosureStartWithAllMessage},
	}
	for _, c := range cases {
		for _, lane := range []string{"pending", "unrecognized"} {
			t.Run(c.name+"/"+lane, func(t *testing.T) {
				s := recipeBarrierStore(t, "other", lane)
				before := recipeBarrierImage(t, s.Root)
				report, err := c.run(s)
				if fmt.Sprint(err) != c.want {
					t.Fatalf("want %q first, got %v", c.want, err)
				}
				if _, ok := recipereceipt.AsBarrierError(err); ok {
					t.Fatal("invocation refusal is typed as a barrier")
				}
				switch r := report.(type) {
				case *VerifyReport:
					if r != nil {
						t.Fatal("refused invocation returned a report")
					}
				case *AggregateReport:
					if r != nil {
						t.Fatal("refused invocation returned a report")
					}
				}
				if after := recipeBarrierImage(t, s.Root); after != before {
					t.Fatalf("refused invocation changed the workspace:\nbefore:\n%s\nafter:\n%s", before, after)
				}
			})
		}
	}
}
