package recipereceipt

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"slices"
	"strconv"
	"unicode/utf8"
)

// KindSameByteBindingCorrection is the #29 receipt kind (ADR-024 A2).
// It is never valid in a recipe slot; DecodeReceipt keeps refusing it.
const KindSameByteBindingCorrection ReceiptKind = kindSameByteBindingCorrection

// CorrectionProofMethod is the correction proof literal (A3).
const CorrectionProofMethod = "same-byte-binding/v1"

// PatchIDAlgorithmStable is the patch-id algorithm literal (A3).
const PatchIDAlgorithmStable = "git-patch-id-stable"

// MaxCorrectionParents bounds proposed parent rows and old dependency
// rows. A correction with more outgoing edges refuses (limit-exceeded).
const MaxCorrectionParents = 256

// MaxCorrectionDependencyBytes bounds every free-form string a row
// carries (satisfied_by, generation IDs, upper.ref).
const MaxCorrectionStringBytes = 4096

// MaxStatementBytes is the prerequisite-statement cap (OL-D107 6).
const MaxStatementBytes = 64 << 10

// Correction value counts (objects, arrays and scalars once each, keys
// not counted), used to size MaxCorrectionJSONValues; a test encodes a
// maximal correction and checks it fits exactly.
const (
	correctionFixedValues     = 146
	correctionPerParentValues = 34 // proposed row (29) + parent evidence (5)
	correctionPerOldValues    = 8  // old dependency row
	correctionPerStatement    = 4
)

// MaxCorrectionJSONValues caps DecodeCorrection's strict parse: the
// value count of a correction at MaxCorrectionParents parents, old rows
// and statements. Recipe receipts keep MaxStrictJSONValues.
const MaxCorrectionJSONValues = correctionFixedValues +
	MaxCorrectionParents*(correctionPerParentValues+correctionPerOldValues+correctionPerStatement)

// Correction check names, in their fixed proof order, and their
// admitted results. A receipt records only successful proofs.
var correctionChecks = []struct {
	name    string
	results []string
}{
	{"landing-trailers", []string{"match"}},
	{"landing-single-parent", []string{"pass"}},
	{"landing-patch-id", []string{"match"}},
	{"patch-forward-at-parent", []string{"applies"}},
	{"patch-reverse-at-landing", []string{"applies"}},
	{"recipe-gates-at-parent", []string{"hold", "not-applicable"}},
	{"recipe-postimage-at-landing", []string{"match", "not-applicable"}},
}

// CorrectionCheckNames returns the fixed ordered check names.
func CorrectionCheckNames() []string {
	out := make([]string, len(correctionChecks))
	for i, c := range correctionChecks {
		out[i] = c.name
	}
	return out
}

// CorrectionUpper is the manifest entry's upper assertion, retained.
type CorrectionUpper struct {
	Kind, Ref, Commit string
}

// CorrectionDependency is one old dependency row, copied verbatim from
// the selected manifest entry.
type CorrectionDependency struct {
	Slug, Kind, SatisfiedBy, SatisfiedPatchID string
	ParentGeneration                          uint64
	ParentPatchSHA256, ParentRecipeSHA256     string
}

// CorrectionLanding is a landing commit and its single parent.
type CorrectionLanding struct {
	Commit, Parent string
}

// CorrectionParent is one complete proposed parent row (A3): the live
// edge plus the parent's independently proved current evidence.
type CorrectionParent struct {
	Slug, Kind, SatisfiedBy, SatisfiedPatchID string
	Generation                                uint64
	GenerationID                              string
	Manifest                                  Identity
	Entry                                     Digest
	Patch                                     Identity
	Recipe                                    Identity
	Landing                                   CorrectionLanding
	BlobSetSHA256                             string
	// Receipt is a parent correction receipt's full ir_ ID, or "".
	Receipt string
}

// CorrectionStatement binds one reviewed prerequisite statement.
type CorrectionStatement struct {
	Parent string
	Digest Digest
}

// CorrectionTrailers is the landing's attestation trailer tuple.
type CorrectionTrailers struct {
	Feature, PatchSHA256, RecipeSHA256, BaseCommit string
}

// CorrectionCheck is one ordered named proof check.
type CorrectionCheck struct {
	Name, Result string
}

// CorrectionBaselines are the per-member historical baseline commits.
// The recipe baselines are "" when no recipe is proposed.
type CorrectionBaselines struct {
	PatchForward, PatchReverse, RecipeGates, RecipePostimage string
}

