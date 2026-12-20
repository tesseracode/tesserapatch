//go:build (darwin && !ios) || (linux && !android)

package bindingcorrect

import (
	"bytes"
	"fmt"
	"reflect"
	"strings"
	"testing"

	rr "github.com/tesseracode/tesserapatch/internal/recipereceipt"
	"github.com/tesseracode/tesserapatch/internal/store"
)

func TestPinnedPreviewEffectDecision(t *testing.T) {
	t.Run("unbound", func(t *testing.T) { checkPinnedPreview(t, false) })
	t.Run("transitive", func(t *testing.T) { checkPinnedPreview(t, true) })
}

func checkPinnedPreview(t *testing.T, transitive bool) {
	t.Helper()
	f := newFixture(t, "sha1")
	o := f.land(spec{slug: "alpha", recipe: true})
	s := f.land(spec{slug: "next", recipe: true, deps: []store.Dependency{{Slug: "alpha", Kind: "supersedes"}}})
	deps := hard("alpha")
	if transitive {
		f.land(spec{slug: "bridge", recipe: true, deps: hard("next")})
		deps = hard("alpha", "bridge")
	}
	f.land(spec{slug: "child", source: s.src, recipe: true, deps: deps})
	path := featureRel("alpha", relStatus)
	st, err := decodeStatus([]byte(f.read(path)))
	if err != nil {
		t.Fatal(err)
	}
	st.Apply.BaseCommit = o.commit
	f.write(path, string(wire(t, st)))
	q := exchangeRequest(f.commit("freeze"))
	q.Plan.Child, q.Plan.Successor = "child", "next"
	q.Consumed = &q.Plan.Obligations[0].Candidate
	preview := PinnedRequest{Path: f.root, Pin: q.Pin, Child: "child", Old: "alpha", Replacement: "next", Statement: "synthetic preview"}
	p, err := PinnedBinding(preview)
	if err != nil || p.Verdict != "preview" || p.Proof.Pin != q.Pin {
		t.Fatalf("preview: %+v %v", p, err)
	}
	plan := exchangeReport(t, f, q)
	if !transitive {
		if len(plan.Checks) != 0 || !strings.Contains(strings.Join(plan.Contradicted, " "), "displaced unbound owner") {
			t.Fatalf("preview supplied historical authority: %+v", plan)
		}
		return
	}
	if len(plan.Checks) != 5 || plan.Candidate.Commit != q.Pin {
		t.Fatalf("unexpected transitive plan: %+v", plan)
	}
	var ids []string
	for i := range 2 * len(plan.Checks) {
		f.write(srcPath("alpha"), fmt.Sprintf("variant %d\n", i))
		f.git("add", "--", srcPath("alpha"))
		ids = append(ids, f.git("commit-tree", f.git("write-tree"), "-p", q.Pin, "-m", "control"))
	}
	q.Variants = ids[:len(ids)-2]
	controls := exchangeReport(t, f, q)
	if len(controls.Variants) != len(q.Variants) || len(controls.Checks) != len(plan.Checks) {
		t.Fatalf("control plan: %+v", controls)
	}
	q.Runs = exchangeRuns(t, controls)
	q.Stage, q.Variants = "reproduce", ids[len(ids)-2:]
	repro := exchangeReport(t, f, q)
	if repro.ChildCheck == nil || len(repro.Variants) != 2 {
		t.Fatal(repro.Unknown, repro.Contradicted)
	}
	q.Child = &exchangeRuns(t, repro)[0]
	q.Stage, q.Variants = "check", nil
	r := exchangeReport(t, f, q)
	if r.Binding.SHA256 == "" {
		t.Fatal(r.Unknown, r.Contradicted)
	}
	in := decisionInputs(t, q, r, [3]string{"one", "two", "three"})
	selected := rr.DigestOf(in.Decision)
	model := func(proof pinnedProof, d rr.Digest, inputs EffectDecisionInputs, b *rr.Budget) (rr.Digest, bool) {
		id, result := modelReviewedPlan(preview, proof, d, inputs, b)
		return id, result.Status == DecisionMatch
	}
	for _, check := range []bool{false, true} {
		writer := preview
		if check {
			writer.Check = true
		} else {
			writer.Accept = p.Plan
		}
		b := rr.NewBudget()
		if id, result := modelReviewedPlan(writer, p.Proof, selected, in, b); id != (rr.Digest{}) || result.Status != "" || b.Used() != 0 {
			t.Fatalf("slot operation reached preview: check=%v result=%+v used=%d", check, result, b.Used())
		}
	}
	budget := rr.NewBudget()
	first, ok := model(p.Proof, selected, in, budget)
	if !ok {
		t.Fatal("matching decision refused")
	}
	structural, replay := rr.NewBudget(), rr.NewBudget()
	if _, err := buildPinnedProof(preview, structural); err != nil {
		t.Fatal(err)
	}
	// Change only the requested generation, not the supplied proof. The
	// join must refuse after fresh capture but before decision replay.
	wrongGeneration := q
	wrongGeneration.Plan.Original.Number++
	mismatched := decisionInputs(t, wrongGeneration, r, [3]string{"one", "two", "three"})
	probe := rr.NewBudget()
	id, comparison := modelReviewedPlan(preview, p.Proof, rr.DigestOf(mismatched.Decision), mismatched, probe)
	if id != (rr.Digest{}) || comparison.Status != "" || probe.Used() != structural.Used() {
		t.Fatalf("generation mismatch: id=%v comparison=%+v used=%d want=%d", id, comparison, probe.Used(), structural.Used())
	}
	if result := CompareEffectDecisionWithBudget(preview.Path, p.Proof.Pin, selected, in, replay); result.Status != DecisionMatch {
		t.Fatalf("standalone replay: %+v", result)
	}
	want := structural.Used() + replay.Used()
	if structural.Used() == 0 || replay.Used() == 0 || budget.Used() != want {
		t.Fatalf("combined charge %d, structural %d, replay %d", budget.Used(), structural.Used(), replay.Used())
	}
	other := decisionInputs(t, q, r, [3]string{"one", "two", "four"})
	second, ok := model(p.Proof, rr.DigestOf(other.Decision), other, rr.NewBudget())
	if !ok || first == second {
		t.Fatal("distinct selected decisions must produce distinct reviewed plans")
	}
	if _, ok := model(p.Proof, selected, other, rr.NewBudget()); ok {
		t.Fatal("crossed decision selection accepted")
	}
	framed := in
	framed.Request = append(bytes.Clone(in.Request), '\n')
	for _, over := range []int64{0, 1} {
		b := rr.NewBudget()
		if err := b.Charge(rr.MaxTotalProofBytes - want + over); err != nil {
			t.Fatal(err)
		}
		id, result := modelReviewedPlan(preview, p.Proof, selected, framed, b)
		if over == 0 {
			if result.Status != DecisionMatch || id != first || b.Used() != rr.MaxTotalProofBytes {
				t.Fatalf("exact budget: %v %+v used=%d", id, result, b.Used())
			}
		} else if result.Status != DecisionUnavailable || id != (rr.Digest{}) || len(result.Contradicted) != 0 ||
			!strings.Contains(strings.Join(result.Unknown, "\n"), string(rr.CodeLimitExceeded)+": proof/capture bytes would reach") {
			t.Fatalf("one byte short: %v %+v used=%d", id, result, b.Used())
		}
	}
	badLength := selected
	badLength.Length++
	noReview := in
	noReview.EffectReview = nil
	stale := r
	stale.Evidence.Length++
	relinked := decisionInputs(t, q, stale, [3]string{"one", "two", "three"})
	for _, tc := range []struct {
		inputs  EffectDecisionInputs
		digest  rr.Digest
		want    EffectDecisionStatus
		unknown bool
	}{
		{noReview, selected, DecisionUnavailable, true},
		{noReview, badLength, DecisionContradiction, true},
		{relinked, rr.DigestOf(relinked.Decision), DecisionContradiction, false},
	} {
		id, result := modelReviewedPlan(preview, p.Proof, tc.digest, tc.inputs, rr.NewBudget())
		if id != (rr.Digest{}) || result.Status != tc.want || (len(result.Unknown) > 0) != tc.unknown ||
			(len(result.Contradicted) > 0) != (tc.want == DecisionContradiction) {
			t.Fatalf("expected %s, unknown=%v, no ID: %+v %+v", tc.want, tc.unknown, id, result)
		}
		if !tc.unknown && !strings.Contains(strings.Join(result.Contradicted, ","), "evidence mismatch") {
			t.Fatalf("relinked evidence not independently checked: %+v", result)
		}
	}
	doubleLF := framed
	doubleLF.Request = append(bytes.Clone(framed.Request), '\n')
	for _, tc := range []struct {
		name   string
		digest rr.Digest
		inputs EffectDecisionInputs
	}{
		{"missing selection", rr.Digest{}, in}, {"wrong length", badLength, in},
		{"extra LF", selected, doubleLF},
	} {
		if id, ok := model(p.Proof, tc.digest, tc.inputs, rr.NewBudget()); ok || id != (rr.Digest{}) {
			t.Fatalf("accepted %s", tc.name)
		}
	}
	for _, field := range []string{"pin", "child", "old", "successor", "generation", "patch", "recipe", "indirect", "duplicate child", "conflicting row"} {
		wrong := p.Proof
		switch field {
		case "pin":
			wrong.Pin = o.commit
		case "child":
			wrong.Child = "bridge"
		case "old":
			wrong.Old = "bridge"
		case "successor":
			wrong.Replacement = "bridge"
		default:
			wrong.Nodes = append([]pinnedNode(nil), wrong.Nodes...)
			for i, n := range wrong.Nodes {
				if n.Feature == wrong.Child {
					rows := append([]store.GenerationDependency(nil), n.HistoricalRows...)
					for j := range rows {
						if rows[j].Slug == wrong.Old {
							switch field {
							case "generation":
								rows[j].ParentGeneration++
							case "patch":
								rows[j].ParentPatchSHA256 = shaHex("other patch")
							case "recipe":
								rows[j].ParentRecipeSHA256 = shaHex("other recipe")
							case "indirect":
								rows[j].SatisfiedBy = "bridge"
							case "duplicate child":
								wrong.Nodes = append(wrong.Nodes, pinnedNode{Feature: wrong.Child})
							case "conflicting row":
								extra := rows[j]
								extra.ParentGeneration++
								rows = append(rows, extra)
							}
						}
					}
					wrong.Nodes[i].HistoricalRows = rows
				}
			}
		}
		if _, ok := model(wrong, selected, in, rr.NewBudget()); ok {
			t.Fatalf("accepted unrelated %s", field)
		}
	}
}

