package recipereceipt

import (
	"errors"
	"sort"
	"strings"
)

// Correction binding digest domains (ADR-053). Each digest is
// DigestCanonical over its domain and a canonical value; none of them
// covers a reverse edge, a dependent, a clock or a local path.
const (
	correctionDependsOnDomain = "tpatch.binding-correction-depends-on/v1"
	correctionInputsDomain    = "tpatch.binding-correction-inputs/v1"
	correctionEffectsDomain   = "tpatch.binding-correction-effects/v1"
)

// CorrectionEdge is one outgoing live `status.depends_on` row.
type CorrectionEdge struct {
	Slug, Kind, SatisfiedBy string
}

// CorrectionDependsOnDigest binds P's own outgoing live edges: an array
// of {slug, kind, satisfied_by} sorted by slug, then kind, then
// satisfied_by. Duplicate edges are kept, so a graph the assessment
// refuses still has a distinct digest.
func CorrectionDependsOnDigest(edges []CorrectionEdge) (string, error) {
	sorted := append([]CorrectionEdge(nil), edges...)
	sort.Slice(sorted, func(i, j int) bool {
		a, b := sorted[i], sorted[j]
		if a.Slug != b.Slug {
			return a.Slug < b.Slug
		}
		if a.Kind != b.Kind {
			return a.Kind < b.Kind
		}
		return a.SatisfiedBy < b.SatisfiedBy
	})
	rows := make([]Value, len(sorted))
	for i, e := range sorted {
		rows[i] = Obj(M("slug", Str(e.Slug)), M("kind", Str(e.Kind)), M("satisfied_by", Str(e.SatisfiedBy)))
	}
	return DigestCanonical(correctionDependsOnDomain, Arr(rows...))
}

// CorrectionEffect is one normalized patch effect, as the strict patch
// grammar derives it from the bound canonical bytes.
type CorrectionEffect struct {
	Change, Content, Object, Path, OldPath, OldMode, NewMode string
}

// CorrectionEffectsDigest is the normalized-effects digest: every effect
// as [change, content, object, path, old_path, old_mode, new_mode],
// sorted by path then old_path, so it names semantic path and mode
// identity independently of the patch's record order.
func CorrectionEffectsDigest(effects []CorrectionEffect) (string, error) {
	sorted := append([]CorrectionEffect(nil), effects...)
	sort.Slice(sorted, func(i, j int) bool {
		if sorted[i].Path != sorted[j].Path {
			return sorted[i].Path < sorted[j].Path
		}
		return sorted[i].OldPath < sorted[j].OldPath
	})
	rows := make([]Value, len(sorted))
	for i, e := range sorted {
		rows[i] = Arr(Str(e.Change), Str(e.Content), Str(e.Object), Str(e.Path), Str(e.OldPath), Str(e.OldMode), Str(e.NewMode))
	}
	return DigestCanonical(correctionEffectsDomain, Arr(rows...))
}

// CorrectionInputsDigest is the reviewed-binding-input digest over P's
// own inputs only (A3): the subject identity, the unchanged patch and
// base assertions, the old and proposed bindings, the outgoing-edge
// digest and the prerequisite statements. c.InputsSHA256 and the proof
// member are not inputs and are ignored, so the digest can be computed
// before it is stored in c.
func CorrectionInputsDigest(c Correction) (string, error) {
	old := make([]Value, len(c.OldDependencies))
	for i, d := range c.OldDependencies {
		old[i] = Obj(M("slug", Str(d.Slug)), M("kind", Str(d.Kind)), M("satisfied_by", Str(d.SatisfiedBy)),
			M("satisfied_patch_id", Str(d.SatisfiedPatchID)), M("parent_generation", Uint(d.ParentGeneration)),
			M("parent_patch_sha256", Str(d.ParentPatchSHA256)), M("parent_recipe_sha256", Str(d.ParentRecipeSHA256)))
	}
	parents := make([]Value, len(c.Parents))
	for i, p := range c.Parents {
		parents[i] = Obj(M("slug", Str(p.Slug)), M("kind", Str(p.Kind)), M("satisfied_by", Str(p.SatisfiedBy)),
			M("satisfied_patch_id", Str(p.SatisfiedPatchID)), M("generation", Uint(p.Generation)),
			M("generation_id", Str(p.GenerationID)), M("manifest", identityValue(p.Manifest)),
			M("entry", digestValue(p.Entry)), M("patch", identityValue(p.Patch)), M("recipe", identityValue(p.Recipe)),
			M("landing", Obj(M("commit", Str(p.Landing.Commit)), M("parent", Str(p.Landing.Parent)))),
			M("blob_set_sha256", Str(p.BlobSetSHA256)), M("receipt", Str(p.Receipt)))
	}
	statements := make([]Value, len(c.Statements))
	for i, s := range c.Statements {
		statements[i] = Obj(M("parent", Str(s.Parent)), M("sha256", Str(s.Digest.SHA256)), M("length", Uint(s.Digest.Length)))
	}
	v := Obj(
		M("feature", Str(c.Feature)),
		M("object_format", Str(c.ObjectFormat)),
		M("manifest", identityValue(c.Manifest)),
		M("entry", digestValue(c.Entry)),
		M("generation", Uint(c.Generation)),
		M("generation_id", Str(c.GenerationID)),
		M("patch", identityValue(c.Patch)),
		M("patch_id", Str(c.PatchID)),
		M("effects_sha256", Str(c.EffectsSHA256)),
		M("base_commit", Str(c.BaseCommit)),
		M("upper", Obj(M("kind", Str(c.Upper.Kind)), M("ref", Str(c.Upper.Ref)), M("commit", Str(c.Upper.Commit)))),
		M("old_recipe_sha256", Str(c.OldRecipeSHA256)),
		M("old_dependencies", Arr(old...)),
		M("recipe", identityValue(c.Recipe)),
		M("parents", Arr(parents...)),
		M("depends_on_sha256", Str(c.DependsOnSHA256)),
		M("prerequisite_statements", Arr(statements...)),
	)
	return DigestCanonical(correctionInputsDomain, v)
}

