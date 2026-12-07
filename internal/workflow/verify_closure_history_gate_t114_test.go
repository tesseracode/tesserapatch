package workflow

// A5-T114 diagnostics (AE8): listing failures at G1 and G2 at the first
// read of a required uncached OID (injected reader, every OS), and G3's
// zero-read interpretation of G2's retained expectations.

import (
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tesseracode/tesserapatch/internal/gitutil"
)

// a5T114Listing fails the first uncached listing read at gate.
func a5T114Listing(gate, arm string) func(*testing.T, a5Leaf) {
	return func(t *testing.T, _ a5Leaf) {
		oldMeta, oldHook, oldLs := a3NewRootMeta, a3RunStateHook, a3LsTreeHook
		defer func() { a3NewRootMeta, a3RunStateHook, a3LsTreeHook = oldMeta, oldHook, oldLs }()
		var st *a3RunState
		a3RunStateHook = func(s *a3RunState) { st = s }
		armed := gate == "G1"
		seen := map[string]bool{}
		failed := ""
		a3NewRootMeta = func() rootMeta {
			m := &a5ScriptMeta{inner: oldMeta()}
			m.onOpen = func(k int) error {
				// G2 runs right after W2 (the second open) closes.
				if gate == "G2" && k == 2 {
					armed = true
				}
				return nil
			}
			return m
		}
		a3LsTreeHook = func(root, oid string) ([]gitutil.TreeEntry, gitutil.EvidenceGitResult, error) {
			if armed && failed == "" && !seen[oid] {
				failed = oid
				switch arm {
				case "missing-object":
					return nil, gitutil.EvidenceGitResult{Ran: true, ExitCode: 128, Stderr: "fatal: not a tree object\n"}, errors.New("exit status 128")
				case "exec-failure":
					return nil, gitutil.EvidenceGitResult{Ran: true, ExitCode: 129, Stderr: "fatal: injected\n"}, errors.New("exit status 129")
				default:
					return nil, gitutil.EvidenceGitResult{Ran: true, ExitCode: 0}, errors.New("injected parse failure")
				}
			}
			seen[oid] = true
			return oldLs(root, oid)
		}
		fx, slug := a5OneExplained(t)
		r := fx.verify(slug)
		if failed == "" || st == nil {
			t.Fatalf("%s listing was never read", gate)
		}
		// G1's first uncached OID is the shadow-base tree; G2's is the
		// late member anchor (provider's anchor is first recorded after
		// G1), a distinct OID the row allows.
		role := "shadow-base"
		if gate == "G2" {
			role = "member-anchor:provider"
		}
		var token, detail string
		switch arm {
		case "missing-object":
			token, detail = "object-missing", "tree "+failed+" in "+role+" could not be read (ls-tree); run git fetch --refetch"
		case "exec-failure":
			token, detail = "query-failed", "ls-tree exited 129 for "+failed+" in "+role
		default:
			token, detail = "query-failed", "ls-tree output for "+failed+" in "+role+" could not be parsed"
		}
		a5RequireRefused(t, r, "provider", token)
		v7 := checkByID(t, r, CheckRecipeReplayClean)
		if !strings.Contains(v7.Remediation, token+": "+detail) {
			t.Fatalf("want %s: %s in\n%s", token, detail, v7.Remediation)
		}
		if st.latch != nil {
			t.Fatalf("a listing failure latched: %v", st.latch)
		}
		if len(r.ClosureExplanations) != 0 {
			t.Fatalf("explained after a listing failure: %+v", r.ClosureExplanations)
		}
	}
}

