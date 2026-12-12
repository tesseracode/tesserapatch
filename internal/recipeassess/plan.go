package recipeassess

import (
	"path/filepath"
	"sort"
	"strings"
	"unicode/utf8"

	"github.com/tesseracode/tesserapatch/internal/recipeinventory"
	"github.com/tesseracode/tesserapatch/internal/recipereceipt"
)

// maxPlanRoles is A7.4's inventory-role bound.
const maxPlanRoles = 4096

const planVersion = "tpatch.recipe-plan/v1"

// testHookPlanRoles observes the bound role count before the cap check
// (tests only).
var testHookPlanRoles func(n int)

// planRow is one bound role: workspace-relative or Git-directory-relative
// path, never a machine path, plus its native identity, mode, bytes
// identity and directory membership as captured.
type planRow struct {
	role, slug, path string
	value            recipereceipt.Value
}

// classify names the role of a workspace binding.
func (a *assessment) classify(path string) (role, slug string) {
	own := relFeatures + "/" + a.slug
	switch path {
	case ".":
		return "workspace-root", ""
	case ".tpatch":
		return "workspace", ""
	case relConfig:
		return "config", ""
	case relIndex:
		return "index", ""
	case relFeatures:
		return "feature-set", ""
	case own:
		return "namespace", a.slug
	}
	if strings.HasPrefix(path, ".tpatch/local/") || strings.HasPrefix(path, ".tpatch/reconcile-candidates/") ||
		path == ".tpatch/local" || path == ".tpatch/reconcile-candidates" {
		return "pending-lane", ""
	}
	if rest, ok := strings.CutPrefix(path, own+"/"); ok {
		switch rest {
		case relStatus:
			return "status", a.slug
		case relRecipe:
			return "recipe", a.slug
		case relProvenance:
			return "provenance", a.slug
		case relManifest:
			return "manifest", a.slug
		case relPatch:
			return "patch", a.slug
		case relStale:
			return "stale-marker", a.slug
		case relUnapply:
			return "unapply", a.slug
		case a.eventRel:
			return "event", a.slug
		case a.summaryRel:
			return "summary", a.slug
		case slotRel(slotKinds[0]):
			return "manual-slot", a.slug
		case slotRel(slotKinds[1]):
			return "legacy-slot", a.slug
		}
		return "parent", a.slug
	}
	if rest, ok := strings.CutPrefix(path, relFeatures+"/"); ok {
		name, _, _ := strings.Cut(rest, "/")
		return "index-input", name
	}
	return "parent", ""
}

func bindingValue(role, slug string, b recipeinventory.Binding) recipereceipt.Value {
	members := []recipereceipt.Member{
		recipereceipt.M("role", recipereceipt.Str(role)),
		recipereceipt.M("path", recipereceipt.Str(b.Path)),
		recipereceipt.M("kind", recipereceipt.Str(b.Kind)),
	}
	if slug != "" {
		members = append(members, recipereceipt.M("slug", recipereceipt.Str(slug)))
	}
	if b.Identity != nil {
		members = append(members,
			recipereceipt.M("device", recipereceipt.Uint(b.Identity.Device)),
			recipereceipt.M("inode", recipereceipt.Uint(b.Identity.Inode)),
			recipereceipt.M("mode", recipereceipt.Uint(uint64(b.Mode))))
	}
	if b.Kind == "regular" {
		members = append(members,
			recipereceipt.M("length", recipereceipt.Uint(uint64(b.Length))),
			recipereceipt.M("sha256", recipereceipt.Str(b.SHA256)))
	}
	if b.Kind == "directory" {
		members = append(members, recipereceipt.M("listed", recipereceipt.BoolValue(b.Listed)))
		if b.Listed {
			names := make([]recipereceipt.Value, 0, len(b.Names))
			for _, n := range b.Names {
				names = append(names, recipereceipt.Str(n))
			}
			members = append(members, recipereceipt.M("names", recipereceipt.Arr(names...)))
		}
	}
	return recipereceipt.Obj(members...)
}

