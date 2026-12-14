package bindingcorrect

import (
	"errors"
	"fmt"
	"io/fs"
	"path"
	"sort"
	"strings"
	"unicode/utf8"

	"github.com/tesseracode/tesserapatch/internal/recipereceipt"
	"github.com/tesseracode/tesserapatch/internal/store"
)

// statusRead is one feature's ordinary status load for graph walks.
type statusRead struct {
	present bool
	ok      bool
	status  store.FeatureStatus
}

func canonical(slug string) bool {
	s, err := recipereceipt.CanonicalSlug(slug)
	return err == nil && s == slug
}

// statusOf loads a feature's status as the dependency graph loads it.
// The subject's strictly decoded status is reused.
func (a *assessment) statusOf(slug string) (statusRead, error) {
	if ev, ok := a.ev[slug]; ok && ev.subject {
		return statusRead{present: !ev.missing, ok: ev.statusOK, status: ev.status}, nil
	}
	if !canonical(slug) {
		return statusRead{}, nil
	}
	r, err := a.c.read(featureRel(slug, relStatus), recipereceipt.MaxFileBytes)
	if err != nil {
		return statusRead{}, err
	}
	if !r.present {
		return statusRead{}, nil
	}
	st, ok := lenientStatus(r.data)
	ok = ok && st.Slug == slug
	return statusRead{present: true, ok: ok, status: st}, nil
}

// globalIssue records an issue that belongs to no single feature.
func (a *assessment) globalIssue(code recipereceipt.Code, field, format string, args ...any) {
	a.issues = append(a.issues, issue{code: code, field: field, detail: fmt.Sprintf(format, args...), exit: recipereceipt.ExitPolicy})
}

func (a *assessment) globalErr(field string, err error) {
	if isStale(err) || recipereceipt.CodeOf(err) == recipereceipt.CodeLimitExceeded {
		if a.fatal == nil {
			a.fatal = err
		}
		return
	}
	a.issues = append(a.issues, issueOf(field, err))
}

// liveEdges validates the subject's live outgoing edges: canonical,
// non-self parents of known kinds, no duplicate parent and an enabled
// DAG. It returns the unique valid edges sorted by slug.
func (a *assessment) liveEdges(sub *evidence) []store.Dependency {
	deps := sub.status.DependsOn
	dag, err := a.dagEnabled()
	if err != nil {
		a.globalErr(relConfig, err)
		return nil
	}
	if len(deps) > 0 && !dag {
		a.globalIssue(CodeGraphInvalid, "depends_on", "status declares %d parent(s) but features_dependencies is disabled in %s", len(deps), relConfig)
	}
	if len(deps) > recipereceipt.MaxCorrectionParents {
		a.globalIssue(recipereceipt.CodeLimitExceeded, "depends_on", "%d parents, cap %d", len(deps), recipereceipt.MaxCorrectionParents)
		return nil
	}
	kinds := map[string]string{}
	bad := map[string]bool{}
	var out []store.Dependency
	for i, d := range deps {
		field := fmt.Sprintf("depends_on[%d]", i)
		switch {
		case !canonical(d.Slug) || d.Slug == sub.slug:
			a.globalIssue(CodeGraphInvalid, field, "parent %q is not another canonical feature", d.Slug)
			continue
		case d.Kind != store.DependencyKindHard && d.Kind != store.DependencyKindSoft && d.Kind != store.DependencyKindSupersedes:
			a.globalIssue(CodeGraphInvalid, field, "parent %s has kind %q", d.Slug, d.Kind)
			bad[d.Slug] = true
			continue
		}
		if prev, dup := kinds[d.Slug]; dup {
			if prev != d.Kind {
				a.globalIssue(CodeKindConflict, field, "parent %s declared as both %s and %s", d.Slug, prev, d.Kind)
			} else {
				a.globalIssue(CodeGraphInvalid, field, "parent %s declared twice", d.Slug)
			}
			bad[d.Slug] = true
			continue
		}
		kinds[d.Slug] = d.Kind
		out = append(out, d)
	}
	valid := out[:0]
	for _, d := range out {
		if !bad[d.Slug] {
			valid = append(valid, d)
		}
	}
	sort.Slice(valid, func(i, j int) bool { return valid[i].Slug < valid[j].Slug })
	return valid
}

