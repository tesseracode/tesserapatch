package workflow

// Historical closure (ADR-013 Amendment 5, slice A3): D46–D54.
//
// A landed hard member M whose canonical patch is blocked at the target's
// anchor A may be skipped when every commit since M's own landing L that
// changed M's paths is the exact landing of a recorded feature X whose
// recorded patch reproduces that commit's bytes and modes. Everything
// here is fail-closed: any doubt refuses with an R29 token and keeps the
// released `parent-landing-drift` shape.

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"github.com/tesseracode/tesserapatch/internal/gitutil"
	"github.com/tesseracode/tesserapatch/internal/store"
)

// R29 tokens (D53, D61): the closed vocabulary of 27.
const (
	a3TokQueryFailed                = "query-failed"
	a3TokRepositorySelection        = "repository-selection"
	a3TokNonASCIIPath               = "non-ascii-path"
	a3TokNonCanonicalPath           = "non-canonical-path"
	a3TokPathAliasHazard            = "path-alias-hazard"
	a3TokContextInvalidated         = "context-invalidated"
	a3TokReplacedHistory            = "replaced-history"
	a3TokObjectMissing              = "object-missing"
	a3TokNotFirstParent             = "not-first-parent"
	a3TokShallowBoundary            = "shallow-boundary"
	a3TokMergeInRange               = "merge-in-range"
	a3TokWalkBound                  = "walk-bound"
	a3TokUnsupportedMemberPatch     = "unsupported-member-patch"
	a3TokFootprintBound             = "footprint-bound"
	a3TokStartNotClean              = "start-not-clean"
	a3TokUnsupportedFootprintChange = "unsupported-footprint-change"
	a3TokFootprintUnchanged         = "footprint-unchanged"
	a3TokLandingsBound              = "landings-bound"
	a3TokUnexplainedCommit          = "unexplained-commit"
	a3TokMultipleAttestations       = "multiple-attestations"
	a3TokSelfLanding                = "self-landing"
	a3TokExplainingEvidence         = "explaining-evidence"
	a3TokExplainingState            = "explaining-state"
	a3TokExplainingGeneration       = "explaining-generation"
	a3TokExplainingPatch            = "explaining-patch"
	a3TokWalkStartIneligible        = "walk-start-ineligible"
	a3TokWalkStartNotReached        = "walk-start-not-reached"
)

// a3R29Tokens is the closed R29 vocabulary in D53's table order, then
// D61's two tokens.
var a3R29Tokens = []string{
	a3TokQueryFailed, a3TokRepositorySelection, a3TokNonASCIIPath, a3TokNonCanonicalPath,
	a3TokPathAliasHazard, a3TokContextInvalidated, a3TokReplacedHistory, a3TokObjectMissing,
	a3TokNotFirstParent, a3TokShallowBoundary, a3TokMergeInRange, a3TokWalkBound,
	a3TokUnsupportedMemberPatch, a3TokFootprintBound, a3TokStartNotClean,
	a3TokUnsupportedFootprintChange, a3TokFootprintUnchanged, a3TokLandingsBound,
	a3TokUnexplainedCommit, a3TokMultipleAttestations, a3TokSelfLanding,
	a3TokExplainingEvidence, a3TokExplainingState, a3TokExplainingGeneration, a3TokExplainingPatch,
	a3TokWalkStartIneligible, a3TokWalkStartNotReached,
}

// Limits (D47–D50).
const (
	a3WalkLimit      = 1024
	a3FootprintLimit = 512
	a3LandingsLimit  = 32
	a3XPatchLimit    = 512
)

// a3SelectorEnv is D47's inherited repository-selection set (operator
// confirmation 10): set, even empty, refuses.
var a3SelectorEnv = []string{
	"GIT_DIR", "GIT_WORK_TREE", "GIT_COMMON_DIR", "GIT_INDEX_FILE",
	"GIT_OBJECT_DIRECTORY", "GIT_ALTERNATE_OBJECT_DIRECTORIES", "GIT_NAMESPACE",
	"GIT_CEILING_DIRECTORIES", "GIT_DISCOVERY_ACROSS_FILESYSTEM", "GIT_PREFIX",
	"GIT_IMPLICIT_WORK_TREE", "GIT_SUPER_PREFIX", "GIT_CONFIG",
}

// a3Refusal is one R29 refusal: token and detail.
type a3Refusal struct {
	token  string
	detail string
}

func (r *a3Refusal) suffix() string {
	return remediationR29(r.token, r.detail)
}

func a3Refuse(token, format string, args ...any) *a3Refusal {
	return &a3Refusal{token: token, detail: fmt.Sprintf(format, args...)}
}

// remediationR29 is D53's V7 suffix appended to R14.
func remediationR29(token, detail string) string {
	return "; historical closure (ADR-013 Amendment 5) could not explain it — " + token + ": " + detail
}

// remediationR28 is D52's warn advisory text.
func remediationR28(member, baseline, landing string, landings []VerifyClosureLanding, shallow bool) string {
	parts := make([]string, 0, len(landings))
	for _, l := range landings {
		parts = append(parts, l.Slug+"@"+l.Commit)
	}
	tail := ""
	if shallow {
		tail = fmt.Sprintf("; this repository is a shallow clone, and every commit from %s to %s was present locally", landing, baseline)
	}
	return fmt.Sprintf("hard parent %s's canonical patch is not present at the verification baseline %s, but every commit since its landing %s that changed its paths is the exact landing of a recorded feature whose recorded patch reproduces that commit's bytes and modes, in order: %s (exact in the local history reachable from the captured HEAD); %s was not replayed — this explains the drift, including any recorded change that undid it, and is not a verify of %s or of those features%s",
		member, baseline, landing, strings.Join(parts, ", "), member, member, tail)
}

// remediationR30 is D54's withdrawal text.
func remediationR30(detail, target string, members []string) string {
	return fmt.Sprintf("verify aborted: %s; historical closure evidence supporting %s (members: %s) is withdrawn; re-run tpatch verify %s with no concurrent commits or history/selection changes",
		detail, target, strings.Join(members, ", "), target)
}

// ── Run-wide state ───────────────────────────────────────────────────────

// a3Cause is D53's `<reason>/<probe>@<context>` first cause.
type a3Cause struct {
	reason, probe, context string
	// detail is the R30 detail of the observation that set it.
	detail string
}

func (c a3Cause) String() string { return c.reason + "/" + c.probe + "@" + c.context }

// a3ProofKey binds a memoized proof to (T, M, A) and to everything its
// alias-dependent lexical results were computed under: the alias policy
// and the digest of the envelope tuples it was checked against. A proof
// computed under another policy or tuple set is never reused. options is
// D60's canonical effective-options string.
type a3ProofKey struct {
	target, member, anchor string
	policy, envDigest      string
	options                string
}

