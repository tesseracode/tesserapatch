// Package recipeinventory captures read-only host artifacts for recipe assessment.
// A snapshot is not publication authority and cannot authorize a write.
package recipeinventory

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
)

const (
	MaxFileBytes  = 8 << 20
	MaxTotalBytes = 64 << 20
	MaxEntries    = 4096
)

var (
	ErrUnsupported = errors.New("rooted recipe inventory is unsupported on this platform")
	ErrUnsafe      = errors.New("unsafe recipe inventory path")
	ErrChanged     = errors.New("recipe inventory changed")
	ErrLimit       = errors.New("recipe inventory limit exceeded")
)

type Identity struct {
	Device uint64 `json:"device"`
	Inode  uint64 `json:"inode"`
}

type Binding struct {
	Path     string    `json:"path"`
	Kind     string    `json:"kind"`
	Identity *Identity `json:"identity,omitempty"`
	Mode     uint32    `json:"mode,omitempty"`
	Length   int64     `json:"length,omitempty"`
	SHA256   string    `json:"sha256,omitempty"`
	Listed   bool      `json:"listed,omitempty"`
	Names    []string  `json:"names,omitempty"`
}

type directory struct {
	root   *os.File
	parent *os.File
	name   string
	info   fs.FileInfo
	id     Identity
	names  []string
	listed bool
	// Per-snapshot seams exercise the descriptor checks without racing a
	// process-global pathname observer. Production leaves them nil.
	beforeFileOpen func()
	afterFileOpen  func()
	afterDirOpen   func()
	beforeKindList func()
}

type file struct {
	parent *directory
	name   string
	info   fs.FileInfo
	body   []byte
	bind   Binding
}

// Snapshot owns retained directory handles; Close must be called by its owner.
// It is single-goroutine owned. Returned bytes and bindings are detached copies.
type Snapshot struct {
	anchors []*directory
	dirs    map[string]*directory
	files   map[string]file
	missing map[string]*directory
	total   int
	closed  bool
}

// Open binds the canonical, absolute workspace path one component at a time.
// No path is resolved through a symlink, including the workspace's ancestors.
func Open(absolute string) (_ *Snapshot, err error) {
	if !supported {
		return nil, ErrUnsupported
	}
	if !filepath.IsAbs(absolute) || filepath.Clean(absolute) != absolute {
		return nil, fmt.Errorf("%w: workspace must be a canonical absolute path", ErrUnsafe)
	}
	s := &Snapshot{
		dirs:    make(map[string]*directory),
		files:   make(map[string]file),
		missing: make(map[string]*directory),
	}
	defer func() {
		if err != nil {
			err = errors.Join(err, s.Close())
		}
	}()
	root, err := os.OpenFile(string(filepath.Separator), directoryFlags(), 0)
	if err != nil {
		return nil, err
	}
	d := &directory{root: root}
	s.anchors = append(s.anchors, d)
	d.info, err = root.Stat()
	if err != nil {
		return nil, err
	}
	d.id, err = identity(d.info, false)
	if err != nil {
		return nil, err
	}
	if absolute != string(filepath.Separator) {
		for _, component := range strings.Split(strings.TrimPrefix(absolute, string(filepath.Separator)), string(filepath.Separator)) {
			next, openErr := openDirectory(d, component, false)
			if openErr != nil {
				return nil, openErr
			}
			s.anchors = append(s.anchors, next)
			d = next
		}
	}
	s.dirs["."] = d
	if err := s.recheckDirectories(); err != nil {
		return nil, err
	}
	return s, nil
}

func openDirectory(parent *directory, name string, sameDevice bool) (_ *directory, err error) {
	if err := checkSpelling(parent.root, name); err != nil {
		return nil, err
	}
	before, err := statAt(parent.root, name)
	if err != nil {
		return nil, err
	}
	if !before.IsDir() || before.Mode()&os.ModeSymlink != 0 {
		return nil, fmt.Errorf("%w: %s is not a plain directory", ErrUnsafe, name)
	}
	id, err := identity(before, false)
	if err != nil {
		return nil, err
	}
	if sameDevice && id.Device != parent.id.Device {
		return nil, fmt.Errorf("%w: filesystem boundary at %s", ErrUnsafe, name)
	}
	f, err := openAt(parent.root, name, directoryFlags())
	if err != nil {
		return nil, err
	}
	defer func() {
		if err != nil {
			err = errors.Join(err, f.Close())
		}
	}()
	held, err := f.Stat()
	if err != nil {
		return nil, err
	}
	if !sameIdentity(before, held) {
		return nil, fmt.Errorf("%w: directory %s", ErrChanged, name)
	}
	if parent.afterDirOpen != nil {
		parent.afterDirOpen()
	}
	after, err := statAt(parent.root, name)
	if err != nil {
		return nil, err
	}
	if !sameIdentity(held, after) {
		return nil, fmt.Errorf("%w: directory %s", ErrChanged, name)
	}
	return &directory{root: f, parent: parent.root, name: name, info: held, id: id}, nil
}

