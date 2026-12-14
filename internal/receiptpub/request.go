package receiptpub

import (
	"bytes"
	"io/fs"
	"slices"
	"strings"

	"github.com/tesseracode/tesserapatch/internal/recipereceipt"
)

// Bounds (ADR-024 A6). Overflow refuses before any mutation.
const (
	MaxFinalBytes     = 1 << 20
	MaxJournalBytes   = 2 << 20
	MaxInputs         = 16384
	MaxInputNameBytes = 128
	maxTokenBytes     = 64
)

// LaneRoot is the ignored local root of every identity-receipt lane;
// a lane is LaneRoot/<slug>/<lane-name>.
const LaneRoot = ".tpatch/local/identity-receipts"

// reservedLane is the GH #19 recipe transaction lane, which this
// publisher never uses.
const reservedLane = "recipe-txn"

// Lane entry names. The stage name embeds the receipt ID's hex digest.
const (
	journalName   = "journal.json"
	tempName      = "journal.tmp"
	stagePrefix   = "stage-"
	receiptPrefix = "ir_"
)

// Slot names one publication slot: the final receipt file and the
// owned local lane that carries its pending state.
type Slot struct {
	Slug     string
	Kind     string
	LaneRel  string
	FinalRel string
}

// Input is one named input identity bound into the journal.
type Input struct {
	Name   string
	SHA256 string
}

// Request is one publication of exactly one immutable final file.
type Request struct {
	Slug      string
	Kind      string
	ReceiptID string
	// LaneRel is .tpatch/local/identity-receipts/<slug>/<lane-name>.
	LaneRel string
	// FinalRel is .tpatch/features/<slug>/artifacts/identity-receipts/
	// <kind>/<leaf>.json.
	FinalRel  string
	Final     []byte
	FinalMode fs.FileMode
	// ContextDigest is the SHA-256 (lowercase hex) of the reviewed
	// preview context.
	ContextDigest string
	Inputs        []Input
}

// Slot returns the request's slot.
func (r Request) Slot() Slot {
	return Slot{Slug: r.Slug, Kind: r.Kind, LaneRel: r.LaneRel, FinalRel: r.FinalRel}
}

// slotPaths is a validated slot split into components below .tpatch.
type slotPaths struct {
	Slot
	laneName  string
	laneComps []string // below .tpatch: local, identity-receipts, <slug>, <lane>
	finalDir  []string // below .tpatch: features, <slug>, artifacts, identity-receipts, <kind>
	finalLeaf string
}

// laneLink and finalLink are the slot's paths relative to .tpatch.
func (p slotPaths) laneLink(name string) string {
	return strings.Join(p.laneComps, "/") + "/" + name
}

func (p slotPaths) finalLink() string {
	return strings.Join(p.finalDir, "/") + "/" + p.finalLeaf
}

func validateSlot(s Slot) (slotPaths, error) {
	if _, err := recipereceipt.CanonicalSlug(s.Slug); err != nil {
		return slotPaths{}, refusef(CodeUsage, "slug %q is not canonical", s.Slug)
	}
	if !isToken(s.Kind) {
		return slotPaths{}, refusef(CodeUsage, "kind %q is not a lowercase token", s.Kind)
	}
	lane, err := splitRel(s.LaneRel)
	if err != nil {
		return slotPaths{}, err
	}
	if len(lane) != 5 || lane[0] != ".tpatch" || lane[1] != "local" || lane[2] != "identity-receipts" || lane[3] != s.Slug {
		return slotPaths{}, refusef(CodeUsage, "lane %q is not %s/%s/<lane-name>", s.LaneRel, LaneRoot, s.Slug)
	}
	if !isToken(lane[4]) || lane[4] == reservedLane {
		return slotPaths{}, refusef(CodeUsage, "lane name %q is not an unreserved lowercase token", lane[4])
	}
	final, err := splitRel(s.FinalRel)
	if err != nil {
		return slotPaths{}, err
	}
	if len(final) != 7 || final[0] != ".tpatch" || final[1] != "features" || final[2] != s.Slug ||
		final[3] != "artifacts" || final[4] != "identity-receipts" || final[5] != s.Kind {
		return slotPaths{}, refusef(CodeUsage, "final %q is not .tpatch/features/%s/artifacts/identity-receipts/%s/<leaf>.json", s.FinalRel, s.Slug, s.Kind)
	}
	leaf := final[6]
	if !strings.HasSuffix(leaf, ".json") || !isToken(strings.TrimSuffix(leaf, ".json")) {
		return slotPaths{}, refusef(CodeUsage, "final leaf %q is not <token>.json", leaf)
	}
	return slotPaths{
		Slot:      s,
		laneName:  lane[4],
		laneComps: lane[1:],
		finalDir:  final[1:6],
		finalLeaf: leaf,
	}, nil
}

