package receiptpub

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"strings"
)

// Reason refines a conflict.
type Reason string

// Conflict reasons.
const (
	ReasonSymlink               Reason = "symlink"
	ReasonNotDirectory          Reason = "not-directory"
	ReasonNonRegular            Reason = "non-regular"
	ReasonUnstable              Reason = "unstable"
	ReasonIdentityUnavailable   Reason = "identity-unavailable"
	ReasonJournalMalformed      Reason = "journal-malformed"
	ReasonJournalUnowned        Reason = "journal-unowned"
	ReasonJournalMismatch       Reason = "journal-mismatch"
	ReasonDirectoryReplaced     Reason = "directory-replaced"
	ReasonForeignEntry          Reason = "foreign-entry"
	ReasonForeignStage          Reason = "foreign-stage"
	ReasonForeignTemp           Reason = "foreign-temp"
	ReasonInstalledFinalMissing Reason = "installed-final-missing"
	ReasonFinalDiffers          Reason = "final-differs"
	ReasonResidueBesideFinal    Reason = "residue-beside-final"
	ReasonOversize              Reason = "oversize"
	ReasonAliases               Reason = "unaccounted-links"
	ReasonSpelling              Reason = "noncanonical-spelling"
	ReasonUnownedLane           Reason = "unowned-empty-lane"
)

// fileID is a file's device, inode and link count.
type fileID struct {
	Dev   uint64
	Ino   uint64
	Nlink uint64
}

func (f fileID) dir() identity { return identity{Dev: f.Dev, Ino: f.Ino} }

// pathError is a conflict found while walking or reading.
type pathError struct {
	reason Reason
	path   string
}

func (e *pathError) Error() string { return fmt.Sprintf("%s: %s", e.path, e.reason) }

func conflictFrom(err error) (*pathError, bool) {
	var p *pathError
	ok := errors.As(err, &p)
	return p, ok
}

// sameFile compares two infos by device and inode where the platform
// exposes them; elsewhere it cannot prove a swap and reports true.
func sameFile(a, b fs.FileInfo) bool {
	ia, oka := idOf(a)
	ib, okb := idOf(b)
	if !oka || !okb {
		return !identitySupported
	}
	return ia.Dev == ib.Dev && ia.Ino == ib.Ino
}

// descend opens the directory name inside parent without following a
// symbolic link and proves the opened directory is the one inspected.
// A missing name returns an error satisfying errors.Is(fs.ErrNotExist).
func descend(parent *os.Root, name, display string) (*os.Root, fs.FileInfo, error) {
	if err := exactName(parent, name, display); err != nil {
		return nil, nil, err
	}
	info, err := parent.Lstat(name)
	if err != nil {
		return nil, nil, err
	}
	if info.Mode()&fs.ModeSymlink != 0 {
		return nil, nil, &pathError{ReasonSymlink, display}
	}
	if !info.IsDir() {
		return nil, nil, &pathError{ReasonNotDirectory, display}
	}
	child, err := parent.OpenRoot(name)
	if err != nil {
		return nil, nil, err
	}
	opened, err := child.Stat(".")
	if err != nil {
		_ = child.Close()
		return nil, nil, err
	}
	if !sameFile(info, opened) {
		_ = child.Close()
		return nil, nil, &pathError{ReasonUnstable, display}
	}
	return child, opened, nil
}

// walk descends comps below base without following symbolic links. It
// returns the deepest existing directory (base itself when the first
// component is missing; walk never closes base), its info, and how many
// components exist. A missing component is not an error; every other
// failure closes what walk opened and returns a nil directory.
func walk(base *os.Root, baseInfo fs.FileInfo, comps []string, display string) (*os.Root, fs.FileInfo, int, error) {
	cur, curInfo := base, baseInfo
	release := func() {
		if cur != base {
			_ = cur.Close()
		}
	}
	for i, c := range comps {
		next, info, err := descend(cur, c, display+"/"+c)
		if errors.Is(err, fs.ErrNotExist) {
			return cur, curInfo, i, nil
		}
		if err != nil {
			release()
			return nil, nil, i, err
		}
		release()
		cur, curInfo = next, info
		display += "/" + c
	}
	return cur, curInfo, len(comps), nil
}

