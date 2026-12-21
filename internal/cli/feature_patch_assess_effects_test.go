//go:build (darwin && !ios) || (linux && !android)

package cli

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/iotest"

	"github.com/tesseracode/tesserapatch/internal/bindingcorrect"
)

type effectShortWriter struct{ err error }

func (w effectShortWriter) Write(p []byte) (int, error) { return len(p) - 1, w.err }

func TestAssessEffectsBounds(t *testing.T) {
	full := strings.Repeat("x", 8<<20)
	for _, suffix := range []string{"", "\n", "x", "x\n", "\n\n"} {
		in := strings.NewReader(full + suffix)
		got, err := readEffectRequest(in)
		if suffix == "" || suffix == "\n" {
			if err != nil || string(got) != full {
				t.Fatal("lost maximum request")
			}
		} else if err == nil {
			t.Fatal("accepted oversized request")
		}
	}
}

func TestAssessEffectsFileLimit(t *testing.T) {
	t.Run("recipe", func(t *testing.T) { checkEffectFileLimit(t, 8_770_397, 0) })
	t.Run("manifest", func(t *testing.T) { checkEffectFileLimit(t, 0, 9<<20) })
}

func checkEffectFileLimit(t *testing.T, recipeSize, manifestSize int) {
	_, root := cbLandingSized(t, true, recipeSize, manifestSize)
	pin := strings.TrimSpace(cbGitOut(t, root, nil, "rev-parse", "HEAD"))
	doc, err := os.ReadFile("../../docs/dependencies.md")
	if err != nil {
		t.Fatal(err)
	}
	_, rest, _ := strings.Cut(string(doc), "tpatch feature patch assess-effects --json <<EOF\n")
	example, _, _ := strings.Cut(rest, "\nEOF\n")
	for _, tc := range []struct {
		flag string
		code int
	}{{"", 2}, {"9", 0}, {"8", 2}, {"16", 0}, {"17", 1}, {"7", 1}, {"9.5", 1}} {
		cmd := buildRootCmd()
		args := []string{"feature", "patch", "assess-effects", "--json", "--path", root}
		if tc.flag != "" {
			args = append(args, "--max-file-mib", tc.flag)
		}
		cmd.SetArgs(args)
		cmd.SetIn(strings.NewReader(strings.ReplaceAll(example, "$pin", pin)))
		var out, stderr bytes.Buffer
		cmd.SetOut(&out)
		cmd.SetErr(&stderr)
		code := execute(cmd, &stderr)
		var report bindingcorrect.EffectReport
		if code != tc.code || code == 1 && out.Len() != 0 ||
			code != 1 && json.Unmarshal(out.Bytes(), &report) != nil ||
			code == 2 && (len(report.Checks) != 0 || !strings.Contains(out.String(), "limit-exceeded")) ||
			code == 0 && len(report.Checks) != 2 {
			t.Fatalf("limit %q: exit %d: %s %.700s", tc.flag, code, stderr.String(), out.String())
		}
	}
}

