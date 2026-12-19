package bindingcorrect

import (
	"cmp"
	"encoding/json"
	"maps"
	"slices"

	rr "github.com/tesseracode/tesserapatch/internal/recipereceipt"
	"github.com/tesseracode/tesserapatch/internal/store"
)

// Only closed, validated records (string map keys, no floats or custom
// marshalers). Compact JSON sorts map keys and preserves ordered ledgers.
func effectBytes(domain string, record any) []byte {
	b, err := json.Marshal(struct {
		Schema string
		Record any
	}{"tpatch/" + domain + "/v1", record})
	if err != nil {
		panic(err) // programmer error: unsupported internal record type
	}
	return b
}

func effectDigest(domain string, record any) rr.Digest {
	return rr.DigestOf(effectBytes(domain, record))
}

func structuralIdentity(l effectLineage, tree string) rr.Digest {
	if l.Historical == nil || l.Paths == nil || l.Directories == nil || len(l.Unknown)+len(l.Contradicted) != 0 {
		return rr.Digest{}
	}
	type participant struct {
		Key     effectKey
		Landing effectLanding
	}
	var participants []participant
	var suffix []rr.EffectTransition
	for k, landing := range l.Historical {
		p := *landing
		if len(p.Later) > len(suffix) {
			suffix = p.Later
		}
		p.Later = nil // one linear history; don't encode overlapping suffixes
		participants = append(participants, participant{k, p})
	}
	slices.SortFunc(participants, func(a, b participant) int {
		return cmp.Or(cmp.Compare(a.Key.Slug, b.Key.Slug), cmp.Compare(a.Key.Number, b.Key.Number))
	})
	return effectDigest("effect-lineage", struct {
		Pin, Tree    string
		Participants []participant
		History      []rr.EffectTransition
		Paths        map[string]effectPath
		Directories  map[string][]effectKey
	}{l.Pin, tree, participants, suffix, l.Paths, l.Directories})
}

func graphIdentity(edges map[string][]store.Dependency) rr.Digest {
	graph := maps.Clone(edges)
	for name, deps := range edges {
		rows := append([]store.Dependency{}, deps...)
		slices.SortFunc(rows, func(a, b store.Dependency) int { return cmp.Compare(a.Slug, b.Slug) })
		graph[name] = rows
	}
	return effectDigest("effect-graph", graph)
}
