package workflow

// Injected A5-T98 confinement leaves for TestA5Windows (mandatory on
// every OS; the real symlink/junction variant is the optional A5-T121).

import (
	"path/filepath"
	"strings"
	"testing"
)

// a5T98Run verifies mk's target through a recording decorator.
func a5T98Run(t *testing.T, mk func(*testing.T) (*a5Fixture, string), dress func(*a5ScriptMeta)) (*VerifyReport, *a5ScriptMeta, *a3RunState, []string) {
	t.Helper()
	oldMeta, oldHook := a3NewRootMeta, a3RunStateHook
	defer func() { a3NewRootMeta, a3RunStateHook = oldMeta, oldHook }()
	var m *a5ScriptMeta
	var st *a3RunState
	var rels []string
	a3NewRootMeta = func() rootMeta {
		m = &a5ScriptMeta{inner: oldMeta()}
		m.onDep = func(rel string) { rels = append(rels, rel) }
		if dress != nil {
			dress(m)
		}
		return m
	}
	a3RunStateHook = func(s *a3RunState) { st = s }
	fx, slug := mk(t)
	r := fx.verify(slug)
	if m == nil || st == nil {
		t.Fatal("the decorated adapter was not installed")
	}
	for _, rel := range rels {
		if filepath.IsAbs(rel) || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) ||
			strings.Contains(rel, string(filepath.Separator)+".."+string(filepath.Separator)) || strings.HasSuffix(rel, string(filepath.Separator)+"..") {
			t.Fatalf("the W observer saw a non-confined prefix %q", rel)
		}
	}
	return r, m, st, rels
}

// a5T98DirLink: the first dependency directory ("src" in the row; the
// fixture's "product") is observed as a link/reparse entry.
func a5T98DirLink(t *testing.T, _ a5Leaf) {
	r, _, _, rels := a5T98Run(t, a5OneExplained, func(m *a5ScriptMeta) {
		m.onDepClass = func(rel, c string) string {
			if rel == "product" {
				return "other-type"
			}
			return c
		}
	})
	a5RequireRefused(t, r, "provider", "path-alias-hazard")
	v7 := checkByID(t, r, CheckRecipeReplayClean)
	if !strings.Contains(v7.Remediation, "execution-type") || !strings.Contains(v7.Remediation, `"product"`) {
		t.Fatalf("want execution-type at the linked prefix: %s", v7.Remediation)
	}
	sawDir := false
	for _, rel := range rels {
		if rel == "product" {
			sawDir = true
		}
		if strings.HasPrefix(rel, "product"+string(filepath.Separator)) {
			t.Fatalf("observed %q below the link/reparse entry", rel)
		}
	}
	if !sawDir {
		t.Fatalf("the injected prefix was never observed: %v", rels)
	}
}

// a5T98Root: initial root non-link/non-reparse admission failures. A
// known link/reparse root is never opened (Latch); an unsupported
// classification refuses locally (no latch).
func a5T98Root(arm string) func(*testing.T, a5Leaf) {
	return func(t *testing.T, _ a5Leaf) {
		r, m, st, rels := a5T98Run(t, a5OneExplained, func(m *a5ScriptMeta) {
			m.onPath = func(k int, o a3RootObs) a3RootObs {
				if k != 4 { // W1 pre-open, after acquisition + D47 endpoints
					return o
				}
				if arm == "link-reparse" {
					return a5WrongType
				}
				return a5Local
			}
		})
		if m.openN != 0 || m.deps != 0 || len(rels) != 0 {
			t.Fatalf("root opened (%d) or read (%d) after a failed W1 root classification", m.openN, m.deps)
		}
		if arm == "link-reparse" {
			a5RequireRefused(t, r, "provider", "context-invalidated")
			if st.latch == nil {
				t.Fatal("a link/reparse root did not latch")
			}
			return
		}
		a5RequireRefused(t, r, "provider", "path-alias-hazard")
		v7 := checkByID(t, r, CheckRecipeReplayClean)
		if !strings.Contains(v7.Remediation, "A3 requires physical evidence for dependency paths: evidence-unavailable: root identity in shadow-base@W1") {
			t.Fatalf("unsupported root classification is not the root-local refusal: %s", v7.Remediation)
		}
		if st.latch != nil {
			t.Fatalf("a Local root result latched: %v", st.latch)
		}
	}
}

