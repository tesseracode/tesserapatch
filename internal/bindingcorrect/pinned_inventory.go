package bindingcorrect

import (
	"fmt"
	"maps"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/tesseracode/tesserapatch/internal/recipeinventory"
	rr "github.com/tesseracode/tesserapatch/internal/recipereceipt"
	"github.com/tesseracode/tesserapatch/internal/store"
)

// These are observations, not eligibility. A nil graph or closure was not
// established. Counts on an interrupted inventory cover decoded owners only.
type pinnedInventory struct {
	Pin, Child, Old, Successor string
	Statuses, StatusBytes      int
	Before, After              *inventoryGraph
	BeforeEdges, AfterEdges    map[string][]store.Dependency
	Closure                    []string
	Generations                map[string]*inventoryGeneration
	Agreements                 []inventoryAgreement
	Proposed                   *store.GenerationDependency
	Contradicted, Unknown      []string
}

type inventoryGraph struct {
	Hard, Soft, Supersedes int
	Cycle                  []string
	Problems               []string
}

func (r *pinnedInventory) read(c *rr.CommittedReader, path string, kind rr.EntryKind) (rr.CommittedEntry, bool) {
	e, err := c.Lookup(path, rr.MaxFileBytes, kind == rr.EntryBlob)
	if err != nil {
		r.Unknown = append(r.Unknown, fmt.Sprintf("%s: %s: %v", path, rr.CodeOf(err), err))
		return e, false
	}
	if e.Kind != kind {
		r.Unknown = append(r.Unknown, fmt.Sprintf("%s: expected %s, found %s", path, kind, e.Kind))
		return e, false
	}
	return e, true
}

// The caller supplies the verified pin's reader, including the invocation
// budget. Never consult HEAD, live files or slots.
func diagnosePinnedInventory(c *rr.CommittedReader, child, old, successor string) pinnedInventory {
	r := pinnedInventory{Pin: c.Commit(), Child: child, Old: old, Successor: successor}
	if !canonical(child) || !canonical(old) || !canonical(successor) || child == old || child == successor || old == successor {
		r.Contradicted = append(r.Contradicted, "expected three distinct canonical slugs")
		r.Unknown = append(r.Unknown, "graphs and closure not evaluated")
		return r
	}
	return r.readInventory(c, true)
}

func (r pinnedInventory) readInventory(c *rr.CommittedReader, generations bool) pinnedInventory {
	cfg, ok := r.read(c, relConfig, rr.EntryBlob)
	if !ok {
		return r
	}
	if !utf8.Valid(cfg.Data) || !explicitDAGSetting(string(cfg.Data)) {
		r.Unknown = append(r.Unknown, relConfig+": ambiguous or unsupported DAG setting")
		return r
	}
	if !store.ParseConfig(string(cfg.Data)).DAGEnabled() {
		r.Contradicted = append(r.Contradicted, relConfig+": features_dependencies disabled")
	}
	dir, ok := r.read(c, relFeatures, rr.EntryTree)
	if !ok {
		return r
	}
	if len(dir.Names) > recipeinventory.MaxEntries {
		r.Unknown = append(r.Unknown, fmt.Sprintf("%s: %s: %d entries", relFeatures, rr.CodeLimitExceeded, len(dir.Names)))
		return r
	}
	nodes := map[string]store.FeatureStatus{}
	for _, name := range dir.Names {
		if !canonical(name) {
			r.Unknown = append(r.Unknown, fmt.Sprintf("unsupported owner %q", name))
			continue
		}
		path := featureRel(name, relStatus)
		e, ok := r.read(c, path, rr.EntryBlob)
		if !ok {
			return r
		}
		st, err := decodeStatus(e.Data)
		if err != nil || st.Slug != name {
			r.Unknown = append(r.Unknown, path+": invalid, ambiguous or mismatched status")
			continue
		}
		if len(st.DependsOn) > rr.MaxCorrectionParents {
			r.Unknown = append(r.Unknown, fmt.Sprintf("%s: %s: %d parents", path, rr.CodeLimitExceeded, len(st.DependsOn)))
			return r
		}
		r.Statuses++
		r.StatusBytes += len(e.Data)
		if !store.ValidFeatureState(st.State) {
			r.Contradicted = append(r.Contradicted, fmt.Sprintf("%s: invalid state %q", name, st.State))
			r.Unknown = append(r.Unknown, name+": Rule 6 health unknown")
		}
		nodes[name] = st
	}
	if len(r.Unknown) == 0 {
		r.assessGraphs(nodes)
		if generations && r.Closure != nil {
			r.assessGenerations(c, nodes)
		}
	}
	return r
}

