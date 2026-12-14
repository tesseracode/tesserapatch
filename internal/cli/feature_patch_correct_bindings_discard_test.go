//go:build (darwin && !ios) || (linux && !android)

package cli

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	_ "unsafe"

	"github.com/tesseracode/tesserapatch/internal/receiptpub"
	"github.com/tesseracode/tesserapatch/internal/recipereceipt"
)

const cbDiscardLane = ".tpatch/local/identity-receipts/demo/binding-correction"
const cbDiscardFinal = ".tpatch/features/demo/artifacts/identity-receipts/same-byte-binding-correction/1.json"

//go:linkname cbDiscardSyncFault github.com/tesseracode/tesserapatch/internal/receiptpub.fsyncFault
var cbDiscardSyncFault func(string) error

func TestCorrectBindingsDiscardRechecksBeforeRemoval(t *testing.T) {
	for _, change := range []string{"final", "stage replacement", "journal replacement"} {
		t.Run(change, func(t *testing.T) {
			dir, root := cbFixture(t)
			plan := cbPreviewPlan(t, dir, root)
			cbCrash(t, root, plan, "prepared-dir-synced")
			spWrite(t, filepath.Join(root, ".tpatch/features/demo/artifacts/apply-recipe.json"), "{}")
			var snapshot map[string]cbEntry
			cbDiscardSyncFault = func(point string) error {
				if point != "new-dir" || snapshot != nil {
					return nil
				}
				journal, stage := cbDiscardPaths(root, plan)
				switch change {
				case "final":
					spWrite(t, filepath.Join(root, cbDiscardFinal), "foreign\n")
				case "stage replacement":
					cbReplaceFile(t, stage, filepath.Join(root, "preserved-stage"))
				case "journal replacement":
					cbReplaceFile(t, journal, filepath.Join(root, "preserved-journal"))
				}
				snapshot = cbTree(t, dir)
				return nil
			}
			t.Cleanup(func() { cbDiscardSyncFault = nil })
			out, stderr, code := runCmdExit("feature", "patch", "correct-bindings", "demo", "--json", "--path", root, "--discard-prepared", plan)
			cbDiscardSyncFault = nil
			wantExit := 2
			if change != "final" {
				wantExit = 1 // The durability step wraps the detected conflict.
			}
			if snapshot == nil || code != wantExit || !strings.Contains(out, "conflict: preserve evidence") {
				t.Fatalf("late drift: %d %s\n%s", code, stderr, out)
			}
			if after := cbTree(t, dir); !reflect.DeepEqual(snapshot, after) {
				t.Fatalf("discard touched evidence after late drift\nbefore: %+v\nafter: %+v", snapshot, after)
			}
		})
	}
}

func TestCorrectBindingsPrejournalGuidancePreservesEvidence(t *testing.T) {
	for _, point := range []string{"stage-created", "stage-written", "stage-synced", "prepared-temp-synced"} {
		t.Run(point, func(t *testing.T) {
			dir, root := cbFixture(t)
			plan := cbPreviewPlan(t, dir, root)
			cbCrash(t, root, plan, point)
			for _, mode := range [][]string{nil, nil, {"--accept", plan}, {"--discard-prepared", plan}} {
				args := append([]string{"feature", "patch", "correct-bindings", "demo", "--json", "--path", root}, mode...)
				out, stderr, code := cbRun(t, dir, args...)
				if code != 2 || !strings.Contains(out, "may be an interrupted operation") ||
					!strings.Contains(out, "ownership is unproved") || !strings.Contains(out, "manual investigation") ||
					!strings.Contains(out, "cannot clear unproved residue") || strings.Contains(out, "holds entries this build does not recognize") {
					t.Fatalf("%s %v: %d %s\n%s", point, mode, code, stderr, out)
				}
			}
			out, stderr, code := cbRun(t, dir, "recipe", "recover", "demo", "--path", root)
			if code != 2 || !strings.Contains(out, rrDirections) || !strings.Contains(out, "owner and roles are unknown") {
				t.Fatalf("recovery inspection: %d %s\n%s", code, stderr, out)
			}
			out, stderr, code = cbRun(t, dir, "status", "demo", "--path", root)
			if code != 2 || !strings.Contains(stderr, "manual investigation") || !strings.Contains(stderr, "original reviewed plan") {
				t.Fatalf("ordinary barrier guidance: %d %s\n%s", code, stderr, out)
			}
		})
	}
}

