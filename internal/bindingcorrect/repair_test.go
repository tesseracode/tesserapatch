//go:build (darwin && !ios) || (linux && !android)

package bindingcorrect

// Permanent regressions for the OL-D114 exact-head review of e28f0c16.
// Each subtest is one of the reviewer's reproductions; the command-level
// zero-write cases (scratch inside the repository, core.splitIndex) live
// in internal/cli as TestCorrectBindingsCLIScratchZeroWrite.

import (
	"bytes"
	"encoding/json"
	"os"
	"reflect"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/tesseracode/tesserapatch/internal/recipereceipt"
	"github.com/tesseracode/tesserapatch/internal/store"
)

func TestRepairGraph(t *testing.T) {
	want := map[string]string{
		"lost-B-content": "replacement-unproved", "bad-B-ancestor": "replacement-unproved",
		"Rule6": "supersession-conflict", "unknown-parent-state": "graph-invalid",
		"status-hidden": "dependents-unavailable", "manifest-hidden": "dependents-unavailable", "orphan-history": "dependents-unavailable",
	}
	for _, k := range []string{"lost-B-content", "bad-B-ancestor", "Rule6", "unknown-parent-state", "status-hidden", "manifest-hidden", "orphan-history", "inventory-after-final", "snapshot-class"} {
		t.Run(k, func(t *testing.T) {
			f := newFixture(t, "sha1")
			switch k {
			case "unknown-parent-state":
				f.land(spec{slug: "alpha"})
				f.land(spec{slug: demo, deps: hard("alpha")})
				f.setStatus("alpha", store.FeatureState("not-a-state"), nil)
			case "lost-B-content", "bad-B-ancestor":
				f.land(spec{slug: "alpha"})
				f.land(spec{slug: "grand", noTrailers: k == "bad-B-ancestor"})
				f.land(spec{slug: "beta", deps: hard("grand"), recipe: true})
				f.land(spec{slug: demo, deps: hard("alpha")})
				f.setStatus(demo, store.StateApplied, hard("beta"))
				f.write(featureRel(demo, relStatements+"/beta.md"), "reviewed replacement\n")
				if k == "lost-B-content" {
					f.write(srcPath("beta"), "no longer the prerequisite\n")
					f.commit("later incompatible edit")
				}
			case "Rule6":
				f.land(spec{slug: "target"})
				dep := []store.Dependency{{Slug: "target", Kind: "supersedes"}}
				f.land(spec{slug: "other", deps: dep})
				f.land(spec{slug: demo})
				f.setStatus(demo, store.StateApplied, dep)
			case "status-hidden", "manifest-hidden", "orphan-history", "snapshot-class":
				drifted(f, demo)
				rows := []store.GenerationDependency{{Slug: demo, Kind: "hard", ParentGeneration: 78, ParentPatchSHA256: shaHex("wrong"), ParentRecipeSHA256: f.latest(demo).RecipeSHA256}}
				f.land(spec{slug: "child", deps: hard(demo), rows: rows})
				if k == "status-hidden" {
					f.write(featureRel("child", relStatus), `{"slug":"child","depends_on":[{"slug":"demo","kind":"hard"}],"depends_\u006fn":[]}`)
					f.remove(featureRel("child", relManifest))
				}
				if k == "manifest-hidden" {
					f.setStatus("child", store.StateApplied, nil)
					editManifest(t, f, "child", `"refs":`, `"dependencies": [], "refs":`)
				}
				if k == "orphan-history" {
					f.remove(featureRel("child", relStatus))
				}
			case "inventory-after-final":
				drifted(f, demo)
				_, image := captureImage(t, f, demo)
				f.write(slotRel(demo, 1), string(image))
				f.write(featureRel("child", relStatus), "{")
			}
			r := f.run(demo)
			t.Logf("result=%s codes=%v deps=%+v diag=%+v slot=%+v", r.Result, codes(r), r.Dependents, r.Diagnostic, r.Slot)
			switch k {
			case "inventory-after-final":
				if r.Slot.State != SlotIdentical {
					t.Error("did not independently validate P or classify installed bytes")
				}
			case "snapshot-class":
				if r.Dependents.Entries[0].Snapshot != SnapshotDiffers {
					t.Error("old gen/patch do not match")
				}
			default:
				if r.Result != ResultBlocked || !hasCode(r, want[k]) {
					t.Errorf("must not be eligible; want %s", want[k])
				}
			}
		})
	}
}