// closureProof is the immutable proof content memoized by a3ProofKey.
type closureProof struct {
	refusal     *a3Refusal
	explanation VerifyClosureExplanation
	// xPaths are every discovered X's whole-patch paths and the raw touch
	// paths, for the lexical (c)/(e) recheck at every use.
	lexTuples []a3PathTuple
}

func (p *closureProof) clone() *closureProof {
	c := *p
	if p.refusal != nil {
		r := *p.refusal
		c.refusal = &r
	}
	c.explanation.Landings = append([]VerifyClosureLanding(nil), p.explanation.Landings...)
	c.lexTuples = append([]a3PathTuple(nil), p.lexTuples...)
	return &c
}

// a3RunState is the shared per-verifyRunContext A3 state (D47/D54). It
// survives nested runs and `--all` entries; the latch is never cleared.
type a3RunState struct {
	captureOff bool // comparator only: disable W, not D47
	// capable is true when D47's pre-capture admission ran (AE1).
	capable bool
	// rootRefusal is ordinary root admission's saved refusal (D47); it
	// keeps verify ordinary and is consulted only at a trigger.
	rootRefusal *a3Refusal
	// rootCommon is the trusted root-common directory, or rootClass its
	// frozen establishment refusal class (D47).
	rootCommon string
	rootClass  string
	rootMeta   a3RootRecord
	// latch is the sticky D54 first cause.
	latch *a3Cause

	commitIndex map[string]*gitutil.CommitRecord

	closureMemo   map[a3ProofKey]*closureProof
	evidenceMemo  map[string]*landingEvidenceResult
	listings      map[string][]gitutil.TreeEntry
	listingErr    map[string]*a3Refusal
	envelopeCache map[string]*a3Envelope

	allocs   []*a3Alloc
	ordinals map[string]int

	meta rootMeta
	// spelling is the caller-spelling preflight seam.
	spelling a3SpellingFS
}

func (st *a3RunState) setLatch(c a3Cause) {
	if st.latch == nil {
		cc := c
		st.latch = &cc
	}
}

func (st *a3RunState) latchRefusal() *a3Refusal {
	return &a3Refusal{token: a3TokContextInvalidated,
		detail: fmt.Sprintf("historical closure disabled for the rest of this verify run after %s; start a new tpatch verify run", st.latch.String())}
}

// a3Exec is the per-execution record (AE4): one runVerifyWithContext.
type a3Exec struct {
	target   string
	alloc    *a3Alloc
	env      *a3Envelope
	pending  []VerifyClosureExplanation
	proofLex []a3PathTuple
	members  []string
	// firstSkip is AE6's frozen fail() at the first provisional skip.
	firstSkip *dynamicPhase
	g1Passed  bool
	// expectations are G2's retained closure-baseline expectations.
	expectations *a3Expectations
	baselineTree string
	shadowTree   string
	anchors      map[string]string
	resetRan     bool
	// gateRefusal holds a G2/G3/root-loss refusal (B4/B8/B11).
	gateRefusal *a3Refusal
	// localRefusal is a publishing-bracket local refusal (U16-43).
	triggered bool
	// checkedAnchors are member anchors whose G1 tree check passed.
	checkedAnchors map[string]bool
}

var a3NewRunState = newA3RunState

// newA3RunState runs D47's pre-capture admission at the root (after the
// floor check, before inventory, facts, HEAD and enumeration).
func newA3RunState(root string) *a3RunState {
	st := &a3RunState{
		capable:       true,
		closureMemo:   map[a3ProofKey]*closureProof{},
		evidenceMemo:  map[string]*landingEvidenceResult{},
		listings:      map[string][]gitutil.TreeEntry{},
		listingErr:    map[string]*a3Refusal{},
		envelopeCache: map[string]*a3Envelope{},
		ordinals:      map[string]int{},
		meta:          a3NewRootMeta(),
		spelling:      osSpellingFS{},
	}
	if a3RunStateHook != nil {
		defer a3RunStateHook(st)
	}
	if ref, cause := a3AdmitSelectorEnv(os.LookupEnv); ref != nil {
		st.rootRefusal = ref
		_ = cause
		return st
	}
	if ref := a3AdmitContext(root, "root"); ref != nil {
		st.rootRefusal = ref
		return st
	}
	st.rootCommon, st.rootClass, st.rootMeta = a3EstablishRootCommon(root, st.spelling)
	return st
}

// a3NewRootMeta builds the run's raw-metadata adapter (test seam: a
// counting decorator over the real adapter).
var a3NewRootMeta = defaultRootMeta

// a3RunStateHook observes each new run state; nil in production.
var a3RunStateHook func(*a3RunState)

// a3AdmitSelectorEnv is D47's selector-env probe. lookup is os.LookupEnv
// in production.
func a3AdmitSelectorEnv(lookup func(string) (string, bool)) (*a3Refusal, *a3Cause) {
	var names []string
	for _, n := range a3SelectorEnv {
		if _, ok := lookup(n); ok {
			names = append(names, n)
		}
	}
	for _, n := range []string{"GIT_CONFIG_GLOBAL", "GIT_CONFIG_SYSTEM"} {
		if v, ok := lookup(n); ok && !filepath.IsAbs(v) {
			names = append(names, n)
		}
	}
	if len(names) > 0 {
		sort.Strings(names)
		return a3SelectionRefusal(names), &a3Cause{reason: a3TokRepositorySelection, probe: "selector-env", context: "root"}
	}
	var rewrite []string
	for _, n := range []string{"GIT_GRAFT_FILE", "GIT_REPLACE_REF_BASE"} {
		if _, ok := lookup(n); ok {
			rewrite = append(rewrite, n)
		}
	}
	if len(rewrite) > 0 {
		return a3ReplacedRefusal(strings.Join(rewrite, ", ")), &a3Cause{reason: a3TokReplacedHistory, probe: "rewrite-env", context: "root"}
	}
	return nil, nil
}

func a3SelectionRefusal(names []string) *a3Refusal {
	return &a3Refusal{token: a3TokRepositorySelection, detail: "unsupported Git repository selection: " + strings.Join(names, ", ") +
		"; historical closure was not attempted; re-run verify with ordinary repository discovery and without these overrides"}
}

func a3ReplacedRefusal(mechanism string) *a3Refusal {
	return &a3Refusal{token: a3TokReplacedHistory, detail: mechanism +
		"; historical closure cannot prove anything about replaced or grafted history; re-run verify in a clone without replace refs or grafts"}
}