func TestCorrectBindingsDiscardKeepsQualificationAndBarriers(t *testing.T) {
	for _, which := range []string{"scratch", "filesystem", "recipe lane", "other correction lane", "unknown lane"} {
		t.Run(which, func(t *testing.T) {
			dir, root := cbFixture(t)
			plan := cbPreviewPlan(t, dir, root)
			cbCrash(t, root, plan, "prepared-dir-synced")
			spWrite(t, filepath.Join(root, ".tpatch/features/demo/artifacts/apply-recipe.json"), "{}")
			for _, rel := range []string{".tpatch/locks/reconcile/demo.lock", ".tpatch/locks/worktree-mutation.lock"} {
				if err := os.Remove(filepath.Join(root, rel)); err != nil {
					t.Fatal(err)
				}
			}
			want := "recovery-required"
			switch which {
			case "scratch":
				t.Setenv("TMPDIR", root)
				want = "workspace-unsafe"
			case "filesystem":
				cbStatfsFault = func(_ string, info cbFSInfo, _ error) (cbFSInfo, error) {
					info.Name, info.Supported = "unqualified", false
					return info, nil
				}
				t.Cleanup(func() { cbStatfsFault = nil })
				want = "unsupported-filesystem"
			case "recipe lane":
				spWrite(t, filepath.Join(root, ".tpatch/local/identity-receipts/demo/recipe-txn/journal.json"), "{}")
			case "other correction lane":
				spWrite(t, filepath.Join(root, ".tpatch/local/identity-receipts/other/binding-correction/stage"), "unproved")
			case "unknown lane":
				spWrite(t, filepath.Join(root, ".tpatch/local/identity-receipts/demo/unknown"), "unproved")
				want = "recovery-conflict"
			}
			out, stderr, code := cbRun(t, dir, "feature", "patch", "correct-bindings", "demo", "--json", "--path", root, "--discard-prepared", plan)
			cbStatfsFault = nil
			if code != 2 || !strings.Contains(out+stderr, want) {
				t.Fatalf("unsafe discard: %d %s\n%s", code, stderr, out)
			}
		})
	}
}

func TestCorrectBindingsDiscardInterruptedAfterJournalRemoval(t *testing.T) {
	dir, root := cbFixture(t)
	plan := cbPreviewPlan(t, dir, root)
	cbCrash(t, root, plan, "prepared-dir-synced")
	spWrite(t, filepath.Join(root, ".tpatch/features/demo/artifacts/apply-recipe.json"), "{}")
	args := []string{"feature", "patch", "correct-bindings", "demo", "--json", "--path", root, "--discard-prepared", plan}
	cbBoundaryHook = func(point string) error {
		if point == "journal-removed" {
			return errors.New("stop discard after journal removal")
		}
		return nil
	}
	t.Cleanup(func() { cbBoundaryHook = nil })
	out, stderr, code := runCmdExit(args...)
	cbBoundaryHook = nil
	if code != 1 || !strings.Contains(out, "cleanup-incomplete") {
		t.Fatalf("discard interruption: %d %s\n%s", code, stderr, out)
	}
	out, stderr, code = cbRun(t, dir, args...)
	if code != 2 || raJSON(t, out)["result"] != "blocked" {
		t.Fatalf("empty lane was removed by name: %d %s\n%s", code, stderr, out)
	}
	entries, err := os.ReadDir(filepath.Join(root, cbDiscardLane))
	if err != nil || len(entries) != 0 {
		t.Fatalf("expected preserved empty unjournaled lane: %v %v", entries, err)
	}
	out, stderr, code = cbRun(t, dir, "feature", "deps", "demo", "--path", root)
	if code != 0 {
		t.Fatalf("empty lane still blocks ordinary commands: %d %s\n%s", code, stderr, out)
	}
}

func cbDiscardPaths(root, plan string) (journal, stage string) {
	lane := filepath.Join(root, cbDiscardLane)
	return filepath.Join(lane, "journal.json"), filepath.Join(lane, "stage-"+strings.TrimPrefix(plan[68:], "ir_"))
}

func cbChangeJournal(t *testing.T, journal string, change func(map[string]any)) {
	t.Helper()
	raw, err := os.ReadFile(journal)
	if err != nil {
		t.Fatal(err)
	}
	var fields map[string]any
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.UseNumber()
	if err := decoder.Decode(&fields); err != nil {
		t.Fatal(err)
	}
	change(fields)
	raw, err = json.Marshal(fields)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(journal, append(raw, '\n'), 0o600); err != nil {
		t.Fatal(err)
	}
}

