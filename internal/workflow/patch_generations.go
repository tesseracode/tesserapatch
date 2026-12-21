package workflow

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"

	"github.com/tesseracode/tesserapatch/internal/gitutil"
	"github.com/tesseracode/tesserapatch/internal/recipereceipt"
	"github.com/tesseracode/tesserapatch/internal/store"
)

type PatchGenerationInput struct {
	Kind                   string
	Intent                 string
	Reason                 string
	FixupOfGeneration      string
	Patch                  string
	AuditPatch             string
	BaseCommit             string
	Upper                  store.GenerationUpper
	Capture                store.GenerationCapture
	AllowMalformedManifest bool
	candidateStage         *operationCandidateGenerationStage
}

// The acceptance variant uses the same appender, but retains its output for
// the journaled publication rather than changing the canonical manifest early.
type operationCandidateGenerationStage struct {
	recipe        []byte
	priorPresent  bool
	priorManifest []byte
	manifest      []byte
}

// AppendPatchGenerationForFeature appends ADR-024 patch identity metadata when
// canonical patch bytes change. Missing manifests start at generation 1; latest
// same-byte captures are no-ops except the operator-approved ADR-051 candidate
// acceptance variant when its complete normalized binding tuple changes.
func AppendPatchGenerationForFeature(s *store.Store, slug string, in PatchGenerationInput) (bool, error) {
	if err := checkRecipeBarrier(s); err != nil {
		return false, err
	}
	if in.candidateStage != nil && (in.Kind != "reconcile" || in.Intent != "") {
		return false, fmt.Errorf("candidate generation staging requires the reconcile acceptance kind")
	}
	var manifest store.PatchGenerationsManifest
	var err error
	if in.candidateStage == nil {
		manifest, err = store.LoadPatchGenerations(s, slug)
	} else {
		manifest = store.PatchGenerationsManifest{Version: store.PatchGenerationsManifestVersion, Feature: slug, Generations: []store.PatchGeneration{}}
		if in.candidateStage.priorPresent {
			decoder := json.NewDecoder(bytes.NewReader(in.candidateStage.priorManifest))
			decoder.DisallowUnknownFields()
			err = decoder.Decode(&manifest)
			if err == nil && decoder.Decode(new(any)) != io.EOF {
				err = fmt.Errorf("patch generation snapshot has trailing input")
			}
		}
		if err == nil {
			err = store.ValidatePatchGenerations(slug, manifest)
		}
	}
	if err != nil {
		if in.AllowMalformedManifest && errors.Is(err, store.ErrMalformedManifest) {
			return false, nil
		}
		return false, err
	}
	patchSHA := store.SHA256HexString(in.Patch)
	preserveHistory := false
	kind := in.Kind
	intent := in.Intent
	if intent == "" {
		switch in.Kind {
		case store.PatchGenerationKindRecord:
			intent = store.PatchGenerationIntentPlainRecord
		case store.PatchGenerationKindAmendRefresh:
			intent = store.PatchGenerationIntentRefresh
		case store.PatchGenerationKindAmendFixup:
			intent = store.PatchGenerationIntentFixup
		}
	}
	if intent != "" {
		classification, err := store.ClassifyPatchGenerationKind(manifest.Generations, patchSHA, intent)
		if err != nil {
			return false, err
		}
		if !classification.Append {
			return false, nil
		}
		kind = classification.Kind
	} else if latest, ok := store.LatestPatchGeneration(manifest); ok && latest.PatchSHA256 == patchSHA {
		if in.candidateStage == nil {
			return false, nil
		}
		if operationCandidateGenerationBindingsMatch(latest, in) {
			in.candidateStage.manifest = bytes.Clone(in.candidateStage.priorManifest)
			return false, nil
		}
		preserveHistory = true
	}
	var recipeSHA string
	if in.candidateStage != nil {
		recipeSHA = store.SHA256HexBytes(in.candidateStage.recipe)
	} else {
		recipeSHA, err = recipeSHA256(s, slug)
	}
	if err != nil {
		return false, err
	}
	gitPatchID := ""
	if strings.TrimSpace(in.Patch) != "" {
		if pid, perr := gitutil.PatchID(s.Root, in.Patch); perr == nil {
			gitPatchID = pid
		} else if !strings.Contains(perr.Error(), "empty patch") && !strings.Contains(perr.Error(), "no output") {
			return false, fmt.Errorf("patch-generations.json: git_patch_id: %w", perr)
		}
	}
	touched, terr := strictTouchedPaths(in.Patch)
	if terr != nil {
		// PI-3: this reparse is the LAST line of defence, not the first.
		// Every producer that reaches this function has already run the
		// same bytes through the strict grammar in its own discovery
		// window and refused before its first bound write, so a refusal
		// here means a caller skipped that preflight — a bug in the
		// caller, surfaced rather than degraded into a silently short
		// `touched_paths` audit list.
		//
		// It is deliberately NOT treated as infallible. The earlier claim
		// that "every caller already tolerates an error" was wrong: two
		// of the three callers return it, and by the time control
		// reaches here the canonical patch and the numbered snapshot
		// have already been written. That is precisely why the preflight
		// exists upstream.
		return false, fmt.Errorf("patch-generations.json: touched_paths: %w", terr)
	}
	sort.Strings(touched)
	deps, err := snapshotGenerationDependencies(s, slug)
	if err != nil {
		return false, fmt.Errorf("patch-generations.json: dependencies for %q: %w", slug, err)
	}
	g := store.PatchGeneration{
		Kind:                kind,
		Reason:              in.Reason,
		FixupOfGeneration:   in.FixupOfGeneration,
		PatchSHA256:         patchSHA,
		GitPatchID:          gitPatchID,
		GitPatchIDAlgorithm: store.PatchIDAlgorithmStable,
		RecipeSHA256:        recipeSHA,
		AuditPatch:          in.AuditPatch,
		BaseCommit:          in.BaseCommit,
		Upper:               in.Upper,
		Capture: store.GenerationCapture{
			Mode:      in.Capture.Mode,
			Pathspecs: sortedCopy(in.Capture.Pathspecs),
			ClaimIDs:  sortedCopy(in.Capture.ClaimIDs),
		},
		TouchedPaths: touched,
		Dependencies: deps,
		Refs:         &store.GenerationRefs{},
	}
	var previous []store.PatchGeneration
	if preserveHistory {
		previous = slices.Clone(manifest.Generations)
	}
	changed, err := store.AppendPatchGeneration(&manifest, g)
	if err != nil || !changed {
		return changed, err
	}
	if in.candidateStage != nil {
		if preserveHistory {
			// The canonical bytes still match the old generation. Preserve its
			// truthful canonical pointer as well as every historical payload.
			copy(manifest.Generations, previous)
		}
		data, err := encodeOperationCandidateGenerationManifest(manifest, in.candidateStage.priorManifest, preserveHistory)
		if err != nil {
			return false, err
		}
		in.candidateStage.manifest = data
		return true, nil
	}
	if err := store.SavePatchGenerations(s, manifest); err != nil {
		return false, err
	}
	return true, nil
}