func TestRepairSlotProof(t *testing.T) {
	for _, k := range []string{"slot-not-needed", "wrong-slot", "negative-old-generation", "unknown-old-kind", "missing-upper", "malformed-ambiguous", "blank-duplicate-trailer", "message-separator", "recipe-unreadable", "not-evaluated", "both-own-and-edge"} {
		t.Run(k, func(t *testing.T) {
			f := newFixture(t, "sha1")
			old := shaHex("older")
			s := spec{slug: demo, recipe: true, recordedRecipe: &old}
			switch k {
			case "slot-not-needed":
				s.recordedRecipe = nil
			case "negative-old-generation", "unknown-old-kind":
				s.rows = []store.GenerationDependency{{Slug: "other", Kind: "soft", ParentGeneration: 1}}
				if k == "negative-old-generation" {
					s.rows[0].ParentGeneration = -1
				} else {
					s.rows[0].Kind = "nonsense"
				}
			case "blank-duplicate-trailer":
				s.trailers = func(lt *landingTrailers) { lt.extra = "Tpatch-Recipe-SHA: \n" }
			case "both-own-and-edge":
				f.land(spec{slug: "p"})
				s.deps = hard("p")
				s.rows = []store.GenerationDependency{}
				s.landedContent = "other"
			case "not-evaluated":
				s.landedContent = "other"
			}
			l := f.land(s)
			switch k {
			case "slot-not-needed":
				f.write(slotRel(demo, 1), "{}\n")
			case "wrong-slot":
				_, image := captureImage(t, f, demo)
				c, _, _ := recipereceipt.DecodeCorrection(image)
				c.Generation = 9
				c.InputsSHA256, _ = recipereceipt.CorrectionInputsDigest(c)
				_, foreign, err := c.Encode()
				if err != nil {
					t.Fatal(err)
				}
				f.write(slotRel(demo, 1), string(foreign))
			case "missing-upper":
				f.latest(demo).Upper.Kind = "commit"
				f.latest(demo).Upper.Commit = strings.Repeat("e", 40)
				f.saveManifest(demo)
			case "malformed-ambiguous":
				editManifest(t, f, demo, `"current_generation": 1`, `"current_generation": 1,"current_generation":99`)
			case "message-separator":
				f.git("commit", "--amend", "-q", "-m", strings.ReplaceAll(l.trailers.message(demo), ": ", "= "))
				plain := f.run(demo)
				t.Logf("default separators %s %v", plain.Result, codes(plain))
				f.git("config", "trailer.separators", "=")
			case "recipe-unreadable":
				if err := os.Chmod(f.path(featureRel(demo, relRecipe)), 0); err != nil {
					t.Fatal(err)
				}
			case "not-evaluated":
				// Add a path that is already in the landing parent.
				f.git("checkout", "-q", "--detach", l.base)
				f.write(srcPath(demo), "before\n")
				base := f.commit("already present")
				f.git("checkout", "-q", "--detach", l.commit)
				oid := f.git("commit-tree", f.git("rev-parse", "HEAD^{tree}"), "-p", base, "-m", l.trailers.message(demo))
				f.git("checkout", "-q", "--detach", oid)
			}
			r := f.run(demo)
			t.Logf("%s %+v slot=%+v checks=%+v diag=%+v old=%+v", r.Result, r.Blockers, r.Slot, r.ProofScope, r.Diagnostic, r.OldBindings)
			switch k {
			case "slot-not-needed", "wrong-slot":
				if r.Result != ResultBlocked || r.Slot.State != SlotInvalid {
					t.Error("slot must be invalid")
				}
			case "both-own-and-edge":
				if r.Diagnostic.FirstInconsistent == nil || r.Diagnostic.SubjectProof != "fail" {
					t.Error("did not distinguish")
				}
			case "malformed-ambiguous":
				if !hasCode(r, "subject-ambiguous") {
					t.Error("wrong refusal")
				}
			case "recipe-unreadable":
				if hasCode(r, string(CodeLandingTrailerStale)) {
					t.Error("unreadable recipe treated as none")
				}
			case "not-evaluated":
				if !reflect.DeepEqual(r.ProofScope[2], CheckView{Name: checkPatchID, Result: resultNotEvaluated}) {
					t.Error("postimage not executed")
				}
			default:
				want := map[string]string{
					"negative-old-generation": "old-binding-invalid", "unknown-old-kind": "old-binding-invalid",
					"missing-upper": "history-unavailable", "blank-duplicate-trailer": "landing-trailer-malformed",
					"message-separator": "landing-trailer-malformed",
				}[k]
				if r.Result != ResultBlocked || (want != "" && !hasCode(r, want)) {
					t.Errorf("must refuse; want %s", want)
				}
			}
		})
	}
}

