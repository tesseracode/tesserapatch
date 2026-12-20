//go:build (darwin && !ios) || (linux && !android)

package bindingcorrect

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	rr "github.com/tesseracode/tesserapatch/internal/recipereceipt"
	"github.com/tesseracode/tesserapatch/internal/store"
)

func TestPinnedBindingPatchOnlySatisfaction(t *testing.T) {
	for _, marked := range []string{"old", "other"} {
		t.Run(marked, func(t *testing.T) {
			f := newFixture(t, "sha1")
			o := f.land(spec{slug: "old", recipe: true})
			s := f.land(spec{slug: "successor", recipe: true, deps: []store.Dependency{{Slug: "old", Kind: "supersedes"}}})
			f.land(spec{slug: "other", recipe: true})
			deps := hard("old", "other")
			var rows []store.GenerationDependency
			for _, d := range deps {
				parent := effectTuple(f.latest(d.Slug))
				row := parent.direct(d.Slug, d.Kind)
				if d.Slug == marked {
					row.SatisfiedPatchID = strings.Repeat("a", 40)
				}
				rows = append(rows, row)
			}
			f.land(spec{slug: "child", source: s.src, recipe: true, deps: deps, rows: rows})
			path := featureRel("old", relStatus)
			st, err := decodeStatus([]byte(f.read(path)))
			if err != nil {
				t.Fatal(err)
			}
			st.Apply.BaseCommit = o.commit
			f.write(path, string(wire(t, st)))
			q := PinnedRequest{Path: f.root, Pin: f.commit("freeze"), Child: "child", Old: "old", Replacement: "successor", Statement: "test direct edge"}
			if p, err := PinnedBinding(q); p != nil || err == nil || !strings.Contains(err.Error(), "indirect satisfaction unsupported") {
				t.Fatalf("expected indirect satisfaction refusal for %s, preview=%t err=%v", marked, p != nil, err)
			}
		})
	}
}

func TestPinnedBindingRoundTrip(t *testing.T) {
	f := newFixture(t, "sha1")
	o := f.land(spec{slug: "old", recipe: true})
	s := f.land(spec{slug: "successor", recipe: true, deps: []store.Dependency{{Slug: "old", Kind: "supersedes"}}})
	f.land(spec{slug: "child", source: s.src, recipe: true, deps: []store.Dependency{{Slug: "old", Kind: "hard"}}})
	var st store.FeatureStatus
	rel := featureRel("old", relStatus)
	if err := json.Unmarshal([]byte(f.read(rel)), &st); err != nil {
		t.Fatal(err)
	}
	st.Apply.BaseCommit = o.commit
	raw, err := json.Marshal(st)
	if err != nil {
		t.Fatal(err)
	}
	f.write(rel, string(raw))
	q := PinnedRequest{Path: f.root, Pin: f.commit("freeze"), Child: "child", Old: "old", Replacement: "successor", Statement: "successor supplies the child's shared source"}
	try := func(q PinnedRequest) *PinnedResult {
		t.Helper()
		r, err := PinnedBinding(q)
		if err != nil {
			t.Fatal(err)
		}
		return r
	}
	refuse := func(q PinnedRequest, why string) {
		t.Helper()
		if _, err := PinnedBinding(q); err == nil || !strings.Contains(err.Error(), why) {
			t.Fatalf("expected %q, got %v", why, err)
		}
	}
	p := try(q)
	if p.Verdict != "preview" || len(p.Proof.SharedPaths) != 1 {
		t.Fatal(p)
	}
	b := rr.NewBudget()
	built, err := buildPinnedProof(q, b)
	if err != nil {
		t.Fatal(err)
	}
	want := wire(t, p.Proof)
	old := effectTuple(f.latest("old"))
	if !bytes.Equal(built.image, want) || store.SHA256HexBytes(want) != p.Plan ||
		built.original != old.direct("old", store.DependencyKindHard) || b.Used() == 0 {
		t.Fatal("structural image, identity or budget mismatch")
	}
	elevated, err := rr.NewEffectBudget(9 << 20)
	if err != nil {
		t.Fatal(err)
	}
	for _, invalid := range []*rr.Budget{nil, elevated} {
		if _, err := buildPinnedProof(q, invalid); err == nil {
			t.Fatal("accepted absent or elevated structural budget")
		}
	}
	short := rr.NewBudget()
	if err := short.Charge(rr.MaxTotalProofBytes - b.Used() + 1); err != nil {
		t.Fatal(err)
	}
	if got, err := buildPinnedProof(q, short); got != nil || rr.CodeOf(err) != rr.CodeLimitExceeded {
		t.Fatalf("expected typed structural limit, got %v", err)
	}
	capture := q
	q.Check = true
	refuse(q, "no accepted")
	q.Check = false
	q.Accept = "not-reviewed"
	refuse(q, "incorrect plan")
	q.Accept = p.Plan
	if try(q).Verdict != "accepted-pinned-binding" || try(q).Plan != p.Plan {
		t.Fatal("failed idempotent accept")
	}
	q.Accept = ""
	q.Check = true
	if try(q).Plan != p.Plan {
		t.Fatal("reader failed")
	}
	q.Statement += " revised"
	refuse(q, "conflicting")
	capture.Statement = q.Statement
	revised, err := buildPinnedProof(capture, rr.NewBudget())
	if err != nil || bytes.Equal(revised.image, want) {
		t.Fatalf("existing conflicting slot affected capture: %v", err)
	}
	f.write(s.src, "changed after review\n")
	f.commit("drift")
	refuse(q, "HEAD does not match")
	q.Pin = f.head()
	refuse(q, "child patch not present")
}
