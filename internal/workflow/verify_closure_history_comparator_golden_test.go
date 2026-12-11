package workflow

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/sha1"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/tesseracode/tesserapatch/internal/gitutil"
	"github.com/tesseracode/tesserapatch/internal/store"
)

const a5ComparatorRelease = "d699713f4316ba2df24614492f873870f30aa58d"

type a5ComparatorGoldenCase struct {
	Name    string `json:"name"`
	Fixture string `json:"fixture"`
	Slug    string `json:"slug"`
	Fault   string `json:"fault,omitempty"`
}

type a5ComparatorReference struct {
	Commit       string                    `json:"commit"`
	Tree         string                    `json:"tree"`
	ArchiveSHA   string                    `json:"source_archive_sha256"`
	BinarySHA    string                    `json:"reference_binary_sha256"`
	Build        []string                  `json:"build"`
	Commands     [][]string                `json:"commands"`
	Files        map[string]string         `json:"files_sha256"`
	SourceProofs []a5ComparatorSourceProof `json:"source_proofs"`
}

// Raw Git objects let a clean, shallow CI checkout verify the release pin and
// the unchanged serializers without fetching the tag or trusting a local bin.
type a5ComparatorSourceProof struct {
	Path string `json:"path"`
	OID  string `json:"oid"`
	Kind string `json:"kind"`
	Data []byte `json:"data"`
}

func a5ComparatorData(t *testing.T, name string) []byte {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("testdata", "a5-comparator", name))
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func a5ComparatorReferenceCheck(t *testing.T) a5ComparatorReference {
	t.Helper()
	var ref a5ComparatorReference
	if err := json.Unmarshal(a5ComparatorData(t, "reference.json"), &ref); err != nil {
		t.Fatal(err)
	}
	if ref.Commit != a5ComparatorRelease ||
		len(ref.Tree) != 40 || len(ref.ArchiveSHA) != 64 || len(ref.BinarySHA) != 64 {
		t.Fatalf("reference does not identify unmodified v0.22.0: %+v", ref)
	}
	objects := map[string]a5ComparatorSourceProof{}
	for _, p := range ref.SourceProofs {
		h := sha1.New()
		fmt.Fprintf(h, "%s %d\x00", p.Kind, len(p.Data))
		h.Write(p.Data)
		if hex.EncodeToString(h.Sum(nil)) != p.OID {
			t.Fatalf("release Git object corrupted: %s (%s)", p.Path, p.OID)
		}
		objects[p.OID] = p
	}
	commit, ok := objects[ref.Commit]
	if !ok || commit.Kind != "commit" || !bytes.HasPrefix(commit.Data, []byte("tree "+ref.Tree+"\n")) {
		t.Fatal("release commit does not authenticate the recorded root tree")
	}
	for _, path := range []string{"internal/workflow/verify.go", "internal/workflow/verify_all.go", "internal/cli/verify.go"} {
		oid := ref.Tree
		for _, part := range strings.Split(path, "/") {
			tree, ok := objects[oid]
			if !ok || tree.Kind != "tree" {
				t.Fatalf("missing release tree proof for %s", path)
			}
			oid = a5ComparatorTreeEntry(t, tree.Data, part)
		}
		p, ok := objects[oid]
		if !ok || p.Kind != "blob" || p.Path != path {
			t.Fatalf("release source is not authenticated by its commit: %s", path)
		}
		if path == "internal/workflow/verify.go" && !bytes.Contains(p.Data, []byte(`verifySchemaVersion = "1.3"`)) {
			t.Fatal("the pinned real release serializer is not schema 1.3")
		}
	}
	if len(ref.Files) == 0 || len(ref.Build) == 0 || len(ref.Commands) == 0 {
		t.Fatal("incomplete release generation provenance")
	}
	for name, want := range ref.Files {
		if filepath.Base(name) != name || len(want) != 64 {
			t.Fatalf("invalid reference artifact entry %q", name)
		}
		got := sha256.Sum256(a5ComparatorData(t, name))
		if hex.EncodeToString(got[:]) != want {
			t.Fatalf("frozen release artifact changed: %s", name)
		}
	}
	return ref
}

