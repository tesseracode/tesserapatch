package cli

import (
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strconv"

	"github.com/spf13/cobra"

	"github.com/tesseracode/tesserapatch/internal/store"
	"github.com/tesseracode/tesserapatch/internal/workflow"
)

// verifyCmd implements `tpatch verify <slug>` — the freshness-overlay
// design (ADR-013 / PRD-verify-freshness §4.1 + §9).
//
// Flags: <slug>, --json, --quiet, --no-write, --path, and --all. The
// `--shadow` flag remains explicitly rejected by the design. ADR-013
// Amendment 6 adds six historical-closure options: --closure-walk-limit,
// --closure-footprint-limit, --closure-touching-limit,
// --closure-explaining-paths-limit, --closure-start <member>=<commit> and
// --closure-allow-upstream-merged. A run with any of them given is an
// option run: it requires --no-write, stores nothing, and reports schema
// 1.5 (aggregate 1.1) with `closure_options`.
//
// Behaviour:
//   - Runs all eleven checks (V0-V10) as real checks: status_loaded,
//     intent_files_present, recipe_parses, recipe_op_targets_resolve,
//     dep_metadata_valid, satisfied_by_reachable,
//     dependency_gate_satisfied, recipe_replay_clean,
//     post_apply_patch_replay_clean, reconcile_outcome_consistent, and
//     write_file_preimage_fresh. Individual checks may still report
//     skipped when their documented preconditions are absent. Slice A
//     shipped V0-V2 first; Slice C added V3-V9; Wave β rev-1 added V10.
//   - On `--json`, emits the full report (all 11 checks) on stdout. The
//     persisted `Verify` record carries only the trimmed field set
//     (Reviewer Note 1, M15-W3 APPROVED WITH NOTES at 3c122aa).
//   - `--no-write` runs every check but does NOT persist. Useful for
//     harness dry-runs.
//   - `--quiet` suppresses the human per-check output. Combined with
//     `--json` only the JSON report is emitted.
//
// Exit code contract (PRD-verify-freshness §6 Q7 + §5):
//   - 0  — verdict passed; freshness recorded.
//   - 2  — every verify failure mode: verdict failed, refused pre-apply
//     state, V0 abort (status.json unreadable), missing slug, and
//     running verify outside a tpatch workspace.
//   - 1  — reserved for generic CLI errors (cobra usage, malformed flag),
//     including every malformed, out-of-range or repeated --closure-*
//     value, rejected while flags are parsed.
//   - 2  — also, before the store opens and before any Git process:
//     --closure-start with --all, and any --closure-* option without
//     --no-write; after the store opens: a --closure-start member that
//     is not a recorded feature.
//
// All exit-2 paths route through *ExitCodeError so cli.Execute() can
// surface the right OS exit code; only truly generic errors fall through
// to the legacy exit-1 collapse.
func verifyCmd() *cobra.Command {
	// closureFlags is this build's Amendment 6 flag set; RunE reads it.
	var closureFlags *closureFlagSet
	cmd := &cobra.Command{
		Use:   "verify <slug>",
		Short: "Run integrity checks against a feature's recipe and dependencies (freshness overlay)",
		Long: `tpatch verify runs static dependency checks and dynamic
recipe/patch replay checks against a feature, then writes a
freshness-overlay record to status.json. V0-V10 all execute as real checks
(status_loaded through write_file_preimage_fresh); individual checks
may still report skipped when their documented preconditions are absent.
The lifecycle state is never mutated — verify is a freshness overlay, not
a state transition (ADR-013 D1).

When a feature has been landed (its four-trailer block is reachable from
HEAD), verification is dual-anchor: the recipe and patch are replayed at
the landing baseline, and the canonical patch is separately asserted to
still be materialized at HEAD through an isolated index that never reads
the working tree or the real index. Verify is offline and requires
git >= 2.36.

Historical-closure options (ADR-013 Amendment 6) are for a
human-requested investigation of a hard parent whose drift historical
closure could not explain under the default bounds. They require
--no-write and never store a verdict; the report carries schema 1.5 and
a closure_options object with every effective value. Limits
(--closure-walk-limit up to 65536, --closure-footprint-limit up to 4096,
--closure-touching-limit up to 256, --closure-explaining-paths-limit up
to 4096) take a decimal integer from 1 to the ceiling.
--closure-start <member>=<commit> (repeatable, once per member, not with
--all) starts the walk at another exact landing of that member, given
as a full object ID. --closure-allow-upstream-merged (use =false to turn
it off explicitly) lets a feature in state upstream_merged with a
confirmed retirement explain a commit. No option skips history: every
commit is still proven or refused.`,
		// `--all` flips the slug from required to forbidden, which Cobra
		// cannot express natively. The whole invocation grammar runs as
		// argument validation, so Cobra applies it before the A7.3
		// dispatch barrier: an invocation that could not read the
		// workspace refuses under its released diagnostic, and the
		// barrier gates only otherwise valid calls (Amendment 6 D63).
		Args: func(cmd *cobra.Command, args []string) error {
			return verifyInvocationError(cmd, args, closureFlags.options())
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			cmd.SilenceUsage = true
			cmd.SilenceErrors = true

			all, _ := cmd.Flags().GetBool("all")
			asJSON, _ := cmd.Flags().GetBool("json")
			quiet, _ := cmd.Flags().GetBool("quiet")
			noWrite, _ := cmd.Flags().GetBool("no-write")

			closure := closureFlags.options()
			if err := verifyInvocationError(cmd, args, closure); err != nil {
				return err
			}

			s, err := openStoreFromCmd(cmd)
			if err != nil {
				// Verify could not even open the workspace — covers
				// non-tpatch directory and missing-slug-as-store-error
				// cases. PRD §5 binds both to exit 2.
				return &ExitCodeError{Code: 2, Message: fmt.Sprintf("verify aborted: %v", err)}
			}
			// D61 step 5: every start member is a recorded feature (a
			// stat only), checked in member order.
			for _, st := range closure.WalkStarts {
				if !s.FeatureExists(st.Member) {
					return &ExitCodeError{Code: 2, Message: "verify aborted: --closure-start names unknown feature " + st.Member}
				}
			}
			opts := workflow.VerifyOptions{NoWrite: noWrite, Closure: closure}

			if all {
				return runVerifyAll(cmd, s, opts, asJSON, quiet)
			}

			slug := args[0]
			report, runErr := workflow.RunVerify(s, slug, opts)
			if report == nil {
				// RunVerify bailed before producing any report (e.g.
				// empty-slug guard). PRD §5 maps every verify failure
				// mode to exit 2.
				return &ExitCodeError{Code: 2, Message: fmt.Sprintf("verify aborted: %v", runErr)}
			}

			out := cmd.OutOrStdout()
			errOut := cmd.ErrOrStderr()

			if asJSON {
				if err := report.WriteJSONReport(out); err != nil {
					return err
				}
				if !quiet {
					report.WriteHumanReport(errOut)
				}
			} else if !quiet {
				report.WriteHumanReport(out)
			} else {
				// --quiet without --json: just the verdict line, then the
				// option run's closure options line (Amendment 6 D58).
				fmt.Fprintf(out, "verify %s — %s\n", report.Slug, report.Verdict)
				if report.ClosureOptions != nil {
					fmt.Fprintln(out, report.ClosureOptions.HumanLine())
				}
			}

			// Refusal (pre-apply lifecycle) — surface exit 2 via the
			// typed error. RunVerify did NOT persist a record on this
			// path (PRD §3.4.5 + §5).
			if workflow.IsRefused(runErr) {
				return &ExitCodeError{Code: 2, Message: runErr.Error()}
			}
			if runErr != nil {
				// V0 abort and friends (e.g. missing slug surfacing as
				// LoadFeatureStatus failure). PRD §5 binds these to
				// exit 2 — the report has already been rendered above.
				return &ExitCodeError{Code: 2, Message: runErr.Error()}
			}
			if report.ExitCode != 0 {
				// Verdict-failed — surface exit 2 via the typed error
				// (PRD §6 Q7) without leaking a noisy message; the
				// report is the diagnostic.
				return &ExitCodeError{
					Code:    report.ExitCode,
					Message: fmt.Sprintf("verify failed (%d check(s) did not pass)", countFailedBlockers(report)),
				}
			}
			return nil
		},
	}
	cmd.Flags().Bool("json", false, "Emit the full structured report on stdout")
	cmd.Flags().Bool("quiet", false, "Suppress the per-check human output")
	cmd.Flags().Bool("no-write", false, "Run all checks but do not persist the Verify record (harness dry-run)")
	cmd.Flags().Bool("all", false, "Run verify across every tracked feature in topological order (Slice D, PRD §9)")
	closureFlags = registerClosureFlags(cmd)
	return cmd
}

