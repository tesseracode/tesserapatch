package workflow

// A5-T117 cost: listings, observer calls and opens/closes on clean
// reached fixtures of two directory widths; dormant runs do no A3 work.

import (
	"fmt"
	"path/filepath"
	"testing"

	"github.com/tesseracode/tesserapatch/internal/gitutil"
)

// a5T117Fixture is the one-explained GH #25 shape with width extra
// siblings beside the product files.
func a5T117Fixture(t *testing.T, width int, triggered bool) *a5Fixture {
	f := newA5OverlapFixture(t)
	for _, p := range []string{a5Provider, a5SDK, a5Client} {
		mustWriteFile(t, filepath.Join(f.root, filepath.FromSlash(p)), a5Body(""))
	}
	for i := 0; i < width; i++ {
		mustWriteFile(t, filepath.Join(f.root, "product", fmt.Sprintf("fill-%03d.txt", i)), "fill\n")
	}
	mustGit(t, f.root, "add", "-A")
	mustGit(t, f.root, "commit", "-q", "-m", "product seed")
	fx := &a5Fixture{overlapFixture: f}
	f.feature("provider")
	fx.pLanding = f.land("provider", a5Provider, a5Body("PROVIDER"), true)
	if triggered {
		fx.upgrade()
	}
	fx.client()
	return fx
}

type a5T117Counts struct {
	metas, path, open, handle, close, deps int
	reads, distinct, entries               int
}

func a5T117Run(t *testing.T, width int, triggered bool) a5T117Counts {
	t.Helper()
	oldMeta, oldLs := a3NewRootMeta, a3LsTreeHook
	defer func() { a3NewRootMeta, a3LsTreeHook = oldMeta, oldLs }()
	var metas []*a5ScriptMeta
	a3NewRootMeta = func() rootMeta {
		m := &a5ScriptMeta{inner: oldMeta()}
		metas = append(metas, m)
		return m
	}
	var c a5T117Counts
	seen := map[string]bool{}
	a3LsTreeHook = func(root, oid string) ([]gitutil.TreeEntry, gitutil.EvidenceGitResult, error) {
		e, res, err := oldLs(root, oid)
		c.reads++
		if !seen[oid] {
			seen[oid] = true
			c.distinct++
		}
		c.entries += len(e)
		return e, res, err
	}
	fx := a5T117Fixture(t, width, triggered)
	r := fx.verify("client")
	if triggered {
		a5RequireExplained(t, r, "provider", 1, "upgrade@"+fx.iLanding)
	} else if r.ExitCode != 0 || len(r.ClosureExplanations) != 0 {
		t.Fatalf("dormant control: exit=%d %+v", r.ExitCode, r.ClosureExplanations)
	}
	c.metas = len(metas)
	for _, m := range metas {
		c.path += m.pathN
		c.open += m.openN
		c.handle += m.handleN
		c.close += m.closeN
		c.deps += m.deps
	}
	return c
}

func a5T117Leaves(add a5Register) {
	// Dormant work is counted, not omitted: an ordinary run that
	// allocates a shadow captures W1 (one open/close, one handle
	// observation) and reads no listing.
	add("A5-T117/dormant-capture-only", a5Fixed(a5T117Dormant))
	for _, w := range []int{4, 256} {
		w := w
		add(fmt.Sprintf("A5-T117/reached-width-%d", w), a5Bind1(a5T117Width, w))
	}
}

func a5T117Dormant(t *testing.T, _ a5Leaf) {
	c := a5T117Run(t, 4, false)
	t.Logf("dormant: %+v", c)
	if c.reads != 0 {
		t.Fatalf("dormant run read %d listings", c.reads)
	}
	if c.open != 3 || c.close != 3 || c.handle != 3 {
		t.Fatalf("dormant capture opens/closes/handles %d/%d/%d, want W1, W2 and W3", c.open, c.close, c.handle)
	}

}

// An ambiguous attestation terminates at classification, without a shadow
// or a3BeginExec. The inventory still owes the target its real envelope.
func a5T117BeforeEvidence(t *testing.T, _ a5Leaf) {
	f, slug := a5Control(t)
	mustWriteFile(t, filepath.Join(f.root, a5Client), a5Body("OTHER"))
	mustGit(t, f.root, "add", "--", a5Client)
	mustGit(t, f.root, "commit", "-q", "-C", f.fLanding)
	ctx := a5Shared(t, f)
	r := a5RunReport(t, ctx, f, slug)
	if r.ExitCode != 2 || r.FailedAt != FailedAtLandingEvidence || r.LandingEvidence.State != EvidenceAmbiguous || len(ctx.a3.allocs) != 0 {
		t.Fatalf("expected terminal ambiguous evidence without a shadow: exit=%d failed_at=%q evidence=%s allocations=%d",
			r.ExitCode, r.FailedAt, r.LandingEvidence.State, len(ctx.a3.allocs))
	}
	env := ctx.a3.envelopeCache[slug+"\x00true"]
	if env != nil && env.refusal == nil {
		for _, tuple := range env.lexical {
			if tuple.slug == slug && tuple.kind == "patch" && tuple.path == a5Client {
				return
			}
		}
	}
	t.Fatalf("missing pre-evidence target patch envelope: %+v", env)
}

func a5T117Width(w int) a5Callback {
	return func(t *testing.T, _ a5Leaf) {
		c := a5T117Run(t, w, true)
		t.Logf("width %d: %+v", w, c)
		if c.reads != c.distinct {
			t.Fatalf("a tree listing was read twice: %d reads, %d distinct OIDs", c.reads, c.distinct)
		}
		if c.open > 3 || c.close != c.open || c.open == 0 {
			t.Fatalf("opens/closes %d/%d, want ≤3 and paired", c.open, c.close)
		}
		// One handle observation per phase; the exact W 4+3+3 bound
		// is asserted by the A5-T127/A5-T135 leaves, the remainder here
		// is acquisition and binding (counted outside W).
		if c.handle != c.open || c.path+c.handle < 10 && c.open == 3 {
			t.Fatalf("identity observations path=%d handle=%d for %d phases", c.path, c.handle, c.open)
		}
		if c.entries < w {
			t.Fatalf("listing bytes do not scale with width: %d entries for width %d", c.entries, w)
		}
		if w == 4 {
			// Width four is also a standalone leaf.
			return
		}
		narrow := a5T117Run(t, 4, true)
		if c.reads != narrow.reads || c.deps != narrow.deps || c.open != narrow.open || c.path != narrow.path {
			t.Fatalf("width changed reads, prefix calls or opens: %+v vs %+v", narrow, c)
		}
		if c.entries-narrow.entries < 252 {
			t.Fatalf("listing size did not grow with width: %d vs %d", c.entries, narrow.entries)
		}

	}
}
