package bindingcorrect

import (
	"fmt"
	"sort"
	"strings"

	"github.com/tesseracode/tesserapatch/internal/gitutil"
	"github.com/tesseracode/tesserapatch/internal/recipereceipt"
	"github.com/tesseracode/tesserapatch/internal/store"
	"github.com/tesseracode/tesserapatch/internal/workflow"
)

// Workspace-relative locations this package reads.
const (
	relFeatures   = ".tpatch/features"
	relConfig     = ".tpatch/config.yaml"
	relStatus     = "status.json"
	relManifest   = "artifacts/patch-generations.json"
	relPatch      = "artifacts/post-apply.patch"
	relRecipe     = "artifacts/apply-recipe.json"
	relStatements = "artifacts/prerequisite-statements"
)

func featureRel(slug, name string) string { return relFeatures + "/" + slug + "/" + name }

// Proof check names, in the receipt's fixed order.
const (
	checkTrailers     = "landing-trailers"
	checkSingleParent = "landing-single-parent"
	checkPatchID      = "landing-patch-id"
	checkForward      = "patch-forward-at-parent"
	checkReverse      = "patch-reverse-at-landing"
	checkGates        = "recipe-gates-at-parent"
	checkPostimage    = "recipe-postimage-at-landing"
)

const (
	resultNotEvaluated = "not-evaluated"
	resultFailed       = "failed"
)

// evidence is one feature's independently read and proved current
// evidence. A child's copied snapshot of it proves nothing (A4).
type evidence struct {
	slug    string
	subject bool
	issues  []issue

	missing  bool
	status   store.FeatureStatus
	statusOK bool

	subj       *recipereceipt.Subject
	entry      *store.PatchGeneration
	recomputed string

	patchOK    bool
	patch      []byte
	patchID    string
	effects    []recipereceipt.CorrectionEffect
	effectsSHA string
	paths      []string
	// scopeNotes name patch paths under a natively excluded skill-asset
	// prefix (D2): reported, never refused.
	scopeNotes []string

	recipeRead    bool
	recipePresent bool
	recipeRaw     []byte
	recipeSHA     string
	vrec          *recipereceipt.ValidatedRecipe
	budget        *recipereceipt.Budget

	baseOK     bool
	landing    *recipereceipt.TrailerCommit
	parent     string
	parentTree string
	blobSetSHA string
	checks     map[string]string
}

func (ev *evidence) add(code recipereceipt.Code, field, format string, args ...any) {
	ev.issues = append(ev.issues, issue{code: code, field: field, detail: fmt.Sprintf(format, args...), exit: recipereceipt.ExitPolicy})
}

// note records err as an issue, or a fatal drift/resource-bound refusal.
func (a *assessment) note(ev *evidence, field string, err error) {
	if isStale(err) || recipereceipt.CodeOf(err) == recipereceipt.CodeLimitExceeded {
		if a.fatal == nil {
			a.fatal = err
		}
		return
	}
	ev.issues = append(ev.issues, issueOf(field, err))
}

// proved reports whether every own-evidence condition and every
// admitted proof check holds.
func (ev *evidence) proved() bool {
	if len(ev.issues) > 0 || ev.entry == nil {
		return false
	}
	for _, name := range recipereceipt.CorrectionCheckNames() {
		switch ev.checks[name] {
		case "", resultNotEvaluated, resultFailed:
			return false
		}
	}
	return true
}

// trailerRecipe is the D10 trailer spelling of the live recipe digest.
func (ev *evidence) trailerRecipe() string {
	if !ev.recipePresent || len(ev.recipeRaw) == 0 {
		return "none"
	}
	return ev.recipeSHA
}

// evidenceOf loads and proves one feature's evidence once per run.
func (a *assessment) evidenceOf(slug string, subject bool) *evidence {
	if ev, ok := a.ev[slug]; ok {
		return ev
	}
	ev := &evidence{slug: slug, subject: subject, checks: map[string]string{}, budget: a.c.budget}
	for _, name := range recipereceipt.CorrectionCheckNames() {
		ev.checks[name] = resultNotEvaluated
	}
	a.ev[slug] = ev
	a.load(ev)
	return ev
}

