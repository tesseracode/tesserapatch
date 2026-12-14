package receiptpub

import (
	"bytes"
	"reflect"
	"strings"
	"testing"

	rr "github.com/tesseracode/tesserapatch/internal/recipereceipt"
)

func testJournal(t *testing.T) Journal {
	t.Helper()
	v, err := validateRequest(testRequest(t, testLane, "codec"))
	if err != nil {
		t.Fatal(err)
	}
	return v.journal(PhasePrepared, identity{Dev: 7, Ino: 11}, identity{Dev: 7, Ino: 13}, 17)
}

// mutateJournal re-encodes j's value after edit, canonically plus LF.
func mutateJournal(t *testing.T, j Journal, edit func(*rr.Value)) []byte {
	t.Helper()
	v := j.value()
	edit(&v)
	b, err := rr.Canonical(v)
	if err != nil {
		t.Fatal(err)
	}
	return append(b, '\n')
}

func setMember(v *rr.Value, path []string, val rr.Value) {
	for i := range v.Members {
		if v.Members[i].Key == path[0] {
			if len(path) == 1 {
				v.Members[i].Value = val
			} else {
				setMember(&v.Members[i].Value, path[1:], val)
			}
			return
		}
	}
	if len(path) == 1 {
		v.Members = append(v.Members, rr.M(path[0], val))
	}
}

func dropMember(v *rr.Value, key string) {
	out := v.Members[:0]
	for _, m := range v.Members {
		if m.Key != key {
			out = append(out, m)
		}
	}
	v.Members = out
}

func TestReceiptPubJournalRoundTrip(t *testing.T) {
	j := testJournal(t)
	for _, phase := range []Phase{PhasePrepared, PhaseInstalled} {
		enc, err := j.withPhase(phase).encode()
		if err != nil {
			t.Fatal(err)
		}
		if enc[len(enc)-1] != '\n' || bytes.Count(enc, []byte("\n")) != 1 {
			t.Fatalf("journal is not canonical plus one LF: %q", enc)
		}
		got, err := decodeJournal(enc)
		if err != nil {
			t.Fatalf("decode %s: %v", phase, err)
		}
		if !reflect.DeepEqual(got, j.withPhase(phase)) {
			t.Fatalf("round trip differs:\n got %+v\nwant %+v", got, j.withPhase(phase))
		}
		if got.Inputs[0].Name != "base" || got.Inputs[1].Name != "patch" {
			t.Fatalf("inputs are not sorted: %+v", got.Inputs)
		}
		again, _ := got.encode()
		if !bytes.Equal(again, enc) {
			t.Fatal("re-encoding is not stable")
		}
	}
}

