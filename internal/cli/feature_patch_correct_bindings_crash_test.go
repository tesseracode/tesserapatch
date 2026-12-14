//go:build (darwin && !ios) || (linux && !android)

package cli

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	_ "unsafe"
)

// These aliases use receiptpub's existing failure seams at the CLI boundary.
//
//go:linkname cbBoundaryHook github.com/tesseracode/tesserapatch/internal/receiptpub.boundaryHook
var cbBoundaryHook func(string) error

type cbFSInfo struct {
	Name      string
	Dev       uint64
	Supported bool
}

//go:linkname cbStatfsFault github.com/tesseracode/tesserapatch/internal/receiptpub.statfsFault
var cbStatfsFault func(string, cbFSInfo, error) (cbFSInfo, error)

func TestCorrectBindingsUnsupportedPublicationZeroWrite(t *testing.T) {
	dir, root := cbFixture(t)
	plan := cbPreviewPlan(t, dir, root)
	cbStatfsFault = func(_ string, info cbFSInfo, _ error) (cbFSInfo, error) {
		info.Name, info.Supported = "unqualified", false
		return info, nil
	}
	t.Cleanup(func() { cbStatfsFault = nil })
	out, stderr, code := cbRun(t, dir, "feature", "patch", "correct-bindings", "demo", "--json", "--path", root, "--accept", plan)
	if code != 2 || !strings.Contains(out, "unsupported-filesystem") {
		t.Fatalf("unsupported: %d %s\n%s", code, stderr, out)
	}
}

func cbCrash(t *testing.T, root, plan, point string) {
	t.Helper()
	cbBoundaryHook = func(p string) error {
		if p == point {
			return errors.New("C2b injected crash at " + point)
		}
		return nil
	}
	t.Cleanup(func() { cbBoundaryHook = nil })
	out, stderr, code := runCmdExit("feature", "patch", "correct-bindings", "demo", "--json", "--path", root, "--accept", plan)
	cbBoundaryHook = nil
	if code == 0 || !strings.Contains(out+stderr, "C2b injected crash") {
		t.Fatalf("crash %s: %d %s\n%s", point, code, stderr, out)
	}
}

func TestCorrectBindingsCrashRecovery(t *testing.T) {
	for _, point := range []string{
		"stage-created", "stage-written", "stage-synced", "prepared-temp-synced",
		"prepared-linked", "prepared-renamed", "prepared-dir-synced", "revalidated",
		"linked", "final-rechecked", "final-synced", "final-dir-synced",
		"installed-temp-synced", "installed-renamed", "installed-dir-synced",
		"stage-removed", "stage-removal-synced", "journal-removed", "journal-removal-synced", "lane-removed",
	} {
		t.Run(point, func(t *testing.T) {
			dir, root := cbFixture(t)
			plan := cbPreviewPlan(t, dir, root)
			cbCrash(t, root, plan, point)
			args := []string{"feature", "patch", "correct-bindings", "demo", "--json", "--path", root, "--accept", plan}
			prejournal := point == "stage-created" || point == "stage-written" || point == "stage-synced" || point == "prepared-temp-synced"
			var out, stderr string
			var code int
			if prejournal {
				out, stderr, code = cbRun(t, dir, args...)
				if code != 2 {
					t.Fatalf("unowned residue: %d %s\n%s", code, stderr, out)
				}
				return
			}
			out, stderr, code = runCmdExit(args...)
			if code != 0 {
				t.Fatalf("recover: %d %s\n%s", code, stderr, out)
			}
			result := raJSON(t, out)["result"]
			switch point {
			case "prepared-linked", "prepared-renamed", "prepared-dir-synced", "revalidated":
				if result != "accepted" {
					t.Fatalf("resume: %s", out)
				}
			default:
				if result == "accepted" {
					t.Fatalf("cleanup/no-op reported acceptance: %s", out)
				}
			}
			out, stderr, code = cbRun(t, dir, args...)
			if code != 0 || raJSON(t, out)["result"] != "already-published" {
				t.Fatalf("clean rerun: %d %s\n%s", code, stderr, out)
			}
		})
	}
}

func TestCorrectBindingsPreparedDiscardAndConflicts(t *testing.T) {
	for _, which := range []string{"discard", "changed input", "installed absent", "final present", "foreign journal", "foreign final"} {
		t.Run(which, func(t *testing.T) {
			dir, root := cbFixture(t)
			plan := cbPreviewPlan(t, dir, root)
			point := "prepared-dir-synced"
			if which == "installed absent" || which == "final present" || which == "foreign final" {
				point = "installed-dir-synced"
			}

			cbCrash(t, root, plan, point)
			final := filepath.Join(root, ".tpatch/features/demo/artifacts/identity-receipts/same-byte-binding-correction/1.json")
			switch which {
			case "changed input":
				if err := os.WriteFile(filepath.Join(root, ".tpatch/config.yaml"), []byte("features_dependencies: true\n# drift\n"), 0o644); err != nil {
					t.Fatal(err)
				}
			case "installed absent":
				if err := os.Remove(final); err != nil {
					t.Fatal(err)
				}
			case "foreign final":
				if err := os.WriteFile(final, []byte("{}\n"), 0o644); err != nil {
					t.Fatal(err)
				}
			case "foreign journal":
				if err := os.WriteFile(filepath.Join(root, ".tpatch/local/identity-receipts/demo/binding-correction/journal.json"), []byte("{}\n"), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			mode := "--accept"
			if which == "discard" || which == "final present" {
				mode = "--discard-prepared"
			}
			args := []string{"feature", "patch", "correct-bindings", "demo", "--json", "--path", root, mode, plan}
			if which == "discard" {
				out, stderr, code := runCmdExit(args...)
				if code != 0 || raJSON(t, out)["result"] != "discarded-prepared" {
					t.Fatalf("discard: %d %s\n%s", code, stderr, out)
				}
			} else {
				out, stderr, code := cbRun(t, dir, args...)
				if code != 2 {
					t.Fatalf("conflict: %d %s\n%s", code, stderr, out)
				}
			}
		})
	}
}
