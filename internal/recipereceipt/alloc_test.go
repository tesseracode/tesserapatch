package recipereceipt

import (
	"bytes"
	"fmt"
	"runtime"
	"strings"
	"testing"
)

// N2: parse-time allocation is bounded by a small multiple of the input
// already charged, for every adversarial shape, and no legitimate recipe
// or receipt within the A7.4 caps is refused.
//
// Bounds (TotalAlloc deltas, which count every byte allocated whether or
// not it is later collected):
//
//	recipe:  DecodeRecipe and ValidateRecipe ≤ 2×len(input) + 4 MiB
//	receipt: DecodeReceipt                  ≤ 8×len(input) + 16 MiB
//	         CompareSlot (three parses)     ≤ twice that
//
// Before the fix (ec707242) an 8 MiB recipe holding one unknown array of
// zeros allocated about 2245 MiB and a 1 MiB receipt about 237 MiB.

const (
	recipeAllocFactor = 2
	recipeAllocConst  = 4 << 20
	receiptAllocFact  = 8
	receiptAllocConst = 16 << 20
)

// allocBytes reports the bytes f allocated.
func allocBytes(f func()) uint64 {
	runtime.GC()
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	f()
	runtime.ReadMemStats(&after)
	return after.TotalAlloc - before.TotalAlloc
}

// fillTo returns prefix + items + suffix, with items joined by commas,
// as many as fit in limit bytes. item(i) must be the same length for
// every i.
func fillTo(prefix, suffix string, limit int, item func(i int) string) []byte {
	var b bytes.Buffer
	b.Grow(limit)
	b.WriteString(prefix)
	for i := 0; ; i++ {
		it := item(i)
		sep := 0
		if i > 0 {
			sep = 1
		}
		if b.Len()+sep+len(it)+len(suffix) > limit {
			break
		}
		if i > 0 {
			b.WriteByte(',')
		}
		b.WriteString(it)
	}
	b.WriteString(suffix)
	return b.Bytes()
}

func constItem(s string) func(int) string { return func(int) string { return s } }

func keyItem(i int) string { return fmt.Sprintf(`"k%07d":0`, i) }

func nestItem(depth int) func(int) string {
	return constItem(strings.Repeat("[", depth) + "0" + strings.Repeat("]", depth))
}

func strKeyItem(i int) string { return fmt.Sprintf(`"s%07d":""`, i) }

// unknownArraysInOps is 4096 operations, each carrying an unknown key
// whose array of zeros fills its share of 8 MiB.
func unknownArraysInOps() []byte {
	const head = `{"type":"write-file","path":"a","content":"","x":[`
	const per = (MaxRecipeBytes - 64) / MaxOperations
	zeros := (per - 1 - len(head) - len(`0]}`)) / 2
	op := head + strings.Repeat("0,", zeros) + `0]}`
	var b bytes.Buffer
	b.WriteString(`{"feature":"demo","operations":[`)
	for i := 0; i < MaxOperations; i++ {
		if i > 0 {
			b.WriteByte(',')
		}
		b.WriteString(op)
	}
	b.WriteString(`]}`)
	return b.Bytes()
}

const recipeHead = `{"feature":"demo","operations":[{"type":"write-file","path":"a","content":""}]`