func (a *assessment) load(ev *evidence) {
	if a.bindingOnly {
		a.loadBindings(ev)
		return
	}
	if !a.loadStatus(ev) || a.fatal != nil {
		return
	}
	if !a.loadManifest(ev) || a.fatal != nil {
		return
	}
	a.loadPatch(ev)
	if a.fatal != nil {
		return
	}
	a.loadRecipe(ev)
	if a.fatal != nil {
		return
	}
	a.loadBase(ev)
	// An unread recipe is unknown, not absent: the landing's recipe
	// trailer cannot be matched, so no landing is selected.
	if a.fatal != nil || !ev.patchOK || !ev.baseOK || !ev.recipeRead || a.historyErr != nil {
		return
	}
	if a.selectLanding(ev) && a.fatal == nil {
		a.proveLanding(ev)
	}
}

// loadStatus: the subject's status is decoded strictly; other features'
// statuses load as the dependency graph loads them.
func (a *assessment) loadStatus(ev *evidence) bool {
	rel := featureRel(ev.slug, relStatus)
	r, err := a.c.read(rel, recipereceipt.MaxFileBytes)
	if err != nil {
		a.note(ev, rel, err)
		return false
	}
	if !r.present {
		ev.missing = true
		if ev.subject {
			ev.add(CodeFeatureAbsent, rel, "no feature %s in this workspace", ev.slug)
		} else {
			ev.add(CodeParentMissing, rel, "no feature %s in this workspace", ev.slug)
		}
		return false
	}
	var st store.FeatureStatus
	if ev.subject {
		if st, err = decodeStatus(r.data); err != nil {
			ev.add(recipereceipt.CodeBindingMalformed, rel, "status is not one strict status object: %v", err)
			return true
		}
	} else {
		var ok bool
		if st, ok = lenientStatus(r.data); !ok {
			ev.add(recipereceipt.CodeBindingMalformed, rel, "status does not load")
			return true
		}
	}
	if st.Slug != ev.slug {
		ev.add(recipereceipt.CodeOwnerMismatch, rel, "status names feature %q", st.Slug)
		return true
	}
	ev.status, ev.statusOK = st, true
	if ev.subject {
		switch {
		case !store.ValidFeatureState(st.State):
			ev.add(CodeStateIneligible, rel, "feature state %q is outside the native vocabulary", st.State)
		case st.State == store.StateRejected, st.State == store.StateReconciling, st.State == store.StateReconcilingShadow:
			ev.add(CodeStateIneligible, rel, "feature state is %s", st.State)
		case workflow.RecordPendingBaselineCandidate(st):
			ev.add(CodeStateIneligible, rel, "feature has a pending unapply baseline")
		}
	}
	return true
}

// loadManifest classifies ambiguity with the strict subject reader
// before the native loader, so a last-value native decode cannot mask
// it (subject-ambiguous wins); the native loader's own refusals stay
// manifest-malformed, and the two must select the same entry.
func (a *assessment) loadManifest(ev *evidence) bool {
	rel := featureRel(ev.slug, relManifest)
	r, err := a.c.read(rel, recipereceipt.MaxFileBytes)
	if err != nil {
		a.note(ev, rel, err)
		return false
	}
	if !r.present {
		ev.add(CodeManifestAbsent, rel, "no generation manifest")
		return false
	}
	subj, serr := recipereceipt.ReadSubject(r.data)
	if serr != nil && recipereceipt.CodeOf(serr) == recipereceipt.CodeSubjectAmbiguous {
		a.note(ev, rel, serr)
		return false
	}
	m, err := store.DecodePatchGenerations(ev.slug, r.data)
	if err != nil {
		ev.add(CodeManifestMalformed, rel, "%v", err)
		return false
	}
	if serr != nil {
		a.note(ev, rel, serr)
		return false
	}
	if subj.Index >= len(m.Generations) || uint64(m.Generations[subj.Index].Generation) != subj.Generation {
		ev.add(recipereceipt.CodeSubjectAmbiguous, rel, "the strict reader and the native loader select different entries")
		return false
	}
	e := m.Generations[subj.Index]
	ev.subj, ev.entry = subj, &e
	if ev.subject {
		// Old rows are reported faithfully and never wrapped or widened
		// into a receipt: a negative generation or a kind outside the
		// native vocabulary blocks.
		for i, d := range e.Dependencies {
			if d.ParentGeneration < 0 {
				ev.add(CodeOldBindingInvalid, fmt.Sprintf("dependencies[%d].parent_generation", i), "old row %s has negative parent generation %d", d.Slug, d.ParentGeneration)
			}
			if d.Kind != store.DependencyKindHard && d.Kind != store.DependencyKindSoft && d.Kind != store.DependencyKindSupersedes {
				ev.add(CodeOldBindingInvalid, fmt.Sprintf("dependencies[%d].kind", i), "old row %s has kind %q outside the native vocabulary", d.Slug, d.Kind)
			}
		}
	}
	ev.recomputed = store.ComputeGenerationID(ev.slug, e.Generation, e.PatchSHA256, e.RecipeSHA256, e.BaseCommit, e.Upper, e.Capture)
	return true
}

