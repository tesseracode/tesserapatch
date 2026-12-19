package recipereceipt

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"sort"
	"strings"
	"unicode/utf8"
)

// A7.4 proposal limits.
const (
	MaxRecipeBytes      = 8 << 20
	MaxOperations       = 4096
	MaxFileBytes        = 8 << 20
	MaxTotalProofBytes  = 64 << 20
	MaxReceiptFileBytes = 1 << 20
	MaxSidecarBytes     = 1 << 20
)

// Released apply-recipe operation types (workflow.DecodeApplyRecipeStrict).
const (
	OpWriteFile       = "write-file"
	OpAppendFile      = "append-file"
	OpReplaceInFile   = "replace-in-file"
	OpEnsureDirectory = "ensure-directory"
)

const preimagePrefix = "sha256:"

// Operation is one strictly decoded recipe operation. Has* records key
// presence so omission stays distinct from an empty string.
type Operation struct {
	Type         string
	Path         string
	Content      string
	Search       string
	Replace      string
	CreatedBy    string
	PreimageHash *string // nil: omitted; "" : must be absent; else sha256:<hex>

	HasType, HasPath, HasContent, HasSearch, HasReplace, HasCreatedBy bool
}

// Recipe is a strictly decoded apply recipe with its raw identity.
type Recipe struct {
	Feature    string
	Operations []Operation
	SHA256     string // lowercase hex of the exact raw bytes
	Length     int
}

// ValidatedRecipe is a recipe that passed A7.2 steps 1–2 (ladder rows
// 1, 3a, 3b and 4) in order, with its prerequisite projection and the
// one shared proof/capture allowance its raw bytes were charged to. It
// can only be built by ValidateRecipe, and it is the only input
// ValidateBase accepts, so a consumer cannot skip or reorder rows.
type ValidatedRecipe struct {
	recipe     *Recipe
	projection PrerequisiteProjection
	budget     *Budget
}

// Recipe returns a copy of the decoded recipe.
func (v *ValidatedRecipe) Recipe() *Recipe {
	r := *v.recipe
	r.Operations = make([]Operation, len(v.recipe.Operations))
	for i, op := range v.recipe.Operations {
		if op.PreimageHash != nil {
			g := *op.PreimageHash
			op.PreimageHash = &g
		}
		r.Operations[i] = op
	}
	return &r
}

// Projection returns the canonical prerequisites projection (row 4).
func (v *ValidatedRecipe) Projection() PrerequisiteProjection {
	out := v.projection
	out.Rows = append([]Dependency{}, v.projection.Rows...)
	return out
}

// Budget returns the shared A7.4 total allowance, already charged with
// the captured recipe bytes and later with every Git object read and
// image produced by ValidateBase and Prove.
func (v *ValidatedRecipe) Budget() *Budget { return v.budget }

// ValidateRecipe is the ordered entry point for A7.2 steps 1–2: argv
// slug (row 1), recipe size and the shared allowance (row 3a), strict
// decode (row 3a), owner (row 3b) and operation validation (row 4).
// raw is the captured recipe image. budget is the one A7.4 total for
// this proof/capture (nil allocates a fresh one); ValidateRecipe
// charges len(raw) to it, so the caller must not charge the recipe
// again. Host capture of raw (row 2, the exact file and its absence)
// is slice 1b's.
//
// Ladder order: OpenRepo (row 2) → ValidateRecipe (rows 3a–4) →
// [slice 1b: binding, row 5] → ValidateBase (row 6) → Prove (row 7).
// Row 1 precedes all of them: slice 1b must reject a non-canonical slug
// (CanonicalSlug, the intent.CanonicalSlug grammar) before OpenRepo or
// any store read. The slug check here repeats it so that no recipe is
// ever validated under an unsafe slug.
func ValidateRecipe(raw []byte, slug string, pre Prerequisites, budget *Budget) (*ValidatedRecipe, error) {
	return validateRecipe(raw, slug, pre, budget, max(int64(MaxRecipeBytes), budget.fileLimit()))
}

// MaxPinnedRecipeBytes applies only to immutable release-pin recipe inputs.
const MaxPinnedRecipeBytes = 16 << 20

func ValidatePinnedRecipe(raw []byte, slug string, pre Prerequisites, budget *Budget) (*ValidatedRecipe, error) {
	return validateRecipe(raw, slug, pre, budget, MaxPinnedRecipeBytes)
}

