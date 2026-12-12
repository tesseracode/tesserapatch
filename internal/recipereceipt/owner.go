package recipereceipt

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
)

// OwnerError is an integrity refusal, not a coverage or preimage failure.
// Callers must not downgrade it or use a prepare/generation fallback.
type OwnerError struct {
	Slug  string
	Field string
}

func (e *OwnerError) Error() string {
	return fmt.Sprintf("owner-mismatch: %s must name requested feature %q exactly and unambiguously", e.Field, e.Slug)
}

func IsOwnerError(err error) bool {
	var owner *OwnerError
	return errors.As(err, &owner)
}

// CheckOwner compares a decoded owner to the caller's directory identity.
func CheckOwner(slug, owner, field string) error {
	if slug == "" || owner != slug {
		return &OwnerError{Slug: slug, Field: field}
	}
	return nil
}

// CheckJSONOwner checks only the top-level owner of syntactically valid
// JSON. It deliberately does not tighten legacy operation decoding.
// Undecodable input remains the caller's existing parse/raw-producer case.
func CheckJSONOwner(slug, field string, raw []byte) error {
	if !json.Valid(raw) {
		return nil
	}
	bad := &OwnerError{Slug: slug, Field: field}
	d := json.NewDecoder(bytes.NewReader(raw))
	tok, err := d.Token()
	if err != nil || tok != json.Delim('{') {
		return bad
	}
	count := 0
	for d.More() {
		tok, err := d.Token()
		if err != nil {
			return bad
		}
		key, ok := tok.(string)
		if !ok {
			return bad
		}
		var value json.RawMessage
		if err := d.Decode(&value); err != nil {
			return bad
		}
		if !strings.EqualFold(key, field) {
			continue
		}
		count++
		var owner string
		if key != field || count != 1 || json.Unmarshal(value, &owner) != nil ||
			CheckOwner(slug, owner, field) != nil {
			return bad
		}
	}
	if count != 1 {
		return bad
	}
	return nil
}
