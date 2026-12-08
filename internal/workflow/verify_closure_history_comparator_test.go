package workflow

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/tesseracode/tesserapatch/internal/store"
)

// The test executable doubles as a transparent Git recorder, including on
// Windows. No shell, external helper build, network or untracked file is used.
func init() {
	name := filepath.Base(os.Args[0])
	if (name != "git" && name != "git.exe") || os.Getenv("A5_COMPARATOR_REAL_GIT") == "" {
		return
	}
	cwd, err := os.Getwd()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(125)
	}
	e := a5ComparatorEvent{Kind: "git", CWD: cwd, Argv: os.Args[1:]}
	for _, arg := range e.Argv {
		if a5ComparatorPatchKind(arg) == "" {
			continue
		}
		b, err := os.ReadFile(arg)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(125)
		}
		if e.Inputs == nil {
			e.Inputs = map[string]string{}
		}
		e.Inputs[arg] = fmt.Sprintf("%x", sha256.Sum256(b))
	}
	if err := a5ComparatorAppend(os.Getenv("A5_COMPARATOR_TRACE"), e); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(125)
	}
	// A5-T144(f): remove a fixture path when one exact argv starts, so a
	// Git-free step's position relative to that command is observable.
	if spec := os.Getenv("A5_COMPARATOR_MOVE_AT"); spec != "" {
		parts := strings.Split(spec, "\n")
		if len(parts) == 3 && strings.Join(e.Argv, "\x1f") == parts[0] {
			if err := os.Rename(parts[1], parts[2]); err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(125)
			}
		}
	}
	if a5ComparatorFault(os.Getenv("A5_COMPARATOR_GIT_FAULT"), cwd, e.Argv) {
		fmt.Fprintln(os.Stderr, "a5-comparator-injected")
		os.Exit(128)
	}
	cmd := exec.Command(os.Getenv("A5_COMPARATOR_REAL_GIT"), os.Args[1:]...)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	if err := cmd.Run(); err != nil {
		var exit *exec.ExitError
		if errors.As(err, &exit) {
			os.Exit(exit.ExitCode())
		}
		fmt.Fprintln(os.Stderr, err)
		os.Exit(125)
	}
	os.Exit(0)
}

func a5ComparatorPatchKind(path string) string {
	if filepath.Base(filepath.Dir(path)) != "tpatch-verify" {
		return ""
	}
	for _, kind := range []string{"captured-patch", "overlap-patch"} {
		if strings.HasPrefix(filepath.Base(path), kind+"-") {
			return kind
		}
	}
	return ""
}

func a5ComparatorFault(fault, cwd string, args []string) bool {
	if !strings.Contains(filepath.ToSlash(cwd), "/.tpatch/shadow/") {
		return false
	}
	switch fault {
	case "snapshot":
		return slices.Equal(args, []string{"write-tree"})
	case "reset":
		return len(args) >= 3 && slices.Equal(args[:3], []string{"read-tree", "--reset", "-u"})
	case "terminal":
		return len(args) >= 2 && slices.Equal(args[:2], []string{"apply", "--check"})
	}
	return false
}

type a5ComparatorEvent struct {
	Kind   string            `json:"kind"`
	CWD    string            `json:"cwd,omitempty"`
	Argv   []string          `json:"argv,omitempty"`
	Inputs map[string]string `json:"input_sha256,omitempty"`
	Path   string            `json:"path,omitempty"`
	Phase  int               `json:"phase,omitempty"`
	Class  string            `json:"class,omitempty"`
}

func a5ComparatorAppend(path string, e a5ComparatorEvent) error {
	b, err := json.Marshal(e)
	if err != nil {
		return err
	}
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	_, writeErr := f.Write(append(b, '\n'))
	return errors.Join(writeErr, f.Close())
}

type a5ComparatorRecorder struct {
	path string
}

func a5ComparatorShim(t *testing.T) *a5ComparatorRecorder {
	t.Helper()
	realGit, err := exec.LookPath("git")
	if err != nil {
		t.Fatal(err)
	}
	realGit, err = filepath.Abs(realGit)
	if err != nil {
		t.Fatal(err)
	}
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	dir := a5CanonicalDir(t)
	name := "git"
	if strings.EqualFold(filepath.Ext(exe), ".exe") {
		name += ".exe"
	}
	in, err := os.Open(exe)
	if err != nil {
		t.Fatal(err)
	}
	out, err := os.OpenFile(filepath.Join(dir, name), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o755)
	if err != nil {
		in.Close()
		t.Fatal(err)
	}
	_, err = io.Copy(out, in)
	if err := errors.Join(err, in.Close(), out.Close()); err != nil {
		t.Fatal(err)
	}
	r := &a5ComparatorRecorder{path: filepath.Join(dir, "trace.jsonl")}
	t.Setenv("A5_COMPARATOR_REAL_GIT", realGit)
	t.Setenv("A5_COMPARATOR_TRACE", r.path)
	t.Setenv("A5_COMPARATOR_GIT_FAULT", "")
	t.Setenv("A5_COMPARATOR_MOVE_AT", "")
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	return r
}