// Correction is a same-byte-binding-correction receipt (ADR-024 A3).
type Correction struct {
	Feature      string
	ObjectFormat string

	// subject
	Manifest               Identity
	Entry                  Digest
	Generation             uint64
	GenerationID           string
	RecomputedGenerationID string

	// patch
	Patch         Identity
	PatchID       string
	EffectsSHA256 string

	// base
	BaseCommit string
	Upper      CorrectionUpper

	// bindings
	OldRecipeSHA256 string
	OldDependencies []CorrectionDependency
	Recipe          Identity
	Parents         []CorrectionParent
	DependsOnSHA256 string
	Statements      []CorrectionStatement
	InputsSHA256    string

	// proof
	Landing       CorrectionLanding
	Trailers      CorrectionTrailers
	BlobSetSHA256 string
	Baselines     CorrectionBaselines
	Checks        []CorrectionCheck
}

// GenerationIDMatch is the subject's recorded match/mismatch result.
func (c Correction) GenerationIDMatch() bool { return c.GenerationID == c.RecomputedGenerationID }

// CorrectionSlotPath derives the feature-relative final slot from a
// validated generation (positive decimal, no leading zero).
func CorrectionSlotPath(generation uint64) (string, error) {
	if generation == 0 {
		return "", refuse(CodeBindingMalformed, "correction generation must be positive")
	}
	return "artifacts/identity-receipts/" + kindSameByteBindingCorrection + "/" + strconv.FormatUint(generation, 10) + ".json", nil
}

func boundedString(s string) bool {
	return len(s) <= MaxCorrectionStringBytes && utf8.ValidString(s)
}

func generationIDSpelling(s string) bool {
	return len(s) == 15 && s[:3] == "pg_" && isLowerHex(s[3:], 12)
}

func receiptIDSpelling(s string) bool {
	return len(s) == 67 && s[:3] == "ir_" && isLowerHex(s[3:], 64)
}

func validDependencyKind(k string) bool {
	return k == "hard" || k == "soft" || k == "supersedes"
}

func validUpperKind(k string) bool {
	switch k {
	case "working-tree", "index", "commit", "range", "reconcile-result":
		return true
	}
	return false
}

