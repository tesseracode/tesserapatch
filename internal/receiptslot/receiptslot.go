// Package receiptslot decides whether an ordinary workspace write could
// create, modify or replace a recipe identity receipt slot (ADR-013
// A7.3, ADR-024 slot protection).
//
// It is a standard-library-only leaf so that every writer below the
// receipt layer (store, gitutil, candidate, workflow and CLI writers)
// can guard its own destination without an import cycle. The guard is
// workspace-wide: a slot is protected from every caller, whichever
// feature the caller is working on and however the slot's file is
// named.
package receiptslot

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"unicode/utf8"
)

// Code is the refusal code for an ordinary write or edit whose target
// is, resolves to, or would create a recipe identity receipt slot.
const Code = "receipt-slot-protected"

// The two recipe receipt kinds; each owns one slot per feature.
const (
	ManualKind     = "manual-recipe-acceptance"
	LegacyKind     = "legacy-recipe-adoption"
	CorrectionKind = "same-byte-binding-correction"
)

// Kinds returns both recipe slot kinds in reporting order.
func Kinds() []string { return []string{ManualKind, LegacyKind} }

func protectedKinds() []string { return []string{ManualKind, LegacyKind, CorrectionKind} }

// FeatureRelPath is a kind's slot path relative to its feature
// directory, in slash form.
func FeatureRelPath(kind string) string {
	return "artifacts/identity-receipts/" + kind + "/current.json"
}

// slotDepth is the number of path components from the workspace root
// to a slot: .tpatch/features/<feature>/artifacts/identity-receipts/
// <kind>/current.json. featureIndex is the feature name's position.
const (
	slotDepth    = 7
	featureIndex = 2
	kindIndex    = 5
	slotLeaf     = "current.json"
)

// slotComponents spells a kind's slot below the workspace root; the
// feature component is left empty.
func slotComponents(kind string) [slotDepth]string {
	return [slotDepth]string{".tpatch", "features", "", "artifacts", "identity-receipts", kind, slotLeaf}
}

// ProtectedError refuses a write or edit that could create, modify or
// replace a recipe receipt slot. Err is set when protection could not
// be established, so the caller refuses rather than opens (exit 1);
// otherwise the refusal is a policy refusal (exit 2).
type ProtectedError struct {
	// Kind is the slot's receipt kind; empty when the refusal names no
	// single slot (an unresolved check, or a directory above every
	// feature).
	Kind string
	// Feature is the name of the feature directory holding the slot;
	// empty when the refusal names no single feature.
	Feature string
	// Target is the refused path: workspace-relative in slash form when
	// it lies inside the workspace, otherwise absolute.
	Target string
	// Alias is set when the target reaches a slot through another name:
	// a symbolic or hard link, a directory alias, or a spelling the file
	// system folds onto the slot's.
	Alias bool
	// Dir is set when the target is an existing directory on a slot's
	// path, which an editor or a directory operation could reach into.
	Dir bool
	// Err is the lookup failure that left protection unestablished.
	Err error
}

func (e *ProtectedError) Error() string {
	const tail = "; ordinary writers never create, modify or replace a receipt slot"
	target := DisplayPath(e.Target)
	switch {
	case e.Err != nil:
		return fmt.Sprintf("%s: cannot establish that %s is not a recipe identity receipt slot: %s; ordinary writers refuse rather than open it",
			Code, target, displayText(e.Err.Error()))
	case e.Dir && e.Feature == "":
		return fmt.Sprintf("%s: %s is a directory on the path of the recipe identity receipt slots%s", Code, target, tail)
	case e.Dir:
		return fmt.Sprintf("%s: %s is a directory on the path of the %s receipt slot of feature %s%s",
			Code, target, e.Kind, DisplayPath(e.Feature), tail)
	case e.Alias:
		return fmt.Sprintf("%s: %s resolves to the %s receipt slot of feature %s%s",
			Code, target, e.Kind, DisplayPath(e.Feature), tail)
	default:
		return fmt.Sprintf("%s: %s is the %s receipt slot of feature %s%s",
			Code, target, e.Kind, DisplayPath(e.Feature), tail)
	}
}

func (e *ProtectedError) Unwrap() error { return e.Err }

// Exit is 2 for a protected slot and 1 when protection could not be
// established because of I/O.
func (e *ProtectedError) Exit() int {
	if e.Err != nil {
		return 1
	}
	return 2
}