func (r *a5ComparatorRecorder) reset(t *testing.T) {
	t.Helper()
	if err := os.WriteFile(r.path, nil, 0o600); err != nil {
		t.Fatal(err)
	}
}

func (r *a5ComparatorRecorder) read(t *testing.T) []a5ComparatorEvent {
	t.Helper()
	b, err := os.ReadFile(r.path)
	if err != nil {
		t.Fatal(err)
	}
	var events []a5ComparatorEvent
	dec := json.NewDecoder(bytes.NewReader(b))
	for {
		var e a5ComparatorEvent
		if err := dec.Decode(&e); err != nil {
			if err == io.EOF {
				break
			}
			t.Fatal(err)
		}
		events = append(events, e)
	}
	return events
}

type a5ComparatorMeta struct {
	rootMeta
	t        *testing.T
	recorder *a5ComparatorRecorder
	fault    bool
	phases   map[string]int
	open     map[*os.Root]string
}

func (m *a5ComparatorMeta) event(e a5ComparatorEvent) {
	m.t.Helper()
	if err := a5ComparatorAppend(m.recorder.path, e); err != nil {
		m.t.Fatal(err)
	}
}

func (m *a5ComparatorMeta) pathObserve(path string) a3RootObs {
	got := m.rootMeta.pathObserve(path)
	m.event(a5ComparatorEvent{Kind: "path", Path: path, Class: fmt.Sprint(got.kind)})
	return got
}

func (m *a5ComparatorMeta) openRoot(path string) (*os.Root, error) {
	r, err := m.rootMeta.openRoot(path)
	if err == nil {
		m.phases[path]++
		m.open[r] = path
	}
	m.event(a5ComparatorEvent{Kind: "open", Path: path, Phase: m.phases[path], Class: fmt.Sprint(err)})
	return r, err
}

func (m *a5ComparatorMeta) handleObserve(r *os.Root) a3RootObs {
	got := m.rootMeta.handleObserve(r)
	m.event(a5ComparatorEvent{Kind: "handle", Path: m.open[r], Class: fmt.Sprint(got.kind)})
	return got
}

func (m *a5ComparatorMeta) depLstat(r *os.Root, rel string) string {
	var got string
	if m.fault {
		// Fault only the dependency read, not identity, open or close.
		got = a3DepClass(nil, &os.PathError{Op: "lstat", Path: rel, Err: fs.ErrPermission}, false, false)
	} else {
		got = m.rootMeta.depLstat(r, rel)
	}
	m.event(a5ComparatorEvent{Kind: "prefix", CWD: m.open[r], Path: rel, Phase: m.phases[m.open[r]], Class: got})
	return got
}

func (m *a5ComparatorMeta) closeRoot(r *os.Root) error {
	path := m.open[r]
	err := m.rootMeta.closeRoot(r)
	delete(m.open, r)
	m.event(a5ComparatorEvent{Kind: "close", Path: path, Phase: m.phases[path], Class: fmt.Sprint(err)})
	return err
}

type a5ComparatorOutput struct {
	json, human []byte
	exit        int
}

func a5ComparatorRender(t *testing.T, r *VerifyReport, err error) a5ComparatorOutput {
	t.Helper()
	if r == nil {
		t.Fatalf("verify produced no report: %v", err)
	}
	var j, h bytes.Buffer
	if err := r.WriteJSONReport(&j); err != nil {
		t.Fatal(err)
	}
	r.WriteHumanReport(&h)
	code := r.ExitCode
	if err != nil {
		code = 2
	}
	return a5ComparatorOutput{a5ComparatorBlankClock(t, j.Bytes()), h.Bytes(), code}
}

var a5ComparatorClock = regexp.MustCompile(`("verified_at": )"[^"]*"`)

func a5ComparatorBlankClock(t *testing.T, b []byte) []byte {
	t.Helper()
	if !json.Valid(b) || !bytes.Contains(b, []byte(`"verified_at": `)) {
		t.Fatalf("not a real serialized verify report: %s", b)
	}
	return a5ComparatorClock.ReplaceAll(b, []byte(`${1}""`))
}

func a5ComparatorEqual(t *testing.T, label string, got, want a5ComparatorOutput) {
	t.Helper()
	if !bytes.Equal(got.json, want.json) {
		t.Errorf("%s JSON mismatch:\n got %s\nwant %s", label, got.json, want.json)
	}
	if !bytes.Equal(got.human, want.human) {
		t.Errorf("%s human mismatch:\n got %s\nwant %s", label, got.human, want.human)
	}
	if got.exit != want.exit {
		t.Errorf("%s exit %d, want %d", label, got.exit, want.exit)
	}
}