func a5ComparatorTreeEntry(t *testing.T, data []byte, name string) string {
	t.Helper()
	for len(data) > 0 {
		nul := bytes.IndexByte(data, 0)
		if nul < 0 || len(data) < nul+21 {
			t.Fatal("invalid frozen Git tree")
		}
		head := string(data[:nul])
		_, entry, ok := strings.Cut(head, " ")
		if !ok {
			t.Fatal("invalid frozen Git tree entry")
		}
		oid := hex.EncodeToString(data[nul+1 : nul+21])
		if entry == name {
			return oid
		}
		data = data[nul+21:]
	}
	t.Fatalf("release tree lacks %s", name)
	return ""
}

func a5ComparatorRestore(t *testing.T, fixture string) *store.Store {
	t.Helper()
	return a5ComparatorRestoreArchive(t, a5ComparatorData(t, fixture+".tar.gz"))
}

// a5ComparatorRestoreArchive restores one frozen portable repository
// snapshot into a fresh canonical directory and opens its store.
func a5ComparatorRestoreArchive(t *testing.T, archive []byte) *store.Store {
	t.Helper()
	root := a5CanonicalDir(t)
	z, err := gzip.NewReader(bytes.NewReader(archive))
	if err != nil {
		t.Fatal(err)
	}
	tr := tar.NewReader(z)
	for {
		h, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		name := strings.TrimSuffix(h.Name, "/")
		if !filepath.IsLocal(filepath.FromSlash(name)) || strings.Contains(name, "\\") || strings.Contains(name, ":") {
			t.Fatalf("unsafe frozen fixture path %q", h.Name)
		}
		path := filepath.Join(root, filepath.FromSlash(name))
		switch h.Typeflag {
		case tar.TypeDir:
			if err := os.MkdirAll(path, 0o755); err != nil {
				t.Fatal(err)
			}
		case tar.TypeReg:
			if h.Size < 0 || h.Size > 32<<20 {
				t.Fatalf("unexpected fixture member size: %s", h.Name)
			}
			if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
				t.Fatal(err)
			}
			b, err := io.ReadAll(io.LimitReader(tr, h.Size+1))
			if err != nil || int64(len(b)) != h.Size {
				t.Fatalf("read fixture member %s: %v", h.Name, err)
			}
			if err := os.WriteFile(path, b, 0o644); err != nil {
				t.Fatal(err)
			}
		default:
			t.Fatalf("fixture is not portable regular-file data: %s type %d", h.Name, h.Typeflag)
		}
	}
	if err := z.Close(); err != nil {
		t.Fatal(err)
	}
	s, err := store.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

// D56's A1 -> A3 golden step, applied to this separate frozen 1.3 corpus.
// Unlike unmarshaling/remarshaling, it cannot mask field order, omission,
// escaping, whitespace or an accidental serializer change.
func a5ComparatorLiftRelease(t *testing.T, b []byte) []byte {
	t.Helper()
	const old, next = `"schema_version": "1.3"`, `"schema_version": "1.4"`
	if bytes.Count(b, []byte(old)) != 1 || bytes.Contains(b, []byte(next)) ||
		bytes.Contains(b, []byte(`"closure_explanations"`)) {
		t.Fatalf("schema lift requires exactly one ordinary release 1.3 report: %s", b)
	}
	return bytes.Replace(b, []byte(old), []byte(next), 1)
}

func a5ComparatorGoldenCases(t *testing.T) []a5ComparatorGoldenCase {
	t.Helper()
	var cases []a5ComparatorGoldenCase
	if err := json.Unmarshal(a5ComparatorData(t, "cases.json"), &cases); err != nil {
		t.Fatal(err)
	}
	if len(cases) == 0 {
		t.Fatal("empty release comparator corpus")
	}
	return cases
}

