package recipereceipt

import (
	"crypto/sha256"
	"encoding/hex"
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

// DecodeRecipe implements A7.2 step 1's tokenization and shape check
// (ladder row 3a). It does not compare the owner; see CheckOwner.
func DecodeRecipe(raw []byte) (*Recipe, error) {
	if len(raw) > MaxRecipeBytes {
		return nil, refuse(CodeLimitExceeded, "recipe is %d bytes, cap %d", len(raw), MaxRecipeBytes)
	}
	if len(raw) == 0 {
		return nil, refuse(CodeRecipeInvalid, "recipe is empty")
	}
	root, err := ParseStrict(raw)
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
	if len(ops.Array) > MaxOperations {
		return nil, refuse(CodeLimitExceeded, "%d operations, cap %d", len(ops.Array), MaxOperations)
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
// recipe.feature byte for byte (row 3b).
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

// ValidateOperations runs A7.2 step 2 (ladder row 4). Codes are tested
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

// checkRecipePaths applies the first-slice path domain to every op,
// then rejects cross-op case-fold aliases and file/directory role
// conflicts. The same literal path used by two ops is not an alias.
func checkRecipePaths(ops []Operation) error {
	for i, op := range ops {
		if err := checkPathDomain(op.Path); err != nil {
			return refuseOp(CodePathUnsafe, i+1, "path", "%s", err.Detail)
		}
	}
	spelling := map[string]string{} // folded prefix -> literal prefix
	role := map[string]string{}     // literal path -> "file" | "dir"
	for i, op := range ops {
		segs := strings.Split(op.Path, "/")
		for n := 1; n <= len(segs); n++ {
			lit := strings.Join(segs[:n], "/")
			folded := strings.ToLower(lit)
			if prev, ok := spelling[folded]; ok && prev != lit {
				return refuseOp(CodePathUnsafe, i+1, "path", "%q and %q are case-fold aliases", prev, lit)
			}
			spelling[folded] = lit
			want := "dir"
			if n == len(segs) && op.Type != OpEnsureDirectory {
				want = "file"
			}
			if prev, ok := role[lit]; ok && prev != want {
				return refuseOp(CodePathUnsafe, i+1, "path", "%q is used as both file and directory", lit)
			}
			role[lit] = want
		}
	}
	return nil
}

var windowsReservedStems = map[string]bool{
	"CON": true, "PRN": true, "AUX": true, "NUL": true, "CONIN$": true, "CONOUT$": true,
}

func checkPathDomain(p string) *Refusal {
	if p == "" {
		return refuse(CodePathUnsafe, "empty path")
	}
	if strings.HasPrefix(p, "/") || strings.HasSuffix(p, "/") {
		return refuse(CodePathUnsafe, "path must be relative without a trailing slash")
	}
	for i := 0; i < len(p); i++ {
		c := p[i]
		if c < 0x20 || c > 0x7e {
			return refuse(CodePathUnsafe, "only printable ASCII is admitted")
		}
		if strings.IndexByte(`\:<>"|?*`, c) >= 0 {
			return refuse(CodePathUnsafe, "character %q is not admitted", c)
		}
	}
	for _, seg := range strings.Split(p, "/") {
		if seg == "" || seg == "." || seg == ".." {
			return refuse(CodePathUnsafe, "empty, . or .. segment")
		}
		if strings.HasSuffix(seg, " ") || strings.HasSuffix(seg, ".") {
			return refuse(CodePathUnsafe, "segment %q ends in space or dot", seg)
		}
		lower := strings.ToLower(seg)
		if lower == ".git" || lower == ".tpatch" {
			return refuse(CodePathUnsafe, "administrative component %q", seg)
		}
		stem, _, _ := strings.Cut(seg, ".")
		stem = strings.ToUpper(strings.TrimRight(stem, " "))
		if windowsReservedStems[stem] || (len(stem) == 4 && (strings.HasPrefix(stem, "COM") || strings.HasPrefix(stem, "LPT")) && stem[3] >= '0' && stem[3] <= '9') {
			return refuse(CodePathUnsafe, "Windows reserved name %q", seg)
		}
		// Conservative: a "~<digit>" run may be an 8.3 short-name alias
		// (for example GIT~1), so it is refused rather than resolved.
		for j := 0; j+1 < len(seg); j++ {
			if seg[j] == '~' && seg[j+1] >= '0' && seg[j+1] <= '9' {
				return refuse(CodePathUnsafe, "possible short-name alias %q", seg)
			}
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
