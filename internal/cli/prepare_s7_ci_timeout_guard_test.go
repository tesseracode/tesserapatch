package cli

import (
	"errors"
	"fmt"
	"go/ast"
	"go/build"
	"go/parser"
	"go/token"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"testing"
)

type s7CITimeoutStep struct {
	job             string
	name            string
	condition       string
	continueOnError string
	shell           string
	environment     map[string]string
	inputs          map[string]string
	keys            map[string]int
	run             string
	runStyle        string
	uses            string
}

const (
	s7CISplitPattern               = `^Test(S6[A-Z].*|S7[A-Z].*|AVP.*|A5.*|[B-HJ-R].*)$`
	s7CIAVPPattern                 = `^TestAVP.*$`
	s7CIS6Pattern                  = `^TestS6[A-Z].*$`
	s7CIS7EarlyPattern             = `^TestS7A[A-O].*$`
	s7CIS7APPattern                = `^TestS7AP.*$`
	s7CIS7AQPattern                = `^TestS7AQ.*$`
	s7CIS7ASPattern                = `^TestS7AS.*$`
	s7CIS7ATPattern                = `^TestS7AT.*$`
	s7CIS7AUPattern                = `^TestS7AU.*$`
	s7CIS7AVPattern                = `^TestS7AV.*$`
	s7CIS7AWPattern                = `^TestS7AW.*$`
	s7CIS7AXPattern                = `^TestS7AX.*$`
	s7CIS7OtherPattern             = `^TestS7(A([YZ]|[^A-Z]|$)|[B-Z]).*$`
	s7CIA5Pattern                  = `^TestA5.*$`
	s7CIBHPattern                  = `^Test[B-H].*$`
	s7CIJQPattern                  = `^Test[J-Q].*$`
	s7CIRPattern                   = `^TestR.*$`
	s7CIARPartitionPattern         = `^(TestS7AR.*|TestS7Observed(AMThroughAO|AP|AQ|AR(Core|Purge|Claims)|AS|AT|AU|AV|AW|AX)RegistrationAuthority)$`
	s7CIAMThroughAOObserverPattern = `^TestS7ObservedAMThroughAORegistrationAuthority$`
	s7CIAPObserverPattern          = `^TestS7ObservedAPRegistrationAuthority$`
	s7CIAQObserverPattern          = `^TestS7ObservedAQRegistrationAuthority$`
	s7CIARLegacyPattern            = `^TestS7ARRev(11|12|13|14|15).*$`
	s7CIARLegacyMidPattern         = `^TestS7ARRev16.*$`
	s7CIARRev17Pattern             = `^TestS7ARRev17.*$`
	s7CIARRev18Pattern             = `^TestS7ARRev18.*$`
	s7CIARLegacyLatePattern        = `^TestS7ARRev(19|20).*$`
	s7CIARCurrentPattern           = `^TestS7ARRev(21|23|24).*$`
	s7CIARCurrentLatePattern       = `^TestS7ARRev(25|26|27).*$`
	s7CIARCorePattern              = `^TestS7AR(ExitSixRouteGuard|PrepareGrammarGuard|DivergenceContracts|AbandonContracts|ArchiveControlContracts|CoverageLedger|CoverageLedgerRejectsEmptyTarget)$`
	s7CIARAbandonPattern           = `^TestS7ARAbandonGateTableGuard$`
	s7CIARPurgePattern             = `^TestS7ARPurgeProgressGuard$`
	s7CIARPermanentPattern         = `^TestS7ARPermanentBlockClaimsGuard$`
	s7CIARCoreObserverPattern      = `^TestS7ObservedARCoreRegistrationAuthority$`
	s7CIARPurgeObserverPattern     = `^TestS7ObservedARPurgeRegistrationAuthority$`
	s7CIARClaimsObserverPattern    = `^TestS7ObservedARClaimsRegistrationAuthority$`
	s7CIASObserverPattern          = `^TestS7ObservedASRegistrationAuthority$`
	s7CIATObserverPattern          = `^TestS7ObservedATRegistrationAuthority$`
	s7CIAUObserverPattern          = `^TestS7ObservedAURegistrationAuthority$`
	s7CIAVObserverPattern          = `^TestS7ObservedAVRegistrationAuthority$`
	s7CIAWObserverPattern          = `^TestS7ObservedAWRegistrationAuthority$`
	s7CIAXObserverPattern          = `^TestS7ObservedAXRegistrationAuthority$`
	s7CINonWindowsFullCommand      = `go test ./... -count=1 -timeout 40m -skip '` + s7CISplitPattern + `'`
	s7CIGenericCommandPrefix       = `go test ./... -count=1 -timeout 40m -run '`
	s7CINonWindowsAVPCommand       = s7CIGenericCommandPrefix + s7CIAVPPattern + "'"
	s7CINonWindowsA5Command        = s7CIGenericCommandPrefix + s7CIA5Pattern + "'"
	s7CIGenericTestScript          = s7CINonWindowsAVPCommand + "\n" +
		s7CIGenericCommandPrefix + s7CIS6Pattern + "'\n" +
		s7CIGenericCommandPrefix + s7CIS7EarlyPattern + "'\n" +
		s7CIGenericCommandPrefix + s7CIS7APPattern + "'\n" +
		s7CIGenericCommandPrefix + s7CIS7AQPattern + "'\n" +
		s7CIGenericCommandPrefix + s7CIS7ASPattern + "'\n" +
		s7CIGenericCommandPrefix + s7CIS7ATPattern + "'\n" +
		s7CIGenericCommandPrefix + s7CIS7AUPattern + "'\n" +
		s7CIGenericCommandPrefix + s7CIS7AVPattern + "'\n" +
		s7CIGenericCommandPrefix + s7CIS7AWPattern + "'\n" +
		s7CIGenericCommandPrefix + s7CIS7AXPattern + "'\n" +
		s7CIGenericCommandPrefix + s7CIS7OtherPattern + "' -skip '" + s7CIARPartitionPattern + "'\n" +
		s7CINonWindowsA5Command + "\n" +
		s7CIGenericCommandPrefix + s7CIBHPattern + "'\n" +
		s7CIGenericCommandPrefix + s7CIJQPattern + "'\n" +
		s7CIGenericCommandPrefix + s7CIRPattern + "'"
	s7CINonWindowsAMThroughAOObserverCommand = `go test ./internal/cli -count=1 -timeout 40m -run '` + s7CIAMThroughAOObserverPattern + `'`
	s7CINonWindowsAPObserverCommand          = `go test ./internal/cli -count=1 -timeout 40m -run '` + s7CIAPObserverPattern + `'`
	s7CINonWindowsAQObserverCommand          = `go test ./internal/cli -count=1 -timeout 40m -run '` + s7CIAQObserverPattern + `'`
	s7CINonWindowsARLegacyCommand            = `go test ./internal/cli -count=1 -timeout 40m -run '` + s7CIARLegacyPattern + `'`
	s7CINonWindowsARLegacyMidCommand         = `go test ./internal/cli -count=1 -timeout 40m -run '` + s7CIARLegacyMidPattern + `'`
	s7CINonWindowsARRev17Command             = `go test ./internal/cli -count=1 -timeout 40m -run '` + s7CIARRev17Pattern + `'`
	s7CINonWindowsARRev18Command             = `go test ./internal/cli -count=1 -timeout 40m -run '` + s7CIARRev18Pattern + `'`
	s7CINonWindowsARLegacyLateCommand        = `go test ./internal/cli -count=1 -timeout 40m -run '` + s7CIARLegacyLatePattern + `'`
	s7CINonWindowsARCurrentCommand           = `go test ./internal/cli -count=1 -timeout 40m -run '` + s7CIARCurrentPattern + `'`
	s7CINonWindowsARCurrentLateCommand       = `go test ./internal/cli -count=1 -timeout 40m -run '` + s7CIARCurrentLatePattern + `'`
	s7CINonWindowsARCoreCommand              = `go test ./internal/cli -count=1 -timeout 40m -run '` + s7CIARCorePattern + `'`
	s7CINonWindowsARAbandonCommand           = `go test ./internal/cli -count=1 -timeout 40m -run '` + s7CIARAbandonPattern + `'`
	s7CINonWindowsARPurgeCommand             = `go test ./internal/cli -count=1 -timeout 40m -run '` + s7CIARPurgePattern + `'`
	s7CINonWindowsARPermanentCommand         = `go test ./internal/cli -count=1 -timeout 40m -run '` + s7CIARPermanentPattern + `'`
	s7CINonWindowsARCoreObserverCommand      = `go test ./internal/cli -count=1 -timeout 40m -run '` + s7CIARCoreObserverPattern + `'`
	s7CINonWindowsARPurgeObserverCommand     = `go test ./internal/cli -count=1 -timeout 40m -run '` + s7CIARPurgeObserverPattern + `'`
	s7CINonWindowsARClaimsObserverCommand    = `go test ./internal/cli -count=1 -timeout 40m -run '` + s7CIARClaimsObserverPattern + `'`
	s7CINonWindowsASObserverCommand          = `go test ./internal/cli -count=1 -timeout 40m -run '` + s7CIASObserverPattern + `'`
	s7CINonWindowsATObserverCommand          = `go test ./internal/cli -count=1 -timeout 40m -run '` + s7CIATObserverPattern + `'`
	s7CINonWindowsAUObserverCommand          = `go test ./internal/cli -count=1 -timeout 40m -run '` + s7CIAUObserverPattern + `'`
	s7CINonWindowsAVObserverCommand          = `go test ./internal/cli -count=1 -timeout 40m -run '` + s7CIAVObserverPattern + `'`
	s7CINonWindowsAWObserverCommand          = `go test ./internal/cli -count=1 -timeout 40m -run '` + s7CIAWObserverPattern + `'`
	s7CINonWindowsAXObserverCommand          = `go test ./internal/cli -count=1 -timeout 40m -run '` + s7CIAXObserverPattern + `'`
	s7CINonWindowsTestScript                 = "set -euo pipefail\n" +
		s7CINonWindowsFullCommand + "\n" +
		s7CIGenericTestScript + "\n" +
		s7CINonWindowsARLegacyCommand + "\n" +
		s7CINonWindowsARLegacyMidCommand + "\n" +
		s7CINonWindowsARRev17Command + "\n" +
		s7CINonWindowsARRev18Command + "\n" +
		s7CINonWindowsARLegacyLateCommand + "\n" +
		s7CINonWindowsARCurrentCommand + "\n" +
		s7CINonWindowsARCurrentLateCommand + "\n" +
		s7CINonWindowsARCoreCommand + "\n" +
		s7CINonWindowsARAbandonCommand + "\n" +
		s7CINonWindowsARPurgeCommand + "\n" +
		s7CINonWindowsARPermanentCommand
	s7CIObserverTestScript = "set -euo pipefail\n" +
		s7CINonWindowsARCoreObserverCommand + "\n" +
		s7CINonWindowsARPurgeObserverCommand + "\n" +
		s7CINonWindowsARClaimsObserverCommand + "\n" +
		s7CINonWindowsAMThroughAOObserverCommand + "\n" +
		s7CINonWindowsAPObserverCommand + "\n" +
		s7CINonWindowsAQObserverCommand + "\n" +
		s7CINonWindowsASObserverCommand + "\n" +
		s7CINonWindowsATObserverCommand + "\n" +
		s7CINonWindowsAUObserverCommand + "\n" +
		s7CINonWindowsAVObserverCommand + "\n" +
		s7CINonWindowsAWObserverCommand + "\n" +
		s7CINonWindowsAXObserverCommand
	// U16-118: the GH #17 inventory skips only the duplicate top-level
	// TestA5Windows, which the blocking A3 Windows step already runs.
	s7CIWindowsFullSuiteCommand = `go test ./... -count=1 -timeout 40m -skip '^TestA5Windows$'`
)