// checkClosure loads the live dependency closure through the subject
// and refuses missing closure nodes and cycles. Direct parents are
// reported by the parent stage.
func (a *assessment) checkClosure(sub *evidence, direct []store.Dependency) {
	graph := map[string][]store.Dependency{sub.slug: direct}
	queue := []string{}
	for _, d := range direct {
		queue = append(queue, d.Slug)
	}
	isDirect := map[string]bool{}
	for _, d := range direct {
		isDirect[d.Slug] = true
	}
	for len(queue) > 0 {
		slug := queue[0]
		queue = queue[1:]
		if _, seen := graph[slug]; seen {
			continue
		}
		st, err := a.statusOf(slug)
		if err != nil {
			a.globalErr(featureRel(slug, relStatus), err)
			return
		}
		if !st.present || !st.ok {
			graph[slug] = nil
			if !isDirect[slug] {
				a.globalIssue(CodeGraphInvalid, "closure."+slug, "closure feature %s is missing or its status does not load", slug)
			}
			continue
		}
		graph[slug] = st.status.DependsOn
		for _, d := range st.status.DependsOn {
			if _, seen := graph[d.Slug]; !seen {
				queue = append(queue, d.Slug)
			}
		}
	}
	if cycle, err := store.DetectCycles(graph); err != nil {
		a.globalIssue(CodeGraphCycle, "depends_on", "%s", strings.Join(cycle, " -> "))
	}
}

// checkParents independently proves every proposed parent from its own
// artifacts and landing, and returns the parents that may be bound.
func (a *assessment) checkParents(direct []store.Dependency) []store.Dependency {
	var bindable []store.Dependency
	oidLen := a.c.repo.OIDLength()
	for _, d := range direct {
		pev := a.evidenceOf(d.Slug, false)
		if a.fatal != nil {
			return nil
		}
		field := "parents." + d.Slug
		if pev.missing {
			a.globalIssue(CodeParentMissing, field, "parent %s is not a tracked feature", d.Slug)
			continue
		}
		ok := true
		if pev.statusOK {
			if !store.ValidFeatureState(pev.status.State) {
				a.globalIssue(CodeGraphInvalid, field, "parent %s has state %q outside the native vocabulary", d.Slug, pev.status.State)
				ok = false
			}
			if pev.status.State == store.StateRejected {
				a.globalIssue(CodeGraphInvalid, field, "parent %s is rejected", d.Slug)
				ok = false
			}
			if d.SatisfiedBy != "" {
				switch {
				case pev.status.State != store.StateUpstreamMerged:
					a.globalIssue(CodeGraphInvalid, field, "satisfied_by needs parent state upstream_merged, not %s", pev.status.State)
					ok = false
				case !isFullOID(d.SatisfiedBy, oidLen):
					a.globalIssue(CodeGraphInvalid, field, "satisfied_by %q is not a full object ID", d.SatisfiedBy)
					ok = false
				case a.historyErr == nil:
					reach, err := a.c.repo.IsAncestor(d.SatisfiedBy, a.c.head)
					if err != nil {
						a.globalErr(field, err)
						ok = false
					} else if !reach {
						a.globalIssue(CodeGraphInvalid, field, "satisfied_by %s is not reachable from HEAD", d.SatisfiedBy)
						ok = false
					}
				}
			}
		}
		for _, is := range pev.issues {
			detail := string(is.code)
			if is.detail != "" {
				detail += ": " + is.detail
			}
			a.issues = append(a.issues, issue{code: CodeParentUnproved, field: field, detail: detail, exit: is.exit})
			ok = false
		}
		if pev.entry != nil && pev.recipeRead && pev.entry.RecipeSHA256 != pev.recipeSHA {
			code, detail := CodeParentCorrectionRequired, "generation records recipe "+orNone(pev.entry.RecipeSHA256)+", live recipe is "+orNone(pev.recipeSHA)
			if has, err := a.hasCorrectionEvidence(d.Slug); err != nil {
				a.globalErr(field, err)
			} else if has {
				code = CodeParentReceiptUnavailable
				detail += "; the parent has correction evidence this build cannot use as authority"
			}
			a.globalIssue(code, field, "%s", detail)
			ok = false
		}
		if ok && !pev.proved() {
			a.globalIssue(CodeParentUnproved, field, "parent %s proof was not evaluated", d.Slug)
			ok = false
		}
		if ok {
			bindable = append(bindable, d)
		}
	}
	return bindable
}