// AsProtectedError finds a slot refusal anywhere in err's chain.
func AsProtectedError(err error) (*ProtectedError, bool) {
	var p *ProtectedError
	ok := errors.As(err, &p)
	return p, ok
}

// DisplayPath renders a workspace-relative path for one line of a
// diagnostic or report. A valid UTF-8 path of printable runes other
// than space, '"' and '\\' is returned unchanged; any other path is
// Go-quoted whole, so a newline, control character, bidirectional
// override or invalid byte in a planted name cannot forge, reorder or
// hide part of a line, and a quoted path cannot be mistaken for a plain
// one.
func DisplayPath(p string) string {
	if utf8.ValidString(p) && !strings.ContainsFunc(p, func(r rune) bool {
		return r == ' ' || r == '"' || r == '\\' || !strconv.IsPrint(r)
	}) {
		return p
	}
	return strconv.Quote(p)
}

// displayText quotes free text, such as an operating-system error that
// embeds a planted name, only when it holds invalid UTF-8 or a
// non-printable rune.
func displayText(s string) string {
	if utf8.ValidString(s) && !strings.ContainsFunc(s, func(r rune) bool { return !strconv.IsPrint(r) }) {
		return s
	}
	return strconv.Quote(s)
}

// CheckWrite refuses when writing, creating, replacing or editing
// target could create, modify or replace a recipe receipt slot of any
// feature in the workspace rooted at root (the directory holding
// .tpatch). target is the path the caller will open, rename onto,
// create parents for, or hand to an editor. The check follows where
// the path physically lands, not its spelling:
//
//   - Named: the workspace-relative spelling is a slot, component for
//     component.
//   - Alias: an existing target is the same file as a slot (through a
//     symbolic or hard link, or a directory alias, from outside the
//     workspace too); or a missing target's deepest existing ancestor
//     is a directory on a slot's path and the missing components spell
//     the rest of that slot, so creating the target or its parents
//     would create the slot as a file or a directory. A component that
//     differs from the slot's only in letter case refuses unless that
//     ancestor directory is shown to tell case apart. On Windows a name
//     differing by a stream suffix or by trailing dots and spaces is
//     the same name.
//   - Dir: an existing directory on a slot's path, from the workspace
//     root down to the slot's directory, which an editor or directory
//     operation could reach into. Above the feature directories this
//     applies only while .tpatch/features exists.
//
// A same-named file elsewhere is an independent decoy, not a slot. A
// dangling link at the first missing component, or a lookup failure
// that leaves the answer open, refuses with Err set rather than
// allowing the write. Search permission denied on the target's own
// path allows it: the writer cannot reach anything there either. A
// slot whose path cannot be searched is skipped only when the target
// could not be that slot without a second name (a directory, or a file
// with a single link); a multiply linked file refuses instead.
//
// What this cannot see: a slot reached through a bind mount, firmlink
// or hard-linked directory; a path that changes between this check and
// the writer's open; and a write made other than through the checked
// pathname. Only the receipt transaction writes a slot, and it does
// not call this guard.
func CheckWrite(root, target string) error {
	c, err := newCheck(root, target)
	if err != nil {
		return err
	}
	return c.run()
}

// CheckOpened refuses changing an open, still unchanged file whose
// identity is a recipe receipt slot of any feature in the workspace
// rooted at root. info must come from the open handle (File.Stat) and
// target is the path it was opened by, used for the message and for
// the single-link shortcut. A writer that opens without truncating
// calls it between the open and its first change, so a link swapped in
// after an earlier path check cannot redirect that change. It does not
// replace CheckWrite for targets the writer would create.
func CheckOpened(root, target string, info fs.FileInfo) error {
	c, err := newCheck(root, target)
	if err != nil {
		return err
	}
	if p := c.named(); p != nil {
		return p
	}
	if info.IsDir() {
		return c.directory(info)
	}
	return c.file(info)
}

func newCheck(root, target string) (*check, error) {
	c := &check{display: filepath.Clean(target), windows: runtime.GOOS == "windows"}
	absRoot, err := filepath.Abs(root)
	if err != nil {
		return nil, c.unresolved(err)
	}
	absTarget, err := filepath.Abs(target)
	if err != nil {
		return nil, c.unresolved(err)
	}
	c.root, c.target, c.display = absRoot, absTarget, absTarget
	if rel, ok := relInside(absRoot, absTarget); ok {
		c.display = rel
	}
	return c, nil
}

