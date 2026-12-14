package cli

import (
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/spf13/cobra"

	"github.com/tesseracode/tesserapatch/internal/recipereceipt"
	"github.com/tesseracode/tesserapatch/internal/store"
)

// recipeRecoverCmd is A7.4's recovery entry point in a preliminary,
// read-only form: a namespace inspection that classifies lane names and
// no-follow shapes. It decodes no journal, so it validates no phase,
// owner or role and grants no recovery authority.
func recipeRecoverCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "recover <slug> [--inspect]",
		Short: "Inspect a feature's recipe and correction lane names (read-only)",
		// It is the inspection the barrier points at, so it must run
		// while the barrier refuses every ordinary command.
		Annotations: map[string]string{barrierExemptAnnotation: "read-only recovery inspection"},
		Long: `Preliminary, read-only namespace inspection of the feature's recipe
and binding-correction lanes under .tpatch/local/identity-receipts/<slug>/.
--inspect is the default and the only mode in this build.

It lists directories and reads each entry's no-follow type, mode and
size. It never opens or decodes a journal or any other file, captures
no evidence, proves no preimage and takes no lock. The lane state is a
classification of names and shapes: clean (no lane, or empty lane
directories), pending (recipe-txn holds exactly one regular journal.json,
or binding-correction holds any entry) or conflict (unrecognized entries
or unsafe shapes). The journal's phase, owner and roles are not decoded and are
reported as unknown, so a pending lane is not a validated transaction.

The report lists the lane and its recipe-txn and binding-correction
directories (the lexically first 4096 entries of each), whether the feature directory exists, the
workspace's pending or unrecognized lanes (the first 256 by detail,
with a count of the rest) and what the workspace barrier observed. The
lane state describes this feature only; the barrier covers every lane
in the workspace. A report that observes no pending or unrecognized
lane name records what was read, not an admission: it grants no command
any authority. Names containing spaces, quotes, backslashes or
non-printable characters are shown Go-quoted.
Nothing is resumed, rolled back, repaired or removed.

Preserve evidence before deliberate recovery; this command creates no
backup. Use tpatch feature patch correct-bindings <slug> for strict
correction inspection. Only --discard-prepared with the original reviewed
plan can clear a complete, proved-owned prepared correction with no final,
even if live proof inputs changed. It is not acceptance or eligibility.
--accept still requires the original plan and fresh full proof to resume.
A stage or temp without a complete matching journal may be interrupted
work, but ownership is unproved. Inspection and repeated preview cannot
clear it: preserve every entry for manual investigation, never remove a
lane by name. This build has no recipe-txn recovery mutation.

Exit 0 when no pending or unrecognized lane name was observed in the
workspace; 1 for usage or I/O, including a workspace path that cannot
be examined; 2 when a lane is pending or unrecognized anywhere in the
workspace, the slug is not canonical or the workspace shape is unsafe.`,
		Args: cobra.ArbitraryArgs,
		RunE: runRecipeRecover,
	}
	cmd.Flags().Bool("inspect", false, "Inspect the lane read-only (the default)")
	return cmd
}

