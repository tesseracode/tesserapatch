//go:build (darwin && !ios) || (linux && !android)

package bindingcorrect

import (
	"strings"
	"testing"

	"github.com/tesseracode/tesserapatch/internal/recipereceipt"
	"github.com/tesseracode/tesserapatch/internal/store"
)

const attribution = "\nCo-authored-by: A <a@b.example>\n"

func attributed(lt *landingTrailers) { lt.extra = attribution }

// Preserve bytes git commit would clean up or refuse.
func replaceMessage(f *fixture, message string) string {
	header, _, _ := strings.Cut(string(f.gitIn(nil, "cat-file", "commit", "HEAD")), "\n\n")
	oid := strings.TrimSpace(string(f.gitIn([]byte(header+"\n\n"+message), "hash-object", "-t", "commit", "--literally", "-w", "--stdin")))
	f.git("update-ref", "HEAD", oid)
	return oid
}

func TestAttributionRecheck(t *testing.T) {
	for _, format := range []string{"sha1", "sha256"} {
		f, l, _ := caseA(t, format)
		msg := l.trailers.message(demo) + attribution
		if format == "sha256" {
			msg = strings.ReplaceAll(msg, "\n", "\r\n")
		}
		oid := replaceMessage(f, msg)
		f.git("config", "trailer.separators", "=")
		rep := published(t, f, demo)
		if rep.Landing == nil || rep.Landing.Commit != oid {
			t.Fatalf("lost evidence: %+v", rep.Landing)
		}
	}
}

func TestAttributionUnion(t *testing.T) {
	const example = "Explain syntax\n\n    Tpatch-Feature= demo\nTpatch-Patch-SHA is documented separately.\n"
	const fields = "Explain syntax\n\nTpatch-Feature= demo\nTpatch-Patch-SHA: " + "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef\n"
	for name, text := range map[string]string{
		"sentence before credit": example + attribution,
		"sentence before prose":  example + "\nThis example is not a landing.\n" + attribution,
		"fields before prose":    fields + "\nThis example is not a landing.\n" + attribution,
		"credit sentence":        fields + "\nCo-authored-by is documented separately.\n",
		"title":                  "Tpatch-Feature= demo",
		"prose":                  "Explain syntax\n\n    Tpatch-Feature= demo\n\nNot metadata.",
		"credited example":       "Explain syntax\n\n    Tpatch-Feature= demo\n" + attribution,
	} {
		t.Run(name, func(t *testing.T) {
			f, l, _ := caseA(t, "sha1")
			f.commit(text)
			rep := f.run(demo)
			if rep.Result != ResultEligible || rep.Landing == nil || rep.Landing.Commit != l.commit {
				t.Fatalf("landing %+v, blockers %+v", rep.Landing, rep.Blockers)
			}
		})
	}
	for _, siblings := range []string{"native", "mixed"} {
		t.Run("lowercase attribution with "+siblings, func(t *testing.T) {
			f, l, _ := caseA(t, "sha1")
			msg := l.trailers.message(demo)
			if siblings == "mixed" {
				f.commit(msg + attribution)
			}
			f.commit(strings.Replace(msg, "Feature:", "Feature=", 1) + strings.ToLower(attribution))
			rep := f.run(demo)
			if rep.Result != ResultBlocked || !hasCode(rep, string(CodeLandingTrailerMalformed)) || hasCode(rep, string(CodeLandingAmbiguous)) {
				t.Fatalf("result %s, blockers %+v", rep.Result, rep.Blockers)
			}
		})
	}
	t.Run("malformed feature separator", func(t *testing.T) {
		f, l, _ := caseA(t, "sha1")
		f.commit(strings.Replace(l.trailers.message(demo), "Feature:", "Feature=", 1) + attribution)
		rep := f.run(demo)
		if !hasCode(rep, string(CodeLandingTrailerMalformed)) {
			t.Fatalf("blockers %+v", rep.Blockers)
		}
	})
	for _, tc := range []struct {
		name, tail string
		want       recipereceipt.Code
	}{
		{"mixed", "", CodeLandingAmbiguous},
		{"hidden", "\x00hidden prose", CodeLandingTrailerMalformed},
		{"CR", "\r", CodeLandingTrailerMalformed},
		{"RS", "\x1e", CodeLandingTrailerMalformed},
		{"US", "\x1f", CodeLandingTrailerMalformed},
		{"extra LF", "\n", CodeLandingTrailerMalformed},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f, l, _ := caseA(t, "sha1")
			msg := l.trailers.message(demo) + attribution
			f.commit(msg)
			if tc.tail != "" {
				f.commit("malformed sibling")
				replaceMessage(f, msg+tc.tail)
			}
			rep := f.run(demo)
			if rep.Result != ResultBlocked || !hasCode(rep, string(tc.want)) || tc.tail != "" && hasCode(rep, string(CodeLandingAmbiguous)) {
				t.Fatalf("blockers %+v", rep.Blockers)
			}
		})
	}
}

func TestAttributionReplacementIsolation(t *testing.T) {
	for _, which := range []string{"ordinary", "direct", "transitive"} {
		t.Run(which, func(t *testing.T) {
			f := newFixture(t, "sha1")
			alpha := spec{slug: "alpha", recipe: true}
			beta := spec{slug: "beta", recipe: true, deps: hard("alpha")}
			if which == "transitive" {
				alpha.trailers = attributed
			} else {
				beta.trailers = attributed
			}
			f.land(alpha)
			f.land(beta)
			s := spec{recipe: true}
			if which != "ordinary" {
				s.deps = hard("alpha")
			}
			landDemo(f, s)
			f.setStatus(demo, store.StateApplied, hard("beta"))
			f.write(featureRel(demo, relStatements+"/beta.md"), "beta supplies the prerequisite\n")
			rep := f.run(demo)
			if which == "ordinary" {
				wantEligible(t, rep, demo)
				return
			}
			want := CodeParentUnproved
			if which == "transitive" {
				want = CodeReplacementUnproved
			}
			if !hasCode(rep, string(want)) {
				t.Fatalf("blockers %+v", rep.Blockers)
			}
		})
	}
}
