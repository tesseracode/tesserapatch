package bindingcorrect

import (
	"bytes"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/tesseracode/tesserapatch/internal/gitutil"
	rr "github.com/tesseracode/tesserapatch/internal/recipereceipt"
	"github.com/tesseracode/tesserapatch/internal/store"
)

// Only Historical is a completed replay. Later transitions are observations,
// not attribution of subsequent writers or a statement about current behavior.
type effectParticipant struct {
	Pin, Slug             string
	Historical            *effectLanding
	Contradicted, Unknown []string
}

type effectLanding struct {
	unverified   map[string]bool
	Generation   inventoryGeneration
	Targets      map[string]*inventoryGeneration
	Declarations []store.Dependency
	Step         rr.EffectTransition
	Product      []rr.EffectChange
	Directories  []string
	Later        []rr.EffectTransition
}

func (r *effectParticipant) failure(err error) {
	msg := fmt.Sprintf("%s: %v", rr.CodeOf(err), err)
	switch rr.CodeOf(err) {
	case rr.CodeGateDisagrees, rr.CodeProofFailed, rr.CodeBaseInvalid, rr.CodePatchUnparseable:
		r.Contradicted = append(r.Contradicted, msg)
	default:
		r.Unknown = append(r.Unknown, msg)
	}
}

// Match the terminal block emitted by land, not just the fields recovered
// by the permissive discovery parser. Older landings omit the final credit.
func nativeEffectBlock(t *rr.TrailerCommit) bool {
	if gitutil.RawBodyTrailerKeyCount(t.Body, gitutil.TrailerFeature) != 1 {
		return false
	}
	body := strings.TrimSuffix(strings.ReplaceAll(t.Body, "\r\n", "\n"), "\n")
	start := strings.LastIndex(body, "\n\n")
	if start <= 0 || strings.TrimSpace(body[:start]) == "" || effectMetadataNames(body[:start], t.Feature[0]) {
		return false
	}
	block := strings.TrimSuffix(body[start+2:], "\nCo-authored-by: Copilot <223556219+Copilot@users.noreply.github.com>")
	return block == fmt.Sprintf("%s: %s\n%s: %s\n%s: %s\n%s: %s",
		gitutil.TrailerFeature, t.Feature[0], gitutil.TrailerPatchSHA, t.PatchSHA256[0],
		gitutil.TrailerRecipeSHA, t.RecipeSHA256[0], gitutil.TrailerBaseCommit, t.BaseCommit[0])
}

// Discovery only: a malformed landing paragraph can precede a credit
// or prose. Isolated examples without companion fields are not evidence.
func effectMetadataNames(body, slug string) bool {
	var feature, companion, folded bool
	for raw := range strings.SplitSeq(body, "\n") {
		line := strings.TrimSpace(raw)
		if line == "" {
			feature, companion, folded = false, false, false
			continue
		}
		if folded && (raw[0] == ' ' || raw[0] == '\t') && line == slug {
			feature = true
		}
		folded = false
		const separators = " \t\r:="
		i := strings.IndexAny(line, separators)
		if i < 0 {
			i = len(line)
		}
		key := line[:i]
		switch {
		case strings.EqualFold(key, gitutil.TrailerFeature):
			value := strings.Trim(line[i:], separators)
			feature = feature || value == slug
			folded = value == ""
		case strings.EqualFold(key, gitutil.TrailerPatchSHA), strings.EqualFold(key, gitutil.TrailerRecipeSHA), strings.EqualFold(key, gitutil.TrailerBaseCommit):
			companion = true
		}
		if feature && companion {
			return true
		}
	}
	return false
}

func (r *effectParticipant) selectNative(commits []rr.TrailerCommit, want inventoryGeneration) string {
	var oid string
	for i := range commits {
		t := &commits[i]
		raw := gitutil.RawBodyHasTrailerLine(t.Body, gitutil.TrailerFeature, r.Slug)
		named := slices.Contains(t.Feature, r.Slug)
		for _, v := range t.Feature {
			first, _, _ := strings.Cut(strings.TrimSpace(strings.TrimPrefix(v, rr.MalformedTrailerPrefix)), "\n")
			raw = raw || strings.TrimSpace(first) == r.Slug
		}
		if !raw && !named && !effectMetadataNames(t.Body, r.Slug) && !(t.Malformed && strings.Contains(t.Body, r.Slug)) {
			continue
		}
		if t.Malformed || !named || len(t.Feature) != 1 || !trailerGrammarOK(t, len(r.Pin)) || !nativeEffectBlock(t) {
			r.Unknown = append(r.Unknown, t.OID+": malformed native landing")
			return ""
		}
		if t.PatchSHA256[0] != want.PatchSHA256 || t.RecipeSHA256[0] != want.RecipeSHA256 || t.BaseCommit[0] != want.BaseCommit {
			continue
		}
		if oid != "" {
			r.Contradicted = append(r.Contradicted, "duplicate native landing: "+oid+" and "+t.OID)
			return ""
		}
		oid = t.OID
	}
	if oid == "" {
		r.Unknown = append(r.Unknown, "exact native landing absent")
	}
	return oid
}

