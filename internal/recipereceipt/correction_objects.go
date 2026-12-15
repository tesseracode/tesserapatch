package recipereceipt

import (
	"io/fs"
	"sort"
	"strings"
)

// CorrectionObjects binds local object and reachability observations for
// one binding-only reader. No assessment or publisher enables it.
type CorrectionObjects struct {
	repo     *Repo
	headers  map[string]string
	readable map[string]bool
	ancestry map[[2]string]bool
	changed  bool
}

// ObserveCorrectionObjects starts recording on this invocation's private Repo,
// including commits read by the shared base/upper checks.
func (r *Repo) ObserveCorrectionObjects() *CorrectionObjects {
	r.correctionRead = &CorrectionObjects{
		repo: r, headers: make(map[string]string), readable: make(map[string]bool),
		ancestry: make(map[[2]string]bool),
	}
	return r.correctionRead
}

// Reserve the first body and its single recheck together. Repeated reads
// pay for their own bytes, but share the same recheck for this OID.
func (s *CorrectionObjects) readBody(code Code, oid, want string, b *Budget) ([]byte, error) {
	before, seen := s.readable[oid]
	reserved := false
	data, err := s.repo.readObjectBatch(code, oid, want, func(size int64) error {
		if !seen {
			size *= 2
		}
		if err := b.Charge(size); err != nil {
			return err
		}
		reserved = true
		return nil
	})
	if reserved {
		if seen && before != (err == nil) {
			s.changed = true
		}
		s.readable[oid] = err == nil
	}
	return data, err
}

func (s *CorrectionObjects) observe(oid, header string) error {
	if prev, ok := s.headers[oid]; ok {
		if prev != header {
			s.changed = true
		}
		return nil
	}
	if len(s.headers) >= MaxOperations {
		return refuse(CodeLimitExceeded, "too many correction objects")
	}
	s.headers[oid] = header
	return nil
}

// CheckTree verifies the root and follows only the selected generation's
// literal touched paths. Additions/deletions can be absent on one side;
// symlinks are blobs, never followed, and gitlinks name another repository.
func (s *CorrectionObjects) CheckTree(root string, paths []string, budget *Budget) error {
	if !isLowerHex(root, s.repo.oidLen) {
		return refuse(CodeHistoryUnavailable, "invalid tree ID %q", root)
	}
	if len(paths) > MaxOperations {
		return refuse(CodeLimitExceeded, "too many touched paths")
	}
	trees := make(map[string]map[string]treeEntry)
	tree := func(oid string) (map[string]treeEntry, error) {
		if entries, ok := trees[oid]; ok {
			return entries, nil
		}
		data, err := s.repo.readObject(CodeHistoryUnavailable, oid, "tree", budget)
		if err != nil {
			return nil, err
		}
		list, err := s.repo.parseTree(oid, data)
		if err != nil {
			return nil, err
		}
		entries := make(map[string]treeEntry, len(list))
		for _, e := range list {
			entries[e.name] = e
		}
		trees[oid] = entries
		return entries, nil
	}
	top, err := tree(root)
	if err != nil {
		return err
	}
	blobs := make(map[string]bool)
	for _, path := range paths {
		if len(path) > MaxCorrectionStringBytes {
			return refuse(CodeLimitExceeded, "touched path exceeds %d bytes", MaxCorrectionStringBytes)
		}
		if path == "." || !fs.ValidPath(path) {
			return refuse(CodeBindingMalformed, "invalid touched path %q", path)
		}
		entries := top
		for part := range strings.SplitSeq(path, "/") {
			e, present := entries[part]
			if !present || e.mode == rawModeGitlink {
				break
			}
			if e.mode == rawModeTree {
				entries, err = tree(e.oid)
				if err != nil {
					return err
				}
				continue
			}
			if !blobs[e.oid] {
				if _, err := s.repo.readObject(CodeHistoryUnavailable, e.oid, "blob", budget); err != nil {
					return err
				}
				blobs[e.oid] = true
			}
			break
		}
	}
	return nil
}

// Recheck compares all headers, including negative answers. A truncated
// object can retain its header, so also repeat each admitted body read.
func (s *CorrectionObjects) Recheck() error {
	if s.changed {
		return refuse(CodeHistoryUnavailable, "object changed between reads")
	}
	if len(s.headers) != 0 {
		oids := make([]string, 0, len(s.headers))
		for oid := range s.headers {
			oids = append(oids, oid)
		}
		sort.Strings(oids)
		input := []byte(strings.Join(oids, "\n") + "\n")
		res, err := s.repo.run(CodeHistoryUnavailable, input, MaxOperations*128, "cat-file", "--batch-check")
		if err != nil {
			return err
		}
		if res.exit != 0 {
			return s.repo.historyFailure("cat-file", res)
		}
		out := string(res.out)
		for _, oid := range oids {
			line, rest, ok := strings.Cut(out, "\n")
			if !ok || line != s.headers[oid] {
				return refuse(CodeHistoryUnavailable, "local object %s changed", oid)
			}
			out = rest
		}
		if out != "" {
			return refuse(CodeHistoryUnavailable, "unexpected object recheck output")
		}
		for _, oid := range oids {
			before, admitted := s.readable[oid]
			if !admitted {
				continue
			}
			typ, size, _, err := parseObjectHeader(CodeHistoryUnavailable, oid, s.headers[oid])
			if err != nil {
				return err
			}
			_, err = s.repo.readObjectBatch(CodeHistoryUnavailable, oid, typ, func(n int64) error {
				if n != size {
					return refuse(CodeHistoryUnavailable, "object %s changed size during recheck", oid)
				}
				return nil
			})
			if s.changed || before != (err == nil) {
				return refuse(CodeHistoryUnavailable, "local object %s changed during body recheck", oid)
			}
		}
	}
	for pair, before := range s.ancestry {
		now, err := s.repo.isAncestor(pair[0], pair[1])
		if err != nil {
			return err
		}
		if before != now {
			return refuse(CodeHistoryUnavailable, "ancestry changed for %s and %s", pair[0], pair[1])
		}
	}
	return nil
}
