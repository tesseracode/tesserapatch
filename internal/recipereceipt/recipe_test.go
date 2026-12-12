package recipereceipt

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"testing"
)

func wantCode(t *testing.T, err error, code Code) *Refusal {
	t.Helper()
	if err == nil {
		t.Fatalf("want %s, got success", code)
	}
	r, ok := AsRefusal(err)
	if !ok {
		t.Fatalf("want *Refusal %s, got %T %v", code, err, err)
	}
	if r.Code != code {
		t.Fatalf("want %s, got %s (%v)", code, r.Code, err)
	}
	return r
}

// op renders one operation the way the released serializer does:
// content, search and replace always present; extra keys appended raw.
func op(typ, path, content, search, replace string, extra ...string) string {
	s := fmt.Sprintf(`{"type":%s,"path":%s,"content":%s,"search":%s,"replace":%s`, js(typ), js(path), js(content), js(search), js(replace))
	for _, e := range extra {
		s += "," + e
	}
	return s + "}"
}

func recipeJSON(feature string, ops ...string) string {
	return fmt.Sprintf(`{"feature":%s,"operations":[%s]}`, js(feature), strings.Join(ops, ","))
}

func js(s string) string {
	b, err := json.Marshal(s)
	if err != nil {
		panic(err)
	}
	return string(b)
}

func decodeOK(t *testing.T, raw string) *Recipe {
	t.Helper()
	r, err := DecodeRecipe([]byte(raw))
	if err != nil {
		t.Fatalf("DecodeRecipe: %v\n%s", err, raw)
	}
	return r
}

