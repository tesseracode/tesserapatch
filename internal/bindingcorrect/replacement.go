package bindingcorrect

import (
	"io/fs"
	"sort"
	"strings"

	"github.com/tesseracode/tesserapatch/internal/recipereceipt"
	"github.com/tesseracode/tesserapatch/internal/store"
)

// substitution splits the recorded rows against the live edges.
func substitution(sub *evidence, live []store.Dependency) (removed, added []rowKey) {
	old := map[rowKey]bool{}
	for _, d := range sub.entry.Dependencies {
		old[rowKey{d.Slug, d.Kind}] = true
	}
	now := map[rowKey]bool{}
	for _, d := range live {
		now[rowKey{d.Slug, d.Kind}] = true
	}
	for _, d := range sub.entry.Dependencies {
		if k := (rowKey{d.Slug, d.Kind}); !now[k] {
			removed = append(removed, k)
		}
	}
	for _, d := range live {
		if k := (rowKey{d.Slug, d.Kind}); !old[k] {
			added = append(added, k)
		}
	}
	return removed, added
}

// replacementClosure is the hard prerequisite closure, at the captured
// HEAD, of every hard parent a substitution adds (each effective
// replacement B and its hard ancestors), sorted and unique. An ordinary
// subject that removes nothing has none: its hard ancestry stays a
// diagnostic.
func (a *assessment) replacementClosure(sub *evidence, live []store.Dependency) []string {
	removed, added := substitution(sub, live)
	if len(removed) == 0 {
		return nil
	}
	seen := map[string]bool{}
	var queue []string
	for _, k := range added {
		if k.kind == store.DependencyKindHard && !seen[k.slug] {
			seen[k.slug] = true
			queue = append(queue, k.slug)
		}
	}
	var out []string
	for len(queue) > 0 && len(out) < recipereceipt.MaxCorrectionParents {
		slug := queue[0]
		queue = queue[1:]
		out = append(out, slug)
		st, err := a.statusOf(slug)
		if err != nil {
			a.globalErr(featureRel(slug, relStatus), err)
			return out
		}
		if !st.ok {
			continue
		}
		for _, d := range st.status.DependsOn {
			if d.Kind == store.DependencyKindHard && canonical(d.Slug) && d.Slug != sub.slug && !seen[d.Slug] {
				seen[d.Slug] = true
				queue = append(queue, d.Slug)
			}
		}
	}
	if len(queue) > 0 {
		a.globalIssue(recipereceipt.CodeLimitExceeded, "replacement", "replacement closure exceeds %d features", recipereceipt.MaxCorrectionParents)
	}
	sort.Strings(out)
	return out
}

// checkReplacements proves every replacement closure member as current
// authority at the captured HEAD: a loadable status in the native state
// vocabulary that is not rejected, its own independently proved
// evidence with no recipe drift, and its canonical patch still present
// in HEAD's tree. Pending lanes were probed with the subject's. A
// failure is the subject's blocker; the replaced historical parent
// stays history and is never promoted.
func (a *assessment) checkReplacements(closure []string, live []store.Dependency) {
	if len(closure) == 0 || a.historyErr != nil {
		return
	}
	direct := map[string]bool{}
	for _, d := range live {
		direct[d.Slug] = true
	}
	head, err := a.c.repo.ReadCommit(a.c.head, recipereceipt.NewBudget())
	if err != nil {
		a.globalErr("replacement", err)
		return
	}
	for _, slug := range closure {
		field := "replacement." + slug
		fail := func(format string, args ...any) {
			a.globalIssue(CodeReplacementUnproved, field, format, args...)
		}
		pev := a.evidenceOf(slug, false)
		if a.fatal != nil {
			return
		}
		if direct[slug] {
			// checkParents already reported a direct parent's own
			// failures; only current content remains to prove.
			if pev.proved() && pev.statusOK && store.ValidFeatureState(pev.status.State) {
				a.checkPresent(slug, field, pev, head.Tree)
			}
			continue
		}
		switch {
		case pev.missing:
			fail("replacement closure member %s is not a tracked feature", slug)
			continue
		case !pev.statusOK:
			fail("replacement closure member %s has no loadable status", slug)
			continue
		case !store.ValidFeatureState(pev.status.State):
			fail("replacement closure member %s has state %q outside the native vocabulary", slug, pev.status.State)
			continue
		case pev.status.State == store.StateRejected:
			fail("replacement closure member %s is rejected", slug)
			continue
		}
		if len(pev.issues) > 0 {
			is := pev.issues[0]
			fail("replacement closure member %s is not proved: %s: %s", slug, is.code, is.detail)
			continue
		}
		if pev.entry != nil && pev.recipeRead && pev.entry.RecipeSHA256 != pev.recipeSHA {
			fail("replacement closure member %s needs its own correction: generation records recipe %s, live recipe is %s", slug, orNone(pev.entry.RecipeSHA256), orNone(pev.recipeSHA))
			continue
		}
		if !pev.proved() {
			fail("replacement closure member %s proof was not evaluated", slug)
			continue
		}
		a.checkPresent(slug, field, pev, head.Tree)
	}
}

