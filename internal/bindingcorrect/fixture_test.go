//go:build (darwin && !ios) || (linux && !android)

package bindingcorrect

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"syscall"
	"testing"

	"github.com/tesseracode/tesserapatch/internal/store"
)

// TestMain makes the suite hermetic: no inherited Git selector,
// injected configuration or trace variable reaches an assessment.
func TestMain(m *testing.M) {
	for _, e := range os.Environ() {
		if name, _, _ := strings.Cut(e, "="); strings.HasPrefix(strings.ToUpper(name), "GIT_") {
			_ = os.Unsetenv(name)
		}
	}
	os.Exit(m.Run())
}

var (
	receiptIDPattern = regexp.MustCompile(`^ir_[0-9a-f]{64}$`)
	planIDPattern    = regexp.MustCompile(`^bc_[0-9a-f]{64}\.ir_[0-9a-f]{64}$`)
)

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
	gens map[string][]store.PatchGeneration
}

func newFixture(t *testing.T, format string) *fixture {
	t.Helper()
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	f := &fixture{t: t, dir: dir, root: filepath.Join(dir, "repo"), gens: map[string][]store.PatchGeneration{}}
	if err := os.Mkdir(f.root, 0o755); err != nil {
		t.Fatal(err)
	}
	f.git("init", "-q", "--object-format="+format)
	f.write("README", "base\n")
	f.write(".tpatch/config.yaml", "features_dependencies: true\n")
	f.commit("base")
	return f
}

func (f *fixture) gitIn(stdin []byte, args ...string) []byte {
	f.t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = f.root
	cmd.Env = fixtureEnv()
	if stdin != nil {
		cmd.Stdin = bytes.NewReader(stdin)
	}
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		f.t.Fatalf("git %v: %v\n%s", args, err, stderr.String())
	}
	return out
}

func (f *fixture) git(args ...string) string {
	f.t.Helper()
	return strings.TrimSpace(string(f.gitIn(nil, args...)))
}

func (f *fixture) path(rel string) string { return filepath.Join(f.root, filepath.FromSlash(rel)) }

