package recipereceipt

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// LaneFindingCap bounds the findings one observation retains; the
// total is still counted, and the refusal is computed from every
// finding, so a workspace of any size is classified completely.
const LaneFindingCap = 256

// pendingSlugCap bounds the pending lanes a multiple-pending refusal names.
const pendingSlugCap = 8

// laneChunk bounds every directory read: lanes are listed in chunks of
// no-follow metadata, never whole.
const laneChunk = 256

// errLaneChanged is the cause when a lane object vanished or was
// replaced between its listing and its open, or when the two passes of
// one inspection disagree.
var errLaneChanged = errors.New("changed during inspection")

// laneHostSupported selects the native, descriptor-relative scan. Tests
// clear it to exercise the portable refusal path on a native host.
var laneHostSupported = nativeLaneHost

// beforeLaneOpen runs before every directory open below the workspace
// root with that directory's host path; tests use it to change the tree
// in that window. laneReaddir lets tests observe each chunk's bound.
var (
	beforeLaneOpen = func(string) {}
	laneReaddir    = (*os.File).Readdir
)

// laneComponent reports a single, non-special path component.
func laneComponent(name string) bool {
	return name != "" && name != "." && name != ".." && !strings.ContainsAny(name, "/\\\x00")
}

// smallest keeps the k least items offered under less in O(k) memory;
// over records that more than k were offered.
type smallest[T any] struct {
	k    int
	less func(a, b T) bool
	h    []T // max-heap under less: h[0] is the greatest kept item
	over bool
}

func (s *smallest[T]) offer(v T) {
	if len(s.h) < s.k {
		s.h = append(s.h, v)
		for i := len(s.h) - 1; i > 0; {
			p := (i - 1) / 2
			if !s.less(s.h[p], s.h[i]) {
				break
			}
			s.h[p], s.h[i] = s.h[i], s.h[p]
			i = p
		}
		return
	}
	s.over = true
	if s.k == 0 || !s.less(v, s.h[0]) {
		return
	}
	s.h[0] = v
	for i := 0; ; {
		m, l := i, 2*i+1
		if l < len(s.h) && s.less(s.h[m], s.h[l]) {
			m = l
		}
		if r := l + 1; r < len(s.h) && s.less(s.h[m], s.h[r]) {
			m = r
		}
		if m == i {
			return
		}
		s.h[i], s.h[m] = s.h[m], s.h[i]
		i = m
	}
}

// sorted returns the kept items in ascending order.
func (s *smallest[T]) sorted() []T {
	out := append([]T(nil), s.h...)
	sort.Slice(out, func(i, j int) bool { return s.less(out[i], out[j]) })
	return out
}

func findingLess(a, b LaneFinding) bool {
	if a.Detail != b.Detail {
		return a.Detail < b.Detail
	}
	if a.Code != b.Code {
		return a.Code < b.Code
	}
	return a.Slug < b.Slug
}

func entryLess(a, b LaneEntry) bool { return a.Path < b.Path }

// laneReducer folds findings, in any order, into the one refusal they
// require and a bounded, sorted sample of them.
type laneReducer struct {
	total    int
	conflict *LaneFinding // the least conflict
	pending  int
	required LaneFinding // the least pending finding
	slugs    smallest[string]
	kept     smallest[LaneFinding]
}

func newLaneReducer() *laneReducer {
	return &laneReducer{
		slugs: smallest[string]{k: pendingSlugCap, less: func(a, b string) bool { return a < b }},
		kept:  smallest[LaneFinding]{k: LaneFindingCap, less: findingLess},
	}
}

func (r *laneReducer) add(f LaneFinding) {
	r.total++
	r.kept.offer(f)
	switch f.Code {
	case CodeRecoveryConflict:
		if r.conflict == nil || findingLess(f, *r.conflict) {
			c := f
			r.conflict = &c
		}
	case CodeRecoveryRequired:
		if r.pending == 0 || findingLess(f, r.required) {
			r.required = f
		}
		r.pending++
		r.slugs.offer(f.Slug)
	}
}

