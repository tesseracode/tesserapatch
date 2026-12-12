//go:build darwin || linux

package recipeassess

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"syscall"
	"testing"

	"github.com/tesseracode/tesserapatch/internal/recipereceipt"
	"github.com/tesseracode/tesserapatch/internal/store"
	"github.com/tesseracode/tesserapatch/internal/workflow"
)

// TestMain makes the suite hermetic: no inherited Git selector,
// injected configuration or trace variable reaches an assessment.
// Tests that need one set it themselves.
func TestMain(m *testing.M) {
	for _, e := range os.Environ() {
		if name, _, _ := strings.Cut(e, "="); strings.HasPrefix(strings.ToUpper(name), "GIT_") {
			_ = os.Unsetenv(name)
		}
	}
	os.Exit(m.Run())
}

const slug = "demo"

var planIDPattern = regexp.MustCompile(`^rp_[0-9a-f]{64}\.ir_[0-9a-f]{64}$`)

func shaHex(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:])
}

func gateOf(s string) string { return "sha256:" + shaHex(s) }

// writeOp is a write-file operation; an empty gate omits preimage_hash.
func writeOp(path, content, gate string) string {
	op := `{"type":"write-file","path":` + quote(path) + `,"content":` + quote(content)
	if gate != "" {
		op += `,"preimage_hash":` + quote(gate)
	}
	return op + "}"
}

func quote(s string) string {
	b, _ := json.Marshal(s)
	return string(b)
}

func recipeJSON(feature string, ops ...string) string {
	return `{"feature":` + quote(feature) + `,"operations":[` + strings.Join(ops, ",") + "]}"
}

func baseStatus() store.FeatureStatus {
	return store.FeatureStatus{
		ID: slug, Slug: slug, Title: "Demo", State: store.StateDefined,
		Compatibility: store.CompatibilityUnknown,
		RequestedAt:   "2020-01-01T00:00:00Z", UpdatedAt: "2020-01-01T00:00:00Z",
		LastCommand: "define",
	}
}

func statusJSON(t *testing.T, s store.FeatureStatus) string {
	t.Helper()
	b, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	return string(b) + "\n"
}

func fixtureEnv() []string {
	var env []string
	for _, e := range os.Environ() {
		if !strings.HasPrefix(strings.ToUpper(e), "GIT_") {
			env = append(env, e)
		}
	}
	return append(env,
		"GIT_CONFIG_GLOBAL="+os.DevNull, "GIT_CONFIG_NOSYSTEM=1",
		"GIT_CONFIG_COUNT=2", "GIT_CONFIG_KEY_0=gc.auto", "GIT_CONFIG_VALUE_0=0",
		"GIT_CONFIG_KEY_1=maintenance.auto", "GIT_CONFIG_VALUE_1=false",
		"GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@example.com", "GIT_AUTHOR_DATE=2020-01-01T00:00:00Z",
		"GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@example.com", "GIT_COMMITTER_DATE=2020-01-01T00:00:00Z")
}

// fixture is one scratch repository at <dir>/repo. dir holds nothing
// else the assessment could touch, so the zero-write check covers the
// whole of it, Git storage included.
type fixture struct {
	t    *testing.T
	dir  string
	root string
}

func (f *fixture) git(args ...string) string {
	f.t.Helper()
	return gitAt(f.t, f.root, args...)
}

func gitAt(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	cmd.Env = fixtureEnv()
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

func (f *fixture) path(rel string) string { return filepath.Join(f.root, filepath.FromSlash(rel)) }

func (f *fixture) write(rel, data string) {
	f.t.Helper()
	f.writeMode(rel, data, 0o644)
}

func (f *fixture) writeMode(rel, data string, mode os.FileMode) {
	f.t.Helper()
	p := f.path(rel)
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		f.t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(data), mode); err != nil {
		f.t.Fatal(err)
	}
	if err := os.Chmod(p, mode); err != nil {
		f.t.Fatal(err)
	}
}

func (f *fixture) read(rel string) string {
	f.t.Helper()
	b, err := os.ReadFile(f.path(rel))
	if err != nil {
		f.t.Fatal(err)
	}
	return string(b)
}

func (f *fixture) remove(rel string) {
	f.t.Helper()
	if err := os.RemoveAll(f.path(rel)); err != nil {
		f.t.Fatal(err)
	}
}

func (f *fixture) mkdir(rel string) {
	f.t.Helper()
	if err := os.MkdirAll(f.path(rel), 0o755); err != nil {
		f.t.Fatal(err)
	}
}

func (f *fixture) commit(msg string) string {
	f.t.Helper()
	f.git("add", "-A")
	f.git("commit", "-q", "--allow-empty", "-m", msg)
	return f.git("rev-parse", "HEAD")
}

func (f *fixture) head() string { f.t.Helper(); return f.git("rev-parse", "HEAD") }

func featureRel(name string) string { return ".tpatch/features/" + slug + "/" + name }

func (f *fixture) setStatus(s store.FeatureStatus) {
	f.t.Helper()
	f.write(featureRel(relStatus), statusJSON(f.t, s))
}
func (f *fixture) setRecipe(raw string) { f.t.Helper(); f.write(featureRel(relRecipe), raw) }