// Only unpredictable allocation paths and temporary patch filenames are
// mapped. A patch operand retains the SHA-256 of the bytes actually given to
// Git. OIDs, flags, argument boundaries, command order and cwd are retained.
func a5ComparatorGit(events []a5ComparatorEvent, root string) []a5ComparatorEvent {
	var paths []string
	for _, e := range events {
		if e.Kind == "git" && len(e.Argv) == 6 && slices.Equal(e.Argv[:4], []string{"worktree", "add", "--detach", "-q"}) {
			paths = append(paths, e.Argv[4])
		}
	}
	normalize := func(s string) string {
		for i, path := range paths {
			s = strings.ReplaceAll(s, path, fmt.Sprintf("<shadow-%d>", i+1))
		}
		return strings.ReplaceAll(s, root, "<root>")
	}
	var trace []a5ComparatorEvent
	for _, e := range events {
		if e.Kind != "git" {
			continue
		}
		e.CWD = normalize(e.CWD)
		e.Argv = append([]string(nil), e.Argv...)
		inputs := map[string]string{}
		for i, arg := range e.Argv {
			if hash, ok := e.Inputs[arg]; ok {
				e.Argv[i] = "<" + a5ComparatorPatchKind(arg) + "-sha256:" + hash + ">"
				inputs[e.Argv[i]] = hash
			} else {
				e.Argv[i] = normalize(arg)
			}
		}
		if len(inputs) != 0 {
			e.Inputs = inputs
		}
		trace = append(trace, e)
	}
	return trace
}

var a5ComparatorD47 = [][]string{
	{"config", "--null", "--show-scope", "--name-only", "--get-regexp", `^core\.(worktree|bare)$`},
	{"for-each-ref", "--count=1", "--format=%(refname)", "refs/replace/"},
	{"rev-parse", "--path-format=absolute", "--git-path", "info/grafts"},
	{"rev-parse", "--path-format=absolute", "--show-toplevel", "--absolute-git-dir"},
}

func a5ComparatorProbe(e a5ComparatorEvent) int {
	for i, args := range a5ComparatorD47 {
		if slices.Equal(e.Argv, args) {
			return i
		}
	}
	return -1
}

func a5ComparatorTraceString(trace []a5ComparatorEvent) string {
	b, err := json.MarshalIndent(trace, "", "  ")
	if err != nil {
		panic(err)
	}
	return string(b)
}

func a5ComparatorGitCounts(trace []a5ComparatorEvent) map[string]int {
	counts := map[string]int{}
	for _, e := range trace {
		b, err := json.Marshal(e)
		if err != nil {
			panic(err)
		}
		counts[string(b)]++
	}
	return counts
}

func a5ComparatorAdmissionTrace(trace []a5ComparatorEvent) []a5ComparatorEvent {
	var out []a5ComparatorEvent
	for _, e := range trace {
		if a5ComparatorProbe(e) >= 0 {
			out = append(out, e)
		}
	}
	return out
}

func a5ComparatorCleanup(e a5ComparatorEvent) bool {
	return e.Kind == "git" && len(e.Argv) >= 2 && e.Argv[0] == "worktree" && (e.Argv[1] == "remove" || e.Argv[1] == "prune")
}