// validate checks every field against A3 field truth.
func (c Correction) validate() error {
	bad := func(format string, args ...any) error { return refuse(CodeBindingMalformed, format, args...) }
	if _, err := CanonicalSlug(c.Feature); err != nil {
		return bad("feature %q is not a canonical slug", c.Feature)
	}
	oid, ok := oidHexLen(c.ObjectFormat)
	if !ok {
		return bad("unknown object_format %q", c.ObjectFormat)
	}
	full := func(s string) bool { return isLowerHex(s, oid) }
	sha := func(s string) bool { return isLowerHex(s, 64) }

	if !c.Manifest.Present {
		return bad("subject.manifest must be present")
	}
	if err := validateIdentity(c.Manifest, MaxFileBytes); err != nil {
		return bad("subject.manifest: %v", err)
	}
	if !sha(c.Entry.SHA256) || c.Entry.Length < 2 || c.Entry.Length > c.Manifest.Length {
		return bad("subject.entry is not a raw span identity within the manifest")
	}
	if c.Generation == 0 {
		return bad("subject.generation must be positive")
	}
	if c.GenerationID == "" || !boundedString(c.GenerationID) {
		return bad("subject.generation_id is empty or unbounded")
	}
	if !generationIDSpelling(c.RecomputedGenerationID) {
		return bad("subject.recomputed_generation_id is not pg_ and 12 lowercase hex")
	}

	if !c.Patch.Present || c.Patch.Length == 0 {
		return bad("patch.canonical must be present and nonempty")
	}
	if err := validateIdentity(c.Patch, MaxFileBytes); err != nil {
		return bad("patch.canonical: %v", err)
	}
	if !full(c.PatchID) {
		return bad("patch.patch_id is not a full %s patch-id", c.ObjectFormat)
	}
	if !sha(c.EffectsSHA256) {
		return bad("patch.effects_sha256 is not 64 lowercase hex")
	}

	if !full(c.BaseCommit) {
		return bad("base.base_commit is not a full %s object ID", c.ObjectFormat)
	}
	if !validUpperKind(c.Upper.Kind) || !boundedString(c.Upper.Ref) || (c.Upper.Commit != "" && !full(c.Upper.Commit)) {
		return bad("base.upper is not a recognized full assertion")
	}

	if c.OldRecipeSHA256 != "" && !sha(c.OldRecipeSHA256) {
		return bad("bindings.old_recipe_sha256 is neither empty nor 64 lowercase hex")
	}
	if len(c.OldDependencies) > MaxCorrectionParents || len(c.Parents) > MaxCorrectionParents || len(c.Statements) > MaxCorrectionParents {
		return refuse(CodeLimitExceeded, "more than %d dependency rows", MaxCorrectionParents)
	}
	for i, d := range c.OldDependencies {
		for _, s := range []string{d.Slug, d.Kind, d.SatisfiedBy, d.SatisfiedPatchID, d.ParentPatchSHA256, d.ParentRecipeSHA256} {
			if !boundedString(s) {
				return bad("bindings.old_dependencies[%d] has an unbounded field", i)
			}
		}
	}
	if err := validateIdentity(c.Recipe, MaxRecipeBytes); err != nil {
		return bad("bindings.recipe: %v", err)
	}
	if c.Recipe.Present && c.Recipe.Length == 0 {
		return bad("bindings.recipe is present but empty")
	}
	for i, p := range c.Parents {
		where := fmt.Sprintf("bindings.parents[%d]", i)
		if _, err := CanonicalSlug(p.Slug); err != nil || p.Slug == c.Feature {
			return bad("%s.slug %q is not another canonical feature", where, p.Slug)
		}
		if i > 0 && c.Parents[i-1].Slug >= p.Slug {
			return bad("bindings.parents are not sorted unique by slug")
		}
		if !validDependencyKind(p.Kind) || !boundedString(p.SatisfiedBy) || (p.SatisfiedPatchID != "" && !full(p.SatisfiedPatchID)) {
			return bad("%s has an invalid edge", where)
		}
		if p.Generation == 0 || p.GenerationID == "" || !boundedString(p.GenerationID) {
			return bad("%s has no current generation", where)
		}
		if !p.Manifest.Present || validateIdentity(p.Manifest, MaxFileBytes) != nil {
			return bad("%s.manifest is not a present identity", where)
		}
		if !sha(p.Entry.SHA256) || p.Entry.Length < 2 || p.Entry.Length > p.Manifest.Length {
			return bad("%s.entry is not a raw span identity", where)
		}
		if !p.Patch.Present || p.Patch.Length == 0 || validateIdentity(p.Patch, MaxFileBytes) != nil {
			return bad("%s.patch is not a present nonempty identity", where)
		}
		if validateIdentity(p.Recipe, MaxRecipeBytes) != nil || (p.Recipe.Present && p.Recipe.Length == 0) {
			return bad("%s.recipe is not an identity", where)
		}
		if !full(p.Landing.Commit) || !full(p.Landing.Parent) || !sha(p.BlobSetSHA256) {
			return bad("%s has no full landing evidence", where)
		}
		if p.Receipt != "" && !receiptIDSpelling(p.Receipt) {
			return bad("%s.receipt is not a full ir_ ID", where)
		}
	}
	if !sha(c.DependsOnSHA256) || !sha(c.InputsSHA256) {
		return bad("bindings digests are not 64 lowercase hex")
	}
	for i, s := range c.Statements {
		if i > 0 && c.Statements[i-1].Parent >= s.Parent {
			return bad("bindings.prerequisite_statements are not sorted unique by parent")
		}
		if !slices.ContainsFunc(c.Parents, func(p CorrectionParent) bool { return p.Slug == s.Parent }) {
			return bad("statement for %q names no proposed parent", s.Parent)
		}
		if !sha(s.Digest.SHA256) || s.Digest.Length == 0 || s.Digest.Length > MaxStatementBytes {
			return bad("statement for %q is not a nonempty bounded identity", s.Parent)
		}
	}

	if !full(c.Landing.Commit) || !full(c.Landing.Parent) {
		return bad("proof.landing is not two full object IDs")
	}
	wantRecipe := "none"
	if c.Recipe.Present {
		wantRecipe = c.Recipe.SHA256
	}
	if c.Trailers != (CorrectionTrailers{Feature: c.Feature, PatchSHA256: c.Patch.SHA256, RecipeSHA256: wantRecipe, BaseCommit: c.BaseCommit}) {
		return bad("proof.landing.trailers disagree with the bound feature, patch, recipe and base")
	}
	if !sha(c.BlobSetSHA256) {
		return bad("proof.blob_set_sha256 is not 64 lowercase hex")
	}
	recipeBase := c.Baselines.RecipeGates
	if c.Baselines.PatchForward != c.Landing.Parent || c.Baselines.PatchReverse != c.Landing.Commit {
		return bad("proof.baselines disagree with the landing")
	}
	if c.Recipe.Present != (recipeBase != "") || recipeBase != "" && (recipeBase != c.Landing.Parent || c.Baselines.RecipePostimage != c.Landing.Commit) ||
		recipeBase == "" && c.Baselines.RecipePostimage != "" {
		return bad("proof.baselines recipe members disagree with the proposed recipe")
	}
	if len(c.Checks) != len(correctionChecks) {
		return bad("proof.checks is not the fixed check list")
	}
	for i, ch := range c.Checks {
		want := correctionChecks[i]
		if ch.Name != want.name || !slices.Contains(want.results, ch.Result) {
			return bad("proof.checks[%d] is not %s with an admitted result", i, want.name)
		}
		if len(want.results) > 1 && (ch.Result == "not-applicable") == c.Recipe.Present {
			return bad("proof.checks[%d] applicability disagrees with the proposed recipe", i)
		}
	}
	return nil
}

func digestValue(d Digest) Value {
	return Obj(M("sha256", Str(d.SHA256)), M("length", Uint(d.Length)))
}

