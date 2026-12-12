package recipereceipt

import (
	"bytes"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"unicode/utf16"
	"unicode/utf8"
)

// ValueKind is the kind of a JSON Value.
type ValueKind uint8

// JSON value kinds. Numbers are restricted to non-negative integers.
const (
	KindNull ValueKind = iota
	KindBool
	KindNumber
	KindString
	KindArray
	KindObject
)

// Member is one object member. Object members keep their decoded order;
// the canonical encoder sorts them.
type Member struct {
	Key   string
	Value Value
}

// Value is a JSON value restricted to what ADR-024 A3's canonical
// encoding can represent.
type Value struct {
	Kind    ValueKind
	Bool    bool
	Number  uint64
	String  string
	Array   []Value
	Members []Member

	// numText is the raw number token as decoded; empty for built values.
	numText string
}

// Null, BoolValue, Uint, Str, Arr and Obj build Values.
func Null() Value              { return Value{Kind: KindNull} }
func BoolValue(b bool) Value   { return Value{Kind: KindBool, Bool: b} }
func Uint(n uint64) Value      { return Value{Kind: KindNumber, Number: n} }
func Str(s string) Value       { return Value{Kind: KindString, String: s} }
func Arr(items ...Value) Value { return Value{Kind: KindArray, Array: append([]Value{}, items...)} }
func Obj(members ...Member) Value {
	return Value{Kind: KindObject, Members: append([]Member{}, members...)}
}

// M builds a Member.
func M(key string, v Value) Member { return Member{Key: key, Value: v} }

// Get returns the named member of an object value.
func (v Value) Get(key string) (Value, bool) {
	for _, m := range v.Members {
		if m.Key == key {
			return m.Value, true
		}
	}
	return Value{}, false
}

const maxJSONDepth = 32

// MaxStrictJSONValues caps the JSON values (objects, arrays and scalars,
// counted once each, object keys not counted) ParseStrict materializes.
// It is the value count of the largest well-formed A3 recipe receipt
// envelope, receipt_id included: 57 fixed values plus 14 per
// sha256-match proof row (the largest row) at MaxOperations rows. Such
// an envelope does not even fit in MaxReceiptFileBytes, so no
// legitimate receipt reaches the cap, while a 1 MiB image of tiny
// values is refused after at most this many nodes instead of building
// a tree of up to half a million (A7.4; GH #19 N2).
const MaxStrictJSONValues = 57 + 14*MaxOperations

var errJSON = errors.New("invalid JSON")

// ParseStrict tokenizes exactly one JSON value through EOF. It rejects
// invalid UTF-8, unpaired surrogate escapes, raw control characters in
// strings, duplicate decoded object keys at any depth (escape-spelled
// duplicates included), non-integer or negative numbers when integers
// are later required (numbers are kept as raw tokens here), any
// trailing data, and more than MaxStrictJSONValues values.
//
// It parses in two passes. The first validates everything but
// duplicate keys without allocating a node, counts values against the
// cap and records each container's item count; the second builds the
// tree with every slice and map allocated at its exact size. So a
// refused input allocates at most 4 bytes per container, and a parsed
// one at most MaxStrictJSONValues nodes (about 100 bytes each), its
// string and number bytes (no more than the input) and one key index
// per object larger than 16 members. A caller parsing a schema other
// than the A3 receipt must first confirm that its largest legitimate
// image fits the cap. Errors from the first pass (syntax, depth, cap,
// trailing data) are reported before duplicate keys.
func ParseStrict(data []byte) (Value, error) {
	if !utf8.Valid(data) {
		return Value{}, fmt.Errorf("%w: invalid UTF-8", errJSON)
	}
	p := &parser{data: data, maxValues: MaxStrictJSONValues, record: true}
	p.sizes = make([]int32, 0, min(MaxStrictJSONValues, len(data)/2+1))
	p.skipWS()
	if err := p.skip(0); err != nil {
		return Value{}, err
	}
	if err := p.end(); err != nil {
		return Value{}, err
	}
	p.pos, p.record = 0, false
	p.skipWS()
	v, err := p.value(0)
	if err != nil {
		return Value{}, err
	}
	return v, p.end()
}

type parser struct {
	data []byte
	pos  int

	// ParseStrict's first pass counts values against maxValues (0: no
	// cap) and, when record is set, appends each container's item count
	// to sizes in preorder; the second pass consumes them at cursor.
	values    int
	maxValues int
	record    bool
	sizes     []int32
	cursor    int

	// When visiting members, skip also checks decoded key uniqueness at
	// every depth, without building a Value tree.
	member func(depth int, key string, raw []byte)
}

