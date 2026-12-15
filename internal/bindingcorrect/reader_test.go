//go:build (darwin && !ios) || (linux && !android)

package bindingcorrect

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tesseracode/tesserapatch/internal/receiptpub"
	"github.com/tesseracode/tesserapatch/internal/recipereceipt"
	"github.com/tesseracode/tesserapatch/internal/store"
)

// published previews and accepts slug's correction.
func published(t *testing.T, f *fixture, slug string) Report {
	t.Helper()
	preview := f.run(slug)
	wantEligible(t, preview, slug)
	rep := Run(Options{Path: f.root, Slug: slug, ArgCount: 1, AcceptPlan: preview.PlanID})
	if rep.Exit != 0 || rep.Result != ResultAccepted {
		t.Fatalf("publish %s: %s exit %d %+v", slug, rep.Result, rep.Exit, rep.Blockers)
	}
	return rep
}

// readAll runs the binding-only reader under the zero-write check.
func readAll(t *testing.T, f *fixture, dependents bool, slugs ...string) Readout {
	t.Helper()
	before := treeState(t, f.dir)
	out := ReadCorrections(ReadOptions{Path: f.root, Features: slugs, Dependents: dependents})
	assertSameTree(t, before, treeState(t, f.dir))
	return out
}

func readOne(t *testing.T, f *fixture, slug string) FeatureCorrections {
	t.Helper()
	out := readAll(t, f, false, slug)
	fc := out.Find(slug)
	if fc == nil || len(out.Features) != 1 {
		t.Fatalf("readout %+v", out)
	}
	return *fc
}

func wantRead(t *testing.T, fc FeatureCorrections, status, binding string) {
	t.Helper()
	got, gotBinding := fc.Status, ""
	if fc.Active != nil {
		gotBinding = fc.Active.Binding
	}
	if got != status || gotBinding != binding {
		var b bytes.Buffer
		Readout{Features: []FeatureCorrections{fc}}.WriteText(&b, "")
		t.Fatalf("want %s binding %q, got %s binding %q\n%s", status, binding, got, gotBinding, b.String())
	}
}

// rewriteReceipt re-encodes slug's generation gen receipt after edit and
// installs it in place at FinalMode.
func rewriteReceipt(t *testing.T, f *fixture, slug string, gen uint64, edit func(*recipereceipt.Correction)) string {
	t.Helper()
	rel := slotRel(slug, int(gen))
	c, _, err := recipereceipt.DecodeCorrectionAt(slug, gen, []byte(f.read(rel)))
	if err != nil {
		t.Fatal(err)
	}
	edit(&c)
	if c.InputsSHA256, err = recipereceipt.CorrectionInputsDigest(c); err != nil {
		t.Fatal(err)
	}
	id, image, err := c.Encode()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(f.path(rel), image, 0o644); err != nil {
		t.Fatal(err)
	}
	return id
}

