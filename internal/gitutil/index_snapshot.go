// Isolated index transactions for `tpatch land` (GH #7 rev-6).
//
// Earlier revisions staged into the operator's LIVE index and rolled it
// back on failure. That is unsafe in two ways a reviewer correctly
// caught: a blind restore discards any `git add` the operator ran
// concurrently, and a "successful" land can silently include content
// the operator staged mid-flight.
//
// So land no longer mutates the live index while it works. It seeds a
// private temporary index byte-identically from the live one, performs
// every `git add`, every staged-path audit and the commit itself with
// `GIT_INDEX_FILE` pointing at that temp file, and only publishes the
// result while holding Git's own `<index>.lock`. Before publishing it
// re-compares the live index against the snapshot taken at the start;
// any divergence means a concurrent Git operation and land refuses
// without overwriting anything.
//
// Honest scope of the guarantee:
//
//   - This serializes INDEX writes against other Git processes, because
//     `<index>.lock` is the same lock `git add` and `git commit` take.
//   - It does NOT protect against arbitrary concurrent mutation of refs
//     or of the working tree. A concurrent `git checkout`, `git reset
//     --hard` or a direct ref update is outside what an index lock can
//     express, and land does not claim otherwise.

package gitutil

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// IndexFileState is a byte-for-byte capture of an index file, including
// the "there is no index" case.
type IndexFileState struct {
	Path    string
	Existed bool
	Data    []byte
	Mode    fs.FileMode
}

// Matches reports whether two captures describe the same content and
// mode, or agree that the file is absent.
func (s *IndexFileState) Matches(other *IndexFileState) bool {
	if s == nil || other == nil {
		return s == other
	}
	if s.Existed != other.Existed {
		return false
	}
	if !s.Existed {
		return true
	}
	return s.Mode == other.Mode && bytes.Equal(s.Data, other.Data)
}

// EffectiveIndexPath resolves the index file Git will actually use for
// repoRoot, as an absolute path, WITHOUT altering any byte of the name.
//
// Precedence mirrors Git's own:
//
//  1. `GIT_INDEX_FILE`, taken verbatim — leading and trailing spaces
//     and tabs are legitimate path bytes and are preserved. A relative
//     value is resolved against repoRoot, the working directory every
//     git subprocess tpatch spawns runs in.
//  2. Otherwise `git rev-parse --git-path index`. Only the single
//     protocol line terminator is stripped; any further newline means
//     the answer is ambiguous (a path containing a newline is
//     indistinguishable from two answers) and is refused.
func EffectiveIndexPath(repoRoot string) (string, error) {
	if env, ok := os.LookupEnv("GIT_INDEX_FILE"); ok && env != "" {
		if !filepath.IsAbs(env) {
			return filepath.Join(repoRoot, env), nil
		}
		return env, nil
	}
	out, err := runGit(repoRoot, "rev-parse", "--git-path", "index")
	if err != nil {
		return "", fmt.Errorf("resolve effective git index: %w", err)
	}
	p := strings.TrimSuffix(out, "\n")
	p = strings.TrimSuffix(p, "\r")
	if p == "" {
		return "", fmt.Errorf("resolve effective git index: git returned an empty path")
	}
	if strings.Contains(p, "\n") {
		return "", fmt.Errorf("resolve effective git index: ambiguous multi-line output %q; refusing to guess which line names the index", truncateForError(out))
	}
	if !filepath.IsAbs(p) {
		p = filepath.Join(repoRoot, p)
	}
	return p, nil
}