func cbReplaceFile(t *testing.T, path, preserved string) {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(path, preserved); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, raw, info.Mode().Perm()); err != nil {
		t.Fatal(err)
	}
}

func TestCorrectBindingsDiscardOwnedEvidenceRefusals(t *testing.T) {
	for _, which := range []string{
		"wrong context", "wrong receipt ID", "journal context", "journal receipt ID",
		"input digest", "input name", "input missing", "input extra",
		"journal kind", "journal slug", "journal final path", "journal stage inode",
		"journal mode", "journal hardlink", "journal symlink", "journal partial", "journal oversized",
		"stage contents", "stage replacement", "stage mode", "stage hardlink", "stage symlink", "stage oversized",
		"present final", "installed absent", "subject generation", "subject entry", "subject slug",
	} {
		t.Run(which, func(t *testing.T) {
			dir, root := cbFixture(t)
			plan := cbPreviewPlan(t, dir, root)
			point := "prepared-dir-synced"
			if which == "installed absent" {
				point = "installed-dir-synced"
			}
			cbCrash(t, root, plan, point)
			for _, rel := range []string{".tpatch/locks/reconcile/demo.lock", ".tpatch/locks/worktree-mutation.lock"} {
				if err := os.Remove(filepath.Join(root, rel)); err != nil {
					t.Fatal(err)
				}
			}
			journal, stage := cbDiscardPaths(root, plan)
			supplied := plan
			switch which {
			case "wrong context":
				supplied = "bc_" + strings.Repeat("0", 64) + plan[67:]
			case "wrong receipt ID":
				supplied = plan[:71] + strings.Repeat("0", 64)
			case "journal context":
				cbChangeJournal(t, journal, func(j map[string]any) { j["preview_context_sha256"] = strings.Repeat("0", 64) })
			case "journal receipt ID":
				cbChangeJournal(t, journal, func(j map[string]any) { j["receipt_id"] = "ir_" + strings.Repeat("0", 64) })
			case "input digest", "input name", "input missing", "input extra":
				cbChangeJournal(t, journal, func(j map[string]any) {
					in := j["inputs"].([]any)
					switch which {
					case "input digest":
						in[0].(map[string]any)["sha256"] = strings.Repeat("0", 64)
					case "input name":
						in[0].(map[string]any)["name"] = "foreign"
					case "input missing":
						j["inputs"] = []any{}
					case "input extra":
						j["inputs"] = append(in, map[string]any{"name": "extra", "sha256": strings.Repeat("0", 64)})
					}
				})
			case "journal kind":
				cbChangeJournal(t, journal, func(j map[string]any) { j["kind"] = "legacy-generation-adoption" })
			case "journal slug":
				cbChangeJournal(t, journal, func(j map[string]any) { j["feature"] = "other" })
			case "journal final path":
				cbChangeJournal(t, journal, func(j map[string]any) {
					j["final"].(map[string]any)["path"] = strings.Replace(cbDiscardFinal, "/1.json", "/2.json", 1)
				})
			case "journal stage inode":
				cbChangeJournal(t, journal, func(j map[string]any) { j["stage"].(map[string]any)["ino"] = json.Number("1") })
			case "journal mode", "stage mode":
				path, mode := journal, os.FileMode(0o644)
				if which == "stage mode" {
					path, mode = stage, 0o600
				}
				if err := os.Chmod(path, mode); err != nil {
					t.Fatal(err)
				}
			case "journal hardlink", "stage hardlink", "journal symlink", "stage symlink":
				path := journal
				if strings.HasPrefix(which, "stage") {
					path = stage
				}
				alias := filepath.Join(root, "alias")
				if strings.HasSuffix(which, "hardlink") {
					if err := os.Link(path, alias); err != nil {
						t.Fatal(err)
					}
				} else {
					if err := os.Rename(path, alias); err != nil {
						t.Fatal(err)
					}
					if err := os.Symlink(alias, path); err != nil {
						t.Fatal(err)
					}
				}
			case "journal partial":
				spWrite(t, journal, "{")
			case "journal oversized", "stage oversized":
				path, size := journal, receiptpub.MaxJournalBytes+1
				if which == "stage oversized" {
					path, size = stage, receiptpub.MaxFinalBytes+1
				}
				if err := os.Truncate(path, int64(size)); err != nil {
					t.Fatal(err)
				}
			case "stage contents":
				spWrite(t, stage, "{}\n")
			case "stage replacement":
				cbReplaceFile(t, stage, filepath.Join(root, "preserved-stage"))
			case "present final":
				spWrite(t, filepath.Join(root, cbDiscardFinal), "foreign\n")
			case "installed absent":
				if err := os.Remove(filepath.Join(root, cbDiscardFinal)); err != nil {
					t.Fatal(err)
				}
			case "subject generation", "subject entry":
				path := filepath.Join(root, ".tpatch/features/demo/artifacts/patch-generations.json")
				cbChangeJournal(t, path, func(m map[string]any) {
					e := m["generations"].([]any)[0].(map[string]any)
					if which == "subject generation" {
						m["current_generation"], e["generation"] = json.Number("2"), json.Number("2")
					} else {
						e["recipe_sha256"] = strings.Repeat("0", 64)
					}
				})
			case "subject slug":
				path := filepath.Join(root, ".tpatch/features/demo/status.json")
				cbChangeJournal(t, path, func(s map[string]any) { s["slug"] = "other" })
			}
			out, stderr, code := cbRun(t, dir, "feature", "patch", "correct-bindings", "demo", "--json", "--path", root, "--discard-prepared", supplied)
			if code != 2 || raJSON(t, out)["result"] != "blocked" {
				t.Fatalf("unproved discard %s: %d %s\n%s", which, code, stderr, out)
			}
		})
	}
}

