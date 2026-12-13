package recipeassess

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"math/rand"
	"strings"
	"testing"
)

// gateWindow records the largest read json.Decoder requests. The decoder
// grows its buffer to 2*cap+512 and then reads into the whole free tail, so
// its capacity always stays below twice the largest request.
type gateWindow struct {
	r   io.Reader
	max int
}

func (w *gateWindow) Read(p []byte) (int, error) {
	w.max = max(w.max, len(p))
	return w.r.Read(p)
}

// gateRetained classifies raw exactly as lifetimeHasGate does and returns an
// upper bound on the state the classifier retains: the multi-mode bits plus
// the decoder buffer. Everything else it holds is constant-size.
func gateRetained(t *testing.T, raw []byte, wantGated bool) int {
	t.Helper()
	var count gateCountRecipe
	if err := json.Unmarshal(raw, &count); err != nil {
		t.Fatal(err)
	}
	recipe := gateRecipe{Operations: gateOps{multi: count.Operations.live > 1}}
	w := &gateWindow{r: &recipe.Operations.src}
	recipe.Operations.dec = json.NewDecoder(w)
	if err := json.Unmarshal(raw, &recipe); err != nil {
		t.Fatal(err)
	}
	if got := recipe.Operations.gated(); got != wantGated {
		t.Fatalf("gated=%v want %v", got, wantGated)
	}
	return 8*cap(recipe.Operations.bits) + 2*w.max
}

// Noise allowed on a flat budget: allocator background for cumulative cost,
// and the decoder's free tail (its read request varies by the few bytes of a
// partial element) for retained state. Any per-operation, per-occurrence or
// per-whitespace-byte cost exceeds both many times over at the large sizes.
const (
	gateFlatSlack    = 8 << 10
	gateFlatRetSlack = 2 << 10
)

const gateWS = " \t\r\n"

func gateSpaces(n int) string {
	var b strings.Builder
	for i := 0; i < n; i++ {
		b.WriteByte(gateWS[i%len(gateWS)])
	}
	return b.String()
}

func gateOccurrences(n int, occ []string, tail ...string) string {
	parts := make([]string, 0, n*len(occ)+len(tail))
	for i := 0; i < n; i++ {
		parts = append(parts, occ...)
	}
	return gateOpsDoc(append(parts, tail...)...)
}

const (
	gEscT  = `{"type":"wri\u0074e-file"}`
	gEscW  = `{"type":"wri\u0074e-file","preimage_hash":""}`
	gFullT = `{"type":"\u0077\u0072\u0069\u0074\u0065\u002d\u0066\u0069\u006c\u0065"}`
	gFullW = `{"type":"\u0077\u0072\u0069\u0074\u0065\u002d\u0066\u0069\u006c\u0065","preimage_hash":""}`
	gFullX = `{"type":"\u0077\u0072\u0069\u0074\u0065\u002d\u0066\u0069\u006c\u0045","preimage_hash":""}`
	gKeyW  = `{"typ\u0065":"write-file","preimage_hash":""}`
)

// A 65-byte key matches no field and does not fit encoding/json's 32-byte
// folding buffer.
var gLongKey = `"` + strings.Repeat("x", 65) + `":0`

// gateBudget pins one input shape. Each document is measured at a small and
// a large size; limits apply to the large one and may use the small one as
// the base. Cumulative cost is TotalAlloc across the whole classification;
// retained is gateRetained's bound on live classifier state.
type gateBudget struct {
	name         string
	doc          func(n int) string
	gated        bool
	small, large int
	cumulative   func(base uint64, raw []byte, n int) uint64
	retained     func(base int, raw []byte, n int) int
}

func gateFlatCum(base uint64, _ []byte, _ int) uint64 { return base + gateFlatSlack }
func gateFlatRet(base int, _ []byte, _ int) int       { return base + gateFlatRetSlack }

