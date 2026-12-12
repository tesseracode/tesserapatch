//go:build darwin || linux

package recipeassess

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/tesseracode/tesserapatch/internal/recipereceipt"
)

const hostRefusalDetail = "this host's native snapshot is not qualified for assessment"

// withUnsupportedHost runs body as if on a host whose native snapshot is
// not qualified (Windows and every non-macOS, non-Linux host), restoring
// the real answer when body returns or fails.
func withUnsupportedHost(t *testing.T, body func()) {
	t.Helper()
	saved := hostSupported
	hostSupported = false
	defer func() { hostSupported = saved }()
	body()
}

// wantHostRefusal requires the host gate itself: workspace-unsafe exit 2
// with the host detail, and nothing that a workspace read would fill.
func wantHostRefusal(t *testing.T, rep Report) {
	t.Helper()
	wantBlocked(t, rep, recipereceipt.CodeWorkspaceUnsafe, recipereceipt.ExitPolicy)
	if rep.Blocker.Detail != hostRefusalDetail {
		t.Fatalf("refusal detail %q is not the host gate's", rep.Blocker.Detail)
	}
	if rep.HeadCommit != "" || rep.BaseCommit != "" || rep.ObjectFormat != "" || rep.Recipe != nil || rep.ProofScope != nil || rep.PriorBinding != nil {
		t.Fatalf("host refusal carries workspace evidence: %+v", rep)
	}
	var out bytes.Buffer
	if err := rep.WriteJSON(&out); err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Result               string          `json:"result"`
		PublicationSupported *bool           `json:"publication_supported"`
		HeadCommit           json.RawMessage `json:"head_commit"`
		Blocker              *struct {
			Code string `json:"code"`
		} `json:"blocker"`
	}
	if err := json.Unmarshal(out.Bytes(), &doc); err != nil {
		t.Fatalf("report JSON: %v\n%s", err, out.Bytes())
	}
	if doc.Result != ResultBlocked || doc.Blocker == nil || doc.Blocker.Code != string(recipereceipt.CodeWorkspaceUnsafe) ||
		doc.PublicationSupported == nil || *doc.PublicationSupported || doc.HeadCommit != nil {
		t.Fatalf("host refusal JSON:\n%s", out.Bytes())
	}
}

// TestUnsupportedHostRefusesBeforeAnyRead pins A7 R1 on an unqualified
// host: both actions refuse at the host gate, after the request checks
// and before discovery, so a workspace that would otherwise be eligible,
// an unreadable directory and a missing path all give the same refusal
// and the fixture is unchanged.
func TestUnsupportedHostRefusesBeforeAnyRead(t *testing.T) {
	f := newFixture(t)
	if rep := f.run(ActionAssess); rep.Result != ResultEligible {
		t.Fatalf("control: fresh fixture is %s %+v, not eligible", rep.Result, rep.Blocker)
	}
	scratch := t.TempDir()
	locked := filepath.Join(scratch, "locked")
	if err := os.Mkdir(locked, 0o000); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(locked, 0o755) })
	withUnsupportedHost(t, func() {
		for _, action := range []Action{ActionAssess, ActionAdopt} {
			for _, path := range []string{f.root, filepath.Join(f.root, ".tpatch"), locked, filepath.Join(scratch, "missing")} {
				t.Logf("%s at %s", action, path)
				wantHostRefusal(t, f.runOpts(opts(action, path)))
			}
		}
		// Row 1 still precedes the host gate.
		bad := opts(ActionAssess, f.root)
		bad.Manual = false
		if rep := f.runOpts(bad); rep.Blocker == nil || rep.Blocker.Code != string(recipereceipt.CodeUsage) {
			t.Fatalf("usage error did not precede the host gate: %+v", rep.Blocker)
		}
		bad = opts(ActionAdopt, f.root)
		bad.Slug = "Not A Slug"
		if rep := f.runOpts(bad); rep.Blocker == nil || rep.Blocker.Code != string(recipereceipt.CodeSlugInvalid) {
			t.Fatalf("slug refusal did not precede the host gate: %+v", rep.Blocker)
		}
	})
	if rep := f.run(ActionAssess); rep.Result != ResultEligible {
		t.Fatalf("host gate leaked past the test: %s %+v", rep.Result, rep.Blocker)
	}
}