// a5T114G3 interprets W3 against G2's retained expectations with any
// tree-reader invocation failing the leaf.
func a5T114G3(arm string) func(*testing.T, a5Leaf) {
	return func(t *testing.T, _ a5Leaf) {
		oldLs := a3LsTreeHook
		defer func() { a3LsTreeHook = oldLs }()
		reads := 0
		a3LsTreeHook = func(root, oid string) ([]gitutil.TreeEntry, gitutil.EvidenceGitResult, error) {
			reads++
			return oldLs(root, oid)
		}
		n := newA5Nat(t, false)
		a := n.alloc()
		tp := a3PathTuple{slug: "m", kind: "recipe-op", path: "src/new.go", ops: []string{"write-file"}}
		tuples := []a3PathTuple{tp}
		a.w3 = &a3PhaseRecord{name: "W3", complete: true, obs: map[string]string{"src": "dir", "src/new.go": "absent"}}
		full := map[string]a3TreeExpect{"src": {class: "dir"}, "src/new.go": {class: "absent"}}
		ex := &a3Exec{alloc: a, env: &a3Envelope{execution: tuples}}
		want := ""
		switch arm {
		case "complete":
			ex.expectations = &a3Expectations{digest: a3TupleDigest(tuples), m: full}
		case "removed":
			want = `A3 requires physical evidence for dependency paths: evidence-unavailable: ` + a3LexDetail(tp) + ` in closure-baseline@W3; prefix "src"`
		case "partial":
			ex.expectations = &a3Expectations{digest: a3TupleDigest(tuples), m: map[string]a3TreeExpect{"src": {class: "dir"}}}
			want = `A3 requires physical evidence for dependency paths: evidence-unavailable: ` + a3LexDetail(tp) + ` in closure-baseline@W3; prefix "src/new.go"; found absent`
		case "misbound":
			other := []a3PathTuple{{slug: "m", kind: "recipe-op", path: "src/new.go", ops: []string{"append-file"}}}
			ex.expectations = &a3Expectations{digest: a3TupleDigest(other), m: full}
			want = `A3 requires physical evidence for dependency paths: evidence-unavailable: ` + a3LexDetail(tp) + ` in closure-baseline@W3; prefix "src"`
		}
		if ex.expectations != nil {
			ex.baselineTree = n.commit
			ex.expectations.tree = n.commit
			ex.expectations.label = a.label
			ex.expectations.policy = "alias-v2"
		}
		ref := a3GateG3(n.ctx, ex)
		if reads != 0 {
			t.Fatalf("G3 invoked the tree reader %d times", reads)
		}
		if n.ctx.a3.latch != nil {
			t.Fatalf("G3 latched: %v", n.ctx.a3.latch)
		}
		if want == "" {
			a5WantAdmit(t, ref)
			return
		}
		if ref == nil || ref.token != a3TokPathAliasHazard || ref.detail != want {
			t.Fatalf("got %+v\nwant %q", ref, want)
		}
		if strings.Contains(ref.detail, "ls-tree") {
			t.Fatal("a synthetic listing failure at G3")
		}
	}
}

func a5T114Leaves(add a5Register) {
	add("A5-T114/E6/baseline-before-W1", a5Fixed(a5T114BaselineBeforeW1))
	for _, g := range []string{"G1", "G2"} {
		for _, arm := range []string{"missing-object", "exec-failure", "parse-failure"} {
			add("A5-T114/injected/"+g+"/"+arm, a5Bind2(a5T114Listing, g, arm))
		}
	}
	for _, arm := range []string{"complete", "removed", "partial", "misbound"} {
		add("A5-T114/G3/"+arm, a5Bind1(a5T114G3, arm))
	}
}

func a5T114BaselineBeforeW1(t *testing.T, _ a5Leaf) {
	f := a5OwnOrdinary(t)
	ctx := a5Shared(t, f)
	child := ctx.sameRunDescendantVerify(f.s, "dclient")
	if !child.passed || child.record == nil || len(child.closure) != 0 {
		t.Fatal("expected ordinary retained execution record")
	}
	if ref := ctx.a3ValidateRecord(child.record, "dclient", nil); ref != nil {
		t.Fatalf("healthy control: %+v", ref)
	}
	r := *child.record
	r.baseline = strings.TrimSpace(mustGitStdin(t, f.root, "", "mktree"))
	r.w1 = nil
	delete(ctx.a3.listings, r.baseline)
	saved := a3LsTreeHook
	defer func() { a3LsTreeHook = saved }()
	var reads []string
	a3LsTreeHook = func(root, oid string) ([]gitutil.TreeEntry, gitutil.EvidenceGitResult, error) {
		reads = append(reads, oid)
		if oid == r.baseline {
			return nil, gitutil.EvidenceGitResult{Ran: true, ExitCode: 129}, errors.New("injected baseline listing failure")
		}
		return saved(root, oid)
	}
	ref := ctx.a3ValidateRecord(&r, "dclient", nil)
	want := "ls-tree exited 129 for " + r.baseline + " in closure-baseline"
	if ref == nil || ref.token != a3TokQueryFailed || ref.detail != want || len(reads) != 1 || reads[0] != r.baseline || ctx.a3.latch != nil {
		t.Fatalf("tree roles must precede W1: refusal=%+v reads=%v want=%q", ref, reads, want)
	}
}

