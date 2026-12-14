package cli

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/tesseracode/tesserapatch/internal/bindingcorrect"
)

// featurePatchCorrectBindingsCmd is the read-only same-byte binding
// correction assessment (GH #29, ADR-024, ADR-053). It is a preview:
// no publisher, --accept or --discard-prepared exists in this build.
func featurePatchCorrectBindingsCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "correct-bindings <slug>",
		Short: "Assess a same-byte binding correction for the current generation (read-only)",
		Long: `Assess whether the feature's current patch generation is eligible for a
same-byte binding correction receipt (ADR-024): the canonical patch bytes
are unchanged, but the recipe digest, prerequisite rows or graph context
the generation recorded no longer match the live evidence. Nothing is
written.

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
and publication_supported is always false: this build has no publisher.
Hosts other than macOS and Linux refuse (workspace-unsafe, exit 2).

Exit 0 for eligible, already-published or not-needed; 1 for usage or
I/O; 2 for a policy refusal.`,
		Args: cobra.ArbitraryArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			path, _ := cmd.Flags().GetString("path")
			asJSON, _ := cmd.Flags().GetBool("json")
			opts := bindingcorrect.Options{Path: path, ArgCount: len(args)}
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
	cmd.Flags().Bool("json", false, "Emit the schema-v1 report on stdout")
	return cmd
}
