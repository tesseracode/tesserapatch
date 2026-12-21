package cli

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"strconv"

	"github.com/spf13/cobra"

	"github.com/tesseracode/tesserapatch/internal/bindingcorrect"
	"github.com/tesseracode/tesserapatch/internal/recipereceipt"
)

func featurePatchAssessEffectsCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "assess-effects --json",
		Short: "Assess external evidence at a fixed commit (read-only)",
		Long: `Read one canonical tpatch/effect-request/v1 from non-interactive stdin
(8 MiB plus one optional LF, then EOF). Supply a full local commit Pin and
Stage (plan, reproduce or check). See docs/dependencies.md for an example.
Writes a tpatch/effect-report/v1 to stdout. With --max-total-mib, accepts
only standalone plan without variants; emits tpatch/effect-plan-diagnostic/v1
with counts, limits and findings, not checks. No evidence execution, live
state assessment or approval. Exit 0 for stage success, 2 for refusal,
1 for usage or I/O errors.`,
		RunE: runAssessEffects,
	}
	cmd.Flags().Bool("json", false, "Require canonical JSON input and emit JSON (required)")
	addEffectFileLimit(cmd)
	cmd.Flags().StringArray("allow-unverified-supersedes", nil, "With --max-total-mib only: probe missing landing:owner:predecessor (repeatable, always refused)")
	cmd.Flags().StringArray("max-total-mib", nil, "Diagnostic standalone plan only (64-10240 MiB); only discarded history blobs may use extra bytes")
	return cmd
}

func addEffectFileLimit(cmd *cobra.Command) {
	cmd.Flags().StringArray("max-file-mib", nil, "Per-file replay limit in MiB (8-16, default 8); default total 64 MiB")
}

func effectBudget(cmd *cobra.Command) (*recipereceipt.Budget, error) {
	values, err := cmd.Flags().GetStringArray("max-file-mib")
	if err != nil {
		return nil, err
	}
	if len(values) == 0 {
		return recipereceipt.NewBudget(), nil
	}
	mib, err := strconv.ParseUint(values[0], 10, 8)
	if len(values) != 1 || err != nil || mib < 8 || mib > 16 {
		return nil, errors.New("supply --max-file-mib once with an integer from 8 to 16")
	}
	return recipereceipt.NewEffectBudget(int64(mib) << 20)
}

func readEffectRequest(in io.Reader) ([]byte, error) {
	// Allow the framing byte and probe one byte beyond it before stripping LF.
	raw, err := io.ReadAll(io.LimitReader(in, recipereceipt.MaxFileBytes+2))
	if err != nil {
		return nil, errors.New("assess-effects: cannot read stdin")
	}
	raw = bytes.TrimSuffix(raw, []byte("\n"))
	if len(raw) == 0 || len(raw) > recipereceipt.MaxFileBytes {
		return nil, errors.New("assess-effects: expected a nonempty request of at most 8 MiB")
	}
	return raw, nil
}

func runAssessEffects(cmd *cobra.Command, args []string) error {
	asJSON, _ := cmd.Flags().GetBool("json")
	if len(args) != 0 || !asJSON || !stdinIsPiped(cmd) {
		return errors.New("assess-effects: use --json with redirected stdin and no arguments")
	}
	budget, err := effectBudget(cmd)
	if err != nil {
		return err
	}
	root, found, err := barrierWorkspace(cmd, args)
	if err != nil || !found {
		return errors.New("assess-effects: cannot locate project root")
	}
	raw, err := readEffectRequest(cmd.InOrStdin())
	if err != nil {
		return err
	}
	selectors, err := cmd.Flags().GetStringArray("allow-unverified-supersedes")
	if err != nil {
		return err
	}
	if cmd.Flags().Changed("allow-unverified-supersedes") {
		// pflag decodes a single empty argument as an empty array.
		if len(selectors) == 0 {
			return errors.New("--allow-unverified-supersedes requires a nonempty landing:owner:predecessor selector")
		}
		if !cmd.Flags().Changed("max-total-mib") {
			return errors.New("--allow-unverified-supersedes requires --max-total-mib")
		}
	}
	if cmd.Flags().Changed("max-total-mib") {
		values, err := cmd.Flags().GetStringArray("max-total-mib")
		if err != nil || len(values) != 1 {
			return errors.New("supply --max-total-mib exactly once")
		}
		mib, err := strconv.ParseUint(values[0], 10, 16)
		if err != nil || mib < 64 || mib > 10240 {
			return errors.New("supply --max-total-mib as an integer from 64 to 10240")
		}
		d, err := bindingcorrect.DiagnoseEffectPlan(root, raw, budget.FileLimitBytes(), int64(mib)<<20, selectors...)
		if err != nil {
			return errors.New("assess-effects: diagnostic requires canonical standalone plan without variants, an accessible repository and pin, and at most 64 unique landing:owner:predecessor selectors")
		}
		out, err := json.Marshal(d)
		if err != nil {
			return err
		}
		return writeEffectReport(cmd, out, len(d.Contradicted) != 0 || len(d.Unknown) != 0)
	}
	out, err := bindingcorrect.ExchangeEffectWithBudget(root, raw, budget)
	if err != nil {
		return errors.New("assess-effects: invalid canonical request or inaccessible repository or pin")
	}
	var report bindingcorrect.EffectReport
	if json.Unmarshal(out, &report) != nil || report.Schema != bindingcorrect.EffectReportV1 {
		return errors.New("assess-effects: invalid exchange report")
	}
	return writeEffectReport(cmd, out, len(report.Contradicted) != 0 || len(report.Unknown) != 0)
}

func writeEffectReport(cmd *cobra.Command, out []byte, refused bool) error {
	out = append(out, '\n')
	if n, err := cmd.OutOrStdout().Write(out); err != nil || n != len(out) {
		return errors.New("assess-effects: cannot write report")
	}
	if refused {
		return &ExitCodeError{Code: 2, Message: "assess-effects: stage refused"}
	}
	return nil
}