// loadPatch: the unchanged canonical patch, both parsers, its stable
// patch-id and its normalized effects.
func (a *assessment) loadPatch(ev *evidence) {
	e := ev.entry
	if e.CanonicalPatch != relPatch {
		ev.add(CodePatchPathUnsupported, "canonical_patch", "canonical patch %q is not %s", e.CanonicalPatch, relPatch)
		return
	}
	rel := featureRel(ev.slug, relPatch)
	r, err := a.c.read(rel, recipereceipt.MaxFileBytes)
	switch {
	case err != nil:
		a.note(ev, rel, err)
		return
	case !r.present:
		ev.add(CodePatchAbsent, rel, "canonical patch is absent")
		return
	case len(r.data) == 0:
		ev.add(CodePatchEmpty, rel, "canonical patch is empty")
		return
	}
	if sha := store.SHA256HexBytes(r.data); sha != e.PatchSHA256 {
		ev.add(CodePatchBytesChanged, rel, "patch sha256 %s, generation records %s", sha, e.PatchSHA256)
		return
	}
	ev.patch = r.data
	repo := a.c.repo
	if err := repo.PatchApplyParses(r.data); err != nil {
		a.note(ev, rel, err)
		return
	}
	effects, err := gitutil.NormalizePatchEffects(string(r.data))
	if err != nil {
		ev.add(recipereceipt.CodePatchUnparseable, rel, "%v", err)
		return
	}
	id, err := repo.PatchIDStable(r.data)
	if err != nil {
		a.note(ev, rel, err)
		return
	}
	ev.patchID = id
	if id != e.GitPatchID {
		ev.add(CodePatchIDMismatch, rel, "stable patch-id %s, generation records %s", id, e.GitPatchID)
		return
	}
	seen := map[string]bool{}
	for _, eff := range effects {
		ev.effects = append(ev.effects, recipereceipt.CorrectionEffect{
			Change: string(eff.ChangeKind), Content: string(eff.ContentKind), Object: string(eff.ObjectKind),
			Path: eff.Path, OldPath: eff.OldPath, OldMode: eff.OldMode, NewMode: eff.NewMode,
		})
		for _, p := range []string{eff.Path, eff.OldPath} {
			if p != "" && !seen[p] {
				seen[p] = true
				ev.paths = append(ev.paths, p)
			}
		}
	}
	sort.Strings(ev.paths)
	if len(ev.paths) == 0 {
		ev.add(recipereceipt.CodePatchUnparseable, rel, "the canonical patch names no path")
		return
	}
	// D2 (OL-D114): native capture always excludes .tpatch/, so a patch
	// changing it is not a native feature patch. The other excluded
	// skill-asset prefixes are a scope diagnostic only.
	for _, p := range ev.paths {
		if prefix := nativeExcludedPrefix(p); prefix == ".tpatch/" {
			ev.add(CodePatchScopeUnsupported, rel, "the canonical patch changes %s, under .tpatch/ (compared case-insensitively), which native capture never records", p)
		} else if prefix != "" {
			ev.scopeNotes = append(ev.scopeNotes, fmt.Sprintf("%s matches the pathspec %s, which native capture excludes", p, strings.TrimSuffix(prefix, "/")))
		}
	}
	if ev.effectsSHA, err = recipereceipt.CorrectionEffectsDigest(ev.effects); err != nil {
		a.note(ev, rel, err)
		return
	}
	ev.patchOK = true
}