func TestRepairDrift(t *testing.T) {
	for _, k := range []string{"file", "slot", "config-history", "new-dependent", "dirty", "dependent-plan"} {
		t.Run(k, func(t *testing.T) {
			f, _, _ := caseA(t, "sha1")
			first := f.run(demo)
			if k == "dirty" {
				f.write("README", "uncommitted")
				r := f.run(demo)
				if r.ReceiptID != first.ReceiptID || r.PlanID != first.PlanID {
					t.Error("dirty unrelated file changes IDs")
				}
				return
			}

			if k == "dependent-plan" {
				f.setStatus("dep", store.StateApplied, hard(demo))
				r := f.run(demo)
				if r.Result != ResultEligible || r.ReceiptID != first.ReceiptID || r.PlanID == first.PlanID || len(r.Dependents.Entries) != 1 {
					t.Error("wrong ID split")
				}
				return
			}
			testHookBeforeRecheck = func() {
				switch k {
				case "config-history":
					f.git("config", "remote.origin.promisor", "true")
				case "file":
					f.write(featureRel(demo, relRecipe), "{}")
				case "slot":
					f.write(slotRel(demo, 1), "{}")
				case "new-dependent":
					f.setStatus("dep", store.StateApplied, hard(demo))
				}
			}
			defer func() { testHookBeforeRecheck = nil }()
			r := Run(Options{Path: f.root, Slug: demo, ArgCount: 1})
			testHookBeforeRecheck = nil
			t.Logf("result=%s codes=%v next=%v", r.Result, codes(r), codes(f.run(demo)))
			if !hasCode(r, string(CodeStalePlan)) {
				t.Error("drift not detected")
			}
		})
	}
}

