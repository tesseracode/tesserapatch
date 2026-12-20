package bindingcorrect

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"strings"
	"unicode/utf8"

	rr "github.com/tesseracode/tesserapatch/internal/recipereceipt"
	"github.com/tesseracode/tesserapatch/internal/store"
)

type PinnedRequest struct {
	Path, Pin, Child, Old, Replacement, Statement, Accept string
	Check                                                 bool
}

type pinnedNode struct {
	Feature, ManifestSHA256, GenerationID, PatchSHA256, RecipeSHA256 string
	Generation                                                       int
	Landing, Predecessor, PredecessorTree, BlobSetSHA256             string
	HistoricalRows                                                   []store.GenerationDependency
	PriorBlockedUpstream                                             string `json:",omitempty"`
}

type pinnedProof struct {
	Schema, Pin, Child, Old, Replacement, Statement string
	OldManifestSHA256                               string
	DeclaredBase, ProducerBase                      rr.CommitInfo
	Nodes                                           []pinnedNode
	SharedPaths                                     []string
}

type PinnedResult struct {
	Verdict string      `json:"verdict"`
	Plan    string      `json:"plan_id"`
	Proof   pinnedProof `json:"proof"`
}

// PinnedBinding attests a single explicitly reviewed substitution in an
// immutable release tree. No workspace or historical verifier reads its slot.
func PinnedBinding(q PinnedRequest) (*PinnedResult, error) {
	return pinnedBindingWithBudget(q, rr.NewBudget())
}

func pinnedBindingWithBudget(q PinnedRequest, budget *rr.Budget) (*PinnedResult, error) {
	accept, check := q.Accept, q.Check
	if check && accept != "" {
		return nil, fmt.Errorf("distinct child, old parent, successor and a bounded review statement required")
	}
	q.Accept, q.Check = "", false
	built, err := buildPinnedProof(q, budget)
	if err != nil {
		return nil, err
	}
	id := store.SHA256HexBytes(built.image)
	if accept != "" && accept != id {
		return nil, fmt.Errorf("stale or incorrect plan ID")
	}
	fresh, err := rr.OpenRepo(built.root)
	if err != nil {
		return nil, err
	}
	if err = fresh.CheckHistory(); err != nil {
		return nil, err
	}
	found, err := fresh.PinnedSlot(q.Pin, q.Child, built.image, accept != "")
	if err != nil {
		return nil, err
	}
	if now, err := built.repo.HeadCommit(); err != nil || now != q.Pin {
		return nil, fmt.Errorf("HEAD changed; recheck the requested pin")
	}
	if check && !found {
		return nil, fmt.Errorf("no accepted receipt for this exact pin and child")
	}
	verdict := "preview"
	if found {
		verdict = "accepted-pinned-binding"
	}
	return &PinnedResult{verdict, id, built.proof}, nil
}

type pinnedCapture struct {
	root     string
	repo     *rr.Repo
	proof    pinnedProof
	image    []byte
	original store.GenerationDependency
}

type pinnedEvidenceError struct {
	message string
	issues  []issue
	cause   error
}

func (e *pinnedEvidenceError) Error() string { return e.message }
func (e *pinnedEvidenceError) Unwrap() error { return e.cause }

