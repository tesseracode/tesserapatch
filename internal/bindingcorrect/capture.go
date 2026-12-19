package bindingcorrect

import (
	"errors"
	"fmt"
	"io/fs"
	"path/filepath"
	"sort"
	"strings"

	"github.com/tesseracode/tesserapatch/internal/recipeinventory"
	"github.com/tesseracode/tesserapatch/internal/recipereceipt"
)

// LaneDir is the binding-correction transaction lane of a feature
// (OL-D107 decision 8), relative to the workspace root.
func LaneDir(slug string) string {
	return recipereceipt.RecipeLaneRoot + "/" + slug + "/binding-correction"
}

// liveRead is one bounded live read: proven absence or exact bytes.
type liveRead struct {
	present bool
	data    []byte
}

type discoveryLevel struct {
	root     string
	snapshot *recipeinventory.Snapshot
}

// capture is the one stable inventory of an assessment: the discovered
// workspace, its Git directories and every live read. Live reads are
// bounded by the inventory's own caps; recipe and proof reads share a
// single budget across the assessment.
type capture struct {
	pinned                *recipereceipt.CommittedReader
	root                  string
	levels                []discoveryLevel
	ws                    *recipeinventory.Snapshot
	gitPrivate, gitCommon *recipeinventory.Snapshot
	repo                  *recipereceipt.Repo
	live                  map[string]liveRead
	head                  string
	laneDiagnostics       []LaneDiagnostic
	budget                *recipereceipt.Budget
	// historyAnswer is set once pinRepo has bound the repository.
	historyAnswer string
}

func newRefusal(code recipereceipt.Code, exit int, format string, args ...any) *recipereceipt.Refusal {
	return &recipereceipt.Refusal{Code: code, Exit: exit, Detail: fmt.Sprintf(format, args...)}
}

// fsRefusal maps a snapshot failure: drift is a stale plan, a bound is
// limit-exceeded, an unsafe or unsupported shape is workspace-unsafe and
// anything else is host I/O (exit 1).
func fsRefusal(where string, err error) error {
	if err == nil {
		return nil
	}
	if _, ok := recipereceipt.AsRefusal(err); ok {
		return err
	}
	ref := &recipereceipt.Refusal{Exit: recipereceipt.ExitPolicy, Detail: where, Err: err}
	switch {
	case errors.Is(err, recipeinventory.ErrChanged):
		ref.Code = CodeStalePlan
	case errors.Is(err, recipeinventory.ErrLimit):
		ref.Code = recipereceipt.CodeLimitExceeded
	case errors.Is(err, recipeinventory.ErrUnsafe), errors.Is(err, recipeinventory.ErrUnsupported), isShapeRefusal(err):
		ref.Code = recipereceipt.CodeWorkspaceUnsafe
	default:
		ref.Code = recipereceipt.CodeWorkspaceUnsafe
		ref.Exit = recipereceipt.ExitIO
	}
	return ref
}

func isStale(err error) bool { return recipereceipt.CodeOf(err) == CodeStalePlan }

func contains(names []string, name string) bool {
	i := sort.SearchStrings(names, name)
	return i < len(names) && names[i] == name
}

// discover resolves the project path physically, walks up to the first
// directory holding `.tpatch`, keeping every lower level's membership
// bound, then pins the Git repository and its directories.
func discover(start string) (c *capture, err error) {
	c = &capture{live: map[string]liveRead{}, budget: recipereceipt.NewBudget()}
	defer func() {
		if err != nil {
			c.close()
			c = nil
		}
	}()
	if start == "" {
		start = "."
	}
	abs, err := filepath.Abs(start)
	if err != nil {
		return c, fsRefusal("project path", err)
	}
	dir, err := filepath.EvalSymlinks(abs)
	if err != nil {
		return c, fsRefusal("project path", err)
	}
	for {
		snap, err := recipeinventory.Open(dir)
		if err != nil {
			return c, fsRefusal("project path", err)
		}
		names, _, err := snap.ReadDir(".")
		if err != nil {
			snap.Close()
			return c, fsRefusal("project path", err)
		}
		if contains(names, ".tpatch") {
			if _, _, err := snap.ReadDir(".tpatch"); err != nil {
				snap.Close()
				return c, fsRefusal(".tpatch", err)
			}
			c.root, c.ws = dir, snap
			break
		}
		c.levels = append(c.levels, discoveryLevel{root: dir, snapshot: snap})
		parent := filepath.Dir(dir)
		if parent == dir {
			return c, newRefusal(recipereceipt.CodeWorkspaceUnsafe, recipereceipt.ExitPolicy, "no .tpatch workspace at or above the project path")
		}
		dir = parent
	}
	if err := c.pinRepo(); err != nil {
		return c, err
	}
	return c, nil
}