// closureFlagSet holds the six Amendment 6 flag values of one command
// build. Each value enforces its grammar in Set, so a bad value fails
// while flags are parsed (exit 1), before RunE.
type closureFlagSet struct {
	walk, footprint, touching, xpaths *closureLimitValue
	allowUM                           *closureStrictBoolValue
	starts                            *closureStartValue
}

func registerClosureFlags(cmd *cobra.Command) *closureFlagSet {
	f := &closureFlagSet{
		walk:      &closureLimitValue{dflt: 1024, ceiling: workflow.ClosureWalkLimitCeiling},
		footprint: &closureLimitValue{dflt: 512, ceiling: workflow.ClosureFootprintLimitCeiling},
		touching:  &closureLimitValue{dflt: 32, ceiling: workflow.ClosureTouchingLimitCeiling},
		xpaths:    &closureLimitValue{dflt: 512, ceiling: workflow.ClosureExplainingPathsLimitCeiling},
		allowUM:   &closureStrictBoolValue{},
		starts:    &closureStartValue{},
	}
	fl := cmd.Flags()
	fl.Var(f.walk, workflow.ClosureWalkLimitFlag, "Historical-closure walk limit, 1-65536 (option run: requires --no-write)")
	fl.Var(f.footprint, workflow.ClosureFootprintLimitFlag, "Historical-closure footprint path limit, 1-4096 (option run: requires --no-write)")
	fl.Var(f.touching, workflow.ClosureTouchingLimitFlag, "Historical-closure touching-commit limit, 1-256 (option run: requires --no-write)")
	fl.Var(f.xpaths, workflow.ClosureExplainingPathsLimitFlag, "Historical-closure explaining-patch path limit, 1-4096 (option run: requires --no-write)")
	fl.Var(f.starts, workflow.ClosureStartFlag, "Start the historical-closure walk of <member> at its exact landing <commit> (full object ID); repeatable, once per member, not with --all (option run: requires --no-write)")
	b := fl.VarPF(f.allowUM, workflow.ClosureAllowUpstreamMergedFlag, "", "Let a feature in state upstream_merged with a confirmed retirement explain a commit; use =false to set it off explicitly (option run: requires --no-write)")
	b.NoOptDefVal = "true"
	return f
}

