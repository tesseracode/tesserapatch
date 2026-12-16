//go:build (darwin && !ios) || (linux && !android)

package bindingcorrect

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/tesseracode/tesserapatch/internal/store"
)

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
	f.write(s.src, "changed after review\n")
	f.commit("drift")
	refuse(q, "HEAD does not match")
	q.Pin = f.head()
	refuse(q, "child patch not present")
}
