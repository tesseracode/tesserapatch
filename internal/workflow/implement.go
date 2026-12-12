package workflow

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"

	"github.com/tesseracode/tesserapatch/internal/gitutil"
	"github.com/tesseracode/tesserapatch/internal/patchobs"
	"github.com/tesseracode/tesserapatch/internal/provider"
	"github.com/tesseracode/tesserapatch/internal/recipereceipt"
	"github.com/tesseracode/tesserapatch/internal/store"
)

// RecipeProvenance is the sidecar written alongside apply-recipe.json
// recording the commit the recipe was generated against and the sha256
// of the recipe bytes at generation time. The apply path reads it to
// warn both when HEAD has drifted (base_commit mismatch) and when the
// recipe file has been edited out-of-band (recipe_sha256 mismatch).
// Kept as a sidecar (not a field on ApplyRecipe) so the skill-parity
// guard's DisallowUnknownFields check does not require updates to 6
// skills.
//
// RecipeSHA256 uses a pointer so older sidecars (pre-v0.5.2) that
// omit the field decode as nil and the content-drift check is simply
// skipped — the HEAD check still runs.
type RecipeProvenance struct {
	BaseCommit   string  `json:"base_commit"`
	GeneratedAt  string  `json:"generated_at"`
	RecipeSHA256 *string `json:"recipe_sha256,omitempty"`
}

// WarnWriter receives non-fatal warnings emitted by workflow phases (e.g.
// when the implement phase falls back to a heuristic recipe because the
// LLM call failed validation). Defaults to os.Stderr; tests override it
// to capture output.
var WarnWriter io.Writer = os.Stderr

// The normal generators both validate JSON. This nil-by-default seam lets
// failure-injection tests exercise the retained defensive raw-write arm.
var implementRecipeContentHook func(string) string

// ApplyRecipe is the deterministic operation format for applying changes.
type ApplyRecipe struct {
	Feature    string            `json:"feature"`
	Operations []RecipeOperation `json:"operations"`
}

// RecipeOperation is a single operation in an apply recipe.
type RecipeOperation struct {
	Type    string `json:"type"`    // write-file, replace-in-file, append-file, ensure-directory
	Path    string `json:"path"`    // target file path (relative to repo root)
	Content string `json:"content"` // for write-file, append-file
	Search  string `json:"search"`  // for replace-in-file: text to find
	Replace string `json:"replace"` // for replace-in-file: replacement text

	// CreatedBy is an optional parent-feature slug declaring which feature
	// originated this file. It is the contract surface between the DAG
	// features (M14.x) and the apply / implement phases.
	//
	// Two consumers exist as of v0.6.0:
	//   - apply-time gate (`internal/workflow/created_by_gate.go`):
	//     when a hard parent declares this op's path, the gate produces
	//     `ErrPathCreatedByParent` (execute) or a non-fatal warning
	//     (dry-run) per PRD §4.3.
	//   - implement-time advisor (`internal/workflow/created_by_inference.go`):
	//     advisory suggestion when the heuristic detects a likely parent.
	//     Never mutates the recipe (advisory only, opt-out via
	//     `--no-created-by-infer`).
	//
	// `omitempty` is load-bearing: recipes that do not declare DAG
	// provenance must round-trip byte-identical to v0.5.3.
	//
	// Reading rule (ADR-010 D5): for reconcile-result decisions, callers
	// must read status.Reconcile.Outcome — never artifacts/reconcile-session.json.
	CreatedBy string `json:"created_by,omitempty"`

	// PreimageHash is the sha256-over-preimage-bytes precondition for a
	// `write-file` operation (PRD-write-file-recipe-safety §3.1, ADR-029 D1).
	// Format is `sha256:<64 lowercase hex>` for existing-file writes,
	// `""` (empty pointer target) for new-file writes (target must not
	// exist at apply time), or nil (absent) for legacy recipes (v1
	// accepts with warning per ADR-029 D4).
	//
	// This field is a precondition, NOT a record identity — hence the raw
	// `sha256:` prefix, distinguishing it from the truncated 12-hex record
	// IDs (`pg_/re_/rr_`) used elsewhere (ADR-029 D1 rationale).
	//
	// The pointer type is load-bearing: PRD §3.3 requires distinguishing
	// `preimage_hash: ""` (new-file gate: refuse if the target exists)
	// from an omitted field (legacy path: apply with warning). A plain
	// `string` would conflate the two at decode time. Callers that
	// programmatically emit `write-file` ops with `""` must set a
	// non-nil pointer.
	//
	// Applies to operation type `write-file` only; non-`write-file` operations
	// ignore the field and should not emit it. `omitempty` is load-bearing so
	// legacy recipes lacking the field round-trip byte-identical and so
	// non-`write-file` ops do not carry a meaningless empty field.
	PreimageHash *string `json:"preimage_hash,omitempty"`
}