func validateRecipe(raw []byte, slug string, pre Prerequisites, budget *Budget, limit int64) (*ValidatedRecipe, error) {
	if _, err := CanonicalSlug(slug); err != nil {
		return nil, refuse(CodeSlugInvalid, "%q is not a canonical slug", slug)
	}
	if int64(len(raw)) > limit {
		return nil, refuse(CodeLimitExceeded, "recipe is %d bytes, cap %d", len(raw), limit)
	}
	if budget == nil {
		budget = NewBudget()
	}
	if err := budget.Charge(int64(len(raw))); err != nil {
		return nil, err
	}
	r, err := decodeRecipeBody(raw)
	if err != nil {
		return nil, err
	}
	if err := r.CheckOwner(slug); err != nil {
		return nil, err
	}
	projection, err := r.ValidateOperations(pre)
	if err != nil {
		return nil, err
	}
	return &ValidatedRecipe{recipe: r, projection: projection, budget: budget}, nil
}

// DecodeRecipe implements A7.2 step 1's tokenization and shape check
// (ladder row 3a). It is a step of ValidateRecipe, exported for tests
// and diagnostics: it neither checks the slug or owner nor charges an
// allowance, and its result is not accepted by ValidateBase.
//
// Decoding is schema-directed (GH #19 N2): the recipe is tokenized once,
// in place, against the closed recipe schema. Only the known fields are
// materialized, each string allocated at its exact decoded length; an
// unknown key, a wrong-typed value or a non-object operation is
// validated as JSON (syntax, depth, strings, numbers) without building
// anything and recorded as the pending shape failure. So parse-time
// allocation is at most the input's own bytes plus one Operation per
// array item (at most MaxOperations), whatever the input's shape.
//
// Precedence follows ladder row 3a (limit-exceeded before
// recipe-invalid) and the released decoder: an input that is not JSON
// (invalid UTF-8, a syntax error, nesting deeper than 32, trailing
// data) or that repeats a known key fails at that byte; the
// MaxOperations+1st operations item is limit-exceeded at once, so a
// syntax error after it is not reported; otherwise the first shape
// failure in this order is reported: root not an object, the first
// unknown top-level key, feature missing, not a string or empty,
// operations missing, not an array or empty, then the first operation
// failure in stream order (not an object, unknown key, non-string
// value). Duplicate keys inside a skipped value or among unknown keys
// are not looked for; such a recipe is refused for its shape anyway.
func DecodeRecipe(raw []byte) (*Recipe, error) {
	if len(raw) > MaxRecipeBytes {
		return nil, refuse(CodeLimitExceeded, "recipe is %d bytes, cap %d", len(raw), MaxRecipeBytes)
	}
	return decodeRecipeBody(raw)
}

func decodeRecipeBody(raw []byte) (*Recipe, error) {
	if len(raw) == 0 {
		return nil, refuse(CodeRecipeInvalid, "recipe is empty")
	}
	if !utf8.Valid(raw) {
		return nil, &Refusal{Code: CodeRecipeInvalid, Exit: ExitPolicy, Err: fmt.Errorf("%w: invalid UTF-8", errJSON)}
	}
	d := &recipeDecoder{p: parser{data: raw}, r: &Recipe{}}
	if err := d.root(); err != nil {
		var refusal *Refusal
		if errors.As(err, &refusal) {
			return nil, refusal
		}
		return nil, &Refusal{Code: CodeRecipeInvalid, Exit: ExitPolicy, Err: err}
	}
	if d.pending != nil {
		return nil, d.pending
	}
	sum := sha256.Sum256(raw)
	d.r.SHA256, d.r.Length = hex.EncodeToString(sum[:]), len(raw)
	return d.r, nil
}

// Shape failure ranks: a lower rank replaces a pending failure of a
// higher one; within a rank the first in stream order stays.
const (
	rankRoot = iota + 1
	rankTopKey
	rankFeature
	rankOperations
	rankOperation
)

// recipeKeys are the closed recipe schema: top-level keys, then
// operation keys. A key's bit marks it seen in its object.
var (
	recipeTopKeys = []string{"feature", "operations"}
	recipeOpKeys  = []string{"type", "path", "content", "search", "replace", "created_by", "preimage_hash"}
)