// a3AdmitContext runs D47's config and rewrite probes in one cwd.
func a3AdmitContext(dir, label string) *a3Refusal {
	names, _, err := gitutil.ConfigSelectionNames(dir)
	if err != nil {
		return a3Refuse(a3TokQueryFailed, "config-names@%s", label)
	}
	var bad []string
	seen := map[string]bool{}
	for _, n := range names {
		if n.Name == "core.worktree" || (n.Name == "core.bare" && (n.Scope == "command" || n.Scope == "global" || n.Scope == "system")) {
			if !seen[n.Name] {
				seen[n.Name] = true
				bad = append(bad, n.Name)
			}
		}
	}
	if len(bad) > 0 {
		sort.Strings(bad)
		return a3SelectionRefusal(bad)
	}
	present, _, err := gitutil.ReplaceRefsPresent(dir)
	if err != nil {
		return a3Refuse(a3TokQueryFailed, "replace-refs@%s", label)
	}
	if present {
		return a3ReplacedRefusal("refs/replace/")
	}
	grafts, _, err := gitutil.GraftsPath(dir)
	if err != nil {
		return a3Refuse(a3TokQueryFailed, "grafts-path@%s", label)
	}
	if _, serr := os.Lstat(grafts); serr == nil {
		return a3ReplacedRefusal("the grafts file")
	} else if !os.IsNotExist(serr) {
		return a3Refuse(a3TokQueryFailed, "grafts-stat@%s", label)
	}
	return nil
}

// a3CauseFromRefusal maps a context admission refusal to its D53 cause.
func a3CauseFromRefusal(r *a3Refusal, label string) a3Cause {
	c := a3Cause{context: label}
	switch r.token {
	case a3TokRepositorySelection:
		c.reason, c.probe = a3TokRepositorySelection, "config-names"
		c.detail = "unsupported repository selection observed (" + strings.TrimSuffix(strings.SplitN(strings.TrimPrefix(r.detail, "unsupported Git repository selection: "), ";", 2)[0], " ") + ", " + label + ")"
	case a3TokReplacedHistory:
		c.reason = a3TokReplacedHistory
		mech := strings.SplitN(r.detail, ";", 2)[0]
		switch mech {
		case "refs/replace/":
			c.probe = "replace-refs"
		case "the grafts file":
			c.probe = "grafts-stat"
		default:
			c.probe = "rewrite-env"
		}
		c.detail = "replace refs or grafts appeared (" + mech + ")"
	default:
		c.reason = a3TokQueryFailed
		c.probe = strings.SplitN(r.detail, "@", 2)[0]
		c.detail = "historical closure revalidation probe failed (" + c.probe + ", query-failed, " + label + ")"
	}
	return c
}

// ── Lexical stage (D48) ──────────────────────────────────────────────────

// a3PathTuple is one D48 (slug, source-kind, raw path) tuple.
type a3PathTuple struct {
	slug   string
	kind   string // footprint, patch, recipe-op, touch, x-patch
	path   string
	ops    []string // distinct recipe op types, sorted
	commit string   // touch only
}

var a3KindOrder = map[string]int{"footprint": 0, "patch": 1, "recipe-op": 2, "touch": 3, "x-patch": 4}

func a3TupleLess(a, b a3PathTuple) bool {
	if a.slug != b.slug {
		return a.slug < b.slug
	}
	if a.kind != b.kind {
		return a3KindOrder[a.kind] < a3KindOrder[b.kind]
	}
	return a.path < b.path
}

// a3Quote is D48's byte-exact ASCII C-quoting.
func a3Quote(p string) string {
	var b strings.Builder
	b.WriteByte('"')
	for i := 0; i < len(p); i++ {
		c := p[i]
		switch {
		case c == '"':
			b.WriteString(`\"`)
		case c == '\\':
			b.WriteString(`\\`)
		case c >= 0x20 && c <= 0x7e:
			b.WriteByte(c)
		default:
			fmt.Fprintf(&b, "\\%03o", c)
		}
	}
	b.WriteByte('"')
	return b.String()
}

func a3NonASCII(p string) bool {
	for i := 0; i < len(p); i++ {
		if p[i] > 0x7f {
			return true
		}
	}
	return false
}

func a3NonCanonical(p string) bool {
	if strings.IndexByte(p, 0) >= 0 || strings.HasPrefix(p, ":") || strings.HasPrefix(p, "/") ||
		strings.HasPrefix(p, "./") || strings.HasSuffix(p, "/") {
		return true
	}
	for _, seg := range strings.Split(p, "/") {
		if seg == "" || seg == "." || seg == ".." {
			return true
		}
	}
	return false
}

// a3Fold is D48's fold: ASCII lower-case, then trailing '.' and ' ' removed.
func a3Fold(x string) string {
	b := []byte(x)
	for i, c := range b {
		if c >= 'A' && c <= 'Z' {
			b[i] = c + 32
		}
	}
	return strings.TrimRight(string(b), ". ")
}

var a3DeviceNames = map[string]bool{"CON": true, "PRN": true, "AUX": true, "NUL": true, "CONIN$": true, "CONOUT$": true}

func init() {
	for i := 0; i <= 9; i++ {
		a3DeviceNames["COM"+strconv.Itoa(i)] = true
		a3DeviceNames["LPT"+strconv.Itoa(i)] = true
	}
}

// a3PlatformSpelling is check (c) for one component.
func a3PlatformSpelling(c string) bool {
	if strings.ContainsAny(c, `\:`) && !a3Mut("c-separator") {
		return true
	}
	if (strings.HasSuffix(c, ".") || strings.HasSuffix(c, " ")) && !a3Mut("c-trailing-dot-space") {
		return true
	}
	for i := 0; i+1 < len(c) && !a3Mut("c-tilde-digit"); i++ {
		if c[i] == '~' && c[i+1] >= '0' && c[i+1] <= '9' {
			return true
		}
	}
	base := c
	if i := strings.IndexByte(base, '.'); i >= 0 {
		base = base[:i]
	}
	base = strings.TrimRight(base, " ")
	if a3DeviceNames[strings.ToUpper(base)] && !a3Mut("c-dos-device") {
		return true
	}
	return a3Fold(c) == ".git" && !a3Mut("c-dot-git")
}

func a3LexDetail(t a3PathTuple) string {
	d := t.slug + " " + t.kind + " " + a3Quote(t.path)
	if t.kind == "touch" && t.commit != "" {
		d += " at " + t.commit
	}
	return d
}