// fileSnap is a bounded read of one regular file.
type fileSnap struct {
	file     *os.File
	name     string
	info     fs.FileInfo
	id       fileID
	hasID    bool
	data     []byte
	oversize bool
}

func (s *fileSnap) mode() fs.FileMode {
	return s.info.Mode() & (fs.ModePerm | fs.ModeSetuid | fs.ModeSetgid | fs.ModeSticky)
}

// openRegular opens a regular file in dir without following a symlink.
func openRegular(dir *os.Root, name, display string) (*os.File, fs.FileInfo, error) {
	if err := exactName(dir, name, display); err != nil {
		return nil, nil, err
	}
	info, err := dir.Lstat(name)
	if err != nil {
		return nil, nil, err
	}
	if info.Mode()&fs.ModeSymlink != 0 {
		return nil, nil, &pathError{ReasonSymlink, display}
	}
	if !info.Mode().IsRegular() {
		return nil, nil, &pathError{ReasonNonRegular, display}
	}
	f, err := dir.OpenFile(name, readFlags, 0)
	if err != nil {
		return nil, nil, err
	}
	opened, err := f.Stat()
	if err != nil {
		_ = f.Close()
		return nil, nil, err
	}
	if !opened.Mode().IsRegular() || !sameFile(info, opened) {
		_ = f.Close()
		return nil, nil, &pathError{ReasonUnstable, display}
	}
	return f, opened, nil
}

// readRegular reads at most max bytes of a regular file in dir.
func readRegular(dir *os.Root, name, display string, max int) (*fileSnap, error) {
	f, info, err := openRegular(dir, name, display)
	if err != nil {
		return nil, err
	}
	snap, err := snapshotFile(f, name, info, max)
	if err != nil {
		_ = f.Close()
		return nil, err
	}
	return snap, nil
}

func snapshotFile(f *os.File, name string, info fs.FileInfo, max int) (*fileSnap, error) {
	data, err := io.ReadAll(io.NewSectionReader(f, 0, int64(max)+1))
	if err != nil {
		return nil, err
	}
	snap := &fileSnap{file: f, name: name, info: info}
	snap.id, snap.hasID = idOf(info)
	if len(data) > max {
		snap.oversize = true
		data = nil
	}
	snap.data = data
	return snap, nil
}

func (s *fileSnap) close() {
	if s != nil && s.file != nil {
		_ = s.file.Close()
		s.file = nil
	}
}

// check uses the pinned inode, then verifies its live name. Compatible
// holds exclude cooperating writers between these checks and the syscall;
// this is drift detection, not a filesystem compare-and-swap.
func (s *fileSnap) check(dir *os.Root, display string, links uint64) error {
	if s == nil || s.file == nil || s.oversize {
		return &pathError{ReasonUnstable, display}
	}
	info, err := s.file.Stat()
	if err != nil {
		return err
	}
	id, ok := idOf(info)
	if !info.Mode().IsRegular() || !sameFile(info, s.info) ||
		info.Mode() != s.info.Mode() || info.Size() != int64(len(s.data)) ||
		(identitySupported && (!ok || id.Nlink != links)) {
		return &pathError{ReasonUnstable, display}
	}
	data, err := io.ReadAll(io.NewSectionReader(s.file, 0, int64(len(s.data))+1))
	if err != nil {
		return err
	}
	if !bytes.Equal(data, s.data) {
		return &pathError{ReasonUnstable, display}
	}
	after, err := s.file.Stat()
	if err != nil {
		return err
	}
	now, _ := idOf(after)
	if after.Mode() != info.Mode() || after.Size() != info.Size() || now != id {
		return &pathError{ReasonUnstable, display}
	}
	live, err := dir.Lstat(s.name)
	if err != nil {
		return err
	}
	if !live.Mode().IsRegular() || !sameFile(live, after) {
		return &pathError{ReasonUnstable, display}
	}
	return exactName(dir, s.name, display)
}

// exactNameScanLimit bounds the entries exactName enumerates per directory.
const exactNameScanLimit = 65536

// exactName refuses case-folded/normalised aliases rather than accepting
// the spelling through a case-insensitive lookup. Enumeration is bounded.
func exactName(dir *os.Root, name, display string) error {
	return exactNameBounded(dir, name, display, exactNameScanLimit)
}