func TestCorrectBindingsDiscardMissingStageAndInterruptions(t *testing.T) {
	for _, which := range []string{"unchanged", "context drift", "recipe drift", "tampered inputs", "interrupted unchanged", "interrupted drift"} {
		t.Run(which, func(t *testing.T) {
			dir, root := cbFixture(t)
			plan := cbPreviewPlan(t, dir, root)
			cbCrash(t, root, plan, "prepared-dir-synced")
			journal, stage := cbDiscardPaths(root, plan)
			args := []string{"feature", "patch", "correct-bindings", "demo", "--json", "--path", root, "--discard-prepared", plan}
			if which == "recipe drift" || which == "interrupted drift" {
				spWrite(t, filepath.Join(root, ".tpatch/features/demo/artifacts/apply-recipe.json"), "{}")
			}
			if strings.HasPrefix(which, "interrupted") {
				cbBoundaryHook = func(point string) error {
					if point == "stage-removed" {
						return errors.New("stop discard after stage removal")
					}
					return nil
				}
				t.Cleanup(func() { cbBoundaryHook = nil })
				out, stderr, code := runCmdExit(args...)
				cbBoundaryHook = nil
				if code != 1 || !strings.Contains(out, "cleanup-incomplete") || strings.Contains(out, "cleanup_plan_id") {
					t.Fatalf("interrupted discard: %d %s\n%s", code, stderr, out)
				}
			} else if err := os.Remove(stage); err != nil {
				t.Fatal(err)
			}
			if which == "context drift" {
				spWrite(t, filepath.Join(root, ".tpatch/config.yaml"), "features_dependencies: true\n# drift\n")
			}
			if which == "tampered inputs" {
				cbChangeJournal(t, journal, func(j map[string]any) { j["inputs"].([]any)[0].(map[string]any)["sha256"] = strings.Repeat("0", 64) })
			}
			if which == "recipe drift" || which == "interrupted drift" || which == "tampered inputs" {
				out, stderr, code := cbRun(t, dir, args...)
				if code != 2 || !strings.Contains(out, "cannot be reconstructed") || !strings.Contains(out, "manual investigation") {
					t.Fatalf("unreconstructible old bytes: %d %s\n%s", code, stderr, out)
				}
			} else {
				before := cbTree(t, dir)
				out, stderr, code := runCmdExit(args...)
				if code != 0 || raJSON(t, out)["result"] != "discarded-prepared" {
					t.Fatalf("reconstructible old bytes: %d %s\n%s", code, stderr, out)
				}
				cbDiscardOnly(t, dir, root, before)
			}
		})
	}
}

