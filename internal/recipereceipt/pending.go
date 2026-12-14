package recipereceipt

import (
	"errors"
	"io/fs"

	"github.com/tesseracode/tesserapatch/internal/receiptslot"
)

// Pending-transaction reason codes (ADR-013 A7.3/A7.4, A7.5 row 2).
const (
	CodeRecoveryRequired Code = "recovery-required"
	CodeRecoveryConflict Code = "recovery-conflict"
	CodeEmptyLane        Code = "empty-lane"
)

// RecipeLaneRoot is the workspace-relative parent of every #19 recipe
// transaction lane, `<root>/<slug>/recipe-txn/` (A7.4).
const RecipeLaneRoot = ".tpatch/local/identity-receipts"

// DisplayPath renders a workspace-relative path for one line of a
// diagnostic or report. A valid UTF-8 path of printable runes other
// than space, '"' and '\\' is returned unchanged; any other path is
// Go-quoted whole, so a newline, control character, bidirectional
// override or invalid byte in a planted name cannot forge, reorder or
// hide part of a line, and a quoted path cannot be mistaken for a plain
// one.
func DisplayPath(p string) string { return receiptslot.DisplayPath(p) }

// ErrLaneShape is what a LaneReader returns for an entry that exists
// but is not a plain directory (a link, regular file or other object).
var ErrLaneShape = errors.New("not a plain directory")

// LaneReader is a bound, read-only view of a workspace.
//
// ReadDir returns one workspace-relative directory's sorted membership
// without following a link at that name: an absent name is
// present=false with no error, and a non-directory is ErrLaneShape.
// Kind returns a listed name's own file type (fs.FileMode.Type) without
// opening or following it.
type LaneReader interface {
	ReadDir(rel string) (names []string, present bool, err error)
	Kind(rel string) (fs.FileMode, error)
}

// LaneKind is the kind of lane entry a finding or barrier refusal comes
// from. It selects the barrier's recovery advice; no message text is
// inspected for that (P3-6).
type LaneKind string

const (
	// LaneKindUnknown: the lane root or a lane itself, a non-feature
	// lane, an unrecognized lane entry, or more than one pending lane.
	LaneKindUnknown LaneKind = ""
	// LaneKindRecipe: a lane's recipe-txn transaction (#19).
	LaneKindRecipe LaneKind = "recipe-txn"
	// LaneKindCorrection: a lane's binding-correction transaction (#29).
	LaneKindCorrection LaneKind = "binding-correction"
)

// LaneFinding is one pending or unrecognized observation in a lane.
type LaneFinding struct {
	Code Code
	// Slug is the lane's feature name when it is canonical, else "".
	Slug   string
	Detail string
	// Kind is the lane entry the finding concerns.
	Kind LaneKind
}

// ClassifyRecipeLanes classifies every #19 lane in a bound view and
// returns the one refusal the lanes require, or nil. No journal body is
// read: an empty or absent recipe-txn is clean, exactly one regular
// journal.json requires recovery, and anything else (a non-canonical
// lane name, a lane entry other than recipe-txn, a journal.json that is
// not a regular file, or a non-directory lane object) is a conflict. It
// reduces exactly as the workspace barrier does. An error reading
// RecipeLaneRoot itself is returned unchanged so the caller applies its
// own workspace mapping; ErrLaneShape below the root is a conflict, a
// listed lane or recipe-txn that then reads as absent is workspace I/O
// (the view changed under the classifier), and any other error is
// returned unchanged.
func ClassifyRecipeLanes(read LaneReader) (*Refusal, error) {
	r, _, err := ClassifyCorrectionLanes(read, "")
	return r, err
}

