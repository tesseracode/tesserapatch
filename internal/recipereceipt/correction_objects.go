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
	ancestry map[[2]string]bool
	changed  bool
}

// ObserveCorrectionObjects starts recording on this invocation's private Repo,
// including commits read by the shared base/upper checks.
func (r *Repo) ObserveCorrectionObjects() *CorrectionObjects {
	r.correctionRead = &CorrectionObjects{repo: r, headers: make(map[string]string), ancestry: make(map[[2]string]bool)}
	return r.correctionRead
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

// Recheck compares the exact unpeeled type/size or missing response for
// every observed OID, without importing object bodies a second time.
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