// reserve starts a container's size record in the first pass; -1 when
// not recording.
func (p *parser) reserve() int {
	if !p.record {
		return -1
	}
	p.sizes = append(p.sizes, 0)
	return len(p.sizes) - 1
}

func (p *parser) setSize(slot, n int) {
	if slot >= 0 {
		p.sizes[slot] = int32(n)
	}
}

// size returns the next container's recorded item count (second pass).
func (p *parser) size() int {
	n := int(p.sizes[p.cursor])
	p.cursor++
	return n
}

func (p *parser) fail(msg string) error {
	return fmt.Errorf("%w: %s at byte %d", errJSON, msg, p.pos)
}

// end requires only whitespace after the value.
func (p *parser) end() error {
	p.skipWS()
	if p.pos != len(p.data) {
		return fmt.Errorf("%w: trailing data at byte %d", errJSON, p.pos)
	}
	return nil
}

func (p *parser) skipWS() {
	for p.pos < len(p.data) {
		switch p.data[p.pos] {
		case ' ', '\t', '\n', '\r':
			p.pos++
		default:
			return
		}
	}
}

// expect requires byte c (after whitespace) and consumes it.
func (p *parser) expect(c byte, msg string) error {
	p.skipWS()
	if p.pos >= len(p.data) || p.data[p.pos] != c {
		return p.fail(msg)
	}
	p.pos++
	return nil
}

// next reports whether a container continues after an item: it consumes
// "," (true) or the closing byte (false).
func (p *parser) next(closing byte, unterminated, expected string) (bool, error) {
	p.skipWS()
	if p.pos >= len(p.data) {
		return false, p.fail(unterminated)
	}
	switch p.data[p.pos] {
	case ',':
		p.pos++
		return true, nil
	case closing:
		p.pos++
		return false, nil
	default:
		return false, p.fail(expected)
	}
}

// open consumes the opening byte of a container and reports whether it
// is empty, consuming the closing byte if so.
func (p *parser) open(closing byte) bool {
	p.pos++
	p.skipWS()
	if p.pos < len(p.data) && p.data[p.pos] == closing {
		p.pos++
		return true
	}
	return false
}

// enter applies the depth and end-of-input checks every value starts
// with.
func (p *parser) enter(depth int) error {
	if depth > maxJSONDepth {
		return p.fail("nesting too deep")
	}
	if p.pos >= len(p.data) {
		return p.fail("unexpected end")
	}
	return nil
}

// value builds one value; ParseStrict's first pass has already
// validated it with skip.
func (p *parser) value(depth int) (Value, error) {
	if err := p.enter(depth); err != nil {
		return Value{}, err
	}
	switch c := p.data[p.pos]; {
	case c == '{':
		return p.object(depth)
	case c == '[':
		return p.array(depth)
	case c == '"':
		s, err := p.str()
		return Str(s), err
	case c == 't':
		return BoolValue(true), p.literal("true")
	case c == 'f':
		return BoolValue(false), p.literal("false")
	case c == 'n':
		return Null(), p.literal("null")
	case c == '-' || (c >= '0' && c <= '9'):
		start, err := p.scanNumber()
		if err != nil {
			return Value{}, err
		}
		text := string(p.data[start:p.pos])
		v := Value{Kind: KindNumber, numText: text}
		if n, err := strconv.ParseUint(text, 10, 64); err == nil {
			v.Number = n
		}
		return v, nil
	default:
		return Value{}, p.fail("unexpected character")
	}
}

// skip validates one value exactly as value would (depth, syntax,
// strings, numbers) without building a tree. It allocates only when
// recording container sizes or checking keys for a member visitor.
func (p *parser) skip(depth int) error {
	if err := p.enter(depth); err != nil {
		return err
	}
	if p.values++; p.maxValues > 0 && p.values > p.maxValues {
		return p.fail(fmt.Sprintf("more than %d values", p.maxValues))
	}
	switch c := p.data[p.pos]; {
	case c == '{':
		slot := p.reserve()
		if p.open('}') {
			return nil
		}
		var seen map[string]struct{}
		if p.member != nil {
			seen = make(map[string]struct{})
		}
		for n := 1; ; n++ {
			token, err := p.key()
			if err != nil {
				return err
			}
			var key string
			if seen != nil {
				key = token.String()
				if _, exists := seen[key]; exists {
					return p.fail("duplicate object key")
				}
				seen[key] = struct{}{}
			}
			start := p.pos
			if err := p.skip(depth + 1); err != nil {
				return err
			}
			if p.member != nil {
				p.member(depth, key, p.data[start:p.pos])
			}
			if more, err := p.next('}', "unterminated object", "expected , or }"); err != nil || !more {
				p.setSize(slot, n)
				return err
			}
		}
	case c == '[':
		slot := p.reserve()
		if p.open(']') {
			return nil
		}
		for n := 1; ; n++ {
			p.skipWS()
			if err := p.skip(depth + 1); err != nil {
				return err
			}
			if more, err := p.next(']', "unterminated array", "expected , or ]"); err != nil || !more {
				p.setSize(slot, n)
				return err
			}
		}
	case c == '"':
		_, err := p.scanString()
		return err
	case c == 't':
		return p.literal("true")
	case c == 'f':
		return p.literal("false")
	case c == 'n':
		return p.literal("null")
	case c == '-' || (c >= '0' && c <= '9'):
		_, err := p.scanNumber()
		return err
	default:
		return p.fail("unexpected character")
	}
}

