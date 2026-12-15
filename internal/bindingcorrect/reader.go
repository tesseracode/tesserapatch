package bindingcorrect

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"reflect"
	"sort"
	"strconv"
	"strings"
	"syscall"

	"github.com/tesseracode/tesserapatch/internal/receiptpub"
	"github.com/tesseracode/tesserapatch/internal/recipereceipt"
	"github.com/tesseracode/tesserapatch/internal/store"
)

// ReadOptions is one binding-only correction read (ADR-024 A5, C3).
// Features lists the slugs the caller displays; only those with a
// nonempty correction slot directory are read. Dependents also
// recomputes each read feature's dependents inventory (diagnostic only).
type ReadOptions struct {
	Path       string
	Features   []string
	Dependents bool
}

// testHookReaderBeforeRecheck runs after every projection and before
// the read's final drift recheck (tests only).
var testHookReaderBeforeRecheck func()

// testHookReaderBudget observes the read's single budget right after
// discovery (tests only).
var testHookReaderBudget func(*recipereceipt.Budget)

// ReadCorrections is the binding-only reader behind the status, doctor
// and dependency displays. It writes nothing, takes no lock, creates no
// scratch and runs no landing proof: it recomputes strict decode,
// canonical identity, the subject, raw bindings and modes, the source
// field, object availability and ancestry and the subject's own
// outgoing edges, transitively for cited parent correction receipts.
// Success is ReadProofNotRechecked, never valid. A stable missing or
// empty slot directory costs only a bounded probe and its recheck.
func ReadCorrections(opts ReadOptions) Readout {
	var candidates []string
	var negatives []negativeSlot
	seen := map[string]bool{}
	for _, slug := range opts.Features {
		if seen[slug] || !canonical(slug) {
			continue
		}
		seen[slug] = true
		if empty, candidate := probeSlotDir(opts.Path, slug); candidate {
			candidates = append(candidates, slug)
		} else {
			negatives = append(negatives, negativeSlot{slug, empty})
		}
	}
	sort.Strings(candidates)
	r := reader{opts: opts}
	out, err := r.readCandidates(candidates)
	if r.c != nil {
		defer r.c.close()
	}
	if testHookReaderBeforeRecheck != nil {
		testHookReaderBeforeRecheck()
	}
	if r.c != nil {
		if drift := r.recheck(); drift != nil {
			err = drift
		}
	}
	// Recheck even an entirely negative scan, without opening Git or
	// retaining workspace handles for every uncorrected feature.
	for _, n := range negatives {
		if !n.unchanged(opts.Path) {
			candidates = append(candidates, n.slug)
			if r.drift == nil {
				r.drift = newRefusal(CodeStalePlan, recipereceipt.ExitPolicy, "correction slot directory for %s changed during the read", n.slug)
			}
		}
	}
	if r.drift != nil {
		sort.Strings(candidates)
		return failedReadout(candidates, r.drift)
	}
	if err != nil {
		return failedReadout(candidates, err)
	}
	return out
}

func (r *reader) readCandidates(candidates []string) (Readout, error) {
	if len(candidates) == 0 {
		return Readout{}, nil
	}
	if !hostSupported {
		return Readout{}, newRefusal(recipereceipt.CodeWorkspaceUnsafe, recipereceipt.ExitPolicy,
			"this host's native snapshot (recipeinventory) is not qualified, so correction reads are limited to Linux and macOS (OL-D114)")
	}
	c, err := discover(r.opts.Path)
	if err != nil {
		return Readout{}, err
	}
	r.c = c
	// Ordinary dispatch admitted a clean workspace. Bind that same scope,
	// including empty lanes and absent directories, without opening journals.
	pending, err := recipereceipt.ClassifyRecipeLanes(laneView{c})
	if err != nil {
		return Readout{}, err
	}
	if pending != nil {
		return Readout{}, newRefusal(CodeStalePlan, recipereceipt.ExitPolicy, "pending state changed after dispatch: %s", pending)
	}
	head, err := c.repo.HeadCommit()
	if err != nil {
		return Readout{}, err
	}
	c.head = head
	r.objects = c.repo.ObserveCorrectionObjects()
	if testHookReaderBudget != nil {
		testHookReaderBudget(c.budget)
	}
	r.as = map[string]*assessment{}
	r.memo = map[string]Projection{}
	r.historyErr = c.repo.CheckHistory()
	out := Readout{}
	for _, slug := range candidates {
		out.Features = append(out.Features, r.feature(slug))
	}
	return out, nil
}

type negativeSlot struct {
	slug  string
	empty fs.FileInfo // nil for a missing directory
}

func (n negativeSlot) unchanged(root string) bool {
	now, candidate := probeSlotDir(root, n.slug)
	if candidate {
		return false
	}
	if n.empty == nil || now == nil {
		return n.empty == now
	}
	return os.SameFile(n.empty, now) && n.empty.Mode() == now.Mode() && n.empty.ModTime().Equal(now.ModTime())
}

