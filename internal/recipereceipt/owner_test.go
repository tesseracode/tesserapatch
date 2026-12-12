package recipereceipt

import "testing"

func TestConsumptionOwner(t *testing.T) {
	for _, raw := range []string{
		`{}`, `null`, `[]`, `{"feature":null}`, `{"feature":7}`,
		`{"feature":""}`, `{"feature":"foreign"}`, `{"Feature":"demo"}`,
		`{"feature":"foreign","feature":"demo"}`,
		`{"feature":"demo","feature":"demo"}`,
		`{"feature":"demo","featu\u0072e":"demo"}`,
		`{"feature":"demo","FEATURE":"demo"}`,
	} {
		if err := CheckJSONOwner("demo", "feature", []byte(raw)); !IsOwnerError(err) {
			t.Errorf("%s: want typed owner error, got %v", raw, err)
		}
	}
	for _, raw := range []string{
		`{"feature":"demo"}`,
		`{"feature":"demo","operations":[]}`,
		`{"feature":"demo","operations":[{"type":"legacy","unknown":null,"type":"write-file"}],"extra":true}`,
		`{"featu\u0072e":"demo"}`,
		`not JSON`, `{"feature":"foreign"`, `{"feature":"demo"} trailing`,
	} {
		if err := CheckJSONOwner("demo", "feature", []byte(raw)); err != nil {
			t.Errorf("legacy decoding/raw producer belongs to caller: %s: %v", raw, err)
		}
	}
	if err := CheckOwner("demo", "", "feature"); !IsOwnerError(err) {
		t.Fatalf("missing decoded owner: %v", err)
	}
}