// E6 must interpret each frozen phase against *its* tree, even after it
// has successfully read both trees.
func a5T114DistinctExpectations(t *testing.T, _ a5Leaf) {
	n := newA5Nat(t, false)
	t.Cleanup(n.ctx.closeA3)
	a := n.alloc()
	const path = "only-in-baseline.txt"
	paths := []string{path}
	n.ctx.a3CaptureW1(a, paths)
	if ref := n.ctx.a3AdmitAllocation(a); ref != nil {
		t.Fatalf("clean admission: %+v", ref)
	}
	mustWriteFile(t, filepath.Join(a.path, path), "after replay\n")
	mustGit(t, a.path, "add", "--", path)
	tree := mustGit(t, a.path, "write-tree")
	a.w2 = n.ctx.a3CaptureW23(a, "W2", paths)
	if a.w1.obs[path] != "absent" || a.w2.obs[path] != "file" {
		t.Fatalf("wrong witness preconditions: W1=%v W2=%v", a.w1.obs, a.w2.obs)
	}
	env := &a3Envelope{execution: []a3PathTuple{{slug: n.slug, kind: "recipe-op", path: path, ops: []string{"write-file"}}}}
	record := a3FreezeRecord(&a3Exec{target: n.slug, alloc: a, env: env, baselineTree: tree})
	if ref := n.ctx.a3ValidateRecord(record, n.slug, nil); ref != nil {
		t.Fatalf("E6 refused authentic W1/W2 witnesses from their respective trees: %+v", ref)
	}
}

func a5T114OrdinaryTree(arm string) a5Callback {
	return func(t *testing.T, _ a5Leaf) {
		f := a5OwnOrdinary(t)
		ctx := a5Shared(t, f)
		child := ctx.sameRunDescendantVerify(f.s, "dclient")
		if !child.passed || len(child.closure) != 0 || child.record == nil {
			t.Fatal("expected an ordinary contributor with a retained record")
		}
		oid := mustGit(t, f.root, "rev-parse", child.record.base+"^{tree}")
		if _, seen := ctx.a3.listings[oid]; seen {
			t.Fatal("ordinary contributor's base tree already listed")
		}
		old := a3LsTreeHook
		defer func() { a3LsTreeHook = old }()
		var result gitutil.EvidenceGitResult
		var detail string
		switch arm {
		case "missing":
			result = gitutil.EvidenceGitResult{Ran: true, ExitCode: 128, Stderr: "fatal: not a tree object"}
			detail = "object-missing: child:dclient tree " + oid + " in shadow-base could not be read (ls-tree); run git fetch --refetch"
		case "exec":
			result = gitutil.EvidenceGitResult{Ran: true, ExitCode: 129}
			detail = "query-failed: child:dclient ls-tree exited 129 for " + oid + " in shadow-base"
		case "parse":
			result = gitutil.EvidenceGitResult{Ran: true, ExitCode: 0}
			detail = "query-failed: child:dclient ls-tree output for " + oid + " in shadow-base could not be parsed"
		default:
			t.Fatal(arm)
		}
		hits := 0
		a3LsTreeHook = func(root, tree string) ([]gitutil.TreeEntry, gitutil.EvidenceGitResult, error) {
			if tree == oid {
				hits++
				return nil, result, errors.New("injected listing error")
			}
			return old(root, tree)
		}
		r := a5RunReport(t, ctx, f, "client")
		want := "its own same-run verify passed, but historical closure (ADR-013 Amendment 5) cannot rely on it — " + detail
		if hits != 1 || !a5RecordVeto(r, detail) || len(r.OverlapAssessment.Descendants) != 1 ||
			r.OverlapAssessment.Descendants[0].Detail != want || ctx.a3.latch != nil || !ctx.overlapVerifyMemo["dclient"].passed {
			t.Fatalf("uncached ordinary tree at E6: hits=%d assessment=%+v latch=%v; want %q", hits, r.OverlapAssessment, ctx.a3.latch, want)
		}
	}
}