// a3LexicalCheck runs the ordered lexical stage over tuples: per path the
// two predicates, then (c), then (e) collision across the whole set.
// Tuples are checked in D48 order; the first bad tuple wins.
func a3LexicalCheck(tuples []a3PathTuple) *a3Refusal {
	sorted := append([]a3PathTuple(nil), tuples...)
	sort.SliceStable(sorted, func(i, j int) bool { return a3TupleLess(sorted[i], sorted[j]) })
	for _, t := range sorted {
		if a3Mut("per-path-precedence") {
			for _, c := range strings.Split(t.path, "/") {
				if a3PlatformSpelling(c) {
					return a3Refuse(a3TokPathAliasHazard, "A3 requires alias-free dependency paths: platform-spelling: %s in lexical", a3LexDetail(t))
				}
			}
		}
		if a3NonASCII(t.path) {
			return a3Refuse(a3TokNonASCIIPath, "A3 requires ASCII dependency paths: %s", a3LexDetail(t))
		}
		if a3NonCanonical(t.path) {
			return a3Refuse(a3TokNonCanonicalPath, "A3 requires canonical repository-relative dependency paths: %s", a3LexDetail(t))
		}
		for _, c := range strings.Split(t.path, "/") {
			if a3PlatformSpelling(c) {
				return a3Refuse(a3TokPathAliasHazard, "A3 requires alias-free dependency paths: platform-spelling: %s in lexical", a3LexDetail(t))
			}
		}
	}
	// (e) dependency-collision over deduplicated byte strings; the first
	// colliding tuple in D48 order is reported against the smallest
	// colliding tuple of another path (the bytewise-larger tuple).
	var firsts []a3PathTuple
	seen := map[string]bool{}
	for _, t := range sorted {
		if !seen[t.path] {
			seen[t.path] = true
			firsts = append(firsts, t)
		}
	}
	for i := range firsts {
		for j := i + 1; j < len(firsts); j++ {
			if a3Collide(firsts[i].path, firsts[j].path) {
				o := firsts[j]
				return a3Refuse(a3TokPathAliasHazard, "A3 requires alias-free dependency paths: dependency-collision: %s in lexical; conflicts with %s %s %s",
					a3LexDetail(firsts[i]), o.slug, o.kind, a3Quote(o.path))
			}
		}
	}
	return nil
}

// a3Collide reports two byte-distinct paths that share byte-equal
// components up to depth k and at depth k differ but fold equal.
func a3Collide(a, b string) bool {
	if a == b || a3Mut("e-dependency-collision") {
		return false
	}
	as, bs := strings.Split(a, "/"), strings.Split(b, "/")
	for k := 0; k < len(as) && k < len(bs); k++ {
		if as[k] == bs[k] {
			continue
		}
		return a3Fold(as[k]) == a3Fold(bs[k])
	}
	return false
}

// ── Report envelope (D48) ────────────────────────────────────────────────

// a3Envelope is the cached `(T, overlap-enabled)` path admission.
type a3Envelope struct {
	lexical   []a3PathTuple
	execution []a3PathTuple
	members   []string
	refusal   *a3Refusal
	// lexicalVeto is AE3's Domain rule: a tuple failed the lexical stage.
	lexicalVeto bool
}

// a3BuildEnvelope collects T's effective closure (and, when overlap is
// enabled, every potential E2 candidate and its closure).
func a3BuildEnvelope(ctx *verifyRunContext, target string, overlap bool) *a3Envelope {
	key := target + "\x00" + strconv.FormatBool(overlap)
	if e, ok := ctx.a3.envelopeCache[key]; ok {
		return e
	}
	env := &a3Envelope{}
	ctx.a3.envelopeCache[key] = env
	roots := []string{target}
	if overlap {
		var targetPaths []string
		if e := ctx.inv.Entry(target); e != nil {
			targetPaths, _ = gitutil.PathsAffectedByPatchStrict(string(e.Patch.Bytes))
		}
		for _, slug := range chainSlugs(hardDescendantChains(ctx, target)) {
			e := ctx.inv.Entry(slug)
			if e == nil || e.Err != nil || e.Patch.Err != nil {
				roots = append(roots, slug)
				continue
			}
			if e.Patch.Presence != PresenceNonEmpty {
				continue
			}
			ps, err := gitutil.PathsAffectedByPatchStrict(string(e.Patch.Bytes))
			candidate := err != nil
			for _, p := range ps {
				if containsStr(targetPaths, p) {
					candidate = true
					break
				}
			}
			if candidate {
				roots = append(roots, slug)
			}
		}
	}
	set := map[string]bool{}
	allFeatures := ctx.inv.Statuses()
	for _, r := range roots {
		queue := []string{r}
		for len(queue) > 0 {
			cur := queue[0]
			queue = queue[1:]
			if set[cur] {
				continue
			}
			if cur != r {
				if _, superseded := isFeatureSupersededIn(allFeatures, cur); superseded {
					continue
				}
			}
			set[cur] = true
			e := ctx.inv.Entry(cur)
			if e == nil || e.Err != nil || e.Status == nil {
				continue
			}
			queue = append(queue, depSlugsHard(e.Status.DependsOn)...)
		}
	}
	for s := range set {
		env.members = append(env.members, s)
	}
	sort.Strings(env.members)
	var tuples []a3PathTuple
	for _, s := range env.members {
		e := ctx.inv.Entry(s)
		if e == nil || e.Err != nil || e.Status == nil {
			if env.refusal == nil {
				env.refusal = a3Refuse(a3TokQueryFailed, "%s status could not be read for the path envelope", s)
			}
			continue
		}
		if e.Patch.Err != nil {
			if env.refusal == nil {
				env.refusal = a3Refuse(a3TokQueryFailed, "%s post-apply.patch could not be read for the path envelope", s)
			}
			continue
		}
		if e.Patch.Presence == PresenceNonEmpty {
			files, ferr := gitutil.FilesInPatchStrict(string(e.Patch.Bytes))
			paths, perr := gitutil.PathsAffectedByPatchStrict(string(e.Patch.Bytes))
			if ferr != nil || perr != nil {
				if env.refusal == nil {
					env.refusal = a3Refuse(a3TokQueryFailed, "%s post-apply.patch strict parser failed for the path envelope", s)
				}
				continue
			}
			seen := map[string]bool{}
			for _, p := range append(files, paths...) {
				if !seen[p] {
					seen[p] = true
					tuples = append(tuples, a3PathTuple{slug: s, kind: "patch", path: p})
				}
			}
		}
		if e.Recipe.Presence != PresenceAbsent {
			if e.Recipe.Err != nil {
				if env.refusal == nil {
					env.refusal = a3Refuse(a3TokQueryFailed, "%s apply-recipe.json could not be read for the path envelope", s)
				}
				continue
			}
			r, ok := e.ParsedRecipe()
			if !ok {
				if env.refusal == nil {
					env.refusal = a3Refuse(a3TokQueryFailed, "%s apply-recipe.json parser failed for the path envelope", s)
				}
				continue
			}
			ops := map[string]map[string]bool{}
			var order []string
			for _, op := range r.Operations {
				if ops[op.Path] == nil {
					ops[op.Path] = map[string]bool{}
					order = append(order, op.Path)
				}
				ops[op.Path][op.Type] = true
			}
			for _, p := range order {
				var types []string
				for t := range ops[p] {
					types = append(types, t)
				}
				sort.Strings(types)
				tuples = append(tuples, a3PathTuple{slug: s, kind: "recipe-op", path: p, ops: types})
			}
		}
	}
	sort.SliceStable(tuples, func(i, j int) bool { return a3TupleLess(tuples[i], tuples[j]) })
	env.lexical = tuples
	env.execution = tuples
	lex := a3LexicalCheck(tuples)
	env.lexicalVeto = lex != nil
	if env.refusal == nil {
		env.refusal = lex
	}
	return env
}

