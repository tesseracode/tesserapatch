package recipereceipt

import (
	"bytes"
	"regexp"
	"slices"
	"strings"
)

// CorrectionAttribution checks one reachable TrailerCommits hint without
// changing the native record shared by other proofs.
func (r *Repo) CorrectionAttribution(head string, hint TrailerCommit, budget *Budget) (LandingTrailers, bool, error) {
	if !isLowerHex(hint.OID, r.oidLen) || !isLowerHex(head, r.oidLen) {
		return LandingTrailers{}, false, refuse(CodeHistoryUnavailable, "invalid correction commit ID")
	}
	reachable, err := r.IsAncestor(hint.OID, head)
	if err != nil {
		return LandingTrailers{}, false, err
	}
	if !reachable {
		return LandingTrailers{}, false, refuse(CodeHistoryUnavailable, "commit %s not reachable from %s", hint.OID, head)
	}
	data, err := r.readObject(CodeHistoryUnavailable, hint.OID, "commit", budget)
	if err != nil {
		return LandingTrailers{}, false, err
	}
	header, body, ok := bytes.Cut(data, []byte("\n\n"))
	if !ok || bytes.ContainsAny(header, "\x00\r") || !matchingCommitHeader(string(header), hint.Parents, r.oidLen) {
		return LandingTrailers{}, false, refuse(CodeHistoryUnavailable, "missing or inconsistent commit headers for %s", hint.OID)
	}
	t, valid := parseAttribution(string(body), r.oidLen)
	return t, valid, nil
}

func matchingCommitHeader(header string, parents []string, width int) bool {
	first, rest, _ := strings.Cut(header, "\n")
	tree, ok := strings.CutPrefix(first, "tree ")
	if !ok || !isLowerHex(tree, width) {
		return false
	}
	var got []string
	for i, line := range strings.Split(rest, "\n") {
		if p, ok := strings.CutPrefix(line, "parent "); ok {
			if i != len(got) || !isLowerHex(p, width) {
				return false
			}
			got = append(got, p)
		}
	}
	return slices.Equal(got, parents)
}

const domainLabel = `[a-zA-Z0-9](?:[a-zA-Z0-9-]*[a-zA-Z0-9])?`

var attributionLine = regexp.MustCompile(`^Co-authored-by: ([ -~]+) <[a-zA-Z0-9._+-]+@` + domainLabel + `(?:\.` + domainLabel + `)*>$`)

func parseAttribution(message string, width int) (LandingTrailers, bool) {
	message = strings.TrimSuffix(strings.ReplaceAll(message, "\r\n", "\n"), "\n")
	if strings.ContainsAny(message, "\x00\r\x1e\x1f") {
		return LandingTrailers{}, false
	}
	last := strings.LastIndex(message, "\n\n")
	if last < 0 {
		return LandingTrailers{}, false
	}
	match := attributionLine.FindStringSubmatch(message[last+2:])
	if match == nil || strings.ContainsAny(match[1], "<>") || strings.Trim(match[1], " ") != match[1] {
		return LandingTrailers{}, false
	}
	start := strings.LastIndex(message[:last], "\n\n")
	if start <= 0 {
		return LandingTrailers{}, false
	}
	before := message[:start]
	folded := strings.ToLower(before)
	if strings.Contains(folded, "tpatch-") || strings.Contains(folded, "co-authored-by") {
		return LandingTrailers{}, false
	}
	for paragraph := range strings.SplitSeq(before, "\n\n") {
		for line := range strings.SplitSeq(paragraph, "\n") {
			if strings.Trim(line, " \t") == "" {
				return LandingTrailers{}, false
			}
		}
	}
	lines := strings.SplitN(message[start+2:last], "\n", 5)
	if len(lines) != 4 {
		return LandingTrailers{}, false
	}
	for i, key := range []string{trailerFeature, trailerPatchSHA, trailerRecipeSHA, trailerBaseCommit} {
		value, ok := strings.CutPrefix(lines[i], key+": ")
		if !ok {
			return LandingTrailers{}, false
		}
		lines[i] = value
	}
	if _, err := CanonicalSlug(lines[0]); err != nil || !isLowerHex(lines[1], 64) || !isLowerHex(lines[2], 64) || !isLowerHex(lines[3], width) {
		return LandingTrailers{}, false
	}
	return LandingTrailers{Feature: lines[:1], PatchSHA256: lines[1:2], RecipeSHA256: lines[2:3], BaseCommit: lines[3:]}, true
}
