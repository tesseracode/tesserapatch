package workflow

import (
	"strings"
	"testing"
)

func TestA5RecipeDependencyBoundaries(t *testing.T) {
	for _, s := range []struct{ row, name, op, existing, token string }{
		{"A5-T63", "nfd", "src/cafe\u0301.go", "src/cafe\u0301.go", a3TokNonASCIIPath},
		{"A5-T70", "dot", "src/./new.go", "src/new.go", a3TokNonCanonicalPath},
		{"A5-T70", "empty", "src//new.go", "src/new.go", a3TokNonCanonicalPath},
	} {
		for _, who := range []string{"target", "member", "sibling"} {
			t.Run(s.row+"/"+s.name+"/"+who, func(t *testing.T) {
				op := RecipeOperation{Type: "write-file", Path: s.op, Content: "new content\n", PreimageHash: a5Empty()}
				if who == "sibling" {
					f := a5InheritedFixture(t, false)
					f.edit(s.existing, "existing content\n")
					f.feature("zulu", "client")
					f.a5LandOps("zulu", []RecipeOperation{op}, "src/mid.txt", a5Body("ZULU"))
					ctx := a5Shared(t, f)
					d := ctx.sameRunDescendantVerify(f.s, "alpha")
					if !d.passed || len(d.closure) == 0 {
						t.Fatal("valid cached A3-dependent child required")
					}
					r := a5RunReport(t, ctx, f, "client")
					if !a5RecordVeto(r, s.token+": self ") || !strings.Contains(r.OverlapAssessment.Detail, "zulu recipe-op") || r.OverlapAssessment.Descendants[0].Slug != "alpha" {
						t.Fatalf("sibling path did not veto cached child: %+v", r.OverlapAssessment)
					}
					return
				}
				f := newA5Fixture(t)
				mustGit(t, f.root, "config", "core.precomposeUnicode", "false")
				f.edit(s.existing, "existing content\n")
				wantMember := "provider"
				if who == "member" {
					wantMember = "sdkp"
					f.feature(wantMember)
					f.a5LandOps(wantMember, []RecipeOperation{op}, a5SDK, a5Body("SDKP"))
				}
				f.upgrade()
				f.feature("client", wantMember)
				var ops []RecipeOperation
				if who == "target" {
					ops = []RecipeOperation{op}
				}
				f.a5LandOps("client", ops, a5Client, a5Body("CLIENT"))
				mustGit(t, f.root, "config", "core.precomposeUnicode", "true")
				r := f.verify("client")
				a5RequireRefused(t, r, wantMember, s.token)
				if !strings.Contains(checkByID(t, r, CheckRecipeReplayClean).Remediation, "recipe-op") {
					t.Fatal("refusal did not name the recipe operand")
				}
			})
		}
	}
	for _, collides := range []bool{false, true} {
		name := "valid"
		if collides {
			name = "real-collision"
		}
		t.Run("A5-T63/A5-T70/ascii-control/"+name, func(t *testing.T) {
			f := newA5Fixture(t)
			if collides {
				f.edit("src/new.go", "different\n")
			}
			f.upgrade()
			f.feature("client", "provider")
			f.a5LandOps("client", []RecipeOperation{{Type: "write-file", Path: "src/new.go", Content: "new\n", PreimageHash: a5Empty()}}, a5Client, a5Body("CLIENT"))
			r := f.verify("client")
			if collides {
				c := checkByID(t, r, CheckWriteFilePreimageFresh)
				if r.ExitCode != 2 || c.Passed || !strings.Contains(c.Remediation, "new-file collision") {
					t.Fatalf("real V10 collision passed: %+v", c)
				}
			} else if r.ExitCode != 0 || len(r.ClosureExplanations) != 1 {
				t.Fatalf("legal recipe did not explain: %+v", r)
			}
		})
	}
}

func TestA5StickyAcrossNestedReturn(t *testing.T) {
	for _, fault := range []string{"rewrite", "selection", "query"} {
		t.Run("A5-T68/"+fault, func(t *testing.T) {
			f := a5InheritedFixture(t, false)
			f.feature("later", "provider")
			f.land("later", "src/mid.txt", a5Body("LATER"), true)
			ctx := a5Shared(t, f)
			saved := a3AdmitContextHook
			defer func() { a3AdmitContextHook = saved }()
			fired := false
			a3AdmitContextHook = func(dir, lab string) *a3Refusal {
				if lab == "root" && ctx.overlapNested && !fired {
					fired = true
					switch fault {
					case "rewrite":
						return a3ReplacedRefusal("refs/replace/")
					case "selection":
						return a3SelectionRefusal([]string{"core.worktree"})
					default:
						return a3Refuse(a3TokQueryFailed, "config-names@root")
					}
				}
				return saved(dir, lab)
			}
			r, err := ctx.runNestedVerify(f.s, "alpha")
			if err != nil {
				t.Fatal(err)
			}
			if !fired || ctx.a3.latch == nil || len(ctx.a3.closureMemo) == 0 {
				t.Fatal("withdrawal before dependent proof precondition")
			}
			a5RequireDependentWithdrawal(t, r, ctx.a3.latch.detail)
			first := ctx.a3.latch.String()
			a3AdmitContextHook = saved
			before := len(ctx.a3.closureMemo)
			for _, slug := range []string{"alpha", "later"} {
				n := a5RunReport(t, ctx, f, slug)
				a5RequireRefused(t, n, "provider", a3TokContextInvalidated)
				if !strings.Contains(checkByID(t, n, CheckRecipeReplayClean).Remediation, first) || len(ctx.a3.closureMemo) != before {
					t.Fatal("fresh or cached proof crossed latch")
				}
			}
		})
	}
}
