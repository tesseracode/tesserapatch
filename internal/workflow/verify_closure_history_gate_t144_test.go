package workflow

// TestA5Windows A5-T144 leaves: caller root-common establishment and the
// binding bracket's step-6a freshness (ADR-013 Amendment 5 D47).

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/tesseracode/tesserapatch/internal/store"
)

// a5Linked is a linked caller R under `main`.
type a5Linked struct {
	*a5Nat
	main, r, admin string
}

// newA5Linked builds main with a seed commit, adds the linked caller R
// (admin name "caller"), runs prep before the verify run context is
// constructed, then constructs it on R.
func newA5Linked(t *testing.T, prep func(l *a5Linked)) *a5Linked {
	t.Helper()
	f := newA5OverlapFixture(t)
	mustWriteFile(t, filepath.Join(f.root, filepath.FromSlash(a5Provider)), a5Body(""))
	mustGit(t, f.root, "add", "-A")
	mustGit(t, f.root, "commit", "-q", "-m", "product seed")
	r := filepath.Join(a5CanonicalDir(t), "caller")
	mustGit(t, f.root, "worktree", "add", "--detach", "-q", r, "HEAD")
	l := &a5Linked{main: f.root, r: r, admin: filepath.Join(f.root, ".git", "worktrees", "caller")}
	if _, err := os.Stat(filepath.Join(l.admin, "commondir")); err != nil {
		t.Fatalf("fixture: linked admin directory: %v", err)
	}
	if prep != nil {
		prep(l)
	}
	s, err := store.Open(r)
	if err != nil {
		t.Fatalf("store.Open(R): %v", err)
	}
	ctx := newVerifyRunContext(s)
	if ctx.a3 == nil {
		t.Fatalf("no A3 run state")
	}
	l.a5Nat = &a5Nat{t: t, f: &overlapFixture{t: t, s: s, root: r}, ctx: ctx,
		commit: mustGit(t, r, "rev-parse", "HEAD"), slug: "alpha"}
	return l
}

func (l *a5Linked) isGitfile(p string) bool { return p == filepath.Join(l.r, ".git") }

func (l *a5Linked) isCommondir(p string) bool {
	return filepath.Base(p) == "commondir" && filepath.Base(filepath.Dir(p)) == "caller"
}

// a5Reader installs a raw-reader decorator for the rest of the test.
func a5Reader(t *testing.T, fn func(p string, gitfile bool, real func() a3RawMeta) a3RawMeta) {
	t.Helper()
	saved := a3MetaRead
	a3MetaRead = func(p string, gitfile bool) a3RawMeta {
		return fn(p, gitfile, func() a3RawMeta { return saved(p, gitfile) })
	}
	t.Cleanup(func() { a3MetaRead = saved })
}

// a5EstablishLocal: a frozen establishment refusal is local per
// allocation, with each allocation's own label; no bracket, loss or latch.
func a5EstablishLocal(t *testing.T, n *a5Nat, class string) {
	t.Helper()
	if n.ctx.a3.rootRefusal != nil || n.ctx.a3.rootClass != class || n.ctx.a3.rootCommon != "" {
		t.Fatalf("establishment: rootRefusal=%v class=%q common=%q, want frozen %q", n.ctx.a3.rootRefusal, n.ctx.a3.rootClass, n.ctx.a3.rootCommon, class)
	}
	for _, slug := range []string{"alpha", "beta"} {
		n.slug = slug
		a := n.alloc()
		ref := n.ctx.a3AdmitAllocation(a)
		want := "context-cwd@" + a.label + ": " + class
		if !strings.HasPrefix(a.label, "shadow:"+slug+":") || ref == nil || ref.token != a3TokQueryFailed || ref.detail != want {
			t.Fatalf("allocation %s: %+v, want local %q", a.label, ref, want)
		}
		if a5HasTrace(a.trace, "bracket") || a.lost || n.ctx.a3.latch != nil {
			t.Fatalf("frozen establishment entered a bracket, lost or latched: trace=%v lost=%v latch=%v", a.trace, a.lost, n.ctx.a3.latch)
		}
	}
	n.slug = "alpha"
}

// a5SixASticky: a 6a refusal latches query-failed/context-cwd@root with
// the class, stores no binding, sets no loss and never reaches step 7.
func a5SixASticky(t *testing.T, n *a5Nat, a *a3Alloc, ref *a3Refusal, class string) {
	t.Helper()
	if ref == nil || ref.token != a3TokQueryFailed || ref.detail != "context-cwd@root: "+class {
		t.Fatalf("6a refusal %+v, want query-failed context-cwd@root: %s", ref, class)
	}
	if !a5HasTrace(a.trace, "registration") || !a5HasTrace(a.trace, "6a") || a5HasTrace(a.trace, "last-equal") {
		t.Fatalf("trace %v: steps 5/6 pass, 6a refuses, no step 7", a.trace)
	}
	l := n.ctx.a3.latch
	if l == nil || l.String() != "query-failed/context-cwd@root" || !strings.Contains(l.detail, "(context-cwd, "+class+", root)") {
		t.Fatalf("latch %+v", l)
	}
	if a.lost || len(a.binding) != 0 {
		t.Fatalf("6a stored a binding or set loss: lost=%v binding=%q", a.lost, a.binding)
	}
}