func TestDecodeRecipeAcceptsReleasedSerializerOutput(t *testing.T) {
	gate := "sha256:" + strings.Repeat("ab", 32)
	type releasedOp struct {
		Type         string  `json:"type"`
		Path         string  `json:"path"`
		Content      string  `json:"content"`
		Search       string  `json:"search"`
		Replace      string  `json:"replace"`
		CreatedBy    string  `json:"created_by,omitempty"`
		PreimageHash *string `json:"preimage_hash,omitempty"`
	}
	empty := ""
	raw, err := json.MarshalIndent(struct {
		Feature    string       `json:"feature"`
		Operations []releasedOp `json:"operations"`
	}{"demo", []releasedOp{
		{Type: OpWriteFile, Path: "a.txt", Content: "x\n"},
		{Type: OpWriteFile, Path: "b.txt", Content: "", PreimageHash: &empty},
		{Type: OpWriteFile, Path: "c.txt", Content: "<&>", PreimageHash: &gate},
		{Type: OpAppendFile, Path: "a.txt", Content: "y", CreatedBy: "parent"},
		{Type: OpReplaceInFile, Path: "a.txt", Search: "x", Replace: ""},
		{Type: OpEnsureDirectory, Path: "dir/sub"},
	}}, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	raw = append(raw, '\n')
	r := decodeOK(t, string(raw))
	if r.Feature != "demo" || len(r.Operations) != 6 || r.Length != len(raw) || len(r.SHA256) != 64 {
		t.Fatalf("decoded %+v", r)
	}
	ops := r.Operations
	if ops[0].PreimageHash != nil || ops[1].PreimageHash == nil || *ops[1].PreimageHash != "" || *ops[2].PreimageHash != gate {
		t.Fatal("gate omission, empty and value must stay distinct")
	}
	if ops[2].Content != "<&>" || ops[3].CreatedBy != "parent" || !ops[4].HasReplace || ops[4].Replace != "" {
		t.Fatalf("fields lost: %+v", ops)
	}
	for i, want := range []string{OpWriteFile, OpWriteFile, OpWriteFile, OpAppendFile, OpReplaceInFile, OpEnsureDirectory} {
		if ops[i].Type != want {
			t.Fatalf("op %d order lost: %s", i+1, ops[i].Type)
		}
	}
	pre := Prerequisites{EffectiveDAG: true, DependsOn: []Dependency{{"parent", "hard"}}}
	if _, err := r.ValidateOperations(pre); err != nil {
		t.Fatalf("ValidateOperations: %v", err)
	}
}

func TestDecodeRecipeRejectsRow3a(t *testing.T) {
	w := op(OpWriteFile, "a.txt", "x", "", "")
	cases := map[string]string{
		"empty":                 ``,
		"array root":            `[]`,
		"trailing JSON":         recipeJSON("demo", w) + `{}`,
		"trailing garbage":      recipeJSON("demo", w) + ` x`,
		"top escape duplicate":  `{"feature":"demo","f\u0065ature":"demo","operations":[` + w + `]}`,
		"op escape duplicate":   recipeJSON("demo", `{"type":"write-file","typ\u0065":"write-file","path":"a","content":""}`),
		"plain duplicate":       recipeJSON("demo", `{"type":"write-file","path":"a","path":"a","content":""}`),
		"case-folded top key":   `{"Feature":"demo","operations":[` + w + `]}`,
		"case-folded op key":    recipeJSON("demo", `{"Type":"write-file","path":"a","content":""}`),
		"unknown top key":       `{"feature":"demo","operations":[` + w + `],"version":1}`,
		"unknown op key":        recipeJSON("demo", op(OpWriteFile, "a", "", "", "", `"mode":"0644"`)),
		"null feature":          `{"feature":null,"operations":[` + w + `]}`,
		"null gate":             recipeJSON("demo", op(OpWriteFile, "a", "", "", "", `"preimage_hash":null`)),
		"null content":          recipeJSON("demo", `{"type":"write-file","path":"a","content":null}`),
		"number content":        recipeJSON("demo", `{"type":"write-file","path":"a","content":1}`),
		"missing feature":       `{"operations":[` + w + `]}`,
		"empty feature":         recipeJSON("", w),
		"missing operations":    `{"feature":"demo"}`,
		"empty operations":      recipeJSON("demo"),
		"operations object":     `{"feature":"demo","operations":{}}`,
		"op not object":         recipeJSON("demo", `"write-file"`),
		"invalid UTF-8":         "{\"feature\":\"demo\",\"operations\":[{\"type\":\"write-file\",\"path\":\"a\",\"content\":\"\xff\"}]}",
		"unpaired surrogate":    recipeJSON("demo", `{"type":"write-file","path":"a","content":"\ud800"}`),
		"lone low surrogate":    recipeJSON("demo", `{"type":"write-file","path":"a","content":"x\udc00"}`),
		"raw control in string": "{\"feature\":\"demo\",\"operations\":[{\"type\":\"write-file\",\"path\":\"a\",\"content\":\"\x01\"}]}",
		"bad escape":            recipeJSON("demo", `{"type":"write-file","path":"a","content":"\x"}`),
		"leading BOM":           "\ufeff" + recipeJSON("demo", w),
	}
	for name, raw := range cases {
		t.Run(name, func(t *testing.T) {
			_, err := DecodeRecipe([]byte(raw))
			r := wantCode(t, err, CodeRecipeInvalid)
			if r.Exit != ExitPolicy {
				t.Fatalf("exit %d", r.Exit)
			}
		})
	}
}

func TestDecodeRecipeCaps(t *testing.T) {
	w := op(OpEnsureDirectory, "d", "", "", "")
	many := func(n int) string { return recipeJSON("demo", strings.TrimSuffix(strings.Repeat(w+",", n), ",")) }
	if r := decodeOK(t, many(MaxOperations)); len(r.Operations) != MaxOperations {
		t.Fatal("cap must be accepted")
	}
	_, err := DecodeRecipe([]byte(many(MaxOperations + 1)))
	wantCode(t, err, CodeLimitExceeded)
	// F8: the cap is enforced while tokenizing, at item MaxOperations+1,
	// before that item (here not even JSON) is parsed.
	_, err = DecodeRecipe([]byte(strings.TrimSuffix(many(MaxOperations), "]}") + ",garbage]}"))
	wantCode(t, err, CodeLimitExceeded)
	_, err = DecodeRecipe([]byte(strings.Replace(many(MaxOperations+10), "[", "[garbage,", 1)))
	wantCode(t, err, CodeRecipeInvalid)

	prefix := `{"feature":"demo","operations":[{"type":"write-file","path":"a","content":"`
	suffix := `"}]}`
	exact := prefix + strings.Repeat("x", MaxRecipeBytes-len(prefix)-len(suffix)) + suffix
	if len(exact) != MaxRecipeBytes {
		t.Fatal("bad fixture")
	}
	decodeOK(t, exact)
	_, err = DecodeRecipe([]byte(exact + " "))
	wantCode(t, err, CodeLimitExceeded)
}

func TestCheckOwnerIsSeparateFromDecode(t *testing.T) {
	w := op(OpWriteFile, "a", "", "", "")
	for _, c := range []struct {
		feature, slug string
		code          Code
	}{
		{"demo", "demo", ""},
		{"demo", "other", CodeOwnerMismatch},
		{"Demo", "demo", CodeOwnerMismatch},
		{" demo", "demo", CodeOwnerMismatch},
		{"demo", "Demo", CodeSlugInvalid},
		{"demo", "", CodeSlugInvalid},
	} {
		r := decodeOK(t, recipeJSON(c.feature, w))
		err := r.CheckOwner(c.slug)
		if c.code == "" {
			if err != nil {
				t.Fatalf("%q/%q: %v", c.feature, c.slug, err)
			}
			continue
		}
		wantCode(t, err, c.code)
	}
}

func TestValidateOperationsRow4(t *testing.T) {
	gate := `"preimage_hash":"sha256:` + strings.Repeat("0", 64) + `"`
	pre := Prerequisites{EffectiveDAG: true, DependsOn: []Dependency{{"parent", "hard"}, {"dup", "soft"}, {"dup", "hard"}, {"odd", "maybe"}}}
	cases := []struct {
		name string
		ops  []string
		code Code
		op   int
	}{
		{"write with search", []string{op(OpWriteFile, "a", "x", "s", "")}, CodeOperationInvalid, 1},
		{"write with replace", []string{op(OpWriteFile, "a", "x", "", "r")}, CodeOperationInvalid, 1},
		{"write without content", []string{`{"type":"write-file","path":"a"}`}, CodeOperationInvalid, 1},
		{"append without content", []string{`{"type":"append-file","path":"a"}`}, CodeOperationInvalid, 1},
		{"append with search", []string{op(OpAppendFile, "a", "x", "s", "")}, CodeOperationInvalid, 1},
		{"replace with content", []string{op(OpReplaceInFile, "a", "c", "s", "r")}, CodeOperationInvalid, 1},
		{"replace empty search", []string{op(OpReplaceInFile, "a", "", "", "r")}, CodeOperationInvalid, 1},
		{"replace missing replace", []string{`{"type":"replace-in-file","path":"a","search":"s"}`}, CodeOperationInvalid, 1},
		{"ensure with content", []string{op(OpEnsureDirectory, "d", "x", "", "")}, CodeOperationInvalid, 1},
		{"ensure with replace", []string{op(OpEnsureDirectory, "d", "", "", "r")}, CodeOperationInvalid, 1},
		{"unknown type", []string{op(OpWriteFile, "a", "", "", ""), op("delete-file", "a", "", "", "")}, CodeOperationInvalid, 2},
		{"case-folded type", []string{op("Write-File", "a", "", "", "")}, CodeOperationInvalid, 1},
		{"missing type", []string{`{"path":"a","content":""}`}, CodeOperationInvalid, 1},
		{"missing path", []string{`{"type":"write-file","content":""}`}, CodeOperationInvalid, 1},
		{"created_by on write", []string{op(OpWriteFile, "a", "", "", "", `"created_by":"parent"`)}, CodeOperationInvalid, 1},
		{"created_by on ensure", []string{op(OpEnsureDirectory, "d", "", "", "", `"created_by":"parent"`)}, CodeOperationInvalid, 1},
		{"explicit empty created_by", []string{op(OpAppendFile, "a", "x", "", "", `"created_by":""`)}, CodeOperationInvalid, 1},
		{"gate on append", []string{op(OpAppendFile, "a", "x", "", "", `"preimage_hash":""`)}, CodeGateMalformed, 1},
		{"gate on replace", []string{op(OpReplaceInFile, "a", "", "s", "r", gate)}, CodeGateMalformed, 1},
		{"gate on ensure", []string{op(OpEnsureDirectory, "d", "", "", "", gate)}, CodeGateMalformed, 1},
		{"uppercase gate", []string{op(OpWriteFile, "a", "", "", "", `"preimage_hash":"sha256:`+strings.Repeat("A", 64)+`"`)}, CodeGateMalformed, 1},
		{"short gate", []string{op(OpWriteFile, "a", "", "", "", `"preimage_hash":"sha256:abc"`)}, CodeGateMalformed, 1},
		{"bare hex gate", []string{op(OpWriteFile, "a", "", "", "", `"preimage_hash":"`+strings.Repeat("0", 64)+`"`)}, CodeGateMalformed, 1},
		{"padded gate", []string{op(OpWriteFile, "a", "", "", "", `"preimage_hash":" sha256:`+strings.Repeat("0", 64)+`"`)}, CodeGateMalformed, 1},
		{"undeclared parent", []string{op(OpAppendFile, "a", "x", "", "", `"created_by":"stranger"`)}, CodePrerequisiteInvalid, 1},
		{"non-canonical parent", []string{op(OpAppendFile, "a", "x", "", "", `"created_by":"Parent"`)}, CodePrerequisiteInvalid, 1},
		{"padded parent", []string{op(OpAppendFile, "a", "x", "", "", `"created_by":" parent"`)}, CodePrerequisiteInvalid, 1},
		{"self parent", []string{op(OpAppendFile, "a", "x", "", "", `"created_by":"demo"`)}, CodePrerequisiteInvalid, 1},
		{"duplicate declaration", []string{op(OpReplaceInFile, "a", "", "s", "r", `"created_by":"dup"`)}, CodePrerequisiteInvalid, 1},
		{"unknown edge kind", []string{op(OpReplaceInFile, "a", "", "s", "r", `"created_by":"odd"`)}, CodePrerequisiteInvalid, 1},
		// Condition-major: a later path-unsafe op outranks an earlier bad gate.
		{"path before gate", []string{op(OpAppendFile, "a", "x", "", "", `"preimage_hash":""`), op(OpWriteFile, "../b", "", "", "")}, CodePathUnsafe, 2},
		{"form before path", []string{op(OpWriteFile, "/abs", "", "", ""), op(OpWriteFile, "b", "x", "s", "")}, CodeOperationInvalid, 2},
		// Within the path condition the lowest failing op wins (F9).
		{"alias before later unsafe path", []string{op(OpWriteFile, "A", "", "", ""), op(OpWriteFile, "a", "", "", ""), op(OpWriteFile, "../b", "", "", "")}, CodePathUnsafe, 2},
		{"role conflict before later short name", []string{op(OpWriteFile, "x", "", "", ""), op(OpWriteFile, "x/y", "", "", ""), op(OpWriteFile, "PROGRA~1", "", "", "")}, CodePathUnsafe, 2},
		{"gate before prerequisite", []string{op(OpAppendFile, "a", "x", "", "", `"created_by":"stranger"`), op(OpWriteFile, "b", "", "", "", `"preimage_hash":"x"`)}, CodeGateMalformed, 2},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			r := decodeOK(t, recipeJSON("demo", c.ops...))
			_, err := r.ValidateOperations(pre)
			if got := wantCode(t, err, c.code); got.Op != c.op {
				t.Fatalf("op %d, want %d: %v", got.Op, c.op, err)
			}
		})
	}
}

