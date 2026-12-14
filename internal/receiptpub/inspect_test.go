package receiptpub

import (
	"bytes"
	"errors"
	"os"
	"runtime"
	"strings"
	"testing"
)

// Inspect classifies without writing on every platform.
func TestReceiptPubInspectIsReadOnly(t *testing.T) {
	stageRel := testLane + "/" + stageNameFor(testRequest(t, testLane, "first").ReceiptID)
	cases := []struct {
		name   string
		setup  func(f *fixture)
		kind   StateKind
		reason Reason
		unix   bool // classification needs device/inode identity
	}{
		{"no-tpatch", func(f *fixture) { _ = os.RemoveAll(f.abs(".tpatch")) }, StateNone, "", false},
		{"empty", func(*fixture) {}, StateNone, "", false},
		{"empty-lane", func(f *fixture) { _ = os.MkdirAll(f.abs(testLane), 0o700) }, StateNone, "", false},
		{"published", func(f *fixture) { writeFile(t, f.abs(testFinal), f.req.Final, 0o644) }, StatePublished, "", false},
		{"tpatch-file", func(f *fixture) {
			_ = os.RemoveAll(f.abs(".tpatch"))
			writeFile(t, f.abs(".tpatch"), nil, 0o644)
		}, StateConflict, ReasonNotDirectory, false},
		{"final-directory", func(f *fixture) { _ = os.MkdirAll(f.abs(testFinal), 0o755) }, StateConflict, ReasonNonRegular, false},
		{"final-oversize", func(f *fixture) {
			writeFile(t, f.abs(testFinal), make([]byte, MaxFinalBytes+1), 0o644)
		}, StateConflict, ReasonOversize, false},
		{"foreign-entry", func(f *fixture) { writeFile(t, f.abs(testLane+"/notes.txt"), nil, 0o600) }, StateConflict, ReasonForeignEntry, false},
		{"two-stages", func(f *fixture) {
			writeFile(t, f.abs(stageRel), nil, 0o600)
			writeFile(t, f.abs(testLane+"/stage-"+strings.Repeat("0", 64)), nil, 0o600)
		}, StateConflict, ReasonForeignEntry, false},
		{"stage-directory", func(f *fixture) { _ = os.MkdirAll(f.abs(stageRel), 0o700) }, StateConflict, ReasonForeignStage, false},
		{"journal-directory", func(f *fixture) { _ = os.MkdirAll(f.abs(testLane+"/"+journalName), 0o700) }, StateConflict, ReasonJournalUnowned, false},
		{"residue-stage", func(f *fixture) { writeFile(t, f.abs(stageRel), f.req.Final[:10], 0o600) }, StateConflict, ReasonForeignStage, true},
		{"residue-beside-final", func(f *fixture) {
			writeFile(t, f.abs(stageRel), nil, 0o600)
			writeFile(t, f.abs(testFinal), f.req.Final, 0o644)
		}, StateConflict, ReasonResidueBesideFinal, true},
		{"foreign-stage-bytes", func(f *fixture) { writeFile(t, f.abs(stageRel), []byte("{\"other\":1}\n"), 0o600) }, StateConflict, ReasonForeignStage, true},
		{"complete-stage-other-id", func(f *fixture) {
			other := testRequest(t, testLane, "other")
			writeFile(t, f.abs(stageRel), other.Final, 0o600)
		}, StateConflict, ReasonForeignStage, true},
		{"temp-without-stage", func(f *fixture) { writeFile(t, f.abs(testLane+"/"+tempName), nil, 0o600) }, StateConflict, ReasonForeignTemp, true},
		{"temp-foreign-bytes", func(f *fixture) {
			writeFile(t, f.abs(stageRel), nil, 0o600)
			writeFile(t, f.abs(testLane+"/"+tempName), []byte("{\"feature\":\"x\""), 0o600)
		}, StateConflict, ReasonForeignTemp, true},
		{"journal-malformed", func(f *fixture) { writeFile(t, f.abs(testLane+"/"+journalName), []byte("{}\n"), 0o600) }, StateConflict, ReasonJournalMalformed, true},
		{"stage-hardlinked", func(f *fixture) {
			writeFile(t, f.abs(stageRel), nil, 0o600)
			if err := os.Link(f.abs(stageRel), f.abs(".tpatch/elsewhere")); err != nil {
				t.Skipf("hard links unavailable: %v", err)
			}
		}, StateConflict, ReasonForeignStage, true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			f := newFixture(t)
			c.setup(f)
			before := snapshot(t, f.dir)
			st := f.inspect()
			assertUnchanged(t, before, snapshot(t, f.dir))
			if c.unix && !identitySupported {
				wantState(t, st, StateConflict, ReasonIdentityUnavailable)
				return
			}
			wantState(t, st, c.kind, c.reason)
			if got := diagCodes(st.Diagnostics); (c.name == "empty-lane") != (len(got) == 1 && got[0] == DiagnosticEmptyLane) {
				t.Fatalf("diagnostics %+v", st.Diagnostics)
			}
			if c.kind == StatePublished && (st.Final == nil || st.Final.SHA256 != sha256Hex(f.req.Final)) {
				t.Fatalf("published state lacks final identity: %+v", st)
			}
		})
	}
}