func (c *capture) pinRepo() error {
	var err error
	c.repo, err = recipereceipt.OpenRepo(c.root)
	if err != nil {
		return err
	}
	private, common, err := c.repo.GitDirs()
	if err != nil {
		return err
	}
	privateDir, err := filepath.EvalSymlinks(private)
	if err != nil {
		return fsRefusal("git directory", err)
	}
	commonDir, err := filepath.EvalSymlinks(common)
	if err != nil {
		return fsRefusal("git directory", err)
	}
	if c.gitPrivate, err = recipeinventory.Open(privateDir); err != nil {
		return fsRefusal("git directory", err)
	}
	c.gitCommon = c.gitPrivate
	if commonDir != privateDir {
		if c.gitCommon, err = recipeinventory.Open(commonDir); err != nil {
			return fsRefusal("git directory", err)
		}
	}
	// Bind the memberships that answer the history controls OpenRepo
	// inspected (shallow, grafts, alternates); membership only.
	for _, dir := range []string{".", "info", "objects/info"} {
		if _, _, err := c.gitCommon.ReadDir(dir); err != nil {
			return fsRefusal("git directory", err)
		}
	}
	// Bind the repository's local configuration bytes, absence
	// included: a promisor, partial-clone or format setting written
	// during assessment changes what the history answers mean.
	if _, _, err := c.gitCommon.ReadFile("config", recipereceipt.MaxFileBytes); err != nil {
		return fsRefusal("git config", err)
	}
	if _, _, err := c.gitPrivate.ReadDir("."); err != nil {
		return fsRefusal("git directory", err)
	}
	if _, _, err := c.gitPrivate.ReadFile("config.worktree", recipereceipt.MaxFileBytes); err != nil {
		return fsRefusal("git config", err)
	}
	c.historyAnswer = historyAnswer(c.repo)
	return nil
}

// historyAnswer is the repository binding's comparable answer: object
// format and the deferred history refusal (row 6), if any.
func historyAnswer(r *recipereceipt.Repo) string {
	answer := r.ObjectFormat()
	if err := r.CheckHistory(); err != nil {
		answer += "\x00" + err.Error()
	}
	return answer
}

// read is a bounded live read of a workspace-relative file. Absence is
// proven at a bound parent; a failed or unsafe read is never absence.
func (c *capture) read(rel string, limit int64) (liveRead, error) {
	if c.pinned != nil {
		if strings.HasSuffix(rel, "/"+relRecipe) {
			data, err := c.pinned.PinnedRecipe(rel)
			return liveRead{data: data, present: err == nil}, err
		}
		entry, err := c.pinned.Lookup(rel, limit, true)
		if err == nil && entry.Kind != recipereceipt.EntryBlob && entry.Kind != recipereceipt.EntryAbsent {
			return liveRead{}, fmt.Errorf("expected a regular file at %s", rel)
		}
		return liveRead{data: entry.Data, present: entry.Kind == recipereceipt.EntryBlob}, err
	}
	if r, ok := c.live[rel]; ok {
		if int64(len(r.data)) > limit {
			return liveRead{}, fsRefusal(rel, recipeinventory.ErrLimit)
		}
		return r, nil
	}
	data, present, err := c.ws.ReadFile(rel, limit)
	if err != nil {
		return liveRead{}, fsRefusal(rel, err)
	}
	if err := c.budget.Charge(int64(len(data))); err != nil {
		return liveRead{}, err
	}
	r := liveRead{present: present, data: data}
	c.live[rel] = r
	return r, nil
}

// readDir freezes a workspace-relative directory's membership; an
// absent directory is bound as absent, never as empty.
func (c *capture) readDir(rel string) ([]string, bool, error) {
	names, present, err := c.ws.ReadDir(rel)
	if err != nil {
		return nil, false, fsRefusal(rel, err)
	}
	return names, present, nil
}

// kind reports a listed name's own type without following it.
func (c *capture) kind(rel string) (fs.FileMode, bool, error) {
	k, present, err := c.ws.Kind(rel)
	if err != nil {
		return 0, false, fsRefusal(rel, err)
	}
	return k, present, nil
}

// laneView binds the #19 lane classifier to the capture's snapshot.
type laneView struct{ c *capture }

