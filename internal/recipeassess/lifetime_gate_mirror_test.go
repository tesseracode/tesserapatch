package recipeassess

import (
	"reflect"
	"testing"

	"github.com/tesseracode/tesserapatch/internal/workflow"
)

// The bounded classifier relies on encoding/json matching keys against the
// same field set, in the same order, as the executor's types.
func TestLifetimeGateMirrorsApplyRecipe(t *testing.T) {
	assertGateMirror(t, workflow.ApplyRecipe{}, gateRecipe{})
	assertGateMirror(t, workflow.ApplyRecipe{}, gateCountRecipe{})
	assertGateMirror(t, workflow.RecipeOperation{}, gateOp{})
	if gateWriteFile != "write-file" || gateMaxTypeBytes != 62 {
		t.Fatalf("write-file constants drifted")
	}
}

func assertGateMirror(t *testing.T, legacy, mirror any) {
	t.Helper()
	lt, mt := reflect.TypeOf(legacy), reflect.TypeOf(mirror)
	if lt.NumField() != mt.NumField() {
		t.Fatalf("%v has %d fields, mirror %v has %d", lt, lt.NumField(), mt, mt.NumField())
	}
	for i := 0; i < lt.NumField(); i++ {
		lf, mf := lt.Field(i), mt.Field(i)
		if lf.Name != mf.Name || lf.Tag.Get("json") != mf.Tag.Get("json") || !mf.IsExported() || mf.Anonymous || lf.Anonymous {
			t.Fatalf("field %d: legacy %s %q, mirror %s %q", i, lf.Name, lf.Tag.Get("json"), mf.Name, mf.Tag.Get("json"))
		}
	}
}
