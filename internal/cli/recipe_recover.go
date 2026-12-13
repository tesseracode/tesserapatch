package cli

import (
	"fmt"
	"io"
	"strings"

	"github.com/spf13/cobra"

	"github.com/tesseracode/tesserapatch/internal/recipereceipt"
	"github.com/tesseracode/tesserapatch/internal/store"
)

// recipeRecoverCmd is A7.4's recovery entry point in its read-only
// form: inspection only. This build has no recipe writer, so it neither
// offers nor names resume, rollback or cleanup (A7.6 slice 2).
func recipeRecoverCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "recover <slug> [--inspect]",
		Short: "Inspect a feature's recipe transaction lane (read-only)",
		// It is the inspection the barrier points at, so it must run
		// while the barrier refuses every ordinary command.
		Annotations: map[string]string{barrierExemptAnnotation: "read-only recovery inspection"},
		Long: `Inspect the feature's recipe transaction lane under
.tpatch/local/identity-receipts/<slug>/ without changing anything.
--inspect is the default and the only mode in this build.

The report names the lane's state (clean, pending or conflict), every
entry in the lane and its recipe-txn directory by no-follow type, mode
and size, whether the feature directory exists, every pending or
unrecognized lane in the workspace and whether ordinary commands are
admitted now. No journal body is opened or decoded, so the journal phase
is reported as not decoded. Nothing is resumed, rolled back, repaired or
removed, and no lock is taken: the report is an observation, not proof
that a transaction committed or that a cleanup was durable.

Exit 0 when the workspace admits ordinary commands; 1 for usage or I/O;
2 when a lane is pending or unrecognized anywhere in the workspace, the
slug is not canonical or the workspace shape is unsafe.`,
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
	if err != nil {
		return refuse(&recipereceipt.Refusal{Code: recipereceipt.CodeWorkspaceUnsafe, Exit: recipereceipt.ExitPolicy,
			Detail: "no .tpatch workspace at or above the project path"})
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
		Message: fmt.Sprintf("recipe recover: %s (%s)", in.State, in.Admission.Code)}
}

func writeLaneInspection(w io.Writer, in *recipereceipt.LaneInspection) error {
	var b strings.Builder
	fmt.Fprintf(&b, "recipe recover %s: inspect (read-only; nothing was changed)\n", in.Slug)
	fmt.Fprintf(&b, "lane: %s\n", in.Lane)
	fmt.Fprintf(&b, "state: %s\n", in.State)
	phase := "none"
	if in.State != recipereceipt.LaneClean {
		phase = "not decoded (this build reads lane membership only)"
	}
	fmt.Fprintf(&b, "journal phase: %s\n", phase)
	fmt.Fprintf(&b, "feature directory: %s\n", in.Feature)
	b.WriteString("entries:\n")
	if len(in.Entries) == 0 {
		b.WriteString("  (none)\n")
	}
	for _, e := range in.Entries {
		fmt.Fprintf(&b, "  %s %s mode %s", e.Path, e.Kind, e.Mode)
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
	if in.Admission == nil {
		b.WriteString("admission: ordinary commands are admitted\n")
	} else {
		fmt.Fprintf(&b, "admission: ordinary commands refuse (%s)\n", in.Admission.Code)
		b.WriteString("direction: preserve the lane and every file in it; this build does not resume, roll back, repair or remove a recipe transaction\n")
	}
	_, err := io.WriteString(w, b.String())
	return err
}
