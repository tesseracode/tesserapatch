package recipereceipt

import (
	"bytes"
	"encoding/json"
	"reflect"
	"strings"
	"testing"
	"unicode/utf8"
)

// Golden vector computed independently of this package (Python
// json.dumps(sort_keys, compact) + hashlib), pinned byte for byte.
const (
	goldenReceiptID   = "ir_304bb35eed2bea20994a706d4fcab58eb0c2ee9d5a620e11dc2e6ceaccae7a61"
	goldenReceiptFile = `{"feature":"demo-feature","kind":"manual-recipe-acceptance","object_format":"sha1","payload":{"base":{"assertion":{"state":"derived","value":"bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"},"commit":{"state":"validated","value":"bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"},"source":{"state":"derived","value":"checkpoint-head"},"source_sha256":{"state":"derived","value":"6d2a1dda4cbdae993406f202bffb2e54d74732c06c00b9d592664784e01f5fe6"}},"bindings":{"prerequisites":{"state":"validated","value":"fe4c07f571f9e0563a1d33188d74a78fb10605439069b39b9cd1b622cf6f39b7"},"prior_provenance":{"state":"validated","value":{"present":false}}},"patch":{"at_authorship":{"state":"unknown"}},"proof":{"method":{"state":"derived","value":"literal-base-and-ordered-ops/v1"},"operations":[{"execution":{"state":"validated","value":"compatible"},"gate":{"state":"validated","value":{"blob":"dddddddddddddddddddddddddddddddddddddddd","git_mode":"100755","kind":"sha256-match","sha256":"cccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccc"}},"index":{"state":"derived","value":1}},{"execution":{"state":"validated","value":"compatible"},"gate":{"state":"validated","value":{"kind":"absent"}},"index":{"state":"derived","value":2}},{"execution":{"state":"validated","value":"compatible"},"gate":{"state":"validated","value":{"kind":"ungated"}},"index":{"state":"derived","value":3}},{"execution":{"state":"validated","value":"compatible"},"gate":{"state":"validated","value":{"kind":"not-write-file"}},"index":{"state":"derived","value":4}}]},"subject":{"recipe":{"state":"derived","value":{"length":123,"mode":420,"present":true,"sha256":"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"}}},"unknowns":{"capture_event":{"state":"unknown"},"original_author":{"state":"unknown"},"original_generation_base":{"state":"unknown"},"original_generation_time":{"state":"unknown"}}},"receipt_id":"ir_304bb35eed2bea20994a706d4fcab58eb0c2ee9d5a620e11dc2e6ceaccae7a61","validation_version":1,"version":1}` + "\n"
)

func goldenReceipt() Receipt {
	return Receipt{
		Kind:            KindManualRecipeAcceptance,
		Feature:         "demo-feature",
		ObjectFormat:    "sha1",
		Recipe:          Identity{Present: true, SHA256: strings.Repeat("a", 64), Length: 123, Mode: 0o644},
		Base:            strings.Repeat("b", 40),
		PriorProvenance: Identity{},
		Prerequisites:   "fe4c07f571f9e0563a1d33188d74a78fb10605439069b39b9cd1b622cf6f39b7",
		Proof: []GateResult{
			{Kind: GateSHA256Match, SHA256: strings.Repeat("c", 64), Blob: strings.Repeat("d", 40), GitMode: "100755"},
			{Kind: GateAbsent}, {Kind: GateUngated}, {Kind: GateNotWriteFile},
		},
	}
}

func TestReceiptGoldenVector(t *testing.T) {
	id, file, err := goldenReceipt().Encode()
	if err != nil {
		t.Fatal(err)
	}
	if id != goldenReceiptID {
		t.Fatalf("id %s", id)
	}
	if string(file) != goldenReceiptFile {
		t.Fatalf("bytes differ:\n%s", file)
	}
	without := strings.Replace(strings.TrimSuffix(goldenReceiptFile, "\n"), `"receipt_id":"`+goldenReceiptID+`",`, "", 1)
	if ReceiptID([]byte(without)) != goldenReceiptID {
		t.Fatal("ID must hash the canonical envelope without receipt_id and without LF")
	}
	got, gotID, err := DecodeReceipt([]byte(goldenReceiptFile))
	if err != nil {
		t.Fatal(err)
	}
	if gotID != id || !reflect.DeepEqual(got, goldenReceipt()) {
		t.Fatalf("round trip %+v", got)
	}
	if got, _, err := DecodeReceiptAt(KindManualRecipeAcceptance, "demo-feature", file); err != nil || got.Feature != "demo-feature" {
		t.Fatal(err)
	}
}

