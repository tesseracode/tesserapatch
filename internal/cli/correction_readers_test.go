//go:build (darwin && !ios) || (linux && !android)

package cli

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/tesseracode/tesserapatch/internal/recipereceipt"
	"github.com/tesseracode/tesserapatch/internal/store"
)

const crSlotDir = "artifacts/identity-receipts/same-byte-binding-correction"

func crFeature(root, slug, rel string) string {
	return filepath.Join(root, ".tpatch", "features", slug, filepath.FromSlash(rel))
}

func crRead(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// crLand lands slug on HEAD like cbFixture lands demo: a new source
// file, its canonical patch and recipe, generation n+1 and the status.
// drift records an older recipe digest than the live one (case A).
func crLand(t *testing.T, root, slug string, deps []store.Dependency, drift bool) {
	t.Helper()
	base := strings.TrimSpace(cbGitOut(t, root, nil, "rev-parse", "HEAD"))
	src := "src/" + slug + ".txt"
	body := slug + " body\n"
	if _, err := os.Stat(filepath.Join(root, src)); err == nil {
		body = crRead(t, filepath.Join(root, src)) + "again\n"
	}
	spWrite(t, filepath.Join(root, src), body)
	raGit(t, root, "add", "--", src)
	patch := cbGitOut(t, root, nil, "diff", "--cached", "--binary", "--full-index", "--no-ext-diff", "--no-textconv")
	patchID := strings.Fields(cbGitOut(t, root, []byte(patch), "patch-id", "--stable"))[0]
	content, _ := json.Marshal(body)
	recipe := `{"feature":"` + slug + `","operations":[{"type":"write-file","path":"` + src + `","content":` + string(content) + `}]}`
	if _, err := os.Stat(crFeature(root, slug, "artifacts/apply-recipe.json")); err == nil {
		recipe = `{"feature":"` + slug + `","operations":[{"type":"replace-in-file","path":"` + src + `","search":` +
			mustJSON(t, strings.TrimSuffix(body, "again\n")) + `,"replace":` + string(content) + `}]}`
	}
	spWrite(t, crFeature(root, slug, "artifacts/apply-recipe.json"), recipe)
	spWrite(t, crFeature(root, slug, "artifacts/post-apply.patch"), patch)
	recorded := cbSHA(recipe)
	if drift {
		recorded = cbSHA(`{"feature":"` + slug + `","operations":[]}`)
	}
	rows := []store.GenerationDependency{}
	for _, d := range deps {
		row := store.GenerationDependency{Slug: d.Slug, Kind: d.Kind}
		var pm store.PatchGenerationsManifest
		if err := json.Unmarshal([]byte(crRead(t, crFeature(root, d.Slug, "artifacts/patch-generations.json"))), &pm); err != nil {
			t.Fatal(err)
		}
		latest := pm.Generations[len(pm.Generations)-1]
		row.ParentGeneration, row.ParentPatchSHA256, row.ParentRecipeSHA256 = latest.Generation, latest.PatchSHA256, latest.RecipeSHA256
		rows = append(rows, row)
	}
	var m store.PatchGenerationsManifest
	if b, err := os.ReadFile(crFeature(root, slug, "artifacts/patch-generations.json")); err == nil {
		if err := json.Unmarshal(b, &m); err != nil {
			t.Fatal(err)
		}
	} else {
		m = store.PatchGenerationsManifest{Version: store.PatchGenerationsManifestVersion, Feature: slug}
	}
	n := len(m.Generations) + 1
	upper := store.GenerationUpper{Kind: "working-tree"}
	capture := store.GenerationCapture{Mode: "pathspec", Pathspecs: []string{src}, ClaimIDs: []string{}}
	m.Generations = append(m.Generations, store.PatchGeneration{
		Generation: n, GenerationID: store.ComputeGenerationID(slug, n, cbSHA(patch), recorded, base, upper, capture),
		Kind: "record", PatchSHA256: cbSHA(patch), GitPatchID: patchID, GitPatchIDAlgorithm: store.PatchIDAlgorithmStable,
		RecipeSHA256: recorded, CanonicalPatch: "artifacts/post-apply.patch", BaseCommit: base, Upper: upper, Capture: capture,
		TouchedPaths: []string{src}, Dependencies: rows, Refs: &store.GenerationRefs{},
	})
	m.CurrentGeneration = n
	manifest, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	spWrite(t, crFeature(root, slug, "artifacts/patch-generations.json"), string(manifest)+"\n")
	status, err := json.MarshalIndent(store.FeatureStatus{ID: slug, Slug: slug, Title: slug, State: store.StateApplied,
		Compatibility: store.CompatibilityUnknown, RequestedAt: "2020-01-01T00:00:00Z", UpdatedAt: "2020-01-01T00:00:00Z",
		LastCommand: "apply", DependsOn: deps}, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	spWrite(t, crFeature(root, slug, "status.json"), string(status)+"\n")
	raGit(t, root, "add", "-A")
	raGit(t, root, "commit", "-q", "-m", "land "+slug+"\n\nTpatch-Feature: "+slug+"\nTpatch-Patch-SHA: "+cbSHA(patch)+
		"\nTpatch-Recipe-SHA: "+cbSHA(recipe)+"\nTpatch-Base-Commit: "+base+"\n")
}

func mustJSON(t *testing.T, v any) string {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// crWorkspace is an empty DAG-enabled repository for crLand.
func crWorkspace(t *testing.T) (dir, root string) {
	t.Helper()
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	root = filepath.Join(dir, "repo")
	if err := os.Mkdir(root, 0o755); err != nil {
		t.Fatal(err)
	}
	raGit(t, root, "init", "-q", "--object-format=sha1")
	spWrite(t, filepath.Join(root, "README"), "base\n")
	spWrite(t, filepath.Join(root, ".tpatch/config.yaml"), "features_dependencies: true\n")
	raGit(t, root, "add", "-A")
	raGit(t, root, "commit", "-q", "-m", "base")
	return dir, root
}

// crPublish previews and accepts slug's correction through the CLI and
// returns the receipt ID.
func crPublish(t *testing.T, dir, root, slug string) string {
	t.Helper()
	out, stderr, code := cbRun(t, dir, "feature", "patch", "correct-bindings", slug, "--json", "--path", root)
	plan, _ := raJSON(t, out)["plan_id"].(string)
	if code != 0 || !cbPlanID.MatchString(plan) {
		t.Fatalf("preview %s: %d %s\n%s", slug, code, stderr, out)
	}
	out, stderr, code = runCmdExit("feature", "patch", "correct-bindings", slug, "--json", "--path", root, "--accept", plan)
	m := raJSON(t, out)
	id, _ := m["receipt_id"].(string)
	if code != 0 || m["result"] != "accepted" || id == "" {
		t.Fatalf("accept %s: %d %s\n%s", slug, code, stderr, out)
	}
	return id
}

// crStatus reads one feature's binding_correction from status --json.
func crStatus(t *testing.T, dir, root, slug string) map[string]any {
	t.Helper()
	out, stderr, code := cbRun(t, dir, "status", "--json", "--path", root)
	if code != 0 {
		t.Fatalf("status: %d %s\n%s", code, stderr, out)
	}
	for _, f := range raJSON(t, out)["features"].([]any) {
		f := f.(map[string]any)
		if f["slug"] == slug {
			bc, _ := f["binding_correction"].(map[string]any)
			return bc
		}
	}
	t.Fatalf("status lacks %s:\n%s", slug, out)
	return nil
}

func crActive(t *testing.T, bc map[string]any, status, binding string) map[string]any {
	t.Helper()
	active, _ := bc["active"].(map[string]any)
	gotBinding, _ := active["binding"].(string)
	if bc["status"] != status || gotBinding != binding {
		t.Fatalf("want %s binding %q, got %+v", status, binding, bc)
	}
	return active
}

// crStripBlock removes the text block that starts at header: the
// header line and every following line indented by two spaces.
func crStripBlock(out, header string) (rest, block string) {
	lines := strings.SplitAfter(out, "\n")
	var keep, cut []string
	in := false
	for _, l := range lines {
		switch {
		case strings.HasPrefix(l, header):
			in = true
			cut = append(cut, l)
		case in && strings.HasPrefix(l, "  "):
			cut = append(cut, l)
		default:
			in = false
			keep = append(keep, l)
		}
	}
	return strings.Join(keep, ""), strings.Join(cut, "")
}

func crDropKey(v any, key string) (any, int) {
	n := 0
	switch x := v.(type) {
	case map[string]any:
		if _, ok := x[key]; ok {
			delete(x, key)
			n++
		}
		for k, e := range x {
			var m int
			x[k], m = crDropKey(e, key)
			n += m
		}
	case []any:
		for i, e := range x {
			var m int
			x[i], m = crDropKey(e, key)
			n += m
		}
	}
	return v, n
}

const (
	crStatusHeader = "Binding corrections (bindings rechecked; recorded proof not rechecked):"
	crDoctorHeader = "D2 binding corrections (informational; no finding, severity or exit code):"
)

type crOutput struct {
	out, stderr string
	code        int
}

// crReaders runs every reader surface under the zero-write check.
func crReaders(t *testing.T, dir, root string) map[string]crOutput {
	t.Helper()
	res := map[string]crOutput{}
	for name, args := range map[string][]string{
		"status":          {"status"},
		"status-json":     {"status", "--json"},
		"status-feature":  {"status", "demo"},
		"status-dag":      {"status", "--dag"},
		"status-dag-json": {"status", "--dag", "--json"},
		"doctor":          {"doctor"},
		"doctor-json":     {"doctor", "--json"},
		"doctor-d7":       {"doctor", "--check", "D7", "--json"},
		"deps":            {"feature", "deps", "demo"},
	} {
		out, stderr, code := cbRun(t, dir, append(args, "--path", root)...)
		res[name] = crOutput{out, stderr, code}
	}
	return res
}

// crAdditive proves C3-1/C3-7 for one workspace state: every reader's
// output with the correction slot present is its output with the slot
// moved out of the workspace plus only the annotation, with the same
// stderr and exit code. It returns the status --json annotation.
func crAdditive(t *testing.T, dir, root string) map[string]any {
	t.Helper()
	with := crReaders(t, dir, root)
	slot := crFeature(root, "demo", crSlotDir)
	aside := filepath.Join(dir, "slot-aside")
	if err := os.Rename(slot, aside); err != nil {
		t.Fatal(err)
	}
	without := crReaders(t, dir, root)
	if err := os.Rename(aside, slot); err != nil {
		t.Fatal(err)
	}
	for name, w := range with {
		wo := without[name]
		if w.code != wo.code || w.stderr != wo.stderr {
			t.Fatalf("%s: exit/stderr changed by the annotation: %d %q vs %d %q", name, w.code, w.stderr, wo.code, wo.stderr)
		}
		var rest, block string
		switch name {
		case "status", "status-feature":
			rest, block = crStripBlock(w.out, crStatusHeader)
		case "status-dag":
			rest, block = crStripBlock(w.out, crStatusHeader)
			rest = strings.TrimSuffix(rest, "\n\n") + "\n"
		case "doctor":
			rest, block = crStripBlock(w.out, crDoctorHeader)
		case "doctor-json":
			pre := strings.TrimSuffix(wo.out, "\n}\n")
			if !strings.HasPrefix(w.out, pre+",\n  \"binding_corrections\": [") || !strings.HasSuffix(w.out, "\n}\n") {
				t.Fatalf("doctor --json is not the unchanged report plus binding_corrections:\n%s\n---\n%s", wo.out, w.out)
			}
			rest, block = wo.out, w.out[len(pre):]
		case "doctor-d7":
			rest, block = w.out, "D7 alone does not annotate"
			if w.out != wo.out {
				t.Fatalf("doctor --check D7 changed:\n%s\n---\n%s", wo.out, w.out)
			}
		case "deps":
			if !strings.HasPrefix(w.out, wo.out+"\nBinding correction: ") {
				t.Fatalf("deps show is not the unchanged live view plus the correction views:\n%s\n---\n%s", wo.out, w.out)
			}
			rest, block = wo.out, w.out[len(wo.out):]
		case "status-json", "status-dag-json":
			var a, b any
			if err := json.Unmarshal([]byte(w.out), &a); err != nil {
				t.Fatal(err)
			}
			if err := json.Unmarshal([]byte(wo.out), &b); err != nil {
				t.Fatal(err)
			}
			a, n := crDropKey(a, "binding_correction")
			if _, m := crDropKey(b, "binding_correction"); n != 1 || m != 0 || !reflect.DeepEqual(a, b) {
				t.Fatalf("%s is not additive (%d/%d annotations):\n%s\n---\n%s", name, n, m, wo.out, w.out)
			}
			rest, block = wo.out, "json"
		}
		if rest != wo.out || block == "" {
			t.Fatalf("%s: output without the annotation differs or no annotation:\nwithout slot:\n%s\nwith slot:\n%s", name, wo.out, w.out)
		}
		if strings.Contains(w.out, "SECRET-BODY") {
			t.Fatalf("%s carries a file body", name)
		}
	}
	return crStatus(t, dir, root, "demo")
}

func TestCorrectionReadersProofNotRechecked(t *testing.T) {
	dir, root := cbFixture(t)
	id := crPublish(t, dir, root, "demo")
	bc := crAdditive(t, dir, root)
	active := crActive(t, bc, "proof-not-rechecked", "")
	if active["receipt_id"] != id || active["role"] != "active" || bc["manifest"].(map[string]any)["result"] != "loaded" {
		t.Fatalf("annotation %+v", bc)
	}
	rec := active["recorded"].(map[string]any)
	if scope, _ := rec["proof_scope"].([]any); len(scope) == 0 || rec["landing"].(map[string]any)["commit"] == "" {
		t.Fatalf("recorded %+v", rec)
	}
	if active["original"] == nil || active["prospective"] == nil {
		t.Fatalf("original/prospective missing: %+v", active)
	}
	after := crReaders(t, dir, root)
	for _, name := range []string{"status", "status-feature", "status-dag"} {
		if !strings.Contains(after[name].out, "demo: proof-not-rechecked (generation 1)") || !strings.Contains(after[name].out, "receipt "+id) {
			t.Fatalf("%s:\n%s", name, after[name].out)
		}
	}
	if !strings.Contains(after["doctor"].out, crDoctorHeader+"\n  demo: proof-not-rechecked") {
		t.Fatalf("doctor:\n%s", after["doctor"].out)
	}
	var doc map[string]any
	if err := json.Unmarshal([]byte(after["doctor-json"].out), &doc); err != nil {
		t.Fatal(err)
	}
	if bcs, _ := doc["binding_corrections"].([]any); len(bcs) != 1 || bcs[0].(map[string]any)["status"] != "proof-not-rechecked" {
		t.Fatalf("doctor json %+v", doc["binding_corrections"])
	}
	deps := after["deps"].out
	var scope []string
	for _, check := range rec["proof_scope"].([]any) {
		row := check.(map[string]any)
		scope = append(scope, row["name"].(string)+"="+row["result"].(string))
	}
	for _, want := range []string{"Binding correction: proof-not-rechecked (generation 1)", "receipt " + id,
		"recorded landing " + rec["landing"].(map[string]any)["commit"].(string), "not rechecked; proof scope: " + strings.Join(scope, ", "),
		"historical (original): 0 row(s)", "prospective: 0 parent(s)", "recomputed dependents (diagnostic): complete"} {
		if !strings.Contains(deps, want) {
			t.Fatalf("deps lacks %q:\n%s", want, deps)
		}
	}
}

func TestCorrectionReadersEmptySlotIsUnchanged(t *testing.T) {
	dir, root := cbFixture(t)
	before := crReaders(t, dir, root)
	if err := os.MkdirAll(crFeature(root, "demo", crSlotDir), 0o755); err != nil {
		t.Fatal(err)
	}
	after := crReaders(t, dir, root)
	if !reflect.DeepEqual(before, after) {
		t.Fatalf("an empty slot directory changed reader output:\n%+v\n---\n%+v", before, after)
	}
}

// TestCorrectionReadersFailuresAreInformational: stale, invalid and
// conflict receipts change no doctor finding or exit code and no
// status label, only the annotation.
func TestCorrectionReadersFailuresAreInformational(t *testing.T) {
	final := "demo/" + crSlotDir + "/1.json"
	for _, tc := range []struct {
		name, status, binding string
		mutate                func(t *testing.T, root string)
	}{
		{"stale recipe", "stale", "recipe", func(t *testing.T, root string) {
			p := crFeature(root, "demo", "artifacts/apply-recipe.json")
			spWrite(t, p, crRead(t, p)+" ")
		}},
		{"invalid envelope", "invalid", "", func(t *testing.T, root string) {
			spWrite(t, filepath.Join(root, ".tpatch/features", final), "{}\n")
		}},
		{"conflict mode", "conflict", "", func(t *testing.T, root string) {
			if err := os.Chmod(filepath.Join(root, ".tpatch/features", final), 0o600); err != nil {
				t.Fatal(err)
			}
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir, root := cbFixture(t)
			crPublish(t, dir, root, "demo")
			tc.mutate(t, root)
			crActive(t, crAdditive(t, dir, root), tc.status, tc.binding)
		})
	}
}

func TestCorrectionReadersDoctorFixLeavesReceipts(t *testing.T) {
	dir, root := cbFixture(t)
	crPublish(t, dir, root, "demo")
	p := crFeature(root, "demo", "artifacts/apply-recipe.json")
	spWrite(t, p, crRead(t, p)+" ")
	receipts := filepath.Join(root, ".tpatch/features/demo/artifacts/identity-receipts")
	local := filepath.Join(root, ".tpatch/local")
	before := cbTree(t, receipts)
	beforeLocal := cbTree(t, filepath.Dir(local))
	status := crRead(t, crFeature(root, "demo", "status.json"))
	_, stderr, code := runCmdExit("doctor", "--fix", "--path", root)
	if code == 2 {
		t.Fatalf("doctor --fix: %d %s", code, stderr)
	}
	if after := cbTree(t, receipts); !reflect.DeepEqual(before, after) {
		t.Fatalf("doctor --fix touched a receipt:\n%+v\n%+v", before, after)
	}
	for rel := range cbTree(t, filepath.Dir(local)) {
		if strings.HasPrefix(rel, "local") {
			if _, ok := beforeLocal[rel]; !ok {
				t.Fatalf("doctor --fix created %s", rel)
			}
		}
	}
	if got := crRead(t, crFeature(root, "demo", "status.json")); got != status {
		t.Fatalf("doctor --fix changed status.json (edges):\n%s", got)
	}
	crActive(t, crStatus(t, dir, root, "demo"), "stale", "recipe")
}

// TestCorrectionReadersDepsEditsMakeStale: feature deps add|remove stay
// graph writers with no new refusal; the next read reports stale.
func TestCorrectionReadersDepsEditsMakeStale(t *testing.T) {
	t.Run("add", func(t *testing.T) {
		dir, root := crWorkspace(t)
		crLand(t, root, "base", nil, false)
		crLand(t, root, "demo", nil, true)
		id := crPublish(t, dir, root, "demo")
		final := crRead(t, crFeature(root, "demo", crSlotDir+"/1.json"))
		if out, stderr, code := runCmdExit("feature", "deps", "demo", "add", "base:soft", "--path", root); code != 0 {
			t.Fatalf("deps add: %d %s\n%s", code, stderr, out)
		}
		active := crActive(t, crStatus(t, dir, root, "demo"), "stale", "depends_on")
		if active["receipt_id"] != id || crRead(t, crFeature(root, "demo", crSlotDir+"/1.json")) != final {
			t.Fatal("the receipt changed")
		}
	})
	t.Run("remove", func(t *testing.T) {
		dir, root := crWorkspace(t)
		crLand(t, root, "base", nil, false)
		crLand(t, root, "demo", []store.Dependency{{Slug: "base", Kind: store.DependencyKindHard}}, true)
		id := crPublish(t, dir, root, "demo")
		crActive(t, crStatus(t, dir, root, "demo"), "proof-not-rechecked", "")
		if out, stderr, code := runCmdExit("feature", "deps", "demo", "remove", "base", "--path", root); code != 0 {
			t.Fatalf("deps remove: %d %s\n%s", code, stderr, out)
		}
		if active := crActive(t, crStatus(t, dir, root, "demo"), "stale", "depends_on"); active["receipt_id"] != id {
			t.Fatal("the receipt changed")
		}
	})
}

// TestCorrectionReadersParentViews: deps show lists the subject's
// historical rows, prospective parents and recomputed dependents
// separately from the unchanged live view.
func TestCorrectionReadersParentViews(t *testing.T) {
	dir, root := crWorkspace(t)
	crLand(t, root, "base", nil, false)
	crLand(t, root, "demo", []store.Dependency{{Slug: "base", Kind: store.DependencyKindHard}}, true)
	crLand(t, root, "leaf", []store.Dependency{{Slug: "demo", Kind: store.DependencyKindSoft}}, false)
	id := crPublish(t, dir, root, "demo")
	out, stderr, code := cbRun(t, dir, "feature", "deps", "demo", "--path", root)
	if code != 0 {
		t.Fatalf("deps: %d %s", code, stderr)
	}
	for _, want := range []string{"  depends_on:\n    - base (hard)\n", "  dependents:\n    - leaf (soft)\n",
		"active " + crSlotDir, "receipt " + id, "historical (original): 1 row(s)\n      - base (hard) satisfied_by=none parent_generation=1",
		"prospective: 1 parent(s)\n      - base (hard) satisfied_by=none generation=1", "recomputed dependents (diagnostic): complete\n    - leaf ("} {
		if !strings.Contains(out, strings.ReplaceAll(want, "active "+crSlotDir, "active .tpatch/features/demo/"+crSlotDir)) {
			t.Fatalf("deps lacks %q:\n%s", want, out)
		}
	}
}

// crSlotImage snapshots every correction slot of slug (bytes and mode).
func crSlotImage(t *testing.T, root, slug string) string {
	t.Helper()
	var b strings.Builder
	entries, err := os.ReadDir(crFeature(root, slug, crSlotDir))
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		info, err := os.Lstat(crFeature(root, slug, crSlotDir+"/"+e.Name()))
		if err != nil {
			t.Fatal(err)
		}
		b.WriteString(e.Name() + " " + info.Mode().String() + " " + cbSHA(crRead(t, crFeature(root, slug, crSlotDir+"/"+e.Name()))) + "\n")
	}
	return b.String()
}

// TestCorrectionReadersRemove pins remove and --cascade against
// correction receipts (ADR-024 A5).
func TestCorrectionReadersRemove(t *testing.T) {
	setup := func(t *testing.T) (dir, root, id string) {
		dir, root = crWorkspace(t)
		crLand(t, root, "base", nil, false)
		crLand(t, root, "demo", []store.Dependency{{Slug: "base", Kind: store.DependencyKindHard}}, true)
		crLand(t, root, "leaf", []store.Dependency{{Slug: "demo", Kind: store.DependencyKindSoft}}, false)
		id = crPublish(t, dir, root, "demo")
		return dir, root, id
	}
	t.Run("referenced parent refused while the DAG gate is on", func(t *testing.T) {
		dir, root, _ := setup(t)
		_, stderr, code := cbRun(t, dir, "remove", "--force", "base", "--path", root)
		if code == 0 || !strings.Contains(stderr, "dependent") {
			t.Fatalf("remove base: %d %s", code, stderr)
		}
		crActive(t, crStatus(t, dir, root, "demo"), "proof-not-rechecked", "")
	})
	t.Run("referenced parent removed leaves the child receipt stale", func(t *testing.T) {
		dir, root, id := setup(t)
		spWrite(t, filepath.Join(root, ".tpatch/config.yaml"), "features_dependencies: false\n")
		image := crSlotImage(t, root, "demo")
		if _, stderr, code := runCmdExit("remove", "--force", "base", "--path", root); code != 0 {
			t.Fatalf("remove base: %d %s", code, stderr)
		}
		if got := crSlotImage(t, root, "demo"); got != image {
			t.Fatalf("child receipt changed:\n%s\n%s", image, got)
		}
		if active := crActive(t, crStatus(t, dir, root, "demo"), "stale", "parent:base"); active["receipt_id"] != id {
			t.Fatal("the child's receipt ID changed")
		}
	})
	t.Run("dependent removed changes only the dependents diagnostic", func(t *testing.T) {
		dir, root, id := setup(t)
		image := crSlotImage(t, root, "demo")
		depsBefore, _, _ := cbRun(t, dir, "feature", "deps", "demo", "--path", root)
		if _, stderr, code := runCmdExit("remove", "--force", "leaf", "--path", root); code != 0 {
			t.Fatalf("remove leaf: %d %s", code, stderr)
		}
		depsAfter, _, _ := cbRun(t, dir, "feature", "deps", "demo", "--path", root)
		if crSlotImage(t, root, "demo") != image {
			t.Fatal("the receipt changed")
		}
		if active := crActive(t, crStatus(t, dir, root, "demo"), "proof-not-rechecked", ""); active["receipt_id"] != id {
			t.Fatal("receipt ID changed")
		}
		want := strings.Replace(depsBefore, "  dependents:\n    - leaf (soft)\n", "  dependents: (none)\n", 1)
		want = strings.Replace(want, "recomputed dependents (diagnostic): complete\n    - leaf (", "recomputed dependents (diagnostic): complete\nX", 1)
		if i := strings.Index(want, "\nX"); i < 0 || !strings.HasPrefix(depsAfter, want[:i+1]) || depsAfter == depsBefore {
			t.Fatalf("deps changed beyond the dependents:\nbefore:\n%s\nafter:\n%s", depsBefore, depsAfter)
		}
	})
	t.Run("owner removed deletes its final", func(t *testing.T) {
		_, root, _ := setup(t)
		spWrite(t, filepath.Join(root, ".tpatch/config.yaml"), "features_dependencies: false\n")
		if _, stderr, code := runCmdExit("remove", "--force", "demo", "--path", root); code != 0 {
			t.Fatalf("remove demo: %d %s", code, stderr)
		}
		if _, err := os.Lstat(crFeature(root, "demo", "")); !os.IsNotExist(err) {
			t.Fatalf("owner survived: %v", err)
		}
	})
	t.Run("cascade removes the owner's final with the set", func(t *testing.T) {
		_, root, _ := setup(t)
		if _, stderr, code := runCmdExit("remove", "--cascade", "--force", "base", "--path", root); code != 0 {
			t.Fatalf("cascade: %d %s", code, stderr)
		}
		for _, slug := range []string{"base", "demo", "leaf"} {
			if _, err := os.Lstat(crFeature(root, slug, "")); !os.IsNotExist(err) {
				t.Fatalf("%s survived: %v", slug, err)
			}
		}
	})
}

// TestCorrectionReadersRemovePendingLane: remove and --cascade refuse
// pending correction-lane work anywhere in the removal set, before and
// after the confirmation prompt, without touching any member.
func TestCorrectionReadersRemovePendingLane(t *testing.T) {
	for _, tc := range []struct {
		name, lane string
		args       []string
		prompt     bool
	}{
		{"remove owner lane", "demo", []string{"remove", "--force", "leaf"}, false},
		{"remove member lane", "leaf", []string{"remove", "--force", "leaf"}, false},
		{"cascade dependent lane", "leaf", []string{"remove", "--cascade", "--force", "demo"}, false},
		{"remove lane during prompt", "leaf", []string{"remove", "leaf"}, true},
		{"cascade lane during prompt", "leaf", []string{"remove", "--cascade", "demo"}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir, root := crWorkspace(t)
			crLand(t, root, "base", nil, false)
			crLand(t, root, "demo", []store.Dependency{{Slug: "base", Kind: store.DependencyKindHard}}, true)
			crLand(t, root, "leaf", []store.Dependency{{Slug: "demo", Kind: store.DependencyKindSoft}}, false)
			crPublish(t, dir, root, "demo")
			journal := filepath.Join(root, ".tpatch/local/identity-receipts", tc.lane, "binding-correction", "journal.json")
			var code int
			var stderr string
			if tc.prompt {
				before := cbTree(t, filepath.Join(root, ".tpatch/features"))
				in := &crLaneOnRead{t: t, journal: journal}
				var errBuf bytes.Buffer
				cmd := buildRootCmd()
				cmd.SetIn(in)
				cmd.SetOut(&errBuf)
				cmd.SetErr(&errBuf)
				cmd.SetArgs(append(tc.args, "--path", root))
				err := cmd.Execute()
				if err != nil {
					stderr = err.Error()
				}
				code = exitCodeFor(err)
				if !in.done {
					t.Fatal("never prompted; the post-prompt recheck was not exercised")
				}
				if after := cbTree(t, filepath.Join(root, ".tpatch/features")); !reflect.DeepEqual(before, after) {
					t.Fatal("a member was touched despite pending work")
				}
			} else {
				spWrite(t, journal, "{}")
				_, stderr, code = cbRun(t, dir, append(tc.args, "--path", root)...)
			}
			if code != recipereceipt.ExitPolicy || !strings.Contains(stderr, "recovery-required") {
				t.Fatalf("%v: %d %s", tc.args, code, stderr)
			}
		})
	}
}

type crLaneOnRead struct {
	t       *testing.T
	journal string
	done    bool
}

func (r *crLaneOnRead) Read(p []byte) (int, error) {
	if r.done {
		return 0, os.ErrClosed
	}
	r.done = true
	spWrite(r.t, r.journal, "{}")
	return copy(p, "y\n"), nil
}

// TestCorrectionReadersEditRefusesEveryGeneration: edit refuses every
// correction generation slot and its aliases before any editor starts.
func TestCorrectionReadersEditRefusesEveryGeneration(t *testing.T) {
	dir, root := crWorkspace(t)
	crLand(t, root, "demo", nil, true)
	crPublish(t, dir, root, "demo")
	crLand(t, root, "demo", nil, true)
	crPublish(t, dir, root, "demo")
	fd := crFeature(root, "demo", "")
	if err := os.Symlink(filepath.FromSlash(crSlotDir+"/1.json"), filepath.Join(fd, "link.md")); err != nil {
		t.Fatal(err)
	}
	if err := os.Link(filepath.Join(fd, filepath.FromSlash(crSlotDir+"/2.json")), filepath.Join(fd, "artifacts", "hard.md")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.FromSlash("identity-receipts/same-byte-binding-correction"), filepath.Join(fd, "artifacts", "alias")); err != nil {
		t.Fatal(err)
	}
	for _, artifact := range []string{
		crSlotDir + "/1.json", crSlotDir + "/2.json",
		"identity-receipts/same-byte-binding-correction/2.json",
		"artifacts/./identity-receipts/manual-recipe-acceptance/../same-byte-binding-correction/1.json",
		"link.md", "artifacts/hard.md", "artifacts/alias/2.json", crSlotDir, "artifacts/identity-receipts",
	} {
		t.Run(artifact, func(t *testing.T) {
			marker := spEditor(t)
			_, stderr, code := cbRun(t, dir, "edit", "--path", root, "demo", artifact)
			if code != recipereceipt.ExitPolicy || !strings.Contains(stderr, recipereceipt.CodeSlotProtected) {
				t.Fatalf("edit %s: %d %s", artifact, code, stderr)
			}
			if _, err := os.Stat(marker); !os.IsNotExist(err) {
				t.Fatalf("editor launched for %s", artifact)
			}
		})
	}
	// The hard link is an unaccounted link on the active final, which
	// the reader reports as receiptpub's conflict; removing it restores
	// the binding-only read.
	if active := crActive(t, crStatus(t, dir, root, "demo"), "conflict", ""); active["reason"] != "unaccounted-links" {
		t.Fatalf("hard-linked final: %+v", active)
	}
	if err := os.Remove(filepath.Join(fd, "artifacts", "hard.md")); err != nil {
		t.Fatal(err)
	}
	crActive(t, crStatus(t, dir, root, "demo"), "proof-not-rechecked", "")
}