// The native decoder defaults even unrecognized values to true. Do not
// report that fallback as evidence of an explicit committed setting.
func explicitDAGSetting(config string) bool {
	found := false
	for line := range strings.SplitSeq(config, "\n") {
		line, _, _ = strings.Cut(line, " #")
		key, value, ok := strings.Cut(line, ":")
		if strings.TrimSpace(key) != "features_dependencies" {
			continue
		}
		if found || !ok || key != "features_dependencies" {
			return false
		}
		switch strings.TrimSpace(value) {
		case "true", "false", `"true"`, `"false"`, "'true'", "'false'":
			found = true
		default:
			return false
		}
	}
	return found
}

func (r *pinnedInventory) assessGraphs(nodes map[string]store.FeatureStatus) {
	names := slices.Sorted(maps.Keys(nodes))
	graph := make(map[string][]store.Dependency, len(nodes))
	for name, st := range nodes {
		graph[name] = st.DependsOn
	}
	r.Before, _ = r.inspectInventoryGraph("before", names, nodes, graph)
	r.BeforeEdges = maps.Clone(graph)
	if r.Child == "" {
		return
	}
	for _, name := range []string{r.Child, r.Old, r.Successor} {
		if _, ok := nodes[name]; !ok {
			r.Contradicted = append(r.Contradicted, name+": missing feature")
			r.Unknown = append(r.Unknown, "after graph and closure not evaluated")
			return
		}
	}
	edges := slices.Clone(graph[r.Child])
	index := -1
	for i, d := range edges {
		if d.Slug == r.Old {
			if index != -1 || d.Kind != store.DependencyKindHard || d.SatisfiedBy != "" {
				index = -1
				break
			}
			index = i
		}
	}
	if index < 0 {
		r.Contradicted = append(r.Contradicted, r.Child+" -> "+r.Old+": expected one direct unqualified hard edge")
		r.Unknown = append(r.Unknown, "after graph and closure not evaluated")
		return
	}
	edges[index].Slug = r.Successor
	graph[r.Child] = edges
	after, healthy := r.inspectInventoryGraph("after", names, nodes, graph)
	r.After = after
	r.AfterEdges = graph
	// Rule 6 presumes the proposed subject healthy only for a write.
	// Do not change either inventory's observed owner counts.
	for _, d := range edges {
		if d.Kind != store.DependencyKindSupersedes {
			continue
		}
		for _, owner := range healthy[d.Slug] {
			if owner != r.Child {
				r.Contradicted = append(r.Contradicted, fmt.Sprintf("proposed child write: %s and %s both supersede %s", r.Child, owner, d.Slug))
			}
		}
	}
	if !slices.Equal(healthy[r.Old], []string{r.Successor}) {
		r.Contradicted = append(r.Contradicted, fmt.Sprintf("%s: expected sole healthy superseder %s, found %v", r.Old, r.Successor, healthy[r.Old]))
	}
	// Include OLD in the pinned 16-member bound, not in current authority.
	seen := map[string]bool{r.Child: true}
	queue := []string{r.Child}
	complete := true
	for i := 0; i < len(queue); i++ {
		name := queue[i]
		for _, d := range graph[name] {
			if d.Kind != store.DependencyKindHard || seen[d.Slug] {
				continue
			}
			if d.Slug == r.Old {
				r.Contradicted = append(r.Contradicted, name+": hard closure still requires "+r.Old)
				complete = false
				continue
			}
			if _, ok := nodes[d.Slug]; !ok {
				r.Unknown = append(r.Unknown, d.Slug+": missing hard closure member")
				complete = false
				continue
			}
			if len(queue) >= 15 {
				r.Unknown = append(r.Unknown, fmt.Sprintf("%s: %s: closure plus OLD exceeds 16", d.Slug, rr.CodeLimitExceeded))
				return
			}
			seen[d.Slug] = true
			queue = append(queue, d.Slug)
		}
	}
	slices.Sort(queue)
	for _, name := range queue {
		st := nodes[name]
		switch st.Reconcile.Outcome {
		case "", store.ReconcileUpstreamed, store.ReconcileReapplied, store.ReconcileStillNeeded,
			store.ReconcileBlocked, store.ReconcileBlockedRequiresHuman, store.ReconcileBlockedTooManyConflicts, store.ReconcileShadowAwaiting:
		default:
			r.Unknown = append(r.Unknown, name+": unsupported reconcile outcome")
		}
		if !supersederHealthy(st) {
			r.Contradicted = append(r.Contradicted, fmt.Sprintf("%s: state=%s reconcile=%s", name, st.State, st.Reconcile.Outcome))
		}
		if owners := healthy[name]; len(owners) > 0 {
			r.Contradicted = append(r.Contradicted, fmt.Sprintf("%s: superseded by %v", name, owners))
		}
	}
	if complete {
		r.Closure = queue
	}
}

