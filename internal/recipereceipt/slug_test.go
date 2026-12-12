package recipereceipt

import (
	"math/rand/v2"
	"strings"
	"testing"

	"github.com/tesseracode/tesserapatch/internal/intent"
)

// slugParity compares CanonicalSlug with intent.CanonicalSlug on one input
// and counts both outcomes, so callers can prove their corpus is not vacuous.
type slugParity struct {
	t                  *testing.T
	accepted, rejected int
}

func (p *slugParity) check(raw string) {
	p.t.Helper()
	got, gotErr := CanonicalSlug(raw)
	want, wantErr := intent.CanonicalSlug(raw)
	if (gotErr == nil) != (wantErr == nil) || got != want {
		p.t.Fatalf("CanonicalSlug(%q) = (%q, %v), intent.CanonicalSlug = (%q, %v)", raw, got, gotErr, want, wantErr)
	}
	if gotErr == nil {
		if got != raw {
			p.t.Fatalf("CanonicalSlug rewrote %q to %q", raw, got)
		}
		p.accepted++
	} else {
		p.rejected++
	}
}

// TestCanonicalSlugMatchesIntent pins the package's slug grammar to
// intent.CanonicalSlug, the validator A7.2 step 1 names. The package cannot
// import internal/intent (AVP-134), so this test is the only link.
func TestCanonicalSlugMatchesIntent(t *testing.T) {
	t.Run("every-string-up-to-two-bytes", func(t *testing.T) {
		p := &slugParity{t: t}
		p.check("")
		for a := 0; a < 256; a++ {
			p.check(string([]byte{byte(a)}))
			for b := 0; b < 256; b++ {
				p.check(string([]byte{byte(a), byte(b)}))
			}
		}
		if p.accepted == 0 || p.rejected == 0 {
			t.Fatalf("vacuous corpus: %d accepted, %d rejected", p.accepted, p.rejected)
		}
	})

	t.Run("boundary-alphabets", func(t *testing.T) {
		p := &slugParity{t: t}
		wide := []byte("az09-AZ_./ \x00\x7f\x80\xff`{:@[")
		narrow := []byte("az9-A.")
		var walk func(alphabet []byte, prefix []byte, depth int)
		walk = func(alphabet []byte, prefix []byte, depth int) {
			if depth == 0 {
				p.check(string(prefix))
				return
			}
			for _, b := range alphabet {
				walk(alphabet, append(prefix, b), depth-1)
			}
		}
		for n := 3; n <= 4; n++ {
			walk(wide, nil, n)
		}
		for n := 5; n <= 6; n++ {
			walk(narrow, nil, n)
		}
		if p.accepted == 0 || p.rejected == 0 {
			t.Fatalf("vacuous corpus: %d accepted, %d rejected", p.accepted, p.rejected)
		}
	})

	t.Run("windows-device-names", func(t *testing.T) {
		p := &slugParity{t: t}
		devices := []string{"con", "prn", "aux", "nul"}
		for i := 0; i <= 9; i++ {
			devices = append(devices, "com"+string(rune('0'+i)), "lpt"+string(rune('0'+i)))
		}
		reservedLower := 0
		for _, device := range devices {
			for mask := 0; mask < 1<<len(device); mask++ {
				spelled := []byte(device)
				for i := range spelled {
					if mask&(1<<i) != 0 {
						spelled[i] = strings.ToUpper(string(spelled[i]))[0]
					}
				}
				p.check(string(spelled))
			}
			for _, variant := range []string{device + "1", device + "10", device + "-a", "a-" + device, device + "x", "x" + device} {
				p.check(variant)
			}
			if _, err := CanonicalSlug(device); err != nil {
				reservedLower++
			}
		}
		// Twenty-two lowercase device names are reserved; com0 and lpt0 are not.
		if reservedLower != 22 {
			t.Fatalf("reserved %d lowercase device names, want 22", reservedLower)
		}
		if p.accepted == 0 || p.rejected == 0 {
			t.Fatalf("vacuous corpus: %d accepted, %d rejected", p.accepted, p.rejected)
		}
	})

	t.Run("length-bounds", func(t *testing.T) {
		p := &slugParity{t: t}
		for n := 58; n <= 62; n++ {
			plain := strings.Repeat("a", n)
			p.check(plain)
			p.check(plain[:n-1] + "-")
			p.check("-" + plain[1:])
			if n > 2 {
				p.check(plain[:n/2] + "-" + plain[n/2+1:])
				p.check(plain[:n/2] + "--" + plain[n/2+2:])
			}
		}
		for _, raw := range []string{strings.Repeat("a", 60), strings.Repeat("a-", 29) + "aa"} {
			if _, err := CanonicalSlug(raw); err != nil {
				t.Fatalf("CanonicalSlug rejected the %d-byte slug %q: %v", len(raw), raw, err)
			}
		}
		if _, err := CanonicalSlug(strings.Repeat("a", 61)); err == nil {
			t.Fatal("CanonicalSlug accepted a 61-byte slug")
		}
	})

	t.Run("seeded-random", func(t *testing.T) {
		p := &slugParity{t: t}
		random := rand.New(rand.NewPCG(19, 1))
		grammar := "abcdefghijklmnopqrstuvwxyz0123456789-"
		for i := 0; i < 200000; i++ {
			n := random.IntN(70)
			raw := make([]byte, n)
			for j := range raw {
				if random.IntN(20) == 0 {
					raw[j] = byte(random.IntN(256))
				} else {
					raw[j] = grammar[random.IntN(len(grammar))]
				}
			}
			p.check(string(raw))
		}
		if p.accepted < 1000 || p.rejected < 1000 {
			t.Fatalf("unbalanced corpus: %d accepted, %d rejected", p.accepted, p.rejected)
		}
	})
}

func FuzzCanonicalSlugMatchesIntent(f *testing.F) {
	for _, seed := range []string{"", "a", "feature-1", "-a", "a-", "a--b", "con", "COM1", "lpt0", "Feature", strings.Repeat("a", 60), strings.Repeat("a", 61), "a\x00b", "é"} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, raw string) {
		(&slugParity{t: t}).check(raw)
	})
}