func a5ComparatorT118(c a5ComparatorGoldenCase) func(*testing.T, a5Leaf) {
	return func(t *testing.T, leaf a5Leaf) {
		a5ComparatorRequire(t, leaf, "A5-T118/release", c.Name)
		hostGit := a5ComparatorHostGitVersion(t)
		ref := a5ComparatorReferenceCheck(t)
		for _, name := range []string{c.Fixture + ".tar.gz", c.Name + ".json.golden", c.Name + ".human.golden", c.Name + ".exit"} {
			if _, ok := ref.Files[name]; !ok {
				t.Fatalf("case is not in the frozen artifact manifest: %s", name)
			}
		}
		s := a5ComparatorRestore(t, c.Fixture)
		initial := a5ComparatorRepositoryState(t, s.Root)
		rec := a5ComparatorShim(t)
		if real := os.Getenv("A5_COMPARATOR_REAL_GIT"); real != hostGit.path {
			t.Fatalf("recording shim delegates to %q, but the host Git probe ran %q", real, hostGit.path)
		}
		t.Setenv("A5_COMPARATOR_GIT_FAULT", c.Fault)
		oldNew, oldMeta, oldLs, oldPrune := a3NewRunState, a3NewRootMeta, a3LsTreeHook, a3PathDelegate
		defer func() {
			a3NewRunState, a3NewRootMeta, a3LsTreeHook, a3PathDelegate = oldNew, oldMeta, oldLs, oldPrune
		}()
		calls := 0
		a3NewRunState = func(string) *a3RunState { calls++; return nil }
		a3NewRootMeta = func() rootMeta { t.Fatal("fully-off constructed an A3 observer"); return nil }
		a3LsTreeHook = func(string, string) ([]gitutil.TreeEntry, gitutil.EvidenceGitResult, error) {
			t.Fatal("fully-off read an A3 tree listing")
			return nil, gitutil.EvidenceGitResult{}, fmt.Errorf("unreachable")
		}
		a3PathDelegate = func(string, string, string, []string) error {
			t.Fatal("fully-off used the captured-path finalizer")
			return fmt.Errorf("unreachable")
		}
		rec.reset(t)
		r, err := RunVerify(s, c.Slug, VerifyOptions{NoWrite: true})
		got := a5ComparatorRender(t, r, err)
		events := rec.read(t)
		trace := a5ComparatorGit(events, s.Root)
		if !reflect.DeepEqual(a5ComparatorRepositoryState(t, s.Root), initial) {
			t.Error("fully-off changed the frozen caller files, feature records or real index")
		}
		faultCalls := 0
		for _, e := range events {
			if e.Kind == "git" && a5ComparatorFault(c.Fault, e.CWD, e.Argv) {
				faultCalls++
			}
		}
		wantFaultCalls := 0
		switch c.Name {
		case "t106-ordinary-snapshot-error", "t110-reset-error", "t110-terminal-after-reset", "t110-terminal-no-reset":
			wantFaultCalls = 1
		}
		if faultCalls != wantFaultCalls {
			t.Errorf("%s fault branch reached %d times, want %d", c.Name, faultCalls, wantFaultCalls)
		}
		if calls != 1 {
			t.Errorf("fully-off constructor cut point called %d times, want one", calls)
		}
		for _, e := range trace {
			if a5ComparatorProbe(e) >= 0 {
				t.Errorf("fully-off issued a D47 command: %+v", e)
			}
		}
		if bytes.Count(got.json, []byte(`"schema_version": "1.4"`)) != 1 {
			t.Fatalf("candidate's real serializer is not schema 1.4:\n%s", got.json)
		}
		if err := a5ComparatorGitVersionOnce(got.json, hostGit.version); err != nil {
			t.Errorf("candidate report: %v", err)
		}
		var exit int
		if _, err := fmt.Sscanf(string(a5ComparatorData(t, c.Name+".exit")), "%d", &exit); err != nil {
			t.Fatal(err)
		}
		want := a5ComparatorOutput{
			json:  a5ComparatorHostGit(t, a5ComparatorBlankClock(t, a5ComparatorLiftRelease(t, a5ComparatorData(t, c.Name+".json.golden"))), hostGit.version),
			human: a5ComparatorData(t, c.Name+".human.golden"),
			exit:  exit,
		}
		a5ComparatorEqual(t, c.Name, got, want)
		t.Logf("v0.22.0 %s: JSON 1.3->1.4 + clock blank + expected-only git_version %q (probe %s, U16-97), human and exit %d; fully-off Git=%d\n%s",
			ref.Commit, hostGit.version, hostGit.path, exit, len(trace), a5ComparatorTraceString(trace))
	}
}