// Test-only contract for joining a freshly proved preview to a separately
// selected decision. This is not a receipt format or publication authority.
// Empty status means the structural preconditions prevented comparison.
func modelReviewedPlan(preview PinnedRequest, proof pinnedProof, selected rr.Digest, in EffectDecisionInputs, budget *rr.Budget) (rr.Digest, EffectDecisionResult) {
	if preview.Check || preview.Accept != "" || !decisionDigest(selected) {
		return rr.Digest{}, EffectDecisionResult{}
	}
	q, err := decodeExchange(bytes.TrimSuffix(in.Request, []byte{'\n'}))
	if err != nil || q.Pin != proof.Pin || q.Plan.Child != proof.Child ||
		q.Plan.Original.Slug != proof.Old || q.Plan.Successor != proof.Replacement {
		return rr.Digest{}, EffectDecisionResult{}
	}
	fresh, err := buildPinnedProof(preview, budget)
	if err != nil || !reflect.DeepEqual(fresh.proof, proof) {
		return rr.Digest{}, EffectDecisionResult{}
	}
	var children, rows int
	for _, node := range proof.Nodes {
		if node.Feature != proof.Child {
			continue
		}
		children++
		for _, row := range node.HistoricalRows {
			if row.Kind == store.DependencyKindHard && row.Slug == proof.Old {
				rows++
				if row != fresh.original {
					return rr.Digest{}, EffectDecisionResult{}
				}
			}
		}
	}
	if children != 1 || rows != 1 || fresh.original.ParentGeneration != q.Plan.Original.Number {
		return rr.Digest{}, EffectDecisionResult{}
	}
	result := CompareEffectDecisionWithBudget(preview.Path, proof.Pin, selected, in, budget)
	if result.Status != DecisionMatch {
		return rr.Digest{}, result
	}
	return rr.DigestOf(effectBytes("reviewed-preview-model", struct {
		Preview  pinnedProof
		Decision rr.Digest
	}{proof, selected})), result
}
