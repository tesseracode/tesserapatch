//go:build darwin || linux

package recipeassess

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tesseracode/tesserapatch/internal/recipereceipt"
	"github.com/tesseracode/tesserapatch/internal/store"
)

// ladderCase is one discriminator row: a fixture mutation and the exact
// first failing A7.5 condition it must produce.
type ladderCase struct {
	name   string
	action Action
	adopt  bool // start from the applied (historical) fixture
	setup  func(f *fixture)
	code   recipereceipt.Code
	exit   int
	op     int
	field  string // checked when non-empty
}

func runLadder(t *testing.T, cases []ladderCase) {
	t.Helper()
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var f *fixture
			if tc.adopt {
				f, _, _ = newAdoptFixture(t)
			} else {
				f = newFixture(t)
			}
			if tc.setup != nil {
				tc.setup(f)
			}
			action := tc.action
			if action == "" {
				action = ActionAssess
			}
			rep := f.run(action)
			if tc.code == "" {
				wantResult(t, rep, ResultEligible)
				return
			}
			wantBlocked(t, rep, tc.code, tc.exit)
			if rep.Blocker.Op != tc.op {
				t.Fatalf("op %d, want %d (%+v)", rep.Blocker.Op, tc.op, rep.Blocker)
			}
			if tc.field != "" && rep.Blocker.Field != tc.field {
				t.Fatalf("field %q, want %q (%+v)", rep.Blocker.Field, tc.field, rep.Blocker)
			}
			if rep.Feature != slug || rep.SchemaVersion != 1 || rep.Origin != action.Origin() {
				t.Fatalf("report identity: %+v", rep)
			}
		})
	}
}

const policy, hostIO = recipereceipt.ExitPolicy, recipereceipt.ExitIO

// Row 1 is decided before any store or Git access and does not depend
// on the workspace at all.
func TestAssessRowOneRequest(t *testing.T) {
	f := newFixture(t)
	for _, tc := range []struct {
		name string
		o    Options
		code recipereceipt.Code
		exit int
	}{
		{"assess without manual", Options{Action: ActionAssess, Slug: slug, ArgCount: 1}, recipereceipt.CodeUsage, hostIO},
		{"no argument", Options{Action: ActionAssess, Manual: true}, recipereceipt.CodeUsage, hostIO},
		{"two arguments", Options{Action: ActionAssess, Slug: slug, ArgCount: 2, Manual: true}, recipereceipt.CodeUsage, hostIO},
		{"adopt with manual", Options{Action: ActionAdopt, Slug: slug, ArgCount: 1, Manual: true}, recipereceipt.CodeUsage, hostIO},
		{"unknown action", Options{Action: "publish", Slug: slug, ArgCount: 1}, recipereceipt.CodeUsage, hostIO},
		{"usage outranks slug", Options{Action: ActionAdopt, Slug: "../x", ArgCount: 2}, recipereceipt.CodeUsage, hostIO},
		{"traversal slug", Options{Action: ActionAdopt, Slug: "../x", ArgCount: 1}, recipereceipt.CodeSlugInvalid, policy},
		{"uppercase slug", Options{Action: ActionAssess, Slug: "Demo", ArgCount: 1, Manual: true}, recipereceipt.CodeSlugInvalid, policy},
		{"empty slug", Options{Action: ActionAdopt, Slug: "", ArgCount: 1}, recipereceipt.CodeSlugInvalid, policy},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tc.o.Path = f.root
			rep := f.runOpts(tc.o)
			wantBlocked(t, rep, tc.code, tc.exit)
			if rep.Feature != "" || rep.HeadCommit != "" || rep.Recipe != nil {
				t.Fatalf("row 1 report carries workspace facts: %+v", rep)
			}
		})
	}
}

func TestAssessRowTwoWorkspace(t *testing.T) {
	t.Run("no workspace", func(t *testing.T) {
		f := newFixture(t)
		wantBlocked(t, f.runOpts(opts(ActionAssess, f.dir)), recipereceipt.CodeWorkspaceUnsafe, policy)
	})
	t.Run("missing path is host I/O", func(t *testing.T) {
		f := newFixture(t)
		wantBlocked(t, f.runOpts(opts(ActionAdopt, f.path("nope"))), recipereceipt.CodeWorkspaceUnsafe, hostIO)
	})
	t.Run("not a Git worktree", func(t *testing.T) {
		f := newFixture(t)
		other := filepath.Join(f.dir, "plain")
		if err := os.MkdirAll(filepath.Join(other, ".tpatch", "features", slug), 0o755); err != nil {
			t.Fatal(err)
		}
		wantBlocked(t, f.runOpts(opts(ActionAssess, other)), recipereceipt.CodeWorkspaceUnsafe, policy)
	})
	t.Run("symlinked workspace", func(t *testing.T) {
		f := newFixture(t)
		if err := os.Rename(f.path(".tpatch"), f.path("real")); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink("real", f.path(".tpatch")); err != nil {
			t.Fatal(err)
		}
		wantBlocked(t, f.run(ActionAssess), recipereceipt.CodeWorkspaceUnsafe, policy)
	})
	t.Run("subdirectory path discovers the root", func(t *testing.T) {
		f := newFixture(t)
		wantResult(t, f.runOpts(opts(ActionAssess, f.path(".tpatch/features"))), ResultEligible)
	})
}