func TestAssessEffectsCLI(t *testing.T) {
	for _, args := range [][]string{{"feature", "patch", "--help"}, {"feature", "patch", "assess-effects", "--help"}} {
		out, _, code := runCmdExit(args...)
		if code != 0 || !strings.Contains(out, "assess-effects") || len(args) == 4 && !strings.Contains(out, bindingcorrect.EffectRequestV1) {
			t.Fatal(out)
		}
	}
	dir, root := cbLanding(t, true)
	pin := strings.TrimSpace(cbGitOut(t, root, nil, "rev-parse", "HEAD"))
	doc, err := os.ReadFile("../../docs/dependencies.md")
	if err != nil {
		t.Fatal(err)
	}
	_, rest, ok := strings.Cut(string(doc), "tpatch feature patch assess-effects --json <<EOF\n")
	example, _, end := strings.Cut(rest, "\nEOF\n")
	if !ok || !end {
		t.Fatal("missing public example")
	}
	raw := strings.ReplaceAll(example, "$pin", pin)
	run := func(in io.Reader, w io.Writer, flags ...string) (string, string, int) {
		return cbZeroWrite(t, dir, func() (string, string, int) {
			cmd := buildRootCmd()
			var out, stderr bytes.Buffer
			if w == nil {
				w = &out
			}
			cmd.SetIn(in)
			cmd.SetOut(w)
			cmd.SetErr(&stderr)
			cmd.SetArgs(append([]string{"feature", "patch", "assess-effects", "--path", filepath.Join(root, "src")}, flags...))
			code := execute(cmd, &stderr)
			if strings.Contains(out.String()+stderr.String(), "SECRET") {
				t.Fatal("leaked evidence")
			}
			return out.String(), stderr.String(), code
		})
	}
	selector := "--allow-unverified-supersedes=" + pin + ":demo:old"
	for _, flags := range [][]string{
		{"--json", selector},
		{"--json", "--allow-unverified-supersedes="},
		{"--json", "--max-total-mib=64", "--allow-unverified-supersedes="},
		{"--json", "--max-total-mib=64", selector, "--allow-unverified-supersedes="},
		{"--json", "--max-total-mib=64", selector, selector},
		{"--json", "--max-total-mib=64", "--allow-unverified-supersedes=*"},
	} {
		if out, _, code := run(strings.NewReader(raw), nil, flags...); code != 1 || out != "" {
			t.Errorf("flags %v: exit %d, stdout bytes %d", flags, code, len(out))
		}
	}
	outGap, _, gapCode := run(strings.NewReader(raw), nil, "--json", "--max-total-mib=64", selector)
	var gap bindingcorrect.EffectPlanDiagnostic
	if gapCode != 2 || json.Unmarshal([]byte(outGap), &gap) != nil || gap.Schema != "tpatch/supersession-diagnostic/v1" || len(gap.UnmatchedSelectors) != 1 || len(gap.Unknown) == 0 || strings.Contains(outGap, `"Checks"`) {
		t.Fatal(gapCode, outGap)
	}
	for _, tc := range []struct {
		input string
		code  int
	}{
		{raw + "\n", 0}, {raw, 0}, {strings.Replace(raw, `"Number":1`, `"Number":2`, 1), 2},
		{strings.Replace(raw, `"demo"`, `"absent"`, 1), 2},
	} {
		out, stderr, code := run(iotest.OneByteReader(strings.NewReader(tc.input)), nil, "--json")
		var r bindingcorrect.EffectReport
		if code != tc.code || !strings.HasSuffix(out, "\n") || json.Unmarshal([]byte(out), &r) != nil || r.Schema != bindingcorrect.EffectReportV1 || r.Stage != "plan" ||
			code == 0 && (stderr != "" || r.Candidate.Commit != pin || len(r.Checks) != 2) ||
			code == 2 && strings.Contains(tc.input, `"absent"`) && len(r.Unknown) == 0 ||
			code == 2 && strings.Contains(tc.input, `"Number":2`) && len(r.Contradicted) == 0 {
			t.Fatalf("%d %s %s", code, stderr, out)
		}
	}
	for _, bad := range []string{"", "SECRET", raw[:len(raw)-1], raw + "\n\n", raw + "\r\n", " " + raw, raw + raw, strings.Replace(raw, pin, "HEAD", 1), strings.Replace(raw, "plan", "", 1)} {
		if out, _, code := run(strings.NewReader(bad), nil, "--json"); code != 1 || out != "" {
			t.Fatalf("bad input: %d %s", code, out)
		}
		for _, total := range []string{"63", "10241", "64.5", "", "-1"} {
			if out, _, code := run(strings.NewReader(raw), nil, "--json", "--max-total-mib="+total); code != 1 || out != "" {
				t.Fatal(total, code, out)
			}
		}
		if out, _, code := run(strings.NewReader(raw), nil, "--json", "--max-total-mib=64", "--max-total-mib=64"); code != 1 || out != "" {
			t.Fatal(code, out)
		}
		for _, input := range []string{raw, strings.Replace(raw, `"demo"`, `"absent"`, 1)} {
			out, stderr, code := run(strings.NewReader(input), nil, "--json", "--max-total-mib=10240", "--max-file-mib=9")
			var d bindingcorrect.EffectPlanDiagnostic
			if json.Unmarshal([]byte(out), &d) != nil || d.Schema != "tpatch/effect-plan-diagnostic/v1" || d.Pin != pin || d.MaxTotalBytes != 10240<<20 || d.MaxFileBytes != 9<<20 || d.MaxOtherBytes != 64<<20 || d.ChargedBytes <= d.HistoryBlobBytes || strings.Contains(out, `"Checks"`) ||
				input == raw && (code != 0 || d.CheckCount != 2 || d.HistoryBlobBytes == 0) || input != raw && (code != 2 || len(d.Unknown) == 0) {
				t.Fatalf("diagnostic %d %s %s", code, stderr, out)
			}
		}
	}
	for _, flags := range [][]string{nil, {"--json=false"}, {"--json", "SECRET"}, {"--json", "--accept"}, {"--json", "--discard-prepared"}} {
		if _, _, code := run(strings.NewReader(raw), nil, flags...); code != 1 {
			t.Fatalf("flags %v: %d", flags, code)
		}
	}
	fault := errors.New("SECRET")
	device, err := os.Open(os.DevNull)
	if err != nil {
		t.Fatal(err)
	}
	defer device.Close()
	if _, stderr, code := run(device, nil, "--json"); code != 1 || !strings.Contains(stderr, "redirected stdin") {
		t.Fatalf("character device: %d %s", code, stderr)
	}
	if _, _, code := run(io.MultiReader(strings.NewReader(raw), iotest.ErrReader(fault)), nil, "--json"); code != 1 {
		t.Fatal("read failure")
	}
	for _, failure := range []error{nil, fault} {
		if _, _, code := run(strings.NewReader(raw), effectShortWriter{failure}, "--json"); code != 1 {
			t.Fatal("write failure")
		}
	}
	spWrite(t, filepath.Join(root, ".tpatch/local/identity-receipts/demo/binding-correction/journal.json"), "{}")
	in := strings.NewReader(raw)
	if out, stderr, code := run(in, nil, "--json"); code != 2 || out != "" || !strings.Contains(stderr, "recovery-") || in.Len() != len(raw) {
		t.Fatalf("barrier: %d %s %s", code, stderr, out)
	}
}