// DecodeApplyRecipeStrict decodes the authoritative apply-recipe.json schema
// with unknown fields rejected, then checks the required fields and operation
// type enum used by the CLI.
func DecodeApplyRecipeStrict(data []byte) (ApplyRecipe, error) {
	var recipe ApplyRecipe
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&recipe); err != nil {
		return ApplyRecipe{}, err
	}
	if recipe.Feature == "" {
		return ApplyRecipe{}, fmt.Errorf("missing top-level feature field")
	}
	if len(recipe.Operations) == 0 {
		return ApplyRecipe{}, fmt.Errorf("missing operations")
	}
	for i, op := range recipe.Operations {
		if op.Type == "" {
			return ApplyRecipe{}, fmt.Errorf("operation %d missing type field", i)
		}
		switch op.Type {
		case "write-file", "replace-in-file", "append-file", "ensure-directory":
		default:
			return ApplyRecipe{}, fmt.Errorf("operation %d has unknown type %q", i, op.Type)
		}
	}
	return recipe, nil
}

// RunImplement generates a deterministic apply recipe for a feature.
func RunImplement(ctx context.Context, s *store.Store, slug string, prov provider.Provider, cfg provider.Config) error {
	if err := CheckImplementOwner(s, slug); err != nil {
		return err
	}
	request, err := s.ReadFeatureFile(slug, "request.md")
	if err != nil {
		return fmt.Errorf("cannot read feature request: %w", err)
	}

	spec, _ := s.ReadFeatureFile(slug, "spec.md")
	exploration, _ := s.ReadFeatureFile(slug, "exploration.md")

	var recipeContent string
	if prov != nil && cfg.Configured() {
		systemPrompt := `You are a senior software engineer. Generate an apply recipe (a JSON array of file operations) to implement the requested feature.

Each operation has:
- "type": one of "write-file", "replace-in-file", "append-file", "ensure-directory"
- "path": target file path relative to repo root
- "content": file content (for write-file, append-file)
- "search": text to find (for replace-in-file)
- "replace": replacement text (for replace-in-file)

Output ONLY valid JSON: {"feature": "<slug>", "operations": [...]}`

		userPrompt := fmt.Sprintf("# Feature: %s\n\n## Request\n%s\n\n## Spec\n%s\n\n## Exploration\n%s",
			slug, request, spec, exploration)

		storeCfg, _ := s.LoadConfig()
		maxTokens := storeCfg.MaxTokensImplement
		if maxTokens <= 0 {
			maxTokens = store.DefaultMaxTokensImplement
		}
		var tmp ApplyRecipe
		response, err := GenerateWithRetry(ctx, prov, cfg, provider.GenerateRequest{
			SystemPrompt: systemPrompt,
			UserPrompt:   userPrompt,
			MaxTokens:    maxTokens,
			Temperature:  0.1,
		}, RetryOptions{
			MaxRetries: storeCfg.MaxRetries,
			Validate:   JSONObjectValidator(&tmp),
			LogPrefix:  "implement",
			Slug:       slug,
			Store:      s,
		})
		if err != nil {
			fmt.Fprintf(WarnWriter,
				"warning: implement LLM call failed after %d retries (%v); "+
					"falling back to a 1-operation heuristic recipe.\n"+
					"  Inspect raw responses at .tpatch/features/%s/artifacts/raw-implement-response-*.txt\n"+
					"  Retry with a larger budget: tpatch config set max_tokens_implement 32768\n",
				storeCfg.MaxRetries, err, slug)
			recipeContent = heuristicRecipe(slug)
		} else {
			recipeContent = response
		}
	} else {
		recipeContent = heuristicRecipe(slug)
	}
	if implementRecipeContentHook != nil {
		recipeContent = implementRecipeContentHook(recipeContent)
	}
	provenanceBase, provenanceBaseErr := gitutil.HeadCommit(s.Root)

	// Try to parse and re-serialize for clean formatting.
	//
	// P6 (ADR-036 D2): `implement` runs no patch capture at all — its
	// whole job is to author a recipe — so its capture mode is
	// `no-capture` and its reference is unavailable. Each arm takes its
	// observation immediately above the write it binds, with the EXACT
	// byte payload that write receives. The two arms bind different bytes
	// — the raw response and the reserialized recipe — so one observation
	// taken before the parse would describe bytes the valid arm never
	// writes.
	var recipe ApplyRecipe
	var observation patchobs.Observation
	var publication CoveragePublicationInput
	if err := json.Unmarshal([]byte(mustExtractJSON(recipeContent)), &recipe); err != nil {
		// Save raw content if not valid JSON
		observation = ObserveImplementCheckpoint(s, slug, recipeContent)
		publication = ObserveCoveragePublication(s, observation)
		if err := s.WriteArtifactAtomic(slug, "apply-recipe.json", recipeContent); err != nil {
			return err
		}
	} else {
		if err := recipereceipt.CheckJSONOwner(slug, "feature", []byte(mustExtractJSON(recipeContent))); err != nil {
			return err
		}
		// Implement-time `created_by` inference (PRD §4.3.1, M15.1).
		// Advisory only — the recipe is never mutated. Suggestions
		// land on WarnWriter for operator review. Best-effort: a
		// failure here must not block recipe persistence (the apply
		// path has its own gate), so we surface the error as a
		// warning and continue.
		if ierr := inferCreatedBy(ctx, s, slug, recipe); ierr != nil {
			fmt.Fprintf(WarnWriter,
				"warning: created_by inference skipped: %v\n", ierr)
		}
		data, _ := json.MarshalIndent(recipe, "", "  ")
		// The payload is bound to ONE identifier so the observation and
		// the write cannot drift apart: the trailing newline, the
		// indentation and whatever the inference step did or did not do
		// to `recipe` are all inside the bytes both statements receive.
		reserialized := string(data) + "\n"
		observation = ObserveImplementCheckpoint(s, slug, reserialized)
		publication = ObserveCoveragePublication(s, observation)
		if err := s.WriteArtifactAtomic(slug, "apply-recipe.json", reserialized); err != nil {
			return err
		}
	}

	// Write provenance sidecar so `apply` can warn when HEAD has
	// drifted from the commit this recipe was generated against OR
	// when the recipe bytes themselves have been edited out-of-band.
	// Best-effort: if HEAD is unreadable (e.g. the caller is not
	// inside a git repo), skip the sidecar — the guard is
	// backward-compatible with its absence.
	var provenanceErr error
	if provenanceBaseErr == nil && provenanceBase != "" {
		hash := observation.ArtifactAfter.SHA256
		prov := RecipeProvenance{
			BaseCommit:   provenanceBase,
			GeneratedAt:  time.Now().UTC().Format(time.RFC3339),
			RecipeSHA256: &hash,
		}
		data, _ := json.MarshalIndent(prov, "", "  ")
		if err := s.WriteArtifactAtomic(slug, "recipe-provenance.json", string(data)+"\n"); err != nil {
			provenanceErr = fmt.Errorf("write recipe provenance: %w", err)
		}
	}

	// State advances to "implementing" — the recipe is ready but the
	// code has not been executed/applied yet. The `apply` command moves
	// it the rest of the way through implementing → applied.
	stateErr := s.MarkFeatureState(slug, store.StateImplementing, "implement", "Apply recipe generated")
	publication.Recipe = CoverageArtifact{
		Present: true, Bytes: observation.ArtifactAfter.Bytes, Path: observation.ArtifactAfter.Path,
	}
	coverage, coverageErr := PublishCoverage(s, publication)
	return ReportCoverageStatus(nil, coverage, errors.Join(stateErr, provenanceErr, coverageErr))
}

