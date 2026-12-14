//go:build (darwin && !ios) || (linux && !android)

package bindingcorrect

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/tesseracode/tesserapatch/internal/recipereceipt"
	"github.com/tesseracode/tesserapatch/internal/store"
)

const demo = "demo"

// caseA is research case A: the recipe bytes changed after the
// generation was recorded, the canonical patch bytes did not, and the
// landing trailers name the live recipe.
func caseA(t *testing.T, format string) (*fixture, landed, string) {
	t.Helper()
	f := newFixture(t, format)
	old := shaHex(recipeJSON(demo))
	l := f.land(spec{slug: demo, recipe: true, recordedRecipe: &old})
	return f, l, old
}

func TestCaseARecipeBytesChanged(t *testing.T) {
	for _, format := range []string{"sha1", "sha256"} {
		t.Run(format, func(t *testing.T) {
			f, l, old := caseA(t, format)
			rep := f.run(demo)
			wantEligible(t, rep, demo)
			if rep.ObjectFormat != format || rep.HeadCommit != l.commit {
				t.Fatalf("head %s format %s", rep.HeadCommit, rep.ObjectFormat)
			}
			if rep.OldBindings.RecipeSHA256 != old || rep.ProposedBindings.Recipe.SHA256 != l.recipeSHA {
				t.Fatalf("old %s proposed %+v", rep.OldBindings.RecipeSHA256, rep.ProposedBindings.Recipe)
			}
			if rep.Landing == nil || rep.Landing.Commit != l.commit || rep.Landing.Parent != l.base || rep.Base.BaseCommit != l.base {
				t.Fatalf("landing %+v base %+v", rep.Landing, rep.Base)
			}
			if !rep.Subject.GenerationIDMatch || rep.Subject.Generation != 1 {
				t.Fatalf("subject %+v", rep.Subject)
			}
			for _, c := range rep.ProofScope {
				if c.Result == resultFailed || c.Result == resultNotEvaluated {
					t.Fatalf("check %s %s", c.Name, c.Result)
				}
			}
			if rep.Diagnostic == nil || rep.Diagnostic.SubjectProof != "pass" || rep.Diagnostic.FirstInconsistent != nil {
				t.Fatalf("diagnostic %+v", rep.Diagnostic)
			}
			if rep.Dependents == nil || rep.Dependents.State != DependentsComplete || len(rep.Dependents.Entries) != 0 {
				t.Fatalf("dependents %+v", rep.Dependents)
			}
			if len(rep.Unknowns) != 3 {
				t.Fatalf("unknowns %v", rep.Unknowns)
			}
			var js bytes.Buffer
			if err := rep.WriteJSON(&js); err != nil {
				t.Fatal(err)
			}
			var doc map[string]any
			if err := json.Unmarshal(js.Bytes(), &doc); err != nil {
				t.Fatal(err)
			}
			if doc["schema"] != Schema || doc["schema_version"] != float64(SchemaVersion) || doc["result"] != ResultEligible || doc["plan_id"] != rep.PlanID {
				t.Fatalf("json envelope %v", doc)
			}
			var human bytes.Buffer
			if err := rep.WriteHuman(&human); err != nil {
				t.Fatal(err)
			}
			for _, out := range []string{js.String(), human.String()} {
				if strings.Contains(out, strings.TrimSpace(l.content)) {
					t.Fatalf("report carries a file body:\n%s", out)
				}
			}
			if !strings.Contains(human.String(), "plan id: "+rep.PlanID) {
				t.Fatalf("human report:\n%s", human.String())
			}
		})
	}
}

func TestPlanIDDeterministic(t *testing.T) {
	f, _, _ := caseA(t, "sha1")
	first := f.run(demo)
	second := f.run(demo)
	wantEligible(t, first, demo)
	if first.PlanID != second.PlanID || first.ReceiptID != second.ReceiptID {
		t.Fatalf("identical state, different IDs: %s %s", first.PlanID, second.PlanID)
	}
	f.write(".tpatch/config.yaml", "features_dependencies: true\n# reviewed\n")
	changed := f.run(demo)
	wantEligible(t, changed, demo)
	if changed.PlanID == first.PlanID {
		t.Fatal("a changed workspace input kept the plan ID")
	}
	f.write(".tpatch/config.yaml", "features_dependencies: true\n")
	f.git("commit", "-q", "--allow-empty", "-m", "unrelated")
	moved := f.run(demo)
	wantEligible(t, moved, demo)
	if moved.PlanID == first.PlanID || moved.HeadCommit == first.HeadCommit {
		t.Fatal("a moved HEAD kept the plan ID")
	}
}