type effectScan struct {
	gaps     *supersessionProbe
	reader   *rr.CommittedReader
	trailers []rr.TrailerCommit
}

// The historical view can differ from the assessment pin.
func (inv *pinnedInventory) effectManifest(c *rr.CommittedReader, slug, role string) (rr.CommittedEntry, bool) {
	start := len(inv.Unknown)
	entry, ok := inv.read(c, featureRel(slug, relManifest), rr.EntryBlob)
	for i := start; i < len(inv.Unknown); i++ {
		inv.Unknown[i] = fmt.Sprintf("%s at %s: %s", role, c.Commit(), inv.Unknown[i])
	}
	return entry, ok
}

// The caller supplies an independently fixed tuple, not a status or graph
// to trust. In particular, never fill in missing rows from the candidate.
func (s *effectScan) replayEffectParticipant(slug string, want inventoryGeneration) effectParticipant {
	c := s.reader
	r := effectParticipant{Pin: c.Commit(), Slug: slug}
	if !canonical(slug) || want.Number < 1 || !isFullOID(want.BaseCommit, len(r.Pin)) ||
		!lowerHex(want.PatchSHA256, 64) || !lowerHex(want.RecipeSHA256, 64) {
		r.Unknown = append(r.Unknown, "incomplete participant tuple")
		return r
	}
	if s.trailers == nil {
		commits, err := c.EffectTrailers()
		if err != nil {
			r.failure(err)
			return r
		}
		s.trailers = commits
	}
	oid := r.selectNative(s.trailers, want)
	if oid == "" {
		return r
	}
	view, step, later, err := c.EffectLanding(oid, want.BaseCommit)
	if err != nil {
		r.failure(err)
		return r
	}
	l := effectLanding{Step: step, Later: later}
	inv := pinnedInventory{Pin: r.Pin, Generations: map[string]*inventoryGeneration{}}
	collectFindings := func() {
		r.Contradicted = append(r.Contradicted, inv.Contradicted...)
		r.Unknown = append(r.Unknown, inv.Unknown...)
	}
	manifest, ok := inv.effectManifest(view, slug, "landing")
	if ok {
		inv.recordGeneration(view, slug, manifest.Data)
	}
	g := inv.Generations[slug]
	if g == nil {
		collectFindings()
		return r
	}
	l.Generation = *g
	if g.Number != want.Number || g.BaseCommit != want.BaseCommit || g.ID != want.ID ||
		g.PatchSHA256 != want.PatchSHA256 || g.RecipeSHA256 != want.RecipeSHA256 {
		r.Contradicted = append(r.Contradicted, "landing generation differs from fixed tuple")
	}
	m, err := store.DecodePatchGenerations(slug, manifest.Data)
	if err != nil {
		r.Unknown = append(r.Unknown, err.Error())
		return r
	}
	entry := m.Generations[g.Number-1]
	if upper := entry.Upper.Commit; upper != "" {
		if err := view.CheckEffectUpper(upper); err != nil {
			if rr.IsWrongObjectType(err) || rr.CodeOf(err) == rr.CodeBaseInvalid {
				inv.Contradicted = append(inv.Contradicted, "upper.commit: "+err.Error())
			} else {
				inv.Unknown = append(inv.Unknown, "upper.commit: "+err.Error())
			}
		}
	}
	status, haveStatus := inv.read(view, featureRel(slug, relStatus), rr.EntryBlob)
	st, err := decodeStatus(status.Data)
	if !haveStatus || err != nil || st.Slug != slug || !store.ValidFeatureState(st.State) || len(st.DependsOn) > rr.MaxCorrectionParents {
		inv.Unknown = append(inv.Unknown, "invalid landing status")
	} else {
		l.Declarations = st.DependsOn
		if st.Apply.BaseCommit != "" && st.Apply.BaseCommit != step.Parent {
			inv.Contradicted = append(inv.Contradicted, "status base differs from parent")
		}
		checkEffectRows(&inv, view, slug, st.DependsOn, g.Recorded, s.gaps, &l)
		delete(inv.Generations, slug)
		l.Targets = inv.Generations
	}
	cfg, ok := inv.read(view, relConfig, rr.EntryBlob)
	if !ok || !utf8.Valid(cfg.Data) || !explicitDAGSetting(string(cfg.Data)) {
		inv.Unknown = append(inv.Unknown, "ambiguous landing DAG setting")
	} else if !store.ParseConfig(string(cfg.Data)).DAGEnabled() {
		inv.Contradicted = append(inv.Contradicted, "landing DAG disabled")
	}
	patch, havePatch := inv.read(view, featureRel(slug, relPatch), rr.EntryBlob)
	recipe, _ := inv.read(view, featureRel(slug, relRecipe), rr.EntryBlob)
	for _, a := range []struct {
		file     rr.CommittedEntry
		hash     string
		observed *string
		name     string
	}{
		{patch, g.PatchSHA256, &l.Generation.ObservedPatch, relPatch},
		{recipe, g.RecipeSHA256, &l.Generation.ObservedRecipe, relRecipe},
	} {
		if a.file.Kind == rr.EntryBlob {
			*a.observed = store.SHA256HexBytes(a.file.Data)
			if *a.observed != a.hash {
				inv.Contradicted = append(inv.Contradicted, a.name+": SHA-256 mismatch")
			}
		}
	}
	collectFindings()
	for _, d := range step.Changes {
		if landingMetadata(slug, d, patch.OID, havePatch) {
			if d.After.Mode != rr.CommittedModeRegular || d.Before.Mode != "" && d.Before.Mode != rr.CommittedModeRegular {
				r.Contradicted = append(r.Contradicted, "unexpected metadata mode: "+d.Path)
			}
			continue
		}
		if nativeExcludedPrefix(d.Path) != "" {
			r.Contradicted = append(r.Contradicted, "unexpected excluded path: "+d.Path)
		}
		l.Product = append(l.Product, d)
	}
	if len(r.Unknown)+len(r.Contradicted) != 0 {
		return r
	}
	r.replay(view, &l, entry, patch.Data, recipe.Data)
	if len(r.Unknown)+len(r.Contradicted) == 0 {
		r.Historical = &l
	}
	return r
}

