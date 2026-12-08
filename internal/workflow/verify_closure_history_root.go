package workflow

// Allocation ownership, W phases, the binding bracket, root-common
// establishment, the caller-spelling preflight and the captured-path
// finalizer (ADR-013 Amendment 5 D47, AE3, AE4, AE9).

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/tesseracode/tesserapatch/internal/gitutil"
)

// a3Tuple is a distinguishing root identity: Unix (Dev, Ino) or Windows
// FileIdInfo (VolumeSerialNumber, FileID). Compared as values only.
type a3Tuple struct {
	vol uint64
	id  [16]byte
}

// a3RawID is what an adapter read from one no-follow object.
type a3RawID struct {
	// legacy fields classify only and never enter a tuple (m1).
	legacyVol   uint32
	legacyIndex uint64
	exVol       uint64
	exID        [16]byte
	exOK        bool
}

// a3TupleFromRaw builds the identity tuple from the extended ID read only
// (m1 mutation site). An unsupported, all-zero or all-0xFF ID is invalid.
func a3TupleFromRaw(raw a3RawID) (a3Tuple, bool) {
	if !raw.exOK {
		return a3Tuple{}, false
	}
	var zero, ones [16]byte
	for i := range ones {
		ones[i] = 0xff
	}
	if raw.exID == zero || raw.exID == ones {
		return a3Tuple{}, false
	}
	return a3Tuple{vol: raw.exVol, id: raw.exID}, true
}

// a3ObsKind is AE3's root outcome for one observation.
type a3ObsKind int

const (
	a3ObsDir       a3ObsKind = iota // valid plain directory with tuple
	a3ObsNotExist                   // affirmative not-found: Latch
	a3ObsWrongType                  // classified non-dir/link/reparse: Latch
	a3ObsLocal                      // any other error: Local
)

type a3RootObs struct {
	kind        a3ObsKind
	tuple       a3Tuple
	closeFailed bool
}

// rootMeta is the phase-facing observer. a3RootAdapter implements it
// above the rootRawMeta syscall seam; tests may separately decorate
// dependency observations without replacing raw identity classification.
type rootMeta interface {
	// pathObserve is one no-follow path observation.
	pathObserve(path string) a3RootObs
	openRoot(path string) (*os.Root, error)
	// handleObserve observes the opened root itself.
	handleObserve(r *os.Root) a3RootObs
	// depLstat classifies one dependency prefix inside the root.
	depLstat(r *os.Root, rel string) string
	// closeRoot closes the phase's opened root exactly once.
	closeRoot(r *os.Root) error
}

// a3RootRecord is the trusted root's establishment record.
type a3RootRecord struct {
	root string
	// form is the caller `.git` entry's form at establishment: "dir"
	// or "gitfile". Step 6a refuses a change between the two forms.
	form string
}

// a3PhaseRecord is one W phase's immutable record.
type a3PhaseRecord struct {
	label     string
	name      string
	complete  bool
	rootLocal bool
	latched   bool
	obs       map[string]string
	trace     []string
}

// a3Alloc is one allocation's ownership record (D47).
type a3Alloc struct {
	slug    string
	label   string
	owner   string
	path    string
	tuple   a3Tuple
	tupleOK bool
	lost    bool
	// acquisitionLocal: first acquisition was a local failure.
	acquisitionLocal bool
	baseTree         string
	// baseCommit is the allocation's commit; baseTree resolves lazily.
	baseCommit string
	w1, w2, w3 *a3PhaseRecord
	// w1Retained is W1's handle-observed tuple.
	w1Retained a3Tuple
	w1OK       bool
	// admitted / admissionRef cache D47 initial admission per allocation.
	admitted     bool
	admissionRef *a3Refusal
	binding      []byte
	outcome      string
	outcomeErr   error
	finalized    bool
	// retained marks cleanup deferred to report finalization.
	retained bool
	trace    []string
}