func captureImage(t *testing.T, f *fixture, slug string) (Report, []byte) {
	t.Helper()
	var image []byte
	testHookReceipt = func(b []byte) { image = append([]byte(nil), b...) }
	defer func() { testHookReceipt = nil }()
	rep := f.run(slug)
	if image == nil {
		t.Fatalf("no receipt image: %s %+v", rep.Result, rep.Blockers)
	}
	return rep, image
}

func TestPlantedFinal(t *testing.T) {
	t.Run("identical", func(t *testing.T) {
		f, _, _ := caseA(t, "sha1")
		rep, image := captureImage(t, f, demo)
		wantEligible(t, rep, demo)
		c, id, err := recipereceipt.DecodeCorrectionAt(demo, 1, image)
		if err != nil || id != rep.ReceiptID || c.Feature != demo {
			t.Fatalf("receipt image does not decode to %s: %v", rep.ReceiptID, err)
		}
		f.write(slotRel(demo, 1), string(image))
		again := f.run(demo)
		if again.Result != ResultAlreadyPublished || again.Exit != 0 || again.Slot.State != SlotIdentical || again.ReceiptID != rep.ReceiptID {
			t.Fatalf("want already-published, got %s %+v %+v", again.Result, again.Slot, again.Blockers)
		}
		if again.PlanID != rep.PlanID || again.WriteSet != nil {
			t.Fatalf("already-published lost the exact no-op plan: %+v", again)
		}
	})
	t.Run("competing", func(t *testing.T) {
		f, _, _ := caseA(t, "sha1")
		_, image := captureImage(t, f, demo)
		c, _, err := recipereceipt.DecodeCorrection(image)
		if err != nil {
			t.Fatal(err)
		}
		c.BlobSetSHA256 = shaHex("another landing")
		_, other, err := c.Encode()
		if err != nil {
			t.Fatal(err)
		}
		f.write(slotRel(demo, 1), string(other))
		rep := f.run(demo)
		wantBlocked(t, rep, string(recipereceipt.CodeBindingConflict), recipereceipt.ExitPolicy)
		if rep.Slot.State != SlotCompeting {
			t.Fatalf("slot %+v", rep.Slot)
		}
	})
	t.Run("invalid", func(t *testing.T) {
		f, _, _ := caseA(t, "sha1")
		f.write(slotRel(demo, 1), "{}\n")
		rep := f.run(demo)
		wantBlocked(t, rep, string(recipereceipt.CodeBindingMalformed), recipereceipt.ExitPolicy)
		if rep.Slot.State != SlotInvalid {
			t.Fatalf("slot %+v", rep.Slot)
		}
	})
}

// TestCaseBStaleParentCopy: the child recorded a stale copy of a
// self-consistent parent's patch hash.
func TestCaseBStaleParentCopy(t *testing.T) {
	f := newFixture(t, "sha1")
	p := f.land(spec{slug: "parent", recipe: true})
	pl := f.latest("parent")
	rows := []store.GenerationDependency{{Slug: "parent", Kind: store.DependencyKindHard, ParentGeneration: 1,
		ParentPatchSHA256: shaHex("stale copy"), ParentRecipeSHA256: pl.RecipeSHA256}}
	f.land(spec{slug: "child", deps: hard("parent"), rows: rows, recipe: true})

	rep := f.run("child")
	wantEligible(t, rep, "child")
	if len(rep.ProposedBindings.Parents) != 1 || rep.ProposedBindings.Parents[0].Landing.Commit != p.commit ||
		rep.ProposedBindings.Parents[0].Patch.SHA256 != pl.PatchSHA256 {
		t.Fatalf("parents %+v", rep.ProposedBindings.Parents)
	}
	if rep.OldBindings.Dependencies[0].ParentPatchSHA256 != shaHex("stale copy") {
		t.Fatalf("old rows %+v", rep.OldBindings.Dependencies)
	}
	d := rep.Diagnostic.FirstInconsistent
	if d == nil || d.Child != "child" || d.Parent != "parent" || d.State != EdgeInconsistent {
		t.Fatalf("diagnostic %+v", rep.Diagnostic)
	}

	parent := f.run("parent")
	if parent.Result != ResultNotNeeded || parent.Exit != 0 {
		t.Fatalf("parent %s %+v", parent.Result, parent.Blockers)
	}
	if len(parent.Dependents.Entries) != 1 || parent.Dependents.Entries[0].Slug != "child" ||
		parent.Dependents.Entries[0].Classification != "direct-live-and-historical" {
		t.Fatalf("parent dependents %+v", parent.Dependents)
	}
}

