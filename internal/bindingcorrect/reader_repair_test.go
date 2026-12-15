//go:build (darwin && !ios) || (linux && !android)

package bindingcorrect

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/tesseracode/tesserapatch/internal/receiptpub"
	"github.com/tesseracode/tesserapatch/internal/recipereceipt"
	"github.com/tesseracode/tesserapatch/internal/store"
)

func wantReaderDrift(t *testing.T, f *fixture, mutate func(), slugs ...string) {
	t.Helper()
	before := treeState(t, f.dir)
	var changed map[string]entryState
	testHookReaderBeforeRecheck = func() {
		assertSameTree(t, before, treeState(t, f.dir))
		mutate()
		changed = treeState(t, f.dir)
	}
	defer func() { testHookReaderBeforeRecheck = nil }()
	out := ReadCorrections(ReadOptions{Path: f.root, Features: slugs})
	assertSameTree(t, changed, treeState(t, f.dir))
	for _, slug := range slugs {
		fc := out.Find(slug)
		if fc == nil || fc.Status != ReadUnstable || fc.Active != nil || len(fc.AuditOnly) != 0 || fc.Manifest != nil {
			t.Fatalf("expected discarded snapshot for %s; got %+v", slug, fc)
		}
	}
}

func TestReaderRepairWorkspaceLanes(t *testing.T) {
	for _, tc := range []struct {
		name, lane     string
		empty, journal bool
	}{
		{"recipe", recipereceipt.RecipeLaneRoot + "/demo/recipe-txn", true, true},
		{"other recipe", recipereceipt.RecipeLaneRoot + "/other/recipe-txn", false, true},
		{"other correction", LaneDir("other"), true, true},
		{"absent root", LaneDir("other"), false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f, _, _ := caseA(t, "sha1")
			published(t, f, demo)
			f.remove(recipereceipt.RecipeLaneRoot)
			if tc.empty {
				f.mkdir(tc.lane)
			}
			wantRead(t, readOne(t, f, demo), ReadProofNotRechecked, "")
			wantReaderDrift(t, f, func() {
				if tc.journal {
					f.write(tc.lane+"/journal.json", "{}\n")
				} else {
					f.mkdir(tc.lane)
				}
			}, demo)
		})
	}
}

func TestReaderRepairFinalDrift(t *testing.T) {
	for _, change := range []string{"replacement", "mtime", "oversize", "budget"} {
		t.Run(change, func(t *testing.T) {
			rel := slotRel(demo, 1)
			if change == "budget" {
				f := newFixture(t, "sha1")
				f.write(rel, "over budget")
				testHookReaderBudget = func(b *recipereceipt.Budget) {
					if err := b.Charge(recipereceipt.MaxTotalProofBytes - b.Used()); err != nil {
						t.Fatal(err)
					}
				}
				defer func() { testHookReaderBudget = nil }()
				wantReaderDrift(t, f, func() { f.write(rel, "!") }, demo)
				return
			}
			f, _, _ := caseA(t, "sha1")
			published(t, f, demo)
			raw := f.read(rel)
			if change == "oversize" {
				if err := os.Truncate(f.path(rel), receiptpub.MaxFinalBytes+1); err != nil {
					t.Fatal(err)
				}
			}
			wantReaderDrift(t, f, func() {
				switch change {
				case "oversize":
					f.write(rel, raw)
				case "mtime":
					if err := os.Chtimes(f.path(rel), time.Unix(1, 0), time.Unix(1, 0)); err != nil {
						t.Fatal(err)
					}
				case "replacement":
					f.write(rel+".new", raw)
					if err := os.Rename(f.path(rel+".new"), f.path(rel)); err != nil {
						t.Fatal(err)
					}
				}
			}, demo)
		})
	}
}

func looseObject(oid string) string { return ".git/objects/" + oid[:2] + "/" + oid[2:] }

