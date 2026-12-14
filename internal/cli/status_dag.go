// status --dag rendering (M14.4 / Chunk A).
//
// Renders the feature dependency DAG as an ASCII tree, or as JSON for
// harness consumption. Reads only FeatureStatus.Reconcile.Outcome via
// store.LoadFeatureStatus — never artifacts/reconcile-session.json
// (ADR-010 D5 + ADR-011 source-truth guard).
//
// Hard deps render as `─►`; soft deps render as `┄►`. Each node prints
// `<slug> [<state>] <effective-outcome>` with composable labels suffixed
// in `(label, label)`.
//
// Cycle-safe: the renderer uses DetectCycles + a per-walk visited set so
// it can never recurse infinitely on a malformed graph. When cycles are
// present the tree falls back to a flat slug list and the cycle path is
// surfaced as a warning.
//
// Determinism: roots and child arrays are sorted by slug so output is
// stable across runs (golden-test friendly).

package cli

import (
	"encoding/json"
	"fmt"
	"io"
	"sort"
	"strings"

	"github.com/spf13/cobra"

	"github.com/tesseracode/tesserapatch/internal/bindingcorrect"
	"github.com/tesseracode/tesserapatch/internal/store"
	"github.com/tesseracode/tesserapatch/internal/workflow"
)

// dagJSONNode is the per-feature record emitted by `status --dag --json`.
//
// `DependentBroken` + `BrokenRefs` mirror the non-DAG `--json` shape
// emitted by statusCmd in cobra.go (feat-amend-dependent-warning rev-1).
// Field names, casing, and `omitempty` semantics are intentionally
// identical so a consumer can union-parse either payload.
type dagJSONNode struct {
	Slug                  string                 `json:"slug"`
	State                 store.FeatureState     `json:"state"`
	Outcome               string                 `json:"outcome,omitempty"`
	Effective             string                 `json:"effective_outcome,omitempty"`
	Labels                []store.ReconcileLabel `json:"labels,omitempty"`
	FreshnessLabel        store.ReconcileLabel   `json:"freshness_label,omitempty"`
	Verify                *store.VerifyRecord    `json:"verify,omitempty"`
	DependsOn             []dagJSONEdge          `json:"depends_on,omitempty"`
	Dependents            []dagJSONEdge          `json:"dependents,omitempty"`
	DependentBroken       bool                   `json:"dependent_broken,omitempty"`
	ParentGenerationStale bool                   `json:"parent_generation_stale,omitempty"`
	BrokenRefs            []dagJSONBrokenRef     `json:"broken_refs,omitempty"`
	// ADR-053 C3: present only for a feature holding a correction
	// receipt slot; informational only, like the non-DAG payload.
	BindingCorrection *bindingcorrect.FeatureCorrections `json:"binding_correction,omitempty"`
}

// dagJSONBrokenRef mirrors the per-ref record in the non-DAG `--json`
// payload (cobra.go's anonymous `brokenRefJSON` struct).
type dagJSONBrokenRef struct {
	Kind    string `json:"kind"`
	SHA     string `json:"sha"`
	Feature string `json:"feature"`
}

type dagJSONEdge struct {
	Slug        string `json:"slug"`
	Kind        string `json:"kind"`
	SatisfiedBy string `json:"satisfied_by,omitempty"`
}

// dagChildEdge is the per-parent adjacency entry used by the tree
// renderer. The kind comes from the *child's* depends_on declaration.
type dagChildEdge struct {
	slug string
	kind string
}

// dagJSONPayload is the top-level shape for `--dag --json`.
type dagJSONPayload struct {
	Scope    string        `json:"scope"`
	Features []dagJSONNode `json:"features"`
	Roots    []string      `json:"roots"`
	Warnings []string      `json:"warnings,omitempty"`
	Cycle    []string      `json:"cycle,omitempty"`
}

