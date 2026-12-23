package address_test

import (
	"slices"
	"testing"
	"unicode/utf8"

	"github.com/tabularium-orbis/choros"
	"github.com/tabularium-orbis/choros/address"
)

func TestAddressFormats(t *testing.T) {
	all := address.All()
	if len(all) < 240 {
		t.Fatalf("expected >=240 address formats, got %d", len(all))
	}
	seqCount := 0
	for range address.AllSeq() {
		seqCount++
	}
	if seqCount != len(all) {
		t.Fatalf("AllSeq count = %d, want %d", seqCount, len(all))
	}

	br, ok := address.ByCountry(choros.BR)
	if !ok {
		t.Fatal("expected BR address format")
	}
	if !address.RequiresField(choros.BR, address.FieldPostalCode) ||
		!address.RequiresField(choros.BR, address.FieldState) ||
		!address.RequiresField(choros.BR, address.FieldCity) {
		t.Fatalf("unexpected BR required fields: %+v", br.Required)
	}
	if br.StateType != "state" || br.SublocalityType != "neighborhood" {
		t.Fatalf("unexpected BR field types: %+v", br)
	}
	if !address.ValidatePostalCode(choros.BR, "01310-100") || address.ValidatePostalCode(choros.BR, "ABCDE") {
		t.Fatal("unexpected BR postal validation")
	}

	us, ok := address.ByCountry(choros.US)
	if !ok || us.PostalCodeType != "zip" || us.StateType != "state" {
		t.Fatalf("unexpected US address format: %+v", us)
	}
	gb, ok := address.ByCountry(choros.GB)
	if !ok || gb.LocalityType != "post_town" {
		t.Fatalf("unexpected GB address format: %+v", gb)
	}
	ie, ok := address.ByCountry(choros.IE)
	if !ok || ie.PostalCodeType != "eircode" {
		t.Fatalf("unexpected IE address format: %+v", ie)
	}

	// Verify defensive copy.
	orig := br.Required[0]
	br.Required[0] = "Z"
	br2, _ := address.ByCountry(choros.BR)
	if br2.Required[0] != orig {
		t.Fatal("ByCountry mutated static catalog")
	}

	// Verify every country's libaddressinput example matches its own postal regex.
	for _, f := range all {
		if f.PostalCodePattern == "" || f.PostalCodeExample == "" {
			continue
		}
		if !address.ValidatePostalCode(f.Country, f.PostalCodeExample) {
			t.Errorf("%s example %q failed ValidatePostalCode against %q", f.Country, f.PostalCodeExample, f.PostalCodePattern)
		}
	}
}

func TestRender(t *testing.T) {
	usLines := address.Render(choros.US, address.Input{
		Name:        "Jane Doe",
		StreetLines: []string{"1600 Amphitheatre Pkwy"},
		City:        "Mountain View",
		State:       "CA",
		PostalCode:  "94043",
	})
	wantUS := []string{
		"Jane Doe",
		"1600 Amphitheatre Pkwy",
		"MOUNTAIN VIEW, CA 94043",
	}
	if !slices.Equal(usLines, wantUS) {
		t.Fatalf("Render(US) = %#v, want %#v", usLines, wantUS)
	}

	brLines := address.Render(choros.BR, address.Input{
		Name:              "Maria Silva",
		StreetLines:       []string{"Av. Paulista, 1578"},
		DependentLocality: "Bela Vista",
		City:              "São Paulo",
		State:             "SP",
		PostalCode:        "01310-200",
	})
	wantBR := []string{
		"Maria Silva",
		"Av. Paulista, 1578",
		"Bela Vista",
		"SÃO PAULO-SP",
		"01310-200",
	}
	if !slices.Equal(brLines, wantBR) {
		t.Fatalf("Render(BR) = %#v, want %#v", brLines, wantBR)
	}

	deLines := address.Render(choros.DE, address.Input{
		Name:        "Max Mustermann",
		StreetLines: []string{"Unter den Linden 1"},
		PostalCode:  "10117",
		City:        "Berlin",
	})
	wantDE := []string{
		"Max Mustermann",
		"Unter den Linden 1",
		"10117 BERLIN",
	}
	if !slices.Equal(deLines, wantDE) {
		t.Fatalf("Render(DE) = %#v, want %#v", deLines, wantDE)
	}

	// UTF-8 prefix literal ("〒%Z") in JP.
	jpLines := address.Render(choros.JP, address.Input{
		PostalCode:  "154-0023",
		State:       "Tokyo",
		StreetLines: []string{"1-2-3 Setagaya"},
		Name:        "Taro Yamada",
	})
	wantJP := []string{"〒154-0023", "TOKYO", "1-2-3 Setagaya", "Taro Yamada"}
	if !slices.Equal(jpLines, wantJP) {
		t.Fatalf("Render(JP) = %#v, want %#v", jpLines, wantJP)
	}

	// Literal-only template line ("ÅLAND") in AX, and nil when input is completely empty.
	axLines := address.Render(choros.AX, address.Input{
		StreetLines: []string{"Torggatan 1"},
		PostalCode:  "22100",
		City:        "Mariehamn",
	})
	wantAX := []string{"Torggatan 1", "AX-22100 MARIEHAMN", "ÅLAND"}
	if !slices.Equal(axLines, wantAX) {
		t.Fatalf("Render(AX) = %#v, want %#v", axLines, wantAX)
	}
	if got := address.Render(choros.GI, address.Input{}); got != nil {
		t.Fatalf("Render(GI, empty) = %#v, want nil", got)
	}

	// Missing middle token ("%C, %S %Z" without State) omits dangling comma and extra space.
	partialUS := address.Render("us", address.Input{
		StreetLines: []string{"1 Main St"},
		City:        "Miami",
		PostalCode:  "33101",
	})
	if !slices.Equal(partialUS, []string{"1 Main St", "MIAMI 33101"}) {
		t.Fatalf("Render(US partial) = %#v", partialUS)
	}
}