func committedValue(row committedRow) recipereceipt.Value {
	kinds := map[recipereceipt.EntryKind]string{
		recipereceipt.EntryAbsent: "absent",
		recipereceipt.EntryBlob:   "blob",
		recipereceipt.EntryTree:   "tree",
	}
	members := []recipereceipt.Member{
		recipereceipt.M("role", recipereceipt.Str(row.role)),
		recipereceipt.M("path", recipereceipt.Str(row.path)),
		recipereceipt.M("kind", recipereceipt.Str(kinds[row.entry.Kind])),
	}
	if row.slug != "" {
		members = append(members, recipereceipt.M("slug", recipereceipt.Str(row.slug)))
	}
	if row.entry.Kind != recipereceipt.EntryAbsent {
		members = append(members,
			recipereceipt.M("mode", recipereceipt.Str(row.entry.Mode)),
			recipereceipt.M("oid", recipereceipt.Str(row.entry.OID)))
	}
	return recipereceipt.Obj(members...)
}

func identityPlanValue(id recipereceipt.Identity) recipereceipt.Value {
	if !id.Present {
		return recipereceipt.Obj(recipereceipt.M("present", recipereceipt.BoolValue(false)))
	}
	return recipereceipt.Obj(
		recipereceipt.M("present", recipereceipt.BoolValue(true)),
		recipereceipt.M("sha256", recipereceipt.Str(id.SHA256)),
		recipereceipt.M("length", recipereceipt.Uint(id.Length)),
		recipereceipt.M("mode", recipereceipt.Uint(uint64(id.Mode))))
}

func sortRows(rows []planRow) []recipereceipt.Value {
	sort.Slice(rows, func(i, j int) bool {
		if rows[i].role != rows[j].role {
			return rows[i].role < rows[j].role
		}
		if rows[i].slug != rows[j].slug {
			return rows[i].slug < rows[j].slug
		}
		return rows[i].path < rows[j].path
	})
	out := make([]recipereceipt.Value, 0, len(rows))
	for _, r := range rows {
		out = append(out, r.value)
	}
	return out
}

// validNames reports whether every bound path and name can be encoded
// canonically; a name that is not UTF-8 cannot be bound into the plan.
func validNames(bindings []recipeinventory.Binding) bool {
	for _, b := range bindings {
		if !utf8.ValidString(b.Path) {
			return false
		}
		for _, n := range b.Names {
			if !utf8.ValidString(n) {
				return false
			}
		}
	}
	return true
}