// a5Interior inserts c into the middle of v.
func a5Interior(v string, c byte) string {
	k := len(v) / 2
	return v[:k] + string(c) + v[k:]
}

var a5InteriorBytes = []struct {
	name string
	c    byte
}{{"cr", '\r'}, {"lf", '\n'}, {"nul", 0}}

// a5FieldBytes returns the injected raw bytes for one caller field.
func a5FieldBytes(l *a5Linked, field string, c byte) []byte {
	if field == "gitfile" {
		return []byte("gitdir: " + a5Interior(l.admin, c) + "\n")
	}
	return []byte(a5Interior("../..", c) + "\n")
}

func (l *a5Linked) matches(field, p string) bool {
	if field == "gitfile" {
		return l.isGitfile(p)
	}
	return l.isCommondir(p)
}

// ── (d) relative and line endings ───────────────────────────────────────

func a5T144d(ending string) func(*testing.T, a5Leaf) {
	return func(t *testing.T, _ a5Leaf) {
		l := newA5Linked(t, func(l *a5Linked) {
			rel, err := filepath.Rel(l.r, l.admin)
			if err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(l.r, ".git"), []byte("gitdir: "+rel+ending), 0o644); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(l.admin, "commondir"), []byte(".."+string(filepath.Separator)+".."+ending), 0o644); err != nil {
				t.Fatal(err)
			}
			if got := strings.TrimSpace(mustGit(t, l.r, "rev-parse", "--git-common-dir")); got == "" {
				t.Fatalf("Git rejected the relative caller metadata")
			}
		})
		a5RelativeOK(t, l)
	}
}

func a5RelativeOK(t *testing.T, l *a5Linked) {
	t.Helper()
	if l.ctx.a3.rootClass != "" || l.ctx.a3.rootCommon != filepath.Join(l.main, ".git") {
		t.Fatalf("establishment: class %q common %q", l.ctx.a3.rootClass, l.ctx.a3.rootCommon)
	}
	a := l.alloc()
	if ref := l.ctx.a3AdmitAllocation(a); ref != nil {
		t.Fatalf("admission: %+v", ref)
	}
	if ref := l.ctx.a3BindContext(a, true); ref != nil {
		t.Fatalf("publication: %+v", ref)
	}
	if l.ctx.a3.latch != nil || a.lost {
		t.Fatalf("latch %v lost %v", l.ctx.a3.latch, a.lost)
	}
}

// a5T144dGitWritten: Git-written relative paths where supported
// (worktree.useRelativePaths); older Git writes absolute paths and the
// leaf then checks the absolute form.
func a5T144dGitWritten(t *testing.T, _ a5Leaf) {
	f := newA5OverlapFixture(t)
	r := filepath.Join(a5CanonicalDir(t), "caller")
	mustGit(t, f.root, "-c", "worktree.useRelativePaths=true", "worktree", "add", "--detach", "-q", r, "HEAD")
	b, err := os.ReadFile(filepath.Join(r, ".git"))
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("Git-written gitfile %q", b)
	// Unknown -c keys are silently ignored by Git. Use the installed
	// Git's advertised config list, not the fixture's own output, as
	// the independent feature probe.
	configs := strings.Fields(strings.ToLower(mustGit(t, f.root, "help", "--config")))
	if slices.Contains(configs, "worktree.userelativepaths") {
		raw, ok := strings.CutPrefix(strings.TrimRight(string(b), "\r\n"), "gitdir: ")
		if !ok || raw == "" || filepath.IsAbs(filepath.FromSlash(raw)) || filepath.VolumeName(filepath.FromSlash(raw)) != "" {
			t.Fatalf("Git advertises relative worktrees but wrote %q", b)
		}
	}
	s, err := store.Open(r)
	if err != nil {
		t.Fatal(err)
	}
	ctx := newVerifyRunContext(s)
	l := &a5Linked{main: f.root, r: r, admin: filepath.Join(f.root, ".git", "worktrees", "caller"),
		a5Nat: &a5Nat{t: t, f: &overlapFixture{t: t, s: s, root: r}, ctx: ctx, commit: mustGit(t, r, "rev-parse", "HEAD"), slug: "alpha"}}
	a5RelativeOK(t, l)
}

// ── (e) framing: interior CR, LF or NUL per field ───────────────────────