// newFixture is a committed workspace whose recipe rewrites a gated
// a.txt: a fresh manual checkpoint is eligible at its HEAD.
func newFixture(t *testing.T) *fixture {
	t.Helper()
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	f := &fixture{t: t, dir: dir, root: filepath.Join(dir, "repo")}
	if err := os.Mkdir(f.root, 0o755); err != nil {
		t.Fatal(err)
	}
	f.git("init", "-q", "--object-format=sha1")
	f.write("a.txt", "hi\n")
	f.write(".tpatch/config.yaml", "features_dependencies: true\n")
	f.setStatus(baseStatus())
	f.setRecipe(recipeJSON(slug, writeOp("a.txt", "bye\n", gateOf("hi\n"))))
	f.commit("base")
	return f
}

// newAdoptFixture records an applied feature whose committed and live
// status name the base; HEAD has moved past it.
func newAdoptFixture(t *testing.T) (f *fixture, base, head string) {
	t.Helper()
	f = newFixture(t)
	base = f.head()
	f.write("a.txt", "bye\n")
	f.setStatus(appliedStatus(base))
	head = f.commit("applied")
	return f, base, head
}

func appliedStatus(base string) store.FeatureStatus {
	s := baseStatus()
	s.State, s.LastCommand = store.StateApplied, "apply"
	s.Apply = store.ApplySummary{CompletedAt: "2020-01-02T00:00:00Z", BaseCommit: base, HasRecipe: true}
	return s
}

func opts(action Action, path string) Options {
	return Options{Path: path, Slug: slug, Action: action, ArgCount: 1, Manual: action == ActionAssess}
}

// run assesses with the zero-write check around it.
func (f *fixture) run(action Action) Report {
	f.t.Helper()
	return f.runOpts(opts(action, f.root))
}

func (f *fixture) runOpts(o Options) Report {
	f.t.Helper()
	before := treeState(f.t, f.dir)
	rep := Run(o)
	assertSameTree(f.t, before, treeState(f.t, f.dir))
	return rep
}

// entryState is everything a write, rename, temp file, lock or metadata
// refresh changes: type and permission bits, size, mtime, inode, link
// count, bytes and link target. A directory's mtime and inode cover an
// entry created and removed again inside it.
type entryState struct {
	mode  fs.FileMode
	size  int64
	mtime int64
	ino   uint64
	nlink uint64
	sum   string
	link  string
}

