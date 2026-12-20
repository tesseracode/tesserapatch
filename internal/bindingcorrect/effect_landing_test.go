//go:build (darwin && !ios) || (linux && !android)

package bindingcorrect

import (
	"strings"
	"testing"

	rr "github.com/tesseracode/tesserapatch/internal/recipereceipt"
	"github.com/tesseracode/tesserapatch/internal/store"
)

func effectTuple(g *store.PatchGeneration) inventoryGeneration {
	return inventoryGeneration{ID: g.GenerationID, Number: g.Generation, BaseCommit: g.BaseCommit, PatchSHA256: g.PatchSHA256, RecipeSHA256: g.RecipeSHA256}
}

func effectRead(f *fixture, pin string, want inventoryGeneration, exhaust bool) effectParticipant {
	f.t.Helper()
	repo, err := rr.OpenRepo(f.root)
	if err != nil {
		f.t.Fatal(err)
	}
	b := rr.NewBudget()
	c, err := repo.NewCommittedReader(pin, b)
	if err != nil {
		f.t.Fatal(err)
	}
	if exhaust {
		if err := b.Charge(rr.MaxTotalProofBytes - b.Used()); err != nil {
			f.t.Fatal(err)
		}
	}
	scan := effectScan{reader: c}
	return scan.replayEffectParticipant("next", want)
}

func TestEffectLandingNativeBlock(t *testing.T) {
	f := newFixture(t, "sha1")
	land := f.land(spec{slug: "next", recipe: true})
	want := effectTuple(f.latest("next"))
	msg := land.trailers.message("next")
	equals := strings.Replace(msg, "Tpatch-Feature: next", "Tpatch-Feature=next", 1)
	folded := strings.Replace(msg, "Tpatch-Feature: next", "Tpatch-Feature:\n next", 1)
	tree := f.git("rev-parse", land.commit+"^{tree}")
	for _, tc := range []struct {
		name, message, parent string
		valid                 bool
	}{
		{"conflict", "Tpatch-Feature: other\n\n" + msg, land.base, false},
		{"prose", msg + "not a trailer\n", land.base, false},
		{"competitor", msg + "not a trailer\n", land.commit, false},
		{"folded", folded, land.commit, false},
		{"folded-prose", folded + "\nnotes\n", land.commit, false},
		{"equals-credit", equals + "\nCo-authored-by: Example <author@example.org>\n", land.commit, false},
		{"equals-prose", equals + "\nnotes\n", land.commit, false},
		{"two-blocks", equals + "\n" + msg, land.base, false},
		{"different-slug", strings.Replace(equals, "=next", "=next-item", 1) + "\nnotes\n", land.commit, true},
		{"example", "example\n\nTpatch-Feature=next\n\nnotes\n", land.commit, true},
		{"native", msg + "Co-authored-by: Copilot <223556219+Copilot@users.noreply.github.com>\n", land.base, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			pin := f.git("commit-tree", tree, "-p", tc.parent, "-m", tc.message)
			r := effectRead(f, pin, want, false)
			if (r.Historical != nil) != tc.valid || !tc.valid && !strings.Contains(strings.Join(r.Unknown, " "), "malformed native landing") {
				t.Fatalf("native block: %+v", r)
			}
		})
	}
}

func TestEffectLandingUpper(t *testing.T) {
	f := newFixture(t, "sha256")
	land := f.land(spec{slug: "next", recipe: true})
	g := f.latest("next")
	for _, tc := range []struct{ name, oid string }{
		{"tree", f.git("rev-parse", land.base+"^{tree}")},
		{"missing", strings.Repeat("e", 64)},
		{"commit", land.base},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g.Upper = store.GenerationUpper{Kind: "commit", Commit: tc.oid}
			g.GenerationID = store.ComputeGenerationID("next", g.Generation, g.PatchSHA256, g.RecipeSHA256, g.BaseCommit, g.Upper, g.Capture)
			f.saveManifest("next")
			f.git("add", featureRel("next", relManifest))
			pin := f.git("commit-tree", f.git("write-tree"), "-p", land.base, "-m", land.trailers.message("next"))
			r := effectRead(f, pin, effectTuple(g), false)
			findings := r.Contradicted
			if tc.name == "missing" {
				findings = r.Unknown
			}
			if (r.Historical != nil) != (tc.name == "commit") || r.Historical == nil && !strings.Contains(strings.Join(findings, " "), "upper.commit") {
				t.Fatalf("upper: %+v", r)
			}
		})
	}
}

