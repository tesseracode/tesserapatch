package workflow

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/tesseracode/tesserapatch/internal/recipereceipt"
	"github.com/tesseracode/tesserapatch/internal/safety"
	"github.com/tesseracode/tesserapatch/internal/store"
)

// RecipeExecResult is the result of executing or dry-running a recipe.
type RecipeExecResult struct {
	Success    bool     `json:"success"`
	Operations int      `json:"operations"`
	Applied    int      `json:"applied"`
	Skipped    int      `json:"skipped"`
	Errors     []string `json:"errors,omitempty"`
	Messages   []string `json:"messages,omitempty"`
	// Warnings collects non-fatal advisories emitted during dry-run
	// (e.g. C5 F2: hard-parent created_by + missing target downgrades
	// from E to W per PRD §4.3). Execute-mode never populates this —
	// the same condition aborts apply with ErrPathCreatedByParent.
	Warnings []string `json:"warnings,omitempty"`
}

// DryRunRecipe validates a recipe against the codebase without modifying anything.
//
// Takes the store so the M14 created_by apply-time gate (ADR-011 D4) can
// classify each op against the child feature's declared dependencies.
// When Config.FeaturesDependencies is false the gate is a no-op and
// behaviour is byte-identical to v0.5.3.
//
// C5 F2: per PRD §4.3, dry-run downgrades hard-parent created_by misses
// to a warning (the op is reported as "would succeed once parent is
// applied" rather than aborting the recipe). Execute-mode keeps the
// hard error to abort apply. Recipe-shape validation errors (created_by
// names a feature outside depends_on) remain hard errors in both modes.
//
// v0.12.0 Wave β (Slice 2, PRD-write-file-recipe-safety AC-2/3/4/5,
// ADR-029 D3): a `write-file` preimage-precondition precheck runs
// FIRST and short-circuits the whole recipe if any op fails
// (all-or-nothing per D3). Legacy recipes lacking `preimage_hash`
// route to a warning per ADR-029 D4.
func DryRunRecipe(s *store.Store, slug string, recipe ApplyRecipe) RecipeExecResult {
	result := RecipeExecResult{Operations: len(recipe.Operations)}
	if err := checkRecipeBarrier(s); err != nil {
		result.Errors = []string{err.Error()}
		return result
	}
	if err := checkExecutionOwner(s, slug, recipe); err != nil {
		result.Errors = []string{err.Error()}
		return result
	}

	// v0.12.0 Wave β Slice 2 — write-file preimage precheck (PRD §3.3,
	// ADR-029 D3 all-or-nothing). Slice 4 will feed a supersession-aware
	// severity flag here; for now every recipe is treated as effective.
	pre := runWriteFilePreimagePrecheck(s, recipe)
	// The read-only precheck keeps its own containment refusals; a recipe
	// it admits is checked against the receipt slots before any operation.
	if len(pre.Errors) == 0 {
		if err := CheckRecipeSlotTargets(s.Root, recipe); err != nil {
			result.Errors = []string{err.Error()}
			return result
		}
	}
	for _, w := range pre.Warnings {
		result.Warnings = append(result.Warnings, w)
	}
	if len(pre.Errors) > 0 {
		result.Errors = append(result.Errors, pre.Errors...)
		result.Success = false
		return result
	}

	for i, op := range recipe.Operations {
		if pre.AlreadyPresent[i] {
			result.Applied++
			result.Skipped++
			result.Messages = append(result.Messages, fmt.Sprintf("[write-file] %s: already present (exact postimage), no write", op.Path))
			continue
		}
		var msg, warn string
		var err error
		if preview, ok := pre.prefixPreview[i]; ok {
			msg, warn, err = preview.message, preview.warning, preview.err
		} else {
			msg, warn, err = dryRunOperation(s, recipe.Feature, op)
		}
		if err != nil {
			result.Errors = append(result.Errors, fmt.Sprintf("[%s] %s: %v", op.Type, op.Path, err))
			continue
		}
		result.Applied++
		result.Messages = append(result.Messages, msg)
		if warn != "" {
			result.Warnings = append(result.Warnings, fmt.Sprintf("[%s] %s: %s", op.Type, op.Path, warn))
		}
	}
	result.Success = len(result.Errors) == 0
	return result
}