func (a *a3Alloc) admissionRefusal() *a3Refusal {
	if a == nil {
		return a3Refuse(a3TokQueryFailed, "no shadow allocation is available")
	}
	return nil
}

// a3NewAlloc records first acquisition immediately after createShadow.
func (ctx *verifyRunContext) a3NewAlloc(slug, owner, path string) *a3Alloc {
	st := ctx.a3
	st.ordinals[slug]++
	a := &a3Alloc{slug: slug, label: fmt.Sprintf("shadow:%s:%d", slug, st.ordinals[slug]), owner: owner, path: path}
	o := st.meta.pathObserve(path)
	a.trace = append(a.trace, "acquire")
	switch o.kind {
	case a3ObsDir:
		if o.closeFailed {
			a.acquisitionLocal = true
			break
		}
		a.tuple, a.tupleOK = o.tuple, true
	case a3ObsNotExist, a3ObsWrongType:
		ctx.a3RootLoss(a)
	default:
		a.acquisitionLocal = true
	}
	st.allocs = append(st.allocs, a)
	return a
}

func (ctx *verifyRunContext) a3RootLoss(a *a3Alloc) {
	a.lost = true
	ctx.a3.setLatch(a3Cause{reason: a3TokQueryFailed, probe: "context-cwd", context: a.label,
		detail: "historical closure revalidation probe failed (context-cwd, query-failed, " + a.label + ")"})
}

func a3LocalD47(a *a3Alloc, class string) *a3Refusal {
	return &a3Refusal{token: a3TokQueryFailed, detail: "context-cwd@" + a.label + ": " + class}
}

// a3CheckOpenedRoot compares a handle observation with the saved
// pre-open operand (m2 mutation site): no lazy re-observation.
func a3CheckOpenedRoot(saved a3Tuple, handle a3RootObs) a3ObsKind {
	if handle.kind != a3ObsDir {
		return handle.kind
	}
	if handle.tuple != saved && !a3Mut("no-root-identity") {
		return a3ObsWrongType
	}
	if handle.closeFailed {
		return a3ObsLocal
	}
	return a3ObsDir
}

// a3CaptureW1 runs W1's ordered steps (m3 mutation site).
func (ctx *verifyRunContext) a3CaptureW1(a *a3Alloc, prefixes []string) *a3PhaseRecord {
	ph := &a3PhaseRecord{label: a.label, name: "W1", obs: map[string]string{}}
	a.w1 = ph
	if !a.tupleOK || a.lost {
		ph.rootLocal = true
		return ph
	}
	meta := ctx.a3.meta
	// (1) path observation Equal to the allocation tuple.
	o := meta.pathObserve(a.path)
	ph.trace = append(ph.trace, "path")
	if !ctx.a3PhaseRoot(a, ph, o, a.tuple) {
		return ph
	}
	// (2) OpenRoot.
	r, err := meta.openRoot(a.path)
	ph.trace = append(ph.trace, "open")
	if err != nil {
		ctx.a3OpenErr(a, ph, err)
		return ph
	}
	closed := false
	closeRoot := func() bool {
		if closed {
			return true
		}
		closed = true
		ph.trace = append(ph.trace, "close")
		return meta.closeRoot(r) == nil
	}
	defer closeRoot()
	// (3) handle observation Equal to (1).
	h := meta.handleObserve(r)
	ph.trace = append(ph.trace, "handle")
	if !ctx.a3PhaseRoot(a, ph, h, o.tuple) {
		return ph
	}
	// (4) pathname recheck Equal to (3), before any dependency read.
	o2 := meta.pathObserve(a.path)
	ph.trace = append(ph.trace, "recheck")
	if !ctx.a3PhaseRoot(a, ph, o2, h.tuple) {
		return ph
	}
	a.w1Retained, a.w1OK = h.tuple, true
	// (5) dependency reads.
	ctx.a3DepReads(meta, r, prefixes, ph)
	// (6) phase-end path observation.
	o3 := meta.pathObserve(a.path)
	ph.trace = append(ph.trace, "end")
	if !ctx.a3PhaseRoot(a, ph, o3, a.w1Retained) {
		ph.obs = map[string]string{}
		return ph
	}
	// (7) close.
	if !closeRoot() {
		ph.rootLocal = true
		ph.obs = map[string]string{}
		return ph
	}
	ph.complete = true
	return ph
}

