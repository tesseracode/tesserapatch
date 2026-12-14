package recipereceipt

import (
	"bytes"
	"reflect"
	"strconv"
	"strings"
	"testing"
)

// Golden and R1-6 vectors computed independently of this package
// (Python json.dumps(sort_keys=True, separators=(",", ":"),
// ensure_ascii=False) with <, >, &, U+2028 and U+2029 escaped, then
// hashlib.sha256 over "tpatch.identity-receipt/v1", NUL and the
// envelope without receipt_id).
const (
	goldenCorrectionID   = "ir_a51514947260a592a2ba34d2294fb6f68ea631e3b87aaff23877dfec621292f5"
	goldenCorrectionFile = `{"feature":"child-feature","kind":"same-byte-binding-correction","object_format":"sha1","payload":{"base":{"base_commit":{"state":"derived","value":"6666666666666666666666666666666666666666"},"upper":{"state":"derived","value":{"commit":"7777777777777777777777777777777777777777","kind":"commit","ref":""}}},"bindings":{"depends_on_sha256":{"state":"derived","value":"91977521f28e2ad78e2c15bf02aad8c7b722c13d7022208c5df2fd4e55b051a2"},"inputs_sha256":{"state":"derived","value":"a109393b17193aaaca38153463434f550a5a113bbf256ad00be13820105f86e0"},"old_dependencies":{"state":"derived","value":[{"kind":"hard","parent_generation":2,"parent_patch_sha256":"9999999999999999999999999999999999999999999999999999999999999999","parent_recipe_sha256":"","satisfied_by":"","satisfied_patch_id":"","slug":"parent-a"}]},"old_recipe_sha256":{"state":"derived","value":"8888888888888888888888888888888888888888888888888888888888888888"},"parents":{"state":"validated","value":[{"entry":{"length":1410,"sha256":"b2b2b2b2b2b2b2b2b2b2b2b2b2b2b2b2b2b2b2b2b2b2b2b2b2b2b2b2b2b2b2b2"},"generation":5,"generation_id":"pg_bbbbbbbbbbbb","kind":"hard","landing":{"commit":"b5b5b5b5b5b5b5b5b5b5b5b5b5b5b5b5b5b5b5b5","parent":"b6b6b6b6b6b6b6b6b6b6b6b6b6b6b6b6b6b6b6b6"},"manifest":{"length":1600,"mode":384,"present":true,"sha256":"b1b1b1b1b1b1b1b1b1b1b1b1b1b1b1b1b1b1b1b1b1b1b1b1b1b1b1b1b1b1b1b1"},"patch":{"length":710,"mode":420,"present":true,"sha256":"b3b3b3b3b3b3b3b3b3b3b3b3b3b3b3b3b3b3b3b3b3b3b3b3b3b3b3b3b3b3b3b3"},"receipt":"","recipe":{"length":90,"mode":493,"present":true,"sha256":"b4b4b4b4b4b4b4b4b4b4b4b4b4b4b4b4b4b4b4b4b4b4b4b4b4b4b4b4b4b4b4b4"},"satisfied_by":"","satisfied_patch_id":"","slug":"parent-b"},{"entry":{"length":400,"sha256":"acacacacacacacacacacacacacacacacacacacacacacacacacacacacacacacac"},"generation":3,"generation_id":"pg_aaaaaaaaaaaa","kind":"hard","landing":{"commit":"aeaeaeaeaeaeaeaeaeaeaeaeaeaeaeaeaeaeaeae","parent":"afafafafafafafafafafafafafafafafafafafaf"},"manifest":{"length":1500,"mode":420,"present":true,"sha256":"abababababababababababababababababababababababababababababababab"},"patch":{"length":700,"mode":420,"present":true,"sha256":"adadadadadadadadadadadadadadadadadadadadadadadadadadadadadadadad"},"receipt":"","recipe":{"present":false},"satisfied_by":"","satisfied_patch_id":"","slug":"parent-a"}]},"prerequisite_statements":{"state":"validated","value":[{"length":120,"parent":"parent-b","sha256":"c0c0c0c0c0c0c0c0c0c0c0c0c0c0c0c0c0c0c0c0c0c0c0c0c0c0c0c0c0c0c0c0"},{"length":2000,"parent":"parent-a","sha256":"c1c1c1c1c1c1c1c1c1c1c1c1c1c1c1c1c1c1c1c1c1c1c1c1c1c1c1c1c1c1c1c1"}]},"recipe":{"state":"validated","value":{"length":300,"mode":420,"present":true,"sha256":"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"}}},"patch":{"canonical":{"state":"derived","value":{"length":900,"mode":420,"present":true,"sha256":"3333333333333333333333333333333333333333333333333333333333333333"}},"effects_sha256":{"state":"derived","value":"5555555555555555555555555555555555555555555555555555555555555555"},"patch_id":{"state":"derived","value":{"algorithm":"git-patch-id-stable","value":"4444444444444444444444444444444444444444"}},"subject_equal":{"state":"validated","value":true}},"proof":{"baselines":{"state":"validated","value":{"patch_forward":"e1e1e1e1e1e1e1e1e1e1e1e1e1e1e1e1e1e1e1e1","patch_reverse":"e0e0e0e0e0e0e0e0e0e0e0e0e0e0e0e0e0e0e0e0","recipe_gates":"e1e1e1e1e1e1e1e1e1e1e1e1e1e1e1e1e1e1e1e1","recipe_postimage":"e0e0e0e0e0e0e0e0e0e0e0e0e0e0e0e0e0e0e0e0"}},"blob_set_sha256":{"state":"validated","value":"f0f0f0f0f0f0f0f0f0f0f0f0f0f0f0f0f0f0f0f0f0f0f0f0f0f0f0f0f0f0f0f0"},"checks":{"state":"validated","value":[{"name":"landing-trailers","result":"match"},{"name":"landing-single-parent","result":"pass"},{"name":"landing-patch-id","result":"match"},{"name":"patch-forward-at-parent","result":"applies"},{"name":"patch-reverse-at-landing","result":"applies"},{"name":"recipe-gates-at-parent","result":"hold"},{"name":"recipe-postimage-at-landing","result":"match"}]},"landing":{"state":"validated","value":{"commit":"e0e0e0e0e0e0e0e0e0e0e0e0e0e0e0e0e0e0e0e0","parent":"e1e1e1e1e1e1e1e1e1e1e1e1e1e1e1e1e1e1e1e1","parent_tree":"e2e2e2e2e2e2e2e2e2e2e2e2e2e2e2e2e2e2e2e2","trailers":{"base_commit":"6666666666666666666666666666666666666666","feature":"child-feature","patch_sha256":"3333333333333333333333333333333333333333333333333333333333333333","recipe_sha256":"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"}}},"method":{"state":"derived","value":"same-byte-binding/v1"},"parent_evidence":{"state":"validated","value":[{"blob_set_sha256":"b0b0b0b0b0b0b0b0b0b0b0b0b0b0b0b0b0b0b0b0b0b0b0b0b0b0b0b0b0b0b0b0","commit":"aeaeaeaeaeaeaeaeaeaeaeaeaeaeaeaeaeaeaeae","method":"same-byte-binding/v1","slug":"parent-a"},{"blob_set_sha256":"b7b7b7b7b7b7b7b7b7b7b7b7b7b7b7b7b7b7b7b7b7b7b7b7b7b7b7b7b7b7b7b7","commit":"b5b5b5b5b5b5b5b5b5b5b5b5b5b5b5b5b5b5b5b5","method":"same-byte-binding/v1","slug":"parent-b"}]}},"subject":{"entry":{"state":"derived","value":{"length":512,"sha256":"2222222222222222222222222222222222222222222222222222222222222222"}},"generation":{"state":"derived","value":3},"generation_id":{"state":"derived","value":"pg_0123456789ab"},"generation_id_match":{"state":"derived","value":true},"manifest":{"state":"derived","value":{"length":2048,"mode":420,"present":true,"sha256":"1111111111111111111111111111111111111111111111111111111111111111"}},"recomputed_generation_id":{"state":"derived","value":"pg_0123456789ab"}},"unknowns":{"original_author":{"state":"unknown"},"original_capture_selectors":{"state":"unknown"},"original_capture_time":{"state":"unknown"}}},"receipt_id":"ir_a51514947260a592a2ba34d2294fb6f68ea631e3b87aaff23877dfec621292f5","validation_version":1,"version":1}` + "\n"

	r16CorrectionID = "ir_de1e89110edfaeec7a592b6fde265ba96bb460679a4267e1783edbf673ad7038"
	r16DigestVector = "f592073953d974c15ecc97c6e913d15b13dca0d421ebb26f63f257e8a0570f4d"

	// The binding digests each vector carries, computed by the same
	// independent script (A3 canonical set order for parents, edges and
	// statements).
	goldenDependsOn = "91977521f28e2ad78e2c15bf02aad8c7b722c13d7022208c5df2fd4e55b051a2"
	goldenInputs    = "a109393b17193aaaca38153463434f550a5a113bbf256ad00be13820105f86e0"
	r16DependsOn    = "64838549bc596cd8beec1cead55dee5fb850afc4411918b3061c8fc7322efe71"
	r16Inputs       = "69873083d1ea94d10f3bb4f7b979f96bb44095db9100dce336954f3ae12dea71"
)

