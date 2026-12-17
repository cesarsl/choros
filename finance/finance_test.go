package finance_test

import (
	"slices"
	"testing"

	"github.com/cesarsl/choros"
	"github.com/cesarsl/choros/finance"
)

func TestAllIBANExamplesValid(t *testing.T) {
	specs := finance.AllIBANSpecs()
	if len(specs) < 80 {
		t.Fatalf("expected >=80 IBAN specs, got %d", len(specs))
	}
	if !slices.Equal(specs, slices.Collect(finance.AllIBANSpecsSeq())) {
		t.Fatal("AllIBANSpecsSeq mismatch")
	}

	for _, spec := range specs {
		if !spec.Country.IsValid() {
			t.Errorf("IBAN spec has invalid country %q", spec.Country)
		}
		if len(spec.Example) != spec.Length {
			t.Errorf("%s example %q len=%d, want %d", spec.Country, spec.Example, len(spec.Example), spec.Length)
		}
		parsed, err := finance.ParseIBAN(spec.Example)
		if err != nil {
			t.Errorf("%s example %q failed ParseIBAN: %v", spec.Country, spec.Example, err)
			continue
		}
		if parsed.Country != spec.Country || parsed.Electronic != spec.Example {
			t.Errorf("%s unexpected parsed IBAN: %+v", spec.Country, parsed)
		}
		// Corrupting the check digits must fail Mod-97.
		corrupt := spec.Example[:2] + "00" + spec.Example[4:]
		if spec.Example[2:4] == "00" {
			corrupt = spec.Example[:2] + "01" + spec.Example[4:]
		}
		if finance.ValidateIBAN(corrupt) {
			t.Errorf("%s corrupted IBAN %q unexpectedly validated", spec.Country, corrupt)
		}
	}
}

func TestIBANFormattingAndEdgeCases(t *testing.T) {
	formatted, err := finance.FormatIBAN("de89-3704 0044 0532 0130 00")
	if err != nil {
		t.Fatalf("FormatIBAN failed: %v", err)
	}
	if formatted != "DE89 3704 0044 0532 0130 00" {
		t.Fatalf("FormatIBAN = %q", formatted)
	}
	if !finance.IsSEPA("DE") || !finance.IsSEPA("CH") || finance.IsSEPA("BR") || finance.IsSEPA("US") {
		t.Fatal("unexpected IsSEPA result")
	}
	if _, ok := finance.IBANSpecByCountry("BR"); !ok {
		t.Fatal("expected BR IBAN spec")
	}

	// ComputeIBAN round-trip across every IBAN country spec.
	for _, spec := range finance.AllIBANSpecs() {
		computed, err := finance.ComputeIBAN(spec.Country, spec.Example[4:])
		if err != nil {
			t.Errorf("ComputeIBAN(%s) error: %v", spec.Country, err)
			continue
		}
		if computed.Electronic != spec.Example {
			t.Errorf("ComputeIBAN(%s) = %q, want %q", spec.Country, computed.Electronic, spec.Example)
		}
	}

	// ISO 9362 BIC/SWIFT tests.
	bic8, err := finance.ParseBIC("deutdeff")
	if err != nil || bic8.Bank != "DEUT" || bic8.Country != choros.DE || bic8.Location != "FF" || !bic8.IsPrimaryOffice() {
		t.Fatalf("ParseBIC(deutdeff) = %+v, err=%v", bic8, err)
	}
	bic11, err := finance.ParseBIC("DEUTDEFF500")
	if err != nil || bic11.Branch != "500" || bic11.IsPrimaryOffice() {
		t.Fatalf("ParseBIC(DEUTDEFF500) = %+v, err=%v", bic11, err)
	}
	for _, badBIC := range []string{"", "DEUTDE", "DEUTXXFF", "DEUTDE0F", "DEUTDEFO", "1234DEFF", "DEUTDEFF50"} {
		if finance.ValidateBIC(badBIC) {
			t.Errorf("expected ValidateBIC(%q) == false", badBIC)
		}
	}

	invalids := []string{
		"",
		"DE89",
		"XX89370400440532013000",
		"DE8937040044053201300",   // too short
		"DE893704004405320130000", // too long
		"DE89370400440532013001",  // bad checksum
		"DE8937040044053201300A",  // invalid BBAN char for DE
		"DE89 3704!0044 0532 0130 00",
	}
	for _, bad := range invalids {
		if finance.ValidateIBAN(bad) {
			t.Errorf("expected ValidateIBAN(%q) == false", bad)
		}
	}
}

