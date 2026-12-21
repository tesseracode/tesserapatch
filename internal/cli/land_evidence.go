package cli

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os/exec"
	"strings"

	"github.com/tesseracode/tesserapatch/internal/gitutil"
	"github.com/tesseracode/tesserapatch/internal/store"
	"github.com/tesseracode/tesserapatch/internal/workflow"
)

type landBlob struct {
	path, oid string // empty oid requires absence
}

func expectedLandBlobs(root, statusPath string, status store.FeatureStatus, evidence workflow.LandEvidence) ([]landBlob, error) {
	// Mirror SaveFeatureStatus's writeJSONAtomic, not a later disk read
	// that may already reflect a filter or concurrent edit.
	data, err := json.MarshalIndent(status, "", "  ")
	if err != nil {
		return nil, err
	}
	dir := strings.TrimSuffix(statusPath, "status.json") + "artifacts/"
	var blobs []landBlob
	for _, file := range []struct {
		path string
		body []byte
	}{
		{statusPath, append(data, '\n')},
		{dir + "post-apply.patch", evidence.Patch},
		{dir + "apply-recipe.json", evidence.Recipe},
		{dir + "patch-generations.json", evidence.Manifest},
	} {
		blob := landBlob{path: file.path}
		if file.body != nil {
			cmd := exec.Command("git", "hash-object", "--no-filters", "--stdin")
			cmd.Dir, cmd.Stdin = root, bytes.NewReader(file.body)
			out, err := cmd.Output()
			if err != nil {
				return nil, fmt.Errorf("hash %s: %w", file.path, err)
			}
			blob.oid = strings.TrimSuffix(strings.TrimSuffix(string(out), "\n"), "\r")
			if !gitutil.IsLowercaseHexOfLen(blob.oid, 40) && !gitutil.IsLowercaseHexOfLen(blob.oid, 64) {
				return nil, fmt.Errorf("invalid git hash-object output for %s", file.path)
			}
		}
		blobs = append(blobs, blob)
	}
	return blobs, nil
}

// The empty commit selects the alternate index. Compare NUL-delimited
// literal paths and full IDs, never Git's filtered view of the worktree.
func auditLandBlobs(root string, env []string, commit string, blobs []landBlob) error {
	args := []string{"--no-replace-objects", "--literal-pathspecs"}
	if commit == "" {
		args = append(args, "ls-files", "--stage", "-z", "--")
	} else {
		args = append(args, "ls-tree", "-z", commit, "--")
	}
	want := make(map[string]string)
	for _, b := range blobs {
		args = append(args, b.path)
		if b.oid != "" {
			want[b.path] = b.oid
		}
	}
	out, err := runGitEnvOut(root, env, args...)
	if err != nil {
		return fmt.Errorf("read Git evidence entries: %w: %s", err, out)
	}
	for out != "" {
		record, rest, terminated := strings.Cut(out, "\x00")
		meta, path, split := strings.Cut(record, "\t")
		if !terminated || !split {
			return fmt.Errorf("malformed Git evidence entry")
		}
		oid, ok := want[path]
		suffix := oid + " 0"
		if commit != "" {
			suffix = "blob " + oid
		}
		if !ok || (meta != "100644 "+suffix && meta != "100755 "+suffix) {
			return fmt.Errorf("%w: unexpected Git entry for %q", workflow.ErrLandEvidenceChanged, path)
		}
		delete(want, path)
		out = rest
	}
	for _, b := range blobs {
		if _, missing := want[b.path]; missing {
			return fmt.Errorf("%w: missing Git entry for %q", workflow.ErrLandEvidenceChanged, b.path)
		}
	}
	return nil
}

func auditLandCommit(root, preHead, slug string, blobs []landBlob) (string, error) {
	head, err := gitutil.HeadCommit(root)
	if err != nil {
		return "", fmt.Errorf("read HEAD: %w", err)
	}
	if !landCommitBindsSlug(root, head, preHead, slug) {
		return head, fmt.Errorf("cannot identify HEAD %s as the landing commit", head)
	}
	return head, auditLandBlobs(root, nil, head, blobs)
}
