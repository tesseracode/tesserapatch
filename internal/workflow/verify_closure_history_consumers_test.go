package workflow

import (
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"
)

func a5RecordVeto(r *VerifyReport, prefix string) bool {
	if r.ExitCode != 2 || r.OverlapAssessment == nil || r.OverlapAssessment.Class != OverlapInvalidOrMissingEvidence {
		return false
	}
	for _, row := range r.OverlapAssessment.Descendants {
		if row.FailedRule == OverlapRuleE6 && strings.Contains(row.Detail, prefix) && len(row.ClosureExplanations) == 0 {
			_, promoted := advisoryByCode(r, AdvisoryExplainedByDescendant)
			return !promoted
		}
	}
	return false
}

func a5ConsumerMutationCase(t *testing.T, which string) bool {
	f := a5InheritedFixture(t, false)
	ctx := a5Shared(t, f)
	if which == "one-direction-consumer" {
		m := a5FaultRecord(ctx, "client", "W3", "src/alpha.go", "file")
		r := a5RunReport(t, ctx, f, "client")
		return m.hits == 1 && a5RecordVeto(r, "self A3 requires physical evidence for dependency paths: execution-present") && strings.Contains(r.OverlapAssessment.Detail, "closure-baseline@W3")
	}
	n := ctx.sameRunDescendantVerify(f.s, "alpha")
	if !n.passed || n.record == nil || len(n.closure) != 1 {
		t.Fatalf("no cached physical record: %+v", n)
	}
	n.record = nil
	ctx.overlapVerifyMemo["alpha"] = n
	return a5RecordVeto(a5RunReport(t, ctx, f, "client"), "child:alpha A3 requires physical evidence for dependency paths: evidence-unavailable")
}

func a5NestedLeaves(add a5Register) {
	for _, name := range []string{"one", "two"} {
		add("A5-T106/snapshot-error/"+name, a5Bind1(a5T106Snapshot, name))
	}
	add("A5-T110/reset-error", a5Fixed(a5T110Reset))
	add("A5-T103/clean-ordinary-child", a5Fixed(a5T103Clean))
	for _, cached := range []bool{false, true} {
		for _, fault := range []bool{false, true} {
			row := "A5-T104/fresh"
			if cached {
				row = "A5-T105/cached"
			}
			name := "clean"
			if fault {
				name = "self-W3-residue"
			}
			add(row+"/"+name, a5Bind2(a5T104Inherited, cached, fault))
		}
	}
	for _, policy := range []string{"alias-v1", "missing-stamp"} {
		for _, receipt := range []bool{true, false} {
			path := "A5-T116/" + policy + "/"
			if receipt {
				path += "recompute"
			} else {
				path += "no-record"
			}
			add(path, a5Bind2(a5T116Receipt, policy, receipt))
		}
	}
	add("A5-T80/cached/actual-child-w1", a5Fixed(a5T80Cached))
}

func a5RequireDependentWithdrawal(t *testing.T, r *VerifyReport, detail string) {
	t.Helper()
	j, h := a5Rendered(t, r)
	if r.FailedAt != FailedAtSnapshotUnstable || r.ExitCode != 2 || r.OverlapAssessment != nil || len(r.ClosureExplanations) > 0 || strings.Contains(j+h, "explained-by-") || strings.Contains(j+h, "closure_explanations") {
		t.Fatalf("not withdrawn: %s", j)
	}
	for _, id := range []string{CheckRecipeReplayClean, CheckPostApplyPatchReplayClean, CheckWriteFilePreimageFresh} {
		c := checkByID(t, r, id)
		if c.Skipped || c.Passed || c.Reason != "" || !strings.Contains(c.Remediation, detail) || !strings.Contains(h, c.Remediation) {
			t.Fatalf("R30 %s: %+v", id, c)
		}
	}
}

