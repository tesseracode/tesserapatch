package gitutil

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

func TestNativeAdditionLimits(t *testing.T) {
	const header = "diff --git a/%[1]s b/%[1]s\nnew file mode 100644\nindex 0000000..abcdef0\n--- /dev/null\n+++ b/%[1]s\n"
	var records strings.Builder
	for i := range nativeMaxRecords {
		fmt.Fprintf(&records, header, fmt.Sprint(i))
		records.WriteString("@@ -0,0 +1 @@\n+x\n")
	}
	if paths, err := NativeAdditionPaths(records.String()); err != nil || len(paths) != nativeMaxRecords {
		t.Fatalf("record boundary: %d %v", len(paths), err)
	}
	if _, err := NativeAdditionPaths(records.String() + "diff --git a/x b/x\n"); err == nil || !strings.Contains(err.Error(), "record limit") {
		t.Fatalf("record overflow: %v", err)
	}
	n := nativeMaxLines - 6
	full := fmt.Sprintf(header, "x") + fmt.Sprintf("@@ -0,0 +1,%d @@\n", n) + strings.Repeat("+x\n", n)
	if paths, err := NativeAdditionPaths(full); err != nil || len(paths) != 1 {
		t.Fatalf("line boundary: %v", err)
	}
	for _, tail := range []string{"+x", "+x\n"} {
		if paths, err := NativeAdditionPaths(full + tail); err == nil || paths != nil {
			t.Fatalf("line overflow: %v", err)
		}
	}
}

func TestNativeAdditionPaths(t *testing.T) {
	const one = "diff --git a/one b/one\nnew file mode 100644\nindex 0000000..abcdef0\n--- /dev/null\n+++ b/one\n@@ -0,0 +1 @@\n+value\n"
	quoted := strings.NewReplacer("a/one", `"a/\157ne"`, "b/one", `"b/\157ne"`).Replace(one)
	got, err := NativeAdditionPaths(quoted + strings.ReplaceAll(one, "one", "One"))
	if err != nil || !slices.Equal(got, []string{"one", "One"}) {
		t.Fatalf("literal destinations: %q %v", got, err)
	}
	const marker = "\\ No newline at end of file\n"
	newline := strings.Replace(one, "+value", "+", 1)
	tab := strings.NewReplacer("a/one", `"a/one\textra"`, "b/one", `"b/one\textra"`).Replace(one)
	for patch, want := range map[string]string{newline: "one", one + marker: "one", tab: "one\textra"} {
		if paths, err := NativeAdditionPaths(patch); err != nil || !slices.Equal(paths, []string{want}) {
			t.Fatalf("expected %q: %q %v", want, paths, err)
		}
	}
	for name, patch := range map[string]string{
		"empty":               newline + marker,
		"raw tab":             strings.ReplaceAll(one, "one", "one\textra"),
		"raw destination tab": strings.Replace(tab, `+++ "b/one\textra"`, "+++ b/one\textra", 1),
		"duplicate":           one + quoted,
		"mixed":               one + "diff --git a/two b/two\n--- a/two\n+++ b/two\n@@ -1 +1 @@\n-a\n+b\n",
		"invalid hunk":        strings.Replace(one, "@@", "xx", 1),
		"extra payload":       one + "+extra\n",
		"executable":          strings.Replace(one, "100644", "100755", 1),
		"line budget":         strings.Repeat("\n", nativeMaxLines+1),
	} {
		if paths, err := NativeAdditionPaths(patch); err == nil || paths != nil {
			t.Fatalf("%s: %q %v", name, paths, err)
		}
	}
}
