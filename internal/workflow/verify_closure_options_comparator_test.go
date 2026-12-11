package workflow

// ADR-013 Amendment 6 D65 release comparator (A6-T49, with the CLI half of
// A6-T1 in internal/cli): default output of the current build against
// unmodified v0.23.0, with no lift step.

import (
	"bytes"
	"crypto/sha1"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/tesseracode/tesserapatch/internal/store"
)

const a6ComparatorRelease = "78c421179f8dc440c0a3c18beb340c55019c1396"

// a6ComparatorCase maps one frozen golden to its repository snapshot. A
// single case verifies Slug under an optional Git fault; an all case runs
// `verify --all` on the snapshot.
type a6ComparatorCase struct {
	Name    string `json:"name"`
	Mode    string `json:"mode"`
	Corpus  string `json:"corpus"`
	Fixture string `json:"fixture"`
	Slug    string `json:"slug,omitempty"`
	Fault   string `json:"fault,omitempty"`
}

type a6ComparatorReference struct {
	Commit       string                    `json:"commit"`
	Tree         string                    `json:"tree"`
	ArchiveSHA   string                    `json:"source_archive_sha256"`
	BinarySHA    string                    `json:"reference_binary_sha256"`
	Archive      []string                  `json:"archive"`
	Build        []string                  `json:"build"`
	Commands     [][]string                `json:"commands"`
	Files        map[string]string         `json:"files_sha256"`
	SourceProofs []a5ComparatorSourceProof `json:"source_proofs"`
}

// a6ComparatorForm is one recorded CLI invocation: its argv after
// `tpatch --path <root>`, exit and exact output streams.
type a6ComparatorForm struct {
	Argv           []string
	Exit           int
	Stdout, Stderr []byte
}

var a6ComparatorCorpora = []string{"a5-comparator", "a6-comparator"}