func TestRepairProofPaths(t *testing.T) {
	for _, k := range []string{"host-path", "ensure-postimage", "admin-patch", "base-after-landing", "canonical-set", "checked-gates"} {
		t.Run(k, func(t *testing.T) {
			f := newFixture(t, "sha1")
			old := shaHex("older")
			s := spec{slug: demo, recipe: true, recordedRecipe: &old}
			var target string
			switch k {
			case "host-path":
				target = strings.Repeat(strings.Repeat("x", 198)+"/", 5) + "foo"
				s.recipeRaw = recipeJSON(demo, writeOp(srcPath(demo), "demo 1\n", ""), writeOp(target, "x", ""))
			case "ensure-postimage":
				f.write("required/file", "exists before\n")
				f.commit("has required directory")
				s.recipeRaw = recipeJSON(demo, writeOp(srcPath(demo), "demo 1\n", ""), `{"type":"ensure-directory","path":"required"}`)
			case "canonical-set":
				// Canonical object order starts with entry.length, not slug.
				f.land(spec{slug: "a", deps: []store.Dependency{}, rows: []store.GenerationDependency{{Slug: "z", Kind: "soft"}}})
				f.land(spec{slug: "b"})
				editManifest(t, f, "a", `"audit_patch":`, strings.Repeat(" ", 7000)+`"audit_patch":`)
				editManifest(t, f, "b", `"audit_patch":`, strings.Repeat(" ", 2000)+`"audit_patch":`)
				s.deps = hard("a", "b")
			}
			l := f.land(s)
			switch k {
			case "host-path":
				bid := strings.TrimSpace(string(f.gitIn([]byte("x"), "hash-object", "-w", "--stdin")))
				f.git("update-index", "--add", "--cacheinfo", "100644,"+bid+","+target)
				oid := f.git("commit-tree", f.git("write-tree"), "-p", l.base, "-m", l.trailers.message(demo))
				f.git("update-ref", "HEAD", oid)
				t.Logf("target relative=%d host with NUL=%d", len(target), len(f.root)+2+len(target))
			case "ensure-postimage":
				f.remove("required")
				f.git("add", "-u")
				f.git("commit", "--amend", "--no-edit", "-q")
			case "admin-patch":
				// Historical tree includes this extra, non-product path.
				f.write(".tpatch/admin-note", "admin\n")
				f.git("add", "--", ".tpatch/admin-note")
				p := f.gitIn(nil, "diff", "--cached", l.base, "--", ".tpatch/admin-note")
				e := f.latest(demo)
				e.PatchSHA256 = shaHex(string(p))
				e.GitPatchID = strings.Fields(string(f.gitIn(p, "patch-id", "--stable")))[0]
				f.write(featureRel(demo, relPatch), string(p))
				f.saveManifest(demo)
				l.trailers.patch = e.PatchSHA256
				f.git("add", "-A")
				f.git("commit", "--amend", "-q", "-m", l.trailers.message(demo))
			case "base-after-landing":
				// Same tree but a separate later lineage; initially not in the landing's ancestry.
				side := f.git("commit-tree", f.git("rev-parse", l.commit+"^{tree}"), "-p", l.base, "-m", "sibling with postimage")
				f.latest(demo).BaseCommit = side
				f.saveManifest(demo)
				l.trailers.base = side
				f.git("add", "-A")
				f.git("commit", "--amend", "-q", "-m", l.trailers.message(demo))
				f.git("merge", "-q", "-s", "ours", side, "-m", "bring unrelated line into HEAD")
			case "canonical-set":
				_, image := captureImage(t, f, demo)
				var row struct {
					Payload struct {
						Bindings struct {
							Parents struct {
								Value []json.RawMessage `json:"value"`
							} `json:"parents"`
						} `json:"bindings"`
					} `json:"payload"`
				}
				if err := json.Unmarshal(image, &row); err != nil {
					t.Fatal(err)
				}
				p := row.Payload.Bindings.Parents.Value
				t.Logf("canonical byte comparison=%d", bytes.Compare(p[0], p[1]))
				if bytes.Compare(p[0], p[1]) >= 0 {
					t.Error("set not sorted by canonical element bytes")
				}
				return
			case "checked-gates":
				f.write(featureRel("one", relStatus), "{")
				f.write(featureRel("two", relStatus), "{")
				f.write(slotRel(demo, 1), "{}\n")
			}
			r := f.run(demo)
			t.Logf("result=%s codes=%v checks=%+v", r.Result, codes(r), r.ProofScope)
			if k == "host-path" {
				// The same historical tree proves on both hosts. Only the
				// resolved checkout path (including its NUL) is host-specific.
				if !slices.Contains(r.ProofScope, CheckView{Name: checkPostimage, Result: "match"}) {
					t.Fatal("host compatibility must not suppress the historical postimage proof")
				}
				limit := 1024 // Darwin, ADR-053
				if runtime.GOOS == "linux" {
					limit = 4096
				}
				if len(f.path(target))+1 <= limit {
					if r.Result != ResultEligible || len(r.Blockers) != 0 {
						t.Fatalf("representable path: want eligible, got %s %+v", r.Result, r.Blockers)
					}
					return
				}
			}
			if k == "checked-gates" {
				if len(r.Blockers) != 3 {
					t.Error("separate invalid final and two unreadable inventories not listed")
				}
				return
			}
			want := map[string]string{
				"host-path": "path-unsafe", "ensure-postimage": "landing-proof-failed",
				"admin-patch": "patch-scope-unsupported", "base-after-landing": "landing-base-not-ancestor",
			}[k]
			if r.Result != ResultBlocked || !hasCode(r, want) {
				t.Errorf("unexpected success; want %s", want)
			}
		})
	}
}