func TestValidateVAT(t *testing.T) {
	specs := finance.AllVATSpecs()
	if len(specs) < 45 {
		t.Fatalf("expected >=45 VAT specs, got %d", len(specs))
	}
	if !slices.Equal(specs, slices.Collect(finance.AllVATSpecsSeq())) {
		t.Fatal("AllVATSpecsSeq mismatch")
	}

	validCases := []struct {
		country choros.Alpha2
		id      string
	}{
		{"BR", "111.444.777-35"},       // valid CPF (Mod-11)
		{"BR", "11.222.333/0001-81"},   // valid CNPJ (Mod-11)
		{"AU", "51 824 753 556"},       // valid ABN (Mod-89, ATO official example)
		{"AR", "20-11111111-2"},        // valid CUIT (Mod-11)
		{"CL", "11.111.111-1"},         // valid RUT (Mod-11)
		{"BE", "BE 0403.019.261"},      // valid Belgian VAT (Mod-97)
		{"DK", "DK 13585628"},          // valid Danish CVR (Mod-11)
		{"FI", "FI 20774740"},          // valid Finnish ALV (Mod-11)
		{"FR", "FR 40 303265045"},      // valid French TVA (Mod-97)
		{"JP", "T7000012050002"},       // valid Japanese Corporate Number (Mod-9)
		{"NL", "NL000099998B57"},       // valid Dutch BTW (Mod-97)
		{"PL", "PL 123-456-32-18"},     // valid Polish NIP (Mod-11)
		{"PT", "PT 501964843"},         // valid Portuguese NIF (Mod-11)
		{"DE", "DE136695976"},          // valid German USt-IdNr. (ISO 7064 Mod 11,10)
		{"IT", "IT00743110157"},        // valid Italian P.IVA (Luhn)
		{"AT", "ATU13585627"},          // valid Austrian UID (Luhn)
		{"CH", "CHE-116.281.710 MWST"}, // valid Swiss UID (Mod-11)
		{"ES", "ESX1234567L"},          // valid Spanish NIE (Mod-23)
		{"ES", "ESB12345674"},          // valid Spanish CIF
		{"GB", "GB 999 9999 73"},       // valid UK VAT (Mod-97)
		{"IN", "27AAPFU0939F1ZV"},      // valid Indian GSTIN (Mod-36)
		{"GR", "EL123456789"},          // Greek AFM with EL prefix
		{"US", "12-3456789"},           // US EIN
	}
	for _, tc := range validCases {
		if !finance.ValidateVAT(tc.country, tc.id) {
			t.Errorf("ValidateVAT(%s, %q) = false, want true", tc.country, tc.id)
		}
	}

	invalidCases := []struct {
		country choros.Alpha2
		id      string
	}{
		{"BR", "111.111.111-11"},     // repeated digits CPF
		{"BR", "111.444.777-36"},     // bad CPF checksum
		{"BR", "11.222.333/0001-82"}, // bad CNPJ checksum
		{"AU", "51 824 753 557"},     // bad ABN checksum
		{"AR", "20-11111111-3"},      // bad CUIT checksum
		{"CL", "11.111.111-2"},       // bad RUT checksum
		{"BE", "BE 0403.019.262"},    // bad BE checksum
		{"DK", "DK 13585629"},        // bad DK checksum
		{"FI", "FI 20774741"},        // bad FI checksum
		{"FR", "FR 41 303265045"},    // bad FR checksum
		{"JP", "T8000012050002"},     // bad JP checksum
		{"NL", "NL000099998B58"},     // bad NL checksum
		{"PL", "PL 123-456-32-19"},   // bad PL checksum
		{"PT", "PT 501964844"},       // bad PT checksum
		{"DE", "DE136695977"},        // bad DE checksum
		{"DE", "DE012345678"},        // DE cannot start with 0
		{"IT", "IT00743110158"},      // bad IT checksum
		{"AT", "ATU13585628"},        // bad AT checksum
		{"CH", "CHE-116.281.711"},    // bad CH checksum
		{"ES", "ESX1234567A"},        // bad ES NIE checksum
		{"GB", "GB 999 9999 74"},     // bad GB checksum
		{"IN", "27AAPFU0939F1ZA"},    // bad IN GSTIN checksum
		{"US", "12-345678"},          // too short
		{"XX", "123456789"},          // unknown country
		{"DE", ""},                   // empty
	}
	for _, tc := range invalidCases {
		if finance.ValidateVAT(tc.country, tc.id) {
			t.Errorf("ValidateVAT(%s, %q) = true, want false", tc.country, tc.id)
		}
	}
}

func BenchmarkValidateIBAN(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		if !finance.ValidateIBAN("DE89 3704 0044 0532 0130 00") {
			b.Fatal("expected valid IBAN")
		}
	}
}

func FuzzValidateIBAN(f *testing.F) {
	for _, seed := range []string{
		"DE89370400440532013000",
		"BR97 0036 0305 0000 1000 9795 493P 1",
		"GB29 NWBK 6016 1331 9268 19",
		"", "DE", "XX00", "DE00000000000000000000",
	} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, raw string) {
		parsed, err := finance.ParseIBAN(raw)
		if err != nil {
			return
		}
		if !parsed.Country.IsValid() {
			t.Fatalf("ParseIBAN(%q) returned invalid country %q", raw, parsed.Country)
		}
		if !finance.ValidateIBAN(parsed.Print) {
			t.Fatalf("ParseIBAN(%q) print form %q failed revalidation", raw, parsed.Print)
		}
	})
}
