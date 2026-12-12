package recipereceipt

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"slices"
	"unicode/utf8"

	"github.com/tesseracode/tesserapatch/internal/intent"
)

// ReceiptKind is the sole receipt discriminator (ADR-024 A2).
type ReceiptKind string

// Recipe-kind receipts defined by ADR-013 A7.3.
const (
	KindManualRecipeAcceptance ReceiptKind = "manual-recipe-acceptance"
	KindLegacyRecipeAdoption   ReceiptKind = "legacy-recipe-adoption"
)

// Patch kinds ADR-024 A2 defines; never valid in a recipe slot.
const (
	kindLegacyPatchAdoption       = "legacy-patch-adoption"
	kindSameByteBindingCorrection = "same-byte-binding-correction"
)

// Base sources, determined by kind (A7.3 base row).
const (
	BaseSourceCheckpointHead  = "checkpoint-head"
	BaseSourceStatusApplyBase = "status-apply-base"
)

// ProofMethod is the A7.3 proof method literal.
const ProofMethod = "literal-base-and-ordered-ops/v1"

const receiptIDDomain = "tpatch.identity-receipt/v1"

// Gate result kinds (A7.3 proof row).
const (
	GateSHA256Match  = "sha256-match"
	GateAbsent       = "absent"
	GateUngated      = "ungated"
	GateNotWriteFile = "not-write-file"
)

// BaseSource returns the base source enum the kind requires.
func (k ReceiptKind) BaseSource() (string, bool) {
	switch k {
	case KindManualRecipeAcceptance:
		return BaseSourceCheckpointHead, true
	case KindLegacyRecipeAdoption:
		return BaseSourceStatusApplyBase, true
	}
	return "", false
}

// SlotPath returns the feature-relative slot for a recipe kind. Slots
// are derived from the kind, never accepted as input paths.
func SlotPath(kind ReceiptKind) (string, error) {
	if _, ok := kind.BaseSource(); !ok {
		return "", refuse(CodeBindingMalformed, "%q is not a recipe receipt kind", kind)
	}
	return "artifacts/identity-receipts/" + string(kind) + "/current.json", nil
}

// Identity is an artifact identity: presence, raw SHA-256, length and
// permission bits. An absent identity carries nothing else.
type Identity struct {
	Present bool
	SHA256  string
	Length  uint64
	Mode    uint32
}

// GateResult is one proof row's literal gate result at B.
type GateResult struct {
	Kind    string
	SHA256  string // sha256-match only: bare lowercase hex
	Blob    string // sha256-match only: blob OID at B
	GitMode string // sha256-match only: "100644" or "100755"
}

// Receipt is the decoded recipe-kind receipt. The base assertion and
// the validated commit are the same OID (A7.3), held once in Base.
type Receipt struct {
	Kind            ReceiptKind
	Feature         string
	ObjectFormat    string
	Recipe          Identity
	Base            string
	PriorProvenance Identity
	Prerequisites   string
	Proof           []GateResult
}

func derived(v Value) Value   { return Obj(M("state", Str("derived")), M("value", v)) }
func validated(v Value) Value { return Obj(M("state", Str("validated")), M("value", v)) }
func unknown() Value          { return Obj(M("state", Str("unknown"))) }

func identityValue(id Identity) Value {
	if !id.Present {
		return Obj(M("present", BoolValue(false)))
	}
	return Obj(M("present", BoolValue(true)), M("sha256", Str(id.SHA256)),
		M("length", Uint(id.Length)), M("mode", Uint(uint64(id.Mode))))
}

func gateValue(g GateResult) Value {
	if g.Kind == GateSHA256Match {
		return Obj(M("kind", Str(g.Kind)), M("sha256", Str(g.SHA256)), M("blob", Str(g.Blob)), M("git_mode", Str(g.GitMode)))
	}
	return Obj(M("kind", Str(g.Kind)))
}

// BaseSourceDigest is the lowercase hex SHA-256 of canonical
// [source,feature,assertion] (no LF).
func BaseSourceDigest(source, feature, assertion string) (string, error) {
	b, err := Canonical(Arr(Str(source), Str(feature), Str(assertion)))
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:]), nil
}

