package workflow

// Cross-member lexical evidence and proof-memo binding (D48/D51,
// A5-T91; U16-76 review finding 2).

import (
	"strings"
	"testing"
)

// a5T91CrossMember: two members' proofs are each clean against the
// envelope, but their tuples collide. The second use refuses, fresh and
// when its proof is reused from the memo; the cross-member-lexical mutant
// passes it (mutation sensitivity).
func a5T91CrossMember(reused bool) func(*testing.T, a5Leaf) {
	return func(t *testing.T, _ a5Leaf) {
		env := &a3Envelope{lexical: []a3PathTuple{{slug: "client", kind: "patch", path: "src/client.go"}}}
		ex := &a3Exec{target: "client", env: env}
		pa := &closureProof{lexTuples: []a3PathTuple{{slug: "provider", kind: "footprint", path: "Shared/a.go"}}}
		pb := &closureProof{lexTuples: []a3PathTuple{{slug: "sdkp", kind: "touch", path: "shared/b.go", commit: "c1"}}}
		for _, p := range []*closureProof{pa, pb} {
			if ref := a3LexicalCheck(append(append([]a3PathTuple(nil), env.lexical...), p.lexTuples...)); ref != nil {
				t.Fatalf("precondition: each proof alone is clean, got %v", ref)
			}
		}
		if ref := a3UseRecheck(ex, pa); ref != nil {
			t.Fatalf("first member refused: %v", ref)
		}
		ex.proofLex = append(ex.proofLex, pa.lexTuples...)
		use := pb
		if reused {
			use = pb.clone()
		}
		ref := a3UseRecheck(ex, use)
		if ref == nil || ref.token != a3TokPathAliasHazard || !strings.Contains(ref.detail, "dependency-collision") ||
			!strings.Contains(ref.detail, `"shared/b.go"`) {
			t.Fatalf("cross-member collision not refused: %+v", ref)
		}
		a3TestMutation = "cross-member-lexical"
		mut := a3UseRecheck(ex, use)
		a3TestMutation = ""
		if mut != nil {
			t.Fatal("mutant did not drop the prior members' tuples")
		}
	}
}

// a5T91MemoKey: a cached proof is reused only under the same alias policy
// and the same envelope tuple digest (including a recipe operation type
// at the same path).
func a5T91MemoKey(t *testing.T, _ a5Leaf) {
	base := []a3PathTuple{{slug: "client", kind: "recipe-op", path: "src/x.go", ops: []string{"write-file"}}}
	opChanged := []a3PathTuple{{slug: "client", kind: "recipe-op", path: "src/x.go", ops: []string{"replace-in-file"}}}
	k := func(env []a3PathTuple, policy string) a3ProofKey {
		return a3ProofKey{target: "client", member: "provider", anchor: "A", policy: policy, envDigest: a3TupleDigest(env)}
	}
	if k(base, "alias-v2") != k(append([]a3PathTuple(nil), base...), "alias-v2") {
		t.Fatal("equal inputs must share a key")
	}
	if k(base, "alias-v2") == k(opChanged, "alias-v2") {
		t.Fatal("a changed recipe operation type at the same path reused the proof")
	}
	if k(base, "alias-v2") == k(base, "alias-v1") || k(base, "alias-v2") == k(base, "") {
		t.Fatal("a changed or missing policy stamp reused the proof")
	}
}

func a5T91ProveMemo(t *testing.T, _ a5Leaf) {
	fx, _ := a5OneExplained(t)
	ctx := a5ProofCtx(t, fx)
	e := ctx.inv.Entry("provider")
	p1 := a3Prove(ctx, "client", "provider", e, fx.iLanding, []string{fx.pLanding}, nil)
	if p1.refusal != nil {
		t.Fatalf("clean proof refused: %v", p1.refusal)
	}
	if n := len(ctx.a3.closureMemo); n != 1 {
		t.Fatalf("memo entries %d, want 1", n)
	}
	a3Prove(ctx, "client", "provider", e, fx.iLanding, []string{fx.pLanding}, nil)
	if n := len(ctx.a3.closureMemo); n != 1 {
		t.Fatalf("equal inputs recomputed: %d entries", n)
	}
	env := []a3PathTuple{{slug: "client", kind: "patch", path: "src/other.go"}}
	p3 := a3Prove(ctx, "client", "provider", e, fx.iLanding, []string{fx.pLanding}, env)
	if n := len(ctx.a3.closureMemo); n != 2 || p3.refusal != nil {
		t.Fatalf("changed envelope digest: entries %d refusal %v, want a fresh clean proof", n, p3.refusal)
	}
}

// a5T91Leaves registers the rows in TestA5Windows.
func a5T91Leaves(add a5Register) {
	add("A5-T91/cross-member/fresh", a5Bind1(a5T91CrossMember, false))
	add("A5-T91/cross-member/reused", a5Bind1(a5T91CrossMember, true))
	add("A5-T91/memo-key", a5Fixed(a5T91MemoKey))
	add("A5-T91/prove-memo-real", a5Fixed(a5T91ProveMemo))
}
