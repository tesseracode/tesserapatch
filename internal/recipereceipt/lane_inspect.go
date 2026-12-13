package recipereceipt

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
)

// LaneState is a feature lane's state as read-only recovery inspection
// observes it (ADR-013 A7.4 recovery table).
type LaneState string

const (
	// LaneClean: no lane, or an empty lane / empty recipe-txn.
	LaneClean LaneState = "clean"
	// LanePending: recipe-txn holds exactly journal.json.
	LanePending LaneState = "pending"
	// LaneConflict: anything else this build does not recognize.
	LaneConflict LaneState = "conflict"
)

// LaneEntryCap bounds every directory listing inspection performs; a
// listing with more entries is reported as truncated, never read whole.
const LaneEntryCap = 4096

// LaneEntry is one object under a feature lane, described by no-follow
// metadata only. Inspection never opens a file or follows a link.
type LaneEntry struct {
	Path string // workspace-relative, slash-separated
	Kind string // directory, file, symlink or other
	Mode fs.FileMode
	Size int64 // regular files only
}

// LaneInspection is the read-only recovery inspection of one feature's
// lane together with the workspace admission every ordinary command
// applies. It changes nothing and decodes no journal body.
type LaneInspection struct {
	Slug  string
	Lane  string // RecipeLaneRoot + "/" + Slug
	State LaneState
	// Entries lists the lane and the recipe-txn directory below it in
	// tree order, names sorted at each level; other directories are
	// listed but not descended.
	Entries   []LaneEntry
	Truncated bool
	// Feature is the feature directory's no-follow shape: present,
	// absent or "not a plain directory".
	Feature string
	// Findings are every lane's findings in the workspace.
	Findings []LaneFinding
	// Admission is the barrier refusal ordinary commands apply now, or
	// nil when the workspace admits them.
	Admission *Refusal
}

// InspectRecipeLane inspects slug's lane under root without mutation.
// slug must be canonical. A refusal is returned only when the lane root
// itself cannot be read safely (the barrier's workspace-unsafe mapping)
// or when listing the feature's own lane fails; lane contents never
// refuse inspection, they are what it reports.
func InspectRecipeLane(root, slug string) (*LaneInspection, *Refusal) {
	if _, err := CanonicalSlug(slug); err != nil {
		return nil, &Refusal{Code: CodeSlugInvalid, Exit: ExitPolicy, Detail: "the feature argument is not a canonical slug"}
	}
	switch info, err := os.Lstat(filepath.Join(root, ".tpatch")); {
	case err != nil:
		return nil, laneRootRefusal(".tpatch", err)
	case !info.IsDir():
		return nil, laneRootRefusal(".tpatch", ErrLaneShape)
	}
	findings, refusal := scanRecipeLanes(root)
	if refusal != nil {
		return nil, refusal
	}
	in := &LaneInspection{Slug: slug, Lane: RecipeLaneRoot + "/" + slug, State: LaneClean, Findings: findings, Admission: LaneRefusal(findings)}
	for _, f := range findings {
		switch {
		case f.Slug != slug:
		case f.Code == CodeRecoveryConflict:
			in.State = LaneConflict
		case in.State == LaneClean:
			in.State = LanePending
		}
	}
	feature, err := noFollowShape(filepath.Join(root, ".tpatch", "features", slug))
	if err != nil {
		return nil, laneRootRefusal(".tpatch/features/"+slug, err)
	}
	in.Feature = feature
	if err := in.list(root, in.Lane, true); err != nil {
		return nil, laneRootRefusal(in.Lane, err)
	}
	return in, nil
}

// list appends rel's own entry and, when it is a directory and descend
// is set, its members; only recipe-txn is descended below the lane.
func (in *LaneInspection) list(root, rel string, descend bool) error {
	path := filepath.Join(root, filepath.FromSlash(rel))
	info, err := os.Lstat(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	in.Entries = append(in.Entries, laneEntry(rel, info))
	if !info.IsDir() || !descend {
		return nil
	}
	names, truncated, err := boundedNames(path, info)
	if err != nil {
		return err
	}
	in.Truncated = in.Truncated || truncated
	for _, name := range names {
		if err := in.list(root, rel+"/"+name, rel == in.Lane && name == "recipe-txn"); err != nil {
			return err
		}
	}
	return nil
}

// beforeLaneOpen runs between a directory's Lstat and its open; tests
// use it to replace the directory in that window. readLaneDir lets tests
// observe that a directory is read with its bound, not in full.
var (
	beforeLaneOpen = func(string) {}
	readLaneDir    = (*os.File).ReadDir
)

// boundedNames reads at most LaneEntryCap+1 names of the directory that
// Lstat described, refusing if a different object answers the open.
func boundedNames(path string, want fs.FileInfo) ([]string, bool, error) {
	beforeLaneOpen(path)
	f, err := os.Open(path)
	if err != nil {
		return nil, false, err
	}
	defer f.Close()
	got, err := f.Stat()
	if err != nil {
		return nil, false, err
	}
	if !os.SameFile(want, got) {
		return nil, false, fmt.Errorf("%s changed during inspection", path)
	}
	entries, err := readLaneDir(f, LaneEntryCap+1)
	if err != nil && !errors.Is(err, io.EOF) {
		return nil, false, err
	}
	truncated := len(entries) > LaneEntryCap
	if truncated {
		entries = entries[:LaneEntryCap]
	}
	names := make([]string, len(entries))
	for i, e := range entries {
		names[i] = e.Name()
	}
	sort.Strings(names)
	return names, truncated, nil
}

func laneEntry(rel string, info fs.FileInfo) LaneEntry {
	e := LaneEntry{Path: rel, Mode: info.Mode()}
	switch {
	case info.IsDir():
		e.Kind = "directory"
	case info.Mode().IsRegular():
		e.Kind, e.Size = "file", info.Size()
	case info.Mode()&fs.ModeSymlink != 0:
		e.Kind = "symlink"
	default:
		e.Kind = "other"
	}
	return e
}

func noFollowShape(path string) (string, error) {
	info, err := os.Lstat(path)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return "absent", nil
	case err != nil:
		return "", err
	case info.IsDir():
		return "present", nil
	}
	return "not a plain directory", nil
}
