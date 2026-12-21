package bindingcorrect

import (
	"fmt"
	"slices"

	rr "github.com/tesseracode/tesserapatch/internal/recipereceipt"
	"github.com/tesseracode/tesserapatch/internal/store"
)

const maxEffectWitnesses = 16

type effectKey struct {
	Slug   string
	Number int
}

type effectRoot struct {
	Slug       string
	Generation inventoryGeneration
}

type effectWitnesses struct {
	Pin                   string
	Historical            map[effectKey]*effectLanding
	Contradicted, Unknown []string
}

// All Later slices are suffixes of the same original linear history to
// the same pin. The longest one bounds the union, not the sum of lengths.
func proveEffectWitnesses(c *rr.CommittedReader, roots ...effectRoot) effectWitnesses {
	scan := effectScan{reader: c}
	return scan.prove(make(map[effectKey]*effectLanding), roots...)
}

func (scan *effectScan) prove(nodes map[effectKey]*effectLanding, roots ...effectRoot) effectWitnesses {
	r := effectWitnesses{Pin: scan.reader.Commit()}
	if len(roots) == 0 {
		r.Unknown = []string{"no fixed participants"}
		return r
	}
	var visit func(string, inventoryGeneration) *effectLanding
	visit = func(slug string, want inventoryGeneration) *effectLanding {
		key := effectKey{slug, want.Number}
		l, seen := nodes[key]
		switch {
		case seen && l == nil:
			r.Contradicted = append(r.Contradicted, fmt.Sprintf("historical cycle at %v", key))
			return nil
		case !seen:
			if len(nodes) >= maxEffectWitnesses {
				r.Unknown = append(r.Unknown, fmt.Sprintf("%s: more than %d historical participants", rr.CodeLimitExceeded, maxEffectWitnesses))
				return nil
			}
			nodes[key] = nil // active until every outgoing row is proved
			p := scan.replayEffectParticipant(slug, want)
			r.Unknown = append(r.Unknown, p.Unknown...)
			r.Contradicted = append(r.Contradicted, p.Contradicted...)
			l = p.Historical
			if l == nil || len(r.Unknown)+len(r.Contradicted) != 0 {
				return nil
			}
		}
		// Roots can fix just the replay tuple. Every recursive request
		// also fixes the selected entry (not the enclosing manifest) and
		// its rows, which the generation ID alone does not cover.
		g := l.Generation
		if g.ID != want.ID || g.Number != want.Number || g.BaseCommit != want.BaseCommit ||
			g.PatchSHA256 != want.PatchSHA256 || g.RecipeSHA256 != want.RecipeSHA256 ||
			want.Entry != (rr.Digest{}) && want.Entry != g.Entry ||
			want.Recorded != nil && !slices.Equal(want.Recorded, g.Recorded) {
			r.Contradicted = append(r.Contradicted, fmt.Sprintf("conflicting historical identity for %v", key))
			return nil
		}
		if seen {
			return l
		}
		for _, row := range g.Recorded {
			if l.unverified[row.Slug] {
				continue
			}
			target := l.Targets[row.Slug]
			if target == nil || target.Recorded == nil || target.Entry == (rr.Digest{}) || row != target.direct(row.Slug, row.Kind) {
				r.Unknown = append(r.Unknown, "unbound historical target: "+row.Slug)
				return nil
			}
			parent := visit(row.Slug, *target)
			if parent == nil {
				return nil
			}
			if !earlierEffectLanding(parent, l) {
				r.Contradicted = append(r.Contradicted, row.Slug+" did not land before "+slug)
				return nil
			}
		}
		nodes[key] = l
		return l
	}
	for _, root := range roots {
		if visit(root.Slug, root.Generation) == nil {
			return r
		}
	}
	r.Historical = nodes
	return r
}

func earlierEffectLanding(target, owner *effectLanding) bool {
	i := len(target.Later) - len(owner.Later) - 1
	return i >= 0 && target.Later[i].Commit == owner.Step.Commit
}

// Relation is historical evidence only. Soft and supersedes are direct
// observations; neither can be composed with another hop.
func (r effectWitnesses) relation(owner, target effectKey, kind string) bool {
	if r.Historical[owner] == nil || r.Historical[target] == nil || owner == target {
		return false
	}
	seen := map[effectKey]bool{}
	var reaches func(effectKey) bool
	reaches = func(k effectKey) bool {
		if seen[k] {
			return false
		}
		seen[k] = true
		for _, row := range r.Historical[k].Generation.Recorded {
			if row.Kind != kind || r.Historical[k].unverified[row.Slug] {
				continue
			}
			next := effectKey{row.Slug, row.ParentGeneration}
			if next == target || kind == store.DependencyKindHard && reaches(next) {
				return true
			}
		}
		return false
	}
	return reaches(owner)
}
