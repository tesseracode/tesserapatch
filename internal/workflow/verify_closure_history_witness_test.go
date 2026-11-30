package workflow

// A5-T88: the real filesystem witness. Case-insensitivity is detected by
// probing at runtime (never GOOS or core.ignorecase) and logged.

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// a5ProbeCaseFold reports whether dir folds case for lookups.
func a5ProbeCaseFold(t *testing.T, dir string) bool {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, "a5-probe-x"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	defer os.Remove(filepath.Join(dir, "a5-probe-x"))
	_, err := os.Lstat(filepath.Join(dir, "A5-PROBE-X"))
	return err == nil
}

func TestA5ClosureRowsRealWitness(t *testing.T) {
	for _, c := range []struct {
		name, path, wantPrefix, found string
		exp                           map[string]a3TreeExpect
	}{
		{"A5-T88/final-component", "src/New.go", "src/New.go", "file",
			map[string]a3TreeExpect{"src": {class: "dir"}, "src/New.go": {class: "absent"}}},
		{"A5-T88/directory-component", "SRC/new.go", "SRC", "dir",
			map[string]a3TreeExpect{"SRC": {class: "absent"}, "SRC/new.go": {class: "absent"}}},
	} {
		t.Run(c.name, func(t *testing.T) {
			n := newA5Nat(t, false)
			mustWriteFile(t, filepath.Join(n.f.root, "src", "new.go"), "package src\n")
			mustGit(t, n.f.root, "add", "-A")
			mustGit(t, n.f.root, "commit", "-q", "-m", "src/new.go")
			n.commit = mustGit(t, n.f.root, "rev-parse", "HEAD")
			a := n.alloc()
			fold := a5ProbeCaseFold(t, a.path)
			t.Logf("runtime probe: shadow directory folds case = %v", fold)
			tp := a3PathTuple{slug: "m", kind: "recipe-op", path: c.path, ops: []string{"write-file"}}
			comps := strings.Split(c.path, "/")
			prefixes := []string{comps[0], c.path}
			// Tree checks (a)/(b) disabled by mutation: the witness alone.
			ph := n.ctx.a3CaptureW1(a, prefixes)
			ref := a3Interpret(ph, c.exp, []a3PathTuple{tp}, "shadow-base")
			if fold {
				want := "A3 requires physical evidence for dependency paths: execution-present: " + a3LexDetail(tp) + " in shadow-base@W1; prefix " + a3Quote(c.wantPrefix)
				if c.exp[c.wantPrefix].class != "absent" {
					want += "; tree " + c.exp[c.wantPrefix].class
				}
				want += "; found " + c.found
				if ref == nil || ref.token != a3TokPathAliasHazard || ref.detail != want {
					t.Fatalf("case-folding host: got %+v, want %q", ref, want)
				}
			} else {
				a5WantAdmit(t, ref)
			}
			// The tree checks still refuse on every host.
			tree, ok := n.ctx.a3TreeOf(n.commit)
			if !ok {
				t.Fatal("tree")
			}
			tref := n.ctx.a3TreeCheck("shadow-base", tree, []a3PathTuple{tp}, map[string]a3TreeExpect{})
			if tref == nil || tref.token != a3TokPathAliasHazard || !strings.Contains(tref.detail, "case-fold-sibling") {
				t.Fatalf("tree check: %+v", tref)
			}
		})
	}
}