func canonicalRelative(name string) bool {
	if !fs.ValidPath(name) || name == "." || strings.Count(name, "/")+1 >= MaxEntries {
		return false
	}
	for _, c := range []byte(name) {
		if c < 0x20 || c > 0x7e || c == '\\' || c == ':' {
			return false
		}
	}
	for _, component := range strings.Split(name, "/") {
		if strings.TrimRight(component, " .") != component {
			return false
		}
	}
	return true
}

func namesAt(root *os.File) (names []string, err error) {
	f, err := openAt(root, ".", directoryFlags())
	if err != nil {
		return nil, err
	}
	defer func() { err = errors.Join(err, f.Close()) }()
	names, err = f.Readdirnames(MaxEntries + 1)
	if err != nil && !errors.Is(err, io.EOF) {
		return nil, err
	}
	if len(names) > MaxEntries {
		return nil, ErrLimit
	}
	sort.Strings(names)
	return names, nil
}

func checkSpelling(root *os.File, name string) error {
	names, err := namesAt(root)
	if err != nil {
		return err
	}
	for _, got := range names {
		if got != name && strings.EqualFold(got, name) {
			return fmt.Errorf("%w: ambiguous spelling for %s", ErrUnsafe, name)
		}
	}
	return nil
}

func (s *Snapshot) available() error {
	if s == nil || s.closed {
		return fmt.Errorf("%w: snapshot is closed", ErrChanged)
	}
	return nil
}

func (s *Snapshot) rememberNames(d *directory) error {
	names, err := namesAt(d.root)
	if err != nil {
		return err
	}
	if d.listed && !equalNames(d.names, names) {
		return ErrChanged
	}
	d.names, d.listed = names, true
	return nil
}

