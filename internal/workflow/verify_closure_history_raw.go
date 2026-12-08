package workflow

import (
	"errors"
	"io/fs"
	"os"
)

// rootRawMeta returns native results, never an AE3 verdict. rootMeta is
// the phase-facing facade, retained separately for the dependency observer.
type rootRawMeta interface {
	pathLstat(string) (a3RawObject, error)
	rootStat(*os.Root) (a3RawObject, error)
	classify(a3RawObject) (a3RawClass, error)
	fileID(a3RawObject) (a3RawID, error)
	closeObject(a3RawObject) error
	openRoot(string) (*os.Root, error)
	closeRoot(*os.Root) error
	depLstat(*os.Root, string) string
}

type a3RawObject struct {
	info   fs.FileInfo
	file   *os.File
	handle uintptr
}

type a3RawClass struct {
	mode       fs.FileMode
	attributes uint32
	windows    bool
}

type a3RootAdapter struct{ raw rootRawMeta }

func (m a3RootAdapter) pathObserve(path string) a3RootObs {
	return m.observe(func() (a3RawObject, error) { return m.raw.pathLstat(path) }, false)
}

func (m a3RootAdapter) handleObserve(r *os.Root) a3RootObs {
	return m.observe(func() (a3RawObject, error) { return m.raw.rootStat(r) }, true)
}

// Classification, ID validation, error precedence and auxiliary-handle
// ownership are shared by native adapters and raw fault injection.
func (m a3RootAdapter) observe(open func() (a3RawObject, error), handle bool) (obs a3RootObs) {
	obj, err := open()
	if err != nil {
		if !handle && errors.Is(err, fs.ErrNotExist) {
			return a3RootObs{kind: a3ObsNotExist}
		}
		return a3RootObs{kind: a3ObsLocal}
	}
	defer func() {
		if err := m.raw.closeObject(obj); err != nil && obs.kind == a3ObsDir {
			obs.closeFailed = true
		}
	}()
	class, err := m.raw.classify(obj)
	if err != nil {
		return a3RootObs{kind: a3ObsLocal}
	}
	dir := class.mode.IsDir() && class.mode&fs.ModeSymlink == 0
	if class.windows {
		dir = class.attributes&0x10 != 0 && class.attributes&0x400 == 0
	}
	if !dir {
		return a3RootObs{kind: a3ObsWrongType}
	}
	raw, err := m.raw.fileID(obj)
	if err != nil {
		return a3RootObs{kind: a3ObsLocal}
	}
	tuple, ok := a3TupleFromRaw(raw)
	if !ok {
		return a3RootObs{kind: a3ObsLocal}
	}
	return a3RootObs{kind: a3ObsDir, tuple: tuple}
}

func (m a3RootAdapter) openRoot(path string) (*os.Root, error) { return m.raw.openRoot(path) }
func (m a3RootAdapter) closeRoot(r *os.Root) error             { return m.raw.closeRoot(r) }
func (m a3RootAdapter) depLstat(r *os.Root, rel string) string {
	return m.raw.depLstat(r, rel)
}