type check struct {
	root, target string
	display      string
	windows      bool
}

func (c *check) unresolved(err error) *ProtectedError {
	return &ProtectedError{Target: c.display, Err: err}
}

func (c *check) refusal(kind, feature string, alias, dir bool) *ProtectedError {
	return &ProtectedError{Kind: kind, Feature: feature, Target: c.display, Alias: alias, Dir: dir}
}

// named refuses a target whose workspace-relative spelling is a slot.
func (c *check) named() *ProtectedError {
	if rel, ok := relInside(c.root, c.target); ok {
		if parts := strings.Split(rel, "/"); len(parts) == slotDepth {
			for _, kind := range protectedKinds() {
				if spellsSlot(parts, kind) {
					return c.refusal(kind, parts[featureIndex], false, false)
				}
			}
		}
	}
	return nil
}

func (c *check) run() error {
	if p := c.named(); p != nil {
		return p
	}
	anchor, info, tail, err := findAnchor(c.target)
	if err != nil {
		return c.unresolved(err)
	}
	if info == nil {
		return nil
	}
	if len(tail) == 0 {
		if info.IsDir() {
			return c.directory(info)
		}
		return c.file(info)
	}
	if !info.IsDir() {
		return nil
	}
	first := filepath.Join(anchor, tail[0])
	shown := first
	if rel, ok := relInside(c.root, first); ok {
		shown = rel
	}
	switch li, err := os.Lstat(first); {
	case err == nil && li.Mode()&fs.ModeSymlink != 0:
		return c.unresolved(fmt.Errorf("%s is a dangling symbolic link", DisplayPath(shown)))
	case err == nil:
		return c.unresolved(fmt.Errorf("%s exists but cannot be resolved", DisplayPath(shown)))
	case !errors.Is(err, fs.ErrNotExist):
		return c.unresolved(err)
	}
	return c.missing(anchor, info, tail)
}

// file checks an existing non-directory target.
func (c *check) file(info fs.FileInfo) error {
	links, counted := linkCount(info)
	single := counted && links == 1
	if single && !foldsTo(filepath.Base(c.target), slotLeaf) && !correctionLeaf(filepath.Base(c.target), c.windows) {
		// A file with one name, which target still names directly and
		// not through a link at its own name, has no other name a slot
		// could be; a directory alias would still have to end in the
		// slot's leaf name.
		if li, err := os.Lstat(c.target); err == nil && li.Mode()&fs.ModeSymlink == 0 && os.SameFile(li, info) {
			return nil
		}
	}
	return c.eachFeature(single, func(feature string) (*ProtectedError, error) {
		for _, kind := range protectedKinds() {
			if p, err := c.eachSlot(feature, kind, single, func(node string) (*ProtectedError, error) {
				same, _, err := c.compare(info, node, single)
				if err != nil {
					return nil, err
				}
				if same {
					return c.refusal(kind, feature, true, false), nil
				}
				return nil, nil
			}); p != nil || err != nil {
				return p, err
			}
		}
		return nil, nil
	})
}

// directory checks an existing directory target against every
// directory on a slot's path and the slots themselves.
func (c *check) directory(info fs.FileInfo) error {
	features := filepath.Join(c.root, ".tpatch", "features")
	switch fi, err := os.Stat(features); {
	case err == nil && !fi.IsDir():
		return nil
	case err == nil:
	case nodeAbsent(err), searchDenied(err):
		return nil
	default:
		return c.unresolved(err)
	}
	for depth := 0; depth <= featureIndex; depth++ {
		same, _, err := c.compare(info, c.node("", ManualKind, depth), true)
		if err != nil {
			return c.unresolved(err)
		}
		if same {
			return c.refusal("", "", true, true)
		}
	}
	return c.eachFeature(true, func(feature string) (*ProtectedError, error) {
		for depth := featureIndex + 1; depth < kindIndex+1; depth++ {
			same, gone, err := c.compare(info, c.node(feature, ManualKind, depth), true)
			switch {
			case err != nil:
				return nil, err
			case same:
				return c.refusal(ManualKind, feature, true, true), nil
			case gone:
				return nil, nil
			}
		}
		for _, kind := range protectedKinds() {
			same, gone, err := c.compare(info, c.node(feature, kind, kindIndex+1), true)
			switch {
			case err != nil:
				return nil, err
			case same:
				return c.refusal(kind, feature, true, true), nil
			case gone:
				continue
			}
			if p, err := c.eachSlot(feature, kind, true, func(node string) (*ProtectedError, error) {
				same, _, err := c.compare(info, node, true)
				if err != nil {
					return nil, err
				}
				if same {
					return c.refusal(kind, feature, true, false), nil
				}
				return nil, nil
			}); p != nil || err != nil {
				return p, err
			}
		}
		return nil, nil
	})
}