// Only a missing directory or a proved empty directory is negative.
// The full reader diagnoses non-directories and listing failures.
func probeSlotDir(root, slug string) (empty fs.FileInfo, candidate bool) {
	dir, err := correctionSlotDir()
	if err != nil {
		return nil, true
	}
	if root == "" {
		root = "."
	}
	p := filepath.Join(root, filepath.FromSlash(featureRel(slug, dir)))
	info, err := os.Lstat(p)
	if errors.Is(err, fs.ErrNotExist) || errors.Is(err, syscall.ENOTDIR) {
		return nil, false
	}
	if err != nil || !info.IsDir() {
		return nil, true
	}
	// Require a directory even if a different entry replaces it after Lstat.
	f, err := os.Open(p + string(os.PathSeparator) + ".")
	if err != nil {
		return nil, true
	}
	defer f.Close()
	names, err := f.Readdirnames(1)
	if errors.Is(err, io.EOF) && len(names) == 0 {
		return info, false
	}
	return nil, true
}

// failedReadout reports every candidate with one read-wide failure:
// drift is unstable, anything else unavailable with its code.
func failedReadout(candidates []string, err error) Readout {
	status, code, detail := failure(err)
	out := Readout{}
	for _, slug := range candidates {
		out.Features = append(out.Features, FeatureCorrections{Feature: slug, Status: status, Code: code, Detail: detail})
	}
	return out
}

func failure(err error) (status, code, detail string) {
	is := issueOf("", err)
	ref, _ := recipereceipt.AsRefusal(err)
	switch {
	case isStale(err) && ref != nil && ref.Exit == recipereceipt.ExitIO:
		return ReadUnavailable, string(CodeStalePlan), "the drift recheck could not complete: " + is.detail
	case isStale(err):
		return ReadUnstable, string(CodeStalePlan), "the workspace changed during the read; nothing is reported from it: " + is.detail
	case recipereceipt.CodeOf(err) == recipereceipt.CodeLimitExceeded:
		return ReadUnavailable, string(recipereceipt.CodeLimitExceeded), is.detail
	}
	return ReadUnavailable, string(is.code), is.detail
}

type inspectedSlot struct {
	slot  receiptpub.Slot
	state receiptpub.State
}

type finalObservation struct {
	path string
	info fs.FileInfo
}

func (o finalObservation) unchanged(root *os.Root) bool {
	now, err := root.Lstat(o.path)
	if o.info == nil {
		return errors.Is(err, fs.ErrNotExist)
	}
	return err == nil && os.SameFile(o.info, now) && o.info.Size() == now.Size() &&
		o.info.Mode() == now.Mode() && o.info.ModTime().Equal(now.ModTime()) && sameChangeTime(o.info, now)
}

// reader is one binding-only read: one capture, one budget, one
// assessment per feature and every inspected slot for the recheck.
type reader struct {
	c          *capture
	opts       ReadOptions
	as         map[string]*assessment
	memo       map[string]Projection
	slots      []inspectedSlot
	finals     []finalObservation
	objects    *recipereceipt.CorrectionObjects
	historyErr error
	drift      error
	modes      map[string]uint32
	modesAt    int
}

func (r *reader) assessment(slug string) *assessment {
	if a, ok := r.as[slug]; ok {
		return a
	}
	a := &assessment{c: r.c, slug: slug, ev: map[string]*evidence{}, bindingOnly: true, historyErr: r.historyErr}
	r.as[slug] = a
	return a
}

// loadBindings is the binding-only evidence load: status, strict
// subject and manifest, raw patch and recipe bytes and the base
// assertion. It runs no patch parser, recipe validation or landing
// selection.
func (a *assessment) loadBindings(ev *evidence) {
	if ok := a.loadStatus(ev); a.fatal != nil || (!ok && !ev.missing) {
		return
	}
	if !a.loadManifest(ev) || a.fatal != nil {
		return
	}
	for _, f := range []struct {
		name  string
		limit int64
	}{{relPatch, recipereceipt.MaxFileBytes}, {relRecipe, recipereceipt.MaxRecipeBytes}} {
		rel := featureRel(ev.slug, f.name)
		r, err := a.c.read(rel, f.limit)
		if err != nil {
			a.note(ev, rel, err)
			return
		}
		if f.name == relRecipe {
			ev.recipeRead, ev.recipePresent, ev.recipeRaw = true, r.present, r.data
			if r.present {
				ev.recipeSHA = store.SHA256HexBytes(r.data)
			}
		}
	}
	a.loadBase(ev)
}

// fatal converts an assessment's fatal error: drift is unstable for
// the whole read, a bound is this feature's limit-exceeded.
func (r *reader) fatal(err error) (status, code, detail string) {
	if isStale(err) && r.drift == nil {
		r.drift = err
	}
	return failure(err)
}

// ident is a captured read's identity with its bound mode. Modes are
// refreshed from the snapshot only after new reads.
func (r *reader) ident(a *assessment, rel string) (Identity, error) {
	if r.modes == nil || r.modesAt != len(r.c.live) {
		bindings, err := r.c.ws.Bindings()
		if err != nil {
			return Identity{}, fsRefusal("workspace recheck", err)
		}
		r.modes = map[string]uint32{}
		for _, b := range bindings {
			if b.Kind == "regular" {
				r.modes[b.Path] = b.Mode
			}
		}
		r.modesAt = len(r.c.live)
	}
	a.modes = r.modes
	return a.identity(rel), nil
}

