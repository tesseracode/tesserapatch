package recipereceipt

import (
	"errors"
	"io/fs"
	"os"
	"reflect"
	"strings"
	"testing"
)

const (
	genericBarrierTail    = "; ordinary commands refuse while a receipt lane is pending or unrecognized; inspect read-only with tpatch recipe recover <slug>"
	correctionBarrierTail = "; ordinary commands refuse while receipt work is pending; preserve evidence before deliberate recovery"
)

func correctionLaneView() *fakeLaneReader {
	return &fakeLaneReader{
		dirs: map[string][]string{
			RecipeLaneRoot:                        {"demo", "other"},
			laneRoot + "demo":                     {"binding-correction"},
			laneRoot + "demo/binding-correction":  {"journal.json"},
			laneRoot + "other":                    {"binding-correction"},
			laneRoot + "other/binding-correction": {},
		},
		shape: map[string]bool{}, kinds: map[string]fs.FileMode{}, errs: map[string]error{},
	}
}

var (
	demoCorrectionPending = LaneFinding{Code: CodeRecoveryRequired, Slug: "demo", Kind: LaneKindCorrection,
		Detail: laneRoot + "demo/binding-correction holds pending binding-correction evidence (not decoded)"}
	otherCorrectionEmpty = LaneFinding{Code: CodeEmptyLane, Slug: "other", Kind: LaneKindCorrection,
		Detail: laneRoot + "other/binding-correction is empty and unjournaled; neither evidence nor pending work"}
)

// TestCorrectionFinding pins both branches of correctionFinding: a
// nonempty correction lane is pending work, an empty one is only a
// diagnostic (P3-11, review mutation M2).
func TestCorrectionFinding(t *testing.T) {
	rel := laneRoot + "demo/binding-correction"
	if got := correctionFinding("demo", rel, true); got != demoCorrectionPending {
		t.Fatalf("nonempty: %+v", got)
	}
	want := LaneFinding{Code: CodeEmptyLane, Slug: "demo", Kind: LaneKindCorrection,
		Detail: rel + " is empty and unjournaled; neither evidence nor pending work"}
	if got := correctionFinding("demo", rel, false); got != want {
		t.Fatalf("empty: %+v", got)
	}
	if r := LaneRefusal([]LaneFinding{want}); r != nil {
		t.Fatalf("an empty correction lane refused: %v", r)
	}
}

// TestClassifyCorrectionLanesSubjectAdmission: only the subject's own
// binding-correction lane is admitted, and only for that subject; every
// other lane, including the subject's recipe lane, still participates
// (P3-11, review mutation M1).
func TestClassifyCorrectionLanesSubjectAdmission(t *testing.T) {
	for _, tc := range []struct {
		name, subject string
		edit          func(*fakeLaneReader)
		refusal       *Refusal
		findings      []LaneFinding
		unread        string
	}{
		{name: "ordinary barrier", subject: "",
			refusal:  &Refusal{Code: CodeRecoveryRequired, Exit: ExitPolicy, Detail: demoCorrectionPending.Detail},
			findings: []LaneFinding{demoCorrectionPending, otherCorrectionEmpty}},
		{name: "subject admitted", subject: "demo",
			findings: []LaneFinding{otherCorrectionEmpty}, unread: laneRoot + "demo/binding-correction"},
		{name: "other subject", subject: "other",
			refusal:  &Refusal{Code: CodeRecoveryRequired, Exit: ExitPolicy, Detail: demoCorrectionPending.Detail},
			findings: []LaneFinding{demoCorrectionPending}, unread: laneRoot + "other/binding-correction"},
		{name: "subject lane shape admitted", subject: "demo",
			edit:     func(f *fakeLaneReader) { f.shape[laneRoot+"demo/binding-correction"] = true },
			findings: []LaneFinding{otherCorrectionEmpty}},
		{name: "lane shape without subject", subject: "",
			edit: func(f *fakeLaneReader) { f.shape[laneRoot+"demo/binding-correction"] = true },
			refusal: &Refusal{Code: CodeRecoveryConflict, Exit: ExitPolicy,
				Detail: laneRoot + "demo/binding-correction is not a plain lane directory"}},
		{name: "subject recipe lane not admitted", subject: "demo",
			edit: func(f *fakeLaneReader) {
				f.dirs[laneRoot+"demo"] = []string{"binding-correction", "recipe-txn"}
				f.dirs[laneRoot+"demo/recipe-txn"] = []string{"journal.json"}
			},
			refusal: &Refusal{Code: CodeRecoveryRequired, Exit: ExitPolicy,
				Detail: laneRoot + "demo/recipe-txn holds journal.json, so a recipe transaction may be pending (not decoded)"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := correctionLaneView()
			if tc.edit != nil {
				tc.edit(r)
			}
			ref, findings, err := ClassifyCorrectionLanes(r, tc.subject)
			if err != nil || !reflect.DeepEqual(ref, tc.refusal) {
				t.Fatalf("refusal %+v %v, want %+v", ref, err, tc.refusal)
			}
			if tc.findings != nil && !reflect.DeepEqual(findings, tc.findings) {
				t.Fatalf("findings %+v, want %+v", findings, tc.findings)
			}
			for _, c := range r.calls {
				if tc.unread != "" && c == "dir "+tc.unread {
					t.Fatalf("the admitted lane %s was read: %v", tc.unread, r.calls)
				}
			}
		})
	}
	if _, _, err := ClassifyCorrectionLanes(correctionLaneView(), "demo"); err != nil {
		t.Fatal(err)
	}
	boom := errors.New("boom")
	r := correctionLaneView()
	r.errs[laneRoot+"other/binding-correction"] = boom
	if _, _, err := ClassifyCorrectionLanes(r, "demo"); !errors.Is(err, boom) {
		t.Fatalf("a read error on another correction lane: %v", err)
	}
}

