package cli

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/tesseracode/tesserapatch/internal/bindingcorrect"
)

// featurePatchCorrectBindingsCmd previews by default; mutation requires
// an explicit reviewed plan ID.
func featurePatchCorrectBindingsCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "correct-bindings <slug>",
		Short: "Preview or accept a same-byte binding correction for the current generation",
		Long: `Assess whether the feature's current patch generation is eligible for a
same-byte binding correction receipt (ADR-024): the canonical patch bytes
are unchanged, but the recipe digest, prerequisite rows or graph context
the generation recorded no longer match the live evidence. Preview writes
nothing; mutation requires an explicit reviewed plan.

The assessment captures one stable inventory of the workspace, the
feature's committed evidence and the hard-prerequisite closure at HEAD.
It proves the exact landing commit by its trailers, the canonical patch
against that landing (forward, reverse and stable patch-id), the live
recipe's gates and postimage, and every hard parent's own landing. A
substituted hard prerequisite needs a reviewed statement at
artifacts/prerequisite-statements/<parent>.md (regular, nonempty, UTF-8,
at most 64 KiB).

It reports a result (eligible, already-published, not-needed or
blocked), the old and proposed bindings, the landing, the ordered proof
scope, every independent blocker with remediation, a first-inconsistent-
edge diagnostic, the affected dependents, the final receipt slot, the
proposed receipt ID and a preview plan ID. The plan ID is not persisted
and --accept <plan-id> publishes only after a fresh identical assessment.
Publication requires Linux ext4 or macOS APFS, with no fallback.
--discard-prepared <plan-id> removes only proved-owned prepublication
evidence with no final, using the original reviewed plan (both context
and receipt ID). Preserve evidence before deliberate discard; the CLI
does not create a backup. Changed recipe, proof or admission inputs
cannot authorize resume, but do not prevent clearing a complete owned
prepared transaction. Discard never accepts a receipt, establishes
current eligibility, changes live inputs or history, or silently resumes.
If the stage is absent, the exact old receipt must be independently
reconstructible; otherwise preserve the journal for manual investigation.
A stage or temp without a complete matching journal may be interrupted
work, but ownership is unproved: repeated preview, --accept and discard
cannot clear it. Preserve it for manual investigation; never remove a
lane by name.

The modes are mutually exclusive. Prepared work resumes only with the
original plan, identical reviewed inputs and fresh full proof.
A matching installed final permits only
explicit cleanup, never another acceptance; an identical clean rerun is
a zero-write no-op after full proof (kernel atime is excluded).
For explicit journal-free sync-only cleanup, inspect and --accept the
reported publication.cleanup_plan_id; it cannot publish a missing final.
Hosts other than macOS and Linux refuse (workspace-unsafe, exit 2).

Exit 0 for eligible, already-published, not-needed, accepted, cleaned or
discarded-prepared; 1 for usage, I/O or incomplete cleanup; 2 for a
policy refusal.`,
		Args: cobra.ArbitraryArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			path, _ := cmd.Flags().GetString("path")
			asJSON, _ := cmd.Flags().GetBool("json")
			accept, _ := cmd.Flags().GetString("accept")
			discard, _ := cmd.Flags().GetString("discard-prepared")
			if cmd.Flags().Changed("accept") && accept == "" || cmd.Flags().Changed("discard-prepared") && discard == "" {
				return fmt.Errorf("a nonempty plan ID is required")
			}
			opts := bindingcorrect.Options{Path: path, ArgCount: len(args)}
			opts.AcceptPlan, opts.DiscardPlan = accept, discard
			if len(args) == 1 {
				opts.Slug = args[0]
			}
			report := bindingcorrect.Run(opts)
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
			msg := "correct-bindings: " + report.Result
			if len(report.Blockers) > 0 {
				msg += fmt.Sprintf(" (%s", report.Blockers[0].Code)
				if n := len(report.Blockers) - 1; n > 0 {
					msg += fmt.Sprintf(" and %d more", n)
				}
				msg += ")"
			}
			return &ExitCodeError{Code: report.Exit, Message: msg}
		},
	}
	cmd.Flags().Bool("json", false, "Emit the schema-v2 report on stdout")
	cmd.Flags().String("accept", "", "Accept, resume or clean up this exact reviewed plan ID")
	cmd.Flags().String("discard-prepared", "", "Discard only proved-owned prepared evidence with no final, using the original reviewed plan ID")
	cmd.MarkFlagsMutuallyExclusive("accept", "discard-prepared")
	return cmd
}