// gateInputCum allows k bytes per input byte: encoding/json's transient
// copies of keys that contain an escape or invalid UTF-8, or that are long
// and match no field.
func gateInputCum(k uint64) func(uint64, []byte, int) uint64 {
	return func(base uint64, raw []byte, _ int) uint64 { return base + k*uint64(len(raw)) }
}

var gateBudgets = []gateBudget{
	{"normal", func(n int) string { return gateOpsDoc(gateRepeat("{}", n, gW)) }, true, 1 << 10, 1 << 18, gateFlatCum, gateFlatRet},
	{"normal-ungated", func(n int) string { return gateOpsDoc(gateRepeat(gT, n, "")) }, false, 1 << 10, 1 << 18, gateFlatCum, gateFlatRet},
	{"escaped-type", func(n int) string { return gateOpsDoc(gateRepeat(gEscT, n, gEscW)) }, true, 1 << 10, 1 << 16, gateFlatCum, gateFlatRet},
	{"fully-escaped-type", func(n int) string { return gateOpsDoc(gateRepeat(gFullT, n, gFullW)) }, true, 1 << 10, 1 << 16, gateFlatCum, gateFlatRet},
	{"fully-escaped-mismatch", func(n int) string { return gateOpsDoc(gateRepeat(gFullX, n, "")) }, false, 1 << 10, 1 << 16, gateFlatCum, gateFlatRet},
	{"occurrences", func(n int) string { return gateOccurrences(n, []string{"[" + gT + "]"}, "["+gH+"]") }, true, 1 << 5, 1 << 15, gateFlatCum, gateFlatRet},
	{"occurrences-null-reset", func(n int) string { return gateOccurrences(n, []string{"[" + gT + "]", "null"}, "["+gW+"]") }, true, 1 << 5, 1 << 15, gateFlatCum, gateFlatRet},
	{"occurrences-empty-reset", func(n int) string { return gateOccurrences(n, []string{"[" + gT + "]", "[ ]"}, "["+gW+"]") }, true, 1 << 5, 1 << 15, gateFlatCum, gateFlatRet},
	{"space-between-elements", func(n int) string { return gateOpsDoc("[{}" + gateSpaces(n) + "," + gW + "]") }, true, 1 << 5, 1 << 20, gateFlatCum, gateFlatRet},
	{"space-around-elements", func(n int) string { return gateOpsDoc("[" + gateSpaces(n) + gW + gateSpaces(n) + "]") }, true, 1 << 5, 1 << 20, gateFlatCum, gateFlatRet},
	{"space-inside-element", func(n int) string {
		s := gateSpaces(n)
		return gateOpsDoc(`[{` + s + `"type"` + s + `:` + s + `"write-file"` + s + `,"preimage_hash":""` + s + `}]`)
	}, true, 1 << 5, 1 << 20, gateFlatCum, gateFlatRet},
	{"space-between-occurrences", func(n int) string {
		return `{"operations":[` + gT + `]` + gateSpaces(n) + `,` + gateSpaces(n) + `"operations":[` + gH + `]}`
	}, true, 1 << 5, 1 << 20, gateFlatCum, gateFlatRet},
	// Per-index state: two bits per index, at most doubled by growth.
	{"duplicate", func(n int) string { return gateOpsDoc(gateRepeat("{}", n, gT), gateRepeat("{}", n, gH)) }, true, 1 << 10, 1 << 18,
		func(base uint64, _ []byte, n int) uint64 { return base + uint64(n) },
		func(base int, _ []byte, n int) int { return base + n/2 }},
	// Transient key copies made by encoding/json: proportional to the input.
	// Top-level keys are matched by both passes. Each limit is about 1.5 to
	// 2 times the cost measured on Go 1.26 at the large size: 0.5, 2.0, 5.3
	// and 1.1 bytes per input byte, in order.
	{"escaped-keys", func(n int) string { return gateOpsDoc(gateRepeat(gKeyW, n, "")) }, true, 1 << 10, 1 << 16, gateInputCum(1), gateFlatRet},
	{"invalid-utf8-keys", func(n int) string { return gateOpsDoc(gateRepeat("{\"\xff\":0}", n, gW)) }, true, 1 << 10, 1 << 16, gateInputCum(3), gateFlatRet},
	{"top-level-invalid-utf8-keys", func(n int) string {
		return "{" + strings.Repeat("\"\xff\":0,", n) + `"operations":[` + gW + `]}`
	}, true, 1 << 10, 1 << 16, gateInputCum(8), gateFlatRet},
	{"escaped-key-occurrences", func(n int) string {
		return "{" + strings.Repeat(`"oper\u0061tions":[`+gT+`],`, n) + `"operations":[` + gH + `]}`
	}, true, 1 << 5, 1 << 15, gateInputCum(2), gateFlatRet},
	// Long keys are the worst case for those copies: a key that matches no
	// field is folded into a buffer that append grows, and each invalid UTF-8
	// byte unquotes to three bytes in a copy that doubles as it fills, so the
	// copies come to several times the key. Measured as above: 2.6, 5.4 and
	// 46 bytes per input byte; the limits allow about 1.5 times that.
	{"long-unknown-keys", func(n int) string { return gateOpsDoc(gateRepeat("{"+gLongKey+"}", n, gW)) }, true, 1 << 8, 1 << 14, gateInputCum(4), gateFlatRet},
	{"top-level-long-unknown-keys", func(n int) string {
		return "{" + strings.Repeat(gLongKey+",", n) + `"operations":[` + gW + `]}`
	}, true, 1 << 8, 1 << 14, gateInputCum(8), gateFlatRet},
	{"top-level-long-invalid-utf8-key", func(n int) string {
		return "{\"" + strings.Repeat("\xff", n) + "\":0,\"operations\":[" + gW + "]}"
	}, true, 1 << 10, 1 << 20, gateInputCum(70), gateFlatRet},
	// The decoder holds one element: its buffer is about twice the element,
	// and growing it there allocates about twice that again in total.
	{"large-element", func(n int) string { return gateOpsDoc(`[{"content":"` + strings.Repeat("a", n) + `"},` + gW + `]`) }, true, 1 << 10, 1 << 20,
		func(_ uint64, _ []byte, n int) uint64 { return 5 * uint64(n) },
		func(_ int, _ []byte, n int) int { return 2*n + 16<<10 }},
}

