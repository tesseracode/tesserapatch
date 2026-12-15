package cli

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/tesseracode/tesserapatch/internal/recipeassess"
)

// recipeCmd groups the read-only recipe identity assessments (ADR-013
// Amendment 7, GH #19 slice 1b) and read-only lane inspection (slice
// 2b). No subcommand writes anything.
func recipeCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "recipe",
		Short: "Assess recipe identity receipts and inspect transaction lanes (read-only)",
		Long: `Read-only assessment of a feature's apply-recipe identity, and read-only
inspection of its recipe and binding-correction lanes.

  recipe assess <slug> --manual   assess a fresh manual recipe checkpoint at HEAD
  recipe adopt <slug>             assess historical adoption at the recorded base
  recipe recover <slug>           inspect the feature's transaction lane

Assess and adopt each capture one stable inventory of the workspace and
of the feature's committed evidence at the current HEAD, prove the
recipe's preimage gates by literal object reads, and report a result
(eligible, already-accepted, not-needed or blocked), the base it
validated against, the ordered proof scope, the proposed receipt ID and
a plan ID. A base the recipe validates against is not evidence that it
was generated there or that applying it now is safe. Recover does
neither: it is a preliminary namespace inspection of lane names and
no-follow shapes, decodes no journal and proves nothing.

When --path starts below the workspace root, the plan also binds the
discovery directories' identities and membership, not just the feature.

Assessment writes nothing: no receipt, status, index, derived artifact,
lock, Git object or metadata. No recipe identity receipts are published:
publication_supported is always false for assess and adopt.
Hosts other than macOS and Linux refuse assessment (workspace-unsafe,
exit 2) before reading anything.

While any feature's transaction lane is pending or unrecognized, every
ordinary command in the workspace refuses before it reads or writes
(recovery-required or recovery-conflict, exit 2). Assessment reports the
same state as its own blocker; recover only inspects it and changes
nothing. No command resumes, rolls back or removes a recipe-txn lane.
For binding-correction recovery, see tpatch feature patch correct-bindings --help.

Exit 0 for eligible, already-accepted or not-needed; 1 for usage or I/O;
2 for a policy refusal.`,
	}
	cmd.AddCommand(recipeAssessCmd(), recipeAdoptCmd(), recipeRecoverCmd())
	return cmd
}

func recipeAssessCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "assess <slug> --manual",
		Short: "Assess a fresh manual recipe checkpoint at HEAD (read-only)",
		// Probes every lane itself and reports pending work as row 2.
		Annotations: map[string]string{barrierExemptAnnotation: "own lane probe"},
		Long: `Assess whether the feature's hand-authored apply recipe is eligible for a
manual recipe acceptance receipt at the current HEAD, or whether an
existing one is still valid. --manual is required. Nothing is written.

A current post-apply.patch with effects is refused (proof-unsupported,
exit 2): the working-tree postimages of those effects are outside the
frozen inventory.`,
		Args: cobra.ArbitraryArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			return runRecipeAssessment(cmd, args, recipeassess.ActionAssess)
		},
	}
	cmd.Flags().Bool("manual", false, "Assess a manual recipe checkpoint (required)")
	cmd.Flags().Bool("json", false, "Emit the schema-v1 report on stdout")
	return cmd
}

func recipeAdoptCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "adopt <slug>",
		Short: "Assess historical recipe adoption at the recorded base (read-only)",
		// Probes every lane itself and reports pending work as row 2.
		Annotations: map[string]string{barrierExemptAnnotation: "own lane probe"},
		Long: `Assess whether the feature's apply recipe is eligible for a historical
adoption receipt at the apply base recorded in the feature's committed
status, or whether an existing one is still valid. No other base is
searched and HEAD is never a fallback. Nothing is written.`,
		Args: cobra.ArbitraryArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			return runRecipeAssessment(cmd, args, recipeassess.ActionAdopt)
		},
	}
	cmd.Flags().Bool("json", false, "Emit the schema-v1 report on stdout")
	return cmd
}

func runRecipeAssessment(cmd *cobra.Command, args []string, action recipeassess.Action) error {
	path, _ := cmd.Flags().GetString("path")
	asJSON, _ := cmd.Flags().GetBool("json")
	manual := false
	if f := cmd.Flags().Lookup("manual"); f != nil {
		manual, _ = cmd.Flags().GetBool("manual")
	}
	opts := recipeassess.Options{Path: path, Action: action, ArgCount: len(args), Manual: manual}
	if len(args) == 1 {
		opts.Slug = args[0]
	}
	report := recipeassess.Run(opts)
	var err error
	if asJSON {
		err = report.WriteJSON(cmd.OutOrStdout())
	} else {
		err = report.WriteHuman(cmd.OutOrStdout())
	}
	if err != nil {
		return err
	}
	if report.Exit == 0 {
		return nil
	}
	msg := fmt.Sprintf("recipe %s: %s", action, report.Result)
	if report.Blocker != nil {
		msg += " (" + report.Blocker.Code + ")"
	}
	return &ExitCodeError{Code: report.Exit, Message: msg}
}