func (c Correction) envelope() (Value, error) {
	if err := c.validate(); err != nil {
		return Value{}, err
	}
	old := make([]Value, len(c.OldDependencies))
	for i, d := range c.OldDependencies {
		old[i] = Obj(M("slug", Str(d.Slug)), M("kind", Str(d.Kind)), M("satisfied_by", Str(d.SatisfiedBy)),
			M("satisfied_patch_id", Str(d.SatisfiedPatchID)), M("parent_generation", Uint(d.ParentGeneration)),
			M("parent_patch_sha256", Str(d.ParentPatchSHA256)), M("parent_recipe_sha256", Str(d.ParentRecipeSHA256)))
	}
	parents := make([]Value, len(c.Parents))
	evidence := make([]Value, len(c.Parents))
	for i, p := range c.Parents {
		parents[i] = Obj(M("slug", Str(p.Slug)), M("kind", Str(p.Kind)), M("satisfied_by", Str(p.SatisfiedBy)),
			M("satisfied_patch_id", Str(p.SatisfiedPatchID)), M("generation", Uint(p.Generation)),
			M("generation_id", Str(p.GenerationID)), M("manifest", identityValue(p.Manifest)),
			M("entry", digestValue(p.Entry)), M("patch", identityValue(p.Patch)), M("recipe", identityValue(p.Recipe)),
			M("landing", Obj(M("commit", Str(p.Landing.Commit)), M("parent", Str(p.Landing.Parent)))),
			M("receipt", Str(p.Receipt)))
		evidence[i] = Obj(M("slug", Str(p.Slug)), M("method", Str(CorrectionProofMethod)),
			M("commit", Str(p.Landing.Commit)), M("blob_set_sha256", Str(p.BlobSetSHA256)))
	}
	statements := make([]Value, len(c.Statements))
	for i, s := range c.Statements {
		statements[i] = Obj(M("parent", Str(s.Parent)), M("sha256", Str(s.Digest.SHA256)), M("length", Uint(s.Digest.Length)))
	}
	checks := make([]Value, len(c.Checks))
	for i, ch := range c.Checks {
		checks[i] = Obj(M("name", Str(ch.Name)), M("result", Str(ch.Result)))
	}
	payload := Obj(
		M("subject", Obj(
			M("manifest", derived(identityValue(c.Manifest))),
			M("entry", derived(digestValue(c.Entry))),
			M("generation", derived(Uint(c.Generation))),
			M("generation_id", derived(Str(c.GenerationID))),
			M("recomputed_generation_id", derived(Str(c.RecomputedGenerationID))),
			M("generation_id_match", derived(BoolValue(c.GenerationIDMatch()))),
		)),
		M("patch", Obj(
			M("canonical", derived(identityValue(c.Patch))),
			M("patch_id", derived(Obj(M("algorithm", Str(PatchIDAlgorithmStable)), M("value", Str(c.PatchID))))),
			M("effects_sha256", derived(Str(c.EffectsSHA256))),
			M("subject_equal", validated(BoolValue(true))),
		)),
		M("base", Obj(
			M("base_commit", derived(Str(c.BaseCommit))),
			M("upper", derived(Obj(M("kind", Str(c.Upper.Kind)), M("ref", Str(c.Upper.Ref)), M("commit", Str(c.Upper.Commit))))),
		)),
		M("bindings", Obj(
			M("old_recipe_sha256", derived(Str(c.OldRecipeSHA256))),
			M("old_dependencies", derived(Arr(old...))),
			M("recipe", validated(identityValue(c.Recipe))),
			M("parents", validated(Arr(parents...))),
			M("depends_on_sha256", derived(Str(c.DependsOnSHA256))),
			M("prerequisite_statements", validated(Arr(statements...))),
			M("inputs_sha256", derived(Str(c.InputsSHA256))),
		)),
		M("proof", Obj(
			M("method", derived(Str(CorrectionProofMethod))),
			M("landing", validated(Obj(
				M("commit", Str(c.Landing.Commit)), M("parent", Str(c.Landing.Parent)),
				M("trailers", Obj(M("feature", Str(c.Trailers.Feature)), M("patch_sha256", Str(c.Trailers.PatchSHA256)),
					M("recipe_sha256", Str(c.Trailers.RecipeSHA256)), M("base_commit", Str(c.Trailers.BaseCommit)))),
			))),
			M("blob_set_sha256", validated(Str(c.BlobSetSHA256))),
			M("baselines", validated(Obj(M("patch_forward", Str(c.Baselines.PatchForward)), M("patch_reverse", Str(c.Baselines.PatchReverse)),
				M("recipe_gates", Str(c.Baselines.RecipeGates)), M("recipe_postimage", Str(c.Baselines.RecipePostimage))))),
			M("checks", validated(Arr(checks...))),
			M("parent_evidence", validated(Arr(evidence...))),
		)),
		M("unknowns", Obj(
			M("original_capture_time", unknown()),
			M("original_author", unknown()),
			M("original_capture_selectors", unknown()),
		)),
	)
	return Obj(
		M("version", Uint(1)),
		M("validation_version", Uint(1)),
		M("kind", Str(kindSameByteBindingCorrection)),
		M("feature", Str(c.Feature)),
		M("object_format", Str(c.ObjectFormat)),
		M("payload", payload),
	), nil
}

