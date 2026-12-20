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

func TestPinnedPreviewIdentity(t *testing.T) {
	p := pinnedProof{Schema: "tpatch/pinned-hard-binding/v1", Child: "child", Old: "old", Replacement: "next", Statement: "why", SharedPaths: []string{}}
	request := rr.Digest{SHA256: strings.Repeat("a", 64), Length: 11}
	selected := rr.Digest{SHA256: strings.Repeat("b", 64), Length: 22}
	const wire = `{"Schema":"tpatch/reviewed-pinned-preview/v1","Record":{"Preview":{"Schema":"tpatch/pinned-hard-binding/v1","Pin":"","Child":"child","Old":"old","Replacement":"next","Statement":"why","OldManifestSHA256":"","DeclaredBase":{"OID":"","Tree":"","Parents":null},"ProducerBase":{"OID":"","Tree":"","Parents":null},"Nodes":null,"SharedPaths":[]},"Request":{"SHA256":"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa","Length":11},"Decision":{"SHA256":"bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb","Length":22}}}`
	want := rr.Digest{SHA256: "23cdd7db0d66e7cc544acb2b477bc698012efff3bcb44870bca4ab9539b3bdbf", Length: 542}
	if raw := previewIdentityBytes(p, request, selected); string(raw) != wire || rr.DigestOf(raw) != want {
		t.Fatalf("unexpected preview encoding: %s", raw)
	}
	p.Statement = "revised"
	if rr.DigestOf(previewIdentityBytes(p, request, selected)) == want {
		t.Fatal("rationale omitted from identity")
	}
}