// splitRel validates a workspace-relative slash path inside .tpatch.
func splitRel(rel string) ([]string, error) {
	if rel == "" || strings.HasPrefix(rel, "/") || strings.ContainsAny(rel, "\\\x00:") {
		return nil, refusef(CodeUsage, "path %q must be a relative slash path", rel)
	}
	parts := strings.Split(rel, "/")
	for _, p := range parts {
		if p == "" || p == "." || p == ".." {
			return nil, refusef(CodeUsage, "path %q has an empty, . or .. component", rel)
		}
	}
	if parts[0] != ".tpatch" {
		return nil, refusef(CodeUsage, "path %q is not inside .tpatch", rel)
	}
	return parts, nil
}

// isToken reports a lowercase kebab token of at most 64 bytes.
func isToken(s string) bool {
	if len(s) == 0 || len(s) > maxTokenBytes {
		return false
	}
	start := true
	for _, b := range []byte(s) {
		switch {
		case b == '-':
			if start {
				return false
			}
			start = true
		case b >= 'a' && b <= 'z', b >= '0' && b <= '9':
			start = false
		default:
			return false
		}
	}
	return !start
}

func isHex64(s string) bool {
	if len(s) != 64 {
		return false
	}
	for _, b := range []byte(s) {
		if !(b >= '0' && b <= '9' || b >= 'a' && b <= 'f') {
			return false
		}
	}
	return true
}

func isReceiptID(s string) bool {
	return strings.HasPrefix(s, receiptPrefix) && isHex64(s[len(receiptPrefix):])
}

// isInputName allows lowercase ASCII letters, digits and . _ : @ + -,
// starting with a letter or digit; never a path separator.
func isInputName(s string) bool {
	if len(s) == 0 || len(s) > MaxInputNameBytes {
		return false
	}
	for i, b := range []byte(s) {
		alnum := b >= 'a' && b <= 'z' || b >= '0' && b <= '9'
		if i == 0 && !alnum {
			return false
		}
		if !alnum && !strings.ContainsRune("._:@+-", rune(b)) {
			return false
		}
	}
	return true
}

func stageNameFor(receiptID string) string {
	return stagePrefix + strings.TrimPrefix(receiptID, receiptPrefix)
}

func isStageName(name string) bool {
	return strings.HasPrefix(name, stagePrefix) && isHex64(name[len(stagePrefix):])
}

func validMode(m fs.FileMode) bool {
	return m&^fs.ModePerm == 0 && m&0o400 != 0
}

// validated is a request whose every field passed validation, with its
// inputs sorted and its worst-case journal size bounded.
type validated struct {
	req   Request
	paths slotPaths
	stage string
	sum   string
}

func validateRequest(r Request) (validated, error) {
	paths, err := validateSlot(r.Slot())
	if err != nil {
		return validated{}, err
	}
	if !isReceiptID(r.ReceiptID) {
		return validated{}, refusef(CodeUsage, "receipt ID %q is not ir_<64 lowercase hex>", r.ReceiptID)
	}
	if !validMode(r.FinalMode) {
		return validated{}, refusef(CodeUsage, "final mode %#o must be permission bits with owner read", uint32(r.FinalMode))
	}
	if !isHex64(r.ContextDigest) {
		return validated{}, refusef(CodeUsage, "context digest must be 64 lowercase hex")
	}
	if len(r.Inputs) > MaxInputs {
		return validated{}, refusef(CodeLimitExceeded, "%d inputs exceed %d", len(r.Inputs), MaxInputs)
	}
	inputs := slices.Clone(r.Inputs)
	slices.SortFunc(inputs, func(a, b Input) int { return strings.Compare(a.Name, b.Name) })
	for i, in := range inputs {
		if !isInputName(in.Name) {
			return validated{}, refusef(CodeUsage, "input name %q is invalid", in.Name)
		}
		if !isHex64(in.SHA256) {
			return validated{}, refusef(CodeUsage, "input %q digest must be 64 lowercase hex", in.Name)
		}
		if i > 0 && inputs[i-1].Name == in.Name {
			return validated{}, refusef(CodeUsage, "input %q is duplicated", in.Name)
		}
	}
	if len(r.Final) > MaxFinalBytes {
		return validated{}, refusef(CodeLimitExceeded, "final is %d bytes, cap %d", len(r.Final), MaxFinalBytes)
	}
	if err := checkEnvelope(r.Final, r.Kind, r.Slug, r.ReceiptID); err != nil {
		return validated{}, err
	}
	v := validated{req: r, paths: paths, stage: stageNameFor(r.ReceiptID), sum: sha256Hex(r.Final)}
	v.req.Inputs = inputs
	v.req.Final = slices.Clone(r.Final)
	worst := v.journal(PhaseInstalled, identity{Dev: maxUint64, Ino: maxUint64}, identity{Dev: maxUint64, Ino: maxUint64}, maxUint64)
	encoded, err := worst.encode()
	if err != nil {
		return validated{}, err
	}
	if len(encoded) > MaxJournalBytes {
		return validated{}, refusef(CodeLimitExceeded, "journal would be %d bytes, cap %d", len(encoded), MaxJournalBytes)
	}
	return v, nil
}