func TestReaderProofNotRechecked(t *testing.T) {
	for _, format := range []string{"sha1", "sha256"} {
		t.Run(format, func(t *testing.T) {
			f, l, old := caseA(t, format)
			f.land(spec{slug: "other"})
			if out := readAll(t, f, false, demo, "other"); !out.Empty() {
				t.Fatalf("no slot, readout %+v", out)
			}
			rep := published(t, f, demo)
			out := readAll(t, f, true, "other", demo, demo, "Not Canonical")
			if len(out.Features) != 1 || out.Find("other") != nil {
				t.Fatalf("readout %+v", out)
			}
			fc := *out.Find(demo)
			wantRead(t, fc, ReadProofNotRechecked, "")
			p := fc.Active
			if p.ReceiptID != rep.ReceiptID || p.Generation != 1 || p.Role != RoleActive || p.Path != slotRel(demo, 1) {
				t.Fatalf("projection %+v", p)
			}
			if fc.Manifest == nil || fc.Manifest.Result != ManifestLoaded || fc.Manifest.Generation != 1 {
				t.Fatalf("manifest %+v", fc.Manifest)
			}
			if p.Original == nil || p.Original.RecipeSHA256 != old || p.Prospective == nil || p.Prospective.Recipe.SHA256 != l.recipeSHA {
				t.Fatalf("original %+v prospective %+v", p.Original, p.Prospective)
			}
			if p.Recorded == nil || p.Recorded.Landing.Commit != l.commit || p.Recorded.Landing.Parent != l.base || len(p.Recorded.ProofScope) == 0 {
				t.Fatalf("recorded %+v", p.Recorded)
			}
			if fc.Dependents == nil || fc.Dependents.State != DependentsComplete {
				t.Fatalf("dependents %+v", fc.Dependents)
			}
			js, err := json.Marshal(fc)
			if err != nil {
				t.Fatal(err)
			}
			for _, key := range []string{`"status":"proof-not-rechecked"`, `"receipt_id":"` + rep.ReceiptID + `"`, `"proof_scope":[`, `"role":"active"`} {
				if !bytes.Contains(js, []byte(key)) {
					t.Fatalf("json lacks %s:\n%s", key, js)
				}
			}
			var text bytes.Buffer
			out.WriteText(&text, "  ")
			for _, want := range []string{"demo: proof-not-rechecked (generation 1)", "receipt " + rep.ReceiptID, "not rechecked; proof scope:"} {
				if !strings.Contains(text.String(), want) {
					t.Fatalf("text lacks %q:\n%s", want, text.String())
				}
			}
			if strings.Contains(text.String()+string(js), strings.TrimSpace(l.content)) {
				t.Fatal("the readout carries a file body")
			}
		})
	}
}

func TestReaderGate(t *testing.T) {
	f, _, _ := caseA(t, "sha1")
	dir := featureRel(demo, "artifacts/identity-receipts/same-byte-binding-correction")
	f.mkdir(dir)
	if out := readAll(t, f, false, demo); !out.Empty() {
		t.Fatalf("an empty slot directory is no correction: %+v", out)
	}
	f.remove(dir)
	f.write(dir, "not a directory\n")
	out := readAll(t, f, false, demo)
	if fc := out.Find(demo); fc == nil || fc.Status != ReadUnavailable {
		t.Fatalf("a non-directory slot is diagnosed: %+v", out)
	}
	f.remove(dir)
	f.write(dir+"/notes.txt", "stray\n")
	fc := readOne(t, f, demo)
	if fc.Status != ReadAuditOnly || len(fc.AuditOnly) != 1 || fc.AuditOnly[0].Status != ReadInvalid ||
		fc.AuditOnly[0].Code != string(recipereceipt.CodeBindingMalformed) {
		t.Fatalf("stray name %+v", fc)
	}
}

