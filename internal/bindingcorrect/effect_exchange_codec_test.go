package bindingcorrect

import (
	"encoding/json"
	"strings"
	"testing"
)

func exchangeRequest(pin string) EffectRequest {
	o := EffectObservable{"lookup", "found", "no-write"}
	return EffectRequest{Schema: EffectRequestV1, Stage: "plan", Pin: pin, Plan: EffectPlan{
		Original: EffectKey{"alpha", 1}, External: []string{}, Obligations: []EffectObligation{{Original: o, Candidate: o}},
	}}
}

func wire(t *testing.T, value any) []byte {
	t.Helper()
	data, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func TestEffectExchangeCodec(t *testing.T) {
	q := exchangeRequest(strings.Repeat("a", 40))
	raw := string(wire(t, q))
	if _, err := decodeExchange([]byte(raw)); err != nil {
		t.Fatal(err)
	}
	for i, bad := range []string{
		raw + " ", raw + raw, raw[:len(raw)-1], strings.Replace(raw, "v1", "v2", 1),
		strings.Replace(raw, q.Pin, "HEAD", 1), strings.Replace(raw, `"Slug"`, `"slug"`, 1),
		strings.Replace(raw, `"Slug"`, `"Slug":"alpha","Slug"`, 1),
		strings.Replace(raw, `"Name"`, `"unknown":null,"Name"`, 1),
		strings.Replace(raw, `"External":[]`, `"External":null`, 1),
		strings.Replace(raw, `"Runs":null`, `"Runs":[]`, 1),
		strings.Replace(raw, "plan", "check", 1), strings.Repeat("[", 17) + strings.Repeat("]", 17),
		"[" + strings.Repeat("null,", 33000) + "null]", raw + strings.Repeat(" ", 8<<20),
	} {
		if _, err := decodeExchange([]byte(bad)); err == nil {
			t.Errorf("accepted malformed request %d", i)
		}
	}
}
