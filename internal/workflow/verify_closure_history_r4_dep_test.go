package workflow

import (
	"io/fs"
	"path/filepath"
	"strings"
	"testing"
)

// a5DirBitsInfo is a Root.Lstat result whose Go mode bits look like a
// plain directory while its platform metadata is of an unsupported type,
// so its reparse status cannot be established.
type a5DirBitsInfo struct{ a5FakeInfo }

func (a5DirBitsInfo) Sys() any { return struct{ unsupported bool }{true} }

// a5T97UnsupportedSys (A5-T97 "metadata whose reparse status cannot be
// established despite directory-like Go mode bits"; AE3 identity row
// "unsupported Sys()"): the provider blob's dependency class is produced
// by the product classifier from such metadata, never injected as a
// class string. It must refuse evidence-unavailable, not treat the
// directory bits as non-reparse proof (execution-type "dir").
func a5T97UnsupportedSys(t *testing.T, _ a5Leaf) {
	info := a5DirBitsInfo{a5FakeInfo{fs.ModeDir | 0o755}}
	if !info.Mode().IsDir() {
		t.Fatal("fixture metadata lacks directory mode bits")
	}
	if got := a3DepClass(info, nil, false, true); got != "dir" {
		t.Fatalf("supported directory metadata classified %q, want dir", got)
	}
	rel := filepath.FromSlash(a5Provider)
	classified := 0
	r, _, _, rels := a5T98Run(t, a5OneExplained, func(m *a5ScriptMeta) {
		m.onDepClass = func(got, c string) string {
			if got != rel {
				return c
			}
			classified++
			return a3DepClass(info, nil, false, false)
		}
	})
	if classified == 0 {
		t.Fatalf("the provider blob %q was never classified", a5Provider)
	}
	a5RequireRefused(t, r, "provider", "path-alias-hazard")
	v7 := checkByID(t, r, CheckRecipeReplayClean)
	for _, want := range []string{"evidence-unavailable", `"` + a5Provider + `"`, "; found unsupported"} {
		if !strings.Contains(v7.Remediation, want) {
			t.Fatalf("refusal lacks %q: %s", want, v7.Remediation)
		}
	}
	if strings.Contains(v7.Remediation, "execution-type") || strings.Contains(v7.Remediation, "; found dir") {
		t.Fatalf("directory bits accepted as proof: %s", v7.Remediation)
	}
	for _, got := range rels {
		if strings.HasPrefix(got, rel+string(filepath.Separator)) {
			t.Fatalf("read %q below the unsupported prefix", got)
		}
	}
}
