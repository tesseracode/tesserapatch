//go:build (darwin && !ios) || (linux && !android)

package bindingcorrect

import (
	"os"
	"strconv"
	"strings"
	"testing"

	"github.com/tesseracode/tesserapatch/internal/recipereceipt"
	"github.com/tesseracode/tesserapatch/internal/store"
)

func TestParentProofDiamond(t *testing.T) {
	f := newFixture(t, "sha1")
	drifted(f, "ancestor")
	c := published(t, f, "ancestor")
	old := shaHex("old")
	ids := map[string]string{}
	for _, s := range []string{"left", "right", "stale"} {
		f.land(spec{slug: s, deps: hard("ancestor"), recipe: true, recordedRecipe: &old})
		if s != "stale" {
			f.latest(s).Dependencies[0].ParentRecipeSHA256 = shaHex(f.read(featureRel("ancestor", relRecipe)))
			f.saveManifest(s)
		}
		r := published(t, f, s)
		if r.ProposedBindings.Parents[0].Receipt != c.ReceiptID {
			t.Fatal("missing nested citation")
		}
		ids[s] = r.ReceiptID
	}
	f.land(spec{slug: "native", recipe: true})
	f.land(spec{slug: demo, recipe: true, deps: hard("left", "native", "right")})
	before := f.read(featureRel(demo, relManifest))
	r := published(t, f, demo)
	for _, row := range r.ProposedBindings.Parents {
		if row.Receipt != ids[row.Slug] || row.Recipe.SHA256 != shaHex(f.read(featureRel(row.Slug, relRecipe))) {
			t.Fatalf("bad effective row %+v", row)
		}
	}
	if r.OldBindings.Dependencies[0].ParentRecipeSHA256 != old || f.read(featureRel(demo, relManifest)) != before {
		t.Fatal("rewrote history")
	}
	again := Run(Options{Path: f.root, Slug: demo, ArgCount: 1, AcceptPlan: r.PlanID})
	if again.Result != ResultAlreadyPublished || again.ReceiptID != r.ReceiptID {
		t.Fatalf("repeat: %+v", again.Blockers)
	}
	f.land(spec{slug: "other", recipe: true, deps: hard("left", "stale")})
	bad := f.run("other")
	wantBlocked(t, bad, string(CodeParentReceiptUnavailable), 2)
	found := false
	for _, b := range bad.Blockers {
		if strings.Contains(b.Detail, "stale historical rows") {
			found = true
		}
	}
	if !found {
		t.Fatalf("missing row cause: %+v", bad.Blockers)
	}
	rewriteReceipt(t, f, "ancestor", 1, func(c *recipereceipt.Correction) { c.BlobSetSHA256 = shaHex("not replayed") })
	wantBlocked(t, f.run(demo), string(CodeParentReceiptUnavailable), 2)
}

func parentFixture(t *testing.T) (*fixture, Report) {
	t.Helper()
	f := newFixture(t, "sha1")
	drifted(f, "parent")
	f.land(spec{slug: demo, recipe: true, deps: hard("parent")})
	published(t, f, "parent")
	r := f.run(demo)
	wantEligible(t, r, demo)
	return f, r
}

func TestParentProofRefusals(t *testing.T) {
	f, r := parentFixture(t)
	path := slotRel("parent", 1)
	body := f.read(path)
	rewriteReceipt(t, f, "parent", 1, func(c *recipereceipt.Correction) { c.BlobSetSHA256 = shaHex("not replayed") })
	bad := f.run(demo)
	wantBlocked(t, bad, string(CodeParentReceiptUnavailable), 2)
	found := false
	for _, b := range bad.Blockers {
		if b.Code == string(CodeParentReceiptUnavailable) && strings.Contains(b.Detail, "differs from independently reconstructed receipt") {
			found = true
		}
	}
	if !found {
		t.Fatalf("missing direct reconstruction cause: %+v", bad.Blockers)
	}
	f.write(path, strings.Replace(body, "ir_", "ir_f", 1))
	wantBlocked(t, f.run(demo), string(CodeParentReceiptUnavailable), 2)
	f.write(path, body)
	if err := os.Chmod(f.path(path), 0600); err != nil {
		t.Fatal(err)
	}
	wantBlocked(t, f.run(demo), string(CodeParentReceiptUnavailable), 2)
	if err := os.Chmod(f.path(path), 0644); err != nil {
		t.Fatal(err)
	}
	f.write(LaneDir("parent")+"/junk", "pending")
	wantBlocked(t, f.run(demo), string(CodeParentReceiptUnavailable), 2)
	f.remove(LaneDir("parent") + "/junk")
	f.remove(path)
	f.write(slotRel("parent", 2), body)
	wantBlocked(t, f.run(demo), string(CodeParentReceiptUnavailable), 2)
	f.remove(slotRel("parent", 2))
	f.write(path, body)
	recipe := featureRel("parent", relRecipe)
	original := f.read(recipe)
	f.write(recipe, original+"\n")
	wantBlocked(t, f.run(demo), string(CodeParentUnproved), 2)
	f.write(recipe, original)
	f.land(spec{slug: "peer", recipe: true})
	f.setStatus("parent", store.StateApplied, []store.Dependency{{Slug: "peer", Kind: store.DependencyKindSoft}})
	wantBlocked(t, f.run(demo), string(CodeParentReceiptUnavailable), 2)
	f.setStatus("parent", store.StateApplied, hard(demo))
	wantBlocked(t, f.run(demo), string(CodeGraphCycle), 2)
	if r.ProposedBindings.Parents[0].Receipt == "" {
		t.Fatal("missing citation")
	}

}