var r16CorrectionFile = "{\"feature\":\"child-feature\",\"kind\":\"same-byte-binding-correction\",\"object_format\":\"sha1\",\"payload" +
	"\":{\"base\":{\"base_commit\":{\"state\":\"derived\",\"value\":\"6666666666666666666666666666666666666666\"}," +
	"\"upper\":{\"state\":\"derived\",\"value\":{\"commit\":\"7777777777777777777777777777777777777777\",\"kind\":" +
	"\"range\",\"ref\":\"refs/heads/\\u003cx\\u003e\\u0026y\\u2028\\u2029\\u0001\x7f \xc3\xa9 \xe6\x97\xa5" +
	"\xe6\x9c\xac \\\"q\\\" \\\\ \\t\\n\\r\\b\\f\"}}},\"bindings\":{\"depends_on_sha256\":{\"state\":\"derived\",\"" +
	"value\":\"64838549bc596cd8beec1cead55dee5fb850afc4411918b3061c8fc7322efe71\"},\"inputs_sha256\":{\"state\":\"d" +
	"erived\",\"value\":\"69873083d1ea94d10f3bb4f7b979f96bb44095db9100dce336954f3ae12dea71\"},\"old_dependencies\":" +
	"{\"state\":\"derived\",\"value\":[{\"kind\":\"soft\",\"parent_generation\":2,\"parent_patch_sha256\":\"\",\"pa" +
	"rent_recipe_sha256\":\"\xf0\x9f\x98\x80\",\"satisfied_by\":\"\xc3\xbc\\u0000x\\u003c/script\\u003e\",\"satisfi" +
	"ed_patch_id\":\"zz\",\"slug\":\"parent-a\"}]},\"old_recipe_sha256\":{\"state\":\"derived\",\"value\":\"8888888" +
	"888888888888888888888888888888888888888888888888888888888\"},\"parents\":{\"state\":\"validated\",\"value\":[{" +
	"\"entry\":{\"length\":400,\"sha256\":\"acacacacacacacacacacacacacacacacacacacacacacacacacacacacacacacac\"},\"g" +
	"eneration\":3,\"generation_id\":\"\\u003cb\\u003e\\u0026amp;\\u001f\\u2029\",\"kind\":\"hard\",\"landing\":{\"" +
	"commit\":\"aeaeaeaeaeaeaeaeaeaeaeaeaeaeaeaeaeaeaeae\",\"parent\":\"afafafafafafafafafafafafafafafafafafafaf\"}" +
	",\"manifest\":{\"length\":1500,\"mode\":420,\"present\":true,\"sha256\":\"abababababababababababababababababab" +
	"abababababababababababababab\"},\"patch\":{\"length\":700,\"mode\":420,\"present\":true,\"sha256\":\"adadadada" +
	"dadadadadadadadadadadadadadadadadadadadadadadadadadadad\"},\"receipt\":\"\",\"recipe\":{\"present\":false},\"s" +
	"atisfied_by\":\"\",\"satisfied_patch_id\":\"\",\"slug\":\"parent-a\"}]},\"prerequisite_statements\":{\"state\"" +
	":\"validated\",\"value\":[{\"length\":1,\"parent\":\"parent-a\",\"sha256\":\"c0c0c0c0c0c0c0c0c0c0c0c0c0c0c0c0c" +
	"0c0c0c0c0c0c0c0c0c0c0c0c0c0c0c0\"}]},\"recipe\":{\"state\":\"validated\",\"value\":{\"present\":false}}},\"pat" +
	"ch\":{\"canonical\":{\"state\":\"derived\",\"value\":{\"length\":900,\"mode\":420,\"present\":true,\"sha256\":" +
	"\"3333333333333333333333333333333333333333333333333333333333333333\"}},\"effects_sha256\":{\"state\":\"derived" +
	"\",\"value\":\"5555555555555555555555555555555555555555555555555555555555555555\"},\"patch_id\":{\"state\":\"d" +
	"erived\",\"value\":{\"algorithm\":\"git-patch-id-stable\",\"value\":\"4444444444444444444444444444444444444444" +
	"\"}},\"subject_equal\":{\"state\":\"validated\",\"value\":true}},\"proof\":{\"baselines\":{\"state\":\"validat" +
	"ed\",\"value\":{\"patch_forward\":\"e1e1e1e1e1e1e1e1e1e1e1e1e1e1e1e1e1e1e1e1\",\"patch_reverse\":\"e0e0e0e0e0e" +
	"0e0e0e0e0e0e0e0e0e0e0e0e0e0e0\",\"recipe_gates\":\"\",\"recipe_postimage\":\"\"}},\"blob_set_sha256\":{\"state" +
	"\":\"validated\",\"value\":\"f0f0f0f0f0f0f0f0f0f0f0f0f0f0f0f0f0f0f0f0f0f0f0f0f0f0f0f0f0f0f0f0\"},\"checks\":{" +
	"\"state\":\"validated\",\"value\":[{\"name\":\"landing-trailers\",\"result\":\"match\"},{\"name\":\"landing-si" +
	"ngle-parent\",\"result\":\"pass\"},{\"name\":\"landing-patch-id\",\"result\":\"match\"},{\"name\":\"patch-forw" +
	"ard-at-parent\",\"result\":\"applies\"},{\"name\":\"patch-reverse-at-landing\",\"result\":\"applies\"},{\"name" +
	"\":\"recipe-gates-at-parent\",\"result\":\"not-applicable\"},{\"name\":\"recipe-postimage-at-landing\",\"resul" +
	"t\":\"not-applicable\"}]},\"landing\":{\"state\":\"validated\",\"value\":{\"commit\":\"e0e0e0e0e0e0e0e0e0e0e0e" +
	"0e0e0e0e0e0e0e0e0\",\"parent\":\"e1e1e1e1e1e1e1e1e1e1e1e1e1e1e1e1e1e1e1e1\",\"parent_tree\":\"e2e2e2e2e2e2e2e2" +
	"e2e2e2e2e2e2e2e2e2e2e2e2\",\"trailers\":{\"base_commit\":\"6666666666666666666666666666666666666666\",\"featur" +
	"e\":\"child-feature\",\"patch_sha256\":\"3333333333333333333333333333333333333333333333333333333333333333\",\"" +
	"recipe_sha256\":\"none\"}}},\"method\":{\"state\":\"derived\",\"value\":\"same-byte-binding/v1\"},\"parent_evi" +
	"dence\":{\"state\":\"validated\",\"value\":[{\"blob_set_sha256\":\"b0b0b0b0b0b0b0b0b0b0b0b0b0b0b0b0b0b0b0b0b0b" +
	"0b0b0b0b0b0b0b0b0b0b0\",\"commit\":\"aeaeaeaeaeaeaeaeaeaeaeaeaeaeaeaeaeaeaeae\",\"method\":\"same-byte-binding" +
	"/v1\",\"slug\":\"parent-a\"}]}},\"subject\":{\"entry\":{\"state\":\"derived\",\"value\":{\"length\":512,\"sha2" +
	"56\":\"2222222222222222222222222222222222222222222222222222222222222222\"}},\"generation\":{\"state\":\"derive" +
	"d\",\"value\":3},\"generation_id\":{\"state\":\"derived\",\"value\":\"legacy \\u003cid\\u003e \\u0026 \xc3\xa9" +
	"\"},\"generation_id_match\":{\"state\":\"derived\",\"value\":false},\"manifest\":{\"state\":\"derived\",\"valu" +
	"e\":{\"length\":2048,\"mode\":420,\"present\":true,\"sha256\":\"1111111111111111111111111111111111111111111111" +
	"111111111111111111\"}},\"recomputed_generation_id\":{\"state\":\"derived\",\"value\":\"pg_fedcba987654\"}},\"u" +
	"nknowns\":{\"original_author\":{\"state\":\"unknown\"},\"original_capture_selectors\":{\"state\":\"unknown\"}," +
	"\"original_capture_time\":{\"state\":\"unknown\"}}},\"receipt_id\":\"ir_de1e89110edfaeec7a592b6fde265ba96bb460" +
	"679a4267e1783edbf673ad7038\",\"validation_version\":1,\"version\":1}\x0a"