// a5ComparatorRecordedGitVersion is the raw value every frozen release
// golden recorded on the reference host. U16-97 replaces only this value.
const a5ComparatorRecordedGitVersion = "git version 2.55.0"

var a5ComparatorGitVersionField = regexp.MustCompile(`("git_version": )"[^"]*"`)

type a5ComparatorHostGitProbe struct {
	path, version string
}

// a5ComparatorHostGitVersion resolves "git" once on the unshimmed PATH and
// runs that binary itself, independently of product code (U16-97). It must
// run before a5ComparatorShim, whose delegate the caller then requires to be
// the same path.
func a5ComparatorHostGitVersion(t *testing.T) a5ComparatorHostGitProbe {
	t.Helper()
	if v := os.Getenv("A5_COMPARATOR_REAL_GIT"); v != "" {
		t.Fatalf("host Git probe would run under a recording shim (A5_COMPARATOR_REAL_GIT=%q)", v)
	}
	path, err := exec.LookPath("git")
	if err == nil {
		path, err = filepath.Abs(path)
	}
	if err != nil {
		t.Fatalf("resolve host git: %v", err)
	}
	out, err := exec.Command(path, "--version").Output()
	raw := strings.TrimSpace(string(out))
	if err != nil || raw == "" {
		t.Fatalf("%s --version: %v %q", path, err, out)
	}
	return a5ComparatorHostGitProbe{path: path, version: raw}
}

// a5ComparatorHostGit replaces the one Git version the reference recorded
// on its own host with this host's, in the expected bytes only. Both
// releases report the Git that runs them, so the field stays compared
// exactly, against the host's real value.
func a5ComparatorHostGit(t *testing.T, golden []byte, host string) []byte {
	t.Helper()
	if err := a5ComparatorGitVersionOnce(golden, a5ComparatorRecordedGitVersion); err != nil {
		t.Fatalf("release golden: %v", err)
	}
	if n := len(a5ComparatorGitVersionField.FindAll(golden, -1)); n != 1 {
		t.Fatalf("release golden has %d git_version fields, want one", n)
	}
	quoted, err := json.Marshal(host)
	if err != nil {
		t.Fatal(err)
	}
	out := a5ComparatorGitVersionField.ReplaceAllLiteral(golden, append([]byte(`"git_version": `), quoted...))
	if err := a5ComparatorGitVersionOnce(out, host); err != nil {
		t.Fatalf("expected report: %v", err)
	}
	return out
}

type a5ComparatorMember struct {
	path  string
	value any
}