func (r *reader) feature(slug string) FeatureCorrections {
	fc := FeatureCorrections{Feature: slug}
	a := r.assessment(slug)
	sub := a.evidenceOf(slug, true)
	if a.fatal != nil {
		fc.Status, fc.Code, fc.Detail = r.fatal(a.fatal)
		return fc
	}
	fc.Manifest = manifestCheck(sub)
	dir, _ := correctionSlotDir()
	rel := featureRel(slug, dir)
	names, present, err := r.c.readDir(rel)
	switch {
	case err != nil:
		fc.Status, fc.Code, fc.Detail = r.fatal(err)
		return fc
	case !present || len(names) == 0:
		fc.Status, fc.Code, fc.Detail = r.fatal(newRefusal(CodeStalePlan, recipereceipt.ExitPolicy, "%s changed after the existence check", rel))
		return fc
	}
	type slotName struct {
		gen  uint64
		name string
	}
	var slots []slotName
	for _, name := range names {
		gen, ok := slotGeneration(name)
		if !ok {
			fc.AuditOnly = append(fc.AuditOnly, Projection{Path: rel + "/" + name, Role: RoleAuditOnly, Status: ReadInvalid,
				Code: string(recipereceipt.CodeBindingMalformed), Detail: "not a correction slot name (<generation>.json)"})
			continue
		}
		slots = append(slots, slotName{gen, name})
	}
	sort.Slice(slots, func(i, j int) bool { return slots[i].gen < slots[j].gen })
	var audit []Projection
	for _, s := range slots {
		p := r.project(slug, s.gen, "", nil)
		if p.Status == ReadUnavailable && p.Code == string(recipereceipt.CodeLimitExceeded) {
			fc.Status, fc.Code = p.Status, p.Code
		}
		if p.Role == RoleActive && fc.Active == nil {
			pp := p
			fc.Active = &pp
		} else {
			p.Role = RoleAuditOnly
			audit = append(audit, p)
		}
	}
	fc.AuditOnly = append(audit, fc.AuditOnly...)
	if fc.Status == "" {
		fc.Status = ReadAuditOnly
		if fc.Active != nil {
			fc.Status = fc.Active.Status
		}
	}
	if r.opts.Dependents {
		fc.Dependents = r.dependents(a, sub)
	}
	return fc
}

func (r *reader) dependents(a *assessment, sub *evidence) *Dependents {
	if sub.missing {
		return &Dependents{State: DependentsUnavailable, Detail: "the feature has no status", Entries: []Dependent{}}
	}
	d := a.dependents(sub)
	if a.fatal != nil {
		status, code, detail := r.fatal(a.fatal)
		return &Dependents{State: DependentsUnavailable, Detail: status + ": " + code + ": " + detail, Entries: []Dependent{}}
	}
	return d
}

// manifestCheck is the raw manifest validation result (doctor D2's
// correction annotation).
func manifestCheck(sub *evidence) *ManifestCheck {
	m := &ManifestCheck{Path: featureRel(sub.slug, relManifest)}
	if sub.entry != nil {
		m.Result, m.Generation = ManifestLoaded, uint64(sub.entry.Generation)
		return m
	}
	for _, is := range sub.issues {
		if is.field != m.Path {
			continue
		}
		m.Code, m.Detail = string(is.code), is.detail
		switch is.code {
		case CodeManifestAbsent:
			m.Result = ManifestAbsent
		case CodeManifestMalformed, recipereceipt.CodeSubjectAmbiguous, recipereceipt.CodeBindingMalformed:
			m.Result = ManifestMalformed
		default:
			m.Result = ManifestUnavailable
		}
		return m
	}
	m.Result, m.Detail = ManifestUnavailable, "the manifest was not read"
	if is := firstIssue(sub); is != nil {
		m.Code, m.Detail = string(is.code), is.detail
	}
	return m
}

// firstIssue is the first availability issue of ev's evidence. Issues
// the binding checks judge themselves (state, status, the source field
// and old rows) are skipped; field, when set, is preferred.
func firstIssue(ev *evidence, field ...string) *issue {
	status := featureRel(ev.slug, relStatus)
	for _, f := range field {
		for i := range ev.issues {
			if ev.issues[i].field == f {
				return &ev.issues[i]
			}
		}
	}
	for i := range ev.issues {
		switch ev.issues[i].code {
		case CodeStateIneligible, CodeFeatureAbsent, CodeParentMissing, CodeBaseSourceMismatch, CodeOldBindingInvalid:
			continue
		}
		if ev.issues[i].field == status {
			continue
		}
		return &ev.issues[i]
	}
	return nil
}

func slotGeneration(name string) (uint64, bool) {
	base, ok := strings.CutSuffix(name, ".json")
	if !ok {
		return 0, false
	}
	gen, err := strconv.ParseUint(base, 10, 64)
	if err != nil {
		return 0, false
	}
	p, err := recipereceipt.CorrectionSlotPath(gen)
	if err != nil || path.Base(p) != name {
		return 0, false
	}
	return gen, true
}

