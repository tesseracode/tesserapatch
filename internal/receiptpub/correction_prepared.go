package receiptpub

import (
	"bytes"
	"errors"
	"io/fs"
	"os"
	"reflect"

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
// old request independently or refuse. DiscardPreparedCorrection binds this
// observation to the scan that removes evidence.
func ReadPreparedCorrection(root *os.Root, slot Slot, want Expect) (PreparedCorrection, error) {
	paths, err := validateSlot(slot)
	if err != nil {
		return PreparedCorrection{}, err
	}
	if err := checkCorrectionSlot(slot, want); err != nil {
		return PreparedCorrection{}, err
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
	return observePrepared(s), nil
}

// DiscardPreparedCorrection is DiscardPrepared for a correction transaction
// previously observed by ReadPreparedCorrection. The scan that removes
// evidence must equal that reviewed observation, including journal, temp,
// stage and directory identities; otherwise it preserves the evidence.
func DiscardPreparedCorrection(root *os.Root, req Request, reviewed PreparedCorrection) error {
	if err := checkCorrectionSlot(req.Slot(), Expect{ReceiptID: req.ReceiptID, Mode: req.FinalMode}); err != nil {
		return err
	}
	return discardPrepared(root, req, func(s *scan) error {
		if !reflect.DeepEqual(observePrepared(s), reviewed) {
			return &Error{Code: CodeConflict, Reason: ReasonJournalMismatch,
				Detail: "prepared correction evidence differs from the reviewed observation; preserved"}
		}
		return nil
	})
}

func checkCorrectionSlot(slot Slot, want Expect) error {
	if slot.Kind != string(recipereceipt.KindSameByteBindingCorrection) ||
		slot.LaneRel != LaneRoot+"/"+slot.Slug+"/binding-correction" ||
		!isReceiptID(want.ReceiptID) || !validMode(want.Mode) {
		return refusef(CodeUsage, "prepared correction requires its derived slot, original receipt ID and expected mode")
	}
	return nil
}

func observePrepared(s *scan) PreparedCorrection {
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
	return out
}