func BenchmarkAddressByCountry(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		if _, ok := address.ByCountry(choros.BR); !ok {
			b.Fatal("expected BR")
		}
	}
}

func TestValidate(t *testing.T) {
	in := address.Input{StreetLines: []string{" ", "\t"}, City: "  ", PostalCode: "123"}
	want := []address.Issue{
		{Field: address.FieldStreet, Code: address.IssueMissingRequired},
		{Field: address.FieldCity, Code: address.IssueMissingRequired},
		{Field: address.FieldState, Code: address.IssueMissingRequired},
		{Field: address.FieldPostalCode, Code: address.IssueInvalidPostalCode},
	}
	if got := address.Validate(choros.US, in); !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
	in = address.Input{StreetLines: []string{"", "Main St"}, City: "Boston", State: "MA", PostalCode: " "}
	if got := address.Validate(choros.US, in); !slices.Equal(got, []address.Issue{{Field: address.FieldPostalCode, Code: address.IssueMissingRequired}}) {
		t.Errorf("blank ZIP: %v", got)
	}
	if got := address.Validate(choros.IE, in); got != nil {
		t.Errorf("optional postal code: %v", got)
	}
	in.PostalCode = "02108"
	if got := address.Validate(choros.US, in); got != nil {
		t.Errorf("valid US address: %v", got)
	}
	if got := address.Validate(choros.HK, in); got != nil {
		t.Errorf("no postal pattern: %v", got)
	}
	if got := address.Validate(choros.IE, in); !slices.Equal(got, []address.Issue{{Field: address.FieldPostalCode, Code: address.IssueInvalidPostalCode}}) {
		t.Errorf("invalid optional code: %v", got)
	}
	if got := address.Validate("XX", in); !slices.Equal(got, []address.Issue{{Code: address.IssueUnknownCountry}}) {
		t.Errorf("unknown country: %v", got)
	}

	for country, code := range map[choros.Alpha2]string{
		choros.GB: " sw1a 1aa ", choros.CA: "k1a 0b1", choros.NL: "1234 ab",
	} {
		if !address.ValidatePostalCode(country, code) {
			t.Errorf("ValidatePostalCode(%s, %q) = false", country, code)
		}
	}
	if !address.ValidateSubdivisionPostalCode(choros.CA, "ON", "k1a 0b1") || address.ValidateSubdivisionPostalCode(choros.CA, "BC", "k1a 0b1") {
		t.Error("lowercase postal code does not follow the province prefix")
	}
	if address.ValidatePostalCode(choros.GB, "ſw1a 1aa") {
		t.Error("non-ASCII letter matched a postal code")
	}

	// Subdivision-level postal prefix validation.
	mismatchUS := address.Input{StreetLines: []string{"1 Main St"}, City: "San Francisco", State: "CA", PostalCode: "10001"}
	if got := address.Validate(choros.US, mismatchUS); !slices.Equal(got, []address.Issue{{Field: address.FieldPostalCode, Code: address.IssuePostalCodeStateMismatch}}) {
		t.Errorf("US CA/10001 mismatch = %v", got)
	}
	if !address.ValidateSubdivisionPostalCode(choros.BR, "SP", "01310-100") || address.ValidateSubdivisionPostalCode(choros.BR, "SP", "20040-002") {
		t.Fatal("unexpected BR-SP CEP prefix validation")
	}
	if !address.ValidateSubdivisionPostalCode(choros.BR, "São Paulo", "13000-000") || !address.ValidateSubdivisionPostalCode(choros.BR, "BR-RJ", "20040-002") {
		t.Fatal("expected normalized state name / ISO code match")
	}
	if !address.ValidateSubdivisionPostalCode(choros.JP, "Tokyo", "154-0023") || address.ValidateSubdivisionPostalCode(choros.JP, "Tokyo", "530-0001") {
		t.Fatal("unexpected JP Tokyo postal prefix validation")
	}
	if subs := address.Subdivisions(choros.BR); len(subs) != 27 || subs[0].Code != "BR-AC" {
		t.Fatalf("unexpected BR Subdivisions: len=%d first=%+v", len(subs), subs[0])
	}
	if sp, ok := address.BySubdivision("br-sp"); !ok || sp.Country != choros.BR || sp.Key != "SP" || sp.PostalCodePattern == "" {
		t.Fatalf("BySubdivision(br-sp) = (%+v, %v)", sp, ok)
	}
	// RenderLatin uses lfmt when defined (JP), falling back to Template otherwise (US).
	jpLatin := address.RenderLatin(choros.JP, address.Input{
		Name:        "Taro Yamada",
		StreetLines: []string{"1-1 Wakabayashi"},
		State:       "Tokyo",
		PostalCode:  "154-0023",
	})
	if !slices.Equal(jpLatin, []string{"Taro Yamada", "1-1 Wakabayashi, TOKYO", "154-0023"}) {
		t.Fatalf("RenderLatin(JP) = %#v", jpLatin)
	}
}

