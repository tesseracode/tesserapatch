package recipereceipt

import (
	"fmt"
	"strings"
)

func (c *CommittedReader) PinnedRecipe(path string) ([]byte, error) {
	e, err := c.Lookup(path, 0, false)
	if err != nil {
		return nil, err
	}
	if e.Kind != EntryBlob {
		return nil, fmt.Errorf("%s: expected committed recipe blob", path)
	}
	return c.repo.readObjectLimited(CodeHistoryUnavailable, e.OID, "blob", MaxPinnedRecipeBytes, c.budget.Charge)
}

// PinnedSlot compares canonical, freshly reproved bytes. The Git transaction
// checks HEAD and creates the immutable named slot together, never updates it.
func (r *Repo) PinnedSlot(pin, slug string, image []byte, publish bool) (bool, error) {
	if !isLowerHex(pin, r.oidLen) || len(image) == 0 || len(image) > MaxReceiptFileBytes {
		return false, fmt.Errorf("invalid pinned receipt")
	}
	if _, err := CanonicalSlug(slug); err != nil {
		return false, err
	}
	ref := "refs/tpatch/pinned-bindings/" + pin + "/" + slug
	hash, err := r.run(CodeHistoryUnavailable, image, 128, "hash-object", "--stdin")
	if err != nil || hash.exit != 0 {
		return false, fmt.Errorf("hash-object: %v %s", err, hash.stderr)
	}
	oid := strings.TrimSpace(string(hash.out))
	if !isLowerHex(oid, r.oidLen) {
		return false, fmt.Errorf("invalid receipt blob ID")
	}
	res, err := r.run(CodeHistoryUnavailable, nil, 256, "show-ref", "--verify", "--quiet", ref)
	if err != nil {
		return false, err
	}
	if res.exit == 0 {
		body, err := r.run(CodeHistoryUnavailable, nil, MaxReceiptFileBytes, "cat-file", "blob", ref)
		if err != nil || body.exit != 0 || string(body.out) != string(image) {
			return false, fmt.Errorf("conflicting pinned receipt at %s", ref)
		}
		return true, nil
	}
	if res.exit != 1 {
		return false, fmt.Errorf("cannot inspect %s: %s", ref, res.stderr)
	}
	if !publish {
		return false, nil
	}
	written, err := r.run(CodeHistoryUnavailable, image, 128, "-c", "core.fsync=loose-object,reference", "hash-object", "-w", "--stdin")
	if err != nil || written.exit != 0 || string(written.out) != string(hash.out) {
		return false, fmt.Errorf("cannot store receipt blob: %v %s", err, written.stderr)
	}
	tx := fmt.Sprintf("verify HEAD %s\ncreate %s %s\n", pin, ref, oid)
	res, err = r.run(CodeHistoryUnavailable, []byte(tx), 4096, "-c", "core.hooksPath=/dev/null", "-c", "core.fsync=loose-object,reference", "update-ref", "--no-deref", "--stdin")
	if err != nil || res.exit != 0 {
		return false, fmt.Errorf("receipt transaction refused: %v %s", err, res.stderr)
	}
	return true, nil
}
