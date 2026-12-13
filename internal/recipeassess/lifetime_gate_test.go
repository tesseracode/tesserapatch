package recipeassess

import (
	"encoding/json"
	"math/rand"
	"runtime"
	"strings"
	"testing"

	"github.com/tesseracode/tesserapatch/internal/workflow"
)

// legacyGate is the pre-R2 classifier: the executor's own decode.
func legacyGate(raw []byte) (bool, error) {
	var recipe workflow.ApplyRecipe
	if err := json.Unmarshal(raw, &recipe); err != nil {
		return false, err
	}
	for _, op := range recipe.Operations {
		if op.Type == "write-file" && op.PreimageHash != nil {
			return true, nil
		}
	}
	return false, nil
}

func checkGateParity(t testing.TB, raw []byte) (gated, failed bool) {
	t.Helper()
	want, wantErr := legacyGate(raw)
	got, gotErr := lifetimeHasGate(raw)
	if got != want || (gotErr != nil) != (wantErr != nil) {
		t.Fatalf("gate=%v err=%v; legacy gate=%v err=%v; input %.300q", got, gotErr, want, wantErr, raw)
	}
	return want, wantErr != nil
}

const (
	gW = `{"type":"write-file","preimage_hash":""}`
	gT = `{"type":"write-file"}`
	gH = `{"preimage_hash":"sha256:x"}`
)

func gateOpsDoc(occurrences ...string) string {
	parts := []string{`"feature":"demo"`}
	for _, o := range occurrences {
		parts = append(parts, `"operations":`+o)
	}
	return "{" + strings.Join(parts, ",") + "}"
}

func gateRepeat(elem string, n int, last string) string {
	var b strings.Builder
	b.WriteByte('[')
	for i := 0; i < n; i++ {
		if i > 0 {
			b.WriteByte(',')
		}
		if i == n-1 && last != "" {
			b.WriteString(last)
		} else {
			b.WriteString(elem)
		}
	}
	b.WriteByte(']')
	return b.String()
}