// runStatusDAG is the entry point invoked from statusCmd when --dag is set.
// scopeSlug "" means "render whole DAG"; non-empty narrows to that feature
// plus its full transitive parent and child sets.
//
// `brokenByFeature` is the precomputed broken-refs map from
// store.CollectBrokenRefs (feat-amend-dependent-warning rev-1). The
// caller is responsible for collecting it once per CLI invocation;
// renderers must NOT recompute it (single source of truth). Pass nil
// when no broken-refs overlay is desired (e.g. tests).
func runStatusDAG(out io.Writer, s *store.Store, scopeSlug string, asJSON bool, brokenByFeature map[string][]store.FeatureRef) error {
	features, err := s.ListFeatures()
	if err != nil {
		return err
	}
	if scopeSlug != "" {
		// Validate the slug exists before scoping.
		if _, err := s.LoadFeatureStatus(scopeSlug); err != nil {
			return fmt.Errorf("feature %q not found", scopeSlug)
		}
	}

	graph := make(map[string][]store.Dependency, len(features))
	byslug := make(map[string]store.FeatureStatus, len(features))
	for _, f := range features {
		graph[f.Slug] = f.DependsOn
		byslug[f.Slug] = f
	}

	cyc, _ := store.DetectCycles(graph)
	scoped := scopeSet(graph, scopeSlug)

	var inScopeSlugs []string
	for _, f := range features {
		if inScope(scoped, f.Slug) {
			inScopeSlugs = append(inScopeSlugs, f.Slug)
		}
	}
	corrections := readCorrections(s, inScopeSlugs, false)
	if asJSON {
		return writeDAGJSON(out, s, features, byslug, graph, scoped, scopeSlug, cyc, brokenByFeature, corrections)
	}
	if err := writeDAGTree(out, s, features, byslug, graph, scoped, scopeSlug, cyc, brokenByFeature); err != nil {
		return err
	}
	if !corrections.Empty() {
		fmt.Fprintln(out, "")
		writeCorrectionsBlock(out, corrections)
	}
	return nil
}

// scopeSet returns the slug set to render. When scopeSlug == "" it
// returns nil (meaning "every feature is in scope"). Otherwise the
// returned set is the union of scopeSlug, all transitive parents, and
// all transitive children — visited via BFS so cycles cannot loop.
func scopeSet(graph map[string][]store.Dependency, scopeSlug string) map[string]struct{} {
	if scopeSlug == "" {
		return nil
	}
	out := map[string]struct{}{scopeSlug: {}}

	// Upward (parents): follow depends_on.
	queue := []string{scopeSlug}
	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]
		for _, d := range graph[cur] {
			if _, seen := out[d.Slug]; seen {
				continue
			}
			out[d.Slug] = struct{}{}
			queue = append(queue, d.Slug)
		}
	}

	// Downward (children): reverse adjacency.
	rev := make(map[string][]string, len(graph))
	for child, deps := range graph {
		for _, d := range deps {
			rev[d.Slug] = append(rev[d.Slug], child)
		}
	}
	queue = []string{scopeSlug}
	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]
		for _, child := range rev[cur] {
			if _, seen := out[child]; seen {
				continue
			}
			out[child] = struct{}{}
			queue = append(queue, child)
		}
	}
	return out
}

// inScope reports whether slug should be rendered.
func inScope(scoped map[string]struct{}, slug string) bool {
	if scoped == nil {
		return true
	}
	_, ok := scoped[slug]
	return ok
}

