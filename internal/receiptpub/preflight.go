package receiptpub

import "os"

// Qualify checks the existing ancestors of both publication chains without
// creating anything. Callers use it before write-producing lock setup;
// every mutation still independently qualifies its held directories.
func Qualify(root *os.Root, slot Slot) error {
	paths, err := validateSlot(slot)
	if err != nil {
		return err
	}
	s, err := inspect(root, paths)
	if err != nil {
		return err
	}
	defer s.close()
	if s.state.Kind == StateConflict {
		return stateRefusal(s.state)
	}
	if s.tpatch == nil {
		return refusef(CodeFeatureMissing, "publication requires an existing workspace and feature")
	}
	return qualifyPair(s.lane, s.finalDir)
}