func TestEffectLandingCreation(t *testing.T) {
	f := newFixture(t, "sha256")
	land := f.land(spec{slug: "next", recipe: true})
	r := effectRead(f, land.commit, effectTuple(f.latest("next")), false)
	l := r.Historical
	if l == nil || len(l.Product) != 1 || l.Product[0].Before != (rr.EffectState{}) ||
		l.Product[0].After.OID != f.git("rev-parse", land.commit+":"+land.src) {
		t.Fatalf("creation: %+v %+v", r, l)
	}
}

func TestEffectLandingHistorical(t *testing.T) {
	f := newFixture(t, "sha1")
	f.land(spec{slug: "old", recipe: true})
	f.land(spec{slug: "other", recipe: true})
	f.land(spec{slug: "next", recipe: true})
	deps := []store.Dependency{{Slug: "old", Kind: "supersedes"}, {Slug: "other", Kind: "hard"}}
	land := f.land(spec{slug: "next", recipe: true, deps: deps})
	want := effectTuple(f.latest("next"))
	f.setStatus("next", store.StateApplied, nil)
	f.latest("next").Dependencies = []store.GenerationDependency{}
	f.saveManifest("next")
	f.write(featureRel("next", relRecipe), "later")
	pin := f.commit("candidate metadata drift")
	f.commit(land.trailers.message("next"))
	before := treeState(t, f.dir)
	r := effectRead(f, pin, want, false)
	assertSameTree(t, before, treeState(t, f.dir))
	l := r.Historical
	if l == nil || l.Step.Commit != land.commit || l.Step.Parent != land.base || len(l.Later) != 1 || l.Later[0].Commit != pin ||
		len(l.Product) != 1 || l.Product[0].Before.OID == "" || l.Product[0].After.Mode != "100644" ||
		len(l.Declarations) != 2 || len(l.Generation.Recorded) != 2 || l.Generation.Number != 2 || l.Generation.ObservedRecipe != want.RecipeSHA256 {
		t.Fatalf("historical record: %+v %+v", r, l)
	}
}

func TestEffectLandingCompanions(t *testing.T) {
	for _, marker := range []string{"recipe-provenance.json", "recipe-stale.json", ""} {
		t.Run("optional-"+marker, func(t *testing.T) {
			f := newFixture(t, "sha1")
			f.land(spec{slug: "next", recipe: true})
			want := effectTuple(f.latest("next"))
			files := []string{"analysis.md"}
			if marker != "" {
				files = append(files, "exploration.md", "spec.md", "record.md",
					"artifacts/apply-packet.md", "artifacts/apply-session.json",
					"artifacts/manual-validation.md", "artifacts/post-apply-diff.txt",
					"artifacts/recipe-coverage.json", "artifacts/recipe-capture-event.json",
					"artifacts/"+marker)
				f.write(featureRel("next", "patches/001-apply.patch"), f.read(featureRel("next", relPatch)))
			}
			for _, path := range files {
				f.write(featureRel("next", path), "not proof")
			}
			f.git("add", "-A")
			f.git("commit", "--amend", "--no-edit", "-q")
			r := effectRead(f, f.head(), want, false)
			if r.Historical == nil || len(r.Historical.Product) != 1 ||
				len(r.Historical.Step.Changes) < len(files)+1 {
				t.Fatalf("optional companions: %+v", r)
			}
		})
	}
}