func a5ComparatorCheckLifetime(t *testing.T, arm string, st *a3RunState, events []a5ComparatorEvent) {
	t.Helper()
	if st == nil || !st.capable || st.rootRefusal != nil || st.rootClass != "" || st.latch != nil {
		t.Fatalf("%s: ordinary D47 admission not healthy: %+v", arm, st)
	}
	if len(st.allocs) == 0 || len(st.envelopeCache) == 0 {
		t.Fatalf("%s: no real allocation/lexical derivation", arm)
	}
	if len(st.closureMemo) != 0 || len(st.listings) != 0 {
		t.Errorf("%s: non-consuming run performed proof/listing work", arm)
	}
	created := map[string]int{}
	removes, prunes := 0, 0
	for _, e := range events {
		if e.Kind != "git" {
			continue
		}
		if len(e.Argv) == 6 && slices.Equal(e.Argv[:4], []string{"worktree", "add", "--detach", "-q"}) {
			created[e.Argv[4]]++
		}
		if len(e.Argv) == 4 && slices.Equal(e.Argv[:3], []string{"worktree", "remove", "--force"}) {
			removes++
		}
		if slices.Equal(e.Argv, []string{"worktree", "prune"}) {
			prunes++
		}
	}
	if len(created) != len(st.allocs) || removes != len(st.allocs) || prunes != len(st.allocs) {
		t.Errorf("%s: actual allocations/records/remove/prune = %d/%d/%d/%d; every execution, including nested, needs its own record and exactly two cleanup commands",
			arm, len(created), len(st.allocs), removes, prunes)
	}
	rootProbes := []int{}
	for _, e := range events {
		if e.Kind == "git" && e.CWD == st.rootMeta.root && a5ComparatorProbe(e) >= 0 {
			rootProbes = append(rootProbes, a5ComparatorProbe(e))
		}
	}
	if !slices.Equal(rootProbes, []int{0, 1, 2}) {
		t.Errorf("%s root probes %v, want exactly config/replace/grafts", arm, rootProbes)
	}
	t.Logf("%s actual root probe sequence=%v; allocations=%d final removes=%d final prunes=%d",
		arm, rootProbes, len(created), removes, prunes)
	for _, a := range st.allocs {
		if created[a.path] != 1 {
			t.Errorf("%s: allocation record has no unique actual worktree-add: %s", arm, a.label)
		}
		var probes []int
		add, binding, firstOpen, snapshot, reset, remove, prune := -1, -1, -1, -1, -1, -1, -1
		var pathsBeforeBinding, opens, closes, prefixes int
		for i, e := range events {
			if e.Kind == "path" && e.Path == a.path && binding < 0 {
				pathsBeforeBinding++
			}
			if e.Kind == "open" && e.Path == a.path {
				opens++
				if firstOpen < 0 {
					firstOpen = i
				}
			}
			if e.Kind == "close" && e.Path == a.path {
				closes++
			}
			if e.Kind == "prefix" && e.CWD == a.path {
				prefixes++
				if arm == "faulted" && e.Class != "inconclusive" {
					t.Errorf("faulted read was not non-ENOENT: %+v", e)
				}
			}
			if e.Kind != "git" {
				continue
			}
			if len(e.Argv) == 6 && slices.Equal(e.Argv[:4], []string{"worktree", "add", "--detach", "-q"}) && e.Argv[4] == a.path {
				add = i
			}
			if e.CWD == a.path {
				if p := a5ComparatorProbe(e); p >= 0 {
					probes = append(probes, p)
					if p == 3 {
						binding = i
					}
				}
				if slices.Equal(e.Argv, []string{"write-tree"}) {
					snapshot = i
				}
				if len(e.Argv) >= 3 && slices.Equal(e.Argv[:3], []string{"read-tree", "--reset", "-u"}) {
					reset = i
				}
			}
			if slices.Equal(e.Argv, []string{"worktree", "remove", "--force", a.path}) {
				remove = i
			}
			if remove >= 0 && i > remove && slices.Equal(e.Argv, []string{"worktree", "prune"}) && prune < 0 {
				prune = i
			}
		}
		if !slices.Equal(probes, []int{0, 1, 2, 3}) || add < 0 || binding <= add || pathsBeforeBinding != 2 {
			t.Errorf("%s %s: admission probes=%v add=%d binding=%d pre-binding identity reads=%d; want acquire, first Equal, 3+1 queries",
				arm, a.label, probes, add, binding, pathsBeforeBinding)
		}
		if !a.admitted || a.admissionRef != nil || len(a.binding) == 0 || !slices.Contains(a.trace, "last-equal") {
			t.Errorf("%s %s: missing successful real binding bracket: %+v", arm, a.label, a)
		}
		if binding < 0 || binding+1 >= len(events) || events[binding+1].Kind != "path" || events[binding+1].Path != a.path {
			t.Errorf("%s %s: binding query did not close with its actual Equal observation", arm, a.label)
		}
		if remove < binding || prune <= remove {
			t.Errorf("%s %s: missing ordered remove/prune finalizer (%d, %d)", arm, a.label, remove, prune)
		}
		if _, err := os.Lstat(a.path); !errors.Is(err, fs.ErrNotExist) {
			t.Errorf("%s %s: shadow survived finalizer: %v", arm, a.label, err)
		}
		if gd := a5ComparatorRegistration(t, a); gd != "" {
			if _, err := os.Lstat(gd); !errors.Is(err, fs.ErrNotExist) {
				t.Errorf("%s %s: Git registration survived finalizer: %v", arm, a.label, err)
			}
		}
		t.Logf("%s %s actual shadow probes=%v pre-binding identity reads=%d; W opens/closes=%d/%d prefix calls=%d; cleanup indices=%d,%d",
			arm, a.label, probes, pathsBeforeBinding, opens, closes, prefixes, remove, prune)
		if arm == "off" {
			if opens != 0 || closes != 0 || prefixes != 0 || a.w1 != nil || a.w2 != nil || a.w3 != nil || a.finalized {
				t.Errorf("capture-off performed capture or new finalizer: %s", a.label)
			}
			continue
		}
		wantPhases := 1
		if snapshot >= 0 {
			wantPhases++
		}
		if reset >= 0 {
			wantPhases++
		}
		if firstOpen <= binding || opens != wantPhases || closes != opens || prefixes == 0 {
			t.Errorf("%s %s: capture firstOpen=%d binding=%d opens/closes=%d/%d want=%d prefixes=%d",
				arm, a.label, firstOpen, binding, opens, closes, wantPhases, prefixes)
		}
		// Metadata events and subprocess events share one append-only log,
		// so these are observations of order, not an inferred call count.
		closedPhases := map[int]int{}
		for i, e := range events {
			if e.Kind == "close" && e.Path == a.path {
				closedPhases[e.Phase] = i
			}
		}
		for i, e := range events {
			if e.Kind == "git" && i > binding && firstOpen >= 0 && i < closedPhases[1] {
				t.Errorf("%s %s: Git ran before W1 closed: %+v", arm, a.label, e)
			}
			if e.Kind == "open" && e.Path == a.path &&
				(e.Phase == 2 && i <= snapshot || e.Phase == 3 && i <= reset) {
				t.Errorf("%s %s: W%d opened before its successful snapshot/reset", arm, a.label, e.Phase)
			}
		}
		for i, ph := range []*a3PhaseRecord{a.w1, a.w2, a.w3} {
			reached := i == 0 || i == 1 && snapshot >= 0 || i == 2 && reset >= 0
			if reached && (ph == nil || !ph.complete || ph.rootLocal || ph.latched || len(ph.obs) == 0) {
				t.Errorf("%s %s: reached W%d has no complete evidence: %+v", arm, a.label, i+1, ph)
			}
			if !reached && ph != nil {
				t.Errorf("%s %s: captured unreached W%d", arm, a.label, i+1)
			}
		}
		if !a.finalized || a.outcome != "prune-completed" {
			t.Errorf("%s %s: ordinary captured lifetime not closed: finalized=%v retained=%v outcome=%q",
				arm, a.label, a.finalized, a.retained, a.outcome)
		}
		if strings.Contains(a.owner, ".overlap-") {
			lastWork, enclosingAdd, enclosingRemove := -1, -1, -1
			for i, e := range events {
				if e.Kind == "git" && !a5ComparatorCleanup(e) {
					lastWork = i
				}
				if e.Kind == "git" && len(e.Argv) == 6 &&
					slices.Equal(e.Argv[:4], []string{"worktree", "add", "--detach", "-q"}) &&
					!strings.Contains(filepath.Base(e.Argv[4]), ".overlap-") && i < add {
					enclosingAdd = i
					enclosingRemove = -1
					for j, later := range events {
						if slices.Equal(later.Argv, []string{"worktree", "remove", "--force", e.Argv[4]}) {
							enclosingRemove = j
						}
					}
				}
			}
			if remove <= lastWork {
				t.Errorf("%s %s: successful nested pass pruned before context close (remove=%d last Git work=%d)",
					arm, a.label, remove, lastWork)
			}
			if enclosingAdd >= 0 && enclosingRemove <= add {
				t.Errorf("%s %s: parent's allocation did not survive into E6 (parent remove=%d child add=%d)",
					arm, a.label, enclosingRemove, add)
			}
		}
	}
}