func TestReaderRepairObjectSnapshot(t *testing.T) {
	f, l, _ := caseA(t, "sha1")
	published(t, f, demo)
	for _, rev := range []string{l.base + "^{tree}", l.commit + "^{tree}", l.commit + ":src", l.commit + ":" + l.src, l.base} {
		t.Run(rev, func(t *testing.T) {
			rel := looseObject(f.git("rev-parse", rev))
			raw := f.read(rel)
			defer f.write(rel, raw)
			wantReaderDrift(t, f, func() { f.remove(rel) }, demo)
			fc := readOne(t, f, demo)
			if fc.Status != ReadUnavailable || fc.Active == nil || fc.Active.Code != string(recipereceipt.CodeHistoryUnavailable) {
				t.Fatalf("initial absence of %s: %+v", rev, fc.Active)
			}
		})
	}
}

func TestReaderObjectBodyContinuity(t *testing.T) {
	f := newFixture(t, "sha1")
	old := shaHex("old")
	var content strings.Builder
	for i := 0; i < 512; i++ {
		fmt.Fprintln(&content, shaHex(fmt.Sprint(i)))
	}
	l := f.land(spec{slug: demo, recipe: true, recordedRecipe: &old, content: content.String()})
	published(t, f, demo)
	f.write(slotRel("audit", 1), "{}")
	oid := f.git("rev-parse", l.commit+":"+l.src)
	rel := looseObject(oid)
	raw := f.read(rel)
	header := func() string { return string(f.gitIn([]byte(oid+"\n"), "cat-file", "--batch-check")) }
	before := header()
	wantRead(t, readOne(t, f, demo), ReadProofNotRechecked, "")
	wantReaderDrift(t, f, func() {
		f.remove(rel)
		f.write(rel, raw[:len(raw)/2])
	}, demo, "audit")
	if got := header(); got != before {
		t.Fatalf("truncation changed the header: %q -> %q", before, got)
	}
	wantRead(t, readOne(t, f, demo), ReadUnavailable, "landing")
	wantReaderDrift(t, f, func() { f.write(rel, raw) }, demo, "audit")
	wantRead(t, readOne(t, f, demo), ReadProofNotRechecked, "")
}

func TestReaderMissingAncestryRestored(t *testing.T) {
	f, _, _ := caseA(t, "sha1")
	published(t, f, demo)
	middle := f.land(spec{slug: "middle"})
	f.land(spec{slug: "tip"})
	f.write(slotRel("audit", 1), "{}")
	rel := looseObject(middle.commit)
	raw := f.read(rel)
	f.remove(rel)
	fc := readOne(t, f, demo)
	if fc.Status != ReadUnavailable || fc.Active == nil || !strings.Contains(fc.Active.Detail, middle.commit) {
		t.Fatalf("expected confirmed missing intermediate commit, got %+v", fc.Active)
	}
	wantReaderDrift(t, f, func() { f.write(rel, raw) }, demo, "audit")
	wantRead(t, readOne(t, f, demo), ReadProofNotRechecked, "")
}

func TestReaderRepairSatisfiedBy(t *testing.T) {
	f := newFixture(t, "sha1")
	f.land(spec{slug: "parent", recipe: true})
	old := shaHex("old recipe")
	l := f.land(spec{slug: "child", deps: hard("parent"), recipe: true, recordedRecipe: &old})
	other := f.land(spec{slug: "other"})
	f.setStatus("parent", store.StateUpstreamMerged, nil)
	d := hard("parent")
	d[0].SatisfiedBy = other.commit
	f.setStatus("child", store.StateApplied, d)
	published(t, f, "child")
	wantRead(t, readOne(t, f, "child"), ReadProofNotRechecked, "")
	f.git("update-ref", "HEAD", l.commit)
	t.Run("unreachable", func(t *testing.T) {
		wantRead(t, readOne(t, f, "child"), ReadUnavailable, "satisfied_by:parent")
	})
	f.remove(looseObject(other.commit))
	t.Run("missing", func(t *testing.T) {
		wantRead(t, readOne(t, f, "child"), ReadUnavailable, "satisfied_by:parent")
	})
	t.Run("not a commit", func(t *testing.T) {
		d[0].SatisfiedBy = f.git("rev-parse", l.commit+"^{tree}")
		f.setStatus("child", store.StateApplied, d)
		rewriteReceipt(t, f, "child", 1, func(c *recipereceipt.Correction) {
			c.Parents[0].SatisfiedBy = d[0].SatisfiedBy
			var err error
			c.DependsOnSHA256, err = recipereceipt.CorrectionDependsOnDigest([]recipereceipt.CorrectionEdge{
				{Slug: "parent", Kind: d[0].Kind, SatisfiedBy: d[0].SatisfiedBy},
			})
			if err != nil {
				t.Fatal(err)
			}
		})
		wantRead(t, readOne(t, f, "child"), ReadInvalid, "satisfied_by:parent")
	})
}

