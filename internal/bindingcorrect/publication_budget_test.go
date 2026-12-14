//go:build (darwin && !ios) || (linux && !android)

package bindingcorrect

import (
	"fmt"
	"strings"
	"testing"

	"github.com/tesseracode/tesserapatch/internal/recipereceipt"
	"github.com/tesseracode/tesserapatch/internal/store"
)

func TestCorrectionMutuallyExclusiveModes(t *testing.T) {
	rep := Run(Options{AcceptPlan: "unused", DiscardPlan: "unused"})
	if rep.Schema != Schema || rep.SchemaVersion != SchemaVersion {
		t.Fatalf("usage report lost its schema: %+v", rep)
	}
	wantBlocked(t, rep, string(recipereceipt.CodeUsage), recipereceipt.ExitIO)
}

func TestCorrectionSessionBudgetAcrossClosure(t *testing.T) {
	f := newFixture(t, "sha1")
	var parents []string
	for i := 0; i < 6; i++ {
		slug := fmt.Sprintf("parent-%d", i)
		parents = append(parents, slug)
		f.land(spec{slug: slug, recipe: true, content: strings.Repeat(fmt.Sprintf("line-%d\n", i), 300000)})
	}
	f.land(spec{slug: "old"})
	landDemo(f, spec{deps: hard("old")})
	f.setStatus(demo, store.StateApplied, hard(parents...))
	for _, slug := range parents {
		f.write(featureRel(demo, relStatements+"/"+slug+".md"), "reviewed replacement\n")
	}
	rep := f.run(demo)
	wantBlocked(t, rep, string(recipereceipt.CodeLimitExceeded), recipereceipt.ExitPolicy)
}

func TestCorrectionBudgetExactBoundary(t *testing.T) {
	f, _, _ := caseA(t, "sha1")
	f.write("one", "x")
	f.write("two", "y")
	c, err := discover(f.root)
	if err != nil {
		t.Fatal(err)
	}
	defer c.close()
	if err := c.budget.Charge(recipereceipt.MaxTotalProofBytes - 1); err != nil {
		t.Fatal(err)
	}
	before := treeState(t, f.dir)
	if _, err := c.read("one", 1); err != nil {
		t.Fatal(err)
	}
	if _, err := c.read("one", 1); err != nil {
		t.Fatal("cached read was charged twice:", err)
	}
	if _, err := c.read("two", 1); recipereceipt.CodeOf(err) != recipereceipt.CodeLimitExceeded {
		t.Fatalf("cap+1: %v", err)
	}
	assertSameTree(t, before, treeState(t, f.dir))
}