func TestReceiptKindsSlotsAndFormats(t *testing.T) {
	for kind, want := range map[ReceiptKind]string{
		KindManualRecipeAcceptance: "artifacts/identity-receipts/manual-recipe-acceptance/current.json",
		KindLegacyRecipeAdoption:   "artifacts/identity-receipts/legacy-recipe-adoption/current.json",
	} {
		if got, err := SlotPath(kind); err != nil || got != want {
			t.Fatalf("%s: %s %v", kind, got, err)
		}
	}
	for _, k := range []ReceiptKind{"legacy-patch-adoption", "same-byte-binding-correction", "", "../x"} {
		_, err := SlotPath(k)
		wantCode(t, err, CodeBindingMalformed)
	}

	legacy := goldenReceipt()
	legacy.Kind = KindLegacyRecipeAdoption
	_, file, err := legacy.Encode()
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(file, []byte(`"source":{"state":"derived","value":"status-apply-base"}`)) {
		t.Fatal("legacy adoption must bind status-apply-base")
	}
	_, _, err = DecodeReceiptAt(KindManualRecipeAcceptance, "demo-feature", file)
	wantCode(t, err, CodeBindingMalformed)
	_, _, err = DecodeReceiptAt(KindLegacyRecipeAdoption, "other", file)
	wantCode(t, err, CodeBindingMalformed)

	s256 := goldenReceipt()
	s256.ObjectFormat = "sha256"
	if _, _, err := s256.Encode(); CodeOf(err) != CodeBindingMalformed {
		t.Fatal("a sha1-length OID must not encode as sha256")
	}
	s256.Base = strings.Repeat("e", 64)
	s256.Proof[0].Blob = strings.Repeat("f", 64)
	_, file, err = s256.Encode()
	if err != nil {
		t.Fatal(err)
	}
	if got, _, err := DecodeReceipt(file); err != nil || !reflect.DeepEqual(got, s256) {
		t.Fatalf("sha256 round trip: %v", err)
	}

	prior := goldenReceipt()
	prior.PriorProvenance = Identity{Present: true, SHA256: strings.Repeat("1", 64), Length: 0, Mode: 0o600}
	_, file, err = prior.Encode()
	if err != nil {
		t.Fatal(err)
	}
	if got, _, err := DecodeReceipt(file); err != nil || got.PriorProvenance != prior.PriorProvenance {
		t.Fatal("empty-present prior provenance is not absence")
	}

	// F5 (A7.1): a historical receipt needs a literal absent or
	// sha256-match gate; a manual acceptance may be all-ungated.
	manual := goldenReceipt()
	manual.Proof = []GateResult{{Kind: GateUngated}, {Kind: GateNotWriteFile}}
	if _, _, err := manual.Encode(); err != nil {
		t.Fatalf("all-ungated manual acceptance: %v", err)
	}
	for _, rows := range [][]GateResult{{{Kind: GateUngated}}, {{Kind: GateUngated}, {Kind: GateNotWriteFile}}, {{Kind: GateNotWriteFile}}} {
		r := goldenReceipt()
		r.Kind, r.Proof = KindLegacyRecipeAdoption, rows
		_, _, err := r.Encode()
		wantCode(t, err, CodeBindingMalformed)
	}
	for _, rows := range [][]GateResult{{{Kind: GateUngated}, {Kind: GateAbsent}}, {goldenReceipt().Proof[0]}} {
		r := goldenReceipt()
		r.Kind, r.Proof = KindLegacyRecipeAdoption, rows
		if _, _, err := r.Encode(); err != nil {
			t.Fatalf("legacy with a literal gate: %v", err)
		}
	}

	for name, mutate := range map[string]func(*Receipt){
		"patch kind":         func(r *Receipt) { r.Kind = "legacy-patch-adoption" },
		"unknown kind":       func(r *Receipt) { r.Kind = "manual" },
		"bad feature":        func(r *Receipt) { r.Feature = "Demo" },
		"bad format":         func(r *Receipt) { r.ObjectFormat = "md5" },
		"absent recipe":      func(r *Receipt) { r.Recipe = Identity{} },
		"mode bits":          func(r *Receipt) { r.Recipe.Mode = 0o100644 },
		"recipe over cap":    func(r *Receipt) { r.Recipe.Length = MaxRecipeBytes + 1 },
		"absent with hash":   func(r *Receipt) { r.PriorProvenance = Identity{SHA256: strings.Repeat("1", 64)} },
		"short base":         func(r *Receipt) { r.Base = "bbbb" },
		"bad prerequisites":  func(r *Receipt) { r.Prerequisites = "x" },
		"no proof rows":      func(r *Receipt) { r.Proof = nil },
		"bad git mode":       func(r *Receipt) { r.Proof[0].GitMode = "120000" },
		"absent with fields": func(r *Receipt) { r.Proof[1].SHA256 = strings.Repeat("c", 64) },
		"unknown gate kind":  func(r *Receipt) { r.Proof[2].Kind = "partial" },
	} {
		r := goldenReceipt()
		mutate(&r)
		if _, _, err := r.Encode(); CodeOf(err) != CodeBindingMalformed {
			t.Fatalf("%s: %v", name, err)
		}
	}
}

