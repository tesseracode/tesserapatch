package workflow

// Alias admission tree checks (ADR-013 Amendment 5 D48, AE2, AE5, AE8).

import (
	"fmt"
	"sort"
	"strings"

	"github.com/tesseracode/tesserapatch/internal/gitutil"
)

// a3Listing returns the cached non-recursive listing of tree oid.
func (ctx *verifyRunContext) a3Listing(oid, role string) ([]gitutil.TreeEntry, *a3Refusal) {
	if l, ok := ctx.a3.listings[oid]; ok {
		return l, nil
	}
	entries, res, err := a3LsTreeHook(ctx.root, oid)
	if err != nil {
		// Every listed OID is tree-typed (a commit's tree or a mode-040000
		// entry), so Git's "not a tree object" means it could not be read.
		if gitutil.IsMissingObjectError(res.Stderr) || strings.Contains(strings.ToLower(res.Stderr), "not a tree object") {
			return nil, a3Refuse(a3TokObjectMissing, "tree %s in %s could not be read (ls-tree); run git fetch --refetch", oid, role)
		}
		if res.Ran && res.ExitCode == 0 {
			return nil, a3Refuse(a3TokQueryFailed, "ls-tree output for %s in %s could not be parsed", oid, role)
		}
		return nil, a3Refuse(a3TokQueryFailed, "ls-tree exited %d for %s in %s", res.ExitCode, oid, role)
	}
	ctx.a3.listings[oid] = entries
	return entries, nil
}

// a3LsTreeHook is the listing reader; tests may count or fail it.
var a3LsTreeHook = gitutil.LsTree

// a3TestMutation is a test-only seam for A5-T92/A5-T120's executed
// mutation rows: when a test sets it to one rule name, that single D48
// check is removed. It is always empty in production.
var a3TestMutation string

func a3Mut(name string) bool { return a3TestMutation == name }

// a3MutPublish is A5-T120's "publish on snapshot or reset error" seam at
// D52 B3/B7. Production always returns p unchanged: those branches
// discard pending explanations.
func a3MutPublish(p dynamicPhase, ex *a3Exec, name string) dynamicPhase {
	if ex != nil && len(ex.pending) > 0 && a3Mut(name) {
		p.closure = append([]VerifyClosureExplanation(nil), ex.pending...)
		p.a3exec = ex
	}
	return p
}

// a3VisibleForms is AE2's visible forms of one entry.
func a3VisibleForms(e string) []string {
	forms := []string{e}
	seen := map[string]bool{e: true}
	for i := 0; i < len(e); i++ {
		c := e[i]
		sep := (c == '\\' || c == ':') && !a3Mut("a-separator-prefix")
		run := c > 0x7f && (i == 0 || e[i-1] <= 0x7f) && !a3Mut("non-ascii-run-prefix") && !a3Mut("combined-suffix-prefix")
		start := sep || run
		if start && i > 0 {
			p := e[:i]
			if !seen[p] {
				seen[p] = true
				forms = append(forms, p)
			}
		}
	}
	return forms
}

// a3SkeletonMatch reports whether form v (containing a high byte)
// matches fold(c): ASCII bytes are lower-cased literals, each maximal
// non-ASCII run a wildcard over any byte string, and the unmatched rest
// may hold only wildcards, '.' and space.
func a3SkeletonMatch(v, foldC string) bool {
	type tok struct {
		wild bool
		b    byte
	}
	var toks []tok
	for i := 0; i < len(v); i++ {
		c := v[i]
		if c > 0x7f {
			if len(toks) == 0 || !toks[len(toks)-1].wild {
				toks = append(toks, tok{wild: true})
			}
			continue
		}
		if c >= 'A' && c <= 'Z' {
			c += 32
		}
		toks = append(toks, tok{b: c})
	}
	// memo[i][j]: tokens from i match target from j, then suffix rule.
	memo := map[[2]int]int8{}
	var match func(i, j int) bool
	match = func(i, j int) bool {
		key := [2]int{i, j}
		if r, ok := memo[key]; ok {
			return r == 1
		}
		var res bool
		if j == len(foldC) {
			res = true
			for _, t := range toks[i:] {
				if (!t.wild && t.b != '.' && t.b != ' ') || a3Mut("combined-suffix-prefix") {
					res = false
					break
				}
			}
		}
		if !res && i < len(toks) {
			t := toks[i]
			if t.wild {
				for k := j; k <= len(foldC) && !res; k++ {
					res = match(i+1, k)
				}
			} else if j < len(foldC) && foldC[j] == t.b {
				res = match(i+1, j+1)
			}
		}
		if res {
			memo[key] = 1
		} else {
			memo[key] = 0
		}
		return res
	}
	return match(0, 0)
}