// a3CaptureW23 runs W2 or W3.
func (ctx *verifyRunContext) a3CaptureW23(a *a3Alloc, name string, prefixes []string) *a3PhaseRecord {
	ph := &a3PhaseRecord{label: a.label, name: name, obs: map[string]string{}}
	if !a.w1OK || a.lost {
		ph.rootLocal = true
		return ph
	}
	meta := ctx.a3.meta
	o := meta.pathObserve(a.path)
	ph.trace = append(ph.trace, "path")
	if !ctx.a3PhaseRoot(a, ph, o, a.w1Retained) {
		return ph
	}
	r, err := meta.openRoot(a.path)
	ph.trace = append(ph.trace, "open")
	if err != nil {
		ctx.a3OpenErr(a, ph, err)
		return ph
	}
	closed := false
	closeRoot := func() bool {
		if closed {
			return true
		}
		closed = true
		ph.trace = append(ph.trace, "close")
		return meta.closeRoot(r) == nil
	}
	defer closeRoot()
	h := meta.handleObserve(r)
	ph.trace = append(ph.trace, "handle")
	if !ctx.a3PhaseRoot(a, ph, h, a.w1Retained) {
		return ph
	}
	ctx.a3DepReads(meta, r, prefixes, ph)
	o3 := meta.pathObserve(a.path)
	ph.trace = append(ph.trace, "end")
	if !ctx.a3PhaseRoot(a, ph, o3, a.w1Retained) {
		ph.obs = map[string]string{}
		return ph
	}
	if !closeRoot() {
		ph.rootLocal = true
		ph.obs = map[string]string{}
		return ph
	}
	ph.complete = true
	return ph
}

// a3PhaseRoot applies the root outcome table to one observation.
func (ctx *verifyRunContext) a3PhaseRoot(a *a3Alloc, ph *a3PhaseRecord, o a3RootObs, want a3Tuple) bool {
	switch a3CheckOpenedRoot(want, o) {
	case a3ObsDir:
		return true
	case a3ObsNotExist, a3ObsWrongType:
		ph.latched = true
		ph.obs = map[string]string{}
		ctx.a3RootLoss(a)
	default:
		ph.rootLocal = true
		ph.obs = map[string]string{}
	}
	return false
}

func (ctx *verifyRunContext) a3OpenErr(a *a3Alloc, ph *a3PhaseRecord, err error) {
	if errors.Is(err, fs.ErrNotExist) {
		ph.latched = true
		ctx.a3RootLoss(a)
		return
	}
	ph.rootLocal = true
}

// a3DepReads observes prefixes root to leaf with AE3's traversal rule.
func (ctx *verifyRunContext) a3DepReads(meta rootMeta, r *os.Root, prefixes []string, ph *a3PhaseRecord) {
	for _, p := range prefixes {
		if _, done := ph.obs[p]; done {
			continue
		}
		parent := ""
		if i := strings.LastIndexByte(p, '/'); i >= 0 {
			parent = p[:i]
		}
		if parent != "" {
			pc := ph.obs[parent]
			switch {
			case pc == "dir":
			case pc == "absent" || strings.HasPrefix(pc, "absent-by-ancestor"):
				anc := parent
				if strings.HasPrefix(pc, "absent-by-ancestor(") {
					anc = strings.TrimSuffix(strings.TrimPrefix(pc, "absent-by-ancestor("), ")")
				}
				ph.obs[p] = "absent-by-ancestor(" + anc + ")"
				continue
			default:
				anc := parent
				if strings.HasPrefix(pc, "not-observed(") {
					anc = strings.TrimSuffix(strings.TrimPrefix(pc, "not-observed("), ")")
				}
				ph.obs[p] = "not-observed(" + anc + ")"
				continue
			}
		}
		ph.trace = append(ph.trace, "dep:"+p)
		ph.obs[p] = meta.depLstat(r, filepath.FromSlash(p))
	}
}

