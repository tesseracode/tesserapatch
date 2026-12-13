package store

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

// The pure renderer must stay byte-identical to what RefreshFeaturesIndex
// writes, across the active, unapplied and rejected sections.
func TestRenderFeaturesIndexMatchesRefresh(t *testing.T) {
	root := t.TempDir()
	s, err := Init(root)
	if err != nil {
		t.Fatal(err)
	}
	render := func() string {
		t.Helper()
		features, err := s.ListFeatures()
		if err != nil {
			t.Fatal(err)
		}
		return RenderFeaturesIndex(features)
	}
	check := func(name string) {
		t.Helper()
		if err := s.RefreshFeaturesIndex(); err != nil {
			t.Fatal(err)
		}
		got, err := os.ReadFile(filepath.Join(root, ".tpatch", "FEATURES.md"))
		if err != nil {
			t.Fatal(err)
		}
		if want := render(); string(got) != want {
			t.Fatalf("%s: rendered index differs from written index:\n%q\n%q", name, want, got)
		}
	}
	check("empty")
	for _, slug := range []string{"zeta", "alpha", "mid"} {
		if _, err := s.AddFeature(AddFeatureInput{Title: "T " + slug, Request: "r", Slug: slug}); err != nil {
			t.Fatal(err)
		}
	}
	check("active")
	st, err := s.LoadFeatureStatus("mid")
	if err != nil {
		t.Fatal(err)
	}
	st.State = StateUnapplied
	st.Notes = "line one\nline | two"
	if err := writeJSONAtomic(s.Root, s.featureStatusPath("mid"), st); err != nil {
		t.Fatal(err)
	}
	st, err = s.LoadFeatureStatus("zeta")
	if err != nil {
		t.Fatal(err)
	}
	st.State = StateRejected
	st.Rejection = &RejectionStatus{Reason: "superseded", Note: "n\r\nx", Evidence: []EvidenceRef{{Path: "a"}, {Path: "b"}}}
	if err := writeJSONAtomic(s.Root, s.featureStatusPath("zeta"), st); err != nil {
		t.Fatal(err)
	}
	check("sections")
	st, err = s.LoadFeatureStatus("alpha")
	if err != nil {
		t.Fatal(err)
	}
	st.State = StateRejected
	if err := writeJSONAtomic(s.Root, s.featureStatusPath("alpha"), st); err != nil {
		t.Fatal(err)
	}
	check("no-active")
}

func TestSortFeatureStatusesMatchesListFeatures(t *testing.T) {
	in := []FeatureStatus{{Slug: "b"}, {Slug: "a"}, {Slug: "c"}}
	SortFeatureStatuses(in)
	if in[0].Slug != "a" || in[1].Slug != "b" || in[2].Slug != "c" {
		t.Fatalf("unexpected order %+v", in)
	}
}

// ParseConfig must decode exactly what LoadConfig decodes from the same
// file, so a reader that captured config.yaml itself sees the same DAG
// setting.
func TestParseConfigMatchesLoadConfig(t *testing.T) {
	root := t.TempDir()
	s, err := Init(root)
	if err != nil {
		t.Fatal(err)
	}
	for _, body := range []string{"", "features_dependencies: false\n", "features_dependencies: true\n", "provider:\n  type: openai\n"} {
		if err := os.WriteFile(s.configPath(), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
		loaded, err := s.LoadConfig()
		if err != nil {
			t.Fatal(err)
		}
		if got := ParseConfig(body); got != loaded {
			t.Fatalf("ParseConfig(%q) = %+v, LoadConfig = %+v", body, got, loaded)
		}
	}
}

// DecodePatchGenerations must accept and refuse exactly what
// LoadPatchGenerations accepts and refuses for a present manifest.
func TestDecodePatchGenerationsMatchesLoad(t *testing.T) {
	root := t.TempDir()
	s, err := Init(root)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.AddFeature(AddFeatureInput{Title: "T", Request: "r", Slug: "feat"}); err != nil {
		t.Fatal(err)
	}
	path := s.PatchGenerationsPath("feat")
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	for _, body := range []string{
		`{"version":1,"feature":"feat","current_generation":0,"generations":[]}`,
		`{"version":1,"feature":"other","current_generation":0,"generations":[]}`,
		`{"version":1,"feature":"feat","current_generation":0,"generations":[],"extra":1}`,
		`{"version":1,"feature":"feat","current_generation":0}`,
		`not json`,
	} {
		if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
		loaded, loadErr := LoadPatchGenerations(s, "feat")
		decoded, decodeErr := DecodePatchGenerations("feat", []byte(body))
		if (loadErr == nil) != (decodeErr == nil) || (loadErr != nil && loadErr.Error() != decodeErr.Error()) {
			t.Fatalf("%s: load err %v, decode err %v", body, loadErr, decodeErr)
		}
		if loadErr == nil && (loaded.Feature != decoded.Feature || len(loaded.Generations) != len(decoded.Generations)) {
			t.Fatalf("%s: load %+v, decode %+v", body, loaded, decoded)
		}
		if decodeErr != nil && !errors.Is(decodeErr, ErrMalformedManifest) {
			t.Fatalf("%s: decode error is not ErrMalformedManifest: %v", body, decodeErr)
		}
	}
}