func TestS7WaveCloseShardParity(t *testing.T) {
	root := avpRepoRoot(t)
	makefileBytes, err := os.ReadFile(filepath.Join(root, "Makefile"))
	if err != nil {
		t.Fatal(err)
	}
	makefile := string(makefileBytes)
	scriptBytes, err := os.ReadFile(filepath.Join(root, "scripts", "wave-close-test-shards.sh"))
	if err != nil {
		t.Fatal(err)
	}
	script := string(scriptBytes)
	if err := validateS7WaveCloseShardParity(makefile, script); err != nil {
		t.Fatal(err)
	}
	workflow, err := os.ReadFile(filepath.Join(root, ".github", "workflows", "ci.yml"))
	if err != nil {
		t.Fatal(err)
	}
	for _, pattern := range []string{s7CIBHPattern, s7CIJQPattern, s7CIRPattern} {
		command := s7CIGenericCommandPrefix + pattern + "'"
		for _, replacement := range []string{"", command + "\n" + command,
			strings.Replace(command, "./...", "./internal/cli", 1),
			strings.Replace(command, ".*", ".+", 1),
			strings.Replace(command, "40m", "60m", 1)} {
			hosted := strings.Replace(string(workflow), command, strings.ReplaceAll(replacement, "\n", "\n          "), 1)
			serial := strings.Replace(script, strings.Replace(command, "go test ", "go test -p=1 ", 1),
				strings.ReplaceAll(replacement, "go test ", "go test -p=1 "), 1)
			if validateS7CIFullSuiteTimeouts(hosted) == nil || validateS7WaveCloseShardParity(makefile, serial) == nil {
				t.Fatalf("accepted mutation of %s to %q", pattern, replacement)
			}
		}
	}
	for _, fixture := range []struct {
		name           string
		mutateMakefile func(string) string
		mutateScript   func(string) string
	}{
		{
			name: "merged-s6-narrowed",
			mutateScript: func(body string) string {
				return strings.Replace(body, s7CIS6Pattern, "^TestS6[A-F].*$", 1)
			},
		},
		{
			name: "merged-s6-cli-only",
			mutateScript: func(body string) string {
				command := "go test -p=1 ./... -count=1 -timeout 40m -run '" + s7CIS6Pattern + "'"
				return strings.Replace(body, command, strings.Replace(command, "./...", "./internal/cli", 1), 1)
			},
		},
		{
			name: "a5-split-removed",
			mutateScript: func(body string) string {
				return strings.Replace(body, strings.Replace(s7CINonWindowsA5Command, "go test ", "go test -p=1 ", 1)+"\n", "", 1)
			},
		},
		{
			name: "a5-split-workflow-only",
			mutateScript: func(body string) string {
				command := strings.Replace(s7CINonWindowsA5Command, "go test ", "go test -p=1 ", 1)
				return strings.Replace(body, command, strings.Replace(command, "./...", "./internal/workflow", 1), 1)
			},
		},
		{
			name: "a5-split-narrowed",
			mutateScript: func(body string) string {
				return strings.Replace(body, "-run '"+s7CIA5Pattern+"'", "-run '^TestA5Windows$'", 1)
			},
		},
		{
			name: "shard-1-skip-keeps-a5",
			mutateScript: func(body string) string {
				return strings.Replace(body, "|AVP.*|A5.*|[B-HJ-R].*)$'", "|AVP.*|[B-HJ-R].*)$'", 1)
			},
		},
		{
			name: "observer-removed",
			mutateScript: func(body string) string {
				return strings.Replace(
					body,
					strings.Replace(s7CINonWindowsAXObserverCommand, "go test ", "go test -p=1 ", 1)+"\n",
					"",
					1,
				)
			},
		},
		{
			name: "shards-reordered",
			mutateScript: func(body string) string {
				first := strings.Replace(s7CINonWindowsFullCommand, "go test ", "go test -p=1 ", 1) + "\n"
				second := strings.Replace(s7CINonWindowsAVPCommand, "go test ", "go test -p=1 ", 1) + "\n"
				return strings.Replace(body, first+second, second+first, 1)
			},
		},
		{
			name: "timeout-narrowed",
			mutateScript: func(body string) string {
				return strings.Replace(body, "-timeout 40m", "-timeout 20m", 1)
			},
		},
		{
			name: "ambient-goflags-restored",
			mutateScript: func(body string) string {
				return strings.Replace(body, "GOFLAGS=\n", "GOFLAGS=-list=.\n", 1)
			},
		},
		{
			name: "goenv-restored",
			mutateScript: func(body string) string {
				return strings.Replace(body, "GOENV=off\n", "GOENV=\n", 1)
			},
		},
		{
			name: "package-serialization-removed",
			mutateScript: func(body string) string {
				return strings.Replace(body, "go test -p=1 ", "go test ", 1)
			},
		},
		{
			name: "gate-bypasses-script",
			mutateMakefile: func(body string) string {
				return strings.Replace(
					body,
					"set -- sh scripts/wave-close-test-shards.sh; \\",
					"set -- go test -count=1 ./...; \\",
					1,
				)
			},
		},
		{
			name: "gate-ignores-shard-status",
			mutateMakefile: func(body string) string {
				return strings.Replace(body, "if out=$$(\"$$@\" 2>&1); then", "if out=$$(\"$$@\" 2>&1) || true; then", 1)
			},
		},
		{
			name:           "check-8-moved-to-sibling-target",
			mutateMakefile: s7WaveCloseCheck8Moved,
		},
		{
			name: "lanes-off-by-default",
			mutateMakefile: func(body string) string {
				return strings.Replace(body, "\nWAVE_CLOSE_TEST_LANES ?= 2\n", "\nWAVE_CLOSE_TEST_LANES ?=\n", 1)
			},
		},
		{
			name: "serial-by-default",
			mutateMakefile: func(body string) string {
				return strings.Replace(body, "\nWAVE_CLOSE_TEST_LANES ?= 2\n", "\nWAVE_CLOSE_TEST_LANES ?= 0\n", 1)
			},
		},
		{
			name: "serial-forced-by-second-assignment",
			mutateMakefile: func(body string) string {
				return body + "\nexport WAVE_CLOSE_TEST_LANES = 0\n"
			},
		},
		{
			name: "serial-escape-renamed",
			mutateMakefile: func(body string) string {
				return strings.Replace(body, "\"$$WAVE_CLOSE_TEST_LANES\" = 0 ]; then", "\"$$WAVE_CLOSE_TEST_LANES\" = serial ]; then", 1)
			},
		},
		{
			name: "empty-escape-dropped",
			mutateMakefile: func(body string) string {
				return strings.Replace(body, "[ -z \"$$WAVE_CLOSE_TEST_LANES\" ] || ", "", 1)
			},
		},
		{
			name: "switch-unexported",
			mutateMakefile: func(body string) string {
				return strings.Replace(body, "\nexport WAVE_CLOSE_TEST_LANES\n", "\nunexport WAVE_CLOSE_TEST_LANES\n", 1)
			},
		},
		{
			name: "switch-interpolated-in-another-recipe",
			mutateMakefile: func(body string) string {
				return strings.Replace(body, "\t@sh scripts/wave-close-test-shards.sh\n", "\t@echo \"$(WAVE_CLOSE_TEST_LANES)\" >/dev/null; sh scripts/wave-close-test-shards.sh\n", 1)
			},
		},
		{
			name: "mode-banner-dropped",
			mutateMakefile: func(body string) string {
				return strings.Replace(body, "\techo \"  ($$mode: WAVE_CLOSE_TEST_LANES=$$WAVE_CLOSE_TEST_LANES)\"; \\\n", "", 1)
			},
		},
		{
			name: "lane-runner-replaced",
			mutateMakefile: func(body string) string {
				return strings.Replace(body, s7WaveCloseLaneCall, "sh scripts/other-lanes.sh", 1)
			},
		},
		{
			name: "script-removed-from-untracked-sentinel",
			mutateMakefile: func(body string) string {
				return strings.Replace(body, " 'scripts/**'", "", 1)
			},
		},
	} {
		t.Run(fixture.name, func(t *testing.T) {
			mutatedMakefile := makefile
			if fixture.mutateMakefile != nil {
				mutatedMakefile = fixture.mutateMakefile(mutatedMakefile)
			}
			mutatedScript := script
			if fixture.mutateScript != nil {
				mutatedScript = fixture.mutateScript(mutatedScript)
			}
			if mutatedMakefile == makefile && mutatedScript == script {
				t.Fatal("mutation changed nothing")
			}
			if err := validateS7WaveCloseShardParity(mutatedMakefile, mutatedScript); err == nil {
				t.Fatal("wave-close shard parity accepted wrong input")
			}
		})
	}
	for _, redefinition := range s7WaveCloseCheckRedefinitions {
		t.Run(redefinition.name, func(t *testing.T) {
			if validateS7WaveCloseShardParity(makefile+redefinition.text, script) == nil {
				t.Fatal("wave-close shard parity accepted a redefined wave-close-check")
			}
		})
	}
}

func validateS7WaveCloseShardParity(makefile, script string) error {
	const environment = "#!/bin/sh\nset -eu\n\n" +
		"BASH_ENV=/dev/null\n" +
		"GOFLAGS=\n" +
		"GOENV=off\n" +
		"GOMAXPROCS=1\n" +
		"export BASH_ENV GOFLAGS GOENV GOMAXPROCS\n\n"
	if !strings.HasPrefix(script, environment) {
		return errors.New("wave-close shard script lost its closed shell/Go environment")
	}
	var commands []string
	for _, line := range strings.Split(strings.TrimPrefix(script, environment), "\n") {
		if line == "" {
			continue
		}
		if !strings.HasPrefix(line, "go test -p=1 ") {
			return fmt.Errorf("wave-close shard is not a serialized go test command: %q", line)
		}
		commands = append(commands, strings.Replace(line, "go test -p=1 ", "go test ", 1))
	}
	var expected []string
	for _, command := range strings.Split(
		s7CINonWindowsTestScript+"\n"+s7CIObserverTestScript,
		"\n",
	) {
		if command != "set -euo pipefail" {
			expected = append(expected, command)
		}
	}
	if !slices.Equal(commands, expected) {
		return fmt.Errorf(
			"wave-close shards differ from blocking CI:\n got %q\nwant %q",
			commands,
			expected,
		)
	}
	const scriptCall = "sh scripts/wave-close-test-shards.sh"
	if strings.Count(makefile, scriptCall) != 2 {
		return fmt.Errorf("wave-close shard script invocation count = %d, want 2", strings.Count(makefile, scriptCall))
	}
	const target = "wave-close-test-shards:\n\t@" + scriptCall + "\n"
	if !strings.Contains(makefile, target) {
		return errors.New("wave-close-test-shards target does not invoke the guarded script")
	}
	checkStart := strings.Index(makefile, "wave-close-check:\n")
	rule, err := s7WaveCloseCheckRule(makefile)
	if err != nil {
		return err
	}
	if checkStart < 0 || strings.Count(rule, s7WaveCloseCheckShardBlock) != 1 {
		return errors.New("wave-close-check does not invoke the guarded shard script")
	}
	if err := validateS7WaveCloseLaneDefault(makefile); err != nil {
		return err
	}
	if strings.Contains(makefile[checkStart:], "$(MAKE)") {
		return errors.New("wave-close-check contains recursive make and is unsafe under make -n/-q/-t")
	}
	if strings.Count(makefile, "'scripts/**'") != 1 {
		return errors.New("wave-close untracked-source sentinel does not cover scripts/** exactly once")
	}
	return nil
}