func rep(s string, n int) string { return strings.Repeat(s, n) }

func passingChecks(recipe bool) []CorrectionCheck {
	results := []string{"match", "pass", "match", "applies", "applies", "not-applicable", "not-applicable"}
	if recipe {
		results[5], results[6] = "hold", "match"
	}
	out := make([]CorrectionCheck, len(results))
	for i, name := range CorrectionCheckNames() {
		out[i] = CorrectionCheck{Name: name, Result: results[i]}
	}
	return out
}

func goldenCorrection() Correction {
	return Correction{
		Feature:                "child-feature",
		ObjectFormat:           "sha1",
		Manifest:               Identity{Present: true, SHA256: rep("11", 32), Length: 2048, Mode: 0o644},
		Entry:                  Digest{SHA256: rep("22", 32), Length: 512},
		Generation:             3,
		GenerationID:           "pg_0123456789ab",
		RecomputedGenerationID: "pg_0123456789ab",
		Patch:                  Identity{Present: true, SHA256: rep("33", 32), Length: 900, Mode: 0o644},
		PatchID:                rep("44", 20),
		EffectsSHA256:          rep("55", 32),
		BaseCommit:             rep("66", 20),
		Upper:                  CorrectionUpper{Kind: "commit", Commit: rep("77", 20)},
		OldRecipeSHA256:        rep("88", 32),
		OldDependencies: []CorrectionDependency{
			{Slug: "parent-a", Kind: "hard", ParentGeneration: 2, ParentPatchSHA256: rep("99", 32)},
		},
		Recipe: Identity{Present: true, SHA256: rep("aa", 32), Length: 300, Mode: 0o644},
		Parents: []CorrectionParent{
			// Canonical set order: parent-b's element sorts first.
			{
				Slug: "parent-b", Kind: "hard", Generation: 5, GenerationID: "pg_bbbbbbbbbbbb",
				Manifest:      Identity{Present: true, SHA256: rep("b1", 32), Length: 1600, Mode: 0o600},
				Entry:         Digest{SHA256: rep("b2", 32), Length: 1410},
				Patch:         Identity{Present: true, SHA256: rep("b3", 32), Length: 710, Mode: 0o644},
				Recipe:        Identity{Present: true, SHA256: rep("b4", 32), Length: 90, Mode: 0o755},
				Landing:       CorrectionLanding{Commit: rep("b5", 20), Parent: rep("b6", 20)},
				BlobSetSHA256: rep("b7", 32),
			},
			{
				Slug: "parent-a", Kind: "hard", Generation: 3, GenerationID: "pg_aaaaaaaaaaaa",
				Manifest:      Identity{Present: true, SHA256: rep("ab", 32), Length: 1500, Mode: 0o644},
				Entry:         Digest{SHA256: rep("ac", 32), Length: 400},
				Patch:         Identity{Present: true, SHA256: rep("ad", 32), Length: 700, Mode: 0o644},
				Landing:       CorrectionLanding{Commit: rep("ae", 20), Parent: rep("af", 20)},
				BlobSetSHA256: rep("b0", 32),
			},
		},
		DependsOnSHA256: goldenDependsOn,
		Statements: []CorrectionStatement{
			{Parent: "parent-b", Digest: Digest{SHA256: rep("c0", 32), Length: 120}},
			{Parent: "parent-a", Digest: Digest{SHA256: rep("c1", 32), Length: 2000}},
		},
		InputsSHA256:      goldenInputs,
		Landing:           CorrectionLanding{Commit: rep("e0", 20), Parent: rep("e1", 20)},
		LandingParentTree: rep("e2", 20),
		Trailers:          CorrectionTrailers{Feature: "child-feature", PatchSHA256: rep("33", 32), RecipeSHA256: rep("aa", 32), BaseCommit: rep("66", 20)},
		BlobSetSHA256:     rep("f0", 32),
		Baselines:         CorrectionBaselines{PatchForward: rep("e1", 20), PatchReverse: rep("e0", 20), RecipeGates: rep("e1", 20), RecipePostimage: rep("e0", 20)},
		Checks:            passingChecks(true),
	}
}