// ClassifyCorrectionLanes admits only subject's own correction lane for
// strict receiptpub inspection. All recipe lanes and other slugs still
// participate in the ordinary barrier. Empty correction lanes are diagnostic.
func ClassifyCorrectionLanes(read LaneReader, subject string) (*Refusal, []LaneFinding, error) {
	red := newLaneReducer()
	// dir lists a directory its parent listed; ok=false means its shape
	// conflict is recorded and it is skipped.
	dir := func(slug, rel string, kind LaneKind) (names []string, ok bool, err error) {
		names, present, err := read.ReadDir(rel)
		switch {
		case errors.Is(err, ErrLaneShape):
			red.add(LaneFinding{Code: CodeRecoveryConflict, Slug: slug, Detail: DisplayPath(rel) + " is not a plain lane directory", Kind: kind})
			return nil, false, nil
		case err != nil:
			return nil, false, err
		case !present:
			return nil, false, laneIO(rel, errLaneChanged)
		}
		return names, true, nil
	}
	names, _, err := read.ReadDir(RecipeLaneRoot)
	if err != nil {
		return nil, nil, err
	}
	for _, name := range names {
		rel := RecipeLaneRoot + "/" + name
		if _, err := CanonicalSlug(name); err != nil {
			red.add(LaneFinding{Code: CodeRecoveryConflict, Detail: DisplayPath(rel) + " is not a feature lane"})
			continue
		}
		inner, ok, err := dir(name, rel, LaneKindUnknown)
		if err != nil {
			return nil, nil, err
		}
		if !ok {
			continue
		}
		hasTxn := false
		for _, n := range inner {
			if n == "binding-correction" {
				if name == subject {
					continue
				}
				children, ok, err := dir(name, rel+"/"+n, LaneKindCorrection)
				if err != nil {
					return nil, nil, err
				}
				if ok {
					red.add(correctionFinding(name, rel+"/"+n, len(children) != 0))
				}
				continue
			}
			if n == "recipe-txn" {
				hasTxn = true
				continue
			}
			red.add(LaneFinding{Code: CodeRecoveryConflict, Slug: name, Detail: DisplayPath(rel+"/"+n) + " is not a recognized lane entry"})
		}
		if !hasTxn {
			continue
		}
		txn, ok, err := dir(name, rel+"/recipe-txn", LaneKindRecipe)
		if err != nil {
			return nil, nil, err
		}
		if !ok {
			continue
		}
		var kind fs.FileMode
		if len(txn) == 1 && txn[0] == "journal.json" {
			if kind, err = read.Kind(rel + "/recipe-txn/journal.json"); err != nil {
				return nil, nil, err
			}
		}
		if f, ok := txnFinding(name, rel, txn, kind); ok {
			red.add(f)
		}
	}
	return red.refusal(), red.kept.sorted(), nil
}

func correctionFinding(slug, rel string, nonempty bool) LaneFinding {
	if nonempty {
		return LaneFinding{Code: CodeRecoveryRequired, Slug: slug, Detail: DisplayPath(rel) + " holds pending binding-correction evidence (not decoded)", Kind: LaneKindCorrection}
	}
	return LaneFinding{Code: CodeEmptyLane, Slug: slug, Detail: DisplayPath(rel) + " is empty and unjournaled; neither evidence nor pending work", Kind: LaneKindCorrection}
}

// LaneRefusal reduces findings, in any order, to the single refusal they
// require, or nil when there are none. Any conflict outranks required
// recovery (the least conflict by detail is reported), and more than one
// pending lane is a conflict: a workspace admits one #19 transaction
// (A7.3), so no lane may be picked as "the" pending one.
func LaneRefusal(findings []LaneFinding) *Refusal {
	red := newLaneReducer()
	for _, f := range findings {
		red.add(f)
	}
	return red.refusal()
}

// BarrierError is the workspace-wide pending-transaction refusal an
// ordinary command or library consumer returns before any side effect
// (A7.3). Its exit is the wrapped refusal's. Kind is the lane entry the
// refusal concerns and alone selects the recovery advice.
type BarrierError struct {
	Refusal *Refusal
	Kind    LaneKind
}

func (e *BarrierError) Error() string {
	if e.Kind == LaneKindCorrection {
		return e.Refusal.Error() + "; ordinary commands refuse while receipt work is pending; preserve evidence before deliberate recovery and inspect read-only with tpatch feature patch correct-bindings <slug>; --accept requires fresh full proof; --discard-prepared requires the original reviewed plan and proved-owned prepared evidence with no final; unproved residue may be interrupted work and needs manual investigation, not repeated preview or removal by lane name"
	}
	return e.Refusal.Error() + "; ordinary commands refuse while a receipt lane is pending or unrecognized; inspect read-only with tpatch recipe recover <slug>, preserve every entry for its kind-specific recovery, and never remove a lane by name"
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
// transaction, for every slug alike, and when the workspace path to the
// lanes cannot be read safely. On macOS and Linux every directory below
// root is opened relative to its parent without following a link, and
// every lane is listed whole in bounded chunks; on any other host it
// refuses whenever the lane root exists. It never takes a lock; with no
// lane present it returns nil. It is a probe, not exclusion: a later
// writer must still hold the workspace authority.
func CheckPendingRecipeLanes(root string) error {
	_, err := CheckCorrectionLanes(root, "")
	return err
}

// CheckCorrectionLanes is the dispatch probe with the sole correction
// admission. subject must be canonical, or empty for the ordinary barrier.
func CheckCorrectionLanes(root, subject string) ([]LaneFinding, error) {
	if subject != "" {
		if _, err := CanonicalSlug(subject); err != nil {
			return nil, err
		}
	}
	o, r := observeCorrectionLanes(root, "", subject)
	kind := o.failKind
	if r == nil {
		r, kind = o.red.refusal(), o.red.refusalKind()
	}
	if r != nil {
		return nil, &BarrierError{Refusal: r, Kind: kind}
	}
	var diagnostics []LaneFinding
	for _, f := range o.red.kept.sorted() {
		if f.Code == CodeEmptyLane {
			diagnostics = append(diagnostics, f)
		}
	}
	return diagnostics, nil
}
