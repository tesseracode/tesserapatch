package recipereceipt

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"sort"
	"strings"

	"github.com/tesseracode/tesserapatch/internal/intent"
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

var recipeOpKeys = map[string]bool{
	"type": true, "path": true, "content": true, "search": true,
	"replace": true, "created_by": true, "preimage_hash": true,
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
func ValidateRecipe(raw []byte, slug string, pre Prerequisites, budget *Budget) (*ValidatedRecipe, error) {
	if _, err := intent.CanonicalSlug(slug); err != nil {
		return nil, refuse(CodeSlugInvalid, "%q is not a canonical slug", slug)
	}
	if len(raw) > MaxRecipeBytes {
		return nil, refuse(CodeLimitExceeded, "recipe is %d bytes, cap %d", len(raw), MaxRecipeBytes)
	}
	if budget == nil {
		budget = NewBudget()
	}
	if err := budget.Charge(int64(len(raw))); err != nil {
		return nil, err
	}
	r, err := DecodeRecipe(raw)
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
func DecodeRecipe(raw []byte) (*Recipe, error) {
	if len(raw) > MaxRecipeBytes {
		return nil, refuse(CodeLimitExceeded, "recipe is %d bytes, cap %d", len(raw), MaxRecipeBytes)
	}
	if len(raw) == 0 {
		return nil, refuse(CodeRecipeInvalid, "recipe is empty")
	}
	root, err := parseRecipe(raw)
	if errors.Is(err, errTooManyOperations) {
		return nil, refuse(CodeLimitExceeded, "more than %d operations", MaxOperations)
	}
	if err != nil {
		return nil, &Refusal{Code: CodeRecipeInvalid, Exit: ExitPolicy, Err: err}
	}
	if root.Kind != KindObject {
		return nil, refuse(CodeRecipeInvalid, "recipe is not a JSON object")
	}
	var feature, ops *Value
	for i := range root.Members {
		m := &root.Members[i]
		switch m.Key {
		case "feature":
			feature = &m.Value
		case "operations":
			ops = &m.Value
		default:
			return nil, refuse(CodeRecipeInvalid, "unknown top-level key %q", m.Key)
		}
	}
	if feature == nil || feature.Kind != KindString {
		return nil, refuse(CodeRecipeInvalid, "feature must be a string")
	}
	// Conservative: the released strict decoder also refuses an empty
	// feature, so it stays a decode failure rather than an owner mismatch.
	if feature.String == "" {
		return nil, refuse(CodeRecipeInvalid, "feature is empty")
	}
	if ops == nil || ops.Kind != KindArray {
		return nil, refuse(CodeRecipeInvalid, "operations must be an array")
	}
	if len(ops.Array) == 0 {
		return nil, refuse(CodeRecipeInvalid, "operations is empty")
	}
	sum := sha256.Sum256(raw)
	r := &Recipe{Feature: feature.String, SHA256: hex.EncodeToString(sum[:]), Length: len(raw)}
	for i, ov := range ops.Array {
		if ov.Kind != KindObject {
			return nil, refuseOp(CodeRecipeInvalid, i+1, "", "operation is not an object")
		}
		var op Operation
		for _, m := range ov.Members {
			if !recipeOpKeys[m.Key] {
				return nil, refuseOp(CodeRecipeInvalid, i+1, m.Key, "unknown operation key")
			}
			if m.Value.Kind != KindString {
				return nil, refuseOp(CodeRecipeInvalid, i+1, m.Key, "value must be a string (null is not omission)")
			}
			s := m.Value.String
			switch m.Key {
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
				gate := s
				op.PreimageHash = &gate
			}
		}
		r.Operations = append(r.Operations, op)
	}
	return r, nil
}

// CheckOwner validates the argv slug (row 1) and then compares it with
// recipe.feature byte for byte (row 3b). A step of ValidateRecipe.
func (r *Recipe) CheckOwner(slug string) error {
	if _, err := intent.CanonicalSlug(slug); err != nil {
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
		if _, err := intent.CanonicalSlug(op.CreatedBy); err != nil || op.CreatedBy == r.Feature {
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
// two ops is not an alias. Prefixes live in a component trie, so work
// and retained memory are linear in the total path bytes.
func checkRecipePaths(ops []Operation) error {
	type node struct {
		literal string
		role    string // "file" | "dir"
		kids    map[string]*node
	}
	root := &node{kids: map[string]*node{}}
	for i, op := range ops {
		if err := checkPathDomain(op.Path); err != nil {
			return refuseOp(CodePathUnsafe, i+1, "path", "%s", err.Detail)
		}
		cur, start := root, 0
		for end := 0; end <= len(op.Path); end++ {
			if end < len(op.Path) && op.Path[end] != '/' {
				continue
			}
			seg := op.Path[start:end]
			last := end == len(op.Path)
			want := "dir"
			if last && op.Type != OpEnsureDirectory {
				want = "file"
			}
			key := asciiLower(seg)
			next, ok := cur.kids[key]
			if !ok {
				next = &node{literal: seg, role: want, kids: map[string]*node{}}
				cur.kids[key] = next
			}
			if next.literal != seg {
				return refuseOp(CodePathUnsafe, i+1, "path", "%q and %q are case-fold aliases", op.Path[:start]+next.literal, op.Path[:end])
			}
			if next.role != want {
				return refuseOp(CodePathUnsafe, i+1, "path", "%q is used as both file and directory", op.Path[:end])
			}
			cur, start = next, end+1
		}
	}
	return nil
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
	for _, seg := range strings.Split(p, "/") {
		if why := componentProblem(seg); why != "" {
			return refuse(CodePathUnsafe, "segment %q: %s", seg, why)
		}
		if len(seg) > MaxPathComponentBytes {
			return refuse(CodePathUnsafe, "segment is %d bytes, cap %d", len(seg), MaxPathComponentBytes)
		}
		if lower := asciiLower(seg); lower == ".git" || lower == ".tpatch" {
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
