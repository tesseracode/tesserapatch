package recipereceipt

import (
	"bytes"
	"errors"
	"fmt"
	"sort"
	"strconv"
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

var errJSON = errors.New("invalid JSON")

// errTooManyOperations reports the recipe operations array reaching
// MaxOperations+1 items while tokenizing (parseRecipe).
var errTooManyOperations = errors.New("too many operations")

// ParseStrict tokenizes exactly one JSON value through EOF. It rejects
// invalid UTF-8, unpaired surrogate escapes, raw control characters in
// strings, duplicate decoded object keys at any depth (escape-spelled
// duplicates included), non-integer or negative numbers when integers
// are later required (numbers are kept as raw tokens here), and any
// trailing data.
func ParseStrict(data []byte) (Value, error) {
	if !utf8.Valid(data) {
		return Value{}, fmt.Errorf("%w: invalid UTF-8", errJSON)
	}
	return (&parser{data: data}).parse()
}

// parseRecipe is ParseStrict with the A7.4 operation cap enforced while
// tokenizing: the top-level "operations" array is refused with
// errTooManyOperations on its MaxOperations+1st item, before that item
// is parsed. Because tokenizing stops there, a syntax error after that
// item is not reported; one before it is.
func parseRecipe(data []byte) (Value, error) {
	if !utf8.Valid(data) {
		return Value{}, fmt.Errorf("%w: invalid UTF-8", errJSON)
	}
	return (&parser{data: data, capOps: true}).parse()
}

func (p *parser) parse() (Value, error) {
	p.skipWS()
	v, err := p.value(0)
	if err != nil {
		return Value{}, err
	}
	p.skipWS()
	if p.pos != len(p.data) {
		return Value{}, fmt.Errorf("%w: trailing data at byte %d", errJSON, p.pos)
	}
	return v, nil
}

type parser struct {
	data    []byte
	pos     int
	capOps  bool // cap the top-level "operations" array (parseRecipe)
	nextCap int  // item cap for the array value parsed next; 0: none
}

func (p *parser) fail(msg string) error {
	return fmt.Errorf("%w: %s at byte %d", errJSON, msg, p.pos)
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

func (p *parser) value(depth int) (Value, error) {
	limit := p.nextCap
	p.nextCap = 0
	if depth > maxJSONDepth {
		return Value{}, p.fail("nesting too deep")
	}
	if p.pos >= len(p.data) {
		return Value{}, p.fail("unexpected end")
	}
	switch c := p.data[p.pos]; {
	case c == '{':
		return p.object(depth)
	case c == '[':
		return p.array(depth, limit)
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
		return p.number()
	default:
		return Value{}, p.fail("unexpected character")
	}
}

func (p *parser) literal(word string) error {
	if !bytes.HasPrefix(p.data[p.pos:], []byte(word)) {
		return p.fail("invalid literal")
	}
	p.pos += len(word)
	return nil
}

func (p *parser) number() (Value, error) {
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
		return Value{}, p.fail("invalid number")
	}
	if p.data[intStart] == '0' && p.pos-intStart > 1 {
		return Value{}, p.fail("leading zero")
	}
	if p.pos < len(p.data) && p.data[p.pos] == '.' {
		p.pos++
		if digits() == 0 {
			return Value{}, p.fail("invalid fraction")
		}
	}
	if p.pos < len(p.data) && (p.data[p.pos] == 'e' || p.data[p.pos] == 'E') {
		p.pos++
		if p.pos < len(p.data) && (p.data[p.pos] == '+' || p.data[p.pos] == '-') {
			p.pos++
		}
		if digits() == 0 {
			return Value{}, p.fail("invalid exponent")
		}
	}
	text := string(p.data[start:p.pos])
	v := Value{Kind: KindNumber, numText: text}
	if n, err := strconv.ParseUint(text, 10, 64); err == nil {
		v.Number = n
	}
	return v, nil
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
	return v.numText == strconv.FormatUint(v.Number, 10)
}

func (p *parser) str() (string, error) {
	p.pos++ // opening quote
	var out []byte
	for {
		if p.pos >= len(p.data) {
			return "", p.fail("unterminated string")
		}
		c := p.data[p.pos]
		switch {
		case c == '"':
			p.pos++
			return string(out), nil
		case c < 0x20:
			return "", p.fail("raw control character in string")
		case c == '\\':
			p.pos++
			if p.pos >= len(p.data) {
				return "", p.fail("unterminated escape")
			}
			e := p.data[p.pos]
			p.pos++
			switch e {
			case '"', '\\', '/':
				out = append(out, e)
			case 'b':
				out = append(out, '\b')
			case 'f':
				out = append(out, '\f')
			case 'n':
				out = append(out, '\n')
			case 'r':
				out = append(out, '\r')
			case 't':
				out = append(out, '\t')
			case 'u':
				r, err := p.hex4()
				if err != nil {
					return "", err
				}
				if utf16.IsSurrogate(r) {
					if r >= 0xDC00 || !bytes.HasPrefix(p.data[p.pos:], []byte(`\u`)) {
						return "", p.fail("unpaired surrogate escape")
					}
					p.pos += 2
					r2, err := p.hex4()
					if err != nil {
						return "", err
					}
					if r2 < 0xDC00 || r2 > 0xDFFF {
						return "", p.fail("unpaired surrogate escape")
					}
					r = utf16.DecodeRune(r, r2)
				}
				out = utf8.AppendRune(out, r)
			default:
				return "", p.fail("invalid escape")
			}
		default:
			out = append(out, c)
			p.pos++
		}
	}
}

func (p *parser) hex4() (rune, error) {
	if p.pos+4 > len(p.data) {
		return 0, p.fail("short unicode escape")
	}
	n, err := strconv.ParseUint(string(p.data[p.pos:p.pos+4]), 16, 32)
	if err != nil {
		return 0, p.fail("invalid unicode escape")
	}
	p.pos += 4
	return rune(n), nil
}

func (p *parser) array(depth, limit int) (Value, error) {
	p.pos++
	v := Value{Kind: KindArray, Array: []Value{}}
	p.skipWS()
	if p.pos < len(p.data) && p.data[p.pos] == ']' {
		p.pos++
		return v, nil
	}
	for {
		p.skipWS()
		if limit > 0 && len(v.Array) == limit {
			return Value{}, errTooManyOperations
		}
		item, err := p.value(depth + 1)
		if err != nil {
			return Value{}, err
		}
		v.Array = append(v.Array, item)
		p.skipWS()
		if p.pos >= len(p.data) {
			return Value{}, p.fail("unterminated array")
		}
		switch p.data[p.pos] {
		case ',':
			p.pos++
		case ']':
			p.pos++
			return v, nil
		default:
			return Value{}, p.fail("expected , or ]")
		}
	}
}

func (p *parser) object(depth int) (Value, error) {
	p.pos++
	v := Value{Kind: KindObject, Members: []Member{}}
	seen := map[string]bool{}
	p.skipWS()
	if p.pos < len(p.data) && p.data[p.pos] == '}' {
		p.pos++
		return v, nil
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
		if seen[key] {
			return Value{}, p.fail(fmt.Sprintf("duplicate key %q", key))
		}
		seen[key] = true
		p.skipWS()
		if p.pos >= len(p.data) || p.data[p.pos] != ':' {
			return Value{}, p.fail("expected :")
		}
		p.pos++
		p.skipWS()
		if p.capOps && depth == 0 && key == "operations" {
			p.nextCap = MaxOperations
		}
		item, err := p.value(depth + 1)
		if err != nil {
			return Value{}, err
		}
		v.Members = append(v.Members, Member{Key: key, Value: item})
		p.skipWS()
		if p.pos >= len(p.data) {
			return Value{}, p.fail("unterminated object")
		}
		switch p.data[p.pos] {
		case ',':
			p.pos++
		case '}':
			p.pos++
			return v, nil
		default:
			return Value{}, p.fail("expected , or }")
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
		buf.WriteString(strconv.FormatUint(v.Number, 10))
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
		members := append([]Member{}, v.Members...)
		sort.Slice(members, func(i, j int) bool { return members[i].Key < members[j].Key })
		buf.WriteByte('{')
		for i, m := range members {
			if i > 0 {
				if members[i-1].Key == m.Key {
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
			fmt.Fprintf(buf, `\u%04x`, r)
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