func TestRecipeParseAllocationBound(t *testing.T) {
	const opHead = `{"feature":"demo","operations":[{"type":"write-file","path":"a","content":"","junk":`
	cases := []struct {
		name string
		raw  []byte
		code Code
	}{
		{"flat unknown top-level array", fillTo(recipeHead+`,"x":[`, `]}`, MaxRecipeBytes, constItem("0")), CodeRecipeInvalid},
		{"flat unknown array in op 1", fillTo(opHead+`[`, `]}]}`, MaxRecipeBytes, constItem("0")), CodeRecipeInvalid},
		{"many keys in unknown object", fillTo(recipeHead+`,"x":{`, `}}`, MaxRecipeBytes, keyItem), CodeRecipeInvalid},
		{"many unknown top-level keys", fillTo(recipeHead+`,`, `}`, MaxRecipeBytes, keyItem), CodeRecipeInvalid},
		{"many unknown keys in op 1", fillTo(`{"feature":"demo","operations":[{"type":"write-file","path":"a","content":"",`, `}]}`, MaxRecipeBytes, strKeyItem), CodeRecipeInvalid},
		{"maximal-depth nesting", fillTo(recipeHead+`,"x":[`, `]}`, MaxRecipeBytes, nestItem(maxJSONDepth-2)), CodeRecipeInvalid},
		{"maximal-depth nesting in op 1", fillTo(opHead+`[`, `]}]}`, MaxRecipeBytes, nestItem(maxJSONDepth-4)), CodeRecipeInvalid},
		{"tiny strings under unknown key", fillTo(recipeHead+`,"x":[`, `]}`, MaxRecipeBytes, constItem(`""`)), CodeRecipeInvalid},
		{"tiny strings as operations", fillTo(`{"feature":"demo","operations":[`, `]}`, MaxRecipeBytes, constItem(`""`)), CodeLimitExceeded},
		{"empty objects as operations", fillTo(`{"feature":"demo","operations":[`, `]}`, MaxRecipeBytes, constItem(`{}`)), CodeLimitExceeded},
		{"unknown arrays in 4096 ops", unknownArraysInOps(), CodeRecipeInvalid},
		{"many escaped unknown keys", fillTo(recipeHead+`,`, `}`, MaxRecipeBytes, func(i int) string { return fmt.Sprintf(`"\u006b%06d":0`, i%1000000) }), CodeRecipeInvalid},
		{"wrong-typed feature", fillTo(`{"operations":[{"type":"write-file","path":"a","content":""}],"feature":[`, `]}`, MaxRecipeBytes, constItem("0")), CodeRecipeInvalid},
		{"wrong-typed content", fillTo(`{"feature":"demo","operations":[{"type":"write-file","path":"a","content":[`, `]}]}`, MaxRecipeBytes, constItem("0")), CodeRecipeInvalid},
		{"array root", fillTo(`[`, `]`, MaxRecipeBytes, constItem("0")), CodeRecipeInvalid},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if len(c.raw) > MaxRecipeBytes || len(c.raw) < MaxRecipeBytes-64<<10 {
				t.Fatalf("fixture is %d bytes", len(c.raw))
			}
			limit := uint64(recipeAllocFactor*len(c.raw) + recipeAllocConst)
			var err error
			n := allocBytes(func() { _, err = DecodeRecipe(c.raw) })
			t.Logf("%d bytes: DecodeRecipe allocated %d bytes (%.2fx), %v", len(c.raw), n, float64(n)/float64(len(c.raw)), err)
			wantExit(t, err, c.code, ExitPolicy)
			if c.code == CodeRecipeInvalid && strings.Contains(err.Error(), "deep") {
				t.Fatalf("fixture exceeds the depth cap: %v", err)
			}
			if n > limit {
				t.Fatalf("DecodeRecipe allocated %d bytes for %d input bytes, bound %d", n, len(c.raw), limit)
			}
			n = allocBytes(func() { _, err = ValidateRecipe(c.raw, "demo", Prerequisites{}, nil) })
			wantExit(t, err, c.code, ExitPolicy)
			if n > limit {
				t.Fatalf("ValidateRecipe allocated %d bytes for %d input bytes, bound %d", n, len(c.raw), limit)
			}
		})
	}
}