func TestS7CIFullSuiteTimeoutGuard(t *testing.T) {
	workflowPath := filepath.Join(avpRepoRoot(t), ".github", "workflows", "ci.yml")
	workflowBytes, err := os.ReadFile(workflowPath)
	if err != nil {
		t.Fatal(err)
	}
	workflow := string(workflowBytes)
	if err := validateS7CIFullSuiteTimeouts(workflow); err != nil {
		t.Fatal(err)
	}

	nonWindows := "      - name: Test\n" +
		"        if: runner.os != 'Windows'\n" +
		"        shell: bash\n" +
		"        env:\n" +
		"          BASH_ENV: /dev/null\n" +
		"          GOFLAGS: \"\"\n" +
		"          GOENV: \"off\"\n" +
		"        run: |\n" +
		"          " + strings.ReplaceAll(
		s7CINonWindowsTestScript, "\n", "\n          ",
	) + "\n"
	windows := `      - name: "Test (Windows full suite — allowed to fail, owned by GH #17)"
        if: runner.os == 'Windows'
        continue-on-error: true
        shell: bash
        run: ` + s7CIWindowsFullSuiteCommand + `
`
	windowsTimeout := func(value string) string {
		return strings.Replace(
			workflow, windows,
			strings.Replace(windows, "-timeout 40m", "-timeout "+value, 1), 1,
		)
	}
	withAdditionalStep := func(step string) string {
		return strings.Replace(workflow, nonWindows, nonWindows+step, 1)
	}
	releaseSteps := strings.LastIndex(workflow, "    steps:\n")
	if releaseSteps < 0 {
		t.Fatal("release job steps anchor not found")
	}
	withReleaseStep := func(step string) string {
		insert := releaseSteps + len("    steps:\n")
		return workflow[:insert] + step + workflow[insert:]
	}
	scalarStepDecoy := `      - name: S7 inert scalar decoy
        if: false
        uses: actions/checkout@v4
        with:
          payload: |
            steps:
              - name: Test
                if: runner.os != 'Windows'
                shell: bash
                env:
                  BASH_ENV: /dev/null
                  GOFLAGS: ""
                  GOENV: "off"
                run: |
                  ` + strings.ReplaceAll(
		s7CINonWindowsTestScript, "\n", "\n                  ",
	) + "\n"
	wideBareNonWindows := "      -\n" +
		"          name: Test\n" +
		"          if: false\n" +
		"          shell: bash\n" +
		"          env:\n" +
		"            BASH_ENV: /dev/null\n" +
		"            GOFLAGS: \"\"\n" +
		"            GOENV: \"off\"\n" +
		"          run: |\n" +
		"            " + strings.ReplaceAll(
		s7CINonWindowsTestScript, "\n", "\n            ",
	) + "\n" +
		"      -\n" +
		"          if: runner.os != 'Windows'\n"

	for _, fixture := range []struct {
		name     string
		mutation string
	}{
		{
			name: "lowered-timeout",
			mutation: strings.Replace(
				workflow,
				s7CINonWindowsFullCommand,
				strings.Replace(s7CINonWindowsFullCommand, "40m", "20m", 1),
				1,
			),
		},
		{
			name: "non-windows-shell-loses-fail-fast",
			mutation: strings.Replace(
				workflow,
				"if: runner.os != 'Windows'\n        shell: bash\n        env:\n          BASH_ENV: /dev/null\n          GOFLAGS: \"\"\n          GOENV: \"off\"\n        run: |",
				"if: runner.os != 'Windows'\n        shell: bash {0}\n        env:\n          BASH_ENV: /dev/null\n          GOFLAGS: \"\"\n          GOENV: \"off\"\n        run: |",
				1,
			),
		},
		{
			name: "non-windows-bash-env-removed",
			mutation: strings.Replace(
				workflow,
				"          BASH_ENV: /dev/null\n",
				"",
				1,
			),
		},
		{
			name: "non-windows-bash-env-inherited",
			mutation: strings.Replace(
				workflow,
				"BASH_ENV: /dev/null",
				"BASH_ENV: /tmp/inherited",
				1,
			),
		},
		{
			name: "non-windows-fail-fast-reset-removed",
			mutation: strings.Replace(
				workflow,
				"          set -euo pipefail\n",
				"",
				1,
			),
		},
		{
			name: "non-windows-goflags-removed",
			mutation: strings.Replace(
				workflow,
				"          GOFLAGS: \"\"\n",
				"",
				1,
			),
		},
		{
			name: "non-windows-goflags-list-only",
			mutation: strings.Replace(
				workflow,
				"GOFLAGS: \"\"",
				"GOFLAGS: -list=.",
				1,
			),
		},
		{
			name: "non-windows-goenv-removed",
			mutation: strings.Replace(
				workflow,
				"          GOENV: \"off\"\n",
				"",
				1,
			),
		},
		{
			name: "non-windows-goenv-inherited",
			mutation: strings.Replace(
				workflow,
				"GOENV: \"off\"",
				"GOENV: /tmp/inherited-goenv",
				1,
			),
		},
		{
			name: "non-windows-run-folded",
			mutation: strings.Replace(
				workflow,
				"          GOENV: \"off\"\n        run: |\n",
				"          GOENV: \"off\"\n        run: >\n",
				1,
			),
		},
		{
			name: "test-matrix-windows-only",
			mutation: strings.Replace(
				workflow,
				"os: [ubuntu-latest, macos-latest, windows-latest]",
				"os: [windows-latest]",
				1,
			),
		},
		{
			name: "test-runner-pinned-to-windows",
			mutation: strings.Replace(
				workflow,
				"runs-on: ${{ matrix.os }}",
				"runs-on: windows-latest",
				1,
			),
		},
		{
			name: "test-matrix-excludes-non-windows",
			mutation: strings.Replace(
				workflow,
				"        os: [ubuntu-latest, macos-latest, windows-latest]\n",
				"        os: [ubuntu-latest, macos-latest, windows-latest]\n"+
					"        exclude:\n"+
					"          - os: ubuntu-latest\n"+
					"          - os: macos-latest\n",
				1,
			),
		},
		{
			name: "test-job-disabled",
			mutation: strings.Replace(
				workflow,
				"  test:\n    name:",
				"  test:\n    if: false\n    name:",
				1,
			),
		},
		{
			name: "test-job-demoted",
			mutation: strings.Replace(
				workflow,
				"  test:\n    name:",
				"  test:\n    continue-on-error: true\n    name:",
				1,
			),
		},
		{
			name: "observer-job-demoted",
			mutation: strings.Replace(
				workflow,
				"  s7-observers:\n    name:",
				"  s7-observers:\n    continue-on-error: true\n    name:",
				1,
			),
		},
		{
			name: "observer-checkout-shallow",
			mutation: strings.Replace(
				workflow,
				"    steps:\n"+
					"      - uses: actions/checkout@v4\n"+
					"        with:\n"+
					"          fetch-depth: 0\n"+
					"      - uses: actions/setup-go@v5",
				"    steps:\n"+
					"      - uses: actions/checkout@v4\n"+
					"        with:\n"+
					"          fetch-depth: 1\n"+
					"      - uses: actions/setup-go@v5",
				1,
			),
		},
		{
			name: "observer-checkout-depth-removed",
			mutation: strings.Replace(
				workflow,
				"      - uses: actions/checkout@v4\n"+
					"        with:\n"+
					"          fetch-depth: 0\n"+
					"      - uses: actions/setup-go@v5",
				"      - uses: actions/checkout@v4\n"+
					"      - uses: actions/setup-go@v5",
				1,
			),
		},
		{
			name: "observer-matrix-macos-only",
			mutation: strings.Replace(
				workflow,
				"os: [ubuntu-latest, macos-latest]",
				"os: [macos-latest]",
				1,
			),
		},
		{
			name: "observer-command-removed",
			mutation: strings.Replace(
				workflow,
				"\n          "+s7CINonWindowsARCoreObserverCommand,
				"",
				1,
			),
		},
		{
			name: "observer-command-failure-masked",
			mutation: strings.Replace(
				workflow,
				s7CINonWindowsARCoreObserverCommand,
				s7CINonWindowsARCoreObserverCommand+" || true",
				1,
			),
		},
		{
			name: "observer-ar-purge-command-removed",
			mutation: strings.Replace(
				workflow,
				"\n          "+s7CINonWindowsARPurgeObserverCommand,
				"",
				1,
			),
		},
		{
			name: "observer-ar-purge-command-failure-masked",
			mutation: strings.Replace(
				workflow,
				s7CINonWindowsARPurgeObserverCommand,
				s7CINonWindowsARPurgeObserverCommand+" || true",
				1,
			),
		},
		{
			name: "observer-ar-claims-command-removed",
			mutation: strings.Replace(
				workflow,
				"\n          "+s7CINonWindowsARClaimsObserverCommand,
				"",
				1,
			),
		},
		{
			name: "observer-ar-claims-command-failure-masked",
			mutation: strings.Replace(
				workflow,
				s7CINonWindowsARClaimsObserverCommand,
				s7CINonWindowsARClaimsObserverCommand+" || true",
				1,
			),
		},
		{
			name: "observer-as-command-removed",
			mutation: strings.Replace(
				workflow,
				"\n          "+s7CINonWindowsASObserverCommand,
				"",
				1,
			),
		},
		{
			name: "observer-as-command-failure-masked",
			mutation: strings.Replace(
				workflow,
				s7CINonWindowsASObserverCommand,
				s7CINonWindowsASObserverCommand+" || true",
				1,
			),
		},
		{
			name: "observer-at-command-removed",
			mutation: strings.Replace(
				workflow,
				"\n          "+s7CINonWindowsATObserverCommand,
				"",
				1,
			),
		},
		{
			name: "observer-at-command-failure-masked",
			mutation: strings.Replace(
				workflow,
				s7CINonWindowsATObserverCommand,
				s7CINonWindowsATObserverCommand+" || true",
				1,
			),
		},
		{
			name: "observer-av-command-removed",
			mutation: strings.Replace(
				workflow,
				"\n          "+s7CINonWindowsAVObserverCommand,
				"",
				1,
			),
		},
		{
			name: "observer-av-command-failure-masked",
			mutation: strings.Replace(
				workflow,
				s7CINonWindowsAVObserverCommand,
				s7CINonWindowsAVObserverCommand+" || true",
				1,
			),
		},
		{
			name: "observer-aw-command-removed",
			mutation: strings.Replace(
				workflow,
				"\n          "+s7CINonWindowsAWObserverCommand,
				"",
				1,
			),
		},
		{
			name: "observer-aw-not-excluded-from-monolith",
			mutation: strings.Replace(
				workflow,
				"|AT|AU|AV|AW|AX)RegistrationAuthority",
				"|AT|AU|AV|AX)RegistrationAuthority",
				1,
			),
		},
		{
			name: "observer-aw-command-failure-masked",
			mutation: strings.Replace(
				workflow,
				s7CINonWindowsAWObserverCommand,
				s7CINonWindowsAWObserverCommand+" || true",
				1,
			),
		},
		{
			name: "observer-aw-runs-before-av",
			mutation: strings.Replace(
				workflow,
				"          "+s7CINonWindowsAVObserverCommand+"\n"+
					"          "+s7CINonWindowsAWObserverCommand,
				"          "+s7CINonWindowsAWObserverCommand+"\n"+
					"          "+s7CINonWindowsAVObserverCommand,
				1,
			),
		},
		{
			name: "observer-ax-command-removed",
			mutation: strings.Replace(
				workflow,
				"\n          "+s7CINonWindowsAXObserverCommand,
				"",
				1,
			),
		},
		{
			name: "observer-ax-not-excluded-from-monolith",
			mutation: strings.Replace(
				workflow,
				"|AT|AU|AV|AW|AX)RegistrationAuthority",
				"|AT|AU|AV|AW)RegistrationAuthority",
				1,
			),
		},
		{
			name: "observer-ax-command-failure-masked",
			mutation: strings.Replace(
				workflow,
				s7CINonWindowsAXObserverCommand,
				s7CINonWindowsAXObserverCommand+" || true",
				1,
			),
		},
		{
			name: "observer-ax-runs-before-aw",
			mutation: strings.Replace(
				workflow,
				"          "+s7CINonWindowsAWObserverCommand+"\n"+
					"          "+s7CINonWindowsAXObserverCommand,
				"          "+s7CINonWindowsAXObserverCommand+"\n"+
					"          "+s7CINonWindowsAWObserverCommand,
				1,
			),
		},
		{
			name: "observer-order-swapped",
			mutation: strings.Replace(
				workflow,
				"          "+s7CINonWindowsARCoreObserverCommand+"\n"+
					"          "+s7CINonWindowsARPurgeObserverCommand,
				"          "+s7CINonWindowsARPurgeObserverCommand+"\n"+
					"          "+s7CINonWindowsARCoreObserverCommand,
				1,
			),
		},
		{
			name: "release-drops-observer-dependency",
			mutation: strings.Replace(
				workflow,
				"needs: [test, s7-observers]",
				"needs: test",
				1,
			),
		},
		{
			name: "test-job-disabled-after-steps",
			mutation: strings.Replace(
				workflow,
				"\n  release:\n",
				"\n    if: false\n  release:\n",
				1,
			),
		},
		{
			name: "test-job-demoted-after-steps",
			mutation: strings.Replace(
				workflow,
				"\n  release:\n",
				"\n    continue-on-error: true\n  release:\n",
				1,
			),
		},
		{
			name: "inert-block-scalar-step-decoy",
			mutation: strings.Replace(
				workflow,
				nonWindows,
				scalarStepDecoy+strings.Replace(
					nonWindows,
					"if: runner.os != 'Windows'",
					"if: runner.os != 'Windows' && false",
					1,
				),
				1,
			),
		},
		{
			name:     "full-suite-step-removed",
			mutation: strings.Replace(workflow, nonWindows, "", 1),
		},
		{
			name: "default-timeout",
			mutation: strings.Replace(
				workflow,
				s7CINonWindowsFullCommand,
				strings.Replace(s7CINonWindowsFullCommand, " -timeout 40m", "", 1),
				1,
			),
		},
		{
			name: "windows-suite-skipped-by-or",
			mutation: strings.Replace(
				workflow,
				s7CIWindowsFullSuiteCommand,
				"true || "+s7CIWindowsFullSuiteCommand,
				1,
			),
		},
		{
			name: "windows-inventory-skip-removed",
			mutation: strings.Replace(
				workflow,
				s7CIWindowsFullSuiteCommand,
				"go test ./... -count=1 -timeout 40m",
				1,
			),
		},
		{
			name: "windows-inventory-skip-widened",
			mutation: strings.Replace(
				workflow,
				s7CIWindowsFullSuiteCommand,
				"go test ./... -count=1 -timeout 40m -skip '^Test(A5Windows|A5ClosureRows)$'",
				1,
			),
		},
		{
			name: "windows-inventory-skip-unanchored",
			mutation: strings.Replace(
				workflow,
				s7CIWindowsFullSuiteCommand,
				"go test ./... -count=1 -timeout 40m -skip 'TestA5'",
				1,
			),
		},
		{
			name: "windows-inventory-extra-skip",
			mutation: strings.Replace(
				workflow,
				s7CIWindowsFullSuiteCommand,
				s7CIWindowsFullSuiteCommand+" -skip '^TestA5ClosureRows$'",
				1,
			),
		},
		{
			name: "windows-inventory-run-narrowed",
			mutation: strings.Replace(
				workflow,
				s7CIWindowsFullSuiteCommand,
				s7CIWindowsFullSuiteCommand+" -run '^TestA5Windows$'",
				1,
			),
		},
		{
			name: "windows-suite-failure-masked",
			mutation: strings.Replace(
				workflow,
				s7CIWindowsFullSuiteCommand,
				s7CIWindowsFullSuiteCommand+" || true",
				1,
			),
		},
		{
			name: "unbounded-timeout",
			mutation: strings.Replace(
				workflow,
				s7CINonWindowsFullCommand,
				strings.Replace(s7CINonWindowsFullCommand, "40m", "0", 1),
				1,
			),
		},
		{
			name: "duplicate-timeout",
			mutation: strings.Replace(
				workflow,
				s7CINonWindowsFullCommand,
				strings.Replace(
					s7CINonWindowsFullCommand,
					"-timeout 40m",
					"-timeout 40m -timeout=40m",
					1,
				),
				1,
			),
		},
		{
			name: "equals-timeout-noncanonical",
			mutation: strings.Replace(
				workflow,
				s7CINonWindowsFullCommand,
				strings.Replace(s7CINonWindowsFullCommand, "-timeout 40m", "-timeout=40m", 1),
				1,
			),
		},
		{
			name:     "memory-family-omitted",
			mutation: strings.Replace(workflow, "          "+s7CINonWindowsAVPCommand+"\n", "", 1),
		},
		{
			name: "memory-family-loses-non-cli-coverage",
			mutation: strings.Replace(workflow, s7CINonWindowsAVPCommand,
				strings.Replace(s7CINonWindowsAVPCommand, "./...", "./internal/cli", 1), 1),
		},
		{
			name: "memory-family-selector-narrowed",
			mutation: strings.Replace(workflow, s7CINonWindowsAVPCommand,
				strings.Replace(s7CINonWindowsAVPCommand, s7CIAVPPattern, "^TestAVPRoot.*$", 1), 1),
		},
		{
			name:     "a5-split-omitted",
			mutation: strings.Replace(workflow, "\n          "+s7CINonWindowsA5Command, "", 1),
		},
		{
			name: "a5-split-loses-non-workflow-coverage",
			mutation: strings.Replace(workflow, s7CINonWindowsA5Command,
				strings.Replace(s7CINonWindowsA5Command, "./...", "./internal/workflow", 1), 1),
		},
		{
			name: "a5-split-selector-narrowed",
			mutation: strings.Replace(workflow, s7CINonWindowsA5Command,
				strings.Replace(s7CINonWindowsA5Command, s7CIA5Pattern, "^TestA5Closure.*$", 1), 1),
		},
		{
			name: "a5-split-selector-widened",
			mutation: strings.Replace(workflow, s7CINonWindowsA5Command,
				strings.Replace(s7CINonWindowsA5Command, s7CIA5Pattern, "^TestA[56].*$", 1), 1),
		},
		{
			name: "a5-split-timeout-lowered",
			mutation: strings.Replace(workflow, s7CINonWindowsA5Command,
				strings.Replace(s7CINonWindowsA5Command, "-timeout 40m", "-timeout 20m", 1), 1),
		},
		{
			name: "full-suite-skip-keeps-a5",
			mutation: strings.Replace(workflow, s7CINonWindowsFullCommand,
				strings.Replace(s7CINonWindowsFullCommand, "|AVP.*|A5.*|[B-HJ-R].*)$", "|AVP.*|[B-HJ-R].*)$", 1), 1),
		},
		{
			name: "ar-partition-removed",
			mutation: strings.Replace(
				workflow, "\n          "+s7CINonWindowsARLegacyCommand, "", 1,
			),
		},
		{
			name: "ar-partition-timeout-lowered",
			mutation: strings.Replace(
				workflow,
				s7CINonWindowsARLegacyCommand,
				strings.Replace(s7CINonWindowsARLegacyCommand, "40m", "20m", 1),
				1,
			),
		},
		{
			name: "ar-partition-run-narrowed",
			mutation: strings.Replace(
				workflow,
				s7CINonWindowsARLegacyCommand,
				strings.Replace(
					s7CINonWindowsARLegacyCommand,
					s7CIARLegacyPattern,
					`^TestS7ARRev11ReviewerRepros$`,
					1,
				),
				1,
			),
		},
		{
			name: "full-suite-skip-narrowed",
			mutation: strings.Replace(
				workflow,
				s7CINonWindowsFullCommand,
				strings.Replace(
					s7CINonWindowsFullCommand,
					s7CISplitPattern,
					`^TestS7AR.*$`,
					1,
				),
				1,
			),
		},
		{
			name: "partition-order-swapped",
			mutation: strings.Replace(
				workflow,
				"          "+s7CINonWindowsFullCommand+"\n"+
					"          "+s7CINonWindowsAVPCommand,
				"          "+s7CINonWindowsAVPCommand+"\n"+
					"          "+s7CINonWindowsFullCommand,
				1,
			),
		},
		{
			name: "partition-shard-skipped-by-or",
			mutation: strings.Replace(
				workflow,
				s7CINonWindowsARLegacyCommand,
				"true || "+s7CINonWindowsARLegacyCommand,
				1,
			),
		},
		{
			name: "partition-shard-failure-masked",
			mutation: strings.Replace(
				workflow,
				s7CINonWindowsARLegacyCommand,
				s7CINonWindowsARLegacyCommand+" || true",
				1,
			),
		},
		{
			name:     "windows-timeout-restored-to-20m",
			mutation: windowsTimeout("20m"),
		},
		{
			name:     "windows-timeout-unbounded",
			mutation: windowsTimeout("0"),
		},
		{
			name: "blocking-step-demoted",
			mutation: strings.Replace(
				workflow,
				"      - name: Test\n        if: runner.os != 'Windows'\n",
				"      - name: Test\n        if: runner.os != 'Windows'\n        continue-on-error: true\n",
				1,
			),
		},
		{
			name: "blocking-step-demoted-by-quoted-key",
			mutation: strings.Replace(
				workflow,
				"      - name: Test\n        if: runner.os != 'Windows'\n",
				"      - name: Test\n        if: runner.os != 'Windows'\n"+
					"        \"continue-on-error\": true\n",
				1,
			),
		},
		{
			name: "blocking-step-demoted-by-escaped-key",
			mutation: strings.Replace(
				workflow,
				"      - name: Test\n        if: runner.os != 'Windows'\n",
				"      - name: Test\n        if: runner.os != 'Windows'\n"+
					`        "\u0063ontinue-on-error": true`+"\n",
				1,
			),
		},
		{
			name: "blocking-step-demoted-by-merge-key",
			mutation: strings.Replace(
				workflow,
				"      - name: Test\n        if: runner.os != 'Windows'\n",
				"      - name: Test\n        if: runner.os != 'Windows'\n"+
					"        <<: {continue-on-error: true}\n",
				1,
			),
		},
		{
			name: "blocking-step-duplicate-condition",
			mutation: strings.Replace(
				workflow,
				"      - name: Test\n        if: runner.os != 'Windows'\n",
				"      - name: Test\n        if: runner.os != 'Windows'\n"+
					"        if: false\n",
				1,
			),
		},
		{
			name: "bare-sequence-split-step-impersonation",
			mutation: strings.Replace(
				workflow,
				nonWindows,
				wideBareNonWindows,
				1,
			),
		},
		{
			name: "commented-bare-sequence-split",
			mutation: strings.Replace(
				workflow,
				nonWindows,
				strings.ReplaceAll(
					wideBareNonWindows,
					"      -\n",
					"      - # split item\n",
				),
				1,
			),
		},
		{
			name: "explicit-quoted-key-demotion",
			mutation: strings.Replace(
				workflow,
				"      - name: Test\n        if: runner.os != 'Windows'\n",
				"      - name: Test\n        if: runner.os != 'Windows'\n"+
					"        ? \"continue-on-error\"\n"+
					"        : true\n",
				1,
			),
		},
		{
			name: "non-windows-condition-narrowed",
			mutation: strings.Replace(
				workflow,
				"if: runner.os != 'Windows'",
				"if: runner.os != 'Windows' && github.event_name == 'push'",
				1,
			),
		},
		{
			name: "windows-ownership-removed",
			mutation: strings.Replace(
				workflow,
				"continue-on-error: true\n        shell: bash\n        run: go test ./... -count=1 -timeout 40m",
				"continue-on-error: false\n        shell: bash\n        run: go test ./... -count=1 -timeout 40m",
				1,
			),
		},
		{
			name: "windows-condition-narrowed",
			mutation: strings.Replace(
				workflow,
				`if: runner.os == 'Windows'
        continue-on-error: true
        shell: bash
        run: go test ./... -count=1 -timeout 40m`,
				`if: runner.os == 'Windows' && false
        continue-on-error: true
        shell: bash
        run: go test ./... -count=1 -timeout 40m`,
				1,
			),
		},
		{
			name: "second-blocking-package-last-unbounded",
			mutation: withAdditionalStep(`      - name: S7 extra blocking full suite
        if: runner.os != 'Windows'
        run: go test -count=1 -timeout 0 ./...
`),
		},
		{
			name: "additional-advisory-flags-after-package",
			mutation: withAdditionalStep(`      - name: S7 extra advisory full suite
        if: runner.os == 'Windows'
        continue-on-error: true
        run: go test ./... -timeout 0 -count=1
`),
		},
		{
			name: "additional-unconditioned-env-prefixed-reordered",
			mutation: withReleaseStep(`      - name: S7 extra unconditioned full suite
        run: env GOTOOLCHAIN=local go test -timeout=0 -count=1 ./...
`),
		},
		{
			name: "nested-bash-package-last",
			mutation: withReleaseStep(`      - name: S7 nested bash full suite
        run: bash -c 'go test -count=1 -timeout 0 ./...'
`),
		},
		{
			name: "nested-sh-package-first",
			mutation: withReleaseStep(`      - name: S7 nested sh full suite
        run: sh -c "go test ./... -timeout=0"
`),
		},
		{
			name: "nested-env-prefixed-shell",
			mutation: withReleaseStep(`      - name: S7 env-prefixed nested full suite
        run: env S7_TIMEOUT_GUARD=1 bash --command 'go test -timeout 0 ./...'
`),
		},
		{
			name: "nested-nested-shell",
			mutation: withReleaseStep(`      - name: S7 recursively nested full suite
        run: bash -c 'sh -c "go test -count=1 -timeout=0 ./..."'
`),
		},
		{
			name: "dynamic-shell-payload",
			mutation: withReleaseStep(`      - name: S7 dynamic nested shell
        run: bash -c "$cmd"
`),
		},
		{
			name: "opaque-shell-script",
			mutation: withReleaseStep(`      - name: S7 opaque nested shell
        run: bash scripts/run-tests.sh
`),
		},
		{
			name: "multiple-shell-payload-argv",
			mutation: withReleaseStep(`      - name: S7 assembled nested shell
        run: sh -c 'go test -timeout 0' './...'
`),
		},
		{
			name: "dynamic-bash-variable-executable",
			mutation: withReleaseStep(`      - name: S7 dynamic bash executable
        run: "$BASH" -c 'go test -timeout 0 ./...'
`),
		},
		{
			name: "dynamic-shell-parameter-executable",
			mutation: withReleaseStep(`      - name: S7 dynamic shell executable
        run: ${SHELL} -c 'go test -timeout 0 ./...'
`),
		},
		{
			name: "dynamic-command-substitution-executable",
			mutation: withReleaseStep(`      - name: S7 command-substitution shell executable
        run: $(command -v bash) -c 'go test -timeout 0 ./...'
`),
		},
		{
			name: "dynamic-backtick-executable",
			mutation: withReleaseStep("      - name: S7 backtick shell executable\n" +
				"        run: `command -v bash` -c 'go test -timeout 0 ./...'\n"),
		},
		{
			name: "env-prefixed-dynamic-shell-executable",
			mutation: withReleaseStep(`      - name: S7 env-prefixed dynamic shell executable
        run: env S7_SHELL="$BASH" "$S7_SHELL" --command 'go test -timeout 0 ./...'
`),
		},
	} {
		t.Run(fixture.name, func(t *testing.T) {
			if fixture.mutation == workflow {
				t.Fatal("workflow sensitivity mutation did not apply")
			}
			if err := validateS7CIFullSuiteTimeouts(fixture.mutation); err == nil {
				t.Fatal("S7 CI timeout guard accepted wrong input")
			}
		})
	}

	if err := validateS7ARPartitionTestOwners(avpRepoRoot(t)); err != nil {
		t.Fatal(err)
	}
	moduleTree := t.TempDir()
	for rel, body := range map[string]string{
		"go.mod":                    "module example.invalid/root\n",
		"internal/cli/kept_test.go": "package cli\n\nfunc TestS7AXKept() {}\n",
		"bin/go.mod":                "module example.invalid/private\n",
		"bin/loose_test.go":         "package bin\n\nfunc TestS7ARLoose() {}\n",
		"bin/snapshot/go.mod":       "module example.invalid/snapshot\n",
		"bin/snapshot/internal/cli/skipped_test.go":   "package cli\n\nfunc TestS7ARSkipped() {}\n",
		"tools/nested/go.mod":                         "module example.invalid/nested\n",
		"tools/nested/internal/cli/nested_test.go":    "package cli\n\nfunc TestS7ARNested() {}\n",
		"tools/go.mod/README":                         "a directory named go.mod is not a module\n",
		"tools/internal/cli/kept_directory_test.go":   "package cli\n\nfunc TestS6AKept() {}\n",
		"internal/store/unrelated_test.go":            "package store\n\nfunc TestUnrelated() {}\n",
		"internal/store/bh_test.go":                   "package store\nfunc TestH() {}\n",
		"internal/store/jq_test.go":                   "package store\nfunc TestQ() {}\n",
		"internal/store/r_test.go":                    "package store\nfunc TestR() {}\n",
		"internal/workflow/a5_kept_test.go":           "package workflow\n\nfunc TestA5Kept() {}\n",
		"internal/store/.tpatch/hidden_state_test.go": "package store\n\nfunc TestS7AXHidden() {}\n",
	} {
		path := filepath.Join(moduleTree, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	var visited []string
	if err := walkS7PartitionTestFiles(moduleTree, func(path string, _ []byte) error {
		rel, err := filepath.Rel(moduleTree, path)
		visited = append(visited, filepath.ToSlash(rel))
		return err
	}); err != nil {
		t.Fatal(err)
	}
	slices.Sort(visited)
	if want := []string{
		"internal/cli/kept_test.go", "internal/store/bh_test.go", "internal/store/jq_test.go",
		"internal/store/r_test.go", "internal/workflow/a5_kept_test.go",
		"tools/internal/cli/kept_directory_test.go",
	}; !slices.Equal(visited, want) {
		t.Fatalf("S7 partition walk visited %q, want %q (root module only)", visited, want)
	}
	// A go.mod that cannot be read must fail the walk, not be taken as
	// absent. A self-referencing symlink makes the stat fail with ELOOP.
	if runtime.GOOS != "windows" {
		loopTree := t.TempDir()
		if err := os.Mkdir(filepath.Join(loopTree, "loop"), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink("go.mod", filepath.Join(loopTree, "loop", "go.mod")); err != nil {
			t.Fatal(err)
		}
		if err := walkS7PartitionTestFiles(loopTree, func(string, []byte) error { return nil }); err == nil {
			t.Fatal("S7 partition walk read an unreadable go.mod as absent (want the walk to fail)")
		}
	}
	if err := validateS7ARPartitionTestOwner(
		"internal/store/injected_test.go", "TestS7ARInjected",
	); err == nil {
		t.Fatal("S7 AR partition owner guard accepted a matching external package test")
	}
	windowsOnly := filepath.Join(t.TempDir(), "injected_windows_test.go")
	if err := os.WriteFile(
		windowsOnly,
		[]byte("//go:build windows\n\npackage cli\n"),
		0o600,
	); err != nil {
		t.Fatal(err)
	}
	eligible, err := s7ARPartitionNonWindowsEligibility(windowsOnly)
	if err != nil {
		t.Fatal(err)
	}
	if eligible["linux"] || eligible["darwin"] {
		t.Fatal("S7 AR partition eligibility accepted a Windows-only test file")
	}
}

func validateS7CIFullSuiteTimeouts(workflow string) error {
	if err := validateS7CIMatrixJobTopology(
		workflow,
		"test",
		"test (${{ matrix.os }})",
		"[ubuntu-latest, macos-latest, windows-latest]",
	); err != nil {
		return err
	}
	if err := validateS7CIMatrixJobTopology(
		workflow,
		"s7-observers",
		"S7 observers (${{ matrix.os }})",
		"[ubuntu-latest, macos-latest]",
	); err != nil {
		return err
	}
	if err := validateS7CIReleaseObserverDependency(workflow); err != nil {
		return err
	}
	steps, err := parseS7CITimeoutSteps(workflow)
	if err != nil {
		return err
	}
	const (
		nonWindowsCondition = "runner.os != 'Windows'"
		windowsCondition    = "runner.os == 'Windows'"
		windowsName         = "Test (Windows full suite — allowed to fail, owned by GH #17)"
	)
	type fullSuiteInvocation struct {
		step s7CITimeoutStep
		argv []string
		args []string
	}
	var fullSuites []fullSuiteInvocation
	for _, step := range steps {
		invocations, err := collectS7ShellInvocations(step.run, 0, map[string]bool{})
		if err != nil {
			return fmt.Errorf("parse shell commands for step %q: %w", step.name, err)
		}
		for _, invocation := range invocations {
			argv := invocation.argv()
			args, ok := s7GoTestArgs(argv)
			if !ok || !slices.Contains(args, "./...") {
				continue
			}
			fullSuites = append(fullSuites, fullSuiteInvocation{
				step: step,
				argv: argv,
				args: args,
			})
		}
	}
	allPackageCommands := strings.Split(s7CINonWindowsFullCommand+"\n"+s7CIGenericTestScript, "\n")
	if len(fullSuites) != len(allPackageCommands)+1 {
		return fmt.Errorf("all-package `go test` invocation count = %d, want %d", len(fullSuites), len(allPackageCommands)+1)
	}

	nonWindowsCount := 0
	windowsCount := 0
	for _, invocation := range fullSuites {
		step := invocation.step
		if step.job != "test" {
			return fmt.Errorf("full-suite step %q belongs to job %q, want test", step.name, step.job)
		}
		switch normalizeS7CICondition(step.condition) {
		case nonWindowsCondition:
			if nonWindowsCount >= len(allPackageCommands) {
				return errors.New("extra non-Windows all-package invocation")
			}
			if mode := classifyS7CIContinueOnError(step.continueOnError); mode != "blocking" {
				return fmt.Errorf("non-Windows full suite is %s, want blocking", mode)
			}
			if err := validateS7FullSuiteInvocation(
				invocation.argv, invocation.args, allPackageCommands[nonWindowsCount], "40m",
			); err != nil {
				return fmt.Errorf("non-Windows full suite: %w", err)
			}
			if err := validateS7NonWindowsTestPartition(step); err != nil {
				return err
			}
			nonWindowsCount++
		case windowsCondition:
			windowsCount++
			wantKeys := map[string]int{
				"name": 1, "if": 1, "continue-on-error": 1,
				"shell": 1, "run": 1,
			}
			if !maps.Equal(step.keys, wantKeys) {
				return fmt.Errorf(
					"Windows full-suite keys = %v, want %v",
					step.keys, wantKeys,
				)
			}
			if step.name != windowsName {
				return fmt.Errorf("Windows allowed-failure full-suite name = %q, want %q", step.name, windowsName)
			}
			if classifyS7CIContinueOnError(step.continueOnError) != "allowed-failure" {
				return fmt.Errorf("Windows full suite continue-on-error = %q, want exact literal true", step.continueOnError)
			}
			if step.shell != "bash" {
				return fmt.Errorf("Windows allowed-failure full-suite shell = %q, want bash", step.shell)
			}
			if strings.TrimSpace(step.run) != s7CIWindowsFullSuiteCommand {
				return errors.New(
					"Windows allowed-failure full-suite script is not the exact canonical command",
				)
			}
			if err := validateS7FullSuiteInvocation(
				invocation.argv, invocation.args, s7CIWindowsFullSuiteCommand, "40m",
			); err != nil {
				return fmt.Errorf("Windows allowed-failure full suite: %w", err)
			}
		default:
			return fmt.Errorf("full-suite step %q has noncanonical condition %q", step.name, step.condition)
		}
	}
	if nonWindowsCount != len(allPackageCommands) {
		return fmt.Errorf("blocking non-Windows all-package invocation count = %d, want %d", nonWindowsCount, len(allPackageCommands))
	}
	if windowsCount != 1 {
		return fmt.Errorf("Windows allowed-failure full-suite step count = %d, want exactly 1", windowsCount)
	}
	observerCount := 0
	for _, step := range steps {
		if step.job != "s7-observers" || step.name != "Test S7 observers" {
			continue
		}
		observerCount++
		if err := validateS7ObserverTestPartition(step); err != nil {
			return err
		}
	}
	if observerCount != 1 {
		return fmt.Errorf("S7 observer test step count = %d, want exactly 1", observerCount)
	}
	checkoutCount := 0
	for _, step := range steps {
		if step.job != "s7-observers" || step.uses != "actions/checkout@v4" {
			continue
		}
		checkoutCount++
		wantKeys := map[string]int{"uses": 1, "with": 1}
		wantInputs := map[string]string{"fetch-depth": "0"}
		if !maps.Equal(step.keys, wantKeys) ||
			!maps.Equal(step.inputs, wantInputs) ||
			step.condition != "" ||
			classifyS7CIContinueOnError(step.continueOnError) != "blocking" {
			return errors.New("S7 observer checkout is not exact full-history blocking checkout")
		}
	}
	if checkoutCount != 1 {
		return fmt.Errorf("S7 observer checkout count = %d, want exactly 1", checkoutCount)
	}
	return nil
}

func validateS7NonWindowsTestPartition(step s7CITimeoutStep) error {
	wantKeys := map[string]int{
		"name": 1, "if": 1, "shell": 1, "env": 1, "run": 1,
	}
	if !maps.Equal(step.keys, wantKeys) {
		return fmt.Errorf(
			"non-Windows test partition keys = %v, want %v",
			step.keys, wantKeys,
		)
	}
	if step.shell != "bash" {
		return fmt.Errorf(
			"non-Windows test partition shell = %q, want exact bash",
			step.shell,
		)
	}
	if step.runStyle != "|" {
		return fmt.Errorf(
			"non-Windows test partition run style = %q, want literal block |",
			step.runStyle,
		)
	}
	wantEnvironment := map[string]string{
		"BASH_ENV": "/dev/null",
		"GOFLAGS":  "",
		"GOENV":    "off",
	}
	if !maps.Equal(step.environment, wantEnvironment) {
		return fmt.Errorf(
			"non-Windows test partition environment = %v, want %v",
			step.environment, wantEnvironment,
		)
	}
	if strings.TrimSpace(step.run) != s7CINonWindowsTestScript {
		return errors.New(
			"non-Windows test partition script is not the exact canonical sequence",
		)
	}
	invocations, err := collectS7ShellInvocations(step.run, 0, map[string]bool{})
	if err != nil {
		return fmt.Errorf("parse non-Windows test partition: %w", err)
	}
	var tests []s7ShellInvocation
	for _, invocation := range invocations {
		if _, ok := s7GoTestArgs(invocation.argv()); ok {
			tests = append(tests, invocation)
		}
	}
	expectedCommands := strings.Split(s7CINonWindowsTestScript, "\n")[1:]
	if len(tests) != len(expectedCommands) {
		return fmt.Errorf(
			"non-Windows test partition command count = %d, want %d",
			len(tests), len(expectedCommands),
		)
	}
	for index, expected := range expectedCommands {
		argv := tests[index].argv()
		args, _ := s7GoTestArgs(argv)
		if err := validateS7FullSuiteInvocation(
			argv, args, expected, "40m",
		); err != nil {
			return fmt.Errorf("non-Windows test partition %d: %w", index, err)
		}
	}
	return nil
}

func validateS7ObserverTestPartition(step s7CITimeoutStep) error {
	wantKeys := map[string]int{"name": 1, "shell": 1, "env": 1, "run": 1}
	wantEnvironment := map[string]string{
		"BASH_ENV": "/dev/null", "GOFLAGS": "", "GOENV": "off",
	}
	if !maps.Equal(step.keys, wantKeys) ||
		step.condition != "" ||
		classifyS7CIContinueOnError(step.continueOnError) != "blocking" ||
		step.shell != "bash" ||
		step.runStyle != "|" ||
		!maps.Equal(step.environment, wantEnvironment) ||
		strings.TrimSpace(step.run) != s7CIObserverTestScript {
		return errors.New("S7 observer step is not the exact blocking canonical partition")
	}
	invocations, err := collectS7ShellInvocations(step.run, 0, map[string]bool{})
	if err != nil {
		return err
	}
	var tests []s7ShellInvocation
	for _, invocation := range invocations {
		if _, ok := s7GoTestArgs(invocation.argv()); ok {
			tests = append(tests, invocation)
		}
	}
	want := []string{
		s7CINonWindowsARCoreObserverCommand,
		s7CINonWindowsARPurgeObserverCommand,
		s7CINonWindowsARClaimsObserverCommand,
		s7CINonWindowsAMThroughAOObserverCommand,
		s7CINonWindowsAPObserverCommand,
		s7CINonWindowsAQObserverCommand,
		s7CINonWindowsASObserverCommand,
		s7CINonWindowsATObserverCommand,
		s7CINonWindowsAUObserverCommand,
		s7CINonWindowsAVObserverCommand,
		s7CINonWindowsAWObserverCommand,
		s7CINonWindowsAXObserverCommand,
	}
	if len(tests) != len(want) {
		return fmt.Errorf("S7 observer command count = %d, want %d", len(tests), len(want))
	}
	for index, command := range want {
		argv := tests[index].argv()
		args, _ := s7GoTestArgs(argv)
		if err := validateS7FullSuiteInvocation(argv, args, command, "40m"); err != nil {
			return fmt.Errorf("S7 observer command %d: %w", index, err)
		}
	}
	return nil
}

func validateS7CIMatrixJobTopology(
	workflow string,
	jobName string,
	displayName string,
	osMatrix string,
) error {
	lines := strings.Split(workflow, "\n")
	inJobs := false
	var starts []int
	for index := 0; index < len(lines); index++ {
		raw := lines[index]
		trimmed := strings.TrimSpace(raw)
		indent := len(raw) - len(strings.TrimLeft(raw, " "))
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}
		if indent == 0 {
			inJobs = trimmed == "jobs:"
			continue
		}
		if inJobs && indent == 2 && trimmed == jobName+":" {
			starts = append(starts, index)
		}
	}
	if len(starts) != 1 {
		return fmt.Errorf("jobs.%s definition count = %d, want exactly 1", jobName, len(starts))
	}
	start := starts[0]
	end := len(lines)
	for index := start + 1; index < len(lines); index++ {
		raw := lines[index]
		trimmed := strings.TrimSpace(raw)
		indent := len(raw) - len(strings.TrimLeft(raw, " "))
		if trimmed != "" && !strings.HasPrefix(trimmed, "#") && indent <= 2 {
			end = index
			break
		}
	}
	direct := map[string]string{}
	for index := start + 1; index < end; index++ {
		raw := lines[index]
		trimmed := strings.TrimSpace(raw)
		indent := len(raw) - len(strings.TrimLeft(raw, " "))
		if trimmed == "" || strings.HasPrefix(trimmed, "#") || indent != 4 {
			continue
		}
		key, value, ok := strings.Cut(trimmed, ":")
		if !ok {
			return fmt.Errorf("jobs.%s direct entry is malformed: %q", jobName, trimmed)
		}
		key = strings.TrimSpace(key)
		value = normalizeS7CIScalar(strings.TrimSpace(value))
		if _, duplicate := direct[key]; duplicate {
			return fmt.Errorf("jobs.%s direct key %q is duplicated", jobName, key)
		}
		direct[key] = value
		switch key {
		case "name", "runs-on", "steps":
		case "strategy":
			if err := validateS7CITestStrategy(lines, index, end, osMatrix); err != nil {
				return err
			}
		default:
			return fmt.Errorf("jobs.%s has unsupported direct key %q", jobName, key)
		}
	}
	want := map[string]string{
		"name":     displayName,
		"runs-on":  "${{ matrix.os }}",
		"strategy": "",
		"steps":    "",
	}
	if !maps.Equal(direct, want) {
		return fmt.Errorf("jobs.%s direct topology = %v, want %v", jobName, direct, want)
	}
	return nil
}

func validateS7CIReleaseObserverDependency(workflow string) error {
	lines := strings.Split(workflow, "\n")
	inJobs := false
	inRelease := false
	needs := ""
	count := 0
	for _, raw := range lines {
		trimmed := strings.TrimSpace(raw)
		indent := len(raw) - len(strings.TrimLeft(raw, " "))
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}
		if indent == 0 {
			inJobs = trimmed == "jobs:"
			inRelease = false
			continue
		}
		if inJobs && indent == 2 && strings.HasSuffix(trimmed, ":") {
			inRelease = trimmed == "release:"
			continue
		}
		if !inRelease || indent != 4 {
			continue
		}
		key, value, ok := strings.Cut(trimmed, ":")
		if !ok || strings.TrimSpace(key) != "needs" {
			continue
		}
		count++
		needs = normalizeS7CIScalar(strings.TrimSpace(value))
	}
	if count != 1 || needs != "[test, s7-observers]" {
		return fmt.Errorf(
			"release needs = %q count=%d, want [test, s7-observers] exactly once",
			needs, count,
		)
	}
	return nil
}

func validateS7CITestStrategy(
	lines []string,
	start int,
	jobEnd int,
	osMatrix string,
) error {
	end := jobEnd
	for index := start + 1; index < jobEnd; index++ {
		raw := lines[index]
		trimmed := strings.TrimSpace(raw)
		indent := len(raw) - len(strings.TrimLeft(raw, " "))
		if trimmed != "" && !strings.HasPrefix(trimmed, "#") && indent <= 4 {
			end = index
			break
		}
	}
	strategy := map[string]string{}
	matrix := map[string]string{}
	inMatrix := false
	for index := start + 1; index < end; index++ {
		raw := lines[index]
		trimmed := strings.TrimSpace(raw)
		indent := len(raw) - len(strings.TrimLeft(raw, " "))
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}
		switch indent {
		case 6:
			key, value, ok := strings.Cut(trimmed, ":")
			if !ok {
				return fmt.Errorf("jobs.test strategy entry is malformed: %q", trimmed)
			}
			key = strings.TrimSpace(key)
			if _, duplicate := strategy[key]; duplicate {
				return fmt.Errorf("jobs.test strategy key %q is duplicated", key)
			}
			strategy[key] = normalizeS7CIScalar(strings.TrimSpace(value))
			inMatrix = key == "matrix"
		case 8:
			if !inMatrix {
				return fmt.Errorf("jobs.test strategy has unexpected nested entry %q", trimmed)
			}
			key, value, ok := strings.Cut(trimmed, ":")
			if !ok {
				return fmt.Errorf("jobs.test matrix entry is malformed: %q", trimmed)
			}
			key = strings.TrimSpace(key)
			if _, duplicate := matrix[key]; duplicate {
				return fmt.Errorf("jobs.test matrix key %q is duplicated", key)
			}
			matrix[key] = normalizeS7CIScalar(strings.TrimSpace(value))
		default:
			return fmt.Errorf(
				"jobs.test strategy has unsupported indentation %d: %q",
				indent, trimmed,
			)
		}
	}
	wantStrategy := map[string]string{"fail-fast": "false", "matrix": ""}
	if !maps.Equal(strategy, wantStrategy) {
		return fmt.Errorf(
			"jobs.test strategy = %v, want %v",
			strategy, wantStrategy,
		)
	}
	wantMatrix := map[string]string{
		"os": osMatrix,
	}
	if !maps.Equal(matrix, wantMatrix) {
		return fmt.Errorf("jobs.test matrix = %v, want %v", matrix, wantMatrix)
	}
	return nil
}