func TestReaderStaleBindings(t *testing.T) {
	cases := []struct {
		name    string
		mutate  func(t *testing.T, f *fixture, l landed)
		status  string
		binding string
	}{
		{"recipe", func(t *testing.T, f *fixture, l landed) {
			f.write(featureRel(demo, relRecipe), l.recipe+" ")
		}, ReadStale, "recipe"},
		{"patch", func(t *testing.T, f *fixture, l landed) {
			f.write(featureRel(demo, relPatch), f.read(featureRel(demo, relPatch))+"\n")
		}, ReadStale, "patch"},
		{"manifest mode", func(t *testing.T, f *fixture, l landed) {
			if err := os.Chmod(f.path(featureRel(demo, relManifest)), 0o600); err != nil {
				t.Fatal(err)
			}
		}, ReadStale, "manifest"},
		{"source field", func(t *testing.T, f *fixture, l landed) {
			var st store.FeatureStatus
			if err := json.Unmarshal([]byte(f.read(featureRel(demo, relStatus))), &st); err != nil {
				t.Fatal(err)
			}
			st.Apply.BaseCommit = l.commit
			b, _ := json.MarshalIndent(st, "", "  ")
			f.write(featureRel(demo, relStatus), string(b)+"\n")
		}, ReadStale, "status.apply.base_commit"},
		{"status removed", func(t *testing.T, f *fixture, l landed) {
			f.remove(featureRel(demo, relStatus))
		}, ReadStale, relStatus},
		{"depends_on added", func(t *testing.T, f *fixture, l landed) {
			f.land(spec{slug: "parent"})
			f.setStatus(demo, store.StateApplied, hard("parent"))
		}, ReadStale, "depends_on"},
		{"base unreachable", func(t *testing.T, f *fixture, l landed) {
			orphan := f.git("commit-tree", "HEAD^{tree}", "-m", "orphan")
			f.git("update-ref", "HEAD", orphan)
		}, ReadUnavailable, "base_commit"},
		{"landing unreachable", func(t *testing.T, f *fixture, l landed) {
			f.git("update-ref", "HEAD", l.base)
		}, ReadUnavailable, "landing"},
		{"generation appended", func(t *testing.T, f *fixture, l landed) {
			f.land(spec{slug: demo, content: "next\n"})
		}, ReadAuditOnly, ""},
		{"manifest bytes", func(t *testing.T, f *fixture, l landed) {
			f.write(featureRel(demo, relManifest), f.read(featureRel(demo, relManifest))+"\n")
		}, ReadAuditOnly, ""},
		{"manifest removed", func(t *testing.T, f *fixture, l landed) {
			f.remove(featureRel(demo, relManifest))
		}, ReadAuditOnly, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			f, l, _ := caseA(t, "sha1")
			published(t, f, demo)
			final := f.read(slotRel(demo, 1))
			tc.mutate(t, f, l)
			fc := readOne(t, f, demo)
			wantRead(t, fc, tc.status, tc.binding)
			if tc.status == ReadAuditOnly {
				if fc.Active != nil || len(fc.AuditOnly) != 1 || fc.AuditOnly[0].Role != RoleAuditOnly || fc.AuditOnly[0].ReceiptID == "" {
					t.Fatalf("audit-only %+v", fc)
				}
			}
			if f.read(slotRel(demo, 1)) != final {
				t.Fatal("the reader changed the final")
			}
		})
	}
}

func TestReaderStatementStale(t *testing.T) {
	f := newFixture(t, "sha1")
	f.land(spec{slug: "alpha", prior: 2})
	f.land(spec{slug: "beta", prior: 4})
	f.land(spec{slug: "subj", deps: hard("alpha"), recipe: true})
	f.setStatus("subj", store.StateApplied, hard("beta"))
	stmt := featureRel("subj", relStatements+"/beta.md")
	f.write(stmt, "beta provides everything alpha provided\n")
	published(t, f, "subj")
	wantRead(t, readOne(t, f, "subj"), ReadProofNotRechecked, "")
	f.write(stmt, "beta provides less\n")
	wantRead(t, readOne(t, f, "subj"), ReadStale, "statement:beta")
	f.remove(stmt)
	wantRead(t, readOne(t, f, "subj"), ReadStale, "statement:beta")
}

func TestReaderParentBindings(t *testing.T) {
	setup := func(t *testing.T) *fixture {
		f := newFixture(t, "sha1")
		f.land(spec{slug: "parent", recipe: true})
		old := shaHex("an older child recipe")
		f.land(spec{slug: "child", deps: hard("parent"), recipe: true, recordedRecipe: &old})
		published(t, f, "child")
		wantRead(t, readOne(t, f, "child"), ReadProofNotRechecked, "")
		return f
	}
	t.Run("parent recipe", func(t *testing.T) {
		f := setup(t)
		f.write(featureRel("parent", relRecipe), f.read(featureRel("parent", relRecipe))+" ")
		fc := readOne(t, f, "child")
		wantRead(t, fc, ReadStale, "parent:parent")
		if !strings.Contains(fc.Active.Detail, "recipe") {
			t.Fatalf("detail %q", fc.Active.Detail)
		}
	})
	t.Run("parent removed", func(t *testing.T) {
		f := setup(t)
		f.remove(featureRel("parent", ""))
		wantRead(t, readOne(t, f, "child"), ReadStale, "parent:parent")
	})
	t.Run("parent generation", func(t *testing.T) {
		f := setup(t)
		f.land(spec{slug: "parent", content: "again\n"})
		wantRead(t, readOne(t, f, "child"), ReadStale, "parent:parent")
	})
	t.Run("dependent edge only", func(t *testing.T) {
		f := setup(t)
		f.land(spec{slug: "grandchild", deps: hard("child")})
		fc := readAll(t, f, true, "child").Find("child")
		wantRead(t, *fc, ReadProofNotRechecked, "")
		if len(fc.Dependents.Entries) != 1 || fc.Dependents.Entries[0].Slug != "grandchild" {
			t.Fatalf("dependents %+v", fc.Dependents)
		}
	})
}