// TestCaseCSubstitution: alpha generation 3 is replaced prospectively
// by beta generation 5, with a reviewed statement.
func TestCaseCSubstitution(t *testing.T) {
	f := newFixture(t, "sha1")
	f.land(spec{slug: "alpha", prior: 2})
	f.land(spec{slug: "beta", prior: 4})
	f.land(spec{slug: "subj", deps: hard("alpha"), recipe: true})
	if f.latest("subj").Dependencies[0].ParentGeneration != 3 {
		t.Fatal("fixture: alpha is not at generation 3")
	}
	f.setStatus("subj", store.StateApplied, hard("beta"))

	wantBlocked(t, f.run("subj"), string(CodeStatementMissing), recipereceipt.ExitPolicy)

	stmt := featureRel("subj", relStatements+"/beta.md")
	f.write(stmt, "")
	wantBlocked(t, f.run("subj"), string(CodeStatementInvalid), recipereceipt.ExitPolicy)
	f.write(stmt, "\xff\xfe")
	wantBlocked(t, f.run("subj"), string(CodeStatementInvalid), recipereceipt.ExitPolicy)
	f.write(stmt, strings.Repeat("x", 64*1024+1))
	wantBlocked(t, f.run("subj"), string(CodeStatementInvalid), recipereceipt.ExitPolicy)

	f.write(stmt, "beta provides everything alpha provided\n")
	rep := f.run("subj")
	wantEligible(t, rep, "subj")
	pb := rep.ProposedBindings
	if len(pb.Parents) != 1 || pb.Parents[0].Slug != "beta" || pb.Parents[0].Generation != 5 {
		t.Fatalf("parents %+v", pb.Parents)
	}
	if len(pb.Statements) != 1 || pb.Statements[0].Parent != "beta" || pb.Statements[0].File.SHA256 != shaHex("beta provides everything alpha provided\n") {
		t.Fatalf("statements %+v", pb.Statements)
	}
	if rep.OldBindings.Dependencies[0].Slug != "alpha" {
		t.Fatalf("old rows %+v", rep.OldBindings.Dependencies)
	}
}

// TestCaseEHardEdgeAdded: a hard edge declared after the child's
// generation 1 was recorded.
func TestCaseEHardEdgeAdded(t *testing.T) {
	f := newFixture(t, "sha1")
	f.land(spec{slug: "parent"})
	f.land(spec{slug: "child"})
	f.setStatus("child", store.StateApplied, hard("parent"))
	rep := f.run("child")
	wantEligible(t, rep, "child")
	if len(rep.OldBindings.Dependencies) != 0 || len(rep.ProposedBindings.Parents) != 1 || len(rep.ProposedBindings.Statements) != 0 {
		t.Fatalf("old %+v proposed %+v", rep.OldBindings, rep.ProposedBindings)
	}
	if rep.Diagnostic.FirstInconsistent == nil || rep.Diagnostic.FirstInconsistent.Parent != "parent" {
		t.Fatalf("diagnostic %+v", rep.Diagnostic)
	}
}

// TestInconsistentEdgeDiagnostic is the 2026-12-11 shape: G -> I -> C,
// where I recorded G's previous generation. C itself needs nothing; the
// first inconsistent edge is I -> G and C's own proof passes.
func TestInconsistentEdgeDiagnostic(t *testing.T) {
	f := newFixture(t, "sha1")
	f.land(spec{slug: "g", recipe: true})
	f.land(spec{slug: "i", deps: hard("g")})
	f.land(spec{slug: "g", recipe: true})
	f.land(spec{slug: "c", deps: hard("i")})

	rep := f.run("c")
	if rep.Result != ResultNotNeeded || rep.Exit != 0 {
		t.Fatalf("c: %s %+v", rep.Result, rep.Blockers)
	}
	d := rep.Diagnostic
	if d == nil || d.FirstInconsistent == nil || d.FirstInconsistent.Child != "i" || d.FirstInconsistent.Parent != "g" ||
		d.FirstInconsistent.State != EdgeInconsistent || d.SubjectProof != "pass" {
		t.Fatalf("diagnostic %+v", d)
	}
	var sawCI bool
	for _, e := range d.Edges {
		if e.Child == "c" && e.Parent == "i" {
			sawCI = e.State == EdgeConsistent
		}
	}
	if !sawCI {
		t.Fatalf("edges %+v", d.Edges)
	}

	ri := f.run("i")
	wantEligible(t, ri, "i")
	if len(ri.Dependents.Entries) != 1 || ri.Dependents.Entries[0].Slug != "c" || !ri.Dependents.Entries[0].Live {
		t.Fatalf("i dependents %+v", ri.Dependents)
	}
	rg := f.run("g")
	if rg.Result != ResultNotNeeded {
		t.Fatalf("g: %s %+v", rg.Result, rg.Blockers)
	}
	var transitive bool
	for _, e := range rg.Dependents.Entries {
		if e.Slug == "c" && e.Classification == "transitive" && e.Via == "i" {
			transitive = true
		}
	}
	if !transitive {
		t.Fatalf("g dependents %+v", rg.Dependents)
	}
}