// s7CIA5Pattern (index 12) is the ADR-013 Amendment 5 verify-closure family,
// split out of shard 1 so neither half nears the 40-minute budget (OL-D32).
// B-H, J-Q and R (indices 13-15) also run across all packages.
const s7CIGenericShardCount = 16

func s7CITestShardPatterns() []string {
	return []string{
		s7CIAVPPattern, s7CIS6Pattern,
		s7CIS7EarlyPattern, s7CIS7APPattern, s7CIS7AQPattern, s7CIS7ASPattern,
		s7CIS7ATPattern, s7CIS7AUPattern, s7CIS7AVPattern, s7CIS7AWPattern,
		s7CIS7AXPattern, s7CIS7OtherPattern, s7CIA5Pattern,
		s7CIBHPattern, s7CIJQPattern, s7CIRPattern,
		s7CIAMThroughAOObserverPattern, s7CIAPObserverPattern, s7CIAQObserverPattern,
		s7CIASObserverPattern, s7CIATObserverPattern, s7CIAUObserverPattern,
		s7CIAVObserverPattern, s7CIAWObserverPattern, s7CIAXObserverPattern,
		s7CIARLegacyPattern, s7CIARLegacyMidPattern, s7CIARRev17Pattern, s7CIARRev18Pattern,
		s7CIARLegacyLatePattern, s7CIARCurrentPattern, s7CIARCurrentLatePattern,
		s7CIARCorePattern, s7CIARAbandonPattern, s7CIARPurgePattern, s7CIARPermanentPattern,
		s7CIARCoreObserverPattern, s7CIARPurgeObserverPattern, s7CIARClaimsObserverPattern,
	}
}