// a6ComparatorRead reads one artifact named relative to testdata. Only
// the two comparator directories are readable, one level deep.
func a6ComparatorRead(t *testing.T, rel string) []byte {
	t.Helper()
	dir, base, ok := strings.Cut(rel, "/")
	if !ok || !slices.Contains(a6ComparatorCorpora, dir) || base == "" || filepath.Base(base) != base || strings.ContainsAny(base, `\:`) {
		t.Fatalf("invalid comparator artifact name %q", rel)
	}
	b, err := os.ReadFile(filepath.Join("testdata", dir, base))
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func a6ComparatorArchiveName(c a6ComparatorCase) string {
	return c.Corpus + "-comparator/" + c.Fixture + ".tar.gz"
}

func a6ComparatorGoldenName(c a6ComparatorCase) string {
	return "a6-comparator/" + c.Name + ".golden"
}

// a6ComparatorSingleForms are the default single-feature invocations: the
// --no-write JSON, human and quiet outputs, then the writing JSON form.
func a6ComparatorSingleForms(slug string) [][]string {
	return [][]string{
		{"verify", slug, "--no-write", "--json", "--quiet"},
		{"verify", slug, "--no-write"},
		{"verify", slug, "--no-write", "--quiet"},
		{"verify", slug, "--json", "--quiet"},
	}
}

func a6ComparatorAllForms() [][]string {
	return [][]string{
		{"verify", "--all", "--no-write", "--json", "--quiet"},
		{"verify", "--all", "--no-write"},
		{"verify", "--all", "--no-write", "--quiet"},
	}
}

func a6ComparatorForms(c a6ComparatorCase) [][]string {
	if c.Mode == "all" {
		return a6ComparatorAllForms()
	}
	return a6ComparatorSingleForms(c.Slug)
}

// a6ComparatorFormat is the golden framing: explicit byte lengths, so any
// output byte (including a missing or extra newline) is pinned.
func a6ComparatorFormat(forms []a6ComparatorForm) []byte {
	var b bytes.Buffer
	for _, f := range forms {
		fmt.Fprintf(&b, "$ %s\nexit %d\nstdout %d\n", strings.Join(f.Argv, " "), f.Exit, len(f.Stdout))
		b.Write(f.Stdout)
		fmt.Fprintf(&b, "\nstderr %d\n", len(f.Stderr))
		b.Write(f.Stderr)
		b.WriteByte('\n')
	}
	return b.Bytes()
}

// a6ComparatorParse is a6ComparatorFormat's strict inverse: the parsed
// forms must re-encode to the identical bytes.
func a6ComparatorParse(t *testing.T, b []byte) []a6ComparatorForm {
	t.Helper()
	rest := b
	line := func() string {
		i := bytes.IndexByte(rest, '\n')
		if i < 0 {
			t.Fatal("truncated comparator golden")
		}
		s := string(rest[:i])
		rest = rest[i+1:]
		return s
	}
	field := func(prefix string) int {
		s, ok := strings.CutPrefix(line(), prefix+" ")
		n, err := strconv.Atoi(s)
		if !ok || err != nil || n < 0 || strconv.Itoa(n) != s {
			t.Fatalf("invalid comparator golden %s line", prefix)
		}
		return n
	}
	chunk := func(n int) []byte {
		if len(rest) < n+1 || rest[n] != '\n' {
			t.Fatal("comparator golden stream length mismatch")
		}
		out := rest[:n:n]
		rest = rest[n+1:]
		return out
	}
	var forms []a6ComparatorForm
	for len(rest) > 0 {
		argv, ok := strings.CutPrefix(line(), "$ ")
		if !ok {
			t.Fatal("comparator golden block does not start with $")
		}
		f := a6ComparatorForm{Argv: strings.Split(argv, " "), Exit: field("exit")}
		f.Stdout = chunk(field("stdout"))
		f.Stderr = chunk(field("stderr"))
		if !utf8.Valid(f.Stdout) || !utf8.Valid(f.Stderr) {
			t.Fatal("comparator golden output is not UTF-8")
		}
		forms = append(forms, f)
	}
	if !bytes.Equal(a6ComparatorFormat(forms), b) {
		t.Fatal("comparator golden does not round-trip")
	}
	return forms
}

var a6ComparatorClockField = regexp.MustCompile(`("verified_at": )"[^"]*"`)

// a6ComparatorBlankClock blanks every verified_at value, the only
// normalization applied to candidate bytes. An aggregate whose rows carry
// no report has none.
func a6ComparatorBlankClock(t *testing.T, b []byte) []byte {
	t.Helper()
	if !json.Valid(b) {
		t.Fatalf("not a serialized JSON report: %s", b)
	}
	return a6ComparatorClockField.ReplaceAll(b, []byte(`${1}""`))
}

// a6ComparatorExpectJSON is the expected JSON: the golden with its clock
// blanked and every repository.git_version recorded on the reference host
// replaced, in expected bytes only, by this host's Git (U16-97). The
// recorded version must be the only one present.
func a6ComparatorExpectJSON(t *testing.T, golden []byte, host string) []byte {
	t.Helper()
	b := a6ComparatorBlankClock(t, golden)
	n := len(a5ComparatorGitVersionField.FindAll(b, -1))
	if n != bytes.Count(b, []byte(`"git_version": "`+a5ComparatorRecordedGitVersion+`"`)) {
		t.Fatalf("golden carries a git_version other than %q", a5ComparatorRecordedGitVersion)
	}
	quoted, err := json.Marshal(host)
	if err != nil {
		t.Fatal(err)
	}
	return a5ComparatorGitVersionField.ReplaceAllLiteral(b, append([]byte(`"git_version": `), quoted...))
}

func a6ComparatorReferenceCheck(t *testing.T) a6ComparatorReference {
	t.Helper()
	var ref a6ComparatorReference
	if err := json.Unmarshal(a6ComparatorRead(t, "a6-comparator/reference.json"), &ref); err != nil {
		t.Fatal(err)
	}
	if ref.Commit != a6ComparatorRelease ||
		len(ref.Tree) != 40 || len(ref.ArchiveSHA) != 64 || len(ref.BinarySHA) != 64 {
		t.Fatalf("reference does not identify unmodified v0.23.0: %+v", ref)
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
	pins := map[string]string{
		"internal/workflow/verify.go":     `const verifySchemaVersion = "1.4"`,
		"internal/workflow/verify_all.go": `const aggregateSchemaVersion = "1.0"`,
		"internal/cli/verify.go":          "func runVerifyAll(",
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
		if !bytes.Contains(p.Data, []byte(pins[path])) || bytes.Contains(p.Data, []byte("closure_options")) {
			t.Fatalf("the pinned release source %s is not v0.23.0's default serializer", path)
		}
	}
	if len(ref.Files) == 0 || len(ref.Archive) == 0 || len(ref.Build) == 0 || len(ref.Commands) == 0 {
		t.Fatal("incomplete release generation provenance")
	}
	for name, want := range ref.Files {
		if len(want) != 64 {
			t.Fatalf("invalid reference artifact entry %q", name)
		}
		got := sha256.Sum256(a6ComparatorRead(t, name))
		if hex.EncodeToString(got[:]) != want {
			t.Fatalf("frozen release artifact changed: %s", name)
		}
	}
	return ref
}

func a6ComparatorCases(t *testing.T) []a6ComparatorCase {
	t.Helper()
	var cases []a6ComparatorCase
	if err := json.Unmarshal(a6ComparatorRead(t, "a6-comparator/cases.json"), &cases); err != nil {
		t.Fatal(err)
	}
	if len(cases) == 0 {
		t.Fatal("empty release comparator corpus")
	}
	return cases
}

// a6ComparatorCaseNamed decodes cases.json in the callback: table
// construction has no testing.T and must not silently omit a case.
func a6ComparatorCaseNamed(t *testing.T, name string) (a6ComparatorCase, a6ComparatorReference) {
	t.Helper()
	ref := a6ComparatorReferenceCheck(t)
	var matches []a6ComparatorCase
	for _, c := range a6ComparatorCases(t) {
		if c.Name == name {
			matches = append(matches, c)
		}
	}
	if len(matches) != 1 {
		t.Fatalf("case %s appears %d times in the frozen corpus", name, len(matches))
	}
	c := matches[0]
	for _, f := range []string{"a6-comparator/cases.json", a6ComparatorArchiveName(c), a6ComparatorGoldenName(c)} {
		if _, ok := ref.Files[f]; !ok {
			t.Fatalf("case artifact is not in the frozen manifest: %s", f)
		}
	}
	return c, ref
}

// a6ComparatorRestore restores a case's snapshot into a fresh canonical
// directory.
func a6ComparatorRestore(t *testing.T, c a6ComparatorCase) *store.Store {
	t.Helper()
	return a5ComparatorRestoreArchive(t, a6ComparatorRead(t, a6ComparatorArchiveName(c)))
}

// a6ComparatorGolden parses a case's golden and requires exactly its
// forms, in order.
func a6ComparatorGolden(t *testing.T, c a6ComparatorCase) []a6ComparatorForm {
	t.Helper()
	forms := a6ComparatorParse(t, a6ComparatorRead(t, a6ComparatorGoldenName(c)))
	want := a6ComparatorForms(c)
	if len(forms) != len(want) {
		t.Fatalf("%s: %d recorded forms, want %d", c.Name, len(forms), len(want))
	}
	for i, f := range forms {
		if !slices.Equal(f.Argv, want[i]) {
			t.Fatalf("%s form %d is %q, want %q", c.Name, i, f.Argv, want[i])
		}
	}
	return forms
}

// a6ComparatorObserved is what each A6 shape's released default run must
// show, kept apart from cases.json so a corpus edit cannot change both
// (A6.1: E1 explains, E3 and E6 (k = 33) refuse at their default bound,
// E9 refuses explaining-state: no released upstream-merged path).
var a6ComparatorObserved = map[string]string{
	"a6-e1":     "explained",
	"a6-e3":     "R29 " + a3TokWalkBound,
	"a6-e6-k33": "R29 " + a3TokLandingsBound,
	"a6-e9":     "R29 " + a3TokExplainingState,
}

// a6ComparatorNames is the frozen corpus, in cases.json order.
var a6ComparatorNames = []string{
	"a5-e1-one-explained-client", "a5-e1-sparse-client", "a5-lexical-parent-client", "a5-t108-fresh-client",
	"a5-two-explained-client", "a5-nested-ordinary-parent", "a5-ordinary-child-dclient", "a5-ordinary-parent-client",
	"a5-ordinary-child-client", "a5-e1-one-explained-client-snapshot", "a5-two-explained-client-snapshot",
	"a5-control-client-snapshot", "a5-t107-alias-client", "a5-recipe-absent-client", "a5-empty-recipe-client",
	"a5-no-patch-forward", "a5-control-client-reset", "a5-control-client-terminal", "a5-recipe-absent-client-terminal",
	"a5-target-v10-client", "a5-target-replay-client", "a5-faulty-child-dclient", "a5-unicode-ordinary-unicode",
	"a6-e1", "a6-e3", "a6-e6-k33", "a6-e9",
	"all-a5-control", "all-a5-control-two", "all-a5-e1-one-explained", "all-a5-e1-sparse", "all-a5-empty-recipe",
	"all-a5-faulty-child", "all-a5-lexical-parent", "all-a5-nested-ordinary", "all-a5-no-patch",
	"all-a5-ordinary-child", "all-a5-ordinary-parent", "all-a5-recipe-absent", "all-a5-t107-alias",
	"all-a5-t108-fresh", "all-a5-target-replay", "all-a5-target-v10", "all-a5-two-explained",
	"all-a5-unicode-ordinary", "all-a6-e1", "all-a6-e3", "all-a6-e6-k33", "all-a6-e9",
}

// a6ComparatorLeaves registers the release comparator's required
// TestA5Windows leaves (D65 CI).
func a6ComparatorLeaves(add a5Register) {
	for _, name := range a6ComparatorNames {
		add("A6-T49/release/"+name, a5Bind1(a6ComparatorT49Named, name))
	}
	add("A6-T49/reference-integrity", a5Fixed(a6ComparatorReferenceIntegrity))
}

// TestA6T49ReleaseComparator runs the comparator outside the Windows gate
// too, so a filtered `-run TestA6` covers it.
func TestA6T49ReleaseComparator(t *testing.T) {
	for _, name := range a6ComparatorNames {
		t.Run("A6-T49/release/"+name, func(t *testing.T) {
			a6ComparatorT49Named(name)(t, a5Leaf{path: "A6-T49/release/" + name})
		})
	}
	t.Run("A6-T49/reference-integrity", func(t *testing.T) {
		a6ComparatorReferenceIntegrity(t, a5Leaf{path: "A6-T49/reference-integrity"})
	})
}

func a6ComparatorReferenceIntegrity(t *testing.T, leaf a5Leaf) {
	a5ComparatorRequire(t, leaf, "A6-T49", "reference-integrity")
	ref := a6ComparatorReferenceCheck(t)
	var names []string
	files := map[string]bool{"a6-comparator/cases.json": true}
	for _, c := range a6ComparatorCases(t) {
		names = append(names, c.Name)
		if !slices.Contains([]string{"a5", "a6"}, c.Corpus) || (c.Mode == "all") != (c.Slug == "") ||
			(c.Mode != "all" && c.Mode != "single") || (c.Mode == "all" && c.Fault != "") {
			t.Fatalf("invalid case %+v", c)
		}
		a6ComparatorGolden(t, c)
		files[a6ComparatorArchiveName(c)], files[a6ComparatorGoldenName(c)] = true, true
	}
	if !slices.Equal(names, a6ComparatorNames) {
		t.Fatalf("registered cases differ from the frozen corpus: %v", names)
	}
	for name := range ref.Files {
		if !files[name] {
			t.Errorf("manifest pins an artifact no case uses: %s", name)
		}
	}
	for name := range files {
		if _, ok := ref.Files[name]; !ok {
			t.Errorf("case artifact is not pinned: %s", name)
		}
	}
	var a5ref a5ComparatorReference
	if err := json.Unmarshal(a5ComparatorData(t, "reference.json"), &a5ref); err != nil {
		t.Fatal(err)
	}
	for name, sum := range ref.Files {
		if base, ok := strings.CutPrefix(name, "a5-comparator/"); ok && a5ref.Files[base] != sum {
			t.Errorf("A5 snapshot %s differs from its own release manifest", base)
		}
	}
}

func a6ComparatorT49Named(name string) a5Callback {
	return func(t *testing.T, leaf a5Leaf) {
		a5ComparatorRequire(t, leaf, "A6-T49/release", name)
		c, ref := a6ComparatorCaseNamed(t, name)
		forms := a6ComparatorGolden(t, c)
		hostGit := a5ComparatorHostGitVersion(t)
		a5ComparatorShim(t)
		if real := os.Getenv("A5_COMPARATOR_REAL_GIT"); real != hostGit.path {
			t.Fatalf("recording shim delegates to %q, but the host Git probe ran %q", real, hostGit.path)
		}
		t.Setenv("A5_COMPARATOR_GIT_FAULT", c.Fault)
		for i := 1; i < 3; i++ {
			if forms[i].Exit != forms[0].Exit {
				t.Fatalf("%s: no-write forms disagree on exit", name)
			}
		}
		if c.Mode == "all" {
			a6ComparatorCheckAll(t, c, forms, hostGit.version)
		} else {
			a6ComparatorCheckSingle(t, c, forms, hostGit.version)
		}
		t.Logf("v0.23.0 %s %s: JSON (clock blank, expected-only git_version %q), human, quiet and exit %d equal, no lift",
			ref.Commit, name, hostGit.version, forms[0].Exit)
	}
}

func a6ComparatorCheckSingle(t *testing.T, c a6ComparatorCase, forms []a6ComparatorForm, host string) {
	t.Helper()
	s := a6ComparatorRestore(t, c)
	r, err := RunVerify(s, c.Slug, VerifyOptions{NoWrite: true})
	got := a5ComparatorRender(t, r, err)
	if r.SchemaVersion != "1.4" || r.ClosureOptions != nil {
		t.Fatalf("default run is not the released surface: schema %q options %+v", r.SchemaVersion, r.ClosureOptions)
	}
	if err := a5ComparatorGitVersionOnce(got.json, host); err != nil {
		t.Errorf("candidate report: %v", err)
	}
	quiet := []byte(fmt.Sprintf("verify %s — %s\n", r.Slug, r.Verdict))
	want := a5ComparatorOutput{json: a6ComparatorExpectJSON(t, forms[0].Stdout, host), human: forms[1].Stdout, exit: forms[0].Exit}
	a5ComparatorEqual(t, c.Name, got, want)
	if !bytes.Equal(quiet, forms[2].Stdout) {
		t.Errorf("%s quiet line %q, want %q", c.Name, quiet, forms[2].Stdout)
	}
	if obs, ok := a6ComparatorObserved[c.Name]; ok {
		a6ComparatorRequireObserved(t, r, obs)
	}
	// The writing form, on a fresh restoration: a default run needs no
	// --no-write.
	w := a6ComparatorRestore(t, c)
	rw, err := RunVerify(w, c.Slug, VerifyOptions{})
	gotW := a5ComparatorRender(t, rw, err)
	if !bytes.Equal(gotW.json, a6ComparatorExpectJSON(t, forms[3].Stdout, host)) || gotW.exit != forms[3].Exit {
		t.Errorf("%s writing form differs:\n got %s exit %d\nwant %s exit %d", c.Name, gotW.json, gotW.exit, forms[3].Stdout, forms[3].Exit)
	}
}

func a6ComparatorRequireObserved(t *testing.T, r *VerifyReport, obs string) {
	t.Helper()
	if obs == "explained" {
		if r.ExitCode != 0 || len(r.ClosureExplanations) != 1 {
			t.Fatalf("A6 shape does not explain: exit %d %+v", r.ExitCode, r.ClosureExplanations)
		}
		return
	}
	a5RequireRefused(t, r, "provider", strings.TrimPrefix(obs, "R29 "))
}

func a6ComparatorCheckAll(t *testing.T, c a6ComparatorCase, forms []a6ComparatorForm, host string) {
	t.Helper()
	s := a6ComparatorRestore(t, c)
	r, err := RunVerifyAll(s, VerifyOptions{NoWrite: true})
	if err != nil {
		t.Fatalf("RunVerifyAll: %v", err)
	}
	if r.SchemaVersion != "1.0" || r.ClosureOptions != nil {
		t.Fatalf("default --all is not the released surface: schema %q options %+v", r.SchemaVersion, r.ClosureOptions)
	}
	var j, h bytes.Buffer
	enc := json.NewEncoder(&j)
	enc.SetIndent("", "  ")
	if err := enc.Encode(r); err != nil {
		t.Fatal(err)
	}
	r.WriteHumanAggregate(&h)
	exit := 0
	if r.HasFailures() {
		exit = 2
	}
	got := a5ComparatorOutput{json: a6ComparatorBlankClock(t, j.Bytes()), human: h.Bytes(), exit: exit}
	want := a5ComparatorOutput{json: a6ComparatorExpectJSON(t, forms[0].Stdout, host), human: forms[1].Stdout, exit: forms[0].Exit}
	a5ComparatorEqual(t, c.Name, got, want)
	quiet := []byte(fmt.Sprintf("verify --all: %d passed, %d failed, %d skipped, %d error\n",
		r.Summary.Passed, r.Summary.Failed, r.Summary.Skipped, r.Summary.Error))
	if !bytes.Equal(quiet, forms[2].Stdout) {
		t.Errorf("%s quiet line %q, want %q", c.Name, quiet, forms[2].Stdout)
	}
}

// a6ComparatorDefaultHolds is A6-T1's mutation check: the candidate's
// default single run of one frozen case equals v0.23.0's bytes.
func a6ComparatorDefaultHolds(t *testing.T, name string) bool {
	t.Helper()
	c, _ := a6ComparatorCaseNamed(t, name)
	forms := a6ComparatorGolden(t, c)
	host := a5ComparatorHostGitVersion(t).version
	s := a6ComparatorRestore(t, c)
	r, err := RunVerify(s, c.Slug, VerifyOptions{NoWrite: true})
	got := a5ComparatorRender(t, r, err)
	return bytes.Equal(got.json, a6ComparatorExpectJSON(t, forms[0].Stdout, host)) &&
		bytes.Equal(got.human, forms[1].Stdout) && got.exit == forms[0].Exit
}
