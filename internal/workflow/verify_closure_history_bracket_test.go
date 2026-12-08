package workflow

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tesseracode/tesserapatch/internal/gitutil"
)

// A5-T141 query and registration dispositions (D47 binding observation
// table): a failed or malformed query is a Git-view failure (latch, no
// loss) unless, at publication, a successful query's bytes differ from
// the saved binding (affirmative change: loss even when malformed); a
// step-6 commondir is affirmative only when it resolves to a different
// valid directory.

func a5QuerySeam(t *testing.T, fn func(dir string) (string, string, gitutil.EvidenceGitResult, error)) {
	t.Helper()
	saved := a3BindingQuery
	a3BindingQuery = fn
	t.Cleanup(func() { a3BindingQuery = saved })
}

func a5QueryNonzero(string) (string, string, gitutil.EvidenceGitResult, error) {
	return "", "", gitutil.EvidenceGitResult{Stderr: "fatal: injected\n", ExitCode: 128, Ran: true}, errors.New("rev-parse exited 128")
}

// a5GitViewLatch asserts D47's Git-view failure: latch, no loss, no
// binding change, trace stops at stage.
func a5GitViewLatch(t *testing.T, n *a5Nat, a *a3Alloc, ref *a3Refusal, stage string, wantBinding []byte) {
	t.Helper()
	if ref == nil || ref.token == "" {
		t.Fatalf("no refusal")
	}
	l := n.ctx.a3.latch
	if l == nil || l.String() != "query-failed/context-cwd@"+a.label {
		t.Fatalf("latch %v want query-failed/context-cwd@%s", l, a.label)
	}
	if a.lost {
		t.Fatalf("an inconclusive Git view set allocation loss")
	}
	if string(a.binding) != string(wantBinding) {
		t.Fatalf("binding changed: %q", a.binding)
	}
	if got := a.trace[len(a.trace)-1]; got != stage || a5HasTrace(a.trace, "last-equal") {
		t.Fatalf("trace %v must stop at %s", a.trace, stage)
	}
	n.ctx.pruneShadowAt(a)
	if a.outcome != "prune-completed" {
		t.Fatalf("cleanup makes its own Equal and prunes an unlost allocation: %q", a.outcome)
	}
	if _, err := os.Lstat(a.path); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("pruned allocation still present: %v", err)
	}
}

func a5T141q(arm string) func(*testing.T, a5Leaf) {
	return func(t *testing.T, _ a5Leaf) {
		n := newA5Nat(t, false)
		switch arm {
		case "query-nonzero-admission":
			a := n.alloc()
			a5QuerySeam(t, a5QueryNonzero)
			ref := n.ctx.a3AdmitAllocation(a)
			if ref.token != a3TokQueryFailed || ref.detail != "context-cwd@"+a.label {
				t.Fatalf("admission keeps the specific R29: %+v", ref)
			}
			a5GitViewLatch(t, n, a, ref, "query", nil)
		case "query-malformed-admission":
			a := n.alloc()
			a5QuerySeam(t, func(string) (string, string, gitutil.EvidenceGitResult, error) {
				return "relative", ".git", gitutil.EvidenceGitResult{Stdout: "relative\n.git\n", Ran: true}, nil
			})
			ref := n.ctx.a3AdmitAllocation(a)
			a5GitViewLatch(t, n, a, ref, "parse", nil)
		case "query-nonzero-publication":
			a := a5Admitted(t, n)
			saved := append([]byte(nil), a.binding...)
			a5QuerySeam(t, a5QueryNonzero)
			ref := n.ctx.a3BindContext(a, true)
			if ref == nil || ref.token != a3TokContextInvalidated {
				t.Fatalf("publication %+v want context-invalidated", ref)
			}
			a5GitViewLatch(t, n, a, ref, "query", saved)
		case "query-changed-malformed-publication":
			a := a5Admitted(t, n)
			saved := string(a.binding)
			// Exit 0, bytes differ from the saved binding and do not parse
			// (unterminated): affirmative change, not a Git-view failure.
			changed := strings.TrimSuffix(saved, "\n") + "x"
			a5QuerySeam(t, func(string) (string, string, gitutil.EvidenceGitResult, error) {
				return "", "", gitutil.EvidenceGitResult{Stdout: changed, Ran: true}, errors.New("rev-parse: unterminated binding record")
			})
			a5PublishLoss(t, n, a)
		case "query-changed-relative-publication":
			a := a5Admitted(t, n)
			a5QuerySeam(t, func(string) (string, string, gitutil.EvidenceGitResult, error) {
				return "relative", ".git", gitutil.EvidenceGitResult{Stdout: "relative\n.git\n", Ran: true}, nil
			})
			a5PublishLoss(t, n, a)
		case "commondir-not-directory":
			// Git's own probes see the healthy registration; only step 6's
			// read of commondir (through the raw reader seam) names an
			// existing regular file: inconclusive, never loss.
			a := n.alloc()
			admin := a5AdminDir(t, a)
			file := filepath.Join(a5CanonicalDir(t), "not-a-dir")
			if err := os.WriteFile(file, []byte("x"), 0o644); err != nil {
				t.Fatal(err)
			}
			target := filepath.Join(admin, "commondir")
			a5Reader(t, func(p string, gitfile bool, real func() a3RawMeta) a3RawMeta {
				if p == target {
					b := []byte(file + "\n")
					return a3RawMeta{bytes: b, sampled: int64(len(b)), sized: true}
				}
				return real()
			})
			ref := n.ctx.a3AdmitAllocation(a)
			a5GitViewLatch(t, n, a, ref, "registration", nil)
		default:
			t.Fatalf("unknown arm %q", arm)
		}
	}
}

// a5T141qArms are the injected query/registration controls.
var a5T141qArms = []string{"query-nonzero-admission", "query-malformed-admission", "query-nonzero-publication",
	"query-changed-malformed-publication", "query-changed-relative-publication", "commondir-not-directory"}