// requireRegularIndexFile refuses a symlinked or otherwise non-regular
// index before anything is staged.
//
// Lstat, never Stat: following a symlink and then publishing over it
// would silently replace the link with a regular file and write Git
// state wherever the link happened to point. An absent index is fine —
// that is simply the never-staged state.
func requireRegularIndexFile(path string) error {
	info, err := os.Lstat(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return fmt.Errorf("inspect effective git index %q: %w", path, err)
	}
	mode := info.Mode()
	if mode&fs.ModeSymlink != 0 {
		return fmt.Errorf(
			"effective git index %q is a symlink.\n"+
				"tpatch refuses to stage through it: publishing an index would replace the link with a regular file and write Git state to wherever it points.\n"+
				"Replace the symlink with a real index (or point GIT_INDEX_FILE at the real path) and retry",
			path)
	}
	if !mode.IsRegular() {
		return fmt.Errorf(
			"effective git index %q is not a regular file (mode %s).\n"+
				"tpatch refuses to stage through it. Point GIT_INDEX_FILE at a regular file and retry",
			path, mode)
	}
	return nil
}

// CaptureIndexFileState reads an index file's existence, exact bytes
// and mode. The file is only read, never touched.
func CaptureIndexFileState(path string) (*IndexFileState, error) {
	st := &IndexFileState{Path: path}
	info, err := os.Lstat(path)
	if err != nil {
		if os.IsNotExist(err) {
			return st, nil
		}
		return nil, fmt.Errorf("stat index %q: %w", path, err)
	}
	if !info.Mode().IsRegular() {
		return nil, fmt.Errorf("index %q is not a regular file (mode %s)", path, info.Mode())
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read index %q: %w", path, err)
	}
	st.Existed = true
	st.Data = data
	st.Mode = info.Mode().Perm()
	return st, nil
}

// Failure seams. Production leaves every hook nil; tests set them to
// inject a failure at one exact step of the durable publish and then
// assert that the live index is either the complete old file or the
// complete new one, never a truncation, and that no lock this
// transaction owns is left behind.
//
// Each hook receives the TARGET path, so a test can fail only the live
// index publication and leave unrelated durable writes (such as seeding
// the alternate index) alone.
var (
	publishHookWrite   func(path string) error
	publishHookSync    func(path string) error
	publishHookClose   func(path string) error
	publishHookChmod   func(path string) error
	publishHookRename  func(path string) error
	publishHookDirSync func(path string) error
)

// SetPublishRenameHookForTest injects a failure at the rename step of
// the durable publish. Tests in other packages use it to exercise the
// "publication failed" contracts; production always leaves it nil.
func SetPublishRenameHookForTest(f func(path string) error) { publishHookRename = f }

func SetPublishDirSyncHookForTest(f func(path string) error) { publishHookDirSync = f }

// IndexTransaction isolates a sequence of index mutations in a private
// temporary index and publishes the result durably, under Git's own
// index lock.
//
// Lock ownership is tracked SEPARATELY from the open descriptor
// (GH #7 rev-7 F1). Closing the descriptor is not the same as giving up
// responsibility for the file: a later chmod/rename failure must still
// remove the `<index>.lock` this transaction created, or the repository
// is left wedged behind a stale lock nobody will clean up. A lock this
// transaction did NOT create is never touched.
type IndexTransaction struct {
	RepoRoot string
	// LivePath is the operator's effective index.
	LivePath string
	// TempPath is the private index every staged operation writes to.
	TempPath string
	// LockNonce identifies the lock this transaction created, so crash
	// recovery can distinguish our stale lock from a foreign one.
	LockNonce string

	live *IndexFileState
	// Bind the effective parent without rewriting the operator's path.
	liveDir             *IndexDirectory
	alternateDir        *IndexDirectory
	alternateRequired   bool
	scratchInfo         os.FileInfo
	scratchState        *IndexFileState
	synced              *IndexFileState
	lockInfo            os.FileInfo
	lockNonceForRelease string
	tempDir             string
	lockPath            string
	lockFile            *os.File
	// lockOwned is the authority on cleanup responsibility. It stays
	// true across retryable unlink failures, not loss of ownership.
	lockOwned bool
	closed    bool
}

