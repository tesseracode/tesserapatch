package bindingcorrect

import (
	"fmt"
	"maps"
	"slices"
	"strings"

	rr "github.com/tesseracode/tesserapatch/internal/recipereceipt"
	"github.com/tesseracode/tesserapatch/internal/store"
)

type effectPath struct {
	Writers []effectKey
	State   rr.EffectState
}

type effectLineage struct {
	effectWitnesses
	Paths       map[string]effectPath
	Directories map[string][]effectKey
}

// Only expose a ledger and graph together, after closing over every
// touching commit and independently checking the pinned namespace.
func proveEffectLineage(c *rr.CommittedReader, roots ...effectRoot) effectLineage {
	return (&effectScan{reader: c}).lineage(roots...)
}

func (scan *effectScan) lineage(roots ...effectRoot) effectLineage {
	c := scan.reader
	w := scan.prove(make(map[effectKey]*effectLanding), roots...)
	for w.Historical != nil {
		paths, touch := w.walkEffects()
		if paths != nil {
			w.checkEndpoints(c, paths)
			dirs := w.checkDirectories(c)
			if len(w.Unknown)+len(w.Contradicted) == 0 {
				return effectLineage{w, paths, dirs}
			}
			break
		}
		if touch == "" {
			break
		}
		root, ok := scan.touchRoot(&w, touch)
		if !ok {
			break
		}
		key := effectKey{root.Slug, root.Generation.Number}
		w = scan.prove(w.Historical, root)
		if w.Historical != nil && w.Historical[key].Step.Commit != touch {
			w.Contradicted = append(w.Contradicted, touch+": writer landed elsewhere")
			break
		}
		// A newly proved row can move the earliest landing backwards.
		// Restart from that point, reusing all completed replays.
	}
	w.Historical = nil
	return effectLineage{effectWitnesses: w}
}

// An ensure-directory operation owns existence, not the subtree bytes.
// A lost tree must remove a tracked descendant or replace the path itself.
func (w *effectWitnesses) checkDirectories(c *rr.CommittedReader) map[string][]effectKey {
	dirs := make(map[string][]effectKey)
	var earliest *effectLanding
	owners := make(map[string]effectKey)
	for k, l := range w.Historical {
		if len(l.Directories) == 0 {
			continue
		}
		owners[l.Step.Commit] = k
		if earliest == nil || len(l.Later) > len(earliest.Later) {
			earliest = l
		}
	}
	if earliest == nil {
		return dirs
	}
	check := func(view *rr.CommittedReader, path string) bool {
		e, err := view.Lookup(path, rr.MaxFileBytes, false)
		if err != nil {
			w.Unknown = append(w.Unknown, fmt.Sprintf("%s: %s: %v", path, rr.CodeOf(err), err))
			return false
		}
		if e.Kind != rr.EntryTree {
			w.Contradicted = append(w.Contradicted, view.Commit()+": required directory lost: "+path)
			return false
		}
		return true
	}
	for _, step := range append([]rr.EffectTransition{earliest.Step}, earliest.Later...) {
		affected := make(map[string]bool)
		for _, d := range step.Changes {
			for path := d.Path; ; {
				if len(dirs[path]) != 0 {
					affected[path] = true
				}
				i := strings.LastIndexByte(path, '/')
				if i < 0 {
					break
				}
				path = path[:i]
			}
		}
		if len(affected) > 0 && step.Commit != w.Pin {
			view, err := c.EffectView(step.Commit)
			if err != nil {
				w.Unknown = append(w.Unknown, fmt.Sprintf("%s: %v", rr.CodeOf(err), err))
				return nil
			}
			for _, path := range slices.Sorted(maps.Keys(affected)) {
				if !check(view, path) {
					return nil
				}
			}
		}
		if key, ok := owners[step.Commit]; ok {
			for _, path := range w.Historical[key].Directories {
				if !slices.Contains(dirs[path], key) {
					dirs[path] = append(dirs[path], key)
				}
			}
		}
	}
	for _, path := range slices.Sorted(maps.Keys(dirs)) {
		if !check(c, path) {
			return nil
		}
	}
	return dirs
}