func (v laneView) ReadDir(rel string) ([]string, bool, error) {
	if rel == recipereceipt.RecipeLaneRoot {
		return v.c.readDir(rel)
	}
	names, present, err := v.c.ws.ReadDir(rel)
	switch {
	case err != nil && (errors.Is(err, recipeinventory.ErrUnsafe) || isShapeRefusal(err)):
		return nil, false, recipereceipt.ErrLaneShape
	case err != nil:
		return nil, false, fsRefusal(recipereceipt.DisplayPath(rel), err)
	case !present:
		return nil, false, fsRefusal(recipereceipt.DisplayPath(rel), recipeinventory.ErrChanged)
	}
	return names, true, nil
}

func (v laneView) Kind(rel string) (fs.FileMode, error) {
	kind, present, err := v.c.ws.Kind(rel)
	switch {
	case err != nil:
		return 0, fsRefusal(recipereceipt.DisplayPath(rel), err)
	case !present:
		return 0, fsRefusal(recipereceipt.DisplayPath(rel), recipeinventory.ErrChanged)
	}
	return kind, nil
}

// probeLanes classifies bound lane membership without reading journals.
// Only the subject's own correction lane reaches strict receiptpub
// inspection; recipe lanes and other nonempty correction lanes block.
// Empty correction lanes are non-blocking diagnostics, never removed.
func (c *capture) probeLanes(slugs []string) ([]issue, error) {
	var out []issue
	add := func(code recipereceipt.Code, field, format string, args ...any) {
		out = append(out, issue{code: code, field: field, detail: fmt.Sprintf(format, args...), exit: recipereceipt.ExitPolicy})
	}
	entryDir := c.laneEntryDir(add)

	receipts, diagnostics, err := recipereceipt.ClassifyCorrectionLanes(laneView{c}, slugs[0])
	if err != nil {
		return nil, err
	}
	if receipts != nil {
		add(receipts.Code, recipereceipt.RecipeLaneRoot, "%s", receipts.Detail)
	}
	for _, f := range diagnostics {
		if f.Code == recipereceipt.CodeEmptyLane {
			c.laneDiagnostics = append(c.laneDiagnostics, LaneDiagnostic{Code: DiagnosticEmptyLane, Path: LaneDir(f.Slug), Detail: f.Detail})
		}
	}
	subject := slugs[0]
	laneParent := recipereceipt.RecipeLaneRoot + "/" + subject
	parentNames, _, err := entryDir(laneParent)
	if err != nil {
		return nil, err
	}
	if contains(parentNames, "binding-correction") {
		lane := LaneDir(subject)
		before := len(out)
		names, present, err := entryDir(lane)
		switch {
		case err != nil:
			return nil, err
		case !present && len(out) == before:
			add(recipereceipt.CodeRecoveryRequired, lane, "%s is listed but could not be read as a lane", lane)
		case !present:
			// entryDir recorded the shape conflict.
		case len(names) > 0:
			// Strict receiptpub inspection below owns this one lane.
		default:
			c.laneDiagnostics = append(c.laneDiagnostics, LaneDiagnostic{Code: DiagnosticEmptyLane, Path: lane,
				Detail: "empty and unjournaled: neither evidence nor pending work (OL-D110); nothing removes it by name"})
		}
	}

	return c.probeFeatureLanes(slugs, out)
}

func (c *capture) laneEntryDir(add func(recipereceipt.Code, string, string, ...any)) func(string) ([]string, bool, error) {
	return func(rel string) ([]string, bool, error) {
		names, present, err := c.ws.ReadDir(rel)
		if err != nil {
			if errors.Is(err, recipeinventory.ErrUnsafe) || isShapeRefusal(err) {
				add(recipereceipt.CodeRecoveryConflict, rel, "%s is not a plain lane directory", rel)
				return nil, false, nil
			}
			return nil, false, fsRefusal(rel, err)
		}
		return names, present, nil
	}
}

