package workflow

// A5-T120 "publishing on snapshot or reset error" (ADR-013 Amendment 5
// D48/D52): with the test-only a3MutPublish seam active, the A5-T106
// snapshot-error and A5-T110 reset-error vectors carry the pending
// explanations, so their discard assertion turns red. The injection uses
// the POSIX Git shim, so this sits outside TestA5Windows.

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// A recording argument for the portable mutation arm; the real link
// adapter positive below independently verifies platform classification.
type a5ProbeLink struct{ lstat, stat int }

func (p *a5ProbeLink) Lstat(string) (fs.FileInfo, error) { p.lstat++; return nil, fs.ErrPermission }
func (p *a5ProbeLink) Stat(string) (fs.FileInfo, error)  { p.stat++; return nil, fs.ErrPermission }

func a5NativeErrorCase(t *testing.T, step string, count int) bool {
	t.Helper()
	f, slug := a5OneExplained(t)
	if count == 2 {
		f, slug = a5TwoExplained(t)
	}
	oldS, oldR := a3Snapshot, a3Reset
	defer func() { a3Snapshot, a3Reset = oldS, oldR }()
	fault := errors.New("injected boundary error")
	want := "cannot snapshot closure-replayed baseline"
	if step == "reset" {
		want = "cannot reset shadow to closure-replayed baseline before V8"
		a3Reset = func(*verifyRunContext, string, string) error { return fault }
	} else {
		a3Snapshot = func(*verifyRunContext, string) (string, error) { return "", fault }
	}
	return a5Discarded(f.verify(slug), want)
}

// a5Discarded is a5RequireDiscarded's predicate plus the released
// failure text: no field, R28, R29 or latch, and the ordinary error.
func a5Discarded(r *VerifyReport, want string) bool {
	blob, _ := json.Marshal(r)
	for _, bad := range []string{"closure_explanations", AdvisoryExplainedByRecordedLandings, "Amendment 5", a3TokContextInvalidated} {
		if strings.Contains(string(blob), bad) {
			return false
		}
	}
	if r.FailedAt == FailedAtSnapshotUnstable || r.FailedAt == FailedAtParentLandingDrift {
		return false
	}
	return r.ExitCode != 0 && strings.Contains(string(blob), want)
}

func TestA5T120PublishOnErrorMutation(t *testing.T) {
	for _, c := range []struct {
		row, mutation, pat, code, want string
	}{
		{"A5-T106", "publish-on-snapshot-error", "write-tree", "1", "cannot snapshot closure-replayed baseline"},
		{"A5-T110", "publish-on-reset-error", "'read-tree --reset -u '*", "1", "cannot reset shadow to closure-replayed baseline before V8"},
	} {
		c := c
		t.Run("A5-T120/mutation/"+c.mutation+"/"+c.row, func(t *testing.T) {
			if a3TestMutation != "" {
				t.Fatalf("mutation seam not empty at start: %q", a3TestMutation)
			}
			run := func(mut string) *VerifyReport {
				fx, slug := a5TwoExplained(t)
				a3TestMutation = mut
				defer func() { a3TestMutation = "" }()
				return fx.verify(slug)
			}
			a5FailGitShim(t, c.pat, c.code)
			r := run("")
			blob, _ := json.Marshal(r)
			if !a5Discarded(r, c.want) {
				t.Fatalf("%s assertion fails unmutated:\n%s", c.row, blob)
			}
			r = run(c.mutation)
			if a5Discarded(r, c.want) {
				t.Fatalf("mutation %s leaves %s green", c.mutation, c.row)
			}
			t.Logf("mutation %s turns %s red (failed_at=%q)", c.mutation, c.row, r.FailedAt)
		})
	}
}

// A5-T120 "following links": the real adapter classifies a dependency
// prefix that is a symlink without following it (A5-T97's link class,
// refused as other-type). The "following-links" mutation reads the
// target instead and observes "dir", which A5-T97's assertion rejects.
// Real symlinks are optional on Windows (privilege), required elsewhere.
func TestA5T120FollowingLinksMutation(t *testing.T) {
	leaf := a5Leaf{path: "A5-T120/mutation/following-links", optional: true, requiredOn: []string{"darwin", "linux"}}
	t.Run(leaf.path, func(t *testing.T) {
		dir := t.TempDir()
		if err := os.Mkdir(filepath.Join(dir, "real"), 0o755); err != nil {
			t.Fatal(err)
		}
		lerr := os.Symlink("real", filepath.Join(dir, "src"))
		probe := "create a directory symlink"
		if lerr != nil {
			probe += ": " + lerr.Error()
		}
		a5Capability(t, leaf, lerr == nil, probe)
		holds := func() bool {
			r, err := os.OpenRoot(dir)
			if err != nil {
				t.Fatal(err)
			}
			defer r.Close()
			meta := a3NewRootMeta()
			return meta.depLstat(r, "src") == "other-type" && meta.depLstat(r, "real") == "dir"
		}
		if a3TestMutation != "" {
			t.Fatalf("mutation seam not empty at start: %q", a3TestMutation)
		}
		if !holds() {
			t.Fatal("A5-T97 assertion fails unmutated: the link was not classified other-type")
		}
		a3TestMutation = "following-links"
		defer func() { a3TestMutation = "" }()
		if holds() {
			t.Fatal("mutation following-links leaves A5-T97 green")
		}
	})
}