// validate checks every field of r against A3/A7.3 field truth.
func (r Receipt) validate() error {
	bad := func(format string, args ...any) error { return refuse(CodeBindingMalformed, format, args...) }
	switch r.Kind {
	case KindManualRecipeAcceptance, KindLegacyRecipeAdoption:
	case kindLegacyPatchAdoption, kindSameByteBindingCorrection:
		return bad("patch kind %q is not supported in a recipe slot", r.Kind)
	default:
		return bad("unknown receipt kind %q", r.Kind)
	}
	if _, err := intent.CanonicalSlug(r.Feature); err != nil {
		return bad("feature %q is not a canonical slug", r.Feature)
	}
	oidLen, ok := oidHexLen(r.ObjectFormat)
	if !ok {
		return bad("object_format %q is not sha1 or sha256", r.ObjectFormat)
	}
	if !r.Recipe.Present {
		return bad("subject recipe must be present")
	}
	if err := validateIdentity(r.Recipe, MaxRecipeBytes); err != nil {
		return bad("subject recipe: %v", err)
	}
	if r.Recipe.Length == 0 {
		return bad("subject recipe is empty")
	}
	if err := validateIdentity(r.PriorProvenance, MaxSidecarBytes); err != nil {
		return bad("prior_provenance: %v", err)
	}
	if !isLowerHex(r.Base, oidLen) {
		return bad("base is not a full lowercase %s OID", r.ObjectFormat)
	}
	if !isLowerHex(r.Prerequisites, 64) {
		return bad("prerequisites is not 64 lowercase hex")
	}
	if len(r.Proof) == 0 || len(r.Proof) > MaxOperations {
		return bad("proof has %d operations", len(r.Proof))
	}
	for i, g := range r.Proof {
		switch g.Kind {
		case GateSHA256Match:
			if !isLowerHex(g.SHA256, 64) || !isLowerHex(g.Blob, oidLen) || (g.GitMode != "100644" && g.GitMode != "100755") {
				return bad("proof op %d: malformed sha256-match", i+1)
			}
		case GateAbsent, GateUngated, GateNotWriteFile:
			if g.SHA256 != "" || g.Blob != "" || g.GitMode != "" {
				return bad("proof op %d: %s carries extra fields", i+1, g.Kind)
			}
		default:
			return bad("proof op %d: unknown gate result %q", i+1, g.Kind)
		}
	}
	// A7.1: a historical adoption with no literal gate is
	// anchor-not-needed, never a legacy-recipe-adoption receipt.
	if r.Kind == KindLegacyRecipeAdoption {
		gated := false
		for _, g := range r.Proof {
			if g.Kind == GateAbsent || g.Kind == GateSHA256Match {
				gated = true
			}
		}
		if !gated {
			return bad("legacy-recipe-adoption needs at least one absent or sha256-match gate")
		}
	}
	return nil
}

func validateIdentity(id Identity, maxLen uint64) error {
	if !id.Present {
		if id != (Identity{}) {
			return fmt.Errorf("absent identity carries fields")
		}
		return nil
	}
	if !isLowerHex(id.SHA256, 64) {
		return fmt.Errorf("sha256 is not 64 lowercase hex")
	}
	if id.Length > maxLen {
		return fmt.Errorf("length %d exceeds %d", id.Length, maxLen)
	}
	// Conservative: mode is the permission bits only (os.FileMode.Perm).
	if id.Mode > 0o777 {
		return fmt.Errorf("mode %d is not permission bits", id.Mode)
	}
	return nil
}

func oidHexLen(format string) (int, bool) {
	switch format {
	case "sha1":
		return 40, true
	case "sha256":
		return 64, true
	}
	return 0, false
}

// envelope builds the A3 envelope value without receipt_id.
func (r Receipt) envelope() (Value, error) {
	if err := r.validate(); err != nil {
		return Value{}, err
	}
	source, _ := r.Kind.BaseSource()
	sourceDigest, err := BaseSourceDigest(source, r.Feature, r.Base)
	if err != nil {
		return Value{}, err
	}
	rows := make([]Value, 0, len(r.Proof))
	for i, g := range r.Proof {
		rows = append(rows, Obj(
			M("index", derived(Uint(uint64(i+1)))),
			M("gate", validated(gateValue(g))),
			M("execution", validated(Str("compatible"))),
		))
	}
	payload := Obj(
		M("subject", Obj(M("recipe", derived(identityValue(r.Recipe))))),
		M("patch", Obj(M("at_authorship", unknown()))),
		M("base", Obj(
			M("source", derived(Str(source))),
			M("assertion", derived(Str(r.Base))),
			M("source_sha256", derived(Str(sourceDigest))),
			M("commit", validated(Str(r.Base))),
		)),
		M("bindings", Obj(
			M("prior_provenance", validated(identityValue(r.PriorProvenance))),
			M("prerequisites", validated(Str(r.Prerequisites))),
		)),
		M("proof", Obj(
			M("method", derived(Str(ProofMethod))),
			M("operations", Arr(rows...)),
		)),
		M("unknowns", Obj(
			M("original_generation_time", unknown()),
			M("original_author", unknown()),
			M("original_generation_base", unknown()),
			M("capture_event", unknown()),
		)),
	)
	return Obj(
		M("version", Uint(1)),
		M("validation_version", Uint(1)),
		M("kind", Str(string(r.Kind))),
		M("feature", Str(r.Feature)),
		M("object_format", Str(r.ObjectFormat)),
		M("payload", payload),
	), nil
}