// P2-6: each shape has its own working-set and cumulative-cost budget.
func TestLifetimeGateResourceBudgets(t *testing.T) {
	for _, tc := range gateBudgets {
		t.Run(tc.name, func(t *testing.T) {
			small, large := []byte(tc.doc(tc.small)), []byte(tc.doc(tc.large))
			// Parity at the large size is the table's job; the legacy
			// decode of these documents is what R2 removed.
			checkGateParity(t, small)
			cumSmall := gateAllocBytes(t, small, tc.gated)
			cumLarge := gateAllocBytes(t, large, tc.gated)
			retSmall := gateRetained(t, small, tc.gated)
			retLarge := gateRetained(t, large, tc.gated)
			cumLimit := tc.cumulative(cumSmall, large, tc.large)
			retLimit := tc.retained(retSmall, large, tc.large)
			t.Logf("n=%d (%d B): cumulative %d B, retained %d B; n=%d (%d B): cumulative %d B (limit %d), retained %d B (limit %d)",
				tc.small, len(small), cumSmall, retSmall, tc.large, len(large), cumLarge, cumLimit, retLarge, retLimit)
			if cumLarge > cumLimit {
				t.Errorf("cumulative allocation %d B exceeds %d B", cumLarge, cumLimit)
			}
			if retLarge > retLimit {
				t.Errorf("retained state %d B exceeds %d B", retLarge, retLimit)
			}
		})
	}
}

