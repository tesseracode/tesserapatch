package recipereceipt

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"strconv"
	"strings"
	"testing"
)

const (
	subjectEntry1 = `{
      "generation": 1,
      "generation_id": "g1",
      "kind": "initial",
      "dependencies": [],
      "refs": null
    }`
	subjectEntry2 = `{
      "generation": 2,
      "generation_id": "g2",
      "kind": "refresh",
      "upper": {"kind": "commit", "ref": "", "commit": "abc"},
      "dependencies": [{"slug": "parent-a", "kind": "hard"}],
      "refs": null
    }`
)

func subjectManifest(entries ...string) string {
	return "{\n  \"version\": 1,\n  \"feature\": \"child\",\n  \"current_generation\": " +
		strconv.Itoa(len(entries)) + ",\n  \"generations\": [\n    " + strings.Join(entries, ",\n    ") + "\n  ]\n}\n"
}

func TestReadSubjectSelectsExactCurrentSpan(t *testing.T) {
	data := []byte(subjectManifest(subjectEntry1, subjectEntry2))
	s, err := ReadSubject(data)
	if err != nil {
		t.Fatal(err)
	}
	if string(s.Entry) != subjectEntry2 {
		t.Fatalf("entry span %q", s.Entry)
	}
	if s.Index != 1 || s.Generation != 2 {
		t.Fatalf("index %d generation %d", s.Index, s.Generation)
	}
	sum := sha256.Sum256(data)
	if s.Manifest.SHA256 != hex.EncodeToString(sum[:]) || s.Manifest.Length != uint64(len(data)) {
		t.Fatalf("manifest digest %+v", s.Manifest)
	}
	esum := sha256.Sum256([]byte(subjectEntry2))
	if s.EntryRaw.SHA256 != hex.EncodeToString(esum[:]) || s.EntryRaw.Length != uint64(len(subjectEntry2)) {
		t.Fatalf("entry digest %+v", s.EntryRaw)
	}
	// The span is a subslice of the input: no reserialization.
	if i := bytes.Index(data, s.Entry); i < 0 || &data[i] != &s.Entry[0] {
		t.Fatal("entry is not the input span")
	}
}

func TestReadSubjectWhitespaceVariants(t *testing.T) {
	compact := `{"version":1,"current_generation":1,"generations":[{"generation":1,"kind":"initial"}]}`
	spaced := " \t\r\n{ \"generations\" :\r\n[ \t{ \"generation\" : 1 , \"kind\" : \"initial\" }\n ] ,\"version\":1, \"current_generation\" :1 }\n\n"
	for name, in := range map[string]string{"compact": compact, "spaced": spaced} {
		t.Run(name, func(t *testing.T) {
			s, err := ReadSubject([]byte(in))
			if err != nil {
				t.Fatal(err)
			}
			want := in[strings.Index(in, "[")+1 : strings.LastIndex(in, "]")]
			want = strings.Trim(want, " \t\r\n")
			if string(s.Entry) != want || s.Generation != 1 || s.Index != 0 {
				t.Fatalf("entry %q generation %d", s.Entry, s.Generation)
			}
		})
	}
}

