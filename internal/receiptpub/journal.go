package receiptpub

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"io/fs"
	"slices"
	"strings"

	rr "github.com/tesseracode/tesserapatch/internal/recipereceipt"
)

// Phase is the journal phase.
type Phase string

// Journal phases (ADR-024 A6).
const (
	PhasePrepared  Phase = "prepared"
	PhaseInstalled Phase = "installed"
)

const (
	journalFormat  = "tpatch.receiptpub.journal"
	journalVersion = 1
	finalAbsent    = "absent"
)

// DirIdentity is a directory's device and inode number.
type DirIdentity struct {
	Dev uint64
	Ino uint64
}

type identity = DirIdentity

// Journal is the decoded owned lane journal. It binds the slot, the
// final bytes and mode, the reviewed context and inputs, the original
// absence of the final file, the owned stage and the lane and final
// directory identities. It carries no other path or command field.
type Journal struct {
	Phase         Phase
	Kind          string
	Feature       string
	ReceiptID     string
	Lane          string
	FinalPath     string
	FinalSHA256   string
	FinalLength   uint64
	FinalMode     fs.FileMode
	ContextDigest string
	Inputs        []Input
	StageName     string
	StageIno      uint64
	LaneDir       DirIdentity
	FinalDir      DirIdentity
}