func a5ComparatorRegistration(t *testing.T, a *a3Alloc) string {
	t.Helper()
	lines := strings.Split(string(a.binding), "\n")
	if len(lines) != 3 || lines[2] != "" || !filepath.IsAbs(filepath.FromSlash(lines[1])) {
		t.Errorf("%s has no actual two-line binding to a registered Git directory", a.label)
		return ""
	}
	return filepath.FromSlash(lines[1])
}

func a5ComparatorMemoLifetime(t *testing.T, ctx *verifyRunContext) {
	t.Helper()
	if ctx.a3 == nil {
		return // The separate T118 fully-off arm has no A3 ownership records.
	}
	n := 0
	for _, a := range ctx.a3.allocs {
		if !strings.HasPrefix(a.owner, "child.overlap-") {
			continue
		}
		n++
		_, err := os.Stat(filepath.Join(a.path, ".git"))
		if ctx.a3.captureOff {
			if !errors.Is(err, fs.ErrNotExist) {
				t.Errorf("capture-off extended the released nested lifetime: %s (%v)", a.label, err)
			}
		} else if err != nil || a.finalized || a.outcome != "" {
			t.Errorf("cached nested pass lost its live allocation before context close: %s finalized=%v outcome=%s error=%v",
				a.label, a.finalized, a.outcome, err)
		}
		if gd := a5ComparatorRegistration(t, a); gd != "" && !ctx.a3.captureOff {
			if info, err := os.Stat(gd); err != nil || !info.IsDir() {
				t.Errorf("cached nested pass lost its actual Git registration: %s (%v)", a.label, err)
			}
		}
	}
	if n != 1 {
		t.Errorf("memo pass must carry exactly one real nested execution, got %d", n)
	}
	events := (&a5ComparatorRecorder{path: os.Getenv("A5_COMPARATOR_TRACE")}).read(t)
	open := 0
	for _, e := range events {
		if e.Kind == "open" {
			open++
		}
		if e.Kind == "close" {
			open--
		}
	}
	if open != 0 {
		t.Errorf("nested memo retention holds %d observation handles", open)
	}
}

func a5ComparatorRepositoryState(t *testing.T, root string) map[string][32]byte {
	t.Helper()
	state := map[string][32]byte{}
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		if d.IsDir() {
			if rel == ".git" || rel == ".tpatch/shadow" || rel == ".tpatch/local" {
				return filepath.SkipDir
			}
			return nil
		}
		b, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		state[rel] = sha256.Sum256(b)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{".git/HEAD", ".git/index"} {
		b, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(name)))
		if err != nil {
			t.Fatal(err)
		}
		state[name] = sha256.Sum256(b)
	}
	return state
}