// maxQuotedKey bounds the bytes of a key quoted in a refusal.
const maxQuotedKey = 256

type recipeDecoder struct {
	p       parser
	r       *Recipe
	items   int // operations array items, objects or not
	pending *Refusal
	rank    int
}

// shape records a shape failure unless one of lower or equal rank is
// already pending. build runs only when the failure is recorded, so at
// most one message per rank is ever formatted.
func (d *recipeDecoder) shape(rank int, build func() *Refusal) {
	if d.pending == nil || rank < d.rank {
		d.pending, d.rank = build(), rank
	}
}

// lookup returns the index of the decoded key in keys, or -1.
func lookup(t strToken, keys []string) int {
	for i, k := range keys {
		if t.equal(k) {
			return i
		}
	}
	return -1
}

// quoteKey returns the decoded key for a refusal, truncated to
// maxQuotedKey bytes at a rune boundary.
func quoteKey(t strToken) string {
	k := t.String()
	if len(k) <= maxQuotedKey {
		return k
	}
	cut := maxQuotedKey
	for cut > 0 && !utf8.RuneStart(k[cut]) {
		cut--
	}
	return k[:cut] + "..."
}

// member scans one object key and its colon. It returns the key token,
// leaving p.pos at the value.
func (d *recipeDecoder) member() (strToken, error) {
	p := &d.p
	p.skipWS()
	if p.pos >= len(p.data) || p.data[p.pos] != '"' {
		return strToken{}, p.fail("expected object key")
	}
	t, err := p.scanString()
	if err != nil {
		return strToken{}, err
	}
	return t, nil
}

// known applies the duplicate check to a known key's bit.
func (d *recipeDecoder) known(t strToken, i int, seen *uint) error {
	if i < 0 {
		return nil
	}
	if *seen&(1<<i) != 0 {
		return d.p.fail(fmt.Sprintf("duplicate key %q", t.String()))
	}
	*seen |= 1 << i
	return nil
}

// colon consumes the colon after a key and the whitespace before the
// value.
func (d *recipeDecoder) colon() error {
	if err := d.p.expect(':', "expected :"); err != nil {
		return err
	}
	d.p.skipWS()
	return nil
}

func (d *recipeDecoder) root() error {
	p := &d.p
	p.skipWS()
	if err := p.enter(0); err != nil {
		return err
	}
	if p.data[p.pos] != '{' {
		d.shape(rankRoot, func() *Refusal { return refuse(CodeRecipeInvalid, "recipe is not a JSON object") })
		if err := p.skip(0); err != nil {
			return err
		}
		return p.end()
	}
	var seen uint
	if !p.open('}') {
		for {
			t, err := d.member()
			if err != nil {
				return err
			}
			i := lookup(t, recipeTopKeys)
			if err := d.known(t, i, &seen); err != nil {
				return err
			}
			if err := d.colon(); err != nil {
				return err
			}
			switch i {
			case 0:
				err = d.feature()
			case 1:
				err = d.operations()
			default:
				d.shape(rankTopKey, func() *Refusal { return refuse(CodeRecipeInvalid, "unknown top-level key %q", quoteKey(t)) })
				err = p.skip(1)
			}
			if err != nil {
				return err
			}
			if more, err := p.next('}', "unterminated object", "expected , or }"); err != nil || !more {
				if err != nil {
					return err
				}
				break
			}
		}
	}
	if err := p.end(); err != nil {
		return err
	}
	if seen&1 == 0 {
		d.shape(rankFeature, func() *Refusal { return refuse(CodeRecipeInvalid, "feature must be a string") })
	}
	if seen&2 == 0 {
		d.shape(rankOperations, func() *Refusal { return refuse(CodeRecipeInvalid, "operations must be an array") })
	} else if d.items == 0 {
		d.shape(rankOperations, func() *Refusal { return refuse(CodeRecipeInvalid, "operations is empty") })
	}
	return nil
}

