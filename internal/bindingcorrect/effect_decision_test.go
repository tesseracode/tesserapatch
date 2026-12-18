//go:build (darwin && !ios) || (linux && !android)

package bindingcorrect

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	rr "github.com/tesseracode/tesserapatch/internal/recipereceipt"
	"github.com/tesseracode/tesserapatch/internal/store"
)

func decisionFixture(t *testing.T) (*fixture, EffectRequest, EffectReport) {
	f := newFixture(t, "sha1")
	f.land(spec{slug: "alpha", recipe: true})
	f.land(spec{slug: "child", recipe: true, deps: hard("alpha")})
	f.land(spec{slug: "next", recipe: true, deps: []store.Dependency{{Slug: "alpha", Kind: "supersedes"}}})
	q := exchangeRequest(f.head())
	q.Plan.Child, q.Plan.Successor = "child", "next"
	q.Consumed = &q.Plan.Obligations[0].Candidate
	var ids []string
	for i := range 8 {
		f.write(srcPath("alpha"), fmt.Sprintf("variant %d\n", i))
		f.git("add", "--", srcPath("alpha"))
		ids = append(ids, f.git("commit-tree", f.git("write-tree"), "-p", q.Pin, "-m", "control"))
	}
	q.Variants = ids[:6]
	q.Runs = exchangeRuns(t, exchangeReport(t, f, q))
	q.Stage, q.Variants = "reproduce", ids[6:]
	q.Child = &exchangeRuns(t, exchangeReport(t, f, q))[0]
	q.Stage, q.Variants = "check", nil
	p := exchangeReport(t, f, q)
	if p.Binding.SHA256 == "" {
		t.Fatal(p)
	}
	return f, q, p
}

// Rebuild all links after each edit, including the independent selection
// at the call site, so stale outer hashes cannot mask missed comparisons.
func decisionInputs(t *testing.T, q EffectRequest, p EffectReport, roles [3]string) EffectDecisionInputs {
	raw := wire(t, q)
	sum := rr.DigestOf(raw)
	e := wire(t, EffectReview{EffectReviewV1, p.Candidate, sum, p.Structural, p.Scope, p.Evidence, roles[0], "approve"})
	b := wire(t, BindingReview{BindingReviewV1, p.Candidate, sum, rr.DigestOf(e), p.ChildScope, p.Binding, roles[1], "approve"})
	d := wire(t, BindingDecision{BindingDecisionV1, p.Candidate, sum, rr.DigestOf(e), rr.DigestOf(b), roles[2], "approve"})
	return EffectDecisionInputs{e, b, d, raw}
}