// project reads one slot through receiptpub.ValidateFinal and judges
// it under the binding-only policy. cited is the receipt ID a child
// cites, or "". stack holds the features whose projection is in
// progress (a citation cycle is invalid).
func (r *reader) project(slug string, gen uint64, cited string, stack []string) Projection {
	key := fmt.Sprintf("%s\x00%d\x00%s", slug, gen, cited)
	if p, ok := r.memo[key]; ok {
		return p
	}
	slotPath, _ := recipereceipt.CorrectionSlotPath(gen)
	p := Projection{Generation: gen, Path: featureRel(slug, slotPath), Role: RoleAuditOnly}
	a := r.assessment(slug)
	sub := a.evidenceOf(slug, true)
	if sub.entry != nil && uint64(sub.entry.Generation) == gen {
		p.Role = RoleActive
	}
	if a.fatal != nil {
		p.Status, p.Code, p.Detail = r.fatal(a.fatal)
		return p
	}
	v, post, err := r.validate(slug, p.Path, cited)
	if err != nil {
		r.slotFailure(&p, cited, err)
		r.memo[key] = p
		return p
	}
	corr, id, err := recipereceipt.DecodeCorrectionAt(slug, gen, v.Final)
	if err != nil {
		is := issueOf(p.Path, err)
		p.Status, p.Code, p.Detail = ReadInvalid, string(is.code), is.detail
		r.memo[key] = p
		return p
	}
	p.ReceiptID = id
	p.Original = originalOf(corr)
	p.Prospective = prospectiveOf(corr)
	p.Recorded = recordedOf(corr)
	r.judge(a, sub, &p, corr, append(append([]string(nil), stack...), slug))
	if post {
		p.Notes = append(p.Notes, "the publication journal remains (post-final): only bounded cleanup is outstanding")
	}
	r.memo[key] = p
	return p
}

// validate is the only way a reader reads a final (C3-5): Inspect for
// the drift recheck, then ValidateFinal with FinalMode and the cited ID.
func (r *reader) validate(slug, final, cited string) (receiptpub.ValidatedFinal, bool, error) {
	slot := receiptpub.Slot{Slug: slug, Kind: string(recipereceipt.KindSameByteBindingCorrection), LaneRel: LaneDir(slug), FinalRel: final}
	var v receiptpub.ValidatedFinal
	var post bool
	err := withPublicationRoot(r.c.root, func(root *os.Root) error {
		// Inspect itself reads and hashes the final, even if ValidateFinal
		// will refuse the envelope, mode, links or cited ID. Reserve once
		// before either scan; metadata alone never authorizes a final.
		name := filepath.FromSlash(final)
		info, statErr := root.Lstat(name)
		if statErr == nil || errors.Is(statErr, fs.ErrNotExist) {
			r.finals = append(r.finals, finalObservation{name, info})
		} else {
			return statErr
		}
		regular := statErr == nil && info.Mode().IsRegular()
		if regular {
			if info.Size() > receiptpub.MaxFinalBytes {
				return &receiptpub.Error{Code: receiptpub.CodeLimitExceeded, Reason: receiptpub.ReasonOversize,
					Detail: fmt.Sprintf("%s exceeds %d bytes", final, receiptpub.MaxFinalBytes)}
			}
			if err := r.c.budget.Charge(info.Size()); err != nil {
				return err
			}
		}
		st, err := receiptpub.Inspect(root, slot)
		if err != nil {
			return err
		}
		changed := regular && (st.Kind == receiptpub.StateNone || st.Kind == receiptpub.StatePending || st.Reason == receiptpub.ReasonOversize)
		if id := st.Final; id != nil {
			changed = !regular || id.Length != uint64(info.Size()) || id.Mode != info.Mode()
		}
		if changed {
			return &receiptpub.Error{Code: receiptpub.CodeConflict, Reason: receiptpub.ReasonUnstable, Detail: "the final changed between sizing and inspection"}
		}
		r.slots = append(r.slots, inspectedSlot{slot: slot, state: st})
		if v, err = receiptpub.ValidateFinal(root, slot, receiptpub.Expect{ReceiptID: cited, Mode: FinalMode}); err != nil {
			return err
		}
		if st.Final == nil || *st.Final != v.Identity {
			return &receiptpub.Error{Code: receiptpub.CodeConflict, Reason: receiptpub.ReasonUnstable, Detail: "the final changed between inspection and validation"}
		}
		post = st.Kind == receiptpub.StatePostFinal
		return nil
	})
	if err != nil {
		return v, false, err
	}
	return v, post, nil
}

// slotFailure maps a receiptpub refusal: drift is unstable, a slot
// state or link/mode/ID mismatch is a conflict with its receiptpub
// code, a bad envelope is invalid and anything else unavailable. A
// cited final that is absent is a stale citation, not drift: the child
// names a receipt the parent no longer holds.
func (r *reader) slotFailure(p *Projection, cited string, err error) {
	code, reason := receiptpub.CodeOf(err), receiptpub.ReasonOf(err)
	if cr, ok := receiptpub.ConflictOf(err); ok && reason == "" {
		reason = cr
	}
	p.Reason = string(reason)
	switch {
	case reason == receiptpub.ReasonUnstable:
		p.Status, p.Code, p.Detail = r.fatal(&recipereceipt.Refusal{Code: CodeStalePlan, Exit: recipereceipt.ExitPolicy, Detail: p.Path, Err: err})
	case code == receiptpub.CodeNotApplicable && cited != "":
		p.set(ReadStale, recipereceipt.Code(code), "receipt", "the cited receipt %s is absent: %v", cited, err)
	case code == receiptpub.CodeNotApplicable:
		p.Status, p.Code, p.Detail = r.fatal(&recipereceipt.Refusal{Code: CodeStalePlan, Exit: recipereceipt.ExitPolicy, Detail: p.Path + " vanished after it was listed", Err: err})
	case reason == receiptpub.ReasonOversize, code == receiptpub.CodeLimitExceeded,
		recipereceipt.CodeOf(err) == recipereceipt.CodeLimitExceeded:
		p.Status, p.Code, p.Detail = ReadUnavailable, string(recipereceipt.CodeLimitExceeded), err.Error()
	case code == receiptpub.CodeEnvelopeInvalid:
		p.Status, p.Code, p.Detail = ReadInvalid, string(code), err.Error()
	case code == receiptpub.CodeConflict, code == receiptpub.CodePending, code == receiptpub.CodeResidue,
		code == receiptpub.CodeCleanupRequired, code == receiptpub.CodeJournalMismatch:
		p.Status, p.Code, p.Detail = ReadConflict, string(code), err.Error()
	case code != "":
		p.Status, p.Code, p.Detail = ReadUnavailable, string(code), err.Error()
	default:
		p.Status, p.Code, p.Detail = failure(err)
	}
}