func TestCorrectBindingsDiscardDoesNotNeedCurrentAdmission(t *testing.T) {
	dir, root := cbFixture(t)
	plan := cbPreviewPlan(t, dir, root)
	cbCrash(t, root, plan, "prepared-dir-synced")
	cbChangeJournal(t, filepath.Join(root, ".tpatch/features/demo/status.json"), func(s map[string]any) {
		s["state"] = "rejected"
		s["depends_on"] = []any{map[string]any{"slug": "missing", "kind": "hard"}}
	})
	spWrite(t, filepath.Join(root, ".tpatch/features/unknown/status.json"), "{")
	spWrite(t, filepath.Join(root, ".tpatch/features/demo/artifacts/post-apply.patch"), "changed patch")
	raGit(t, root, "commit", "--allow-empty", "-q", "-m", "unrelated HEAD")
	args := []string{"feature", "patch", "correct-bindings", "demo", "--json", "--path", root}
	out, stderr, code := cbRun(t, dir, append(args, "--accept", plan)...)
	if code != 2 {
		t.Fatalf("stale admission authorized resume: %d %s\n%s", code, stderr, out)
	}
	before := cbTree(t, dir)
	out, stderr, code = runCmdExit(append(args, "--discard-prepared", plan)...)
	if code != 0 || raJSON(t, out)["result"] != "discarded-prepared" || !strings.Contains(out, "does not accept a receipt or establish current eligibility") {
		t.Fatalf("discard-only outcome: %d %s\n%s", code, stderr, out)
	}
	cbDiscardOnly(t, dir, root, before)
}

func TestCorrectBindingsDiscardStageMustDecodeForSubject(t *testing.T) {
	for _, which := range []string{"generation", "entry", "recomputed generation", "inputs digest"} {
		t.Run(which, func(t *testing.T) {
			dir, root := cbFixture(t)
			plan := cbPreviewPlan(t, dir, root)
			cbCrash(t, root, plan, "prepared-dir-synced")
			journal, stage := cbDiscardPaths(root, plan)
			raw, err := os.ReadFile(stage)
			if err != nil {
				t.Fatal(err)
			}
			c, _, err := recipereceipt.DecodeCorrection(raw)
			if err != nil {
				t.Fatal(err)
			}
			switch which {
			case "generation":
				c.Generation++
			case "entry":
				c.Entry.SHA256 = strings.Repeat("0", 64)
			case "recomputed generation":
				c.RecomputedGenerationID = "pg_000000000000"
			}
			c.InputsSHA256, err = recipereceipt.CorrectionInputsDigest(c)
			if err != nil {
				t.Fatal(err)
			}
			id, raw, err := c.Encode()
			if err != nil {
				t.Fatal(err)
			}
			if which == "inputs digest" {
				value, err := recipereceipt.ParseStrict(raw)
				if err != nil {
					t.Fatal(err)
				}
				for i := range value.Members {
					if value.Members[i].Key == "payload" {
						payload := &value.Members[i].Value
						for j := range payload.Members {
							if payload.Members[j].Key == "bindings" {
								bindings := &payload.Members[j].Value
								for k := range bindings.Members {
									if bindings.Members[k].Key == "inputs_sha256" {
										bindings.Members[k].Value = recipereceipt.Obj(
											recipereceipt.M("state", recipereceipt.Str("derived")),
											recipereceipt.M("value", recipereceipt.Str(strings.Repeat("0", 64))))
									}
								}
							}
						}
					}
				}
				for i, m := range value.Members {
					if m.Key == "receipt_id" {
						value.Members = append(value.Members[:i], value.Members[i+1:]...)
						break
					}
				}
				canon, err := recipereceipt.Canonical(value)
				if err != nil {
					t.Fatal(err)
				}
				id = recipereceipt.ReceiptID(canon)
				value.Members = append(value.Members, recipereceipt.M("receipt_id", recipereceipt.Str(id)))
				raw, err = recipereceipt.Canonical(value)
				if err != nil {
					t.Fatal(err)
				}
				raw = append(raw, '\n')
			}
			newStage := filepath.Join(filepath.Dir(stage), "stage-"+id[3:])
			if err := os.WriteFile(stage, raw, 0o644); err != nil {
				t.Fatal(err)
			}
			if err := os.Rename(stage, newStage); err != nil {
				t.Fatal(err)
			}
			cbChangeJournal(t, journal, func(j map[string]any) {
				j["receipt_id"] = id
				j["stage"].(map[string]any)["name"] = filepath.Base(newStage)
				j["final"].(map[string]any)["sha256"] = cbSHA(string(raw))
				j["final"].(map[string]any)["length"] = len(raw)
				j["inputs"].([]any)[0].(map[string]any)["sha256"] = c.InputsSHA256
			})
			supplied := plan[:68] + id
			out, stderr, code := cbRun(t, dir, "feature", "patch", "correct-bindings", "demo", "--json", "--path", root, "--discard-prepared", supplied)
			if code != 2 {
				t.Fatalf("self-consistent envelope bypassed subject/correction proof: %d %s\n%s", code, stderr, out)
			}
		})
	}
}

