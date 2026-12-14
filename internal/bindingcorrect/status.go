package bindingcorrect

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"reflect"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/tesseracode/tesserapatch/internal/store"
)

// The subject's status is decoded strictly, exactly as `recipe assess`
// decodes it (copied, not shared, so neither command's behaviour can
// drift through the other). Other features' statuses use the native
// lenient load, as the dependency graph does.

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

// lenientStatus mirrors the index renderer's ordinary status load, but
// refuses an image whose graph fields are ambiguous: two members that
// the native decoder would bind to the same field (an exact or escaped
// duplicate, or a case-folded spelling) or a duplicate map key, where
// the native load silently keeps the last value.
func lenientStatus(raw []byte) (store.FeatureStatus, bool) {
	if !utf8.Valid(raw) {
		return store.FeatureStatus{}, false
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	if err := walkLenient(dec, reflect.TypeOf(store.FeatureStatus{}), 0); err != nil {
		return store.FeatureStatus{}, false
	}
	var s store.FeatureStatus
	if err := json.Unmarshal(raw, &s); err != nil {
		return store.FeatureStatus{}, false
	}
	return s, true
}

// foldKey maps every rune to the least rune of its simple case-folding
// orbit, so two keys fold to the same string exactly when
// strings.EqualFold holds for them.
func foldKey(s string) string {
	var b strings.Builder
	for _, r := range s {
		least := r
		for f := unicode.SimpleFold(r); f != r; f = unicode.SimpleFold(f) {
			if f < least {
				least = f
			}
		}
		b.WriteRune(least)
	}
	return b.String()
}

// walkLenient checks one value the native lenient decoder binds to t:
// struct members are unique after case folding, map and untyped object
// keys are unique, and members the native decoder ignores are skipped.
// A nil t is an ignored value.
func walkLenient(dec *json.Decoder, t reflect.Type, depth int) error {
	if depth > maxStatusDepth {
		return errors.New("status nests too deeply")
	}
	tok, err := dec.Token()
	if err != nil {
		return err
	}
	for t != nil && t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	delim, isDelim := tok.(json.Delim)
	switch {
	case isDelim && delim == '{':
		var fields map[string]reflect.Type
		folded := map[string]reflect.Type{}
		if t != nil && t.Kind() == reflect.Struct {
			fields = jsonFields(t)
			for name, ft := range fields {
				folded[foldKey(name)] = ft
			}
		}
		seen := map[string]bool{}
		for dec.More() {
			keyTok, err := dec.Token()
			if err != nil {
				return err
			}
			key, _ := keyTok.(string)
			var next reflect.Type
			switch {
			case t == nil:
			case t.Kind() == reflect.Struct:
				fk := foldKey(key)
				if seen[fk] {
					return fmt.Errorf("status: ambiguous key %q", key)
				}
				seen[fk] = true
				if ft, ok := fields[key]; ok {
					next = ft
				} else {
					next = folded[fk]
				}
			default:
				if seen[key] {
					return fmt.Errorf("status: duplicate key %q", key)
				}
				seen[key] = true
				if t.Kind() == reflect.Map {
					next = t.Elem()
				} else {
					next = t
				}
			}
			if err := walkLenient(dec, next, depth+1); err != nil {
				return err
			}
		}
		_, err := dec.Token()
		return err
	case isDelim && delim == '[':
		var next reflect.Type
		if t != nil {
			switch t.Kind() {
			case reflect.Slice, reflect.Array:
				next = t.Elem()
			case reflect.Interface:
				next = t
			}
		}
		for dec.More() {
			if err := walkLenient(dec, next, depth+1); err != nil {
				return err
			}
		}
		_, err := dec.Token()
		return err
	}
	return nil
}
