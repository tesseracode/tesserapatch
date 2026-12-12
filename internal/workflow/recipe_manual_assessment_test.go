package workflow

import (
	"bytes"
	"errors"
	"os"
	"strings"
	"testing"

	"github.com/tesseracode/tesserapatch/internal/store"
)

func TestRGAS19ManualAssessmentReadonlyRegistration(t *testing.T) {
	const path = "internal/workflow/recipe_manual_assessment.go"
	source := rgaS0ReadRepoFile(t, path)
	if err := rgaS0CoveragePhaseSource(path, source); err != nil {
		t.Fatal(err)
	}
	for _, extra := range []string{
		"\nfunc unregisteredManualRead() RecipeCoverage { return RecipeCoverage{} }\n",
		"\nfunc plantedManualEmit(o patchobs.Observation) { patchobs.Emit(o) }\n",
		"\nfunc plantedManualPublish(s *store.Store, in CoveragePublicationInput) { _, _ = PublishCoverage(s, in) }\n",
		"\nfunc plantedManualState(s *store.Store) { _ = s.MarkFeatureState(\"f\", store.StateImplementing, \"implement\", \"\") }\n",
		"\nfunc plantedManualSave(s *store.Store) { _ = s.SaveFeatureStatus(store.FeatureStatus{}) }\n",
		"\nfunc plantedManualWrite(s *store.Store) { _ = s.WriteArtifactAtomic(\"f\", \"x\", \"\") }\n",
		"\nvar aliasedManualEmit = patchobs.Emit\n",
	} {
		if err := rgaS0CoveragePhaseSource(path, source+extra); err == nil {
			t.Fatalf("manual assessment registration accepted %q", strings.TrimSpace(extra))
		}
	}
	if err := rgaS0CoveragePhaseSource("internal/workflow/unregistered_manual_assessment.go", source); err == nil {
		t.Fatal("manual assessment role leaked to another file")
	}
	signature := "func StageManualCheckpoint(in ManualCheckpointInput) (ManualCheckpointImages, error) {"
	if strings.Count(source, signature) != 1 {
		t.Fatal("manual staging mutation anchor missing")
	}
	for name, mutated := range map[string]string{
		"writer":  strings.Replace(source, signature, signature+"\n_ = os.WriteFile(\"x\", nil, 0o644)", 1),
		"emit":    strings.Replace(source, signature, signature+"\npatchobs.Emit(patchobs.Observation{})", 1),
		"command": strings.Replace(source, signature, signature+"\n_ = exec.Command(\"git\")", 1),
		"renamed": strings.Replace(source, "func StageManualCheckpoint(", "func unregisteredManualStage(", 1),
	} {
		if mutated == source {
			t.Fatalf("%s: mutation anchor missing", name)
		}
		if err := rgaS0CoveragePhaseSource(path, mutated); err == nil {
			t.Fatalf("%s: manual staging gained effects or escaped registration", name)
		}
	}
}

const rgaS19Recipe = "{\n  \"feature\": \"m1\",\n  \"operations\": [\n    {\"type\": \"write-file\", \"path\": \"a.txt\", \"content\": \"x\\n\"}\n  ]\n}\n"

const rgaS19EffectPatch = "diff --git a/a.txt b/a.txt\n--- a/a.txt\n+++ b/a.txt\n@@ -1 +1 @@\n-old\n+new\n"

func rgaS19Store(t *testing.T, recipe string, patch *string, marker bool) *store.Store {
	t.Helper()
	s, err := store.Init(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.AddFeature(store.AddFeatureInput{Slug: "m1", Title: "M1", Request: "M1"}); err != nil {
		t.Fatal(err)
	}
	if err := s.WriteArtifact("m1", "apply-recipe.json", recipe); err != nil {
		t.Fatal(err)
	}
	if patch != nil {
		if err := s.WriteArtifact("m1", "post-apply.patch", *patch); err != nil {
			t.Fatal(err)
		}
	}
	if marker {
		if err := s.WriteArtifact("m1", "recipe-stale.json", ""); err != nil {
			t.Fatal(err)
		}
	}
	return s
}

func rgaS19Published(t *testing.T, s *store.Store, recipe string) ManualCheckpointImages {
	t.Helper()
	obs := ObserveImplementCheckpoint(s, "m1", recipe)
	if _, err := PublishCoverage(s, ObserveCoveragePublication(s, obs)); err != nil {
		t.Fatal(err)
	}
	event, summary := ManualCheckpointArtifacts()
	e, err := s.ReadFeatureFile("m1", event)
	if err != nil {
		t.Fatal(err)
	}
	c, err := s.ReadFeatureFile("m1", summary)
	if err != nil {
		t.Fatal(err)
	}
	return ManualCheckpointImages{Event: []byte(e), Summary: []byte(c)}
}

// The staged pair is byte-identical to what the released manual
// checkpoint publishes for the same frozen inputs.
func TestRGAS19StageManualCheckpointMatchesReleasedPublication(t *testing.T) {
	empty, garbage := "", "not a patch\n"
	for _, tc := range []struct {
		name   string
		recipe string
		patch  *string
		marker bool
	}{
		{"no-patch", rgaS19Recipe, nil, false},
		{"no-patch-marker", rgaS19Recipe, nil, true},
		{"empty-patch", rgaS19Recipe, &empty, false},
		{"unparseable-patch-marker", rgaS19Recipe, &garbage, true},
		{"undecodable-recipe", "{not json}\r\n", nil, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := rgaS19Store(t, tc.recipe, tc.patch, tc.marker)
			in := ManualCheckpointInput{RepoRoot: s.Root, Slug: "m1", Recipe: []byte(tc.recipe), StaleMarkerPresent: tc.marker}
			if tc.patch != nil {
				in.Patch, in.PatchPresent = []byte(*tc.patch), true
			}
			staged, err := StageManualCheckpoint(in)
			if err != nil {
				t.Fatal(err)
			}
			c, err := DecodeRecipeCoverage(staged.Summary)
			if err != nil || c.CoverageStatus != CoverageIncomplete {
				t.Fatalf("staged summary not incomplete: %v %+v", err, c)
			}
			if bytes.Contains(staged.Event, []byte(s.Root)) || bytes.Contains(staged.Summary, []byte(s.Root)) {
				t.Fatal("staged pair carries a machine path")
			}
			published := rgaS19Published(t, s, tc.recipe)
			if !bytes.Equal(staged.Event, published.Event) || !bytes.Equal(staged.Summary, published.Summary) {
				t.Fatalf("staged pair differs from released publication\nstaged %s\npublished %s", staged.Summary, published.Summary)
			}
			if err := CheckManualCheckpointPair("m1", published.Event, published.Summary, true, true); err != nil {
				t.Fatal(err)
			}
			if got := CompareManualCheckpoint(staged, "m1", published.Event, published.Summary, true, true); got != ManualCheckpointConsistent {
				t.Fatalf("compare = %d", got)
			}
			again, err := StageManualCheckpoint(in)
			if err != nil || !bytes.Equal(again.Event, staged.Event) || !bytes.Equal(again.Summary, staged.Summary) {
				t.Fatal("staging is not reproducible")
			}
		})
	}
}