func (p *Projection) set(status string, code recipereceipt.Code, binding, format string, args ...any) {
	p.Status, p.Code, p.Binding, p.Detail = status, string(code), binding, fmt.Sprintf(format, args...)
}

// judge applies the binding-only policy to a decoded receipt in its
// fixed order: role, receipt-internal agreement (invalid), P-owned
// bindings (stale), then object availability (unavailable). The first
// failure is reported; success is proof-not-rechecked.
func (r *reader) judge(a *assessment, sub *evidence, p *Projection, corr recipereceipt.Correction, stack []string) {
	slug := sub.slug
	manRel := featureRel(slug, relManifest)
	_, manRead := r.c.live[manRel]
	man, err := r.ident(a, manRel)
	if err != nil {
		p.Status, p.Code, p.Detail = r.fatal(err)
		return
	}
	sameBytes := func(id Identity, want recipereceipt.Identity) bool {
		return id.Present == want.Present && id.SHA256 == want.SHA256 && id.Length == want.Length
	}
	unavailable := func(ev *evidence, field string) {
		if is := firstIssue(ev, field); is != nil {
			p.set(ReadUnavailable, is.code, field, "%s", is.detail)
			return
		}
		p.set(ReadUnavailable, recipereceipt.CodeWorkspaceUnsafe, field, "%s could not be read", field)
	}
	switch {
	case sub.entry == nil && (!manRead || sameBytes(man, corr.Manifest)):
		p.Role = RoleAuditOnly
		unavailable(sub, manRel)
		return
	case sub.entry == nil:
		p.Role = RoleAuditOnly
		p.set(ReadAuditOnly, "", "", "the subject manifest changed since publication and selects no generation")
		return
	case uint64(sub.entry.Generation) != corr.Generation:
		p.Role = RoleAuditOnly
		p.set(ReadAuditOnly, "", "", "generation %d is not the selected generation %d", corr.Generation, sub.entry.Generation)
		return
	case !sameBytes(man, corr.Manifest):
		p.Role = RoleAuditOnly
		p.set(ReadAuditOnly, "", "", "the subject manifest changed since publication")
		return
	}
	p.Role = RoleActive
	e := sub.entry
	repo := r.c.repo
	if corr.Entry != sub.subj.EntryRaw {
		p.set(ReadInvalid, recipereceipt.CodeBindingMalformed, "entry", "the receipt's entry digest disagrees with the unchanged manifest")
		return
	}
	if corr.ObjectFormat != repo.ObjectFormat() {
		p.set(ReadInvalid, recipereceipt.CodeBindingMalformed, "object_format", "receipt object format %s, repository %s", corr.ObjectFormat, repo.ObjectFormat())
		return
	}
	var oldDeps []recipereceipt.CorrectionDependency
	for _, d := range e.Dependencies {
		oldDeps = append(oldDeps, recipereceipt.CorrectionDependency{
			Slug: d.Slug, Kind: d.Kind, SatisfiedBy: d.SatisfiedBy, SatisfiedPatchID: d.SatisfiedPatchID,
			ParentGeneration: uint64(d.ParentGeneration), ParentPatchSHA256: d.ParentPatchSHA256, ParentRecipeSHA256: d.ParentRecipeSHA256,
		})
	}
	for _, f := range []struct {
		name string
		ok   bool
	}{
		{"generation_id", corr.GenerationID == e.GenerationID},
		{"patch", e.CanonicalPatch == relPatch && e.PatchSHA256 == corr.Patch.SHA256},
		{"recomputed_generation_id", corr.RecomputedGenerationID == sub.recomputed},
		{"base_commit", corr.BaseCommit == e.BaseCommit},
		{"upper", corr.Upper == recipereceipt.CorrectionUpper{Kind: e.Upper.Kind, Ref: e.Upper.Ref, Commit: e.Upper.Commit}},
		{"old_recipe_sha256", corr.OldRecipeSHA256 == e.RecipeSHA256},
		{"old_dependencies", len(corr.OldDependencies) == len(oldDeps) && (len(oldDeps) == 0 || reflect.DeepEqual(corr.OldDependencies, oldDeps))},
	} {
		if !f.ok {
			p.set(ReadInvalid, recipereceipt.CodeBindingMalformed, f.name, "the receipt's %s disagrees with the unchanged manifest entry", f.name)
			return
		}
	}
	if man.Mode != corr.Manifest.Mode {
		p.set(ReadStale, "", "manifest", "manifest mode %04o, receipt binds %04o", man.Mode, corr.Manifest.Mode)
		return
	}
	for _, f := range []struct {
		name, binding string
		want          recipereceipt.Identity
	}{{"patch", relPatch, corr.Patch}, {"recipe", relRecipe, corr.Recipe}} {
		rel := featureRel(slug, f.binding)
		if _, ok := r.c.live[rel]; !ok {
			unavailable(sub, rel)
			return
		}
		id, err := r.ident(a, rel)
		if err != nil {
			p.Status, p.Code, p.Detail = r.fatal(err)
			return
		}
		if id.receipt() != f.want {
			p.set(ReadStale, "", f.name, "%s is %s, receipt binds %s", rel, id.human(), idOf("", f.want).human())
			return
		}
	}
	switch {
	case sub.missing || !sub.statusOK:
		p.set(ReadStale, "", relStatus, "the subject's status is absent or no longer one strict status object")
		return
	case sub.status.Apply.BaseCommit != "" && sub.status.Apply.BaseCommit != corr.BaseCommit:
		p.set(ReadStale, "", "status.apply.base_commit", "source field %s, receipt base %s", sub.status.Apply.BaseCommit, corr.BaseCommit)
		return
	}
	if d, err := dependsOnDigest(sub); err != nil || d != corr.DependsOnSHA256 {
		p.set(ReadStale, "", "depends_on", "the subject's outgoing edges changed since publication")
		return
	}
	for _, s := range corr.Statements {
		rel := featureRel(slug, relStatements+"/"+s.Parent+".md")
		rd, err := r.c.read(rel, recipereceipt.MaxStatementBytes+1)
		if err != nil {
			if isStale(err) || recipereceipt.CodeOf(err) == recipereceipt.CodeLimitExceeded {
				p.Status, p.Code, p.Detail = r.fatal(err)
				return
			}
			is := issueOf(rel, err)
			p.set(ReadUnavailable, is.code, "statement:"+s.Parent, "%s", is.detail)
			return
		}
		if !rd.present || recipereceipt.DigestOf(rd.data) != s.Digest {
			p.set(ReadStale, "", "statement:"+s.Parent, "prerequisite statement %s changed or is absent", rel)
			return
		}
	}
	for _, pr := range corr.Parents {
		if !r.parent(p, pr, stack) {
			return
		}
	}
	if r.historyErr != nil {
		is := issueOf("history", r.historyErr)
		p.set(ReadUnavailable, is.code, "history", "%s", is.detail)
		return
	}
	if is := firstIssue(sub); is != nil {
		p.set(ReadUnavailable, is.code, is.field, "%s", is.detail)
		return
	}
	if !r.landing(p, "landing", corr.Landing.Commit, corr.Landing.Parent, corr.LandingParentTree, e.TouchedPaths) {
		return
	}
	ok, err := repo.IsAncestor(corr.BaseCommit, corr.Landing.Parent)
	if err != nil {
		r.objectFailure(p, "base_commit", err)
		return
	}
	if !ok {
		p.set(ReadInvalid, CodeLandingBaseNotAncestor, "base_commit", "base %s is not an ancestor of the landing parent %s", corr.BaseCommit, corr.Landing.Parent)
		return
	}
	p.set(ReadProofNotRechecked, "", "", "bindings match; the recorded landing proof was not rechecked")
}

