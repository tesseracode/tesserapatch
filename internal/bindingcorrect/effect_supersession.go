package bindingcorrect

import (
	"errors"
	"strings"

	rr "github.com/tesseracode/tesserapatch/internal/recipereceipt"
	"github.com/tesseracode/tesserapatch/internal/store"
)

// SupersessionGap reports the owner's claim, not a verified predecessor.
type SupersessionGap struct {
	Landing, Owner string
	Recorded       store.GenerationDependency
}

type supersessionProbe struct {
	requested map[string]bool
	observed  []SupersessionGap
	count     int
}

func (s *supersessionProbe) selected(landing, owner, target string) bool {
	_, ok := s.requested[landing+":"+owner+":"+target]
	return ok
}

func (s *supersessionProbe) observe(landing, owner string, row store.GenerationDependency) {
	key := landing + ":" + owner + ":" + row.Slug
	if !s.requested[key] {
		s.observed = append(s.observed, SupersessionGap{landing, owner, row})
		s.requested[key] = true
	}
}

func diagnoseSupersession(root string, q EffectRequest, size int, b *rr.Budget, file, total int64, selectors []string) (EffectPlanDiagnostic, error) {
	var d EffectPlanDiagnostic
	s := supersessionProbe{requested: make(map[string]bool)}
	if len(selectors) > 64 {
		return d, errors.New("at most 64 supersession selectors")
	}
	for _, key := range selectors {
		fields := strings.SplitN(key, ":", 3)
		_, duplicate := s.requested[key]
		if len(key) > 512 || duplicate || len(fields) != 3 || !isFullOID(fields[0], len(q.Pin)) || !canonical(fields[1]) || !canonical(fields[2]) || fields[1] == fields[2] {
			return d, errors.New("expected unique landing:owner:predecessor selectors")
		}
		s.requested[key] = false
	}
	repo, err := rr.OpenRepo(root)
	if err != nil {
		return d, err
	}
	c, err := repo.NewCommittedReader(q.Pin, b)
	if err != nil {
		return d, err
	}
	if err = c.ChargeEffectInput(int64(size)); err != nil {
		return d, err
	}
	var r behaviorReport
	r.planStandalone(c, q.Plan, &s)
	d = EffectPlanDiagnostic{Schema: "tpatch/supersession-diagnostic/v1", Pin: q.Pin,
		MaxTotalBytes: total, MaxFileBytes: file, MaxOtherBytes: rr.MaxTotalProofBytes,
		ChargedBytes: b.Used(), HistoryBlobBytes: b.HistoryBlobBytes(), CheckCount: s.count,
		Contradicted: r.Contradicted, Unknown: r.Unknown, UnverifiedSupersedes: s.observed}
	for _, key := range selectors {
		if !s.requested[key] {
			d.UnmatchedSelectors = append(d.UnmatchedSelectors, key)
		}
	}
	d.Unknown = append(d.Unknown, "supersession diagnostic only: historical proof not established")
	return d, nil
}