func (r *pinnedInventory) inspectInventoryGraph(phase string, names []string, nodes map[string]store.FeatureStatus, graph map[string][]store.Dependency) (*inventoryGraph, map[string][]string) {
	g := new(inventoryGraph)
	healthy := map[string][]string{}
	for _, name := range names {
		seen := map[string]bool{}
		for _, d := range graph[name] {
			problem := func(reason string) {
				g.Problems = append(g.Problems, fmt.Sprintf("%s -> %q: %s", name, d.Slug, reason))
			}
			if seen[d.Slug] {
				problem("duplicate target")
			}
			seen[d.Slug] = true
			switch d.Kind {
			case store.DependencyKindHard:
				g.Hard++
			case store.DependencyKindSoft:
				g.Soft++
			case store.DependencyKindSupersedes:
				g.Supersedes++
				if supersederHealthy(nodes[name]) {
					owners := healthy[d.Slug]
					if len(owners) == 0 || owners[len(owners)-1] != name {
						healthy[d.Slug] = append(owners, name)
					}
				}
			default:
				problem("unsupported kind " + d.Kind)
			}
			target, exists := nodes[d.Slug]
			switch {
			case !canonical(d.Slug) || d.Slug == name:
				problem("unsupported target")
			case !exists:
				problem("missing target")
			case target.State == store.StateRejected:
				problem("rejected target")
			}
			if d.SatisfiedBy != "" {
				switch {
				case target.State != store.StateUpstreamMerged:
					problem("satisfied_by requires upstream_merged, found " + string(target.State))
				case !store.ValidSatisfiedBySHA(d.SatisfiedBy):
					problem("invalid satisfied_by OID")
				default:
					r.Unknown = append(r.Unknown, phase+": "+name+" -> "+d.Slug+": satisfied_by ancestry not assessed")
				}
			}
		}
	}
	for _, target := range slices.Sorted(maps.Keys(healthy)) {
		if owners := healthy[target]; len(owners) > 1 {
			g.Problems = append(g.Problems, fmt.Sprintf("%s: competing healthy superseders %v", target, owners))
		}
	}
	g.Cycle, _ = store.DetectCycles(graph)
	if len(g.Cycle) > 0 || len(g.Problems) > 0 {
		r.Contradicted = append(r.Contradicted, phase+": invalid graph")
	}
	return g, healthy
}
