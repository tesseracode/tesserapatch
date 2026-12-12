//go:build darwin || linux

package recipeassess

import (
	"bytes"
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	"github.com/tesseracode/tesserapatch/internal/recipereceipt"
	"github.com/tesseracode/tesserapatch/internal/store"
)

// A fresh manual checkpoint is validated at the captured HEAD: the
// report carries exactly the receipt an independent build of the same
// subject would encode, the closed manual write-role registry and no
// publication.
func TestAssessManualFreshEligibleExactFields(t *testing.T) {
	f := newFixture(t)
	head := f.head()
	rep := f.run(ActionAssess)
	wantResult(t, rep, ResultEligible)

	gate := f.gate(head, "a.txt")
	r, id, _ := f.expectedReceipt(recipereceipt.KindManualRecipeAcceptance, head, []recipereceipt.GateResult{gate}, recipereceipt.Prerequisites{})
	if rep.ReceiptID != id {
		t.Fatalf("receipt ID %s, independent %s", rep.ReceiptID, id)
	}
	want := Report{
		SchemaVersion: 1, Action: ActionAssess, Feature: slug, Origin: "manual-recipe-acceptance",
		Result: ResultEligible, BaseSource: "checkpoint-head", BaseCommit: head, HeadCommit: head, ObjectFormat: "sha1",
		Recipe: &Identity{Path: featureRel(relRecipe), Present: true, SHA256: r.Recipe.SHA256, Length: r.Recipe.Length, Mode: 0o644},
		ProofScope: []ProofRow{{Op: 1, Type: "write-file", Path: "a.txt", Gate: "sha256-match",
			SHA256: gate.SHA256, Blob: gate.Blob, GitMode: "100644"}},
		PriorBinding:    &PriorBinding{PriorProvenance: Identity{Path: featureRel(relProvenance)}, Prerequisites: r.Prerequisites},
		FinalWriteRoles: []string{"receipt", "status", "index", "event", "summary"},
		ReceiptID:       id, PlanID: rep.PlanID, Note: noteEligible,
	}
	if !reflect.DeepEqual(rep, want) {
		t.Fatalf("report:\n got %+v\nwant %+v", rep, want)
	}

	var buf bytes.Buffer
	if err := rep.WriteJSON(&buf); err != nil {
		t.Fatal(err)
	}
	var generic map[string]any
	if err := json.Unmarshal(buf.Bytes(), &generic); err != nil {
		t.Fatal(err)
	}
	keys := make([]string, 0, len(generic))
	for k := range generic {
		keys = append(keys, k)
	}
	wantKeys := []string{"action", "base_commit", "base_source", "feature", "final_write_roles", "head_commit",
		"object_format", "origin", "plan_id", "prior_binding", "proof_scope", "publication_supported", "receipt_id",
		"recipe", "result", "schema_version"}
	if strings.Join(sortedStrings(keys), ",") != strings.Join(wantKeys, ",") {
		t.Fatalf("JSON members %v", sortedStrings(keys))
	}
	if strings.Contains(buf.String(), "bye") {
		t.Fatal("JSON report prints a recipe body")
	}
	buf.Reset()
	if err := rep.WriteHuman(&buf); err != nil {
		t.Fatal(err)
	}
	for _, s := range []string{"publication supported: false", "plan id: " + rep.PlanID, "not evidence that the recipe was generated there"} {
		if !strings.Contains(buf.String(), s) {
			t.Fatalf("human report lacks %q:\n%s", s, buf.String())
		}
	}
	if strings.Contains(buf.String(), "bye") {
		t.Fatal("human report prints a recipe body")
	}
}

func sortedStrings(s []string) []string {
	out := append([]string(nil), s...)
	for i := 1; i < len(out); i++ {
		for j := i; j > 0 && out[j] < out[j-1]; j-- {
			out[j], out[j-1] = out[j-1], out[j]
		}
	}
	return out
}