// ReceiptID derives "ir_" + hex SHA-256 over the domain, one NUL and
// the canonical envelope without receipt_id (no LF).
func ReceiptID(canonicalWithoutID []byte) string {
	h := sha256.New()
	h.Write([]byte(receiptIDDomain))
	h.Write([]byte{0})
	h.Write(canonicalWithoutID)
	return "ir_" + hex.EncodeToString(h.Sum(nil))
}

// Encode returns the receipt ID and the exact file bytes: the canonical
// complete envelope plus one LF.
func (r Receipt) Encode() (string, []byte, error) {
	env, err := r.envelope()
	if err != nil {
		return "", nil, err
	}
	without, err := Canonical(env)
	if err != nil {
		return "", nil, err
	}
	id := ReceiptID(without)
	env.Members = append(env.Members, M("receipt_id", Str(id)))
	full, err := Canonical(env)
	if err != nil {
		return "", nil, err
	}
	if len(full)+1 > MaxReceiptFileBytes {
		return "", nil, refuse(CodeLimitExceeded, "receipt exceeds %d bytes", MaxReceiptFileBytes)
	}
	return id, append(full, '\n'), nil
}

// DecodeReceipt strictly decodes receipt file bytes. It rebuilds the
// canonical envelope from the decoded fields, recomputes the ID and
// requires the file to equal the canonical bytes plus exactly one LF.
func DecodeReceipt(file []byte) (Receipt, string, error) {
	bad := func(format string, args ...any) error { return refuse(CodeBindingMalformed, format, args...) }
	if len(file) > MaxReceiptFileBytes {
		return Receipt{}, "", refuse(CodeLimitExceeded, "receipt is %d bytes, cap %d", len(file), MaxReceiptFileBytes)
	}
	if len(file) == 0 || file[len(file)-1] != '\n' {
		return Receipt{}, "", bad("receipt must end in exactly one LF")
	}
	root, err := ParseStrict(file[:len(file)-1])
	if err != nil {
		return Receipt{}, "", &Refusal{Code: CodeBindingMalformed, Exit: ExitPolicy, Err: err}
	}
	d := &receiptDecoder{}
	r, claimed := d.receipt(root)
	if d.err != nil {
		return Receipt{}, "", bad("%v", d.err)
	}
	id, canon, err := r.Encode()
	if err != nil {
		return Receipt{}, "", err
	}
	if claimed != id {
		return Receipt{}, "", bad("receipt_id %q does not match recomputed %q", claimed, id)
	}
	if !bytes.Equal(canon, file) {
		return Receipt{}, "", bad("receipt bytes are not the canonical encoding")
	}
	return r, id, nil
}

// DecodeReceiptAt decodes a receipt read from kind's slot for slug and
// requires the decoded kind and feature to match the slot and owner.
func DecodeReceiptAt(kind ReceiptKind, slug string, file []byte) (Receipt, string, error) {
	if _, err := SlotPath(kind); err != nil {
		return Receipt{}, "", err
	}
	r, id, err := DecodeReceipt(file)
	if err != nil {
		return Receipt{}, "", err
	}
	if r.Kind != kind {
		return Receipt{}, "", refuse(CodeBindingMalformed, "slot %s holds kind %s", kind, r.Kind)
	}
	if r.Feature != slug {
		return Receipt{}, "", refuse(CodeBindingMalformed, "receipt feature %q is not %q", r.Feature, slug)
	}
	return r, id, nil
}

// CompareSlot compares existing slot bytes with a proposed receipt's
// file bytes (A7.3). Both are bounded at MaxReceiptFileBytes before any
// parse, and the proposal must strictly decode before equality can
// succeed, so two identical invalid images never compare equal. Then
// equal bytes are the same receipt; a readable existing image claiming
// the proposed ID with other bytes (for example a non-canonical
// spelling of it), or any other valid receipt, is binding-conflict; an
// existing image that does not decode and does not claim the proposed
// ID is binding-malformed, as it would be standalone.
func CompareSlot(existing, proposed []byte) error {
	for _, b := range [][]byte{existing, proposed} {
		if len(b) > MaxReceiptFileBytes {
			return refuse(CodeLimitExceeded, "receipt image is %d bytes, cap %d", len(b), MaxReceiptFileBytes)
		}
	}
	_, proposedID, err := DecodeReceipt(proposed)
	if err != nil {
		return err
	}
	if bytes.Equal(existing, proposed) {
		return nil
	}
	if claimsReceiptID(existing, proposedID) {
		return refuse(CodeBindingConflict, "same receipt ID %s with different bytes", proposedID)
	}
	_, id, err := DecodeReceipt(existing)
	if err != nil {
		return err
	}
	return refuse(CodeBindingConflict, "slot holds receipt %s, proposed %s", id, proposedID)
}