// missing checks a target that does not exist yet: anchor is its
// deepest existing ancestor, a directory, and tail the components a
// writer creating parents would add below it. Creating the tail would
// create a slot, as a file or as a directory, when some prefix of the
// tail spells the rest of a slot's path below a node on that path that
// anchor is.
func (c *check) missing(anchor string, info fs.FileInfo, tail []string) error {
	type reach struct {
		kind  string
		depth int
	}
	var fixed, perFeature []reach
	for n := 1; n <= len(tail) && n <= slotDepth; n++ {
		depth := slotDepth - n
		for _, kind := range protectedKinds() {
			matched, folded, diff := c.matchTail(tail[:n], kind, depth)
			if !matched {
				continue
			}
			if folded {
				canonical := slotComponents(kind)[depth+diff]
				if sensitive, known := caseSensitive(anchor, tail[diff], canonical, diff == 0); known && sensitive {
					continue
				}
			}
			if depth <= featureIndex {
				fixed = append(fixed, reach{kind, depth})
			} else {
				perFeature = append(perFeature, reach{kind, depth})
			}
		}
	}
	for _, r := range fixed {
		same, _, err := c.compare(info, c.node("", r.kind, r.depth), true)
		if err != nil {
			return c.unresolved(err)
		}
		if same {
			return c.refusal(r.kind, tail[featureIndex-r.depth], true, false)
		}
	}
	if len(perFeature) == 0 {
		return nil
	}
	return c.eachFeature(true, func(feature string) (*ProtectedError, error) {
		for _, r := range perFeature {
			same, _, err := c.compare(info, c.node(feature, r.kind, r.depth), true)
			if err != nil {
				return nil, err
			}
			if same {
				return c.refusal(r.kind, feature, true, false), nil
			}
		}
		return nil, nil
	})
}

// matchTail reports whether a missing tail spells the last components
// of kind's slot, starting at slot depth depth. folded is set when some
// component matches only ignoring letter case, and diff is the first
// such component's index in tail.
func (c *check) matchTail(tail []string, kind string, depth int) (matched, folded bool, diff int) {
	want := slotComponents(kind)
	diff = -1
	for i, got := range tail {
		at := depth + i
		if at == featureIndex {
			continue
		}
		if kind == CorrectionKind && at == slotDepth-1 {
			if !correctionLeaf(got, c.windows) {
				return false, false, -1
			}
			continue
		}
		switch matchComponent(got, want[at], c.windows) {
		case exactMatch:
		case foldMatch:
			if !folded {
				folded, diff = true, i
			}
		default:
			return false, false, -1
		}
	}
	return true, folded, diff
}

type componentMatch int

const (
	noMatch componentMatch = iota
	exactMatch
	foldMatch
)

// matchComponent compares one path component with a slot component as
// a file system could resolve it: exactly, ignoring letter case, or on
// Windows as the stored name without a stream suffix or trailing dots
// and spaces.
func matchComponent(got, want string, windows bool) componentMatch {
	if got == want {
		return exactMatch
	}
	if windows {
		switch n := windowsName(got); {
		case n == want:
			return exactMatch
		case strings.EqualFold(n, want):
			return foldMatch
		}
	}
	if foldsTo(got, want) {
		return foldMatch
	}
	return noMatch
}

// foldsTo reports whether a file system that ignores letter case could
// resolve name as want. HFS+ also ignores a few invisible code points
// when it compares names (Apple TN1150), so they are dropped first.
func foldsTo(name, want string) bool {
	return strings.EqualFold(strings.Map(func(r rune) rune {
		if hfsIgnorable(r) {
			return -1
		}
		return r
	}, name), want)
}