func (d *recipeDecoder) feature() error {
	p := &d.p
	if err := p.enter(1); err != nil {
		return err
	}
	if p.data[p.pos] != '"' {
		d.shape(rankFeature, func() *Refusal { return refuse(CodeRecipeInvalid, "feature must be a string") })
		return p.skip(1)
	}
	t, err := p.scanString()
	if err != nil {
		return err
	}
	// Conservative: the released strict decoder also refuses an empty
	// feature, so it stays a decode failure rather than an owner mismatch.
	if t.decoded == 0 {
		d.shape(rankFeature, func() *Refusal { return refuse(CodeRecipeInvalid, "feature is empty") })
		return nil
	}
	d.r.Feature = t.String()
	return nil
}

func (d *recipeDecoder) operations() error {
	p := &d.p
	if err := p.enter(1); err != nil {
		return err
	}
	if p.data[p.pos] != '[' {
		d.shape(rankOperations, func() *Refusal { return refuse(CodeRecipeInvalid, "operations must be an array") })
		return p.skip(1)
	}
	if p.open(']') {
		return nil
	}
	for {
		p.skipWS()
		if d.items == MaxOperations {
			return refuse(CodeLimitExceeded, "more than %d operations", MaxOperations)
		}
		d.items++
		if err := d.operation(d.items); err != nil {
			return err
		}
		if more, err := p.next(']', "unterminated array", "expected , or ]"); err != nil || !more {
			return err
		}
	}
}

func (d *recipeDecoder) operation(n int) error {
	p := &d.p
	if err := p.enter(2); err != nil {
		return err
	}
	if p.data[p.pos] != '{' {
		d.shape(rankOperation, func() *Refusal { return refuseOp(CodeRecipeInvalid, n, "", "operation is not an object") })
		return p.skip(2)
	}
	var op Operation
	var seen uint
	if !p.open('}') {
		for {
			t, err := d.member()
			if err != nil {
				return err
			}
			i := lookup(t, recipeOpKeys)
			if err := d.known(t, i, &seen); err != nil {
				return err
			}
			if err := d.colon(); err != nil {
				return err
			}
			if err := d.opField(n, &op, t, i); err != nil {
				return err
			}
			if more, err := p.next('}', "unterminated object", "expected , or }"); err != nil || !more {
				if err != nil {
					return err
				}
				break
			}
		}
	}
	if d.pending == nil {
		d.r.Operations = append(d.r.Operations, op)
	}
	return nil
}

// opField decodes one operation member's value at depth 3. Once any
// shape failure is pending the recipe is refused, so values are only
// validated, not decoded.
func (d *recipeDecoder) opField(n int, op *Operation, key strToken, i int) error {
	p := &d.p
	if i < 0 {
		d.shape(rankOperation, func() *Refusal {
			return refuseOp(CodeRecipeInvalid, n, quoteKey(key), "unknown operation key")
		})
		return p.skip(3)
	}
	if err := p.enter(3); err != nil {
		return err
	}
	if p.data[p.pos] != '"' {
		d.shape(rankOperation, func() *Refusal {
			return refuseOp(CodeRecipeInvalid, n, recipeOpKeys[i], "value must be a string (null is not omission)")
		})
		return p.skip(3)
	}
	t, err := p.scanString()
	if err != nil || d.pending != nil {
		return err
	}
	s := t.String()
	switch recipeOpKeys[i] {
	case "type":
		op.Type, op.HasType = s, true
	case "path":
		op.Path, op.HasPath = s, true
	case "content":
		op.Content, op.HasContent = s, true
	case "search":
		op.Search, op.HasSearch = s, true
	case "replace":
		op.Replace, op.HasReplace = s, true
	case "created_by":
		op.CreatedBy, op.HasCreatedBy = s, true
	case "preimage_hash":
		op.PreimageHash = &s
	}
	return nil
}

// CheckOwner validates the argv slug (row 1) and then compares it with
// recipe.feature byte for byte (row 3b). A step of ValidateRecipe.
func (r *Recipe) CheckOwner(slug string) error {
	if _, err := CanonicalSlug(slug); err != nil {
		return refuse(CodeSlugInvalid, "%q is not a canonical slug", slug)
	}
	if r.Feature != slug {
		return refuse(CodeOwnerMismatch, "recipe feature %q does not equal %q", r.Feature, slug)
	}
	return nil
}

// Dependency is one declared depends_on edge of the recipe owner.
type Dependency struct {
	Slug string
	Kind string
}

// Prerequisites is the captured graph evidence row 4 validates against.
// Collecting it from the store is slice 1b's inventory.
type Prerequisites struct {
	EffectiveDAG bool
	DependsOn    []Dependency
}