// ExecuteRecipe applies recipe operations to the codebase with path safety checks.
//
// See DryRunRecipe re: the created_by apply-time gate.
//
// v0.12.0 Wave β (Slice 2, PRD-write-file-recipe-safety AC-2/3/4/5/6,
// ADR-029 D3): a `write-file` preimage-precondition precheck runs
// BEFORE any file mutation. If any `write-file` op's precondition
// fails, NO operation from the recipe is written (D3 all-or-nothing).
// Legacy recipes lacking `preimage_hash` route to a warning per
// ADR-029 D4 and execution proceeds.
func ExecuteRecipe(s *store.Store, slug string, recipe ApplyRecipe) RecipeExecResult {
	return executeRecipeWithOperation(s, slug, recipe, executeOperation)
}

func executeRecipeWithOperation(s *store.Store, slug string, recipe ApplyRecipe, execute func(*store.Store, string, RecipeOperation) error) RecipeExecResult {
	result := RecipeExecResult{Operations: len(recipe.Operations)}
	if err := checkRecipeBarrier(s); err != nil {
		result.Errors = []string{err.Error()}
		return result
	}
	if err := checkExecutionOwner(s, slug, recipe); err != nil {
		result.Errors = []string{err.Error()}
		return result
	}

	pre := runWriteFilePreimagePrecheck(s, recipe)
	// As in DryRunRecipe: precheck refusals first, then the slot check.
	if len(pre.Errors) == 0 {
		if err := CheckRecipeSlotTargets(s.Root, recipe); err != nil {
			result.Errors = []string{err.Error()}
			return result
		}
	}
	for _, w := range pre.Warnings {
		result.Warnings = append(result.Warnings, w)
	}
	if len(pre.Errors) > 0 {
		result.Errors = append(result.Errors, pre.Errors...)
		result.Success = false
		return result
	}

	for i, op := range recipe.Operations {
		if pre.AlreadyPresent[i] {
			present, err := recipeNoopStillPresent(s.Root, op)
			// The recheck tags unresolved containment as path safety too;
			// original write authority only permits proven-contained fallback.
			if errors.Is(err, errRecipePrefixPathSafety) {
				result.Errors = append(result.Errors, fmt.Sprintf("[write-file] %s: %v", op.Path, err))
				break
			}
			if present {
				result.Applied++
				result.Skipped++
				result.Messages = append(result.Messages, fmt.Sprintf("[write-file] %s: already present (exact postimage), no write", op.Path))
				continue
			}
			if !pre.WriteAuthorized[i] {
				drift := PreimagePrecheckResult{}
				drift.appendDrift(recipePrefixDrift(recipe.Feature, i, op, "execution no longer matches the ordered no-write witness"),
					pre.superseded, pre.superseder)
				result.Errors = append(result.Errors, drift.Errors...)
				result.Warnings = append(result.Warnings, drift.Warnings...)
				if len(drift.Errors) != 0 {
					break
				}
			}
		}
		if err := execute(s, recipe.Feature, op); err != nil {
			result.Errors = append(result.Errors, fmt.Sprintf("[%s] %s: %v", op.Type, op.Path, err))
		} else {
			result.Applied++
			result.Messages = append(result.Messages, fmt.Sprintf("[%s] %s: OK", op.Type, op.Path))
		}
	}
	result.Success = len(result.Errors) == 0
	return result
}