// loadRecipe reads the live recipe and validates it against the live
// prerequisites. An absent recipe has the native digest "".
func (a *assessment) loadRecipe(ev *evidence) {
	rel := featureRel(ev.slug, relRecipe)
	r, err := a.c.read(rel, recipereceipt.MaxRecipeBytes)
	if err != nil {
		a.note(ev, rel, err)
		return
	}
	ev.recipeRead = true
	ev.recipePresent, ev.recipeRaw = r.present, r.data
	if r.present {
		ev.recipeSHA = store.SHA256HexBytes(r.data)
	}
	if !r.present && ev.entry.RecipeSHA256 != "" {
		if ev.subject {
			ev.add(recipereceipt.CodeRecipeAbsent, rel, "generation %d records recipe %s but the feature has none", ev.entry.Generation, ev.entry.RecipeSHA256)
		}
		return
	}
	if !r.present {
		return
	}
	pre, err := a.prerequisites(ev)
	if err != nil {
		a.note(ev, relConfig, err)
		return
	}
	validate := recipereceipt.ValidateRecipe
	if a.c.pinned != nil {
		validate = recipereceipt.ValidatePinnedRecipe
	}
	vrec, err := validate(r.data, ev.slug, pre, ev.budget)
	if err != nil {
		a.note(ev, rel, err)
		return
	}
	ev.vrec = vrec
	// Host compatibility is separate from the portable historical tree
	// proof, which still runs: the host's full resolved-target bound
	// (root, separator, relative path and the NUL PATH_MAX counts), as
	// the shipped recipe assessment applies it, blocks on its own; the
	// lowest such operation is reported.
	for i, op := range vrec.Recipe().Operations {
		if len(a.c.root)+1+len(op.Path)+1 > hostPathMax {
			a.note(ev, rel, &recipereceipt.Refusal{Code: recipereceipt.CodePathUnsafe, Exit: recipereceipt.ExitPolicy, Op: i + 1,
				Field: "path", Detail: "the resolved target exceeds this host's path length limit (host compatibility, not the historical proof)"})
			return
		}
	}
}

// prerequisites is the live graph evidence a recipe validates against.
func (a *assessment) prerequisites(ev *evidence) (recipereceipt.Prerequisites, error) {
	dag, err := a.dagEnabled()
	if err != nil {
		return recipereceipt.Prerequisites{}, err
	}
	pre := recipereceipt.Prerequisites{EffectiveDAG: dag}
	if ev.statusOK {
		for _, d := range ev.status.DependsOn {
			pre.DependsOn = append(pre.DependsOn, recipereceipt.Dependency{Slug: d.Slug, Kind: d.Kind})
		}
	}
	return pre, nil
}

func (a *assessment) dagEnabled() (bool, error) {
	r, err := a.c.read(relConfig, recipereceipt.MaxFileBytes)
	if err != nil {
		return false, err
	}
	return store.ParseConfig(string(r.data)).DAGEnabled(), nil
}