func TestPathDomain(t *testing.T) {
	bad := []string{
		"", "/abs", "a/", "a//b", "./a", "a/./b", "..", "../a", "a/../b", `a\b`, "C:x", "a:b",
		"a<b", "a>b", `a"b`, "a|b", "a?b", "a*b", "a\tb", "a\x7f", "caf\u00e9", "a /b", "a./b", "a.",
		".git", ".git/config", ".GIT/x", "x/.Git", ".tpatch/x", "x/.TPATCH",
		"con", "CON.txt", "x/aux.c", "nul", "Com1", "lpt9.log", "conin$", "CONOUT$.x", "GIT~1/x", "PROGRA~1",
		"ABCDEF~1.TXT", "abc~12.c", "x/LONGNA~1.TXT", "a~123456", "AB12F3~1.T_T",
		// N1: Windows keeps '~' in a generated BASE and EXT, and BASE may
		// be empty (the short name of "..abc" is "~1.ABC").
		"~abcde~1", "ab~cde~1", "a~1bcd~1", "abcdef~1.t~t", "~$docu~1.doc", "x/~ABCDE~1",
		"abc~~1", "~~~~~~~1", "~1", "~123456", "~1.abc", "~12.c", "1a2b~1.abc", "~1.~", "a~1.~~~",
		strings.Repeat("a", MaxPathComponentBytes+1), "d/" + strings.Repeat("a", MaxPathComponentBytes+1),
		strings.Repeat(strings.Repeat("a", 255)+"/", 4) + "b", // MaxRelativePathBytes+1
	}
	for _, p := range bad {
		r := decodeOK(t, recipeJSON("demo", op(OpWriteFile, p, "", "", "")))
		_, err := r.ValidateOperations(Prerequisites{})
		wantCode(t, err, CodePathUnsafe)
	}
	good := []string{"a", "a/b.txt", ".github/workflows/x.yml", ".gitignore", "x.git", "console.txt", "com10", "a~b", "dir-1/file_2.go",
		// Tildes that cannot be an 8.3 short name are admitted (F1).
		"release~1-notes.txt", "abc~1-notes.txt", "abcdefg~1", "abcdef~12", "ab~1234567", "a~1.txt.bak", "a~1.long", "a~", "a~x.txt",
		// N1 positive controls: long names whose short names contain '~',
		// and tildes that still cannot be a generated tail.
		"~abcdefgh", "ab~cdefgh", "a~1bcdefg", "abcdefgh.t~t", "~$document.docx", "~", "~~", "~a", "a~1~b",
		"~1234567", "~1.abcd", ".~1", "~1.a.b", "~a~1b", "a~1.t~t.x",
		strings.Repeat("a", MaxPathComponentBytes),
		strings.Repeat(strings.Repeat("a", 255)+"/", 3) + strings.Repeat("a", 254) + "/b", // MaxRelativePathBytes
	}
	if n := len(good[len(good)-1]); n != MaxRelativePathBytes {
		t.Fatalf("fixture is %d bytes", n)
	}
	for _, p := range good {
		r := decodeOK(t, recipeJSON("demo", op(OpWriteFile, p, "", "", "")))
		if _, err := r.ValidateOperations(Prerequisites{}); err != nil {
			t.Fatalf("%q: %v", p, err)
		}
	}
	conflicts := [][]string{
		{op(OpWriteFile, "A.txt", "", "", ""), op(OpWriteFile, "a.txt", "", "", "")},
		{op(OpWriteFile, "Dir/a", "", "", ""), op(OpWriteFile, "dir/b", "", "", "")},
		{op(OpWriteFile, "x", "", "", ""), op(OpWriteFile, "x/y", "", "", "")},
		{op(OpWriteFile, "x/y", "", "", ""), op(OpAppendFile, "x", "z", "", "")},
		{op(OpEnsureDirectory, "d", "", "", ""), op(OpWriteFile, "d", "", "", "")},
		// N1 cross-op: op 2's name is op 1's generated short name.
		{op(OpWriteFile, "~abcdefgh", "first", "", ""), op(OpWriteFile, "~abcde~1", "second", "", "", `"preimage_hash":""`)},
		{op(OpWriteFile, "d/~$document.docx", "", "", ""), op(OpWriteFile, "d/~$DOCU~1.DOC", "", "", "")},
	}
	for i, ops := range conflicts {
		r := decodeOK(t, recipeJSON("demo", ops...))
		_, err := r.ValidateOperations(Prerequisites{})
		if got := wantCode(t, err, CodePathUnsafe); got.Op != 2 {
			t.Fatalf("conflict %d reported op %d", i, got.Op)
		}
	}
	same := decodeOK(t, recipeJSON("demo", op(OpWriteFile, "x/a", "1", "", ""), op(OpAppendFile, "x/a", "2", "", ""), op(OpEnsureDirectory, "x", "", "", "")))
	if _, err := same.ValidateOperations(Prerequisites{}); err != nil {
		t.Fatalf("same literal paths are not aliases: %v", err)
	}
}