// hasCorrectionEvidence reports any entry in a feature's correction
// slot directory or in a binding-correction lane for it. An empty lane
// is not evidence (OL-D110 R1).
func (a *assessment) hasCorrectionEvidence(slug string) (bool, error) {
	dir, err := correctionSlotDir()
	if err != nil {
		return false, err
	}
	names, _, err := a.c.readDir(featureRel(slug, dir))
	if err != nil {
		return false, err
	}
	if len(names) > 0 {
		return true, nil
	}
	lane, _, err := a.c.readDir(recipereceipt.RecipeLaneRoot + "/" + slug)
	if err != nil || !contains(lane, "binding-correction") {
		return false, err
	}
	kind, present, err := a.c.kind(LaneDir(slug))
	if err != nil || !present || !kind.IsDir() {
		return err == nil, err
	}
	inner, _, err := a.c.readDir(LaneDir(slug))
	return len(inner) > 0, err
}

func correctionSlotDir() (string, error) {
	p, err := recipereceipt.CorrectionSlotPath(1)
	if err != nil {
		return "", err
	}
	return path.Dir(p), nil
}

// rowKey identifies a dependency row for substitution.
type rowKey struct{ slug, kind string }

// checkSubstitution compares the recorded rows with the live edges: a
// removed hard prerequisite needs an added hard replacement
// (`supersedes` alone is insufficient), and any removal needs a
// reviewed statement for every added parent. It returns the statements
// read, sorted by parent.
func (a *assessment) checkSubstitution(sub *evidence, live []store.Dependency) []statement {
	old := map[rowKey]bool{}
	for _, d := range sub.entry.Dependencies {
		old[rowKey{d.Slug, d.Kind}] = true
	}
	now := map[rowKey]bool{}
	for _, d := range live {
		now[rowKey{d.Slug, d.Kind}] = true
	}
	var removed, added []rowKey
	for _, d := range sub.entry.Dependencies {
		if k := (rowKey{d.Slug, d.Kind}); !now[k] {
			removed = append(removed, k)
		}
	}
	addedHard := false
	for _, d := range live {
		if k := (rowKey{d.Slug, d.Kind}); !old[k] {
			added = append(added, k)
			addedHard = addedHard || d.Kind == store.DependencyKindHard
		}
	}
	for _, k := range removed {
		if k.kind == store.DependencyKindHard && !addedHard {
			a.globalIssue(CodePrerequisiteRemoved, "old_dependencies."+k.slug, "hard prerequisite %s was removed with no added hard replacement", k.slug)
		}
	}
	if len(removed) == 0 {
		return nil
	}
	seen := map[string]bool{}
	var out []statement
	for _, k := range added {
		if seen[k.slug] {
			continue
		}
		seen[k.slug] = true
		rel := featureRel(sub.slug, relStatements+"/"+k.slug+".md")
		r, err := a.c.read(rel, recipereceipt.MaxStatementBytes+1)
		switch {
		case err != nil:
			a.globalErr(rel, err)
		case !r.present:
			a.globalIssue(CodeStatementMissing, rel, "substituting %s needs a reviewed prerequisite statement", k.slug)
		case len(r.data) == 0 || len(r.data) > recipereceipt.MaxStatementBytes || !utf8.Valid(r.data):
			a.globalIssue(CodeStatementInvalid, rel, "statement is %d bytes, valid UTF-8 %t", len(r.data), utf8.Valid(r.data))
		default:
			out = append(out, statement{parent: k.slug, rel: rel})
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].parent < out[j].parent })
	return out
}

type statement struct{ parent, rel string }

// hardClosure is the subject's hard-ancestry closure in topological
// order (parents first), with each node's hard parents.
func (a *assessment) hardClosure(sub *evidence) ([]string, map[string][]string, error) {
	parents := map[string][]string{}
	queue := []string{sub.slug}
	for len(queue) > 0 {
		slug := queue[0]
		queue = queue[1:]
		if _, seen := parents[slug]; seen {
			continue
		}
		st, err := a.statusOf(slug)
		if err != nil {
			return nil, nil, err
		}
		parents[slug] = []string{}
		if !st.ok {
			continue
		}
		set := map[string]bool{}
		for _, d := range st.status.DependsOn {
			if d.Kind == store.DependencyKindHard && canonical(d.Slug) && !set[d.Slug] {
				set[d.Slug] = true
				parents[slug] = append(parents[slug], d.Slug)
				queue = append(queue, d.Slug)
			}
		}
		sort.Strings(parents[slug])
	}
	graph := map[string][]store.Dependency{}
	for slug, ps := range parents {
		for _, p := range ps {
			graph[slug] = append(graph[slug], store.Dependency{Slug: p, Kind: store.DependencyKindHard})
		}
		if graph[slug] == nil {
			graph[slug] = nil
		}
	}
	order, err := store.TopologicalOrder(graph)
	if err != nil {
		return nil, parents, nil
	}
	return order, parents, nil
}

