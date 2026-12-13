package recipeassess

import (
	"encoding"
	"encoding/json"
	"fmt"
	"reflect"
	"testing"

	"github.com/tesseracode/tesserapatch/internal/workflow"
)

// The bounded classifier relies on encoding/json matching keys against the
// same field set, in the same order, as the executor's types, and on each
// mirror leaf reproducing the decode of exactly the Go type it replaces.
func TestLifetimeGateMirrorsApplyRecipe(t *testing.T) {
	for _, m := range []struct{ legacy, mirror reflect.Type }{
		{reflect.TypeFor[workflow.ApplyRecipe](), reflect.TypeFor[gateRecipe]()},
		{reflect.TypeFor[workflow.ApplyRecipe](), reflect.TypeFor[gateCountRecipe]()},
		{reflect.TypeFor[workflow.RecipeOperation](), reflect.TypeFor[gateOp]()},
	} {
		if err := gateMirrorDiff(m.legacy, m.mirror); err != nil {
			t.Fatal(err)
		}
	}
	if gateWriteFile != "write-file" || gateMaxTypeBytes != 62 {
		t.Fatalf("write-file constants drifted")
	}
}

// gateMirrorTypes names the Go type each mirror leaf stands in for. The
// operation element itself is checked by the RecipeOperation mirror.
var gateMirrorTypes = map[reflect.Type]reflect.Type{
	reflect.TypeFor[gateString](): reflect.TypeFor[string](),
	reflect.TypeFor[gateType]():   reflect.TypeFor[string](),
	reflect.TypeFor[gateHash]():   reflect.TypeFor[*string](),
	reflect.TypeFor[gateOps]():    reflect.TypeFor[[]workflow.RecipeOperation](),
	reflect.TypeFor[gateCount]():  reflect.TypeFor[[]workflow.RecipeOperation](),
}

var (
	gateJSONUnmarshaler = reflect.TypeFor[json.Unmarshaler]()
	gateTextUnmarshaler = reflect.TypeFor[encoding.TextUnmarshaler]()
)

func gateCustomDecode(t reflect.Type) error {
	for _, c := range []reflect.Type{t, reflect.PointerTo(t)} {
		if c.Implements(gateJSONUnmarshaler) || c.Implements(gateTextUnmarshaler) {
			return fmt.Errorf("%v has its own decoding", c)
		}
	}
	return nil
}

func gateMirrorDiff(legacy, mirror reflect.Type) error {
	if legacy.Kind() != reflect.Struct || mirror.Kind() != reflect.Struct {
		return fmt.Errorf("%v and %v must both be structs", legacy, mirror)
	}
	if err := gateCustomDecode(legacy); err != nil {
		return err
	}
	if legacy.NumField() != mirror.NumField() {
		return fmt.Errorf("%v has %d fields, mirror %v has %d", legacy, legacy.NumField(), mirror, mirror.NumField())
	}
	for i := 0; i < legacy.NumField(); i++ {
		lf, mf := legacy.Field(i), mirror.Field(i)
		if lf.Name != mf.Name || lf.Tag.Get("json") != mf.Tag.Get("json") || !lf.IsExported() || !mf.IsExported() || lf.Anonymous || mf.Anonymous {
			return fmt.Errorf("%v field %d: legacy %s %q, mirror %s %q", legacy, i, lf.Name, lf.Tag.Get("json"), mf.Name, mf.Tag.Get("json"))
		}
		want, ok := gateMirrorTypes[mf.Type]
		if !ok {
			return fmt.Errorf("%v.%s: mirror type %v stands in for no declared type", legacy, lf.Name, mf.Type)
		}
		if lf.Type != want {
			return fmt.Errorf("%v.%s: legacy type %v, mirror %v reproduces %v", legacy, lf.Name, lf.Type, mf.Type, want)
		}
		if err := gateCustomDecode(lf.Type); err != nil {
			return err
		}
	}
	return nil
}

type gateDriftJSONOp workflow.RecipeOperation

func (*gateDriftJSONOp) UnmarshalJSON([]byte) error { return nil }

type gateDriftTextOp workflow.RecipeOperation

func (gateDriftTextOp) UnmarshalText([]byte) error { return nil }

type gateDriftInner struct {
	Replace string `json:"replace"`
}