var gateTable = []struct {
	name  string
	raw   string
	gated bool
	err   bool
}{
	{"single-gated", gateOpsDoc("[" + gW + "]"), true, false},
	{"type-only", gateOpsDoc("[" + gT + "]"), false, false},
	{"hash-only", gateOpsDoc("[" + gH + "]"), false, false},
	{"non-write-hash", gateOpsDoc(`[{"type":"replace-in-file","preimage_hash":""}]`), false, false},
	{"empty-hash-is-present", gateOpsDoc(`[{"type":"write-file","preimage_hash":""}]`), true, false},
	{"dup-merge", gateOpsDoc("["+gT+"]", "["+gH+"]"), true, false},
	{"case-variant-merge", `{"operations":[` + gH + `],"Operations":[` + gT + `]}`, true, false},
	{"upper-merge", `{"OPERATIONS":[` + gH + `],"operations":[` + gT + `]}`, true, false},
	{"fold-long-s", `{"operationſ":[` + gW + `]}`, true, false},
	{"escaped-key", `{"oper\u0061tions":[` + gW + `]}`, true, false},
	{"null-reset", gateOpsDoc("["+gT+"]", "null", "["+gH+"]"), false, false},
	{"empty-reset", gateOpsDoc("["+gT+"]", "[]", "["+gH+"]"), false, false},
	{"spaced-empty-reset", gateOpsDoc("["+gT+"]", "[ \n\t]", "["+gH+"]"), false, false},
	{"reset-last", gateOpsDoc("["+gW+"]", "null"), false, false},
	{"empty-last", gateOpsDoc("["+gW+"]", "[]"), false, false},
	{"stale-reexposed", gateOpsDoc("[{},"+gT+"]", "[{}]", "[{},"+gH+"]"), true, false},
	{"stale-hidden", gateOpsDoc("[{},"+gW+"]", "[{}]"), false, false},
	{"stale-reexposed-null-elem", gateOpsDoc("[{},"+gW+"]", "[{}]", "[{},null]"), true, false},
	{"null-element-noop", gateOpsDoc("["+gW+"]", "[null]"), true, false},
	{"null-hash-clears", gateOpsDoc("["+gW+"]", `[{"preimage_hash":null}]`), false, false},
	{"null-type-noop", gateOpsDoc("["+gW+"]", `[{"type":null}]`), true, false},
	{"type-overwrite", gateOpsDoc("["+gW+"]", `[{"type":"replace-in-file"}]`), false, false},
	{"earlier-group-single-last", gateOpsDoc("["+gT+"]", "["+gH+"]", "null", "["+gT+"]"), false, false},
	{"earlier-group-multi-last", gateOpsDoc("["+gT+"]", "[{},{}]", "null", "["+gH+"]", "["+gT+"]"), true, false},
	{"in-elem-null-type", gateOpsDoc(`[{"type":"write-file","type":null,"preimage_hash":"x"}]`), true, false},
	{"in-elem-fold-type", gateOpsDoc(`[{"type":"write-file","TYPE":"x","preimage_hash":"x"}]`), false, false},
	{"in-elem-fold-hash-null", gateOpsDoc(`[{"preimage_hash":"x","Preimage_Hash":null,"type":"write-file"}]`), false, false},
	{"in-elem-fold-hash", gateOpsDoc(`[{"PREIMAGE_HASH":"x","Type":"write-file"}]`), true, false},
	{"escaped-key-type", gateOpsDoc(`[{"typ\u0065":"write-file","preimage_hash":""}]`), true, false},
	{"escaped-dash", gateOpsDoc(`[{"type":"write\u002dfile","preimage_hash":""}]`), true, false},
	{"fully-escaped", gateOpsDoc(`[{"type":"\u0077\u0072\u0069\u0074\u0065\u002d\u0066\u0069\u006c\u0065","preimage_hash":""}]`), true, false},
	{"escaped-solidus-mismatch", gateOpsDoc(`[{"type":"write\/file","preimage_hash":""}]`), false, false},
	{"case-mismatch", gateOpsDoc(`[{"type":"write-filE","preimage_hash":""}]`), false, false},
	{"long-type", gateOpsDoc(`[{"type":"write-file` + strings.Repeat(`\u0020`, 20) + `","preimage_hash":""}]`), false, false},
	{"invalid-utf8-type", gateOpsDoc("[{\"type\":\"write-file\xff\",\"preimage_hash\":\"\"}]"), false, false},
	{"space-in-type", gateOpsDoc(`[{"type":"write-file ","preimage_hash":""}]`), false, false},
	{"space-in-key", gateOpsDoc(`[{"type ":"write-file","preimage_hash":""}]`), false, false},
	{"escaped-quote-then-space", gateOpsDoc(`[{"content":"\"","type":"write-file ","preimage_hash":""}]`), false, false},
	{"escaped-backslash-then-space", gateOpsDoc(`[{"content":"\\","type":"write-file ","preimage_hash":""}]`), false, false},
	{"whitespace-everywhere", " \t\r\n{ \"operations\" :\t[ \r\n{ \"type\"\t:\n\"write-file\" , \"preimage_hash\" : \"\" }\t] }\n", true, false},
	{"unknown-fields", `{"x":[1,{"y":2}],"operations":[{"x":{"type":1},"type":"write-file","preimage_hash":""}]}`, true, false},
	{"feature-null", `{"feature":null,"operations":[` + gW + `]}`, true, false},
	{"top-null", `null`, false, false},
	{"top-empty", `{}`, false, false},
	{"ops-object", gateOpsDoc(`{}`), false, true},
	{"ops-string", gateOpsDoc(`"x"`), false, true},
	{"ops-number", gateOpsDoc(`1`), false, true},
	{"ops-bool", gateOpsDoc(`true`), false, true},
	{"elem-number", gateOpsDoc(`[1]`), false, true},
	{"elem-string", gateOpsDoc(`["x"]`), false, true},
	{"elem-array", gateOpsDoc(`[[]]`), false, true},
	{"elem-bool", gateOpsDoc(`[` + gW + `,false]`), false, true},
	{"type-number", gateOpsDoc(`[{"type":1}]`), false, true},
	{"type-object", gateOpsDoc(`[{"type":{}}]`), false, true},
	{"path-number", gateOpsDoc(`[{"path":1}]`), false, true},
	{"content-object", gateOpsDoc(`[{"content":{}}]`), false, true},
	{"search-bool", gateOpsDoc(`[{"search":true}]`), false, true},
	{"replace-array", gateOpsDoc(`[{"replace":[]}]`), false, true},
	{"created-by-array", gateOpsDoc(`[{"created_by":[]}]`), false, true},
	{"hash-number", gateOpsDoc(`[{"type":"write-file","preimage_hash":1}]`), false, true},
	{"hash-bool", gateOpsDoc(`[{"preimage_hash":true}]`), false, true},
	{"fold-path-number", gateOpsDoc(`[{"PATH":1}]`), false, true},
	{"error-in-reset-occurrence", gateOpsDoc(`[{"type":1}]`, "null"), false, true},
	{"error-in-shadowed-occurrence", gateOpsDoc(`[{"path":1}]`, "["+gW+"]"), false, true},
	{"feature-number", `{"feature":1,"operations":[` + gW + `]}`, false, true},
	{"feature-after-ops", `{"operations":[` + gW + `],"feature":[]}`, false, true},
	{"top-array", `[]`, false, true},
	{"top-string", `"x"`, false, true},
	{"top-number", `1`, false, true},
	{"syntax", `{"operations":[`, false, true},
	{"trailing", `{} x`, false, true},
	{"empty-input", ``, false, true},
	{"huge-single", gateOpsDoc(gateRepeat("{}", 100000, gW)), true, false},
	{"huge-single-ungated", gateOpsDoc(gateRepeat(gT, 100000, "")), false, false},
	{"huge-dup", gateOpsDoc(gateRepeat("{}", 100000, gT), gateRepeat("null", 100000, gH)), true, false},
	{"huge-dup-truncated", gateOpsDoc(gateRepeat("{}", 100000, gW), gateRepeat("{}", 99999, "")), false, false},
	{"huge-dup-word-edge", gateOpsDoc(gateRepeat("{}", 65, gW), gateRepeat("{}", 64, ""), gateRepeat("{}", 65, "")), true, false},
	{"huge-elem-error", gateOpsDoc(gateRepeat("{}", 100000, `{"path":0}`)), false, true},
}