func hfsIgnorable(r rune) bool {
	return 0x200C <= r && r <= 0x200F || 0x202A <= r && r <= 0x202E || 0x206A <= r && r <= 0x206F || r == 0xFEFF
}

// windowsName is the name Windows stores for a path component: it
// drops a stream suffix (":name" or "::$DATA") and trailing dots and
// spaces.
func windowsName(name string) string {
	if i := strings.IndexByte(name, ':'); i >= 0 {
		name = name[:i]
	}
	return strings.TrimRight(name, ". ")
}

// node is the path of the slot-path component at depth for feature
// and kind: 0 is the workspace root and slotDepth the slot itself.
func (c *check) node(feature, kind string, depth int) string {
	parts := slotComponents(kind)
	parts[featureIndex] = feature
	return filepath.Join(append([]string{c.root}, parts[:depth]...)...)
}

// compare reports whether node is the same file as info. gone is set
// when node, and so everything below it, is absent; a node whose path
// cannot be searched counts as gone only when skipDenied allows it.
func (c *check) compare(info fs.FileInfo, node string, skipDenied bool) (same, gone bool, err error) {
	ni, err := os.Stat(node)
	switch {
	case err == nil:
		return os.SameFile(info, ni), false, nil
	case nodeAbsent(err), skipDenied && searchDenied(err):
		return false, true, nil
	default:
		return false, false, err
	}
}

// eachFeature runs match over every entry of the workspace's features
// directory and keeps one answer, independent of listing order and in
// constant memory: the refusal for the smallest feature name, else the
// lookup failure for the smallest feature name, else none.
func (c *check) eachFeature(skipDenied bool, match func(feature string) (*ProtectedError, error)) error {
	features := filepath.Join(c.root, ".tpatch", "features")
	switch fi, err := os.Stat(features); {
	case err == nil && !fi.IsDir():
		return nil
	case err == nil:
	case nodeAbsent(err), skipDenied && searchDenied(err):
		return nil
	default:
		return c.unresolved(err)
	}
	dir, err := os.Open(features)
	if err != nil {
		return c.unresolved(err)
	}
	defer dir.Close()
	var best *ProtectedError
	var fail error
	var bestName, failName string
	for {
		entries, readErr := dir.ReadDir(256)
		for _, entry := range entries {
			name := entry.Name()
			p, err := match(name)
			switch {
			case p != nil:
				if best == nil || name < bestName {
					best, bestName = p, name
				}
			case err != nil:
				if fail == nil || name < failName {
					fail, failName = err, name
				}
			}
		}
		if readErr == io.EOF {
			break
		}
		if readErr != nil {
			return c.unresolved(readErr)
		}
	}
	switch {
	case best != nil:
		return best
	case fail != nil:
		return c.unresolved(fail)
	}
	return nil
}

// findAnchor finds the deepest existing path at or above target,
// following links as the kernel would, and the missing components
// below it. A nil info with a nil error means the write reaches
// nothing: search permission is denied on the way, or nothing exists.
func findAnchor(target string) (string, fs.FileInfo, []string, error) {
	var missing []string
	for p := target; ; {
		info, err := os.Stat(p)
		switch {
		case err == nil:
			slices.Reverse(missing)
			return p, info, missing, nil
		case searchDenied(err):
			return "", nil, nil, nil
		case !absent(err):
			return "", nil, nil, err
		}
		parent := filepath.Dir(p)
		if parent == p {
			return "", nil, nil, nil
		}
		missing = append(missing, filepath.Base(p))
		p = parent
	}
}

// caseSensitive reports whether dir tells letter case apart, so that a
// variant spelling created in it is a distinct name from canonical.
// known is false when nothing could decide it. When the variant is a
// direct child (direct), an existing canonical entry decides it;
// otherwise an existing entry whose name has ASCII letters is looked up
// with their case swapped.
func caseSensitive(dir, variant, canonical string, direct bool) (sensitive, known bool) {
	if direct {
		if _, err := os.Lstat(filepath.Join(dir, canonical)); err == nil {
			return true, true
		}
	}
	d, err := os.Open(dir)
	if err != nil {
		return false, false
	}
	defer d.Close()
	entries, _ := d.ReadDir(64)
	for _, entry := range entries {
		name := entry.Name()
		swapped := swapASCIICase(name)
		if swapped == name || swapped == variant {
			continue
		}
		orig, err := os.Lstat(filepath.Join(dir, name))
		if err != nil {
			continue
		}
		other, err := os.Lstat(filepath.Join(dir, swapped))
		switch {
		case err == nil:
			return !os.SameFile(orig, other), true
		case errors.Is(err, fs.ErrNotExist):
			return true, true
		}
	}
	return false, false
}

