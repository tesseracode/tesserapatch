package cli

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"strconv"
	"strings"

	"github.com/spf13/cobra"

	"github.com/tesseracode/tesserapatch/internal/bindingcorrect"
	"github.com/tesseracode/tesserapatch/internal/recipereceipt"
)

func featurePatchCompareDecisionCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "compare-decision --json --pin COMMIT --decision-sha256 HEX --decision-length BYTES",
		Short: "Compare an independently selected binding decision (read-only)",
		Long: `Supply each selection once, independently of the package. Redirect four
canonical JSON records separated by LF: effect review, binding review,
decision (64 KiB each), then final binding check request (8 MiB plus
optional LF, then EOF). See docs/dependencies.md for field order.
Emit tpatch/decision-comparison/v1. Exit 0 only for match, 2 for refusal,
1 for usage or I/O errors. No evidence execution, authentication or approval.`,
		RunE: runCompareDecision,
	}
	cmd.SetFlagErrorFunc(func(*cobra.Command, error) error {
		return errors.New("compare-decision: invalid flags")
	})
	addEffectFileLimit(cmd)
	f := cmd.Flags()
	f.Bool("json", false, "Emit JSON (required)")
	f.StringArray("pin", nil, "Full lowercase commit ID (required)")
	f.StringArray("decision-sha256", nil, "Lowercase SHA256 of decision bytes without LF (required)")
	f.StringArray("decision-length", nil, "Positive decimal decision byte count without LF (required)")
	return cmd
}

func readDecisionInputs(in io.Reader) (bindingcorrect.EffectDecisionInputs, error) {
	var inputs bindingcorrect.EffectDecisionInputs
	const maxRecord = 64 << 10
	r := bufio.NewReaderSize(in, maxRecord+1)
	for _, dst := range []*[]byte{&inputs.EffectReview, &inputs.BindingReview, &inputs.Decision} {
		line, err := r.ReadSlice('\n')
		if err != nil || len(line) <= 1 || len(line) > maxRecord+1 {
			return bindingcorrect.EffectDecisionInputs{}, errors.New("compare-decision: expected three LF-delimited records of 1 to 65536 bytes")
		}
		*dst = bytes.Clone(line[:len(line)-1])
	}
	q, err := io.ReadAll(io.LimitReader(r, recipereceipt.MaxFileBytes+2))
	if err != nil {
		return bindingcorrect.EffectDecisionInputs{}, errors.New("compare-decision: cannot read stdin")
	}
	// The comparator owns the optional LF. Check framing without normalizing Q.
	body := bytes.TrimSuffix(q, []byte{'\n'})
	if len(body) == 0 || len(body) > recipereceipt.MaxFileBytes || bytes.ContainsRune(body, '\n') {
		return bindingcorrect.EffectDecisionInputs{}, errors.New("compare-decision: expected one final request of at most 8 MiB")
	}
	inputs.Request = q
	return inputs, nil
}

func runCompareDecision(cmd *cobra.Command, args []string) error {
	f := cmd.Flags()
	asJSON, _ := f.GetBool("json")
	if !asJSON || len(args) != 0 || !stdinIsPiped(cmd) {
		return errors.New("compare-decision: use --json with redirected stdin and no arguments")
	}
	one := func(name string) string {
		values, _ := f.GetStringArray(name)
		if len(values) != 1 {
			return ""
		}
		return values[0]
	}
	pin, sum := one("pin"), one("decision-sha256")
	length, err := strconv.ParseUint(one("decision-length"), 10, 64)
	const hex = "0123456789abcdef"
	if err != nil || length == 0 || (len(pin) != 40 && len(pin) != 64) || len(sum) != 64 ||
		strings.Trim(pin, hex) != "" || strings.Trim(sum, hex) != "" {
		return errors.New("compare-decision: supply one full --pin, --decision-sha256 and positive decimal --decision-length")
	}
	budget, err := effectBudget(cmd)
	if err != nil {
		return err
	}
	root, found, err := barrierWorkspace(cmd, args)
	if err != nil || !found {
		return errors.New("compare-decision: cannot locate project root")
	}
	inputs, err := readDecisionInputs(cmd.InOrStdin())
	if err != nil {
		return err
	}
	selected := recipereceipt.Digest{SHA256: sum, Length: length}
	return writeDecisionComparison(cmd.OutOrStdout(), bindingcorrect.CompareEffectDecisionWithBudget(root, pin, selected, inputs, budget))
}

func writeDecisionComparison(w io.Writer, result bindingcorrect.EffectDecisionResult) error {
	out, err := json.Marshal(struct {
		Schema string
		bindingcorrect.EffectDecisionResult
	}{"tpatch/decision-comparison/v1", result})
	if err != nil {
		return errors.New("compare-decision: cannot encode comparison")
	}
	out = append(out, '\n')
	if n, err := w.Write(out); err != nil || n != len(out) {
		return errors.New("compare-decision: cannot write comparison")
	}
	if result.Status != bindingcorrect.DecisionMatch {
		return &ExitCodeError{Code: 2, Message: "compare-decision: comparison refused"}
	}
	return nil
}
