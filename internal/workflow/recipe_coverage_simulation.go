package workflow

import (
	"bytes"
	"fmt"
	"slices"
	"strings"

	"github.com/tesseracode/tesserapatch/internal/gitutil"
	"github.com/tesseracode/tesserapatch/internal/patchobs"
)

// CoverageSimulation is ephemeral evidence, not another wire schema or a
// consumer authorization. It holds no body, anchor or live-tree reference.
type CoverageSimulation struct {
	ExactPostimage             bool
	AllAlreadyPresent          bool
	MismatchPaths              []string
	UnreclassifiableOperations []int
}

// SimulateRecipeCoverage reproduces operations over the captured image set.
// Every returned present-state classification is a comparison, not a second
// execution. The existing append/replace execution implementations are untouched.
func SimulateRecipeCoverage(obs patchobs.Observation, recipe ApplyRecipe) (CoverageSimulation, error) {
	_, err := coverageObservation(obs)
	if err != nil {
		return CoverageSimulation{}, err
	}
	raw, err := EncodeRecipe(recipe)
	if err != nil {
		return CoverageSimulation{}, err
	}
	if _, err := decodeCoverageRecipe(raw); err != nil {
		return CoverageSimulation{}, err
	}
	assignments, surplus, err := coverageAssignments(obs, recipe)
	if err != nil {
		return CoverageSimulation{}, err
	}
	return simulateCoverage(obs, recipe, assignments, surplus), nil
}

func checkDuplicateReplacements(recipe ApplyRecipe) error {
	type edit struct{ path, search, replacement string }
	seen := make(map[edit]int)
	for i, op := range recipe.Operations {
		if op.Type != "replace-in-file" {
			continue
		}
		key := edit{op.Path, op.Search, op.Replace}
		if first, exists := seen[key]; exists {
			return fmt.Errorf("duplicate replacement on %q at operations %d and %d", op.Path, first, i+1)
		}
		seen[key] = i + 1
	}
	return nil
}

func coverageAssignments(obs patchobs.Observation, recipe ApplyRecipe) ([][]int, bool, error) {
	if err := checkDuplicateReplacements(recipe); err != nil {
		return nil, false, err
	}
	assignments := make([][]int, len(obs.Effects))
	byPath := map[string]int{}
	for i, entry := range obs.Effects {
		assignments[i] = []int{}
		path, err := coveragePath(obs.RepoRoot, entry.Effect.Path)
		if err != nil {
			continue
		}
		if _, duplicate := byPath[path]; duplicate {
			return nil, false, fmt.Errorf("coverage: duplicate normalized effect target %q", path)
		}
		byPath[path] = i
	}
	surplus := false
	claimed := map[string]int{}
	for i, op := range recipe.Operations {
		path, err := coveragePath(obs.RepoRoot, op.Path)
		if err != nil {
			surplus = true
			continue
		}
		if previous, exists := claimed[path]; exists {
			prior := recipe.Operations[previous]
			if prior.Type != "replace-in-file" || op.Type != prior.Type || prior.Path != path || op.Path != path {
				return nil, false, fmt.Errorf("coverage: duplicate operation target %q", path)
			}
		}
		claimed[path] = i
		effect, found := byPath[path]
		if !found || op.Type == "ensure-directory" {
			surplus = true
			continue
		}
		assignments[effect] = append(assignments[effect], i+1)
	}
	return assignments, surplus, nil
}