// buildPlan binds the decision to every read role (presence, bytes,
// native identity and membership), the Git directory identities and
// history-control memberships, the literal committed lookups, the old
// bindings, the prerequisite evidence and the ordered proof, then
// derives the plan ID. Unordered rows sort by role, slug and path;
// operations keep their order. There is no clock and no machine path.
func (a *assessment) buildPlan() error {
	ws, err := a.c.ws.Bindings()
	if err != nil {
		return fsRefusal("workspace recheck", err)
	}
	private, err := a.c.gitPrivate.Bindings()
	if err != nil {
		return fsRefusal("git directory recheck", err)
	}
	common := private
	if a.c.gitCommon != a.c.gitPrivate {
		if common, err = a.c.gitCommon.Bindings(); err != nil {
			return fsRefusal("git directory recheck", err)
		}
	}
	if !validNames(ws) || !validNames(common) {
		return newRefusal(recipereceipt.CodeProofUnsupported, recipereceipt.ExitPolicy, "a bound entry name is not valid UTF-8 and cannot be bound into the plan")
	}

	var wsRows, gitRows, committedRows []planRow
	for _, b := range ws {
		role, slug := a.classify(b.Path)
		wsRows = append(wsRows, planRow{role, slug, b.Path, bindingValue(role, slug, b)})
	}
	for _, level := range a.c.levels {
		bindings, err := level.snapshot.Bindings()
		if err != nil {
			return fsRefusal("workspace discovery recheck", err)
		}
		rel, err := filepath.Rel(a.c.root, level.root)
		if err != nil {
			return fsRefusal("workspace discovery path", err)
		}
		for i := range bindings {
			bindings[i].Path = filepath.ToSlash(filepath.Join(rel, bindings[i].Path))
		}
		if !validNames(bindings) {
			return newRefusal(recipereceipt.CodeProofUnsupported, recipereceipt.ExitPolicy, "a bound discovery name is not valid UTF-8 and cannot be bound into the plan")
		}
		for _, b := range bindings {
			const role = "workspace-discovery"
			wsRows = append(wsRows, planRow{role, "", b.Path, bindingValue(role, "", b)})
		}
	}
	for _, b := range private {
		if b.Path == "." {
			gitRows = append(gitRows, planRow{"git-private", "", ".", bindingValue("git-private", "", b)})
		}
	}
	for _, b := range common {
		role := "git-control"
		if b.Path == "." {
			role = "git-common"
		}
		gitRows = append(gitRows, planRow{role, "", b.Path, bindingValue(role, "", b)})
	}
	for _, row := range a.c.rows {
		committedRows = append(committedRows, planRow{row.role, row.slug, row.path, committedValue(row)})
	}
	n := len(wsRows) + len(gitRows) + len(committedRows)
	if testHookPlanRoles != nil {
		testHookPlanRoles(n)
	}
	if n > maxPlanRoles {
		return newRefusal(recipereceipt.CodeLimitExceeded, recipereceipt.ExitPolicy, "the plan binds %d roles, cap %d", n, maxPlanRoles)
	}

	proj := a.vrec.Projection()
	pre := make([]recipereceipt.Value, 0, len(proj.Rows))
	for _, d := range proj.Rows {
		pre = append(pre, recipereceipt.Arr(recipereceipt.Str(d.Slug), recipereceipt.Str(d.Kind)))
	}
	proof := make([]recipereceipt.Value, 0, len(a.proof.Gates))
	for _, row := range a.proofRows() {
		members := []recipereceipt.Member{
			recipereceipt.M("op", recipereceipt.Uint(uint64(row.Op))),
			recipereceipt.M("type", recipereceipt.Str(row.Type)),
			recipereceipt.M("path", recipereceipt.Str(row.Path)),
			recipereceipt.M("gate", recipereceipt.Str(row.Gate)),
		}
		if row.Gate == recipereceipt.GateSHA256Match {
			members = append(members,
				recipereceipt.M("sha256", recipereceipt.Str(row.SHA256)),
				recipereceipt.M("blob", recipereceipt.Str(row.Blob)),
				recipereceipt.M("git_mode", recipereceipt.Str(row.GitMode)))
		}
		proof = append(proof, recipereceipt.Obj(members...))
	}
	roles := make([]recipereceipt.Value, 0, 5)
	for _, r := range a.finalWriteRoles() {
		roles = append(roles, recipereceipt.Str(r))
	}

	plan := recipereceipt.Obj(
		recipereceipt.M("plan", recipereceipt.Str(planVersion)),
		recipereceipt.M("action", recipereceipt.Str(string(a.action))),
		recipereceipt.M("feature", recipereceipt.Str(a.slug)),
		recipereceipt.M("origin", recipereceipt.Str(a.action.Origin())),
		recipereceipt.M("result", recipereceipt.Str(a.result)),
		recipereceipt.M("receipt_id", recipereceipt.Str(a.receiptID)),
		recipereceipt.M("base_source", recipereceipt.Str(a.baseSource)),
		recipereceipt.M("base_commit", recipereceipt.Str(a.base)),
		recipereceipt.M("head_commit", recipereceipt.Str(a.c.head)),
		recipereceipt.M("object_format", recipereceipt.Str(a.c.repo.ObjectFormat())),
		recipereceipt.M("recipe", identityPlanValue(a.recipeIdentity)),
		recipereceipt.M("prior_binding", recipereceipt.Obj(
			recipereceipt.M("prior_provenance", identityPlanValue(a.receipt.PriorProvenance)),
			recipereceipt.M("prerequisites", recipereceipt.Str(a.receipt.Prerequisites)))),
		recipereceipt.M("prerequisite_evidence", recipereceipt.Obj(
			recipereceipt.M("effective_dag", recipereceipt.BoolValue(proj.EffectiveDAG)),
			recipereceipt.M("rows", recipereceipt.Arr(pre...)))),
		recipereceipt.M("proof", recipereceipt.Arr(proof...)),
		recipereceipt.M("final_write_roles", recipereceipt.Arr(roles...)),
		recipereceipt.M("workspace", recipereceipt.Arr(sortRows(wsRows)...)),
		recipereceipt.M("git", recipereceipt.Arr(sortRows(gitRows)...)),
		recipereceipt.M("committed", recipereceipt.Arr(sortRows(committedRows)...)),
	)
	token, err := recipereceipt.NewPlanToken(plan, a.receiptID)
	if err != nil {
		return err
	}
	a.planID = token.String()
	return nil
}