// r16Correction carries HTML, control, DEL, non-ASCII, astral and
// U+2028/U+2029 characters in its free-form strings, no recipe and a
// generation ID mismatch.
func r16Correction() Correction {
	c := goldenCorrection()
	c.GenerationID = "legacy <id> & \u00e9"
	c.RecomputedGenerationID = "pg_fedcba987654"
	c.Upper = CorrectionUpper{Kind: "range", Ref: "refs/heads/<x>&y\u2028\u2029\x01\x7f \u00e9 \u65e5\u672c \"q\" \\ \t\n\r\b\f", Commit: rep("77", 20)}
	c.Recipe = Identity{}
	c.OldDependencies = []CorrectionDependency{{Slug: "parent-a", Kind: "soft", SatisfiedBy: "\u00fc\x00x</script>", SatisfiedPatchID: "zz", ParentGeneration: 2, ParentRecipeSHA256: "\U0001F600"}}
	p := c.Parents[1]
	p.GenerationID = "<b>&amp;\x1f\u2029"
	c.Parents = []CorrectionParent{p}
	c.Statements = []CorrectionStatement{{Parent: "parent-a", Digest: Digest{SHA256: rep("c0", 32), Length: 1}}}
	c.DependsOnSHA256, c.InputsSHA256 = r16DependsOn, r16Inputs
	c.Trailers.RecipeSHA256 = "none"
	c.Baselines.RecipeGates, c.Baselines.RecipePostimage = "", ""
	c.Checks = passingChecks(false)
	return c
}

