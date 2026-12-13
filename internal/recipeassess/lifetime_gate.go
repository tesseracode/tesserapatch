package recipeassess

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"unicode/utf8"
)

// lifetimeHasGate answers whether json.Unmarshal into workflow.ApplyRecipe
// would succeed and yield a write-file operation with a non-nil
// preimage_hash, without materializing the operations slice (R2).
//
// encoding/json still does all key matching (exact, then case-fold),
// duplicate-key ordering and syntax validation: the mirrors below carry the
// executor's exact JSON names in the same order, so only the leaf values are
// replaced. Operations are streamed one element at a time. The executor's
// slice reuse is reproduced: null or [] resets the slice; a later non-empty
// occurrence merges element-wise into earlier ones, keeps stale elements past
// a shorter occurrence and re-exposes them when a later one grows; the final
// length is the last occurrence's. A null element or null string field is a
// no-op, a null preimage_hash clears it.
//
// Resource use of this classifier alone (not a selector end to end; the
// caller bounds the input and runs its own owner pass), pinned case by case
// by TestLifetimeGateResourceBudgets:
//   - One decoder, its buffer and one element value serve every element of
//     every operations occurrence, and write-file is recognised without
//     decoding the string, so none of them grows, in size or in allocation,
//     with the operation count, the number of occurrences or resets,
//     escaped type values, or whitespace.
//   - Per-index state exists only when more than one non-empty occurrence
//     follows the last reset: two bits per element index, the information a
//     single forward pass needs. That is at most half a byte per index of
//     the longest occurrence retained, and about twice that allocated in
//     total.
//   - The decoder holds one element at a time with insignificant whitespace
//     removed, so its buffer is bounded by about twice the largest
//     whitespace-free element. Its scanner stack follows the deepest
//     nesting, which encoding/json caps at 10,000 levels.
//   - encoding/json itself copies an object key that contains an escape or
//     invalid UTF-8 (each invalid byte becomes three) and folds a long key
//     that matches no field, as the executor's own decode does. Element
//     keys are matched once and top-level keys twice, so this cost is
//     linear in the input, though a long top-level key of invalid UTF-8
//     costs tens of bytes per input byte. Only the copies of the key being
//     matched are live at a time.
func lifetimeHasGate(raw []byte) (bool, error) {
	var count gateCountRecipe
	if err := json.Unmarshal(raw, &count); err != nil {
		return false, err
	}
	recipe := gateRecipe{Operations: gateOps{multi: count.Operations.live > 1}}
	if err := json.Unmarshal(raw, &recipe); err != nil {
		return false, err
	}
	return recipe.Operations.gated(), nil
}

var errGateType = errors.New("recipe value has the wrong JSON type")

// Field names and order mirror workflow.ApplyRecipe (parity-tested).
type gateCountRecipe struct {
	Feature    gateString `json:"feature"`
	Operations gateCount  `json:"operations"`
}

type gateRecipe struct {
	Feature    gateString `json:"feature"`
	Operations gateOps    `json:"operations"`
}

// Field names and order mirror workflow.RecipeOperation (parity-tested).
type gateOp struct {
	Type         gateType   `json:"type"`
	Path         gateString `json:"path"`
	Content      gateString `json:"content"`
	Search       gateString `json:"search"`
	Replace      gateString `json:"replace"`
	CreatedBy    gateString `json:"created_by,omitempty"`
	PreimageHash gateHash   `json:"preimage_hash,omitempty"`
}

// gateString accepts what a Go string field accepts: a string or null.
type gateString struct{}

func (*gateString) UnmarshalJSON(raw []byte) error {
	if len(raw) > 0 && (raw[0] == '"' || raw[0] == 'n') {
		return nil
	}
	return errGateType
}

const gateWriteFile = "write-file"

// The longest JSON spelling of "write-file" escapes every byte as \uXXXX.
const gateMaxTypeBytes = 2 + 6*len(gateWriteFile)

type gateType struct{ set, writeFile bool }

func (t *gateType) UnmarshalJSON(raw []byte) error {
	if len(raw) == 0 {
		return errGateType
	}
	switch raw[0] {
	case 'n':
		return nil
	case '"':
	default:
		return errGateType
	}
	t.set = true
	t.writeFile = len(raw) <= gateMaxTypeBytes && gateSpellsWriteFile(raw)
	return nil
}

// gateSpellsWriteFile reports whether raw, a JSON string literal, decodes to
// write-file. It decodes escapes in place rather than allocating a string.
// write-file is ASCII, so a raw byte or escaped code unit at or above 0x80
// can never match, whatever it decodes to: a non-ASCII rune, or U+FFFD for
// invalid UTF-8 and lone surrogates. Escapes encoding/json rejects are
// mismatches too.
func gateSpellsWriteFile(raw []byte) bool {
	if len(raw) < 2 || raw[0] != '"' || raw[len(raw)-1] != '"' {
		return false
	}
	body, j := raw[1:len(raw)-1], 0
	for i := 0; i < len(body); i++ {
		c := body[i]
		if c == '\\' {
			if i++; i == len(body) {
				return false
			}
			switch body[i] {
			case '"', '\\', '/':
				c = body[i]
			case 'b':
				c = '\b'
			case 'f':
				c = '\f'
			case 'n':
				c = '\n'
			case 'r':
				c = '\r'
			case 't':
				c = '\t'
			case 'u':
				r, ok := gateHex4(body[i+1:])
				if !ok || r >= utf8.RuneSelf {
					return false
				}
				c, i = byte(r), i+4
			default:
				return false
			}
		} else if c >= utf8.RuneSelf {
			return false
		}
		if j == len(gateWriteFile) || gateWriteFile[j] != c {
			return false
		}
		j++
	}
	return j == len(gateWriteFile)
}