func (f *fixture) write(rel, data string) {
	f.t.Helper()
	p := f.path(rel)
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		f.t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(data), 0o644); err != nil {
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

func (f *fixture) readMaybe(rel string) (string, bool) {
	b, err := os.ReadFile(f.path(rel))
	if err != nil {
		return "", false
	}
	return string(b), true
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
	return f.head()
}

func (f *fixture) head() string { f.t.Helper(); return f.git("rev-parse", "HEAD") }

// spec describes one feature landing. Zero values are the
// self-consistent default: a new source file, no recipe, rows copied
// natively from each parent's current entry and matching trailers.
type spec struct {
	slug    string
	source  string
	deps    []store.Dependency
	content string
	// recipe writes a recipe for the source change; recipeRaw replaces
	// it verbatim.
	recipe    bool
	recipeRaw string
	// recordedRecipe, when set, is the entry's recipe digest instead of
	// the live one.
	recordedRecipe *string
	// rows, when non-nil, are the entry's dependency rows verbatim.
	rows []store.GenerationDependency
	// prior synthetic generations precede the landed one.
	prior int
	// landedContent, when set, is what the landing commit holds instead
	// of the patch's postimage.
	landedContent string
	// trailers rewrites the landing message; noTrailers omits them.
	trailers   func(*landingTrailers)
	noTrailers bool
	state      store.FeatureState
}

type landingTrailers struct{ feature, patch, recipe, base, extra string }

func (lt landingTrailers) message(slug string) string {
	return fmt.Sprintf("land %s\n\nTpatch-Feature: %s\nTpatch-Patch-SHA: %s\nTpatch-Recipe-SHA: %s\nTpatch-Base-Commit: %s\n%s",
		slug, lt.feature, lt.patch, lt.recipe, lt.base, lt.extra)
}

type landed struct {
	src, content, recipe, recipeSHA, base, commit string
	trailers                                      landingTrailers
}

func srcPath(slug string) string { return "src/" + slug + ".txt" }

func (f *fixture) land(s spec) landed {
	f.t.Helper()
	base := f.head()
	src := srcPath(s.slug)
	if s.source != "" {
		src = s.source
	}
	prev, had := f.readMaybe(src)
	content := s.content
	if content == "" {
		content = fmt.Sprintf("%s %d\n", s.slug, len(f.gens[s.slug])+1)
	}
	f.write(src, content)
	f.git("add", "--", src)
	patch := f.gitIn(nil, "diff", "--cached", "--binary", "--full-index", "--no-ext-diff", "--no-textconv")
	patchID := strings.Fields(string(f.gitIn(patch, "patch-id", "--stable")))[0]

	recipe := s.recipeRaw
	if recipe == "" && s.recipe {
		gate := ""
		if had {
			gate = gateOf(prev)
		}
		recipe = recipeJSON(s.slug, writeOp(src, content, gate))
	}
	recipeSHA := ""
	if recipe != "" {
		f.write(featureRel(s.slug, relRecipe), recipe)
		recipeSHA = shaHex(recipe)
	}
	entryRecipe := recipeSHA
	if s.recordedRecipe != nil {
		entryRecipe = *s.recordedRecipe
	}
	rows := s.rows
	if rows == nil {
		rows = []store.GenerationDependency{}
		for _, d := range s.deps {
			row := store.GenerationDependency{Slug: d.Slug, Kind: d.Kind, SatisfiedBy: d.SatisfiedBy}
			if g := f.gens[d.Slug]; len(g) > 0 {
				latest := g[len(g)-1]
				row.ParentGeneration, row.ParentPatchSHA256, row.ParentRecipeSHA256 = latest.Generation, latest.PatchSHA256, latest.RecipeSHA256
			}
			rows = append(rows, row)
		}
		sort.SliceStable(rows, func(i, j int) bool { return rows[i].Slug < rows[j].Slug })
	}
	gens := f.gens[s.slug]
	for len(gens) < s.prior {
		gens = append(gens, f.generation(s.slug, len(gens)+1, shaHex(fmt.Sprintf("%s prior %d", s.slug, len(gens))),
			shaHex(fmt.Sprintf("id %s %d", s.slug, len(gens)))[:40], "", base, src, []store.GenerationDependency{}))
	}
	gens = append(gens, f.generation(s.slug, len(gens)+1, shaHex(string(patch)), patchID, entryRecipe, base, src, rows))
	f.gens[s.slug] = gens
	f.write(featureRel(s.slug, relPatch), string(patch))
	f.saveManifest(s.slug)
	st := s.state
	if st == "" {
		st = store.StateApplied
	}
	f.setStatus(s.slug, st, s.deps)
	if s.landedContent != "" {
		f.write(src, s.landedContent)
	}
	lt := landingTrailers{feature: s.slug, patch: shaHex(string(patch)), recipe: "none", base: base}
	if recipe != "" {
		lt.recipe = recipeSHA
	}
	if s.trailers != nil {
		s.trailers(&lt)
	}
	msg := lt.message(s.slug)
	if s.noTrailers {
		msg = "land " + s.slug
	}
	return landed{src: src, content: content, recipe: recipe, recipeSHA: recipeSHA, base: base, commit: f.commit(msg), trailers: lt}
}

func (f *fixture) generation(slug string, n int, patchSHA, patchID, recipeSHA, base, src string, rows []store.GenerationDependency) store.PatchGeneration {
	upper := store.GenerationUpper{Kind: "working-tree"}
	capture := store.GenerationCapture{Mode: "pathspec", Pathspecs: []string{src}, ClaimIDs: []string{}}
	return store.PatchGeneration{
		Generation: n, GenerationID: store.ComputeGenerationID(slug, n, patchSHA, recipeSHA, base, upper, capture),
		Kind: "record", PatchSHA256: patchSHA, GitPatchID: patchID, GitPatchIDAlgorithm: store.PatchIDAlgorithmStable,
		RecipeSHA256: recipeSHA, CanonicalPatch: relPatch, BaseCommit: base, Upper: upper, Capture: capture,
		TouchedPaths: []string{src}, Dependencies: rows, Refs: &store.GenerationRefs{},
	}
}

func (f *fixture) saveManifest(slug string) {
	f.t.Helper()
	gens := f.gens[slug]
	m := store.PatchGenerationsManifest{Version: store.PatchGenerationsManifestVersion, Feature: slug, CurrentGeneration: len(gens), Generations: gens}
	b, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		f.t.Fatal(err)
	}
	f.write(featureRel(slug, relManifest), string(b)+"\n")
}