// PrerequisiteProjection is the canonical prerequisites binding: the
// effective DAG flag and the unique sorted [parent, kind] rows of the
// created_by names actually consulted.
type PrerequisiteProjection struct {
	EffectiveDAG bool
	Rows         []Dependency
}

// Digest is the lowercase hex SHA-256 of canonical [effective_dag,rows].
func (p PrerequisiteProjection) Digest() string {
	rows := make([]Value, 0, len(p.Rows))
	for _, row := range p.Rows {
		rows = append(rows, Arr(Str(row.Slug), Str(row.Kind)))
	}
	b, err := Canonical(Arr(BoolValue(p.EffectiveDAG), Arr(rows...)))
	if err != nil {
		panic(err) // slugs and kinds were validated as ASCII
	}
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

// ValidateOperations runs A7.2 step 2 (ladder row 4), a step of
// ValidateRecipe; its precondition is a decoded recipe whose owner
// passed CheckOwner. Codes are tested
// condition-major in ladder order — every operation for
// operation-invalid, then path-unsafe, gate-malformed and
// prerequisite-invalid — reporting the lowest failing operation.
func (r *Recipe) ValidateOperations(pre Prerequisites) (PrerequisiteProjection, error) {
	for i, op := range r.Operations {
		if err := checkOperationForm(i+1, op); err != nil {
			return PrerequisiteProjection{}, err
		}
	}
	if err := checkRecipePaths(r.Operations); err != nil {
		return PrerequisiteProjection{}, err
	}
	for i, op := range r.Operations {
		if op.PreimageHash == nil {
			continue
		}
		if op.Type != OpWriteFile {
			return PrerequisiteProjection{}, refuseOp(CodeGateMalformed, i+1, "preimage_hash", "gate is legal only on write-file")
		}
		if g := *op.PreimageHash; g != "" && !validGate(g) {
			return PrerequisiteProjection{}, refuseOp(CodeGateMalformed, i+1, "preimage_hash", "gate must be omitted, empty or sha256:<64 lowercase hex>")
		}
	}
	return projectPrerequisites(r, pre)
}

func validGate(g string) bool {
	return strings.HasPrefix(g, preimagePrefix) && isLowerHex(g[len(preimagePrefix):], 64)
}

func checkOperationForm(idx int, op Operation) error {
	if !op.HasType {
		return refuseOp(CodeOperationInvalid, idx, "type", "missing type")
	}
	if !op.HasPath {
		return refuseOp(CodeOperationInvalid, idx, "path", "missing path")
	}
	// Conservative: the released serializer omits an empty created_by,
	// so an explicit "" is not serializer output and is refused.
	if op.HasCreatedBy && op.CreatedBy == "" {
		return refuseOp(CodeOperationInvalid, idx, "created_by", "explicit empty created_by")
	}
	mustBeEmpty := func(field, value string) error {
		if value != "" {
			return refuseOp(CodeOperationInvalid, idx, field, "nonempty field is irrelevant to %s", op.Type)
		}
		return nil
	}
	var irrelevant [][2]string
	switch op.Type {
	case OpWriteFile, OpAppendFile:
		if !op.HasContent {
			return refuseOp(CodeOperationInvalid, idx, "content", "%s requires content", op.Type)
		}
		irrelevant = [][2]string{{"search", op.Search}, {"replace", op.Replace}}
	case OpReplaceInFile:
		if !op.HasSearch || op.Search == "" {
			return refuseOp(CodeOperationInvalid, idx, "search", "replace-in-file requires nonempty search")
		}
		if !op.HasReplace {
			return refuseOp(CodeOperationInvalid, idx, "replace", "replace-in-file requires replace")
		}
		irrelevant = [][2]string{{"content", op.Content}}
	case OpEnsureDirectory:
		irrelevant = [][2]string{{"content", op.Content}, {"search", op.Search}, {"replace", op.Replace}}
	default:
		// Conservative: an unknown type is reported as an invalid form
		// with its op/field (row 4) rather than a whole-recipe 3a failure.
		return refuseOp(CodeOperationInvalid, idx, "type", "unknown operation type %q", op.Type)
	}
	for _, f := range irrelevant {
		if err := mustBeEmpty(f[0], f[1]); err != nil {
			return err
		}
	}
	if op.CreatedBy != "" && op.Type != OpAppendFile && op.Type != OpReplaceInFile {
		return refuseOp(CodeOperationInvalid, idx, "created_by", "created_by is legal only on append-file and replace-in-file")
	}
	return nil
}

func projectPrerequisites(r *Recipe, pre Prerequisites) (PrerequisiteProjection, error) {
	edges := map[string]string{}
	dup := map[string]bool{}
	for _, d := range pre.DependsOn {
		if _, ok := edges[d.Slug]; ok {
			dup[d.Slug] = true
		}
		edges[d.Slug] = d.Kind
	}
	rows := map[Dependency]bool{}
	for i, op := range r.Operations {
		if op.CreatedBy == "" {
			continue
		}
		if _, err := CanonicalSlug(op.CreatedBy); err != nil || op.CreatedBy == r.Feature {
			return PrerequisiteProjection{}, refuseOp(CodePrerequisiteInvalid, i+1, "created_by", "%q is not a canonical parent slug", op.CreatedBy)
		}
		kind, ok := edges[op.CreatedBy]
		if !ok {
			return PrerequisiteProjection{}, refuseOp(CodePrerequisiteInvalid, i+1, "created_by", "%q is not a declared dependency", op.CreatedBy)
		}
		// Conservative: duplicate declarations and edge kinds other than
		// the released gate's hard/soft are unsupported evidence.
		if dup[op.CreatedBy] || (kind != "hard" && kind != "soft") {
			return PrerequisiteProjection{}, refuseOp(CodePrerequisiteInvalid, i+1, "created_by", "unsupported declaration for %q", op.CreatedBy)
		}
		rows[Dependency{Slug: op.CreatedBy, Kind: kind}] = true
	}
	if len(rows) == 0 {
		return PrerequisiteProjection{EffectiveDAG: false, Rows: []Dependency{}}, nil
	}
	out := PrerequisiteProjection{EffectiveDAG: pre.EffectiveDAG}
	for row := range rows {
		out.Rows = append(out.Rows, row)
	}
	sort.Slice(out.Rows, func(i, j int) bool {
		if out.Rows[i].Slug != out.Rows[j].Slug {
			return out.Rows[i].Slug < out.Rows[j].Slug
		}
		return out.Rows[i].Kind < out.Rows[j].Kind
	})
	return out, nil
}

// checkRecipePaths applies the first-slice path domain (ladder row 4,
// path-unsafe). It is one per-operation loop so the lowest failing
// operation is reported: op i's domain is checked, then its relation to
// ops 1..i-1 (case-fold aliases of any prefix and file/directory role
// conflicts), before op i+1 is examined. The same literal path used by
// two ops is not an alias.
//
// Prefixes live in a component-granular compressed trie keyed by
// ASCII-lowered components (GH #19 N2). Each edge is a run of whole
// components spelled by the first operation that reached it, so every
// prefix on it has that operation as its first recorder: its literal is
// that operation's bytes at the same offsets, and its role is directory
// except at an edge end, which keeps its own role. An operation adds at
// most one split node and one leaf, so retained memory is O(operations)
// beyond the operations themselves, whatever the path depth; work is
// linear in the total path bytes. The checks and the reported prefix
// match a per-component trie walk exactly.
func checkRecipePaths(ops []Operation) error {
	type edge struct {
		op         int32 // operation whose path spells this edge
		start, end int32 // the edge is Path[start:end] of that operation
		dir        bool  // role of the prefix ending at end
	}
	edges := []edge{{}} // edges[0] is the root, the empty prefix
	// kids maps a child key — the parent's index (4 bytes) and the
	// ASCII-lowered first component of the child's edge — to the child.
	// Keys are built in one scratch buffer, so lookups do not allocate.
	kids := map[string]int32{}
	var scratch []byte
	keyOf := func(parent int32, comp string) []byte {
		scratch = append(scratch[:0], byte(parent>>24), byte(parent>>16), byte(parent>>8), byte(parent))
		for i := 0; i < len(comp); i++ {
			c := comp[i]
			if c >= 'A' && c <= 'Z' {
				c += 'a' - 'A'
			}
			scratch = append(scratch, c)
		}
		return scratch
	}
	leaf := func(i, a int, p string, dir bool) int32 {
		edges = append(edges, edge{op: int32(i), start: int32(a), end: int32(len(p)), dir: dir})
		return int32(len(edges) - 1)
	}
	for i, op := range ops {
		if err := checkPathDomain(op.Path); err != nil {
			return refuseOp(CodePathUnsafe, i+1, "path", "%s", err.Detail)
		}
		p, leafDir := op.Path, op.Type == OpEnsureDirectory
		cur, a := int32(0), 0
	walk:
		for {
			b := componentEnd(p, a)
			c, ok := kids[string(keyOf(cur, p[a:b]))]
			if !ok {
				kids[string(keyOf(cur, p[a:b]))] = leaf(i, a, p, leafDir)
				break
			}
			e := edges[c]
			kp := ops[e.op].Path
			for {
				// p's component [a,b) against the recorder's at a.
				if kb := componentEnd(kp, a); kb != b || !asciiEqualFold(kp[a:b], p[a:b]) {
					// Diverges below the edge's first component (the key
					// matched it): split the edge before a.
					edges = append(edges, edge{op: e.op, start: e.start, end: int32(a - 1), dir: true})
					mid := int32(len(edges) - 1)
					kids[string(keyOf(cur, kp[e.start:componentEnd(kp, int(e.start))]))] = mid
					edges[c].start = int32(a)
					kids[string(keyOf(mid, kp[a:kb]))] = c
					kids[string(keyOf(mid, p[a:b]))] = leaf(i, a, p, leafDir)
					break walk
				}
				if kp[a:b] != p[a:b] {
					return refuseOp(CodePathUnsafe, i+1, "path", "%q and %q are case-fold aliases", p[:a]+kp[a:b], p[:b])
				}
				recorderDir := b < int(e.end) || e.dir
				if recorderDir != (b < len(p) || leafDir) {
					return refuseOp(CodePathUnsafe, i+1, "path", "%q is used as both file and directory", p[:b])
				}
				if b == len(p) {
					break walk
				}
				if b == int(e.end) {
					cur, a = c, b+1
					continue walk
				}
				a, b = b+1, componentEnd(p, b+1)
			}
		}
	}
	return nil
}

func componentEnd(p string, a int) int {
	if j := strings.IndexByte(p[a:], '/'); j >= 0 {
		return a + j
	}
	return len(p)
}

// checkPathDomain admits a canonical slash-separated repo-relative path
// of components in componentProblem's domain, without administrative
// .git/.tpatch components or plausible 8.3 short names (shortNameParts),
// within MaxPathComponentBytes and MaxRelativePathBytes.
func checkPathDomain(p string) *Refusal {
	if p == "" {
		return refuse(CodePathUnsafe, "empty path")
	}
	if len(p) > MaxRelativePathBytes {
		return refuse(CodePathUnsafe, "path is %d bytes, cap %d", len(p), MaxRelativePathBytes)
	}
	if strings.HasPrefix(p, "/") || strings.HasSuffix(p, "/") {
		return refuse(CodePathUnsafe, "path must be relative without a trailing slash")
	}
	for i := 0; i < len(p); i++ {
		if c := p[i]; c < 0x20 || c > 0x7e {
			return refuse(CodePathUnsafe, "only printable ASCII is admitted")
		}
	}
	for start := 0; start <= len(p); {
		end := strings.IndexByte(p[start:], '/')
		if end < 0 {
			end = len(p)
		} else {
			end += start
		}
		seg := p[start:end]
		start = end + 1
		if why := componentProblem(seg); why != "" {
			return refuse(CodePathUnsafe, "segment %q: %s", seg, why)
		}
		if len(seg) > MaxPathComponentBytes {
			return refuse(CodePathUnsafe, "segment is %d bytes, cap %d", len(seg), MaxPathComponentBytes)
		}
		if asciiEqualFold(seg, ".git") || asciiEqualFold(seg, ".tpatch") {
			return refuse(CodePathUnsafe, "administrative component %q", seg)
		}
		if _, _, ok := shortNameParts(seg); ok {
			return refuse(CodePathUnsafe, "possible 8.3 short-name alias %q", seg)
		}
	}
	return nil
}

func isLowerHex(s string, n int) bool {
	if len(s) != n {
		return false
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		if !(c >= '0' && c <= '9' || c >= 'a' && c <= 'f') {
			return false
		}
	}
	return true
}