func TestEffectManifestBudget(t *testing.T) {
	f := newFixture(t, "sha1")
	pin := f.land(spec{slug: "alpha", recipe: true}).commit
	b := rr.NewBudget()
	c := lineageReader(f, pin, b)
	if err := b.Charge(rr.MaxTotalProofBytes - b.Used()); err != nil {
		t.Fatal(err)
	}
	inv := pinnedInventory{Unknown: []string{"prior"}}
	_, ok := inv.effectManifest(c, "alpha", "landing")
	want := "landing at " + pin + ": " + featureRel("alpha", relManifest) + ": " + string(rr.CodeLimitExceeded)
	if ok || len(inv.Unknown) != 2 || inv.Unknown[0] != "prior" || !strings.HasPrefix(inv.Unknown[1], want) || len(inv.Contradicted) != 0 {
		t.Fatalf("budget refusal: %+v", inv)
	}
}

func TestEffectManifestProvenance(t *testing.T) {
	for _, role := range []string{"candidate", "landing", "prerequisite", "later writer"} {
		t.Run(role, func(t *testing.T) {
			f := newFixture(t, "sha1")
			a := f.land(spec{slug: "alpha", recipe: true})
			slug := "alpha"
			switch role {
			case "prerequisite":
				f.land(spec{slug: "next", recipe: true, deps: hard("alpha")})
			case "later writer":
				slug = "beta"
				sharedLanding(f, slug, hard("alpha"), a.src)
			}
			path := featureRel(slug, relManifest)
			f.remove(path)
			f.git("add", "--", path)
			f.git("commit", "--amend", "--no-edit", "-q")
			view := f.head()
			pin := view
			if role != "candidate" {
				f.saveManifest(slug)
				pin = f.commit("restore manifest after landing")
			}
			var unknown []string
			switch role {
			case "candidate":
				r := exchangeReport(t, f, exchangeRequest(pin))
				unknown = r.Unknown
				if len(r.Checks) != 0 {
					t.Fatal("planned checks without a candidate manifest")
				}
			case "later writer":
				r := proveEffectLineage(lineageReader(f, pin, rr.NewBudget()), witnessRoot(f, "alpha"))
				unknown = r.Unknown
			default:
				owner := "alpha"
				if role == "prerequisite" {
					owner = "next"
				}
				scan := effectScan{reader: lineageReader(f, pin, rr.NewBudget())}
				r := scan.replayEffectParticipant(owner, effectTuple(f.latest(owner)))
				unknown = r.Unknown
				if r.Historical != nil {
					t.Fatal("accepted a later manifest as historical proof")
				}
			}
			if !strings.Contains(strings.Join(unknown, " "), role+" at "+view+": "+path+": expected blob, found absent") {
				t.Fatalf("wrong lookup provenance at pin %s: %v", pin, unknown)
			}
		})
	}
}

func TestEffectLandingCommitLimit(t *testing.T) {
	f := newFixture(t, "sha1")
	a := f.land(spec{slug: "alpha", recipe: true})
	repo, err := rr.OpenRepo(f.root)
	if err != nil {
		t.Fatal(err)
	}
	b := rr.NewBudget()
	c, err := repo.NewCommittedReader(a.commit, b)
	if err != nil {
		t.Fatal(err)
	}
	// Leave exactly enough for the initial walk, not the separate commit read.
	before := b.Used()
	if _, err := c.EffectHistory(a.commit); err != nil {
		t.Fatal(err)
	}
	walk := b.Used() - before
	if err := b.Charge(rr.MaxTotalProofBytes - b.Used() - walk); err != nil {
		t.Fatal(err)
	}
	_, _, _, err = c.EffectLanding(a.commit, a.base)
	if rr.CodeOf(err) != rr.CodeLimitExceeded || !strings.HasPrefix(err.Error(), "landing commit: ") ||
		b.Used() != rr.MaxTotalProofBytes {
		t.Fatalf("expected typed commit limit after walk: %v, used=%d", err, b.Used())
	}
}