func equalNames(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func (s *Snapshot) budget() error {
	if len(s.dirs)+len(s.files)+len(s.missing) >= MaxEntries {
		return ErrLimit
	}
	return nil
}

// directoryAt returns nil only for an observed missing component whose parent
// is retained and whose absence will be rechecked.
func (s *Snapshot) directoryAt(name string) (*directory, error) {
	if d, ok := s.dirs[name]; ok {
		return d, nil
	}
	if err := s.budget(); err != nil {
		return nil, err
	}
	parent, err := s.directoryAt(path.Dir(name))
	if err != nil || parent == nil {
		return nil, err
	}
	if err := s.rememberNames(parent); err != nil {
		return nil, err
	}
	if err := s.budget(); err != nil {
		return nil, err
	}
	if err := checkSpelling(parent.root, path.Base(name)); err != nil {
		return nil, err
	}
	_, err = statAt(parent.root, path.Base(name))
	if errors.Is(err, fs.ErrNotExist) {
		s.missing[name] = parent
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if _, wasMissing := s.missing[name]; wasMissing {
		return nil, ErrChanged
	}
	d, err := openDirectory(parent, path.Base(name), true)
	if err != nil {
		return nil, err
	}
	s.dirs[name] = d
	return d, nil
}

// ReadFile records a bounded regular file or a proven absence. An empty file
// returns present=true. A failed or unsafe read is never absence.
func (s *Snapshot) ReadFile(name string, limit int64) (body []byte, present bool, err error) {
	if err := s.available(); err != nil {
		return nil, false, err
	}
	if !canonicalRelative(name) {
		return nil, false, fmt.Errorf("%w: noncanonical artifact name", ErrUnsafe)
	}
	if limit < 1 || limit > MaxFileBytes {
		return nil, false, fmt.Errorf("%w: invalid per-file bound", ErrLimit)
	}
	if old, ok := s.files[name]; ok {
		if int64(len(old.body)) > limit {
			return nil, false, ErrLimit
		}
		return bytes.Clone(old.body), old.bind.Kind != "absent", nil
	}
	if err := s.budget(); err != nil {
		return nil, false, err
	}
	parent, err := s.directoryAt(path.Dir(name))
	if err != nil {
		return nil, false, err
	}
	if err := s.budget(); err != nil {
		return nil, false, err
	}
	if parent == nil {
		s.files[name] = file{bind: Binding{Path: name, Kind: "absent"}}
		return nil, false, nil
	}
	if err := s.rememberNames(parent); err != nil {
		return nil, false, err
	}
	readLimit := min(limit, int64(MaxTotalBytes-s.total))
	captured, err := readRegular(parent, path.Base(name), readLimit)
	if err != nil {
		return nil, false, err
	}
	if len(captured.body) > MaxTotalBytes-s.total {
		return nil, false, ErrLimit
	}
	captured.bind.Path = name
	s.files[name] = captured
	s.total += len(captured.body)
	return bytes.Clone(captured.body), captured.bind.Kind != "absent", nil
}

func readRegular(parent *directory, name string, limit int64) (result file, err error) {
	result.parent, result.name = parent, name
	if err := checkSpelling(parent.root, name); err != nil {
		return file{}, err
	}
	before, err := statAt(parent.root, name)
	if errors.Is(err, fs.ErrNotExist) {
		result.bind.Kind = "absent"
		return result, nil
	}
	if err != nil {
		return file{}, err
	}
	id, err := identity(before, true)
	if err != nil {
		return file{}, err
	}
	if id.Device != parent.id.Device {
		return file{}, fmt.Errorf("%w: filesystem boundary at %s", ErrUnsafe, name)
	}
	if before.Size() > limit {
		return file{}, ErrLimit
	}
	if parent.beforeFileOpen != nil {
		parent.beforeFileOpen()
	}
	f, err := openAt(parent.root, name, regularFlags())
	if err != nil {
		return file{}, err
	}
	defer func() { err = errors.Join(err, f.Close()) }()
	if parent.afterFileOpen != nil {
		parent.afterFileOpen()
	}
	held, err := f.Stat()
	if err != nil {
		return file{}, err
	}
	if _, err := identity(held, true); err != nil {
		return file{}, err
	}
	if !sameFileState(before, held) {
		return file{}, fmt.Errorf("%w: %s before read", ErrChanged, name)
	}
	body, err := io.ReadAll(io.LimitReader(f, limit+1))
	if err != nil {
		return file{}, err
	}
	if int64(len(body)) > limit {
		return file{}, ErrLimit
	}
	after, err := f.Stat()
	if err != nil {
		return file{}, err
	}
	entry, err := statAt(parent.root, name)
	if err != nil {
		return file{}, err
	}
	if _, err := identity(entry, true); err != nil {
		return file{}, err
	}
	if !sameFileState(held, after) || !sameFileState(after, entry) || int64(len(body)) != entry.Size() {
		return file{}, fmt.Errorf("%w: %s after read", ErrChanged, name)
	}
	sum := sha256.Sum256(body)
	result.info, result.body = entry, body
	result.bind = Binding{Kind: "regular", Identity: &id, Mode: uint32(entry.Mode().Perm()),
		Length: int64(len(body)), SHA256: hex.EncodeToString(sum[:])}
	return result, nil
}

// ReadDir freezes directory membership, returning a detached sorted list.
func (s *Snapshot) ReadDir(name string) ([]string, bool, error) {
	if err := s.available(); err != nil {
		return nil, false, err
	}
	if name != "." && !canonicalRelative(name) {
		return nil, false, ErrUnsafe
	}
	d, err := s.directoryAt(name)
	if err != nil || d == nil {
		return nil, false, err
	}
	if err := s.rememberNames(d); err != nil {
		return nil, false, err
	}
	return append([]string(nil), d.names...), true, nil
}

// kindChunk bounds each listing read Kind performs.
const kindChunk = 256

// Kind reports a name's own file type (fs.FileMode.Type) from its
// parent's no-follow listing, without opening, reading or following the
// entry, so a FIFO, device or link is classified without side effects.
// present=false means the name is absent from the parent's frozen
// membership. A name listed there but missing from the type listing is
// ErrChanged; a parent beyond MaxEntries is ErrLimit.
func (s *Snapshot) Kind(name string) (fs.FileMode, bool, error) {
	if err := s.available(); err != nil {
		return 0, false, err
	}
	if !canonicalRelative(name) {
		return 0, false, fmt.Errorf("%w: noncanonical artifact name", ErrUnsafe)
	}
	parent, err := s.directoryAt(path.Dir(name))
	if err != nil || parent == nil {
		return 0, false, err
	}
	if err := s.rememberNames(parent); err != nil {
		return 0, false, err
	}
	base := path.Base(name)
	if i := sort.SearchStrings(parent.names, base); i == len(parent.names) || parent.names[i] != base {
		return 0, false, nil
	}
	if parent.beforeKindList != nil {
		parent.beforeKindList()
	}
	kind, err := kindAt(parent.root, base)
	if err != nil {
		return 0, false, err
	}
	return kind, true, nil
}

func kindAt(root *os.File, name string) (_ fs.FileMode, err error) {
	f, err := openAt(root, ".", directoryFlags())
	if err != nil {
		return 0, err
	}
	defer func() { err = errors.Join(err, f.Close()) }()
	for seen := 0; ; {
		infos, err := f.Readdir(kindChunk)
		for _, info := range infos {
			if info.Name() == name {
				return info.Mode().Type(), nil
			}
		}
		if seen += len(infos); seen > MaxEntries {
			return 0, ErrLimit
		}
		if errors.Is(err, io.EOF) {
			return 0, fmt.Errorf("%w: %s vanished from its directory", ErrChanged, name)
		}
		if err != nil {
			return 0, err
		}
	}
}

func sameIdentity(a, b fs.FileInfo) bool {
	return a != nil && b != nil && a.Mode().Type() == b.Mode().Type() && os.SameFile(a, b)
}

func sameFileState(a, b fs.FileInfo) bool {
	return sameIdentity(a, b) && a.Mode() == b.Mode() && a.Size() == b.Size() && a.ModTime().Equal(b.ModTime())
}

func (s *Snapshot) recheckDirectories() error {
	all := append([]*directory(nil), s.anchors...)
	var names []string
	for name := range s.dirs {
		if name != "." {
			names = append(names, name)
		}
	}
	sort.Strings(names)
	for _, name := range names {
		all = append(all, s.dirs[name])
	}
	for _, d := range all {
		held, err := d.root.Stat()
		if err != nil {
			return err
		}
		if !sameIdentity(d.info, held) || d.info.Mode() != held.Mode() {
			return ErrChanged
		}
		if d.parent != nil {
			got, err := statAt(d.parent, d.name)
			if err != nil {
				return err
			}
			if !sameIdentity(d.info, got) || d.info.Mode() != got.Mode() {
				return ErrChanged
			}
			if err := checkSpelling(d.parent, d.name); err != nil {
				return err
			}
		}
		if d.listed {
			if err := s.rememberNames(d); err != nil {
				return err
			}
		}
	}
	names = names[:0]
	for name := range s.missing {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		parent := s.missing[name]
		if err := checkSpelling(parent.root, path.Base(name)); err != nil {
			return err
		}
		if _, err := statAt(parent.root, path.Base(name)); !errors.Is(err, fs.ErrNotExist) {
			if err != nil {
				return err
			}
			return ErrChanged
		}
	}
	return nil
}

// Recheck must succeed before a caller reports a result based on the snapshot.
// It detects observed drift, not transient changes by noncooperating processes.
func (s *Snapshot) Recheck() error {
	if err := s.available(); err != nil {
		return err
	}
	if err := s.recheckDirectories(); err != nil {
		return err
	}
	names := make([]string, 0, len(s.files))
	for name := range s.files {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		old := s.files[name]
		if old.parent == nil {
			continue // The missing ancestor was checked above.
		}
		now, err := readRegular(old.parent, old.name, MaxFileBytes)
		if err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
		if old.bind.Kind != now.bind.Kind || !bytes.Equal(old.body, now.body) ||
			(old.info != nil && !sameFileState(old.info, now.info)) {
			return fmt.Errorf("%w: %s", ErrChanged, name)
		}
	}
	return s.recheckDirectories()
}

// Bindings exposes identities, digests and membership, never file bodies or
// absolute paths. It is usable only after a successful Recheck.
func (s *Snapshot) Bindings() ([]Binding, error) {
	if err := s.Recheck(); err != nil {
		return nil, err
	}
	bindings := make([]Binding, 0, len(s.dirs)+len(s.files)+len(s.missing))
	for name, d := range s.dirs {
		id := d.id
		bindings = append(bindings, Binding{Path: name, Kind: "directory", Identity: &id,
			Mode: uint32(d.info.Mode().Perm()), Listed: d.listed, Names: append([]string(nil), d.names...)})
	}
	for name := range s.missing {
		if _, exists := s.files[name]; !exists {
			bindings = append(bindings, Binding{Path: name, Kind: "absent"})
		}
	}
	for _, f := range s.files {
		b := f.bind
		if b.Identity != nil {
			id := *b.Identity
			b.Identity = &id
		}
		bindings = append(bindings, b)
	}
	sort.Slice(bindings, func(i, j int) bool { return bindings[i].Path < bindings[j].Path })
	return bindings, nil
}

func (s *Snapshot) Close() error {
	if s == nil || s.closed {
		return nil
	}
	s.closed = true
	var errs []error
	names := make([]string, 0, len(s.dirs))
	for name := range s.dirs {
		if name != "." {
			names = append(names, name)
		}
	}
	sort.Sort(sort.Reverse(sort.StringSlice(names)))
	for _, name := range names {
		errs = append(errs, s.dirs[name].root.Close())
	}
	for i := len(s.anchors) - 1; i >= 0; i-- {
		errs = append(errs, s.anchors[i].root.Close())
	}
	return errors.Join(errs...)
}
