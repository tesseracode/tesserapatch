package cli

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/tesseracode/tesserapatch/internal/bindingcorrect"
	"github.com/tesseracode/tesserapatch/internal/workflow"
)

func doctorCmd() *cobra.Command {
	var dryRun bool
	var fix bool
	var jsonOut bool
	var checks []string
	var releaseMetadata string

	cmd := &cobra.Command{
		Use:   "doctor",
		Short: "Diagnose tpatch workspace metadata drift",
		Long: "Diagnose tpatch workspace metadata drift.\n\n" +
			"Checks feature metadata (D1), patch-generations manifests (D2), installed skill assets at the six init-managed paths (D3), the current required lock file .tpatch/upstream.lock (D4), reconcile evidence/revision JSONL artifacts (D5), CHANGELOG/tag/GitHub Release drift from local metadata only (D6), recipe schemas (D7), workspace invariants (D8), and durable prepare/archive evidence (D9).\n" +
			"D9 is evidence-only and never repairs findings, opens or probes workspace mutation authority, identifies an authority holder, or proves that no holder exists. A removed prepare journal is unrecoverable and ordinarily undetectable.\n" +
			"D10 checks recipe generation coverage and independent capture evidence. It is warning-only and never writes or fixes artifacts, even under --fix; regeneration guidance requires a read-only plan of the actual record command.\n" +
			"When D2 runs and a feature holds a same-byte binding-correction receipt slot, doctor appends an informational correction block (JSON member binding_corrections): the raw manifest result and each receipt's original and prospective bindings, reported separately. It rechecks bindings only and never reruns the recorded proof; it adds no finding and changes no severity, fixability or exit code, and --fix never touches a receipt, lane, journal or dependency edge.\n" +
			"Hand-copied skill assets outside the init-managed paths are intentionally out of scope for this doctor wave. D6 never contacts the GitHub API or prompts for auth; provide --release-metadata with a local gh release list JSON snapshot to verify GitHub Release presence.\n" +
			"Supported local flags are --dry-run, --fix, --json, --release-metadata, and repeated --check; root persistent flags such as --path are inherited.",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if dryRun && fix {
				return fmt.Errorf("doctor: --dry-run and --fix cannot be used together")
			}
			if err := workflow.ValidateDoctorCheckIDs(checks); err != nil {
				return err
			}
			s, err := openStoreFromCmd(cmd)
			if err != nil {
				return err
			}
			report, err := workflow.RunDoctor(s, workflow.DoctorOptions{
				DryRun:          dryRun,
				Fix:             fix,
				Checks:          checks,
				ReleaseMetadata: releaseMetadata,
			})
			if err != nil {
				return err
			}
			var corrections bindingcorrect.Readout
			if doctorCorrectionsRan(report) {
				corrections = readCorrections(s, featureDirNames(s), false)
			}
			if jsonOut {
				if err := writeDoctorCorrectionsJSON(cmd.OutOrStdout(), report, corrections); err != nil {
					return err
				}
			} else {
				workflow.WriteDoctorHuman(cmd.OutOrStdout(), report)
				writeDoctorCorrectionsHuman(cmd.OutOrStdout(), corrections)
			}
			if code := workflow.DoctorExitCode(report); code != 0 {
				return &ExitCodeError{Code: code, Message: fmt.Sprintf("doctor found %d drift findings, %d warnings, %d errors", report.Summary.Findings, report.Summary.Warnings, report.Summary.Errors)}
			}
			return nil
		},
	}
	cmd.Flags().BoolVar(&dryRun, "dry-run", false, "Preview findings without writing changes (default)")
	cmd.Flags().BoolVar(&fix, "fix", false, "Apply safe doctor fixes with backups before overwrites")
	cmd.Flags().BoolVar(&jsonOut, "json", false, "Emit deterministic schema-versioned JSON report")
	cmd.Flags().StringArrayVar(&checks, "check", nil, "Limit execution to a doctor check ID (repeatable: D1, D2, D3, D4, D5, D6, D7, D8, D9, D10)")
	cmd.Flags().StringVar(&releaseMetadata, "release-metadata", "", "Local JSON snapshot from 'gh release list --json tagName,url,publishedAt' for D6 GitHub Release checks")
	return cmd
}