// Landing trailer keys (ADR-013 D10), as `tpatch land` spells them.
const (
	trailerFeature    = "Tpatch-Feature"
	trailerPatchSHA   = "Tpatch-Patch-SHA"
	trailerRecipeSHA  = "Tpatch-Recipe-SHA"
	trailerBaseCommit = "Tpatch-Base-Commit"
)

// TrailerCommit is one commit whose message mentions the feature
// trailer key, with Git's parsed terminal-trailer values and its raw
// message, so a caller can apply the D10 raw-precedence rule.
//
// Malformed reports a message holding a record separator byte (0x1e or
// 0x1f): its parsed values and Body cannot be split unambiguously, so a
// caller must treat the commit as unreadable trailer evidence. Body
// then holds everything after the parent list.
type TrailerCommit struct {
	OID          string
	Parents      []string
	Feature      []string
	PatchSHA256  []string
	RecipeSHA256 []string
	BaseCommit   []string
	Body         string
	Malformed    bool
}

// MaxTrailerLogBytes bounds TrailerCommits' output.
const MaxTrailerLogBytes = 16 << 20

// TrailerCommits lists every commit reachable from head whose message
// contains "Tpatch-Feature" (any case), through the repository's
// explicit offline Git binding. It never fetches and writes nothing.
func (r *Repo) TrailerCommits(head string) ([]TrailerCommit, error) {
	if !isLowerHex(head, r.oidLen) {
		return nil, refuse(CodeHistoryUnavailable, "HEAD %q is not a full object ID", head)
	}
	tr := func(key string) string { return "%(trailers:key=" + key + ",valueonly,separator=%x1e)" }
	format := strings.Join([]string{"%H", "%P", tr(trailerFeature), tr(trailerPatchSHA), tr(trailerRecipeSHA), tr(trailerBaseCommit), "%B"}, "%x1f")
	res, err := r.run(CodeHistoryUnavailable, nil, MaxTrailerLogBytes, "log", "--topo-order", "-z", "--no-show-signature",
		"--regexp-ignore-case", "--fixed-strings", "--grep="+trailerFeature, "--format="+format, "--end-of-options", head)
	if err != nil {
		return nil, err
	}
	if res.exit != 0 {
		return nil, r.historyFailure("log", res)
	}
	values := func(s string) []string {
		var vs []string
		for _, v := range strings.Split(s, "\x1e") {
			if v = strings.Trim(v, " \t\r\n"); v != "" {
				vs = append(vs, v)
			}
		}
		return vs
	}
	var out []TrailerCommit
	for _, raw := range strings.Split(string(res.out), "\x00") {
		if strings.TrimSpace(raw) == "" {
			continue
		}
		fields := strings.Split(raw, "\x1f")
		if len(fields) < 7 {
			return nil, ioFailure(CodeHistoryUnavailable, nil, "malformed git log record")
		}
		oid := strings.TrimSpace(fields[0])
		if !isLowerHex(oid, r.oidLen) {
			return nil, ioFailure(CodeHistoryUnavailable, nil, "git log printed %q as a commit", oid)
		}
		c := TrailerCommit{OID: oid, Parents: strings.Fields(fields[1])}
		if body := fields[6]; len(fields) != 7 || strings.Contains(body, "\x1e") {
			c.Malformed, c.Body = true, strings.Join(fields[2:], "\x1f")
		} else {
			c.Feature, c.PatchSHA256 = values(fields[2]), values(fields[3])
			c.RecipeSHA256, c.BaseCommit = values(fields[4]), values(fields[5])
			c.Body = body
		}
		out = append(out, c)
	}
	return out, nil
}

// OIDLength is the repository's full object ID length in hex digits.
func (r *Repo) OIDLength() int { return r.oidLen }

// PatchApplyParses requires Git's own apply parser to accept the raw
// patch (`git apply --stat`, which reads only standard input). Patch-id
// alone accepts a truncated hunk (A9 F4), so a patch both parsers do
// not accept is patch-unparseable.
func (r *Repo) PatchApplyParses(patch []byte) error {
	res, err := r.run(CodePatchUnparseable, patch, MaxFileBytes, "apply", "--stat", "-")
	if err != nil {
		return err
	}
	if res.exit != 0 {
		return refuse(CodePatchUnparseable, "git apply exited %d: %s", res.exit, strings.TrimSpace(res.stderr))
	}
	return nil
}

// IsWrongObjectType reports a refusal for an object that exists locally
// with a type other than the one requested (for example a base assertion
// naming a tree), so a caller can report base-not-commit.
func IsWrongObjectType(err error) bool {
	var wt wrongTypeError
	return errors.As(err, &wt)
}