func TestCorrectBindingsDiscardChangedProof(t *testing.T) {
	for _, point := range []string{"prepared-linked", "prepared-renamed", "prepared-dir-synced", "revalidated"} {
		t.Run(point, func(t *testing.T) { cbDiscardChangedProof(t, point) })
	}
}

func cbDiscardChangedProof(t *testing.T, point string) {
	t.Helper()
	dir, root := cbFixture(t)
	plan := cbPreviewPlan(t, dir, root)
	cbCrash(t, root, plan, point)
	recipe := filepath.Join(root, ".tpatch/features/demo/artifacts/apply-recipe.json")
	spWrite(t, recipe, "{}")
	args := []string{"feature", "patch", "correct-bindings", "demo", "--json", "--path", root}
	out, stderr, code := cbRun(t, dir, args...)
	if code != 2 || !strings.Contains(out, "original reviewed plan") ||
		!strings.Contains(out, "fresh full proof") || !strings.Contains(out, "Preserve evidence before deliberate discard") {
		t.Fatalf("stale-proof recovery guidance: %d %s\n%s", code, stderr, out)
	}
	out, stderr, code = cbRun(t, dir, append(args, "--accept", plan)...)
	if code != 2 || raJSON(t, out)["result"] != "blocked" {
		t.Fatalf("changed proof resumed: %d %s\n%s", code, stderr, out)
	}
	wrong := "bc_" + strings.Repeat("0", 64) + plan[67:]
	out, stderr, code = cbRun(t, dir, append(args, "--discard-prepared", wrong)...)
	if code != 2 {
		t.Fatalf("wrong plan discarded: %d %s\n%s", code, stderr, out)
	}
	before := cbTree(t, dir)
	out, stderr, code = runCmdExit(append(args, "--discard-prepared", plan)...)
	if code != 0 || raJSON(t, out)["result"] != "discarded-prepared" {
		t.Fatalf("original plan must clear only owned evidence despite failed current proof: %d %s\n%s", code, stderr, out)
	}
	cbDiscardOnly(t, dir, root, before)
	if data, err := os.ReadFile(recipe); err != nil || string(data) != "{}" {
		t.Fatalf("discard changed current inputs: %q %v", data, err)
	}
	out, stderr, code = cbRun(t, dir, "feature", "deps", "demo", "--path", root)
	if code != 0 || strings.Contains(out+stderr, "recovery-required") {
		t.Fatalf("owned lane still gates ordinary commands: %d %s\n%s", code, stderr, out)
	}
	out, stderr, code = cbRun(t, dir, args...)
	if code != 2 || raJSON(t, out)["result"] != "blocked" || !strings.Contains(out, "recipe-") {
		t.Fatalf("discard hid the current proof failure: %d %s\n%s", code, stderr, out)
	}
}

// Only the owned lane entries disappear. Its parent's entry metadata changes;
// all other content, modes, identities and timestamps stay exact (except atime).
func cbDiscardOnly(t *testing.T, dir, root string, before map[string]cbEntry) {
	t.Helper()
	lane, err := filepath.Rel(dir, filepath.Join(root, cbDiscardLane))
	if err != nil {
		t.Fatal(err)
	}
	parent := filepath.Dir(lane)
	after := cbTree(t, dir)
	for name, was := range before {
		if name == lane || strings.HasPrefix(name, lane+string(filepath.Separator)) {
			if _, exists := after[name]; exists {
				t.Errorf("discard left owned entry %s", name)
			}
			continue
		}
		now, exists := after[name]
		if name == parent {
			now.size, now.mtime, now.ctime, now.nlink = was.size, was.mtime, was.ctime, was.nlink
		}
		if !exists || now != was {
			t.Errorf("discard changed unrelated entry %s: %+v -> %+v", name, was, now)
		}
	}
	for name := range after {
		if _, exists := before[name]; !exists {
			t.Errorf("discard created %s", name)
		}
	}
	if _, err := os.Lstat(filepath.Join(root, cbDiscardFinal)); !os.IsNotExist(err) {
		t.Fatalf("discard wrote a final: %v", err)
	}
}
