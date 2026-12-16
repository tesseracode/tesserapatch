//go:build (darwin && !ios) || (linux && !android)

package bindingcorrect

import (
	"encoding/json"
	"os"
	"reflect"
	"strings"
	"syscall"
	"testing"

	"github.com/tesseracode/tesserapatch/internal/recipereceipt"
	"github.com/tesseracode/tesserapatch/internal/store"
)

type refusalCase struct {
	name  string
	setup func(t *testing.T, f *fixture) string
	code  recipereceipt.Code
	exit  int
}

func landDemo(f *fixture, s spec) landed {
	s.slug = demo
	return f.land(s)
}

func TestDivergentBaseAssessment(t *testing.T) {
	for _, tc := range []struct{ name, want string }{
		{"same", "identical tree"},
		{"different", `"src/demo.txt" 000000->100644`},
		{"unrelated", "0 paths inside footprint, 1 outside"},
		{"mode", `"src/demo.txt" 100644->100755`},
		{"missing", "comparison unavailable"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newFixture(t, "sha1")
			if tc.name == "mode" {
				f.write(srcPath(demo), "previous\n")
				f.commit("seed regular file")
			}
			l := landDemo(f, spec{recipe: true})
			producer := l.commit
			switch tc.name {
			case "same":
				producer = f.git("commit-tree", f.git("rev-parse", l.base+"^{tree}"), "-m", "distinct history")
			case "missing":
				producer = strings.Repeat("a", len(l.base))
			case "unrelated", "mode":
				f.git("checkout", "-q", "--detach", l.base)
				if tc.name == "mode" {
					f.git("update-index", "--chmod=+x", srcPath(demo))
				} else {
					f.write("unrelated", "outside\n")
					f.git("add", "unrelated")
				}
				producer = f.git("commit-tree", f.git("write-tree"), "-p", l.base, "-m", "alternate producer")
				f.git("checkout", "-q", "-f", l.commit)
			}
			rel := featureRel(demo, relStatus)
			var st store.FeatureStatus
			if err := json.Unmarshal([]byte(f.read(rel)), &st); err != nil {
				t.Fatal(err)
			}
			st.Apply.BaseCommit = producer
			raw, err := json.Marshal(st)
			if err != nil {
				t.Fatal(err)
			}
			f.write(rel, string(raw))
			r := f.run(demo)
			if r.Result != ResultBlocked || r.PlanID != "" {
				t.Fatalf("mismatch acquired authority: %s %s", r.Result, r.PlanID)
			}
			for _, b := range r.Blockers {
				if b.Code == string(CodeBaseSourceMismatch) && strings.Contains(b.Detail, tc.want) {
					return
				}
			}
			t.Fatalf("missing %q: %+v", tc.want, r.Blockers)
		})
	}
}

// drifted lands a parent whose recorded recipe digest disagrees with
// its own live recipe.
func drifted(f *fixture, slug string) {
	old := shaHex("an older recipe")
	f.land(spec{slug: slug, recipe: true, recordedRecipe: &old})
}

func editManifest(t *testing.T, f *fixture, slug, from, to string) {
	t.Helper()
	rel := featureRel(slug, relManifest)
	raw := f.read(rel)
	if !strings.Contains(raw, from) {
		t.Fatalf("manifest has no %q", from)
	}
	f.write(rel, strings.Replace(raw, from, to, 1))
}