// writeDAGTree renders the ASCII tree.
func writeDAGTree(
	out io.Writer,
	s *store.Store,
	features []store.FeatureStatus,
	byslug map[string]store.FeatureStatus,
	graph map[string][]store.Dependency,
	scoped map[string]struct{},
	scopeSlug string,
	cycle []string,
	brokenByFeature map[string][]store.FeatureRef,
) error {
	if scopeSlug != "" {
		fmt.Fprintf(out, "DAG (scope: %s)\n", scopeSlug)
	} else {
		fmt.Fprintln(out, "DAG (all features)")
	}

	// Pre-compute child adjacency in render order (sorted by slug). Each
	// entry includes the kind from the child's depends_on declaration.
	children := make(map[string][]dagChildEdge, len(graph))
	for child, deps := range graph {
		for _, d := range deps {
			children[d.Slug] = append(children[d.Slug], dagChildEdge{slug: child, kind: d.Kind})
		}
	}
	for parent := range children {
		sort.Slice(children[parent], func(i, j int) bool {
			return children[parent][i].slug < children[parent][j].slug
		})
	}

	// Cycle handling: when DetectCycles returned a path, fall back to a
	// flat slug list and surface the warning. Don't attempt to recurse —
	// the caller may have a malformed graph and we must never hang.
	if len(cycle) > 0 {
		fmt.Fprintf(out, "  ⚠ cycle detected: %s\n", strings.Join(cycle, " -> "))
		fmt.Fprintln(out, "  (showing flat list; resolve cycle to render tree)")
		slugs := make([]string, 0, len(features))
		for _, f := range features {
			if !inScope(scoped, f.Slug) {
				continue
			}
			slugs = append(slugs, f.Slug)
		}
		sort.Strings(slugs)
		for _, sl := range slugs {
			fmt.Fprintf(out, "  - %s\n", renderNodeLine(s, byslug[sl], brokenByFeature[sl]))
		}
		return nil
	}

	// Roots: in-scope slugs whose parents are entirely out-of-scope (or
	// who have no parents at all). For the unscoped render this is the
	// natural "no depends_on" set; for a scoped render rooted at a slug
	// the upward chain becomes the single root for that subtree.
	roots := computeRoots(features, graph, scoped)
	if len(roots) == 0 && scoped != nil {
		// Defensive — scopeSet always includes scopeSlug so we should
		// always have at least one root. But if not, list flat.
		fmt.Fprintln(out, "  (no root nodes in scope)")
		return nil
	}
	if len(roots) == 0 {
		fmt.Fprintln(out, "  (no features)")
		return nil
	}

	visited := make(map[string]struct{}, len(features))
	for _, root := range roots {
		walkTree(out, s, byslug, children, scoped, visited, root, "", "", true, brokenByFeature)
	}

	// Surface unreached in-scope slugs (e.g. orphan children of out-of-
	// scope parents) so the user sees every feature exactly once.
	var orphans []string
	for _, f := range features {
		if !inScope(scoped, f.Slug) {
			continue
		}
		if _, ok := visited[f.Slug]; !ok {
			orphans = append(orphans, f.Slug)
		}
	}
	sort.Strings(orphans)
	if len(orphans) > 0 {
		fmt.Fprintln(out, "")
		fmt.Fprintln(out, "Orphans (parents out of scope):")
		for _, o := range orphans {
			fmt.Fprintf(out, "  - %s\n", renderNodeLine(s, byslug[o], brokenByFeature[o]))
		}
	}
	return nil
}

// computeRoots returns the slugs to start tree rendering from. A slug is
// a root when it is in scope and has no in-scope parents.
func computeRoots(features []store.FeatureStatus, graph map[string][]store.Dependency, scoped map[string]struct{}) []string {
	var roots []string
	for _, f := range features {
		if !inScope(scoped, f.Slug) {
			continue
		}
		hasInScopeParent := false
		for _, d := range graph[f.Slug] {
			if inScope(scoped, d.Slug) {
				hasInScopeParent = true
				break
			}
		}
		if !hasInScopeParent {
			roots = append(roots, f.Slug)
		}
	}
	sort.Strings(roots)
	return roots
}

