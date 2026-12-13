package recipereceipt

import "io/fs"

// LaneState is a feature lane's state as read-only recovery inspection
// observes it (ADR-013 A7.4 recovery table).
type LaneState string

const (
	// LaneClean: no lane, or an empty lane / empty recipe-txn.
	LaneClean LaneState = "clean"
	// LanePending: recipe-txn holds exactly one regular journal.json.
	LanePending LaneState = "pending"
	// LaneConflict: anything else this build does not recognize.
	LaneConflict LaneState = "conflict"
)

// LaneEntryCap bounds the entries inspection reports per directory: a
// directory with more members reports its lexically first LaneEntryCap
// and is marked truncated. Listings are read in bounded chunks.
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
// applies. It changes nothing, reads lane membership only and decodes
// no journal body. Every field comes from the same reads, and two
// complete reads agreed on all of them.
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
	// Findings are the workspace's lane findings ordered by detail, at
	// most LaneFindingCap of FindingTotal.
	Findings     []LaneFinding
	FindingTotal int
	// Admission is the barrier refusal ordinary commands apply now, or
	// nil when the workspace admits them.
	Admission *Refusal
}

// InspectRecipeLane inspects slug's lane under root without mutation.
// slug must be canonical. It reads the workspace twice and reports only
// when both reads agree; a disagreement is I/O (exit 1). A refusal is
// returned only when the workspace path to the lanes cannot be read
// safely (the barrier's workspace-unsafe mapping), when a lane object
// changes while it is read, or when the workspace has no .tpatch; lane
// contents never refuse inspection, they are what it reports.
func InspectRecipeLane(root, slug string) (*LaneInspection, *Refusal) {
	if _, err := CanonicalSlug(slug); err != nil {
		return nil, &Refusal{Code: CodeSlugInvalid, Exit: ExitPolicy, Detail: "the feature argument is not a canonical slug"}
	}
	first, r := observeLanes(root, slug)
	if r != nil {
		return nil, r
	}
	second, r := observeLanes(root, slug)
	if r != nil {
		return nil, r
	}
	if where := first.differs(second); where != "" {
		return nil, laneIO(where, errLaneChanged)
	}
	return &LaneInspection{
		Slug:         slug,
		Lane:         RecipeLaneRoot + "/" + slug,
		State:        second.state,
		Entries:      second.entries,
		Truncated:    second.truncated,
		Feature:      second.feature,
		Findings:     second.red.kept.sorted(),
		FindingTotal: second.red.total,
		Admission:    second.red.refusal(),
	}, nil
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