// loadBase validates the unchanged base and upper assertions. The base
// is proof: it resolves to a commit, is reachable from HEAD and (in
// proveLanding) is an ancestor of the landing parent, and it agrees with
// the producer's source, status.apply.base_commit, when that is
// recorded. A recorded upper commit must resolve to a commit; upper.kind
// and upper.ref, and the upper commit's relation to anything, are
// historical assertions only.
func (a *assessment) loadBase(ev *evidence) {
	e := ev.entry
	repo := a.c.repo
	upperSpelled := true
	if e.Upper.Commit != "" && !isFullOID(e.Upper.Commit, repo.OIDLength()) {
		ev.add(recipereceipt.CodeBaseInvalid, "upper.commit", "%q is not a full %s object ID", e.Upper.Commit, repo.ObjectFormat())
		upperSpelled = false
	}
	if err := repo.CheckBaseSpelling(e.BaseCommit); err != nil {
		a.note(ev, "base_commit", err)
		return
	}
	mismatch := -1
	if src := ev.status.Apply.BaseCommit; ev.statusOK && src != "" && src != e.BaseCommit {
		mismatch = len(ev.issues)
		ev.add(CodeBaseSourceMismatch, "base_commit", "generation base %s differs from status.apply.base_commit %s, the landing trailer's producer source", e.BaseCommit, src)
	}
	if a.historyErr != nil {
		return
	}
	if e.Upper.Commit != "" && upperSpelled {
		if _, err := repo.ReadCommit(e.Upper.Commit, ev.budget); err != nil {
			if recipereceipt.IsWrongObjectType(err) {
				ev.add(recipereceipt.CodeBaseInvalid, "upper.commit", "%s is not a commit", e.Upper.Commit)
			} else {
				a.note(ev, "upper.commit", err)
			}
		}
	}
	base, err := repo.ReadCommit(e.BaseCommit, ev.budget)
	if err != nil {
		if recipereceipt.IsWrongObjectType(err) {
			ev.add(recipereceipt.CodeBaseNotCommit, "base_commit", "%s is not a commit", e.BaseCommit)
		} else {
			a.note(ev, "base_commit", err)
		}
		return
	}
	if mismatch >= 0 && !a.bindingOnly {
		difference := a.describeBaseDifference(ev, base)
		ev.issues[mismatch].detail += "; " + difference
	}
	ok, err := repo.IsAncestor(e.BaseCommit, a.c.head)
	if err != nil {
		a.note(ev, "base_commit", err)
		return
	}
	if !ok {
		ev.add(recipereceipt.CodeBaseUnreachable, "base_commit", "%s is not an ancestor of HEAD", e.BaseCommit)
		return
	}
	ev.baseOK = true
}

// This describes an existing refusal. Equal trees do not establish provenance.
func (a *assessment) describeBaseDifference(ev *evidence, base recipereceipt.CommitInfo) string {
	src, err := a.c.repo.ReadCommit(ev.status.Apply.BaseCommit, ev.budget)
	if err != nil {
		a.note(ev, "status.apply.base_commit", err)
		return "comparison unavailable: producer commit could not be read"
	}
	if src.Tree == base.Tree {
		return "identical tree " + base.Tree + "; distinct commit identities"
	}
	desc := fmt.Sprintf("generation tree %s, producer tree %s", base.Tree, src.Tree)
	if !ev.patchOK || !ev.recipeRead || ev.vrec == nil && (ev.recipePresent || ev.entry.RecipeSHA256 != "") {
		return desc + "; footprint unknown"
	}
	changes, err := a.c.repo.ChangedBasePaths(base, src)
	if err != nil {
		a.note(ev, "base_commit", err)
		return desc + "; comparison unavailable"
	}
	// A file replacing an ancestor directory (or vice versa) intersects
	// the target too; comparing exact leaf names would miss that change.
	targets := make(map[string]bool)
	ancestors := make(map[string]bool)
	add := func(p string) {
		targets[p] = true
		for i := strings.LastIndexByte(p, '/'); i >= 0; i = strings.LastIndexByte(p, '/') {
			p = p[:i]
			ancestors[p] = true
		}
	}
	for _, p := range ev.paths {
		add(p)
	}
	if ev.vrec != nil {
		for _, op := range ev.vrec.Recipe().Operations {
			add(op.Path)
		}
	}
	var sample []string
	inside := 0
	for _, c := range changes {
		p := c.Path
		match := ancestors[p] || targets[p]
		for i := strings.LastIndexByte(p, '/'); !match && i >= 0; i = strings.LastIndexByte(p, '/') {
			p = p[:i]
			match = targets[p]
		}
		if match {
			inside++
			if len(sample) < 8 {
				sample = append(sample, fmt.Sprintf("%q %s->%s", c.Path, c.OldMode, c.NewMode))
			}
		}
	}
	return fmt.Sprintf("%s; %d paths inside footprint, %d outside; sample: [%s]", desc, inside, len(changes)-inside, strings.Join(sample, ", "))
}