func TestAssessRowTwoPendingLanes(t *testing.T) {
	const (
		receipts = ".tpatch/local/identity-receipts/"
		prepare  = ".tpatch/local/intent-prepare/"
		land     = ".tpatch/local/land-journal/"
		cands    = ".tpatch/reconcile-candidates/"
	)
	runLadder(t, []ladderCase{
		{name: "receipt journal", setup: func(f *fixture) { f.write(receipts+"demo/recipe-txn/journal.json", "{}") }, code: CodeRecoveryRequired, exit: policy},
		{name: "receipt journal adopt", action: ActionAdopt, adopt: true, setup: func(f *fixture) { f.write(receipts+"other/recipe-txn/journal.json", "{}") }, code: CodeRecoveryRequired, exit: policy},
		{name: "empty receipt lane", setup: func(f *fixture) { f.mkdir(receipts + "demo/recipe-txn") }},
		{name: "unknown receipt txn entry", setup: func(f *fixture) { f.write(receipts+"demo/recipe-txn/journal.tmp", "") }, code: CodeRecoveryConflict, exit: policy},
		{name: "unknown receipt lane entry", setup: func(f *fixture) { f.write(receipts+"demo/other", "") }, code: CodeRecoveryConflict, exit: policy},
		{name: "non-slug receipt lane", setup: func(f *fixture) { f.mkdir(receipts + "Bad Lane") }, code: CodeRecoveryConflict, exit: policy},
		{name: "file receipt lane", setup: func(f *fixture) { f.write(receipts+"demo", "") }, code: CodeRecoveryConflict, exit: policy},
		{name: "two receipt journals", setup: func(f *fixture) {
			f.write(receipts+"alpha/recipe-txn/journal.json", "{}")
			f.write(receipts+"demo/recipe-txn/journal.json", "{}")
		}, code: CodeRecoveryConflict, exit: policy},
		{name: "own prepare journal", setup: func(f *fixture) { f.write(prepare+"demo/journal.json", "{}") }, code: CodeRecoveryRequired, exit: policy},
		{name: "own prepare journal adopt", action: ActionAdopt, adopt: true, setup: func(f *fixture) { f.write(prepare+"demo/status.preimage.json", "{}") }, code: CodeRecoveryRequired, exit: policy},
		{name: "other prepare stage manual", setup: func(f *fixture) { f.mkdir(prepare + "other/stage-0123456789ab") }, code: CodeRecoveryRequired, exit: policy},
		{name: "other prepare stage adopt", action: ActionAdopt, adopt: true, setup: func(f *fixture) { f.mkdir(prepare + "other/stage-0123456789ab") }},
		{name: "other prepare unrelated", setup: func(f *fixture) { f.write(prepare+"other/notes.txt", "") }},
		{name: "own land journal", setup: func(f *fixture) { f.write(land+"demo.json", "{}") }, code: CodeRecoveryRequired, exit: policy},
		{name: "other land journal", setup: func(f *fixture) { f.write(land+"other.json", "{}") }},
		{name: "candidate accept journal", action: ActionAdopt, adopt: true, setup: func(f *fixture) { f.write(cands+"demo/rc_0123456789ab/accept-journal.json", "{}") }, code: CodeRecoveryRequired, exit: policy},
		{name: "candidate without journal", setup: func(f *fixture) { f.write(cands+"demo/rc_0123456789ab/candidate.json", "{}") }},
		{name: "conflict outranks required", setup: func(f *fixture) {
			f.write(land+"demo.json", "{}")
			f.write(receipts+"zzz/unknown", "")
		}, code: CodeRecoveryConflict, exit: policy},
	})
}

func TestAssessRowTwoFeatureAbsent(t *testing.T) {
	runLadder(t, []ladderCase{
		{name: "no features directory", setup: func(f *fixture) { f.remove(relFeatures) }, code: CodeFeatureAbsent, exit: policy},
		{name: "other feature only", setup: func(f *fixture) {
			if err := os.Rename(f.path(relFeatures+"/demo"), f.path(relFeatures+"/other")); err != nil {
				f.t.Fatal(err)
			}
		}, code: CodeFeatureAbsent, exit: policy},
		{name: "no status", action: ActionAdopt, adopt: true, setup: func(f *fixture) { f.remove(featureRel(relStatus)) }, code: CodeFeatureAbsent, exit: policy},
	})
}