// a3SiblingCheck evaluates AE2 for component c in a listing. It returns
// the sub-reason and the bytewise-smallest matching entry, or "".
func a3SiblingCheck(c string, listing []gitutil.TreeEntry) (string, string) {
	fc := a3Fold(c)
	var aHits, bHits []string
	for _, e := range listing {
		firstA, firstB := len(aHits), len(bHits)
		forms := a3VisibleForms(e.Name)
		var a, b bool
		for _, v := range forms {
			if v == "" {
				continue
			}
			if !a3NonASCII(v) {
				if a3Fold(v) == fc && e.Name != c {
					a = true
				}
			} else if a3SkeletonMatch(v, fc) {
				b = true
			}
		}
		if a && !a3Mut("a-case-fold-sibling") {
			aHits = append(aHits, e.Name)
		}
		if b && !a3Mut("b-unicode-sibling") {
			bHits = append(bHits, e.Name)
		}
		if a3Mut("listing-order-precedence") {
			if len(aHits) > firstA {
				return "case-fold-sibling", e.Name
			}
			if len(bHits) > firstB {
				return "unicode-sibling", e.Name
			}
		}
	}
	if len(aHits) > 0 {
		sort.Strings(aHits)
		return "case-fold-sibling", aHits[0]
	}
	if len(bHits) > 0 {
		sort.Strings(bHits)
		return "unicode-sibling", bHits[0]
	}
	return "", ""
}

// a3TreeExpect is the tree-derived expectation of one prefix.
type a3TreeExpect struct {
	// class is "dir", "file" or "absent".
	class string
}

// a3Expectations is G2's retained, bound expectation map.
type a3Expectations struct {
	label, policy string
	tree          string
	digest        string
	m             map[string]a3TreeExpect
}

var a3OpFitOrder = []string{"append-file", "ensure-directory", "replace-in-file", "write-file"}

// a3TreeCheck runs (a), (b), (d) for tuples in one relied-on tree and
// records the per-prefix expectations into exp.
func (ctx *verifyRunContext) a3TreeCheck(role, tree string, tuples []a3PathTuple, exp map[string]a3TreeExpect) *a3Refusal {
	rootList, ref := ctx.a3Listing(tree, role)
	if ref != nil {
		return ref
	}
	for _, t := range tuples {
		comps := strings.Split(t.path, "/")
		listing := rootList
		absent := false
		for i, c := range comps {
			prefix := strings.Join(comps[:i+1], "/")
			if absent {
				exp[prefix] = a3TreeExpect{class: "absent"}
				continue
			}
			if sub, hit := a3SiblingCheck(c, listing); sub != "" {
				return a3Refuse(a3TokPathAliasHazard, "A3 requires alias-free dependency paths: %s: %s in %s %s; conflicts with entry %s",
					sub, a3LexDetail(t), role, tree, a3Quote(hit))
			}
			var entry *gitutil.TreeEntry
			for k := range listing {
				if listing[k].Name == c {
					entry = &listing[k]
					break
				}
			}
			if entry == nil {
				absent = true
				exp[prefix] = a3TreeExpect{class: "absent"}
				continue
			}
			last := i == len(comps)-1
			if !last {
				if entry.Mode != "040000" {
					if a3Mut("d-non-final-non-tree") {
						absent = true
						exp[prefix] = a3TreeExpect{class: "absent"}
						continue
					}
					return a3NonDir(t, role, tree, prefix, entry.Mode)
				}
				exp[prefix] = a3TreeExpect{class: "dir"}
				sub, sref := ctx.a3Listing(entry.OID, role)
				if sref != nil {
					return sref
				}
				listing = sub
				continue
			}
			if (entry.Mode == "120000" || entry.Mode == "160000") && !a3Mut("d-final-link-or-gitlink") {
				return a3NonDir(t, role, tree, prefix, entry.Mode)
			}
			isFile := entry.Mode == "100644" || entry.Mode == "100755"
			isDir := entry.Mode == "040000"
			if a3Mut("d-type-fit") {
				// mutation: no type-fit requirement
			} else if t.kind == "recipe-op" {
				for _, op := range a3OpFitOrder {
					if !containsStr(t.ops, op) {
						continue
					}
					if (op == "ensure-directory" && !isDir) || (op != "ensure-directory" && !isFile) {
						return a3NonFit(t, role, tree, prefix, op)
					}
				}
			} else if !isFile {
				return a3NonFit(t, role, tree, prefix, t.kind)
			}
			if isDir {
				exp[prefix] = a3TreeExpect{class: "dir"}
			} else {
				exp[prefix] = a3TreeExpect{class: "file"}
			}
		}
	}
	return nil
}

