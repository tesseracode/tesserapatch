package recipeassess

import (
	"bytes"
	"encoding/json"
	"errors"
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
// Peak memory: O(1) per operation when at most one non-empty operations
// occurrence follows the last reset (the normal shape). Otherwise two bits
// per element index are kept, the information a single forward pass needs.
// The streaming decoder buffers one element at a time, so its buffer is
// bounded by the largest element, never by the operation count.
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
	t.set, t.writeFile = true, false
	if len(raw) > gateMaxTypeBytes {
		return nil
	}
	if bytes.IndexByte(raw, '\\') < 0 {
		// Unescaped: decoding can only change invalid UTF-8, which never
		// spells write-file.
		t.writeFile = string(raw[1:len(raw)-1]) == gateWriteFile
		return nil
	}
	var s string
	if err := json.Unmarshal(raw, &s); err != nil {
		return err
	}
	t.writeFile = s == gateWriteFile
	return nil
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
	dec := json.NewDecoder(bytes.NewReader(raw))
	if _, err := dec.Token(); err != nil {
		return err
	}
	hit, n := false, 0
	var op gateOp
	for dec.More() {
		op = gateOp{}
		if err := dec.Decode(&op); err != nil {
			return err
		}
		if g.multi {
			g.merge(n, &op)
		} else {
			hit = hit || op.Type.writeFile && op.PreimageHash.present
		}
		n++
	}
	if _, err := dec.Token(); err != nil {
		return err
	}
	g.hit, g.n = hit, n
	return nil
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