func buildPinnedProof(q PinnedRequest, budget *rr.Budget) (*pinnedCapture, error) {
	if q.Check || q.Accept != "" || !budget.HasDefaultFileLimit() {
		return nil, fmt.Errorf("structural capture requires a default-limit budget and no slot operation")
	}
	for _, s := range []string{q.Child, q.Old, q.Replacement} {
		if _, err := rr.CanonicalSlug(s); err != nil {
			return nil, err
		}
	}
	if q.Child == q.Old || q.Child == q.Replacement || q.Old == q.Replacement ||
		strings.TrimSpace(q.Statement) == "" || len(q.Statement) > 4096 || !utf8.ValidString(q.Statement) {
		return nil, fmt.Errorf("distinct child, old parent, successor and a bounded review statement required")
	}
	root, err := filepath.Abs(q.Path)
	if err != nil {
		return nil, err
	}
	repo, err := rr.OpenRepo(root)
	if err != nil {
		return nil, err
	}
	if !hostSupported {
		return nil, fmt.Errorf("pinned binding is supported on macOS and Linux only")
	}
	if err = repo.CheckHistory(); err != nil {
		return nil, err
	}
	head, err := repo.HeadCommit()
	if err != nil {
		return nil, err
	}
	if head != q.Pin {
		return nil, fmt.Errorf("HEAD does not match the reviewed pin")
	}
	proof := pinnedProof{Schema: "tpatch/pinned-hard-binding/v1", Pin: head, Child: q.Child, Old: q.Old, Replacement: q.Replacement, Statement: q.Statement}
	c := &capture{repo: repo, root: root, head: head, budget: budget}
	a := assessment{c: c, slug: q.Child}
	// The entire closure shares the caller's proof allowance.
	start := func(slug string) (*evidence, error) {
		c.pinned, err = repo.NewCommittedReader(head, c.budget)
		if err != nil {
			return nil, err
		}
		ev := &evidence{slug: slug, subject: true, budget: c.budget, checks: map[string]string{}}
		if !a.loadStatus(ev) || !a.loadManifest(ev) || len(ev.issues) > 0 || a.fatal != nil {
			return nil, &pinnedEvidenceError{fmt.Sprintf("%s: incomplete status or manifest: %v %v", slug, ev.issues, a.fatal), ev.issues, a.fatal}
		}
		if ev.entry.GenerationID != ev.recomputed {
			return nil, fmt.Errorf("%s: generation ID mismatch", slug)
		}
		return ev, nil
	}
	old, err := start(q.Old)
	if err != nil {
		return nil, err
	}
	if enabled, err := a.dagEnabled(); err != nil || !enabled {
		return nil, &pinnedEvidenceError{message: fmt.Sprintf("pin requires enabled feature dependencies: %v", err), cause: err}
	}
	proof.OldManifestSHA256 = old.subj.Manifest.SHA256
	proof.DeclaredBase, err = repo.ReadCommit(old.entry.BaseCommit, c.budget)
	if err != nil {
		return nil, err
	}
	proof.ProducerBase, err = repo.ReadCommit(old.status.Apply.BaseCommit, c.budget)
	if err != nil {
		return nil, err
	}
	if proof.DeclaredBase.Tree == proof.ProducerBase.Tree {
		return nil, fmt.Errorf("old parent has no divergent base trees")
	}
	original := store.GenerationDependency{Slug: q.Old, Kind: store.DependencyKindHard,
		ParentGeneration: old.entry.Generation, ParentPatchSHA256: old.entry.PatchSHA256, ParentRecipeSHA256: old.entry.RecipeSHA256}
	seen := map[string]bool{}
	proved := map[string]pinnedNode{}
	var successorPaths []string
	var visit func(string) (pinnedNode, error)
	visit = func(slug string) (pinnedNode, error) {
		var n pinnedNode
		if v, ok := proved[slug]; ok {
			return v, nil
		}
		if !canonical(slug) || slug == q.Old || seen[slug] || len(seen) >= 16 {
			return n, fmt.Errorf("invalid, cyclic or oversized hard closure at %s", slug)
		}
		seen[slug] = true
		ev, err := start(slug)
		if err != nil {
			return n, err
		}
		if !supersederHealthy(ev.status) {
			up := ev.status.Reconcile.UpstreamCommit
			if slug == q.Child || slug == q.Replacement || ev.status.State != store.StateApplied || ev.status.Reconcile.Outcome != store.ReconcileBlocked || !isFullOID(up, repo.OIDLength()) || !isFullOID(ev.entry.BaseCommit, repo.OIDLength()) || up == ev.entry.BaseCommit {
				return n, fmt.Errorf("%s is not active and healthy", slug)
			}
			if ok, err := repo.IsAncestor(up, ev.entry.BaseCommit); err != nil || !ok {
				return n, &pinnedEvidenceError{message: fmt.Sprintf("%s: blocked reconcile target not strictly older than proved baseline", slug), cause: err}
			}
		}
		a.loadPatch(ev)
		a.loadRecipe(ev)
		a.loadBase(ev)
		if a.fatal == nil && len(ev.issues) == 0 && ev.patchOK && ev.baseOK && ev.vrec != nil && a.selectLanding(ev) {
			a.proveLanding(ev)
		}
		if a.fatal != nil || !ev.proved() || ev.recipeSHA != ev.entry.RecipeSHA256 {
			return n, &pinnedEvidenceError{fmt.Sprintf("%s: landing/recipe not proved: %v %v", slug, ev.issues, a.fatal), ev.issues, a.fatal}
		}
		if slug == q.Child {
			present, detail, err := repo.PatchPresentAt(ev.patch, head+"^{tree}")
			if err != nil || !present {
				return n, &pinnedEvidenceError{message: fmt.Sprintf("child patch not present at pin: %s %v", detail, err), cause: err}
			}
		}
		n = pinnedNode{Feature: slug, ManifestSHA256: ev.subj.Manifest.SHA256, GenerationID: ev.recomputed, Generation: ev.entry.Generation, PatchSHA256: ev.entry.PatchSHA256, RecipeSHA256: ev.recipeSHA, Landing: ev.landing.OID, Predecessor: ev.parent, PredecessorTree: ev.parentTree, BlobSetSHA256: ev.blobSetSHA, HistoricalRows: ev.entry.Dependencies}
		if !supersederHealthy(ev.status) {
			n.PriorBlockedUpstream = ev.status.Reconcile.UpstreamCommit
		}
		if slug == q.Replacement {
			successorPaths = ev.paths
		}
		rows := map[string]store.GenerationDependency{}
		for _, d := range ev.entry.Dependencies {
			if d.Kind == store.DependencyKindHard {
				if _, ok := rows[d.Slug]; ok {
					return n, fmt.Errorf("%s: duplicate hard row", slug)
				}
				rows[d.Slug] = d
			}
		}
		substituted, declared := false, false
		for _, d := range ev.status.DependsOn {
			if d.Kind == store.DependencyKindSupersedes && d.Slug == q.Old {
				declared = true
			}
			if d.Kind != store.DependencyKindHard {
				continue
			}
			row, ok := rows[d.Slug]
			if !ok {
				return n, fmt.Errorf("%s: unrecorded hard edge %s", slug, d.Slug)
			}
			if d.SatisfiedBy != "" || row.SatisfiedBy != "" || row.SatisfiedPatchID != "" {
				return n, fmt.Errorf("%s: indirect satisfaction unsupported for %s", slug, d.Slug)
			}
			delete(rows, d.Slug)
			next := d.Slug
			if slug == q.Child && next == q.Old {
				if row != original {
					return n, fmt.Errorf("original hard row does not match old generation")
				}
				next = q.Replacement
				substituted = true
			}
			parent, err := visit(next)
			if err != nil {
				return n, err
			}
			if next == d.Slug && (row.ParentGeneration != parent.Generation || row.ParentPatchSHA256 != parent.PatchSHA256 || row.ParentRecipeSHA256 != parent.RecipeSHA256) {
				return n, fmt.Errorf("%s: hard row does not match proved %s generation", slug, next)
			}
			ok, err = repo.IsAncestor(parent.Landing, n.Predecessor)
			if err != nil || !ok {
				return n, &pinnedEvidenceError{message: fmt.Sprintf("%s: %s not landed before dependent: %v", slug, next, err), cause: err}
			}
			if next != d.Slug {
				// Require actual product continuity across the substituted edge:
				// a successor postimage used as a child preimage, and the child's
				// resulting bytes and mode still present at the pin.
				var readers []*rr.CommittedReader
				for _, commit := range []string{parent.Landing, n.Predecessor, n.Landing, head} {
					r, err := repo.NewCommittedReader(commit, ev.budget)
					if err != nil {
						return n, err
					}
					readers = append(readers, r)
				}
				for _, path := range ev.paths {
					if !contains(successorPaths, path) {
						continue
					}
					var entries []rr.CommittedEntry
					for _, r := range readers {
						e, err := r.Lookup(path, 0, false)
						if err != nil {
							return n, err
						}
						entries = append(entries, e)
					}
					x, y, z, w := entries[0], entries[1], entries[2], entries[3]
					if x.Kind == rr.EntryBlob && z.Kind == rr.EntryBlob && x.OID == y.OID && x.Mode == y.Mode && z.OID == w.OID && z.Mode == w.Mode && (x.OID != z.OID || x.Mode != z.Mode) {
						proof.SharedPaths = append(proof.SharedPaths, path)
					}
				}
				if len(proof.SharedPaths) == 0 {
					return n, fmt.Errorf("no surviving successor-to-child product path witness")
				}
			}
		}
		if len(rows) != 0 || slug == q.Child && !substituted || slug == q.Replacement && !declared {
			return n, fmt.Errorf("%s: missing or inconsistent substitution evidence", slug)
		}
		proved[slug] = n
		proof.Nodes = append(proof.Nodes, n)
		return n, nil
	}
	if _, err = visit(q.Child); err != nil {
		return nil, err
	}
	image, err := json.Marshal(proof)
	if err != nil {
		return nil, err
	}
	if len(image) == 0 || len(image) > rr.MaxReceiptFileBytes {
		return nil, fmt.Errorf("invalid pinned receipt")
	}
	return &pinnedCapture{root: root, repo: repo, proof: proof, image: image, original: original}, nil
}