// Encode returns the receipt ID and the exact file bytes: the canonical
// complete envelope plus one LF.
func (c Correction) Encode() (string, []byte, error) {
	env, err := c.envelope()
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
		return "", nil, refuse(CodeLimitExceeded, "correction exceeds %d bytes", MaxReceiptFileBytes)
	}
	return id, append(full, '\n'), nil
}

// parseStrictCapped is ParseStrict with a caller-sized value cap.
func parseStrictCapped(data []byte, maxValues int) (Value, error) {
	if !utf8.Valid(data) {
		return Value{}, fmt.Errorf("%w: invalid UTF-8", errJSON)
	}
	p := &parser{data: data, maxValues: maxValues, record: true}
	p.sizes = make([]int32, 0, min(maxValues, len(data)/2+1))
	p.skipWS()
	if err := p.skip(0); err != nil {
		return Value{}, err
	}
	if err := p.end(); err != nil {
		return Value{}, err
	}
	p.pos, p.record = 0, false
	p.skipWS()
	v, err := p.value(0)
	if err != nil {
		return Value{}, err
	}
	return v, p.end()
}

// DecodeCorrection strictly decodes correction file bytes: closed key
// sets at every level, typed values, fixed state tags, then the
// recomputed ID and canonical bytes plus exactly one LF.
func DecodeCorrection(file []byte) (Correction, string, error) {
	bad := func(format string, args ...any) error { return refuse(CodeBindingMalformed, format, args...) }
	if len(file) > MaxReceiptFileBytes {
		return Correction{}, "", refuse(CodeLimitExceeded, "receipt is %d bytes, cap %d", len(file), MaxReceiptFileBytes)
	}
	if len(file) == 0 || file[len(file)-1] != '\n' {
		return Correction{}, "", bad("receipt must end in exactly one LF")
	}
	root, err := parseStrictCapped(file[:len(file)-1], MaxCorrectionJSONValues)
	if err != nil {
		return Correction{}, "", &Refusal{Code: CodeBindingMalformed, Exit: ExitPolicy, Err: err}
	}
	d := &correctionDecoder{}
	c, claimed := d.correction(root)
	if d.err != nil {
		return Correction{}, "", bad("%v", d.err)
	}
	id, canon, err := c.Encode()
	if err != nil {
		return Correction{}, "", err
	}
	if claimed != id {
		return Correction{}, "", bad("receipt_id %q does not match recomputed %q", claimed, id)
	}
	if !bytes.Equal(canon, file) {
		return Correction{}, "", bad("receipt bytes are not the canonical encoding")
	}
	return c, id, nil
}

// DecodeCorrectionAt decodes a correction read from slug's slot for
// generation and requires the owner and generation to match the slot.
func DecodeCorrectionAt(slug string, generation uint64, file []byte) (Correction, string, error) {
	if _, err := CorrectionSlotPath(generation); err != nil {
		return Correction{}, "", err
	}
	c, id, err := DecodeCorrection(file)
	if err != nil {
		return Correction{}, "", err
	}
	if c.Feature != slug {
		return Correction{}, "", refuse(CodeBindingMalformed, "receipt feature %q is not %q", c.Feature, slug)
	}
	if c.Generation != generation {
		return Correction{}, "", refuse(CodeBindingMalformed, "receipt generation %d is not slot %d", c.Generation, generation)
	}
	return c, id, nil
}

// CompareCorrectionSlot is CompareSlot for the correction kind: both
// images bounded first; the proposal must decode; equal bytes are the
// same receipt; a readable image claiming the proposed ID with other
// bytes, or any other valid correction, is binding-conflict; anything
// else is the existing image's own decode refusal.
func CompareCorrectionSlot(existing, proposed []byte) error {
	for _, b := range [][]byte{existing, proposed} {
		if len(b) > MaxReceiptFileBytes {
			return refuse(CodeLimitExceeded, "receipt image is %d bytes, cap %d", len(b), MaxReceiptFileBytes)
		}
	}
	_, proposedID, err := DecodeCorrection(proposed)
	if err != nil {
		return err
	}
	if bytes.Equal(existing, proposed) {
		return nil
	}
	if claimsReceiptID(existing, proposedID) {
		return refuse(CodeBindingConflict, "same receipt ID %s with different bytes", proposedID)
	}
	_, id, err := DecodeCorrection(existing)
	if err != nil {
		return err
	}
	return refuse(CodeBindingConflict, "slot holds receipt %s, proposed %s", id, proposedID)
}