func TestLifetimeGateDifferentialTable(t *testing.T) {
	for _, tc := range gateTable {
		t.Run(tc.name, func(t *testing.T) {
			gated, failed := checkGateParity(t, []byte(tc.raw))
			if gated != tc.gated || failed != tc.err {
				t.Fatalf("legacy oracle moved: gated=%v err=%v want gated=%v err=%v", gated, failed, tc.gated, tc.err)
			}
		})
	}
}

// gateGen builds JSON documents that stress key folding, duplicates, nulls,
// resets, stale elements and type errors.
type gateGen struct{ r *rand.Rand }

func (g gateGen) pick(xs []string) string { return xs[g.r.Intn(len(xs))] }

var (
	gateTopKeys  = []string{"feature", "operations", "operations", "Operations", "OPERATIONS", "operationſ", `oper\u0061tions`, "operation", "x"}
	gateElemKeys = []string{"type", "type", "Type", "TYPE", `typ\u0065`, "preimage_hash", "preimage_hash", "Preimage_Hash", "PREIMAGE_HASH", "path", "content", "search", "replace", "created_by", "CREATED_BY", "x"}
	gateStrVals  = []string{`"write-file"`, `"write-file"`, `"write\u002dfile"`, `"write-filE"`, `"replace-in-file"`, `""`, `"sha256:x"`, `null`, `null`}
	gateBadVals  = []string{`1`, `true`, `[]`, `{}`, `-0.5`}
)

func (g gateGen) value() string {
	if g.r.Intn(400) == 0 {
		return g.pick(gateBadVals)
	}
	return g.pick(gateStrVals)
}

func (g gateGen) elem() string {
	switch g.r.Intn(300) {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9:
		return "null"
	case 10:
		return g.pick(gateBadVals)
	}
	n := g.r.Intn(4)
	parts := make([]string, n)
	for i := range parts {
		parts[i] = `"` + g.pick(gateElemKeys) + `":` + g.value()
	}
	return "{" + strings.Join(parts, ",") + "}"
}

func (g gateGen) ops() string {
	switch g.r.Intn(60) {
	case 0, 1, 2, 3, 4:
		return "null"
	case 5, 6, 7, 8, 9:
		return "[]"
	case 10:
		return g.pick(gateBadVals[:2])
	}
	n := 1 + g.r.Intn(5)
	if g.r.Intn(8) == 0 {
		n = 30 + g.r.Intn(70) // cross the 32-index bitset word
	}
	parts := make([]string, n)
	for i := range parts {
		parts[i] = g.elem()
	}
	return "[" + strings.Join(parts, ",") + "]"
}