func TestReaderRepairParentSource(t *testing.T) {
	f := newFixture(t, "sha1")
	parent := f.land(spec{slug: "parent", recipe: true})
	upper := f.git("commit-tree", "HEAD^{tree}", "-m", "historical upper")
	g := f.latest("parent")
	g.Upper = store.GenerationUpper{Kind: "commit", Commit: upper}
	g.GenerationID = store.ComputeGenerationID("parent", g.Generation, g.PatchSHA256, g.RecipeSHA256, g.BaseCommit, g.Upper, g.Capture)
	f.saveManifest("parent")
	old := shaHex("old recipe")
	l := f.land(spec{slug: "child", deps: hard("parent"), recipe: true, recordedRecipe: &old})
	published(t, f, "child")
	rel := featureRel("parent", relStatus)
	orig := f.read(rel)
	var st store.FeatureStatus
	if err := json.Unmarshal([]byte(orig), &st); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ name, owner, source, status, binding string }{
		{"unrelated", "parent", parent.base, ReadProofNotRechecked, ""},
		{"owner", "foreign", parent.base, ReadStale, "parent:parent"},
		{"source", "parent", l.commit, ReadStale, "parent:parent"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			st.Title, st.State = "new title", store.StateUpstreamMerged
			st.Slug, st.Apply.BaseCommit = tc.owner, tc.source
			b, err := json.Marshal(st)
			if err != nil {
				t.Fatal(err)
			}
			f.write(rel, string(b))
			wantRead(t, readOne(t, f, "child"), tc.status, tc.binding)
		})
	}
	f.write(rel, orig)
	t.Run("upper object", func(t *testing.T) {
		wantReaderDrift(t, f, func() { f.remove(looseObject(upper)) }, "child")
		wantRead(t, readOne(t, f, "child"), ReadUnavailable, "parent:parent")
	})
}

func TestReaderRepairPatchAgreement(t *testing.T) {
	for _, field := range []string{"path", "digest"} {
		t.Run(field, func(t *testing.T) {
			f, _, _ := caseA(t, "sha1")
			published(t, f, demo)
			if field == "digest" {
				rel := featureRel(demo, relPatch)
				raw := f.read(rel) + "\n"
				f.write(rel, raw)
				wantRead(t, readOne(t, f, demo), ReadStale, "patch")
				rewriteReceipt(t, f, demo, 1, func(c *recipereceipt.Correction) {
					c.Patch.Length, c.Patch.SHA256 = uint64(len(raw)), shaHex(raw)
					c.Trailers.PatchSHA256 = c.Patch.SHA256
				})
			} else {
				f.latest(demo).CanonicalPatch = "artifacts/other.patch"
				f.saveManifest(demo)
				raw := []byte(f.read(featureRel(demo, relManifest)))
				s, err := recipereceipt.ReadSubject(raw)
				if err != nil {
					t.Fatal(err)
				}
				rewriteReceipt(t, f, demo, 1, func(c *recipereceipt.Correction) {
					c.Manifest.Length, c.Manifest.SHA256, c.Entry = uint64(len(raw)), shaHex(string(raw)), s.EntryRaw
				})
			}
			wantRead(t, readOne(t, f, demo), ReadInvalid, "patch")
		})
	}
}