// CompareCorrectionSlotAt is CompareCorrectionSlot for slug's slot for
// generation. Equal bytes are the same receipt; an image claiming the
// proposed ID with other bytes is binding-conflict; any other image must
// first decode as a correction owned by that slot (DecodeCorrectionAt),
// so a valid receipt at the wrong location or owner is that decode
// refusal, never a competing receipt. Only a valid other correction for
// this slot is binding-conflict.
func CompareCorrectionSlotAt(slug string, generation uint64, existing, proposed []byte) error {
	for _, b := range [][]byte{existing, proposed} {
		if len(b) > MaxReceiptFileBytes {
			return refuse(CodeLimitExceeded, "receipt image is %d bytes, cap %d", len(b), MaxReceiptFileBytes)
		}
	}
	_, proposedID, err := DecodeCorrectionAt(slug, generation, proposed)
	if err != nil {
		return err
	}
	if bytes.Equal(existing, proposed) {
		return nil
	}
	if claimsReceiptID(existing, proposedID) {
		return refuse(CodeBindingConflict, "same receipt ID %s with different bytes", proposedID)
	}
	_, id, err := DecodeCorrectionAt(slug, generation, existing)
	if err != nil {
		return err
	}
	return refuse(CodeBindingConflict, "slot holds receipt %s, proposed %s", id, proposedID)
}

// DigestCanonical is the lowercase hex SHA-256 over a domain, one NUL
// and v's canonical bytes (no LF).
func DigestCanonical(domain string, v Value) (string, error) {
	b, err := Canonical(v)
	if err != nil {
		return "", err
	}
	h := sha256.New()
	h.Write([]byte(domain))
	h.Write([]byte{0})
	h.Write(b)
	return hex.EncodeToString(h.Sum(nil)), nil
}

type correctionDecoder struct{ receiptDecoder }

// object requires v to be an object with exactly keys and returns the
// members by key; any key count.
func (d *correctionDecoder) object(v Value, where string, keys ...string) []Value {
	out := make([]Value, len(keys))
	if d.err != nil {
		return out
	}
	if v.Kind != KindObject {
		d.fail("%s is not an object", where)
		return out
	}
	seen := make([]bool, len(keys))
	for _, m := range v.Members {
		k := slices.Index(keys, m.Key)
		if k < 0 {
			d.fail("%s has unknown key %q", where, m.Key)
			return out
		}
		out[k], seen[k] = m.Value, true
	}
	for i, k := range keys {
		if !seen[i] {
			d.fail("%s is missing %q", where, k)
		}
	}
	return out
}

func (d *correctionDecoder) array(v Value, where string) []Value {
	if d.err == nil && v.Kind != KindArray {
		d.fail("%s is not an array", where)
	}
	return v.Array
}

func (d *correctionDecoder) boolean(v Value, where string) bool {
	if d.err == nil && v.Kind != KindBool {
		d.fail("%s is not a boolean", where)
	}
	return v.Bool
}

func (d *correctionDecoder) digest(v Value, where string) Digest {
	f := d.object(v, where, "sha256", "length")
	return Digest{SHA256: d.str(f[0], where+".sha256"), Length: d.uint(f[1], where+".length")}
}

func (d *correctionDecoder) ident(v Value, where string) Identity {
	if d.err != nil {
		return Identity{}
	}
	return d.identity(v, where)
}