func runRecipeRecover(cmd *cobra.Command, args []string) error {
	refuse := func(r *recipereceipt.Refusal) error {
		return &ExitCodeError{Code: r.Exit, Message: "recipe recover: " + r.Error()}
	}
	if len(args) != 1 {
		return refuse(&recipereceipt.Refusal{Code: recipereceipt.CodeUsage, Exit: recipereceipt.ExitIO,
			Detail: "expected exactly one feature slug"})
	}
	slug := args[0]
	if _, err := recipereceipt.CanonicalSlug(slug); err != nil {
		return refuse(&recipereceipt.Refusal{Code: recipereceipt.CodeSlugInvalid, Exit: recipereceipt.ExitPolicy,
			Detail: "the feature argument is not a canonical slug"})
	}
	start, _ := cmd.Flags().GetString("path")
	if start == "" {
		start = "."
	}
	root, err := store.FindProjectRoot(start)
	switch {
	case errors.Is(err, store.ErrNoProjectRoot):
		return refuse(&recipereceipt.Refusal{Code: recipereceipt.CodeWorkspaceUnsafe, Exit: recipereceipt.ExitPolicy,
			Detail: "no .tpatch workspace at or above the project path"})
	case err != nil:
		return refuse(&recipereceipt.Refusal{Code: recipereceipt.CodeWorkspaceUnsafe, Exit: recipereceipt.ExitIO,
			Detail: "project path", Err: err})
	}
	in, r := recipereceipt.InspectRecipeLane(root, slug)
	if r != nil {
		return refuse(r)
	}
	if err := writeLaneInspection(cmd.OutOrStdout(), in); err != nil {
		return err
	}
	if in.Admission == nil {
		return nil
	}
	return &ExitCodeError{Code: in.Admission.Exit,
		Message: fmt.Sprintf("recipe recover: lane %s; ordinary commands refuse (%s)", in.State, in.Admission.Code)}
}

// writeLaneInspection renders one inspection. Every row comes from the
// same agreed observation; entry paths are escaped with DisplayPath and
// finding details arrive escaped, so no name can forge another row.
func writeLaneInspection(w io.Writer, in *recipereceipt.LaneInspection) error {
	var b strings.Builder
	fmt.Fprintf(&b, "recipe recover %s: inspect (read-only; nothing was changed)\n", in.Slug)
	fmt.Fprintf(&b, "lane: %s\n", in.Lane)
	fmt.Fprintf(&b, "lane state: %s\n", in.State)
	phase := "none (no journal name observed)"
	if in.State != recipereceipt.LaneClean {
		phase = "not decoded (this build reads lane membership only; phase, owner and roles are unknown)"
	}
	fmt.Fprintf(&b, "journal phase: %s\n", phase)
	fmt.Fprintf(&b, "feature directory: %s\n", in.Feature)
	b.WriteString("entries:\n")
	if len(in.Entries) == 0 {
		b.WriteString("  (none)\n")
	}
	for _, e := range in.Entries {
		fmt.Fprintf(&b, "  %s %s mode %s", recipereceipt.DisplayPath(e.Path), e.Kind, e.Mode)
		if e.Kind == "file" {
			fmt.Fprintf(&b, " size %d", e.Size)
		}
		b.WriteString("\n")
	}
	if in.Truncated {
		fmt.Fprintf(&b, "  (listing stopped at %d entries in a directory)\n", recipereceipt.LaneEntryCap)
	}
	b.WriteString("workspace lanes:\n")
	if len(in.Findings) == 0 {
		b.WriteString("  (none)\n")
	}
	for _, f := range in.Findings {
		fmt.Fprintf(&b, "  %s: %s\n", f.Code, f.Detail)
	}
	if more := in.FindingTotal - len(in.Findings); more > 0 {
		fmt.Fprintf(&b, "  (%d more findings not listed)\n", more)
	}
	if in.Admission == nil {
		b.WriteString("workspace barrier: no pending or unrecognized lane name observed (an observation, not an admission)\n")
	} else {
		fmt.Fprintf(&b, "workspace barrier: ordinary commands refuse (%s)\n", in.Admission.Code)
		b.WriteString("direction: preserve every entry before deliberate recovery; inspection and repeated preview do not clear evidence\n")
		b.WriteString("binding-correction: inspect with tpatch feature patch correct-bindings <slug>; --accept requires fresh full proof; --discard-prepared with the original reviewed plan clears only proved-owned prepared evidence with no final, not acceptance or eligibility\n")
		b.WriteString("unproved residue: a stage or temp without a complete matching journal may be interrupted work; preserve it for manual investigation, never remove a lane by name\n")
		b.WriteString("recipe-txn: this build has no recipe transaction recovery mutation\n")
	}
	_, err := io.WriteString(w, b.String())
	return err
}