// selectLanding applies the D10 trailer rules over every reachable
// commit naming the feature: raw precedence, exactly one feature value,
// the digest grammar, then a unique candidate naming the live patch,
// live recipe and recorded base, with exactly one parent.
func (a *assessment) selectLanding(ev *evidence) bool {
	allowAttribution := a.nativeOnly != nil && !a.nativeOnly[ev.slug]
	commits, err := a.trailerCommits()
	if err != nil {
		a.note(ev, "landing", err)
		return false
	}
	oidLen := a.c.repo.OIDLength()
	var malformed, wellFormed []*recipereceipt.TrailerCommit
	for i := range commits {
		tc := &commits[i]
		raw := gitutil.RawBodyHasTrailerLine(tc.Body, gitutil.TrailerFeature, ev.slug)
		if tc.Malformed {
			if raw || strings.Contains(tc.Body, ev.slug) {
				malformed = append(malformed, tc)
			}
			continue
		}
		// Refusal discovery must not depend on a well-formed attribution.
		if allowAttribution && !raw && looseAttributionFeature(tc.Body, ev.slug) {
			malformed = append(malformed, tc)
			continue
		}
		if allowAttribution && raw && len(tc.Feature) == 0 && strings.Contains(tc.Body, "Co-authored-by:") {
			t, valid, err := a.c.repo.CorrectionAttribution(a.c.head, *tc, ev.budget)
			if err != nil {
				a.note(ev, "landing", err)
				return false
			}
			if valid && t.Feature[0] == ev.slug {
				candidate := *tc
				candidate.Feature, candidate.PatchSHA256, candidate.RecipeSHA256, candidate.BaseCommit = t.Feature, t.PatchSHA256, t.RecipeSHA256, t.BaseCommit
				tc = &candidate
			}
		}
		parsed, mentioned := false, false
		for _, v := range tc.Feature {
			if v == ev.slug {
				parsed = true
			}
			loose, _, _ := strings.Cut(strings.TrimPrefix(v, recipereceipt.MalformedTrailerPrefix), "\n")
			mentioned = mentioned || (v != ev.slug && strings.TrimSpace(loose) == ev.slug)
		}
		switch {
		case mentioned || (!parsed && raw):
			malformed = append(malformed, tc)
		case !parsed:
		case len(tc.Feature) != 1 || !trailerGrammarOK(tc, oidLen):
			malformed = append(malformed, tc)
		default:
			wellFormed = append(wellFormed, tc)
		}
	}
	if len(malformed) > 0 {
		ev.checks[checkTrailers] = resultFailed
		ev.add(CodeLandingTrailerMalformed, "landing", "commit %s carries a Tpatch-Feature line for %s that is not one well-formed terminal trailer set", malformed[0].OID, ev.slug)
		return false
	}
	var matches []*recipereceipt.TrailerCommit
	for _, tc := range wellFormed {
		if tc.PatchSHA256[0] == ev.entry.PatchSHA256 && tc.RecipeSHA256[0] == ev.trailerRecipe() && tc.BaseCommit[0] == ev.entry.BaseCommit {
			matches = append(matches, tc)
		}
	}
	switch {
	case len(matches) == 0 && len(wellFormed) > 0:
		ev.checks[checkTrailers] = resultFailed
		ev.add(CodeLandingTrailerStale, "landing", "%d landing commit(s) for %s, none naming patch %s, recipe %s and base %s",
			len(wellFormed), ev.slug, ev.entry.PatchSHA256, ev.trailerRecipe(), ev.entry.BaseCommit)
		return false
	case len(matches) == 0:
		ev.checks[checkTrailers] = resultFailed
		ev.add(CodeLandingAbsent, "landing", "no reachable commit carries landing trailers for %s", ev.slug)
		return false
	case len(matches) > 1:
		ev.checks[checkTrailers] = resultFailed
		ev.add(CodeLandingAmbiguous, "landing", "commits %s and %s both carry matching landing trailers", matches[0].OID, matches[1].OID)
		return false
	}
	ev.landing = matches[0]
	ev.checks[checkTrailers] = "match"
	if len(ev.landing.Parents) != 1 {
		ev.checks[checkSingleParent] = resultFailed
		ev.add(CodeLandingTopology, "landing", "commit %s has %d parents", ev.landing.OID, len(ev.landing.Parents))
		return false
	}
	ev.checks[checkSingleParent] = "pass"
	ev.parent = ev.landing.Parents[0]
	return true
}