func s7CISplitTestOwner(rel, name string, shards []string) (int, error) {
	if err := validateS7ARPartitionTestOwner(rel, name); err != nil {
		return -1, err
	}
	ar := regexp.MustCompile(s7CIARPartitionPattern).MatchString(name)
	owner := -1
	for index, pattern := range shards {
		if index < s7CIGenericShardCount && ar {
			continue
		}
		matches, err := regexp.MatchString(pattern, name)
		if err != nil {
			return -1, err
		}
		if matches {
			if owner >= 0 {
				return -1, fmt.Errorf("split test %s belongs to overlapping shards", name)
			}
			owner = index
		}
	}
	if owner < 0 {
		return -1, fmt.Errorf("split test %s is omitted from all shards", name)
	}
	return owner, nil
}

func TestS7MemoryShardCoverageSensitivity(t *testing.T) {
	patterns := s7CITestShardPatterns()
	split := regexp.MustCompile(s7CISplitPattern)
	if split.MatchString("TestIntentArchiveCorruptRepairCommandsAreShellSafeAndExact") {
		t.Fatal("store scratch test must remain in shard 1")
	}
	for _, row := range []struct{ rel, name string }{
		{"internal/store/bh_test.go", "TestB"},
		{"internal/store/bh_test.go", "TestH"},
		{"internal/store/jq_test.go", "TestJ"},
		{"internal/store/jq_test.go", "TestQ"},
		{"internal/store/r_test.go", "TestR"},
		{"internal/intent/avp_classification_test.go", "TestAVPStructuralClassification"},
		{"internal/workflow/verify_closure_history_gate_test.go", "TestA5Windows"},
		{"internal/gitutil/argv_encoding_test.go", "TestA5ClosureGitutil_ArgvCarries"},
		{"internal/intentlock/s6_injection_nil_test.go", "TestS6InjectionSeamsNilAtInitialization"},
		{"internal/cli/prepare_s6_contract_test.go", "TestS6AdvisoryGuardSensitivity"},
		{"internal/gitutil/s7_ap_git_test.go", "TestS7APGitContracts"},
		{"internal/store/s7_an_archive_test.go", "TestS7PIB401Example"},
		{"internal/cli/prepare_s7_ar_guard_test.go", "TestS7ARRev17ReviewerRepros"},
		{"internal/cli/prepare_s7_registration_test.go", "TestS7ObservedARPurgeRegistrationAuthority"},
	} {
		if !split.MatchString(row.name) {
			t.Fatalf("%s also runs in shard 1", row.name)
		}
		owner, err := s7CISplitTestOwner(row.rel, row.name, patterns)
		if err != nil {
			t.Fatal(err)
		}
		for _, replacement := range []string{"^NeverMatches$", row.name + "["} {
			mutant := slices.Clone(patterns)
			mutant[owner] = replacement
			if _, err := s7CISplitTestOwner(row.rel, row.name, mutant); err == nil {
				t.Fatalf("omitted or invalid selector accepted for %s", row.name)
			}
		}
		duplicate := append(slices.Clone(patterns), patterns[owner])
		if _, err := s7CISplitTestOwner(row.rel, row.name, duplicate); err == nil {
			t.Fatalf("overlapping selector accepted for %s", row.name)
		}
	}
}