// maximalRecipe is a legitimate recipe at the A7.4 operation cap with
// the largest realistic field set per operation (six present keys: a
// write-file with content, empty search/replace and a sha256 gate, or a
// replace-in-file with empty content, search, replace and created_by),
// long multi-segment paths and escape-heavy strings, close to 8 MiB.
func maximalRecipe(t *testing.T) []byte {
	t.Helper()
	gate := "sha256:" + strings.Repeat("ab", 32)
	text := func(n int) string { // JSON-escaped body of n input bytes
		unit := `line \u00e9\t\"q\" <&>\n`
		return strings.Repeat(unit, n/len(unit)) + strings.Repeat("x", n%len(unit))
	}
	var b bytes.Buffer
	b.WriteString(`{"feature":"demo","operations":[`)
	const perOp = (MaxRecipeBytes - 64) / MaxOperations
	for i := 0; i < MaxOperations; i++ {
		if i > 0 {
			b.WriteByte(',')
		}
		path := fmt.Sprintf("src/module-%04d/%sfile-%04d.txt", i, strings.Repeat("deep/", 30), i)
		var o string
		if i%2 == 0 {
			head := fmt.Sprintf(`{"type":"write-file","path":%q,"content":"`, path)
			tail := fmt.Sprintf(`","search":"","replace":"","preimage_hash":%q}`, gate)
			o = head + text(perOp-1-len(head)-len(tail)) + tail
		} else {
			head := fmt.Sprintf(`{"type":"replace-in-file","path":%q,"content":"","search":"`, path)
			mid := `","replace":"`
			tail := `","created_by":"parent"}`
			body := perOp - 1 - len(head) - len(mid) - len(tail)
			o = head + text(body/2) + mid + text(body-body/2) + tail
		}
		b.WriteString(o)
	}
	b.WriteString(`]}`)
	if b.Len() > MaxRecipeBytes || b.Len() < MaxRecipeBytes-64<<10 {
		t.Fatalf("maximal recipe is %d bytes", b.Len())
	}
	return b.Bytes()
}

func TestRecipeParseAllocationLegitimateMaximum(t *testing.T) {
	raw := maximalRecipe(t)
	limit := uint64(recipeAllocFactor*len(raw) + recipeAllocConst)
	var r *Recipe
	var err error
	n := allocBytes(func() { r, err = DecodeRecipe(raw) })
	if err != nil {
		t.Fatalf("maximal legitimate recipe refused: %v", err)
	}
	if len(r.Operations) != MaxOperations || !strings.Contains(r.Operations[0].Content, "\u00e9\t\"q\" <&>\n") || r.Operations[1].CreatedBy != "parent" {
		t.Fatalf("decoded %d ops, %+v", len(r.Operations), r.Operations[1].Search[:16])
	}
	t.Logf("%d bytes, %d ops: DecodeRecipe allocated %d bytes (%.2fx)", len(raw), len(r.Operations), n, float64(n)/float64(len(raw)))
	if n > limit {
		t.Fatalf("DecodeRecipe allocated %d bytes, bound %d", n, limit)
	}
	pre := Prerequisites{DependsOn: []Dependency{{"parent", "hard"}}}
	n = allocBytes(func() { _, err = ValidateRecipe(raw, "demo", pre, nil) })
	if err != nil {
		t.Fatalf("maximal legitimate recipe refused: %v", err)
	}
	t.Logf("ValidateRecipe allocated %d bytes (%.2fx)", n, float64(n)/float64(len(raw)))
	if n > limit {
		t.Fatalf("ValidateRecipe allocated %d bytes, bound %d", n, limit)
	}
}

// maximalReceipt encodes the largest legitimate receipt: sha256 object
// format and as many sha256-match proof rows (the largest row) as fit in
// MaxReceiptFileBytes.
func maximalReceipt(t *testing.T) []byte {
	t.Helper()
	build := func(rows int) Receipt {
		r := goldenReceipt()
		r.ObjectFormat = "sha256"
		r.Base = strings.Repeat("c", 64)
		r.Proof = nil
		for i := 0; i < rows; i++ {
			r.Proof = append(r.Proof, GateResult{Kind: GateSHA256Match, SHA256: strings.Repeat("d", 64), Blob: strings.Repeat("e", 64), GitMode: "100755"})
		}
		return r
	}
	lo, hi := 1, MaxOperations
	for lo < hi {
		mid := (lo + hi + 1) / 2
		if _, _, err := build(mid).Encode(); err == nil {
			lo = mid
		} else {
			hi = mid - 1
		}
	}
	_, file, err := build(lo).Encode()
	if err != nil {
		t.Fatal(err)
	}
	if len(file) < MaxReceiptFileBytes-1024 {
		t.Fatalf("maximal receipt is %d bytes (%d rows)", len(file), lo)
	}
	return file
}

