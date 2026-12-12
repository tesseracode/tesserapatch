//go:build darwin || linux

package recipeassess

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/tesseracode/tesserapatch/internal/recipereceipt"
	"github.com/tesseracode/tesserapatch/internal/store"
	"github.com/tesseracode/tesserapatch/internal/workflow"
)

func lifetimeRequest(f *fixture) LifetimeRequest {
	f.t.Helper()
	return LifetimeRequest{Root: f.root, Slug: slug, Head: f.head(),
		Recipe: []byte(f.read(featureRel(relRecipe))), RecipeMode: f.identity(featureRel(relRecipe)).Mode, Forward: true}
}

func lifetimeCheck(t *testing.T, f *fixture, req LifetimeRequest, want LifetimeOutcome, code recipereceipt.Code) *LifetimeAnchor {
	t.Helper()
	before := treeState(t, f.dir)
	s := SelectLifetime(req)
	got, anchor, err := s.Recheck()
	s.Close()
	assertSameTree(t, before, treeState(t, f.dir))
	if got != want {
		t.Fatalf("outcome %s, want %s: %v", got, want, err)
	}
	if code != "" {
		ref, ok := recipereceipt.AsRefusal(err)
		if !ok || ref.Code != code {
			t.Fatalf("want %s, got %v", code, err)
		}
	} else if err != nil {
		t.Fatal(err)
	}
	if got != LifetimeSelected && anchor != nil {
		t.Fatalf("unchecked claim leaked: %+v", anchor)
	}
	return anchor
}

func installLifetime(f *fixture, kind recipereceipt.ReceiptKind, base string) string {
	f.t.Helper()
	_, id, raw := f.expectedReceipt(kind, base, []recipereceipt.GateResult{f.gate(base, "a.txt")}, recipereceipt.Prerequisites{})
	f.write(featureRel(slotRel(kind)), string(raw))
	return id
}

func TestLifetimeR12Agreement(t *testing.T) {
	for _, kind := range slotKinds {
		t.Run(string(kind), func(t *testing.T) {
			for _, scenario := range []string{"live-only", "unchanged", "swapped", "deleted", "opposite-slot", "both-live", "committed-deletion", "object-unavailable"} {
				t.Run(scenario, func(t *testing.T) {
					f, base, _ := newAdoptFixture(t)
					id := installLifetime(f, kind, base)
					rel := featureRel(slotRel(kind))
					if scenario != "live-only" {
						f.commit("receipt R1")
					}
					want, code := LifetimeSelected, recipereceipt.Code("")
					switch scenario {
					case "swapped":
						// R2 is independently valid for the SAME owner and B.
						// A passing matching sidecar cannot bypass R12.
						f.setRecipe(recipeJSON(slug, writeOp("a.txt", "different postimage\n", gateOf("hi\n"))))
						f.write(featureRel(relProvenance), `{"base_commit":"`+base+`","generated_at":"2020-01-01T00:00:00Z","recipe_sha256":"`+shaHex(f.read(featureRel(relRecipe)))+`"}`)
						id2 := installLifetime(f, kind, base)
						if id2 == id {
							t.Fatal("replacement control did not change receipt")
						}
						want, code = LifetimeRefused, recipereceipt.CodeBindingConflict
					case "deleted":
						f.remove(rel)
						want = LifetimeNoSlot
					case "opposite-slot", "both-live":
						other := slotKinds[0]
						if kind == other {
							other = slotKinds[1]
						}
						if scenario == "opposite-slot" {
							f.remove(rel)
						}
						installLifetime(f, other, base)
						want, code = LifetimeRefused, recipereceipt.CodeBindingConflict
					case "committed-deletion":
						f.remove(rel)
						f.commit("deletion acknowledged")
						// No older-commit search: first-live receipt can select.
						id = installLifetime(f, kind, base)
					case "object-unavailable":
						oid := f.git("rev-parse", "HEAD:"+rel)
						if err := os.Remove(f.path(".git/objects/" + oid[:2] + "/" + oid[2:])); err != nil {
							t.Fatal(err)
						}
						want, code = LifetimeRefused, recipereceipt.CodeHistoryUnavailable
					}
					req := lifetimeRequest(f)
					a := lifetimeCheck(t, f, req, want, code)
					if want == LifetimeSelected && (a == nil || a.Kind != kind || a.Member != slug || a.Base != base || a.ReceiptID != id) {
						t.Fatalf("selected claim: %+v", a)
					}
					if scenario == "swapped" {
						// Committing R2 discharges the agreement conflict; the
						// exact same proof must now pass, killing vacuous refusal.
						f.commit("receipt R2")
						lifetimeCheck(t, f, lifetimeRequest(f), LifetimeSelected, "")
					}
				})
			}
		})
	}
}