// BeginIndexTransaction validates the effective index, snapshots it and
// seeds a private temporary index with identical bytes in a throwaway
// directory this transaction owns.
func BeginIndexTransaction(repoRoot string) (*IndexTransaction, error) {
	tempDir, err := os.MkdirTemp("", "tpatch-land-index-*")
	if err != nil {
		return nil, fmt.Errorf("create temp index directory: %w", err)
	}
	tx, err := BeginIndexTransactionAt(repoRoot, filepath.Join(tempDir, "index"))
	if err != nil {
		_ = os.RemoveAll(tempDir)
		return nil, err
	}
	tx.tempDir = tempDir
	return tx, nil
}

// BeginIndexTransactionAt is BeginIndexTransaction with the alternate
// index at a caller-chosen path, which the caller owns.
//
// GH #7 rev-8: `land` points this at the DURABLE retained index inside
// its journal directory, so the very file that staging, audits, hooks
// and `git commit` mutate is the file crash recovery later reads. A
// separate ephemeral copy could not capture a hook's edits, which is
// precisely the evidence recovery needs.
//
// When the repository has never staged anything the live index is
// absent; the alternate index is left absent too, so the first
// `git add` creates it exactly as Git would.
func BeginIndexTransactionAt(repoRoot, altIndexPath string) (*IndexTransaction, error) {
	livePath, err := EffectiveIndexPath(repoRoot)
	if err != nil {
		return nil, err
	}
	if err := requireRegularIndexFile(livePath); err != nil {
		return nil, err
	}
	live, err := CaptureIndexFileState(livePath)
	if err != nil {
		return nil, err
	}
	nonce, err := randomNonce()
	if err != nil {
		return nil, err
	}
	tx := &IndexTransaction{
		RepoRoot:  repoRoot,
		LivePath:  livePath,
		TempPath:  altIndexPath,
		LockNonce: nonce,
		live:      live,
		lockPath:  livePath + ".lock",
	}
	if err := os.MkdirAll(filepath.Dir(altIndexPath), 0o700); err != nil {
		return nil, fmt.Errorf("create alternate index directory: %w", err)
	}
	tx.alternateDir, err = BindIndexDirectory(filepath.Dir(altIndexPath))
	if err != nil {
		return nil, err
	}
	if live.Existed {
		mode := live.Mode
		if mode == 0 {
			mode = 0o644
		}
		if err := tx.alternateDir.writeFile(altIndexPath, live.Data, mode, nil); err != nil {
			return nil, fmt.Errorf("seed alternate index: %w", err)
		}
		if err := tx.recordScratch(); err != nil {
			return nil, fmt.Errorf("identify seeded index: %w", err)
		}
		if !bytes.Equal(tx.scratchState.Data, live.Data) {
			return nil, fmt.Errorf("seeded index changed")
		}
	} else if rmErr := os.Remove(altIndexPath); rmErr == nil {
		if err := tx.alternateDir.Sync(); err != nil {
			return nil, err
		}
	} else if !os.IsNotExist(rmErr) {
		return nil, fmt.Errorf("clear a stale alternate index: %w", rmErr)
	}
	return tx, nil
}

// SyncAlternateIndex includes any hook and write-tree changes.
func (tx *IndexTransaction) SyncAlternateIndex() error {
	tx.alternateRequired = true
	if err := tx.alternateDir.SyncRetained(tx.TempPath); err != nil {
		return err
	}
	state, err := CaptureIndexFileState(tx.TempPath)
	if err != nil {
		return err
	}
	if !state.Existed {
		return fmt.Errorf("retained index disappeared after sync")
	}
	tx.synced = state
	return nil
}

func (tx *IndexTransaction) CheckSyncedAlternate() error {
	if err := tx.alternateDir.Check(); err != nil {
		return err
	}
	now, err := CaptureIndexFileState(tx.TempPath)
	if err != nil {
		return err
	}
	if tx.synced == nil || !tx.synced.Matches(now) {
		return fmt.Errorf("retained index missing or changed after sync")
	}
	return nil
}