// TestCheckCorrectionLanesSubjectAdmission is the native walker's
// mirror of the bound-view admission above.
func TestCheckCorrectionLanesSubjectAdmission(t *testing.T) {
	requireNativeLanes(t)
	l := newLaneTree(t)
	l.write(laneRoot + "demo/binding-correction/journal.json")
	l.mkdir(laneRoot + "other/binding-correction")
	image := l.image()
	diagnostics, err := CheckCorrectionLanes(l.root, "demo")
	if err != nil || !reflect.DeepEqual(diagnostics, []LaneFinding{otherCorrectionEmpty}) {
		t.Fatalf("subject demo: %+v %v", diagnostics, err)
	}
	_, err = CheckCorrectionLanes(l.root, "")
	b, ok := AsBarrierError(err)
	if !ok || b.Kind != LaneKindCorrection || b.Refusal.Code != CodeRecoveryRequired || b.Refusal.Detail != demoCorrectionPending.Detail {
		t.Fatalf("ordinary barrier: %v", err)
	}
	if _, err := CheckCorrectionLanes(l.root, "other"); err == nil {
		t.Fatal("another subject admitted demo's lane")
	}
	if l.image() != image {
		t.Fatal("the probe changed the tree")
	}
}

// TestBarrierAdviceIsTyped: the recovery advice follows the lane kind
// the refusal concerns, never the refusal's message text (P3-6). A
// feature may be named binding-correction, and an unrecognized lane
// entry may carry that word.
func TestBarrierAdviceIsTyped(t *testing.T) {
	requireNativeLanes(t)
	for _, tc := range []struct {
		name  string
		build func(*laneTree)
		kind  LaneKind
		code  Code
	}{
		{"recipe lane of a feature named binding-correction", func(l *laneTree) {
			l.write(laneRoot + "binding-correction/recipe-txn/journal.json")
		}, LaneKindRecipe, CodeRecoveryRequired},
		{"unrecognized entry naming binding-correction", func(l *laneTree) {
			l.write(laneRoot + "demo/binding-correction.bak")
		}, LaneKindUnknown, CodeRecoveryConflict},
		{"pending correction lane", func(l *laneTree) {
			l.write(laneRoot + "demo/binding-correction/journal.json")
		}, LaneKindCorrection, CodeRecoveryRequired},
		{"correction lane not a directory", func(l *laneTree) {
			l.write(laneRoot + "demo/binding-correction")
		}, LaneKindCorrection, CodeRecoveryConflict},
		{"recipe journal not a regular file", func(l *laneTree) {
			l.mkdir(laneRoot + "demo/recipe-txn/journal.json")
		}, LaneKindRecipe, CodeRecoveryConflict},
		{"more than one pending lane", func(l *laneTree) {
			l.write(laneRoot + "demo/binding-correction/journal.json")
			l.write(laneRoot + "other/recipe-txn/journal.json")
		}, LaneKindUnknown, CodeRecoveryConflict},
	} {
		t.Run(tc.name, func(t *testing.T) {
			l := newLaneTree(t)
			tc.build(l)
			_, err := CheckCorrectionLanes(l.root, "")
			b, ok := AsBarrierError(err)
			if !ok || b.Kind != tc.kind || b.Refusal.Code != tc.code {
				t.Fatalf("got %v (%+v), want kind %q code %s", err, b, tc.kind, tc.code)
			}
			tail := genericBarrierTail
			if tc.kind == LaneKindCorrection {
				tail = correctionBarrierTail
			}
			if !strings.Contains(err.Error(), tail) {
				t.Fatalf("advice for kind %q: %s", tc.kind, err)
			}
		})
	}
	// The advice is typed: detail text alone never selects it.
	b := &BarrierError{Refusal: &Refusal{Code: CodeRecoveryConflict, Exit: ExitPolicy, Detail: "binding-correction"}}
	if !strings.Contains(b.Error(), genericBarrierTail) {
		t.Fatalf("untyped barrier: %s", b)
	}
	b.Kind = LaneKindCorrection
	b.Refusal.Detail = "x"
	if !strings.Contains(b.Error(), correctionBarrierTail) {
		t.Fatalf("typed barrier: %s", b)
	}
}

// TestBarrierAdviceIOKind: a read failure inside a lane carries the kind
// of the lane entry being read.
func TestBarrierAdviceIOKind(t *testing.T) {
	requireNativeLanes(t)
	for _, tc := range []struct {
		entry string
		kind  LaneKind
	}{
		{"binding-correction", LaneKindCorrection},
		{"recipe-txn", LaneKindRecipe},
	} {
		t.Run(tc.entry, func(t *testing.T) {
			l := newLaneTree(t)
			l.write(laneRoot + "demo/" + tc.entry + "/journal.json")
			target := l.path(laneRoot + "demo/" + tc.entry)
			beforeLaneOpen = func(path string) {
				if path == target {
					if err := os.RemoveAll(target); err != nil {
						t.Error(err)
					}
				}
			}
			t.Cleanup(func() { beforeLaneOpen = func(string) {} })
			_, err := CheckCorrectionLanes(l.root, "")
			b, ok := AsBarrierError(err)
			if !ok || b.Kind != tc.kind || b.Refusal.Code != CodeWorkspaceUnsafe || !errors.Is(err, errLaneChanged) {
				t.Fatalf("got %v (%+v), want kind %q", err, b, tc.kind)
			}
		})
	}
}
