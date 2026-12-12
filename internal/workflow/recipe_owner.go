package workflow

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"

	"github.com/tesseracode/tesserapatch/internal/recipereceipt"
	"github.com/tesseracode/tesserapatch/internal/store"
)

func checkStoredRecipeOwner(s *store.Store, slug string) error {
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

func checkGeneratedRecipeOwner(slug, response string) error {
	raw := []byte(mustExtractJSON(response))
	var recipe ApplyRecipe
	if err := json.Unmarshal(raw, &recipe); err != nil {
		return nil // Undecodable responses retain the legacy retry/raw path.
	}
	return recipereceipt.CheckJSONOwner(slug, "feature", raw)
}

func (e *inventoryEntry) recipeOwnerError() error {
	if e == nil {
		return nil
	}
	if e.StatusOwnerErr != nil {
		return e.StatusOwnerErr
	}
	if e.Status != nil {
		if err := recipereceipt.CheckOwner(e.Slug, e.Status.Slug, "status.slug"); err != nil {
			return err
		}
	}
	if e.Recipe.Err == nil && e.Recipe.Presence != PresenceAbsent {
		// V2 historically decodes one document, not necessarily through
		// EOF. Bind that same document without tightening its op grammar.
		var raw json.RawMessage
		if err := json.NewDecoder(bytes.NewReader(e.Recipe.Bytes)).Decode(&raw); err == nil {
			return recipereceipt.CheckJSONOwner(e.Slug, "feature", raw)
		}
	}
	return nil
}

// Check captured target/closure identities before severity, arbitration or
// persistence. Supersession cannot exclude a foreign recipe from this check.
// Nested verification uses the same capture and the same boundary.
func verifyRecipeOwners(ctx *verifyRunContext, slug string) error {
	if ctx.recipeOwnerErr != nil {
		return ctx.recipeOwnerErr
	}
	seen := map[string]bool{}
	queue := []string{slug}
	for len(queue) != 0 {
		member := queue[0]
		queue = queue[1:]
		if seen[member] {
			continue
		}
		seen[member] = true
		e := ctx.inv.Entry(member)
		if e == nil {
			continue
		}
		if err := e.recipeOwnerError(); err != nil {
			ctx.recipeOwnerErr = err
			return err
		}
		if e.Status != nil {
			for _, d := range e.Status.DependsOn {
				if d.Kind == store.DependencyKindHard {
					queue = append(queue, d.Slug)
				}
			}
		}
	}
	return nil
}