func encodeT(t *testing.T, c Correction) (string, []byte) {
	t.Helper()
	id, file, err := c.Encode()
	if err != nil {
		t.Fatalf("Encode: %v", err)
	}
	return id, file
}

func TestCorrectionGoldenVector(t *testing.T) {
	for _, tc := range []struct {
		name string
		c    Correction
		id   string
		file string
	}{
		{"golden", goldenCorrection(), goldenCorrectionID, goldenCorrectionFile},
		{"r1-6", r16Correction(), r16CorrectionID, r16CorrectionFile},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if d := withDigests(tc.c); d.DependsOnSHA256 != tc.c.DependsOnSHA256 || d.InputsSHA256 != tc.c.InputsSHA256 {
				t.Fatalf("Go digests %s/%s differ from the independent vector %s/%s", d.DependsOnSHA256, d.InputsSHA256, tc.c.DependsOnSHA256, tc.c.InputsSHA256)
			}
			id, file := encodeT(t, tc.c)
			if string(file) != tc.file {
				t.Fatalf("bytes differ:\n got %q\nwant %q", file, tc.file)
			}
			if id != tc.id {
				t.Fatalf("id %s, want %s", id, tc.id)
			}
			without := strings.Replace(strings.TrimSuffix(tc.file, "\n"), `"receipt_id":"`+tc.id+`",`, "", 1)
			if ReceiptID([]byte(without)) != tc.id {
				t.Fatal("receipt_id is not the hash of the envelope without it")
			}
			got, gotID, err := DecodeCorrection([]byte(tc.file))
			if err != nil {
				t.Fatalf("DecodeCorrection: %v", err)
			}
			if gotID != id || !reflect.DeepEqual(got, tc.c) {
				t.Fatalf("round trip differs:\n got %+v\nwant %+v", got, tc.c)
			}
			if _, _, err := DecodeCorrectionAt("child-feature", 3, []byte(tc.file)); err != nil {
				t.Fatalf("DecodeCorrectionAt: %v", err)
			}
			wantCode(t, second(DecodeCorrectionAt("parent-a", 3, []byte(tc.file))), CodeBindingMalformed)
			wantCode(t, second(DecodeCorrectionAt("child-feature", 2, []byte(tc.file))), CodeBindingMalformed)
			wantCode(t, second(DecodeCorrectionAt("child-feature", 0, []byte(tc.file))), CodeBindingMalformed)
		})
	}
	if g := r16Correction(); g.GenerationIDMatch() {
		t.Fatal("r1-6 vector should record a generation ID mismatch")
	}
}

func second(_ Correction, _ string, err error) error { return err }

// TestCorrectionR16DigestVector pins canonical bytes over non-ASCII keys
// (UTF-8 byte order) and HTML/control/separator escapes.
func TestCorrectionR16DigestVector(t *testing.T) {
	v := Obj(
		M("\u00e9", Str("<&>")),
		M("z", Uint(1)),
		M("a", Arr(Str("\u2028"), BoolValue(true))),
		M("\u65e5\u672c", Str("\x1f")),
		M("A", Obj(M("\u00e9t\u00e9", BoolValue(false)), M("e", Str("\u00e9")))),
	)
	b, err := Canonical(v)
	if err != nil {
		t.Fatal(err)
	}
	if want := `{"A":{"e":"é","été":false},"a":["\u2028",true],"z":1,"é":"\u003c\u0026\u003e","日本":"\u001f"}`; string(b) != want {
		t.Fatalf("canonical %s, want %s", b, want)
	}
	got, err := DigestCanonical("tpatch.r16-vector/v1", v)
	if err != nil || got != r16DigestVector {
		t.Fatalf("digest %s %v, want %s", got, err, r16DigestVector)
	}
}