// Historical adoption validates at the base the committed and live
// status record, never at HEAD.
func TestAssessAdoptEligibleExactFields(t *testing.T) {
	f, base, head := newAdoptFixture(t)
	rep := f.run(ActionAdopt)
	wantResult(t, rep, ResultEligible)
	gate := f.gate(base, "a.txt")
	r, id, _ := f.expectedReceipt(recipereceipt.KindLegacyRecipeAdoption, base, []recipereceipt.GateResult{gate}, recipereceipt.Prerequisites{})
	want := Report{
		SchemaVersion: 1, Action: ActionAdopt, Feature: slug, Origin: "legacy-recipe-adoption",
		Result: ResultEligible, BaseSource: "status-apply-base", BaseCommit: base, HeadCommit: head, ObjectFormat: "sha1",
		Recipe: &Identity{Path: featureRel(relRecipe), Present: true, SHA256: r.Recipe.SHA256, Length: r.Recipe.Length, Mode: 0o644},
		ProofScope: []ProofRow{{Op: 1, Type: "write-file", Path: "a.txt", Gate: "sha256-match",
			SHA256: gate.SHA256, Blob: gate.Blob, GitMode: "100644"}},
		PriorBinding:    &PriorBinding{PriorProvenance: Identity{Path: featureRel(relProvenance)}, Prerequisites: r.Prerequisites},
		FinalWriteRoles: []string{"receipt"},
		ReceiptID:       id, PlanID: rep.PlanID, Note: noteEligible,
	}
	if !reflect.DeepEqual(rep, want) {
		t.Fatalf("report:\n got %+v\nwant %+v", rep, want)
	}
}

// A provenance sidecar whose base is the checkpoint HEAD is bound as
// the prior provenance identity, not replaced.
func TestAssessManualBindsPriorProvenance(t *testing.T) {
	f := newFixture(t)
	head := f.head()
	f.write(featureRel(relProvenance), `{"base_commit":"`+head+`","generated_at":"2020-01-01T00:00:00Z","recipe_sha256":"`+shaHex(f.read(featureRel(relRecipe)))+`"}`)
	rep := f.run(ActionAssess)
	wantResult(t, rep, ResultEligible)
	_, id, _ := f.expectedReceipt(recipereceipt.KindManualRecipeAcceptance, head, []recipereceipt.GateResult{f.gate(head, "a.txt")}, recipereceipt.Prerequisites{})
	prov := f.identity(featureRel(relProvenance))
	if rep.ReceiptID != id || !rep.PriorBinding.PriorProvenance.Present || rep.PriorBinding.PriorProvenance.SHA256 != prov.SHA256 {
		t.Fatalf("prior provenance not bound: %+v", rep.PriorBinding)
	}
}

// Only the declared created_by parents reach the prerequisite digest;
// other declared dependencies do not.
func TestAssessPrerequisiteDigestUsesCreatedByParents(t *testing.T) {
	f := newFixture(t)
	f.write("b.txt", "parent\n")
	head := f.commit("parent output")
	s := baseStatus()
	s.DependsOn = []store.Dependency{{Slug: "parent", Kind: "hard"}, {Slug: "sibling", Kind: "soft"}}
	f.setStatus(s)
	f.setRecipe(recipeJSON(slug, writeOp("a.txt", "bye\n", gateOf("hi\n")),
		`{"type":"append-file","path":"b.txt","content":"more\n","created_by":"parent"}`))
	rep := f.run(ActionAssess)
	wantResult(t, rep, ResultEligible)
	pre := recipereceipt.Prerequisites{EffectiveDAG: true, DependsOn: []recipereceipt.Dependency{{Slug: "parent", Kind: "hard"}, {Slug: "sibling", Kind: "soft"}}}
	_, id, _ := f.expectedReceipt(recipereceipt.KindManualRecipeAcceptance, head,
		[]recipereceipt.GateResult{f.gate(head, "a.txt"), {Kind: recipereceipt.GateNotWriteFile}}, pre)
	if rep.ReceiptID != id {
		t.Fatalf("receipt %s, independent %s", rep.ReceiptID, id)
	}
	only, _, _ := f.expectedReceipt(recipereceipt.KindManualRecipeAcceptance, head,
		[]recipereceipt.GateResult{f.gate(head, "a.txt"), {Kind: recipereceipt.GateNotWriteFile}},
		recipereceipt.Prerequisites{EffectiveDAG: true, DependsOn: []recipereceipt.Dependency{{Slug: "parent", Kind: "hard"}}})
	if rep.PriorBinding.Prerequisites != only.Prerequisites {
		t.Fatal("an undeclared-by-operation dependency reached the prerequisite digest")
	}
}