// The mirror check must notice each kind of drift that would change what the
// executor's decode accepts or yields.
func TestLifetimeGateMirrorDetectsDrift(t *testing.T) {
	op, recipe := reflect.TypeFor[gateOp](), reflect.TypeFor[gateRecipe]()
	type sameOp struct {
		Type         string  `json:"type"`
		Path         string  `json:"path"`
		Content      string  `json:"content"`
		Search       string  `json:"search"`
		Replace      string  `json:"replace"`
		CreatedBy    string  `json:"created_by,omitempty"`
		PreimageHash *string `json:"preimage_hash,omitempty"`
	}
	type sameRecipe struct {
		Feature    string                     `json:"feature"`
		Operations []workflow.RecipeOperation `json:"operations"`
	}
	if err := gateMirrorDiff(reflect.TypeFor[sameOp](), op); err != nil {
		t.Fatalf("identical operation rejected: %v", err)
	}
	if err := gateMirrorDiff(reflect.TypeFor[sameRecipe](), recipe); err != nil {
		t.Fatalf("identical recipe rejected: %v", err)
	}
	drifts := []struct {
		name   string
		legacy reflect.Type
		mirror reflect.Type
	}{
		{"hash-string", reflect.TypeFor[struct {
			Type         string `json:"type"`
			Path         string `json:"path"`
			Content      string `json:"content"`
			Search       string `json:"search"`
			Replace      string `json:"replace"`
			CreatedBy    string `json:"created_by,omitempty"`
			PreimageHash string `json:"preimage_hash,omitempty"`
		}](), op},
		{"type-pointer", reflect.TypeFor[struct {
			Type         *string `json:"type"`
			Path         string  `json:"path"`
			Content      string  `json:"content"`
			Search       string  `json:"search"`
			Replace      string  `json:"replace"`
			CreatedBy    string  `json:"created_by,omitempty"`
			PreimageHash *string `json:"preimage_hash,omitempty"`
		}](), op},
		{"path-bytes", reflect.TypeFor[struct {
			Type         string  `json:"type"`
			Path         []byte  `json:"path"`
			Content      string  `json:"content"`
			Search       string  `json:"search"`
			Replace      string  `json:"replace"`
			CreatedBy    string  `json:"created_by,omitempty"`
			PreimageHash *string `json:"preimage_hash,omitempty"`
		}](), op},
		{"path-int", reflect.TypeFor[struct {
			Type         string  `json:"type"`
			Path         int     `json:"path"`
			Content      string  `json:"content"`
			Search       string  `json:"search"`
			Replace      string  `json:"replace"`
			CreatedBy    string  `json:"created_by,omitempty"`
			PreimageHash *string `json:"preimage_hash,omitempty"`
		}](), op},
		{"tag-option", reflect.TypeFor[struct {
			Type         string  `json:"type"`
			Path         string  `json:"path,string"`
			Content      string  `json:"content"`
			Search       string  `json:"search"`
			Replace      string  `json:"replace"`
			CreatedBy    string  `json:"created_by,omitempty"`
			PreimageHash *string `json:"preimage_hash,omitempty"`
		}](), op},
		{"tag-name", reflect.TypeFor[struct {
			Type         string  `json:"kind"`
			Path         string  `json:"path"`
			Content      string  `json:"content"`
			Search       string  `json:"search"`
			Replace      string  `json:"replace"`
			CreatedBy    string  `json:"created_by,omitempty"`
			PreimageHash *string `json:"preimage_hash,omitempty"`
		}](), op},
		{"swapped", reflect.TypeFor[struct {
			Type         string  `json:"type"`
			Content      string  `json:"content"`
			Path         string  `json:"path"`
			Search       string  `json:"search"`
			Replace      string  `json:"replace"`
			CreatedBy    string  `json:"created_by,omitempty"`
			PreimageHash *string `json:"preimage_hash,omitempty"`
		}](), op},
		{"extra", reflect.TypeFor[struct {
			Type         string  `json:"type"`
			Path         string  `json:"path"`
			Content      string  `json:"content"`
			Search       string  `json:"search"`
			Replace      string  `json:"replace"`
			CreatedBy    string  `json:"created_by,omitempty"`
			PreimageHash *string `json:"preimage_hash,omitempty"`
			Mode         string  `json:"mode"`
		}](), op},
		{"missing", reflect.TypeFor[struct {
			Type         string  `json:"type"`
			Path         string  `json:"path"`
			Content      string  `json:"content"`
			Search       string  `json:"search"`
			CreatedBy    string  `json:"created_by,omitempty"`
			PreimageHash *string `json:"preimage_hash,omitempty"`
		}](), op},
		{"embedded", reflect.TypeFor[struct {
			Type    string `json:"type"`
			Path    string `json:"path"`
			Content string `json:"content"`
			Search  string `json:"search"`
			gateDriftInner
			CreatedBy    string  `json:"created_by,omitempty"`
			PreimageHash *string `json:"preimage_hash,omitempty"`
		}](), op},
		{"json-unmarshaler", reflect.TypeFor[gateDriftJSONOp](), op},
		{"text-unmarshaler", reflect.TypeFor[gateDriftTextOp](), op},
		{"ops-pointers", reflect.TypeFor[struct {
			Feature    string                      `json:"feature"`
			Operations []*workflow.RecipeOperation `json:"operations"`
		}](), recipe},
		{"ops-array", reflect.TypeFor[struct {
			Feature    string                      `json:"feature"`
			Operations [4]workflow.RecipeOperation `json:"operations"`
		}](), recipe},
		{"feature-pointer", reflect.TypeFor[struct {
			Feature    *string                    `json:"feature"`
			Operations []workflow.RecipeOperation `json:"operations"`
		}](), recipe},
	}
	for _, d := range drifts {
		if err := gateMirrorDiff(d.legacy, d.mirror); err == nil {
			t.Errorf("%s: drift not detected", d.name)
		} else {
			t.Logf("%s: %v", d.name, err)
		}
	}
}