func (c *capture) probeFeatureLanes(slugs []string, out []issue) ([]issue, error) {
	add := func(code recipereceipt.Code, field, format string, args ...any) {
		out = append(out, issue{code: code, field: field, detail: fmt.Sprintf(format, args...), exit: recipereceipt.ExitPolicy})
	}
	entryDir := c.laneEntryDir(add)
	const prepare = ".tpatch/local/intent-prepare"
	const land = ".tpatch/local/land-journal"
	landNames, _, err := c.readDir(land)
	if err != nil {
		return nil, err
	}
	for _, slug := range slugs {
		inner, _, err := entryDir(prepare + "/" + slug)
		if err != nil {
			return nil, err
		}
		for _, n := range inner {
			if prepareControlName(n) || prepareStageName(n) {
				add(recipereceipt.CodeRecoveryRequired, prepare+"/"+slug, "%s/%s holds pending prepare evidence", prepare, slug)
				break
			}
		}
		if contains(landNames, slug+".json") {
			add(recipereceipt.CodeRecoveryRequired, land+"/"+slug+".json", "%s/%s.json is a pending land journal", land, slug)
		}
		candidates := ".tpatch/reconcile-candidates/" + slug
		rcs, _, err := c.readDir(candidates)
		if err != nil {
			return nil, err
		}
		for _, name := range rcs {
			if !strings.HasPrefix(name, "rc_") || !lowerHex(strings.TrimPrefix(name, "rc_"), 12) {
				continue
			}
			inner, _, err := entryDir(candidates + "/" + name)
			if err != nil {
				return nil, err
			}
			if contains(inner, "accept-journal.json") {
				add(recipereceipt.CodeRecoveryRequired, candidates+"/"+name, "%s/%s holds a pending candidate acceptance", candidates, name)
			}
		}
	}
	return out, nil
}

func prepareControlName(name string) bool {
	switch name {
	case "journal.json", "journal.clearing.json", "index.preimage.json", "status.preimage.json":
		return true
	}
	return false
}

func prepareStageName(name string) bool {
	return strings.HasPrefix(name, "stage-") && lowerHex(strings.TrimPrefix(name, "stage-"), 12)
}

func lowerHex(s string, n int) bool {
	if len(s) != n {
		return false
	}
	for i := 0; i < len(s); i++ {
		if !(s[i] >= '0' && s[i] <= '9' || s[i] >= 'a' && s[i] <= 'f') {
			return false
		}
	}
	return true
}

func isFullOID(s string, n int) bool { return n > 0 && lowerHex(s, n) }

// snapshots lists every open snapshot in a fixed order.
func (c *capture) snapshots() []*recipeinventory.Snapshot {
	var all []*recipeinventory.Snapshot
	for _, s := range []*recipeinventory.Snapshot{c.ws, c.gitPrivate} {
		if s != nil {
			all = append(all, s)
		}
	}
	if c.gitCommon != nil && c.gitCommon != c.gitPrivate {
		all = append(all, c.gitCommon)
	}
	for _, level := range c.levels {
		all = append(all, level.snapshot)
	}
	return all
}

// recheck is the final drift check before any result is returned: the
// pinned HEAD must be unchanged and every snapshot must still hold
// every bound identity, byte, membership and absence.
func (c *capture) recheck() error {
	if c.head != "" {
		head, err := c.repo.HeadCommit()
		if err != nil {
			if ref, ok := recipereceipt.AsRefusal(err); ok && ref.Exit == recipereceipt.ExitIO {
				return &recipereceipt.Refusal{Code: CodeStalePlan, Exit: recipereceipt.ExitIO, Detail: "HEAD recheck", Err: err}
			}
			return newRefusal(CodeStalePlan, recipereceipt.ExitPolicy, "HEAD no longer names the captured commit")
		}
		if head != c.head {
			return newRefusal(CodeStalePlan, recipereceipt.ExitPolicy, "HEAD moved from %s to %s during assessment", c.head, head)
		}
	}
	if c.historyAnswer != "" {
		// Reopen the repository through the same binding: a history
		// control that changed through any configuration source (an
		// include, or a file this capture cannot bind) shows here.
		again, err := recipereceipt.OpenRepo(c.root)
		if err != nil {
			return &recipereceipt.Refusal{Code: CodeStalePlan, Exit: recipereceipt.ExitPolicy, Detail: "repository recheck", Err: err}
		}
		if answer := historyAnswer(again); answer != c.historyAnswer {
			return newRefusal(CodeStalePlan, recipereceipt.ExitPolicy, "the repository's history answer changed during assessment")
		}
	}
	for _, s := range c.snapshots() {
		if _, err := s.Bindings(); err != nil {
			ref := &recipereceipt.Refusal{Code: CodeStalePlan, Exit: recipereceipt.ExitPolicy, Detail: "inventory recheck", Err: err}
			if !errors.Is(err, recipeinventory.ErrChanged) && !errors.Is(err, recipeinventory.ErrUnsafe) &&
				!errors.Is(err, recipeinventory.ErrLimit) && !isShapeRefusal(err) {
				ref.Exit = recipereceipt.ExitIO
			}
			return ref
		}
	}
	return nil
}

func (c *capture) close() {
	if c == nil {
		return
	}
	for _, s := range c.snapshots() {
		s.Close()
	}
}