func FuzzRenderAndValidate(f *testing.F) {
	f.Add("JP", "154-0023", "Tokyo", "Setagaya", "Wakabayashi 1-1")
	f.Add("US", "94043", "Mountain View", "CA", "1600 Amphitheatre Pkwy")
	f.Add("AX", "22100", "Mariehamn", "", "Torggatan 1")
	f.Add("XX", "", "", "", "")
	f.Fuzz(func(t *testing.T, cc, zip, city, state, street string) {
		in := address.Input{
			PostalCode:  zip,
			City:        city,
			State:       state,
			StreetLines: []string{street},
		}
		country := choros.Alpha2(cc)
		issues := address.Validate(country, in)
		if address.ValidateSubdivisionPostalCode(country, state, zip) && !address.ValidatePostalCode(country, zip) {
			t.Fatalf("regional validation accepted invalid national code %q for %q", zip, cc)
		}
		if len(issues) == 0 {
			if _, ok := address.ByCountry(country); !ok {
				t.Fatalf("validation accepted unknown country %q", cc)
			}
		}
		lines := address.Render(choros.Alpha2(cc), in)
		if utf8.ValidString(zip) && utf8.ValidString(city) && utf8.ValidString(state) && utf8.ValidString(street) {
			for _, line := range lines {
				if !utf8.ValidString(line) {
					t.Fatalf("Render(%q) produced invalid UTF-8: %q", cc, line)
				}
			}
		}
	})
}

func TestUnknownAddressMetadata(t *testing.T) {
	if _, ok := address.ByCountry("XX"); ok || address.RequiresField("XX", address.FieldCity) || address.Subdivisions("XX") != nil {
		t.Error("unknown country returned address metadata")
	}
	if _, ok := address.BySubdivision("BR-INVALID"); ok {
		t.Error("unknown subdivision matched")
	}
	in := address.Input{Name: "Ada", StreetLines: []string{"Main St"}, City: "London"}
	if got := address.RenderLatin("XX", in); !slices.Equal(got, []string{"Ada", "Main St", "London"}) {
		t.Errorf("unknown country fallback = %q", got)
	}
	if !slices.Equal(address.RenderLatin(choros.US, in), address.Render(choros.US, in)) {
		t.Error("expected Latin rendering to use the US default template")
	}
}

func TestPostalValidationBoundaries(t *testing.T) {
	for _, tc := range []struct {
		country            choros.Alpha2
		state, postal      string
		national, regional bool
	}{
		{"XX", "SP", "01310-100", false, false},
		{"BR", "SP", "  ", false, false},
		{"BR", "SP", "01310", false, false},
		{" br ", " br-sp ", " 01310-100 ", true, true},
		{"BR", "Sao Paulo", "20040-002", true, false},
		// Missing subdivision metadata leaves only the country pattern.
		{"BR", "", "01310-100", true, true},
		{"BR", "unknown", "01310-100", true, true},
	} {
		national := address.ValidatePostalCode(tc.country, tc.postal)
		regional := address.ValidateSubdivisionPostalCode(tc.country, tc.state, tc.postal)
		if national != tc.national || regional != tc.regional {
			t.Errorf("%+v: got national=%v regional=%v", tc, national, regional)
		}
	}
}
