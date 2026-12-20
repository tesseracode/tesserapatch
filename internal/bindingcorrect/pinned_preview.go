package bindingcorrect

import (
	"bytes"
	"errors"

	rr "github.com/tesseracode/tesserapatch/internal/recipereceipt"
	"github.com/tesseracode/tesserapatch/internal/store"
)

type pinnedPreviewResult struct {
	Schema     string
	Status     string
	Reason     string
	Comparison *EffectDecisionResult `json:",omitempty"`
	Identity   *rr.Digest            `json:",omitempty"`
}

func captureUnavailable(err error) bool {
	missing := func(code rr.Code) bool {
		switch code {
		case rr.CodeLimitExceeded, rr.CodeHistoryUnavailable, rr.CodeBaseMissing, rr.CodeRecipeAbsent, rr.CodeSubjectAbsent,
			CodeFeatureAbsent, CodeParentMissing, CodeManifestAbsent, CodePatchAbsent, CodeLandingAbsent:
			return true
		}
		return false
	}
	if missing(rr.CodeOf(err)) || isStale(err) {
		return true
	}
	if ref, ok := rr.AsRefusal(err); ok && ref.Exit == rr.ExitIO {
		return true
	}
	var evidence *pinnedEvidenceError
	if errors.As(err, &evidence) {
		for _, finding := range evidence.issues {
			if missing(finding.code) || finding.exit == rr.ExitIO {
				return true
			}
		}
	}
	return false
}

func (c *pinnedCapture) agreesWith(q EffectRequest) bool {
	p := c.proof
	if q.Pin != p.Pin || q.Plan.Child != p.Child || q.Plan.Original.Slug != p.Old ||
		q.Plan.Successor != p.Replacement || q.Plan.Original.Number != c.original.ParentGeneration {
		return false
	}
	children, rows := 0, 0
	for _, node := range p.Nodes {
		if node.Feature != p.Child {
			continue
		}
		children++
		for _, row := range node.HistoricalRows {
			if row.Kind == store.DependencyKindHard && row.Slug == p.Old {
				rows++
				if row != c.original || row.SatisfiedBy != "" || row.SatisfiedPatchID != "" {
					return false
				}
			}
		}
	}
	return children == 1 && rows == 1
}

// The caller owns a single operation budget. A match is consistency, not approval.
func reviewedPinnedPreview(p PinnedRequest, selected rr.Digest, in EffectDecisionInputs, budget *rr.Budget) pinnedPreviewResult {
	out := pinnedPreviewResult{Schema: "tpatch/reviewed-pinned-preview-result/v1", Status: "refused"}
	if p.Check || p.Accept != "" || !decisionOID(p.Pin) || !decisionDigest(selected) || !budget.HasDefaultFileLimit() {
		out.Reason = "invalid read-only preview selection or budget"
		return out
	}
	raw := bytes.TrimSuffix(in.Request, []byte{'\n'})
	q, err := decodeExchange(raw)
	if err != nil || q.Stage != "check" || q.Consumed == nil || q.Child == nil || q.Variants != nil {
		out.Reason = "expected canonical binding check"
		return out
	}
	c, err := buildPinnedProof(p, budget)
	if err != nil {
		if captureUnavailable(err) {
			out.Status = "unavailable"
		}
		out.Reason = err.Error()
		return out
	}
	if !c.agreesWith(q) {
		out.Reason = "historical substitution mismatch"
		return out
	}
	result := CompareEffectDecisionWithBudget(c.root, p.Pin, selected, in, budget)
	out.Comparison = &result
	if result.Status != DecisionMatch {
		out.Status = string(result.Status)
		out.Reason = "decision comparison did not match"
		return out
	}
	return c.finishPreview(out, rr.DigestOf(raw), selected)
}

func (c *pinnedCapture) finishPreview(out pinnedPreviewResult, request, selected rr.Digest) pinnedPreviewResult {
	fresh, err := rr.OpenRepo(c.root)
	if err == nil {
		err = fresh.CheckHistory()
	}
	var head string
	if err == nil {
		head, err = fresh.HeadCommit()
	}
	if err != nil || fresh.ResolvedRoot() != c.root || head != c.proof.Pin {
		out.Status, out.Reason = "freshness-refused", "could not confirm history and HEAD at selected pin"
		return out
	}
	id := rr.DigestOf(previewIdentityBytes(c.proof, request, selected))
	out.Status, out.Identity = "match", &id
	return out
}

func previewIdentityBytes(p pinnedProof, request, selected rr.Digest) []byte {
	return effectBytes("reviewed-pinned-preview", struct {
		Preview  pinnedProof
		Request  rr.Digest
		Decision rr.Digest
	}{p, request, selected})
}
