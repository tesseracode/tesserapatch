package workflow

import (
	"errors"
	"fmt"

	"github.com/tesseracode/tesserapatch/internal/gitutil"
	"github.com/tesseracode/tesserapatch/internal/patchobs"
	"github.com/tesseracode/tesserapatch/internal/recipereceipt"
)

func chargeCompactInputs(b *recipereceipt.Budget, src CompactRevisionSource, candidate []byte) error {
	// A historical recipe is read only as evidence, never as an executable
	// candidate. Its diagnostic allowance does not change the recipe limit.
	for _, item := range []struct {
		name  string
		data  []byte
		limit int
	}{
		{"candidate", candidate, recipereceipt.MaxRecipeBytes},
		{"historical recipe", src.Original, recipereceipt.MaxEffectFileBytes},
		{"patch", src.Patch, recipereceipt.MaxFileBytes},
		{"manifest", src.Manifest, recipereceipt.MaxFileBytes},
		{"status", src.Status, recipereceipt.MaxFileBytes},
		{"event", src.Event, recipereceipt.MaxSidecarBytes},
		{"coverage", src.Coverage, recipereceipt.MaxSidecarBytes},
	} {
		if len(item.data) == 0 || len(item.data) > item.limit {
			return fmt.Errorf("compact revision: %s must be 1..%d bytes", item.name, item.limit)
		}
		if err := b.Charge(int64(len(item.data))); err != nil {
			return err
		}
	}
	return nil
}