func TestEffectLandingHistoryLimitContext(t *testing.T) {
	f := newFixture(t, "sha1")
	f.land(spec{slug: "alpha", recipe: true, content: strings.Repeat("x", 1<<20) + "\n"})
	want := effectTuple(f.latest("alpha"))
	repo, err := rr.OpenRepo(f.root)
	if err != nil {
		t.Fatal(err)
	}
	for _, phase := range []string{"landing transition", "post-landing history"} {
		if phase == "post-landing history" {
			f.write("unrelated.txt", strings.Repeat("y", 1<<20))
			f.commit("unrelated change")
		}
		b := rr.NewBudget()
		c, err := repo.NewCommittedReader(f.head(), b)
		if err != nil {
			t.Fatal(err)
		}
		if err := b.Charge(rr.MaxTotalProofBytes - b.Used() - (512 << 10)); err != nil {
			t.Fatal(err)
		}
		scan := effectScan{reader: c}
		r := scan.replayEffectParticipant("alpha", want)
		if r.Historical != nil || len(r.Contradicted) != 0 || len(r.Unknown) != 1 ||
			!strings.Contains(r.Unknown[0], phase+": "+string(rr.CodeLimitExceeded)) ||
			!strings.Contains(r.Unknown[0], "proof/capture bytes would reach") {
			t.Errorf("%s: unknown=%v contradicted=%v", phase, r.Unknown, r.Contradicted)
		}
	}
}

func TestEffectLandingSnapshotBudget(t *testing.T) {
	f := newFixture(t, "sha1")
	f.land(spec{slug: "next", recipe: true, content: strings.Repeat("x", 1<<20) + "\n"})
	f.write(featureRel("next", "patches/001-record.patch"), f.read(featureRel("next", relPatch)))
	f.git("add", "-A")
	f.git("commit", "--amend", "--no-edit", "-q")
	repo, err := rr.OpenRepo(f.root)
	if err != nil {
		t.Fatal(err)
	}
	b := rr.NewBudget()
	c, err := repo.NewCommittedReader(f.head(), b)
	if err != nil {
		t.Fatal(err)
	}
	// Measure history traversal separately, then leave enough for the
	// small metadata reads but not the canonical patch.
	pin := f.head()
	want := effectTuple(f.latest("next"))
	if _, err := c.EffectTrailers(); err != nil {
		t.Fatal(err)
	}
	if _, _, _, err := c.EffectLanding(pin, want.BaseCommit); err != nil {
		t.Fatal(err)
	}
	used := b.Used()
	b = rr.NewBudget()
	c, err = repo.NewCommittedReader(pin, b)
	if err != nil {
		t.Fatal(err)
	}
	if err := b.Charge(rr.MaxTotalProofBytes - used - (512 << 10)); err != nil {
		t.Fatal(err)
	}
	scan := effectScan{reader: c}
	r := scan.replayEffectParticipant("next", want)
	if r.Historical != nil || len(r.Contradicted) != 0 ||
		!strings.Contains(strings.Join(r.Unknown, " "), relPatch+": "+string(rr.CodeLimitExceeded)) {
		t.Fatalf("expected unavailable patch only, not contradiction: %+v", r)
	}
}