// citedParent publishes a parent correction and a child correction
// whose parent row cites it. C2b never cites a parent receipt, so the
// child's receipt is re-encoded with the citation and the parent's
// unchanged current bindings.
func citedParent(t *testing.T) (*fixture, string) {
	f := newFixture(t, "sha1")
	drifted(f, "parent")
	old := shaHex("an older child recipe")
	f.land(spec{slug: "child", deps: hard("parent"), recipe: true, recordedRecipe: &old})
	manRel := featureRel("parent", relManifest)
	drift := f.read(manRel)
	g := f.latest("parent")
	g.RecipeSHA256 = shaHex(f.read(featureRel("parent", relRecipe)))
	g.GenerationID = store.ComputeGenerationID("parent", g.Generation, g.PatchSHA256, g.RecipeSHA256, g.BaseCommit, g.Upper, g.Capture)
	f.saveManifest("parent")
	published(t, f, "child")
	f.write(manRel, drift)
	parent := published(t, f, "parent")
	subj, err := recipereceipt.ReadSubject([]byte(drift))
	if err != nil {
		t.Fatal(err)
	}
	var m store.PatchGenerationsManifest
	if err := json.Unmarshal([]byte(drift), &m); err != nil {
		t.Fatal(err)
	}
	rewriteReceipt(t, f, "child", 1, func(c *recipereceipt.Correction) {
		p := &c.Parents[0]
		d := recipereceipt.DigestOf([]byte(drift))
		p.Manifest = recipereceipt.Identity{Present: true, SHA256: d.SHA256, Length: d.Length, Mode: 0o644}
		p.Entry, p.GenerationID, p.Receipt = subj.EntryRaw, m.Generations[0].GenerationID, parent.ReceiptID
	})
	return f, parent.ReceiptID
}

func TestReaderCitedParentReceipt(t *testing.T) {
	t.Run("transitive pass", func(t *testing.T) {
		f, id := citedParent(t)
		out := readAll(t, f, false, "child", "parent")
		fc := out.Find("child")
		wantRead(t, *fc, ReadProofNotRechecked, "")
		pr := fc.Active.ParentReceipts
		if len(pr) != 1 || pr[0].Feature != "parent" || pr[0].ReceiptID != id || pr[0].Status != ReadProofNotRechecked {
			t.Fatalf("parent receipts %+v", pr)
		}
		wantRead(t, *out.Find("parent"), ReadProofNotRechecked, "")
	})
	t.Run("parent receipt stale", func(t *testing.T) {
		f, _ := citedParent(t)
		f.setStatus("parent", store.StateApplied, hard("child-free-edge"))
		fc := readOne(t, f, "child")
		wantRead(t, fc, ReadStale, "parent-receipt:parent")
		if pr := fc.Active.ParentReceipts; len(pr) != 1 || pr[0].Status != ReadStale || pr[0].Binding != "depends_on" {
			t.Fatalf("parent receipts %+v", pr)
		}
	})
	t.Run("parent receipt mode", func(t *testing.T) {
		f, _ := citedParent(t)
		if err := os.Chmod(f.path(slotRel("parent", 1)), 0o600); err != nil {
			t.Fatal(err)
		}
		fc := readOne(t, f, "child")
		wantRead(t, fc, ReadStale, "parent-receipt:parent")
		if pr := fc.Active.ParentReceipts; pr[0].Status != ReadConflict {
			t.Fatalf("parent receipts %+v", pr)
		}
	})
	t.Run("parent receipt removed", func(t *testing.T) {
		f, _ := citedParent(t)
		f.remove(slotRel("parent", 1))
		fc := readOne(t, f, "child")
		wantRead(t, fc, ReadStale, "parent-receipt:parent")
		if pr := fc.Active.ParentReceipts; pr[0].Status != ReadStale || pr[0].Binding != "receipt" {
			t.Fatalf("parent receipts %+v", pr)
		}
	})
	t.Run("cited ID differs", func(t *testing.T) {
		f, _ := citedParent(t)
		rewriteReceipt(t, f, "parent", 1, func(c *recipereceipt.Correction) { c.BlobSetSHA256 = shaHex("other") })
		fc := readOne(t, f, "child")
		wantRead(t, fc, ReadStale, "parent-receipt:parent")
		if pr := fc.Active.ParentReceipts; pr[0].Status != ReadConflict || !strings.Contains(pr[0].Detail, "final-differs") {
			t.Fatalf("parent receipts %+v", pr)
		}
	})
}