// parent checks one recorded parent row against the parent's current
// evidence and, when the row cites a parent correction receipt, that
// receipt transitively. It reports false after setting p's failure.
func (r *reader) parent(p *Projection, pr recipereceipt.CorrectionParent, stack []string) bool {
	binding := "parent:" + pr.Slug
	pa := r.assessment(pr.Slug)
	pev := pa.evidenceOf(pr.Slug, true)
	if pa.fatal != nil {
		p.Status, p.Code, p.Detail = r.fatal(pa.fatal)
		p.Binding = binding
		return false
	}
	if pev.missing {
		p.set(ReadStale, "", binding, "parent %s is absent", pr.Slug)
		return false
	}
	ids := map[string]Identity{}
	for _, name := range []string{relManifest, relPatch, relRecipe} {
		rel := featureRel(pr.Slug, name)
		if _, ok := r.c.live[rel]; !ok {
			continue
		}
		id, err := r.ident(pa, rel)
		if err != nil {
			p.Status, p.Code, p.Detail = r.fatal(err)
			p.Binding = binding
			return false
		}
		ids[name] = id
	}
	unavailable := func(rel string) bool {
		if is := firstIssue(pev, rel); is != nil {
			p.set(ReadUnavailable, is.code, binding, "%s", is.detail)
		} else {
			p.set(ReadUnavailable, recipereceipt.CodeWorkspaceUnsafe, binding, "%s could not be read", rel)
		}
		return false
	}
	man, ok := ids[relManifest]
	if !ok {
		if _, read := r.c.live[featureRel(pr.Slug, relStatus)]; !read {
			return unavailable(featureRel(pr.Slug, relStatus))
		}
		return unavailable(featureRel(pr.Slug, relManifest))
	}
	var changed []string
	if man.receipt() != pr.Manifest {
		changed = append(changed, "manifest")
	}
	if pev.entry == nil {
		if len(changed) == 0 {
			return unavailable(featureRel(pr.Slug, relManifest))
		}
		p.set(ReadStale, "", binding, "parent %s changed since publication: %s", pr.Slug, strings.Join(append(changed, "no selected generation"), ", "))
		return false
	}
	if uint64(pev.entry.Generation) != pr.Generation {
		changed = append(changed, "generation")
	}
	if pev.entry.GenerationID != pr.GenerationID {
		changed = append(changed, "generation_id")
	}
	if pev.subj.EntryRaw != pr.Entry {
		changed = append(changed, "entry")
	}
	if pr.Receipt == "" {
		if !pev.statusOK {
			changed = append(changed, "status owner or shape")
		}
		for _, is := range pev.issues {
			if is.code == CodeBaseSourceMismatch {
				changed = append(changed, "status.apply.base_commit")
			}
		}
	}
	for _, f := range []struct {
		name, rel string
		want      recipereceipt.Identity
	}{{"patch", relPatch, pr.Patch}, {"recipe", relRecipe, pr.Recipe}} {
		id, ok := ids[f.rel]
		if !ok {
			return unavailable(featureRel(pr.Slug, f.rel))
		}
		if id.receipt() != f.want {
			changed = append(changed, f.name)
		}
	}
	if len(changed) > 0 {
		p.set(ReadStale, "", binding, "parent %s changed since publication: %s", pr.Slug, strings.Join(changed, ", "))
		return false
	}
	if pev.entry.CanonicalPatch != relPatch || pev.entry.PatchSHA256 != pr.Patch.SHA256 {
		p.set(ReadInvalid, recipereceipt.CodeBindingMalformed, binding, "parent %s patch disagrees with the unchanged manifest entry", pr.Slug)
		return false
	}
	if pr.Receipt != "" {
		pp := ParentReceipt{Feature: pr.Slug, Generation: pr.Generation, ReceiptID: pr.Receipt}
		for _, s := range stack {
			if s == pr.Slug {
				pp.Status, pp.Detail = ReadInvalid, "the receipt citation forms a cycle"
				p.ParentReceipts = append(p.ParentReceipts, pp)
				p.set(ReadInvalid, recipereceipt.CodeBindingMalformed, "parent-receipt:"+pr.Slug, "parent receipt citations form a cycle through %s", pr.Slug)
				return false
			}
		}
		proj := r.project(pr.Slug, pr.Generation, pr.Receipt, stack)
		pp.Status, pp.Code, pp.Binding, pp.Detail = proj.Status, proj.Code, proj.Binding, proj.Detail
		p.ParentReceipts = append(p.ParentReceipts, pp)
		switch proj.Status {
		case ReadProofNotRechecked:
		case ReadUnavailable, ReadUnstable:
			p.set(proj.Status, recipereceipt.Code(proj.Code), "parent-receipt:"+pr.Slug, "parent correction %s is %s: %s", pr.Receipt, proj.Status, proj.Detail)
			return false
		default:
			p.set(ReadStale, "", "parent-receipt:"+pr.Slug, "parent correction %s is %s: %s", pr.Receipt, proj.Status, proj.Detail)
			return false
		}
	}
	if r.historyErr != nil {
		is := issueOf("history", r.historyErr)
		p.set(ReadUnavailable, is.code, "history", "%s", is.detail)
		return false
	}
	if is := firstIssue(pev); is != nil {
		p.set(ReadUnavailable, is.code, binding, "%s: %s", is.field, is.detail)
		return false
	}
	if pr.SatisfiedBy != "" {
		field := "satisfied_by:" + pr.Slug
		if _, err := r.c.repo.ReadCommit(pr.SatisfiedBy, r.c.budget); err != nil {
			if recipereceipt.IsWrongObjectType(err) {
				p.set(ReadInvalid, CodeGraphInvalid, field, "%v", err)
			} else {
				r.objectFailure(p, field, err)
			}
			return false
		}
		ok, err := r.c.repo.IsAncestor(pr.SatisfiedBy, r.c.head)
		if err != nil {
			r.objectFailure(p, field, err)
			return false
		}
		if !ok {
			p.set(ReadUnavailable, CodeGraphInvalid, field, "satisfied_by %s is not reachable from HEAD %s", pr.SatisfiedBy, r.c.head)
			return false
		}
	}
	return r.landing(p, binding, pr.Landing.Commit, pr.Landing.Parent, "", pev.entry.TouchedPaths)
}

