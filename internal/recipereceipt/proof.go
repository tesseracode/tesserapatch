package recipereceipt

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"sort"
	"strings"
)

const (
	modeRegular    = "100644"
	modeExecutable = "100755"
)

type nodeKind uint8

const (
	nodeAbsent nodeKind = iota
	nodeFile
	nodeDir
	// nodeBlocked: a regular-file ancestor makes the path unanswerable
	// as a literal lookup (never absence).
	nodeBlocked
)

type simNode struct {
	kind    nodeKind
	gitMode string // files: modeRegular or modeExecutable
	blob    string // files at B: blob OID, until the overlay replaces it
	tree    string // directories at B
	data    []byte // files in the overlay
}

// SimEntry is one overlay result of the ordered simulation: a created
// directory or a file whose bytes or presence changed relative to B.
type SimEntry struct {
	Path    string
	Dir     bool
	Content []byte
	GitMode string
}

// ProofResult is a successful literal proof at B.
type ProofResult struct {
	Base  string
	Gates []GateResult // one per operation, in order
	Final []SimEntry   // overlay after the last operation, sorted by path
}

type prover struct {
	repo    *Repo
	root    string // B's root tree
	budget  *Budget
	trees   map[string]*treeIndex
	blobs   map[string][]byte
	typed   map[string]bool     // blob OIDs whose type and presence were checked
	atB     map[string]simNode  // memoized literal lookups at B
	overlay map[string]*simNode // simulated changes
}

// Prove runs A7.2 steps 5–7 at the validated base (ladder row 7, after
// OpenRepo, ValidateRecipe, slice 1b's binding row and ValidateBase):
// every gate is compared against the initial B first; then the whole
// recipe is simulated in order with the released executor's semantics
// (not dry-run's missing-parent rejection). Object reads and produced
// images are charged to the recipe's shared Budget.
//
// A successful proof is about repository-relative paths only. It does
// not show that a target is representable on the host: slice 1b must
// check len(root)+1+len(path) for every target against the host's path
// limit (macOS PATH_MAX is 1024 bytes including the NUL; Windows
// MAX_PATH) before it reports any target compatible. See
// MaxRelativePathBytes.
func (v *ValidatedBase) Prove() (*ProofResult, error) {
	recipe := v.recipe.recipe
	if err := recipe.validateShape(); err != nil {
		return nil, err
	}
	p := &prover{
		repo: v.repo, root: v.tree, budget: v.recipe.budget,
		trees: map[string]*treeIndex{}, blobs: map[string][]byte{}, typed: map[string]bool{},
		atB: map[string]simNode{}, overlay: map[string]*simNode{},
	}
	gates := make([]GateResult, len(recipe.Operations))
	for i, op := range recipe.Operations {
		g, err := p.gate(i+1, op)
		if err != nil {
			return nil, err
		}
		gates[i] = g
	}
	for i, op := range recipe.Operations {
		if err := p.execute(i+1, op); err != nil {
			return nil, err
		}
	}
	return &ProofResult{Base: v.base, Gates: gates, Final: p.final()}, nil
}

func (r *Recipe) validateShape() error {
	for i, op := range r.Operations {
		if err := checkOperationForm(i+1, op); err != nil {
			return err
		}
	}
	if err := checkRecipePaths(r.Operations); err != nil {
		return err
	}
	for i, op := range r.Operations {
		if op.PreimageHash != nil && (op.Type != OpWriteFile || (*op.PreimageHash != "" && !validGate(*op.PreimageHash))) {
			return refuseOp(CodeGateMalformed, i+1, "preimage_hash", "malformed gate")
		}
	}
	return nil
}

// treeIndex is one verified, strictly parsed directory at B with the
// facts the distinctness rule needs.
type treeIndex struct {
	byName    map[string]treeEntry
	folds     map[string][]string // ASCII-lowered name -> names
	ambiguous string              // first entry outside the provable domain
	shortKeys map[string]string   // sibling short-name keys -> name
}

func (p *prover) tree(oid string) (*treeIndex, error) {
	if t, ok := p.trees[oid]; ok {
		return t, nil
	}
	data, err := p.repo.readObject(CodeProofUnsupported, oid, "tree", p.budget)
	if err != nil {
		return nil, err
	}
	entries, err := p.repo.parseTree(oid, data)
	if err != nil {
		return nil, err
	}
	t := &treeIndex{byName: map[string]treeEntry{}, folds: map[string][]string{}, shortKeys: map[string]string{}}
	for _, e := range entries {
		t.byName[e.name] = e
		if t.ambiguous == "" && componentProblem(e.name) != "" {
			t.ambiguous = e.name
		}
		lower := asciiLower(e.name)
		t.folds[lower] = append(t.folds[lower], e.name)
		for _, k := range shortNameKeys(e.name) {
			t.shortKeys[k] = e.name
		}
	}
	p.trees[oid] = t
	return t, nil
}