type a5ComparatorCase struct {
	name string
	make func(*testing.T) (*store.Store, string)
	mode string
}

func a5ComparatorClean(t *testing.T) (*store.Store, string) {
	f, slug := a5Control(t)
	return f.s, slug
}

func a5ComparatorForward(t *testing.T) (*store.Store, string) {
	f := newA5Fixture(t)
	f.feature("forward")
	if err := f.s.WriteArtifact("forward", "apply-recipe.json", mustJSON(t, ApplyRecipe{
		Feature: "forward", Operations: []RecipeOperation{{Type: "write-file", Path: "gen/forward.txt", Content: "forward\n"}},
	})); err != nil {
		t.Fatal(err)
	}
	return f.s, "forward"
}

func a5ComparatorEarly(t *testing.T) (*store.Store, string) {
	f, slug := a5Control(t)
	st, err := f.s.LoadFeatureStatus("provider")
	if err != nil {
		t.Fatal(err)
	}
	st.State = store.StateUnapplied
	if err := f.s.SaveFeatureStatus(st); err != nil {
		t.Fatal(err)
	}
	return f.s, slug
}

func a5ComparatorNested(parent string) func(*testing.T) (*store.Store, string) {
	return func(t *testing.T) (*store.Store, string) {
		f := newA5OverlapFixture(t)
		f.feature(parent)
		f.land(parent, ovPath, featureBody(nil), true)
		f.feature("child", parent)
		f.land("child", ovPath, childBody(), true)
		f.feature("middle")
		f.land("middle", "src/mid.txt", "middle\n", true)
		return f.s, parent
	}
}

func a5ComparatorAll(parent string) func(*testing.T) (*store.Store, string) {
	return func(t *testing.T) (*store.Store, string) {
		f := newA5OverlapFixture(t)
		f.feature(parent)
		f.land(parent, ovPath, featureBody(nil), true)
		f.feature("middle")
		f.land("middle", "src/mid.txt", featureBody(nil), true)
		f.feature("child", parent, "middle")
		f.landFiles("child", true, ovPath, childBody(), "src/mid.txt", childBody())
		return f.s, parent
	}
}

func a5ComparatorCases() []a5ComparatorCase {
	return []a5ComparatorCase{
		{"forward", a5ComparatorForward, "single"},
		{"clean-landed", a5ComparatorClean, "single"},
		{"early-fail-fast", a5ComparatorEarly, "single"},
		{"nested-memo-cold", a5ComparatorNested("parent"), "cold"},
		{"nested-memo-warm", a5ComparatorNested("parent"), "warm"},
		{"all-parent-first", a5ComparatorAll("a-parent"), "all"},
		{"all-parent-last", a5ComparatorAll("z-parent"), "all"},
	}
}

