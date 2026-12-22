//go:build windows

package cli

import (
	"bytes"
	"os"
	"testing"
)

func TestLandWindowsNativeRecovery(t *testing.T) {
	cs := buildCrashState(t, true)
	want, err := os.ReadFile(cs.retainedPath)
	if err != nil {
		t.Fatal(err)
	}
	if err := recoverLand(cs.repoRoot, cs.slug, noWarn); err != nil {
		t.Fatal(err)
	}
	if got, err := os.ReadFile(cs.livePath); err != nil || !bytes.Equal(got, want) {
		t.Fatalf("published bytes mismatch: %v", err)
	}
	for _, path := range []string{cs.lockPath, cs.journalPath, cs.retainedPath} {
		if _, err := os.Stat(path); !os.IsNotExist(err) {
			t.Fatalf("residue %s: %v", path, err)
		}
	}
}