// key scans an object key and its colon, leaving p.pos at the value.
func (p *parser) key() (strToken, error) {
	p.skipWS()
	if p.pos >= len(p.data) || p.data[p.pos] != '"' {
		return strToken{}, p.fail("expected object key")
	}
	key, err := p.scanString()
	if err != nil {
		return strToken{}, err
	}
	if err := p.expect(':', "expected :"); err != nil {
		return strToken{}, err
	}
	p.skipWS()
	return key, nil
}

func (p *parser) literal(word string) error {
	if !bytes.HasPrefix(p.data[p.pos:], []byte(word)) {
		return p.fail("invalid literal")
	}
	p.pos += len(word)
	return nil
}

// scanNumber validates a JSON number token and returns its start.
func (p *parser) scanNumber() (int, error) {
	start := p.pos
	if p.data[p.pos] == '-' {
		p.pos++
	}
	digits := func() int {
		n := 0
		for p.pos < len(p.data) && p.data[p.pos] >= '0' && p.data[p.pos] <= '9' {
			p.pos++
			n++
		}
		return n
	}
	intStart := p.pos
	if digits() == 0 {
		return 0, p.fail("invalid number")
	}
	if p.data[intStart] == '0' && p.pos-intStart > 1 {
		return 0, p.fail("leading zero")
	}
	if p.pos < len(p.data) && p.data[p.pos] == '.' {
		p.pos++
		if digits() == 0 {
			return 0, p.fail("invalid fraction")
		}
	}
	if p.pos < len(p.data) && (p.data[p.pos] == 'e' || p.data[p.pos] == 'E') {
		p.pos++
		if p.pos < len(p.data) && (p.data[p.pos] == '+' || p.data[p.pos] == '-') {
			p.pos++
		}
		if digits() == 0 {
			return 0, p.fail("invalid exponent")
		}
	}
	return start, nil
}

// isCanonicalUint reports whether a decoded number is a plain
// non-negative integer token that fits uint64.
func (v Value) isCanonicalUint() bool {
	if v.Kind != KindNumber {
		return false
	}
	if v.numText == "" {
		return true
	}
	var digits [20]byte
	return v.numText == string(strconv.AppendUint(digits[:0], v.Number, 10))
}

// strToken is a validated string token: its body (between the quotes,
// still escaped), its decoded length in bytes and whether it has
// escapes.
type strToken struct {
	body    []byte
	decoded int
	escaped bool
}

// scanString validates the string token at p.pos (its opening quote)
// and moves past it. It allocates nothing.
func (p *parser) scanString() (strToken, error) {
	p.pos++ // opening quote
	start, n, escaped := p.pos, 0, false
	for {
		if p.pos >= len(p.data) {
			return strToken{}, p.fail("unterminated string")
		}
		c := p.data[p.pos]
		switch {
		case c == '"':
			p.pos++
			return strToken{body: p.data[start : p.pos-1], decoded: n, escaped: escaped}, nil
		case c < 0x20:
			return strToken{}, p.fail("raw control character in string")
		case c == '\\':
			escaped = true
			p.pos++
			if p.pos >= len(p.data) {
				return strToken{}, p.fail("unterminated escape")
			}
			e := p.data[p.pos]
			p.pos++
			switch e {
			case '"', '\\', '/', 'b', 'f', 'n', 'r', 't':
				n++
			case 'u':
				r, err := p.hex4()
				if err != nil {
					return strToken{}, err
				}
				if utf16.IsSurrogate(r) {
					if r >= 0xDC00 || !bytes.HasPrefix(p.data[p.pos:], []byte(`\u`)) {
						return strToken{}, p.fail("unpaired surrogate escape")
					}
					p.pos += 2
					r2, err := p.hex4()
					if err != nil {
						return strToken{}, err
					}
					if r2 < 0xDC00 || r2 > 0xDFFF {
						return strToken{}, p.fail("unpaired surrogate escape")
					}
					r = utf16.DecodeRune(r, r2)
				}
				n += utf8.RuneLen(r)
			default:
				return strToken{}, p.fail("invalid escape")
			}
		default:
			n++
			p.pos++
		}
	}
}