// checkPresent proves that a replacement closure member's canonical
// patch is still present in the captured HEAD tree.
func (a *assessment) checkPresent(slug, field string, pev *evidence, tree string) {
	ok, detail, err := a.c.repo.PatchPresentAt(pev.patch, tree)
	if err != nil {
		a.globalErr(field, err)
		return
	}
	if !ok {
		a.globalIssue(CodeReplacementUnproved, field, "replacement closure member %s's patch is no longer present at HEAD: %s", slug, strings.TrimSpace(detail))
	}
}

// supersederHealthy mirrors store.supersederIsHealthyForValidation
// (ADR-028 D5): an applied, active or upstream-merged feature whose
// reconcile outcome is not blocked.
func supersederHealthy(st store.FeatureStatus) bool {
	switch st.State {
	case store.StateApplied, store.StateActive, store.StateUpstreamMerged:
	default:
		return false
	}
	switch st.Reconcile.Outcome {
	case store.ReconcileBlockedRequiresHuman, store.ReconcileBlockedTooManyConflicts, store.ReconcileBlocked, store.ReconcileShadowAwaiting:
		return false
	}
	return true
}

// checkSupersession applies native Superseder Rule 6
// (internal/store/validation.go) to the captured graph: no live
// supersedes target of the subject may already have another healthy
// superseder (the subject is presumed healthy), and no replacement
// closure member may itself be superseded by a healthy feature.
func (a *assessment) checkSupersession(sub *evidence, live []store.Dependency, closure []string) {
	targets := map[string]bool{}
	for _, d := range live {
		if d.Kind == store.DependencyKindSupersedes {
			targets[d.Slug] = true
		}
	}
	members := map[string]bool{}
	for _, s := range closure {
		members[s] = true
	}
	if len(targets) == 0 && len(members) == 0 {
		return
	}
	names, _, err := a.c.readDir(relFeatures)
	if err != nil {
		a.globalErr(relFeatures, err)
		return
	}
	unavailable := func(format string, args ...any) {
		a.globalIssue(CodeSupersessionConflict, "supersedes", "Rule 6 cannot be established: "+format, args...)
	}
	for _, name := range names {
		if name == sub.slug {
			continue
		}
		rel := relFeatures + "/" + name
		kind, present, err := a.c.kind(rel)
		if err != nil {
			a.globalErr(rel, err)
			return
		}
		if !present || kind.IsRegular() {
			continue
		}
		if kind&fs.ModeType != fs.ModeDir || !canonical(name) {
			unavailable("%s is not a feature directory", rel)
			continue
		}
		st, err := a.statusOf(name)
		if err != nil {
			a.globalErr(featureRel(name, relStatus), err)
			return
		}
		if !st.present {
			continue
		}
		if !st.ok {
			unavailable("%s status does not load or is ambiguous", name)
			continue
		}
		if !supersederHealthy(st.status) {
			continue
		}
		for _, d := range st.status.DependsOn {
			if d.Kind != store.DependencyKindSupersedes {
				continue
			}
			if targets[d.Slug] {
				a.globalIssue(CodeSupersessionConflict, "depends_on."+d.Slug,
					"target %s is already superseded by healthy feature %s; %s would be a second superseder (Rule 6, ADR-028 D5)", d.Slug, name, sub.slug)
			}
			if members[d.Slug] {
				a.globalIssue(CodeReplacementUnproved, "replacement."+d.Slug,
					"replacement closure member %s is superseded by healthy feature %s", d.Slug, name)
			}
		}
	}
}
