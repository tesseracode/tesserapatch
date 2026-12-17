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