func (f *fixture) setStatus(slug string, state store.FeatureState, deps []store.Dependency) {
	f.t.Helper()
	s := store.FeatureStatus{
		ID: slug, Slug: slug, Title: slug, State: state,
		Compatibility: store.CompatibilityUnknown,
		RequestedAt:   "2020-01-01T00:00:00Z", UpdatedAt: "2020-01-01T00:00:00Z",
		LastCommand: "apply", DependsOn: deps,
	}
	b, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		f.t.Fatal(err)
	}
	f.write(featureRel(slug, relStatus), string(b)+"\n")
}

// latest is the slug's current fixture entry.
func (f *fixture) latest(slug string) *store.PatchGeneration {
	g := f.gens[slug]
	return &g[len(g)-1]
}

func hard(slugs ...string) []store.Dependency {
	var out []store.Dependency
	for _, s := range slugs {
		out = append(out, store.Dependency{Slug: s, Kind: store.DependencyKindHard})
	}
	return out
}

// run assesses with the zero-write check around it.
func (f *fixture) run(slug string) Report {
	f.t.Helper()
	before := treeState(f.t, f.dir)
	rep := Run(Options{Path: f.root, Slug: slug, ArgCount: 1})
	assertSameTree(f.t, before, treeState(f.t, f.dir))
	return rep
}

// birthTime is an entry's birth time, or explicitly unknown where the
// host or filesystem does not report one; it is never a zero stand-in.
type birthTime struct {
	ns    int64
	known bool
}

// entryState is everything a write, rename, temp file, lock, chmod,
// chown or metadata refresh changes: type and permission bits, size,
// owner, mtime, ctime, birth time (macOS; Linux through statx where the
// filesystem reports it), inode, link count, bytes and link target. A
// directory's mtime covers an entry created and removed again inside
// it. Access time is deliberately absent (OL-D110 R5): see
// TestZeroWriteAccessTimeProbe.
type entryState struct {
	mode     fs.FileMode
	size     int64
	uid, gid uint32
	mtime    int64
	ctime    int64
	birth    birthTime
	ino      uint64
	nlink    uint64
	sum      string
	link     string
}

func treeState(t *testing.T, dir string) map[string]entryState {
	t.Helper()
	out := map[string]entryState{}
	unknownBirth := 0
	walkTree(t, dir, func(rel string, info fs.FileInfo, st *syscall.Stat_t) {
		p := filepath.Join(dir, rel)
		_, ctime, birth := statTimes(p, st)
		if !birth.known {
			unknownBirth++
		}
		e := entryState{mode: info.Mode(), size: info.Size(), uid: st.Uid, gid: st.Gid, mtime: info.ModTime().UnixNano(),
			ctime: ctime, birth: birth, ino: uint64(st.Ino), nlink: uint64(st.Nlink)}
		switch {
		case info.Mode().IsRegular() && info.Mode().Perm()&0o400 != 0:
			b, err := os.ReadFile(p)
			if err != nil {
				t.Fatal(err)
			}
			e.sum = shaHex(string(b))
		case info.Mode()&fs.ModeSymlink != 0:
			l, err := os.Readlink(p)
			if err != nil {
				t.Fatal(err)
			}
			e.link = l
		}
		out[rel] = e
	})
	if unknownBirth > 0 {
		t.Logf("birth time unavailable on this host for %d of %d entries; those are compared without it", unknownBirth, len(out))
	}
	return out
}