func TestReadSubjectRefuses(t *testing.T) {
	base := subjectManifest(subjectEntry1, subjectEntry2)
	sub := func(old, new string) string {
		if !strings.Contains(base, old) {
			t.Fatalf("fixture lacks %q", old)
		}
		return strings.Replace(base, old, new, 1)
	}
	cases := []struct {
		name, in string
		code     Code
	}{
		{"empty generations", subjectManifest(), CodeSubjectAbsent},
		{"empty null selector", `{"current_generation":null,"generations":[]}`, CodeSubjectAmbiguous},
		{"empty negative zero", `{"current_generation":-0,"generations":[]}`, CodeSubjectAmbiguous},
		{"empty nonzero selector", `{"current_generation":1,"generations":[]}`, CodeSubjectAmbiguous},
		{"top-level duplicate", sub(`"version": 1,`, `"version": 1, "version": 1,`), CodeSubjectAmbiguous},
		{"top-level duplicate generations", sub(`"feature": "child",`, `"feature": "child", "generations": [],`), CodeSubjectAmbiguous},
		{"nested duplicate in older entry", sub(`"generation_id": "g1",`, `"generation_id": "g1", "generation_id": "g1",`), CodeSubjectAmbiguous},
		{"nested duplicate in current entry", sub(`"generation_id": "g2",`, `"generation_id": "g2", "generation_id": "g3",`), CodeSubjectAmbiguous},
		{"deep duplicate", sub(`"kind": "hard"`, `"kind": "hard", "kind": "soft"`), CodeSubjectAmbiguous},
		{"escaped duplicate", sub(`"generation_id": "g2",`, `"generation_id": "g2", "generation\u005fid": "g3",`), CodeSubjectAmbiguous},
		{"uppercase key", sub(`"generation_id": "g2",`, `"Generation_ID": "g2",`), CodeSubjectAmbiguous},
		{"case-folded generation", sub(`"generation": 2,`, `"Generation": 2,`), CodeSubjectAmbiguous},
		{"trailing data", base + "{}", CodeSubjectAmbiguous},
		{"trailing comma", sub("\n  ]\n}", "\n  ],\n}"), CodeSubjectAmbiguous},
		{"invalid utf-8", sub(`"g2"`, "\"g\xff\""), CodeSubjectAmbiguous},
		{"current lags", sub(`"current_generation": 2`, `"current_generation": 1`), CodeSubjectAmbiguous},
		{"current ahead", sub(`"current_generation": 2`, `"current_generation": 3`), CodeSubjectAmbiguous},
		{"current spelled 2.0", sub(`"current_generation": 2`, `"current_generation": 2.0`), CodeSubjectAmbiguous},
		{"current string", sub(`"current_generation": 2`, `"current_generation": "2"`), CodeSubjectAmbiguous},
		{"last entry renumbered", sub(`"generation": 2,`, `"generation": 1,`), CodeSubjectAmbiguous},
		{"last entry generation missing", sub(`"generation": 2,`, ``), CodeSubjectAmbiguous},
		{"last entry not an object", subjectManifest(subjectEntry1, `[2]`), CodeSubjectAmbiguous},
		{"generations not an array", `{"current_generation":1,"generations":{"generation":1}}`, CodeSubjectAmbiguous},
		{"generations null", `{"current_generation":1,"generations":null}`, CodeSubjectAmbiguous},
		{"top-level array", "[" + base + "]", CodeSubjectAmbiguous},
		{"missing current_generation", sub(`"current_generation": 2,`, ``), CodeSubjectAmbiguous},
		{"missing generations", `{"version":1,"current_generation":1}`, CodeSubjectAmbiguous},
		{"not json", `not json`, CodeSubjectAmbiguous},
		{"empty", ``, CodeSubjectAmbiguous},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := ReadSubject([]byte(tc.in))
			wantCode(t, err, tc.code)
		})
	}
}

// An escape-spelled key decodes to the native field it names, so it is
// not ambiguous; the raw entry digest still differs from the plain one.
func TestReadSubjectEscapedKeyIsDecoded(t *testing.T) {
	plain, err := ReadSubject([]byte(subjectManifest(subjectEntry1, subjectEntry2)))
	if err != nil {
		t.Fatal(err)
	}
	escaped := strings.Replace(subjectEntry2, `"generation": 2,`, `"generatio\u006e": 2,`, 1)
	s, err := ReadSubject([]byte(subjectManifest(subjectEntry1, escaped)))
	if err != nil {
		t.Fatal(err)
	}
	if s.Generation != 2 || string(s.Entry) != escaped || s.EntryRaw == plain.EntryRaw {
		t.Fatalf("escaped subject %+v", s)
	}
}

func TestReadSubjectLimits(t *testing.T) {
	big := make([]byte, MaxFileBytes+1)
	_, err := ReadSubject(big)
	wantCode(t, err, CodeLimitExceeded)

	flood := `{"current_generation":1,"x":[` + strings.Repeat("0,", MaxSubjectJSONValues) + `0],"generations":[{"generation":1}]}`
	_, err = ReadSubject([]byte(flood))
	wantCode(t, err, CodeLimitExceeded)
}
