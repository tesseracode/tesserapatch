package recipereceipt

import (
	"errors"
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
// of {slug, kind, satisfied_by} in ascending canonical element-byte
// order (A3 set order). Duplicate edges are kept, so a graph the
// assessment refuses still has a distinct digest.
func CorrectionDependsOnDigest(edges []CorrectionEdge) (string, error) {
	rows := make([]Value, len(edges))
	for i, e := range edges {
		rows[i] = Obj(M("slug", Str(e.Slug)), M("kind", Str(e.Kind)), M("satisfied_by", Str(e.SatisfiedBy)))
	}
	rows, err := canonicalMultiset(rows)
	if err != nil {
		return "", err
	}
	return DigestCanonical(correctionDependsOnDomain, Arr(rows...))
}

// CorrectionEffect is one normalized patch effect, as the strict patch
// grammar derives it from the bound canonical bytes.
type CorrectionEffect struct {
	Change, Content, Object, Path, OldPath, OldMode, NewMode string
}

// CorrectionEffectsDigest is the normalized-effects digest: every effect
// as [change, content, object, path, old_path, old_mode, new_mode], in
// ascending canonical element-byte order (A3 set order), so it names
// semantic path and mode identity independently of the patch's record
// order.
func CorrectionEffectsDigest(effects []CorrectionEffect) (string, error) {
	rows := make([]Value, len(effects))
	for i, e := range effects {
		rows[i] = Arr(Str(e.Change), Str(e.Content), Str(e.Object), Str(e.Path), Str(e.OldPath), Str(e.OldMode), Str(e.NewMode))
	}
	rows, err := canonicalMultiset(rows)
	if err != nil {
		return "", err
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
	// parents and statements are sets (A3); old_dependencies keeps the
	// manifest's faithful order.
	parents, err := canonicalMultiset(parents)
	if err != nil {
		return "", err
	}
	if statements, err = canonicalMultiset(statements); err != nil {
		return "", err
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
// trailer key, with its landing-trailer values and its raw message, so
// a caller can apply the D10 raw-precedence rule.
//
// The values are parsed by the fixed producer grammar (ParseLandingTrailers),
// never by Git's configurable trailer parser. Malformed reports a
// message holding a record separator byte (0x1e or 0x1f): its record
// cannot be split unambiguously, so a caller must treat the commit as
// unreadable trailer evidence. Body is the raw message either way.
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

// LandingTrailers is one message's occurrences of the four landing
// trailer keys in its terminal paragraph, in message order. An empty
// value is an occurrence.
type LandingTrailers struct {
	Feature, PatchSHA256, RecipeSHA256, BaseCommit []string
}

// ParseLandingTrailers reads the landing trailers with the fixed
// grammar `tpatch land` produces (internal/cli/land.go): the terminal
// paragraph of the message (the lines after its last blank line, once
// trailing blank lines are dropped; never the title paragraph), where a
// line is an occurrence of key K when it is exactly "K:" or starts with
// "K: ". Keys match exactly; Git's trailer.* configuration (separators,
// key aliases, ifexists rules) plays no part. A line that names K in any other
// spelling (another case, another separator, space before the colon)
// and a continuation line following an occurrence both record an
// occurrence that is not a well-formed value, so the set fails the
// caller's grammar instead of being silently ignored or folded.
func ParseLandingTrailers(message string) LandingTrailers {
	lines := strings.Split(strings.ReplaceAll(message, "\r\n", "\n"), "\n")
	blank := func(l string) bool { return strings.TrimSpace(l) == "" }
	end := len(lines)
	for end > 0 && blank(lines[end-1]) {
		end--
	}
	start := end
	for start > 0 && !blank(lines[start-1]) {
		start--
	}
	var out LandingTrailers
	first := 0
	for first < end && blank(lines[first]) {
		first++
	}
	if start <= first {
		// The title paragraph is never the trailer block.
		return out
	}
	keys := []struct {
		key string
		dst *[]string
	}{
		{trailerFeature, &out.Feature},
		{trailerPatchSHA, &out.PatchSHA256},
		{trailerRecipeSHA, &out.RecipeSHA256},
		{trailerBaseCommit, &out.BaseCommit},
	}
	var last *[]string
	for _, line := range lines[start:end] {
		if line != "" && (line[0] == ' ' || line[0] == '\t') {
			if last != nil {
				(*last)[len(*last)-1] += "\n" + line
			}
			continue
		}
		last = nil
		trimmed := strings.TrimRight(line, " \t\r")
		for _, k := range keys {
			switch {
			case trimmed == k.key+":":
				*k.dst = append(*k.dst, "")
			case strings.HasPrefix(line, k.key+": "):
				*k.dst = append(*k.dst, strings.TrimRight(line[len(k.key)+2:], " \t\r"))
			case len(line) >= len(k.key) && strings.EqualFold(line[:len(k.key)], k.key) && !keyByte(line, len(k.key)):
				*k.dst = append(*k.dst, MalformedTrailerPrefix+strings.Trim(line[len(k.key):], " \t\r:="))
			default:
				continue
			}
			last = k.dst
			break
		}
	}
	return out
}

// MalformedTrailerPrefix starts a ParseLandingTrailers value recorded
// for a line that names a landing key in a spelling other than the
// producer's; the rest is the line's loose value. A message never
// holds NUL, so no well-formed value starts with it.
const MalformedTrailerPrefix = "\x00"

// keyByte reports whether line[i] continues a trailer key, so
// "Tpatch-Feature-Note" is not an occurrence of "Tpatch-Feature".
func keyByte(line string, i int) bool {
	if i >= len(line) {
		return false
	}
	c := line[i]
	return c == '-' || c >= '0' && c <= '9' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z'
}

// TrailerCommits lists every commit reachable from head whose message
// contains "Tpatch-Feature" (any case), through the repository's
// explicit offline Git binding, with its landing trailers parsed by
// ParseLandingTrailers. It never fetches and writes nothing.
func (r *Repo) TrailerCommits(head string) ([]TrailerCommit, error) {
	if !isLowerHex(head, r.oidLen) {
		return nil, refuse(CodeHistoryUnavailable, "HEAD %q is not a full object ID", head)
	}
	res, err := r.run(CodeHistoryUnavailable, nil, MaxTrailerLogBytes, "log", "--topo-order", "-z", "--no-show-signature",
		"--encoding=UTF-8", "--regexp-ignore-case", "--fixed-strings", "--grep="+trailerFeature,
		"--format=%H%x1f%P%x1f%B", "--end-of-options", head)
	if err != nil {
		return nil, err
	}
	if res.exit != 0 {
		return nil, r.historyFailure("log", res)
	}
	var out []TrailerCommit
	for _, raw := range strings.Split(string(res.out), "\x00") {
		if strings.TrimSpace(raw) == "" {
			continue
		}
		fields := strings.Split(raw, "\x1f")
		if len(fields) < 3 {
			return nil, ioFailure(CodeHistoryUnavailable, nil, "malformed git log record")
		}
		oid := strings.TrimSpace(fields[0])
		if !isLowerHex(oid, r.oidLen) {
			return nil, ioFailure(CodeHistoryUnavailable, nil, "git log printed %q as a commit", oid)
		}
		c := TrailerCommit{OID: oid, Parents: strings.Fields(fields[1])}
		if body := strings.Join(fields[2:], "\x1f"); len(fields) != 3 || strings.Contains(body, "\x1e") {
			c.Malformed, c.Body = true, body
		} else {
			t := ParseLandingTrailers(body)
			c.Feature, c.PatchSHA256, c.RecipeSHA256, c.BaseCommit = t.Feature, t.PatchSHA256, t.RecipeSHA256, t.BaseCommit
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