func a5T144eEstablishment(field string) func(*testing.T, a5Leaf) {
	return func(t *testing.T, _ a5Leaf) {
		for _, ib := range a5InteriorBytes {
			t.Logf("interior %s in %s", ib.name, field)
			var l *a5Linked
			l = newA5Linked(t, func(pl *a5Linked) {
				a5Reader(t, func(p string, gitfile bool, real func() a3RawMeta) a3RawMeta {
					if pl.matches(field, p) {
						return a3RawMeta{bytes: a5FieldBytes(pl, field, ib.c)}
					}
					return real()
				})
			})
			a5EstablishLocal(t, l.a5Nat, "noncanonical-root")
		}
	}
}

func a5T144eSixA(field string) func(*testing.T, a5Leaf) {
	return func(t *testing.T, _ a5Leaf) {
		for _, ib := range a5InteriorBytes {
			l := newA5Linked(t, nil)
			if l.ctx.a3.rootClass != "" {
				t.Fatalf("clean establishment: %q", l.ctx.a3.rootClass)
			}
			a := l.alloc()
			a5Reader(t, func(p string, gitfile bool, real func() a3RawMeta) a3RawMeta {
				if l.matches(field, p) {
					return a3RawMeta{bytes: a5FieldBytes(l, field, ib.c)}
				}
				return real()
			})
			ref := l.ctx.a3AdmitAllocation(a)
			a5SixASticky(t, l.a5Nat, a, ref, "noncanonical-root")
			a3MetaRead = a3MetaReadFile
		}
	}
}

// ── (f) constructor trace ───────────────────────────────────────────────

func a5T144f(arm string) func(*testing.T, a5Leaf) {
	return func(t *testing.T, _ a5Leaf) {
		var reads []string
		count := func(pl *a5Linked) {
			a5Reader(t, func(p string, gitfile bool, real func() a3RawMeta) a3RawMeta {
				if pl.isGitfile(p) || pl.isCommondir(p) {
					reads = append(reads, filepath.Base(p))
				}
				return real()
			})
		}
		switch arm {
		case "establishes-once":
			l := newA5Linked(t, count)
			if strings.Join(reads, ",") != ".git,commondir" {
				t.Fatalf("construction reads %v, want exactly one establishment", reads)
			}
			// The eligible no-allocation arm still establishes.
			if l.ctx.a3.rootCommon != filepath.Join(l.main, ".git") || len(l.ctx.a3.allocs) != 0 {
				t.Fatalf("no-allocation establishment: %q allocs=%d", l.ctx.a3.rootCommon, len(l.ctx.a3.allocs))
			}
			reads = nil
			a := l.alloc()
			if ref := l.ctx.a3AdmitAllocation(a); ref != nil {
				t.Fatalf("admission %+v", ref)
			}
			if strings.Join(reads, ",") != ".git,commondir" {
				t.Fatalf("bracket reads %v, want only 6a's two caller reads", reads)
			}
		case "prior-root-failure":
			var l *a5Linked
			l = newA5Linked(t, func(pl *a5Linked) {
				count(pl)
				t.Setenv("GIT_DIR", filepath.Join(pl.main, ".git"))
			})
			if len(reads) != 0 {
				t.Fatalf("a prior root admission failure made establishment reads %v", reads)
			}
			ref := l.ctx.a3.rootRefusal
			if ref == nil || !strings.Contains(ref.detail, "GIT_DIR") || l.ctx.a3.rootClass != "" {
				t.Fatalf("first admission cause %+v class %q, want the selector cause", ref, l.ctx.a3.rootClass)
			}
		}
	}
}

// ── (g) raw operand classification ──────────────────────────────────────

func a5T144gClassifier(t *testing.T, _ a5Leaf) {
	base := "BASE"
	sep := string(filepath.Separator)
	for _, c := range []struct {
		op      string
		windows bool
		want    string
		class   string
	}{
		{`C:x`, true, "", "noncanonical-root"},
		{`C:`, true, "", "noncanonical-root"},
		{`\x`, true, "", "noncanonical-root"},
		{`/x`, true, "", "noncanonical-root"},
		{`\\srv\share\x`, true, "", "identity-unavailable"},
		{`//srv/share/x`, true, "", "identity-unavailable"},
		{`\\?\C:\x`, true, "", "identity-unavailable"},
		{`\\.\C:\x`, true, "", "identity-unavailable"},
		{`C:\x\..\y`, true, `C:\x\..\y`, ""},
		{`C:/x/../y`, true, `C:/x/../y`, ""},
		{`x/../y`, true, base + sep + `x/../y`, ""},
		{`x\..\y`, true, base + sep + `x\..\y`, ""},
		{`/x/../y`, false, `/x/../y`, ""},
		{`C:x`, false, base + sep + `C:x`, ""},
		{`\x`, false, base + sep + `\x`, ""},
		{`x/../y`, false, base + sep + `x/../y`, ""},
	} {
		got, class := a3ClassifyOperand(c.op, base, c.windows)
		if got != c.want || class != c.class {
			t.Errorf("classify(%q, windows=%v) = (%q, %q), want (%q, %q)", c.op, c.windows, got, class, c.want, c.class)
		}
	}
}

