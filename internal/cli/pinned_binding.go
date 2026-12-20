package cli

import (
	"encoding/json"
	"fmt"

	"github.com/spf13/cobra"
	"github.com/tesseracode/tesserapatch/internal/bindingcorrect"
)

func pinnedBindingCmd() *cobra.Command {
	var q bindingcorrect.PinnedRequest
	cmd := &cobra.Command{Use: "pinned-binding CHILD OLD-PARENT SUCCESSOR", Short: "Review one prospective hard-edge substitution at an immutable release pin", Args: cobra.ExactArgs(3),
		RunE: func(cmd *cobra.Command, args []string) error {
			q.Child, q.Old, q.Replacement = args[0], args[1], args[2]
			q.Path, _ = cmd.Flags().GetString("path")
			if cmd.Flags().Changed("accept") && q.Accept == "" {
				return fmt.Errorf("empty plan ID")
			}
			res, err := bindingcorrect.PinnedBinding(q)
			if err != nil {
				return err
			}
			return json.NewEncoder(cmd.OutOrStdout()).Encode(res)
		}}
	cmd.Flags().StringVar(&q.Pin, "pin", "", "Full commit ID; must equal HEAD")
	cmd.Flags().StringVar(&q.Statement, "statement", "", "Reviewed rationale for this substitution (stored in the receipt)")
	cmd.Flags().StringVar(&q.Accept, "accept", "", "Publish only this exact reproved plan ID")
	cmd.Flags().BoolVar(&q.Check, "check", false, "Require and independently reprove an already accepted receipt")
	cmd.MarkFlagsMutuallyExclusive("check", "accept")
	return cmd
}