// LoadRecipe reads and parses apply-recipe.json for a feature.
func LoadRecipe(s *store.Store, slug string) (ApplyRecipe, error) {
	if err := checkRecipeBarrier(s); err != nil {
		return ApplyRecipe{}, err
	}
	data, err := s.ReadFeatureFile(slug, filepath.Join("artifacts", "apply-recipe.json"))
	recipe, err := LoadRecipeBytes(slug, []byte(data), err)
	if err != nil {
		return ApplyRecipe{}, err
	}
	if err := s.CheckRecipeStatusOwner(slug); err != nil {
		return ApplyRecipe{}, err
	}
	return recipe, nil
}

// LoadRecipeBytes preserves legacy decoding/errors over an immutable capture.
func LoadRecipeBytes(slug string, data []byte, readErr error) (ApplyRecipe, error) {
	if readErr != nil {
		return ApplyRecipe{}, fmt.Errorf("no recipe found — run 'tpatch implement %s' first", slug)
	}
	if err := recipereceipt.CheckJSONOwner(slug, "feature", data); err != nil {
		return ApplyRecipe{}, err
	}
	var recipe ApplyRecipe
	if err := json.Unmarshal(data, &recipe); err != nil {
		return ApplyRecipe{}, fmt.Errorf("invalid recipe JSON: %w", err)
	}
	return recipe, nil
}

func checkExecutionOwner(s *store.Store, slug string, recipe ApplyRecipe) error {
	if err := recipereceipt.CheckOwner(slug, recipe.Feature, "recipe.feature"); err != nil {
		return err
	}
	return s.CheckRecipeStatusOwner(slug)
}

// CheckRecipeSlotTargets refuses a recipe, before any of its operations
// runs, when an operation's target in the workspace rooted at root could
// create, modify or replace a recipe receipt slot (ADR-013 A7.3). The
// error names the first such operation and wraps the slot refusal.
// Targets outside the workspace are left to each operation's own path
// safety refusal.
func CheckRecipeSlotTargets(root string, recipe ApplyRecipe) error {
	if i, err := recipeSlotRefusal(root, root, recipe.Operations); err != nil {
		op := recipe.Operations[i]
		return fmt.Errorf("[%s] %s: %w", op.Type, op.Path, err)
	}
	return nil
}

// recipeSlotRefusal checks every operation target in base, the tree the
// operations are applied to, against the receipt slots of the workspace
// rooted at root; base is root itself or a shadow worktree inside it.
// ensure-directory leaves an existing directory unchanged, so an
// existing directory on a slot's path is no write for it.
func recipeSlotRefusal(root, base string, ops []RecipeOperation) (int, error) {
	for i, op := range ops {
		target := filepath.Join(base, op.Path)
		if safety.EnsureSafeRepoPath(base, target) != nil {
			continue
		}
		err := recipereceipt.CheckSlotWrite(root, target)
		if err == nil {
			continue
		}
		if p, ok := recipereceipt.AsSlotProtectedError(err); ok && op.Type == "ensure-directory" && p.Dir && p.Err == nil {
			continue
		}
		return i, err
	}
	return -1, nil
}

