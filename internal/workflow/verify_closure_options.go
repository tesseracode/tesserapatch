package workflow

// ADR-013 Amendment 6 (D58–D63): historical-closure options. A run with
// at least one given option is an option run: it must be `--no-write`,
// it reports schema 1.5 (aggregate 1.1) with `closure_options`, and every
// proof in it reads the options from the run context, never from the
// per-call VerifyOptions, so nested same-run verifies see them too.

import (
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"

	"github.com/tesseracode/tesserapatch/internal/store"
)

// Option-run schema versions (D58). Default runs keep verifySchemaVersion
// and aggregateSchemaVersion byte for byte.
const (
	verifySchemaVersionClosureOptions    = "1.5"
	aggregateSchemaVersionClosureOptions = "1.1"
)

// Ceilings of the four limit options (D59, Q2): hard resource-safety caps.
const (
	ClosureWalkLimitCeiling            = 65536
	ClosureFootprintLimitCeiling       = 4096
	ClosureTouchingLimitCeiling        = 256
	ClosureExplainingPathsLimitCeiling = 4096
)

// Flag names, used in D59's limit suffix and in library errors.
const (
	ClosureWalkLimitFlag            = "closure-walk-limit"
	ClosureFootprintLimitFlag       = "closure-footprint-limit"
	ClosureTouchingLimitFlag        = "closure-touching-limit"
	ClosureExplainingPathsLimitFlag = "closure-explaining-paths-limit"
	ClosureStartFlag                = "closure-start"
	ClosureAllowUpstreamMergedFlag  = "closure-allow-upstream-merged"
)

// ClosureNoWriteMessage is D63's refusal of an option run that would
// persist its verdict.
const ClosureNoWriteMessage = "verify --closure-* options require --no-write: a verdict computed with non-default historical-closure options is not persisted (ADR-013 Amendment 6 D63)"

// ClosureStartWithAllMessage is D61's refusal of a start in `--all` (Q3).
const ClosureStartWithAllMessage = "verify --closure-start cannot be combined with --all"

// ClosureWalkStart is one requested walk start (D61).
type ClosureWalkStart struct {
	Member string
	Commit string
}

// ClosureOptions carries the six options of D58. A zero limit is "not
// given"; AllowUpstreamMergedGiven records an explicit boolean, including
// `=false`. The CLI sets a field exactly when pflag reports the flag as
// changed.
type ClosureOptions struct {
	WalkLimit                int
	FootprintLimit           int
	TouchingLimit            int
	ExplainingPathsLimit     int
	AllowUpstreamMerged      bool
	AllowUpstreamMergedGiven bool
	WalkStarts               []ClosureWalkStart
}

// Given reports whether at least one option was given (an option run).
func (o ClosureOptions) Given() bool {
	return o.WalkLimit != 0 || o.FootprintLimit != 0 || o.TouchingLimit != 0 || o.ExplainingPathsLimit != 0 ||
		o.AllowUpstreamMerged || o.AllowUpstreamMergedGiven || len(o.WalkStarts) != 0
}

// admit is the library half of D61's combination checks and D63's guard.
// It runs before any run context exists, so a refused call starts no Git
// process.
func (o ClosureOptions) admit(noWrite, all bool) error {
	if !o.Given() {
		return nil
	}
	limits := []struct {
		v, ceiling int
		flag       string
	}{
		{o.WalkLimit, ClosureWalkLimitCeiling, ClosureWalkLimitFlag},
		{o.FootprintLimit, ClosureFootprintLimitCeiling, ClosureFootprintLimitFlag},
		{o.TouchingLimit, ClosureTouchingLimitCeiling, ClosureTouchingLimitFlag},
		{o.ExplainingPathsLimit, ClosureExplainingPathsLimitCeiling, ClosureExplainingPathsLimitFlag},
	}
	for _, l := range limits {
		if l.v < 0 || l.v > l.ceiling {
			return fmt.Errorf("verify: --%s must be a decimal integer from 1 to %d", l.flag, l.ceiling)
		}
	}
	seen := map[string]bool{}
	for _, s := range o.WalkStarts {
		if err := ValidateClosureWalkStart(s.Member, s.Commit); err != nil {
			return fmt.Errorf("verify: --%s: %w", ClosureStartFlag, err)
		}
		if seen[s.Member] {
			return fmt.Errorf("verify: --%s: member %s is named more than once", ClosureStartFlag, s.Member)
		}
		seen[s.Member] = true
	}
	if all && len(o.WalkStarts) != 0 {
		return errors.New(ClosureStartWithAllMessage)
	}
	if !noWrite {
		return errors.New(ClosureNoWriteMessage)
	}
	return nil
}

