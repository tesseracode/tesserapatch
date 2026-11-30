package workflow

// A5-T115 determinism: A5-T113/A5-T114-class reports under --all in
// both topological orders, standalone, and through a JSON round-trip
// carry identical A3 details in identical order.

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/tesseracode/tesserapatch/internal/gitutil"
)

// a5T115Fixture is a5TwoExplained with the second explained parent named
// sdk, so "asdk" sorts before provider in --all and "zsdk" after it.
func a5T115Fixture(t *testing.T, sdk string) *a5Fixture {
	fx := newA5Fixture(t)
	fx.feature(sdk)
	fx.land(sdk, a5SDK, a5Body("SDKP"), true)
	fx.upgrade()
	fx.feature("client", "provider", sdk)
	fx.fLanding = fx.land("client", a5Client, a5Body("CLIENT"), true)
	return fx
}

// a5T115View is the order-sensitive A3 surface of a report with object
// names and the sdk slug normalized.
func a5T115View(t *testing.T, r *VerifyReport, sdk string) string {
	t.Helper()
	if r == nil {
		t.Fatal("no client report")
	}
	v := struct {
		Exit         int
		FailedAt     string
		Parent       string
		V7           string
		Advisories   []VerifyAdvisory
		Explanations any
	}{r.ExitCode, string(r.FailedAt), r.ParentSlug, checkByID(t, r, CheckRecipeReplayClean).Remediation, r.Advisories, r.ClosureExplanations}
	blob, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return a5HexRE.ReplaceAllString(strings.ReplaceAll(string(blob), sdk, "SDK"), "<oid>")
}

func a5T115RoundTrip(t *testing.T, r *VerifyReport) {
	t.Helper()
	one, err := json.Marshal(r)
	if err != nil {
		t.Fatal(err)
	}
	var back VerifyReport
	if err := json.Unmarshal(one, &back); err != nil {
		t.Fatal(err)
	}
	two, err := json.Marshal(&back)
	if err != nil {
		t.Fatal(err)
	}
	if string(one) != string(two) {
		t.Fatalf("JSON round-trip changed the report:\n%s\n%s", one, two)
	}
}

func a5T115(refused bool) func(*testing.T, a5Leaf) {
	return func(t *testing.T, _ a5Leaf) {
		if refused {
			oldHook, oldLs := a3RunStateHook, a3LsTreeHook
			defer func() { a3RunStateHook, a3LsTreeHook = oldHook, oldLs }()
			failed := ""
			// One G1 listing failure per run: the first uncached read.
			a3RunStateHook = func(*a3RunState) { failed = "" }
			a3LsTreeHook = func(root, oid string) ([]gitutil.TreeEntry, gitutil.EvidenceGitResult, error) {
				if failed == "" {
					failed = oid
					return nil, gitutil.EvidenceGitResult{Ran: true, ExitCode: 128, Stderr: "fatal: not a tree object\n"}, errors.New("exit status 128")
				}
				return oldLs(root, oid)
			}
		}
		var views []string
		for _, sdk := range []string{"asdk", "zsdk"} {
			fx := a5T115Fixture(t, sdk)
			stand := fx.verify("client")
			// Members are visited in bytewise slug order, whatever the
			// --all order: the first refused member and the explanation
			// order follow the slugs.
			first, second := sdk, "provider"
			if second < first {
				first, second = second, first
			}
			if refused {
				a5RequireRefused(t, stand, first, "object-missing")
			} else {
				ex := stand.ClosureExplanations
				if stand.ExitCode != 0 || len(ex) != 2 || ex[0].Member != first || ex[1].Member != second {
					t.Fatalf("%s: want explanations [%s %s], got exit=%d %+v", sdk, first, second, stand.ExitCode, ex)
				}
			}
			a5T115RoundTrip(t, stand)
			agg, err := RunVerifyAll(fx.s, VerifyOptions{NoWrite: true})
			if err != nil {
				t.Fatalf("RunVerifyAll: %v", err)
			}
			var order []string
			var client *VerifyReport
			for _, e := range agg.Features {
				order = append(order, e.Slug)
				if e.Slug == "client" {
					client = e.Report
				}
			}
			// The two orders must really differ around provider.
			pi, si := strings.Index(strings.Join(order, ","), "provider"), strings.Index(strings.Join(order, ","), sdk)
			if (sdk == "asdk") != (si < pi) {
				t.Fatalf("%s: --all order %v does not exercise the intended order", sdk, order)
			}
			a5T115RoundTrip(t, client)
			again := fx.verify("client")
			v := a5T115View(t, stand, sdk)
			for i, r := range []*VerifyReport{client, again} {
				if got := a5T115View(t, r, sdk); got != v {
					t.Fatalf("%s: A3 report differs (run %d):\n%s\n%s", sdk, i, v, got)
				}
			}
			views = append(views, v)
		}
		if views[0] == views[1] {
			t.Fatalf("the two orders did not change the slug-ordered surface: %s", views[0])
		}
	}
}

func a5T115Leaves(add a5Register) {
	add("A5-T115/explained", a5Bind1(a5T115, false))
	add("A5-T115/refused-listing", a5Bind1(a5T115, true))
}