// a5ComparatorGitVersionOnce requires exactly one decoded git_version member
// in b, at .repository.git_version, whose value is exactly want. Keys are
// counted after JSON decoding, at any depth, so a compact, escaped or
// duplicate spelling counts too.
func a5ComparatorGitVersionOnce(b []byte, want string) error {
	dec := json.NewDecoder(bytes.NewReader(b))
	var found []a5ComparatorMember
	var walk func(path string) (any, error)
	walk = func(path string) (any, error) {
		tok, err := dec.Token()
		if err != nil {
			return nil, err
		}
		d, ok := tok.(json.Delim)
		if !ok {
			return tok, nil
		}
		for i := 0; dec.More(); i++ {
			key, next := "", fmt.Sprintf("%s[%d]", path, i)
			if d == '{' {
				k, err := dec.Token()
				if err != nil {
					return nil, err
				}
				key, _ = k.(string)
				next = path + "." + key
			}
			v, err := walk(next)
			if err != nil {
				return nil, err
			}
			if d == '{' && key == "git_version" {
				found = append(found, a5ComparatorMember{next, v})
			}
		}
		if _, err := dec.Token(); err != nil {
			return nil, err
		}
		return d, nil
	}
	if _, err := walk(""); err != nil {
		return err
	}
	if _, err := dec.Token(); err != io.EOF {
		return fmt.Errorf("data after the report: %v", err)
	}
	if len(found) != 1 || found[0].path != ".repository.git_version" || found[0].value != want {
		return fmt.Errorf("want exactly one .repository.git_version %q, got %d: %+v", want, len(found), found)
	}
	return nil
}

func a5ComparatorOrdinaryTrace(c a5ComparatorCase) func(*testing.T, a5Leaf) {
	return func(t *testing.T, leaf a5Leaf) {
		a5ComparatorRequireCase(t, leaf, "A5-T118/ordinary-on-off-command-accounting", c)
		a5ComparatorReferenceCheck(t)
		s, slug := c.make(t)
		rec := a5ComparatorShim(t)
		oldNew, oldHook, oldMeta := a3NewRunState, a3RunStateHook, a3NewRootMeta
		defer func() { a3NewRunState, a3RunStateHook, a3NewRootMeta = oldNew, oldHook, oldMeta }()
		var off, on []a5ComparatorEvent
		var offOutput a5ComparatorOutput
		for _, enabled := range []bool{false, true} {
			rec.reset(t)
			var st *a3RunState
			a3RunStateHook = func(s *a3RunState) { st = s }
			a3NewRunState = oldNew
			if !enabled {
				a3NewRunState = func(string) *a3RunState { return nil }
			}
			a3NewRootMeta = func() rootMeta {
				return &a5ComparatorMeta{rootMeta: oldMeta(), t: t, recorder: rec,
					phases: map[string]int{}, open: map[*os.Root]string{}}
			}
			got := a5ComparatorInvoke(t, s, slug, c)
			events := rec.read(t)
			t.Logf("A3 enabled=%v raw events:\n%s", enabled, a5ComparatorTraceString(events))
			trace := a5ComparatorGit(events, s.Root)
			if !enabled {
				off, offOutput = trace, got
				continue
			}
			on = trace
			a5ComparatorEqual(t, "ordinary on/off report", got, offOutput)
			a5ComparatorCheckLifetime(t, "on", st, events)
		}
		var ordinary []a5ComparatorEvent
		var root, shadow []a5ComparatorEvent
		var offCleanup, onCleanup []a5ComparatorEvent
		allocations := 0
		for _, e := range on {
			if len(e.Argv) == 6 && slices.Equal(e.Argv[:4], []string{"worktree", "add", "--detach", "-q"}) {
				allocations++
			}
			if a5ComparatorProbe(e) >= 0 {
				if e.CWD == "<root>" {
					root = append(root, e)
				} else {
					shadow = append(shadow, e)
				}
			} else {
				ordinary = append(ordinary, e)
			}
			if a5ComparatorCleanup(e) {
				onCleanup = append(onCleanup, e)
			}
		}
		for _, e := range off {
			if a5ComparatorProbe(e) >= 0 {
				t.Errorf("fully-off probe: %+v", e)
			}
			if a5ComparatorCleanup(e) {
				offCleanup = append(offCleanup, e)
			}
		}
		if allocations == 0 || len(root) != 3 || len(shadow) != 4*allocations || len(on) != len(off)+3+4*allocations {
			t.Errorf("actual on/off accounting: total %d/%d root=%d shadow=%d allocations=%d; want 3 + allocations*(3+1)",
				len(on), len(off), len(root), len(shadow), allocations)
		}
		if !reflect.DeepEqual(a5ComparatorGitCounts(ordinary), a5ComparatorGitCounts(off)) {
			t.Errorf("non-D47 full command counters changed:\non %s\noff %s", a5ComparatorTraceString(ordinary), a5ComparatorTraceString(off))
		}
		if len(onCleanup) != 2*allocations || !reflect.DeepEqual(a5ComparatorGitCounts(onCleanup), a5ComparatorGitCounts(offCleanup)) {
			t.Errorf("stable finalizer commands differ:\non %s\noff %s", a5ComparatorTraceString(onCleanup), a5ComparatorTraceString(offCleanup))
		}
		t.Logf("actual trace ON (%d):\n%s\nOFF (%d):\n%s\nroot admission:\n%s\nshadow admission incl binding:\n%s\ncleanup:\n%s",
			len(on), a5ComparatorTraceString(on), len(off), a5ComparatorTraceString(off),
			a5ComparatorTraceString(root), a5ComparatorTraceString(shadow), a5ComparatorTraceString(onCleanup))
	}
}