// underValueCap builds a 1 MiB receipt image that ParseStrict accepts:
// an unknown container holding as many items as the value cap leaves
// room for, then a string padding the file to MaxReceiptFileBytes, so
// the full tree is built before the schema refuses it.
func underValueCap(open, close string, item func(int) string) []byte {
	var b bytes.Buffer
	b.WriteString(`{"version":1,"x":` + open)
	for i := 0; i < MaxStrictJSONValues-4; i++ {
		if i > 0 {
			b.WriteByte(',')
		}
		b.WriteString(item(i))
	}
	b.WriteString(close + `,"pad":"`)
	b.WriteString(strings.Repeat("p", MaxReceiptFileBytes-b.Len()-len("\"}\n")))
	b.WriteString("\"}\n")
	return b.Bytes()
}

func TestReceiptParseAllocationBound(t *testing.T) {
	legit := maximalReceipt(t)
	cases := []struct {
		name string
		file []byte
		ok   bool
	}{
		{"maximal legitimate receipt", legit, true},
		{"flat unknown array", fillTo(`{"version":1,"x":[`, "]}\n", MaxReceiptFileBytes, constItem("0")), false},
		{"many keys", fillTo(`{"version":1,"x":{`, "}}\n", MaxReceiptFileBytes, keyItem), false},
		{"many top-level keys", fillTo(`{`, "}\n", MaxReceiptFileBytes, keyItem), false},
		{"maximal-depth nesting", fillTo(`{"version":1,"x":[`, "]}\n", MaxReceiptFileBytes, nestItem(maxJSONDepth-2)), false},
		{"tiny strings", fillTo(`{"version":1,"x":[`, "]}\n", MaxReceiptFileBytes, constItem(`""`)), false},
		{"array root", fillTo(`[`, "]\n", MaxReceiptFileBytes, constItem("0")), false},
		{"tiny objects as proof rows", fillTo(`{"version":1,"payload":{"proof":{"operations":[`, "]}}}\n", MaxReceiptFileBytes, constItem("{}")), false},
		{"keys just under the value cap", underValueCap(`{`, `}`, keyItem), false},
		{"array just under the value cap", underValueCap(`[`, `]`, constItem("0")), false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if len(c.file) > MaxReceiptFileBytes || len(c.file) < MaxReceiptFileBytes-1024 {
				t.Fatalf("fixture is %d bytes", len(c.file))
			}
			limit := uint64(receiptAllocFact*len(c.file) + receiptAllocConst)
			var err error
			n := allocBytes(func() { _, _, err = DecodeReceipt(c.file) })
			t.Logf("%d bytes: DecodeReceipt allocated %d bytes (%.2fx), %v", len(c.file), n, float64(n)/float64(len(c.file)), err)
			if c.ok && err != nil {
				t.Fatalf("legitimate receipt refused: %v", err)
			}
			if !c.ok {
				wantExit(t, err, CodeBindingMalformed, ExitPolicy)
			}
			if n > limit {
				t.Fatalf("DecodeReceipt allocated %d bytes for %d input bytes, bound %d", n, len(c.file), limit)
			}
			if c.ok {
				return
			}
			// The existing slot image is parsed twice (claimed ID, then
			// strict decode) after the proposal's full decode.
			n = allocBytes(func() { err = CompareSlot(c.file, legit) })
			wantExit(t, err, CodeBindingMalformed, ExitPolicy)
			if n > 2*limit {
				t.Fatalf("CompareSlot allocated %d bytes, bound %d", n, 2*limit)
			}
		})
	}
}

// deepPathRecipe has MaxOperations ensure-directory operations whose
// paths are distinct at their first component and reach the
// MaxRelativePathBytes cap with single-letter uppercase components
// (~511 prefixes each, ~2M in total), the row-4 worst case for prefix
// bookkeeping. With alias, the last operation case-folds the first.
func deepPathRecipe(alias bool) []byte {
	var b bytes.Buffer
	b.WriteString(`{"feature":"demo","operations":[`)
	for i := 0; i < MaxOperations; i++ {
		if i > 0 {
			b.WriteByte(',')
		}
		head := fmt.Sprintf("D%04d", i)
		if alias && i == MaxOperations-1 {
			head = "d0000"
		}
		path := head + strings.Repeat("/A", (MaxRelativePathBytes-len(head))/2)
		fmt.Fprintf(&b, `{"type":"ensure-directory","path":%q}`, path)
	}
	b.WriteString(`]}`)
	return b.Bytes()
}