// exactNameBounded accepts a directory of at most limit entries and refuses
// a larger one with ReasonSpelling (fail closed).
func exactNameBounded(dir *os.Root, name, display string, limit int) error {
	f, err := dir.Open(".")
	if err != nil {
		return err
	}
	defer f.Close()
	found := false
	for seen := 0; ; {
		names, err := f.Readdirnames(256)
		if seen += len(names); seen > limit {
			break
		}
		if len(names) == 0 && err == nil {
			return io.ErrNoProgress
		}
		for _, got := range names {
			if got == name {
				found = true
			} else if strings.EqualFold(got, name) {
				return &pathError{ReasonSpelling, display}
			}
		}
		if errors.Is(err, io.EOF) {
			if found {
				return nil
			}
			return fs.ErrNotExist
		}
		if err != nil {
			return err
		}
	}
	return &pathError{ReasonSpelling, display + " (entry scan limit)"}
}

// listDir returns at most max+1 entry names of dir.
func listDir(dir *os.Root, max int) ([]string, error) {
	f, err := dir.Open(".")
	if err != nil {
		return nil, err
	}
	defer f.Close()
	names, err := f.Readdirnames(max + 1)
	if err != nil && !errors.Is(err, io.EOF) {
		return nil, err
	}
	return names, nil
}

func syncFile(f *os.File, target string) error {
	if fsyncFault != nil {
		if err := fsyncFault(target); err != nil {
			return err
		}
	}
	return f.Sync()
}

func syncDir(dir *os.Root, target string) error {
	f, err := dir.Open(".")
	if err != nil {
		return err
	}
	if err := syncFile(f, target); err != nil {
		_ = f.Close()
		return err
	}
	return f.Close()
}

// mkdirChain creates the missing directories comps below parent with
// mode, fsyncing each directory it created and that directory's parent,
// and returns the leaf (comps must be non-empty). A directory created
// concurrently is accepted only as a plain directory and is left as is.
// parent is never closed.
func mkdirChain(parent *os.Root, comps []string, mode fs.FileMode, display string) (*os.Root, fs.FileInfo, error) {
	cur := parent
	var curInfo fs.FileInfo
	release := func() {
		if cur != parent {
			_ = cur.Close()
		}
	}
	for _, c := range comps {
		name := display + "/" + c
		created := true
		if err := cur.Mkdir(c, 0o700); errors.Is(err, fs.ErrExist) {
			created = false
		} else if err != nil {
			release()
			return nil, nil, err
		}
		next, info, err := descend(cur, c, name)
		if err == nil {
			if created {
				err = chmodSyncDir(next, mode)
			} else {
				err = syncDir(next, syncNewDir)
			}
			if err == nil {
				err = syncDir(cur, syncNewDirParent)
			}
		}
		if err != nil {
			if next != nil {
				_ = next.Close()
			}
			release()
			return nil, nil, err
		}
		release()
		cur, curInfo, display = next, info, name
	}
	return cur, curInfo, nil
}

func chmodSyncDir(dir *os.Root, mode fs.FileMode) error {
	f, err := dir.Open(".")
	if err != nil {
		return err
	}
	if err := f.Chmod(mode); err != nil {
		_ = f.Close()
		return err
	}
	if err := syncFile(f, syncNewDir); err != nil {
		_ = f.Close()
		return err
	}
	return f.Close()
}

// removeOwned removes the regular file name from dir only while it is
// still the inode the caller proved owned.
func removeOwned(dir *os.Root, snap *fileSnap, links uint64, display string) error {
	if err := snap.check(dir, display, links); err != nil {
		return err
	}
	return dir.Remove(snap.name)
}

// removeDir removes the empty directory name from parent only while it
// is still the directory the caller holds (want).
func removeDir(parent *os.Root, name string, want fs.FileInfo, display string) error {
	info, err := parent.Lstat(name)
	if err != nil {
		return err
	}
	if info.Mode()&fs.ModeSymlink != 0 || !info.IsDir() || !sameFile(info, want) {
		return &pathError{ReasonUnstable, display}
	}
	return parent.Remove(name)
}