func a5ComparatorGoldenLeaves(add func(string, a5Case)) {
	for _, name := range a5ComparatorGoldenNames {
		add("A5-T118/release/"+name, a5Bind1(a5ComparatorT118Named, name))
	}
	for _, c := range a5ComparatorCases() {
		add("A5-T118/ordinary-on-off-command-accounting/"+c.name, a5Bind1(a5ComparatorOrdinaryTraceNamed, c.name))
	}
	add("A5-T118/reference-integrity", a5Fixed(a5ComparatorReferenceIntegrity))
}

// a5ComparatorT118Named decodes cases.json in the callback, not table
// construction: construction has no testing.T and must not silently omit a
// missing/corrupt corpus.
func a5ComparatorT118Named(name string) a5Callback {
	return func(t *testing.T, leaf a5Leaf) {
		cases := a5ComparatorGoldenCases(t)
		var matches []a5ComparatorGoldenCase
		for _, c := range cases {
			if c.Name == name {
				matches = append(matches, c)
			}
		}
		if len(matches) != 1 {
			t.Fatalf("case %s appears %d times in frozen corpus", name, len(matches))
		}
		a5ComparatorT118(matches[0])(t, leaf)
	}
}

func a5ComparatorOrdinaryTraceNamed(name string) a5Callback {
	return func(t *testing.T, leaf a5Leaf) {
		a5ComparatorOrdinaryTrace(a5ComparatorCaseNamed(t, name))(t, leaf)
	}
}

func a5ComparatorReferenceIntegrity(t *testing.T, leaf a5Leaf) {
	a5ComparatorRequire(t, leaf, "A5-T118", "reference-integrity")
	ref := a5ComparatorReferenceCheck(t)
	var names []string
	for _, c := range a5ComparatorGoldenCases(t) {
		names = append(names, c.Name)
	}
	if !slices.Equal(names, a5ComparatorGoldenNames) {
		t.Fatalf("registered cases differ from frozen corpus: %v", names)
	}
	if _, ok := ref.Files["cases.json"]; !ok {
		t.Fatal("case mapping is not authenticated by the artifact manifest")
	}
}

var a5ComparatorGoldenNames = []string{
	"t96-materialized", "t96-sparse", "t97-type-observer-off", "t98-confined-observer-off",
	"t98-lexical-parent", "t99-ancestor-absent", "t100-open-observer-off", "t101-one-member", "t101-two-members",
	"t102-nested-ordinary", "t103-ordinary-child", "t104-ordinary-parent", "t105-cached-fixture",
	"t106-one-member", "t106-two-members", "t106-ordinary-snapshot-error",
	"t107-late-alias", "t108-reset-fixture", "t109-recipe-absent", "t109-empty-recipe", "t109-no-patch",
	"t110-reset-error", "t110-terminal-after-reset", "t110-terminal-no-reset",
	"t111-target-v10", "t111-target-replay", "faulty-child", "unicode-ordinary",
}
