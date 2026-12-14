package bindingcorrect

import (
	"strings"

	"github.com/tesseracode/tesserapatch/internal/recipeinventory"
)

// Transaction-owned infrastructure is inspected independently, not hashed as
// a reviewed input. Otherwise creating the locks/lane/final would stale the
// very plan being published, and an exact prepared resume could never match.
// The snapshot still rechecks all observed identities within each assessment.
func (a *assessment) planBindings() []recipeinventory.Binding {
	omit := func(p string) bool {
		for _, prefix := range []string{
			".tpatch/locks", ".tpatch/local",
			featureRel(a.slug, "artifacts/identity-receipts"),
		} {
			if p == prefix || strings.HasPrefix(p, prefix+"/") {
				return true
			}
		}
		return false
	}
	var out []recipeinventory.Binding
	for _, b := range a.wsBindings {
		if omit(b.Path) {
			continue
		}
		if b.Kind == "directory" && b.Listed {
			b.Names = append([]string(nil), b.Names...)
			names := b.Names[:0]
			for _, name := range b.Names {
				p := b.Path + "/" + name
				if b.Path == "." {
					p = name
				}
				if !omit(p) {
					names = append(names, name)
				}
			}
			b.Names = names
		}
		out = append(out, b)
	}
	return out
}