// gateHex4 decodes the four hex digits of a \u escape.
func gateHex4(b []byte) (rune, bool) {
	if len(b) < 4 {
		return 0, false
	}
	var r rune
	for _, c := range b[:4] {
		switch {
		case '0' <= c && c <= '9':
			c -= '0'
		case 'a' <= c && c <= 'f':
			c -= 'a' - 10
		case 'A' <= c && c <= 'F':
			c -= 'A' - 10
		default:
			return 0, false
		}
		r = r<<4 | rune(c)
	}
	return r, true
}

type gateHash struct{ set, present bool }

func (h *gateHash) UnmarshalJSON(raw []byte) error {
	if len(raw) == 0 || raw[0] != '"' && raw[0] != 'n' {
		return errGateType
	}
	h.set, h.present = true, raw[0] == '"'
	return nil
}

// gateArrayEmpty reports whether an operations value resets the slice.
// raw is one complete value already validated by encoding/json.
func gateArrayEmpty(raw []byte) (bool, error) {
	if len(raw) == 0 {
		return false, errGateType
	}
	switch raw[0] {
	case 'n':
		return true, nil
	case '[':
		rest := bytes.TrimLeft(raw[1:], " \t\r\n")
		return len(rest) > 0 && rest[0] == ']', nil
	}
	return false, errGateType
}

// gateCount counts non-empty occurrences since the last reset.
type gateCount struct{ live int }

func (c *gateCount) UnmarshalJSON(raw []byte) error {
	empty, err := gateArrayEmpty(raw)
	if err != nil {
		return err
	}
	if empty {
		c.live = 0
	} else {
		c.live++
	}
	return nil
}

type gateOps struct {
	multi bool
	hit   bool     // single mode: the last occurrence on fresh elements
	n     int      // multi mode: the last occurrence's length
	bits  []uint64 // multi mode: per index, bit 2i write-file, 2i+1 hash
	src   gateReader
	dec   *json.Decoder // reads src; shared by every occurrence
	op    gateOp
}

func (g *gateOps) UnmarshalJSON(raw []byte) error {
	empty, err := gateArrayEmpty(raw)
	if err != nil {
		return err
	}
	if empty {
		g.hit, g.n, g.bits = false, 0, g.bits[:0]
		return nil
	}
	// raw is exactly one validated array, so after its closing bracket the
	// decoder is back at the top level, its buffer drained, ready for the
	// next occurrence. Any error aborts the whole decode.
	g.src.reset(raw)
	if g.dec == nil {
		g.dec = json.NewDecoder(&g.src)
	}
	dec := g.dec
	if _, err := dec.Token(); err != nil {
		return err
	}
	hit, n := false, 0
	for dec.More() {
		g.op = gateOp{}
		if err := dec.Decode(&g.op); err != nil {
			return err
		}
		if g.multi {
			g.merge(n, &g.op)
		} else {
			hit = hit || g.op.Type.writeFile && g.op.PreimageHash.present
		}
		n++
	}
	if _, err := dec.Token(); err != nil {
		return err
	}
	g.hit, g.n = hit, n
	return nil
}

// gateReader feeds one operations occurrence to the decoder without its
// insignificant whitespace. json.Decoder otherwise keeps whitespace it has
// skipped in its buffer until the next token arrives, so a long run between
// two small elements would grow the buffer. raw was validated by
// encoding/json, so tracking string state is enough: whitespace outside
// strings never separates two tokens that would then merge.
type gateReader struct {
	src           []byte
	inStr, escape bool
}

func (r *gateReader) reset(raw []byte) { *r = gateReader{src: raw} }

func (r *gateReader) Read(p []byte) (int, error) {
	n, i := 0, 0
	for ; i < len(r.src) && n < len(p); i++ {
		c := r.src[i]
		switch {
		case r.escape:
			r.escape = false
		case r.inStr:
			r.escape, r.inStr = c == '\\', c != '"'
		case c == '"':
			r.inStr = true
		case c == ' ', c == '\t', c == '\n', c == '\r':
			continue
		}
		p[n] = c
		n++
	}
	r.src = r.src[i:]
	if n == 0 && len(r.src) == 0 && len(p) > 0 {
		return 0, io.EOF
	}
	return n, nil
}

func (g *gateOps) merge(i int, op *gateOp) {
	w, s := i/32, uint(i%32)*2
	if w >= cap(g.bits) {
		grown := make([]uint64, len(g.bits), max(2*cap(g.bits), 64))
		copy(grown, g.bits)
		g.bits = grown
	}
	for len(g.bits) <= w {
		g.bits = append(g.bits, 0)
	}
	if op.Type.set {
		g.bits[w] = g.bits[w]&^(1<<s) | gateBit(op.Type.writeFile)<<s
	}
	if op.PreimageHash.set {
		g.bits[w] = g.bits[w]&^(2<<s) | gateBit(op.PreimageHash.present)<<(s+1)
	}
}

func (g *gateOps) gated() bool {
	if !g.multi {
		return g.hit
	}
	for w := 0; w*32 < g.n; w++ {
		x := g.bits[w] & (g.bits[w] >> 1) & 0x5555555555555555
		if rem := g.n - w*32; rem < 32 {
			x &= 1<<(2*uint(rem)) - 1
		}
		if x != 0 {
			return true
		}
	}
	return false
}

func gateBit(b bool) uint64 {
	if b {
		return 1
	}
	return 0
}
