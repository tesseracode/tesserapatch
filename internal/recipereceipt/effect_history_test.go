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
			short := NewBudget()
			if err := short.Charge(MaxTotalProofBytes - budget.Used() + 1); err != nil {
				t.Fatal(err)
			}
			refuseEffect(t, effectReader(t, repo, ids[5], short), ids[0], CodeLimitExceeded)
		})
	}
}

func TestEffectHistoryTransitionLimit(t *testing.T) {
	dir := newRepo(t, "sha1")
	tree := treeT(t, dir)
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
	refuseEffect(t, effectReader(t, r, effectChild(t, dir, tip, tree), NewBudget()), base, CodeLimitExceeded)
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