// atimes records every entry's access time without reading any file.
func atimes(t *testing.T, dir string) map[string]int64 {
	t.Helper()
	out := map[string]int64{}
	walkTree(t, dir, func(rel string, _ fs.FileInfo, st *syscall.Stat_t) {
		out[rel], _, _ = statTimes(filepath.Join(dir, rel), st)
	})
	return out
}

func walkTree(t *testing.T, dir string, fn func(rel string, info fs.FileInfo, st *syscall.Stat_t)) {
	t.Helper()
	err := filepath.WalkDir(dir, func(p string, _ fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		info, err := os.Lstat(p)
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(dir, p)
		fn(rel, info, info.Sys().(*syscall.Stat_t))
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func assertSameTree(t *testing.T, before, after map[string]entryState) {
	t.Helper()
	var diffs []string
	for p, b := range before {
		if a, ok := after[p]; !ok {
			diffs = append(diffs, "removed "+p)
		} else if a != b {
			diffs = append(diffs, fmt.Sprintf("changed %s: %+v -> %+v", p, b, a))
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

func codes(rep Report) []string {
	var out []string
	for _, b := range rep.Blockers {
		out = append(out, b.Code)
	}
	return out
}

func hasCode(rep Report, code string) bool {
	for _, b := range rep.Blockers {
		if b.Code == code {
			return true
		}
	}
	return false
}

// wantBlocked asserts a blocked report listing code (among any other
// independently established blockers) with exit class exit, and no
// plan, receipt or write set.
func wantBlocked(t *testing.T, rep Report, code string, exit int) {
	t.Helper()
	if rep.Result != ResultBlocked || rep.Exit != exit || !hasCode(rep, code) {
		t.Fatalf("want blocked with %s exit %d, got %s exit %d blockers %+v", code, exit, rep.Result, rep.Exit, rep.Blockers)
	}
	if rep.PlanID != "" || rep.ReceiptID != "" || rep.WriteSet != nil || rep.PublicationSupported {
		t.Fatalf("blocked report carries a plan, receipt, write set or publication: %+v", rep)
	}
	for _, b := range rep.Blockers {
		if b.Remediation == "" {
			t.Fatalf("blocker %s has no remediation", b.Code)
		}
	}
}

func slotRel(slug string, gen int) string {
	return featureRel(slug, fmt.Sprintf("artifacts/identity-receipts/same-byte-binding-correction/%d.json", gen))
}

func wantEligible(t *testing.T, rep Report, slug string) {
	t.Helper()
	if rep.Result != ResultEligible || rep.Exit != 0 || len(rep.Blockers) != 0 {
		t.Fatalf("want eligible, got %s exit %d blockers %+v", rep.Result, rep.Exit, rep.Blockers)
	}
	if !receiptIDPattern.MatchString(rep.ReceiptID) || !planIDPattern.MatchString(rep.PlanID) || !strings.HasSuffix(rep.PlanID, "."+rep.ReceiptID) {
		t.Fatalf("plan ID %q / receipt ID %q", rep.PlanID, rep.ReceiptID)
	}
	if len(rep.NotEvaluated) != 0 {
		t.Fatalf("eligible report: publication %t, not evaluated %v", rep.PublicationSupported, rep.NotEvaluated)
	}
	if rep.Subject == nil || rep.Slot == nil || rep.Slot.State != SlotAbsent || rep.Slot.Path != slotRel(slug, int(rep.Subject.Generation)) {
		t.Fatalf("slot %+v", rep.Slot)
	}
	if len(rep.WriteSet) != 2 || rep.WriteSet[0] != rep.Slot.Path || rep.WriteSet[1] != LaneDir(slug) {
		t.Fatalf("write set %v", rep.WriteSet)
	}
}