func TestReceiptPubInspectRefusesSymlinks(t *testing.T) {
	for _, c := range []struct {
		name string
		link string
		dir  bool
	}{
		{"tpatch", ".tpatch", true},
		{"lane-root", ".tpatch/local", true},
		{"lane", testLane, true},
		{"final-kind-dir", strings.TrimSuffix(testFinal, "/current.json"), true},
		{"final-artifacts", ".tpatch/features/" + testSlug + "/artifacts", true},
		{"final-file", testFinal, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			f := newFixture(t)
			target := t.TempDir()
			if !c.dir {
				target += "/target.json"
				writeFile(t, target, f.req.Final, 0o644)
			}
			if c.name == "tpatch" {
				if err := os.Rename(f.abs(".tpatch"), target+"/moved"); err != nil {
					t.Fatal(err)
				}
				target += "/moved"
			}
			if err := os.MkdirAll(f.abs(c.link+"/.."), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.Symlink(target, f.abs(c.link)); err != nil {
				t.Skipf("symlinks unavailable: %v", err)
			}
			before := snapshot(t, f.dir)
			wantState(t, f.inspect(), StateConflict, ReasonSymlink)
			_, err := Publish(f.root, f.req, okRevalidate)
			wantCode(t, err, CodeConflict)
			wantCode(t, DiscardPrepared(f.root, f.req), CodeConflict)
			wantCode(t, cleanupErr(f.root, f.req.Slot(), okRecheck), CodeConflict)
			assertUnchanged(t, before, snapshot(t, f.dir))
		})
	}
}

func TestReceiptPubInspectRejectsInvalidSlot(t *testing.T) {
	f := newFixture(t)
	slot := f.req.Slot()
	slot.LaneRel = "../escape"
	_, err := Inspect(f.root, slot)
	wantCode(t, err, CodeUsage)
	_, err = Inspect(nil, f.req.Slot())
	wantCode(t, err, CodeUsage)
}

// Unsupported filesystems and cross-device pairs refuse before anything
// is created, on every platform (the statfs result is injected).
func TestReceiptPubQualificationRefusesBeforeMutation(t *testing.T) {
	cases := map[string]struct {
		fault func(string, fsInfo, error) (fsInfo, error)
		code  Code
	}{
		"unsupported-type": {func(string, fsInfo, error) (fsInfo, error) {
			return fsInfo{Name: "tmpfs", Dev: 1}, nil
		}, CodeUnsupportedFilesystem},
		"statfs-error": {func(string, fsInfo, error) (fsInfo, error) {
			return fsInfo{}, errInjected
		}, CodeUnsupportedFilesystem},
		"final-unsupported": {func(label string, _ fsInfo, _ error) (fsInfo, error) {
			return fsInfo{Name: fsExt4, Dev: 1, Supported: label == "lane"}, nil
		}, CodeUnsupportedFilesystem},
		"cross-device": {func(label string, _ fsInfo, _ error) (fsInfo, error) {
			dev := uint64(1)
			if label == "final" {
				dev = 2
			}
			return fsInfo{Name: fsAPFS, Dev: dev, Supported: true}, nil
		}, CodeCrossDevice},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			f := newFixture(t)
			statfsFault = c.fault
			before := snapshot(t, f.dir)
			_, err := f.publish()
			wantCode(t, err, c.code)
			assertUnchanged(t, before, snapshot(t, f.dir))
		})
	}
}