// landing checks a recorded landing's availability, single parent and
// reachability from HEAD; it reports false after setting p's failure.
func (r *reader) landing(p *Projection, field, commit, parent, parentTree string, paths []string) bool {
	if r.historyErr != nil {
		is := issueOf("history", r.historyErr)
		p.set(ReadUnavailable, is.code, "history", "%s", is.detail)
		return false
	}
	repo := r.c.repo
	info, err := repo.ReadCommit(commit, r.c.budget)
	if err != nil {
		r.objectFailure(p, field, err)
		return false
	}
	if len(info.Parents) != 1 || info.Parents[0] != parent {
		p.set(ReadInvalid, CodeLandingTopology, field, "landing %s does not have the single recorded parent %s", commit, parent)
		return false
	}
	ok, err := repo.IsAncestor(commit, r.c.head)
	if err != nil {
		r.objectFailure(p, field, err)
		return false
	}
	if !ok {
		p.set(ReadUnavailable, CodeLandingAbsent, field, "landing %s is not reachable from HEAD %s", commit, r.c.head)
		return false
	}
	base, err := repo.ReadCommit(parent, r.c.budget)
	if err != nil {
		r.objectFailure(p, field, err)
		return false
	}
	if parentTree != "" && base.Tree != parentTree {
		p.set(ReadInvalid, CodeLandingTopology, "landing_parent_tree", "landing parent tree is %s, receipt records %s", base.Tree, parentTree)
		return false
	}
	for _, tree := range []string{base.Tree, info.Tree} {
		if err := r.objects.CheckTree(tree, paths, r.c.budget); err != nil {
			r.objectFailure(p, field, err)
			return false
		}
	}
	return true
}