func dryRunOperation(s *store.Store, slug string, op RecipeOperation) (string, string, error) {
	repoRoot := s.Root
	target := filepath.Join(repoRoot, op.Path)
	if err := safety.EnsureSafeRepoPath(repoRoot, target); err != nil {
		return "", "", fmt.Errorf("path safety: %w", err)
	}

	switch op.Type {
	case "write-file":
		if _, err := os.Stat(filepath.Dir(target)); os.IsNotExist(err) {
			return "", "", fmt.Errorf("parent directory does not exist")
		}
		return fmt.Sprintf("[write-file] would write %s (%d bytes)", op.Path, len(op.Content)), "", nil

	case "replace-in-file":
		// M14 created_by gate (ADR-011 D4): classify the op before the
		// bare not-found error so a hard-parent miss surfaces with
		// actionable context. Soft parents emit a warning then fall
		// through to the existing not-found path.
		_, statErr := os.Stat(target)
		targetExists := statErr == nil
		if gateErr := checkCreatedByGate(s, slug, op, targetExists); gateErr != nil {
			// C5 F2 / PRD §4.3: dry-run downgrades a hard-parent
			// created_by miss from E to W. The op is reported as "would
			// succeed once parent is applied" so the recipe-level
			// summary shows it among Applied (not Errors). Recipe-shape
			// validation errors (parent-not-in-depends_on, unknown kind)
			// keep their hard-error status in both dry-run and execute.
			if errors.Is(gateErr, ErrPathCreatedByParent) {
				warn := fmt.Sprintf("warning: path %s will be created by parent feature %s; apply %s before executing", op.Path, op.CreatedBy, op.CreatedBy)
				return fmt.Sprintf("[replace-in-file] %s (deferred — created_by parent %s)", op.Path, op.CreatedBy), warn, nil
			}
			return "", "", gateErr
		}
		content, err := os.ReadFile(target)
		if err != nil {
			return "", "", fmt.Errorf("file not found: %w", err)
		}
		idx, err := recipeReplacementIndex(string(content), op)
		if err != nil {
			return "", "", err
		}
		line := strings.Count(string(content[:idx]), "\n") + 1
		return fmt.Sprintf("[replace-in-file] would replace in %s (match at line %d)", op.Path, line), "", nil

	case "append-file":
		_, statErr := os.Stat(target)
		targetExists := statErr == nil
		if gateErr := checkCreatedByGate(s, slug, op, targetExists); gateErr != nil {
			if errors.Is(gateErr, ErrPathCreatedByParent) {
				warn := fmt.Sprintf("warning: path %s will be created by parent feature %s; apply %s before executing", op.Path, op.CreatedBy, op.CreatedBy)
				return fmt.Sprintf("[append-file] %s (deferred — created_by parent %s)", op.Path, op.CreatedBy), warn, nil
			}
			return "", "", gateErr
		}
		if !targetExists {
			return "", "", fmt.Errorf("file not found: %s", op.Path)
		}
		return fmt.Sprintf("[append-file] would append to %s (%d bytes)", op.Path, len(op.Content)), "", nil

	case "ensure-directory":
		if info, err := os.Stat(target); err == nil && info.IsDir() {
			return fmt.Sprintf("[ensure-directory] %s already exists", op.Path), "", nil
		}
		return fmt.Sprintf("[ensure-directory] would create %s", op.Path), "", nil

	default:
		return "", "", fmt.Errorf("unknown operation type %q", op.Type)
	}
}

func executeOperation(s *store.Store, slug string, op RecipeOperation) error {
	repoRoot := s.Root
	target := filepath.Join(repoRoot, op.Path)
	if err := safety.EnsureSafeRepoPath(repoRoot, target); err != nil {
		return fmt.Errorf("path safety: %w", err)
	}

	switch op.Type {
	case "write-file":
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return err
		}
		return os.WriteFile(target, []byte(op.Content), 0o644)

	case "replace-in-file":
		_, statErr := os.Stat(target)
		targetExists := statErr == nil
		if gateErr := checkCreatedByGate(s, slug, op, targetExists); gateErr != nil {
			return gateErr
		}
		content, err := os.ReadFile(target)
		if err != nil {
			return fmt.Errorf("file not found: %w", err)
		}
		replaced, _, err := replaceRecipeText(string(content), op, 0)
		if err != nil {
			return err
		}
		return os.WriteFile(target, []byte(replaced), 0o644)

	case "append-file":
		_, statErr := os.Stat(target)
		targetExists := statErr == nil
		if gateErr := checkCreatedByGate(s, slug, op, targetExists); gateErr != nil {
			return gateErr
		}
		f, err := os.OpenFile(target, os.O_APPEND|os.O_WRONLY, 0o644)
		if err != nil {
			return err
		}
		defer f.Close()
		_, err = f.WriteString(op.Content)
		return err

	case "ensure-directory":
		return os.MkdirAll(target, 0o755)

	default:
		return fmt.Errorf("unknown operation type %q", op.Type)
	}
}