func TestEffectLandingRefusals(t *testing.T) {
	for _, tc := range []struct {
		name, reason string
		unknown      bool
	}{
		{"forged", "stale parent tuple", false}, {"missing", "missing or inconsistent row", false},
		{"extra", "product paths", false}, {"metadata", "unexpected excluded path", false},
		{"foreign", "unexpected excluded path", false}, {"snapshot", "unexpected excluded path", false},
		{"executable", "unexpected metadata mode", false}, {"no-manifest", "expected blob", true},
		{"duplicate", "duplicate native landing", false}, {"recipe", "recipe postimage", false},
		{"patch", "patch identity", false}, {"mode", "patch identity", false},
		{"later", "expected blob", true}, {"budget", string(rr.CodeLimitExceeded), true},
		{"attribution", "malformed native landing", true}, {"generation", "fixed tuple", false},
		{"mixed", "SHA-256 mismatch", false},
		{"deleted", "unexpected metadata mode", false},
		{"modified", "unexpected excluded path", false},
		{"000", "unexpected excluded path", false},
		{"0001", "unexpected excluded path", false},
		{"snapshot-mode", "unexpected metadata mode", false},
		{"no-patch", "expected blob", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newFixture(t, "sha1")
			f.land(spec{slug: "old", recipe: true})
			snapshot := featureRel("next", "patches/001-record.patch")
			record := featureRel("next", "record.md")
			if tc.name == "deleted" || tc.name == "modified" {
				f.write(record, "notes")
				f.write(snapshot, "prior")
				f.commit("prior companions")
			}
			s := spec{slug: "next", recipe: true, deps: []store.Dependency{{Slug: "old", Kind: "supersedes"}}}
			switch tc.name {
			case "forged":
				s.rows = []store.GenerationDependency{{Slug: "old", Kind: "supersedes", ParentGeneration: 1, ParentPatchSHA256: shaHex("fake"), ParentRecipeSHA256: f.latest("old").RecipeSHA256}}
			case "missing":
				s.rows = []store.GenerationDependency{}
			case "recipe":
				s.recipeRaw = recipeJSON("next", writeOp(srcPath("next"), "wrong\n", ""))
			case "patch":
				s.landedContent = "wrong\n"
			case "attribution":
				s.trailers = func(lt *landingTrailers) {
					lt.extra = "\nCo-authored-by: Copilot <223556219+Copilot@users.noreply.github.com>\n"
				}
			}
			land := f.land(s)
			want := effectTuple(f.latest("next"))
			switch tc.name {
			case "deleted":
				f.remove(record)
			case "000", "0001":
				f.write(featureRel("next", "patches/"+tc.name+"-record.patch"), f.read(featureRel("next", relPatch)))
			case "modified", "snapshot-mode", "no-patch":
				f.write(snapshot, f.read(featureRel("next", relPatch)))
				if tc.name == "no-patch" {
					f.remove(featureRel("next", relPatch))
				}
			case "extra":
				f.write("unrelated", "extra")
			case "metadata":
				f.write(featureRel("next", "notes.txt"), "extra")
			case "foreign":
				f.write(featureRel("old", "record.md"), "foreign")
			case "snapshot":
				f.write(featureRel("next", "patches/002-record.patch"), "not the patch")
			case "no-manifest":
				f.remove(featureRel("next", relManifest))
				f.write(featureRel("next", "artifacts/recipe-coverage.json"), "{}")
			case "executable":
				path := featureRel("next", "record.md")
				f.write(path, "notes")
				f.git("add", "--chmod=+x", path)
			case "duplicate":
				f.commit(land.trailers.message("next"))
			case "mode":
				f.git("update-index", "--chmod=+x", land.src)
			case "mixed":
				f.write(featureRel("next", relPatch), "bad")
				f.remove(featureRel("next", relRecipe))
			case "later":
				f.remove(featureRel("next", relRecipe))
			case "generation":
				want.Number++
			}
			switch tc.name {
			case "extra", "metadata", "mode", "later", "mixed", "foreign", "snapshot", "no-manifest", "executable",
				"deleted", "modified", "000", "0001", "snapshot-mode", "no-patch":
				if tc.name != "mode" && tc.name != "executable" {
					f.git("add", "-A")
				}
				if tc.name == "snapshot-mode" {
					f.git("update-index", "--chmod=+x", snapshot)
				}
				f.git("commit", "--amend", "--no-edit", "-q")
				if tc.name == "later" {
					f.write(featureRel("next", relRecipe), land.recipe)
					f.commit("backfill")
				}
			}
			r := effectRead(f, f.head(), want, tc.name == "budget")
			if tc.name == "no-patch" && len(r.Contradicted) != 0 {
				t.Fatalf("missing patch is not a mismatch: %+v", r)
			}
			findings := r.Contradicted
			if tc.unknown {
				findings = r.Unknown
			}
			if r.Historical != nil || !strings.Contains(strings.Join(findings, " "), tc.reason) || tc.name == "mixed" && len(r.Unknown) == 0 {
				t.Fatalf("expected %q: %+v", tc.reason, r)
			}
		})
	}
}
