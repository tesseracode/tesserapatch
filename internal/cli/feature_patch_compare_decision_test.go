//go:build (darwin && !ios) || (linux && !android)

package cli

import (
	"bytes"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/iotest"

	"github.com/tesseracode/tesserapatch/internal/bindingcorrect"
	"github.com/tesseracode/tesserapatch/internal/recipereceipt"
)

func TestCompareDecisionFraming(t *testing.T) {
	record, q := strings.Repeat("r", 64<<10), strings.Repeat("q", 8<<20)
	for _, lf := range []string{"", "\n"} {
		raw := strings.Repeat(record+"\n", 3) + q + lf
		in, err := readDecisionInputs(strings.NewReader(raw))
		if err != nil || string(in.EffectReview) != record || string(in.BindingReview) != record || string(in.Decision) != record || string(in.Request) != q+lf {
			t.Fatal("lost maximum input", err)
		}
	}
	in, err := readDecisionInputs(iotest.OneByteReader(strings.NewReader(" a\r\n b\nc \n q\r\n")))
	if err != nil || string(in.EffectReview) != " a\r" || string(in.BindingReview) != " b" || string(in.Decision) != "c " || string(in.Request) != " q\r\n" {
		t.Fatal("normalized input", err)
	}
	for i := range 4 {
		for _, bad := range []string{"", record + "x"} {
			fields := []string{"a", "b", "c", "q"}
			if i == 3 && bad != "" {
				bad = q + "x"
			}
			fields[i] = bad
			if _, err := readDecisionInputs(strings.NewReader(strings.Join(fields, "\n") + "\n")); err == nil {
				t.Fatalf("accepted field %d length %d", i, len(bad))
			}
		}
	}
	for _, raw := range []string{"a\nb\nc", "a\nb\nc\n", "a\nb\nc\nq\n\n", "a\nb\nc\nq\nmore", "a\nb\nc\n" + q + "x"} {
		if _, err := readDecisionInputs(strings.NewReader(raw)); err == nil {
			t.Fatal("accepted bad framing")
		}
	}
	over := strings.NewReader(record + "xxxx")
	if _, err := readDecisionInputs(over); err == nil || over.Len() != 3 {
		t.Fatal("unbounded record read")
	}
}

func TestCompareDecisionOutput(t *testing.T) {
	for _, tc := range []struct {
		result bindingcorrect.EffectDecisionResult
		want   string
	}{
		{bindingcorrect.EffectDecisionResult{Status: bindingcorrect.DecisionMatch}, `"match","Contradicted":null,"Unknown":null`},
		{bindingcorrect.EffectDecisionResult{Status: bindingcorrect.DecisionUnavailable, Unknown: []string{"u"}}, `"unavailable","Contradicted":null,"Unknown":["u"]`},
		{bindingcorrect.EffectDecisionResult{Status: bindingcorrect.DecisionContradiction, Contradicted: []string{"c"}, Unknown: []string{"u"}}, `"contradiction","Contradicted":["c"],"Unknown":["u"]`},
	} {
		var out bytes.Buffer
		err := writeDecisionComparison(&out, tc.result)
		var exit *ExitCodeError
		if tc.result.Status == bindingcorrect.DecisionMatch {
			if err != nil {
				t.Fatal(err)
			}
		} else if !errors.As(err, &exit) || exit.Code != 2 {
			t.Fatal(err)
		}
		if out.String() != `{"Schema":"tpatch/decision-comparison/v1","Status":`+tc.want+"}\n" {
			t.Fatal(out.String())
		}
	}
}

func TestCompareDecisionCLI(t *testing.T) {
	dir, root := cbLanding(t, true)
	pin := strings.TrimSpace(cbGitOut(t, root, nil, "rev-parse", "HEAD"))
	sum := recipereceipt.DigestOf([]byte("SECRET"))
	flags := []string{"--json", "--pin=" + pin, "--decision-sha256=" + sum.SHA256, "--decision-length=6"}
	run := func(in io.Reader, w io.Writer, args ...string) (string, string, int) {
		return cbZeroWrite(t, dir, func() (string, string, int) {
			cmd := buildRootCmd()
			var out, stderr bytes.Buffer
			if w == nil {
				w = &out
			}
			cmd.SetIn(in)
			cmd.SetOut(w)
			cmd.SetErr(&stderr)
			cmd.SetArgs(append([]string{"feature", "patch", "compare-decision", "--path", filepath.Join(root, "src")}, args...))
			code := execute(cmd, &stderr)
			if strings.Contains(out.String()+stderr.String(), "SECRET") {
				t.Fatal("leaked input")
			}
			return out.String(), stderr.String(), code
		})
	}
	const raw = "SECRET\nSECRET\nSECRET\nSECRET"
	for _, lf := range []string{"", "\n"} {
		out, stderr, code := run(strings.NewReader(raw+lf), nil, flags...)
		if code != 2 || !strings.Contains(out, `"Status":"contradiction"`) || !strings.Contains(out, "invalid effect request") || strings.Contains(out, "selected decision mismatch") {
			t.Fatalf("%d %s %s", code, stderr, out)
		}
	}
	out, _, code := run(strings.NewReader(raw), nil, append(flags[:3:3], "--decision-length=7")...)
	if code != 2 || !strings.Contains(out, "selected decision mismatch") {
		t.Fatal(code, out)
	}
	bad := [][]string{}
	for i, flag := range flags {
		bad = append(bad, append(flags[:i:i], flags[i+1:]...))
		if i > 0 {
			bad = append(bad, append(flags, flag))
		}
	}
	for _, extra := range []string{"--accept", "--discard-prepared", "SECRET", "--SECRET", "--json=SECRET"} {
		bad = append(bad, append(flags, extra))
	}
	for i, values := range map[int][]string{1: {"HEAD", pin[:12], strings.Repeat("A", 40)}, 2: {"SECRET", strings.Repeat("B", 64)}, 3: {"0", "-1", "+1", "0x6", "18446744073709551616", "SECRET"}} {
		for _, v := range values {
			a := append([]string(nil), flags...)
			name, _, _ := strings.Cut(a[i], "=")
			a[i] = name + "=" + v
			bad = append(bad, a)
		}
	}
	for _, args := range bad {
		in := strings.NewReader(raw)
		if out, stderr, code := run(in, nil, args...); code != 1 || out != "" || in.Len() != len(raw) {
			t.Fatalf("bad flags: %v %d %s", args, code, stderr)
		}
	}
	device, err := os.Open(os.DevNull)
	if err != nil {
		t.Fatal(err)
	}
	defer device.Close()
	fault := errors.New("SECRET")
	for _, in := range []io.Reader{device, strings.NewReader(raw + "\n\n"), iotest.ErrReader(fault), io.MultiReader(strings.NewReader(raw), iotest.ErrReader(fault))} {
		if out, _, code := run(in, nil, flags...); code != 1 || out != "" {
			t.Fatal(code, out)
		}
	}
	for _, fail := range []error{nil, fault} {
		if _, _, code := run(strings.NewReader(raw), effectShortWriter{fail}, flags...); code != 1 {
			t.Fatal(code)
		}
	}
	spWrite(t, filepath.Join(root, ".tpatch/local/identity-receipts/demo/binding-correction/journal.json"), "{}")
	in := strings.NewReader(raw)
	if out, stderr, code := run(in, nil, flags...); code != 2 || out != "" || !strings.Contains(stderr, "recovery-") || in.Len() != len(raw) {
		t.Fatal(code, out, stderr)
	}
}
