//go:build darwin || linux

package candidate

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/tesseracode/tesserapatch/internal/receiptslot"
)

const (
	csManualSlot = ".tpatch/features/owner/artifacts/identity-receipts/manual-recipe-acceptance/current.json"
	csSlotBytes  = "{\"externally\":\"corrupted\"}"
)

// csWantAlias fails unless err is the policy refusal for target, a
// workspace-relative candidate file, reaching owner's manual slot.
func csWantAlias(t *testing.T, err error, target string) {
	t.Helper()
	want := "receipt-slot-protected: " + target + " resolves to the manual-recipe-acceptance receipt slot of feature owner" +
		"; ordinary writers never create, modify or replace a receipt slot"
	if err == nil || err.Error() != want {
		t.Fatalf("error:\n got %v\nwant %s", err, want)
	}
	p, ok := receiptslot.AsProtectedError(err)
	if !ok || p.Err != nil || p.Exit() != 2 || !p.Alias || p.Kind != receiptslot.ManualKind || p.Feature != "owner" || p.Target != target {
		t.Fatalf("refusal: %#v", p)
	}
}

func csAssertSlot(t *testing.T, slot string) {
	t.Helper()
	data, err := os.ReadFile(slot)
	if err != nil || string(data) != csSlotBytes {
		t.Fatalf("slot changed: %q %v", data, err)
	}
}

// csLinkSlot replaces path with a second link to slot.
func csLinkSlot(t *testing.T, slot, path string) {
	t.Helper()
	if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
		t.Fatal(err)
	}
	if err := os.Link(slot, path); err != nil {
		t.Fatal(err)
	}
}

// TestSlotProtectionCandidateWritersCheckOpenedHandles pins the
// candidate writers, which open by handle inside a candidate tree that
// lies in the workspace: a candidate file that is a second link to a
// slot is refused after the open and before the first change, so the
// slot is neither truncated nor appended to.
func TestSlotProtectionCandidateWritersCheckOpenedHandles(t *testing.T) {
	root, head := initCandidateRepo(t)
	slot := filepath.Join(root, filepath.FromSlash(csManualSlot))
	if err := os.MkdirAll(filepath.Dir(slot), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(slot, []byte(csSlotBytes), 0o644); err != nil {
		t.Fatal(err)
	}
	featureLock, globalLock := acquireCandidateLocks(t, root, "demo-feature")
	defer releaseCandidateLocks(t, featureLock, globalLock)
	candidateRoot, err := CreateCandidateRoot(root, "demo-feature", "rc_111111111111", head, featureLock, globalLock)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = candidateRoot.Close() }()
	reference, err := OpenReferenceRoot(root, head)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = reference.Close() }()

	slugDir := ".tpatch/reconcile-candidates/demo-feature"
	parentDir := slugDir + "/rc_111111111111"
	state := CandidateState{
		SchemaVersion:    CandidateSchemaVersion,
		CandidateID:      "rc_111111111111",
		Status:           CandidateStatusPending,
		AcceptValidation: CandidateAcceptValidationNone,
	}
	record := RejectedRecordFromArtifact(testCandidateArtifact(t, "applied"))
	for _, tc := range []struct {
		name, file string
		write      func() error
	}{
		{"worktree file", parentDir + "/worktree/tracked.txt", func() error {
			return writeRootedFile(candidateRoot, "tracked.txt", []byte("candidate\n"))
		}},
		{"state", parentDir + "/" + CandidateStateName, func() error { return candidateRoot.WriteState(state, featureLock) }},
		{"patch", parentDir + "/" + CandidatePatchName, func() error {
			return candidateRoot.WritePatch([]byte("diff --git a/a b/a\n"), featureLock)
		}},
		{"metadata", parentDir + "/" + CandidateMetadataName, func() error {
			return candidateRoot.WriteArtifact(testCandidateArtifact(t, "applied"), featureLock)
		}},
		{"rejected append", slugDir + "/" + CandidateRejectedName, func() error {
			return reference.AppendRejectedRecord("demo-feature", record, featureLock)
		}},
		{"rejected clear", slugDir + "/" + CandidateRejectedName, func() error {
			return reference.ClearRejectedRecords("demo-feature", featureLock)
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(root, filepath.FromSlash(tc.file))
			csLinkSlot(t, slot, path)
			csWantAlias(t, tc.write(), tc.file)
			csAssertSlot(t, slot)

			// The same writer runs once the file is independent.
			if err := os.Remove(path); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(path, []byte(csSlotBytes), 0o644); err != nil {
				t.Fatal(err)
			}
			if err := tc.write(); err != nil {
				t.Fatalf("control: %v", err)
			}
			csAssertSlot(t, slot)
			if err := os.Remove(path); err != nil {
				t.Fatal(err)
			}
		})
	}
}
