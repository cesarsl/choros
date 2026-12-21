package phone_test

import (
	"errors"
	"slices"
	"testing"

	"github.com/tabularium-orbis/choros"
	"github.com/tabularium-orbis/choros/phone"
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
		{choros.US, choros.CA, "506-234-5678", "15062345678"},
		{choros.GB, choros.JE, "7797 712345", "07797712345"},
		{choros.AU, choros.CX, "412 345 678", "0412345678"},
		{choros.SG, choros.US, "650-253-0000", "00116502530000"},
		{choros.TW, choros.JP, "3-1234-5678", "00281312345678"},
		{choros.CL, choros.BR, "11 96123-4567", "005511961234567"},
		{choros.IL, choros.US, "650-253-0000", "0016502530000"},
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

func TestClassifyAndFormat(t *testing.T) {
	classTests := []struct {
		country  choros.Alpha2
		national string
		want     phone.Type
	}{
		{choros.BR, "11961234567", phone.Mobile},
		{choros.BR, "011961234567", phone.Mobile},
		{choros.BR, "1134567890", phone.FixedLine},
		{choros.BR, "8001234567", phone.TollFree},
		{choros.US, "6502530000", phone.FixedOrMobile},
		{choros.US, "1-650-253-0000", phone.FixedOrMobile},
		{choros.US, "8005551234", phone.TollFree},
		{choros.GB, "2079460958", phone.FixedLine},
		{choros.GB, "020 7946 0958", phone.FixedLine},
		{choros.GB, "7400123456", phone.Mobile},
		{choros.JP, "312345678", phone.FixedLine},
		{choros.JP, "9012345678", phone.Mobile},
		{choros.BR, "123", phone.Unknown},
		{"XX", "11961234567", phone.Unknown},
	}
	for _, tc := range classTests {
		if got := phone.Classify(tc.country, tc.national); got != tc.want {
			t.Errorf("Classify(%s, %q) = %q, want %q", tc.country, tc.national, got, tc.want)
		}
	}
	if !phone.ValidateNational(choros.BR, "011961234567") || !phone.ValidateNational(choros.GB, "020 7946 0958") {
		t.Fatal("ValidateNational should accept numbers with a leading trunk prefix")
	}

	fmtTests := []struct {
		country  choros.Alpha2
		national string
		wantNat  string
		wantIntl string
	}{
		{choros.BR, "11961234567", "(11) 96123-4567", "+55 11 96123-4567"},
		{choros.BR, "011961234567", "(11) 96123-4567", "+55 11 96123-4567"},
		{choros.US, "6502530000", "(650) 253-0000", "+1 650-253-0000"},
		{choros.CA, "5062345678", "(506) 234-5678", "+1 506-234-5678"}, // inherits US formats
		{choros.GB, "2079460958", "020 7946 0958", "+44 20 7946 0958"},
		{choros.JP, "312345678", "03-1234-5678", "+81 3-1234-5678"},
		{choros.FR, "142685300", "01 42 68 53 00", "+33 1 42 68 53 00"},
		{choros.PT, "213456789", "21 345 6789", "+351 21 345 6789"},
		{choros.AR, "91123456789", "011 15-2345-6789", "+54 9 11 2345-6789"},
	}
	for _, tc := range fmtTests {
		nat, ok := phone.FormatNational(tc.country, tc.national)
		if !ok || nat != tc.wantNat {
			t.Errorf("FormatNational(%s, %q) = (%q, %v), want %q", tc.country, tc.national, nat, ok, tc.wantNat)
		}
		intl, ok := phone.FormatInternational(tc.country, tc.national)
		if !ok || intl != tc.wantIntl {
			t.Errorf("FormatInternational(%s, %q) = (%q, %v), want %q", tc.country, tc.national, intl, ok, tc.wantIntl)
		}
	}

	num, err := phone.ParseE164("+55 11 96123-4567")
	if err != nil {
		t.Fatal(err)
	}
	if num.Type != phone.Mobile || num.FormatNational() != "(11) 96123-4567" || num.FormatInternational() != "+55 11 96123-4567" {
		t.Fatalf("unexpected parsed BR mobile Number: %+v", num)
	}
}

func TestParseAndFormatE164(t *testing.T) {
	if got, ok := phone.FormatE164(choros.BR, "(11) 96123-4567"); !ok || got != "+5511961234567" {
		t.Fatalf("FormatE164(BR) = (%q, %v)", got, ok)
	}
	if got, ok := phone.FormatE164("gb", "020 7946 0958"); !ok || got != "+442079460958" {
		t.Fatalf("FormatE164(gb) = (%q, %v)", got, ok)
	}
	if _, ok := phone.FormatE164(choros.BR, "123"); ok {
		t.Fatal("expected short BR number to fail FormatE164")
	}
	if _, ok := phone.FormatE164("XX", "1234567890"); ok {
		t.Fatal("expected unknown country to fail FormatE164")
	}

	tests := []struct {
		raw            string
		defaultCountry choros.Alpha2
		wantCountry    choros.Alpha2
		wantE164       string
		wantType       phone.Type
	}{
		{"+55 11 96123-4567", choros.US, choros.BR, "+5511961234567", phone.Mobile},
		{"(11) 96123-4567", choros.BR, choros.BR, "+5511961234567", phone.Mobile},
		{"011 96123-4567", choros.BR, choros.BR, "+5511961234567", phone.Mobile},
		{"020 7946 0958", choros.GB, choros.GB, "+442079460958", phone.FixedLine},
		{"(650) 253-0000", choros.US, choros.US, "+16502530000", phone.FixedOrMobile},
		{"1-650-253-0000", choros.US, choros.US, "+16502530000", phone.FixedOrMobile},
		{"416-555-0100", choros.CA, choros.CA, "+14165550100", phone.FixedOrMobile},
		{"416-555-0100", choros.US, choros.CA, "+14165550100", phone.FixedOrMobile}, // shared +1 NANP area code
		{"809-234-5678", choros.US, choros.DO, "+18092345678", phone.FixedOrMobile}, // shared +1 DO area code
		{"412 345 678", choros.CX, choros.CX, "+61412345678", phone.Mobile},         // keep defaultCountry when valid candidate
		{"011 55 11 96123-4567", choros.US, choros.BR, "+5511961234567", phone.Mobile},
		{"00 55 11 96123-4567", choros.DE, choros.BR, "+5511961234567", phone.Mobile},
		{"0011 44 20 7946 0958", choros.AU, choros.GB, "+442079460958", phone.FixedLine},
		{"0 55 11 96123-4567", choros.CV, choros.BR, "+5511961234567", phone.Mobile},
	}
	for _, tc := range tests {
		got, err := phone.Parse(tc.raw, tc.defaultCountry)
		if err != nil {
			t.Errorf("Parse(%q, %s) error: %v", tc.raw, tc.defaultCountry, err)
			continue
		}
		if got.Country != tc.wantCountry || got.E164 != tc.wantE164 || got.Type != tc.wantType {
			t.Errorf("Parse(%q, %s) = %+v, want country=%s e164=%s type=%s",
				tc.raw, tc.defaultCountry, got, tc.wantCountry, tc.wantE164, tc.wantType)
		}
	}

	for _, tc := range []struct {
		raw     string
		country choros.Alpha2
	}{
		{"", choros.US},
		{"   ", choros.BR},
		{"123", choros.BR},
		{"21234567890123", choros.DE},
		{"000-000-0000", choros.US},
		{"1234567890", "XX"},
		{"abc", choros.US},
		{"55 11 96123-4567", choros.BR}, // bare calling code without '+' or IDD
	} {
		if _, err := phone.Parse(tc.raw, tc.country); !errors.Is(err, phone.ErrInvalidNumber) {
			t.Errorf("Parse(%q, %s) err = %v, want ErrInvalidNumber", tc.raw, tc.country, err)
		}
	}
}

func FuzzParse(f *testing.F) {
	for _, seed := range []struct {
		raw, cc string
	}{
		{"+55 11 96123-4567", "US"},
		{"(11) 96123-4567", "BR"},
		{"020 7946 0958", "GB"},
		{"011 55 11 96123-4567", "US"},
		{"416-555-0100", "US"},
		{"", "BR"},
		{"abc", "XX"},
		{"21234567890123", "DE"},
		{"81012015550123", "RU"},
	} {
		f.Add(seed.raw, seed.cc)
	}
	f.Fuzz(func(t *testing.T, raw, cc string) {
		n, err := phone.Parse(raw, choros.Alpha2(cc))
		if err != nil {
			return
		}
		if !n.Country.IsValid() || !phone.ValidateE164(n.E164) {
			t.Fatalf("Parse(%q, %q) returned invalid Number: %+v", raw, cc, n)
		}
	})
}

func TestE164LengthBoundary(t *testing.T) {
	for _, digits := range []string{"2123456789012", "21234567890123"} {
		want := len("49")+len(digits) == 15
		got, ok := phone.FormatE164("DE", digits)
		if ok != want || (ok && !phone.ValidateE164(got)) {
			t.Errorf("FormatE164(DE, %q) = (%q, %v), want valid=%v", digits, got, ok, want)
		}
		if _, ok := phone.FormatDialing("US", "DE", digits); ok != want {
			t.Errorf("FormatDialing(US, DE, %q) ok=%v", digits, ok)
		}
	}
}

func TestInternationalDialingRoundTrip(t *testing.T) {
	all := phone.All()
	for _, to := range all {
		if to.ExampleNumber == "" {
			continue
		}
		want := "+" + string(to.CallingCode) + to.ExampleNumber
		for _, from := range all {
			if from.Country == to.Country || (from.CallingCode != to.CallingCode && from.InternationalPrefix == "") {
				continue
			}
			dial, ok := phone.FormatDialing(from.Country, to.Country, to.ExampleNumber)
			if !ok {
				t.Fatalf("FormatDialing(%s, %s, %q) failed", from.Country, to.Country, to.ExampleNumber)
			}
			got, err := phone.Parse(dial, from.Country)
			if err != nil || got.E164 != want {
				t.Fatalf("%s to %s: Parse(%q) = (%s, %v), want %s", from.Country, to.Country, dial, got.E164, err, want)
			}
		}
	}
}

func TestNationalPrefixParsingRules(t *testing.T) {
	tests := []struct {
		country  choros.Alpha2
		national string
		wantE164 string
	}{
		{choros.AR, "91123456789", "+5491123456789"},
		{choros.AR, "1123456789", "+541123456789"},
		{choros.BY, "294911911", "+375294911911"},
	}
	for _, tc := range tests {
		formatted, ok := phone.FormatNational(tc.country, tc.national)
		if !ok {
			t.Fatalf("FormatNational(%s, %q) failed", tc.country, tc.national)
		}
		if got, ok := phone.FormatE164(tc.country, formatted); !ok || got != tc.wantE164 {
			t.Errorf("FormatE164(%s, %q) = (%q, %v), want %q",
				tc.country, formatted, got, ok, tc.wantE164)
		}
		parsed, err := phone.Parse(formatted, tc.country)
		if err != nil || parsed.E164 != tc.wantE164 {
			t.Errorf("Parse(%q, %s) = (%+v, %v), want E.164 %s",
				formatted, tc.country, parsed, err, tc.wantE164)
		}
		if !phone.ValidateNational(tc.country, formatted) {
			t.Errorf("ValidateNational(%s, %q) rejected formatted number", tc.country, formatted)
		}
	}

	for _, tc := range []struct {
		country choros.Alpha2
		raw     string
		want    string
	}{
		{choros.AR, "011 15-2345-6789", "+5491123456789"},
		{choros.BY, "8 029 491-19-11", "+375294911911"},
		{choros.BY, "029 491 19 11", "+375294911911"},
	} {
		got, err := phone.Parse(tc.raw, tc.country)
		if err != nil || got.E164 != tc.want {
			t.Errorf("Parse(%q, %s) = (%+v, %v), want E.164 %s", tc.raw, tc.country, got, err, tc.want)
		}
	}
}

func BenchmarkParse(b *testing.B) {
	for _, input := range []string{"020 7946 0958", "00 55 11 96123-4567"} {
		b.Run(input, func(b *testing.B) {
			for b.Loop() {
				phone.Parse(input, choros.GB)
			}
		})
	}
}

func TestSharedCodeFallback(t *testing.T) {
	for _, raw := range []string{"1 268 464 1234", "2684641234"} {
		n, err := phone.Parse(raw, "AI")
		if err != nil || n.E164 != "+12684641234" || n.Country != "AG" {
			t.Errorf("Parse(%q, AI) = %+v %v", raw, n, err)
		}
	}
	for _, raw := range []string{"1 200 000 0000", "1 268 000 0000", "1 123 456 7890", "011 000 000"} {
		if n, err := phone.Parse(raw, "AI"); !errors.Is(err, phone.ErrInvalidNumber) {
			t.Errorf("accepted %q as %s", raw, n)
		}
	}
	if _, ok := phone.FormatInternational("DE", "21234567890123"); ok {
		t.Error("international display exceeds 15 digits")
	}
}