// CheckImplementOwner runs before provider probing as well as at the direct
// generator boundary. Undecodable existing bytes keep the released producer
// behavior; a decodable foreign recipe is not permission to overwrite it.
func CheckImplementOwner(s *store.Store, slug string) error {
	if err := s.CheckRecipeStatusOwner(slug); err != nil {
		return err
	}
	raw, err := s.ReadFeatureFile(slug, filepath.Join("artifacts", "apply-recipe.json"))
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	return recipereceipt.CheckJSONOwner(slug, "feature", []byte(raw))
}

// ObserveImplementCheckpoint is P6's immutable observation (ADR-036 D2,
// PRD §6.2). It is taken immediately above the write or checkpoint it
// binds, and `recipeBytes` must be the EXACT byte payload of that event:
//
//   - `RunImplement`'s raw-invalid arm passes the raw provider response,
//     because that is what it writes;
//   - `RunImplement`'s valid arm passes the reserialized recipe INCLUDING
//     its trailing newline, because that is what it writes;
//   - `implement --manual` passes the exact bytes the store validated,
//     because a checkpoint binds bytes it did not author.
//
// `implement` performs no patch capture, so the capture mode is
// `no-capture` with empty pathspecs and claim IDs, and no reference ref
// is supplied — which yields `unavailable` rather than a reference the
// producer never established. A no-capture producer observes no tree, so
// any effects of the canonical patch carry `preimage_observed: false` /
// `postimage_observed: false` with the matching unavailable reasons,
// rather than claiming proven absence on both sides.
//
// The canonical patch is included when it is readable and recorded as
// missing when it is not; P6 never defaults a real patch to absent.
//
// The returned observation is the one handed to the seam, so a caller
// that needs to assert what it bound can read it rather than re-derive it.
func ObserveImplementCheckpoint(s *store.Store, slug, recipeBytes string) patchobs.Observation {
	patch, patchErr := s.ReadFeatureFile(slug, filepath.Join("artifacts", "post-apply.patch"))
	obs := patchobs.Observe(patchobs.Input{
		Producer:     patchobs.ProducerImplement,
		RepoRoot:     s.Root,
		Slug:         slug,
		Patch:        patch,
		PatchPresent: patchErr == nil,
		Capture:      patchobs.CaptureDescriptor{Mode: patchobs.CaptureModeNoCapture},
	})
	checkpoint := patchobs.ArtifactSnapshot{
		Path:     filepath.Join(s.Root, ".tpatch", "features", slug, "artifacts", "apply-recipe.json"),
		Observed: true,
		Present:  true,
		Bytes:    []byte(recipeBytes),
		SHA256:   store.SHA256HexString(recipeBytes),
	}
	obs.ArtifactAfter = &checkpoint
	patchobs.Emit(obs)
	return obs
}

func heuristicRecipe(slug string) string {
	recipe := ApplyRecipe{
		Feature: slug,
		Operations: []RecipeOperation{
			{
				Type:    "ensure-directory",
				Path:    "src/",
				Content: "",
			},
		},
	}
	data, _ := json.MarshalIndent(recipe, "", "  ")
	return string(data)
}

func extractJSON(s string) string { return mustExtractJSON(s) }

// mustExtractJSON is a thin adapter over ExtractJSONObject that
// preserves the old "best-effort, never panic" contract of the legacy
// helper: on parse failure it still returns a non-empty string so the
// downstream json.Unmarshal path produces its own structured error
// (which is what the retry loop keys off of).
func mustExtractJSON(s string) string {
	out, err := ExtractJSONObject(s)
	if err != nil {
		return out
	}
	return out
}

func findIndex(s, substr string) int {
	for i := 0; i+len(substr) <= len(s); i++ {
		if s[i:i+len(substr)] == substr {
			return i
		}
	}
	return -1
}