func padJSON(prefix string, size int) string {
	return prefix[:len(prefix)-1] + strings.Repeat(" ", size-len(prefix)) + "}"
}

func TestAssessRowsThreeFour(t *testing.T) {
	recipeRel, statusRel := featureRel(relRecipe), featureRel(relStatus)
	runLadder(t, []ladderCase{
		{name: "recipe absent", setup: func(f *fixture) { f.remove(recipeRel) }, code: recipereceipt.CodeRecipeAbsent, exit: policy, field: recipeRel},
		{name: "recipe at cap", setup: func(f *fixture) {
			f.setRecipe(padJSON(recipeJSON(slug, writeOp("a.txt", "bye\n", gateOf("hi\n"))), recipereceipt.MaxRecipeBytes))
		}},
		{name: "recipe over cap", setup: func(f *fixture) {
			f.setRecipe(padJSON(recipeJSON(slug, writeOp("a.txt", "bye\n", gateOf("hi\n"))), recipereceipt.MaxRecipeBytes+1))
		}, code: recipereceipt.CodeLimitExceeded, exit: policy},
		{name: "status over cap", action: ActionAdopt, adopt: true, setup: func(f *fixture) {
			f.write(statusRel, padJSON(f.read(statusRel), capArtifact+1))
		}, code: recipereceipt.CodeLimitExceeded, exit: policy},
		{name: "recipe not an object", setup: func(f *fixture) { f.setRecipe("[]") }, code: recipereceipt.CodeRecipeInvalid, exit: policy},
		{name: "recipe outranks status owner", setup: func(f *fixture) {
			f.setRecipe("[]")
			s := baseStatus()
			s.Slug = "other"
			f.setStatus(s)
		}, code: recipereceipt.CodeRecipeInvalid, exit: policy},
		{name: "recipe owner", setup: func(f *fixture) { f.setRecipe(recipeJSON("other", writeOp("a.txt", "bye\n", gateOf("hi\n")))) }, code: recipereceipt.CodeOwnerMismatch, exit: policy},
		{name: "status owner", action: ActionAdopt, adopt: true, setup: func(f *fixture) {
			s := baseStatus()
			s.Slug = "other"
			f.setStatus(s)
		}, code: recipereceipt.CodeOwnerMismatch, exit: policy, field: statusRel},
		{name: "operation invalid", setup: func(f *fixture) {
			f.setRecipe(recipeJSON(slug, writeOp("a.txt", "bye\n", gateOf("hi\n")), `{"type":"bogus","path":"a.txt"}`))
		}, code: recipereceipt.CodeOperationInvalid, exit: policy, op: 2},
		{name: "path unsafe", setup: func(f *fixture) { f.setRecipe(recipeJSON(slug, writeOp("../x", "bye\n", ""))) }, code: recipereceipt.CodePathUnsafe, exit: policy, op: 1},
		{name: "gate malformed", setup: func(f *fixture) { f.setRecipe(recipeJSON(slug, writeOp("a.txt", "bye\n", "sha256:XYZ"))) }, code: recipereceipt.CodeGateMalformed, exit: policy, op: 1},
		{name: "undeclared created_by", setup: func(f *fixture) {
			f.setRecipe(recipeJSON(slug, `{"type":"append-file","path":"a.txt","content":"x","created_by":"parent"}`))
		}, code: recipereceipt.CodePrerequisiteInvalid, exit: policy, op: 1},
		{name: "created_by with malformed status", action: ActionAdopt, adopt: true, setup: func(f *fixture) {
			f.setRecipe(recipeJSON(slug, `{"type":"append-file","path":"a.txt","content":"x","created_by":"parent"}`))
			f.write(statusRel, strings.Replace(f.read(statusRel), "{", `{"bogus":1,`, 1))
		}, code: recipereceipt.CodePrerequisiteInvalid, exit: policy, op: 1},
	})
}

