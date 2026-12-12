package recipeassess

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"reflect"
	"strings"
	"unicode/utf8"

	"github.com/tesseracode/tesserapatch/internal/store"
	"github.com/tesseracode/tesserapatch/internal/workflow"
)

const maxStatusDepth = 64

// decodeStatus strictly decodes one status.json image: valid UTF-8, one
// JSON object through EOF, no duplicate or case-folded keys, only keys
// the FeatureStatus schema declares, null only where the schema holds a
// pointer, slice or map, and every value of the declared type.
func decodeStatus(raw []byte) (store.FeatureStatus, error) {
	if !utf8.Valid(raw) {
		return store.FeatureStatus{}, errors.New("status is not valid UTF-8")
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	if err := walkTyped(dec, reflect.TypeOf(store.FeatureStatus{}), 0); err != nil {
		return store.FeatureStatus{}, err
	}
	if _, err := dec.Token(); !errors.Is(err, io.EOF) {
		return store.FeatureStatus{}, errors.New("status has trailing data")
	}
	strict := json.NewDecoder(bytes.NewReader(raw))
	strict.DisallowUnknownFields()
	var status store.FeatureStatus
	if err := strict.Decode(&status); err != nil {
		return store.FeatureStatus{}, fmt.Errorf("status: %w", err)
	}
	return status, nil
}

// jsonFields maps a struct type's exact JSON member names to field types.
func jsonFields(t reflect.Type) map[string]reflect.Type {
	fields := map[string]reflect.Type{}
	for i := 0; i < t.NumField(); i++ {
		f := t.Field(i)
		if !f.IsExported() {
			continue
		}
		name, _, _ := strings.Cut(f.Tag.Get("json"), ",")
		if name == "-" {
			continue
		}
		if name == "" {
			name = f.Name
		}
		fields[name] = f.Type
	}
	return fields
}

func walkTyped(dec *json.Decoder, t reflect.Type, depth int) error {
	if depth > maxStatusDepth {
		return errors.New("status nests too deeply")
	}
	tok, err := dec.Token()
	if err != nil {
		return fmt.Errorf("status: %w", err)
	}
	if tok == nil {
		switch t.Kind() {
		case reflect.Pointer, reflect.Slice, reflect.Map, reflect.Interface:
			return nil
		}
		return fmt.Errorf("status: null where %s is required", t)
	}
	if t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	delim, isDelim := tok.(json.Delim)
	switch {
	case isDelim && delim == '{':
		var fields map[string]reflect.Type
		switch t.Kind() {
		case reflect.Struct:
			fields = jsonFields(t)
		case reflect.Map, reflect.Interface:
		default:
			return fmt.Errorf("status: object where %s is required", t)
		}
		seen := map[string]bool{}
		for dec.More() {
			keyTok, err := dec.Token()
			if err != nil {
				return fmt.Errorf("status: %w", err)
			}
			key, _ := keyTok.(string)
			if seen[key] {
				return fmt.Errorf("status: duplicate key %q", key)
			}
			seen[key] = true
			next := t
			switch t.Kind() {
			case reflect.Struct:
				ft, ok := fields[key]
				if !ok {
					return fmt.Errorf("status: unknown key %q", key)
				}
				next = ft
			case reflect.Map:
				next = t.Elem()
			}
			if err := walkTyped(dec, next, depth+1); err != nil {
				return err
			}
		}
		_, err := dec.Token()
		return err
	case isDelim && delim == '[':
		next := t
		switch t.Kind() {
		case reflect.Slice, reflect.Array:
			next = t.Elem()
		case reflect.Interface:
		default:
			return fmt.Errorf("status: array where %s is required", t)
		}
		for dec.More() {
			if err := walkTyped(dec, next, depth+1); err != nil {
				return err
			}
		}
		_, err := dec.Token()
		return err
	}
	return nil
}

// losslessStatus reports whether re-encoding the typed status loses or
// changes any member of the original image, so a staged status that
// preserves "every other field" cannot silently drop one.
func losslessStatus(raw []byte, status store.FeatureStatus) bool {
	encoded, err := json.Marshal(status)
	if err != nil {
		return false
	}
	generic := func(b []byte) (any, bool) {
		dec := json.NewDecoder(bytes.NewReader(b))
		dec.UseNumber()
		var v any
		if err := dec.Decode(&v); err != nil {
			return nil, false
		}
		return v, true
	}
	a, okA := generic(raw)
	b, okB := generic(encoded)
	return okA && okB && reflect.DeepEqual(a, b)
}

// permittedPreApply is the manual checkpoint's admitted lifecycle set.
func permittedPreApply(state store.FeatureState) bool {
	switch state {
	case store.StateRequested, store.StateAnalyzed, store.StateDefined, store.StateImplementing:
		return true
	}
	return false
}

func applyRecorded(a store.ApplySummary) bool { return a != (store.ApplySummary{}) }

// pendingUnapply is the conservative read-only form of the unapply
// baseline guard's captured inputs.
func pendingUnapply(status store.FeatureStatus) bool {
	return workflow.RecordPendingBaselineCandidate(status)
}

// manualNote is the staged latest-transition note. It describes the
// transition only; it is not the receipt.
func manualNote(base, receiptID string) string {
	return fmt.Sprintf("Manual recipe accepted at %s (%s)", base, receiptID)
}

// stagedStampPlaceholder stands in for the one frozen update stamp a
// qualified publisher would choose; staged images are never hashed into
// the plan, so assessment fixes no clock value.
const stagedStampPlaceholder = "0001-01-01T00:00:00Z"

// stageStatus derives the manual checkpoint status from the frozen old
// status, preserving every other field.
func stageStatus(old store.FeatureStatus, base, receiptID string) (store.FeatureStatus, []byte, error) {
	s := old
	s.State = store.StateImplementing
	s.LastCommand = "implement"
	s.UpdatedAt = stagedStampPlaceholder
	s.Notes = manualNote(base, receiptID)
	b, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return store.FeatureStatus{}, nil, err
	}
	return s, append(b, '\n'), nil
}

// lenientStatus mirrors the index renderer's ordinary status load.
func lenientStatus(raw []byte) (store.FeatureStatus, bool) {
	var s store.FeatureStatus
	if err := json.Unmarshal(raw, &s); err != nil {
		return store.FeatureStatus{}, false
	}
	return s, true
}