// ParseClosureLimit is D59's limit grammar: ASCII `^[1-9][0-9]*$`, at
// most as many digits as the ceiling, and 1..ceiling.
func ParseClosureLimit(v string, ceiling int) (int, error) {
	ok := v != "" && len(v) <= len(strconv.Itoa(ceiling)) && v[0] >= '1' && v[0] <= '9'
	for i := 0; ok && i < len(v); i++ {
		ok = v[i] >= '0' && v[i] <= '9'
	}
	n := 0
	if ok {
		n, _ = strconv.Atoi(v)
		ok = n >= 1 && n <= ceiling
	}
	if !ok {
		return 0, fmt.Errorf("must be a decimal integer from 1 to %d", ceiling)
	}
	return n, nil
}

// ParseClosureWalkStart is D61's `<member>=<commit>` grammar.
func ParseClosureWalkStart(v string) (ClosureWalkStart, error) {
	if strings.Count(v, "=") != 1 {
		return ClosureWalkStart{}, errors.New("must be <member>=<commit> with exactly one '='")
	}
	member, commit, _ := strings.Cut(v, "=")
	if err := ValidateClosureWalkStart(member, commit); err != nil {
		return ClosureWalkStart{}, err
	}
	return ClosureWalkStart{Member: member, Commit: commit}, nil
}

// ValidateClosureWalkStart checks D61's member and commit shapes: the
// member is a fixed point of store.Slugify and the commit a full
// lowercase object ID. Nothing is resolved; no Git runs.
func ValidateClosureWalkStart(member, commit string) error {
	if member == "" || store.Slugify(member) != member {
		return errors.New("the member must be a feature slug: [a-z0-9] runs joined by single hyphens, at most 60 bytes")
	}
	if !closureFullOID(commit) {
		return errors.New("the commit must be a full 40- or 64-character lowercase hexadecimal object ID")
	}
	return nil
}

