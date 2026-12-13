package recipereceipt

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// Pending-transaction reason codes (ADR-013 A7.3/A7.4, A7.5 row 2).
const (
	CodeRecoveryRequired Code = "recovery-required"
	CodeRecoveryConflict Code = "recovery-conflict"
)

// RecipeLaneRoot is the workspace-relative parent of every #19 recipe
// transaction lane, `<root>/<slug>/recipe-txn/` (A7.4).
const RecipeLaneRoot = ".tpatch/local/identity-receipts"

// ErrLaneShape is what a LaneReader returns for an entry that exists
// but is not a plain directory (a link, regular file or other object).
var ErrLaneShape = errors.New("not a plain directory")

// LaneReader returns one workspace-relative directory's sorted
// membership without following a link at that name. An absent name is
// present=false with no error; a non-directory is ErrLaneShape.
type LaneReader func(rel string) (names []string, present bool, err error)

// LaneFinding is one pending or unrecognized observation in a lane.
type LaneFinding struct {
	Code Code
	// Slug is the lane's feature name when it is canonical, else "".
	Slug   string
	Detail string
}

// ClassifyRecipeLanes inspects every #19 lane by membership only; no
// journal body is read or interpreted. An empty or absent recipe-txn is
// clean; exactly journal.json requires recovery; anything else, a
// non-canonical lane name, a lane entry other than recipe-txn or a
// non-directory lane object is a conflict. Findings are in name order.
// An error reading RecipeLaneRoot itself is returned unchanged so the
// caller applies its own workspace mapping; ErrLaneShape below the root
// is a conflict and any other error is returned.
func ClassifyRecipeLanes(read LaneReader) ([]LaneFinding, error) {
	var findings []LaneFinding
	add := func(code Code, slug, format string, args ...any) {
		findings = append(findings, LaneFinding{Code: code, Slug: slug, Detail: fmt.Sprintf(format, args...)})
	}
	entryDir := func(slug, rel string) ([]string, bool, error) {
		names, present, err := read(rel)
		if errors.Is(err, ErrLaneShape) {
			add(CodeRecoveryConflict, slug, "%s is not a plain lane directory", rel)
			return nil, false, nil
		}
		return names, present, err
	}
	names, _, err := read(RecipeLaneRoot)
	if err != nil {
		return nil, err
	}
	for _, name := range names {
		rel := RecipeLaneRoot + "/" + name
		if _, err := CanonicalSlug(name); err != nil {
			add(CodeRecoveryConflict, "", "%s is not a feature lane", rel)
			continue
		}
		inner, present, err := entryDir(name, rel)
		if err != nil {
			return nil, err
		}
		if !present {
			continue
		}
		for _, n := range inner {
			if n != "recipe-txn" {
				add(CodeRecoveryConflict, name, "%s/%s is not a recognized lane entry", rel, n)
			}
		}
		if !containsName(inner, "recipe-txn") {
			continue
		}
		txn, present, err := entryDir(name, rel+"/recipe-txn")
		if err != nil {
			return nil, err
		}
		switch {
		case !present || len(txn) == 0:
		case len(txn) == 1 && txn[0] == "journal.json":
			add(CodeRecoveryRequired, name, "%s/recipe-txn holds a pending recipe transaction", rel)
		default:
			add(CodeRecoveryConflict, name, "%s/recipe-txn holds unrecognized entries", rel)
		}
	}
	return findings, nil
}

// LaneRefusal reduces findings to the single refusal they require, or
// nil when there are none. Any conflict outranks required recovery, and
// more than one pending lane is a conflict: a workspace admits one #19
// transaction (A7.3), so no lane may be picked as "the" pending one.
func LaneRefusal(findings []LaneFinding) *Refusal {
	var required []LaneFinding
	for _, f := range findings {
		if f.Code == CodeRecoveryConflict {
			return &Refusal{Code: CodeRecoveryConflict, Exit: ExitPolicy, Detail: f.Detail}
		}
		if f.Code == CodeRecoveryRequired {
			required = append(required, f)
		}
	}
	switch len(required) {
	case 0:
		return nil
	case 1:
		return &Refusal{Code: CodeRecoveryRequired, Exit: ExitPolicy, Detail: required[0].Detail}
	}
	slugs := make([]string, len(required))
	for i, f := range required {
		slugs[i] = f.Slug
	}
	return &Refusal{Code: CodeRecoveryConflict, Exit: ExitPolicy,
		Detail: fmt.Sprintf("%s holds more than one pending recipe transaction (%s)", RecipeLaneRoot, strings.Join(slugs, ", "))}
}