func TestPrerequisiteProjection(t *testing.T) {
	plain := decodeOK(t, recipeJSON("demo", op(OpWriteFile, "a", "", "", "")))
	proj, err := plain.ValidateOperations(Prerequisites{EffectiveDAG: true, DependsOn: []Dependency{{"parent", "hard"}}})
	if err != nil {
		t.Fatal(err)
	}
	// SHA-256 of `[false,[]]`, computed independently.
	if got := proj.Digest(); got != "fe4c07f571f9e0563a1d33188d74a78fb10605439069b39b9cd1b622cf6f39b7" {
		t.Fatalf("empty projection digest %s", got)
	}
	r := decodeOK(t, recipeJSON("demo",
		op(OpReplaceInFile, "a", "", "s", "r", `"created_by":"util"`),
		op(OpAppendFile, "a", "x", "", "", `"created_by":"base-lib"`),
		op(OpAppendFile, "b", "y", "", "", `"created_by":"util"`),
	))
	proj, err = r.ValidateOperations(Prerequisites{EffectiveDAG: true, DependsOn: []Dependency{{"zzz-unused", "hard"}, {"util", "soft"}, {"base-lib", "hard"}}})
	if err != nil {
		t.Fatal(err)
	}
	// SHA-256 of `[true,[["base-lib","hard"],["util","soft"]]]`: only
	// consulted names, unique and sorted.
	if got := proj.Digest(); got != "fa7bf77574d037ca0d830c0966f46f10f87ff217f0040aba4330d8e33260c810" {
		t.Fatalf("projection digest %s (%+v)", got, proj)
	}
	off, err := r.ValidateOperations(Prerequisites{EffectiveDAG: false, DependsOn: []Dependency{{"util", "soft"}, {"base-lib", "hard"}}})
	if err != nil {
		t.Fatalf("declarations are validated even with the DAG disabled: %v", err)
	}
	if off.EffectiveDAG || off.Digest() == proj.Digest() {
		t.Fatal("the effective DAG flag must be bound")
	}
}