func TestDecodeReceiptRejects(t *testing.T) {
	golden := strings.TrimSuffix(goldenReceiptFile, "\n")
	sub := func(old, new string) string {
		if !strings.Contains(golden, old) {
			t.Fatalf("fixture lacks %q", old)
		}
		return strings.Replace(golden, old, new, 1) + "\n"
	}
	tamperedID := goldenReceiptID[:len(goldenReceiptID)-1] + "0"
	cases := map[string]string{
		"no LF":                golden,
		"CRLF":                 golden + "\r\n",
		"two LF":               golden + "\n\n",
		"leading space":        " " + golden + "\n",
		"spaced":               strings.Replace(golden, `"kind":"manual`, `"kind": "manual`, 1) + "\n",
		"unsorted":             sub(`{"feature":"demo-feature","kind":"manual-recipe-acceptance"`, `{"kind":"manual-recipe-acceptance","feature":"demo-feature"`),
		"tampered ID":          sub(goldenReceiptID, tamperedID),
		"tampered payload":     sub(`"length":123`, `"length":124`),
		"mode as string":       sub(`"mode":420`, `"mode":"420"`),
		"mode with type bits":  sub(`"mode":420`, `"mode":33188`),
		"negative number":      sub(`"length":123`, `"length":-123`),
		"float number":         sub(`"length":123`, `"length":123.0`),
		"exponent number":      sub(`"length":123`, `"length":1.23e2`),
		"leading zero":         sub(`"length":123`, `"length":0123`),
		"version 2":            sub(`"version":1}`, `"version":2}`),
		"null version":         sub(`"version":1}`, `"version":null}`),
		"null fact":            sub(`"capture_event":{"state":"unknown"}`, `"capture_event":null`),
		"unknown with null":    sub(`"capture_event":{"state":"unknown"}`, `"capture_event":{"state":"unknown","value":null}`),
		"unknown with value":   sub(`"capture_event":{"state":"unknown"}`, `"capture_event":{"state":"unknown","value":"ci"}`),
		"unknown made derived": sub(`"capture_event":{"state":"unknown"}`, `"capture_event":{"state":"derived","value":"ci"}`),
		"patch made derived":   sub(`"at_authorship":{"state":"unknown"}`, `"at_authorship":{"state":"derived","value":{"present":false}}`),
		"candidate state":      sub(`"commit":{"state":"validated"`, `"commit":{"state":"candidate"`),
		"derived commit":       sub(`"commit":{"state":"validated"`, `"commit":{"state":"derived"`),
		"extension member":     sub(`"version":1}`, `"version":1,"x":1}`),
		"payload extension":    sub(`"unknowns":{`, `"zz":{},"unknowns":{`),
		"gate extension":       sub(`{"kind":"absent"}`, `{"kind":"absent","sha256":""}`),
		"duplicate key":        sub(`"version":1}`, `"version":1,"version":1}`),
		"escaped duplicate":    sub(`"version":1}`, `"version":1,"v\u0065rsion":1}`),
		"patch kind":           sub(`"kind":"manual-recipe-acceptance"`, `"kind":"legacy-patch-adoption"`),
		"wrong source":         sub(`"value":"checkpoint-head"`, `"value":"status-apply-base"`),
		"source digest":        sub(`"6d2a1dda`, `"7d2a1dda`),
		"commit not assertion": sub(`"commit":{"state":"validated","value":"bbbb`, `"commit":{"state":"validated","value":"abbb`),
		"proof index":          sub(`"index":{"state":"derived","value":2}`, `"index":{"state":"derived","value":3}`),
		"execution":            sub(`"value":"compatible"},"gate":{"state":"validated","value":{"kind":"absent"}}`, `"value":"partial"},"gate":{"state":"validated","value":{"kind":"absent"}}`),
		"method":               sub(`ordered-ops/v1`, `ordered-ops/v2`),
		"present false+hash":   sub(`"prior_provenance":{"state":"validated","value":{"present":false}}`, `"prior_provenance":{"state":"validated","value":{"present":false,"sha256":"aa"}}`),
		"invalid UTF-8":        sub(`"demo-feature","kind"`, "\"demo-feature\xff\",\"kind\""),
		"unpaired surrogate":   sub(`"demo-feature","kind"`, `"demo-feature\ud800","kind"`),
		"trailing JSON":        golden + "{}\n",
	}
	for name, file := range cases {
		t.Run(name, func(t *testing.T) {
			_, _, err := DecodeReceipt([]byte(file))
			wantCode(t, err, CodeBindingMalformed)
		})
	}
	_, _, err := DecodeReceipt(bytes.Repeat([]byte(" "), MaxReceiptFileBytes+1))
	wantCode(t, err, CodeLimitExceeded)
}