// ── Commit index and walk (D47) ──────────────────────────────────────────

func (ctx *verifyRunContext) a3CommitIndex() map[string]*gitutil.CommitRecord {
	if ctx.a3.commitIndex == nil {
		ctx.a3.commitIndex = map[string]*gitutil.CommitRecord{}
		for i := range ctx.commits {
			ctx.a3.commitIndex[ctx.commits[i].SHA] = &ctx.commits[i]
		}
	}
	return ctx.a3.commitIndex
}

// a3Walk walks first parents from A to M's landing L (the first commit in
// E). It returns L and R (oldest first) as (C, P) pairs.
func a3Walk(ctx *verifyRunContext, anchor, member string, attestations []string) (string, [][2]string, *a3Refusal) {
	l, _, r, ref := a3WalkStart(ctx, anchor, member, attestations, "")
	return l, r, ref
}

// a3WalkStart is a3Walk with D61's requested start S: when S is set the
// walk stops only at S, and every other member of E met before it is an
// ordinary commit of R. It also returns D, the first member of E met.
func a3WalkStart(ctx *verifyRunContext, anchor, member string, attestations []string, start string) (string, string, [][2]string, *a3Refusal) {
	idx := ctx.a3CommitIndex()
	opts := ctx.a3Opts()
	inE := map[string]bool{}
	for _, a := range attestations {
		inE[a] = true
	}
	var w [][2]string
	c, dflt := anchor, ""
	for {
		if inE[c] && dflt == "" {
			dflt = c
		}
		if start == "" && inE[c] || start != "" && c == start {
			break
		}
		rec, ok := idx[c]
		if !ok {
			return "", "", nil, a3Refuse(a3TokNotFirstParent, "commit %s was not enumerated from the captured HEAD", c)
		}
		if ctx.facts.ShallowBoundary[c] {
			return "", "", nil, a3Refuse(a3TokShallowBoundary, "commit %s has hidden parents; run git fetch --deepen=<n> or git fetch --unshallow and re-run verify", c)
		}
		switch len(rec.Parents) {
		case 0:
			if ctx.facts.Shallow {
				return "", "", nil, a3Refuse(a3TokShallowBoundary, "commit %s has hidden parents; run git fetch --deepen=<n> or git fetch --unshallow and re-run verify", c)
			}
			return "", "", nil, a3Refuse(a3TokNotFirstParent, "the root commit %s was reached before a landing of %s", c, member)
		case 1:
		default:
			return "", "", nil, a3Refuse(a3TokMergeInRange, "commit %s is a merge with %d parents", c, len(rec.Parents))
		}
		w = append(w, [2]string{c, rec.Parents[0]})
		if len(w) > opts.walk {
			suffix := a3LimitSuffix(opts.walkGiven, ClosureWalkLimitFlag)
			if start != "" {
				return "", "", nil, a3Refuse(a3TokWalkBound, "more than %d commits from %s back to the requested landing %s of %s%s", opts.walk, anchor, start, member, suffix)
			}
			return "", "", nil, a3Refuse(a3TokWalkBound, "more than %d commits from %s back to a landing of %s%s", opts.walk, anchor, member, suffix)
		}
		c = rec.Parents[0]
	}
	r := make([][2]string, len(w))
	for i := range w {
		r[i] = w[len(w)-1-i]
	}
	return c, dflt, r, nil
}

// ── Footprint (D48) ──────────────────────────────────────────────────────

// a3Footprint admits the member patch and returns its sorted footprint;
// a3FootprintLimited applies the run's footprint limit to it.
func a3Footprint(patch []byte) ([]string, *a3Refusal) {
	effects, err := gitutil.NormalizePatchEffects(string(patch))
	if err != nil {
		return nil, a3Refuse(a3TokUnsupportedMemberPatch, "the member patch cannot be parsed")
	}
	for _, e := range effects {
		switch e.ChangeKind {
		case gitutil.ChangeKindRename, gitutil.ChangeKindCopy:
			return nil, a3Refuse(a3TokUnsupportedMemberPatch, "%s: %s", a3Quote(e.Path), e.ChangeKind)
		}
		if e.ContentKind == gitutil.ContentKindBinary {
			return nil, a3Refuse(a3TokUnsupportedMemberPatch, "%s: binary", a3Quote(e.Path))
		}
	}
	f, err := gitutil.PathsAffectedByPatchStrict(string(patch))
	if err != nil {
		return nil, a3Refuse(a3TokUnsupportedMemberPatch, "the member patch cannot be parsed")
	}
	if len(f) == 0 {
		return nil, a3Refuse(a3TokUnsupportedMemberPatch, "the member patch names no path")
	}
	sort.Strings(f)
	return f, nil
}

// a3FootprintLimited is a3Footprint under the run's effective footprint
// limit (D59).
func a3FootprintLimited(patch []byte, opts a3Options) ([]string, *a3Refusal) {
	f, ref := a3Footprint(patch)
	if ref != nil {
		return nil, ref
	}
	if len(f) > opts.footprint {
		return nil, a3Refuse(a3TokFootprintBound, "%d paths exceed the limit %d%s", len(f), opts.footprint, a3LimitSuffix(opts.footprintGiven, ClosureFootprintLimitFlag))
	}
	return f, nil
}

// ── Touch (D49) ──────────────────────────────────────────────────────────