func TestParentProofPrepared(t *testing.T) {
	f := newFixture(t, "sha1")
	drifted(f, demo)
	f.land(spec{slug: "child", recipe: true, deps: hard(demo)})
	preview := f.run(demo)
	wantEligible(t, preview, demo)
	stopAccept(t, f, preview.PlanID)
	wantBlocked(t, f.run("child"), string(CodeParentReceiptUnavailable), 2)
}

func TestParentProofAbsentToPresent(t *testing.T) {
	f := newFixture(t, "sha1")
	empty := ""
	f.land(spec{slug: "parent", recipe: true, recordedRecipe: &empty})
	published(t, f, "parent")
	f.land(spec{slug: demo, recipe: true, deps: hard("parent")})
	wantBlocked(t, f.run(demo), string(CodeParentReceiptUnavailable), 2)
}

func TestParentProofDistinctLimit(t *testing.T) {
	p := parentProofs{members: map[string]bool{demo: true}}
	for i := range 256 {
		p.members["parent-"+strconv.Itoa(i)] = true
	}
	if err := p.checkLimit(); err != nil {
		t.Fatalf("256 distinct parents: %v", err)
	}
	p.members["overflow"] = true
	if err := p.checkLimit(); err == nil || recipereceipt.CodeOf(err) != recipereceipt.CodeLimitExceeded {
		t.Fatalf("257th distinct parent: %v", err)
	}
}

func TestParentProofSharedBudgetAndPlan(t *testing.T) {
	f, r := parentFixture(t)
	opts := Options{Path: f.root, Slug: demo, ArgCount: 1}
	run := func(precharge int64) (Report, int64) {
		c, err := discover(f.root)
		if err != nil {
			t.Fatal(err)
		}
		defer c.close()
		if err := c.budget.Charge(precharge); err != nil {
			t.Fatal(err)
		}
		rep := assessCaptured(opts, c)
		return rep, c.budget.Used()
	}
	rep, used := run(0)
	wantEligible(t, rep, demo)
	rep, _ = run(recipereceipt.MaxTotalProofBytes - used + 1)
	wantBlocked(t, rep, string(recipereceipt.CodeLimitExceeded), 2)
	f.mkdir(LaneDir("parent"))
	if got := f.run(demo); got.PlanID != r.PlanID {
		t.Fatalf("empty lane changed plan: %+v", got.Blockers)
	}
	path := slotRel("parent", 1)
	f.write("replacement", f.read(path))
	if err := os.Rename(f.path("replacement"), f.path(path)); err != nil {
		t.Fatal(err)
	}
	next := f.run(demo)
	wantEligible(t, next, demo)
	if next.PlanID == r.PlanID || next.ReceiptID != r.ReceiptID {
		t.Fatal("parent file identity must affect only the plan")
	}
	opts.AcceptPlan = r.PlanID
	wantBlocked(t, Run(opts), string(CodeStalePlan), 2)
}

func TestParentProofInstallationDrift(t *testing.T) {
	f, r := parentFixture(t)
	path := slotRel("parent", 1)
	body := f.read(path)
	opts := Options{Path: f.root, Slug: demo, ArgCount: 1, AcceptPlan: r.PlanID}
	changed := false
	discardBoundaryHook = func(point string) error {
		if point == "prepared-dir-synced" {
			changed = true
			f.write(path, "{}\n")
		}
		return nil
	}
	t.Cleanup(func() { discardBoundaryHook = nil; testHookBeforeRecheck = nil })
	rep := Run(opts)
	discardBoundaryHook = nil
	if !changed || rep.Exit == 0 {
		t.Fatalf("install drift accepted: %+v", rep.Blockers)
	}
	if _, ok := f.readMaybe(slotRel(demo, 1)); ok {
		t.Fatal("installed despite drift")
	}
	f.write(path, body)
	n := 0
	testHookBeforeRecheck = func() {
		n++
		if n == 4 {
			f.write(path, "{}\n")
		}
	}
	rep = Run(opts)
	testHookBeforeRecheck = nil
	if n != 4 || rep.Exit == 0 {
		t.Fatalf("resume rechecks=%d: %+v", n, rep.Blockers)
	}
	if _, ok := f.readMaybe(slotRel(demo, 1)); ok {
		t.Fatal("resumed despite drift")
	}
	f.write(path, body)
	if rep = Run(opts); rep.Result != ResultAccepted {
		t.Fatalf("restored resume: %+v", rep.Blockers)
	}
}