// AdoptLock retains the legacy no-result API. Only adopt a matching
// sentinel; otherwise PublishLocked refuses and Close leaves it alone.
func (tx *IndexTransaction) AdoptLock() {
	if tx.lockOwned {
		return
	}
	dir, err := BindIndexDirectory(filepath.Dir(tx.lockPath))
	if err != nil {
		return
	}
	info, err := indexIdentity(tx.lockPath, false)
	if err != nil {
		return
	}
	nonce, ours, err := LockNonceAt(tx.lockPath)
	if err != nil || !ours || nonce != tx.LockNonce {
		return
	}
	tx.liveDir, tx.lockInfo, tx.lockOwned = dir, info, true
	tx.lockNonceForRelease = tx.LockNonce
}

// LiveState exposes the start-of-transaction snapshot for journalling.
func (tx *IndexTransaction) LiveState() *IndexFileState { return tx.live }

// LockPath is the `<index>.lock` path this transaction contends for.
func (tx *IndexTransaction) LockPath() string { return tx.lockPath }

// Env returns the environment every git subprocess in this transaction
// must run with, so staging, audits, the commit and its hooks all see
// the private index instead of the operator's.
func (tx *IndexTransaction) Env() []string {
	// Once handed to Git, absence is no longer an unused transaction.
	tx.alternateRequired = true
	return append(os.Environ(), "GIT_INDEX_FILE="+tx.TempPath)
}

// LockLive takes Git's own `<index>.lock` with O_EXCL — the same lock
// `git add` and `git commit` contend for — and records this
// transaction's nonce in it so a crash leaves identifiable evidence.
//
// The lock is a MUTEX SENTINEL only. It is never renamed onto the index
// as the data file; publication uses a separate temp (see
// PublishLocked), so a publish failure can never destroy the live index
// by consuming the lock.
func (tx *IndexTransaction) LockLive() error {
	if tx.lockOwned {
		return fmt.Errorf("index lock already held")
	}
	if err := os.MkdirAll(filepath.Dir(tx.lockPath), 0o755); err != nil {
		return fmt.Errorf("prepare index lock directory: %w", err)
	}
	dir, err := BindIndexDirectory(filepath.Dir(tx.lockPath))
	if err != nil {
		return err
	}
	tx.liveDir = dir
	f, err := os.OpenFile(tx.lockPath, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644)
	if err != nil {
		if os.IsExist(err) {
			return fmt.Errorf(
				"cannot acquire the Git index lock %q: another Git process is writing the index.\n"+
					"Wait for it to finish (or remove the stale lock yourself if you are certain none is running) and retry",
				tx.lockPath)
		}
		return fmt.Errorf("acquire index lock %q: %w", tx.lockPath, err)
	}
	tx.lockFile = f
	tx.lockNonceForRelease = ""
	tx.lockOwned = true
	tx.lockInfo, err = f.Stat()
	if err != nil {
		return fmt.Errorf("identify index lock: %w", err)
	}
	if _, werr := f.WriteString(lockSentinelPrefix + tx.LockNonce + "\n"); werr != nil {
		return fmt.Errorf("write index lock sentinel: %w", werr)
	}
	tx.lockNonceForRelease = tx.LockNonce
	if serr := f.Sync(); serr != nil {
		return fmt.Errorf("sync index lock sentinel: %w", serr)
	}
	return nil
}

// lockSentinelPrefix marks a lock file this tool created.
const lockSentinelPrefix = "tpatch-land-lock "

// FileIno returns a file's inode number when the platform exposes one.
// Used to strengthen stale-lock identification beyond the nonce alone.
// Platforms without inodes report ok=false and the check is skipped.
func FileIno(path string) (uint64, bool) {
	info, err := os.Lstat(path)
	if err != nil {
		return 0, false
	}
	return fileInoFromInfo(info)
}

// LockNonceAt reads the nonce out of a lock file, reporting whether the
// lock was created by tpatch at all. A lock with any other content is
// foreign and must never be removed.
func LockNonceAt(lockPath string) (nonce string, ours bool, err error) {
	body, err := os.ReadFile(lockPath)
	if err != nil {
		return "", false, err
	}
	line := strings.TrimSuffix(string(body), "\n")
	if !strings.HasPrefix(line, lockSentinelPrefix) {
		return "", false, nil
	}
	return strings.TrimPrefix(line, lockSentinelPrefix), true, nil
}