// BarrierError is the workspace-wide pending-transaction refusal an
// ordinary command or library consumer returns before any side effect
// (A7.3). Its exit is the wrapped refusal's.
type BarrierError struct {
	Refusal *Refusal
}

func (e *BarrierError) Error() string {
	return e.Refusal.Error() + "; ordinary commands refuse while a recipe transaction lane is pending or unrecognized, and no command cleans it up; inspect it read-only with tpatch recipe recover <slug>"
}

func (e *BarrierError) Unwrap() error { return e.Refusal }

// AsBarrierError finds a BarrierError in err's chain.
func AsBarrierError(err error) (*BarrierError, bool) {
	var b *BarrierError
	if errors.As(err, &b) {
		return b, true
	}
	return nil, false
}

// CheckPendingRecipeLanes is the read-only workspace barrier: it refuses
// when any #19 lane under root holds a pending or unrecognized
// transaction, for every slug alike. It reads directory membership only
// with portable no-follow primitives, so it runs on every host and never
// takes a lock; with no lane present it returns nil. It is a probe, not
// exclusion: a later writer must still hold the workspace authority.
func CheckPendingRecipeLanes(root string) error {
	findings, refusal := scanRecipeLanes(root)
	if refusal == nil {
		refusal = LaneRefusal(findings)
	}
	if refusal != nil {
		return &BarrierError{Refusal: refusal}
	}
	return nil
}

// scanRecipeLanes classifies every lane under root with portable
// no-follow reads. A refusal means the lane root itself could not be
// read safely; findings are then nil.
func scanRecipeLanes(root string) ([]LaneFinding, *Refusal) {
	switch info, err := os.Lstat(filepath.Join(root, ".tpatch", "local")); {
	case errors.Is(err, fs.ErrNotExist):
		return nil, nil
	case err != nil:
		return nil, laneRootRefusal(".tpatch/local", err)
	case !info.IsDir():
		return nil, laneRootRefusal(".tpatch/local", ErrLaneShape)
	}
	findings, err := ClassifyRecipeLanes(portableLaneReader(root))
	if err != nil {
		where := RecipeLaneRoot
		var pe *fs.PathError
		if errors.As(err, &pe) {
			if rel, rerr := filepath.Rel(root, pe.Path); rerr == nil {
				where = filepath.ToSlash(rel)
			}
		}
		return nil, laneRootRefusal(where, err)
	}
	return findings, nil
}

// laneRootRefusal maps a lane-root read failure the way assessment's
// workspace inventory does: an unsafe shape is a policy refusal (2), an
// actual unreadable path is I/O (1) with its cause; never "absent".
func laneRootRefusal(where string, err error) *Refusal {
	if errors.Is(err, ErrLaneShape) {
		return &Refusal{Code: CodeWorkspaceUnsafe, Exit: ExitPolicy, Detail: where + " is not a plain directory"}
	}
	return &Refusal{Code: CodeWorkspaceUnsafe, Exit: ExitIO, Detail: where, Err: err}
}

func portableLaneReader(root string) LaneReader {
	return func(rel string) ([]string, bool, error) {
		path := filepath.Join(root, filepath.FromSlash(rel))
		info, err := os.Lstat(path)
		if errors.Is(err, fs.ErrNotExist) {
			return nil, false, nil
		}
		if err != nil {
			return nil, false, err
		}
		if !info.IsDir() {
			return nil, false, ErrLaneShape
		}
		entries, err := os.ReadDir(path)
		if err != nil {
			return nil, false, err
		}
		names := make([]string, len(entries))
		for i, e := range entries {
			names[i] = e.Name()
		}
		sort.Strings(names)
		return names, true, nil
	}
}

func containsName(names []string, name string) bool {
	i := sort.SearchStrings(names, name)
	return i < len(names) && names[i] == name
}