// The full resolved target (root, separator, relative path and the NUL
// the host PATH_MAX counts) is bounded, condition-major with the
// library's path condition.
func TestAssessHostPathBoundary(t *testing.T) {
	f := newFixture(t)
	room := hostPathMax - len(f.root) - 2 // relative bytes that fit exactly
	if room > recipereceipt.MaxRelativePathBytes {
		t.Skipf("host bound %d is not reachable from root %q within the %d-byte library cap", hostPathMax, f.root, recipereceipt.MaxRelativePathBytes)
	}
	long := func(n int) string {
		var parts []string
		for n > 0 {
			k := min(n, 200)
			if n-k == 1 { // never leave a one-byte tail after a separator
				k--
			}
			parts = append(parts, strings.Repeat("p", k))
			n -= k + 1
		}
		p := strings.Join(parts, "/")
		return p
	}
	fits, over := long(room), long(room+1)
	if len(fits) != room || len(over) != room+1 {
		t.Fatalf("path lengths %d/%d, want %d/%d", len(fits), len(over), room, room+1)
	}
	gated := writeOp("a.txt", "bye\n", gateOf("hi\n"))
	for _, tc := range []struct {
		name string
		ops  []string
		code recipereceipt.Code
		op   int
	}{
		{"exactly at the host bound", []string{gated, writeOp(fits, "x", "")}, "", 0},
		{"one past the host bound", []string{gated, writeOp(over, "x", "")}, recipereceipt.CodePathUnsafe, 2},
		{"host path outranks a gate", []string{writeOp("a.txt", "x", "sha256:XYZ"), writeOp(over, "x", "")}, recipereceipt.CodePathUnsafe, 2},
		{"earlier host path outranks later library path", []string{writeOp(over, "x", ""), writeOp("../x", "x", "")}, recipereceipt.CodePathUnsafe, 1},
		{"earlier library path wins", []string{writeOp("../x", "x", ""), writeOp(over, "x", "")}, recipereceipt.CodePathUnsafe, 1},
		{"operation invalid outranks host path", []string{writeOp(over, "x", ""), `{"type":"bogus","path":"a.txt"}`}, recipereceipt.CodeOperationInvalid, 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f.setRecipe(recipeJSON(slug, tc.ops...))
			rep := f.run(ActionAssess)
			if tc.code == "" {
				wantResult(t, rep, ResultEligible)
				return
			}
			wantBlocked(t, rep, tc.code, policy)
			if rep.Blocker.Op != tc.op {
				t.Fatalf("op %d, want %d: %+v", rep.Blocker.Op, tc.op, rep.Blocker)
			}
			if tc.name == "earlier library path wins" && strings.Contains(rep.Blocker.Detail, "host") {
				t.Fatalf("library refusal replaced by host refusal: %+v", rep.Blocker)
			}
		})
	}
}

// Unsupported shapes, unreadable files and missing files are distinct.
func TestAssessUnsupportedUnreadableMissing(t *testing.T) {
	recipeRel, statusRel := featureRel(relRecipe), featureRel(relStatus)
	runLadder(t, []ladderCase{
		{name: "symlinked status", setup: func(f *fixture) {
			f.remove(statusRel)
			if err := os.Symlink("../../../a.txt", f.path(statusRel)); err != nil {
				f.t.Fatal(err)
			}
		}, code: recipereceipt.CodeWorkspaceUnsafe, exit: policy},
		{name: "hard-linked recipe", setup: func(f *fixture) {
			if err := os.Link(f.path(recipeRel), f.path("linked.json")); err != nil {
				f.t.Fatal(err)
			}
		}, code: recipereceipt.CodeWorkspaceUnsafe, exit: policy},
		{name: "recipe is a directory", setup: func(f *fixture) {
			f.remove(recipeRel)
			f.mkdir(recipeRel)
		}, code: recipereceipt.CodeWorkspaceUnsafe, exit: policy},
		{name: "missing recipe", setup: func(f *fixture) { f.remove(recipeRel) }, code: recipereceipt.CodeRecipeAbsent, exit: policy},
	})
	t.Run("unreadable recipe", func(t *testing.T) {
		if os.Geteuid() == 0 {
			t.Skip("root reads mode 000 files")
		}
		f := newFixture(t)
		if err := os.Chmod(f.path(recipeRel), 0); err != nil {
			t.Fatal(err)
		}
		wantBlocked(t, f.run(ActionAssess), recipereceipt.CodeWorkspaceUnsafe, hostIO)
	})
}

func encodeReceipt(f *fixture, kind recipereceipt.ReceiptKind, base string) []byte {
	f.t.Helper()
	_, _, file := f.expectedReceipt(kind, base, []recipereceipt.GateResult{f.gate(base, "a.txt")}, recipereceipt.Prerequisites{})
	return file
}

const validManifest = `{"version":1,"feature":"demo","current_generation":0,"generations":[]}`