func (s *effectScan) touchRoot(w *effectWitnesses, oid string) (effectRoot, bool) {
	for i := range s.trailers {
		t := &s.trailers[i]
		if t.OID != oid {
			continue
		}
		if t.Malformed || len(t.Feature) != 1 || !canonical(t.Feature[0]) ||
			!trailerGrammarOK(t, len(w.Pin)) || !nativeEffectBlock(t) {
			w.Unknown = append(w.Unknown, oid+": malformed native writer")
			return effectRoot{}, false
		}
		slug := t.Feature[0]
		view, err := s.reader.EffectView(oid)
		if err != nil {
			w.Unknown = append(w.Unknown, fmt.Sprintf("%s: %v", rr.CodeOf(err), err))
			return effectRoot{}, false
		}
		inv := pinnedInventory{Pin: w.Pin, Generations: map[string]*inventoryGeneration{}}
		if e, ok := inv.effectManifest(view, slug, "later writer"); ok {
			inv.recordGeneration(view, slug, e.Data)
		}
		if g := inv.Generations[slug]; g != nil {
			if g.BaseCommit != t.BaseCommit[0] || g.PatchSHA256 != t.PatchSHA256[0] || g.RecipeSHA256 != t.RecipeSHA256[0] {
				w.Contradicted = append(w.Contradicted, oid+": writer tuple differs from landing")
				return effectRoot{}, false
			}
			return effectRoot{slug, *g}, true
		}
		w.Unknown = append(w.Unknown, inv.Unknown...)
		w.Contradicted = append(w.Contradicted, inv.Contradicted...)
		return effectRoot{}, false
	}
	w.Contradicted = append(w.Contradicted, oid+": unexplained touch")
	return effectRoot{}, false
}

func (w *effectWitnesses) walkEffects() (map[string]effectPath, string) {
	byCommit := map[string]effectKey{}
	var earliest *effectLanding
	for key, l := range w.Historical {
		if _, exists := byCommit[l.Step.Commit]; exists {
			w.Contradicted = append(w.Contradicted, l.Step.Commit+": ambiguous writer")
			return nil, ""
		}
		byCommit[l.Step.Commit] = key
		if earliest == nil || len(l.Later) > len(earliest.Later) {
			earliest = l
		}
	}
	paths := map[string]effectPath{}
	for _, step := range append([]rr.EffectTransition{earliest.Step}, earliest.Later...) {
		writer, known := byCommit[step.Commit]
		if !known {
			for _, d := range step.Changes {
				if _, tracked := paths[d.Path]; tracked {
					return nil, step.Commit
				}
			}
			continue
		}
		l := w.Historical[writer]
		if l.Step.Parent != step.Parent || !slices.Equal(l.Step.Changes, step.Changes) {
			w.Contradicted = append(w.Contradicted, step.Commit+": inconsistent landing delta")
			return nil, ""
		}
		for _, d := range l.Product {
			p := paths[d.Path]
			if len(p.Writers) != 0 && p.State != d.Before {
				w.Contradicted = append(w.Contradicted, step.Commit+": discontinuous state at "+d.Path)
				return nil, ""
			}
			for _, owner := range p.Writers {
				if !w.relation(writer, owner, store.DependencyKindHard) && !w.relation(writer, owner, store.DependencyKindSupersedes) {
					w.Contradicted = append(w.Contradicted, fmt.Sprintf("%v displaced unbound owner %v at %s", writer, owner, d.Path))
					return nil, ""
				}
			}
			// Absence is a state, not a reset of the owner list.
			paths[d.Path] = effectPath{append(p.Writers, writer), d.After}
		}
	}
	return paths, ""
}

func (w *effectWitnesses) checkEndpoints(c *rr.CommittedReader, paths map[string]effectPath) {
	for _, path := range slices.Sorted(maps.Keys(paths)) {
		e, err := c.Lookup(path, c.FileLimit(), true)
		if err != nil {
			w.Unknown = append(w.Unknown, fmt.Sprintf("%s: %s: %v", path, rr.CodeOf(err), err))
			return
		}
		want := paths[path].State
		if want == (rr.EffectState{}) && e.Kind == rr.EntryAbsent {
			continue
		}
		if e.Kind != rr.EntryBlob || e.Mode != want.Mode || e.OID != want.OID {
			w.Contradicted = append(w.Contradicted, "endpoint differs at "+path)
		}
	}
}