func validateS7ARPartitionTestOwners(root string) error {
	pattern := regexp.MustCompile(s7CISplitPattern)
	arPattern := regexp.MustCompile(s7CIARPartitionPattern)
	shards := s7CITestShardPatterns()
	matched := map[string][]int{
		"linux":  make([]int, len(shards)),
		"darwin": make([]int, len(shards)),
	}
	err := walkS7PartitionTestFiles(root, func(path string, content []byte) error {
		file, err := parser.ParseFile(token.NewFileSet(), path, content, 0)
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		for _, declaration := range file.Decls {
			function, ok := declaration.(*ast.FuncDecl)
			if !ok || function.Recv != nil || !pattern.MatchString(function.Name.Name) {
				continue
			}
			if err := validateS7ARPartitionTestOwner(rel, function.Name.Name); err != nil {
				return err
			}
			eligible, err := s7ARPartitionNonWindowsEligibility(path)
			if err != nil {
				return err
			}
			if !eligible["linux"] && !eligible["darwin"] && arPattern.MatchString(function.Name.Name) {
				return fmt.Errorf(
					"S7 AR partition test %s is ineligible on all non-Windows runners: %s",
					function.Name.Name, rel,
				)
			}
			owner, err := s7CISplitTestOwner(rel, function.Name.Name, shards)
			if err != nil {
				return err
			}
			for goos, included := range eligible {
				if included {
					matched[goos][owner]++
				}
			}
		}
		return nil
	})
	if err != nil {
		return err
	}
	for goos, counts := range matched {
		for index, count := range counts {
			if count == 0 {
				return fmt.Errorf(
					"S7 AR partition shard %d owns no %s tests",
					index, goos,
				)
			}
		}
	}
	return nil
}