func TestAssessRowFiveMalformed(t *testing.T) {
	statusRel, provRel := featureRel(relStatus), featureRel(relProvenance)
	manualSlot, legacySlot := featureRel(slotRel(slotKinds[0])), featureRel(slotRel(slotKinds[1]))
	inject := func(f *fixture, member string) {
		f.write(statusRel, strings.Replace(f.read(statusRel), `"title": "Demo",`, `"title": "Demo",`+"\n  "+member, 1))
	}
	runLadder(t, []ladderCase{
		{name: "status unknown member", setup: func(f *fixture) { inject(f, `"bogus": 1,`) }, code: recipereceipt.CodeBindingMalformed, exit: policy, field: statusRel},
		{name: "status duplicate member", action: ActionAdopt, adopt: true, setup: func(f *fixture) { inject(f, `"title": "Demo",`) }, code: recipereceipt.CodeBindingMalformed, exit: policy, field: statusRel},
		{name: "explicit empty notes manual", setup: func(f *fixture) { inject(f, `"notes": "",`) }, code: recipereceipt.CodeBindingMalformed, exit: policy, field: statusRel},
		{name: "explicit empty notes adopt", action: ActionAdopt, adopt: true, setup: func(f *fixture) { inject(f, `"notes": "",`) }},
		{name: "committed status malformed", action: ActionAdopt, adopt: true, setup: func(f *fixture) {
			good := f.read(statusRel)
			inject(f, `"bogus": 1,`)
			f.commit("bad status")
			f.write(statusRel, good)
		}, code: recipereceipt.CodeBindingMalformed, exit: policy, field: statusRel},
		{name: "provenance lacks generated_at", setup: func(f *fixture) { f.write(provRel, `{"base_commit":"`+f.head()+`"}`) }, code: recipereceipt.CodeBindingMalformed, exit: policy, field: provRel},
		{name: "provenance null member", action: ActionAdopt, adopt: true, setup: func(f *fixture) {
			f.write(provRel, `{"base_commit":"`+f.head()+`","generated_at":null}`)
		}, code: recipereceipt.CodeBindingMalformed, exit: policy, field: provRel},
		{name: "garbage own slot", setup: func(f *fixture) { f.write(manualSlot, "garbage") }, code: recipereceipt.CodeBindingMalformed, exit: policy, field: manualSlot},
		{name: "garbage competing slot", action: ActionAdopt, adopt: true, setup: func(f *fixture) { f.write(manualSlot, "garbage") }, code: recipereceipt.CodeBindingMalformed, exit: policy, field: manualSlot},
		{name: "committed executable slot", action: ActionAdopt, adopt: true, setup: func(f *fixture) {
			f.writeMode(legacySlot, string(encodeReceipt(f, recipereceipt.KindLegacyRecipeAdoption, f.git("rev-parse", "HEAD~1"))), 0o755)
			f.commit("exec slot")
		}, code: recipereceipt.CodeBindingMalformed, exit: policy, field: legacySlot},
		{name: "live executable slot", action: ActionAdopt, adopt: true, setup: func(f *fixture) {
			f.writeMode(legacySlot, string(encodeReceipt(f, recipereceipt.KindLegacyRecipeAdoption, f.git("rev-parse", "HEAD~1"))), 0o755)
		}, code: recipereceipt.CodeBindingMalformed, exit: policy, field: legacySlot},
		{name: "slot at receipt cap", setup: func(f *fixture) { f.write(manualSlot, strings.Repeat(" ", capReceipt)) }, code: recipereceipt.CodeBindingMalformed, exit: policy, field: manualSlot},
		{name: "slot over receipt cap", setup: func(f *fixture) { f.write(manualSlot, strings.Repeat(" ", capReceipt+1)) }, code: recipereceipt.CodeLimitExceeded, exit: policy},
		{name: "provenance over sidecar cap", setup: func(f *fixture) { f.write(provRel, strings.Repeat(" ", capSidecar+1)) }, code: recipereceipt.CodeLimitExceeded, exit: policy},
		{name: "manifest malformed", action: ActionAdopt, adopt: true, setup: func(f *fixture) { f.write(featureRel(relManifest), "{}") }, code: recipereceipt.CodeBindingMalformed, exit: policy, field: featureRel(relManifest)},
		{name: "event without summary", setup: func(f *fixture) { f.write(featureRel("artifacts/recipe-capture-event.json"), "{}") }, code: recipereceipt.CodeBindingMalformed, exit: policy, field: featureRel("artifacts/recipe-coverage.json")},
		{name: "event without summary is not an adoption input", action: ActionAdopt, adopt: true, setup: func(f *fixture) {
			f.write(featureRel("artifacts/recipe-capture-event.json"), "{}")
		}},
		{name: "malformed status outranks malformed provenance", setup: func(f *fixture) {
			inject(f, `"bogus": 1,`)
			f.write(provRel, "{}")
		}, code: recipereceipt.CodeBindingMalformed, exit: policy, field: statusRel},
	})
}