// refusalKind is the lane kind of the finding refusal() reports, or
// LaneKindUnknown when it reports more than one pending lane or none.
func (r *laneReducer) refusalKind() LaneKind {
	switch {
	case r.conflict != nil:
		return r.conflict.Kind
	case r.pending == 1:
		return r.required.Kind
	}
	return LaneKindUnknown
}

// refusal: any conflict outranks required recovery, and more than one
// pending lane is a conflict, because a workspace admits one #19
// transaction (A7.3) and no lane may be picked as "the" pending one.
func (r *laneReducer) refusal() *Refusal {
	switch {
	case r.conflict != nil:
		return &Refusal{Code: CodeRecoveryConflict, Exit: ExitPolicy, Detail: r.conflict.Detail}
	case r.pending == 0:
		return nil
	case r.pending == 1:
		return &Refusal{Code: CodeRecoveryRequired, Exit: ExitPolicy, Detail: r.required.Detail}
	}
	names := r.slugs.sorted()
	list := strings.Join(names, ", ")
	if more := r.pending - len(names); more > 0 {
		list += fmt.Sprintf(", and %d more", more)
	}
	return &Refusal{Code: CodeRecoveryConflict, Exit: ExitPolicy,
		Detail: fmt.Sprintf("%s has more than one lane holding journal.json (%s)", RecipeLaneRoot, list)}
}

func (r *laneReducer) same(o *laneReducer) bool {
	a, b := r.refusal(), o.refusal()
	if (a == nil) != (b == nil) || (a != nil && (a.Code != b.Code || a.Detail != b.Detail)) {
		return false
	}
	if r.total != o.total || r.pending != o.pending {
		return false
	}
	x, y := r.kept.sorted(), o.kept.sorted()
	if len(x) != len(y) {
		return false
	}
	for i := range x {
		if x[i] != y[i] {
			return false
		}
	}
	return true
}

// txnFinding classifies one recipe-txn directory from at most its first
// two member names and, when its only member is journal.json, that
// member's own file type. Only a regular journal.json is pending.
func txnFinding(slug, lane string, names []string, kind fs.FileMode) (LaneFinding, bool) {
	switch {
	case len(names) == 0:
		return LaneFinding{}, false
	case len(names) == 1 && names[0] == "journal.json":
		if kind.Type() == 0 {
			return LaneFinding{Code: CodeRecoveryRequired, Slug: slug, Detail: DisplayPath(lane+"/recipe-txn") + " holds journal.json, so a recipe transaction may be pending (not decoded)", Kind: LaneKindRecipe}, true
		}
		return LaneFinding{Code: CodeRecoveryConflict, Slug: slug, Detail: DisplayPath(lane+"/recipe-txn/journal.json") + " is not a regular file", Kind: LaneKindRecipe}, true
	}
	return LaneFinding{Code: CodeRecoveryConflict, Slug: slug, Detail: DisplayPath(lane+"/recipe-txn") + " holds unrecognized entries", Kind: LaneKindRecipe}, true
}

// laneObservation is one complete pass over every lane: the
// workspace-wide reduction and, when a feature is in focus, that
// feature's own view, all from the same reads.
type laneObservation struct {
	red               *laneReducer
	focus             string
	state             LaneState
	feature           string
	entries           []LaneEntry
	truncated         bool
	correctionSubject string
	// failKind is the lane kind being read when the walk failed.
	failKind LaneKind
}

func (o *laneObservation) add(f LaneFinding) {
	o.red.add(f)
	if o.focus == "" || f.Slug != o.focus || f.Code == CodeEmptyLane {
		return
	}
	switch {
	case f.Code == CodeRecoveryConflict:
		o.state = LaneConflict
	case o.state == LaneClean:
		o.state = LanePending
	}
}

// differs names where two observations of one feature disagree, or ""
// when they describe the same lanes.
func (o *laneObservation) differs(p *laneObservation) string {
	switch {
	case o.feature != p.feature:
		return ".tpatch/features/" + o.focus
	case o.state != p.state || o.truncated != p.truncated || !sameEntries(o.entries, p.entries):
		return RecipeLaneRoot + "/" + o.focus
	case !o.red.same(p.red):
		return RecipeLaneRoot
	}
	return ""
}