// walkTree renders one node and recurses into its children, indenting
// with `prefix`. `connector` is the inbound arrow (e.g. "─► " for hard,
// "┄► " for soft) — empty for the root. `last` controls whether the
// branch glyph is `└` vs `├`. Cycle-safe via the visited set: a slug is
// printed once; subsequent visits show "(...already shown...)".
func walkTree(
	out io.Writer,
	s *store.Store,
	byslug map[string]store.FeatureStatus,
	children map[string][]dagChildEdge,
	scoped map[string]struct{},
	visited map[string]struct{},
	slug, prefix, connector string,
	last bool,
	brokenByFeature map[string][]store.FeatureRef,
) {
	st, ok := byslug[slug]
	if !ok {
		fmt.Fprintf(out, "%s%s%s (missing)\n", prefix, connector, slug)
		return
	}
	if _, seen := visited[slug]; seen {
		fmt.Fprintf(out, "%s%s%s (already shown above)\n", prefix, connector, slug)
		return
	}
	visited[slug] = struct{}{}

	fmt.Fprintf(out, "%s%s%s\n", prefix, connector, renderNodeLine(s, st, brokenByFeature[slug]))

	kids := children[slug]
	// Determine in-scope kids and preserve order.
	inScopeKids := kids[:0:0]
	for _, k := range kids {
		if inScope(scoped, k.slug) {
			inScopeKids = append(inScopeKids, k)
		}
	}
	for i, k := range inScopeKids {
		isLast := i == len(inScopeKids)-1
		var branch, childPrefix string
		if isLast {
			branch = "└"
			childPrefix = prefix + "  "
		} else {
			branch = "├"
			childPrefix = prefix + "│ "
		}
		// Connector reflects edge kind (hard vs soft).
		arrow := "─► "
		if k.kind == store.DependencyKindSoft {
			arrow = "┄► "
		}
		walkTree(out, s, byslug, children, scoped, visited, k.slug, childPrefix, branch+arrow, isLast, brokenByFeature)
	}
	_ = last
}

// renderNodeLine formats one feature node: `slug [state] outcome (labels)`.
// The `s` parameter is used to derive the read-time freshness label
// (Slice B / ADR-013 D5) and the read-time supersession overlay labels
// (v0.12.0 Wave α / ADR-028 D4). Pass nil to skip both derivations
// (e.g. in tests that don't care about the read-time overlay).
//
// `brokenRefs` is the slice of broken FeatureRefs for this feature (or
// nil/empty if none). When non-empty, the LabelDependentBroken overlay
// is composed onto the rendered label set
// (feat-amend-dependent-warning rev-1).
func renderNodeLine(s *store.Store, st store.FeatureStatus, brokenRefs []store.FeatureRef) string {
	var freshness store.ReconcileLabel
	var supersession []store.ReconcileLabel
	parentStale := false
	if s != nil {
		freshness = workflow.DeriveFreshnessLabel(s, st)
		parentStale = workflow.ParentGenerationStale(s, st.Slug)
		supersession = workflow.DeriveSupersessionLabels(s, st)
	}
	return renderNodeLineWithFreshness(st, freshness, parentStale, brokenRefs, supersession)
}

// renderNodeLineWithFreshness is the freshness-aware variant. Callers
// that have a *store.Store available pass the derived freshness label,
// `parentStale` flag, and pre-computed supersession label slice in;
// callers without one pass "", false, nil.
//
// `brokenRefs` overlays the dependent-broken label when non-empty
// (feat-amend-dependent-warning rev-1). nil is safe.
//
// `supersession` is the pre-computed set of read-time supersession
// overlay labels from workflow.DeriveSupersessionLabels (ADR-028 D4).
// nil is safe.
func renderNodeLineWithFreshness(st store.FeatureStatus, freshness store.ReconcileLabel, parentStale bool, brokenRefs []store.FeatureRef, supersession []store.ReconcileLabel) string {
	out := fmt.Sprintf("%s [%s]", st.Slug, st.State)
	if eff := st.Reconcile.EffectiveOutcome(); eff != "" {
		out += " " + eff
	}
	labels := mergedLabels(st, freshness)
	if parentStale {
		labels = appendLabel(labels, store.LabelParentGenerationStale)
	}
	if len(brokenRefs) > 0 {
		labels = appendLabel(labels, store.LabelDependentBroken)
	}
	// v0.12.0 rev-1 (F-SEXT-2): supersession labels arrive from
	// DeriveSupersessionLabels already in the PRD §4.3 / ADR-028 D4
	// locked severity order (`stale-superseder`, `orphan-superseder`,
	// `superseded-by <slug>`, `active-superseder`). Appending via the
	// alpha-sorting `appendLabel` here would violate the locked
	// contract, so preserve the input order and dedupe manually.
	for _, l := range supersession {
		labels = appendLabelPreserveOrder(labels, l)
	}
	if len(labels) > 0 {
		strs := make([]string, len(labels))
		for i, l := range labels {
			strs[i] = string(l)
		}
		out += " (" + strings.Join(strs, ", ") + ")"
	}
	return out
}