func TestLifetimeGateDecodeParity(t *testing.T) {
	for _, key := range []string{"operations", "Operations"} {
		for _, tail := range []struct {
			raw   string
			gated bool
		}{
			{`[{"type":"write-file","path":"a.txt","content":"y"}]`, true},
			{`[{"type":"write-file","path":"a.txt","preimage_hash":null}]`, false},
			{`[]`, false},
			{`null`, false},
		} {
			t.Run(key+"/"+tail.raw, func(t *testing.T) {
				raw := []byte(fmt.Sprintf(`{"feature":"demo",%q:[{"type":"write-file","path":"a.txt","preimage_hash":""}],"operations":%s}`, key, tail.raw))
				var recipe workflow.ApplyRecipe
				if err := json.Unmarshal(raw, &recipe); err != nil {
					t.Fatal(err)
				}
				legacy := false
				for _, op := range recipe.Operations {
					legacy = legacy || op.Type == "write-file" && op.PreimageHash != nil
				}
				got, err := lifetimeHasGate(raw)
				if err != nil || got != legacy || got != tail.gated {
					t.Fatalf("gate=%v legacy=%v want=%v err=%v", got, legacy, tail.gated, err)
				}
				f := newFixture(t)
				req := lifetimeRequest(f)
				req.Recipe = raw
				want := LifetimeNotUsed
				if tail.gated {
					want = LifetimeNoSlot
				}
				lifetimeCheck(t, f, req, want, "")
			})
		}
	}
}

func TestLifetimeConsumerBindings(t *testing.T) {
	for _, kind := range slotKinds {
		for _, change := range []string{"mode", "subject", "owner", "ungated-owner"} {
			t.Run(string(kind)+"/"+change, func(t *testing.T) {
				f, base, _ := newAdoptFixture(t)
				installLifetime(f, kind, base)
				req := lifetimeRequest(f)
				lifetimeCheck(t, f, req, LifetimeSelected, "")
				switch change {
				case "mode":
					req.RecipeMode ^= 0o100
				case "subject":
					req.Recipe = append(req.Recipe, ' ')
				case "owner":
					req.Recipe = []byte(strings.Replace(string(req.Recipe), `"demo"`, `"foreign"`, 1))
				case "ungated-owner":
					req.Recipe = []byte(`{"feature":"foreign","operations":[]}`)
				}
				before := treeState(t, f.dir)
				s := SelectLifetime(req)
				out, anchor, err := s.Recheck()
				s.Close()
				assertSameTree(t, before, treeState(t, f.dir))
				if out != LifetimeRefused || anchor != nil || err == nil {
					t.Fatalf("consumer mismatch admitted: %s %+v %v", out, anchor, err)
				}
				if strings.Contains(change, "owner") && !recipereceipt.IsOwnerError(err) {
					t.Fatalf("owner did not precede binding: %v", err)
				}
			})
		}
	}
}

func TestLifetimeRefusalSurvivesRestore(t *testing.T) {
	f, base, _ := newAdoptFixture(t)
	installLifetime(f, slotKinds[0], base)
	s := SelectLifetime(lifetimeRequest(f))
	defer s.Close()
	if out, _, err := s.Recheck(); out != LifetimeSelected || err != nil {
		t.Fatalf("control: %s %v", out, err)
	}
	slot := f.path(featureRel(slotRel(slotKinds[0])))
	if err := os.Rename(slot, slot+".away"); err != nil {
		t.Fatal(err)
	}
	if out, a, err := s.Recheck(); out != LifetimeRefused || a != nil || err == nil {
		t.Fatalf("drift kept authority: %s %+v %v", out, a, err)
	}
	if err := os.Rename(slot+".away", slot); err != nil {
		t.Fatal(err)
	}
	if err := s.c.recheck(); err != nil {
		t.Fatalf("restore control must recover raw capture: %v", err)
	}
	if out, a, err := s.Recheck(); out != LifetimeRefused || a != nil || err == nil {
		t.Fatalf("restore revived authority: %s %+v %v", out, a, err)
	}
}