func closureFullOID(s string) bool {
	if len(s) != 40 && len(s) != 64 {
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

// a3Options are a run's effective options (D59) with their given bits.
type a3Options struct {
	walk, footprint, touching, xpaths                 int
	walkGiven, footprintGiven, touchingGiven, xpGiven bool
	allowUpstreamMerged                               bool
	starts                                            map[string]string
}

// a3DefaultOptions are the released bounds; a default run uses them.
var a3DefaultOptions = a3Options{walk: a3WalkLimit, footprint: a3FootprintLimit, touching: a3LandingsLimit, xpaths: a3XPatchLimit}

func (o ClosureOptions) resolve() *a3Options {
	r := a3DefaultOptions
	if o.WalkLimit != 0 {
		r.walk, r.walkGiven = o.WalkLimit, true
	}
	if o.FootprintLimit != 0 {
		r.footprint, r.footprintGiven = o.FootprintLimit, true
	}
	if o.TouchingLimit != 0 {
		r.touching, r.touchingGiven = o.TouchingLimit, true
	}
	if o.ExplainingPathsLimit != 0 {
		r.xpaths, r.xpGiven = o.ExplainingPathsLimit, true
	}
	r.allowUpstreamMerged = o.AllowUpstreamMerged
	r.starts = map[string]string{}
	for _, s := range o.WalkStarts {
		r.starts[s.Member] = s.Commit
	}
	return &r
}

// setClosureOptions copies an option run's options into the context. Only
// RunVerify and RunVerifyAll call it, right after newVerifyRunContext.
func (ctx *verifyRunContext) setClosureOptions(o ClosureOptions) {
	if o.Given() {
		ctx.closureOptions = o.resolve()
	}
}

// a3Opts returns the run's effective options.
func (ctx *verifyRunContext) a3Opts() a3Options {
	if ctx.closureOptions != nil {
		return *ctx.closureOptions
	}
	return a3DefaultOptions
}

// memoKey is D60's canonical option component of a3ProofKey.
func (o a3Options) memoKey(member string) string {
	u := 0
	if o.allowUpstreamMerged {
		u = 1
	}
	return fmt.Sprintf("w=%d;f=%d;t=%d;x=%d;u=%d;s=%s", o.walk, o.footprint, o.touching, o.xpaths, u, o.starts[member])
}

// a3LimitSuffix is D59's suffix, present only when that limit was given.
func a3LimitSuffix(given bool, flag string) string {
	if !given && !a3Mut("a6-default-suffix") {
		return ""
	}
	return " (limit set by --" + flag + ")"
}

// VerifyClosureOptions is the report's `closure_options` (D58): every
// effective value, always all six keys.
type VerifyClosureOptions struct {
	WalkLimit            int                      `json:"walk_limit"`
	FootprintLimit       int                      `json:"footprint_limit"`
	TouchingLimit        int                      `json:"touching_limit"`
	ExplainingPathsLimit int                      `json:"explaining_paths_limit"`
	AllowUpstreamMerged  bool                     `json:"allow_upstream_merged"`
	WalkStarts           []VerifyClosureWalkStart `json:"walk_starts"`
}

// VerifyClosureWalkStart is one `walk_starts` entry.
type VerifyClosureWalkStart struct {
	Member string `json:"member"`
	Commit string `json:"commit"`
}

// HumanLine is D58's one-line human disclosure.
func (o *VerifyClosureOptions) HumanLine() string {
	um := "off"
	if o.AllowUpstreamMerged {
		um = "on"
	}
	starts := "none"
	if len(o.WalkStarts) != 0 {
		parts := make([]string, 0, len(o.WalkStarts))
		for _, s := range o.WalkStarts {
			parts = append(parts, s.Member+"@"+s.Commit)
		}
		starts = strings.Join(parts, ",")
	}
	return fmt.Sprintf("closure options: walk-limit=%d footprint-limit=%d touching-limit=%d explaining-paths-limit=%d upstream-merged=%s starts=%s",
		o.WalkLimit, o.FootprintLimit, o.TouchingLimit, o.ExplainingPathsLimit, um, starts)
}

// reportClosureOptions returns a fresh `closure_options` for an option
// run, or nil for a default run.
func (ctx *verifyRunContext) reportClosureOptions() *VerifyClosureOptions {
	o := ctx.closureOptions
	if o == nil {
		return nil
	}
	starts := make([]VerifyClosureWalkStart, 0, len(o.starts))
	for m, c := range o.starts {
		starts = append(starts, VerifyClosureWalkStart{Member: m, Commit: c})
	}
	sort.Slice(starts, func(i, j int) bool { return starts[i].Member < starts[j].Member })
	return &VerifyClosureOptions{
		WalkLimit: o.walk, FootprintLimit: o.footprint, TouchingLimit: o.touching, ExplainingPathsLimit: o.xpaths,
		AllowUpstreamMerged: o.allowUpstreamMerged, WalkStarts: starts,
	}
}

// reportSchemaVersion is 1.5 in an option run and the released 1.4
// otherwise.
func (ctx *verifyRunContext) reportSchemaVersion() string {
	if ctx.closureOptions != nil || a3Mut("a6-default-schema-1.5") {
		return verifySchemaVersionClosureOptions
	}
	return verifySchemaVersion
}

// a3RetirementConfirmed is D62's consistency rule, the retirement audit's
// predicate over the run inventory's captured status (never the disk).
func a3RetirementConfirmed(st *store.FeatureStatus) bool {
	return st.State == store.StateUpstreamMerged && st.Reconcile.Outcome == store.ReconcileUpstreamed &&
		(st.Reconcile.ReviewVerdict == "" || st.Reconcile.ReviewVerdict == "confirmed-upstreamed")
}

// a3StartPrecheck is D61 step 2: follow first parents from A through the
// commit index, unbounded and without Git, to name an unreachable start.
// Missing records, shallow boundaries and shallow roots fall through to
// the walk.
func a3StartPrecheck(ctx *verifyRunContext, anchor, member, start string) *a3Refusal {
	idx := ctx.a3CommitIndex()
	shallow := ctx.facts.Shallow || ctx.factsErr != nil
	c := anchor
	for steps := 0; steps <= len(idx); steps++ {
		if c == start {
			return nil
		}
		rec, ok := idx[c]
		if !ok {
			return nil
		}
		boundary := ctx.facts.ShallowBoundary[c]
		if boundary || len(rec.Parents) == 0 {
			if (boundary || shallow) && !a3Mut("a6-precheck-shallow-root") {
				return nil
			}
			return a3Refuse(a3TokWalkStartNotReached, "the requested landing %s of %s is not on the first-parent chain from %s", start, member, anchor)
		}
		c = rec.Parents[0]
	}
	return nil
}

// remediationR28Start is D61's R28 suffix for a member with a requested
// start.
func remediationR28Start(e VerifyClosureExplanation) string {
	if e.MemberLandingCommit == e.DefaultStartCommit {
		return fmt.Sprintf("; the walk started at the requested landing %s (--closure-start), which is also the default start, and examined %d commits",
			e.MemberLandingCommit, e.CommitsWalked)
	}
	return fmt.Sprintf("; the walk started at the requested landing %s (--closure-start), not at the default start %s, and examined %d commits",
		e.MemberLandingCommit, e.DefaultStartCommit, e.CommitsWalked)
}

// a3UpstreamMergedAdvisory is D62's advisory for an explanation that used
// at least one upstream_merged landing, or nil.
func a3UpstreamMergedAdvisory(e VerifyClosureExplanation) *VerifyAdvisory {
	var parts []string
	for _, l := range e.Landings {
		if l.State == string(store.StateUpstreamMerged) {
			parts = append(parts, l.Slug+"@"+l.Commit)
		}
	}
	if len(parts) == 0 {
		return nil
	}
	a := warnAdvisory(AdvisoryExplainedByUpstreamMergedLanding, e.Member, "",
		fmt.Sprintf("hard parent %s's historical-closure explanation uses the exact landing(s) %s of feature(s) in state upstream_merged (allowed by --%s); their recorded patches reproduced those commits' bytes and modes, but they are retired as upstream-merged and were not verified or replayed",
			e.Member, strings.Join(parts, ", "), ClosureAllowUpstreamMergedFlag))
	return &a
}