func (d *correctionDecoder) correction(root Value) (Correction, string) {
	var c Correction
	env := d.object(root, "envelope", "version", "validation_version", "kind", "feature", "object_format", "payload", "receipt_id")
	if d.err != nil {
		return c, ""
	}
	if d.uint(env[0], "version") != 1 || d.uint(env[1], "validation_version") != 1 {
		d.fail("unsupported version")
	}
	if k := d.str(env[2], "kind"); d.err == nil && k != kindSameByteBindingCorrection {
		d.fail("kind %q is not %s", k, kindSameByteBindingCorrection)
	}
	c.Feature = d.str(env[3], "feature")
	c.ObjectFormat = d.str(env[4], "object_format")
	p := d.object(env[5], "payload", "subject", "patch", "base", "bindings", "proof", "unknowns")

	s := d.object(p[0], "subject", "manifest", "entry", "generation", "generation_id", "recomputed_generation_id", "generation_id_match")
	c.Manifest = d.ident(d.fact(s[0], "subject.manifest", "derived"), "subject.manifest")
	c.Entry = d.digest(d.fact(s[1], "subject.entry", "derived"), "subject.entry")
	c.Generation = d.uint(d.fact(s[2], "subject.generation", "derived"), "subject.generation")
	c.GenerationID = d.str(d.fact(s[3], "subject.generation_id", "derived"), "subject.generation_id")
	c.RecomputedGenerationID = d.str(d.fact(s[4], "subject.recomputed_generation_id", "derived"), "subject.recomputed_generation_id")
	if m := d.boolean(d.fact(s[5], "subject.generation_id_match", "derived"), "subject.generation_id_match"); d.err == nil && m != c.GenerationIDMatch() {
		d.fail("subject.generation_id_match disagrees with the recorded IDs")
	}

	pt := d.object(p[1], "patch", "canonical", "patch_id", "effects_sha256", "subject_equal")
	c.Patch = d.ident(d.fact(pt[0], "patch.canonical", "derived"), "patch.canonical")
	pid := d.object(d.fact(pt[1], "patch.patch_id", "derived"), "patch.patch_id", "algorithm", "value")
	if a := d.str(pid[0], "patch.patch_id.algorithm"); d.err == nil && a != PatchIDAlgorithmStable {
		d.fail("unknown patch-id algorithm %q", a)
	}
	c.PatchID = d.str(pid[1], "patch.patch_id.value")
	c.EffectsSHA256 = d.str(d.fact(pt[2], "patch.effects_sha256", "derived"), "patch.effects_sha256")
	if eq := d.boolean(d.fact(pt[3], "patch.subject_equal", "validated"), "patch.subject_equal"); d.err == nil && !eq {
		d.fail("patch.subject_equal must be true")
	}

	b := d.object(p[2], "base", "base_commit", "upper")
	c.BaseCommit = d.str(d.fact(b[0], "base.base_commit", "derived"), "base.base_commit")
	up := d.object(d.fact(b[1], "base.upper", "derived"), "base.upper", "kind", "ref", "commit")
	c.Upper = CorrectionUpper{Kind: d.str(up[0], "base.upper.kind"), Ref: d.str(up[1], "base.upper.ref"), Commit: d.str(up[2], "base.upper.commit")}

	bi := d.object(p[3], "bindings", "old_recipe_sha256", "old_dependencies", "recipe", "parents", "depends_on_sha256", "prerequisite_statements", "inputs_sha256")
	c.OldRecipeSHA256 = d.str(d.fact(bi[0], "bindings.old_recipe_sha256", "derived"), "bindings.old_recipe_sha256")
	for i, row := range d.array(d.fact(bi[1], "bindings.old_dependencies", "derived"), "bindings.old_dependencies") {
		w := fmt.Sprintf("bindings.old_dependencies[%d]", i)
		f := d.object(row, w, "slug", "kind", "satisfied_by", "satisfied_patch_id", "parent_generation", "parent_patch_sha256", "parent_recipe_sha256")
		c.OldDependencies = append(c.OldDependencies, CorrectionDependency{
			Slug: d.str(f[0], w+".slug"), Kind: d.str(f[1], w+".kind"), SatisfiedBy: d.str(f[2], w+".satisfied_by"),
			SatisfiedPatchID: d.str(f[3], w+".satisfied_patch_id"), ParentGeneration: d.uint(f[4], w+".parent_generation"),
			ParentPatchSHA256: d.str(f[5], w+".parent_patch_sha256"), ParentRecipeSHA256: d.str(f[6], w+".parent_recipe_sha256"),
		})
	}
	c.Recipe = d.ident(d.fact(bi[2], "bindings.recipe", "validated"), "bindings.recipe")
	for i, row := range d.array(d.fact(bi[3], "bindings.parents", "validated"), "bindings.parents") {
		w := fmt.Sprintf("bindings.parents[%d]", i)
		f := d.object(row, w, "slug", "kind", "satisfied_by", "satisfied_patch_id", "generation", "generation_id", "manifest", "entry", "patch", "recipe", "landing", "receipt")
		l := d.object(f[10], w+".landing", "commit", "parent")
		c.Parents = append(c.Parents, CorrectionParent{
			Slug: d.str(f[0], w+".slug"), Kind: d.str(f[1], w+".kind"), SatisfiedBy: d.str(f[2], w+".satisfied_by"),
			SatisfiedPatchID: d.str(f[3], w+".satisfied_patch_id"), Generation: d.uint(f[4], w+".generation"),
			GenerationID: d.str(f[5], w+".generation_id"), Manifest: d.ident(f[6], w+".manifest"),
			Entry: d.digest(f[7], w+".entry"), Patch: d.ident(f[8], w+".patch"), Recipe: d.ident(f[9], w+".recipe"),
			Landing: CorrectionLanding{Commit: d.str(l[0], w+".landing.commit"), Parent: d.str(l[1], w+".landing.parent")},
			Receipt: d.str(f[11], w+".receipt"),
		})
	}
	c.DependsOnSHA256 = d.str(d.fact(bi[4], "bindings.depends_on_sha256", "derived"), "bindings.depends_on_sha256")
	for i, row := range d.array(d.fact(bi[5], "bindings.prerequisite_statements", "validated"), "bindings.prerequisite_statements") {
		w := fmt.Sprintf("bindings.prerequisite_statements[%d]", i)
		f := d.object(row, w, "parent", "sha256", "length")
		c.Statements = append(c.Statements, CorrectionStatement{Parent: d.str(f[0], w+".parent"),
			Digest: Digest{SHA256: d.str(f[1], w+".sha256"), Length: d.uint(f[2], w+".length")}})
	}
	c.InputsSHA256 = d.str(d.fact(bi[6], "bindings.inputs_sha256", "derived"), "bindings.inputs_sha256")

	pr := d.object(p[4], "proof", "method", "landing", "blob_set_sha256", "baselines", "checks", "parent_evidence")
	if m := d.str(d.fact(pr[0], "proof.method", "derived"), "proof.method"); d.err == nil && m != CorrectionProofMethod {
		d.fail("unknown proof method %q", m)
	}
	l := d.object(d.fact(pr[1], "proof.landing", "validated"), "proof.landing", "commit", "parent", "trailers")
	c.Landing = CorrectionLanding{Commit: d.str(l[0], "proof.landing.commit"), Parent: d.str(l[1], "proof.landing.parent")}
	t := d.object(l[2], "proof.landing.trailers", "feature", "patch_sha256", "recipe_sha256", "base_commit")
	c.Trailers = CorrectionTrailers{Feature: d.str(t[0], "trailers.feature"), PatchSHA256: d.str(t[1], "trailers.patch_sha256"),
		RecipeSHA256: d.str(t[2], "trailers.recipe_sha256"), BaseCommit: d.str(t[3], "trailers.base_commit")}
	c.BlobSetSHA256 = d.str(d.fact(pr[2], "proof.blob_set_sha256", "validated"), "proof.blob_set_sha256")
	bl := d.object(d.fact(pr[3], "proof.baselines", "validated"), "proof.baselines", "patch_forward", "patch_reverse", "recipe_gates", "recipe_postimage")
	c.Baselines = CorrectionBaselines{PatchForward: d.str(bl[0], "baselines.patch_forward"), PatchReverse: d.str(bl[1], "baselines.patch_reverse"),
		RecipeGates: d.str(bl[2], "baselines.recipe_gates"), RecipePostimage: d.str(bl[3], "baselines.recipe_postimage")}
	for i, row := range d.array(d.fact(pr[4], "proof.checks", "validated"), "proof.checks") {
		w := fmt.Sprintf("proof.checks[%d]", i)
		f := d.object(row, w, "name", "result")
		c.Checks = append(c.Checks, CorrectionCheck{Name: d.str(f[0], w+".name"), Result: d.str(f[1], w+".result")})
	}
	ev := d.array(d.fact(pr[5], "proof.parent_evidence", "validated"), "proof.parent_evidence")
	if d.err == nil && len(ev) != len(c.Parents) {
		d.fail("proof.parent_evidence does not have one row per parent")
	}
	for i, row := range ev {
		if d.err != nil {
			break
		}
		w := fmt.Sprintf("proof.parent_evidence[%d]", i)
		f := d.object(row, w, "slug", "method", "commit", "blob_set_sha256")
		if d.str(f[0], w+".slug") != c.Parents[i].Slug || d.str(f[1], w+".method") != CorrectionProofMethod ||
			d.str(f[2], w+".commit") != c.Parents[i].Landing.Commit {
			d.fail("%s does not reference parent row %d", w, i)
		}
		c.Parents[i].BlobSetSHA256 = d.str(f[3], w+".blob_set_sha256")
	}

	u := d.object(p[5], "unknowns", "original_capture_time", "original_author", "original_capture_selectors")
	for i, k := range []string{"original_capture_time", "original_author", "original_capture_selectors"} {
		if d.err == nil {
			d.unknownFact(u[i], "unknowns."+k)
		}
	}
	return c, d.str(env[6], "receipt_id")
}

