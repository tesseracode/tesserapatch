package workflow

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"strings"
	"syscall"
	"testing"
)

// a5NotADirectory is the nonportable "not a directory" open error that
// A5-T87, T100, T133 and T134 inject, as one value on every platform (A5-T94:
// no GOOS branch). Like Unix ENOTDIR, whose text it shares, and Go's Windows
// os.Root non-directory endpoint error, it matches no io/fs sentinel. Windows
// syscall.ENOTDIR cannot stand for it: it is ERROR_PATH_NOT_FOUND, which
// errors.Is treats as fs.ErrNotExist.
var a5NotADirectory = errors.New("not a directory")

func a5ErrNotADirectory() error { return a5NotADirectory }

// Faults replace only raw operations. All AE3 classification and precedence
// runs in a3RootAdapter, the same code used by both native adapters.
type a5RawScript struct {
	rootRawMeta
	pathN, opens, closes, reads int
	current, fault              string
	atPath                      int
	atHandle                    bool
	openErr, closeErr           error
	idOverride                  *a3RawID
	trace                       []string
}

func a5InstallRaw(n *a5Nat) *a5RawScript {
	raw := n.ctx.a3.meta.(a3RootAdapter).raw
	m := &a5RawScript{rootRawMeta: raw}
	n.ctx.a3.meta = a3RootAdapter{raw: m}
	return m
}

func (m *a5RawScript) hit() bool {
	return m.current == "handle" && m.atHandle ||
		m.current == fmt.Sprintf("path:%d", m.atPath)
}

func (m *a5RawScript) pathLstat(p string) (a3RawObject, error) {
	m.pathN++
	m.current = fmt.Sprintf("path:%d", m.pathN)
	m.trace = append(m.trace, m.current)
	if m.hit() {
		switch m.fault {
		case "not-found":
			return a3RawObject{}, &fs.PathError{Op: "lstat", Path: p, Err: fs.ErrNotExist}
		case "access":
			return a3RawObject{}, &fs.PathError{Op: "lstat", Path: p, Err: fs.ErrPermission}
		case "sharing":
			// ERROR_SHARING_VIOLATION on Windows, a non-ENOENT errno
			// elsewhere; neither may be interpreted as absence.
			return a3RawObject{}, &fs.PathError{Op: "lstat", Path: p, Err: syscall.Errno(32)}
		case "name-too-long":
			return a3RawObject{}, &fs.PathError{Op: "lstat", Path: p, Err: syscall.ENAMETOOLONG}
		}
	}
	return m.rootRawMeta.pathLstat(p)
}

func (m *a5RawScript) rootStat(r *os.Root) (a3RawObject, error) {
	m.current = "handle"
	m.trace = append(m.trace, "handle")
	if m.hit() {
		switch m.fault {
		case "stat-not-found":
			return a3RawObject{}, fs.ErrNotExist
		case "stat-access":
			return a3RawObject{}, fs.ErrPermission
		}
	}
	return m.rootRawMeta.rootStat(r)
}

func (m *a5RawScript) classify(o a3RawObject) (a3RawClass, error) {
	m.trace = append(m.trace, m.current+":classify")
	c, err := m.rootRawMeta.classify(o)
	if m.hit() {
		switch m.fault {
		case "class-error":
			return a3RawClass{}, fs.ErrPermission
		case "wrong-type", "wrong-type-close":
			return a3RawClass{mode: fs.ModeSymlink, windows: true, attributes: 0x410}, nil
		case "regular":
			return a3RawClass{windows: true}, nil
		}
	}
	return c, err
}

func (m *a5RawScript) fileID(o a3RawObject) (a3RawID, error) {
	m.trace = append(m.trace, m.current+":id")
	raw, err := m.rootRawMeta.fileID(o)
	if m.hit() {
		if m.idOverride != nil {
			return *m.idOverride, nil
		}
		switch m.fault {
		case "id-error":
			return a3RawID{}, fs.ErrPermission
		case "mismatch", "mismatch-raw-close":
			raw.exVol++
		case "zero":
			raw.exID = [16]byte{}
		case "all-ff":
			for i := range raw.exID {
				raw.exID[i] = 0xff
			}

		case "unavailable":
			raw.exOK = false
		case "panic":
			panic("raw ID panic")
		}
	}
	return raw, err
}

func (m *a5RawScript) closeObject(o a3RawObject) error {
	m.trace = append(m.trace, m.current+":close")
	err := m.rootRawMeta.closeObject(o)
	if m.hit() && (m.fault == "wrong-type-close" || m.fault == "mismatch-raw-close" || m.fault == "equal-raw-close") {
		return fs.ErrPermission
	}
	return err
}

