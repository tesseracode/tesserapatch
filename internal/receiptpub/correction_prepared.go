package receiptpub

import (
	"bytes"
	"errors"
	"io/fs"
	"os"

	"github.com/tesseracode/tesserapatch/internal/recipereceipt"
)

// PreparedCorrection is a read-only observation, not publication authority.
// Stage is detached owned stage data, or nil when State.StagePresent is false.
// The identities let the caller detect replacement between its prewrite and
// under-lock reviews, including a same-byte replacement of the journal.
type PreparedCorrection struct {
	State           State
	Stage           []byte
	JournalIdentity DirIdentity
	TempIdentity    DirIdentity
	Directories     []DirIdentity
}

// ReadPreparedCorrection reads only a complete owned prepared correction
// transaction with an absent final. The caller derives slot from the strict
// current subject, supplies the original reviewed ID and expected mode, then
// independently decodes Stage and checks the journal's context/input tuple.
// A missing stage does not invent bytes: the caller must reconstruct the exact
// old request independently or refuse. DiscardPrepared still validates the
// exact request and re-pins all evidence before any removal.
func ReadPreparedCorrection(root *os.Root, slot Slot, want Expect) (PreparedCorrection, error) {
	paths, err := validateSlot(slot)
	if err != nil {
		return PreparedCorrection{}, err
	}
	if slot.Kind != string(recipereceipt.KindSameByteBindingCorrection) ||
		slot.LaneRel != LaneRoot+"/"+slot.Slug+"/binding-correction" ||
		!isReceiptID(want.ReceiptID) || !validMode(want.Mode) {
		return PreparedCorrection{}, refusef(CodeUsage, "prepared correction requires its derived slot, original receipt ID and expected mode")
	}
	s, err := inspect(root, paths)
	if err != nil {
		return PreparedCorrection{}, err
	}
	defer s.close()
	if s.state.Kind != StatePending {
		return PreparedCorrection{}, stateRefusal(s.state)
	}
	if s.decoded.ReceiptID != want.ReceiptID || s.decoded.FinalMode != want.Mode {
		return PreparedCorrection{}, refusef(CodeJournalMismatch, "prepared correction does not match the original receipt ID and expected mode")
	}
	t := scanTxn(root, s, paths)
	if err := t.check(); err != nil {
		return PreparedCorrection{}, err
	}
	if _, err := s.finalDir.Lstat(paths.finalLeaf); !errors.Is(err, fs.ErrNotExist) {
		return PreparedCorrection{}, &Error{Code: CodeConflict, Reason: ReasonFinalDiffers,
			Detail: "the final is no longer absent; prepared evidence is preserved", Err: err}
	}
	out := PreparedCorrection{State: s.state, JournalIdentity: s.journal.id.dir()}
	if s.stage != nil {
		out.Stage = bytes.Clone(s.stage.data)
	}
	if s.temp != nil {
		out.TempIdentity = s.temp.id.dir()
	}
	for _, pin := range s.pins {
		id, _ := idOf(pin.info)
		out.Directories = append(out.Directories, id.dir())
	}
	return out, nil
}