// a5T144gReader: both fields through the reader at establishment and
// 6a; the Windows policy refuses ambiguous operands before any target
// read, POSIX treats them as relative (an absent target).
func a5T144gReader(t *testing.T, _ a5Leaf) {
	want := "identity-unavailable"
	if filepath.Separator == '\\' {
		want = "noncanonical-root"
	}
	for _, field := range []string{"gitfile", "commondir"} {
		for _, op := range []string{`C:x`, `\x`} {
			raw := func(l *a5Linked) []byte {
				if field == "gitfile" {
					return []byte("gitdir: " + op + "\n")
				}
				return []byte(op + "\n")
			}
			l := newA5Linked(t, func(pl *a5Linked) {
				a5Reader(t, func(p string, gitfile bool, real func() a3RawMeta) a3RawMeta {
					if pl.matches(field, p) {
						return a3RawMeta{bytes: raw(pl)}
					}
					return real()
				})
			})
			a5EstablishLocal(t, l.a5Nat, want)
			a3MetaRead = a3MetaReadFile
			l2 := newA5Linked(t, nil)
			a := l2.alloc()
			a5Reader(t, func(p string, gitfile bool, real func() a3RawMeta) a3RawMeta {
				if l2.matches(field, p) {
					return a3RawMeta{bytes: raw(l2)}
				}
				return real()
			})
			a5SixASticky(t, l2.a5Nat, a, l2.ctx.a3AdmitAllocation(a), want)
			a3MetaRead = a3MetaReadFile
		}
	}
}