func TestRefusalError(t *testing.T) {
	inner := errors.New("boom")
	err := error(&Refusal{Code: CodeProofFailed, Exit: ExitPolicy, Op: 3, Field: "search", Detail: "not found", Err: inner})
	if !errors.Is(err, inner) || CodeOf(err) != CodeProofFailed || CodeOf(inner) != "" {
		t.Fatal("unwrap/code")
	}
	for _, s := range []string{"proof-failed", "op 3", "field search", "not found"} {
		if !strings.Contains(err.Error(), s) {
			t.Fatalf("%q missing %q", err.Error(), s)
		}
	}
	wrapped := fmt.Errorf("wrap: %w", err)
	if r, ok := AsRefusal(wrapped); !ok || r.Op != 3 {
		t.Fatal("AsRefusal through wrap")
	}
	if !bytes.Contains([]byte(ioFailure(CodeProofUnsupported, inner, "x").Error()), []byte("boom")) || ioFailure(CodeProofUnsupported, inner, "x").Exit != ExitIO {
		t.Fatal("io failure exit class")
	}
}

// LOW: ValidateRecipe is the single ordered entry point for rows 1, 3a,
// 3b and 4, and it charges the captured bytes to the shared allowance.
func TestValidateRecipe(t *testing.T) {
	raw := []byte(recipeJSON("demo", op(OpWriteFile, "a", "x", "", "")))
	_, err := ValidateRecipe(bytes.Repeat([]byte("x"), MaxRecipeBytes+1), "Bad Slug", Prerequisites{}, nil)
	wantCode(t, err, CodeSlugInvalid) // row 1 before row 3a
	_, err = ValidateRecipe(bytes.Repeat([]byte("x"), MaxRecipeBytes+1), "demo", Prerequisites{}, nil)
	wantCode(t, err, CodeLimitExceeded)
	_, err = ValidateRecipe([]byte(`{"feature":"other","operations":[{"type":"bogus"}]}`), "demo", Prerequisites{}, nil)
	wantCode(t, err, CodeOwnerMismatch) // row 3b before row 4
	_, err = ValidateRecipe([]byte(recipeJSON("demo", op(OpWriteFile, "../a", "", "", ""))), "demo", Prerequisites{}, nil)
	wantCode(t, err, CodePathUnsafe)

	b := NewBudget()
	v, err := ValidateRecipe(raw, "demo", Prerequisites{}, b)
	if err != nil {
		t.Fatal(err)
	}
	if b.Used() != int64(len(raw)) || v.Budget() != b {
		t.Fatalf("recipe bytes charged %d, want %d", b.Used(), len(raw))
	}
	full := NewBudget()
	if err := full.Charge(MaxTotalProofBytes - int64(len(raw)) + 1); err != nil {
		t.Fatal(err)
	}
	_, err = ValidateRecipe(raw, "demo", Prerequisites{}, full)
	wantCode(t, err, CodeLimitExceeded)

	got := v.Recipe()
	got.Operations[0].Path = "changed"
	if v.Recipe().Operations[0].Path != "a" {
		t.Fatal("Recipe must return a copy")
	}
	if _, err := ValidateRecipe(raw, "demo", Prerequisites{}, nil); err != nil {
		t.Fatalf("nil budget allocates one: %v", err)
	}
}