func (g gateGen) doc() string {
	switch g.r.Intn(60) {
	case 0:
		return "null"
	case 1:
		return "[" + g.ops() + "]"
	}
	n := g.r.Intn(6)
	parts := make([]string, n)
	for i := range parts {
		key := g.pick(gateTopKeys)
		switch key {
		case "feature":
			parts[i] = `"feature":` + g.value()
		case "x":
			parts[i] = `"x":` + g.ops()
		default:
			parts[i] = `"` + key + `":` + g.ops()
		}
	}
	return "{" + strings.Join(parts, ",") + "}"
}

func TestLifetimeGateDifferentialRandom(t *testing.T) {
	g := gateGen{rand.New(rand.NewSource(19_2))}
	var gated, failed, total int
	for i := 0; i < 20000; i++ {
		raw := []byte(g.doc())
		ok, bad := checkGateParity(t, raw)
		total++
		if ok {
			gated++
		}
		if bad {
			failed++
		}
	}
	t.Logf("corpus: total=%d gated=%d failed=%d", total, gated, failed)
	// The corpus must exercise every outcome, not just one.
	if gated < total/20 || failed < total/20 || total-gated-failed < total/20 {
		t.Fatalf("degenerate corpus: total=%d gated=%d failed=%d", total, gated, failed)
	}
}

func FuzzLifetimeGateDecodeParity(f *testing.F) {
	for _, tc := range gateTable {
		if len(tc.raw) < 4096 {
			f.Add([]byte(tc.raw))
		}
	}
	f.Fuzz(func(t *testing.T, raw []byte) {
		if len(raw) > 1<<16 {
			t.Skip()
		}
		checkGateParity(t, raw)
	})
}

func gateAllocBytes(t *testing.T, raw []byte, wantGated bool) uint64 {
	t.Helper()
	var before, after runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&before)
	gated, err := lifetimeHasGate(raw)
	runtime.ReadMemStats(&after)
	if err != nil || gated != wantGated {
		t.Fatalf("gated=%v err=%v want %v", gated, err, wantGated)
	}
	return after.TotalAlloc - before.TotalAlloc
}

// R2: allocation must not scale with the operation count. The legacy decode
// allocated a ~100-byte RecipeOperation per element (plus growth copies).
func TestLifetimeGateAllocationBound(t *testing.T) {
	const small, large = 1 << 10, 1 << 18
	single := func(n int) []byte { return []byte(gateOpsDoc(gateRepeat("{}", n, gW))) }
	base := gateAllocBytes(t, single(small), true)
	big := gateAllocBytes(t, single(large), true)
	t.Logf("single occurrence: %d ops -> %d B, %d ops -> %d B", small, base, large, big)
	if big > base+16<<10 {
		t.Fatalf("single-occurrence allocation scales with operation count: %d ops %d B, %d ops %d B", small, base, large, big)
	}

	// A reset ends the earlier occurrence, so one later occurrence stays O(1).
	reset := gateAllocBytes(t, []byte(gateOpsDoc(gateRepeat(gT, large, ""), "null", gateRepeat("{}", large, gW))), true)
	t.Logf("occurrence, reset, occurrence: %d ops each -> %d B", large, reset)
	if reset > base+16<<10 {
		t.Fatalf("allocation after a reset scales with operation count: %d B", reset)
	}

	// Duplicate operations keys need per-index state: two bits per index,
	// at most doubled by growth (half a byte per operation), plus the fixed
	// decoder cost.
	dup := []byte(gateOpsDoc(gateRepeat("{}", large, gT), gateRepeat("{}", large, gH)))
	d := gateAllocBytes(t, dup, true)
	t.Logf("duplicate occurrences: %d ops each -> %d B", large, d)
	if limit := 4*base + large/2; d > limit {
		t.Fatalf("duplicate-occurrence allocation %d B exceeds %d B for %d ops", d, limit, large)
	}

	// The streaming buffer is bounded by the largest single element.
	const elem = 1 << 20
	huge := []byte(gateOpsDoc(`[{"content":"` + strings.Repeat("a", elem) + `"},` + gW + `]`))
	h := gateAllocBytes(t, huge, true)
	t.Logf("one %d-byte element -> %d B", elem, h)
	if h > 5*elem {
		t.Fatalf("large-element allocation %d B exceeds %d B", h, 5*elem)
	}
}