// ── Root-common establishment and the bracket ────────────────────────────

const a3GitfileLimit = 1 << 20

// a3ReadFramed reads one metadata file through the raw reader seam and
// applies D47's reader bounds and framing (identical at establishment
// and 6a).
func a3ReadFramed(path string, gitfile bool) (val string, present bool, class string) {
	return a3FrameMeta(a3MetaRead(path, gitfile), gitfile)
}

// a3RawMeta is one raw metadata read, before bounds and framing.
type a3RawMeta struct {
	bytes      []byte
	absent     bool
	notRegular bool
	oversize   bool
	err        error
	// sampled is the size observed before the read; sized marks it valid.
	// A successful read of any other length is I/O uncertainty (D47
	// reader bounds: exact-length read).
	sampled int64
	sized   bool
}

// a3MetaRead is the raw metadata reader (test seam): tests inject the
// raw bytes or an I/O outcome; bounds and framing still apply.
var a3MetaRead = a3MetaReadFile

func a3MetaReadFile(path string, gitfile bool) a3RawMeta {
	fi, err := os.Lstat(path)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return a3RawMeta{absent: true}
		}
		return a3RawMeta{err: err}
	}
	if !fi.Mode().IsRegular() {
		return a3RawMeta{notRegular: true}
	}
	if gitfile && fi.Size() > a3GitfileLimit {
		return a3RawMeta{oversize: true}
	}
	b, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			// Vanished after the sample: uncertainty, never absence.
			return a3RawMeta{err: err}
		}
		return a3RawMeta{err: err}
	}
	return a3RawMeta{bytes: b, sampled: fi.Size(), sized: true}
}

// a3FrameMeta applies the reader bounds before trimming, then removes
// all trailing CR and LF bytes and nothing else.
func a3FrameMeta(r a3RawMeta, gitfile bool) (val string, present bool, class string) {
	switch {
	case r.absent:
		return "", false, ""
	case r.err != nil:
		return "", true, "identity-unavailable"
	case r.notRegular, r.oversize:
		return "", true, "noncanonical-root"
	}
	b := r.bytes
	if r.sized && int64(len(b)) != r.sampled {
		return "", true, "identity-unavailable"
	}
	if gitfile && len(b) > a3GitfileLimit {
		return "", true, "noncanonical-root"
	}
	if len(b) == 0 {
		return "", true, "noncanonical-root"
	}
	s := strings.TrimRight(string(b), "\r\n")
	if gitfile {
		if !strings.HasPrefix(s, "gitdir: ") {
			return "", true, "noncanonical-root"
		}
		s = strings.TrimPrefix(s, "gitdir: ")
	}
	if s == "" || strings.ContainsAny(s, "\x00\r\n") {
		return "", true, "noncanonical-root"
	}
	return s, true, ""
}

// a3VolumeKind classifies a spelling's volume over its bytes:
// "drive", "unc", "verbatim" (\\?\), "device" (\\.\) or "" (none).
func a3VolumeKind(p string) string {
	if len(p) >= 2 && p[1] == ':' && ((p[0] >= 'A' && p[0] <= 'Z') || (p[0] >= 'a' && p[0] <= 'z')) {
		return "drive"
	}
	isSep := func(c byte) bool { return c == '\\' || c == '/' }
	if len(p) >= 4 && isSep(p[0]) && isSep(p[1]) && (p[2] == '?' || p[2] == '.') && isSep(p[3]) {
		if p[2] == '?' {
			return "verbatim"
		}
		return "device"
	}
	if len(p) >= 3 && isSep(p[0]) && isSep(p[1]) && !isSep(p[2]) {
		return "unc"
	}
	return ""
}