// VerifyLiveUnchanged compares the live index against the Begin
// snapshot. Call it while the lock is held.
//
// A divergence means the operator ran a concurrent Git operation while
// land was staging. Publishing over it would discard their work, so the
// caller must refuse.
func (tx *IndexTransaction) VerifyLiveUnchanged() error {
	current, err := CaptureIndexFileState(tx.LivePath)
	if err != nil {
		return err
	}
	if tx.live.Matches(current) {
		return nil
	}
	return fmt.Errorf(
		"the Git index changed while `tpatch land` was staging (a concurrent `git add`, `git reset` or similar).\n" +
			"Nothing was committed and your index was left exactly as you last set it.\n" +
			"Re-run `tpatch land` once the other Git operation has finished")
}

// PublishLocked durably writes the temporary index over the live one
// while the owned lock is held.
//
// The lock is NOT the data file (GH #7 rev-7 F2). Bytes go to a
// separate O_EXCL temp in the live index's own
// directory, are fsynced, chmod'd to the intended mode, renamed onto
// the live index, and the parent directory is fsynced. A failed
// unlink leaves Close responsible for another checked attempt.
func (tx *IndexTransaction) PublishLocked() error {
	if !tx.lockOwned {
		return fmt.Errorf("publish index: lock not held")
	}
	temp, err := CaptureIndexFileState(tx.TempPath)
	if err != nil {
		return tx.joinRelease(err)
	}
	if !temp.Existed {
		if tx.live.Existed || tx.alternateRequired || tx.tempDir == "" {
			return tx.joinRelease(fmt.Errorf("publish index: missing retained index"))
		}
		// Nothing was ever staged and the live index was absent:
		// publishing means leaving that state in place.
		return tx.releaseOwnedLock()
	}
	if tx.synced != nil && !tx.synced.Matches(temp) {
		return tx.joinRelease(fmt.Errorf("publish index: retained index changed after sync"))
	}
	// Windows needs the handle closed before another process can rename
	// the sentinel. The exclusive name, not the handle, is Git's mutex.
	if tx.lockFile != nil {
		err := tx.lockFile.Close()
		tx.lockFile = nil
		if err != nil {
			return tx.joinRelease(err)
		}
	}
	check := func() error {
		if err := tx.alternateDir.Check(); err != nil {
			return err
		}
		now, err := CaptureIndexFileState(tx.TempPath)
		if err != nil {
			return err
		}
		if !temp.Matches(now) {
			return fmt.Errorf("publish index: retained index changed before rename")
		}
		current, err := CaptureIndexFileState(tx.LivePath)
		if err != nil {
			return err
		}
		if !tx.live.Matches(current) {
			return fmt.Errorf("publish index: live index changed before rename")
		}
		return tx.liveDir.CheckLock(tx.lockPath, tx.lockInfo, tx.LockNonce)
	}
	if err := tx.liveDir.PublishIndex(tx.LivePath, temp.Data, tx.live.Mode, temp.Mode, check); err != nil {
		return tx.joinRelease(err)
	}
	if tx.synced != nil {
		if err := tx.CheckSyncedAlternate(); err != nil {
			return tx.joinRelease(err)
		}
	}
	return tx.releaseOwnedLock()
}

// PublishedIndexMode is shared by both publishers and postimage recognition.
func PublishedIndexMode(live, retained fs.FileMode) fs.FileMode {
	if live != 0 {
		return live
	}
	if retained != 0 {
		return retained
	}
	return 0644
}

func (d *IndexDirectory) PublishIndex(target string, data []byte, live, retained fs.FileMode, check func() error) error {
	if check == nil || filepath.Dir(target) != d.path {
		return fmt.Errorf("invalid live publication guard or parent")
	}
	if err := d.Check(); err != nil {
		return err
	}
	return d.writeFile(target, data, PublishedIndexMode(live, retained), check)
}