// walkS7PartitionTestFiles visits the root module's `_test.go` files that
// mention a split family. Like `go test ./...`, it never descends into
// a nested module (a directory below root with its own go.mod): the root
// module's CI never runs those tests.
func walkS7PartitionTestFiles(root string, visit func(path string, content []byte) error) error {
	prefix := regexp.MustCompile(`Test(S6|S7|AVP|A5|[B-HJ-R])`)
	return walkRootModuleTestFiles(root, func(path string, content []byte) error {
		if !prefix.Match(content) {
			return nil
		}
		return visit(path, content)
	})
}

func walkRootModuleTestFiles(root string, visit func(path string, content []byte) error) error {
	return filepath.WalkDir(root, func(path string, entry os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() {
			if entry.Name() == ".git" || entry.Name() == ".tpatch" {
				return filepath.SkipDir
			}
			if path != root {
				nested, err := s7IsNestedModuleRoot(path)
				if err != nil {
					return err
				}
				if nested {
					return filepath.SkipDir
				}
			}
			return nil
		}
		if !strings.HasSuffix(entry.Name(), "_test.go") {
			return nil
		}
		content, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		return visit(path, content)
	})
}

func s7IsNestedModuleRoot(dir string) (bool, error) {
	info, err := os.Stat(filepath.Join(dir, "go.mod"))
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return !info.IsDir(), nil
}

func s7ARPartitionNonWindowsEligibility(path string) (map[string]bool, error) {
	result := map[string]bool{}
	for goos, goarch := range map[string]string{
		"linux": "amd64", "darwin": "arm64",
	} {
		context := build.Default
		context.GOOS = goos
		context.GOARCH = goarch
		matched, err := context.MatchFile(
			filepath.Dir(path), filepath.Base(path),
		)
		if err != nil {
			return nil, fmt.Errorf(
				"match S7 AR partition file %s for %s/%s: %w",
				path, goos, goarch, err,
			)
		}
		result[goos] = matched
	}
	return result, nil
}

func validateS7ARPartitionTestOwner(rel, name string) error {
	if !regexp.MustCompile(s7CIARPartitionPattern).MatchString(name) {
		return nil
	}
	if filepath.ToSlash(filepath.Dir(rel)) != "internal/cli" {
		return fmt.Errorf("S7 AR partition test %s is outside internal/cli: %s", name, rel)
	}
	return nil
}

func validateS7FullSuiteInvocation(argv, args []string, command, timeout string) error {
	value, count, err := s7GoTestTimeout(args)
	if err != nil {
		return err
	}
	if count != 1 {
		return fmt.Errorf("timeout flag count = %d, want exactly 1", count)
	}
	if value != timeout {
		return fmt.Errorf("effective timeout = %q, want %q", value, timeout)
	}
	wantArgv, err := parseS7ShellInvocations(command)
	if err != nil || len(wantArgv) != 1 {
		return fmt.Errorf("internal canonical command parse failed: %v", err)
	}
	if !slices.Equal(argv, wantArgv[0]) {
		return fmt.Errorf("command argv = %q, want canonical %q", argv, wantArgv[0])
	}
	return nil
}

func s7GoTestTimeout(args []string) (string, int, error) {
	value := ""
	count := 0
	for index := 0; index < len(args); index++ {
		switch {
		case args[index] == "-timeout":
			count++
			if index+1 >= len(args) {
				return "", count, errors.New("-timeout has no value")
			}
			index++
			value = args[index]
		case strings.HasPrefix(args[index], "-timeout="):
			count++
			value = strings.TrimPrefix(args[index], "-timeout=")
			if value == "" {
				return "", count, errors.New("-timeout= has no value")
			}
		}
	}
	return value, count, nil
}

func collectS7ShellInvocations(
	script string,
	depth int,
	active map[string]bool,
) ([]s7ShellInvocation, error) {
	const maximumNestedShellDepth = 8
	if depth > maximumNestedShellDepth {
		return nil, fmt.Errorf("nested shell depth exceeds %d", maximumNestedShellDepth)
	}
	invocations, err := parseS7ShellInvocationTokens(script)
	if err != nil {
		return nil, err
	}
	all := append([]s7ShellInvocation(nil), invocations...)
	for _, invocation := range invocations {
		if err := validateS7ExecutableResolution(invocation); err != nil {
			return nil, err
		}
		payload, nested, err := s7NestedShellPayload(invocation)
		if err != nil {
			return nil, err
		}
		if !nested {
			continue
		}
		if active[payload] {
			return nil, errors.New("nested shell payload cycle detected")
		}
		active[payload] = true
		children, err := collectS7ShellInvocations(payload, depth+1, active)
		delete(active, payload)
		if err != nil {
			return nil, err
		}
		all = append(all, children...)
	}
	return all, nil
}

