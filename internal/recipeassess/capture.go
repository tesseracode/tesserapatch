package recipeassess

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

// Per-role read caps (A7.4). The manifest and config have no listed cap;
// they take the general 8 MiB artifact cap.
const (
	capArtifact = recipereceipt.MaxFileBytes
	capSidecar  = recipereceipt.MaxSidecarBytes
	capReceipt  = recipereceipt.MaxReceiptFileBytes
)

// liveRead is one bounded live read: proven absence or exact bytes.
type liveRead struct {
	present bool
	data    []byte
}

// committedRow is one literal lookup in the captured HEAD's tree.
type committedRow struct {
	role  string
	slug  string
	path  string
	entry recipereceipt.CommittedEntry
}

type discoveryLevel struct {
	root     string
	snapshot *recipeinventory.Snapshot
}

// capture is the one stable inventory of an assessment: the discovered
// workspace, its Git directories, every live read and every literal
// committed lookup, charged to one shared budget.
type capture struct {
	root   string
	levels []discoveryLevel // discovery levels below the root
	ws     *recipeinventory.Snapshot
	// gitPrivate and gitCommon are the worktree's private and common Git
	// directories; they are the same snapshot when they resolve to one
	// directory.
	gitPrivate, gitCommon *recipeinventory.Snapshot
	repo                  *recipereceipt.Repo
	budget                *recipereceipt.Budget

	reserved int64 // read but not yet charged (the recipe until row 4)
	live     map[string]liveRead
	head     string
	tree     *recipereceipt.CommittedReader
	rows     map[string]committedRow
}

func newRefusal(code recipereceipt.Code, exit int, format string, args ...any) *recipereceipt.Refusal {
	return &recipereceipt.Refusal{Code: code, Exit: exit, Detail: fmt.Sprintf(format, args...)}
}

// fsRefusal maps a snapshot failure onto the A7.5 ladder. Drift is a
// stale plan, a bound is limit-exceeded, an unsafe or unsupported shape
// is workspace-unsafe, and anything else is host I/O (exit 1).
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

func contains(names []string, name string) bool {
	i := sort.SearchStrings(names, name)
	return i < len(names) && names[i] == name
}

// discover resolves the project path physically and walks up to the
// first directory whose bound membership holds a `.tpatch` directory.
// Every level below the root keeps its snapshot so a `.tpatch` created
// there during assessment is drift. It then pins the Git repository
// and the identities of its private and common directories.
func discover(start string) (c *capture, err error) {
	c, err = discoverWorkspace(start)
	if err != nil {
		return nil, err
	}
	if err := c.pinRepo(); err != nil {
		c.close()
		return nil, err
	}
	return c, nil
}

func discoverWorkspace(start string) (c *capture, err error) {
	c = &capture{budget: recipereceipt.NewBudget(), live: map[string]liveRead{}, rows: map[string]committedRow{}}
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
	// inspected (shallow, grafts, alternates), so a control appearing
	// during assessment is drift. Membership only: no Git file is read.
	for _, dir := range []string{".", "info", "objects/info"} {
		if _, _, err := c.gitCommon.ReadDir(dir); err != nil {
			return fsRefusal("git directory", err)
		}
	}
	return nil
}

// read is a bounded live read of a workspace-relative file, charged
// once to the shared budget. Absence is proven at a bound parent.
func (c *capture) read(rel string, roleCap int64) (liveRead, error) {
	return c.readAs(rel, roleCap, true)
}

// readRecipe reads the recipe image without charging it: ValidateRecipe
// charges the captured image to the same budget, so it is reserved
// until then and never counted twice.
func (c *capture) readRecipe(rel string) (liveRead, error) {
	r, err := c.readAs(rel, recipereceipt.MaxRecipeBytes, false)
	if err == nil {
		c.reserved = int64(len(r.data))
	}
	return r, err
}