// TestZeroWriteAccessTimeProbe separates the two halves of A6 (OL-D110
// R5). Every attribute except access time must be unchanged: that is
// the application-write evidence. Access time is qualified separately:
// a freshly written scratch control file, like the fixture's, shows
// whether this host updates atime on an ordinary read at all. Where it
// does not, the assessment must change no atime either. Where it does
// (APFS by default, Linux relatime/strictatime), the kernel's access-time
// updates from reads, Git subprocesses included, are not tpatch writes;
// the test records them and never restores timestamps.
func TestZeroWriteAccessTimeProbe(t *testing.T) {
	f, _, _ := caseA(t, "sha1")
	before := treeState(t, f.dir)
	beforeA := atimes(t, f.dir)
	rep := Run(Options{Path: f.root, Slug: demo, ArgCount: 1})
	afterA := atimes(t, f.dir)
	assertSameTree(t, before, treeState(t, f.dir))
	wantEligible(t, rep, demo)

	var changed []string
	for p, a := range beforeA {
		if afterA[p] != a {
			changed = append(changed, p)
		}
	}
	sort.Strings(changed)

	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "control"), []byte("control\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	a0 := atimes(t, dir)["control"]
	time.Sleep(20 * time.Millisecond)
	if _, err := os.ReadFile(filepath.Join(dir, "control")); err != nil {
		t.Fatal(err)
	}
	a1 := atimes(t, dir)["control"]

	if a0 == a1 {
		if len(changed) > 0 {
			t.Fatalf("this host does not update atime on reads, yet the assessment changed the atime of %v", changed)
		}
		t.Log("literal atime preservation holds on this host: no access time changed")
		return
	}
	t.Logf("OL-D110 R5 exclusion: this host updates access times on ordinary reads; the assessment's reads and its Git subprocesses changed the atime of %d entries (%v). These are kernel access-time updates, not tpatch writes; every other attribute is unchanged.", len(changed), changed)
}

func TestRequestRefusals(t *testing.T) {
	f, _, _ := caseA(t, "sha1")
	rep := Run(Options{Path: f.root, Slug: demo, ArgCount: 2})
	wantBlocked(t, rep, string(recipereceipt.CodeUsage), recipereceipt.ExitIO)
	before := treeState(t, f.dir)
	rep = Run(Options{Path: f.root, Slug: "Not A Slug", ArgCount: 1})
	assertSameTree(t, before, treeState(t, f.dir))
	wantBlocked(t, rep, string(recipereceipt.CodeSlugInvalid), recipereceipt.ExitPolicy)
	wantBlocked(t, f.run("ghost"), string(CodeFeatureAbsent), recipereceipt.ExitPolicy)
}

// TestEveryBlockerListed: independent blockers are all reported, and
// checks whose prerequisites failed are not evaluated, never passed.
func TestEveryBlockerListed(t *testing.T) {
	f := newFixture(t, "sha1")
	f.land(spec{slug: demo, deps: hard("ghost"), noTrailers: true})
	f.write(".tpatch/local/land-journal/demo.json", "{}\n")
	rep := f.run(demo)
	for _, code := range []string{string(CodeParentMissing), string(recipereceipt.CodeRecoveryRequired), string(CodeLandingAbsent)} {
		wantBlocked(t, rep, code, recipereceipt.ExitPolicy)
	}
	for _, name := range []string{checkForward, checkReverse, checkPatchID} {
		found := false
		for _, n := range rep.NotEvaluated {
			found = found || n == name
		}
		if !found {
			t.Fatalf("%s not reported as not evaluated: %v", name, rep.NotEvaluated)
		}
	}
	if rep.Diagnostic == nil || rep.Diagnostic.SubjectProof != "fail" ||
		!strings.HasPrefix(rep.Diagnostic.SubjectProofDetail, string(CodeLandingAbsent)+":") {
		t.Fatalf("diagnostic %+v", rep.Diagnostic)
	}
}