// a3ClassifyOperand applies D47's raw operand classifier and returns the
// uncleaned joined string, or a refusal class.
func a3ClassifyOperand(op, base string, windows bool) (string, string) {
	if !windows {
		if strings.HasPrefix(op, "/") {
			return op, ""
		}
		return base + string(filepath.Separator) + op, ""
	}
	switch a3VolumeKind(op) {
	case "unc", "verbatim", "device":
		return "", "identity-unavailable"
	case "drive":
		if len(op) >= 3 && (op[2] == '\\' || op[2] == '/') {
			return op, ""
		}
		return "", "noncanonical-root"
	}
	if strings.HasPrefix(op, `\`) || strings.HasPrefix(op, "/") {
		return "", "noncanonical-root"
	}
	return base + string(filepath.Separator) + op, ""
}

// a3RootCommonRead reads the caller root's .git entry and the admin
// commondir, returning the cleaned retained common dir or a class; it
// stores the observed `.git` form ("dir" or "gitfile") in *form.
func a3RootCommonRead(root string, form *string) (string, string) {
	windows := filepath.Separator == '\\'
	dotgit := root + string(filepath.Separator) + ".git"
	fi, err := os.Lstat(dotgit)
	if err != nil {
		return "", "identity-unavailable"
	}
	var adminUncleaned string
	switch {
	case fi.IsDir():
		*form = "dir"
		adminUncleaned = dotgit
	case fi.Mode().IsRegular():
		*form = "gitfile"
		target, present, class := a3ReadFramed(dotgit, true)
		if class != "" {
			return "", class
		}
		if !present {
			// The gitfile disappeared between the form sample and the
			// read: I/O uncertainty, not an empty target.
			return "", "identity-unavailable"
		}
		j, c := a3ClassifyOperand(target, root, windows)
		if c != "" {
			return "", c
		}
		adminUncleaned = j
	default:
		return "", "noncanonical-root"
	}
	admin := filepath.Clean(adminUncleaned)
	if r, err := filepath.EvalSymlinks(adminUncleaned); err != nil {
		return "", "identity-unavailable"
	} else if r != admin {
		return "", "noncanonical-root"
	}
	cd, present, class := a3ReadFramed(filepath.Join(admin, "commondir"), false)
	if class != "" {
		return "", class
	}
	common := admin
	if present {
		j, c := a3ClassifyOperand(cd, adminUncleaned, windows)
		if c != "" {
			return "", c
		}
		common = filepath.Clean(j)
		r, err := filepath.EvalSymlinks(j)
		if err != nil {
			return "", "identity-unavailable"
		}
		if r != common {
			return "", "noncanonical-root"
		}
	}
	fi2, err := os.Stat(common)
	if err != nil {
		return "", "identity-unavailable"
	}
	if !fi2.IsDir() {
		return "", "noncanonical-root"
	}
	return common, ""
}

// a3EstablishRootCommon is the constructor-time establishment (m9 site).
func a3EstablishRootCommon(root string, sp a3SpellingFS) (string, string, a3RootRecord) {
	abs, err := filepath.Abs(root)
	if err != nil {
		return "", "identity-unavailable", a3RootRecord{}
	}
	var form string
	common, class := a3RootCommonRead(abs, &form)
	if class != "" {
		return "", class, a3RootRecord{root: abs}
	}
	return common, "", a3RootRecord{root: abs, form: form}
}

// a3SpellingFS is the injected seam of the caller-spelling preflight.
type a3SpellingFS interface {
	evalSymlinks(p string) (string, error)
	readDirNames(dir string) ([]string, error)
	separator() byte
}

type osSpellingFS struct{}

func (osSpellingFS) evalSymlinks(p string) (string, error) { return filepath.EvalSymlinks(p) }
func (osSpellingFS) readDirNames(dir string) ([]string, error) {
	f, err := os.Open(dir)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return f.Readdirnames(-1)
}
func (osSpellingFS) separator() byte { return filepath.Separator }

// a3SpellingPreflight is D47's refusal-only caller-spelling preflight
// over the allocation path and the retained root-common (m8 site).
func a3SpellingPreflight(sp a3SpellingFS, paths ...string) string {
	sep := sp.separator()
	need := map[string][]string{}
	var dirs []string
	for _, p := range paths {
		r, err := sp.evalSymlinks(p)
		if err != nil {
			return "identity-unavailable"
		}
		if r != p {
			return "noncanonical-root"
		}
		vol := ""
		rest := p
		if sep == '\\' {
			switch a3VolumeKind(p) {
			case "drive":
				vol, rest = p[:2], p[2:]
			case "":
				return "noncanonical-root"
			default:
				return "identity-unavailable"
			}
		}
		if len(rest) == 0 || rest[0] != sep {
			return "noncanonical-root"
		}
		comps := strings.Split(rest[1:], string(sep))
		parent := vol + string(sep)
		for _, c := range comps {
			if c == "" {
				return "noncanonical-root"
			}
			if _, ok := need[parent]; !ok {
				dirs = append(dirs, parent)
			}
			need[parent] = append(need[parent], c)
			if strings.HasSuffix(parent, string(sep)) {
				parent = parent + c
			} else {
				parent = parent + string(sep) + c
			}
		}
	}
	for _, d := range dirs {
		names, err := sp.readDirNames(d)
		if err != nil {
			return "identity-unavailable"
		}
		have := map[string]bool{}
		for _, n := range names {
			have[n] = true
		}
		for _, c := range need[d] {
			if !have[c] {
				return "noncanonical-root"
			}
		}
	}
	return ""
}

// a3BindContext runs the binding bracket (steps 2–8 incl. 6a) for one
// allocation (m7/m10 site). publish=false is initial admission.
func (ctx *verifyRunContext) a3BindContext(a *a3Alloc, publish bool) *a3Refusal {
	st := ctx.a3
	meta := st.meta
	// latchOut is the refusal after a latching observation: the
	// detecting admission keeps its specific R29 (D54); a publishing
	// bracket withdraws.
	latchOut := func() *a3Refusal {
		if publish {
			return st.latchRefusal()
		}
		return a3Refuse(a3TokQueryFailed, "context-cwd@%s", a.label)
	}
	a.trace = append(a.trace, "bracket")
	// 2. First Equal.
	o := meta.pathObserve(a.path)
	a.trace = append(a.trace, "first-equal")
	switch a3CheckOpenedRoot(a.tuple, o) {
	case a3ObsDir:
	case a3ObsNotExist, a3ObsWrongType:
		ctx.a3RootLoss(a)
		return latchOut()
	default:
		return a3LocalD47(a, "identity-unavailable")
	}
	// 3. D47 probes in the shadow cwd.
	a.trace = append(a.trace, "probes")
	if ref := a3AdmitContextHook(a.path, a.label); ref != nil {
		// A positive probe or a failed probe is an observation (D54): it
		// latches; the detecting admission keeps its specific R29.
		st.setLatch(a3CauseFromRefusal(ref, a.label))
		if publish {
			return st.latchRefusal()
		}
		return ref
	}
	// 4. Binding query, once.
	a.trace = append(a.trace, "query")
	top, gitdir, res, err := a3BindingQuery(a.path)
	raw := []byte(res.Stdout)
	// changed: at publication, a successful query whose bytes differ from
	// the saved binding is an affirmative change even when the new output
	// is malformed or a later registration read is inconclusive (D47).
	changed := publish && res.Ran && res.ExitCode == 0 && !bytes.Equal(raw, a.binding)
	gitView := func() *a3Refusal {
		if changed {
			ctx.a3RootLoss(a)
			return latchOut()
		}
		ctx.a3.setLatch(a3Cause{reason: a3TokQueryFailed, probe: "context-cwd", context: a.label,
			detail: "historical closure revalidation probe failed (context-cwd, query-failed, " + a.label + ")"})
		return latchOut()
	}
	if err != nil {
		return gitView()
	}
	// 5. Parse.
	a.trace = append(a.trace, "parse")
	host := func(p string) string { return filepath.FromSlash(p) }
	if strings.ContainsAny(top+gitdir, "\x00\r") || !filepath.IsAbs(host(top)) || !filepath.IsAbs(host(gitdir)) {
		return gitView()
	}
	if host(top) != a.path {
		ctx.a3RootLoss(a)
		return latchOut()
	}
	wt := st.rootCommon + string(filepath.Separator) + "worktrees" + string(filepath.Separator)
	gd := host(gitdir)
	if !strings.HasPrefix(gd, wt) {
		ctx.a3RootLoss(a)
		return latchOut()
	}
	name := strings.TrimPrefix(gd, wt)
	if name == "" || name == "." || name == ".." || strings.ContainsRune(name, filepath.Separator) {
		ctx.a3RootLoss(a)
		return latchOut()
	}
	// 6. Registration reads.
	a.trace = append(a.trace, "registration")
	cd, present, class := a3ReadFramed(filepath.Join(gd, "commondir"), false)
	if class != "" || !present {
		return gitView()
	}
	cdj, c := a3ClassifyOperand(cd, gd, filepath.Separator == '\\')
	if c != "" {
		return gitView()
	}
	cdr, err := filepath.EvalSymlinks(cdj)
	if err != nil {
		return gitView()
	}
	if cdr != st.rootCommon {
		// Affirmative only when it resolves to a different valid
		// directory; anything else cannot be completed conclusively.
		if fi, err := os.Stat(cdr); err != nil || !fi.IsDir() {
			return gitView()
		}
		ctx.a3RootLoss(a)
		return latchOut()
	}
	back, present, class := a3ReadFramed(filepath.Join(gd, "gitdir"), false)
	if class != "" || !present {
		return gitView()
	}
	bj, c := a3ClassifyOperand(back, gd, filepath.Separator == '\\')
	if c != "" {
		return gitView()
	}
	// Resolve the uncleaned operand, including any links before "..".
	// Comparing cleaned strings or only the parents can bind a different file.
	backPath, err := filepath.EvalSymlinks(bj)
	if err != nil {
		return gitView()
	}
	wantBack := filepath.Join(a.path, ".git")
	if filepath.Base(backPath) != ".git" {
		ctx.a3RootLoss(a)
		return latchOut()
	}
	// AE9 prices one identity check on the *resolved* backlink target.
	// Exact final entry plus Equal parent establishes precisely that file
	// even on volumes where Git precomposes the directory's name.
	if backPath != wantBack {
		switch a3CheckOpenedRoot(a.tuple, meta.pathObserve(filepath.Dir(backPath))) {
		case a3ObsDir:
		case a3ObsNotExist, a3ObsWrongType:
			ctx.a3RootLoss(a)
			return latchOut()
		default:
			return gitView()
		}
	}
	// 6a. Root-common freshness.
	a.trace = append(a.trace, "6a")
	var fform string
	fresh, fclass := a3RootCommonRead(st.rootMeta.root, &fform)
	if fclass != "" || fform != st.rootMeta.form || fresh != st.rootCommon {
		// 6a has its own root cause. Loss is justified only by the
		// independent changed binding already observed in this bracket.
		if changed {
			a.lost = true
		}
		cls := fclass
		if cls == "" {
			cls = "noncanonical-root"
		}
		st.setLatch(a3Cause{reason: a3TokQueryFailed, probe: "context-cwd", context: "root",
			detail: "historical closure revalidation probe failed (context-cwd, " + cls + ", root)"})
		return a3Refuse(a3TokQueryFailed, "context-cwd@root: %s", cls)
	}
	// 7. Last Equal.
	o2 := meta.pathObserve(a.path)
	a.trace = append(a.trace, "last-equal")
	switch a3CheckOpenedRoot(a.tuple, o2) {
	case a3ObsDir:
	case a3ObsNotExist, a3ObsWrongType:
		ctx.a3RootLoss(a)
		return latchOut()
	default:
		// An inconclusive endpoint cannot undo an observed binding change.
		if changed {
			ctx.a3RootLoss(a)
			return latchOut()
		}
		return a3LocalD47(a, "identity-unavailable")
	}
	// 8. Commit.
	if !publish {
		a.binding = append([]byte(nil), raw...)
		return nil
	}
	if !bytes.Equal(raw, a.binding) {
		ctx.a3RootLoss(a)
		return latchOut()
	}
	return nil
}

// a3BindingQuery runs the bracket's single binding query (test seam).
var a3BindingQuery = gitutil.BindingQuery

// a3AdmitContextHook runs the D47 probes in one context (test seam).
var a3AdmitContextHook = a3AdmitContext

// a3AdmitAllocation is D47's initial admission of one allocation,
// cached per allocation: preflight, then the binding bracket.
func (ctx *verifyRunContext) a3AdmitAllocation(a *a3Alloc) *a3Refusal {
	if a.admitted {
		if ctx.a3.latch != nil {
			return ctx.a3.latchRefusal()
		}
		return a.admissionRef
	}
	a.admitted = true
	a.admissionRef = ctx.a3AdmitAllocationUncached(a)
	return a.admissionRef
}

func (ctx *verifyRunContext) a3AdmitAllocationUncached(a *a3Alloc) *a3Refusal {
	st := ctx.a3
	if a.lost {
		ctx.a3RootLoss(a)
		return a3Refuse(a3TokQueryFailed, "context-cwd@%s", a.label)
	}
	if !a.tupleOK {
		return a3LocalD47(a, "identity-unavailable")
	}
	if st.rootClass != "" {
		return a3LocalD47(a, st.rootClass)
	}
	if st.rootCommon == "" {
		return a3LocalD47(a, "identity-unavailable")
	}
	if class := a3SpellingPreflight(st.spelling, a.path, st.rootCommon); class != "" {
		return a3LocalD47(a, class)
	}
	return ctx.a3BindContext(a, false)
}

// ── Finalizer ────────────────────────────────────────────────────────────

// pruneShadowAt is the captured-path finalizer's one cleanup decision
// (m4 site): it prunes only the captured path, never by owner.
func (ctx *verifyRunContext) pruneShadowAt(a *a3Alloc) {
	if a == nil || a.finalized {
		return
	}
	a.finalized = true
	if err := ctx.gitGate(); err != nil {
		a.outcome = "gate-refused"
		return
	}
	if !gitutil.ShadowPathOwned(ctx.root, a.owner, a.path) {
		a.outcome = "not-owned"
		return
	}
	if a.lost {
		a.outcome = "not-owned"
		return
	}
	if !a.tupleOK {
		a.outcome = "identity-unavailable"
		return
	}
	o := ctx.a3.meta.pathObserve(a.path)
	switch o.kind {
	case a3ObsDir:
		if o.tuple != a.tuple {
			a.lost = true
			a.outcome = "not-owned"
			return
		}
		if o.closeFailed {
			a.outcome = "identity-unavailable"
			return
		}
	case a3ObsNotExist:
		a.lost = true
		a.outcome = "absent"
		return
	case a3ObsWrongType:
		a.lost = true
		a.outcome = "not-owned"
		return
	default:
		a.outcome = "identity-unavailable"
		return
	}
	a.trace = append(a.trace, "delegate")
	if err := a3PathDelegate(ctx.root, a.owner, a.path, ctx.offlineEnv()); err != nil {
		a.outcome, a.outcomeErr = "failed", err
		return
	}
	a.outcome = "prune-completed"
}

// a3PathDelegate is the exported path-targeted gitutil prune delegate
// (test seam: fault and interleaving injection, A5-T129/A5-T140).
var a3PathDelegate = gitutil.PruneShadowPathEnv

var _ = time.Now