func gateLegacyWriteFile(t *testing.T, raw string) bool {
	t.Helper()
	var s string
	if err := json.Unmarshal([]byte(raw), &s); err != nil {
		t.Fatalf("invalid literal %q: %v", raw, err)
	}
	return s == gateWriteFile
}

// The comparator must agree with decoding the literal, for every spelling
// of write-file and for near misses at every position.
func TestLifetimeGateSpellsWriteFile(t *testing.T) {
	spell := func(c byte) []string {
		return []string{string(c), fmt.Sprintf(`\u%04x`, c), fmt.Sprintf(`\u%04X`, c)}
	}
	var walk func(prefix string, i int)
	count := 0
	walk = func(prefix string, i int) {
		if i == len(gateWriteFile) {
			raw := `"` + prefix + `"`
			if !gateSpellsWriteFile([]byte(raw)) || !gateLegacyWriteFile(t, raw) || len(raw) > gateMaxTypeBytes {
				t.Fatalf("spelling %s rejected", raw)
			}
			count++
			return
		}
		for _, s := range spell(gateWriteFile[i]) {
			walk(prefix+s, i+1)
		}
	}
	walk("", 0)
	if count != 59049 {
		t.Fatalf("checked %d spellings, want 3^10", count)
	}

	var near []string
	for i := 0; i <= len(gateWriteFile); i++ {
		pre, post := gateWriteFile[:i], ""
		if i < len(gateWriteFile) {
			post = gateWriteFile[i+1:]
		}
		subs := []string{`\b`, `\f`, `\n`, `\r`, `\t`, `\"`, `\\`, `\/`, `\u0000`, `\u007f`, `\uD800`, `\uDC00`, `\uD83D\uDE00`, "\xff", "\xc3\xa9", "é"}
		if i < len(gateWriteFile) {
			c := gateWriteFile[i]
			subs = append(subs, fmt.Sprintf(`\u01%02x`, c), fmt.Sprintf(`\u%02x%02x`, c, c), fmt.Sprintf(`\uff%02x`, c), "")
			if 'a' <= c && c <= 'z' {
				subs = append(subs, string(c-'a'+'A'))
			}
		}
		for _, s := range subs {
			near = append(near, `"`+pre+s+post+`"`)
			if i < len(gateWriteFile) {
				near = append(near, `"`+gateWriteFile[:i+1]+s+gateWriteFile[i+1:]+`"`)
			}
		}
	}
	near = append(near, `""`, `"write"`, `"write-fil"`, `"write-filee"`, `"write-file\u0000"`, `" write-file"`, `"write-file "`,
		`"wri\te-file"`, `"w\rite-file"`, `"write-\file"`, `"write\/file"`, `"WRITE-FILE"`, `"write_file"`)
	for _, raw := range near {
		if got, want := gateSpellsWriteFile([]byte(raw)), gateLegacyWriteFile(t, raw); got != want {
			t.Fatalf("%q: comparator %v, decode %v", raw, got, want)
		}
	}
	for _, raw := range []string{``, `"`, `x`, `"write-file`, `write-file"`, `"\"`, `"\u00"`, `"\u00zz"`, `"\x"`} {
		if gateSpellsWriteFile([]byte(raw)) {
			t.Fatalf("malformed %q accepted", raw)
		}
	}
}

func FuzzLifetimeGateSpellsWriteFile(f *testing.F) {
	for _, s := range []string{`"write-file"`, `"wri\u0074e-file"`, `"write\u002Dfile"`, `"wri\te-file"`, `"\u0177rite-file"`, "\"write-file\xff\""} {
		f.Add([]byte(s))
	}
	f.Fuzz(func(t *testing.T, raw []byte) {
		if len(raw) < 2 || raw[0] != '"' || raw[len(raw)-1] != '"' || !json.Valid(raw) {
			return
		}
		var s string
		if err := json.Unmarshal(raw, &s); err != nil {
			t.Fatal(err)
		}
		if got := gateSpellsWriteFile(raw); got != (s == gateWriteFile) {
			t.Fatalf("%q: comparator %v, decoded %q", raw, got, s)
		}
	})
}