func TestEffectDecision(t *testing.T) {
	f, q, p := decisionFixture(t)
	roles := [3]string{"Alice", "alice", "bob"}
	in := decisionInputs(t, q, p, roles)
	selected := rr.DigestOf(in.Decision)
	check := func(root, pin string, d rr.Digest, i EffectDecisionInputs, want EffectDecisionStatus, unknown bool) EffectDecisionResult {
		t.Helper()
		got := CompareEffectDecision(root, pin, d, i)
		if got.Status != want || (len(got.Unknown) > 0) != unknown || (len(got.Contradicted) > 0) != (want == DecisionContradiction) {
			t.Fatalf("want %s, unknown=%v: %+v", want, unknown, got)
		}
		return got
	}
	before := treeState(t, f.root)
	check(f.root, q.Pin, selected, in, DecisionMatch, false)
	lf := in
	lf.Request = append(slices.Clone(in.Request), '\n')
	check(f.root, q.Pin, selected, lf, DecisionMatch, false)
	assertSameTree(t, before, treeState(t, f.root))
	for _, ids := range [][3]string{{"a", "a", "b"}, {"a", "b", "a"}, {"b", "a", "a"}, {"", "a", "b"}, {"a", "b c", "d"}, {"a", "b", "é"}} {
		i := decisionInputs(t, q, p, ids)
		check(f.root, q.Pin, rr.DigestOf(i.Decision), i, DecisionContradiction, false)
	}
	for _, name := range []string{"structural", "scope", "evidence", "child scope", "binding", "tree"} {
		bad := p
		switch name {
		case "structural":
			bad.Structural.Length++
		case "scope":
			bad.Scope.Length++
		case "evidence":
			bad.Evidence.Length++
		case "child scope":
			bad.ChildScope.Length++
		case "binding":
			bad.Binding.Length++
		case "tree":
			bad.Candidate.Tree = q.Pin
		}
		i := decisionInputs(t, q, bad, roles)
		got := check(f.root, q.Pin, rr.DigestOf(i.Decision), i, DecisionContradiction, false)
		if !strings.Contains(strings.Join(got.Contradicted, ","), name+" mismatch") {
			t.Fatal(got)
		}
	}
	check(f.root, f.git("commit-tree", p.Candidate.Tree, "-p", q.Pin, "-m", "same tree"), selected, in, DecisionContradiction, false)
	check(f.root, "", selected, in, DecisionUnavailable, true)
	check(f.root, q.Pin, rr.Digest{}, in, DecisionUnavailable, true)
	check(t.TempDir(), q.Pin, selected, in, DecisionUnavailable, true)
	for _, absent := range [][]byte{nil, make([]byte, maxDecisionRecord+1)} {
		i := in
		i.EffectReview = absent
		check(f.root, q.Pin, selected, i, DecisionUnavailable, true)
	}
	for _, stage := range []string{"plan", "reproduce", "standalone"} {
		x := q
		x.Child = nil
		switch stage {
		case "plan":
			x.Stage, x.Runs = stage, nil
		case "reproduce":
			x.Stage = stage
		case "standalone":
			x.Plan.Child, x.Plan.Successor, x.Consumed = "", "", nil
		}
		i := decisionInputs(t, x, p, roles)
		if _, err := decodeExchange(i.Request); err != nil {
			t.Fatal(stage, err)
		}
		got := check(f.root, q.Pin, rr.DigestOf(i.Decision), i, DecisionContradiction, false)
		if !slices.Equal(got.Contradicted, []string{"expected binding check"}) {
			t.Fatal(got)
		}
	}
	child := *q.Child
	child.Controls = child.Controls[:1]
	x := q
	x.Child = &child
	partial := exchangeReport(t, f, x)
	if partial.Evidence != p.Evidence || partial.ChildScope != p.ChildScope || partial.Binding != (rr.Digest{}) {
		t.Fatal(partial)
	}
	bad := p
	bad.Evidence.Length++
	i := decisionInputs(t, x, bad, roles)
	got := check(f.root, q.Pin, rr.DigestOf(i.Decision), i, DecisionContradiction, false)
	if !slices.Equal(got.Contradicted, partial.Contradicted) {
		t.Fatal(got)
	}

	t.Run("shared budget", func(t *testing.T) {
		b := rr.NewBudget()
		if _, err := exchangeWithBudget(f.root, in.Request, b); err != nil {
			t.Fatal(err)
		}
		records := int64(len(in.EffectReview) + len(in.BindingReview) + len(in.Decision))
		for _, left := range []int64{records + b.Used(), records + b.Used() - 1, records, records - 1} {
			budget := rr.NewBudget()
			if err := budget.Charge(rr.MaxTotalProofBytes - left); err != nil {
				t.Fatal(err)
			}
			got := compareDecision(f.root, q.Pin, selected, lf, budget)
			if left == records+b.Used() {
				if got.Status != DecisionMatch || budget.Used() != rr.MaxTotalProofBytes {
					t.Fatal(got, budget.Used())
				}
			} else if got.Status != DecisionUnavailable {
				t.Fatal(left, got)
			}
		}
	})

	clone := filepath.Join(t.TempDir(), "copy")
	f.git("clone", "--local", "--no-hardlinks", f.root, clone)
	check(clone, q.Pin, selected, in, DecisionMatch, false)
	oid := q.Child.Controls[1].Commit
	if err := os.Remove(filepath.Join(clone, ".git", "objects", oid[:2], oid[2:])); err != nil {
		t.Fatal(err)
	}
	i = decisionInputs(t, q, bad, roles)
	wrong := rr.DigestOf(i.Decision)
	wrong.Length++
	got = check(clone, q.Pin, wrong, i, DecisionContradiction, true)
	if !slices.Equal(got.Contradicted, []string{"selected decision mismatch"}) {
		t.Fatal(got)
	}
	check(clone, q.Pin, selected, in, DecisionUnavailable, true)
}

func TestEffectDecisionBounds(t *testing.T) {
	pin := strings.Repeat("a", 40)
	sum := rr.DigestOf([]byte("x"))
	d := BindingDecision{BindingDecisionV1, EffectTarget{pin, pin}, sum, sum, sum, "owner", "approve"}
	raw := wire(t, d)
	for _, bad := range [][]byte{
		append(slices.Clone(raw), '\n'), append([]byte(`{"extra":0,`), raw[1:]...),
		append([]byte(`{"Schema":"x",`), raw[1:]...),
		bytes.Replace(raw, []byte(`"Decider":"owner",`), nil, 1),
		bytes.Replace(raw, []byte("Schema"), []byte("schema"), 1),
		bytes.Replace(raw, []byte("/v1"), []byte("/v2"), 1),
		bytes.Replace(raw, []byte("approve"), []byte("reject"), 1),
		make([]byte, maxDecisionRecord),
	} {
		got := CompareEffectDecision("", pin, rr.DigestOf(bad), EffectDecisionInputs{Decision: bad})
		if got.Status != DecisionContradiction || len(got.Unknown) != 3 {
			t.Fatal(got)
		}
	}
	for _, size := range []int{rr.MaxFileBytes, rr.MaxFileBytes + 1} {
		i := EffectDecisionInputs{Request: append(make([]byte, size), '\n')}
		got := CompareEffectDecision("", pin, sum, i)
		if (got.Status == DecisionContradiction) != (size == rr.MaxFileBytes) {
			t.Fatal(got)
		}
	}
	b := rr.NewBudget()
	if err := b.Charge(rr.MaxTotalProofBytes - 2); err != nil {
		t.Fatal(err)
	}
	got := compareDecision("", pin, sum, EffectDecisionInputs{[]byte("?"), raw, raw, []byte("?")}, b)
	if got.Status != DecisionContradiction || len(got.Contradicted) != 1 || len(got.Unknown) != 1 || b.Used() != rr.MaxTotalProofBytes-1 {
		t.Fatal(got)
	}
	var r EffectDecisionResult
	if r.complete(EffectReport{Schema: EffectReportV1, Stage: "check", Candidate: d.Candidate, Structural: sum, Scope: sum, Evidence: sum, ChildScope: sum}) || len(r.Unknown) != 1 {
		t.Fatal(r)
	}
}