// a3Touch runs and classifies D49's touch query. It returns the touching
// commits in R order with their first touched footprint path.
func a3Touch(ctx *verifyRunContext, member, landing, anchor string, r [][2]string, footprint []string, lex []a3PathTuple) ([][2]string, map[string]string, []a3PathTuple, *a3Refusal) {
	if len(r) == 0 {
		return nil, nil, nil, a3Refuse(a3TokFootprintUnchanged, "no commit from %s to %s changed %s's paths, so the block is outside them", landing, anchor, member)
	}
	res := a3DiffTreeTouches(ctx.root, r, footprint)
	if !res.Ran || res.ExitCode != 0 {
		if gitutil.IsMissingObjectError(res.Stderr) {
			return nil, nil, nil, a3Refuse(a3TokObjectMissing, "diff-tree could not read a commit between %s and %s; run git fetch --refetch", landing, anchor)
		}
		return nil, nil, nil, a3Refuse(a3TokQueryFailed, "diff-tree exited %d", res.ExitCode)
	}
	order := make([]string, len(r))
	for i, p := range r {
		order[i] = p[0]
	}
	recs, err := gitutil.ParseDiffTreeTouches(res.Stdout, order, footprint)
	if err != nil {
		return nil, nil, nil, a3Refuse(a3TokQueryFailed, "diff-tree output parse failed")
	}
	// Classify in R order and, within one commit, in bytewise path order,
	// so diff.orderFile cannot change which record a refusal names (D49).
	// The parser already guarantees R order across headers.
	a3SortTouchRecords(recs)
	inF := map[string]bool{}
	for _, f := range footprint {
		inF[f] = true
	}
	var touchTuples []a3PathTuple
	for _, rec := range recs {
		touchTuples = append(touchTuples, a3PathTuple{slug: member, kind: "touch", path: rec.Path, commit: rec.Commit})
	}
	// Raw touch paths pass the lexical stage before classification.
	for _, t := range touchTuples {
		if ref := a3LexicalCheck([]a3PathTuple{t}); ref != nil {
			return nil, nil, nil, ref
		}
	}
	if ref := a3LexicalCheck(append(append([]a3PathTuple(nil), lex...), touchTuples...)); ref != nil {
		return nil, nil, nil, ref
	}
	firstPath := map[string]string{}
	var touching [][2]string
	parentOf := map[string]string{}
	for _, p := range r {
		parentOf[p[0]] = p[1]
	}
	// A footprint file replaced by a directory yields its own record
	// (bytewise first) plus child records; A5-T29 names it "became a
	// directory".
	becameDir := map[[2]string]bool{}
	for _, rec := range recs {
		if !inF[rec.Path] {
			becameDir[[2]string{rec.Commit, a3ParentInF(rec.Path, footprint)}] = true
		}
	}
	for _, rec := range recs {
		if inF[rec.Path] && becameDir[[2]string{rec.Commit, rec.Path}] {
			return nil, nil, nil, a3Refuse(a3TokUnsupportedFootprintChange, "footprint path %s became a directory at %s",
				a3Quote(rec.Path), rec.Commit)
		}
		if !inF[rec.Path] {
			return nil, nil, nil, a3Refuse(a3TokUnsupportedFootprintChange, "footprint path %s became a directory at %s",
				a3Quote(a3ParentInF(rec.Path, footprint)), rec.Commit)
		}
		ok := rec.Status == "M" && rec.OldMode == rec.NewMode && (rec.NewMode == "100644" || rec.NewMode == "100755")
		if !ok {
			return nil, nil, nil, a3Refuse(a3TokUnsupportedFootprintChange, "%s changes %s with status %s and modes %s -> %s",
				rec.Commit, a3Quote(rec.Path), rec.Status, rec.OldMode, rec.NewMode)
		}
		if _, seen := firstPath[rec.Commit]; !seen {
			firstPath[rec.Commit] = rec.Path
			touching = append(touching, [2]string{rec.Commit, parentOf[rec.Commit]})
		}
	}
	if len(touching) == 0 {
		return nil, nil, nil, a3Refuse(a3TokFootprintUnchanged, "no commit from %s to %s changed %s's paths, so the block is outside them", landing, anchor, member)
	}
	if opts := ctx.a3Opts(); len(touching) > opts.touching {
		return nil, nil, nil, a3Refuse(a3TokLandingsBound, "%d touching commits exceed the limit %d%s", len(touching), opts.touching, a3LimitSuffix(opts.touchingGiven, ClosureTouchingLimitFlag))
	}
	return touching, firstPath, touchTuples, nil
}

// a3DiffTreeTouches is the touch query; tests substitute it to present
// records in a non-bytewise order.
var a3DiffTreeTouches = gitutil.DiffTreeTouches

// a3SortTouchRecords orders records within each commit bytewise by path,
// keeping the (already validated) commit order.
func a3SortTouchRecords(recs []gitutil.DiffTreeRecord) {
	start := 0
	for i := 1; i <= len(recs); i++ {
		if i == len(recs) || recs[i].Commit != recs[start].Commit {
			grp := recs[start:i]
			sort.SliceStable(grp, func(x, y int) bool {
				if a3Mut("raw-record-order") {
					return false
				}
				return grp[x].Path < grp[y].Path
			})
			start = i
		}
	}
}

func a3ParentInF(p string, footprint []string) string {
	for _, f := range footprint {
		if strings.HasPrefix(p, f+"/") {
			return f
		}
	}
	return p
}

// ── D50 ──────────────────────────────────────────────────────────────────

// closureEvidence is D50's private evidence accessor: a value memo filled
// from classifyEvidenceUncached, handed out as deep copies.
func (ctx *verifyRunContext) closureEvidence(slug string) *landingEvidenceResult {
	if v, ok := ctx.a3.evidenceMemo[slug]; ok {
		return cloneEvidenceMemo(map[string]*landingEvidenceResult{slug: v})[slug]
	}
	res := ctx.classifyEvidenceUncached(slug)
	ctx.a3.evidenceMemo[slug] = cloneEvidenceMemo(map[string]*landingEvidenceResult{slug: res})[slug]
	return cloneEvidenceMemo(map[string]*landingEvidenceResult{slug: res})[slug]
}

