package receiptpub

import (
	"errors"
	"io/fs"
	"os"
	"strings"
)

type directoryPin struct {
	parent *os.Root
	held   *os.Root
	info   fs.FileInfo
	name   string
	rel    string
}

func closeDirectoryPins(pins []directoryPin) {
	for i := len(pins) - 1; i >= 0; i-- {
		_ = pins[i].held.Close()
	}
}

// Pin every existing ancestor, not merely the leaf: replacing a parent
// while moving the same leaf into it changes reachability durability.
func pinDirectories(root *os.Root, paths slotPaths) ([]directoryPin, error) {
	var pins []directoryPin
	for _, comps := range [][]string{paths.laneComps, paths.finalDir} {
		parent := root
		all := append([]string{".tpatch"}, comps...)
		for i, name := range all {
			rel := strings.Join(all[:i+1], "/")
			held, info, err := descend(parent, name, rel)
			if errors.Is(err, fs.ErrNotExist) {
				break
			}
			if err != nil {
				closeDirectoryPins(pins)
				return nil, err
			}
			pins = append(pins, directoryPin{parent: parent, held: held, info: info, name: name, rel: rel})
			parent = held
		}
	}
	return pins, nil
}

func drift(err error) error {
	if err == nil {
		return nil
	}
	if c, ok := conflictErr(err); ok {
		return c
	}
	if CodeOf(err) != "" {
		return err
	}
	return &Error{Code: CodeConflict, Reason: ReasonUnstable, Detail: "the checked publication changed", Err: err}
}

func (t *txn) checkDirs() error {
	for _, pins := range [][]directoryPin{t.s.pins, t.pins} {
		for _, pin := range pins {
			if t.laneRemoved && pin.rel == t.paths.LaneRel {
				continue
			}
			info, err := pin.parent.Lstat(pin.name)
			if err != nil || !info.IsDir() || !sameFile(info, pin.info) {
				return &pathError{ReasonDirectoryReplaced, pin.rel}
			}
			if err := exactName(pin.parent, pin.name, pin.rel); err != nil {
				return err
			}
		}
	}
	info, err := t.root.Lstat(".tpatch")
	if err != nil || info.Mode()&fs.ModeSymlink != 0 || !sameFile(info, t.s.tinfo) {
		return &pathError{ReasonDirectoryReplaced, ".tpatch"}
	}
	for _, c := range []struct {
		comps []string
		held  fs.FileInfo
		skip  bool
	}{
		{t.paths.laneComps, t.laneInfo, t.laneRemoved},
		{t.paths.finalDir, t.finalInfo, false},
	} {
		if c.skip {
			continue
		}
		r, info, n, err := walk(t.root, nil, append([]string{".tpatch"}, c.comps...), "")
		if r != nil && r != t.root {
			_ = r.Close()
		}
		if err != nil || n != len(c.comps)+1 || !sameFile(info, c.held) {
			return &pathError{ReasonDirectoryReplaced, "publication directory chain"}
		}
	}
	if t.laneRemoved {
		_, err := t.root.Lstat(t.paths.LaneRel)
		if !errors.Is(err, fs.ErrNotExist) {
			return &pathError{ReasonDirectoryReplaced, t.paths.LaneRel}
		}
	}
	return nil
}

func (t *txn) stageLinks() uint64 {
	if t.finalSnap != nil && t.stageSnap != nil && t.finalSnap.id.dir() == t.stageSnap.id.dir() {
		return 2
	}
	return 1
}

func (t *txn) finalLinks() uint64 {
	if t.hasStage {
		return t.stageLinks()
	}
	return 1
}

func (t *txn) journalLinks() uint64 {
	if t.hasTemp && t.journalSnap != nil && t.tempSnap.id.dir() == t.journalSnap.id.dir() {
		return 2
	}
	return 1
}

// check binds pinned bytes/modes to live names throughout callbacks and
// recovery. No new observation replaces the previously checked image.
func (t *txn) check() error {
	if err := t.checkDirs(); err != nil {
		return drift(err)
	}
	for _, c := range []struct {
		snap    *fileSnap
		dir     *os.Root
		present bool
		links   uint64
	}{
		{t.stageSnap, t.lane, t.hasStage, t.stageLinks()},
		{t.tempSnap, t.lane, t.hasTemp, t.journalLinks()},
		{t.journalSnap, t.lane, t.journalSnap != nil, t.journalLinks()},
		{t.finalSnap, t.finalDir, t.finalSnap != nil, t.finalLinks()},
	} {
		if c.present {
			if err := c.snap.check(c.dir, c.snap.name, c.links); err != nil {
				return drift(err)
			}
		}
	}
	if !t.laneRemoved {
		names, err := listDir(t.lane, 3)
		if err != nil {
			return drift(err)
		}
		expected := map[string]bool{}
		if t.hasStage {
			expected[t.stageName] = true
		}
		if t.hasTemp {
			expected[tempName] = true
		}
		if t.journalSnap != nil {
			expected[journalName] = true
		}
		if len(names) != len(expected) {
			return drift(&pathError{ReasonForeignEntry, t.paths.LaneRel})
		}
		for _, name := range names {
			if !expected[name] {
				return drift(&pathError{ReasonForeignEntry, t.paths.LaneRel + "/" + name})
			}
		}
	}
	return nil
}

func (t *txn) after(point string) error {
	if err := boundary(point); err != nil {
		return err
	}
	return t.check()
}

// Existing entries do not establish their creation durability. Re-sync
// every reachable child/parent, including .tpatch's workspace parent.
func (t *txn) syncReachability() error {
	if err := t.check(); err != nil {
		return err
	}
	pins := t.pins
	if len(pins) == 0 {
		pins = t.s.pins
	}
	for _, pin := range pins {
		if err := syncDir(pin.held, syncNewDir); err != nil {
			return err
		}
		if err := syncDir(pin.parent, syncNewDirParent); err != nil {
			return err
		}
	}
	return t.check()
}

func (t *txn) restorePrepared() error {
	if err := t.syncReachability(); err != nil {
		return err
	}
	if err := syncFile(t.stageSnap.file, syncStage); err != nil {
		return err
	}
	if err := syncFile(t.journalSnap.file, syncPreparedTemp); err != nil {
		return err
	}
	if err := syncDir(t.lane, syncPreparedDir); err != nil {
		return err
	}
	return t.check()
}