func TestReceiptPubJournalRejectsMalformedAndPartial(t *testing.T) {
	j := testJournal(t)
	enc, err := j.encode()
	if err != nil {
		t.Fatal(err)
	}
	body := enc[:len(enc)-1]
	cases := map[string][]byte{
		"empty":            nil,
		"no-lf":            body,
		"two-lf":           append(append([]byte{}, enc...), '\n'),
		"crlf":             append(append([]byte{}, body...), '\r', '\n'),
		"partial":          append(append([]byte{}, body[:len(body)/2]...), '\n'),
		"partial-no-lf":    body[:len(body)-1],
		"noncanonical":     append(bytes.Replace(body, []byte(`":`), []byte(`": `), 1), '\n'),
		"trailing-json":    append(append(append([]byte{}, body...), []byte(" {}")...), '\n'),
		"not-object":       []byte("[]\n"),
		"oversize":         append(bytes.Repeat([]byte(" "), MaxJournalBytes), '\n'),
		"unknown-key":      mutateJournal(t, j, func(v *rr.Value) { setMember(v, []string{"command"}, rr.Str("rm")) }),
		"missing-key":      mutateJournal(t, j, func(v *rr.Value) { dropMember(v, "preview_context_sha256") }),
		"bad-format":       mutateJournal(t, j, func(v *rr.Value) { setMember(v, []string{"format"}, rr.Str("other")) }),
		"bad-version":      mutateJournal(t, j, func(v *rr.Value) { setMember(v, []string{"version"}, rr.Uint(2)) }),
		"bad-phase":        mutateJournal(t, j, func(v *rr.Value) { setMember(v, []string{"phase"}, rr.Str("done")) }),
		"phase-type":       mutateJournal(t, j, func(v *rr.Value) { setMember(v, []string{"phase"}, rr.Uint(1)) }),
		"bad-receipt":      mutateJournal(t, j, func(v *rr.Value) { setMember(v, []string{"receipt_id"}, rr.Str("ir_x")) }),
		"bad-digest":       mutateJournal(t, j, func(v *rr.Value) { setMember(v, []string{"final", "sha256"}, rr.Str("AB")) }),
		"original-present": mutateJournal(t, j, func(v *rr.Value) { setMember(v, []string{"final", "original"}, rr.Str("present")) }),
		"mode-high":        mutateJournal(t, j, func(v *rr.Value) { setMember(v, []string{"final", "mode"}, rr.Uint(0o4644)) }),
		"mode-unreadable":  mutateJournal(t, j, func(v *rr.Value) { setMember(v, []string{"final", "mode"}, rr.Uint(0o200)) }),
		"length-over":      mutateJournal(t, j, func(v *rr.Value) { setMember(v, []string{"final", "length"}, rr.Uint(MaxFinalBytes+1)) }),
		"stage-name":       mutateJournal(t, j, func(v *rr.Value) { setMember(v, []string{"stage", "name"}, rr.Str("stage-"+strings.Repeat("0", 64))) }),
		"lane-escape":      mutateJournal(t, j, func(v *rr.Value) { setMember(v, []string{"lane"}, rr.Str(LaneRoot+"/../x")) }),
		"final-escape":     mutateJournal(t, j, func(v *rr.Value) { setMember(v, []string{"final", "path"}, rr.Str("/etc/passwd")) }),
		"dir-extra":        mutateJournal(t, j, func(v *rr.Value) { setMember(v, []string{"lane_dir", "path"}, rr.Str("x")) }),
		"inputs-unsorted": mutateJournal(t, j, func(v *rr.Value) {
			setMember(v, []string{"inputs"}, rr.Arr(
				rr.Obj(rr.M("name", rr.Str("z")), rr.M("sha256", rr.Str(sha256Hex(nil)))),
				rr.Obj(rr.M("name", rr.Str("a")), rr.M("sha256", rr.Str(sha256Hex(nil)))),
			))
		}),
		"inputs-duplicate": mutateJournal(t, j, func(v *rr.Value) {
			in := rr.Obj(rr.M("name", rr.Str("a")), rr.M("sha256", rr.Str(sha256Hex(nil))))
			setMember(v, []string{"inputs"}, rr.Arr(in, in))
		}),
		"input-path": mutateJournal(t, j, func(v *rr.Value) {
			setMember(v, []string{"inputs"}, rr.Arr(rr.Obj(rr.M("name", rr.Str("a/b")), rr.M("sha256", rr.Str(sha256Hex(nil))))))
		}),
	}
	for name, data := range cases {
		t.Run(name, func(t *testing.T) {
			if _, err := decodeJournal(data); err == nil {
				t.Fatalf("decodeJournal accepted %s", name)
			}
		})
	}
}

func TestReceiptPubRequestValidation(t *testing.T) {
	good := testRequest(t, testLane, "validation")
	if _, err := validateRequest(good); err != nil {
		t.Fatalf("valid request refused: %v", err)
	}
	otherFinal, otherID := buildFinal(t, "other-feature", testKind, "x")
	cases := map[string]struct {
		edit func(*Request)
		code Code
	}{
		"bad-slug":          {func(r *Request) { r.Slug = "Bad Slug" }, CodeUsage},
		"bad-kind":          {func(r *Request) { r.Kind = "Kind" }, CodeUsage},
		"lane-absolute":     {func(r *Request) { r.LaneRel = "/" + testLane }, CodeUsage},
		"lane-dotdot":       {func(r *Request) { r.LaneRel = LaneRoot + "/" + testSlug + "/../x" }, CodeUsage},
		"lane-empty-comp":   {func(r *Request) { r.LaneRel = LaneRoot + "//" + testSlug + "/x" }, CodeUsage},
		"lane-backslash":    {func(r *Request) { r.LaneRel = LaneRoot + "/" + testSlug + "\\x" }, CodeUsage},
		"lane-outside":      {func(r *Request) { r.LaneRel = "local/identity-receipts/" + testSlug + "/x" }, CodeUsage},
		"lane-other-slug":   {func(r *Request) { r.LaneRel = LaneRoot + "/other/x" }, CodeUsage},
		"lane-reserved":     {func(r *Request) { r.LaneRel = LaneRoot + "/" + testSlug + "/recipe-txn" }, CodeUsage},
		"lane-too-deep":     {func(r *Request) { r.LaneRel = testLane + "/deeper" }, CodeUsage},
		"final-wrong-kind":  {func(r *Request) { r.FinalRel = strings.Replace(testFinal, testKind, "other", 1) }, CodeUsage},
		"final-leaf":        {func(r *Request) { r.FinalRel = strings.TrimSuffix(testFinal, ".json") + ".txt" }, CodeUsage},
		"final-dot":         {func(r *Request) { r.FinalRel = strings.Replace(testFinal, "artifacts", ".", 1) }, CodeUsage},
		"bad-id":            {func(r *Request) { r.ReceiptID = "pg_123" }, CodeUsage},
		"mode-setuid":       {func(r *Request) { r.FinalMode |= 0o4000 }, CodeUsage},
		"mode-unreadable":   {func(r *Request) { r.FinalMode = 0o200 }, CodeUsage},
		"bad-context":       {func(r *Request) { r.ContextDigest = "x" }, CodeUsage},
		"bad-input-name":    {func(r *Request) { r.Inputs[0].Name = "../x" }, CodeUsage},
		"bad-input-digest":  {func(r *Request) { r.Inputs[0].SHA256 = "x" }, CodeUsage},
		"duplicate-input":   {func(r *Request) { r.Inputs[1].Name = r.Inputs[0].Name }, CodeUsage},
		"too-many-inputs":   {func(r *Request) { r.Inputs = make([]Input, MaxInputs+1) }, CodeLimitExceeded},
		"final-oversize":    {func(r *Request) { r.Final = make([]byte, MaxFinalBytes+1) }, CodeLimitExceeded},
		"final-no-lf":       {func(r *Request) { r.Final = r.Final[:len(r.Final)-1] }, CodeEnvelopeInvalid},
		"final-two-lf":      {func(r *Request) { r.Final = append(r.Final, '\n') }, CodeEnvelopeInvalid},
		"final-noncanon":    {func(r *Request) { r.Final = append([]byte(" "), r.Final...) }, CodeEnvelopeInvalid},
		"final-other-slug":  {func(r *Request) { r.Final, r.ReceiptID = otherFinal, otherID }, CodeEnvelopeInvalid},
		"id-not-recomputed": {func(r *Request) { r.ReceiptID = "ir_" + strings.Repeat("a", 64) }, CodeEnvelopeInvalid},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			r := testRequest(t, testLane, "validation")
			c.edit(&r)
			_, err := validateRequest(r)
			wantCode(t, err, c.code)
		})
	}
}