// Bind each declaration to its exact target at this landing. Proving
// that target's own landing is a separate participant assessment.
func checkEffectRows(inv *pinnedInventory, c *rr.CommittedReader, owner string, deps []store.Dependency, rows []store.GenerationDependency, gaps *supersessionProbe, landing *effectLanding) {
	bySlug := map[string]store.GenerationDependency{}
	for _, row := range rows {
		if _, ok := bySlug[row.Slug]; ok {
			inv.Contradicted = append(inv.Contradicted, "duplicate row: "+row.Slug)
		}
		bySlug[row.Slug] = row
	}
	for _, d := range deps {
		row, ok := bySlug[d.Slug]
		delete(bySlug, d.Slug)
		if !canonical(d.Slug) || d.Slug == owner || !ok || row.Kind != d.Kind {
			inv.Contradicted = append(inv.Contradicted, "missing or inconsistent row: "+d.Slug)
			continue
		}
		if d.SatisfiedBy != "" || row.SatisfiedBy != "" || row.SatisfiedPatchID != "" {
			inv.Unknown = append(inv.Unknown, "unsupported substitution: "+d.Slug)
			continue
		}
		if gaps != nil && row.Kind == store.DependencyKindSupersedes && gaps.selected(c.Commit(), owner, d.Slug) {
			// Only a complete tree lookup can prove absence. A missing object,
			// wrong type or failed read must never authorize traversal.
			e, err := c.Lookup(featureRel(d.Slug, relManifest), c.FileLimit(), false)
			if err != nil {
				inv.Unknown = append(inv.Unknown, fmt.Sprintf("prerequisite at %s: %s: %v", c.Commit(), d.Slug, err))
				continue
			}
			if e.Kind == rr.EntryAbsent {
				gaps.observe(c.Commit(), owner, row)
				if landing.unverified == nil {
					landing.unverified = make(map[string]bool)
				}
				landing.unverified[d.Slug] = true
				continue
			}
		}
		if e, ok := inv.effectManifest(c, d.Slug, "prerequisite"); ok {
			inv.recordGeneration(c, d.Slug, e.Data)
			if parent := inv.Generations[d.Slug]; parent != nil {
				if row != parent.direct(d.Slug, d.Kind) {
					inv.Contradicted = append(inv.Contradicted, "stale parent tuple: "+d.Slug)
				}
				inv.artifactHash(c, featureRel(d.Slug, relPatch), parent.PatchSHA256)
				inv.artifactHash(c, featureRel(d.Slug, relRecipe), parent.RecipeSHA256)
			}
		}
	}
	if len(bySlug) != 0 {
		inv.Contradicted = append(inv.Contradicted, "undeclared generation rows")
	}
}