func TestReaderSlotFailures(t *testing.T) {
	cases := []struct {
		name   string
		mutate func(t *testing.T, f *fixture, l landed)
		status string
		code   string
		reason string
	}{
		{"mode", func(t *testing.T, f *fixture, l landed) {
			if err := os.Chmod(f.path(slotRel(demo, 1)), 0o600); err != nil {
				t.Fatal(err)
			}
		}, ReadConflict, "conflict", "final-differs"},
		{"extra link", func(t *testing.T, f *fixture, l landed) {
			if err := os.Link(f.path(slotRel(demo, 1)), filepath.Join(f.dir, "alias.json")); err != nil {
				t.Fatal(err)
			}
		}, ReadConflict, "conflict", "unaccounted-links"},
		{"envelope", func(t *testing.T, f *fixture, l landed) {
			f.write(slotRel(demo, 1), "{}\n")
		}, ReadInvalid, "envelope-invalid", ""},
		{"landing topology", func(t *testing.T, f *fixture, l landed) {
			rewriteReceipt(t, f, demo, 1, func(c *recipereceipt.Correction) {
				c.Landing.Parent, c.Baselines.PatchForward = l.commit, l.commit
				if c.Baselines.RecipeGates != "" {
					c.Baselines.RecipeGates = l.commit
				}
			})
		}, ReadInvalid, string(CodeLandingTopology), ""},
		{"landing parent tree", func(t *testing.T, f *fixture, l landed) {
			rewriteReceipt(t, f, demo, 1, func(c *recipereceipt.Correction) { c.LandingParentTree = f.git("rev-parse", "HEAD^{tree}") })
		}, ReadInvalid, string(CodeLandingTopology), ""},
		{"subject field", func(t *testing.T, f *fixture, l landed) {
			rewriteReceipt(t, f, demo, 1, func(c *recipereceipt.Correction) { c.GenerationID = "pg_000000000000" })
		}, ReadInvalid, string(recipereceipt.CodeBindingMalformed), ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			f, l, _ := caseA(t, "sha1")
			published(t, f, demo)
			tc.mutate(t, f, l)
			fc := readOne(t, f, demo)
			if fc.Status != tc.status || fc.Active == nil || fc.Active.Code != tc.code || fc.Active.Reason != tc.reason {
				t.Fatalf("got %+v active %+v", fc, fc.Active)
			}
		})
	}
}