func (r *reader) objectFailure(p *Projection, field string, err error) {
	switch {
	case recipereceipt.CodeOf(err) == recipereceipt.CodeLimitExceeded || isStale(err):
		p.Status, p.Code, p.Detail = r.fatal(err)
		p.Binding = field
	case recipereceipt.IsWrongObjectType(err):
		p.set(ReadInvalid, CodeLandingTopology, field, "%v", err)
	default:
		is := issueOf(field, err)
		p.set(ReadUnavailable, is.code, field, "%s", is.detail)
	}
}

// Metadata comes before any repeat inspection. A refused reservation
// only schedules a metadata check, never an over-budget body read.
func (r *reader) recheck() error {
	if r.objects != nil {
		if err := r.objects.Recheck(); err != nil {
			return newRefusal(CodeStalePlan, recipereceipt.ExitPolicy, "Git object recheck: %v", err)
		}
	}
	if err := r.c.recheck(); err != nil {
		return err
	}
	if len(r.finals) == 0 && len(r.slots) == 0 {
		return nil
	}
	return withPublicationRoot(r.c.root, func(root *os.Root) error {
		for _, o := range r.finals {
			if !o.unchanged(root) {
				return newRefusal(CodeStalePlan, recipereceipt.ExitPolicy, "correction final %s changed during the read", o.path)
			}
		}
		for _, s := range r.slots {
			st, err := receiptpub.Inspect(root, s.slot)
			if err != nil {
				return &recipereceipt.Refusal{Code: CodeStalePlan, Exit: recipereceipt.ExitPolicy, Detail: "correction slot recheck", Err: err}
			}
			if !reflect.DeepEqual(st, s.state) {
				return newRefusal(CodeStalePlan, recipereceipt.ExitPolicy, "correction slot %s changed during the read", s.slot.FinalRel)
			}
		}
		return nil
	})
}

func idOf(p string, id recipereceipt.Identity) Identity {
	return Identity{Path: p, Present: id.Present, SHA256: id.SHA256, Length: id.Length, Mode: id.Mode}
}

func originalOf(c recipereceipt.Correction) *OldBindings {
	o := &OldBindings{RecipeSHA256: c.OldRecipeSHA256, Dependencies: []DependencyRow{}}
	for _, d := range c.OldDependencies {
		o.Dependencies = append(o.Dependencies, DependencyRow{
			Slug: d.Slug, Kind: d.Kind, SatisfiedBy: d.SatisfiedBy, SatisfiedPatchID: d.SatisfiedPatchID,
			ParentGeneration: int(d.ParentGeneration), ParentPatchSHA256: d.ParentPatchSHA256, ParentRecipeSHA256: d.ParentRecipeSHA256,
		})
	}
	return o
}

func prospectiveOf(c recipereceipt.Correction) *Prospective {
	p := &Prospective{
		Recipe:          idOf(featureRel(c.Feature, relRecipe), c.Recipe),
		Parents:         []ParentRow{},
		DependsOnSHA256: c.DependsOnSHA256,
		Statements:      []StatementDigest{},
		InputsSHA256:    c.InputsSHA256,
	}
	for _, pr := range c.Parents {
		p.Parents = append(p.Parents, ParentRow{
			Slug: pr.Slug, Kind: pr.Kind, SatisfiedBy: pr.SatisfiedBy, SatisfiedPatchID: pr.SatisfiedPatchID,
			Generation: pr.Generation, GenerationID: pr.GenerationID,
			Manifest: idOf(featureRel(pr.Slug, relManifest), pr.Manifest),
			Entry:    Digest{SHA256: pr.Entry.SHA256, Length: pr.Entry.Length},
			Patch:    idOf(featureRel(pr.Slug, relPatch), pr.Patch),
			Recipe:   idOf(featureRel(pr.Slug, relRecipe), pr.Recipe),
			Landing:  LandingRef{Commit: pr.Landing.Commit, Parent: pr.Landing.Parent}, BlobSetSHA256: pr.BlobSetSHA256,
			Receipt: pr.Receipt,
		})
	}
	for _, s := range c.Statements {
		p.Statements = append(p.Statements, StatementDigest{Parent: s.Parent, Digest: Digest{SHA256: s.Digest.SHA256, Length: s.Digest.Length}})
	}
	return p
}

func recordedOf(c recipereceipt.Correction) *RecordedProof {
	rec := &RecordedProof{
		Landing:       LandingRef{Commit: c.Landing.Commit, Parent: c.Landing.Parent},
		ParentTree:    c.LandingParentTree,
		Trailers:      Trailers{Feature: c.Trailers.Feature, PatchSHA256: c.Trailers.PatchSHA256, RecipeSHA256: c.Trailers.RecipeSHA256, BaseCommit: c.Trailers.BaseCommit},
		BlobSetSHA256: c.BlobSetSHA256,
		Baselines: Baselines{PatchForward: c.Baselines.PatchForward, PatchReverse: c.Baselines.PatchReverse,
			RecipeGates: c.Baselines.RecipeGates, RecipePostimage: c.Baselines.RecipePostimage},
		ProofScope: []CheckView{},
	}
	for _, ch := range c.Checks {
		rec.ProofScope = append(rec.ProofScope, CheckView{Name: ch.Name, Result: ch.Result})
	}
	return rec
}
