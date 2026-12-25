package gitutil

import "testing"

func TestCompactTextRecord(t *testing.T) {
	const eof = "\\ No newline at end of file\n"
	const header = "diff --git a/a b/a\n--- a/a\n+++ b/a\n"
	const change = "@@ -1 +1 @@\n"
	for _, tc := range []struct {
		body string
		want bool
	}{
		{change + "-old\n" + eof + "+new\n", true},
		{change + "-old\n+new\n" + eof, true},
		{change + "-old\n" + eof + "+new\n" + eof, true},
		{change + "--- a/other\n+++ b/other\n", true},
		{change + " unchanged\n", false},
		{change + "-\n" + eof + "+new\n", false},
		{"@@ -1,2 +1 @@\n-old\n" + eof + "-more\n+new\n", false},
		{"@@ -1 +1,2 @@\n-old\n+new\n" + eof + "+more\n", false},
		{change + "-old\n+new\n" + eof + "@@ -2 +2 @@\n-x\n+y\n", false},
	} {
		if CompactTextRecord(header+tc.body, PatchEffect{Path: "a", ChangeKind: ChangeKindModify}) != tc.want {
			t.Errorf("body %q: want %t", tc.body, tc.want)
		}

	}
}

func TestCompactEmptyRecord(t *testing.T) {
	effect := PatchEffect{Path: "a", ChangeKind: ChangeKindAdd}
	const head = "diff --git a/a b/a\nnew file mode 100644\n"
	for index, want := range map[string]bool{
		"0000000..e69de29": true, "0000000..473a0f4": true,
		"0000000..e69de28": false, "0000001..e69de29": false,
		"0000000..0000000": false, "000000..e69de29": false,
	} {
		if CompactTextRecord(head+"index "+index+"\n", effect) != want {
			t.Errorf("index %q: want %t", index, want)
		}
	}
	effect.Path = "other"
	if CompactTextRecord(head+"index 0000000..e69de29\n", effect) {
		t.Fatal("accepted unrelated empty path")
	}
}