// asLegacyFile re-spells an encoded manual receipt as a legacy adoption
// textually, recomputing the source digest and the receipt ID, so the
// decoder (not Encode) is what must enforce A7.1's kind invariant.
func asLegacyFile(t *testing.T, r Receipt) []byte {
	t.Helper()
	id, file, err := r.Encode()
	if err != nil {
		t.Fatal(err)
	}
	manualDigest, err := BaseSourceDigest(BaseSourceCheckpointHead, r.Feature, r.Base)
	if err != nil {
		t.Fatal(err)
	}
	legacyDigest, err := BaseSourceDigest(BaseSourceStatusApplyBase, r.Feature, r.Base)
	if err != nil {
		t.Fatal(err)
	}
	s := strings.TrimSuffix(string(file), "\n")
	for _, sub := range [][2]string{
		{`"kind":"manual-recipe-acceptance"`, `"kind":"legacy-recipe-adoption"`},
		{`"value":"checkpoint-head"`, `"value":"status-apply-base"`},
		{manualDigest, legacyDigest},
		{`"receipt_id":"` + id + `",`, ""},
	} {
		if strings.Count(s, sub[0]) != 1 {
			t.Fatalf("fixture has %d of %q", strings.Count(s, sub[0]), sub[0])
		}
		s = strings.Replace(s, sub[0], sub[1], 1)
	}
	newID := ReceiptID([]byte(s))
	s = strings.Replace(s, `,"validation_version":`, `,"receipt_id":"`+newID+`","validation_version":`, 1)
	return []byte(s + "\n")
}