func operationCandidateGenerationBindingsMatch(latest store.PatchGeneration, in PatchGenerationInput) bool {
	return latest.BaseCommit == in.BaseCommit &&
		latest.RecipeSHA256 == store.SHA256HexBytes(in.candidateStage.recipe) &&
		latest.Upper == in.Upper && latest.Capture.Mode == in.Capture.Mode &&
		slices.Equal(sortedCopy(latest.Capture.Pathspecs), sortedCopy(in.Capture.Pathspecs)) &&
		slices.Equal(sortedCopy(latest.Capture.ClaimIDs), sortedCopy(in.Capture.ClaimIDs))
}

func encodeOperationCandidateGenerationManifest(manifest store.PatchGenerationsManifest, prior []byte, preserveHistory bool) ([]byte, error) {
	if err := store.ValidatePatchGenerations(manifest.Feature, manifest); err != nil {
		return nil, err
	}
	data, err := json.MarshalIndent(manifest, "", "  ")
	if err != nil {
		return nil, err
	}
	if preserveHistory {
		var original struct {
			Generations []json.RawMessage `json:"generations"`
		}
		if err := json.Unmarshal(prior, &original); err != nil {
			return nil, err
		}
		if len(original.Generations)+1 != len(manifest.Generations) {
			return nil, fmt.Errorf("candidate generation append lost its prior entry inventory")
		}
		for i, raw := range original.Generations {
			canonical, err := json.MarshalIndent(manifest.Generations[i], "    ", "  ")
			if err != nil {
				return nil, err
			}
			// Generation numbers make these complete object encodings unique.
			// Preserve even a previously reformatted row, not just its values.
			if bytes.Count(data, canonical) != 1 {
				return nil, fmt.Errorf("candidate generation append cannot identify historical entry %d", i+1)
			}
			data = bytes.Replace(data, canonical, raw, 1)
		}
	}
	return append(data, '\n'), nil
}