// DurableWriteFile publishes via a synced temporary file and parent barrier.
func DurableWriteFile(dir, target string, data []byte, mode fs.FileMode) error {
	parent, err := BindIndexDirectory(dir)
	if err != nil {
		return err
	}
	if filepath.Dir(target) != filepath.Clean(dir) {
		actual, err := BindIndexDirectory(filepath.Dir(target))
		if err != nil {
			return err
		}
		if !os.SameFile(parent.info, actual.info) {
			return fmt.Errorf("publish index: wrong target directory")
		}
	}
	return parent.writeFile(target, data, mode, nil)
}

func (parent *IndexDirectory) writeFile(target string, data []byte, mode fs.FileMode, check func() error) error {
	dir := parent.path
	tmp, err := os.CreateTemp(dir, ".tpatch-publish-*")
	if err != nil {
		return fmt.Errorf("publish index: create temp in %q: %w", dir, err)
	}
	tmpPath := tmp.Name()
	owned, err := tmp.Stat()
	if err != nil {
		return errors.Join(fmt.Errorf("cannot identify or safely remove publish temp %q: %w", tmpPath, err), tmp.Close())
	}
	checkTemp := func() error {
		if err := parent.Check(); err != nil {
			return err
		}
		now, err := os.Lstat(tmpPath)
		if err != nil {
			return err
		}
		if !now.Mode().IsRegular() || !os.SameFile(owned, now) {
			return fmt.Errorf("publish temp changed")
		}
		return nil
	}
	removeTmp := func(primary error) error {
		if err := checkTemp(); err != nil {
			return errors.Join(primary, fmt.Errorf("cannot safely remove publish temp %q: %w", tmpPath, err))
		}
		if rerr := os.Remove(tmpPath); rerr != nil && !os.IsNotExist(rerr) {
			return fmt.Errorf("%w; additionally removing the publish temp %q failed: %w", primary, tmpPath, rerr)
		}
		return primary
	}
	cleanup := func(primary error) error { return removeTmp(errors.Join(primary, tmp.Close())) }

	if publishHookWrite != nil {
		if herr := publishHookWrite(target); herr != nil {
			return cleanup(fmt.Errorf("publish index: write: %w", herr))
		}
	}
	if _, err := tmp.Write(data); err != nil {
		return cleanup(fmt.Errorf("publish index: write: %w", err))
	}
	if publishHookSync != nil {
		if herr := publishHookSync(target); herr != nil {
			return cleanup(fmt.Errorf("publish index: fsync: %w", herr))
		}
	}
	if err := tmp.Sync(); err != nil {
		return cleanup(fmt.Errorf("publish index: fsync: %w", err))
	}
	if publishHookClose != nil {
		if herr := publishHookClose(target); herr != nil {
			return cleanup(fmt.Errorf("publish index: close: %w", herr))
		}
	}
	if err := tmp.Close(); err != nil {
		return removeTmp(fmt.Errorf("publish index: close: %w", err))
	}
	if publishHookChmod != nil {
		if herr := publishHookChmod(target); herr != nil {
			return removeTmp(fmt.Errorf("publish index: chmod: %w", herr))
		}
	}
	if err := checkTemp(); err != nil {
		return removeTmp(err)
	}
	if err := os.Chmod(tmpPath, mode); err != nil {
		return removeTmp(fmt.Errorf("publish index: chmod: %w", err))
	}
	if publishHookRename != nil {
		if herr := publishHookRename(target); herr != nil {
			return removeTmp(fmt.Errorf("publish index: rename onto %q: %w", target, herr))
		}
	}
	if err := checkTemp(); err != nil {
		return removeTmp(err)
	}
	if check != nil {
		if err := check(); err != nil {
			return removeTmp(err)
		}
	}
	if err := os.Rename(tmpPath, target); err != nil {
		return removeTmp(fmt.Errorf("publish index: rename onto %q: %w", target, err))
	}
	if publishHookDirSync != nil {
		if herr := publishHookDirSync(target); herr != nil {
			return &InstalledWriteError{fmt.Errorf("publish index: fsync directory %q: %w", dir, herr)}
		}
	}
	if err := parent.Sync(); err != nil {
		return &InstalledWriteError{err}
	}
	return nil
}

