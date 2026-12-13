package cli

import (
	"go/build/constraint"
	"os"
	"runtime"
	"strings"
	"testing"

	"github.com/tesseracode/tesserapatch/internal/recipereceipt"
)

// rbPortableRefusal is the barrier's refusal on a host whose lane reads
// are not qualified: a present lane root refuses without being read.
const rbPortableRefusal = "workspace-unsafe: " + recipereceipt.RecipeLaneRoot + " cannot be inspected safely on this host"

// rbQualifiedHost reports whether the running host satisfies the
// //go:build line of file, a package source compiled only on qualified
// hosts, so a test asserts that package's own platform contract rather
// than a copy of it.
func rbQualifiedHost(t *testing.T, file string) bool {
	t.Helper()
	src, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	line, _, _ := strings.Cut(string(src), "\n")
	line = strings.TrimRight(line, "\r")
	if !constraint.IsGoBuild(line) {
		t.Fatalf("%s: first line %q is not a //go:build line", file, line)
	}
	expr, err := constraint.Parse(line)
	if err != nil {
		t.Fatal(err)
	}
	goos := runtime.GOOS
	return expr.Eval(func(tag string) bool {
		return tag == goos || tag == runtime.GOARCH ||
			tag == "linux" && goos == "android" || tag == "darwin" && goos == "ios"
	})
}

// rbNativeLanes reports a host whose #19 lane reads are qualified; on
// any other host the barrier and recover refuse a present lane root.
func rbNativeLanes(t *testing.T) bool {
	t.Helper()
	return rbQualifiedHost(t, "../recipereceipt/lane_open_unix.go")
}

// rbAssessHost reports a host whose native snapshot is qualified for
// recipe assessment; elsewhere assess and adopt refuse before discovery.
func rbAssessHost(t *testing.T) bool {
	t.Helper()
	return rbQualifiedHost(t, "../recipeassess/host_unix.go")
}