// gateSpaced re-spaces a valid document: random whitespace after every
// structural character and string outside strings, and sometimes a space
// inside a type key or value, which must survive.
func gateSpaced(r *rand.Rand, doc string) string {
	if r.Intn(4) == 0 {
		doc = strings.ReplaceAll(doc, `"write-file"`, `"write-file "`)
	}
	if r.Intn(4) == 0 {
		doc = strings.ReplaceAll(doc, `"type":`, `" type":`)
	}
	pad := func(b *strings.Builder) {
		for k := r.Intn(4); k > 0; k-- {
			b.WriteByte(gateWS[r.Intn(len(gateWS))])
		}
	}
	var b strings.Builder
	pad(&b)
	inStr, esc := false, false
	for i := 0; i < len(doc); i++ {
		c := doc[i]
		b.WriteByte(c)
		switch {
		case esc:
			esc = false
		case inStr:
			esc, inStr = c == '\\', c != '"'
			if !inStr {
				pad(&b)
			}
		case c == '"':
			inStr = true
		case strings.IndexByte("{}[],:", c) >= 0:
			pad(&b)
		}
	}
	return b.String()
}

// The reader must emit exactly json.Compact's output, whatever the read size.
func TestLifetimeGateReaderMatchesCompact(t *testing.T) {
	g := gateGen{rand.New(rand.NewSource(19_6))}
	docs := []string{
		`[ {"content":"a \" b","type":"write-file ","preimage_hash":" "} , { } ]`,
		"[\t{\"content\":\"\\\\\",\"type\" :\r\n\"write-file \"}\n]",
		`[{"content":"\\\" \\","x":[ 1 , { "y" : " z " } ],"type":"\u0020write-file"}]`,
	}
	for _, tc := range gateTable {
		docs = append(docs, tc.raw)
	}
	for i := 0; i < 3000; i++ {
		docs = append(docs, gateSpaced(g.r, g.doc()))
	}
	checked := 0
	for _, doc := range docs {
		if len(doc) > 1<<16 || !json.Valid([]byte(doc)) {
			continue
		}
		var want bytes.Buffer
		if err := json.Compact(&want, []byte(doc)); err != nil {
			t.Fatal(err)
		}
		for _, size := range []int{1, 2, 3, 7, 512} {
			var r gateReader
			r.reset([]byte(doc))
			var got []byte
			buf := make([]byte, size)
			for {
				n, err := r.Read(buf)
				got = append(got, buf[:n]...)
				if err == io.EOF {
					break
				}
				if err != nil || n == 0 {
					t.Fatalf("read %d, %v", n, err)
				}
			}
			if !bytes.Equal(got, want.Bytes()) {
				t.Fatalf("read size %d: got %q want %q", size, got, want.Bytes())
			}
		}
		checked++
	}
	if checked < 2000 {
		t.Fatalf("only %d valid documents", checked)
	}
}

// Whitespace never changes a classification, including whitespace the
// decoder must keep inside strings.
func TestLifetimeGateDifferentialSpaced(t *testing.T) {
	g := gateGen{rand.New(rand.NewSource(19_7))}
	var gated, failed, total int
	for i := 0; i < 20000; i++ {
		ok, bad := checkGateParity(t, []byte(gateSpaced(g.r, g.doc())))
		total++
		if ok {
			gated++
		}
		if bad {
			failed++
		}
	}
	t.Logf("corpus: total=%d gated=%d failed=%d", total, gated, failed)
	if gated < total/20 || failed < total/20 || total-gated-failed < total/20 {
		t.Fatalf("degenerate corpus: total=%d gated=%d failed=%d", total, gated, failed)
	}
}