// distinct reports the first sibling that is not provably a different
// host name from want, the component being looked up.
//
// A7.2 "Path domain for new proofs" admits printable ASCII segments only
// and requires rejecting case-fold/short-name collisions and any
// ambiguous resolution in affected directories. Supported checkouts
// include APFS/HFS+ (case-insensitive with Unicode case folding,
// normalization and ignorable code points), case-sensitive Linux and
// NTFS (case-insensitive, trailing dot/space stripping, 8.3 short
// names). Rather than ship Unicode tables (zero-dependency policy), a
// sibling counts as distinct only when that is provable on all of them:
// it is itself in the admitted ASCII component domain (so no folding,
// normalization or stripping applies), its ASCII case fold differs from
// want's, and neither name is a plausible 8.3 short name compatible
// with the other. Any other sibling makes the lookup unsupported, even
// when want itself is absent: absence cannot then be proved.
func (t *treeIndex) distinct(want string) string {
	if t.ambiguous != "" {
		return t.ambiguous
	}
	for _, name := range t.folds[asciiLower(want)] {
		if name != want {
			return name
		}
	}
	for _, k := range aliasKeys(want) {
		if name, ok := t.shortKeys[k]; ok && name != want {
			return name
		}
	}
	if len(shortNameKeys(want)) > 0 { // unreachable after the recipe domain check
		for name := range t.byName {
			if name == want {
				continue
			}
			for _, k := range aliasKeys(name) {
				for _, s := range shortNameKeys(want) {
					if k == s {
						return name
					}
				}
			}
		}
	}
	return ""
}

func (p *prover) blob(oid string) ([]byte, error) {
	if data, ok := p.blobs[oid]; ok {
		return data, nil
	}
	data, err := p.repo.readObject(CodeProofUnsupported, oid, "blob", p.budget)
	if err != nil {
		return nil, err
	}
	p.blobs[oid] = data
	p.typed[oid] = true
	return data, nil
}

// lookupB resolves a literal path in B's trees. Every directory it
// consults is read in full and verified, every component must resolve
// unambiguously, and every entry it returns has its object type and
// local availability verified. Only a name missing from a complete,
// unambiguous listing of a real tree is absence.
func (p *prover) lookupB(op int, path string) (simNode, error) {
	if n, ok := p.atB[path]; ok {
		return n, nil
	}
	parentTree, name := p.root, path
	if i := strings.LastIndexByte(path, '/'); i >= 0 {
		parent, err := p.lookupB(op, path[:i])
		if err != nil {
			return simNode{}, err
		}
		switch parent.kind {
		case nodeDir:
			parentTree, name = parent.tree, path[i+1:]
		case nodeAbsent:
			p.atB[path] = parent
			return parent, nil
		default:
			p.atB[path] = simNode{kind: nodeBlocked}
			return simNode{kind: nodeBlocked}, nil
		}
	}
	t, err := p.tree(parentTree)
	if err != nil {
		return simNode{}, withOp(err, op)
	}
	if other := t.distinct(name); other != "" {
		return simNode{}, refuseOp(CodeProofUnsupported, op, "path", "%q is not provably distinct from %q at B", other, path)
	}
	e, ok := t.byName[name]
	var n simNode
	switch {
	case !ok:
		n = simNode{kind: nodeAbsent}
	case e.mode == rawModeTree:
		if _, err := p.tree(e.oid); err != nil {
			return simNode{}, withOp(err, op)
		}
		n = simNode{kind: nodeDir, tree: e.oid}
	case e.mode == modeRegular || e.mode == modeExecutable:
		if !p.typed[e.oid] {
			typ, err := p.repo.objectType(CodeProofUnsupported, e.oid)
			if err != nil {
				return simNode{}, withOp(err, op)
			}
			if typ != "blob" {
				return simNode{}, refuseOp(CodeProofUnsupported, op, "path", "%s points at a %s, not a blob", path, typ)
			}
			p.typed[e.oid] = true
		}
		n = simNode{kind: nodeFile, gitMode: e.mode, blob: e.oid}
	default:
		return simNode{}, refuseOp(CodeProofUnsupported, op, "path", "%s is mode %s at B (no symlink or gitlink)", path, e.mode)
	}
	p.atB[path] = n
	return n, nil
}

// gate compares one operation's gate against the initial B.
func (p *prover) gate(op int, o Operation) (GateResult, error) {
	if o.Type != OpWriteFile {
		return GateResult{Kind: GateNotWriteFile}, nil
	}
	if o.PreimageHash == nil {
		return GateResult{Kind: GateUngated}, nil
	}
	n, err := p.lookupB(op, o.Path)
	if err != nil {
		return GateResult{}, err
	}
	if n.kind == nodeBlocked {
		return GateResult{}, refuseOp(CodeProofUnsupported, op, "path", "non-tree ancestor at B")
	}
	want := *o.PreimageHash
	if want == "" {
		if n.kind != nodeAbsent {
			return GateResult{}, refuseOp(CodeGateDisagrees, op, "preimage_hash", "empty gate but %s is present at B", o.Path)
		}
		return GateResult{Kind: GateAbsent}, nil
	}
	if n.kind != nodeFile {
		return GateResult{}, refuseOp(CodeGateDisagrees, op, "preimage_hash", "%s is not a regular file at B", o.Path)
	}
	data, err := p.blob(n.blob)
	if err != nil {
		return GateResult{}, withOp(err, op)
	}
	sum := sha256.Sum256(data)
	got := hex.EncodeToString(sum[:])
	if preimagePrefix+got != want {
		return GateResult{}, refuseOp(CodeGateDisagrees, op, "preimage_hash", "B has sha256:%s", got)
	}
	return GateResult{Kind: GateSHA256Match, SHA256: got, Blob: n.blob, GitMode: n.gitMode}, nil
}