func TestLifetimeFullProof(t *testing.T) {
	for _, kind := range slotKinds {
		t.Run(string(kind), func(t *testing.T) {
			for _, tc := range []struct {
				name string
				code recipereceipt.Code
				edit func(*fixture, string)
			}{
				{"subject-bytes", recipereceipt.CodeBindingConflict, func(f *fixture, b string) { f.setRecipe(f.read(featureRel(relRecipe)) + "\n") }},
				{"subject-mode", recipereceipt.CodeBindingConflict, func(f *fixture, b string) { f.writeMode(featureRel(relRecipe), f.read(featureRel(relRecipe)), 0o600) }},
				{"prior-appears", recipereceipt.CodeBindingConflict, func(f *fixture, b string) {
					f.write(featureRel(relProvenance), `{"base_commit":"`+b+`","generated_at":"2020-01-01T00:00:00Z"}`)
				}},
				{"canonical-bytes", recipereceipt.CodeBindingMalformed, func(f *fixture, b string) {
					f.write(featureRel(slotRel(kind)), strings.TrimSpace(f.read(featureRel(slotRel(kind)))))
				}},
				{"false-proof", recipereceipt.CodeBindingConflict, func(f *fixture, b string) {
					r, _, _ := f.expectedReceipt(kind, b, []recipereceipt.GateResult{f.gate(b, "a.txt")}, recipereceipt.Prerequisites{})
					r.Proof[0].SHA256 = strings.Repeat("0", 64)
					_, raw, err := r.Encode()
					if err != nil {
						t.Fatal(err)
					}
					f.write(featureRel(slotRel(kind)), string(raw))
				}},
				{"literal-not-postimage", recipereceipt.CodeGateDisagrees, func(f *fixture, b string) {
					f.setRecipe(recipeJSON(slug, writeOp("a.txt", "hi\n", gateOf("not hi\n"))))
					installLifetime(f, kind, b)
				}},
				{"ordered-failure", recipereceipt.CodeProofFailed, func(f *fixture, b string) {
					f.setRecipe(recipeJSON(slug, writeOp("a.txt", "bye\n", gateOf("hi\n")), `{"type":"replace-in-file","path":"a.txt","search":"missing","replace":"x"}`))
					r, _, _ := f.expectedReceipt(kind, b, []recipereceipt.GateResult{f.gate(b, "a.txt"), {Kind: recipereceipt.GateNotWriteFile}}, recipereceipt.Prerequisites{})
					_, raw, err := r.Encode()
					if err != nil {
						t.Fatal(err)
					}
					f.write(featureRel(slotRel(kind)), string(raw))
				}},
				{"unreachable", recipereceipt.CodeBaseUnreachable, func(f *fixture, b string) {
					f.git("checkout", "-q", "--orphan", "other")
					f.commit("unrelated")
				}},
				{"slot-mode", recipereceipt.CodeBindingMalformed, func(f *fixture, b string) {
					f.writeMode(featureRel(slotRel(kind)), f.read(featureRel(slotRel(kind))), 0o755)
				}},
			} {
				t.Run(tc.name, func(t *testing.T) {
					f, base, _ := newAdoptFixture(t)
					installLifetime(f, kind, base)
					tc.edit(f, base)
					lifetimeCheck(t, f, lifetimeRequest(f), LifetimeRefused, tc.code)
				})
			}
		})
	}
}