const maxUint64 = ^uint64(0)

// envelopeKeys is the exact ADR-024 A3 envelope member set, sorted.
var envelopeKeys = []string{"feature", "kind", "object_format", "payload", "receipt_id", "validation_version", "version"}

// checkEnvelope enforces the kind-generic ADR-024 A3 envelope rules the
// publisher relies on: canonical JSON plus exactly one LF; exactly the
// A3 members with version and validation_version 1, a known object
// format and an object payload; kind, feature and receipt_id matching
// the slot; and a receipt_id equal to the recomputed identity. Payload
// semantics belong to the kind's own codec.
// envelopeReceiptID validates final as a self-consistent A3 envelope for
// kind and slug and returns its receipt_id, which checkEnvelope has
// recomputed. It does not bind the final to any caller expectation.
func envelopeReceiptID(final []byte, kind, slug string) (string, error) {
	if len(final) < 2 || final[len(final)-1] != '\n' {
		return "", refusef(CodeEnvelopeInvalid, "final must be canonical JSON plus exactly one LF")
	}
	root, err := recipereceipt.ParseStrict(final[:len(final)-1])
	if err != nil {
		return "", &Error{Code: CodeEnvelopeInvalid, Detail: "final is not strict JSON", Err: err}
	}
	id, _ := root.Get("receipt_id")
	if root.Kind != recipereceipt.KindObject || id.Kind != recipereceipt.KindString {
		return "", refusef(CodeEnvelopeInvalid, "final has no string receipt_id")
	}
	if err := checkEnvelope(final, kind, slug, id.String); err != nil {
		return "", err
	}
	return id.String, nil
}

func checkEnvelope(final []byte, kind, slug, receiptID string) error {
	if len(final) < 2 || final[len(final)-1] != '\n' {
		return refusef(CodeEnvelopeInvalid, "final must be canonical JSON plus exactly one LF")
	}
	body := final[:len(final)-1]
	root, err := recipereceipt.ParseStrict(body)
	if err != nil {
		return &Error{Code: CodeEnvelopeInvalid, Detail: "final is not strict JSON", Err: err}
	}
	canonical, err := recipereceipt.Canonical(root)
	if err != nil || !bytes.Equal(canonical, body) {
		return refusef(CodeEnvelopeInvalid, "final is not the canonical encoding")
	}
	if root.Kind != recipereceipt.KindObject || len(root.Members) != len(envelopeKeys) {
		return refusef(CodeEnvelopeInvalid, "final is not an envelope object with exactly %s", strings.Join(envelopeKeys, ", "))
	}
	for i, m := range root.Members {
		if m.Key != envelopeKeys[i] {
			return refusef(CodeEnvelopeInvalid, "final envelope member %q is not %q", m.Key, envelopeKeys[i])
		}
	}
	for _, c := range []struct{ key, want string }{{"feature", slug}, {"kind", kind}, {"receipt_id", receiptID}} {
		got, _ := root.Get(c.key)
		if got.Kind != recipereceipt.KindString || got.String != c.want {
			return refusef(CodeEnvelopeInvalid, "final %s does not match %q", c.key, c.want)
		}
	}
	for _, key := range []string{"validation_version", "version"} {
		if got, _ := root.Get(key); got.Kind != recipereceipt.KindNumber || got.Number != 1 {
			return refusef(CodeEnvelopeInvalid, "final %s is not 1", key)
		}
	}
	if got, _ := root.Get("object_format"); got.Kind != recipereceipt.KindString || (got.String != "sha1" && got.String != "sha256") {
		return refusef(CodeEnvelopeInvalid, "final object_format is not sha1 or sha256")
	}
	if got, _ := root.Get("payload"); got.Kind != recipereceipt.KindObject {
		return refusef(CodeEnvelopeInvalid, "final payload is not an object")
	}
	without := recipereceipt.Value{Kind: recipereceipt.KindObject}
	for _, m := range root.Members {
		if m.Key != "receipt_id" {
			without.Members = append(without.Members, m)
		}
	}
	encoded, err := recipereceipt.Canonical(without)
	if err != nil {
		return &Error{Code: CodeEnvelopeInvalid, Detail: "final envelope is not encodable", Err: err}
	}
	if id := recipereceipt.ReceiptID(encoded); id != receiptID {
		return refusef(CodeEnvelopeInvalid, "receipt_id %q does not match recomputed %q", receiptID, id)
	}
	return nil
}
