package workflow

import (
	"strings"
	"testing"
)

// Native control for the legacy V10 reader, not a platform branch in
// D48 admission. mktree -z preserves the imported NFD name byte for byte.
func TestA5T63DarwinLegacyLookupLoss(t *testing.T) {
	r := newA5Tree(t)
	const name = "cafe\u0301.go"
	tree := r.mk([3]string{"100644", name, "blob:existing\n"})
	ctx := &verifyRunContext{root: r.dir, floorOK: true}
	op := RecipeOperation{Type: "write-file", Path: name, Content: "different\n", PreimageHash: a5Empty()}
	mustGit(t, r.dir, "config", "core.precomposeUnicode", "false")
	if ok, msg, _ := ctx.preimageAtTree(tree, "target", 0, op); ok || !strings.Contains(msg, "new-file collision") {
		t.Fatalf("byte-exact collision missing: %v %q", ok, msg)
	}
	mustGit(t, r.dir, "config", "core.precomposeUnicode", "true")
	if _, found, err := ctx.blobAtTree(tree, name); err != nil || found {
		t.Fatalf("expected the legacy absent answer for the same NFD bytes: found=%v err=%v", found, err)
	}
	if ok, msg, _ := ctx.preimageAtTree(tree, "target", 0, op); !ok || msg != "" {
		t.Fatalf("expected the legacy V10 false pass: %v %q", ok, msg)
	}
}
