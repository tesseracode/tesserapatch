package bindingcorrect

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"

	rr "github.com/tesseracode/tesserapatch/internal/recipereceipt"
)

const (
	EffectRequestV1     = "tpatch/effect-request/v1"
	EffectReportV1      = "tpatch/effect-report/v1"
	EffectObservationV1 = "tpatch/effect-observation/v1"
)

// Public names preserve the exact v1 E2 record layout.
type EffectPlan = behaviorPlan
type EffectKey = effectKey
type EffectObservable = observable
type EffectObligation = effectObligation
type EffectRetirement = retirementReview
type EffectCheck = behaviorCheck
type EffectRun = behaviorRun
type EffectControl = brokenControl
type EffectArtifact = behaviorArtifact
type EffectObservation = behaviorObservation

// Marshal with encoding/json.Marshal. Record outcomes are supplied by
// the observer, never filled in by the planner.
type EffectResult struct {
	Schema string
	Record EffectObservation
}

func NewEffectArtifact(data []byte) EffectArtifact {
	return EffectArtifact{data, rr.DigestOf(data)}
}

// plan takes no runs. reproduce takes all E2 runs; check additionally
// requires Child for B1. Optional Variants on plan and B1 reproduce
// are local commit IDs in caller order, not submitted observations.
type EffectRequest struct {
	Schema, Stage, Pin string
	Plan               EffectPlan
	Consumed           *EffectObservable
	Variants           []string
	Runs               []EffectRun
	Child              *EffectRun
}

type EffectTarget struct{ Commit, Tree string }
type EffectVariant struct {
	Commit, Tree string
	Delta        rr.Digest
}
type EffectReport struct {
	Schema, Stage         string
	Original, Candidate   EffectTarget
	Structural, Scope     rr.Digest
	Checks                []EffectCheck
	Variants              []EffectVariant
	Evidence, ChildScope  rr.Digest
	ChildCheck            *EffectCheck
	Binding               rr.Digest
	Contradicted, Unknown []string
}

// Bound arrays before decoding into large structs (even null elements
// allocate a complete run). The wire format has no arrays of arrays.
func boundedExchange(raw []byte) bool {
	d := json.NewDecoder(bytes.NewReader(raw))
	var stack [16]json.Delim
	depth, left := 0, 8*maxBehaviorChecks
	for {
		tok, err := d.Token()
		if err != nil {
			return err == io.EOF && depth == 0
		}
		delim, _ := tok.(json.Delim)
		if delim == ']' || delim == '}' {
			depth--
			continue
		}
		if depth > 0 && stack[depth-1] == '[' {
			left--
			if left < 0 {
				return false
			}
		}
		if delim == '[' || delim == '{' {
			if depth == len(stack) {
				return false
			}
			stack[depth] = delim
			depth++
		}
	}
}

func decodeExchange(raw []byte) (EffectRequest, error) {
	var q EffectRequest
	invalid := errors.New("invalid or noncanonical effect request")
	if len(raw) == 0 || len(raw) > rr.MaxFileBytes || !boundedExchange(raw) {
		return q, invalid
	}
	if err := json.Unmarshal(raw, &q); err != nil {
		return q, invalid
	}
	// Exact re-encoding excludes duplicate, omitted, case-folded and unknown
	// keys, invalid Unicode, alternate base64 and trailing input.
	canonical, err := json.Marshal(q)
	if err != nil || !bytes.Equal(raw, canonical) || q.Schema != EffectRequestV1 ||
		!(isFullOID(q.Pin, 40) || isFullOID(q.Pin, 64)) || !q.Plan.bounded() ||
		(q.Consumed != nil) != (q.Plan.Child != "") || q.Consumed != nil && !q.Consumed.valid() ||
		len(q.Runs) > maxBehaviorChecks || len(q.Variants) > 2*maxBehaviorChecks ||
		q.Variants != nil && len(q.Variants) == 0 {
		return q, invalid
	}
	switch q.Stage {
	case "plan":
		if q.Runs != nil || q.Child != nil {
			return q, invalid
		}
	case "reproduce":
		if len(q.Runs) == 0 || q.Child != nil || q.Consumed == nil && q.Variants != nil {
			return q, invalid
		}
	case "check":
		if len(q.Runs) == 0 || q.Variants != nil || (q.Child != nil) != (q.Consumed != nil) {
			return q, invalid
		}
	default:
		return q, invalid
	}
	for _, run := range q.Runs {
		if len(run.Controls) == 0 && run.Controls != nil {
			return q, invalid
		}
	}
	return q, nil
}