func a5ComparatorInvoke(t *testing.T, s *store.Store, slug string, c a5ComparatorCase) a5ComparatorOutput {
	t.Helper()
	mode := c.mode
	if mode == "all" {
		r, err := RunVerifyAll(s, VerifyOptions{NoWrite: true})
		if err != nil || r == nil {
			t.Fatalf("RunVerifyAll: %v", err)
		}
		var order []string
		for _, e := range r.Features {
			order = append(order, e.Slug)
			if e.Slug == slug || e.Slug == "middle" {
				if e.Report == nil || e.Report.OverlapAssessment == nil ||
					e.Report.OverlapAssessment.VerdictEffect != OverlapVerdictEffectCurrentAnchorPassed ||
					len(e.Report.OverlapAssessment.Descendants) != 1 ||
					e.Report.OverlapAssessment.Descendants[0].Slug != "child" {
					t.Fatalf("--all did not consume the shared child's real E6 pass for %s: %+v", e.Slug, e.Report)
				}
			}
		}
		// The case name, not the fixture's slug, fixes the required order.
		// Equal indices mean the operand is middle itself, which has no order.
		parentFirst, known := map[string]bool{"all-parent-first": true, "all-parent-last": false}[c.name]
		parentAt, middleAt := slices.Index(order, slug), slices.Index(order, "middle")
		if !known || parentAt < 0 || middleAt < 0 || parentAt == middleAt || (parentAt < middleAt) != parentFirst {
			t.Fatalf("--all case %s did not exercise its required order: %v", c.name, order)
		}
		var j, h bytes.Buffer
		enc := json.NewEncoder(&j)
		enc.SetIndent("", "  ")
		if err := enc.Encode(r); err != nil {
			t.Fatal(err)
		}
		r.WriteHumanAggregate(&h)
		code := 0
		if r.HasFailures() {
			code = 2
		}
		return a5ComparatorOutput{a5ComparatorBlankClock(t, j.Bytes()), h.Bytes(), code}
	}
	if mode == "single" {
		r, err := RunVerify(s, slug, VerifyOptions{NoWrite: true})
		got := a5ComparatorRender(t, r, err)
		a5ComparatorRequireObserved(t, c.name, r, got)
		return got
	}
	ctx := newVerifyRunContext(s)
	defer ctx.closeA3()
	if mode == "warm" {
		if got := ctx.sameRunDescendantVerify(s, "child"); !got.passed {
			t.Fatalf("warm memo child failed: %+v", got)
		}
		a5ComparatorMemoLifetime(t, ctx)
	}
	entry, present := ctx.overlapVerifyMemo["child"]
	wantWarm := c.name == "nested-memo-warm"
	if present != wantWarm || present && !entry.passed {
		t.Fatalf("case %s child cached=%t passed=%t before parent, want cached=%t",
			c.name, present, entry.passed, wantWarm)
	}
	r, err := runVerifyWithContext(s, slug, VerifyOptions{NoWrite: true}, ctx)
	if r == nil || r.OverlapAssessment == nil || len(ctx.overlapVerifyMemo) != 1 {
		t.Fatalf("real E6/memo was not reached: report=%+v memo=%+v", r, ctx.overlapVerifyMemo)
	}
	a := r.OverlapAssessment
	if a.VerdictEffect != OverlapVerdictEffectCurrentAnchorPassed ||
		len(a.Descendants) != 1 || a.Descendants[0].Slug != "child" {
		t.Fatalf("case %s did not consume the child's real E6 pass: class=%s effect=%s descendants=%+v",
			c.name, a.Class, a.VerdictEffect, a.Descendants)
	}
	a5ComparatorMemoLifetime(t, ctx)
	tracePath := os.Getenv("A5_COMPARATOR_TRACE")
	before, readErr := os.ReadFile(tracePath)
	if readErr != nil {
		t.Fatal(readErr)
	}
	if got := ctx.sameRunDescendantVerify(s, "child"); !got.passed {
		t.Fatalf("memo reuse failed: %+v", got)
	}
	after, readErr := os.ReadFile(tracePath)
	if readErr != nil || !bytes.Equal(before, after) {
		t.Fatalf("memo hit executed Git or observer work: %v", readErr)
	}
	return a5ComparatorRender(t, r, err)
}

func a5ComparatorT95(c a5ComparatorCase) func(*testing.T, a5Leaf) {
	return func(t *testing.T, leaf a5Leaf) {
		a5ComparatorRequireCase(t, leaf, "A5-T95", c)
		s, slug := c.make(t)
		initial := a5ComparatorRepositoryState(t, s.Root)
		rec := a5ComparatorShim(t)
		oldFactory, oldHook := a3NewRootMeta, a3RunStateHook
		defer func() { a3NewRootMeta, a3RunStateHook = oldFactory, oldHook }()
		var baseline a5ComparatorOutput
		var baselineTrace []a5ComparatorEvent
		for _, arm := range []string{"on", "off", "faulted"} {
			var st *a3RunState
			var m *a5ComparatorMeta
			a3NewRootMeta = func() rootMeta {
				m = &a5ComparatorMeta{rootMeta: oldFactory(), t: t, recorder: rec, fault: arm == "faulted",
					phases: map[string]int{}, open: map[*os.Root]string{}}
				return m
			}
			a3RunStateHook = func(s *a3RunState) { st = s; s.captureOff = arm == "off" }
			rec.reset(t)
			got := a5ComparatorInvoke(t, s, slug, c)
			events := rec.read(t)
			trace := a5ComparatorGit(events, s.Root)
			if !reflect.DeepEqual(a5ComparatorRepositoryState(t, s.Root), initial) {
				t.Errorf("%s changed the caller files, feature records or real index", arm)
			}
			t.Logf("%s raw execution events (unaltered argv/cwd and native metadata calls):\n%s", arm, a5ComparatorTraceString(events))
			t.Logf("%s full actual Git trace (%d commands):\n%s", arm, len(trace), a5ComparatorTraceString(trace))
			a5ComparatorCheckLifetime(t, arm, st, events)
			if c.mode == "all" && (len(st.allocs) != 4 || st.ordinals["child"] != 2) {
				t.Errorf("%s --all did not reuse one nested execution: allocations=%d child executions=%d",
					arm, len(st.allocs), st.ordinals["child"])
			}
			if m == nil || len(m.open) != 0 {
				t.Errorf("%s: opened roots leaked", arm)
			}
			if bytes.Contains(got.json, []byte("closure_explanations")) || bytes.Contains(got.human, []byte("Amendment 5")) {
				t.Errorf("%s: ordinary fixture consumed A3", arm)
			}
			if c.name == "forward" {
				env := st.envelopeCache[slug+"\x00true"]
				derived := false
				if env != nil && env.refusal == nil && !env.lexicalVeto {
					for _, tuple := range env.lexical {
						derived = derived || tuple.slug == slug && tuple.kind == "recipe-op" && tuple.path == "gen/forward.txt"
					}
				}
				if !derived || !bytes.Contains(got.json, []byte(`"target_mode": "forward"`)) {
					t.Errorf("%s did not derive the real forward recipe envelope in forward mode", arm)
				}
			}
			if c.name == "early-fail-fast" {
				if got.exit != 2 || !bytes.Contains(got.json, []byte(`"failed_at": "parent-unapplied"`)) {
					t.Errorf("ordinary fail-fast not reached: %s", got.json)
				}
			} else if got.exit != 0 {
				t.Errorf("%s ordinary fixture failed: %s", arm, got.json)
			}
			if arm == "on" {
				baseline, baselineTrace = got, trace
			} else {
				a5ComparatorEqual(t, arm, got, baseline)
				if !reflect.DeepEqual(a5ComparatorGitCounts(trace), a5ComparatorGitCounts(baselineTrace)) {
					t.Errorf("%s full actual argv/cwd counters differ from capture-on:\n%s", arm, a5ComparatorTraceString(trace))
				}
				if !reflect.DeepEqual(a5ComparatorAdmissionTrace(trace), a5ComparatorAdmissionTrace(baselineTrace)) {
					t.Errorf("%s actual D47 argv/cwd sequence differs from capture-on:\n%s", arm, a5ComparatorTraceString(trace))
				}
			}
		}
	}
}