func TestRepairPlanCoverage(t *testing.T) {
	f, _, _ := caseA(t, "sha1")
	first := f.run(demo)
	for _, k := range []string{"mode", "historical-only", "re-record", "remove", "subject-format", "status", "statement"} {
		t.Run(k, func(t *testing.T) {
			last := f.run(demo)
			switch k {
			case "mode":
				if err := os.Chmod(f.path(featureRel(demo, relRecipe)), 0o600); err != nil {
					t.Fatal(err)
				}
			case "historical-only":
				f.land(spec{slug: "child", deps: hard(demo)})
				f.setStatus("child", store.StateApplied, nil)
			case "re-record":
				f.land(spec{slug: "child"})
			case "remove":
				f.remove(".tpatch/features/child")
			case "subject-format":
				rel := featureRel(demo, relManifest)
				f.write(rel, " \n"+f.read(rel))
			case "status":
				rel := featureRel(demo, relStatus)
				f.write(rel, " "+f.read(rel))
			case "statement":
				g := newFixture(t, "sha1")
				g.land(spec{slug: "p"})
				g.land(spec{slug: "q"})
				g.land(spec{slug: demo, deps: hard("p")})
				g.setStatus(demo, store.StateApplied, hard("q"))
				rel := featureRel(demo, relStatements+"/q.md")
				g.write(rel, "v1")
				r1 := g.run(demo)
				g.write(rel, "v2")
				r2 := g.run(demo)
				if r1.Result != ResultEligible || r2.Result != ResultEligible || r1.ReceiptID == r2.ReceiptID || r1.PlanID == r2.PlanID {
					t.Error("statement did not bind")
				}
				return
			}
			r := f.run(demo)
			t.Logf("result=%s plan changed=%v receipt changed=%v deps=%+v", r.Result, r.PlanID != last.PlanID, r.ReceiptID != last.ReceiptID, r.Dependents)
			if r.Result != ResultEligible || r.PlanID == last.PlanID {
				t.Error("plan did not bind")
			}
			if (k == "mode" || k == "subject-format") != (r.ReceiptID != last.ReceiptID) {
				t.Error("wrong receipt identity split")
			}
			if k == "historical-only" || k == "re-record" {
				if len(r.Dependents.Entries) != 1 || r.Dependents.Entries[0].Classification != ClassDirectHistorical || len(r.Dependents.Entries[0].Historical) != 1 {
					t.Error("historical inventory missing")
				}
			}
		})
	}
	if first.Result != ResultEligible {
		t.Fatal(first.Blockers)
	}
}