func TestReaderDriftIsUnstable(t *testing.T) {
	for _, target := range []string{"recipe", "final"} {
		t.Run(target, func(t *testing.T) {
			f, l, _ := caseA(t, "sha1")
			published(t, f, demo)
			testHookReaderBeforeRecheck = func() {
				if target == "recipe" {
					f.write(featureRel(demo, relRecipe), l.recipe+" ")
				} else if err := os.Chmod(f.path(slotRel(demo, 1)), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			t.Cleanup(func() { testHookReaderBeforeRecheck = nil })
			out := ReadCorrections(ReadOptions{Path: f.root, Features: []string{demo}})
			fc := out.Find(demo)
			if fc == nil || fc.Status != ReadUnstable || fc.Code != string(CodeStalePlan) || fc.Active != nil {
				t.Fatalf("drift %+v", out)
			}
		})
	}
}

func TestReaderNegativeSlotDrift(t *testing.T) {
	for _, tc := range []struct {
		name  string
		empty bool
		mixed bool
	}{
		{"missing", false, false},
		{"empty", true, false},
		{"missing alongside published", false, true},
		{"empty alongside published", true, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f, _, _ := caseA(t, "sha1")
			published(t, f, demo)
			rel := slotRel(demo, 1)
			image := f.read(rel)
			if tc.empty {
				f.remove(rel)
			} else {
				f.remove(filepath.Dir(rel))
			}
			want := []string{demo}
			if tc.mixed {
				drifted(f, "other")
				published(t, f, "other")
				want = append(want, "other")
			}
			before := treeState(t, f.dir)
			testHookReaderBeforeRecheck = func() {
				assertSameTree(t, before, treeState(t, f.dir))
				f.write(rel, image)
				before = treeState(t, f.dir)
			}
			t.Cleanup(func() { testHookReaderBeforeRecheck = nil })
			out := ReadCorrections(ReadOptions{Path: f.root, Features: append(want, "unchanged")})
			assertSameTree(t, before, treeState(t, f.dir))
			if len(out.Features) != len(want) {
				t.Fatalf("want unstable for %v only, got %+v", want, out)
			}
			for _, slug := range want {
				fc := out.Find(slug)
				if fc == nil || fc.Status != ReadUnstable || fc.Code != string(CodeStalePlan) ||
					fc.Active != nil || len(fc.AuditOnly) != 0 || fc.Manifest != nil {
					t.Fatalf("slot appeared during the read: %+v", out)
				}
			}
		})
	}
}

func TestReaderMalformedFinalBudget(t *testing.T) {
	f := newFixture(t, "sha1")
	// With no other subject files these are the only captured bytes.
	// Alpha leaves one byte, bravo is one over, charlie still fits.
	f.write(slotRel("alpha", 1), "{}\n")
	f.write(slotRel("bravo", 1), "{}")
	f.write(slotRel("charlie", 1), "!")
	var budget *recipereceipt.Budget
	testHookReaderBudget = func(b *recipereceipt.Budget) {
		budget = b
		if err := b.Charge(recipereceipt.MaxTotalProofBytes - b.Used() - 4); err != nil {
			t.Fatal(err)
		}
	}
	t.Cleanup(func() { testHookReaderBudget = nil })
	out := readAll(t, f, false, "charlie", "bravo", "alpha")
	for _, slug := range []string{"alpha", "charlie"} {
		fc := out.Find(slug)
		if fc == nil || len(fc.AuditOnly) != 1 || fc.AuditOnly[0].Status != ReadInvalid || fc.AuditOnly[0].Code != "envelope-invalid" {
			t.Fatalf("%s: %+v", slug, fc)
		}
	}
	fc := out.Find("bravo")
	if fc == nil || fc.Status != ReadUnavailable || fc.Code != string(recipereceipt.CodeLimitExceeded) ||
		len(fc.AuditOnly) != 1 || fc.AuditOnly[0].Status != ReadUnavailable || fc.AuditOnly[0].Code != fc.Code {
		t.Fatalf("over-budget final: %+v", fc)
	}
	if budget.Used() != recipereceipt.MaxTotalProofBytes {
		t.Fatalf("malformed bytes not charged exactly once: used %d", budget.Used())
	}
}

func TestReaderReservesBeforeFinalInspection(t *testing.T) {
	f, _, _ := caseA(t, "sha1")
	published(t, f, demo)
	rel := slotRel(demo, 1)
	size := int64(len(f.read(rel)))
	if err := os.Chmod(f.path(rel), 0o600); err != nil {
		t.Fatal(err)
	}
	before := treeState(t, f.dir)
	b := recipereceipt.NewBudget()
	if err := b.Charge(recipereceipt.MaxTotalProofBytes - size); err != nil {
		t.Fatal(err)
	}
	r := reader{c: &capture{root: f.root, budget: b}}
	if _, _, err := r.validate(demo, rel, ""); receiptpub.ReasonOf(err) != receiptpub.ReasonFinalDiffers {
		t.Fatalf("expected a mode conflict at the exact bound: %v", err)
	}
	if _, _, err := r.validate(demo, rel, ""); recipereceipt.CodeOf(err) != recipereceipt.CodeLimitExceeded ||
		b.Used() != recipereceipt.MaxTotalProofBytes || len(r.slots) != 1 {
		t.Fatalf("over-budget attempt must not read or schedule another inspection: %v, used %d, slots %d", err, b.Used(), len(r.slots))
	}
	assertSameTree(t, before, treeState(t, f.dir))
}

func TestReaderAuditLimitPreservesActiveDiagnosis(t *testing.T) {
	f, _, _ := caseA(t, "sha1")
	published(t, f, demo)
	f.write(slotRel(demo, 2), strings.Repeat("x", receiptpub.MaxFinalBytes+1))
	fc := readOne(t, f, demo)
	if fc.Status != ReadUnavailable || fc.Code != string(recipereceipt.CodeLimitExceeded) ||
		fc.Active == nil || fc.Active.Status != ReadProofNotRechecked ||
		len(fc.AuditOnly) != 1 || fc.AuditOnly[0].Code != fc.Code || fc.AuditOnly[0].Reason != string(receiptpub.ReasonOversize) {
		t.Fatalf("feature %+v active %+v", fc, fc.Active)
	}
	var text bytes.Buffer
	fc.writeText(&text, "")
	if !strings.Contains(text.String(), "demo: unavailable (limit-exceeded)") ||
		!strings.Contains(text.String(), "active status: proof-not-rechecked (generation 1)") {
		t.Fatalf("missing limit or active diagnosis: %s", text.String())
	}
}

func TestReaderBudgetIsPerFeature(t *testing.T) {
	f, _, _ := caseA(t, "sha1")
	published(t, f, demo)
	f.write(featureRel("alpha", relStatus), strings.Repeat(" ", 512<<10)+"{}\n")
	f.write(slotRel("alpha", 1), "garbage\n")
	testHookReaderBudget = func(b *recipereceipt.Budget) {
		if err := b.Charge(recipereceipt.MaxTotalProofBytes - b.Used() - 256<<10); err != nil {
			t.Fatal(err)
		}
	}
	t.Cleanup(func() { testHookReaderBudget = nil })
	out := readAll(t, f, false, "alpha", demo)
	if fc := out.Find("alpha"); fc == nil || fc.Status != ReadUnavailable || fc.Code != string(recipereceipt.CodeLimitExceeded) {
		t.Fatalf("alpha %+v", fc)
	}
	wantRead(t, *out.Find(demo), ReadProofNotRechecked, "")
}

func TestReaderOtherGenerationIsAuditOnly(t *testing.T) {
	f, _, _ := caseA(t, "sha1")
	published(t, f, demo)
	old := shaHex("yet another recipe")
	f.land(spec{slug: demo, recipe: true, content: "second\n", recordedRecipe: &old})
	published(t, f, demo)
	fc := readOne(t, f, demo)
	wantRead(t, fc, ReadProofNotRechecked, "")
	if fc.Active.Generation != 2 || len(fc.AuditOnly) != 1 || fc.AuditOnly[0].Generation != 1 ||
		fc.AuditOnly[0].Status != ReadAuditOnly || !strings.Contains(fc.AuditOnly[0].Detail, "not the selected generation 2") {
		t.Fatalf("projections %+v", fc)
	}
}