// Ungated historical recipes need no receipt: not-needed, exit 0, no
// plan, before any base is selected (a missing base does not matter).
func TestAssessAdoptNotNeeded(t *testing.T) {
	f := newFixture(t)
	f.setRecipe(recipeJSON(slug, writeOp("a.txt", "bye\n", "")))
	f.commit("ungated")
	rep := f.run(ActionAdopt)
	wantResult(t, rep, ResultNotNeeded)
	if rep.Blocker == nil || rep.Blocker.Code != string(CodeAnchorNotNeeded) || rep.BaseCommit != "" {
		t.Fatalf("not-needed report: %+v", rep)
	}
	// Manual mode does not have a not-needed outcome.
	wantResult(t, f.run(ActionAssess), ResultEligible)
}

// The adoption plan does not read unrelated features' lifecycle, the
// index, the stale marker or the derived pair: their bytes are not
// historical inputs. Manual assessment binds all of them.
func TestAssessHistoricalNonInputs(t *testing.T) {
	f, _, _ := newAdoptFixture(t)
	f.write(".tpatch/features/other/status.json", `{"slug":"other"}`)
	f.write(relIndex, "index v1\n")
	f.write(featureRel(relStale), "{}")
	ev, sum := "artifacts/recipe-capture-event.json", "artifacts/recipe-coverage.json"
	f.write(featureRel(ev), "e1")
	f.write(featureRel(sum), "c1")
	first := f.run(ActionAdopt)
	wantResult(t, first, ResultEligible)

	f.write(".tpatch/features/other/status.json", `{"slug":"other","state":"applied"}`)
	f.write(relIndex, "index v2\n")
	f.write(featureRel(relStale), `{"changed":true}`)
	f.write(featureRel(ev), "e2")
	f.write(featureRel(sum), "c2")
	second := f.run(ActionAdopt)
	wantResult(t, second, ResultEligible)
	if first.PlanID != second.PlanID {
		t.Fatal("historical plan bound a non-input's bytes")
	}
}

func TestAssessManualBindsIndexInputsAndMarker(t *testing.T) {
	for _, tc := range []struct {
		name   string
		mutate func(f *fixture)
	}{
		{"other status bytes", func(f *fixture) { f.write(".tpatch/features/other/status.json", `{"slug":"other","state":"applied"}`) }},
		{"index bytes", func(f *fixture) { f.write(relIndex, "index v2\n") }},
		{"stale marker bytes", func(f *fixture) { f.write(featureRel(relStale), `{"changed":true}`) }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newFixture(t)
			f.write(".tpatch/features/other/status.json", `{"slug":"other"}`)
			f.write(relIndex, "index v1\n")
			f.write(featureRel(relStale), "{}")
			first := f.run(ActionAssess)
			wantResult(t, first, ResultEligible)
			tc.mutate(f)
			second := f.run(ActionAssess)
			wantResult(t, second, ResultEligible)
			if first.PlanID == second.PlanID || first.ReceiptID != second.ReceiptID {
				t.Fatalf("manual plan did not bind %s (or the receipt changed)", tc.name)
			}
		})
	}
}