func TestRGAS19StageManualCheckpointRefusesPatchEffects(t *testing.T) {
	if n := ManualCheckpointPatchEffects([]byte(rgaS19EffectPatch), true); n != 1 {
		t.Fatalf("effects = %d", n)
	}
	if n := ManualCheckpointPatchEffects([]byte(rgaS19EffectPatch), false); n != 0 {
		t.Fatalf("absent patch effects = %d", n)
	}
	root := t.TempDir()
	_, err := StageManualCheckpoint(ManualCheckpointInput{RepoRoot: root, Slug: "m1", Recipe: []byte(rgaS19Recipe),
		Patch: []byte(rgaS19EffectPatch), PatchPresent: true})
	if !errors.Is(err, ErrManualCheckpointEffects) {
		t.Fatalf("effects patch staged: %v", err)
	}
	if entries, _ := os.ReadDir(root); len(entries) != 0 {
		t.Fatal("staging touched the repository root")
	}
	if _, err := StageManualCheckpoint(ManualCheckpointInput{RepoRoot: "relative", Slug: "m1", Recipe: []byte(rgaS19Recipe)}); err == nil {
		t.Fatal("relative root accepted")
	}
}

func TestRGAS19ManualCheckpointPairChecksAndComparison(t *testing.T) {
	s := rgaS19Store(t, rgaS19Recipe, nil, false)
	published := rgaS19Published(t, s, rgaS19Recipe)
	if err := CheckManualCheckpointPair("m1", nil, nil, false, false); err != nil {
		t.Fatalf("absent pair: %v", err)
	}
	for name, tc := range map[string]struct {
		slug   string
		e, c   []byte
		eP, cP bool
	}{
		"half-event":   {"m1", published.Event, nil, true, false},
		"half-summary": {"m1", nil, published.Summary, false, true},
		"owner":        {"m2", published.Event, published.Summary, true, true},
		"unbound":      {"m1", published.Event, append(append([]byte(nil), published.Summary...), ' '), true, true},
		"undecodable":  {"m1", []byte("{}"), published.Summary, true, true},
	} {
		if err := CheckManualCheckpointPair(tc.slug, tc.e, tc.c, tc.eP, tc.cP); err == nil {
			t.Fatalf("%s: malformed pair accepted", name)
		}
		if got := CompareManualCheckpoint(published, tc.slug, tc.e, tc.c, tc.eP, tc.cP); got != ManualCheckpointInconsistent {
			t.Fatalf("%s: compare = %d", name, got)
		}
	}
	marked, err := StageManualCheckpoint(ManualCheckpointInput{RepoRoot: s.Root, Slug: "m1", Recipe: []byte(rgaS19Recipe), StaleMarkerPresent: true})
	if err != nil {
		t.Fatal(err)
	}
	if got := CompareManualCheckpoint(marked, "m1", published.Event, published.Summary, true, true); got != ManualCheckpointInconsistent {
		t.Fatalf("changed marker presence compare = %d", got)
	}
	// A later producer's truthful observation is valid evidence but has
	// advanced past the checkpoint.
	later, in := rgaS4PublicationFixture(t)
	if _, err := PublishCoverage(later, in); err != nil {
		t.Fatal(err)
	}
	e, _ := later.ReadFeatureFile("s3", "artifacts/recipe-capture-event.json")
	c, _ := later.ReadFeatureFile("s3", "artifacts/recipe-coverage.json")
	if err := CheckManualCheckpointPair("s3", []byte(e), []byte(c), true, true); err != nil {
		t.Fatalf("truthful later observation treated as corrupt: %v", err)
	}
	staged, err := StageManualCheckpoint(ManualCheckpointInput{RepoRoot: later.Root, Slug: "s3", Recipe: []byte(rgaS19Recipe)})
	if err != nil {
		t.Fatal(err)
	}
	if got := CompareManualCheckpoint(staged, "s3", []byte(e), []byte(c), true, true); got != ManualCheckpointAdvanced {
		t.Fatalf("later producer compare = %d", got)
	}
}