// walk calls emit for each decoded piece of a validated token: a raw
// run (r < 0) or one decoded rune.
func (t strToken) walk(emit func(run []byte, r rune)) {
	b := t.body
	for i := 0; i < len(b); {
		j := i
		for j < len(b) && b[j] != '\\' {
			j++
		}
		if j > i {
			emit(b[i:j], -1)
		}
		if j == len(b) {
			return
		}
		e := b[j+1]
		i = j + 2
		switch e {
		case 'b':
			emit(nil, '\b')
		case 'f':
			emit(nil, '\f')
		case 'n':
			emit(nil, '\n')
		case 'r':
			emit(nil, '\r')
		case 't':
			emit(nil, '\t')
		case 'u':
			r := hexValue(b[i : i+4])
			i += 4
			if utf16.IsSurrogate(r) {
				r = utf16.DecodeRune(r, hexValue(b[i+2:i+6]))
				i += 6
			}
			emit(nil, r)
		default: // '"', '\\', '/'
			emit(nil, rune(e))
		}
	}
}

// String decodes the token, allocating exactly its decoded length.
func (t strToken) String() string {
	if !t.escaped {
		return string(t.body)
	}
	var b strings.Builder
	b.Grow(t.decoded)
	t.walk(func(run []byte, r rune) {
		if r < 0 {
			b.Write(run)
		} else {
			b.WriteRune(r)
		}
	})
	return b.String()
}

// equal reports whether the token decodes to s, without allocating.
func (t strToken) equal(s string) bool {
	if !t.escaped {
		return string(t.body) == s
	}
	if t.decoded != len(s) {
		return false
	}
	var enc [utf8.UTFMax]byte
	i, ok := 0, true
	t.walk(func(run []byte, r rune) {
		if r >= 0 {
			run = enc[:utf8.EncodeRune(enc[:], r)]
		}
		if ok && string(run) != s[i:i+len(run)] {
			ok = false
		}
		i += len(run)
	})
	return ok
}

func (p *parser) str() (string, error) {
	t, err := p.scanString()
	if err != nil {
		return "", err
	}
	return t.String(), nil
}

func hexDigit(c byte) (rune, bool) {
	switch {
	case c >= '0' && c <= '9':
		return rune(c - '0'), true
	case c >= 'a' && c <= 'f':
		return rune(c-'a') + 10, true
	case c >= 'A' && c <= 'F':
		return rune(c-'A') + 10, true
	}
	return 0, false
}

// hexValue decodes four already validated hex digits.
func hexValue(b []byte) rune {
	var r rune
	for _, c := range b[:4] {
		d, _ := hexDigit(c)
		r = r<<4 | d
	}
	return r
}

func (p *parser) hex4() (rune, error) {
	if p.pos+4 > len(p.data) {
		return 0, p.fail("short unicode escape")
	}
	for _, c := range p.data[p.pos : p.pos+4] {
		if _, ok := hexDigit(c); !ok {
			return 0, p.fail("invalid unicode escape")
		}
	}
	r := hexValue(p.data[p.pos:])
	p.pos += 4
	return r, nil
}

func (p *parser) array(depth int) (Value, error) {
	v := Value{Kind: KindArray, Array: make([]Value, 0, p.size())}
	if p.open(']') {
		return v, nil
	}
	for {
		p.skipWS()
		item, err := p.value(depth + 1)
		if err != nil {
			return Value{}, err
		}
		v.Array = append(v.Array, item)
		if more, err := p.next(']', "unterminated array", "expected , or ]"); err != nil || !more {
			if err != nil {
				return Value{}, err
			}
			return v, nil
		}
	}
}

// smallObject is the member count up to which duplicate keys are found
// by a linear scan; larger objects index their keys in a map.
const smallObject = 16