func (c *capture) readAs(rel string, roleCap int64, charge bool) (liveRead, error) {
	if r, ok := c.live[rel]; ok {
		return r, nil
	}
	// The remaining shared allowance bounds the read too, so a file that
	// would overflow it refuses before its bytes are read.
	limit := min(roleCap, recipereceipt.MaxTotalProofBytes-c.budget.Used()-c.reserved)
	if limit < 1 {
		limit = 1
	}
	data, present, err := c.ws.ReadFile(rel, limit)
	if err != nil {
		return liveRead{}, fsRefusal(rel, err)
	}
	if charge {
		if err := c.budget.Charge(int64(len(data))); err != nil {
			return liveRead{}, err
		}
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

// pinHead captures H once and opens the literal committed reader.
func (c *capture) pinHead() error {
	head, err := c.repo.HeadCommit()
	if err != nil {
		return err
	}
	tree, err := c.repo.NewCommittedReader(head, c.budget)
	if err != nil {
		return err
	}
	c.head, c.tree = head, tree
	return nil
}

// committed is a literal lookup at H, recorded for the plan.
func (c *capture) committed(role, slug, rel string, limit int64, read bool) (recipereceipt.CommittedEntry, error) {
	if row, ok := c.rows[rel]; ok && (!read || row.entry.Kind != recipereceipt.EntryBlob || row.entry.Data != nil) {
		return row.entry, nil
	}
	e, err := c.tree.Lookup(rel, limit, read)
	if err != nil {
		return recipereceipt.CommittedEntry{}, err
	}
	c.rows[rel] = committedRow{role: role, slug: slug, path: rel, entry: e}
	return e, nil
}

// laneView binds the #19 lane classifier to the capture's snapshot.
// Below the lane root an unsafe or non-directory entry is a lane shape,
// and a name its parent listed that then reads as absent is drift.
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

// laneFinding is one pending-transaction observation (A7.5 row 2).
type laneFinding struct {
	code   recipereceipt.Code
	detail string
}

// probeLanes inspects every applicable pending lane by bound membership
// only; no journal body is read or interpreted. Unrecognized shapes in
// the identity-receipt lane are a conflict; a recognized pending journal
// of any lane requires recovery by its own owner.
func (c *capture) probeLanes(slug string, allPrepare bool) error {
	var findings []laneFinding
	add := func(code recipereceipt.Code, format string, args ...any) {
		findings = append(findings, laneFinding{code: code, detail: fmt.Sprintf(format, args...)})
	}
	// entryDir reads a lane entry that must be a directory; an unsafe or
	// non-directory entry is an unrecognized lane shape.
	entryDir := func(rel string) ([]string, bool, error) {
		names, present, err := c.ws.ReadDir(rel)
		if err != nil {
			if errors.Is(err, recipeinventory.ErrUnsafe) || isShapeRefusal(err) {
				add(CodeRecoveryConflict, "%s is not a plain lane directory", rel)
				return nil, false, nil
			}
			return nil, false, fsRefusal(rel, err)
		}
		return names, present, nil
	}

	// The #19 lanes use the same classifier as the workspace barrier, over
	// the bound snapshot; the lane root keeps its workspace mapping.
	receipts, err := recipereceipt.ClassifyRecipeLanes(laneView{c})
	if err != nil {
		return err
	}
	if receipts != nil {
		add(receipts.Code, "%s", receipts.Detail)
	}

	const prepare = ".tpatch/local/intent-prepare"
	lanes := []string{slug}
	if allPrepare {
		all, _, err := c.readDir(prepare)
		if err != nil {
			return err
		}
		lanes = all
	}
	for _, name := range lanes {
		if !canonicalName(name) {
			add(CodeRecoveryConflict, "%s/%s is not a feature lane", prepare, name)
			continue
		}
		inner, _, err := entryDir(prepare + "/" + name)
		if err != nil {
			return err
		}
		for _, n := range inner {
			if prepareControlName(n) || prepareStageName(n) {
				add(CodeRecoveryRequired, "%s/%s holds pending prepare evidence", prepare, name)
				break
			}
		}
	}

	const land = ".tpatch/local/land-journal"
	landNames, _, err := c.readDir(land)
	if err != nil {
		return err
	}
	if contains(landNames, slug+".json") {
		add(CodeRecoveryRequired, "%s/%s.json is a pending land journal", land, slug)
	}

	candidates := ".tpatch/reconcile-candidates/" + slug
	rcs, _, err := c.readDir(candidates)
	if err != nil {
		return err
	}
	for _, name := range rcs {
		if !strings.HasPrefix(name, "rc_") || !lowerHex(strings.TrimPrefix(name, "rc_"), 12) {
			continue
		}
		inner, _, err := entryDir(candidates + "/" + name)
		if err != nil {
			return err
		}
		if contains(inner, "accept-journal.json") {
			add(CodeRecoveryRequired, "%s/%s holds a pending candidate acceptance", candidates, name)
		}
	}

	// Condition-major: any conflict outranks any required recovery.
	for _, want := range []recipereceipt.Code{CodeRecoveryConflict, CodeRecoveryRequired} {
		for _, f := range findings {
			if f.code == want {
				return newRefusal(f.code, recipereceipt.ExitPolicy, "%s", f.detail)
			}
		}
	}
	return nil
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

// canonicalName admits one printable-ASCII path component the native
// snapshot can name.
func canonicalName(name string) bool {
	if name == "" || name == "." || name == ".." || strings.TrimRight(name, " .") != name {
		return false
	}
	for i := 0; i < len(name); i++ {
		if name[i] < 0x20 || name[i] > 0x7e || name[i] == '/' || name[i] == '\\' || name[i] == ':' {
			return false
		}
	}
	return true
}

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
