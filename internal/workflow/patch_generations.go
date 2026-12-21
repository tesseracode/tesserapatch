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
	Warnings               io.Writer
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
		manifest, err = LoadGenerationHistory(s, slug)
	} else {
		manifest = store.PatchGenerationsManifest{Version: store.PatchGenerationsManifestVersion, Feature: slug, Generations: []store.PatchGeneration{}}
		if in.candidateStage.priorPresent {
			if len(in.candidateStage.priorManifest) > recipereceipt.MaxFileBytes {
				return false, generationLimit("staged child patch-generations.json")
			}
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
	deps, err := snapshotGenerationDependencies(s, slug, in.Warnings)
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
		if len(data) > recipereceipt.MaxFileBytes {
			return false, generationLimit("staged child patch-generations.json")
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

// LoadGenerationHistory keeps native classification and D7 handling for
// the child. Only a parent needs strict current-entry selection.
func LoadGenerationHistory(s *store.Store, slug string) (store.PatchGenerationsManifest, error) {
	if err := checkRecipeBarrier(s); err != nil {
		return store.PatchGenerationsManifest{}, err
	}
	raw, err := generationFile(s, slug, "artifacts/patch-generations.json")
	if err != nil {
		return store.PatchGenerationsManifest{}, fmt.Errorf("child %q patch-generations.json: %w", slug, err)
	}
	if raw == nil {
		return store.PatchGenerationsManifest{Version: store.PatchGenerationsManifestVersion, Feature: slug, Generations: []store.PatchGeneration{}}, nil
	}
	m, err := store.DecodePatchGenerations(slug, raw)
	if err != nil {
		return m, fmt.Errorf("child %q: %w", slug, err)
	}
	return m, nil
}

// LoadGenerationStatus retains the original bytes until classification:
// edge integrity gates an append, not an ordinary same-byte checkpoint.
func LoadGenerationStatus(s *store.Store, slug string) (store.FeatureStatus, []byte, error) {
	if err := checkRecipeBarrier(s); err != nil {
		return store.FeatureStatus{}, nil, err
	}
	var st store.FeatureStatus
	raw, err := generationFile(s, slug, "status.json")
	if err == nil && raw == nil {
		err = os.ErrNotExist
	}
	if err == nil {
		err = json.Unmarshal(raw, &st)
	}
	if err != nil {
		return st, nil, fmt.Errorf("child %q status.json: %w", slug, err)
	}
	return st, raw, nil
}

// PreflightGenerationDependencies checks original, unnormalized status.
// Soft warnings belong to publication only, not both passes.
func PreflightGenerationDependencies(s *store.Store, slug string, original []byte) error {
	if err := checkRecipeBarrier(s); err != nil {
		return err
	}
	if len(original) > recipereceipt.MaxFileBytes {
		return generationLimit("status.json")
	}
	var st store.FeatureStatus
	if err := json.Unmarshal(original, &st); err != nil {
		return fmt.Errorf("child %q status.json: %w", slug, err)
	}
	_, err := generationDependencies(s, slug, original, st, nil)
	if err != nil {
		return fmt.Errorf("patch-generations.json: dependencies for %q: %w", slug, err)
	}
	return nil
}

func snapshotGenerationDependencies(s *store.Store, slug string, warnings io.Writer) ([]store.GenerationDependency, error) {
	st, raw, err := LoadGenerationStatus(s, slug)
	if err != nil {
		return nil, err
	}
	return generationDependencies(s, slug, raw, st, warnings)
}

// GenerationParentError distinguishes a failed dependency read from a
// malformed child history while retaining the underlying refusal.
type GenerationParentError struct {
	Slug, Kind string
	Err        error
}

func (e *GenerationParentError) Error() string {
	return fmt.Sprintf("%s parent %q: %v", e.Kind, e.Slug, e.Err)
}

func (e *GenerationParentError) Unwrap() error { return e.Err }

func checkGenerationDeclaration(slug string, raw []byte, st store.FeatureStatus) error {
	if err := recipereceipt.CheckJSONOwner(slug, "slug", raw); err != nil {
		return fmt.Errorf("status.json: %w", err)
	}
	if err := checkGenerationEdges(raw); err != nil {
		return fmt.Errorf("status.json: depends_on: %w", err)
	}
	seen := make(map[string]bool)
	for i, dep := range st.DependsOn {
		if _, err := recipereceipt.CanonicalSlug(dep.Slug); err != nil || dep.Slug == slug || seen[dep.Slug] {
			return fmt.Errorf("status.json: depends_on[%d]: invalid, self or duplicate parent slug", i)
		}
		seen[dep.Slug] = true
		switch dep.Kind {
		case store.DependencyKindHard, store.DependencyKindSoft, store.DependencyKindSupersedes:
		default:
			return fmt.Errorf("status.json: depends_on[%d]: invalid kind", i)
		}
	}
	return nil
}

func generationDependencies(s *store.Store, slug string, raw []byte, st store.FeatureStatus, warnings io.Writer) ([]store.GenerationDependency, error) {
	if err := checkGenerationDeclaration(slug, raw, st); err != nil {
		return nil, err
	}
	out := make([]store.GenerationDependency, 0, len(st.DependsOn))
	for _, dep := range st.DependsOn {
		gd := store.GenerationDependency{Slug: dep.Slug, Kind: dep.Kind, SatisfiedBy: dep.SatisfiedBy}
		parent, err := generationParent(s, dep.Slug)
		if err != nil {
			if dep.Kind != store.DependencyKindSoft {
				return nil, &GenerationParentError{Slug: dep.Slug, Kind: dep.Kind, Err: err}
			}
			if warnings != nil {
				fmt.Fprintf(warnings, "warning: patch-generations.json: %q: soft parent %q: %v; recording ordering only\n", slug, dep.Slug, err)
			}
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

var errGenerationAbsent = errors.New("generation entry absent")

// Only absence in both the directory listing and the native lookup is
// legacy absence. In particular ENOENT after an observed entry is an error.
func generationLookup(dir *os.Root, name string) (os.FileInfo, error) {
	f, err := dir.Open(".")
	if err != nil {
		return nil, err
	}
	defer f.Close()
	found := false
	for {
		names, err := f.Readdirnames(128)
		for _, entry := range names {
			if entry == name {
				found = true
			} else if strings.EqualFold(entry, name) {
				return nil, fmt.Errorf("%w: ambiguous spelling of %q", os.ErrInvalid, name)
			}
		}
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
	}
	info, err := dir.Lstat(name)
	if !found && errors.Is(err, os.ErrNotExist) {
		return nil, errGenerationAbsent
	}
	if err != nil {
		return nil, err
	}
	if !found || info.Mode()&(os.ModeSymlink|os.ModeIrregular) != 0 {
		return nil, fmt.Errorf("%w: expected exact regular file or directory %q", os.ErrInvalid, name)
	}
	return info, nil
}

func generationLimit(name string) error {
	return &recipereceipt.Refusal{Code: recipereceipt.CodeLimitExceeded, Exit: recipereceipt.ExitPolicy, Detail: fmt.Sprintf("%s exceeds %d bytes", name, recipereceipt.MaxFileBytes)}
}

func generationFile(s *store.Store, slug, relative string) ([]byte, error) {
	if _, err := recipereceipt.CanonicalSlug(slug); err != nil {
		return nil, err
	}
	// The caller may select the checkout through an alias. Only resolve
	// the root; evidence below it still requires exact, no-follow lookup.
	root, err := filepath.EvalSymlinks(s.Root)
	if err != nil {
		return nil, err
	}
	disk, err := openOperationCandidateDisk(root)
	if err != nil {
		return nil, err
	}
	defer disk.root.Close()
	parent, leaf, check, err := disk.parentWithLookup(".tpatch/features/"+slug+"/"+relative, generationLookup)
	if errors.Is(err, errGenerationAbsent) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	defer parent.Close()
	info, err := generationLookup(parent, leaf)
	if errors.Is(err, errGenerationAbsent) {
		return nil, check()
	}
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, fmt.Errorf("%w: expected regular file", os.ErrInvalid)
	}
	const limit = recipereceipt.MaxFileBytes
	if info.Size() > limit {
		return nil, generationLimit(leaf)
	}
	f, err := parent.OpenFile(leaf, operationCandidateReadFlags(), 0)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	actual, err := f.Stat()
	if err != nil {
		return nil, err
	}
	if !actual.Mode().IsRegular() || !os.SameFile(info, actual) {
		return nil, errors.New("generation file replaced before read")
	}
	data, err := io.ReadAll(io.LimitReader(f, limit+1))
	if err != nil {
		return nil, err
	}
	if len(data) > limit {
		return nil, generationLimit(leaf)
	}
	after, err := parent.Lstat(leaf)
	if err != nil {
		return nil, err
	}
	if !os.SameFile(info, after) || info.Size() != int64(len(data)) || after.Size() != info.Size() || !after.ModTime().Equal(info.ModTime()) {
		return nil, errors.New("generation file changed during read")
	}
	return data, check()
}

func generationParent(s *store.Store, slug string) (store.PatchGeneration, error) {
	raw, err := generationFile(s, slug, "artifacts/patch-generations.json")
	if err != nil {
		return store.PatchGeneration{}, fmt.Errorf("patch-generations.json: %w", err)
	}
	return selectRecordedGeneration(slug, raw, nil)
}

// Preserve the selected entry's raw fields for consumers that must
// distinguish absent or null values from the native decoder's zeroes.
func selectRecordedGeneration(slug string, raw []byte, selected *map[string]json.RawMessage) (store.PatchGeneration, error) {
	var zero store.PatchGeneration
	if raw == nil {
		return zero, nil
	}
	m, err := store.DecodePatchGenerations(slug, raw)
	if err != nil {
		return zero, err
	}
	subject, err := recipereceipt.ReadSubject(raw)
	if err != nil {
		if recipereceipt.CodeOf(err) == recipereceipt.CodeLimitExceeded {
			return zero, fmt.Errorf("patch-generations.json: %w", err)
		}
		if recipereceipt.CodeOf(err) == recipereceipt.CodeSubjectAbsent {
			return zero, fmt.Errorf("%w: present but no current generation: %w", store.ErrMalformedManifest, err)
		}
		return zero, fmt.Errorf("%w: %w", store.ErrMalformedManifest, err)
	}
	g := m.Generations[subject.Index]
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(subject.Entry, &fields); err != nil {
		return zero, fmt.Errorf("%w: %w", store.ErrMalformedManifest, err)
	}
	// A7: historical IDs may not recompute. Validate spelling only; live
	// parent bytes are not inputs to the historical tuple.
	if len(g.GenerationID) != 15 || !strings.HasPrefix(g.GenerationID, "pg_") || !isLowercaseHex(g.GenerationID[3:]) {
		return zero, fmt.Errorf("%w: generation %d: invalid generation_id", store.ErrMalformedManifest, g.Generation)
	}
	if len(g.PatchSHA256) != 64 || !isLowercaseHex(g.PatchSHA256) {
		return zero, fmt.Errorf("%w: generation %d: invalid patch_sha256", store.ErrMalformedManifest, g.Generation)
	}
	if bytes.Equal(fields["recipe_sha256"], []byte("null")) || g.RecipeSHA256 != "" && (len(g.RecipeSHA256) != 64 || !isLowercaseHex(g.RecipeSHA256)) {
		return zero, fmt.Errorf("%w: generation %d: invalid recipe_sha256", store.ErrMalformedManifest, g.Generation)
	}
	if selected != nil {
		*selected = fields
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