// InstalledWriteError means rename succeeded but durability is unconfirmed.
type InstalledWriteError struct{ cause error }

func (e *InstalledWriteError) Error() string {
	return "rename succeeded but durability is unconfirmed: " + e.cause.Error()
}
func (e *InstalledWriteError) Unwrap() error { return e.cause }

// joinRelease releases the owned lock and folds any release failure
// into the primary error, so cleanup problems are never silent.
func (tx *IndexTransaction) joinRelease(primary error) error {
	if rerr := tx.releaseOwnedLock(); rerr != nil {
		return fmt.Errorf("%w; additionally: %w", primary, rerr)
	}
	return primary
}

// releaseOwnedLock closes the descriptor if it is still open and
// removes the lock file — but only when this transaction created it.
// Ownership survives a closed descriptor, which is the whole point.
func (tx *IndexTransaction) releaseOwnedLock() error {
	var closeErr error
	if tx.lockFile != nil {
		closeErr = tx.lockFile.Close()
		tx.lockFile = nil
	}
	if !tx.lockOwned {
		return closeErr
	}
	retry, err := tx.liveDir.removeIndexLock(tx.lockPath, tx.lockInfo, tx.lockNonceForRelease)
	tx.lockOwned = retry
	return errors.Join(closeErr, err)
}

// Close releases any lock this transaction still owns and removes the
// private temp index. Safe to call more than once, on every exit path.
func (tx *IndexTransaction) Close() error {
	if tx == nil || tx.closed {
		return nil
	}
	lockErr := tx.releaseOwnedLock()
	tx.closed = !tx.lockOwned
	var tempErr error
	// Only a directory this transaction created is removed. When the
	// caller supplied the alternate index path (land's durable retained
	// index) its lifetime belongs to the caller's journal.
	if tx.tempDir != "" {
		if err := tx.alternateDir.Check(); err != nil {
			tempErr = fmt.Errorf("cannot safely remove private index directory: %w", err)
		} else if err := os.RemoveAll(tx.tempDir); err != nil {
			tempErr = fmt.Errorf("remove temp index %q: %w", tx.tempDir, err)
		}
		tx.tempDir = ""
	}
	switch {
	case lockErr != nil && tempErr != nil:
		return fmt.Errorf("%v; %v", lockErr, tempErr)
	case lockErr != nil:
		return lockErr
	default:
		return tempErr
	}
}

// randomNonce returns a hex nonce used to mark an owned lock.
func randomNonce() (string, error) {
	buf := make([]byte, 16)
	if _, err := rand.Read(buf); err != nil {
		return "", fmt.Errorf("generate lock nonce: %w", err)
	}
	return hex.EncodeToString(buf), nil
}

// StagedPathsEnv returns every path present in the index reachable
// through `env` as a change against HEAD, byte-exactly.
//
// `git diff --cached --name-only -z` is NUL-delimited and never quotes,
// so paths containing spaces, tabs or newlines survive intact — exactly
// the class of worktree name the audit has to catch. A repository with
// no HEAD yet falls back to `git ls-files --cached -z`, where every
// indexed path is by definition new.
func StagedPathsEnv(repoRoot string, env []string) ([]string, error) {
	out, err := runGitWithEnv(repoRoot, env, "-c", "core.quotePath=false",
		"diff", "--cached", "--name-only", "-z")
	if err != nil {
		fallback, ferr := runGitWithEnv(repoRoot, env, "-c", "core.quotePath=false",
			"ls-files", "--cached", "-z")
		if ferr != nil {
			return nil, fmt.Errorf("list staged paths: %v (ls-files fallback: %v)", err, ferr)
		}
		out = fallback
	}
	var paths []string
	for _, p := range strings.Split(out, "\x00") {
		if p == "" {
			continue
		}
		paths = append(paths, filepath.ToSlash(p))
	}
	return paths, nil
}

