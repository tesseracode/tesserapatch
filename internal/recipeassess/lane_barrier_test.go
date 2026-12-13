//go:build darwin || linux

package recipeassess

import (
	"fmt"
	"os"
	"syscall"
	"testing"

	"github.com/tesseracode/tesserapatch/internal/recipereceipt"
)

// The assessment snapshot and the portable workspace barrier share one
// #19 lane classifier, so every lane shape refuses identically in both:
// same code and exit, and the same detail below the lane root.
func TestAssessLaneBarrierParity(t *testing.T) {
	const receipts = recipereceipt.RecipeLaneRoot + "/"
	link := func(f *fixture, target, rel string) {
		f.mkdir(target)
		if err := os.Symlink(f.path(target), f.path(rel)); err != nil {
			t.Skipf("symlinks unavailable: %v", err)
		}
	}
	for _, tc := range []struct {
		name       string
		setup      func(*fixture)
		sameDetail bool
	}{
		{name: "clean"},
		{name: "empty lane", setup: func(f *fixture) { f.mkdir(receipts + "demo/recipe-txn") }},
		{name: "journal", setup: func(f *fixture) { f.write(receipts+"demo/recipe-txn/journal.json", "{}") }, sameDetail: true},
		{name: "journal on another slug", setup: func(f *fixture) { f.write(receipts+"other/recipe-txn/journal.json", "{}") }, sameDetail: true},
		{name: "two journals", setup: func(f *fixture) {
			f.write(receipts+"alpha/recipe-txn/journal.json", "{}")
			f.write(receipts+"demo/recipe-txn/journal.json", "{}")
		}, sameDetail: true},
		{name: "journal plus temporary", setup: func(f *fixture) {
			f.write(receipts+"demo/recipe-txn/journal.json", "{}")
			f.write(receipts+"demo/recipe-txn/journal.json.tmp", "")
		}, sameDetail: true},
		{name: "unknown lane entry", setup: func(f *fixture) { f.write(receipts+"demo/other", "") }, sameDetail: true},
		{name: "non-slug lane", setup: func(f *fixture) { f.mkdir(receipts + "Bad Lane") }, sameDetail: true},
		{name: "file lane", setup: func(f *fixture) { f.write(receipts+"demo", "") }, sameDetail: true},
		{name: "file recipe-txn", setup: func(f *fixture) { f.write(receipts+"demo/recipe-txn", "") }, sameDetail: true},
		{name: "linked lane", setup: func(f *fixture) {
			f.mkdir(receipts)
			link(f, "elsewhere/recipe-txn", receipts+"demo")
		}, sameDetail: true},
		{name: "directory journal", setup: func(f *fixture) { f.mkdir(receipts + "demo/recipe-txn/journal.json") }, sameDetail: true},
		{name: "FIFO journal", setup: func(f *fixture) {
			f.mkdir(receipts + "demo/recipe-txn")
			if err := syscall.Mkfifo(f.path(receipts+"demo/recipe-txn/journal.json"), 0o600); err != nil {
				t.Fatal(err)
			}
		}, sameDetail: true},
		{name: "linked journal", setup: func(f *fixture) {
			f.write("elsewhere/journal.json", "{}")
			f.mkdir(receipts + "demo/recipe-txn")
			if err := os.Symlink(f.path("elsewhere/journal.json"), f.path(receipts+"demo/recipe-txn/journal.json")); err != nil {
				t.Skipf("symlinks unavailable: %v", err)
			}
		}, sameDetail: true},
		{name: "ten journals", setup: func(f *fixture) {
			for i := 10; i >= 1; i-- {
				f.write(fmt.Sprintf("%slane-%02d/recipe-txn/journal.json", receipts, i), "{}")
			}
		}, sameDetail: true},
		{name: "least conflict by detail", setup: func(f *fixture) {
			f.write(receipts+"zeta/unknown", "")
			f.write(receipts+"alpha/recipe-txn/journal.json.tmp", "")
			f.mkdir(receipts + "Bad Lane")
		}, sameDetail: true},
		{name: "control characters in names", setup: func(f *fixture) {
			f.mkdir(receipts + "bad\nlane\u202e")
			f.write(receipts+"demo/x\x1b[0my", "")
		}, sameDetail: true},
		{name: "file lane root", setup: func(f *fixture) { f.write(recipereceipt.RecipeLaneRoot, "") }},
		{name: "linked lane root", setup: func(f *fixture) {
			f.mkdir(".tpatch/local")
			link(f, "elsewhere", recipereceipt.RecipeLaneRoot)
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newFixture(t)
			if tc.setup != nil {
				tc.setup(f)
			}
			rep := f.run(ActionAssess)
			err := recipereceipt.CheckPendingRecipeLanes(f.root)
			if rep.Result != ResultBlocked {
				if err != nil {
					t.Fatalf("assessment %s but barrier refuses: %v", rep.Result, err)
				}
				return
			}
			b, ok := recipereceipt.AsBarrierError(err)
			if !ok {
				t.Fatalf("assessment blocked %+v but barrier returned %v", rep.Blocker, err)
			}
			if string(b.Refusal.Code) != rep.Blocker.Code || b.Refusal.Exit != rep.Exit {
				t.Fatalf("barrier %s/%d, assessment %s/%d", b.Refusal.Code, b.Refusal.Exit, rep.Blocker.Code, rep.Exit)
			}
			if tc.sameDetail && b.Refusal.Detail != rep.Blocker.Detail {
				t.Fatalf("barrier detail %q, assessment %q", b.Refusal.Detail, rep.Blocker.Detail)
			}
		})
	}
}