func validateS7ExecutableResolution(invocation s7ShellInvocation) error {
	argv := invocation.argv()
	commandIndex := s7EffectiveCommandIndex(argv)
	if commandIndex < 0 || !invocation.tokens[commandIndex].dynamic {
		return nil
	}
	arguments := argv[commandIndex+1:]
	if len(arguments) > 0 && arguments[0] == "=" {
		return nil
	}
	executable := strings.ReplaceAll(argv[commandIndex], `\`, "/")
	if slices.Equal(arguments, []string{"--version"}) &&
		(strings.HasSuffix(executable, "/bin/tpatch") ||
			strings.HasSuffix(executable, "/bin/tpatch.exe") ||
			strings.HasSuffix(executable, "bintpatch.exe")) {
		return nil
	}
	return fmt.Errorf("effective executable %q is dynamic or unresolved", argv[commandIndex])
}

func s7NestedShellPayload(invocation s7ShellInvocation) (string, bool, error) {
	argv := invocation.argv()
	commandIndex := s7EffectiveCommandIndex(argv)
	if commandIndex < 0 {
		return "", false, nil
	}
	executable := filepath.Base(argv[commandIndex])
	if executable != "sh" && executable != "bash" {
		return "", false, nil
	}
	args := argv[commandIndex+1:]
	commandMode := -1
	for index, argument := range args {
		if argument == "-c" || argument == "--command" {
			if commandMode >= 0 {
				return "", false, fmt.Errorf("%s has duplicate command modes", executable)
			}
			commandMode = index
			continue
		}
		if commandMode < 0 {
			return "", false, fmt.Errorf("%s uses opaque invocation mode %q", executable, argument)
		}
	}
	if commandMode < 0 {
		return "", false, fmt.Errorf("%s invocation can execute opaque commands without -c/--command", executable)
	}
	payloadIndex := commandIndex + 1 + commandMode + 1
	if payloadIndex >= len(invocation.tokens) {
		return "", false, fmt.Errorf("%s command mode has no payload", executable)
	}
	if payloadIndex+1 != len(invocation.tokens) {
		return "", false, fmt.Errorf("%s command mode has %d payload argv, want exactly 1",
			executable, len(invocation.tokens)-payloadIndex)
	}
	payload := invocation.tokens[payloadIndex]
	if payload.dynamic {
		return "", false, fmt.Errorf("%s command payload is dynamic or unresolved", executable)
	}
	return payload.value, true, nil
}

func s7GoTestArgs(argv []string) ([]string, bool) {
	index := s7EffectiveCommandIndex(argv)
	if index < 0 || index+1 >= len(argv) ||
		argv[index] != "go" || argv[index+1] != "test" {
		return nil, false
	}
	return argv[index+2:], true
}

func s7EffectiveCommandIndex(argv []string) int {
	index := 0
	for index < len(argv) && isS7ShellAssignment(argv[index]) {
		index++
	}
	if index < len(argv) && argv[index] == "env" {
		index++
		for index < len(argv) {
			if argv[index] == "--" {
				index++
				break
			}
			if isS7ShellAssignment(argv[index]) {
				index++
				continue
			}
			if argv[index] == "-i" || argv[index] == "--ignore-environment" {
				index++
				continue
			}
			if (argv[index] == "-u" || argv[index] == "--unset") && index+1 < len(argv) {
				index += 2
				continue
			}
			if strings.HasPrefix(argv[index], "--unset=") {
				index++
				continue
			}
			break
		}
	}
	if index < len(argv) && (argv[index] == "command" || argv[index] == "exec") {
		index++
	}
	if index >= len(argv) {
		return -1
	}
	return index
}

func isS7ShellAssignment(value string) bool {
	name, _, ok := strings.Cut(value, "=")
	if !ok || name == "" {
		return false
	}
	for index, character := range name {
		if character == '_' || character >= 'a' && character <= 'z' ||
			character >= 'A' && character <= 'Z' ||
			index > 0 && character >= '0' && character <= '9' {
			continue
		}
		return false
	}
	return true
}

type s7ShellToken struct {
	value   string
	dynamic bool
}

type s7ShellInvocation struct {
	tokens []s7ShellToken
}

func (invocation s7ShellInvocation) argv() []string {
	argv := make([]string, len(invocation.tokens))
	for index, token := range invocation.tokens {
		argv[index] = token.value
	}
	return argv
}

func parseS7ShellInvocations(script string) ([][]string, error) {
	parsed, err := parseS7ShellInvocationTokens(script)
	if err != nil {
		return nil, err
	}
	invocations := make([][]string, len(parsed))
	for index, invocation := range parsed {
		invocations[index] = invocation.argv()
	}
	return invocations, nil
}

func parseS7ShellInvocationTokens(script string) ([]s7ShellInvocation, error) {
	var (
		invocations  []s7ShellInvocation
		tokens       []s7ShellToken
		token        strings.Builder
		tokenOpen    bool
		tokenDynamic bool
		quote        rune
	)
	flushToken := func() {
		if tokenOpen {
			tokens = append(tokens, s7ShellToken{
				value:   token.String(),
				dynamic: tokenDynamic,
			})
			token.Reset()
			tokenOpen = false
			tokenDynamic = false
		}
	}
	flushCommand := func() {
		flushToken()
		if len(tokens) > 0 {
			invocations = append(invocations, s7ShellInvocation{tokens: tokens})
			tokens = nil
		}
	}
	runes := []rune(script)
	for index := 0; index < len(runes); index++ {
		character := runes[index]
		if quote != 0 {
			if character == quote {
				quote = 0
				continue
			}
			if quote == '"' && character == '\\' && index+1 < len(runes) {
				index++
				if runes[index] != '\n' {
					token.WriteRune(runes[index])
					tokenOpen = true
				}
				continue
			}
			if quote == '"' && (character == '$' || character == '`') {
				tokenDynamic = true
			}
			token.WriteRune(character)
			tokenOpen = true
			continue
		}
		switch character {
		case '\'', '"':
			quote = character
			tokenOpen = true
		case '\\':
			if index+1 >= len(runes) {
				return nil, errors.New("trailing shell escape")
			}
			index++
			if runes[index] != '\n' {
				token.WriteRune(runes[index])
				tokenOpen = true
			}
		case '#':
			if tokenOpen {
				token.WriteRune(character)
				continue
			}
			for index+1 < len(runes) && runes[index+1] != '\n' {
				index++
			}
		case '$':
			if index+1 < len(runes) && runes[index+1] == '(' {
				substitution, end, err := consumeS7CommandSubstitution(runes, index)
				if err != nil {
					return nil, err
				}
				token.WriteString(substitution)
				tokenOpen = true
				tokenDynamic = true
				index = end
				continue
			}
			token.WriteRune(character)
			tokenOpen = true
			tokenDynamic = true
		case '`':
			substitution, end, err := consumeS7BacktickSubstitution(runes, index)
			if err != nil {
				return nil, err
			}
			token.WriteString(substitution)
			tokenOpen = true
			tokenDynamic = true
			index = end
		case '*', '?':
			token.WriteRune(character)
			tokenOpen = true
			tokenDynamic = true
		case '~':
			token.WriteRune(character)
			tokenDynamic = tokenDynamic || !tokenOpen
			tokenOpen = true
		case ' ', '\t', '\r':
			flushToken()
		case '\n', ';', '|', '&':
			flushCommand()
			if index+1 < len(runes) && runes[index+1] == character &&
				(character == '|' || character == '&') {
				index++
			}
		default:
			token.WriteRune(character)
			tokenOpen = true
		}
	}
	if quote != 0 {
		return nil, errors.New("unterminated shell quote")
	}
	flushCommand()
	return invocations, nil
}

func consumeS7CommandSubstitution(runes []rune, start int) (string, int, error) {
	depth := 0
	quote := rune(0)
	escaped := false
	for index := start; index < len(runes); index++ {
		character := runes[index]
		if escaped {
			escaped = false
			continue
		}
		if character == '\\' && quote != '\'' {
			escaped = true
			continue
		}
		if quote != 0 {
			if character == quote {
				quote = 0
			}
			continue
		}
		if character == '\'' || character == '"' {
			quote = character
			continue
		}
		if character == '(' {
			depth++
			continue
		}
		if character == ')' {
			depth--
			if depth == 0 {
				return string(runes[start : index+1]), index, nil
			}
		}
	}
	return "", start, errors.New("unterminated shell command substitution")
}

func consumeS7BacktickSubstitution(runes []rune, start int) (string, int, error) {
	escaped := false
	for index := start + 1; index < len(runes); index++ {
		if escaped {
			escaped = false
			continue
		}
		if runes[index] == '\\' {
			escaped = true
			continue
		}
		if runes[index] == '`' {
			return string(runes[start : index+1]), index, nil
		}
	}
	return "", start, errors.New("unterminated backtick shell substitution")
}

func parseS7CITimeoutSteps(workflow string) ([]s7CITimeoutStep, error) {
	lines := strings.Split(workflow, "\n")
	var (
		steps         []s7CITimeoutStep
		current       *s7CITimeoutStep
		job           string
		inJobs        bool
		inSteps       bool
		stepsIndent   = -1
		itemIndent    = -1
		contentIndent = -1
		blockRun      bool
		blockLines    []string
		blockEnv      bool
		blockInputs   bool
	)
	closeBlock := func() {
		if blockRun && current != nil {
			current.run = strings.Join(blockLines, "\n")
		}
		blockRun = false
		blockLines = nil
	}
	flush := func() {
		closeBlock()
		blockEnv = false
		blockInputs = false
		if current != nil {
			steps = append(steps, *current)
			current = nil
		}
	}
	for _, raw := range lines {
		trimmed := strings.TrimSpace(raw)
		indent := len(raw) - len(strings.TrimLeft(raw, " "))
		if blockRun {
			if trimmed == "" {
				blockLines = append(blockLines, "")
				continue
			}
			if indent > contentIndent {
				blockLines = append(blockLines, raw[min(contentIndent+2, indent):])
				continue
			}
			closeBlock()
		}
		if blockEnv {
			if trimmed == "" || strings.HasPrefix(trimmed, "#") {
				continue
			}
			if current != nil && indent == contentIndent+2 {
				key, value, ok := strings.Cut(trimmed, ":")
				if !ok {
					return nil, errors.New("workflow step environment entry is malformed")
				}
				key = strings.TrimSpace(key)
				if strings.HasPrefix(key, `"`) || strings.HasPrefix(key, `'`) {
					return nil, errors.New("quoted workflow environment keys are unsupported")
				}
				if _, duplicate := current.environment[key]; duplicate {
					return nil, fmt.Errorf(
						"workflow environment key %q is duplicated",
						key,
					)
				}
				current.environment[key] =
					normalizeS7CIScalar(strings.TrimSpace(value))
				continue
			}
			if indent > contentIndent {
				return nil, errors.New("workflow step environment nesting is unsupported")
			}
			blockEnv = false
		}
		if blockInputs {
			if trimmed == "" || strings.HasPrefix(trimmed, "#") {
				continue
			}
			if current != nil && indent == contentIndent+2 {
				key, value, ok := strings.Cut(trimmed, ":")
				if !ok {
					return nil, errors.New("workflow step input entry is malformed")
				}
				key = strings.TrimSpace(key)
				if strings.HasPrefix(key, `"`) || strings.HasPrefix(key, `'`) {
					return nil, errors.New("quoted workflow input keys are unsupported")
				}
				if _, duplicate := current.inputs[key]; duplicate {
					return nil, fmt.Errorf("workflow input key %q is duplicated", key)
				}
				current.inputs[key] = normalizeS7CIScalar(strings.TrimSpace(value))
				continue
			}
			if indent > contentIndent {
				return nil, errors.New("workflow step input nesting is unsupported")
			}
			blockInputs = false
		}
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}
		if indent == 0 {
			flush()
			inSteps = false
			inJobs = trimmed == "jobs:"
			continue
		}
		if inJobs && indent == 2 && strings.HasSuffix(trimmed, ":") &&
			!strings.HasPrefix(trimmed, "-") {
			flush()
			inSteps = false
			job = strings.TrimSuffix(trimmed, ":")
			continue
		}
		if inJobs && indent == 4 && trimmed == "steps:" {
			flush()
			inSteps = true
			stepsIndent = indent
			itemIndent = -1
			continue
		}
		if !inSteps {
			continue
		}
		if indent <= stepsIndent {
			flush()
			inSteps = false
			continue
		}
		if (trimmed == "-" || strings.HasPrefix(trimmed, "- #")) &&
			(itemIndent == -1 || indent == itemIndent) {
			return nil, errors.New("standalone workflow step markers are unsupported")
		}
		if strings.HasPrefix(trimmed, "- ") &&
			(itemIndent == -1 || indent == itemIndent) {
			flush()
			itemIndent = indent
			contentIndent = indent + 2
			current = &s7CITimeoutStep{
				job:         job,
				environment: map[string]string{},
				inputs:      map[string]string{},
				keys:        map[string]int{},
			}
			trimmed = strings.TrimSpace(strings.TrimPrefix(trimmed, "-"))
			indent = contentIndent
		}
		if current == nil || indent != contentIndent {
			continue
		}
		key, value, ok := strings.Cut(trimmed, ":")
		if !ok {
			return nil, fmt.Errorf("workflow step entry is malformed: %q", trimmed)
		}
		key = strings.TrimSpace(key)
		if key == "" || strings.HasPrefix(key, "?") {
			return nil, fmt.Errorf("explicit workflow step keys are unsupported: %q", trimmed)
		}
		if strings.HasPrefix(key, `"`) || strings.HasPrefix(key, `'`) {
			return nil, errors.New("quoted workflow step keys are unsupported")
		}
		current.keys[key]++
		value = strings.TrimSpace(value)
		rawValue := value
		if value == "|" || value == ">" || value == "|-" {
			if key == "run" {
				current.runStyle = value
				blockRun = true
				blockLines = nil
			}
			continue
		}
		if key == "env" && value == "" {
			blockEnv = true
			continue
		}
		if key == "with" && value == "" {
			blockInputs = true
			continue
		}
		value = normalizeS7CIScalar(value)
		switch key {
		case "name":
			current.name = value
		case "if":
			current.condition = value
		case "continue-on-error":
			current.continueOnError = rawValue
		case "shell":
			current.shell = value
		case "uses":
			current.uses = value
		case "run":
			current.run = value
		}
	}
	flush()
	if len(steps) == 0 {
		return nil, errors.New("no workflow steps parsed")
	}
	return steps, nil
}

func normalizeS7CIScalar(value string) string {
	if len(value) >= 2 && value[0] == value[len(value)-1] &&
		(value[0] == '"' || value[0] == '\'') {
		return value[1 : len(value)-1]
	}
	if index := strings.Index(value, " #"); index >= 0 {
		return strings.TrimSpace(value[:index])
	}
	return value
}

func normalizeS7CICondition(value string) string {
	value = strings.TrimSpace(value)
	if strings.HasPrefix(value, "${{") && strings.HasSuffix(value, "}}") {
		value = strings.TrimSpace(strings.TrimSuffix(strings.TrimPrefix(value, "${{"), "}}"))
	}
	return strings.Join(strings.Fields(value), " ")
}

func classifyS7CIContinueOnError(value string) string {
	switch strings.TrimSpace(value) {
	case "", "false":
		return "blocking"
	case "true":
		return "allowed-failure"
	default:
		return "nonliteral"
	}
}
