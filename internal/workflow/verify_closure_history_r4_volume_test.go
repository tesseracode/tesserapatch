package workflow

import (
	"os"
	"path/filepath"
	"testing"
)

func a5T121VolumeAlias(t *testing.T, l a5Leaf) {
	n := newA5Nat(t, false)
	a := n.alloc()
	t.Cleanup(func() { n.ctx.pruneShadowAt(a) })
	const name = "extra.go"
	// Untracked residue is absent from the base tree. A real volume
	// alias makes it visible at a different spelling during W1.
	mustWriteFile(t, filepath.Join(a.path, "EXTRA.go"), "untracked\n")
	b, err := os.ReadFile(filepath.Join(a.path, name))
	if err != nil && !os.IsNotExist(err) {
		t.Fatal(err)
	}
	alias := err == nil && string(b) == "untracked\n"
	t.Logf("real case alias on the shadow volume: %v", alias)
	a5Capability(t, l, alias, "EXTRA.go is readable as extra.go on the shadow volume")
	tp := a3PathTuple{slug: n.slug, kind: "recipe-op", path: name, ops: []string{"write-file"}}
	n.ctx.a3CaptureW1(a, []string{name})
	ref := a3GateG1(n.ctx, &a3Exec{target: n.slug, alloc: a, env: &a3Envelope{execution: []a3PathTuple{tp}}})
	a5WantRef(t, ref, a3TokPathAliasHazard, `A3 requires physical evidence for dependency paths: execution-present: alpha recipe-op "extra.go" in shadow-base@W1; prefix "extra.go"; found file`)
}