func TestDecodeReceiptLegacyNeedsLiteralGate(t *testing.T) {
	gated := goldenReceipt()
	gated.Proof = []GateResult{{Kind: GateUngated}, {Kind: GateAbsent}}
	got, _, err := DecodeReceipt(asLegacyFile(t, gated))
	if err != nil || got.Kind != KindLegacyRecipeAdoption {
		t.Fatalf("control: the textual re-spelling must decode: %v", err)
	}
	ungated := goldenReceipt()
	ungated.Proof = []GateResult{{Kind: GateUngated}, {Kind: GateNotWriteFile}}
	_, _, err = DecodeReceipt(asLegacyFile(t, ungated))
	wantCode(t, err, CodeBindingMalformed)
}

func TestCompareSlot(t *testing.T) {
	_, golden, err := goldenReceipt().Encode()
	if err != nil {
		t.Fatal(err)
	}
	if err := CompareSlot(golden, golden); err != nil {
		t.Fatalf("same bytes: %v", err)
	}
	other := goldenReceipt()
	other.Recipe.Length = 124
	_, otherFile, _ := other.Encode()
	wantCode(t, CompareSlot(otherFile, golden), CodeBindingConflict)

	// Same claimed ID, different bytes: conflict, never a no-op.
	sameID := bytes.Replace(golden, []byte(`"kind":"manual`), []byte(`"kind": "manual`), 1)
	wantCode(t, CompareSlot(sameID, golden), CodeBindingConflict)
	wantCode(t, CompareSlot([]byte("not json\n"), golden), CodeBindingMalformed)
	wantCode(t, CompareSlot(golden, []byte("not json\n")), CodeBindingMalformed)

	// F4: identical invalid images never compare equal.
	tampered := bytes.Replace(golden, []byte(goldenReceiptID), []byte(goldenReceiptID[:len(goldenReceiptID)-1]+"0"), 1)
	for name, img := range map[string][]byte{"empty object": []byte("{}\n"), "empty": {}, "nil": nil, "wrong ID": tampered, "no LF": bytes.TrimSuffix(golden, []byte("\n"))} {
		t.Run(name, func(t *testing.T) {
			wantCode(t, CompareSlot(img, img), CodeBindingMalformed)
		})
	}
	big := append(bytes.Repeat([]byte(" "), MaxReceiptFileBytes), '\n')
	wantCode(t, CompareSlot(big, big), CodeLimitExceeded)
	wantCode(t, CompareSlot(big, golden), CodeLimitExceeded)
	wantCode(t, CompareSlot(golden, big), CodeLimitExceeded)
	wantCode(t, CompareSlot(tampered, golden), CodeBindingMalformed)
}

func TestCompareSlotSameIDBeyondTreeCap(t *testing.T) {
	id, proposal, err := goldenReceipt().Encode()
	if err != nil {
		t.Fatal(err)
	}
	padding := `"padding":[` + strings.Repeat("0,", MaxStrictJSONValues) + `0]`
	for _, tc := range []struct {
		rest string
		want Code
	}{
		{`"receipt_id":"` + id + `"`, CodeBindingConflict},
		{`"receipt\u005fid":"` + id + `"`, CodeBindingConflict},
		{`"nested":{"receipt_id":"` + id + `"}`, CodeBindingMalformed},
		{`"receipt_id":"` + id + `","receipt\u005fid":false`, CodeBindingMalformed},
		{`"receipt_id":"` + id + `","nested":{"a":1,"\u0061":2}`, CodeBindingMalformed},
		{`"receipt_id":"` + id + `"} {`, CodeBindingMalformed},
	} {
		image := []byte(`{` + padding + `,` + tc.rest + `}`)
		wantExit(t, CompareSlot(image, proposal), tc.want, ExitPolicy)
	}
}