func TestPinnedPreviewCaptureFindings(t *testing.T) {
	for _, tc := range []struct {
		code        rr.Code
		unavailable bool
	}{
		{CodeManifestAbsent, true}, {rr.CodeHistoryUnavailable, true},
		{CodePatchBytesChanged, false}, {rr.CodeGateDisagrees, false},
	} {
		err := &pinnedEvidenceError{issues: []issue{{code: tc.code}}}
		if captureUnavailable(err) != tc.unavailable {
			t.Errorf("wrong availability for %s", tc.code)
		}
	}
}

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
	before := treeState(t, f.root)
	for _, check := range []bool{false, true} {
		writer := preview
		if check {
			writer.Check = true
		} else {
			writer.Accept = p.Plan
		}
		b := rr.NewBudget()
		if result := reviewedPinnedPreview(writer, selected, in, b); result.Identity != nil || result.Comparison != nil || result.Status != "refused" || b.Used() != 0 {
			t.Fatalf("slot operation reached preview: check=%v result=%+v used=%d", check, result, b.Used())
		}
	}
	budget := rr.NewBudget()
	first := reviewedPinnedPreview(preview, selected, in, budget)
	if first.Status != "match" || first.Identity == nil || first.Comparison == nil || first.Comparison.Status != DecisionMatch {
		t.Fatalf("matching decision refused: %+v", first)
	}
	structural, replay := rr.NewBudget(), rr.NewBudget()
	built, err := buildPinnedProof(preview, structural)
	if err != nil {
		t.Fatal(err)
	}
	short := rr.NewBudget()
	if err := short.Charge(rr.MaxTotalProofBytes - structural.Used() + 1); err != nil {
		t.Fatal(err)
	}
	if got := reviewedPinnedPreview(preview, selected, in, short); got.Status != "unavailable" || got.Identity != nil || got.Comparison != nil {
		t.Fatalf("capture exhaustion: %+v", got)
	}
	// Change only the requested generation, not the supplied proof. The
	// join must refuse after fresh capture but before decision replay.
	wrongGeneration := q
	wrongGeneration.Plan.Original.Number++
	mismatched := decisionInputs(t, wrongGeneration, r, [3]string{"one", "two", "three"})
	probe := rr.NewBudget()
	mismatch := reviewedPinnedPreview(preview, rr.DigestOf(mismatched.Decision), mismatched, probe)
	if mismatch.Identity != nil || mismatch.Comparison != nil || mismatch.Status != "refused" || probe.Used() != structural.Used() {
		t.Fatalf("generation mismatch: %+v used=%d want=%d", mismatch, probe.Used(), structural.Used())
	}
	if result := CompareEffectDecisionWithBudget(preview.Path, p.Proof.Pin, selected, in, replay); result.Status != DecisionMatch {
		t.Fatalf("standalone replay: %+v", result)
	}
	want := structural.Used() + replay.Used()
	if structural.Used() == 0 || replay.Used() == 0 || budget.Used() != want {
		t.Fatalf("combined charge %d, structural %d, replay %d", budget.Used(), structural.Used(), replay.Used())
	}
	other := decisionInputs(t, q, r, [3]string{"one", "two", "four"})
	second := reviewedPinnedPreview(preview, rr.DigestOf(other.Decision), other, rr.NewBudget())
	if second.Identity == nil || *first.Identity == *second.Identity {
		t.Fatal("distinct selected decisions must produce distinct reviewed plans")
	}
	if got := reviewedPinnedPreview(preview, selected, other, rr.NewBudget()); got.Identity != nil || got.Status != "contradiction" {
		t.Fatal("crossed decision selection accepted")
	}
	framed := in
	framed.Request = append(bytes.Clone(in.Request), '\n')
	for _, over := range []int64{0, 1} {
		b := rr.NewBudget()
		if err := b.Charge(rr.MaxTotalProofBytes - want + over); err != nil {
			t.Fatal(err)
		}
		got := reviewedPinnedPreview(preview, selected, framed, b)
		result := got.Comparison
		if result == nil || got.Status != string(result.Status) {
			t.Fatalf("missing comparison or wrong status: %+v", got)
		}
		if over == 0 {
			if result.Status != DecisionMatch || !reflect.DeepEqual(got, first) || b.Used() != rr.MaxTotalProofBytes {
				t.Fatalf("exact budget: %+v used=%d", got, b.Used())
			}
		} else if result.Status != DecisionUnavailable || got.Identity != nil || len(result.Contradicted) != 0 ||
			!strings.Contains(strings.Join(result.Unknown, "\n"), string(rr.CodeLimitExceeded)+": proof/capture bytes would reach") {
			t.Fatalf("one byte short: %+v used=%d", result, b.Used())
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
		got := reviewedPinnedPreview(preview, tc.digest, tc.inputs, rr.NewBudget())
		result := got.Comparison
		if got.Identity != nil || got.Status != string(tc.want) || result == nil || result.Status != tc.want || (len(result.Unknown) > 0) != tc.unknown ||
			(len(result.Contradicted) > 0) != (tc.want == DecisionContradiction) {
			t.Fatalf("expected %s, unknown=%v, no ID: %+v %+v", tc.want, tc.unknown, got, result)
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
		if got := reviewedPinnedPreview(preview, tc.digest, tc.inputs, rr.NewBudget()); got.Status == "match" || got.Identity != nil {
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
		copy := *built
		copy.proof = wrong
		if copy.agreesWith(q) {
			t.Fatalf("accepted unrelated %s", field)
		}
	}
	if !reflect.DeepEqual(before, treeState(t, f.root)) {
		t.Fatal("preview mutated repository")
	}
	ref := "refs/tpatch/pinned-bindings/" + q.Pin + "/child"
	matching := strings.TrimSpace(string(f.gitIn(built.image, "hash-object", "-w", "--stdin")))
	for _, blob := range []string{matching, f.git("rev-parse", q.Pin+":"+path)} {
		f.git("update-ref", ref, blob)
		before := treeState(t, f.root)
		got := reviewedPinnedPreview(preview, selected, in, rr.NewBudget())
		if !reflect.DeepEqual(got, first) || !reflect.DeepEqual(before, treeState(t, f.root)) {
			t.Fatalf("slot affected preview: %+v", got)
		}
	}
	f.commit("move HEAD after comparison")
	drift := built.finishPreview(pinnedPreviewResult{Comparison: first.Comparison}, rr.DigestOf(in.Request), selected)
	if drift.Status != "freshness-refused" || drift.Identity != nil || drift.Comparison.Status != DecisionMatch {
		t.Fatalf("freshness: %+v", drift)
	}
}