func TestAssessRowFiveConflict(t *testing.T) {
	statusRel, provRel := featureRel(relStatus), featureRel(relProvenance)
	manualSlot, legacySlot := featureRel(slotRel(slotKinds[0])), featureRel(slotRel(slotKinds[1]))
	base := func(f *fixture) string { return f.git("rev-parse", "HEAD~1") }
	runLadder(t, []ladderCase{
		{name: "competing legacy slot on manual", setup: func(f *fixture) {
			f.write(legacySlot, string(encodeReceipt(f, recipereceipt.KindLegacyRecipeAdoption, f.head())))
		}, code: recipereceipt.CodeBindingConflict, exit: policy, field: legacySlot},
		{name: "competing manual slot on adopt", action: ActionAdopt, adopt: true, setup: func(f *fixture) {
			f.write(manualSlot, string(encodeReceipt(f, recipereceipt.KindManualRecipeAcceptance, base(f))))
		}, code: recipereceipt.CodeBindingConflict, exit: policy, field: manualSlot},
		{name: "committed slot deleted live", action: ActionAdopt, adopt: true, setup: func(f *fixture) {
			f.write(legacySlot, string(encodeReceipt(f, recipereceipt.KindLegacyRecipeAdoption, base(f))))
			f.commit("adopted")
			f.remove(legacySlot)
		}, code: recipereceipt.CodeBindingConflict, exit: policy, field: legacySlot},
		{name: "committed slot substituted live", action: ActionAdopt, adopt: true, setup: func(f *fixture) {
			b := base(f)
			f.write(legacySlot, string(encodeReceipt(f, recipereceipt.KindLegacyRecipeAdoption, b)))
			f.commit("adopted")
			f.setRecipe(recipeJSON(slug, writeOp("a.txt", "bye!\n", gateOf("hi\n"))))
			f.write(legacySlot, string(encodeReceipt(f, recipereceipt.KindLegacyRecipeAdoption, b)))
		}, code: recipereceipt.CodeBindingConflict, exit: policy, field: legacySlot},
		{name: "committed slot made executable live", action: ActionAdopt, adopt: true, setup: func(f *fixture) {
			f.write(legacySlot, string(encodeReceipt(f, recipereceipt.KindLegacyRecipeAdoption, base(f))))
			f.commit("adopted")
			if err := os.Chmod(f.path(legacySlot), 0o755); err != nil {
				f.t.Fatal(err)
			}
		}, code: recipereceipt.CodeBindingConflict, exit: policy, field: legacySlot},
		{name: "provenance names another recipe", setup: func(f *fixture) {
			f.write(provRel, `{"base_commit":"`+f.head()+`","generated_at":"2020-01-01T00:00:00Z","recipe_sha256":"`+shaHex("other")+`"}`)
		}, code: recipereceipt.CodeBindingConflict, exit: policy, field: provRel},
		{name: "committed status names another feature", setup: func(f *fixture) {
			s := baseStatus()
			s.Slug = "other"
			f.setStatus(s)
			f.commit("foreign status")
			f.setStatus(baseStatus())
		}, code: recipereceipt.CodeBindingConflict, exit: policy, field: statusRel},
	})
}

func TestAssessRowFiveRoute(t *testing.T) {
	statusRel, provRel, manRel, unRel := featureRel(relStatus), featureRel(relProvenance), featureRel(relManifest), featureRel(relUnapply)
	conflict := recipereceipt.CodeBaseSourceConflict
	untrackStatus := func(f *fixture) {
		f.git("rm", "-q", "--cached", statusRel)
		f.git("commit", "-q", "-m", "untrack status")
	}
	rewind := func(f *fixture) {
		s := baseStatus()
		s.State = store.StateBlocked
		f.setStatus(s)
		f.commit("blocked")
		f.setStatus(baseStatus())
	}
	for _, action := range []Action{ActionAssess, ActionAdopt} {
		t.Run(string(action), func(t *testing.T) {
			runLadder(t, []ladderCase{
				{name: "committed apply missing live", action: action, adopt: true, setup: func(f *fixture) { f.setStatus(baseStatus()) }, code: conflict, exit: policy, field: statusRel},
				{name: "live apply base differs", action: action, adopt: true, setup: func(f *fixture) { f.setStatus(appliedStatus(f.head())) }, code: conflict, exit: policy, field: statusRel},
				{name: "committed provenance removed live", action: action, adopt: true, setup: func(f *fixture) {
					f.write(provRel, `{"base_commit":"`+f.git("rev-parse", "HEAD~1")+`","generated_at":"2020-01-01T00:00:00Z"}`)
					f.commit("provenance")
					f.remove(provRel)
				}, code: conflict, exit: policy, field: provRel},
				{name: "committed manifest removed live", action: action, adopt: true, setup: func(f *fixture) {
					f.write(manRel, validManifest)
					f.commit("manifest")
					f.remove(manRel)
				}, code: conflict, exit: policy, field: manRel},
				{name: "committed unapply removed live", action: action, adopt: true, setup: func(f *fixture) {
					f.write(unRel+"/baseline.json", "{}")
					f.commit("unapply")
					f.remove(unRel)
				}, code: conflict, exit: policy, field: unRel},
				{name: "committed pending unapply removed live", action: action, setup: func(f *fixture) {
					s := baseStatus()
					s.Notes = "baseline at artifacts/unapply/x"
					f.setStatus(s)
					f.commit("pending unapply")
					f.setStatus(baseStatus())
				}, code: conflict, exit: policy, field: statusRel},
			})
		})
	}
	runLadder(t, []ladderCase{
		{name: "partial namespace manual", setup: untrackStatus, code: conflict, exit: policy, field: statusRel},
		{name: "partial namespace adopt", action: ActionAdopt, setup: untrackStatus, code: recipereceipt.CodeBaseMissing, exit: policy, field: statusRel},
		{name: "rewound state manual", setup: rewind, code: conflict, exit: policy, field: statusRel},
		{name: "rewound state adopt", action: ActionAdopt, setup: rewind, code: recipereceipt.CodeBaseMissing, exit: policy},
		{name: "uncommitted namespace manual", setup: func(f *fixture) {
			f.git("rm", "-r", "-q", "--cached", ".tpatch/features")
			f.git("commit", "-q", "-m", "untrack features")
		}},
		{name: "live manifest is not committed history", action: ActionAdopt, adopt: true, setup: func(f *fixture) { f.write(manRel, validManifest) }},
	})
}

