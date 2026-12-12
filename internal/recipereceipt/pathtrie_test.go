package recipereceipt

import (
	"math/rand/v2"
	"strings"
	"testing"
)

// referenceRecipePaths is the per-component trie that checkRecipePaths
// used before GH #19 N2 (accepted as F8/F9 in the slice 1a review). The
// compressed trie must give the same verdict, operation and detail.
func referenceRecipePaths(ops []Operation) error {
	type node struct {
		literal string
		role    string
		kids    map[string]*node
	}
	root := &node{kids: map[string]*node{}}
	for i, op := range ops {
		if err := checkPathDomain(op.Path); err != nil {
			return refuseOp(CodePathUnsafe, i+1, "path", "%s", err.Detail)
		}
		cur, start := root, 0
		for end := 0; end <= len(op.Path); end++ {
			if end < len(op.Path) && op.Path[end] != '/' {
				continue
			}
			seg := op.Path[start:end]
			want := "dir"
			if end == len(op.Path) && op.Type != OpEnsureDirectory {
				want = "file"
			}
			key := asciiLower(seg)
			next, ok := cur.kids[key]
			if !ok {
				next = &node{literal: seg, role: want, kids: map[string]*node{}}
				cur.kids[key] = next
			}
			if next.literal != seg {
				return refuseOp(CodePathUnsafe, i+1, "path", "%q and %q are case-fold aliases", op.Path[:start]+next.literal, op.Path[:end])
			}
			if next.role != want {
				return refuseOp(CodePathUnsafe, i+1, "path", "%q is used as both file and directory", op.Path[:end])
			}
			cur, start = next, end+1
		}
	}
	return nil
}

func pop(typ, path string) Operation { return Operation{Type: typ, Path: path} }

func sameRefusal(a, b error) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	ra, oka := AsRefusal(a)
	rb, okb := AsRefusal(b)
	return oka && okb && ra.Code == rb.Code && ra.Op == rb.Op && ra.Field == rb.Field && ra.Detail == rb.Detail
}

func TestCheckRecipePathsMatchesReference(t *testing.T) {
	fixed := [][]Operation{
		{pop(OpWriteFile, "a/B"), pop(OpWriteFile, "a/b")},
		{pop(OpWriteFile, "a/b/c"), pop(OpWriteFile, "a/b")},
		{pop(OpWriteFile, "a/b/c"), pop(OpEnsureDirectory, "a/b"), pop(OpWriteFile, "A/b")},
		{pop(OpWriteFile, "a/b"), pop(OpWriteFile, "a/b/c")},
		{pop(OpEnsureDirectory, "a/b/c/d"), pop(OpWriteFile, "a/b/x"), pop(OpWriteFile, "a/B/x")},
		{pop(OpEnsureDirectory, "a/b/c/d"), pop(OpWriteFile, "a/b/x"), pop(OpWriteFile, "a/b/c/D")},
		{pop(OpWriteFile, "ab/c"), pop(OpWriteFile, "a/c"), pop(OpWriteFile, "AB/c")},
		{pop(OpWriteFile, "a/bc/d"), pop(OpWriteFile, "a/b/d"), pop(OpWriteFile, "a/bc")},
		{pop(OpWriteFile, "x"), pop(OpWriteFile, "x"), pop(OpEnsureDirectory, "x")},
	}
	for _, ops := range fixed {
		got, want := checkRecipePaths(ops), referenceRecipePaths(ops)
		if !sameRefusal(got, want) {
			t.Fatalf("%v: got %v, reference %v", ops, got, want)
		}
	}
	rng := rand.New(rand.NewPCG(19, 1))
	comps := []string{"a", "A", "b", "B", "ab", "aB", "Ab", "abc"}
	types := []string{OpWriteFile, OpEnsureDirectory, OpAppendFile, OpReplaceInFile}
	refused := 0
	for iter := 0; iter < 40000; iter++ {
		ops := make([]Operation, 1+rng.IntN(7))
		for i := range ops {
			parts := make([]string, 1+rng.IntN(5))
			for j := range parts {
				// Draw early components from a narrower set so paths
				// share prefixes and split edges often.
				if j < 2 && rng.IntN(3) > 0 {
					parts[j] = comps[rng.IntN(2)]
				} else {
					parts[j] = comps[rng.IntN(len(comps))]
				}
			}
			ops[i] = pop(types[rng.IntN(len(types))], strings.Join(parts, "/"))
		}
		got, want := checkRecipePaths(ops), referenceRecipePaths(ops)
		if !sameRefusal(got, want) {
			t.Fatalf("iteration %d %v: got %v, reference %v", iter, ops, got, want)
		}
		if want != nil {
			refused++
		}
	}
	if refused < 10000 || refused > 35000 {
		t.Fatalf("differential sample is unbalanced: %d of 40000 refused", refused)
	}
}
