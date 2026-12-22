package gitutil

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

// IndexDirectory binds a later barrier to the directory observed before
// mutation. Use handle-derived identity: Windows path stats can defer ID lookup.
type IndexDirectory struct {
	path string
	info os.FileInfo
}

func BindIndexDirectory(path string) (*IndexDirectory, error) {
	info, err := indexIdentity(path, true)
	if err != nil {
		return nil, fmt.Errorf("bind index directory %q: %w", path, err)
	}
	return &IndexDirectory{path, info}, nil
}

func (d *IndexDirectory) Check() error {
	now, err := indexIdentity(d.path, true)
	if err != nil {
		return err
	}
	if !os.SameFile(d.info, now) {
		return fmt.Errorf("index directory %q changed", d.path)
	}
	return nil
}

func (d *IndexDirectory) Sync() error {
	if err := flushIndexObject(d.path, d.info, true); err != nil {
		return fmt.Errorf("fsync directory %q: %w", d.path, err)
	}
	return nil
}

// SyncRetained flushes an existing index after Git may have replaced it.
func (d *IndexDirectory) SyncRetained(path string) error {
	if filepath.Dir(path) != d.path {
		return fmt.Errorf("unexpected retained index directory: %q", path)
	}
	if err := d.Check(); err != nil {
		return err
	}
	expected, err := indexIdentity(path, false)
	if err != nil {
		return fmt.Errorf("inspect retained index %q: %w", path, err)
	}
	if err := flushIndexObject(path, expected, false); err != nil {
		return fmt.Errorf("fsync retained index %q: %w", path, err)
	}
	return d.Sync()
}

func indexIdentity(path string, dir bool) (os.FileInfo, error) {
	f, err := openIndexObject(path, false, dir)
	if err != nil {
		return nil, err
	}
	info, err := checkedIndexInfo(f, dir)
	return info, errors.Join(err, f.Close())
}

func checkedIndexInfo(f *os.File, dir bool) (os.FileInfo, error) {
	info, err := f.Stat()
	if err != nil {
		return nil, err
	}
	if dir && !info.IsDir() || !dir && !info.Mode().IsRegular() {
		return nil, fmt.Errorf("wrong index object type at %q (%s)", f.Name(), info.Mode())
	}
	return info, nil
}

func flushIndexObject(path string, expected os.FileInfo, dir bool) error {
	f, err := openIndexObject(path, true, dir)
	if err != nil {
		return err
	}
	actual, err := checkedIndexInfo(f, dir)
	if err == nil && !os.SameFile(expected, actual) {
		err = fmt.Errorf("index object %q changed before flush", path)
	}
	if err == nil {
		err = flushIndexHandle(f)
	}
	return errors.Join(err, f.Close())
}

func (d *IndexDirectory) LockIdentity(path string) (os.FileInfo, error) {
	if filepath.Dir(path) != d.path {
		return nil, fmt.Errorf("unexpected index lock directory: %q", path)
	}
	if err := d.Check(); err != nil {
		return nil, err
	}
	return indexIdentity(path, false)
}

func (d *IndexDirectory) CheckLock(path string, owned os.FileInfo, nonce string) error {
	now, err := d.LockIdentity(path)
	if err != nil {
		return fmt.Errorf("check index lock %q: %w", path, err)
	}
	if owned == nil || !os.SameFile(owned, now) {
		return fmt.Errorf("index lock %q changed; left untouched", path)
	}
	if nonce != "" {
		got, ours, err := LockNonceAt(path)
		if err != nil {
			return err
		}
		if !ours || got != nonce {
			return fmt.Errorf("index lock %q sentinel changed; left untouched", path)
		}
	}
	return nil
}

var unlinkIndexLock = os.Remove
var syncAfterLockRemoval = (*IndexDirectory).Sync

func (d *IndexDirectory) RemoveIndexLock(path string, owned os.FileInfo, nonce string) error {
	_, err := d.removeIndexLock(path, owned, nonce)
	return err
}

// Only failed unlink of a verified lock leaves responsibility for a retry.
func (d *IndexDirectory) removeIndexLock(path string, owned os.FileInfo, nonce string) (bool, error) {
	if err := d.CheckLock(path, owned, nonce); err != nil {
		return false, err
	}
	if err := unlinkIndexLock(path); err != nil {
		return !os.IsNotExist(err), fmt.Errorf("release index lock %q: %w", path, err)
	}
	if err := syncAfterLockRemoval(d); err != nil {
		return false, fmt.Errorf("index lock removed but directory barrier failed: %w", err)
	}
	return false, nil
}