// diagnose walks the subject's hard ancestry parents first and reports
// every edge's state and the first inconsistent one. It is a diagnostic
// only: it never makes anything eligible and a parent's own stale rows
// are not the subject's blocker.
func (a *assessment) diagnose(sub *evidence) *Diagnostic {
	d := &Diagnostic{Edges: []EdgeView{}, Unknown: []EdgeView{}, SubjectProof: resultNotEvaluated}
	order, parents, err := a.hardClosure(sub)
	if err != nil {
		a.globalErr("diagnostic", err)
		return d
	}
	for _, child := range order {
		for _, parent := range parents[child] {
			e := a.edge(child, parent)
			if a.fatal != nil {
				return d
			}
			d.Edges = append(d.Edges, e)
			switch {
			case e.State == EdgeUnknown:
				d.Unknown = append(d.Unknown, e)
			case d.FirstInconsistent == nil && e.State != EdgeConsistent:
				first := e
				d.FirstInconsistent = &first
				if len(d.Unknown) > 0 {
					d.Caveat = fmt.Sprintf("%d earlier edge(s) are unknown; the first inconsistency may be earlier", len(d.Unknown))
				}
			}
		}
	}
	switch {
	case sub.checksPass():
		d.SubjectProof = "pass"
	case sub.checksFailed():
		d.SubjectProof = "fail"
	}
	d.PatchProof = sub.proofOf(patchChecks, false)
	d.RecipeProof = sub.proofOf([]string{checkGates, checkPostimage}, true)
	if d.SubjectProof != "pass" && len(sub.issues) > 0 {
		d.SubjectProofDetail = string(sub.issues[0].code) + ": " + sub.issues[0].detail
	}
	return d
}

func (a *assessment) edge(child, parent string) EdgeView {
	e := EdgeView{Child: child, Parent: parent}
	cev := a.evidenceOf(child, child == a.slug)
	pev := a.evidenceOf(parent, parent == a.slug)
	if cev.entry == nil {
		e.State, e.Detail = EdgeUnknown, child+" has no readable current generation"
		return e
	}
	if pev.entry == nil || !pev.recipeRead {
		e.State, e.Detail = EdgeUnknown, parent+" has no readable current generation and recipe"
		return e
	}
	patchSHA, ok := a.liveSHA(featureRel(parent, relPatch))
	if !ok {
		e.State, e.Detail = EdgeUnknown, parent+" canonical patch was not read"
		return e
	}
	// The diagnostic walks hard edges, so only a hard row records one.
	var row *store.GenerationDependency
	for i := range cev.entry.Dependencies {
		if r := &cev.entry.Dependencies[i]; r.Slug == parent && r.Kind == store.DependencyKindHard && row == nil {
			row = r
		}
	}
	if row == nil {
		e.State, e.Detail = EdgeInconsistent, fmt.Sprintf("%s generation %d records no hard row for %s", child, cev.entry.Generation, parent)
		return e
	}
	var diffs []string
	if row.ParentGeneration != pev.entry.Generation {
		diffs = append(diffs, fmt.Sprintf("parent_generation %d, current %d", row.ParentGeneration, pev.entry.Generation))
	}
	if row.ParentPatchSHA256 != patchSHA {
		diffs = append(diffs, fmt.Sprintf("parent_patch_sha256 %s, current %s", orNone(row.ParentPatchSHA256), orNone(patchSHA)))
	}
	if row.ParentRecipeSHA256 != pev.recipeSHA {
		diffs = append(diffs, fmt.Sprintf("parent_recipe_sha256 %s, current %s", orNone(row.ParentRecipeSHA256), orNone(pev.recipeSHA)))
	}
	switch {
	case len(diffs) > 0:
		e.State, e.Detail = EdgeInconsistent, strings.Join(diffs, "; ")
	case !pev.proved():
		e.State = EdgeParentProofFailed
		if len(pev.issues) > 0 {
			e.Detail = string(pev.issues[0].code) + ": " + pev.issues[0].detail
		}
	default:
		e.State = EdgeConsistent
	}
	return e
}