func sameEntries(a, b []LaneEntry) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// observeLanes reads every lane under root once. With focus "" it is
// the barrier's read; with a canonical focus it also records that
// feature's directory shape, lane entries and lane state. A refusal
// means the workspace could not be read safely, never that a lane is
// pending: lane contents are findings.
func observeLanes(root, focus string) (*laneObservation, *Refusal) {
	return observeCorrectionLanes(root, focus, "")
}

func observeCorrectionLanes(root, focus, subject string) (*laneObservation, *Refusal) {
	o := &laneObservation{red: newLaneReducer(), focus: focus, state: LaneClean, correctionSubject: subject}
	if !laneHostSupported {
		return o, o.portable(root)
	}
	w := &laneWalk{root: root, obs: o}
	return o, w.walk()
}

func unsafeShape(rel string) *Refusal {
	return &Refusal{Code: CodeWorkspaceUnsafe, Exit: ExitPolicy, Detail: DisplayPath(rel) + " is not a plain directory"}
}

func laneIO(rel string, err error) *Refusal {
	return &Refusal{Code: CodeWorkspaceUnsafe, Exit: ExitIO, Detail: DisplayPath(rel), Err: err}
}

// portable is the read on a host without a qualified no-follow
// directory open. It proves the workspace path shape with Lstat and
// refuses whenever the lane root exists at all: it never lists a lane
// it cannot bind, so it can never report a present lane as clean.
func (o *laneObservation) portable(root string) *Refusal {
	shape := func(rel string) (bool, *Refusal) {
		info, err := os.Lstat(filepath.Join(root, filepath.FromSlash(rel)))
		switch {
		case errors.Is(err, fs.ErrNotExist):
			return false, nil
		case err != nil:
			return false, laneIO(rel, err)
		case info.Mode().Type() != fs.ModeDir:
			return false, unsafeShape(rel)
		}
		return true, nil
	}
	present, r := shape(".tpatch")
	if r != nil {
		return r
	}
	if !present {
		if o.focus != "" {
			return laneIO(".tpatch", &os.PathError{Op: "lstat", Path: ".tpatch", Err: fs.ErrNotExist})
		}
		return nil
	}
	if o.focus != "" {
		if r := o.portableFeature(root); r != nil {
			return r
		}
	}
	if present, r = shape(".tpatch/local"); r != nil || !present {
		return r
	}
	switch _, err := os.Lstat(filepath.Join(root, filepath.FromSlash(RecipeLaneRoot))); {
	case errors.Is(err, fs.ErrNotExist):
		return nil
	case err != nil:
		return laneIO(RecipeLaneRoot, err)
	}
	return &Refusal{Code: CodeWorkspaceUnsafe, Exit: ExitPolicy, Detail: RecipeLaneRoot + " cannot be inspected safely on this host"}
}

func (o *laneObservation) portableFeature(root string) *Refusal {
	rel := ".tpatch/features/" + o.focus
	o.feature = "absent"
	for _, p := range []string{".tpatch/features", rel} {
		info, err := os.Lstat(filepath.Join(root, filepath.FromSlash(p)))
		switch {
		case errors.Is(err, fs.ErrNotExist):
			return nil
		case err != nil:
			return laneIO(rel, err)
		case info.Mode().Type() != fs.ModeDir:
			o.feature = "not a plain directory"
			return nil
		}
	}
	o.feature = "present"
	return nil
}

// laneWalk is the native read: every directory below the root is opened
// relative to its parent without following a link, every listed lane
// object is proven to be the object opened, and every listing is read in
// bounded chunks of no-follow metadata until EOF.
type laneWalk struct {
	root string
	obs  *laneObservation
}

func (w *laneWalk) hostPath(rel string) string {
	return filepath.Join(w.root, filepath.FromSlash(rel))
}

// step opens one fixed workspace directory. Absent is (nil, nil); a link
// or non-directory is workspace-unsafe (2); any other failure is I/O (1)
// with its cause.
func (w *laneWalk) step(parent *os.File, name, rel string) (*os.File, *Refusal) {
	beforeLaneOpen(w.hostPath(rel))
	f, err := openLaneDir(parent, name, rel)
	switch {
	case err == nil:
		return f, nil
	case errors.Is(err, fs.ErrNotExist):
		return nil, nil
	case isLaneShapeErr(err):
		return nil, unsafeShape(rel)
	}
	return nil, laneIO(rel, err)
}

