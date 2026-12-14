//go:build (darwin && !ios) || (linux && !android)

package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCorrectBindingsMutualBarrier(t *testing.T) {
	for _, lane := range []string{"demo/recipe-txn", "other/binding-correction", "demo/binding-correction", "demo/unknown"} {
		t.Run(lane, func(t *testing.T) {
			dir, root := cbFixture(t)
			p := filepath.Join(root, ".tpatch/local/identity-receipts", lane, "journal.json")
			spWrite(t, p, "{}")
			if lane == "demo/binding-correction" {
				for _, args := range [][]string{{"record", "demo"}, {"feature", "deps", "demo"}} {
					t.Run(strings.Join(args, "-"), func(t *testing.T) {
						out, stderr, code := cbRun(t, dir, append(args, "--path", root)...)
						if code != 2 || !strings.Contains(out+stderr, "recovery-required") {
							t.Fatalf("ordinary command %v passed its own pending lane: %d %s\n%s", args, code, stderr, out)
						}
					})
				}
			}
			for _, args := range [][]string{
				{"status"},
				{"feature", "patch", "correct-bindings", "demo", "--json"},
				{"feature", "patch", "correct-bindings", "other", "--json"},
				{"recipe", "assess", "demo", "--manual", "--json"},
			} {
				out, stderr, code := cbRun(t, dir, append(args, "--path", root)...)
				want := "recovery-"
				if lane == "other/binding-correction" && args[0] == "feature" && args[3] == "other" {
					want = "feature-absent"
				}
				if code != 2 || !strings.Contains(out+stderr, want) {
					t.Fatalf("%v: %d %s\n%s", args, code, stderr, out)
				}
				if lane == "demo/binding-correction" && args[0] == "feature" && args[3] == "demo" && !strings.Contains(out, "schema_version") {
					t.Fatal("own lane was not admitted to strict inspection")
				}
			}
		})
	}
}

func TestCorrectBindingsEmptyLaneOtherCommands(t *testing.T) {
	dir, root := cbFixture(t)
	p := filepath.Join(root, ".tpatch/local/identity-receipts/other/binding-correction")
	if err := os.MkdirAll(p, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{{"status"}, {"feature", "patch", "correct-bindings", "demo", "--json"}} {
		out, stderr, code := cbRun(t, dir, append(args, "--path", root)...)
		if code != 0 || !strings.Contains(out+stderr, "empty-lane") {
			t.Fatalf("%v: %d %s\n%s", args, code, stderr, out)
		}
	}
}

func TestCorrectBindingsSlotEditRefuses(t *testing.T) {
	const slot = "artifacts/identity-receipts/same-byte-binding-correction/1.json"
	for _, alias := range []string{slot, "artifacts/alias.md"} {
		t.Run(alias, func(t *testing.T) {
			dir, root := cbFixture(t)
			final := filepath.Join(root, ".tpatch/features/demo", slot)
			spWrite(t, final, "unchanged")
			if alias != slot {
				if err := os.Link(final, filepath.Join(root, ".tpatch/features/demo", alias)); err != nil {
					t.Fatal(err)
				}
			}
			marker := spEditor(t)
			out, stderr, code := cbRun(t, dir, "edit", "demo", alias, "--path", root)
			if code != 2 || !strings.Contains(stderr, "receipt-slot-protected") {
				t.Fatalf("edit: %d %s\n%s", code, stderr, out)
			}
			if _, err := os.Stat(marker); !os.IsNotExist(err) {
				t.Fatalf("editor launched: %v", err)
			}
		})
	}
}