// Stale-marker presence is a manual P6 input: present and absent are
// both eligible with distinct plans and the same receipt.
func TestAssessManualStaleMarkerPresence(t *testing.T) {
	f := newFixture(t)
	absent := f.run(ActionAssess)
	f.write(featureRel(relStale), "")
	present := f.run(ActionAssess)
	wantResult(t, absent, ResultEligible)
	wantResult(t, present, ResultEligible)
	if absent.PlanID == present.PlanID || absent.ReceiptID != present.ReceiptID {
		t.Fatal("stale-marker presence did not change only the plan")
	}
}

// Reproducibility and sensitivity of the plan ID.
func TestAssessPlanReproducibleAndSensitive(t *testing.T) {
	for _, action := range []Action{ActionAssess, ActionAdopt} {
		t.Run(string(action), func(t *testing.T) {
			var f *fixture
			if action == ActionAdopt {
				f, _, _ = newAdoptFixture(t)
			} else {
				f = newFixture(t)
			}
			a, b := f.run(action), f.run(action)
			wantResult(t, a, ResultEligible)
			if a.PlanID != b.PlanID || a.ReceiptID != b.ReceiptID {
				t.Fatal("plan is not reproducible")
			}
			// Same bytes, new inode: the receipt is the same, the plan is not.
			f.swapSameBytes(featureRel(relRecipe))
			c := f.run(action)
			wantResult(t, c, ResultEligible)
			if c.ReceiptID != a.ReceiptID || c.PlanID == a.PlanID {
				t.Fatal("same-byte replacement did not change only the plan")
			}
			// A new entry in a bound directory changes membership.
			f.write(featureRel("artifacts/notes.txt"), "x")
			d := f.run(action)
			wantResult(t, d, ResultEligible)
			if d.ReceiptID != a.ReceiptID || d.PlanID == c.PlanID {
				t.Fatal("membership change did not change only the plan")
			}
			// The plan from a subdirectory is the same plan.
			f.mkdir("sub/dir")
			e := f.runOpts(opts(action, f.path("sub/dir")))
			wantResult(t, e, ResultEligible)
			// The discovery levels are rechecked, not bound: sub/dir
			// membership is not part of the plan, the root's is.
			if e.ReceiptID != a.ReceiptID {
				t.Fatal("receipt depends on the discovery path")
			}
		})
	}
}

// The recipe's bytes are bound into both the receipt and the plan.
func TestAssessRecipeChangeChangesReceipt(t *testing.T) {
	f := newFixture(t)
	a := f.run(ActionAssess)
	f.setRecipe(recipeJSON(slug, writeOp("a.txt", "bye!\n", gateOf("hi\n"))))
	b := f.run(ActionAssess)
	wantResult(t, b, ResultEligible)
	if a.ReceiptID == b.ReceiptID || a.PlanID == b.PlanID {
		t.Fatal("recipe change did not change the receipt")
	}
}

// Env-injected configuration is stripped; repository redirects refuse
// (OL-D68).
func TestAssessGitEnvironment(t *testing.T) {
	f := newFixture(t)
	t.Setenv("GIT_CONFIG_COUNT", "1")
	t.Setenv("GIT_CONFIG_KEY_0", "core.abbrev")
	t.Setenv("GIT_CONFIG_VALUE_0", "4")
	wantResult(t, f.run(ActionAssess), ResultEligible)
	t.Setenv("GIT_DIR", f.path(".git"))
	wantBlocked(t, f.run(ActionAssess), recipereceipt.CodeWorkspaceUnsafe, recipereceipt.ExitPolicy)
}

// A linked worktree binds distinct private and common Git directories.
func TestAssessLinkedWorktree(t *testing.T) {
	f := newFixture(t)
	wt := f.dir + "/wt"
	f.git("worktree", "add", "-q", wt, "HEAD")
	linked := &fixture{t: t, dir: f.dir, root: wt}
	rep := linked.run(ActionAssess)
	wantResult(t, rep, ResultEligible)
	main := f.run(ActionAssess)
	if rep.ReceiptID != main.ReceiptID || rep.PlanID == main.PlanID {
		t.Fatal("linked worktree should share the receipt and bind its own identities")
	}
}
