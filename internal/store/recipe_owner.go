package store

import (
	"encoding/json"
	"os"

	"github.com/tesseracode/tesserapatch/internal/recipereceipt"
)

// CheckRecipeStatusOwner binds an extant status to the requested directory.
// Low-level recipe execution has historically also supported bare stores;
// absence is not an assertion of a different owner.
func (s *Store) CheckRecipeStatusOwner(slug string) error {
	_, ownerErr, err := s.loadRecipeStatusOwner(slug)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	return ownerErr
}

func (s *Store) loadRecipeStatusOwner(slug string) (FeatureStatus, error, error) {
	raw, err := s.ReadFeatureFile(slug, "status.json")
	if err != nil {
		return FeatureStatus{}, nil, err
	}
	var status FeatureStatus
	if err := json.Unmarshal([]byte(raw), &status); err != nil {
		return FeatureStatus{}, nil, err
	}
	return status, recipereceipt.CheckJSONOwner(slug, "slug", []byte(raw)), nil
}
