package intent

import "testing"

func TestP12VerifyEvidenceTypes(t *testing.T) {
	for _, field := range []string{`"failed_check_ids":[1]`, `"failed_at":{}`, `"dependency_digest":false`, `"binding_unavailable":"true"`} {
		if _, ok := decodeStatusDocument([]byte(`{"state":"defined","verify":{` + field + `}}`)); ok {
			t.Errorf("accepted malformed %s", field)
		}
	}
	if _, ok := decodeStatusDocument([]byte(`{"state":"defined","verify":{"failed_check_ids":["recipe_parses"],"failed_at":"parent-replay","future":1}}`)); !ok {
		t.Fatal("valid evidence rejected")
	}
}