func TestA5NestedRevalidation(t *testing.T) {
	for _, tc := range []struct {
		path, fault      string
		cached, ordinary bool
	}{
		{"A5-T60/fresh-rewrite", "rewrite", false, false}, {"A5-T60/cached-rewrite", "rewrite", true, false},
		{"A5-T60/fresh-probe-failure", "probe", false, false}, {"A5-T60/cached-selection", "selection", true, false},
		{"A5-T67/cached-ordinary-child-new-config", "selection", true, true},
		{"A5-T77/retained-cwd-lost", "lost", true, false}, {"A5-T77/config-failure-before-rewrite", "probe", true, false},
	} {
		t.Run(tc.path, func(t *testing.T) {
			var f *a5Fixture
			child := "alpha"
			if tc.ordinary {
				f = a5OwnOrdinary(t)
				child = "dclient"
			} else {
				f = a5InheritedFixture(t, false)
			}
			ctx := a5Shared(t, f)
			if tc.cached {
				ctx.sameRunDescendantVerify(f.s, child)
			}
			saved := a3AdmitContextHook
			defer func() { a3AdmitContextHook = saved }()
			fired := false
			label := "shadow:" + child + ":1"
			token := a3TokQueryFailed
			probe := "config-names"
			a3AdmitContextHook = func(dir, lab string) *a3Refusal {
				n := ctx.overlapVerifyMemo[child]
				if !n.passed || n.record == nil {
					return saved(dir, lab)
				}
				if tc.fault == "lost" && lab == "root" && !fired {
					fired = true
					if err := os.RemoveAll(n.record.alloc.path); err != nil {
						t.Fatal(err)
					}
					probe = "context-cwd"
				}
				if lab == label && !fired {
					fired = true
					switch tc.fault {
					case "rewrite":
						token, probe = a3TokReplacedHistory, "replace-refs"
						return a3ReplacedRefusal("refs/replace/")
					case "selection":
						token = a3TokRepositorySelection
						return a3SelectionRefusal([]string{"core.worktree"})
					case "probe":
						return a3Refuse(a3TokQueryFailed, "config-names@%s", lab)
					}
				}
				return saved(dir, lab)
			}
			r := a5RunReport(t, ctx, f, "client")
			if !fired || ctx.a3.latch == nil || ctx.a3.latch.String() != token+"/"+probe+"@"+label {
				t.Fatalf("first cause=%v fired=%v", ctx.a3.latch, fired)
			}
			a5RequireDependentWithdrawal(t, r, ctx.a3.latch.detail)
			if tc.ordinary {
				if !ctx.overlapVerifyMemo[child].passed {
					t.Fatal("ordinary pass invalidated")
				}
			} else if m := ctx.overlapVerifyMemo[child]; m.passed || m.currentClean || len(m.closure) > 0 {
				t.Fatal("dependent cache survived")
			}
			if !tc.ordinary {
				first := ctx.a3.latch.String()
				a3AdmitContextHook = func(dir, lab string) *a3Refusal { return a3ReplacedRefusal("refs/replace/") }
				a5RequireRefused(t, a5RunReport(t, ctx, f, child), "provider", a3TokContextInvalidated)
				if ctx.a3.latch.String() != first {
					t.Fatal("first cause replaced")
				}
			}
		})
	}
}

func TestA5NestedRecordScope(t *testing.T) { a5GroupRecordScope(t, a5RunAll(t)) }

func a5GroupRecordScope(t *testing.T, a5Sub a5Runner) {
	for _, panicArm := range []bool{false, true} {
		name := "success"
		if panicArm {
			name = "panic"
		}
		a5Sub("A5-T102/"+name, func(t *testing.T) {
			f := a5InheritedFixture(t, false)
			ctx := a5Shared(t, f)
			parent := &a3Exec{target: "outer"}
			ctx.a3Exec = parent
			m := &a5ScriptMeta{inner: ctx.a3.meta}
			ctx.a3.meta = m
			const fault = "child-prefix-fault"
			if panicArm {
				m.onDep = func(string) { panic(fault) }
			}
			func() {
				if panicArm {
					defer func() {
						if recover() != fault {
							t.Fatal("missing child panic")
						}
					}()
				}
				ctx.sameRunDescendantVerify(f.s, "alpha")
			}()
			if ctx.a3Exec != parent || ctx.overlapNested || m.opens != m.closes || len(ctx.a3.allocs) != 1 {
				t.Fatal("nested pointer/handle escaped")
			}
			child := ctx.a3.allocs[0]
			if panicArm {
				if child.outcome != "prune-completed" || !child.finalized || len(ctx.overlapVerifyMemo) != 0 {
					t.Fatal("panic leaked ownership/memo")
				}
			} else {
				n := ctx.overlapVerifyMemo["alpha"]
				if !n.passed || n.record == nil || n.record.alloc != child || child.finalized || n.record.w1 == child.w1 || !reflect.DeepEqual(n.record.w1.obs, child.w1.obs) {
					t.Fatal("nested receipt not private")
				}
			}
			ctx.closeA3()
			if !slices.Contains(child.trace, "delegate") || child.outcome != "prune-completed" {
				t.Fatal("captured path cleanup failed")
			}
		})
	}
}