// The byte cap still applies, but a readable conflicting image need not
// fit the node cap for a valid receipt. Inspect it without building it.
func claimsReceiptID(file []byte, id string) bool {
	if len(file) > MaxReceiptFileBytes || !utf8.Valid(file) {
		return false
	}
	matches := false
	p := parser{data: file, member: func(depth int, key string, raw []byte) {
		if depth == 0 && key == "receipt_id" && raw[0] == '"' {
			r := parser{data: raw}
			token, err := r.scanString()
			matches = err == nil && token.equal(id)
		}
	}}
	p.skipWS()
	return p.skip(0) == nil && p.end() == nil && matches
}

type receiptDecoder struct{ err error }

func (d *receiptDecoder) fail(format string, args ...any) {
	if d.err == nil {
		d.err = fmt.Errorf(format, args...)
	}
}

// fieldSet is an object's members by expected key. It points into the
// parsed members, so a lookup allocates nothing.
type fieldSet struct {
	keys []string
	vals [8]*Value
}

// at returns the member named k, or the zero Value when it is absent.
func (f fieldSet) at(k string) Value {
	if i := slices.Index(f.keys, k); i >= 0 && f.vals[i] != nil {
		return *f.vals[i]
	}
	return Value{}
}

// fields requires v to be an object with exactly the named keys. After
// the first failure it no longer inspects anything: the receipt is
// refused with that failure.
func (d *receiptDecoder) fields(v Value, where string, keys ...string) fieldSet {
	f := fieldSet{keys: keys}
	if d.err != nil {
		return f
	}
	if v.Kind != KindObject {
		d.fail("%s is not an object", where)
		return f
	}
	for i := range v.Members {
		m := &v.Members[i]
		k := slices.Index(keys, m.Key)
		if k < 0 {
			d.fail("%s has unknown key %q", where, m.Key)
			continue
		}
		f.vals[k] = &m.Value
	}
	for i, k := range keys {
		if f.vals[i] == nil {
			d.fail("%s is missing %q", where, k)
		}
	}
	return f
}

func (d *receiptDecoder) str(v Value, where string) string {
	if v.Kind != KindString {
		d.fail("%s is not a string", where)
	}
	return v.String
}

func (d *receiptDecoder) uint(v Value, where string) uint64 {
	if !v.isCanonicalUint() {
		d.fail("%s is not a non-negative integer", where)
	}
	return v.Number
}

func (d *receiptDecoder) fact(v Value, where, state string) Value {
	f := d.fields(v, where, "state", "value")
	if got := d.str(f.at("state"), where+".state"); got != state {
		d.fail("%s.state is %q, want %q", where, got, state)
	}
	return f.at("value")
}

func (d *receiptDecoder) unknownFact(v Value, where string) {
	f := d.fields(v, where, "state")
	if got := d.str(f.at("state"), where+".state"); got != "unknown" {
		d.fail("%s must be unknown", where)
	}
}

func (d *receiptDecoder) identity(v Value, where string) Identity {
	if v.Kind != KindObject {
		d.fail("%s is not an object", where)
		return Identity{}
	}
	if p, ok := v.Get("present"); ok && p.Kind == KindBool && !p.Bool {
		d.fields(v, where, "present")
		return Identity{}
	}
	f := d.fields(v, where, "present", "sha256", "length", "mode")
	if p := f.at("present"); p.Kind != KindBool || !p.Bool {
		d.fail("%s.present is not a boolean", where)
	}
	mode := d.uint(f.at("mode"), where+".mode")
	if mode > 0o777 {
		d.fail("%s.mode is not permission bits", where)
	}
	return Identity{Present: true, SHA256: d.str(f.at("sha256"), where+".sha256"),
		Length: d.uint(f.at("length"), where+".length"), Mode: uint32(mode)}
}

