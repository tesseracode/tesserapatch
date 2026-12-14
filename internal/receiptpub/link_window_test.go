package receiptpub

import (
	"os"
	"path"
	"testing"
)

// These are detection tests, not prevention claims. The unqualified
// Root.Link check-to-use window can expose bytes in a changed registry.
func TestReceiptPubRepairLinkWindowDetectsDrift(t *testing.T) {
	for _, dirSwap := range []bool{false, true} {
		name := "source-bytes"
		if dirSwap {
			name = "destination-directory"
		}
		t.Run(name, func(t *testing.T) {
			f := newFixture(t).native()
			wrong := []byte("uncooperative change")
			linkFault = func() error {
				if dirSwap {
					swapDir(t, f, path.Dir(testFinal))
				} else {
					writeFile(t, f.abs(stageOf(t, f)), wrong, f.req.FinalMode)
				}
				return nil
			}
			_, err := f.publish()
			if err == nil {
				t.Fatal("acknowledged link-window drift")
			}
			data, err := os.ReadFile(f.abs(testFinal))
			if err != nil {
				t.Fatal("probe did not expose the primitive limitation:", err)
			}
			want := wrong
			if dirSwap {
				want = f.req.Final
			}
			if string(data) != string(want) {
				t.Fatalf("unexpected visible bytes: %q", data)
			}
			// Detection must never roll the final back or clear its evidence.
			if _, err := os.Stat(f.abs(testLane + "/" + journalName)); err != nil {
				t.Fatal(err)
			}
			if _, err := os.Stat(f.abs(stageOf(t, f))); err != nil {
				t.Fatal(err)
			}
		})
	}
}