func a3ExplainCommit(ctx *verifyRunContext, target, member, commit, parent string, footprint []string, firstPath string, lex *[]a3PathTuple) (string, *a3Refusal) {
	rec := ctx.a3CommitIndex()[commit]
	if rec == nil {
		return "", a3Refuse(a3TokUnexplainedCommit, "%s was not enumerated", commit)
	}
	parsed := rec.TrailerValues(gitutil.TrailerFeature)
	raw := gitutil.RawBodyTrailerKeyCount(rec.RawBody, gitutil.TrailerFeature)
	switch {
	case len(parsed) == 0 && raw == 0:
		return "", a3Refuse(a3TokUnexplainedCommit, "%s changes %s and carries no Tpatch-Feature trailer", commit, a3Quote(firstPath))
	case len(parsed) > 1 || raw > 1:
		return "", a3Refuse(a3TokMultipleAttestations, "%s", commit)
	case len(parsed) != 1 || raw != 1:
		return "", a3Refuse(a3TokExplainingEvidence, "%s carries %d parsed and %d raw Tpatch-Feature lines", commit, len(parsed), raw)
	}
	x := parsed[0]
	if x == member || x == target {
		return x, a3Refuse(a3TokSelfLanding, "%s lands %s", commit, x)
	}
	entry := ctx.inv.Entry(x)
	if entry == nil || entry.Err != nil || entry.Status == nil {
		return x, a3Refuse(a3TokExplainingEvidence, "%s names %s, which is not a readable recorded feature", commit, x)
	}
	if entry.Patch.Err != nil || entry.Patch.Presence != PresenceNonEmpty {
		return x, a3Refuse(a3TokExplainingEvidence, "%s names %s, whose canonical patch is absent", commit, x)
	}
	px, perr := gitutil.PathsAffectedByPatchStrict(string(entry.Patch.Bytes))
	if perr != nil {
		return x, a3Refuse(a3TokExplainingPatch, "%s, %s: cannot be parsed", commit, x)
	}
	if _, ferr := gitutil.FilesInPatchStrict(string(entry.Patch.Bytes)); ferr != nil {
		return x, a3Refuse(a3TokExplainingPatch, "%s, %s: cannot be parsed", commit, x)
	}
	var xt []a3PathTuple
	for _, p := range px {
		xt = append(xt, a3PathTuple{slug: x, kind: "x-patch", path: p})
	}
	if ref := a3LexicalCheck(append(append([]a3PathTuple(nil), *lex...), xt...)); ref != nil {
		return x, ref
	}
	*lex = append(*lex, xt...)
	// Exact-only prefilter.
	exp := expectedAttestationTrailers(entry)
	count := 0
	for i := range ctx.commits {
		c := ctx.commits[i]
		if len(c.Parents) != 1 {
			continue
		}
		vals := c.TrailerValues(gitutil.TrailerFeature)
		if len(vals) == 1 && vals[0] == x && exp.exact(c) {
			count++
		}
	}
	if count != 1 {
		return x, a3Refuse(a3TokExplainingEvidence, "%s, %s: %d matching attestations", commit, x, count)
	}
	ev := ctx.closureEvidence(x)
	if ev.Evidence.State != EvidenceExact || ev.ArtifactsAbsent || ev.Evidence.AttestationCommit != commit {
		return x, a3Refuse(a3TokExplainingEvidence, "%s, %s: evidence %s at %s", commit, x, ev.Evidence.State, ev.Evidence.AttestationCommit)
	}
	switch st := entry.Status.State; {
	case st == store.StateApplied || st == store.StateActive:
	case st == store.StateUpstreamMerged && ctx.a3Opts().allowUpstreamMerged:
		// D62: admitted only with a consistent retirement record, read
		// from the run inventory's captured status.
		if !a3RetirementConfirmed(entry.Status) && !a3Mut("a6-um-state-only") {
			return x, a3Refuse(a3TokExplainingState, "%s, %s: state upstream_merged without confirmed retirement", commit, x)
		}
	default:
		return x, a3Refuse(a3TokExplainingState, "%s, %s: state %s", commit, x, entry.Status.State)
	}
	if d := overlapMemberBinding(ctx, x, nil); d != "" {
		return x, a3Refuse(a3TokExplainingGeneration, "%s, %s: %s", commit, x, d)
	}
	if opts := ctx.a3Opts(); len(px) > opts.xpaths {
		return x, a3Refuse(a3TokExplainingPatch, "%s, %s: %d paths exceed the limit %d%s", commit, x, len(px), opts.xpaths, a3LimitSuffix(opts.xpGiven, ClosureExplainingPathsLimitFlag))
	}
	// Step 6: temp-index proof.
	ti, err := ctx.newTempIndex()
	if err != nil {
		return x, a3Refuse(a3TokQueryFailed, "temporary index could not be created")
	}
	defer func() { _ = ti.Close() }()
	if err := ti.ReadTree(parent); err != nil {
		if gitutil.IsMissingObjectError(err.Error()) {
			return x, a3Refuse(a3TokObjectMissing, "%s could not be read; run git fetch --refetch", parent)
		}
		return x, a3Refuse(a3TokQueryFailed, "read-tree failed")
	}
	patchPath, cleanup, err := ctx.stageCapturedPatch(entry.Patch.Bytes)
	if err != nil {
		return x, a3Refuse(a3TokQueryFailed, "patch staging failed")
	}
	defer cleanup()
	ap := ti.ApplyCached(patchPath, nil)
	if !ap.OK {
		if gitutil.IsMissingObjectError(ap.Stderr) {
			return x, a3Refuse(a3TokObjectMissing, "%s could not be read; run git fetch --refetch", parent)
		}
		if gitutil.ApplyProbeAnswered(ap.ExitCode, ap.OK, ap.Stderr) {
			return x, a3Refuse(a3TokUnexplainedCommit, "%s changes %s; %s's recorded patch does not apply to %s", commit, a3Quote(firstPath), x, parent)
		}
		return x, a3Refuse(a3TokQueryFailed, "apply exited %d", ap.ExitCode)
	}
	set := map[string]bool{}
	for _, p := range footprint {
		set[p] = true
	}
	for _, p := range px {
		set[p] = true
	}
	paths := make([]string, 0, len(set))
	for p := range set {
		paths = append(paths, p)
	}
	sort.Strings(paths)
	dc := ti.DiffCachedQuiet(commit, paths)
	if !dc.Answered {
		if gitutil.IsMissingObjectError(dc.Stderr) {
			return x, a3Refuse(a3TokObjectMissing, "%s could not be read; run git fetch --refetch", commit)
		}
		return x, a3Refuse(a3TokQueryFailed, "diff-index exited %d", dc.ExitCode)
	}
	if !dc.Equal {
		return x, a3Refuse(a3TokUnexplainedCommit, "%s changes %s; it differs from %s plus %s's recorded patch on %s's or %s's paths", commit, a3Quote(firstPath), parent, x, member, x)
	}
	return x, nil
}