func simulateCoverage(obs patchobs.Observation, recipe ApplyRecipe, assignments [][]int, surplus bool) CoverageSimulation {
	out := CoverageSimulation{
		ExactPostimage:    len(obs.Effects) != 0 && len(recipe.Operations) != 0 && !surplus,
		AllAlreadyPresent: len(recipe.Operations) != 0 && !surplus,
		MismatchPaths:     []string{}, UnreclassifiableOperations: []int{},
	}
	assigned := map[int]bool{}
	for i, entry := range obs.Effects {
		e := entry.Effect
		supported := (e.ChangeKind == gitutil.ChangeKindAdd || e.ChangeKind == gitutil.ChangeKindModify) &&
			e.PreimageObserved && e.PostimageObserved && e.ContentKind == gitutil.ContentKindText &&
			e.NewMode == gitutil.ModeRegular && (!e.PreimagePresent || e.OldMode == gitutil.ModeRegular)
		indexes := assignments[i]
		exact := supported && len(indexes) == 1
		if len(indexes) > 1 {
			out.AllAlreadyPresent = false
			out.UnreclassifiableOperations = append(out.UnreclassifiableOperations, indexes...)
			for _, index := range indexes {
				assigned[index] = true
			}
			if supported && e.PreimagePresent {
				post, err := replayReplacements(string(entry.Bytes.Preimage), recipe, indexes)
				exact = err == nil && post == string(entry.Bytes.Postimage)
			}
			indexes = nil
		}
		for _, index := range indexes {
			assigned[index] = true
			op := recipe.Operations[index-1]
			opExact, reclassifiable := simulateCoverageOperation(entry, op, supported)
			exact = exact && opExact
			if !reclassifiable {
				out.AllAlreadyPresent = false
				if !coverageAdmissibleReclassification(op) {
					out.UnreclassifiableOperations = append(out.UnreclassifiableOperations, index)
				}
			}
		}
		if !exact {
			out.ExactPostimage = false
			out.MismatchPaths = append(out.MismatchPaths, e.Path)
			if e.OldPath != "" {
				out.MismatchPaths = append(out.MismatchPaths, e.OldPath)
			}
		}
	}
	for i, op := range recipe.Operations {
		if !assigned[i+1] {
			out.ExactPostimage, out.AllAlreadyPresent = false, false
			out.MismatchPaths = append(out.MismatchPaths, op.Path)
		}
	}
	out.MismatchPaths = coverageSortedCopy(out.MismatchPaths)
	slices.Sort(out.UnreclassifiableOperations)
	return out
}

// An exact ordered transformation is not a no-write or cross-base proof.
func replayReplacements(text string, recipe ApplyRecipe, indexes []int) (string, error) {
	for _, index := range indexes {
		op := recipe.Operations[index-1]
		at := strings.Index(text, op.Search)
		if op.Search == "" || at < 0 || strings.Contains(text[at+1:], op.Search) {
			return "", fmt.Errorf("operation %d: expected one search match in %s", index, op.Path)
		}
		next, _, err := replaceRecipeText(text, op, recipePrefixMaxBytes)
		if err != nil {
			return "", err
		}
		text = next
	}
	return text, nil
}

// The conservative v1 policy admits only preimage-bearing fixed writes.
// A valid gate is necessary, not sufficient: observation and precondition
// failures still prevent an actual already-present proof.
func coverageAdmissibleReclassification(op RecipeOperation) bool {
	return op.Type == "write-file" && op.PreimageHash != nil
}

func simulateCoverageOperation(entry patchobs.EffectObservation, op RecipeOperation, supported bool) (exact, reclassifiable bool) {
	if op.Type == "append-file" {
		if !supported || !entry.Effect.PreimagePresent {
			return false, false
		}
		// Compare segments without allocating another retained image.
		pre, post := entry.Bytes.Preimage, entry.Bytes.Postimage
		return len(post) == len(pre)+len(op.Content) &&
			bytes.Equal(post[:min(len(pre), len(post))], pre) &&
			bytes.Equal(post[min(len(pre), len(post)):], []byte(op.Content)), false
	}
	if !supported {
		return false, false
	}
	switch op.Type {
	case "write-file":
		if op.PreimageHash != nil {
			want := *op.PreimageHash
			already := entry.Effect.PreimagePresent && bytes.Equal(entry.Bytes.Preimage, []byte(op.Content))
			if !already && ((want == "" && entry.Effect.PreimagePresent) ||
				(want != "" && (!entry.Effect.PreimagePresent || want != "sha256:"+entry.Effect.PreimageSHA256))) {
				return false, false
			}
		}
		// A fixed write's result is exactly its content and mode 100644.
		// Exact transformation alone does not authorize reclassification:
		// legacy nil-preimage writes remain intact but cannot satisfy v1.
		return bytes.Equal(entry.Bytes.Postimage, []byte(op.Content)), coverageAdmissibleReclassification(op)
	case "replace-in-file":
		if !entry.Effect.PreimagePresent {
			return false, false
		}
		pre, post := entry.Bytes.Preimage, entry.Bytes.Postimage
		at := bytes.Index(pre, []byte(op.Search))
		if at < 0 {
			return false, false
		}
		end := at + len(op.Search)
		length := len(pre) - len(op.Search) + len(op.Replace)
		exact := len(post) == length && at <= len(post) && at+len(op.Replace) <= len(post) &&
			bytes.Equal(post[:at], pre[:at]) &&
			bytes.Equal(post[at:at+len(op.Replace)], []byte(op.Replace)) &&
			bytes.Equal(post[at+len(op.Replace):], pre[end:])
		// Even an exact replacement remains outside the conservative v1
		// no-write proof domain. Execution semantics are unchanged.
		return exact, false
	default:
		return false, false
	}
}