// mergedLabels returns the persisted M14.3 set + the freshness label
// (if non-empty), sorted alphabetically. The freshness label is NOT
// persisted (D4) — render-layer callers compose it on demand.
func mergedLabels(st store.FeatureStatus, freshness store.ReconcileLabel) []store.ReconcileLabel {
	if freshness == "" && len(st.Reconcile.Labels) == 0 {
		return nil
	}
	seen := make(map[store.ReconcileLabel]struct{}, len(st.Reconcile.Labels)+1)
	out := make([]store.ReconcileLabel, 0, len(st.Reconcile.Labels)+1)
	for _, l := range st.Reconcile.Labels {
		if _, ok := seen[l]; ok {
			continue
		}
		seen[l] = struct{}{}
		out = append(out, l)
	}
	if freshness != "" {
		if _, ok := seen[freshness]; !ok {
			out = append(out, freshness)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i] < out[j] })
	return out
}

// writeDAGJSON renders the JSON shape consumed by harnesses and tests.
//
// `brokenByFeature` is the precomputed broken-refs map. When a slug
// appears in the map, the emitted node carries `dependent_broken: true`
// and a `broken_refs` array shaped identically to the non-DAG `--json`
// payload (feat-amend-dependent-warning rev-1).
func writeDAGJSON(
	out io.Writer,
	s *store.Store,
	features []store.FeatureStatus,
	byslug map[string]store.FeatureStatus,
	graph map[string][]store.Dependency,
	scoped map[string]struct{},
	scopeSlug string,
	cycle []string,
	brokenByFeature map[string][]store.FeatureRef,
	corrections bindingcorrect.Readout,
) error {
	scope := "all"
	if scopeSlug != "" {
		scope = scopeSlug
	}
	payload := dagJSONPayload{Scope: scope}

	// dependents map: parent → []child edges.
	dependents := make(map[string][]dagJSONEdge, len(graph))
	for child, deps := range graph {
		for _, d := range deps {
			dependents[d.Slug] = append(dependents[d.Slug], dagJSONEdge{Slug: child, Kind: d.Kind})
		}
	}
	for k := range dependents {
		sort.Slice(dependents[k], func(i, j int) bool {
			return dependents[k][i].Slug < dependents[k][j].Slug
		})
	}

	for _, f := range features {
		if !inScope(scoped, f.Slug) {
			continue
		}
		// Slice B (ADR-013 D5): derive the freshness label at render
		// time and merge it into the labels array. Persisted
		// Reconcile.Labels carries only M14.3 entries.
		freshness := workflow.DeriveFreshnessLabel(s, f)
		labels := mergedLabels(f, freshness)
		parentStale := workflow.ParentGenerationStale(s, f.Slug)
		if parentStale {
			labels = appendLabel(labels, store.LabelParentGenerationStale)
		}
		var brokenJSON []dagJSONBrokenRef
		if refs := brokenByFeature[f.Slug]; len(refs) > 0 {
			labels = appendLabel(labels, store.LabelDependentBroken)
			brokenJSON = make([]dagJSONBrokenRef, len(refs))
			for j, r := range refs {
				brokenJSON[j] = dagJSONBrokenRef{Kind: r.Kind, SHA: r.SHA, Feature: r.Feature}
			}
		}
		// v0.12.0 Wave α (ADR-028 D4): derive supersession overlay
		// labels at render time and merge them into the labels array.
		// Same discipline as freshness — never persisted, always
		// recomputed from the current graph.
		//
		// v0.12.0 rev-1 (F-SEXT-2): DeriveSupersessionLabels already
		// returns the locked severity-first order per PRD §4.3 / ADR-028
		// D4. Use appendLabelPreserveOrder to keep the sequence instead
		// of re-sorting alphabetically.
		for _, l := range workflow.DeriveSupersessionLabels(s, f) {
			labels = appendLabelPreserveOrder(labels, l)
		}
		node := dagJSONNode{
			Slug:                  f.Slug,
			State:                 f.State,
			Outcome:               string(f.Reconcile.Outcome),
			Effective:             f.Reconcile.EffectiveOutcome(),
			Labels:                labels,
			FreshnessLabel:        freshness,
			Verify:                f.Verify,
			DependentBroken:       len(brokenJSON) > 0,
			ParentGenerationStale: parentStale,
			BrokenRefs:            brokenJSON,
			BindingCorrection:     corrections.Find(f.Slug),
		}
		for _, d := range f.DependsOn {
			node.DependsOn = append(node.DependsOn, dagJSONEdge{
				Slug:        d.Slug,
				Kind:        d.Kind,
				SatisfiedBy: d.SatisfiedBy,
			})
		}
		for _, e := range dependents[f.Slug] {
			node.Dependents = append(node.Dependents, e)
		}
		payload.Features = append(payload.Features, node)
	}

	payload.Roots = computeRoots(features, graph, scoped)
	if len(cycle) > 0 {
		payload.Cycle = cycle
		payload.Warnings = append(payload.Warnings, fmt.Sprintf("cycle detected: %s", strings.Join(cycle, " -> ")))
	}

	data, err := json.MarshalIndent(payload, "", "  ")
	if err != nil {
		return err
	}
	fmt.Fprintf(out, "%s\n", data)
	return nil
}