// StagedPaths is StagedPathsEnv against the ambient environment.
func StagedPaths(repoRoot string) ([]string, error) {
	return StagedPathsEnv(repoRoot, nil)
}

// AuditStagedPathsForNestedWorktreesEnv rediscovers the registered
// linked worktrees nested under repoRoot and returns every path staged
// in the index reachable through `env` that falls inside one.
//
// This is the post-stage half of land's transaction: it inspects what
// was actually staged rather than what land intended to stage, so it
// catches a worktree registered during the staging step itself.
// Discovery failure is returned as the fail-closed class.
func AuditStagedPathsForNestedWorktreesEnv(repoRoot string, env []string) (contaminated []string, err error) {
	nested, err := NestedWorktreePrefixes(repoRoot)
	if err != nil {
		return nil, err
	}
	staged, err := StagedPathsEnv(repoRoot, env)
	if err != nil {
		return nil, err
	}
	if len(nested) == 0 {
		return nil, nil
	}
	for _, p := range staged {
		if PathUnderNestedWorktree(p, nested) {
			contaminated = append(contaminated, p)
		}
	}
	return contaminated, nil
}

// IndexEntriesEnv lists EVERY path present in the index reachable
// through `env`, byte-exactly, regardless of how it compares to HEAD.
//
// This is the post-commit question. `git diff --cached` compares the
// index against HEAD, so once a commit has been made from a
// contaminated index the contamination is invisible there — it is in
// HEAD too. The full listing still shows it.
func IndexEntriesEnv(repoRoot string, env []string) ([]string, error) {
	out, err := runGitWithEnv(repoRoot, env, "-c", "core.quotePath=false",
		"ls-files", "--cached", "-z")
	if err != nil {
		return nil, fmt.Errorf("list index entries: %w", err)
	}
	var paths []string
	for _, p := range strings.Split(out, "\x00") {
		if p == "" {
			continue
		}
		paths = append(paths, filepath.ToSlash(p))
	}
	return paths, nil
}

// AuditIndexEntriesForNestedWorktreesEnv returns every path PRESENT in
// the index that falls inside a currently registered nested linked
// worktree.
//
// Used after `git commit` returns, where the diff-against-HEAD audit is
// blind: a hook that staged a nested worktree and let the commit
// succeed put the gitlink into HEAD as well, so only the full index
// listing can still see it.
func AuditIndexEntriesForNestedWorktreesEnv(repoRoot string, env []string) (contaminated []string, err error) {
	nested, err := NestedWorktreePrefixes(repoRoot)
	if err != nil {
		return nil, err
	}
	if len(nested) == 0 {
		return nil, nil
	}
	entries, err := IndexEntriesEnv(repoRoot, env)
	if err != nil {
		return nil, err
	}
	for _, p := range entries {
		if PathUnderNestedWorktree(p, nested) {
			contaminated = append(contaminated, p)
		}
	}
	return contaminated, nil
}

// AuditStagedPathsForNestedWorktrees audits the ambient index.
func AuditStagedPathsForNestedWorktrees(repoRoot string) ([]string, error) {
	return AuditStagedPathsForNestedWorktreesEnv(repoRoot, nil)
}

// runGitWithEnv runs git in repoRoot with an explicit environment.
// A nil env inherits the process environment unchanged.
func runGitWithEnv(repoRoot string, env []string, args ...string) (string, error) {
	cmd := exec.Command("git", args...)
	cmd.Dir = repoRoot
	if env != nil {
		cmd.Env = env
	}
	out, err := cmd.Output()
	if err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			return string(out), fmt.Errorf("git %s: %s", strings.Join(args, " "), string(exitErr.Stderr))
		}
		return string(out), err
	}
	return string(out), nil
}
