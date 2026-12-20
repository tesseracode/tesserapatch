package recipereceipt

import (
	"crypto/sha256"
	"encoding/hex"
	"strconv"
	"unicode/utf8"
)

// Correction subject codes (ADR-024 A3/A9; GH #29).
const (
	// CodeSubjectAmbiguous is the correction reader's refusal for a
	// manifest the native loader may accept but whose selected entry is
	// not unique: duplicate decoded keys at any depth, a key the native
	// schema cannot spell (Go's case-insensitive field match), trailing
	// input, invalid UTF-8 or an entry that is not the current one.
	CodeSubjectAmbiguous Code = "subject-ambiguous"
	// CodeSubjectAbsent is a manifest that records no generation.
	CodeSubjectAbsent Code = "subject-absent"
)

// MaxSubjectJSONValues bounds the values the strict subject reader
// visits. It builds no tree, so the bound only limits work on a
// manifest that already passed the native loader.
const MaxSubjectJSONValues = 1 << 20

// Digest is a raw byte identity without a mode: an entry span.
type Digest struct {
	SHA256 string
	Length uint64
}

// DigestOf returns the raw SHA-256 and length of b.
func DigestOf(b []byte) Digest {
	sum := sha256.Sum256(b)
	return Digest{SHA256: hex.EncodeToString(sum[:]), Length: uint64(len(b))}
}

// Subject is the current entry of a patch-generations manifest, as the
// strict correction reader selected it.
type Subject struct {
	Manifest   Digest
	Entry      []byte // raw bytes from the entry's `{` through its `}`
	EntryRaw   Digest
	Index      int // zero-based position in generations
	Generation uint64
}

// manifestKey admits the native manifest's key spelling. The native
// schema has no map, so every legitimate key is a lowercase field name;
// anything else would bind case-insensitively to a field or be refused
// as unknown by the native loader.
func manifestKey(k string) bool {
	if k == "" {
		return false
	}
	for i := 0; i < len(k); i++ {
		c := k[i]
		if !(c >= 'a' && c <= 'z' || c >= '0' && c <= '9' || c == '_') {
			return false
		}
	}
	return true
}

// ReadSubject tokenizes the whole manifest and selects its current
// entry (ADR-024 A3). It never reserializes: the entry is the exact
// input span, excluding separators and surrounding whitespace. It does
// not replace the native loader; callers run that first and refuse
// what it refuses.
func ReadSubject(data []byte) (*Subject, error) {
	return readSubject(data, MaxFileBytes)
}

func (c *CommittedReader) ReadSubject(data []byte) (*Subject, error) {
	return readSubject(data, c.FileLimit())
}

func readSubject(data []byte, limit int64) (*Subject, error) {
	amb := func(format string, args ...any) error { return refuse(CodeSubjectAmbiguous, format, args...) }
	if int64(len(data)) > limit {
		return nil, refuse(CodeLimitExceeded, "manifest is %d bytes, cap %d", len(data), limit)
	}
	if !utf8.Valid(data) {
		return nil, amb("manifest is not valid UTF-8")
	}
	var (
		badKey          string
		haveBad         bool
		gens, current   []byte
		gensN, currentN int
		topObject       bool
		p               *parser
	)
	p = &parser{data: data, maxValues: MaxSubjectJSONValues}
	p.member = func(depth int, key string, raw []byte) {
		if !haveBad && !manifestKey(key) {
			badKey, haveBad = key, true
		}
		if depth != 0 {
			return
		}
		switch key {
		case "generations":
			gens, gensN = raw, gensN+1
		case "current_generation":
			current, currentN = raw, currentN+1
		}
	}
	p.skipWS()
	topObject = p.pos < len(data) && data[p.pos] == '{'
	if err := p.skip(0); err != nil {
		if p.maxValues > 0 && p.values > p.maxValues {
			return nil, refuse(CodeLimitExceeded, "manifest has more than %d values", MaxSubjectJSONValues)
		}
		return nil, &Refusal{Code: CodeSubjectAmbiguous, Exit: ExitPolicy, Detail: "manifest is not one strict JSON value", Err: err}
	}
	if err := p.end(); err != nil {
		return nil, &Refusal{Code: CodeSubjectAmbiguous, Exit: ExitPolicy, Detail: "trailing input after the manifest", Err: err}
	}
	switch {
	case !topObject:
		return nil, amb("manifest is not an object")
	case haveBad:
		return nil, amb("manifest key %q is not a native field spelling", badKey)
	case gensN != 1 || currentN != 1:
		return nil, amb("manifest must hold generations and current_generation exactly once")
	case len(gens) == 0 || gens[0] != '[':
		return nil, amb("generations is not an array")
	}
	// Element spans: the array was validated above, so this pass only
	// records where each element starts and ends.
	q := &parser{data: gens}
	var spans [][2]int
	if !q.open(']') {
		for {
			q.skipWS()
			start := q.pos
			if err := q.skip(1); err != nil {
				return nil, &Refusal{Code: CodeSubjectAmbiguous, Exit: ExitPolicy, Err: err}
			}
			spans = append(spans, [2]int{start, q.pos})
			more, err := q.next(']', "unterminated array", "expected , or ]")
			if err != nil {
				return nil, &Refusal{Code: CodeSubjectAmbiguous, Exit: ExitPolicy, Err: err}
			}
			if !more {
				break
			}
		}
	}
	if len(spans) == 0 {
		if string(current) != "0" {
			return nil, amb("empty generations require current_generation 0")
		}
		return nil, refuse(CodeSubjectAbsent, "manifest records no generation")
	}
	last := spans[len(spans)-1]
	entry := gens[last[0]:last[1]]
	if entry[0] != '{' || entry[len(entry)-1] != '}' {
		return nil, amb("the current entry is not an object")
	}
	var genRaw []byte
	genN := 0
	e := &parser{data: entry}
	e.member = func(depth int, key string, raw []byte) {
		if depth == 0 && key == "generation" {
			genRaw, genN = raw, genN+1
		}
	}
	if err := e.skip(0); err != nil || e.end() != nil {
		return nil, amb("the current entry does not re-tokenize alone")
	}
	want := strconv.Itoa(len(spans))
	if genN != 1 || string(genRaw) != want || string(current) != want {
		return nil, amb("the last entry is not unambiguously generation %s, the current_generation", want)
	}
	n, _ := strconv.ParseUint(want, 10, 64)
	return &Subject{
		Manifest:   DigestOf(data),
		Entry:      entry,
		EntryRaw:   DigestOf(entry),
		Index:      len(spans) - 1,
		Generation: n,
	}, nil
}