var landingSnapshot = regexp.MustCompile(`^patches/([0-9]{3}|[1-9][0-9]{3,})-(apply|record|reconcile|cycle|refresh|fixup)\.patch$`)

// These files remain in the committed transition, not in the product
// delta. Their presence and contents never establish proof or approval.
func landingMetadata(slug string, d rr.EffectChange, patchOID string, havePatch bool) bool {
	rel, owned := strings.CutPrefix(d.Path, featureRel(slug, ""))
	if !owned {
		return false
	}
	switch rel {
	case relStatus, relManifest, relPatch, relRecipe,
		"analysis.md", "spec.md", "exploration.md", "record.md",
		"artifacts/apply-packet.md", "artifacts/apply-session.json",
		"artifacts/manual-validation.md", "artifacts/post-apply-diff.txt",
		"artifacts/recipe-capture-event.json", "artifacts/recipe-coverage.json",
		"artifacts/recipe-provenance.json", "artifacts/recipe-stale.json":
		return true
	}
	// A failed mandatory read already blocks replay as Unknown. Only a
	// known patch can contradict the identity of an otherwise valid copy.
	return d.Before == (rr.EffectState{}) && !strings.HasPrefix(rel, "patches/000-") &&
		landingSnapshot.MatchString(rel) && (!havePatch || d.After.OID == patchOID)
}

func (r *effectParticipant) replay(c *rr.CommittedReader, l *effectLanding, g store.PatchGeneration, patch, recipe []byte) {
	var paths []string
	for _, d := range l.Product {
		paths = append(paths, d.Path)
	}
	effects, err := gitutil.NormalizePatchEffects(string(patch))
	if err != nil {
		r.Unknown = append(r.Unknown, err.Error())
		return
	}
	var parsed []string
	for _, e := range effects {
		if e.OldPath != "" && e.OldPath != e.Path {
			r.Unknown = append(r.Unknown, "unsupported path transformation")
			return
		}
		parsed = append(parsed, e.Path)
	}
	slices.Sort(parsed)
	if len(paths) == 0 || !slices.Equal(paths, parsed) || !slices.Equal(paths, g.TouchedPaths) {
		r.Contradicted = append(r.Contradicted, "product paths differ from patch or generation")
		return
	}
	for _, e := range effects {
		i, _ := slices.BinarySearch(paths, e.Path)
		d := l.Product[i]
		if e.HeaderOldMode != "" && e.HeaderOldMode != d.Before.Mode ||
			e.HeaderNewMode != "" && e.HeaderNewMode != d.After.Mode {
			r.Contradicted = append(r.Contradicted, "patch mode mismatch: "+d.Path)
		}
	}
	match, err := c.EffectPatch(patch, g.GitPatchID, l.Product)
	if err != nil {
		r.failure(err)
		return
	}
	if !match {
		r.Contradicted = append(r.Contradicted, "patch identity or postimage mismatch")
	}
	pre := rr.Prerequisites{EffectiveDAG: true}
	for _, d := range l.Declarations {
		pre.DependsOn = append(pre.DependsOn, rr.Dependency{Slug: d.Slug, Kind: d.Kind})
	}
	rec, proof, err := c.EffectRecipe(recipe, r.Slug, pre, l.Step.Parent)
	if err != nil {
		r.failure(err)
		return
	}
	var files []string
	for _, e := range proof.Final {
		if e.Dir {
			continue
		}
		files = append(files, e.Path)
		got, err := c.Lookup(e.Path, c.FileLimit(), true)
		if err != nil {
			r.failure(err)
			return
		}
		if got.Kind != rr.EntryBlob || got.Mode != e.GitMode || !bytes.Equal(got.Data, e.Content) {
			r.Contradicted = append(r.Contradicted, "recipe postimage mismatch: "+e.Path)
		}
	}
	if !slices.Equal(paths, files) {
		r.Contradicted = append(r.Contradicted, "recipe does not cover exact product delta")
	}
	for _, op := range rec.Operations {
		if op.Type == rr.OpEnsureDirectory {
			e, err := c.Lookup(op.Path, rr.MaxFileBytes, false)
			if err != nil {
				r.failure(err)
				return
			}
			if e.Kind != rr.EntryTree {
				r.Contradicted = append(r.Contradicted, "missing recipe directory: "+op.Path)
			} else {
				l.Directories = append(l.Directories, op.Path)
			}
		}
	}
}