func a3NonDir(t a3PathTuple, role, tree, prefix, mode string) *a3Refusal {
	return a3Refuse(a3TokPathAliasHazard, "A3 requires alias-free dependency paths: non-directory-component: %s in %s %s; component %s has mode %s",
		a3LexDetail(t), role, tree, a3Quote(prefix), mode)
}

// a3NonFit is (d)'s type-fit detail; kind is the first failing op type in
// AE8 order, or the source kind for footprint/patch tuples.
func a3NonFit(t a3PathTuple, role, tree, prefix, kind string) *a3Refusal {
	return a3Refuse(a3TokPathAliasHazard, "A3 requires alias-free dependency paths: non-directory-component: %s in %s %s; component %s does not fit %s",
		a3LexDetail(t), role, tree, a3Quote(prefix), kind)
}

func containsStr(xs []string, s string) bool {
	for _, x := range xs {
		if x == s {
			return true
		}
	}
	return false
}

// a3Prefixes returns every prefix of the execution tuples, shortest
// first within each tuple, in D48 tuple order, deduplicated.
func a3Prefixes(tuples []a3PathTuple) []string {
	var out []string
	seen := map[string]bool{}
	for _, t := range tuples {
		comps := strings.Split(t.path, "/")
		for i := range comps {
			p := strings.Join(comps[:i+1], "/")
			if !seen[p] {
				seen[p] = true
				out = append(out, p)
			}
		}
	}
	return out
}

// a3InterpretPhase interprets the gate's own phase record. A missing
// record, or one of another phase, is a gap: it keeps the original
// tuple/prefix detail (evidence-unavailable) and is never absence.
func a3InterpretPhase(ph *a3PhaseRecord, phase string, exp map[string]a3TreeExpect, tuples []a3PathTuple, role string) *a3Refusal {
	if ph == nil || ph.name != phase {
		if len(tuples) == 0 {
			return a3Refuse(a3TokPathAliasHazard, "A3 requires physical evidence for dependency paths: evidence-unavailable: root identity in %s@%s", role, phase)
		}
		ph = &a3PhaseRecord{name: phase, complete: true, obs: map[string]string{}}
	}
	return a3Interpret(ph, exp, tuples, role)
}

// a3Interpret is AE3's two-way interpretation of one phase against the
// expectations. role/phase label the detail.
func a3Interpret(ph *a3PhaseRecord, exp map[string]a3TreeExpect, tuples []a3PathTuple, role string) *a3Refusal {
	if ph != nil && a3Mut("no-"+ph.name) {
		return nil
	}
	if ph == nil || ph.rootLocal {
		phase := "W?"
		if ph != nil {
			phase = ph.name
		}
		return a3Refuse(a3TokPathAliasHazard, "A3 requires physical evidence for dependency paths: evidence-unavailable: root identity in %s@%s", role, phase)
	}
	if !ph.complete {
		return a3Refuse(a3TokPathAliasHazard, "A3 requires physical evidence for dependency paths: evidence-unavailable: root identity in %s@%s", role, ph.name)
	}
	for _, t := range tuples {
		comps := strings.Split(t.path, "/")
		for i := range comps {
			prefix := strings.Join(comps[:i+1], "/")
			want, ok := exp[prefix]
			got, seen := ph.obs[prefix]
			detail := func(sub string) *a3Refusal {
				d := fmt.Sprintf("A3 requires physical evidence for dependency paths: %s: %s in %s@%s; prefix %s", sub, a3LexDetail(t), role, ph.name, a3Quote(prefix))
				if ok && want.class != "absent" {
					d += "; tree " + want.class
				}
				if seen {
					d += "; found " + got
				}
				return &a3Refusal{token: a3TokPathAliasHazard, detail: d}
			}
			if !ok || !seen || strings.HasPrefix(got, "not-observed") || got == "unsupported" {
				return detail("evidence-unavailable")
			}
			if got == "inconclusive" {
				return detail("execution-inconclusive")
			}
			physAbsent := got == "absent" || strings.HasPrefix(got, "absent-by-ancestor")
			switch want.class {
			case "absent":
				if !physAbsent {
					return detail("execution-present")
				}
			default:
				if physAbsent {
					return detail("execution-missing")
				}
				if got != want.class && !a3Mut("absence-only-observation") {
					return detail("execution-type")
				}
			}
		}
	}
	return nil
}