func a5ComparatorLeaves(add func(string, a5Case)) {
	for _, c := range a5ComparatorCases() {
		add("A5-T95/"+c.name, a5Bind1(a5ComparatorT95Named, c.name))
	}
	a5ComparatorGoldenLeaves(add)
}

// a5ComparatorCaseNamed resolves the single case registered under name, so
// a leaf's typed binding names exactly the case it executes.
func a5ComparatorCaseNamed(t *testing.T, name string) a5ComparatorCase {
	t.Helper()
	var matches []a5ComparatorCase
	for _, c := range a5ComparatorCases() {
		if c.name == name {
			matches = append(matches, c)
		}
	}
	if len(matches) != 1 {
		t.Fatalf("comparator case %s appears %d times", name, len(matches))
	}
	return matches[0]
}

// a5ComparatorRequire runs inside the comparator that does the work. The
// typed binding authenticates the registered wrapper and its argument; this
// checks that the wrapper handed this comparator its own family's leaf for
// this case.
func a5ComparatorRequire(t *testing.T, leaf a5Leaf, family, name string) {
	t.Helper()
	if want := family + "/" + name; leaf.path != want {
		t.Fatalf("comparator for %s received leaf %q", want, leaf.path)
	}
}

// a5ComparatorModes is the execution mode each case name requires, kept
// apart from the case descriptors so that one edit cannot change both.
var a5ComparatorModes = map[string]string{
	"forward": "single", "clean-landed": "single", "early-fail-fast": "single",
	"nested-memo-cold": "cold", "nested-memo-warm": "warm",
	"all-parent-first": "all", "all-parent-last": "all",
}

// a5ComparatorObserved is what each single-run case's actual report must
// show. Like a5ComparatorModes it is kept apart from the case descriptors,
// because a descriptor's fixture factory cannot certify what it runs.
var a5ComparatorObserved = map[string]struct {
	targetMode, failedAt string
	exit                 int
}{
	"forward":         {TargetModeForward, "", 0},
	"clean-landed":    {TargetModeLanded, "", 0},
	"early-fail-fast": {TargetModeLanded, FailedAtParentUnapplied, 2},
}

func a5ComparatorRequireObserved(t *testing.T, name string, r *VerifyReport, got a5ComparatorOutput) {
	t.Helper()
	want, ok := a5ComparatorObserved[name]
	if !ok || r.TargetMode != want.targetMode || r.FailedAt != want.failedAt || got.exit != want.exit {
		t.Fatalf("single case %s observed target_mode=%q failed_at=%q exit=%d, want %+v",
			name, r.TargetMode, r.FailedAt, got.exit, want)
	}
	if name == "clean-landed" {
		v8 := checkByID(t, r, CheckPostApplyPatchReplayClean)
		if v8.Skipped || !v8.Passed || v8.AnchorResults["current"] != CurrentMaterializedClean {
			t.Fatalf("clean current anchor: skipped=%t passed=%t current=%q, want materialized-clean",
				v8.Skipped, v8.Passed, v8.AnchorResults["current"])
		}
	}
}

func a5ComparatorRequireCase(t *testing.T, leaf a5Leaf, family string, c a5ComparatorCase) {
	t.Helper()
	a5ComparatorRequire(t, leaf, family, c.name)
	if mode, ok := a5ComparatorModes[c.name]; !ok || c.mode != mode {
		t.Fatalf("comparator case %s has mode %q, want %q", c.name, c.mode, mode)
	}
}

func a5ComparatorT95Named(name string) a5Callback {
	return func(t *testing.T, leaf a5Leaf) {
		a5ComparatorT95(a5ComparatorCaseNamed(t, name))(t, leaf)
	}
}