func TestAssessRowFiveCheckpointIneligible(t *testing.T) {
	statusRel := featureRel(relStatus)
	ineligible := func(name string, adopt bool, setup func(f *fixture), field string) ladderCase {
		return ladderCase{name: name, adopt: adopt, setup: setup, code: CodeCheckpointIneligible, exit: policy, field: field}
	}
	runLadder(t, []ladderCase{
		ineligible("recorded apply", true, nil, statusRel),
		ineligible("applied without summary", false, func(f *fixture) {
			s := baseStatus()
			s.State = store.StateApplied
			f.setStatus(s)
		}, statusRel),
		ineligible("unapplied", false, func(f *fixture) {
			s := baseStatus()
			s.State = store.StateUnapplied
			f.setStatus(s)
		}, statusRel),
		ineligible("pending unapply notes", false, func(f *fixture) {
			s := baseStatus()
			s.Notes = "baseline at artifacts/unapply/x"
			f.setStatus(s)
		}, statusRel),
		ineligible("live manifest", false, func(f *fixture) { f.write(featureRel(relManifest), validManifest) }, featureRel(relManifest)),
		ineligible("live unapply", false, func(f *fixture) { f.mkdir(featureRel(relUnapply)) }, featureRel(relUnapply)),
		{name: "implementing is permitted", setup: func(f *fixture) {
			s := baseStatus()
			s.State = store.StateImplementing
			f.setStatus(s)
		}},
	})
}

// adoptWithBase records base as the committed and live apply base.
func adoptWithBase(base func(f *fixture) string) func(f *fixture) {
	return func(f *fixture) {
		b := base(f)
		f.setStatus(appliedStatus(b))
		f.commit("record base")
	}
}