// a3GateG1 is AE5's G1: lexical (already done by the caller), shadow-base
// and member-anchor trees recorded so far, then W1 against shadow-base.
func a3GateG1(ctx *verifyRunContext, ex *a3Exec) *a3Refusal {
	st := ctx.a3
	if ref := ctx.a3AdmitAllocation(ex.alloc); ref != nil {
		return ref
	}
	if st.latch != nil {
		return st.latchRefusal()
	}
	if ex.alloc.baseTree == "" {
		tree, ok := ctx.a3TreeOf(ex.alloc.baseCommit)
		if !ok {
			return a3Refuse(a3TokQueryFailed, "shadow-base tree could not be resolved")
		}
		ex.alloc.baseTree = tree
	}
	exp := map[string]a3TreeExpect{}
	if ref := ctx.a3TreeCheck("shadow-base", ex.alloc.baseTree, ex.env.execution, exp); ref != nil {
		return ref
	}
	if ref := a3MemberAnchorChecks(ctx, ex); ref != nil {
		return ref
	}
	return a3InterpretPhase(ex.alloc.w1, "W1", exp, ex.env.execution, "shadow-base")
}

// a3MemberAnchorChecks runs tree checks for every member anchor recorded
// so far in this execution.
func a3MemberAnchorChecks(ctx *verifyRunContext, ex *a3Exec) *a3Refusal {
	slugs := make([]string, 0, len(ex.anchors))
	for s := range ex.anchors {
		slugs = append(slugs, s)
	}
	sort.Strings(slugs)
	for _, s := range slugs {
		if ex.checkedAnchors[s] {
			continue
		}
		var tuples []a3PathTuple
		for _, t := range ex.env.execution {
			if t.slug == s {
				tuples = append(tuples, t)
			}
		}
		tree, ok := ctx.a3TreeOf(ex.anchors[s])
		if !ok {
			return a3Refuse(a3TokQueryFailed, "member-anchor:%s tree could not be resolved", s)
		}
		if ref := ctx.a3TreeCheck("member-anchor:"+s, tree, tuples, map[string]a3TreeExpect{}); ref != nil {
			return ref
		}
		ex.checkedAnchors[s] = true
	}
	return nil
}

// a3GateG2 runs after a successful snapshot: remaining member anchors,
// closure-baseline, then W2; it retains the expectations.
func a3GateG2(ctx *verifyRunContext, ex *a3Exec, snapshot string) *a3Refusal {
	if ctx.a3.latch != nil {
		return ctx.a3.latchRefusal()
	}
	if ref := a3MemberAnchorChecks(ctx, ex); ref != nil {
		return ref
	}
	tree, ok := ctx.a3TreeOf(snapshot)
	if !ok {
		return a3Refuse(a3TokQueryFailed, "closure-baseline tree could not be resolved")
	}
	exp := map[string]a3TreeExpect{}
	if ref := ctx.a3TreeCheck("closure-baseline", tree, ex.env.execution, exp); ref != nil {
		return ref
	}
	ex.expectations = &a3Expectations{label: ex.alloc.label, policy: "alias-v2", tree: tree, digest: a3TupleDigest(ex.env.execution), m: exp}
	return a3InterpretPhase(ex.alloc.w2, "W2", exp, ex.env.execution, "closure-baseline")
}

// a3GateG3 interprets W3 against G2's retained expectations only.
func a3GateG3(ctx *verifyRunContext, ex *a3Exec) *a3Refusal {
	if ctx.a3.latch != nil {
		return ctx.a3.latchRefusal()
	}
	if ex.expectations == nil || ex.expectations.label != ex.alloc.label || ex.expectations.policy != "alias-v2" || ex.expectations.tree != ex.baselineTree || ex.expectations.digest != a3TupleDigest(ex.env.execution) {
		var first a3PathTuple
		if len(ex.env.execution) > 0 {
			first = ex.env.execution[0]
		}
		return a3Refuse(a3TokPathAliasHazard, "A3 requires physical evidence for dependency paths: evidence-unavailable: %s in closure-baseline@W3; prefix %s",
			a3LexDetail(first), a3Quote(strings.SplitN(first.path, "/", 2)[0]))
	}
	return a3InterpretPhase(ex.alloc.w3, "W3", ex.expectations.m, ex.env.execution, "closure-baseline")
}

func a3TupleDigest(tuples []a3PathTuple) string {
	var b strings.Builder
	for _, t := range tuples {
		fmt.Fprintf(&b, "%s\x00%s\x00%s\x00%s\x01", t.slug, t.kind, t.path, strings.Join(t.ops, ","))
	}
	return sha256Hex([]byte(b.String()))
}

// a3TreeOf resolves a commit-ish to its tree OID through the captured
// enumeration only when it is a commit there; otherwise rev-parse.
func (ctx *verifyRunContext) a3TreeOf(rev string) (string, bool) {
	out, _, err := gitutil.TreeOfCommit(ctx.root, rev)
	if err != nil || out == "" {
		return "", false
	}
	return out, true
}