func (w *laneWalk) walk() *Refusal {
	focus := w.obs.focus
	root, err := openLaneRoot(w.root)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) && focus == "" {
			return nil
		}
		return laneIO(".", err)
	}
	tpatch, r := w.step(root, ".tpatch", ".tpatch")
	root.Close()
	if r != nil {
		return r
	}
	if tpatch == nil {
		if focus != "" {
			return laneIO(".tpatch", &os.PathError{Op: "openat", Path: ".tpatch", Err: fs.ErrNotExist})
		}
		return nil
	}
	if focus != "" {
		if r := w.feature(tpatch); r != nil {
			tpatch.Close()
			return r
		}
	}
	local, r := w.step(tpatch, "local", ".tpatch/local")
	tpatch.Close()
	if r != nil || local == nil {
		return r
	}
	receipts, r := w.step(local, "identity-receipts", RecipeLaneRoot)
	local.Close()
	if r != nil || receipts == nil {
		return r
	}
	defer receipts.Close()
	return w.each(receipts, RecipeLaneRoot, 0, func(info fs.FileInfo) *Refusal {
		return w.lane(receipts, info)
	})
}

// feature records the focus feature directory's no-follow shape.
func (w *laneWalk) feature(tpatch *os.File) *Refusal {
	rel := ".tpatch/features/" + w.obs.focus
	beforeLaneOpen(w.hostPath(".tpatch/features"))
	features, err := openLaneDir(tpatch, "features", ".tpatch/features")
	if err == nil {
		beforeLaneOpen(w.hostPath(rel))
		var dir *os.File
		dir, err = openLaneDir(features, w.obs.focus, rel)
		if err == nil {
			dir.Close()
		}
		features.Close()
	}
	switch {
	case err == nil:
		w.obs.feature = "present"
	case errors.Is(err, fs.ErrNotExist):
		w.obs.feature = "absent"
	case isLaneShapeErr(err):
		w.obs.feature = "not a plain directory"
	default:
		return laneIO(rel, err)
	}
	return nil
}

// each lists dir in bounded chunks until EOF, or until limit members
// when limit > 0, visiting each member's no-follow metadata.
func (w *laneWalk) each(dir *os.File, rel string, limit int, visit func(fs.FileInfo) *Refusal) *Refusal {
	for seen := 0; limit <= 0 || seen < limit; {
		n := laneChunk
		if limit > 0 && limit-seen < n {
			n = limit - seen
		}
		infos, err := laneReaddir(dir, n)
		for _, info := range infos {
			if r := visit(info); r != nil {
				return r
			}
		}
		seen += len(infos)
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return laneIO(rel, err)
		}
	}
	return nil
}

// member opens a listed lane directory without following it and proves
// the opened object is the one listed. A member listed or opened as
// anything but a directory is a lane conflict; one that vanished or was
// replaced after its listing is I/O.
func (w *laneWalk) member(parent *os.File, info fs.FileInfo, slug, rel string, kind LaneKind) (*os.File, *Refusal) {
	conflict := LaneFinding{Code: CodeRecoveryConflict, Slug: slug, Detail: DisplayPath(rel) + " is not a plain lane directory", Kind: kind}
	if info.Mode().Type() != fs.ModeDir {
		w.obs.add(conflict)
		return nil, nil
	}
	beforeLaneOpen(w.hostPath(rel))
	f, err := openLaneDir(parent, info.Name(), rel)
	switch {
	case err == nil:
	case isLaneShapeErr(err):
		w.obs.add(conflict)
		return nil, nil
	case errors.Is(err, fs.ErrNotExist):
		return nil, laneIO(rel, errLaneChanged)
	default:
		return nil, laneIO(rel, err)
	}
	got, err := f.Stat()
	if err != nil {
		f.Close()
		return nil, laneIO(rel, err)
	}
	if !os.SameFile(info, got) {
		f.Close()
		return nil, laneIO(rel, errLaneChanged)
	}
	return f, nil
}