func looseAttributionFeature(body, slug string) bool {
	const key = gitutil.TrailerFeature
	// A loose spelling is evidence only in a metadata paragraph followed
	// by attribution. A title or isolated example is not a landing.
	var title, pastTitle, feature, companion, metadata bool
	for line := range strings.SplitSeq(body, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			pastTitle = title
			metadata = feature && companion
			feature, companion = false, false
			continue
		}
		title = true
		if !pastTitle {
			continue
		}
		end := strings.IndexAny(line, " \t:=")
		if end < 0 {
			end = len(line)
		}
		name := line[:end]
		value := strings.TrimLeft(line[end:], " \t")
		field := strings.HasPrefix(value, ":") || strings.HasPrefix(value, "=")
		if metadata && field && strings.EqualFold(name, "Co-authored-by") {
			return true
		}
		// Only the first line of the immediately following paragraph can
		// connect an attribution to this metadata block.
		metadata = false
		if field && (strings.EqualFold(name, gitutil.TrailerPatchSHA) || strings.EqualFold(name, gitutil.TrailerRecipeSHA) || strings.EqualFold(name, gitutil.TrailerBaseCommit)) {
			companion = true
		}
		if strings.EqualFold(name, key) && strings.TrimLeft(line[end:], " \t:=") == slug {
			feature = true
		}
	}
	return false
}

func trailerGrammarOK(tc *recipereceipt.TrailerCommit, oidLen int) bool {
	if len(tc.PatchSHA256) != 1 || len(tc.RecipeSHA256) != 1 || len(tc.BaseCommit) != 1 {
		return false
	}
	if !lowerHex(tc.PatchSHA256[0], 64) {
		return false
	}
	if tc.RecipeSHA256[0] != "none" && !lowerHex(tc.RecipeSHA256[0], 64) {
		return false
	}
	return isFullOID(tc.BaseCommit[0], oidLen)
}

func (a *assessment) trailerCommits() ([]recipereceipt.TrailerCommit, error) {
	if !a.trailersRead {
		a.trailersRead = true
		a.trailers, a.trailersErr = a.c.repo.TrailerCommits(a.c.head)
	}
	return a.trailers, a.trailersErr
}

// proveLanding re-executes the landing proofs in private scratch: the
// patch forward at the parent and in reverse at the landing, the
// patch-id/postimage agreement, the blob set and, with a recipe, its
// gates and ordered execution at the parent and its postimage at the
// landing. Matching trailers are never proof.
func (a *assessment) proveLanding(ev *evidence) {
	repo := a.c.repo
	landing, err := repo.ReadCommit(ev.landing.OID, ev.budget)
	if err != nil {
		a.note(ev, "landing", err)
		return
	}
	parent, err := repo.ReadCommit(ev.parent, ev.budget)
	if err != nil {
		a.note(ev, "landing", err)
		return
	}
	ev.parentTree = parent.Tree
	// The recorded base must be a historical baseline of this landing,
	// not merely reachable from today's HEAD.
	if ok, err := repo.IsAncestor(ev.entry.BaseCommit, ev.parent); err != nil {
		a.note(ev, "base_commit", err)
		return
	} else if !ok {
		ev.add(CodeLandingBaseNotAncestor, "base_commit", "base %s is not an ancestor of landing parent %s", ev.entry.BaseCommit, ev.parent)
	}
	check, err := repo.CheckLandingPatch(ev.patch, ev.paths, parent.Tree, landing.Tree, ev.budget)
	if err != nil {
		a.note(ev, "landing", err)
		return
	}
	pass := func(name string, ok bool, good string) {
		if ok {
			ev.checks[name] = good
		} else {
			ev.checks[name] = resultFailed
		}
	}
	pass(checkForward, check.Forward, "applies")
	pass(checkReverse, check.Reverse, "applies")
	// The patch-id check compares the patched parent with the landing;
	// when the forward apply fails it never ran.
	if check.Evaluated {
		pass(checkPatchID, check.Postimage && ev.patchID == ev.entry.GitPatchID, "match")
	}
	if !check.Forward || !check.Reverse || !check.Postimage {
		detail := check.Detail
		if detail == "" {
			detail = fmt.Sprintf("forward %t, reverse %t, postimage %t", check.Forward, check.Reverse, check.Postimage)
		}
		ev.add(CodeLandingProofFailed, "landing", "landing %s: %s", ev.landing.OID, detail)
	}
	set, err := repo.BlobSet(ev.parent, ev.landing.OID, ev.paths)
	if err != nil {
		a.note(ev, "landing", err)
		return
	}
	if ev.blobSetSHA, err = recipereceipt.BlobSetDigest(set); err != nil {
		a.note(ev, "landing", err)
		return
	}
	if !ev.recipePresent {
		ev.checks[checkGates] = "not-applicable"
		ev.checks[checkPostimage] = "not-applicable"
		return
	}
	if ev.vrec == nil {
		return
	}
	a.proveRecipe(ev)
}