// TestRecipeRow4AllocationBound pins that ladder row 4 keeps
// ValidateRecipe within the recipe bound when every path is at the
// depth cap: the prefix trie is O(operations), not O(prefixes).
func TestRecipeRow4AllocationBound(t *testing.T) {
	for _, alias := range []bool{false, true} {
		raw := deepPathRecipe(alias)
		limit := uint64(recipeAllocFactor*len(raw) + recipeAllocConst)
		var err error
		n := allocBytes(func() { _, err = ValidateRecipe(raw, "demo", Prerequisites{}, nil) })
		t.Logf("alias=%v %d bytes: ValidateRecipe allocated %d bytes (%.2fx), %v", alias, len(raw), n, float64(n)/float64(len(raw)), err)
		if !alias && err != nil {
			t.Fatalf("deep legitimate recipe refused: %v", err)
		}
		if alias {
			if r := wantCode(t, err, CodePathUnsafe); r.Op != MaxOperations || !strings.Contains(r.Detail, "case-fold aliases") {
				t.Fatalf("want alias at op %d, got %+v", MaxOperations, r)
			}
		}
		if n > limit {
			t.Fatalf("ValidateRecipe allocated %d bytes, bound %d", n, limit)
		}
	}
}

func countValues(v Value) int {
	n := 1
	for _, x := range v.Array {
		n += countValues(x)
	}
	for _, m := range v.Members {
		n += countValues(m.Value)
	}
	return n
}

// TestMaxStrictJSONValuesIsLargestEnvelope pins MaxStrictJSONValues to
// the value count of the largest well-formed envelope: both identities
// present, MaxOperations sha256-match rows and receipt_id. A schema
// change that grows the envelope must move the cap with it.
func TestMaxStrictJSONValuesIsLargestEnvelope(t *testing.T) {
	r := goldenReceipt()
	r.ObjectFormat, r.Base = "sha256", strings.Repeat("c", 64)
	r.PriorProvenance = Identity{Present: true, SHA256: strings.Repeat("f", 64), Length: 9, Mode: 0o644}
	r.Proof = nil
	for i := 0; i < MaxOperations; i++ {
		r.Proof = append(r.Proof, GateResult{Kind: GateSHA256Match, SHA256: strings.Repeat("d", 64), Blob: strings.Repeat("e", 64), GitMode: "100644"})
	}
	env, err := r.envelope()
	if err != nil {
		t.Fatal(err)
	}
	if n := countValues(env) + 1; n != MaxStrictJSONValues {
		t.Fatalf("largest envelope has %d values, MaxStrictJSONValues is %d", n, MaxStrictJSONValues)
	}
	// One row of each other gate kind is smaller than a sha256-match row.
	for _, g := range []GateResult{{Kind: GateAbsent}, {Kind: GateUngated}, {Kind: GateNotWriteFile}} {
		r.Proof[0] = g
		env, err := r.envelope()
		if err != nil {
			t.Fatal(err)
		}
		if n := countValues(env) + 1; n >= MaxStrictJSONValues {
			t.Fatalf("%s row: %d values", g.Kind, n)
		}
	}
	// A parse at exactly the cap succeeds; one value more is refused.
	canon, err := Canonical(env)
	if err != nil {
		t.Fatal(err)
	}
	r.Proof[0] = GateResult{Kind: GateSHA256Match, SHA256: strings.Repeat("d", 64), Blob: strings.Repeat("e", 64), GitMode: "100644"}
	env, _ = r.envelope()
	env.Members = append(env.Members, M("receipt_id", Str("ir_x")))
	if canon, err = Canonical(env); err != nil {
		t.Fatal(err)
	}
	if _, err := ParseStrict(canon); err != nil {
		t.Fatalf("value cap refuses the largest envelope: %v", err)
	}
	over := append([]byte(`{"x":0,`), canon[1:]...)
	if _, err := ParseStrict(over); err == nil || !strings.Contains(err.Error(), "values") {
		t.Fatalf("cap+1 values: %v", err)
	}
}