// state is the simulated node at path; callers walk ancestors first.
func (p *prover) state(op int, path string) (simNode, error) {
	if n, ok := p.overlay[path]; ok {
		return *n, nil
	}
	return p.lookupB(op, path)
}

// parents walks path's ancestors root-first. With create, a missing
// directory is created (os.MkdirAll); otherwise it fails like open(2).
func (p *prover) parents(op int, path string, create bool) error {
	for i := 0; i < len(path); i++ {
		if path[i] != '/' {
			continue
		}
		dir := path[:i]
		st, err := p.state(op, dir)
		if err != nil {
			return err
		}
		switch st.kind {
		case nodeDir:
		case nodeAbsent:
			if !create {
				return refuseOp(CodeProofFailed, op, "path", "parent %s does not exist", dir)
			}
			p.overlay[dir] = &simNode{kind: nodeDir}
		default:
			return refuseOp(CodeProofFailed, op, "path", "parent %s is not a directory", dir)
		}
	}
	return nil
}

func (p *prover) content(op int, n simNode) ([]byte, error) {
	if n.blob == "" {
		return n.data, nil
	}
	data, err := p.blob(n.blob)
	return data, withOp(err, op)
}

// produce reserves a file image's size against the per-file cap and the
// shared budget before build constructs it.
func (p *prover) produce(op int, path, mode string, size int64, build func() []byte) error {
	if size > p.budget.fileLimit() {
		return refuseOp(CodeLimitExceeded, op, "path", "produced file is %d bytes, cap %d", size, p.budget.fileLimit())
	}
	if err := p.budget.Charge(size); err != nil {
		return withOp(err, op)
	}
	p.overlay[path] = &simNode{kind: nodeFile, gitMode: mode, data: build()}
	return nil
}

// execute applies one operation to the overlay with the released
// executeOperation semantics (internal/workflow/recipe.go).
func (p *prover) execute(op int, o Operation) error {
	create := o.Type == OpWriteFile || o.Type == OpEnsureDirectory
	if err := p.parents(op, o.Path, create); err != nil {
		return err
	}
	n, err := p.state(op, o.Path)
	if err != nil {
		return err
	}
	if n.kind == nodeBlocked {
		return refuseOp(CodeProofFailed, op, "path", "%s has a non-directory ancestor", o.Path)
	}
	switch o.Type {
	case OpEnsureDirectory:
		switch n.kind {
		case nodeDir:
		case nodeAbsent:
			p.overlay[o.Path] = &simNode{kind: nodeDir}
		default:
			return refuseOp(CodeProofFailed, op, "path", "%s exists and is not a directory", o.Path)
		}
		return nil
	case OpWriteFile:
		mode := modeRegular
		switch n.kind {
		case nodeFile:
			mode = n.gitMode // os.WriteFile keeps an existing file's mode
		case nodeAbsent:
		default:
			return refuseOp(CodeProofFailed, op, "path", "%s is a directory", o.Path)
		}
		return p.produce(op, o.Path, mode, int64(len(o.Content)), func() []byte { return []byte(o.Content) })
	}
	// append-file and replace-in-file need an existing regular file.
	if n.kind != nodeFile {
		return refuseOp(CodeProofFailed, op, "path", "%s is not an existing regular file", o.Path)
	}
	old, err := p.content(op, n)
	if err != nil {
		return err
	}
	if o.Type == OpAppendFile {
		return p.produce(op, o.Path, n.gitMode, int64(len(old))+int64(len(o.Content)), func() []byte {
			next := make([]byte, 0, len(old)+len(o.Content))
			return append(append(next, old...), o.Content...)
		})
	}
	at := bytes.Index(old, []byte(o.Search))
	if at < 0 {
		return refuseOp(CodeProofFailed, op, "search", "search text not found in %s", o.Path)
	}
	// Exactly strings.Replace(old, search, replace, 1) (replaceRecipeText).
	size := int64(len(old)) - int64(len(o.Search)) + int64(len(o.Replace))
	return p.produce(op, o.Path, n.gitMode, size, func() []byte {
		next := make([]byte, 0, size)
		next = append(next, old[:at]...)
		next = append(next, o.Replace...)
		return append(next, old[at+len(o.Search):]...)
	})
}

func withOp(err error, op int) error {
	if r, ok := AsRefusal(err); ok && r.Op == 0 {
		r.Op = op
	}
	return err
}

func (p *prover) final() []SimEntry {
	out := make([]SimEntry, 0, len(p.overlay))
	for path, n := range p.overlay {
		out = append(out, SimEntry{Path: path, Dir: n.kind == nodeDir, Content: n.data, GitMode: n.gitMode})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Path < out[j].Path })
	return out
}
