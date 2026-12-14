package recipereceipt

import (
	"reflect"
	"strings"
	"testing"
)

func TestCorrectionDependsOnDigestOrderIndependent(t *testing.T) {
	a := []CorrectionEdge{{"b", "hard", ""}, {"a", "soft", ""}, {"a", "hard", ""}}
	b := []CorrectionEdge{{"a", "hard", ""}, {"b", "hard", ""}, {"a", "soft", ""}}
	da, err := CorrectionDependsOnDigest(a)
	if err != nil {
		t.Fatal(err)
	}
	db, err := CorrectionDependsOnDigest(b)
	if err != nil {
		t.Fatal(err)
	}
	if da != db || !isLowerHex(da, 64) {
		t.Fatalf("digest not order independent: %s %s", da, db)
	}
	dup, err := CorrectionDependsOnDigest(append(a, CorrectionEdge{"a", "hard", ""}))
	if err != nil {
		t.Fatal(err)
	}
	if dup == da {
		t.Fatal("a duplicate edge must change the digest")
	}
	empty, err := CorrectionDependsOnDigest(nil)
	if err != nil || empty == da {
		t.Fatalf("empty digest %q %v", empty, err)
	}
}

func TestCorrectionEffectsDigestOrderIndependent(t *testing.T) {
	x := CorrectionEffect{"modify", "text", "file", "a.txt", "", "100644", "100644"}
	y := CorrectionEffect{"add", "text", "file", "b.txt", "", "", "100755"}
	d1, err := CorrectionEffectsDigest([]CorrectionEffect{x, y})
	if err != nil {
		t.Fatal(err)
	}
	d2, err := CorrectionEffectsDigest([]CorrectionEffect{y, x})
	if err != nil {
		t.Fatal(err)
	}
	if d1 != d2 {
		t.Fatal("effects digest depends on record order")
	}
	y.NewMode = "100644"
	d3, err := CorrectionEffectsDigest([]CorrectionEffect{x, y})
	if err != nil {
		t.Fatal(err)
	}
	if d3 == d1 {
		t.Fatal("a mode change must change the effects digest")
	}
}

func TestCorrectionInputsDigestIgnoresProofAndSelf(t *testing.T) {
	c := goldenCorrection()
	d1, err := CorrectionInputsDigest(c)
	if err != nil {
		t.Fatal(err)
	}
	c.InputsSHA256 = rep("0", 64)
	c.Checks, c.Landing = nil, CorrectionLanding{}
	d2, err := CorrectionInputsDigest(c)
	if err != nil {
		t.Fatal(err)
	}
	if d1 != d2 {
		t.Fatal("inputs digest covers its own value or the proof")
	}
	c.Statements = nil
	d3, err := CorrectionInputsDigest(c)
	if err != nil {
		t.Fatal(err)
	}
	if d3 == d1 {
		t.Fatal("inputs digest ignores prerequisite statements")
	}
}

func TestTrailerCommits(t *testing.T) {
	for _, format := range formats() {
		t.Run(format, func(t *testing.T) {
			dir := newRepo(t, format)
			writeT(t, dir, "a.txt", "a\n", 0o644)
			base := commitT(t, dir, "base")
			writeT(t, dir, "a.txt", "b\n", 0o644)
			patch, recipe := rep("a", 64), rep("b", 64)
			landing := commitT(t, dir, "land demo\n\nbody text\n\nTpatch-Feature: demo\nTpatch-Patch-SHA: "+patch+
				"\nTpatch-Recipe-SHA: "+recipe+"\nTpatch-Base-Commit: "+base+"\n")
			writeT(t, dir, "a.txt", "c\n", 0o644)
			mention := commitT(t, dir, "mentions tpatch-feature only in prose")
			writeT(t, dir, "a.txt", "d\n", 0o644)
			sep := commitT(t, dir, "bad\x1fsep\n\nTpatch-Feature: demo\n")
			writeT(t, dir, "a.txt", "e\n", 0o644)
			head := commitT(t, dir, "unrelated")

			r, err := OpenRepo(dir)
			if err != nil {
				t.Fatal(err)
			}
			before := repoImage(t, dir)
			got, err := r.TrailerCommits(head)
			if err != nil {
				t.Fatal(err)
			}
			if repoImage(t, dir) != before {
				t.Fatal("TrailerCommits wrote to the repository")
			}
			if len(got) != 3 {
				t.Fatalf("got %d candidates, want 3: %+v", len(got), got)
			}
			if got[0].OID != sep || !got[0].Malformed || len(got[0].Feature) != 0 {
				t.Fatalf("separator commit: %+v", got[0])
			}
			if got[1].OID != mention || got[1].Malformed || len(got[1].Feature) != 0 {
				t.Fatalf("prose mention: %+v", got[1])
			}
			l := got[2]
			if l.OID != landing || !reflect.DeepEqual(l.Parents, []string{base}) {
				t.Fatalf("landing: %+v", l)
			}
			if !reflect.DeepEqual(l.Feature, []string{"demo"}) || !reflect.DeepEqual(l.PatchSHA256, []string{patch}) ||
				!reflect.DeepEqual(l.RecipeSHA256, []string{recipe}) || !reflect.DeepEqual(l.BaseCommit, []string{base}) {
				t.Fatalf("landing trailers: %+v", l)
			}
			if !strings.Contains(l.Body, "body text") {
				t.Fatalf("landing body: %q", l.Body)
			}
			if r.OIDLength() != len(head) {
				t.Fatalf("OIDLength %d for %s", r.OIDLength(), head)
			}
			if _, err := r.TrailerCommits("HEAD"); err == nil {
				t.Fatal("symbolic head accepted")
			}
		})
	}
}

// A truncated hunk can still carry a patch-id; Git's apply parser must
// accept the bytes too (A9 F4), and the check writes nothing.
func TestPatchApplyParses(t *testing.T) {
	for _, format := range formats() {
		t.Run(format, func(t *testing.T) {
			f := newLandingFixture(t, format)
			repo := openT(t, f.dir)
			before := repoImage(t, f.dir)
			if err := repo.PatchApplyParses(f.patch); err != nil {
				t.Fatal(err)
			}
			lines := strings.SplitAfter(strings.TrimSuffix(string(f.patch), "\n"), "\n")
			truncated := []byte(strings.Join(lines[:len(lines)-1], ""))
			if _, err := repo.PatchIDStable(truncated); err != nil {
				t.Fatalf("control: patch-id refused the truncated hunk: %v", err)
			}
			wantCode(t, repo.PatchApplyParses(truncated), CodePatchUnparseable)
			wantCode(t, repo.PatchApplyParses([]byte("not a patch\n")), CodePatchUnparseable)
			if repoImage(t, f.dir) != before {
				t.Fatal("PatchApplyParses wrote to the repository")
			}
		})
	}
}