// lane classifies one lane-root member. Only the focus lane is listed
// whole into entries; every other lane is read just far enough to
// classify it.
func (w *laneWalk) lane(receipts *os.File, info fs.FileInfo) *Refusal {
	name := info.Name()
	rel := RecipeLaneRoot + "/" + name
	focus := w.obs.focus != "" && name == w.obs.focus
	if focus {
		w.obs.entries = append(w.obs.entries, laneEntry(rel, info))
	}
	if _, err := CanonicalSlug(name); err != nil {
		w.obs.add(LaneFinding{Code: CodeRecoveryConflict, Detail: DisplayPath(rel) + " is not a feature lane"})
		return nil
	}
	lane, r := w.member(receipts, info, name, rel, LaneKindUnknown)
	if r != nil || lane == nil {
		return r
	}
	defer lane.Close()
	members := smallest[LaneEntry]{k: LaneEntryCap, less: entryLess}
	var txn fs.FileInfo
	r = w.each(lane, rel, 0, func(m fs.FileInfo) *Refusal {
		mrel := rel + "/" + m.Name()
		if focus {
			members.offer(laneEntry(mrel, m))
		}
		if m.Name() == "recipe-txn" {
			txn = m
		} else if m.Name() == "binding-correction" {
			if name == w.obs.correctionSubject {
				return nil
			}
			dir, r := w.member(lane, m, name, mrel, LaneKindCorrection)
			if r != nil || dir == nil {
				return w.failed(r, LaneKindCorrection)
			}
			defer dir.Close()
			nonempty := false
			if r := w.each(dir, mrel, 1, func(fs.FileInfo) *Refusal {
				nonempty = true
				return nil
			}); r != nil {
				return w.failed(r, LaneKindCorrection)
			}
			w.obs.add(correctionFinding(name, mrel, nonempty))
		} else {
			w.obs.add(LaneFinding{Code: CodeRecoveryConflict, Slug: name, Detail: DisplayPath(mrel) + " is not a recognized lane entry"})
		}
		return nil
	})
	if r != nil {
		return r
	}
	children := smallest[LaneEntry]{k: LaneEntryCap, less: entryLess}
	if txn != nil {
		if r := w.txn(lane, txn, name, rel, focus, &children); r != nil {
			return w.failed(r, LaneKindRecipe)
		}
	}
	if !focus {
		return nil
	}
	txnRel := rel + "/recipe-txn"
	for _, e := range members.sorted() {
		w.obs.entries = append(w.obs.entries, e)
		if e.Path == txnRel {
			w.obs.entries = append(w.obs.entries, children.sorted()...)
		}
	}
	w.obs.truncated = w.obs.truncated || members.over || children.over
	return nil
}

// failed records the lane kind whose read produced r, if any.
func (w *laneWalk) failed(r *Refusal, kind LaneKind) *Refusal {
	if r != nil && w.obs.failKind == LaneKindUnknown {
		w.obs.failKind = kind
	}
	return r
}

// txn classifies one recipe-txn directory. Outside the focus lane at most
// two names are read: that already decides the class.
func (w *laneWalk) txn(lane *os.File, info fs.FileInfo, slug, rel string, focus bool, children *smallest[LaneEntry]) *Refusal {
	txnRel := rel + "/recipe-txn"
	dir, r := w.member(lane, info, slug, txnRel, LaneKindRecipe)
	if r != nil || dir == nil {
		return r
	}
	defer dir.Close()
	limit := 2
	if focus {
		limit = 0
	}
	var names []string
	var kind fs.FileMode
	r = w.each(dir, txnRel, limit, func(m fs.FileInfo) *Refusal {
		if len(names) < 2 {
			names = append(names, m.Name())
			kind = m.Mode().Type()
		}
		if focus {
			children.offer(laneEntry(txnRel+"/"+m.Name(), m))
		}
		return nil
	})
	if r != nil {
		return r
	}
	if f, ok := txnFinding(slug, rel, names, kind); ok {
		w.obs.add(f)
	}
	return nil
}
