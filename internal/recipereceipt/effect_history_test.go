package recipereceipt

import (
	"fmt"
	"os"
	"reflect"
	"strings"
	"testing"
)

func effectReader(t *testing.T, r *Repo, oid string, b *Budget) *CommittedReader {
	t.Helper()
	c, err := r.NewCommittedReader(oid, b)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func effectChild(t *testing.T, dir, parent, tree string) string {
	t.Helper()
	return gitT(t, dir, "commit-tree", tree, "-p", parent, "-m", "next")
}

func refuseEffect(t *testing.T, c *CommittedReader, landing string, code Code) {
	t.Helper()
	got, err := c.EffectHistory(landing)
	if got != nil {
		t.Fatalf("returned %d partial transitions", len(got))
	}
	wantCode(t, err, code)
}

func TestEffectDiagnosticBudget(t *testing.T) {
	const capBytes int64 = 10240 << 20
	for _, n := range []int64{MaxTotalProofBytes - 1, capBytes + 1} {
		if _, err := NewDiagnosticPlanBudget(MaxFileBytes, n); err == nil {
			t.Fatal(n)
		}
	}
	b, err := NewDiagnosticPlanBudget(9<<20, capBytes)
	if err != nil {
		t.Fatal(err)
	}
	if b.Charge(MaxTotalProofBytes) != nil || CodeOf(b.Charge(1)) != CodeLimitExceeded || b.Used() != MaxTotalProofBytes {
		t.Fatal("ordinary allowance widened")
	}
	if b.reserve(capBytes-MaxTotalProofBytes, true) != nil || CodeOf(b.reserve(1, true)) != CodeLimitExceeded || b.Used() != capBytes || b.HistoryBlobBytes() != capBytes-MaxTotalProofBytes {
		t.Fatal("aggregate boundary")
	}
}

func TestEffectFileBudget(t *testing.T) {
	for _, n := range []int64{MaxFileBytes - 1, MaxEffectFileBytes + 1} {
		if _, err := NewEffectBudget(n); err == nil {
			t.Fatal(n)
		}
	}
	b, err := NewEffectBudget(MaxEffectFileBytes)
	if err != nil || b.fileLimit() != MaxEffectFileBytes || NewBudget().fileLimit() != MaxFileBytes {
		t.Fatal(err)
	}
	if b.Charge(MaxTotalProofBytes) != nil || CodeOf(b.Charge(1)) != CodeLimitExceeded {
		t.Fatal("aggregate budget changed")
	}
}

func TestEffectHistoryRestores(t *testing.T) {
	for _, format := range []string{"sha1", "sha256"} {
		t.Run(format, func(t *testing.T) {
			dir := newRepo(t, format)
			file := fileEnt(t, dir, "x", "one")
			edit := fileEnt(t, dir, "x", "two")
			z := fileEnt(t, dir, "z", "three")
			exec := rawEnt{modeExecutable, "z", z.oid}
			tree := func(x, last rawEnt) string {
				return treeT(t, dir, dirEnt(t, dir, "d", x), last)
			}
			a, b, d := tree(file, z), tree(edit, exec), treeT(t, dir, z)
			trees := []string{a, b, a, d, a, a}
			ids := []string{commitTreeT(t, dir, a)}
			for i, tree := range trees[1:] {
				ids = append(ids, effectChild(t, dir, ids[i], tree))
			}
			one := EffectState{file.mode, file.oid}
			two := EffectState{edit.mode, edit.oid}
			plain := EffectState{z.mode, z.oid}
			run := EffectState{exec.mode, exec.oid}
			changes := [][]EffectChange{
				{{"d/x", one, two}, {"z", plain, run}},
				{{"d/x", two, one}, {"z", run, plain}},
				{{"d/x", one, EffectState{}}},
				{{"d/x", EffectState{}, one}},
				nil,
			}
			var want []EffectTransition
			for i, delta := range changes {
				want = append(want, EffectTransition{ids[i+1], ids[i], trees[i+1], trees[i], delta})
			}
			repo := openT(t, dir)
			collect := func(b *Budget) {
				t.Helper()
				c := effectReader(t, repo, ids[5], b)
				got, err := c.EffectHistory(ids[0])
				if err != nil || !reflect.DeepEqual(got, want) {
					t.Fatalf("history: %+v, %v; want %+v", got, err, want)
				}
			}
			budget := NewBudget()
			collect(budget)
			exact := NewBudget()
			if err := exact.Charge(MaxTotalProofBytes - budget.Used()); err != nil {
				t.Fatal(err)
			}
			collect(exact)
			if exact.Used() != MaxTotalProofBytes {
				t.Fatal("shared budget not consumed exactly")
			}
			// The final record charged is z, not the longer d/x.
			last := int64(len("z") + len(plain.Mode) + len(plain.OID) + len(run.Mode) + len(run.OID))
			wantUsed := MaxTotalProofBytes - last + 1
			wantDetail := fmt.Sprintf("proof/capture bytes would reach %d+%d, cap %d", wantUsed, last, MaxTotalProofBytes)
			for range 4 {
				short := NewBudget()
				if err := short.Charge(MaxTotalProofBytes - budget.Used() + 1); err != nil {
					t.Fatal(err)
				}
				got, err := effectReader(t, repo, ids[5], short).EffectHistory(ids[0])
				r := wantCode(t, err, CodeLimitExceeded)
				if got != nil || short.Used() != wantUsed || r.Detail != wantDetail {
					t.Fatalf("short budget: %d steps, used %d, %s", len(got), short.Used(), r.Detail)
				}
			}
		})
	}
}

func TestEffectHistoryTransitionLimit(t *testing.T) {
	dir := newRepo(t, "sha1")
	blob := blobT(t, dir, "shared")
	entries := make([]rawEnt, 6000)
	for i := range entries {
		entries[i] = rawEnt{modeRegular, fmt.Sprintf("f%04d", i), blob}
	}
	tree := treeT(t, dir, entries...)
	base := commitTreeT(t, dir, tree)
	tip := base
	for range 256 {
		tip = effectChild(t, dir, tip, tree)
	}
	r := openT(t, dir)
	c := effectReader(t, r, tip, NewBudget())
	if got, err := c.EffectHistory(tip); err != nil || len(got) != 0 {
		t.Fatalf("equal pins: %v, %v", got, err)
	}
	got, err := c.EffectHistory(base)
	if err != nil || len(got) != 256 || got[0].Parent != base || got[255].Commit != tip {
		t.Fatalf("256 transitions: %d, %v", len(got), err)
	}
	if len(c.trees) != 0 {
		t.Fatal("expanded equal root")
	}
	for i, step := range got {
		if step.Tree != tree || step.ParentTree != tree || len(step.Changes) != 0 || (i > 0 && step.Parent != got[i-1].Commit) {
			t.Fatalf("step %d: %+v", i, step)
		}
	}
	refuseEffect(t, effectReader(t, r, effectChild(t, dir, tip, tree), NewBudget()), base, CodeLimitExceeded)
}

func TestEffectHistoryChangedScope(t *testing.T) {
	dir := newRepo(t, "sha1")
	large := fileEnt(t, dir, "huge", strings.Repeat("x", MaxFileBytes+1))
	link := rawEnt{rawModeSymlink, "link", large.oid}
	missing := dirEnt(t, dir, "missing", large)
	small := fileEnt(t, dir, "small", "ok")
	base := commitTreeT(t, dir, treeT(t, dir, large, link, missing))
	tip := effectChild(t, dir, base, treeT(t, dir, large, link, missing, small))
	if err := os.Remove(looseObject(dir, missing.oid)); err != nil {
		t.Fatal(err)
	}
	r := openT(t, dir)
	reader := func(pin string) *CommittedReader { return effectReader(t, r, pin, NewBudget()) }
	got, err := reader(tip).EffectHistory(base)
	want := []EffectChange{{"small", EffectState{}, EffectState{small.mode, small.oid}}}
	if err != nil || len(got) != 1 || !reflect.DeepEqual(got[0].Changes, want) {
		t.Fatalf("unrelated entries: %+v, %v", got, err)
	}
	child := func(entries ...rawEnt) *CommittedReader {
		return reader(effectChild(t, dir, tip, treeT(t, dir, entries...)))
	}
	refuseEffect(t, child(link, missing, small), base, CodeLimitExceeded)
	exec := large
	exec.mode = modeExecutable
	refuseEffect(t, child(exec, link, missing, small), base, CodeLimitExceeded)
	refuseEffect(t, child(large, link, small), base, CodeHistoryUnavailable)
	refuseEffect(t, child(large, missing, small), base, CodeProofUnsupported)
}

func TestEffectHistoryLiteralSwaps(t *testing.T) {
	dir := newRepo(t, "sha256")
	f := fileEnt(t, dir, "d", "value")
	state := EffectState{f.mode, f.oid}
	var absent EffectState
	sub := dirEnt(t, dir, "d", f)
	old := treeT(t, dir, f, rawEnt{modeRegular, "Case", f.oid})
	next := treeT(t, dir, sub, rawEnt{modeRegular, "case", f.oid}, rawEnt{modeRegular, "d.txt", f.oid}, rawEnt{rawModeTree, "other", sub.oid})
	base := commitTreeT(t, dir, old)
	tip := effectChild(t, dir, effectChild(t, dir, base, next), old)
	got, err := effectReader(t, openT(t, dir), tip, NewBudget()).EffectHistory(base)
	want := []EffectChange{{"Case", state, absent}, {"case", absent, state}, {"d", state, absent}, {"d.txt", absent, state}, {"d/d", absent, state}, {"other/d", absent, state}}
	if err != nil || len(got) != 2 || !reflect.DeepEqual(got[0].Changes, want) {
		t.Fatalf("swap: %+v, %v", got, err)
	}
	for i := range want {
		want[i].Before, want[i].After = want[i].After, want[i].Before
	}
	if !reflect.DeepEqual(got[1].Changes, want) {
		t.Fatalf("reverse swap: %+v", got[1])
	}
}

func TestEffectHistoryCachedExpansion(t *testing.T) {
	dir := newRepo(t, "sha1")
	f := fileEnt(t, dir, "x", "ok")
	tree := treeT(t, dir, f)
	b := NewBudget()
	c := effectReader(t, openT(t, dir), commitTreeT(t, dir, tree), b)
	if _, err := c.tree(tree); err != nil {
		t.Fatal(err)
	}
	cost := int64(len("a/x") + 1 + len(f.mode) + len(f.oid))
	if err := b.Charge(MaxTotalProofBytes - b.Used() - cost); err != nil {
		t.Fatal(err)
	}
	if _, err := c.effectEntries(tree, "a/"); err != nil || b.Used() != MaxTotalProofBytes {
		t.Fatalf("first cached expansion: %d, %v", b.Used(), err)
	}
	entries, err := c.effectEntries(tree, "b/")
	wantCode(t, err, CodeLimitExceeded)
	if entries != nil {
		t.Fatal("expanded alias beyond cap")
	}
}

func TestEffectHistoryChangedTrees(t *testing.T) {
	dir := newRepo(t, "sha1")
	f := fileEnt(t, dir, "x", "ok")
	root := treeT(t, dir, f)
	base := commitTreeT(t, dir, root)
	r := openT(t, dir)
	for _, tree := range []string{
		treeT(t, dir, f, rawEnt{rawModeTree, "x", root}),
		writeRawTree(t, dir, rawTreeBytes(t, f)[:10]),
		treeT(t, dir, rawEnt{rawModeTree, "x", f.oid}),
		treeT(t, dir, dirEnt(t, dir, "empty")),
	} {
		refuseEffect(t, effectReader(t, r, effectChild(t, dir, base, tree), NewBudget()), base, CodeProofUnsupported)
	}
	wrong := treeT(t, dir, rawEnt{modeRegular, "x", root})
	refuseEffect(t, effectReader(t, r, effectChild(t, dir, base, wrong), NewBudget()), base, CodeHistoryUnavailable)
}

func TestEffectHistoryRefusals(t *testing.T) {
	dir := newRepo(t, "sha1")
	tree := treeT(t, dir)
	base := commitTreeT(t, dir, tree)
	other := gitT(t, dir, "commit-tree", tree, "-m", "unrelated")
	tip := effectChild(t, dir, base, tree)
	merge := gitT(t, dir, "commit-tree", tree, "-p", tip, "-p", other, "-m", "merge")
	r := openT(t, dir)
	reader := func(pin string) *CommittedReader { return effectReader(t, r, pin, NewBudget()) }
	for _, bad := range []string{"HEAD", base[:10], base + "^{}", strings.Repeat("a", MaxFileBytes+1)} {
		refuseEffect(t, reader(tip), bad, CodeBaseInvalid)
	}
	refuseEffect(t, reader(tip), other, CodeHistoryUnavailable)
	refuseEffect(t, reader(base), tip, CodeHistoryUnavailable)
	refuseEffect(t, reader(merge), base, CodeHistoryUnavailable)
	refuseEffect(t, reader(effectChild(t, dir, merge, tree)), merge, CodeHistoryUnavailable)
	gitT(t, dir, "tag", "-a", "alias", base, "-m", "tag")
	tag := gitT(t, dir, "rev-parse", "refs/tags/alias")
	refuseEffect(t, reader(tip), tag, CodeHistoryUnavailable)
	_, err := r.NewCommittedReader(tag, NewBudget())
	wantCode(t, err, CodeHistoryUnavailable)
	blob := blobT(t, dir, "target")
	for _, e := range []rawEnt{{rawModeSymlink, "link", blob}, {rawModeGitlink, "sub", base}, {modeRegular, `a\b`, blob}} {
		bad := effectChild(t, dir, base, treeT(t, dir, e))
		refuseEffect(t, reader(effectChild(t, dir, bad, tree)), base, CodeProofUnsupported)
	}
	bad := effectChild(t, dir, base, treeT(t, dir, rawEnt{modeRegular, "missing", blob}))
	if err := os.Remove(looseObject(dir, blob)); err != nil {
		t.Fatal(err)
	}
	refuseEffect(t, reader(bad), base, CodeHistoryUnavailable)
	next := effectChild(t, dir, tip, tree)
	if err := os.Remove(looseObject(dir, tip)); err != nil {
		t.Fatal(err)
	}
	refuseEffect(t, reader(next), base, CodeHistoryUnavailable)
}

func TestEffectHistoryUntrusted(t *testing.T) {
	for _, kind := range []string{"replace", "shallow"} {
		t.Run(kind, func(t *testing.T) {
			dir := newRepo(t, "sha1")
			tree := treeT(t, dir)
			base := commitTreeT(t, dir, tree)
			tip := effectChild(t, dir, base, tree)
			if kind == "replace" {
				gitT(t, dir, "replace", tip, base)
			} else {
				writeT(t, dir, ".git/shallow", base+"\n", 0o600)
			}
			refuseEffect(t, effectReader(t, openT(t, dir), tip, NewBudget()), base, CodeHistoryUnavailable)
		})
	}
}

func TestEffectHistoryMalformed(t *testing.T) {
	dir := newRepo(t, "sha1")
	tree := treeT(t, dir)
	base := commitTreeT(t, dir, tree)
	for _, tail := range []string{"parent " + base, "parent bad\n\n", "parent " + base + "\nauthor x\nparent " + base + "\n\n"} {
		raw := []byte("tree " + tree + "\n" + tail)
		bad := gitIn(t, dir, raw, "hash-object", "--literally", "-t", "commit", "-w", "--stdin")
		refuseEffect(t, effectReader(t, openT(t, dir), bad, NewBudget()), base, CodeHistoryUnavailable)
	}
	r := fakeGitRepo(t)
	c := &CommittedReader{repo: r, commit: base, root: tree, budget: NewBudget()}
	for _, reply := range []string{"commit\n", base + " commit 10\nshort", fmt.Sprintf("%s commit %d\n", base, MaxFileBytes+1)} {
		setGitReplies(t, r, map[string]gitReply{gitReplyKey(base+"\n", "cat-file", "--batch"): {Out: reply}})
		if got, err := c.EffectHistory(base); err == nil || got != nil {
			t.Fatalf("accepted malformed response %q", reply)
		}
	}
}