// Plan IDs (OL-D107 decision 5): bc_<64 lowercase hex>.<ir_ID>. The hex
// is a domain-separated SHA-256 over the canonical reviewed local plan.
const correctionPlanDomain = "tpatch.binding-correction-plan/v1"

// CorrectionPlanID derives the plan ID from the canonical plan value
// and the proposed receipt's ID.
func CorrectionPlanID(plan Value, receiptID string) (string, error) {
	if !receiptIDSpelling(receiptID) {
		return "", refuse(CodeBindingMalformed, "receipt ID %q is not a full ir_ ID", receiptID)
	}
	h, err := DigestCanonical(correctionPlanDomain, plan)
	if err != nil {
		return "", err
	}
	return "bc_" + h + "." + receiptID, nil
}

// ParseCorrectionPlanID splits a plan ID spelled exactly as
// CorrectionPlanID spells it.
func ParseCorrectionPlanID(s string) (planHex, receiptID string, err error) {
	if len(s) != 3+64+1+67 || s[:3] != "bc_" || s[67] != '.' || !isLowerHex(s[3:67], 64) || !receiptIDSpelling(s[68:]) {
		return "", "", refuse(CodeUsage, "plan ID is not bc_<64 lowercase hex>.ir_<64 lowercase hex>")
	}
	return s[3:67], s[68:], nil
}
