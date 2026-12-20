package phone_test

import (
	"errors"
	"slices"
	"testing"

	"github.com/cesarsl/choros"
	"github.com/cesarsl/choros/phone"
)

func TestPhoneMetadataAndExamples(t *testing.T) {
	all := phone.All()
	if len(all) < 230 {
		t.Fatalf("expected >=230 phone metadata entries, got %d", len(all))
	}
	seqCount := 0
	for range phone.AllSeq() {
		seqCount++
	}
	if seqCount != len(all) {
		t.Fatalf("AllSeq count = %d, want %d", seqCount, len(all))
	}

	// Verify every country's libphonenumber example number validates cleanly.
	for _, m := range all {
		if m.ExampleNumber == "" {
			continue
		}
		if !phone.ValidateNational(m.Country, m.ExampleNumber) {
			t.Errorf("%s example %q failed ValidateNational (lengths=%v)", m.Country, m.ExampleNumber, m.NationalLengths)
		}
		e164 := "+" + string(m.CallingCode) + m.ExampleNumber
		candidates, err := phone.ParseE164Candidates(e164)
		if err != nil || !slices.ContainsFunc(candidates, func(n phone.Number) bool { return n.Country == m.Country && n.E164 == e164 }) {
			t.Errorf("%s missing from %q candidates: %v", m.Country, e164, err)
		}
		if !phone.ValidateE164(e164) {
			t.Errorf("%s example E.164 %q failed ValidateE164", m.Country, e164)
		}
	}

	// Defensive copy check.
	br, ok := phone.ByCountry(choros.BR)
	if !ok || br.CallingCode != "55" || br.NationalPrefix != "0" || br.InternationalPrefix != "00" {
		t.Fatalf("unexpected BR phone metadata: %+v, ok=%v", br, ok)
	}
	origLen := br.NationalLengths[0]
	br.NationalLengths[0] = 99
	br2, _ := phone.ByCountry(choros.BR)
	if br2.NationalLengths[0] != origLen {
		t.Fatal("ByCountry mutated static catalog")
	}
}

func TestParseE164AndDisambiguation(t *testing.T) {
	tests := []struct {
		raw         string
		wantCountry choros.Alpha2
		wantCC      choros.CallingCode
		wantE164    string
	}{
		{"+55 11 96123-4567", choros.BR, "55", "+5511961234567"},
		{"+1 506 234 5678", choros.CA, "1", "+15062345678"},
		{"+1 (650) 253-0000", choros.US, "1", "+16502530000"},
		{"+1 (809) 234-5678", choros.DO, "1", "+18092345678"},
		{"+44 20 7946 0958", choros.GB, "44", "+442079460958"},
		{"+49 30 123456", choros.DE, "49", "+4930123456"},
		{"+81 3-1234-5678", choros.JP, "81", "+81312345678"},
		{"+7 701 234 5678", choros.KZ, "7", "+77012345678"},
		{"+7 495 123 4567", choros.RU, "7", "+74951234567"},
	}
	for _, tc := range tests {
		got, err := phone.ParseE164(tc.raw)
		if err != nil {
			t.Errorf("ParseE164(%q) error: %v", tc.raw, err)
			continue
		}
		if got.Country != tc.wantCountry || got.CallingCode != tc.wantCC || got.E164 != tc.wantE164 {
			t.Errorf("ParseE164(%q) = %+v, want country=%s cc=%s e164=%s",
				tc.raw, got, tc.wantCountry, tc.wantCC, tc.wantE164)
		}
	}

	invalids := []string{
		"",
		"5511961234567",     // missing '+'
		"+55 123",           // too short for BR
		"+1 650 253 000099", // too long for US
		"+999 1234567",      // unknown calling code
		"+55 11 abcdefg",    // non-digits
	}
	for _, bad := range invalids {
		if phone.ValidateE164(bad) {
			t.Errorf("expected ValidateE164(%q) == false", bad)
		}
		if _, err := phone.ParseE164(bad); !errors.Is(err, phone.ErrInvalidNumber) {
			t.Errorf("ParseE164(%q) err = %v, want ErrInvalidNumber", bad, err)
		}
	}
}

func TestFormatDialing(t *testing.T) {
	tests := []struct {
		from, to choros.Alpha2
		national string
		want     string
	}{
		{choros.US, choros.BR, "11 96123-4567", "0115511961234567"},
		{choros.DE, choros.US, "650-253-0000", "0016502530000"},
		{choros.AU, choros.GB, "020 7946 0958", "0011442079460958"},
		{choros.GB, choros.GB, "20 7946 0958", "02079460958"},
		{choros.GB, choros.GB, "020 7946 0958", "02079460958"},
	}
	for _, tc := range tests {
		got, ok := phone.FormatDialing(tc.from, tc.to, tc.national)
		if !ok || got != tc.want {
			t.Errorf("FormatDialing(%s -> %s, %q) = (%q, %v), want %q",
				tc.from, tc.to, tc.national, got, ok, tc.want)
		}
	}
	if _, ok := phone.FormatDialing("XX", choros.BR, "11961234567"); ok {
		t.Fatal("expected unknown country to fail")
	}
}

func BenchmarkParseE164(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		if _, err := phone.ParseE164("+55 11 96123-4567"); err != nil {
			b.Fatal(err)
		}
	}
}

func FuzzParseE164(f *testing.F) {
	for _, seed := range []string{
		"+55 11 96123-4567", "+1 (809) 234-5678", "+44 20 7946 0958", "", "+", "+999", "+1abc",
	} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, raw string) {
		n, err := phone.ParseE164(raw)
		if err != nil {
			return
		}
		if !n.Country.IsValid() || !phone.ValidateE164(n.E164) {
			t.Fatalf("ParseE164(%q) returned invalid Number: %+v", raw, n)
		}
	})
}

func TestSharedMobileNumber(t *testing.T) {
	const raw = "+61412345678"
	got, err := phone.ParseE164Candidates(raw)
	if err != nil || len(got) != 3 || got[0].Country != choros.AU || got[1].Country != choros.CC || got[2].Country != choros.CX {
		t.Fatalf("unexpected candidates: %#v, %v", got, err)
	}
	if n, err := phone.ParseE164(raw); err != nil || n != got[0] {
		t.Fatal("inconsistent first candidate")
	}
}

func TestInvalidDialing(t *testing.T) {
	for _, from := range []choros.Alpha2{choros.US, choros.BR} {
		for _, raw := range []string{"123", "0123", "0"} {
			if got, ok := phone.FormatDialing(from, choros.BR, raw); ok || got != "" {
				t.Errorf("accepted %q from %s", raw, from)
			}
		}
	}
}
