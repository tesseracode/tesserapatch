//go:build (darwin && !ios) || (linux && !android)

package bindingcorrect

import (
	"fmt"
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
	p, err := PinnedBinding(PinnedRequest{Path: f.root, Pin: q.Pin, Child: "child", Old: "alpha", Replacement: "next", Statement: "synthetic preview"})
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
	first, ok := modelReviewedPlan(t, f.root, p.Proof, selected, in)
	if !ok {
		t.Fatal("matching decision refused")
	}
	other := decisionInputs(t, q, r, [3]string{"one", "two", "four"})
	second, ok := modelReviewedPlan(t, f.root, p.Proof, rr.DigestOf(other.Decision), other)
	if !ok || first == second {
		t.Fatal("distinct selected decisions must produce distinct reviewed plans")
	}
	if _, ok := modelReviewedPlan(t, f.root, p.Proof, selected, other); ok {
		t.Fatal("crossed decision selection accepted")
	}
	for _, field := range []string{"pin", "child", "old", "successor", "generation"} {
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
		case "generation":
			wrong.Nodes = append([]pinnedNode(nil), wrong.Nodes...)
			for i, n := range wrong.Nodes {
				if n.Feature == wrong.Child {
					rows := append([]store.GenerationDependency(nil), n.HistoricalRows...)
					for j := range rows {
						if rows[j].Slug == wrong.Old {
							rows[j].ParentGeneration++
						}
					}
					wrong.Nodes[i].HistoricalRows = rows
				}
			}
		}
		if _, ok := modelReviewedPlan(t, f.root, wrong, selected, in); ok {
			t.Fatalf("accepted unrelated %s", field)
		}
	}
}

// Test-only contract for joining a freshly proved preview to a separately
// selected decision. This is not a receipt format or publication authority.
func modelReviewedPlan(t *testing.T, root string, proof pinnedProof, selected rr.Digest, in EffectDecisionInputs) (rr.Digest, bool) {
	t.Helper()
	q, err := decodeExchange(in.Request)
	if err != nil || q.Pin != proof.Pin || q.Plan.Child != proof.Child ||
		q.Plan.Original.Slug != proof.Old || q.Plan.Successor != proof.Replacement {
		return rr.Digest{}, false
	}
	var matches int
	for _, node := range proof.Nodes {
		if node.Feature != proof.Child {
			continue
		}
		for _, row := range node.HistoricalRows {
			if row.Kind == store.DependencyKindHard && row.Slug == proof.Old && row.ParentGeneration == q.Plan.Original.Number {
				matches++
			}
		}
	}
	if matches != 1 || CompareEffectDecision(root, proof.Pin, selected, in).Status != DecisionMatch {
		return rr.Digest{}, false
	}
	return rr.DigestOf(wire(t, struct {
		Preview  pinnedProof
		Decision rr.Digest
	}{proof, selected})), true
}