// options returns the given options; a field is set only when its flag
// was given (pflag's "changed"), whatever its value.
func (f *closureFlagSet) options() workflow.ClosureOptions {
	var o workflow.ClosureOptions
	if f == nil {
		return o
	}
	o.WalkLimit, o.FootprintLimit, o.TouchingLimit, o.ExplainingPathsLimit = f.walk.n, f.footprint.n, f.touching.n, f.xpaths.n
	o.AllowUpstreamMerged, o.AllowUpstreamMergedGiven = f.allowUM.v, f.allowUM.set
	members := make([]string, 0, len(f.starts.m))
	for m := range f.starts.m {
		members = append(members, m)
	}
	sort.Strings(members)
	for _, m := range members {
		o.WalkStarts = append(o.WalkStarts, workflow.ClosureWalkStart{Member: m, Commit: f.starts.m[m]})
	}
	return o
}

// verifyInvocationError is verify's released invocation grammar: the
// Slice D slug shape, then the Amendment 6 D61 start-with-all and D63
// no-write checks. It reads only flags and arguments, so no store,
// lane or Git process is involved.
func verifyInvocationError(cmd *cobra.Command, args []string, closure workflow.ClosureOptions) error {
	all, _ := cmd.Flags().GetBool("all")
	noWrite, _ := cmd.Flags().GetBool("no-write")
	if all {
		if len(args) != 0 {
			return &ExitCodeError{Code: 2, Message: "verify --all takes no slug argument"}
		}
	} else if len(args) != 1 {
		return &ExitCodeError{Code: 2, Message: "verify requires exactly one slug (or pass --all)"}
	}
	if all && len(closure.WalkStarts) != 0 {
		return &ExitCodeError{Code: 2, Message: workflow.ClosureStartWithAllMessage}
	}
	if closure.Given() && !noWrite {
		return &ExitCodeError{Code: 2, Message: workflow.ClosureNoWriteMessage}
	}
	return nil
}