func a5T132Raw(t *testing.T, inputs []a3RawID, wants []a3ObsKind, base a3RawID) {
	t.Helper()
	n := newA5Nat(t, false)
	a := n.alloc()
	defer n.ctx.pruneShadowAt(a)
	m := a5InstallRaw(n)
	m.atPath, m.atHandle = 1, true
	observer := n.ctx.a3.meta
	m.idOverride = &base
	saved := observer.pathObserve(a.path)
	if saved.kind != a3ObsDir {
		t.Fatal("baseline raw ID did not admit")
	}
	for i := range inputs {
		m.trace = nil
		m.idOverride = &inputs[i]
		r, err := observer.openRoot(a.path)
		if err != nil {
			t.Fatal(err)
		}
		got := observer.handleObserve(r)
		if err := observer.closeRoot(r); err != nil {
			t.Fatal(err)
		}
		m.assertClosed(t)
		if kind := a3CheckOpenedRoot(saved.tuple, got); kind != wants[i] {
			t.Fatalf("raw input %d: outcome %v want %v; trace=%v", i, kind, wants[i], m.trace)
		}
	}
	m.idOverride = nil
}

func (m *a5RawScript) openRoot(p string) (*os.Root, error) {
	m.trace = append(m.trace, "open-root")
	if m.openErr != nil {
		return nil, m.openErr
	}
	r, err := m.rootRawMeta.openRoot(p)
	if err == nil {
		m.opens++
	}
	return r, err
}

func (m *a5RawScript) closeRoot(r *os.Root) error {
	m.trace = append(m.trace, "close-root")
	m.closes++
	err := m.rootRawMeta.closeRoot(r)
	if m.closeErr != nil {
		return m.closeErr
	}
	return err
}

func (m *a5RawScript) depLstat(r *os.Root, rel string) string {
	m.reads++
	m.trace = append(m.trace, "dep:"+rel)
	return m.rootRawMeta.depLstat(r, rel)
}

func (m *a5RawScript) assertClosed(t *testing.T) {
	t.Helper()
	if m.opens != m.closes {
		t.Fatalf("raw root ownership: opens=%d closes=%d trace=%v", m.opens, m.closes, m.trace)
	}
	for i, ev := range m.trace {
		if !strings.HasSuffix(ev, ":classify") {
			continue
		}
		owner := strings.TrimSuffix(ev, ":classify")
		closes := 0
		for _, next := range m.trace[i+1:] {
			if next == owner+":close" {
				closes++
			}
		}
		if closes != 1 {
			t.Fatalf("raw object %s closed %d times: %v", owner, closes, m.trace)
		}
	}
}

func a5RawPrior(t *testing.T, n *a5Nat, a *a3Alloc, w string) *a5RawScript {
	t.Helper()
	switch w {
	case "W2":
		n.phasesThrough(a, "W1")
	case "W3":
		n.phasesThrough(a, "W2")
	}
	return a5InstallRaw(n)
}

func (m *a5RawScript) setFault(w, name string) {
	for _, where := range []string{"pre-open", "recheck", "end"} {
		if strings.HasPrefix(name, where+"-") {
			m.atPath = a5PathCall(w, where)
			m.fault = strings.TrimPrefix(name, where+"-")
			if m.fault == "access-or-id-failure" {
				m.fault = "id-error"
			}
			return
		}
	}
	switch name {
	case "open-not-found":
		m.openErr = &fs.PathError{Op: "open", Path: "root", Err: fs.ErrNotExist}
	case "open-access-error":
		m.openErr = &fs.PathError{Op: "open", Path: "root", Err: fs.ErrPermission}
	case "open-not-a-directory":
		m.openErr = &fs.PathError{Op: "open", Path: "root", Err: a5ErrNotADirectory()}
	case "handle-id-failure":
		m.atHandle, m.fault = true, "id-error"
	case "handle-wrong-type":
		m.atHandle, m.fault = true, "wrong-type"
	case "handle-mismatch":
		m.atHandle, m.fault = true, "mismatch"
	case "close-failure":
		m.closeErr = errors.New("raw root close failed")
	case "mismatch-with-unwind-close-failure":
		m.atHandle, m.fault = true, "mismatch"
		m.closeErr = errors.New("raw root unwind close failed")
	default:
		panic("unknown raw fault " + name)
	}
}