func sha256Hex(b []byte) string {
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

func (v validated) journal(phase Phase, laneDir, finalDir identity, stageIno uint64) Journal {
	return Journal{
		Phase:         phase,
		Kind:          v.req.Kind,
		Feature:       v.req.Slug,
		ReceiptID:     v.req.ReceiptID,
		Lane:          v.req.LaneRel,
		FinalPath:     v.req.FinalRel,
		FinalSHA256:   v.sum,
		FinalLength:   uint64(len(v.req.Final)),
		FinalMode:     v.req.FinalMode,
		ContextDigest: v.req.ContextDigest,
		Inputs:        v.req.Inputs,
		StageName:     v.stage,
		StageIno:      stageIno,
		LaneDir:       laneDir,
		FinalDir:      finalDir,
	}
}

func identityValue(id identity) rr.Value {
	return rr.Obj(rr.M("dev", rr.Uint(id.Dev)), rr.M("ino", rr.Uint(id.Ino)))
}

func (j Journal) value() rr.Value {
	inputs := make([]rr.Value, 0, len(j.Inputs))
	for _, in := range j.Inputs {
		inputs = append(inputs, rr.Obj(rr.M("name", rr.Str(in.Name)), rr.M("sha256", rr.Str(in.SHA256))))
	}
	return rr.Obj(
		rr.M("feature", rr.Str(j.Feature)),
		rr.M("final", rr.Obj(
			rr.M("length", rr.Uint(j.FinalLength)),
			rr.M("mode", rr.Uint(uint64(j.FinalMode))),
			rr.M("original", rr.Str(finalAbsent)),
			rr.M("path", rr.Str(j.FinalPath)),
			rr.M("sha256", rr.Str(j.FinalSHA256)),
		)),
		rr.M("final_dir", identityValue(j.FinalDir)),
		rr.M("format", rr.Str(journalFormat)),
		rr.M("inputs", rr.Arr(inputs...)),
		rr.M("kind", rr.Str(j.Kind)),
		rr.M("lane", rr.Str(j.Lane)),
		rr.M("lane_dir", identityValue(j.LaneDir)),
		rr.M("phase", rr.Str(string(j.Phase))),
		rr.M("preview_context_sha256", rr.Str(j.ContextDigest)),
		rr.M("receipt_id", rr.Str(j.ReceiptID)),
		rr.M("stage", rr.Obj(rr.M("ino", rr.Uint(j.StageIno)), rr.M("name", rr.Str(j.StageName)))),
		rr.M("version", rr.Uint(journalVersion)),
	)
}

// encode returns the canonical journal bytes plus one LF.
func (j Journal) encode() ([]byte, error) {
	b, err := rr.Canonical(j.value())
	if err != nil {
		return nil, &Error{Code: CodeUsage, Detail: "journal is not encodable", Err: err}
	}
	return append(b, '\n'), nil
}

func (j Journal) withPhase(p Phase) Journal {
	j.Phase = p
	return j
}

// residueSkeleton is the fixed prefix of every journal for this slot,
// final and final directory: the canonical encoding up to the start of
// the inputs array. Keys sort so that only derivable members precede it.
func residueSkeleton(j Journal) ([]byte, error) {
	j.Inputs = nil
	enc, err := j.encode()
	if err != nil {
		return nil, err
	}
	marker := []byte(`"format":"` + journalFormat + `","inputs":[`)
	i := bytes.Index(enc, marker)
	if i < 0 {
		return nil, refusef(CodeUsage, "journal skeleton marker missing")
	}
	return enc[:i+len(marker)], nil
}

// prefixCompatible reports whether one of a and b is a prefix of the
// other.
func prefixCompatible(a, b []byte) bool {
	if len(a) > len(b) {
		a, b = b, a
	}
	return bytes.Equal(a, b[:len(a)])
}

type journalDecoder struct{ err error }

func (d *journalDecoder) fail(format string, args ...any) {
	if d.err == nil {
		d.err = refusef(CodeConflict, format, args...)
	}
}

func (d *journalDecoder) object(v rr.Value, where string, keys ...string) map[string]rr.Value {
	if d.err != nil {
		return nil
	}
	if v.Kind != rr.KindObject || len(v.Members) != len(keys) {
		d.fail("journal %s must be an object with exactly %d members", where, len(keys))
		return nil
	}
	out := make(map[string]rr.Value, len(keys))
	for _, m := range v.Members {
		if !slices.Contains(keys, m.Key) {
			d.fail("journal %s has unknown member %q", where, m.Key)
			return nil
		}
		out[m.Key] = m.Value
	}
	return out
}

func (d *journalDecoder) str(v rr.Value, where string) string {
	if d.err == nil && v.Kind != rr.KindString {
		d.fail("journal %s must be a string", where)
	}
	return v.String
}

func (d *journalDecoder) uint(v rr.Value, where string) uint64 {
	if d.err != nil {
		return 0
	}
	if v.Kind != rr.KindNumber {
		d.fail("journal %s must be a non-negative integer", where)
		return 0
	}
	return v.Number
}

func (d *journalDecoder) identity(v rr.Value, where string) identity {
	m := d.object(v, where, "dev", "ino")
	if m == nil {
		return identity{}
	}
	return identity{Dev: d.uint(m["dev"], where+".dev"), Ino: d.uint(m["ino"], where+".ino")}
}

// decodeJournal strictly decodes journal bytes: at most MaxJournalBytes,
// canonical JSON plus exactly one LF, the closed version-1 schema, and
// field grammars. Any failure is malformed: never a license.
func decodeJournal(data []byte) (Journal, error) {
	if len(data) > MaxJournalBytes {
		return Journal{}, refusef(CodeLimitExceeded, "journal is %d bytes, cap %d", len(data), MaxJournalBytes)
	}
	if len(data) < 2 || data[len(data)-1] != '\n' {
		return Journal{}, refusef(CodeConflict, "journal must end in exactly one LF")
	}
	body := data[:len(data)-1]
	root, err := rr.ParseStrict(body)
	if err != nil {
		return Journal{}, &Error{Code: CodeConflict, Detail: "journal is not strict JSON", Err: err}
	}
	if canon, err := rr.Canonical(root); err != nil || !bytes.Equal(canon, body) {
		return Journal{}, refusef(CodeConflict, "journal is not the canonical encoding")
	}
	d := &journalDecoder{}
	top := d.object(root, "root", "feature", "final", "final_dir", "format", "inputs", "kind", "lane",
		"lane_dir", "phase", "preview_context_sha256", "receipt_id", "stage", "version")
	if top == nil {
		return Journal{}, d.err
	}
	if d.str(top["format"], "format") != journalFormat {
		d.fail("journal format is not %s", journalFormat)
	}
	if d.uint(top["version"], "version") != journalVersion {
		d.fail("journal version is not %d", journalVersion)
	}
	j := Journal{
		Phase:         Phase(d.str(top["phase"], "phase")),
		Kind:          d.str(top["kind"], "kind"),
		Feature:       d.str(top["feature"], "feature"),
		ReceiptID:     d.str(top["receipt_id"], "receipt_id"),
		Lane:          d.str(top["lane"], "lane"),
		ContextDigest: d.str(top["preview_context_sha256"], "preview_context_sha256"),
		LaneDir:       d.identity(top["lane_dir"], "lane_dir"),
		FinalDir:      d.identity(top["final_dir"], "final_dir"),
	}
	if final := d.object(top["final"], "final", "length", "mode", "original", "path", "sha256"); final != nil {
		j.FinalLength = d.uint(final["length"], "final.length")
		mode := d.uint(final["mode"], "final.mode")
		j.FinalMode = fs.FileMode(mode)
		if mode > uint64(fs.ModePerm) || !validMode(j.FinalMode) {
			d.fail("journal final.mode %d is invalid", mode)
		}
		if d.str(final["original"], "final.original") != finalAbsent {
			d.fail("journal final.original must be %q", finalAbsent)
		}
		j.FinalPath = d.str(final["path"], "final.path")
		j.FinalSHA256 = d.str(final["sha256"], "final.sha256")
	}
	if stage := d.object(top["stage"], "stage", "ino", "name"); stage != nil {
		j.StageIno = d.uint(stage["ino"], "stage.ino")
		j.StageName = d.str(stage["name"], "stage.name")
	}
	if inputs := top["inputs"]; d.err == nil {
		if inputs.Kind != rr.KindArray || len(inputs.Array) > MaxInputs {
			d.fail("journal inputs must be an array of at most %d entries", MaxInputs)
		} else {
			for i, item := range inputs.Array {
				m := d.object(item, "input", "name", "sha256")
				if m == nil {
					break
				}
				in := Input{Name: d.str(m["name"], "input.name"), SHA256: d.str(m["sha256"], "input.sha256")}
				if d.err == nil && (!isInputName(in.Name) || !isHex64(in.SHA256)) {
					d.fail("journal input %d is invalid", i)
				}
				if d.err == nil && i > 0 && strings.Compare(j.Inputs[i-1].Name, in.Name) >= 0 {
					d.fail("journal inputs are not strictly sorted by name")
				}
				j.Inputs = append(j.Inputs, in)
			}
		}
	}
	if d.err != nil {
		return Journal{}, d.err
	}
	switch {
	case j.Phase != PhasePrepared && j.Phase != PhaseInstalled:
		d.fail("journal phase %q is unknown", j.Phase)
	case !isReceiptID(j.ReceiptID):
		d.fail("journal receipt_id is invalid")
	case !isHex64(j.FinalSHA256) || !isHex64(j.ContextDigest):
		d.fail("journal digests are invalid")
	case j.FinalLength > MaxFinalBytes:
		d.fail("journal final.length exceeds %d", MaxFinalBytes)
	case j.StageName != stageNameFor(j.ReceiptID):
		d.fail("journal stage name does not derive from receipt_id")
	}
	if d.err != nil {
		return Journal{}, d.err
	}
	if _, err := validateSlot(Slot{Slug: j.Feature, Kind: j.Kind, LaneRel: j.Lane, FinalRel: j.FinalPath}); err != nil {
		return Journal{}, refusef(CodeConflict, "journal slot is invalid: %v", err)
	}
	return j, nil
}

// matchesRequest compares every request-derived journal field.
func (j Journal) matchesRequest(v validated) bool {
	want := v.journal(j.Phase, j.LaneDir, j.FinalDir, j.StageIno)
	return j.Kind == want.Kind && j.Feature == want.Feature && j.ReceiptID == want.ReceiptID &&
		j.Lane == want.Lane && j.FinalPath == want.FinalPath && j.FinalSHA256 == want.FinalSHA256 &&
		j.FinalLength == want.FinalLength && j.FinalMode == want.FinalMode &&
		j.ContextDigest == want.ContextDigest && j.StageName == want.StageName &&
		slices.Equal(j.Inputs, want.Inputs)
}