func refusalCases() []refusalCase {
	policy := recipereceipt.ExitPolicy
	return []refusalCase{
		{"manifest absent", func(t *testing.T, f *fixture) string {
			landDemo(f, spec{})
			f.remove(featureRel(demo, relManifest))
			return demo
		}, CodeManifestAbsent, policy},
		{"manifest unknown field", func(t *testing.T, f *fixture) string {
			landDemo(f, spec{})
			editManifest(t, f, demo, `"version": 1,`, `"version": 1, "extra": true,`)
			return demo
		}, CodeManifestMalformed, policy},
		{"subject duplicate key", func(t *testing.T, f *fixture) string {
			landDemo(f, spec{})
			editManifest(t, f, demo, `"kind": "record",`, `"kind": "record", "kind": "record",`)
			return demo
		}, recipereceipt.CodeSubjectAmbiguous, policy},
		{"subject case-folded key", func(t *testing.T, f *fixture) string {
			landDemo(f, spec{})
			editManifest(t, f, demo, `"kind": "record",`, `"KIND": "record",`)
			return demo
		}, recipereceipt.CodeSubjectAmbiguous, policy},
		{"subject absent", func(t *testing.T, f *fixture) string {
			landDemo(f, spec{})
			f.write(featureRel(demo, relManifest), `{"version":1,"feature":"demo","current_generation":0,"generations":[]}`+"\n")
			return demo
		}, recipereceipt.CodeSubjectAbsent, policy},
		{"same patch-id different bytes", func(t *testing.T, f *fixture) string {
			landDemo(f, spec{})
			rel := featureRel(demo, relPatch)
			raw := f.read(rel)
			changed := "a reviewed preamble\n" + raw
			id := func(p string) string { return strings.Fields(string(f.gitIn([]byte(p), "patch-id", "--stable")))[0] }
			if id(raw) != id(changed) {
				t.Fatal("fixture: the preamble changed the patch-id")
			}
			f.write(rel, changed)
			return demo
		}, CodePatchBytesChanged, policy},
		{"patch absent", func(t *testing.T, f *fixture) string {
			landDemo(f, spec{})
			f.remove(featureRel(demo, relPatch))
			return demo
		}, CodePatchAbsent, policy},
		{"recipe owner", func(t *testing.T, f *fixture) string {
			landDemo(f, spec{recipeRaw: recipeJSON("other", writeOp(srcPath(demo), "demo 1\n", ""))})
			return demo
		}, recipereceipt.CodeOwnerMismatch, policy},
		{"recipe missing", func(t *testing.T, f *fixture) string {
			landDemo(f, spec{recipe: true})
			f.remove(featureRel(demo, relRecipe))
			return demo
		}, recipereceipt.CodeRecipeAbsent, policy},
		{"recipe changed after landing", func(t *testing.T, f *fixture) string {
			landDemo(f, spec{recipe: true})
			f.write(featureRel(demo, relRecipe), recipeJSON(demo, writeOp(srcPath(demo), "other\n", "")))
			return demo
		}, CodeLandingTrailerStale, policy},
		{"no landing", func(t *testing.T, f *fixture) string {
			landDemo(f, spec{noTrailers: true})
			return demo
		}, CodeLandingAbsent, policy},
		{"multiple landings", func(t *testing.T, f *fixture) string {
			l := landDemo(f, spec{})
			f.git("commit", "-q", "--allow-empty", "-m", l.trailers.message(demo))
			return demo
		}, CodeLandingAmbiguous, policy},
		{"stale trailers", func(t *testing.T, f *fixture) string {
			landDemo(f, spec{trailers: func(lt *landingTrailers) { lt.patch = shaHex("another patch") }})
			return demo
		}, CodeLandingTrailerStale, policy},
		{"malformed trailers", func(t *testing.T, f *fixture) string {
			landDemo(f, spec{trailers: func(lt *landingTrailers) { lt.recipe = "not-a-digest" }})
			return demo
		}, CodeLandingTrailerMalformed, policy},
		{"repeated feature trailer", func(t *testing.T, f *fixture) string {
			landDemo(f, spec{trailers: func(lt *landingTrailers) { lt.extra = "Tpatch-Feature: other\n" }})
			return demo
		}, CodeLandingTrailerMalformed, policy},
		{"matching trailers failed patch proof", func(t *testing.T, f *fixture) string {
			landDemo(f, spec{landedContent: "tampered\n"})
			return demo
		}, CodeLandingProofFailed, policy},
		{"matching trailers failed recipe gate", func(t *testing.T, f *fixture) string {
			landDemo(f, spec{recipeRaw: recipeJSON(demo, writeOp(srcPath(demo), "demo 1\n", gateOf("not the preimage")))})
			return demo
		}, recipereceipt.CodeGateDisagrees, policy},
		{"matching trailers failed recipe postimage", func(t *testing.T, f *fixture) string {
			landDemo(f, spec{recipeRaw: recipeJSON(demo, writeOp(srcPath(demo), "something else\n", ""))})
			return demo
		}, CodeLandingProofFailed, policy},
		{"state rejected", func(t *testing.T, f *fixture) string {
			landDemo(f, spec{state: store.StateRejected})
			return demo
		}, CodeStateIneligible, policy},
		{"copied parent", func(t *testing.T, f *fixture) string {
			f.land(spec{slug: "parent", noTrailers: true})
			landDemo(f, spec{deps: hard("parent")})
			return demo
		}, CodeParentUnproved, policy},
		{"parent mismatch", func(t *testing.T, f *fixture) string {
			drifted(f, "parent")
			landDemo(f, spec{deps: hard("parent")})
			return demo
		}, CodeParentCorrectionRequired, policy},
		{"parent with correction evidence", func(t *testing.T, f *fixture) string {
			drifted(f, "parent")
			landDemo(f, spec{deps: hard("parent")})
			f.write(slotRel("parent", 1), "{}\n")
			return demo
		}, CodeParentReceiptUnavailable, policy},
		{"substitution without statement", func(t *testing.T, f *fixture) string {
			f.land(spec{slug: "alpha"})
			f.land(spec{slug: "beta"})
			landDemo(f, spec{deps: hard("alpha")})
			f.setStatus(demo, store.StateApplied, hard("beta"))
			return demo
		}, CodeStatementMissing, policy},
		{"substitution with failed replacement proof", func(t *testing.T, f *fixture) string {
			f.land(spec{slug: "alpha"})
			f.land(spec{slug: "beta", landedContent: "tampered\n"})
			landDemo(f, spec{deps: hard("alpha")})
			f.setStatus(demo, store.StateApplied, hard("beta"))
			f.write(featureRel(demo, relStatements+"/beta.md"), "beta replaces alpha\n")
			return demo
		}, CodeParentUnproved, policy},
		{"hard prerequisite removed", func(t *testing.T, f *fixture) string {
			f.land(spec{slug: "alpha"})
			landDemo(f, spec{deps: hard("alpha")})
			f.setStatus(demo, store.StateApplied, nil)
			return demo
		}, CodePrerequisiteRemoved, policy},
		{"graph disabled with edges", func(t *testing.T, f *fixture) string {
			f.land(spec{slug: "parent"})
			landDemo(f, spec{deps: hard("parent")})
			f.write(".tpatch/config.yaml", "features_dependencies: false\n")
			return demo
		}, CodeGraphInvalid, policy},
		{"graph self edge", func(t *testing.T, f *fixture) string {
			landDemo(f, spec{})
			f.setStatus(demo, store.StateApplied, hard(demo))
			return demo
		}, CodeGraphInvalid, policy},
		{"graph cycle", func(t *testing.T, f *fixture) string {
			f.land(spec{slug: "parent"})
			landDemo(f, spec{deps: hard("parent")})
			f.setStatus("parent", store.StateApplied, hard(demo))
			return demo
		}, CodeGraphCycle, policy},
		{"parent missing", func(t *testing.T, f *fixture) string {
			landDemo(f, spec{deps: hard("ghost")})
			return demo
		}, CodeParentMissing, policy},
		{"kind conflict", func(t *testing.T, f *fixture) string {
			f.land(spec{slug: "parent"})
			landDemo(f, spec{deps: hard("parent")})
			f.setStatus(demo, store.StateApplied, []store.Dependency{
				{Slug: "parent", Kind: store.DependencyKindHard}, {Slug: "parent", Kind: store.DependencyKindSoft}})
			return demo
		}, CodeKindConflict, policy},
		{"symlinked recipe", func(t *testing.T, f *fixture) string {
			landDemo(f, spec{recipe: true})
			rel := featureRel(demo, relRecipe)
			f.write(rel+".real", f.read(rel))
			f.remove(rel)
			if err := os.Symlink("apply-recipe.json.real", f.path(rel)); err != nil {
				t.Fatal(err)
			}
			return demo
		}, recipereceipt.CodeWorkspaceUnsafe, policy},
		{"aliased recipe", func(t *testing.T, f *fixture) string {
			landDemo(f, spec{recipe: true})
			rel := featureRel(demo, relRecipe)
			if err := os.Link(f.path(rel), f.path(rel+".alias")); err != nil {
				t.Fatal(err)
			}
			return demo
		}, recipereceipt.CodeWorkspaceUnsafe, policy},
		{"nonregular recipe", func(t *testing.T, f *fixture) string {
			landDemo(f, spec{recipe: true})
			rel := featureRel(demo, relRecipe)
			f.remove(rel)
			if err := syscall.Mkfifo(f.path(rel), 0o644); err != nil {
				t.Fatal(err)
			}
			return demo
		}, recipereceipt.CodeWorkspaceUnsafe, policy},
		{"unreadable inventory", func(t *testing.T, f *fixture) string {
			landDemo(f, spec{})
			f.write(featureRel("zed", relStatus), "{")
			return demo
		}, CodeDependentsUnavailable, policy},
		{"noncanonical feature directory", func(t *testing.T, f *fixture) string {
			landDemo(f, spec{})
			f.mkdir(".tpatch/features/Not_Canonical")
			return demo
		}, CodeDependentsUnavailable, policy},
		{"nonempty binding-correction lane", func(t *testing.T, f *fixture) string {
			landDemo(f, spec{})
			f.write(LaneDir(demo)+"/journal.json", "{}\n")
			return demo
		}, recipereceipt.CodeRecoveryConflict, policy},
		{"pending land journal", func(t *testing.T, f *fixture) string {
			landDemo(f, spec{})
			f.write(".tpatch/local/land-journal/demo.json", "{}\n")
			return demo
		}, recipereceipt.CodeRecoveryRequired, policy},
	}
}