// a5T98Lexical: a lexically vetoed envelope makes zero W-observer calls
// (U16-45); acquisition and finalizer observations are outside W.
func a5T98Lexical(path, token, class string) func(*testing.T, a5Leaf) {
	return func(t *testing.T, _ a5Leaf) {
		mk := func(t *testing.T) (*a5Fixture, string) {
			fx := newA5Fixture(t)
			fx.upgrade()
			fx.feature("client", "provider")
			fx.fLanding = fx.a5LandOps("client", []RecipeOperation{{PreimageHash: a5Empty(), Type: "write-file", Path: path, Content: "veto\n"}}, a5Client, a5Body("CLIENT"))
			return fx, "client"
		}
		r, m, st, rels := a5T98Run(t, mk, nil)
		if m.openN != 0 || m.handleN != 0 || m.deps != 0 || len(rels) != 0 {
			t.Fatalf("W observer calls under a lexical veto: opens %d handles %d deps %d", m.openN, m.handleN, m.deps)
		}
		if len(st.allocs) == 0 || st.allocs[0].w1 == nil || strings.Join(st.allocs[0].w1.trace, ",") != "lexical-veto" {
			t.Fatalf("W1 did not record lexical-veto")
		}
		if m.pathN < 1 {
			t.Fatalf("the allocation's acquisition (outside W) was not observed")
		}
		a5RequireRefused(t, r, "provider", token)
		v7 := checkByID(t, r, CheckRecipeReplayClean)
		if !strings.Contains(v7.Remediation, class) {
			t.Fatalf("lexical refusal lacks %q: %s", class, v7.Remediation)
		}
	}
}

func a5T98Leaves(add a5Register) {
	add("A5-T98/injected/src-link-reparse", a5Fixed(a5T98DirLink))
	add("A5-T98/injected/root-link-reparse-never-opened", a5Bind1(a5T98Root, "link-reparse"))
	add("A5-T98/injected/root-unsupported-classification", a5Bind1(a5T98Root, "unsupported"))
	add("A5-T98/injected/lexical-veto/dotdot", a5Bind3(a5T98Lexical, "a/../b", "non-canonical-path", "non-canonical-path"))
	add("A5-T98/injected/lexical-veto/colon", a5Bind3(a5T98Lexical, ":x", "non-canonical-path", "non-canonical-path"))
	add("A5-T98/injected/lexical-veto/backslash", a5Bind3(a5T98Lexical, `a\b`, "path-alias-hazard", "platform-spelling"))
}

// a5T97: wrong physical type, injected on every platform. Known
// mismatches refuse execution-type naming the tree type and observed
// class; an unsupported classification refuses evidence-unavailable.
// No read below either prefix.
func a5T97(target, class, token, want string) func(*testing.T, a5Leaf) {
	return func(t *testing.T, _ a5Leaf) {
		rel := filepath.FromSlash(target)
		r, _, _, rels := a5T98Run(t, a5OneExplained, func(m *a5ScriptMeta) {
			m.onDepClass = func(got, c string) string {
				if got == rel {
					return class
				}
				return c
			}
		})
		a5RequireRefused(t, r, "provider", token)
		v7 := checkByID(t, r, CheckRecipeReplayClean)
		if token == "path-alias-hazard" && want == "execution-type" && !strings.Contains(v7.Remediation, "; found "+class) {
			t.Fatalf("execution-type detail lacks the observed class %q: %s", class, v7.Remediation)
		}
		if !strings.Contains(v7.Remediation, want) || !strings.Contains(v7.Remediation, `"`+target+`"`) {
			t.Fatalf("want %q at %q: %s", want, target, v7.Remediation)
		}
		for _, got := range rels {
			if strings.HasPrefix(got, rel+string(filepath.Separator)) {
				t.Fatalf("read %q below the mistyped prefix", got)
			}
		}
	}
}

func a5T97Leaves(add a5Register) {
	add("A5-T97/injected/blob-as-dir", a5Bind4(a5T97, a5Provider, "dir", "path-alias-hazard", "execution-type"))
	add("A5-T97/injected/blob-as-link-reparse", a5Bind4(a5T97, a5Provider, "other-type", "path-alias-hazard", "execution-type"))
	add("A5-T97/injected/tree-as-file", a5Bind4(a5T97, "product", "file", "path-alias-hazard", "execution-type"))
	add("A5-T97/injected/tree-as-junction", a5Bind4(a5T97, "product", "other-type", "path-alias-hazard", "execution-type"))
	add("A5-T97/injected/unsupported-classification", a5Bind4(a5T97, a5Provider, "unsupported", "path-alias-hazard", "evidence-unavailable"))
}
