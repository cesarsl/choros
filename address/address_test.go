package address_test

import (
	"slices"
	"testing"

	"github.com/cesarsl/choros"
	"github.com/cesarsl/choros/address"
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

func TestFormatAddress(t *testing.T) {
	usLines := address.FormatAddress(choros.US, address.Input{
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
		t.Fatalf("FormatAddress(US) = %#v, want %#v", usLines, wantUS)
	}

	brLines := address.FormatAddress(choros.BR, address.Input{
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
		t.Fatalf("FormatAddress(BR) = %#v, want %#v", brLines, wantBR)
	}

	deLines := address.FormatAddress(choros.DE, address.Input{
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
		t.Fatalf("FormatAddress(DE) = %#v, want %#v", deLines, wantDE)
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