func TestLifetimeNotManualTerminal(t *testing.T) {
	f := newFixture(t)
	base := f.head()
	id := f.acceptManual()
	f.commit("checkpoint")
	// Later status, VerifyRecord, index, patch, marker and P6 are not
	// lifetime bindings. Deliberately leave terminal re-entry impossible.
	st := appliedStatus("aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa")
	st.Verify = &store.VerifyRecord{VerifiedAt: "later", Passed: true}
	f.setStatus(st)
	f.write(relIndex, "stale index")
	f.write(featureRel(relPatch), "not a patch")
	f.write(featureRel(relStale), "changed marker")
	f.write(featureRel("artifacts/recipe-capture-event.json"), "not P6")
	f.write("later.txt", "unrelated")
	f.commit("later state")
	a := lifetimeCheck(t, f, lifetimeRequest(f), LifetimeSelected, "")
	if a.Base != base || a.ReceiptID != id {
		t.Fatalf("manual anchor rebound: %+v", a)
	}
	rep := f.run(ActionAssess)
	if rep.Result == ResultAlreadyAccepted {
		t.Fatal("manual terminal incorrectly accepted the lifetime-only control")
	}
}

func TestLifetimeAdoptionSourceAndRecheck(t *testing.T) {
	f, base, _ := newAdoptFixture(t)
	installLifetime(f, slotKinds[1], base)
	req := lifetimeRequest(f)
	s := SelectLifetime(req)
	defer s.Close()
	if out, _, err := s.Recheck(); out != LifetimeSelected || err != nil {
		t.Fatalf("control: %s %v", out, err)
	}
	f.swapSameBytes(featureRel(relRecipe))
	if out, a, err := s.Recheck(); out != LifetimeRefused || a != nil || err == nil {
		t.Fatalf("same-byte identity drift: %s %+v %v", out, a, err)
	}
	lifetimeCheck(t, f, req, LifetimeSelected, "")
	st := appliedStatus(f.head())
	f.setStatus(st)
	lifetimeCheck(t, f, lifetimeRequest(f), LifetimeRefused, recipereceipt.CodeBaseSourceConflict)
	f.commit("changed source")
	lifetimeCheck(t, f, lifetimeRequest(f), LifetimeRefused, recipereceipt.CodeBaseSourceConflict)
	req.Head = base
	lifetimeCheck(t, f, req, LifetimeRefused, CodeStalePlan)
}

func TestLifetimeNoUseAndNoSlot(t *testing.T) {
	for _, req := range []LifetimeRequest{
		{Root: "/does-not-exist", Forward: false},
		{Root: "/does-not-exist", Forward: true, Slug: slug, Recipe: []byte(`{"feature":"demo","operations":[]}`)},
		{Root: "/does-not-exist", Forward: true, Slug: slug, Recipe: []byte(recipeJSON(slug, writeOp("a.txt", "legacy", "")))},
	} {
		s := SelectLifetime(req)
		out, a, err := s.Recheck()
		s.Close()
		if out != LifetimeNotUsed || a != nil || err != nil {
			t.Fatalf("no-use read/proof: %s %+v %v", out, a, err)
		}
	}
	for _, sidecar := range []string{"", "weak", "malformed"} {
		t.Run(sidecar, func(t *testing.T) {
			f := newFixture(t)
			if sidecar == "weak" {
				f.write(featureRel(relProvenance), `{"base_commit":"`+f.head()+`","generated_at":"uninterpreted old assertion"}`)
			} else if sidecar == "malformed" {
				f.write(featureRel(relProvenance), "{")
			}
			req := lifetimeRequest(f)
			t.Setenv("GIT_DIR", "/must-not-be-consulted")
			lifetimeCheck(t, f, req, LifetimeNoSlot, "")
		})
	}
}

func TestLifetimePrerequisiteProjection(t *testing.T) {
	for _, kind := range slotKinds {
		t.Run(string(kind), func(t *testing.T) {
			f, base, _ := newAdoptFixture(t)
			st := appliedStatus(base)
			st.DependsOn = []store.Dependency{{Slug: "parent", Kind: "hard"}, {Slug: "sibling", Kind: "soft"}}
			f.setStatus(st)
			f.setRecipe(recipeJSON(slug, writeOp("a.txt", "bye\n", gateOf("hi\n")),
				`{"type":"append-file","path":"a.txt","content":"more\n","created_by":"parent"}`))
			pre := recipereceipt.Prerequisites{EffectiveDAG: true, DependsOn: []recipereceipt.Dependency{{Slug: "parent", Kind: "hard"}}}
			_, _, raw := f.expectedReceipt(kind, base,
				[]recipereceipt.GateResult{f.gate(base, "a.txt"), {Kind: recipereceipt.GateNotWriteFile}}, pre)
			f.write(featureRel(slotRel(kind)), string(raw))
			lifetimeCheck(t, f, lifetimeRequest(f), LifetimeSelected, "")
			st.DependsOn[1].Kind = "hard"
			f.setStatus(st)
			lifetimeCheck(t, f, lifetimeRequest(f), LifetimeSelected, "")
			st.DependsOn[0].Kind = "soft"
			f.setStatus(st)
			lifetimeCheck(t, f, lifetimeRequest(f), LifetimeRefused, recipereceipt.CodeBindingConflict)
			st.DependsOn = st.DependsOn[1:]
			f.setStatus(st)
			lifetimeCheck(t, f, lifetimeRequest(f), LifetimeRefused, recipereceipt.CodePrerequisiteInvalid)
		})
	}
}