// statusDagFlagWired is the boolean flag added to statusCmd. Helper kept
// in this file so the wiring stays adjacent to the renderer.
func wireStatusDagFlag(cmd *cobra.Command) {
	cmd.Flags().Bool("dag", false, "Render the feature dependency DAG (ASCII tree)")
}

// appendLabel appends `label` to `labels` if not already present and
// returns the result, preserving alphabetical sort order. Used to
// compose the v0.7.0 dependent-broken overlay onto an already-sorted
// label slice produced by mergedLabels.
func appendLabel(labels []store.ReconcileLabel, label store.ReconcileLabel) []store.ReconcileLabel {
	for _, l := range labels {
		if l == label {
			return labels
		}
	}
	out := append(labels, label)
	sort.Slice(out, func(i, j int) bool { return out[i] < out[j] })
	return out
}

// appendLabelPreserveOrder is the sibling of appendLabel that dedupes
// but does NOT re-sort. Used for label groups whose emit order is
// externally locked — currently the supersession overlay (PRD §4.3 /
// ADR-028 D4 severity order, v0.12.0 rev-1 F-SEXT-2). Appended labels
// land at the end of the slice in the order they are supplied.
func appendLabelPreserveOrder(labels []store.ReconcileLabel, label store.ReconcileLabel) []store.ReconcileLabel {
	for _, l := range labels {
		if l == label {
			return labels
		}
	}
	return append(labels, label)
}

// sortStringsAsc sorts in place. Wrapper kept local so the dependent-
// broken status emission stays self-contained without pulling sort
// into cobra.go's import set.
func sortStringsAsc(s []string) { sort.Strings(s) }

// abbrevSHA returns the first 7 characters of `sha` (git's default
// short form), or `sha` itself if shorter. Used for the
// dependent-broken status line.
func abbrevSHA(sha string) string {
	if len(sha) <= 7 {
		return sha
	}
	return sha[:7]
}
