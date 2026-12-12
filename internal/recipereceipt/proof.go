package recipereceipt

import (
	"crypto/sha256"
	"encoding/hex"
	"sort"
	"strings"
	"unicode"

	"github.com/tesseracode/tesserapatch/internal/gitutil"
)

const (
	modeRegular    = "100644"
	modeExecutable = "100755"
	modeTree       = "040000"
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
	budget  budget
	lists   map[string][]gitutil.TreeEntry
	blobs   map[string][]byte
	overlay map[string]*simNode
}

// Prove runs A7.2 steps 5–7 for a recipe whose operations already
// passed ValidateOperations, at base, which must already have passed
// ValidateBase. Every gate is compared against the initial B first;
// then the whole recipe is simulated in order with the released
// executor's semantics (not dry-run's missing-parent rejection).
func (r *Repo) Prove(recipe *Recipe, base string) (*ProofResult, error) {
	if err := recipe.validateShape(); err != nil {
		return nil, err
	}
	p := &prover{repo: r, lists: map[string][]gitutil.TreeEntry{}, blobs: map[string][]byte{}, overlay: map[string]*simNode{}}
	root, err := r.rootTree(base, &p.budget)
	if err != nil {
		return nil, err
	}
	p.root = root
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
	return &ProofResult{Base: base, Gates: gates, Final: p.final()}, nil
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

func (p *prover) list(tree string) ([]gitutil.TreeEntry, error) {
	if entries, ok := p.lists[tree]; ok {
		return entries, nil
	}
	entries, err := p.repo.listTree(tree, &p.budget)
	if err != nil {
		return nil, err
	}
	p.lists[tree] = entries
	return entries, nil
}

func (p *prover) blob(oid string) ([]byte, error) {
	if data, ok := p.blobs[oid]; ok {
		return data, nil
	}
	data, err := p.repo.readBlob(oid, &p.budget)
	if err != nil {
		return nil, err
	}
	p.blobs[oid] = data
	return data, nil
}

// lookupB resolves a literal path in B's trees. Only a name missing from
// a complete listing of a real tree is absence.
func (p *prover) lookupB(op int, path string) (simNode, error) {
	tree := p.root
	segs := strings.Split(path, "/")
	for i, seg := range segs {
		entries, err := p.list(tree)
		if err != nil {
			return simNode{}, withOp(err, op)
		}
		var found *gitutil.TreeEntry
		for j := range entries {
			e := &entries[j]
			if e.Name == seg {
				found = e
				continue
			}
			if aliases(e.Name, seg) {
				return simNode{}, refuseOp(CodeProofUnsupported, op, "path", "%q aliases %q at B", e.Name, strings.Join(append(segs[:i:i], seg), "/"))
			}
		}
		if found == nil {
			return simNode{kind: nodeAbsent}, nil
		}
		last := i == len(segs)-1
		switch {
		case found.Type == "tree" && found.Mode == modeTree:
			if last {
				return simNode{kind: nodeDir, tree: found.OID}, nil
			}
			tree = found.OID
		case found.Type == "blob" && (found.Mode == modeRegular || found.Mode == modeExecutable):
			if last {
				return simNode{kind: nodeFile, gitMode: found.Mode, blob: found.OID}, nil
			}
			return simNode{kind: nodeBlocked}, nil
		default:
			return simNode{}, refuseOp(CodeProofUnsupported, op, "path", "%s is mode %s %s at B (no symlink, gitlink or special traversal)",
				strings.Join(segs[:i+1], "/"), found.Mode, found.Type)
		}
	}
	return simNode{}, refuseOp(CodeProofUnsupported, op, "path", "empty path")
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
	segs := strings.Split(path, "/")
	for n := 1; n < len(segs); n++ {
		dir := strings.Join(segs[:n], "/")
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

func (p *prover) produce(op int, path string, mode string, data []byte) error {
	if len(data) > MaxFileBytes {
		return refuseOp(CodeLimitExceeded, op, "path", "produced file is %d bytes, cap %d", len(data), MaxFileBytes)
	}
	if err := p.budget.add(len(data)); err != nil {
		return withOp(err, op)
	}
	p.overlay[path] = &simNode{kind: nodeFile, gitMode: mode, data: data}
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
		return p.produce(op, o.Path, mode, []byte(o.Content))
	}
	// append-file and replace-in-file need an existing regular file.
	if n.kind != nodeFile {
		return refuseOp(CodeProofFailed, op, "path", "%s is not an existing regular file", o.Path)
	}
	old, err := p.content(op, n)
	if err != nil {
		return err
	}
	var next string
	if o.Type == OpAppendFile {
		next = string(old) + o.Content
	} else {
		if !strings.Contains(string(old), o.Search) {
			return refuseOp(CodeProofFailed, op, "search", "search text not found in %s", o.Path)
		}
		next = strings.Replace(string(old), o.Search, o.Replace, 1)
	}
	return p.produce(op, o.Path, n.gitMode, []byte(next))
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

// aliases reports whether entry could resolve to the same host name as
// want on a case-insensitive, normalizing or short-name filesystem.
func aliases(entry, want string) bool {
	if aliasKey(entry) == aliasKey(want) {
		return true
	}
	// Conservative 8.3 check: "PREFIX~N" may alias any name with that prefix.
	if i := strings.Index(entry, "~"); i > 0 && i+1 < len(entry) && entry[i+1] >= '0' && entry[i+1] <= '9' {
		return strings.HasPrefix(aliasKey(want), aliasKey(entry[:i]))
	}
	return false
}

func aliasKey(name string) string {
	var b strings.Builder
	for _, r := range name {
		switch {
		case hfsIgnorable(r):
			continue
		case r == '\u037e':
			r = ';'
		case r == '\u1fef':
			r = '`'
		}
		b.WriteRune(unicode.ToLower(r))
	}
	s := b.String()
	if i := strings.IndexByte(s, ':'); i >= 0 {
		s = s[:i]
	}
	return strings.TrimRight(s, ". ")
}

// hfsIgnorable lists the code points HFS+ ignores (as Git's is_hfs_dotgit).
func hfsIgnorable(r rune) bool {
	switch r {
	case 0x200c, 0x200d, 0x200e, 0x200f, 0x202a, 0x202b, 0x202c, 0x202d, 0x202e,
		0x206a, 0x206b, 0x206c, 0x206d, 0x206e, 0x206f, 0xfeff:
		return true
	}
	return false
}