func TestReceiptPubEnvelopeShape(t *testing.T) {
	base := rr.Obj(
		rr.M("version", rr.Uint(1)),
		rr.M("validation_version", rr.Uint(1)),
		rr.M("kind", rr.Str(testKind)),
		rr.M("feature", rr.Str(testSlug)),
		rr.M("object_format", rr.Str("sha256")),
		rr.M("payload", rr.Obj()),
	)
	encode := func(edit func(*rr.Value)) ([]byte, string) {
		v := base
		v.Members = append([]rr.Member{}, base.Members...)
		edit(&v)
		without, err := rr.Canonical(v)
		if err != nil {
			t.Fatal(err)
		}
		id := rr.ReceiptID(without)
		v.Members = append(v.Members, rr.M("receipt_id", rr.Str(id)))
		full, err := rr.Canonical(v)
		if err != nil {
			t.Fatal(err)
		}
		return append(full, '\n'), id
	}
	if final, id := encode(func(*rr.Value) {}); checkEnvelope(final, testKind, testSlug, id) != nil {
		t.Fatal("a valid sha256 envelope was refused")
	}
	for name, edit := range map[string]func(*rr.Value){
		"extra-member":      func(v *rr.Value) { setMember(v, []string{"note"}, rr.Str("x")) },
		"missing-payload":   func(v *rr.Value) { dropMember(v, "payload") },
		"payload-string":    func(v *rr.Value) { setMember(v, []string{"payload"}, rr.Str("x")) },
		"version-2":         func(v *rr.Value) { setMember(v, []string{"version"}, rr.Uint(2)) },
		"validation-2":      func(v *rr.Value) { setMember(v, []string{"validation_version"}, rr.Uint(2)) },
		"object-format-md5": func(v *rr.Value) { setMember(v, []string{"object_format"}, rr.Str("md5")) },
		"kind-other":        func(v *rr.Value) { setMember(v, []string{"kind"}, rr.Str("other")) },
	} {
		t.Run(name, func(t *testing.T) {
			final, id := encode(edit)
			wantCode(t, checkEnvelope(final, testKind, testSlug, id), CodeEnvelopeInvalid)
		})
	}
}

// A request whose worst-case journal exceeds 2 MiB refuses before any
// write, even though each input is individually valid.
func TestReceiptPubJournalOverflowRefusesBeforeMutation(t *testing.T) {
	f := newFixture(t)
	inputs := make([]Input, MaxInputs)
	for i := range inputs {
		name := strings.Repeat("n", MaxInputNameBytes-6) + "-" + leftPad(i)
		inputs[i] = Input{Name: name, SHA256: sha256Hex([]byte(name))}
	}
	f.req.Inputs = inputs
	before := snapshot(t, f.dir)
	_, err := f.publish()
	wantCode(t, err, CodeLimitExceeded)
	assertUnchanged(t, before, snapshot(t, f.dir))
	f.req.Final = make([]byte, MaxFinalBytes+1)
	f.req.Inputs = nil
	_, err = f.publish()
	wantCode(t, err, CodeLimitExceeded)
	assertUnchanged(t, before, snapshot(t, f.dir))
}

func leftPad(i int) string {
	s := strings.Repeat("0", 5)
	n := []byte(s)
	for p := len(n) - 1; p >= 0 && i > 0; p-- {
		n[p] = byte('0' + i%10)
		i /= 10
	}
	return string(n)
}