// a5T144gNative: the production reader and dispatch on an ordinary
// temp fixture: relative and fully qualified targets in each field
// select the correct base; on Windows the ambiguous drive-relative and
// rooted operands refuse noncanonical-root (a target read would have
// classified identity-unavailable).
func a5T144gNative(t *testing.T, _ a5Leaf) {
	write := func(pl *a5Linked, gitfile, commondir string) {
		if err := os.WriteFile(filepath.Join(pl.r, ".git"), []byte("gitdir: "+gitfile+"\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(pl.admin, "commondir"), []byte(commondir+"\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	forms := []struct {
		name string
		set  func(pl *a5Linked)
	}{
		{"abs-gitfile-rel-commondir", func(pl *a5Linked) { write(pl, pl.admin, filepath.Join("..", "..")) }},
		{"rel-gitfile-abs-commondir", func(pl *a5Linked) {
			rel, err := filepath.Rel(pl.r, pl.admin)
			if err != nil {
				t.Fatal(err)
			}
			write(pl, rel, filepath.Join(pl.main, ".git"))
		}},
	}
	if filepath.Separator == '\\' {
		forms = append(forms, struct {
			name string
			set  func(pl *a5Linked)
		}{"slash-drive-both", func(pl *a5Linked) {
			write(pl, filepath.ToSlash(pl.admin), filepath.ToSlash(filepath.Join(pl.main, ".git")))
		}})
	}
	for _, fm := range forms {
		l := newA5Linked(t, fm.set)
		if l.ctx.a3.rootClass != "" || l.ctx.a3.rootCommon != filepath.Join(l.main, ".git") {
			t.Fatalf("%s: establishment class %q common %q", fm.name, l.ctx.a3.rootClass, l.ctx.a3.rootCommon)
		}
		a := l.alloc()
		if ref := l.ctx.a3AdmitAllocation(a); ref != nil {
			t.Fatalf("%s: admission %+v", fm.name, ref)
		}
	}
	// The ambiguous bytes exist on disk only while the production reader
	// reads them: root admission, fixture Git and allocation run with the
	// healthy metadata, so Git cannot preempt the reader (review finding).
	ambiguous := []struct {
		name      string
		gitfile   func(pl *a5Linked) string
		commondir func(pl *a5Linked) string
		lastField string
	}{
		{"drive-relative-gitfile", func(pl *a5Linked) string {
			return pl.admin[:2] + strings.TrimPrefix(pl.admin[2:], `\`)
		}, nil, "gitfile"},
		{"rooted-commondir", nil, func(pl *a5Linked) string { return pl.main[2:] + `\.git` }, "commondir"},
		{"drive-only-commondir", nil, func(pl *a5Linked) string { return pl.main[:2] }, "commondir"},
	}
	class := "noncanonical-root"
	if filepath.Separator != '\\' {
		// POSIX policy: the same spellings are relative operands with an
		// absent target; this runs the on-disk swap everywhere.
		class = "identity-unavailable"
		ambiguous = ambiguous[:0]
		ambiguous = append(ambiguous, struct {
			name      string
			gitfile   func(pl *a5Linked) string
			commondir func(pl *a5Linked) string
			lastField string
		}{"posix-relative-gitfile", func(*a5Linked) string { return `C:x` }, nil, "gitfile"}, struct {
			name      string
			gitfile   func(pl *a5Linked) string
			commondir func(pl *a5Linked) string
			lastField string
		}{"posix-relative-commondir", nil, func(*a5Linked) string { return `\x` }, "commondir"})
	}
	for _, am := range ambiguous {
		var reads []string
		swap := func(pl *a5Linked) {
			a5Reader(t, func(p string, gitfile bool, real func() a3RawMeta) a3RawMeta {
				var bytes string
				switch {
				case pl.matches("gitfile", p):
					reads = append(reads, "gitfile")
					if am.gitfile != nil {
						bytes = "gitdir: " + am.gitfile(pl) + "\n"
					}
				case pl.matches("commondir", p):
					reads = append(reads, "commondir")
					if am.commondir != nil {
						bytes = am.commondir(pl) + "\n"
					}
				default:
					reads = append(reads, p)
				}
				if bytes == "" {
					return real()
				}
				orig, err := os.ReadFile(p)
				if err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(p, []byte(bytes), 0o644); err != nil {
					t.Fatal(err)
				}
				res := real()
				if err := os.WriteFile(p, orig, 0o644); err != nil {
					t.Fatal(err)
				}
				return res
			})
		}
		reads = nil
		l := newA5Linked(t, swap)
		a3MetaRead = a3MetaReadFile
		if len(reads) == 0 || reads[len(reads)-1] != am.lastField {
			t.Fatalf("%s establishment: reads %v, want a stop at the ambiguous %s", am.name, reads, am.lastField)
		}
		a5EstablishLocal(t, l.a5Nat, class)
		l2 := newA5Linked(t, nil)
		a := l2.alloc()
		reads = nil
		swap(l2)
		ref := l2.ctx.a3AdmitAllocation(a)
		a3MetaRead = a3MetaReadFile
		if len(reads) == 0 || reads[len(reads)-1] != am.lastField {
			t.Fatalf("%s 6a: reads %v, want a stop at the ambiguous %s", am.name, reads, am.lastField)
		}
		a5SixASticky(t, l2.a5Nat, a, ref, class)
	}
}

// ── (h) comparison (ii) alone ───────────────────────────────────────────

// a5OtherView creates `other` (same HEAD) with a linked registration
// named "caller" whose backlink names R/.git.
func a5OtherView(t *testing.T, l *a5Linked) (other, admin string) {
	t.Helper()
	other = filepath.Join(a5CanonicalDir(t), "other")
	mustGit(t, l.main, "clone", "-q", "--no-checkout", l.main, other)
	tmp := filepath.Join(a5CanonicalDir(t), "caller")
	mustGit(t, other, "worktree", "add", "--detach", "-q", tmp, l.commit)
	admin = filepath.Join(other, ".git", "worktrees", "caller")
	if err := os.WriteFile(filepath.Join(admin, "gitdir"), []byte(filepath.Join(l.r, ".git")+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	return other, admin
}

func a5T144h(t *testing.T, _ a5Leaf) {
	l := newA5Linked(t, nil)
	a := l.alloc()
	other, oadmin := a5OtherView(t, l)
	if err := os.WriteFile(filepath.Join(l.r, ".git"), []byte("gitdir: "+oadmin+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if head := mustGit(t, l.r, "rev-parse", "HEAD"); head != l.commit {
		t.Fatalf("fixture: caller HEAD changed")
	}
	var form string
	fresh, class := a3RootCommonRead(l.r, &form)
	if class != "" || fresh != filepath.Join(other, ".git") || form != "gitfile" {
		t.Fatalf("fixture: both uncleaned resolutions must equal their cleans: %q %q %q", fresh, class, form)
	}
	ref := l.ctx.a3AdmitAllocation(a)
	a5SixASticky(t, l.a5Nat, a, ref, "noncanonical-root")
	if l.ctx.a3.rootCommon != filepath.Join(l.main, ".git") {
		t.Fatalf("retained root-common replaced: %q", l.ctx.a3.rootCommon)
	}
}

// ── (i) read error and changed form ─────────────────────────────────────

func a5T144i(arm string) func(*testing.T, a5Leaf) {
	return func(t *testing.T, _ a5Leaf) {
		readErr := func(pl *a5Linked) func(p string, gitfile bool, real func() a3RawMeta) a3RawMeta {
			return func(p string, gitfile bool, real func() a3RawMeta) a3RawMeta {
				if pl.isGitfile(p) {
					return a3RawMeta{err: errors.New("injected read error")}
				}
				return real()
			}
		}
		// A successful raw read whose length differs from the sampled
		// size (exact-length rule), distinct from a failed read.
		shortRead := func(pl *a5Linked) func(p string, gitfile bool, real func() a3RawMeta) a3RawMeta {
			return func(p string, gitfile bool, real func() a3RawMeta) a3RawMeta {
				r := real()
				if pl.isGitfile(p) && r.err == nil && r.sized {
					if len(r.bytes) < 2 {
						t.Fatalf("fixture: gitfile too short to truncate")
					}
					r.bytes = r.bytes[:len(r.bytes)-1]
				}
				return r
			}
		}
		// The gitfile was sampled as a regular file, then vanished.
		// At establishment the fixture still needs its gitfile afterwards,
		// so the raw reader reports the absence; at 6a the file is really
		// removed between the caller's form sample and the read.
		vanished := func(pl *a5Linked, remove bool) func(p string, gitfile bool, real func() a3RawMeta) a3RawMeta {
			return func(p string, gitfile bool, real func() a3RawMeta) a3RawMeta {
				if !pl.isGitfile(p) {
					return real()
				}
				if remove {
					if err := os.Remove(p); err != nil {
						t.Fatal(err)
					}
					if r := a3MetaReadFile(p, gitfile); !r.absent {
						t.Fatalf("fixture: removed gitfile still read: %+v", r)
					}
				}
				return a3RawMeta{absent: true}
			}
		}
		switch arm {
		case "establishment-short-read":
			var l *a5Linked
			l = newA5Linked(t, func(pl *a5Linked) { a5Reader(t, shortRead(pl)) })
			a5EstablishLocal(t, l.a5Nat, "identity-unavailable")
		case "6a-short-read":
			l := newA5Linked(t, nil)
			a := l.alloc()
			a5Reader(t, shortRead(l))
			a5SixASticky(t, l.a5Nat, a, l.ctx.a3AdmitAllocation(a), "identity-unavailable")
		case "establishment-gitfile-vanished":
			var l *a5Linked
			l = newA5Linked(t, func(pl *a5Linked) { a5Reader(t, vanished(pl, false)) })
			a5EstablishLocal(t, l.a5Nat, "identity-unavailable")
		case "6a-gitfile-vanished":
			l := newA5Linked(t, nil)
			a := l.alloc()
			a5Reader(t, vanished(l, true))
			a5SixASticky(t, l.a5Nat, a, l.ctx.a3AdmitAllocation(a), "identity-unavailable")
		case "6a-zero-length-malformed":
			// Control: a valid zero-length read is malformed metadata,
			// a different class from I/O uncertainty.
			l := newA5Linked(t, nil)
			a := l.alloc()
			a5Reader(t, func(p string, gitfile bool, real func() a3RawMeta) a3RawMeta {
				if l.isGitfile(p) {
					return a3RawMeta{bytes: []byte{}, sampled: 0, sized: true}
				}
				return real()
			})
			a5SixASticky(t, l.a5Nat, a, l.ctx.a3AdmitAllocation(a), "noncanonical-root")
		}
		switch arm {
		case "establishment-read-error":
			var l *a5Linked
			l = newA5Linked(t, func(pl *a5Linked) { a5Reader(t, readErr(pl)) })
			a5EstablishLocal(t, l.a5Nat, "identity-unavailable")
		case "6a-read-error":
			l := newA5Linked(t, nil)
			a := l.alloc()
			a5Reader(t, readErr(l))
			a5SixASticky(t, l.a5Nat, a, l.ctx.a3AdmitAllocation(a), "identity-unavailable")
		case "6a-form-change":
			l := newA5Linked(t, nil)
			a := l.alloc()
			dotgit := filepath.Join(l.r, ".git")
			if err := os.Remove(dotgit); err != nil {
				t.Fatal(err)
			}
			if err := os.Mkdir(dotgit, 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(dotgit, "commondir"), []byte(filepath.Join(l.main, ".git")+"\n"), 0o644); err != nil {
				t.Fatal(err)
			}
			var form string
			if fresh, class := a3RootCommonRead(l.r, &form); class != "" || fresh != l.ctx.a3.rootCommon || form != "dir" {
				t.Fatalf("fixture: same common path through a directory: %q %q %q", fresh, class, form)
			}
			a5SixASticky(t, l.a5Nat, a, l.ctx.a3AdmitAllocation(a), "noncanonical-root")
		}
	}
}

// ── (j) reader bounds before trimming ───────────────────────────────────

func a5T144j(arm string) func(*testing.T, a5Leaf) {
	return func(t *testing.T, _ a5Leaf) {
		padded := func(pl *a5Linked, extra int) []byte {
			b := []byte("gitdir: " + pl.admin)
			for len(b) < a3GitfileLimit+extra {
				b = append(b, '\n')
			}
			return b
		}
		switch arm {
		case "gitfile-at-limit":
			l := newA5Linked(t, func(pl *a5Linked) {
				a5Reader(t, func(p string, gitfile bool, real func() a3RawMeta) a3RawMeta {
					if pl.isGitfile(p) {
						return a3RawMeta{bytes: padded(pl, 0)}
					}
					return real()
				})
			})
			if l.ctx.a3.rootClass != "" || l.ctx.a3.rootCommon == "" {
				t.Fatalf("exactly 1<<20 bytes must pass: %q", l.ctx.a3.rootClass)
			}
			a := l.alloc()
			if ref := l.ctx.a3AdmitAllocation(a); ref != nil {
				t.Fatalf("6a at the limit: %+v", ref)
			}
		case "gitfile-over-limit-establishment":
			var l *a5Linked
			l = newA5Linked(t, func(pl *a5Linked) {
				a5Reader(t, func(p string, gitfile bool, real func() a3RawMeta) a3RawMeta {
					if pl.isGitfile(p) {
						return a3RawMeta{bytes: padded(pl, 1)}
					}
					return real()
				})
			})
			a5EstablishLocal(t, l.a5Nat, "noncanonical-root")
		case "gitfile-over-limit-6a":
			l := newA5Linked(t, nil)
			a := l.alloc()
			a5Reader(t, func(p string, gitfile bool, real func() a3RawMeta) a3RawMeta {
				if l.isGitfile(p) {
					return a3RawMeta{bytes: padded(l, 1)}
				}
				return real()
			})
			a5SixASticky(t, l.a5Nat, a, l.ctx.a3AdmitAllocation(a), "noncanonical-root")
		case "commondir-absent-main":
			n := newA5Nat(t, false)
			if n.ctx.a3.rootCommon != filepath.Join(n.f.root, ".git") {
				t.Fatalf("absent commondir must use the admin directory: %q", n.ctx.a3.rootCommon)
			}
		case "commondir-empty-establishment", "commondir-terminator-establishment":
			body := []byte{}
			if strings.Contains(arm, "terminator") {
				body = []byte("\r\n")
			}
			n := a5NatWithReader(t, func(p string) (a3RawMeta, bool) {
				if p == filepath.Join(filepath.Dir(p), "commondir") && filepath.Base(filepath.Dir(p)) == ".git" {
					return a3RawMeta{bytes: body}, true
				}
				return a3RawMeta{}, false
			})
			a5EstablishLocal(t, n, "noncanonical-root")
		case "commondir-empty-6a", "commondir-terminator-6a":
			body := []byte{}
			if strings.Contains(arm, "terminator") {
				body = []byte("\n")
			}
			n := newA5Nat(t, false)
			a := n.alloc()
			main := filepath.Join(n.f.root, ".git", "commondir")
			a5Reader(t, func(p string, gitfile bool, real func() a3RawMeta) a3RawMeta {
				if p == main {
					return a3RawMeta{bytes: body}
				}
				return real()
			})
			a5SixASticky(t, n, a, n.ctx.a3AdmitAllocation(a), "noncanonical-root")
		}
	}
}

// a5NatWithReader constructs an a5Nat whose establishment runs under
// an injected reader (fn returns ok=false to fall through).
func a5NatWithReader(t *testing.T, fn func(p string) (a3RawMeta, bool)) *a5Nat {
	t.Helper()
	f := newA5OverlapFixture(t)
	mustWriteFile(t, filepath.Join(f.root, filepath.FromSlash(a5Provider)), a5Body(""))
	mustGit(t, f.root, "add", "-A")
	mustGit(t, f.root, "commit", "-q", "-m", "product seed")
	main := filepath.Join(f.root, ".git", "commondir")
	a5Reader(t, func(p string, gitfile bool, real func() a3RawMeta) a3RawMeta {
		if p == main {
			if r, ok := fn(p); ok {
				return r
			}
		}
		return real()
	})
	ctx := newVerifyRunContext(f.s)
	return &a5Nat{t: t, f: f, ctx: ctx, commit: mustGit(t, f.root, "rev-parse", "HEAD"), slug: "alpha"}
}

// ── (k) last sample ─────────────────────────────────────────────────────

func a5T144k(t *testing.T, _ a5Leaf) {
	l := newA5Linked(t, nil)
	a := l.alloc()
	changed, after := false, 0
	a5Reader(t, func(p string, gitfile bool, real func() a3RawMeta) a3RawMeta {
		if l.isGitfile(p) || l.isCommondir(p) {
			if changed {
				after++
				if l.isCommondir(p) {
					return a3RawMeta{bytes: []byte(filepath.Join(l.admin) + "\n")}
				}
			}
		}
		return real()
	})
	l.inject(&a5ScriptMeta{onPath: func(c int, o a3RootObs) a3RootObs {
		if c == 2 {
			// Step 7's observation: the caller view changes right after
			// a successful 6a and stays changed.
			changed = true
		}
		return o
	}})
	if ref := l.ctx.a3AdmitAllocation(a); ref != nil {
		t.Fatalf("the admission bracket that sampled before the change refused: %+v", ref)
	}
	if !changed || after != 0 {
		t.Fatalf("changed=%v: caller reads after the last 6a sample in the same bracket: %d", changed, after)
	}
	if len(a.binding) == 0 || !a5HasTrace(a.trace, "last-equal") {
		t.Fatalf("closing Equal and store expected: %v", a.trace)
	}
	a.trace = nil
	ref := l.ctx.a3BindContext(a, true)
	if after == 0 {
		t.Fatalf("the next consumer did not reach 6a")
	}
	if ref == nil || l.ctx.a3.latch == nil || l.ctx.a3.latch.String() != "query-failed/context-cwd@root" || a.lost {
		t.Fatalf("next 6a must detect the continuing change: %+v latch=%v lost=%v", ref, l.ctx.a3.latch, a.lost)
	}
}

// ── (a)/(b) real symlinked admin transitions ────────────────────────────

func a5T144ab(arm string) func(*testing.T, a5Leaf) {
	return func(t *testing.T, lf a5Leaf) {
		probe := filepath.Join(a5CanonicalDir(t), "probe")
		err := os.Symlink(a5CanonicalDir(t), probe)
		a5Capability(t, lf, err == nil, "os.Symlink: "+errString(err))
		var wl string
		l := newA5Linked(t, func(pl *a5Linked) {
			if arm != "b-unchanged-bytes" {
				return
			}
			// (b): R's gitfile names main/.git/wl/caller through an
			// initially plain wl directory.
			wl = filepath.Join(pl.main, ".git", "wl")
			if err := os.Mkdir(wl, 0o755); err != nil {
				t.Fatal(err)
			}
			moved := filepath.Join(wl, "caller")
			if err := os.Rename(pl.admin, moved); err != nil {
				t.Fatal(err)
			}
			pl.admin = moved
			if err := os.WriteFile(filepath.Join(pl.r, ".git"), []byte("gitdir: "+moved+"\n"), 0o644); err != nil {
				t.Fatal(err)
			}
		})
		if l.ctx.a3.rootClass != "" || l.ctx.a3.rootCommon != filepath.Join(l.main, ".git") {
			t.Fatalf("establishment %q %q", l.ctx.a3.rootClass, l.ctx.a3.rootCommon)
		}
		a := l.alloc()
		if ref := l.ctx.a3AdmitAllocation(a); ref != nil {
			t.Fatalf("A's admission: %+v", ref)
		}
		l.slug = "beta"
		b := l.alloc()
		_, oadmin := a5OtherView(t, l)
		gitfileBefore, _ := os.ReadFile(filepath.Join(l.r, ".git"))
		commondirBefore, _ := os.ReadFile(filepath.Join(l.admin, "commondir"))
		target := filepath.Dir(oadmin)
		switch arm {
		case "a-between-allocations":
			wl = filepath.Join(l.main, ".git", "wl")
			if err := os.Symlink(target, wl); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(l.r, ".git"), []byte("gitdir: "+filepath.Join(wl, "caller")+"\n"), 0o644); err != nil {
				t.Fatal(err)
			}
		case "b-unchanged-bytes":
			if err := os.RemoveAll(wl); err != nil {
				t.Fatal(err)
			}
			if err := os.Symlink(target, wl); err != nil {
				t.Fatal(err)
			}
			g2, _ := os.ReadFile(filepath.Join(l.r, ".git"))
			c2, _ := os.ReadFile(filepath.Join(l.main, ".git", "wl", "caller", "commondir"))
			if string(g2) != string(gitfileBefore) || string(c2) != string(commondirBefore) {
				t.Fatalf("caller metadata bytes changed: %q/%q vs %q/%q", g2, c2, gitfileBefore, commondirBefore)
			}
		}
		if head := mustGit(t, l.r, "rev-parse", "HEAD"); head != l.commit {
			t.Fatalf("fixture: caller HEAD changed")
		}
		ref := l.ctx.a3AdmitAllocation(b)
		a5SixASticky(t, l.a5Nat, b, ref, "noncanonical-root")
		// Cleanup takes its own fresh Equal and prunes B's captured path.
		l.ctx.pruneShadowAt(b)
		if b.outcome != "prune-completed" || !a5HasTrace(b.trace, "delegate") {
			t.Fatalf("B's cleanup: outcome %q err %v trace %v", b.outcome, b.outcomeErr, b.trace)
		}
		if _, err := os.Lstat(b.path); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("B's directory survived cleanup: %v", err)
		}
	}
}