func (d *receiptDecoder) receipt(root Value) (Receipt, string) {
	env := d.fields(root, "envelope", "version", "validation_version", "kind", "feature", "object_format", "payload", "receipt_id")
	if d.err != nil {
		return Receipt{}, ""
	}
	if d.uint(env.at("version"), "version") != 1 || d.uint(env.at("validation_version"), "validation_version") != 1 {
		d.fail("unsupported version")
	}
	r := Receipt{
		Kind:         ReceiptKind(d.str(env.at("kind"), "kind")),
		Feature:      d.str(env.at("feature"), "feature"),
		ObjectFormat: d.str(env.at("object_format"), "object_format"),
	}
	switch r.Kind {
	case KindManualRecipeAcceptance, KindLegacyRecipeAdoption:
	case kindLegacyPatchAdoption, kindSameByteBindingCorrection:
		d.fail("patch kind %q is not supported in a recipe slot", r.Kind)
		return r, ""
	default:
		d.fail("kind %q is not a recipe receipt kind", r.Kind)
		return r, ""
	}
	p := d.fields(env.at("payload"), "payload", "subject", "patch", "base", "bindings", "proof", "unknowns")
	subject := d.fields(p.at("subject"), "subject", "recipe")
	r.Recipe = d.identity(d.fact(subject.at("recipe"), "subject.recipe", "derived"), "subject.recipe")
	d.unknownFact(d.fields(p.at("patch"), "patch", "at_authorship").at("at_authorship"), "patch.at_authorship")

	base := d.fields(p.at("base"), "base", "source", "assertion", "source_sha256", "commit")
	wantSource, _ := r.Kind.BaseSource()
	if got := d.str(d.fact(base.at("source"), "base.source", "derived"), "base.source"); got != wantSource {
		d.fail("base.source %q does not match kind %s", got, r.Kind)
	}
	r.Base = d.str(d.fact(base.at("assertion"), "base.assertion", "derived"), "base.assertion")
	if commit := d.str(d.fact(base.at("commit"), "base.commit", "validated"), "base.commit"); commit != r.Base {
		d.fail("base.commit differs from base.assertion")
	}
	gotDigest := d.str(d.fact(base.at("source_sha256"), "base.source_sha256", "derived"), "base.source_sha256")
	if want, err := BaseSourceDigest(wantSource, r.Feature, r.Base); err != nil || gotDigest != want {
		d.fail("base.source_sha256 does not match [source,feature,assertion]")
	}

	b := d.fields(p.at("bindings"), "bindings", "prior_provenance", "prerequisites")
	r.PriorProvenance = d.identity(d.fact(b.at("prior_provenance"), "bindings.prior_provenance", "validated"), "bindings.prior_provenance")
	r.Prerequisites = d.str(d.fact(b.at("prerequisites"), "bindings.prerequisites", "validated"), "bindings.prerequisites")

	proof := d.fields(p.at("proof"), "proof", "method", "operations")
	if m := d.str(d.fact(proof.at("method"), "proof.method", "derived"), "proof.method"); m != ProofMethod {
		d.fail("unknown proof method %q", m)
	}
	ops := proof.at("operations")
	if ops.Kind != KindArray {
		d.fail("proof.operations is not an array")
	}
	for i, row := range ops.Array {
		if d.err != nil {
			break
		}
		where := fmt.Sprintf("proof.operations[%d]", i)
		f := d.fields(row, where, "index", "gate", "execution")
		if d.uint(d.fact(f.at("index"), where+".index", "derived"), where+".index") != uint64(i+1) {
			d.fail("%s.index is not %d", where, i+1)
		}
		if d.str(d.fact(f.at("execution"), where+".execution", "validated"), where+".execution") != "compatible" {
			d.fail("%s.execution is not compatible", where)
		}
		gate := d.fact(f.at("gate"), where+".gate", "validated")
		var g GateResult
		if k, ok := gate.Get("kind"); ok && k.Kind == KindString && k.String == GateSHA256Match {
			gf := d.fields(gate, where+".gate", "kind", "sha256", "blob", "git_mode")
			g = GateResult{Kind: GateSHA256Match, SHA256: d.str(gf.at("sha256"), "sha256"), Blob: d.str(gf.at("blob"), "blob"), GitMode: d.str(gf.at("git_mode"), "git_mode")}
		} else {
			g.Kind = d.str(d.fields(gate, where+".gate", "kind").at("kind"), where+".gate.kind")
		}
		r.Proof = append(r.Proof, g)
	}
	u := d.fields(p.at("unknowns"), "unknowns", "original_generation_time", "original_author", "original_generation_base", "capture_event")
	for _, k := range []string{"original_generation_time", "original_author", "original_generation_base", "capture_event"} {
		d.unknownFact(u.at(k), "unknowns."+k)
	}
	return r, d.str(env.at("receipt_id"), "receipt_id")
}