func TestRepairRows(t *testing.T) {
	for _, k := range []string{"state-unapplied", "pending-prepare", "pending-candidate", "pending-recipe", "upper-short", "base-short", "base-missing-object", "base-unreachable", "partial", "truncated", "receipt-bound", "no-op-moved-head", "unknown-state", "all-soft-proved", "all-supersedes-proved", "unknown-before-inconsistent"} {
		t.Run(k, func(t *testing.T) {
			f, _, _ := caseA(t, "sha1")
			want := ""
			switch k {
			case "state-unapplied":
				f.setStatus(demo, store.StateUnapplied, nil)
				want = "state-ineligible"
			case "pending-prepare":
				f.write(".tpatch/local/intent-prepare/demo/journal.json", "{}")
				want = "recovery-required"
			case "pending-candidate":
				f.write(".tpatch/reconcile-candidates/demo/rc_0123456789ab/accept-journal.json", "{}")
				want = "recovery-required"
			case "pending-recipe":
				f.write(".tpatch/local/identity-receipts/demo/recipe-txn/journal.json", "{}")
				want = "recovery-required"
			case "upper-short":
				f.latest(demo).Upper.Commit = "deadbee"
				f.saveManifest(demo)
				want = "base-invalid"
			case "base-short":
				f.latest(demo).BaseCommit = "deadbee"
				f.saveManifest(demo)
				want = "base-ambiguous"
			case "base-missing-object":
				f.latest(demo).BaseCommit = strings.Repeat("f", 40)
				f.saveManifest(demo)
				want = "history-unavailable"
			case "base-unreachable":
				f.latest(demo).BaseCommit = f.git("commit-tree", f.git("rev-parse", "HEAD^{tree}"), "-m", "unreachable")
				f.saveManifest(demo)
				want = "base-unreachable"
			case "partial":
				f.git("config", "remote.origin.promisor", "true")
				want = "history-unavailable"
			case "truncated":
				p := f.read(featureRel(demo, relPatch))
				p = p[:strings.LastIndex(p, "\n+")+1]
				f.write(featureRel(demo, relPatch), p)
				f.latest(demo).PatchSHA256 = shaHex(p)
				f.saveManifest(demo)
				want = "patch-unparseable"
			case "receipt-bound":
				f.write(slotRel(demo, 1), strings.Repeat("x", (1<<20)+1))
				want = "limit-exceeded"
			case "no-op-moved-head":
				r, img := captureImage(t, f, demo)
				f.write(slotRel(demo, 1), string(img))
				f.commit("admin checkpoint")
				f.setStatus("kid", store.StateApplied, hard(demo))
				r2 := f.run(demo)
				if r2.Exit != 0 || r2.Result != ResultAlreadyPublished || r.ReceiptID != r2.ReceiptID || len(r2.Dependents.Entries) != 1 {
					t.Error("wrong identical rerun")
				}
				return
			case "unknown-state":
				f.setStatus(demo, store.FeatureState("not-a-state"), nil)
				want = "state-ineligible"
			case "all-soft-proved", "all-supersedes-proved":
				f.land(spec{slug: "other", noTrailers: true})
				kind := "soft"
				if k == "all-supersedes-proved" {
					kind = "supersedes"
				}
				f.setStatus(demo, store.StateApplied, []store.Dependency{{Slug: "other", Kind: kind}})
				want = "parent-unproved"
			case "unknown-before-inconsistent":
				f.land(spec{slug: "alpha"})
				f.land(spec{slug: "beta"})
				f.setStatus(demo, store.StateApplied, hard("alpha", "beta"))
				if err := os.Remove(f.path(featureRel("alpha", relManifest))); err != nil {
					t.Fatal(err)
				}
				r := f.run(demo)
				t.Logf("%+v", r.Diagnostic.Edges)
				if r.Diagnostic.FirstInconsistent == nil || r.Diagnostic.FirstInconsistent.State == EdgeUnknown {
					t.Error("unknown masks established inconsistency")
				}
				return
			}
			r := f.run(demo)
			t.Logf("%s exit=%d codes=%v", r.Result, r.Exit, codes(r))
			if r.Result != ResultBlocked || !hasCode(r, want) {
				t.Errorf("want %s", want)
			}
		})
	}
}

// TestRepairInstalledFinalMode: an installed identical final is
// accepted only with the publication mode; C2b closes OL-D116's
// preview-only mode-reporting exception.
func TestRepairInstalledFinalMode(t *testing.T) {
	for _, mode := range []os.FileMode{0o644, 0o600, 0o444} {
		f, _, _ := caseA(t, "sha1")
		_, image := captureImage(t, f, demo)
		f.write(slotRel(demo, 1), string(image))
		if err := os.Chmod(f.path(slotRel(demo, 1)), mode); err != nil {
			t.Fatal(err)
		}
		r := f.run(demo)
		if mode != FinalMode {
			if r.Exit != 2 || r.Result != ResultBlocked || r.Slot.Mode != uint32(mode) {
				t.Fatalf("mode %04o must refuse: %+v", mode, r)
			}
		} else if r.Result != ResultAlreadyPublished || r.Exit != 0 || r.Slot == nil || r.Slot.State != SlotIdentical || r.Slot.Mode != uint32(mode) {
			t.Fatalf("mode %04o: result %s exit %d slot %+v", mode, r.Result, r.Exit, r.Slot)
		}
	}
}

// TestNativeExcludedPrefix: D2's scope classes follow gitutil's
// exclusion pathspecs, which match a path and every path below it.
func TestNativeExcludedPrefix(t *testing.T) {
	for path, want := range map[string]string{
		".tpatch":                   ".tpatch/",
		".tpatch/features/a.json":   ".tpatch/",
		".tpatchx/a":                "",
		".windsurfrules":            ".windsurfrules/",
		".windsurfrules-extra":      "",
		".github/skills/x/SKILL.md": ".github/skills/",
		".github/workflows/ci.yml":  "",
		"src/.tpatch/a":             "",
		".TPATCH/f":                 ".tpatch/",
		".Tpatch":                   ".tpatch/",
		"x/.TPATCH/f":               "",
		".GITHUB/skills/x":          "",
	} {
		if got := nativeExcludedPrefix(path); got != want {
			t.Errorf("%s: got %q, want %q", path, got, want)
		}
	}
}