// The committed reader charges base metadata and preimages. Retention
// independently limits the total image bytes held for simulation.
func compactImages(root, base, patch string, remaining int64, budget *recipereceipt.Budget) ([]patchobs.ReconstructedEffect, error) {
	effects, err := gitutil.NormalizePatchEffects(patch)
	if err != nil {
		return nil, err
	}
	if len(effects) > recipereceipt.MaxOperations {
		return nil, fmt.Errorf("compact revision: effect limit exceeded")
	}
	// Normalization permits a preamble; compact evidence must start at byte zero.
	if len(effects) == 0 || effects[0].FragmentStart != 0 {
		return nil, fmt.Errorf("compact revision: uncovered patch bytes before first effect")
	}
	repo, err := recipereceipt.OpenRepo(root)
	if err != nil {
		return nil, err
	}
	if err := repo.CheckHistory(); err != nil {
		return nil, err
	}
	reader, err := repo.NewCommittedReader(base, budget)
	if err != nil {
		return nil, fmt.Errorf("compact revision: base commit: %w", err)
	}
	remaining = min(remaining, patchobs.ImageRetentionLimit)
	verified := make(map[string]patchobs.ReconstructedSide)
	rows := make([]patchobs.ReconstructedEffect, 0, len(effects))
	for _, e := range effects {
		if e.OldPath != "" {
			return nil, fmt.Errorf("compact revision: unsupported source path change")
		}
		entry, err := reader.Lookup(e.Path, 0, false)
		if err != nil {
			if recipereceipt.CodeOf(err) == recipereceipt.CodeLimitExceeded {
				return nil, fmt.Errorf("compact revision: preimage budget exceeded for %q: %w", e.Path, err)
			}
			return nil, fmt.Errorf("compact revision: base path %q: %w", e.Path, err)
		}
		before, after := e.ExtantSides()
		if !after || (before && (entry.Kind != recipereceipt.EntryBlob || entry.Mode != gitutil.ModeRegular)) ||
			(!before && entry.Kind != recipereceipt.EntryAbsent) ||
			(e.HeaderOldMode != "" && e.HeaderOldMode != entry.Mode) {
			return nil, fmt.Errorf("compact revision: unsupported base or transition for %q", e.Path)
		}
		pre := patchobs.ReconstructedSide{Available: true}
		if cached, ok := verified[entry.OID]; before && ok {
			// Retain one verified body but charge each logical preimage.
			if err := budget.Charge(int64(len(cached.Bytes))); err != nil {
				return nil, fmt.Errorf("compact revision: preimage budget exceeded for %q: %w", e.Path, err)
			}
			pre = cached
		} else if before {
			body, err := reader.Lookup(e.Path, min(remaining, recipereceipt.MaxFileBytes), true)
			if err != nil {
				if recipereceipt.CodeOf(err) == recipereceipt.CodeLimitExceeded {
					return nil, fmt.Errorf("compact revision: preimage budget exceeded for %q: %w", e.Path, err)
				}
				return nil, fmt.Errorf("compact revision: base blob %q: %w", e.Path, err)
			}
			if body.Kind != entry.Kind || body.Mode != entry.Mode || body.OID != entry.OID {
				return nil, fmt.Errorf("compact revision: changed base entry for %q", e.Path)
			}
			pre = patchobs.ReconstructedSide{Available: true, Present: true, Mode: body.Mode, Bytes: body.Data, SHA256: CoverageSHA256(body.Data)}
			verified[entry.OID] = pre
			remaining -= int64(len(body.Data))
		}
		rows = append(rows, patchobs.ReconstructedEffect{Effect: e, Pre: pre})
	}
	for i := range rows {
		row := &rows[i]
		mode := row.Effect.HeaderNewMode
		if mode == "" {
			mode = row.Pre.Mode
		}
		if mode != gitutil.ModeRegular {
			return nil, fmt.Errorf("compact revision: unsupported postimage mode for %q", row.Effect.Path)
		}
		fragment := patch[row.Effect.FragmentStart:row.Effect.FragmentEnd]
		if !gitutil.CompactTextRecord(fragment, row.Effect) {
			return nil, fmt.Errorf("compact revision: unsupported record for %q", row.Effect.Path)
		}
		shared := recipereceipt.MaxTotalProofBytes - budget.Used()
		limit := min(remaining, recipereceipt.MaxFileBytes, shared)
		// Replay re-normalizes its input. Rebase only the coordinates on a
		// copy so it checks the same digest and metadata without rescanning
		// unrelated records. Evidence retains the whole-patch projection.
		local := row.Effect
		local.Ordinal, local.FragmentStart, local.FragmentEnd = 1, 0, len(fragment)
		post, ok, err := gitutil.ReconstructPatchPostimage(fragment, local, row.Pre.Bytes, limit)
		if limit == shared && (errors.Is(err, gitutil.ErrPatchImageBudget) || (err == nil && ok && int64(len(post)) > shared)) {
			return nil, &recipereceipt.Refusal{Code: recipereceipt.CodeLimitExceeded, Exit: recipereceipt.ExitPolicy,
				Detail: fmt.Sprintf("compact revision: shared postimage budget exceeded for %q", row.Effect.Path), Err: err}
		}
		if err != nil {
			return nil, fmt.Errorf("compact revision: image unavailable for %q: %w", row.Effect.Path, err)
		}
		if !ok || int64(len(post)) > limit {
			return nil, fmt.Errorf("compact revision: image unavailable for %q", row.Effect.Path)
		}
		if err := budget.Charge(int64(len(post))); err != nil {
			return nil, err
		}
		remaining -= int64(len(post))
		row.Post = patchobs.ReconstructedSide{Available: true, Present: true, Mode: mode, Bytes: post, SHA256: CoverageSHA256(post)}
	}
	return rows, nil
}

// Bound one ordered replay before simulation. Charge each operation for
// the largest possible intermediate image, including all positive growth.
func checkCompactWork(obs patchobs.Observation, raw []byte) error {
	r, err := decodeCoverageRecipe(raw)
	if err != nil {
		return err
	}
	if len(r.Operations) > recipereceipt.MaxOperations {
		return fmt.Errorf("compact revision: operation limit exceeded")
	}
	// Only assigned operations replay. Let coverage report surplus operations
	// with the fresh assessment digest, even when other groups are valid.
	groups, _, err := coverageAssignments(obs, r)
	if err != nil {
		return err
	}
	remaining := int64(4 * recipereceipt.MaxTotalProofBytes)
	for i, group := range groups {
		image := obs.Effects[i].Bytes
		peak := int64(len(image.Preimage))
		for _, idx := range group {
			op := r.Operations[idx-1]
			peak += int64(max(0, len(op.Replace)-len(op.Search)))
		}
		remaining -= max(peak, int64(len(image.Postimage))) * int64(len(group))
		if remaining < 0 {
			return fmt.Errorf("compact revision: replay work limit exceeded")
		}
	}
	return nil
}