func TestReceiptPubFeatureMissingRefuses(t *testing.T) {
	f := newFixture(t)
	if err := os.RemoveAll(f.abs(".tpatch/features/" + testSlug)); err != nil {
		t.Fatal(err)
	}
	before := snapshot(t, f.dir)
	_, err := f.publish()
	wantCode(t, err, CodeFeatureMissing)
	assertUnchanged(t, before, snapshot(t, f.dir))
}

// Without a qualified filesystem the real platform refuses publication.
func TestReceiptPubUnqualifiedPlatformRefuses(t *testing.T) {
	if runtime.GOOS == "linux" || runtime.GOOS == "darwin" {
		t.Skip("covered by the injected-statfs refusals on qualified platforms")
	}
	f := newFixture(t)
	before := snapshot(t, f.dir)
	_, err := f.publish()
	wantCode(t, err, CodeUnsupportedFilesystem)
	assertUnchanged(t, before, snapshot(t, f.dir))
}

func TestReceiptPubMountinfoQualification(t *testing.T) {
	major, minor := linuxDevNumbers(0x803)
	if major != 8 || minor != 3 {
		t.Fatalf("dev 0x803 = %d:%d", major, minor)
	}
	// glibc makedev layout: major bits 8-19 and 44-63, minor bits 0-7 and 20-43.
	mkdev := func(major, minor uint64) uint64 {
		return (major&0xfff)<<8 | (major&0xfffff000)<<32 | minor&0xff | (minor&0xffffff00)<<12
	}
	for _, c := range [][2]uint64{{259, 0x12301}, {0x12345, 0xabcdef}, {0xfffff, 0xffffff}, {0x1000, 0}} {
		major, minor = linuxDevNumbers(mkdev(c[0], c[1]))
		if major != c[0] || minor != c[1] {
			t.Fatalf("dev %#x:%#x decoded as %#x:%#x", c[0], c[1], major, minor)
		}
	}
	table := []byte(strings.Join([]string{
		"22 1 8:3 / / rw,relatime shared:1 - ext4 /dev/sda3 rw",
		"23 22 8:4 / /home rw - ext3 /dev/sda4 rw",
		"24 22 0:21 / /tmp rw - tmpfs tmpfs rw",
		"25 22 8:5 / /a rw - ext4 /dev/sda5 rw",
		"26 22 8:5 /sub /b rw - ext2 /dev/sda5 rw",
		"",
	}, "\n"))
	for _, c := range []struct {
		dev  uint64
		name string
		ok   bool
	}{
		{0x803, fsExt4, true},
		{0x804, "ext3", false},
		{0x15, "tmpfs", false},
		{0x805, "ext2", false},
		{0x806, "unlisted-device", false},
	} {
		name, ok := ext4FromMountinfo(table, c.dev)
		if name != c.name || ok != c.ok {
			t.Errorf("dev %#x: %q %v, want %q %v", c.dev, name, ok, c.name, c.ok)
		}
	}
	if got := mountFSTypes([]byte("1 2 8:3 / / rw shared:1 master:2 - xfs /dev/x rw\n"), 8, 3); len(got) != 1 || got[0] != "xfs" {
		t.Fatalf("optional fields: %v", got)
	}
}

func TestReceiptPubErrorExitClasses(t *testing.T) {
	for code, exit := range map[Code]int{
		CodeUsage: ExitIO, CodeIO: ExitIO, CodeUncertainDurability: ExitIO, CodeCleanupIncomplete: ExitIO, CodeLinkFailed: ExitIO,
		CodeConflict: ExitPolicy, CodePending: ExitPolicy, CodeUnsupportedFilesystem: ExitPolicy, CodeLimitExceeded: ExitPolicy,
	} {
		if got := (&Error{Code: code}).Exit(); got != exit {
			t.Errorf("%s exit %d, want %d", code, got, exit)
		}
	}
	err := &Error{Code: CodeConflict, Reason: ReasonFinalDiffers, Detail: "d", Err: errInjected}
	if CodeOf(err) != CodeConflict || ReasonOf(err) != ReasonFinalDiffers || !errors.Is(err, errInjected) {
		t.Fatal("error accessors")
	}
	if !bytes.Contains([]byte(err.Error()), []byte("final-differs")) {
		t.Fatalf("message %q", err.Error())
	}
}