func TestCanonicalStringEscapingMatchesEncodingJSON(t *testing.T) {
	var samples []string
	for r := rune(0); r < 0x80; r++ {
		samples = append(samples, string(r))
	}
	samples = append(samples, "\u2028", "\u2029", "\u00e9", "\u212a", "\U0001F600", "\ufeff", "<script>&amp;</script>",
		"a\"b\\c/d", "\x7f", "\u0085", "\ufffd")
	for _, s := range samples {
		want, err := json.Marshal(s)
		if err != nil {
			t.Fatal(err)
		}
		got, err := Canonical(Str(s))
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(got, want) {
			t.Fatalf("%q: got %s want %s", s, got, want)
		}
		back, err := ParseStrict(got)
		if err != nil || back.String != s {
			t.Fatalf("%q does not round trip: %v", s, err)
		}
	}
	// Spot-check the pinned A3 table literally.
	got, _ := Canonical(Str("\b\f\n\r\t\x00\x1f<>&\u2028\u2029\"\\/é"))
	if want := `"\b\f\n\r\t\u0000\u001f\u003c\u003e\u0026\u2028\u2029\"\\/é"`; string(got) != want {
		t.Fatalf("got %s", got)
	}
}

func TestCanonicalValueRules(t *testing.T) {
	v, err := ParseStrict([]byte(` {"b":[3,1],"a":{"y":true,"x":null},"\u00e9":"\ud83d\ude00"} `))
	if err != nil {
		t.Fatal(err)
	}
	got, err := Canonical(v)
	if err != nil {
		t.Fatal(err)
	}
	// Keys sorted by UTF-8 bytes; arrays keep order; surrogate pairs become UTF-8.
	if want := `{"a":{"x":null,"y":true},"b":[3,1],"é":"😀"}`; string(got) != want {
		t.Fatalf("got %s", got)
	}
	for _, bad := range []string{`"\ud800"`, `"\udc00"`, `"\ud800\u0041"`, "\"\xc3\"", `{"a":1,"a":2}`, `{"a":1,"\u0061":2}`, `[1] [2]`, `01`, `1.5`, `-1`, `1e3`, `tru`, `"a`, `{"a" 1}`, strings.Repeat("[", 40) + strings.Repeat("]", 40)} {
		if v, err := ParseStrict([]byte(bad)); err == nil {
			if _, err := Canonical(v); err == nil {
				t.Fatalf("%q accepted", bad)
			}
		}
	}
	if _, err := Canonical(Obj(M("a", Uint(1)), M("a", Uint(2)))); err == nil {
		t.Fatal("duplicate keys must not encode")
	}
	if _, err := Canonical(Str("\xff")); err == nil {
		t.Fatal("invalid UTF-8 must not encode")
	}
	if !utf8.ValidString(string(got)) {
		t.Fatal("canonical output must be UTF-8")
	}
}

func TestPlanToken(t *testing.T) {
	plan := Obj(M("ops", Arr(Uint(1), Uint(2))), M("feature", Str("demo-feature")), M("action", Str("assess")))
	digest, err := PlanDigest(plan)
	if err != nil {
		t.Fatal(err)
	}
	// SHA-256 of "tpatch.recipe-plan/v1\x00" + canonical plan, computed independently.
	if digest != "617ebf12b481b9eecf024c874387dbb192bab993de3d7455d2239bbf87ea8b63" {
		t.Fatalf("digest %s", digest)
	}
	tok, err := NewPlanToken(plan, goldenReceiptID)
	if err != nil {
		t.Fatal(err)
	}
	s := tok.String()
	if s != "rp_"+digest+"."+goldenReceiptID {
		t.Fatalf("token %s", s)
	}
	back, err := ParsePlanToken(s)
	if err != nil || back != tok {
		t.Fatalf("parse: %v", err)
	}
	for _, bad := range []string{
		"", s + "\n", " " + s, strings.ToUpper(s), strings.Replace(s, ".", "", 1), strings.Replace(s, ".", "-", 1),
		"rp_" + digest, "pg_" + s[3:], s[:len(s)-1], s + "0", strings.Replace(s, ".ir_", ".pg_", 1),
		"rp_" + digest[:63] + "g." + goldenReceiptID,
	} {
		_, err := ParsePlanToken(bad)
		if r := wantCode(t, err, CodeUsage); r.Exit != ExitIO {
			t.Fatalf("%q exit %d", bad, r.Exit)
		}
	}
	if _, err := NewPlanToken(plan, "ir_short"); err == nil {
		t.Fatal("malformed receipt ID must not form a token")
	}
}