// TestCorrectionDecodeRejects covers A3's strict decode: every
// alternate spelling of a valid receipt, and every structural defect,
// refuses binding-malformed (or limit-exceeded past the size bound).
func TestCorrectionDecodeRejects(t *testing.T) {
	g := strings.TrimSuffix(goldenCorrectionFile, "\n")
	r := strings.TrimSuffix(r16CorrectionFile, "\n")
	sub := func(s, old, new string) string {
		t.Helper()
		if !strings.Contains(s, old) {
			t.Fatalf("vector lacks %q", old)
		}
		return strings.Replace(s, old, new, 1)
	}
	for name, file := range map[string]string{
		"no LF":                g,
		"two LF":               g + "\n\n",
		"CRLF":                 g + "\r\n",
		"leading space":        " " + g + "\n",
		"trailing JSON":        g + "{}\n",
		"trailing space":       g + " \n",
		"space after colon":    sub(g, `"version":1`, `"version": 1`) + "\n",
		"escaped key":          sub(g, `"version":1`, `"versio\u006e":1`) + "\n",
		"escaped value":        sub(g, `"child-feature"`, `"child\u002dfeature"`) + "\n",
		"escaped slash":        sub(r, `/script`, `\/script`) + "\n",
		"raw html":             sub(r, `\u003cb\u003e`, `<b>`) + "\n",
		"uppercase escape":     sub(r, `\u003cb`, `\u003Cb`) + "\n",
		"raw separator":        sub(r, `\u2029`, "\u2029") + "\n",
		"lone surrogate":       sub(r, "\U0001F600", `\ud83d`) + "\n",
		"paired escape":        sub(r, "\U0001F600", `\ud83d\ude00`) + "\n",
		"invalid UTF-8":        sub(r, "\u00fc", "\xfc") + "\n",
		"key order":            sub(g, `{"feature":"child-feature","kind":"same-byte-binding-correction",`, `{"kind":"same-byte-binding-correction","feature":"child-feature",`) + "\n",
		"duplicate key":        sub(g, `"version":1`, `"version":1,"version":1`) + "\n",
		"unknown key":          sub(g, `"version":1`, `"version":1,"zz":1`) + "\n",
		"missing key":          sub(g, `,"validation_version":1`, ``) + "\n",
		"null typed":           sub(g, `"generation":{"state":"derived","value":3}`, `"generation":{"state":"derived","value":null}`) + "\n",
		"version 2":            sub(g, `"version":1`, `"version":2`) + "\n",
		"validation version 2": sub(g, `"validation_version":1`, `"validation_version":2`) + "\n",
		"recipe kind":          sub(g, `"kind":"same-byte-binding-correction"`, `"kind":"manual-recipe-acceptance"`) + "\n",
		"wrong state":          sub(g, `"recipe":{"state":"validated"`, `"recipe":{"state":"derived"`) + "\n",
		"unknown as value":     sub(g, `"original_author":{"state":"unknown"}`, `"original_author":{"state":"unknown","value":1}`) + "\n",
		"float":                sub(g, `"value":3}`, `"value":3.0}`) + "\n",
		"negative":             sub(g, `"value":3}`, `"value":-3}`) + "\n",
		"leading zero":         sub(g, `"value":3}`, `"value":03}`) + "\n",
		"bad receipt id":       sub(g, goldenCorrectionID, "ir_"+rep("0", 64)) + "\n",
		"short receipt id":     sub(g, goldenCorrectionID, goldenCorrectionID[:20]) + "\n",
		"wrong method":         sub(g, `"same-byte-binding/v1"}`, `"same-byte-binding/v2"}`) + "\n",
		"wrong algorithm":      sub(g, `"git-patch-id-stable"`, `"git-patch-id"`) + "\n",
		"match flipped":        sub(g, `"generation_id_match":{"state":"derived","value":true}`, `"generation_id_match":{"state":"derived","value":false}`) + "\n",
		"subject_equal false":  sub(g, `"subject_equal":{"state":"validated","value":true}`, `"subject_equal":{"state":"validated","value":false}`) + "\n",
		"evidence misaligned":  sub(g, `"method":"same-byte-binding/v1","slug":"parent-a"`, `"method":"same-byte-binding/v1","slug":"parent-b"`) + "\n",
		"empty":                "",
		"bare LF":              "\n",
		"array":                "[]\n",
	} {
		t.Run(name, func(t *testing.T) {
			_, _, err := DecodeCorrection([]byte(file))
			wantCode(t, err, CodeBindingMalformed)
		})
	}
	big := g + strings.Repeat(" ", MaxReceiptFileBytes) + "\n"
	wantCode(t, second(DecodeCorrection([]byte(big))), CodeLimitExceeded)
}