func recipeSHA256(s *store.Store, slug string) (string, error) {
	path := filepath.Join(s.Root, ".tpatch", "features", slug, "artifacts", "apply-recipe.json")
	b, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return "", nil
		}
		return "", err
	}
	return store.SHA256HexBytes(b), nil
}

func snapshotGenerationDependencies(s *store.Store, slug string) ([]store.GenerationDependency, error) {
	raw, err := generationFile(s, slug, "status.json")
	if err != nil {
		return nil, fmt.Errorf("status.json: %w", err)
	}
	if raw == nil {
		return nil, errors.New("status.json: missing child status")
	}
	var st store.FeatureStatus
	if err := json.Unmarshal(raw, &st); err != nil {
		return nil, errors.New("status.json: malformed child status")
	}
	if err := recipereceipt.CheckJSONOwner(slug, "slug", raw); err != nil {
		return nil, fmt.Errorf("status.json: %w", err)
	}
	if err := checkGenerationEdges(raw); err != nil {
		return nil, fmt.Errorf("status.json: depends_on: %w", err)
	}
	out := make([]store.GenerationDependency, 0, len(st.DependsOn))
	seen := make(map[string]bool)
	for i, dep := range st.DependsOn {
		if _, err := recipereceipt.CanonicalSlug(dep.Slug); err != nil || dep.Slug == slug || seen[dep.Slug] {
			return nil, fmt.Errorf("status.json: depends_on[%d]: invalid, self or duplicate parent slug", i)
		}
		seen[dep.Slug] = true
		switch dep.Kind {
		case store.DependencyKindHard, store.DependencyKindSoft, store.DependencyKindSupersedes:
		default:
			return nil, fmt.Errorf("status.json: depends_on[%d]: invalid kind", i)
		}
		gd := store.GenerationDependency{Slug: dep.Slug, Kind: dep.Kind, SatisfiedBy: dep.SatisfiedBy}
		parent, err := generationParent(s, dep.Slug)
		if err != nil {
			if dep.Kind != store.DependencyKindSoft {
				return nil, fmt.Errorf("%s parent %q: %w", dep.Kind, dep.Slug, err)
			}
			fmt.Fprintf(os.Stderr, "warning: patch-generations.json: %q: soft parent %q: %v; recording ordering only\n", slug, dep.Slug, err)
		} else {
			gd.ParentGeneration = parent.Generation
			gd.ParentPatchSHA256 = parent.PatchSHA256
			gd.ParentRecipeSHA256 = parent.RecipeSHA256
		}
		out = append(out, gd)
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Slug < out[j].Slug })
	return out, nil
}

// Inspect only the edge list strictly. Other status fields can contain
// arbitrary map keys and numbers outside the strict manifest vocabulary.
func checkGenerationEdges(raw []byte) error {
	d := json.NewDecoder(bytes.NewReader(raw))
	if _, err := d.Token(); err != nil {
		return err
	}
	found := false
	for d.More() {
		key, err := d.Token()
		if err != nil {
			return err
		}
		var value json.RawMessage
		if err := d.Decode(&value); err != nil {
			return err
		}
		name, ok := key.(string)
		if !ok {
			return errors.New("invalid status key")
		}
		if !strings.EqualFold(name, "depends_on") {
			continue
		}
		if found || name != "depends_on" {
			return errors.New("ambiguous dependency list")
		}
		found = true
		edges, err := recipereceipt.ParseStrict(value)
		if err != nil || edges.Kind != recipereceipt.KindArray {
			return errors.New("malformed dependency list")
		}
		for i, edge := range edges.Array {
			for _, m := range edge.Members {
				if (m.Key != "slug" && m.Key != "kind" && m.Key != "satisfied_by") || m.Value.Kind != recipereceipt.KindString {
					return fmt.Errorf("invalid field in edge %d", i)
				}
			}
		}
	}
	return nil
}

