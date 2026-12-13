package recipereceipt

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"syscall"
)

// CodeSlotProtected is the refusal code for an ordinary edit or a
// generic artifact writer whose target is, or resolves to, a recipe
// identity receipt slot (ADR-013 A7.3, ADR-024 slot protection).
const CodeSlotProtected = "receipt-slot-protected"

// slotProtectionKinds are the two recipe slots a feature can hold.
var slotProtectionKinds = []ReceiptKind{KindManualRecipeAcceptance, KindLegacyRecipeAdoption}

// SlotProtectedError refuses a write or edit that could create, modify
// or replace a recipe receipt slot. Err is set when protection could
// not be established, so the caller refuses rather than opens.
type SlotProtectedError struct {
	Kind   ReceiptKind
	Target string
	Alias  bool
	Dir    bool
	Err    error
}

func (e *SlotProtectedError) Error() string {
	const tail = "; edit and artifact writers never create, modify or replace a receipt slot"
	switch {
	case e.Err != nil:
		return fmt.Sprintf("%s: cannot establish that %s is not a recipe identity receipt slot: %v; edit and artifact writers refuse rather than open it", CodeSlotProtected, e.Target, e.Err)
	case e.Dir:
		return fmt.Sprintf("%s: %s is a directory on the path of the %s receipt slot%s", CodeSlotProtected, e.Target, e.Kind, tail)
	case e.Alias:
		return fmt.Sprintf("%s: %s resolves to the %s receipt slot%s", CodeSlotProtected, e.Target, e.Kind, tail)
	default:
		return fmt.Sprintf("%s: %s is the %s receipt slot%s", CodeSlotProtected, e.Target, e.Kind, tail)
	}
}

func (e *SlotProtectedError) Unwrap() error { return e.Err }

// Exit is 2 for a protected slot and 1 when protection could not be
// established because of I/O.
func (e *SlotProtectedError) Exit() int {
	if e.Err != nil {
		return ExitIO
	}
	return ExitPolicy
}

// AsSlotProtectedError finds a slot refusal anywhere in err's chain.
func AsSlotProtectedError(err error) (*SlotProtectedError, bool) {
	var s *SlotProtectedError
	ok := errors.As(err, &s)
	return s, ok
}

// CheckSlotWrite refuses when writing or editing target could create,
// modify or replace either recipe receipt slot of the feature rooted at
// featureDir. target must be the cleaned path the caller will open. The
// check compares where that path physically lands, not the spelling:
//
//   - a feature-relative spelling equal to a slot, ignoring case (a
//     case-insensitive host resolves it to the slot);
//   - an existing target that is the same file as a slot: a symlink,
//     hard link, dot/path or directory alias, or a case variant;
//   - a missing target whose deepest existing ancestor is a directory on
//     a slot's path and whose missing tail spells the rest of that slot,
//     which a writer creating parents would turn into the slot;
//   - an existing directory on a slot's path (the feature directory
//     down to the slot directory), which an editor could browse into.
//
// A same-named file elsewhere, such as an independent decoy at the
// feature root, is not a slot. A dangling leaf link, or any lookup
// error other than absence, refuses with Err set: where the write would
// land, or whether it is a slot, cannot then be established.
func CheckSlotWrite(featureDir, target string) error {
	featureDir = filepath.Clean(featureDir)
	target = filepath.Clean(target)
	display := target
	if rel, ok := slotRelative(featureDir, target); ok {
		display = rel
		if kind, ok := slotSpelling(rel); ok {
			return &SlotProtectedError{Kind: kind, Target: display}
		}
	}
	unresolved := func(err error) error { return &SlotProtectedError{Target: display, Err: err} }
	anchorInfo, tail, err := slotAnchor(target)
	if err != nil {
		return unresolved(err)
	}
	if tail != "" {
		if leaf, err := os.Lstat(target); err == nil && leaf.Mode()&fs.ModeSymlink != 0 {
			return unresolved(fmt.Errorf("%s is a dangling symbolic link", target))
		} else if err != nil && !slotAbsent(err) {
			return unresolved(err)
		}
	}
	if anchorInfo == nil {
		return nil
	}
	for _, kind := range slotProtectionKinds {
		slot, _ := SlotPath(kind)
		parts := strings.Split(slot, "/")
		for i := len(parts); i >= 0; i-- {
			below := strings.Join(parts[i:], "/")
			dirOnPath := tail == "" && i < len(parts) && anchorInfo.IsDir()
			if !strings.EqualFold(tail, below) && !dirOnPath {
				continue
			}
			node := filepath.Join(append([]string{featureDir}, parts[:i]...)...)
			same, err := sameExisting(anchorInfo, node)
			if err != nil {
				return unresolved(err)
			}
			if same {
				return &SlotProtectedError{Kind: kind, Target: display, Alias: true, Dir: dirOnPath}
			}
		}
	}
	return nil
}

// slotAnchor finds the deepest existing path at or above target,
// following links as the kernel would, and the missing tail below it in
// slash form. No existing ancestor yields a nil info.
func slotAnchor(target string) (fs.FileInfo, string, error) {
	var missing []string
	for p := target; ; {
		info, err := os.Stat(p)
		if err == nil {
			for i, j := 0, len(missing)-1; i < j; i, j = i+1, j-1 {
				missing[i], missing[j] = missing[j], missing[i]
			}
			return info, strings.Join(missing, "/"), nil
		}
		if !slotAbsent(err) {
			return nil, "", err
		}
		parent := filepath.Dir(p)
		if parent == p {
			return nil, "", nil
		}
		missing = append(missing, filepath.Base(p))
		p = parent
	}
}

// sameExisting reports whether path exists and is the same file as
// info; an absent path is simply not the same.
func sameExisting(info fs.FileInfo, path string) (bool, error) {
	other, err := os.Stat(path)
	if err != nil {
		if slotAbsent(err) {
			return false, nil
		}
		return false, err
	}
	return os.SameFile(info, other), nil
}

// slotRelative returns p relative to featureDir in slash form when p
// lies inside it.
func slotRelative(featureDir, p string) (string, bool) {
	rel, err := filepath.Rel(featureDir, p)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", false
	}
	return filepath.ToSlash(rel), true
}

// slotSpelling matches a feature-relative path against both slots,
// ignoring case so a case-insensitive host cannot reach a slot through
// a variant spelling.
func slotSpelling(rel string) (ReceiptKind, bool) {
	for _, kind := range slotProtectionKinds {
		slot, _ := SlotPath(kind)
		if strings.EqualFold(rel, slot) {
			return kind, true
		}
	}
	return "", false
}

// slotAbsent treats a missing name, or a non-directory where a parent
// directory is expected, as absence: no slot can exist below it.
func slotAbsent(err error) bool {
	return errors.Is(err, fs.ErrNotExist) || errors.Is(err, syscall.ENOTDIR)
}
