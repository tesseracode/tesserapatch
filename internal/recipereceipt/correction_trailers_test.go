package recipereceipt

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// TestParseLandingTrailers pins OL-D114 decision D3: the fixed producer
// grammar, the terminal paragraph only, empty occurrences counted, and
// any other spelling of a landing key recorded as malformed rather than
// ignored.
func TestParseLandingTrailers(t *testing.T) {
	const producer = "land demo\n\nTpatch-Feature: demo\nTpatch-Patch-SHA: p\nTpatch-Recipe-SHA: r\nTpatch-Base-Commit: b\n" +
		"Co-authored-by: Copilot <223556219+Copilot@users.noreply.github.com>\n"
	m := MalformedTrailerPrefix
	for _, tc := range []struct {
		name, message string
		want          LandingTrailers
	}{
		{"producer block", producer, LandingTrailers{Feature: []string{"demo"}, PatchSHA256: []string{"p"}, RecipeSHA256: []string{"r"}, BaseCommit: []string{"b"}}},
		{"trailing blank lines and CRLF", "land demo\r\n\r\nTpatch-Feature: demo  \r\n\r\n\r\n", LandingTrailers{Feature: []string{"demo"}}},
		{"empty occurrence", "s\n\nTpatch-Recipe-SHA: r\nTpatch-Recipe-SHA:\n", LandingTrailers{RecipeSHA256: []string{"r", ""}}},
		{"empty occurrence with a space", "s\n\nTpatch-Recipe-SHA: \n", LandingTrailers{RecipeSHA256: []string{""}}},
		{"other case", "s\n\ntpatch-feature: demo\n", LandingTrailers{Feature: []string{m + "demo"}}},
		{"other separator", "s\n\nTpatch-Feature= demo\nTpatch-Patch-SHA #p\n", LandingTrailers{Feature: []string{m + "demo"}, PatchSHA256: []string{m + "#p"}}},
		{"space before the colon", "s\n\nTpatch-Feature : demo\n", LandingTrailers{Feature: []string{m + "demo"}}},
		{"no space after the colon", "s\n\nTpatch-Feature:demo\n", LandingTrailers{Feature: []string{m + "demo"}}},
		{"continuation folds into the occurrence", "s\n\nTpatch-Feature: demo\n  more\n", LandingTrailers{Feature: []string{"demo\n  more"}}},
		{"longer key is not an occurrence", "s\n\nTpatch-Feature-Note: demo\nTpatch-Base-Commits: b\n", LandingTrailers{}},
		{"only the terminal paragraph", "s\n\nTpatch-Feature: demo\n\nbody text\n", LandingTrailers{}},
		{"the title paragraph is never the block", "Tpatch-Feature: demo\n", LandingTrailers{}},
		{"nor after leading blank lines", "\n\nTpatch-Feature: demo\nTpatch-Patch-SHA: p\n", LandingTrailers{}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := ParseLandingTrailers(tc.message); !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("got %#v, want %#v", got, tc.want)
			}
		})
	}
}

// TestTrailerCommitsIgnoresTrailerConfig: repository trailer.*
// configuration changes neither which lines are occurrences nor their
// count (D3).
func TestTrailerCommitsIgnoresTrailerConfig(t *testing.T) {
	dir := newRepo(t, "sha1")
	writeT(t, dir, "a.txt", "a\n", 0o644)
	sep := commitT(t, dir, "land demo\n\nTpatch-Feature= demo\nTpatch-Patch-SHA= p\n")
	writeT(t, dir, "a.txt", "b\n", 0o644)
	dup := commitT(t, dir, "land demo\n\nTpatch-Feature: demo\nTpatch-Recipe-SHA: r\nTpatch-Recipe-SHA:\n")
	gitT(t, dir, "config", "trailer.separators", "=:")
	gitT(t, dir, "config", "trailer.ifexists", "replace")
	r := openT(t, dir)
	got, err := r.TrailerCommits(dup)
	if err != nil {
		t.Fatal(err)
	}
	byOID := map[string]TrailerCommit{}
	for _, c := range got {
		byOID[c.OID] = c
	}
	if c := byOID[sep]; !reflect.DeepEqual(c.Feature, []string{MalformedTrailerPrefix + "demo"}) || c.Malformed {
		t.Fatalf("separator commit: %#v", c)
	}
	if c := byOID[dup]; !reflect.DeepEqual(c.Feature, []string{"demo"}) || !reflect.DeepEqual(c.RecipeSHA256, []string{"r", ""}) {
		t.Fatalf("duplicate commit: %#v", c)
	}
}

// TestPatchPresentAt: the canonical patch's postimage is present where
// it reverse-applies, and the check writes nothing to the repository.
func TestPatchPresentAt(t *testing.T) {
	for _, format := range formats() {
		t.Run(format, func(t *testing.T) {
			f := newLandingFixture(t, format)
			repo := openT(t, f.dir)
			scratchParent := scratchTempDir(t)
			before := repoImage(t, f.dir)
			for _, tc := range []struct {
				name, commit string
				present      bool
			}{
				{"landing", f.landing, true},
				{"base", f.base, false},
				{"later edit on a patch line", f.later, false},
			} {
				present, detail, err := repo.PatchPresentAt(f.patch, treeOf(t, f.dir, tc.commit))
				if strings.HasSuffix(filepath.VolumeName(f.dir), ":") {
					wantAlternateRefusal(t, err)
					if present || detail != "" {
						t.Fatalf("%s: refused proof returned %v %q", tc.name, present, detail)
					}
					continue
				}
				if err != nil || present != tc.present || (detail == "") != tc.present {
					t.Fatalf("%s: present %v detail %q err %v", tc.name, present, detail, err)
				}
			}
			if _, _, err := repo.PatchPresentAt(f.patch, treeOf(t, f.dir, f.landing)[:6]+"0000"); err == nil {
				t.Fatal("unresolvable tree accepted")
			}
			if after := repoImage(t, f.dir); after != before {
				t.Fatal("PatchPresentAt wrote to the repository")
			}
			if left, err := os.ReadDir(scratchParent); err != nil || len(left) != 0 {
				t.Fatalf("scratch not removed: %v, %v", left, err)
			}
		})
	}
}