func treeState(t *testing.T, dir string) map[string]entryState {
	t.Helper()
	out := map[string]entryState{}
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		info, err := os.Lstat(p)
		if err != nil {
			return err
		}
		st := info.Sys().(*syscall.Stat_t)
		e := entryState{mode: info.Mode(), size: info.Size(), mtime: info.ModTime().UnixNano(),
			ino: uint64(st.Ino), nlink: uint64(st.Nlink)}
		switch {
		case info.Mode().IsRegular() && info.Mode().Perm()&0o400 != 0:
			b, err := os.ReadFile(p)
			if err != nil {
				return err
			}
			e.sum = shaHex(string(b))
		case info.Mode()&fs.ModeSymlink != 0:
			if e.link, err = os.Readlink(p); err != nil {
				return err
			}
		}
		rel, _ := filepath.Rel(dir, p)
		out[rel] = e
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func assertSameTree(t *testing.T, before, after map[string]entryState) {
	t.Helper()
	var diffs []string
	for p, b := range before {
		if a, ok := after[p]; !ok {
			diffs = append(diffs, "removed "+p)
		} else if a != b {
			diffs = append(diffs, "changed "+p)
		}
	}
	for p := range after {
		if _, ok := before[p]; !ok {
			diffs = append(diffs, "created "+p)
		}
	}
	sort.Strings(diffs)
	if len(diffs) > 0 {
		t.Fatalf("assessment wrote under the fixture:\n%s", strings.Join(diffs, "\n"))
	}
}

func wantBlocked(t *testing.T, rep Report, code recipereceipt.Code, exit int) {
	t.Helper()
	if rep.Result != ResultBlocked || rep.Blocker == nil || rep.Blocker.Code != string(code) || rep.Exit != exit {
		t.Fatalf("want blocked %s exit %d, got %s %+v exit %d", code, exit, rep.Result, rep.Blocker, rep.Exit)
	}
	if rep.PlanID != "" || rep.ReceiptID != "" || rep.FinalWriteRoles != nil || rep.PublicationSupported {
		t.Fatalf("blocked report carries a plan, receipt, write roles or publication: %+v", rep)
	}
	if rep.Remediation == "" || rep.Remediation != remediation[code] {
		t.Fatalf("remediation for %s is %q", code, rep.Remediation)
	}
}

func wantResult(t *testing.T, rep Report, result string) {
	t.Helper()
	if rep.Result != result || rep.Exit != 0 || rep.PublicationSupported {
		t.Fatalf("want %s exit 0, got %s exit %d blocker %+v", result, rep.Result, rep.Exit, rep.Blocker)
	}
	if result == ResultNotNeeded {
		if rep.PlanID != "" || rep.ReceiptID != "" {
			t.Fatalf("not-needed carries a plan: %+v", rep)
		}
		return
	}
	if !planIDPattern.MatchString(rep.PlanID) || !strings.HasSuffix(rep.PlanID, "."+rep.ReceiptID) {
		t.Fatalf("plan ID %q does not end in receipt ID %q", rep.PlanID, rep.ReceiptID)
	}
}

// expectedReceipt independently builds the receipt a qualified publisher
// would write for the fixture's current recipe at base.
func (f *fixture) expectedReceipt(kind recipereceipt.ReceiptKind, base string, proof []recipereceipt.GateResult, pre recipereceipt.Prerequisites) (recipereceipt.Receipt, string, []byte) {
	f.t.Helper()
	raw := f.read(featureRel(relRecipe))
	vrec, err := recipereceipt.ValidateRecipe([]byte(raw), slug, pre, nil)
	if err != nil {
		f.t.Fatal(err)
	}
	r := recipereceipt.Receipt{
		Kind: kind, Feature: slug, ObjectFormat: "sha1",
		Recipe:          f.identity(featureRel(relRecipe)),
		Base:            base,
		PriorProvenance: f.identity(featureRel(relProvenance)),
		Prerequisites:   vrec.Projection().Digest(),
		Proof:           proof,
	}
	id, file, err := r.Encode()
	if err != nil {
		f.t.Fatal(err)
	}
	return r, id, file
}

func (f *fixture) identity(rel string) recipereceipt.Identity {
	f.t.Helper()
	info, err := os.Lstat(f.path(rel))
	if os.IsNotExist(err) {
		return recipereceipt.Identity{}
	}
	if err != nil {
		f.t.Fatal(err)
	}
	b := f.read(rel)
	return recipereceipt.Identity{Present: true, SHA256: shaHex(b), Length: uint64(len(b)), Mode: uint32(info.Mode().Perm())}
}

func (f *fixture) gate(commit, path string) recipereceipt.GateResult {
	f.t.Helper()
	content := f.git("show", commit+":"+path)
	return recipereceipt.GateResult{Kind: recipereceipt.GateSHA256Match, SHA256: shaHex(content + "\n"),
		Blob: f.git("rev-parse", commit+":"+path), GitMode: "100644"}
}

// acceptManual simulates what a qualified publisher would leave behind
// for the fixture's eligible manual plan: the receipt, the checkpoint
// status, the derived pair and the index, built from the shared pure
// helpers only.
func (f *fixture) acceptManual() string {
	f.t.Helper()
	head := f.head()
	rep := f.run(ActionAssess)
	wantResult(f.t, rep, ResultEligible)
	_, id, file := f.expectedReceipt(recipereceipt.KindManualRecipeAcceptance, head,
		[]recipereceipt.GateResult{f.gate(head, "a.txt")}, recipereceipt.Prerequisites{})
	if id != rep.ReceiptID {
		f.t.Fatalf("simulated receipt %s, assessed %s", id, rep.ReceiptID)
	}
	f.write(featureRel(slotRel(recipereceipt.KindManualRecipeAcceptance)), string(file))
	s := baseStatus()
	s.State, s.LastCommand, s.UpdatedAt = store.StateImplementing, "implement", "2020-01-03T00:00:00Z"
	s.Notes = manualNote(head, id)
	f.setStatus(s)
	_, stale := os.Lstat(f.path(featureRel(relStale)))
	images, err := workflow.StageManualCheckpoint(workflow.ManualCheckpointInput{
		RepoRoot: f.root, Slug: slug, Recipe: []byte(f.read(featureRel(relRecipe))), StaleMarkerPresent: stale == nil,
	})
	if err != nil {
		f.t.Fatal(err)
	}
	ev, sum := workflow.ManualCheckpointArtifacts()
	f.write(featureRel(ev), string(images.Event))
	f.write(featureRel(sum), string(images.Summary))
	f.write(relIndex, store.RenderFeaturesIndex([]store.FeatureStatus{s}))
	return id
}

// swapSameBytes replaces a file by a same-byte copy with a new inode.
func (f *fixture) swapSameBytes(rel string) {
	f.t.Helper()
	p := f.path(rel)
	info, err := os.Lstat(p)
	if err != nil {
		f.t.Fatal(err)
	}
	b, err := os.ReadFile(p)
	if err != nil {
		f.t.Fatal(err)
	}
	tmp := p + ".swap"
	if err := os.WriteFile(tmp, b, info.Mode().Perm()); err != nil {
		f.t.Fatal(err)
	}
	if err := os.Chmod(tmp, info.Mode().Perm()); err != nil {
		f.t.Fatal(err)
	}
	if err := os.Rename(tmp, p); err != nil {
		f.t.Fatal(err)
	}
	after, err := os.Lstat(p)
	if err != nil {
		f.t.Fatal(err)
	}
	if os.SameFile(info, after) {
		f.t.Fatal("swap kept the inode")
	}
	if got, _ := os.ReadFile(p); !bytes.Equal(got, b) {
		f.t.Fatal("swap changed bytes")
	}
}