// Only a missing directory entry means absence. A dangling link, special
// file or failed read after Lstat must not manufacture legacy history.
func generationFile(s *store.Store, slug string, parts ...string) ([]byte, error) {
	path := s.Root
	names := append([]string{".tpatch", "features", slug}, parts...)
	for i, name := range names {
		path = filepath.Join(path, name)
		info, err := os.Lstat(path)
		if errors.Is(err, os.ErrNotExist) {
			return nil, nil
		}
		if err != nil {
			return nil, errors.New("cannot inspect evidence path")
		}
		if i < len(names)-1 {
			if !info.IsDir() {
				return nil, errors.New("expected real directory in evidence path")
			}
		} else if !info.Mode().IsRegular() {
			return nil, errors.New("expected regular file")
		}
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, errors.New("cannot read evidence")
	}
	return data, nil
}

func generationParent(s *store.Store, slug string) (store.PatchGeneration, error) {
	var zero store.PatchGeneration
	raw, err := generationFile(s, slug, "artifacts", "patch-generations.json")
	if err != nil {
		return zero, fmt.Errorf("patch-generations.json: %w", err)
	}
	if raw == nil {
		return zero, nil
	}
	var m store.PatchGenerationsManifest
	d := json.NewDecoder(bytes.NewReader(raw))
	d.DisallowUnknownFields()
	if err := d.Decode(&m); err != nil {
		return zero, fmt.Errorf("%w: invalid parent JSON or schema", store.ErrMalformedManifest)
	}
	if m.Feature != slug {
		return zero, fmt.Errorf("%w: parent feature mismatch", store.ErrMalformedManifest)
	}
	if m.CurrentGeneration != len(m.Generations) {
		return zero, fmt.Errorf("%w: current_generation %d does not match latest generation %d", store.ErrMalformedManifest, m.CurrentGeneration, len(m.Generations))
	}
	if err := store.ValidatePatchGenerations(slug, m); err != nil {
		return zero, fmt.Errorf("%w: invalid parent generation history", store.ErrMalformedManifest)
	}
	g, ok := store.LatestPatchGeneration(m)
	if !ok {
		return zero, errors.New("patch-generations.json: present but no current generation")
	}
	subject, err := recipereceipt.ReadSubject(raw)
	if err != nil {
		return zero, errors.New("patch-generations.json: ambiguous or unsupported parent evidence")
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(subject.Entry, &fields); err != nil || bytes.Equal(fields["recipe_sha256"], []byte("null")) {
		return zero, errors.New("patch-generations.json: invalid recipe_sha256")
	}
	for _, identity := range []struct{ name, field, digest string }{
		{"post-apply.patch", "patch_sha256", g.PatchSHA256},
		{"apply-recipe.json", "recipe_sha256", g.RecipeSHA256},
	} {
		if identity.field == "recipe_sha256" && identity.digest == "" {
			continue
		}
		data, err := generationFile(s, slug, "artifacts", identity.name)
		if err != nil {
			return zero, fmt.Errorf("%s: %w", identity.name, err)
		}
		if data == nil {
			return zero, fmt.Errorf("generation %d: missing %s for %s", g.Generation, identity.name, identity.field)
		}
		if store.SHA256HexBytes(data) != identity.digest {
			return zero, fmt.Errorf("generation %d: %s mismatch for %s", g.Generation, identity.field, identity.name)
		}
	}
	if g.GenerationID != store.ComputeGenerationID(slug, g.Generation, g.PatchSHA256, g.RecipeSHA256, g.BaseCommit, g.Upper, g.Capture) {
		return zero, fmt.Errorf("generation %d: generation_id mismatch", g.Generation)
	}
	return g, nil
}

func sortedCopy(in []string) []string {
	if len(in) == 0 {
		return []string{}
	}
	out := append([]string(nil), in...)
	sort.Strings(out)
	return out
}