func TestAssessRowSixBase(t *testing.T) {
	statusRel, provRel := featureRel(relStatus), featureRel(relProvenance)
	literal := func(s string) func(*fixture) string { return func(*fixture) string { return s } }
	runLadder(t, []ladderCase{
		{name: "no recorded base", action: ActionAdopt, code: recipereceipt.CodeBaseMissing, exit: policy, field: statusRel},
		{name: "abbreviated base", action: ActionAdopt, setup: adoptWithBase(func(f *fixture) string { return f.head()[:12] }), code: recipereceipt.CodeBaseAmbiguous, exit: policy, field: statusRel},
		{name: "non-hex base", action: ActionAdopt, setup: adoptWithBase(literal("HEAD~1")), code: recipereceipt.CodeBaseInvalid, exit: policy, field: statusRel},
		{name: "uppercase base", action: ActionAdopt, setup: adoptWithBase(func(f *fixture) string { return strings.ToUpper(f.head()) }), code: recipereceipt.CodeBaseInvalid, exit: policy, field: statusRel},
		{name: "missing base object", action: ActionAdopt, setup: adoptWithBase(literal("0123456789abcdef0123456789abcdef01234567")), code: recipereceipt.CodeHistoryUnavailable, exit: policy},
		{name: "blob base", action: ActionAdopt, setup: adoptWithBase(func(f *fixture) string { return f.git("rev-parse", "HEAD:a.txt") }), code: recipereceipt.CodeBaseNotCommit, exit: policy},
		{name: "tree base", action: ActionAdopt, setup: adoptWithBase(func(f *fixture) string { return f.git("rev-parse", "HEAD^{tree}") }), code: recipereceipt.CodeBaseNotCommit, exit: policy},
		{name: "unreachable base", action: ActionAdopt, setup: adoptWithBase(func(f *fixture) string {
			return f.git("commit-tree", f.git("rev-parse", "HEAD^{tree}"), "-m", "dangling")
		}), code: recipereceipt.CodeBaseUnreachable, exit: policy},
		{name: "shallow history adopt", action: ActionAdopt, adopt: true, setup: func(f *fixture) { f.write(".git/shallow", f.head()+"\n") }, code: recipereceipt.CodeHistoryUnavailable, exit: policy},
		{name: "shallow history manual", setup: func(f *fixture) { f.write(".git/shallow", f.head()+"\n") }, code: recipereceipt.CodeHistoryUnavailable, exit: policy},
		{name: "replace ref", action: ActionAdopt, adopt: true, setup: func(f *fixture) {
			f.git("update-ref", "refs/replace/"+f.head(), f.git("rev-parse", "HEAD~1"))
		}, code: recipereceipt.CodeHistoryUnavailable, exit: policy},
		{name: "live provenance names another base adopt", action: ActionAdopt, adopt: true, setup: func(f *fixture) {
			f.write(provRel, `{"base_commit":"`+f.head()+`","generated_at":"2020-01-01T00:00:00Z"}`)
		}, code: recipereceipt.CodeBaseSourceConflict, exit: policy, field: provRel},
		{name: "live provenance names another base manual", setup: func(f *fixture) {
			f.write(provRel, `{"base_commit":"0123456789abcdef0123456789abcdef01234567","generated_at":"2020-01-01T00:00:00Z"}`)
		}, code: recipereceipt.CodeBaseSourceConflict, exit: policy, field: provRel},
		{name: "live provenance at the recorded base", action: ActionAdopt, adopt: true, setup: func(f *fixture) {
			f.write(provRel, `{"base_commit":"`+f.git("rev-parse", "HEAD~1")+`","generated_at":"2020-01-01T00:00:00Z"}`)
		}},
	})
}

// A missing committed object is a history failure, never absence; an
// entry that is not in H's tree is absence.
func TestAssessMissingObjectVersusAbsentEntry(t *testing.T) {
	f, _, _ := newAdoptFixture(t)
	oid := f.git("rev-parse", "HEAD:"+featureRel(relStatus))
	f.remove(".git/objects/" + oid[:2] + "/" + oid[2:])
	wantBlocked(t, f.run(ActionAdopt), recipereceipt.CodeHistoryUnavailable, policy)
	wantBlocked(t, f.run(ActionAssess), recipereceipt.CodeHistoryUnavailable, policy)

	g := newFixture(t)
	g.git("rm", "-r", "-q", "--cached", ".tpatch")
	g.git("commit", "-q", "-m", "untrack workspace")
	wantResult(t, g.run(ActionAssess), ResultEligible)
	wantBlocked(t, g.run(ActionAdopt), recipereceipt.CodeBaseMissing, policy)
}

func TestAssessRowSevenProof(t *testing.T) {
	patch := "diff --git a/a.txt b/a.txt\n--- a/a.txt\n+++ b/a.txt\n@@ -1 +1 @@\n-hi\n+bye\n"
	runLadder(t, []ladderCase{
		{name: "gate disagrees", setup: func(f *fixture) { f.setRecipe(recipeJSON(slug, writeOp("a.txt", "bye\n", gateOf("other\n")))) }, code: recipereceipt.CodeGateDisagrees, exit: policy, op: 1},
		{name: "gate disagrees at the recorded base, not HEAD", action: ActionAdopt, adopt: true, setup: func(f *fixture) {
			f.setRecipe(recipeJSON(slug, writeOp("a.txt", "x\n", gateOf("bye\n"))))
		}, code: recipereceipt.CodeGateDisagrees, exit: policy, op: 1},
		{name: "replace search missing", setup: func(f *fixture) {
			f.setRecipe(recipeJSON(slug, writeOp("a.txt", "bye\n", gateOf("hi\n")), `{"type":"replace-in-file","path":"a.txt","search":"zzz","replace":"y"}`))
		}, code: recipereceipt.CodeProofFailed, exit: policy, op: 2},
		{name: "patch with effects", setup: func(f *fixture) { f.write(featureRel(relPatch), patch) }, code: recipereceipt.CodeProofUnsupported, exit: policy, field: featureRel(relPatch)},
		{name: "patch is not an adoption input", action: ActionAdopt, adopt: true, setup: func(f *fixture) { f.write(featureRel(relPatch), patch) }},
		{name: "empty patch", setup: func(f *fixture) { f.write(featureRel(relPatch), "") }},
	})
}
