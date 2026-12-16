package recipereceipt

import (
	"strconv"
	"strings"
	"testing"
)

func attributionMessage(width int) string {
	return "Title\n\nBody\nmore\n\nTpatch-Feature: demo\nTpatch-Patch-SHA: " + strings.Repeat("a", 64) +
		"\nTpatch-Recipe-SHA: " + strings.Repeat("b", 64) + "\nTpatch-Base-Commit: " + strings.Repeat("c", width) +
		"\n\nCo-authored-by: A B <a._+-@a-b.c>"
}

func TestCorrectionAttributionGrammar(t *testing.T) {
	for _, width := range []int{40, 64} {
		msg := attributionMessage(width)
		for _, good := range []string{msg, msg + "\n", strings.ReplaceAll(msg+"\n", "\n", "\r\n"), strings.Replace(msg, "A B", "A", 1)} {
			got, ok := parseAttribution(good, width)
			if !ok || got.Feature[0] != "demo" || len(ParseLandingTrailers(good).Feature) != 0 {
				t.Fatalf("attribution/native disagreement: %q", good)
			}
		}
		if _, ok := parseAttribution(msg, 104-width); ok {
			t.Fatal("wrong OID width accepted")
		}
	}
	msg := attributionMessage(40)
	for _, pair := range [][2]string{
		{"Title", ""}, {"Title", " \t"}, {"Title", "\nTitle"}, {"Title", "xTPATCH-foo"}, {"Body", "xCO-AUTHORED-BY!"},
		{"Body", "Body\rx"}, {"Body", "Body\x1e"}, {"Body", "Body\x1f"}, {"Body", "Body\x00"},
		{"\n\nBody", "\n\n\nBody"}, {"\n\nBody", "\n \nBody"}, {"\n\nTpatch", "\nTpatch"}, {"\n\nTpatch", "\n\n\nTpatch"},
		{"\n\nCo", "\n\n\nCo"}, {"\n\nCo", "\nCo"}, {"demo", "Demo"}, {"demo", "demo "}, {"demo", "demo\nTpatch-Feature: demo"},
		{"demo", ""}, {"demo", "demo\n folded"}, {"Patch-SHA: ", "Patch-SHA="}, {"Patch-SHA", "patch-SHA"},
		{"Patch-SHA", "Recipe-SHA"}, {strings.Repeat("b", 64), "none"}, {"aaa", "Aaa"}, {"ccc", "cc"},
		{"A B", " A B"}, {"A B", "A B "}, {"A B", ""}, {"A B", "A<B"}, {"A B", "Å"}, {"A B", "A\tB"},
		{"a._+-", ""}, {"a._+-", "a@"}, {"a-b.c", "a..c"}, {"a-b.c", "-a.c"}, {"a-b.c", "a.c-"}, {"a-b.c", "a_b"},
		{">", "> "}, {">", ">\n\n"}, {">", ">\nextra"}, {">", ">\x00hidden"}, {">", ">\nCo-authored-by: A <a@b>"},
	} {
		bad := strings.Replace(msg, pair[0], pair[1], 1)
		if _, ok := parseAttribution(bad, 40); ok {
			t.Errorf("accepted mutation %q", pair)
		}
	}
	lines := strings.Split(msg, "\n")
	lines[6], lines[7] = lines[7], lines[6]
	if _, ok := parseAttribution(strings.Join(lines, "\n"), 40); ok {
		t.Fatal("reordered digests")
	}
}

func TestCorrectionAttributionObject(t *testing.T) {
	dir := newRepo(t, "sha1")
	writeT(t, dir, "a", "one", 0644)
	parent := commitT(t, dir, "base")
	writeT(t, dir, "a", "two", 0644)
	head := commitT(t, dir, attributionMessage(40))
	r := openT(t, dir)
	hint := TrailerCommit{OID: head, Parents: []string{parent}}
	size, err := strconv.ParseInt(gitT(t, dir, "cat-file", "-s", head), 10, 64)
	if err != nil {
		t.Fatal(err)
	}
	b := NewBudget()
	if err := b.Charge(MaxTotalProofBytes - size); err != nil {
		t.Fatal(err)
	}
	if _, ok, err := r.CorrectionAttribution(head, hint, b); !ok || err != nil || b.Used() != MaxTotalProofBytes {
		t.Fatalf("exact charge: %v %d", err, b.Used())
	}
	if _, _, err := r.CorrectionAttribution(head, hint, b); CodeOf(err) != CodeLimitExceeded {
		t.Fatalf("budget: %v", err)
	}
	if _, _, err := r.CorrectionAttribution(parent, hint, NewBudget()); err == nil {
		t.Fatal("unreachable")
	}
	hint.Parents = nil
	if _, _, err := r.CorrectionAttribution(head, hint, NewBudget()); err == nil {
		t.Fatal("missing parent")
	}
	for _, oid := range []string{head[:12], gitT(t, dir, "rev-parse", "HEAD^{tree}")} {
		if _, _, err := r.CorrectionAttribution(oid, TrailerCommit{OID: oid}, NewBudget()); err == nil {
			t.Fatalf("invalid commit %s", oid)
		}
	}
}