// a3Prove computes (or reuses) the immutable proof content for (T, M, A).
func a3Prove(ctx *verifyRunContext, target, member string, entry *inventoryEntry, anchor string, attestations []string, envLex []a3PathTuple) *closureProof {
	key := a3ProofKey{target: target, member: member, anchor: anchor, policy: "alias-v2", envDigest: a3TupleDigest(envLex),
		options: ctx.a3Opts().memoKey(member)}
	if p, ok := ctx.a3.closureMemo[key]; ok {
		return p.clone()
	}
	p := &closureProof{}
	p.refusal = a3ProveUncached(ctx, target, member, entry, anchor, attestations, envLex, p)
	ctx.a3.closureMemo[key] = p.clone()
	return p
}

func a3ProveUncached(ctx *verifyRunContext, target, member string, entry *inventoryEntry, anchor string, attestations []string, envLex []a3PathTuple, p *closureProof) *a3Refusal {
	opts := ctx.a3Opts()
	footprint, ref := a3FootprintLimited(entry.Patch.Bytes, opts)
	if ref != nil {
		return ref
	}
	var ft []a3PathTuple
	for _, f := range footprint {
		ft = append(ft, a3PathTuple{slug: member, kind: "footprint", path: f})
	}
	lex := append(append([]a3PathTuple(nil), envLex...), ft...)
	if ref := a3LexicalCheck(lex); ref != nil {
		return ref
	}
	// D61: a requested start is checked for eligibility and reachability
	// before the walk, which then stops only at it.
	reqStart := opts.starts[member]
	if reqStart != "" {
		eligible := false
		for _, a := range attestations {
			eligible = eligible || a == reqStart
		}
		switch {
		case eligible:
		case a3Mut("a6-start-ineligible-default"):
			reqStart = ""
		default:
			return a3Refuse(a3TokWalkStartIneligible, "%s is not an exact landing of %s reachable from the captured HEAD", reqStart, member)
		}
		if reqStart != "" && !a3Mut("a6-no-precheck") {
			if ref := a3StartPrecheck(ctx, anchor, member, reqStart); ref != nil {
				return ref
			}
		}
	}
	landing, dflt, r, ref := a3WalkStart(ctx, anchor, member, attestations, reqStart)
	if ref != nil {
		return ref
	}
	start := ctx.runLadder(landing, entry.Patch.Bytes)
	switch {
	case start.MissingObject:
		return a3Refuse(a3TokObjectMissing, "%s could not be read; run git fetch --refetch", landing)
	case start.Err != nil:
		return a3Refuse(a3TokQueryFailed, "the start ladder at %s could not run", landing)
	case start.Result != CurrentMaterializedClean:
		return a3Refuse(a3TokStartNotClean, "%s: %s", landing, start.Result)
	}
	touching, firstPath, touchTuples, ref := a3Touch(ctx, member, landing, anchor, r, footprint, lex)
	if ref != nil {
		return ref
	}
	lex = append(lex, touchTuples...)
	expl := VerifyClosureExplanation{Member: member, MemberLandingCommit: landing, CommitsWalked: len(r)}
	if reqStart != "" && !a3Mut("a6-omit-default-start") {
		expl.DefaultStartCommit = dflt
	}
	for _, tc := range touching {
		x, ref := a3ExplainCommit(ctx, target, member, tc[0], tc[1], footprint, firstPath[tc[0]], &lex)
		if ref != nil {
			return ref
		}
		l := VerifyClosureLanding{Slug: x, Commit: tc[0]}
		if e := ctx.inv.Entry(x); e != nil && e.Status != nil && e.Status.State == store.StateUpstreamMerged {
			l.State = string(store.StateUpstreamMerged)
		}
		expl.Landings = append(expl.Landings, l)
	}
	p.explanation = expl
	p.lexTuples = lex[len(envLex):]
	return nil
}

// ── Trigger (D46) ────────────────────────────────────────────────────────

// a3Trigger is called from arbitrateClosure when a landed member's ladder
// blocks at the anchor in landed mode and D42 found a landing in history.
// It returns nil and the explanation when M may be provisionally
// skipped, or the refusal.
func a3Trigger(in anchoredInput, member string, entry *inventoryEntry, anchor string, attestations []string) (*VerifyClosureExplanation, *a3Refusal) {
	ctx := in.ctx
	st := ctx.a3
	ex := ctx.a3Exec
	if st == nil || ex == nil {
		return nil, a3Refuse(a3TokQueryFailed, "historical closure is unavailable in this run")
	}
	ex.triggered = true
	if !ex.g1Passed && ex.alloc != nil && ex.alloc.admissionRef != nil {
		return nil, ex.alloc.admissionRef
	}
	if st.latch != nil {
		return nil, st.latchRefusal()
	}
	if st.rootRefusal != nil {
		return nil, st.rootRefusal
	}
	if ex.env == nil {
		return nil, a3Refuse(a3TokQueryFailed, "path envelope was not built")
	}
	if ex.env.refusal != nil {
		return nil, ex.env.refusal
	}
	if ref := ex.alloc.admissionRefusal(); ref != nil {
		return nil, ref
	}
	// G1: shadow-base and member anchors recorded so far, then W1.
	if !ex.g1Passed {
		if ref := a3GateG1(ctx, ex); ref != nil {
			return nil, ref
		}
		ex.g1Passed = true
	} else if ref := a3MemberAnchorChecks(ctx, ex); ref != nil {
		return nil, ref
	}
	proof := a3Prove(ctx, in.slug, member, entry, anchor, attestations, ex.env.lexical)
	if proof.refusal != nil {
		return nil, proof.refusal
	}
	if ref := a3UseRecheck(ex, proof); ref != nil {
		return nil, ref
	}
	if st.latch != nil {
		return nil, st.latchRefusal()
	}
	e := proof.explanation
	ex.proofLex = append(ex.proofLex, proof.lexTuples...)
	e.Landings = append([]VerifyClosureLanding(nil), e.Landings...)
	return &e, nil
}

// a3UseRecheck is the lexical recheck at every use of a proof, fresh or
// reused: the envelope, every prior member's proof tuples in this
// execution and this proof's tuples together. Two members' individually
// clean evidence can still collide (D48 (c)/(e)).
func a3UseRecheck(ex *a3Exec, proof *closureProof) *a3Refusal {
	recheck := append(append([]a3PathTuple(nil), ex.env.lexical...), ex.proofLex...)
	if a3Mut("cross-member-lexical") {
		recheck = append([]a3PathTuple(nil), ex.env.lexical...)
	}
	return a3LexicalCheck(append(recheck, proof.lexTuples...))
}

// a3ClosureLandingsEqual is used by tests to compare explanations.
func a3ClosureLandingsEqual(a, b []VerifyClosureLanding) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

var _ = bytes.Equal