func (a *assessment) proveRecipe(ev *evidence) {
	repo := a.c.repo
	field := featureRel(ev.slug, relRecipe)
	vb, err := repo.ValidateBase(ev.vrec, ev.parent, a.c.head)
	if err != nil {
		a.note(ev, field, err)
		return
	}
	proof, err := vb.Prove()
	if err != nil {
		// Prove evaluates every gate before executing any operation.
		switch recipereceipt.CodeOf(err) {
		case recipereceipt.CodeGateDisagrees:
			ev.checks[checkGates] = resultFailed
		case recipereceipt.CodeProofFailed:
			ev.checks[checkGates] = "hold"
			ev.checks[checkPostimage] = resultFailed
		}
		a.note(ev, field, err)
		return
	}
	ev.checks[checkGates] = "hold"
	reader, err := repo.NewCommittedReader(ev.landing.OID, ev.vrec.Budget())
	if err != nil {
		a.note(ev, field, err)
		return
	}
	for _, want := range proof.Final {
		got, err := reader.Lookup(want.Path, recipereceipt.MaxFileBytes, !want.Dir)
		if err != nil {
			a.note(ev, field, err)
			return
		}
		ok := got.Kind == recipereceipt.EntryTree
		if !want.Dir {
			ok = got.Kind == recipereceipt.EntryBlob && got.Mode == want.GitMode && string(got.Data) == string(want.Content)
		}
		if !ok {
			ev.checks[checkPostimage] = resultFailed
			ev.add(CodeLandingProofFailed, field, "recipe postimage of %s differs from landing %s", want.Path, ev.landing.OID)
			return
		}
	}
	// Final holds only the overlay. An ensure-directory on a directory
	// that already existed leaves no entry, yet its expected result (a
	// directory) still holds at the landing.
	inFinal := map[string]bool{}
	for _, want := range proof.Final {
		inFinal[want.Path] = true
	}
	for _, op := range ev.vrec.Recipe().Operations {
		if op.Type != recipereceipt.OpEnsureDirectory || inFinal[op.Path] {
			continue
		}
		got, err := reader.Lookup(op.Path, recipereceipt.MaxFileBytes, false)
		if err != nil {
			a.note(ev, field, err)
			return
		}
		if got.Kind != recipereceipt.EntryTree {
			ev.checks[checkPostimage] = resultFailed
			ev.add(CodeLandingProofFailed, field, "recipe ensure-directory %s is not a directory at landing %s", op.Path, ev.landing.OID)
			return
		}
	}
	ev.checks[checkPostimage] = "match"
}

// nativeExcludedPrefix is the natively excluded capture pathspec
// holding path (gitutil's capture exclusions), or "". As a Git
// pathspec, each matches the path itself and every path below it.
// The store directory is matched case-insensitively (OL-D116): on a
// case-insensitive filesystem `.TPATCH/x` names the store, so a patch
// spelling it so is refused on every host. The skill-asset pathspecs
// stay case-sensitive, as native capture applies them.
func nativeExcludedPrefix(path string) string {
	if first, _, _ := strings.Cut(path, "/"); strings.EqualFold(first, ".tpatch") {
		return ".tpatch/"
	}
	for _, spec := range []string{".claude/skills", ".github/skills", ".github/prompts", ".cursor/rules", ".windsurfrules"} {
		if path == spec || strings.HasPrefix(path, spec+"/") {
			return spec + "/"
		}
	}
	return ""
}