func swapASCIICase(s string) string {
	b := []byte(s)
	for i, ch := range b {
		switch {
		case 'a' <= ch && ch <= 'z':
			b[i] = ch - 'a' + 'A'
		case 'A' <= ch && ch <= 'Z':
			b[i] = ch - 'A' + 'a'
		}
	}
	return string(b)
}

// spellsSlot reports whether workspace-relative components spell
// kind's slot exactly; the feature component may be any name.
func spellsSlot(parts []string, kind string) bool {
	want := slotComponents(kind)
	for i, part := range parts {
		if kind == CorrectionKind && i == slotDepth-1 {
			if !correctionLeaf(part, false) {
				return false
			}
			continue
		}
		if i != featureIndex && part != want[i] {
			return false
		}
	}
	return true
}

func correctionLeaf(name string, windows bool) bool {
	if windows {
		name = windowsName(name)
	}
	name = strings.Map(func(r rune) rune {
		if hfsIgnorable(r) {
			return -1
		}
		return r
	}, name)
	if len(name) < 6 || !strings.EqualFold(name[len(name)-5:], ".json") {
		return false
	}
	n := name[:len(name)-5]
	if n[0] < '1' || n[0] > '9' {
		return false
	}
	for _, b := range []byte(n) {
		if b < '0' || b > '9' {
			return false
		}
	}
	return true
}

// SlotScanLimit bounds the entries a check enumerates in one feature's
// correction slot directory.
const SlotScanLimit = 65536

// slotScanLimit is SlotScanLimit; tests lower it.
var slotScanLimit = SlotScanLimit

// ScanLimitError is the lookup failure of a correction slot directory
// holding more than Limit entries. The check stops enumerating it, so
// protection is not established and the writer refuses (fail closed).
type ScanLimitError struct {
	// Dir is the directory: workspace-relative in slash form when it
	// lies inside the workspace, otherwise absolute.
	Dir   string
	Limit int
}

func (e *ScanLimitError) Error() string {
	return fmt.Sprintf("%s holds more than %d entries (slot scan limit)", DisplayPath(e.Dir), e.Limit)
}

func (c *check) eachSlot(feature, kind string, skipDenied bool, visit func(string) (*ProtectedError, error)) (*ProtectedError, error) {
	if kind != CorrectionKind {
		return visit(c.node(feature, kind, slotDepth))
	}
	dir := c.node(feature, kind, kindIndex+1)
	f, err := os.Open(dir)
	if nodeAbsent(err) || skipDenied && searchDenied(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	defer f.Close()
	for seen := 0; ; {
		names, err := f.Readdirnames(256)
		if seen += len(names); seen > slotScanLimit {
			shown := dir
			if rel, ok := relInside(c.root, dir); ok {
				shown = rel
			}
			return nil, &ScanLimitError{Dir: shown, Limit: slotScanLimit}
		}
		if len(names) == 0 && err == nil {
			return nil, io.ErrNoProgress
		}
		for _, name := range names {
			if correctionLeaf(name, c.windows) {
				if p, err := visit(filepath.Join(dir, name)); p != nil || err != nil {
					return p, err
				}
			}
		}
		if errors.Is(err, io.EOF) {
			return nil, nil
		}
		if err != nil {
			return nil, err
		}
	}
}

// relInside returns target relative to root in slash form when it lies
// inside root ("." for root itself).
func relInside(root, target string) (string, bool) {
	rel, err := filepath.Rel(root, target)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) || filepath.IsAbs(rel) {
		return "", false
	}
	return filepath.ToSlash(rel), true
}

// absent treats a missing name, or a non-directory where a parent
// directory is expected, as absence: nothing can exist below it.
func absent(err error) bool {
	return errors.Is(err, fs.ErrNotExist) || errors.Is(err, syscall.ENOTDIR)
}

// nodeAbsent also treats a link loop on a slot's path as absence: no
// reader can reach a slot through it.
func nodeAbsent(err error) bool {
	return absent(err) || errors.Is(err, syscall.ELOOP)
}