// liveSHA is the raw SHA-256 of a captured read ("" when absent).
func (a *assessment) liveSHA(rel string) (string, bool) {
	r, ok := a.c.live[rel]
	if !ok {
		return "", false
	}
	if !r.present {
		return "", true
	}
	return store.SHA256HexBytes(r.data), true
}

func (ev *evidence) checksPass() bool {
	if ev.entry == nil {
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

var patchChecks = []string{checkTrailers, checkSingleParent, checkPatchID, checkForward, checkReverse}

// proofOf summarizes a group of checks: fail when any failed, pass when
// every one passed, not-applicable when every one is (and may be),
// otherwise not-evaluated.
func (ev *evidence) proofOf(names []string, applicable bool) string {
	pass, na := true, applicable
	for _, name := range names {
		switch ev.checks[name] {
		case resultFailed:
			return "fail"
		case "", resultNotEvaluated:
			pass, na = false, false
		case "not-applicable":
		default:
			na = false
		}
	}
	switch {
	case na:
		return "not-applicable"
	case pass:
		return "pass"
	}
	return resultNotEvaluated
}

func (ev *evidence) checksFailed() bool {
	for _, r := range ev.checks {
		if r == resultFailed {
			return true
		}
	}
	return false
}

// Dependents classifications and snapshot comparisons.
const (
	DependentsComplete    = "complete"
	DependentsUnavailable = "unavailable"

	ClassDirectLive              = "direct-live"
	ClassDirectHistorical        = "direct-historical"
	ClassDirectLiveAndHistorical = "direct-live-and-historical"
	ClassTransitive              = "transitive"

	SnapshotMatchesOld      = "matches-old"
	SnapshotMatchesProposed = "matches-proposed"
	SnapshotMatchesBoth     = "matches-both"
	SnapshotDiffers         = "differs"
	SnapshotNoRow           = "no-row"
)

var errIncomplete = errors.New("incomplete")

// dependents inventories every feature's live reverse edges and every
// generation's historical rows naming the subject, then their
// transitive dependents over live and historical edges. Any unreadable,
// ambiguous or unrecognized entry makes the inventory unavailable, never
// smaller; every independent finding is kept, and an unavailable
// inventory lists no entries.
func (a *assessment) dependents(sub *evidence) *Dependents {
	out := &Dependents{State: DependentsComplete, Entries: []Dependent{}}
	var details []string
	fail := func(field string, err error) {
		if isStale(err) || recipereceipt.CodeOf(err) == recipereceipt.CodeLimitExceeded {
			if a.fatal == nil {
				a.fatal = err
			}
			return
		}
		is := issueOf(field, err)
		if errors.Is(err, errIncomplete) {
			is = issue{code: CodeDependentsUnavailable, field: field, detail: strings.TrimPrefix(err.Error(), "incomplete: "), exit: recipereceipt.ExitPolicy}
		} else {
			is.detail = string(is.code) + ": " + is.detail
			is.code = CodeDependentsUnavailable
		}
		a.issues = append(a.issues, is)
		details = append(details, is.detail)
	}
	names, _, err := a.c.readDir(relFeatures)
	if err != nil {
		fail(relFeatures, err)
		out.State, out.Detail = DependentsUnavailable, strings.Join(details, "; ")
		return out
	}
	type node struct {
		live       bool
		historical []int
		row        *store.GenerationDependency
		parents    map[string]bool
	}
	nodes := map[string]*node{}
	for _, name := range names {
		if a.fatal != nil {
			return out
		}
		if name == sub.slug {
			continue
		}
		rel := relFeatures + "/" + name
		kind, present, err := a.c.kind(rel)
		if err != nil {
			fail(rel, err)
			continue
		}
		if !present {
			fail(rel, fmt.Errorf("%w: %s vanished", errIncomplete, rel))
			continue
		}
		if kind.IsRegular() {
			continue
		}
		if kind&fs.ModeType != fs.ModeDir || !canonical(name) {
			fail(rel, fmt.Errorf("%w: %s is not a feature directory", errIncomplete, rel))
			continue
		}
		st, err := a.statusOf(name)
		if err != nil {
			fail(featureRel(name, relStatus), err)
			continue
		}
		mrel := featureRel(name, relManifest)
		r, err := a.c.read(mrel, recipereceipt.MaxFileBytes)
		if err != nil {
			fail(mrel, err)
			continue
		}
		if !st.present {
			if r.present {
				// History without a loadable feature cannot be classified
				// as live or not; the inventory cannot be complete.
				fail(featureRel(name, relStatus), fmt.Errorf("%w: %s has patch history but no status", errIncomplete, name))
			}
			continue
		}
		if !st.ok {
			fail(featureRel(name, relStatus), fmt.Errorf("%w: %s status does not load or is ambiguous", errIncomplete, name))
			continue
		}
		n := &node{parents: map[string]bool{}}
		for _, d := range st.status.DependsOn {
			n.parents[d.Slug] = true
			n.live = n.live || d.Slug == sub.slug
		}
		if r.present {
			if _, err := recipereceipt.ReadSubject(r.data); err != nil && recipereceipt.CodeOf(err) != recipereceipt.CodeSubjectAbsent {
				fail(mrel, fmt.Errorf("%w: %s manifest is ambiguous or over a cap: %v", errIncomplete, name, err))
				continue
			}
			m, err := store.DecodePatchGenerations(name, r.data)
			if err != nil {
				fail(mrel, fmt.Errorf("%w: %s manifest does not load: %v", errIncomplete, name, err))
				continue
			}
			for gi, g := range m.Generations {
				named := false
				for di, d := range g.Dependencies {
					n.parents[d.Slug] = true
					if d.Slug == sub.slug {
						named = true
						if gi == len(m.Generations)-1 && n.row == nil {
							n.row = &m.Generations[gi].Dependencies[di]
						}
					}
				}
				if named {
					n.historical = append(n.historical, g.Generation)
				}
			}
		}
		nodes[name] = n
	}
	if len(details) > 0 {
		out.State, out.Detail = DependentsUnavailable, strings.Join(details, "; ")
		return out
	}

	var slugs []string
	for s := range nodes {
		slugs = append(slugs, s)
	}
	sort.Strings(slugs)
	via := map[string]string{}
	var queue []string
	for _, s := range slugs {
		n := nodes[s]
		if n.live || len(n.historical) > 0 {
			via[s] = ""
			queue = append(queue, s)
		}
	}
	for len(queue) > 0 {
		x := queue[0]
		queue = queue[1:]
		for _, s := range slugs {
			if _, seen := via[s]; !seen && nodes[s].parents[x] {
				via[s] = x
				queue = append(queue, s)
			}
		}
	}
	for _, s := range slugs {
		v, ok := via[s]
		if !ok {
			continue
		}
		n := nodes[s]
		d := Dependent{Slug: s, Live: n.live, Historical: append([]int{}, n.historical...)}
		switch {
		case n.live && len(n.historical) > 0:
			d.Classification = ClassDirectLiveAndHistorical
		case n.live:
			d.Classification = ClassDirectLive
		case len(n.historical) > 0:
			d.Classification = ClassDirectHistorical
		default:
			d.Classification, d.Via = ClassTransitive, v
		}
		if d.Classification != ClassTransitive && sub.entry != nil && sub.recipeRead {
			d.Snapshot = snapshotClass(n.row, sub.entry, sub.recipeSHA)
		}
		out.Entries = append(out.Entries, d)
	}
	return out
}

// snapshotClass compares a dependent's current-generation row for the
// subject with the subject's current generation: the generation number
// and patch hash must both match before the recipe hash is compared
// with the recorded (old) and live (proposed) recipe. Historical rows
// are reported only as generation numbers, never as the snapshot.
func snapshotClass(row *store.GenerationDependency, e *store.PatchGeneration, proposed string) string {
	old := e.RecipeSHA256
	switch {
	case row == nil:
		return SnapshotNoRow
	case row.ParentGeneration != e.Generation || row.ParentPatchSHA256 != e.PatchSHA256:
		return SnapshotDiffers
	case row.ParentRecipeSHA256 == old && row.ParentRecipeSHA256 == proposed:
		return SnapshotMatchesBoth
	case row.ParentRecipeSHA256 == old:
		return SnapshotMatchesOld
	case row.ParentRecipeSHA256 == proposed:
		return SnapshotMatchesProposed
	}
	return SnapshotDiffers
}