// TestCorrectionValidateRejects pins A3 field truth on the encode side.
func TestCorrectionValidateRejects(t *testing.T) {
	for name, mut := range map[string]func(*Correction){
		"bad slug":             func(c *Correction) { c.Feature = "Child" },
		"bad format":           func(c *Correction) { c.ObjectFormat = "md5" },
		"manifest absent":      func(c *Correction) { c.Manifest = Identity{} },
		"entry too long":       func(c *Correction) { c.Entry.Length = c.Manifest.Length + 1 },
		"generation zero":      func(c *Correction) { c.Generation = 0 },
		"empty generation id":  func(c *Correction) { c.GenerationID = "" },
		"bad recomputed id":    func(c *Correction) { c.RecomputedGenerationID = "pg_XYZ" },
		"patch absent":         func(c *Correction) { c.Patch = Identity{} },
		"short patch id":       func(c *Correction) { c.PatchID = rep("4", 39) },
		"sha256 patch id":      func(c *Correction) { c.PatchID = rep("44", 32) },
		"bad effects":          func(c *Correction) { c.EffectsSHA256 = "x" },
		"short base":           func(c *Correction) { c.BaseCommit = rep("6", 12) },
		"bad upper kind":       func(c *Correction) { c.Upper.Kind = "branch" },
		"bad old recipe":       func(c *Correction) { c.OldRecipeSHA256 = "none" },
		"recipe empty":         func(c *Correction) { c.Recipe.Length = 0 },
		"recipe mode":          func(c *Correction) { c.Recipe.Mode = 0o1777 },
		"self parent":          func(c *Correction) { c.Parents[0].Slug = "child-feature" },
		"duplicate parents":    func(c *Correction) { c.Parents[0].Slug = "parent-a"; c.Statements = nil },
		"old kind":             func(c *Correction) { c.OldDependencies[0].Kind = "optional" },
		"satisfied_by":         func(c *Correction) { c.Parents[0].SatisfiedBy = "<b>" },
		"short satisfied_by":   func(c *Correction) { c.Parents[0].SatisfiedBy = rep("ab", 6) },
		"depends_on digest":    func(c *Correction) { c.DependsOnSHA256 = rep("d0", 32) },
		"inputs digest":        func(c *Correction) { c.InputsSHA256 = rep("d1", 32) },
		"stale inputs":         func(c *Correction) { c.Parents[1].Generation = 4 },
		"duplicate statement":  func(c *Correction) { c.Statements[1].Parent = "parent-b" },
		"landing parent tree":  func(c *Correction) { c.LandingParentTree = rep("e2", 19) },
		"parent kind":          func(c *Correction) { c.Parents[0].Kind = "optional" },
		"parent generation":    func(c *Correction) { c.Parents[0].Generation = 0 },
		"parent landing":       func(c *Correction) { c.Parents[0].Landing.Parent = "" },
		"parent receipt":       func(c *Correction) { c.Parents[0].Receipt = "ir_abc" },
		"parent blob set":      func(c *Correction) { c.Parents[0].BlobSetSHA256 = "" },
		"statement no parent":  func(c *Correction) { c.Statements[0].Parent = "parent-z" },
		"statement empty":      func(c *Correction) { c.Statements[0].Digest.Length = 0 },
		"statement too large":  func(c *Correction) { c.Statements[0].Digest.Length = MaxStatementBytes + 1 },
		"trailer feature":      func(c *Correction) { c.Trailers.Feature = "other" },
		"trailer recipe":       func(c *Correction) { c.Trailers.RecipeSHA256 = "none" },
		"trailer base":         func(c *Correction) { c.Trailers.BaseCommit = rep("77", 20) },
		"baseline forward":     func(c *Correction) { c.Baselines.PatchForward = c.Landing.Commit },
		"baseline recipe":      func(c *Correction) { c.Baselines.RecipeGates = "" },
		"checks short":         func(c *Correction) { c.Checks = c.Checks[:6] },
		"check order":          func(c *Correction) { c.Checks[0], c.Checks[1] = c.Checks[1], c.Checks[0] },
		"check failed":         func(c *Correction) { c.Checks[3].Result = "fails" },
		"check not applicable": func(c *Correction) { c.Checks[5].Result = "not-applicable" },
		"unbounded ref":        func(c *Correction) { c.Upper.Ref = rep("r", MaxCorrectionStringBytes+1) },
		"invalid utf8 ref":     func(c *Correction) { c.Upper.Ref = "\xff" },
	} {
		t.Run(name, func(t *testing.T) {
			c := goldenCorrection()
			mut(&c)
			_, _, err := c.Encode()
			wantCode(t, err, CodeBindingMalformed)
		})
	}
	c := goldenCorrection()
	c.Recipe = Identity{}
	_, _, err := c.Encode()
	wantCode(t, err, CodeBindingMalformed) // checks/trailers/baselines still claim a recipe
	c = goldenCorrection()
	for i := 0; i <= MaxCorrectionParents; i++ {
		c.OldDependencies = append(c.OldDependencies, c.OldDependencies[0])
	}
	_, _, err = c.Encode()
	wantCode(t, err, CodeLimitExceeded)
}

// TestCorrectionNotARecipeReceipt keeps the #19 recipe slot refusal of
// the correction kind intact.
func TestCorrectionNotARecipeReceipt(t *testing.T) {
	if _, err := SlotPath(KindSameByteBindingCorrection); err == nil {
		t.Fatal("SlotPath accepted the correction kind")
	}
	if _, _, err := DecodeReceipt([]byte(goldenCorrectionFile)); err == nil {
		t.Fatal("DecodeReceipt accepted a correction")
	}
	if _, _, err := DecodeReceiptAt(KindSameByteBindingCorrection, "child-feature", []byte(goldenCorrectionFile)); err == nil {
		t.Fatal("DecodeReceiptAt accepted a correction")
	}
	if err := CompareSlot([]byte(goldenCorrectionFile), []byte(goldenCorrectionFile)); err == nil {
		t.Fatal("recipe CompareSlot accepted a correction")
	}
}

func TestCorrectionSlotPath(t *testing.T) {
	for gen, want := range map[uint64]string{
		1:  "artifacts/identity-receipts/same-byte-binding-correction/1.json",
		10: "artifacts/identity-receipts/same-byte-binding-correction/10.json",
	} {
		got, err := CorrectionSlotPath(gen)
		if err != nil || got != want {
			t.Fatalf("CorrectionSlotPath(%d) = %q, %v", gen, got, err)
		}
	}
	_, err := CorrectionSlotPath(0)
	wantCode(t, err, CodeBindingMalformed)
}

func TestCompareCorrectionSlot(t *testing.T) {
	golden := []byte(goldenCorrectionFile)
	if err := CompareCorrectionSlot(golden, golden); err != nil {
		t.Fatalf("identical: %v", err)
	}
	other := goldenCorrection()
	other.BlobSetSHA256 = rep("f1", 32)
	otherID, otherFile := encodeT(t, other)
	wantCode(t, CompareCorrectionSlot(otherFile, golden), CodeBindingConflict)
	sameID := bytes.Replace(otherFile, []byte(otherID), []byte(goldenCorrectionID), 1)
	wantCode(t, CompareCorrectionSlot(sameID, golden), CodeBindingConflict)
	wantCode(t, CompareCorrectionSlot([]byte("{}\n"), golden), CodeBindingMalformed)
	wantCode(t, CompareCorrectionSlot(golden, []byte("{}\n")), CodeBindingMalformed)
	wantCode(t, CompareCorrectionSlot(make([]byte, MaxReceiptFileBytes+1), golden), CodeLimitExceeded)
}