var errClosureRepeated = errors.New("may be given at most once")

// closureLimitValue is a D59 limit: strict grammar, a ceiling, given once.
type closureLimitValue struct {
	dflt, ceiling, n int
}

func (v *closureLimitValue) String() string {
	if v.n != 0 {
		return strconv.Itoa(v.n)
	}
	return strconv.Itoa(v.dflt)
}

func (v *closureLimitValue) Set(s string) error {
	if v.n != 0 {
		return errClosureRepeated
	}
	n, err := workflow.ParseClosureLimit(s, v.ceiling)
	if err != nil {
		return err
	}
	v.n = n
	return nil
}

func (v *closureLimitValue) Type() string { return "int" }

// closureStrictBoolValue accepts only "true" (also the bare form) and
// "false", once.
type closureStrictBoolValue struct {
	v, set bool
}

func (v *closureStrictBoolValue) String() string { return strconv.FormatBool(v.v) }

func (v *closureStrictBoolValue) Set(s string) error {
	if v.set {
		return errClosureRepeated
	}
	switch s {
	case "true":
		v.v = true
	case "false":
		v.v = false
	default:
		return errors.New("must be true or false (use --closure-allow-upstream-merged=false)")
	}
	v.set = true
	return nil
}

func (v *closureStrictBoolValue) Type() string { return "bool" }

// closureStartValue is D61's repeatable <member>=<commit>, once per member.
type closureStartValue struct {
	m map[string]string
}

func (v *closureStartValue) String() string { return "" }

func (v *closureStartValue) Set(s string) error {
	st, err := workflow.ParseClosureWalkStart(s)
	if err != nil {
		return err
	}
	if _, dup := v.m[st.Member]; dup {
		return fmt.Errorf("member %s is named more than once", st.Member)
	}
	if v.m == nil {
		v.m = map[string]string{}
	}
	v.m[st.Member] = st.Commit
	return nil
}

func (v *closureStartValue) Type() string { return "member=commit" }

// runVerifyAll dispatches `tpatch verify --all`. Reuses the unchanged
// `workflow.RunVerify` per feature; pre-apply features are skipped at
// their topo position (PRD Q2 + CURRENT.md "deterministic and ordered
// first in topo"). Exit 2 if ANY feature fails or errors; pre-apply
// skips on their own do not flip the exit code.
func runVerifyAll(cmd *cobra.Command, s *store.Store, opts workflow.VerifyOptions, asJSON, quiet bool) error {
	report, err := workflow.RunVerifyAll(s, opts)
	if err != nil {
		return &ExitCodeError{Code: 2, Message: fmt.Sprintf("verify --all aborted: %v", err)}
	}
	out := cmd.OutOrStdout()
	errOut := cmd.ErrOrStderr()

	if asJSON {
		enc := json.NewEncoder(out)
		enc.SetIndent("", "  ")
		if encErr := enc.Encode(report); encErr != nil {
			return encErr
		}
		if !quiet {
			report.WriteHumanAggregate(errOut)
		}
	} else if !quiet {
		report.WriteHumanAggregate(out)
	} else {
		// --quiet without --json: just the summary footer, then the
		// option run's closure options line (Amendment 6 D58).
		fmt.Fprintf(out, "verify --all: %d passed, %d failed, %d skipped, %d error\n",
			report.Summary.Passed, report.Summary.Failed, report.Summary.Skipped, report.Summary.Error)
		if report.ClosureOptions != nil {
			fmt.Fprintln(out, report.ClosureOptions.HumanLine())
		}
	}

	if report.HasFailures() {
		return &ExitCodeError{
			Code:    2,
			Message: fmt.Sprintf("verify --all: %d failed, %d error", report.Summary.Failed, report.Summary.Error),
		}
	}
	return nil
}

func countFailedBlockers(report *workflow.VerifyReport) int {
	n := 0
	for _, c := range report.Checks {
		if c.Skipped || c.Passed {
			continue
		}
		if c.Severity == workflow.SeverityBlock || c.Severity == workflow.SeverityBlockAbort {
			n++
		}
	}
	return n
}