func a5T106Snapshot(name string) a5Callback {
	return func(t *testing.T, _ a5Leaf) {
		count := 1
		if name == "two" {
			count = 2
		}
		if !a5NativeErrorCase(t, "snapshot", count) {
			t.Fatal("snapshot error published pending evidence")
		}

	}
}

func a5T110Reset(t *testing.T, _ a5Leaf) {
	if !a5NativeErrorCase(t, "reset", 2) {
		t.Fatal("reset error published pending evidence")
	}

}

func a5T103Clean(t *testing.T, _ a5Leaf) {
	f := a5OwnOrdinary(t)
	ctx := a5Shared(t, f)
	r := a5RunReport(t, ctx, f, "client")
	n := ctx.overlapVerifyMemo["dclient"]
	if !n.passed || n.record == nil || len(n.closure) != 0 || r.ExitCode != 0 || len(r.ClosureExplanations) != 1 {
		t.Fatalf("ordinary child not consumable: %+v exit=%d, own=%v", n, r.ExitCode, r.ClosureExplanations)
	}
	if _, ok := advisoryByCode(r, AdvisoryExplainedByDescendant); !ok {
		t.Fatal("missing clean promotion")
	}

}

func a5T104Inherited(cached bool, fault bool) a5Callback {
	return func(t *testing.T, _ a5Leaf) {
		f := a5InheritedFixture(t, false)
		ctx := a5Shared(t, f)
		if cached {
			ctx.sameRunDescendantVerify(f.s, "alpha")
		}
		if fault {
			m := a5FaultRecord(ctx, "client", "W3", "src/alpha.go", "file")
			r := a5RunReport(t, ctx, f, "client")
			if m.hits != 1 || !a5RecordVeto(r, "self A3 requires physical evidence for dependency paths: execution-present") || !strings.Contains(r.OverlapAssessment.Detail, `"src/alpha.go" in closure-baseline@W3`) {
				t.Fatalf("self W3 did not veto: hits=%d assessment=%+v", m.hits, r.OverlapAssessment)
			}
		} else {
			r := a5RunReport(t, ctx, f, "client")
			a5CleanInherited(t, r, ctx.overlapVerifyMemo["alpha"])
		}
		if ctx.a3.ordinals["alpha"] != 1 || ctx.a3.latch != nil {
			t.Fatal("unexpected rerun or latch")
		}

	}
}

func a5T116Receipt(policy string, receipt bool) a5Callback {
	return func(t *testing.T, _ a5Leaf) {
		f := a5InheritedFixture(t, false)
		ctx := a5Shared(t, f)
		n := ctx.sameRunDescendantVerify(f.s, "alpha")
		if !n.passed || n.record == nil {
			t.Fatal("missing positive")
		}
		n.record.policy = policy
		if policy == "missing-stamp" {
			n.record.policy = ""
		}
		if !receipt {
			n.record = nil
		}
		ctx.overlapVerifyMemo["alpha"] = n
		r := a5RunReport(t, ctx, f, "client")
		if receipt {
			a5CleanInherited(t, r, n)
		} else if !a5RecordVeto(r, "child:alpha A3 requires physical evidence for dependency paths: evidence-unavailable") {
			t.Fatal("accepted missing record")
		}
		if ctx.a3.ordinals["alpha"] != 1 {
			t.Fatal("policy miss reran D")
		}

	}
}

func a5T80Cached(t *testing.T, _ a5Leaf) {
	f := a5InheritedFixture(t, false)
	ctx := a5Shared(t, f)
	n := ctx.sameRunDescendantVerify(f.s, "alpha")
	if !n.passed || n.record == nil || n.record.w1.obs["src/alpha.go"] != "absent" {
		t.Fatal("positive record absent")
	}
	n.record.w1.obs["src/alpha.go"] = "file"
	r := a5RunReport(t, ctx, f, "client")
	if !a5RecordVeto(r, "child:alpha A3 requires physical evidence for dependency paths: execution-present") || !strings.Contains(r.OverlapAssessment.Detail, "shadow-base@W1") {
		t.Fatalf("child W1 not checked: %+v", r.OverlapAssessment)
	}

}