// maximalCorrection has every multiplicity at its bound and every
// optional identity present, so it carries the most JSON values.
func maximalCorrection() Correction {
	c := goldenCorrection()
	c.Parents, c.OldDependencies, c.Statements = nil, nil, nil
	for i := 0; i < MaxCorrectionParents; i++ {
		slug := "parent-" + strconv.Itoa(1000+i)
		p := goldenCorrection().Parents[0]
		p.Slug = slug
		c.Parents = append(c.Parents, p)
		c.OldDependencies = append(c.OldDependencies, CorrectionDependency{Slug: slug, Kind: "hard", ParentGeneration: 1})
		c.Statements = append(c.Statements, CorrectionStatement{Parent: slug, Digest: Digest{SHA256: rep("c0", 32), Length: 1}})
	}
	return withDigests(c)
}

// withDigests recomputes the two binding digests validate requires.
func withDigests(c Correction) Correction {
	edges := make([]CorrectionEdge, len(c.Parents))
	for i, p := range c.Parents {
		edges[i] = CorrectionEdge{Slug: p.Slug, Kind: p.Kind, SatisfiedBy: p.SatisfiedBy}
	}
	var err error
	if c.DependsOnSHA256, err = CorrectionDependsOnDigest(edges); err != nil {
		panic(err)
	}
	if c.InputsSHA256, err = CorrectionInputsDigest(c); err != nil {
		panic(err)
	}
	return c
}

// TestCorrectionValueCapIsExact sizes MaxCorrectionJSONValues: a
// maximal correction decodes at the cap and is refused one below it,
// and recipe receipts keep their own smaller cap.
func TestCorrectionValueCapIsExact(t *testing.T) {
	_, file := encodeT(t, maximalCorrection())
	body := file[:len(file)-1]
	root, err := parseStrictCapped(body, 0)
	if err != nil {
		t.Fatal(err)
	}
	if n := countValues(root); n != MaxCorrectionJSONValues {
		t.Fatalf("maximal correction has %d values, cap %d", n, MaxCorrectionJSONValues)
	}
	// The per-row constants hold at a small multiplicity too.
	g := goldenCorrection()
	g.Parents[1].Recipe = g.Parents[0].Recipe
	_, gfile := encodeT(t, withDigests(g))
	groot, err := parseStrictCapped(gfile[:len(gfile)-1], 0)
	if err != nil {
		t.Fatal(err)
	}
	if n, want := countValues(groot), correctionFixedValues+2*correctionPerParentValues+correctionPerOldValues+2*correctionPerStatement; n != want {
		t.Fatalf("golden correction has %d values, constants predict %d", n, want)
	}
	if _, err := parseStrictCapped(body, MaxCorrectionJSONValues-1); err == nil {
		t.Fatal("cap minus one accepted the maximal correction")
	}
	if _, _, err := DecodeCorrection(file); err != nil {
		t.Fatalf("DecodeCorrection(maximal): %v", err)
	}
	// A value flood past the correction cap is refused by the counting
	// pass, before any tree is built.
	flood := strings.Replace(goldenCorrectionFile, `"version":1`, `"version":1,"zz":[`+strings.Repeat("0,", MaxCorrectionJSONValues)+`0]`, 1)
	_, _, err = DecodeCorrection([]byte(flood))
	if r := wantCode(t, err, CodeBindingMalformed); !strings.Contains(r.Error(), "more than") {
		t.Fatalf("flood refused for another reason: %v", err)
	}
}

func TestCorrectionPlanID(t *testing.T) {
	plan := Obj(M("head", Str(rep("ab", 20))), M("receipt", Str(goldenCorrectionID)))
	id1, err := CorrectionPlanID(plan, goldenCorrectionID)
	if err != nil {
		t.Fatal(err)
	}
	id2, _ := CorrectionPlanID(plan, goldenCorrectionID)
	if id1 != id2 || !strings.HasPrefix(id1, "bc_") || !strings.HasSuffix(id1, "."+goldenCorrectionID) || len(id1) != 3+64+1+67 {
		t.Fatalf("plan ID %q is not deterministic bc_<hex>.<ir>", id1)
	}
	changed, _ := CorrectionPlanID(Obj(M("head", Str(rep("ac", 20))), M("receipt", Str(goldenCorrectionID))), goldenCorrectionID)
	if changed == id1 {
		t.Fatal("plan ID ignored a plan change")
	}
	hexPart, rid, err := ParseCorrectionPlanID(id1)
	if err != nil || rid != goldenCorrectionID || "bc_"+hexPart+"."+rid != id1 {
		t.Fatalf("ParseCorrectionPlanID: %q %q %v", hexPart, rid, err)
	}
	for _, bad := range []string{"", id1 + " ", strings.ToUpper(id1), strings.Replace(id1, ".", ":", 1), id1[:len(id1)-1], "bc_" + id1[3:66] + "." + goldenCorrectionID} {
		_, _, err := ParseCorrectionPlanID(bad)
		wantCode(t, err, CodeUsage)
	}
	_, err = CorrectionPlanID(plan, "ir_x")
	wantCode(t, err, CodeBindingMalformed)
}

func TestCorrectionCheckNames(t *testing.T) {
	want := []string{"landing-trailers", "landing-single-parent", "landing-patch-id", "patch-forward-at-parent",
		"patch-reverse-at-landing", "recipe-gates-at-parent", "recipe-postimage-at-landing"}
	if got := CorrectionCheckNames(); !reflect.DeepEqual(got, want) {
		t.Fatalf("check names %v", got)
	}
}