func TestRefusals(t *testing.T) {
	for _, tc := range refusalCases() {
		t.Run(tc.name, func(t *testing.T) {
			f := newFixture(t, "sha1")
			slug := tc.setup(t, f)
			rep := f.run(slug)
			wantBlocked(t, rep, string(tc.code), tc.exit)
		})
	}
}

// OL-D110 R1: an empty, unjournaled binding-correction lane is neither
// evidence nor pending work, for the subject and every other slug.
func TestEmptyBindingCorrectionLane(t *testing.T) {
	t.Run("subject", func(t *testing.T) {
		f := newFixture(t, "sha1")
		landDemo(f, spec{})
		f.mkdir(LaneDir(demo))
		rep := f.run(demo)
		if hasCode(rep, string(recipereceipt.CodeRecoveryRequired)) {
			t.Fatalf("empty lane reported as pending recovery: %+v", rep.Blockers)
		}
		if rep.Exit != 0 || rep.Result != ResultNotNeeded {
			t.Fatalf("empty lane blocked assessment: %s %+v", rep.Result, rep.Blockers)
		}
		want := []LaneDiagnostic{{Code: DiagnosticEmptyLane, Path: LaneDir(demo),
			Detail: "empty and unjournaled: neither evidence nor pending work (OL-D110); nothing removes it by name"}}
		if !reflect.DeepEqual(rep.LaneDiagnostics, want) {
			t.Fatalf("lane diagnostics %+v", rep.LaneDiagnostics)
		}
		var human strings.Builder
		if err := rep.WriteHuman(&human); err != nil || !strings.Contains(human.String(), "lane diagnostic empty-lane: "+LaneDir(demo)) {
			t.Fatalf("human output (%v):\n%s", err, human.String())
		}
	})
	for _, tc := range []struct {
		name  string
		entry bool
		code  recipereceipt.Code
	}{
		{"parent empty lane", false, CodeParentCorrectionRequired},
		{"parent lane with an entry", true, CodeParentReceiptUnavailable},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newFixture(t, "sha1")
			drifted(f, "parent")
			landDemo(f, spec{deps: hard("parent")})
			f.mkdir(LaneDir("parent"))
			if tc.entry {
				f.write(LaneDir("parent")+"/stage", "x")
			}
			rep := f.run(demo)
			if !hasCode(rep, string(tc.code)) {
				t.Fatalf("want %s, got %+v", tc.code, rep.Blockers)
			}
			if !tc.entry && (len(rep.LaneDiagnostics) != 1 || rep.LaneDiagnostics[0].Path != LaneDir("parent")) {
				t.Fatalf("empty parent lane missing diagnostic: %+v", rep.LaneDiagnostics)
			}
		})
	}
}