func (p *parser) object(depth int) (Value, error) {
	n := p.size()
	v := Value{Kind: KindObject, Members: make([]Member, 0, n)}
	if p.open('}') {
		return v, nil
	}
	var seen map[string]bool
	if n > smallObject {
		seen = make(map[string]bool, n)
	}
	for {
		p.skipWS()
		if p.pos >= len(p.data) || p.data[p.pos] != '"' {
			return Value{}, p.fail("expected object key")
		}
		key, err := p.str()
		if err != nil {
			return Value{}, err
		}
		dup := seen[key]
		if seen == nil {
			for _, m := range v.Members {
				dup = dup || m.Key == key
			}
		}
		if dup {
			return Value{}, p.fail(fmt.Sprintf("duplicate key %q", key))
		}
		if seen != nil {
			seen[key] = true
		}
		if err := p.expect(':', "expected :"); err != nil {
			return Value{}, err
		}
		p.skipWS()
		item, err := p.value(depth + 1)
		if err != nil {
			return Value{}, err
		}
		v.Members = append(v.Members, Member{Key: key, Value: item})
		if more, err := p.next('}', "unterminated object", "expected , or }"); err != nil || !more {
			if err != nil {
				return Value{}, err
			}
			return v, nil
		}
	}
}

// Canonical encodes v under ADR-024 A3: compact UTF-8, object keys
// sorted by UTF-8 byte order, non-negative integer numbers only, and Go
// encoding/json's default string escaping (HTML escaping included).
// Null is encodable, but the receipt decoder never accepts it.
func Canonical(v Value) ([]byte, error) {
	var buf bytes.Buffer
	if err := writeCanonical(&buf, v); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func writeCanonical(buf *bytes.Buffer, v Value) error {
	switch v.Kind {
	case KindNull:
		buf.WriteString("null")
	case KindBool:
		if v.Bool {
			buf.WriteString("true")
		} else {
			buf.WriteString("false")
		}
	case KindNumber:
		if !v.isCanonicalUint() {
			return fmt.Errorf("canonical: number %q is not a non-negative integer", v.numText)
		}
		var digits [20]byte
		buf.Write(strconv.AppendUint(digits[:0], v.Number, 10))
	case KindString:
		return writeCanonicalString(buf, v.String)
	case KindArray:
		buf.WriteByte('[')
		for i, item := range v.Array {
			if i > 0 {
				buf.WriteByte(',')
			}
			if err := writeCanonical(buf, item); err != nil {
				return err
			}
		}
		buf.WriteByte(']')
	case KindObject:
		// Sort member indices, on the stack for small objects, so
		// encoding allocates no per-object copy of the members.
		var small [smallObject]int
		order := small[:0]
		if len(v.Members) > smallObject {
			order = make([]int, 0, len(v.Members))
		}
		for i := range v.Members {
			order = append(order, i)
		}
		slices.SortFunc(order, func(a, b int) int { return strings.Compare(v.Members[a].Key, v.Members[b].Key) })
		buf.WriteByte('{')
		for i, idx := range order {
			m := v.Members[idx]
			if i > 0 {
				if v.Members[order[i-1]].Key == m.Key {
					return fmt.Errorf("canonical: duplicate key %q", m.Key)
				}
				buf.WriteByte(',')
			}
			if err := writeCanonicalString(buf, m.Key); err != nil {
				return err
			}
			buf.WriteByte(':')
			if err := writeCanonical(buf, m.Value); err != nil {
				return err
			}
		}
		buf.WriteByte('}')
	default:
		return fmt.Errorf("canonical: unknown value kind %d", v.Kind)
	}
	return nil
}

const lowerHex = "0123456789abcdef"

// writeCanonicalString pins A3's escape table rather than relying on
// the running Go version's encoding/json.
func writeCanonicalString(buf *bytes.Buffer, s string) error {
	if !utf8.ValidString(s) {
		return errors.New("canonical: invalid UTF-8 string")
	}
	buf.WriteByte('"')
	for _, r := range s {
		switch r {
		case '"':
			buf.WriteString(`\"`)
		case '\\':
			buf.WriteString(`\\`)
		case '\b':
			buf.WriteString(`\b`)
		case '\f':
			buf.WriteString(`\f`)
		case '\n':
			buf.WriteString(`\n`)
		case '\r':
			buf.WriteString(`\r`)
		case '\t':
			buf.WriteString(`\t`)
		case '<', '>', '&', '\u2028', '\u2029':
			buf.WriteString(`\u`)
			for shift := 12; shift >= 0; shift -= 4 {
				buf.WriteByte(lowerHex[(r>>shift)&0xf])
			}
		default:
			if r < 0x20 {
				buf.WriteString(`\u00`)
				buf.WriteByte(lowerHex[r>>4])
				buf.WriteByte(lowerHex[r&0xf])
				continue
			}
			buf.WriteRune(r)
		}
	}
	buf.WriteByte('"')
	return nil
}