func TestLifetimeReadBoundary(t *testing.T) {
	for _, tc := range []struct {
		name string
		code recipereceipt.Code
		edit func(*fixture)
	}{
		{"pending", CodeRecoveryRequired, func(f *fixture) { f.write(".tpatch/local/identity-receipts/demo/recipe-txn/journal.json", "{}") }},
		{"unsafe-slot", recipereceipt.CodeWorkspaceUnsafe, func(f *fixture) {
			p := f.path(featureRel(slotRel(slotKinds[0])))
			if err := os.Rename(p, p+".saved"); err != nil {
				t.Fatal(err)
			}
			if err := os.Symlink(p+".saved", p); err != nil {
				t.Fatal(err)
			}
		}},
		{"receipt-limit", recipereceipt.CodeLimitExceeded, func(f *fixture) {
			f.write(featureRel(slotRel(slotKinds[0])), strings.Repeat(" ", capReceipt+1))
		}},
		{"committed-executable", recipereceipt.CodeBindingMalformed, func(f *fixture) {
			p := featureRel(slotRel(slotKinds[0]))
			f.git("add", p)
			f.git("update-index", "--chmod=+x", p)
			f.git("commit", "-qm", "executable slot")
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f, base, _ := newAdoptFixture(t)
			installLifetime(f, slotKinds[0], base)
			tc.edit(f)
			lifetimeCheck(t, f, lifetimeRequest(f), LifetimeRefused, tc.code)
			req := lifetimeRequest(f)
			req.Forward = false
			lifetimeCheck(t, f, req, LifetimeNotUsed, "")
			req.Forward, req.Recipe = true, []byte(recipeJSON(slug, writeOp("a.txt", "legacy", "")))
			lifetimeCheck(t, f, req, LifetimeNotUsed, "")
		})
	}
	withUnsupportedHost(t, func() {
		s := SelectLifetime(LifetimeRequest{Root: "/must-not-be-opened", Slug: slug, Forward: true,
			Recipe: []byte(recipeJSON(slug, writeOp("a.txt", "bye\n", gateOf("hi\n"))))})
		defer s.Close()
		out, a, err := s.Recheck()
		ref, ok := recipereceipt.AsRefusal(err)
		if out != LifetimeRefused || a != nil || !ok || ref.Code != recipereceipt.CodeWorkspaceUnsafe || !strings.Contains(ref.Detail, "host") {
			t.Fatalf("host gate: %s %+v %v", out, a, err)
		}
	})
}

func TestLifetimeHeldSelectionDrift(t *testing.T) {
	for _, change := range []string{"slot", "head", "pending", "closed"} {
		t.Run(change, func(t *testing.T) {
			f, base, _ := newAdoptFixture(t)
			installLifetime(f, slotKinds[0], base)
			s := SelectLifetime(lifetimeRequest(f))
			defer s.Close()
			if out, _, err := s.Recheck(); out != LifetimeSelected || err != nil {
				t.Fatalf("control: %s %v", out, err)
			}
			switch change {
			case "slot":
				f.remove(featureRel(slotRel(slotKinds[0])))
			case "head":
				f.write("later.txt", "later")
				f.commit("later")
			case "pending":
				f.write(".tpatch/local/identity-receipts/demo/recipe-txn/journal.json", "{}")
			case "closed":
				s.Close()
			}
			if out, a, err := s.Recheck(); out != LifetimeRefused || a != nil || err == nil {
				t.Fatalf("drift kept authority: %s %+v %v", out, a, err)
			}
		})
	}
}
